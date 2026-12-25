---
name: backend-logging
description: >-
  Structured logging conventions with zap for Go backends — which layer logs (the service for
  unexpected failures, the request line for every response, never the repository), which level to use, what fields
  to attach, and what must never be logged (passwords, tokens). Use this whenever you add or review
  logging in a Go service, decide a log level, wonder "should the repository log this?", pick what
  fields to include, or debug noisy/duplicate log output — even if the user only says "add logging",
  "log this error", "use zap", or shows a `logger.Error(...)` call without mentioning conventions.
---

# Backend Logging (zap)

Good logs answer "what happened, where, to whom and during what" without becoming noise or a security
leak. `structured-logging` owns the field names and shapes (`err` object, `request_id`, `actor_id`,
`event`, `duration_ms`); this skill owns two decisions that carry most of the weight: **who logs** (so
the same event isn't logged three times) and **at what level** (so real problems aren't buried under
expected ones). `references/go.md` of `structured-logging` has the zap wiring the starter uses.

## Who logs: the service and the request line

The repository does **not** take a logger. It reports problems by returning an error; the service
decides whether that error is expected or unexpected, logs only the unexpected one, once and with
context, and returns a user-safe typed error upward. This is the rule that keeps logging from being duplicated across
layers — see backend-standard for the layering rationale.

- **Request line** (`middleware.RequestLogger`) — the one record of every response. For a status >= 400
  it carries `err`, `actor_id` and `path_id`, so an expected outcome (400, 401, 404, 409, 422) needs no
  other line.
- **Service** — logs unexpected errors with `utils.ErrField(err)` plus identifying fields,
  then returns a typed, user-safe error (never the raw error). This is where the *full* error detail
  is captured for debugging. See backend-error-validation for the error translation.
- **Handler** — does not log failures. It returns the typed error (parse, validation, auth or service)
  and the request line records it. Double-logging here is the most common noise source; avoid it.
- **Repository** — no logger, no logging.

## Which level

The level is about *expectedness*, not severity of wording:

- **Warn** — degraded but handled, and worth watching in aggregate: a retry that succeeded, a fallback,
  a slow query, a rejected login (`event: auth.login`). The request line of a 4xx is also Warn; the
  middleware sets it. Nobody is paged.
- **Error** — unexpected failures: a DB call failed, a downstream timed out, an invariant broke.
  These are the ones worth alerting on.
- **Info** — meaningful state changes worth an audit trail (a record created/deleted with its ID).
  Use sparingly; every request doesn't need one.
- **Debug** — developer detail (the built SQL, a filter set) that's off in production.

A useful test: *if this line fired 500 times an hour, would I want to know or would I mute it?*
"Mute it" means it's Warn or lower, not Error.

## What to attach: structured fields

Log structured fields, never string-concatenated messages — fields are queryable and stable:

```go
// Service, unexpected repo failure (log is the request logger from ctx: request_id and, after
// Auth, actor_id are already on it, so never add them by hand):
log := utils.Logger(ctx)
log.Error("user create failed",
    zap.String("event", "user.create"),
    zap.String("step", "insert"),
    utils.ErrField(err),
)

// Service, unexpected failure on a known entity:
log.Error("user fetch failed",
    zap.String("event", "user.get"),
    utils.IDField("user_id", id), // ids are strings in the log contract
    utils.ErrField(err),
)

// Service, expected not-found: no log. The request line carries err and path_id.
return nil, errors.EntityNotFound("User", id) // Response: classic; on coded see backend-standard, "Response router"
```

Include on every line: `request_id` and `actor_id` (both come from the request logger, which `Auth`
extends; never added by hand, or the key appears twice), `event`, every entity id as a string, and on
a failure `utils.ErrField(err)` plus `step` when the operation has more than one step. `utils.ErrField` writes the contract's `err`
object; `zap.Error(err)` writes a string under `error` and is never used. A message like
`"user create failed"` + fields beats `fmt.Sprintf("failed to create user %s: %v", email, err)`.
Never log the email, name or other personal value when an id exists.

## Never log

- Passwords, password hashes, tokens, API keys, session secrets.
- Full request bodies of auth/credential endpoints.
- Raw SQL error text *into the client response* (logging it server-side is fine and encouraged; see
  backend-error-validation for keeping it out of responses).

## Quick reference

| Situation | Layer | Level |
|---|---|---|
| Body parse or validation fails | Request line | Warn (set by the middleware) |
| Token missing or invalid (401), no permission (403) | Request line | Warn (set by the middleware) |
| Record not found, duplicate, business rule hit | Request line | Warn (set by the middleware) |
| Login rejected | Service | Warn, `event: auth.login` |
| Repository/DB call failed | Service | Error |
| Record created/deleted | Service | Info (audit) |
| Built SQL / filter detail | Service | Debug |
| Service returned an error | Handler | *nothing* — `utils.HandleError` only |

## Pitfalls

**❌ Don't**
- Give the repository a logger
- Log again in the handler after the service already logged
- Log a 404, a duplicate, a failed validation or an empty result anywhere but the request line
- Log passwords, tokens, or secrets
- Build messages with `fmt.Sprintf` instead of zap fields

**✅ Do**
- Log an unexpected failure once, in the service, at Error
- Return expected outcomes as typed errors and let the request line record them
- Attach `event`, `actor_id`, entity ids (strings), `step`, and `utils.ErrField(err)`; never `zap.Error`
- Capture full error server-side, return a safe error to the client
