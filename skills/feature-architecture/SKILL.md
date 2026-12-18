---
name: feature-architecture
description: "Feature folder structure and architecture for React + TypeScript admin apps (TanStack Start, Vite SPA, Next.js). Use this FIRST when creating any new feature, module, domain, or section — before writing a single file. Also use when asked 'how do I organize X', 'where does this file go', 'how does a feature connect to routes', 'what files do I need', 'scaffold a feature', or 'add a new module'. Covers the canonical folder layout (components, hooks, server, types, schemas, constants), what goes where, build order, how all layers connect, index export conventions, and which specialist skills to read for each layer."
---

# Feature Architecture — Coordination Hub

- **TanStack Start:** read this file.
- **React SPA (Vite, existing projects):** read this file AND `references/react-spa-vite.md` before writing code.
- **Next.js:** follow the Next.js notes in this file; the Next.js service object (`ky`) is described in `references/react-spa-vite.md`.

Read this skill first when creating any new feature: canonical structure, build order, and the specialist skill for each layer.

## Prerequisite

First run **`frontend-standard`** stack detection to learn which **framework** skill (`start-standard`, `nextjs-standard`, `react-standard` for a Vite SPA) and which **theme** skill (`frontend-theme-mui` or `frontend-theme-shadcn`) this project uses. Read the matched framework skill before implementing anything: it defines project-wide rules (naming, import paths, error handling). UI-library rules (layout, styling, component defaults) live in the matched theme skill.

> This folder structure and build order are **framework- and UI-neutral** — they apply identically to Start/Vite/Next.js and MUI/shadcn. Only the concrete component tags and route files differ, and those resolve through the matched theme/framework skill.

---

## Skill Navigator

When implementing a specific layer, read the corresponding skill. Do not guess the pattern — read the skill.

| Layer | What you're doing | Skill to read |
|---|---|---|
| Types & constants | Interfaces, endpoints, query keys | (this file) |
| Server functions / service | Start: `createServerFn`; else API calls | `start-server-functions`; Vite: `references/react-spa-vite.md`; Next.js: `nextjs-server-actions` → `references/action-client.md` |
| Hooks / data layer (reads) | useQuery wrappers → `tanstack-query` (Start without Query: loaders); Next.js native: `nextjs-standard` | see note |
| Actions / data layer (writes) | Start: `start-server-functions`. Vite: `useMutation` → `tanstack-query`. Next.js: `nextjs-server-actions` | see note |
| Search schema | URL param validation (Zod + fallback) | `react-tanstack-router` |
| Form schema | Form validation (Zod factory + t) | `frontend-i18n` |
| Route files | route + params/search validation | `react-tanstack-router` (Start, Vite) / `nextjs-standard` (Next.js App Router) |
| Form component | useAppForm, fields, submit | `tanstack-form` |
| Filter component | filter accordion + URL wiring | `frontend-filter-pattern` |
| Shared client state | a store several components share (not server data, not in the URL) | `zustand-store` |
| List / table | data table with server pagination | matched theme skill — `material-react-table` (MUI) / shadcn table (`frontend-theme-shadcn`) |
| i18n keys | Translation keys, error messages | `frontend-i18n` |

---

## Core Invariants (always enforced)

- **Route files NEVER go inside `features/`** — they live exclusively in `src/routes/`.
- **Nothing in `core/` may import from `features/`** (a type a feature and `core/` share lives in `core/`); route files may import from both.
- Feature folders contain only: `components/`, `hooks/`, `server/` (Start) or `services/`, `schemas/`, `types/`, `constants/`, `utils/`, `index.ts` — plus `stores/` only for shared client state (`zustand-store`) and `actions/` on Next.js projects (Server Actions; see `nextjs-server-actions`).
- **Start:** data layer = `server/<feature>.functions.ts` (`createServerFn`) + `<feature>.server.ts` (server-only helpers), called by loaders, hooks (`queryFn`) or `useServerFn`.
- Nothing in `features/` may import from `src/routes/`.
- Search schemas live in `features/[feature]/schemas/` — never inlined in route files.
- A barrel (`index.ts`) exists only once a file outside its folder imports from it; until then, import the file directly. A barrel nothing imports is unused code: the lean review deletes it, and a dry run built two barrels that were deleted the same day.
- A route file exports only its route (`createFileRoute`); the page component, a context and its hook each live in their own file. The `react-refresh/only-export-components` lint rule enforces this, so a plan lists those files with the route. The page component file is `-<name>-page.tsx` next to the route (TanStack skips files that start with `-`); `_layout.tsx` gets `-layout-page.tsx` the same way, and only `__root.tsx` uses an inline component.

