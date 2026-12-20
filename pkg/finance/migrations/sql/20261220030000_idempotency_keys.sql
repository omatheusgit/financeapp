-- Module: idempotency. Durable idempotency keys (issue #175). The client sends one key per entry
-- (header Idempotency-Key); the server stores the key with the id of the resource it created, in the
-- same database transaction, so a replay days later returns the same resource instead of a second one.
-- scope names the endpoint family ("transaction", "installment_plan", ...); resource_id is the id as text.

-- +goose Up
CREATE TABLE finance_idempotency_key (
    uid               BIGINT      NOT NULL,
    scope             VARCHAR(32) NOT NULL,
    idem_key          VARCHAR(64) NOT NULL,
    resource_id       VARCHAR(64) NOT NULL,
    created_unix_time BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (uid, scope, idem_key)
);

CREATE INDEX idx_finance_idempotency_key_created ON finance_idempotency_key (created_unix_time);

-- +goose Down
DROP TABLE finance_idempotency_key;
