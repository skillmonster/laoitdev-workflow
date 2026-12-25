# Login, session and protected routes (Start as the BFF in front of the Go API)

The browser never sees the Go API's credentials. A server function logs in, the BFF keeps the credentials in httpOnly cookies, and every later server function sends them to the Go API. **How** the credentials are kept and sent depends on the Go API's auth model, so it lives in one file, the *transport*:

| `AUTH_TRANSPORT` | The Go API... | Read |
|---|---|---|
| `bearer` (default) | returns one token | `auth-bearer.md` |
| `bearer-refresh` | returns an access token and a rotating refresh token | `auth-refresh.md` |
| `cookie-forward` | sets its own session cookie (and maybe its own CSRF token) | `auth-cookie-forward.md` |

The project records the choice at scaffold time (`auth transport:` under `conventions:` in `AGENTS.md`) and `.env` sets `AUTH_TRANSPORT`. **Read only the matching file.** Everything on this page is the same for all three: handlers, `globalAuth`, `apiFor`, `failApi`, `failForm`, `getMeFn`, permissions, `/forbidden`, probes. Swapping the model changed only the transport files, not one handler *(checked: the same build ran all three against a fake Go API in each mode)*.

Checked on a production build with a fake Go API, `curl` and a real browser. Not checked: a real Go API, HTTPS (`Secure`, the `__Host-` prefix), more than one server instance.

## The transport

```ts
// core/api/transports/types.ts  (the interface; one implementation per model)
export type Req = { method?: string; body?: unknown; headers?: Record<string, string>; requestId?: string }
export type Transport = {
  hasSession: () => boolean                                   // read by globalAuth: is a session cookie present?
  login: (c: { email: string; password: string }) => Promise<'ok' | 'invalid_credentials'>
  request: <T>(path: string, r: Req) => Promise<T>            // adds credentials, throws ApiError on a non-2xx
  logout: (requestId?: string) => Promise<void>
  clear: () => void                                           // delete every cookie this transport set
}

// core/api/transport.server.ts: the only place that knows the model
export function transport(): Transport {
  switch (process.env.AUTH_TRANSPORT ?? 'bearer') {
    case 'bearer-refresh': return refreshing
    case 'cookie-forward': return cookieForward
    default: return bearer
  }
}
```

The HTTP layer is shared (`core/api/server-api.ts`, server only): `ApiError` (below), `send(path, { method, body, headers, requestId })` (the one `fetch`; adds `content-type` and `x-request-id`) and `parse<T>(res)` (throws `ApiError` on non-2xx). A transport adds its credentials and calls them.

```ts
// core/api/server-api.ts (the error part)
import { toAppError, type AppError } from './api-error'          // frontend-i18n references/api-errors.md

export class ApiError extends Error {
  constructor(readonly info: AppError) { super(info.code) }      // the message is the code, never the raw body
  get status() { return this.info.status }
  get code() { return this.info.code }
}
export async function parse<T>(res: Response): Promise<T> {
  if (!res.ok) throw new ApiError(toAppError(res.status, await res.json().catch(() => undefined)))
  return (res.status === 204 ? undefined : await res.json()) as T
}
```

## Login, logout, getMe (the same for every transport)

```ts
// features/auth/server/auth.functions.ts   (a public folder: see globalAuth)
export const loginFn = createServerFn({ method: 'POST' })
  .validator(loginSchema)                                       // z.object({ email: z.email(), password: z.string().min(1) })
  .handler(async ({ data }) => {
    try {
      const r = await transport().login(data)
      return r === 'ok' ? { ok: true as const } : { ok: false as const, error: clientError(401, 'INVALID_CREDENTIALS') }   // no hint which part failed
    } catch (e) {
      return failForm(e)                                        // 422 fields, 429, 5xx: never the upstream message
    }
  })

export const logoutFn = createServerFn({ method: 'POST' }).handler(async ({ context }) => {
  await transport().logout(context.requestId)                   // revokes at the Go API where the model has a server-side session
  return { ok: true as const }
})

export const getMeFn = createServerFn({ method: 'GET' }).handler(async ({ context }) => {
  setResponseHeader('Cache-Control', 'private, no-store')
  if (!transport().hasSession()) return { me: null }            // an object, never null (see start-server-functions)
  try {
    return { me: await apiFor(context.requestId).get<Me>('auth/me') }   // only the fields the UI needs
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) { transport().clear(); return { me: null } }
    throw new Error('request_failed')
  }
})
```

- Cookies are set with `setCookie`. `setResponseHeader('Set-Cookie', ...)` overwrites every other cookie on the response.
- In the browser the cookies did not appear in `document.cookie` (HttpOnly) *(checked)*. Login answers `{ ok }` only; no token in the body.
- After login the client calls `await router.invalidate()` so `beforeLoad` and loaders see the new session, then navigates.
- The Go API login should answer the same for an unknown user and a wrong password. Rate limiting belongs to the Go API or a middleware; none was tested.
- On logout also clear private Query data (`queryClient.removeQueries(...)`) and call `router.invalidate()`.
- **Set-Cookie also works during server rendering:** a page request whose server functions refreshed or rotated credentials carried the new `Set-Cookie` on the **page response** *(checked, `bearer-refresh` and `cookie-forward`)*.

## Protected routes and permissions in the UI

`getMeFn` lives in `features/auth/server/` (a public folder) and asks the Go API who the caller is. The layout stores the answer in the route context once:

