-- Module: cards. Marks a statement whose payment transfer was created by the module, so unmarking
-- the statement deletes that transfer only, and a second "mark paid" never creates another one
-- (the flag is claimed with a conditional update before the transfer is created).

-- +goose Up
ALTER TABLE finance_card_statement ADD COLUMN payment_transfer_created BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE finance_card_statement DROP COLUMN payment_transfer_created;
