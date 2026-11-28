#!/usr/bin/env bash
# resolve-skill.sh: find a skill by name, nearest first.
#   resolve-skill.sh <name> [start-dir]            print the absolute path of SKILL.md (exit 1 if not found)
#   resolve-skill.sh --explain <name> [start-dir]  list every candidate; the winner is marked with *
#   resolve-skill.sh --shadowed [start-dir]        list skills present at more than one level
# Order (first hit wins, the whole skill folder wins, nothing is merged):
#   1 project: start-dir and every parent below $HOME, each with .cursor/skills, .claude/skills, .agents/skills
#   2 user:    ~/.cursor/skills, ~/.agents/skills, ~/.claude/skills
#   3 central: the skills/ folder of this plugin (next to tools/)
# start-dir defaults to $PWD. Pass the repo folder the work happens in.
set -u

skill_dirs() { # <start-dir> -> "level<TAB>dir" in priority order, existing dirs only
  local d home sub parent
  home="$(cd "$HOME" && pwd -P)"
  d="$(cd "$1" 2>/dev/null && pwd -P)" || d="$1"
  case "$d" in /*) ;; *) d="$PWD/$d" ;; esac  # a missing relative dir never reaches "/" and looped forever
  while [ "$d" != "/" ] && [ "$d" != "$home" ]; do
    for sub in .cursor/skills .claude/skills .agents/skills; do
      [ -d "$d/$sub" ] && printf 'project\t%s\n' "$d/$sub"
    done
    parent="$(dirname "$d")"
    [ "$parent" = "$d" ] && break
    d="$parent"
  done
  for sub in .cursor/skills .agents/skills .claude/skills; do
    [ -d "$home/$sub" ] && printf 'user\t%s\n' "$home/$sub"
  done
  plugin_skills="$(cd "$(dirname "$0")/.." && pwd -P)/skills"
  [ -d "$plugin_skills" ] && printf 'central\t%s\n' "$plugin_skills"
  return 0
}

candidates() { # <name> <start-dir> -> "level<TAB>path-to-SKILL.md", priority order
  skill_dirs "$2" | while IFS=$'\t' read -r lvl dir; do
    [ -f "$dir/$1/SKILL.md" ] && printf '%s\t%s\n' "$lvl" "$dir/$1/SKILL.md"
  done
  return 0
}

real() { ( cd "$(dirname "$1")" && printf '%s/%s\n' "$(pwd -P)" "$(basename "$1")" ); }  # physical path, follows symlinks

valid_name() { case "$1" in ""|*/*|*..*|.*) return 1 ;; esac; return 0; }

mode="path"
case "${1:-}" in
  --explain)  mode="explain"; shift ;;
  --shadowed) mode="shadowed"; shift ;;
  -h|--help|"") sed -n '2,11p' "$0"; exit 2 ;;
esac

if [ "$mode" = "shadowed" ]; then
  start="${1:-$PWD}"
  names="$(skill_dirs "$start" | while IFS=$'\t' read -r lvl dir; do
    for s in "$dir"/*/; do [ -f "${s}SKILL.md" ] && basename "$s"; done
  done | sort -u)"
  n=0
  for name in $names; do
    c="$(candidates "$name" "$start" | while IFS=$'\t' read -r lvl p; do printf '%s\t%s\n' "$lvl" "$(real "$p")"; done | awk -F'\t' '!seen[$2]++')"
    [ "$(printf '%s\n' "$c" | wc -l | tr -d ' ')" -gt 1 ] || continue
    win="$(printf '%s\n' "$c" | head -1 | cut -f1)"
    rest="$(printf '%s\n' "$c" | tail -n +2 | cut -f1 | tr '\n' ' ')"
    printf '%-24s wins: %-8s shadows: %s\n' "$name" "$win" "$rest"
    n=$((n+1))
  done
  echo "$n shadowed skill(s)"
  exit 0
fi

name="${1:-}"; start="${2:-$PWD}"
valid_name "$name" || { echo "invalid skill name: '$name'" >&2; exit 2; }
c="$(candidates "$name" "$start")"
if [ -z "$c" ]; then
  echo "NOT FOUND: skill '$name' (searched project dirs from $start, ~/.cursor/skills, ~/.agents/skills, ~/.claude/skills, $(cd "$(dirname "$0")/.." && pwd -P)/skills)" >&2
  exit 1
fi
if [ "$mode" = "explain" ]; then
  first=1
  while IFS=$'\t' read -r lvl p; do
    if [ "$first" = 1 ]; then m='*'; first=0; else m=' '; fi
    printf '%s %-8s %s\n' "$m" "$lvl" "$p"
  done <<EOF2
$c
EOF2
else
  printf '%s\n' "$c" | head -1 | cut -f2
fi
