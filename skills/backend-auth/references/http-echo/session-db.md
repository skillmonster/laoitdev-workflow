# session token on Echo v5: middleware and handler

Read after `../session-db.md` (the model) and `shared.md` in this folder. Never copy a listing from `http-fiber/`.

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"context"
	"strconv"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// TokenVerifier resolves a bearer token to its user (service.AuthService; a fake in tests). An
// unknown or expired token is a typed 401; a database failure a typed 500 (already logged).
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) (*models.User, error)
}

// Auth requires a live session (replaces the starter stub, same contract): on success `user_id`
// (int) and `role` are on the context (c.Set) and the request logger carries actor_id. The request line logs
// a rejection, so Auth does not.
func Auth(verifier TokenVerifier) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token, ok := utils.BearerToken(c)
			if !ok {
				return apperr.Unauthorized("authentication required")
			}
			user, err := verifier.Authenticate(c.Request().Context(), token)
			if err != nil {
				return err
			}
			c.Set("user_id", user.ID)
			c.Set("role", user.Role)
			ctx := c.Request().Context()
			c.SetRequest(c.Request().WithContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(user.ID))))))
			return next(c)
		}
	}
}
```

## Handler

```go
// internal/handlers/auth_handler.go
package handlers

import (
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"

	apperr "{module}/internal/errors"
	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/service"
	"{module}/internal/utils"
)

type AuthHandler struct {
	service  *service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(s *service.AuthService, v *validator.Validate) *AuthHandler {
	return &AuthHandler{service: s, validate: v}
}

// RegisterPublic mounts the routes that need no token: login, behind the login limiter.
func (h *AuthHandler) RegisterPublic(g *echo.Group) {
	g.POST("/auth/login", h.Login, middleware.LoginLimiter())
}

// Register mounts the routes behind Auth.
func (h *AuthHandler) Register(g *echo.Group) {
	g.GET("/auth/profile", h.Profile)
	g.POST("/auth/logout", h.Logout)
}

func (h *AuthHandler) Login(c *echo.Context) error {
	var req models.LoginRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err // 400 malformed, 413 too large, 415 other media type
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return utils.HandleError(c, err)
	}
	res, err := h.service.Login(c.Request().Context(), &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "login successful", "session", res)
}

// Logout ends the session of the token that passed Auth.
func (h *AuthHandler) Logout(c *echo.Context) error {
	token, _ := utils.BearerToken(c) // Auth already accepted it
	if err := h.service.Logout(c.Request().Context(), token); err != nil {
		return utils.HandleError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]any{"message": "logged out"})
}

func (h *AuthHandler) Profile(c *echo.Context) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	user, err := h.service.Profile(c.Request().Context(), userID)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "profile loaded", "user", user)
}
```
