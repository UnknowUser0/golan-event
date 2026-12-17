-- +goose Up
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

-- +goose Down
DROP TABLE tickets;
