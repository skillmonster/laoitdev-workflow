package database

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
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
