#!/usr/bin/env bash
# Checks tools/check-framework.sh on small modules: what it must accept and what it must find.
set -euo pipefail
tool="$(cd "$(dirname "$0")" && pwd)/check-framework.sh"
tmp="$(mktemp -d)"; trap 'rm -rf "${tmp:?}"' EXIT
fail=0; n=0
expect() { # expect <name> <exit code> <text in the output> <go.mod require lines> <go code>
  n=$((n + 1)); local d="$tmp/$n" out rc=0
  mkdir -p "$d"; printf 'module x\n\nrequire (\n%s\n)\n' "$4" > "$d/go.mod"; printf 'package x\n%s\n' "$5" > "$d/x.go"
  out=$(bash "$tool" "$d" x.go 2>&1) || rc=$?
  { [ "$rc" = "$2" ] && case "$out" in *"$3"*) true ;; *) false ;; esac; } || { echo "FAIL  check-framework: $1 (exit $rc): $out"; fail=1; }
}
f2='	github.com/gofiber/fiber/v2 v2.52.16' f3='	github.com/gofiber/fiber/v3 v3.8.0' e5='	github.com/labstack/echo/v5 v5.5.0' e4='	github.com/labstack/echo/v4 v4.15.4'
expect "fiber v2" 0 "Framework: fiber-v2" "$f2" 'import "github.com/gofiber/fiber/v2/middleware/cors"'
expect "fiber v3" 0 "Framework: fiber-v3" "$f3" 'var k = c.Get("Authorization")'
expect "echo v5" 0 "Framework: echo-v5" "$e5" 'var id = c.Get("user_id"); var h = c.Request().Header.Get("Authorization")'
expect "indirect does not count" 0 "Framework: echo-v5" "$e5
$f3 // indirect" ''
expect "two frameworks" 1 "more than one" "$e5
$f3" ''
expect "two majors" 1 "more than one" "$f2
$f3" ''
expect "echo v4" 1 "not covered" "$e4" ''
expect "no framework" 2 "no Fiber or Echo" '	go.uber.org/zap v1.27.0' ''
expect "fiber import in echo" 1 "x.go:2" "$e5" 'import f "github.com/gofiber/fiber/v3"'
expect "echo import in fiber" 1 "x.go:2" "$f3" 'import "github.com/labstack/echo/v5/middleware"'
expect "other major" 1 "x.go:2" "$f3" 'import "github.com/gofiber/fiber/v2"'
expect "header through c.Get" 1 "x.go:2" "$e5" 'var k = c.Get("Idempotency-Key")'
expect "header through c.Set" 1 "x.go:2" "$e5" 'func f() { c.Set(echo.HeaderXRequestID, id) }'
expect "c.Bind" 1 "x.go:2" "$e5" 'var err = c.Bind(&req)'
expect "comment" 0 "OK" "$e5" '// never c.Bind(&req)'
[ $fail = 0 ] && echo "OK: check-framework ($n cases)"
exit $fail
