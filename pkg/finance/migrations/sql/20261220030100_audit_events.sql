-- Module: audit. Append-only trail of financial changes (issue #177): who (uid), what (entity_type,
-- entity_id, action, changes), when (created_unix_time) and which request (request_id, client_ip).
-- Rows are only inserted. The package pkg/finance/audit has no update or delete function, and a test
-- fails if one is added. Database triggers are not used: PostgreSQL needs a trigger function and SQLite
-- a different body, and one file must serve both (ADR-0003).
-- event_id is a BIGINT generated in Go, like the primary keys of the other finance tables.
-- changes is compact JSON: new values on create, old and new of changed fields on update, a short
-- snapshot on delete. It never holds passwords, tokens, comments or pictures.

-- +goose Up
CREATE TABLE finance_audit_event (
    event_id          BIGINT      NOT NULL PRIMARY KEY,
    uid               BIGINT      NOT NULL,
    request_id        VARCHAR(64) NOT NULL DEFAULT '',
    client_ip         VARCHAR(64) NOT NULL DEFAULT '',
    entity_type       VARCHAR(32) NOT NULL,
    entity_id         VARCHAR(64) NOT NULL,
    action            VARCHAR(16) NOT NULL,
    changes           TEXT,
    created_unix_time BIGINT      NOT NULL
);

-- Newest first for one user, and the history of one entity of one user.
CREATE INDEX idx_finance_audit_event_uid_time ON finance_audit_event (uid, created_unix_time);
CREATE INDEX idx_finance_audit_event_entity ON finance_audit_event (uid, entity_type, entity_id);

-- +goose Down
DROP TABLE finance_audit_event;
