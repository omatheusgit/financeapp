# pkg/finance/reserve

> How long the emergency reserve lasts: the only calculation, for "Guardar" and the achievements.
> Skip unless what counts as reserve or as monthly cost changes. Docs: `docs/domain/finance-modules.md`.
> Updated 2026-12-30 · ADR-0040

- Never calculate the reserve elsewhere (frontend included): use `Reader` or `GET /finance/reserve.json`.
- Counts boxes of class reserve, default currency, not company, not linked to an existing goal, only what can be withdrawn today, after IOF and income tax; recorded balance without an estimate.
- Monthly cost is `forecast.ExpenseAverage`, so a new user still gets a number. `confirmed` needs 3 closed months with expense; achievements are only granted then, and granted ones stay.
- `months` has one decimal, rounded down. 6 months: green light to invest part; 12: full reserve (ADR-0040).
- Other modules are read through their Go interfaces, never their tables. No table of its own.
