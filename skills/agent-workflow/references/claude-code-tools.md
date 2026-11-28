# Tool names on Claude Code

| Action in these skills | Claude Code |
|---|---|
| invoke a skill or plan command | `Skill` tool, or the slash command `/laoitdev-workflow:<name>` (`/<name>` when unambiguous) |
| dispatch a sub-agent for a plan task | `Agent` tool with `subagent_type` `laoitdev-workflow:<agent>` (`designer`, `contract`, `backend`, `frontend`, `mobile`) |
| fresh read-only reviewer (`review-standards`) | `Agent` tool, `subagent_type` `general-purpose` |
| read a file, search, run a command | `Read`, `Grep`/`Glob`, `Bash` |
| ask the user a question | `AskUserQuestion` |

Status: run (this plugin loads and validates here).
