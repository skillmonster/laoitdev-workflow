---
name: tanstack-query
description: "How to use TanStack Query v5 for data fetching, and (on React+Vite/react-standard projects) mutations and cache management. Use this whenever creating hooks for API calls — list queries, single-item queries, create/update/delete mutations, or cache invalidation — or when the user asks to 'fetch this data', 'show a loading/spinner state while it loads', 'cache this so it doesn't refetch every time', 'refresh the list after saving', or 'call the API', even without naming TanStack Query. Covers useQuery, useMutation, query key factories, staleTime defaults, and the service layer pattern. On Next.js App Router (nextjs-standard) projects, reads still use this skill's useQuery patterns, but writes/mutations go through Server Actions instead — see nextjs-server-actions, not useMutation here."
---

# Data Fetching with TanStack Query

> **On Next.js, the mutation sections below don't apply.** Writes go through Server Actions (`next-safe-action` + Zod) — read **`nextjs-server-actions`**. The query sections still apply when `@tanstack/react-query` is installed. Run `frontend-standard` detection if unsure which framework this project uses.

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

## List Query

```ts
// hooks/useYourFeatures.ts
import { useQuery } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { yourFeatureService } from '../services'
import type { YourFeatureFilterParams, YourFeature } from '../types'
import type { APIError } from '@/shared/types/api.types'

/** One shared reference for the not-loaded-yet case. See "Empty defaults" below. */
const EMPTY: YourFeature[] = []

export function useYourFeatures(params?: YourFeatureFilterParams) {
  const { data, isLoading, error, isError } = useQuery({
    queryKey: YOUR_FEATURE_QUERY_KEYS.list(params || {}),
    queryFn: ({ signal }) => yourFeatureService.getAll(params, signal),
  })

  return {
    yourFeatures: data?.yourFeatures ?? EMPTY,  // field names depend on API response shape
    totalCount: data?.totalCount || 0,
    page: data?.page || 1,
    pageSize: data?.pageSize || 20,
    isLoading,
    error: error as APIError | null,
    isError,
  }
}
```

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

## Single Item Query

```ts
// hooks/useYourFeature.ts
import { useQuery } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { yourFeatureService } from '../services'
import type { APIError } from '@/shared/types/api.types'

export function useYourFeature(id: number) {
  const { data, isLoading, error, isError } = useQuery({
    queryKey: YOUR_FEATURE_QUERY_KEYS.detail(id),
    queryFn: ({ signal }) => yourFeatureService.getById(id, signal),
    enabled: !!id,
  })

  return {
    yourFeature: data || null,  // field name depends on API response shape
    isLoading,
    error: error as APIError | null,
    isError,
  }
}
```

## Create Mutation

```ts
// hooks/useCreateYourFeature.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { yourFeatureService } from '../services'
import type { YourFeatureCreateRequest } from '../types'

export function useCreateYourFeature() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: YourFeatureCreateRequest) => yourFeatureService.create(data),
    onSuccess: () => {
      // Invalidate the list so it refetches
      queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
    },
  })
}
```

## Update Mutation

```ts
// hooks/useUpdateYourFeature.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { yourFeatureService } from '../services'
import type { YourFeatureUpdateRequest } from '../types'

export function useUpdateYourFeature(id: number) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (data: YourFeatureUpdateRequest) => yourFeatureService.update(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
      queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.detail(id) })
    },
  })
}
```

## Delete Mutation

```ts
// hooks/useDeleteYourFeature.ts
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { YOUR_FEATURE_QUERY_KEYS } from '../constants'
import { yourFeatureService } from '../services'

export function useDeleteYourFeature() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: (id: number) => yourFeatureService.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: YOUR_FEATURE_QUERY_KEYS.lists() })
    },
  })
}
```

## Service Layer Pattern

Each feature has a service object in `services/your-feature.service.ts`. The service handles Axios calls; hooks handle caching.

```ts
import { axiosInstance } from '@/core/api'
import { YOUR_FEATURE_ENDPOINTS } from '../constants'
import type { YourFeaturesResponse, YourFeatureDetailResponse, YourFeatureCreateRequest } from '../types'

export const yourFeatureService = {
  async getAll(params?: YourFeatureFilterParams, signal?: AbortSignal): Promise<YourFeaturesResponse> {
    const { data } = await axiosInstance.get<YourFeaturesResponse>(
      YOUR_FEATURE_ENDPOINTS.BASE, { params, signal }
    )
    return data
  },

  async getById(id: number, signal?: AbortSignal): Promise<YourFeatureDetailResponse> {
    const { data } = await axiosInstance.get<YourFeatureDetailResponse>(
      YOUR_FEATURE_ENDPOINTS.DETAIL(id), { signal }
    )
    return data
  },

  async create(payload: YourFeatureCreateRequest, signal?: AbortSignal) {
    const { data } = await axiosInstance.post(YOUR_FEATURE_ENDPOINTS.BASE, payload, { signal })
    return data
  },

  async update(id: number, payload: YourFeatureUpdateRequest, signal?: AbortSignal) {
    const { data } = await axiosInstance.put(YOUR_FEATURE_ENDPOINTS.UPDATE(id), payload, { signal })
    return data
  },

  async delete(id: number, signal?: AbortSignal) {
    const { data } = await axiosInstance.delete(YOUR_FEATURE_ENDPOINTS.DETAIL(id), { signal })
    return data
  },
}
```

## Using Mutations in Components

```tsx
const createMutation = useCreateYourFeature()

// In form onSubmit or button handler:
createMutation.mutate(formData, {
  onSuccess: () => {
    showSuccess(t('feature.createSuccess'))
    navigate({ to: '/feature' })
  },
  onError: (error) => {
    showError(translateError(error))
  },
})

// Check pending state for loading UI:
<Button disabled={createMutation.isPending}>
  {createMutation.isPending ? t('common.saving') : t('common.save')}
</Button>
```

## Route Loader Prefetch

For detail pages, prefetch in the route loader so data is ready before the component renders:

```ts
// routes/_layout/section/feature/$featureId/index.tsx
loader: async ({ params, context }) => {
  await context.queryClient.ensureQueryData({
    queryKey: YOUR_FEATURE_QUERY_KEYS.detail(Number(params.featureId)),
    queryFn: ({ signal }) => yourFeatureService.getById(Number(params.featureId), signal),
  })
},
```

The component's `useYourFeature(id)` call then hits the cache immediately.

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
