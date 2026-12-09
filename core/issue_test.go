package core_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
)

type changeRecorder struct {
	changes []core.Change
}

func (r *changeRecorder) Publish(change core.Change) {
	r.changes = append(r.changes, change)
}

func TestIssueKeepsItsAggregates(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	failure := exc("TypeError", "x", f("render", "src/app.js", 1, true))
	sent := []string{
		eventWith(1, failure, `"level": "warning"`, `"user": {"id": "ann"}`),
		eventWith(2, failure, `"level": "fatal"`, `"user": {"id": "bob"}`, `"environment": "staging"`),
		eventWith(3, failure, `"user": {"id": "ann"}`, `"release": "checkout@2.0.0"`),
		eventWith(4, failure),
	}
	for _, event := range sent {
		postEvents(t, e, key, event)
		waitPending(t, e.Queue, 0)
	}

	got := listIssues(t, e.Data, project.ID)
	if len(got) != 1 {
		t.Fatalf("Issues = %d, want 1 across Environments and Releases", len(got))
	}
	issue := got[0]
	if issue.EventCount != 4 || issue.Level != core.LevelFatal || issue.UserCount != 2 {
		t.Errorf("issue = %d Events, level %s, %d Users; want 4, fatal, 2", issue.EventCount, issue.Level, issue.UserCount)
	}
	stored := listEvents(t, e, project.ID)
	first, last := stored[0].ReceivedAt, stored[len(stored)-1].ReceivedAt
	if !issue.FirstSeen.Equal(first) || !issue.LastSeen.Equal(last) || !last.After(first) {
		t.Errorf("seen = %s – %s, want the received_at of the first and last Events, %s – %s", issue.FirstSeen, issue.LastSeen, first, last)
	}
	if issue.Status != core.StatusOpen || issue.Title != "TypeError: x" || issue.Culprit != "render @ src/app.js" {
		t.Errorf("issue = %+v, want open with the title and culprit of its first Event", issue)
	}
}

func TestCulpritOfAnAnonymousFunctionIsItsFile(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)

	postEvents(t, e, key, eventWith(1, exc("TypeError", "x",
		f("dispatch", "node_modules/react/index.js", 1, false),
		f("<anonymous>", "src/app.js", 2, true))))
	waitPending(t, e.Queue, 0)

	if got := listIssues(t, e.Data, project.ID)[0].Culprit; got != "src/app.js" {
		t.Errorf("culprit = %q, want src/app.js", got)
	}
}

func TestResentEventDoesNotCountAgain(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	sent := eventWith(1, exc("TypeError", "x"), `"user": {"id": "ann"}`)

	for range 2 {
		if status, body := postEvents(t, e, key, sent); status != 202 || strings.TrimSpace(body) != `{"accepted":1}` {
			t.Fatalf("response = %d %s, want 202 {\"accepted\":1}", status, body)
		}
		waitPending(t, e.Queue, 0)
	}

	got := listIssues(t, e.Data, project.ID)
	if len(got) != 1 || got[0].EventCount != 1 || got[0].UserCount != 1 {
		t.Errorf("issues = %+v, want 1 with 1 Event and 1 User", got)
	}
}

func TestEventForAResolvedIssueIsARegression(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	postEvents(t, e, key, eventWith(1, exc("TypeError", "x")))
	waitPending(t, e.Queue, 0)
	resolved := listIssues(t, e.Data, project.ID)[0]
	setStatus(t, e, resolved.ID, core.StatusResolved)

	postEvents(t, e, key, eventWith(2, exc("TypeError", "x")))
	waitPending(t, e.Queue, 0)

	got := listIssues(t, e.Data, project.ID)
	if len(got) != 1 || got[0].ID != resolved.ID {
		t.Fatalf("issues = %+v, want the resolved one", got)
	}
	issue := got[0]
	if issue.Status != core.StatusOpen || issue.EventCount != 2 {
		t.Errorf("issue = %s with %d Events, want open with 2", issue.Status, issue.EventCount)
	}
	if issue.RegressedAt.IsZero() || !issue.StatusChangedAt.Equal(issue.RegressedAt) || !issue.RegressedAt.Equal(issue.LastSeen) {
		t.Errorf("regressed_at = %s, status_changed_at = %s, want both at the last Event, %s", issue.RegressedAt, issue.StatusChangedAt, issue.LastSeen)
	}
	waitChange(t, e.Changes, core.IssueRegressed, issue.ID)
}

