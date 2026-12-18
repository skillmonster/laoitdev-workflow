---
name: project-profile
description: Build or update AGENTS.md at the workspace root (repo roles, verify commands, ignored folders, conventions) after the user confirms.
---

# Project profile

Write nothing until the user has confirmed the proposal.

1. Find the workspace root (the folder the host opened, or the current working directory). Read `AGENTS.md` or `CLAUDE.md` there if it exists; if it exists and already has `repos:`, show it and ask what to change.
2. Scan the root and up to two levels down (skip `node_modules`, `.git`, `vendor`, `dist`), and also expand the `workspaces` globs from a root `package.json` (and `go.work` if present) so packages three levels down (for example `x/packages/admin`) are found. Look for: `go.mod` (backend), `package.json` containing `react` or `next` (frontend; note `@tanstack/react-start`, `next` or `vite` as the framework evidence), `components.json` (shadcn), `migrations/`. List every candidate with its path and markers.
2m. Also look for `pubspec.yaml`: a candidate whose `pubspec.yaml` depends on `flutter` is a mobile role (Flutter); note whether `flutter_bloc` or `get` is listed and whether a `Makefile` exists.
3. For each candidate, propose a role name and a `verify:` command taken from a real source: `Makefile` targets (`build`, `test`), `package.json` scripts (`build`, `lint`, `typecheck`, `test`), or `go build ./... && go vet ./... && go test ./...` for Go. Use the repo's package manager (look at the lockfile and any global package-manager rule). Show where each command came from.
3m. For a mobile role propose `verify:` from a `Makefile` target (`make verify` when it exists, else the `analyze` and `test` targets, else offer to add a `Makefile` with `flutter analyze` and `flutter test`); never write a `flutter` command that is not behind a `Makefile` target, because `/review-standards profile` needs a real source.
4. Propose `agents:` (backend-less projects list only `designer` and `frontend`; frontend-less projects list only `contract` and `backend`) and `ignore:` (candidates that are not part of this project; ask which).
4m. A mobile role (Flutter) adds `mobile` to `agents:` (plus `designer` when it has UI); `frontend` stays only when a React or Next role exists.
4a. Models. Ask once which model each stage uses: `coding` (backend and frontend agents), `brief` (designer and contract agents), `review` (the `/review-standards` sub-agent). Accept `inherit` (default, same model as the chat), `sonnet`, `opus`, `haiku` or a full model id. Write the line only when at least one is not `inherit`; keep the others `inherit`.
4b. Domain. Ask once: `government`, `business` or `mixed` (for mixed, which screens belong to which). Suggest a value from what the scan shows (ministry, quota, document or approval names suggest government), but write it only after the user answers. It becomes the top-level line `Domain: <value>`, which the `ux-heuristics` skill reads.
4c. Sector. Say what kind of business the project is, in at most 4 words (for example ticketing, merchant platform, online store, vehicle quota, document management). Propose it from evidence in the repos: route, folder, table and role names (seat, showtime, ticket; merchant, payout, settlement; cart, checkout, inventory; quota, permit, ministry), the README and package names. Show the evidence next to the proposal and write it only after the user confirms or edits it; `general` is allowed. It becomes the top-level line `Sector: <text>`, which `ux-heuristics` reads; with no evidence, ask without proposing a value.
4d. Who uses each UI. For every frontend role ask once who uses it (customers, staff, or both) and put the answer at the start of that role's `note:` as one of `customer app`, `staff back office`, `public self-serve`, `official service` or `mixed: <which screens>`, followed by `;` and any other note (for example `staff back office; TanStack Start + shadcn`). Propose it from evidence (folder names such as admin, backoffice or portal; route prefixes) and write it only after the user confirms. The designer reads this note to set the level of visual polish.
4dm. A mobile role (Flutter) gets the same question as 4d and the same `note:` form.
4e. Design system. Scan for a design system or prototype: folders or files named `design-system`, `design`, `tokens.json`, `theme`, `prototype`, or a README that describes colors, type or icons. Propose `Design: { system: <path>, prototype: <path> }`, leaving out a part that does not exist. Show the evidence and write it only after the user confirms. A folder named there must not be in `ignore:` or inside an ignored folder; if the scan listed it as an `ignore:` candidate, say that agents need to read it. When there are several frontend roles whose design systems differ, put `design:` in each repo entry; the top-level `Design:` is the default for roles without one.
5. Ask the user, one question at a time: which backend candidate is the right one when there are several (several frontend candidates are several roles, named by purpose such as `frontend` and `admin-frontend`, each with its own `note:`; ask only whether two candidates are real duplicates); which folders to ignore; any `conventions:` where this project deliberately differs from the global skills. Offer to check the most common difference by counting JSON tag styles in the backend (`json:"x_y"` versus `json:"xY"`).
5m. For a mobile role (Flutter) propose this convention and write it only after the user confirms: `Mobile role: read flutter-app-standard first; GetX is transition only (Get.* in presentation pages and widgets).`
5a. Reuse and validation conventions. Scan each role and propose a line only when the scan found something, and show the evidence (the counts or file names) next to the proposal. Skip every line the user declines.
   - Backend (Go): find the shared package (`internal/utils`, `internal/pkg/...`, or the folder that holds response, context or validate helpers). Propose `Backend shared helpers live in <path>. A handler never calls an unexported helper defined in another handler file.` Then find unexported functions defined in one handler file and called from another file of the same folder (`rg -n -w <name>`); when any exist, add `Known debt: <names> live in <file> and are called from other handlers; move them to <shared path> before adding new ones.`
   - Backend validation: count the handlers that call the shared validator against all handlers that read body, query or path input. When some do not, propose `Backend input validation: body, query and path input go through a DTO and <validator call>. Hand parsing is allowed only to tell missing from null, and only through shared helpers in <shared path>.`
   - Frontend: list the shared folders that exist under the source folder (for example `shared`, `hooks`, `lib`, `utils`, `types`, `components/ui`), each with a one-line purpose taken from its file names. Propose `Frontend: before writing a hook, formatter, type or schema, search <those folders>; do not import from another feature's folder.` Name only folders that exist. In a monorepo also list the shared packages that two frontend roles import (for example `packages/ui`, `packages/shared`) and propose naming them in `conventions:` as `Shared frontend packages: <paths>`. For a TanStack Start frontend, read `AUTH_TRANSPORT` from its `.env.example` or `.env` and propose `Auth transport: bearer | bearer-refresh | cookie-forward`; when it is absent ask which of the three the Go API uses (one token, access plus rotating refresh token, or its own session cookie).
   - Keep each line one sentence plus the optional debt sentence, so the profile stays within 30 lines.
