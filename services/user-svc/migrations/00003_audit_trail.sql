-- +goose Up
-- Central audit trail for the admin page, filled from audit.events
-- (spec §3, §10). id is the fact's own id, so a redelivered record is a
-- no-op; seq gives a stable keyset order for paging.
CREATE TABLE audit_trail (
  seq         bigserial PRIMARY KEY,
  id          uuid NOT NULL UNIQUE,
  service     text NOT NULL,
  actor_id    text NOT NULL,
  action      text NOT NULL,
  target_type text NOT NULL,
  target_id   text NOT NULL,
  detail      jsonb NOT NULL,
  at          timestamptz NOT NULL
);
CREATE INDEX audit_trail_target_idx ON audit_trail (target_id, seq);

-- +goose Down
DROP TABLE audit_trail;