func TestIgnoredIssueKeepsCountingWithoutRegression(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	postEvents(t, e, key, eventWith(1, exc("TypeError", "x"), `"level": "warning"`))
	waitPending(t, e.Queue, 0)
	ignored := listIssues(t, e.Data, project.ID)[0]
	setStatus(t, e, ignored.ID, core.StatusIgnored)
	ignored = listIssues(t, e.Data, project.ID)[0]

	postEvents(t, e, key, eventWith(2, exc("TypeError", "x"), `"level": "fatal"`))
	waitPending(t, e.Queue, 0)

	issue := listIssues(t, e.Data, project.ID)[0]
	if issue.Status != core.StatusIgnored || issue.EventCount != 2 || issue.Level != core.LevelFatal {
		t.Errorf("issue = %s with %d Events, level %s; want ignored with 2, fatal", issue.Status, issue.EventCount, issue.Level)
	}
	if !issue.RegressedAt.IsZero() || !issue.StatusChangedAt.Equal(ignored.StatusChangedAt) {
		t.Errorf("regressed_at = %s, status_changed_at = %s; want no Regression", issue.RegressedAt, issue.StatusChangedAt)
	}
	waitChange(t, e.Changes, core.IssueUpdated, issue.ID)
}

func TestFirstEventOfAnIssueIsACreation(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)

	postEvents(t, e, key, eventWith(1, exc("TypeError", "x")))
	waitPending(t, e.Queue, 0)

	issue := listIssues(t, e.Data, project.ID)[0]
	waitChange(t, e.Changes, core.IssueCreated, issue.ID)
}

func TestManualTransitionsAreRecorded(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	postEvents(t, e, key, eventWith(1, exc("TypeError", "x")))
	waitPending(t, e.Queue, 0)
	created := listIssues(t, e.Data, project.ID)[0]
	if !created.StatusChangedAt.Equal(created.FirstSeen) || !created.ResolvedAt.IsZero() {
		t.Errorf("new issue: status_changed_at = %s, resolved_at = %s; want first_seen and none", created.StatusChangedAt, created.ResolvedAt)
	}

	setStatus(t, e, created.ID, core.StatusResolved)
	resolved := listIssues(t, e.Data, project.ID)[0]
	setStatus(t, e, created.ID, core.StatusIgnored)
	ignored := listIssues(t, e.Data, project.ID)[0]
	setStatus(t, e, created.ID, core.StatusOpen)
	opened := listIssues(t, e.Data, project.ID)[0]

	if resolved.Status != core.StatusResolved || resolved.ResolvedAt.IsZero() || !resolved.StatusChangedAt.Equal(resolved.ResolvedAt) {
		t.Errorf("resolved: %s at %s, changed at %s; want resolved now", resolved.Status, resolved.ResolvedAt, resolved.StatusChangedAt)
	}
	if ignored.Status != core.StatusIgnored || !ignored.StatusChangedAt.After(resolved.StatusChangedAt) || !ignored.ResolvedAt.Equal(resolved.ResolvedAt) {
		t.Errorf("ignored: %s, changed at %s, resolved at %s; want a later change that keeps resolved_at", ignored.Status, ignored.StatusChangedAt, ignored.ResolvedAt)
	}
	if opened.Status != core.StatusOpen || !opened.StatusChangedAt.After(ignored.StatusChangedAt) || !opened.RegressedAt.IsZero() {
		t.Errorf("opened: %s, changed at %s, regressed at %s; want open by hand, not a Regression", opened.Status, opened.StatusChangedAt, opened.RegressedAt)
	}
}

