package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/trace/core"
)

type adminItem struct {
	ID                string    `json:"id"`
	Email             string    `json:"email"`
	Name              string    `json:"name"`
	CreatedAt         time.Time `json:"created_at"`
	TemporaryPassword bool      `json:"temporary_password"`
}

func (a *API) bindAdmins(routes map[string]http.Handler) {
	routes["GET /api/admins"] = a.authenticate(a.listAdmins)
	routes["POST /api/admins"] = a.authenticate(a.createAdmin)
	routes["PUT /api/admins/{id}"] = a.authenticate(a.updateAdmin)
	routes["POST /api/admins/{id}/password"] = a.authenticate(a.resetPassword)
	routes["DELETE /api/admins/{id}"] = a.authenticate(a.deleteAdmin)
}

func (a *API) listAdmins(w http.ResponseWriter, r *http.Request) {
	admins, err := a.Admins.List(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	items := make([]adminItem, len(admins))
	for i, admin := range admins {
		items[i] = toAdminItem(admin)
	}
	writeJSON(w, http.StatusOK, map[string][]adminItem{"admins": items})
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
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]adminItem{"admin": toAdminItem(admin)})
}

func (a *API) updateAdmin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if !decode(w, r, &body) {
		return
	}

	admin, err := a.Admins.Update(r.Context(), core.Admin{ID: r.PathValue("id"), Email: body.Email, Name: body.Name})
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]adminItem{"admin": toAdminItem(admin)})
}

func (a *API) resetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &body) {
		return
	}

	if err := a.Admins.ResetPassword(r.Context(), contextAdmin(r).ID, r.PathValue("id"), body.Password); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) deleteAdmin(w http.ResponseWriter, r *http.Request) {
	if err := a.Admins.Delete(r.Context(), r.PathValue("id")); err != nil {
		a.fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func toAdminItem(admin core.Admin) adminItem {
	return adminItem{ID: admin.ID, Email: admin.Email, Name: admin.Name, CreatedAt: admin.CreatedAt, TemporaryPassword: admin.TemporaryPassword}
}
