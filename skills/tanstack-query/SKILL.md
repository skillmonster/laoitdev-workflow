---
name: tanstack-query
description: "How to use TanStack Query v5 for data fetching and cache management: on TanStack Start (server functions as queryFn, QueryClient created in getRouter(), mutations through useServerFn + useMutation) and on existing React+Vite/react-standard projects (Axios services, useMutation). Use this whenever creating hooks for API calls — list queries, single-item queries, create/update/delete mutations, or cache invalidation — or when the user asks to 'fetch this data', 'show a loading/spinner state while it loads', 'cache this so it doesn't refetch every time', 'refresh the list after saving', or 'call the API', even without naming TanStack Query. Covers useQuery, useMutation, query key factories, staleTime defaults, and the Start and Vite data layers. On Next.js App Router (nextjs-standard) projects, reads still use this skill's useQuery patterns, but writes/mutations go through Server Actions instead — see nextjs-server-actions, not useMutation here."
---

# Data Fetching with TanStack Query

> **Which stack?** The brief or plan names it; run `frontend-standard` detection only when neither does.
> - **TanStack Start:** read this file. Reads call server functions; writes go through `useServerFn` + `useMutation` (rules in `start-server-functions`).
> - **React SPA (Vite, existing projects):** read this file AND `references/react-spa-vite.md` before writing code (Axios services, client-only fetch hooks, `useMutation` as the write path).
> - **Next.js:** follow the existing Next.js notes in this file (below).

> **On Next.js, the Start and Vite code below does not apply.** Writes go through Server Actions (`next-safe-action` + Zod) — read **`nextjs-server-actions`**; reads with Query are in **`nextjs-standard`** → `references/tanstack-query-app-router.md`. The rules of this file still apply when `@tanstack/react-query` is installed: the query-key factory, never copying query data into a store, empty defaults, and the invalidation strategy. Run `frontend-standard` detection if unsure which framework this project uses.

## Core Invariants (always enforced — never violate)

