# Loading Skeletons

## Available components

All from `src/shared/components/LoadingSkeleton.tsx`, exported via `@/shared/components`.

```tsx
import { TableSkeleton, CardSkeleton, DetailsSkeleton } from '@/shared/components'
```

## When to use each

### TableSkeleton — list/table pages

Shows rows of rectangular skeletons inside a Paper card. Use when the page content is a data table or list.

```tsx
if (isLoading) return <TableSkeleton rows={5} height={60} />

// Props:
// rows?: number    — default 5
// height?: number  — default 60 (px per row)
```

### CardSkeleton — card-based layouts

Shows a large image placeholder + text lines. Use for single cards or grid items.

```tsx
if (isLoading) return <CardSkeleton height={200} />

// Props:
// height?: number  — default 200 (image area height in px)
```

### DetailsSkeleton — detail/show pages

Shows a large header block + 6 field rows (label + value pairs). Use for detail pages that display a single entity.

```tsx
if (isLoading) return <DetailsSkeleton />
```

## Rule: skeletons vs CircularProgress

Use skeletons for **page-level loading** (the entire page or main content area is loading).

Use `CircularProgress` only for **inline / button loading states** (e.g. inside a submit button, or a small indicator next to a field).

```tsx
// Page-level — use skeleton
if (isLoading) return <TableSkeleton />

// Button loading — CircularProgress is fine here
<Button disabled={isLoading} startIcon={isLoading ? <CircularProgress size={20} /> : null}>
  Save
</Button>
```

Showing a full-page spinner (`<CircularProgress>` centered in the layout) while data loads is poor UX — skeletons give the user a sense of what's coming.
