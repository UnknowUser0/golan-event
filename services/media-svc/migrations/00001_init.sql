-- +goose Up
CREATE TABLE media (
  id           uuid PRIMARY KEY,
  owner_id     text NOT NULL,
  purpose      text NOT NULL CHECK (purpose IN ('public_image', 'private_document')),
  status       text NOT NULL CHECK (status IN ('pending_upload', 'scanning', 'ready', 'infected', 'rejected')),
  content_type text NOT NULL,
  size_bytes   bigint NOT NULL CHECK (size_bytes > 0),
  object_key   text NOT NULL,
  reason       text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  scanned_at   timestamptz
);
CREATE INDEX media_owner_idx ON media (owner_id, created_at);

-- +goose Down
DROP TABLE media;
