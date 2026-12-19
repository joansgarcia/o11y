package apis

import (
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/netip"
	"path"
	"strings"
	"sync/atomic"

	"github.com/joansgarcia/o11y/core/engine"
)

const assetsPrefix = "/assets/"

type statusRecorder struct {
	http.ResponseWriter
	status int
}

type notFoundWriter struct {
	http.ResponseWriter
	replaced bool
}

func NewRouter(logger *slog.Logger, proxies []netip.Prefix, ping func(context.Context) error, stopping *atomic.Bool, events http.Handler, app *API, ui fs.FS) http.Handler {
	api := http.NewServeMux()
	api.HandleFunc("GET /api/health", serveHealth(logger, ping))
	api.Handle(engine.Path, events)
	app.register(api)

	routes := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			serveAPI(api, w, r)
			return
		}
		serveUI(ui, w, r)
	})

	return logRequests(logger, proxies, rejectWhileStopping(stopping, routes))
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Unwrap() http.ResponseWriter {
	return s.ResponseWriter
}

func (n *notFoundWriter) WriteHeader(status int) {
	if status != http.StatusNotFound {
		n.ResponseWriter.WriteHeader(status)
		return
	}
	n.replaced = true
	writeJSON(n.ResponseWriter, http.StatusNotFound, map[string]string{"error": "not_found"})
}

func (n *notFoundWriter) Write(p []byte) (int, error) {
	if n.replaced {
		return len(p), nil
	}
	return n.ResponseWriter.Write(p)
}

func serveAPI(api *http.ServeMux, w http.ResponseWriter, r *http.Request) {
	if _, pattern := api.Handler(r); pattern == "" {
		w = &notFoundWriter{ResponseWriter: w}
	}
	api.ServeHTTP(w, r)
}

func serveUI(ui fs.FS, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	switch name := strings.TrimPrefix(path.Clean(r.URL.Path), "/"); {
	case isFile(ui, name):
		http.FileServerFS(ui).ServeHTTP(w, r)
	case strings.HasPrefix(r.URL.Path, assetsPrefix):
		http.NotFound(w, r)
	default:
		http.ServeFileFS(w, r, ui, "index.html")
	}
}

func rejectWhileStopping(stopping *atomic.Bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if stopping.Load() {
			w.Header().Set("Connection", "close")
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "shutting_down"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func serveHealth(logger *slog.Logger, ping func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ping(r.Context()); err != nil {
			logger.Warn("health check failed", "err", err)
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func logRequests(logger *slog.Logger, proxies []netip.Prefix, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, scheme := resolveClient(r, proxies)
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		attrs := []any{"method", r.Method, "path", r.URL.Path, "status", recorder.status, "scheme", scheme}
		if r.URL.Path != engine.Path {
			attrs = append(attrs, "client_ip", ip)
		}
		logger.Debug("http request", attrs...)
	})
}

func resolveClient(r *http.Request, proxies []netip.Prefix) (ip, scheme string) {
	peer := parseAddr(r.RemoteAddr)
	scheme = "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if !peer.IsValid() {
		return r.RemoteAddr, scheme
	}
	if !isProxy(peer, proxies) {
		return peer.String(), scheme
	}

	client := nearestUntrustedHop(peer, r.Header, proxies)

	// The rightmost value comes from the nearest proxy, which is trusted.
	protos := splitValues(r.Header.Values("X-Forwarded-Proto"))
	switch proto := strings.ToLower(protos[len(protos)-1]); proto {
	case "http", "https":
		scheme = proto
	}
	return client.String(), scheme
}

func nearestUntrustedHop(peer netip.Addr, header http.Header, proxies []netip.Prefix) netip.Addr {
	client := peer
	hops := splitValues(header.Values("X-Forwarded-For"))
	for i := len(hops) - 1; i >= 0; i-- {
		hop, err := netip.ParseAddr(hops[i])
		if err != nil {
			break
		}
		client = hop.Unmap()
		if !isProxy(client, proxies) {
			break
		}
	}
	return client
}

func splitValues(lines []string) []string {
	values := strings.Split(strings.Join(lines, ","), ",")
	for i, value := range values {
		values[i] = strings.TrimSpace(value)
	}
	return values
}

func parseAddr(hostport string) netip.Addr {
	addrPort, err := netip.ParseAddrPort(hostport)
	if err != nil {
		return netip.Addr{}
	}
	return addrPort.Addr().Unmap()
}

func isFile(fsys fs.FS, name string) bool {
	info, err := fs.Stat(fsys, name)
	return err == nil && info.Mode().IsRegular()
}

func isProxy(ip netip.Addr, proxies []netip.Prefix) bool {
	for _, proxy := range proxies {
		if proxy.Contains(ip) {
			return true
		}
	}
	return false
}
