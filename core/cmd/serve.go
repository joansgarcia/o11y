package cmd

import (
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/netip"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/joansgarcia/o11y/core/apis"
	"github.com/joansgarcia/o11y/core/engine"
)

const (
	defaultAddr            = "127.0.0.1:8090"
	defaultLogFormat       = "text"
	defaultLogLevel        = "info"
	defaultShutdownTimeout = 10 * time.Second
	maxRetentionDays       = 36500
)

var logHandlers = map[string]func(io.Writer, *slog.HandlerOptions) slog.Handler{
	"text": func(w io.Writer, o *slog.HandlerOptions) slog.Handler { return slog.NewTextHandler(w, o) },
	"json": func(w io.Writer, o *slog.HandlerOptions) slog.Handler { return slog.NewJSONHandler(w, o) },
}

var logLevels = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

func newServe(version string) *cobra.Command {
	var (
		config         apis.Config
		logFormat      string
		logLevel       string
		trustedProxies []string
	)

	serve := &cobra.Command{
		Use:   "serve",
		Short: "Run the server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			logger, err := newLogger(cmd.OutOrStdout(), logFormat, logLevel)
			if err != nil {
				return err
			}
			if config.TrustedProxies, err = parseProxies(trustedProxies); err != nil {
				return err
			}
			if config.IngestRateLimit <= 0 {
				return fmt.Errorf("invalid ingest rate limit %v: use a number of Events/s above 0", config.IngestRateLimit)
			}
			if config.IngestMaxPending <= 0 {
				return fmt.Errorf("invalid ingest max pending %d: use a number of Events above 0", config.IngestMaxPending)
			}
			if config.SSEMaxConnections <= 0 {
				return fmt.Errorf("invalid SSE max connections %d: use a number of connections above 0", config.SSEMaxConnections)
			}
			if config.RetentionDays < 0 || config.RetentionDays > maxRetentionDays {
				return fmt.Errorf("invalid retention days %d: use a number of days up to %d, or 0 to keep Events forever", config.RetentionDays, maxRetentionDays)
			}
			config.Logger = logger
			config.Version = version
			logger.Info("starting",
				"version", cmd.Root().Version,
				"http", config.Addr,
				"dir", config.DataDir,
				"log_format", logFormat,
				"log_level", logLevel,
				"shutdown_timeout", config.ShutdownTimeout.String(),
				"trusted_proxies", config.TrustedProxies,
				"ingest_rate_limit", config.IngestRateLimit,
				"ingest_max_pending", config.IngestMaxPending,
				"sse_max_connections", config.SSEMaxConnections,
				"retention_days", config.RetentionDays,
			)

			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			return apis.NewServer(config).Run(ctx)
		},
	}

	flags := serve.Flags()
	flags.StringVar(&config.Addr, "http", defaultAddr, "TCP address to listen on for HTTP")
	addDirFlag(flags, &config.DataDir)
	flags.StringVar(&logFormat, "log-format", defaultLogFormat, "log format: "+listLogFormats())
	flags.StringVar(&logLevel, "log-level", defaultLogLevel, "minimum log level: "+listLogLevels())
	flags.DurationVar(&config.ShutdownTimeout, "shutdown-timeout", defaultShutdownTimeout, "maximum time to wait for a graceful shutdown")
	flags.Float64Var(&config.IngestRateLimit, "ingest-rate-limit", engine.DefaultRateLimit, "default rate limit of each Project, in Events/s; the burst is 5 s of it, at least 100 Events")
	flags.IntVar(&config.IngestMaxPending, "ingest-max-pending", engine.DefaultMaxPending, "largest backlog of accepted Events not yet processed; beyond it, ingestion answers 503")
	flags.IntVar(&config.SSEMaxConnections, "sse-max-connections", apis.DefaultSSEMaxConnections, "largest number of open Realtime streams; beyond it, a new one answers 503")
	flags.IntVar(&config.RetentionDays, "retention-days", 0, "days to keep each Event; older ones are deleted, and so is an Issue left without Events; 0 keeps them forever")
	flags.StringSliceVar(&trustedProxies, "trusted-proxies", nil, "comma-separated CIDRs of the reverse proxies whose X-Forwarded-For and X-Forwarded-Proto headers are trusted")

	return serve
}

func newLogger(w io.Writer, format, level string) (*slog.Logger, error) {
	minLevel, ok := logLevels[level]
	if !ok {
		return nil, fmt.Errorf("invalid log level %q: use %s", level, listLogLevels())
	}

	handler, ok := logHandlers[format]
	if !ok {
		return nil, fmt.Errorf("invalid log format %q: use %s", format, listLogFormats())
	}

	return slog.New(handler(w, &slog.HandlerOptions{Level: minLevel})), nil
}

func parseProxies(cidrs []string) ([]netip.Prefix, error) {
	proxies := make([]netip.Prefix, 0, len(cidrs))
	for _, cidr := range cidrs {
		proxy, err := netip.ParsePrefix(strings.TrimSpace(cidr))
		if err != nil {
			return nil, fmt.Errorf("invalid trusted proxy %q: use a CIDR such as 10.0.0.0/8", cidr)
		}
		proxies = append(proxies, proxy.Masked())
	}
	return proxies, nil
}

func listLogFormats() string {
	return strings.Join(slices.Sorted(maps.Keys(logHandlers)), " or ")
}

func listLogLevels() string {
	names := slices.SortedFunc(maps.Keys(logLevels), func(a, b string) int {
		return int(logLevels[a] - logLevels[b])
	})
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}
