package apis

import (
	"net/http"

	"github.com/joansgarcia/trace/core"
)

const sessionCookie = "trace_session"

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) bindAuth(routes map[string]http.Handler) {
	routes["POST /api/bootstrap"] = http.HandlerFunc(a.bootstrap)
	routes["POST /api/login"] = http.HandlerFunc(a.login)
	routes["GET /api/session"] = a.authenticate(a.serveSession)
}

func (a *API) bootstrap(w http.ResponseWriter, r *http.Request) {
	var body struct {
		credentials
		Token string `json:"token"`
	}
	if !decode(w, r, &body) {
		return
	}

	_, err := a.admins.Bootstrap(r.Context(), body.Token, body.Email, body.Password)
	if err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !decode(w, r, &body) {
		return
	}

	admin, err := a.admins.Authenticate(r.Context(), body.Email, body.Password)
	if err != nil {
		a.fail(w, err)
		return
	}
	token, err := a.admins.StartSession(r.Context(), admin.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	_, scheme := resolveClient(r, a.proxies)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   scheme == "https",
	})
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) serveSession(w http.ResponseWriter, r *http.Request) {
	admin := r.Context().Value(adminKey{}).(core.Admin)
	writeJSON(w, http.StatusOK, map[string]any{"admin": map[string]string{"id": admin.ID, "email": admin.Email}})
}
