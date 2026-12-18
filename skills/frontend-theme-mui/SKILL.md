---
name: frontend-theme-mui
description: "MUI component usage for projects on Material UI 7 or 9 — theme configuration, color palette, typography, dark/light mode, sx prop, Grid/Stack layout, icons, and shared UI building blocks. Contains a version router: read the installed @mui/material major, then the matching references/v7.md or references/v9.md before writing code. Use this when working with Stack, Grid, Typography, Paper, Button, Link, sx prop, icons, colors, spacing, component styling, theme overrides, or shared components (SectionCard, InfoRow). Other frontend-* skills delegate all UI-library-specific rules here rather than restating them — if a project uses another UI library, a frontend-theme-<library> skill replaces this one."
---

# MUI — Project Theme & Component Guide (v7 and v9)

This is the **UI-library-specific** skill for this project. Every other `frontend-*` skill treats UI-component rules (Grid system, style props, icon library, component defaults) as owned here, not duplicated inline — they just say "see the project's theme skill" and name this one. If this codebase ever moves off MUI, this is the one skill that gets swapped for a `frontend-theme-<other-library>` equivalent; the rest of the frontend skills shouldn't need to change.

## Version Router — Read First

This skill supports MUI **7** and **9**. The installed major decides which rules apply; never assume one.

1. Take the major from `Resolved Stack` in `00-brief.md` when it exists. Otherwise read `version` in `node_modules/@mui/material/package.json`, looking in the package and in the workspace root (dependencies are often hoisted). With no `node_modules`, take the lowest major in the range declared in `package.json` (`^7.3.1` means 7).
2. Read the matching file **before writing any MUI code**:

| Installed major | Read |
|---|---|
| 7 | `references/v7.md` |
| 9 | `references/v9.md` |
| anything else (5, 6, 8, 10+) | Stop. Report "MUI <version> is not covered by this skill", run `scripts/mui-probe.sh <project-dir>` to see what that install accepts, and ask which rules to follow. |

3. To check a rule against the installed MUI instead of trusting prose, run `bash <plugin-root>/skills/frontend-theme-mui/scripts/mui-probe.sh <project-dir>` with `<project-dir>` as an absolute path (a path relative to a shell inside `frontend/` printed bogus mismatches in a dry run). Exit 0 means the installed MUI behaves as `v7.md`/`v9.md` document; exit 1 means the docs are out of date for that version (report it); exit 3 means an uncovered major.
4. The other files in `references/` are version-neutral unless a note says otherwise. Where they mention a version, `v7.md` / `v9.md` is the authority.
5. A project's `conventions:` in `AGENTS.md` and its existing code outrank this skill. Do not rewrite existing code to another MUI version's style as a side effect of a task.

---

## Installation

`bun add @mui/material @emotion/react @emotion/styled @mui/icons-material`

For a **new** project, give both MUI packages the same major (`^9` for both, or `^7` for both). For an **existing** project, never change the MUI major as a side effect of a task; install what `package.json` already declares. `@emotion/react` and `@emotion/styled` are required peer deps. Icons must match the MUI major, so always install together. Browse icons at https://mui.com/material-ui/material-icons/

---

## Reference Map — Read When You Need It

| Task | Read |
|---|---|
| Stack (flex layout) or Grid v2 | `references/layout.md` |
| Typography, Paper, Button, Link | `references/components.md` |
| Icons: install, import, variants | `references/icons.md` |
| Motion: transitions, reduced motion, `motion` package | `references/motion.md` |
| Effects: shadow, blur, gradient, transparency, radius | `references/effects.md` |
| `sx` prop — why, responsive, theme tokens | `references/sx-prop.md` |
| Page header, hero, card grid, sticky footer | `references/page-patterns.md` |
| `ThemeProvider` / `SnackbarContext` implementation | `references/contexts.md` |
| TanStack Start: providers in `__root.tsx`, Emotion cache, dark mode without a flash or a hydration mismatch | `references/start.md` |
| `App*` TanStack Form field components (`AppTextField`, `AppSwitch`, `AppSubmitButton`, ...) | `references/form-composition.md` |
| Version rules: which props exist, what to avoid | `references/v7.md` or `references/v9.md` (see Version Router) |
| Check a rule against the installed MUI | `scripts/mui-probe.sh <project-dir>` |

---

## Project Color Palette

