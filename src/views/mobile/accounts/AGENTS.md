# accounts (phone)

> "Bancos e cartões" on the phone: the accounts list and its forms; the net worth tab is `../finance/NetWorthPage.vue`.
> Skip it for the computer screens (`src/views/desktop`) or anything that is not about accounts, cards or net worth.
> Updated 2026-12-27 · ADR-0001, 0002

- Order: net worth first, then what it is made of.
- Bank icons keep their brand colors and have no motion of their own. Other colors come from the theme (`docs/design/direcao-visual.md`).
- Balances never count up: the owner compares them with the bank.
- Nothing animates while sorting. Motion is the shared one (`styles/mobile/base/_motion.scss`); add no durations or curves.
- The assistant is one shared layer: do not place it on these screens, and keep it out of the reconciliation.
