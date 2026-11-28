# Worked examples

A single request followed end to end, then a gallery of good and bad lines.

## Contents

- [Scenario](#scenario)
- [Development output](#development-output)
- [Production output](#production-output)
- [Reading it](#reading-it)
- [Failure path](#failure-path)
- [Startup and shutdown](#startup-and-shutdown)
- [Background jobs](#background-jobs)
- [Anti-pattern gallery](#anti-pattern-gallery)

---

## Scenario

A merchant uploads a bank payment-slip photo. The Next.js BFF authenticates the
session against the identity provider, forwards to the Go API, which decodes the QR, parses
the EMVCo payload, and writes a verification record.

Request ID: `01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70`

---

## Development output

Two terminals. Left is `bun dev | pino-pretty`, right is the Go service with
`ConsoleWriter`.

**`shop-bff`**

```
[08:14:22.041] INFO: session validated
    request_id: "01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70"
    event: "session.validate"
    user_id: "289471029384710"
    org_id: "289471029384711"
    duration_ms: 18
[08:14:22.058] DEBUG: slip upload received
    request_id: "01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70"
    size_bytes: 284713
    mime: "image/jpeg"
[08:14:22.612] INFO: upstream call
    request_id: "01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70"
    event: "api.call"
    method: "POST"
    path: "/api/v1/slips/verify"
    status: 200
    duration_ms: 549
[08:14:22.615] INFO: slip verified
    request_id: "01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70"
    event: "slip.verify"
    merchant_id: "MCH-000482"
    outcome: "ok"
    duration_ms: 574
```

**`shop-api`**

```
08:14:22.089 DBG slip decode started request_id=01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70 event=slip.decode
08:14:22.402 DBG qr decoded request_id=01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70 event=slip.decode preprocess=median_blur attempts=2 duration_ms=313
08:14:22.418 INF emvco payload parsed request_id=01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70 event=slip.parse tag_count=11 amount_kip=450000
08:14:22.559 WRN slow query request_id=01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70 event=db.slow_query query=slips.insert_verification rows=1 duration_ms=134
08:14:22.601 INF request completed request_id=01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70 event=http.request method=POST path=/api/v1/slips/verify status=200 duration_ms=512
```

---

## Production output

Same request. One JSON object per line, stdout, nothing else.

**`shop-bff`**

```json
{"time":"2026-08-21T08:14:22.041Z","level":"info","service":"shop-bff","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"session.validate","user_id":"289471029384710","org_id":"289471029384711","duration_ms":18,"message":"session validated"}
{"time":"2026-08-21T08:14:22.612Z","level":"info","service":"shop-bff","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"api.call","method":"POST","path":"/api/v1/slips/verify","status":200,"duration_ms":549,"message":"upstream call"}
{"time":"2026-08-21T08:14:22.615Z","level":"info","service":"shop-bff","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.verify","merchant_id":"MCH-000482","outcome":"ok","duration_ms":574,"message":"slip verified"}
```

**`shop-api`**

```json
{"time":"2026-08-21T08:14:22.418Z","level":"info","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.parse","tag_count":11,"amount_kip":450000,"message":"emvco payload parsed"}
{"time":"2026-08-21T08:14:22.559Z","level":"warn","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"db.slow_query","query":"slips.insert_verification","rows":1,"duration_ms":134,"message":"slow query"}
{"time":"2026-08-21T08:14:22.601Z","level":"info","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"http.request","method":"POST","path":"/api/v1/slips/verify","status":200,"duration_ms":512,"message":"request completed"}
```

The `debug` lines are gone — `LOG_LEVEL` defaults to `info` in prod. They can be
turned back on for one service without a redeploy.

---

## Reading it

The whole point, in one command:

```bash
docker logs shop-bff shop-api 2>&1 \
  | jq -c 'select(.request_id == "01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70")'
```

What the merged view tells you without any tracing infrastructure:

| Question | Answer | From |
|---|---|---|
| Total user-facing time? | 574 ms | BFF `slip.verify` |
| How much was the Go API? | 549 ms of it | BFF `api.call` |
| So the BFF's own overhead? | 25 ms — fine | 574 − 549 |
| Where did the Go time go? | 313 ms QR decode, 134 ms DB insert | `slip.decode`, `db.slow_query` |
| Anything worth fixing? | The DB insert at 134 ms — probably a missing index | the `warn` |
| Why was decode slow? | Two attempts; first pass failed before `median_blur` | `attempts=2` |

That is the analysis a trace waterfall would have given, reconstructed from
seven lines. The gap it leaves is genuine — you cannot see *concurrency*, only
totals, so parallel calls can't be distinguished from sequential ones. If that
question starts mattering regularly, revisit tracing.

---

## Failure path

Same request, moiré interference defeats the decoder.

```json
{"time":"2026-08-21T08:14:22.402Z","level":"warn","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.decode","attempt":2,"preprocess":"median_blur","reason":"moire_detected","message":"slip decode retry"}
{"time":"2026-08-21T08:14:22.688Z","level":"warn","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.decode","attempt":3,"preprocess":"adaptive_threshold","reason":"no_finder_pattern","message":"slip decode retry"}
{"time":"2026-08-21T08:14:22.704Z","level":"info","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.verify","outcome":"rejected","reason":"qr_unreadable","attempts":3,"duration_ms":615,"message":"slip verification rejected"}
{"time":"2026-08-21T08:14:22.709Z","level":"info","service":"shop-bff","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"api.call","method":"POST","path":"/api/v1/slips/verify","status":422,"duration_ms":648,"message":"upstream call rejected"}
```

Note the levels. A blurry photo is not an `error` — the system behaved
correctly. It is `info` with `outcome: "rejected"`, so the rejection *rate* is
still queryable (`event=slip.verify AND outcome=rejected`) without polluting
the error channel. Only the retries are `warn`, because a rising retry rate is
a real signal about image quality in the field.

Now a real failure — the parser hits a malformed tag:

```json
{"time":"2026-08-21T08:14:22.431Z","level":"error","service":"shop-api","env":"prod","request_id":"01947f2a-8c3d-7bd1-9f4e-2a1c8e5b3f70","event":"slip.parse","step":"emvco_tlv","tag":"62","offset":184,"err":{"type":"*emvco.ParseError","message":"unexpected tag 62 length 0","code":"EMVCO_TAG"},"message":"emvco parse failed"}
```

No stack. Instead: which step, which tag, which byte offset. That is enough to
open the parser at the right function — and it survives a refactor that a line
number would not.

---

## Startup and shutdown

No `request_id` — these are outside any request. Log config so a
misconfigured deploy is visible immediately, without logging the secrets
themselves.

```json
{"time":"2026-08-21T08:00:03.114Z","level":"info","service":"shop-api","env":"prod","event":"app.start","version":"1.14.2","commit":"a3f9c1e","port":8080,"db_host":"mysql.internal","idp_configured":true,"message":"service started"}
{"time":"2026-08-21T08:00:03.301Z","level":"info","service":"shop-api","env":"prod","event":"db.connect","pool_max":25,"duration_ms":187,"message":"database connected"}
{"time":"2026-08-21T15:42:11.008Z","level":"info","service":"shop-api","env":"prod","event":"app.stop","reason":"sigterm","in_flight":3,"message":"shutdown started"}
```

`"idp_configured": true` is the pattern for secrets — assert presence,
never value.

---

## Background jobs

Jobs get a `job_id` in the same slot `request_id` occupies. Log once at start
(the job may never finish) and once at the end with aggregates — never per
item.

```json
{"time":"2026-08-21T02:00:00.012Z","level":"info","service":"report-api","env":"prod","job_id":"01947e10-4a2b-7c88-b1d3-9e0f4a7c2d51","event":"job.doc_number_reset","year":2026,"message":"job started"}
{"time":"2026-08-21T02:00:04.887Z","level":"info","service":"report-api","env":"prod","job_id":"01947e10-4a2b-7c88-b1d3-9e0f4a7c2d51","event":"job.doc_number_reset","processed":1284,"failed":3,"duration_ms":4875,"message":"job completed"}
```

1284 items, two lines.

---

## Anti-pattern gallery

**Interpolated message**

```
❌ log.info(`fetched 48 merchants for org ${orgId} in 233ms`)
✅ log.info({ event: 'merchant.list', org_id: orgId, count: 48, duration_ms: 233 }, 'merchant list fetched')
```
Every interpolated line is its own unique string. You cannot count them, alert
on them, or group them.

**Reversed Pino arguments**

```
❌ log.info('merchant list fetched', { org_id: orgId })
✅ log.info({ org_id: orgId }, 'merchant list fetched')
```
The wrong order stringifies the object into the message and loses every field —
and it does not throw, so it passes review and tests.

**Numeric ID**

```
❌ { "user_id": 289471029384710 }
✅ { "user_id": "289471029384710" }
```
Identity-provider IDs (Zitadel, for example) exceed JS safe-integer range. The number form silently changes
value, and the corruption only surfaces when a lookup mysteriously misses.

**Resolved path**

```
❌ { "path": "/api/v1/merchants/MCH-000482" }
✅ { "path": "/api/v1/merchants/:id", "merchant_id": "MCH-000482" }
```
Unbounded cardinality; no way to ask "p95 latency of this endpoint".

**Intention plus outcome**

```
❌ log.info('fetching merchants'); ... ; log.info('fetched merchants')
✅ log.info({ count, duration_ms }, 'merchant list fetched')
```
Twice the volume, and the reader must correlate two lines to learn one fact.

**Double-logged error**

```
❌ repository logs → service catches, logs, rethrows → handler logs → middleware logs
✅ error propagates untouched; the request boundary logs it once with context
```
One failure becomes four lines that look like four failures, and the error rate
graph is wrong by 4×.

**Whole object dumped**

```
❌ log.info({ user }, 'user loaded')
✅ log.info({ user_id: user.id, org_id: user.orgId }, 'user loaded')
```
The first form ships tokens, email, phone, and every future field anyone adds
to the struct.

**User error at error level**

```
❌ log.error({ err }, 'validation failed')
✅ log.info({ event: 'merchant.create', outcome: 'invalid', field: 'tax_id' }, 'validation rejected')
```
If the error level fills with things nobody can act on, the team stops reading
it — and then a real outage sits unnoticed among them.

**Escaped Lao text**

```
❌ { "department": "\u0e81\u0ebb\u0ea1\u0e81\u0eb2\u0e99\u0e40\u0e87\u0eb4\u0e99" }
✅ { "department": "ກົມການເງິນ" }
```
The escaped form means a logger or collector is ASCII-forcing. It is technically
valid JSON but unsearchable by anyone typing Lao into a query box.
