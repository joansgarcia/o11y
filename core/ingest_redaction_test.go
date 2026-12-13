package core_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/joansgarcia/o11y/core"
)

func TestRedactionIsStoredAtEveryLevel(t *testing.T) {
	const r = core.RedactionMarker
	cases := []struct {
		name          string
		terms         []string
		input, output object
	}{
		{
			name: "sensitive keys in extra, tags, contexts and Breadcrumb data",
			input: protocolEvent(1,
				set("extra", object{"user_password": "hunter2", "X-Api-Key": "abc123", "order": 42, "nested": object{"Session-Id": "s-1", "list": []any{object{"token": "t-1", "plan": "pro"}}, "Private_Key": object{"pem": "---"}}}),
				set("tags", object{"auth_header": "x", "plan": "pro"}),
				set("contexts", object{"browser": object{"name": "chrome", "cookie": "a=b"}}),
				set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:59.000Z", "type": "http", "data": object{"csrf": "x", "status": 200}}}),
			),
			output: protocolEvent(1,
				set("extra", object{"user_password": r, "X-Api-Key": r, "order": 42, "nested": object{"Session-Id": r, "list": []any{object{"token": r, "plan": "pro"}}, "Private_Key": r}}),
				set("tags", object{"auth_header": r, "plan": "pro"}),
				set("contexts", object{"browser": object{"name": "chrome", "cookie": r}}),
				set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:59.000Z", "type": "http", "data": object{"csrf": r, "status": 200}}}),
			),
		},
		{
			name: "URLs in request, Breadcrumbs and extra",
			input: protocolEvent(1,
				set("request", object{"url": "https://ann:pa55@shop.example.com/cart?token=abc&page=2#top", "method": "GET"}),
				set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:59.000Z", "type": "http", "message": "GET https://bob:s3cret@api.example.com/v1", "data": object{"url": "https://api.example.com/v1?session_id=xyz&q=1"}}}),
				set("extra", object{"callback": "https://hooks.example.com/notify?secret=s&id=7"}),
			),
			output: protocolEvent(1,
				set("request", object{"url": "https://" + r + "@shop.example.com/cart?token=" + r + "&page=2#top", "method": "GET"}),
				set("breadcrumbs", []any{object{"timestamp": "2026-11-27T09:59:59.000Z", "type": "http", "message": "GET https://" + r + "@api.example.com/v1", "data": object{"url": "https://api.example.com/v1?session_id=" + r + "&q=1"}}}),
				set("extra", object{"callback": "https://hooks.example.com/notify?secret=" + r + "&id=7"}),
			),
		},
		{
			name:   "the terms of the Project",
			terms:  []string{"order-ref"},
			input:  protocolEvent(1, set("extra", object{"order_ref": "A-1", "OrderRef2": "B-2", "total": 10}), set("tags", object{"orderref": "x"})),
			output: protocolEvent(1, set("extra", object{"order_ref": r, "OrderRef2": r, "total": 10}), set("tags", object{"orderref": r})),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEndpoint(t, withProcess())
			project, key := createProject(t, e)
			if c.terms != nil {
				project.RedactionTerms = c.terms
				if _, err := e.Projects.Update(t.Context(), project); err != nil {
					t.Fatalf("add terms: %v", err)
				}
			}

			if status, body := postEvents(t, e, key, encode(c.input)); status != 202 {
				t.Fatalf("response = %d %s, want 202", status, body)
			}

			waitPending(t, e.Queue, 0)
			stored := listEvents(t, e, project.ID)
			if len(stored) != 1 {
				t.Fatalf("stored Events = %d, want 1", len(stored))
			}
			got, want := generic(t, stored[0].Event), generic(t, decodeEvent(t, json.RawMessage(encode(c.output))))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("stored Event =\n%s\nwant\n%s", encode(got), encode(want))
			}
		})
	}
}

func TestProjectTermsApplyOnlyToNewEvents(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	withRef := func(n int) string {
		return strings.Replace(minimalEvent(eventID(n)), `"platform"`, `"extra": {"order_ref": "A-1"}, "platform"`, 1)
	}
	postEvents(t, e, key, withRef(1))
	waitPending(t, e.Queue, 0)

	project.RedactionTerms = []string{"orderref"}
	if _, err := e.Projects.Update(t.Context(), project); err != nil {
		t.Fatalf("add terms: %v", err)
	}
	postEvents(t, e, key, withRef(2))
	waitPending(t, e.Queue, 0)

	stored := listEvents(t, e, project.ID)
	if len(stored) != 2 {
		t.Fatalf("stored Events = %d, want 2", len(stored))
	}
	if got := string(stored[0].Event.Extra); got != `{"order_ref":"A-1"}` {
		t.Errorf("Event stored before the term: extra = %s, want it as sent", got)
	}
	if got := string(stored[1].Event.Extra); got != `{"order_ref":"[redacted]"}` {
		t.Errorf("Event stored after the term: extra = %s, want it redacted", got)
	}
}