- Always define query keys as a factory object in the feature's constants file — never inline ad-hoc array keys.
- **Never copy query data into a client store** (`useEffect(() => setX(data))`). Server data stays in the query cache; a store (see `zustand-store`) holds only the user's choices, and those can feed a `queryKey`.
- **Never default a list to a fresh `[]` inline** (`data?.items || []`). Hoist one module-level `const EMPTY` and return that — see [Empty defaults](#empty-defaults).

## Query Keys

Always define query keys as a factory object in the feature's constants file. This makes invalidation precise.

```ts
// constants/your-feature.constants.ts
import type { YourFeatureFilterParams } from '../types'

export const YOUR_FEATURE_QUERY_KEYS = {
  all: ['your-features'] as const,
  lists: () => [...YOUR_FEATURE_QUERY_KEYS.all, 'list'] as const,
  list: (params: YourFeatureFilterParams) => [...YOUR_FEATURE_QUERY_KEYS.lists(), params] as const,
  details: () => [...YOUR_FEATURE_QUERY_KEYS.all, 'detail'] as const,
  detail: (id: number) => [...YOUR_FEATURE_QUERY_KEYS.details(), id] as const,
}
```

## Start: setup

Create the `QueryClient` inside `getRouter()`, never at module level: Start builds a new router per SSR request, and a shared client would leak one user's cache into another's HTML. Connect it with `@tanstack/react-router-ssr-query`, which provides the Query provider and handles dehydration, hydration and streaming. Do not add a second `QueryClient`, a second provider or your own dehydrate call.

```tsx
// src/router.tsx
import { QueryClient } from '@tanstack/react-query'
import { createRouter } from '@tanstack/react-router'
import { setupRouterSsrQueryIntegration } from '@tanstack/react-router-ssr-query'
import { routeTree } from './routeTree.gen'

export function getRouter() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { staleTime: 30_000 } }, // example value: pick one to suit the app
  })
  const router = createRouter({
    routeTree,
    context: { queryClient },
    defaultPreload: 'intent',
    defaultPreloadStaleTime: 0, // let Query decide freshness
  })
  setupRouterSsrQueryIntegration({ router, queryClient })
  return router
}
```

Declare `queryClient: QueryClient` in `createRootRouteWithContext` so loaders can read it from `context`. Install `@tanstack/react-query` and `@tanstack/react-router-ssr-query` with `bun add`.

## Start: queryOptions over a server function

A route loader runs on the server and in the browser, so a read of private data lives in a server function (`createServerFn`, covered by the global auth middleware, with `.validator()`: see `start-server-functions`). The `queryFn` calls it with `{ data }`. Keep key and function together and share the options between the loader and the component.

```ts
// features/your-feature/hooks/your-feature.queries.ts
import { queryOptions } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { getYourFeatures, getYourFeature } from '../server/your-feature.functions'
import type { YourFeatureFilterParams } from '../types'

export const yourFeaturesOptions = (params: YourFeatureFilterParams) =>
  queryOptions({
    queryKey: YOUR_FEATURE_QUERY_KEYS.list(params),
    queryFn: () => getYourFeatures({ data: params }),
  })

export const yourFeatureOptions = (id: number) =>
  queryOptions({
    queryKey: YOUR_FEATURE_QUERY_KEYS.detail(id),
    queryFn: () => getYourFeature({ data: { id } }),
  })
```

- Put the identity in the key. When search values matter, validate them and put them in both `loaderDeps` and the query key. A key is not access control and never holds a secret.
- A plain `useQuery` with no prefetch in the loader does not guarantee the data is in the SSR HTML.

```ts
// hooks/useYourFeatures.ts
import { useQuery } from '@tanstack/react-query'
import { yourFeaturesOptions } from './your-feature.queries'

/** One shared reference for the not-loaded-yet case. See "Empty defaults" below. */
const EMPTY: YourFeature[] = []

export function useYourFeatures(params: YourFeatureFilterParams) {
  const { data, isLoading, error, isError } = useQuery(yourFeaturesOptions(params))
  return { yourFeatures: data?.yourFeatures ?? EMPTY, isLoading, error, isError }  // field names depend on API response shape
}
```

> Vite SPA list and single-item hooks (Axios service, `signal`): `references/react-spa-vite.md` → "List Query", "Single Item Query".

## Start: loader prefetch

```tsx
// routes/_layout/feature/$featureId/index.tsx
loader: async ({ params, context }) => {
  await context.queryClient.query(yourFeatureOptions(Number(params.featureId)))
},
component: FeatureDetail,   // useSuspenseQuery(yourFeatureOptions(id)) hits the cache; no second call
```

- `queryClient.query` needs Query 5.102 or later; check the installed version.
- `await` what decides the main content, title, authorization, redirects or whether the page exists. Secondary data can start without `await` inside the loader and render under `<Suspense>`; attach a `.catch` so a failure is not an unhandled rejection on the server.

> Vite SPA loader prefetch with `ensureQueryData`: `references/react-spa-vite.md` → "Route Loader Prefetch".

## Start: mutations

Write through a server function wrapped by `useServerFn`, inside `useMutation`; invalidate on success and return the promise so the mutation stays pending until the active queries refetch.

```tsx
// hooks/useUpdateYourFeature.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useServerFn } from '@tanstack/react-start'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { updateYourFeature } from '../server/your-feature.functions'
import type { YourFeatureUpdateRequest } from '../types'

export function useUpdateYourFeature(id: number) {
  const queryClient = useQueryClient()
  const update = useServerFn(updateYourFeature)   // a plain function: redirects and notFound work; no loading state of its own

  return useMutation({
    mutationFn: (data: YourFeatureUpdateRequest) => update({ data: { id, ...data } }),
    onSuccess: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() }),
        queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.detail(id) }),
      ]),
  })
}
```

Create and delete follow the same shape (see "Cache Invalidation Strategy"). The component uses `mutation.mutate(...)` and `mutation.isPending` as usual.

| After the write | Call |
|---|---|
| Query-cache data changed | `queryClient.invalidateQueries` |
| Loader data or route context changed | `router.invalidate()` |
| Both changed (a login) | both |
| The write returns the full updated resource | `setQueryData` |

None of these purge a CDN. On sign-out or account switch, cancel and remove the previous account's private queries yourself, then reload the route context.

> Vite SPA mutations (`useCreateYourFeature`, `useUpdateYourFeature`, `useDeleteYourFeature`), the Axios service layer and "Using Mutations in Components": `references/react-spa-vite.md`.

<a id="empty-defaults"></a>
## Empty Defaults

`data` is `undefined` until the first response lands, and on every subsequent render while a
refetch is in flight for a new key. Writing the fallback inline mints a **new array on every
render**:

```ts
// ❌ a fresh [] each render — every downstream useMemo/memo sees a changed input
return { yourFeatures: data?.yourFeatures || [] }
```

Nothing downstream can memoize against that: `useMemo([items])` recomputes forever, a `memo`
row component re-renders, and a `WeakMap` keyed on the array never hits. Hoist one reference
per module and return it:

```ts
const EMPTY: YourFeature[] = []

return { yourFeatures: data?.yourFeatures ?? EMPTY }
```

Keep it `T[]`, not `readonly T[]` — `DataTable`/`MaterialReactTable` declare `data: TData[]`,
and a `readonly` array will not assign to it.

The same applies to object defaults — `data?.pagination || { total: 0, page: 1 }` is a new
object each render. Hoist a `const EMPTY_PAGINATION` too.

Once the hook returns a stable empty, **consumers must not re-add a default**. Passing
`items || []` at the call site puts the fresh array right back.

> Full reasoning, plus the derived-data caching this enables:
> `react-standard/references/render-performance.md` §3 (Next.js: `nextjs-standard/…`).

---

## Cache Invalidation Strategy

- After **create**: invalidate `lists()`
- After **update**: invalidate both `lists()` and `detail(id)`
- After **delete**: invalidate `lists()`
- For granular invalidation, pass `exact: true` or specific query keys

```ts
// Invalidate all lists (any params)
queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })

// Invalidate exact detail
queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.detail(id) })

// Invalidate everything for this feature
queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.all })
```