---

## Project Top-Level Structure

```
src/
├── assets/          # Static assets, locale JSON files
├── core/            # App-level infrastructure (server API client, i18n, theme, providers; Vite HTTP client: references/react-spa-vite.md)
├── features/        # Business logic, UI components, hooks, services — one folder per domain
├── routes/          # ALL route files — file-based routing only, never inside features/
└── shared/          # Cross-feature shared components, hooks, types, utils
```

---

## Where test files go

| Test | File |
|---|---|
| Unit or component test of `foo.ts` / `FooBar.tsx` | `foo.test.ts` / `FooBar.test.tsx` in the **same folder** as the file it tests |
| End-to-end (Playwright) | `<repo>/e2e/<flow>.spec.ts`, outside `src/` |
| API mocks (msw) | `src/mocks/`; their tests sit next to them like any other file |
| Fixtures used by one test | next to that test (`foo.fixture.ts`) |

- `.test.` is for unit tests and `.spec.` is for e2e. The runner keeps them apart by folder: Vitest or `bun test` only reads `src/`, Playwright only reads `e2e/`.
- No `__tests__/` or `tests/` folders, inside or outside `features/`. Feature folders keep the folders listed above, and each test file sits next to the file it tests.

---

## Canonical Feature Folder Layout

On **Next.js** projects, add one more folder alongside these — `actions/`, holding the feature's Server Actions (`create-your-feature.action.ts`, …). It replaces the mutation hooks in `hooks/`. See `nextjs-server-actions`.

```
features/
└── your-feature/
    ├── components/
    │   ├── YourFeatureList.tsx        # Data table component
    │   ├── YourFeatureDetail.tsx      # Detail view
    │   ├── YourFeatureForm.tsx        # Create/Update form
    │   ├── YourFeatureFilters.tsx     # Filter accordion
    │   ├── YourFeatureFormSections/   # Form sub-sections (optional, for large forms)
    │   │   ├── BasicInfoSection.tsx
    │   │   └── index.ts
    │   └── index.ts                   # Re-exports public components (only once imported from outside)
    ├── constants/
    │   └── your-feature.constants.ts  # Endpoints, query keys, option lists
    ├── hooks/
    │   ├── useYourFeatures.ts         # List query
    │   ├── useYourFeature.ts          # Single item query
    │   ├── useCreateYourFeature.ts    # Create mutation
    │   ├── useUpdateYourFeature.ts    # Update mutation
    │   ├── useDeleteYourFeature.ts    # Delete mutation
    │   └── index.ts                   # Re-exports hooks (only once imported from outside)
    ├── schemas/
    │   └── your-feature.schema.ts     # Zod schemas (search + form) — imported by route files
    ├── server/                        # Start (Vite/Next.js: services/)
    │   ├── your-feature.functions.ts  # createServerFn wrappers
    │   └── your-feature.server.ts     # server-only helpers
    ├── stores/                        # Zustand store (optional) — see zustand-store
    │   └── your-feature.store.ts
    ├── types/
    │   └── index.ts                   # All TypeScript types/interfaces
    ├── utils/                         # Pure utility functions (optional)
    │   └── index.ts
    └── index.ts                       # Public API of the feature (only once another feature or route imports it)
```

---

## Build Order for a New Feature

Build files in this dependency order — each layer depends on the ones above it:

1. **`types/index.ts`** — interfaces first; everything else imports from here
2. **`constants/your-feature.constants.ts`** — endpoints + query key factory
3. **`server/your-feature.functions.ts`** (+ `.server.ts`) — imports types + constants → read **`start-server-functions`** *(Vite/Next.js: `services/`)*
4. **`hooks/`** — imports service + constants → read **`tanstack-query`**
   *(Next.js: `actions/` instead of mutation hooks — imports service + schema → read **`nextjs-server-actions`**)*
