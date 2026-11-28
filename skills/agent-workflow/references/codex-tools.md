# Tool names on Codex

Status: read from the superpowers Codex notes and `~/.codex/agents/*.toml`; not run with this plugin. If your tool list disagrees with this table, trust the tool list.

| Action in these skills | Codex |
|---|---|
| invoke a skill or plan command | open: confirm the invocation name in the host spike (`docs/hosts.md`); until then read the skill's `SKILL.md` by path |
| dispatch a sub-agent for a plan task | `spawn_agent` with `agent_type` `laoitdev-<agent>` (`laoitdev-backend`, `laoitdev-frontend`, `laoitdev-designer`, `laoitdev-contract`, `laoitdev-mobile`); Codex 0.145+ and `[features] multi_agent = true` in `~/.codex/config.toml`. The role files exist only after `bash <plugin-root>/tools/install-agents.sh codex --apply`; without them set the plan to `Execution: inline` |
| fresh read-only reviewer | `spawn_agent {fork_turns: "none"}` so the child does not inherit this transcript |
| wait for a child | `wait_agent` with a long timeout (5-10 minutes); do not poll |
| read a file, search, run a command | the host's file and shell tools |

Role files for this plugin are generated into `codex/agents/` by `tools/build-hosts.sh` and copied by `tools/install-agents.sh codex`; the plugin never writes into `~/.codex` itself. All five roles use `sandbox_mode = "workspace-write"` because they write files; the review sub-agent stays a generic read-only child (`spawn_agent {fork_turns: "none"}`) told not to edit.
