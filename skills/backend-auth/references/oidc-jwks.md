# OIDC identity provider + JWKS (no login here)

Read `SKILL.md` first; this file holds what this model adds and is the same on every web framework. The middleware, handler and routes are in `http-fiber/oidc-jwks.md` or `http-echo/oidc-jwks.md` (`SKILL.md`, "Web framework"). Dependencies: `github.com/golang-jwt/jwt/v5` and `github.com/MicahParks/keyfunc/v3` (v3.8.1 on 2026-11-28), listed in the task's `touch:`. No bcrypt, no login endpoint, no limiter: the IdP owns passwords, MFA and lockout.

**What a token is here.** The IdP (Zitadel, Keycloak, Entra) signs an RS256 token for the SPA; this API verifies it against the IdP's published keys (the JWKS at `jwks_uri` of the discovery document; Zitadel: `<issuer>/oauth/v2/keys`), checks `iss`, `aud` and `exp`, then maps `sub` to a local `users` row. **The role comes from the local row, not from the token**, so an admin changes it in this app and it applies at once; a valid token whose `sub` has no row is 403, fail closed (how a row is created, by an admin screen or on first sign-in, is a plan decision). `keyfunc` caches the keys and refreshes on an unknown `kid`, so key rotation needs no restart. Logout is the SPA's (drop the token; the IdP's end-session endpoint for single logout is out of scope).

**Contents**
- Config and startup: OIDC_ISSUER, OIDC_JWKS_URL, OIDC_AUDIENCE
- Model: User with subject, no password
- Verifier: NewOIDCVerifier, keyfunc, Verify(token)
- Repository: GetUserBySubject, GetUserByID
- Wiring: what `main` builds for this model
- Test file (a local JWKS server from `httptest` and a generated RSA key; never the real IdP): httptest JWKS, RSA key

## Config and startup

```go
// internal/config/config.go: add to Config and to Load()
	OIDCIssuer   string // OIDC_ISSUER: the IdP's issuer URL, as its discovery document states it
	OIDCJWKSURL  string // OIDC_JWKS_URL: the IdP's jwks_uri (Zitadel: <issuer>/oauth/v2/keys)
	OIDCAudience string // OIDC_AUDIENCE: this API's client or project id at the IdP

		OIDCIssuer:   getEnv("OIDC_ISSUER", ""),
		OIDCJWKSURL:  getEnv("OIDC_JWKS_URL", ""),
		OIDCAudience: getEnv("OIDC_AUDIENCE", ""),
```

In `main`, before the routes (the verifier owns a refresh goroutine bounded by the server's ctx):

```go
verifier, err := utils.NewOIDCVerifier(ctx, cfg.OIDCJWKSURL, cfg.OIDCIssuer, cfg.OIDCAudience)
if err != nil {
	logger.Fatal("oidc verifier", zap.String("event", "auth.init"), utils.ErrField(err)) // missing env or unreachable JWKS
}
```

## Model

The `users` table gains `subject` (unique) and `role`, no `password_hash`: last section of `users-migration.md`.

```go
// internal/models/auth.go
// Package models holds entities and DTOs (no behaviour).
package models

// Roles are plain strings so the contract's Who: line and the gate use the same words.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User is a local row keyed by the IdP's subject. Role is decided here, not read from the IdP's
// token, so an admin changes it in this app and it applies at once. No password: the IdP owns login.
type User struct {
	ID       int    `json:"id" db:"id"`
	Subject  string `json:"-" db:"subject"` // the IdP's `sub`; never exposed
	Username string `json:"username" db:"username"`
	FullName string `json:"full_name" db:"full_name"`
	Role     string `json:"role" db:"role"`
}
```

## Verifier

```go
// internal/utils/oidc.go
package utils

import (
	"context"
	"errors"
	"fmt"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken is every verification failure. The cause stays server-side.
var ErrInvalidToken = errors.New("invalid or expired token")

// OIDCVerifier checks tokens the IdP signed (RS256) against its published keys. keyfunc fetches the
// JWKS once, caches it and refreshes when it meets an unknown key id, so key rotation needs no restart.
type OIDCVerifier struct {
	keys     keyfunc.Keyfunc
	issuer   string
	audience string
}

// NewOIDCVerifier is called once in main; ctx bounds the refresh goroutine (pass the server's ctx).
func NewOIDCVerifier(ctx context.Context, jwksURL, issuer, audience string) (*OIDCVerifier, error) {
	if jwksURL == "" || issuer == "" || audience == "" {
		return nil, errors.New("OIDC_JWKS_URL, OIDC_ISSUER and OIDC_AUDIENCE are required")
	}
	keys, err := keyfunc.NewDefaultCtx(ctx, []string{jwksURL})
	if err != nil {
		return nil, fmt.Errorf("fetch JWKS from %s: %w", jwksURL, err)
	}
	return &OIDCVerifier{keys: keys, issuer: issuer, audience: audience}, nil
}

// Verify returns the token's subject. Wrong key, algorithm, issuer or audience, and a missing or
// past expiry, are all ErrInvalidToken.
func (v *OIDCVerifier) Verify(token string) (subject string, err error) {
	parsed, err := jwt.Parse(token, v.keys.Keyfunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired())
	if err != nil || !parsed.Valid {
		return "", ErrInvalidToken
	}
	subject, err = parsed.Claims.GetSubject()
	if err != nil || subject == "" {
		return "", ErrInvalidToken
	}
	return subject, nil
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

	"github.com/Masterminds/squirrel"

	"{module}/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

// GetUserBySubject returns the active local user of an IdP subject, or sql.ErrNoRows.
func (r *UserRepository) GetUserBySubject(ctx context.Context, subject string) (*models.User, error) {
	sqlStr, args, err := squirrel.Select("id", "subject", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"subject": subject, "deleted_at": nil, "status": "active"}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&u.ID, &u.Subject, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}

// GetUserByID returns the active user, or sql.ErrNoRows.
func (r *UserRepository) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	sqlStr, args, err := squirrel.Select("id", "subject", "username", "full_name", "role").
		From("users").Where(squirrel.Eq{"id": id, "deleted_at": nil, "status": "active"}).
		PlaceholderFormat(squirrel.Question).ToSql()
	if err != nil {
		return nil, fmt.Errorf("build query: %w", err)
	}
	var u models.User
	if err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&u.ID, &u.Subject, &u.Username, &u.FullName, &u.Role); err != nil {
		return nil, err
	}
	return &u, nil
}
```

## Wiring

In `main`, after `validate` is built, in place of the starter's `api` group (its `/ping` route moves into `Register`). `Register` is in the shared file of the framework (`http-fiber/shared.md` or `http-echo/shared.md`). This model has no public route, so delete the `RegisterPublic` line of `Register`.

```go
	users := repository.NewUserRepository(db)
	authH := handlers.NewAuthHandler(users)
	auth := middleware.Auth(verifier, users) // built once in main: it owns the JWKS refresh

	internal.Register(app, authH, auth)
```

## Test file (a local JWKS server from `httptest` and a generated RSA key; never the real IdP)

`newServer` and `sendFunc` are in `auth_server_test.go` of the framework's shared file, so this test is the same on both.

```go
// internal/handlers/auth_handler_test.go
package handlers_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/models"
	"{module}/internal/utils"
)

const (
	issuer   = "https://idp.example.test"
	audience = "starter-api"
)

type fakeUsers struct{ users map[string]*models.User }

func (f *fakeUsers) GetUserBySubject(_ context.Context, sub string) (*models.User, error) {
	if u, ok := f.users[sub]; ok {
		return u, nil
	}
	return nil, sql.ErrNoRows
}
func (f *fakeUsers) GetUserByID(_ context.Context, id int) (*models.User, error) {
	for _, u := range f.users {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, sql.ErrNoRows
}

// jwksServer serves the public half of key as a JWK Set, the way an IdP does at /oauth/v2/keys.
func jwksServer(key *rsa.PrivateKey, kid string) *httptest.Server {
	jwk := map[string]any{"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())}
	body, _ := json.Marshal(map[string]any{"keys": []any{jwk}})
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(body)
	}))
}

func mint(t *testing.T, key *rsa.PrivateKey, kid, iss, aud, sub string, ttl time.Duration) string {
	claims := jwt.RegisteredClaims{Issuer: iss, Audience: jwt.ClaimStrings{aud}, Subject: sub,
		IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl))}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func do(t *testing.T, send sendFunc, path, token string) (int, map[string]any) {
	req := httptest.NewRequest("GET", path, nil)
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
	return res.StatusCode, m
}

func TestOIDCFlow(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	srv := jwksServer(key, "k1")
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	verifier, err := utils.NewOIDCVerifier(ctx, srv.URL, issuer, audience)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeUsers{users: map[string]*models.User{
		"sub-alice": {ID: 3, Subject: "sub-alice", Username: "alice", FullName: "Alice", Role: models.RoleUser},
		"sub-root":  {ID: 1, Subject: "sub-root", Username: "root", FullName: "Root", Role: models.RoleAdmin},
	}}
	app := newServer(middleware.Auth(verifier, users), nil, handlers.NewAuthHandler(users).Register)

	good := mint(t, key, "k1", issuer, audience, "sub-alice", time.Hour)
	if st, m := do(t, app, "/api/v1/auth/profile", good); st != 200 || m["user"].(map[string]any)["role"] != "user" {
		t.Fatalf("profile: %d %v", st, m)
	}
	if _, ok := m0(t, app, good)["subject"]; ok {
		t.Fatal("subject exposed")
	}
	if st, _ := do(t, app, "/api/v1/admin/ping", good); st != 403 {
		t.Fatalf("role gate: %d", st)
	}
	if st, m := do(t, app, "/api/v1/admin/ping", mint(t, key, "k1", issuer, audience, "sub-root", time.Hour)); st != 200 || m["id"] != float64(1) {
		t.Fatalf("admin: %d %v", st, m)
	}
	cases := map[string]string{
		"no token":     "",
		"other key":    mint(t, other, "k1", issuer, audience, "sub-alice", time.Hour),
		"wrong issuer": mint(t, key, "k1", "https://evil.example.test", audience, "sub-alice", time.Hour),
		"wrong aud":    mint(t, key, "k1", issuer, "other-api", "sub-alice", time.Hour),
		"expired":      mint(t, key, "k1", issuer, audience, "sub-alice", -time.Minute),
		"hs256 forgery": func() string {
			s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Issuer: issuer, Audience: jwt.ClaimStrings{audience}, Subject: "sub-root", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}).SignedString([]byte("x"))
			return s
		}(),
	}
	for name, tok := range cases {
		if st, _ := do(t, app, "/api/v1/auth/profile", tok); st != 401 {
			t.Fatalf("%s: %d, want 401", name, st)
		}
	}
	if st, _ := do(t, app, "/api/v1/auth/profile", mint(t, key, "k1", issuer, audience, "sub-stranger", time.Hour)); st != 403 {
		t.Fatalf("no local account: %d, want 403", st)
	}
}

func m0(t *testing.T, send sendFunc, tok string) map[string]any {
	_, m := do(t, send, "/api/v1/auth/profile", tok)
	return m["user"].(map[string]any)
}
```

