# HS256 JWT on Echo v5: middleware and handler

Read after `../jwt-hs256.md` (the model) and `shared.md` in this folder. Never copy a listing from `http-fiber/`.

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"strconv"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// Auth verifies the bearer JWT (replaces the starter stub, same contract): on success `user_id`
// (int) and `role` are on the context (c.Set) and the request logger carries actor_id. A rejection is one
// typed 401 with one text; the request line logs it, so Auth does not.
func Auth(secret string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token, ok := utils.BearerToken(c)
			if !ok {
				return apperr.Unauthorized("authentication required")
			}
			userID, claims, err := utils.ValidateToken(token, secret)
			if err != nil {
				return apperr.Unauthorized("authentication required")
			}
			c.Set("user_id", userID)
			c.Set("role", claims.Role)
			ctx := c.Request().Context()
			c.SetRequest(c.Request().WithContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(userID))))))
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
