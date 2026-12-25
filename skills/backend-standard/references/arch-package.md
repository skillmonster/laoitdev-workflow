# Architecture: package

One Go package per business subject. Everything about a booking (its types, its rules, its SQL) sits in `internal/booking`; the HTTP side of all subjects sits in `internal/server`. Read this file when `SKILL.md` ("Architecture router") selects `package`; do not read `arch-clean.md`.

```
{module}/
  cmd/api/main.go            composition root only
  internal/
    booking/                 one package per subject, named for it: booking, customer, invoice
      booking.go             types, constants, and the rules as methods of the types
      service.go             Service: use cases, transactions, permission by owner
      sql.go                 every query, as unexported functions
      booking_test.go
    server/                  the only package that knows the web framework, with middleware/ and utils/
      server.go              Server, Install (public routes, then the protected group)
      booking.go             handlers and routes of one subject
    config/ database/ errors/ middleware/ utils/     the starter, the same as in clean
                             (with `Response: coded` every code is in errors/codes*.go, not in the subject)
  migrations/
```

## Rules

1. **The type owns its rules.** "May this booking be cancelled?" is `(*Booking).Cancel`, a method with no I/O that returns a typed error. The service loads, calls it, saves. That is what the unit tests cover.
2. **SQL only in `sql.go`**, in unexported functions that take a `querier` as an argument, so the same function runs on the pool or in a transaction. Built with Squirrel, no logger, errors wrapped with `%w`. A service method holds no query.
3. **The service opens the transaction**, because it knows which steps belong together. Anything that cannot roll back (an email, a call to another API) happens after the commit, or is written as a row in the same transaction and sent by a worker.
4. **A subject package never imports `server`, `middleware` or the web framework.** It returns data and typed errors.
5. **Imports between subjects go one way.** `invoice` may use `*booking.Service`; then `booking` never imports `invoice`. It calls the other package's exported methods and never writes its tables. One read is allowed: a `JOIN` in a SELECT that only brings a column to show (the borrower's name in a list of loans), so a list needs no query per row. A rule or a permission of the other subject is never decided from such a column. When both need each other, the package that needs less declares a small interface for what it uses (`type notifier interface{ ... }`) and `main` passes the implementation.
6. **Export little.** The type, the request types, `Service`, `NewService`. Everything else starts lower case.
7. **No `models`, `common` or `helpers` package.** A type lives with its subject. Shared plumbing stays in `utils` (`SKILL.md`, "Shared helpers").
8. **Split a file, not a package.** Above about 400 lines (our own line; Go sets none) split by what it is about: `booking.go` and `payment.go`, not `get.go` and `create.go`. A new package only when a part has its own types and its own callers.

## One audience or two

An audience is a group of people with its own login or token.

- **One audience** (also when that one is staff only): no prefix anywhere. `Service`, `server/booking.go`, `Server`. Different roles behind the same login are still one audience: one `Service`, and a role check (`middleware.RequireRoles`).
- **Two audiences** (customers and staff with separate logins, or clearly different endpoints and rules):
  - `server/server.go` and `server/booking.go` for customers; `server/admin.go` (`AdminServer`, its own `Install` and auth) and `server/admin_booking.go` for staff.
  - In the subject package, `service.go` (`Service`) for customers and `admin.go` (`AdminService`) for staff, only when both use that subject. A subject used by staff alone keeps the plain name `Service`.
  - The types and `sql.go` are shared. The customer's `Service` always passes the owner's id into the query.

Never add the prefix for an audience that does not exist yet.

## Example

Cancel a booking: the owner only, not after it started, and the seat is given back in the same transaction. `service.go` and `sql.go` below are MySQL; on Postgres take them from `backend-postgres` `references/arch-package.md`.

```go
// internal/booking/booking.go
// Package booking is everything about a customer's booking.
package booking

import (
	"time"

	apperr "{module}/internal/errors"
)

type Status string

const (
	StatusActive    Status = "active"
	StatusCancelled Status = "cancelled"
)

type Booking struct {
	ID           int       `json:"id"`
	EventID      int       `json:"eventId"`
	Seats        int       `json:"seats"`
	Status       Status    `json:"status"`
	CancelReason *string   `json:"cancelReason"`
	StartsAt     time.Time `json:"startsAt"`
}

type CancelRequest struct {
	Reason string `json:"reason" validate:"required,max=200"`
}

// Cancel is the rule: an active booking whose event has not started.
func (b *Booking) Cancel(reason string, now time.Time) error {
	if b.Status == StatusCancelled {
		return apperr.NewBusinessError("booking is already cancelled")
	}
	if !now.Before(b.StartsAt) {
		return apperr.NewBusinessError("the event has already started")
	}
	b.Status, b.CancelReason = StatusCancelled, &reason
	return nil
}
```

