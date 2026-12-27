# Achievements

> Updated 2026-12-27 · ADR-0018. Code: `pkg/finance/achievements`.

Achievements exist only for finishing to pay, saving and keeping commitments. Nothing rewards spending, buying or logging volume. No points, levels or locks.

`GET /api/v1/finance/achievements/list.json` (current user). `count` is the achievement total; paid-off purchases are a record and are **not** counted. Money is in centavos.

## Implemented (#469)

### Paid-off purchase

All of:

- installment plan not deleted, every installment done;
- at least one installment posted by the app, including the last. A plan registered with `alreadyPaid == count` never counts;
- every posted transaction still exists.

The account is the one of the last installment's transaction.

- Credit card: the statement holding that transaction is marked paid with a paid amount above zero that covers the statement's expenses and its informed total, whichever is larger. "Paid" with zero proves nothing, so it never counts. A card without closing and due day earns nothing.
- Other accounts: counts when the last installment is posted.

Finished: when the statement was paid (card) or the due time of the last installment.

- `freedPerMonth`: last installment of each purchase finished in the last 12 months.
- `paidOffTotal`: total amount of every paid-off purchase.
- Both sums leave out accounts outside the default currency (no conversion); the purchase is still listed.

### In progress

Plans with installments left, and card plans waiting for the last statement to be marked paid. Fewest installments left first.

### Reached goal

Goal not deleted, initial amount below the target and saved amount at or above it now. Achieved: the contribution, in creation order, that reached the target after the last time the sum was below it. A withdrawal below the target removes the achievement.

## Planned (#470)

Streaks of closed months. A month's result is stored when the month closes; only a transaction correction recalculates it.

| Achievement | A month counts when | Months |
|---|---|---|
| Saving every month | net transfers into savings boxes, savings and investment accounts are above zero | 3, 6, 12 |
| Reserve | reserve-class boxes not linked to a goal cover N months of the average expense of the last 3 closed months | N = 1, 3, 6 |
| In the black | income is above expense, both recorded, company and third-party left out | 1, 3, 6, 12 |
| Within limits | the month stayed within the limits | 1, 3, 6 |
| Bills on time | bills were paid on time | 1, 3, 6 |
