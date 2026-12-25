package database

import (
	"fmt"
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestErrInfoHidesValues(t *testing.T) {
	wrap := func(n uint16, msg string) error {
		return fmt.Errorf("create user: %w", &mysql.MySQLError{Number: n, Message: msg})
	}
	for _, tc := range []struct {
		err                    error
		code, constraint, text string
	}{
		{wrap(1062, "Duplicate entry 'x for key 'y' for key 'users.uk_users_email'"), "1062", "users.uk_users_email", "mysql error 1062"},
		{wrap(1366, "Incorrect integer value: 'secret' for column 'age' at row 1"), "1366", "", "mysql error 1366"},
		{wrap(1054, "Unknown column 'nme' in 'field list'"), "1054", "", "Unknown column 'nme' in 'field list'"},
	} {
		code, constraint, text, ok := ErrInfo(tc.err)
		if !ok || code != tc.code || constraint != tc.constraint || text != tc.text {
			t.Errorf("got %q %q %q %v, want %+v", code, constraint, text, ok, tc)
		}
	}
	if _, _, _, ok := ErrInfo(fmt.Errorf("other")); ok {
		t.Error("a non-driver error was described")
	}
}
