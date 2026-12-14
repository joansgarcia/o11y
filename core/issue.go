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

const issueColumns = `id, project_id, status, title, culprit, level, event_count, user_count,
	first_seen, last_seen, status_changed_at, coalesce(resolved_at, ''), coalesce(regressed_at, '')`

const selectIssues = "SELECT " + issueColumns + " FROM issues"

// The Issues of a page of FindIssues, unless the query sets another limit.
const (
	issuePageSize    = 50
	maxIssuePageSize = 500
)

// timeLayout stores times in UTC with a fixed width, so they sort as text.
const timeLayout = "2006-01-02T15:04:05.000000000Z"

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
	ErrInvalidLimit  = errors.New("invalid issue page limit")
	ErrInvalidCursor = errors.New("invalid issue cursor")
	// errAlreadyStored makes Record roll back for an Event it stored before.
	errAlreadyStored = errors.New("event already stored")
)

var severity = []Level{LevelWarning, LevelError, LevelFatal}

// Status is the lifecycle state of an Issue. It is global to its Project
// and Group Key, across Environments and Releases.
type Status string

type Issue struct {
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
	// Search selects the Issues whose title contains it, without case.
	Search string
	// Limit is the size of the page, up to 500; zero means 50.
	Limit int
	// Cursor is the NextCursor of the page before this one, of the same
	// Sort; empty for the first page.
	Cursor string
}

type IssuePage struct {
	Issues []Issue
	// NextCursor is empty for the last page.
	NextCursor string
}

type IssueCounts struct {
	Open     int
	Resolved int
	Ignored  int
}

type Event struct {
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
	issues, err := queryAll(ctx, data.Read, func(row scanner) (Issue, error) { return scanIssue(row) }, selectIssues+" WHERE (? = '' OR project_id = ?) AND project_id IN (SELECT id FROM live_projects) ORDER BY rowid", projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("list Issues: %w", err)
	}
	return issues, nil
}

// FindIssues returns a page of the Issues of the live Projects that match
// query, in its order. It fails with ErrInvalidStatus, ErrInvalidSort,
// ErrInvalidLimit or ErrInvalidCursor for a bad query.
func FindIssues(ctx context.Context, data *DB, query IssueQuery) (IssuePage, error) {
	if query.Status != "" && !slices.Contains([]Status{StatusOpen, StatusResolved, StatusIgnored}, query.Status) {
		return IssuePage{}, fmt.Errorf("%w: %q", ErrInvalidStatus, query.Status)
	}
	if query.Sort == "" {
		query.Sort = SortLastSeen
	}
	if _, ok := sortKeys[query.Sort]; !ok {
		return IssuePage{}, fmt.Errorf("%w: %q", ErrInvalidSort, query.Sort)
	}
	if query.Limit == 0 {
		query.Limit = issuePageSize
	}
	if query.Limit < 0 || query.Limit > maxIssuePageSize {
		return IssuePage{}, fmt.Errorf("%w: %d", ErrInvalidLimit, query.Limit)
	}
	after, args := "TRUE", []any{}
	if query.Cursor != "" {
		cursor, err := decodeIssueCursor(query.Cursor, query.Sort)
		if err != nil {
			return IssuePage{}, err
		}
		after, args = cursor.condition()
	}
	search, searchArgs := searchCondition(query.Search)

	// One row more than the page tells whether another one follows.
	var rowids []int64
	issues, err := queryAll(ctx, data.Read, func(row scanner) (Issue, error) {
		var rowid int64
		issue, err := scanIssue(row, &rowid)
		rowids = append(rowids, rowid)
		return issue, err
	}, "SELECT "+issueColumns+`, rowid FROM issues
		WHERE (? = '' OR project_id = ?) AND (? = '' OR status = ?) AND project_id IN (SELECT id FROM live_projects)
			AND `+search+` AND `+after+`
		ORDER BY `+orderBy(query.Sort)+` LIMIT ?`,
		slices.Concat([]any{query.ProjectID, query.ProjectID, query.Status, query.Status}, searchArgs, args, []any{query.Limit + 1})...)
	if err != nil {
		return IssuePage{}, fmt.Errorf("find Issues: %w", err)
	}

	page := IssuePage{Issues: issues}
	if len(issues) > query.Limit {
		page.Issues = issues[:query.Limit]
		last := query.Limit - 1
		if page.NextCursor, err = newIssueCursor(query.Sort, issues[last], rowids[last]).encode(); err != nil {
			return IssuePage{}, err
		}
	}
	return page, nil
}

// CountIssues counts by status the Issues that match the ProjectID and the
// Search of query, of the live Projects only.
func CountIssues(ctx context.Context, data *DB, query IssueQuery) (IssueCounts, error) {
	search, searchArgs := searchCondition(query.Search)
	var counts IssueCounts
	err := data.Read.QueryRowContext(ctx, `
		SELECT
			count(*) FILTER (WHERE status = 'open'),
			count(*) FILTER (WHERE status = 'resolved'),
			count(*) FILTER (WHERE status = 'ignored')
		FROM issues
		WHERE (? = '' OR project_id = ?) AND project_id IN (SELECT id FROM live_projects) AND `+search,
		slices.Concat([]any{query.ProjectID, query.ProjectID}, searchArgs)...).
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
	events, err := queryAll(ctx, data.Read, func(row scanner) (Event, error) { return scanEvent(row) },
		"SELECT id, issue_id, received_at, grouping_version, group_components, payload FROM events WHERE project_id = ? ORDER BY rowid", projectID)
	if err != nil {
		return nil, fmt.Errorf("list Events: %w", err)
	}
	return events, nil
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
