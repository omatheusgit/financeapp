# pkg/finance

> **Updated:** 2026-12-21 · **Decisions in force:** ADR-0001, ADR-0002, ADR-0003, ADR-0006, ADR-0007, ADR-0008, ADR-0009
> **Summary:** New backend modules (accounts, cards, installments, bills, limits, goals, savings, schedules) on top of ezBookkeeping. Own tables, own routes, money in int64 centavos, new tables only through additive numbered SQL migrations (`goose`); upstream tables keep the base's automatic sync.

New finance modules that extend ezBookkeeping. Read the root `AGENTS.md` first.

- One package per module: `accounts`, `cards`, `installments`, `bills`, `limits`, `goals`, `savings`, `schedules` (month overrides of base scheduled transactions), `networth` (net worth today and by month), `forecast` (safe to spend in the month, reads bills and cards through their interfaces), `audit` (append-only trail of financial changes), `security` (startup configuration check), `idempotency` (durable `Idempotency-Key`), `loginevents` (login history and new-device notice, issue #178; a device is browser/system family plus client /24 or /64 prefix, the first login never alerts, recording never fails a login), `rates` (official CDI from the Central Bank SGS API, stored by a job; never read from the API on a request), `statementcheck` (card statement PDF vs ledger, ADR-0009), `recurring` (subscription detection).

- **Idempotency (#175).** `POST /api/v1/transactions/add.json` and `/finance/installments/add.json` take `Idempotency-Key` (8-64 chars `[A-Za-z0-9_-]`, else 400), stored in `finance_idempotency_key` in the same DB transaction as the resource; a replay returns the original response. New create endpoints with money impact use `idempotency.Run` with their own scope. Details: `docs/domain/finance-modules.md`.
- `referencecases` holds only tests (`docs/domain/reference-cases.md`). If one breaks, fix the code, never the expected value, unless the owner agrees.
- Each module exposes a Go interface; other modules depend on it, never on its tables or structs.
- Money is `int64` centavos. Split rounding: leftover cents go to the first parts (100.00 in 3 = 33.34 + 33.33 + 33.33).
- Scheduled jobs are idempotent (unique key in the database, not only in code).
- Schema changes are goose migrations in `migrations/sql/`, named `<YYYYMMDDHHMMSS>_<module>_<description>.sql`, with Up and Down (ADR-0003). Never `SyncStructs` for finance tables.
- Up sections only add. A new `NOT NULL` column needs a `DEFAULT`. Drop/rename needs its own ADR, cited as `-- finance:allow-destructive ADR-NNNN` (`TestMigrationFilesAreAdditive`).
- One SQL file serves PostgreSQL and SQLite: portable types, no autoincrement, PKs from `uuid.Container.GenerateUuid`. Enum-like strings are validated in Go, no `CHECK`. Test on PostgreSQL: `FINANCE_TEST_POSTGRES_DSN=postgres://... go test ./pkg/finance/migrations/` (wipes the database).
- Every business rule has a table-driven test. Reference cases in `testdata/finance/` change only with owner review.
- Upstream hook points stay small: `cmd/database.go`, `cmd/webserver.go`, `pkg/cron/cron_jobs.go`, `pkg/cron/cron_container.go`, `pkg/api/transactions.go`, `pkg/api/accounts.go`, `pkg/api/authorizations.go`, `pkg/datastore/database.go`, `pkg/services/transactions.go`, `pkg/api/model_context_protocols.go`, `pkg/mcp/*`, `pkg/core/mcp_tool.go`.
- Every module that changes data records it with `audit.Record*` after the change succeeds (never passwords, tokens, comments, pictures; use `audit.Snapshot`). A failed audit write never fails the request. No update/delete in `audit`.
- MCP tools (ADR-0008) are read-only and reach modules through the interfaces in `pkg/mcp/finance.go`; modules never import `pkg/mcp`. A new tool needs a `core.MCP_TOOL_TYPE_*`, an entry in `src/consts/mcp.ts` and locale keys.
- Per-module detail (goals, installments, recurring, limits, savings, statement check, audit, MCP): `docs/domain/finance-modules.md`.
