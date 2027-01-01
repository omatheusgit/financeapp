-- +goose Up
-- How much a trade of quotas revalued the position before the money moved. NULL on the rows that
-- existed before: the amount cannot be rebuilt, so past values before such a trade are unknown.
ALTER TABLE finance_investment_events ADD COLUMN revalued_amount BIGINT NULL;

-- +goose Down
ALTER TABLE finance_investment_events DROP COLUMN revalued_amount;
