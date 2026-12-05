package core

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const selectIssues = `
	SELECT id, project_id, status, title, culprit, level, event_count, user_count,
		first_seen, last_seen, status_changed_at, coalesce(resolved_at, ''), coalesce(regressed_at, '')
	FROM issues`

// timeLayout stores times in UTC with a fixed width, so they sort as text.
const timeLayout = "2006-01-02T15:04:05.000000000Z"

// The lifecycle states of an Issue.
const (
	StatusOpen     Status = "open"
	StatusResolved Status = "resolved"
	StatusIgnored  Status = "ignored"
)

// The orders of FindIssues, most first. Ties go by last_seen, most recent
// first.
const (
	SortLastSeen  IssueSort = "last_seen"
	SortFirstSeen IssueSort = "first_seen"
	SortEvents    IssueSort = "events"
	SortUsers     IssueSort = "users"
)

var (
	ErrIssueNotFound = errors.New("issue not found")
	ErrEventNotFound = errors.New("event not found")
	// ErrInvalidStatus is returned by SetStatus for an unknown status.
	ErrInvalidStatus = errors.New("invalid issue status")
	ErrInvalidSort   = errors.New("invalid issue sort")
)

var orders = map[IssueSort]string{
	SortLastSeen:  "last_seen DESC",
	SortFirstSeen: "first_seen DESC, last_seen DESC",
	SortEvents:    "event_count DESC, last_seen DESC",
	SortUsers:     "user_count DESC, last_seen DESC",
}

// severity orders the Levels from the least to the most severe.
var severity = []Level{LevelWarning, LevelError, LevelFatal}

// Status is the lifecycle state of an Issue. It is global to its Project
// and Group Key, across Environments and Releases.
type Status string

type Issue struct {
	// ID is a UUIDv7.
	ID        string
	ProjectID string
	Status    Status
	// Title is "type: message" of the first exception of the first Event.
	Title string
	// Culprit is "function @ filename" of the first In-app frame of the
	// first Event, or empty if it has none.
	Culprit string
	// Level is the most severe Level of its Events.
	Level      Level
	EventCount int
	// UserCount is the number of distinct Users of its Events. Events
	// without a User do not count.
	UserCount int
	// FirstSeen and LastSeen are when the server received its first and
	// last Event.
	FirstSeen time.Time
	LastSeen  time.Time
	// StatusChangedAt is the time of the last change of Status, by hand or
	// by a Regression.
	StatusChangedAt time.Time
	// ResolvedAt is the time of the last resolution, and RegressedAt of the
	// last Regression; zero if none.
	ResolvedAt  time.Time
	RegressedAt time.Time
}

type IssueSort string

// IssueQuery selects Issues. An empty ProjectID selects every Project, an
// empty Status every status, and an empty Sort means SortLastSeen.
type IssueQuery struct {
	ProjectID string
	Status    Status
	Sort      IssueSort
}

type IssueCounts struct {
	Open     int
	Resolved int
	Ignored  int
}

type Event struct {
	// ID is a UUIDv7.
	ID         string
	IssueID    string
	ReceivedAt time.Time
	// GroupingVersion is the version of the Group Key algorithm that
	// grouped the Event, and GroupComponents the readable components of its
	// Group Key: why it belongs to its Issue.
	GroupingVersion int
	GroupComponents []string
	Event           RawEvent
}

// IssueEvent is an Event with its neighbors among those of its Issue, by the
// time the server received them. An empty id means there is none.
type IssueEvent struct {
	Event
	// PreviousID is the id of the next older Event, and NextID of the next
	// newer one.
	PreviousID string
	NextID     string
}

type scanner interface {
	Scan(dest ...any) error
}

// Record stores event, received at receivedAt for the Project projectID, and
// applies it to its Issue in one transaction: it creates the Issue for the
// first Event of a Group Key and updates its aggregates. An Event for a
// resolved Issue is a Regression: the Issue goes back to open. An ignored
// Issue stays ignored.
//
// Record does nothing for an event_id the Project already stored, so
// recording an Event again is safe; it then returns a zero Change. It fails
// with ErrProjectNotFound if the Project no longer exists.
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
	now := receivedAt.UTC().Format(timeLayout)

	tx, err := data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Change{}, fmt.Errorf("begin record Event: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var projectCount, stored int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM live_projects WHERE id = ?", projectID).Scan(&projectCount); err != nil {
		return Change{}, fmt.Errorf("find Project: %w", err)
	}
	if projectCount == 0 {
		return Change{}, ErrProjectNotFound
	}
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM events WHERE project_id = ? AND event_id = ?", projectID, event.EventID).Scan(&stored); err != nil {
		return Change{}, fmt.Errorf("find Event: %w", err)
	}
	if stored > 0 {
		return Change{}, nil
	}

	kind, issueID, err := applyEvent(ctx, tx, projectID, key.Hash, now, event)
	if err != nil {
		return Change{}, err
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO events (id, project_id, event_id, issue_id, received_at, grouping_version, group_components, payload)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		NewID(), projectID, event.EventID, issueID, now, key.Version, string(components), payload)
	if err != nil {
		return Change{}, fmt.Errorf("insert Event: %w", err)
	}

	if event.User != nil {
		if err := countUser(ctx, tx, issueID, event.User.ID); err != nil {
			return Change{}, err
		}
	}
	issue, err := scanIssue(tx.QueryRowContext(ctx, selectIssues+" WHERE id = ?", issueID))
	if err != nil {
		return Change{}, fmt.Errorf("read Issue: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Change{}, fmt.Errorf("commit record Event: %w", err)
	}
	return Change{Kind: kind, Issue: issue}, nil
}

