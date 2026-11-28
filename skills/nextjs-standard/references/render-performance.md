# Rendering Large Collections

> This file is duplicated at `react-standard/references/render-performance.md`.
> A project loads one or the other, never both — but a fix here must be applied there too.

**Contents**
- Overview: when a list is large
- 1. The contract decides the strategy: pagination versus windowing, server first
- 2. Windowing a uniform grid: virtualized grid in a client component
- 3. Cache derived data by array identity: WeakMap and useMemo keys
- 4. Keep measuring hooks React-19-pure: ResizeObserver, no render reads
- 5. `memo`, `useMemo`, `useCallback` — when they pay: rules with examples
- 6. Measure before adding an expensive optimization: measure first, what to record

## Overview

A list page gets slow for one of two reasons: it renders too many DOM nodes, or it re-renders
too much of the tree per interaction. Both are decided when the component is written, not
discovered later — the API contract already tells you which one you are about to build.

The rules that must fire *before* you reach this file live in the Core Invariants:
read the API contract before designing list loading, and make repeated rows `memo` with one
handler from the parent. This file is what you read once you have decided to build the thing.

---

## 1. The contract decides the strategy

Check the endpoint's parameters before writing any loading code.

| What the endpoint accepts | Strategy |
|---|---|
| `offset` + `limit`, or `page` + `size` | Server pagination — `useInfiniteQuery`, one page per request |
| `cursor` / `nextPageToken` | Server pagination, cursor variant |
| **Nothing** — returns the whole collection in one response | Client-side windowing (below) |
| Paginated, but users scroll far enough to accumulate thousands of rows | **Both** — paginate the fetch, window the render |

**Never wrap a page-shaped API around an endpoint that has no page params.** A `useInfiniteQuery`
whose `queryFn` ignores `pageParam` refetches the entire payload for every "next page" forever,
and the accumulated `data.pages` array grows a duplicate copy each time. If the endpoint has no
paging, say so explicitly in a comment and window on the client instead.

**Verify, don't assume, in both directions.** Assuming paging exists produces the dead loader
above. Assuming it does not exist produces a client that downloads a 10 MB payload on every visit.

### On the App Router, prefer paging on the server

A Server Component can read `searchParams` and fetch exactly one page, so the collection never
crosses the network to the browser at all. Reach for that before any client-side technique:
the fastest list is the one whose rows were never serialized into the RSC payload.

Everything below this line is client-only — `useWindowedGrid` reads `window` and `ResizeObserver`,
so the component holding it needs `'use client'`. Use it when the endpoint genuinely returns the
whole collection *and* the list must filter or sort interactively without a round trip. If the
list is read-only, paginate on the server and skip the hook entirely.

---

## 2. Windowing a uniform grid

Use this when every card is the same size and the page scrolls with the window. For rows of
varying height, or a container with its own `overflow`, reach for a maintained virtualization
library instead — the arithmetic below assumes a uniform grid.

**The hook owns `columns` AND `gap`.** It measures the *container*; CSS utility breakpoints
(`grid-cols-*`, `@media`) measure the *viewport*. On any page with a sidebar those two disagree,
the computed row height is wrong, and the spacer padding drifts. Set `gridTemplateColumns` and
`gap` from the hook's return values — never from breakpoint classes.

