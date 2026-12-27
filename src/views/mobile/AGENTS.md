# src/views/mobile

> Phone screens (Framework7). Skip if the change is only on the computer (`../desktop/`).
> Home: `HomePage.vue`, `overview/`. Menu: `SettingsPage.vue`, `Menu*Page.vue`. Also `transactions/`, `accounts/`, `finance/`.
> Updated 2026-12-27 · ADR-0012 to 0016, 0021

- Bar and Menu follow ADR-0021: every destination and setting stays reachable from the Menu (`e2e/mobile/menu.e2e.ts`).
- Motion: `lib/ui/mobile_motion.ts`. The tab bar rebuilds a page on each visit: "enter only once" needs a module variable (see `data-ebk-entered`).
- The assistant rests at the bottom left in its own 66 px lane; values are on the right.
- Login and unlock (`components/_auth.scss`): the crew stands still, nothing reacts to typing, only the form card moves in.
- Check 360 px width, light and dark.
