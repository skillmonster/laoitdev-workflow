# Shared auth code on Fiber v3

Every model uses this file. Then read `<model>.md` in this folder. On Fiber v2 apply the table of `backend-standard` `references/fiber-v2.md`.

## Context helpers, role gate, login limiter

The OIDC model has no login, so it skips `login_limit.go`.

```go
// internal/utils/auth_context.go
package utils

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
)

var errNoRole = errors.New("role not found in context")

// GetRole reads the role set by the auth middleware (same shape as GetUserIDAsInt).
func GetRole(c fiber.Ctx) (string, error) {
	role, ok := c.Locals("role").(string)
	if !ok || role == "" {
		Logger(c.Context()).Warn("role missing or wrong type in context")
		return "", errNoRole
	}
	return role, nil
}

// BearerToken returns the token of an `Authorization: Bearer <token>` header, or false.
func BearerToken(c fiber.Ctx) (string, bool) {
	scheme, token, found := strings.Cut(c.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "bearer") || token == "" {
		return "", false
	}
	return token, true
}
```

```go
// internal/middleware/roles.go
package middleware

import (
	"github.com/gofiber/fiber/v3"

	apperr "{module}/internal/errors"
)

// RequireRoles lets the request through when the role Auth set is listed. Mount it after Auth.
// No role in the context and an empty list both fail closed (403).
func RequireRoles(roles ...string) fiber.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok || !allowed[role] {
			return apperr.Forbidden("you do not have permission to do this")
		}
		return c.Next()
	}
}
```

```go
// internal/middleware/login_limit.go
package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	apperr "{module}/internal/errors"
)

// Login limit: the numbers live here and nowhere else.
const (
	LoginMaxAttempts = 10
	LoginWindow      = time.Minute
)

// LoginLimiter allows LoginMaxAttempts per LoginWindow per client IP on the login route, counted in
// this process only (per instance). Behind a reverse proxy, set the trusted-proxy options of
// fiber.Config so c.IP() is the client, or every client shares one counter.
func LoginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        LoginMaxAttempts,
		Expiration: LoginWindow,
		LimitReached: func(c fiber.Ctx) error {
			return apperr.TooManyRequests("too many login attempts, try again later")
		},
	})
}
```

## Routes

`main` builds `authH` and `auth` as "Wiring" in the model's file shows, and calls `Register`.

```go
// internal/routes.go
package internal

import (
	"github.com/gofiber/fiber/v3"

	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/models"
)

// Register mounts every route. Order: public routes first, then Auth, then the protected routes,
// so a route added below Auth needs a token (fail closed).
func Register(app *fiber.App, authH *handlers.AuthHandler, auth fiber.Handler) {
	authH.RegisterPublic(app.Group("/api/v1")) // not in the OIDC model

	api := app.Group("/api/v1", auth)
	authH.Register(api)
	// feature routes mount on api; admin-only ones on a gated group:
	admin := api.Group("/admin", middleware.RequireRoles(models.RoleAdmin))
	_ = admin
}
```

## Test server

The model's test file calls `newServer`; it is the only part of the tests that knows the framework.

```go
// internal/handlers/auth_server_test.go
package handlers_test

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// sendFunc runs one request through the whole app: middleware, routes and error handler.
type sendFunc func(*http.Request) (*http.Response, error)

// newServer builds the app the way main does. public is nil in the OIDC model.
func newServer(gate fiber.Handler, public, protected func(fiber.Router)) sendFunc {
	app := fiber.New(fiber.Config{ErrorHandler: utils.ErrorHandler})
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(zap.NewNop()))
	app.Use(middleware.Recover())
	if public != nil {
		public(app.Group("/api/v1"))
	}
	api := app.Group("/api/v1", gate)
	protected(api)
	api.Get("/admin/ping", middleware.RequireRoles(models.RoleAdmin), func(c fiber.Ctx) error {
		id, err := utils.GetUserIDAsInt(c)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"id": id})
	})
	return func(req *http.Request) (*http.Response, error) {
		return app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second}) // bcrypt can pass the 1 s default
	}
}
```
