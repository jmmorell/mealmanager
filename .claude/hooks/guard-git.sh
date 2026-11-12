#!/usr/bin/env bash
# PreToolUse on Bash: keep the git hooks in force. Refuses skipping them, changing
# core.hooksPath, and committing or pushing while they are not enabled. Also
# refuses a push or a PR creation inside a compound command, where a pipe or a
# chain can hide its failure, and a PR created without an explicit --head.
command=$(jq -r '.tool_input.command // empty')
refuse() {
  echo "$1" >&2
  exit 2
}
hooks_path=$(git -C "$CLAUDE_PROJECT_DIR" config core.hooksPath)
# Split a compound command into its commands, one per line.
segments=$(sed -E 's/(&&|\|\||;|\|)/\n/g' <<<"$command" | grep -v '^[[:space:]]*$')
if (($(wc -l <<<"$segments") > 1)) &&
  grep -qE '(^|[[:space:]])(git([[:space:]]+-C[[:space:]]+[^[:space:]]+)?[[:space:]]+push|gh[[:space:]]+pr[[:space:]]+create)\b' <<<"$segments"; then
  refuse "Run git push and gh pr create as a command of their own, so that their exit status shows, and check it before the next step. Use git -C <dir> to push from another directory, and --body-file for a PR body."
fi
if grep -qE '(^|[[:space:]])gh[[:space:]]+pr[[:space:]]+create\b' <<<"$segments" &&
  ! grep -qE '[[:space:]](--head|-H)([[:space:]=]|$)' <<<"$segments"; then
  refuse "Pass --head <branch> to gh pr create, so that the PR comes from the branch you mean rather than whatever is checked out."
fi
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
done <<<"$segments"
exit 0
