package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/trace/core"
)

type projectItem struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Slug           string   `json:"slug"`
	RedactionTerms []string `json:"redaction_terms"`
	// RateLimit is null while the Project keeps the default rate limit.
	RateLimit *float64 `json:"rate_limit"`
}

type keyItem struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	Key        string     `json:"key,omitempty"`
	LastDigits string     `json:"last_digits"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
}

func (a *API) bindProjects(routes map[string]http.Handler) {
	routes["GET /api/projects"] = a.authenticate(a.listProjects)
	routes["POST /api/projects"] = a.authenticate(a.createProject)
	routes["GET /api/projects/{id}"] = a.authenticate(a.serveProject)
	routes["PUT /api/projects/{id}"] = a.authenticate(a.updateProject)
	routes["GET /api/projects/{id}/keys"] = a.authenticate(a.listKeys)
	routes["POST /api/projects/{id}/keys"] = a.authenticate(a.createKey)
	routes["DELETE /api/projects/{id}/keys/{key}"] = a.authenticate(a.revokeKey)
}

func (a *API) listProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := a.projects.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	items := make([]projectItem, len(projects))
	for i, project := range projects {
		items[i] = toProjectItem(project)
	}
	writeJSON(w, http.StatusOK, map[string][]projectItem{"projects": items})
}

func (a *API) createProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if !decode(w, r, &body) {
		return
	}

	project, key, err := a.projects.Create(r.Context(), body.Name, body.Slug)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"project": toProjectItem(project), "key": toKeyItem(key)})
}

func (a *API) serveProject(w http.ResponseWriter, r *http.Request) {
	project, err := a.projects.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]projectItem{"project": toProjectItem(project)})
}

func (a *API) updateProject(w http.ResponseWriter, r *http.Request) {
	var body projectItem
	if !decode(w, r, &body) {
		return
	}

	project := core.Project{ID: r.PathValue("id"), Name: body.Name, Slug: body.Slug, RedactionTerms: body.RedactionTerms}
	if body.RateLimit != nil {
		project.RateLimit = *body.RateLimit
	}
	project, err := a.projects.Update(r.Context(), project)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]projectItem{"project": toProjectItem(project)})
}

func (a *API) listKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := a.projects.ListKeys(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	items := make([]keyItem, len(keys))
	for i, key := range keys {
		items[i] = toKeyItem(key)
	}
	writeJSON(w, http.StatusOK, map[string][]keyItem{"keys": items})
}

func (a *API) createKey(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Label string `json:"label"`
	}
	if !decode(w, r, &body) {
		return
	}

	key, err := a.projects.CreateKey(r.Context(), r.PathValue("id"), body.Label)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]keyItem{"key": toKeyItem(key)})
}

func (a *API) revokeKey(w http.ResponseWriter, r *http.Request) {
	if err := a.projects.Revoke(r.Context(), r.PathValue("id"), r.PathValue("key")); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toProjectItem(project core.Project) projectItem {
	item := projectItem{ID: project.ID, Name: project.Name, Slug: project.Slug, RedactionTerms: project.RedactionTerms}
	if item.RedactionTerms == nil {
		item.RedactionTerms = []string{}
	}
	if project.RateLimit > 0 {
		item.RateLimit = &project.RateLimit
	}
	return item
}

func toKeyItem(key core.IngestKey) keyItem {
	item := keyItem{ID: key.ID, Label: key.Label, Key: key.Key, LastDigits: key.LastDigits, CreatedAt: key.CreatedAt}
	if !key.LastUsedAt.IsZero() {
		item.LastUsedAt = &key.LastUsedAt
	}
	return item
}
