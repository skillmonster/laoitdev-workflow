# User repository on MySQL

The repository behind `service.md` on `database/sql`. `0 rows affected` means "no such row" only because the starter's `Connect` sets `ClientFoundRows`. With `Architecture: package` these are the functions of `internal/user/sql.go`.

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"

	"{module}/internal/models"
	"{module}/internal/utils"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Create(ctx context.Context, req *models.CreateUserRequest, passwordHash string) (int, error) {
	query, args, err := squirrel.Insert("users").
		Columns("username", "email", "full_name", "password_hash", "phone_number", "position_id", "department_id", "role", "status").
		Values(req.Username, req.Email, req.FullName, passwordHash, req.PhoneNumber, req.PositionID, req.DepartmentID, req.Role, models.UserStatusActive).ToSql()
	if err != nil {
		return 0, fmt.Errorf("build query: %w", err)
	}
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("new user id: %w", err)
	}
	return int(id), nil
}

func (r *UserRepository) UsernameTaken(ctx context.Context, username string) (bool, error) {
	return r.taken(ctx, squirrel.Eq{"username": username})
}

func (r *UserRepository) EmailTaken(ctx context.Context, email string, exceptID int) (bool, error) {
	return r.taken(ctx, squirrel.And{squirrel.Eq{"email": email}, squirrel.NotEq{"id": exceptID}})
}

// taken asks what the unique index would. It covers deleted rows too, so a deleted user's name stays
// taken; upper and lower case are the same by the collation of the column.
func (r *UserRepository) taken(ctx context.Context, where squirrel.Sqlizer) (bool, error) {
	query, args, err := squirrel.Select("COUNT(id)").From("users").Where(where).ToSql()
	if err != nil {
		return false, fmt.Errorf("build query: %w", err)
	}
	var n int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
		return false, fmt.Errorf("check duplicate: %w", err)
	}
	return n > 0, nil
}

// selectUsers is the FROM, the JOINs and the soft-delete filter that get, list and count share.
func selectUsers(columns ...string) squirrel.SelectBuilder {
	return squirrel.Select(columns...).From("users u").
		Join("positions p ON p.position_id = u.position_id").           // required: value in the model
		LeftJoin("departments d ON d.department_id = u.department_id"). // optional: pointer in the model
		Where(squirrel.Eq{"u.deleted_at": nil})
}

var userColumns = []string{
	"u.id", "u.username", "u.email", "u.full_name", "u.phone_number", "u.role", "u.status", "u.created_at",
	"p.position_id", "p.position_name", "d.department_id", "d.department_name",
}

// scanUser reads one row of userColumns, from a *sql.Row or *sql.Rows. A NULL lands in a pointer.
func scanUser(row interface{ Scan(...any) error }) (models.User, error) {
	var u models.User
	var departmentID *int
	var departmentName *string
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.FullName, &u.PhoneNumber, &u.Role, &u.Status, &u.CreatedAt,
		&u.Position.ID, &u.Position.Name, &departmentID, &departmentName)
	if departmentID != nil && departmentName != nil {
		u.Department = &models.Department{ID: *departmentID, Name: *departmentName}
	}
	return u, err
}

// GetByID returns the user, or an error that matches sql.ErrNoRows.
func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	query, args, err := selectUsers(userColumns...).Where(squirrel.Eq{"u.id": id}).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	u, err := scanUser(r.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetAll(ctx context.Context, f models.UserListFilter) ([]models.User, int, error) {
	where := squirrel.And{}
	if f.Role != "" {
		where = append(where, squirrel.Eq{"u.role": f.Role})
	}
	if f.Status != "" {
		where = append(where, squirrel.Eq{"u.status": f.Status})
	}
	if f.Search != "" {
		like := utils.LikeContains(f.Search)
		where = append(where, squirrel.Or{squirrel.Like{"u.username": like}, squirrel.Like{"u.email": like}, squirrel.Like{"u.full_name": like}})
	}

	query, args, err := selectUsers("COUNT(u.id)").Where(where).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("build count: %w", err)
	}
	var total int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	query, args, err = selectUsers(userColumns...).Where(where).
		OrderBy("u.created_at DESC", "u.id DESC"). // id last: rows with the same time keep their page
		Limit(uint64(f.PageSize)).Offset(uint64((f.Page - 1) * f.PageSize)).ToSql()
	if err != nil {
		return nil, 0, fmt.Errorf("build query: %w", err)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()
	users := make([]models.User, 0, f.PageSize) // [] in the JSON, never null
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("read users: %w", err)
	}
	return users, total, nil
}

func (r *UserRepository) Update(ctx context.Context, id int, req *models.UpdateUserRequest) error {
	return r.execOne(ctx, "update user", squirrel.Update("users").
		Set("full_name", req.FullName).Set("email", req.Email).
		Set("phone_number", req.PhoneNumber). // nil sets NULL
		Set("position_id", req.PositionID).Set("department_id", req.DepartmentID).
		Set("role", req.Role).Set("status", req.Status).
		Where(squirrel.Eq{"id": id, "deleted_at": nil}))
}

// Delete is a soft delete.
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	return r.execOne(ctx, "delete user", squirrel.Update("users").
		Set("deleted_at", squirrel.Expr("now()")).
		Where(squirrel.Eq{"id": id, "deleted_at": nil}))
}

// execOne runs a statement that must hit a row; no row is sql.ErrNoRows.
func (r *UserRepository) execOne(ctx context.Context, what string, stmt squirrel.Sqlizer) error {
	query, args, err := stmt.ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	} else if n == 0 {
		return fmt.Errorf("%s: %w", what, sql.ErrNoRows)
	}
	return nil
}
```
