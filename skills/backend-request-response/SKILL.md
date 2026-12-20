---
name: backend-request-response
description: >-
  DTO and payload conventions for Go + Fiber APIs — request/response struct design, values vs
  pointers for required/optional fields, json+db tags, nested related objects instead of bare FK
  ids, custom string types for enums/constants, and the response helpers for single/list/array
  payloads. Use this whenever you design or review an API request or response, name a DTO, decide a
  field should be a pointer, shape nested relations, replace hardcoded strings with typed constants,
  or pick a response envelope — even if the user only says "design this endpoint's payload", "what
  should the JSON look like", "add a field", or shows a request struct without mentioning DTOs.
---

# Backend Request / Response

The payload is the contract. Get the struct shapes right and validation, DB scanning, and client
expectations all fall into line; get them wrong and every layer downstream compensates. Two ideas do
most of the work: **values vs pointers encodes required vs optional**, and **responses name their
entity and nest their relations** instead of leaking raw ids.

## JSON naming convention: camelCase

All API request and response JSON fields MUST use **camelCase** naming convention.

- `json:"fieldName"` — camelCase for the API field name
- `db:"column_name"` — snake_case for the database column name (matches DB schema)

```go
type User struct {
    ID        int     `json:"id" db:"id"`
    Username  string  `json:"username" db:"username"`
    FirstName string  `json:"firstName" db:"first_name"`
    LastName  string  `json:"lastName" db:"last_name"`
    Email     string  `json:"email" db:"email"`
    Avatar   *string `json:"avatar,omitempty" db:"avatar"` // nullable column ⇒ pointer
}
```

This keeps the API consistent with JavaScript/TypeScript conventions (camelCase) while matching
database column naming conventions (snake_case).

## Where DTOs and entities live

All request DTOs, the entity struct, response DTOs, and constants for an entity belong in one file:

```
internal/models/{entity}.go   ← e.g. internal/models/user.go
```

One file per entity — `CreateUserRequest`, `UpdateUserRequest`, `User`, `UserStatus` constants, and
any `UserResponse` structs all live together. This keeps the full data contract for an entity in one
place and makes the layer dependency clear: `models/` is imported by handlers, service, and
repository; it imports nothing from those layers.

## Request DTOs

Name them `{Action}{Entity}Request` — `CreateUserRequest`, `UpdateUserRequest`.

- **Required field → value type** (`string`, `int`) with a `required` validation tag.
- **Optional field → pointer type** (`*string`, `*int`) with `omitempty`. A pointer is how you tell
  "absent" from "present but zero" — a required field can never be nil, an optional one distinguishes
  "not sent" from `""` or `0`.
- The id for an update lives in the **URL**, not the body.
- **ALL JSON field names MUST be camelCase**

```go
type CreateUserRequest struct {
    Username    string  `json:"username" validate:"required,min=3,max=50"`
    Email       string  `json:"email" validate:"required,email"`
    FullName    string  `json:"fullName" validate:"required,min=2,max=100"`
    Role        string  `json:"role" validate:"required,oneof=admin user"`
    PhoneNumber *string `json:"phoneNumber" validate:"omitempty,min=8,max=20"` // optional
    Avatar      *string `json:"avatar" validate:"omitempty,url"`              // optional
}
```

Validation tags are covered in **backend-error-validation**; the required/optional *shape* is what
this skill fixes.

**Repeat-safe endpoints.** Where running a request twice does harm (money, booking, approval, a create where a
second row is wrong), the contract lists a required `Idempotency-Key` request header, with 400 when missing and
422 when reused with another payload. Implementation: `backend-crud/references/idempotency.md`.

## Query, path and partial-update input

The body is not the only input. Query strings and path ids are bound into a DTO and validated
before the service call, the same way as a body.

- **Bind into a DTO, then validate.** Fiber v3: `c.Bind().Query(&q)` with `query:"pageSize"` tags,
  `c.Bind().URI(&p)` with `uri:"id"` tags. Fiber v2: `c.QueryParser`, `c.ParamsParser` (tag
  `params`); see the Fiber reference that `backend-standard` selects. Put `validate` tags on the same
  struct and call `utils.ValidateRequest`.

```go
type ListUsersQuery struct {
    Page     int    `query:"page"     validate:"omitempty,min=1"`
    PageSize int    `query:"pageSize" validate:"omitempty,min=1,max=100"`
    Keyword  string `query:"keyword"  validate:"omitempty,max=100"`
}

type UserURI struct {
    ID int `uri:"id" validate:"required,min=1"`
}
```

- **camelCase everywhere.** `query` and `uri` tag names follow the same camelCase rule as `json`.
  The shared validator reports `errors[].field` from the tag name, so its `RegisterTagNameFunc`
  must try `json`, then `query`, then `uri`.
- **No local wrappers.** Do not write a `strconv.Atoi` wrapper per handler or per entity. A bare
  id with an upper limit uses the shared `utils.PathID(raw, max)`; everything else goes through a DTO.
- **Missing vs `null` (PATCH).** A plain struct cannot tell "key absent" from `null`. Use the shared
  `utils.Optional[T]` in the DTO instead of parsing `map[string]json.RawMessage` in each handler:

```go
// internal/utils/request.go — defined once
type Optional[T any] struct {
    Set   bool // key present in the JSON
    Null  bool // key present with null
    Value T
}

func (o *Optional[T]) UnmarshalJSON(b []byte) error {
    o.Set = true
    if string(b) == "null" {
        o.Null = true
        return nil
    }
    return json.Unmarshal(b, &o.Value) // wrong type → error → 400
}

type UpdateUserRequest struct {
    PhoneNumber Optional[string] `json:"phoneNumber"`
}
```

