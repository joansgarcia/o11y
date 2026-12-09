package apis_test

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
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
		"with an unknown token": {"Cookie": "o11y_session=0123456789abcdef"},
	} {
		t.Run(name, func(t *testing.T) {
			res, body := a.send(t, http.MethodGet, "/api/session", nil, headers)

			assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
		})
	}
}

func TestIdleSessionExpires(t *testing.T) {
	clock := NewClock()
	a := startAppWithAdmin(t, "ana@example.com", WithClock(clock))
	cookie := signIn(t, a, "ana@example.com")

	clock.Advance(7*24*time.Hour + time.Second)
	res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestUsingASessionExtendsItUpToThirtyDays(t *testing.T) {
	clock := NewClock()
	a := startAppWithAdmin(t, "ana@example.com", WithClock(clock))
	cookie := signIn(t, a, "ana@example.com")

	for day := 6; day <= 30; day += 6 {
		clock.Advance(6 * 24 * time.Hour)
		if res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie); res.StatusCode != http.StatusOK {
			t.Fatalf("session on day %d = %d %s, want 200", day, res.StatusCode, body)
		}
	}
	clock.Advance(6 * 24 * time.Hour)
	res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestLogoutEndsTheSession(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodPost, "/api/logout", nil, withHeaders(cookie, sameOrigin))
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("logout = %d %s, want 204", res.StatusCode, body)
	}
	res, body = a.send(t, http.MethodGet, "/api/session", nil, cookie)

	assertError(t, res, body, http.StatusUnauthorized, "unauthenticated")
}

func TestChangingThePasswordEndsEverySession(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	laptop := signIn(t, a, "ana@example.com")
	phone := signIn(t, a, "ana@example.com")

	res, body := changePassword(t, a, "ana@example.com", password)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("change password = %d %s, want 204", res.StatusCode, body)
	}

	for name, cookie := range map[string]map[string]string{"the laptop": laptop, "the phone": phone} {
		res, body := a.send(t, http.MethodGet, "/api/session", nil, cookie)
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s = %d %s, want 401", name, res.StatusCode, body)
		}
	}
	res, body = a.send(t, http.MethodPost, "/api/login", map[string]string{"email": "ana@example.com", "password": "a brand new password"}, sameOrigin)
	if res.StatusCode != http.StatusNoContent {
		t.Errorf("login with the new password = %d %s, want 204", res.StatusCode, body)
	}
}

func TestChangingThePasswordRequiresTheCredentials(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")

	wrongPassword, wrongPasswordBody := changePassword(t, a, "ana@example.com", "wrong password")
	unknownEmail, unknownEmailBody := changePassword(t, a, "eve@example.com", password)

	assertError(t, wrongPassword, wrongPasswordBody, http.StatusUnauthorized, "invalid_credentials")
	if unknownEmail.StatusCode != wrongPassword.StatusCode || unknownEmailBody != wrongPasswordBody {
		t.Errorf("unknown email = %d %s, want the response of a wrong password: %d %s",
			unknownEmail.StatusCode, unknownEmailBody, wrongPassword.StatusCode, wrongPasswordBody)
	}
}

func TestChangingThePasswordRejectsAShortOne(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")

	res, body := a.send(t, http.MethodPost, "/api/password", map[string]string{
		"email": "ana@example.com", "current_password": password, "password": "short",
	}, sameOrigin)

	want := `{"error":{"code":"validation_failed","message":"some fields are invalid","details":[{"field":"password","code":"too_short"}]}}`
	if res.StatusCode != http.StatusBadRequest || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want %d %s", res.StatusCode, body, http.StatusBadRequest, want)
	}
}

