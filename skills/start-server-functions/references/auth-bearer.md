# Transport: `bearer` (the Go API returns one token)

Use when login returns a single token (an opaque session token, or a JWT you never refresh) and later calls send `Authorization: Bearer <token>`. The Go API validates it and ends the session (expiry, revocation); the BFF only stores and forwards it. Interface and shared pieces: `auth-bff.md`.

```ts
// core/api/transports/bearer.server.ts
const S = 'session'
export const bearer: Transport = {
  hasSession: () => Boolean(getCookie(S)),
  async login(c) {
    try {
      const { session } = await parse<{ session: { token: string } }>(await send('auth/login', { method: 'POST', body: c }))   // the answer of backend-auth; adapt it to another API
      setCookie(S, session.token, { httpOnly: true, sameSite: 'lax', secure: process.env.NODE_ENV === 'production', path: '/', maxAge: 60 * 60 })
      return 'ok'
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) return 'invalid_credentials'
      throw e
    }
  },
  async request<T>(path: string, r: Req) {
    const token = getCookie(S)
    if (!token) throw new ApiError(clientError(401, 'UNAUTHENTICATED'))   // failApi and failForm redirect to /login
    return parse<T>(await send(path, { ...r, headers: { authorization: `Bearer ${token}` } }))
  },
  logout: () => Promise.resolve(void deleteCookie(S, { path: '/' })),   // if the Go API has a revoke endpoint, call it first
  clear: () => deleteCookie(S, { path: '/' }),
}
```

- `maxAge` should follow the token's own lifetime (`session.expires_at` from the login answer when there is one). When the token expires the Go API answers `401`, `failApi` clears the cookie and sends the user to `/login` *(checked)*.
- Never return the token from a server function and never log it (Pino `redact` covers `*.token`; no token string appeared in the BFF log *(checked)*).
- Probes: `probes.md` P1 to P7 and P10 with `Cookie: session=<token>`.
