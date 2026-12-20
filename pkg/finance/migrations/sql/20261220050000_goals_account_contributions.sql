-- finance:allow-destructive ADR-0007
-- Module: goals. A contribution can point to an account (where the money is) instead of a transaction.
-- account_id is the account that holds the money; transaction_id stays 0 for an account-only contribution.
-- The unique key on (uid, transaction_id) now ignores transaction_id = 0, so many account-only
-- contributions can exist while a real transaction still counts toward one goal.
-- Partial indexes work on PostgreSQL and SQLite (3.8+).

-- +goose Up
ALTER TABLE finance_goal_contribution ADD COLUMN account_id BIGINT NOT NULL DEFAULT 0;

DROP INDEX uqe_finance_goal_contribution_transaction;

CREATE UNIQUE INDEX uqe_finance_goal_contribution_transaction
    ON finance_goal_contribution (uid, transaction_id)
    WHERE transaction_id > 0;

-- +goose Down
DELETE FROM finance_goal_contribution WHERE transaction_id = 0;

DROP INDEX uqe_finance_goal_contribution_transaction;

CREATE UNIQUE INDEX uqe_finance_goal_contribution_transaction ON finance_goal_contribution (uid, transaction_id);

ALTER TABLE finance_goal_contribution DROP COLUMN account_id;
