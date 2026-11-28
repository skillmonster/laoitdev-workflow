# Plan: plugin `laoitdev-workflow`

Status: draft, waiting for approval. No plugin files written yet.
Source of truth: `~/.claude` (agents and commands are byte-identical to `~/.cursor`; checked with diff).
Output folder: `~/workspace/laoitdev-workflow/` (proposed; change if you prefer another place).

## Contents

| Part | Count | Source | Notes |
|---|---|---|---|
| agents/ | 5 | `~/.claude/agents/{designer,contract,backend,frontend,mobile}.md` | drop the 3 `codebase-memory*` agents |
| commands/ | 6 | `~/.claude/commands/*.md` | `project-profile` included (see "Project profile" below) |
| review-standards/ | 5 | `~/.claude/review-standards/{profile,plan,handoff,code,ux}.md` | mode files that `/review-standards` reads; **not a command, easy to miss** |
| agent-refs/ | 3 | `~/.claude/agent-refs/designer-*.md` | read by `designer` |
| skills/ | 38 + transitive | see list | copy with `cp -RL` (some are symlinks, e.g. `ponytail`) |
| tools/ | 1 | `~/.cursor/tools/resolve-skill.sh` | add the plugin's own `skills/` as the last lookup level |
| workflow rule | 1 | `~/.cursor/rules/agent-workflow.mdc` | becomes skill `agent-workflow` plus a SessionStart hook |

Skills kept (every name that agents, commands or review-standards read): backend-crud, backend-error-validation,
backend-file-upload, backend-logging, backend-mysql, backend-postgres, backend-request-response, backend-standard,
feature-architecture, flutter-app-architecture, flutter-app-standard, flutter-app-state, flutter-app-testing,
flutter-app-ui, frontend-design, frontend-filter-pattern, frontend-i18n, frontend-standard, frontend-theme-mui,
frontend-theme-shadcn, github-flow, material-react-table, motion-audit, nextjs-server-actions, nextjs-standard,
ponytail, ponytail-review, prototype, react-standard, react-tanstack-router, structured-logging, tanstack-form,
tanstack-query, ui-audit, ui-design, ux-heuristics, zod-schema, zustand-store.
Left out: codebase-memory, ponytail-audit, ponytail-debt, dart-*, craft-anything, i-have-adhd, and the creative
skills (design, brand, slides ...) that sub-agents never read.

## Tasks

1. **Spike: path variable.** In a throwaway plugin, check that `${CLAUDE_PLUGIN_ROOT}` is substituted inside command,
   agent and skill markdown (it is documented for hooks and MCP config; markdown is not confirmed).
   done-when: a command prints the resolved path. If not substituted, fall back to option B under Decisions.
2. **Scaffold + copy.** Create `.claude-plugin/plugin.json` (name `laoitdev-workflow`, version `0.1.0`) and copy the
   parts in the table. done-when: tree matches the table.
3. **Remove codebase-memory.** Edit 7 places: `plan-be` line 31, `plan-fe` line 43, `plan-mobile` line 33,
   `plan-contract` line 53, `backend` line 32, `frontend` line 32, `mobile` line 30. Use `rg` only, and drop the
   sentence "say so in the plan header". Also `project-profile` step 5 (the whole codebase-memory check and the
   "Structural questions ..." convention) and step 5a (`trace_path` / `check_index_coverage`), and
   `review-standards/profile.md` (mentions codebase-memory). done-when: `grep -ri "codebase-memory\|search_graph\|trace_path\|check_index_coverage"` over the plugin returns nothing.
4. **Rewrite hardcoded paths.** 14 uses of `~/.cursor/tools/resolve-skill.sh`, 5 of `~/.claude/review-standards/`,
   3 of `~/.claude/agent-refs/`, 1 of `~/.cursor/commands/review-standards.md`, plus `~/.claude/skills` in text.
   All become `${CLAUDE_PLUGIN_ROOT}/...`. done-when: no `~/.cursor` and no `~/.claude` left.
5. **resolve-skill.sh.** Keep the order project, user, central; add the plugin's `skills/` as the last level, found
   from the script's own location (`$(dirname "$0")/../skills`). Project overrides must still win.
   done-when: `--explain ponytail` works on a machine with an empty `~/.claude/skills`.
6. **Workflow rule.** Turn `agent-workflow.mdc` into `skills/agent-workflow/SKILL.md`, and add a SessionStart hook
   that injects it (matches the old `alwaysApply: true`). Remove the line about `codebase-memory-mcp.mdc`.
   done-when: a fresh session in an empty folder shows the rule in context.
7. **Transitive skill check.** Grep the 38 skills for names of other skills they read (for example `nextjs-nuqs`) and
   add any that are missing. done-when: every referenced skill name resolves.
8. **Local marketplace + install test.** Add `.claude-plugin/marketplace.json`, install from the folder, then move
   the old copies out of `~/.claude/agents` and `~/.claude/commands` (move, do not delete) so names do not clash.
   done-when: `/laoitdev-workflow:plan-be` runs on a sample repo and `resolve-skill.sh` finds skills from the plugin.
9. **Review.** Run `/review-standards` style checks by hand over the finished plugin (no mode fits a plugin plan).

## Project profile

`commands/project-profile.md` is already in the list and is copied in task 2. Two things go with it: the
`review-standards/profile.md` mode (step 6 of the command calls `/review-standards profile`) and the edit in
task 3 for step 5 and 5a. If you meant something else by "project-profiles", for example `skills-profile.sh`
(moves the creative skills in and out), say so; it is currently out of scope.

## Decisions for you

- **A. Workflow rule:** SessionStart hook (recommended, same as before) or only a skill the model loads when it sees a feature request.
- **B. Paths if the spike fails:** ship the plugin as a git repo and keep one symlink step in a setup script, or inline the content.
- **C. Command names:** after install they are `/laoitdev-workflow:plan-fe` and so on; the workflow text says `/plan-fe` and works only if the short form resolves.
- **D. Verify scripts** (`verify-agent-workflow.sh`, `verify-skill-lookup.sh`, `verify-version-split.sh`): left out (they test the old `~/.cursor` layout). Rewrite them for the plugin later?

## Not covered

`CLAUDE.md` rules (bun only, "show the plan and stop") stay in your own `~/.claude/CLAUDE.md`; a plugin cannot ship them.
