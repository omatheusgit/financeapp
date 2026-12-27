# src/components

> Reusable pieces: `common/` (both platforms), `desktop/`, `mobile/`, `base/` (shared logic). Skip for whole screens.
> Assistants and celebration are `common/Finance*.vue`.
> Updated 2026-12-27 · ADR-0014, 0015

- Look for an existing component before adding one.
- How a screen uses the assistant and celebration: `docs/domain/lively-visual.md`.
- Assistants are decided (ADR-0014): same drawings, one at a time, loose, no box, never over a value or button.
- Humor and celebration follow `docs/design/assistente-regras.md`: no party with a late bill, a limit over or a negative month.
- Rules in `lib/companion.ts` and `lib/celebration*.ts`; respect `isEnableAnimate`.
- The "i" explanation is `ExplainTip` (`desktop/` and `mobile/`): every menu screen and home block has one (ADR-0019).
