package apis

import "net/http"

func (a *API) bindVersion(routes map[string]http.Handler) {
	routes["GET /api/version"] = a.authenticate(a.serveVersion)
}

func (a *API) serveVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"version": a.version})
}
