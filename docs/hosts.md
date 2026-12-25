# Host facts

Status of each fact. `read` = taken from another plugin's installed files or from code on this machine, not run. `run` = executed by us. `open` = not known.
Updated by Phase 1 step 1 (spike). Smoke-test results are added at the bottom in step 6.

## Plugin layout

| Host | Manifest | Marketplace | Declares | Status |
|---|---|---|---|---|
| Claude Code | `.claude-plugin/plugin.json` | `.claude-plugin/marketplace.json` | skills, commands, agents, hooks | run (`claude plugin validate`) |
| Codex | `.codex-plugin/plugin.json` | `.agents/plugins/marketplace.json` | `skills`, `hooks`, `interface` | read (superpowers, ponytail) |
| Cursor | `.cursor-plugin/plugin.json` | open | `skills`, `hooks` | read (superpowers) |

Commands and agents are not declared by the Codex or Cursor manifests we read, so commands ship as skills.

## Hooks

| Host | Config file shape | Plugin-root variable | Output the hook must print | Status |
|---|---|---|---|---|
| Claude Code | `{"hooks":{"SessionStart":[{"matcher":"startup\|clear\|compact","hooks":[{"type":"command","command":...}]}]}}` | `CLAUDE_PLUGIN_ROOT` | plain stdout, or `{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":...}}` | run (plain stdout) |
| Codex | same file as Claude (`claude-codex-hooks.json` in ponytail) | `CLAUDE_PLUGIN_ROOT` in the hook command; `PLUGIN_DATA` marks Codex | `{"hookSpecificOutput":{...,"additionalContext":...}}` | read |
| Cursor | `{"version":1,"hooks":{"sessionStart":[{"command":"./hooks/..."}]}}` (relative path) | `CURSOR_PLUGIN_ROOT`; `CURSOR_VERSION` marks Cursor and is also set when Cursor runs a Claude-format hook | `{"additional_context":...}` only | read |

Emitting both `additional_context` and `hookSpecificOutput` injects twice on hosts that read both, so `session-start.sh` detects the host and prints one shape. Detection order: Cursor (`CURSOR_VERSION`), Codex (`PLUGIN_DATA`), otherwise Claude. The script injects the full rule only when `${CLAUDE_PROJECT_DIR:-$PWD}/AGENTS.md` (or `CLAUDE.md`) has a `repos:` line; elsewhere it prints a one-line notice (Claude Code sets `CLAUDE_PROJECT_DIR`; Cursor and Codex are assumed to start hooks in the workspace, unverified).

## Sub-agents

