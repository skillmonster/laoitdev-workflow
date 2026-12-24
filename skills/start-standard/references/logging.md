# Logging on Start (Pino + request middleware)

The contract (fields, levels, redaction, request id) is the `structured-logging` skill. This file is how to wire it on Start. Checked in dev, in a production build served by `srvx`, and in a Nitro build.

## Logger

```ts
// src/lib/logger.ts
import pino from 'pino'

export const logger = pino({
  level: process.env.LOG_LEVEL ?? 'info',
  messageKey: 'message',
  base: { service: '<service-name>', env: process.env.APP_ENV ?? 'local' },
  timestamp: () => `,"time":"${new Date().toISOString()}"`,
  formatters: { level: (label) => ({ level: label }) },
  redact: { paths: ['*.password', 'headers.cookie', 'headers.authorization'], censor: '[redacted]' },
})
```

Extend `redact` with the baseline paths of `structured-logging`. Pino ran in the production build under Node with no bundler setting.

## Request middleware

```ts
// src/start.ts
import { createCsrfMiddleware, createMiddleware, createStart } from '@tanstack/react-start'
import { logger } from './lib/logger'

const UUID = /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i

const requestLogger = createMiddleware().server(async ({ request, next }) => {
  const inbound = request.headers.get('x-request-id') ?? ''
  const requestId = UUID.test(inbound) ? inbound : crypto.randomUUID() // outside input: only a UUID is kept
  const started = Date.now()
  const log = logger.child({ request_id: requestId })
  try {
    const result = await next({ context: { log, requestId } })
    // `response` is undefined when a server function returned null or undefined *(checked: an unguarded read gave HTTP 500)*
    const response = (result as { response?: Response }).response
    response?.headers.set('x-request-id', requestId)
    log.info({ event: 'http.request', method: request.method, path: new URL(request.url).pathname,
      status: response?.status, duration_ms: Date.now() - started }, 'request completed')
    return result
  } catch (error) {
    log.error({ event: 'http.request', err: { type: (error as Error).name, message: (error as Error).message },
      duration_ms: Date.now() - started }, 'request failed')
    throw error
  }
})

export const startInstance = createStart(() => ({
  requestMiddleware: [createCsrfMiddleware({ filter: (ctx) => ctx.handlerType === 'serverFn' }), requestLogger],
}))
```

Result: an inbound `x-request-id` is reused, a new one is generated otherwise, and it is echoed on the response. The `log` child logger travels in the middleware `context` to server functions; use it there and forward `requestId` to the Go API (`x-request-id` header, in the shared API client).

## Known gaps against the contract

1. **`path` is the resolved path** (`/orders/42`), not the route pattern. The request middleware does not know the matched route. Until a better hook is found, log the resolved path and say so in `conventions:`.
2. **Noise:** every page request, including `/favicon.ico` 404s, is logged at `info`. Add a skip list (`/health`, `/favicon.ico`, static prefixes) before logging.
3. **`actor_id`** needs the auth middleware to put the user id in `context` and the request line to read it.
4. **Errors that Start handles itself** (uncaught render or loader errors) are printed by Start to the console as plain text, not through this logger. Catch at the server entry (`src/server.ts`, `createServerEntry`) when that matters *(docs, not run)*.
5. **The `srvx --prod` CLI prints its own plain-text access line for every request** and has no flag to turn it off *(checked in its source)*. With it, stdout is not JSON-only. A Nitro build printed only our JSON lines plus one plain `Listening on ...` startup line *(checked)*. Details in `deploy.md`.
6. `console.log` in a handler is not allowed; use `log`.
7. Do not log the whole request or a body; log its size or a few fields.
