-- +goose Up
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
  ('organizer',   'Penyelenggara', 'Menjual tiket. Hak per organisasi diatur di organisasinya.', true),
  ('admin',       'Admin',       'Mengelola platform sehari-hari.', true),
  ('super_admin', 'Super admin', 'Boleh semuanya, termasuk mengatur peran.', true);

INSERT INTO role_permissions (role, permission) VALUES
  ('admin', 'users.read'), ('admin', 'audit.read'), ('admin', 'org.verify'), ('admin', 'moderation.manage'),
  ('admin', 'payout.manage'), ('admin', 'fee.manage'), ('admin', 'media.review');

ALTER TABLE user_roles DROP CONSTRAINT user_roles_role_check;
ALTER TABLE user_roles ADD CONSTRAINT user_roles_role_fk FOREIGN KEY (role) REFERENCES roles (id);

-- +goose Down
ALTER TABLE user_roles DROP CONSTRAINT user_roles_role_fk;
DELETE FROM user_roles WHERE role <> 'super_admin';
ALTER TABLE user_roles ADD CONSTRAINT user_roles_role_check CHECK (role IN ('super_admin'));
DROP TABLE role_permissions;
DROP TABLE roles;
