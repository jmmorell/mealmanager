# Spec-first API on the standard library

`api/openapi.yaml` is the source of truth for the API: `oapi-codegen` generates types and a strict server interface from it, so code that breaks the contract doesn't compile, and tests validate responses against it. We chose this over code-first tools because an agent can read and change one declarative file before touching code. The spec stays on OpenAPI 3.0 because `oapi-codegen` doesn't fully support 3.1. Routing uses `net/http`, since a router adds little when routes are generated.

`oapi-codegen` doesn't expose the top-level `security` to the handlers it generates, so the authenticator reads it from the embedded spec instead.
