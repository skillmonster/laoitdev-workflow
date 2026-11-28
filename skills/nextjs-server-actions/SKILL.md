---
name: nextjs-server-actions
description: "Mutations in Next.js App Router with next-safe-action + Zod, the replacement for TanStack Query's useMutation. Read BEFORE writing any mutation code: create, update, delete, submit, upload, approve — 'wire up this form's submit', 'save the edits', 'delete button', 'server action', 'useAction', 'revalidatePath'. Covers the action client (auth/metadata/error middleware), action file location in the feature folder, Zod input schemas shared with the form, the three error channels (validation / server / navigation), calling actions from client components, cache revalidation and the TanStack Query adapter. A hand-rolled 'use server' function without an input schema is a public unvalidated endpoint."
---

# Mutations in Next.js — next-safe-action + Zod

On **Vite + React**, a mutation is `useMutation` → `mutate()` (see `tanstack-query`).
On **Next.js**, a mutation is a **Server Action** defined with `next-safe-action` and a **Zod** schema, executed from a client component with `useAction`.

The reason isn't stylistic. `mutate()` needs a client-side HTTP layer and a client-side cache to invalidate. A Server Action *is* the transport (a POST endpoint React generates for you), so validation, auth, and secrets move to the server, and the "cache" being refreshed is Next's own — `revalidatePath` / `revalidateTag`, not `queryClient`.

> **Prerequisite:** run `frontend-standard` detection first. This skill applies only when the framework is Next.js. On Vite, use `tanstack-query` instead. UI components (buttons, toasts, form fields) come from the matched theme skill.

---

## Core Invariants (always enforced)

