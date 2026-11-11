# main is protected by local hooks, not by GitHub

GitHub doesn't offer branch protection or rulesets for a private repository on the Free plan, so the rules live in the git hooks that `make hooks` enables. `pre-commit` refuses commits on `main`, `pre-push` refuses pushes to `main`, so that it changes only through merged pull requests, and `commit-msg` requires Conventional Commits, allowing git's own merge and autosquash subjects. `scripts/test-hooks.sh` tests them as part of `make check`.

Anyone can skip git hooks with `--no-verify` or by changing `core.hooksPath`. A Claude Code `PreToolUse` hook stops agents doing either, and stops them committing or pushing in a clone where the hooks aren't enabled. Like the permission rules in ADR 0008, it matches command text, so it prevents accidents rather than forming a security boundary. If the repository becomes public or moves to a paid plan, a GitHub ruleset requiring a pull request and a passing CI should replace the `main` rules.
