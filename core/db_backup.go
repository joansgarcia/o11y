package core

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	backupDir        = "backups"
	backupTimeFormat = "20060102T150405Z"
	// A restore and its undo often run within the same second.
	preRestoreTimeFormat = "20060102T150405.000Z"
	backupMode           = 0o640
	snapshotMode         = 0o644
)

const (
	BackupKindBackup     BackupKind = "backup"
	BackupKindPreRestore BackupKind = "pre-restore"
	BackupKindPreMigrate BackupKind = "pre-migrate"
)

var backupPrefixes = map[BackupKind]string{
	BackupKindBackup:     "o11y-",
	BackupKindPreRestore: "pre-restore-",
	BackupKindPreMigrate: "pre-migrate-",
}

type BackupKind string

type BackupFile struct {
	Path      string
	Kind      BackupKind
	CreatedAt time.Time
	Size      int64
	// Contents is nil if the file cannot be read as a data.db.
	Contents *BackupContents
}

type BackupContents struct {
	Projects int
	Issues   int
}

type SchemaVersions struct {
	Ingest int
	Data   int
}

// Backup writes a verified snapshot of data.db to out, which must not exist,
// and returns its path. An empty out means backups/o11y-<UTC>.db. It only
// reads s, so it works while a server holds the data directory.
func Backup(ctx context.Context, s *Database, out string, now time.Time) (string, error) {
	if out == "" {
		if _, err := CreateBackupDir(s.dir); err != nil {
			return "", err
		}
		out = formatBackupPath(s.dir, BackupKindBackup, now.UTC().Format(backupTimeFormat))
	}
	if err := requireAbsent(out); err != nil {
		return "", err
	}
	if err := Snapshot(ctx, s.Data.Read, out, checkIntegrity); err != nil {
		return "", fmt.Errorf("back up %s: %w", DataFile, err)
	}
	return out, nil
}

// Snapshot writes a consistent copy of the database of pool to path,
// replacing it. A verify that is not nil must accept the copy first.
func Snapshot(ctx context.Context, pool *sql.DB, path string, verify func(ctx context.Context, path string) error) (err error) {
	// A crash mid-copy must not leave a partial backup under the final name,
	// and concurrent copies must not share a temporary file. VACUUM INTO
	// accepts the empty one.
	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := file.Name()
	defer func() { err = errors.Join(err, removeIfPresent(tmp)) }()
	if err := errors.Join(file.Chmod(snapshotMode), file.Close()); err != nil {
		return err
	}

	if _, err := pool.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return err
	}
	if verify != nil {
		if err := verify(ctx, tmp); err != nil {
			return err
		}
	}
	return os.Rename(tmp, path)
}

// Restore replaces data.db of dir with a copy of the backup source, keeping
// ingest.db. It takes the directory lock, and changes nothing unless source
// is sound and no newer than latest. It returns where it moved the previous
// data.db, empty if there was none.
func Restore(ctx context.Context, dir, source string, latest SchemaVersions, now time.Time) (previous string, err error) {
	lock, err := lockDir(dir)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, lock.Close()) }()

	data := filepath.Join(dir, DataFile)
	if err := refuseNewer(ctx, data, DataFile, latest.Data); err != nil {
		return "", err
	}
	if err := refuseNewer(ctx, filepath.Join(dir, IngestFile), IngestFile, latest.Ingest); err != nil {
		return "", err
	}

	// The checks run on the copy, so source cannot change between them and
	// the swap.
	tmp := data + ".restore.tmp"
	defer func() { err = errors.Join(err, removeIfPresent(tmp)) }()
	if err := copyBackup(source, tmp); err != nil {
		return "", err
	}
	if err := checkBackup(ctx, tmp, source, latest.Data); err != nil {
		return "", err
	}

	if previous, err = keepPrevious(ctx, dir, now); err != nil {
		return "", err
	}
	// SQLite would apply a WAL left behind to the restored file.
	if err := errors.Join(removeIfPresent(data+"-wal"), removeIfPresent(data+"-shm")); err != nil {
		return "", err
	}
	// The rename replaces data.db at once, so a crash never leaves dir
	// without it, which the next start would take for a new instance.
	if err := os.Rename(tmp, data); err != nil {
		return "", fmt.Errorf("restore %s: %w", DataFile, err)
	}
	syncDir(dir)
	return previous, nil
}

// ListBackups lists the copies of data.db in the backups directory of dir,
// newest first. It only reads them, so it works while a server runs.
func ListBackups(ctx context.Context, dir string) ([]BackupFile, error) {
	backups, err := listBackupFiles(dir)
	if err != nil {
		return nil, err
	}
	for i := range backups {
		backups[i].Contents = readContents(ctx, backups[i].Path)
	}
	return backups, nil
}

