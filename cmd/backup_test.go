package cmd_test

import (
	"errors"
	"fmt"
	"io/fs"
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

type listedBackup struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	CreatedAt string `json:"created_at"`
	Projects  *int   `json:"projects"`
	Issues    *int   `json:"issues"`
	Size      int64  `json:"size"`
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

func TestBackupListShowsNewestFirstWithWhatEachHolds(t *testing.T) {
	dir := t.TempDir()
	s := openMigrated(t, dir)
	shop := createProject(t, s, "shop")
	recordIssue(t, s, shop, 1)
	backups := createBackupDir(t, dir)
	older := filepath.Join(backups, "o11y-20261201T090000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+older, "--dir="+dir))
	createProject(t, s, "blog")
	recordIssue(t, s, shop, 2)
	newer := filepath.Join(backups, "pre-restore-20261202T090000.000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+newer, "--dir="+dir))

	got := listBackups(t, dir)

	want := []listedBackup{
		{Path: newer, Kind: "pre-restore", CreatedAt: "2026-12-02T09:00:00Z", Projects: ptr(2), Issues: ptr(2)},
		{Path: older, Kind: "backup", CreatedAt: "2026-12-01T09:00:00Z", Projects: ptr(1), Issues: ptr(1)},
	}
	if len(got) != len(want) {
		t.Fatalf("backups = %+v, want %+v", got, want)
	}
	for i, b := range got {
		if b.Size <= 0 {
			t.Errorf("backups[%d].size = %d, want the file size", i, b.Size)
		}
		b.Size = 0
		if !reflect.DeepEqual(b, want[i]) {
			t.Errorf("backups[%d] = %s, want %s", i, b, want[i])
		}
	}
}

func TestBackupListShowsDamagedCopyWithoutContents(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	damaged := filepath.Join(createBackupDir(t, dir), "o11y-20261201T090000Z.db")
	writeFile(t, damaged, []byte(strings.Repeat("garbage", 1000)))

	got := listBackups(t, dir)

	if len(got) != 1 || got[0].Path != damaged || got[0].Projects != nil || got[0].Issues != nil {
		t.Errorf("backups = %v, want only %s with null counts", got, damaged)
	}
}

func TestBackupListCountsPreMigrateCopyOfOlderSchema(t *testing.T) {
	dir := t.TempDir()
	schema := loadSchema(t)
	// Version 7 predates live_projects.
	migrateTo(t, dir, len(schema.Ingest), 7)
	assertSuccess(t, execute(t, "migrate", "apply", "--dir="+dir))

	got := listBackups(t, dir)

	name := fmt.Sprintf("pre-migrate-7-%d.db", len(schema.Data))
	want := listedBackup{Path: filepath.Join(dir, "backups", name), Kind: "pre-migrate", Projects: ptr(0), Issues: ptr(0)}
	if len(got) != 1 {
		t.Fatalf("backups = %v, want %s", got, want)
	}
	b := got[0]
	b.CreatedAt, b.Size = "", 0
	if !reflect.DeepEqual(b, want) {
		t.Errorf("backup = %s, want %s", b, want)
	}
}

func TestBackupPruneKeepsNewestPreRestoresAndOtherCopies(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backups := createBackupDir(t, dir)
	backup := filepath.Join(backups, "o11y-20261201T090000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+backup, "--dir="+dir))
	for range 3 {
		assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	}
	before := listBackups(t, dir)
	wal := before[1].Path + "-wal"
	writeFile(t, wal, []byte("wal"))

	res := execute(t, "backup", "prune", "--keep=1", "--dir="+dir)

	assertSuccess(t, res)
	if _, err := os.Stat(wal); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s: %v, want it removed with its copy", wal, err)
	}
	got := make([]string, 0, 2)
	for _, b := range listBackups(t, dir) {
		got = append(got, b.Path)
	}
	want := []string{before[0].Path, backup}
	if !slices.Equal(got, want) {
		t.Errorf("backups = %v, want %v", got, want)
	}
}

func TestBackupPruneDoesNotCountCopiesRestoreRefuses(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := writeBackup(t)
	for range 3 {
		assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	}
	before := listBackups(t, dir)
	writeFile(t, before[0].Path+"-wal", []byte("wal"))

	assertSuccess(t, execute(t, "backup", "prune", "--keep=1", "--dir="+dir))

	got := make([]string, 0, 2)
	for _, b := range listBackups(t, dir) {
		got = append(got, b.Path)
	}
	want := []string{before[0].Path, before[1].Path}
	if !slices.Equal(got, want) {
		t.Errorf("backups = %v, want %v", got, want)
	}
}

func TestBackupPruneKeepZeroRemovesEveryPreRestore(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := filepath.Join(createBackupDir(t, dir), "o11y-20261201T090000Z.db")
	assertSuccess(t, execute(t, "backup", "--out="+backup, "--dir="+dir))
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))

	assertSuccess(t, execute(t, "backup", "prune", "--keep=0", "--dir="+dir))

	if got := listBackups(t, dir); len(got) != 1 || got[0].Path != backup {
		t.Errorf("backups = %v, want only %s", got, backup)
	}
}

func TestBackupPruneRefusesBadKeep(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"missing", nil, "--keep is required"},
		{"negative", []string{"--keep=-1"}, "--keep must be 0 or more"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			createProjects(t, dir, "shop")
			assertSuccess(t, execute(t, "restore", writeBackup(t), "--dir="+dir))

			res := execute(t, append([]string{"backup", "prune", "--dir=" + dir}, c.args...)...)

			assertFailure(t, res, c.want)
			if got := listBackups(t, dir); len(got) != 1 {
				t.Errorf("backups = %v, want the pre-restore copy kept", got)
			}
		})
	}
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

