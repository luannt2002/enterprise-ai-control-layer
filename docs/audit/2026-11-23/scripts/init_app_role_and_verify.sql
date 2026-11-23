-- Create non-superuser role for EAIS / application handlers (NOSUPERUSER NOBYPASSRLS)
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'workgpt_app') THEN
        CREATE ROLE workgpt_app WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
    END IF;
END
$$;

GRANT CONNECT ON DATABASE uat_workgpt_ai TO workgpt_app;
GRANT USAGE, CREATE ON SCHEMA public TO workgpt_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO workgpt_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO workgpt_app;

-- Create fast indexes on key columns in local PostgreSQL
CREATE INDEX IF NOT EXISTS idx_pg_zalo_workgpt_messages_id ON zalo_workgpt_messages (id);
CREATE INDEX IF NOT EXISTS idx_pg_zalo_workgpt_messages_channel ON zalo_workgpt_messages (channel_type);
CREATE INDEX IF NOT EXISTS idx_pg_zalo_workgpt_messages_msg_type ON zalo_workgpt_messages (msg_type);
CREATE INDEX IF NOT EXISTS idx_pg_zalo_workgpt_user_chat_id ON zalo_workgpt_user_chat (id);
CREATE INDEX IF NOT EXISTS idx_pg_zalo_workgpt_user_chat_phone ON zalo_workgpt_user_chat (phone);

-- Verification query
SELECT
    (SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_type = 'BASE TABLE') AS total_tables,
    (SELECT COUNT(*) FROM zalo_workgpt_messages) AS messages_count,
    (SELECT COUNT(*) FROM zalo_workgpt_google_storage_upload) AS uploads_count,
    (SELECT COUNT(*) FROM zalo_workgpt_user_chat) AS user_chat_count,
    (SELECT COUNT(*) FROM zalo_workgpt_audit_messages) AS audit_messages_count,
    (SELECT COUNT(*) FROM zalo_workgpt_call_logs) AS call_logs_count,
    (SELECT COUNT(*) FROM crm_persons) AS crm_persons_count,
    (SELECT COUNT(*) FROM crm_orders) AS crm_orders_count;
