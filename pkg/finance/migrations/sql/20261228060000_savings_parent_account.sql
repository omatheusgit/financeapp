-- Module: savings. The account the money of a savings box came out of and goes back to (ADR-0029).
-- Existing boxes keep 0: they have no parent and nothing about their balance changes.

-- +goose Up
ALTER TABLE finance_savings_box ADD COLUMN parent_account_id BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE finance_savings_box DROP COLUMN parent_account_id;