```go
// internal/booking/service.go
package booking

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service { return &Service{db: db} }

// Cancel cancels the caller's own booking and gives its seats back. Another user's booking is a 404,
// the same as one that does not exist.
func (s *Service) Cancel(ctx context.Context, userID, id int, req CancelRequest) (*Booking, error) {
	fail := func(step string, err error) (*Booking, error) {
		utils.Logger(ctx).Error("booking cancel failed", zap.String("event", "booking.cancel"),
			zap.String("step", step), utils.IDField("booking_id", id), utils.ErrField(err))
		return nil, apperr.NewInternalError("failed to cancel booking")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fail("begin", err)
	}
	defer tx.Rollback() // no-op after Commit

	b, err := getForUpdate(ctx, tx, userID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.EntityNotFound("booking", id)
	}
	if err != nil {
		return fail("load", err)
	}
	if err := b.Cancel(req.Reason, time.Now()); err != nil {
		return nil, err // the rule's own typed error; the request line logs it
	}
	if err := saveStatus(ctx, tx, b); err != nil {
		return fail("save", err)
	}
	if err := releaseSeats(ctx, tx, b.EventID, b.Seats); err != nil {
		return fail("release_seats", err)
	}
	if err := tx.Commit(); err != nil {
		return fail("commit", err)
	}
	return b, nil
}
```

```go
// internal/booking/sql.go
package booking

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Masterminds/squirrel"
)

// querier is what both *sql.DB and *sql.Tx offer.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var builder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

// getForUpdate locks the user's booking until the transaction ends; sql.ErrNoRows if there is none.
func getForUpdate(ctx context.Context, q querier, userID, id int) (*Booking, error) {
	query, args, err := builder.Select("b.id", "b.event_id", "b.seats", "b.status", "b.cancel_reason", "e.starts_at").
		From("bookings b").Join("events e ON e.id = b.event_id").
		Where(squirrel.Eq{"b.id": id, "b.user_id": userID}).
		Suffix("FOR UPDATE").ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var b Booking
	if err := q.QueryRowContext(ctx, query, args...).
		Scan(&b.ID, &b.EventID, &b.Seats, &b.Status, &b.CancelReason, &b.StartsAt); err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return &b, nil
}

func saveStatus(ctx context.Context, q querier, b *Booking) error {
	return exec(ctx, q, "save booking", builder.Update("bookings").
		Set("status", b.Status).Set("cancel_reason", b.CancelReason).Where(squirrel.Eq{"id": b.ID}))
}

func releaseSeats(ctx context.Context, q querier, eventID, seats int) error {
	return exec(ctx, q, "release seats", builder.Update("events").
		Set("seats_left", squirrel.Expr("seats_left + ?", seats)).Where(squirrel.Eq{"id": eventID}))
}

func exec(ctx context.Context, q querier, what string, stmt squirrel.Sqlizer) error {
	query, args, err := stmt.ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := q.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
```

```go
// internal/booking/booking_test.go
package booking

import (
	"testing"
	"time"
)

func TestBookingCancel(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		status   Status
		startsAt time.Time
		ok       bool
	}{
		"before the event":  {StatusActive, now.Add(time.Hour), true},
		"at the start":      {StatusActive, now, false},
		"already cancelled": {StatusCancelled, now.Add(time.Hour), false},
	} {
		t.Run(name, func(t *testing.T) {
			b := Booking{Status: tc.status, StartsAt: tc.startsAt}
			err := b.Cancel("cannot come", now)
			if (err == nil) != tc.ok {
				t.Fatalf("err = %v, want ok = %v", err, tc.ok)
			}
			if tc.ok && (b.Status != StatusCancelled || b.CancelReason == nil) {
				t.Fatalf("not cancelled: %+v", b)
			}
		})
	}
}
```

The handler of this example is in `fiber-v3.md` or `echo-v5.md`, last section.

## Where the samples of the sibling skills go

`backend-crud`, `backend-auth` and `backend-file-upload` name the files of `clean`. In `package` the code is the same and lands here:

| Sample (`clean`) | In `package` | Change |
|---|---|---|
| `internal/models/user.go` | `internal/user/user.go` | drop the `models.` prefix |
| `internal/repository/user_repository.go`, method `(r *UserRepository) GetByID(ctx, ...)` | `internal/user/sql.go`, function `getByID(ctx, q querier, ...)` | `r.db` becomes `q`; Postgres: from `references/postgres.md` of the skill |
| `internal/service/user_service.go` | `internal/user/service.go`, type `Service` | `s.repo.GetByID(ctx, id)` becomes `getByID(ctx, s.db, id)` |
| `internal/handlers/user_handler.go` | `internal/server/user.go`, methods of `Server` | `h.service` becomes `s.user`; `Register` becomes `s.userRoutes` |
| `internal/routes.go` | `internal/server/server.go`, `Install` | |
| `backend-auth`, every file | `internal/auth/`, `internal/server/auth.go` | the table in `references/arch-package.md` of that skill; it keeps a `Repository` interface for its fake |

## Adding a subject

1. `booking.go`: types, constants, request types, the rules as methods, with their unit test.
2. The migration, then `sql.go`.
3. `service.go`.
4. `server/booking.go` with `bookingRoutes`; call it from `Install`; add the service to `Server`, `New` and `main`.
5. An integration test for `Service` against a real database (`//go:build integration`): the transaction, the owner check, the not-found case. There is no repository to fake here.

## Smells

| Smell | Fix |
|---|---|
| A query in `service.go` or in `server/` | Move it to `sql.go` |
| A business `if` in a handler, or a status compared in two service methods | A method of the type |
| An email or an outside call before `Commit` | After the commit, or a row written in the transaction |
| `server/admin.go` with handlers of several subjects | One `admin_<subject>.go` each; `admin.go` keeps the struct and `Install` |
| An `Admin` name in a project with one audience | Drop the prefix |
| A subject writes another subject's table, or decides a rule from it | Call that subject's service; only a `JOIN` for a shown column is fine |
| An import cycle "solved" with a `common` package | A small interface in the package that needs less |
