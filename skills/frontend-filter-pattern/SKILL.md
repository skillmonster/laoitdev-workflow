---
name: frontend-filter-pattern
description: "How to build a filterable, paginated list feature on TanStack Start (and the existing Vite SPA). Use this whenever creating any list page with filters, pagination, or search — it covers all four layers working together: search schema (router), filter component (local state + URL), query hook (reads URL params, calls a server function), and table (MaterialReactTable with PaginationMeta). Also use when asked 'how do filters connect to the table', 'how do search params work with queries', or 'how to wire up pagination with filters'."
---

# Filter + Pagination Pattern

- **TanStack Start:** read this file.
- **React SPA (Vite, existing projects):** read this file AND `references/react-spa-vite.md` before writing code.
- **Next.js:** follow the existing Next.js notes in this file (URL state there is `nextjs-nuqs`).

A filterable list involves four layers that must all work together. Always implement all four — a partial implementation breaks URL sharing, browser back/forward, and page reset on filter change.

```
Search Schema  →  Filter Component  →  Query Hook  →  Table
(URL shape)       (writes to URL)       (reads URL,    (renders data
                                         calls API)     + pagination)
```

---

## Layer 1 — Search Schema + Query Params Type

Defined in `features/your-feature/schemas/your-feature.schema.ts`. Every field survives an invalid or missing URL param: pagination fields through `.catch(d).default(d)`, optional filters through `.optional().catch(undefined)`. No `fallback()` from `@tanstack/zod-adapter` with Zod 4: it loses the inferred type, and its optional form throws on a missing param (see `react-tanstack-router`).

**Pagination fields have defaults; filter fields are always optional.** When a filter isn't set, its value is `undefined` — it must not reach the API as an empty string.

```ts
import { z } from 'zod'

export const featureSearchSchema = z.object({
  // Pagination — required, always have a value
  page:      z.number().catch(1).default(1),
  page_size: z.number().catch(20).default(20),

  // Filters — optional, undefined when not set
  search: z.string().optional().catch(undefined),
  status: z.enum(['active', 'inactive']).optional().catch(undefined),
})

export type FeatureSearch = z.infer<typeof featureSearchSchema>
```

The query params type passed to the hook and service must match the same optionality — define it explicitly so AI doesn't invent required filter fields:

```ts
// features/your-feature/types/index.ts
export interface FeatureQueryParams {
  page:      number        // always present
  page_size: number        // always present
  search?:   string        // undefined = not filtering
  status?:   string        // undefined = not filtering
}
```

Wire it up in the route file:

```ts
import { zodValidator } from '@tanstack/zod-adapter'
import { featureSearchSchema } from '@/features/your-feature/schemas/your-feature.schema'

export const Route = createFileRoute('/_layout/section/your-feature/')({
  validateSearch: zodValidator(featureSearchSchema),
  beforeLoad: () => ({ breadcrumb: 'breadcrumbs.features' }),
  component: FeaturePage,
})
```

---

## Layer 2 — Filter Component

Uses local state for field values (so the UI feels responsive before submit) and `navigate` to commit filters to the URL. Always reset `page: 1` when applying filters.

```tsx
// features/your-feature/components/FeatureFilter.tsx
import { useState } from 'react'
import { useSearch, useNavigate } from '@tanstack/react-router'

export function FeatureFilter() {
  const { t } = useTranslation()
  const searchParams = useSearch({ from: '/_layout/section/your-feature/' })
  const navigate = useNavigate()

  // Initialize local state from URL (handles page reload and direct link)
  const [search, setSearch] = useState(searchParams.search ?? '')
  const [status, setStatus] = useState(searchParams.status ?? '')

  const handleApply = () => {
    navigate({
      search: (prev) => ({
        ...prev,
        page: 1,                          // always reset page on filter change
        search: search || undefined,      // empty string → undefined (not sent to API)
        status: status || undefined,      // empty string → undefined (not sent to API)
      }),
    })
  }

  const handleReset = () => {
    setSearch('')
    setStatus('')
    navigate({
      search: (prev) => ({
        page_size: prev.page_size,        // preserve page size only
        page: 1,
        // all filter fields omitted → they become undefined in the URL
      }),
    })
  }

  return (
    <Box sx={{ mb: 3, p: 2, bgcolor: 'background.paper', borderRadius: 1 }}>
      <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} alignItems="center">
        <TextField
          size="small"
          label={t('common.search')}
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          onKeyDown={(e) => e.key === 'Enter' && handleApply()}
        />
        <FormControl size="small" sx={{ minWidth: 160 }}>
          <InputLabel>{t('feature.status')}</InputLabel>
          <Select value={status} label={t('feature.status')} onChange={(e) => setStatus(e.target.value)}>
            <MenuItem value=""><em>{t('common.all')}</em></MenuItem>
            {STATUS_OPTIONS.map((opt) => (
              <MenuItem key={opt} value={opt}>{t(`feature.status.${opt}`)}</MenuItem>
            ))}
          </Select>
        </FormControl>
        <Box sx={{ display: 'flex', gap: 1, ml: 'auto' }}>
          <Button variant="contained" startIcon={<FilterListIcon />} onClick={handleApply}>
            {t('common.apply')}
          </Button>
          <Button variant="outlined" startIcon={<ClearIcon />} onClick={handleReset}>
            {t('common.reset')}
          </Button>
        </Box>
      </Stack>
    </Box>
  )
}
```

