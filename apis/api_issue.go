package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/trace/core"
)

// statusAll selects the Issues of every status, as no status does.
const statusAll = "all"

type issueItem struct {
	ID          string     `json:"id"`
	ProjectID   string     `json:"project_id"`
	Status      string     `json:"status"`
	Title       string     `json:"title"`
	Culprit     string     `json:"culprit"`
	Level       string     `json:"level"`
	EventCount  int        `json:"event_count"`
	UserCount   int        `json:"user_count"`
	FirstSeen   time.Time  `json:"first_seen"`
	LastSeen    time.Time  `json:"last_seen"`
	RegressedAt *time.Time `json:"regressed_at"`
}

type issuePage struct {
	Issues []issueItem `json:"issues"`
	Counts issueCounts `json:"counts"`
}

type issueCounts struct {
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Ignored  int `json:"ignored"`
	All      int `json:"all"`
}

func (a *API) bindIssues(routes map[string]http.Handler) {
	routes["GET /api/issues"] = a.authenticate(a.listIssues)
}

func (a *API) listIssues(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	query := core.IssueQuery{ProjectID: params.Get("project"), Status: core.Status(params.Get("status")), Sort: core.IssueSort(params.Get("sort"))}
	if query.Status == statusAll {
		query.Status = ""
	}
	issues, err := core.FindIssues(r.Context(), a.Data, query)
	if err != nil {
		a.fail(w, err)
		return
	}
	counts, err := core.CountIssues(r.Context(), a.Data, query.ProjectID)
	if err != nil {
		a.fail(w, err)
		return
	}
	items := make([]issueItem, len(issues))
	for i, issue := range issues {
		items[i] = newIssueItem(issue)
	}
	writeJSON(w, http.StatusOK, issuePage{Issues: items, Counts: issueCounts{Open: counts.Open, Resolved: counts.Resolved,
		Ignored: counts.Ignored, All: counts.Open + counts.Resolved + counts.Ignored}})
}

func newIssueItem(issue core.Issue) issueItem {
	item := issueItem{ID: issue.ID, ProjectID: issue.ProjectID, Status: string(issue.Status), Title: issue.Title,
		Culprit: issue.Culprit, Level: string(issue.Level), EventCount: issue.EventCount, UserCount: issue.UserCount,
		FirstSeen: issue.FirstSeen, LastSeen: issue.LastSeen}
	if !issue.RegressedAt.IsZero() {
		item.RegressedAt = &issue.RegressedAt
	}
	return item
}
