---
name: backend-crud
description: >-
  Implement full CRUD endpoints (Create, Read-by-id, List with pagination/filters, Update, Delete)
  end-to-end across handler → service → repository in a Go (Fiber or Echo) + Squirrel + MySQL or PostgreSQL backend. Covers
  the per-operation workflow, status codes, exists/duplicate checks, affected-row checks, soft vs
  hard delete, and nested-object scanning. Use this whenever you add, extend, or review an API
  endpoint that reads or writes a resource — "add a POST endpoint", "build the users list with
  filters", "implement update", "make a delete", "CRUD for products" — even if the user names only
  one operation or doesn't say "CRUD". Leans on backend-standard, backend-mysql or backend-postgres,
  backend-request-response, backend-error-validation, and backend-logging for the underlying rules.
---

# Backend CRUD Endpoints

## Web framework

The model and service (`references/service.md`) and the repository are the same on every framework; only the handlers differ. The router of `backend-standard` names the framework from `go.mod`: on Fiber read `references/http-fiber.md`, on Echo read `references/http-echo.md`, and never the other one. Do not translate a listing from one framework to the other: several calls keep their name and change their meaning.

This skill is the end-to-end recipe for building resource endpoints. It composes the conventions
defined elsewhere rather than repeating them — when a step touches a cross-cutting concern, follow
the linked skill:

- **backend-standard** — the architecture these steps follow. They are written for `Architecture: clean`; for
  `package`, `references/arch-package.md` there says which file each step lands in
- **backend-mysql** or **backend-postgres** (whichever matches the project's engine; see backend-standard) —
  Squirrel queries, filters, transactions, `RowsAffected`. The complete repository is in
  `references/mysql.md` or `references/postgres.md`; read the one of the project's engine
- **backend-request-response** — DTO shapes, values vs pointers, nested objects, response helpers
- **backend-error-validation** — typed errors, status codes, validation flow
- **backend-logging** — who logs at what level

**Response standard.** The listings are `Response: classic`. On `coded` (`backend-standard`, "Response router") copy them through the
table of its `references/response-coded.md`, and register the module's codes first.

Copy-adaptable code is in `references/` (generic `user`/`product` entities).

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
4. **Handler** — parse body → validate (return the typed 422; the request line logs it) → call
   service → **201** with an entity-named key.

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

1. **Filter model** — `Page`, `PageSize`, plus filter/sort fields with `query` and `validate` tags. A search term goes
   through `utils.LikeContains`, or `%` finds every row.
2. **Repository** — `GetAll(ctx, filter) ([]Entity, int, error)`: a **COUNT** query and a **SELECT**
   query that share the *same* filters and JOINs, `LIMIT`/`OFFSET` on the SELECT. Init the slice
   with `make([]Entity, 0)`, `defer rows.Close()`, check `rows.Err()`.
3. **Service** — return entities + total. **An empty list is not an error** — return an empty slice.
4. **Handler** — `utils.ParsePagination(c)` (returns a 422 error for an out-of-range value; return it as is) → bind the filter from the query and `ValidateRequest` it → call service →
   `utils.NewPageMeta(total, page, pageSize)` → `FlatSuccess` with the array + pagination meta.

The COUNT-and-SELECT-must-match rule is the one people get wrong; a filter applied to only one makes
totals disagree with rows. See backend-mysql / backend-postgres.

## Update (PUT → 200)

1. **DTO** — `Update{Entity}Request`; id comes from the **URL**, not the body.
2. **Repository** — `Update(ctx, id, entity) error`: Squirrel `UPDATE ... WHERE id`, check
   `RowsAffected()` — **0 = not found**.
3. **Service** — **check exists first** (404 if not) → if a unique field changed, check duplicates
   (409) → update → fetch and return the updated entity.
4. **Handler** — parse id + body → validate → call service → **200**.

Exists-first gives a real 404 instead of a silent no-op when the id is wrong.

## Delete (DELETE → 200/204)

1. **Decide soft vs hard** (below).
2. **Repository** — `Delete(ctx, id) error`: soft = `UPDATE ... SET deleted_at = now()` on a row not deleted yet;
   hard = `DELETE`. Check `RowsAffected()` — **0 = not found**.
3. **Service** — delete; 0 rows is the 404. When dependents must block it (**400**), lock, check and delete in one
   transaction, and let the code that creates a dependent take the same lock: "Check, then write" in
   `references/squirrel-recipes.md` of backend-standard. A check before the transaction lets a new dependent slip in.
4. **Handler** — parse id → call service → **200** (with confirmation) or **204**.

### Soft vs hard delete

- **Soft** (`deleted_at`): keep an audit trail, allow restore, when other rows reference it.
  You **must then filter `deleted_at IS NULL` in every list/get query** — forgetting this resurfaces
  deleted rows, the classic soft-delete bug.
- **Hard** (`DELETE`): permanent, no audit need, no dependents. Irreversible.
- **Cascade choice**: block (error if dependents), cascade (delete dependents), or set-null. Decide
  deliberately and mirror it in the FK `ON DELETE` (see backend-mysql / backend-postgres).

## Nested-object scanning (Get / List)

When a response nests a related object (backend-request-response), one scan function builds it, and get and list
share that function and its column list. A **required** relation (INNER JOIN) scans straight into the nested value. An
**optional** one (LEFT JOIN) can be NULL: scan it into pointers, then build the nested struct only when they are set.

```go
var departmentID *int
var departmentName *string
err := row.Scan(&u.ID, &u.Position.ID, &u.Position.Name, &departmentID, &departmentName)
if departmentID != nil && departmentName != nil {
    u.Department = &models.Department{ID: *departmentID, Name: *departmentName}
}
```

Do this in one query with JOINs — never a per-row follow-up query (N+1). Full code: `scanUser` in
`references/mysql.md` or `references/postgres.md`.

## Per-operation checklist

**Every operation**
- [ ] DTO/model: required=value, optional=pointer, `json`+`db` tags
- [ ] Constants for enums (no hardcoded strings)
- [ ] Repository: Squirrel with the engine's placeholder (MySQL `Question`, Postgres `Dollar`), no logger
- [ ] Service: typed errors; logs only unexpected errors, through `utils.Logger(ctx)` / returns safe error
- [ ] Handler: parse → validate → service (passes the request context, logs nothing) → correct status → entity-named response
- [ ] The signed-in user via `utils.GetUserID...`, never read from the framework context by hand
- [ ] Route registered; transaction for multi-table writes

**Create** — duplicate check before insert · 201 · fetch created entity · `Idempotency-Key` where a repeat does harm (`references/idempotency.md`)
**Get** — `sql.ErrNoRows` → 404 · nested via intermediates
**List** — COUNT & SELECT share filters/JOINs · empty = `[]` not error · pagination defaults/max
**Update** — exists first (404) · duplicate check only if unique field changed · fetch updated · 200
**Delete** — soft vs hard decided · 0 rows = 404 · cascade check (400) under the row lock · filter deleted in
lists if soft · 200/204

## Testing

- **Create** — valid → 201, invalid → 422, duplicate → 409
- **Get** — found → 200, missing → 404, bad id → 422
- **List** — pagination, filters, empty → `[]`, bad params → 422
- **Update** — valid → 200, missing → 404, duplicate → 409
- **Delete** — valid → 200/204, missing → 404, has dependents → 400

## Examples

Read `references/service.md`, then one repository (`references/mysql.md` or `references/postgres.md`) and one handler file
(`references/http-fiber.md` or `references/http-echo.md`). Repeated requests: `references/idempotency.md`.
