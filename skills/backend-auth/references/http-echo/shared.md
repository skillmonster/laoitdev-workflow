# Shared auth code on Echo v5

Every model uses this file. Then read `<model>.md` in this folder. Never copy a listing from `http-fiber/`: `c.Get` and `c.Set` are headers there and context values here.

## Context helpers, role gate, login limiter

The OIDC model has no login, so it skips `login_limit.go`.

```go
// internal/utils/auth_context.go
package utils

import (
	"errors"
	"strings"

	"github.com/labstack/echo/v5"
)

var errNoRole = errors.New("role not found in context")

// GetRole reads the role set by the auth middleware (same shape as GetUserIDAsInt).
func GetRole(c *echo.Context) (string, error) {
	role, ok := c.Get("role").(string)
	if !ok || role == "" {
		Logger(c.Request().Context()).Warn("role missing or wrong type in context")
		return "", errNoRole
	}
	return role, nil
}

// BearerToken returns the token of an `Authorization: Bearer <token>` header, or false.
func BearerToken(c *echo.Context) (string, bool) {
	scheme, token, found := strings.Cut(c.Request().Header.Get("Authorization"), " ")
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
	"github.com/labstack/echo/v5"

	apperr "{module}/internal/errors"
)

// RequireRoles lets the request through when the role Auth set is listed. Mount it after Auth.
// No role in the context and an empty list both fail closed (403).
func RequireRoles(roles ...string) echo.MiddlewareFunc {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			role, ok := c.Get("role").(string)
			if !ok || !allowed[role] {
				return apperr.Forbidden("you do not have permission to do this")
			}
			return next(c)
		}
	}
}
```

```go
// internal/middleware/login_limit.go
package middleware

import (
	"time"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"

	apperr "{module}/internal/errors"
)

// Login limit: the numbers live here and nowhere else.
const (
	LoginMaxAttempts = 10
	LoginWindow      = time.Minute
)

// LoginLimiter allows a burst of LoginMaxAttempts per client IP on the login route, refilled evenly
// over LoginWindow (a token bucket, not a fixed window), counted in this process only (per instance).
// Behind a reverse proxy set echo.Echo.IPExtractor so c.RealIP() is the client, or every client
// shares one counter.
func LoginLimiter() echo.MiddlewareFunc {
	return echomw.RateLimiterWithConfig(echomw.RateLimiterConfig{
		Store: echomw.NewRateLimiterMemoryStoreWithConfig(echomw.RateLimiterMemoryStoreConfig{
			Rate:      LoginMaxAttempts / LoginWindow.Seconds(),
			Burst:     LoginMaxAttempts,
			ExpiresIn: LoginWindow,
		}),
		IdentifierExtractor: func(c *echo.Context) (string, error) { return c.RealIP(), nil },
		DenyHandler: func(*echo.Context, string, error) error {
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
	"github.com/labstack/echo/v5"

	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/models"
)

// Register mounts every route. Order: public routes first, then Auth, then the protected routes,
// so a route added below Auth needs a token (fail closed).
func Register(app *echo.Echo, authH *handlers.AuthHandler, auth echo.MiddlewareFunc) {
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
	"net/http/httptest"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// sendFunc runs one request through the whole app: middleware, routes and error handler.
type sendFunc func(*http.Request) (*http.Response, error)

// newServer builds the app the way main does. public is nil in the OIDC model.
func newServer(gate echo.MiddlewareFunc, public, protected func(*echo.Group)) sendFunc {
	app := echo.New()
	app.HTTPErrorHandler = utils.ErrorHandler
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(zap.NewNop()))
	app.Use(middleware.Recover())
	if public != nil {
		public(app.Group("/api/v1"))
	}
	api := app.Group("/api/v1", gate)
	protected(api)
	api.GET("/admin/ping", func(c *echo.Context) error {
		id, err := utils.GetUserIDAsInt(c)
		if err != nil {
			return err
		}
		return c.JSON(http.StatusOK, map[string]any{"id": id})
	}, middleware.RequireRoles(models.RoleAdmin))
	return func(req *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		return rec.Result(), nil
	}
}
```
