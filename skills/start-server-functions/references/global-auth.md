# Authentication in one place (fail-closed)

Read before you create or change `core/server/global-auth.ts`, `src/start.ts`, `PUBLIC_DIRS` or a middleware. Invariant numbers are those of `SKILL.md`.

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

- **It proves a session exists. It does not grant anything.** The Go API validates the token and decides roles and ownership (invariant 3). The handler gets a client bound to the token and request id from `apiFor(context.requestId)` (`core/server/api-for.server.ts`, code in `auth-bff.md`). A global middleware cannot add typed context to handlers, which is why `apiFor` exists.
- **Keep `apiFor` in a `*.server.ts` file, not in `global-auth.ts`.** `start.ts` is in the client bundle's import graph; a server-only import in it fails the build *(checked)*.
- **The public list is a folder rule.** A private function placed in a public folder is open. Review the list (probe P6) and keep it to login, logout and getMe.
- **More middleware stacks on top**: `.middleware([auditMiddleware])` on a function runs after `globalAuth` *(checked)*. Use it for logging, not for permissions.
- **Do not wrap `createServerFn` in your own helper** (`authedFn('POST')`, to avoid repeating a line). The compiler only strips the handler when it sees `createServerFn(...)` in the file: the helper version failed the build with the server import in the client bundle *(checked)*.
- Server routes group with a pathless layout and `server.middleware` (`server-routes.md`); pages use the `_layout` `beforeLoad` (UX only).
- **Roles and permissions:** do not copy rules here. The `getMe` function returns the roles and permissions the Go API reports; pages and buttons use them (`auth-bff.md`, "Permissions in the UI"). A coarse role check per function is an extra layer you may add; the Go API stays the authority.
