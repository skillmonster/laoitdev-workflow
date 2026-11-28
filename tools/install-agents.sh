#!/usr/bin/env bash
# install-agents.sh <codex|cursor> [--apply]: copy this plugin's agent files into the host's own agent folder.
# Hosts do not load agents from a plugin, so this is opt-in and the plugin never writes there itself.
#   codex   codex/agents/*.toml -> ~/.codex/agents/laoitdev-<name>.toml   (also needs [features] multi_agent = true)
#   cursor  cursor/agents/*.md  -> ~/.cursor/agents/laoitdev-<name>.md
# Without --apply it only prints what it would do. It never overwrites a file and never edits config.toml.
# {{PLUGIN_ROOT}} in the files becomes the real path of this plugin folder, so keep the folder where it is.
host="${1:-}"; apply="${2:-}"
root="$(cd "${0%/*}/.." && pwd -P)"
case "$host" in
  codex)  src="$root/codex/agents";  ext=toml; dest="$HOME/.codex/agents" ;;
  cursor) src="$root/cursor/agents"; ext=md;   dest="$HOME/.cursor/agents" ;;
  *) sed -n 2,3p "$0"; exit 2 ;;
esac
case "$root" in *"|"*|*"&"*|*"\\"*) echo "plugin path contains | & or \; move the folder first" >&2; exit 2 ;; esac
n=0; skipped=0
for f in "$src"/*."$ext"; do
  [ -f "$f" ] || continue
  t="$dest/laoitdev-$(basename "$f")"
  if [ -e "$t" ] || [ -L "$t" ]; then echo "SKIP  $t (exists)"; skipped=$((skipped+1)); continue; fi
  if [ "$apply" = "--apply" ]; then
    mkdir -p "$dest" && sed "s|{{PLUGIN_ROOT}}|$root|g" "$f" > "$t" && echo "COPY  $t"
  else echo "WOULD COPY  $t"; fi
  n=$((n+1))
done
echo "$n to copy, $skipped skipped$([ "$apply" = "--apply" ] || echo ' (dry run; add --apply)')"
if [ "$host" = codex ]; then
  if grep -qs '^[[:space:]]*multi_agent[[:space:]]*=[[:space:]]*true' "$HOME/.codex/config.toml"; then echo "multi_agent is on in ~/.codex/config.toml"
  else echo "Add this to ~/.codex/config.toml yourself (not edited here):"; printf '[features]\nmulti_agent = true\n'; fi
fi
