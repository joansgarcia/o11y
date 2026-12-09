package core_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
)

const (
	fixturesDir = "../docs/raw/fixtures"
)

// fixture is one request body of the protocol contract. An invalid one
// carries the error code it must get and, if one Event breaks the protocol,
// its index.
type fixture struct {
	Name  string          `json:"-"`
	Body  json.RawMessage `json:"body"`
	Code  string          `json:"code"`
	Index *int            `json:"index"`
}

type endpoint struct {
	URL      string
	Client   *http.Client
	Handler  *core.IngestHandler
	Projects *core.Projects
	Queue    *core.Queue
	Changes  changeFeed
	Database *core.Database
	Data     *core.DB
}

// changeFeed receives every change the endpoint commits, and drops them
// once full rather than block the queue.
type changeFeed chan core.Change

func (f changeFeed) Publish(change core.Change) {
	select {
	case f <- change:
	default:
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	out bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.out.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.out.String()
}

func (b *syncBuffer) find(t *testing.T, msg string) map[string]any {
	t.Helper()

	for _, line := range strings.Split(b.String(), "\n") {
		var record map[string]any
		if line != "" && json.Unmarshal([]byte(line), &record) == nil && record["msg"] == msg {
			return record
		}
	}
	return nil
}

type request struct {
	Method  string
	Query   string
	Headers map[string]string
	Body    io.Reader
}

type option func(*setup)

type setup struct {
	process bool
	release <-chan struct{}
	config  core.IngestConfig
	logs    io.Writer
}

func TestAcceptedEventIsProcessedIntoAnIssue(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)

	status, body := postEvents(t, e, key, minimalEvent("0190b7a4-7c1e-7000-8000-000000000001"))

	if status != http.StatusAccepted || strings.TrimSpace(body) != `{"accepted":1}` {
		t.Fatalf("response = %d %s, want 202 {\"accepted\":1}", status, body)
	}
	waitPending(t, e.Queue, 0)
	got, err := core.ListIssues(t.Context(), e.Data, project.ID)
	if err != nil {
		t.Fatalf("list issues: %v", err)
	}
	if len(got) != 1 || got[0].EventCount != 1 {
		t.Errorf("issues = %+v, want 1 with 1 Event", got)
	}
}

func TestIngestKeyIsRequiredAndValid(t *testing.T) {
	event := minimalEvent("0190b7a4-7c1e-7000-8000-000000000001")
	cases := []struct {
		name string
		key  func(t *testing.T, e *endpoint) string
		code string
	}{
		{
			name: "missing key",
			key:  func(*testing.T, *endpoint) string { return "" },
			code: "ingest_key_missing",
		},
		{
			name: "unknown key",
			key: func(t *testing.T, e *endpoint) string {
				createProject(t, e)
				return "not-a-key"
			},
			code: "ingest_key_invalid",
		},
		{
			name: "revoked key",
			key: func(t *testing.T, e *endpoint) string {
				project, key, err := e.Projects.Create(t.Context(), "checkout", "checkout")
				if err != nil {
					t.Fatalf("create project: %v", err)
				}
				if err := e.Projects.Revoke(t.Context(), project.ID, key.ID); err != nil {
					t.Fatalf("revoke key: %v", err)
				}
				return key.Key
			},
			code: "ingest_key_invalid",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEndpoint(t)

			status, body := postEvents(t, e, c.key(t, e), event)

			want := `{"error":{"code":"` + c.code + `",`
			if status != http.StatusUnauthorized || !strings.HasPrefix(body, want) {
				t.Errorf("response = %d %s, want 401 %s...", status, body, want)
			}
		})
	}
}

func TestRequestWithAnInvalidKeyIsRejectedWithoutReadingTheBody(t *testing.T) {
	e := newEndpoint(t)
	// The body never ends, so the response only arrives if the server
	// answers without reading it.
	body, writer := io.Pipe()
	t.Cleanup(func() { _ = writer.Close() })
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, e.URL, body)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("X-O11y-Ingest-Key", "not-a-key")

	res, err := e.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	_ = res.Body.Close()

	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", res.StatusCode)
	}
}

