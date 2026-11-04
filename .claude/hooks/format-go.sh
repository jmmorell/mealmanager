#!/usr/bin/env bash
# PostToolUse: format the Go file that was just edited, as make fmt-check expects.
path=$(jq -r '.tool_input.file_path // empty')
if [[ "$path" == *.go && -f "$path" ]]; then
  cd "$CLAUDE_PROJECT_DIR" || exit 0
  go tool -modfile=tools/go.mod golangci-lint fmt "$path" >/dev/null 2>&1
fi
exit 0
