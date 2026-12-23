-- Module: cards. A statement total informed by the user without the purchases. The part not
-- covered by detailed purchases is kept as one expense on the card (declared_transaction_id).

-- +goose Up
ALTER TABLE finance_card_statement ADD COLUMN declared_total BIGINT NOT NULL DEFAULT 0;
ALTER TABLE finance_card_statement ADD COLUMN declared_amount BIGINT NOT NULL DEFAULT 0;
ALTER TABLE finance_card_statement ADD COLUMN declared_transaction_id BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE finance_card_statement DROP COLUMN declared_transaction_id;
ALTER TABLE finance_card_statement DROP COLUMN declared_amount;
ALTER TABLE finance_card_statement DROP COLUMN declared_total;
