# Data Table — TanStack Table + shadcn `<Table>`

This is the shadcn counterpart of the `material-react-table` skill. shadcn has **no `MaterialReactTable`**; the pattern is **`@tanstack/react-table`** (headless) rendered through shadcn's `<Table>` primitives, wrapped in a shared `DataTable` with **server-side (manual) pagination**.

The `DataTable` contract matches the MUI project exactly (`columns`, `data`, `rowCount`, `page`, `pageSize`, `onPageChange`, `onPageSizeChange`) so feature list components are portable.

## Install

```
bun add @tanstack/react-table
bunx shadcn@latest add table button
```

## Shared wrapper — `@/shared/components/DataTable`

```tsx
// src/shared/components/DataTable/DataTable.tsx
import {
  type ColumnDef, flexRender, getCoreRowModel, useReactTable,
} from '@tanstack/react-table'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

export interface DataTableProps<T> {
  columns: ColumnDef<T, unknown>[]
  data: T[]
  rowCount: number
  isLoading?: boolean
  isError?: boolean
  page: number            // 1-indexed
  pageSize: number
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export function DataTable<T>({
  columns, data, rowCount, isLoading, isError, page, pageSize, onPageChange, onPageSizeChange,
}: DataTableProps<T>) {
  const table = useReactTable({
    data, columns,
    getCoreRowModel: getCoreRowModel(),
    manualPagination: true,                 // server-side — never client pagination
    rowCount,
    state: { pagination: { pageIndex: page - 1, pageSize } },
  })
  const pageCount = Math.max(1, Math.ceil(rowCount / pageSize))

  return (
    <div className="rounded-md border">
      <Table>
        <TableHeader>
          {table.getHeaderGroups().map((hg) => (
            <TableRow key={hg.id}>
              {hg.headers.map((h) => (
                <TableHead key={h.id} style={{ width: h.getSize() }}>
                  {flexRender(h.column.columnDef.header, h.getContext())}
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody>
          {isLoading ? (
            Array.from({ length: pageSize }).map((_, i) => (
              <TableRow key={i}>
                {columns.map((_, j) => <TableCell key={j}><Skeleton className="h-5 w-full" /></TableCell>)}
              </TableRow>
            ))
          ) : isError ? (
            <TableRow><TableCell colSpan={columns.length} className="h-24 text-center text-destructive">Failed to load</TableCell></TableRow>
          ) : data.length === 0 ? (
            <TableRow><TableCell colSpan={columns.length} className="h-24 text-center text-muted-foreground">No results</TableCell></TableRow>
          ) : (
            table.getRowModel().rows.map((row) => (
              <TableRow key={row.id}>
                {row.getVisibleCells().map((cell) => (
                  <TableCell key={cell.id}>{flexRender(cell.column.columnDef.cell, cell.getContext())}</TableCell>
                ))}
              </TableRow>
            ))
          )}
        </TableBody>
      </Table>

      <div className="flex items-center justify-between border-t px-4 py-2 text-sm text-muted-foreground">
        <span>Total: {rowCount}</span>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onPageChange(page - 1)}>Prev</Button>
          <span>{page} / {pageCount}</span>
          <Button variant="outline" size="sm" disabled={page >= pageCount} onClick={() => onPageChange(page + 1)}>Next</Button>
        </div>
      </div>
    </div>
  )
}
```

> For a fuller pager (page-size select, first/last), compose shadcn's `<Select>` and more `<Button>`s — keep `onPageChange`/`onPageSizeChange` as the only outward API.

## Feature list component

Same shape as the MUI project — only the column-def type (`ColumnDef` from TanStack Table) and cell rendering differ:

```tsx
// features/your-feature/components/YourFeatureList.tsx
import { useMemo } from 'react'
import type { ColumnDef } from '@tanstack/react-table'
import { DataTable } from '@/shared/components/DataTable'
import { Badge } from '@/components/ui/badge'
import { useYourFeatures } from '../hooks'
import type { YourFeature } from '../types'

interface Props {
  searchParams: YourFeatureFilterParams
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export function YourFeatureList({ searchParams, onPageChange, onPageSizeChange }: Props) {
  const { t } = useTranslation()
  const { items, pagination, isLoading, isError } = useYourFeatures(searchParams)

  const columns = useMemo<ColumnDef<YourFeature>[]>(() => [
    {
      id: 'index', header: '#', size: 60,
      cell: ({ row, table }) => {
        const { pageIndex, pageSize } = table.getState().pagination
        return pageIndex * pageSize + row.index + 1
      },
    },
    { accessorKey: 'name', header: t('yourFeature.name'), size: 200,
      cell: ({ getValue }) => getValue() || '-' },
    { accessorKey: 'status', header: t('yourFeature.status'), size: 120,
      cell: ({ getValue }) => (
        <Badge variant={getValue() === 'active' ? 'default' : 'secondary'}>{String(getValue())}</Badge>
      ) },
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

## Rules

- **Never** a plain `<table>` and **never** client-side pagination — always the `DataTable` wrapper with `manualPagination`.
- Filtering & sorting live in the page-level filter form + URL search params (see `frontend-filter-pattern`), not in the table.
- Page/pageSize come from URL `searchParams` and update the URL on change — never local state.
- **Row actions:** render a `<DropdownMenu>` in a trailing column's `cell`. **Row selection:** add a checkbox column using TanStack Table's `enableRowSelection` + a `@/components/ui/checkbox` in the header/cell.
