# Plan: laoitdev-workflow for Claude Code, Codex and Cursor

Status: draft, waiting for approval. No files changed by this plan yet.
Repo: `~/workspace/laoitdev-workflow` (version 0.1.0 works on Claude Code only).

## What the machine and the installed plugins showed

| Fact | Where it came from |
|---|---|
| Codex plugin = `.codex-plugin/plugin.json` with `skills` and `hooks`; marketplace file is `.agents/plugins/marketplace.json` | `superpowers` and `ponytail` installed copies |
| Cursor plugin = `.cursor-plugin/plugin.json` with `skills` and `hooks`; hook file shape is `{"version":1,"hooks":{"sessionStart":[{"command":...}]}}` | `superpowers` |
| Neither manifest declares `commands` or `agents` | same files |
| Codex sub-agents are role files `~/.codex/agents/*.toml` with `name`, `description`, `sandbox_mode`, `developer_instructions`; sub-agents need `[features] multi_agent = true` | `~/.codex/agents/*.toml`, `codex-tools.md` |
| One hook file can serve Claude and Codex; the hook command reads `CLAUDE_PLUGIN_ROOT` from the environment | `ponytail/hooks/claude-codex-hooks.json` |
| The superpowers porting guide: skills name actions not tools, one tool-mapping reference per host, one bootstrap injected at session start, and a port never edits the user's own config | `docs/porting-to-a-new-harness.md` |
| `~/.codex` exists (config, agents, skills) but the `codex` binary is not on PATH; `cursor` and `cursor-agent` are | this machine |

