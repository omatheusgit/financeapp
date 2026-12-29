# Base study: balances, users and security (issue #12)

Read from ezBookkeeping v2.2.0 (commit 056a1ea2) on 2026-12-17.

## Balances

- `account.balance` stores the balance as `int64` centavos. Each transaction applies a delta through `updateAccountBalance` (`pkg/services/transactions.go`).
- The insert of the transaction and the balance update run in the same database transaction: `CreateTransaction` calls `doCreateTransaction` inside `UserDataDB(uid).DoTransaction(...)`.
- Scheduled (recurring) transactions go through the same `CreateTransaction` path (`CreateScheduledTransactions`), so balances move the same way as a manual entry. The installment prototype (#18) uses this path too.
- Transfers create two rows (out and in) in the same database transaction. Paying a card bill is a transfer, so it does not count as an expense again.
- Statements recompute from transactions, so the stored balance and the recomputed balance are two sources of the same number. A check query belongs in the reference cases.

## Users and data ownership

- Every data table (`account`, `transaction`, categories, tags, templates) has `uid`, and every service query filters by it.
- The API takes `uid` from the token (`c.GetCurrentUid()`, 134 calls in `pkg/api`); no handler reads `uid` from the request body.
- There is no shared ledger: a row belongs to exactly one user.

## Joint account (Casal) estimate: high

Shared spaces with owner, editor and reader roles need the owner of the data to change from `uid` to a space id across almost all of `pkg/services` (`uid` appears 223 times in `transactions.go` and 94 in `accounts.go`). That is a change to the core, so by the plan's rule it is re-evaluated when it is scheduled, after the MVP. It does not block path A.

## Business entries (Simples Nacional) in the same login

The owner records his own company's entries in his personal login; there is no second user. Proposal, no code in the MVP:

| Need | How, with the base as is |
|---|---|
| Keep company money apart | Company accounts in their own account group (PJ checking, PJ card) |
| Classify company spending | Preset groups "Empresa" (accountant, payroll, suppliers, tools) and "Impostos da empresa" (DAS, INSS e FGTS, other taxes, licences); ADR-0033, `src/consts/finance_category.ts`) |
| Report personal vs company | "Empresa" section of the Reports page (12 months: revenue, DAS, other expenses, pro-labore; company account entries of any category count, transfers do not; `src/lib/finance_business.ts`), or statistics filtered by account or category |
| Pró-labore to personal | Transfer from the PJ account to the personal account |

After the MVP, a `business` module can add DAS, pró-labore and 12-month revenue on top of this tagging without a second user.

## Security found in the base

| Item | Finding | Action before real data |
|---|---|---|
| Password hashing | PBKDF2-SHA256, 10,000 iterations, 48-byte key, per-user salt (`utils.EncodePassword`) | Acceptable for a private network; note the iteration count is low by current guidance |
| Tokens | Encrypted textual token keyed by `secret_key` plus a per-session secret in `token_record` (legacy JWT still accepted), 30-day expiry by default | Set a random `EBK_SECURITY_SECRET_KEY` (done in `deploy/.env`); see `security-review.md` |
| Secret key | Defaults to `ezbookkeeping` when unset | Never run without `EBK_SECURITY_SECRET_KEY`; since #82 the server refuses weak keys in production |
| Login throttling | 5 failures per IP and per user per minute | Keep defaults |
| Two-factor | Available (`enable_two_factor = true`) | Optional in the MVP, mandatory before exposure |
| Registration | Open by default | Closed in `deploy/compose.yaml` |
