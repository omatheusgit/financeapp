# Achievements

> Updated 2026-12-31 · ADR-0018, 0041. Code: `pkg/finance/achievements`.

Achievements exist only for finishing to pay, saving and keeping commitments. Nothing rewards spending, buying or logging volume. No points, levels or locks.

`GET /api/v1/finance/achievements/list.json` (current user). `count` is reached goals plus streak and reserve kinds with `earnedMark > 0`; paid-off purchases are a record and are **not** counted. Money is in centavos.

## Records (#469)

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

## Closed months (#470)

A closed month is before the current month in the client's time zone. The request evaluates the last 24 closed months (no job), none before the month of the user's first transaction.

| Kind | A month counts when | Marks |
|---|---|---|
| `saving` | net transfers from money to spend into savings boxes, savings, investment and deposit accounts are above zero (forecast's "saved") | 3, 6, 12 |
| `inBlack` | income and expense are above zero and income is higher; company and third-party left out (forecast history) | 1, 3, 6, 12 |
| `withinLimits` | a limit was in force, a limited category had expense and no limit had spent above it (limits status) | 1, 3, 6 |
| `billsOnTime` | a bill occurrence or card statement was due and every one was paid with a date on or before the due day | 1, 3, 6 |

`streaks`: `earnedMark` is the highest mark of the best run (0: none), `earnedMonth` ("YYYY-MM") the first month that reached it, `currentStreak` the run ending in the last closed month, `nextMark` the first mark not earned (0: all earned).

### Stored or recomputed

- `saving` and `inBlack` come only from transactions: recomputed on every request, so a correction changes them. Their best run only sees the 24 months, so an older one drops out.
- `withinLimits` and `billsOnTime` of a closed month are provisional until the end of the 10th of the following month (client time zone): they are evaluated on every request and count in streaks, so payments and expenses recorded in those days are seen. From the 11th on, the first request stores them (`finance_achievement_result`) and they are never rewritten: later edits of limits, bills, payments or expenses do not change them. Their best run sees every stored month.
- Storing writes an `achievement` audit event.

### Bills on time

- Only bill occurrences already generated count; none is created, since a past one would appear as a late bill. A month never generated has no bill to prove.
- A bill or card does not count in months before it was created in the app.
- A statement is due when its purchases or informed total are above zero. It must be marked paid with a paid amount above zero covering both.
- Company bills and cards, deleted bills, and hidden or unconfigured cards are left out.

## Reserve

`reserve`: `available`, `months` (tenths: 25 is 2.5), `earnedMark`, `earnedMonth`, `nextMark`; marks 1, 3, 6, 12, plus `greenMonths` and `fullMonths` (the owner's steps).

- The numbers are the ones of the `reserve` module (ADR-0041; rules in `finance-modules.md`), the same "Guardar" shows.
- Marks are only granted, and `available` is only true, when the cost is `confirmed`: the owner confirmed it, or the last 3 closed months all have expenses.
- The marks are fixed. 6 is told as the green light and 12 as the complete reserve (screen and balloon) only while they are the owner's steps; otherwise as any other mark.
- A mark reached is stored with the current month and stays.

## Announcing (#472)

- `list.json` returns `unseen`: keys not announced yet (`purchase:<planId>`, `<kind>:<mark>` for streaks and reserve). Reached goals are never in it: "Meta completa!" already celebrates them. A mark at or below one already seen is not new.
- The first list of a user records everything earned as seen (`finance_achievement_seen`, key `start`), so nothing old is announced. The app loads the list when it opens.
- `POST /api/v1/finance/achievements/mark_seen.json` `{keys}` returns `marked`, the keys nobody had recorded. A device announces only those, so each one is told once.
- Marking a statement paid that finishes a purchase (its `finishedUnixTime` is the payment time): "Compra quitada!" instead of the bill celebration, short and without confetti with a problem; computer and phone.
- The rest: one balloon of the loose assistant, computer only. On the screen, touching the piggy says the `count`; a purchase new in this session is highlighted as "Nova". The phone screen marks the highlighted purchases as seen.

## Screen (#471)

`/finance/achievements`. Computer: third tab of "Goals and savings boxes". Phone (#473): row of the Menu under Planning, no tab (`desktopOnly`); one column (new, earned, in progress, paid off), details in a sheet. Ordering, limits and texts in `src/lib/finance/achievements.ts`.

- Earned: cards newest month first; "best" is `earnedMark`, not the longest run, and its months are the `earnedMark` months ending in `earnedMonth`.
- In progress: the 3 closest to done (current divided by target); streaks and reserve that have not started are left out.
- The "i" is in `lib/screen_help.ts`; the tour is in `docs/domain/screen-help.md`.
- Money follows the eye (top bar; phone: home screen). Without achievements or paid-off purchases the screen shows its own piggy and the loose one steps aside (`data-own-assistant`).
