-- +goose Up
-- War mode: a draw (gacha) instead of first come, first served.
ALTER TABLE events ADD COLUMN lottery boolean NOT NULL DEFAULT false;
-- Multi-day events: 0 = the tier works on every day, N = only on day N.
ALTER TABLE tiers ADD COLUMN day integer NOT NULL DEFAULT 0 CHECK (day BETWEEN 0 AND 30);

-- Bookmarks. email and name are copied at save time so reminders need no
-- user lookup (and the mail goes to the address the user had then).
CREATE TABLE saved_events (
  user_id    text NOT NULL,
  event_id   uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
  email      text NOT NULL,
  name       text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, event_id)
);
CREATE INDEX saved_events_event_idx ON saved_events (event_id);

-- One row per reminder sent: the primary key stops a second one.
CREATE TABLE reminders_sent (
  event_id uuid NOT NULL,
  user_id  text NOT NULL,
  kind     text NOT NULL,
  sent_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (event_id, user_id, kind)
);

-- +goose Down
DROP TABLE reminders_sent;
DROP TABLE saved_events;
ALTER TABLE tiers DROP COLUMN day;
ALTER TABLE events DROP COLUMN lottery;
