# Architecture

A single hexagon with thin adapters. See [ADR 0001](adr/0001-single-hexagon.md).

```
cmd/api/                     wires everything together; the only reader of config
api/openapi.yaml             the API contract, source of the generated server
internal/
├── domain/                  entities and business rules
├── app/                     use cases, and the ports they declare
├── config/                  environment variables
└── adapters/
    ├── http/                implements the generated server interface
    │   └── api/             generated from api/openapi.yaml
    └── sqlite/              implements the persistence ports
        ├── migrations/      goose migrations, embedded in the binary
        ├── queries/         SQL, source of the generated queries
        └── sqlcgen/         generated from migrations/ and queries/
```

## Dependency rule

Dependencies point inwards, and `depguard` enforces this in `make check`:

| Package | May import from this module |
|---|---|
| `domain` | Nothing |
| `app` | `domain` |
| `adapters/*` | `app`, `domain` and their own subpackages |

The HTTP adapter's tests are exempt because they run on real SQLite.

## Adding an operation

1. Declare it in `api/openapi.yaml`, with descriptions and examples, and every response it can return. An agent consuming the API reads only this file.
2. Write a failing test at the API seam, then run `make generate`.
3. Add the use case to `app`, and a port if it needs one.
4. Implement the generated method in `adapters/http`, mapping domain failures to problems.

Operations require the API key by default, and the authenticator reads this from the spec. Only `security: []` on an operation makes it public.

Errors are RFC 9457 problems with a stable `code`; see [ADR 0005](adr/0005-problem-details.md).

Handlers return use-case errors unchanged, and `writeError` in `adapters/http` is the one place that maps them to problems. Input validation lives in `domain` and reports every invalid field, by its path in the request document, as a `*domain.ValidationError`.

## Test seams

Test behaviour through these seams, with no test reaching inside them:

| Seam | How | Covers |
|---|---|---|
| API | `httpadapter.New` with real SQLite in a temp file, via `httptest`. `assertMatchesSpec` checks responses against the contract. Fake a port only to force a failure SQLite can't produce, such as a panic | Routing, auth, errors, whole flows |
| Use cases | `app` with fakes of its ports | Application logic, once it exists |
| Domain | Plain unit tests | Business rules, once they exist |
| SQLite adapter | `sqlite.Open` on a temp file | Migrations, queries |
| Config | `config.Load` with a fake environment | Required values, defaults |
