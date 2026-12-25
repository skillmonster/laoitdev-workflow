//go:build integration

package PKG

import (
	"database/sql"
	"regexp"
	"strings"
	"testing"

	"{module}/internal/config"
	"{module}/internal/database"
)

var comment = regexp.MustCompile(`(?m)--.*$`) // a comment can hold a semicolon

// open connects with the starter's Connect (DB_* variables) and returns a function that runs a script.
func open(t *testing.T) (*sql.DB, func(string)) {
	db, err := database.Connect(config.Load())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, func(script string) {
		t.Helper()
		for _, stmt := range strings.Split(comment.ReplaceAllString(script, ""), ";") {
			if strings.TrimSpace(stmt) == "" {
				continue
			}
			if _, err := db.Exec(stmt); err != nil {
				t.Fatalf("%v in %s", err, stmt)
			}
		}
	}
}
