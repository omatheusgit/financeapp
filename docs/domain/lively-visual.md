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

## Opening and the pages without the menu

- `components/common/AppSplash.vue` is mounted once by `DesktopApp.vue` and `MobileApp.vue`. It is gone at 800 ms, a click or a key skips it, and it is not mounted with reduced motion or with animations off. It emits `leaving` when it starts to fade; the desktop app then plays the arrival of the screen again.
- On a desktop page without the menu, a card inside `.auth-card` rises once (`styles/desktop/base/_motion.scss`). Only the log in and unlock pages show the five, standing still.

## Celebrating

Call one of these after the server confirmed something new. They return at once; `true` means the screen must not show its own "saved" message.

- `announceTransactionSaved({ transaction, queued, goalId, onAddAnother })`
- `announceBillPaid({ kind, wasOverdue, statementPaidUnixTime })`; the last one lets a purchase just paid off replace the celebration (`achievements.md`)
- `announceReviewDone()`, when the review queue is emptied
- `announceGoalSaved({ completed })`, for money put in a goal or savings box without an entry

What is celebrated is decided in `lib/announce_rules.ts`, never by the screen.
