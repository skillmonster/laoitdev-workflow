# Filter + Pagination Pattern: React SPA on Vite (legacy variant)

Read this together with `SKILL.md` on an existing React SPA (Vite) project. Layers 1, 2 and 4 are identical on Start and Vite; only the fetching in Layer 3 differs. The passages below were moved here unchanged from the main file. Also read `react-standard` and `tanstack-query`.

---

## Layer 3 — Query hook (Axios service)

```ts
// features/your-feature/hooks/useFeatures.ts
import type { FeatureQueryParams, Feature, Pagination } from '../types'

// Stable references for the not-loaded-yet case — a fresh [] or {} each render
// invalidates every memo downstream. See tanstack-query "Empty Defaults".
const EMPTY: Feature[] = []
const EMPTY_PAGINATION: Pagination = { total: 0, page: 1, page_size: 20, totalPages: 0 }

export function useFeatures(params: FeatureQueryParams) {
  const { data, isLoading, error, isError } = useQuery({
    queryKey: YOUR_FEATURE_QUERY_KEYS.list(params),
    queryFn: ({ signal }) => yourFeatureService.getAll(params, signal),
  })

  return {
    items: data?.items ?? EMPTY,
    pagination: data?.pagination ?? EMPTY_PAGINATION,
    isLoading,
    error: error as APIError | null,
    isError,
  }
}
```

The service strips undefined filter fields before sending to the API — do not pass empty strings:

```ts
// features/your-feature/services/your-feature.service.ts
export const yourFeatureService = {
  getAll: async (params: FeatureQueryParams, signal?: AbortSignal) => {
    const { data } = await axiosInstance.get<PaginatedResponse<Feature>>('/your-feature', {
      params: {
        page:      params.page,
        page_size: params.page_size,
        ...(params.search && { search: params.search }),
        ...(params.status && { status: params.status }),
      },
      signal,
    })
    return data
  },
}
```
