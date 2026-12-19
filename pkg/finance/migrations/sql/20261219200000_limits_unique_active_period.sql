-- Module: limits. At most one active limit per category and starting month (issue #61).
-- Service.Save already updates the row of the same month, but two concurrent or retried
-- requests could both insert. Soft-deleted rows stay out of the index, so history is kept.
-- Partial indexes work on PostgreSQL and SQLite (3.8+).

-- +goose Up
CREATE UNIQUE INDEX uqe_finance_category_limit_active_period
    ON finance_category_limit (uid, category_id, valid_from_year, valid_from_month)
    WHERE deleted = FALSE;

-- +goose Down
DROP INDEX uqe_finance_category_limit_active_period;
