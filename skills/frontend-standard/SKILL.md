---
name: frontend-standard
description: "Read-FIRST dispatcher for any frontend work. Detects which framework (React+Vite vs Next.js) and which UI library (MUI vs shadcn/ui) a project uses, then points you at the matching framework skill and theme skill. Use this before writing any component, feature, form, hook, or route — and whenever you're unsure which theme or framework skill applies. Covers: the stack-detection procedure (explicit declaration first, package.json auto-detect fallback), the dispatch table for every combination, and which cross-cutting skills are framework-specific, UI-specific, or neutral."
---

# Frontend Standard — Detect the Stack, Then Dispatch

This is the **read-first** skill for all frontend work. It owns **no** framework or UI-library rules itself. Its only job: figure out which stack this project runs on, then send you to the right skills. Every cross-cutting frontend skill (`feature-architecture`, `tanstack-form`, `tanstack-query`, `frontend-filter-pattern`) delegates stack detection here instead of restating it.

A repo with a `pubspec.yaml` and no `package.json` is a mobile (Flutter) app, not a web frontend: do not use this skill there; read `flutter-app-standard` (resolve it from the repo folder) instead.

---

## The Two Axes

A project is one framework **and** one UI library — the two are independent:

| Axis | Options | Skill that owns the rules |
|---|---|---|
| **Framework** | React + Vite · Next.js (App Router) | `react-standard` · `nextjs-standard` |
| **UI library** | MUI · shadcn/ui | `frontend-theme-mui` · `frontend-theme-shadcn` |

---

## Stack Detection Procedure

Do this **before writing any code**. Prefer the cheapest unambiguous signal.

### 1. Explicit declaration (primary — check first)

If the project's `AGENTS.md` or `CLAUDE.md` (or a `README`) declares the stack, trust it:

```
Stack: Next.js + shadcn
```

One line, zero ambiguity. If present, skip auto-detection.

With several frontend roles in `AGENTS.md` (for example `frontend` and `admin-frontend`), the declaration belongs to the role: use that role's `stack:` key in `repos:`. The top-level `Stack:` line applies only when the project has one frontend role; with several roles and no `stack:` on yours, ignore the top-level line and auto-detect from your role's `package.json`.

### 2. Auto-detect from the project (fallback)

Read `package.json` and check for marker files:

**Framework**
| Signal | → Framework | Skill |
|---|---|---|
| `next` in `dependencies` | Next.js | `nextjs-standard` |
| `vite` + `@tanstack/react-router` | React + Vite | `react-standard` |
| `vite` alone (no TanStack Router) | React + Vite | `react-standard` |

**UI library**
| Signal | → UI library | Skill |
|---|---|---|
| `@mui/material` in deps | MUI | `frontend-theme-mui` |
| `components.json` at project root | shadcn/ui | `frontend-theme-shadcn` |
| `tailwindcss` + `@radix-ui/*` deps (no `@mui/material`) | shadcn/ui | `frontend-theme-shadcn` |

> A `components.json` at the root is shadcn's own config file and is the strongest shadcn signal — check for it first. `@mui/material` and shadcn are mutually exclusive in practice; if you somehow see both, ask the user which is authoritative.

### 3. Still unsure?

Ask the user: "Is this project React+Vite or Next.js? MUI or shadcn?" Don't guess when both signals are weak — the wrong theme skill produces code that won't compile.

---

## Dispatch Table

After detection, read the framework skill **and** the theme skill for the combination:

| Framework | UI | Read these |
|---|---|---|
| React + Vite | MUI | `react-standard` + `frontend-theme-mui` |
| React + Vite | shadcn | `react-standard` + `frontend-theme-shadcn` |
| Next.js | MUI | `nextjs-standard` + `frontend-theme-mui` |
| Next.js | shadcn | `nextjs-standard` + `frontend-theme-shadcn` |

Then read `feature-architecture` for folder layout, and the specialist skills (`tanstack-query`, `tanstack-form`, etc.) for each layer. On Next.js, add **`nextjs-server-actions`** for every write path. For state shared between distant components that is neither server data nor in the URL (cart, selection, wizard progress), read **`zustand-store`**.

---

## Which Skills Are Framework-Specific, UI-Specific, or Neutral

This tells you what changes when the stack changes — so you know what to re-read.

**Framework-specific** (differ between Vite and Next.js — read the matched framework skill):
- Project setup / scaffolding
- Routing — `react-tanstack-router` (Vite) vs Next App Router (`nextjs-standard`)
- Provider composition / app entry
- Data fetching entry points (client-only vs server components)
- i18n library — `react-i18next` (Vite) vs `next-intl` (Next.js), both dispatched from `frontend-i18n`

**UI-library-specific** (differ between MUI and shadcn — read the matched theme skill):
- All component tags, styling (`sx` vs Tailwind `className`), tokens, dark mode
- The `App*` TanStack Form field components (`references/form-composition.md` in each theme skill)
- The data-table implementation — `material-react-table` (MUI) vs the shadcn TanStack-Table wrapper (`frontend-theme-shadcn`)
- Shared UI primitives (`SectionCard`, `InfoRow`, dialogs, skeletons)

**Conditional — the data-fetching layer** (depends on the project, not just the framework):
- Vite projects always use **TanStack Query** → read `tanstack-query`.
- Next.js projects have a choice for **reads**: **native** (Server Components, *no* TanStack Query) or **TanStack Query on client components**. Detect via `@tanstack/react-query` in `package.json` — **absent on a Next.js app ⇒ native only; do not add TanStack Query or read `tanstack-query`.** See `nextjs-standard` → "Data Fetching".

**The mutation layer** — this one *is* framework-specific and has no fallback:
- Vite → `useMutation` / `mutate` → read `tanstack-query`.
- Next.js → **Server Actions with `next-safe-action` + Zod** → read **`nextjs-server-actions`**, regardless of whether TanStack Query is present.

**Split by framework, one skill** — `frontend-i18n` owns the conventions (key naming, both-locale-files, the Zod schema factory) but the **library differs**: `react-i18next` on Vite, `next-intl` on Next.js. Read its SKILL.md, then the reference file matching the detected framework. Don't carry i18next syntax into a Next.js project — interpolation and plural syntax differ and fail silently.

**Neutral** (identical regardless of stack — read the skill as-is):
- `feature-architecture` — folder layout, build order, layer flow
- `tanstack-form` — `useAppForm`, validators, `withForm`/`FormGroup` logic (the field *components* it renders are UI-specific)
- `frontend-filter-pattern` — URL-as-source-of-truth logic
- `zustand-store` — when a store is the right tool for shared client state, and how to write one (only its per-request provider, in `references/nextjs.md`, is Next.js-specific)

> Rule of thumb: **logic is neutral, presentation is UI-specific, plumbing is framework-specific.** When a skill needs a component tag or a route file, it defers to the matched theme/framework skill rather than hardcoding MUI or Vite.