Consequences: skills travel as they are; commands must become skills; a plugin cannot ship Codex role files (they live in the user's home), so they need an opt-in install script; Cursor agent support is unconfirmed.

## Target layout

```
laoitdev-workflow/
  .claude-plugin/{plugin.json,marketplace.json}      exists
  .codex-plugin/plugin.json                          new
  .agents/plugins/marketplace.json                   new (Codex marketplace)
  .cursor-plugin/plugin.json                         new
  skills/            55 now; plan-fe, plan-be, plan-mobile, plan-contract, project-profile,
                     review-standards (with modes/) added; agent-workflow gets references/<host>-tools.md
  agents-src/        new, one neutral file per agent (the only place agents are edited)
  agents/            generated, Claude format
  codex/agents/      generated, Codex .toml
  hooks/             hooks.json (Claude), claude-codex-hooks.json, hooks-cursor.json, session-start.sh
  tools/             resolve-skill.sh, build-hosts.sh, install-codex-agents.sh
  AGENTS.md          new, short pointer for hosts that read only AGENTS.md
```

## Phase 1: one skill set on all three hosts (agents stay Claude-only; plans use `Execution: inline` elsewhere)

1. **Spike per host** (read-only). Confirm: (a) Codex and Cursor load `skills/` from a local marketplace folder; (b) how a skill is invoked by name in each (Claude `/laoitdev-workflow:plan-be`, Codex and Cursor unknown); (c) the hook env var exists on Codex and Cursor; (d) a skill can stop the model from loading it on its own (Claude `disable-model-invocation`; Codex and Cursor unknown); (e) whether a Cursor plugin can carry agents. The user runs the Codex and Cursor GUI steps; I run `cursor-agent` headless if it is signed in. done-when: `docs/hosts.md` lists each fact as confirmed or not.
2. **Commands become skills.** Move 6 `commands/*.md` to `skills/<name>/SKILL.md` (frontmatter `name`, `description`); move `review-standards/*.md` to `skills/review-standards/modes/`; delete `commands/`. done-when: on Claude, `/laoitdev-workflow:plan-fe` still loads the same text.
3. **Path scheme without a Claude variable.** Replace the 27 uses of `${CLAUDE_PLUGIN_ROOT}` and 3 of `${CLAUDE_SKILL_DIR}` with `<plugin-root>`, defined once in `agent-workflow` as "two folders above any `SKILL.md`; session start also prints it". done-when: grep for `CLAUDE_` in `skills/ agents-src/` finds nothing.
4. **Tool mapping.** Add `skills/agent-workflow/references/{claude-code,codex,cursor}-tools.md` (invoke a skill, dispatch a sub-agent, read a file, run a command) and reword the Claude-only sentences ("Skill tool", `general-purpose`, "Cursor names it generalPurpose", "Claude Code names its tools ...") into action wording. done-when: no host tool name in skill or agent bodies except inside those three files.
5. **Manifests, marketplaces, hooks.** Add `.codex-plugin/plugin.json`, `.agents/plugins/marketplace.json`, `.cursor-plugin/plugin.json`, `hooks/claude-codex-hooks.json`, `hooks/hooks-cursor.json`; `session-start.sh` keeps printing the real plugin path. done-when: all JSON parses and `claude plugin validate .` still passes.
6. **Install and smoke test each host.** Claude (live session), Cursor (`cursor-agent` or the app), Codex (user runs). Test: `/project-profile` on a sample repo, `plan-be` writes a plan with resolved skill paths, `resolve-skill.sh --explain ponytail` shows the plugin tier. done-when: a pass/fail row per host in `docs/hosts.md`.

## Phase 2: sub-agents on Codex (and Cursor if step 1e says yes)

7. **Single source for agents.** Move the 5 agents to `agents-src/` and write `tools/build-hosts.sh` that generates `agents/*.md` and `codex/agents/*.toml` (`developer_instructions` = body; `sandbox_mode` = `workspace-write`, since all five write files). `build-hosts.sh --check` fails when generated files are stale. done-when: Claude output is byte-identical to today's files except the reworded sentences.
8. **Codex role install script.** `tools/install-codex-agents.sh` copies the `.toml` files into `~/.codex/agents/`, dry-run by default, never overwrites a file, and only prints the `multi_agent = true` line instead of editing `config.toml`. done-when: dry-run lists 5 files and skips the 3 existing codebase-memory roles.
9. **Cursor agents** only if 1e is yes; otherwise stay inline. done-when: decision recorded in `docs/hosts.md`.
10. **Review gates on Codex.** The reviewer sub-agent in `review-standards` has no named type there; map it to `spawn_agent` with a clean context. done-when: `/review-standards plan` runs end to end on Codex.

## Phase 1 progress notes

- Step 1 done from other plugins' files; results in `docs/hosts.md`. Decision C settled: plan skills stay model-invocable, because the workflow rule makes the model run them.
- Step 3 covers `skills/` only. `agents/` keep `${CLAUDE_PLUGIN_ROOT}` until Phase 2 step 7, because a sub-agent does not see the session-start text; the generator will write a real path per host.
- `hooks/session-start.sh` now prints host-specific JSON, and keeps the placeholder definition in section 0 of the rule.
- Step 6 is only partly done: static checks and hook output pass; installs and live runs on all three hosts are not done (see `docs/hosts.md`).

## Phase 2 progress notes

- Step 7 done: `agents-src/` + `tools/build-hosts.sh` (with `--check`); Claude files are byte-identical to the old ones. `check-plugin.sh` now fails on stale generated files.
- Step 8 done as one script for both hosts: `tools/install-agents.sh <codex|cursor>` instead of `install-codex-agents.sh`. Role names are `laoitdev-<agent>`, so nothing clashes with the existing `codebase-memory*` roles (the old "skips 3 roles" expectation was wrong: different names).
- Step 9 decided yes for Cursor, through the same opt-in installer into `~/.cursor/agents/` (the plugin manifest cannot carry agents); format evidence is the existing `~/.cursor/agents` files.
- Step 10: mapping written in `skills/agent-workflow/references/{codex,cursor}-tools.md`; the review sub-agent stays a generic read-only child, no extra role. Live run on Codex is not done.
- Not verified: generated `.toml` against a real parser, and anything on a real Codex or Cursor.

## Decisions for you

- **A. Source of truth:** this repo replaces `~/.cursor` agents, commands, rules and `link-to-claude.sh` once step 6 passes (recommended), or both stay and you keep them in sync by hand.
- **B. Release shape:** Phase 1 first and use it for a while (recommended), or one release with both phases.
- **C. Implicit loading:** plan skills fire only when you type them (needs step 1d to be possible on each host), or the model may pick them from the description.
- **D. Old copies:** after step 6, move `~/.claude/{agents,commands,skills}` duplicates to a backup folder (I only do this when you say yes).

## Risks and not covered

- Codex and Cursor field names come from other plugins' installed copies, not from a run; step 1 may change steps 5 to 9.
- Codex binary is not on this machine's PATH, so Codex tests depend on you.
- Hooks for Windows (`.cmd` wrappers) are out of scope.
- Gemini, OpenCode and the rest are out of scope; the layout leaves room (`gemini-extension.json` plus `AGENTS.md`).
- No license, author or git repo yet.
