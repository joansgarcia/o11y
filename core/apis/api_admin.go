package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/o11y/core/engine"
)

const sessionCookie = "o11y_session"

type adminItem struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	Name              string    `json:"name"`
	CreatedAt         time.Time `json:"created_at"`
	TemporaryPassword bool      `json:"temporary_password"`
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (a *API) bindAdmins(routes map[string]http.Handler) {
	routes["GET /api/admins"] = a.authenticate(a.listAdmins)
	routes["POST /api/admins"] = a.authenticate(a.createAdmin)
	routes["PUT /api/admins/{id}"] = a.authenticate(a.updateAdmin)
	routes["POST /api/admins/{id}/password"] = a.authenticate(a.resetPassword)
	routes["DELETE /api/admins/{id}"] = a.authenticate(a.deleteAdmin)
}

func (a *API) bindAuth(routes map[string]http.Handler) {
	routes["POST /api/bootstrap"] = http.HandlerFunc(a.bootstrap)
	routes["POST /api/login"] = http.HandlerFunc(a.login)
	routes["GET /api/session"] = a.authenticate(a.serveSession)
	routes["POST /api/logout"] = http.HandlerFunc(a.logout)
	routes["POST /api/password"] = http.HandlerFunc(a.changePassword)
}

func (a *API) listAdmins(w http.ResponseWriter, r *http.Request) {
	admins, err := a.Admins.List(r.Context())
	a.respondJSON(w, err, http.StatusOK, map[string][]adminItem{"admins": mapItems(admins, toAdminItem)})
}

func (a *API) createAdmin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	admin, err := a.Admins.Create(r.Context(), body.Email, body.Name, body.Password)
	a.respondJSON(w, err, http.StatusCreated, map[string]adminItem{"admin": toAdminItem(admin)})
}

func (a *API) updateAdmin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}

	admin, err := a.Admins.Update(r.Context(), engine.Admin{ID: r.PathValue("id"), Email: body.Email, Name: body.Name})
	a.respondJSON(w, err, http.StatusOK, map[string]adminItem{"admin": toAdminItem(admin)})
}

func (a *API) resetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	err := a.Admins.ResetPassword(r.Context(), contextAdmin(r).ID, r.PathValue("id"), body.Password)
	a.respondStatus(w, err, http.StatusNoContent)
}

func (a *API) deleteAdmin(w http.ResponseWriter, r *http.Request) {
	err := a.Admins.Delete(r.Context(), r.PathValue("id"))
	a.respondStatus(w, err, http.StatusNoContent)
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
	a.respondStatus(w, err, http.StatusCreated)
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
	a.setSessionCookie(w, r, token, int(engine.SessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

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

func toAdminItem(admin engine.Admin) adminItem {
	return adminItem{ID: admin.ID, Email: admin.Email, Name: admin.Name, CreatedAt: admin.CreatedAt, TemporaryPassword: admin.TemporaryPassword}
}
