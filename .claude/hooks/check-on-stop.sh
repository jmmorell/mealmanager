#!/usr/bin/env bash
# Stop: keep the agent working until make check passes, if anything changed.
# On a retry it lets the agent stop, so that a failure it cannot fix is reported
# to the user rather than looping forever.
if [[ $(jq -r '.stop_hook_active') == "true" ]]; then
  exit 0
fi
cd "$CLAUDE_PROJECT_DIR" || exit 0
if [[ -z $(git status --porcelain) ]]; then
  exit 0
fi
if ! output=$(make --no-print-directory check 2>&1); then
  echo "make check failed:" >&2
  echo "$output" | tail -40 >&2
  exit 2
fi
exit 0
