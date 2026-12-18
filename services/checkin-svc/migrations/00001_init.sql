-- +goose Up
-- 00001_init.sql
-- The gate's own copy of each ticket, fed by ticket.events, so scanning
-- never waits on ticket-svc. version keeps only the newest copy.
CREATE TABLE gate_tickets (
  ticket_id       uuid PRIMARY KEY,
  event_id        uuid NOT NULL,
  organization_id uuid NOT NULL,
  tier_name       text NOT NULL,
  holder_name     text NOT NULL,
  code            text NOT NULL,
  status          text NOT NULL CHECK (status IN ('valid', 'used', 'void', 'transfer_pending')),
  version         bigint NOT NULL
);
CREATE INDEX gate_tickets_event_idx ON gate_tickets (event_id);

-- One row per ticket that got in. The primary key is what makes a scan
-- atomic: two gates scanning one ticket at once, only one insert wins.
CREATE TABLE checkins (
  ticket_id     uuid PRIMARY KEY,
  event_id      uuid NOT NULL,
  checked_in_at timestamptz NOT NULL,
  device_id     text NOT NULL,
  staff_user_id text NOT NULL,
  offline       boolean NOT NULL
);
CREATE INDEX checkins_event_idx ON checkins (event_id);

-- Every scan, good or bad, for the dashboard and for disputes at the door.
-- ponytail: grows with every scan forever — partition by month or drop rows
-- older than a year once volume matters.
CREATE TABLE scans (
  id            bigserial PRIMARY KEY,
  event_id      uuid NOT NULL,
  ticket_id     uuid,
  result        text NOT NULL,
  device_id     text NOT NULL,
  staff_user_id text NOT NULL,
  offline       boolean NOT NULL,
  at            timestamptz NOT NULL
);
CREATE INDEX scans_event_idx ON scans (event_id, id DESC);

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- 00002_days.sql
-- Multi-day events: a ticket for every day gets in once per day.
ALTER TABLE gate_tickets ADD COLUMN tier_day integer NOT NULL DEFAULT 0;
ALTER TABLE checkins ADD COLUMN day integer NOT NULL DEFAULT 1;
ALTER TABLE checkins DROP CONSTRAINT checkins_pkey;
ALTER TABLE checkins ADD PRIMARY KEY (ticket_id, day);

-- +goose Down
ALTER TABLE checkins DROP CONSTRAINT checkins_pkey;
DELETE FROM checkins a USING checkins b WHERE a.ticket_id = b.ticket_id AND a.day > b.day;
ALTER TABLE checkins ADD PRIMARY KEY (ticket_id);
ALTER TABLE checkins DROP COLUMN day;
ALTER TABLE gate_tickets DROP COLUMN tier_day;

DROP TABLE outbox;
DROP TABLE scans;
DROP TABLE checkins;
DROP TABLE gate_tickets;
