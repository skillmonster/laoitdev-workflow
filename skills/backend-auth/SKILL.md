---
name: backend-auth
description: >-
  Authentication for a Go (Fiber or Echo) backend on backend-standard: replace the starter's Auth stub, a login endpoint (bcrypt, one 401 for every failure, a rate limit), issue and verify tokens, a profile endpoint, a role gate, and the choice between HS256 JWT, a database session token, or an external OIDC provider (Zitadel, Keycloak) via JWKS. Use it for any task that says login, sign in, token, JWT, session, password, role gate, "replace the auth stub" or "protect these routes", even when the plan names only the endpoint. Not for a contract's Who: line inside an ordinary endpoint (backend-standard's IDOR row), refresh tokens, password reset, 2FA or social login.
---

# Backend auth

## Web framework

The model files in `references/` (token helpers, service, repository, tests) are the same on every framework (the repository listings are MySQL: on Postgres take `references/postgres.md`; with `Architecture: package` also read `references/arch-package.md`); the middleware, handlers, routes and limiter differ. The router of `backend-standard` names the framework from `go.mod`: on Fiber read `references/http-fiber/shared.md` and `references/http-fiber/<model>.md`, on Echo the same two under `references/http-echo/`, and never the other folder. Do not translate a listing: `c.Get` reads a header on Fiber and a context value on Echo.

`tools/test-starters.sh` of this plugin builds every listing here and runs its tests on Fiber v2, Fiber v3 and Echo v5.

## 1. Scope

This skill covers the one task of a plan that makes requests carry a verified user: login, token issue and verification, the middleware that replaces the starter stub, the role gate, the profile endpoint. It keeps the starter's contract: after `Auth`, `user_id` (int) and `role` (string) are on the framework context, `utils.GetUserIDAsInt` and `utils.GetRole` read them, and the request logger carries `actor_id`. Every other task keeps reading the user through those helpers and filters its own rows by that id (the IDOR row of `backend-standard`), and never touches this code.

Out of scope, each an `Open questions` line when a feature needs it: refresh tokens (long public sessions), password reset by e-mail, 2FA, social login buttons, single logout at the IdP.

## 2. Which model: the plan decides, once

| The project | Model | `<model>` (list `references/<model>.md` and the two framework files under the task's `references:`) |
|---|---|---|
| Has an identity provider already (Zitadel, Keycloak, Entra); people sign in there | **OIDC + JWKS**: the API verifies the IdP's RS256 token and maps its `sub` to a local `users` row; no password code here | `oidc-jwks` |
| Internal app; logout need not revoke at once; a token that lives its TTL is acceptable | **HS256 JWT**: stateless, no table; `role` and `sub` in the claims; the profile endpoint re-reads the row | `jwt-hs256` |
| Logout or an admin's revoke must take effect at once, several devices per user must be listable, or money is involved | **Session in the database**: random token, stored as SHA-256; one indexed lookup per request; delete the row to end it | `session-db` |
| Public app whose users stay signed in for weeks (short token + refresh token) | not covered: write it under `Open questions` with the two models above as the options | — |

The row goes into the plan's `Resolved stack` and into the contract's `Auth:` line. **Grill (three questions, asked by `plan-contract` or `plan-be` when the feature includes login):** (1) is there an IdP in use already; (2) must logout or a revoked account stop working at once; (3) must a user stay signed in without logging in again, and for how long. The answers pick the row; a guess about them is never written as a rule.

## 3. Rules for every model

- **Passwords** (JWT and session): `bcrypt.GenerateFromPassword(pw, bcrypt.DefaultCost)` to store, `CompareHashAndPassword` to check. The DTO limits the password to 72 bytes with `maxbytes=72` (`max` counts characters, and 25 Lao or Thai letters are already 75 bytes): bcrypt ignores every byte past 72, so a longer one is refused by validation, never compared on its first 72 bytes. The hash field is `json:"-"` and lives on an `Account` type the handler never returns.
- **One 401 for login**: unknown user and wrong password return the same body (`invalid username or password`) after the same work: compare against a fixed dummy hash when the user is unknown, so timing does not tell them apart.
- **Only an active account**: every read of `users` here filters `status = 'active'` as well as `deleted_at`. An inactive user cannot sign in, a session or OIDC token of theirs stops at the next request (session 401, OIDC 403), and a JWT lives out its TTL. A project whose table names this column differently changes the filter, never drops it.
- **The first user** comes from `references/users-migration.md`: columns, seed and how the password is set. The placeholder hash there is well formed on purpose; a string that is not a bcrypt hash fails at once, and the fast answer tells a stranger that the account exists.
- **One 401 for a bad token** (`authentication required`) whatever the cause: missing header, bad signature, other algorithm, expired, unknown session, malformed subject. The cause stays server-side; the request line records it.
- **Logging**: never a password, a hash, a token or the username of a failed attempt (it may be a typo of a real one). A failure logs `login rejected`; a success logs the user id. `structured-logging` redaction still applies.
- **Secrets from env, checked at startup**: `JWT_SECRET` shorter than 32 bytes, or a missing `OIDC_*` value, stops `main` before it listens. No default secret in code.
- **Role gate fails closed**: `RequireRoles(...)` answers 403 when the context has no role or the list is empty; mount it after `Auth`. Roles are the plain strings the contract's `Who:` line uses.
- **Login rate limit** (JWT and session): the framework's own limiter on `POST /auth/login`, 10 attempts per minute per client IP, 429 through the typed error `errors.TooManyRequests`. Behind a reverse proxy configure the client IP (`fiber.Config` trusted-proxy options, or `IPExtractor` on Echo), or every client shares one counter. A hand-written limiter is allowed only when the task's `tests:` need a fake clock; say so in the plan.
- **Profile reads the database**: `GET /auth/profile` returns the current row, so a role change applies at once even while a JWT still carries the old role; a row that vanished is a 401, not a 404.
- **Unknown path under the protected group**: Echo runs `Auth` for it, so without a token it is a 401, not a 404.
- **Route order**: public routes (login) first, then `Auth` on the `/api/v1` group, then every protected route; a route added below `Auth` needs a token without anyone remembering to add it.
- **Verification helpers** keep the starter's error path: a rejection is a typed error returned to `utils.ErrorHandler`; `Auth` does not log it.

## 4. Endpoints (the default the contract starts from)

The frontend reference (`react-standard/references/core-infrastructure.md`) already calls these paths and redirects to `/login` on a 401 elsewhere.

| Method and path | Who | 200 body | Errors |
|---|---|---|---|
| `POST /api/v1/auth/login` (JWT, session) | public, rate-limited | `{"message": "login successful", "session": {"token", "token_type": "Bearer", "expires_at", "user": {"id", "username", "full_name", "role"}}}` | 400 malformed JSON, 422 validation, 401 `invalid username or password`, 429 |
| `GET /api/v1/auth/profile` | any signed-in user | `{"message": "profile loaded", "user": {...}}` | 401 |
| `POST /api/v1/auth/logout` (session only) | any signed-in user | `{"message": "logged out"}` | 401 |

The bodies are `Response: classic`. On `coded` (`backend-standard`, "Response router") every answer also has its code: `2000004 LOGGED_IN`, `2000000 PROFILE_RETRIEVED`, `2000005 LOGGED_OUT`, `4010001 INVALID_CREDENTIALS` for a wrong name or password, `4030001 NO_ACCOUNT`, `4290001 TOO_MANY_LOGINS`. They are in the starter's `codes.go`; copy the listings through the table of `response-coded.md`.

With JWT there is no logout endpoint: the client drops the token and the contract says so under the `Auth:` line. With OIDC there is no login endpoint: the SPA signs in at the IdP and sends its token. JSON naming follows `conventions:`; the samples use snake_case.

## 5. Shared code (every model)

The 429 error is in the starter's `internal/errors/`; an older project adds it. The role constants and the DTOs are the same in every model:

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

// LoginRequest: username 3..50; password 8 characters to 72 bytes (bcrypt ignores every byte past 72, so a
// longer password is refused here instead of being compared on its first 72 bytes).
type LoginRequest struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Password string `json:"password" validate:"required,min=8,maxbytes=72"`
}

// LoginResponse is the body of a successful login.
type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"` // always "Bearer"
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}
```

The context helpers (`GetRole`, `BearerToken`), `RequireRoles` and `LoginLimiter` are in `shared.md` of the framework. The OIDC model keeps only `User` (with a `subject` column), `GetRole`, `BearerToken` and `RequireRoles`; its reference shows the differences.

## 6. Tests the task lists (`tests:`), with a fake repository, no database

1. Login with the right password: 200, `token_type` is `Bearer`, the user has the right role, no `password_hash` and no `$2a$` anywhere in the body.
2. Unknown user and wrong password: both 401 with the same `message`.
3. A 73-byte password, and one of 25 Lao letters (75 bytes): 422 from validation (never reaches bcrypt).
4. Protected route without a token: 401; with the token: 200 and `GetUserIDAsInt` returns the id.
5. Wrong role: 403; right role: 200.
6. A token that cannot be valid: signed with another secret or key (JWT, OIDC) or a random string (session): 401. An expired one: 401.
7. The 11th login attempt within a minute: 429 (JWT, session).
8. Session model: after logout the same token gives 401. OIDC model: a valid token whose subject has no local row gives 403.

`references/<model>.md` ends with the test file these came from, and `shared.md` of the framework has the `newServer` it calls; copy both and rename the fake.

## 7. Standards check items for this task

The model named in the plan matches the one implemented; `Auth` sets `user_id` and `role` and adds `actor_id`; both login failures share one body; no password, hash, token or failed username in any log line (grep the diff for `Password`, `token`, `Username` inside `zap.`); `JWT_SECRET` or `OIDC_*` checked at startup; `RequireRoles` fails closed; an inactive account is refused; the limiter is mounted on login; `GET /auth/profile` reads the row; the `tests:` of section 6 exist and run in `verify:`; the contract's `Auth:` line and `Who:` lines match the routes.
