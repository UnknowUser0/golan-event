-- +goose Up
-- 00001_init.sql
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

-- 00002_outbox.sql
-- Audit facts leave through the outbox in the same transaction as the
-- action (pkg/audit), so an action is never left unaudited.
CREATE TABLE outbox (
  id         bigserial PRIMARY KEY,
  topic      text NOT NULL,
  key        text NOT NULL,
  type       text NOT NULL,
  payload    bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- 00003_profile.sql
-- Who the organization is and where; checked by an admin together with the KYC document.
ALTER TABLE organizations
  ADD COLUMN org_type      text NOT NULL DEFAULT 'other' CHECK (org_type IN ('individual', 'community', 'foundation', 'cv', 'pt', 'other')),
  ADD COLUMN country       text NOT NULL DEFAULT '',
  ADD COLUMN city          text NOT NULL DEFAULT '',
  ADD COLUMN address       text NOT NULL DEFAULT '',
  ADD COLUMN postal_code   text NOT NULL DEFAULT '',
  ADD COLUMN contact_email text NOT NULL DEFAULT '',
  ADD COLUMN contact_phone text NOT NULL DEFAULT '',
  ADD COLUMN pic_name      text NOT NULL DEFAULT '';

-- 00004_banner.sql
ALTER TABLE organizations ADD COLUMN banner_media_id text NOT NULL DEFAULT '';

-- 00005_topics.sql
-- Existing organizations get 'lainnya' so the owner is asked to pick real topics.
ALTER TABLE organizations ADD COLUMN topics text[] NOT NULL DEFAULT '{lainnya}';

-- 00006_partners.sql
CREATE TABLE partners (
    id            uuid PRIMARY KEY,
    name          text NOT NULL,
    logo_media_id text NOT NULL,
    website_url   text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE partners;

ALTER TABLE organizations DROP COLUMN topics;

ALTER TABLE organizations DROP COLUMN banner_media_id;

ALTER TABLE organizations DROP COLUMN pic_name, DROP COLUMN contact_phone, DROP COLUMN contact_email,
  DROP COLUMN postal_code, DROP COLUMN address, DROP COLUMN city, DROP COLUMN country, DROP COLUMN org_type;

DROP TABLE outbox;

DROP TABLE audit_log;
DROP TABLE payout_accounts;
DROP TABLE kyc;
DROP TABLE members;
DROP TABLE organizations;
