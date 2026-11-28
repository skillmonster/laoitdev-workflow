# Action Client Reference — `src/core/safe-action.ts`

Everything that applies to *every* mutation lives here: session handling, role checks, logging, and the single place where a server-side error is turned into something the browser is allowed to see.

Logging in this file follows the `structured-logging` contract (field names, levels, redaction) — read that skill before changing what gets logged or at what level. This file just shows where in the action pipeline those log lines belong.

## Contents

1. [The full file](#1-the-full-file)
2. [Server-side ky](#2-server-side-ky-no-localstorage)
3. [Mapping backend 422s to field errors](#3-mapping-backend-422s-to-field-errors)
4. [Role and permission middleware](#4-role-and-permission-middleware)
5. [Typing the server error union](#5-typing-the-server-error-union)
6. [Per-action overrides](#6-per-action-overrides)
7. [Standalone / reusable middleware](#7-standalone--reusable-middleware)
8. [Client options reference](#8-client-options-reference)

---

## 1. The full file

```ts
// src/core/safe-action.ts
import { createSafeActionClient, returnServerError } from 'next-safe-action'
import { HTTPError, TimeoutError } from 'ky'
import { z } from 'zod'
import { getServerToken } from '@/core/api/server-token'
import { getLogger } from '@/lib/log-context'   // structured-logging — request-bound logger

/**
 * The only error shape that crosses the server→client boundary.
 * `status` mirrors the Go API's status codes so `useAPIErrorTranslator`
 * can translate it with `translateBusinessError(status, message)`.
 * Must be JSON-serializable.
 */
export type AppServerError = {
  status:
    | 'INVALID_ARGUMENT'
    | 'NOT_FOUND'
    | 'ALREADY_EXISTS'
    | 'UNAUTHENTICATED'
    | 'PERMISSION_DENIED'
    | 'INTERNAL'
    | 'UNAVAILABLE'
  message: string
  details?: string[]
}

/**
 * Typed alias for `returnServerError`. Prefer this everywhere: the bare
 * function infers its type from the argument, so a typo in `status`
 * would compile while claiming to be an AppServerError.
 */
export const returnAppError: (e: AppServerError) => never = returnServerError

export const actionClient = createSafeActionClient({
  defineMetadataSchema: () => z.object({ actionName: z.string() }),
  defaultValidationErrorsShape: 'flattened',
  handleServerError: async (error, { metadata }): Promise<AppServerError> => {
    // Deliberately not logging `clientInput` — it's the raw payload and may carry a
    // password or token. `structured-logging`'s redaction rules apply to actions too.
    const log = await getLogger()
    const action = metadata?.actionName

    if (error instanceof HTTPError) {
      // Unlike Axios's error.response.data, ky's response body isn't parsed yet — await it.
      const body = await error.response.json<Partial<AppServerError>>().catch(() => undefined)
      const status = error.response.status

      // 5xx is ours; 4xx is usually an expected rejection the backend already logged.
      if (status >= 500) log.error({ err: error, event: 'action.error', action }, 'action failed')
      else log.warn({ event: 'action.rejected', action, status: body?.status }, 'action rejected')

      return body?.status
        ? { status: body.status, message: body.message ?? '', details: body.details }
        : { status: 'INTERNAL', message: 'errors.internal.serverError' }
    }

    // No HTTP response at all → DNS/network failure (a plain TypeError from fetch)
    // or ky's own request timeout — the API is unreachable, not a business failure.
    if (error instanceof TimeoutError || error instanceof TypeError) {
      log.error({ err: error, event: 'action.error', action }, 'action failed: api unreachable')
      return { status: 'UNAVAILABLE', message: 'errors.unavailable.apiUnreachable' }
    }

    log.error({ err: error, event: 'action.error', action }, 'action failed unexpectedly')
    return { status: 'INTERNAL', message: 'errors.internal.serverError' }
  },
}).use(async ({ next, metadata }) => {
  // Timing/audit middleware — runs for every action, public or authenticated.
  const log = await getLogger()
  const started = Date.now()
  const result = await next()
  log.info(
    { event: 'action.call', action: metadata.actionName, duration_ms: Date.now() - started },
    'action completed',
  )
  return result
})

/** Session-bound client. Every action built from it gets a typed `ctx.token`. */
export const authAction = actionClient.use(async ({ next }) => {
  const token = await getServerToken()   // src/core/api/server-token.ts — see below
  if (!token) {
    returnAppError({ status: 'UNAUTHENTICATED', message: 'errors.unauthenticated.tokenMissing' })
  }
  return next({ ctx: { token } })
})
```

**Why `returnAppError` and not `throw new Error('Unauthorized')`** in the auth middleware: a thrown error goes through `handleServerError` and comes out as a generic `INTERNAL`, which tells the user nothing. `returnAppError` bypasses the handler and delivers the exact status the client can act on (e.g. redirect to `/login`).

Middleware ordering matters and reads top-down: logging wraps auth, auth wraps validation, validation wraps your code. Each layer may run code *before* and *after* `await next()`.

---

## 2. Server-side ky (no `localStorage`)

Next.js uses **`ky`** here, not the Vite project's Axios — `ky` is built on native `fetch`, so server-side calls automatically compose with Next's own `fetch` patching (the Data Cache, `next: { revalidate, tags }`) instead of bypassing it the way Axios's Node `http` transport does. Install with `bun add ky`.

The Vite `axiosInstance` attaches the token in a request interceptor that reads `localStorage`. Server Actions run in Node — there is no `localStorage`, and there is no ambient "current user" either. Two changes:

**a. The token must be in a cookie**, not `localStorage`, so the server can read it. Set it (`httpOnly`, `secure`, `sameSite: 'lax'`) in the login action or a route handler.

**b. The server `ky` instance carries no auth hook.** The action passes the token explicitly:

```ts
// src/core/api/server-ky.ts
import 'server-only'
import ky from 'ky'

export const serverKy = ky.create({
  prefixUrl: process.env.API_BASE_URL, // server-only env var — no NEXT_PUBLIC_ prefix
  timeout: 30_000,
  retry: {
    limit: 2,
    // Idempotent methods only — ky's own default already excludes post/patch,
    // written out here so it's a deliberate choice, not an unread default.
    // A Server Action's create/update must never be silently replayed.
    methods: ['get', 'put', 'delete'],
    statusCodes: [408, 429, 500, 502, 503, 504],
  },
})
```

> **Gotchas moving from Axios's `baseURL` to ky's `prefixUrl`:** `prefixUrl` must end with a trailing slash, and every path passed to `.get()`/`.post()`/etc. must **not** start with `/` — ky throws if it does. Keep endpoint constants slash-free (`'your-features'`, not `'/your-features'`) for the Next.js services; the Vite project's `YOUR_FEATURE_ENDPOINTS` (leading-slash style, matching Axios's `baseURL`) isn't reusable as-is here.
>
> **No global interceptor for the token** (unlike `axiosInstance`, which reads `localStorage` in a request interceptor): there's no per-server-process "current user," so nothing should attach a token at the client level. Auth is attached **per request** instead — see `withAuth` below.

```ts
// src/core/api/server-token.ts
import 'server-only'
import { cookies } from 'next/headers'
import { STORAGE_KEYS } from '@/shared/constants'

/** Read the access token from the request cookies. Usable from any server context. */
export async function getServerToken() {
  return (await cookies()).get(STORAGE_KEYS.ACCESS_TOKEN)?.value
}
```

The `authAction` middleware above uses this helper; so do Server Components that prefetch or `await` a service directly.

```ts
// src/core/api/server-ky.ts (continued)
/**
 * One extended ky instance per request, carrying the caller's token.
 * `.extend()` is ky's composition primitive — prefer it over spreading a
 * `{ headers }` object into every call, which is easy to forget on one method
 * and drifts as more per-request options (locale header, request id) show up.
 */
export const withAuth = (token: string) =>
  serverKy.extend({ headers: { Authorization: `Bearer ${token}` } })
```

```ts
// features/your-feature/services/your-feature.service.ts
import 'server-only'
import { withAuth } from '@/core/api/server-ky'
import { YOUR_FEATURE_ENDPOINTS } from '../constants'

export const yourFeatureService = {
  getAll(params: YourFeatureFilterParams, token: string) {
    return withAuth(token)
      .get(YOUR_FEATURE_ENDPOINTS.BASE, { searchParams: params })
      .json<YourFeaturesResponse>()
  },
  create(payload: CreateYourFeatureInput, token: string) {
    return withAuth(token).post(YOUR_FEATURE_ENDPOINTS.BASE, { json: payload }).json()
  },
  update(id: number, payload: UpdateYourFeatureInput, token: string) {
    return withAuth(token).put(YOUR_FEATURE_ENDPOINTS.DETAIL(id), { json: payload }).json()
  },
  delete(id: number, token: string) {
    return withAuth(token).delete(YOUR_FEATURE_ENDPOINTS.DETAIL(id)).json()
  },
}
```

Three Axios habits that don't carry over:

- **No `{ params }` option** — ky calls it `searchParams`.
- **No separate `data` argument** — the request body goes in the options object as `json` (ky serializes it and sets the content-type header).
- **No auto-parsed `.data`** — every call ends in `.json<T>()` (or `.text()`), since ky's methods return a `KyResponse` promise, not an already-parsed body.

`.extend()` merges options rather than replacing them (headers, hooks, and `searchParams` all merge; everything else overrides), so `withAuth(token)` still inherits `serverKy`'s `prefixUrl`, `timeout`, and `retry`.

The `import 'server-only'` line turns an accidental import from a client component into a build error instead of a leaked API base URL.

The same service is what Server Components `await` for reads, so there's exactly one place per feature that knows the API shape — same as the Vite project.

---

## 3. Mapping backend 422s to field errors

The Go API returns field-level validation as a `details` array of strings (`"name is required"`, `"email must be a valid email address"` — see `backend-error-validation`). Left alone, those land in a toast. Mapped, they land under the right input.

```ts
// src/shared/utils/action-errors.ts
import { HTTPError } from 'ky'

/**
 * Turn a backend 422 into next-safe-action's formatted error object.
 * Always author errors in the *formatted* shape (`{ field: { _errors: [...] } }`);
 * the client's configured shape (flattened here) is applied afterwards.
 * Returns undefined when the error isn't a field-level validation failure,
 * so the caller can rethrow and let handleServerError take it.
 *
 * Async because, unlike Axios's already-parsed error.response.data, ky's
 * HTTPError only carries the raw Response — the body has to be awaited.
 */
export async function toFieldErrors(
  error: unknown,
): Promise<Record<string, { _errors: string[] }> | undefined> {
  if (!(error instanceof HTTPError) || error.response.status !== 422) return undefined

  // .clone() matters: a Response body is a stream and can only be read once.
  // When this returns undefined below, the caller rethrows and handleServerError
  // reads the same error.response again — without cloning here, that second
  // .json() throws ("body has already been used") and the real error is lost.
  const body = await error.response
    .clone()
    .json<{ details?: string[] }>()
    .catch(() => undefined)
  const details = body?.details
  if (!details?.length) return undefined

  return details.reduce<Record<string, { _errors: string[] }>>((acc, line) => {
    const field = line.split(' ')[0]           // "name is required" → "name"
    if (!field) return acc
    acc[field] = { _errors: [...(acc[field]?._errors ?? []), line] }
    return acc
  }, {})
}
```

Used in the action:

```ts
try {
  return await yourFeatureService.create(parsedInput, ctx.token)
} catch (error) {
  const fieldErrors = await toFieldErrors(error)
  if (fieldErrors) return returnValidationErrors(schema, fieldErrors)
  throw error
}
```

The resulting messages are raw English from the backend. Translate them on the client with `translateValidationError` from `useAPIErrorTranslator`, which already pattern-matches these exact strings to `apiValidation.*` keys.

> `returnValidationErrors` throws internally. Call it in the `catch`, or outside any `try` whose `catch` would swallow it.

---

## 4. Role and permission middleware

Two ways, depending on whether the rule is per-client or per-action.

**Per-client** — a whole family of actions requires a role:

```ts
export const adminAction = authAction.use(async ({ next, ctx }) => {
  const user = await getUserFromToken(ctx.token)   // cached per request
  if (user.role !== 'admin') {
    returnAppError({ status: 'PERMISSION_DENIED', message: 'errors.permissionDenied.generic' })
  }
  return next({ ctx: { user } })   // merges with { token }
})
```

**Per-action via metadata** — one middleware, declarative per action:

```ts
// client
defineMetadataSchema: () => z.object({
  actionName: z.string(),
  requiredRole: z.enum(['user', 'admin']).optional(),
})

// middleware
.use(async ({ next, ctx, metadata }) => {
  if (metadata.requiredRole) {
    const user = await getUserFromToken(ctx.token)
    if (user.role !== metadata.requiredRole) {
      returnAppError({ status: 'PERMISSION_DENIED', message: 'errors.permissionDenied.generic' })
    }
  }
  return next()
})

// action
.metadata({ actionName: 'deleteYourFeature', requiredRole: 'admin' })
```

**Ownership checks need the parsed input**, so they belong in `.useValidated()`, which runs *after* validation and receives typed `parsedInput`:

```ts
export const updatePost = authAction
  .metadata({ actionName: 'updatePost' })
  .inputSchema(z.object({ postId: z.string() }))
  .useValidated(async ({ parsedInput, ctx, next }) => {
    const post = await postService.getById(parsedInput.postId, ctx.token)
    if (post.authorId !== ctx.user.id) {
      returnAppError({ status: 'PERMISSION_DENIED', message: 'errors.permissionDenied.notOwner' })
    }
    return next({ ctx: { post } })
  })
  .action(async ({ ctx }) => { /* ctx.post is typed */ })
```

Chaining rules TypeScript enforces: `.useValidated()` requires a prior `.inputSchema()`, and no `.use()` or `.inputSchema()` may follow it. Order is always `use → inputSchema → useValidated → action`.

---

## 5. Typing the server error union

`result.serverError`'s type on the client is inferred from `handleServerError`'s **return type**. Annotating it (`: AppServerError` above) is what makes `error.serverError.status` autocomplete and narrow in the component. Without the annotation you get `string` and every call site starts guessing.

`returnServerError` is generic and infers from its argument, so it does *not* check against that type by itself — which is exactly why `returnAppError` exists. Use it everywhere; the alternatives (`returnServerError<AppServerError>({…})` or `satisfies AppServerError`) work but rely on discipline at every call site.

---

## 6. Per-action overrides

| Need | How |
|---|---|
| Nested object fields in the form | `.inputSchema(schema, { handleValidationErrorsShape: (ve) => formatValidationErrors(ve) })` — `flattened` drops anything deeper than one level |
| Let a server error hit an error boundary instead of a toast | `.action(fn, { throwServerError: true })` |
| Server-side side effect on success/failure (audit, analytics) | `.action(fn, { onSuccess, onError, onSettled, onNavigation })` — these run on the server and are guaranteed to complete |
| Validate what the action returns | `.outputSchema(z.object({ id: z.number() }))` — useful when the Go API's response shape is the contract you care about |
| Extra argument that isn't user input (e.g. an id bound at render) | `.bindArgsSchemas([z.string().uuid()])` then `action.bind(null, id)` |

---

## 7. Standalone / reusable middleware

When the same middleware is needed on clients with different context types, `createMiddleware` keeps it typed:

```ts
import { createMiddleware } from 'next-safe-action'

export const rateLimit = createMiddleware<{ ctx: { token: string } }>().define(
  async ({ next, ctx }) => {
    await assertWithinRateLimit(ctx.token)
    return next()
  }
)

export const sensitiveAction = authAction.use(rateLimit).metadata({ /* … */ })
```

The generic declares what the middleware *requires* from context; clients that don't provide it fail to compile.

---

## 8. Client options reference

| Option | Type | Notes |
|---|---|---|
| `handleServerError` | `(error, { clientInput, bindArgsClientInputs, ctx, metadata }) => ServerError` | Runs for every thrown error, even when the final result ends up carrying `validationErrors` instead — so it's the reliable place for logging/Sentry. Default logs and returns `DEFAULT_SERVER_ERROR_MESSAGE`. |
| `defineMetadataSchema` | `() => Schema` | Once defined, `.metadata()` is mandatory before `.action()`. |
| `defaultValidationErrorsShape` | `'formatted' \| 'flattened'` | `formatted` (default) mirrors schema nesting with `_errors`; `flattened` gives `{ formErrors, fieldErrors }`. |
| `throwValidationErrors` | `boolean` | Throw instead of returning. Rarely wanted — validation errors are UI data, not exceptions. |

Chainable methods, in legal order: `.use()` → `.metadata()` → `.inputSchema()` → `.useValidated()` → `.outputSchema()` / `.bindArgsSchemas()` → `.action()` or `.stateAction()`.

Every chainable call returns a **new** client — `actionClient` is never mutated by `authAction`, which is what makes the hierarchy safe.
