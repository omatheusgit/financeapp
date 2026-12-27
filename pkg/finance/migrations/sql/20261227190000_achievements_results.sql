-- Module: achievements. Results that cannot be rebuilt later (issue #470): whether a closed month
-- stayed within the limits and had its bills paid on time, and the reserve marks reached.
-- mark is 0 for month results; met is always true for reserve marks.

-- +goose Up
CREATE TABLE finance_achievement_result (
    uid               BIGINT      NOT NULL,
    kind              VARCHAR(16) NOT NULL,
    reference_year    INTEGER     NOT NULL,
    reference_month   INTEGER     NOT NULL,
    mark              INTEGER     NOT NULL DEFAULT 0,
    met               BOOLEAN     NOT NULL DEFAULT FALSE,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (uid, kind, reference_year, reference_month, mark)
);

-- +goose Down
DROP TABLE finance_achievement_result;