- **Every exported Server Action is a public HTTP endpoint.** Anyone can POST to it with any payload. So: **never** define an action without `.inputSchema()`, and **never** take identity, role, or tenant from `parsedInput` — those come from `ctx`, built by middleware that reads the session server-side.
- **Never build a bare `'use server'` function for a mutation.** Use the shared action client so every action gets the same auth, logging, and error normalization.
- **Logging inside the action client follows `structured-logging`**, not ad-hoc `console.error`/`console.info` — same JSON contract, `request_id`, and event naming as the rest of the stack. Read it before touching `handleServerError` or the timing middleware below.
- **A `'use server'` file may only export `async` functions.** Schemas, types, and constants live elsewhere and are imported in — exporting a Zod schema from an action file is a build error.
- **Never let a raw backend/`ky` error reach the client.** `handleServerError` normalizes it into a serializable, translatable shape.
- **HTTP client is `ky`, not Axios.** Next.js uses `ky` (built on native `fetch`, so it composes with Next's own fetch patching/Data Cache); the Vite project (`react-standard`) uses Axios. Don't copy Axios patterns (`{ params }`, `{ data }`, `isAxiosError`) into a Next.js service — see §1 and `references/action-client.md` for the `ky` equivalents.
- **Actions are for writes only.** Reads are server-side by default — a Server Component `await`s the service, or hands a promise to a client component that reads it with `use()`. Client-side fetching is legitimate (polling, infinite scroll) but goes through a `GET` route handler, never through an action — see Anti-patterns for why.
- **Install with `bun`**: `bun add next-safe-action zod`.

---

## The mental-model bridge (Vite → Next.js)

| Vite + TanStack Query | Next.js + next-safe-action |
|---|---|
| `useCreateX()` hook wrapping `useMutation` | `createX` action + `useAction(createX)` in the component |
| `mutationFn: (data) => xService.create(data)` | `.action(async ({ parsedInput, ctx }) => xService.create(parsedInput, ctx.token))` |
| `mutation.mutate(data, { onSuccess, onError })` | `execute(data)` with `onSuccess`/`onError` passed to `useAction` |
| `mutation.mutateAsync(data)` | `executeAsync(data)` |
| `mutation.isPending` | `isPending` (or `isExecuting`) |
| `queryClient.invalidateQueries({ queryKey })` | `revalidatePath(...)` / `revalidateTag(...)` **inside the action** |
| Validation only in the form's Zod schema | Same schema **re-run on the server** — the real boundary |
| `onError: (e) => showError(translateError(e))` | `onError: ({ error }) => …error.serverError` (already normalized) |
| `navigate({ to })` in `onSuccess` | `router.push()` in `onSuccess`, or `redirect()` inside the action |

Everything else — service layer, feature folders, i18n, form components — is unchanged.

---

## Where the files live

Actions belong to the feature, never to `app/` (see `feature-architecture`):

```
features/your-feature/
├── actions/
│   ├── create-your-feature.action.ts    # 'use server' — one operation per file
│   ├── update-your-feature.action.ts
│   ├── delete-your-feature.action.ts
│   └── index.ts                          # barrel — plain re-exports, no 'use server' of its own
├── schemas/
│   └── your-feature.schema.ts            # Zod — imported by BOTH form and action
├── services/
│   └── your-feature.service.ts           # ky → Go API, runs server-side here
├── components/
└── types/
```

Plus one project-wide file: `src/core/safe-action.ts` — the action clients.

The `hooks/` folder from the Vite project mostly disappears: there is no `useCreateYourFeature`. `useAction(createYourFeature)` is already the hook, and wrapping it in another hook just hides the callbacks the component needs.

---

## 1. The action client (once per project)

`src/core/safe-action.ts` defines a small hierarchy: `actionClient` (public) → `authAction` (session required). Every action is built from one of them, so cross-cutting concerns are written once.

```ts
// src/core/safe-action.ts
import { createSafeActionClient, returnServerError } from 'next-safe-action'
import { HTTPError, TimeoutError } from 'ky'
import { z } from 'zod'
import { getServerToken } from '@/core/api/server-token'   // reads the token cookie
import { getLogger } from '@/lib/log-context'               // structured-logging — request-bound logger

/** The only error shape the client ever sees. Must be JSON-serializable. */
export type AppServerError = {
  status: string      // API status code: INVALID_ARGUMENT | NOT_FOUND | ALREADY_EXISTS | ...
  message: string     // backend message or an i18n key — translated on the client
  details?: string[]  // backend field-level validation lines, if any
}

export const returnAppError: (e: AppServerError) => never = returnServerError

export const actionClient = createSafeActionClient({
  defineMetadataSchema: () => z.object({ actionName: z.string() }),
  defaultValidationErrorsShape: 'flattened',
  handleServerError: async (error, { metadata }): Promise<AppServerError> => {
    const log = await getLogger()
    const action = metadata?.actionName

    if (error instanceof HTTPError) {
      // Unlike Axios's error.response.data, ky's response body isn't parsed yet.
      const body = await error.response.json<Partial<AppServerError>>().catch(() => undefined)
      const status = error.response.status

      // 5xx is ours; 4xx is usually an expected rejection the backend already logged.
      if (status >= 500) log.error({ err: error, event: 'action.error', action }, 'action failed')
      else log.warn({ event: 'action.rejected', action, status: body?.status }, 'action rejected')

      return {
        status: body?.status ?? 'INTERNAL',
        message: body?.message ?? error.message,
        details: body?.details,
      }
    }
    // No HTTP response at all (DNS/network failure, or ky's own request timeout) → unreachable, not a business failure.
    if (error instanceof TimeoutError || error instanceof TypeError) {
      log.error({ err: error, event: 'action.error', action }, 'action failed: api unreachable')
      return { status: 'UNAVAILABLE', message: 'errors.unavailable.apiUnreachable' }
    }
    log.error({ err: error, event: 'action.error', action }, 'action failed unexpectedly')
    return { status: 'INTERNAL', message: 'errors.internal.serverError' }
  },
})

/** Session-bound client. `ctx.token` is typed and available in every action built from it. */
export const authAction = actionClient.use(async ({ next }) => {
  const token = await getServerToken()
  if (!token) {
    returnAppError({ status: 'UNAUTHENTICATED', message: 'errors.unauthenticated.tokenMissing' })
  }
  return next({ ctx: { token } })
})
```

Three things earn their place here:

- **`defineMetadataSchema`** forces every action to declare `actionName`, which doubles as the `action` field on every log line above (and any future Sentry/audit middleware) without touching each action.
- **`defaultValidationErrorsShape: 'flattened'`** returns `{ formErrors, fieldErrors }`, which maps 1:1 onto form field names. Note it keeps only one level — if a feature has genuinely nested object fields, override that action with the default `formatted` shape (see `references/action-client.md`).
- **`handleServerError` is the only exit** for unexpected errors. Anything it doesn't recognize becomes a generic `INTERNAL`, so a stack trace or SQL fragment can't leak — and the raw `error` only ever reaches `log.error`'s `err` field, server-side, never the client.

Don't log `clientInput` here — the contract's redaction rules apply to action payloads too, and a form input can carry a password or token. Log `action` (from metadata) and identifiers, not the whole payload. See `structured-logging` for what's safe to attach.

> **Server-side `ky`:** the Vite `axiosInstance` reads the token from `localStorage` in a request interceptor. That doesn't exist on the server, and it's a different library besides. On Next.js, service methods take the token explicitly (`ctx.token`) and the server `ky` instance has no auth interceptor or hook — see `references/action-client.md`.

Full file with role checks, standalone middleware, and backend-422 → field-error mapping: **`references/action-client.md`**.

---

## 2. The schema (shared with the form)

One schema per operation, in `features/your-feature/schemas/`, written as a factory taking a translator — the pattern in `frontend-i18n`:

```ts
// features/your-feature/schemas/your-feature.schema.ts
import { z } from 'zod'

export type Translator = (key: string, values?: Record<string, unknown>) => string

export const getCreateYourFeatureSchema = (t: Translator) =>
  z.object({
    name: z.string().min(1, t('validation.required')).max(255, t('validation.maxLength', { max: 255 })),
    email: z.email(t('validation.email')),          // Zod 4: top-level format
    status: z.enum(['active', 'inactive']),
    quota: z.number().min(0, t('validation.positive')),
  })

export type CreateYourFeatureInput = z.infer<ReturnType<typeof getCreateYourFeatureSchema>>
```

The schema runs **twice**, and both sides get a real translator — Next.js projects use `next-intl`, which has a server-side API:

- **The form** calls the factory with `useTranslations()` — messages appear next to the fields.
- **The action** calls it with `await getTranslations()` inside an async `inputSchema` factory, so validation that the client couldn't perform still comes back translated.

One schema, one set of rules, no identity-translator tricks. The client validation is for UX; the action's is the security boundary.

Zod 4 specifics (top-level formats, `error` param, coercion for `FormData`, discriminated unions, `treeifyError`): **`references/zod-schemas.md`**. The translator itself — namespaces, ICU syntax, `getTranslations` vs `useTranslations`: **`frontend-i18n`** → `references/next-intl.md`.

---

## 3. The action

```ts
// features/your-feature/actions/create-your-feature.action.ts
'use server'

import { revalidatePath } from 'next/cache'
import { returnValidationErrors } from 'next-safe-action'
import { getTranslations } from 'next-intl/server'
import { authAction } from '@/core/safe-action'
import { getCreateYourFeatureSchema } from '../schemas/your-feature.schema'
import { yourFeatureService } from '../services/your-feature.service'
import { toFieldErrors } from '@/shared/utils/action-errors'

// A factory, not a schema: it runs per call, so messages match the request's locale.
const inputSchema = async () => getCreateYourFeatureSchema(await getTranslations())

export const createYourFeature = authAction
  .metadata({ actionName: 'createYourFeature' })
  .inputSchema(inputSchema)
  .action(async ({ parsedInput, ctx }) => {
    let created
    try {
      created = await yourFeatureService.create(parsedInput, ctx.token)
    } catch (error) {
      // Backend field-level 422 → attach to the right form fields.
      // ky's response body isn't parsed yet (unlike Axios's error.response.data), so this awaits.
      const fieldErrors = await toFieldErrors(error)
      // Pass the factory itself, not its result — that's what types the error object.
      if (fieldErrors) return returnValidationErrors(inputSchema, fieldErrors)
      throw error // anything else → handleServerError normalizes it
    }

    revalidatePath('/section/your-features')
    return created
  })
```

Read the chain left to right — it's the request pipeline: session check (`authAction`) → metadata → input validation → your code. Nothing after `.inputSchema()` runs on invalid input, so `parsedInput` is always the schema's output type.

**Gotcha worth internalizing:** `returnValidationErrors` and `returnAppError`/`returnServerError` work by throwing. Call them from the `catch` block or before the `try`, never *inside* a `try` whose `catch` swallows errors — you'd catch your own control flow. (`return` in front of them is stylistic; they never return.)

Update and delete follow the same shape; update revalidates both the list and the detail path. Its schema is derived in the schema file (`getUpdateYourFeatureSchema = (t) => getCreateYourFeatureSchema(t).extend({ id: z.number() })`), not inline in the action:

```ts
export const updateYourFeature = authAction
  .metadata({ actionName: 'updateYourFeature' })
  .inputSchema(async () => getUpdateYourFeatureSchema(await getTranslations()))
  .action(async ({ parsedInput: { id, ...payload }, ctx }) => {
    const updated = await yourFeatureService.update(id, payload, ctx.token)
    revalidatePath('/section/your-features')
    revalidatePath(`/section/your-features/${id}`)
    return updated
  })
```

---

## 4. Calling it from a client component

```tsx
'use client'
import { useAction } from 'next-safe-action/hooks'
import { useRouter } from 'next/navigation'
import { useTranslation } from 'react-i18next'
import { approveYourFeature } from '@/features/your-feature/actions'

export function YourFeatureApproveButton({ id }: { id: number }) {
  const { t } = useTranslation()
  const router = useRouter()
  const { showSuccess, showError } = useSnackbar()
  const { translateBusinessError } = useAPIErrorTranslator()

  const { execute, isPending } = useAction(approveYourFeature, {
    onSuccess: () => {
      showSuccess(t('yourFeature.approveSuccess'))
      router.push('/section/your-features')
    },
    onError: ({ error }) => {
      if (error.serverError) {
        showError(translateBusinessError(error.serverError.status, error.serverError.message))
      } else if (error.validationErrors) {
        showError(t('validation.checkFields'))
      }
    },
  })

  return (
    <Button disabled={isPending} onClick={() => execute({ id })}>
      {isPending ? t('common.saving') : t('yourFeature.approve')}
    </Button>
  )
}
```

`error.serverError` is already the `AppServerError` shape, so `translateBusinessError(status, message)` from `useAPIErrorTranslator` consumes it directly — no `ky`/Axios error object required (see `react-standard` → `references/api-error-translator.md`).

Which execution API to reach for:

| Situation | Use |
|---|---|
| Button / programmatic trigger, needs loading + toasts | `useAction` → `execute` |
| Inside a TanStack Form `onSubmit` (needs to await the result) | `useAction` → `await executeAsync(value)` |
| Plain `<form action={…}>` with callbacks and previous result | `.stateAction()` + `useStateAction` |
| Form that must work with JS disabled | `.stateAction()` + React's `useActionState` |
| Instant UI feedback (toggle, add-to-list) | `useOptimisticAction` |
| Server Component or one-off with no UI feedback | call the action directly and read `result.data` |

Form wiring, `executeAsync` error handling, optimistic updates, and file uploads: **`references/hooks-and-forms.md`**.

---

## Errors: three channels, three destinations

| Kind | Produced by | Arrives as | Goes to |
|---|---|---|---|
| **Validation** | schema failure, or `returnValidationErrors(schema, …)` | `result.validationErrors` | the form fields |
| **Server (expected)** | `returnAppError({ status, message })` — bypasses `handleServerError` | `result.serverError` | a toast, translated |
| **Server (unexpected)** | any thrown error → `handleServerError` | `result.serverError` | a generic toast; detail stays in server logs |
| **Navigation** | `redirect()` / `notFound()` / `forbidden()` | no field set; `hasNavigated` status | Next.js navigates |

At most one of `data`, `validationErrors`, `serverError` is ever populated — checking one narrows the others in TypeScript.

Two consequences worth knowing before they bite:

- **`redirect()` inside an action means `onSuccess` never fires** — a redirect is a navigation, not a success. Put post-save side effects in `onNavigation`, or redirect from `onSuccess` with `router.push()` instead.
- **Business rules that belong to a field should be validation errors, not server errors.** "Email already registered" reads much better under the email input than in a toast — that's what `returnValidationErrors` is for.

---

## Refreshing data after a mutation

Server Components read fresh data on every render of a revalidated path, so refreshing means telling Next what went stale — inside the action, before returning:

```ts
revalidatePath('/section/your-features')            // list page
revalidatePath(`/section/your-features/${id}`)      // detail page
revalidateTag('your-features')                      // if the service fetches with { next: { tags } }
```

Rules of thumb, mirroring `tanstack-query`'s invalidation strategy: **create/delete** → revalidate the list; **update** → revalidate list + detail. Never call `revalidatePath` after `redirect()` — the redirect throws, so the line never runs.

If the project *also* uses TanStack Query on the client, the cache there is separate and needs its own invalidation. See below.

---

## Does this project use TanStack Query too?

Check `package.json` for `@tanstack/react-query`:

| Finding | What to do |
|---|---|
| Absent | Native only. `useAction` + `revalidatePath`. Do **not** add TanStack Query for mutations. |
| Present, but only for client-side reads | Keep mutations on `useAction`; after `execute` succeeds, invalidate the affected query keys in `onSuccess`. |
| Present and mutations should live in its cache (retries, devtools, offline, optimistic cache writes) | Add `@next-safe-action/adapter-tanstack-query` and use `mutationOptions(action)` inside `useMutation` — `mutate()` works again, now backed by a validated action. |

Whichever applies, **never pass a Server Action as a `queryFn`.** Actions are POST-only and queued serially, so React Query's parallel fetch/refetch model leaves queries stuck pending — TanStack Query warns against it explicitly. Client-side reads go through a `GET` route handler; the read-side App Router setup (`getQueryClient`, prefetch → `dehydrate` → `HydrationBoundary`, streaming) lives in `nextjs-standard` → `references/tanstack-query-app-router.md`, not here.

The adapter (`mutationOptions`, `ActionMutationError`, optimistic updates) and how `revalidatePath` interacts with the browser cache: **`references/tanstack-query-bridge.md`**.

---

## Anti-patterns

- **Using an action to fetch data.** Server Actions are POST-only and queued per client, so parallel reads serialize into a waterfall — and called from a query library they can leave queries stuck pending. Read in a Server Component (`await yourFeatureService.getAll(...)`), pass a promise down to `use()`, or add a `GET` route handler when the browser genuinely needs to refetch on its own.
- **`'use server'` at the top of a file that also exports a schema or constant.** Next.js rejects any non-async export. Import them from `schemas/` instead.
- **Trusting `parsedInput.userId` / `role` / `orgId`.** The client controls those. Derive identity in middleware and read it from `ctx`.
- **`try { … } catch { throw new Error(e.message) }` inside an action.** It destroys the normalization `handleServerError` does and can leak backend internals. Let errors propagate.
- **Wrapping `useAction` in a custom `useCreateX` hook** just to mirror the Vite project. The callbacks (`onSuccess`, `onError`) are component-specific; hiding them forces awkward parameter passing.
- **Calling an action from a Server Component to render data.** Just call the service.
- **Skipping `.metadata({ actionName })`** when the client defines a metadata schema — TypeScript will stop you, and the log line loses its subject.

---

## Checklist for a new mutation

- [ ] Schema factory in `features/[feature]/schemas/` — used by both the form and the action
- [ ] Action file in `features/[feature]/actions/`, `'use server'` at the top, only async exports
- [ ] Built from `authAction` (or `actionClient` if genuinely public)
- [ ] `.metadata({ actionName })` → `.inputSchema(schema)` → `.action(...)`
- [ ] Service called with `ctx.token`; no secrets or tokens in `parsedInput`
- [ ] Backend field errors mapped via `returnValidationErrors`; expected business failures via `returnAppError`
- [ ] `revalidatePath` / `revalidateTag` for every page the write affects
- [ ] Client uses `useAction` with `isPending` on the button and translated `onSuccess`/`onError`
- [ ] New i18n keys added to **both** `en` and `lo` translation files
- [ ] Barrel export updated in `actions/index.ts`

---

## Reference files

| File | Read it when |
|---|---|
| `references/action-client.md` | Setting up or extending `core/safe-action.ts` — role middleware, server `ky` instance, `toFieldErrors`, per-action error shapes, typed error unions |
| `references/hooks-and-forms.md` | Wiring a form: TanStack Form + `executeAsync`, `useStateAction`, `useActionState`, optimistic updates, file uploads |
| `references/zod-schemas.md` | Writing the schema: Zod 4 API, `FormData` coercion, sharing/extending schemas, server-side translated messages |
| `references/tanstack-query-bridge.md` | The project has `@tanstack/react-query` and mutations should live in its cache: the `@next-safe-action/adapter-tanstack-query` `mutate()` adapter, `ActionMutationError` handling, optimistic cache updates, and the two-cache invalidation story. For the read-side App Router SSR setup (`getQueryClient`, prefetch/dehydrate/hydrate, the client-`queryFn` problem, streaming), see `nextjs-standard` → `references/tanstack-query-app-router.md` instead |
