-- Module: investments. Quotas bought or sold of a FII or ETF and the average cost a sale took out
-- (issue #664, ADR-0046).

-- +goose Up
ALTER TABLE finance_investment_events ADD COLUMN quantity_micro BIGINT NOT NULL DEFAULT 0;
ALTER TABLE finance_investment_events ADD COLUMN priced BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE finance_investment_events ADD COLUMN cost_amount BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE finance_investment_events DROP COLUMN quantity_micro;
ALTER TABLE finance_investment_events DROP COLUMN priced;
ALTER TABLE finance_investment_events DROP COLUMN cost_amount;
