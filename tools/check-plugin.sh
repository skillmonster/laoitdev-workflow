#!/usr/bin/env bash
# check-plugin.sh: static checks for the plugin (run from anywhere). Exit 1 on any failure.
root="$(cd "${0%/*}/.." && pwd -P)"; cd "$root" || exit 2
fail=0; bad() { echo "FAIL  $1"; fail=1; }
# 1 every skill folder has SKILL.md whose name: equals the folder
for d in skills/*/; do n="${d#skills/}"; n="${n%/}"
  [ -f "$d/SKILL.md" ] || { bad "no SKILL.md in $d"; continue; }
  grep -q "^name: $n\$" "$d/SKILL.md" || bad "name in $d/SKILL.md is not '$n'"
done
# 2 every <plugin-root>/path and ${CLAUDE_PLUGIN_ROOT}/path written in skills, agents, hooks exists
grep -rIoh '\(<plugin-root>\|\${CLAUDE_PLUGIN_ROOT}\|{{PLUGIN_ROOT}}\)/[A-Za-z0-9_./-]*' skills agents agents-src codex cursor hooks/*.json | sed 's#^[^/]*/##' | sed 's#[./]*$##' | sort -u | while read -r p; do
  [ -e "$p" ] || echo "FAIL  missing path: $p"; done | grep . && fail=1
# 3 no host variable left in skills
grep -rIn 'CLAUDE_PLUGIN_ROOT\|CLAUDE_SKILL_DIR' skills && bad "host variable in skills"
# 4 no graph-tool leftovers
grep -rIil 'codebase-memory\|search_graph\|trace_path' skills agents hooks/*.json hooks/session-start.sh >/dev/null && bad "codebase-memory leftover"
# 5 generated agent files are up to date
bash tools/build-hosts.sh --check >/dev/null || bad "generated agent files are stale (run tools/build-hosts.sh)"
# 6 JSON files parse
for f in .claude-plugin/*.json .codex-plugin/plugin.json .cursor-plugin/plugin.json .agents/plugins/marketplace.json hooks/*.json; do
  python3 -c "import json,sys;json.load(open('$f'))" 2>/dev/null || bad "bad JSON $f"; done
# 7 the SKILL.md of a start-* skill stays at most 12 KB (the rest goes in references/)
for f in skills/start-*/SKILL.md; do [ -f "$f" ] || continue
  [ "$(wc -c < "$f")" -le 12288 ] || bad "$f is over 12 KB (move detail into references/)"; done
# 8 the raw SQL checker still finds what it must
bash tools/test-check-raw-sql.sh || fail=1
[ $fail = 0 ] && echo "OK: plugin checks passed ($(ls skills | wc -l | tr -d ' ') skills)"; exit $fail
