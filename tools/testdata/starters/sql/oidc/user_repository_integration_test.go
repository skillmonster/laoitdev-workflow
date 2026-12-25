//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
)

func TestUserBySubject(t *testing.T) {
	db, run := open(t)
	for _, f := range []string{"001_init.sql", "002_users.sql"} { // 002: the listing of users-migration.md
		b, err := os.ReadFile("../../migrations/" + f)
		if err != nil {
			t.Fatal(err)
		}
		run(string(b))
	}
	run("INSERT INTO users (username, email, full_name, subject) VALUES ('mali', 'm@x.la', 'Mali', 'sub-1')")
	ctx, r := context.Background(), NewUserRepository(db)
	u, err := r.GetUserBySubject(ctx, "sub-1")
	if err != nil || u.Username != "mali" || u.Role != "user" {
		t.Fatalf("%+v %v", u, err)
	}
	if again, err := r.GetUserByID(ctx, u.ID); err != nil || again.Subject != "sub-1" {
		t.Fatalf("%+v %v", again, err)
	}
	run("INSERT INTO users (username, email, full_name, subject, status) VALUES ('off', 'o@x.la', 'Off', 'sub-2', 'inactive')")
	for _, sub := range []string{"stranger", "sub-2"} {
		if _, err := r.GetUserBySubject(ctx, sub); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("%s: %v", sub, err)
		}
	}
}