func TestUnknownStatusIsRefused(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	postEvents(t, e, key, eventWith(1, exc("TypeError", "x")))
	waitPending(t, e.Queue, 0)
	issue := listIssues(t, e.Data, project.ID)[0]

	if err := core.SetStatus(t.Context(), e.Data, issue.ID, "archived", time.Now()); err == nil {
		t.Error("set status archived = nil, want an error")
	}
	if err := core.SetStatus(t.Context(), e.Data, "0190b7a4-7c1e-7000-8000-000000000000", core.StatusResolved, time.Now()); err == nil {
		t.Error("set status of an unknown Issue = nil, want an error")
	}
}

func TestEventOfADeletedProjectIsDropped(t *testing.T) {
	release := make(chan struct{})
	logs := &syncBuffer{}
	e := newEndpoint(t, withProcessAfter(release), withLogs(logs, 0))
	deleted, deletedKey := createProject(t, e)
	kept, keptKey := createProject(t, e)
	postEvents(t, e, deletedKey, eventWith(1, exc("TypeError", "x")))
	postEvents(t, e, keptKey, eventWith(2, exc("TypeError", "x")))

	if err := e.Projects.Delete(t.Context(), deleted.ID, time.Now()); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	close(release)
	waitPending(t, e.Queue, 0)

	if got := listIssues(t, e.Data, kept.ID); len(got) != 1 {
		t.Errorf("issues of the kept Project = %d, want 1", len(got))
	}
	record := logs.find(t, "drop queued Event of a deleted Project")
	if record == nil || record["project_id"] != deleted.ID || record["event_id"] != eventID(1) {
		t.Errorf("log record = %v, want one with the Project and event_id", record)
	}
}

func TestEquivalentEventsShareAnIssue(t *testing.T) {
	dependency := f("dispatch", "https://cdn.example.com/node_modules/react/index.js", 10, false)
	cases := []struct {
		name          string
		first, second string
	}{
		{
			name:   "another line, column and message",
			first:  eventWith(1, exc("TypeError", "x is undefined", dependency, f("render", "src/app.js", 42, true))),
			second: eventWith(2, exc("TypeError", "y is undefined", dependency, f("render", "src/app.js", 50, true))),
		},
		{
			name:   "another bundler hash, host and query",
			first:  eventWith(1, exc("TypeError", "x", f("render", "https://a.example.com/assets/app-3f2a1b9c.js?v=1", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("render", "https://b.example.com/assets/app-9d8e7f6a.js#x", 1, true))),
		},
		{
			name:   "another directory above the last two segments",
			first:  eventWith(1, exc("TypeError", "x", f("charge", "/srv/app/src/billing/charge.js", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("charge", "file:///home/ci/build/billing/charge.js", 1, true))),
		},
		{
			name: "recursion of another depth",
			first: eventWith(1, exc("RangeError", "too deep",
				f("walk", "src/tree.js", 3, true), f("walk", "src/tree.js", 3, true), f("walk", "src/tree.js", 3, true), f("main", "src/index.js", 1, true))),
			second: eventWith(2, exc("RangeError", "too deep", f("walk", "src/tree.js", 3, true), f("main", "src/index.js", 1, true))),
		},
		{
			name:   "other dependency frames and frames without filename",
			first:  eventWith(1, exc("TypeError", "x", dependency, `{"function": "Promise.all"}`, f("render", "src/app.js", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("render", "src/app.js", 1, true))),
		},
		{
			name:   "anonymous function under another name for it",
			first:  eventWith(1, exc("TypeError", "x", f("", "src/app.js", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("<anonymous>", "src/app.js", 9, true))),
		},
		{
			name:   "no In-app frames: all frames, on other lines",
			first:  eventWith(1, exc("TypeError", "x", noInApp("fetch", "vendor/http.js", 3), noInApp("send", "vendor/api.js", 9))),
			second: eventWith(2, exc("TypeError", "y", noInApp("fetch", "vendor/http.js", 4), noInApp("send", "vendor/api.js", 12))),
		},
		{
			name:   "no frames: messages that differ in numbers and ids",
			first:  eventWith(1, exc("Error", "user 123 not found in 0190b7a4-7c1e-7000-8000-00000000000a")),
			second: eventWith(2, exc("Error", "user 456 not found in 0190b7a4-7c1e-7000-8000-00000000000b")),
		},
		{
			name:   "no frames: messages that differ only in a JWT",
			first:  eventWith(1, exc("Error", "bad token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnMQ")),
			second: eventWith(2, exc("Error", "bad token eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIyIn0.c2lnMg")),
		},
		{
			name:   "the same Custom Group Key over other stacks",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true)), `"group_key": ["checkout", "timeout"]`),
			second: eventWith(2, exc("RangeError", "y", f("pay", "src/pay.js", 1, true)), `"group_key": ["checkout", "timeout"]`),
		},
		{
			name: "the same chain of causes",
			first: eventWith(1, exc("Error", "save failed", f("save", "src/db.js", 1, true))+","+
				exc("TypeError", "x", f("encode", "src/codec.js", 4, true))),
			second: eventWith(2, exc("Error", "save failed again", f("save", "src/db.js", 7, true))+","+
				exc("TypeError", "y", f("encode", "src/codec.js", 9, true))),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := countIssues(t, c.first, c.second); got != 1 {
				t.Errorf("Issues = %d, want 1", got)
			}
		})
	}
}

