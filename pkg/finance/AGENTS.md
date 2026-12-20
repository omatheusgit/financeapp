# pkg/finance

> **Updated:** 2026-12-20 · **Decisions in force:** ADR-0001, ADR-0002, ADR-0003, ADR-0006
> **Summary:** New backend modules (accounts, cards, installments, bills, limits, goals, savings, schedules) on top of ezBookkeeping. Own tables, own routes, money in int64 centavos, new tables only through additive numbered SQL migrations (`goose`); upstream tables keep the base's automatic sync.

New finance modules that extend ezBookkeeping. Read the root `AGENTS.md` first.

- One package per module: `accounts`, `cards`, `installments`, `bills`, `limits`, `goals`, `savings`, `schedules` (month overrides of base scheduled transactions), `security` (startup configuration check), `loginevents` (login history and new-device notice, issue #178; a device is browser/system family plus client /24 or /64 prefix, the first login never alerts, recording never fails a login).
- `referencecases` holds only tests: the plan's MVP verification cases run against a real base on a temporary SQLite database (`docs/domain/reference-cases.md`). A change that breaks one of them is a change in what the app shows the owner; fix the code, never the expected value, unless the owner agrees.
- Each module exposes a Go interface; other modules depend on that interface, never on its tables or structs.
- Money is `int64` centavos. Rounding rule for splits: leftover cents go to the first parts (100.00 in 3 = 33.34 + 33.33 + 33.33).
- Scheduled jobs are idempotent: running a job twice creates nothing new. Enforce it with a unique key in the database, not only in code.
- Schema changes are goose migrations in `migrations/sql/`, named `<YYYYMMDDHHMMSS>_<module>_<description>.sql`, with Up and Down (ADR-0003). Never use `SyncStructs` for finance tables.
- Up sections only add. A new `NOT NULL` column needs a `DEFAULT`. Dropping or renaming needs its own ADR, cited as `-- finance:allow-destructive ADR-NNNN`; `TestMigrationFilesAreAdditive` enforces it.
- One SQL file serves PostgreSQL and SQLite: portable types, no autoincrement. Primary keys are generated in Go with `uuid.Container.GenerateUuid`.
- Enum-like strings (`status`, `*_kind`) are validated in Go, not with database `CHECK`s.
- Test migrations on PostgreSQL too: `FINANCE_TEST_POSTGRES_DSN=postgres://... go test ./pkg/finance/migrations/` (the database is wiped).
- Every business rule has a table-driven test. Financial reference cases live in `testdata/finance/` and change only with owner review.
- Hook points in upstream code are kept small: `cmd/database.go`, `cmd/webserver.go`, `pkg/cron/cron_jobs.go`, `pkg/datastore/database.go` (`SqlDB`), `pkg/api/authorizations.go` (`loginevents.OnLogin` after each session token is issued), `pkg/services/transactions.go` (`ScheduledTransactionHook` around `CreateScheduledTransactions`).
