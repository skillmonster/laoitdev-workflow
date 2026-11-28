# The next-safe-action ↔ TanStack Query adapter

Read this only after confirming `@tanstack/react-query` is in `package.json` **and** the mutation should live in its cache (retries, devtools, offline, optimistic writes — see the decision table in `SKILL.md` → "Does this project use TanStack Query too?"). This file covers **writes only** — mutations stay Server Actions built with next-safe-action; TanStack Query only decides where the *result* is cached.

For the read side — prefetch on the server, hydrate on the client, the client `queryFn` problem, streaming — see `nextjs-standard` → `references/tanstack-query-app-router.md`. That setup (`getQueryClient`, `<Providers>`) is a prerequisite here: a mutation using the adapter still needs a mounted `QueryClientProvider` to call `useQueryClient()`.

Source: next-safe-action's own [TanStack Query integration guide](https://next-safe-action.dev/docs/integrations/tanstack-query). Versions here target `@tanstack/react-query` v5.

## Contents

1. [Writes — two wiring options](#1-writes--two-wiring-options)
2. [Error handling through `ActionMutationError`](#2-error-handling-through-actionmutationerror)
3. [Optimistic cache updates](#3-optimistic-cache-updates)
4. [Two caches, one mutation](#4-two-caches-one-mutation)

---

## 1. Writes — two wiring options

Mutations remain next-safe-action Server Actions in both options. What differs is who hears about the result.

### Path A — `useAction` + manual invalidation

No new dependency. The action is unchanged; the component invalidates the affected keys:

```tsx
'use client'
const queryClient = useQueryClient()

const { execute, isPending } = useAction(createYourFeature, {
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
    showSuccess(t('yourFeature.createSuccess'))
  },
})
```

Invalidation rules carry over from `tanstack-query` unchanged: create → `lists()`, update → `lists()` + `detail(id)`, delete → `lists()`.

### Path B — the adapter (`mutate` semantics)

```bash
bun add @next-safe-action/adapter-tanstack-query
```

`mutationOptions(action, opts?)` builds a complete `UseMutationOptions` — it supplies `mutationFn`, so pass everything else (`onSuccess`, `onError`, `retry`, `onMutate`) through `opts`:

```tsx
'use client'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { mutationOptions, hasValidationErrors } from '@next-safe-action/adapter-tanstack-query'
import { createYourFeature } from '@/features/your-feature/actions'

export function useCreateYourFeature() {
  const queryClient = useQueryClient()

  return useMutation(
    mutationOptions(createYourFeature, {
      onSuccess: () => {
        queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
      },
      // Never retry a rejected payload — it will be rejected identically every time.
      retry: (count, error) => (hasValidationErrors(error) ? false : count < 3),
    })
  )
}
```

This is the one place a `useCreateYourFeature` wrapper hook is worth keeping: it's the same file the Vite project had, and components keep calling `mutation.mutate(data, { onSuccess })`.

Under the hood the adapter calls the action, inspects the result envelope, throws `ActionMutationError` when `serverError` or `validationErrors` is present, and returns `data` otherwise — which is what makes `isError`, `error`, `failureCount`, retries, devtools, and offline persistence behave like any other mutation.

**Do not combine the adapter with `throwServerError: true` or `throwValidationErrors: true`.** React's Flight protocol flattens errors thrown across the server boundary — custom properties are stripped and in production the message is replaced by a generic string, leaving the adapter nothing structured to read.

Choose Path B when you want retries, devtools visibility, offline mutation persistence, or `onMutate` cache writes. Otherwise Path A is less machinery.

---

## 2. Error handling through `ActionMutationError`

```ts
class ActionMutationError<ServerError, ShapedErrors> extends Error {
  readonly kind: 'server' | 'validation' | 'both'
  readonly serverError?: ServerError    // your AppServerError
  readonly validationErrors?: ShapedErrors
}
```

Three type guards, all from the adapter package:

```tsx
import { isActionMutationError, hasServerError, hasValidationErrors } from '@next-safe-action/adapter-tanstack-query'

onError: (error) => {
  if (hasValidationErrors(error)) {
    showFieldErrors(error.validationErrors)          // → the form
  } else if (hasServerError(error)) {
    showError(translateBusinessError(error.serverError.status, error.serverError.message))
  }
}
```

`isActionMutationError(unknown)` is the one for a `catch` around `mutateAsync`, where the value isn't typed yet.

Navigation errors (`redirect()`, `notFound()`, …) are handled for you: the adapter composes `throwOnError` so they always re-throw during render and Next.js performs the navigation. A `throwOnError` you pass is composed, not replaced.

---

## 3. Optimistic cache updates

The adapter's advantage over `useOptimisticAction` is that the optimistic value goes into the **query cache**, so every component reading that key updates, not just the one holding the hook:

```tsx
useMutation(mutationOptions(toggleFavorite, {
  onMutate: async (input) => {
    await queryClient.cancelQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
    const previous = queryClient.getQueryData(YOUR_FEATURE_QUERY_KEYS.lists())
    queryClient.setQueryData(YOUR_FEATURE_QUERY_KEYS.lists(), (old) => applyToggle(old, input.id))
    return { previous }
  },
  onError: (_error, _input, context) => {
    if (context?.previous) queryClient.setQueryData(YOUR_FEATURE_QUERY_KEYS.lists(), context.previous)
  },
  onSettled: () => queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() }),
}))
```

Rollback is manual here, unlike `useOptimisticAction` where React reverts automatically. That's the trade for cache-wide visibility.

---

## 4. Two caches, one mutation

A write in this stack can invalidate **two** independent things:

| Cache | Invalidated by | Affects |
|---|---|---|
| Next.js Router / Data Cache (server) | `revalidatePath` / `revalidateTag` **inside the action** | Server Components, prefetches, `await`ed service reads |
| TanStack Query cache (browser) | `queryClient.invalidateQueries` in `onSuccess` | every `useQuery` in client components |

They are not fully independent, and the interaction is worth knowing because it explains behavior that otherwise looks like a bug:

**`revalidatePath` re-runs the prefetch, and the fresh dehydrated state hydrates into the live browser cache.** `HydrationBoundary` compares `dataUpdatedAt` per query: new queries hydrate during render, and *existing* ones are overwritten only when the incoming data is newer — after commit, so an aborted transition doesn't flash stale data onto the current page. So for a key that is prefetched on the server, `revalidatePath` alone often refreshes the client cache too.

Practical rules:

- The record appears in a **Server Component or a prefetched key** → `revalidatePath`/`revalidateTag` in the action.
- The record appears in a `useQuery` that is **never prefetched** (client-only filters, infinite scroll) → `invalidateQueries` in `onSuccess`.
- Both → do both. The double refresh is cheap and the failure mode of skipping one is stale UI that only some users see.
- If the list looks stale *only after a filter change*, suspect a query-key mismatch between prefetch and hook — see `nextjs-standard` → `references/tanstack-query-app-router.md` §3 — not the invalidation.
