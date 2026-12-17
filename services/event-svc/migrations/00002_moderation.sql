-- +goose Up
-- A super admin can hide a published event (moderation) and restore it.
ALTER TABLE events DROP CONSTRAINT events_status_check;
ALTER TABLE events ADD CONSTRAINT events_status_check CHECK (status IN ('draft', 'published', 'cancelled', 'hidden'));
ALTER TABLE events ADD COLUMN moderation_reason text NOT NULL DEFAULT '';
CREATE INDEX events_hidden_idx ON events (updated_at DESC) WHERE status = 'hidden';

-- +goose Down
DROP INDEX events_hidden_idx;
UPDATE events SET status = 'published' WHERE status = 'hidden';
ALTER TABLE events DROP COLUMN moderation_reason;
ALTER TABLE events DROP CONSTRAINT events_status_check;
ALTER TABLE events ADD CONSTRAINT events_status_check CHECK (status IN ('draft', 'published', 'cancelled'));
