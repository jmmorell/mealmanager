#!/usr/bin/env bash
# Fails if regenerating changes the generated code. It compares against the
# working tree, not git, so it also passes on uncommitted, up-to-date changes.
set -euo pipefail

generated=(internal/adapters/http/api internal/adapters/sqlite/sqlcgen)

snapshot() {
  find "${generated[@]}" -type f -print0 | sort -z | xargs -0 sha256sum
}

before=$(snapshot)
make --no-print-directory generate >/dev/null
after=$(snapshot)

if [[ "$before" != "$after" ]]; then
  echo "Generated code was out of date and has been regenerated:" >&2
  diff <(echo "$before") <(echo "$after") | grep '^>' | awk '{print "  " $3}' >&2 || true
  echo "Review and commit the result." >&2
  exit 1
fi
