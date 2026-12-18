---
name: react-tanstack-router
description: "How to use TanStack Router for file-based routing on TanStack Start projects (start-standard) and on existing React SPA projects on Vite (react-standard). Use this whenever creating new route files, adding search params validation, using loaders, or navigating programmatically — or when the user says 'add a new page/route', 'read this param from the URL', 'redirect after this action', 'add a breadcrumb', or 'protect this route', even without naming TanStack Router. Covers createFileRoute, validateSearch with Zod, beforeLoad, loader prefetch, useSearch, useParams, useNavigate, and Link. Not for Next.js — on a Next.js App Router project (nextjs-standard) routing is file-based via the app/ directory instead; don't use this skill there, and use nextjs-nuqs for URL search-param state."
---

# Routing with TanStack Router

- **TanStack Start:** read this file and `references/start.md` (setup through `getRouter()`, loaders that run on both sides, auth through a server function).
- **React SPA (Vite, existing projects):** read this file; setup is in `react-standard`.
- **Next.js:** do not use this skill (`nextjs-standard`, `nextjs-nuqs`).

## Core Invariants (always enforced — never violate)

- Never manually edit `routeTree.gen.ts` — it is auto-generated; commit it, don't hand-edit it.
- **Routes are global** — all route files live in `src/routes/`. Never create route files inside feature folders.
- **Search schemas never inline in route files** — always import them from `features/[feature]/schemas/[feature].schema.ts`.
- Inside a route component, always use `Route.useSearch()`, `Route.useNavigate()`, and `Route.useParams()` — never the bare hooks without `from`.
- Every `beforeLoad` on a layout route must return `{ breadcrumb: '...' }` (except redirect-only routes that only `throw redirect`).
- **Use Mixed Flat and Directory Routes** — top-level layout files are flat (e.g. `_layout.tsx`), their children use directory structure (e.g. `_layout/your-section/your-feature/index.tsx`). Never use pure dot-notation flat routes for all files. See [TanStack Router docs](https://tanstack.com/router/latest/docs/routing/file-based-routing).

## References

Read the relevant file when you need it:
- `references/start.md` — what differs on TanStack Start: `getRouter()`, root route, isomorphic loaders, auth with a server function, server-side search validation
- `references/navigation-blocking.md` — `useBlocker`, custom dialog with `withResolver`, `Block` component, options table
- `references/authenticated-routes.md` — auth enforced in `beforeLoad` with `redirect`, one pathless `_layout` route guarding every child, router context setup

---

## Route File Naming — Mixed Flat and Directory Routes

This project uses [Mixed Flat and Directory Routes](https://tanstack.com/router/latest/docs/routing/file-based-routing): top-level layout files are flat; everything underneath uses directory structure.

```
src/routes/
├── __root.tsx             # flat — app root
├── _layout.tsx            # flat — pathless layout (no URL segment)
└── _layout/               # directory — children of _layout.tsx
    └── your-section/
        └── your-feature/
            ├── index.tsx          # /your-section/your-feature/
            ├── create.tsx         # /your-section/your-feature/create
            └── $featureId/
                ├── index.tsx      # /your-section/your-feature/$featureId
                └── edit.tsx       # /your-section/your-feature/$featureId/edit
```

- `_` prefix = pathless layout (no URL segment added to the path)
- `$param` = dynamic segment
- Top-level files (`__root.tsx`, `_layout.tsx`) are flat; all feature routes live inside `_layout/` as directories
- **Never** use pure dot-notation for all routes (e.g. `_layout.your-section.your-feature.index.tsx`)

---

## Search Schema Pattern

Search schemas belong in the feature's schema file — **never inline in a route file**.

```ts
// features/your-feature/schemas/your-feature.schema.ts
import { z } from 'zod'

export const yourFeatureSearchSchema = z.object({
  page: z.number().catch(1).default(1),
  page_size: z.number().catch(20).default(20),
  search: z.string().optional().catch(undefined),
  status: z.string().optional().catch(undefined),
  sort_by: z.string().optional().catch(undefined),
  sort_order: z.string().optional().catch(undefined),
})

export type YourFeatureSearch = z.infer<typeof yourFeatureSearchSchema>
```

Fields with a default use `z.number().catch(d).default(d)` (`.catch` handles an invalid param, `.default` a missing one); optional filters use `.optional().catch(undefined)`. Do not use `fallback()` from `@tanstack/zod-adapter` with Zod 4: it works at run time but breaks the inferred type (the object infers as `{[x: string]: any}`), and `fallback(x.optional(), undefined)` throws on a missing param. `zodValidator` from the same adapter works with Zod 4 although its peer range says `zod ^3`; that install warning is not a version gap.

Wire up in the route file by importing and passing directly:

```ts
import { zodValidator } from '@tanstack/zod-adapter'
import { yourFeatureSearchSchema } from '@/features/your-feature/schemas/your-feature.schema'

validateSearch: zodValidator(yourFeatureSearchSchema)
```

---

## Creating Route Files

### List Page

```tsx
// src/routes/_layout/your-section/your-feature/index.tsx
import { createFileRoute } from '@tanstack/react-router'
import { zodValidator } from '@tanstack/zod-adapter'
import { yourFeatureSearchSchema } from '@/features/your-feature/schemas/your-feature.schema'
import { FeaturePage } from './-feature-page'

export const Route = createFileRoute('/_layout/your-section/your-feature/')({
  validateSearch: zodValidator(yourFeatureSearchSchema),
  beforeLoad: () => ({ breadcrumb: 'breadcrumbs.features' }),
  component: FeaturePage,
})

// src/routes/_layout/your-section/your-feature/-feature-page.tsx
// The route file exports only `Route` (react-refresh lint rule); the page component lives in a
// sibling file named `-<name>-page.tsx`, which TanStack skips when generating routes.
export function FeaturePage() {
  const { t } = useTranslation()
  const searchParams = Route.useSearch()
  const navigate = Route.useNavigate()

  const handlePageChange = (page: number) => {
    navigate({ search: (prev) => ({ ...prev, page }) })
  }

  const handlePageSizeChange = (pageSize: number) => {
    navigate({ search: (prev) => ({ ...prev, page: 1, page_size: pageSize }) })
  }

  return (
    <>
      {/* header, filters, list — page-container conventions live in frontend-theme-mui, not here */}
    </>
  )
}
```

### Create Page

```tsx
// src/routes/_layout/your-section/your-feature/create.tsx
import { createFileRoute } from '@tanstack/react-router'
import { FeatureForm } from '@/features/your-feature/components/FeatureForm'

export const Route = createFileRoute('/_layout/your-section/your-feature/create')({
  beforeLoad: () => ({ breadcrumb: 'breadcrumbs.createFeature' }),
  component: FeatureCreatePage,
})

function FeatureCreatePage() {
  return <FeatureForm />
}
```

### Detail Page (with loader prefetch)

```tsx
// src/routes/_layout/your-section/your-feature/$featureId/index.tsx
import { createFileRoute } from '@tanstack/react-router'
import { FeatureDetail } from '@/features/your-feature/components/FeatureDetail'
import { YOUR_FEATURE_QUERY_KEYS } from '@/features/your-feature/constants/query-keys'
import { yourFeatureService } from '@/features/your-feature/services/your-feature.service'

export const Route = createFileRoute('/_layout/your-section/your-feature/$featureId/')({
  beforeLoad: () => ({ breadcrumb: 'breadcrumbs.featureDetail' }),
  loader: async ({ params, context }) => {
    const id = Number(params.featureId)
    await context.queryClient.ensureQueryData({
      queryKey: YOUR_FEATURE_QUERY_KEYS.DETAIL(id),
      queryFn: ({ signal }) => yourFeatureService.getById(id, signal),
    })
  },
  component: FeatureDetailPage,
})

function FeatureDetailPage() {
  const { featureId } = Route.useParams()
  return <FeatureDetail featureId={Number(featureId)} />
}
```

### Edit Page

```tsx
// src/routes/_layout/your-section/your-feature/$featureId/edit.tsx
import { createFileRoute } from '@tanstack/react-router'
import { FeatureEditForm } from '@/features/your-feature/components/FeatureEditForm'
import { YOUR_FEATURE_QUERY_KEYS } from '@/features/your-feature/constants/query-keys'
import { yourFeatureService } from '@/features/your-feature/services/your-feature.service'

export const Route = createFileRoute('/_layout/your-section/your-feature/$featureId/edit')({
  beforeLoad: () => ({ breadcrumb: 'breadcrumbs.editFeature' }),
  loader: async ({ params, context }) => {
    const id = Number(params.featureId)
    await context.queryClient.ensureQueryData({
      queryKey: YOUR_FEATURE_QUERY_KEYS.DETAIL(id),
      queryFn: ({ signal }) => yourFeatureService.getById(id, signal),
    })
  },
  component: FeatureEditPage,
})

function FeatureEditPage() {
  const { featureId } = Route.useParams()
  return <FeatureEditForm featureId={Number(featureId)} />
}
```

---

## Navigation Hooks

### Inside a route file — always use `Route.*` variants

```tsx
// search params
const searchParams = Route.useSearch()

// navigate
const navigate = Route.useNavigate()
navigate({ search: (prev) => ({ ...prev, page: newPage }) })
navigate({ to: '/section/feature/$featureId', params: { featureId: String(id) } })
navigate({ to: '/section/feature' })

// params
const { featureId } = Route.useParams()
```

Never use bare `useNavigate()`, `useSearch({ from })`, or `useParams({ from })` inside the route component function — those are for feature components outside the route file.

### Navigating TO a route with `validateSearch`

When the **destination** route has `validateSearch`, TypeScript requires you to provide all search fields that don't have defaults. Supply them explicitly:

```tsx
// ❌ — TypeScript error: 'search' is missing
navigate({ to: '/products' })

// ✅ — provide the full search object
const PRODUCTS_SEARCH = { search: '', category: '', page: 1, pageSize: 20 } as const
navigate({ to: '/products', search: PRODUCTS_SEARCH })
```

> Define `PRODUCTS_SEARCH` as a module-level constant so every navigation to that route uses the same defaults.

### Updating search within the same route

The `search: (prev) => ...` functional updater works **only** when staying on the same route (no `to`). If you include `to`, you must provide the full search object:

```tsx
// ✅ same route — functional updater is fine
navigate({ search: (prev) => ({ ...prev, page: newPage }) })

// ✅ cross-route — must be explicit
navigate({ to: '/products', search: { search: '', category: '', page: 1, pageSize: 20 } })

// ❌ combining to + functional updater causes a type error
navigate({ to: '/products', search: (prev) => ({ ...prev, page: 1 }) })
```

### Inside feature components (outside route file)

```tsx
// strict mode — preferred for single-route components
const searchParams = useSearch({ from: '/_layout/section/feature/' })
const { featureId } = useParams({ from: '/_layout/section/feature/$featureId/' })

// non-strict — use only when a component renders under multiple routes
const searchParams = useSearch({ strict: false })

// select — re-renders only when selection changes
const page = useSearch({ from: '/_layout/section/feature/', select: (s) => s.page })
```

### Link

```tsx
<Link to="/section/feature/create">Create</Link>
<Link to="/section/feature/$featureId" params={{ featureId: '123' }}>View</Link>
```

To render a themed component (e.g. a Button) as a link, see `frontend-theme-mui` — whether a component's `component` prop stays polymorphic is UI-library- and version-specific, not a routing concern.

---

## RouterContext (available in beforeLoad and loader)

`context` is typed as `RouterContext` — two fields available in every route:

```ts
interface RouterContext {
  auth: { isAuthenticated: boolean; user: User | null }
  queryClient: QueryClient
}
```

```ts
// auth guard in beforeLoad
beforeLoad: ({ context }) => {
  if (!context.auth.isAuthenticated) throw redirect({ to: '/login' })
  return { breadcrumb: 'breadcrumbs.feature' }
}

// prefetch in loader
loader: async ({ params, context }) => {
  await context.queryClient.ensureQueryData({ ... })
}
```

Router setup and `RouterContext` implementation live in `src/core/router/` — see `react-standard` for the full config. This `auth` field is the React SPA pattern; on Start the router is built by `getRouter()` and the session cookie is httpOnly, so the guard asks a server function instead (`references/start.md`).
