-- Module: loans ("Fiado"). Money other people owe the user. Payments and extra interest are events;
-- the installment schedule is computed from them and never stored.

-- +goose Up
CREATE TABLE finance_loan (
    loan_id                BIGINT       NOT NULL PRIMARY KEY,
    uid                    BIGINT       NOT NULL,
    deleted                BOOLEAN      NOT NULL DEFAULT FALSE,
    person                 VARCHAR(64)  NOT NULL DEFAULT '',
    description            VARCHAR(200) NOT NULL DEFAULT '',
    kind                   VARCHAR(8)   NOT NULL,
    principal_amount       BIGINT       NOT NULL,
    interest_amount        BIGINT       NOT NULL DEFAULT 0,
    interest_mode          VARCHAR(8)   NOT NULL DEFAULT 'none',
    interest_rate_bp       INTEGER      NOT NULL DEFAULT 0,
    installment_count      INTEGER      NOT NULL DEFAULT 1,
    due_day                INTEGER      NOT NULL DEFAULT 0,
    first_due_year         INTEGER      NOT NULL DEFAULT 0,
    first_due_month        INTEGER      NOT NULL DEFAULT 0,
    source_transaction_id  BIGINT       NOT NULL DEFAULT 0,
    source_plan_id         BIGINT       NOT NULL DEFAULT 0,
    source_account_id      BIGINT       NOT NULL DEFAULT 0,
    status                 VARCHAR(16)  NOT NULL DEFAULT 'open',
    written_off_amount     BIGINT       NOT NULL DEFAULT 0,
    written_off_unix_time  BIGINT       NOT NULL DEFAULT 0,
    version                INTEGER      NOT NULL DEFAULT 0,
    created_unix_time      BIGINT       NOT NULL DEFAULT 0,
    updated_unix_time      BIGINT       NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_loan_uid_deleted ON finance_loan (uid, deleted);

-- An entry or an installment purchase belongs to at most one loan.
CREATE UNIQUE INDEX uqe_finance_loan_source_transaction ON finance_loan (uid, source_transaction_id) WHERE source_transaction_id > 0 AND deleted = FALSE;
CREATE UNIQUE INDEX uqe_finance_loan_source_plan ON finance_loan (uid, source_plan_id) WHERE source_plan_id > 0 AND deleted = FALSE;

CREATE TABLE finance_loan_event (
    event_id                 BIGINT     NOT NULL PRIMARY KEY,
    uid                      BIGINT     NOT NULL,
    loan_id                  BIGINT     NOT NULL,
    kind                     VARCHAR(8) NOT NULL,
    amount                   BIGINT     NOT NULL,
    principal_part           BIGINT     NOT NULL DEFAULT 0,
    interest_part            BIGINT     NOT NULL DEFAULT 0,
    account_id               BIGINT     NOT NULL DEFAULT 0,
    event_unix_time          BIGINT     NOT NULL,
    principal_transaction_id BIGINT     NOT NULL DEFAULT 0,
    interest_transaction_id  BIGINT     NOT NULL DEFAULT 0,
    created_unix_time        BIGINT     NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_loan_event_uid_loan ON finance_loan_event (uid, loan_id);

-- A part of an expense split off because someone else pays it back. The part is the tagged entry; the
-- transaction keeps the owner's share.
CREATE TABLE finance_loan_split (
    part_transaction_id BIGINT NOT NULL PRIMARY KEY,
    uid                 BIGINT NOT NULL,
    transaction_id      BIGINT NOT NULL,
    loan_id             BIGINT NOT NULL,
    created_unix_time   BIGINT NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_loan_split_uid_transaction ON finance_loan_split (uid, transaction_id);

-- +goose Down
DROP TABLE finance_loan_split;
DROP TABLE finance_loan_event;
DROP TABLE finance_loan;
