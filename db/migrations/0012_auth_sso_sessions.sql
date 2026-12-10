-- 0012 — Bảng danh bạ định danh SSO (eais_auth_users) và kho phiên Thin JWT phía server (eais_auth_sessions).
-- Dùng tiền tố eais_ thống nhất với vai eais_app và GUC eais.tenant_id để tách biệt khỏi bảng của hệ thống chủ.
-- Chạy lại được (CREATE TABLE/INDEX IF NOT EXISTS). Không sửa migration cũ (ADR-0017).

CREATE TABLE IF NOT EXISTS eais_auth_users (
  tenant_id     text NOT NULL CHECK (tenant_id <> ''),
  user_id       text NOT NULL CHECK (user_id <> ''),
  workspace_id  text NOT NULL CHECK (workspace_id <> ''),
  email         text NOT NULL UNIQUE CHECK (email <> ''),
  display_name  text NOT NULL,
  department    text NOT NULL DEFAULT '',
  avatar_url    text NOT NULL DEFAULT '',
  password_hash text NOT NULL DEFAULT '',
  kind          text NOT NULL DEFAULT 'user',
  roles         jsonb NOT NULL DEFAULT '[]'::jsonb,
  permissions   jsonb NOT NULL DEFAULT '[]'::jsonb,
  attributes    jsonb NOT NULL DEFAULT '{}'::jsonb,
  PRIMARY KEY (tenant_id, user_id)
);

CREATE TABLE IF NOT EXISTS eais_auth_sessions (
  session_id text PRIMARY KEY CHECK (session_id <> ''),
  tenant_id  text NOT NULL CHECK (tenant_id <> ''),
  user_id    text NOT NULL CHECK (user_id <> ''),
  principal  jsonb NOT NULL,
  issued_at  timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  revoked    boolean NOT NULL DEFAULT false
);

CREATE INDEX IF NOT EXISTS idx_eais_auth_sessions_expires_at ON eais_auth_sessions (expires_at);
CREATE INDEX IF NOT EXISTS idx_eais_auth_sessions_tenant_user ON eais_auth_sessions (tenant_id, user_id);

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'eais_app') THEN
    GRANT SELECT, INSERT, UPDATE ON eais_auth_users, eais_auth_sessions TO eais_app;
  END IF;
END
$$;
