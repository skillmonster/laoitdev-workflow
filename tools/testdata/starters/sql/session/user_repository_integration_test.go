//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"
)

func read(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSessions(t *testing.T) {
	db, run := open(t)
	run(read(t, "../../migrations/001_init.sql"))
	run(read(t, "../../migrations/002_users.sql")) // the listing of users-migration.md
	run(read(t, "../../migrations/sessions.sql"))  // the listing of session-db.md
	run("INSERT INTO users (username, email, full_name, password_hash) VALUES ('mali', 'm@x.la', 'Mali', 'h')")
	ctx, r := context.Background(), NewUserRepository(db)
	a, err := r.GetAccountByUsername(ctx, "mali")
	if err != nil {
		t.Fatal(err)
	}
	live, old := make([]byte, 32), make([]byte, 32)
	live[0], old[0] = 1, 2
	exp := time.Now().UTC().Add(time.Hour).Truncate(time.Millisecond)
	for hash, at := range map[*[]byte]time.Time{&live: exp, &old: time.Now().UTC().Add(-time.Hour)} {
		if err := r.CreateSession(ctx, a.ID, *hash, at); err != nil {
			t.Fatal(err)
		}
	}
	u, got, err := r.GetSessionUser(ctx, live)
	if err != nil || u.ID != a.ID || !got.Equal(exp) {
		t.Fatalf("session: %+v %v %v, want %v", u, got, err, exp)
	}
	run("UPDATE users SET status = 'inactive' WHERE username = 'mali'") // revoked: the live session stops at once
	if _, _, err := r.GetSessionUser(ctx, live); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("session of an inactive user: %v", err)
	}
	if _, err := r.GetUserByID(ctx, a.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("profile of an inactive user: %v", err)
	}
	if _, err := r.GetAccountByUsername(ctx, "mali"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("login of an inactive user: %v", err)
	}
	run("UPDATE users SET status = 'active' WHERE username = 'mali'")
	if n, err := r.DeleteExpiredSessions(ctx, time.Now().UTC()); err != nil || n != 1 {
		t.Fatalf("expired: %d %v", n, err)
	}
	if err := r.DeleteSession(ctx, live); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteSession(ctx, live); err != nil {
		t.Fatalf("second logout: %v", err)
	}
	if _, _, err := r.GetSessionUser(ctx, live); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("after logout: %v", err)
	}
}
