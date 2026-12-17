-- +goose Up
CREATE TABLE organizations (
  id            uuid PRIMARY KEY,
  slug          text NOT NULL UNIQUE,
  name          text NOT NULL,
  description   text NOT NULL DEFAULT '',
  logo_media_id text NOT NULL DEFAULT '',
  created_by    text NOT NULL,
  created_at    timestamptz NOT NULL DEFAULT now()
);

-- email/name are copied from user-svc when the member is added, so listing
-- members needs no cross-service call per row.
CREATE TABLE members (
  organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
  user_id         text NOT NULL,
  role            text NOT NULL CHECK (role IN ('owner', 'staff_checkin', 'finance')),
  email           text NOT NULL,
  name            text NOT NULL DEFAULT '',
  added_at        timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (organization_id, user_id)
);
CREATE INDEX members_user_idx ON members (user_id);

CREATE TABLE kyc (
  organization_id   uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
  legal_name        text NOT NULL,
  document_media_id text NOT NULL,
  status            text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
  note              text NOT NULL DEFAULT '',
  submitted_at      timestamptz NOT NULL DEFAULT now(),
  reviewed_by       text,
  reviewed_at       timestamptz
);

-- The account number is sealed with PAYOUT_ENCRYPTION_KEY; only last4 is plain.
CREATE TABLE payout_accounts (
  organization_id  uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
  bank_code        text NOT NULL,
  account_holder   text NOT NULL,
  account_sealed   bytea NOT NULL,
  account_last4    text NOT NULL,
  updated_by       text NOT NULL,
  updated_at       timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_log (
  id              bigserial PRIMARY KEY,
  at              timestamptz NOT NULL DEFAULT now(),
  organization_id uuid NOT NULL,
  actor           text NOT NULL,
  action          text NOT NULL,
  detail          jsonb NOT NULL DEFAULT '{}'
);

-- +goose Down
DROP TABLE audit_log;
DROP TABLE payout_accounts;
DROP TABLE kyc;
DROP TABLE members;
DROP TABLE organizations;
