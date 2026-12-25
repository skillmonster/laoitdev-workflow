#!/usr/bin/env bash
# One web framework per Go module: name it, and find code of another one.
# Usage: check-framework.sh <go repo> [file.go ...]
# Prints "Framework: fiber-v2 | fiber-v3 | echo-v5" (the reference and starter names of backend-standard).
# Fails when go.mod requires two of them or an unsupported major, when a .go file imports another one, and,
# on Echo, when a file uses a call that compiles but means something else than on Fiber: c.Get/c.Set with a
# header name, or c.Bind (it merges path, query and body, so a body id can replace the id of the URL).
# The Echo calls are checked in the files given, else in uncommitted changes, else (no git) in every file.
# Exit 0 clean, 1 problem found, 2 usage or no framework in go.mod.
set -euo pipefail

[ $# -ge 1 ] && [ -f "$1/go.mod" ] || { echo "usage: $0 <go repo with go.mod> [file.go ...]" >&2; exit 2; }
cd "$1"; shift
fail=0; bad() { printf '%s\n' "$1"; fail=1; }

web='github\.com/(gofiber/fiber|labstack/echo)(/v[0-9]+)?'
found=$(grep -v '// indirect' go.mod | grep -oE "$web[[:space:]]+v[0-9]" | awk '{print $1}' | sort -u || true)
[ -n "$found" ] || { echo "no Fiber or Echo in go.mod" >&2; exit 2; }
if [ "$(printf '%s\n' "$found" | wc -l)" -gt 1 ]; then
  bad "go.mod requires more than one web framework: $(echo $found). Ask which one to keep."
  exit 1
fi
case "$found" in
  github.com/gofiber/fiber/v2) name=fiber-v2 ;;
  github.com/gofiber/fiber/v3) name=fiber-v3 ;;
  github.com/labstack/echo/v5) name=echo-v5 ;;
  *) bad "$found is not covered by backend-standard (fiber v2, fiber v3, echo v5). Ask which rules to follow."; exit 1 ;;
esac
echo "Framework: $name"

all() { find . -name '*.go' -not -path './vendor/*' -not -path './.git/*'; }
# An import line is an optional alias and one quoted path; keep those of a web framework that is not $found.
hits=$(all | while IFS= read -r f; do
  grep -nHE "^[[:space:]]*(import[[:space:]]+)?([A-Za-z_.][A-Za-z0-9_]*[[:space:]]+)?\"$web[\"/]" "$f" | grep -vE "\"$found[\"/]" || true
done)
[ -z "$hits" ] || bad "Import of another framework:
$hits"

if [ "$name" = echo-v5 ]; then
  if [ $# -gt 0 ]; then files=$(printf '%s\n' "$@")
  elif git rev-parse --git-dir >/dev/null 2>&1; then
    files=$( (git -c core.quotepath=off diff --relative --name-only --diff-filter=d HEAD -- 2>/dev/null || true; git -c core.quotepath=off ls-files --others --exclude-standard) | sort -u)
  else files=$(all); fi
  hits=$(printf '%s\n' "$files" | while IFS= read -r f; do
    case "$f" in vendor/*) continue ;; *.go) ;; *) continue ;; esac
    grep -nHE '(^|[^A-Za-z0-9_.])c\.((Get|Set)\(("[A-Z]|echo\.Header)|Bind\()' "$f" | grep -vE '^[^:]*:[0-9]+:[[:space:]]*//' || true
  done)
  [ -z "$hits" ] || bad "Call that does something else on Echo (backend-standard references/echo-v5.md: headers are c.Request().Header and c.Response().Header(); bind with echo.BindBody, BindQueryParams or BindPathValues):
$hits"
fi
[ $fail = 0 ] && echo "OK: one framework"
exit $fail
