#!/usr/bin/env bash
# handoff-status.sh <workspace> [feature]: one line per handoff file:
#   feature|file|status|signed-by|owner|unsigned
# owner: the role that writes the file (design 01, backend 02/03, frontend 04-fe, mobile 04-mobile), from team: in AGENTS.md.
# unsigned: for a change request the affected roles that have not acked; otherwise roles whose approves: lists the file and are not in approved-by (a file marked approved with unsigned roles is printed as approved!MISMATCH).
ws="${1:-.}"; only="$2"; A="$ws/AGENTS.md"
own() { awk -v r="$1" '/^team:/{t=1;next} t&&/^[^ ]/{t=0} t&&$1==r":"{match($0,/owner: *[^,}]*/);print substr($0,RSTART+7,RLENGTH-7)}' "$A" 2>/dev/null | tr -d ' "'; }
need() { awk -v f="$1" '/^team:/{t=1;next} t&&/^[^ ]/{t=0} t&&index($0,"approves:")&&index($0,f){sub(":","",$1);print $1}' "$A" 2>/dev/null; }
for f in "$ws"/docs/handoffs/${only:-*}/{00-brief,01-design,02-contract,03-be-done*,04-*-done*}.md "$ws"/docs/handoffs/${only:-*}/change-requests/*.md; do
  [ -f "$f" ] || continue
  feat="${f#"$ws"/docs/handoffs/}"; feat="${feat%%/*}"; b="${f##*/}"
  st="$(awk '/^---$/{n++;next} n==1&&/^status:/{print $2;exit}' "$f")"
  ap="$(awk '/^---$/{n++;next} n==1&&/^(approved-by|acked-by):/{sub(/^[^:]*: */,"");print;exit}' "$f")"
  case "$f" in */change-requests/*) r=;; *) case "$b" in 01-*) r=design;; 02-*|03-*) r=backend;; 04-fe*) r=frontend;; 04-mobile*) r=mobile;; *) r=;; esac;; esac
  un=""; for x in $(need "$b"); do case "$ap" in *"$x"*) ;; *) un="$un${un:+,}$x";; esac; done
  case "$f" in */change-requests/*) af="$(awk '/^---$/{n++;next} n==1&&/^affects:/{gsub(/[][,]/," ");$1="";print;exit}' "$f")"; for x in $af; do case "$ap" in *"$x"*) ;; *) un="$un${un:+,}$x";; esac; done;; esac
  [ "$st" = approved ] && [ -n "$un" ] && st="approved!MISMATCH"
  echo "$feat|${f#*/$feat/}|${st:-none}|${ap:-}|$([ -n "$r" ] && own "$r")|$un"
done
