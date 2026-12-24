---
name: backend-error-validation
description: >-
  Error-handling and request-validation conventions for Go + Fiber APIs — typed errors, the mapping
  from error kind to HTTP status (422/404/409/400/500), keeping SQL/DB details out of client
  responses, the standard error body shape, and validate-tag-driven request validation returning
  field-level 422s. Use this whenever you handle or return an error, choose a status code, translate
  a repository error, validate a request body, shape an error response, or review whether an error
  leaks internals — even if the user only says "handle this error", "what status should this be",
  "validate the input", or shows an `err != nil` branch without mentioning conventions.
---

# Backend Error Handling & Validation

## Fiber version

The `c.BodyParser` sample below is the Fiber **v2** call. `backend-standard` selects `references/v2.md` or `references/v3.md` from `go.mod`. Read that file before copying the sample. On v3 the same check is `c.Bind().Body(&req)`; a parse failure is still 400 and field validation is still 422. Do not read the other Fiber reference.

Errors are part of the API contract just like success payloads. The rules here exist to make errors
**predictable** (same shape and status for the same kind of problem, everywhere) and **safe** (a
client never sees a SQL string, a table name, or a constraint). The service is the security
boundary; the handler is the formatter.

## Typed errors, mapped to status

Return typed errors from `internal/errors` — not raw `error` values, and never a repository/SQL
error — so the kind of failure determines the status code deterministically:

