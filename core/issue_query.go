package core

import (
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"modernc.org/sqlite"
)

const (
	// trigramSize is the fewest characters the trigram index can look up.
	trigramSize = 3
	// containsFold is the SQL function for containsWithoutCase.
	containsFold = "contains_fold"
)

var (
	byFirstSeen = sortKey{"first_seen", func(i Issue) any { return i.FirstSeen.UTC().Format(timeLayout) }}
	byLastSeen  = sortKey{"last_seen", func(i Issue) any { return i.LastSeen.UTC().Format(timeLayout) }}
	byEvents    = sortKey{"event_count", func(i Issue) any { return i.EventCount }}
	byUsers     = sortKey{"user_count", func(i Issue) any { return i.UserCount }}
)

// sortKeys are the keys of each order, all descending; rowid breaks the ties
// left, by the order of insertion, newest first.
var sortKeys = map[IssueSort][]sortKey{
	SortLastSeen:  {byLastSeen},
	SortFirstSeen: {byFirstSeen, byLastSeen},
	SortEvents:    {byEvents, byLastSeen},
	SortUsers:     {byUsers, byLastSeen},
}

type sortKey struct {
	column string
	value  func(Issue) any
}

// issueCursor is the position of the last Issue of a page: the values of the
// keys of its order, and its rowid. A position, unlike an offset, stays right
// while the Issues before it move.
type issueCursor struct {
	Sort  IssueSort `json:"s"`
	Keys  []any     `json:"k"`
	RowID int64     `json:"r"`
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

// condition selects the Issues that come after the cursor.
func (c issueCursor) condition() (string, []any) {
	var columns []string
	for _, key := range sortKeys[c.Sort] {
		columns = append(columns, key.column)
	}
	columns = append(columns, "rowid")
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(columns)), ", ")
	return "(" + strings.Join(columns, ", ") + ") < (" + marks + ")", append(slices.Clone(c.Keys), c.RowID)
}

// decodeIssueCursor fails with ErrInvalidCursor unless text is a cursor of a
// page of the order sort.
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

// searchCondition selects the Issues whose title contains text, without
// case. A blank text selects every Issue.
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
