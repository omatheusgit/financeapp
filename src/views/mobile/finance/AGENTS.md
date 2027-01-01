# src/views/mobile/finance

> Planning screens (mobile): bills, limits, goals, savings boxes, investments, installments, reports and others. Skip for Início and entries.
> Find your screen below.
> Updated 2026-12-31 · ADR-0012 to 0016, 0022, 0023, 0041, 0043, 0049

| Screen | First on screen | Assistant | Do not |
|---|---|---|---|
| Bills | amount still to pay and late ones | box | animate every row, move a row before the save confirms |
| Limits | over, then near the limit | box | pulse bars or blink red |
| Guardar (`SavePage.vue`, parts in `Save*.vue`) | total in savings boxes, then goals, then boxes | little pig | party each time a done goal is opened |
| Fiado (`ThirdPartyPage.vue`, parts in `Loan*.vue`) | amount still to receive, then open ones | little pig | warn about interest or send messages |
| Achievements | new paid-off purchase, then what was earned | little pig, one on screen | reward spending, add points or locks |
| Net worth | the total, then by account kind and by month | the card one, shared layer | count up balances; rules in `../accounts/AGENTS.md` |
| Investments (`InvestmentsPage.vue`, parts in `Investment*.vue`) | total invested; logic in `views/base/finance/investments/` | sprout (Broto), shared layer | rank or recommend a product, paint a loss as spending |
| Reports, projection | month summary | note | count up compared numbers, compare the open month with a whole one |

- "Fiado" wears the cards of "Guardar" (`styles/mobile/components/_finance-pages.scss`); logic shared with the computer in `views/base/finance/loans/`.
- "Guardar" is one list for goals and boxes, no tabs (ADR-0022). One total, of the boxes; goals are never added to it.
- Every action on a card is a visible button, never only a swipe.
- A goal without a place takes no value without one (ADR-0023). Say "caixinha" in user text.
- A savings box shows the estimated value, marked as estimate, and writes nothing to the ledger (ADR-0006).
- Celebrations follow `docs/design/assistente-regras.md`.
- `InvestmentMarket.vue` is the "Mercado" view of the investments screen: official rates and the CDB x LCI calculator (#629), logic in `views/base/finance/investments/market.ts`.
