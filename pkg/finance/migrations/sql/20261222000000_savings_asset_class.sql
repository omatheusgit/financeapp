-- Module: savings. Asset class of a savings box (reserve, fixed income, variable income), the
-- grouping the spreadsheet "Investimento" tab uses. Existing boxes become "reserve".

-- +goose Up
ALTER TABLE finance_savings_box ADD COLUMN asset_class VARCHAR(16) NOT NULL DEFAULT 'reserve';

-- +goose Down
ALTER TABLE finance_savings_box DROP COLUMN asset_class;
