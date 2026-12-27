# pkg/finance/achievements

> Achievements: paid-off purchases and reached goals, computed on each read (no table).
> Skip unless you change what counts. All rules: `docs/domain/achievements.md`.
> Updated 2026-12-27 · ADR-0018

- Achievements exist only for finishing to pay, saving and keeping commitments. Nothing rewards spending, buying or logging volume.
- Paid-off purchases are a record and never enter `count`. No points, levels or locks.
- `Compute` in `rules.go` is pure (clock in `Input.Now`), tested in table form; `Service.List` only gathers through `Plans`, `Goals`, `Cards` and `Ledger`.
- Other finance modules are read through their Go interfaces, never their tables.
- A new or changed rule updates `docs/domain/achievements.md` in the same PR.
