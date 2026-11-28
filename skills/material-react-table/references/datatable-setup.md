# DataTable Wrapper — Implementation Reference

> **How to read this file:** This documents the internals of the shared `DataTable` wrapper at
> `@/shared/components/DataTable`. Feature code calls `<DataTable .../>` with simple props — it
> does NOT import or configure `MaterialReactTable` directly. Read this when you need to understand
> how `onPaginationChange` works internally, the `PaginationMeta` type, or page-level route wiring.

---

## PaginationMeta Type

The API always returns this shape for paginated list responses:

```ts
export interface PaginationMeta {
  total: number      // total records across all pages
  page: number       // current page (1-indexed)
  pageSize: number   // records per page
  totalPages: number
}
```

The hook returns a default pagination fallback when data is undefined:

```ts
pagination: data?.pagination || {
  total: 0,
  page: 1,
  pageSize: 20,
  totalPages: 0,
}
```

---

## Component Props Pattern

```ts
interface FeatureTableProps {
  items: Feature[]
  isLoading: boolean
  pagination: PaginationMeta
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}
```

---

## DataTable Wrapper — Internal Implementation

This is the full config inside `@/shared/components/DataTable`. Feature code never writes this —
it's already built. Reproduced here so you understand what props map to which MRT options.

```tsx
import { MaterialReactTable, type MRT_ColumnDef } from 'material-react-table'

export function FeatureTable({
  items,
  isLoading,
  pagination,
  onPageChange,
  onPageSizeChange,
}: FeatureTableProps) {
  const { t } = useTranslation()

  const columns = useMemo<MRT_ColumnDef<Feature>[]>(() => [
    // column definitions...
  ], [t])

  return (
    <MaterialReactTable
      columns={columns}
      data={items}

      // Server-side pagination
      manualPagination
      rowCount={pagination.total}
      paginationDisplayMode="pages"
      autoResetPageIndex={false}

      // Sync MRT state from API (MRT is 0-indexed, API is 1-indexed)
      state={{
        isLoading,
        showSkeletons: isLoading,
        pagination: {
          pageIndex: pagination.page - 1,
          pageSize: pagination.pageSize,
        },
      }}

      // Convert MRT 0-indexed back to 1-indexed for API
      onPaginationChange={(updater) => {
        if (typeof updater === 'function') {
          const next = updater({
            pageIndex: pagination.page - 1,
            pageSize: pagination.pageSize,
          })
          if (next.pageIndex !== pagination.page - 1) {
            onPageChange(next.pageIndex + 1)
          }
          if (next.pageSize !== pagination.pageSize) {
            onPageSizeChange(next.pageSize)
          }
        }
      }}

      // Standard disabled features
      enableColumnFilters={false}
      enableGlobalFilter={false}
      enableSorting={false}
      enableColumnActions={false}
      enableDensityToggle={false}
      enableFullScreenToggle={false}
      enableHiding={false}

      // Layout
      layoutMode="grid"
      enableColumnResizing
      columnResizeMode="onChange"

      // MUI styling
      muiTableContainerProps={{ sx: { maxWidth: '100%' } }}
      muiTablePaperProps={{ sx: { width: '100%' } }}
      muiPaginationProps={{
        showRowsPerPage: true,
        shape: 'rounded',
        siblingCount: 1,
        boundaryCount: 1,
      }}
      muiSkeletonProps={{ animation: 'wave', height: 28 }}
      muiLinearProgressProps={{ color: 'primary' }}
    />
  )
}
```

---

## Page-Level Wiring (in the page component)

```tsx
const searchParams = Route.useSearch()
const navigate = Route.useNavigate()

const { items, pagination, isLoading } = useFeatures({
  page: searchParams.page,
  pageSize: searchParams.page_size,
})

const handlePageChange = (page: number) => {
  navigate({ search: (prev) => ({ ...prev, page }) })
}

const handlePageSizeChange = (pageSize: number) => {
  navigate({ search: (prev) => ({ ...prev, page_size: pageSize, page: 1 }) })
}
```

---

## Key Points

| Concern | Rule |
|---|---|
| Page indexing | API is 1-indexed, MRT is 0-indexed — always convert: `pageIndex = page - 1` |
| `rowCount` | Must be `pagination.total` (total across all pages, not current page count) |
| `autoResetPageIndex` | Set `false` — prevents MRT resetting to page 0 on data refetch |
| `manualPagination` | Required — disables MRT's built-in client-side pagination |
| Sorting/filtering | Always disabled — handled via URL search params and API query params |
| Page size reset | Always reset `page` to `1` when `pageSize` changes |
