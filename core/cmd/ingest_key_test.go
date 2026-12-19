package cmd_test

import (
	"strings"
	"testing"

	"github.com/joansgarcia/o11y/core/engine"
)

func TestIngestKeyListShowsOnlyLastDigits(t *testing.T) {
	dir := newMigratedDir(t)
	created := createProjectWithKey(t, dir, "shop")
	assertSuccess(t, execute(t, "ingest-key", "create", "shop", "--label=ci", "--dir="+dir))

	res := execute(t, "ingest-key", "list", "shop", "--dir="+dir)

	assertSuccess(t, res)
	if strings.Contains(res.Stdout, created) {
		t.Errorf("list shows the full key:\n%s", res.Stdout)
	}
	if !strings.Contains(res.Stdout, "o11y_****"+created[len(created)-4:]) {
		t.Errorf("list does not show the last digits:\n%s", res.Stdout)
	}
}

func TestIngestKeyCreatePrintsFullKey(t *testing.T) {
	dir := newMigratedDir(t)
	assertSuccess(t, execute(t, "project", "create", "--name=Shop", "--slug=shop", "--dir="+dir))

	res := execute(t, "ingest-key", "create", "shop", "--label=ci", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Key string `json:"key"`
	}
	decodeJSON(t, res, &got)
	if !strings.HasPrefix(got.Key, engine.KeyPrefix) || strings.Contains(got.Key, "****") {
		t.Errorf("key = %q, want the full ingest key", got.Key)
	}
}

func TestIngestKeyRevokeRemovesFromList(t *testing.T) {
	dir := newMigratedDir(t)
	createProjectWithKey(t, dir, "shop")
	var listed struct {
		Keys []struct {
			ID    string `json:"id"`
			Label string `json:"label"`
		} `json:"keys"`
	}
	decodeJSON(t, execute(t, "ingest-key", "list", "shop", "--json", "--dir="+dir), &listed)
	if len(listed.Keys) != 1 {
		t.Fatalf("keys = %d, want 1", len(listed.Keys))
	}

	assertSuccess(t, execute(t, "ingest-key", "revoke", "shop", listed.Keys[0].ID, "--dir="+dir))

	after := execute(t, "ingest-key", "list", "shop", "--json", "--dir="+dir)
	assertSuccess(t, after)
	decodeJSON(t, after, &listed)
	if len(listed.Keys) != 0 {
		t.Errorf("keys after revoke = %d, want 0", len(listed.Keys))
	}
}

func TestIngestKeyUnknownProjectFails(t *testing.T) {
	dir := newMigratedDir(t)

	res := execute(t, "ingest-key", "list", "nope", "--dir="+dir)

	assertFailure(t, res, "project not found")
}

func createProjectWithKey(t *testing.T, dir, slug string) string {
	t.Helper()

	res := execute(t, "project", "create", "--name="+slug, "--slug="+slug, "--json", "--dir="+dir)
	assertSuccess(t, res)
	var got projectOutput
	decodeJSON(t, res, &got)
	return got.Key.Key
}

func TestIngestKeyListWithoutProjectListsEveryProject(t *testing.T) {
	dir := newMigratedDir(t)
	createProjectWithKey(t, dir, "shop")
	createProjectWithKey(t, dir, "blog")

	res := execute(t, "ingest-key", "list", "--dir="+dir)

	assertSuccess(t, res)
	for _, slug := range []string{"shop", "blog"} {
		if !strings.Contains(res.Stdout, slug) {
			t.Errorf("list lacks project %s:\n%s", slug, res.Stdout)
		}
	}
}
