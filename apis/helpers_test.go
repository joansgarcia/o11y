package apis_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/apis"
	"github.com/joansgarcia/o11y/core"
	"github.com/joansgarcia/o11y/migrations"
)

const (
	// timeout bounds a wait that only runs out when the test fails. CI runs
	// every package at once on 2 vCPUs with the race detector, where 5 s was
	// too short.
	timeout          = 15 * time.Second
	password         = "correct horse battery"
	bootstrapMessage = "no Admin yet: open the installation URL to create the first one"
)

var errHeld = errors.New("held in the queue")

var sameOrigin = map[string]string{"Sec-Fetch-Site": "same-origin"}

type App struct {
	*apis.Server
	DataDir string
	URL     string
	Client  *http.Client
	// BrokenDatabase makes Stop ignore the shutdown error, for tests that break
	// the data directory on purpose.
	BrokenDatabase bool
	stopped        bool
}

func (a *App) Stop(t testing.TB) {
	t.Helper()

	a.stopped = true
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := a.Shutdown(ctx); err != nil && !a.BrokenDatabase {
		t.Errorf("shutdown app: %v", err)
	}
}

func (a *App) send(t *testing.T, method, path string, body any, headers map[string]string) (*http.Response, string) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		reader = strings.NewReader(string(encoded))
	}
	req, err := http.NewRequestWithContext(t.Context(), method, a.URL+path, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, string(content)
}

type Option func(*apis.Config)

// Clock is the time of the app, which moves only when a test advances it.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type Logs struct {
	mu  sync.Mutex
	out bytes.Buffer
}

func (l *Logs) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.out.Write(p)
}

func (l *Logs) Wait(t testing.TB, msg string) map[string]any {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if record, ok := l.find(t, msg); ok {
			return record
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %q log record", msg)
	return nil
}

func (l *Logs) find(t testing.TB, msg string) (map[string]any, bool) {
	t.Helper()

	l.mu.Lock()
	defer l.mu.Unlock()
	for _, line := range strings.Split(l.out.String(), "\n") {
		if line == "" {
			continue
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("parse log line %q: %v", line, err)
		}
		if record["msg"] == msg {
			return record, true
		}
	}
	return nil, false
}

type Case struct {
	Name    string
	Method  string
	Path    string
	Body    string
	Headers map[string]string

	// NewApp builds the app for the case. Nil uses NewApp.
	NewApp func(t testing.TB) *App

	ExpectedStatus  int
	ExpectedHeaders map[string]string
	// ExpectedBody is the exact response body, ignoring surrounding
	// whitespace. Empty skips the check.
	ExpectedBody    string
	ExpectedContent []string
}

func (c Case) Run(t *testing.T) {
	t.Helper()

	t.Run(c.Name, func(t *testing.T) {
		newApp := c.NewApp
		if newApp == nil {
			newApp = NewApp
		}
		a := newApp(t)

		res, body := c.send(t, a)

		if res.StatusCode != c.ExpectedStatus {
			t.Errorf("status = %d, want %d; body: %s", res.StatusCode, c.ExpectedStatus, body)
		}
		for name, want := range c.ExpectedHeaders {
			if got := res.Header.Get(name); got != want {
				t.Errorf("header %s = %q, want %q", name, got, want)
			}
		}
		if c.ExpectedBody != "" && strings.TrimSpace(body) != strings.TrimSpace(c.ExpectedBody) {
			t.Errorf("body = %s, want %s", body, c.ExpectedBody)
		}
		for _, want := range c.ExpectedContent {
			if !strings.Contains(body, want) {
				t.Errorf("body does not contain %q; body: %s", want, body)
			}
		}
	})
}

func (c Case) send(t *testing.T, a *App) (*http.Response, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), c.Method, a.URL+c.Path, strings.NewReader(c.Body))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	for name, value := range c.Headers {
		req.Header.Set(name, value)
	}

	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return res, string(body)
}

func NewClock() *Clock {
	return &Clock{now: time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)}
}

func NewApp(t testing.TB) *App {
	t.Helper()

	app, err := StartApp(t, t.TempDir())
	if err != nil {
		t.Fatalf("start app: %v", err)
	}

	return app
}

// dir may not exist yet. It returns the error of a failed start instead of
// failing the test.
func StartApp(t testing.TB, dir string, options ...Option) (*App, error) {
	t.Helper()

	config := apis.Config{
		Addr:            "127.0.0.1:0",
		DataDir:         dir,
		ShutdownTimeout: timeout,
	}
	for _, option := range options {
		option(&config)
	}
	server := apis.NewServer(config)
	if err := server.Start(); err != nil {
		return nil, err
	}

	app := &App{
		Server:  server,
		DataDir: dir,
		URL:     "http://" + server.Addr(),
		Client:  &http.Client{Timeout: timeout},
	}
	t.Cleanup(func() {
		if !app.stopped {
			app.Stop(t)
		}
	})

	return app, nil
}

