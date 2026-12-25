//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func read(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestUserRepository(t *testing.T) {
	db, run := open(t)
	run(read(t, "../../migrations/001_init.sql"))
	run(read(t, "../../migrations/002_users.sql")) // the listing of users-migration.md
	run("INSERT INTO users (username, email, full_name, role, password_hash) VALUES ('mali', 'm@x.la', 'Mali', 'admin', 'h')")
	run("INSERT INTO users (username, email, full_name, password_hash, deleted_at) VALUES ('gone', 'g@x.la', 'Gone', 'h', now())")
	run("INSERT INTO users (username, email, full_name, password_hash, status) VALUES ('off', 'o@x.la', 'Off', 'h', 'inactive')")
	ctx, r := context.Background(), NewUserRepository(db)

	a, err := r.GetAccountByUsername(ctx, "mali")
	if err != nil || a.Role != "admin" || a.PasswordHash != "h" {
		t.Fatalf("account: %+v %v", a, err)
	}
	if u, err := r.GetUserByID(ctx, a.ID); err != nil || u.FullName != "Mali" {
		t.Fatalf("user: %+v %v", u, err)
	}
	for _, name := range []string{"gone", "off", "nobody"} {
		if _, err := r.GetAccountByUsername(ctx, name); !errors.Is(err, sql.ErrNoRows) { // what the service checks
			t.Errorf("%s: %v, want sql.ErrNoRows", name, err)
		}
	}

	// the seeded user: a full bcrypt run that no password passes, not a parse error
	seed, err := r.GetAccountByUsername(ctx, "admin")
	if err != nil || seed.Role != "admin" {
		t.Fatalf("seed: %+v %v", seed, err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(seed.PasswordHash), []byte("")); err != bcrypt.ErrMismatchedHashAndPassword {
		t.Errorf("placeholder hash: %v", err)
	}
}
