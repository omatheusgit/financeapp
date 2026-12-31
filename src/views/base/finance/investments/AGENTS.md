# src/views/base/finance/investments

> Shared logic of the investments screens, computer and phone: list, forms, money, delete.
> Skip unless an investment screen changes. Rules: `lib/finance/investments.ts`.
> Updated 2026-12-31 · ADR-0041 to 0044

- Never rank or recommend a product (ADR-0041).
- A loss is neither spending nor green; money moves are never income or expense.
- Deleting with money asks where it goes, as a savings box does.
- Create, deposit and redeem send an idempotency key made when the form opens.
- `market.ts` (rules in `lib/finance/market.ts`) is the "Mercado" tab: stored official rates and the CDB x LCI sums of the server (#629).
- The calculator only works on typed numbers, on both platforms (ADR-0044).
