# Auth with `Architecture: package`

The listings of this skill name the files of `clean`. Copy them, then apply this table; nothing else changes. `tools/test-starters.sh` does exactly this for the session model on every framework.

| Listing | File and package here | Rename |
|---|---|---|
| `internal/models/auth.go` | `internal/auth/auth.go`, `package auth` | |
| `internal/service/auth_service.go` | `internal/auth/service.go`, `package auth` | `AuthRepository` → `Repository`, `AuthService` → `Service`, `NewAuthService` → `NewService`; drop `models.` and its import |
| `internal/repository/user_repository.go` | `internal/auth/sql.go`, `package auth` | `UserRepository` → `repository`; the constructor is `func NewRepository(db ...) Repository`, exported because `main` calls it; drop `models.` |
| `internal/middleware/auth.go` | the same file | `models.User` → `auth.User`; imports `internal/auth` |
| token helpers, `auth_context.go`, `roles.go`, `login_limit.go` | the same files | |
| `internal/handlers/auth_handler.go` | `internal/server/auth.go`, `package server` | no `AuthHandler` and no constructor: methods of `Server`. `RegisterPublic` → `authPublicRoutes`, `Register` → `authRoutes`, `Login` / `Logout` / `Profile` → `login` / `logout` / `profile`, `h.service` → `s.auth`, `h.validate` → `s.validate`, `models.` → `auth.` |
| `internal/routes.go` | not copied: `Install` in `internal/server/server.go` | see below |
| `auth_server_test.go`, `auth_handler_test.go` | `internal/server/auth_server_test.go`, `internal/server/auth_test.go`, `package server` | `models.` → `auth.`; `service.NewAuthService` → `auth.NewService`; `h := handlers.NewAuthHandler(svc, v)` → `s := New(v, svc)`, then `s.authPublicRoutes, s.authRoutes` go to `newServer` |

The one exception to "a `Service` holds the pool" is on purpose: auth keeps the `Repository` interface, because its eight checks run with a fake. `auth` imports no other subject, `middleware` or `server`.

- **`Server`** gets a field `auth *auth.Service` and `New` a parameter for it.
- **`Install`** gets two lines. Before the protected group: `s.authPublicRoutes(app.Group("/api/v1"))` (not in the OIDC model). After it: `s.authRoutes(api)`. The `/admin` group of `Register` is added with the first admin route, not empty.
- **`main`** (the "Wiring" of the model): `auth.NewService(auth.NewRepository(db), ...)`, then `server.New(validate, authSvc).Install(app, <the model's middleware.Auth(...)>)`; the session model also starts `SweepExpired` there.
- **Integration test** `internal/auth/service_integration_test.go` against a real database: sign in, an inactive account, an expired session. The fake cannot see a filter that is missing in the SQL.
