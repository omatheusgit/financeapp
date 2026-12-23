-- Module: trips. A trip has its own budget; its expenses are the ones carrying the trip's tag.

-- +goose Up
CREATE TABLE finance_trip (
    trip_id           BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    deleted           BOOLEAN     NOT NULL DEFAULT FALSE,
    name              VARCHAR(64) NOT NULL,
    start_date        VARCHAR(10) NOT NULL,
    end_date          VARCHAR(10) NOT NULL,
    budget            BIGINT      NOT NULL,
    tag_id            BIGINT      NOT NULL,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    updated_unix_time BIGINT      NOT NULL DEFAULT 0,
    deleted_unix_time BIGINT      NOT NULL DEFAULT 0,
    CHECK (budget > 0)
);

CREATE UNIQUE INDEX uidx_finance_trip_uid_tag ON finance_trip (uid, tag_id) WHERE deleted = FALSE;

-- +goose Down
DROP TABLE finance_trip;
