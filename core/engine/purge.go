package engine

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

const retentionInterval = time.Hour

const (
	purgeBatch = 500
	purgeRetry = time.Minute
)

var childrenFirstPurgeSteps = []string{
	"DELETE FROM events WHERE rowid IN (SELECT rowid FROM events WHERE project_id = ?1 LIMIT ?2)",
	`DELETE FROM issue_users WHERE (issue_id, user_id) IN (
		SELECT u.issue_id, u.user_id FROM issue_users u JOIN issues i ON i.id = u.issue_id
		WHERE i.project_id = ?1 LIMIT ?2)`,
	"DELETE FROM issues WHERE rowid IN (SELECT rowid FROM issues WHERE project_id = ?1 LIMIT ?2)",
	"DELETE FROM ingest_keys WHERE rowid IN (SELECT rowid FROM ingest_keys WHERE project_id = ?1 LIMIT ?2)",
}

type Retention struct {
	data   *DB
	logger *slog.Logger
	days   int
	now    func() time.Time
}

func NewRetention(data *DB, logger *slog.Logger, days int, now func() time.Time) *Retention {
	return &Retention{data: data, logger: logger, days: days, now: now}
}

func (r *Retention) Run(ctx context.Context) {
	for {
		wait := retentionInterval
		if err := r.purge(ctx); err != nil {
			if ctx.Err() != nil {
				return
			}
			r.logger.Error("delete expired Events", "err", err)
			wait = purgeRetry
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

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

func (r *Retention) purge(ctx context.Context) error {
	cutoff := formatTime(r.now().AddDate(0, 0, -r.days))
	issueIDs, err := r.listIssuesWithExpiredEvents(ctx, cutoff)
	if err != nil {
		return fmt.Errorf("list Issues with expired Events: %w", err)
	}
	var events int64
	defer func() {
		if events > 0 {
			r.logger.Info("expired Events deleted", "events", events)
		}
	}()
	for _, id := range issueIDs {
		deleted, err := r.deleteExpiredEvents(ctx, id, cutoff)
		events += deleted
		if err != nil {
			return fmt.Errorf("delete expired Events of Issue %s: %w", id, err)
		}
	}
	return nil
}

func (r *Retention) listIssuesWithExpiredEvents(ctx context.Context, cutoff string) ([]string, error) {
	return queryAll(ctx, r.data.Read, func(row scanner) (string, error) {
		var id string
		err := row.Scan(&id)
		return id, err
	}, "SELECT id FROM issues WHERE EXISTS (SELECT 1 FROM events WHERE issue_id = issues.id AND received_at < ?)", cutoff)
}

func (r *Retention) deleteExpiredEvents(ctx context.Context, issueID, cutoff string) (int64, error) {
	var total int64
	for {
		var deleted int64
		err := r.data.withTx(ctx, "delete expired Events", func(tx *sql.Tx) error {
			result, err := tx.ExecContext(ctx, `DELETE FROM events WHERE rowid IN (
				SELECT rowid FROM events WHERE issue_id = ? AND received_at < ? LIMIT ?)`, issueID, cutoff, purgeBatch)
			if err != nil {
				return err
			}
			if deleted, err = result.RowsAffected(); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, "DELETE FROM issues WHERE id = ?1 AND NOT EXISTS (SELECT 1 FROM events WHERE issue_id = ?1)", issueID)
			return err
		})
		if err != nil {
			return total, err
		}
		total += deleted
		if deleted < purgeBatch {
			return total, nil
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
	return queryAll(ctx, p.data.Read, func(row scanner) (string, error) {
		var id string
		err := row.Scan(&id)
		return id, err
	}, "SELECT id FROM projects WHERE deleted_at IS NOT NULL")
}

func (p *Projects) purgeProject(ctx context.Context, projectID string) error {
	for _, step := range childrenFirstPurgeSteps {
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
