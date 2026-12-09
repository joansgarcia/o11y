package apis_test

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	_ "modernc.org/sqlite"

	"github.com/joansgarcia/o11y/apis"
	"github.com/joansgarcia/o11y/core"
	"github.com/joansgarcia/o11y/migrations"
	"github.com/joansgarcia/o11y/ui"
)

func TestHealth(t *testing.T) {
	cases := []Case{
		{
			Name:            "healthy instance returns ok",
			Method:          http.MethodGet,
			Path:            "/api/health",
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "application/json"},
			ExpectedBody:    `{"status":"ok"}`,
		},
		{
			Name:   "unreachable data.db returns unavailable",
			Method: http.MethodGet,
			Path:   "/api/health",
			NewApp: func(t testing.TB) *App {
				app := NewApp(t)
				app.BrokenDatabase = true
				_ = app.Database().Data.Write.Close()
				return app
			},
			ExpectedStatus: http.StatusServiceUnavailable,
			ExpectedBody:   `{"status":"unavailable"}`,
		},
		{
			Name:   "unreachable ingest.db returns unavailable",
			Method: http.MethodGet,
			Path:   "/api/health",
			NewApp: func(t testing.TB) *App {
				app := NewApp(t)
				_ = app.Database().Ingest.Read.Close()
				return app
			},
			ExpectedStatus: http.StatusServiceUnavailable,
			ExpectedBody:   `{"status":"unavailable"}`,
		},
		{
			Name:   "stopped queue writer returns unavailable",
			Method: http.MethodGet,
			Path:   "/api/health",
			NewApp: func(t testing.TB) *App {
				app := NewApp(t)
				if err := app.Queue().Close(t.Context()); err != nil {
					t.Fatalf("stop queue: %v", err)
				}
				return app
			},
			ExpectedStatus: http.StatusServiceUnavailable,
			ExpectedBody:   `{"status":"unavailable"}`,
		},
	}

	for _, c := range cases {
		c.Run(t)
	}
}

func TestStartRejectsLockedDataDir(t *testing.T) {
	first := NewApp(t)

	_, err := StartApp(t, first.DataDir)

	if err == nil || !strings.Contains(err.Error(), "in use by another process") {
		t.Fatalf("error = %v, want one saying the data directory is in use", err)
	}
}

