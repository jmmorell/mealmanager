# One verification command, with pinned tools and committed generated code

`make check` is the only definition of "correct", and CI runs exactly the same command, so agents and CI can't disagree. Development tools are pinned in a separate `tools/go.mod`, which keeps their many dependencies out of the service's `go.mod`. Generated code is committed, so a fresh clone builds and agents can read the types, and `make check` fails if it is stale. Claude Code hooks give agents fast feedback, and a git `pre-push` hook covers every other agent and the user.

Gitleaks scans for secrets outside `make check`: a git `pre-commit` hook scans the staged changes, and a separate CI workflow scans the whole history, which needs a full clone. It is pinned in its own `tools/gitleaks/go.mod`, because its dependencies clash with golangci-lint's.
