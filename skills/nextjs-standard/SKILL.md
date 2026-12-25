---
name: nextjs-standard
description: "Foundational standards for a Next.js (App Router) + TypeScript codebase — the framework skill for Next.js projects (Vite counterpart: react-standard). Use when the project uses Next.js and you set up infrastructure, create a feature/component/hook/service, decide server vs client components, or wire routing, layouts, data fetching or providers. Covers setup, App Router file conventions, the app/ + features/ split, server/client rules, data fetching (server components + optional TanStack Query) and provider composition. Mutations: nextjs-server-actions. Client URL search-param state: nextjs-nuqs. UI-library rules: the theme skill found via frontend-standard."
---

# Next.js Standard — Read This First (Next.js projects)

The **framework** skill for Next.js App Router projects. It defines project-wide plumbing and the server/client boundary. It owns **no** UI-component rules — those belong to the matched theme skill (`frontend-theme-mui` or `frontend-theme-shadcn`). Run **`frontend-standard`** detection first to confirm framework + UI library.

> If the project uses Vite instead of Next.js, read `react-standard` — not this skill.

---

## Core Invariants (always enforced)

- **Use `bun`** for all package operations — never `npm`, `yarn`, or `pnpm`.
- **App Router only** (`app/` directory) — never the legacy `pages/` router in new code.
- **Server Components by default.** Add `'use client'` only when a file needs interactivity, browser APIs, hooks, or client-only libraries.
- **Route files (`page.tsx`, `layout.tsx`, `route.ts`) live only under `app/`** — never inside `features/`.
- **Nothing in `features/` imports from `app/`.** Data and components flow `features/` → `app/`, never back.
- **UI-component rules** (component tags, styling, tokens, icons, dark mode) live in the theme skill — read it before touching any UI. Don't guess.
- **Always translate user-visible strings** — never hardcode them.
- **Never import server-only code into a client component** — keep secrets/DB/service-role keys in Server Components, Route Handlers, or Server Actions.
- **Every mutation goes through `next-safe-action` + Zod** — see `nextjs-server-actions`. This is the Next.js replacement for TanStack Query's `useMutation`/`mutate`.
- **Every log line follows the `structured-logging` contract** — field names, levels, and `x-request-id` propagation are shared with the Go API, so a request can be traced across both services. Read it before adding `console.log`, a new log call, or error-reporting code anywhere server-side (`middleware.ts`, Route Handlers, Server Actions, Server Components).
- **HTTP client is `ky`, not Axios.** `react-standard` (Vite) uses Axios; this project uses `ky` because it's `fetch`-based and composes with Next's own `fetch` patching (Data Cache, `next: { revalidate, tags }`) instead of bypassing it. A `serverKy` instance (`server-only`, points at the Go API) covers Server Components/Actions; a separate `browserKy` instance (`prefix: '/api/'`; `prefixUrl` on ky 1) covers client-side reads through a route handler proxy — see `nextjs-server-actions` → `references/action-client.md` and `references/tanstack-query-app-router.md`.
- **Read the API contract before designing list loading.** If it exposes `offset`/`limit` or a cursor, use it. If it has no page params, say so and window on the client — never build pagination on top of an endpoint that returns the whole set. See `references/render-performance.md`.
- **Repeated rows in a list/grid are `memo` and take one handler from the parent** — never a closure per row, or the `memo` does nothing.

---

## Project Setup

Scaffold with bun:

```
bun create next-app my-app --typescript --app --eslint
cd my-app && bun install
```

Add the UI library per the matched theme skill (`frontend-theme-mui` → `bun add @mui/material …`; `frontend-theme-shadcn` → `bunx shadcn@latest init`).

---

## Folder Structure

Keep Next's `app/` for routing only; keep business logic in `features/`, mirroring the Vite project's split so `feature-architecture` applies unchanged.

```
src/
├── app/                      # App Router — routing, layouts, pages, route handlers ONLY
│   ├── layout.tsx            # root layout: <html>, providers
│   ├── page.tsx              # home
│   ├── globals.css           # global styles / theme CSS vars (shadcn) 
│   ├── (section)/            # route groups for layout/organization
│   │   └── your-feature/
│   │       ├── page.tsx      # list page — thin, wires params → feature component
│   │       ├── create/page.tsx
│   │       └── [id]/
│   │           ├── page.tsx  # detail
│   │           └── edit/page.tsx
│   └── api/                  # Route Handlers (route.ts) if needed
├── core/                     # app-level infra: api client, query client, providers, i18n, theme
├── features/                 # business logic — one folder per domain (see feature-architecture)
└── shared/                   # cross-feature components, hooks, types, utils
```

