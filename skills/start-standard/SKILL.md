---
name: start-standard
description: "Foundational standards for a TanStack Start (React) + TypeScript codebase — the framework skill for projects that depend on @tanstack/react-start (Next.js counterpart: nextjs-standard; the legacy Vite SPA: react-standard). Use when you set up or change infrastructure, create a feature, route, component or service, decide what runs on the server or in the browser, read environment variables, add logging, or prepare a deploy. Covers the security invariants (authorization in every server function, CSRF, secrets, cache headers), the execution model (loaders run on both sides), setup and folder layout, rendering rules (hydration, dark mode, i18n), env, logging, deploy, and the features that stay off by default."
---

# TanStack Start Standard — Read This First (Start projects)

The **framework** skill for TanStack Start. It owns **no** UI-component rules (those belong to the matched theme skill) and it does not replace `start-server-functions`, which holds the security rules for server functions. Run **`frontend-standard`** detection first to confirm the framework. For Next.js read `nextjs-standard`; for a legacy Vite SPA read `react-standard`. Never mix them.

Facts marked *(checked)* were run on `@tanstack/react-start` 1.170.1 with Vite 8, React 19 and Node 24. Facts marked *(docs)* come from the official docs and were not run here. Re-check both against the installed versions (`package.json` and the lockfile beat this text).

---

## Core Invariants (always enforced)

Ordered by what a mistake costs. 1 to 8 are security rules.

