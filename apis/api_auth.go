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
	routes["POST /api/logout"] = http.HandlerFunc(a.logout)
	routes["POST /api/password"] = http.HandlerFunc(a.changePassword)
}

func (a *API) bootstrap(w http.ResponseWriter, r *http.Request) {
	var body struct {
		credentials
		Token string `json:"token"`
	}
	if !decode(w, r, &body) {
		return
	}

	_, err := a.Admins.Bootstrap(r.Context(), body.Token, body.Email, body.Password)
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

	ip, _ := resolveClient(r, a.Proxies)
	admin, err := a.Admins.Authenticate(r.Context(), ip, body.Email, body.Password)
	if err != nil {
		a.fail(w, err)
		return
	}
	token, err := a.Admins.StartSession(r.Context(), admin.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.setSessionCookie(w, r, token, int(core.SessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

// logout needs no session: a browser whose session already ended still
// gets its cookie deleted.
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		if err := a.Admins.EndSession(r.Context(), cookie.Value); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.setSessionCookie(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// changePassword needs no session: like the login, it takes the email and
// the current password. It ends every session of the Admin and deletes the
// cookie of this browser, so the UI signs in again with the new password.
func (a *API) changePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email           string `json:"email"`
		CurrentPassword string `json:"current_password"`
		Password        string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	ip, _ := resolveClient(r, a.Proxies)
	if err := a.Admins.ChangePassword(r.Context(), ip, body.Email, body.CurrentPassword, body.Password); err != nil {
		a.fail(w, err)
		return
	}
	a.setSessionCookie(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) serveSession(w http.ResponseWriter, r *http.Request) {
	admin := contextAdmin(r)
	writeJSON(w, http.StatusOK, map[string]any{"admin": map[string]string{"id": admin.ID, "email": admin.Email}})
}

// setSessionCookie sets the session cookie to token for maxAge seconds; a
// negative maxAge deletes it.
func (a *API) setSessionCookie(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	_, scheme := resolveClient(r, a.Proxies)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   scheme == "https",
	})
}
