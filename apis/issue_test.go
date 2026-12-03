package apis_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/trace/core"
)

func TestIssuesOfAnEmptyInstanceAreAnEmptyList(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")

	res, body := a.send(t, http.MethodGet, "/api/issues", nil, cookie)

	if want := `{"issues":[]}`; res.StatusCode != http.StatusOK || strings.TrimSpace(body) != want {
		t.Errorf("response = %d %s, want 200 %s", res.StatusCode, body, want)
	}
}

func TestIssuesListsTheIssuesOfEveryProject(t *testing.T) {
	a := startAppWithAdmin(t, "ana@example.com")
	cookie := signIn(t, a, "ana@example.com")
	for _, name := range []string{"shop", "billing"} {
		project, _, err := a.Projects().Create(t.Context(), name, name)
		if err != nil {
			t.Fatalf("create project: %v", err)
		}
		event := core.RawEvent{EventID: "0190b7a4-7c1e-7000-8000-000000000001", Level: core.LevelError, Exceptions: []core.Exception{{Type: "Error", Message: name}}}
		if _, err := core.Record(t.Context(), a.Database().Data, project.ID, time.Now(), event); err != nil {
			t.Fatalf("record event: %v", err)
		}
	}

	res, body := a.send(t, http.MethodGet, "/api/issues", nil, cookie)

	var got struct {
		Issues []struct {
			Title string `json:"title"`
		} `json:"issues"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("response = %d %s, want 200 with a list of Issues", res.StatusCode, body)
	}
	titles := make([]string, len(got.Issues))
	for i, issue := range got.Issues {
		titles[i] = issue.Title
	}
	if want := []string{"Error: shop", "Error: billing"}; !slices.Equal(titles, want) {
		t.Errorf("titles = %v, want %v", titles, want)
	}
}
