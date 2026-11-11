#!/usr/bin/env bash
# PreToolUse on Bash: keep the git hooks in force. Refuses skipping them, changing
# core.hooksPath, and committing or pushing while they are not enabled.
command=$(jq -r '.tool_input.command // empty')
refuse() {
  echo "$1" >&2
  exit 2
}
hooks_path=$(git -C "$CLAUDE_PROJECT_DIR" config core.hooksPath)
# Check each command of a compound one on its own line.
while IFS= read -r segment; do
  if [[ "$segment" == *hooksPath* ]]; then
    refuse "Do not change core.hooksPath: the git hooks guard main and run make check. make hooks enables them."
  fi
  if ! grep -qE '(^|[[:space:]])git[[:space:]].*\b(commit|push)\b' <<<"$segment"; then
    continue
  fi
  if [[ "$segment" == *--no-verify* ]] ||
    grep -qE '\bcommit\b.*[[:space:]]-[a-zA-Z]*n[a-zA-Z]*([[:space:]]|$)' <<<"$segment"; then
    refuse "Do not skip the git hooks. Fix what they report instead, or ask the user."
  fi
  if [[ "$hooks_path" != .githooks ]]; then
    refuse "The git hooks are not enabled in this clone. Run make hooks, then retry."
  fi
done < <(sed -E 's/(&&|\|\||;|\|)/\n/g' <<<"$command")
exit 0
