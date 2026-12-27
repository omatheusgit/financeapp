# pkg/services

> Upstream ledger: transactions, accounts, users. Every balance passes through here. Skip unless the ledger changes.
> Finance rules live in `pkg/finance/`.
> Updated 2026-12-27 · ADR-0002, 0003

- Small edits only; never change how a balance is computed without an issue and a test.
- Hooks used by finance modules (scheduled transactions, account changes) must keep working.
- How balances work: `docs/domain/base-balances-and-users.md`.
