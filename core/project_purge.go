package core

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

const (
	// purgeBatch is the most rows one statement of the purge deletes. Each
	// statement commits on its own, so the ingest writer waits for the write
	// connection at most one batch.
	purgeBatch = 500
	purgeRetry = time.Minute
)

// purgeSteps delete the rows of a deleted Project ?1, ?2 rows at a time,
// children first so no cascade grows a statement past its batch.
var purgeSteps = []string{
	"DELETE FROM events WHERE rowid IN (SELECT rowid FROM events WHERE project_id = ?1 LIMIT ?2)",
	`DELETE FROM issue_users WHERE (issue_id, user_id) IN (
		SELECT u.issue_id, u.user_id FROM issue_users u JOIN issues i ON i.id = u.issue_id
		WHERE i.project_id = ?1 LIMIT ?2)`,
	"DELETE FROM issues WHERE rowid IN (SELECT rowid FROM issues WHERE project_id = ?1 LIMIT ?2)",
	"DELETE FROM ingest_keys WHERE rowid IN (SELECT rowid FROM ingest_keys WHERE project_id = ?1 LIMIT ?2)",
}

// RunPurge purges the deleted Projects on start and after every Delete,
// until ctx ends. A purge cut short resumes on the next run, even after a
// restart.
func (p *Projects) RunPurge(ctx context.Context, logger *slog.Logger) {
	for {
		var retry <-chan time.Time
		if err := p.purge(ctx, logger); err != nil {
			if ctx.Err() != nil {
				return
			}
			logger.Error("purge deleted Projects", "err", err)
			retry = time.After(purgeRetry)
		}
		select {
		case <-ctx.Done():
			return
		case <-p.purgeWake:
		case <-retry:
		}
	}
}

func (p *Projects) purge(ctx context.Context, logger *slog.Logger) error {
	ids, err := p.listDeleted(ctx)
	if err != nil {
		return fmt.Errorf("list deleted projects: %w", err)
	}
	for _, id := range ids {
		if err := p.purgeProject(ctx, id); err != nil {
			return fmt.Errorf("purge project %s: %w", id, err)
		}
		logger.Info("deleted Project purged", "project_id", id)
	}
	return nil
}

func (p *Projects) listDeleted(ctx context.Context) ([]string, error) {
	rows, err := p.data.Read.QueryContext(ctx, "SELECT id FROM projects WHERE deleted_at IS NOT NULL")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (p *Projects) purgeProject(ctx context.Context, projectID string) error {
	for _, step := range purgeSteps {
		for {
			result, err := p.data.Write.ExecContext(ctx, step, projectID, purgeBatch)
			if err != nil {
				return err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if n < purgeBatch {
				break
			}
		}
	}
	_, err := p.data.Write.ExecContext(ctx, "DELETE FROM projects WHERE id = ? AND deleted_at IS NOT NULL", projectID)
	return err
}
