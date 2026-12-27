# src (frontend)

> **Updated:** 2026-12-27 · **Decisions in force:** ADR-0001, ADR-0002
> **Summary:** Vue 3 frontend from ezBookkeeping. Path B: keep the core, replace name, texts and look in stages. pt-BR wording follows the glossary in `scripts/i18n/`.

Vue 3 + TypeScript frontend from ezBookkeeping. Read the root `AGENTS.md` first.

- User interface text is Portuguese (pt-BR). Add strings to `src/locales`, never hard-code them in components.
- New screens live next to upstream screens in `src/views/mobile` and `src/views/desktop`, in a `finance/` subfolder when possible.
- Mobile first: every new screen works on an iPhone-sized viewport.
- Motion follows `docs/design/ux-vida.md` and reuses `src/styles/{mobile,desktop}/base/_motion.scss`; a screen never adds its own durations, curves or characters.
- Run `npm run lint` and `npm test` before opening a PR.
- Code imported from `src/views/base/` must live in `src/core`, `src/consts`, `src/models`, `src/stores` or directly in `src/lib/*.ts` (not a `src/lib` subfolder). `vite.config.ts` puts only those in the shared `common` chunk; anything else lands in a page chunk and the built app fails at start with "X is not a function".
- Assistants and celebrations only through the shared pieces in `docs/domain/lively-visual.md`: a screen never draws a character or decides what to celebrate.
