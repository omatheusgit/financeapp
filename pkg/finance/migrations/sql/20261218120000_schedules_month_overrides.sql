-- Module: schedules. One-month changes to a base scheduled template (issue #77): skip a month of the
-- salary or change its amount; the month after comes back to the template.
-- finance_schedule_occurrence records each date a template reached, so the scheduled job is idempotent.
-- action and status are validated in Go ('skip' | 'amount', 'created' | 'skipped').

-- +goose Up
CREATE TABLE finance_schedule_override (
    override_id       BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    template_id       BIGINT      NOT NULL,
    reference_year    SMALLINT    NOT NULL,
    reference_month   SMALLINT    NOT NULL,
    action            VARCHAR(16) NOT NULL,
    amount            BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0,
    CHECK (reference_month BETWEEN 1 AND 12),
    CHECK (amount >= 0)
);

-- One override per template per month.
CREATE UNIQUE INDEX uqe_finance_schedule_override_period ON finance_schedule_override (template_id, reference_year, reference_month);
CREATE INDEX idx_finance_schedule_override_uid_period ON finance_schedule_override (uid, reference_year, reference_month);

CREATE TABLE finance_schedule_occurrence (
    occurrence_id     BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    template_id       BIGINT      NOT NULL,
    reference_year    SMALLINT    NOT NULL,
    reference_month   SMALLINT    NOT NULL,
    reference_day     SMALLINT    NOT NULL,
    status            VARCHAR(16) NOT NULL,
    amount            BIGINT      NOT NULL DEFAULT 0,
    transaction_id    BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    CHECK (reference_month BETWEEN 1 AND 12),
    CHECK (reference_day BETWEEN 1 AND 31)
);

-- One occurrence per template per local date, so running the job twice creates nothing new.
CREATE UNIQUE INDEX uqe_finance_schedule_occurrence_date ON finance_schedule_occurrence (template_id, reference_year, reference_month, reference_day);
CREATE INDEX idx_finance_schedule_occurrence_uid ON finance_schedule_occurrence (uid);

-- +goose Down
DROP TABLE finance_schedule_occurrence;
DROP TABLE finance_schedule_override;
