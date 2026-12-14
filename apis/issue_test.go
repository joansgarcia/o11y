package apis_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
)

type issueList struct {
	Issues []struct {
		Title string `json:"title"`
	} `json:"issues"`
	Counts     map[string]int `json:"counts"`
	NextCursor string         `json:"next_cursor"`
}

type eventDetail struct {
	ID              string   `json:"id"`
	PreviousID      string   `json:"previous_id"`
	NextID          string   `json:"next_id"`
	GroupingVersion int      `json:"grouping_version"`
	GroupComponents []string `json:"group_components"`
	Payload         struct {
		Release string `json:"release"`
	} `json:"payload"`
}

func TestIssuesOfAnEmptyInstanceAreAnEmptyList(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodGet, "/api/issues", nil, cookie)

	want := `{"issues":[],"counts":{"open":0,"resolved":0,"ignored":0,"all":0},"next_cursor":null}`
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

// The Events of each Issue tie in every criterion somewhere, so a page ends
// between two Issues that only the last tie break tells apart.
func TestIssuesPagesContinueWhereTheLastOneEnded(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	at := time.Now()
	for _, message := range []string{"a", "b", "c", "d", "e"} {
		recordEvent(t, a, project, message, at, "")
	}

	for _, sort := range []string{"last_seen", "first_seen", "events", "users"} {
		t.Run(sort, func(t *testing.T) {
			var got []string
			cursor := ""
			for range 3 {
				page := queryIssues(t, a, cookie, "?limit=2&sort="+sort+"&cursor="+cursor)
				got = append(got, titles(page)...)
				cursor = page.NextCursor
			}

			if want := []string{"Error: e", "Error: d", "Error: c", "Error: b", "Error: a"}; !slices.Equal(got, want) {
				t.Errorf("titles = %v, want %v", got, want)
			}
			if cursor != "" {
				t.Errorf("next_cursor = %q after the last page, want none", cursor)
			}
		})
	}
}

func TestIssuesPageHoldsFiftyByDefault(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	for i := range 51 {
		// Messages that differ only in digits group into one Issue.
		recordEvent(t, a, project, strings.Repeat("a", i+1), time.Now(), "")
	}

	got := queryIssues(t, a, cookie, "")

	if len(got.Issues) != 50 || got.NextCursor == "" {
		t.Errorf("page = %d Issues with next_cursor %q, want 50 and a cursor", len(got.Issues), got.NextCursor)
	}
}

func TestIssuesRejectsABadLimitOrCursor(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	recordEvent(t, a, project, "a", time.Now(), "")
	recordEvent(t, a, project, "b", time.Now(), "")
	byEvents := queryIssues(t, a, cookie, "?limit=1&sort=events").NextCursor

	for _, query := range []string{"?limit=0", "?limit=501", "?limit=ten", "?cursor=nonsense", "?sort=users&cursor=" + byEvents} {
		res, body := a.send(t, http.MethodGet, "/api/issues"+query, nil, cookie)

		assertError(t, res, body, http.StatusBadRequest, "invalid_request")
	}
}

