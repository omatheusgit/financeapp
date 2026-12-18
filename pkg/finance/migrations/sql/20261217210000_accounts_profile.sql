-- Module: accounts. Bank or brand of each base account and whether it is personal or business.
-- One row per base account (account.account_id); rows are optional.

-- +goose Up
CREATE TABLE finance_account_profile (
    account_id        BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    institution_code  VARCHAR(32) NOT NULL DEFAULT '',
    owner_scope       VARCHAR(16) NOT NULL DEFAULT 'personal',
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_account_profile_uid ON finance_account_profile (uid);

-- +goose Down
DROP TABLE finance_account_profile;
