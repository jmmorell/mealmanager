#!/usr/bin/env bash
# PreToolUse: refuse edits to generated code, explaining the source to edit.
path=$(jq -r '.tool_input.file_path // empty')
case "$path" in
  *internal/adapters/http/api/*)
    echo "Generated code. Edit api/openapi.yaml, then run make generate." >&2
    exit 2
    ;;
  *internal/adapters/sqlite/sqlcgen/*)
    echo "Generated code. Edit the SQL in internal/adapters/sqlite/queries or migrations, then run make generate." >&2
    exit 2
    ;;
esac
exit 0
