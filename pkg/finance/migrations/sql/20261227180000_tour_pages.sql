-- Module: tour. Whether screens explain themselves on the first visit, and which ones did (#474).

-- +goose Up
ALTER TABLE finance_tour_state ADD COLUMN mode VARCHAR(8) NOT NULL DEFAULT 'off';
ALTER TABLE finance_tour_state ADD COLUMN seen_pages VARCHAR(1024) NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE finance_tour_state DROP COLUMN seen_pages;
ALTER TABLE finance_tour_state DROP COLUMN mode;
