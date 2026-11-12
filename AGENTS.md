# Meal Manager

REST API for managing recipes, diets and meal plans. A personal project in Go.

Write everything in the repo in English, apart from the Catalan translations in `GLOSSARY.md`, and talk to the user in Catalan.

## Commands

`make check` is the definition of done: it runs what CI runs, and it must pass before you finish a task. `make help` lists the other targets.

On a new clone, any `make` target enables the git hooks. Ask the user to copy `.env.example` to `.env`, a file agents have no access to. The Claude Code hooks need `jq`.

## Making changes

- **Test first:** write a failing test at a seam, watch it go red, then write only enough code to make it green. `docs/architecture.md` lists the seams.
- **API changes:** edit `api/openapi.yaml`, run `make generate`, then implement the generated interface.
- **Database changes:** add a migration with `make migration name=...`, edit the SQL in `internal/adapters/sqlite/queries`, then run `make generate`.
- **Generated code:** change its source and regenerate. It lives in `internal/adapters/http/api` and `internal/adapters/sqlite/sqlcgen`, and it is committed.

## Git

Work on one branch per task, created from `main`, with Conventional Commits; the git hooks refuse commits on `main`, pushes to `main` and other commit subjects, and must not be skipped. Commit freely; the user authorizes each push, PR and merge. Run each of them, and each `gh issue create`, as a command of its own, and confirm it succeeded before the next step builds on it. After a PR is merged, run `make prune-branches`.

## Read when relevant

- `docs/architecture.md`: before adding a package, a port, an operation or a test.
- `GLOSSARY.md`: before naming a domain concept.
- `docs/adr/`: before changing or questioning a technology or design choice, or adding something it defers.

## Agent skills

### Issue tracker

Issues and specs live in GitHub Issues for `jmmorell/mealmanager`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Uses the default vocabulary: `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
