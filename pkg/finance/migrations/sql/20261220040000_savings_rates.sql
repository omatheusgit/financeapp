-- Module: savings. Official interest rates from the Central Bank SGS API (issue #90), fetched
-- once a day by a job. value_e8 is percent * 10^8 (CDI daily "0.055131" -> 5513100). Rates are
-- not user data: one row per series and date for the whole instance.

-- +goose Up
CREATE TABLE finance_rate (
    series            INTEGER     NOT NULL,
    rate_date         VARCHAR(10) NOT NULL,
    value_e8          BIGINT      NOT NULL DEFAULT 0,
    fetched_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (series, rate_date)
);

-- +goose Down
DROP TABLE finance_rate;
