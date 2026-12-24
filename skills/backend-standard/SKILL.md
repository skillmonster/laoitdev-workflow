---
name: backend-standard
description: >-
  The hub skill for Go + Fiber backends: layering (handler → service → repository), package layout, Effective Go naming, the new-module checklist, and the bootstrap procedure with starter files in assets/. Has a Fiber version router: read go.mod, then only references/v2.md or v3.md. Use it whenever you structure a Go backend, decide which layer logic belongs in, place or reuse a shared helper, scaffold a project, set up config, DB or middleware, add a module, or check layer boundaries, even when the user only says "where should this go", "clean architecture", "set up Fiber" or names a handler, service or repository. All other backend-* skills build on it.
---

# Backend Standard (Go + Fiber)

The organizing idea: **each layer has one job, and dependencies point in one direction.** When logic
lands in the right layer, endpoints stay small, business rules stay testable, and swapping the
database or transport never ripples outward. Most backend bugs trace back to a layer doing something
that belongs to another.

This skill owns layers, layout, and bootstrap. Everything else lives in sibling skills:

- **backend-mysql** or **backend-postgres** — Squirrel queries, schema, migrations, transactions.
  Pick by engine: `backend-postgres` when `AGENTS.md` has `Database: postgres` or `go.mod` requires
  `github.com/jackc/pgx`; otherwise `backend-mysql`. Read only the one that applies.
- **backend-request-response** — DTOs, nested relations, custom types, response helpers
- **backend-error-validation** — typed errors, status codes, request validation
- **backend-logging** — structured logging with zap
- **backend-crud** — implement Create/Read/Update/Delete/List endpoints end-to-end
- **backend-file-upload** — multipart upload, S3 integration

---

## Fiber version router — read before writing handlers

This skill supports Fiber **v2** and **v3**. The module's major decides which rules apply. Sibling skills (`backend-crud`, `backend-error-validation`, `backend-file-upload`, `structured-logging`) show the v2 shape; the file below says whether to copy that shape or rewrite it.

1. Take the major from `Resolved stack` in `00-brief.md` when it names Fiber. Otherwise read the require line in `go.mod`.
2. Read the matching file **before writing any Fiber code**, and do not read the other one:

| `go.mod` | Read | Starter files |
|---|---|---|
| `github.com/gofiber/fiber/v2` | `references/v2.md` | `assets/` |
| `github.com/gofiber/fiber/v3` | `references/v3.md` | version-neutral files in `assets/`, Fiber files in `assets/v3/` |
| no `go.mod` yet (a new module) | `references/v3.md` | same as v3. Set the `go` line as "Go version" says |
| both majors, or any other major | Stop. Report the require line and ask which rules to follow. |

3. A project's `conventions:` in `AGENTS.md` and its existing handlers outrank this skill. Do not change the Fiber major, and do not rewrite existing handlers onto the other major, as a side effect of a task.

---

## Go version

Latest stable is **1.27.3** (released 2026-10-19).

- A new module sets its `go` line to the newest version the local toolchain runs (`go version`), 1.27.3 when it has it. When the toolchain is older, use that version and record the gap in the plan header's `Version gaps`; never set a `go` line the local `go` cannot build.
- An existing module keeps the `go` line it already has. Do not bump it as a side effect of a task.
- Fiber v3's own module requires Go 1.26 or newer. A Fiber v2 module may stay on an older `go` line.

---

## The three layers

Dependencies flow **one way**. A layer may call the layer below it, never the layer above.

```
Handler  →  Service  →  Repository  →  Database
(HTTP)      (rules)     (SQL only)
```

**Handler** — the HTTP boundary. Parse and validate the request, pull context (auth user, etc.),
call one service method, format the response. No business rules, no SQL. If a handler is making
decisions about *what should happen*, that decision belongs in the service.

**Service** — the business logic. Orchestrate repositories, enforce rules (exists checks, duplicate
checks, cascade rules), manage transactions. The only layer that decides *what is allowed* and *in
what order*. Owns the security boundary: logs raw errors and returns **typed, user-safe errors** —
never a raw SQL error — to the handler. See backend-error-validation.

**Repository** — database access only. Build queries with Squirrel, execute, scan into models,
return. No business logic and **no logger** — a repository reports problems by returning an error to
the service. Keeping the repo logger-free stops logging from being scattered across layers.

### Why one-directional flow matters

Because the repository knows nothing about HTTP and the service knows nothing about Fiber, you can
unit-test business rules with a fake repository, and you can change response shapes without touching
a query. When someone puts a `c.JSON(...)` in a service or a business `if` in a handler, that
property breaks — flag it.

---

## Folder / package layout

The executable entrypoint lives under `cmd/{app}/main.go`, never as a standalone `main.go` at the
repo root. `main` is a thin **composition root**: it wires config, logger, DB, middleware, and
routes — no business logic. Everything else lives under `internal/`, grouped by **layer**:

