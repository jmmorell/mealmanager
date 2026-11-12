#!/usr/bin/env bash
# Tests the git hooks in .githooks and the git guard in .claude/hooks against a
# throwaway repository, with a stub Makefile so that no real check runs.
set -uo pipefail
# Git exports GIT_DIR and others to its hooks, and pre-push runs these tests:
# without this, every git command below would act on the calling repository.
unset $(git rev-parse --local-env-vars)

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failures=0

pass() { echo "ok   $1"; }
fail() { echo "FAIL $1" >&2; failures=$((failures + 1)); }
expect_ok() { if "${@:2}" >/dev/null 2>&1; then pass "$1"; else fail "$1"; fi; }
expect_refused() { if "${@:2}" >/dev/null 2>&1; then fail "$1"; else pass "$1"; fi; }

git init --quiet --bare "$tmp/remote.git"
git init --quiet -b main "$tmp/repo"
cd "$tmp/repo" || exit 1
git config user.name test
git config user.email test@example.com
printf 'secrets-staged:\ncheck:\n' > Makefile
git add Makefile
git commit --quiet -m "chore: start"
git remote add origin "$tmp/remote.git"
git push --quiet origin main
cp -r "$root/.githooks" .githooks
git config core.hooksPath .githooks

# pre-commit
echo a > a
git add a
expect_refused "pre-commit refuses a commit on main" git commit -m "feat: on main"
git switch --quiet -c feat/x
expect_ok "pre-commit allows a commit on a branch" git commit -m "feat: on a branch"

# commit-msg
for msg in "fix: x" "feat(api): x" "refactor!: x" "chore(deps)!: x" "Merge branch 'feat/y'" "fixup! feat: x"; do
  expect_ok "commit-msg accepts '$msg'" git commit --allow-empty -m "$msg"
done
for msg in "added stuff" "feat:x" "feat: " "feature: x" "Feat: x"; do
  expect_refused "commit-msg refuses '$msg'" git commit --allow-empty -m "$msg"
done

# pre-push
expect_ok "pre-push allows pushing a branch" git push --quiet origin feat/x
expect_refused "pre-push refuses pushing to main" git push --quiet origin feat/x:main
expect_refused "pre-push refuses pushing to main by full ref" git push --quiet origin HEAD:refs/heads/main

# Claude Code guard
guard() {
  jq -n --arg c "$1" '{tool_input: {command: $c}}' |
    CLAUDE_PROJECT_DIR="$tmp/repo" "$root/.claude/hooks/guard-git.sh"
}
for cmd in "git commit -m 'feat: x'" "git push -u origin feat/x" "git status" "go test ./..." "make hooks" "git log -n 5" \
  "git add . && git commit -m 'feat: x'" "git -C ../other push" "gh pr create --head feat/x --title 'feat: x' --body-file pr.md" \
  "git config core.hooksPath" "git config core.hooksPath 2>/dev/null" "git config --get core.hooksPath" \
  "git config get core.hooksPath" "git config --list | grep -i hookspath" "grep -i hooksPath .git/config" \
  "git config core.hooksPath>/dev/null" "git config --get core.hooksPath && git status" \
  "cat > pr.md <<'EOF'
Every make run sets core.hooksPath.
EOF"; do
  expect_ok "guard allows: $cmd" guard "$cmd"
