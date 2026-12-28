# src/views

> Screens: `desktop/` (computer), `mobile/` (phone), `base/` (shared logic; `base/finance/save/` holds the "Guardar" forms and list of both apps). Skip for shared components.
> Screen rules are in the folder of each platform. Forbidden visual changes: `src/AGENTS.md`.
> Updated 2026-12-28 · ADR-0015, 0022

- **Mandatory:** a new screen or function ships its "i" explanation and a guided tour step, in the same PR or in one with its own issue. How: `docs/domain/screen-help.md`.
- A look or behavior asked for "the app" applies to every screen and both platforms, not only Início; list the screens in the issue and open the PRs.
- Changing one detail changes only that detail: keep motion, assistant space, colors, order and every function.
- One PR per screen and platform. A new screen or a redesign goes through PO, UX and UI before code.
- Before a visual change read that screen in `docs/design/ux-vida.md` (section 2).
- Everything is in place within 400 ms; going back does not replay the entrance; reduced motion stops all of it.
- A changed flow updates `e2e/`.
