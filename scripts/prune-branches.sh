#!/usr/bin/env bash
# Deletes local branches whose remote branch is gone. `git branch -d` keeps any
# branch not merged into main, including squash and rebase merges, and says so.
set -euo pipefail

git switch --quiet main
git pull --quiet --ff-only --prune

git for-each-ref --format='%(refname:short) %(upstream:track)' refs/heads |
  while read -r branch track; do
    if [[ "$track" == "[gone]" ]]; then
      git branch -d "$branch" || echo "Kept $branch: delete it yourself if the work is merged." >&2
    fi
  done