| Host | Where they live | Format | Status |
|---|---|---|---|
| Claude Code | plugin `agents/*.md` | markdown + frontmatter | run |
| Codex | `~/.codex/agents/*.toml` (user's home, not the plugin) | `name`, `description`, `sandbox_mode`, `developer_instructions`; needs `[features] multi_agent = true` | read (existing files in `~/.codex/agents/`) |
| Cursor | `~/.cursor/agents/*.md` (user's home; no `agents` field in the plugin manifest we read) | same markdown + frontmatter as Claude Code (`name`, `description`, `model`); the existing `~/.cursor/agents/*.md` files are identical to the Claude ones | read |

Phase 2 decision: agents for Codex and Cursor are generated from `agents-src/` by `tools/build-hosts.sh` (names `laoitdev-<agent>`) and copied only by the opt-in `tools/install-agents.sh <codex|cursor> --apply`, which never overwrites a file and never edits `config.toml`.

## Skill invocation and implicit loading

| Host | Invoke by name | Stop the model loading a skill by itself | Status |
|---|---|---|---|
| Claude Code | `/laoitdev-workflow:<skill>` or `/<skill>` | `disable-model-invocation: true` | read (superpowers release notes) |
| Codex | open | per-skill `agents/openai.yaml` exists; fields for this are open | open |
| Cursor | open | open | open |

Decision recorded: the plan skills are **not** set to explicit-only. The workflow rule tells the model to run `/plan-fe`, `/plan-be` and `/review-standards` itself, which `disable-model-invocation` would block.

## Not possible here

- `cursor-agent` is installed but not signed in, so no headless Cursor test.
- `codex` is not on PATH, so no Codex test. The Codex and Cursor GUI checks in step 6 need the user.

## Smoke test results (Phase 1, step 6)

| Check | Claude Code | Codex | Cursor |
|---|---|---|---|
| Manifest parses; `claude plugin validate .` | run: pass (only warnings: author, license) | JSON parses only | JSON parses only |
| `tools/check-plugin.sh` (61 skills, every `<plugin-root>` path exists, no host variable, JSON parses) | run: pass | same files | same files |
| Hook script prints the right shape | run: `hookSpecificOutput` | run: same shape, via `bash -c 'exec "$CLAUDE_PLUGIN_ROOT/..."'` | run: `additional_context` when `CURSOR_VERSION` is set |
| `resolve-skill.sh` finds a skill in the plugin (`--explain plan-fe`) | run: pass | n/a (shell) | n/a (shell) |
| Plugin installs and loads in the host | run: pass on 2026-11-26, `--scope local` from a local folder; `claude plugin details` listed 61 skills, 5 agents, 1 hook; then uninstalled and removed, settings files byte-identical to before | **not run** (`codex` not on PATH) | **not run** (`cursor-agent` not signed in) |
| `/plan-be` or `plan-be` writes a plan with resolved skill paths | run: pass on 2026-11-27 (see "First real session") | **not run** | **not run** |
| Invocation name, implicit-loading control, agents in plugin | known for Claude | open | open |

To finish step 6 the user runs, per host: install from this folder, start a session in a sample repo, check that the session shows the workflow rule, run `plan-be` on a small request, and note the result here.

## Phase 2 test results

| Check | Result |
|---|---|
| `tools/build-hosts.sh` reproduces the Claude agent files byte for byte from `agents-src/` | run: pass (5 files, `cmp`) |
| `tools/build-hosts.sh --check` exits 1 when `agents-src/` changes without a rebuild | run: pass |
| `tools/install-agents.sh codex --apply` and `cursor --apply` in a throwaway `HOME`: copies, fills `{{PLUGIN_ROOT}}` with the real path, skips existing files on a second run, detects `multi_agent = true` | run: pass |
| Dry run against the real `~/.codex/agents` and `~/.cursor/agents` | run: lists 10 files to copy, nothing written, no name clashes (`laoitdev-` prefix) |
| Generated `.toml` parses with a real TOML parser | **not run** (no TOML parser on this machine: Python 3.9 has no `tomllib`); structure checked by hand: 4 keys, one literal `'''` string |
| Codex loads a `laoitdev-*` role and `spawn_agent` accepts it as `agent_type` | **not run** (no `codex`) |
| Cursor lists and runs a `laoitdev-*` agent | **not run** (`cursor-agent` not signed in) |
| `/review-standards plan` end to end on Codex | **not run** |

## Install and remove test (Claude Code, 2026-11-26)

- `claude plugin marketplace add <folder> --scope local`, then `claude plugin install laoitdev-workflow@laoitdev --scope local`, run from a throwaway folder. Both succeeded.
- `claude plugin details`: 61 skills, 5 agents, 1 SessionStart hook, 0 MCP servers. **Always-on cost about 8,455 tokens per session** (skill descriptions; the hook text is separate and not counted there). Per-skill cost on invoke is 0.7k to 5.3k.
- From the installed cache copy: `tools/check-plugin.sh` passed, the hook printed the cache path as the plugin root, and `resolve-skill.sh --explain plan-fe` returned the cache copy as the central tier.
- Agent installer, run against the real home folders: 10 files copied, content checked (no unfilled `{{PLUGIN_ROOT}}`), then deleted by exact name.
- Cleanup: `claude plugin uninstall` and `marketplace remove`, plus the orphaned cache copy under `~/.claude/plugins/cache/laoitdev`. `settings.json`, `installed_plugins.json` and `known_marketplaces.json` have the same checksums as before; the marketplace, plugin and agent folder listings are identical.
- Still not run: a real session that triggers the hook and runs `plan-be`, and anything on Codex or Cursor.

### Second install and remove test (Claude Code, after the Grill changes)

- Same procedure (`--scope local`, throwaway folder), same result: installed and uninstalled cleanly; `claude plugin details` showed 61 skills, 5 agents, 1 hook, **always-on still about 8,455 tokens** (the Grill added no always-on cost). On-invoke sizes: `plan-fe` ~4.2k, `plan-be` ~3.2k, `plan-contract` ~3.4k, `plan-mobile` ~3.4k, `agent-workflow` ~1.7k.
- From the cache copy: `tools/check-plugin.sh` passed, `plan-contract/references/grill.md` and the missing-rules sentence in all 5 agents were present, the hook text contained the one-Open-questions-list rule, and `resolve-skill.sh` returned the cache copy.
- Agent installer into the real `~/.codex/agents` and `~/.cursor/agents`: 10 files, no unfilled `{{PLUGIN_ROOT}}`, the missing-rules sentence present in 5 of 5 per host; then those 10 files were deleted by name.
- After cleanup the marketplace list, plugin list, agent folders and the three settings files (checksums) matched the state before the test. The orphaned cache folder was removed by hand.
- Still not run: a real session where the hook fires and a plan command asks the Grill questions; anything on Codex or Cursor.

### Third install and remove test (Claude Code, after moving the bootstrap sections)

- Same procedure (`--scope local`, throwaway folder). Installed and removed cleanly; settings files, plugin list, marketplace list, cache folder and agent folders matched the snapshot taken before.
- `claude plugin details`: 61 skills, 5 agents, 1 hook, always-on still about 8,455 tokens. On invoke: `backend-standard` ~2.9k, `tanstack-form` ~4.5k, `plan-be` ~3.2k, `plan-fe` ~4.2k (no baseline for the first two was taken before the move).
- Cache copy: `check-plugin.sh` passed, both `references/bootstrap.md` files present, the bootstrap pointer present in `backend-standard`, `tanstack-form`, `plan-be` and `plan-fe`.
- Finding: `resolve-skill.sh --explain backend-standard` returns `~/.claude/skills/backend-standard` (user tier) before the plugin copy. The old user copies are the unmoved versions, so a real run on this machine reads them and shows no saving until those copies are moved away (decision D in `docs/archive/plan-multi-host.md`).
- Still not run: a real session.

## First real session (Claude Code, 2026-11-27)

A throwaway project (`dental-clinic-test`: Go backend, React frontend, no git), plugin installed with `--scope local` from this folder, one Claude Code session started in it with a real feature request (appointments, deposits, bills, payments). Sources: counts from the session transcript, the files it wrote under `docs/handoffs/dental-clinic-appointments-payments/`, and the session's own reports. Not re-run or checked line by line by us.

- Hook: the workflow rule and the `Plugin root:` line were in the session (56 mentions in the transcript).
- `plan-contract`: the Grill was read (`plan-contract/references/grill.md`, 7 mentions) and `00-brief.md` ends its constraints with `Grill: fired; rounds: 1; questions: 6; new rules: 13`.
- `review-standards` ran many times (90 mentions). Per the session's reports: the handoff review found 10 gaps, and code reviews of `review: yes` tasks found real defects (schema checks, a lock-order and isolation gap, an approve race that needed a contract change).
- `plan-be` wrote 4 files (28 tasks as of the last report) and `plan-fe` 3 files (20 tasks), with skill paths resolved to the plugin copy ("plugin copies, no override").
- Bootstrap move: `plan-be` listed `backend-standard/references/bootstrap.md` for 2 scaffold tasks, and the backend agent transcript shows it reading that file before it scaffolded the project. `plan-fe` listed `tanstack-form/references/bootstrap.md` in one task; no frontend agent has run yet, so that read is not confirmed.
- Backend: tasks 1 to 19 written and checked by the session (`go vet`, `go build`, `go test`); these are its reports.
- Cost (measured by us on the transcripts of the 20 backend writer agents; reviewers not measured): context at the start of a task about 60K tokens, at the end 94K to 352K; cache reads 0.3M to 18M tokens per task, 114M in total; skill text about 6 to 8% of that. The session's "100K to 290K per task" matches the end-of-task context size, not usage. Whole-run cost and the comparison with the earlier baseline are not done.
- Known issue, not reproduced: `resolve-skill.sh` printed NOT FOUND for plugin skills when sub-agents ran it from `backend/`.
- Still not run: frontend execution and its code review, `/github-flow`, `/project-profile` on a real repo, light mode, `plan-mobile`, Codex, Cursor.

## Team mode (v0.4.0, Claude Code)

New: `plan-design`, `team-status`, `skills/agent-workflow/references/team.md`, `tools/handoff-status.sh`; 65 skills. Active only when `AGENTS.md` has a `team:` block.

| Check | Result |
|---|---|
| `tools/check-plugin.sh` | run: pass (65 skills) |
| `tools/handoff-status.sh` on a fixture workspace: owner per file, `unsigned` roles, `approved!MISMATCH` when a file says approved without every signature, change requests list the affected roles that have not acked | run: pass |
| Dry run 1 and 2: a fresh sub-agent followed `plan-design` as the design owner, then `team-status`, on a fixture (Go + React, `team:` with three roles). Covered: design from scratch, supplied `01-design.md`, status table, a change request. Findings fixed (the status script missed unsigned roles; `inputs:`, `files:` of a change request and the design re-check were unclear) | run: pass; plans were written, no sub-agent launched |
| `/review-standards plan` and `/review-standards handoff` with a `team:` project | **not run** (skipped in both dry runs); the `handoff` mode does not know `approved-by` |
| `designer`, `contract`, `backend`, `frontend` agents run in team mode on a real feature | **not run** |
| Solo project (no `team:`) behaviour | read: the only edits that reach it are the `01-design.md` skip in `plan-contract` step 7 and one line in `agent-workflow`; **not run** end to end |
| Figma node as `feature reference` read by `designer` through the Figma tools | **not run** |
| `team-status` published as an Artifact page | **not run** |
| Codex, Cursor | **not run** |

Known limits: `approved-by` and `owner` are records, not access control. The status page is a snapshot that must be published again after a change.

## Fiber and Echo, clean and package (after v0.10.1, 2026-12-25)

New: `backend-standard` routes by framework (`fiber-v2`, `fiber-v3`, `echo-v5`, from `go.mod`) and by `Architecture:` (`clean`, `package`, from `AGENTS.md`); HTTP samples are in `http-fiber` and `http-echo` files; `tools/check-framework.sh`, `tools/test-starters.sh`.

| Check | Result |
|---|---|
| `tools/test-starters.sh`: starters, auth listings in three models, CRUD and upload handlers, the package example, observability files; build, vet, gofmt and tests on Fiber v2.52.16, Fiber v3.8.0, Echo v5.5.0 (Go 1.26.11) | run: pass |
| The three starters against MySQL 8.4: `/health`, 401 and 200 on `/api/v1/ping`, 404 body, CORS preflight, 5 MB body, SIGTERM | run: same answers; on Fiber v2 the 5 MB request ends in a closed connection instead of a readable 413 |
| `references/echo-v5.md` and the Echo starter against 17 pages of echo.labstack.com, the changelog up to v5.5.0 and the v5.5.0 source | run: four gaps found and fixed (stale headers on an error answer, 413 and 415 turned into 400, a zero status code, trusted scheme behind a public proxy) |
| `tools/test-starters.sh --db`: SQL of the auth models, the `package` example and the Postgres CRUD repository on MySQL 8.4 and PostgreSQL 17; the pgx reference (COPY, batch, arrays, ranges, LISTEN) | run: pass |
| `backend-crud` `service.md` with `mysql.md` and `postgres.md` on MySQL 8.4 and PostgreSQL 17: duplicates, soft delete, an update that changes nothing, paging | run: pass |
| `tools/check-links.py`: every `.md` file named in a skill or agent exists | run: pass (now part of `check-plugin.sh`) |
| pgx starter: `/health`, SIGTERM, database down, silent database; PgBouncer 1.26.2 in transaction mode | run: pass; PgBouncer refuses `statement_timeout`, as `references/pgx.md` says |
| pgx spans in Tempo | **not run** (unit test of the tracer only) |
| `backend-auth` in the `package` layout: the renames of its `references/arch-package.md`, session model, applied by `tools/test-starters.sh` on every framework and both databases | run: pass; the JWT and OIDC models in `package` **not run** |
| Dry run 2026-12-25: fresh Sonnet agents followed the skill files (read by path, not through the installed plugin) of `project-scaffold`, `plan-be` and `backend` on an empty Echo v5 + `package` + PostgreSQL project: session login and 7 endpoints of an asset loan feature | run: builds, 45 integration checks pass, one winner when many borrow at once; 72 notes, the 11 most important fixed afterwards |
| The same dry run repeated with v0.11.0 | run: pass; 48 notes instead of 72, 12 misleading instead of 31, none of the fixed bugs back; the 8 main ones left were fixed after it, **not run** again |
| An agent on Fiber, `clean` or MySQL; `/review-standards code` on such a project | **not run** |
| "Check, then write" of `squirrel-recipes.md` | run on PostgreSQL 17 in the dry run (borrow against delete); **not run** on MySQL |
| The `go-samples` job in GitHub Actions | **not run** |

## Response standards, classic and coded (after v0.11.1, 2026-12-25)

New: `backend-standard` routes by `Response:` (`classic`, `coded`, or `external` for an API somebody else designed, from `AGENTS.md`; no line means what the code shows); starter files in `assets/response/`; `tools/check-response.py`; one client helper for both standards (`frontend-i18n` `references/api-errors.md`).

| Check | Result |
|---|---|
| `tools/test-starters.sh`: starters and every listing on `classic`, and again on `coded` through the table of `response-coded.md`, on Fiber v2, Fiber v3 and Echo v5 | run: pass; with one row of the table removed the build fails |
| `tools/test-check-response.py`: 44 cases, run by `check-plugin.sh` | run: pass |
| Next.js 16.5.3 (next-safe-action 8.7.5, ky 2.3.0, next-intl 4.17.5), built from the listings, in a browser against a scaffolded Fiber v3 API of each standard: 422 under the field, 422 on a field that is not on the screen, duplicate, 500, panic, 401, success; and an API that is down | run: pass; three defects of the old samples fixed (`status`/`details` read from a body that has `code`/`errors`; a body ky 2 has already read; the renamed `prefixUrl`) |
| TanStack Start 1.170.3, the same way, with login and an expired session | run: pass; four defects fixed (field errors dropped, `token` read instead of `session.token`, no session shown as "no connection", a crash after the redirect) |
| `Response: external` (an API somebody else designed): both apps again with the adapter of `api-external.md`, against an API that answers HTTP 200 with errors: two fields, a translated rule, an untranslated rule, a server error, a real 500, wrong password, ended session, success | run: pass; one defect of `setServerErrors` fixed (an error left on an untouched field blocked the next save) |
| `external` in Flutter (the Dio interceptor), and with a real third-party API | **not run** |
| `ApiFailure` of `flutter-app-architecture` | run with stand-in classes in plain Dart; **not run** in an app |
| `bearer-refresh` and `cookie-forward` transports after the change | **not run** |
| The agents and plan commands with `Response: coded` on a real feature | **not run** |
| `coded` on PostgreSQL | **not run** (the answers do not depend on the engine) |
