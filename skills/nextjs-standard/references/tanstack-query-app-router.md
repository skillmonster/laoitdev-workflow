# TanStack Query reads on the App Router (Strategy B)

Read this only after confirming `@tanstack/react-query` is in `package.json` and the project needs client-driven reads (see Strategy B in the main skill). This file covers **reads only** — prefetch on the server, hydrate on the client. Mutations stay on Server Actions; the `next-safe-action` ↔ TanStack Query adapter for the *write* side lives in `nextjs-server-actions` → `references/tanstack-query-bridge.md`.

Sources: TanStack Query [Server Rendering & Hydration](https://tanstack.com/query/latest/docs/framework/react/guides/ssr) and [Advanced Server Rendering](https://tanstack.com/query/latest/docs/framework/react/guides/advanced-ssr) (the App Router guide). Versions here target `@tanstack/react-query` v5.

## Contents

1. [Should this project use TanStack Query at all?](#1-should-this-project-use-tanstack-query-at-all)
2. [Setup — one query client, two environments](#2-setup--one-query-client-two-environments)
3. [Reads — prefetch, dehydrate, hydrate](#3-reads--prefetch-dehydrate-hydrate)
4. [The client `queryFn` problem](#4-the-client-queryfn-problem)
5. [Streaming, nesting, and data ownership](#5-streaming-nesting-and-data-ownership)
6. [Experimental: streaming without prefetching](#6-experimental-streaming-without-prefetching)

---

## 1. Should this project use TanStack Query at all?

TanStack Query's own guidance is worth quoting before you wire anything up:

> If you are just starting out with a new Server Components app, we suggest you start out with any tools for data fetching your framework provides you with and avoid bringing in React Query until you actually need it.

On the App Router, a Server Component that `await`s the service already gives you server-side fetching, caching (`revalidate`/tags), and no client bundle cost. TanStack Query earns its place when the *client* needs cache semantics the server can't provide:

| Situation | Verdict |
|---|---|
| Dependency present but unused | Don't wire it up. Server Components for reads, `useAction` for writes. Consider removing it. |
| Migrating a Vite feature over and you want the diff small | Use it — the query hooks port unchanged once §2–§4 are in place. |
| Live filters, infinite scroll, polling, offline, devtools, optimistic cache writes | Use it — these are genuinely awkward with Server Components alone. |
| You just want the list page to render fast | Don't. A Server Component is simpler and faster. |

Everything below assumes you've decided yes.

---

## 2. Setup — one query client, two environments

The single rule that makes SSR safe: **never create a `QueryClient` at module scope on the server.** A file-level client is shared across every request, which leaks one user's data into another's cache. The official pattern is a factory plus a browser-side singleton:

```ts
// src/core/api/get-query-client.ts
import {
  environmentManager,
  QueryClient,
  defaultShouldDehydrateQuery,
} from '@tanstack/react-query'

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: {
      queries: {
        // With SSR, staleTime must be > 0 or every prefetched query
        // refetches immediately on mount, wasting the prefetch entirely.
        staleTime: 60 * 1000,
        retry: 1,
        refetchOnWindowFocus: false,
      },
      dehydrate: {
        // Dehydrate pending queries too, so a non-awaited prefetch can stream.
        shouldDehydrateQuery: (query) =>
          defaultShouldDehydrateQuery(query) || query.state.status === 'pending',
        // Next.js needs to see thrown server errors to detect dynamic pages,
        // and redacts them itself with better digests.
        shouldRedactErrors: () => false,
      },
    },
  })
}

let browserQueryClient: QueryClient | undefined

export function getQueryClient() {
  if (environmentManager.isServer()) {
    // Server: a fresh client per request — never shared.
    return makeQueryClient()
  }
  // Browser: reuse one client. Re-creating it when React suspends during the
  // initial render would throw away the hydrated cache.
  browserQueryClient ??= makeQueryClient()
  return browserQueryClient
}
```

> `environmentManager.isServer()` is the current API. Older v5 releases export a plain `isServer` boolean instead — both are exported today, so match whatever the installed version's types offer.

```tsx
// src/core/providers.tsx
'use client'
import { QueryClientProvider } from '@tanstack/react-query'
import { getQueryClient } from '@/core/api/get-query-client'

export function Providers({ children }: { children: React.ReactNode }) {
  // Deliberately NOT useState: with no Suspense boundary between this and code
  // that may suspend, React discards the state on a suspended initial render.
  const queryClient = getQueryClient()

  return (
    <QueryClientProvider client={queryClient}>
      {/* theme provider from the matched theme skill */}
      {children}
    </QueryClientProvider>
  )
}
```

Mount `<Providers>` in `app/layout.tsx` as described in this skill's **Providers** section.

Two defaults worth understanding rather than copying:

- **`staleTime: 60 * 1000`** — the default of `0` means every hydrated query is stale on arrival and refetches on mount, so the server work is thrown away. Any value above zero fixes that; tune per feature with `staleTime` on the individual query.
- **`gcTime`** — leave it alone. It defaults to `Infinity` on the server (cleared when the request ends). Setting it to `0` risks hydration errors when data is collected before rendering finishes; if you must lower it, stay at a couple of seconds or more.

---

## 3. Reads — prefetch, dehydrate, hydrate

The Server Component is "just another loader": it prefetches, then passes the dehydrated cache down through `<HydrationBoundary>`. The client component reads it with `useQuery` and finds the data already there.

```tsx
// app/(section)/your-features/page.tsx  — Server Component
import { dehydrate, HydrationBoundary } from '@tanstack/react-query'
import { getQueryClient } from '@/core/api/get-query-client'
import { yourFeatureSearchSchema } from '@/features/your-feature/schemas/your-feature.schema'
import { YOUR_FEATURE_QUERY_KEYS } from '@/features/your-feature/constants'
import { yourFeatureService } from '@/features/your-feature/services/your-feature.service'
import { getServerToken } from '@/core/api/server-token'
import { YourFeatureList } from '@/features/your-feature/components'

export default async function YourFeaturesPage({ searchParams }: { searchParams: Promise<Record<string, string>> }) {
  const params = yourFeatureSearchSchema.parse(await searchParams)
  const queryClient = getQueryClient()
  const token = await getServerToken()

  await queryClient.prefetchQuery({
    queryKey: YOUR_FEATURE_QUERY_KEYS.list(params),
    queryFn: () => yourFeatureService.getAll(params, token),
  })

  return (
    <HydrationBoundary state={dehydrate(queryClient)}>
      <YourFeatureList params={params} />
    </HydrationBoundary>
  )
}
```

```tsx
// features/your-feature/components/YourFeatureList.tsx — Client Component
'use client'
export function YourFeatureList({ params }: { params: YourFeatureSearch }) {
  const { yourFeatures, totalCount, isLoading } = useYourFeatures(params)
  // …the same hook the Vite project has (see `tanstack-query`)
}
```

Points that decide whether this works:

- **The query key must match exactly** on both sides — same factory, same params object. A mismatch produces a silent double fetch and the prefetch is wasted. This is the main reason query keys live in a shared factory (`features/[feature]/constants/`) rather than inline.
- **`prefetchQuery` never throws.** Errors are cached as query state and surface on the client. Use `fetchQuery` only when you need to catch the error in the Server Component — and then don't render its result (see §5).
- **`HydrationBoundary` is safe to use in several places** and with several query clients. Multiple boundaries merge into the one browser cache.
- **`useQuery`, not `useSuspenseQuery`**, when the prefetch is awaited. If someone later removes the prefetch, `useQuery` degrades to a normal client fetch, whereas `useSuspenseQuery` degrades to a suspended waterfall.

---

## 4. The client `queryFn` problem

This is the part that breaks silently in an API-backed app, so plan it before writing the first hook.

The prefetch above runs on the server and calls `yourFeatureService.getAll(params, token)` — a `server-only` module reading an httpOnly cookie. The client component's `useQuery` declares a `queryFn` **too**, and that one runs in the browser on every refetch, refocus, or filter change. It cannot import the server service.

So each prefetched key needs a browser-callable fetcher. Two viable shapes:

**A. Route handler proxy (recommended).** A thin `GET` handler forwards to the Go API with the cookie token; the browser service calls it with a relative URL, so no token ever reaches client JS.

```ts
// app/api/your-features/route.ts
import { NextResponse } from 'next/server'
import { yourFeatureService } from '@/features/your-feature/services/your-feature.service'
import { getServerToken } from '@/core/api/server-token'

export async function GET(request: Request) {
  const params = Object.fromEntries(new URL(request.url).searchParams)
  const data = await yourFeatureService.getAll(params, await getServerToken())
  return NextResponse.json(data)
}
```

```ts
// features/your-feature/services/your-feature.client-service.ts
import { browserKy } from '@/core/api/browser-ky'   // prefix: '/api/'

export const yourFeatureClientService = {
  getAll: (params: YourFeatureFilterParams, signal?: AbortSignal) =>
    browserKy.get('your-features', { searchParams: params, signal }).json<YourFeaturesResponse>(),
}
```

> This project uses **`ky`**, not Axios, for `ky`'s `fetch`-based transport — see `nextjs-server-actions` → `references/action-client.md` for the full rationale and the Axios→ky option-name differences (`searchParams` not `params`, `json` not `data`, explicit `.json<T>()`). `browserKy` is a second `ky.create({ prefix: '/api/' })` instance (`prefixUrl` on ky 1) for the browser — it must not be the same instance as `serverKy`, which points at the Go API directly and is `server-only`.

The `useYourFeatures` hook then uses `yourFeatureClientService`, while the page prefetches with `yourFeatureService`. Same key, same response shape, two transports.

**B. Public API, token in a readable cookie.** If the Go API is reachable from the browser and the token isn't httpOnly, one service can serve both — simpler, but the token is exposed to any script on the page. Only acceptable for genuinely low-risk deployments.

**Never option C:** passing a Server Action as the `queryFn`. TanStack Query warns against it explicitly, and the failure modes are ugly:

> We do **not** recommend using Next.js Server Actions to _fetch_ data in a `queryFn`. When called from the client, Server Actions run serially, not in parallel, which conflicts with how React Query fetches and refetches queries. This can leave queries stuck in a pending state or cause the action to never run at all.

Passing the action as a reference also fails with `Only plain objects, and a few built-ins, can be passed to Server Actions`. This is the same reason `@next-safe-action/adapter-tanstack-query` ships `mutationOptions` and no `queryOptions` — actions are POST-only, queued, uncacheable, and have no stable resource identity for deduplication. See `nextjs-server-actions` → `references/tanstack-query-bridge.md` for that adapter.

### Before adding a route handler, check you need a client fetch at all

Reads on the App Router are server-side **by default**, not server-side **only**. Next.js documents three paths, and only the third actually fetches from the browser:

| Path | Where the fetch runs | Reach for it when |
|---|---|---|
| Server Component `await`s the service | Server | Default for page-level data. Token and API base URL never reach the client. |
| Server Component starts the promise, Client Component reads it with React's `use()` | Server (streamed) | A client component needs server data, but the data doesn't need to refetch on its own. No library, no route handler. |
| `useQuery` → `GET` route handler | **Browser** | The data must change without a navigation: polling, infinite scroll, dependent on client-only state, offline. |

Two things make the third path rarer than it looks in an admin app:

- **`searchParams` is a request-time API that opts the page into dynamic rendering.** Writing a filter or page number to the URL re-renders the Server Component and refetches on the server. The URL-as-source-of-truth pattern from `frontend-filter-pattern` therefore needs no client fetching — the server does it on every param change.
- **`revalidatePath` after a mutation** already re-runs those server reads.

If neither of the above covers the case, add the route handler. Otherwise you're maintaining a second transport for nothing.

---

## 5. Streaming, nesting, and data ownership

**Don't await, and let it stream.** Because `shouldDehydrateQuery` in §2 also dehydrates `pending` queries, you can kick off a prefetch without blocking the Suspense boundary. The promise is dehydrated, streamed, and resolved on the client:

```tsx
// no `async`, no `await`
export default function YourFeaturesPage() {
  const queryClient = getQueryClient()

  queryClient.prefetchQuery({ queryKey: KEYS.lists(), queryFn: getList })

  return (
    <HydrationBoundary state={dehydrate(queryClient)}>
      <YourFeatureList />
    </HydrationBoundary>
  )
}
```

Consuming a non-awaited prefetch requires **`useSuspenseQuery`** in the client component — with `useQuery` the component renders in `pending` state and opts out of server rendering that content. Use this for secondary data (a panel behind a tab, page 2 of an infinite list) and keep the awaited form for the content the page is actually about.

**Nesting.** Server Components can prefetch at any depth, each with its own client and boundary. But a parent that `await`s before rendering a prefetching child creates a server-side waterfall:

```
1. |> getPosts()
2.   |> getComments()
```

Next.js parallelizes across routing primitives — `layout.tsx`, `page.tsx`, parallel routes — so express independent data that way rather than nesting Server Components that each await.

**One client for all Server Components** is an alternative to one per component:

```ts
import { cache } from 'react'
export const getQueryClient = cache(() => makeQueryClient())
```

`cache()` scopes it per request, so nothing leaks. The cost: every `dehydrate()` call re-serializes the *entire* client, including queries already sent. Worth it when your `queryFn` isn't deduped by Next's `fetch` request memoization — true whenever the `ky` call sets its own `cache`/`next` options that opt it out, or the route handler proxy pattern in §4 is in play (the browser's `ky` call to `/api/...` never reaches Next's server-side `fetch` patch at all).

**Data ownership — the rule that prevents the weirdest bug in this stack.** Don't render prefetched data in the Server Component *and* in a Client Component reading the same key:

```tsx
const posts = await queryClient.fetchQuery({ queryKey: ['posts'], queryFn: getPosts })
return (
  <HydrationBoundary state={dehydrate(queryClient)}>
    <div>Nr of posts: {posts.length}</div>   {/* frozen at request time */}
    <Posts />                                 {/* updates when the query revalidates */}
  </HydrationBoundary>
)
```

React Query can't revalidate a Server Component, so once the client refetches, the two numbers disagree. Treat Server Components purely as a place to prefetch. It's fine for a Server Component to own *some* data and a Client Component to own other data — just never the same data.

**Serialization.** Everything crossing the boundary is serialized by React. Dates, `Decimal`, `Temporal`, and class instances don't survive as themselves. If the Go API returns ISO strings and you parse them into `dayjs` objects inside the service, do that parsing on the *client* side of the boundary, or configure a transformer:

```ts
dehydrate: { serializeData: serialize },
hydrate:   { deserializeData: deserialize },
```

---

## 6. Experimental: streaming without prefetching

`@tanstack/react-query-next-experimental` lets a Client Component call `useSuspenseQuery` and have it execute during SSR, streaming results as Suspense boundaries resolve — no manual prefetching at all:

```tsx
'use client'
import { ReactQueryStreamedHydration } from '@tanstack/react-query-next-experimental'

export function Providers({ children }: { children: React.ReactNode }) {
  const queryClient = getQueryClient()
  return (
    <QueryClientProvider client={queryClient}>
      <ReactQueryStreamedHydration>{children}</ReactQueryStreamedHydration>
    </QueryClientProvider>
  )
}
```

The DX is excellent and the code is simpler. The cost is real: prefetching flattens request waterfalls on the initial load **and** on client-side navigation, while this approach only flattens the initial load — subsequent navigations rebuild the full component→data→component waterfall. Also, a `useSuspenseQuery` not wrapped in `<Suspense>` blocks the HTML response until it resolves, hurting TTFB.

Reasonable when queries are shallow and independent, or when parallelized with `useSuspenseQueries`. For an admin app with nested detail views, prefer the prefetch pattern in §3.
