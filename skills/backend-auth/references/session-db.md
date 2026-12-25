# Session token in the database (own login, revocable)

Read `SKILL.md` first; this file holds what this model adds and is the same on every web framework. The middleware, handler and routes are in `http-fiber/session-db.md` or `http-echo/session-db.md` (`SKILL.md`, "Web framework"). Dependency: `golang.org/x/crypto` for bcrypt (listed in the task's `touch:`). No JWT library.

**What a token is here.** 32 random bytes, sent as URL-safe base64 (43 characters) and stored only as its SHA-256 in `sessions.token_hash`, so a leaked table leaks no usable token. Every request does one indexed lookup that joins the user row, so a role change and a deleted or inactive account apply at once, and logout deletes the row. Several sessions per user are allowed (one per device); listing or ending them all is a later task. The expiry rule lives in the service, not in SQL, so it is unit-testable with a fake repository. Expired rows are swept every hour by `SweepExpired`, a goroutine of `main`, never per request.

**Contents**
- Migration (one file; `review: yes`, `probe: yes`): sessions table, MySQL and Postgres
- Config: SESSION_TTL_MIN
- Token helpers: NewSessionToken, HashToken
- Service: Login, Authenticate, Logout, Profile, SweepExpired, expiry
- Repository: CreateSession, GetSessionUser, DeleteSession, DeleteExpiredSessions
- Wiring: what `main` builds for this model
- Test file (fake repository; the eight checks of SKILL.md section 6, plus logout): copy as-is, logout check

## Migration (one file; `review: yes`, `probe: yes`)

```sql
-- MySQL
CREATE TABLE IF NOT EXISTS sessions (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    user_id    INT          NOT NULL,
    token_hash BINARY(32)   NOT NULL,
    expires_at DATETIME(3)  NOT NULL,
    created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_sessions_token_hash (token_hash),
    KEY idx_sessions_user_id (user_id),
    KEY idx_sessions_expires_at (expires_at),
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

```sql
-- Postgres (BEGIN; ... COMMIT; around it, as backend-postgres says)
CREATE TABLE IF NOT EXISTS sessions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT       NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash BYTEA        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ  NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions (expires_at);
```

The columns `role` and `password_hash` of `users` and the first user: `users-migration.md`, in the same file, before this table.

## Config

```go
// internal/config/config.go: add to Config and to Load()
	SessionTTL time.Duration // SESSION_TTL_MIN: how long a login lasts

		SessionTTL: time.Duration(getEnvInt("SESSION_TTL_MIN", 12*60)) * time.Minute,
```

## Token helpers

```go
// internal/utils/token.go
package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

// NewSessionToken returns 32 random bytes as URL-safe base64 (43 characters). The raw token exists
// in the login response only; the database holds HashToken of it.
func NewSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// HashToken is the value stored in sessions.token_hash (32 bytes). A leaked table does not leak tokens.
func HashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
```

## Service

```go
// internal/service/auth_service.go
package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// AuthRepository is what AuthService needs (implemented by repository.UserRepository).
type AuthRepository interface {
	GetAccountByUsername(ctx context.Context, username string) (*models.Account, error) // sql.ErrNoRows if none
	GetUserByID(ctx context.Context, id int) (*models.User, error)                      // sql.ErrNoRows if none
	CreateSession(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error
	GetSessionUser(ctx context.Context, tokenHash []byte) (*models.User, time.Time, error) // sql.ErrNoRows if none; no expiry filter
	DeleteSession(ctx context.Context, tokenHash []byte) error
	DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error)
}

type AuthService struct {
	repo      AuthRepository
	ttl       time.Duration
	dummyHash []byte // compared when the username is unknown, so both failures cost one bcrypt run
}

func NewAuthService(repo AuthRepository, ttl time.Duration) *AuthService {
	dummy, err := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic("auth: dummy hash: " + err.Error())
	}
	return &AuthService{repo: repo, ttl: ttl, dummyHash: dummy}
}

