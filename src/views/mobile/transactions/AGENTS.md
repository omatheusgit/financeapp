# src/views/mobile/transactions

> Anotar gasto and Movimentações (mobile): the entry page is `EditPage.vue`. Skip for other screens.
> These are upstream files: keep edits small and list them in the PR.
> Updated 2026-12-27 · ADR-0012 to 0016, 0027

- Entry: value first and ready to type; never animate the typed value, delay the keyboard or move categories. No assistant while open.
- The account is a labeled field right below the value in all three types; a card expense never says it left a bank (`lib/finance_entry_account.ts`). Height is tight: check 360x640 and 360x740.
- The app keypad is the default; the device keyboard is an opt-in kept per device (ADR-0027). Both must keep working.
- After saving, go back to where the person was.
- List: month totals and days; only the header and first card enter in sequence; scrolling, search and filters animate nothing. The newly saved entry blinks once.
