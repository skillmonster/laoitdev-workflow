# The booking example of `Architecture: package`, on pgx

`backend-standard` `references/arch-package.md` holds the rules, the type, its test and the MySQL form of this example. On `pgxpool` these two files replace its `service.go` and `sql.go`. The errors are `Response: classic`; on `coded` replace them by the table of `backend-standard` `references/response-coded.md`.

```go
// internal/booking/service.go
package booking

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

type Service struct {
	db *pgxpool.Pool
}

func NewService(db *pgxpool.Pool) *Service { return &Service{db: db} }

// Cancel cancels the caller's own booking and gives its seats back. Another user's booking is a 404,
// the same as one that does not exist.
func (s *Service) Cancel(ctx context.Context, userID, id int, req CancelRequest) (*Booking, error) {
	var b *Booking
	step := "begin"
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) (err error) { // commits on nil, else rolls back
		step = "load"
		if b, err = getForUpdate(ctx, tx, userID, id); err != nil {
			return err
		}
		if err := b.Cancel(req.Reason, time.Now()); err != nil {
			return err // the rule's own typed error
		}
		step = "save"
		if err := saveStatus(ctx, tx, b); err != nil {
			return err
		}
		step = "release_seats"
		if err := releaseSeats(ctx, tx, b.EventID, b.Seats); err != nil {
			return err
		}
		step = "commit"
		return nil
	})
	var typed *apperr.Error
	switch {
	case err == nil:
		return b, nil
	case step == "load" && errors.Is(err, pgx.ErrNoRows): // no row in a later step is a bug, not a 404
		return nil, apperr.EntityNotFound("booking", id)
	case errors.As(err, &typed):
		return nil, typed // the request line logs it
	}
	utils.Logger(ctx).Error("booking cancel failed", zap.String("event", "booking.cancel"),
		zap.String("step", step), utils.IDField("booking_id", id), utils.ErrField(err))
	return nil, apperr.NewInternalError("failed to cancel booking")
}
```

```go
// internal/booking/sql.go
package booking

import (
	"context"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// querier is what both *pgxpool.Pool and pgx.Tx offer.
type querier interface {
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
}

var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

// getForUpdate locks the user's booking until the transaction ends; pgx.ErrNoRows if there is none.
func getForUpdate(ctx context.Context, q querier, userID, id int) (*Booking, error) {
	query, args, err := psql.Select("b.id", "b.event_id", "b.seats", "b.status", "b.cancel_reason", "e.starts_at").
		From("bookings b").Join("events e ON e.id = b.event_id").
		Where(squirrel.Eq{"b.id": id, "b.user_id": userID}).
		Suffix("FOR UPDATE OF b").ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var b Booking
	if err := q.QueryRow(ctx, query, args...).
		Scan(&b.ID, &b.EventID, &b.Seats, &b.Status, &b.CancelReason, &b.StartsAt); err != nil {
		return nil, fmt.Errorf("get booking: %w", err)
	}
	return &b, nil
}

func saveStatus(ctx context.Context, q querier, b *Booking) error {
	return exec(ctx, q, "save booking", psql.Update("bookings").
		Set("status", b.Status).Set("cancel_reason", b.CancelReason).Where(squirrel.Eq{"id": b.ID}))
}

func releaseSeats(ctx context.Context, q querier, eventID, seats int) error {
	return exec(ctx, q, "release seats", psql.Update("events").
		Set("seats_left", squirrel.Expr("seats_left + ?", seats)).Where(squirrel.Eq{"id": eventID}))
}

func exec(ctx context.Context, q querier, what string, stmt squirrel.Sqlizer) error {
	query, args, err := stmt.ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := q.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}
```
