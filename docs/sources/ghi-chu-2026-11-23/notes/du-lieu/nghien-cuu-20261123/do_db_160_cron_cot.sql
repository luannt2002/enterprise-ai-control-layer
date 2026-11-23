-- Bảng cron_job_runs có không, cột gì, có bao nhiêu lượt bot-audit-sync. CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM VÀ TÊN CỘT.
\set ON_ERROR_STOP 0
\pset footer off
SELECT to_regclass('public.cron_job_runs') AS co_bang, to_regclass('public.cron_job_settings') AS co_settings;
SELECT string_agg(column_name || ':' || data_type, ', ' ORDER BY ordinal_position) AS cot
FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'cron_job_runs';
