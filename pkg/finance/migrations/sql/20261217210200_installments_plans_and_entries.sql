-- Module: installments. A purchase split in N parts ("geladeira, 3.599,00 em 18x, 10 já pagas")
-- and one entry per installment created as a base transaction.
-- Columns match the prototype from issue #11; down_payment_amount and goal_id are new.

-- +goose Up
CREATE TABLE finance_installment_plan (
    plan_id             BIGINT       NOT NULL PRIMARY KEY,
    uid                 BIGINT       NOT NULL,
    deleted             BOOLEAN      NOT NULL DEFAULT FALSE,
    description         VARCHAR(255) NOT NULL DEFAULT '',
    total_amount        BIGINT       NOT NULL,
    count               INTEGER      NOT NULL,
    already_paid        INTEGER      NOT NULL DEFAULT 0,
    down_payment_amount BIGINT       NOT NULL DEFAULT 0,
    account_id          BIGINT       NOT NULL,
    category_id         BIGINT       NOT NULL,
    goal_id             BIGINT       NOT NULL DEFAULT 0,
    goal_name           VARCHAR(255) NOT NULL DEFAULT '',
    next_due_year       INTEGER      NOT NULL,
    next_due_month      INTEGER      NOT NULL,
    due_day             INTEGER      NOT NULL,
    timezone_utc_offset SMALLINT     NOT NULL DEFAULT 0,
    created_unix_time   BIGINT       NOT NULL DEFAULT 0,
    updated_unix_time   BIGINT       NOT NULL DEFAULT 0,
    CHECK (total_amount > 0),
    CHECK (count >= 1),
    CHECK (already_paid BETWEEN 0 AND count),
    CHECK (down_payment_amount >= 0),
    CHECK (next_due_month BETWEEN 1 AND 12),
    CHECK (due_day BETWEEN 1 AND 31)
);

CREATE INDEX idx_finance_installment_plan_uid_deleted ON finance_installment_plan (uid, deleted);

CREATE TABLE finance_installment_entry (
    entry_id          BIGINT  NOT NULL PRIMARY KEY,
    uid               BIGINT  NOT NULL,
    plan_id           BIGINT  NOT NULL,
    number            INTEGER NOT NULL,
    amount            BIGINT  NOT NULL,
    due_unix_time     BIGINT  NOT NULL,
    transaction_id    BIGINT  NOT NULL DEFAULT 0,
    created_unix_time BIGINT  NOT NULL DEFAULT 0,
    CHECK (number >= 1),
    CHECK (amount > 0)
);

-- Makes generation idempotent: installment N of a plan exists at most once.
CREATE UNIQUE INDEX uqe_finance_installment_entry_plan_number ON finance_installment_entry (plan_id, number);
CREATE INDEX idx_finance_installment_entry_uid ON finance_installment_entry (uid);

-- +goose Down
DROP TABLE finance_installment_entry;
DROP TABLE finance_installment_plan;
