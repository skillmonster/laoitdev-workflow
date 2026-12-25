# User handlers on Echo v5

All five handlers of the recipes in this folder, in one file. Models and service are in `service.md`, the repository in `mysql.md` or `postgres.md`; they are the same on every framework. Never copy a listing from `http-fiber.md`. With `Architecture: package`, this file is `internal/server/user.go` (`backend-standard` `references/arch-package.md`).

```go
// internal/handlers/user_handler.go
package handlers

import (
	"math"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"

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
func (h *UserHandler) Register(g *echo.Group) {
	g.POST("/users", h.CreateUser)
	g.GET("/users", h.ListUsers)
	g.GET("/users/:id", h.GetUser)
	g.PUT("/users/:id", h.UpdateUser)
	g.DELETE("/users/:id", h.DeleteUser)
}

func (h *UserHandler) CreateUser(c *echo.Context) error {
	var req models.CreateUserRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err // 400 malformed, 413 too large, 415 other media type
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return err // 422; the request line logs it
	}
	user, err := h.service.Create(c.Request().Context(), &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessCreated(c, "User created successfully", "user", user) // the entity's own name as key
}

func (h *UserHandler) GetUser(c *echo.Context) error {
	id, err := utils.PathID(c.Param("id"), math.MaxInt32)
	if err != nil {
		return err // 422 on field id
	}
	user, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "User retrieved successfully", "user", user)
}

func (h *UserHandler) ListUsers(c *echo.Context) error {
	page, pageSize, err := utils.ParsePagination(c)
	if err != nil {
		return err // 422 for a page or page_size that is not a number or out of range
	}
	var f models.UserListFilter
	if err := echo.BindQueryParams(c, &f); err != nil {
		return err // 400
	}
	if err := utils.ValidateRequest(h.validate, &f); err != nil {
		return err // 422: an unknown role or status is refused, not an empty list
	}
	f.Page, f.PageSize = page, pageSize
	users, total, err := h.service.List(c.Request().Context(), f)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccess(c, "Users retrieved successfully", "users", users, utils.NewPageMeta(total, page, pageSize))
}

func (h *UserHandler) UpdateUser(c *echo.Context) error {
	id, err := utils.PathID(c.Param("id"), math.MaxInt32) // the URL decides the row, never the body
	if err != nil {
		return err
	}
	var req models.UpdateUserRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err // 400 malformed, 413 too large, 415 other media type
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return err
	}
	user, err := h.service.Update(c.Request().Context(), id, &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "User updated successfully", "user", user)
}

func (h *UserHandler) DeleteUser(c *echo.Context) error {
	id, err := utils.PathID(c.Param("id"), math.MaxInt32)
	if err != nil {
		return err
	}
	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		return utils.HandleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{"message": "User deleted successfully"}) // no data field
}
```

## Idempotency-Key

```go
key := c.Request().Header.Get("Idempotency-Key") // c.Get is a context value on Echo: always nil here
if len(key) < 8 || len(key) > 128 {
	return apperr.NewBusinessError("Idempotency-Key header is required (8-128 characters)")
}
```
