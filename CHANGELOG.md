# Changelog

All notable changes to this project are listed here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- New look in light and dark themes: blue, lime and cream, a heading font, and a dark theme in neutral grays (2026-12-27).
- Motion on desktop and phone: screens assemble on entry, tabs slide, buttons respond to the touch, bars fill and amounts count up. Home, entry, bills and movements have their own motion on one or both platforms (2026-12-27).
- Five assistants, one at a time on the screen it belongs to, that react to the situation of the month and can be tapped (2026-12-27).
- Accounts: inform the balance of today and the opening balance adjusts itself (2026-12-24).
- Installments: a new purchase can be registered by the value of one installment and the number of the next one ("6 de 12 de R$ 200"), without typing the total (2026-12-24).
- Cards: "Total de todos os cartões" on the bills screen (desktop and mobile) informs the statement total of every card at once, asking the days of a card that has none (2026-12-24).
- AI: four read-only finance MCP tools (`query_finance_safe_to_spend`, `query_finance_category_limits`, `query_finance_card_statements`, `query_finance_goals`) so an AI client on the phone can consult the app. MCP stays off by default; no write tools yet. Existing MCP tokens must be regenerated to enable them (ADR-0008, `docs/runbooks/ia-mcp.md`, #92) (2026-12-21).
- Cards: "Conferir fatura em PDF" on the statements screen (desktop and mobile) compares a statement PDF with the card's entries: matched, missing in the app, extra in the app and different amount. Deterministic text parsing on the server, no external API, read-only, nothing stored (ADR-0009, #93).
- Transactions: the new-transaction dialog (desktop and mobile) has an optional "É de uma meta?" select. After a successful save the transaction is linked to the goal with the transaction amount (2026-12-20). A failed link keeps the transaction and shows a toast.
- Goals: money is stored in a goal by account (no transaction needed); withdrawals go to an account or a posted transaction. An installment purchase can belong to a goal and each posted installment adds to it (ADR-0007).
- Repository bootstrapped from ezBookkeeping v2.2.0.
- Agent rules, project documentation, ADRs and runbooks.

### Changed
- "Quanto sobra" counts the income still scheduled for the month and the monthly saving target (2026-12-24).
- Savings boxes show the estimated value, marked as an estimate, without writing anything to the ledger (2026-12-27).
- Desktop: savings boxes come first on the goals and savings screen (2026-12-27).
- Charts: near-duplicate options, radar and bubble charts, fiscal year periods and the balance views (already in "Patrimônio") are no longer offered (2026-12-23).
- Reports: the summary opens with "Onde foi o dinheiro" (spending by category against the previous month); day comparisons are collapsed; the Sankey and card blocks left the page; "Compra × pagamento" is now a switch in "Mês a mês". The projection counts what is owed on cards without closing and due days (2026-12-23).

### Fixed
- Review findings on the finance screens, and account colors stay readable on white (2026-12-26).
- Scheduled transactions (a monthly salary, for example) whose time passed while the server was off are now created when it is back, up to 92 days back (2026-12-23).
- Found by the load test (2026-12-23): "limpar todos os dados" also erases goals, limits, plans, bills and the other finance data; a transfer no longer fails when the next position of its second is taken; deleting the expense or transfer of a payment makes the bill or statement unpaid again; accounts and categories that a plan or bill still posts to cannot be deleted; a double tap on paying a statement or saving a trip no longer answers with a server error.
