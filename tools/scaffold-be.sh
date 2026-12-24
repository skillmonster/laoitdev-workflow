#!/usr/bin/env bash
# Copy the backend-standard starter files into a new Go project.
# Usage: scaffold-be.sh <target dir> <module path> <v2|v3> <mysql|postgres>
# Copies skills/backend-standard/assets/ (v3: the assets/v3/ files over the v2 ones), picks the
# database file and first migration for the engine, replaces {module} with the module path.
# Runs no go command: the printed next step creates go.mod. Refuses a target that has one.
set -euo pipefail

if [ $# -ne 4 ]; then
  echo "usage: $0 <target dir> <module path> <v2|v3> <mysql|postgres>" >&2
  exit 2
fi
target=$1 module=$2 major=$3 engine=$4
case "$major" in v2|v3) ;; *) echo "fiber major must be v2 or v3, got '$major'" >&2; exit 2 ;; esac
case "$engine" in mysql|postgres) ;; *) echo "engine must be mysql or postgres, got '$engine'" >&2; exit 2 ;; esac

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

# v2 tree minus the files the engine choice decides; v3 overlays its own copies afterwards.
while IFS= read -r f; do
  rel=${f#"$assets/"}
  case "$rel" in
    v3/*|internal/database/*|migrations/*) continue ;;
  esac
  copy "$f" "$rel"
done < <(find "$assets" -type f | sort)

if [ "$major" = v3 ]; then
  while IFS= read -r f; do copy "$f" "${f#"$assets/v3/"}"; done < <(find "$assets/v3" -type f | sort)
fi

if [ "$engine" = postgres ]; then
  copy "$assets/internal/database/db_postgres.go" internal/database/db.go
  copy "$assets/internal/database/db_postgres_test.go" internal/database/db_test.go
  copy "$assets/migrations/001_init_postgres.sql" migrations/001_init.sql
else
  copy "$assets/internal/database/db.go" internal/database/db.go
  copy "$assets/internal/database/db_test.go" internal/database/db_test.go
  copy "$assets/migrations/001_init.sql" migrations/001_init.sql
fi

if grep -rq '{module}' "$target"; then echo "internal error: {module} left in $target" >&2; exit 1; fi

fiber="github.com/gofiber/fiber/$major"
if [ "$engine" = postgres ]; then driver="github.com/jackc/pgx/v5"; else driver="github.com/go-sql-driver/mysql"; fi
echo "Copied $(find "$target" -type f | wc -l | tr -d ' ') files into $target (Fiber $major, $engine)."
echo "Next, from $target (bootstrap.md step 1):"
echo "  go mod init $module && go get $fiber github.com/Masterminds/squirrel go.uber.org/zap github.com/go-playground/validator/v10 $driver && go mod tidy"
echo "Then set DB_PORT (postgres: 5432) and CORS_ALLOW_ORIGINS; the Auth middleware is a stub until the backend-auth task."