1. **A server function needs a session unless its folder is public; a server route needs its own middleware.** One global `globalAuth` in `start.ts` fails closed for functions; server routes are not covered. The Go API decides permissions. `beforeLoad` and route guards are UX, never the data boundary. See `start-server-functions`.
2. **Loaders run on the server and in the browser.** Never call the database, a secret or the filesystem from a loader or a component. Wrap it in `createServerFn` and call that.
3. **Secrets stay on the server.** Read `process.env` inside handlers or middleware, per request, never at module level. Only `VITE_*` reaches the browser: never put a secret in it. Never return a token or secret from a server function.
4. **Every server function has `.validator()`** (Zod). Validation checks shape, not permission.
5. **Writes are POST and CSRF protection is on.** A `src/start.ts` you create yourself has no CSRF protection until you register `createCsrfMiddleware` *(checked: a forged cross-origin POST succeeded without it, was rejected with 403 with it)*. A GET never changes data.
6. **Responses that depend on the user are `Cache-Control: private, no-store`.** Never `public`. Create the `QueryClient` inside `getRouter()`, never at module level.
7. **Return only the fields the screen needs.** Everything a function returns is visible in the browser's network tab.
8. **Keep Import Protection on** (it is on by default). Name server-only files `*.server.ts` (a `server/` folder alone does not protect them). Never set `importProtection.enabled: false`.
9. **Use `bun`** for every package operation, never `npm`, `yarn` or `pnpm`.
10. **Experimental features are off unless the user asks** (list in [Off by default](#off-by-default)).
11. **Every log line follows `structured-logging`.** See `references/logging.md`.
12. **Always translate user-visible strings.** `frontend-i18n` (react-i18next on Start).

---

## Where code runs

| Code | Runs on |
|---|---|
| Components, hooks, route `loader`, `beforeLoad` | **server (first request) and browser (client navigation)** |
| `createServerFn(...).handler`, request middleware, server routes | server only |
| `createServerOnlyFn` / `createClientOnlyFn` | server only / browser only; throws on the wrong side |
| `createIsomorphicFn().server(a).client(b)` | different code per side |
| `<ClientOnly fallback>` / `useHydrated()` | browser only, after hydration |

A loader that works on a page refresh can break on client navigation because it runs in the browser then *(docs)*. Test both: open the page directly **and** navigate to it from another route.

---

## Setup

Scaffold with bun (checked flags, full list and generated files in `references/setup.md`):

```bash
bunx @tanstack/cli@latest create <name> --framework React --build-tool vite --blank --no-git --no-intent \
  --package-manager bun --toolchain eslint --non-interactive --target-dir <path>
```

- `@tanstack/react-start` and `@tanstack/react-router` are both in the scaffold's `dependencies`. Vite 8 or newer is required (Vite is an optional peer; Rsbuild is the alternative).
- The scaffold has **no `typecheck` and no `test` script**. Add them (see [Verify](#verify)).
- `routeTree.gen.ts` appears on the first `vite dev` or `vite build`. Never edit it.
- After `bun add`, restart `vite dev`. Adding a package while it runs can break React in the browser with `Invalid hook call` *(checked)*.
- Add the UI library from the matched theme skill.

---

## Folder structure

```
src/
├── router.tsx              # getRouter(): returns a NEW router on every call (once per request on the server)
├── start.ts                # createStart: requestMiddleware = [CSRF first, then the request logger]
├── routeTree.gen.ts        # generated, never edited
├── routes/                 # routing ONLY: __root.tsx, index.tsx, _layout.tsx, _layout/orders.tsx, ...
├── features/<feature>/     # the layers of feature-architecture
│   ├── server/             # <feature>.functions.ts (createServerFn wrappers), <feature>.server.ts (server-only helpers)
│   └── components/ hooks/ schemas/ types/ constants/
├── core/                   # api/ (server HTTP client), i18n/, theme/, providers
└── lib/                    # logger.ts
```

- Route files live only under `src/routes/`. Nothing in `features/` imports from `routes/`.
- `*.functions.ts` files hold `createServerFn` wrappers and are safe to import anywhere (static imports only, never `await import()` for a server function). `*.server.ts` files hold helpers (DB, API client) imported only inside handlers.
- Import with the `@/` alias (the scaffold sets `#/*` and `@/*`; `resolve.tsconfigPaths: true` in `vite.config.ts`).

---

## Root route and router

```tsx
// src/routes/__root.tsx
export const Route = createRootRoute({
  head: () => ({ meta: [{ charSet: 'utf-8' }, { name: 'viewport', content: 'width=device-width, initial-scale=1' }, { title: '...' }] }),
  component: RootComponent,      // providers that need route data (i18n), then <Outlet />
  shellComponent: RootDocument,  // <html>, <HeadContent />, <Scripts />, document-level providers and the theme script
})
```

- `HeadContent` goes in `<head>` and `Scripts` at the end of `<body>`. Forgetting either breaks the app.
- `getRouter()` must return a new instance each call. Per-request state (QueryClient, i18n) is created from it or inside the root component, never in a module-level variable.
- A server function in a root or layout `beforeLoad` runs once per client navigation *(checked: two requests in one navigation)*. Prefer a loader with a long `staleTime`, or Query, for data that rarely changes.
- Page-level routing, search params and guards: `react-tanstack-router`. URL filters: `frontend-filter-pattern`.

---

## Data and mutations

- **Reads:** a loader calls a server function that calls the Go API. TanStack Query is optional: use it only when `@tanstack/react-query` is in `package.json` (then read `tanstack-query`; create the client in `getRouter()` and connect it with `@tanstack/react-router-ssr-query` *(docs, not run)*). Absent ⇒ loaders and server functions only.
- **Writes:** a server function called with `useServerFn`, wrapped in `useMutation` when Query is installed. Read `start-server-functions`.
- **API client:** one shared server-side module in `core/api/` reads `API_BASE_URL` per call, adds the session token from the cookie, and forwards `x-request-id`. Call sites never use a bare `fetch`.
- **Session:** the token lives in an httpOnly cookie that the login server function sets. The browser never receives it. See `start-server-functions` → `references/auth-bff.md`.

---

## Rendering rules

The server HTML and the first browser render must match. Details and code in `references/rendering.md`.

- Never read `localStorage`, `window` or the clock while rendering. If the server throws during render, the response is still **HTTP 200**, the HTML is an empty shell and the page renders only in the browser *(checked)*. Read the server log, not just the status.
- Locale and time zone come from a cookie, not from the browser at render time. Create **one i18next instance per request** *(checked: 40 concurrent requests, no language mix)*.
- Dark mode: a blocking script in `<head>` sets the class before first paint; the provider's first render must not depend on the stored mode. MUI 7 does this with `InitColorSchemeScript` *(checked)*.
- Use `<ClientOnly>` or `ssr: false` / `ssr: 'data-only'` on a route only when something truly needs the browser.

---

## Environment, logging, deploy

- **Env:** server values are read as `process.env.X` inside handlers. Browser values use `VITE_*` and are replaced at build time. A build-time constant such as the app version uses `define` in `vite.config.ts` and works in the server HTML, server functions and the client bundle *(checked)*.
- **Logging:** one JSON object per line from Pino, a request middleware that sets `x-request-id`, and `structured-logging` field names. Known gaps (route pattern, noise, the `srvx` access log) are in `references/logging.md`.
- **Deploy:** the target is a long-lived Node container. Build output is `dist/client` and `dist/server/server.js`. How to serve it, caching and CDN rules: `references/deploy.md`.

---

## Off by default

Do not enable these unless the user asks, and say once that they are experimental: Server Components (`rsc`), Early Hints, CDN asset rewriting (`transformAssets`), `generateFunctionId`, Deferred Hydration (`Hydrate`), CSS inlining (`inlineCss`), the Vitest test-runner plugin, OpenTelemetry. Notes and what was checked: `references/experimental.md`.

---

## Verify

The scaffold ships `lint` and `build` only. Add these scripts, then use them as the role's `verify:`:

```json
"typecheck": "tsc --noEmit",
"test": "vitest run --passWithNoTests"
```

`verify:` = `bun run lint && bun run typecheck && bun run test && bun run build`. The scaffold's ESLint config is strict (`@typescript-eslint/no-unnecessary-condition`, `ban-ts-comment`); fix findings, do not disable rules.

---

## References

Read the one matching the work:

- `references/setup.md` — scaffold flags, generated files, config, aliases, versions
- `references/rendering.md` — hydration rules, theme script, i18n per request, selective SSR, prerender and SPA mode
- `references/logging.md` — Pino and the request middleware, with its known gaps
- `references/deploy.md` — serving the build, env, caching, CDN, Cloudflare notes
- `references/experimental.md` — features that stay off, and what was checked
- `references/boundaries.md` — Import Protection, the `server/` folder trap, `createServerOnlyFn` and `createIsomorphicFn`
- `references/errors.md` — error boundaries and the error-message leak
- `references/seo.md` — head tags, JSON-LD escaping, sitemap, robots