| Error kind | HTTP | When |
|---|---|---|
| `ValidationError` | **422** | Request body failed validation |
| `EntityNotFound` | **404** | Record doesn't exist |
| `EntityExists` / business conflict | **409** | Duplicate, or a rule that says "no" |
| `BusinessError` | **400** | Bad request / constraint (e.g. can't delete, has dependencies) |
| `InternalError` | **500** | DB/server failure — the catch-all for unexpected |

Constructor style: `errors.EntityNotFound("User", id)`, `errors.EntityExists("User", "email")`,
`errors.NewBusinessError(...)`, `errors.NewInternalError(...)`. Each carries a **plain-language**
message safe to show a user.

Status codes that trip people up: **201** for create, **200** for get/update, **200 or 204** for
delete, **422** (not 400) for field validation.

## The security boundary: never leak DB internals

A raw database error names your schema — tables, columns, constraints. Returning it to a client is
an information-disclosure bug. So the service **logs the real error and returns a generic, typed
one**:

```go
result, err := s.repo.Create(ctx, entity)
if err != nil {
    utils.Logger(ctx).Error("user create failed", zap.String("event", "user.create"), utils.ErrField(err)) // full detail, server-side
    return nil, errors.NewInternalError("failed to create user") // safe text, no %w
}
```

The critical detail: **do not `%w`-wrap an error that will reach the client.** Wrapping preserves the
SQL text down the chain. For the not-found path, translate explicitly:

```go
user, err := s.repo.GetByID(ctx, id)
if errors.Is(err, sql.ErrNoRows) {
    return nil, errors.EntityNotFound("User", id) // 404
}
if err != nil {
    utils.Logger(ctx).Error("user fetch failed", zap.String("event", "user.get"), utils.IDField("user_id", id), utils.ErrField(err))
    return nil, errors.NewInternalError("failed to fetch user") // 500
}
```

Logging detail lives in **backend-logging**; the rule here is *what crosses the boundary*.

## Error response body

One shape for every error, so clients parse it once:

```json
{
  "message": "human-readable summary",
  "code": "MACHINE_CODE",
  "detail": "optional extra context",
  "errors": [ { "field": "email", "message": "..." } ]
}
```

`errors[]` is populated only for validation (422). Standard codes: `BAD_REQUEST`, `UNAUTHORIZED`,
`FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `INTERNAL_ERROR`, `VALIDATION_FAILED`. Both `message` and
`detail` must be plain language — never `err.Error()` from the DB.

## Request validation

Validation is tag-driven and runs in the handler, before the service. Two calls, one shape:

```go
if err := c.BodyParser(&req); err != nil {
    return errors.NewBusinessError("invalid request body") // 400: malformed JSON (v3: `return err`, a *fiber.BindError is a 400)
}
if err := utils.ValidateRequest(h.validate, &req); err != nil {
    return err                                             // 422: typed error with errors[], written by ErrorHandler
}
```

`BodyParser` failing means the JSON itself is broken → **400**. Validation failing means the JSON
parsed but a field is invalid → **422** with per-field detail. Keep those distinct.

**422 response** carries the offending fields:

```json
{
  "message": "Validation failed",
  "code": "VALIDATION_FAILED",
  "errors": [
    { "field": "email", "tag": "email", "message": "email must be a valid email address" }
  ]
}
```

### Validation tags

Put the constraint on the DTO field (required/optional shape is in backend-request-response):

| Kind | Tags |
|---|---|
| String | `required`, `min=N`, `max=N`, `email`, `url` |
| Number | `required`, `min=N`, `max=N`, `gt=N`, `gte=N` |
| Enum | `oneof=val1 val2` |
| UUID | `uuid` |
| Optional | `omitempty` (combine: `omitempty,min=8`) |

### Validate every input, not only the body

Every input a handler reads goes through validation before the service call: body, query string,
path params, and headers that carry data. A handler that only reads `c.Params("id")` still validates
it. Fiber v3 shape (v2: `c.QueryParser` / `c.ParamsParser`, see the Fiber reference):

```go
var q models.ListUsersQuery
if err := c.Bind().Query(&q); err != nil {
    return err                                             // 400: a *fiber.BindError, written by ErrorHandler
}
if err := utils.ValidateRequest(h.validate, &q); err != nil {
    return err                                             // 422: field-level errors
}
```

- Validate explicitly with `ValidateRequest`. Do not also plug the validator into Fiber
  (`fiber.Config{StructValidator: ...}`): a validator error returned by `c.Bind()` is not a
  `fiber.BindError`, carries no status and answers **500**, and it skips `HandleError`.
- Shape rules (type, required, range, enum) go in tags. Business rules (exists, duplicate, state)
  stay in the service.
- `errors[].field` comes from the field's tag name (`json`, `query` or `uri`), so it matches what the
  client sent.
- Never write a per-entity id parser (`adjustmentPathID`). Use `utils.PathID(raw, max)` or a DTO; see
  `backend-standard` (Shared helpers) and `backend-request-response`.

## The shared handler helper

On any service error, the handler calls one helper and stops — it does **not** log again (the
service already did):

```go
user, err := h.service.Create(ctx, &req)
if err != nil {
    return utils.HandleError(c, err) // hands the typed error to ErrorHandler
}
return utils.FlatSuccessCreated(c, "user created", "user", user) // 201
```

`utils.HandleError` writes nothing: it returns the error so the chain hands it to the app's one
`fiber.ErrorHandler` (`utils.ErrorHandler`, set in `fiber.Config`), which maps a typed error to its
status and body, a `*fiber.Error` (404, 405, 413 from the framework) to the same body shape, and
anything else to a generic 500. Because the handler returns the error, the request log line
carries it as `err` (structured-logging); no handler or middleware writes an error body itself.
Direct cases use the typed constructors: `errors.Unauthorized(...)`, `errors.Forbidden(...)`,
`errors.EntityNotFound(...)`, `errors.EntityExists(...)`, `errors.NewBusinessError(...)`.

## Pitfalls

**❌ Don't**
- Return raw `err` or `%w`-wrap an error that reaches the client (leaks SQL/schema)
- Put DB text in `message` / `detail`
- Use 400 for field validation (it's 422) or 200 for a create (it's 201)
- Log the error again in the handler after the service logged it
- Return an untyped `error` from the service
- Skip `ValidateRequest` because the handler "only reads an id" or a query string

**✅ Do**
- Return typed errors from `internal/errors` with plain-language text
- Log full detail server-side, return safe text to the client
- Translate `sql.ErrNoRows` → `EntityNotFound` (404)
- `BodyParser` fail → 400, `ValidateRequest` fail → 422
- Bind query and path input into a DTO and validate it the same way
- Return the typed error (or `utils.HandleError(c, err)`); `ErrorHandler` writes the one body
