# Prototype: installment "10 of 18" (issue #11)

Evidence for the criteria "O código aceita extensão" and "Os números batem" of ADR-0002.

## Result

Run on 2026-12-17 against a local build of this branch (SQLite, fictitious user):

| Check | Expected | Seen |
|---|---|---|
| Plan "Geladeira", 3,599.00 in 18x, 10 paid, due day 10 | accepted | accepted |
| First generation | creates only installment 11, 199.94 | created 1: "Geladeira 11/18", 199.94 |
| Second generation | creates nothing | created 0, skipped 1 |
| Card balance | -199.94 | -199.94 |
| Progress | 11 of 18, 61.1%, paid 2,199.42, remaining 1,399.58 | 11 of 18, 61.1%, 219942, 139958 |
| Transactions in the ledger | 1 | 1 |

## Extension cost

- New code: `pkg/finance/installments` (split, model, progress, generator, xorm store, ledger adapter, API, tests).
- Upstream files touched: 4, all short hooks.

| File | Change |
|---|---|
| `cmd/database.go` | sync the two new tables |
| `cmd/webserver.go` | 3 routes under `/api/v1/finance/installments/` |
| `pkg/cron/cron_jobs.go` | `CreateDueInstallmentsJob`, every 15 minutes |
| `pkg/cron/cron_container.go` | register the job next to the scheduled transaction job |

The plan expected 3 hook files; the base registers cron jobs in a separate file, so it is 4.
Upstream tests are unchanged and pass.

## Rules covered by tests

- Leftover cents go to the first installments (100.00 in 3 = 33.34 + 33.33 + 33.33; 3,599.00 in 18 = 8 x 199.95 + 10 x 199.94).
- No backfill of installments already paid.
- Idempotency: unique key (plan_id, number) plus a claim step; a failed ledger write releases the claim.
- Due day clamps to short months (31 becomes Feb 28).
- Generation can be limited to one user.

## Not production-ready

- Tables come from the goose migrations in `pkg/finance/migrations` (ADR-0003); ids are generated with `uuid.Container`.
- No screen yet; the API is the interface.
- Plans cannot be edited or deleted yet.

## Try it

```sh
# after login, with TOKEN set
curl -s -H "Authorization: Bearer $TOKEN" -H "X-Timezone-Offset: -180" -H "Content-Type: application/json" \
  -d '{"description":"Geladeira","totalAmount":359900,"count":18,"alreadyPaid":10,"accountId":"<card id>","categoryId":"<category id>","nextDueYear":2026,"nextDueMonth":12,"dueDay":10,"timezoneUtcOffset":-180}' \
  http://localhost:8080/api/v1/finance/installments/add.json
curl -s -X POST -H "Authorization: Bearer $TOKEN" -H "X-Timezone-Offset: -180" http://localhost:8080/api/v1/finance/installments/generate.json
curl -s -H "Authorization: Bearer $TOKEN" -H "X-Timezone-Offset: -180" http://localhost:8080/api/v1/finance/installments/list.json
```
