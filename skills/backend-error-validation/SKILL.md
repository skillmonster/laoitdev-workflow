---
name: backend-error-validation
description: >-
  Error-handling and request-validation conventions for Go APIs (Fiber or Echo) — typed errors, the mapping
  from error kind to HTTP status (422/404/409/400/500), keeping SQL/DB details out of client
  responses, the standard error body shape, and validate-tag-driven request validation returning
  field-level 422s. Use this whenever you handle or return an error, choose a status code, translate
  a repository error, validate a request body, shape an error response, or review whether an error
  leaks internals — even if the user only says "handle this error", "what status should this be",
  "validate the input", or shows an `err != nil` branch without mentioning conventions.
---

# Backend Error Handling & Validation

## Web framework

The rules here are the same on every framework. The calls that bind a body, a query and a path are in the framework reference that `backend-standard` selects from `go.mod` (`references/fiber-v3.md`, `fiber-v2.md` or `echo-v5.md`, section "Binding"). Read that one only.

## Response standard

`Response:` in `AGENTS.md` (`backend-standard`, "Response router") says how an answer looks: `classic` (a sentence and a general word) or `coded` (a 7-digit code, a name and a sentence). Read its one reference before you write an error: `backend-standard` `references/response-classic.md` or `references/response-coded.md`. The rules here hold for both. The samples here are `classic`; on `coded` the table at the end of its reference gives each call.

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
| `EntityExists` | **409** | Duplicate of a unique value, and nothing else |
| `BusinessError` | **400** | The body is not JSON, or a rule says "no": already cancelled, on loan, has dependents |
| `InternalError` | **500** | DB/server failure — the catch-all for unexpected |

The constructors are in the reference of the standard. Each error carries a **plain-language**
sentence safe to show a user (`message` on `classic`, `detail` on `coded`).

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

One shape for every error, so clients parse it once: the body of the project's standard. In both, `code` is what a
client compares, the sentence is plain language and never `err.Error()` from the DB, and `errors[]` is there only for
validation (422).

## Request validation

Validation is tag-driven and runs in the handler, before the service. Two calls, in this order:

1. **Bind** the body into a DTO. A failure means the JSON itself is broken: a **400**. On Fiber return
   `errors.NewBusinessError("invalid request body")`; on Echo return the bind error itself, which also carries 413 and 415.
2. **Validate** the DTO: `if err := utils.ValidateRequest(h.validate, &req); err != nil { return err }`.
   The JSON parsed but a field is invalid: a typed **422** with per-field detail, written by `ErrorHandler`.

Keep those two distinct.

**422 response** carries the offending fields:

```json
"errors": [
  { "field": "email", "tag": "email", "message": "email must be a valid email address" }
]
```

### Validation tags

Put the constraint on the DTO field (required/optional shape is in backend-request-response):

| Kind | Tags |
|---|---|
| String | `required`, `min=N`, `max=N` (characters), `maxbytes=N` (bytes: passwords for bcrypt), `email`, `url` |
| Number | `required`, `min=N`, `max=N`, `gt=N`, `gte=N` |
| Enum | `oneof=val1 val2` |
| UUID | `uuid` |
| Optional | `omitempty` (combine: `omitempty,min=8`) |

### Validate every input, not only the body

Every input a handler reads goes through validation before the service call: body, query string,
path params, and headers that carry data. A handler that only reads a path id still validates
it (`utils.PathID`). A query string or several path values are bound into their own DTO, then go
through the same `ValidateRequest`.

- Validate explicitly with `ValidateRequest`. Do not also plug the validator into the framework
  (`StructValidator` on Fiber v3, `Validator` on Echo): its error is not one of our typed errors, so
  the 422 with `errors[]` is lost.
- `ValidateRequest` also refuses a NUL or broken UTF-8 in any string of the DTO (422). Text that skips the DTO skips this check too, and PostgreSQL answers with an error that becomes a 500.
- Shape rules (type, required, range, enum) go in tags. Business rules (exists, duplicate, state)
  stay in the service.
- `errors[].field` comes from the field's binding tag (`json`, `query`, the path tag, `form`), so it matches what
  the client sent.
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
error handler (`utils.ErrorHandler`, set in `main`), which maps a typed error to its
status and body, a framework error (404, 405, 413) to the same body shape, and
anything else to a generic 500. Because the handler returns the error, the request log line
carries it as `err` (structured-logging); no handler or middleware writes an error body itself.
Direct cases use the typed constructors of the standard.

## Pitfalls

**❌ Don't**
- Return raw `err` or `%w`-wrap an error that reaches the client (leaks SQL/schema)
- Put DB text in `message` or `detail`
- Write an answer by hand or return a framework error (`tools/check-response.py` finds it)
- Use 400 for field validation (it's 422) or 200 for a create (it's 201)
- Log the error again in the handler after the service logged it
- Return an untyped `error` from the service
- Skip `ValidateRequest` because the handler "only reads an id" or a query string

**✅ Do**
- Return typed errors from `internal/errors` with plain-language text
- Log full detail server-side, return safe text to the client
- Translate `sql.ErrNoRows` → `EntityNotFound` (404)
- Bind fail → 400, `ValidateRequest` fail → 422
- Bind query and path input into a DTO and validate it the same way
- Return the typed error (or `utils.HandleError(c, err)`); `ErrorHandler` writes the one body
