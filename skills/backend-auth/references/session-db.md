# Session token in the database (own login, revocable)

Read `SKILL.md` first; this file holds only what this model adds. Dependency: `golang.org/x/crypto` for bcrypt (listed in the task's `touch:`). No JWT library.

**What a token is here.** 32 random bytes, sent as URL-safe base64 (43 characters) and stored only as its SHA-256 in `sessions.token_hash`, so a leaked table leaks no usable token. Every request does one indexed lookup that joins the user row, so a role change and a deleted account apply at once, and logout deletes the row. Several sessions per user are allowed (one per device); listing or ending them all is a later task. The expiry rule lives in the service, not in SQL, so it is unit-testable with a fake repository. Expired rows are swept by a ticker in `main` or a cron, never per request.

**Contents**
- Migration (one file; `review: yes`, `probe: yes`): sessions table, MySQL and Postgres
- Config: SESSION_TTL_MIN
- Token helpers: NewSessionToken, HashToken
- Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract: Auth(verifier) through TokenVerifier
- Service: Login, Authenticate, Logout, Profile, expiry
- Handler: adds Logout
- Repository: CreateSession, GetSessionUser, DeleteSession, DeleteExpiredSessions
- Routes: login, logout, profile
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
    id         BIGSERIAL PRIMARY KEY,
    user_id    INT          NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash BYTEA        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ  NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions (expires_at);
```

The `users` table gains `role` and `password_hash` as in the JWT model.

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

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"context"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/models"
	"{module}/internal/utils"
)

// TokenVerifier resolves a bearer token to its user (service.AuthService; a fake in tests). An
// unknown or expired token is a typed 401; a database failure a typed 500 (already logged).
type TokenVerifier interface {
	Authenticate(ctx context.Context, token string) (*models.User, error)
}

// Auth requires a live session (replaces the starter stub, same contract): on success `user_id`
// (int) and `role` are on c.Locals and the request logger carries actor_id. The request line logs
// a rejection, so Auth does not.
func Auth(verifier TokenVerifier) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, ok := utils.BearerToken(c)
		if !ok {
			return apperr.Unauthorized("authentication required")
		}
		user, err := verifier.Authenticate(c.UserContext(), token)
		if err != nil {
			return err
		}
		c.Locals("user_id", user.ID)
		c.Locals("role", user.Role)
		ctx := c.UserContext()
		c.SetUserContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(user.ID)))))
		return c.Next()
	}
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
		log.Error("failed to create session", zap.String("event", "auth.login"), zap.Int("user_id", account.ID), utils.ErrField(err))
		return nil, apperr.NewInternalError("login failed")
	}
	log.Info("login succeeded", zap.String("event", "auth.login"), zap.Int("user_id", account.ID))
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

// Profile returns the current user row. A row that vanished after Auth passed is a 401, not a 404.
func (s *AuthService) Profile(ctx context.Context, userID int) (*models.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.Unauthorized("authentication required")
	}
	if err != nil {
		utils.Logger(ctx).Error("failed to load profile", zap.String("event", "auth.profile"), zap.Int("user_id", userID), utils.ErrField(err))
		return nil, apperr.NewInternalError("failed to load profile")
	}
	return user, nil
}
```

## Handler

```go
// internal/handlers/auth_handler.go
package handlers

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	apperr "{module}/internal/errors"
	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/service"
	"{module}/internal/utils"
)

type AuthHandler struct {
	service  *service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(s *service.AuthService, v *validator.Validate) *AuthHandler {
	return &AuthHandler{service: s, validate: v}
}

// RegisterPublic mounts the routes that need no token: login, behind the login limiter.
func (h *AuthHandler) RegisterPublic(r fiber.Router) {
	r.Post("/auth/login", middleware.LoginLimiter(), h.Login)
}

// Register mounts the routes behind Auth.
func (h *AuthHandler) Register(r fiber.Router) {
	r.Get("/auth/profile", h.Profile)
	r.Post("/auth/logout", h.Logout)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return apperr.NewBusinessError("invalid request body")
	}
	if err := utils.ValidateRequest(h.validate, &req); err != nil {
		return utils.HandleError(c, err)
	}
	res, err := h.service.Login(c.UserContext(), &req)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "login successful", "session", res)
}

// Logout ends the session of the token that passed Auth.
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	token, _ := utils.BearerToken(c) // Auth already accepted it
	if err := h.service.Logout(c.UserContext(), token); err != nil {
		return utils.HandleError(c, err)
	}
	return c.JSON(fiber.Map{"message": "logged out"})
}

func (h *AuthHandler) Profile(c *fiber.Ctx) error {
	userID, err := utils.GetUserIDAsInt(c)
	if err != nil {
		return apperr.Unauthorized("authentication required")
	}
	user, err := h.service.Profile(c.UserContext(), userID)
	if err != nil {
		return utils.HandleError(c, err)
	}
	return utils.FlatSuccessObject(c, "profile loaded", "user", user)
}
```

## Repository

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

// GetAccountByUsername returns the account with its hash, or sql.ErrNoRows.
func (r *UserRepository) GetAccountByUsername(ctx context.Context, username string) (*models.Account, error) {
	sqlStr, args, err := squirrel.Select("id", "username", "full_name", "role", "password_hash").
		From("users").Where(squirrel.Eq{"username": username, "deleted_at": nil}).
		PlaceholderFormat(squirrel.Question).ToSql() // Postgres: squirrel.Dollar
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

// GetUserByID returns the user, or sql.ErrNoRows.
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := squirrel.Select("id", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil}).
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
		Where(squirrel.Eq{"s.token_hash": tokenHash, "u.deleted_at": nil}).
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

// DeleteExpiredSessions is the sweep; call it from a ticker in main or a cron, not per request.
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

## Routes

```go
// internal/routes.go
package internal

import (
	"database/sql"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"{module}/internal/config"
	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/repository"
	"{module}/internal/service"
)

// Register mounts every route. Order: public routes first, then Auth, then the protected routes,
// so a route added below Auth needs a token (fail closed).
func Register(app *fiber.App, db *sql.DB, cfg *config.Config, validate *validator.Validate) {
	users := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(users, cfg.SessionTTL)
	authH := handlers.NewAuthHandler(authSvc, validate)

	public := app.Group("/api/v1")
	authH.RegisterPublic(public)

	api := app.Group("/api/v1", middleware.Auth(authSvc))
	authH.Register(api)
	// feature routes mount on api; admin-only ones on a gated group:
	admin := api.Group("/admin", middleware.RequireRoles(models.RoleAdmin))
	_ = admin
}
```

## Test file (fake repository; the eight checks of SKILL.md section 6, plus logout)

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

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"go.uber.org/zap"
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

func newApp(t *testing.T) (*fiber.App, *fakeRepo) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-battery"), bcrypt.DefaultCost)
	repo := &fakeRepo{sessions: map[string]session{}, accounts: map[string]*models.Account{
		"alice": {User: models.User{ID: 3, Username: "alice", FullName: "Alice", Role: models.RoleUser}, PasswordHash: string(hash)},
		"root":  {User: models.User{ID: 1, Username: "root", FullName: "Root", Role: models.RoleAdmin}, PasswordHash: string(hash)},
	}}
	app := fiber.New(fiber.Config{ErrorHandler: utils.ErrorHandler})
	app.Use(requestid.New())
	app.Use(middleware.RequestLogger(zap.NewNop()))
	app.Use(middleware.Recover())
	svc := service.NewAuthService(repo, time.Hour)
	h := handlers.NewAuthHandler(svc, utils.NewValidator())
	public := app.Group("/api/v1")
	h.RegisterPublic(public)
	api := app.Group("/api/v1", middleware.Auth(svc))
	h.Register(api)
	api.Get("/admin/ping", middleware.RequireRoles(models.RoleAdmin), func(c *fiber.Ctx) error {
		id, err := utils.GetUserIDAsInt(c)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"id": id})
	})
	return app, repo
}

func do(t *testing.T, app *fiber.App, method, path, token, body string) (int, map[string]any) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req, -1)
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
	app, repo := newApp(t)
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

func TestLoginLimiter(t *testing.T) {
	app, _ := newApp(t)
	var last int
	for i := 0; i < middleware.LoginMaxAttempts+1; i++ {
		last, _ = do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	}
	if last != 429 {
		t.Fatalf("attempt %d: %d, want 429", middleware.LoginMaxAttempts+1, last)
	}
}
```

