-- +goose Up
-- 00001_init.sql
CREATE TABLE events (
  id              uuid PRIMARY KEY,
  organization_id uuid NOT NULL,
  slug            text NOT NULL UNIQUE,
  title           text NOT NULL,
  summary         text NOT NULL DEFAULT '',
  description     text NOT NULL DEFAULT '',
  category        text NOT NULL DEFAULT '',
  starts_at       timestamptz NOT NULL,
  ends_at         timestamptz NOT NULL CHECK (ends_at > starts_at),
  timezone        text NOT NULL DEFAULT 'Asia/Jakarta',
  venue           jsonb NOT NULL DEFAULT '{}',
  city            text NOT NULL DEFAULT '',   -- copied from venue for filtering
  cover_media_id  text NOT NULL DEFAULT '',
  waiting_room    boolean NOT NULL DEFAULT false,
  status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'cancelled')),
  published_at    timestamptz,
  created_by      text NOT NULL,
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX events_org_idx ON events (organization_id);
CREATE INDEX events_public_idx ON events (starts_at, id) WHERE status = 'published';

CREATE TABLE tiers (
  id                uuid PRIMARY KEY,
  event_id          uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
  name              text NOT NULL,
  description       text NOT NULL DEFAULT '',
  price_idr         bigint NOT NULL CHECK (price_idr >= 0),
  quota             integer NOT NULL CHECK (quota > 0),
  sale_starts_at    timestamptz NOT NULL,
  sale_ends_at      timestamptz NOT NULL CHECK (sale_ends_at > sale_starts_at),
  per_account_limit integer NOT NULL DEFAULT 0 CHECK (per_account_limit >= 0),
  sort_order        integer NOT NULL DEFAULT 0
);
CREATE INDEX tiers_event_idx ON tiers (event_id);

-- Rundown and speakers are always replaced whole, so jsonb keeps it to one row.
CREATE TABLE event_details (
  event_id uuid PRIMARY KEY REFERENCES events (id) ON DELETE CASCADE,
  rundown  jsonb NOT NULL DEFAULT '{}',
  speakers jsonb NOT NULL DEFAULT '{}'
);

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- 00002_moderation.sql
-- A super admin can hide a published event (moderation) and restore it.
ALTER TABLE events DROP CONSTRAINT events_status_check;
ALTER TABLE events ADD CONSTRAINT events_status_check CHECK (status IN ('draft', 'published', 'cancelled', 'hidden'));
ALTER TABLE events ADD COLUMN moderation_reason text NOT NULL DEFAULT '';
CREATE INDEX events_hidden_idx ON events (updated_at DESC) WHERE status = 'hidden';

-- 00003_war_days_saved.sql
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

DROP INDEX events_hidden_idx;
UPDATE events SET status = 'published' WHERE status = 'hidden';
ALTER TABLE events DROP COLUMN moderation_reason;
ALTER TABLE events DROP CONSTRAINT events_status_check;
ALTER TABLE events ADD CONSTRAINT events_status_check CHECK (status IN ('draft', 'published', 'cancelled'));

DROP TABLE outbox;
DROP TABLE event_details;
DROP TABLE tiers;
DROP TABLE events;
