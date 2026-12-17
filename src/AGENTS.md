# src (frontend)

> **Updated:** 2026-12-17 · **Decisions in force:** ADR-0001, ADR-0002
> **Summary:** Vue 3 frontend from ezBookkeeping. Path B: keep the core, replace name, texts and look in stages. pt-BR wording follows the glossary in `scripts/i18n/`.

Vue 3 + TypeScript frontend from ezBookkeeping. Read the root `AGENTS.md` first.

- User interface text is Portuguese (pt-BR). Add strings to `src/locales`, never hard-code them in components.
- New screens live next to upstream screens in `src/views/mobile` and `src/views/desktop`, in a `finance/` subfolder when possible.
- Mobile first: every new screen works on an iPhone-sized viewport.
- Run `npm run lint` and `npm test` before opening a PR.
