# pkg/finance/achievements

> Achievements: paid-off purchases, reached goals, streaks of closed months and the reserve.
> Skip unless you change what counts. All rules: `docs/domain/achievements.md`.
> Updated 2026-12-31 · ADR-0018, 0041

- Achievements exist only for finishing to pay, saving and keeping commitments. Nothing rewards spending, buying or logging volume.
- Paid-off purchases are a record and never enter `count`. No points, levels or locks.
- Rules in `rules.go` and `streaks.go` are pure (clock passed in), tested in table form; `Service.List` and `History` only gather through their interfaces.
- Month results are stored from the 11th of the following month and never rewritten; `saving` and `inBlack` are recomputed on read. Never create bill occurrences here.
- The reserve comes from `pkg/finance/reserve` (ADR-0041); never calculate it here.
- Other finance modules are read through their Go interfaces, never their tables.
- Each achievement is announced once: a new kind that can be announced gets a key in `seen.go`.
- A new or changed rule updates `docs/domain/achievements.md` in the same PR.
