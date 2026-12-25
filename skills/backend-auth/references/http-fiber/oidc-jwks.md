# OIDC + JWKS on Fiber v3: middleware and handler

Read after `../oidc-jwks.md` (the model) and `shared.md` in this folder. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`.

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// UserLookup maps the IdP's subject to a local user (repository.UserRepository). sql.ErrNoRows
// means the person signed in at the IdP but has no account here.
type UserLookup interface {
	GetUserBySubject(ctx context.Context, subject string) (*models.User, error)
}

// Auth verifies the IdP's bearer token and loads the local user (replaces the starter stub, same
// contract): on success `user_id` (int) and `role` are on c.Locals and the request logger carries
// actor_id. A bad token is 401; a valid token with no local account is 403 (fail closed).
func Auth(verifier *utils.OIDCVerifier, users UserLookup) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, ok := utils.BearerToken(c)
		if !ok {
			return apperr.Unauthorized("authentication required")
		}
		subject, err := verifier.Verify(token)
		if err != nil {
			return apperr.Unauthorized("authentication required")
		}
		ctx := c.Context()
		user, err := users.GetUserBySubject(ctx, subject)
		if errors.Is(err, sql.ErrNoRows) {
			return apperr.Forbidden("no account for this login")
		}
		if err != nil {
			utils.Logger(ctx).Error("failed to load user by subject", zap.String("event", "auth.verify"), utils.ErrField(err))
			return apperr.NewInternalError("authentication failed")
		}
		c.Locals("user_id", user.ID)
		c.Locals("role", user.Role)
		c.SetContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(user.ID)))))
		return c.Next()
	}
}
```

## Handler (profile only)

```go
// internal/handlers/auth_handler.go
package handlers

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// ProfileReader is the slice of the repository this handler needs.
type ProfileReader interface {
	GetUserByID(ctx context.Context, id int) (*models.User, error)
}

// AuthHandler has no login: the SPA signs in at the IdP and sends its token. Logout is the SPA's
// too (drop the token; the IdP's end-session endpoint if the project wants single logout).
type AuthHandler struct {
	users ProfileReader
}

func NewAuthHandler(users ProfileReader) *AuthHandler { return &AuthHandler{users: users} }

// Register mounts the routes behind Auth.
func (h *AuthHandler) Register(r fiber.Router) {
	r.Get("/auth/profile", h.Profile)
}

// Profile returns the local user row (role included) for the signed-in subject.
func (h *AuthHandler) Profile(c fiber.Ctx) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	ctx := c.Context()
	user, err := h.users.GetUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return apperr.Unauthorized("authentication required")
	}
	if err != nil {
		utils.Logger(ctx).Error("failed to load profile", zap.String("event", "auth.profile"), zap.Int("user_id", userID), utils.ErrField(err))
		return apperr.NewInternalError("failed to load profile")
	}
	return utils.FlatSuccessObject(c, "profile loaded", "user", user)
}
```
