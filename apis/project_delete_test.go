package apis_test

import (
	"net/http"
	"testing"

	"github.com/joansgarcia/trace/core"
)

const purgedMessage = "deleted Project purged"

type issueSummary struct {
	ProjectID  string `json:"project_id"`
	EventCount int    `json:"event_count"`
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
