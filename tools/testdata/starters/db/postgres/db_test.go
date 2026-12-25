//go:build integration

package PKG

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"{module}/internal/config"
	"{module}/internal/database"
)

// open connects with the starter's Connect (DB_* variables) and returns a function that runs a script.
func open(t *testing.T) (*pgxpool.Pool, func(string)) {
	db, err := database.Connect(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db, func(script string) {
		t.Helper()
		if _, err := db.Exec(context.Background(), script); err != nil {
			t.Fatalf("%v in %s", err, script)
		}
	}
}
