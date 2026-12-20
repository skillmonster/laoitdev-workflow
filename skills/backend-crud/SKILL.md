---
name: backend-crud
description: >-
  Implement full CRUD endpoints (Create, Read-by-id, List with pagination/filters, Update, Delete)
  end-to-end across handler → service → repository in a Go + Fiber + Squirrel + MySQL or PostgreSQL backend. Covers
  the per-operation workflow, status codes, exists/duplicate checks, affected-row checks, soft vs
  hard delete, and nested-object scanning. Use this whenever you add, extend, or review an API
  endpoint that reads or writes a resource — "add a POST endpoint", "build the users list with
  filters", "implement update", "make a delete", "CRUD for products" — even if the user names only
  one operation or doesn't say "CRUD". Leans on backend-standard, backend-mysql or backend-postgres,
  backend-request-response, backend-error-validation, and backend-logging for the underlying rules.
---

# Backend CRUD Endpoints

## Fiber version

Samples in this skill and in `references/` are the Fiber **v2** shape (`*fiber.Ctx`, `c.BodyParser`, `fiber/v2`). `backend-standard` selects `references/v2.md` or `references/v3.md` from `go.mod`. Read that file before copying a sample. On v3, apply its substitution table (`*fiber.Ctx` → `fiber.Ctx`, `c.BodyParser` → `c.Bind().Body`). Do not read the other Fiber reference, and do not change a module's Fiber major.

This skill is the end-to-end recipe for building resource endpoints. It composes the conventions
defined elsewhere rather than repeating them — when a step touches a cross-cutting concern, follow
the linked skill:

