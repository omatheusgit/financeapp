# src/views/desktop/finance/loans

> Cards and dialogs of "Fiado" on the computer (`../ThirdPartyPage.vue`). Skip for other screens.
> The phone screen is still the old list.
> Updated 2026-12-29 · ADR-0037, 0038

- Looks like "Guardar": `save-card`, `save-value`, `ebk-tone-badge`, `ebk-bar` and the little pig on each card.
- Rules and preview math in `lib/finance/loans.ts`; they repeat `pkg/finance/loans`, the server decides.
- No legal warning or limit on interest (ADR-0037).
- "Cobrar" only builds a text to copy; the app sends nothing.