// Login checks the credentials and starts a session. An unknown user and a wrong password return the
// same 401 after the same work. The password and the token are never logged; the token is stored as
// its SHA-256 only.
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	log := utils.Logger(ctx)
	account, err := s.repo.GetAccountByUsername(ctx, req.Username)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Error("failed to load account", zap.String("event", "auth.login"), utils.ErrField(err))
		return nil, apperr.NewInternalError("login failed")
	}
	hash := s.dummyHash
	if account != nil {
		hash = []byte(account.PasswordHash)
	}
	if account == nil || bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil {
		log.Warn("login rejected", zap.String("event", "auth.login"))
		return nil, apperr.Unauthorized("invalid username or password")
	}
	token, err := utils.NewSessionToken()
	if err != nil {
		log.Error("failed to generate session token", zap.String("event", "auth.login"), utils.ErrField(err))
		return nil, apperr.NewInternalError("login failed")
	}
	expiresAt := time.Now().UTC().Add(s.ttl).Truncate(time.Millisecond) // DATETIME(3) / timestamptz(3) precision
	if err := s.repo.CreateSession(ctx, account.ID, utils.HashToken(token), expiresAt); err != nil {
		log.Error("failed to create session", zap.String("event", "auth.login"), utils.IDField("user_id", account.ID), utils.ErrField(err))
		return nil, apperr.NewInternalError("login failed")
	}
	log.Info("login succeeded", zap.String("event", "auth.login"), utils.IDField("user_id", account.ID))
	return &models.LoginResponse{Token: token, TokenType: "Bearer", ExpiresAt: expiresAt, User: account.User}, nil
}

// Authenticate resolves a bearer token to its user. Unknown and expired are the same 401. The expiry
// rule lives here, not in SQL, so it is unit-testable with a fake repository.
func (s *AuthService) Authenticate(ctx context.Context, token string) (*models.User, error) {
	user, expiresAt, err := s.repo.GetSessionUser(ctx, utils.HashToken(token))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthorized("authentication required")
	}
	if err != nil {
		utils.Logger(ctx).Error("failed to load session", zap.String("event", "auth.verify"), utils.ErrField(err))
		return nil, apperr.NewInternalError("authentication failed")
	}
	if !expiresAt.After(time.Now()) {
		return nil, apperr.Unauthorized("authentication required")
	}
	return user, nil
}

// Logout ends the session of this token. Ending one that is already gone is not an error.
func (s *AuthService) Logout(ctx context.Context, token string) error {
	if err := s.repo.DeleteSession(ctx, utils.HashToken(token)); err != nil {
		utils.Logger(ctx).Error("failed to delete session", zap.String("event", "auth.logout"), utils.ErrField(err))
		return apperr.NewInternalError("logout failed")
	}
	utils.Logger(ctx).Info("logout succeeded", zap.String("event", "auth.logout"))
	return nil
}

// SweepExpired deletes expired sessions on every tick until ctx ends. main starts it once, as a goroutine.
func (s *AuthService) SweepExpired(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if _, err := s.repo.DeleteExpiredSessions(ctx, time.Now().UTC()); err != nil && ctx.Err() == nil {
				utils.Logger(ctx).Error("failed to sweep sessions", zap.String("event", "auth.sweep"), utils.ErrField(err))
			}
		}
	}
}

// Profile returns the current user row. A row that vanished after Auth passed is a 401, not a 404.
func (s *AuthService) Profile(ctx context.Context, userID int) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthorized("authentication required")
	}
	if err != nil {
		utils.Logger(ctx).Error("failed to load profile", zap.String("event", "auth.profile"), utils.IDField("user_id", userID), utils.ErrField(err))
		return nil, apperr.NewInternalError("failed to load profile")
	}
	return user, nil
}
```

## Repository

MySQL. On PostgreSQL copy the listing of this model from `postgres.md` instead.

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Masterminds/squirrel"

	"{module}/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

// GetAccountByUsername returns the active account with its hash, or sql.ErrNoRows.
func (r *UserRepository) GetAccountByUsername(ctx context.Context, username string) (*models.Account, error) {
	sqlStr, args, err := squirrel.Select("id", "username", "full_name", "role", "password_hash").
		From("users").Where(squirrel.Eq{"username": username, "deleted_at": nil, "status": "active"}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var a models.Account
	if err := r.db.QueryRowContext(ctx, sqlStr, args...).
		Scan(&a.ID, &a.Username, &a.FullName, &a.Role, &a.PasswordHash); err != nil {
		return nil, err
	}
	return &a, nil
}

// GetUserByID returns the active user, or sql.ErrNoRows.
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := squirrel.Select("id", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil, "status": "active"}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&u.ID, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) CreateSession(ctx context.Context, userID int, tokenHash []byte, expiresAt time.Time) error {
	sqlStr, args, err := squirrel.Insert("sessions").Columns("user_id", "token_hash", "expires_at").
		Values(userID, tokenHash, expiresAt).PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := r.db.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

// GetSessionUser returns the session's user and expiry, or sql.ErrNoRows. No expiry filter: the
// service decides. The user row is read on every request, so a role change applies at once.
func (r *UserRepository) GetSessionUser(ctx context.Context, tokenHash []byte) (*models.User, time.Time, error) {
	sqlStr, args, err := squirrel.Select("u.id", "u.username", "u.full_name", "u.role", "s.expires_at").
		From("sessions s").Join("users u ON u.id = s.user_id").
		Where(squirrel.Eq{"s.token_hash": tokenHash, "u.deleted_at": nil, "u.status": "active"}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	var expiresAt time.Time
	if err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&u.ID, &u.Username, &u.FullName, &u.Role, &expiresAt); err != nil {
		return nil, time.Time{}, err
	}
	return &u, expiresAt, nil
}

// DeleteSession removes one session; a row already gone is not an error (logout is idempotent).
func (r *UserRepository) DeleteSession(ctx context.Context, tokenHash []byte) error {
	sqlStr, args, err := squirrel.Delete("sessions").Where(squirrel.Eq{"token_hash": tokenHash}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return fmt.Errorf("build query: %w", err)
	}
	if _, err := r.db.ExecContext(ctx, sqlStr, args...); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions is what AuthService.SweepExpired runs.
func (r *UserRepository) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	sqlStr, args, err := squirrel.Delete("sessions").Where(squirrel.Lt{"expires_at": now}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return 0, fmt.Errorf("build query: %w", err)
	}
	res, err := r.db.ExecContext(ctx, sqlStr, args...)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return res.RowsAffected()
}
```

