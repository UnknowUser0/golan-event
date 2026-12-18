-- +goose Up
ALTER TABLE organizations ADD COLUMN founded_on date;

-- +goose Down
ALTER TABLE organizations DROP COLUMN founded_on;
