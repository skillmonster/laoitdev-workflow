#!/usr/bin/env bash
# Compute the next semantic version from Conventional Commits since the last tag.
#
# This is deliberately the only thing allowed to decide a version number.
# It reads git history and applies fixed rules. Same history, same answer,
# every time, for everyone.
#
#   ./next-version.sh                 -> prints e.g. 1.4.0
#   ./next-version.sh --verbose       -> prints the reasoning
#   ./next-version.sh --prefix api    -> uses api/vX.Y.Z tags
#   ./next-version.sh --pre rc        -> next release candidate, e.g. 1.3.0-rc.2
#                                        (run on develop; release tags stay on main)
#
# Exit codes: 0 ok, 1 nothing to release, 2 usage/repo error.

set -euo pipefail

VERBOSE=0
PREFIX=""
PRE=""

while [[ $# -gt 0 ]]; do
  case "$1" in
    --verbose|-v) VERBOSE=1; shift ;;
    --prefix)     PREFIX="${2:-}"; shift 2 ;;
    --pre)        PRE="${2:-rc}"; shift 2 ;;
    -h|--help)    sed -n '2,12p' "$0"; exit 0 ;;
    *)            echo "unknown option: $1" >&2; exit 2 ;;
  esac
done

git rev-parse --git-dir >/dev/null 2>&1 || { echo "not a git repository" >&2; exit 2; }

if [[ -n "$PREFIX" ]]; then
  TAG_GLOB="${PREFIX}/v[0-9]*"
  TAG_FMT="${PREFIX}/v"
else
  TAG_GLOB="v[0-9]*"
  TAG_FMT="v"
fi

LAST_TAG="$(git tag --list "$TAG_GLOB" --sort=-v:refname | grep -v -- '-' | head -n1 || true)"

if [[ -z "$LAST_TAG" ]]; then
  RANGE="HEAD"
  CUR_MAJOR=0; CUR_MINOR=0; CUR_PATCH=0
  [[ $VERBOSE -eq 1 ]] && echo "no previous tag — treating as first release"
else
  RANGE="${LAST_TAG}..HEAD"
  VER="${LAST_TAG#"$TAG_FMT"}"
  IFS='.' read -r CUR_MAJOR CUR_MINOR CUR_PATCH <<<"$VER"
fi

# Collect commit subjects + bodies, NUL-separated so bodies stay intact.
mapfile -d '' COMMITS < <(git log --format='%B%x00' "$RANGE" 2>/dev/null || true)

BUMP="none"
declare -a BREAKING=() FEATURES=() FIXES=() OTHER=() MALFORMED=()

rank() { case "$1" in major) echo 3;; minor) echo 2;; patch) echo 1;; *) echo 0;; esac; }
raise() { [[ $(rank "$1") -gt $(rank "$BUMP") ]] && BUMP="$1"; return 0; }

CONV_RE='^(feat|fix|refactor|chore|docs|test|perf|build|ci|style|revert)(\([a-z0-9._/-]+\))?(!)?: .+'

for MSG in "${COMMITS[@]}"; do
  # git leaves a newline between NUL-separated records; strip leading blank
  # lines or every subject after the first comes back empty.
  MSG="${MSG#"${MSG%%[![:space:]]*}"}"
  [[ -z "$MSG" ]] && continue
  SUBJECT="$(head -n1 <<<"$MSG")"

  # Merge commits from PRs are noise, not contracts.
  [[ "$SUBJECT" =~ ^Merge\  ]] && continue

  if ! [[ "$SUBJECT" =~ $CONV_RE ]]; then
    MALFORMED+=("$SUBJECT")
    continue
  fi

  TYPE="${BASH_REMATCH[1]}"
  BANG="${BASH_REMATCH[3]}"

  if [[ -n "$BANG" ]] || grep -qE '^BREAKING[ -]CHANGE:' <<<"$MSG"; then
    raise major; BREAKING+=("$SUBJECT"); continue
  fi

  case "$TYPE" in
    feat) raise minor; FEATURES+=("$SUBJECT") ;;
    fix|perf) raise patch; FIXES+=("$SUBJECT") ;;
    *) OTHER+=("$SUBJECT") ;;
  esac
