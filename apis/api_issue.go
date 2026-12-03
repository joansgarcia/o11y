package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/trace/core"
)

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

func (a *API) bindIssues(routes map[string]http.Handler) {
	routes["GET /api/issues"] = a.authenticate(a.listIssues)
}

func (a *API) listIssues(w http.ResponseWriter, r *http.Request) {
	issues, err := core.ListIssues(r.Context(), a.Data, "")
	if err != nil {
		a.fail(w, err)
		return
	}
	items := make([]issueItem, len(issues))
	for i, issue := range issues {
		items[i] = newIssueItem(issue)
	}
	writeJSON(w, http.StatusOK, map[string][]issueItem{"issues": items})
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
