# Security probes for server functions

Run these against a **production build** (`bun run build`, then serve it). They take a few minutes and have caught real problems: a function without authorization, and a missing CSRF middleware. Use test accounts and a fake or staging API only.

## 0. Make the function URLs stable (probe build only)

Server functions are called at `/_serverFn/<id>`. By default the id is a hash. For a throwaway probe build, set the experimental option, build, probe, and do not ship that build:

```ts
// vite.config.ts (probe build only)
tanstackStart({ serverFns: { generateFunctionId: ({ functionName }) => functionName } })
```

The callback receives `<exportName>_createServerFn_handler`, so the URL is `/_serverFn/getOrder_createServerFn_handler`. The option applies to the production build only; `vite dev` uses other ids.

## 1. Headers every probe needs

With CSRF middleware on, a request without them gets **403** before any authorization runs, even a GET. Send what a browser sends:

```bash
H=(-H "Origin: http://localhost:4000" -H "Sec-Fetch-Site: same-origin")
B=http://localhost:4000
```

## 2. The probes

| # | Probe | Command | Pass |
|---|---|---|---|
| P1 | Function with private data, **no cookie** | `curl -s "$B/_serverFn/<id>" "${H[@]}"` | The body contains an `Unauthorized` error and **no data**. (The HTTP status is 200.) |
| P2 | Same function, **with a valid session cookie** | add the session cookie of the transport (`bearer`: `-H "Cookie: session=<test token>"`; `bearer-refresh`: also `refresh=`; `cookie-forward`: `sid=` and `csrf=`) | Data returned and `Cache-Control: private, no-store` present (`curl -i`). |
| P3 | **Forged cross-origin POST** | `curl -i -X POST ... -H "Origin: https://evil.example" -H "Sec-Fetch-Site: cross-site"` | `403`, and no `Set-Cookie`. |
| P4 | POST with **no** `Origin` / `Sec-Fetch-Site` | `curl -i -X POST ...` (no `${H[@]}`) | `403`. |
| P5 | Same-origin POST | with `${H[@]}` | `200` (the function works for a real browser). |
| P6 | **Control**: only the functions in `PUBLIC_DIRS` answer without a cookie | run P1 against every function; also read `PUBLIC_DIRS` | Only login, logout and getMe (the folder `features/auth/server/`) return a result. Any other, or a private function inside a public folder, is a **blocker**. |
| P7 | Route guard | `curl -i "$B/<protected page>"` | `307` to `/login`, with `Cache-Control: private, no-store`. |
| P8 | Two users, same URL, at once | two sessions request the same private page | each HTML and loader payload contains only that user's data |
| P9 | **Server route** with a write handler (`server.handlers`) | cross-site POST as P3, against the route URL | `403` (or `401` for a webhook with a bad signature). Without `createCsrfMiddleware` on the route it returned 200 *(checked)*. |
| P10 | **User without the permission** | log in as a user the Go API gives no `<x>:read` (and one with read only); call the page and each write function | page `307` to `/forbidden`; a write answers the code `forbidden` and changes nothing at the Go API. The check is the Go API's, not a hidden button. |
| P11 | **Refresh** (`bearer-refresh` only) | 10 parallel calls with an expired access token and the same refresh cookie; then one call with a revoked refresh token | one refresh at the Go API and ten `200`; the revoked one `307` to `/login` with both cookies cleared. Count the refresh calls at the Go API. |
| P12 | **Cookie boundary** (`cookie-forward` only) | send `lang=x; other=y` with the session cookie; read what the Go API received; a write must carry the Go API's own CSRF header | the Go API received only the names in `GO_COOKIES`; no foreign `Set-Cookie` reached the browser; the write succeeded. |

## 3. Notes

- **Read the body, not the status.** A rejected call is HTTP 200 with an error payload.
- The wire format of a server function call is not plain JSON. A JSON body returned a `Seroval` parse error *(checked)*. For POST probes use a function that takes `FormData` (`-F field=value`), or drive the real UI in a browser and look at the network tab. GET functions with no argument work with plain `curl`.
- P3 to P5 need a POST function. If the app has none yet, add the login form function from `auth-bff.md`.
- Check the final headers through the real host and CDN as well, not only on localhost.
- Cookies on `localhost` are shared by every app on every port. Use a clean browser profile or another hostname when other apps run locally.
- Record the results (command, status, first line of the body) in the task's done file under `Verification`.
