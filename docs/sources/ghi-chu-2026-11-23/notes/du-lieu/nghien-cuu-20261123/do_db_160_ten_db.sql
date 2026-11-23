-- Tên các DB trên máy test 160 và DB nào có bảng cron_job_runs. CHỈ ĐỌC, chỉ in tên.
\set ON_ERROR_STOP 0
\pset footer off
SELECT datname FROM pg_database WHERE NOT datistemplate ORDER BY 1;
