# session token on Fiber v3: middleware and handler

Read after `../session-db.md` (the model) and `shared.md` in this folder. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`.

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"context"
	"strconv"

	"github.com/gofiber/fiber/v3"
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
// (int) and `role` are on c.Locals and the request logger carries actor_id. The request line logs
// a rejection, so Auth does not.
func Auth(verifier TokenVerifier) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, ok := utils.BearerToken(c)
		if !ok {
			return apperr.Unauthorized("authentication required")
		}
		user, err := verifier.Authenticate(c.Context(), token)
		if err != nil {
			return err
		}
		c.Locals("user_id", user.ID)
		c.Locals("role", user.Role)
		ctx := c.Context()
		c.SetContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(user.ID)))))
		return c.Next()
	}
}
```

## Handler

```go
// internal/handlers/auth_handler.go
package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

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
func (h *AuthHandler) RegisterPublic(r fiber.Router) {
	r.Post("/auth/login", middleware.LoginLimiter(), h.Login)
}

// Register mounts the routes behind Auth.
func (h *AuthHandler) Register(r fiber.Router) {
	r.Get("/auth/profile", h.Profile)
	r.Post("/auth/logout", h.Logout)
}

func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.NewBusinessError("invalid request body")
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return utils.HandleError(c, err)
	}
	res, err := h.service.Login(c.Context(), &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "login successful", "session", res)
}

// Logout ends the session of the token that passed Auth.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	token, _ := utils.BearerToken(c) // Auth already accepted it
	if err := h.service.Logout(c.Context(), token); err != nil {
		return utils.HandleError(c, err)
	}
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (h *AuthHandler) Profile(c fiber.Ctx) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	user, err := h.service.Profile(c.Context(), userID)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "profile loaded", "user", user)
}
```
