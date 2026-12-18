---
name: frontend-theme-shadcn
description: "shadcn/ui component usage (Radix or Base UI variant, Tailwind v4), Tailwind styling, CSS-variable design tokens, dark mode, the App* TanStack Form field components, the TanStack-Table data-table wrapper, and shared UI building blocks — this project's UI-library implementation when it uses shadcn/ui. Use this when working with shadcn components (Button, Input, Select, Dialog, Table, Card…), Tailwind classes, the cn() helper, className styling, CSS-variable theme tokens, dark/light mode, icons (lucide-react), or shared components (SectionCard, InfoRow). Other frontend-* skills delegate all UI-library-specific rules here rather than restating them — this is the shadcn counterpart of frontend-theme-mui; a project uses one or the other, never both."
---

# shadcn/ui — Project Theme & Component Guide

This is the **UI-library-specific** skill for projects on shadcn/ui. Every other `frontend-*` skill treats UI-component rules (which components, styling, tokens, icons, form fields, tables) as owned here, not duplicated inline. This is the **counterpart to `frontend-theme-mui`** — a project uses one or the other. Confirm the choice via `frontend-standard` detection (`components.json` at root ⇒ shadcn).

> shadcn is not a dependency you version-pin — it's a CLI that **copies component source into your repo** (`src/components/ui/`). You own and can edit that code. Primitives are Radix UI or Base UI depending on the project (see Variant Router); styling is Tailwind CSS v4.

## Variant Router — Read First

shadcn projects differ in two ways this skill depends on. Resolve both before writing UI code (use `Resolved Stack` in `00-brief.md` when it exists).

**1. Primitive library: Radix or Base UI.** Read `style` in `components.json`, then confirm with the import at the top of the project's `components/ui/button.tsx` (folder from the `ui` alias). **The import wins** when they disagree.

| `components/ui/button.tsx` imports | Variant | Read |
|---|---|---|
| `@radix-ui/react-slot` or `radix-ui` | Radix | `references/radix.md` |
| `@base-ui/react/*` | Base UI | `references/base-ui.md` |
| neither (hand-written with `cva` only) | hand-rolled | Neither file applies. Read the component you are about to use and follow its props; do not add `asChild` or `render` unless it accepts them. |

`style` is only a hint: `new-york` or `default` usually means Radix, `base-*` (for example `base-nova`) usually means Base UI. A real project has `style: "base-nova"` and a hand-written button, so trust the import.

**2. Tailwind major.** `"tailwind": { "config": "" }` in `components.json` together with `@import "tailwindcss"` in the CSS file means Tailwind v4, which this skill covers. A non-empty `config` path (a `tailwind.config.*` file) means Tailwind v3: **not covered**. Stop and report it.

Code in the repo (its own `components/ui/*.tsx`) outranks this skill, and a project's `conventions:` outrank both. Snippets in `references/` other than the variant files use the Radix shape (`asChild`); on Base UI translate them with `references/base-ui.md`.

---

## Installation

```
bunx shadcn@latest init        # creates components.json, globals.css tokens, cn()
bunx shadcn@latest add button input select dialog table card form   # add components as needed
```

Icons: **lucide-react** (`bun add lucide-react`) — the default shadcn icon set. Browse at https://lucide.dev

Never `bun add` a shadcn "component package" — there isn't one. Always `bunx shadcn@latest add <name>`, which drops editable source into `src/components/ui/`.

---

## Reference Map — Read When You Need It

| Task | Read |
|---|---|
| Layout (flex/grid via Tailwind), spacing | `references/layout.md` |
| Core components (Button, Input, Select, Card, Dialog…) | `references/components.md` |
| `cn()` helper, `class-variance-authority` variants | `references/styling.md` |
| CSS-variable tokens, adding/overriding theme colors | `references/tokens.md` |
| Dark mode: `next-themes` (Next.js), a small provider (Vite SPA), a script in `<head>` (TanStack Start) | `references/dark-mode.md` |
| Motion: overlays, transitions, reduced motion, `motion` package | `references/motion.md` |
| Effects: shadow, blur, gradient, transparency, radius | `references/effects.md` |
| `App*` TanStack Form field components | `references/form-composition.md` |
| Data table (TanStack Table + shadcn `<Table>`) | `references/data-table.md` |
| Radix variant: `asChild`, string Select values, `data-[state]` styling | `references/radix.md` |
| Base UI variant: `render` prop, `data-open`/`data-closed` styling | `references/base-ui.md` |

---

## Styling Model — Tailwind + `cn()`

