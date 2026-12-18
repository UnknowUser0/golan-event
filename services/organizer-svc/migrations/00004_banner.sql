-- +goose Up
ALTER TABLE organizations ADD COLUMN banner_media_id text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE organizations DROP COLUMN banner_media_id;
