#!/usr/bin/env bash
# PreToolUse on Bash: keep the git hooks in force. Refuses skipping them, changing
# core.hooksPath, and committing or pushing while they are not enabled. Also
# refuses a push or a PR creation inside a compound command, where a pipe or a
# chain can hide its failure, and a PR created without an explicit --head.
#
# It fails closed: a command passes only if every check ran to the end. It must
# run on bash 3.2, which macOS ships, where an error such as a bad substitution
# abandons the checks and carries on with the rest of the script.
refuse() {
  echo "$1" >&2
  exit 2
}
# Whether a command sets or unsets core.hooksPath, for good or for one command.
# Reading it, or mentioning it in text, is fine. Git config keys ignore case.
changes_hooks_path() {
  local s
  s=$(tr '[:upper:]' '[:lower:]' <<<"$1") || refuse "The git guard could not read the command, so it refuses it. Tell the user."
  local one_off='(^|[[:space:]])-c[[:space:]]*core\.hookspath=|git_config_key_[0-9]+=core\.hookspath|git_config_parameters=|--config-env[=[:space:]]+core\.hookspath='
  # git, any global options with or without a value, then config.
  local git_config='(^|[[:space:]])git([[:space:]]+-[^[:space:]]+([[:space:]]+[^-[:space:]][^[:space:]]*)?)*[[:space:]]+config([[:space:]]|$)'
  local write='[[:space:]](--unset(-all)?|--add|--replace-all|set|unset)([[:space:]]|$)'
  local value='core\.hookspath[[:space:]]+([^[:space:]]+)'
  [[ $s == *hookspath* ]] || return 1
  [[ $s =~ $one_off ]] && return 0
  [[ $s =~ $git_config ]] || return 1
  [[ $s =~ $write ]] && return 0
  # A value after the key sets it, unless it's only a redirection.
  [[ $s =~ $value ]] && ! [[ ${BASH_REMATCH[1]} =~ ^[0-9]*[\<\>] ]]
}
# Runs every check on the command, refusing it or returning 0 at the very end.
check() {
  local command hooks_path segments segment
  command=$(jq -r '.tool_input.command // empty') || return 1
  hooks_path=$(git -C "$CLAUDE_PROJECT_DIR" config core.hooksPath)
  # Split a compound command into its commands, one per line.
  segments=$(sed -E 's/(&&|\|\||;|\|)/\n/g' <<<"$command" | grep -v '^[[:space:]]*$')
  if (($(wc -l <<<"$segments") > 1)) &&
    grep -qE '(^|[[:space:]])(git([[:space:]]+-C[[:space:]]+[^[:space:]]+)?[[:space:]]+push|gh[[:space:]]+pr[[:space:]]+create)\b' <<<"$segments"; then
    refuse "Run git push and gh pr create as a command of their own, so that their exit status shows, and check it before the next step. Use git -C <dir> to push from another directory, and --body-file for a PR body."
  fi
  # hooks_path is read before the command runs, so an earlier command of the same
  # compound one could change it, by any means, before a commit or push.
  if (($(wc -l <<<"$segments") > 1)) && grep -qi 'hookspath' <<<"$segments" &&
    grep -qE '(^|[[:space:]])git[[:space:]].*\b(commit|push)\b' <<<"$segments"; then
    refuse "Run a command that touches core.hooksPath on its own, not in the same command as a commit or push."
  fi
  if grep -qE '(^|[[:space:]])gh[[:space:]]+pr[[:space:]]+create\b' <<<"$segments" &&
    ! grep -qE '[[:space:]](--head|-H)([[:space:]=]|$)' <<<"$segments"; then
    refuse "Pass --head <branch> to gh pr create, so that the PR comes from the branch you mean rather than whatever is checked out."
  fi
  while IFS= read -r segment; do
    if changes_hooks_path "$segment"; then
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
  return 0
}

# The verdict changes only if check returns 0 from its last line: if an error
# abandons it part-way, this list is abandoned too and the verdict stays.
verdict=unchecked
check && verdict=allowed
if [[ $verdict != allowed ]]; then
  refuse "The git guard could not check this command, so it refuses it. Tell the user: .claude/hooks/guard-git.sh is failing."
fi
exit 0