func TestQueuedEventIsAlreadyRedacted(t *testing.T) {
	logs := &syncBuffer{}
	e := newEndpoint(t, withLogs(logs, 0))
	_, key := createProject(t, e)
	secrets := []string{"hunter2", "4111 1111 1111 1111", "pa55"}
	sensitive := strings.Replace(minimalEvent(eventID(1)), `"platform"`, `
		"extra": {"password": "hunter2", "note": "card 4111 1111 1111 1111"},
		"request": {"url": "https://ann:pa55@shop.example.com/cart"},
		"platform"`, 1)

	if status, body := postEvents(t, e, key, sensitive); status != 202 {
		t.Fatalf("response = %d %s, want 202", status, body)
	}

	var queued string
	if err := e.Database.Ingest.Read.QueryRow("SELECT CAST(payload AS TEXT) FROM queue").Scan(&queued); err != nil {
		t.Fatalf("read queue: %v", err)
	}
	for _, secret := range secrets {
		if strings.Contains(queued, secret) {
			t.Errorf("queued Event holds %q: %s", secret, queued)
		}
		if strings.Contains(logs.String(), secret) {
			t.Errorf("logs hold %q", secret)
		}
	}
	// The client of the test connects from 127.0.0.1.
	if strings.Contains(queued, "127.0.0.1") {
		t.Errorf("queued Event holds the IP of the client: %s", queued)
	}
}

func TestKeyNamesAreMatchedIgnoringCaseDashesAndUnderscores(t *testing.T) {
	cases := []struct {
		key       string
		sensitive bool
	}{
		{"X-Api-Key", true},
		{"user_password", true},
		{"PASSWD", true},
		{"set-cookie", true},
		{"x_csrf_token", true},
		{"Private-Key", true},
		{"author", true}, // a false positive the rules accept
		{"plan", false},
		{"email", false},
		{"api", false},
	}

	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			got := core.Redact(core.RawEvent{Tags: map[string]string{c.key: "value"}}, nil)

			if redacted := got.Tags[c.key] == core.RedactionMarker; redacted != c.sensitive {
				t.Errorf("tag %s = %q, want redacted %t", c.key, got.Tags[c.key], c.sensitive)
			}
		})
	}
}

func TestFragmentsAreRedactedInMessages(t *testing.T) {
	cases := []struct {
		name, message, want string
	}{
		{"card passing Luhn", "card 4111111111111111 declined", "card [redacted] declined"},
		{"card grouped by spaces", "card 4111 1111 1111 1111 declined", "card [redacted] declined"},
		{"card grouped by dashes", "card 5555-5555-5555-4444", "card [redacted]"},
		{"number failing Luhn", "order 4111111111111112", "order 4111111111111112"},
		{"number too short", "order 411111111111", "order 411111111111"},
		{"Bearer token", "header Bearer abc.DEF-123=", "header Bearer [redacted]"},
		{"JWT", "token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2ln here", "token [redacted] here"},
		{"userinfo", "GET https://ann:pa55@api.example.com/x", "GET https://[redacted]@api.example.com/x"},
		{"user without password", "GET https://ann@api.example.com/x", "GET https://ann@api.example.com/x"},
		{"email and IP", "ann@example.com from 10.0.0.1", "ann@example.com from 10.0.0.1"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := core.RawEvent{Exceptions: []core.Exception{{Type: "Error", Message: c.message}}}

			got := core.Redact(e, nil)

			if got.Exceptions[0].Message != c.want {
				t.Errorf("message = %q, want %q", got.Exceptions[0].Message, c.want)
			}
		})
	}
}

