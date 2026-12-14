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
	minPasswordLength  = 10
	bootstrapTokenSize = 32
)

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrInvalidBootstrapToken  = errors.New("invalid bootstrap token")
	ErrPasswordChangeRequired = errors.New("password change required")
)

type Admin struct {
	ID                string
	Email             string
	Name              string
	CreatedAt         time.Time
	TemporaryPassword bool
}

type LimitError struct {
	Wait time.Duration
}

type FieldError struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldError
}

type Admins struct {
	data    *DB
	now     func() time.Time
	signIns *windowLimiter

	mu             sync.Mutex
	bootstrapToken string
}

func NewAdmins(data *DB, now func() time.Time) *Admins {
	dummyHash()
	return &Admins{data: data, now: now, signIns: newWindowLimiter(signInWindow)}
}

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

	err = a.data.withTx(ctx, "bootstrap", func(tx *sql.Tx) error {
		var count int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM admins").Scan(&count); err != nil {
			return fmt.Errorf("count admins: %w", err)
		}
		if count > 0 {
			return ErrInvalidBootstrapToken
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO admins (id, email, password_hash, created_at) VALUES (?, ?, ?, ?)",
			admin.ID, admin.Email, hash, a.formatNow()); err != nil {
			return fmt.Errorf("insert admin: %w", err)
		}
		return nil
	})
	if err != nil {
		return Admin{}, err
	}

	a.mu.Lock()
	a.bootstrapToken = ""
	a.mu.Unlock()
	return admin, nil
}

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
	return a.data.withTx(ctx, "password change", func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE admins SET password_hash = ?, temporary_password = 0 WHERE id = ?", newHash, admin.ID); err != nil {
			return fmt.Errorf("update password: %w", err)
		}
		return deleteSessions(ctx, tx, admin.ID)
	})
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("too many sign-in attempts, retry in %s", e.Wait)
}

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

func isEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func (a *Admins) formatNow() string {
	return formatTime(a.now())
}

func formatTime(t time.Time) string {
	return t.UTC().Format(sortableTimeLayout)
}
