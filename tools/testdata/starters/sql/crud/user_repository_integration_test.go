//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/service"
)

// The service and the repository of backend-crud together, on the starter's own migration.
func TestUserServiceOnRepository(t *testing.T) {
	time.Local = time.FixedZone("Vientiane", 7*3600) // a server that does not run in UTC
	db, run := open(t)
	b, err := os.ReadFile("../../migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	run(string(b))
	run(`CREATE TABLE positions (position_id INT PRIMARY KEY, position_name VARCHAR(50) NOT NULL);
		CREATE TABLE departments (department_id INT PRIMARY KEY, department_name VARCHAR(50) NOT NULL);
		INSERT INTO positions VALUES (1, 'Developer');
		INSERT INTO departments VALUES (4, 'IT');
		ALTER TABLE users ADD COLUMN position_id INT NOT NULL;
		ALTER TABLE users ADD COLUMN department_id INT NULL;
		ALTER TABLE users ADD COLUMN role VARCHAR(20) NOT NULL;
		ALTER TABLE users ADD COLUMN password_hash VARCHAR(100) NOT NULL;
		ALTER TABLE users ADD COLUMN phone_number VARCHAR(20) NULL`)
	ctx, s := context.Background(), service.NewUserService(NewUserRepository(db))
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
	want := func(name string, err error, code int) {
		t.Helper()
		if got := status(err); got != code {
			t.Errorf("%s: %d (%v), want %d", name, got, err, code)
		}
	}
	create := func(name, email string, dep *int) (*models.User, error) {
		return s.Create(ctx, &models.CreateUserRequest{Username: name, Email: email, FullName: name, Password: "correct-horse", PositionID: 1, DepartmentID: dep, Role: "user"})
	}

	if users, total, err := s.List(ctx, models.UserListFilter{Page: 1, PageSize: 10}); err != nil || users == nil || len(users) != 0 || total != 0 {
		t.Fatalf("empty list: %v %d %v", users, total, err)
	}
	dep := 4
	mali, err := create("mali", "mali@x.la", &dep)
	if err != nil || mali.Status != "active" || mali.Position.Name != "Developer" || mali.Department == nil || mali.Department.Name != "IT" {
		t.Fatalf("create: %+v %v", mali, err)
	}
	if b, _ := json.Marshal(mali.CreatedAt); !strings.HasSuffix(string(b), `Z"`) {
		t.Errorf("created_at is not UTC: %s", b)
	}
	noy, err := create("noy", "noy@x.la", nil)
	if err != nil || noy.Department != nil {
		t.Fatalf("create without a department: %+v %v", noy, err)
	}
	keo, err := create("keo", "keo@x.la", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = create("mali", "other@x.la", nil)
	want("username taken", err, 409)
	_, err = create("other", "MALI@x.LA", nil)
	want("email taken in another case", err, 409)

	if users, total, err := s.List(ctx, models.UserListFilter{Page: 2, PageSize: 2, Role: "user", Status: "active", Search: "X.LA"}); err != nil || total != 3 || len(users) != 1 {
		t.Fatalf("page 2: %v %d %v", users, total, err)
	}
	for _, term := range []string{"%", "m_li", `\`} { // wildcards are text
		if _, total, err := s.List(ctx, models.UserListFilter{Page: 1, PageSize: 10, Search: term}); err != nil || total != 0 {
			t.Errorf("search %q: %d %v", term, total, err)
		}
	}
	upd := models.UpdateUserRequest{Email: "noy@x.la", FullName: "Noy N", PositionID: 1, DepartmentID: &dep, Role: "admin", Status: "inactive"}
	for range 2 { // the second changes nothing and must not become a 404
		if u, err := s.Update(ctx, noy.ID, &upd); err != nil || u.FullName != "Noy N" || u.Department == nil || u.Status != "inactive" {
			t.Fatalf("update: %+v %v", u, err)
		}
	}
	upd.Email = "mali@x.la"
	_, err = s.Update(ctx, noy.ID, &upd)
	want("update to a taken email", err, 409)
	_, err = s.Update(ctx, 9999, &upd)
	want("update of nobody", err, 404)

	want("delete", s.Delete(ctx, keo.ID), 200)
	want("delete twice", s.Delete(ctx, keo.ID), 404)
	_, err = s.GetByID(ctx, keo.ID)
	want("get deleted", err, 404)
	upd.Email = "keo@x.la"
	_, err = s.Update(ctx, keo.ID, &upd)
	want("update deleted", err, 404)
	if _, total, err := s.List(ctx, models.UserListFilter{Page: 1, PageSize: 10}); err != nil || total != 2 {
		t.Fatalf("list after delete: %d %v", total, err)
	}
	if _, err := create("keo", "keo@x.la", nil); status(err) == 500 { // MySQL 409, Postgres 200: never a raw duplicate
		t.Errorf("name of a deleted user: %v", err)
	}
}
