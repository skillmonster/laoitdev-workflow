# HS256 JWT on Fiber v3: middleware and handler

Read after `../jwt-hs256.md` (the model) and `shared.md` in this folder. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`.

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// Auth verifies the bearer JWT (replaces the starter stub, same contract): on success `user_id`
// (int) and `role` are on c.Locals and the request logger carries actor_id. A rejection is one
// typed 401 with one text; the request line logs it, so Auth does not.
func Auth(secret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, ok := utils.BearerToken(c)
		if !ok {
			return apperr.Unauthorized("authentication required")
		}
		userID, claims, err := utils.ValidateToken(token, secret)
		if err != nil {
			return apperr.Unauthorized("authentication required")
		}
		c.Locals("user_id", userID)
		c.Locals("role", claims.Role)
		ctx := c.Context()
		c.SetContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(userID)))))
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