// SetStatus changes the status of the Issue issueID by hand, at now. Every
// transition between the three states is allowed; setting the current
// status changes nothing. A resolution also records resolved_at.
func SetStatus(ctx context.Context, data *DB, issueID string, status Status, now time.Time) error {
	if !slices.Contains([]Status{StatusOpen, StatusResolved, StatusIgnored}, status) {
		return fmt.Errorf("%w: %q", ErrInvalidStatus, status)
	}
	at := now.UTC().Format(timeLayout)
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

// ListIssues returns the Issues of the Project projectID, or of every
// Project if projectID is empty, oldest first.
func ListIssues(ctx context.Context, data *DB, projectID string) ([]Issue, error) {
	// rowid follows the order of insertion, which ids within one
	// millisecond do not.
	rows, err := data.Read.QueryContext(ctx, selectIssues+" WHERE (? = '' OR project_id = ?) AND project_id IN (SELECT id FROM live_projects) ORDER BY rowid", projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("list Issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var issues []Issue
	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("list Issues: %w", err)
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

// FindIssues returns the Issues of the live Projects that match query, in
// its order. It fails with ErrInvalidStatus or ErrInvalidSort for an
// unknown status or order.
func FindIssues(ctx context.Context, data *DB, query IssueQuery) ([]Issue, error) {
	if query.Status != "" && !slices.Contains([]Status{StatusOpen, StatusResolved, StatusIgnored}, query.Status) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidStatus, query.Status)
	}
	if query.Sort == "" {
		query.Sort = SortLastSeen
	}
	order, ok := orders[query.Sort]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrInvalidSort, query.Sort)
	}
	// rowid breaks the last ties by the order of insertion, newest first.
	rows, err := data.Read.QueryContext(ctx, selectIssues+`
		WHERE (?1 = '' OR project_id = ?1) AND (?2 = '' OR status = ?2) AND project_id IN (SELECT id FROM live_projects)
		ORDER BY `+order+`, rowid DESC`, query.ProjectID, query.Status)
	if err != nil {
		return nil, fmt.Errorf("find Issues: %w", err)
	}
	defer func() { _ = rows.Close() }()

	issues := []Issue{}
	for rows.Next() {
		issue, err := scanIssue(rows)
		if err != nil {
			return nil, fmt.Errorf("find Issues: %w", err)
		}
		issues = append(issues, issue)
	}
	return issues, rows.Err()
}

// CountIssues counts the Issues of the Project projectID by status, or of
// every live Project if projectID is empty.
func CountIssues(ctx context.Context, data *DB, projectID string) (IssueCounts, error) {
	var counts IssueCounts
	err := data.Read.QueryRowContext(ctx, `
		SELECT
			count(*) FILTER (WHERE status = 'open'),
			count(*) FILTER (WHERE status = 'resolved'),
			count(*) FILTER (WHERE status = 'ignored')
		FROM issues
		WHERE (?1 = '' OR project_id = ?1) AND project_id IN (SELECT id FROM live_projects)`, projectID).
		Scan(&counts.Open, &counts.Resolved, &counts.Ignored)
	if err != nil {
		return IssueCounts{}, fmt.Errorf("count Issues: %w", err)
	}
	return counts, nil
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
		{"SELECT id FROM events WHERE issue_id = ? AND (received_at, rowid) < (?, ?) ORDER BY received_at DESC, rowid DESC LIMIT 1", &found.PreviousID},
		{"SELECT id FROM events WHERE issue_id = ? AND (received_at, rowid) > (?, ?) ORDER BY received_at, rowid LIMIT 1", &found.NextID},
	}
	at := event.ReceivedAt.Format(timeLayout)
	for _, n := range neighbors {
		err := data.Read.QueryRowContext(ctx, n.query, issueID, at, rowid).Scan(n.to)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return IssueEvent{}, fmt.Errorf("find neighbor Event: %w", err)
		}
	}
	return found, nil
}

// ListEvents returns the Events of the Project projectID, oldest first.
func ListEvents(ctx context.Context, data *DB, projectID string) ([]Event, error) {
	rows, err := data.Read.QueryContext(ctx, "SELECT id, issue_id, received_at, grouping_version, group_components, payload FROM events WHERE project_id = ? ORDER BY rowid", projectID)
	if err != nil {
		return nil, fmt.Errorf("list Events: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var events []Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("list Events: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// applyEvent creates or updates the Issue of groupKey for e, received at
// now, and returns what it did to which Issue.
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

	// Only a resolved Issue regresses: an ignored one stays ignored.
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

// countUser adds userID to the Users of the Issue issueID, once.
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

func scanIssue(row scanner) (Issue, error) {
	var issue Issue
	var firstSeen, lastSeen, changedAt, resolvedAt, regressedAt string
	if err := row.Scan(&issue.ID, &issue.ProjectID, &issue.Status, &issue.Title, &issue.Culprit, &issue.Level, &issue.EventCount, &issue.UserCount,
		&firstSeen, &lastSeen, &changedAt, &resolvedAt, &regressedAt); err != nil {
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

func raiseLevel(level, incoming Level) Level {
	if slices.Index(severity, incoming) > slices.Index(severity, level) {
		return incoming
	}
	return level
}

func parseTime(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339Nano, text)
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
