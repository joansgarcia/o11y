package apis_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/joansgarcia/trace/apis"
)

func TestVersionIsTheOneOfTheBinary(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com", func(c *apis.Config) { c.Version = "v1.4.0" })
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodGet, "/api/version", nil, cookie)

	if want := `{"version":"v1.4.0"}`; res.StatusCode != http.StatusOK || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want 200 %s", res.StatusCode, body, want)
	}
}
