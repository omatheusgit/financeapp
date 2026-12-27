# src/components

> Reusable pieces: `common/` (both platforms), `desktop/`, `mobile/`, `base/` (shared logic). Skip for whole screens.
> Assistants and celebration are in `common/Finance*.vue`.
> Updated 2026-12-27 · ADR-0002

- Look for an existing component before adding one.
- Assistants and celebration follow `docs/design/ux-vida.md`: rules in `lib/companion.ts` and `lib/celebration*.ts`.
- They are decoration: never cover a value or a button, and respect the "animate" setting (`isEnableAnimate`).
