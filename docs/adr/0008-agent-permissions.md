# Agents act freely in the repo, and ask before acting outside it

Project settings let agents run `go`, `make` and local git without prompting, so that they can iterate alone. Publishing (`git push`, creating or merging PRs, creating issues) asks each time rather than being denied, so that the user can authorize it without leaving the session. Destructive commands and reading `.env` are denied. These rules match command text, so they reduce accidents rather than form a security boundary.
