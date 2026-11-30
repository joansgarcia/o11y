package apis_test

import (
	"net/http"
	"testing"

	"github.com/joansgarcia/trace/core"
)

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
