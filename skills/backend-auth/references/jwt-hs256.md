# HS256 JWT (own login, stateless)

Read `SKILL.md` first; this file holds only what this model adds. Dependencies: `github.com/golang-jwt/jwt/v5` (`go get github.com/golang-jwt/jwt/v5@latest`, v5.3.1 on 2026-11-28) and `golang.org/x/crypto` for bcrypt. Listed in the task's `touch:`; the agent adds nothing else.

**What a token is here.** A signed statement "user `sub` with `role`, valid until `exp`", verified with the shared secret and no database call. Logout cannot revoke it: the client drops the token, the TTL ends it (default 12 hours; a public app wants less). The contract says so under `Auth:`. A role change applies to new tokens and to `GET /auth/profile` at once, to old tokens when they expire.

**Contents**
- Config and startup: JWT_SECRET, TOKEN_TTL_MIN, the length check
- Token helpers: Claims, GenerateToken, ValidateToken
- Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract: Auth(secret) sets user_id and role
- Service: Login, Profile, dummy-hash timing
- Handler: RegisterPublic, Register, Login, Profile
- Repository: GetAccountByUsername, GetUserByID (squirrel)
- Routes: public login, protected profile, limiter
- Test file (fake repository; the eight checks of SKILL.md section 6): copy as-is, fake repository

## Config and startup

```go
// internal/config/config.go: add to Config and to Load()
	JWTSecret string        // JWT_SECRET: at least 32 bytes; main refuses to start otherwise
	TokenTTL  time.Duration // TOKEN_TTL_MIN: how long a login lasts

		JWTSecret: getEnv("JWT_SECRET", ""), // no default on purpose
		TokenTTL:  time.Duration(getEnvInt("TOKEN_TTL_MIN", 12*60)) * time.Minute,
```

In `main`, right after `config.Load()` and before anything listens:

```go
if len(cfg.JWTSecret) < 32 {
	log.Fatal("JWT_SECRET must be set to at least 32 random bytes (openssl rand -base64 32)")
}
```

## Token helpers

```go
// internal/utils/jwt.go
package utils

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims carries only what every request needs: the user id (sub) and the role. Anything else is
// read from the database when a handler needs it, so a change there applies at once.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// ErrInvalidToken is every verification failure. The cause stays server-side.
var ErrInvalidToken = errors.New("invalid or expired token")

// GenerateToken signs an HS256 token for userID that expires after ttl.
func GenerateToken(userID int, role, secret string, ttl time.Duration) (token string, expiresAt time.Time, err error) {
	now := time.Now()
	expiresAt = now.Add(ttl)
	claims := Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}}
	token, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	return token, expiresAt, err
}

// ValidateToken parses and verifies a token. A wrong signature, another algorithm, a missing or
// past expiry and a malformed subject are all ErrInvalidToken: the caller answers 401 with one text.
func ValidateToken(token, secret string) (userID int, claims *Claims, err error) {
	claims = &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid {
		return 0, nil, ErrInvalidToken
	}
	userID, err = strconv.Atoi(claims.Subject)
	if err != nil || userID <= 0 {
		return 0, nil, ErrInvalidToken
	}
	return userID, claims, nil
}
```

## Middleware: replaces the starter stub (`internal/middleware/auth.go`), same contract

```go
// internal/middleware/auth.go
package middleware

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// Auth verifies the bearer JWT (replaces the starter stub, same contract): on success `user_id`
// (int) and `role` are on c.Locals and the request logger carries actor_id. A rejection is one
// typed 401 with one text; the request line logs it, so Auth does not.
func Auth(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, ok := utils.BearerToken(c)
		if !ok {
			return apperr.Unauthorized("authentication required")
		}
		userID, claims, err := utils.ValidateToken(token, secret)
		if err != nil {
			return apperr.Unauthorized("authentication required")
		}
		c.Locals("user_id", userID)
		c.Locals("role", claims.Role)
		ctx := c.UserContext()
		c.SetUserContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(userID)))))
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
}

type AuthService struct {
	repo      AuthRepository
	secret    string
	ttl       time.Duration
	dummyHash []byte // compared when the username is unknown, so both failures cost one bcrypt run
}

func NewAuthService(repo AuthRepository, secret string, ttl time.Duration) *AuthService {
	dummy, err := bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)
	if err != nil {
		panic("auth: dummy hash: " + err.Error())
	}
	return &AuthService{repo: repo, secret: secret, ttl: ttl, dummyHash: dummy}
}

// Login checks the credentials and issues a token. An unknown user and a wrong password return the
// same 401 after the same work. The password is never logged, nor the username of a failure (it
// may be a typo of a real one).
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
	token, expiresAt, err := utils.GenerateToken(account.ID, account.Role, s.secret, s.ttl)
	if err != nil {
		log.Error("failed to sign token", zap.String("event", "auth.login"), utils.ErrField(err))
		return nil, apperr.NewInternalError("login failed")
	}
	log.Info("login succeeded", zap.String("event", "auth.login"), zap.Int("user_id", account.ID))
	return &models.LoginResponse{Token: token, TokenType: "Bearer", ExpiresAt: expiresAt, User: account.User}, nil
}

// Profile returns the current user row, so a role change applies at once while a token still lives.
// A row that vanished after Auth passed is a 401, not a 404.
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

The `users` table of the starter migration gains `role VARCHAR(20) NOT NULL DEFAULT 'user'` and `password_hash VARCHAR(100) NOT NULL` (one migration; `review: yes`). Postgres: `PlaceholderFormat(squirrel.Dollar)`.

```go
// internal/repository/user_repository.go
package repository

