-- +goose Up
-- 00001_init.sql
CREATE TABLE tickets (
  id                uuid PRIMARY KEY,
  order_id          uuid NOT NULL,
  seq               integer NOT NULL CHECK (seq >= 1),
  event_id          uuid NOT NULL,
  tier_id           uuid NOT NULL,
  organization_id   uuid NOT NULL,
  event_title       text NOT NULL,
  tier_name         text NOT NULL,
  event_starts_at   timestamptz NOT NULL,
  event_ends_at     timestamptz NOT NULL,
  holder_user_id    text NOT NULL,
  holder_name       text NOT NULL,
  holder_email      text NOT NULL,
  status            text NOT NULL CHECK (status IN ('valid', 'used', 'void', 'transfer_pending')),
  -- Human-readable code printed under the QR; changes on transfer so the
  -- old holder's screenshot stops working.
  code              text NOT NULL UNIQUE,
  transfer_to_email text NOT NULL DEFAULT '',
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now(),
  UNIQUE (order_id, seq),
  CHECK ((status = 'transfer_pending') = (transfer_to_email <> ''))
);
CREATE INDEX tickets_holder_idx ON tickets (holder_user_id, event_starts_at);
CREATE INDEX tickets_transfer_idx ON tickets (transfer_to_email) WHERE status = 'transfer_pending';

-- 00002_events.sql
-- Phase 4: checkin-svc keeps a copy of each ticket for the gate, fed by
-- ticket.events. version orders the copies (the relay may reorder).
ALTER TABLE tickets ADD COLUMN version bigint NOT NULL DEFAULT 1;

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- No backfill: this ships before the first production sale, so every
-- ticket is issued with its event.

-- 00003_tier_day.sql
ALTER TABLE tickets ADD COLUMN tier_day integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE tickets DROP COLUMN tier_day;

DROP TABLE outbox;
ALTER TABLE tickets DROP COLUMN version;

DROP TABLE tickets;
