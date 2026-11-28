#!/usr/bin/env bash
# Compile a fixed set of MUI API usages against the MUI installed for a project and
# compare with what this skill documents for that major. Types only; nothing is run.
# usage: mui-probe.sh <project-dir>     exit: 0 all match, 1 mismatch, 2 cannot probe, 3 unsupported major
set -u
HERE="$(cd "$(dirname "$0")" && pwd)"
proj="$(cd "${1:-.}" && pwd)"

d="$proj"; root=""
while [ "$d" != "/" ]; do
  if [ -f "$d/node_modules/@mui/material/package.json" ]; then root="$d"; break; fi
  d="$(dirname "$d")"
done
[ -n "$root" ] || { echo "CANNOT PROBE: no node_modules/@mui/material at or above $proj"; exit 2; }

ver="$(node -p "require('$root/node_modules/@mui/material/package.json').version")"
major="${ver%%.*}"
case "$major" in
  7) col=2 ;;
  9) col=3 ;;
  *) echo "UNSUPPORTED: @mui/material $ver (this probe documents majors 7 and 9)"; exit 3 ;;
esac

tsc="$root/node_modules/.bin/tsc"
[ -x "$tsc" ] || tsc="$(command -v tsc || true)"
[ -n "$tsc" ] || { echo "CANNOT PROBE: no tsc found (install typescript in the project)"; exit 2; }

tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
cp "$HERE/mui-probe.tsx" "$tmp/probe.tsx"
ln -s "$root/node_modules" "$tmp/node_modules"
cat > "$tmp/tsconfig.json" <<'JSON'
{"compilerOptions":{"target":"ES2022","module":"ESNext","moduleResolution":"bundler","jsx":"react-jsx","strict":true,"noEmit":true,"skipLibCheck":true,"types":[],"lib":["ES2022","DOM"]},"files":["probe.tsx"]}
JSON
( cd "$tmp" && "$tsc" -p . --pretty false ) > "$tmp/out" 2>&1 || true
if grep -q 'TS2307' "$tmp/out"; then echo "CANNOT PROBE: MUI modules did not resolve"; head -3 "$tmp/out"; exit 2; fi

grep -E '^probe\.tsx\(' "$tmp/out" | sed -E 's/^probe\.tsx\(([0-9]+),.*/\1/' | sort -u > "$tmp/errlines"
: > "$tmp/actual"
for entry in $(grep -n '^export const p[0-9]' "$tmp/probe.tsx" | sed -E 's/^([0-9]+):export const (p[0-9]+).*/\1:\2/'); do
  ln="${entry%%:*}"; id="${entry##*:}"
  if grep -qx "$ln" "$tmp/errlines"; then echo "$id ERR" >> "$tmp/actual"; else echo "$id OK" >> "$tmp/actual"; fi
done
if [ -e "$root/node_modules/@mui/icons-material/InfoOutline.js" ]; then echo "p27 OK" >> "$tmp/actual"; else echo "p27 ERR" >> "$tmp/actual"; fi

echo "@mui/material $ver (major $major) - probe vs documented"
bad=0; n=0
while IFS=$'\t' read -r id e7 e9 rule; do
  [ -n "$id" ] || continue
  case "$id" in \#*) continue ;; esac
  if [ "$col" = 2 ]; then want="$e7"; else want="$e9"; fi
  got="$(grep "^$id " "$tmp/actual" | cut -d' ' -f2)"
  n=$((n+1))
  if [ "$got" = "$want" ]; then s=MATCH; else s=MISMATCH; bad=$((bad+1)); fi
  printf '%-8s %s documented=%s actual=%s  %s\n' "$s" "$id" "$want" "${got:-?}" "$rule"
done < "$HERE/mui-probe-expected.tsv"
echo "$n checks, $bad mismatch"
[ "$bad" -eq 0 ]
