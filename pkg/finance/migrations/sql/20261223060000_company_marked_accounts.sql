-- Module: company. Accounts the user marked as belonging to their company.

-- +goose Up
CREATE TABLE finance_company_account (
    uid               BIGINT NOT NULL,
    account_id        BIGINT NOT NULL,
    created_unix_time BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (uid, account_id)
);

-- +goose Down
DROP TABLE finance_company_account;
