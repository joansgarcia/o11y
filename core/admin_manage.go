package core

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrAdminNotFound = errors.New("admin not found")
	// ErrLastAdmin is returned by Delete for the only Admin, so the
	// instance always keeps one that can sign in.
	ErrLastAdmin = errors.New("last admin")
	// ErrOwnPassword is returned by ResetPassword for the Admin that asks
	// for it, who must change it with ChangePassword and its current one.
	ErrOwnPassword = errors.New("own password")
)

// Create adds an Admin with a temporary password, which the Admin must
// change before signing in. It returns a *ValidationError for an invalid or
// taken email, or a short password.
func (a *Admins) Create(ctx context.Context, email, name, password string) (Admin, error) {
	return a.insert(ctx, email, name, password, true)
}

// Provision is Create for the Operator, who has no Admin to hand a temporary
// password to: the password is final, so the Admin can sign in with it.
func (a *Admins) Provision(ctx context.Context, email, name, password string) (Admin, error) {
	return a.insert(ctx, email, name, password, false)
}

// List returns every Admin, the oldest first.
func (a *Admins) List(ctx context.Context) ([]Admin, error) {
	rows, err := a.data.Read.QueryContext(ctx, "SELECT id, email, name, created_at, temporary_password FROM admins ORDER BY created_at, email")
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var admins []Admin
	for rows.Next() {
		var admin Admin
		var created string
		if err := rows.Scan(&admin.ID, &admin.Email, &admin.Name, &created, &admin.TemporaryPassword); err != nil {
			return nil, fmt.Errorf("scan admin: %w", err)
		}
		if admin.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		admins = append(admins, admin)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	return admins, nil
}

// Update changes the email and the name of admin.ID, and returns the Admin
// as stored. It returns a *ValidationError for an invalid or taken email.
func (a *Admins) Update(ctx context.Context, admin Admin) (Admin, error) {
	admin.Email = normalizeEmail(admin.Email)
	admin.Name = strings.TrimSpace(admin.Name)
	if !isEmail(admin.Email) {
		return Admin{}, &ValidationError{Fields: []FieldError{{Field: "email", Code: CodeInvalid}}}
	}

	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Admin{}, fmt.Errorf("begin update admin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := checkEmail(ctx, tx, admin); err != nil {
		return Admin{}, err
	}
	var created string
	err = tx.QueryRowContext(ctx, "UPDATE admins SET email = ?, name = ? WHERE id = ? RETURNING created_at, temporary_password",
		admin.Email, admin.Name, admin.ID).Scan(&created, &admin.TemporaryPassword)
	if errors.Is(err, sql.ErrNoRows) {
		return Admin{}, ErrAdminNotFound
	}
	if err != nil {
		return Admin{}, fmt.Errorf("update admin: %w", err)
	}
	if admin.CreatedAt, err = parseTime(created); err != nil {
		return Admin{}, err
	}
	if err := tx.Commit(); err != nil {
		return Admin{}, fmt.Errorf("commit update admin: %w", err)
	}
	return admin, nil
}

// ResetPassword gives the Admin id a temporary password, which it must
// change before signing in again, and ends every session of that Admin.
// requester is the Admin who asks for it, and must be another one.
func (a *Admins) ResetPassword(ctx context.Context, requester, id, password string) error {
	if requester == id {
		return ErrOwnPassword
	}
	return a.replacePassword(ctx, id, password, true)
}

// SetPassword is ResetPassword for the Operator, who names the Admin by its
// email: the password is final, and every session of that Admin ends.
func (a *Admins) SetPassword(ctx context.Context, email, password string) (Admin, error) {
	admin := Admin{Email: normalizeEmail(email)}
	var created string
	err := a.data.Read.QueryRowContext(ctx, "SELECT id, name, created_at FROM admins WHERE email = ?",
		admin.Email).Scan(&admin.ID, &admin.Name, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Admin{}, ErrAdminNotFound
	}
	if err != nil {
		return Admin{}, fmt.Errorf("find admin: %w", err)
	}
	if admin.CreatedAt, err = parseTime(created); err != nil {
		return Admin{}, err
	}
	if err := a.replacePassword(ctx, admin.ID, password, false); err != nil {
		return Admin{}, err
	}
	return admin, nil
}

// Delete removes the Admin id with its sessions.
func (a *Admins) Delete(ctx context.Context, id string) error {
	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete admin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// The write pool has one connection, so two Admins who delete each other
	// at once cannot both see the other one left.
	var count int
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT count(*), coalesce(max(id = ?), 0) FROM admins", id).Scan(&count, &exists); err != nil {
		return fmt.Errorf("count admins: %w", err)
	}
	switch {
	case !exists:
		return ErrAdminNotFound
	case count == 1:
		return ErrLastAdmin
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM admins WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete admin: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete admin: %w", err)
	}
	return nil
}

func (a *Admins) insert(ctx context.Context, email, name, password string, temporary bool) (Admin, error) {
	admin, hash, err := prepareAdmin(email, password)
	if err != nil {
		return Admin{}, err
	}
	admin.Name = strings.TrimSpace(name)
	admin.CreatedAt = a.now().UTC()
	admin.TemporaryPassword = temporary

	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return Admin{}, fmt.Errorf("begin create admin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := checkEmail(ctx, tx, admin); err != nil {
		return Admin{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO admins (id, email, name, password_hash, temporary_password, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, admin.ID, admin.Email, admin.Name, hash, temporary, formatTime(admin.CreatedAt)); err != nil {
		return Admin{}, fmt.Errorf("insert admin: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Admin{}, fmt.Errorf("commit create admin: %w", err)
	}
	return admin, nil
}

func (a *Admins) replacePassword(ctx context.Context, id, password string, temporary bool) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	tx, err := a.data.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace password: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	result, err := tx.ExecContext(ctx, "UPDATE admins SET password_hash = ?, temporary_password = ? WHERE id = ?", hash, temporary, id)
	if err != nil {
		return fmt.Errorf("replace password: %w", err)
	}
	if err := requireAffected(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM admin_sessions WHERE admin_id = ?", id); err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace password: %w", err)
	}
	return nil
}

func checkEmail(ctx context.Context, tx *sql.Tx, admin Admin) error {
	var taken bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM admins WHERE email = ? AND id != ?)", admin.Email, admin.ID).Scan(&taken); err != nil {
		return fmt.Errorf("check email: %w", err)
	}
	if taken {
		return &ValidationError{Fields: []FieldError{{Field: "email", Code: CodeTaken}}}
	}
	return nil
}

func requireAffected(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("count changed admins: %w", err)
	}
	if affected == 0 {
		return ErrAdminNotFound
	}
	return nil
}