// LatestPreRestore returns the newest pre-restore copy in dir that a
// restore accepts, the data.db that the last restore replaced. It refuses
// if that restore found no data.db to replace, since restoring an older
// copy would not undo it.
func LatestPreRestore(dir string) (string, error) {
	backups, err := listBackupFiles(dir)
	if err != nil {
		return "", err
	}
	for _, b := range backups {
		switch {
		case b.Kind != BackupKindPreRestore || hasWAL(b.Path):
			continue
		case b.Size == 0:
			return "", fmt.Errorf("nothing to undo: the restore that left %s had no %s to keep", filepath.Base(b.Path), DataFile)
		}
		return b.Path, nil
	}
	return "", errors.New("nothing to undo: backups/ has no pre-restore-*.db")
}

// PrunePreRestores deletes the pre-restore copies in dir older than the keep
// newest that a restore accepts, together with the -wal file beside each one
// it deletes, and returns what it deleted. It leaves the other kinds of copy
// alone.
func PrunePreRestores(dir string, keep int) ([]string, error) {
	if keep < 0 {
		return nil, fmt.Errorf("--keep must be 0 or more, not %d", keep)
	}
	backups, err := listBackupFiles(dir)
	if err != nil {
		return nil, err
	}

	removed := []string{}
	kept := 0
	for _, b := range backups {
		if b.Kind != BackupKindPreRestore {
			continue
		}
		if kept < keep {
			if isRestorable(b) {
				kept++
			}
			continue
		}
		if err := errors.Join(removeIfPresent(b.Path+"-wal"), os.Remove(b.Path)); err != nil {
			return removed, fmt.Errorf("prune backups: %w", err)
		}
		removed = append(removed, b.Path)
	}
	return removed, nil
}

func CreateBackupDir(dir string) (string, error) {
	path := filepath.Join(dir, backupDir)
	if err := os.MkdirAll(path, dirMode); err != nil {
		return "", fmt.Errorf("create backups directory: %w", err)
	}
	return path, nil
}

func CheckVersion(name string, version, supported int) error {
	if version > supported {
		return fmt.Errorf("%s schema version %d is newer than this binary supports (%d): run a newer o11y", name, version, supported)
	}
	return nil
}

func formatBackupPath(dir string, kind BackupKind, stamp string) string {
	return filepath.Join(dir, backupDir, backupPrefixes[kind]+stamp+".db")
}

// refuseNewer lets an unreadable or missing file pass, because replacing a
// damaged data.db is what a restore is for.
func refuseNewer(ctx context.Context, path, name string, supported int) (err error) {
	db, openErr := openReadOnlyDB(path)
	if openErr != nil {
		return nil
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	var version int
	if db.Read.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version) != nil {
		return nil
	}
	return CheckVersion(name, version, supported)
}

func copyBackup(source, dest string) (err error) {
	// A copy of the file alone would silently drop what its WAL holds.
	if hasWAL(source) {
		return fmt.Errorf("%s has a WAL beside it, so it is not a backup: take one with 'o11y backup'", source)
	}

	return copyFile(source, dest)
}

func copyFile(source, dest string) (err error) {
	in, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("open %s: %w", source, err)
	}
	defer func() { err = errors.Join(err, in.Close()) }()

	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, backupMode)
	if err != nil {
		return fmt.Errorf("copy %s: %w", source, err)
	}
	defer func() { err = errors.Join(err, out.Close()) }()

	if _, err := io.Copy(out, in); err != nil {
		return fmt.Errorf("copy %s: %w", source, err)
	}
	return out.Sync()
}

