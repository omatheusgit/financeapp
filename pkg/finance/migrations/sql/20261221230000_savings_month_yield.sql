-- Module: savings. Closed months of each savings box: what the box yielded in a month, split in
-- the part the owner confirmed in value checks and the part estimated with the stored CDI. One row
-- per box and month, written once by a daily job (re-running it changes nothing).

-- +goose Up
CREATE TABLE finance_savings_month (
    account_id       BIGINT      NOT NULL,
    month            VARCHAR(7)  NOT NULL,
    uid              BIGINT      NOT NULL,
    confirmed        BIGINT      NOT NULL DEFAULT 0,
    estimated        BIGINT      NOT NULL DEFAULT 0,
    zone             VARCHAR(40) NOT NULL DEFAULT '',
    closed_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (account_id, month)
);

CREATE INDEX idx_finance_savings_month_uid ON finance_savings_month (uid, month);

-- +goose Down
DROP TABLE finance_savings_month;
