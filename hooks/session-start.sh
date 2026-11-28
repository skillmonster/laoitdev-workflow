#!/usr/bin/env bash
# Inject the workflow rule at session start. One JSON shape per host (a host that reads
# two shapes would inject twice): Cursor wants additional_context; Claude Code and Codex
# want hookSpecificOutput.additionalContext.
root="$(cd "${0%/*}/.." && pwd -P)"
f="$root/skills/agent-workflow/SKILL.md"
[ -f "$f" ] || exit 0
# The workflow runs only in a workspace profiled by /project-profile (an AGENTS.md with repos:).
# Elsewhere the full rule (about 2.4K tokens) would never be used, so inject one line instead.
ws="${CLAUDE_PROJECT_DIR:-$PWD}"
if grep -qs '^repos:' "$ws/AGENTS.md" "$ws/CLAUDE.md"; then
  body="$(awk 'BEGIN{n=0} /^---$/ && n<2 {n++; next} n>=2' "$f")"
  # Section 0 defines the placeholder, so only the text after it gets the real path.
  head="${body%%$'\n'## 1.*}"; rest="${body#"$head"}"
  ctx="Plugin root: $root"$'\n\n'"$head${rest//<plugin-root>/$root}"
else
  ctx="Plugin root: $root. laoitdev-workflow is installed but this folder has no AGENTS.md with repos:, so the workflow rule was not loaded. For feature work here run /laoitdev-workflow:project-profile first (then /laoitdev-workflow:project-scaffold for an empty repo); the full rule is the skill laoitdev-workflow:agent-workflow."
fi
# JSON string escape with bash substitutions (no python or node needed)
ctx="${ctx//\\/\\\\}"; ctx="${ctx//\"/\\\"}"; ctx="${ctx//$'\n'/\\n}"; ctx="${ctx//$'\r'/\\r}"; ctx="${ctx//$'\t'/\\t}"
if [ -n "${CURSOR_VERSION:-}" ]; then
  printf '{"additional_context":"%s"}\n' "$ctx"
else
  printf '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"%s"}}\n' "$ctx"
fi
