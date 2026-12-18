-- +goose Up
-- Onboarding, profile, phone verification and the first-run setup code.
ALTER TABLE users
  ADD COLUMN display_name      text NOT NULL DEFAULT '',
  ADD COLUMN birth_date        date,
  ADD COLUMN gender            text NOT NULL DEFAULT '' CHECK (gender IN ('', 'male', 'female', 'undisclosed')),
  ADD COLUMN country           text NOT NULL DEFAULT '',
  ADD COLUMN city              text NOT NULL DEFAULT '',
  ADD COLUMN avatar_media_id   text NOT NULL DEFAULT '',
  ADD COLUMN banner_media_id   text NOT NULL DEFAULT '',
  ADD COLUMN phone             text NOT NULL DEFAULT '',
  ADD COLUMN phone_verified_at timestamptz,
  ADD COLUMN onboarded_at      timestamptz;

-- One verified owner per number.
CREATE UNIQUE INDEX users_phone_verified_idx ON users (phone) WHERE phone_verified_at IS NOT NULL;

-- A pending code. Only its hash is stored.
CREATE TABLE phone_verifications (
  user_id    text PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  phone      text NOT NULL,
  code_hash  text NOT NULL,
  expires_at timestamptz NOT NULL,
  attempts   int NOT NULL DEFAULT 0,
  sent_at    timestamptz NOT NULL DEFAULT now(),
  day        date NOT NULL DEFAULT current_date,
  day_sent   int NOT NULL DEFAULT 1
);

-- The code that lets the first person claim super admin on an empty install.
-- Exists only while no super admin does.
CREATE TABLE setup_code (
  id           int PRIMARY KEY CHECK (id = 1),
  code_hash    text NOT NULL,
  failed       int NOT NULL DEFAULT 0,
  locked_until timestamptz
);

-- +goose Down
DROP TABLE setup_code;
DROP TABLE phone_verifications;
DROP INDEX users_phone_verified_idx;
ALTER TABLE users DROP COLUMN onboarded_at, DROP COLUMN phone_verified_at, DROP COLUMN phone,
  DROP COLUMN banner_media_id, DROP COLUMN avatar_media_id, DROP COLUMN display_name,
  DROP COLUMN birth_date, DROP COLUMN gender, DROP COLUMN country, DROP COLUMN city;