import (
	"context"
	"database/sql"
	"fmt"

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
	authSvc := service.NewAuthService(users, cfg.JWTSecret, cfg.TokenTTL)
	authH := handlers.NewAuthHandler(authSvc, validate)

	public := app.Group("/api/v1")
	authH.RegisterPublic(public)

	api := app.Group("/api/v1", middleware.Auth(cfg.JWTSecret))
	authH.Register(api)
	// feature routes mount on api; admin-only ones on a gated group:
	admin := api.Group("/admin", middleware.RequireRoles(models.RoleAdmin))
	_ = admin
}
```

## Test file (fake repository; the eight checks of SKILL.md section 6)

```go
// internal/handlers/auth_handler_test.go
package handlers_test

import (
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

const secret = "0123456789abcdef0123456789abcdef"

type fakeRepo struct{ accounts map[string]*models.Account }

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

func newApp(t *testing.T) *fiber.App {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-battery"), bcrypt.DefaultCost)
	repo := &fakeRepo{accounts: map[string]*models.Account{
		"alice": {User: models.User{ID: 3, Username: "alice", FullName: "Alice", Role: models.RoleUser}, PasswordHash: string(hash)},
		"root":  {User: models.User{ID: 1, Username: "root", FullName: "Root", Role: models.RoleAdmin}, PasswordHash: string(hash)},
	}}
	app := fiber.New(fiber.Config{ErrorHandler: utils.ErrorHandler})
	app.Use(requestid.New())
	app.Use(middleware.RequestLogger(zap.NewNop()))
	app.Use(middleware.Recover())
	h := handlers.NewAuthHandler(service.NewAuthService(repo, secret, time.Hour), utils.NewValidator())
	public := app.Group("/api/v1")
	h.RegisterPublic(public)
	api := app.Group("/api/v1", middleware.Auth(secret))
	h.Register(api)
	api.Get("/admin/ping", middleware.RequireRoles(models.RoleAdmin), func(c *fiber.Ctx) error {
		id, err := utils.GetUserIDAsInt(c)
		if err != nil {
			return err
		}
		return c.JSON(fiber.Map{"id": id})
	})
	return app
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
	if strings.Contains(string(raw), "password_hash") || strings.Contains(string(raw), "$2a$") {
		t.Fatalf("response leaks a hash: %s", raw)
	}
	return res.StatusCode, m
}

func TestAuthFlow(t *testing.T) {
	app := newApp(t)
	st, m := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"correct-horse-battery"}`)
	if st != 200 {
		t.Fatalf("login: %d %v", st, m)
	}
	session := m["session"].(map[string]any)
	token := session["token"].(string)
	if session["token_type"] != "Bearer" || session["user"].(map[string]any)["role"] != "user" {
		t.Fatalf("session shape: %v", session)
	}

	// both failures: same status and body
	st1, m1 := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	st2, m2 := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"wrong-horse-battery!"}`)
	if st1 != 401 || st2 != 401 || m1["message"] != m2["message"] || m1["message"] != "invalid username or password" {
		t.Fatalf("failures differ: %d %v / %d %v", st1, m1, st2, m2)
	}
	// 73-byte password: 422 from the DTO, before bcrypt
	if st, _ := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"`+strings.Repeat("x", 73)+`"}`); st != 422 {
		t.Fatalf("long password: %d", st)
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
	_, ma := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"root","password":"correct-horse-battery"}`)
	admin := ma["session"].(map[string]any)["token"].(string)
	if st, m := do(t, app, "GET", "/api/v1/admin/ping", admin, ""); st != 200 || m["id"] != float64(1) {
		t.Fatalf("admin: %d %v", st, m)
	}

	other, _, _ := utils.GenerateToken(3, "admin", "another-secret-another-secret-xx", time.Hour)
	if st, _ := do(t, app, "GET", "/api/v1/auth/profile", other, ""); st != 401 {
		t.Fatalf("other secret: %d", st)
	}
	expired, _, _ := utils.GenerateToken(3, "user", secret, -time.Minute)
	if st, _ := do(t, app, "GET", "/api/v1/auth/profile", expired, ""); st != 401 {
		t.Fatalf("expired: %d", st)
	}
}

func TestLoginLimiter(t *testing.T) {
	app := newApp(t)
	var last int
	for i := 0; i < middleware.LoginMaxAttempts+1; i++ {
		last, _ = do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	}
	if last != 429 {
		t.Fatalf("attempt %d: %d, want 429", middleware.LoginMaxAttempts+1, last)
	}
}
```

