# accounts (desktop)

> "Bancos e cartões" on the desktop: the accounts list and its dialogs; the net worth tab is `../finance/NetWorthPage.vue`.
> Skip it for the phone screens (`src/views/mobile`) or anything that is not about accounts, cards or net worth.
> Updated 2026-12-27 · ADR-0001, 0002

- Order: net worth first, then what it is made of. Do not put explanations above the numbers.
- Bank icons keep their brand colors and never move. Other colors come from the theme (`docs/design/direcao-visual.md`), never fixed here.
- Balances never count up: the owner compares them with the bank.
- Nothing animates while dragging to reorder. Motion is the shared one (`styles/desktop/base/_motion.scss`); add none.
- The assistant is one shared layer: do not place it on these screens, and keep it out of the reconciliation.
