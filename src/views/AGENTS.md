# src/views

> Screens. `desktop/` is the computer, `mobile/` the phone, `base/` the logic both share. Skip for shared components.
> Finance screens are in `desktop/finance/` and `mobile/finance/`.
> Updated 2026-12-27 · ADR-0002

- One PR per screen and platform for visual work.
- Before a visual change read the screen's section in `docs/design/ux-vida.md` and the colors in `docs/design/direcao-visual.md`.
- Motion: the computer animates cards, tabs and bars by itself (`styles/desktop/base/_motion.scss`); add only what is specific. Phone: `lib/ui/mobile_motion.ts`.
- The phone tab bar rebuilds a page on each visit: "enter only once" needs a module variable.
- A changed flow updates `e2e/`.