func TestDifferentEventsGetDifferentIssues(t *testing.T) {
	cases := []struct {
		name          string
		first, second string
	}{
		{
			name:   "another type",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true))),
			second: eventWith(2, exc("RangeError", "x", f("render", "src/app.js", 1, true))),
		},
		{
			name:   "another In-app function",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("mount", "src/app.js", 1, true))),
		},
		{
			name:   "another In-app file",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true))),
			second: eventWith(2, exc("TypeError", "x", f("render", "src/cart.js", 1, true))),
		},
		{
			name:   "another cause",
			first:  eventWith(1, exc("Error", "x", f("save", "src/db.js", 1, true))+","+exc("TypeError", "x")),
			second: eventWith(2, exc("Error", "x", f("save", "src/db.js", 1, true))+","+exc("RangeError", "x")),
		},
		{
			name:   "no frames: other words in the message",
			first:  eventWith(1, exc("Error", "Failed to fetch")),
			second: eventWith(2, exc("Error", "Network down")),
		},
		{
			name:   "another Custom Group Key over the same stack",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true)), `"group_key": ["a"]`),
			second: eventWith(2, exc("TypeError", "x", f("render", "src/app.js", 1, true)), `"group_key": ["b"]`),
		},
		{
			name:   "a Custom Group Key against none",
			first:  eventWith(1, exc("TypeError", "x", f("render", "src/app.js", 1, true)), `"group_key": ["TypeError"]`),
			second: eventWith(2, exc("TypeError", "x", f("render", "src/app.js", 1, true))),
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := countIssues(t, c.first, c.second); got != 2 {
				t.Errorf("Issues = %d, want 2", got)
			}
		})
	}
}

func TestStoredEventExplainsItsGroupKey(t *testing.T) {
	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	sent := []string{
		eventWith(1, exc("TypeError", "x",
			f("dispatch", "node_modules/react/index.js", 1, false),
			f("render", "https://app.example.com/assets/js/app-3f2a1b9c.js", 2, true),
			f("", "/srv/src/util.js", 3, true))),
		eventWith(2, exc("Error", "user 42 not found")),
		eventWith(3, exc("Error", "x"), `"group_key": ["checkout", "timeout"]`),
	}
	postEvents(t, e, key, sent...)
	waitPending(t, e.Queue, 0)

	want := map[string][]string{
		eventID(1): {"type: TypeError", "frame: render @ js/app-<hash>.js", "frame: src/util.js"},
		eventID(2): {"type: Error", "message: user <num> not found"},
		eventID(3): {"custom: checkout", "custom: timeout"},
	}
	stored := listEvents(t, e, project.ID)
	if len(stored) != len(want) {
		t.Fatalf("stored Events = %d, want %d", len(stored), len(want))
	}
	for _, got := range stored {
		id := got.Event.EventID
		if got.GroupingVersion != 1 || !reflect.DeepEqual(got.GroupComponents, want[id]) {
			t.Errorf("Event %s: grouping = %d %q, want 1 %q", id, got.GroupingVersion, got.GroupComponents, want[id])
		}
	}
}

