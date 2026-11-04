#!/usr/bin/env bash
# PostToolUse: format the Go file that was just edited.
path=$(jq -r '.tool_input.file_path // empty')
if [[ "$path" == *.go && -f "$path" ]]; then
  gofmt -w "$path"
fi
exit 0
