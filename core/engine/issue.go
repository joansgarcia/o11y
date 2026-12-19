package engine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const issueColumns = `id, project_id, status, title, culprit, level, event_count, user_count,
	first_seen, last_seen, status_changed_at, coalesce(resolved_at, ''), coalesce(regressed_at, '')`

const selectIssues = "SELECT " + issueColumns + " FROM issues"

const (
	StatusOpen     Status = "open"
	StatusResolved Status = "resolved"
	StatusIgnored  Status = "ignored"
)

var (
	ErrIssueNotFound = errors.New("issue not found")
	ErrEventNotFound = errors.New("event not found")
	ErrInvalidStatus = errors.New("invalid issue status")
)

type Status string

type Issue struct {
	ID              string
	ProjectID       string
	Status          Status
	Title           string
	Culprit         string
	Level           Level
	EventCount      int
	UserCount       int
	FirstSeen       time.Time
	LastSeen        time.Time
	StatusChangedAt time.Time
	ResolvedAt      time.Time
	RegressedAt     time.Time
}

type Event struct {
	ID              string
	IssueID         string
	ReceivedAt      time.Time
	GroupingVersion int
	GroupComponents []string
	Event           RawEvent
}

type IssueEvent struct {
	Event
	PreviousID string
	NextID     string
}

func SetStatus(ctx context.Context, data *DB, issueID string, status Status, now time.Time) error {
	if !slices.Contains([]Status{StatusOpen, StatusResolved, StatusIgnored}, status) {
		return fmt.Errorf("%w: %q", ErrInvalidStatus, status)
	}
	at := now.UTC().Format(sortableTimeLayout)
	result, err := data.Write.ExecContext(ctx, `
		UPDATE issues SET
			status = ?1,
			status_changed_at = ?2,
			resolved_at = CASE WHEN ?1 = 'resolved' THEN ?2 ELSE resolved_at END
		WHERE id = ?3 AND status != ?1 AND project_id IN (SELECT id FROM live_projects)`,
		status, at, issueID)
	if err != nil {
		return fmt.Errorf("set issue status: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil {
		return fmt.Errorf("set issue status: %w", err)
	} else if n > 0 {
		return nil
	}

	var exists int
	if err := data.Write.QueryRowContext(ctx, "SELECT count(*) FROM issues WHERE id = ? AND project_id IN (SELECT id FROM live_projects)", issueID).Scan(&exists); err != nil {
		return fmt.Errorf("find issue: %w", err)
	}
	if exists == 0 {
		return ErrIssueNotFound
	}
	return nil
}

func ListIssues(ctx context.Context, data *DB, projectID string) ([]Issue, error) {
	issues, err := queryAll(ctx, data.Read, func(row scanner) (Issue, error) { return scanIssue(row) }, selectIssues+" WHERE (? = '' OR project_id = ?) AND project_id IN (SELECT id FROM live_projects) ORDER BY rowid", projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("list Issues: %w", err)
	}
	return issues, nil
}

func GetIssue(ctx context.Context, data *DB, issueID string) (Issue, error) {
	issue, err := scanIssue(data.Read.QueryRowContext(ctx, selectIssues+" WHERE id = ? AND project_id IN (SELECT id FROM live_projects)", issueID))
	if errors.Is(err, sql.ErrNoRows) {
		return Issue{}, ErrIssueNotFound
	}
	if err != nil {
		return Issue{}, fmt.Errorf("get Issue: %w", err)
	}
	return issue, nil
}

func GetEvent(ctx context.Context, data *DB, issueID, eventID string) (IssueEvent, error) {
	if _, err := GetIssue(ctx, data, issueID); err != nil {
		return IssueEvent{}, err
	}

	var rowid int64
	event, err := scanEvent(data.Read.QueryRowContext(ctx, `
		SELECT id, issue_id, received_at, grouping_version, group_components, payload, rowid
		FROM events
		WHERE issue_id = ?1 AND (?2 = '' OR id = ?2)
		ORDER BY received_at DESC, rowid DESC
		LIMIT 1`, issueID, eventID), &rowid)
	if errors.Is(err, sql.ErrNoRows) {
		return IssueEvent{}, ErrEventNotFound
	}
	if err != nil {
		return IssueEvent{}, fmt.Errorf("get Event: %w", err)
	}

	found := IssueEvent{Event: event}
	neighbors := []struct {
		query string
		to    *string
	}{
		{"SELECT id FROM events WHERE issue_id = ?1 AND (received_at, rowid) < (SELECT received_at, rowid FROM events WHERE rowid = ?2) ORDER BY received_at DESC, rowid DESC LIMIT 1", &found.PreviousID},
		{"SELECT id FROM events WHERE issue_id = ?1 AND (received_at, rowid) > (SELECT received_at, rowid FROM events WHERE rowid = ?2) ORDER BY received_at, rowid LIMIT 1", &found.NextID},
	}
	for _, n := range neighbors {
		err := data.Read.QueryRowContext(ctx, n.query, issueID, rowid).Scan(n.to)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return IssueEvent{}, fmt.Errorf("find neighbor Event: %w", err)
		}
	}
	return found, nil
}

func ListEvents(ctx context.Context, data *DB, projectID string) ([]Event, error) {
	events, err := queryAll(ctx, data.Read, func(row scanner) (Event, error) { return scanEvent(row) },
		"SELECT id, issue_id, received_at, grouping_version, group_components, payload FROM events WHERE project_id = ? ORDER BY rowid", projectID)
	if err != nil {
		return nil, fmt.Errorf("list Events: %w", err)
	}
	return events, nil
}

func scanIssue(row scanner, extra ...any) (Issue, error) {
	var issue Issue
	var firstSeen, lastSeen, changedAt, resolvedAt, regressedAt string
	if err := row.Scan(append([]any{&issue.ID, &issue.ProjectID, &issue.Status, &issue.Title, &issue.Culprit, &issue.Level, &issue.EventCount, &issue.UserCount,
		&firstSeen, &lastSeen, &changedAt, &resolvedAt, &regressedAt}, extra...)...); err != nil {
		return Issue{}, err
	}
	times := []struct {
		text string
		to   *time.Time
	}{
		{firstSeen, &issue.FirstSeen}, {lastSeen, &issue.LastSeen}, {changedAt, &issue.StatusChangedAt},
		{resolvedAt, &issue.ResolvedAt}, {regressedAt, &issue.RegressedAt},
	}
	for _, t := range times {
		var err error
		if *t.to, err = parseTime(t.text); err != nil {
			return Issue{}, err
		}
	}
	return issue, nil
}

func scanEvent(row scanner, extra ...any) (Event, error) {
	var e Event
	var receivedAt, components string
	var payload []byte
	if err := row.Scan(append([]any{&e.ID, &e.IssueID, &receivedAt, &e.GroupingVersion, &components, &payload}, extra...)...); err != nil {
		return Event{}, err
	}
	var err error
	if e.ReceivedAt, err = parseTime(receivedAt); err != nil {
		return Event{}, err
	}
	if err := json.Unmarshal([]byte(components), &e.GroupComponents); err != nil {
		return Event{}, fmt.Errorf("decode group components: %w", err)
	}
	if err := json.Unmarshal(payload, &e.Event); err != nil {
		return Event{}, fmt.Errorf("decode Event: %w", err)
	}
	return e, nil
}