func TestRestoreUndoUndoesAndRedoesLastRestore(t *testing.T) {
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
	assertSuccess(t, execute(t, "restore", "--undo", "--dir="+dir))
	assertProjects(t, dir, "shop")
}

func TestRestoreUndoSkipsCopyWithWAL(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := writeBackup(t)
	createProjects(t, dir, "blog")
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	createProjects(t, dir, "docs")
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	writeFile(t, listBackups(t, dir)[0].Path+"-wal", []byte("wal"))

	res := execute(t, "restore", "--undo", "--dir="+dir)

	assertSuccess(t, res)
	assertProjects(t, dir, "blog", "shop")
}

func TestRestoreUndoRefusesAfterRestoreWithoutData(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := writeBackup(t)
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Remove(filepath.Join(dir, core.DataFile+suffix)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))

	res := execute(t, "restore", "--undo", "--dir="+dir)

	assertFailure(t, res, "nothing to undo")
	assertProjects(t, dir, "other")
}

func TestRestoreUndoRefusesFile(t *testing.T) {
	dir := t.TempDir()
	createProjects(t, dir, "shop")
	backup := writeBackup(t)
	assertSuccess(t, execute(t, "restore", backup, "--dir="+dir))

	res := execute(t, "restore", backup, "--undo", "--dir="+dir)

	assertFailure(t, res, "--undo takes no <file>")
	assertProjects(t, dir, "other")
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

// recordIssue records the n-th Event, which starts an Issue of its own.
func recordIssue(t *testing.T, s *core.Database, projectID string, n int) {
	t.Helper()

	events, err := core.DecodeBatch([]byte(fmt.Sprintf(`{"events": [{
		"event_id": "0190b7a4-7c1e-7000-8000-%012[1]d",
		"timestamp": "2026-11-27T10:00:00.000Z",
		"platform": "javascript",
		"sdk": {"name": "o11y-js", "version": "0.1.0"},
		"exceptions": [{"type": "Error%[1]d", "message": "x is undefined"}]
	}]}`, n)))
	if err != nil {
		t.Fatalf("decode event: %v", err)
	}
	if _, err := core.Record(t.Context(), s.Data, projectID, time.Date(2026, 11, 27, 10, 0, 1, 0, time.UTC), events[0]); err != nil {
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

func createBackupDir(t *testing.T, dir string) string {
	t.Helper()

	path, err := core.CreateBackupDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func listBackups(t *testing.T, dir string) []listedBackup {
	t.Helper()

	res := execute(t, "backup", "list", "--json", "--dir="+dir)
	assertSuccess(t, res)
	var got struct {
		Backups []listedBackup `json:"backups"`
	}
	decodeJSON(t, res, &got)
	return got.Backups
}

func ptr(n int) *int {
	return &n
}
