# TypeScript / Next.js

The Pino setup and the logger module below apply to any Node TypeScript service. The middleware, `next.config`, `headers()` and `instrumentation.ts` parts are Next.js; for **TanStack Start** read `start.md`.

Pino, configured to emit the contract field names rather than its own defaults.

## Contents

- [Install](#install)
- [The logger module](#the-logger-module)
- [next.config](#nextconfig)
- [Middleware — request ID](#middleware--request-id)
- [Getting a request-bound logger](#getting-a-request-bound-logger)
- [The shared ky client](#the-shared-ky-client)
- [Framework error hook](#framework-error-hook)
- [Client-side](#client-side)
- [Gotchas](#gotchas)

---

## Install

```bash
bun add pino
bun add -d pino-pretty
```

Nothing else. No transport packages, no OTel packages.

---

## The logger module

`lib/logger.ts` — the single place logger config lives. Nothing else in the
codebase calls `pino()`.

```ts
import pino from 'pino'

type ErrLike = Error & { code?: string | number; status?: number }

const env = process.env.APP_ENV ?? 'local'
const isLocal = env === 'local' || env === 'dev'

const errSerializer = (err: ErrLike) => ({
  type: err.name,
  message: err.message,
  ...(err.code !== undefined && { code: err.code }),
  ...(err.status !== undefined && { status: err.status }),
  ...(isLocal && err.stack ? { stack: err.stack } : {}),
})

export const logger = pino({
  level: process.env.LOG_LEVEL ?? (isLocal ? 'debug' : 'info'),

  // Contract field names. Pino's defaults are `msg`, epoch `time`, numeric
  // `level` — all three must be overridden or Go and TS logs won't join.
  messageKey: 'message',
  timestamp: pino.stdTimeFunctions.isoTime,
  formatters: {
    level: (label) => ({ level: label }),
  },

  // Setting `base` also drops Pino's default hostname + pid: noise in a container.
  base: {
    service: process.env.SERVICE_NAME ?? 'shop-bff',
    env,
  },

  serializers: {
    err: errSerializer,
    error: errSerializer, // safety net if someone uses the wrong key
  },

  redact: {
    paths: [
      '*.password',
      '*.access_token',
      '*.id_token',
      '*.refresh_token',
      '*.client_secret',
      '*.session',
      'headers.cookie',
      'headers.authorization',
      'req.headers.cookie',
      'req.headers.authorization',
    ],
    censor: '[redacted]',
  },
})
```

Never add a `bindings` formatter that returns `{}`: it removes `service` and `env` from
every line along with `hostname` and `pid`.

---

## next.config

```ts
const nextConfig = {
  serverExternalPackages: ['pino', 'pino-pretty'],
  output: 'standalone',
}
```

`serverExternalPackages` keeps Pino out of the bundle. Without it, the bundler
mangles Pino's dynamic requires and it fails at runtime — usually only in the
production build, which makes it an unpleasant surprise.

Field name in Next 15+. On Next 13/14 it is
`experimental.serverComponentsExternalPackages`.

---

## Middleware — request ID

`middleware.ts` runs on the edge runtime, where Pino cannot run. That is fine:
middleware's only logging job is minting the ID.

```ts
import { NextResponse, type NextRequest } from 'next/server'

const UUID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i
const SKIP = /^\/(_next|favicon\.ico|health|.*\.(png|jpg|svg|woff2?))/

export function middleware(req: NextRequest) {
  const inbound = req.headers.get('x-request-id') ?? ''
  const requestId = UUID.test(inbound) ? inbound : crypto.randomUUID() // outside input: only a UUID is kept

  const headers = new Headers(req.headers)
  headers.set('x-request-id', requestId)

  const res = NextResponse.next({ request: { headers } })
  res.headers.set('x-request-id', requestId) // echo to caller
  return res
}

export const config = { matcher: ['/((?!_next/static|_next/image|favicon.ico).*)'] }
```

`crypto.randomUUID()` is available on the edge runtime — no polyfill, no
`uuid` package.

Reusing an inbound `x-request-id` rather than always generating is what lets a
caller's ID survive the whole chain.

---

## Getting a request-bound logger

`lib/log-context.ts`:

```ts
import { headers } from 'next/headers'
import { logger } from './logger'

export async function getLogger() {
  const h = await headers()
  return logger.child({ request_id: h.get('x-request-id') ?? undefined })
}
```

Usage in a route handler, server action, or RSC:

```ts
export async function POST(req: Request) {
  const log = await getLogger()
  const started = Date.now()

  try {
    const result = await verifySlip(await req.json())
    log.info(
      { event: 'slip.verify', merchant_id: result.merchantId, outcome: 'ok', duration_ms: Date.now() - started },
      'slip verified',
    )
    return Response.json(result)
  } catch (err) {
    log.error(
      { err, event: 'slip.verify', step: 'emvco_parse', duration_ms: Date.now() - started },
      'slip verification failed',
    )
    return Response.json({ error: 'verification_failed' }, { status: 422 })
  }
}
```

For a deeper function that shouldn't reach for `headers()` itself, pass the
child logger down as an argument. That keeps it testable and makes the
dependency visible.

---

## The shared ky client

This is where the chain most often breaks. This project's HTTP client is
**`ky`**, not raw `fetch` (see `nextjs-standard` — `ky` composes with Next's own
fetch patching, which a hand-rolled wrapper would bypass). Put ID forwarding and
the outcome log line in `ky`'s `hooks`, on the one `serverKy` instance every
service imports — never at call sites.

```ts
// src/core/api/server-ky.ts
import 'server-only'
import ky from 'ky'
import { headers } from 'next/headers'
import { logger } from '@/lib/logger'

export const serverKy = ky.create({
  prefix: process.env.API_BASE_URL,
  hooks: {
    beforeRequest: [
      async ({ request, options }) => {
        const h = await headers()
        const requestId = h.get('x-request-id') ?? undefined
        if (requestId) request.headers.set('x-request-id', requestId)
        // Not a WeakMap keyed by request: ky hands afterResponse a clone, so the lookup misses.
        options.context.startedAt = Date.now()
      },
    ],
    afterResponse: [
      async ({ request, options, response }) => {
        const h = await headers()
        const log = logger.child({ request_id: h.get('x-request-id') ?? undefined })
        const duration_ms = Date.now() - Number(options.context.startedAt) // after a retry: since the first attempt
        const fields = {
          event: 'api.call',
          method: request.method,
          path: new URL(request.url).pathname,
          status: response.status,
          duration_ms,
        }

        // 5xx is ours; 4xx is usually the caller's and shouldn't page anyone.
        if (response.status >= 500) log.error(fields, 'upstream call failed')
        else if (response.status >= 400) log.warn(fields, 'upstream call rejected')
        else log.info(fields, 'upstream call')
      },
    ],
  },
})
```

> **ky 2** (checked on 2.3.0). A project still on ky 1 writes `prefixUrl` for `prefix`, and its hooks take positional arguments: `(request, options)` in `beforeRequest`, `(request, options, response)` in `afterResponse`.

`ky`'s `.extend()` (used for `withAuth(token)` — see `nextjs-server-actions` →
`references/action-client.md`) merges `hooks` rather than replacing them, so
every extended instance still runs this logging without redeclaring it.

Log `path` from endpoint constants where possible, not a resolved detail URL —
`your-features/:id`, not `your-features/MCH-000482`. The resolved form is
unbounded cardinality and makes grouping by endpoint impossible; if the service
layer builds paths with an id already interpolated, prefer logging the endpoint
constant's name instead of `request.url`.

---

## Framework error hook

`instrumentation.ts` catches errors Next handles before your code sees them.

```ts
export function register() {}

export async function onRequestError(err: unknown, req: { path: string }) {
  const { logger } = await import('./lib/logger')
  logger.error({ err, path: req.path }, 'unhandled request error')
}
```

`request_id` is unavailable here — `headers()` isn't callable in this hook. That
is acceptable: these should be rare, and `path` plus `time` is enough to find
the neighbouring lines.

---

## Client-side

Browser logging is a different problem with different tradeoffs and is **not**
covered by this contract. Do not import `lib/logger.ts` into a client
component — Pino will be bundled and shipped to the browser.

If browser errors matter, use a dedicated error-reporting service rather than
inventing a log pipeline. Read the `x-request-id` response header and attach it
to the report so browser and server sides can be joined.

---

## Gotchas

**`pino-pretty` is a dev-only pipe, never a transport.** Configuring it via
`transport: {}` spawns a worker thread, which breaks under the Next bundler.
Use the shell instead: `bun dev | pino-pretty`.

**Edge runtime cannot run Pino.** Anything in `middleware.ts` or a route with
`export const runtime = 'edge'` gets no logger. Design around it — the edge
layer generates the ID and does nothing else.

**Serverless flush.** On a platform that freezes the process after a response,
buffered lines can be lost. Not an issue on Coolify (long-lived container), but
relevant if a service ever moves to a serverless host.

**`logger.child()` is cheap.** Create one per request without hesitation;
creating one per log call is the wasteful pattern, not per request.

**Argument order.** Pino takes the object **first**: `log.info({ ...fields }, 'message')`.
Reversed, the object is stringified into the message and every field is lost —
and it does not error, so it survives review.
