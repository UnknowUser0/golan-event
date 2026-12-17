-- +goose Up
-- One row per tier. The CHECK is the last line of defence against
-- overselling: no code path can commit sold + held above capacity.
CREATE TABLE stock (
  tier_id  uuid PRIMARY KEY,
  event_id uuid NOT NULL,
  capacity integer NOT NULL CHECK (capacity >= 0),
  sold     integer NOT NULL DEFAULT 0 CHECK (sold >= 0),
  held     integer NOT NULL DEFAULT 0 CHECK (held >= 0),
  CHECK (sold + held <= capacity)
);

CREATE TABLE holds (
  order_id   uuid PRIMARY KEY,
  tier_id    uuid NOT NULL REFERENCES stock (tier_id),
  quantity   integer NOT NULL CHECK (quantity > 0),
  status     text NOT NULL CHECK (status IN ('held', 'confirmed', 'released')),
  expires_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX holds_expiry_idx ON holds (expires_at) WHERE status = 'held';
CREATE INDEX holds_recent_idx ON holds (updated_at);

-- +goose Down
DROP TABLE holds;
DROP TABLE stock;
