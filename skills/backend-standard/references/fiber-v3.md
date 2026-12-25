# Fiber v3

Latest patch on this major: check with `go list -m -versions github.com/gofiber/fiber/v3` (v3.8.0 on 2026-12-25; `go get` takes the newest). Fiber's own `go.mod` says `go 1.26.0`, so this major needs Go 1.26 or newer. A module that already requires v3 stays on v3 and keeps the `go` line it already has. Do not install v2 or Echo into it, and do not bump a v2 module to v3 as a side effect of a task.

Import `github.com/gofiber/fiber/v3`. `fiber.Ctx` is an interface: handlers and helpers take `fiber.Ctx`, never `*fiber.Ctx`. Built-in middleware is `github.com/gofiber/fiber/v3/middleware/...`.

Starter files: `assets/common/`, `assets/fiber-v3/` and one folder of `assets/response/`. Samples of the sibling skills: their `http-fiber` files are written for this major; copy them as they are. Do not read `fiber-v2.md`, `echo-v5.md` or an `http-echo` file.

Docs: [What's new in v3](https://docs.gofiber.io/next/whats_new/).

## Binding

| Input | Call | Tag |
|---|---|---|
| Body | `c.Bind().Body(&req)` | `json` |
| Query | `c.Bind().Query(&q)` | `query` |
| Path values | `c.Bind().URI(&p)`; one id: `utils.PathID(c.Params("id"), max)` | `uri` |
| Cookie | `c.Bind().Cookie(&ck)` | `cookie` |
| Header | `c.Get("Name")` | |

```go
var q models.ListUsersQuery
if err := c.Bind().Query(&q); err != nil {
	return apperr.NewBusinessError("invalid query") // 400
}
if err := utils.ValidateRequest(h.validate, &q); err != nil {
	return err // 422
}
```

`fiber.Query[int](c, key, def)` and `fiber.Params[int]` fall back to the default on a value that does not parse, which hides a bad request: use a DTO, `utils.ParsePagination` or `utils.PathID`.

## Rules

- Pass `c.Context()` into a service. `fiber.Ctx` itself implements `context.Context`, but the value is pooled and never canceled: do not pass `c`, and do not keep it after the handler returns.
- A string from `c.Get`, `c.Params` or `c.Query` points into memory that the next request reuses. Clone it (`strings.Clone`) when it outlives the handler (a goroutine, a cache, a metric label).
- Behind a reverse proxy set the trusted-proxy options of `fiber.Config`, or `c.IP()` is the proxy.
- `BodyLimit` comes from `HTTP_BODY_LIMIT_MB` (4 in the starter, also Fiber's default). A larger body is a 413 with its own request line.

## `Architecture: package`: the HTTP side

The feature package is in `arch-package.md`; this is its handler. One file per feature in `internal/server`.

```go
// internal/server/server.go
// Package server is the HTTP side of every feature: bind, validate, call the feature's service, answer.
package server

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"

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
func (s *Server) Install(app *fiber.App, auth fiber.Handler) {
	api := app.Group("/api/v1", auth)
	s.bookingRoutes(api)
}
```

```go
// internal/server/booking.go
package server

import (
	"math"

	"github.com/gofiber/fiber/v3"

	"{module}/internal/booking"
	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

func (s *Server) bookingRoutes(r fiber.Router) {
	r.Post("/bookings/:id/cancel", s.cancelBooking)
}

func (s *Server) cancelBooking(c fiber.Ctx) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	id, err := utils.PathID(c.Params("id"), math.MaxInt32)
	if err != nil {
		return err
	}
	var req booking.CancelRequest
	if err := c.Bind().Body(&req); err != nil {
		return apperr.NewBusinessError("invalid request body")
	}
	if err := utils.ValidateRequest(s.validate, &req); err != nil {
		return err
	}
	b, err := s.booking.Cancel(c.Context(), userID, id, req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "booking cancelled", "booking", b)
}
```
