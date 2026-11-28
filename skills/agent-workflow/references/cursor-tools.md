# Tool names on Cursor

Status: open. The superpowers porting guide lists Cursor as having a Claude Code compatible tool surface; this plugin has not been run on Cursor yet, so confirm each row in the host spike (`docs/hosts.md`).

| Action in these skills | Cursor |
|---|---|
| invoke a skill or plan command | the skill's own name or `/<name>`; confirm in the spike |
| dispatch a sub-agent for a plan task | Cursor's sub-agent tool with the agent `laoitdev-<agent>` (`laoitdev-backend` and so on). The agent files exist only after `bash <plugin-root>/tools/install-agents.sh cursor --apply` (copies to `~/.cursor/agents/`); without them set the plan to `Execution: inline` |
| fresh read-only reviewer | Cursor's generic sub-agent (`generalPurpose`) |
| read a file, search, run a command | the host's file and shell tools |
