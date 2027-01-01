# pkg/finance/investments

> What the owner bought (CDB, Tesouro, LCI/LCA, fund, FII, ETF, other), noted by hand.
> Skip unless holdings, their money or their value change. Docs: `docs/domain/finance-modules.md`.
> Updated 2027-01-01 · ADR-0041, 0046, 0047, 0048

- A holding is a base account of the investment category plus `finance_investment_holdings`; never a savings box (`savings.Service.Reserved`).
- Never rank or recommend products (ADR-0041). No external API.
- Money between accounts is a transfer. Yield, loss and money from outside the app are balance modifications (`services.SetBalanceAt`, the opening balance absorbs them): never income or expense. The one income is a dividend paid in cash (below).
- Every money change takes the per-user lock (`Service.lock`), `Create` included.
- Invested = `Principal`: transfers of the account plus external events; a redemption takes principal first.
- FII and ETF with a quantity: a sale takes the average cost out, and a trade sets the value from its price (`quotas.go`, ADR-0046). Modifying without a quantity never clears it.
- Maturity notices are 30 and 7 days before, each dismissed on its own (`notices.go`); never say what to do with the money.
- Evolution (`evolution.go`, ADR-0047): never read a past balance of a holding from the base (#638); a new path that changes a value records an event with its day. A number that cannot be computed is null, never a guess.
- Dividends (`dividends.go`, ADR-0048): a received one with a destination is an income there on its day (yield category of the boxes), expected or outside ones move nothing; destination is never a holding. In the evolution they are money taken out, invested stays.
- Deleting keeps the account, its transactions and the received dividends; expected ones go.
- `market.go` shows the stored official rates and does the CDB x LCI arithmetic on typed numbers only (`rates`, `taxrules`).
- Own tables: `finance_investment_holdings`, `finance_investment_events`, `finance_investment_dividends`.
