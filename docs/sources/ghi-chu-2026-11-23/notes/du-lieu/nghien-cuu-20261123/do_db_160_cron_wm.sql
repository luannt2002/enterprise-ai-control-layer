-- Watermark mà cron bot-audit-sync của ragbot_dev ghi trong vài lượt gần nhất và theo tháng. CHỈ ĐỌC, chỉ in số.
\set ON_ERROR_STOP 0
\pset footer off
SELECT started_at, data->>'lastMessageId' AS last_message_id, data->>'syncedCount' AS synced
FROM cron_job_runs WHERE name = 'bot-audit-sync' ORDER BY started_at DESC LIMIT 3;
SELECT to_char(date_trunc('month', started_at), 'YYYY-MM') AS thang,
       sum((data->>'syncedCount')::int) AS tong_dong_audit_ghi,
       min((data->>'lastMessageId')::bigint) AS wm_dau, max((data->>'lastMessageId')::bigint) AS wm_cuoi
FROM cron_job_runs WHERE name = 'bot-audit-sync' AND success GROUP BY 1 ORDER BY 1;
