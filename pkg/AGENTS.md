# pkg

> Go backend. Everything here is upstream ezBookkeeping except `finance/`.
> New feature code goes to `finance/` (read its `AGENTS.md`); skip this file if you are already there.
> Updated 2026-12-27 · ADR-0001, 0002

- Change upstream code as little as possible and list each touched file in the PR.
- Usual places: `api/` (handlers), `services/` (ledger), `models/` (tables), `cron/` (jobs), `mcp/` (AI tools), `errs/` (error codes).
- `auth/` and `middlewares/` are `risk:high`.
- Check with `go build ./... && go vet ./... && go test ./...`; run `gofmt` on changed files.
