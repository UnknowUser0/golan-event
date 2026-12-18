-- +goose Up
-- 00001_init.sql
CREATE TABLE promos (
  id              uuid PRIMARY KEY,
  event_id        uuid NOT NULL,
  organization_id uuid NOT NULL,
  code            text NOT NULL CHECK (code ~ '^[A-Z0-9_-]{3,32}$'),
  percent_bps     integer NOT NULL DEFAULT 0 CHECK (percent_bps BETWEEN 0 AND 10000),
  amount_off      bigint NOT NULL DEFAULT 0 CHECK (amount_off >= 0),
  max_uses        integer NOT NULL CHECK (max_uses > 0),
  used            integer NOT NULL DEFAULT 0 CHECK (used >= 0 AND used <= max_uses),
  starts_at       timestamptz NOT NULL,
  ends_at         timestamptz NOT NULL CHECK (ends_at > starts_at),
  created_by      text NOT NULL,
  created_at      timestamptz NOT NULL DEFAULT now(),
  CHECK ((percent_bps > 0) <> (amount_off > 0)),
  UNIQUE (event_id, code)
);

CREATE TABLE orders (
  id               uuid PRIMARY KEY,
  user_id          text NOT NULL,
  buyer_email      text NOT NULL,
  buyer_name       text NOT NULL,
  idempotency_key  text NOT NULL,
  event_id         uuid NOT NULL,
  organization_id  uuid NOT NULL,
  tier_id          uuid NOT NULL,
  event_title      text NOT NULL,
  tier_name        text NOT NULL,
  event_starts_at  timestamptz NOT NULL,
  event_ends_at    timestamptz NOT NULL,
  quantity         integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),
  unit_price       bigint NOT NULL CHECK (unit_price >= 0),
  discount         bigint NOT NULL CHECK (discount >= 0),
  total            bigint NOT NULL CHECK (total >= 0 AND total <= 10000000),
  platform_fee     bigint NOT NULL CHECK (platform_fee >= 0 AND platform_fee <= total),
  promo_id         uuid REFERENCES promos (id),
  promo_code       text NOT NULL DEFAULT '',
  status           text NOT NULL CHECK (status IN ('pending_payment', 'issued', 'expired', 'cancelled', 'refund_pending', 'refunded')),
  -- What the order still holds: released exactly once when it ends unpaid.
  holds_released   boolean NOT NULL DEFAULT false,
  qr_string        text NOT NULL DEFAULT '',
  qr_url           text NOT NULL DEFAULT '',
  expires_at       timestamptz NOT NULL,
  paid_at          timestamptz,
  refund_requested_at timestamptz,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, idempotency_key)
);
CREATE INDEX orders_user_idx ON orders (user_id, created_at DESC);
CREATE INDEX orders_event_idx ON orders (event_id, created_at DESC, id DESC);
CREATE INDEX orders_open_idx ON orders (expires_at) WHERE status = 'pending_payment';
CREATE INDEX orders_refund_idx ON orders (refund_requested_at) WHERE status = 'refund_pending';

-- Tickets per account per tier, counted while an order holds or owns them
-- (spec: per-account limit). The CHECK in the upsert keeps it atomic.
CREATE TABLE account_limits (
  user_id text NOT NULL,
  tier_id uuid NOT NULL,
  held    integer NOT NULL CHECK (held >= 0),
  PRIMARY KEY (user_id, tier_id)
);

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- 00002_platform_fee.sql
-- The platform fee moves from env to a row the super admin edits without a
-- deploy (spec §6, §10). Seeded with the value .env.example used to ship;
-- confirm it in the admin dashboard before going live.
CREATE TABLE platform_fee (
  id         boolean PRIMARY KEY DEFAULT true CHECK (id), -- exactly one row
  bps        int NOT NULL CHECK (bps BETWEEN 0 AND 10000),
  flat_idr   bigint NOT NULL CHECK (flat_idr >= 0),
  updated_by text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO platform_fee (bps, flat_idr, updated_by) VALUES (500, 0, 'migration') ON CONFLICT DO NOTHING;

-- 00003_tier_day.sql
ALTER TABLE orders ADD COLUMN tier_day integer NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE orders DROP COLUMN tier_day;

DROP TABLE platform_fee;

DROP TABLE outbox;
DROP TABLE account_limits;
DROP TABLE orders;
DROP TABLE promos;