```tsx
// src/routes/_layout.tsx
export const Route = createFileRoute('/_layout')({
  beforeLoad: async ({ location }) => {
    const { me } = await getMeFn()
    // `/login` must declare `validateSearch` for `redirect`, or the typed `search` does not compile
    if (!me) throw redirect({ to: '/login', search: { redirect: location.href } })
    return { me }                                     // child routes read it from the context
  },
  component: Shell,
})
```

A page that needs a permission says so in its own `beforeLoad`; the buttons use the same list:

```ts
// core/auth/permissions.ts  (client-safe: runs on both sides)
export type Me = { name: string; roles: string[]; permissions: string[] }
export const can = (me: Me, permission: string) => me.permissions.includes(permission)
export function requirePermission(me: Me, permission: string) {
  if (!can(me, permission)) throw redirect({ to: '/forbidden' })
}

// routes/_layout/categories.tsx
beforeLoad: ({ context }) => requirePermission(context.me, 'categories:read'),
// in the component:  const canWrite = can(me, 'categories:write')  ->  hide the form and the Edit/Delete buttons
```

`/forbidden` is a plain page under `_layout`. Results (production build, a fake Go API with three users):

| User | Result |
|---|---|
| no `categories:read` | `GET /categories` answered `307` to `/forbidden` with `private, no-store`; after login the browser landed on "No access" *(checked)* |
| `categories:read` only | list shown, no form, no Edit/Delete buttons (the server HTML has none) *(checked)* |
| read and write | form and buttons shown *(checked)* |
| a Go API `403` on a page's data call | `failApi(e, { onForbidden: 'redirect' })` sent the caller to `/forbidden` *(checked)* |
| a rejected cookie in `getMeFn` | `Set-Cookie: session=; Max-Age=0`, `me: null`, then `/login` *(checked)* |

This is **UX**. The hidden button is not protection: every call still goes to the Go API, which answers `403`. A write `403` comes back to the form as data (`failForm`). `getMeFn` runs once per client navigation in the layout `beforeLoad` *(checked: one RPC per navigation)*; keep the answer small, or move it to a loader with a `staleTime` if that cost matters.

Declare the `redirect` search param with a validator that accepts only same-app paths:

```ts
const safePath = (v: unknown) => (typeof v === 'string' && v.startsWith('/') && !v.startsWith('//') ? v : '/')
// validateSearch: (s) => ({ redirect: safePath(s.redirect) })
```

(A rule to prevent an open redirect; the login page used it in the dry run and the redirect after login worked.)

## The bound client and the 401 helper

```ts
// core/server/api-for.server.ts   (a *.server.ts file)
export function apiFor(requestId: string) {
  const t = transport()
  const call = <T>(path: string, method: string, body?: unknown) => t.request<T>(path, { method, body, requestId })
  return {
    get: <T>(path: string) => call<T>(path, 'GET'),
    post: <T>(path: string, body: unknown) => call<T>(path, 'POST', body),
    put: <T>(path: string, body: unknown) => call<T>(path, 'PUT', body),
    del: <T>(path: string) => call<T>(path, 'DELETE'),
  }
}
```

Call sites never pass a credential or the request id: `apiFor(context.requestId).get<...>('categories')`. The request id reached the Go API *(checked)*. `globalAuth` calls `transport().hasSession()`; `context.requestId` is typed in a handler because the request middleware in `start.ts` puts it there.

```ts
// core/server/api-errors.ts: one helper for every handler
export function failApi(e: unknown, opts: { loginRedirect?: string; onForbidden?: 'code' | 'redirect' } = {}): never {
  const { loginRedirect = '/', onForbidden = 'code' } = opts
  if (e instanceof ApiError) {
    if (e.status === 401) { transport().clear(); throw redirect({ to: '/login', search: { redirect: loginRedirect } }) }
    if (e.status === 403 && onForbidden === 'redirect') throw redirect({ to: '/forbidden' })   // a page's data call
    throw new Error(e.code)                      // a code the UI maps to a translation: 4030000, FORBIDDEN
  }
  throw new Error('request_failed')              // never an upstream or caught message (see start-standard references/errors.md)
}

/** For a write: the error comes back as data, because a thrown one keeps only its message. */
export function failForm(e: unknown): { ok: false; error: AppError } {
  if (!(e instanceof ApiError)) return { ok: false, error: clientError(503, 'UNAVAILABLE') }   // Go did not answer: log e first (start-standard logging.md)
  if (e.status === 401) return failApi(e)                                                      // session ended: redirect
  return { ok: false, error: e.info }
}
// a read:   try { return await apiFor(context.requestId).get(...) } catch (e) { return failApi(e) }
// a write:  try { return { ok: true as const, data: await apiFor(context.requestId).post(...) } } catch (e) { return failForm(e) }
// in a page's loader function:  return failApi(e, { onForbidden: 'redirect' })
```

A rejected credential gave `307` to `/login`, the cookies cleared, no data *(checked)*. A duplicate name showed the text of its code, not a raw message *(checked)*. The full feature pattern: `references/crud.md`.

## What the checks showed

| Check | Result |
|---|---|
| Real browser login on the production build, with CSRF middleware | worked, then the page showed the data |
| a function with no `.middleware()`, no cookie, global auth on | HTTP 200, payload `Unauthorized`, no data |
| Same with a valid session | data, `Cache-Control: private, no-store` |
| The same function **without** global auth (control, earlier test) | returned the data to a caller with no cookie |
| Login response | `{ ok }` only; credentials only in `Set-Cookie` |
