---
name: project-scaffold
description: Set up the empty repos of a project once, before the first feature: asks the project-level questions (backend framework, architecture and response standard, database, auth model, roles, frontend framework, UI library, languages), writes them into AGENTS.md, plans the base tasks (Go API on Fiber or Echo with login; TanStack Start or Next.js app with login screen and shell) and runs them through the backend and frontend agents. Use after /project-profile when a role's repo has no go.mod or package.json, or when the user says "new project", "scaffold", "start the backend/frontend from scratch". Never for a repo that already has code.
---

# Project scaffold

One stage per project, between `/project-profile` and the first `/plan-contract`. It turns an empty role into a running app with its plumbing and login, so feature plans (`/plan-be`, `/plan-fe`) never contain scaffold tasks. Do not write application code yourself: the output is `plan-scaffold.md`, then one agent run per task after the user approves it. `docs/handoffs/` means `<folder of AGENTS.md>/docs/handoffs/`.

**Skill lookup** is the one `plan-be` and `plan-fe` use (`bash <plugin-root>/tools/resolve-skill.sh <name> <repo folder>`, nearest copy wins, absolute paths in `skills:`).

## 1. Who gets scaffolded

Read `AGENTS.md` at the workspace root (missing: stop, tell the user to run `/project-profile`). For each role under `repos:`:

| Role | Empty when | Covered |
|---|---|---|
| backend (Go) | its `path` has no `go.mod` | yes: tasks BE-1, BE-2 |
| frontend (TanStack Start or Next.js) | its `path` has no `package.json` | yes: tasks FE-1 to FE-4, the Start or the Next.js set by Q9 |
| mobile (Flutter) | no `pubspec.yaml` | no: the Flutter base is an existing project; say so and leave it out |

A role with a `go.mod` or `package.json` is never touched, even when helpers are missing: the feature plans fill those gaps (`reuse:` lines). No empty role: say "nothing to scaffold" and stop. One empty role is the normal case for a backend-only or frontend-only project; the stage then plans only that role's tasks.

## 2. Ask once

One message, numbered, only the questions of the empty roles, each with a recommended answer worded so that "ok Q1–Q4" accepts it (`-> <answer> (from AGENTS.md | from the toolchain | guess)`). A guess about auth needs an answer that names the number, as the Grill rule says (`plan-contract/references/grill.md`). Nothing else is asked: visual design, naming and shapes are the standards skills' defaults.

Backend role:
- Q1 Backend framework and architecture, on one line: `fiber-v3` or `echo-v5` -> `fiber-v3` (needs Go 1.26+, check `go version`; `fiber-v2` is never offered for a new project), and `clean` or `package` -> `clean`, or `package` when the brief names several subjects with their own rules and states (`backend-standard`, "Architecture router"). With `package` also ask how many groups of people sign in separately -> one.
- Q11 Response standard -> the `Response:` line of `AGENTS.md`; else `classic` (general words: `CONFLICT` and a sentence), or `coded` (a 7-digit code per rule: `4090101 USER_EMAIL_ALREADY_EXISTS`) when the brief names several clients, partners who integrate, or many business rules (`backend-standard`, "Response router"). Show one error of each; it cannot be changed later without breaking the clients.
- Q2 Database -> the `Database:` line of `AGENTS.md`; else mysql.
- Q3 Auth model: the three questions of `backend-auth` section 2 (an identity provider already in use? must logout or a revoked account stop at once? must a user stay signed in without logging in again, how long?) -> read `backend-auth/SKILL.md` section 2 and recommend the model its decision table gives (OIDC + JWKS, HS256 JWT, or session in DB). Also: who creates the first user (a seed migration with username, e-mail and full name, whose password the user sets afterwards, or the IdP) -> guess: open question, FE-4 reports `not checked` for the login round-trip when no user exists. For a TanStack Start frontend also ask how the Go API authenticates a call (one token, access plus rotating refresh token, or its own session cookie) -> `auth transport: bearer | bearer-refresh | cookie-forward`. A backend scaffolded by this plugin (`backend-auth`: every model returns one token, refresh tokens are out of scope) is `bearer`; ask only for an existing Go API.
- Q4 Roles -> `admin, user` (the constants of `backend-auth`), or the roles the brief or `AGENTS.md` names.

