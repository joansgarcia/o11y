package core

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The field errors of an Admin's credentials.
const (
	CodeInvalid  = "invalid"
	CodeTooShort = "too_short"
)

const (
	minPasswordLength = 10
	// bootstrapTokenSize is the number of random bytes of the token of the
	// installation URL.
	bootstrapTokenSize = 32
)

var (
	// ErrInvalidCredentials is returned by Authenticate for an unknown email
	// or a wrong password alike, so a caller cannot tell which one failed.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidBootstrapToken is returned by Bootstrap for a wrong token, or
	// for any token once an Admin exists.
	ErrInvalidBootstrapToken = errors.New("invalid bootstrap token")
)

type Admin struct {
	// ID is a UUIDv7.
	ID string
	// Email is in lowercase.
	Email string
}

type FieldError struct {
	Field string
	Code  string
}

// ValidationError lists the fields of a request that break a rule.
type ValidationError struct {
	Fields []FieldError
}

// Admins holds the Admins in data.db, their sessions, and the token that
// creates the first Admin.
type Admins struct {
	data *DB

	mu sync.Mutex
	// bootstrapToken lives only in memory, so every start issues a new one.
	// It is empty once an Admin exists.
	bootstrapToken string
}

func NewAdmins(data *DB) *Admins {
	// Hash the dummy password now, so the first sign-in with an unknown
	// email takes no longer than the next ones.
	dummyHash()
	return &Admins{data: data}
}

// OpenBootstrap issues the token that creates the first Admin, and returns
// it, or false if an Admin already exists.
func (a *Admins) OpenBootstrap(ctx context.Context) (string, bool, error) {
	exists, err := a.exist(ctx)
	if err != nil || exists {
		return "", false, err
	}

	raw := make([]byte, bootstrapTokenSize)
	if _, err := rand.Read(raw); err != nil {
		return "", false, fmt.Errorf("generate bootstrap token: %w", err)
	}
	token := hex.EncodeToString(raw)

	a.mu.Lock()
	a.bootstrapToken = token
	a.mu.Unlock()
	return token, true, nil
}

// Bootstrap creates the first Admin with token, the one OpenBootstrap issued.
// It returns a *ValidationError for invalid credentials.
func (a *Admins) Bootstrap(ctx context.Context, token, email, password string) (Admin, error) {
	a.mu.Lock()
	current := a.bootstrapToken
	a.mu.Unlock()
	if current == "" || subtle.ConstantTimeCompare([]byte(token), []byte(current)) != 1 {
		return Admin{}, ErrInvalidBootstrapToken
	}

	admin, hash, err := prepareAdmin(email, password)
	if err != nil {
		return Admin{}, err
	}

	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Admin{}, fmt.Errorf("begin bootstrap: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// The write pool has one connection, so two requests with the same
	// token cannot both see no Admin.
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM admins").Scan(&count); err != nil {
		return Admin{}, fmt.Errorf("count admins: %w", err)
	}
	if count > 0 {
		return Admin{}, ErrInvalidBootstrapToken
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO admins (id, email, password_hash, created_at) VALUES (?, ?, ?, ?)",
		admin.ID, admin.Email, hash, formatNow()); err != nil {
		return Admin{}, fmt.Errorf("insert admin: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Admin{}, fmt.Errorf("commit bootstrap: %w", err)
	}

	a.mu.Lock()
	a.bootstrapToken = ""
	a.mu.Unlock()
	return admin, nil
}

// Authenticate returns the Admin with email and password, or
// ErrInvalidCredentials. It takes as long for an unknown email as for a
// wrong password.
func (a *Admins) Authenticate(ctx context.Context, email, password string) (Admin, error) {
	admin := Admin{Email: normalizeEmail(email)}
	var hash string
	err := a.data.Read.QueryRowContext(ctx, "SELECT id, password_hash FROM admins WHERE email = ?", admin.Email).Scan(&admin.ID, &hash)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return Admin{}, fmt.Errorf("find admin: %w", err)
		}
		hash = dummyHash()
	}

	ok, verifyErr := verifyPassword(hash, password)
	if verifyErr != nil {
		return Admin{}, verifyErr
	}
	if !ok || admin.ID == "" {
		return Admin{}, ErrInvalidCredentials
	}
	return admin, nil
}

func (e *ValidationError) Error() string {
	fields := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = f.Field + ": " + f.Code
	}
	return "invalid " + strings.Join(fields, ", ")
}

func (a *Admins) exist(ctx context.Context) (bool, error) {
	var count int
	if err := a.data.Read.QueryRowContext(ctx, "SELECT count(*) FROM admins").Scan(&count); err != nil {
		return false, fmt.Errorf("count admins: %w", err)
	}
	return count > 0, nil
}

// prepareAdmin validates email and password, and returns the new Admin with
// the hash of password.
func prepareAdmin(email, password string) (Admin, string, error) {
	admin := Admin{ID: NewID(), Email: normalizeEmail(email)}

	var fields []FieldError
	if !isEmail(admin.Email) {
		fields = append(fields, FieldError{Field: "email", Code: CodeInvalid})
	}
	if utf8.RuneCountInString(password) < minPasswordLength {
		fields = append(fields, FieldError{Field: "password", Code: CodeTooShort})
	}
	if fields != nil {
		return Admin{}, "", &ValidationError{Fields: fields}
	}

	hash, err := hashPassword(password)
	if err != nil {
		return Admin{}, "", err
	}
	return admin, hash, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// isEmail accepts a bare address, without a display name or angle brackets.
func isEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func formatNow() string {
	return time.Now().UTC().Format(timeLayout)
}
