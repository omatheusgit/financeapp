# Changelog

All notable changes to this project are listed here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

Changes not published yet are in [changelog.d/](changelog.d/), one file each. They get a section here after their release.

## [0.6.0] - 2026-12-27

### Added
- New look in light and dark themes: blue, lime and cream, a heading font, and a dark theme in neutral grays (2026-12-27).
- Motion on desktop and phone: screens assemble on entry, tabs slide, buttons respond to the touch, bars fill and amounts count up. Home, entry, bills and movements have their own motion on one or both platforms (2026-12-27).
- Five assistants, one at a time on the screen it belongs to, that react to the situation of the month and can be tapped (2026-12-27).
- The app remembers on the server whether you already answered the guided tour, so phone and computer do not both offer it.
- Computer: an "i" next to "Quanto sobra no mês", "Falta pagar no mês", the card statements, the limits and the goals explains the number in plain words. Opens by click or keyboard (#419).
- Phone: the same "i" explanations on the home screen, bills and goals, opened with a tap (#420).
- A new user on the computer is offered a short guided tour of the home and the menu. It can be skipped and taken again from the avatar menu or from any "i".
- A new user on the phone is offered a short guided tour of the home and the bottom bar. It can be skipped and taken again from the Mais tab or from any "i".
- On the phone, each savings box shows estimated taxes, how much can be withdrawn today and an "i" explaining when the money can leave.
- Each savings box shows estimated IOF and income tax, how much can be withdrawn today and what is still locked, with an "i" that explains when the money can leave.
- Savings boxes can record daily liquidity, a grace period per deposit or a maturity date.
- Celebration with the assistant after saving an entry (computer and phone) and after paying a bill or card statement; no confetti while the month has a problem.
- The app now opens on a short splash with the five assistants and the name: at most 800 ms, only when it is opened, and a tap or a key skips it. It does not show with reduced motion or with animations off.
- Desktop log in and unlock: the five assistants stand under the drawing, and the form card rises in (also on sign up and unlock).

### Changed
- Savings boxes show the estimated value, marked as an estimate, without writing anything to the ledger (2026-12-27).
- Desktop: savings boxes come first on the goals and savings screen (2026-12-27).
- Phone "Limites": the limits rise one after the other when the screen opens, the bars fill once and then go from the old value to the new one, another month fades in and a placeholder holds the first load (#430).
- Desktop "Bancos e cartões": net worth now comes first, the net worth tab is split into cards, and the cards rise one after the other when the screen opens.
- Desktop "Parcelas": the purchases rise one after the other when the screen opens, a placeholder holds the first load and the progress bars fill once. The card assistant now keeps this screen company (#430).
- Desktop "Projeção": the numbers and the table rise when the screen opens, a placeholder holds the first load and another period replaces them in place (#430).
- Desktop "Relatórios": the cards and the folded comparisons rise when the screen opens, the spending bars fill once and then go from the old value to the new one, another month fades in, a placeholder holds the first load and the charts stay still with reduced motion (#430).
- Desktop "Revisar": the confirmed card leaves to the side, and emptying the queue is celebrated once (#430).
- Desktop settings: the cards rise when another page of the settings menu is opened (#430).
- Desktop "Gráficos": with reduced motion the charts now appear still (#430).
- Desktop "Assinaturas": the totals and the lists rise when the screen opens and a placeholder holds the first load (#430).
- Desktop "Me devem": the total and the list rise when the screen opens and a placeholder holds the first load (#430).
- Desktop "Viagens": the trips rise when the screen opens, a placeholder holds the first load and the budget bars fill once. The little pig now keeps this screen company (#430).
- Phone "Bancos e cartões": the cards rise one after the other when the screen opens, and the net worth tab shows the same summary card as the balances tab.
- Phone "Parcelas": a placeholder holds the first load and the bars fill once, then only go from the old value to the new one (#430).
- On the phone, the login and unlock screens now use the app colors (light and dark), show the five assistants standing still above the name and bring the form card in once.
- Phone "Projeção": a placeholder holds the first load (#430).
- Phone "Relatórios": the blocks rise when the screen opens, the bars fill once and then go from the old value to the new one, another month slides in without rebuilding the list and a placeholder holds the first load (#430).
- Phone "Revisar": a placeholder holds the first load, the confirmed card leaves to the side and emptying the queue is celebrated (#430).
- Phone "Assinaturas": a placeholder holds the first load (#430).
- Phone "Me devem": a placeholder holds the first load (#430).
- Phone "Viagens": a placeholder holds the first load, the bars fill once and then only go from the old value to the new one, and a trip within budget has a blue bar instead of a green one (#430).
- Phone "Planejar": the three cards rise one after the other when the screen opens, also from the bottom bar, and the cards and shortcuts shrink while pressed (#430).

### Fixed
- Review findings on the finance screens, and account colors stay readable on white (2026-12-26).
- The assistant's corridor on the phone no longer cuts the top of the "+" button.

## [0.5.0] - 2026-12-24

### Added
- Accounts: inform the balance of today and the opening balance adjusts itself (2026-12-24).
- Installments: a new purchase can be registered by the value of one installment and the number of the next one ("6 de 12 de R$ 200"), without typing the total (2026-12-24).
- Cards: "Total de todos os cartões" on the bills screen (desktop and mobile) informs the statement total of every card at once, asking the days of a card that has none (2026-12-24).
- A card statement can be informed by its total only, without listing the purchases.
- AI: an AI client can log entries by chat, saved only after confirmation.
- The mobile QR code shows the address a phone can open.

### Changed
- "Quanto sobra" counts the income still scheduled for the month and the monthly saving target (2026-12-24).
- Charts: near-duplicate options, radar and bubble charts, fiscal year periods and the balance views (already in "Patrimônio") are no longer offered (2026-12-23).
- Reports: the summary opens with "Onde foi o dinheiro" (spending by category against the previous month); day comparisons are collapsed; the Sankey and card blocks left the page; "Compra × pagamento" is now a switch in "Mês a mês". The projection counts what is owed on cards without closing and due days (2026-12-23).

### Fixed
- Scheduled transactions (a monthly salary, for example) whose time passed while the server was off are now created when it is back, up to 92 days back (2026-12-23).
- Found by the load test (2026-12-23): "limpar todos os dados" also erases goals, limits, plans, bills and the other finance data; a transfer no longer fails when the next position of its second is taken; deleting the expense or transfer of a payment makes the bill or statement unpaid again; accounts and categories that a plan or bill still posts to cannot be deleted; a double tap on paying a statement or saving a trip no longer answers with a server error.
- Late bills, card installments in the projection and subscriptions.
- Net worth history counts third-party spending.
- A card without closing and due days asks for them instead of assuming 1 and 10.
- Clearer screens for a new user, goals, cards and the account picker; text stays readable and money colored.

## [0.4.0] - 2026-12-23

### Added
- Entries can be recorded without a connection and are sent later.
- Trips with their own budget, apart from the monthly limits.
- Company accounts can be marked, keeping their money out of the personal numbers.
- Late and upcoming payments, a month block and account groups on the desktop home; price, limit pace and weekday tips; the reason behind the app's mood.

### Changed
- The main menu has eight entries with tabs on top of every screen.
- New desktop home grid and new phone screens: bottom bar, Plan, More, movements, entry, bills, accounts and home.
- Account and category badges are colored by type, and charts follow the same colors.

### Fixed
- "Quanto sobra" counts only money that can be spent, and all card debt.
- No more server errors when requests overlap on SQLite.

## [0.3.0] - 2026-12-22

### Added
- Suggestions: a limit from the average of the last 3 months, the category used before for the same description, frequent entries in one tap and the last used account.
- Months of spending covered by the reserve, and a calendar file with the bill due dates.
- An installment purchase can be edited or deleted without changing what was already posted.
- Business summary of the last 12 months on the reports page.
- Paying a fixed bill adds the expense; bills and card days are available on the phone.

### Fixed
- New users can record income; net worth history, first-month projection, zero statements, stale balances and clipped texts.

## [0.2.0] - 2026-12-22

### Added
- Savings boxes: estimated yield of the month, month closing, yield chart, comparison with inflation (IPCA) and asset classes.
- Goals: deposits per month and the 52-week challenge.
- Cash-flow projection with what-if, installment outlook, forgotten subscriptions, net worth and CSV export of the month report.
- Third-party spending left out of your totals and listed as money to receive; purchase month against paid month.
- Tip of the day with a welcome and the app's mood.
- Categories and subcategories can be created while adding an entry; new login and sign-up look.

### Changed
- Rare options and account types are behind "Mais opções", with plainer words.

### Fixed
- Phone titles, totals and account names are no longer cut off; spending is always shown in red.

## [0.1.0] - 2026-12-21

### Added
- AI: four read-only finance MCP tools (`query_finance_safe_to_spend`, `query_finance_category_limits`, `query_finance_card_statements`, `query_finance_goals`) so an AI client on the phone can consult the app. MCP stays off by default; no write tools yet. Existing MCP tokens must be regenerated to enable them (ADR-0008, `docs/runbooks/ia-mcp.md`, #92) (2026-12-21).
- Cards: "Conferir fatura em PDF" on the statements screen (desktop and mobile) compares a statement PDF with the card's entries: matched, missing in the app, extra in the app and different amount. Deterministic text parsing on the server, no external API, read-only, nothing stored (ADR-0009, #93).
- Transactions: the new-transaction dialog (desktop and mobile) has an optional "É de uma meta?" select. After a successful save the transaction is linked to the goal with the transaction amount (2026-12-20). A failed link keeps the transaction and shows a toast.
- Compare a category's share with the IBGE reference and with your own limit.
- Opening balance when a savings box is created on the phone.

### Changed
- The sign-up link is hidden when sign-up is closed, and the display name is optional.

### Fixed
- Dashboard widgets are no longer clipped and the home editor is stable.

## [0.0.4] - 2026-12-20

### Added
- Goals: money is stored in a goal by account (no transaction needed); withdrawals go to an account or a posted transaction. An installment purchase can belong to a goal and each posted installment adds to it (ADR-0007).
- Phone: create installments and goals and pay card statements.
- Savings boxes with daily yield (official CDI), IOF and income tax per deposit, opening balance and value check.
- Security: stronger password hashing, security headers, new-device login notice and an audit trail of financial changes.
- Read-only offline mode and install prompt; home picker and first-run setup; review queue, income flow report and interactive charts.
- Weekly restore drill, failure alerts and vulnerability report.

### Changed
- The app is named Finance App, with its own icon, a neutral dark theme and a two-step category picker.

### Fixed
- Dates use the app's locale and time zone; installments reject accounts under a hidden parent.

## [0.0.3] - 2026-12-19

### Added
- Published app image with automatic update and rollback.
- Phone planning menu and finance pages; brand icons for accounts and categories; card bills in the reports.
- Home with a violet look, no scrolling and a limits widget.

### Fixed
- Portuguese texts, one active limit per category and month, hidden categories in installments.

## [0.0.2] - 2026-12-18

### Added
- Installment purchases, monthly limits per category, card statements, recurring bills and savings goals.
- Reports page, side menu on the desktop and a big add-expense button.
- Plain Portuguese texts, expenses in red and preset categories.
- Backup and restore, with an encrypted daily copy to Google Drive, and fictitious sample data.

### Fixed
- Paying a card statement is a transfer, not a second expense.

## [0.0.1] - 2026-12-17

### Added
- Repository bootstrapped from ezBookkeeping v2.2.0.
- Agent rules, project documentation, ADRs and runbooks.
