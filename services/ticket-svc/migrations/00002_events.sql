-- +goose Up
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

-- +goose Down
DROP TABLE outbox;
ALTER TABLE tickets DROP COLUMN version;
