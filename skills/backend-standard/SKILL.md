---
name: backend-standard
description: >-
  The hub skill for Go backends on Fiber (v2, v3) or Echo v5. Three routers: the web framework from go.mod, and from AGENTS.md the architecture (clean: handler → service → repository; package: one Go package per business subject) and the response standard (classic: general error words; coded: a registry of 7-digit codes); each names the one reference to read. Holds the shared rules: Effective Go naming, middleware order, where tests go, helper reuse, boundary smells, and the bootstrap procedure with starter files in assets/. Use it whenever you structure a Go backend, decide where logic belongs, place or reuse a shared helper, scaffold a project, set up config, DB or middleware, add a module, or check layer boundaries, even when the user only says "where should this go", "clean architecture", "package by feature", "set up Fiber", "set up Echo" or names a handler, service or repository. All other backend-* skills build on it.
---

# Backend Standard (Go)

The organizing idea: **each piece of code has one job, and dependencies point in one direction.** Three choices are
made once per project and never mixed inside it: the **web framework**, the **architecture** and the **response
standard**. They are independent: each works with every one of the others, and SQL, logging and validation are the same in all.

This skill owns the three routers, the shared rules and bootstrap. Everything else lives in sibling skills:

- **backend-mysql** or **backend-postgres** — Squirrel queries, schema, migrations, transactions.
  Pick by engine: `backend-postgres` when `AGENTS.md` has `Database: postgres` or `go.mod` requires
  `github.com/jackc/pgx`; otherwise `backend-mysql`. Read only the one that applies.
- **backend-request-response** — DTOs, nested relations, custom types, response helpers
- **backend-error-validation** — typed errors, status codes, request validation
- **backend-logging** — structured logging with zap
- **backend-crud** — implement Create/Read/Update/Delete/List endpoints end-to-end
- **backend-auth** — login, tokens, role gate
- **backend-file-upload** — multipart upload, S3 integration

---

## Framework router: read before writing HTTP code

| `go.mod` requires | Name | Read | Samples in sibling skills | Starter files |
|---|---|---|---|---|
| `github.com/gofiber/fiber/v3` | `fiber-v3` | `references/fiber-v3.md` | `http-fiber` files | `assets/common/` + `assets/fiber-v3/` + `assets/response/` |
| `github.com/labstack/echo/v5` | `echo-v5` | `references/echo-v5.md` | `http-echo` files | `assets/common/` + `assets/echo-v5/` + `assets/response/` |
| `github.com/gofiber/fiber/v2` | `fiber-v2` | `references/fiber-v2.md`, then `fiber-v3.md` through its table | `http-fiber` files through the same table | `assets/common/` + `assets/fiber-v2/` + `assets/response/` |
| no `go.mod` yet | the answer `/project-scaffold` got; `fiber-v3` when nobody was asked | as above | as above | as above |
| two of them, Echo v4, or another major | | Stop. Report the require lines and ask which rules to follow. | | |

- `bash <plugin-root>/tools/check-framework.sh <repo>` prints the name, and fails on an import of another framework
  or on a call that means something else on Echo. Run it before you finish any change to Go code.
- **Never mix.** Read no reference, sample or starter of another framework, and never translate one by hand: `c.Get`,
  `c.Set` and `c.Path` exist on both and mean different things.
- `Resolved stack` in `00-brief.md` names the framework when there is a plan. A project's `conventions:` and its
  existing handlers outrank this skill. Do not change the framework or its major, and do not rewrite existing
  handlers, as a side effect of a task.

## Architecture router: read before placing code

`Architecture:` in `AGENTS.md` decides. Read only the file it names.

| `Architecture:` | Read | Layout |
|---|---|---|
| `clean` | `references/arch-clean.md` | by layer: `handlers/`, `service/`, `repository/`, `models/` |
| `package` | `references/arch-package.md` | by subject: `internal/booking/` with its types, rules and SQL; HTTP in `internal/server/` |

No such line:

- The repo has `internal/handlers`, `internal/service` and `internal/repository` (or the same under other names) →
  `clean`. It has subject packages that hold both a service and its SQL → `package`. Say which one you found.
- It shows both, or neither, and has code → ask; never start a second layout beside the first.
- An empty repo → `clean`, unless the user chose.

**Which one for a new project.** `clean` when most of the work is create, read, update and list, with few rules, or when
the team already works this way. `package` when the project has several subjects with their own rules and states
(booking, payment, approval), or several people each owning a subject. Do not convert an existing project as part of a
feature.

## Response router: read before writing an answer or an error

`Response:` in `AGENTS.md` decides what every answer looks like. Read only the file it names.

| `Response:` | Read | An error |
|---|---|---|
| `classic` | `references/response-classic.md` | `{ "message": "user with this email already exists", "code": "CONFLICT" }` |
| `coded` | `references/response-coded.md` | `{ "code": "4090101", "message": "USER_EMAIL_ALREADY_EXISTS", "detail": "This e-mail is already in use." }` |

- `external`: somebody else designed this API and it follows neither. The clients adapt to it (`frontend-i18n` `references/api-external.md`).
  Go code of such an API keeps the errors and answers its handlers already have: read none of the two files, and bring in no
  `internal/errors`.
