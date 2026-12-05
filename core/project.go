package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	KeyPrefix = "trace_"
	keySize   = 24
	// keyDigits is the length of keySize bytes in base62, so every key has
	// the same length.
	keyDigits       = 33
	lastDigits      = 4
	minLabelLength  = 3
	DefaultKeyLabel = "default"
	// useResolution is how often, at most, a request that sends a key writes
	// its last_used_at, so ingestion does not write data.db on every batch.
	useResolution  = time.Minute
	projectColumns = "id, name, slug, redaction_terms, coalesce(rate_limit, 0)"
)

var (
	ErrKeyNotFound = errors.New("ingest key not found")
	// ErrProjectNotFound is returned for a Project that does not exist.
	ErrProjectNotFound = errors.New("project not found")
)

var slugPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

type Project struct {
	// ID is a UUIDv7.
	ID   string
	Name string
	Slug string
	// RedactionTerms are the key terms the Project redacts on top of the
	// default ones.
	RedactionTerms []string
	// RateLimit overrides the default rate limit, in Events/s. Zero keeps
	// the default.
	RateLimit float64
}

type IngestKey struct {
	// ID is a UUIDv7.
	ID    string
	Label string
	// Key is empty except on the IngestKey that creates it.
	Key        string
	LastDigits string
	CreatedAt  time.Time
	// LastUsedAt is zero if no request sent the key yet.
	LastUsedAt time.Time
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Projects resolves Ingest Keys from an in-memory cache of the active keys in
// data.db. Every change to the keys must call Invalidate, so the next Resolve
// reloads the cache; between changes, Resolve never reads data.db.
type Projects struct {
	data *DB

	mu sync.RWMutex
	// keys maps the hash of each active key to its Project. It is nil while
	// the cache is invalid.
	keys map[string]Project

	usedMu sync.Mutex
	used   map[string]time.Time

	purgeWake chan struct{}
}

func NewProjects(data *DB) *Projects {
	return &Projects{data: data, used: map[string]time.Time{}, purgeWake: make(chan struct{}, 1)}
}

func (p *Projects) Create(ctx context.Context, name, slug string) (Project, IngestKey, error) {
	project := Project{ID: NewID(), Name: strings.TrimSpace(name), Slug: strings.TrimSpace(slug)}
	if err := validateProject(project); err != nil {
		return Project{}, IngestKey{}, err
	}
	key, err := newIngestKey(DefaultKeyLabel)
	if err != nil {
		return Project{}, IngestKey{}, err
	}

	tx, err := p.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Project{}, IngestKey{}, fmt.Errorf("begin create project: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := checkSlug(ctx, tx, project); err != nil {
		return Project{}, IngestKey{}, err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO projects (id, name, slug, created_at) VALUES (?, ?, ?, ?)",
		project.ID, project.Name, project.Slug, formatTime(key.CreatedAt)); err != nil {
		return Project{}, IngestKey{}, fmt.Errorf("insert project: %w", err)
	}
	if err := insertKey(ctx, tx, project.ID, key); err != nil {
		return Project{}, IngestKey{}, err
	}
	if err := tx.Commit(); err != nil {
		return Project{}, IngestKey{}, fmt.Errorf("commit create project: %w", err)
	}

	p.Invalidate()
	return project, key, nil
}

func (p *Projects) List(ctx context.Context) ([]Project, error) {
	rows, err := p.data.Read.QueryContext(ctx, "SELECT "+projectColumns+" FROM live_projects ORDER BY name, slug")
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer func() { _ = rows.Close() }()

	projects := []Project{}
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	return projects, nil
}

func (p *Projects) Get(ctx context.Context, projectID string) (Project, error) {
	project, err := scanProject(p.data.Read.QueryRowContext(ctx, "SELECT "+projectColumns+" FROM live_projects WHERE id = ?", projectID))
	if errors.Is(err, sql.ErrNoRows) {
		return Project{}, ErrProjectNotFound
	}
	return project, err
}

func (p *Projects) Update(ctx context.Context, project Project) (Project, error) {
	project.Name = strings.TrimSpace(project.Name)
	project.Slug = strings.TrimSpace(project.Slug)
	project.RedactionTerms = normalizeTerms(project.RedactionTerms)
	if err := validateProject(project); err != nil {
		return Project{}, err
	}
	terms, err := json.Marshal(append([]string{}, project.RedactionTerms...))
	if err != nil {
		return Project{}, fmt.Errorf("encode redaction terms: %w", err)
	}
	var limit any
	if project.RateLimit > 0 {
		limit = project.RateLimit
	}

	tx, err := p.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Project{}, fmt.Errorf("begin update project: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := checkSlug(ctx, tx, project); err != nil {
		return Project{}, err
	}
	result, err := tx.ExecContext(ctx, "UPDATE projects SET name = ?, slug = ?, redaction_terms = ?, rate_limit = ? WHERE id = ? AND deleted_at IS NULL",
		project.Name, project.Slug, string(terms), limit, project.ID)
	if err != nil {
		return Project{}, fmt.Errorf("update project: %w", err)
	}
	if err := requireRow(result, ErrProjectNotFound); err != nil {
		return Project{}, err
	}
	if err := tx.Commit(); err != nil {
		return Project{}, fmt.Errorf("commit update project: %w", err)
	}

	p.Invalidate()
	return project, nil
}

// Delete removes the Project projectID from the API and revokes its Ingest
// Keys at once. Its Events and Issues stay until the purge removes them.
func (p *Projects) Delete(ctx context.Context, projectID string, now time.Time) error {
	at := formatTime(now)
	tx, err := p.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete project: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	result, err := tx.ExecContext(ctx, "UPDATE projects SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL", at, projectID)
	if err != nil {
		return fmt.Errorf("delete project: %w", err)
	}
	if err := requireRow(result, ErrProjectNotFound); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE ingest_keys SET revoked_at = ? WHERE project_id = ? AND revoked_at IS NULL", at, projectID); err != nil {
		return fmt.Errorf("revoke ingest keys: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete project: %w", err)
	}

	p.Invalidate()
	select {
	case p.purgeWake <- struct{}{}:
	default:
	}
	return nil
}

