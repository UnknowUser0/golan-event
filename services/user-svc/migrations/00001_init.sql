-- +goose Up
-- 00001_init.sql
-- One row per Logto identity; refreshed from the access token on GetMe.
CREATE TABLE users (
  id             text PRIMARY KEY,            -- Logto subject
  email          text NOT NULL,
  email_verified boolean NOT NULL DEFAULT false,
  name           text NOT NULL DEFAULT '',
  picture        text NOT NULL DEFAULT '',
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX users_email_idx ON users (lower(email));

-- Platform roles only. Organization roles live in organizer-svc.
CREATE TABLE user_roles (
  user_id    text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  role       text NOT NULL CHECK (role IN ('super_admin')),
  granted_by text NOT NULL,
  granted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, role)
);

-- Append-only record of privilege changes (spec §8a: every grant is audited).
CREATE TABLE audit_log (
  id     bigserial PRIMARY KEY,
  at     timestamptz NOT NULL DEFAULT now(),
  actor  text NOT NULL,
  action text NOT NULL,
  target text NOT NULL,
  detail jsonb NOT NULL DEFAULT '{}'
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

-- 00003_audit_trail.sql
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

-- 00004_roles.sql
-- Dynamic RBAC: roles are rows, permissions are what a role may do on the
-- platform. super_admin is special in code (it may do everything), so a bad
-- edit can never lock everyone out. "user" is implicit for every account.
CREATE TABLE roles (
  id          text PRIMARY KEY CHECK (id ~ '^[a-z][a-z0-9_]{1,31}$'),
  name        text NOT NULL,
  description text NOT NULL DEFAULT '',
  system      boolean NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE role_permissions (
  role       text NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
  permission text NOT NULL,
  PRIMARY KEY (role, permission)
);

INSERT INTO roles (id, name, description, system) VALUES
  ('user',        'Pengguna',    'Semua akun. Membeli tiket.', true),
  ('admin',       'Admin',       'Mengelola platform sehari-hari.', true),
  ('super_admin', 'Super admin', 'Boleh semuanya, termasuk mengatur peran.', true);

INSERT INTO role_permissions (role, permission) VALUES
  ('admin', 'users.read'), ('admin', 'audit.read'), ('admin', 'org.verify'), ('admin', 'moderation.manage'),
  ('admin', 'payout.manage'), ('admin', 'fee.manage'), ('admin', 'media.review');

ALTER TABLE user_roles DROP CONSTRAINT user_roles_role_check;
ALTER TABLE user_roles ADD CONSTRAINT user_roles_role_fk FOREIGN KEY (role) REFERENCES roles (id);

-- 00005_profile.sql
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

ALTER TABLE user_roles DROP CONSTRAINT user_roles_role_fk;
DELETE FROM user_roles WHERE role <> 'super_admin';
ALTER TABLE user_roles ADD CONSTRAINT user_roles_role_check CHECK (role IN ('super_admin'));
DROP TABLE role_permissions;
DROP TABLE roles;

DROP TABLE audit_trail;

DROP TABLE outbox;

DROP TABLE audit_log;
DROP TABLE user_roles;
DROP TABLE users;