- **Required, but zero is valid.** `required` rejects `0` and `false`, so a value-typed field cannot
  be "required and may be 0". For that rare case use a pointer with `required,min=0` and say why in
  a comment. It is the one exception to "required = value".

## Entity models & tags

The entity struct (what the repository scans into and the service returns) carries **both** tags:

- `json:"camelCase"` — the API field name (MUST be camelCase)
- `db:"column_name"` — **required**, must match the DB column exactly (snake_case), or scans silently break.

```go
type User struct {
    ID        int     `json:"id" db:"id"`
    Username  string  `json:"username" db:"username"`
    FirstName string  `json:"firstName" db:"first_name"`
    LastName  string  `json:"lastName" db:"last_name"`
    Email     string  `json:"email" db:"email"`
    Avatar   *string `json:"avatar,omitempty" db:"avatar"` // nullable column ⇒ pointer
}
```

Nullable column ⇒ pointer field — this is the same rule as the DB side (see backend-mysql / backend-postgres), kept in
sync so a `NULL` scans cleanly and serializes to omitted/`null` rather than crashing.

## Nested related objects, not bare FK ids

A response returns related entities as **nested objects**, not lone foreign-key ids. `categoryId: 3`
forces the client into a second lookup; `{"category": {"id": 3, "name": "..."}}` is self-describing.

```json
{
  "id": 1,
  "name": "Example",
  "category": { "id": 3, "name": "Hardware" },
  "supplier": { "id": 10, "name": "Acme Supply" }
}
```

- **Required relation** (always present) → value type, built from an `INNER JOIN`.
- **Optional relation** (may be `NULL`) → pointer type, built from a `LEFT JOIN`, populated only
  when the joined row is present.
- Keep nesting shallow (2–3 levels). Deep trees are hard to scan and usually signal a missing
  endpoint.
- **ALL nested object fields MUST use camelCase**

The repository scanning pattern for nested objects — scan into intermediates, then build — lives in
**backend-crud**, because it's tied to the query.

## Response DTOs & naming

Name responses `{Entity}Response`, and **name the payload key after the entity** — `"user"`,
`"vehicle"` — never a generic `"data"` or `"items"`. A named key is self-documenting and consistent
across the API; `"data"` tells the client nothing.

Use the shared helpers so the envelope stays uniform across every endpoint:

| Helper | Use for |
|---|---|
| `utils.FlatSuccessObject(c, msg, "user", user)` | a single object |
| `utils.FlatSuccess(c, msg, ...)` | a payload with metadata (e.g. a list + pagination) |
| `utils.FlatSuccessArray(c, msg, "users", users)` | a bare array |

Singular key for one (`"user"`), plural for a collection (`"users"`).

## Custom types for enums / fixed sets

Never hardcode a status/type/role string in more than one place. Define a custom string type plus a
`const` block — the compiler then keeps every use consistent, and the value serializes and stores as
the plain string:

```go
type UserStatus string

const (
    UserStatusActive   UserStatus = "active"
    UserStatusInactive UserStatus = "inactive"
)
```

- **Validation** — `oneof=active inactive` in the tag.
- **DB** — stored as the string value (pairs with a MySQL `ENUM`, or a Postgres `TEXT` + `CHECK`; see backend-mysql / backend-postgres).
- **JSON** — serialized as the string (camelCase field names, string values remain lowercase).
- **When** — any fixed set of values (status, type, role, kind). If you're about to type the same
  literal string in two files, make it a constant.

## Complete example: camelCase throughout

```go
// internal/models/user.go

type CreateUserRequest struct {
    Username     string  `json:"username" validate:"required,min=3,max=50"`
    Email        string  `json:"email" validate:"required,email"`
    FirstName    string  `json:"firstName" validate:"required,min=2,max=50"`
    LastName     string  `json:"lastName" validate:"required,min=2,max=50"`
    PhoneNumber  *string `json:"phoneNumber" validate:"omitempty,min=8,max=20"`
}

type User struct {
    ID           int        `json:"id" db:"id"`
    Username     string     `json:"username" db:"username"`
    Email        string     `json:"email" db:"email"`
    FirstName    string     `json:"firstName" db:"first_name"`
    LastName     string     `json:"lastName" db:"last_name"`
    PhoneNumber  *string    `json:"phoneNumber,omitempty" db:"phone_number"`
    Status       UserStatus `json:"status" db:"status"`
    CreatedAt    time.Time  `json:"createdAt" db:"created_at"`
    UpdatedAt    time.Time  `json:"updatedAt" db:"updated_at"`
}

type UserStatus string

const (
    UserStatusActive   UserStatus = "active"
    UserStatusInactive UserStatus = "inactive"
)
```

## Pitfalls

**❌ Don't**
- Use snake_case in JSON field names — MUST be camelCase
- Pointer for a required field, or value for a nullable one
- Missing `db` tags (scans break) or missing `json` tags
- Return a bare FK id when the client needs the related object
- Generic `"data"` / `"items"` response keys
- Hardcode enum strings across files
- Deep-nest relations (4+ levels)
- Write a parse helper inside one handler file that other handlers then call
- Parse raw JSON by hand in every handler, or add a per-entity `strconv.Atoi` wrapper

**✅ Do**
- **ALL JSON fields MUST use camelCase** (`json:"firstName"`, `json:"phoneNumber"`)
- **DB tags MUST use snake_case** (`db:"first_name"`, `db:"phone_number"`)
- Value = required, pointer = optional/nullable — everywhere, consistently
- Both `json` (camelCase) and `db` (snake_case) tags on entity fields
- Nested objects for relations (value+INNER for required, pointer+LEFT for optional)
- Entity-named response keys, singular vs plural
- Custom types + `const` for every fixed value set
- Bind and validate query and path input like the body; share parsing helpers from `internal/utils`
