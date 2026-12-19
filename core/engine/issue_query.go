package engine

import (
	"context"
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"modernc.org/sqlite"
)

const (
	issuePageSize    = 50
	maxIssuePageSize = 500
)

const (
	trigramSize  = 3
	containsFold = "contains_fold"
)

const (
	SortLastSeen  IssueSort = "last_seen"
	SortFirstSeen IssueSort = "first_seen"
	SortEvents    IssueSort = "events"
	SortUsers     IssueSort = "users"
)

var (
	ErrInvalidSort   = errors.New("invalid issue sort")
	ErrInvalidLimit  = errors.New("invalid issue page limit")
	ErrInvalidCursor = errors.New("invalid issue cursor")
)

var (
	byFirstSeen = sortKey{"first_seen", func(i Issue) any { return i.FirstSeen.UTC().Format(sortableTimeLayout) }}
	byLastSeen  = sortKey{"last_seen", func(i Issue) any { return i.LastSeen.UTC().Format(sortableTimeLayout) }}
	byEvents    = sortKey{"event_count", func(i Issue) any { return i.EventCount }}
	byUsers     = sortKey{"user_count", func(i Issue) any { return i.UserCount }}
)

var sortKeys = map[IssueSort][]sortKey{
	SortLastSeen:  {byLastSeen},
	SortFirstSeen: {byFirstSeen, byLastSeen},
	SortEvents:    {byEvents, byLastSeen},
	SortUsers:     {byUsers, byLastSeen},
}

type IssueSort string

type IssueQuery struct {
	ProjectID string
	Status    Status
	Sort      IssueSort
	Search    string
	Limit     int
	Cursor    string
}

type IssuePage struct {
	Issues     []Issue
	NextCursor string
}

type IssueCounts struct {
	Open     int
	Resolved int
	Ignored  int
}

type sortKey struct {
	column string
	value  func(Issue) any
}

type issueCursor struct {
	Sort  IssueSort `json:"s"`
	Keys  []any     `json:"k"`
	RowID int64     `json:"r"`
}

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

func newIssueCursor(sort IssueSort, issue Issue, rowid int64) issueCursor {
	cursor := issueCursor{Sort: sort, RowID: rowid}
	for _, key := range sortKeys[sort] {
		cursor.Keys = append(cursor.Keys, key.value(issue))
	}
	return cursor
}

func (c issueCursor) encode() (string, error) {
	text, err := json.Marshal(c)
	if err != nil {
		return "", fmt.Errorf("encode Issue cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(text), nil
}

func (c issueCursor) condition() (string, []any) {
	var columns []string
	for _, key := range sortKeys[c.Sort] {
		columns = append(columns, key.column)
	}
	columns = append(columns, "rowid")
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(columns)), ", ")
	return "(" + strings.Join(columns, ", ") + ") < (" + marks + ")", append(slices.Clone(c.Keys), c.RowID)
}

func decodeIssueCursor(text string, sort IssueSort) (issueCursor, error) {
	var cursor issueCursor
	raw, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return issueCursor{}, ErrInvalidCursor
	}
	if json.Unmarshal(raw, &cursor) != nil || cursor.Sort != sort || len(cursor.Keys) != len(sortKeys[sort]) {
		return issueCursor{}, ErrInvalidCursor
	}
	for _, key := range cursor.Keys {
		switch key.(type) {
		case string, float64:
		default:
			return issueCursor{}, ErrInvalidCursor
		}
	}
	return cursor, nil
}

func orderBy(sort IssueSort) string {
	var order []string
	for _, key := range sortKeys[sort] {
		order = append(order, key.column+" DESC")
	}
	return strings.Join(append(order, "rowid DESC"), ", ")
}

func searchCondition(text string) (string, []any) {
	// FTS5 would read its query only up to a NUL, and fail.
	text = strings.TrimSpace(strings.ReplaceAll(text, "\x00", ""))
	switch {
	case text == "":
		return "TRUE", nil
	case utf8.RuneCountInString(text) < trigramSize:
		return containsFold + "(title, ?)", []any{text}
	default:
		// A quoted string is a phrase, so nothing in it is query syntax.
		phrase := `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
		return "rowid IN (SELECT rowid FROM issues_search WHERE issues_search MATCH ?)", []any{phrase}
	}
}

// newDriver is a driver with the functions the queries call. SQLite folds
// only the case of ASCII, so that comparison is made in Go.
func newDriver() *sqlite.Driver {
	d := &sqlite.Driver{}
	d.MustRegisterDeterministicScalarFunction(containsFold, 2, containsWithoutCase)
	return d
}

func containsWithoutCase(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, _ := args[0].(string)
	part, _ := args[1].(string)
	return strings.Contains(strings.ToLower(text), strings.ToLower(part)), nil
}
