# Transport: `cookie-forward` (the Go API owns a session cookie)

Use when the Go API authenticates with its own cookie (`Set-Cookie: sid=...` on login, `Cookie: sid=...` afterwards), sometimes with its own CSRF token. The browser must not talk to the Go API, so the BFF keeps those cookies in **its own** httpOnly cookies and forwards them. Interface and shared pieces: `auth-bff.md`.

Assumed API: `auth/login` answers `Set-Cookie` (session, maybe a CSRF cookie); `auth/logout` ends the session; the session cookie may be rotated on any response. Names come from `GO_COOKIES` (default `sid,csrf`), the session cookie name from the transport constant.

## What must be done (each one was a real difference from `bearer`)

1. **Allowlist both ways.** Forward only the names in `GO_COOKIES` to the Go API and relay only those back. The browser also holds `lang` and anything else; a `tracking` cookie the Go API set was not relayed and a `lang=lo; tracking=zzz` from the browser did not reach the Go API *(checked)*.
2. **Rewrite, do not copy, each `Set-Cookie`.** The Go API's `Domain`, `Path`, `Secure` and `SameSite` belong to the API's host (`Domain=api.internal; Path=/api; Secure; SameSite=Strict`); a browser would reject or never send them. Parse the name, value and `Max-Age`/`Expires`, then `setCookie(name, value, { httpOnly: true, sameSite: 'lax', secure: prod, path: '/', maxAge })`. A `Max-Age=0` or empty value means delete.
3. **Relay on every response, not only on login.** The Go API may rotate the cookie anywhere. After rotation the next page response carried the new `sid` *(checked, also on a full page load)*.
4. **The Go API's own CSRF token** (double submit: a `csrf` cookie and an `x-csrf-token` header on non-GET): read the `csrf` cookie and send the header on every non-GET. Create worked in a browser with it *(a write without it was not run; the fake API answers `403 csrf_invalid`)*. This is separate from the BFF's CSRF middleware, which guards browser to BFF.
5. **`hasSession` is the session cookie's presence**, so `globalAuth` works unchanged.

```ts
// core/api/transports/cookie-forward.server.ts (the parts that matter)
const ALLOW = (process.env.GO_COOKIES ?? 'sid,csrf').split(',')

function relay(res: Response) {
  for (const line of res.headers.getSetCookie()) {
    const c = parseSetCookie(line)                       // name, value, maxAge (from Max-Age or Expires)
    if (!c || !ALLOW.includes(c.name)) continue
    if (c.maxAge === 0 || c.value === '') deleteCookie(c.name, { path: '/' })
    else setCookie(c.name, c.value, { httpOnly: true, sameSite: 'lax', secure: process.env.NODE_ENV === 'production', path: '/', maxAge: c.maxAge ?? 3600 })
  }
}
function outgoing(method?: string) {
  const pairs = ALLOW.flatMap((n) => (getCookie(n) ? [`${n}=${getCookie(n)}`] : []))
  const csrf = getCookie('csrf')
  return { ...(pairs.length ? { cookie: pairs.join('; ') } : {}), ...(csrf && method && method !== 'GET' ? { 'x-csrf-token': csrf } : {}) }
}

async request<T>(path: string, r: Req) {
  if (!getCookie('sid')) throw new ApiError(clientError(401, 'UNAUTHENTICATED'))
  const res = await send(path, { ...r, headers: outgoing(r.method) })
  relay(res)                                             // rotation
  return parse<T>(res)
}
// login: POST auth/login, 401 -> 'invalid_credentials', else relay(res). logout: POST auth/logout with outgoing('POST'), then clear().
```

## Checked (production build, fake Go API with rotation and CSRF)

| Case | Result |
|---|---|
| browser login (Go API cookies with a foreign `Domain`) | signed in; later calls worked |
| browser sends `lang` and `tracking` | the Go API received only `sid` and `csrf` |
| Go API sets `tracking` | not relayed |
| Go API rotates `sid` | the next page response carried the new `sid` |
| create in the browser | worked; the Go API got the cookies and `x-csrf-token` |
| no cookie | `Unauthorized` from `globalAuth` |

## Limits

- Parallel requests during a rotation each relay their own `Set-Cookie`; the last one wins. Fine when the Go API keeps the old cookie valid for a while (the fake API did). If it invalidates the old cookie at once, parallel requests can fail; ask the Go team, or serialize.
- `Secure` and the `__Host-` prefix over HTTPS were not tried. `GO_COOKIES` and the logout path are assumptions to confirm with the Go API.
- Never relay a `Set-Cookie` header untouched and never forward the browser's whole `Cookie` header.