Frontend role:
- Q5 UI library -> the role's `stack:` key, else the top-level `Stack:` line, else MUI (`frontend-standard` decides the skills from it). Ask it on one line with Q9: `<framework> + <UI library>`.
- Q9 Framework -> the role's `stack:` key, else the top-level `Stack:` line, else by who uses the UI (the start of the role's `note:`, set by `/project-profile`): `customer app`, `public self-serve`, `official service` -> Next.js (guess: public pages gain from server rendering); `staff back office`, `mixed`, or no note -> TanStack Start (guess). Offer both when the UI is public but behind a login, and let the user pick. The answer picks the block set of `references/tasks.md` (Start or Next.js) and the `Stack:` line below. A React SPA on Vite is **not scaffolded**: if the role's `stack:` or the `Stack:` line says React + Vite for an empty repo, say that new projects use Start or Next.js and ask which. Next.js drops TanStack Query unless the user asks for it (`nextjs-standard` Strategy A).
- Q10 TanStack Query (Start only) -> on for `staff back office` and `mixed`, off for the others (guess). On adds `@tanstack/react-query` and `@tanstack/react-router-ssr-query` and a `QueryClient` created inside `getRouter()`; off means route loaders and server functions only (`frontend-standard`: the choice is read from `package.json` later).
- Q6 Languages -> lo, en (guess); `Domain:` government means Lao first.
- Q7 Backend base URL and response standard (one real error answer of that API: `classic`, `coded`, or any other shape, which is `external`; then also ask for the samples of `frontend-i18n` `references/api-external.md` section 1, and list the missing ones under `Open questions:`), only when `repos:` has no backend role -> ask; the frontend of a backend that lives elsewhere still needs a base URL variable (`API_BASE_URL` on Start and on Next.js, server-only: the browser never calls the API).
- Q8 UI style -> the first row of `references/ui-style.md` that fits `Domain:`, `Sector:` and the role's `note:` (read that file now; when `AGENTS.md` lacks `Domain:` or `Sector:`, ask them first, one line each), with the row's personality and dark mode; brand color -> the hex of a logo or brand guide the user names, else `starter` (the theme skill's starter primary). A style from the file's section 2 is picked only when the user names it.

## 3. Write the plan

`docs/handoffs/project-scaffold/00-brief.md` (minimal: `status: draft`, `Resolved stack` per role, `Goal: a running app per role with plumbing and login`, `Scope:` the answers, the first user of Q3 included, `Open questions:` what Q3/Q7 left open) and `docs/handoffs/project-scaffold/plan-scaffold.md` with the `plan-be`/`plan-fe` header fields (`Project`, `Resolved stack`, `Skills loaded`, `Version gaps`, `Execution: sub-agent (scaffold)`, `Invariants`, `Baseline: none (new project)`) plus two header lines of its own:

- `Caps: scaffold` (the plan review does not hold these tasks to the file and endpoint caps; they copy starters and tested listings)
- `AGENTS.md lines:` the exact lines the approval adds, each with its place, only those of the roles this plan scaffolds and only when missing:

  | Line | Place | When |
  |---|---|---|
  | `Database: <mysql \| postgres>` | top level | backend |
  | `Architecture: <clean \| package>` | top level | backend |
  | `Response: <classic \| coded \| external>` | top level | backend (`classic` or `coded`); with Q7 the one of that API |
  | `Auth: HS256 JWT \| session token \| OIDC (<issuer>)` | `conventions:` | backend |
  | `Roles: <list>` | `conventions:` | backend |
  | `Auth transport: <bearer \| bearer-refresh \| cookie-forward>` | `conventions:` | frontend on Start |
  | `Frontend: <TanStack Start \| Next.js> + <MUI \| shadcn>; languages: <list>` | `conventions:` | frontend |
  | `UI style: <style>; personality: <row>; brand: <#hex \| starter>; dark mode: <yes \| no>` (Q8) | `conventions:` | frontend |
  | `Design: { system: docs/design-system }` | top level | frontend (FE-2 writes that folder) |
  | `Stack: <TanStack Start \| Next.js> + <MUI \| shadcn>` | top level; with several frontend roles the role's `stack:` key | frontend without a `Stack:` line or `stack:` key (an empty repo has no `package.json` for `frontend-standard` to detect from) |

  The contract's `Auth:` line, `plan-be`'s auth tasks, `ui-design` §1 and the `Project type` block of a brief with UI read them later.

Tasks use the task block of `plan-be` (backend) and `plan-fe` (frontend), every field included, `inputs: 00-brief.md` for all. Read `references/tasks.md` and copy the blocks of the empty roles (BE-1 scaffold through `tools/scaffold-be.sh`, BE-2 auth; FE-1 scaffold, FE-2 core + theme + design-system README, FE-3 shared form and table, FE-4 login screen + shell + wiring; the frontend blocks come from the section of Q9: "Frontend role (TanStack Start)" or "Frontend role (Next.js)", never mixed), then fill every `<...>` with absolute skill paths from the lookup, the repo path, the framework, architecture and `backend-auth` references of Q1 and Q3, the theme skill of Q5 (each frontend block already names its framework skill). The blocks already carry `tests:`, `review:` (yes for BE-2 and FE-4: auth and login; also FE-2 on Start, which adds the CSRF and authentication middleware), `probe:` and a verifiable `done-when`; change a block only when an answer requires it and say so in the plan header.

Order: BE-1, BE-2, then FE-1 to FE-4 (FE-4 needs BE-2 for the real request). Nothing runs in parallel except BE-1 with FE-1.

## 4. Review, approve, run

1. Run `/review-standards plan` on `plan-scaffold.md` (its checks apply; `Caps: scaffold` exempts the file and endpoint caps, `inputs: 00-brief.md` is allowed), fix every failed check once, show the plan path and the `AGENTS.md lines`, and stop. Write no code in that turn.
2. After the user approves in a later message: add the `AGENTS.md lines` exactly as shown, then run each task's agent as `agent-workflow` section 3 says (one agent per task, `<plugin-root>` replaced in the brief), with the `code` review after each `review: yes` task and once over the whole plan at the end. Copy every `Open questions` item of the done files into `00-brief.md`, tagged `(from <agent>)`. Then stop; committing is the user's decision.
3. Tell the user the next step is `/plan-contract` (or `/plan-be`, `/plan-fe`) for the first feature. Those plans now find `go.mod` and `package.json`, read `Auth:`, `Roles:` and `UI style:` from `conventions:` and the design system from `Design:`, and never add scaffold or auth-stub tasks; a feature task that only mounts `RequireRoles` does not list `backend-auth`.
