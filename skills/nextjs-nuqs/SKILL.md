---
name: nextjs-nuqs
description: "Type-safe URL search-param state for Next.js App Router Client Components with nuqs (useQueryState / useQueryStates, parsers, App Router adapter), plus reading the same params on the server via createLoader / createSearchParamsCache so parsers are declared once. Use when a Client Component must read AND write a query param reactively: search box, filter panel, pagination, tab or view-mode switcher, 'open modal via URL' — even if the user only says 'make this filter shareable', 'keep the page number after refresh' or 'sync the tab to the URL'. Next.js App Router without TanStack Router only; Vite projects use react-tanstack-router's validateSearch instead."
---

# nuqs — URL Search-Param State (Next.js App Router)

nuqs gives Client Components a `useState`-like hook that reads and writes a URL query param instead of local state — type-safe via parsers, synced to the address bar, so the value survives a refresh and the URL is shareable. It exists to replace hand-rolled `useSearchParams()` + `router.push(...)` + manual `URLSearchParams` string-building, which is easy to get subtly wrong (encoding, batching multiple params, debouncing).

## Boundary: this skill vs. `nextjs-standard`'s `searchParams` prop

`nextjs-standard` already has a convention for the **read side** on the server: a Server Component `page.tsx` receives `searchParams` as a prop and Zod-validates it manually. Don't duplicate that with nuqs — they solve different halves of the same problem:

| Need | Use |
|---|---|
| Server Component reads `searchParams` once to fetch initial data, and no Client Component elsewhere needs those same params | `searchParams` prop + manual Zod validation (`nextjs-standard`) — unchanged, still the default |
| Client Component reads/writes a param reactively (typing in a search box, clicking a page number, switching a tab) | nuqs `useQueryState` / `useQueryStates` — this skill |
| A Client Component owns the params (filter panel, search box, tabs) and a Server Component needs the same parsed values too — the initial page fetch, or a component further down the tree | Define the parsers once and reuse them on both sides: `useQueryStates` on the client, `createLoader` / `createSearchParamsCache` (from `nuqs/server`) on the server — see "Server-side usage" below. Don't hand-roll a second Zod schema for a shape nuqs already parses. |
| Client writes a param, and a Server Component also needs the new value (e.g. to refetch filtered data) | nuqs writes it to the URL; pass `shallow: false` so Next.js re-runs the Server Component with the new `searchParams` — see below. No manual wiring needed, they share one URL. |

If a page's filters only ever need to be read once during a Server Component fetch and never change without a full page load, and no Client Component ever needs them, plain `searchParams` is enough — reach for nuqs specifically when a Client Component needs the param to update live, or when you want one parser definition shared across the server/client boundary.

## Install & Setup

```
bun add nuqs
```

Wrap the app in `NuqsAdapter` from the **App Router** adapter — the Pages Router import will silently misbehave, so don't reach for it here:

```tsx
// src/core/providers.tsx
'use client'
import { NuqsAdapter } from 'nuqs/adapters/next/app'

export function Providers({ children }: { children: React.ReactNode }) {
  return (
    <NuqsAdapter>
      {/* existing QueryClientProvider / ThemeProvider, per nextjs-standard */}
      {children}
    </NuqsAdapter>
  )
}
```

Adding it here (rather than directly in the root `layout.tsx`, which nuqs's own docs show) keeps every cross-cutting provider in the one place `nextjs-standard` already designates for them.

## Where the code lives

Follow `feature-architecture`: centralize a feature's parsers and the hook that uses them in `features/[feature]/hooks/use-[feature]-search-params.ts`, the same way TanStack Query key factories are centralized rather than inlined per-component. Don't scatter `useQueryState` calls across multiple components for params that logically belong together (e.g. a filter panel) — group them with `useQueryStates` in one hook instead.

If a Server Component will ever need the same params too (see "Server-side usage" below), keep the raw parser object in its own plain module **without** a `'use client'` directive, and have both the client hook and the server loader import from it:

```
features/products/
├── product-search-params.ts     # plain object: parsers (+ loader/cache) — no 'use client'
└── hooks/
    └── use-product-filters.ts   # 'use client' — wraps useQueryStates
```

`'use client'` marks the whole file as part of the client bundle, so a server-only `createLoader` call doesn't belong in that file. Splitting the parsers out is what lets one declaration serve both sides — skip the split for params a Server Component never reads.

## `shallow`: the one option that actually matters

By default `shallow: true` — the URL updates client-side only and **no Server Component re-renders**. That's correct for state a Client Component owns entirely (a tab, a modal's open/closed flag). But if a Server Component needs to react to the change (e.g. re-fetch a filtered list), set `shallow: false` on the parser so Next.js re-runs with the new `searchParams`:

```ts
parseAsString.withDefault('').withOptions({ shallow: false })
```

Forgetting this is the most common bug: the URL looks right, but the page silently doesn't refetch.

## Single param — `useQueryState`

```ts
// features/products/hooks/use-product-search-params.ts
'use client'
import { useQueryState, parseAsString } from 'nuqs'

export function useProductSearch() {
  return useQueryState(
    'q',
    parseAsString.withDefault('').withOptions({ shallow: false, throttleMs: 300 })
  )
}
```

```tsx
const [search, setSearch] = useProductSearch()
<input value={search} onChange={(e) => setSearch(e.target.value)} />
```

Use `throttleMs` (or debounce via a longer value) on anything typed into, like a search box, so every keystroke doesn't spam the URL/history.

## Multiple params — `useQueryStates`

