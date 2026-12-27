# pkg/api

> Upstream HTTP handlers. Finance handlers are not here: they live in `pkg/finance/<module>`.
> Skip unless you touch a base endpoint.
> Updated 2026-12-27 · ADR-0002, 0003

- Small edits, listed in the PR. Routes are registered in `cmd/webserver.go`.
- Never remove or rename a field of an existing response; old clients and tests use it.
- `authorizations.go`, `tokens.go`, `twofactor_authorizations.go` are `risk:high`.
