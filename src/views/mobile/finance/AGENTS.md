# src/views/mobile/finance

> Planning screens (mobile): bills, limits, goals, savings boxes, installments, reports and others. Skip for Início and entries.
> Find your screen below.
> Updated 2026-12-27 · ADR-0012 to 0016

| Screen | First on screen | Assistant | Do not |
|---|---|---|---|
| Bills | amount still to pay and late ones | box | animate every row, move a row before the save confirms |
| Limits | over, then near the limit | box | pulse bars or blink red |
| Goals and savings boxes | **savings boxes on top**, total saved, progress | little pig | party each time a done goal is opened |
| Achievements | new paid-off purchase, then what was earned | little pig, one on screen | reward spending, add points or locks |
| Net worth | the total, then by account kind and by month | the card one, shared layer | count up balances; rules in `../accounts/AGENTS.md` |
| Reports, projection | month summary | note | count up compared numbers, compare the open month with a whole one |

- A savings box shows the estimated value, marked as estimate, and writes nothing to the ledger (ADR-0006).
- Celebrations follow `docs/design/assistente-regras.md`.
