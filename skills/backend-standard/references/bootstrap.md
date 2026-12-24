# Bootstrap a new Go + Fiber project

Read this only when the repo has no `go.mod` or no `cmd/api` yet. It was moved out of `SKILL.md` unchanged. `assets/` below is the folder next to `SKILL.md` (`../assets/` from this file).

## Bootstrap order

Set things up bottom-up so each piece has what it depends on:

1. **Module** — `go mod init {module-path}`, then set the `go` line as `SKILL.md` "Go version" says (the newest the local toolchain runs). Install the Fiber major the version router selected (`github.com/gofiber/fiber/v2` or `github.com/gofiber/fiber/v3`), plus:
   `go get github.com/Masterminds/squirrel go.uber.org/zap github.com/go-playground/validator/v10`, plus the driver for the
   engine: `github.com/go-sql-driver/mysql` (MySQL) or `github.com/jackc/pgx/v5` (Postgres).
   Fiber v3 requires Go 1.26 or newer. An existing module keeps its `go` line.
2. **Config** — load env into a typed struct (`internal/config/config.go`), including `APP_ENV` and `LOG_LEVEL`.
3. **Logger** — construct the zap logger once in `main` with `newLogger(cfg)` (contract keys `time`/`message`, UTC, `service` and `env` on every line, no stack traces), inject it everywhere. See `structured-logging` `references/go.md` and backend-logging.
4. **Database** — open the pool, set limits, ping (`internal/database/db.go`).
5. **Errors and utils** — typed errors (`internal/errors/`), then the one `ErrorHandler`, response,
   pagination, validation, request parsing, logging and context helpers (`internal/utils/`). Every
   endpoint uses these, so they exist before any feature.
6. **Middleware** — request id, request logging (the request logger goes into the context), recovery, and an auth stub to replace.
7. **App wiring** — build the Fiber app, register middleware, mount routes in `cmd/api/main.go`.
   Keep `main` a thin composition root: wire deps and start the server — nothing more.
8. **First migration** — create the initial table (`migrations/001_init.sql`; see backend-mysql or backend-postgres).
9. **First module** — add one resource with backend-crud to prove the stack end-to-end.

## Bundled starter files

`assets/` contains generic, domain-free versions of every plumbing file, written for Fiber v2.
Copy into the new project and replace `{module}` import paths with your actual Go module path, or run `<plugin-root>/tools/scaffold-be.sh <target dir> <module path> <v2|v3> <mysql|postgres>`, which does both.
On v3, copy `internal/config`, `internal/database`, and `migrations` from `assets/`, and copy the
Fiber files from `assets/v3/` (same relative paths) instead of the copies in this table:

| File (v2) | v3 file | Provides |
|---|---|---|
| `assets/cmd/api/main.go` | `assets/v3/cmd/api/main.go` | Fiber app, logger + config + DB wiring, middleware order, route mount |
| `assets/internal/config/config.go` | same file | `Config` struct + `Load()` from env with defaults |
| `assets/internal/database/db.go` | same file | `Connect(cfg)` → `*sql.DB` with pool limits + ping, `ErrInfo(err)` for `utils.ErrField` (MySQL). Postgres: copy `db_postgres.go` as `db.go` and `db_postgres_test.go` as `db_test.go`, set `DB_PORT=5432` |
| `assets/internal/middleware/auth.go` | `assets/v3/internal/middleware/auth.go` | **stub** — replaced by the model `backend-auth` picks (JWT, session or OIDC), in its own task |
| `assets/internal/middleware/request_id.go` | `assets/v3/internal/middleware/request_id.go` | `RequestID()`: keeps an inbound `X-Request-Id` only when it is a UUID (test beside it) |
| `assets/internal/middleware/logging.go` | `assets/v3/internal/middleware/logging.go` | request logging: one line per request (`event: http.request`, route pattern, `status`, `duration_ms`, level by status), request logger with `request_id` into the context |
| `assets/internal/middleware/recover.go` | `assets/v3/internal/middleware/recover.go` | panic recovery middleware (panic logged through `ErrField`) |
| `assets/internal/utils/logging.go` | `assets/v3/internal/utils/logging.go` | `Logger(ctx)`, `WithLogger`, `ErrField`, `ActorField`: the `structured-logging` contract in zap |
| `assets/internal/errors/errors.go` | same file | typed errors with status, code and safe message; `EntityNotFound`, `EntityExists`, `NewValidationError`, `NewBusinessError`, `Unauthorized`, `Forbidden`, `NewInternalError` |
| `assets/internal/utils/errors.go` | `assets/v3/internal/utils/errors.go` | `ErrorHandler` (the one error body, set in `fiber.Config`) and `HandleError(c, err)` |
| `assets/internal/utils/response.go` | `assets/v3/internal/utils/response.go` | `FlatSuccessObject` / `FlatSuccessCreated` / `FlatSuccess` / `FlatSuccessArray` (success only) |
| `assets/internal/utils/pagination.go` | `assets/v3/internal/utils/pagination.go` | `ParsePagination` (typed 422 out of range or non-numeric), `NewPageMeta` (camelCase keys) |
| `assets/internal/utils/validate.go` | `assets/v3/internal/utils/validate.go` | `NewValidator`, `ValidateRequest` (typed 422 with `errors[]`) |
| `assets/internal/utils/request.go` | `assets/v3/internal/utils/request.go` | `Optional[T]` (absent vs null vs value), `PathID` |
| `assets/internal/utils/context.go` | `assets/v3/internal/utils/context.go` | `GetUserIDAsInt/AsString` (extend with project getters) |
| `assets/migrations/001_init.sql` | same file | example initial migration (InnoDB, utf8mb4). Postgres: copy `001_init_postgres.sql` as `001_init.sql` |

**Replace, don't keep as-is:**
- **`middleware/auth.go`** — stub reads a header and stuffs a fake user id into `c.Locals`. Replace
  with real token verification in the auth task (`backend-auth` holds the three models). The *interface* (put user id on context so `utils.GetUserIDAsInt`
  can read it) is the stable contract; the verification is yours.
- **`config.go`** — add the env vars your app actually needs; DB + server fields are the floor.
- **`context.go`** — add `GetTenantID`, `GetRole`, etc. following the `GetUserIDAsInt` pattern.

## Bootstrap checklist

- [ ] `go mod init` + dependencies installed
- [ ] Config loads from env with sane defaults
- [ ] zap logger constructed once with `newLogger(cfg)`, injected (not global)
- [ ] DB pool opened with limits + ping on startup
- [ ] `errors` typed errors and `utils` ErrorHandler/response/pagination/validate/request/context/logging helpers in place; `fiber.Config.ErrorHandler` set; no handler or middleware writes an error body itself
- [ ] Request id + request-logging + recovery middleware registered, in that order
- [ ] One request line and one error line from the running app pass the `structured-logging` checklist (`request_id`, `err` object, `service`, `env`, ISO time)
- [ ] Auth stub replaced with real verification (the `backend-auth` task; until then the scaffold's report lists it under Open questions)
- [ ] `001_init.sql` applied
- [ ] One module built with backend-crud and hitting the DB
- [ ] `/health` returns 200
