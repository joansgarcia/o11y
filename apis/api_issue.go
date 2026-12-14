package apis

import (
	"net/http"
	"strconv"
	"time"

	"github.com/joansgarcia/o11y/core"
)

const latestEvent = "latest"
const statusAll = "all"

type issueItem struct {
	ID              string     `json:"id"`
	ProjectID       string     `json:"project_id"`
	Status          string     `json:"status"`
	Title           string     `json:"title"`
	Culprit         string     `json:"culprit"`
	Level           string     `json:"level"`
	EventCount      int        `json:"event_count"`
	UserCount       int        `json:"user_count"`
	FirstSeen       time.Time  `json:"first_seen"`
	LastSeen        time.Time  `json:"last_seen"`
	StatusChangedAt time.Time  `json:"status_changed_at"`
	RegressedAt     *time.Time `json:"regressed_at"`
}

type issuePage struct {
	Issues []issueItem `json:"issues"`
	Counts issueCounts `json:"counts"`
	// NextCursor is null on the last page.
	NextCursor *string `json:"next_cursor"`
}

type issueCounts struct {
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Ignored  int `json:"ignored"`
	All      int `json:"all"`
}

type eventItem struct {
	ID              string        `json:"id"`
	ReceivedAt      time.Time     `json:"received_at"`
	GroupingVersion int           `json:"grouping_version"`
	GroupComponents []string      `json:"group_components"`
	PreviousID      *string       `json:"previous_id"`
	NextID          *string       `json:"next_id"`
	Payload         core.RawEvent `json:"payload"`
}

func (a *API) bindIssues(routes map[string]http.Handler) {
	routes["GET /api/issues"] = a.authenticate(a.listIssues)
	routes["GET /api/issues/{id}"] = a.authenticate(a.serveIssue)
	routes["PUT /api/issues/{id}/status"] = a.authenticate(a.setIssueStatus)
	routes["GET /api/issues/{id}/events/{event}"] = a.authenticate(a.serveEvent)
}

func (a *API) listIssues(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	query := core.IssueQuery{ProjectID: params.Get("project"), Status: core.Status(params.Get("status")), Sort: core.IssueSort(params.Get("sort")), Search: params.Get("q"), Cursor: params.Get("cursor")}
	if query.Status == statusAll {
		query.Status = ""
	}
	if text := params.Get("limit"); text != "" {
		limit, err := strconv.Atoi(text)
		// Zero is the default of the core, not a limit a caller may ask for.
		if err != nil || limit == 0 {
			a.fail(w, core.ErrInvalidLimit)
			return
		}
		query.Limit = limit
	}
	found, err := core.FindIssues(r.Context(), a.Data, query)
	if err != nil {
		a.fail(w, err)
		return
	}
	counts, err := core.CountIssues(r.Context(), a.Data, query)
	if err != nil {
		a.fail(w, err)
		return
	}
	page := issuePage{Issues: mapItems(found.Issues, newIssueItem), Counts: issueCounts{Open: counts.Open, Resolved: counts.Resolved,
		Ignored: counts.Ignored, All: counts.Open + counts.Resolved + counts.Ignored}}
	if found.NextCursor != "" {
		page.NextCursor = &found.NextCursor
	}
	writeJSON(w, http.StatusOK, page)
}

func (a *API) serveIssue(w http.ResponseWriter, r *http.Request) {
	issue, err := core.GetIssue(r.Context(), a.Data, r.PathValue("id"))
	a.respondJSON(w, err, http.StatusOK, map[string]issueItem{"issue": newIssueItem(issue)})
}

func (a *API) setIssueStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status core.Status `json:"status"`
	}
	if !decode(w, r, &body) {
		return
	}
	if err := core.SetStatus(r.Context(), a.Data, r.PathValue("id"), body.Status, a.Now()); err != nil {
		a.fail(w, err)
		return
	}
	a.serveIssue(w, r)
}

func (a *API) serveEvent(w http.ResponseWriter, r *http.Request) {
	eventID := r.PathValue("event")
	if eventID == latestEvent {
		eventID = ""
	}
	event, err := core.GetEvent(r.Context(), a.Data, r.PathValue("id"), eventID)
	a.respondJSON(w, err, http.StatusOK, map[string]eventItem{"event": newEventItem(event)})
}

func newEventItem(event core.IssueEvent) eventItem {
	item := eventItem{ID: event.ID, ReceivedAt: event.ReceivedAt, GroupingVersion: event.GroupingVersion,
		GroupComponents: event.GroupComponents, Payload: event.Event.Event}
	if event.PreviousID != "" {
		item.PreviousID = &event.PreviousID
	}
	if event.NextID != "" {
		item.NextID = &event.NextID
	}
	return item
}

func newIssueItem(issue core.Issue) issueItem {
	item := issueItem{ID: issue.ID, ProjectID: issue.ProjectID, Status: string(issue.Status), Title: issue.Title,
		Culprit: issue.Culprit, Level: string(issue.Level), EventCount: issue.EventCount, UserCount: issue.UserCount,
		FirstSeen: issue.FirstSeen, LastSeen: issue.LastSeen, StatusChangedAt: issue.StatusChangedAt}
	if !issue.RegressedAt.IsZero() {
		item.RegressedAt = &issue.RegressedAt
	}
	return item
}
