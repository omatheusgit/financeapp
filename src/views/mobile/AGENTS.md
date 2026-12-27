# src/views/mobile

> Phone screens (Framework7). Skip if the change is only on the computer (`../desktop/`).
> Home (Início): `HomePage.vue` and `overview/`. Entry and list: `transactions/`. Accounts and cards: `accounts/`. Planning: `finance/`.
> Updated 2026-12-27 · ADR-0012 to 0016

- Motion: `lib/ui/mobile_motion.ts`. The tab bar rebuilds a page on each visit: "enter only once" needs a module variable (see `data-ebk-entered`).
- The assistant rests at the bottom left in its own 66 px lane; values are on the right.
- Login and unlock (`components/_auth.scss`): the crew stands still, nothing reacts to typing, only the form card moves in.
- Check 360 px width, light and dark.
