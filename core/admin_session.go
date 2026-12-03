package core

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const (
	// sessionTokenSize is the number of random bytes of a session token.
	sessionTokenSize = 32
	// sessionIdle is how long a session lives without a request.
	sessionIdle = 7 * 24 * time.Hour
	// SessionLifetime is how long a session lives at most, however often it
	// is used.
	SessionLifetime = 30 * 24 * time.Hour
	// sessionTouch is the least time between two writes of last_used_at, so
	// a busy UI does not write data.db on every request.
	sessionTouch = time.Minute
)

// StartSession returns a new opaque session token of the Admin adminID. Only
// its hash is stored, so a copy of data.db holds no usable session.
func (a *Admins) StartSession(ctx context.Context, adminID string) (string, error) {
	raw := make([]byte, sessionTokenSize)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(raw)

	now := a.now()
	idleCutoff, lifetimeCutoff := sessionCutoffs(now)
	// Each sign-in also deletes the expired sessions, so they do not pile up.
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

// ResolveSession returns the Admin of token, and false if no session has it
// or the session expired. Using a session extends its idle expiration, never
// past SessionLifetime.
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

// EndSession deletes the session of token, if any.
func (a *Admins) EndSession(ctx context.Context, token string) error {
	if _, err := a.data.Write.ExecContext(ctx, "DELETE FROM admin_sessions WHERE token = ?", hashSecret(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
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

// sessionCutoffs returns the oldest last_used_at and created_at of a session
// that has not expired at now.
func sessionCutoffs(now time.Time) (idle, lifetime string) {
	return formatTime(now.Add(-sessionIdle)), formatTime(now.Add(-SessionLifetime))
}

func hashSecret(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