func TestIssuesSearchMatchesPartOfTheTitleInAnyCase(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	recordEvent(t, a, project, "Payment DECLINED by the bank", time.Now(), "")
	recordEvent(t, a, project, `quote " and 100% sure`, time.Now(), "")
	recordEvent(t, a, project, "Ünicode café", time.Now(), "")

	cases := []struct {
		name string
		q    string
		want []string
	}{
		{"part of the message", "declined by", []string{"Error: Payment DECLINED by the bank"}},
		{"the type with the message", "error: pay", []string{"Error: Payment DECLINED by the bank"}},
		{"shorter than a trigram", "ba", []string{"Error: Payment DECLINED by the bank"}},
		{"beyond ASCII", "üNICODE CAFÉ", []string{"Error: Ünicode café"}},
		{"query syntax is plain text", `quote " and`, []string{`Error: quote " and 100% sure`}},
		{"a LIKE wildcard is plain text", "0%", []string{`Error: quote " and 100% sure`}},
		{"a NUL is ignored", "decl\x00ined", []string{"Error: Payment DECLINED by the bank"}},
		{"one character beyond ASCII", "ü", []string{"Error: Ünicode café"}},
		{"two characters beyond ASCII", "FÉ", []string{"Error: Ünicode café"}},
		{"an underscore is plain text", "_", []string{}},
		{"a backslash is plain text", `\`, []string{}},
		{"only spaces select every Issue", "  ", []string{"Error: Ünicode café", `Error: quote " and 100% sure`, "Error: Payment DECLINED by the bank"}},
		{"nothing", "refund", []string{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := queryIssues(t, a, cookie, "?q="+url.QueryEscape(c.q))

			if !slices.Equal(titles(got), c.want) {
				t.Errorf("titles = %v, want %v", titles(got), c.want)
			}
		})
	}
}

func TestIssuesSearchNarrowsTheCountsAndThePages(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	recordEvent(t, a, project, "cart empty", time.Now(), "")
	recordEvent(t, a, project, "invoice", time.Now(), "")
	setStatus(t, a, recordEvent(t, a, project, "cart full", time.Now(), ""), core.StatusResolved)
	recordEvent(t, a, project, "cart gone", time.Now(), "")

	first := queryIssues(t, a, cookie, "?status=open&q=cart&limit=1")
	second := queryIssues(t, a, cookie, "?status=open&q=cart&limit=1&cursor="+first.NextCursor)

	if want := []string{"Error: cart gone", "Error: cart empty"}; !slices.Equal(append(titles(first), titles(second)...), want) {
		t.Errorf("titles = %v then %v, want %v", titles(first), titles(second), want)
	}
	if want := map[string]int{"open": 2, "resolved": 1, "ignored": 0, "all": 3}; fmt.Sprint(first.Counts) != fmt.Sprint(want) {
		t.Errorf("counts = %v, want %v", first.Counts, want)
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

func TestIssueReturnsItsHeaderFields(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	issue := recordEvent(t, a, project, "cart", time.Now(), "u1")

	res, body := a.send(t, http.MethodGet, "/api/issues/"+issue, nil, cookie)

	var got struct {
		Issue struct {
			ProjectID  string `json:"project_id"`
			Status     string `json:"status"`
			Title      string `json:"title"`
			EventCount int    `json:"event_count"`
			UserCount  int    `json:"user_count"`
		} `json:"issue"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("response = %d %s, want 200 with the Issue", res.StatusCode, body)
	}
	if i := got.Issue; i.ProjectID != project || i.Status != "open" || i.Title != "Error: cart" || i.EventCount != 1 || i.UserCount != 1 {
		t.Errorf("issue = %+v, want the open Issue of one Event and one User", i)
	}
}

func TestEventsOfAnIssueAreNavigatedByTheTimeTheyWereReceived(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	project := addProject(t, a, "shop")
	start := time.Now()
	issue := recordRelease(t, a, project, "2", start.Add(time.Second))
	recordRelease(t, a, project, "3", start.Add(2*time.Second))
	// Workers may record an Event after a later one.
	recordRelease(t, a, project, "1", start)

	latest := queryEvent(t, a, cookie, issue, "latest")
	middle := queryEvent(t, a, cookie, issue, latest.PreviousID)
	oldest := queryEvent(t, a, cookie, issue, middle.PreviousID)
	back := queryEvent(t, a, cookie, issue, oldest.NextID)

	got := []string{latest.Payload.Release, middle.Payload.Release, oldest.Payload.Release, back.Payload.Release}
	if want := []string{"3", "2", "1", "2"}; !slices.Equal(got, want) {
		t.Errorf("releases = %v, want %v", got, want)
	}
	if latest.NextID != "" || oldest.PreviousID != "" {
		t.Errorf("ends = next %q, previous %q, want none", latest.NextID, oldest.PreviousID)
	}
}

func TestEventOfAnIssueReturnsHowItWasGrouped(t *testing.T) {
	a, session := startAppSignedIn(t)
	issue := recordEvent(t, a, addProject(t, a, "shop"), "cart", time.Now(), "")

	got := queryEvent(t, a, session, issue, "latest")

	if want := []string{"type: Error", "message: cart"}; got.GroupingVersion != 1 || !slices.Equal(got.GroupComponents, want) {
		t.Errorf("grouping = %d %q, want 1 %q", got.GroupingVersion, got.GroupComponents, want)
	}
}

func TestIssueAndItsEventsThatDoNotExistAreNotFound(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	shop, gone := addProject(t, a, "shop"), addProject(t, a, "gone")
	issue := recordEvent(t, a, shop, "cart", time.Now(), "")
	other := recordEvent(t, a, shop, "invoice", time.Now(), "")
	deleted := recordEvent(t, a, gone, "refund", time.Now(), "")
	if err := a.Projects().Delete(t.Context(), gone, time.Now()); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	foreign := queryEvent(t, a, cookie, other, "latest").ID

	for name, path := range map[string]string{
		"unknown Issue":               "/api/issues/" + core.NewID(),
		"Events of an unknown Issue":  "/api/issues/" + core.NewID() + "/events/latest",
		"unknown Event":               "/api/issues/" + issue + "/events/" + core.NewID(),
		"Event of another Issue":      "/api/issues/" + issue + "/events/" + foreign,
		"Issue of a deleted Project":  "/api/issues/" + deleted,
		"Events of a deleted Project": "/api/issues/" + deleted + "/events/latest",
	} {
		t.Run(name, func(t *testing.T) {
			res, body := a.send(t, http.MethodGet, path, nil, cookie)

			assertError(t, res, body, http.StatusNotFound, "not_found")
		})
	}
}

func TestIssueStatusChangesByHandInEveryDirection(t *testing.T) {
	a, session := startAppSignedIn(t)
	issue := recordEvent(t, a, addProject(t, a, "shop"), "cart", time.Now(), "")

	for _, status := range []string{"ignored", "resolved", "open", "resolved"} {
		res, body := a.send(t, http.MethodPut, "/api/issues/"+issue+"/status", map[string]string{"status": status}, session)

		if res.StatusCode != http.StatusOK || !strings.Contains(body, `"status":"`+status+`"`) {
			t.Fatalf("response = %d %s, want 200 with the %s Issue", res.StatusCode, body, status)
		}
	}
	if got := queryIssues(t, a, session, "?status=resolved"); !slices.Equal(titles(got), []string{"Error: cart"}) {
		t.Errorf("resolved titles = %v, want the Issue", titles(got))
	}
}

// The UI marks a Regression only while both times match.
func TestIssueStatusChangedByHandNoLongerMatchesItsRegression(t *testing.T) {
	a, session := startAppSignedIn(t)
	project := addProject(t, a, "shop")
	start := time.Now()
	issue := recordEvent(t, a, project, "cart", start, "")
	setStatus(t, a, issue, core.StatusResolved)
	recordEvent(t, a, project, "cart", start.Add(time.Second), "")
	times := func(body string) (changed, regressed string) {
		var got struct {
			Issue struct {
				StatusChangedAt string `json:"status_changed_at"`
				RegressedAt     string `json:"regressed_at"`
			} `json:"issue"`
		}
		if err := json.Unmarshal([]byte(body), &got); err != nil || got.Issue.RegressedAt == "" {
			t.Fatalf("body = %s, want a regressed Issue", body)
		}
		return got.Issue.StatusChangedAt, got.Issue.RegressedAt
	}
	_, body := a.send(t, http.MethodGet, "/api/issues/"+issue, nil, session)
	if changed, regressed := times(body); changed != regressed {
		t.Errorf("after the Regression: status_changed_at = %s, regressed_at = %s, want equal", changed, regressed)
	}

	for _, status := range []string{"resolved", "open"} {
		_, body = a.send(t, http.MethodPut, "/api/issues/"+issue+"/status", map[string]string{"status": status}, session)
	}

	if changed, regressed := times(body); changed == regressed {
		t.Errorf("after reopening by hand: status_changed_at = regressed_at = %s, want different", changed)
	}
}

func TestIssueStatusChangeRejectsAnUnknownStatusOrIssue(t *testing.T) {
	a, session := startAppSignedIn(t)
	issue := recordEvent(t, a, addProject(t, a, "shop"), "cart", time.Now(), "")
	gone := addProject(t, a, "gone")
	deleted := recordEvent(t, a, gone, "refund", time.Now(), "")
	if err := a.Projects().Delete(t.Context(), gone, time.Now()); err != nil {
		t.Fatalf("delete project: %v", err)
	}

	res, body := a.send(t, http.MethodPut, "/api/issues/"+issue+"/status", map[string]string{"status": "closed"}, session)
	assertError(t, res, body, http.StatusBadRequest, "invalid_request")

	for _, id := range []string{core.NewID(), deleted} {
		res, body = a.send(t, http.MethodPut, "/api/issues/"+id+"/status", map[string]string{"status": "resolved"}, session)
		assertError(t, res, body, http.StatusNotFound, "not_found")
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

func recordEvent(t *testing.T, a *App, projectID, message string, at time.Time, user string) string {
	t.Helper()

	event := core.RawEvent{EventID: core.NewID(), Level: core.LevelError, Exceptions: []core.Exception{{Type: "Error", Message: message}}}
	if user != "" {
		event.User = &core.User{ID: user}
	}
	return record(t, a, projectID, at, event)
}

func recordRelease(t *testing.T, a *App, projectID, release string, at time.Time) string {
	t.Helper()

	event := core.RawEvent{EventID: core.NewID(), Level: core.LevelError, Release: release, Exceptions: []core.Exception{{Type: "Error", Message: "cart"}}}
	return record(t, a, projectID, at, event)
}

func record(t *testing.T, a *App, projectID string, at time.Time, event core.RawEvent) string {
	t.Helper()

	change, err := core.Record(t.Context(), a.Database().Data, projectID, at, event)
	if err != nil {
		t.Fatalf("record event: %v", err)
	}
	return change.Issue.ID
}

func queryEvent(t *testing.T, a *App, cookie map[string]string, issueID, eventID string) eventDetail {
	t.Helper()

	res, body := a.send(t, http.MethodGet, "/api/issues/"+issueID+"/events/"+eventID, nil, cookie)
	var got struct {
		Event eventDetail `json:"event"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("response = %d %s, want 200 with an Event", res.StatusCode, body)
	}
	return got.Event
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
