-- +goose Up
ALTER TABLE orders ADD COLUMN tier_day integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE orders DROP COLUMN tier_day;