// The attempts spread over most of the 15 minutes, so a limit that refills
// within them lets one more through.
func TestLoginLimits(t *testing.T) {
	cases := []struct {
		name     string
		attempts int
		attempt  func(i int) (ip, email string)
	}{
		{
			name:     "an email gets 5 attempts from any IP",
			attempts: 5,
			attempt:  func(i int) (string, string) { return fmt.Sprintf("203.0.113.%d", i+1), "ana@example.com" },
		},
		{
			name:     "an IP gets 10 attempts on any email",
			attempts: 10,
			attempt:  func(i int) (string, string) { return "203.0.113.1", fmt.Sprintf("eve%d@example.com", i) },
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clock := NewClock()
			a := startAppWithAdmin(t, "ana@example.com", WithClock(clock), WithTrustedProxies(t, "127.0.0.0/8"))
			login := func(i int) (*http.Response, string) {
				ip, email := c.attempt(i)
				return a.send(t, http.MethodPost, "/api/login", map[string]string{"email": email, "password": "wrong password"},
					withHeaders(sameOrigin, map[string]string{"X-Forwarded-For": ip}))
			}
			for i := range c.attempts {
				if res, body := login(i); res.StatusCode != http.StatusUnauthorized {
					t.Fatalf("attempt %d = %d %s, want 401", i+1, res.StatusCode, body)
				}
				clock.Advance(14 * time.Minute / time.Duration(c.attempts))
			}

			res, body := login(c.attempts)
			assertError(t, res, body, http.StatusTooManyRequests, "too_many_attempts")
			retry, err := strconv.Atoi(res.Header.Get("Retry-After"))
			if err != nil || retry <= 0 {
				t.Fatalf("Retry-After = %q, want a positive number of seconds", res.Header.Get("Retry-After"))
			}

			clock.Advance(time.Duration(retry) * time.Second)
			res, body = login(c.attempts)
			assertError(t, res, body, http.StatusUnauthorized, "invalid_credentials")
		})
	}
}

func TestChangingThePasswordIsLimited(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	// The sign-in is the first of the 5 attempts of the email.
	signIn(t, a, "ana@example.com")
	for i := range 4 {
		if res, body := changePassword(t, a, "ana@example.com", "wrong password"); res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d %s, want 401", i+1, res.StatusCode, body)
		}
	}

	res, body := changePassword(t, a, "ana@example.com", "wrong password")

	assertError(t, res, body, http.StatusTooManyRequests, "too_many_attempts")
}

func TestLogoutWithAnEndedSessionClearsTheCookie(t *testing.T) {
	clock := NewClock()
	a := startAppWithAdmin(t, "ana@example.com", WithClock(clock))
	cookie := signIn(t, a, "ana@example.com")
	clock.Advance(31 * 24 * time.Hour)

	res, body := a.send(t, http.MethodPost, "/api/logout", nil, withHeaders(cookie, sameOrigin))

	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("logout = %d %s, want 204", res.StatusCode, body)
	}
	if cleared := res.Cookies(); len(cleared) != 1 || cleared[0].Name != "o11y_session" || cleared[0].MaxAge >= 0 {
		t.Errorf("Set-Cookie = %v, want o11y_session deleted", res.Header.Values("Set-Cookie"))
	}
}

func TestCrossSiteRequestsAreRejected(t *testing.T) {
	a := NewApp(t)
	login := map[string]string{"email": "ana@example.com", "password": password}

	cases := []struct {
		name    string
		headers map[string]string
	}{
		{"without Sec-Fetch-Site or Origin", nil},
		{"from another site", map[string]string{"Sec-Fetch-Site": "cross-site"}},
		{"from a sibling subdomain", map[string]string{"Sec-Fetch-Site": "same-site"}},
		{"with an Origin of another host", map[string]string{"Origin": "http://evil.example"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, body := a.send(t, http.MethodPost, "/api/login", login, c.headers)

			assertError(t, res, body, http.StatusForbidden, "csrf_rejected")
		})
	}
}

func TestSameOriginRequestsPass(t *testing.T) {
	a := NewApp(t)
	login := map[string]string{"email": "ana@example.com", "password": password}

	for name, headers := range map[string]map[string]string{
		"with Sec-Fetch-Site same-origin": {"Sec-Fetch-Site": "same-origin"},
		"with an Origin of the same host": {"Origin": a.URL},
	} {
		t.Run(name, func(t *testing.T) {
			res, body := a.send(t, http.MethodPost, "/api/login", login, headers)

			assertError(t, res, body, http.StatusUnauthorized, "invalid_credentials")
		})
	}
}

// SDKs in browsers send Events from the origin of their host application.
func TestIngestAcceptsCrossSiteRequests(t *testing.T) {
	a := NewApp(t)

	res, body := a.send(t, http.MethodPost, core.Path, map[string]any{"events": []any{}},
		map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://shop.example"})

	assertError(t, res, body, http.StatusUnauthorized, "ingest_key_missing")
}

func changePassword(t *testing.T, a *App, email, current string) (*http.Response, string) {
	t.Helper()
	return a.send(t, http.MethodPost, "/api/password", map[string]string{
		"email": email, "current_password": current, "password": "a brand new password",
	}, sameOrigin)
}