func TestFilenamesAreNormalized(t *testing.T) {
	cases := []struct {
		filename, want string
	}{
		{"/srv/app/src/billing/charge.js", "billing/charge.js"},
		{"https://cdn.example.com/assets/app-3f2a1b9c.js?v=2#L1", "assets/app-<hash>.js"},
		{"https://cdn.example.com/static/js/main.a1b2c3d4e5.chunk.js", "js/main.<hash>.chunk.js"},
		{"file:///Users/ann/app/index.js", "app/index.js"},
		{`C:\app\src\index.js`, "src/index.js"},
		{"webpack://checkout/./src/cart.js", "src/cart.js"},
		{"app.js", "app.js"},
		{"https://cdn.example.com/assets/app.abcdefab.js", "assets/app.<hash>.js"},
		// Words without a digit that are not hex are not hashes, whatever
		// their length.
		{"src/controllers/checkout.js", "controllers/checkout.js"},
		{"src/components/MyComponent.js", "components/MyComponent.js"},
		{"https://example.com", ""},
	}

	for _, c := range cases {
		t.Run(c.filename, func(t *testing.T) {
			if got := core.NormalizeFilename(c.filename); got != c.want {
				t.Errorf("NormalizeFilename(%q) = %q, want %q", c.filename, got, c.want)
			}
		})
	}
}

func TestMessagesWithoutFramesAreNormalized(t *testing.T) {
	cases := []struct {
		message, want string
	}{
		{"user 42 not found", "message: user <num> not found"},
		{"order 0190b7a4-7c1e-7000-8000-000000000001 failed", "message: order <uuid> failed"},
		{"fetch https://api.example.com/v1/users?id=3 failed", "message: fetch <url> failed"},
		{"mail to ann@example.com bounced", "message: mail to <email> bounced"},
		{"Cannot read properties of undefined (reading 'id')", "message: Cannot read properties of undefined (reading <str>)"},
		{`unknown key "plan"`, "message: unknown key <str>"},
		{"can't connect after 3.5 s", "message: can't connect after <num> s"},
		{"object 0x7ffd5e8c at deadbeef12", "message: object <hex> at <hex>"},
		{"Script error.", "message: Script error."},
	}

	for _, c := range cases {
		t.Run(c.message, func(t *testing.T) {
			e := core.RawEvent{Exceptions: []core.Exception{{Type: "Error", Message: c.message}}}

			got := core.ComputeGroupKey(e).Components

			if want := []string{"type: Error", c.want}; !reflect.DeepEqual(got, want) {
				t.Errorf("components = %q, want %q", got, want)
			}
		})
	}
}

func TestEveryFrameCountsWithoutInAppFrames(t *testing.T) {
	inApp := false
	e := core.RawEvent{Exceptions: []core.Exception{{
		Type: "TypeError",
		Frames: []core.Frame{
			{Function: "fetch", Filename: "vendor/http.js", InApp: &inApp},
			{Function: "native"},
			{Function: "send", Filename: "vendor/api.js"},
		},
	}}}

	got := core.ComputeGroupKey(e)

	want := []string{"type: TypeError", "frame: fetch @ vendor/http.js", "frame: send @ vendor/api.js"}
	if got.Version != 1 || !reflect.DeepEqual(got.Components, want) {
		t.Errorf("group = %d %q, want 1 %q", got.Version, got.Components, want)
	}
}

