-- Module: bills. Fixed monthly bills (aluguel, internet) with expected amount and the "Pago?" check per month.
-- template_id optionally points to a base scheduled transaction template.

-- +goose Up
CREATE TABLE finance_recurring_bill (
    bill_id           BIGINT       NOT NULL PRIMARY KEY,
    uid               BIGINT       NOT NULL,
    deleted           BOOLEAN      NOT NULL DEFAULT FALSE,
    name              VARCHAR(255) NOT NULL,
    account_id        BIGINT       NOT NULL DEFAULT 0,
    category_id       BIGINT       NOT NULL DEFAULT 0,
    template_id       BIGINT       NOT NULL DEFAULT 0,
    expected_amount   BIGINT       NOT NULL,
    due_day           SMALLINT     NOT NULL,
    start_year        SMALLINT     NOT NULL,
    start_month       SMALLINT     NOT NULL,
    end_year          SMALLINT     NOT NULL DEFAULT 0,
    end_month         SMALLINT     NOT NULL DEFAULT 0,
    active            BOOLEAN      NOT NULL DEFAULT TRUE,
    display_order     INTEGER      NOT NULL DEFAULT 0,
    created_unix_time BIGINT       NOT NULL DEFAULT 0,
    updated_unix_time BIGINT       NOT NULL DEFAULT 0,
    deleted_unix_time BIGINT       NOT NULL DEFAULT 0,
    CHECK (expected_amount >= 0),
    CHECK (due_day BETWEEN 1 AND 31),
    CHECK (start_month BETWEEN 1 AND 12),
    CHECK (end_month BETWEEN 0 AND 12)
);

CREATE INDEX idx_finance_recurring_bill_uid_deleted ON finance_recurring_bill (uid, deleted);

CREATE TABLE finance_recurring_bill_occurrence (
    occurrence_id     BIGINT   NOT NULL PRIMARY KEY,
    uid               BIGINT   NOT NULL,
    bill_id           BIGINT   NOT NULL,
    reference_year    SMALLINT NOT NULL,
    reference_month   SMALLINT NOT NULL,
    due_unix_time     BIGINT   NOT NULL,
    expected_amount   BIGINT   NOT NULL,
    paid              BOOLEAN  NOT NULL DEFAULT FALSE,
    paid_amount       BIGINT   NOT NULL DEFAULT 0,
    paid_unix_time    BIGINT   NOT NULL DEFAULT 0,
    transaction_id    BIGINT   NOT NULL DEFAULT 0,
    created_unix_time BIGINT   NOT NULL DEFAULT 0,
    updated_unix_time BIGINT   NOT NULL DEFAULT 0,
    CHECK (reference_month BETWEEN 1 AND 12),
    CHECK (expected_amount >= 0),
    CHECK (paid_amount >= 0)
);

-- One occurrence per bill per month, so the monthly job is idempotent.
CREATE UNIQUE INDEX uqe_finance_recurring_bill_occurrence_period ON finance_recurring_bill_occurrence (bill_id, reference_year, reference_month);
CREATE INDEX idx_finance_recurring_bill_occurrence_uid_period ON finance_recurring_bill_occurrence (uid, reference_year, reference_month);

-- +goose Down
DROP TABLE finance_recurring_bill_occurrence;
DROP TABLE finance_recurring_bill;
