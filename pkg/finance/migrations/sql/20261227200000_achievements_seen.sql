-- Module: achievements. What was already announced to the user (issue #472), so that each
-- achievement is announced once across devices. The key 'start' marks the first run, when
-- everything earned until then was recorded as seen.

-- +goose Up
CREATE TABLE finance_achievement_seen (
    uid               BIGINT      NOT NULL,
    achievement_key   VARCHAR(32) NOT NULL,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (uid, achievement_key)
);

-- +goose Down
DROP TABLE finance_achievement_seen;
