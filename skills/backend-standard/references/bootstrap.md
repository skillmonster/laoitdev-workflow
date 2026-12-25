# Bootstrap a new Go project

Read this only when the repo has no `go.mod` or no `cmd/api` yet. `assets/` below is the folder next to `SKILL.md` (`../assets/` from this file).

## Bootstrap order

Set things up bottom-up so each piece has what it depends on:

1. **Module** — `go mod init {module-path}`, then set the `go` line as `SKILL.md` "Go version" says (the newest the local toolchain runs). Install the one framework the router selected (`github.com/gofiber/fiber/v3` or `github.com/labstack/echo/v5`), plus:
   `go get github.com/Masterminds/squirrel go.uber.org/zap github.com/go-playground/validator/v10`, plus the driver for the
   engine: `github.com/go-sql-driver/mysql` (MySQL) or `github.com/jackc/pgx/v5` (Postgres).
   An existing module keeps its `go` line.
2. **Config** — load env into a typed struct (`internal/config/config.go`), including `APP_ENV` and `LOG_LEVEL`.
3. **Logger** — construct the zap logger once in `main` with `newLogger(cfg)` (contract keys `time`/`message`, UTC, `service` and `env` on every line, no stack traces), inject it everywhere. See `structured-logging` `references/go.md` and backend-logging.
4. **Database** — open the pool, set limits, ping (`internal/database/db.go`).
5. **Errors and utils** — typed errors (`internal/errors/`), then the one `ErrorHandler`, response,
   pagination, validation, request parsing, logging and context helpers (`internal/utils/`). Every
   endpoint uses these, so they exist before any feature.
6. **Middleware** — request id, request logging (the request logger goes into the context), recovery, and an auth stub to replace.
7. **App wiring** — build the app, register middleware, mount routes in `cmd/api/main.go`.
   Keep `main` a thin composition root: wire deps and start the server — nothing more.
8. **First migration** — create the initial table (`migrations/001_init.sql`; see backend-mysql or backend-postgres).
9. **First module** — add one resource with backend-crud to prove the stack end-to-end.

## Bundled starter files

`assets/common/` holds the files that know no web framework; `assets/fiber-v2/`, `assets/fiber-v3/` and `assets/echo-v5/`
hold one full set each of the files that do; `assets/response/classic/` and `assets/response/coded/` hold the errors and
answers of one response standard each. A project gets `common`, one framework and one response standard, never files of two. Run
`<plugin-root>/tools/scaffold-be.sh <target dir> <module path> <fiber-v2|fiber-v3|echo-v5> <mysql|postgres> [classic|coded]` (default `classic`), which copies them, picks the
database files and replaces `{module}`. The starter is the same for both architectures: it has no feature yet.

| `assets/common/` | Provides |
|---|---|
| `internal/config/config.go` | `Config` struct + `Load()` from env with defaults |
| `internal/database/db.go` | `Connect(cfg)` → `*sql.DB` with pool limits, timeouts + ping, `ErrInfo(err)` for `utils.ErrField` (MySQL). Postgres: `db_postgres.go` (`*pgxpool.Pool`, connect timeout, `statement_timeout`) becomes `db.go`, `db_postgres_test.go` becomes `db_test.go`, and the defaults of `DB_PORT` and `DB_USER` become `5432` and `postgres` |
| `internal/utils/validate.go` | `NewValidator`, `ValidateRequest` (typed 422 with `errors[]`, field names from the binding tags; a NUL or broken UTF-8 in any string is a 422; the `maxbytes` tag) |
| `internal/utils/like.go` | `LikeContains`: the escaped pattern of a search filter |
| `internal/utils/request.go` | `Optional[T]` (absent vs null vs value), `PathID` |
| `migrations/001_init.sql` | example initial migration (InnoDB, utf8mb4). Postgres: `001_init_postgres.sql` becomes `001_init.sql` |

| `assets/<framework>/` | Provides |
|---|---|
| `cmd/api/main.go` | the app: logger, config and DB wiring, middleware order, timeouts, body limit, graceful shutdown, route mount |
| `internal/middleware/auth.go` | **stub** — replaced by the model `backend-auth` picks (JWT, session or OIDC), in its own task |
| `internal/middleware/request_id.go` | `RequestID()`: keeps an inbound `X-Request-Id` only when it is a UUID (test beside it) |
| `internal/middleware/logging.go` | one line per request (`event: http.request`, route pattern, `status`, `duration_ms`, level by status), request logger with `request_id` into the context |
| `internal/middleware/recover.go` | panic recovery (panic logged through `ErrField`) |
| `internal/utils/logging.go` | `Logger(ctx)`, `WithLogger`, `ErrField`, `ActorField`, `StatusOf`: the `structured-logging` contract in zap |
| `internal/utils/pagination.go` | `ParsePagination` (typed 422 out of range or non-numeric), `NewPageMeta` (camelCase keys) |
| `internal/utils/context.go` | `GetUserIDAsInt/AsString` (extend with project getters) |

| `assets/response/<standard>/` | Provides |
|---|---|
| `internal/errors/errors.go` | typed errors with status, code and safe text; the constructors are in the reference of the standard (`response-classic.md`, `response-coded.md`) |
| `internal/errors/codes.go` | `coded` only: the registry and the common codes (test beside it) |
| `internal/utils/errors.go` | `ErrorHandler` (the one error body, set in `main`) and `HandleError(c, err)` |
| `internal/utils/response.go` | the `FlatSuccess*` helpers (success only) |
| `internal/utils/validate_as.go` | `coded` only: `ValidateAs`, a 422 with the code of the module |

The files of `common` and of a framework serve both standards, so they answer only through `apperr.Internal()`,
`apperr.Unauthenticated()` and `apperr.NewValidationError(fields...)`, which both define.

**Replace, don't keep as-is:**
- **`middleware/auth.go`** — stub reads a header and stuffs a fake user id into the framework context. Replace
  with real token verification in the auth task (`backend-auth` holds the three models). The *interface* (put user id on context so `utils.GetUserIDAsInt`
  can read it) is the stable contract; the verification is yours.
- **`config.go`** — add the env vars your app actually needs; DB + server fields are the floor. Raise the default of
  `HTTP_BODY_LIMIT_MB` (4) when the app accepts larger uploads.
- **`context.go`** — add `GetTenantID`, `GetRole`, etc. following the `GetUserIDAsInt` pattern.

## Bootstrap checklist

- [ ] `go mod init` + dependencies installed
- [ ] Config loads from env with sane defaults
- [ ] zap logger constructed once with `newLogger(cfg)`, injected (not global)
- [ ] DB pool opened with limits + ping on startup
- [ ] `errors` typed errors and `utils` ErrorHandler/response/pagination/validate/request/context/logging helpers in place; `ErrorHandler` set in `main`; no handler or middleware writes an error body itself
- [ ] Request id + request-logging + recovery middleware registered, in that order
- [ ] One request line and one error line from the running app pass the `structured-logging` checklist (`request_id`, `err` object, `service`, `env`, ISO time)
- [ ] Auth stub replaced with real verification (the `backend-auth` task; until then the scaffold's report lists it under Open questions)
- [ ] `001_init.sql` applied
- [ ] One module built with backend-crud and hitting the DB
- [ ] `/health` returns 200
