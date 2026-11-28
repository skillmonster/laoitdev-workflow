---
name: backend-auth
description: >-
  Authentication for a Go + Fiber backend on backend-standard: replace the starter's Auth stub, a login endpoint (bcrypt, one 401 for every failure, a rate limit), issue and verify tokens, a profile endpoint, a role gate, and the choice between HS256 JWT, a database session token, or an external OIDC provider (Zitadel, Keycloak) via JWKS. Use it for any task that says login, sign in, token, JWT, session, password, role gate, "replace the auth stub" or "protect these routes", even when the plan names only the endpoint. Not for a contract's Who: line inside an ordinary endpoint (backend-standard's IDOR row), refresh tokens, password reset, 2FA or social login.
---

# Backend auth

## Fiber version

Samples are the Fiber **v2** shape (`*fiber.Ctx`). `backend-standard` selects `references/v2.md` or `references/v3.md` from `go.mod`; read that one, not the other. On v3 change: the import to `github.com/gofiber/fiber/v3` (middleware too: `.../v3/middleware/limiter`), `*fiber.Ctx` to `fiber.Ctx`, `c.UserContext()` to `c.Context()`, `c.SetUserContext(` to `c.SetContext(`, `c.BodyParser(&req)` to `c.Bind().Body(&req)`. Nothing else in these files differs; every listing below was built, vetted and run with `app.Test` on both majors (v2.52.16, v3.7.0).

## 1. Scope

This skill covers the one task of a plan that makes requests carry a verified user: login, token issue and verification, the middleware that replaces the starter stub, the role gate, the profile endpoint. It keeps the starter's contract: after `Auth`, `user_id` (int) and `role` (string) are on `c.Locals`, `utils.GetUserIDAsInt` and `utils.GetRole` read them, and the request logger carries `actor_id`. Every other task keeps reading the user through those helpers and filters its own rows by that id (the IDOR row of `backend-standard`), and never touches this code.

Out of scope, each an `Open questions` line when a feature needs it: refresh tokens (long public sessions), password reset by e-mail, 2FA, social login buttons, single logout at the IdP.

## 2. Which model: the plan decides, once

| The project | Model | Reference (list its path under the task's `references:`) |
|---|---|---|
| Has an identity provider already (Zitadel, Keycloak, Entra); people sign in there | **OIDC + JWKS**: the API verifies the IdP's RS256 token and maps its `sub` to a local `users` row; no password code here | `references/oidc-jwks.md` |
| Internal app; logout need not revoke at once; a token that lives its TTL is acceptable | **HS256 JWT**: stateless, no table; `role` and `sub` in the claims; the profile endpoint re-reads the row | `references/jwt-hs256.md` |
| Logout or an admin's revoke must take effect at once, several devices per user must be listable, or money is involved | **Session in the database**: random token, stored as SHA-256; one indexed lookup per request; delete the row to end it | `references/session-db.md` |
| Public app whose users stay signed in for weeks (short token + refresh token) | not covered: write it under `Open questions` with the two models above as the options | — |

The row goes into the plan's `Resolved stack` and into the contract's `Auth:` line. **Grill (three questions, asked by `plan-contract` or `plan-be` when the feature includes login):** (1) is there an IdP in use already; (2) must logout or a revoked account stop working at once; (3) must a user stay signed in without logging in again, and for how long. The answers pick the row; a guess about them is never written as a rule.

## 3. Rules for every model

- **Passwords** (JWT and session): `bcrypt.GenerateFromPassword(pw, bcrypt.DefaultCost)` to store, `CompareHashAndPassword` to check. The DTO limits the password to 8..72 bytes: bcrypt ignores every byte past 72, so a longer one is refused by validation, never compared on its first 72 bytes. The hash field is `json:"-"` and lives on an `Account` type the handler never returns.
- **One 401 for login**: unknown user and wrong password return the same body (`invalid username or password`) after the same work: compare against a fixed dummy hash when the user is unknown, so timing does not tell them apart.
- **One 401 for a bad token** (`authentication required`) whatever the cause: missing header, bad signature, other algorithm, expired, unknown session, malformed subject. The cause stays server-side; the request line records it.
- **Logging**: never a password, a hash, a token or the username of a failed attempt (it may be a typo of a real one). A failure logs `login rejected`; a success logs the user id. `structured-logging` redaction still applies.
- **Secrets from env, checked at startup**: `JWT_SECRET` shorter than 32 bytes, or a missing `OIDC_*` value, stops `main` before it listens. No default secret in code.
- **Role gate fails closed**: `RequireRoles(...)` answers 403 when the context has no role or the list is empty; mount it after `Auth`. Roles are the plain strings the contract's `Who:` line uses.
- **Login rate limit** (JWT and session): Fiber's `limiter` on `POST /auth/login`, 10 attempts per minute per client IP, 429 through the typed error `errors.TooManyRequests`. Behind a reverse proxy configure the trusted-proxy options of `fiber.Config`, or every client shares one counter. A hand-written limiter is allowed only when the task's `tests:` need a fake clock; say so in the plan.
- **Profile reads the database**: `GET /auth/profile` returns the current row, so a role change applies at once even while a JWT still carries the old role; a row that vanished is a 401, not a 404.
- **Route order**: public routes (login) first, then `Auth` on the `/api/v1` group, then every protected route; a route added below `Auth` needs a token without anyone remembering to add it.
- **Verification helpers** keep the starter's error path: a rejection is a typed error returned to `utils.ErrorHandler`; `Auth` does not log it.

## 4. Endpoints (the default the contract starts from)

The frontend reference (`react-standard/references/core-infrastructure.md`) already calls these paths and redirects to `/login` on a 401 elsewhere.

| Method and path | Who | 200 body | Errors |
|---|---|---|---|
| `POST /api/v1/auth/login` (JWT, session) | public, rate-limited | `{"message": "login successful", "session": {"token", "token_type": "Bearer", "expires_at", "user": {"id", "username", "full_name", "role"}}}` | 400 malformed JSON, 422 validation, 401 `invalid username or password`, 429 |
| `GET /api/v1/auth/profile` | any signed-in user | `{"message": "profile loaded", "user": {...}}` | 401 |
| `POST /api/v1/auth/logout` (session only) | any signed-in user | `{"message": "logged out"}` | 401 |

With JWT there is no logout endpoint: the client drops the token and the contract says so under the `Auth:` line. With OIDC there is no login endpoint: the SPA signs in at the IdP and sends its token. JSON naming follows `conventions:`; the samples use snake_case.

## 5. Shared code (every model)

`errors.TooManyRequests` (429) is in the starter's `internal/errors/errors.go`; an older project adds it. The role constants, the DTOs, the context helpers and the gate are the same in every model:

```go
// internal/models/auth.go
// Package models holds entities and DTOs (no behaviour).
package models

import "time"

// Roles are plain strings so the contract's Who: line and the gate use the same words.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User is what the API exposes about an account holder. Keep it to what screens need.
type User struct {
	ID       int    `json:"id" db:"id"`
	Username string `json:"username" db:"username"`
	FullName string `json:"full_name" db:"full_name"`
	Role     string `json:"role" db:"role"`
}

// Account is a User plus the stored credential. The hash never leaves the service: `json:"-"`.
type Account struct {
	User
	PasswordHash string `json:"-" db:"password_hash"`
}

// LoginRequest: username 3..50; password 8..72 bytes (bcrypt ignores every byte past 72, so a
// longer password is refused here instead of being compared on its first 72 bytes).
type LoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

// LoginResponse is the body of a successful login.
type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"` // always "Bearer"
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}
```

```go
// internal/utils/auth_context.go
package utils

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
)

