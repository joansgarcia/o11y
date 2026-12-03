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
	"sync/atomic"
	"time"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
	"github.com/joansgarcia/trace/ui"
)

const (
	readHeaderTimeout        = 10 * time.Second
	DefaultSSEMaxConnections = 100
)

type Config struct {
	Addr    string
	Version string
	// DataDir is the data directory. It is created if it does not exist.
	DataDir         string
	ShutdownTimeout time.Duration
	// Migrations are the schema migrations applied on Start. Nil uses the
	// ones built into the binary.
	Migrations *migrations.Schema
	// Process commits a queued Event to data.db, idempotently by Project
	// and event_id, and reports whether it changed data.db. Nil uses the
	// processing of the ingest endpoint.
	Process func(ctx context.Context, data *core.DB, event []byte) ([]core.Change, error)
	// TrustedProxies are the CIDRs of the reverse proxies whose
	// X-Forwarded-For and X-Forwarded-Proto headers resolve the IP and
	// scheme of the client. Empty ignores those headers.
	TrustedProxies []netip.Prefix
	// IngestRateLimit is the default rate limit of a Project, in Events/s.
	// Zero uses core.DefaultRateLimit.
	IngestRateLimit float64
	// IngestMaxPending is the largest backlog of accepted Events not yet
	// processed. Zero uses core.DefaultMaxPending.
	IngestMaxPending int
	// SSEMaxConnections is the largest number of open Realtime streams;
	// beyond it, a new one gets 503 realtime_overloaded. Zero uses
	// DefaultSSEMaxConnections.
	SSEMaxConnections int
	// UI holds the files of the web UI, served outside /api/. Nil uses the
	// ones built into the binary: the real UI with the ui tag, a placeholder
	// page without it.
	UI fs.FS
	// Logger receives the server logs. Nil discards them.
	Logger *slog.Logger
	// Now is the clock of the sessions and of the sign-in limiter. Nil uses
	// time.Now.
	Now func() time.Time
}

type Server struct {
	config    Config
	logger    *slog.Logger
	database  *core.Database
	queue     *core.Queue
	hub       *core.Hub
	projects  *core.Projects
	admins    *core.Admins
	ingest    *core.IngestHandler
	server    *http.Server
	listener  net.Listener
	serveErr  chan error
	stopping  atomic.Bool
	stopPurge context.CancelFunc
	purged    chan struct{}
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

// Start opens the data directory, applies the pending migrations, starts the
// queue, then binds the listener and serves in the background.
func (s *Server) Start() error {
	st, err := core.Open(s.config.DataDir)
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
		process = core.NewProcess(s.logger)
	}
	hub := core.NewHub()
	q, err := core.NewQueue(core.QueueConfig{
		DB:      st.Ingest,
		Process: core.PublishChanges(hub, process, st.Data),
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
	s.projects = core.NewProjects(st.Data)
	now := s.config.Now
	if now == nil {
		now = time.Now
	}
	s.admins = core.NewAdmins(st.Data, now)
	s.listener = listener
	s.ingest = core.NewIngestHandler(core.IngestConfig{
		Projects:   s.projects,
		Queue:      q,
		Logger:     s.logger,
		RateLimit:  s.config.IngestRateLimit,
		MaxPending: s.config.IngestMaxPending,
	})
	uiFS := s.config.UI
	if uiFS == nil {
		uiFS = ui.FS
	}
	s.server = &http.Server{
		Handler:           NewRouter(s.logger, s.config.TrustedProxies, s.ping, &s.stopping, s.ingest, s.newAPI(now), uiFS),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	s.logger.Info("http server listening", "addr", s.Addr())
	if err := s.openBootstrap(); err != nil {
		return errors.Join(err, listener.Close(), q.Close(context.Background()), st.Close())
	}

	purgeCtx, stopPurge := context.WithCancel(context.Background())
	s.stopPurge = stopPurge
	s.purged = make(chan struct{})
	go func() {
		defer close(s.purged)
		s.projects.RunPurge(purgeCtx, s.logger)
	}()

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

func (s *Server) Database() *core.Database {
	return s.database
}

func (s *Server) Queue() *core.Queue {
	return s.queue
}

func (s *Server) Projects() *core.Projects {
	return s.projects
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.logger.Info("shutting down")
	s.stopping.Store(true)
	s.stopPurge()
	<-s.purged

	queueErr := s.queue.Close(ctx)
	// Closing the Hub ends the Realtime streams, which the HTTP shutdown
	// would otherwise wait for until its timeout.
	s.hub.Close()
	serverErr := s.server.Shutdown(ctx)
	if serverErr != nil {
		// Cut the requests still in flight before their files close.
		serverErr = errors.Join(serverErr, s.server.Close())
	}
	// Once no request is in flight, the last rejections are logged.
	s.ingest.Close()
	err := errors.Join(queueErr, serverErr, s.database.Checkpoint(ctx), s.database.Close())
	if err != nil {
		s.logger.Error("shutdown incomplete; queued Events are processed on the next start", "err", err)
		return err
	}
	s.logger.Info("shut down")
	return nil
}

// Run starts the server and blocks until ctx ends or serving fails, then
// shuts down within the configured timeout.
func (s *Server) Run(ctx context.Context) error {
	if err := s.Start(); err != nil {
		return err
	}

	var serveErr error
	select {
	case <-ctx.Done():
	case err, failed := <-s.serveErr:
		if !failed {
			// Serving ends cleanly only after Shutdown, which already ran.
			return nil
		}
		serveErr = fmt.Errorf("serve http: %w", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.config.ShutdownTimeout)
	defer cancel()

	return errors.Join(serveErr, s.Shutdown(shutdownCtx))
}

// openBootstrap logs the installation URL while no Admin exists. Its query
// is the token, which the request logs never record. It logs at Warn, so
// the default and a quieter --log-level both show it.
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
