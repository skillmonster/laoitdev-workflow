# Transport: `bearer-refresh` (access token + rotating refresh token)

Use when login returns a short-lived access token and a refresh token, and `POST auth/refresh` exchanges the refresh token for a new pair (the old refresh token then stops working: *rotation*). The BFF refreshes on the browser's behalf; the browser holds neither token. Interface and shared pieces: `auth-bff.md`.

Assumed API (confirm with the Go team; the paths are configuration, not facts): `auth/login` → `{ access, refresh }`; `auth/refresh` with `{ refresh }` → `{ access, refresh }`, `401` when the refresh token was used, revoked or expired; `auth/logout` with `{ refresh }` revokes it.

## How it works

1. Login stores two httpOnly cookies, `session` (access) and `refresh`. **Both cookies live as long as the refresh token**, not as long as the access token. If `session` expired with the access token, `globalAuth` would see no cookie and reject the call before any refresh could happen.
2. A request sends `Authorization: Bearer <access>`. On `401` with a refresh cookie present, refresh **once**, set both cookies, and repeat the request **once**. If the refresh fails, `clear()` and throw `ApiError(401, 'session_expired')`; `failApi` redirects to `/login`.
3. **Single flight.** A page often fires several server functions at once. They carry the same refresh token. With rotation only the first refresh works; the rest would fail and log the user out. Keep a `Map` keyed by the refresh token that holds the *promise* of the refresh, and let every caller (and any late arrival still holding the old cookie) share it for a grace period.

```ts
// core/api/transports/refresh.server.ts (the parts that matter)
const GRACE_MS = 30_000
const flights = new Map<string, { p: Promise<Tokens | null>; at: number }>()
function refreshOnce(refresh: string, requestId?: string) {
  const now = Date.now()
  for (const [k, v] of flights) if (now - v.at > GRACE_MS) flights.delete(k)
  const hit = flights.get(refresh)
  if (hit) return hit.p
  const p = send('auth/refresh', { method: 'POST', body: { refresh }, requestId })
    .then((res) => (res.ok ? (res.json() as Promise<Tokens>) : null))
    .catch(() => null)
  flights.set(refresh, { p, at: now })
  return p
}

async request<T>(path: string, r: Req) {
  const access = getCookie('session')
  if (!access) throw new ApiError(clientError(401, 'UNAUTHENTICATED'))
  let res = await send(path, { ...r, headers: { authorization: `Bearer ${access}` } })
  const refresh = getCookie('refresh')
  if (res.status === 401 && refresh) {
    const t = await refreshOnce(refresh, r.requestId)
    if (!t) { this.clear(); throw new ApiError(clientError(401, 'SESSION_EXPIRED')) }
    setTokens(t)                                     // every response that used the new tokens carries them
    res = await send(path, { ...r, headers: { authorization: `Bearer ${t.access}` } })
  }
  return parse<T>(res)
}
// logout: POST auth/logout with the refresh token FIRST (revoke), then clear both cookies
```

## Checked (production build, fake Go API, access token 5 s, rotation on)

| Case | Result |
|---|---|
| access token still valid | `200`, no refresh |
| access token expired | one refresh, `200`, the response carried new `session` and `refresh` cookies |
| 10 parallel requests, same expired cookies | **one** refresh at the Go API, all ten `200` |
| a late request still holding the old refresh token | `200` (shared result), no logout |
| refresh token revoked | `307` to `/login`, both cookies deleted |
| full page load (SSR) with an expired access token | page rendered; the **page response** carried the new cookies |
| browser: login, wait 8 s, reload | still signed in |
| BFF log | no token string |

## Limits (say them in the plan)

- **The single-flight map is per process.** With two server instances, parallel requests can reach different instances, each refreshes, and rotation logs the user out. Either run one instance, use sticky sessions, or ask the Go API for a short grace window on a just-rotated refresh token. Not tested with more than one instance.
- The grace cache keeps the refreshed tokens in memory for 30 s, keyed by the old refresh token. That is why a late arrival works; it is also a reason not to log it.
- The cookie `maxAge` is a fixed number here; use the Go API's `expires_in` when it gives one.