```ts
'use client';

import { useCallback, useEffect, useMemo, useRef, useState, type RefObject } from 'react';

/** Columns and gap resolve from CONTAINER width, not viewport width. */
const BREAKPOINTS = [
  { minWidth: 1280, columns: 6, gap: 16 },
  { minWidth: 1024, columns: 5, gap: 16 },
  { minWidth: 768, columns: 4, gap: 8 },
  { minWidth: 0, columns: 3, gap: 8 },
];

/** Card height ÷ width. 4/3 means each card is a 3:4 portrait. */
const CARD_ASPECT_RATIO = 4 / 3;

interface UseWindowedGridOptions {
  /** Rows rendered beyond the viewport, above and below. */
  overscanRows?: number;
  aspectRatio?: number;
}

export interface WindowedGridResult<T> {
  containerRef: RefObject<HTMLDivElement | null>;
  visibleItems: T[];
  /** Index of visibleItems[0] in the source array. */
  startIndex: number;
  paddingTop: number;
  paddingBottom: number;
  columns: number;
  gap: number;
}

function resolveLayout(width: number) {
  return (
    BREAKPOINTS.find((b) => width >= b.minWidth) ?? BREAKPOINTS[BREAKPOINTS.length - 1]
  );
}

export function useWindowedGrid<T>(
  items: T[],
  options: UseWindowedGridOptions = {},
): WindowedGridResult<T> {
  const { overscanRows = 3, aspectRatio = CARD_ASPECT_RATIO } = options;

  const containerRef = useRef<HTMLDivElement | null>(null);
  const [containerWidth, setContainerWidth] = useState(0);
  const [viewport, setViewport] = useState({ scrollY: 0, height: 0, containerTop: 0 });
  const frameRef = useRef<number | null>(null);

  const syncViewport = useCallback(() => {
    // Layout is read HERE — inside an event handler, outside render,
    // and outside the setState updater (React may run an updater more than once).
    const el = containerRef.current;
    const scrollY = window.scrollY;
    const height = window.innerHeight;
    const measuredTop = el ? el.getBoundingClientRect().top + scrollY : null;

    setViewport((prev) => {
      const containerTop = measuredTop ?? prev.containerTop;
      if (
        prev.scrollY === scrollY &&
        prev.height === height &&
        prev.containerTop === containerTop
      ) {
        return prev; // bail out — no state change, no re-render
      }
      return { scrollY, height, containerTop };
    });
  }, []);

  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const measure = () => {
      setContainerWidth(el.getBoundingClientRect().width);
      // A size change can move the grid's top edge too.
      syncViewport();
    };
    measure();

    const observer = new ResizeObserver(measure);
    observer.observe(el);
    return () => observer.disconnect();
  }, [syncViewport]);

  // At most one recompute per frame while scrolling.
  const handleScroll = useCallback(() => {
    if (frameRef.current !== null) return;
    frameRef.current = requestAnimationFrame(() => {
      frameRef.current = null;
      syncViewport();
    });
  }, [syncViewport]);

  useEffect(() => {
    // First measurement is synchronous: rAF does not fire while the tab is hidden,
    // so a rAF-only path renders an empty grid in a background tab.
    syncViewport();

    window.addEventListener('scroll', handleScroll, { passive: true });
    window.addEventListener('resize', handleScroll, { passive: true });
    document.addEventListener('visibilitychange', syncViewport);

    return () => {
      window.removeEventListener('scroll', handleScroll);
      window.removeEventListener('resize', handleScroll);
      document.removeEventListener('visibilitychange', syncViewport);
      if (frameRef.current !== null) cancelAnimationFrame(frameRef.current);
    };
  }, [handleScroll, syncViewport]);

  return useMemo(() => {
    const { columns, gap } = resolveLayout(containerWidth);
    const totalRows = Math.ceil(items.length / columns);

    // Width not measured yet (first render) — render a few rows so there is something to measure.
    if (containerWidth === 0 || items.length === 0) {
      return {
        containerRef,
        visibleItems: items.slice(0, Math.min(items.length, columns * 4)),
        startIndex: 0,
        paddingTop: 0,
        paddingBottom: 0,
        columns,
        gap,
      };
    }

    const cardWidth = (containerWidth - gap * (columns - 1)) / columns;
    const rowHeight = cardWidth * aspectRatio + gap;

    // Pure arithmetic on state — no DOM access during render.
    const firstVisibleRow = Math.floor((viewport.scrollY - viewport.containerTop) / rowHeight);
    const startRow = Math.max(0, firstVisibleRow - overscanRows);
    const rowsInViewport = Math.ceil(viewport.height / rowHeight);

    const endRow = Math.min(
      totalRows,
      // Math.max guards the case where the grid sits far below the fold:
      // firstVisibleRow goes strongly negative, endRow would too, and slice()
      // would return an empty array — rendering nothing at all.
      Math.max(startRow + 1, firstVisibleRow + rowsInViewport + overscanRows + 1),
    );

    const startIndex = startRow * columns;
    const endIndex = Math.min(items.length, endRow * columns);

    return {
      containerRef,
      visibleItems: items.slice(startIndex, endIndex),
      startIndex,
      paddingTop: startRow * rowHeight,
      paddingBottom: Math.max(0, (totalRows - endRow) * rowHeight),
      columns,
      gap,
    };
  }, [items, containerWidth, viewport, overscanRows, aspectRatio]);
}
```

Consuming it — one handler for every row, so the `memo` on the row component holds:

