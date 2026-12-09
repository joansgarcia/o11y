package apis_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
)

const purgedMessage = "deleted Project purged"

type projectItem struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Slug           string   `json:"slug"`
	RedactionTerms []string `json:"redaction_terms"`
	RateLimit      *float64 `json:"rate_limit"`
}

type keyItem struct {
	ID         string  `json:"id"`
	Label      string  `json:"label"`
	Key        string  `json:"key"`
	LastDigits string  `json:"last_digits"`
	LastUsedAt *string `json:"last_used_at"`
}

type issueSummary struct {
	ProjectID  string `json:"project_id"`
	EventCount int    `json:"event_count"`
}

func TestCreatedProjectAcceptsEventsWithItsDefaultKey(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)

	_, key := createProject(t, a, cookie, "Checkout", "checkout")
	status, body := ingest(t, a, key.Key, 1)

	if status != http.StatusAccepted {
		t.Errorf("ingest = %d %s, want 202", status, body)
	}
	if key.Label != "default" || !strings.HasPrefix(key.Key, "o11y_") {
		t.Errorf("key = %+v, want label default and a o11y_ prefix", key)
	}
}

func TestRevokedKeyIsRejectedOnTheNextIngest(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1)

	res, body := a.send(t, http.MethodDelete, "/api/projects/"+project.ID+"/keys/"+key.ID, nil, cookie)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke = %d %s, want 204", res.StatusCode, body)
	}
	status, body := ingest(t, a, key.Key, 2)

	if status != http.StatusUnauthorized {
		t.Errorf("ingest = %d %s, want 401", status, body)
	}
}

func TestEditedRateLimitAppliesToTheNextEvents(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1000)

	res, body := a.send(t, http.MethodPut, "/api/projects/"+project.ID, map[string]any{"name": "Checkout", "slug": "checkout", "rate_limit": 1}, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update = %d %s, want 200", res.StatusCode, body)
	}
	// A rate of 1 Event/s allows a burst of one full batch.
	ingestBody(t, a, key.Key, batchOf(100))
	status, body := ingest(t, a, key.Key, 100)

	if status != http.StatusTooManyRequests {
		t.Errorf("ingest = %d %s, want 429 once the burst is spent", status, body)
	}
}

func TestEditedRedactionTermsApplyToTheNextEvents(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1000)

	res, body := a.send(t, http.MethodPut, "/api/projects/"+project.ID, map[string]any{"name": "Checkout", "slug": "checkout", "redaction_terms": []string{"orderref"}}, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("update = %d %s, want 200", res.StatusCode, body)
	}
	if status, body := ingestBody(t, a, key.Key, `{"events":[`+eventWith(1, `"extra":{"order_ref":"A-1"},`)+`]}`); status != http.StatusAccepted {
		t.Fatalf("ingest = %d %s, want 202", status, body)
	}

	if got := storedExtra(t, a, project.ID); got != `{"order_ref":"[redacted]"}` {
		t.Errorf("stored extra = %s, want order_ref redacted", got)
	}
}

func TestUnknownProjectIsNotFound(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodGet, "/api/projects/0190b7a4-7c1e-7000-8000-000000000001/keys", nil, cookie)

	assertError(t, res, body, http.StatusNotFound, "not_found")
}

func TestInvalidOrTakenSlugIsAFieldError(t *testing.T) {
	cases := []struct {
		name string
		slug string
		want string
	}{
		{name: "a slug outside [a-z0-9-] is invalid", slug: "Check Out", want: "invalid"},
		{name: "a slug another Project has is taken", slug: "checkout", want: "taken"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := startAppWithAdmin(t, "ana@example.com")
			cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
			createProject(t, a, cookie, "Checkout", "checkout")

			res, body := a.send(t, http.MethodPost, "/api/projects", map[string]string{"name": "Store", "slug": c.slug}, cookie)

			want := `{"error":{"code":"validation_failed","message":"some fields are invalid","details":[{"field":"slug","code":"` + c.want + `"}]}}`
			if res.StatusCode != http.StatusBadRequest || strings.TrimSpace(body) != want {
				t.Errorf("response = %d %s, want 400 %s", res.StatusCode, body, want)
			}
		})
	}
}

