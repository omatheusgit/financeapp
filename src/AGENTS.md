# src (frontend)

Vue 3 + TypeScript frontend from ezBookkeeping. Read the root `AGENTS.md` first.

- User interface text is Portuguese (pt-BR). Add strings to `src/locales`, never hard-code them in components.
- New screens live next to upstream screens in `src/views/mobile` and `src/views/desktop`, in a `finance/` subfolder when possible.
- Mobile first: every new screen works on an iPhone-sized viewport.
- Run `npm run lint` and `npm test` before opening a PR.