> **Starter palette — not a rule.** These values come from one product's admin app. If the project already has a theme (search for `createTheme(` or `theme.config.ts`), its values win: do not overwrite them with this table and do not copy this palette into a project that has its own brand. Use the table only when a project has no theme yet.

Reference via `sx={{ color: 'primary.main' }}` or `theme.palette.xxx`:

| Token | Value | Use |
|---|---|---|
| `primary.main` | `#027BC5` | Primary actions, headers |
| `primary.dark` | `#015A94` | Hover/active state |
| `secondary.main` | `#CE1126` | Destructive, secondary accent |
| `success.main` | `#059669` | Success state |
| `warning.main` | `#D97706` | Warning state |
| `error.main` | `#DC2626` | Error state |

Backgrounds — Light: `background.default: #F8FAFC`, `background.paper: #FFFFFF`, `divider: #E2E8F0`, `text.primary: #1E293B`, `text.secondary: #64748B`

Backgrounds — Dark: `background.default: #0F172A`, `background.paper: #1E293B`, `divider: #334155`

---

## Project Typography Scale

Font stack: `'Noto Sans Lao', 'Noto Sans', 'Phetsarath OT', 'Saysettha OT', sans-serif`

| Variant | Size | Weight | Use |
|---|---|---|---|
| `h1` | 32px | 700 | Page titles (rare) |
| `h4` | 20px | 600 | Form headings |
| `h6` | 16px | 600 | Card/section headings |
| `body1` | 15px | 400 | Main body text |
| `body2` | 14px | 400 | Secondary text |
| `caption` | 13px | 500 | Labels in InfoRow |
| `overline` | 12px | 600 | Uppercase section labels |
| `button` | 15px | 500 | Button text (no uppercase) |

---

## Project Component Defaults

- `MuiButton`: `borderRadius: 8px`, `disableElevation: true`, no text-transform uppercase
- `MuiTextField`: `size: 'small'`, `borderRadius: 6px`
- `MuiCard`: `borderRadius: 8px`, subtle shadow
- `MuiChip`: `borderRadius: 4px`
- Spacing base: `theme.spacing(1) === '8px'`

Edit: `src/core/config/theme.config.ts`

---

## Dark/Light Mode Toggle

```tsx
import { useTheme } from '@/core/context/ThemeContext'

function ThemeToggle() {
  const { mode, toggleTheme } = useTheme()
  return (
    <IconButton onClick={toggleTheme}>
      {mode === 'dark' ? <LightModeIcon /> : <DarkModeIcon />}
    </IconButton>
  )
}
```

Mode persists in `localStorage` under `'admin-theme-mode'`.

---

## Provider Setup

Wrap app in `main.tsx` in this order (React SPA on Vite; **on TanStack Start use `references/start.md`**: there is no `main.tsx`, and a `ThemeProvider` that reads `localStorage` while rendering fails on the server):

```tsx
<QueryClientProvider client={queryClient}>
  <ThemeProvider>        {/* MUI theme + CssBaseline + LocalizationProvider */}
    <AuthProvider>
      <SnackbarProvider>
        <ConfirmDialogProvider>
          <RouterProvider router={router} />
        </ConfirmDialogProvider>
      </SnackbarProvider>
    </AuthProvider>
  </ThemeProvider>
</QueryClientProvider>
```

`ThemeProvider` includes MUI's `LocalizationProvider` with Day.js — date pickers work without extra setup.

---

## Shared Components

### SectionCard

Card with icon, title, and divider — used in detail pages to group related fields.

```tsx
import { SectionCard } from '@/shared/components'

<SectionCard icon={<InfoIcon />} title="Basic Information" iconColor="primary.main">
  <InfoRow label="Name" value={item.name} />
  <InfoRow label="Status" value={item.status} />
</SectionCard>

{/* Raw children — not wrapped in List */}
<SectionCard icon={<AttachFileIcon />} title="Attachments" rawChildren>
  <Button href={item.fileUrl}>Download</Button>
</SectionCard>
```

Hover: border changes to `primary.main`, shadow lifts.

### InfoRow

Label + value pair inside `SectionCard`:

```tsx
import { InfoRow } from '@/shared/components'

<InfoRow label="Serial Number" value={item.serialNumber} />
<InfoRow label="Status" value={null} />                        // shows '–' for null/undefined
<InfoRow label="Actions" value={<Button>Edit</Button>} />      // accepts ReactNode
```

Labels: `caption` variant, uppercase, `text.secondary`. Values: `body1`, `text.primary`.
