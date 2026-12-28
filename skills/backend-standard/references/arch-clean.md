# Architecture: clean

Layers: handler → service → repository. Read this file when `SKILL.md` ("Architecture router") selects `clean`; do not read `arch-package.md`. The samples of the sibling skills are written for this layout, so copy their paths as they are.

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

Because the repository knows nothing about HTTP and the service knows nothing about the web framework, you can
unit-test business rules with a fake repository, and you can change response shapes without touching
a query. When someone puts a `c.JSON(...)` in a service or a business `if` in a handler, that
property breaks — flag it.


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
    errors/codes*.go         only with `Response: coded`: the registry of every code
    config/config.go         typed env config
    database/db.go           *sql.DB pool + ping, ErrInfo (driver error without row values)
    middleware/
      request_id.go          X-Request-Id: keep a UUID, else mint one
      logging.go             request logging
      recover.go             panic recovery
      auth.go                auth middleware (stub in assets — replace)
    utils/
      response.go            FlatSuccessObject / FlatSuccessCreated / FlatSuccess / FlatSuccessNoContent (success only)
      errors.go              ErrorHandler (the one error body, set in main) + HandleError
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
