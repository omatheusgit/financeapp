-- Module: loginevents. One row per successful login (issue #178): the client address and user agent
-- the session was opened from, whether it looked like a new device for that user, and whether the
-- owner already saw the notice. Upstream token_record is not changed; token_id points to it.

-- +goose Up
CREATE TABLE finance_login_event (
    event_id          VARCHAR(36)  NOT NULL PRIMARY KEY,
    uid               BIGINT       NOT NULL,
    token_id          BIGINT       NOT NULL DEFAULT 0,
    client_ip         VARCHAR(64)  NOT NULL DEFAULT '',
    user_agent        VARCHAR(255) NOT NULL DEFAULT '',
    is_new_device     BOOLEAN      NOT NULL DEFAULT FALSE,
    acknowledged      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_unix_time BIGINT       NOT NULL DEFAULT 0
);

CREATE INDEX idx_finance_login_event_uid_created ON finance_login_event (uid, created_unix_time);

-- +goose Down
DROP TABLE finance_login_event;
