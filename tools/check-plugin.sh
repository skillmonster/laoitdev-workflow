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
# 9 framework code only in the files of that framework: neutral files hold none, Fiber and Echo files none of the other
fiber='gofiber/|fiber\.[A-Z]|BodyParser|UserContext\(|c\.Locals\(|c\.Params\(|c\.Bind\(\)'
echo_='labstack/|\*echo\.|echo\.[A-Z]|echomw\.'
neutral="$(find skills/backend-* skills/structured-logging skills/observability -name '*.md' ! -path '*http-fiber*' ! -path '*http-echo*' ! -path '*/backend-standard/*')
skills/backend-standard/references/arch-clean.md
skills/backend-standard/references/arch-package.md
$(find skills/backend-standard/assets/common skills/backend-standard/assets/response/*/common skills/observability/assets/go/common -name '*.go')"
code() { awk '/^```go/ {on = 1; next} /^```/ {on = 0} on || FILENAME ~ /\.go$/ {print FILENAME ":" FNR ":" $0}' "$@"; } # prose may name a framework
printf '%s\n' "$neutral" | while read -r f; do code "$f"; done | grep -E "$fiber|$echo_" && bad "framework code in a neutral file"
find skills/*/references skills/*/assets \( -path '*http-echo*' -o -path '*echo-v5*' \) -type f | while read -r f; do code "$f"; done | grep -E "$fiber" && bad "Fiber code in an Echo file"
find skills/*/references skills/*/assets \( -path '*http-fiber*' -o -path '*fiber-v*' \) -type f | while read -r f; do code "$f"; done | grep -E "$echo_" && bad "Echo code in a Fiber file"
# 10 the framework checker still finds what it must
bash tools/test-check-framework.sh || fail=1
# 11 the starter files of both response standards hold nothing of either; the checker still finds what it must
grep -rnE 'New(Internal|Business)Error\(|Entity(NotFound|Exists)\(|apperr\.(Unauthorized|Forbidden|TooManyRequests|New\(|Code[A-Z])|FlatSuccess|"(message|code)"[[:space:]]*:' --include='*.go' --exclude-dir=response skills/backend-standard/assets skills/observability/assets && bad "a shared starter file uses one response standard"
python3 tools/test-check-response.py || fail=1
grep -rlE '(apperr|errors)\.(New(Internal|Business)Error|Entity(NotFound|Exists)|Unauthorized|Forbidden|TooManyRequests)\(' --include='*.md' skills | cut -d/ -f2 | sort -u | while read -r d; do
  grep -rqE 'Response: classic|Response router' --include='*.md' "skills/$d" || echo "FAIL  $d has classic samples and does not name the response standard"; done | grep . && fail=1
# 12 the version calculator gives the documented number
bash tools/test-next-version.sh || fail=1
# 13 every .md file a skill or agent names exists
python3 tools/check-links.py || bad "dead link to a reference file"
[ $fail = 0 ] && echo "OK: plugin checks passed ($(ls skills | wc -l | tr -d ' ') skills)"; exit $fail