func WithProcess(process func(ctx context.Context, data *core.DB, event []byte) ([]core.Change, error)) Option {
	return func(c *apis.Config) { c.Process = process }
}

// WithoutProcess makes the app keep queued Events in the queue: its
// processing function fails on every attempt, so the queue retries each one
// until it stops.
func WithoutProcess() Option {
	return WithProcess(func(context.Context, *core.DB, []byte) ([]core.Change, error) { return nil, errHeld })
}

func WithMigrations(schema *migrations.Schema) Option {
	return func(c *apis.Config) { c.Migrations = schema }
}

func WithLogs(logs *Logs) Option {
	return func(c *apis.Config) {
		c.Logger = slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	}
}

func WithTrustedProxies(t testing.TB, proxies ...string) Option {
	t.Helper()

	prefixes := make([]netip.Prefix, 0, len(proxies))
	for _, proxy := range proxies {
		prefix, err := netip.ParsePrefix(proxy)
		if err != nil {
			t.Fatalf("parse proxy: %v", err)
		}
		prefixes = append(prefixes, prefix)
	}
	return func(c *apis.Config) { c.TrustedProxies = prefixes }
}

func WithClock(clock *Clock) Option {
	return func(c *apis.Config) { c.Now = clock.Now }
}

func WithSSEMaxConnections(n int) Option {
	return func(c *apis.Config) { c.SSEMaxConnections = n }
}

func WithUI(ui fs.FS) Option {
	return func(c *apis.Config) { c.UI = ui }
}

func startAppWithLogs(t *testing.T, logs *Logs, options ...Option) *App {
	t.Helper()

	a, err := StartApp(t, t.TempDir(), append(options, WithLogs(logs))...)
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	return a
}

func startAppAt(t *testing.T, dir string, options ...Option) *App {
	t.Helper()

	a, err := StartApp(t, dir, options...)
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	return a
}

func startAppWithAdmin(t *testing.T, email string, options ...Option) *App {
	t.Helper()

	logs := &Logs{}
	a := startAppWithLogs(t, logs, options...)
	bootstrap(t, a, bootstrapToken(t, logs), email)
	return a
}

func sessionCookie(t *testing.T, res *http.Response) *http.Cookie {
	t.Helper()

	for _, cookie := range res.Cookies() {
		if cookie.Name == "o11y_session" && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("no o11y_session cookie in %v", res.Header.Values("Set-Cookie"))
	return nil
}

func bootstrap(t *testing.T, a *App, token, email string) {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/bootstrap", map[string]string{
		"token": token, "email": email, "password": password,
	}, sameOrigin)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("bootstrap status = %d, want %d; body: %s", res.StatusCode, http.StatusCreated, body)
	}
}

func assertError(t *testing.T, res *http.Response, body string, status int, code string) {
	t.Helper()

	if res.StatusCode != status {
		t.Errorf("status = %d, want %d; body: %s", res.StatusCode, status, body)
	}
	var got struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode error body %q: %v", body, err)
	}
	if got.Error.Code != code {
		t.Errorf("error code = %q, want %q", got.Error.Code, code)
	}
}

func bootstrapToken(t *testing.T, logs *Logs) string {
	t.Helper()

	record := logs.Wait(t, bootstrapMessage)
	raw, _ := record["url"].(string)
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse installation URL %q: %v", raw, err)
	}
	token := parsed.Query().Get("token")
	if parsed.Path != "/bootstrap" || token == "" {
		t.Fatalf("installation URL = %q, want /bootstrap?token=<token>", raw)
	}
	return token
}

func signIn(t *testing.T, a *App, email string) map[string]string {
	t.Helper()
	return signInWith(t, a, email, password)
}

func signInWith(t *testing.T, a *App, email, secret string) map[string]string {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": email, "password": secret}, sameOrigin)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("login status = %d, want %d; body: %s", res.StatusCode, http.StatusNoContent, body)
	}
	cookie := sessionCookie(t, res)
	return map[string]string{"Cookie": cookie.Name + "=" + cookie.Value}
}

func getJSON(t *testing.T, a *App, cookie map[string]string, path string, into any) {
	t.Helper()

	res, body := a.send(t, http.MethodGet, path, nil, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d %s, want 200", path, res.StatusCode, body)
	}
	if err := json.Unmarshal([]byte(body), into); err != nil {
		t.Fatalf("decode %s %q: %v", path, body, err)
	}
}

func withHeaders(sets ...map[string]string) map[string]string {
	headers := map[string]string{}
	for _, set := range sets {
		maps.Copy(headers, set)
	}
	return headers
}
