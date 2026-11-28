---
name: react-standard
description: "Foundational standards and project infrastructure for this React + TypeScript codebase (TanStack Router/Query/Form, i18next, Zod, Axios, MUI as the current UI library). Read this skill first before implementing anything — it defines the rules every feature must follow. Use whenever starting a new feature, creating a component, hook, service, or type, setting up infrastructure, or reviewing code for consistency. Covers: project setup, core folder structure, import paths, naming conventions, TypeScript rules, i18n, error handling, and shared components. UI-library-specific rules (Grid, sx, component defaults) live in frontend-theme-mui, not here."
---

# Frontend Standards — Read This First (React + Vite projects)

This is the **framework** skill for React + Vite projects. Run **`frontend-standard`** detection first to confirm the stack; if the project uses Next.js, read `nextjs-standard` instead. UI-component rules belong to the matched **theme** skill — `frontend-theme-mui` (MUI) or `frontend-theme-shadcn` (shadcn); this project's examples show MUI.

Before writing any code, check this skill for rules that apply project-wide. Every feature, component, hook, service, and utility must follow these conventions — they are not optional defaults.

---

## Core Invariants (always enforced — never violate)

- Always use `useTranslation()` for user-visible strings — never hardcode them.
- Use named exports for everything except route components (which can be inline functions).
- **Route files live only in `src/routes/`** — never inside `features/`.
- **Use `bun` for all package operations** — never `npm`, `yarn`, or `pnpm`.
- **UI-component rules (layout, styling, icons, component defaults) live in the matched theme skill** (`frontend-theme-mui` or `frontend-theme-shadcn`) — read it before touching any UI component; don't guess.
- **Nothing in `core/` may import from `features/`.**
- **Always use `{ axiosInstance }` from `@/core/api`** — never create a second Axios instance.
- **Always translate API errors** with `useAPIErrorTranslator()` — never show raw error messages.
- **Read the API contract before designing list loading.** If it exposes `offset`/`limit` or a cursor, use it. If it has no page params, say so and window on the client — never build pagination on top of an endpoint that returns the whole set. See `references/render-performance.md`.
- **Repeated rows in a list/grid are `memo` and take one handler from the parent** — never a closure per row, or the `memo` does nothing.
- **Use `MaterialReactTable` with `manualPagination`** for all table/list views — never client-side pagination.

---

## Project Setup

Scaffold: `bun create vite my-app --template react-ts && cd my-app && bun install`

Read **`references/core-infrastructure.md`** for the full setup: vite.config.ts (TanStack Router plugin + `resolve.tsconfigPaths` for the `@` alias on Vite 8), tsconfig.app.json paths, router singleton, QueryClient, axios config, i18n config, and provider composition in `__root.tsx`.

---

## Core Folder Structure

`src/core/` is app-level infrastructure — shared by every feature, owned by none.

```
src/
├── routeTree.gen.ts               # auto-generated at src root — never edit manually
├── App.tsx                        # LocalizationProvider + RouterProvider only
└── core/
    ├── api/
    │   ├── axios.config.ts        # named export: axiosInstance
    │   ├── query-client.config.ts # named export: queryClient
    │   └── index.ts               # re-exports both
    ├── config/
    │   ├── i18n.config.ts         # side-effect import in __root.tsx
    │   ├── theme.config.tsx       # createAppTheme(mode) factory
    │   ├── ThemeProvider.tsx      # ThemeContext + UI-library theme provider (impl: frontend-theme-mui)
    │   └── useThemeMode.ts
    └── router/
        ├── router.config.tsx      # singleton router + Register declaration
        ├── router.context.ts      # RouterContext { auth, queryClient }
        ├── devtools.tsx           # RouterDevtools (lazy, dev-only)
        └── index.ts
```

Key facts that prevent common mistakes:
- `axiosInstance` and `queryClient` are **named exports** — import via `@/core/api`
- Auth state lives in `RouterContext.auth` (populated in `__root.tsx` `beforeLoad`) — there is no `AuthContext`
- `SnackbarProvider` is at `@/shared/contexts` — not in `core/`
- All providers (Theme, QueryClient, Snackbar, Dialog) are composed in `src/routes/__root.tsx`

---

## Tech Stack

| Concern | Library |
|---|---|
| UI | MUI (v7 or v9 — the installed major picks the rules; see `frontend-theme-mui`) |
| Tables | `material-react-table` v3 (via `DataTable` wrapper) |
| Styling engine | `@emotion/react` + `@emotion/styled` (required MUI peer deps) |
| Routing | TanStack Router (file-based) |
| Data fetching | TanStack Query v5 |
| Forms | TanStack Form v1 |
| Validation | Zod v4 |
| i18n | i18next + react-i18next |
| HTTP | Axios — `axiosInstance` from `@/core/api` |
| Date | Day.js via `LocalizationProvider` with `AdapterDayjs` |

> UI library installation, peer deps, and icon setup: see `frontend-theme-mui`.

---

## TypeScript

- All files are `.ts` or `.tsx`. No `.js`.
- Prefer `type` over `interface` for data shapes; use `interface` only when extension is needed.
- Avoid `any`. Use `unknown` at system boundaries; narrow before use.
- Export types from the feature's `types/index.ts` or alongside the component.

---

## Naming Conventions

