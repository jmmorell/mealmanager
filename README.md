# Meal Manager

A REST API for managing recipes and planning what to eat under the rules of a
diet. It is a personal, single-user project: one Go binary and one SQLite file.

- **Ingredients:** a shared catalogue with allergens, animal sources and nutrition facts.
- **Recipes:** built from the catalogue; a deleted recipe can be restored.
- **Diets:** what to exclude, and daily nutrition goals. Recipes can be filtered by diet.

[Meal plans](https://github.com/jmmorell/mealmanager/issues/1) and an
[MCP server](https://github.com/jmmorell/mealmanager/issues/14) are planned.

## Quick start

You need Go and `make`; the right Go version is downloaded if yours is older.

```sh
git clone https://github.com/jmmorell/mealmanager.git
cd mealmanager
cp .env.example .env   # then set MEALMANAGER_API_KEY, e.g. to the output of `openssl rand -hex 32`
make run
```

In another terminal, with the same key in `MEALMANAGER_API_KEY`:

```sh
# Create a diet
curl http://127.0.0.1:8080/v1/diets \
  -H "Authorization: Bearer $MEALMANAGER_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"name": "Vegetarian", "excluded_allergens": [], "excluded_animal_sources": ["meat", "fish", "shellfish"]}'

# List the recipes that fit it, using the id from the response
curl "http://127.0.0.1:8080/v1/recipes?diet=1" \
  -H "Authorization: Bearer $MEALMANAGER_API_KEY"
```

[`api/openapi.yaml`](api/openapi.yaml) documents every operation and error.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `MEALMANAGER_API_KEY` | Required | The key that clients send as a bearer token |
| `MEALMANAGER_ADDR` | `127.0.0.1:8080` | The address to listen on |
| `MEALMANAGER_DB_PATH` | `mealmanager.db` | The SQLite file, created and migrated at startup |

The service speaks plain HTTP. To expose it beyond localhost, put it behind a
proxy that terminates TLS, or the API key travels in clear.

## Backups

Don't copy only the database file while the service runs: recent writes may be
missing. Use SQLite's own backup:

```sh
sqlite3 mealmanager.db ".backup backup.db"
```

## Development

`make check` runs what CI runs, and `make help` lists the other targets.

- [`AGENTS.md`](AGENTS.md): workflow and git rules, for people and agents
- [`docs/architecture.md`](docs/architecture.md): structure and test seams
- [`GLOSSARY.md`](GLOSSARY.md): the domain language
- [`docs/adr/`](docs/adr): why things are the way they are

## License

[MIT](LICENSE)
