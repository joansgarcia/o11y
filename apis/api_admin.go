package apis

import (
	"net/http"
	"time"

	"github.com/joansgarcia/o11y/core"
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

	admin, err := a.Admins.Update(r.Context(), core.Admin{ID: r.PathValue("id"), Email: body.Email, Name: body.Name})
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

func toAdminItem(admin core.Admin) adminItem {
	return adminItem{ID: admin.ID, Email: admin.Email, Name: admin.Name, CreatedAt: admin.CreatedAt, TemporaryPassword: admin.TemporaryPassword}
}
