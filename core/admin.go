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

const (
	CodeInvalid  = "invalid"
	CodeTooShort = "too_short"
	CodeRequired = "required"
	CodeTaken    = "taken"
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
	// ErrPasswordChangeRequired is returned by Authenticate for the right
	// temporary password: the Admin must change it before signing in.
	ErrPasswordChangeRequired = errors.New("password change required")
)

type Admin struct {
	ID                string
	Email             string
	Name              string
	CreatedAt         time.Time
	TemporaryPassword bool
}

// LimitError is returned by Authenticate when the IP or the email ran out of
// sign-in attempts.
type LimitError struct {
	// Wait is the time until the next attempt fits.
	Wait time.Duration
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
	data    *DB
	now     func() time.Time
	signIns *windowLimiter

	mu             sync.Mutex
	bootstrapToken string
}

func NewAdmins(data *DB, now func() time.Time) *Admins {
	// Hash the dummy password now, so the first sign-in with an unknown
	// email takes no longer than the next ones.
	dummyHash()
	return &Admins{data: data, now: now, signIns: newWindowLimiter(signInWindow)}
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
		admin.ID, admin.Email, hash, a.formatNow()); err != nil {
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
// ErrInvalidCredentials, or ErrPasswordChangeRequired for the right
// temporary password. It takes as long for an unknown email as for a
// wrong password. Every attempt counts against the limits of ip and email,
// and once either runs out it returns a *LimitError without checking the
// password.
func (a *Admins) Authenticate(ctx context.Context, ip, email, password string) (Admin, error) {
	admin, err := a.verify(ctx, ip, email, password)
	if err != nil {
		return Admin{}, err
	}
	if admin.TemporaryPassword {
		return Admin{}, ErrPasswordChangeRequired
	}
	return admin, nil
}

func (a *Admins) verify(ctx context.Context, ip, email, password string) (Admin, error) {
	admin := Admin{Email: normalizeEmail(email)}
	if err := a.takeSignIn(ip, admin.Email); err != nil {
		return Admin{}, err
	}

	var hash string
	err := a.data.Read.QueryRowContext(ctx, "SELECT id, password_hash, temporary_password FROM admins WHERE email = ?",
		admin.Email).Scan(&admin.ID, &hash, &admin.TemporaryPassword)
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

// ChangePassword replaces the password of the Admin with email, given its
// current one, temporary or not, and ends every session of that Admin. It needs no session, as
// the login does not: a wrong email or current password returns
// ErrInvalidCredentials and counts against the sign-in limits of ip and
// email, as Authenticate does. An invalid next password returns a
// *ValidationError before any attempt counts.
func (a *Admins) ChangePassword(ctx context.Context, ip, email, current, next string) error {
	if err := checkPassword(next); err != nil {
		return err
	}
	admin, err := a.verify(ctx, ip, email, current)
	if err != nil {
		return err
	}

	newHash, err := hashPassword(next)
	if err != nil {
		return err
	}
	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin password change: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "UPDATE admins SET password_hash = ?, temporary_password = 0 WHERE id = ?", newHash, admin.ID); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE admin_id = ?", admin.ID); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit password change: %w", err)
	}
	return nil
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("too many sign-in attempts, retry in %s", e.Wait)
}

// RetryAfter is Wait in whole seconds, rounded up and at least 1.
func (e *LimitError) RetryAfter() int {
	return roundUpSeconds(e.Wait)
}

func (e *ValidationError) Error() string {
	fields := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = f.Field + ": " + f.Code
	}
	return "invalid " + strings.Join(fields, ", ")
}

// takeSignIn counts an attempt against the limits of ip and email.
func (a *Admins) takeSignIn(ip, email string) error {
	limits := map[string]int{"ip:" + ip: signInPerIP, "email:" + email: signInPerEmail}
	if ok, wait := a.signIns.take(limits, a.now()); !ok {
		return &LimitError{Wait: wait}
	}
	return nil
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
	var short *ValidationError
	if errors.As(checkPassword(password), &short) {
		fields = append(fields, short.Fields...)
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

func checkPassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLength {
		return &ValidationError{Fields: []FieldError{{Field: "password", Code: CodeTooShort}}}
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// isEmail accepts a bare address, without a display name or angle brackets.
func isEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func (a *Admins) formatNow() string {
	return formatTime(a.now())
}

func formatTime(t time.Time) string {
	return t.UTC().Format(timeLayout)
}