```tsx
import { memo, useCallback } from 'react';

interface ProductGridProps {
  products: Product[];
  onSelect: (product: Product) => void;
}

export function ProductGrid({ products, onSelect }: ProductGridProps) {
  const { containerRef, visibleItems, paddingTop, paddingBottom, columns, gap } =
    useWindowedGrid<Product>(products);

  // One stable handler shared by every card. A closure per card would
  // give each one a new prop identity and defeat memo entirely.
  const handleSelect = useCallback((product: Product) => onSelect(product), [onSelect]);

  return (
    <div
      ref={containerRef}
      data-grid
      style={{
        display: 'grid',
        gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`,
        gap,
        paddingTop,
        paddingBottom,
      }}
    >
      {visibleItems.map((product) => (
        <ProductCard key={product.id} product={product} onSelect={handleSelect} />
      ))}
    </div>
  );
}

interface ProductCardProps {
  product: Product;
  /** Takes the item back, so the parent can pass one handler to every row. */
  onSelect: (product: Product) => void;
}

function ProductCardComponent({ product, onSelect }: ProductCardProps) {
  const handleClick = useCallback(() => onSelect(product), [onSelect, product]);
  return <button onClick={handleClick}>{product.name}</button>;
}

export const ProductCard = memo(ProductCardComponent);
```

### Verifying it works

Rendered node count must stay flat as the dataset grows, and document height must not change
when you scroll. In the console:

```js
// Same number at the top, middle, and bottom of a 3,000-item list.
document.querySelectorAll('[data-grid] > *').length;
// Constant while scrolling — if it changes, the spacer padding is wrong.
document.documentElement.scrollHeight;
```

The first rendered card's top must equal the container's top plus `paddingTop` at every scroll
position. If it drifts, the row height is wrong — usually breakpoint classes fighting the hook.

---

## 3. Cache derived data by array identity

Several components deriving the same thing from the same array each pay full cost. A query
cache hands out the *same array reference* until the data changes, so a `WeakMap` keyed on that
reference gives every consumer one shared result, and lets it be collected when the data does change.

```ts
const cache = new WeakMap<readonly Product[], CategoryCounts>();

export function getCategoryCounts(products: readonly Product[]): CategoryCounts {
  const cached = cache.get(products);
  if (cached) return cached;

  const counts: CategoryCounts = {};
  for (const product of products) {
    const key = product.category?.trim();
    if (!key) continue;
    counts[key] = (counts[key] ?? 0) + 1;
  }

  cache.set(products, counts);
  return counts;
}
```

Same shape for search: build the lowercase text once per dataset instead of calling
`toLowerCase()` on every field of every item on every keystroke.

```ts
const haystackCache = new WeakMap<readonly Product[], string[]>();

function getHaystack(products: readonly Product[]): string[] {
  const cached = haystackCache.get(products);
  if (cached) return cached;
  const haystack = products.map((p) => `${p.name} ${p.category} ${p.sku}`.toLowerCase());
  haystackCache.set(products, haystack);
  return haystack;
}

export function useProductFilter(products: Product[], search?: string): Product[] {
  return useMemo(() => {
    const words = search?.toLowerCase().trim().split(/\s+/).filter(Boolean) ?? [];
    // No criteria — return the SAME array, so downstream memos stay valid.
    if (words.length === 0) return products;

    const haystack = getHaystack(products);
    return products.filter((_, i) => words.every((w) => haystack[i].includes(w)));
  }, [products, search]);
}
```

Two rules this depends on:

- **Return the input array unchanged when nothing is filtered.** `filter()` with an
  always-true predicate returns a new array every render and invalidates every memo downstream.
- **Never default with `?? []` or `|| []` inline.** A fresh `[]` each render breaks both the
  `WeakMap` and any `useMemo` keyed on the array. Hoist one module-level `const EMPTY: T[] = []`
  and return that.

---

## 4. Keep measuring hooks React-19-pure

A hook that reads layout is the easiest place to break render purity. React may call a component
— and a `setState` updater — more than once for a single commit, and StrictMode does so
deliberately in development.

| Rule | Wrong | Right |
|---|---|---|
| No ref writes during render | `ref.current = value` in the body | assign inside `useEffect` |
| No DOM reads during render | `getBoundingClientRect()` inside `useMemo` | read in the event handler, keep the result in state |
| `setState` updaters must be pure | reading `window.scrollY` inside the updater | read before `setState`, pass the value in |

```ts
// WRONG — a ref written during render; the value is torn under concurrent rendering
const authRef = useRef(auth);
authRef.current = auth;

