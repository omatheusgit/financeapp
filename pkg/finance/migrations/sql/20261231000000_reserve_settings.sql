-- Module: reserve. What the owner set for the emergency reserve (issue #621, ADR-0041): the
-- confirmed monthly cost (0 = not set, the average is used) and the two steps in months.

-- +goose Up
CREATE TABLE finance_reserve_settings (
    uid               BIGINT NOT NULL,
    monthly_cost      BIGINT NOT NULL DEFAULT 0,
    green_months      INT    NOT NULL DEFAULT 6,
    full_months       INT    NOT NULL DEFAULT 12,
    updated_unix_time BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (uid)
);

-- +goose Down
DROP TABLE finance_reserve_settings;