---

## Layer 3 — Query Hook

Layers 1, 2 and 4 (`validateSearch`, `useSearch`, `useNavigate`) are identical on Start and Vite; only the fetching here changes. The hook reads params from the caller (page component) and fetches. Returns typed domain fields — never return the raw `useQuery` result. See `tanstack-query` for the full hook pattern.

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
    queryFn: () => getFeatures({ data: params }),   // server function, see below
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

The server function strips undefined filter fields before calling the Go API — do not pass empty strings. Authorization, `.validator()` and cache headers follow `start-server-functions`:

```ts
// features/your-feature/server/your-feature.functions.ts
export const getFeatures = createServerFn({ method: 'GET' })
  .validator(featureQuerySchema)   // Zod object with the FeatureQueryParams shape
  .handler(async ({ data, context }) => {
    setResponseHeader('Cache-Control', 'private, no-store')
    const qs = new URLSearchParams({ page: String(data.page), page_size: String(data.page_size) })
    if (data.search) qs.set('search', data.search)
    if (data.status) qs.set('status', data.status)
    try {
      return await apiFor(context.requestId).get<PaginatedResponse<Feature>>(`your-feature?${qs}`)   // bound to the token and request id
    } catch (e) {
      return failApi(e)
    }
  })
```

Axios service version (Vite SPA): `references/react-spa-vite.md`.

---

## Layer 4 — Page Component (wires everything together)

The page reads URL params, passes them to the hook, and owns the `onPageChange` / `onPageSizeChange` handlers.

```tsx
// routes/_layout/section/your-feature/index.tsx

function FeaturePage() {
  const searchParams = Route.useSearch()
  const navigate = Route.useNavigate()

  const { items, pagination, isLoading, isError } = useFeatures({
    page:      searchParams.page,
    page_size: searchParams.page_size,
    search:    searchParams.search,    // undefined if not in URL
    status:    searchParams.status,    // undefined if not in URL
  })

  const handlePageChange = (page: number) => {
    navigate({ search: (prev) => ({ ...prev, page }) })
  }

  const handlePageSizeChange = (page_size: number) => {
    navigate({ search: (prev) => ({ ...prev, page_size, page: 1 }) })
  }

  return (
    <Container maxWidth="xl" sx={{ p: 0 }}>
      {/* page header */}
      <FeatureFilter />
      <FeatureTable
        items={items}
        isLoading={isLoading}
        isError={isError}
        pagination={pagination}
        onPageChange={handlePageChange}
        onPageSizeChange={handlePageSizeChange}
      />
    </Container>
  )
}
```

---

## Key Rules

| Rule | Why |
|---|---|
| `.catch(d).default(d)` on pagination fields, `.optional().catch(undefined)` on filters | Invalid or missing URL params must not crash the page |
| Always reset `page: 1` when applying filters | Stale page index returns empty results |
| Always reset `page: 1` when changing `page_size` | Same reason |
| Filter fields are `optional` — `undefined` when not set | Empty string `''` sent to the API breaks server-side filtering |
| Use `search \|\| undefined` (not `search \|\| ''`) in navigate | Converts empty local state back to `undefined` in URL |
| Server function (Axios service on Vite) conditionally adds filter params | Ensures undefined filters don't appear as `search=&status=` in API requests |
| Local state in filter component, URL on submit | UI feels responsive; URL stays as source of truth |
| `page_size` is preserved on filter reset | User's preferred page size should survive a reset |
| Pass `searchParams` from page to hook, not read URL in hook | Hooks stay testable and reusable across routes |

---

## Reactive / Cascading Filters

When one filter drives another's options, watch the value with `useSelector`:

```tsx
import { useSelector } from '@tanstack/react-form'

const categoryId = useSelector(form.store, (state) => state.values.category_id)
const { items: subCategories } = useSubCategories({ category_id: categoryId })
```

Reset the dependent field when the parent changes:

```tsx
onChange={() => form.setFieldValue('sub_category_id', null)}
```

---

## Related Skills

- `react-tanstack-router` — `createFileRoute`, `validateSearch`, `Route.useSearch()`, `Route.useNavigate()`
- `tanstack-query` — query key factory, hook shape, `APIError` type
- `material-react-table` — `MaterialReactTable` pagination config, `PaginationMeta`, `onPaginationChange`
