-- Module: investments. Dividends a holding paid or is expected to pay (issue #665). The holding
-- name is kept because a received one outlives its holding.

-- +goose Up
CREATE TABLE finance_investment_dividends (
    dividend_id       BIGINT      NOT NULL,
    uid               BIGINT      NOT NULL,
    account_id        BIGINT      NOT NULL,
    holding_name      VARCHAR(64) NOT NULL DEFAULT '',
    currency          VARCHAR(3)  NOT NULL,
    amount            BIGINT      NOT NULL,
    dividend_date     VARCHAR(10) NOT NULL,
    to_account_id     BIGINT      NOT NULL DEFAULT 0,
    status            VARCHAR(16) NOT NULL,
    transaction_id    BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (dividend_id)
);

CREATE INDEX idx_finance_investment_dividend_uid ON finance_investment_dividends (uid, account_id);

-- +goose Down
DROP TABLE finance_investment_dividends;
