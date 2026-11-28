---
name: material-react-table
description: >-
  How to build data table list views using MaterialReactTable (via the shared DataTable wrapper) for
  features in this React + TypeScript codebase. Use this whenever creating any list page, table view,
  or paginated data display — "build the users list", "add a table for products", "show items with
  pagination", "create a list component", "add filters and a table", "display records in a table".
  Never use a plain HTML <table>, never build a custom table component from scratch, never use
  client-side pagination — always use MaterialReactTable through the DataTable wrapper at
  @/shared/components/DataTable with manualPagination. Also use when asked to add row actions,
  batch selection, custom toolbar, or loading/error states to a table.
---

# Data Tables — MaterialReactTable via DataTable Wrapper

> **This is the MUI implementation of the data-table layer.** It applies only when `frontend-standard` detection resolves the UI library to **MUI**. On **shadcn** projects, use the TanStack-Table + shadcn `<Table>` wrapper documented in `frontend-theme-shadcn` (`references/data-table.md`) instead — same `DataTable` contract (`columns`, `data`, `rowCount`, `page`, `pageSize`, server-side pagination), different rendering.
>
> **MUI majors.** `material-react-table` 3.x declares `@mui/material >=6` as a peer dependency, and 3.2.1 is installed alongside MUI 7.3 and MUI 9.3 in current projects. Resolve the project's MUI major with the Version Router in `frontend-theme-mui` before writing any slot or style props on the table.

The project uses `MaterialReactTable` (from `material-react-table`) through a shared `DataTable`
wrapper that pre-configures server-side pagination, disabled local filtering/sorting, and consistent
MUI styling. Feature list components always use this wrapper — never a plain `<table>`, never
`MaterialReactTable` configured from scratch, never a hand-rolled table component.

Read `references/datatable-setup.md` when you need the full `DataTable` wrapper internals, the
`PaginationMeta` type, or the complete `onPaginationChange` wiring.

MRT ships no Lao locale: the wrapper passes `localization` with the strings MRT renders itself
(rows per page, pagination and sort labels) through `t()`, so the table follows the UI language.

---

## File Location

The list component always lives here:

```
features/your-feature/components/YourFeatureList.tsx
```

Exported from `features/your-feature/components/index.ts` and used by the route file
`src/routes/_layout/section/your-feature/index.tsx`. Never put the table in a route file directly.

For large column sets, extract columns to a hook:
```
features/your-feature/components/YourFeatureColumns.tsx   ← useYourFeatureColumns()
```

---

## What to use — and what not to

```tsx
// ❌ Plain HTML table — never
<table><thead>...</thead><tbody>...</tbody></table>

// ❌ Custom hand-rolled table component — never
export function MyCustomTable({ data }) { return <table>...</table> }

// ❌ MaterialReactTable directly in feature code — don't; use the wrapper
import { MaterialReactTable } from 'material-react-table'
<MaterialReactTable columns={columns} data={data} />

// ✅ DataTable wrapper — always
import { DataTable } from '@/shared/components/DataTable'
<DataTable columns={columns} data={items} rowCount={pagination.total} ... />  // from the feature hook
```

---

## Import

```tsx
import { DataTable } from '@/shared/components/DataTable'
import type { MRT_ColumnDef, MRT_RowSelectionState } from 'material-react-table'
```

---

## Basic Usage

```tsx
// features/your-feature/components/YourFeatureList.tsx
import { DataTable } from '@/shared/components/DataTable'
import type { MRT_ColumnDef } from 'material-react-table'
import { useYourFeatures } from '../hooks'
import type { YourFeature } from '../types'

interface YourFeatureListProps {
  searchParams: YourFeatureFilterParams
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export function YourFeatureList({ searchParams, onPageChange, onPageSizeChange }: YourFeatureListProps) {
  const { t } = useTranslation()
  const { items, pagination, isLoading, isError } = useYourFeatures(searchParams)

  const columns = useMemo<MRT_ColumnDef<YourFeature>[]>(() => [
    {
      accessorKey: 'id',
      header: '#',
      size: 60,
      Cell: ({ row, table }) => {
        const { pageIndex, pageSize } = table.getState().pagination
        return pageIndex * pageSize + row.index + 1
      },
    },
    {
      accessorKey: 'name',
      header: t('yourFeature.name'),
      size: 200,
      Cell: ({ cell }) => <>{cell.getValue() || '-'}</>,
    },
  ], [t])

  return (
    <DataTable
      columns={columns}
      data={items}
      rowCount={pagination.total}
      isLoading={isLoading}
      isError={isError}
      page={searchParams.page}
      pageSize={searchParams.page_size}
      onPageChange={onPageChange}
      onPageSizeChange={onPageSizeChange}
    />
  )
}
```

---

## Column Definitions

Use `accessorKey` for simple field access, `id` + `Cell` for computed or multi-field columns.

```tsx
const columns = useMemo<MRT_ColumnDef<YourFeature>[]>(() => [
  // Sequential row number (server-side safe)
  {
    accessorKey: 'id',
    header: '#',
    size: 60,
    Cell: ({ row, table }) => {
      const { pageIndex, pageSize } = table.getState().pagination
      return pageIndex * pageSize + row.index + 1
    },
  },
  // Nullable field — always show '-' not blank
  {
    accessorKey: 'serial_number',
    header: t('yourFeature.serialNumber'),
    size: 150,
    Cell: ({ cell }) => <>{cell.getValue() || '-'}</>,
  },
  // Nested object
  {
    accessorKey: 'category.name',
    header: t('yourFeature.category'),
    size: 150,
  },
  // Status chip
  {
    accessorKey: 'status',
    header: t('yourFeature.status'),
    size: 120,
    Cell: ({ cell }) => (
      <Chip
        label={cell.getValue<string>()}
        color={cell.getValue() === 'active' ? 'success' : 'default'}
        size="small"
      />
    ),
  },
], [t])
```

