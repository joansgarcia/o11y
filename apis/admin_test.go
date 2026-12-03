package apis_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const temporary = "temporary password"

type adminItem struct {
	ID                string `json:"id"`
	Email             string `json:"email"`
	Name              string `json:"name"`
	TemporaryPassword bool   `json:"temporary_password"`
}

func TestTemporaryPasswordCannotStartASession(t *testing.T) {
	cases := []struct {
		name    string
		arrange func(t *testing.T, a *App, ana map[string]string)
	}{
		{
			name: "of a created Admin",
			arrange: func(t *testing.T, a *App, ana map[string]string) {
				createAdmin(t, a, ana, "bea@example.com", temporary)
			},
		},
		{
			name: "of a reset password",
			arrange: func(t *testing.T, a *App, ana map[string]string) {
				bea := createAdmin(t, a, ana, "bea@example.com", "first temporary")
				changePassword(t, a, "bea@example.com", "first temporary")
				resetPassword(t, a, ana, bea.ID, temporary)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := startAppWithAdmin(t, "ana@example.com")
			c.arrange(t, a, withHeaders(signIn(t, a, "ana@example.com"), sameOrigin))

			res, body := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "bea@example.com", "password": temporary}, sameOrigin)

			assertError(t, res, body, http.StatusForbidden, "password_change_required")
		})
	}
}

func TestChangedTemporaryPasswordStartsASession(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	createAdmin(t, a, ana, "bea@example.com", temporary)
	if res, body := changePassword(t, a, "bea@example.com", temporary); res.StatusCode != http.StatusNoContent {
		t.Fatalf("change password = %d %s, want 204", res.StatusCode, body)
	}

	res, body := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "bea@example.com", "password": "a brand new password"}, sameOrigin)

	if res.StatusCode != http.StatusNoContent {
		t.Errorf("login with the new password = %d %s, want 204", res.StatusCode, body)
	}
}

func TestResettingThePasswordOfAnotherAdminEndsTheirSessions(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	bea := createAdmin(t, a, ana, "bea@example.com", temporary)
	changePassword(t, a, "bea@example.com", temporary)
	beaSession := signInWith(t, a, "bea@example.com", "a brand new password")
	resetPassword(t, a, ana, bea.ID, "another temporary")

	res, body := a.send(t, http.MethodGet, "/api/session", nil, beaSession)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestAdminCannotResetTheirOwnPassword(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	createAdmin(t, a, ana, "bea@example.com", temporary)

	res, body := a.send(t, http.MethodPost, "/api/admins/"+sessionAdmin(t, a, ana).ID+"/password", map[string]string{"password": "another temporary"}, ana)

	assertError(t, res, body, http.StatusConflict, "own_password")
}

func TestDeletingTheLastAdminFails(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	bea := createAdmin(t, a, ana, "bea@example.com", temporary)
	if res, body := a.send(t, http.MethodDelete, "/api/admins/"+bea.ID, nil, ana); res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete bea = %d %s, want 204", res.StatusCode, body)
	}

	res, body := a.send(t, http.MethodDelete, "/api/admins/"+sessionAdmin(t, a, ana).ID, nil, ana)

	assertError(t, res, body, http.StatusConflict, "last_admin")
}

func TestDeletedAdminLosesTheirSession(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	bea := createAdmin(t, a, ana, "bea@example.com", temporary)
	changePassword(t, a, "bea@example.com", temporary)
	beaSession := signInWith(t, a, "bea@example.com", "a brand new password")

	if res, body := a.send(t, http.MethodDelete, "/api/admins/"+bea.ID, nil, ana); res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete bea = %d %s, want 204", res.StatusCode, body)
	}
	res, body := a.send(t, http.MethodGet, "/api/session", nil, beaSession)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestTakenEmailIsAFieldError(t *testing.T) {
	cases := []struct {
		name string
		send func(t *testing.T, a *App, ana map[string]string) (*http.Response, string)
	}{
		{
			name: "creating an Admin",
			send: func(t *testing.T, a *App, ana map[string]string) (*http.Response, string) {
				return a.send(t, http.MethodPost, "/api/admins", map[string]string{"email": "BEA@example.com", "password": temporary}, ana)
			},
		},
		{
			name: "editing an Admin",
			send: func(t *testing.T, a *App, ana map[string]string) (*http.Response, string) {
				return a.send(t, http.MethodPut, "/api/admins/"+sessionAdmin(t, a, ana).ID, map[string]string{"email": "Bea@Example.com"}, ana)
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := startAppWithAdmin(t, "ana@example.com")
			ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
			createAdmin(t, a, ana, "bea@example.com", temporary)

			res, body := c.send(t, a, ana)

			want := `{"error":{"code":"validation_failed","message":"some fields are invalid","details":[{"field":"email","code":"taken"}]}}`
			if res.StatusCode != http.StatusBadRequest || strings.TrimSpace(body) != want {
				t.Errorf("response = %d %s, want 400 %s", res.StatusCode, body, want)
			}
		})
	}
}

func TestEditedAdminIsListed(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	ana := withHeaders(signIn(t, a, "ana@example.com"), sameOrigin)
	bea := createAdmin(t, a, ana, "bea@example.com", temporary)

	res, body := a.send(t, http.MethodPut, "/api/admins/"+bea.ID, map[string]string{"email": " Beatriz@Example.com ", "name": "Beatriz"}, ana)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("edit = %d %s, want 200", res.StatusCode, body)
	}

	got := listAdmins(t, a, ana)
	want := []adminItem{
		{ID: sessionAdmin(t, a, ana).ID, Email: "ana@example.com"},
		{ID: bea.ID, Email: "beatriz@example.com", Name: "Beatriz", TemporaryPassword: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("admins = %+v, want %+v", got, want)
	}
}

func listAdmins(t *testing.T, a *App, cookie map[string]string) []adminItem {
	t.Helper()

	res, body := a.send(t, http.MethodGet, "/api/admins", nil, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list admins = %d %s, want 200", res.StatusCode, body)
	}
	var got struct {
		Admins []adminItem `json:"admins"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode admins %q: %v", body, err)
	}
	return got.Admins
}

func sessionAdmin(t *testing.T, a *App, cookie map[string]string) adminItem {
	t.Helper()

	res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("session = %d %s, want 200", res.StatusCode, body)
	}
	var got struct {
		Admin adminItem `json:"admin"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode session %q: %v", body, err)
	}
	return got.Admin
}

func resetPassword(t *testing.T, a *App, cookie map[string]string, id, secret string) {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/admins/"+id+"/password", map[string]string{"password": secret}, cookie)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("reset password = %d %s, want 204", res.StatusCode, body)
	}
}

func createAdmin(t *testing.T, a *App, cookie map[string]string, email, password string) adminItem {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/admins", map[string]string{"email": email, "password": password}, cookie)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create admin = %d %s, want 201", res.StatusCode, body)
	}
	var got struct {
		Admin adminItem `json:"admin"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode admin %q: %v", body, err)
	}
	return got.Admin
}
