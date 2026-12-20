-- Module: savings. Value checks of a savings box (issue #89): the owner types the value the bank
-- shows, the app compares it with the recorded balance and the expected value, and the owner
-- confirms what the difference was. transaction_id is the base transaction created for it
-- (income for a yield, transfer for a deposit or withdrawal; 0 when nothing changed).

-- +goose Up
CREATE TABLE finance_savings_check (
    check_id          BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    account_id        BIGINT      NOT NULL,
    checked_unix_time BIGINT      NOT NULL DEFAULT 0,
    typed_value       BIGINT      NOT NULL DEFAULT 0,
    recorded_balance  BIGINT      NOT NULL DEFAULT 0,
    expected_value    BIGINT      NOT NULL DEFAULT 0,
    kind              VARCHAR(16) NOT NULL DEFAULT 'none',
    amount            BIGINT      NOT NULL DEFAULT 0,
    transaction_id    BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_savings_check_uid_account ON finance_savings_check (uid, account_id, checked_unix_time);

-- +goose Down
DROP TABLE finance_savings_check;
