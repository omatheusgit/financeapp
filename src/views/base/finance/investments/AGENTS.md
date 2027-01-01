# src/views/base/finance/investments

> Shared logic of the investments screens, computer and phone: list, forms, money, delete.
> Skip unless an investment screen changes. Rules: `lib/finance/investments.ts`.
> Updated 2026-12-31 · ADR-0041 to 0044, 0048, 0049

- Never rank or recommend a product (ADR-0041).
- Broto says only what is on the screen, in up to 60 characters, and no amount while values are hidden (`broto.ts`, `getBrotoLines`).
- A type "i" says how the type works, never whether to buy it (`investments.typeTip.*`).
- A loss is neither spending nor green; money moves are never income or expense.
- Deleting with money asks where it goes, as a savings box does.
- Create, deposit and redeem send an idempotency key made when the form opens.
- `market.ts` (rules in `lib/finance/market.ts`) is the "Mercado" tab: stored official rates and the CDB x LCI sums of the server (#629).
- `evolution.ts` (ADR-0047): a month before the first record is a gap, never zero; the comparison says the CDI is before tax and never advises.
- Quantity and price of FII and ETF are typed, the total computed (ADR-0046); both platforms pass `quotas: true` to `useInvestmentMoney`.
- `dividends.ts` (rules in `lib/finance/dividends.ts`, ADR-0048) is the "Proventos" tab: the forms say what happens to the money; a holding is never a destination.
- The calculator only works on typed numbers, on both platforms (ADR-0044).