`features/`, `core/`, and `shared/` follow **`feature-architecture`** exactly as in the Vite project — that skill is framework-neutral.

---

## Server vs Client Components

| Put in a **Server Component** (default) | Put in a **Client Component** (`'use client'`) |
|---|---|
| Data fetching at the route level (`await`) | `useState`, `useEffect`, event handlers |
| Reading cookies/headers, secrets, DB access | TanStack Query / Form hooks |
| Passing data down as props | Anything using the UI library's interactive components |
| Composition, layouts, static content | Browser APIs (`window`, `localStorage`) |

- Mark the **leaf** that needs interactivity as `'use client'`, not the whole tree — keep the client boundary as low as possible.
- Server Components can render Client Components; Client Components **cannot** import Server Components (pass them as `children`/props instead).
- Shared client state (cart, selection, wizard progress) uses **`zustand-store`**. On Next.js a store is created per request through a provider, never as a module-level global — read its `references/nextjs.md`.

---

## Routing — App Router (replaces `react-tanstack-router`)

On Next.js, the App Router replaces TanStack Router. Do **not** use `createFileRoute`, `validateSearch`, or TanStack Router's `<Link>`/`useNavigate` here.

| Concern | Next.js App Router |
|---|---|
| Route file | `app/section/your-feature/page.tsx` |
| Dynamic segment | `app/.../[id]/page.tsx` → `params.id` |
| Layout | `app/section/layout.tsx` |
| Search params (server read) | `searchParams` prop on a Server Component `page.tsx` (Zod-validate it manually) |
| Search params (client read/write — filters, pagination, tabs) | **`nextjs-nuqs`** — `useQueryState`/`useQueryStates`, not hand-rolled `useSearchParams()` + `router.push` |
| Navigate | `useRouter()` from `next/navigation` (client) or `redirect()` (server) |
| Link | `<Link href="...">` from `next/link` |
| Loading / error UI | `loading.tsx` / `error.tsx` co-located in the route folder |

Route files stay **thin** — validate params, fetch (or hand off to a client component), and render a feature component. Keep search-param Zod schemas in `features/[feature]/schemas/`, imported into `page.tsx`.

---

## Data Fetching — TanStack Query is OPTIONAL on Next.js

Unlike the Vite project (where TanStack Query is always the data layer), a Next.js app has **two independent strategies** — and many Next.js projects use **no TanStack Query at all**. Detect which this project uses before writing any hook: `@tanstack/react-query` in `package.json` ⇒ Strategy B is available; absent ⇒ **native only**, do not add it or read `tanstack-query`.

### Strategy A — Native (Server Components + Server Actions), no TanStack Query

The default for App Router apps. No `features/[feature]/hooks/` query hooks, no `QueryClient`.

- **Reads:** `async` Server Component `await`s the service directly (or a server util), then passes data down as props. Note that in current Next.js `fetch` is **not** cached by default and blocks rendering until it resolves — opt into caching with the `use cache` directive, or wrap the fetching component in `<Suspense>` to stream it. A client component that needs server data without its own refetching can take the promise as a prop and read it with React's `use()`.
- **Mutations:** **Server Actions** built with **`next-safe-action` + Zod** — read **`nextjs-server-actions`** before writing one. Never hand-roll a bare `'use server'` function: without an input schema it's a public, unvalidated endpoint.
- **Feature layer:** the `services/` layer stays (server-side data access); the `hooks/` layer is thin or absent — a mutation is a Server Action colocated in `features/[feature]/actions/`, not a `useMutation`.

```tsx
// features/your-feature/actions/update-your-feature.action.ts
'use server'
import { revalidatePath } from 'next/cache'
import { getTranslations } from 'next-intl/server'
import { authAction } from '@/core/safe-action'
import { getUpdateYourFeatureSchema } from '../schemas/your-feature.schema'

export const updateYourFeature = authAction
  .metadata({ actionName: 'updateYourFeature' })
  .inputSchema(async () => getUpdateYourFeatureSchema(await getTranslations()))
  .action(async ({ parsedInput: { id, ...payload }, ctx }) => {
    const updated = await yourFeatureService.update(id, payload, ctx.token)
    revalidatePath(`/section/your-feature/${id}`)
    return updated
  })
```

The action client, error channels, form wiring, and cache revalidation rules all live in **`nextjs-server-actions`**.

### Strategy B — TanStack Query on client components

Only when `@tanstack/react-query` is installed. Use it for client-driven **reads** (filters, infinite scroll, polling) where Server Components are awkward. `features/[feature]/hooks/` holds `useQuery` wrappers exactly as in the Vite project — for the query mechanics themselves (`useQuery`, key factories, `staleTime`) read **`tanstack-query`**; for the App Router-specific plumbing around them, keep reading here.

