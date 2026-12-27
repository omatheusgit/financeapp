# src/styles

> Global styles, themes and motion. Skip if you only change one component's layout.
> Light theme also lives in `src/desktop-main.ts` (Vuetify colors).
> Updated 2026-12-27 · ADR-0012, 0013, 0016

- Do not change colors or fonts: `src/AGENTS.md`. `consts/__tests__/visual_decisions.test.ts` fails if you do; never edit its values to make it pass.
- Dark: only `--ebk-dark-*` variables; rules in `dark-theme.scss` (`.v-theme--dark` computer, `:root.dark` phone).
- Motion: `desktop/base/_motion.scss`, `mobile/base/_motion.scss`. Lively look: `*/base/_genz.scss`.
