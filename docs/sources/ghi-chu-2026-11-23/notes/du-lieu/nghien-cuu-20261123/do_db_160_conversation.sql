-- Bảng zalo_workgpt_conversation (repo dùng ở reengage, business-report) có còn được cập nhật sau khi messages_latest ngừng (09/07/2026)?
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM VÀ TÊN CỘT.
\set ON_ERROR_STOP 0
\pset footer off
SELECT string_agg(column_name || ':' || data_type, ', ' ORDER BY ordinal_position) AS cot
FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'zalo_workgpt_conversation';
SELECT to_char(date_trunc('month', last_time), 'YYYY-MM') AS thang, count(*) AS hoi_thoai
FROM zalo_workgpt_conversation WHERE last_time >= '2026-05-01' GROUP BY 1 ORDER BY 1;
SELECT count(*) AS tong, max(last_time) AS moi_nhat FROM zalo_workgpt_conversation;
