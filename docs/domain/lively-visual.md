# Assistants and celebration

> **Updated:** 2026-12-27 · **Decisions in force:** ADR-0002
> How a screen uses the shared pieces. Look and behaviour: `docs/design/direcao-visual.md` (section 0) and `ux-vida.md`.

| Piece | Where | Use |
|---|---|---|
| One assistant | `components/common/FinanceAssistant.vue` | `character`, `mood`, `size`, `loading`; `poke()` for the touch reaction |
| The five together | `components/common/FinanceCrew.vue` | splash, login, loading |
| Drawings and motion | `lib/assistant_art.ts`, `components/common/assistant_motion.css` | replace these two to change the characters |
| Loose assistant | `components/common/FinanceCompanion.vue` | already mounted by the apps; a new screen is added to `lib/companion.ts` |
| Celebration | `lib/announce_saved.ts` | see below |

Call one of these after the server confirmed something new. They return at once; `true` means the screen must not show its own "saved" message.

- `announceTransactionSaved({ transaction, queued, goalId, onAddAnother })`
- `announceBillPaid({ kind, wasOverdue })`
- `announceGoalSaved({ completed })`, for money put in a goal or savings box without an entry

What is celebrated is decided in `lib/announce_rules.ts`, never by the screen.
