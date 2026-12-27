-- Module: savings. When the money of a savings box can leave: daily liquidity, a grace period per
-- deposit or a maturity date (issue #423). Existing boxes are "unknown": the app never assumes it.

-- +goose Up
ALTER TABLE finance_savings_box ADD COLUMN redeem_rule VARCHAR(16) NOT NULL DEFAULT 'unknown';
ALTER TABLE finance_savings_box ADD COLUMN grace_days INTEGER NOT NULL DEFAULT 0;
ALTER TABLE finance_savings_box ADD COLUMN maturity_date VARCHAR(10) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE finance_savings_box DROP COLUMN maturity_date;
ALTER TABLE finance_savings_box DROP COLUMN grace_days;
ALTER TABLE finance_savings_box DROP COLUMN redeem_rule;