func TestInvalidEventRejectsTheWholeBatch(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	missingSDK := `{"event_id":"0190b7a4-7c1e-7000-8000-000000000002","timestamp":"2026-11-27T10:00:00.000Z","platform":"javascript","exceptions":[{"type":"TypeError"}]}`

	status, body := postEvents(t, e, key, minimalEvent("0190b7a4-7c1e-7000-8000-000000000001"), missingSDK)

	want := `{"error":{"code":"invalid_event","message":"the batch has invalid Events","details":[{"index":1,"message":"sdk.name and sdk.version are required"}]}}`
	if status != http.StatusBadRequest || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want 400 %s", status, body, want)
	}
	if got := e.Queue.Pending(); got != 0 {
		t.Errorf("pending = %d, want 0", got)
	}
}

func TestValidFixturesAreAccepted(t *testing.T) {
	for _, f := range loadFixtures(t, "valid") {
		t.Run(f.Name, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			status, body := postBody(t, e, key, string(f.Body))

			if status != http.StatusAccepted {
				t.Errorf("response = %d %s, want 202", status, body)
			}
		})
	}
}

func TestInvalidFixturesAreRejectedWithTheirCode(t *testing.T) {
	for _, f := range loadFixtures(t, "invalid") {
		t.Run(f.Name, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			status, body := postBody(t, e, key, string(f.Body))

			var got struct {
				Error struct {
					Code    string `json:"code"`
					Details []struct {
						Index int `json:"index"`
					} `json:"details"`
				} `json:"error"`
			}
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("response = %d %s, want a JSON error", status, body)
			}
			if status != http.StatusBadRequest || got.Error.Code != f.Code {
				t.Errorf("response = %d %s, want 400 %s", status, body, f.Code)
			}
			var indexes []int
			for _, d := range got.Error.Details {
				indexes = append(indexes, d.Index)
			}
			var want []int
			if f.Index != nil {
				want = []int{*f.Index}
			}
			if !reflect.DeepEqual(indexes, want) {
				t.Errorf("details indexes = %v, want %v; body: %s", indexes, want, body)
			}
			if got := e.Queue.Pending(); got != 0 {
				t.Errorf("pending = %d, want 0", got)
			}
		})
	}
}

func TestIngestKeyMayGoInTheQuery(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)

	res, body := send(t, e, request{Query: "ingest_key=" + key, Body: batchOf(1)})

	if res.StatusCode != http.StatusAccepted {
		t.Errorf("response = %d %s, want 202", res.StatusCode, body)
	}
}

func TestDifferentKeysInHeaderAndQueryConflict(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	_, other := createProject(t, e)

	res, body := send(t, e, request{
		Query:   "ingest_key=" + other,
		Headers: map[string]string{"X-O11y-Ingest-Key": key},
		Body:    batchOf(1),
	})

	assertError(t, res, body, http.StatusBadRequest, "ingest_key_conflict")
}

func TestSameKeyInHeaderAndQueryIsAccepted(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)

	res, body := send(t, e, request{
		Query:   "ingest_key=" + key,
		Headers: map[string]string{"X-O11y-Ingest-Key": key},
		Body:    batchOf(1),
	})

	if res.StatusCode != http.StatusAccepted {
		t.Errorf("response = %d %s, want 202", res.StatusCode, body)
	}
}

func TestContentTypes(t *testing.T) {
	cases := []struct {
		contentType string
		status      int
	}{
		{"application/json", http.StatusAccepted},
		{"application/json; charset=utf-8", http.StatusAccepted},
		{"text/plain", http.StatusAccepted},
		{"text/plain;charset=UTF-8", http.StatusAccepted},
		{"application/x-www-form-urlencoded", http.StatusUnsupportedMediaType},
		{"application/xml", http.StatusUnsupportedMediaType},
	}

	for _, c := range cases {
		t.Run(c.contentType, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			res, body := send(t, e, request{
				Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Type": c.contentType},
				Body:    batchOf(1),
			})

			if c.status == http.StatusAccepted {
				if res.StatusCode != c.status {
					t.Errorf("response = %d %s, want 202", res.StatusCode, body)
				}
				return
			}
			assertError(t, res, body, c.status, "unsupported_media_type")
		})
	}
}