- No such line: `internal/errors/codes.go` exists → `coded`; anything else → `classic`. An empty repo → `classic`, unless the user chose.
- The samples of the sibling skills are written in `classic`. On `coded`, replace their calls by the table at the end of `response-coded.md`; a call that is left does not compile.
- `python3 <plugin-root>/tools/check-response.py <repo>` names the standard and fails on a mix or on an answer
  written by hand. Run it before you finish any change to Go code.
- **Which one for a new project.** `coded` when clients need to tell one rule from another (several clients, many business rules, texts in
  several languages, partners who integrate). `classic` when the kind of error is enough. Never convert an existing API as part of a feature:
  it breaks every client that reads `code` or shows `message`.

---

## Go version

Latest stable is **1.27.3** (released 2026-10-19).

- A new module sets its `go` line to the newest version the local toolchain runs (`go version`), 1.27.3 when it has it. When the toolchain is older, use that version and record the gap in the plan header's `Version gaps`; never set a `go` line the local `go` cannot build.
- An existing module keeps the `go` line it already has. Do not bump it as a side effect of a task.
- Fiber v3 requires Go 1.26 or newer, Echo v5 requires 1.25. A Fiber v2 module may stay on an older `go` line.

---

## New project

No `go.mod` or `cmd/api` yet? Read `references/bootstrap.md` (bootstrap order, starter files in `assets/`, checklist) before writing code. Otherwise skip it.

## Middleware order

Order matters: request id and logging outermost so every request gets its one line (a panic unwinds through an
inner logger without a line), recovery next, auth on protected groups. The starter's `main.go` has it in this order:

1. `middleware.RequestID()`: adopt an `X-Request-Id` that is a UUID, else generate one
2. `middleware.RequestLogger(logger)`: one line per request, request logger into the context
3. `middleware.Recover()`: panics become a 500, logged through the request logger
4. the framework's security headers, then its CORS with `CORS_ALLOW_ORIGINS`
5. public routes
6. the `/api/v1` group with `middleware.Auth()`, which adds `actor_id` to the request logger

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

## Context extraction

Handlers read request context through typed helpers in `internal/utils`, never by asserting a type on the framework context:

```go
userID, err := utils.GetUserIDAsInt(c) // warns through the request logger itself
if err != nil {
    return errors.Unauthorized("authentication required") // typed 401, written by ErrorHandler
}
```

Add project-specific getters (`GetTenantID`, `GetRole`, …) alongside it in `internal/utils`.

## Testing

- **Rules** — unit tests. `clean`: the service with a fake repository. `package`: the methods of the type. Most tests live here.
- **SQL** — integration tests against a real (or containerized) database.
- **Handler** — tests through the whole app, asserting status codes and response shape.
- Table-driven tests, named by behavior: `TestCreateUser_DuplicateEmail`.

### Where test files go

Go's own rule (go.dev/doc/code#Testing, pkg.go.dev/testing): a test is a `_test.go` file in the
**same directory** as the code it tests. Go has no official `test/` folder.

| Test | File | Package |
|---|---|---|
| Unit test of `x.go` | `x_test.go` next to it: `internal/service/user_service.go` → `internal/service/user_service_test.go` | `service` (same package) when it needs unexported code; else `service_test` |
| Handler, through the app | `internal/handlers/user_handler_test.go` (`package`: `internal/server/user_test.go`) | `handlers_test` (`server_test`) |
| SQL against a real DB | `internal/repository/user_repository_test.go` (`package`: `internal/user/service_integration_test.go`), first line `//go:build integration` | the same package |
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

In `clean` all handlers share one Go package (services and repositories too), and in `package` all of
`server/` does, so an unexported function in one file can be called from every other file in that package. That compiles, hides duplication, and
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

Both architectures; `arch-package.md` adds its own.

| Smell | Why it's wrong | Fix |
|---|---|---|
| Raw SQL string | Unchecked text, copied by the next query | Squirrel; `references/squirrel-recipes.md` |
| SQL or Squirrel in a handler/service | DB access is the repository's job | Move to the repository (`package`: `sql.go`) |
| Business `if` / rule in a handler | Handlers only marshal HTTP | Move to the service, or to a method of the type (`package`) |
| `c.JSON` or a framework type in a service | Services know nothing about transport | Return data/error; let handler format |
| Logger in a repository or `sql.go` | Logging is centralized in the service | Return the error; service logs it |
| Raw `err` / SQL text returned to client | Leaks schema, a security risk | Service returns a typed, user-safe error |
| Row read or changed by id alone where the contract's `Who:` says `own` | IDOR: any caller reaches any row | Owner id from `utils.GetUserIDAsInt` in the WHERE (or a role check in middleware) |
| Required field typed as pointer | Breaks validation and intent | Value for required, pointer for optional |
| Handler calls an unexported helper defined in another handler file | Hidden coupling; one Go package makes it compile | Move it to `utils`, update the callers |
| Two helpers that differ only by a constant or a name | Copies drift apart | One function with a parameter |
| Code or a call of another web framework | Compiles and misbehaves, or pulls in a second server | `tools/check-framework.sh`; the framework's own reference |
| An answer written by hand (`c.JSON` with `message` or `code`, a framework error), or a call of the other response standard | Leaves the one shape clients parse | `tools/check-response.py`; the helpers of the project's standard |
| Handler reads body, query or path input and skips `ValidateRequest` | Unvalidated input reaches the service | Bind into a DTO and validate (backend-error-validation) |
