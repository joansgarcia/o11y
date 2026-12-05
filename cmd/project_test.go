package cmd_test

import (
	"strings"
	"testing"
)

type projectOutput struct {
	Project struct {
		Slug string `json:"slug"`
	} `json:"project"`
	Key struct {
		ID         string `json:"id"`
		Key        string `json:"key"`
		LastDigits string `json:"last_digits"`
	} `json:"key"`
}

func TestProjectCreatePrintsDefaultKey(t *testing.T) {
	dir := newMigratedDir(t)

	res := execute(t, "project", "create", "--name=Shop", "--slug=shop", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got projectOutput
	decodeJSON(t, res, &got)
	if got.Project.Slug != "shop" {
		t.Errorf("slug = %q, want shop", got.Project.Slug)
	}
	if !strings.HasPrefix(got.Key.Key, "trace_") {
		t.Errorf("key = %q, want a trace_ key", got.Key.Key)
	}
	if !strings.HasSuffix(got.Key.Key, got.Key.LastDigits) {
		t.Errorf("last_digits = %q, not the end of the key", got.Key.LastDigits)
	}
}

func TestProjectCreateDerivesSlugFromName(t *testing.T) {
	dir := newMigratedDir(t)

	res := execute(t, "project", "create", "--name=My Shop", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got projectOutput
	decodeJSON(t, res, &got)
	if got.Project.Slug != "my-shop" {
		t.Errorf("slug = %q, want my-shop", got.Project.Slug)
	}
}

func TestProjectCreateRejectsInvalidOrTakenSlug(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")

	invalid := execute(t, "project", "create", "--name=Blog", "--slug=Bad Slug", "--dir="+dir)
	taken := execute(t, "project", "create", "--name=Other", "--slug=shop", "--dir="+dir)

	assertFailure(t, invalid, "slug: invalid")
	assertFailure(t, taken, "slug: taken")
	assertProjects(t, dir, "shop")
}

func TestProjectListShowsProjects(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop", "blog")

	res := execute(t, "project", "list", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Projects []struct {
			Slug string `json:"slug"`
		} `json:"projects"`
	}
	decodeJSON(t, res, &got)
	if len(got.Projects) != 2 {
		t.Errorf("projects = %d, want 2", len(got.Projects))
	}
}

func TestProjectCreateExitsWithThreeWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	holdDir(t, dir)

	res := execute(t, "project", "create", "--name=Blog", "--slug=blog", "--dir="+dir)

	if res.Code != 3 {
		t.Errorf("code = %d, want 3; stderr:\n%s", res.Code, res.Stderr)
	}
}

// newMigratedDir returns a data directory at the current schema that no
// process holds, so the binary can open it.
func newMigratedDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	schema := loadSchema(t)
	migrateTo(t, dir, len(schema.Ingest), len(schema.Data))
	return dir
}

func TestProjectCreateRejectsShortOrLetterlessNameOrSlug(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"numeric name", []string{"--name=123", "--slug=shop"}, "name: invalid"},
		{"short name", []string{"--name=ab", "--slug=shop"}, "name: invalid"},
		{"numeric slug", []string{"--name=Shop", "--slug=123"}, "slug: invalid"},
		{"short slug", []string{"--name=Shop", "--slug=ab"}, "slug: invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newMigratedDir(t)

			res := execute(t, append([]string{"project", "create", "--dir=" + dir}, tc.args...)...)

			assertFailure(t, res, tc.want)
		})
	}
}