func TestGzipBodyIsAccepted(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	raw, _ := io.ReadAll(batchOf(2))

	res, body := send(t, e, request{
		Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Encoding": "gzip"},
		Body:    bytes.NewReader(compress(t, raw)),
	})

	if res.StatusCode != http.StatusAccepted || strings.TrimSpace(body) != `{"accepted":2}` {
		t.Errorf("response = %d %s, want 202 {\"accepted\":2}", res.StatusCode, body)
	}
}

func TestUnsupportedContentEncodingIsRejected(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)

	res, body := send(t, e, request{
		Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Encoding": "br"},
		Body:    batchOf(1),
	})

	assertError(t, res, body, http.StatusUnsupportedMediaType, "unsupported_media_type")
}

func TestPreflightAllowsAnyOriginWithoutCredentials(t *testing.T) {
	e := newEndpoint(t)

	res, body := send(t, e, request{
		Method: http.MethodOptions,
		Headers: map[string]string{
			"Origin":                         "https://shop.example.com",
			"Access-Control-Request-Method":  "POST",
			"Access-Control-Request-Headers": "content-type, x-o11y-ingest-key",
		},
	})

	if res.StatusCode != http.StatusNoContent {
		t.Errorf("status = %d %s, want 204", res.StatusCode, body)
	}
	if got := res.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
	if got := res.Header.Get("Access-Control-Allow-Credentials"); got != "" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want none", got)
	}
	allowed := strings.ToLower(res.Header.Get("Access-Control-Allow-Headers"))
	for _, header := range []string{"content-type", "content-encoding", "x-o11y-ingest-key"} {
		if !strings.Contains(allowed, header) {
			t.Errorf("Access-Control-Allow-Headers = %q, want it to hold %s", allowed, header)
		}
	}
}

func TestEveryResponseAllowsAnyOrigin(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)

	accepted, _ := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(1)})
	rejected, _ := send(t, e, request{Body: batchOf(1)})

	for _, res := range []*http.Response{accepted, rejected} {
		if got := res.Header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("%d: Access-Control-Allow-Origin = %q, want *", res.StatusCode, got)
		}
	}
}

func TestGzipBombIsRejected(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	// 64 MiB of spaces compress to about 64 KiB.
	bomb := compress(t, bytes.Repeat([]byte(" "), 64<<20))

	res, body := send(t, e, request{
		Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Encoding": "gzip"},
		Body:    bytes.NewReader(bomb),
	})

	assertError(t, res, body, http.StatusRequestEntityTooLarge, "payload_too_large")
}

func TestBodyOverTheSentLimitIsRejected(t *testing.T) {
	cases := []struct {
		name     string
		encoding string
		body     []byte
	}{
		// Random hex barely compresses, so the gzip body stays over 256 KiB.
		{"gzip", "gzip", compress(t, []byte(randomHex(t, 600<<10)))},
		{"identity", "", bytes.Repeat([]byte(" "), 300<<10)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			res, body := send(t, e, request{
				Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Encoding": c.encoding},
				Body:    bytes.NewReader(c.body),
			})

			assertError(t, res, body, http.StatusRequestEntityTooLarge, "payload_too_large")
		})
	}
}

func TestEventOverTheSerializedLimitIsRejected(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	// extra stays under its own 16 KiB, but the raw_stack of the Event
	// takes it past 128 KiB.
	large := `{
		"event_id": "0190b7a4-7c1e-7000-8000-000000000002",
		"timestamp": "2026-11-27T10:00:00.000Z",
		"platform": "javascript",
		"sdk": {"name": "o11y-js", "version": "0.1.0"},
		"exceptions": [{"type": "TypeError", "raw_stack": "` + strings.Repeat("a", 130<<10) + `"}]
	}`
	raw := `{"events":[` + minimalEvent("0190b7a4-7c1e-7000-8000-000000000001") + `,` + large + `]}`

	res, body := send(t, e, request{
		Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Encoding": "gzip"},
		Body:    bytes.NewReader(compress(t, []byte(raw))),
	})

	assertError(t, res, body, http.StatusRequestEntityTooLarge, "payload_too_large")
	if !strings.Contains(body, `"index":1`) {
		t.Errorf("body = %s, want details with index 1", body)
	}
	if got := e.Queue.Pending(); got != 0 {
		t.Errorf("pending = %d, want 0", got)
	}
}

