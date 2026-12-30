# src/views/desktop/finance/loans

> Cards and dialogs of "Fiado" on the computer (`../ThirdPartyPage.vue`). Skip for other screens.
> Logic shared with the phone: `views/base/finance/loans/`.
> Updated 2026-12-29 · ADR-0037, 0038

- Looks like "Guardar": `save-card`, `save-value`, `ebk-tone-badge`, `ebk-bar` and the little pig on each card.
- Behavior and texts live in `views/base/finance/loans/`; rules and preview math in `lib/finance/loans.ts`, which repeats `pkg/finance/loans` (the server decides).
- No legal warning or limit on interest (ADR-0037).
