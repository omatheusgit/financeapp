# pkg/finance

> All new backend: finance modules on top of ezBookkeeping, one Go package each. Skip for screens (`src/`).
> Per-module detail: `docs/domain/finance-modules.md`; read only the bullet of your module.
> Updated 2026-12-30 · ADR-0001, 0002, 0003, 0006, 0007, 0008, 0009, 0011, 0018, 0023, 0036, 0037

## Modules

| Package | What it does |
|---|---|
| `accounts`, `cards`, `installments`, `bills`, `limits`, `goals`, `savings` | Main features |
| `loans` | "Fiado": money owed to the user |
| `schedules` | Month overrides of base scheduled transactions and the guard for catching up missed ones |
| `forecast` | Safe to spend, upcoming payments, cash-flow projection |
| `networth`, `cashbasis`, `recurring`, `trips`, `thirdparty`, `company` | Views and exclusions over the ledger |
| `insights` | "Dica do dia" (has its own `AGENTS.md`) |
| `achievements` | Paid-off purchases, reached goals, streaks and reserve (has its own `AGENTS.md`) |
| `capture`, `suggest`, `statementcheck`, `currentbalance` | Help entering and checking data |
| `rates`, `taxrules` | Official CDI and IPCA, IOF and income tax rules |
| `tour` | Whether the guided tour was answered (a screen preference, not audited) |
| `audit`, `security`, `idempotency`, `loginevents` | Safety |
| `categoryrepair`, `migrations`, `userdata`, `referencecases` | Fixes, schema, erase all, reference tests |

## Rules

- A module exposes a Go interface; others depend on it, never on its tables or structs.
- Money is `int64` centavos. Splits give leftover cents to the first parts (100.00 in 3 = 33.34 + 33.33 + 33.33).
- Every business rule has a table-driven test.
- Goal money (ADR-0023, owner): never split a place's balance between goals, cut a noted value (except to what a whole box owner showed when its box is deleted), move money when a goal is deleted (a deleted box gives its money back, ADR-0029) or link an existing goal to a box by itself.
- Meal and food vouchers only buy food (ADR-0036): never add them to money to spend, net worth or goal places.
- Only saving needs the money (ADR-0030, owner): `savings.CheckFunds` and `CheckBoxOutflow`. Never block an expense or transfer outside a box.
- Owed money (ADR-0037, owner) never counts as money the user has. Loans are not spending or income.
- `referencecases` holds only tests (`docs/domain/reference-cases.md`): fix the code, never the expected value.
- A new table with a `uid` goes into `userdata/purge.go`, so "clear all data" erases it.
- A module that changes data calls `audit.Record*` after success (no passwords, tokens, comments or pictures). A failed audit never fails the request.
- A new create endpoint that moves money uses `idempotency.Run` with its own scope.
- Scheduled jobs are idempotent with a unique key in the database.
- Never read an external API on a request; a job stores the data (`rates`).

## Schema

- goose migrations in `migrations/sql/`, `<YYYYMMDDHHMMSS>_<module>_<description>.sql`, with Up and Down (ADR-0003). Never `SyncStructs`.
- Up only adds. A new `NOT NULL` column has a `DEFAULT`. Drop or rename needs an ADR, cited as `-- finance:allow-destructive ADR-NNNN`.
- One file serves PostgreSQL and SQLite: portable types, no autoincrement, ids from `uuid.Container.GenerateUuid`, no `CHECK`.
- PostgreSQL test: `FINANCE_TEST_POSTGRES_DSN=... go test ./pkg/finance/migrations/` (wipes the database).

## Upstream and MCP

- Hook points stay small: `cmd/{database,webserver}.go`, `pkg/cron/cron_{jobs,container}.go`, `pkg/api/{transactions,accounts,authorizations,model_context_protocols}.go`, `pkg/datastore/database.go`, `pkg/services/transactions.go`, `pkg/mcp/`, `pkg/core/mcp_tool.go`.
- MCP reaches modules through `pkg/mcp/finance.go`; modules never import `pkg/mcp`. A new tool needs `core.MCP_TOOL_TYPE_*`, `src/consts/mcp.ts` and locale keys.
- MCP is read-only except adding a transaction in two steps (ADR-0011). No tool edits or deletes.
- Card closing and due days (`cards` settings) are the only source; the account statement date just copies the closing day (0 past 28). Never ask it apart.