func TestProjectOverItsRateLimitIsRateLimited(t *testing.T) {
	// 1 Event/s allows a burst of 100 Events, one full batch.
	e := newEndpoint(t, withRateLimit(1))
	_, key := createProject(t, e)
	post(t, e, key, 100, http.StatusAccepted)

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(1)})

	assertError(t, res, body, http.StatusTooManyRequests, "rate_limited")
	if got := res.Header.Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want 1", got)
	}
}

func TestRateLimitedBatchConsumesNoTokens(t *testing.T) {
	e := newEndpoint(t, withRateLimit(1))
	_, key := createProject(t, e)
	post(t, e, key, 60, http.StatusAccepted)

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(50)})

	assertError(t, res, body, http.StatusTooManyRequests, "rate_limited")
	// 40 tokens are left, and 1 Event/s adds the 10 missing in 10 s.
	if got := res.Header.Get("Retry-After"); got != "10" {
		t.Errorf("Retry-After = %q, want 10", got)
	}
	post(t, e, key, 40, http.StatusAccepted)
}

func TestRateLimitOfAProjectDoesNotAffectAnother(t *testing.T) {
	e := newEndpoint(t, withRateLimit(1))
	_, noisy := createProject(t, e)
	_, quiet := createProject(t, e)
	post(t, e, noisy, 100, http.StatusAccepted)
	post(t, e, noisy, 1, http.StatusTooManyRequests)

	post(t, e, quiet, 100, http.StatusAccepted)
}

func TestProjectRateLimitOverridesTheDefault(t *testing.T) {
	e := newEndpoint(t)
	limited, limitedKey := createProject(t, e)
	_, defaultKey := createProject(t, e)
	limited.RateLimit = 1
	if _, err := e.Projects.Update(t.Context(), limited); err != nil {
		t.Fatalf("set rate limit: %v", err)
	}

	post(t, e, limitedKey, 100, http.StatusAccepted)
	post(t, e, limitedKey, 1, http.StatusTooManyRequests)
	// The default of 200 Events/s allows a burst of 1000.
	for range 10 {
		post(t, e, defaultKey, 100, http.StatusAccepted)
	}
}

func TestBacklogOverTheMaximumIsOverloaded(t *testing.T) {
	e := newEndpoint(t, withMaxPending(2))
	_, key := createProject(t, e)
	post(t, e, key, 2, http.StatusAccepted)

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(1)})

	assertOverloaded(t, res, body)
	if got := e.Queue.Pending(); got != 2 {
		t.Errorf("pending = %d, want 2", got)
	}
}

func TestStalledWriterIsOverloadedAndAcceptedEventsAreProcessed(t *testing.T) {
	e := newEndpoint(t, withProcess(), withRateLimit(1e6))
	project, key := createProject(t, e)
	// Holding the only write connection of ingest.db stalls the writer.
	stall, err := e.Database.Ingest.Write.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatalf("stall writer: %v", err)
	}

	const batches = 120
	type result struct {
		res  *http.Response
		body string
	}
	results := make([]result, batches)
	answered := make(chan struct{}, batches)
	var wg sync.WaitGroup
	for i := range batches {
		wg.Go(func() {
			res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: numberedBatch(i*10, 10)})
			results[i] = result{res, body}
			answered <- struct{}{}
		})
	}
	// Nothing is accepted while the writer stalls, so the first answer is a
	// refusal. Releasing the writer after a fixed delay would let a slow
	// machine send every batch too late to be refused.
	select {
	case <-answered:
	case <-time.After(timeout):
		t.Error("no batch was refused while the writer stalled")
	}
	if err := stall.Rollback(); err != nil {
		t.Fatalf("release writer: %v", err)
	}
	wg.Wait()

	var accepted, overloaded int
	for _, r := range results {
		switch r.res.StatusCode {
		case http.StatusAccepted:
			accepted += 10
		default:
			assertOverloaded(t, r.res, r.body)
			overloaded++
		}
	}
	if overloaded == 0 || accepted == 0 {
		t.Fatalf("accepted %d Events and overloaded %d batches, want both", accepted, overloaded)
	}
	waitPending(t, e.Queue, 0)
	if got := len(listEvents(t, e, project.ID)); got != accepted {
		t.Errorf("stored Events = %d, want the %d accepted", got, accepted)
	}
}