func (p *Projects) CreateKey(ctx context.Context, projectID, label string) (IngestKey, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return IngestKey{}, &ValidationError{Fields: []FieldError{{Field: "label", Code: CodeRequired}}}
	}
	key, err := newIngestKey(label)
	if err != nil {
		return IngestKey{}, err
	}

	tx, err := p.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return IngestKey{}, fmt.Errorf("begin create ingest key: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if err := requireProject(ctx, tx, projectID); err != nil {
		return IngestKey{}, err
	}
	if err := insertKey(ctx, tx, projectID, key); err != nil {
		return IngestKey{}, err
	}
	if err := tx.Commit(); err != nil {
		return IngestKey{}, fmt.Errorf("commit create ingest key: %w", err)
	}

	p.Invalidate()
	return key, nil
}

func (p *Projects) ListKeys(ctx context.Context, projectID string) ([]IngestKey, error) {
	if err := requireProject(ctx, p.data.Read, projectID); err != nil {
		return nil, err
	}
	rows, err := p.data.Read.QueryContext(ctx, `
		SELECT id, label, last_digits, created_at, coalesce(last_used_at, '')
		FROM ingest_keys WHERE project_id = ? AND revoked_at IS NULL
		ORDER BY created_at, id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list ingest keys: %w", err)
	}
	defer func() { _ = rows.Close() }()

	keys := []IngestKey{}
	for rows.Next() {
		var key IngestKey
		var created, used string
		if err := rows.Scan(&key.ID, &key.Label, &key.LastDigits, &created, &used); err != nil {
			return nil, fmt.Errorf("list ingest keys: %w", err)
		}
		if key.CreatedAt, err = parseTime(created); err != nil {
			return nil, fmt.Errorf("parse created_at: %w", err)
		}
		if key.LastUsedAt, err = parseTime(used); err != nil {
			return nil, fmt.Errorf("parse last_used_at: %w", err)
		}
		keys = append(keys, key)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list ingest keys: %w", err)
	}
	return keys, nil
}

func (p *Projects) Revoke(ctx context.Context, projectID, keyID string) error {
	result, err := p.data.Write.ExecContext(ctx, "UPDATE ingest_keys SET revoked_at = ? WHERE id = ? AND project_id = ? AND revoked_at IS NULL",
		formatTime(time.Now()), keyID, projectID)
	if err != nil {
		return fmt.Errorf("revoke ingest key: %w", err)
	}
	if err := requireRow(result, ErrKeyNotFound); err != nil {
		return err
	}

	p.Invalidate()
	return nil
}

// Resolve returns the Project of key, and false if key is unknown or revoked.
// It reads data.db only to reload an invalid cache.
func (p *Projects) Resolve(ctx context.Context, key string) (Project, bool, error) {
	p.mu.RLock()
	keys := p.keys
	p.mu.RUnlock()
	if keys == nil {
		var err error
		if keys, err = p.load(ctx); err != nil {
			return Project{}, false, err
		}
	}

	project, ok := keys[hashSecret(key)]
	return project, ok, nil
}

func (p *Projects) MarkUsed(ctx context.Context, key string, now time.Time) error {
	hash := hashSecret(key)
	p.usedMu.Lock()
	if last, ok := p.used[hash]; ok && now.Sub(last) < useResolution {
		p.usedMu.Unlock()
		return nil
	}
	p.used[hash] = now
	p.usedMu.Unlock()

	if _, err := p.data.Write.ExecContext(ctx, "UPDATE ingest_keys SET last_used_at = ? WHERE key = ?", formatTime(now), hash); err != nil {
		return fmt.Errorf("mark ingest key used: %w", err)
	}
	return nil
}

func (p *Projects) Invalidate() {
	p.mu.Lock()
	p.keys = nil
	p.mu.Unlock()
}

// load fills the cache unless another call already did. It holds the lock
// while it reads, so an Invalidate after a commit always discards a cache
// read before it.
func (p *Projects) load(ctx context.Context) (map[string]Project, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.keys != nil {
		return p.keys, nil
	}

	rows, err := p.data.Read.QueryContext(ctx, `
		SELECT k.key, p.id, p.name, p.slug, p.redaction_terms, coalesce(p.rate_limit, 0)
		FROM ingest_keys k JOIN live_projects p ON p.id = k.project_id
		WHERE k.revoked_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("load ingest keys: %w", err)
	}
	defer func() { _ = rows.Close() }()

	keys := map[string]Project{}
	for rows.Next() {
		var hash string
		var project Project
		var terms string
		if err := rows.Scan(&hash, &project.ID, &project.Name, &project.Slug, &terms, &project.RateLimit); err != nil {
			return nil, fmt.Errorf("load ingest keys: %w", err)
		}
		if project.RedactionTerms, err = decodeTerms(terms); err != nil {
			return nil, err
		}
		keys[hash] = project
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load ingest keys: %w", err)
	}

	p.keys = keys
	return keys, nil
}

