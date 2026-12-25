#!/usr/bin/env bash
# Find raw SQL strings in Go code that should be built with Squirrel (backend-mysql, backend-postgres).
# Usage: check-raw-sql.sh <go repo> [file.go ...]
# Without files: only statements touched by uncommitted changes (git diff HEAD plus untracked files), so
# old raw SQL is not reported. A project without git has no old code to tell apart: every .go file is read.
# With files: every statement in them.
# Allowed: `// raw sql: <reason>` on the line of the string or up to 2 lines above; tests; migrations.
# Exit 0 clean, 1 raw SQL found, 2 usage.
# shortcut: finds upper-case SQL only; add lower case when a project writes it.
set -euo pipefail

[ $# -ge 1 ] && [ -d "$1" ] || { echo "usage: $0 <go repo> [file.go ...]" >&2; exit 2; }
cd "$1"; shift

# scan <file> <changed line numbers, or "all">
scan() {
  LC_ALL=C awk -v file="$1" -v lines="$2" '
    BEGIN { all = (lines == "all"); n = split(lines, a, " "); for (i = 1; i <= n; i++) changed[a[i]] = 1; state = "code" }
    # state: code, str ("..."), raw (`...`), block (/* */). A string is judged when it ends.
    function end_string(   i, hit) {
      state = "code"
      if (buf !~ /^[ \t\n]*(SELECT|INSERT INTO|REPLACE INTO|UPDATE|DELETE FROM|WITH)[ \t\n]/) return
      if (before ~ /Prefix\($/ && buf ~ /^WITH /) return # Prefix("WITH x AS (?)", inner) is the builder
      hit = all; for (i = start; i <= NR; i++) if (i in changed) hit = 1
      if (!hit || (ok > 0 && ok >= start - 2)) return
      gsub(/[ \t\n]+/, " ", buf); print file ":" start ": raw SQL: " substr(buf, 1, 110); found = 1
    }
    {
      if (state == "str") state = "code" # an interpreted string never spans lines
      if (state == "code" && $0 ~ /\/\/ raw sql: *[^ ]/) ok = NR
      len = length($0)
      for (k = 1; k <= len; k++) {
        c = substr($0, k, 1); two = substr($0, k, 2)
        if (state == "code") {
          if (two == "//") break
          if (two == "/*") { state = "block"; k++ }
          else if (c == "\"" || c == "`") { state = (c == "`" ? "raw" : "str"); start = NR; buf = ""; before = substr($0, 1, k - 1) }
          else if (c == "\047") { k += (substr($0, k + 1, 1) == "\\" ? 3 : 2) } # a rune such as a quote or backtick
        }
        else if (state == "block") { if (two == "*/") { state = "code"; k++ } }
        else if (state == "str" && c == "\\") { buf = buf c substr($0, k + 1, 1); k++ }
        else if ((state == "str" && c == "\"") || (state == "raw" && c == "`")) end_string()
        else buf = buf c
      }
      if (state == "raw") buf = buf "\n"
    }
    END { exit found }
  ' "$1" | cut -c1-200
}

skip() { case "$1" in *_test.go|*/migrations/*|migrations/*|vendor/*|*/vendor/*) return 0 ;; *.go) return 1 ;; *) return 0 ;; esac; }

out=$(
  if [ $# -gt 0 ]; then
    for f in "$@"; do skip "$f" || scan "$f" all || true; done
  else
    if ! git rev-parse --git-dir >/dev/null 2>&1; then
      find . -name .git -prune -o -name '*.go' -print | sed 's#^\./##' | sort | while IFS= read -r f; do skip "$f" || scan "$f" all || true; done
      exit 0 # leaves the subshell only
    fi
    git -c core.quotepath=off diff --relative --name-only --diff-filter=d HEAD -- | while IFS= read -r f; do
      skip "$f" && continue
      nums=$(git diff --relative -U0 HEAD -- "$f" | awk '/^@@/ { split($3, p, ","); s = substr(p[1], 2); c = (p[2] == "" ? 1 : p[2]); for (i = 0; i < c; i++) printf "%d ", s + i }')
      scan "$f" "$nums" || true
    done
    git -c core.quotepath=off ls-files --others --exclude-standard | while IFS= read -r f; do skip "$f" || scan "$f" all || true; done
  fi
)
[ -z "$out" ] && { echo "OK: no new raw SQL"; exit 0; }
printf '%s\n' "$out"
echo "Build these with Squirrel (backend-standard references/squirrel-recipes.md), or put '// raw sql: <reason>' above when the recipe file allows it." >&2
exit 1