func checkBackup(ctx context.Context, path, name string, supported int) (err error) {
	if err := checkIntegrity(ctx, path); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	db, err := openImmutable(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	var version, projects int
	err = db.QueryRowContext(ctx, `
		SELECT user_version, (SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'projects')
		FROM pragma_user_version`).Scan(&version, &projects)
	if err != nil {
		return fmt.Errorf("read schema of %s: %w", name, err)
	}
	if err := CheckVersion(name, version, supported); err != nil {
		return err
	}
	// A sound database may still be another one, such as ingest.db.
	if projects == 0 {
		return fmt.Errorf("%s is not a backup of %s", name, DataFile)
	}
	return nil
}

func checkIntegrity(ctx context.Context, path string) (err error) {
	db, err := openImmutable(path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	var result string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&result); err != nil {
		return fmt.Errorf("integrity check: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("integrity check failed: %s", result)
	}
	return nil
}

// openImmutable opens a file nothing else writes, without creating a WAL or
// any other file beside it.
func openImmutable(path string) (*sql.DB, error) {
	uri, err := buildFileURI(path, "immutable=1")
	if err != nil {
		return nil, err
	}
	return sql.Open("sqlite", uri)
}

// keepPrevious gives data.db of dir a second name, leaving it in place, and
// returns that name, or empty if there is no data.db. Without data.db it
// leaves an empty copy under that name, so an undo knows that the newest
// restore replaced nothing.
func keepPrevious(ctx context.Context, dir string, now time.Time) (string, error) {
	data := filepath.Join(dir, DataFile)
	_, statErr := os.Stat(data)
	if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
		return "", statErr
	}
	if _, err := CreateBackupDir(dir); err != nil {
		return "", err
	}
	previous := formatBackupPath(dir, BackupKindPreRestore, now.UTC().Format(preRestoreTimeFormat))
	if err := requireAbsent(previous); err != nil {
		return "", err
	}
	if statErr != nil {
		return "", os.WriteFile(previous, nil, backupMode)
	}

	foldWAL(ctx, data)
	// A WAL that could not be folded, as of a damaged file, holds commits,
	// so it is kept too.
	if hasWAL(data) {
		if err := copyFile(data+"-wal", previous+"-wal"); err != nil {
			return "", err
		}
	}
	if err := os.Link(data, previous); err != nil {
		return "", fmt.Errorf("keep %s: %w", DataFile, err)
	}
	return previous, nil
}

// foldWAL is best effort: it copies the WAL into the file, so that the file
// alone is complete.
func foldWAL(ctx context.Context, path string) {
	db, err := openDB(path)
	if err != nil {
		return
	}
	_ = checkpoint(ctx, db.Write)
	_ = db.Close()
}

func hasWAL(path string) bool {
	info, err := os.Stat(path + "-wal")
	return err == nil && info.Size() > 0
}

// syncDir is best effort, because not every platform can sync a directory.
func syncDir(dir string) {
	f, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = f.Sync()
	_ = f.Close()
}

func requireAbsent(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return fmt.Errorf("%s already exists", path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func removeIfPresent(path string) error {
	err := os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func listBackupFiles(dir string) ([]BackupFile, error) {
	entries, err := os.ReadDir(filepath.Join(dir, backupDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list backups: %w", err)
	}

	backups := make([]BackupFile, 0, len(entries))
	for _, entry := range entries {
		kind, stamp, ok := parseBackupName(entry.Name())
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("list backups: %w", err)
		}
		// Only o11y- and pre-restore- carry the time in their name. Parsing
		// accepts the milliseconds of pre-restore- too.
		created, err := time.Parse(backupTimeFormat, stamp)
		if err != nil {
			created = info.ModTime()
		}
		backups = append(backups, BackupFile{
			Path:      filepath.Join(dir, backupDir, entry.Name()),
			Kind:      kind,
			CreatedAt: created.UTC(),
			Size:      info.Size(),
		})
	}

	slices.SortFunc(backups, func(a, b BackupFile) int {
		return cmp.Or(b.CreatedAt.Compare(a.CreatedAt), strings.Compare(b.Path, a.Path))
	})
	return backups, nil
}

// isRestorable leaves out the empty copy that marks a restore with no
// data.db to keep, and a copy whose WAL could not be folded into it.
func isRestorable(b BackupFile) bool {
	return b.Size > 0 && !hasWAL(b.Path)
}

func parseBackupName(name string) (kind BackupKind, stamp string, ok bool) {
	base, isDB := strings.CutSuffix(name, ".db")
	if !isDB {
		return "", "", false
	}
	for kind, prefix := range backupPrefixes {
		if stamp, found := strings.CutPrefix(base, prefix); found {
			return kind, stamp, true
		}
	}
	return "", "", false
}

func readContents(ctx context.Context, path string) *BackupContents {
	// An immutable open ignores the WAL, so the counts would leave out what
	// it holds.
	if hasWAL(path) {
		return nil
	}
	db, err := openImmutable(path)
	if err != nil {
		return nil
	}
	defer func() { _ = db.Close() }()

	// A pre-migrate copy may predate live_projects.
	var views int
	if db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'view' AND name = 'live_projects'").Scan(&views) != nil {
		return nil
	}
	projects := "projects"
	if views > 0 {
		projects = "live_projects"
	}

	var c BackupContents
	err = db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT (SELECT count(*) FROM %[1]s),
			(SELECT count(*) FROM issues WHERE project_id IN (SELECT id FROM %[1]s))`, projects)).Scan(&c.Projects, &c.Issues)
	if err != nil {
		return nil
	}
	return &c
}