## Wiring

In `main`, after `validate` is built, in place of the starter's `api` group (its `/ping` route moves into `Register`). `Register` is in the shared file of the framework (`http-fiber/shared.md` or `http-echo/shared.md`). `ctx` is the one of `signal.NotifyContext` further down in `main`: move those two lines above this block, so the sweep stops with the server.

```go
	users := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(users, cfg.SessionTTL)
	authH := handlers.NewAuthHandler(authSvc, validate)
	auth := middleware.Auth(authSvc)

	go authSvc.SweepExpired(utils.WithLogger(ctx, logger), time.Hour) // outside a request the logger must be put in

	internal.Register(app, authH, auth)
```

## Test file (fake repository; the eight checks of SKILL.md section 6, plus logout)

`newServer` and `sendFunc` are in `auth_server_test.go` of the framework's shared file, so this test is the same on both.

```go
// internal/handlers/auth_handler_test.go
package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/service"
	"{module}/internal/utils"
)

type session struct {
	userID    int
	expiresAt time.Time
}

type fakeRepo struct {
	accounts map[string]*models.Account
	sessions map[string]session // key: hex of hash
	swept    func()             // called after a sweep, when set
}

func (f *fakeRepo) GetAccountByUsername(_ context.Context, u string) (*models.Account, error) {
	if a, ok := f.accounts[u]; ok {
		return a, nil
	}
	return nil, sql.ErrNoRows
}
func (f *fakeRepo) GetUserByID(_ context.Context, id int) (*models.User, error) {
	for _, a := range f.accounts {
		if a.ID == id {
			return &a.User, nil
		}
	}
	return nil, sql.ErrNoRows
}
func (f *fakeRepo) CreateSession(_ context.Context, userID int, hash []byte, exp time.Time) error {
	f.sessions[string(hash)] = session{userID, exp}
	return nil
}
func (f *fakeRepo) GetSessionUser(ctx context.Context, hash []byte) (*models.User, time.Time, error) {
	s, ok := f.sessions[string(hash)]
	if !ok {
		return nil, time.Time{}, sql.ErrNoRows
	}
	u, err := f.GetUserByID(ctx, s.userID)
	return u, s.expiresAt, err
}
func (f *fakeRepo) DeleteSession(_ context.Context, hash []byte) error {
	delete(f.sessions, string(hash))
	return nil
}
func (f *fakeRepo) DeleteExpiredSessions(_ context.Context, now time.Time) (n int64, err error) {
	for k, s := range f.sessions {
		if s.expiresAt.Before(now) {
			delete(f.sessions, k)
			n++
		}
	}
	if f.swept != nil {
		f.swept()
	}
	return n, nil
}

func newApp() (sendFunc, *fakeRepo) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-battery"), bcrypt.DefaultCost)
	repo := &fakeRepo{sessions: map[string]session{}, accounts: map[string]*models.Account{
		"alice": {User: models.User{ID: 3, Username: "alice", FullName: "Alice", Role: models.RoleUser}, PasswordHash: string(hash)},
		"root":  {User: models.User{ID: 1, Username: "root", FullName: "Root", Role: models.RoleAdmin}, PasswordHash: string(hash)},
	}}
	svc := service.NewAuthService(repo, time.Hour)
	h := handlers.NewAuthHandler(svc, utils.NewValidator())
	return newServer(middleware.Auth(svc), h.RegisterPublic, h.Register), repo
}

func do(t *testing.T, send sendFunc, method, path, token, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := send(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(res.Body)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if bytes.Contains(raw, []byte("password_hash")) || bytes.Contains(raw, []byte("$2a$")) {
		t.Fatalf("response leaks a hash: %s", raw)
	}
	return res.StatusCode, m
}

func TestAuthFlow(t *testing.T) {
	app, repo := newApp()
	st, m := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"correct-horse-battery"}`)
	if st != 200 {
		t.Fatalf("login: %d %v", st, m)
	}
	token := m["session"].(map[string]any)["token"].(string)
	if len(token) != 43 || len(repo.sessions) != 1 {
		t.Fatalf("token %q, sessions %d", token, len(repo.sessions))
	}
	for k := range repo.sessions {
		if strings.Contains(token, k) || k == token {
			t.Fatal("raw token stored")
		}
	}

	st1, m1 := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	st2, m2 := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"wrong-horse-battery!"}`)
	if st1 != 401 || st2 != 401 || m1["message"] != m2["message"] {
		t.Fatalf("failures differ: %d %v / %d %v", st1, m1, st2, m2)
	}
	if st, _ := do(t, app, "GET", "/api/v1/auth/profile", "", ""); st != 401 {
		t.Fatalf("no token: %d", st)
	}
	if st, m := do(t, app, "GET", "/api/v1/auth/profile", token, ""); st != 200 || m["user"].(map[string]any)["id"] != float64(3) {
		t.Fatalf("profile: %d %v", st, m)
	}
	if st, _ := do(t, app, "GET", "/api/v1/admin/ping", token, ""); st != 403 {
		t.Fatalf("role gate: %d", st)
	}
	if st, _ := do(t, app, "GET", "/api/v1/auth/profile", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", ""); st != 401 {
		t.Fatalf("unknown token: %d", st)
	}
	// expired: age the stored session
	for k, s := range repo.sessions {
		s.expiresAt = time.Now().Add(-time.Second)
		repo.sessions[k] = s
	}
	if st, _ := do(t, app, "GET", "/api/v1/auth/profile", token, ""); st != 401 {
		t.Fatalf("expired: %d", st)
	}
	// logout kills the token at once
	_, m = do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"root","password":"correct-horse-battery"}`)
	admin := m["session"].(map[string]any)["token"].(string)
	if st, _ := do(t, app, "GET", "/api/v1/admin/ping", admin, ""); st != 200 {
		t.Fatalf("admin: %d", st)
	}
	if st, _ := do(t, app, "POST", "/api/v1/auth/logout", admin, ""); st != 200 {
		t.Fatalf("logout: %d", st)
	}
	if st, _ := do(t, app, "GET", "/api/v1/admin/ping", admin, ""); st != 401 {
		t.Fatalf("after logout: %d", st)
	}
}

func TestPasswordLimitIsInBytes(t *testing.T) {
	app, _ := newApp()
	if st, _ := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"`+strings.Repeat("ກ", 25)+`"}`); st != 422 { // 25 letters, 75 bytes
		t.Fatalf("%d, want 422", st)
	}
}

func TestSweepExpired(t *testing.T) {
	now := time.Now()
	repo := &fakeRepo{sessions: map[string]session{"old": {1, now.Add(-time.Second)}, "live": {1, now.Add(time.Hour)}}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo.swept = cancel                                                         // one sweep, then ctx ends: no guess about how long it takes
	service.NewAuthService(repo, time.Hour).SweepExpired(ctx, time.Millisecond) // returns when ctx ends
	if _, live := repo.sessions["live"]; !live || len(repo.sessions) != 1 {
		t.Fatalf("left: %v", repo.sessions)
	}
}

func TestLoginLimiter(t *testing.T) {
	app, _ := newApp()
	var last int
	for i := 0; i < middleware.LoginMaxAttempts+1; i++ {
		last, _ = do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	}
	if last != 429 {
		t.Fatalf("attempt %d: %d, want 429", middleware.LoginMaxAttempts+1, last)
	}
}
```

