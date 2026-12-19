package apis

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/joansgarcia/o11y/core/assets"
	"github.com/joansgarcia/o11y/core/engine"
	"github.com/joansgarcia/o11y/core/migrations"
)

const (
	readHeaderTimeout        = 10 * time.Second
	DefaultSSEMaxConnections = 100
)

type Config struct {
	Addr              string
	Version           string
	DataDir           string
	ShutdownTimeout   time.Duration
	Migrations        *migrations.Schema
	Process           func(ctx context.Context, data *engine.DB, event []byte) ([]engine.Change, error)
	TrustedProxies    []netip.Prefix
	IngestRateLimit   float64
	IngestMaxPending  int
	SSEMaxConnections int
	RetentionDays     int
	UI                fs.FS
	Logger            *slog.Logger
	Now               func() time.Time
}

type Server struct {
	config   Config
	logger   *slog.Logger
	database *engine.Database
	queue    *engine.Queue
	hub      *engine.Hub
	projects *engine.Projects
	admins   *engine.Admins
	ingest   *engine.IngestHandler
	server   *http.Server
	listener net.Listener
	serveErr chan error
	stopping atomic.Bool
	stopJobs context.CancelFunc
	jobs     sync.WaitGroup
}

func NewServer(config Config) *Server {
	logger := config.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	return &Server{
		config:   config,
		logger:   logger,
		serveErr: make(chan error, 1),
	}
}

func (s *Server) Start() error {
	st, err := engine.Open(s.config.DataDir)
	if err != nil {
		return err
	}
	s.logger.Info("data directory open", "dir", s.config.DataDir)

	schema := s.config.Migrations
	if schema == nil {
		if schema, err = migrations.Load(migrations.Files); err != nil {
			return errors.Join(err, st.Close())
		}
	}
	if err := migrations.Apply(context.Background(), st, schema); err != nil {
		return errors.Join(err, st.Close())
	}

	process := s.config.Process
	if process == nil {
		process = engine.NewProcess(s.logger)
	}
	hub := engine.NewHub()
	q, err := engine.NewQueue(engine.QueueConfig{
		DB:      st.Ingest,
		Process: engine.PublishChanges(hub, process, st.Data),
		Logger:  s.logger,
	})
	if err != nil {
		return errors.Join(err, st.Close())
	}

	listener, err := net.Listen("tcp", s.config.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen on %s: %w", s.config.Addr, err), q.Close(context.Background()), st.Close())
	}
	s.database = st
	s.queue = q
	s.hub = hub
	s.projects = engine.NewProjects(st.Data)
	now := s.config.Now
	if now == nil {
		now = time.Now
	}
	s.admins = engine.NewAdmins(st.Data, now)
	s.listener = listener
	s.ingest = engine.NewIngestHandler(engine.IngestConfig{
		Projects:   s.projects,
		Queue:      q,
		Logger:     s.logger,
		RateLimit:  s.config.IngestRateLimit,
		MaxPending: s.config.IngestMaxPending,
	})
	uiFS := s.config.UI
	if uiFS == nil {
		uiFS = assets.FS
	}
	s.server = &http.Server{
		Handler:           NewRouter(s.logger, s.config.TrustedProxies, s.ping, &s.stopping, s.ingest, s.newAPI(now), uiFS),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	s.logger.Info("http server listening", "addr", s.Addr())
	if err := s.openBootstrap(); err != nil {
		return errors.Join(err, listener.Close(), q.Close(context.Background()), st.Close())
	}

	jobsCtx, stopJobs := context.WithCancel(context.Background())
	s.stopJobs = stopJobs
	s.jobs.Go(func() { s.projects.RunPurge(jobsCtx, s.logger) })
	if s.config.RetentionDays > 0 {
		retention := engine.NewRetention(st.Data, s.logger, s.config.RetentionDays, now)
		s.jobs.Go(func() { retention.Run(jobsCtx) })
	}

	go func() {
		if err := s.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			s.serveErr <- err
		}
		close(s.serveErr)
	}()

	return nil
}

func (s *Server) Addr() string {
	return s.listener.Addr().String()
}

func (s *Server) Database() *engine.Database {
	return s.database
}

func (s *Server) Queue() *engine.Queue {
	return s.queue
}

func (s *Server) Projects() *engine.Projects {
	return s.projects
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down")
	s.stopping.Store(true)
	s.stopJobs()
	s.jobs.Wait()

	queueErr := s.queue.Close(ctx)
	// Closing the Hub ends the Realtime streams, which the HTTP shutdown
	// would otherwise wait for until its timeout.
	s.hub.Close()
	serverErr := s.server.Shutdown(ctx)
	if serverErr != nil {
		serverErr = errors.Join(serverErr, s.server.Close())
	}
	s.ingest.Close()
	err := errors.Join(queueErr, serverErr, s.database.Checkpoint(ctx), s.database.Close())
	if err != nil {
		s.logger.Error("shutdown incomplete; queued Events are processed on the next start", "err", err)
		return err
	}
	s.logger.Info("shut down")
	return nil
}

func (s *Server) Run(ctx context.Context) error {
	if err := s.Start(); err != nil {
		return err
	}

	var serveErr error
	select {
	case <-ctx.Done():
	case err, failed := <-s.serveErr:
		if !failed {
			return nil
		}
		serveErr = fmt.Errorf("serve http: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.config.ShutdownTimeout)
	defer cancel()

	return errors.Join(serveErr, s.Shutdown(shutdownCtx))
}

func (s *Server) openBootstrap() error {
	token, open, err := s.admins.OpenBootstrap(context.Background())
	if err != nil || !open {
		return err
	}
	s.logger.Warn("no Admin yet: open the installation URL to create the first one",
		"url", "http://"+s.Addr()+"/bootstrap?token="+token)
	return nil
}

func (s *Server) newAPI(now func() time.Time) *API {
	maxConnections := s.config.SSEMaxConnections
	if maxConnections == 0 {
		maxConnections = DefaultSSEMaxConnections
	}
	return NewAPI(APIConfig{
		Logger:            s.logger,
		Proxies:           s.config.TrustedProxies,
		Version:           s.config.Version,
		Data:              s.database.Data,
		Admins:            s.admins,
		Projects:          s.projects,
		Hub:               s.hub,
		SSEMaxConnections: maxConnections,
		Now:               now,
	})
}

func (s *Server) ping(ctx context.Context) error {
	return errors.Join(s.database.Ping(ctx), s.queue.Ping())
}