func isLabel(s string, anyLetter bool) bool {
	if utf8.RuneCountInString(s) < minLabelLength {
		return false
	}
	for _, r := range s {
		if (anyLetter && unicode.IsLetter(r)) || (!anyLetter && r >= 'a' && r <= 'z') {
			return true
		}
	}
	return false
}

func validateProject(project Project) error {
	var fields []FieldError
	switch {
	case project.Name == "":
		fields = append(fields, FieldError{Field: "name", Code: CodeRequired})
	case !isLabel(project.Name, true):
		fields = append(fields, FieldError{Field: "name", Code: CodeInvalid})
	}
	switch {
	case project.Slug == "":
		fields = append(fields, FieldError{Field: "slug", Code: CodeRequired})
	case !isLabel(project.Slug, false) || !slugPattern.MatchString(project.Slug):
		fields = append(fields, FieldError{Field: "slug", Code: CodeInvalid})
	}
	if project.RateLimit < 0 {
		fields = append(fields, FieldError{Field: "rate_limit", Code: CodeInvalid})
	}
	if fields != nil {
		return &ValidationError{Fields: fields}
	}
	return nil
}

func checkSlug(ctx context.Context, tx *sql.Tx, project Project) error {
	var taken bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM live_projects WHERE slug = ? AND id != ?)", project.Slug, project.ID).Scan(&taken); err != nil {
		return fmt.Errorf("check slug: %w", err)
	}
	if taken {
		return &ValidationError{Fields: []FieldError{{Field: "slug", Code: CodeTaken}}}
	}
	return nil
}

func requireProject(ctx context.Context, q querier, projectID string) error {
	var exists bool
	if err := q.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM live_projects WHERE id = ?)", projectID).Scan(&exists); err != nil {
		return fmt.Errorf("find project: %w", err)
	}
	if !exists {
		return ErrProjectNotFound
	}
	return nil
}

func requireRow(result sql.Result, notFound error) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return notFound
	}
	return nil
}

func insertKey(ctx context.Context, tx *sql.Tx, projectID string, key IngestKey) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO ingest_keys (id, project_id, key, label, last_digits, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		key.ID, projectID, hashSecret(key.Key), key.Label, key.LastDigits, formatTime(key.CreatedAt)); err != nil {
		return fmt.Errorf("insert ingest key: %w", err)
	}
	return nil
}

func scanProject(row interface{ Scan(...any) error }) (Project, error) {
	var project Project
	var terms string
	if err := row.Scan(&project.ID, &project.Name, &project.Slug, &terms, &project.RateLimit); err != nil {
		return Project{}, err
	}
	var err error
	if project.RedactionTerms, err = decodeTerms(terms); err != nil {
		return Project{}, err
	}
	return project, nil
}

func decodeTerms(stored string) ([]string, error) {
	var terms []string
	if err := json.Unmarshal([]byte(stored), &terms); err != nil {
		return nil, fmt.Errorf("decode redaction terms: %w", err)
	}
	if len(terms) == 0 {
		return nil, nil
	}
	return terms, nil
}

func normalizeTerms(terms []string) []string {
	var normalized []string
	for _, term := range terms {
		term = strings.TrimSpace(term)
		if term != "" && !slices.Contains(normalized, term) {
			normalized = append(normalized, term)
		}
	}
	return normalized
}

func newIngestKey(label string) (IngestKey, error) {
	raw := make([]byte, keySize)
	if _, err := rand.Read(raw); err != nil {
		return IngestKey{}, fmt.Errorf("generate ingest key: %w", err)
	}
	digits := new(big.Int).SetBytes(raw).Text(62)
	key := KeyPrefix + strings.Repeat("0", keyDigits-len(digits)) + digits
	return IngestKey{ID: NewID(), Label: label, Key: key, LastDigits: key[len(key)-lastDigits:], CreatedAt: time.Now().UTC()}, nil
}

func MaskKey(lastDigits string) string {
	return KeyPrefix + "****" + lastDigits
}
