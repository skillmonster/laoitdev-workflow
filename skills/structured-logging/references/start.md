# TanStack Start

The contract in `SKILL.md` is unchanged. The code lives in `start-standard` → `references/logging.md` (Pino logger and the request middleware in `src/start.ts`); this file maps each rule to Start. Checked on `@tanstack/react-start` 1.170.1 in dev, in a production build served by `srvx`, and in a Nitro build.

| Contract rule | On Start |
|---|---|
| One JSON line per request, after it finishes | A request middleware in `src/start.ts` wraps `next()`, then logs `event: 'http.request'`, `status`, `duration_ms` with a static message |
| `request_id`: reuse or generate, echo, forward | The same middleware keeps an inbound `x-request-id` that is a UUID or generates one and sets it on the response; the shared server API client (`start-server-functions`) forwards it to the Go API |
| Child logger once per request | The middleware calls `next({ context: { log, requestId } })`; server functions read `context.log` (no manual passing, no header re-read) |
| `actor_id` after authentication | The auth middleware adds the user id to `context`; the request line reads it (not wired in the test project) |
| Errors: `err` object, no stack, log once | The middleware logs `err: { type, message }` for a thrown error. Errors that Start handles itself print as plain text unless caught in `src/server.ts` *(docs, not run)* |
| `path` is the route pattern | **Not met.** The request middleware only sees the resolved URL path. Log the resolved path and record the gap in `conventions:` |
| Skip health checks and static assets | **Needs code**: the test middleware logged `/favicon.ico` 404 at `info`. Add a skip list. Under a Nitro build static assets bypassed the middleware |
| JSON only on stdout | Met by our lines. The `srvx --prod` CLI adds a plain-text access line per request and cannot be silenced; Nitro adds one plain `Listening on ...` line at start |
| No `console.log` | Same rule. Use `context.log` |

Other points:

- Start runs on Node in the Coolify target, so Pino works (no edge runtime limit as in Next.js `middleware.ts`). Nothing had to be marked external in the production or Nitro build.
- `pino-pretty` stays a shell pipe in development (`bun dev | pino-pretty`), never a transport.
- Never log the browser's request body or cookies; the baseline `redact` paths still apply.
- Browser-side logging is out of scope, as on Next.js.
