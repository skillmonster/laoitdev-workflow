#!/usr/bin/env bash
# Checks skills/github-flow/scripts/next-version.sh: the last tag and the commits since it give one number.
set -euo pipefail
tool="$(cd "$(dirname "$0")/.." && pwd)/skills/github-flow/scripts/next-version.sh"
tmp="$(mktemp -d)"; trap 'rm -rf "${tmp:?}"' EXIT
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@t GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@t
fail=0; n=0
expect() { # expect <last tag or -> <number, or "none"> <commit message>...
  n=$((n + 1)); local tag=$1 want=$2 got d="$tmp/$n"; shift 2
  git init -q "$d"; git -C "$d" commit -q --allow-empty -m "chore: start"
  [ "$tag" = - ] || git -C "$d" tag "$tag"
  for m in "$@"; do git -C "$d" commit -q --allow-empty -m "$m"; done
  got=$(cd "$d" && bash "$tool") || got=none
  [ "$got" = "$want" ] || { echo "FAIL  next-version: $tag + $* = $got, want $want"; fail=1; }
}
expect v0.11.1 0.12.0 "feat: a"
expect v0.11.1 0.12.0 "fix: a" "feat(api): b" "docs: c"
expect v0.11.1 0.11.2 "fix: a"
expect v0.11.1 0.12.0 "feat(api)!: a"
expect v0.11.1 0.12.0 $'fix: a\n\nBREAKING CHANGE: b'
expect v0.11.1 none "docs: a" "chore: b"
expect v1.4.2 1.5.0 "feat: a"
expect v1.4.2 1.4.3 "perf: a"
expect v1.4.2 2.0.0 "fix(auth)!: a"
expect - 0.1.0 "fix: a"
[ $fail = 0 ] && echo "OK: next-version ($n cases)"
exit $fail
