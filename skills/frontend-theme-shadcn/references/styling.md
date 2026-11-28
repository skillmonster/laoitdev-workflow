# Styling — `cn()` and `class-variance-authority`

There is **no `sx` prop** in shadcn (that's MUI). All styling is Tailwind utility classes on `className`.

## `cn()` — merge & condition classes

`cn()` (created by `shadcn init` at `@/lib/utils`) is `clsx` + `tailwind-merge`: it concatenates conditional classes and resolves Tailwind conflicts (the last conflicting utility wins).

```tsx
import { cn } from '@/lib/utils'

// conditional
<div className={cn('rounded-md border p-4', isActive && 'border-primary bg-primary/5')} />

// override-safe merge — p-2 wins over the base p-4, no specificity war
<Card className={cn('p-4', className)} />   // caller can pass p-2 and it takes effect
```

Always route a component's incoming `className` prop through `cn()` so callers can override cleanly.

## `class-variance-authority` (cva) — typed variants

shadcn components define their visual variants with cva. Prefer the component's own `variant`/`size` props over ad-hoc classes for consistency:

```tsx
<Button variant="destructive" size="sm" />
<Button variant="outline" />
<Button variant="ghost" size="icon"><Trash2 /></Button>
```

When you build a **new** shared component with multiple looks, define variants with cva rather than branching on booleans:

```tsx
import { cva, type VariantProps } from 'class-variance-authority'

const badge = cva('inline-flex items-center rounded-md px-2 py-0.5 text-xs font-medium', {
  variants: {
    tone: {
      neutral: 'bg-muted text-muted-foreground',
      success: 'bg-success/15 text-success',
      danger: 'bg-destructive/15 text-destructive',
    },
  },
  defaultVariants: { tone: 'neutral' },
})

export function StatusBadge({ tone, className, ...props }:
  VariantProps<typeof badge> & React.HTMLAttributes<HTMLSpanElement>) {
  return <span className={cn(badge({ tone }), className)} {...props} />
}
```

## Rules

- **Reference tokens, not raw colors.** Use `bg-primary`, `text-muted-foreground`, `border-border` — never `bg-[#027BC5]` or `text-gray-500`. This keeps dark mode and rebranding automatic (see `references/tokens.md`).
- **Responsive** via Tailwind breakpoints: `className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3"`.
- **Don't reach into shadcn component internals** with deep selectors. If you need a different look, pass `className` (merged via `cn`) or edit the component source in `src/components/ui/` (you own it).
- **Arbitrary values** (`w-[137px]`) are a last resort — prefer the spacing scale (`w-32`, `gap-4`).
