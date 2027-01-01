# Changelog

All notable changes to this project are listed here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

Changes not published yet are in [changelog.d/](changelog.d/), one file each. They get a section here after their release.

## [0.11.0] - 2026-12-31

### Changed
- Taking the whole value out of a FII or ETF that has a number of quotas now also clears the quotas and what was invested.

## [0.10.0] - 2026-12-31

### Added
- The emergency reserve on "Guardar" now shows where you stand: the first step (6 months, a green light to start investing a part) and the full reserve (12 months, the advice for a MEI).
- You can confirm your monthly cost and change the two steps from the reserve card. A confirmed cost counts for achievements.
- A new achievement for 12 months of reserve; reaching 6 and 12 months is announced once.
- The server can now keep the investments you note by hand (CDB, Tesouro, LCI/LCA, fund, FII, ETF and others): what you invested, what it is worth today and the result. The screens come in a later change.
- Updating the value of an investment counts as yield or loss, never as income or spending.
- Under the net worth total, the app now shows how much you can withdraw within a day ("Disponível") and how much is locked or fluctuates ("Preso ou oscila"), with an "i" that explains the split. It only appears when some money is locked.
- New "Investimentos" screen on the computer, with a summary (what your investments are worth, what you put in, the result, what you can withdraw and what is locked) and your portfolio.
- Note an investment with the amount and the day, or only with what it is worth today. Add money, redeem, update the value, edit and delete it; deleting asks where the money goes.
- "Investimentos" on the phone, in the Menu: summary, portfolio with a filter by type, note an investment both ways, edit, add money, redeem, update the value and delete (#626).
- Broto, the assistant of "Investimentos", joins the crew (also on the opening and login screens); tap it to hear what is on the screen. It never recommends a product (#627).
- An "i" for each investment type, when choosing it, in the form and in the detail (#627).
- The guided tour now explains "Investimentos", on the computer and the phone (#627).
- When an investment is about to mature, a card on Home says so 30 days before and again 7 days before, on the computer and on the phone. "Ok, entendi" hides it.
- Investments on the phone: the "Mercado" tab with the official rates and the CDB x LCI calculator.
- Investments: a "Mercado" tab on the computer with the official rates (Selic, CDI, IPCA and poupança), each with its date, and a calculator of what a CDB and an LCI or LCA leave after tax.
- A test copy of the app can be published on the AWS Amplify free plan, with fake data only (`docs/runbooks/amplify.md`).

### Changed
- The emergency reserve on "Guardar" and in the achievements is now the same number: reserve savings boxes without a goal, outside the company, counting only what can be withdrawn today, after IOF and income tax. The months shown may be lower than before.

### Fixed
- On the phone, the title of the investment form and detail no longer overlaps "Cancelar" or "Fechar".
- The emergency reserve card on "Guardar" no longer disappears when there is money in the reserve but no monthly cost yet: it offers a button to inform it.
- Saving an investment twice at the same time (a retried request, for example) now creates it once and never takes more money than the source account has.
- The AWS Amplify test copy no longer ships an image library built for the wrong processor, and its runbook lists the upload and build limits.

## [0.9.0] - 2026-12-30

### Added
- Backend for "Fiado", the money people owe you: loans and sales to receive, with simple interest, installments, partial payments, reminders and giving up. Money lent and received back stays out of your spending and income. The screens come later.
- Computer: the "Fiado" screen ("Fiado - agiotagem") follows who owes you, in cards like the savings ones: lend money or sell on credit, with simple interest and installments, record what you receive, add interest, copy a reminder message, see the history, give up, and turn an expense tagged "De terceiros" into a record.
- Phone: the "Fiado" screen ("Fiado - agiotagem") is the same as on the computer, in cards like the savings ones: lend money or sell on credit, with simple interest and installments, record what you receive, add interest, copy a reminder message, see the history, give up, and turn an expense tagged "De terceiros" into a record.
- "É fiado" on the expense and installment purchase forms, on the computer and the phone: mark it, optionally say who, and the record appears in "Fiado" linked to the entry. Not shown without a connection.
- Home reminds you of "Fiado" installments due today or late, with "Recebi" and "Cobrar" right on the card, on the computer and the phone.

### Changed
- "Me devem" is now called "Fiado" in the menu, on the computer and the phone.
- Money you lent and marked "De terceiros" no longer counts as spending on the home screen and in Reports, and what comes back of it no longer counts as income. Interest still counts as income. Balances, statements and transaction lists are the same as before.
- Reports show "A receber", what is still open in "Fiado" today, with a link to that screen.

### Fixed
- Fiado: turning an installment of a purchase into a loan keeps the value you typed and waits for the whole purchase before saving.
- Fiado: the day of a payment follows the time zone set in the app, not the one of the device.
- Cancelling a deletion on the computer (loan, goal or savings box) no longer raises an error in the background.
- Editing an installment purchase marked "É fiado" no longer accepts a total below the amount lent; the app says how much that is and what to do.

## [0.8.0] - 2026-12-29

### Added
- Phone: the assistant reacts at random when tapped (never twice in a row), when held, when dropped and when thrown; five quick taps annoy it. No party while there is a problem, and nothing moves with reduced motion (#567).
- Reports: with a company account you can choose Personal, Company or Everything together. It opens on Personal. In Everything together, transfers between your accounts are not counted (#575).
- Company view and the company block show pro-labore and profit transferred to your accounts, and what stayed in the company.
- Meal and food voucher (VR/VA) account type: the balance stays out of the safe to spend amount and of the net worth, while its purchases count in limits and reports (#576).
- Cora is now in the bank icons for accounts, on the computer and the phone.

### Changed
- The new goal and savings box forms ask one thing at a time, on the computer and the phone: each answer only opens what applies to it. Poupança asks nothing about redemption, money that does not yield asks nothing about rate or tax, and the asset class is now an "emergency reserve" checkbox.
- The 52-week challenge is behind a link, and the box created for a goal no longer counts as emergency reserve unless you mark it.
- Saving into a goal or savings box needs the money in the source account. When it is short, the app asks how the money got there: set today's balance, add an income or transfer from another account.
- A savings box can no longer go negative, and an account below zero shows "Negative balance, check it".
- An account with no category gets the whole basic list the first time it opens, however it was created, on the computer and the phone.
- The basic list now covers a MEI or ME business (Simples Nacional): a group of its own for business taxes (DAS, INSS and FGTS, others), accountant, payroll, marketing, rent and bank fees, plus sales and services as income, VR/VA under salary, a health plan under health, and new transfer categories, including pro-labore and profit distribution.
- "Add default categories" adds only what is missing, without duplicating.
- On the computer, an entry asks only for its date, with Today and Yesterday shortcuts; the time is no longer shown in the form or in the list.
- "Save & New" is now a button, and it keeps the chosen date for the next entry.
- On the phone, the date sheet of an entry asks only for the day, with Today and Yesterday; "Add another" keeps the chosen day.
- The credit card form asks for the closing and due days, the same ones Bills uses, instead of the statement date, on the computer and the phone. A statement date typed before comes filled as the closing day.

### Fixed
- The "transfer from another account" shortcut now sends the money into the account that is short, on the computer and the phone.
- On the phone, after adding the missing money the saving form comes back already filled in.
- "Transfer from another account" is only offered when an account has money, and starts from that account, never from an empty savings box.
- On the phone, the "i" next to titles and numbers inside a screen is smaller, to match the text beside it.
- A poupança savings box no longer asks how it yields. Its estimate now uses the official poupança rate of the Central Bank, credited on the anniversary of each deposit, instead of a percent of CDI.
- Computer: the assistant no longer sits on a strip that covered the bottom of the window. It can be dragged anywhere and stays where you leave it (#569).
- A new installment purchase starts on the due day of the chosen card instead of day 10, on the computer and the phone. A day you type is kept.
- A new credit card with only one of the two days asks for the other, and a card with no days says that no statement will show, on the computer and the phone. Old cards without days can still be edited.

## [0.7.0] - 2026-12-28

### Added
- Celebration after putting money into a savings goal (computer and phone), with a full screen when the goal is reached and no confetti while the month has a problem.
- Server list of achievements: reached goals, paid-off installment purchases with the monthly amount freed, and purchases close to the end (`/finance/achievements/list.json`).
- Achievements list now includes streaks of closed months (saving, in the black, within limits, bills on time) and how many months of expenses the emergency reserve covers.
- "Conquistas" tab in "Metas e caixinhas" on the computer: reached goals and streaks with what each one means, what is closest to being earned and the paid-off purchases.
- "Compra quitada!" celebration when paying a card statement finishes an installment purchase, on computer and phone.
- On the computer, the loose assistant tells once about achievements earned without an action, and says how many you have when touched on the Conquistas screen, which highlights a new paid-off purchase.
- "Conquistas" on the phone, opened from the Menu under "Planejamento": what was earned (tap for the explanation), what is closest, and the paid-off purchases with how much they free per month (#473).
- The app remembers which screens were already explained to you, on any device.
- On the computer, the guided tour now goes through every screen. A new user chooses to see everything at once or to have each screen explain itself on the first visit; both can be replayed from the avatar menu.
- On the phone, the guided tour now goes through every screen, from Home to the Menu, including Achievements, with the same choice as on the computer: see everything at once or have each screen explain itself on the first visit. The Save screen gets its steps after it is redone.
- Computer: every screen has an "i" in the top bar saying what it is, and every home block, such as "Meu mês", has its own (#478).
- On the phone, every screen and home block has an "i" next to its title that explains what it is and how it works.
- Reports (phone): "Monte o seu" answers ready or custom questions about spending, by month, day of the week or total (#522).
- Reports (computer): "Monte o seu" answers ready or custom questions about spending, by month, day of the week or total (#522).
- No celular, dá para escolher em Preferências digitar o valor com o teclado do próprio aparelho, com OK, 00 e centavos automáticos.

### Changed
- On the phone, "Save" ("Guardar") is now one list of goals and savings boxes, with the total held in savings boxes. Every action is a button on the card (#488, #489).
- A new goal asks where the money stays: an account, a savings box, a new savings box created in the same step, or "I do not know yet". A goal with its own box is shown as one card (#489).
- A goal without a place takes money only after you say where it stays (#489).
- Each savings box has a "+" and an "Add" button, which record the money and where it came from (#488).
- The phone bottom bar is now Home, Transactions, "+", Save ("Guardar") and Menu. The Menu holds every destination and setting, with late bills and limits over marked, and replaces the "Plan" and "More" screens (#488).
- On the phone the limits screen is titled "Spending limits".
- On the computer, "Goals" and "Savings boxes" are now one "Guardar" screen, as on the phone, with the total held in savings boxes. The menu item is now "Guardar"; the old addresses still open it (#489).
- A goal asks where the money stays, and each savings box has an "Add" button, also on the computer. The other actions of a card open from its arrow (#489).
- Money noted for a savings goal in a checking account or wallet is now taken out of "left to spend", shown as "Reserved for goals"; it also counts toward what to save this month (#489).
- A goal is no longer marked as reached when its account holds less than what the goals noted there. Screens to choose where a goal keeps its money, or to give it its own savings box, come next.
- On the computer, screens open at once: they no longer build block by block, and the opening animation is gone. Buttons, the mouse, theme changes and celebrations still respond.
- On the phone, a new movement shows where the money came from or went in a labeled field with the logo and balance ("Saiu de", "Entrou em", "Foi para"; for cards, "No cartão" and what is owed), accounts are picked with one tap from a single list, tags have their own button, and time zone and location wait behind "Mais" in the details.
- Reports (phone): inflows and outflows have their own block with a plain sentence, and "Comparar dias" is now part of "Monte o seu" (#522).
- Reports (computer): inflows and outflows have their own block with a plain sentence, and "Comparar dias" is now part of "Monte o seu" (#522).
- Reports (computer and phone) and the Charts page leave the company account out of your numbers, like the home screen; what the company pays you counts as inflow. The "Empresa" block still counts it, and choosing accounts in the Charts filter shows exactly what you chose.
- A new savings box gets its own account, listed under "Savings boxes" in Accounts, and the money leaves the account you pick.
- Savings boxes have a Withdraw button; adding and withdrawing start on the account the money came from.
- Deleting a box gives its balance back to that account, or asks what to do when there is none.
- The "i" and the guided tour of Save now explain in plain words that a savings box has its own account: the money leaves the account you pick and goes back when you withdraw or delete. The "i" of Reports, Charts and the phone Menu were brought up to date.

### Fixed
- On the phone, going to the Home from the bottom bar or closing a new entry no longer leaves the previous address behind, so reloading stays on the Home.
- On the computer, clicking "Expense", "Income" or "Transfer" while the pictures of a transaction are open goes back to its fields.
- Pictures of a transaction load when the app is opened at an address other than the configured one, such as over Tailscale.
- On the phone, "Add Picture" in the "..." menu of a new transaction now shows the picture field.
- On the phone, a long name in the Home greeting now takes a second line instead of being cut off.
- On the phone, the "i" of Bills now names the "Pay" button shown on the screen, and the frame the guided tour draws is no longer cut at the edges of the screen.
- Phone: the assistant no longer sits on a strip that covered the screen. It is loose, can be dragged anywhere above the bottom bar and stays where you leave it (#510).
- Reports: "Comparar dias" no longer counts weeks before your first entry as days without spending (#520).
- Reports: in "Mês a mês" the running month is compared with the same days of the month before (#520).
- Reports: entries dated after today no longer count in "Onde foi o dinheiro" for the running month (#520).
- Phone: the statistics filter buttons fit on one line on narrow screens (#520).
- The box card and its deposits show what it is for (emergency reserve, fixed or variable income).
- The amount field of a new box starts empty, and the initial balance error says what is wrong.
- On the computer, Enter in a one-line field now saves the form (Ctrl+Enter from the description), and Tab goes from field to field without stopping on the calculator button.
- Reports: the Business block now counts every income and expense of the company account, whatever the category (transfers are left out).
- When a deleted savings box gives its money back, its goals go with it and keep their value.
- A savings box created by the first deposit of a goal remembers the account the money came from.
- Deleting a savings box leaves its goal with the value it showed, even after a withdrawal made on the box itself.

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