done
for cmd in "git commit --no-verify -m 'feat: x'" "git commit -n -m 'feat: x'" "git push --no-verify" \
  "git add . && git commit -nm 'feat: x'" "git -c core.hooksPath=/dev/null commit -m 'feat: x'" \
  "git config core.hooksPath ''" "git config --unset core.hooksPath" \
  "git config --global core.hooksPath /tmp/none" "git config core.hookspath .other" \
  "git config set core.hooksPath x" "git config unset core.hooksPath" "git config --unset-all core.hooksPath" \
  "git config --replace-all core.hooksPath x" "git -c core.hookspath= commit -m 'feat: x'" \
  "GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0= git commit -m 'feat: x'" \
  "GIT_CONFIG_PARAMETERS=\"'core.hooksPath='\" git commit -m 'feat: x'" \
  "git --config-env=core.hooksPath=EMPTY commit -m 'feat: x'" "git --config-env core.hooksPath=EMPTY commit -m 'feat: x'" \
  "git --git-dir=.git config core.hooksPath /dev/null" "git --work-tree=. config core.hooksPath /dev/null" \
  "git -C . -c user.name=x config core.hooksPath /dev/null" \
  "sed -i '/hooksPath/d' .git/config; git commit -m 'feat: x'" \
  "git --git-dir=.git config core.hooksPath /dev/null && git commit -m 'feat: x'" \
  "git push origin feat/x 2>&1 | tail -3" "git push && gh pr create --head feat/x --body-file pr.md" \
  "cd ../other && git push" "make check; git -C ../other push" \
  "gh pr create --head feat/x --body-file pr.md || true" "gh pr create --title 'feat: x' --body-file pr.md"; do
  expect_refused "guard refuses: $cmd" guard "$cmd"
done
git config --unset core.hooksPath
expect_refused "guard refuses a commit while the git hooks are disabled" guard "git commit -m 'feat: x'"
expect_refused "guard refuses a push while the git hooks are disabled" guard "git push"
expect_ok "guard allows other commands while the git hooks are disabled" guard "git status"

# The guard fails closed: when a tool it depends on fails, it refuses a command
# it would otherwise allow, rather than letting everything through unchecked.
guard_with_broken() {
  mkdir -p "$tmp/broken-$1"
  printf '#!/bin/sh\nexit 1\n' >"$tmp/broken-$1/$1"
  chmod +x "$tmp/broken-$1/$1"
  jq -n --arg c "$2" '{tool_input: {command: $c}}' |
    PATH="$tmp/broken-$1:$PATH" CLAUDE_PROJECT_DIR="$tmp/repo" "$root/.claude/hooks/guard-git.sh"
}
expect_refused "guard refuses when it cannot read the command" guard_with_broken jq "git status"
expect_refused "guard refuses when it cannot lowercase the command" guard_with_broken tr "git status"

# Makefile: any make target enables the git hooks in a fresh clone.
git init --quiet "$tmp/fresh"
make --no-print-directory -C "$tmp/fresh" -f "$root/Makefile" help >/dev/null
if [[ $(git -C "$tmp/fresh" config core.hooksPath) == .githooks ]]; then
  pass "make enables the git hooks in a fresh clone"
else
  fail "make enables the git hooks in a fresh clone"
fi

# Makefile: every clone and CI run the Go version of go.mod, whatever Go is
# installed, so that generated code and govulncheck don't depend on the machine.
printf 'module example.com/fresh\n\ngo 1.2.3\n' >"$tmp/fresh/go.mod"
variables=$(make --no-print-directory -C "$tmp/fresh" -f "$root/Makefile" -pn help 2>/dev/null)
if grep -q '^GOTOOLCHAIN := go1\.2\.3+auto$' <<<"$variables"; then
  pass "make pins the Go toolchain to the version in go.mod"
else
  fail "make pins the Go toolchain to the version in go.mod"
fi
rm "$tmp/fresh/go.mod"

# Makefile: SKIP_VULNCHECK skips govulncheck locally, never in CI. CI=false
# overrides the CI=true that GitHub Actions sets when this script runs there.
vulncheck() { make --no-print-directory -C "$tmp/fresh" -f "$root/Makefile" vulncheck "$@"; }
expect_ok "SKIP_VULNCHECK skips govulncheck outside CI" vulncheck SKIP_VULNCHECK=1 CI=false
expect_refused "SKIP_VULNCHECK fails in CI" vulncheck SKIP_VULNCHECK=1 CI=true

if ((failures > 0)); then
  echo "$failures hook test(s) failed" >&2
  exit 1
fi
