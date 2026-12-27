# src

> Vue 3 + TypeScript frontend: Vuetify on the computer, Framework7 on the phone. Skip for backend work.
> Screens: `views/AGENTS.md`. Shared pieces: `components/AGENTS.md`. Logic: `lib/AGENTS.md`.
> Updated 2026-12-27 · ADR-0001, 0002

- `stores/` (Pinia state), `models/` (API shapes), `consts/`, `core/` (types), `router/`, `locales/`, `styles/`.
- User text is pt-BR: add keys to `locales/en.json` and `locales/pt_BR.json`, never hard-code it.
- Every screen works on the computer and on an iPhone-sized viewport.
- Dark colors come only from `consts/dark_palette.ts` (`--ebk-dark-*`); dark-only rules in `styles/dark-theme.scss`.
- Code imported from `views/base/` lives in `core`, `consts`, `models`, `stores` or `lib/*.ts` (not a `lib` subfolder), or the built app fails at start with "X is not a function".
- Motion follows `docs/design/ux-vida.md` and reuses `styles/{mobile,desktop}/base/_motion.scss`; a screen adds no durations, curves or characters of its own.
- Run `npm run lint` and `npm test`.