func TestEditingTheSlugKeepsItUnique(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	createProject(t, a, cookie, "Checkout", "checkout")
	store, _ := createProject(t, a, cookie, "Store", "store")

	res, body := a.send(t, http.MethodPut, "/api/projects/"+store.ID, map[string]any{"name": "Store", "slug": "checkout"}, cookie)

	assertError(t, res, body, http.StatusBadRequest, "validation_failed")
}

func TestKeysAreListedByTheirLastDigitsWithTheirLastUse(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	unused := createKey(t, a, cookie, project.ID, "staging")

	if status, body := ingest(t, a, key.Key, 1); status != http.StatusAccepted {
		t.Fatalf("ingest = %d %s, want 202", status, body)
	}
	keys := listKeys(t, a, cookie, project.ID)

	if len(keys) != 2 || keys[0].Label != "default" || keys[1].Label != "staging" {
		t.Fatalf("keys = %+v, want the default key and staging", keys)
	}
	for i, created := range []keyItem{key, unused} {
		if keys[i].Key != "" || keys[i].LastDigits != created.Key[len(created.Key)-4:] {
			t.Errorf("listed key = %q, last digits %q; want no key and the last 4 digits of %q", keys[i].Key, keys[i].LastDigits, created.Key)
		}
	}
	if keys[0].LastUsedAt == nil || keys[1].LastUsedAt != nil {
		t.Errorf("last_used_at = %v and %v, want a time for the used key and null for the other", keys[0].LastUsedAt, keys[1].LastUsedAt)
	}
}

func TestDeletedProjectRejectsEveryKeyAtOnce(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	other := createKey(t, a, cookie, project.ID, "staging")
	ingest(t, a, key.Key, 1)

	deleteProject(t, a, cookie, project.ID)

	for _, k := range []keyItem{key, other} {
		if status, body := ingest(t, a, k.Key, 2); status != http.StatusUnauthorized {
			t.Errorf("ingest with %s = %d %s, want 401", k.Label, status, body)
		}
	}
}

func TestDeletedProjectLeavesTheAPIAtOnce(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingest(t, a, key.Key, 1)
	waitPending(t, a, 0)

	deleteProject(t, a, cookie, project.ID)

	res, body := a.send(t, http.MethodGet, "/api/projects/"+project.ID, nil, cookie)
	assertError(t, res, body, http.StatusNotFound, "not_found")
	if projects, issues := listProjects(t, a, cookie), listIssues(t, a, cookie); len(projects) != 0 || len(issues) != 0 {
		t.Errorf("projects = %+v and issues = %+v, want none", projects, issues)
	}
}

