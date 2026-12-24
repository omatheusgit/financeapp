-- Module: forecast. What the user wants to put aside every month, taken from "quanto sobra".

-- +goose Up
CREATE TABLE finance_saving_target (
    uid               BIGINT NOT NULL,
    amount            BIGINT NOT NULL DEFAULT 0,
    updated_unix_time BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (uid)
);

-- +goose Down
DROP TABLE finance_saving_target;
