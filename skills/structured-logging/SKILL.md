---
name: structured-logging
description: >-
  The LaoITdev logging contract: the shape of every log line in every service (Next.js or TanStack Start in TypeScript, and Go/Fiber): field names, level policy, request-id propagation, redaction, event naming, what not to log. Read before writing, editing or reviewing any code that emits a log or reports an error, even when the user says only "add a console.log", "handle this error", "why can't I find this request in the logs" or "clean up these logs", and whenever code with console.log, fmt.Println, log.Printf or ad-hoc logger.info strings is touched: untyped logging drifts from the contract unless checked here. Shipping logs, tracing and metrics belong to observability, which is opt-in.
version: 1.0.0
---

# Structured Logging (LaoITdev)

Every LaoITdev service writes **one JSON object per line to stdout**. The
container runtime (Coolify → Docker) collects it. No log files, no log
shipping code inside the app, no transports.

The value of this skill is not that logs exist — it is that a log line from
the Next.js BFF and a log line from the Go API can be joined on the same
field, with the same name, and read as one story. That only works if every
service agrees on the schema. **The schema below is the contract; deviating
from it in one service silently breaks querying for all of them.**

> **Scope boundary.** This skill owns *what a log line looks like*. It does
> not own distributed tracing (OpenTelemetry spans), metrics or log shipping — those are
> opt-in per project (the `observability` skill); see [Deliberately out of scope](#deliberately-out-of-scope).
> TypeScript style inside the logger module stays with `typescript-conventions`.

---

## The contract

Eleven fields. Five are mandatory on every line.

| Field | Req | Type | Notes |
|---|:--:|---|---|
| `time` | ✅ | ISO 8601 string | `2026-08-21T08:14:22.108Z`. Always UTC, always milliseconds. |
| `level` | ✅ | lowercase string | `debug` `info` `warn` `error`. Never numeric. |
| `service` | ✅ | string | Deploy unit, kebab-case: `shop-bff`, `shop-api`, `report-api`. |
| `env` | ✅ | string | `local` `dev` `staging` `prod`. |
| `message` | ✅ | string | **Static** lowercase phrase. See [Message discipline](#message-discipline). |
| `request_id` | ⬤ | UUID string | Mandatory on anything inside a request. Absent only for startup/shutdown/cron. |
| `actor_id` | ⬤ | string | Mandatory on a line written inside a request that has an authenticated user: the user or staff id, as a string. Absent before auth and outside requests. |
| `trace_id` | ○ | 32 hex digits | Only when traces are on (`observability`). Bound by the middleware; `request_id` stays. |
| `event` | ○ | dotted string | Machine-queryable name: `slip.verify`, `session.refresh`. |
| `err` | ○ | object | Only on `level: error` / `warn`. Shape fixed — see [Errors](#errors). |
| `duration_ms` | ○ | integer | Any operation that took measurable time. Integer, never float, never a string. |

Everything else is a free-form domain field. Rules for those:

- **`snake_case`.** Go and OTel semantic conventions both use it; picking it
  everywhere means one query syntax instead of two.
- **IDs are strings — always.** Identity-provider user/org IDs (Zitadel, for example) exceed `Number.MAX_SAFE_INTEGER`
  and silently lose precision when JS treats them as numbers. `"user_id": "289471029384710"`,
  never `289471029384710`.
- **Suffix the unit** when a number has one: `duration_ms`, `size_bytes`, `amount_kip`.
  A bare `duration` is unreadable six months later.
- **No nesting beyond one level.** `{"merchant": {"id": "..."}}` costs an
  index and a harder query for nothing. Flatten to `merchant_id`.

### Reserved names — never use for domain data

`time` `level` `service` `env` `message` `request_id` `actor_id` `trace_id` `event` `err` `duration_ms`
`hostname` `pid`.

Also avoid `msg`, `error`, `ts`, `timestamp`, `requestId`, `traceId` — these are
the *defaults* of common libraries and will collide with the contract if a
library is configured carelessly. Configure the library to emit the contract
names instead of accepting its defaults.

---

## Levels

Choosing a level is choosing who gets woken up. Use this test:

| Level | Test | Examples |
|---|---|---|
| `error` | A human must look at this. Something is broken that we own. | DB unreachable, upstream 5xx, unhandled exception, data corruption |
| `warn` | Degraded but handled. Worth watching in aggregate; nobody is paged. | Retry succeeded, cache miss fallback, deprecated endpoint used, upstream 4xx we recovered from |
| `info` | The audit trail of what the system did. Readable by someone reconstructing a request. | Request completed, document number issued, payment verified, session refreshed |
| `debug` | Developer-only detail. Off in prod. | Parsed payload shape, intermediate computation, retry attempt detail |

**A user's mistake is not an `error`.** A rejected login, a failed Zod
validation, a 404 — those are `info` or `warn`. Logging them at `error` trains
the team to ignore the error level, which is worse than not logging at all.

`debug` is `info` in prod by default (`LOG_LEVEL` env var overrides, so a
noisy incident can be debugged without a redeploy).

---

## Message discipline

`message` is a **static string**. Variable parts go in fields.

```
✅ log.info({ merchant_id, duration_ms: 233 }, 'merchant list fetched')
❌ log.info(`fetched 48 merchants for ${merchantId} in 233ms`)
```

Why this matters: the static form lets you count occurrences, alert on rate,
and group failures. The interpolated form produces a unique string per request,
which means every log line is its own group and aggregation is impossible.

Style: lowercase, no trailing punctuation, **past tense for outcomes**,
5 words or fewer. `merchant list fetched`, not `Fetching merchant list...`.

### Log outcomes, not intentions

One line per unit of work, written *after* it finishes, carrying the result and
the duration. A `starting X` / `finished X` pair doubles volume and forces the
reader to correlate two lines to learn one fact.

The exception is work that may never finish — a long job, or an operation that
can hang. There, a `started` line is the only evidence it began.

### Event naming

When a log line represents something the business cares about, add
`event` with a dotted `noun.verb` name: `slip.verify`, `document.issue`,
`session.refresh`, `asset.quota_check`.

This is the field to build dashboards and alerts on. `message` is for humans;
`event` is for queries. Keep the vocabulary small and shared — a new event name
is a small API and should be reused, not invented per call site.

---

## Errors

Fixed shape, and **no stack traces**:

```json
"err": { "type": "Error", "message": "TLV parse failed: unexpected tag 62", "code": "EMVCO_TAG", "status": 422 }
```

`type` and `message` required; `code`, `status` and `constraint` when available. A database error carries its
driver code and the constraint name, never the driver's own text when that can quote a row value
(`Duplicate entry 'mali@example.com'`).

A `warn` or `error` line answers what, where, to whom and during what on its own: it carries the id of every entity involved (`<entity>_id`, strings), `actor_id` when a user is known, `event`, and `step` when the operation has more than one step. Reading the line must not require the code or the database.

An expected outcome (404, 409, 422, 401) is not logged by the service: the request line is its one record and carries `err`, `actor_id` and `path_id` (the `:id` of the route). A service logs unexpected failures only, once. One exception: a rejected login logs `login rejected` with `event: auth.login` at `warn`, so failed logins can be counted and alerted on.

Stack traces are excluded on purpose: they are 10–40× the size of the rest of
the line, they are mostly framework frames, and in practice they get skimmed
rather than read. **Replace their diagnostic value with context at the call
site** — this is more work per call but produces a far more useful line:

```
❌ log.error({ err }, 'verification failed')
✅ log.error({ err, event: 'slip.verify', step: 'emvco_parse', tag: '62', attempt: 2 }, 'slip verification failed')
```

Stacks may be kept in `local`/`dev` where they are read interactively. Never
in `staging`/`prod`.

**Never double-log an error.** If a function logs and rethrows, the caller
logs again, and one failure becomes four lines that look like four failures.
Pick one layer — normally the request boundary — and let the error propagate
untouched below it.

---

## Request ID propagation

One UUID per inbound request, generated at the outermost edge, threaded through
every service it touches. This is what replaces distributed tracing, at roughly
1% of the operational cost.

**Header name is `x-request-id`. Every service, no exceptions.**

```
browser ──► Next middleware ──► RSC / route handler ──► Go API ──► MySQL
              │ generate or reuse       │ child logger      │ same id in every line
              └─ echo back in response ─┘
```

Rules:
1. The **outermost** service generates it (`crypto.randomUUID()`), unless the
   inbound request has an `x-request-id` that is a UUID. Reuse that one — it is how a
   caller-supplied ID survives the whole chain. Replace anything else: the header comes
   from outside and lands in every log line.
2. Echo it back on the response. Support can then read it off a failed request
   and hand it to an engineer, who greps once.
3. Every outbound call forwards it. A `fetch` wrapper that forgets this is the
   most common way the chain breaks — put it in the shared HTTP client, never
   at call sites.
4. Bind it to a **child logger** once per request. Passing it manually into
   every log call guarantees it gets forgotten somewhere.

Language wiring: see `references/typescript.md` and `references/go.md`.

---

## Redaction and PII

Secrets are redacted **declaratively in the logger config**, never by
remembering not to log them. A reviewer cannot audit "did we remember" —
they can audit a list.

Baseline paths (extend per service, never shrink):

```
*.password  *.access_token  *.id_token  *.refresh_token  *.client_secret
*.authorization  headers.cookie  headers.authorization  *.session
```

Beyond secrets, LaoITdev handles government and financial data:

- **Never log** national ID numbers, full bank account numbers, full phone
  numbers, or scanned document contents.
- **Log a reference instead**: `merchant_id` not merchant name + address;
  `account_last4` not the account number; `citizen_id_hash` (SHA-256, first 12
  chars) if you must correlate without storing.
- **Lao script is fine** and must not be escaped — a log with
  `"department": "ກົມການເງິນ"` is correct; `\u0e81\u0ebb...` means the logger
  is misconfigured. Verify UTF-8 passes through unescaped.
- **Never log a whole request or response body.** Log its shape:
  `body_size_bytes`, `field_count`, or the two or three fields that matter.

---

## Noise control

Logs that nobody reads still cost storage and, worse, hide the ones that
matter.

- **Skip health checks and static assets entirely.** `/health`, `/_next/static`,
  `/favicon.ico` at `debug` or not at all.
- **Never log inside a loop.** Aggregate and log once after:
  `{ processed: 480, failed: 3 }`, not 483 lines.
- **Watch cardinality.** A field whose value is nearly unique per request
  (`request_id` aside) makes the log store index-heavy. Free-text user input
  should not become a queryable field. `path` on the request line is the route
  pattern (`/api/v1/items/:id`), never the resolved URL; when no route matched (a 401 from
  group auth, a 404 for an unknown path) it is the group pattern or `-`.
- **Sample high-volume success paths** if a route exceeds roughly 50 req/s —
  log every failure, a fraction of successes.

---

## Verification checklist

Before considering logging work done:

- [ ] Emits JSON to stdout in prod; pretty-printed only in `local`/`dev`
- [ ] All five mandatory fields present on every line
- [ ] `request_id` on every in-request line, forwarded on every outbound call
- [ ] `actor_id` on every line written after auth; entity ids and `step` on every `warn`/`error` line
- [ ] `path` on the request line is the route pattern
- [ ] `message` static, `snake_case` fields, IDs as strings
- [ ] Redaction configured declaratively; grep the output for `token`, `cookie`, `password`
- [ ] No stack traces outside `local`/`dev`
- [ ] No `console.log` / `fmt.Println` left in the diff
- [ ] One log line per unit of work; no double-logged errors
- [ ] Lao text renders as Lao, not `\uXXXX`

---

## Deliberately out of scope

**Distributed tracing (OpenTelemetry) and application metrics are off unless `AGENTS.md` has an
`Observability:` line that names them; then `observability` says how, in the Go services.** Do not add `@vercel/otel`,
`NodeSDK`, span creation, or a `MeterProvider` to a Next.js service on the
grounds that "observability best practice" calls for it.

The reasoning: the BFF layer is thin — it holds session, talks to the identity provider, and
proxies to Go, where the actual logic lives. Traces from it mostly re-describe
what `request_id` already tells us, while costing an OTel dependency chain that
breaks on Next bundler upgrades and edge runtime, plus a collector and trace
store to operate. Business metrics belong in the Go services, where they are
cheap and meaningful.

Revisit this when a concrete question appears that `request_id` cannot answer —
typically "this is intermittently slow and I cannot tell which hop." At that
point propose the `Observability:` line; if a user asks for tracing or metrics, use
`observability`.

---

## References

Read the one matching the code being written:

- `references/typescript.md` — Pino setup, Next.js middleware, child loggers,
  the shared `ky` client, `next.config` requirements
- `references/start.md` — the same contract on TanStack Start: request middleware,
  the child logger in `context`, known gaps (route pattern, `srvx` access log)
- `references/go.md` — zap setup, Fiber middleware, context propagation,
  MySQL query logging
- `references/examples.md` — a full annotated request traced through both
  services, dev and prod output side by side, plus common anti-patterns
