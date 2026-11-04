# SQLite with sqlc and goose

We use SQLite through `modernc.org/sqlite`, which needs no CGO, because a single user doesn't need a database server and any agent can run `make check` with no external service. Queries are hand-written SQL compiled by `sqlc`, rather than an ORM, so that the real queries stay visible and SQL errors appear at generation time. `goose` migrations are embedded in the binary and applied at startup, which keeps a single binary as the only deployable. Moving to a server database would mean rewriting the migrations, the queries and this adapter.

`goose` refuses to run with no migrations, so a no-op `00001_baseline.sql` exists from before the domain has any tables.
