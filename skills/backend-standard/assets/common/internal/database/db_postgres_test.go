package database

import (
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"{module}/internal/config"
)

func TestErrInfoHidesValues(t *testing.T) {
	for _, tc := range []struct {
		err              pgconn.PgError
		constraint, text string
	}{
		{pgconn.PgError{Code: "23505", ConstraintName: "uk_users_email", Message: `duplicate key value violates unique constraint "uk_users_email"`, Detail: "Key (email)=(mali@example.com) already exists."},
			"uk_users_email", `duplicate key value violates unique constraint "uk_users_email"`},
		{pgconn.PgError{Code: "22P02", Message: `invalid input syntax for type integer: "secret"`}, "", "postgres error 22P02"},
	} {
		code, constraint, text, ok := ErrInfo(fmt.Errorf("create user: %w", &tc.err))
		if !ok || code != tc.err.Code || constraint != tc.constraint || text != tc.text {
			t.Errorf("got %q %q %q %v, want %+v", code, constraint, text, ok, tc)
		}
	}
	if _, _, _, ok := ErrInfo(fmt.Errorf("other")); ok {
		t.Error("a non-driver error was described")
	}
}

// A server that accepts the connection and never answers must not hang the start of the app.
func TestConnectTimesOut(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	host, port, _ := net.SplitHostPort(l.Addr().String())
	cfg := config.Load()
	cfg.DBHost, cfg.DBPort, cfg.DBDialTimeout = host, port, 200*time.Millisecond

	done := make(chan error, 1)
	go func() { _, err := Connect(cfg); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("connected to a server that never answers")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Connect still waits after 5 s")
	}
}
