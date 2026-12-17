# pkg/finance

> **Updated:** 2026-12-17 · **Decisions in force:** ADR-0001, ADR-0002
> **Summary:** New backend modules (installments, cards, limits, goals) on top of ezBookkeeping. Own tables, own routes, money in int64 centavos, new tables only through additive numbered SQL migrations (`goose`); upstream tables keep the base's automatic sync.

New finance modules that extend ezBookkeeping. Read the root `AGENTS.md` first.

- One package per module: `installments`, `cards`, `goals`, `savings`, `limits`.
- Each module exposes a Go interface; other modules depend on that interface, never on its tables or structs.
- Money is `int64` centavos. Rounding rule for splits: leftover cents go to the first parts (100.00 in 3 = 33.34 + 33.33 + 33.33).
- Scheduled jobs are idempotent: running a job twice creates nothing new. Enforce it with a unique key in the database, not only in code.
- New tables use numbered SQL migrations with up and down (`goose`). Add first; remove only in a later release.
- Every business rule has a table-driven test. Financial reference cases live in `testdata/finance/` and change only with owner review.
- Hook points in upstream code are kept small: `cmd/database.go`, `cmd/webserver.go`, `pkg/cron/cron_jobs.go`.
