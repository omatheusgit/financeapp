-- Module: tour. One row per user who already answered the guided tour (issue #418).

-- +goose Up
CREATE TABLE finance_tour_state (
    uid               BIGINT      NOT NULL PRIMARY KEY,
    outcome           VARCHAR(16) NOT NULL,
    tour_version      INTEGER     NOT NULL,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE finance_tour_state;
