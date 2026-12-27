# e2e

> Playwright tests of the built app, `desktop/` and `mobile/`. Skip unless a screen flow changes or a test fails.
> How to run: `docs/runbooks/e2e.md`.
> Updated 2026-12-27 · ADR-0010

- Page actions live in `<platform>/app.ts`; tests read like what the person does.
- Sign up a new user per test, with invented names and amounts.
- Check the effect on another screen (balance, limit, report). One worker only.
- Files end in `.e2e.ts`. Never skip or weaken a test to get CI green.
