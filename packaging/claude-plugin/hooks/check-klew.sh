#!/usr/bin/env bash
# SessionStart: nudge once when klew is missing, or older than this plugin
# (the plugin only starts klew, so new checks need a newer klew). Never block
# the session.
# Uses the same lookup as the MCP launcher, so the two always agree.
set -u

root="${CLAUDE_PLUGIN_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
if klew="$(bash "$root/bin/klew-mcp.sh" --path)"; then
  want="$(sed -n 's/^ *"version": *"\([0-9][0-9.]*\)".*/\1/p' "$root/.claude-plugin/plugin.json" | head -n 1)"
  have="$("$klew" version 2>/dev/null | sed -n 's/^klew \([0-9][0-9.]*\).*/\1/p')"
  # Development builds report no numeric version: say nothing.
  if [[ -n "$want" && -n "$have" ]] && awk -v a="$have" -v b="$want" 'BEGIN {
    split(a, x, "."); split(b, y, ".")
    for (i = 1; i <= 3; i++) { if (x[i] + 0 < y[i] + 0) exit 0; if (x[i] + 0 > y[i] + 0) exit 1 }
    exit 1 }'; then
    printf '%s\n' \
      "Klew plugin $want is using klew $have from $klew; its newer checks need klew $want." \
      'Upgrade it, then restart this session:' \
      '' \
      '  brew upgrade glnreddy421/klew/klew-cli' \
      '' \
      'Or download a release binary: https://github.com/glnreddy421/klew/releases/latest'
  fi
  exit 0
fi

printf '%s\n' \
  'Klew is not installed, so the plugin MCP server cannot start.' \
  'Install the klew command, then restart this session:' \
  '' \
  '  brew install glnreddy421/klew/klew-cli' \
  '' \
  'Or download a release binary: https://github.com/glnreddy421/klew/releases/latest' \
  'Docs: https://github.com/glnreddy421/klew/blob/main/docs/mcp.md'
exit 0
