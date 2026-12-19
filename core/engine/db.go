package engine

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const (
	IngestFile = "ingest.db"
	DataFile   = "data.db"
)

const (
	lockFile        = ".lock"
	dirMode         = 0o750
	lockMode        = 0o600
	pingQuery       = "SELECT count(*) FROM sqlite_master"
	checkpointQuery = "PRAGMA wal_checkpoint(TRUNCATE)"
	readConns       = 8
)

const sortableTimeLayout = "2006-01-02T15:04:05.000000000Z"

var pragmas = []string{
	"busy_timeout = 10000",
	"journal_mode = WAL",
	"synchronous = NORMAL",
	"journal_size_limit = 200000000",
	"foreign_keys = ON",
	"temp_store = MEMORY",
	"cache_size = -32000",
}

var (
	ErrLocked         = errors.New("in use by another process")
	errCheckpointBusy = errors.New("WAL checkpoint blocked by another connection")
)

type Database struct {
	Ingest *DB
	Data   *DB
	dir    string
	lock   *os.File
}

type DB struct {
	Read  *sql.DB
	Write *sql.DB
}

type scanner interface {
	Scan(dest ...any) error
}

type connector struct {
	name   string
	driver *sqlite.Driver
}

func Open(dir string) (*Database, error) {
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}

	lock, err := lockDir(dir)
	if err != nil {
		return nil, err
	}

	ingest, err := openDB(filepath.Join(dir, IngestFile))
	if err != nil {
		return nil, errors.Join(err, lock.Close())
	}

	data, err := openDB(filepath.Join(dir, DataFile))
	if err != nil {
		return nil, errors.Join(err, ingest.Close(), lock.Close())
	}

	return &Database{Ingest: ingest, Data: data, dir: dir, lock: lock}, nil
}

func OpenReadOnly(dir string) (*Database, error) {
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("open data directory: %w", err)
	}

	ingest, err := openReadOnlyDB(filepath.Join(dir, IngestFile))
	if err != nil {
		return nil, err
	}

	data, err := openReadOnlyDB(filepath.Join(dir, DataFile))
	if err != nil {
		return nil, errors.Join(err, ingest.Close())
	}

	return &Database{Ingest: ingest, Data: data, dir: dir}, nil
}

func (s *Database) Dir() string {
	return s.dir
}

func IsFull(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code()&0xff == sqlite3.SQLITE_FULL
}

func NewID() string {
	return uuid.Must(uuid.NewV7()).String()
}

func (s *Database) Ping(ctx context.Context) error {
	return errors.Join(s.Ingest.Ping(ctx), s.Data.Ping(ctx))
}

func (s *Database) Checkpoint(ctx context.Context) error {
	return errors.Join(checkpoint(ctx, s.Ingest.Write), checkpoint(ctx, s.Data.Write))
}

func (s *Database) Close() error {
	err := errors.Join(s.Ingest.Close(), s.Data.Close())
	if s.lock != nil {
		err = errors.Join(err, s.lock.Close())
	}
	return err
}

// Ping reports an error unless both pools of the file answer a query that
// reads the file. A plain ping would not: the driver answers it without
// touching the file.
func (db *DB) Ping(ctx context.Context) error {
	return errors.Join(readSchema(ctx, db.Read), readSchema(ctx, db.Write))
}

func (db *DB) Close() error {
	if db.Write == nil {
		return db.Read.Close()
	}
	return errors.Join(db.Read.Close(), db.Write.Close())
}

func (db *DB) withTx(ctx context.Context, name string, fn func(*sql.Tx) error) error {
	tx, err := db.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin %s: %w", name, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit %s: %w", name, err)
	}
	return nil
}

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.driver.Open(c.name)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", c.name, err)
	}

	for _, pragma := range pragmas {
		if _, err := conn.(driver.ExecerContext).ExecContext(ctx, "PRAGMA "+pragma, nil); err != nil {
			return nil, errors.Join(fmt.Errorf("apply pragma %s on %s: %w", pragma, c.name, err), conn.Close())
		}
	}

	return conn, nil
}

func (c connector) Driver() driver.Driver {
	return c.driver
}

func readSchema(ctx context.Context, pool *sql.DB) error {
	var tables int
	return pool.QueryRowContext(ctx, pingQuery).Scan(&tables)
}

func checkpoint(ctx context.Context, pool *sql.DB) error {
	var busy, frames, copied int
	if err := pool.QueryRowContext(ctx, checkpointQuery).Scan(&busy, &frames, &copied); err != nil {
		return fmt.Errorf("checkpoint WAL: %w", err)
	}
	if busy != 0 {
		return errCheckpointBusy
	}
	return nil
}

func lockDir(dir string) (*os.File, error) {
	path := filepath.Join(dir, lockFile)
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, lockMode)
	if err != nil {
		return nil, fmt.Errorf("open lock file: %w", err)
	}

	if err := tryLock(lock); err != nil {
		if errors.Is(err, ErrLocked) {
			err = fmt.Errorf("data directory %s is %w", dir, ErrLocked)
		} else {
			err = fmt.Errorf("lock %s: %w", path, err)
		}
		return nil, errors.Join(err, lock.Close())
	}

	return lock, nil
}

func openDB(path string) (*DB, error) {
	c := connector{name: path, driver: newDriver()}

	write := sql.OpenDB(c)
	write.SetMaxOpenConns(1)
	write.SetMaxIdleConns(1)

	read := sql.OpenDB(c)
	read.SetMaxOpenConns(readConns)
	read.SetMaxIdleConns(readConns)

	db := &DB{Read: read, Write: write}

	if err := write.Ping(); err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", path, err), db.Close())
	}

	return db, nil
}

func openReadOnlyDB(path string) (*DB, error) {
	uri, err := buildFileURI(path, "mode=ro")
	if err != nil {
		return nil, err
	}
	read := sql.OpenDB(connector{name: uri, driver: newDriver()})
	read.SetMaxOpenConns(readConns)
	read.SetMaxIdleConns(readConns)

	if err := read.Ping(); err != nil {
		return nil, errors.Join(fmt.Errorf("open %s: %w", path, err), read.Close())
	}

	return &DB{Read: read}, nil
}

func buildFileURI(path, query string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	// A URI escapes ? and # in the path.
	uri := &url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(abs), "/"), RawQuery: query}
	return uri.String(), nil
}

func queryAll[T any](ctx context.Context, pool *sql.DB, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := pool.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func requireRow(result sql.Result, notFound error) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound
	}
	return nil
}

func hashSecret(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func formatTime(t time.Time) string {
	return t.UTC().Format(sortableTimeLayout)
}

func parseTime(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339Nano, text)
}
