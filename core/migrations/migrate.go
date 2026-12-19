package migrations

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joansgarcia/o11y/core/engine"
)

var ErrPending = errors.New("migrations pending: run 'o11y migrate apply'")

type Migration struct {
	Version int
	Name    string
	SQL     string
}

type Schema struct {
	Ingest []Migration
	Data   []Migration
}

type Version struct {
	File     string `json:"file"`
	Current  int    `json:"current"`
	Expected int    `json:"expected"`
}

type plan struct {
	name       string
	db         *engine.DB
	migrations []Migration
	backup     func(ctx context.Context, from, to int) error
	from       int
}

func Load(fsys fs.FS) (*Schema, error) {
	ingest, err := loadSequence(fsys, "ingest")
	if err != nil {
		return nil, err
	}
	data, err := loadSequence(fsys, "data")
	if err != nil {
		return nil, err
	}
	return &Schema{Ingest: ingest, Data: data}, nil
}

func Apply(ctx context.Context, s *engine.Database, schema *Schema) error {
	plans, err := checkPlans(ctx, s, schema)
	if err != nil {
		return err
	}
	for _, p := range plans {
		if err := p.apply(ctx); err != nil {
			return err
		}
	}

	return nil
}

func Status(ctx context.Context, s *engine.Database, schema *Schema) ([]Version, error) {
	plans, err := checkPlans(ctx, s, schema)
	if err != nil {
		return nil, err
	}
	versions := make([]Version, 0, len(plans))
	for _, p := range plans {
		versions = append(versions, Version{File: p.name, Current: p.from, Expected: len(p.migrations)})
	}
	return versions, nil
}

func Check(ctx context.Context, s *engine.Database, schema *Schema) error {
	versions, err := Status(ctx, s, schema)
	if err != nil {
		return err
	}
	for _, v := range versions {
		if v.Current < v.Expected {
			return ErrPending
		}
	}
	return nil
}

func (p *plan) check(ctx context.Context) error {
	for i, m := range p.migrations {
		if m.Version != i+1 {
			return fmt.Errorf("%s migration %q has version %d, want %d", p.name, m.Name, m.Version, i+1)
		}
	}

	from, err := readVersion(ctx, p.db.Read)
	if err != nil {
		return fmt.Errorf("read %s schema version: %w", p.name, err)
	}
	if err := engine.CheckVersion(p.name, from, len(p.migrations)); err != nil {
		return err
	}
	p.from = from

	return nil
}

func (p *plan) apply(ctx context.Context) error {
	to := len(p.migrations)
	if p.from == to {
		return nil
	}
	if p.backup != nil && p.from > 0 {
		if err := p.backup(ctx, p.from, to); err != nil {
			return err
		}
	}

	tx, err := p.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("migrate %s: %w", p.name, err)
	}
	for _, m := range p.migrations[p.from:] {
		if _, err := tx.ExecContext(ctx, m.SQL); err != nil {
			return errors.Join(fmt.Errorf("migrate %s to version %d (%s): %w", p.name, m.Version, m.Name, err), tx.Rollback())
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", to)); err != nil {
		return errors.Join(fmt.Errorf("set %s schema version: %w", p.name, err), tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate %s: %w", p.name, err)
	}

	return nil
}

func checkPlans(ctx context.Context, s *engine.Database, schema *Schema) ([]plan, error) {
	plans := []plan{
		{name: engine.IngestFile, db: s.Ingest, migrations: schema.Ingest},
		{name: engine.DataFile, db: s.Data, migrations: schema.Data, backup: func(ctx context.Context, from, to int) error {
			return backupData(ctx, s, from, to)
		}},
	}
	for i := range plans {
		if err := plans[i].check(ctx); err != nil {
			return nil, err
		}
	}
	return plans, nil
}

func readVersion(ctx context.Context, pool *sql.DB) (int, error) {
	var version int
	err := pool.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version)
	return version, err
}

func loadSequence(fsys fs.FS, dir string) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}

	var migrations []Migration
	for _, entry := range entries {
		base, ok := strings.CutSuffix(entry.Name(), ".sql")
		if !ok {
			continue
		}
		file := path.Join(dir, entry.Name())
		number, name, _ := strings.Cut(base, "_")
		version, err := strconv.Atoi(number)
		if err != nil {
			return nil, fmt.Errorf("migration %s has no version prefix", file)
		}
		query, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, fmt.Errorf("read migration: %w", err)
		}
		migrations = append(migrations, Migration{Version: version, Name: name, SQL: string(query)})
	}

	return migrations, nil
}

func backupData(ctx context.Context, s *engine.Database, from, to int) error {
	dir, err := engine.CreateBackupDir(s.Dir())
	if err != nil {
		return err
	}

	path := filepath.Join(dir, fmt.Sprintf("pre-migrate-%d-%d.db", from, to))
	if err := engine.Snapshot(ctx, s.Data.Write, path, nil); err != nil {
		return fmt.Errorf("back up %s: %w", engine.DataFile, err)
	}

	return nil
}
