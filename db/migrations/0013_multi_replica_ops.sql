CREATE TABLE IF NOT EXISTS eais_ingest_jobs (
  tenant_id    text NOT NULL CHECK (tenant_id <> ''),
  job_id       text NOT NULL CHECK (job_id <> ''),
  filename     text NOT NULL,
  status       text NOT NULL,
  error_msg    text NOT NULL DEFAULT '',
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, job_id)
);

CREATE TABLE IF NOT EXISTS eais_quota_usage (
  tenant_id    text NOT NULL CHECK (tenant_id <> ''),
  period       text NOT NULL CHECK (period <> ''),
  used         bigint NOT NULL DEFAULT 0 CHECK (used >= 0),
  blocked      bigint NOT NULL DEFAULT 0 CHECK (blocked >= 0),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, period)
);

CREATE TABLE IF NOT EXISTS eais_tenant_wallets (
  tenant_id    text PRIMARY KEY CHECK (tenant_id <> ''),
  balance      bigint NOT NULL DEFAULT 0 CHECK (balance >= 0),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS eais_config_versions (
  tenant_id    text NOT NULL CHECK (tenant_id <> ''),
  version      integer NOT NULL CHECK (version > 0),
  source       text NOT NULL,
  bundle       jsonb NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, version)
);

CREATE TABLE IF NOT EXISTS eais_config_drafts (
  tenant_id    text PRIMARY KEY CHECK (tenant_id <> ''),
  base_version integer NOT NULL CHECK (base_version >= 0),
  bundle       jsonb NOT NULL,
  updated_at   timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE eais_ingest_jobs ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_ingest_jobs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_ingest_jobs;
CREATE POLICY tenant_isolation ON eais_ingest_jobs
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

ALTER TABLE eais_quota_usage ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_quota_usage FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_quota_usage;
CREATE POLICY tenant_isolation ON eais_quota_usage
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

ALTER TABLE eais_tenant_wallets ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_tenant_wallets FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_tenant_wallets;
CREATE POLICY tenant_isolation ON eais_tenant_wallets
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

ALTER TABLE eais_config_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_config_versions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_config_versions;
CREATE POLICY tenant_isolation ON eais_config_versions
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

ALTER TABLE eais_config_drafts ENABLE ROW LEVEL SECURITY;
ALTER TABLE eais_config_drafts FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON eais_config_drafts;
CREATE POLICY tenant_isolation ON eais_config_drafts
  USING (tenant_id = current_setting('eais.tenant_id', true))
  WITH CHECK (tenant_id = current_setting('eais.tenant_id', true));

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'eais_app') THEN
    GRANT SELECT, INSERT, UPDATE, DELETE ON
      eais_ingest_jobs,
      eais_quota_usage,
      eais_tenant_wallets,
      eais_config_versions,
      eais_config_drafts
    TO eais_app;
  END IF;
END
$$;
