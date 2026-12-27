# cmd

> Upstream command line: server start, routes, database setup. Skip unless wiring a route, job or command.
> Runbooks that use the CLI are in `docs/runbooks/`.
> Updated 2026-12-27 · ADR-0002, 0003

- Only wiring goes here; logic belongs in `pkg/`. List touched files in the PR.
- `webserver.go` registers routes; `database.go` runs the finance migrations.
