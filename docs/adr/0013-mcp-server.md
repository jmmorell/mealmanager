# An MCP server as a second inbound adapter

We will add an MCP server, so that a model can work with recipes, diets and meal plans in conversation: finding the recipes that fit a diet, adding a recipe pasted as text, and later drafting a meal plan towards a diet's goals. It replaces the "MCP server" item that [ADR 0007](0007-deferred-work.md) deferred.

The server is an inbound adapter, `internal/adapters/mcp`, alongside `adapters/http`, and calls the use cases in `app` directly. It runs as its own binary, `cmd/mcp`, and uses the official Go SDK, `github.com/modelcontextprotocol/go-sdk`. A model's input goes through the same validation as a request's, and `depguard` limits the adapter to `app`, `domain` and its own packages, as for HTTP.

It serves only the `stdio` transport, so the client starts it as a local process. The process reads the SQLite file directly, so whoever can start it can already read the data, and it needs no API key. Serving it over HTTP to remote clients is deferred: it would need authentication, and the single API key of [ADR 0004](0004-single-api-key.md) is not enough for OAuth-based clients.

Tools are shaped by task, not one per operation of the REST API. For example, one tool can find recipes by text and diet, and adding a recipe can resolve ingredients by name. The first version only reads; tools that write come after, and deleting needs the client to ask for confirmation.

## Considered options

- **A separate server that calls the REST API.** It would need no change to this repository and keep the OpenAPI contract as the only interface. It was rejected because it duplicates the types, needs the HTTP service running, and could not shape tools by task without making several requests for each.
- **Serving MCP from `cmd/api`.** A single binary, but the two have different lifetimes: the API is a long-running service, while an MCP client starts its server for each session and stops it at the end.

## Consequences

- The API and the MCP server can open the same database at once. WAL mode and the busy timeout, set in `adapters/sqlite`, allow that. Both apply migrations at startup, so they must be built from the same version, and `goose` takes no lock on SQLite. Four processes started at once on a new database showed it: one started, and the others failed with `SQLITE_BUSY` or a table that already exists. An MCP client may start a server for each session, so simultaneous starts will be common. `sqlite.Open` therefore migrates under a lock, an exclusive transaction on an empty database next to the real one (`.migration-lock`).
- Models send unusual input more often than people do, so the validation gaps in [the project review](../review-2026-11-12.md) (findings 2, 3 and 5) matter more. They were fixed first, in #33.
- Resolving ingredients by name relies on `domain.NameKey`, which keeps characters that look the same apart: `Sal`, `Sal` with a zero-width space and the full-width `Ｓａｌ` are three ingredients. A model would create a duplicate rather than find the existing one, so `NameKey` should first normalise with NFKC and drop format characters.
- `docs/architecture.md` will need an MCP seam, tested with the SDK's in-memory transport, and the adapter's `depguard` rule.
