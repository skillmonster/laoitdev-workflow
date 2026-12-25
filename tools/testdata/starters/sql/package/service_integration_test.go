//go:build integration

package booking

import (
	"context"
	"errors"
	"sync"
	"testing"

	apperr "{module}/internal/errors"
)

func TestServiceCancel(t *testing.T) {
	db, run := open(t)
	run(`CREATE TABLE events (id INT PRIMARY KEY, seats_left INT NOT NULL, starts_at TIMESTAMP NOT NULL);
		CREATE TABLE bookings (id INT PRIMARY KEY, event_id INT NOT NULL, user_id INT NOT NULL, seats INT NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'active', cancel_reason VARCHAR(200) NULL);
		INSERT INTO events VALUES (1, 10, '2037-01-01 00:00:00'), (2, 5, '2020-01-01 00:00:00');
		INSERT INTO bookings (id, event_id, user_id, seats) VALUES (1, 1, 7, 2), (2, 2, 7, 1), (3, 1, 7, 3)`)
	s, ctx, req := NewService(db), context.Background(), CancelRequest{Reason: "ill"}
	status := func(err error) int {
		var ae *apperr.Error
		if err == nil {
			return 200
		}
		if !errors.As(err, &ae) {
			t.Fatalf("untyped error: %v", err)
		}
		return ae.Status()
	}
	seats := func(event int) (n int) {
		if err := seatsLeft(ctx, db, event, &n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if b, err := s.Cancel(ctx, 7, 1, req); err != nil || b.Status != StatusCancelled || seats(1) != 12 {
		t.Fatalf("own booking: %+v %v, seats %d", b, err, seats(1))
	}
	if got := status(func() error { _, err := s.Cancel(ctx, 7, 1, req); return err }()); got != 400 || seats(1) != 12 {
		t.Errorf("again: %d, seats %d", got, seats(1))
	}
	if got := status(func() error { _, err := s.Cancel(ctx, 8, 3, req); return err }()); got != 404 {
		t.Errorf("someone else's: %d", got)
	}
	if got := status(func() error { _, err := s.Cancel(ctx, 7, 2, req); return err }()); got != 400 || seats(2) != 5 {
		t.Errorf("started: %d, seats %d", got, seats(2))
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { _, _ = s.Cancel(ctx, 7, 3, req) })
	}
	wg.Wait()
	if seats(1) != 15 {
		t.Errorf("8 cancels at once gave the seats back more than once: %d, want 15", seats(1))
	}
}
