-- Module: limits. Monthly spending limit per expense category ("Mercado: R$ 500 por mês").
-- Changing a limit adds a row with a later valid_from; past months keep the limit they had.

-- +goose Up
CREATE TABLE finance_category_limit (
    limit_id          BIGINT   NOT NULL PRIMARY KEY,
    uid               BIGINT   NOT NULL,
    deleted           BOOLEAN  NOT NULL DEFAULT FALSE,
    category_id       BIGINT   NOT NULL,
    amount            BIGINT   NOT NULL,
    valid_from_year   SMALLINT NOT NULL,
    valid_from_month  SMALLINT NOT NULL,
    created_unix_time BIGINT   NOT NULL DEFAULT 0,
    updated_unix_time BIGINT   NOT NULL DEFAULT 0,
    deleted_unix_time BIGINT   NOT NULL DEFAULT 0,
    CHECK (amount > 0),
    CHECK (valid_from_month BETWEEN 1 AND 12)
);

CREATE INDEX idx_finance_category_limit_uid_category ON finance_category_limit (uid, category_id, deleted);

-- +goose Down
DROP TABLE finance_category_limit;
