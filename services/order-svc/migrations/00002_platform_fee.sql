-- +goose Up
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

-- +goose Down
DROP TABLE platform_fee;
