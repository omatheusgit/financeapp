# src/lib

> Frontend logic without markup: formatting, calls, rules. `finance/` and `finance_*.ts` are ours; most of the rest is upstream.
> Skip for layout or style changes.
> Updated 2026-12-27 · ADR-0002

- Rules live in pure functions with tests in `__tests__/`.
- API calls go through `services.ts`; money is an integer in centavos.
- Files imported by `views/base/` sit directly in `lib/`, not in a subfolder (see `src/AGENTS.md`).
