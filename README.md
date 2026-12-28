# laoitdev-workflow

A planning and review workflow for coding agents, with the stack skills it relies on.
You describe a feature; the workflow writes a checked plan, waits for your approval, and only then runs the work, one sub-agent per task, with review gates along the way.

Supported stacks: Go backends on Fiber or Echo v5 (layered or package-by-subject architecture; plain or 7-digit coded responses, or a client for an API somebody else designed; MySQL or PostgreSQL), TanStack Start or Next.js frontends (MUI or shadcn/ui; projects that already use a React SPA on Vite keep working), and Flutter apps.

| Host | Status |
|---|---|
| Claude Code | Validated, and installs and uninstalls cleanly (`--scope local` test). One real session ran on a throwaway test project: the hook, plan skills, Grill, review gates and the backend agent worked; frontend execution is not finished and whole-run cost is not measured. |
| Codex | Manifest and hook files are in place. **Untested.** |
| Cursor | Manifest and hook files are in place. **Untested.** |

Test results and the facts each host setup rests on are in [`docs/hosts.md`](docs/hosts.md).

## What is included

| Part | Contents |
|---|---|
| Plan skills | `plan-fe`, `plan-be`, `plan-mobile`, `plan-contract`, `project-profile`, `project-scaffold`, `plan-design`, `team-status`, `review-standards` (they were slash commands; as skills the same files work on every host) |
| Workflow rule | `agent-workflow`: routes requests to the plan skills, defines review gates and skill lookup. A SessionStart hook injects it into every session whose workspace has an `AGENTS.md` with `repos:` (one notice line elsewhere) |
| Stack skills | `backend-*`, `frontend-*`, `flutter-*`, `start-*`, `nextjs-*`, `react-standard` (existing Vite projects), `tanstack-*`, `zod-schema`, `zustand-store`, `github-flow`, `observability` (opt-in: Grafana, Loki, Prometheus, Tempo), `ponytail`, `ponytail-review` and others (68 skills in total) |
| Sub-agents | `designer`, `contract`, `backend`, `frontend`, `mobile`. Bundled for Claude Code; for Codex and Cursor they are installed once with `tools/install-agents.sh` (see Install). Without them plans run with `Execution: inline` |
| Tools | `tools/resolve-skill.sh` (finds a skill, nearest copy first), `tools/check-plugin.sh` (static checks), `tools/build-hosts.sh` (generates per-host agent files), `tools/install-agents.sh` (opt-in install of agents for Codex and Cursor), `tools/handoff-status.sh` (status of handoff files for `/team-status`), `tools/check-raw-sql.sh` (lists new raw SQL in a Go repo), `tools/check-framework.sh` (names the web framework of a Go repo and finds code of another one), `tools/check-response.py` (names the response standard of a repo and finds a mix, an answer written by hand or a missing translation), `tools/test-starters.sh` (builds and tests the Go code of the skills on every framework; `--db` also runs its SQL on MySQL and PostgreSQL in docker), `tools/scaffold-be.sh` (copies the `backend-standard` starter into a new Go project; `/project-scaffold` runs it) |

Skill lookup order: project folders (`.cursor/skills`, `.claude/skills`, `.agents/skills`, walking up from the repo), then `~/.cursor/skills`, `~/.agents/skills`, `~/.claude/skills`, then this plugin's `skills/`. The nearest copy wins whole, with no merging, so a project can override any skill.

## Install

### Claude Code

From GitHub (or a local folder):

```bash
claude plugin marketplace add skillmonster/laoitdev-workflow
claude plugin install laoitdev-workflow@laoitdev
```

To update later, then start a new session:

```bash
claude plugin marketplace update laoitdev
claude plugin update laoitdev-workflow@laoitdev
```

