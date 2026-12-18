# Deploy and runtime (Start)

Target: a long-lived Node container (Coolify → Docker). `bun run build` writes `dist/client` (static files) and `dist/server/server.js` (a fetch handler).

## Serving the build: choose one and record it in `conventions:`

| Option | How | Checked |
|---|---|---|
| `srvx` CLI | `bunx srvx --prod --port=<port> -s ../client dist/server/server.js` (`-s` is relative to the entry file's folder) | Works, serves static files. **Always prints a plain-text access log line per request; no flag turns it off.** |
| Nitro | scaffold or add with `--deployment nitro`; `vite.config.ts` gets `nitro()`. Build to `.output/`, run `PORT=<port> node .output/server/index.mjs` | Works. The scaffold adds `nitro` **3.0.260610-beta**, a beta package. stdout: our JSON lines plus one plain `Listening on ...` line. Static assets bypass the request middleware. |
| Custom entry with `srvx`'s `serve()` and no logger middleware | a small `server.ts` | Not run. |

Ask the user which one before choosing. Whatever runs the build, set `NODE_ENV=production`.

## Environment

- Read `process.env.X` inside handlers or middleware, per request. A module-level read breaks on platforms that inject env per request (Cloudflare Workers) and can inline a secret into the browser bundle.
- Browser values use `VITE_*` and are fixed at build time, so they must exist in the build environment.
- `API_BASE_URL` (server only) points at the Go API.
- `AUTH_TRANSPORT` (`bearer`, `bearer-refresh`, `cookie-forward`) and, for `cookie-forward`, `GO_COOKIES` (the Go API's cookie names, default `sid,csrf`): both server only. `bearer-refresh` keeps its refresh state in process memory: run one instance or see `start-server-functions` → `references/auth-refresh.md`.
- Keep the session cookie `Secure` in production (`secure: process.env.NODE_ENV === 'production'`). Not inspected over HTTPS here.

## Caching and a CDN

Start has no hidden cache. What is cached is decided by the headers you set.

- Anything that depends on the user: `Cache-Control: private, no-store`. Never `public` (a CDN would serve one user's response to another).
- Public, user-independent data: `public, max-age=...` and `s-maxage` / `stale-while-revalidate` for the CDN.
- ISR is only HTTP cache headers plus the CDN; on-demand revalidation means your own endpoint that purges the CDN (*docs*).
- Early Hints and `Link` headers may only name public, stable URLs (*docs*, experimental).
- SPA mode behind a CDN needs a rewrite of unknown paths to `/_shell.html` and an exception for `/_serverFn/*` (*docs*).
- Test the final response headers through the real host and CDN, with two accounts, as in `start-server-functions` → `references/probes.md`.

## Cloudflare (docs, not run)

Use `@cloudflare/vite-plugin` with `viteEnvironment: { name: 'ssr' }`, `main: "@tanstack/react-start/server-entry"` and `nodejs_compat` in `wrangler.jsonc`. Do not pass `--config wrangler.jsonc` to `wrangler deploy` (it skips the generated config). Choose the environment at build time (`CLOUDFLARE_ENV=...`). Pino and per-request env reading need care on Workers; this was not tried.

## Health check

Add a server route for `/health` that returns `{ status: 'ok' }` without touching the database unless asked, outside the request logger's noise (skip it in the logger). Do not expose `/metrics` or `/admin/errors` examples from the docs without authentication.
