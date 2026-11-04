# One API key, and no concept of a user

Clients authenticate with a single API key sent as a bearer token and configured through an environment variable. It is trivial for an agent to use, and enough to expose the API safely for one person, whereas JWT or OAuth would be a lot of work for a single user. Stored data has no owner, so adding multiple users later will require a data migration. `/healthz` is public so that it can be probed without the key.
