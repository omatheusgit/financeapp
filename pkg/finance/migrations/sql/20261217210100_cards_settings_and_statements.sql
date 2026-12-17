-- Module: cards. Closing and due day of each credit card, and one statement (fatura) per card per month.
-- A purchase is the expense; paying the statement is a transfer and is linked here, never counted again.

-- +goose Up
CREATE TABLE finance_card_settings (
    account_id        BIGINT   NOT NULL PRIMARY KEY,
    uid               BIGINT   NOT NULL,
    closing_day       SMALLINT NOT NULL,
    due_day           SMALLINT NOT NULL,
    created_unix_time BIGINT   NOT NULL DEFAULT 0,
    updated_unix_time BIGINT   NOT NULL DEFAULT 0,
    CHECK (closing_day BETWEEN 1 AND 31),
    CHECK (due_day BETWEEN 1 AND 31)
);

CREATE INDEX idx_finance_card_settings_uid ON finance_card_settings (uid);

CREATE TABLE finance_card_statement (
    statement_id           BIGINT      NOT NULL PRIMARY KEY,
    uid                    BIGINT      NOT NULL,
    account_id             BIGINT      NOT NULL,
    reference_year         SMALLINT    NOT NULL,
    reference_month        SMALLINT    NOT NULL,
    closing_unix_time      BIGINT      NOT NULL,
    due_unix_time          BIGINT      NOT NULL,
    status                 VARCHAR(16) NOT NULL DEFAULT 'open',
    closed_amount          BIGINT      NOT NULL DEFAULT 0, -- negative when refunds exceed purchases (credit)
    paid_amount            BIGINT      NOT NULL DEFAULT 0,
    paid_unix_time         BIGINT      NOT NULL DEFAULT 0,
    payment_transaction_id BIGINT      NOT NULL DEFAULT 0,
    created_unix_time      BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time      BIGINT      NOT NULL DEFAULT 0,
    CHECK (reference_month BETWEEN 1 AND 12),
    CHECK (paid_amount >= 0)
);

CREATE UNIQUE INDEX uqe_finance_card_statement_account_period ON finance_card_statement (account_id, reference_year, reference_month);
CREATE INDEX idx_finance_card_statement_uid_due ON finance_card_statement (uid, due_unix_time);

-- +goose Down
DROP TABLE finance_card_statement;
DROP TABLE finance_card_settings;