### Extract columns for larger tables

When a table has many columns, extract them to a hook in `YourFeatureColumns.tsx`:

```tsx
// features/your-feature/components/YourFeatureColumns.tsx
export function useYourFeatureColumns() {
  const { t } = useTranslation()
  return useMemo<MRT_ColumnDef<YourFeature>[]>(() => [
    // column defs...
  ], [t])
}

// features/your-feature/components/YourFeatureList.tsx
const columns = useYourFeatureColumns()
```

---

## Row Actions Menu

```tsx
<DataTable
  // ...
  enableRowActions
  positionActionsColumn="last"
  getRowId={(row: YourFeature) => String(row.id)}
  renderRowActions={({ row }) => {
    const RowActionMenu = () => {
      const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null)
      const open = Boolean(anchorEl)
      return (
        <>
          <Tooltip title={t('common.actions')} arrow>
            <IconButton size="small" onClick={(e) => setAnchorEl(e.currentTarget)}>
              <MoreVertIcon fontSize="small" />
            </IconButton>
          </Tooltip>
          <Menu anchorEl={anchorEl} open={open} onClose={() => setAnchorEl(null)}
            anchorOrigin={{ vertical: 'bottom', horizontal: 'right' }}
            transformOrigin={{ vertical: 'top', horizontal: 'right' }}
          >
            <MenuItem onClick={() => {
              navigate({ to: '/section/your-feature/$id', params: { id: String(row.original.id) } })
              setAnchorEl(null)
            }}>
              <ListItemIcon><VisibilityIcon fontSize="small" /></ListItemIcon>
              <ListItemText>{t('common.view')}</ListItemText>
            </MenuItem>
            <MenuItem onClick={() => {
              navigate({ to: '/section/your-feature/$id/edit', params: { id: String(row.original.id) } })
              setAnchorEl(null)
            }}>
              <ListItemIcon><EditIcon fontSize="small" /></ListItemIcon>
              <ListItemText>{t('common.edit')}</ListItemText>
            </MenuItem>
          </Menu>
        </>
      )
    }
    return <RowActionMenu />
  }}
/>
```

Define `RowActionMenu` as a component inside `renderRowActions` so you can use hooks (`useState`) inside it.

---

## Row Selection for Batch Operations

```tsx
const { items } = useYourFeatures(searchParams)
const [rowSelection, setRowSelection] = useState<MRT_RowSelectionState>({})

const selectedItems = useMemo(() => {
  const selectedIds = Object.keys(rowSelection).filter((key) => rowSelection[key])
  return items.filter((item) => selectedIds.includes(String(item.id)))
}, [rowSelection, items])

<DataTable
  // ...
  enableRowSelection
  getRowId={(row) => String(row.id)}
  rowSelection={rowSelection}
  onRowSelectionChange={setRowSelection}
  renderTopToolbarCustomActions={() => (
    <Box sx={{ display: 'flex', gap: 1, alignItems: 'center', width: '100%', justifyContent: 'space-between' }}>
      <Box sx={{ display: 'flex', gap: 1 }}>
        {selectedItems.length > 0 && (
          <>
            <Chip label={t('common.selected', { count: selectedItems.length })} color="primary" size="small" />
            <Button variant="contained" size="small" onClick={handleBatchAction}>
              {t('common.batchAction', { count: selectedItems.length })}
            </Button>
          </>
        )}
      </Box>
      <Button variant="outlined" size="small" onClick={handleExport}>
        {t('common.export')}
      </Button>
    </Box>
  )}
/>
```

---

## Disabled Features

The `DataTable` wrapper globally disables these MRT features — do not try to re-enable them:

- `enableColumnActions`, `enableColumnFilters`, `enableSorting`
- `enableDensityToggle`, `enableFullScreenToggle`, `enableHiding`

Filtering and sorting belong in the page-level filter form and URL search params, not in the table.

---

## DataTable Props Reference

| Prop | Type | Default | Purpose |
|---|---|---|---|
| `columns` | `MRT_ColumnDef<T>[]` | required | Column definitions |
| `data` | `T[]` | required | Row data |
| `rowCount` | `number` | `0` | Total rows for server pagination |
| `isLoading` | `boolean` | `false` | Progress bar + skeleton |
| `isError` | `boolean` | `false` | Alert banner |
| `page` | `number` | `1` | Current page (1-indexed) |
| `pageSize` | `number` | `10` | Rows per page |
| `onPageChange` | `(p: number) => void` | — | Page change handler |
| `onPageSizeChange` | `(ps: number) => void` | — | Page size change handler |
| `enableRowActions` | `boolean` | `false` | Show actions column |
| `renderRowActions` | `fn` | — | Action cell renderer |
| `positionActionsColumn` | `'first' \| 'last'` | `'last'` | Actions column position |
| `enableRowSelection` | `boolean \| fn` | `false` | Row checkboxes |
| `getRowId` | `(row: T) => string` | — | Required with row selection |
| `rowSelection` | `Record<string, boolean>` | — | Controlled selection state |
| `onRowSelectionChange` | `fn` | — | Selection change handler |
| `renderTopToolbarCustomActions` | `fn` | — | Custom toolbar (also controls toolbar visibility) |

---

## Pagination

Server-side only (`manualPagination`). Always pass `page` and `pageSize` from URL `searchParams`
and update the URL on change via `navigate` — never local state.

See `references/datatable-setup.md` for the full `onPaginationChange` implementation, `PaginationMeta`
type, and page-level wiring.