func TestTrustedProxies(t *testing.T) {
	forwarded := http.Header{"X-Forwarded-For": {"203.0.113.7"}, "X-Forwarded-Proto": {"https"}}

	tests := []struct {
		name       string
		proxies    []string
		headers    http.Header
		wantIP     string
		wantScheme string
	}{
		{
			name:       "without trusted proxies the headers are ignored",
			headers:    forwarded,
			wantIP:     "127.0.0.1",
			wantScheme: "http",
		},
		{
			name:       "from a trusted proxy the headers resolve the client",
			proxies:    []string{"127.0.0.0/8"},
			headers:    forwarded,
			wantIP:     "203.0.113.7",
			wantScheme: "https",
		},
		{
			name:       "from outside the trusted proxies the headers are ignored",
			proxies:    []string{"10.0.0.0/8"},
			headers:    forwarded,
			wantIP:     "127.0.0.1",
			wantScheme: "http",
		},
		{
			name:       "hops a client prepends cannot spoof it",
			proxies:    []string{"127.0.0.0/8", "10.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"198.51.100.1, 203.0.113.7, 10.0.0.2"}},
			wantIP:     "203.0.113.7",
			wantScheme: "http",
		},
		{
			name:       "a chain of trusted proxies resolves the first hop",
			proxies:    []string{"127.0.0.0/8", "10.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"10.0.0.3, 10.0.0.2"}},
			wantIP:     "10.0.0.3",
			wantScheme: "http",
		},
		{
			name:       "several X-Forwarded-For lines read as one list",
			proxies:    []string{"127.0.0.0/8", "10.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"203.0.113.7", "10.0.0.2"}},
			wantIP:     "203.0.113.7",
			wantScheme: "http",
		},
		{
			name:       "an IPv6 client resolves",
			proxies:    []string{"127.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"2001:db8::7"}},
			wantIP:     "2001:db8::7",
			wantScheme: "http",
		},
		{
			name:       "a malformed hop stops the walk at the last trusted hop",
			proxies:    []string{"127.0.0.0/8", "10.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"203.0.113.7, unknown, 10.0.0.2"}},
			wantIP:     "10.0.0.2",
			wantScheme: "http",
		},
		{
			name:       "the scheme comes from the nearest proxy",
			proxies:    []string{"127.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"203.0.113.7"}, "X-Forwarded-Proto": {"http", "https"}},
			wantIP:     "203.0.113.7",
			wantScheme: "https",
		},
		{
			name:       "a scheme other than http or https is ignored",
			proxies:    []string{"127.0.0.0/8"},
			headers:    http.Header{"X-Forwarded-For": {"203.0.113.7"}, "X-Forwarded-Proto": {"ftp"}},
			wantIP:     "203.0.113.7",
			wantScheme: "http",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := &Logs{}
			a, err := StartApp(t, t.TempDir(), WithLogs(logs), WithTrustedProxies(t, tt.proxies...))
			if err != nil {
				t.Fatalf("start app: %v", err)
			}

			sendHealth(t, a, tt.headers)

			record := logs.Wait(t, "http request")
			if got := record["client_ip"]; got != tt.wantIP {
				t.Errorf("client_ip = %v, want %s", got, tt.wantIP)
			}
			if got := record["scheme"]; got != tt.wantScheme {
				t.Errorf("scheme = %v, want %s", got, tt.wantScheme)
			}
		})
	}
}

func TestUI(t *testing.T) {
	ui := fstest.MapFS{
		"index.html":         {Data: []byte(`<div id="app">index</div>`)},
		"assets/app-1a2b.js": {Data: []byte(`console.log("app")`)},
	}
	newApp := func(t testing.TB) *App {
		app, err := StartApp(t, t.TempDir(), WithUI(ui))
		if err != nil {
			t.Fatalf("start app: %v", err)
		}
		return app
	}

	cases := []Case{
		{
			Name:            "root serves index.html",
			Method:          http.MethodGet,
			Path:            "/",
			NewApp:          newApp,
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			ExpectedBody:    `<div id="app">index</div>`,
		},
		{
			Name:            "UI route serves index.html",
			Method:          http.MethodGet,
			Path:            "/issues/123",
			NewApp:          newApp,
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			ExpectedBody:    `<div id="app">index</div>`,
		},
		{
			Name:            "static asset is served as itself",
			Method:          http.MethodGet,
			Path:            "/assets/app-1a2b.js",
			NewApp:          newApp,
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "text/javascript; charset=utf-8"},
			ExpectedBody:    `console.log("app")`,
		},
		{
			Name:           "missing asset is not found",
			Method:         http.MethodGet,
			Path:           "/assets/app-old.js",
			NewApp:         newApp,
			ExpectedStatus: http.StatusNotFound,
		},
		{
			Name:           "assets directory is not found",
			Method:         http.MethodGet,
			Path:           "/assets/",
			NewApp:         newApp,
			ExpectedStatus: http.StatusNotFound,
		},
		{
			Name:            "unknown API path returns the JSON error",
			Method:          http.MethodGet,
			Path:            "/api/missing",
			NewApp:          newApp,
			ExpectedStatus:  http.StatusNotFound,
			ExpectedHeaders: map[string]string{"Content-Type": "application/json"},
			ExpectedBody:    `{"error":"not_found"}`,
		},
		{
			Name:           "other methods are not allowed",
			Method:         http.MethodPost,
			Path:           "/issues/123",
			NewApp:         newApp,
			ExpectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, c := range cases {
		c.Run(t)
	}
}

// TestEmbeddedUI checks the web UI built into the binary it runs in: with
// the ui tag, GET / serves the index.html of the UI build, and without it,
// a placeholder page.
func TestEmbeddedUI(t *testing.T) {
	if !ui.Embedded {
		Case{
			Name:            "build without the UI serves the placeholder",
			Method:          http.MethodGet,
			Path:            "/",
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			ExpectedContent: []string{"The web UI is not included in this build"},
		}.Run(t)
		return
	}

	cases := []Case{
		{
			Name:            "build with the UI serves its index.html",
			Method:          http.MethodGet,
			Path:            "/",
			ExpectedStatus:  http.StatusOK,
			ExpectedHeaders: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			ExpectedContent: []string{`<div id="app">`, `/assets/immutable/entry/start.`},
		},
		{
			Name:            "UI route serves its index.html",
			Method:          http.MethodGet,
			Path:            "/issues/123",
			ExpectedStatus:  http.StatusOK,
			ExpectedContent: []string{`<div id="app">`},
		},
	}

	for _, c := range cases {
		c.Run(t)
	}
}

func TestIngestRequestsAreLoggedWithoutTheClientIP(t *testing.T) {
	logs := &Logs{}
	a, err := StartApp(t, t.TempDir(), WithLogs(logs))
	if err != nil {
		t.Fatalf("start app: %v", err)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, a.URL+"/api/ingest/events?ingest_key=secret-key", strings.NewReader("{}"))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	_ = res.Body.Close()

	record := logs.Wait(t, "http request")
	if _, ok := record["client_ip"]; ok {
		t.Errorf("record = %v, want no client_ip for ingestion", record)
	}
	logs.mu.Lock()
	out := logs.out.String()
	logs.mu.Unlock()
	if strings.Contains(out, "secret-key") {
		t.Error("logs hold the ingest_key of the query")
	}
}

func TestRequestsDuringShutdownReturnShuttingDown(t *testing.T) {
	started, release, process := newBlockingProcess()
	a, err := StartApp(t, t.TempDir(), withEventsTable(t), WithProcess(process))
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	if err := a.Queue().Enqueue(t.Context(), [][]byte{[]byte("checkout/e1")}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	<-started

	stopped := stopInBackground(t, a)
	status, body := waitUnhealthy(t, a)
	close(release)
	<-stopped

	if status != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", status, http.StatusServiceUnavailable)
	}
	if want := `{"error":"shutting_down"}`; body != want {
		t.Errorf("body = %s, want %s", body, want)
	}
}

func TestEventsAcceptedBeforeShutdownAreProcessedBeforeExit(t *testing.T) {
	dir := t.TempDir()
	started, release, process := newBlockingProcess()
	first, err := StartApp(t, dir, withEventsTable(t), WithProcess(process))
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	if err := first.Queue().Enqueue(t.Context(), [][]byte{[]byte("checkout/e1")}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	<-started

	stopped := stopInBackground(t, first)
	waitUnhealthy(t, first)
	close(release)
	<-stopped

	// Without processing, the second app only shows what the first one
	// left.
	second, err := StartApp(t, dir, withEventsTable(t), WithoutProcess())
	if err != nil {
		t.Fatalf("restart app: %v", err)
	}
	if got := second.Queue().Pending(); got != 0 {
		t.Errorf("pending after restart = %d, want 0", got)
	}
	assertEventCount(t, second, "checkout", "e1", 1)
}

func TestShutdownGivesUpAfterTimeoutAndKeepsEventsForNextStart(t *testing.T) {
	dir := t.TempDir()
	queued, err := StartApp(t, dir, withEventsTable(t), WithoutProcess())
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	if err := queued.Queue().Enqueue(t.Context(), [][]byte{[]byte("checkout/e1")}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	queued.Stop(t)

	// The processing function is never released, so the shutdown can only
	// end by giving up.
	started, _, process := newBlockingProcess()
	config := apis.Config{
		Addr:            "127.0.0.1:0",
		DataDir:         dir,
		ShutdownTimeout: 200 * time.Millisecond,
	}
	withEventsTable(t)(&config)
	WithProcess(process)(&config)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- apis.NewServer(config).Run(ctx) }()
	<-started

	cancel()
	begin := time.Now()
	select {
	case err := <-done:
		if err == nil {
			t.Error("run returned nil, want the error of the incomplete shutdown")
		}
		if elapsed := time.Since(begin); elapsed < config.ShutdownTimeout {
			t.Errorf("run returned after %v, before the shutdown timeout of %v", elapsed, config.ShutdownTimeout)
		}
	case <-time.After(timeout):
		t.Fatal("run did not return after the shutdown timeout")
	}

	restarted, err := StartApp(t, dir, withEventsTable(t), WithProcess(saveEvent))
	if err != nil {
		t.Fatalf("restart app: %v", err)
	}
	waitPending(t, restarted, 0)
	assertEventCount(t, restarted, "checkout", "e1", 1)
}

func TestShutdownCheckpointsTheWALAndReleasesTheDataDirectory(t *testing.T) {
	a, err := StartApp(t, t.TempDir(), withEventsTable(t), WithProcess(saveEvent))
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	if err := a.Queue().Enqueue(t.Context(), [][]byte{[]byte("checkout/e1")}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	waitPending(t, a, 0)
	// An Operator reading the files with another tool keeps SQLite from
	// checkpointing on its own when the app closes its connections.
	for _, file := range []string{"ingest.db", "data.db"} {
		holdOpen(t, filepath.Join(a.DataDir, file))
	}

	a.Stop(t)

	for _, file := range []string{"ingest.db-wal", "data.db-wal"} {
		info, err := os.Stat(filepath.Join(a.DataDir, file))
		if err == nil && info.Size() > 0 {
			t.Errorf("%s has %d bytes after shutdown, want it checkpointed", file, info.Size())
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("stat %s: %v", file, err)
		}
	}
	st, err := core.Open(a.DataDir)
	if err != nil {
		t.Fatalf("open data directory after shutdown: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Errorf("close data directory: %v", err)
	}
}

func TestShutdownGivesUpAfterTimeoutWhenProcessIgnoresItsContext(t *testing.T) {
	dir := t.TempDir()
	queued, err := StartApp(t, dir, withEventsTable(t), WithoutProcess())
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	if err := queued.Queue().Enqueue(t.Context(), [][]byte{[]byte("checkout/e1")}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	queued.Stop(t)

	// stuck holds the only write connection of data.db and ignores its
	// context, as a Process blocked in the middle of a commit would.
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	stuck := func(ctx context.Context, data *core.DB, event []byte) ([]core.Change, error) {
		tx, err := data.Write.Begin()
		if err != nil {
			return nil, err
		}
		started <- struct{}{}
		<-release
		return nil, tx.Rollback()
	}
	config := apis.Config{
		Addr:            "127.0.0.1:0",
		DataDir:         dir,
		ShutdownTimeout: 200 * time.Millisecond,
	}
	withEventsTable(t)(&config)
	WithProcess(stuck)(&config)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- apis.NewServer(config).Run(ctx) }()
	<-started

	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Error("run returned nil, want the error of the incomplete shutdown")
		}
	case <-time.After(timeout):
		t.Fatal("run did not return after the shutdown timeout")
	}
}

func sendHealth(t *testing.T, a *App, headers http.Header) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, a.URL+"/api/health", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header = headers.Clone()

	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}
}

func holdOpen(t *testing.T, path string) {
	t.Helper()

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { _ = db.Close() })
	var tables int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master").Scan(&tables); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
}

func newBlockingProcess() (started <-chan struct{}, release chan struct{}, process func(context.Context, *core.DB, []byte) ([]core.Change, error)) {
	s := make(chan struct{}, 1)
	release = make(chan struct{})
	process = func(ctx context.Context, data *core.DB, event []byte) ([]core.Change, error) {
		select {
		case s <- struct{}{}:
		default:
		}
		select {
		case <-release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return saveEvent(ctx, data, event)
	}
	return s, release, process
}

func stopInBackground(t *testing.T, a *App) <-chan struct{} {
	t.Helper()

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		a.Stop(t)
	}()
	return stopped
}

func waitUnhealthy(t *testing.T, a *App) (int, string) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := a.Client.Get(a.URL + "/api/health")
		if err != nil {
			t.Fatalf("get health: %v", err)
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatalf("read health: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			return resp.StatusCode, strings.TrimSpace(string(body))
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("timed out waiting for the app to stop answering ok")
	return 0, ""
}

// saveEvent is a processing function for Events of the form
// "<project>/<event_id>". It stores each one once in the table of
// withEventsTable, and returns a change if it was new.
func saveEvent(ctx context.Context, data *core.DB, event []byte) ([]core.Change, error) {
	project, id, _ := strings.Cut(string(event), "/")
	result, err := data.Write.ExecContext(ctx, "INSERT OR IGNORE INTO test_events (project, event_id) VALUES (?, ?)", project, id)
	if err != nil {
		return nil, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return nil, err
	}
	return []core.Change{{Kind: core.IssueUpdated, Issue: core.Issue{ProjectID: project}}}, nil
}

func withEventsTable(t testing.TB) Option {
	t.Helper()

	schema, err := migrations.Load(migrations.Files)
	if err != nil {
		t.Fatalf("load migrations: %v", err)
	}
	schema.Data = append(schema.Data, migrations.Migration{
		Version: len(schema.Data) + 1,
		Name:    "test_events",
		SQL:     "CREATE TABLE test_events (project TEXT NOT NULL, event_id TEXT NOT NULL, PRIMARY KEY (project, event_id))",
	})

	return WithMigrations(schema)
}

func waitPending(t *testing.T, a *App, want int) {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for a.Queue().Pending() != want {
		if time.Now().After(deadline) {
			t.Fatalf("pending = %d, want %d", a.Queue().Pending(), want)
		}
		time.Sleep(time.Millisecond)
	}
}

func assertEventCount(t *testing.T, a *App, project, id string, want int) {
	t.Helper()

	var got int
	query := "SELECT count(*) FROM test_events WHERE project = ? AND event_id = ?"
	if err := a.Database().Data.Read.QueryRow(query, project, id).Scan(&got); err != nil {
		t.Fatalf("count Events: %v", err)
	}
	if got != want {
		t.Errorf("Event %s/%s stored %d times, want %d", project, id, got, want)
	}
}