- **backend-standard** — the handler → service → repository layering these steps follow
- **backend-mysql** or **backend-postgres** (whichever matches the project's engine; see backend-standard) —
  Squirrel queries, filters, transactions, `RowsAffected`. Samples use MySQL; on Postgres apply
  backend-postgres: `squirrel.Dollar` instead of `squirrel.Question`, and `RETURNING` instead of `LastInsertId()`
- **backend-request-response** — DTO shapes, values vs pointers, nested objects, response helpers
- **backend-error-validation** — typed errors, status codes, validation flow
- **backend-logging** — who logs at what level

Complete, copy-adaptable code is in `references/` (generic `user`/`product` entities).

## Operation map

| Operation | Route | Success | Body |
|---|---|---|---|
| Create | `POST /api/v1/{resource}` | **201** | single object |
| Get by id | `GET /api/v1/{resource}/{id}` | **200** | single object |
| List | `GET /api/v1/{resource}?page=1&page_size=20` | **200** | array + pagination meta |
| Update | `PUT /api/v1/{resource}/{id}` | **200** | single object |
| Delete | `DELETE /api/v1/{resource}/{id}` | **200** or **204** | none / confirmation |

Build a resource bottom-up (model → repository → service → handler → route), per the module
checklist in backend-standard.

## Create (POST → 201)

1. **DTO** — `Create{Entity}Request`, required=value, optional=pointer, validation tags.
2. **Repository** — `Create(ctx, entity) (int, error)`: Squirrel `INSERT`, return `LastInsertId()` (MySQL)
   or the id from `RETURNING id` (Postgres).
3. **Service** — `Create(ctx, req) (*Entity, error)`: **check duplicates first** (unique fields),
   then insert, then fetch and return the created entity.
4. **Handler** — parse body → validate (log failures at **Warn** so you can see which fields the
   client forgot) → call service → **201** with an entity-named key.

The duplicate check before insert is what turns a raw DB unique-constraint violation (which would
leak schema) into a clean **409**. Fetching the entity after insert gives the client the full record
(with generated id and defaults) instead of echoing the request.

**Repeated requests.** A create or action where running twice does harm (money, booking, approval) takes an
`Idempotency-Key` header and runs once per key. A disabled button or a duplicate check does not do this. Read
`references/idempotency.md` before writing it.

## Get by id (GET → 200)

1. **Repository** — `GetByID(ctx, id) (*Entity, error)`: Squirrel `SELECT` with JOINs, scan, build
   nested objects (see below). `sql.ErrNoRows` → return that up.
2. **Service** — translate `sql.ErrNoRows` → `EntityNotFound` (**404**); other errors → logged +
   `InternalError` (**500**).
3. **Handler** — parse/validate id → call service → `utils.HandleError` → `FlatSuccessObject`.

## List (GET → 200)

1. **Filter model** — `Page`, `PageSize`, plus filter/sort fields.
2. **Repository** — `GetAll(ctx, filter) ([]Entity, int, error)`: a **COUNT** query and a **SELECT**
   query that share the *same* filters and JOINs, `LIMIT`/`OFFSET` on the SELECT. Init the slice
   with `make([]Entity, 0)`, `defer rows.Close()`, check `rows.Err()`.
3. **Service** — return entities + total. **An empty list is not an error** — return an empty slice.
4. **Handler** — `utils.ParsePagination(c)` (returns a 422 error for an out-of-range value; return it as is) → build filter → call service →
   `utils.NewPageMeta(total, page, pageSize)` → `FlatSuccess` with the array + pagination meta.

The COUNT-and-SELECT-must-match rule is the one people get wrong; a filter applied to only one makes
totals disagree with rows. See backend-mysql / backend-postgres.

## Update (PUT → 200)

1. **DTO** — `Update{Entity}Request`; id comes from the **URL**, not the body.
2. **Repository** — `Update(ctx, id, entity) error`: Squirrel `UPDATE ... WHERE id`, check
   `RowsAffected()` — **0 = not found**.
3. **Service** — **check exists first** (404 if not) → if a unique field changed, check duplicates
   (409) → update → fetch and return the updated entity.
4. **Handler** — parse id + body → validate (log failures at **Warn**) → call service → **200**.

Exists-first gives a real 404 instead of a silent no-op when the id is wrong.

## Delete (DELETE → 200/204)

1. **Decide soft vs hard** (below).
2. **Repository** — `Delete(ctx, id) error`: soft = `UPDATE deleted_at=NOW(), status='deleted'`;
   hard = `DELETE`. Check `RowsAffected()` — **0 = not found**.
3. **Service** — check exists (404) → check cascade constraints (**400** if it has dependents that
   must block) → delete.
4. **Handler** — parse id → call service → **200** (with confirmation) or **204**.

### Soft vs hard delete

- **Soft** (`deleted_at` + status): keep an audit trail, allow restore, when other rows reference it.
  You **must then filter `deleted_at IS NULL` in every list/get query** — forgetting this resurfaces
  deleted rows, the classic soft-delete bug.
- **Hard** (`DELETE`): permanent, no audit need, no dependents. Irreversible.
- **Cascade choice**: block (error if dependents), cascade (delete dependents), or set-null. Decide
  deliberately and mirror it in the FK `ON DELETE` (see backend-mysql / backend-postgres).

## Nested-object scanning (Get / List)

When a response nests a related object (backend-request-response), **scan into intermediate
variables, then build the nested struct** — never scan straight into `&entity.Relation.Field`:

1. Declare intermediates — plain vars for a **required** relation (INNER JOIN), `sql.Null*` for an
   **optional** one (LEFT JOIN).
2. Scan into the intermediates.
3. Build the required nested object always; build the optional one only when the `Null*.Valid`.

```go
// ❌ scanning directly into nested fields breaks on NULL and couples scan to shape
// rows.Scan(&u.ID, &u.Position.ID, &u.Position.Name)

// ✅ intermediates → build
var positionID int
var positionName string
rows.Scan(&u.ID, &positionID, &positionName)
u.Position = models.Position{ID: positionID, Name: positionName}
```

Do this in one query with JOINs — never a per-row follow-up query (N+1). Full code in
`references/user-get.md` and `references/user-list.md`.

## Reducing duplication

When create and batch-create (or several variants) build the same column map, extract
`buildBaseMap` / `applyCommonFields` / `applyItemFields` helpers so the mapping lives once. See
`references/refactoring-pattern.md`.

## Per-operation checklist

**Every operation**
- [ ] DTO/model: required=value, optional=pointer, `json`+`db` tags
- [ ] Constants for enums (no hardcoded strings)
- [ ] Repository: Squirrel + `PlaceholderFormat(squirrel.Question)`, no logger
- [ ] Service: typed errors, logs raw error / returns safe error
- [ ] Handler: parse → validate (log failures at Warn — see the missing fields) → service → correct status → entity-named response
- [ ] Context via `utils.GetUserID...`, not `c.Locals`
- [ ] Route registered; transaction for multi-table writes

**Create** — duplicate check before insert · 201 · fetch created entity · `Idempotency-Key` where a repeat does harm (`references/idempotency.md`)
**Get** — `sql.ErrNoRows` → 404 · nested via intermediates
**List** — COUNT & SELECT share filters/JOINs · empty = `[]` not error · pagination defaults/max
**Update** — exists first (404) · duplicate check only if unique field changed · fetch updated · 200
**Delete** — soft vs hard decided · exists first (404) · cascade check (400) · filter deleted in
lists if soft · 200/204

## Testing

- **Create** — valid → 201, invalid → 422, duplicate → 409
- **Get** — found → 200, missing → 404, bad id → 400
- **List** — pagination, filters, empty → `[]`, bad params → 400
- **Update** — valid → 200, missing → 404, duplicate → 409
- **Delete** — valid → 200/204, missing → 404, has dependents → 400

## Examples

`references/user-create.md`, `user-get.md`, `user-list.md`, `user-update.md`, `user-delete.md` ·
idempotency: `references/idempotency.md` · custom types: `references/custom-types-example.md` · dedup helpers: `references/refactoring-pattern.md`