func TestSensitiveValuesOfURLsAreRedacted(t *testing.T) {
	cases := []struct {
		name, url, want string
	}{
		{"query and fragment", "https://shop.example.com/a?Access_Token=x&page=2&pwd=&q=%20#token=y", "https://shop.example.com/a?Access_Token=[redacted]&page=2&pwd=[redacted]&q=[redacted]#token=[redacted]"},
		{"fragment without a query", "/cb#access_token=abc&state=1", "/cb#access_token=[redacted]&state=1"},
		{"route in the fragment", "/#/session?page=2&token=abc", "/#/session?page=2&token=[redacted]"},
		{"encoded name", "/cart?to%6ben=abc", "/cart?to%6ben=[redacted]"},
		{"userinfo without a scheme", "//ann:pa55@shop.example.com/cart", "//[redacted]@shop.example.com/cart"},
		{"URL inside another", "/login?next=/cart?token=abc&page=2", "/login?next=/cart?token=[redacted]&page=2"},
		{"encoded URL inside another", "/login?next=%2Fcart%3Fid%3D7%26token%3Dabc&page=2", "/login?next=%2Fcart%3Fid%3D7%26token%3D%5Bredacted%5D&page=2"},
		{"value with separators", "/cart?token=a?b=c%26d&page=2", "/cart?token=[redacted]&page=2"},
		{"nothing sensitive", "/session?next=%2fcart%3fid%3d7&z=a+b&bad=%zz%3F#top", "/session?next=%2fcart%3fid%3d7&z=a+b&bad=%zz%3F#top"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := core.RawEvent{Request: &core.Request{URL: c.url}}

			got := core.Redact(e, []string{"q"})

			if got.Request.URL != c.want {
				t.Errorf("url = %q, want %q", got.Request.URL, c.want)
			}
		})
	}
}

func TestProtectedFieldsAreNeverRedacted(t *testing.T) {
	inApp := true
	e := core.RawEvent{
		EventID:     "0190b7a4-7c1e-7000-8000-000000000001",
		Platform:    "token",
		SDK:         core.SDK{Name: "secret", Version: "4111111111111111"},
		Level:       core.LevelError,
		Environment: "password",
		Release:     "Bearer abc",
		GroupKey:    []string{"4111111111111111", "Bearer abc"},
		Exceptions: []core.Exception{{
			Type:   "Bearer abc",
			Frames: []core.Frame{{Function: "Bearer abc", Filename: "https://ann:pw@x.com/a.js?token=1", InApp: &inApp}},
		}},
	}

	got := core.Redact(e, nil)

	if got.Platform != e.Platform || got.SDK != e.SDK || got.Environment != e.Environment || got.Release != e.Release {
		t.Errorf("Event = %+v, want platform, sdk, environment and release as sent", got)
	}
	if got.GroupKey[0] != e.GroupKey[0] || got.GroupKey[1] != e.GroupKey[1] {
		t.Errorf("group_key = %v, want %v", got.GroupKey, e.GroupKey)
	}
	if got.Exceptions[0].Type != "Bearer abc" || got.Exceptions[0].Frames[0] != e.Exceptions[0].Frames[0] {
		t.Errorf("exception = %+v, want type and frames as sent", got.Exceptions[0])
	}
}

func TestRedactLeavesItsInputAsItIs(t *testing.T) {
	e := core.RawEvent{
		Tags:        map[string]string{"token": "t"},
		Exceptions:  []core.Exception{{Type: "Error", Message: "Bearer abc"}},
		Breadcrumbs: []core.Breadcrumb{{Message: "Bearer abc"}},
		Request:     &core.Request{URL: "https://a.com/?token=t"},
	}

	core.Redact(e, nil)

	if e.Tags["token"] != "t" || e.Exceptions[0].Message != "Bearer abc" || e.Breadcrumbs[0].Message != "Bearer abc" || e.Request.URL != "https://a.com/?token=t" {
		t.Errorf("input changed: %+v", e)
	}
}

func listEvents(t *testing.T, e *endpoint, projectID string) []core.Event {
	t.Helper()

	got, err := core.ListEvents(t.Context(), e.Data, projectID)
	if err != nil {
		t.Fatalf("list Events: %v", err)
	}
	return got
}

func decodeEvent(t *testing.T, body json.RawMessage) core.RawEvent {
	t.Helper()

	events, err := core.DecodeBatch([]byte(`{"events":[` + string(body) + `]}`))
	if err != nil {
		t.Fatalf("decode Event: %v", err)
	}
	return events[0]
}

// Compared as decoded JSON, so key order does not count.
func generic(t *testing.T, e core.RawEvent) any {
	t.Helper()

	encoded, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("encode Event: %v", err)
	}
	var v any
	if err := json.Unmarshal(encoded, &v); err != nil {
		t.Fatalf("decode Event: %v", err)
	}
	return v
}
