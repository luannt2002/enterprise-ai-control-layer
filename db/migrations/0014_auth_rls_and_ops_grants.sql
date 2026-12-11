ALTER TABLE eais_auth_users ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_auth_users FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_auth_users;
CREATE POLICY tenant_isolation ON eais_auth_users
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

ALTER TABLE eais_auth_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_auth_sessions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_auth_sessions;
CREATE POLICY tenant_isolation ON eais_auth_sessions
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'eais_app') THEN
    REVOKE DELETE ON
      eais_ingest_jobs,
      eais_quota_usage,
      eais_tenant_wallets,
      eais_config_versions
    FROM eais_app;
  END IF;
END
$$;
