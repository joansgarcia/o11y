package engine

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

const (
	minPasswordLength  = 10
	bootstrapTokenSize = 32
)

const (
	sessionTokenSize = 32
	sessionIdle      = 7 * 24 * time.Hour
	SessionLifetime  = 30 * 24 * time.Hour
	sessionTouch     = time.Minute
)

const (
	signInWindow   = 15 * time.Minute
	signInPerIP    = 10
	signInPerEmail = 5
)

const (
	argonMemory  = 19 * 1024
	argonTime    = 2
	argonThreads = 1
	argonKeySize = 32
	argonSalt    = 16
)

var (
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrInvalidBootstrapToken  = errors.New("invalid bootstrap token")
	ErrPasswordChangeRequired = errors.New("password change required")
)

var dummyHash = sync.OnceValue(func() string {
	hash, err := hashPassword(rand.Text())
	if err != nil {
		panic(err)
	}
	return hash
})

type LimitError struct {
	Wait time.Duration
}

type windowLimiter struct {
	window time.Duration

	mu      sync.Mutex
	windows map[string]attemptWindow
	swept   time.Time
}

type attemptWindow struct {
	start time.Time
	count int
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

func (a *Admins) StartSession(ctx context.Context, adminID string) (string, error) {
	raw := make([]byte, sessionTokenSize)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(raw)

	now := a.now()
	idleCutoff, lifetimeCutoff := sessionCutoffs(now)
	if _, err := a.data.Write.ExecContext(ctx, "DELETE FROM admin_sessions WHERE last_used_at < ? OR created_at < ?",
		idleCutoff, lifetimeCutoff); err != nil {
		return "", fmt.Errorf("delete expired sessions: %w", err)
	}
	if _, err := a.data.Write.ExecContext(ctx, "INSERT INTO admin_sessions (token, admin_id, created_at, last_used_at) VALUES (?, ?, ?, ?)",
		hashSecret(token), adminID, formatTime(now), formatTime(now)); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return token, nil
}

func (a *Admins) ResolveSession(ctx context.Context, token string) (Admin, bool, error) {
	now := a.now()
	key := hashSecret(token)
	admin, lastUsed, ok, err := a.findSession(ctx, key, now)
	if err != nil || !ok {
		return Admin{}, false, err
	}

	if lastUsed < formatTime(now.Add(-sessionTouch)) {
		if _, err := a.data.Write.ExecContext(ctx, "UPDATE admin_sessions SET last_used_at = ? WHERE token = ?",
			formatTime(now), key); err != nil {
			return Admin{}, false, fmt.Errorf("touch session: %w", err)
		}
	}
	return admin, true, nil
}

func (a *Admins) CheckSession(ctx context.Context, token string) (bool, error) {
	_, _, ok, err := a.findSession(ctx, hashSecret(token), a.now())
	return ok, err
}

func (a *Admins) EndSession(ctx context.Context, token string) error {
	if _, err := a.data.Write.ExecContext(ctx, "DELETE FROM admin_sessions WHERE token = ?", hashSecret(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("too many sign-in attempts, retry in %s", e.Wait)
}

func (e *LimitError) RetryAfter() int {
	return roundUpSeconds(e.Wait)
}

func (a *Admins) exist(ctx context.Context) (bool, error) {
	var count int
	if err := a.data.Read.QueryRowContext(ctx, "SELECT count(*) FROM admins").Scan(&count); err != nil {
		return false, fmt.Errorf("count admins: %w", err)
	}
	return count > 0, nil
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

func (a *Admins) takeSignIn(ip, email string) error {
	limits := map[string]int{"ip:" + ip: signInPerIP, "email:" + email: signInPerEmail}
	if ok, wait := a.signIns.take(limits, a.now()); !ok {
		return &LimitError{Wait: wait}
	}
	return nil
}

func (a *Admins) findSession(ctx context.Context, key string, now time.Time) (Admin, string, bool, error) {
	idleCutoff, lifetimeCutoff := sessionCutoffs(now)
	var admin Admin
	var lastUsed string
	err := a.data.Read.QueryRowContext(ctx, `
		SELECT a.id, a.email, s.last_used_at FROM admin_sessions s JOIN admins a ON a.id = s.admin_id
		WHERE s.token = ? AND s.last_used_at >= ? AND s.created_at >= ?`,
		key, idleCutoff, lifetimeCutoff).Scan(&admin.ID, &admin.Email, &lastUsed)
	if errors.Is(err, sql.ErrNoRows) {
		return Admin{}, "", false, nil
	}
	if err != nil {
		return Admin{}, "", false, fmt.Errorf("resolve session: %w", err)
	}
	return admin, lastUsed, true, nil
}

func sessionCutoffs(now time.Time) (idle, lifetime string) {
	return formatTime(now.Add(-sessionIdle)), formatTime(now.Add(-SessionLifetime))
}

func deleteSessions(ctx context.Context, tx *sql.Tx, adminID string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE admin_id = ?", adminID); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	return nil
}

func checkPassword(password string) error {
	if utf8.RuneCountInString(password) < minPasswordLength {
		return &ValidationError{Fields: []FieldError{{Field: "password", Code: CodeTooShort}}}
	}
	return nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, argonSalt)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeySize)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

func verifyPassword(hash, password string) (bool, error) {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, fmt.Errorf("unknown password hash format")
	}
	var version int
	var memory, passes uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, fmt.Errorf("unknown argon2 version %q", parts[2])
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &passes, &threads); err != nil {
		return false, fmt.Errorf("parse argon2 parameters: %w", err)
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("decode salt: %w", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("decode password hash: %w", err)
	}

	got := argon2.IDKey([]byte(password), salt, passes, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

func newWindowLimiter(window time.Duration) *windowLimiter {
	return &windowLimiter{window: window, windows: map[string]attemptWindow{}}
}

func (l *windowLimiter) take(limits map[string]int, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.sweep(now)
	var wait time.Duration
	for key, limit := range limits {
		if w, ok := l.current(key, now); ok && w.count >= limit {
			wait = max(wait, w.start.Add(l.window).Sub(now))
		}
	}
	if wait > 0 {
		return false, wait
	}
	for key := range limits {
		w, ok := l.current(key, now)
		if !ok {
			w = attemptWindow{start: now}
		}
		w.count++
		l.windows[key] = w
	}
	return true, 0
}

func (l *windowLimiter) current(key string, now time.Time) (attemptWindow, bool) {
	w, ok := l.windows[key]
	return w, ok && now.Before(w.start.Add(l.window))
}

func (l *windowLimiter) sweep(now time.Time) {
	if now.Sub(l.swept) < l.window {
		return
	}
	for key := range l.windows {
		if _, ok := l.current(key, now); !ok {
			delete(l.windows, key)
		}
	}
	l.swept = now
}
