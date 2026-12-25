#!/usr/bin/env bash
# Copy the backend-standard starter files into a new Go project.
# Usage: scaffold-be.sh <target dir> <module path> <fiber-v2|fiber-v3|echo-v5> <mysql|postgres> [classic|coded]
# Copies skills/backend-standard/assets/common/ plus the folder of the one framework and of the one
# response standard chosen (default classic), so a file of another one can never be left behind. Picks the database file and first migration for the
# engine, replaces {module} with the module path. The files are the same for Architecture clean and package.
# Runs no go command: the printed next step creates go.mod. Refuses a target that has one.
set -euo pipefail

if [ $# -lt 4 ] || [ $# -gt 5 ]; then
  echo "usage: $0 <target dir> <module path> <fiber-v2|fiber-v3|echo-v5> <mysql|postgres> [classic|coded]" >&2
  exit 2
fi
target=$1 module=$2 framework=$3 engine=$4 response=${5:-classic}
case "$framework" in
  fiber-v2) web="github.com/gofiber/fiber/v2" ;;
  fiber-v3) web="github.com/gofiber/fiber/v3" ;;
  echo-v5) web="github.com/labstack/echo/v5" ;;
  *) echo "framework must be fiber-v2, fiber-v3 or echo-v5, got '$framework'" >&2; exit 2 ;;
esac
case "$engine" in mysql|postgres) ;; *) echo "engine must be mysql or postgres, got '$engine'" >&2; exit 2 ;; esac
case "$response" in classic|coded) ;; *) echo "response must be classic or coded, got '$response'" >&2; exit 2 ;; esac

assets="$(cd "$(dirname "$0")/.." && pwd)/skills/backend-standard/assets"
if [ -e "$target/go.mod" ]; then
  echo "refusing: $target already has go.mod (a half-built repo is finished by feature plans, not scaffolded)" >&2
  exit 1
fi

mkdir -p "$target"
copy() { # copy <src file> <dest relative path>
  mkdir -p "$target/$(dirname "$2")"
  sed "s#{module}#$module#g" "$1" > "$target/$2"
}

for part in common "$framework" "response/$response/common" "response/$response/$framework"; do
  while IFS= read -r f; do
    rel=${f#"$assets/$part/"}
    case "$rel" in internal/database/*|migrations/*) continue ;; esac # the engine decides these
    copy "$f" "$rel"
  done < <(find "$assets/$part" -type f | sort)
done

if [ "$engine" = postgres ]; then suffix=_postgres driver="github.com/jackc/pgx/v5"; else suffix="" driver="github.com/go-sql-driver/mysql"; fi
copy "$assets/common/internal/database/db$suffix.go" internal/database/db.go
copy "$assets/common/internal/database/db${suffix}_test.go" internal/database/db_test.go
copy "$assets/common/migrations/001_init$suffix.sql" migrations/001_init.sql

if [ "$engine" = postgres ]; then
  sed 's#"DB_PORT", "3306").*#"DB_PORT", "5432"),#; s#"DB_USER", "root"#"DB_USER", "postgres"#' "$target/internal/config/config.go" > "$target/config.tmp"
  mv "$target/config.tmp" "$target/internal/config/config.go"
  grep -q '"DB_PORT", "5432"' "$target/internal/config/config.go" || { echo "internal error: DB_PORT not set for postgres" >&2; exit 1; }
fi
if grep -rq '{module}' "$target"; then echo "internal error: {module} left in $target" >&2; exit 1; fi

echo "Copied $(find "$target" -type f | wc -l | tr -d ' ') files into $target ($framework, $engine, response $response)."
echo "Next, from $target (bootstrap.md step 1):"
echo "  go mod init $module && go get $web github.com/Masterminds/squirrel go.uber.org/zap github.com/go-playground/validator/v10 $driver && go mod tidy"
echo "Then set the DB_* variables and CORS_ALLOW_ORIGINS; the Auth middleware is a stub until the backend-auth task."
