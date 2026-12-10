package cmd_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/joansgarcia/o11y/core"
	"github.com/joansgarcia/o11y/migrations"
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

func TestRestoreUndoRestoresDataBeforeLastRestore(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := filepath.Join(t.TempDir(), "copy.db")
	assertSuccess(t, execute(t, "backup", "--out="+backup, "--dir="+dir))
	createProjects(t, dir, "blog")
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	createProjects(t, dir, "docs")
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))

	res := execute(t, "restore", "--undo", "--dir="+dir)

	assertSuccess(t, res)
	assertProjects(t, dir, "docs", "shop")
}

func TestRestoreUndoRefusesWithoutPreviousRestore(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	assertSuccess(t, execute(t, "backup", "--dir="+dir))

	res := execute(t, "restore", "--undo", "--dir="+dir)

	assertFailure(t, res, "nothing to undo")
	assertProjects(t, dir, "shop")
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

type listedBackup struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	CreatedAt string `json:"created_at"`
	Projects  *int   `json:"projects"`
	Issues    *int   `json:"issues"`
	Size      int64  `json:"size"`
}

func TestBackupListShowsDamagedCopyWithoutContents(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	if err := os.Mkdir(filepath.Join(dir, "backups"), 0o750); err != nil {
		t.Fatal(err)
	}
	damaged := filepath.Join(dir, "backups", "o11y-20261201T090000Z.db")
	writeFile(t, damaged, []byte(strings.Repeat("garbage", 1000)))

	res := execute(t, "backup", "list", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Backups []listedBackup `json:"backups"`
	}
	decodeJSON(t, res, &got)
	if len(got.Backups) != 1 || got.Backups[0].Path != damaged || got.Backups[0].Projects != nil || got.Backups[0].Issues != nil {
		t.Errorf("backups = %v, want only %s with null counts", got.Backups, damaged)
	}
}

func TestBackupListCountsPreMigrateCopyOfOlderSchema(t *testing.T) {
	dir := t.TempDir()
	migrateTo(t, dir, len(loadSchema(t).Ingest), 7)
	assertSuccess(t, execute(t, "migrate", "apply", "--dir="+dir))

	res := execute(t, "backup", "list", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Backups []listedBackup `json:"backups"`
	}
	decodeJSON(t, res, &got)
	want := listedBackup{Path: filepath.Join(dir, "backups", "pre-migrate-7-9.db"), Kind: "pre-migrate", Projects: ptr(0), Issues: ptr(0)}
	if len(got.Backups) != 1 {
		t.Fatalf("backups = %v, want %s", got.Backups, want)
	}
	b := got.Backups[0]
	b.CreatedAt, b.Size = "", 0
	if !reflect.DeepEqual(b, want) {
		t.Errorf("backup = %s, want %s", b, want)
	}
}

func (b listedBackup) String() string {
	count := func(n *int) string {
		if n == nil {
			return "null"
		}
		return strconv.Itoa(*n)
	}
	return fmt.Sprintf("{%s %s %s projects=%s issues=%s}", filepath.Base(b.Path), b.Kind, b.CreatedAt, count(b.Projects), count(b.Issues))
}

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

func createProject(t *testing.T, s *core.Database, slug string) string {
	t.Helper()

	project, _, err := core.NewProjects(s.Data).Create(t.Context(), slug, slug)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project.ID
}

func recordIssue(t *testing.T, s *core.Database, projectID, errType string) {
	t.Helper()

	events, err := core.DecodeBatch([]byte(fmt.Sprintf(`{"events": [{
		"event_id": "0190b7a4-7c1e-7000-8000-%012d",
		"timestamp": "2026-11-27T10:00:00.000Z",
		"platform": "javascript",
		"sdk": {"name": "o11y-js", "version": "0.1.0"},
		"exceptions": [{"type": %q, "message": "x is undefined"}]
	}]}`, time.Now().UnixNano()%1e12, errType)))
	if err != nil {
		t.Fatalf("decode event: %v", err)
	}
	if _, err := core.Record(t.Context(), s.Data, projectID, time.Now(), events[0]); err != nil {
		t.Fatalf("record event: %v", err)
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

func TestBackupListShowsNewestFirstWithWhatEachHolds(t *testing.T) {
	dir := t.TempDir()
	s := openMigrated(t, dir)
	shop := createProject(t, s, "shop")
	recordIssue(t, s, shop, "TypeError")
	if err := os.Mkdir(filepath.Join(dir, "backups"), 0o750); err != nil {
		t.Fatal(err)
	}
	older := filepath.Join(dir, "backups", "o11y-20261201T090000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+older, "--dir="+dir))
	createProject(t, s, "blog")
	recordIssue(t, s, shop, "RangeError")
	newer := filepath.Join(dir, "backups", "pre-restore-20261202T090000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+newer, "--dir="+dir))

	res := execute(t, "backup", "list", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Backups []listedBackup `json:"backups"`
	}
	decodeJSON(t, res, &got)
	want := []listedBackup{
		{Path: newer, Kind: "pre-restore", CreatedAt: "2026-12-02T09:00:00Z", Projects: ptr(2), Issues: ptr(2)},
		{Path: older, Kind: "backup", CreatedAt: "2026-12-01T09:00:00Z", Projects: ptr(1), Issues: ptr(1)},
	}
	if len(got.Backups) != len(want) {
		t.Fatalf("backups = %+v, want %+v", got.Backups, want)
	}
	for i, b := range got.Backups {
		if b.Size <= 0 {
			t.Errorf("backups[%d].size = %d, want the file size", i, b.Size)
		}
		b.Size = 0
		if !reflect.DeepEqual(b, want[i]) {
			t.Errorf("backups[%d] = %s, want %s", i, b, want[i])
		}
	}
}

func ptr(n int) *int {
	return &n
}
