# Response: classic

The answer of an API whose `AGENTS.md` says `Response: classic`, or says nothing and has no `internal/errors/codes.go`. Do not read `response-coded.md`. The samples of the sibling skills are written for this standard: copy them as they are. What holds for both (which error is which status, never leak a database text, validate every input) is in `backend-error-validation`.

## Bodies

| Answer | Body |
|---|---|
| One entity (`200`; create `201`) | `{ "user": { ... } }` |
| A list | `{ "users": [ ... ], "pagination": { "total", "page", "pageSize", "totalPages" } }` |
| No entity (delete, logout) | `204`, no body |
| An error | `{ "message": "user with this email already exists", "code": "CONFLICT" }` |
| A 422 | the same with `"errors": [ { "field": "email", "tag": "email", "message": "email must be a valid email address" } ]` |

A success has no `message` and no `code`. An error's `message` is a plain sentence that a user may read; its `code` says the kind of error, not which rule failed.

## Codes and constructors (`internal/errors/errors.go`)

| Constructor | Status | `code` |
|---|---|---|
| `NewValidationError(fields...)` | 422 | `VALIDATION_FAILED` |
| `EntityNotFound("user", id)` | 404 | `NOT_FOUND` |
| `EntityExists("user", "email")` | 409 | `CONFLICT` |
| `NewBusinessError("booking is already cancelled")` | 400 | `BAD_REQUEST` |
| `Unauthorized("invalid username or password")`, `Unauthenticated()` | 401 | `UNAUTHORIZED` |
| `Forbidden("...")` | 403 | `FORBIDDEN` |
| `TooManyRequests("...")` | 429 | `TOO_MANY_REQUESTS` |
| `NewInternalError("failed to create user")`, `Internal()` | 500 | `INTERNAL_ERROR` |

Success: `utils.FlatSuccessObject`, `FlatSuccessCreated` (201), `FlatSuccess` (list with pagination), `FlatSuccessNoContent` (204); a bare list is `FlatSuccessObject`. A project whose helpers still take a message keeps them: dropping it breaks its clients, so it is a decision of its own, not part of a feature. A project may lack `Internal` or `Unauthenticated`: copy them from `assets/response/classic/`.

## Never

- A 7-digit code, a `codes.go` or a `detail` field: that is the other standard, and one API has one.
- A new general code for one rule (`EMAIL_EXISTS`). A project that needs a code per rule needs `coded`, and that breaks every client that reads `code` or shows `message`: it is a decision of its own with its own plan, not part of a feature.
- A body written by hand (`c.JSON` with `message` or `code`) or a framework error (`fiber.NewError`, `echo.NewHTTPError`). `python3 <plugin-root>/tools/check-response.py <repo>` finds them.
