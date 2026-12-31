-- Module: investments. The maturity notice the owner already dismissed (issue #628):
-- "YYYY-MM-DD/30" or "YYYY-MM-DD/7", '' when none.

-- +goose Up
ALTER TABLE finance_investment_holdings ADD COLUMN maturity_seen VARCHAR(16) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE finance_investment_holdings DROP COLUMN maturity_seen;
