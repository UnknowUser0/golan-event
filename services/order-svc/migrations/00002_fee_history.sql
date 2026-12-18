-- +goose Up
-- The platform fee becomes a history: the fee in force is the newest row whose
-- effective_from has passed, so a change can be scheduled ahead of time.
CREATE TABLE platform_fee_history (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  bps            int NOT NULL CHECK (bps BETWEEN 0 AND 10000),
  flat_idr       bigint NOT NULL CHECK (flat_idr >= 0),
  effective_from timestamptz NOT NULL,
  created_by     text NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX platform_fee_history_effective_idx ON platform_fee_history (effective_from DESC, created_at DESC);
INSERT INTO platform_fee_history (bps, flat_idr, effective_from, created_by, created_at)
  SELECT bps, flat_idr, updated_at, updated_by, updated_at FROM platform_fee;
DROP TABLE platform_fee;

-- Reports read paid orders by day.
CREATE INDEX orders_paid_idx ON orders ((COALESCE(paid_at, created_at)));

-- +goose Down
DROP INDEX orders_paid_idx;
CREATE TABLE platform_fee (
  id         boolean PRIMARY KEY DEFAULT true CHECK (id),
  bps        int NOT NULL CHECK (bps BETWEEN 0 AND 10000),
  flat_idr   bigint NOT NULL CHECK (flat_idr >= 0),
  updated_by text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO platform_fee (bps, flat_idr, updated_by, updated_at)
  SELECT bps, flat_idr, created_by, created_at FROM platform_fee_history WHERE effective_from <= now() ORDER BY effective_from DESC, created_at DESC LIMIT 1;
DROP TABLE platform_fee_history;
