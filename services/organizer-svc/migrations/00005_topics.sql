-- +goose Up
-- Existing organizations get 'lainnya' so the owner is asked to pick real topics.
ALTER TABLE organizations ADD COLUMN topics text[] NOT NULL DEFAULT '{lainnya}';

-- +goose Down
ALTER TABLE organizations DROP COLUMN topics;
