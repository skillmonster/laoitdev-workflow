---
name: start-server-functions
description: "Server functions and the data boundary on TanStack Start: createServerFn with .validator(), auth middleware, CSRF, session cookies, calling the Go API from the server, cache headers, and probes that prove a function rejects an unauthorized caller. Read BEFORE writing any server function, server route, middleware, login or logout, or any code that reads or writes data in a Start project (the Start replacement for Next.js Server Actions and for the write side of TanStack Query). Triggers: 'add an endpoint', 'save this form', 'protect this route', 'login', 'session', 'delete button', 'call the API'."
---

# Server functions on TanStack Start

A server function is an RPC the browser calls, but its handler runs only on the server. It is also **a public HTTP endpoint**: anyone can call it with `curl`, with or without your UI. This skill holds the security rules and the patterns. The framework rules are in `start-standard`; Zod syntax is in `zod-schema`; the form side is `tanstack-form`.

Facts marked *(checked)* were run on `@tanstack/react-start` 1.170.1 (production build, a fake Go API, `curl` and a real browser). *(docs)* means official docs only.

---

## Core Invariants (always enforced)

1. **A server function needs a session unless its folder is listed as public.** One `globalAuth` in `src/start.ts` (`functionMiddleware`) rejects a call with no `session` cookie. Only files under `PUBLIC_DIRS` (default `src/features/auth/server/`: login, logout, getMe) skip it. A new function is private until someone moves it: it fails closed. Without a middleware a function returned data to a caller with no cookie *(checked)*. `beforeLoad` is route UX, not protection.
2. **`.validator()` on every function that takes input** (Zod). Validate values that arrive through `sendContext` from a client middleware too. Validation checks shape; it does not grant access.
3. **Do not copy the Go API's permission rules into the BFF.** Forward the caller's token and let the Go API decide roles and ownership. Never take a user id from the input to decide what the caller may see; the id comes from the session or the API.
4. **Writes are `method: 'POST'`. A GET never changes data.**
5. **`createCsrfMiddleware` is registered in `src/start.ts`.** Without it a forged cross-origin POST succeeded and set a cookie; with it the same request, and any request with no `Origin`/`Sec-Fetch-Site`, got 403 *(checked)*. With it on, even a GET call needs same-origin headers.
6. **Return only what the screen needs. Never return a token or secret.** Login returns `{ ok }`; the token goes into an httpOnly cookie.
7. **Responses that depend on the user carry `Cache-Control: private, no-store`** (`setResponseHeader`). Never `public`.
8. **A failed call is not a failed HTTP status.** An `Unauthorized` error came back as **HTTP 200** with an error payload *(checked)*. Tests and monitors read the body. Use `throw redirect(...)` and `throw notFound()` for those flows; a returned `Response` with a redirect status is followed by the browser first.
9. **Return serializable, typed values.** A return typed `unknown` does not compile (strict serialization).
10. **Read env per request** (`process.env.API_BASE_URL` inside the handler), not at module level.

---

## Anatomy

```ts
// features/orders/server/orders.functions.ts
import { createServerFn } from '@tanstack/react-start'
import { setResponseHeader } from '@tanstack/react-start/server'
import { z } from 'zod'
import { apiFor } from '@/core/server/api-for.server'
import { failApi } from '@/core/server/api-errors'

const idSchema = z.object({ id: z.string().min(1) })

export const getOrder = createServerFn({ method: 'GET' })   // 1. no .middleware(): globalAuth already ran
  .validator(idSchema)                                       // 2. shape of the input
  .handler(async ({ data, context }) => {
    setResponseHeader('Cache-Control', 'private, no-store')  // 7
    try {
      return await apiFor(context.requestId).get<Order>(`orders/${data.id}`)   // 3: the Go API decides access
    } catch (e) {
      return failApi(e)                                      // 401 -> /login, 403 or other -> a safe code
    }
  })
```

- `.validator()` is the method name in 1.170.1; `.inputValidator()` does not exist *(checked)*.
- The call takes one argument: `getOrder({ data: { id } })`.
- Files: `*.functions.ts` hold the `createServerFn` wrappers and are safe to import anywhere with a static import (the build swaps the handler for a network stub in the browser). `*.server.ts` hold helpers (API client, `apiFor`) imported only inside handlers. Never `await import()` a server function.
- Errors: `throw new Error('...')` reaches the caller as a message. `throw redirect({ to: '/login' })` and `throw notFound()` are handled by the router. Zod validator failures reach the browser as a raw JSON list of issues *(checked)*: never print `error.message` for them.
- **Return an object, never `null` or `undefined`.** A function that returned `null` left `result.response` undefined in the request middleware and the logger crashed with HTTP 500 *(checked)*. Return `{ me }`, not `me`.

## Authentication in one place (fail-closed)

```ts
// core/server/global-auth.ts
const PUBLIC_DIRS = ['src/features/auth/server/']   // the only folders whose functions need no session

export const globalAuth = createMiddleware({ type: 'function' }).server(async ({ next, serverFnMeta }) => {
  if (PUBLIC_DIRS.some((d) => serverFnMeta.filename.startsWith(d))) return next()
  if (!transport().hasSession()) throw new Error('Unauthorized')   // is the session cookie present? (the transport knows its name)
  return next()
})

// start.ts
createStart(() => ({ functionMiddleware: [globalAuth], requestMiddleware: [csrf, requestLogger] }))
```

Checked on a production build: a function in `features/auth/server/` answered with no cookie; `listCategories`, with no `.middleware()`, answered `Unauthorized`, and with a cookie returned data. It runs before per-function middleware *(checked)*.

