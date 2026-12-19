-- Module: savings. Each savings box (caixinha, cofrinho) is a base account; this row adds how it yields.
-- MVP stores the settings only. Daily yield, IOF and income tax come after the MVP in new migrations.
-- yield_rate_bp is in basis points: 10000 = 100% of CDI (cdi_percent) or 100% a year (fixed_rate).

-- +goose Up
CREATE TABLE finance_savings_box (
    account_id        BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    yield_kind        VARCHAR(16) NOT NULL DEFAULT 'none',
    yield_rate_bp     INTEGER     NOT NULL DEFAULT 0,
    tax_kind          VARCHAR(16) NOT NULL DEFAULT 'ir_regressive',
    liquidity_days    INTEGER     NOT NULL DEFAULT 0,
    goal_id           BIGINT      NOT NULL DEFAULT 0,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0,
    CHECK (yield_rate_bp >= 0),
    CHECK (liquidity_days >= 0)
);

CREATE INDEX idx_finance_savings_box_uid ON finance_savings_box (uid);

-- +goose Down
DROP TABLE finance_savings_box;
