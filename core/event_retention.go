package core

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

const retentionInterval = time.Hour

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
