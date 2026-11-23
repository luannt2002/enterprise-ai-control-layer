-- Lượt chạy của cron bot-audit-sync (DB ragbot_dev): đều đặn hay hay trễ? Trễ >= 5 phút là điều kiện duy nhất để nhãn bot_no_reply bắn.
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM (không in message, error, data).
\set ON_ERROR_STOP 0
\pset footer off

\echo == 1. cấu hình hiện tại của job (lịch, bật/tắt) nếu admin đã đổi
SELECT * FROM cron_job_settings WHERE name = 'bot-audit-sync';

\echo == 2. các job có trong cron_job_runs: số lượt, lần đầu, lần cuối
SELECT name, count(*) AS luot, min(started_at) AS dau, max(started_at) AS cuoi
FROM cron_job_runs GROUP BY 1 ORDER BY 2 DESC;

\echo == 3. bot-audit-sync theo tháng: số lượt, lượt lỗi, khoảng cách giữa hai lượt liên tiếp
WITH r AS (
  SELECT started_at, success,
         started_at - lag(started_at) OVER (ORDER BY started_at) AS gap
  FROM cron_job_runs WHERE name = 'bot-audit-sync'
)
SELECT to_char(date_trunc('month', started_at), 'YYYY-MM') AS thang,
       count(*) AS luot,
       count(*) FILTER (WHERE NOT success) AS luot_loi,
       count(*) FILTER (WHERE gap > interval '5 minutes 30 seconds') AS khoang_tre_hon_5p30,
       count(*) FILTER (WHERE gap > interval '10 minutes') AS khoang_tre_hon_10p,
       to_char(percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM gap)), 'FM999990.0') AS gap_trung_vi_giay,
       to_char(max(extract(epoch FROM gap)) / 60, 'FM999990.0') AS gap_lon_nhat_phut
FROM r GROUP BY 1 ORDER BY 1;
