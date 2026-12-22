-- Module: categoryrepair. Records one-time data repairs that already ran, so they never run twice.

-- +goose Up
CREATE TABLE finance_data_repair (
    name VARCHAR(64) NOT NULL PRIMARY KEY,
    applied_unix_time BIGINT NOT NULL
);

-- +goose Down
DROP TABLE finance_data_repair;