func TestGroupKeyDependsOnlyOnTheComponents(t *testing.T) {
	inApp := true
	first := core.RawEvent{Exceptions: []core.Exception{{Type: "TypeError", Message: "x", Frames: []core.Frame{{Function: "a", Filename: "src/a.js", Lineno: 1, InApp: &inApp}}}}}
	second := core.RawEvent{Exceptions: []core.Exception{{Type: "TypeError", Message: "y", Frames: []core.Frame{{Function: "a", Filename: "src/a.js", Lineno: 9, InApp: &inApp}}}}}
	custom := core.RawEvent{GroupKey: []string{"type: TypeError", "frame: a @ src/a.js"}, Exceptions: first.Exceptions}

	if core.ComputeGroupKey(first).Hash != core.ComputeGroupKey(second).Hash {
		t.Error("Events with the same components have other Group Keys")
	}
	// The kind of each component counts, so a Custom Group Key never
	// collides with a computed one.
	if core.ComputeGroupKey(first).Hash == core.ComputeGroupKey(custom).Hash {
		t.Error("a Custom Group Key collides with a computed one")
	}
}

func TestFailedEventPublishesNothing(t *testing.T) {
	r := &changeRecorder{}
	errBusy := errors.New("database is busy")
	process := core.PublishChanges(r, func(context.Context, *core.DB, []byte) ([]core.Change, error) {
		return []core.Change{{Kind: core.IssueUpdated}}, errBusy
	}, nil)

	if err := process(t.Context(), []byte("a")); !errors.Is(err, errBusy) {
		t.Errorf("err = %v, want %v", err, errBusy)
	}

	if len(r.changes) > 0 {
		t.Errorf("published = %+v, want nothing", r.changes)
	}
}

func setStatus(t *testing.T, e *endpoint, issueID string, status core.Status) {
	t.Helper()

	// Each change gets a later time than the one before.
	time.Sleep(time.Millisecond)
	if err := core.SetStatus(t.Context(), e.Data, issueID, status, time.Now()); err != nil {
		t.Fatalf("set status %s: %v", status, err)
	}
}

func waitChange(t *testing.T, changes <-chan core.Change, kind core.ChangeKind, issueID string) {
	t.Helper()

	var got []core.Change
	deadline := time.After(timeout)
	for {
		select {
		case change := <-changes:
			got = append(got, change)
			if change.Kind == kind && change.Issue.ID == issueID {
				return
			}
		case <-deadline:
			t.Fatalf("changes = %+v, want %s of Issue %s", got, kind, issueID)
		}
	}
}

func f(function, filename string, lineno int, inApp bool) string {
	return fmt.Sprintf(`{"function": %q, "filename": %q, "lineno": %d, "colno": 7, "in_app": %t}`, function, filename, lineno, inApp)
}

func noInApp(function, filename string, lineno int) string {
	return fmt.Sprintf(`{"function": %q, "filename": %q, "lineno": %d}`, function, filename, lineno)
}

func exc(errType, message string, frames ...string) string {
	return fmt.Sprintf(`{"type": %q, "message": %q, "frames": [%s]}`, errType, message, strings.Join(frames, ","))
}

func countIssues(t *testing.T, events ...string) int {
	t.Helper()

	e := newEndpoint(t, withProcess())
	project, key := createProject(t, e)
	for _, event := range events {
		if status, body := postEvents(t, e, key, event); status != 202 {
			t.Fatalf("response = %d %s, want 202", status, body)
		}
	}
	waitPending(t, e.Queue, 0)
	return len(listIssues(t, e.Data, project.ID))
}

func eventWith(n int, exceptions string, fields ...string) string {
	members := append([]string{
		fmt.Sprintf(`"event_id": %q`, eventID(n)),
		`"timestamp": "2026-11-27T10:00:00.000Z"`,
		`"platform": "javascript"`,
		`"sdk": {"name": "o11y-js", "version": "0.1.0"}`,
		`"exceptions": [` + exceptions + `]`,
	}, fields...)
	return "{" + strings.Join(members, ",") + "}"
}
