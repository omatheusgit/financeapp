# pkg/finance/insights

> **Updated:** 2026-12-23 · **Decisions in force:** ADR-0001, ADR-0002
> **Summary:** "Dica do dia": mood and up to 3 tips about what the dashboard does not show. Simple rules, no AI, no text.

- `Compute(Input)` in `rules.go` is pure (clock in `Input.Now`); `Service.Daily` only gathers inputs through the `Goals`, `Limits`, `Transactions`, `Savings`, `Money` and `Repeated` interfaces. Test rules in table form.
- Output is `kind` + `severity` + `params`; the frontend translates (`insights.*` locale keys, `src/lib/finance/insights.ts`). Never add user-facing text here.
- Mood is decided on all tips before the cut to 3 and carries a `reason`: worried (money does not cover the month, late payment, goal overdue, 2+ limits over) > neutral (1 limit over or any warning) > great (a positive) > good; no data gives neutral. The computer strip shows `missing` (late repeated expense or days without entries) or `tip` (never limits or missing entries).
- A new rule: add a kind, a priority, a test, the locale keys in `en.json` and `pt_BR.json` and the kind in `src/models/finance_insights.ts`.
- `limit_over` needs spent strictly above the limit (same as `limits.ComputeLevel`); exactly 100% is `limit_near`. The widget opt-out flag is per platform (desktop and mobile layouts are saved apart).