func TestFullDiskIsOverloaded(t *testing.T) {
	e := newEndpoint(t)
	_, key := createProject(t, e)
	// ingest.db cannot grow past the pages it has, as on a full disk.
	if _, err := e.Database.Ingest.Write.Exec("PRAGMA max_page_count = 1"); err != nil {
		t.Fatalf("limit ingest.db: %v", err)
	}

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: numberedBatch(0, 100)})

	assertOverloaded(t, res, body)
}

func TestRejectionsAreLoggedByProjectAndCode(t *testing.T) {
	logs := &syncBuffer{}
	e := newEndpoint(t, withRateLimit(1), withLogs(logs, time.Hour))
	project, key := createProject(t, e)
	post(t, e, key, 100, http.StatusAccepted)
	post(t, e, key, 50, http.StatusTooManyRequests)
	post(t, e, key, 50, http.StatusTooManyRequests)
	send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key, "Content-Type": "application/xml"}, Body: batchOf(1)})

	// Close logs what is left, so both rejections land in one record
	// whatever the timing.
	e.Handler.Close()
	record := waitRecord(t, logs, "ingest rejections")

	// Only refusals to retry later count: an invalid request is the SDK's
	// own error.
	want := []any{
		map[string]any{"project_id": project.ID, "code": "rate_limited", "count": float64(2)},
	}
	if got := record["rejections"]; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("rejections = %v, want %v", got, want)
	}
}

func TestNoRejectionsLogNothing(t *testing.T) {
	logs := &syncBuffer{}
	e := newEndpoint(t, withLogs(logs, 10*time.Millisecond))
	_, key := createProject(t, e)
	post(t, e, key, 1, http.StatusAccepted)

	time.Sleep(100 * time.Millisecond)

	if record := logs.find(t, "ingest rejections"); record != nil {
		t.Errorf("log record = %v, want none without rejections", record)
	}
}

func withProcess() option {
	return func(s *setup) { s.process = true }
}

func withProcessAfter(release <-chan struct{}) option {
	return func(s *setup) {
		s.process = true
		s.release = release
	}
}

func withRateLimit(rate float64) option {
	return func(s *setup) { s.config.RateLimit = rate }
}

func withMaxPending(n int) option {
	return func(s *setup) { s.config.MaxPending = n }
}

func withLogs(w io.Writer, interval time.Duration) option {
	return func(s *setup) {
		s.logs = w
		s.config.ReportInterval = interval
	}
}

func newEndpoint(t *testing.T, options ...option) *endpoint {
	t.Helper()

	var o setup
	for _, option := range options {
		option(&o)
	}
	logger := slog.New(slog.DiscardHandler)
	if o.logs != nil {
		logger = slog.New(slog.NewJSONHandler(o.logs, nil))
	}

	s := openDatabase(t, t.TempDir())
	changes := make(changeFeed, 1024)
	config := core.QueueConfig{DB: s.Ingest, Logger: logger}
	if o.process {
		process := core.PublishChanges(changes, core.NewProcess(logger), s.Data)
		config.Process = func(ctx context.Context, event []byte) error {
			if o.release != nil {
				<-o.release
			}
			return process(ctx, event)
		}
	}
	q, err := core.NewQueue(config)
	if err != nil {
		t.Fatalf("start queue: %v", err)
	}
	t.Cleanup(func() { _ = q.Close(context.Background()) })

	p := core.NewProjects(s.Data)
	o.config.Projects = p
	o.config.Queue = q
	o.config.Logger = logger
	handler := core.NewIngestHandler(o.config)
	t.Cleanup(handler.Close)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &endpoint{
		URL:      server.URL + core.Path,
		Client:   &http.Client{Timeout: timeout},
		Handler:  handler,
		Projects: p,
		Queue:    q,
		Changes:  changes,
		Database: s,
		Data:     s.Data,
	}
}

func createProject(t *testing.T, e *endpoint) (core.Project, string) {
	t.Helper()

	project, key, err := e.Projects.Create(t.Context(), "checkout", core.NewID())
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project, key.Key
}