5. **`schemas/your-feature.schema.ts`** — search schema + form schema factory → read **`react-tanstack-router`** (search) and **`frontend-i18n`** (form factory)
6. **`components/`** — imports hooks + schemas → read **`tanstack-form`**, **`frontend-filter-pattern`**, **`material-react-table`**
7. **`src/routes/`** — imports schemas + components → read **`react-tanstack-router`**

---

## Layer Connection: How Everything Flows

```
URL params (browser address bar)
   ↓  validateSearch(yourFeatureSearchSchema)
Route file  (src/routes/_layout/section/your-feature/index.tsx)
   ↓  passes searchParams as props or reads via Route.useSearch()
List component  (components/YourFeatureList.tsx)
   ↓  passes params to query hook
useYourFeatures(params)
   ↓  queryFn calls the server function (a loader can call it too)
getYourFeatures({ data: params })       # server/your-feature.functions.ts
   ↓  handler → apiFor → transport (core/api) → Go API
API response
```

Filter changes write back to URL via `navigate({ search: (prev) => ({ ...prev, page: 1, status }) })`. The URL is the single source of truth for filter and pagination state — never local component state for values that should survive a page refresh or be shareable via URL.

---

## What Goes Where

### `types/index.ts`
All TypeScript types for the feature — API response shapes, filter params, form data types.

```ts
export interface YourFeature {
  id: number
  name: string | null
}

export interface YourFeaturesResponse {
  items: YourFeature[]
  total: number
}

export interface YourFeatureFilterParams {
  page?: number
  page_size?: number
  search?: string
}
```

### `constants/your-feature.constants.ts`
Three things: API endpoint strings, TanStack Query key factory, and option arrays. Endpoint block (Vite/Next.js): `references/react-spa-vite.md`; on Start the paths live in `server/`.

```ts
export const YOUR_FEATURE_QUERY_KEYS = {
  all: ['your-features'] as const,
  lists: () => [...YOUR_FEATURE_QUERY_KEYS.all, 'list'] as const,
  list: (params: YourFeatureFilterParams) => [...YOUR_FEATURE_QUERY_KEYS.lists(), params] as const,
  details: () => [...YOUR_FEATURE_QUERY_KEYS.all, 'detail'] as const,
  detail: (id: number) => [...YOUR_FEATURE_QUERY_KEYS.details(), id] as const,
}

export const STATUS_OPTIONS = [
  { value: 'active', label: 'yourFeature.statusOptions.active' },
  { value: 'inactive', label: 'yourFeature.statusOptions.inactive' },
] as const
```

### `server/your-feature.functions.ts` (Start)
`createServerFn` wrappers (`.middleware`, `.validator`), called as `getYourFeatures({ data: params })`: `start-server-functions`. Axios/`ky` service objects (Vite, Next.js): `references/react-spa-vite.md`.

### `hooks/` — one file per operation

Thin wrappers around TanStack Query. Read **`tanstack-query`** for the full patterns: list query, single-item query, create/update/delete mutations, and cache invalidation strategy.

### `schemas/your-feature.schema.ts`
Two schema types in one file:

- **Search schema** — for URL params, imported by route file's `validateSearch`. Fields with a default use `.catch(d).default(d)`; optional fields use `.optional().catch(undefined)`. No `fallback()` from `@tanstack/zod-adapter` with Zod 4: it loses the inferred type, and its optional form throws on a missing param (see `react-tanstack-router`).
- **Form schema** — factory function accepting `t: TFunction` for translated validation messages.

```ts
import { z } from 'zod'
import type { TFunction } from 'i18next'

// Search schema — for route validateSearch
export const yourFeatureSearchSchema = z.object({
  page: z.number().catch(1).default(1),
  page_size: z.number().catch(20).default(20),
  search: z.string().optional().catch(undefined),
})
export type YourFeatureSearch = z.infer<typeof yourFeatureSearchSchema>

// Form schema — factory because it needs translated error messages at runtime
export const getYourFeatureSchema = (t: TFunction) => z.object({
  name: z.string().min(1, t('validation.required')),
})
export type YourFeatureFormData = z.infer<ReturnType<typeof getYourFeatureSchema>>
```

