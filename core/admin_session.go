package core

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
)

// sessionTokenSize is the number of random bytes of a session token.
const sessionTokenSize = 32

// StartSession returns a new opaque session token of the Admin adminID. Only
// its hash is stored, so a copy of data.db holds no usable session.
func (a *Admins) StartSession(ctx context.Context, adminID string) (string, error) {
	raw := make([]byte, sessionTokenSize)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(raw)

	if _, err := a.data.Write.ExecContext(ctx, "INSERT INTO admin_sessions (token, admin_id, created_at) VALUES (?, ?, ?)",
		hashKey(token), adminID, formatNow()); err != nil {
		return "", fmt.Errorf("insert session: %w", err)
	}
	return token, nil
}

// ResolveSession returns the Admin of token, and false if no session has it.
func (a *Admins) ResolveSession(ctx context.Context, token string) (Admin, bool, error) {
	var admin Admin
	err := a.data.Read.QueryRowContext(ctx, `
		SELECT a.id, a.email FROM admin_sessions s JOIN admins a ON a.id = s.admin_id
		WHERE s.token = ?`, hashKey(token)).Scan(&admin.ID, &admin.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return Admin{}, false, nil
	}
	if err != nil {
		return Admin{}, false, fmt.Errorf("resolve session: %w", err)
	}
	return admin, true, nil
}
