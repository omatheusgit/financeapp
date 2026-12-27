-- Module: goals (ADR-0023). A goal can own a whole savings box, and then shows the box value.
-- linked_amount and linked_unix_time are the value and the time of that link ("on track" starts there).
-- Existing goals stay as they are: the flag is off.

-- +goose Up
ALTER TABLE finance_goal ADD COLUMN whole_jar BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE finance_goal ADD COLUMN linked_amount BIGINT NOT NULL DEFAULT 0;
ALTER TABLE finance_goal ADD COLUMN linked_unix_time BIGINT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE finance_goal DROP COLUMN linked_unix_time;
ALTER TABLE finance_goal DROP COLUMN linked_amount;
ALTER TABLE finance_goal DROP COLUMN whole_jar;
