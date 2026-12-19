package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"sync"
	"time"
)

const (
	CodeInvalid  = "invalid"
	CodeTooShort = "too_short"
	CodeRequired = "required"
	CodeTaken    = "taken"
)

var (
	ErrAdminNotFound = errors.New("admin not found")
	ErrLastAdmin     = errors.New("last admin")
	ErrOwnPassword   = errors.New("own password")
)

type Admin struct {
	ID                string
	Email             string
	Name              string
	CreatedAt         time.Time
	TemporaryPassword bool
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

func (a *Admins) Create(ctx context.Context, email, name, password string) (Admin, error) {
	return a.insert(ctx, email, name, password, true)
}

func (a *Admins) Provision(ctx context.Context, email, name, password string) (Admin, error) {
	return a.insert(ctx, email, name, password, false)
}

func (a *Admins) List(ctx context.Context) ([]Admin, error) {
	admins, err := queryAll(ctx, a.data.Read, scanAdmin, "SELECT id, email, name, created_at, temporary_password FROM admins ORDER BY created_at, email")
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	return admins, nil
}

func (a *Admins) Update(ctx context.Context, admin Admin) (Admin, error) {
	admin.Email = normalizeEmail(admin.Email)
	admin.Name = strings.TrimSpace(admin.Name)
	if !isEmail(admin.Email) {
		return Admin{}, &ValidationError{Fields: []FieldError{{Field: "email", Code: CodeInvalid}}}
	}

	err := a.data.withTx(ctx, "update admin", func(tx *sql.Tx) error {
		if err := checkEmail(ctx, tx, admin); err != nil {
			return err
		}
		var created string
		err := tx.QueryRowContext(ctx, "UPDATE admins SET email = ?, name = ? WHERE id = ? RETURNING created_at, temporary_password",
			admin.Email, admin.Name, admin.ID).Scan(&created, &admin.TemporaryPassword)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAdminNotFound
		}
		if err != nil {
			return fmt.Errorf("update admin: %w", err)
		}
		admin.CreatedAt, err = parseTime(created)
		return err
	})
	if err != nil {
		return Admin{}, err
	}
	return admin, nil
}

func (a *Admins) ResetPassword(ctx context.Context, requester, id, password string) error {
	if requester == id {
		return ErrOwnPassword
	}
	return a.replacePassword(ctx, id, password, true)
}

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

func (a *Admins) Delete(ctx context.Context, id string) error {
	return a.data.withTx(ctx, "delete admin", func(tx *sql.Tx) error {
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
		return nil
	})
}

func (e *ValidationError) Error() string {
	fields := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		fields[i] = f.Field + ": " + f.Code
	}
	return "invalid " + strings.Join(fields, ", ")
}

func (a *Admins) insert(ctx context.Context, email, name, password string, temporary bool) (Admin, error) {
	admin, hash, err := prepareAdmin(email, password)
	if err != nil {
		return Admin{}, err
	}
	admin.Name = strings.TrimSpace(name)
	admin.CreatedAt = a.now().UTC()
	admin.TemporaryPassword = temporary

	err = a.data.withTx(ctx, "create admin", func(tx *sql.Tx) error {
		if err := checkEmail(ctx, tx, admin); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO admins (id, email, name, password_hash, temporary_password, created_at)
			VALUES (?, ?, ?, ?, ?, ?)`, admin.ID, admin.Email, admin.Name, hash, temporary, formatTime(admin.CreatedAt)); err != nil {
			return fmt.Errorf("insert admin: %w", err)
		}
		return nil
	})
	if err != nil {
		return Admin{}, err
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

	return a.data.withTx(ctx, "replace password", func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE admins SET password_hash = ?, temporary_password = ? WHERE id = ?", hash, temporary, id)
		if err != nil {
			return fmt.Errorf("replace password: %w", err)
		}
		if err := requireRow(result, ErrAdminNotFound); err != nil {
			return err
		}
		return deleteSessions(ctx, tx, id)
	})
}

func (a *Admins) formatNow() string {
	return formatTime(a.now())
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

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}

func scanAdmin(row scanner) (Admin, error) {
	var admin Admin
	var created string
	if err := row.Scan(&admin.ID, &admin.Email, &admin.Name, &created, &admin.TemporaryPassword); err != nil {
		return Admin{}, fmt.Errorf("scan admin: %w", err)
	}
	var err error
	admin.CreatedAt, err = parseTime(created)
	return admin, err
}