```
{module}/
  cmd/
    api/main.go              entrypoint — composition root only
  internal/
    errors/errors.go         typed errors: status + code + safe message (backend-error-validation)
    config/config.go         typed env config
    database/db.go           *sql.DB pool + ping, ErrInfo (driver error without row values)
    middleware/
      request_id.go          X-Request-Id: keep a UUID, else mint one
      logging.go             request logging
      recover.go             panic recovery
      auth.go                auth middleware (stub in assets — replace)
    utils/
      response.go            FlatSuccessObject / FlatSuccess / FlatSuccessArray (success envelope only)
      errors.go              ErrorHandler (the one error body, set in fiber.Config) + HandleError
      validate.go            NewValidator / ValidateRequest (typed 422 with errors[])
      pagination.go          ParsePagination / NewPageMeta
      context.go             GetUserIDAsInt / GetUserIDAsString (+ your getters)
      logging.go             Logger(ctx) / ErrField / ActorField: the structured-logging contract in zap
      request.go             shared request parsing: PathID, query/body field helpers, Optional[T]
    handlers/                HTTP handlers        — user_handler.go, product_handler.go
    service/                 business logic       — user_service.go, product_service.go
    repository/              database access      — user_repository.go, product_repository.go
    models/                  DTOs + entities      — user.go, product.go
    routes.go                central route registration
  migrations/
    001_init.sql
```

Keep `config/`, `database/`, `middleware/`, `utils/` free of business rules — shared plumbing every
feature reuses. Name files by entity and layer (`user_service.go`), so a feature reads as
`user_handler.go` → `user_service.go` → `user_repository.go` → `models/user.go`.

**A feature that outgrows its layer gets a subpackage.** When one feature has more than about 10
code files in one layer folder, move them into a subpackage of that layer, along with their tests:
`internal/service/dashboard_*.go` → `internal/service/dashboard/`. Other layers stay flat until
they cross the line too. A subpackage never imports its parent layer package (`service/dashboard`
must not import `service`). If it needs something from there, move that piece into the
subpackage or into `models`. The import goes one way only: the parent may import the subpackage.
The 10-file line is our own rule. Go doesn't set one.

DTOs, entity structs, response DTOs, and constants for an entity all live in one file:
`internal/models/{entity}.go`.

---

## New project

No `go.mod` or `cmd/api` yet? Read `references/bootstrap.md` (bootstrap order, starter files in `assets/`, checklist) before writing code. Otherwise skip it.

## Middleware order

Order matters — request id and logging outermost so every request gets its one line (a panic unwinds through an inner logger without a line), recovery next, auth on protected groups:

```go
app.Use(middleware.RequestID())            // adopt an X-Request-Id that is a UUID, else generate one
app.Use(middleware.RequestLogger(logger))  // one line per request, request logger into ctx
app.Use(middleware.Recover())              // catch panics → 500, logged through the request logger
app.Use(helmet.New())                      // security headers (nosniff, frame, referrer); free
app.Use(cors.New(cors.Config{AllowOrigins: cfg.CORSAllowOrigins})) // the SPA's origin; CORS_ALLOW_ORIGINS, v3 takes []string
// public routes here
api := app.Group("/api/v1", middleware.Auth()) // protected group; Auth adds actor_id to the request logger
```

---

## Effective Go conventions

- **Naming** — Exported `MixedCaps` (`GetByID`), unexported `mixedCaps` (`buildQuery`), interfaces
  take the `-er` suffix, getters read `obj.Owner()` not `obj.GetOwner()`, packages are short and lowercase.
- **Slices** — initialize with `make([]T, 0)`, not `var s []T`. Non-nil, JSON-encodes to `[]` not `null`.
- **Pointers vs values** — required fields are values; optional/nullable fields are pointers. If it
  can be `NULL` in the DB or absent in the payload, it's a pointer. Drives model shape, validation
  tags, and JSON output — see backend-request-response.
- **Errors** — check every error explicitly, never `panic` in library code. Repositories wrap with
  `%w` for propagation; services translate to typed, user-safe errors before returning upward.
- **Defer** — defer cleanup right after acquiring the resource (`rows.Close()`, `tx.Rollback()`).
- **Nil checks** — check pointers before dereferencing.

---

## Adding a new module — checklist

Build bottom-up so each layer compiles against something real:

1. **Model** — `internal/models/{entity}.go` (DTOs + entity, values vs pointers, `json`+`db` tags)
2. **Repository** — `internal/repository/{entity}_repository.go` (Squirrel, no logger)
3. **Service** — `internal/service/{entity}_service.go` (exists/duplicate checks, typed errors)
4. **Handler** — `internal/handlers/{entity}_handler.go` (thin HTTP layer)
5. **Routes** — register in `internal/routes.go`
6. **Docs** — Swagger/OpenAPI annotations
7. **Tests** — per layer

For the concrete code of steps 1–5, use **backend-crud**.

## Context extraction

Handlers read request context through typed helpers in `internal/utils`, not raw `c.Locals(...).(T)`:

```go
userID, err := utils.GetUserIDAsInt(c) // warns through the request logger itself
if err != nil {
    return errors.Unauthorized("authentication required") // typed 401, written by ErrorHandler
}
```

Add project-specific getters (`GetTenantID`, `GetRole`, …) alongside it in `internal/utils`.

## Testing

