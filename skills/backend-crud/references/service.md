# User: models and service

The model and all five service methods, the same on every engine and every framework. The repository is in `mysql.md` or `postgres.md`, the handlers in `http-fiber.md` or `http-echo.md`: read one of each. Copy only the operations the task asks for. JSON names follow `conventions:`; these samples use snake_case like `backend-auth`.

```go
// internal/models/user.go
package models

import "time"

const (
	UserStatusActive   = "active"
	UserStatusInactive = "inactive"
)

type Position struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Department struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// User nests its relations: a required one is a value (INNER JOIN), an optional one a pointer (LEFT JOIN).
type User struct {
	ID          int         `json:"id" db:"id"`
	Username    string      `json:"username" db:"username"`
	Email       string      `json:"email" db:"email"`
	FullName    string      `json:"full_name" db:"full_name"`
	PhoneNumber *string     `json:"phone_number" db:"phone_number"`
	Position    Position    `json:"position"`
	Department  *Department `json:"department"`
	Role        string      `json:"role" db:"role"`
	Status      string      `json:"status" db:"status"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
}

type CreateUserRequest struct {
	Username     string  `json:"username" validate:"required,min=3,max=50"`
	Email        string  `json:"email" validate:"required,email,max=255"`
	FullName     string  `json:"full_name" validate:"required,min=2,max=100"`
	Password     string  `json:"password" validate:"required,min=8,maxbytes=72"`
	PhoneNumber  *string `json:"phone_number" validate:"omitempty,min=8,max=20"`
	PositionID   int     `json:"position_id" validate:"required,min=1"`
	DepartmentID *int    `json:"department_id" validate:"omitempty,min=1"`
	Role         string  `json:"role" validate:"required,oneof=admin user"`
}

type UpdateUserRequest struct { // no id: it comes from the URL
	Email        string  `json:"email" validate:"required,email,max=255"`
	FullName     string  `json:"full_name" validate:"required,min=2,max=100"`
	PhoneNumber  *string `json:"phone_number" validate:"omitempty,min=8,max=20"` // null clears it
	PositionID   int     `json:"position_id" validate:"required,min=1"`
	DepartmentID *int    `json:"department_id" validate:"omitempty,min=1"`
	Role         string  `json:"role" validate:"required,oneof=admin user"`
	Status       string  `json:"status" validate:"required,oneof=active inactive"`
}

// UserListFilter is bound from the query and validated like a body. The handler sets Page and PageSize
// from ParsePagination.
type UserListFilter struct {
	Page     int    `query:"-"`
	PageSize int    `query:"-"`
	Role     string `query:"role" validate:"omitempty,oneof=admin user"`
	Status   string `query:"status" validate:"omitempty,oneof=active inactive"`
	Search   string `query:"search" validate:"omitempty,max=100"`
}
```

```go
// internal/service/user_service.go
package service

import (
	"context"
	"database/sql"
	"errors"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// UserRepository is what UserService needs; the tests use a fake. A row that does not exist, or is
// deleted, is an error that matches sql.ErrNoRows.
type UserRepository interface {
	Create(ctx context.Context, req *models.CreateUserRequest, passwordHash string) (int, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
	GetAll(ctx context.Context, f models.UserListFilter) ([]models.User, int, error)
	Update(ctx context.Context, id int, req *models.UpdateUserRequest) error
	Delete(ctx context.Context, id int) error
	UsernameTaken(ctx context.Context, username string) (bool, error)
	EmailTaken(ctx context.Context, email string, exceptID int) (bool, error) // exceptID 0: nobody
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService { return &UserService{repo: repo} }

func (s *UserService) Create(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
	const event = "user.create"
	if taken, err := s.repo.UsernameTaken(ctx, req.Username); err != nil {
		return nil, s.fail(ctx, event, "check_username", err)
	} else if taken {
		return nil, apperr.EntityExists("user", "username") // 409
	}
	if taken, err := s.repo.EmailTaken(ctx, req.Email, 0); err != nil {
		return nil, s.fail(ctx, event, "check_email", err)
	} else if taken {
		return nil, apperr.EntityExists("user", "email")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, s.fail(ctx, event, "hash", err)
	}
	id, err := s.repo.Create(ctx, req, string(hash))
	if err != nil {
		return nil, s.fail(ctx, event, "insert", err)
	}
	return s.load(ctx, event, id) // the stored row, with its defaults and relations
}

func (s *UserService) GetByID(ctx context.Context, id int) (*models.User, error) {
	return s.load(ctx, "user.get", id)
}

// List returns the page and the total. No match is an empty list, not an error.
func (s *UserService) List(ctx context.Context, f models.UserListFilter) ([]models.User, int, error) {
	users, total, err := s.repo.GetAll(ctx, f)
	if err != nil {
		return nil, 0, s.fail(ctx, "user.list", "query", err)
	}
	return users, total, nil
}

func (s *UserService) Update(ctx context.Context, id int, req *models.UpdateUserRequest) (*models.User, error) {
	const event = "user.update"
	if _, err := s.load(ctx, event, id); err != nil { // 404 before any 409
		return nil, err
	}
	if taken, err := s.repo.EmailTaken(ctx, req.Email, id); err != nil {
		return nil, s.fail(ctx, event, "check_email", err, utils.IDField("user_id", id))
	} else if taken {
		return nil, apperr.EntityExists("user", "email")
	}
	if err := s.repo.Update(ctx, id, req); err != nil {
		return nil, s.notFoundOr(ctx, event, "update", id, err)
	}
	return s.load(ctx, event, id)
}

// Delete is a soft delete that nothing blocks. When something must block it (open orders, for example), see
// "Check, then write" in references/squirrel-recipes.md of backend-standard: a check before this call is not enough.
func (s *UserService) Delete(ctx context.Context, id int) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return s.notFoundOr(ctx, "user.delete", "delete", id, err)
	}
	utils.Logger(ctx).Info("user deleted", zap.String("event", "user.delete"), utils.IDField("user_id", id)) // audit
	return nil
}

func (s *UserService) load(ctx context.Context, event string, id int) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.notFoundOr(ctx, event, "load", id, err)
	}
	return user, nil
}

// notFoundOr is a 404 for a missing row (the request line logs it) and a logged 500 for the rest.
func (s *UserService) notFoundOr(ctx context.Context, event, step string, id int, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.EntityNotFound("user", id)
	}
	return s.fail(ctx, event, step, err, utils.IDField("user_id", id))
}

// fail logs an unexpected error once, with its detail, and returns the text a client may see.
func (s *UserService) fail(ctx context.Context, event, step string, err error, fields ...zap.Field) error {
	fields = append(fields, zap.String("event", event), zap.String("step", step), utils.ErrField(err))
	utils.Logger(ctx).Error("user operation failed", fields...)
	return apperr.NewInternalError("the user could not be processed")
}
```

Two requests at the same moment can both pass the duplicate checks; the unique index then refuses the second one, which this service answers with a 500. Where that is likely, map the driver's duplicate error in the repository (`backend-mysql`, `backend-postgres`: "Mapping errors") to a 409.
