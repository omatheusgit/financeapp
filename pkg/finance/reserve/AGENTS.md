# pkg/finance/reserve

> How long the emergency reserve lasts: the only calculation, for "Guardar" and the achievements.
> Skip unless what counts as reserve or as monthly cost changes. Docs: `docs/domain/finance-modules.md`.
> Updated 2026-12-31 · ADR-0041

- Never calculate the reserve elsewhere (frontend included): use `Reader` or `GET /finance/reserve.json`.
- Counts boxes of class reserve, default currency, not company, not linked to an existing goal, only what can be withdrawn today, after IOF and income tax; recorded balance without an estimate.
- Monthly cost: the one the owner confirmed, else `forecast.ExpenseAverage`, so a new user still gets a number. `confirmed` is the owner's cost or 3 closed months with expense; achievements are only granted then, and granted ones stay.
- `months` has one decimal, rounded down. Default steps: 6 months, green light to invest part; 12, full reserve (ADR-0041). The owner can change them (1 to 60, green <= full).
- Other modules are read through their Go interfaces, never their tables. Own table: `finance_reserve_settings`.