What changed, and what to check in existing projects, is in the [release notes](https://github.com/skillmonster/laoitdev-workflow/releases). The plugin never changes code that is already written.

`--scope user` (default) installs for every project on your machine, `--scope project` shares it through the repository's `.claude/settings.json`, and `--scope local` limits it to one repository on your machine.

The plugin ships a SessionStart hook. A `user` install applies the workflow rule in every workspace that has an `AGENTS.md` with `repos:` (written by `/project-profile`); any other folder gets a one-line notice per session instead of the rule.

If you used the earlier setup that loaded `~/.cursor/rules/agent-workflow.mdc` from `~/.claude/CLAUDE.md`, remove that import after installing; otherwise the rule is loaded twice.

### Codex and Cursor

Untested. The manifests are `.codex-plugin/plugin.json` with `.agents/plugins/marketplace.json` (Codex) and `.cursor-plugin/plugin.json` (Cursor). Both load `skills/` and a SessionStart hook. Follow your host's own instructions for installing a local plugin, then report the result in `docs/hosts.md`.

Sub-agents are not loaded from a plugin on these hosts, so install them separately. Run from the folder where the plugin is installed or cloned, and keep that folder in place (the copied files point back to its `tools/` and `agent-refs/`):

```bash
bash tools/install-agents.sh codex            # dry run: lists what would be copied to ~/.codex/agents/
bash tools/install-agents.sh codex --apply
bash tools/install-agents.sh cursor --apply   # copies to ~/.cursor/agents/
```

Agents are installed as `laoitdev-backend`, `laoitdev-frontend`, `laoitdev-designer`, `laoitdev-contract`, `laoitdev-mobile`. The script never overwrites a file and never edits `config.toml`. Codex also needs this in `~/.codex/config.toml`, which you add yourself:

```toml
[features]
multi_agent = true
```

## Usage

Work in the project you are building (the workspace), not in this repository.

**1. Once per workspace, run `/project-profile`.** It scans the repos (Go backend, React or Next frontend, Flutter app), proposes an `AGENTS.md` (repo roles, `verify:` commands, conventions, `Domain:`, `Sector:`), checks it, and writes the file only after you confirm.

**1b. Only when a repo is empty (no `go.mod` or `package.json`), run `/project-scaffold`.** It asks the project-level questions (backend framework (Fiber or Echo), architecture and response standard, database, auth model, roles, frontend framework (TanStack Start or Next.js), UI library, languages), writes them into `AGENTS.md`, and plans the base tasks (Go API with login, TanStack Start or Next.js app with login screen and shell) in `plan-scaffold.md`. Approve the plan in a new message, as for any plan. Never use it on a repo that already has code.

**1c. How the API answers (`Response:` in `AGENTS.md`).** A success is the data only (a delete is `204`); one line decides the shape of every error, and the agents, plans and reviews follow it:

| `Response:` | For | An error |
|---|---|---|
| `classic` (default) | every project so far; the kind of error is enough | `{ "message": "user with this email already exists", "code": "CONFLICT" }` |
| `coded` | several clients, many business rules or several languages | `{ "code": "4090101", "message": "USER_EMAIL_ALREADY_EXISTS", "detail": "This e-mail is already in use." }` |
| `external` | a frontend or mobile app whose API somebody else designed | theirs; one file on our side adapts it, written from real answers |

A project without the line is `classic` unless it has `internal/errors/codes.go`, so existing projects need no edit. `/project-scaffold` asks for a new one. Do not move a running API from `classic` to `coded` as part of a feature: it breaks every client that reads `code` or shows `message`. Rules: [`response-classic.md`](skills/backend-standard/references/response-classic.md), [`response-coded.md`](skills/backend-standard/references/response-coded.md), [`api-external.md`](skills/frontend-i18n/references/api-external.md). To check a repo yourself, from this folder:

```bash
python3 tools/check-response.py <repo>
```

**2. Ask for a feature.** The workflow rule routes the request, or you can run the command yourself:

| Request | Command | Writes |
|---|---|---|
| Frontend only | `/plan-fe` | `docs/handoffs/<feature>/plan-fe.md` |
| Backend only | `/plan-be` | `docs/handoffs/<feature>/plan-be.md` |
| Flutter app only | `/plan-mobile` | `docs/handoffs/<feature>/plan-mobile.md` |
| Design only (own step, or a Figma frame) | `/plan-design` | `plan-design.md`, then `01-design.md` (plus one `01-design-<page>.md` per page when it has more than 3 screens) |
| Several scopes | `/plan-contract` first, then `/plan-be` and `/plan-fe` (one `/plan-fe` per frontend role) | `00-brief.md`, `01-design.md`, `02-contract.md`, then one plan each |
| Small single-scope change (at most 2 files, no contract) | `/plan-be light: <request>` or `/plan-fe light: <request>` | one task block in chat, no file |

For a feature that involves money, permissions, a state change with rules, a multi-step flow, a calculation or a limit, `/plan-contract` (or `/plan-be`, `/plan-fe`, `/plan-mobile` for a single-scope change; the last two ask only about what the screen itself decides) first asks business-rule questions before it writes the plan: in numbered rounds (at most 3 rounds and 8 questions), each question with a recommended answer you can accept with "ok". A recommendation marked `(guess)` for money, permission or state needs your own answer to each question ("ok Q2, Q4" naming the numbers counts; a bare "ok" does not). Answers go into `00-brief.md`; anything skipped stays under `Open questions`, and agents never guess a missing rule. Open questions from every agent are collected in that one section of the brief.

**3. Read the plan.** Each plan is checked by `/review-standards plan` before its path is shown. The turn ends there and no application code is written yet.

**4. Approve in a new message.** The plan header says `Execution: inline` (light mode, or one task touching at most 3 files) or `sub-agent` (one agent per task). You set `01-design.md` and `02-contract.md` to `approved` after `/review-standards handoff`; agents only ever write `draft`.

**5. Review gates run during the work.** `/review-standards code` runs after each task marked `review: yes` and once over the whole plan. Agents never run `git add`, `git commit` or `git push`; you decide that afterwards (for example with `/github-flow`).

**Team mode (optional).** Add a `team:` block to `AGENTS.md` (role, owner, files it signs) and several people can work apart: design writes `01-design.md` (a Figma node works as the reference), frontend and mobile start once `02-contract.md` is approved without waiting for the backend, contract changes go through `change-requests/` files, and `/team-status` shows who waits on whom (it can also publish a snapshot page as a Claude Artifact). Without `team:` everything above works unchanged. Rules: [`skills/agent-workflow/references/team.md`](skills/agent-workflow/references/team.md).

Example (in `AGENTS.md`, one key per role the project has; `approves` lists the handoff files that role must sign):

```yaml
team:
  design:   { owner: Mali,   approves: [01-design.md] }
  backend:  { owner: Somsak, approves: [02-contract.md] }
  frontend: { owner: Noy,    approves: [02-contract.md] }
```

`02-contract.md` becomes `approved` only when backend and frontend have both signed (`approved-by: [backend, frontend]` in its frontmatter, written when the owner says so). `/team-status <feature>` flags a file marked approved that is still missing a signature.

Other commands:

- `/prototype` is offered only for a new screen with no design, a complex state machine, or when you are unsure. It asks first.
- `/review-standards ux` checks UX heuristics on a spec or built screens, on request only.

Rules that win over any skill text: the installed library versions, and the `conventions:` lines in `AGENTS.md`.

On Claude Code a skill name may need the plugin prefix when it is ambiguous, for example `/laoitdev-workflow:plan-fe`.

## Repository layout

```
.claude-plugin/        Claude Code manifest and marketplace
.codex-plugin/         Codex manifest
.agents/plugins/       Codex marketplace
.cursor-plugin/        Cursor manifest
skills/                all skills, including the plan skills and agent-workflow
  review-standards/modes/   the five review modes
  agent-workflow/references/   tool names per host
agents-src/            the agents, edited here only
agents/                generated: Claude Code format
codex/agents/          generated: Codex role files (.toml)
cursor/agents/         generated: Cursor agent files
agent-refs/            files the designer and frontend agents read
hooks/                 SessionStart hook and one hook file per host
tools/                 resolve-skill.sh, check-plugin.sh, build-hosts.sh, install-agents.sh, scaffold-be.sh, check-framework.sh, check-response.py, test-starters.sh
docs/hosts.md          host facts and test status
```

`<plugin-root>` in any skill is this repository's root folder; the session-start hook prints its real path.

## Development

```bash
bash tools/build-hosts.sh       # regenerate agents/, codex/agents/, cursor/agents/ after editing agents-src/
bash tools/check-plugin.sh      # static checks: skill names, referenced paths, JSON, leftovers, stale generated files, and the tests of the checkers
bash tools/test-starters.sh     # builds and tests every Go sample on each framework and both response standards (needs go; --db also needs docker)
claude plugin validate .        # Claude Code manifest check
```

Edit agents only in `agents-src/`; `check-plugin.sh` fails when the generated files are stale. The multi-host plan and its progress notes are in [`plan-multi-host.md`](docs/archive/plan-multi-host.md).

## Not included

`CLAUDE.md` rules (for example the package manager choice), the codebase-memory MCP and its agents, and the `ponytail-audit` and `ponytail-debt` skills.

## Credits

The question method in `skills/plan-contract/references/grill.md` is adapted from the `grilling` skill in [mattpocock/skills](https://github.com/mattpocock/skills) (MIT License, Copyright (c) 2026 Matt Pocock), rewritten for this workflow.

The craft checks in `skills/ui-audit/references/craft-checks.md` and `skills/ui-design/references/craft.md` are adapted from the detector rules of [Impeccable](https://github.com/pbakaus/impeccable) (Apache-2.0), rewritten for this workflow.

## License

MIT, Copyright (c) 2026 LaoITdev. See `LICENSE`. `skills/frontend-design` carries its own `LICENSE.txt`.
