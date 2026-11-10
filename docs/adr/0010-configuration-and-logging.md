# Environment variables and JSON logs, using only the standard library

Configuration comes only from environment variables, loaded in one place and failing at startup if a required one is missing, because a file format and a library like `viper` add nothing for one service. Logs are JSON through `log/slog`, with every line from a request under its ID, so that an agent can diagnose a failure by reading the logs with no extra infrastructure.
