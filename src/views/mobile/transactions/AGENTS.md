# src/views/mobile/transactions

> Anotar gasto and Movimentações (mobile): the entry page is `EditPage.vue`. Skip for other screens.
> These are upstream files: keep edits small and list them in the PR.
> Updated 2026-12-27 · ADR-0012 to 0016

- Entry: value first and ready to type; never animate the typed value, delay the keyboard or move categories. No assistant while open.
- After saving, go back to where the person was.
- List: month totals and days; only the header and first card enter in sequence; scrolling, search and filters animate nothing. The newly saved entry blinks once.
