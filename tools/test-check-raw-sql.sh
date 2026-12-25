#!/usr/bin/env bash
# Self-check of check-raw-sql.sh on a throwaway repo. Run by check-plugin.sh.
set -euo pipefail
check="$(cd "$(dirname "$0")" && pwd)/check-raw-sql.sh"
d=$(mktemp -d); trap 'rm -rf "$d"' EXIT; cd "$d"
git init -q; git config user.email t@example.com; git config user.name t
cat > old.go <<'GO'
package r

const oldQ = `
	SELECT id
	FROM users
	WHERE id = $1`

const other = "SELECT id FROM teams"
GO
git add . && git commit -qm old
fail() { echo "FAIL  check-raw-sql: $1"; exit 1; }
bash "$check" . >/dev/null || fail "reported old raw SQL that nobody touched"

sed -i.bak 's/WHERE id/WHERE org_id/' old.go && rm old.go.bak
cat > new.go <<'GO'
package r

var a = "UPDATE users SET a = 1"
var b = `DELETE FROM users`
var c = db.QueryRow(ctx,
	`
	WITH x AS (SELECT 1)
	SELECT * FROM x`)

// raw sql: recursive CTE, squirrel has no builder for it
const ok1 = `
	WITH RECURSIVE t AS (SELECT 1) SELECT * FROM t`

// raw sql:
var noReason = "SELECT 1 FROM t"
var ok2 = psql.Select("a").Prefix("WITH r AS (?)", inner).Suffix("FOR UPDATE SKIP LOCKED")
var ok3 = squirrel.Expr("EXISTS (?)", inner)
var ok4 = "Select a file" + `
some help text
SELECT is only a word here`
// var ok5 = "SELECT 1 FROM t"
var glued = `SELECT a FROM ` + tbl + `
SELECT b FROM t` // closes and opens a string on one line
var rune, quoted = '"', '`'
var after = "DELETE FROM t WHERE a = 1"
var whole = squirrel.Expr("SELECT id FROM t WHERE a = ?", 1)
GO
printf 'package r\n\nvar q = "SELECT 1 FROM t"\n' > a_test.go
got=$(bash "$check" . 2>/dev/null | cut -d: -f1,2 | sort | tr '\n' ' ') || true
[ "$got" = "new.go:15 new.go:22 new.go:22 new.go:25 new.go:26 new.go:3 new.go:4 new.go:6 old.go:3 " ] || fail "got: $got"
[ "$(bash "$check" . old.go 2>/dev/null | wc -l | tr -d ' ')" = 2 ] || fail "file mode did not list every statement"
n=$(mktemp -d); trap 'rm -rf "$d" "$n"' EXIT; mkdir -p "$n/internal" "$n/vendor/x" # a project without git: everything is new
cp old.go "$n/internal/"; cp old.go "$n/vendor/x/"; cp a_test.go "$n/"
[ "$(bash "$check" "$n" 2>/dev/null | cut -d: -f1,2 | tr '\n' ' ')" = "internal/old.go:3 internal/old.go:8 " ] || fail "without git"
rm "$n/internal/old.go"; bash "$check" "$n" >/dev/null || fail "clean project without git"
