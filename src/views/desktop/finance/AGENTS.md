# src/views/desktop/finance

> Planning screens (desktop): bills, limits, goals, savings boxes, installments, reports and others. Skip for Início and entries.
> Find your screen below.
> Updated 2026-12-31 · ADR-0012 to 0016, 0022, 0023, 0041, 0042, 0049

| Screen | First on screen | Assistant | Do not |
|---|---|---|---|
| Bills | amount still to pay and late ones | box | animate every row, move a row before the save confirms |
| Limits | over, then near the limit | box | pulse bars or blink red |
| Guardar (`SavePage.vue`, parts in `save/`) | total in savings boxes, then goals, then boxes | little pig | party each time a done goal is opened |
| Fiado (`ThirdPartyPage.vue`, parts in `loans/`) | amount still to receive, then open ones | little pig | warn about interest or send messages |
| Investments (`InvestmentsPage.vue`, parts in `investments/`) | invested assets, then available and locked | none yet (#627) | rank or recommend, colour a loss green, show later features |
| Net worth | the total, then by account kind and by month | the card one, shared layer | count up balances; rules in `../accounts/AGENTS.md` |
| Reports, projection | month summary | note | count up compared numbers, compare the open month with a whole one |

- "Guardar" is one list for goals and boxes (ADR-0022); one total, of the boxes, never summed with goals. Logic shared with the phone: `views/base/finance/save/` (one composable per form and one for the list; `ui.ts` is what each app gives them).
- A savings box shows the estimated value, marked as estimate, and writes nothing to the ledger (ADR-0006).
- Celebrations follow `docs/design/assistente-regras.md`.