- **Components**: PascalCase (`ElectricityList`, `SectionCard`)
- **Hooks**: camelCase with `use` prefix (`useElectricities`, `useCreateElectricity`)
- **Services**: camelCase const object (`electricityService`)
- **Types**: PascalCase (`Electricity`, `ElectricityFilterParams`)
- **Constants**: SCREAMING_SNAKE_CASE for values, PascalCase for option arrays (`ELECTRICITY_ENDPOINTS`, `USER_USING_TYPES`)
- **Files**: kebab-case (`electricity.service.ts`, `useElectricities.ts`)
- **Route files**: use **Mixed Flat and Directory Routes** — `__root.tsx` and `_layout.tsx` are flat files; all feature routes live inside `_layout/section/feature/` as directories (`index.tsx` for list, `create.tsx`, `$paramId/index.tsx` for detail, `$paramId/edit.tsx` for edit). See `react-tanstack-router` skill.

---

## Imports

Use `@/` for absolute imports from `src/`. Use relative imports within a feature.

```ts
import { axiosInstance } from '@/core/api'
import { useSnackbar } from '@/shared/contexts'
import { DataTable } from '@/shared/components'
import { electricityService } from '../services'
```

---

## i18n

Always use `useTranslation()`. Key structure: `featureName.keyName` or `common.keyName`.

```tsx
const { t } = useTranslation()
t('electricities.code')
t('common.save')
```

A sentence containing a component — a link, bold text — can't go through `t()` (it returns a string). Use `<Trans>` so the whole sentence stays one key:

```tsx
<Trans i18nKey="ministries.termsNotice" components={{ terms: <Link to="/terms" /> }} />
```

See `frontend-i18n` (→ `references/react-i18next.md`) for the Zod schema factory pattern, validation keys, the full `<Trans>` API, and how to add new translation keys.

---

## Error Handling

```tsx
import { useAPIErrorTranslator } from '@/shared/hooks'
import { useSnackbar } from '@/shared/contexts'

const { showSuccess, showError } = useSnackbar()
const { translateError } = useAPIErrorTranslator()

mutation.mutate(data, {
  onSuccess: () => showSuccess(t('feature.updateSuccess')),
  onError: (error) => showError(translateError(error)),
})
```

Read **`references/api-error-translator.md`** for the full API, translation key tables, and how to add new business error codes.

---

## Comments

Write no comments unless the WHY is non-obvious. Self-documenting names are preferred.

---

## Component Shape

```tsx
export function ElectricityList({ data, isLoading }: ElectricityListProps) {
  // ...
}

interface ElectricityListProps {
  data?: Electricity[]
  isLoading?: boolean
}
```

---

## UI Library

All UI-component rules — layout, style props, icons, component defaults, theme tokens — belong to whichever UI library this project uses, not to this skill. Detect it via **`frontend-standard`**, then read the matched theme skill (**`frontend-theme-mui`** or **`frontend-theme-shadcn`**) before touching any UI component. If this project ever swaps UI libraries, only that skill changes; everything else in `react-standard` stays the same.

---

## Shared Components

Check `src/shared/components/` before building new UI.

| Component / Hook | Import | Use for |
|---|---|---|
| `MaterialReactTable` | `material-react-table` | All table/list views (see `material-react-table` skill) |
| `SectionCard` | `@/shared/components` | Card with icon + title for detail pages |
| `InfoRow` | `@/shared/components` | Label/value pair inside SectionCard |
| `EmptyState` | `@/shared/components` | Zero-state message with optional icon |
| `SearchBar` | `@/shared/components` | Debounced search input |
| `FormattedNumber` | `@/shared/components` | Locale-aware number display |
| `FormattedPrice` | `@/shared/components` | Currency-formatted price |
| `ImageLightbox` | `@/shared/components` | Fullscreen image preview |
| `ImageUpload` | `@/shared/components` | Image file upload with preview |
| `TableSkeleton` | `@/shared/components` | Loading skeleton for table rows |
| `CardSkeleton` | `@/shared/components` | Loading skeleton for card UI |
| `DetailsSkeleton` | `@/shared/components` | Loading skeleton for detail pages |
| `DialogProvider` / `useDialog` | `@/shared/components` | Imperative confirmation dialogs |
| `useAppForm` / `withForm` / `withFieldGroup` / `useTypedAppFormContext` | `@/shared/components/form` | All forms — setup: `frontend-theme-mui` → `references/form-composition.md`; usage: `tanstack-form` skill |

---

## Reference Files

Read the relevant reference when you need implementation details:

- **`references/core-infrastructure.md`** — full implementations: vite.config, axios, QueryClient, router, i18n config, `__root.tsx` provider composition
- **`references/storage-store.md`** — `storageCache` (StorageCache singleton) and `STORAGE_KEYS`
- **`references/api-error-translator.md`** — `useAPIErrorTranslator` full API, translation key tables, adding new error codes
- **`references/dialog.md`** — `DialogProvider` setup, `useDialog` / `showDialog` (UI-agnostic API; the underlying dialog primitive is implemented in `frontend-theme-mui`)
- **`references/render-performance.md`** — windowing a uniform grid, caching derived data by array identity, keeping layout-measuring hooks React-19-pure, and measuring before adding an expensive optimization
- **`references/loading.md`** — when to use `TableSkeleton`, `CardSkeleton`, `DetailsSkeleton` vs `CircularProgress`
- **`zustand-store`** (separate skill) — shared client state: when a store is the right tool vs Query / URL / Form / `useState` / Context, and the store conventions. Persisted stores should use a `STORAGE_KEYS` entry as their `name` (see `references/storage-store.md`)

`ThemeProvider`/`SnackbarContext` implementations and the `App*` form field components are UI-library implementation detail — read `frontend-theme-mui` → `references/contexts.md` and `references/form-composition.md` for those.
