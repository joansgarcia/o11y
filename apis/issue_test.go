package apis_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/trace/core"
)

type issueList struct {
	Issues []struct {
		Title string `json:"title"`
	} `json:"issues"`
	Counts map[string]int `json:"counts"`
}

func TestIssuesOfAnEmptyInstanceAreAnEmptyList(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodGet, "/api/issues", nil, cookie)

	want := `{"issues":[],"counts":{"open":0,"resolved":0,"ignored":0,"all":0}}`
	if res.StatusCode != http.StatusOK || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want 200 %s", res.StatusCode, body, want)
	}
}

func TestIssuesFiltersByStatusAndCountsEveryStatus(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	start := time.Now()
	recordEvent(t, a, project, "open", start, "")
	resolved := recordEvent(t, a, project, "resolved", start.Add(time.Second), "")
	ignored := recordEvent(t, a, project, "ignored", start.Add(2*time.Second), "")
	setStatus(t, a, resolved, core.StatusResolved)
	setStatus(t, a, ignored, core.StatusIgnored)

	got := queryIssues(t, a, cookie, "?status=resolved")

	if want := []string{"Error: resolved"}; !slices.Equal(titles(got), want) {
		t.Errorf("titles = %v, want %v", titles(got), want)
	}
	if want := map[string]int{"open": 1, "resolved": 1, "ignored": 1, "all": 3}; fmt.Sprint(got.Counts) != fmt.Sprint(want) {
		t.Errorf("counts = %v, want %v", got.Counts, want)
	}
}

func TestIssuesFiltersByProjectInTheListAndTheCounts(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	shop, billing := addProject(t, a, "shop"), addProject(t, a, "billing")
	recordEvent(t, a, shop, "cart", time.Now(), "")
	recordEvent(t, a, billing, "invoice", time.Now(), "")
	recordEvent(t, a, billing, "refund", time.Now(), "")

	got := queryIssues(t, a, cookie, "?project="+shop)

	if want := []string{"Error: cart"}; !slices.Equal(titles(got), want) {
		t.Errorf("titles = %v, want %v", titles(got), want)
	}
	if got.Counts["all"] != 1 {
		t.Errorf("counts = %v, want all 1", got.Counts)
	}
}

func TestIssuesSortsByEachCriterion(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	start := time.Now()
	at := func(s int) time.Time { return start.Add(time.Duration(s) * time.Second) }
	for _, s := range []int{0, 1, 2} {
		recordEvent(t, a, project, "old", at(s), "")
	}
	recordEvent(t, a, project, "busy", at(3), "u1")
	recordEvent(t, a, project, "busy", at(4), "u2")
	recordEvent(t, a, project, "fresh", at(5), "")
	recordEvent(t, a, project, "old", at(6), "")

	cases := []struct {
		name  string
		query string
		want  []string
	}{
		{"last seen by default", "", []string{"Error: old", "Error: fresh", "Error: busy"}},
		{"newest first", "?sort=first_seen", []string{"Error: fresh", "Error: busy", "Error: old"}},
		{"most Events first", "?sort=events", []string{"Error: old", "Error: busy", "Error: fresh"}},
		{"most Users first, then last seen", "?sort=users", []string{"Error: busy", "Error: old", "Error: fresh"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := queryIssues(t, a, cookie, c.query)

			if !slices.Equal(titles(got), c.want) {
				t.Errorf("titles = %v, want %v", titles(got), c.want)
			}
		})
	}
}

func TestIssuesRejectsAnUnknownStatusOrSort(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	for _, query := range []string{"?status=closed", "?sort=title"} {
		res, body := a.send(t, http.MethodGet, "/api/issues"+query, nil, cookie)

		assertError(t, res, body, http.StatusBadRequest, "invalid_request")
	}
}

func addProject(t *testing.T, a *App, name string) string {
	t.Helper()

	project, _, err := a.Projects().Create(t.Context(), name, name)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project.ID
}

// recordEvent records an Event whose Issue is titled "Error: message", by
// the User user unless it is empty, and returns the id of its Issue.
func recordEvent(t *testing.T, a *App, projectID, message string, at time.Time, user string) string {
	t.Helper()

	event := core.RawEvent{EventID: core.NewID(), Level: core.LevelError, Exceptions: []core.Exception{{Type: "Error", Message: message}}}
	if user != "" {
		event.User = &core.User{ID: user}
	}
	change, err := core.Record(t.Context(), a.Database().Data, projectID, at, event)
	if err != nil {
		t.Fatalf("record event: %v", err)
	}
	return change.Issue.ID
}

func queryIssues(t *testing.T, a *App, cookie map[string]string, query string) issueList {
	t.Helper()

	res, body := a.send(t, http.MethodGet, "/api/issues"+query, nil, cookie)
	var got issueList
	if err := json.Unmarshal([]byte(body), &got); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("response = %d %s, want 200 with a list of Issues", res.StatusCode, body)
	}
	return got
}

func titles(list issueList) []string {
	got := make([]string, len(list.Issues))
	for i, issue := range list.Issues {
		got[i] = issue.Title
	}
	return got
}
