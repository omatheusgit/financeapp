# Changelog

All notable changes to this project are listed here. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Transactions: the new-transaction dialog (desktop and mobile) has an optional "É de uma meta?" select. After a successful save the transaction is linked to the goal with the transaction amount (2026-12-20). A failed link keeps the transaction and shows a toast.
- Goals: money is stored in a goal by account (no transaction needed); withdrawals go to an account or a posted transaction. An installment purchase can belong to a goal and each posted installment adds to it (ADR-0007).
- Repository bootstrapped from ezBookkeeping v2.2.0.
- Agent rules, project documentation, ADRs and runbooks.
