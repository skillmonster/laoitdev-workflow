# Design Tokens — CSS Variables (Tailwind v4)

shadcn's theme is a set of CSS variables in the app's CSS file, surfaced as semantic Tailwind utilities (`bg-primary`, `text-foreground`, …). **Rebrand by editing the variables, never by hardcoding colors in components.**

This file covers **Tailwind v4** (CSS-first): there is no `tailwind.config` and no HSL-channel convention. Colors are ordinary CSS colors (hex, `oklch(...)`).

## Where tokens live

In the CSS file named by `components.json` → `tailwind.css` (commonly `src/app/globals.css`). Real projects use one of two shapes. Follow whichever the project already has.

**A. `:root` + `.dark` + `@theme inline`** (shadcn default; light and dark)

```css
@import "tailwindcss";
@import "tw-animate-css";
@custom-variant dark (&:is(.dark *));

:root {
  --background: #f7fbfe;
  --foreground: #101527;
  --primary: #2b8fc6;
  --primary-foreground: #ffffff;
  --destructive: oklch(0.577 0.245 27.325);
  --border: #d4e8f5;
  --ring: #61b2dc;
  --radius: 0.5rem;
}

.dark {
  --background: #101527;
  --foreground: #f7fbfe;
  /* …dark value for every token */
}

@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-primary: var(--primary);
  /* one `--color-<name>: var(--<name>)` line per token */
}
```

**B. Single `@theme` block** (no dark mode)

```css
@import 'tailwindcss';

@theme {
  --color-background: #0f1419;
  --color-foreground: #f4f4f5;
  --color-primary: #2563eb;
  --radius: 0.5rem;
}
```

Do not write HSL channel triples (`222.2 84% 4.9%`) here.

## Token → Tailwind class map

| Token | Tailwind classes | Use |
|---|---|---|
| `--background` / `--foreground` | `bg-background` / `text-foreground` | Page base |
| `--card` / `--card-foreground` | `bg-card` / `text-card-foreground` | Card surfaces |
| `--primary` / `--primary-foreground` | `bg-primary` / `text-primary-foreground` | Primary actions, headers |
| `--secondary` | `bg-secondary` | Secondary surfaces |
| `--muted` / `--muted-foreground` | `bg-muted` / `text-muted-foreground` | Subtle bg, secondary text |
| `--destructive` | `bg-destructive` / `text-destructive` | Destructive, errors |
| `--border` | `border-border` | Borders/dividers |
| `--input` | `border-input` | Form control borders |
| `--ring` | `ring-ring` | Focus rings |
| `--radius` | `rounded-*` (derived `--radius-md` etc. where the project defines them) | Corner radius base |

## Which colors to use

Use the project's own brand colors, taken from its existing CSS file or from its sibling UI project's theme. Do not copy a palette from this skill, from another project, or from `frontend-theme-mui`.

## Adding a custom color (for example `success`)

1. Add `--success` and `--success-foreground` to `:root` and `.dark` (shape A) or directly as `--color-success` / `--color-success-foreground` in `@theme` (shape B).
2. Shape A only: expose them to Tailwind in `@theme inline`: `--color-success: var(--success); --color-success-foreground: var(--success-foreground);`
3. Use `bg-success text-success-foreground`.

Do not add a Tailwind config file.

## Radius & typography

- Corner radius scales from `--radius`; change that one variable to reshape the components.
- Set the font in `@theme`/`@theme inline` as `--font-sans: …` and/or on `html` in `@layer base`. Use the project's font stack.