done

if [[ "$BUMP" == "none" ]]; then
  if [[ $VERBOSE -eq 1 ]]; then
    echo "current: ${LAST_TAG:-<none>}"
    echo "commits since: $(( ${#FEATURES[@]} + ${#FIXES[@]} + ${#OTHER[@]} + ${#BREAKING[@]} + ${#MALFORMED[@]} ))"
    echo "nothing release-worthy — only chore/docs/refactor/test commits"
    (( ${#MALFORMED[@]} )) && { echo; echo "malformed (ignored, may be hiding a bump):"; printf '  %s\n' "${MALFORMED[@]}"; }
  fi
  exit 1
fi

# Pre-1.0: breaking bumps minor, feature bumps patch. Reaching 1.0.0 is a
# deliberate act, never something this script does on its own.
if [[ "$CUR_MAJOR" -eq 0 ]]; then
  case "$BUMP" in
    major) NEW_MAJOR=0; NEW_MINOR=$((CUR_MINOR + 1)); NEW_PATCH=0 ;;
    minor) NEW_MAJOR=0; NEW_MINOR=$CUR_MINOR; NEW_PATCH=$((CUR_PATCH + 1)) ;;
    patch) NEW_MAJOR=0; NEW_MINOR=$CUR_MINOR; NEW_PATCH=$((CUR_PATCH + 1)) ;;
  esac
else
  case "$BUMP" in
    major) NEW_MAJOR=$((CUR_MAJOR + 1)); NEW_MINOR=0; NEW_PATCH=0 ;;
    minor) NEW_MAJOR=$CUR_MAJOR; NEW_MINOR=$((CUR_MINOR + 1)); NEW_PATCH=0 ;;
    patch) NEW_MAJOR=$CUR_MAJOR; NEW_MINOR=$CUR_MINOR; NEW_PATCH=$((CUR_PATCH + 1)) ;;
  esac
fi

# The very first release is 0.1.0 by convention, whatever the commits say.
if [[ -z "$LAST_TAG" ]]; then
  NEW_MAJOR=0; NEW_MINOR=1; NEW_PATCH=0
fi

NEXT="${NEW_MAJOR}.${NEW_MINOR}.${NEW_PATCH}"

# Pre-release: same target version, incrementing counter. Run on develop while
# the real release tag stays on main.
if [[ -n "$PRE" ]]; then
  HIGHEST=0
  while IFS= read -r tag; do
    [[ -z "$tag" ]] && continue
    n="${tag##*.}"
    [[ "$n" =~ ^[0-9]+$ ]] && (( n > HIGHEST )) && HIGHEST="$n"
  done < <(git tag --list "${TAG_FMT}${NEXT}-${PRE}.*" || true)
  NEXT="${NEXT}-${PRE}.$(( HIGHEST + 1 ))"
fi

if [[ $VERBOSE -eq 1 ]]; then
  echo "current:  ${LAST_TAG:-<none>}"
  echo "bump:     $BUMP"
  echo "next:     ${TAG_FMT}${NEXT}"
  [[ "$CUR_MAJOR" -eq 0 ]] && echo "note:     pre-1.0 — breaking changes bump minor"
  (( ${#BREAKING[@]} )) && { echo; echo "BREAKING:"; printf '  %s\n' "${BREAKING[@]}"; }
  (( ${#FEATURES[@]} )) && { echo; echo "Features:"; printf '  %s\n' "${FEATURES[@]}"; }
  (( ${#FIXES[@]} ))    && { echo; echo "Fixes:";    printf '  %s\n' "${FIXES[@]}"; }
  (( ${#OTHER[@]} ))    && { echo; echo "Other (no bump): ${#OTHER[@]} commit(s)"; }
  if (( ${#MALFORMED[@]} )); then
    echo
    echo "WARNING — not Conventional Commits, ignored by the calculation:"
    printf '  %s\n' "${MALFORMED[@]}"
    echo "If any of these was a fix or a breaking change, the version above is wrong."
  fi
else
  echo "$NEXT"
fi
