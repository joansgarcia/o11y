package apis_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const (
	password         = "correct horse battery"
	bootstrapMessage = "no Admin yet: open the installation URL to create the first one"
)

var sameOrigin = map[string]string{"Sec-Fetch-Site": "same-origin"}

func startAppWithLogs(t *testing.T, logs *Logs, options ...Option) *App {
	t.Helper()

	a, err := StartApp(t, t.TempDir(), append(options, WithLogs(logs))...)
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	return a
}

func startAppAt(t *testing.T, dir string, options ...Option) *App {
	t.Helper()

	a, err := StartApp(t, dir, options...)
	if err != nil {
		t.Fatalf("start app: %v", err)
	}
	return a
}

func startAppWithAdmin(t *testing.T, email string, options ...Option) *App {
	t.Helper()

	logs := &Logs{}
	a := startAppWithLogs(t, logs, options...)
	bootstrap(t, a, bootstrapToken(t, logs), email)
	return a
}

func sessionCookie(t *testing.T, res *http.Response) *http.Cookie {
	t.Helper()

	for _, cookie := range res.Cookies() {
		if cookie.Name == "trace_session" && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("no trace_session cookie in %v", res.Header.Values("Set-Cookie"))
	return nil
}

func bootstrap(t *testing.T, a *App, token, email string) {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/bootstrap", map[string]string{
		"token": token, "email": email, "password": password,
	}, sameOrigin)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("bootstrap status = %d, want %d; body: %s", res.StatusCode, http.StatusCreated, body)
	}
}

func assertError(t *testing.T, res *http.Response, body string, status int, code string) {
	t.Helper()

	if res.StatusCode != status {
		t.Errorf("status = %d, want %d; body: %s", res.StatusCode, status, body)
	}
	var got struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode error body %q: %v", body, err)
	}
	if got.Error.Code != code {
		t.Errorf("error code = %q, want %q", got.Error.Code, code)
	}
}

// bootstrapToken reads the token of the installation URL the app logs.
func bootstrapToken(t *testing.T, logs *Logs) string {
	t.Helper()

	record := logs.Wait(t, bootstrapMessage)
	raw, _ := record["url"].(string)
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse installation URL %q: %v", raw, err)
	}
	token := parsed.Query().Get("token")
	if parsed.Path != "/bootstrap" || token == "" {
		t.Fatalf("installation URL = %q, want /bootstrap?token=<token>", raw)
	}
	return token
}

// send encodes body as JSON unless it is nil.
func (a *App) send(t *testing.T, method, path string, body any, headers map[string]string) (*http.Response, string) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		reader = strings.NewReader(string(encoded))
	}
	req, err := http.NewRequestWithContext(t.Context(), method, a.URL+path, reader)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	res, err := a.Client.Do(req)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	content, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return res, string(content)
}

// signIn returns the Cookie header of a session of the Admin email.
func signIn(t *testing.T, a *App, email string) map[string]string {
	t.Helper()
	return signInWith(t, a, email, password)
}

func signInWith(t *testing.T, a *App, email, secret string) map[string]string {
	t.Helper()

	res, body := a.send(t, http.MethodPost, "/api/login", map[string]string{"email": email, "password": secret}, sameOrigin)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("login status = %d, want %d; body: %s", res.StatusCode, http.StatusNoContent, body)
	}
	cookie := sessionCookie(t, res)
	return map[string]string{"Cookie": cookie.Name + "=" + cookie.Value}
}

func getJSON(t *testing.T, a *App, cookie map[string]string, path string, into any) {
	t.Helper()

	res, body := a.send(t, http.MethodGet, path, nil, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("GET %s = %d %s, want 200", path, res.StatusCode, body)
	}
	if err := json.Unmarshal([]byte(body), into); err != nil {
		t.Fatalf("decode %s %q: %v", path, body, err)
	}
}

func withHeaders(sets ...map[string]string) map[string]string {
	headers := map[string]string{}
	for _, set := range sets {
		maps.Copy(headers, set)
	}
	return headers
}
