package cmd_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMigrateApplyAppliesPendingAfterBackup(t *testing.T) {
	dir := t.TempDir()
	migrateTo(t, dir, 1, 1)
	latest := len(loadSchema(t).Data)

	res := execute(t, "migrate", "apply", "--dir="+dir)

	assertSuccess(t, res)
	want := fmt.Sprintf("data.db: migrated from version 1 to %d", latest)
	if !strings.Contains(res.Stdout, want) {
		t.Errorf("stdout = %q, want one containing %q", res.Stdout, want)
	}
	backup := filepath.Join(dir, "backups", fmt.Sprintf("pre-migrate-1-%d.db", latest))
	if _, err := os.Stat(backup); err != nil {
		t.Errorf("backup: %v", err)
	}
}

func TestMigrateApplyReportsMigratedFilesAsJSON(t *testing.T) {
	dir := t.TempDir()
	schema := loadSchema(t)
	migrateTo(t, dir, len(schema.Ingest), 1)

	res := execute(t, "migrate", "apply", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Files []struct {
			File string `json:"file"`
			From int    `json:"from"`
			To   int    `json:"to"`
		} `json:"files"`
	}
	decodeJSON(t, res, &got)
	want := fmt.Sprintf("[{ingest.db %d %d} {data.db 1 %d}]", len(schema.Ingest), len(schema.Ingest), len(schema.Data))
	if fmt.Sprint(got.Files) != want {
		t.Errorf("files = %v, want %s", got.Files, want)
	}
}

func TestMigrateApplyRefusesMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "typo")

	res := execute(t, "migrate", "apply", "--dir="+dir)

	if res.Code != 1 {
		t.Errorf("code = %d, want 1", res.Code)
	}
	if want := "data directory " + dir + " does not exist"; !strings.Contains(res.Stderr, want) {
		t.Errorf("stderr = %q, want one containing %q", res.Stderr, want)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("stat %s = %v, want it not created", dir, err)
	}
}

func TestMigrateApplyExitsWithThreeWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	holdDir(t, dir)

	res := execute(t, "migrate", "apply", "--dir="+dir)

	if res.Code != 3 {
		t.Errorf("code = %d, want 3; stderr:\n%s", res.Code, res.Stderr)
	}
	if !strings.Contains(res.Stderr, "in use by another process") {
		t.Errorf("stderr = %q, want the data directory in use", res.Stderr)
	}
}

func TestMigrateApplyRefusesNewerDatabase(t *testing.T) {
	dir := t.TempDir()
	migrateTo(t, dir, len(loadSchema(t).Ingest), len(loadSchema(t).Data))
	setVersion(t, dir, 999)

	res := execute(t, "migrate", "apply", "--dir="+dir)

	if res.Code == 0 {
		t.Fatal("code = 0, want an error")
	}
	want := "data.db schema version 999 is newer than this binary supports"
	if !strings.Contains(res.Stderr, want) {
		t.Errorf("stderr = %q, want one containing %q", res.Stderr, want)
	}
}

func TestMigrateStatusReportsVersionsAsJSON(t *testing.T) {
	dir := t.TempDir()
	schema := loadSchema(t)
	migrateTo(t, dir, len(schema.Ingest), 1)

	res := execute(t, "migrate", "status", "--json", "--dir="+dir)

	assertSuccess(t, res)
	var got struct {
		Files []struct {
			File     string `json:"file"`
			Current  int    `json:"current"`
			Expected int    `json:"expected"`
		} `json:"files"`
	}
	decodeJSON(t, res, &got)
	want := fmt.Sprintf("[{ingest.db %d %d} {data.db 1 %d}]", len(schema.Ingest), len(schema.Ingest), len(schema.Data))
	if fmt.Sprint(got.Files) != want {
		t.Errorf("files = %v, want %s", got.Files, want)
	}
}

func TestMigrateStatusWorksWhileServerRuns(t *testing.T) {
	dir := t.TempDir()
	migrateTo(t, dir, 1, 1)
	holdDir(t, dir)

	res := execute(t, "migrate", "status", "--dir="+dir)

	assertSuccess(t, res)
	want := []string{"data.db", "1", fmt.Sprint(len(loadSchema(t).Data))}
	if !slices.ContainsFunc(strings.Split(res.Stdout, "\n"), func(line string) bool {
		return slices.Equal(strings.Fields(line), want)
	}) {
		t.Errorf("stdout = %q, want a row %v", res.Stdout, want)
	}
}
