# User handlers on Fiber v3

All five handlers of the recipes in this folder, in one file. Models and service are in `service.md`, the repository in `mysql.md` or `postgres.md`; they are the same on every framework. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`. With `Architecture: package`, this file is `internal/server/user.go` (`backend-standard` `references/arch-package.md`).

```go
// internal/handlers/user_handler.go
package handlers

import (
	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/service"
	"{module}/internal/utils"
)

type UserHandler struct {
	service  *service.UserService
	validate *validator.Validate
}

func NewUserHandler(s *service.UserService, v *validator.Validate) *UserHandler {
	return &UserHandler{service: s, validate: v}
}

// Register mounts the routes on the protected group.
func (h *UserHandler) Register(r fiber.Router) {
	r.Post("/users", h.CreateUser)
	r.Get("/users", h.ListUsers)
	r.Get("/users/:id", h.GetUser)
	r.Put("/users/:id", h.UpdateUser)
	r.Delete("/users/:id", h.DeleteUser)
}

func (h *UserHandler) CreateUser(c fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.NewBusinessError("invalid request body") // 400: malformed JSON, written by ErrorHandler
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return err // 422; the request line logs it
	}
	user, err := h.service.Create(c.Context(), &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessCreated(c, "User created successfully", "user", user) // the entity's own name as key
}

func (h *UserHandler) GetUser(c fiber.Ctx) error {
	id, err := utils.PathID(c.Params("id"), math.MaxInt32)
	if err != nil {
		return err // 422 on field id
	}
	user, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "User retrieved successfully", "user", user)
}

func (h *UserHandler) ListUsers(c fiber.Ctx) error {
	page, pageSize, err := utils.ParsePagination(c)
	if err != nil {
		return err // 422 for a page or page_size that is not a number or out of range
	}
	var f models.UserListFilter
	if err := c.Bind().Query(&f); err != nil {
		return apperr.NewBusinessError("invalid query") // 400
	}
	if err := utils.ValidateRequest(h.validate, &f); err != nil {
		return err // 422: an unknown role or status is refused, not an empty list
	}
	f.Page, f.PageSize = page, pageSize
	users, total, err := h.service.List(c.Context(), f)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccess(c, "Users retrieved successfully", "users", users, utils.NewPageMeta(total, page, pageSize))
}

func (h *UserHandler) UpdateUser(c fiber.Ctx) error {
	id, err := utils.PathID(c.Params("id"), math.MaxInt32) // the URL decides the row, never the body
	if err != nil {
		return err
	}
	var req models.UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.NewBusinessError("invalid request body")
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return err
	}
	user, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "User updated successfully", "user", user)
}

func (h *UserHandler) DeleteUser(c fiber.Ctx) error {
	id, err := utils.PathID(c.Params("id"), math.MaxInt32)
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Context(), id); err != nil {
		return utils.HandleError(c, err)
	}
	return c.JSON(fiber.Map{"message": "User deleted successfully"}) // no data field
}
```

## Idempotency-Key

```go
key := c.Get("Idempotency-Key")
if len(key) < 8 || len(key) > 128 {
	return apperr.NewBusinessError("Idempotency-Key header is required (8-128 characters)")
}
```
