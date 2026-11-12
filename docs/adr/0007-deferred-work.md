# Deliberately deferred work

We left these out for now, as a personal project with no domain yet doesn't need them. They are pending, not rejected:

- **MCP server:** OpenAPI is enough for agents to consume the API for now. It would fit as another inbound adapter, reusing the use cases in `app`.
- **OpenTelemetry:** JSON logs with a request ID are enough to diagnose a single-user service for now.
- **Dockerfile and `compose.yaml`:** the service runs locally with `make run`. A static binary without CGO makes these quick to add, with a volume for the SQLite file.
- **Automated deployment:** publishing an image and deploying it, which requires choosing a provider.
- **Release hardening:** an SBOM, signed binaries and images, and a distroless base image. Nothing is released yet, so there is nothing to sign or describe; they belong with the image and the automated deployment.
- **Importing a public food database:** ingredients are entered by hand through the API, and an agent can fill them in. Importing USDA FoodData Central or BEDCA would provide nutrition facts in bulk, but it needs a mapping to allergens and animal sources, which those databases don't provide reliably.