- **It proves a session exists. It does not grant anything.** The Go API validates the token and decides roles and ownership (invariant 3). The handler gets a client bound to the token and request id from `apiFor(context.requestId)` (`core/server/api-for.server.ts`, code in `references/auth-bff.md`). A global middleware cannot add typed context to handlers, which is why `apiFor` exists.
- **Keep `apiFor` in a `*.server.ts` file, not in `global-auth.ts`.** `start.ts` is in the client bundle's import graph; a server-only import in it fails the build *(checked)*.
- **The public list is a folder rule.** A private function placed in a public folder is open. Review the list (probe P6) and keep it to login, logout and getMe.
- **More middleware stacks on top**: `.middleware([auditMiddleware])` on a function runs after `globalAuth` *(checked)*. Use it for logging, not for permissions.
- **Do not wrap `createServerFn` in your own helper** (`authedFn('POST')`, to avoid repeating a line). The compiler only strips the handler when it sees `createServerFn(...)` in the file: the helper version failed the build with the server import in the client bundle *(checked)*.
- Server routes group with a pathless layout and `server.middleware` (`references/server-routes.md`); pages use the `_layout` `beforeLoad` (UX only).
- **Roles and permissions:** do not copy rules here. The `getMe` function returns the roles and permissions the Go API reports; pages and buttons use them (`references/auth-bff.md`, "Permissions in the UI"). A coarse role check per function is an extra layer you may add; the Go API stays the authority.

---

## Calling a server function

```tsx
// read in a loader (runs on the server first, in the browser on navigation)
export const Route = createFileRoute('/_layout/orders')({ loader: () => getOrders() })

// write from a component
const save = useServerFn(saveOrder)                       // a plain function: no data, no isLoading
const mutation = useMutation({                            // only when @tanstack/react-query is installed
  mutationFn: (input: SaveInput) => save({ data: input }),
  onSuccess: () => queryClient.invalidateQueries({ queryKey: ordersKeys.all }),
})
```

- Without Query, call the function in the submit handler, keep `isPending` and the error in component state (or in `tanstack-form`), then `router.invalidate()` to reload loader data.
- `queryClient.invalidateQueries` refreshes Query data; `router.invalidate()` reloads loader data and route context. Use both only when a mutation changes both (a login does).
- A form that must work before the page hydrates: `<form method="post" action={fn.url} encType="multipart/form-data">` with a FormData validator, and `throw redirect(...)` on success. See `references/advanced.md`.
- Disable the fields until `useHydrated()` is true when the form needs JavaScript.

---

## Calling the Go API

`core/api/server-api.ts` (server only) holds one `send` (the only `fetch`; adds `x-request-id`), one `parse` and `ApiError(status, code)`; it never puts the raw body in a message. Credentials come from the **transport** that matches the Go API's auth model: `bearer`, `bearer-refresh` or `cookie-forward` (`AUTH_TRANSPORT`, recorded as `auth transport:` in `AGENTS.md`). Handlers never see it: they call `apiFor(context.requestId).get(...)`. A 401 means the session ended: every handler catches with `failApi(e)`. Interface, `apiFor`, `failApi` and the transport table: `references/auth-bff.md`.

---

## Login, session, protected routes

Code and checks in `references/auth-bff.md`. In short: the login function validates and calls `transport().login`, which sets httpOnly cookies with `setCookie` (never `setResponseHeader('Set-Cookie', ...)`, which overwrites other cookies); it returns only `{ ok }`. A layout route `_layout` redirects to `/login` in `beforeLoad` when no session exists. That redirect is UX; every function behind it is protected by `globalAuth` and the Go API. Validate the post-login `redirect` search param: only a path that starts with a single `/`.

---

## Prove it: probes

A review accepts a server function only when the probes in `references/probes.md` were run on a build: the function with no cookie, the function with a cookie, a forged cross-origin POST, and a control (a user without the permission). They need `Origin` and `Sec-Fetch-Site: same-origin` headers or CSRF answers first. Stable function URLs for a probe build come from the experimental `generateFunctionId` (probe build only).

---

## Gotchas

- Adding a Start `src/start.ts` removes the default CSRF protection; register it yourself.
- Hashed function ids are the default and are not guessable from file names. Do not rely on that for security.
- A module-level `const log = ...` or `let cache = ...` in a `.server.ts` file is shared by all users on the server. Per-user state goes in `context` or the session.
- `useServerFn` only wraps the function so redirects and `notFound` work; it adds no loading state.
- `getRequest().signal` aborts when the client disconnects *(checked)*; stop long work on it.
- A server function called in a root `beforeLoad` runs on every client navigation.
- `unknown` return types and non-serializable values (class instances, functions) fail the typecheck.
- The request id is in the handler `context` (typed) but not in a function middleware's incoming context: read it through a guard there.

## References

- `references/auth-bff.md` — the transport interface, login, logout, `getMe` with permissions, the `_layout` guard, `/forbidden`, `apiFor`, `failApi`, safe redirect
- `auth-bearer.md`, `auth-refresh.md`, `auth-cookie-forward.md` — read only the one for the project's `auth transport:`
- `references/probes.md` — the security probes with commands and expected results
- `references/crud.md` — a whole feature (list, create, edit, delete) without Query, form and error rules
- `references/advanced.md` — native forms (`.url`), cancellation, raw responses, function ids
- `references/server-routes.md` — HTTP endpoints (webhooks, sitemap); they are NOT covered by the server-function CSRF filter
