# Zustand on Next.js (App Router)

On Vite (client-only SPA) a module-level `create()` store is fine. On Next.js it is not.

## Why not a global store

A Next.js server handles several requests at once, so a store defined as a module-level global would be shared across requests and users. The store must be **created per request** and never live as a global variable (docs).

Also: Server Components cannot use hooks, so stores are used only in Client Components (`'use client'`).

## Pattern: vanilla store + provider

```ts
// src/stores/counter.store.ts
import { createStore } from 'zustand/vanilla'

export type CounterState = { count: number }
export type CounterActions = { increment: () => void; decrement: () => void }
export type CounterStore = CounterState & CounterActions

export const defaultInitState: CounterState = { count: 0 }

export const createCounterStore = (initState: CounterState = defaultInitState) =>
  createStore<CounterStore>()((set) => ({
    ...initState,
    increment: () => set((s) => ({ count: s.count + 1 })),
    decrement: () => set((s) => ({ count: s.count - 1 })),
  }))
```

```tsx
// src/providers/counter-store-provider.tsx
'use client'

import { type ReactNode, createContext, useContext, useState } from 'react'
import { useStore } from 'zustand'
import { type CounterStore, createCounterStore } from '@/stores/counter.store'

export type CounterStoreApi = ReturnType<typeof createCounterStore>

export const CounterStoreContext = createContext<CounterStoreApi | undefined>(undefined)

export const CounterStoreProvider = ({ children }: { children: ReactNode }) => {
  const [store] = useState(() => createCounterStore())
  return <CounterStoreContext.Provider value={store}>{children}</CounterStoreContext.Provider>
}

export const useCounterStore = <T,>(selector: (s: CounterStore) => T): T => {
  const ctx = useContext(CounterStoreContext)
  if (!ctx) throw new Error('useCounterStore must be used within CounterStoreProvider')
  return useStore(ctx, selector)
}
```

Notes (docs):
- `useState(() => createStore())` creates the store once per provider instance. The provider renders once per request on the server but can re-render on the client, so the creation must be re-render-safe.
- The consumer hook keeps the **selector** rule: `useCounterStore((s) => s.count)`.
- **(team)** Mount the provider where the other client providers are composed (see `nextjs-standard`). Scope it to the route segment that needs it rather than the root layout if only one area uses the store.

## Initial data from the server

If the store should start from values the server knows, pass them in as props and build the store from them (docs, *Initialize state with props*):

```tsx
export const CartStoreProvider = ({ children, initialItems }: { children: ReactNode; initialItems: CartItem[] }) => {
  const [store] = useState(() => createCartStore({ items: initialItems }))
  return <CartStoreContext.Provider value={store}>{children}</CartStoreContext.Provider>
}
```

Do this only for **client choices that start from a server default**. Lists that are really server data still belong in the query layer (`nextjs-standard`, `tanstack-query-app-router.md`).

## Persisted stores and hydration mismatches

Next.js compares server HTML with the first client render. Values read from `localStorage` exist only on the client, so rendering them immediately can mismatch (docs, *Persisting store data → Usage in Next.js*). Two documented approaches:

1. **Read persisted values after mount.** Wrap the store selector in a small hook that copies the value into `useState` inside a `useEffect`, so the first client render matches the server render.
2. **Skip automatic hydration** (`skipHydration: true`) and call `store.persist.rehydrate()` in a `useEffect` on mount.

Whichever you choose, render a stable placeholder until hydrated. Details of the persist options are in `persist.md`.

Zustand's *SSR and hydration* page covers React hydration mismatches in general (browser-only checks such as `typeof window`, different data on server and client) — it does not discuss persist specifically.

## Sources

- https://zustand.docs.pmnd.rs/learn/guides/nextjs
- https://zustand.docs.pmnd.rs/learn/guides/initialize-state-with-props.html
- https://zustand.docs.pmnd.rs/learn/guides/ssr-and-hydration.html
- https://zustand.docs.pmnd.rs/reference/integrations/persisting-store-data
