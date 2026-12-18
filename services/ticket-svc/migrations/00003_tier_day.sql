-- +goose Up
ALTER TABLE tickets ADD COLUMN tier_day integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE tickets DROP COLUMN tier_day;