func TestDeletedProjectEventsArePurged(t *testing.T) {
	logs := &Logs{}
	a := startAppWithLogs(t, logs)
	bootstrap(t, a, bootstrapToken(t, logs), "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, key := createProject(t, a, cookie, "Checkout", "checkout")
	ingestBody(t, a, key.Key, batchOf(50))
	waitPending(t, a, 0)

	deleteProject(t, a, cookie, project.ID)

	if record := logs.Wait(t, purgedMessage); record["project_id"] != project.ID {
		t.Errorf("purge log = %v, want project_id %s", record, project.ID)
	}
	// What stays at rest is the property, so the check reads data.db.
	if events, err := core.ListEvents(t.Context(), a.Database().Data, project.ID); err != nil || len(events) != 0 {
		t.Errorf("events after the purge = %d %v, want none", len(events), err)
	}
}

func TestOtherProjectsKeepIngestingDuringThePurge(t *testing.T) {
	logs := &Logs{}
	a := startAppWithLogs(t, logs)
	bootstrap(t, a, bootstrapToken(t, logs), "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	deleted, deletedKey := createProject(t, a, cookie, "Checkout", "checkout")
	kept, keptKey := createProject(t, a, cookie, "Store", "store")
	for range 4 {
		ingestBody(t, a, deletedKey.Key, batchOf(100))
	}
	ingest(t, a, keptKey.Key, 100)
	waitPending(t, a, 0)

	deleteProject(t, a, cookie, deleted.ID)
	status, body := ingestBody(t, a, keptKey.Key, batchOf(10))

	if status != http.StatusAccepted {
		t.Errorf("ingest into another Project = %d %s, want 202", status, body)
	}
	logs.Wait(t, purgedMessage)
	waitPending(t, a, 0)
	issues := listIssues(t, a, cookie)
	if len(issues) != 1 || issues[0].ProjectID != kept.ID || issues[0].EventCount != 11 {
		t.Errorf("issues = %+v, want one of the kept Project with 11 Events", issues)
	}
}

func TestSlugOfADeletedProjectIsFreeAtOnce(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	project, _ := createProject(t, a, cookie, "Checkout", "checkout")

	deleteProject(t, a, cookie, project.ID)

	createProject(t, a, cookie, "Checkout", "checkout")
}

func createProject(t *testing.T, a *App, cookie map[string]string, name, slug string) (projectItem, keyItem) {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/projects", map[string]string{"name": name, "slug": slug}, cookie)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create project = %d %s, want 201", res.StatusCode, body)
	}
	var got struct {
		Project projectItem `json:"project"`
		Key     keyItem     `json:"key"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode project %s: %v", body, err)
	}
	return got.Project, got.Key
}

func ingest(t *testing.T, a *App, key string, n int) (int, string) {
	t.Helper()

	return ingestBody(t, a, key, `{"events":[`+eventWith(n, "")+`]}`)
}

func ingestBody(t *testing.T, a *App, key, batch string) (int, string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, a.URL+"/api/ingest/events", strings.NewReader(batch))
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-O11y-Ingest-Key", key)
	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send events: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res.StatusCode, string(content)
}

func createKey(t *testing.T, a *App, cookie map[string]string, projectID, label string) keyItem {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/projects/"+projectID+"/keys", map[string]string{"label": label}, cookie)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create key = %d %s, want 201", res.StatusCode, body)
	}
	var got struct {
		Key keyItem `json:"key"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode key %s: %v", body, err)
	}
	return got.Key
}

func listKeys(t *testing.T, a *App, cookie map[string]string, projectID string) []keyItem {
	t.Helper()

	var got struct {
		Keys []keyItem `json:"keys"`
	}
	getJSON(t, a, cookie, "/api/projects/"+projectID+"/keys", &got)
	return got.Keys
}

// eventWith returns the Event number n with fields, a list of JSON members
// that each end in a comma.
func eventWith(n int, fields string) string {
	return fmt.Sprintf(`{"event_id":"0190b7a4-7c1e-7000-8000-%012d","timestamp":"2026-11-27T10:00:00.000Z","platform":"javascript",%s`+
		`"sdk":{"name":"o11y-js","version":"0.1.0"},"exceptions":[{"type":"TypeError","message":"x is undefined"}]}`, n, fields)
}

func storedExtra(t *testing.T, a *App, projectID string) string {
	t.Helper()

	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		events, err := core.ListEvents(t.Context(), a.Database().Data, projectID)
		if err != nil {
			t.Fatalf("list Events: %v", err)
		}
		for _, event := range events {
			if len(event.Event.Extra) > 0 {
				return string(event.Event.Extra)
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no Event with an extra stored for Project %s", projectID)
	return ""
}

func batchOf(count int) string {
	events := make([]string, count)
	for n := range events {
		events[n] = eventWith(n, "")
	}
	return `{"events":[` + strings.Join(events, ",") + `]}`
}

func deleteProject(t *testing.T, a *App, cookie map[string]string, projectID string) {
	t.Helper()

	res, body := a.send(t, http.MethodDelete, "/api/projects/"+projectID, nil, cookie)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete project = %d %s, want 204", res.StatusCode, body)
	}
}

func listProjects(t *testing.T, a *App, cookie map[string]string) []projectItem {
	t.Helper()

	var got struct {
		Projects []projectItem `json:"projects"`
	}
	getJSON(t, a, cookie, "/api/projects", &got)
	return got.Projects
}

func listIssues(t *testing.T, a *App, cookie map[string]string) []issueSummary {
	t.Helper()

	var got struct {
		Issues []issueSummary `json:"issues"`
	}
	getJSON(t, a, cookie, "/api/issues", &got)
	return got.Issues
}
