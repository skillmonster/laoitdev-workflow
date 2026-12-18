# TanStack Query on a React SPA (Vite) — legacy variant

> Read this file only on an existing React SPA on Vite (`react-standard`), together with `SKILL.md`. A TanStack Start project does not use these patterns: it reads and writes through server functions (see `SKILL.md`).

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