All styling is Tailwind utility classes on `className`. There is **no `sx` prop** (that's MUI). Merge/condition classes with `cn()` (clsx + tailwind-merge):

```tsx
import { cn } from '@/lib/utils'

<div className={cn('flex items-center justify-between gap-2', isActive && 'bg-primary text-primary-foreground')} />
```

Component variants use `class-variance-authority` (cva) — the shadcn components already define their own `variant`/`size` props. Prefer those props over ad-hoc classes for consistency.

---

## Design Tokens — CSS Variables

shadcn tokens are CSS variables in `globals.css` (hex or oklch values; Tailwind v4 maps them with `@theme inline`), referenced by semantic Tailwind color names (`bg-background`, `text-foreground`, `border-border`, `bg-primary`…). Change the theme by editing the variables, not the components.

| Token (Tailwind class) | CSS var | Use |
|---|---|---|
| `bg-primary` / `text-primary-foreground` | `--primary` | Primary actions, headers |
| `bg-secondary` | `--secondary` | Secondary surfaces |
| `bg-destructive` | `--destructive` | Destructive actions |
| `bg-muted` / `text-muted-foreground` | `--muted` | Subtle backgrounds, secondary text |
| `bg-card` / `text-card-foreground` | `--card` | Card surfaces |
| `border-border` | `--border` | Borders/dividers |
| `ring-ring` | `--ring` | Focus rings |

Light and dark values both live in `globals.css` (`:root` and `.dark`). Edit there to rebrand — see `references/tokens.md`.

---

## Dark / Light Mode

Class-based via **`next-themes`** (Next.js), a small provider (Vite SPA), or a script in `<head>` plus a hydration-safe provider (TanStack Start). The `.dark` class on `<html>` flips every CSS-variable token at once.

```tsx
'use client'
import { useTheme } from 'next-themes'
import { Moon, Sun } from 'lucide-react'
import { Button } from '@/components/ui/button'

export function ThemeToggle() {
  const { theme, setTheme } = useTheme()
  return (
    <Button variant="ghost" size="icon" onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}>
      {theme === 'dark' ? <Sun /> : <Moon />}
    </Button>
  )
}
```

Wrap the app in `<ThemeProvider attribute="class" defaultTheme="system">`. Full setup in `references/dark-mode.md`.

---

## Components — What to Use

Import shadcn components from `@/components/ui/*`. They're in your repo — read the source when unsure.

```tsx
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog'
```

Common mappings from an MUI mental model:

| Need | shadcn |
|---|---|
| Flex/stack layout | `<div className="flex gap-2">` (no `Stack`) |
| Grid | `<div className="grid grid-cols-12 gap-4">` (no `Grid` component) |
| Typography | Tailwind classes (`text-lg font-semibold`) — no `Typography` component |
| Surface/paper | `<Card>` |
| Button | `<Button variant="…" size="…">` |
| Icon | `lucide-react` components (`<Edit />`, `<Trash2 />`) |
| Toast/snackbar | `sonner` (`bunx shadcn@latest add sonner`) → `toast()` |
| Confirm dialog | `<AlertDialog>` |

See `references/components.md` for full usage and `references/layout.md` for layout patterns.

---

## Forms — `App*` field components (TanStack Form)

TanStack Form logic is owned by the **`tanstack-form`** skill and is UI-neutral. This skill owns the **shadcn implementation** of the registered `App*` field components — they wrap shadcn's `<Input>`, `<Select>`, `<Popover>`+`<Calendar>`, `<Switch>`, etc., and are registered once via `createFormHook` in `src/shared/components/form/`.

Field-component names stay the same as the MUI theme (`TextField`, `Select`, `Autocomplete`, `DatePicker`, `Checkbox`, `Switch`, `SubmitButton`, …) so feature code written against `tanstack-form` doesn't change when the UI library does — only the underlying rendering differs. Setup and each component's shadcn implementation: `references/form-composition.md`.

---

## Data Tables — TanStack Table + shadcn `<Table>`

shadcn has **no `MaterialReactTable`**. The data-table pattern is `@tanstack/react-table` rendered through shadcn's `<Table>` primitives, wrapped in a shared `DataTable` at `@/shared/components/DataTable` with **server-side (manual) pagination** — same contract as the MUI project (`columns`, `data`, `rowCount`, `page`, `pageSize`, `onPageChange`, `onPageSizeChange`).

This replaces the `material-react-table` skill for shadcn projects. Never use a plain `<table>` or client-side pagination. Full column defs, row actions, and selection wiring: `references/data-table.md`.

---

## Shared Components

Same shared primitives as the MUI project, implemented with shadcn:

### SectionCard
Card with icon + title used to group fields on detail pages.

```tsx
import { SectionCard } from '@/shared/components'

<SectionCard icon={<Info />} title="Basic Information">
  <InfoRow label="Name" value={item.name} />
  <InfoRow label="Status" value={item.status} />
</SectionCard>
```

### InfoRow
Label + value pair inside `SectionCard`; shows `–` for null/undefined. Labels use `text-muted-foreground text-xs uppercase`; values use `text-foreground`.

```tsx
<InfoRow label="Serial Number" value={item.serialNumber} />
<InfoRow label="Actions" value={<Button size="sm">Edit</Button>} />
```

The public API of these shared components matches `frontend-theme-mui` so feature code is portable — only the internal markup is shadcn.