var errNoRole = errors.New("role not found in context")

// GetRole reads the role set by the auth middleware (same shape as GetUserIDAsInt).
func GetRole(c *fiber.Ctx) (string, error) {
	role, ok := c.Locals("role").(string)
	if !ok || role == "" {
		Logger(c.UserContext()).Warn("role missing or wrong type in context")
		return "", errNoRole
	}
	return role, nil
}

// BearerToken returns the token of an `Authorization: Bearer <token>` header, or false.
func BearerToken(c *fiber.Ctx) (string, bool) {
	scheme, token, found := strings.Cut(c.Get("Authorization"), " ")
	token = strings.TrimSpace(token)
	if !found || !strings.EqualFold(scheme, "bearer") || token == "" {
		return "", false
	}
	return token, true
}
```

```go
// internal/middleware/roles.go
package middleware

import (
	"github.com/gofiber/fiber/v2"

	apperr "{module}/internal/errors"
)

// RequireRoles lets the request through when the role Auth set is listed. Mount it after Auth.
// No role in the context and an empty list both fail closed (403).
func RequireRoles(roles ...string) fiber.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok || !allowed[role] {
			return apperr.Forbidden("you do not have permission to do this")
		}
		return c.Next()
	}
}
```

```go
// internal/middleware/login_limit.go
package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	apperr "{module}/internal/errors"
)

// Login limit: the numbers live here and nowhere else.
const (
	LoginMaxAttempts = 10
	LoginWindow      = time.Minute
)

// LoginLimiter allows LoginMaxAttempts per LoginWindow per client IP on the login route, counted in
// this process only (per instance). Behind a reverse proxy, set the trusted-proxy options of
// fiber.Config so c.IP() is the client, or every client shares one counter.
func LoginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        LoginMaxAttempts,
		Expiration: LoginWindow,
		LimitReached: func(c *fiber.Ctx) error {
			return apperr.TooManyRequests("too many login attempts, try again later")
		},
	})
}
```

The OIDC model keeps only `User` (with a `subject` column), `GetRole`, `BearerToken` and `RequireRoles`; its reference shows the differences.

## 6. Tests the task lists (`tests:`), with a fake repository, no database

1. Login with the right password: 200, `token_type` is `Bearer`, the user has the right role, no `password_hash` and no `$2a$` anywhere in the body.
2. Unknown user and wrong password: both 401 with the same `message`.
3. A 73-byte password: 422 from validation (never reaches bcrypt).
4. Protected route without a token: 401; with the token: 200 and `GetUserIDAsInt` returns the id.
5. Wrong role: 403; right role: 200.
6. A token that cannot be valid: signed with another secret or key (JWT, OIDC) or a random string (session): 401. An expired one: 401.
7. The 11th login attempt within a minute: 429 (JWT, session).
8. Session model: after logout the same token gives 401. OIDC model: a valid token whose subject has no local row gives 403.

`references/<model>.md` ends with the test file these came from; copy it and rename the fake.

## 7. Standards check items for this task

The model named in the plan matches the one implemented; `Auth` sets `user_id` and `role` and adds `actor_id`; both login failures share one body; no password, hash, token or failed username in any log line (grep the diff for `Password`, `token`, `Username` inside `zap.`); `JWT_SECRET` or `OIDC_*` checked at startup; `RequireRoles` fails closed; the limiter is mounted on login; `GET /auth/profile` reads the row; the `tests:` of section 6 exist and run in `verify:`; the contract's `Auth:` line and `Who:` lines match the routes.
