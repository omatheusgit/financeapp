-- Module: investments. What the owner bought (issues #622 and #623, ADR-0041): the details of a
-- base account of the investment category, and what was done with it through the module.

-- +goose Up
CREATE TABLE finance_investment_holdings (
    account_id        BIGINT      NOT NULL,
    uid               BIGINT      NOT NULL,
    holding_type      VARCHAR(16) NOT NULL,
    institution       VARCHAR(64) NOT NULL DEFAULT '',
    indexer           VARCHAR(16) NOT NULL DEFAULT 'none',
    rate_bp           INT         NOT NULL DEFAULT 0,
    maturity_date     VARCHAR(10) NOT NULL DEFAULT '',
    liquidity         VARCHAR(16) NOT NULL DEFAULT 'unknown',
    quantity_micro    BIGINT      NOT NULL DEFAULT 0,
    invested_known    BOOLEAN     NOT NULL DEFAULT TRUE,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (account_id)
);

CREATE INDEX idx_finance_investment_holding_uid ON finance_investment_holdings (uid);

CREATE TABLE finance_investment_events (
    event_id          BIGINT      NOT NULL,
    uid               BIGINT      NOT NULL,
    account_id        BIGINT      NOT NULL,
    kind              VARCHAR(16) NOT NULL,
    amount            BIGINT      NOT NULL DEFAULT 0,
    external          BOOLEAN     NOT NULL DEFAULT FALSE,
    transaction_id    BIGINT      NOT NULL DEFAULT 0,
    unix_time         BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (event_id)
);

CREATE INDEX idx_finance_investment_event_account ON finance_investment_events (uid, account_id);

-- +goose Down
DROP TABLE finance_investment_events;
DROP TABLE finance_investment_holdings;
