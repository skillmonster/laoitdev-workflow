# Auth repositories on PostgreSQL (pgx)

One listing per model, for a project on `pgxpool` (`backend-postgres`, "Driver"). Use it instead of the "Repository" section of the model's file; everything else there stays, because `pgx.ErrNoRows` matches `errors.Is(err, sql.ErrNoRows)`. `psql` is the project's shared builder: keep one declaration.

## HS256 JWT (`jwt-hs256`)

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"{module}/internal/models"
)

var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

// GetAccountByUsername returns the active account with its hash, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetAccountByUsername(ctx context.Context, username string) (*models.Account, error) {
	sqlStr, args, err := psql.Select("id", "username", "full_name", "role", "password_hash").
		From("users").Where(squirrel.Eq{"username": username, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var a models.Account
	if err := r.db.QueryRow(ctx, sqlStr, args...).
		Scan(&a.ID, &a.Username, &a.FullName, &a.Role, &a.PasswordHash); err != nil {
		return nil, err
	}
	return &a, nil
}

// GetUserByID returns the active user, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := psql.Select("id", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRow(ctx, sqlStr, args...).Scan(&u.ID, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}
```

## Session token (`session-db`)

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"{module}/internal/models"
)

var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

// GetAccountByUsername returns the active account with its hash, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetAccountByUsername(ctx context.Context, username string) (*models.Account, error) {
	sqlStr, args, err := psql.Select("id", "username", "full_name", "role", "password_hash").
		From("users").Where(squirrel.Eq{"username": username, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var a models.Account
	if err := r.db.QueryRow(ctx, sqlStr, args...).
		Scan(&a.ID, &a.Username, &a.FullName, &a.Role, &a.PasswordHash); err != nil {
		return nil, err
	}
	return &a, nil
}

// GetUserByID returns the active user, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := psql.Select("id", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRow(ctx, sqlStr, args...).Scan(&u.ID, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) CreateSession(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error {
	sqlStr, args, err := psql.Insert("sessions").Columns("user_id", "token_hash", "expires_at").
		Values(userID, tokenHash, expiresAt).ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := r.db.Exec(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

// GetSessionUser returns the session's user and expiry, or pgx.ErrNoRows (it matches sql.ErrNoRows). No expiry filter: the
// service decides. The user row is read on every request, so a role change applies at once.
func (r *UserRepository) GetSessionUser(ctx context.Context, tokenHash []byte) (*models.User, time.Time, error) {
	sqlStr, args, err := psql.Select("u.id", "u.username", "u.full_name", "u.role", "s.expires_at").
		From("sessions s").Join("users u ON u.id = s.user_id").
		Where(squirrel.Eq{"s.token_hash": tokenHash, "u.deleted_at": nil, "u.status": "active"}).ToSql()
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	var expiresAt time.Time
	if err := r.db.QueryRow(ctx, sqlStr, args...).Scan(&u.ID, &u.Username, &u.FullName, &u.Role, &expiresAt); err != nil {
		return nil, time.Time{}, err
	}
	return &u, expiresAt, nil
}

// DeleteSession removes one session; a row already gone is not an error (logout is idempotent).
func (r *UserRepository) DeleteSession(ctx context.Context, tokenHash []byte) error {
	sqlStr, args, err := psql.Delete("sessions").Where(squirrel.Eq{"token_hash": tokenHash}).ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := r.db.Exec(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions is what AuthService.SweepExpired runs.
func (r *UserRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	sqlStr, args, err := psql.Delete("sessions").Where(squirrel.Lt{"expires_at": now}).ToSql()
	if err != nil {
		return 0, fmt.Errorf("build query: %w", err)
	}
	tag, err := r.db.Exec(ctx, sqlStr, args...)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return tag.RowsAffected(), nil
}
```

## OIDC + JWKS (`oidc-jwks`)

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"{module}/internal/models"
)

var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

// GetUserBySubject returns the active local user of an IdP subject, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetUserBySubject(ctx context.Context, subject string) (*models.User, error) {
	sqlStr, args, err := psql.Select("id", "subject", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"subject": subject, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRow(ctx, sqlStr, args...).Scan(&u.ID, &u.Subject, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByID returns the active user, or pgx.ErrNoRows (it matches sql.ErrNoRows).
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := psql.Select("id", "subject", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil, "status": "active"}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRow(ctx, sqlStr, args...).Scan(&u.ID, &u.Subject, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}
```
