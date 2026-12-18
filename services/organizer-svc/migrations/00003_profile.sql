-- +goose Up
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

-- +goose Down
ALTER TABLE organizations DROP COLUMN pic_name, DROP COLUMN contact_phone, DROP COLUMN contact_email,
  DROP COLUMN postal_code, DROP COLUMN address, DROP COLUMN city, DROP COLUMN country, DROP COLUMN org_type;