func postEvents(t *testing.T, e *endpoint, key string, events ...string) (int, string) {
	t.Helper()

	return postBody(t, e, key, `{"events":[`+strings.Join(events, ",")+`]}`)
}

func postBody(t *testing.T, e *endpoint, key, body string) (int, string) {
	t.Helper()

	headers := map[string]string{}
	if key != "" {
		headers["X-O11y-Ingest-Key"] = key
	}
	res, got := send(t, e, request{Headers: headers, Body: strings.NewReader(body)})
	return res.StatusCode, got
}

func send(t *testing.T, e *endpoint, r request) (*http.Response, string) {
	t.Helper()

	method := r.Method
	if method == "" {
		method = http.MethodPost
	}
	url := e.URL
	if r.Query != "" {
		url += "?" + r.Query
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, r.Body)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for name, value := range r.Headers {
		if value == "" {
			req.Header.Del(name)
			continue
		}
		req.Header.Set(name, value)
	}

	res, err := e.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, string(got)
}

func minimalEvent(id string) string {
	return fmt.Sprintf(`{
		"event_id": %q,
		"timestamp": "2026-11-27T10:00:00.000Z",
		"platform": "javascript",
		"sdk": {"name": "o11y-js", "version": "0.1.0"},
		"exceptions": [{"type": "TypeError", "message": "x is undefined"}]
	}`, id)
}

func loadFixtures(t *testing.T, kind string) []fixture {
	t.Helper()

	paths, err := filepath.Glob(filepath.Join(fixturesDir, kind, "*.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("find %s fixtures: %v", kind, err)
	}
	fixtures := make([]fixture, len(paths))
	for i, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read fixture: %v", err)
		}
		if err := json.Unmarshal(content, &fixtures[i]); err != nil {
			t.Fatalf("decode fixture %s: %v", path, err)
		}
		fixtures[i].Name = strings.TrimSuffix(filepath.Base(path), ".json")
	}
	return fixtures
}

func eventID(n int) string {
	return fmt.Sprintf("0190b7a4-7c1e-7000-8000-%012d", n)
}

func assertError(t *testing.T, res *http.Response, body string, status int, code string) {
	t.Helper()

	var got struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || res.StatusCode != status || got.Error.Code != code {
		t.Errorf("response = %d %s, want %d %s", res.StatusCode, body, status, code)
	}
}

func batchOf(n int) io.Reader {
	events := make([]string, n)
	for i := range events {
		events[i] = minimalEvent(eventID(i + 1))
	}
	return strings.NewReader(`{"events":[` + strings.Join(events, ",") + `]}`)
}

func compress(t *testing.T, raw []byte) []byte {
	t.Helper()

	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(raw); err != nil {
		t.Fatalf("compress: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("compress: %v", err)
	}
	return b.Bytes()
}

func randomHex(t *testing.T, n int) string {
	t.Helper()

	b := make([]byte, n/2)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("read random: %v", err)
	}
	return hex.EncodeToString(b)
}

func post(t *testing.T, e *endpoint, key string, n, status int) {
	t.Helper()

	res, body := send(t, e, request{Headers: map[string]string{"X-O11y-Ingest-Key": key}, Body: batchOf(n)})
	if res.StatusCode != status {
		t.Fatalf("batch of %d: response = %d %s, want %d", n, res.StatusCode, body, status)
	}
}

func numberedBatch(first, n int) *strings.Reader {
	events := make([]string, n)
	for i := range events {
		events[i] = minimalEvent(eventID(first + i + 1))
	}
	return strings.NewReader(`{"events":[` + strings.Join(events, ",") + `]}`)
}

func assertOverloaded(t *testing.T, res *http.Response, body string) {
	t.Helper()

	assertError(t, res, body, http.StatusServiceUnavailable, "ingest_overloaded")
	if got := res.Header.Get("Retry-After"); got != "5" {
		t.Errorf("Retry-After = %q, want 5", got)
	}
}

func waitRecord(t *testing.T, logs *syncBuffer, msg string) map[string]any {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if record := logs.find(t, msg); record != nil {
			return record
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no %q log record", msg)
	return nil
}
