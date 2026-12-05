package cmd_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/joansgarcia/trace/core"
	"github.com/joansgarcia/trace/migrations"
)

func TestBackupCopiesDataWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	s := openMigrated(t, dir)
	createProject(t, s, "shop")

	res := execute(t, "backup", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Path string `json:"path"`
	}
	decodeJSON(t, res, &got)
	if parent := filepath.Dir(got.Path); parent != filepath.Join(dir, "backups") {
		t.Errorf("backup in %s, want in the backups directory", parent)
	}
	other := t.TempDir()
	assertSuccess(t, execute(t, "restore", got.Path, "--dir="+other))
	assertProjects(t, other, "shop")
}

func TestBackupRefusesExistingOut(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	out := filepath.Join(dir, core.DataFile)

	res := execute(t, "backup", "--out="+out, "--dir="+dir)

	if res.Code != 1 {
		t.Errorf("code = %d, want 1", res.Code)
	}
	assertProjects(t, dir, "shop")
}

func TestBackupRefusesNewerDatabase(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	setVersion(t, dir, 999)

	res := execute(t, "backup", "--dir="+dir)

	assertFailure(t, res, "data.db schema version 999 is newer than this binary supports")
}

func TestRestoreReplacesDataAndKeepsPreviousAndQueue(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := filepath.Join(t.TempDir(), "copy.db")
	assertSuccess(t, execute(t, "backup", "--out="+backup, "--dir="+dir))
	createProjects(t, dir, "blog")
	queue := readFile(t, filepath.Join(dir, core.IngestFile))

	res := execute(t, "restore", backup, "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Previous string `json:"previous"`
	}
	decodeJSON(t, res, &got)
	if name := filepath.Base(got.Previous); !strings.HasPrefix(name, "pre-restore-") {
		t.Errorf("previous = %q, want a pre-restore-<ts>.db", got.Previous)
	}
	if string(readFile(t, filepath.Join(dir, core.IngestFile))) != string(queue) {
		t.Error("ingest.db changed")
	}
	serve(t, dir)
	assertProjects(t, dir, "shop")
	other := t.TempDir()
	assertSuccess(t, execute(t, "restore", got.Previous, "--dir="+other))
	assertProjects(t, other, "blog", "shop")
}

func TestRestoreWithoutFileShowsUsage(t *testing.T) {
	res := execute(t, "restore")

	assertFailure(t, res, "restore <file>")
}

func TestRestoreExitsWithThreeWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := filepath.Join(t.TempDir(), "copy.db")
	assertSuccess(t, execute(t, "backup", "--out="+backup, "--dir="+dir))
	holdDir(t, dir)

	res := execute(t, "restore", backup, "--dir="+dir)

	if res.Code != 3 {
		t.Errorf("code = %d, want 3; stderr:\n%s", res.Code, res.Stderr)
	}
}

func TestRestoreRefusesBadFileAndKeepsData(t *testing.T) {
	cases := []struct {
		name   string
		source func(t *testing.T) string
		want   string
	}{
		{"not a database", func(t *testing.T) string {
			path := filepath.Join(t.TempDir(), "copy.db")
			writeFile(t, path, []byte(strings.Repeat("garbage", 1000)))
			return path
		}, "not a database"},
		{"damaged pages", func(t *testing.T) string {
			path := writeBackup(t)
			content := readFile(t, path)
			clear(content[len(content)/2:])
			writeFile(t, path, content)
			return path
		}, "integrity check"},
		{"newer schema", func(t *testing.T) string {
			dir := t.TempDir()
			createProjects(t, dir, "other")
			setVersion(t, dir, 999)
			return filepath.Join(dir, core.DataFile)
		}, "newer than this binary supports"},
		{"empty database", func(t *testing.T) string {
			path := filepath.Join(t.TempDir(), "copy.db")
			writeFile(t, path, nil)
			return path
		}, "not a backup"},
		{"queue file", func(t *testing.T) string {
			dir := t.TempDir()
			createProjects(t, dir, "other")
			return filepath.Join(dir, core.IngestFile)
		}, "not a backup"},
		{"missing file", func(t *testing.T) string {
			return filepath.Join(t.TempDir(), "typo.db")
		}, "no such file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			createProjects(t, dir, "shop")
			data := readFile(t, filepath.Join(dir, core.DataFile))

			res := execute(t, "restore", c.source(t), "--dir="+dir)

			assertFailure(t, res, c.want)
			if string(readFile(t, filepath.Join(dir, core.DataFile))) != string(data) {
				t.Error("data.db changed")
			}
		})
	}
}

func TestRestoreRefusesNewerDatabase(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	setVersion(t, dir, 999)

	res := execute(t, "restore", writeBackup(t), "--dir="+dir)

	assertFailure(t, res, "data.db schema version 999 is newer than this binary supports")
}

func TestRestoreReplacesDamagedData(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	writeFile(t, filepath.Join(dir, core.DataFile), []byte(strings.Repeat("garbage", 1000)))

	res := execute(t, "restore", writeBackup(t), "--dir="+dir)

	assertSuccess(t, res)
	assertProjects(t, dir, "other")
}

// openMigrated holds dir until the test ends, as a running server does.
func openMigrated(t *testing.T, dir string) *core.Database {
	t.Helper()

	s, err := core.Open(dir)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := migrations.Apply(t.Context(), s, loadSchema(t)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return s
}

func createProjects(t *testing.T, dir string, slugs ...string) {
	t.Helper()

	s := openMigrated(t, dir)
	for _, slug := range slugs {
		createProject(t, s, slug)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
}

func createProject(t *testing.T, s *core.Database, slug string) {
	t.Helper()

	if _, _, err := core.NewProjects(s.Data).Create(t.Context(), slug, slug); err != nil {
		t.Fatalf("create project: %v", err)
	}
}

func assertProjects(t *testing.T, dir string, want ...string) {
	t.Helper()

	s := openMigrated(t, dir)
	projects, err := core.NewProjects(s.Data).List(t.Context())
	if err != nil {
		t.Fatalf("list projects: %v", err)
	}
	got := make([]string, 0, len(projects))
	for _, p := range projects {
		got = append(got, p.Slug)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("projects = %v, want %v", got, want)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}
}

func writeBackup(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	createProjects(t, dir, "other")
	path := filepath.Join(t.TempDir(), "copy.db")
	assertSuccess(t, execute(t, "backup", "--out="+path, "--dir="+dir))
	return path
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()

	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}
