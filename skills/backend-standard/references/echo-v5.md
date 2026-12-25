# Echo v5

Latest patch: check with `go list -m -versions github.com/labstack/echo/v5` (v5.5.0 on 2026-12-25; `go get` takes the newest). Echo's own `go.mod` says Go 1.25 or newer. Never start on v4 and never install Fiber into an Echo module. Echo's website still shows v4 snippets in places: build a sample before you trust it.

Import `github.com/labstack/echo/v5`; built-in middleware is `github.com/labstack/echo/v5/middleware`, imported as `echomw` because our own package is `middleware`. Handlers take `*echo.Context`. Middleware is `func(next echo.HandlerFunc) echo.HandlerFunc` and calls `next(c)`.

Starter files: `assets/common/`, `assets/echo-v5/` and one folder of `assets/response/`. Samples of the sibling skills: their `http-echo` files; copy them as they are. Do not read `fiber-v2.md`, `fiber-v3.md` or an `http-fiber` file.

## Same name, other meaning

These compile and do the wrong thing when code or habits come from Fiber. `<plugin-root>/tools/check-framework.sh <repo>` finds the first three.

| Call | On Echo | What you want |
|---|---|---|
| `c.Get("Authorization")` | a context value: always nil | `c.Request().Header.Get(...)` |
| `c.Set("X-Name", v)` | sets a context value, sends nothing | `c.Response().Header().Set(...)` |
| `c.Bind(&req)` | merges path, then query (GET, DELETE, HEAD), then body into one struct: a body `id` replaces the `:id` of the URL | one source per call, see Binding |
| `c.Path()` | the route pattern `/items/:id` | the URL path is `c.Request().URL.Path` |

`c.Get("user_id")` and `c.Set("user_id", id)` are right: that is how `Auth` passes the user on.

## Binding

| Input | Call | Tag |
|---|---|---|
| Body | `echo.BindBody(c, &req)` | `json` |
| Query | `echo.BindQueryParams(c, &q)` | `query` |
| Path values | `echo.BindPathValues(c, &p)`; one id: `utils.PathID(c.Param("id"), max)` | `param` |
| Header | `c.Request().Header.Get("Name")` | |

```go
var q models.ListUsersQuery
if err := echo.BindQueryParams(c, &q); err != nil {
	return err // 400; ErrorHandler writes a generic text
}
if err := utils.ValidateRequest(h.validate, &q); err != nil {
	return err // 422
}
```

Return a bind error as it is: it carries 400 (malformed), 413 (too large, also for a body without `Content-Length`) or 415 (another media type), and `ErrorHandler` hides its text. An empty body binds nothing and is no error, so the 422 comes from `ValidateRequest`; Fiber answers 400 there.

Echo's own docs use `c.Bind` and `e.Validator`. Both work; this standard does not use them, for the reasons in the table above and in `backend-error-validation`.

## Rules

- Pass `c.Request().Context()` into a service. It is canceled when the client leaves, so a query that takes `ctx` stops. Work that must finish anyway uses `context.WithoutCancel`. To add to it: `c.SetRequest(c.Request().WithContext(ctx))`.
- Do not keep `c` after the handler returns: it is pooled.
- Answer with `c.JSON(status, v)` through the `utils.FlatSuccess*` helpers; an empty answer is `c.NoContent(204)`.
- Return errors; only `utils.ErrorHandler` writes an error body. A project that replaces it must also check `Committed` and clear `Content-Encoding`, `Content-Length` and `Content-Disposition`; Echo leaves that to a custom handler. Never put `err.Error()` of an Echo error in a body: a failed bind quotes the decoder.
- Middleware that needs the status after `next(c)` uses `utils.ResponseStatus(c, err)`: the error handler has not run yet.
- Log with `utils.Logger(ctx)` (zap), never `c.Logger()` or `e.Logger` (slog).
- `c.RealIP()` is the direct peer. Behind a reverse proxy set `app.IPExtractor = echo.ExtractIPFromXFFHeader(echo.TrustIPRange(<proxy range>))`, or every client shares the proxy's address in the login limit. Private and loopback addresses are trusted without naming them.
- Behind a proxy with a public address (Cloudflare, Google Cloud load balancer) also set `app.SchemeExtractor = echo.ExtractSchemeFromHeaders(echo.TrustIPRange(...))` when the app redirects to HTTPS or sends HSTS; otherwise `c.Scheme()` stays `http`.
- Echo has no body limit of its own; the starter mounts `echomw.BodyLimit` from `HTTP_BODY_LIMIT_MB`.
- A group with middleware also answers unknown paths under it, so `/api/v1/nope` without a token is a 401, not a 404.
- Route middleware goes after the handler: `g.POST("/x", h.Create, middleware.RequireRoles("admin"))`.
- Test with `httptest.NewRecorder()` and `app.ServeHTTP(rec, req)`. Calling a handler directly skips the error handler, so the test sees the returned error and no body.

## `Architecture: package`: the HTTP side

The feature package is in `arch-package.md`; this is its handler. One file per feature in `internal/server`.

```go
// internal/server/server.go
// Package server is the HTTP side of every feature: bind, validate, call the feature's service, answer.
package server

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"

	"{module}/internal/booking"
)

// Server holds one service per feature.
type Server struct {
	validate *validator.Validate
	booking  *booking.Service
}

func New(v *validator.Validate, b *booking.Service) *Server {
	return &Server{validate: v, booking: b}
}

// Install mounts every route. A public route is mounted here on app and nowhere else, so this function
// shows at a glance what needs no token.
func (s *Server) Install(app *echo.Echo, auth echo.MiddlewareFunc) {
	api := app.Group("/api/v1", auth)
	s.bookingRoutes(api)
}
```

```go
// internal/server/booking.go
package server

import (
	"math"

	"github.com/labstack/echo/v5"

	"{module}/internal/booking"
	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

func (s *Server) bookingRoutes(g *echo.Group) {
	g.POST("/bookings/:id/cancel", s.cancelBooking)
}

func (s *Server) cancelBooking(c *echo.Context) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	id, err := utils.PathID(c.Param("id"), math.MaxInt32)
	if err != nil {
		return err
	}
	var req booking.CancelRequest
	if err := echo.BindBody(c, &req); err != nil {
		return err // 400 malformed, 413 too large, 415 other media type
	}
	if err := utils.ValidateRequest(s.validate, &req); err != nil {
		return err
	}
	b, err := s.booking.Cancel(c.Request().Context(), userID, id, req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "booking cancelled", "booking", b)
}
```
