package apis_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestBootstrapTokenCreatesOnlyOneAdmin(t *testing.T) {
	logs := &Logs{}
	a := startAppWithLogs(t, logs)
	token := bootstrapToken(t, logs)
	bootstrap(t, a, token, "ana@example.com")

	res, body := a.send(t, http.MethodPost, "/api/bootstrap", map[string]string{
		"token": token, "email": "eve@example.com", "password": password,
	}, sameOrigin)

	assertError(t, res, body, http.StatusForbidden, "invalid_bootstrap_token")
}

func TestBootstrapTokenChangesOnEveryStart(t *testing.T) {
	dir := t.TempDir()
	first := &Logs{}
	a := startAppAt(t, dir, WithLogs(first))
	old := bootstrapToken(t, first)
	a.Stop(t)

	a = startAppAt(t, dir)
	res, body := a.send(t, http.MethodPost, "/api/bootstrap", map[string]string{
		"token": old, "email": "ana@example.com", "password": password,
	}, sameOrigin)

	assertError(t, res, body, http.StatusForbidden, "invalid_bootstrap_token")
}

func TestBootstrapClosesOnceAnAdminExists(t *testing.T) {
	dir := t.TempDir()
	first := &Logs{}
	a := startAppAt(t, dir, WithLogs(first))
	bootstrap(t, a, bootstrapToken(t, first), "ana@example.com")
	a.Stop(t)

	second := &Logs{}
	startAppAt(t, dir, WithLogs(second))

	if _, logged := second.find(t, bootstrapMessage); logged {
		t.Errorf("installation URL logged with an Admin in data.db")
	}
}

func TestBootstrapReportsEachInvalidField(t *testing.T) {
	logs := &Logs{}
	a := startAppWithLogs(t, logs)

	res, body := a.send(t, http.MethodPost, "/api/bootstrap", map[string]string{
		"token": bootstrapToken(t, logs), "email": "ana", "password": "short",
	}, sameOrigin)

	want := `{"error":{"code":"validation_failed","message":"some fields are invalid","details":[{"field":"email","code":"invalid"},{"field":"password","code":"too_short"}]}}`
	if res.StatusCode != http.StatusBadRequest || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want %d %s", res.StatusCode, body, http.StatusBadRequest, want)
	}
}

func TestLoginStartsASession(t *testing.T) {
	a := startAppWithAdmin(t, "Ana@Example.com")
	cookie := signIn(t, a, "ANA@example.com")

	res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie)

	if res.StatusCode != http.StatusOK || !strings.Contains(body, `"email":"ana@example.com"`) {
		t.Errorf("session = %d %s, want 200 with the email in lowercase", res.StatusCode, body)
	}
}

func TestSessionCookie(t *testing.T) {
	cases := []struct {
		name       string
		options    []Option
		headers    map[string]string
		wantSecure bool
	}{
		{name: "over plain HTTP it is not Secure", headers: sameOrigin},
		{
			name:       "behind an HTTPS proxy it is Secure",
			options:    []Option{WithTrustedProxies(t, "127.0.0.0/8")},
			headers:    map[string]string{"Sec-Fetch-Site": "same-origin", "X-Forwarded-Proto": "https"},
			wantSecure: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a := startAppWithAdmin(t, "ana@example.com", c.options...)

			res, body := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "ana@example.com", "password": password}, c.headers)

			if res.StatusCode != http.StatusNoContent {
				t.Fatalf("status = %d, want %d; body: %s", res.StatusCode, http.StatusNoContent, body)
			}
			cookie := sessionCookie(t, res)
			if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Secure != c.wantSecure {
				t.Errorf("cookie = HttpOnly %v, SameSite %v, Path %q, Secure %v; want HttpOnly, Lax, /, Secure %v",
					cookie.HttpOnly, cookie.SameSite, cookie.Path, cookie.Secure, c.wantSecure)
			}
		})
	}
}

func TestLoginDoesNotTellAWrongEmailFromAWrongPassword(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")

	wrongPassword, wrongPasswordBody := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "ana@example.com", "password": "wrong password"}, sameOrigin)
	unknownEmail, unknownEmailBody := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "eve@example.com", "password": password}, sameOrigin)

	assertError(t, wrongPassword, wrongPasswordBody, http.StatusUnauthorized, "invalid_credentials")
	if unknownEmail.StatusCode != wrongPassword.StatusCode || unknownEmailBody != wrongPasswordBody {
		t.Errorf("unknown email = %d %s, want the response of a wrong password: %d %s",
			unknownEmail.StatusCode, unknownEmailBody, wrongPassword.StatusCode, wrongPasswordBody)
	}
}

func TestAPIRequiresASession(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")

	for name, headers := range map[string]map[string]string{
		"without a cookie":      nil,
		"with an unknown token": {"Cookie": "trace_session=0123456789abcdef"},
	} {
		t.Run(name, func(t *testing.T) {
			res, body := a.send(t, http.MethodGet, "/api/session", nil, headers)

			assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
		})
	}
}
