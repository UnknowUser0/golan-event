-- +goose Up
CREATE TABLE charges (
  order_id       uuid PRIMARY KEY,   -- also the Midtrans order_id
  amount         bigint NOT NULL CHECK (amount > 0 AND amount <= 10000000),
  status         text NOT NULL CHECK (status IN ('creating', 'pending', 'paid', 'expired', 'cancelled', 'refunded', 'failed')),
  transaction_id text NOT NULL DEFAULT '',
  qr_string      text NOT NULL DEFAULT '',
  qr_url         text NOT NULL DEFAULT '',
  expires_at     timestamptz NOT NULL,
  paid_at        timestamptz,
  refunded_at    timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX charges_updated_idx ON charges (updated_at);

-- Every notification, valid or not: evidence for disputes and for spotting
-- someone probing the webhook.
CREATE TABLE notifications (
  id                 bigserial PRIMARY KEY,
  order_id           text NOT NULL,
  transaction_status text NOT NULL,
  signature_ok       boolean NOT NULL,
  received_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE reconciliations (
  day        date PRIMARY KEY,           -- Asia/Jakarta business day
  checked    integer NOT NULL,
  mismatches integer NOT NULL,
  finished_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE outbox;
DROP TABLE reconciliations;
DROP TABLE notifications;
DROP TABLE charges;