> The `t: TFunction` parameter type is **i18next-specific (Vite)**. On Next.js the library is `next-intl`, so type the parameter structurally — `type Translator = (key: string, values?: Record<string, unknown>) => string` — and call the factory with `useTranslations()` in the form and `await getTranslations()` in the Server Action. Same factory, two callers. See `frontend-i18n`.

→ See **`frontend-i18n`** for available `validation.*` keys and the factory pattern.
→ See **`react-tanstack-router`** for wiring the search schema into a route file.

### `components/index.ts`
Named re-exports only — keeps route file imports clean. Create it only when a file outside `components/` imports from it; a route file that needs one component imports the component file directly.

```ts
export { YourFeatureList } from './YourFeatureList'
export { YourFeatureDetail } from './YourFeatureDetail'
export { YourFeatureFilters } from './YourFeatureFilters'
```

### `index.ts` (feature root)
Public API barrel — route files import from here or from specific sub-paths. Create it only when a route or another feature imports from the feature root.

```ts
export * from './components'
export * from './hooks'
export * from './types'
```

---

## Route Files — Where They Live

Route files are **not part of the feature folder**. They live in `src/routes/` following URL structure:

```
src/routes/
└── _layout/
    └── your-section/
        └── your-feature/
            ├── index.tsx          # list page
            ├── create.tsx         # create page
            └── $featureId/
                ├── index.tsx      # detail page
                └── edit.tsx       # edit page
```

Route files are thin — they only wire URL params/search to feature components. Read **`react-tanstack-router`** for the full patterns: `createFileRoute`, `validateSearch`, loader prefetch, breadcrumbs, and navigation.

---

## Form Sections Pattern (for complex forms)

Split large forms into section components under `YourFeatureFormSections/`. Each section receives a typed `form` prop via `withForm` — never `form: any`. Read **`tanstack-form`** for the `withForm` / `withFieldGroup` composition pattern.

```tsx
interface BasicInfoSectionProps {
  form: YourFeatureFormApi
}

export function BasicInfoSection({ form }: BasicInfoSectionProps) {
  return (
    <FormSectionCard title="Basic Info">
      <form.AppField name="name">
        {(field) => <field.TextField label={t('feature.name')} />}
      </form.AppField>
    </FormSectionCard>
  )
}
```

Define `YourFeatureFormApi` in the schema file:
```ts
export interface YourFeatureFormApi extends AppFormApi<YourFeatureFormData> {}
```

---

## Full CRUD Feature Checklist

Use this to verify nothing is missing when building a complete feature:

**Feature folder**
- [ ] `types/index.ts` — resource interface, response type, filter params, create/update request types
- [ ] `constants/your-feature.constants.ts` — endpoints, query keys, option arrays
- [ ] `server/your-feature.functions.ts` (Start) or `services/your-feature.service.ts` (Vite, Next.js) — getAll, getById, create, update, delete
- [ ] `hooks/` — useYourFeatures, useYourFeature, useCreateYourFeature, useUpdateYourFeature, useDeleteYourFeature
- [ ] `stores/your-feature.store.ts` — only if several components share client state that is not server data and not in the URL
- [ ] `schemas/your-feature.schema.ts` — search schema + form schema factory
- [ ] `components/YourFeatureList.tsx` — table with pagination
- [ ] `components/YourFeatureFilters.tsx` — filter accordion
- [ ] `components/YourFeatureDetail.tsx` — detail view
- [ ] `components/YourFeatureForm.tsx` — create/edit form
- [ ] Barrel exports (`index.ts`, `components/index.ts`, `hooks/index.ts`, `services/index.ts`): only those a file outside the folder imports from

**Routes**
- [ ] `index.tsx` — list page with `validateSearch`
- [ ] `create.tsx` — create page
- [ ] `$featureId/index.tsx` — detail page with loader prefetch
- [ ] `$featureId/edit.tsx` — edit page with loader prefetch

**i18n**
- [ ] Feature keys added to `en/translation.json`
- [ ] Feature keys added to `lo/translation.json`