Batch related params (a filter panel, a table's sort + page) into one hook so they update the URL together instead of racing each other:

```ts
// features/products/hooks/use-product-filters.ts
'use client'
import { useQueryStates, parseAsString, parseAsInteger, parseAsStringEnum } from 'nuqs'

const statusValues = ['active', 'archived'] as const

export const productFiltersParsers = {
  status: parseAsStringEnum([...statusValues]).withOptions({ shallow: false }),
  category: parseAsString.withDefault('').withOptions({ shallow: false }),
  page: parseAsInteger.withDefault(1).withOptions({ shallow: false }),
}

export function useProductFilters() {
  return useQueryStates(productFiltersParsers)
}
```

```tsx
const [filters, setFilters] = useProductFilters()
setFilters({ status: 'active', page: 1 }) // partial update — merges into existing state
```

Changing a filter should usually reset `page` back to `1` in the same `setFilters` call — otherwise a user can land on an out-of-range page for the new filter set.

This example keeps `productFiltersParsers` inline in the `'use client'` hook file — fine as long as only Client Components read these params. If a Server Component needs them too, move the parser object out into its own plain module first; see "Server-side usage" below.

## Server-side usage — reading the same params in Server Components (`nuqs/server`)

nuqs's server helpers parse a URL from a Server Component, a Route Handler, or `generateMetadata`, using the exact same parser objects a Client Component already reads with `useQueryStates` — so the shape and defaults live in one place instead of a second, hand-written Zod schema. Import them from **`nuqs/server`**, not `nuqs` — the client entrypoint doesn't export these, and pulling them from the wrong one fails at build time.

**`createLoader`** covers the common case: one Page or Route Handler needs the parsed values once.

```ts
// features/products/product-search-params.ts
import { parseAsString, parseAsInteger, parseAsStringEnum, createLoader } from 'nuqs/server'

const statusValues = ['active', 'archived'] as const

export const productFiltersParsers = {
  status: parseAsStringEnum([...statusValues]).withOptions({ shallow: false }),
  category: parseAsString.withDefault('').withOptions({ shallow: false }),
  page: parseAsInteger.withDefault(1).withOptions({ shallow: false }),
}

export const loadProductFilters = createLoader(productFiltersParsers)
```

```tsx
// app/products/page.tsx
import { loadProductFilters } from '@/features/products/product-search-params'

type PageProps = { searchParams: Promise<Record<string, string | string[] | undefined>> }

export default async function ProductsPage({ searchParams }: PageProps) {
  const { status, category, page } = await loadProductFilters(searchParams)
  const products = await fetchProducts({ status, category, page })
  // ...
}
```

```ts
// features/products/hooks/use-product-filters.ts
'use client'
import { useQueryStates } from 'nuqs'
import { productFiltersParsers } from '../product-search-params'

export function useProductFilters() {
  return useQueryStates(productFiltersParsers)
}
```

The filter panel (client) and the initial server fetch now read one parser definition — they can't drift apart on defaults or shape the way two independently maintained schemas would.

**`createSearchParamsCache`** solves a narrower problem: reach for it instead of `createLoader` only when a Server Component *further down the tree* — not the Page itself — needs the parsed values, and you don't want to thread `searchParams` through every layer in between as a prop. It behaves like React Context for a Server Component tree: parse once at the top, `.get()` it anywhere below.

```ts
export const searchParamsCache = createSearchParamsCache(productFiltersParsers)
```

```tsx
// app/products/page.tsx
export default async function ProductsPage({ searchParams }: PageProps) {
  await searchParamsCache.parse(searchParams)
  return <ProductList />  // no need to pass searchParams down
}

// features/products/components/product-list.tsx — nested Server Component
function ProductList() {
  const status = searchParamsCache.get('status')
  // ...
}
```

The cache is only valid for the current page render — don't reach for it as a store that outlives the request, and don't reuse one instance across requests.

**Two things that catch people out:**
- Neither helper *validates* — an invalid or missing value silently falls back to `.withDefault(...)`, same as the client parsers do. Pass `{ strict: true }` to `createLoader`/`.parse()` to throw instead of quietly defaulting, when a bad value should be a hard error. If you need a proper error response (a 400, a field-level message) rather than a thrown exception, that's still `nextjs-standard`'s manual Zod validation, not this.
- If a parser uses `urlKeys` to map a short URL key to a descriptive variable name, pass the *same* `urlKeys` map on both the client (`useQueryStates(parsers, { urlKeys })`) and the server (`createLoader(parsers, { urlKeys })`) — otherwise the two sides read different query strings for the same state.

## Parsers reference

| Parser | For |
|---|---|
| `parseAsString` | plain string, no validation |
| `parseAsInteger` / `parseAsFloat` | numbers |
| `parseAsIndex` | pagination where the URL should show a 1-based page but you want a 0-based index internally (or vice versa) |
| `parseAsBoolean` | flags |
| `parseAsStringEnum([...])` / `parseAsStringLiteral([...])` | a fixed set of string values (tabs, statuses) — prefer this over bare `parseAsString` whenever the value is one of a known set, so an invalid URL falls back to the default instead of producing bad state |
| `parseAsIsoDateTime` / `parseAsIsoDate` / `parseAsTimestamp` | dates |
| `parseAsArrayOf(parser)` | a list (e.g. multi-select filter) |
| `parseAsJson(schema)` | structured state that doesn't fit a scalar, validated against a Standard Schema (e.g. Zod) |

Always chain `.withDefault(value)` — without it the value is `T | null`, and most call sites don't actually want to handle `null`. With `clearOnDefault` (on by default), setting a param back to its default removes it from the URL entirely, keeping URLs clean.

## `history`: push vs. replace

Default is `replace` — state changes don't clutter browser history, so the back button doesn't step through every keystroke. Set `history: 'push'` only for navigation-like state where a user would expect the back button to undo it — switching tabs or opening/closing a modal via the URL are the usual cases. Don't use `push` for a search box or anything that updates frequently; it'll make the back button useless.