5b. Go lint (Go backends only). Check, without installing anything: `command -v golangci-lint` and `golangci-lint --version`, a `.golangci.yml`, `.golangci.yaml` or `.golangci.toml` in the backend folder, and any lint target or pinned version in the `Makefile`. Report what exists in one line. Then:
   - Tool missing: show the install command the project documents (a `make lint-install` target, a README line) or, when none exists, say that the project has no documented install and ask the user which method the team uses. Run an install command only after the user says yes to that exact command. Never install on your own.
   - Tool present but its version differs from the version the `Makefile` or README pins: warn, and change nothing.
   - Config missing: offer the example config from `backend-standard` (`assets/`) when it exists, and say that the config format differs between golangci-lint major versions, so it must match `golangci-lint --version`. Offer `new-from-rev` for a project that already has code, so only new code is reported.
   - Put `golangci-lint run` in the backend `verify:` only when both the tool and a config file exist now. Otherwise keep the existing `verify:` and mention the missing piece in the final summary.
   - Never turn a missing linter into a blocker for writing the profile.
6. Run `/review-standards profile` on the proposed text (write it to a temp file or check the proposal in memory), fix every failed check, then show the full proposed `AGENTS.md` (at most 30 lines) with the one-line review result, and ask for confirmation. After a yes, write it exactly as shown (no second review). When frontend detection is certain, the profile may include a top-level line `Stack: <framework> + <ui library>` (no versions), the same form `frontend-standard` reads (`TanStack Start`, `Next.js` or `React + Vite`). When an existing profile says `React + Vite` but the role's `package.json` now has `@tanstack/react-start`, show the difference and offer to change the line. When a role's `path` has no `go.mod` or `package.json`, end with: next run `/project-scaffold`. Format:

```
# Project profile
project: <name>
Domain: <government | business | mixed>   # optional; read by ux-heuristics
Sector: <short type, e.g. ticketing>   # optional; read by ux-heuristics
Database: <postgres | mysql>   # optional; read by plan-be and backend-standard to pick backend-postgres or backend-mysql; omit = mysql
Design: { system: <path>, prototype: <path> }   # optional; read by plan-contract, plan-fe, designer and frontend
repos:
  <role>: { path: <relative path>, verify: "<command>", note: "<optional>" }   # a frontend role may add stack: "<framework> + <ui library>" and design: { system: <path>, prototype: <path> }; each overrides the top-level Stack: and Design:
agents: [<enabled agents>]
team: { <role>: { owner: <name>, approves: [<handoff files>] } }   # optional; only when several people share the work; read by agent-workflow (references/team.md) and team-status; omit = solo
models: { coding: inherit, brief: inherit, review: inherit }   # optional; omit when all inherit
ignore: [<folders>]
conventions:
  - <project rule that overrides a skill>
```

Do not store library versions in the profile; they are detected.
A mobile role (Flutter) is written like any role, for example `mobile: { path: <relative path>, verify: "make verify", note: "customer app; Flutter + bloc + get_it" }`, with no `stack:` key.