- **Service** — unit tests with a fake/mock repository (most tests live here).
- **Repository** — integration tests against a real (or containerized) database.
- **Handler** — tests with a mocked service, asserting status codes and response shape.
- Table-driven tests, named by behavior: `TestCreateUser_DuplicateEmail`.

### Where test files go

Go's own rule (go.dev/doc/code#Testing, pkg.go.dev/testing): a test is a `_test.go` file in the
**same directory** as the code it tests. Go has no official `test/` folder.

| Test | File | Package |
|---|---|---|
| Unit test of `x.go` | `x_test.go` next to it: `internal/service/user_service.go` → `internal/service/user_service_test.go` | `service` (same package) when it needs unexported code; else `service_test` |
| Handler (mocked service, `app.Test`) | `internal/handlers/user_handler_test.go` | `handlers_test` |
| Repository against a real DB | `internal/repository/user_repository_test.go`, first line `//go:build integration` | `repository` |
| Whole router through HTTP (route wiring, middleware order) | next to the code that builds the router, `//go:build integration` when it needs a DB | that package |
| Fixtures (JSON, SQL, golden files) | `testdata/` inside the package directory; the go tool ignores that folder | — |
| Fakes and helpers shared by 2+ packages | `internal/testutil/` (a normal package; only `_test.go` files import it) | `testutil` |

Rules:
- One code file, one test file: `board_handler.go` → `board_handler_test.go`. Put each case in a
  `t.Run` subtest inside that file. Don't start a new file per case (`board_patch_test.go`,
  `board_order_test.go`, …). A file with no matching code file is wrong.
- Default to the black-box package (`service_test`). Use the same package (`service`) only when
  the test needs unexported code.
- Never put tests in `cmd/api`. `main` only wires, so there is nothing there to test. Tests in
  `package main` can't be imported or split up, and the folder fills up with every feature's HTTP
  tests. If a test needs the full app, move the app builder (`newApp`, routes) out of `main` into
  an `internal/` package and test it there.
- Gate integration tests one way: `//go:build integration` plus one env var
  (`TEST_DATABASE_URL`) that each test skips on when it's empty. `go test ./...` runs unit tests
  only. `go test -tags integration ./...` runs everything.
- No top-level `test/`, `tests/`, `smoke/` or `__tests__/` folder for Go. (`golang-standards/project-layout`
  allows `/test`, but says it is not an official standard; we don't use it.)

---

## Shared helpers — reuse before you write

Handlers, services and repositories each share one Go package, so an unexported function in one
file can be called from every other file in that package. That compiles, hides duplication, and
couples features to each other. Rules:

- **Search first.** Before writing any function that is not specific to the feature (parsing a
  path, query or body value, pagination, id or date handling, mapping), run `rg -n -i` with two or
  three synonyms over `internal/utils` and the sibling files of the same layer. Reuse it, or extend
  it in place.
- **Where it lives.** Used by more than one file → `internal/utils/`, in a file named for the
  concern (`request.go`, `pagination.go`). Never in the handler, service or repository file of the
  first feature that needed it. Used by exactly one file → unexported in that file.
- **No cross-file calls to private helpers.** A handler never calls an unexported function defined
  in another handler file. Move it to `utils` and update its callers.
- **One helper per job.** Parsers that differ only by a limit are one function with a parameter
  (`utils.PathID(raw, max)`), not `adjustmentPathID`, `purchasePathID` and `promotionPathID`.
- **Name by what it provides.** Do not add new packages called `util`, `common` or `helper`; a new
  shared package is named for its job (`pagination`, `money`).
- **Check mechanically.** Put `golangci-lint run` with `dupl` (duplicate code) and `depguard`
  (forbidden imports) in the project's `verify:` command, so a duplicate fails the build instead of
  waiting for a review.

---

## Layer-boundary smells to catch in review

| Smell | Why it's wrong | Fix |
|---|---|---|
| Raw SQL string in a repository | Unchecked text, copied by the next query | Squirrel; `references/squirrel-recipes.md` |
| SQL or Squirrel in a handler/service | DB access is the repository's job | Move to repository |
| Business `if` / rule in a handler | Handlers only marshal HTTP | Move to service |
| `c.JSON` / Fiber types in a service | Services know nothing about transport | Return data/error; let handler format |
| Logger in a repository | Logging is centralized in service/handler | Return the error; service logs it |
| Raw `err` / SQL text returned to client | Leaks schema, a security risk | Service returns a typed, user-safe error |
| Row read or changed by id alone where the contract's `Who:` says `own` | IDOR: any caller reaches any row | Owner id from `utils.GetUserIDAsInt` in the WHERE (or a role check in middleware) |
| Required field typed as pointer | Breaks validation and intent | Value for required, pointer for optional |
| Handler calls an unexported helper defined in another handler file | Hidden coupling; one Go package makes it compile | Move it to `utils`, update the callers |
| Two helpers that differ only by a constant or a name | Copies drift apart | One function with a parameter |
| Handler reads body, query or path input and skips `ValidateRequest` | Unvalidated input reaches the service | Bind into a DTO and validate (backend-error-validation) |
