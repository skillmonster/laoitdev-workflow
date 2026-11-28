# Testing Stores and Components

## The problem

A store is a module-level singleton, so state set in one test leaks into the next. The docs fix this with a Zustand mock that resets every store after each test (docs, *Testing stores and components*).

## Setup

- Test environment: `jsdom`, with React Testing Library for components (docs recommend Mock Service Worker for network mocking).
- Put the mock at `__mocks__/zustand.ts` next to `node_modules`. With Vitest, the location depends on the configured `root`: if `root` is `./src`, the folder must be `./src/__mocks__` (docs).
- Vitest setup file:

```ts
// setup-vitest.ts
import '@testing-library/jest-dom/vitest'
import { vi } from 'vitest'
vi.mock('zustand')
```

- Vitest needs `afterEach`, `vi`, `describe`, `test`, `expect` imported explicitly unless `globals: true` is set (docs).

## The reset mock

The docs' version is written for Jest (`jest.requireActual`). On Vitest the docs say to load the real module with `await vi.importActual` instead. Core idea, adapted:

```ts
// __mocks__/zustand.ts
import { act } from '@testing-library/react'
import type * as ZustandTypes from 'zustand'
import { afterEach, vi } from 'vitest'

export * from 'zustand'

const { create: actualCreate, createStore: actualCreateStore } =
  await vi.importActual<typeof ZustandTypes>('zustand')

export const storeResetFns = new Set<() => void>()

const register = <S extends { getInitialState: () => unknown; setState: (s: never, r: true) => void }>(store: S) => {
  const initial = store.getInitialState()
  storeResetFns.add(() => store.setState(initial as never, true))
  return store
}

export const create = (<T>(fn?: ZustandTypes.StateCreator<T>) =>
  typeof fn === 'function'
    ? register(actualCreate(fn))
    : (f: ZustandTypes.StateCreator<T>) => register(actualCreate(f))) as typeof ZustandTypes.create

export const createStore = (<T>(fn?: ZustandTypes.StateCreator<T>) =>
  typeof fn === 'function'
    ? register(actualCreateStore(fn))
    : (f: ZustandTypes.StateCreator<T>) => register(actualCreateStore(f))) as typeof ZustandTypes.createStore

afterEach(() => {
  act(() => storeResetFns.forEach((reset) => reset()))
})
```

This adapts the docs' Jest example to Vitest and has not been run against this codebase — compile it and run one test before relying on it. Resetting uses `setState(initialState, true)`; in v5 TypeScript the replace flag needs a complete state object.

## Testing a component

Use the real hook inside the component; the mock resets state between tests.

```tsx
render(<Counter />)
await user.click(screen.getByRole('button', { name: /one up/i }))
expect(screen.getByText('2')).toBeInTheDocument()
```

## Testing a store directly

```ts
const { actions } = useCartStore.getState()
actions.add(10)
expect(useCartStore.getState().items).toEqual([{ productId: 10, qty: 1 }])
```

(Export a `getCartState` helper or test through the exported hooks if the store object itself is not exported.)

## Provider-based stores (Next.js)

Create a fresh store per test and inject it; no mock needed (docs):

```tsx
const store = createCounterStore()
render(<Counter />, {
  wrapper: ({ children }) => (
    <CounterStoreContext.Provider value={store}>{children}</CounterStoreContext.Provider>
  ),
})
expect(store.getState().count).toBe(1)
```

Share the store definition in one file so the global and context versions use the same logic.

## Persisted stores

Saved state in jsdom's `localStorage` can also carry over between tests in the same file. Clear it in `afterEach` (`localStorage.clear()`). This is not covered by the Zustand testing page.

## Sources

- https://zustand.docs.pmnd.rs/learn/guides/testing.html
