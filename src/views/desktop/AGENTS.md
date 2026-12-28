# src/views/desktop

> Computer screens (Vuetify). Skip if the change is only on the phone (`../mobile/`).
> Home (Início): `overview/`. Entry and list: `transactions/`. Accounts and cards: `accounts/`. Planning: `finance/`.
> Updated 2026-12-27 · ADR-0012 to 0016, 0028

- Cards, tabs and bars animate by themselves (`styles/desktop/base/_motion.scss`); add only what is specific.
- The assistant rests at the bottom right in its own 90 px lane; never put content over it.
- A form's primary button takes `data-enter-submit` so Enter saves it (`lib/ui/enter_submit.ts`); never on delete or clear (ADR-0028).
