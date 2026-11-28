#!/usr/bin/env bash
# build-hosts.sh [--check]: generate the per-host agent files from agents-src/ (the only place agents are edited).
#   agents/<n>.md          Claude Code: {{PLUGIN_ROOT}} becomes ${CLAUDE_PLUGIN_ROOT}
#   codex/agents/<n>.toml  Codex role file (name laoitdev-<n>); {{PLUGIN_ROOT}} is kept, install-agents.sh fills it in
#   cursor/agents/<n>.md   Cursor agent file (name laoitdev-<n>); {{PLUGIN_ROOT}} is kept, install-agents.sh fills it in
# With --check nothing is written; exit 1 if a generated file is missing or stale.
root="$(cd "${0%/*}/.." && pwd -P)"; cd "$root" || exit 2
mode="${1:-}"; fail=0
tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
emit() { # <dest>; content is in $tmp (no pipe, so $fail survives)
  if [ "$mode" = "--check" ]; then cmp -s "$tmp" "$1" || { echo "STALE  $1"; fail=1; }
  else mkdir -p "${1%/*}" && cp "$tmp" "$1"; fi
}
for src in agents-src/*.md; do
  n="${src##*/}"; n="${n%.md}"
  sed 's|{{PLUGIN_ROOT}}|${CLAUDE_PLUGIN_ROOT}|g' "$src" > "$tmp"; emit "agents/$n.md"
  sed "s|^name: $n\$|name: laoitdev-$n|" "$src" > "$tmp"; emit "cursor/agents/$n.md"
  desc="$(sed -n 's/^description: //p' "$src" | head -1 | sed 's/\\/\\\\/g; s/"/\\"/g')"
  body="$(awk 'BEGIN{n=0} /^---$/ && n<2 {n++; next} n>=2' "$src")"
  case "$body" in *"'''"*) echo "FAIL   $src contains ''' (cannot sit in a TOML literal string)"; fail=1; continue ;; esac
  # Literal multi-line string ('''): no escape processing, so the body is stored as written.
  printf 'name = "laoitdev-%s"\ndescription = "%s"\nsandbox_mode = "workspace-write"\ndeveloper_instructions = '"'''"'\n%s\n'"'''"'\n' "$n" "$desc" "$body" > "$tmp"; emit "codex/agents/$n.toml"
done
[ "$mode" = "--check" ] && [ $fail = 0 ] && echo "OK: generated agent files are up to date"
exit $fail