> **Writes stay on Server Actions even here.** A mutation is still a `next-safe-action` action; TanStack Query only decides where its *result* is cached. See `nextjs-server-actions` → "Does this project use TanStack Query too?" for the two wiring options (`useAction` + `invalidateQueries`, or the `@next-safe-action/adapter-tanstack-query` bridge that restores `mutate()`).

To hydrate client queries with server-fetched data, prefetch on the server and pass a dehydrated state through `<HydrationBoundary>`; mount a `QueryClient` provider in the `'use client'` providers component (see below). The full App Router setup — `getQueryClient()` with a per-request server client, `staleTime`/`shouldDehydrateQuery` defaults, streaming prefetches, and why a client `queryFn` can't be a Server Action — is in **`references/tanstack-query-app-router.md`**. The next-safe-action adapter that bridges *mutations* into this same cache lives in `nextjs-server-actions` → `references/tanstack-query-bridge.md` instead.

> **Mixing:** a common pattern is Strategy A for initial page load + Strategy B on specific interactive client widgets. Don't force everything through one — but if the project has no `@tanstack/react-query`, everything is Strategy A.

---

## Providers

Compose providers in a single `'use client'` component (e.g. `src/core/providers.tsx`) and mount it in `app/layout.tsx`:

```tsx
// src/core/providers.tsx
'use client'
export function Providers({ children }: { children: React.ReactNode }) {
  return (
    // <QueryClientProvider> ONLY if the project uses TanStack Query (Strategy B).
    // Native-only apps (Strategy A) omit it entirely.
    <QueryClientProvider client={queryClient}>
      {/* Theme provider comes from the matched theme skill:
          - shadcn: <ThemeProvider> from next-themes + globals.css tokens
          - MUI:    <AppRouterCacheProvider> + MUI <ThemeProvider> */}
      <ThemeProvider>
        {children}
      </ThemeProvider>
    </QueryClientProvider>
  )
}
```

```tsx
// src/app/layout.tsx (Server Component)
import { NextIntlClientProvider } from 'next-intl'
import { getLocale } from 'next-intl/server'

export default async function RootLayout({ children }: { children: React.ReactNode }) {
  const locale = await getLocale()

  return (
    <html lang={locale} suppressHydrationWarning>
      <body>
        <NextIntlClientProvider>
          <Providers>{children}</Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  )
}
```

> `NextIntlClientProvider` stays in the layout rather than moving into `Providers`, because the layout is a Server Component and can read the request's locale and messages directly. Setting `lang` from the resolved locale matters for screen readers and font fallback.

> MUI on the App Router needs `@mui/material-nextjs`'s `AppRouterCacheProvider` for Emotion SSR. shadcn needs `next-themes` for class-based dark mode. Exact provider wiring lives in the matched theme skill.

---

## TypeScript, Naming, i18n, Error Handling, Logging

These are project-wide and identical to the Vite project — read `react-standard`'s sections (they're framework-neutral in spirit) or the dedicated skills:

- **Naming / imports / TS rules** — same conventions (PascalCase components, kebab-case files, `@/` absolute imports).
- **i18n** — **`next-intl`**, not `react-i18next` (that's the Vite project's library). `useTranslations()` works in both Server and Client Components; async server code — Server Actions, `generateMetadata`, async pages — uses `await getTranslations()`. Locale comes from a cookie resolved in `src/i18n/request.ts`, and `<NextIntlClientProvider>` mounts in the root layout alongside the other providers. Read **`frontend-i18n`** → `references/next-intl.md` for the full wiring.
- **Error handling / validation** — `frontend-i18n` + the theme skill's snackbar/toast primitive for what the *user* sees. What the *server* records about that same error is a separate concern — see Logging below.
- **Logging** — **`structured-logging`** owns the wire format (Pino, contract field names, `request_id`) for every server-side log line: `middleware.ts` mints/forwards `x-request-id`, `lib/logger.ts` is the only place `pino()` is called, and the shared server `ky` instance (`nextjs-server-actions` → `references/action-client.md`) is where request-id forwarding and per-call log lines belong. Never log from a Client Component — Pino would ship to the browser.

---

## What Belongs to the Theme Skill (not here)

Detect via `frontend-standard`, then read the matched theme skill for: every component tag, styling approach (`sx` vs Tailwind), color/typography tokens, dark-mode toggle, the `App*` TanStack Form field components, the data-table wrapper, and shared UI primitives (`SectionCard`, `InfoRow`, dialogs, skeletons).
