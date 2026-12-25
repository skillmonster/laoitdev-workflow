# HS256 JWT (own login, stateless)

Read `SKILL.md` first; this file holds what this model adds and is the same on every web framework. The middleware, handler and routes are in `http-fiber/jwt-hs256.md` or `http-echo/jwt-hs256.md` (`SKILL.md`, "Web framework"). Dependencies: `github.com/golang-jwt/jwt/v5` (`go get github.com/golang-jwt/jwt/v5@latest`, v5.3.1 on 2026-11-28) and `golang.org/x/crypto` for bcrypt. Listed in the task's `touch:`; the agent adds nothing else.

**What a token is here.** A signed statement "user `sub` with `role`, valid until `exp`", verified with the shared secret and no database call. Logout cannot revoke it: the client drops the token, the TTL ends it (default 12 hours; a public app wants less). The contract says so under `Auth:`. A role change applies to new tokens and to `GET /auth/profile` at once, to old tokens when they expire. The same holds for an account that is deleted or set inactive.

**Contents**
- Config and startup: JWT_SECRET, TOKEN_TTL_MIN, the length check
- Token helpers: Claims, GenerateToken, ValidateToken
- Service: Login, Profile, dummy-hash timing
- Repository: GetAccountByUsername, GetUserByID (squirrel)
- Wiring: what `main` builds for this model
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
	log.Info("login succeeded", zap.String("event", "auth.login"), utils.IDField("user_id", account.ID))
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
		utils.Logger(ctx).Error("failed to load profile", zap.String("event", "auth.profile"), utils.IDField("user_id", userID), utils.ErrField(err))
		return nil, apperr.NewInternalError("failed to load profile")
	}
	return user, nil
}
```

## Repository

MySQL. On PostgreSQL copy the listing of this model from `postgres.md` instead.

The columns `role` and `password_hash` and the first user: `users-migration.md`.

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
```

## Wiring

In `main`, after `validate` is built, in place of the starter's `api` group (its `/ping` route moves into `Register`). `Register` is in the shared file of the framework (`http-fiber/shared.md` or `http-echo/shared.md`).

```go
	users := repository.NewUserRepository(db)
	authSvc := service.NewAuthService(users, cfg.JWTSecret, cfg.TokenTTL)
	authH := handlers.NewAuthHandler(authSvc, validate)
	auth := middleware.Auth(cfg.JWTSecret)

	internal.Register(app, authH, auth)
```

## Test file (fake repository; the eight checks of SKILL.md section 6)

`newServer` and `sendFunc` are in `auth_server_test.go` of the framework's shared file, so this test is the same on both.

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

func newApp() sendFunc {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-horse-battery"), bcrypt.DefaultCost)
	repo := &fakeRepo{accounts: map[string]*models.Account{
		"alice": {User: models.User{ID: 3, Username: "alice", FullName: "Alice", Role: models.RoleUser}, PasswordHash: string(hash)},
		"root":  {User: models.User{ID: 1, Username: "root", FullName: "Root", Role: models.RoleAdmin}, PasswordHash: string(hash)},
	}}
	h := handlers.NewAuthHandler(service.NewAuthService(repo, secret, time.Hour), utils.NewValidator())
	return newServer(middleware.Auth(secret), h.RegisterPublic, h.Register)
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
	if strings.Contains(string(raw), "password_hash") || strings.Contains(string(raw), "$2a$") {
		t.Fatalf("response leaks a hash: %s", raw)
	}
	return res.StatusCode, m
}

func TestAuthFlow(t *testing.T) {
	app := newApp()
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
	if st, _ := do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"alice","password":"`+strings.Repeat("ກ", 25)+`"}`); st != 422 { // 25 letters, 75 bytes
		t.Fatalf("long Lao password: %d", st)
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
	app := newApp()
	var last int
	for i := 0; i < middleware.LoginMaxAttempts+1; i++ {
		last, _ = do(t, app, "POST", "/api/v1/auth/login", "", `{"username":"nobody","password":"correct-horse-battery"}`)
	}
	if last != 429 {
		t.Fatalf("attempt %d: %d, want 429", middleware.LoginMaxAttempts+1, last)
	}
}
```

