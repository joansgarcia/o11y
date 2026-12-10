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
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
)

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

func TestValidBodiesAreAccepted(t *testing.T) {
	frame := func(i int) any {
		return object{"function": fmt.Sprintf("handler%d", i), "filename": "https://app.example.com/assets/app-3f2a1b.js", "lineno": 10, "colno": 5, "in_app": true}
	}
	crumb := func(i int) any {
		return object{"timestamp": fmt.Sprintf("2026-11-27T09:59:00.%03dZ", i), "type": "navigation", "message": fmt.Sprintf("step %d", i), "data": object{"from": "/cart", "to": "/checkout"}}
	}
	cases := []struct {
		name string
		body string
	}{
		{"an Event with only the required fields", batch(protocolEvent(1))},
		{"a batch of 100 Events", batch(times(100, func(i int) any { return protocolEvent(i + 1) })...)},
		{"a Breadcrumb with only timestamp and type", batch(protocolEvent(1, set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:00.000Z", "type": "console"}})))},
		{"100 Breadcrumbs with data", batch(protocolEvent(1, set("breadcrumbs", times(100, crumb))))},
		{"5 exceptions at their limits", batch(protocolEvent(1, set("exceptions", times(5, func(i int) any {
			return object{"type": fmt.Sprintf("Error%d", i), "message": strings.Repeat("m", 8192), "frames": times(100, frame), "raw_stack": "Error: m\n    at f (app.js:1:1)"}
		}))))},
		{"the context fields at their limits", batch(protocolEvent(1,
			set("environment", "staging"),
			set("release", "checkout@1.4.2"),
			set("tags", tags(50, strings.Repeat("v", 200))),
			set("contexts", object{"runtime": object{"name": "node"}, "os": object{"name": "macOS"}, "browser": object{"name": "chrome"}}),
			set("request", object{"url": "https://shop.example.com/cart", "method": "POST"}),
			set("user", object{"id": strings.Repeat("u", 200)}),
			set("extra", object{"payload": strings.Repeat("p", 16000)}),
		))},
		{"extra with any JSON inside", batch(protocolEvent(1, set("extra", object{"cart": object{"items": []any{1, 2.5, "three", nil, true}}, "empty": object{}})))},
		{"frames with every field optional", batch(protocolEvent(1, set("exceptions", []any{object{"type": "TypeError", "frames": []any{object{"filename": "app.js"}, object{"function": "f", "lineno": 0, "colno": 0}, object{}}}})))},
		{"a Custom Group Key at its limits", batch(
			protocolEvent(1, set("group_key", []any{"checkout"})),
			protocolEvent(2, set("group_key", times(10, func(int) any { return strings.Repeat("k", 200) }))),
		)},
		{"every level, handled and mechanism", batch(
			protocolEvent(1, set("level", "fatal"), set("handled", false), set("mechanism", "onerror")),
			protocolEvent(2, set("level", "error"), set("handled", false), set("mechanism", "unhandledrejection")),
			protocolEvent(3, set("level", "warning"), set("handled", false), set("mechanism", "uncaughtException")),
			protocolEvent(4, set("handled", true), set("mechanism", "manual")),
		)},
		{"thrown values that are not Errors", batch(
			protocolEvent(1, set("exceptions", []any{object{"type": "Error", "message": "x"}})),
			protocolEvent(2, set("exceptions", []any{object{"type": "Error", "message": "Script error."}})),
			protocolEvent(3, set("exceptions", []any{object{"type": "Error"}})),
		)},
		{"a +00:00 offset and an uppercase event_id", batch(
			protocolEvent(1, set("timestamp", "2026-11-27T10:00:00.123+00:00")),
			protocolEvent(2, set("event_id", strings.ToUpper(eventID(2)))),
		)},
		{"unknown fields at every level", batch(protocolEvent(1,
			set("sdk", object{"name": "o11y-js", "version": "0.1.0", "integrations": []any{"browser"}}),
			set("exceptions", []any{object{"type": "TypeError", "frames": []any{object{"filename": "app.js", "module": "app"}}, "kind": "x"}}),
			set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:00.000Z", "type": "console", "level": "info"}}),
			set("transaction", "checkout"),
		))},
		{"case variants of known fields", batch(protocolEvent(1,
			set("sdk", object{"name": "o11y-js", "version": "0.1.0", "Name": 1}),
			set("exceptions", []any{object{"type": "TypeError", "Type": 7, "FRAMES": "x"}}),
			set("Level", "bogus"),
			set("PLATFORM", 1),
			set("Exceptions", "x"),
		))},
		{"a case variant of events", encode(object{"events": []any{protocolEvent(1)}, "EVENTS": 1})},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			status, body := postBody(t, e, key, c.body)

			if status != http.StatusAccepted {
				t.Errorf("response = %d %s, want 202", status, body)
			}
		})
	}
}

func TestInvalidBodiesAreRejected(t *testing.T) {
	first := 0
	second := 1
	withException := func(fields object) func(object) {
		exception := object{"type": "TypeError", "message": "x is undefined"}
		maps.Copy(exception, fields)
		return set("exceptions", []any{exception})
	}
	withFrame := func(fields object) func(object) {
		frame := object{"function": "handler0", "filename": "app.js", "lineno": 10, "colno": 5, "in_app": true}
		maps.Copy(frame, fields)
		return withException(object{"frames": []any{frame}})
	}
	withCrumb := func(crumb object) func(object) {
		return set("breadcrumbs", []any{crumb})
	}
	cases := []struct {
		name  string
		body  string
		index *int
	}{
		{"no events", encode(object{"event": protocolEvent(1)}), nil},
		{"an empty batch", batch(), nil},
		{"101 Events", batch(times(101, func(i int) any { return protocolEvent(i + 1) })...), nil},
		{"a body that is not an object", encode([]any{protocolEvent(1)}), nil},
		{"an Event that is not an object", batch("event"), &first},
		{"a second Event that is invalid", batch(protocolEvent(1), protocolEvent(2, unset("exceptions"))), &second},
		{"event_id missing", batch(protocolEvent(1, unset("event_id"))), &first},
		{"event_id not a UUID", batch(protocolEvent(1, set("event_id", "0190b7a4-7c1e-7000-8000"))), &first},
		{"timestamp missing", batch(protocolEvent(1, unset("timestamp"))), &first},
		{"timestamp not RFC 3339", batch(protocolEvent(1, set("timestamp", "2026-11-27 10:00:00"))), &first},
		{"timestamp not in UTC", batch(protocolEvent(1, set("timestamp", "2026-11-27T11:00:00.000+01:00"))), &first},
		{"timestamp with an unknown offset", batch(protocolEvent(1, set("timestamp", "2026-11-27T10:00:00.000-00:00"))), &first},
		{"timestamp without milliseconds", batch(protocolEvent(1, set("timestamp", "2026-11-27T10:00:00Z"))), &first},
		{"platform missing", batch(protocolEvent(1, unset("platform"))), &first},
		{"platform not a string", batch(protocolEvent(1, set("platform", []any{"javascript"}))), &first},
		{"a required field that is null", batch(protocolEvent(1, set("platform", nil))), &first},
		{"sdk missing", batch(protocolEvent(1, unset("sdk"))), &first},
		{"sdk.version missing", batch(protocolEvent(1, set("sdk", object{"name": "o11y-js"}))), &first},
		{"level empty", batch(protocolEvent(1, set("level", ""))), &first},
		{"level unknown", batch(protocolEvent(1, set("level", "info"))), &first},
		{"mechanism empty", batch(protocolEvent(1, set("mechanism", ""))), &first},
		{"mechanism unknown", batch(protocolEvent(1, set("mechanism", "console"))), &first},
		{"handled not a boolean", batch(protocolEvent(1, set("handled", "yes"))), &first},
		{"no exceptions", batch(protocolEvent(1, set("exceptions", []any{}))), &first},
		{"6 exceptions", batch(protocolEvent(1, set("exceptions", times(6, func(int) any { return object{"type": "TypeError"} })))), &first},
		{"exception type missing", batch(protocolEvent(1, set("exceptions", []any{object{"message": "x"}}))), &first},
		{"exception message over 8192 characters", batch(protocolEvent(1, withException(object{"message": strings.Repeat("m", 8193)}))), &first},
		{"raw_stack not a string", batch(protocolEvent(1, withException(object{"raw_stack": []any{"at f"}}))), &first},
		{"101 frames", batch(protocolEvent(1, withException(object{"frames": times(101, func(int) any { return object{"filename": "app.js"} })}))), &first},
		{"lineno not an integer", batch(protocolEvent(1, withFrame(object{"lineno": "10"}))), &first},
		{"colno negative", batch(protocolEvent(1, withFrame(object{"colno": -1}))), &first},
		{"in_app not a boolean", batch(protocolEvent(1, withFrame(object{"in_app": 1}))), &first},
		{"environment not a string", batch(protocolEvent(1, set("environment", 1))), &first},
		{"release not a string", batch(protocolEvent(1, set("release", object{"version": "1.0"}))), &first},
		{"51 tags", batch(protocolEvent(1, set("tags", tags(51, "v")))), &first},
		{"a tag value over 200 characters", batch(protocolEvent(1, set("tags", object{"plan": strings.Repeat("v", 201)}))), &first},
		{"a tag value not a string", batch(protocolEvent(1, set("tags", object{"retries": 3}))), &first},
		{"a context not an object of strings", batch(protocolEvent(1, set("contexts", object{"os": "macOS"}))), &first},
		{"request.url not a string", batch(protocolEvent(1, set("request", object{"url": 42, "method": "GET"}))), &first},
		{"user.id missing", batch(protocolEvent(1, set("user", object{}))), &first},
		{"user.id over 200 characters", batch(protocolEvent(1, set("user", object{"id": strings.Repeat("u", 201)}))), &first},
		{"extra not an object", batch(protocolEvent(1, set("extra", []any{"a", "b"}))), &first},
		{"extra over 16384 bytes", batch(protocolEvent(1, set("extra", object{"payload": strings.Repeat("p", 16384)}))), &first},
		{"101 Breadcrumbs", batch(protocolEvent(1, set("breadcrumbs", times(101, func(int) any {
			return object{"timestamp": "2026-11-27T09:59:00.000Z", "type": "console"}
		})))), &first},
		{"Breadcrumb timestamp missing", batch(protocolEvent(1, withCrumb(object{"type": "console"}))), &first},
		{"Breadcrumb timestamp not in UTC", batch(protocolEvent(1, withCrumb(object{"timestamp": "2026-11-27T10:59:00.000+01:00", "type": "console"}))), &first},
		{"Breadcrumb timestamp without milliseconds", batch(protocolEvent(1, withCrumb(object{"timestamp": "2026-11-27T09:59:00Z", "type": "console"}))), &first},
		{"Breadcrumb type missing", batch(protocolEvent(1, withCrumb(object{"timestamp": "2026-11-27T09:59:00.000Z"}))), &first},
		{"Breadcrumb message over 1024 characters", batch(protocolEvent(1, withCrumb(object{"timestamp": "2026-11-27T09:59:00.000Z", "type": "console", "message": strings.Repeat("m", 1025)}))), &first},
		{"Breadcrumb data not an object", batch(protocolEvent(1, withCrumb(object{"timestamp": "2026-11-27T09:59:00.000Z", "type": "console", "data": "x"}))), &first},
		{"group_key empty", batch(protocolEvent(1, set("group_key", []any{}))), &first},
		{"group_key with 11 strings", batch(protocolEvent(1, set("group_key", times(11, func(i int) any { return fmt.Sprintf("k%d", i) })))), &first},
		{"group_key with an empty string", batch(protocolEvent(1, set("group_key", []any{""}))), &first},
		{"group_key with a string over 200 characters", batch(protocolEvent(1, set("group_key", []any{strings.Repeat("k", 201)}))), &first},
		{"group_key not an array", batch(protocolEvent(1, set("group_key", "checkout"))), &first},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEndpoint(t)
			_, key := createProject(t, e)

			status, body := postBody(t, e, key, c.body)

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
			if status != http.StatusBadRequest || got.Error.Code != "invalid_event" {
				t.Errorf("response = %d %s, want 400 invalid_event", status, body)
			}
			var indexes []int
			for _, d := range got.Error.Details {
				indexes = append(indexes, d.Index)
			}
			var want []int
			if c.index != nil {
				want = []int{*c.index}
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

// object is a JSON object of a request body, built in the test.
type object = map[string]any

// protocolEvent is the Event of minimalEvent, changed by change.
func protocolEvent(n int, change ...func(object)) object {
	e := object{
		"event_id":   eventID(n),
		"timestamp":  "2026-11-27T10:00:00.000Z",
		"platform":   "javascript",
		"sdk":        object{"name": "o11y-js", "version": "0.1.0"},
		"exceptions": []any{object{"type": "TypeError", "message": "x is undefined"}},
	}
	for _, c := range change {
		c(e)
	}
	return e
}

func set(key string, value any) func(object) {
	return func(e object) { e[key] = value }
}

func unset(key string) func(object) {
	return func(e object) { delete(e, key) }
}

func batch(events ...any) string {
	if events == nil {
		events = []any{}
	}
	return encode(object{"events": events})
}

func encode(v any) string {
	encoded, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func times(n int, item func(i int) any) []any {
	items := make([]any, n)
	for i := range items {
		items[i] = item(i)
	}
	return items
}

func tags(n int, value string) object {
	t := object{}
	for i := range n {
		t[fmt.Sprintf("tag%02d", i)] = value
	}
	return t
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
