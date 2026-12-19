package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/joansgarcia/o11y/core/tools/subscriptions"
)

const (
	IssueCreated   ChangeKind = "created"
	IssueUpdated   ChangeKind = "updated"
	IssueRegressed ChangeKind = "regressed"
)

var errAlreadyStored = errors.New("event already stored")

var severity = []Level{LevelWarning, LevelError, LevelFatal}

type ChangeKind string

type Change struct {
	Kind  ChangeKind
	Issue Issue
}

type Entry struct {
	ProjectID  string    `json:"project_id"`
	ReceivedAt time.Time `json:"received_at"`
	Event      RawEvent  `json:"event"`
}

func NewProcess(logger *slog.Logger) func(ctx context.Context, data *DB, payload []byte) ([]Change, error) {
	return func(ctx context.Context, data *DB, payload []byte) ([]Change, error) {
		var entry Entry
		if err := json.Unmarshal(payload, &entry); err != nil {
			logger.Error("drop undecodable queued Event", "err", err)
			return nil, nil
		}
		change, err := Record(ctx, data, entry.ProjectID, entry.ReceivedAt, entry.Event)
		switch {
		case errors.Is(err, ErrProjectNotFound):
			logger.Warn("drop queued Event of a deleted Project", "project_id", entry.ProjectID, "event_id", entry.Event.EventID)
			return nil, nil
		case err != nil:
			return nil, err
		case change.Kind == "":
			return nil, nil
		}
		return []Change{change}, nil
	}
}

func PublishChanges(publisher subscriptions.Publisher[Change], process func(ctx context.Context, data *DB, event []byte) ([]Change, error), data *DB) func(context.Context, []byte) error {
	return func(ctx context.Context, event []byte) error {
		changes, err := process(ctx, data, event)
		if err != nil {
			return err
		}
		for _, change := range changes {
			publisher.Publish(change)
		}
		return nil
	}
}

func Record(ctx context.Context, data *DB, projectID string, receivedAt time.Time, event RawEvent) (Change, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return Change{}, fmt.Errorf("encode Event: %w", err)
	}
	key := ComputeGroupKey(event)
	components, err := json.Marshal(key.Components)
	if err != nil {
		return Change{}, fmt.Errorf("encode Group Key components: %w", err)
	}
	now := receivedAt.UTC().Format(sortableTimeLayout)

	var change Change
	err = data.withTx(ctx, "record Event", func(tx *sql.Tx) error {
		var projectCount, stored int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM live_projects WHERE id = ?", projectID).Scan(&projectCount); err != nil {
			return fmt.Errorf("find Project: %w", err)
		}
		if projectCount == 0 {
			return ErrProjectNotFound
		}
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM events WHERE project_id = ? AND event_id = ?", projectID, event.EventID).Scan(&stored); err != nil {
			return fmt.Errorf("find Event: %w", err)
		}
		if stored > 0 {
			return errAlreadyStored
		}

		kind, issueID, err := applyEvent(ctx, tx, projectID, key.Hash, now, event)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO events (id, project_id, event_id, issue_id, received_at, grouping_version, group_components, payload)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			NewID(), projectID, event.EventID, issueID, now, key.Version, string(components), payload)
		if err != nil {
			return fmt.Errorf("insert Event: %w", err)
		}

		if event.User != nil {
			if err := countUser(ctx, tx, issueID, event.User.ID); err != nil {
				return err
			}
		}
		issue, err := scanIssue(tx.QueryRowContext(ctx, selectIssues+" WHERE id = ?", issueID))
		if err != nil {
			return fmt.Errorf("read Issue: %w", err)
		}
		change = Change{Kind: kind, Issue: issue}
		return nil
	})
	if errors.Is(err, errAlreadyStored) {
		return Change{}, nil
	}
	if err != nil {
		return Change{}, err
	}
	return change, nil
}

func applyEvent(ctx context.Context, tx *sql.Tx, projectID, groupKey, now string, e RawEvent) (ChangeKind, string, error) {
	var issueID, firstSeen, lastSeen string
	var status Status
	var level Level
	err := tx.QueryRowContext(ctx, "SELECT id, status, level, first_seen, last_seen FROM issues WHERE project_id = ? AND group_key = ?", projectID, groupKey).
		Scan(&issueID, &status, &level, &firstSeen, &lastSeen)
	if errors.Is(err, sql.ErrNoRows) {
		issueID = NewID()
		_, err := tx.ExecContext(ctx, `
			INSERT INTO issues (id, project_id, group_key, status, title, culprit, level, event_count, user_count, first_seen, last_seen, status_changed_at)
			VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, 1, 0, ?8, ?8, ?8)`,
			issueID, projectID, groupKey, StatusOpen, title(e), culprit(e), e.Level, now)
		if err != nil {
			return "", "", fmt.Errorf("insert Issue: %w", err)
		}
		return IssueCreated, issueID, nil
	}
	if err != nil {
		return "", "", fmt.Errorf("find Issue: %w", err)
	}

	kind := IssueUpdated
	if status == StatusResolved {
		kind = IssueRegressed
	}
	_, err = tx.ExecContext(ctx, `
		UPDATE issues SET
			event_count = event_count + 1,
			level = ?1,
			first_seen = ?2,
			last_seen = ?3,
			status = CASE WHEN ?5 THEN 'open' ELSE status END,
			status_changed_at = CASE WHEN ?5 THEN ?6 ELSE status_changed_at END,
			regressed_at = CASE WHEN ?5 THEN ?6 ELSE regressed_at END
		WHERE id = ?4`,
		raiseLevel(level, e.Level), min(firstSeen, now), max(lastSeen, now), issueID, kind == IssueRegressed, now)
	if err != nil {
		return "", "", fmt.Errorf("update Issue: %w", err)
	}
	return kind, issueID, nil
}

func countUser(ctx context.Context, tx *sql.Tx, issueID, userID string) error {
	result, err := tx.ExecContext(ctx, "INSERT OR IGNORE INTO issue_users (issue_id, user_id) VALUES (?, ?)", issueID, userID)
	if err != nil {
		return fmt.Errorf("insert Issue User: %w", err)
	}
	added, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("insert Issue User: %w", err)
	}
	if added == 0 {
		return nil
	}
	if _, err := tx.ExecContext(ctx, "UPDATE issues SET user_count = user_count + 1 WHERE id = ?", issueID); err != nil {
		return fmt.Errorf("count Issue User: %w", err)
	}
	return nil
}

func raiseLevel(level, incoming Level) Level {
	if slices.Index(severity, incoming) > slices.Index(severity, level) {
		return incoming
	}
	return level
}

func title(event RawEvent) string {
	exception := event.Exceptions[0]
	if exception.Message == "" {
		return exception.Type
	}
	return exception.Type + ": " + exception.Message
}

func culprit(event RawEvent) string {
	for _, exception := range event.Exceptions {
		for _, frame := range exception.Frames {
			if !frame.IsInApp() {
				continue
			}
			if frame.Function == "" || frame.Function == "<anonymous>" {
				return frame.Filename
			}
			return frame.Function + " @ " + frame.Filename
		}
	}
	return ""
}