// RIGHT
const authRef = useRef(auth);
useEffect(() => {
  authRef.current = auth;
});
```

The reason to keep a ref at all is to stop an effect from resubscribing: an event listener
registered in `useEffect(..., [auth])` tears down and re-adds on every change. Subscribe once
with `[]` and read the current value through the ref.

---

## 5. `memo`, `useMemo`, `useCallback` — when they pay

All three do one thing: keep a reference stable across renders. That is worth something only
when **something downstream compares that reference**. When nothing does, the hook is pure
overhead — it stores the value, stores the deps, and compares the deps on every render, to skip
work that was usually cheaper than the comparison.

**The predicate: name the consumer.** Before adding one, say who reads the identity — a `memo`'d
child, a dependency array, or a `WeakMap`. If you cannot name one, leave it out.

| Situation | Add it? | Why |
|---|---|---|
| Repeated rows in a list, one handler from the parent | `memo` + `useCallback` | Core Invariant; row count multiplies the saving |
| Value is a dependency of `useEffect` or `useMemo` | `useMemo` | **Correctness**, not speed — an unstable dep re-fires the effect every render |
| Array or object passed to a `memo`'d child | `useMemo` | Without it the child's `memo` never hits |
| Array crossing a hook's return boundary | hoisted `const EMPTY` | See §3 |
| `useCallback` for a prop on a child that is not `memo`'d | no | Nothing compares it |
| `useMemo` around arithmetic, a template string, `.length` | no | Comparing deps costs more than recomputing |
| `memo` on a component receiving `{...}` or `[]` written inline | no | The literal is new each render; `memo` never hits |

Two shapes that look optimized and are not:

```tsx
// The memo is defeated at the call site: both the object literal and the
// per-row closure are new references on every render.
<Row key={r.id} item={r} style={{ padding: 8 }} onSelect={() => select(r)} />

// Stable props — hoist the constant, pass one handler that takes the item back.
<Row key={r.id} item={r} style={ROW_STYLE} onSelect={select} />
```

```tsx
// useCallback with no memoized consumer. A DOM node never compares handler
// identity, so this stores a value and a deps array to buy nothing.
const handleClick = useCallback(() => setOpen(true), []);
return <button onClick={handleClick}>…</button>;
```

**A symptom worth grepping for:** a codebase with many `useCallback`s and almost no `memo` has
memoized nothing — those callbacks have no consumer that compares them. Count both before
adding more. Count dependency arrays too: a callback that feeds one is doing real work even
with no `memo` in sight.

**Finding them is not a reason to sweep them.** An unnecessary `useCallback` costs one stored
function and one deps comparison per render — below anything measurable. Deleting a hundred of
them is a large diff, a real regression risk, and no measurable gain. Remove one when you are
already editing that code for another reason; otherwise leave it, and stop adding new ones.

The exception is a memoization that **claims something false**: a `memo` whose props are
provably new on every render, or a callback whose comment says "for performance" when nothing
compares it. That is not harmless overhead, it is a wrong signal — the next reader trusts it and
builds on it. Either make the claim true (stabilise the props so the `memo` holds) or delete it.

---

## 6. Measure before adding an expensive optimization

Cheap and always-correct — `memo` on repeated rows, a shared derived index, returning the input
array unchanged — needs no justification. Anything that adds a moving part does:
virtualization not implied by the contract, `useDeferredValue`, `useTransition`, a web worker,
an extra cache layer.

For those, produce a number first. Node is enough for pure logic:

```js
// scratch benchmark — real dataset size, real string lengths
const items = Array.from({ length: 3000 }, (_, i) => ({
  name: `Product Name Number ${i} Extended Edition`,
  category: ['tools', 'garden', 'kitchen'][i % 3],
  sku: `${100000 + i}`,
}));

const run = (fn, label) => {
  fn(items, 'warmup');
  const t0 = performance.now();
  for (let r = 0; r < 20; r++) for (const q of ['p', 'pr', 'pro', 'prod']) fn(items, q);
  console.log(`${label}: ${((performance.now() - t0) / 80).toFixed(3)} ms per call`);
};
```

Read the result against a 16 ms frame budget. String filtering over a few thousand rows lands
around a tenth of a millisecond — far below anything a user can perceive, and far below anything
`useDeferredValue` could help with. When the number says the work is already free, the honest
move is to drop the optimization and go looking for the real cost, which is usually node count
or re-render breadth rather than computation.
