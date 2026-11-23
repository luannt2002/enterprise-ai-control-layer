-- Tên cột (không có dữ liệu) của các bảng mà bộ dò bot_no_reply dùng. CHỈ ĐỌC.
\set ON_ERROR_STOP 0
\pset footer off
SELECT table_name, string_agg(column_name || ':' || data_type, ', ' ORDER BY ordinal_position) AS cot
FROM information_schema.columns
WHERE table_schema = 'public'
  AND table_name IN ('zalo_workgpt_messages', 'zalo_workgpt_messages_latest', 'zalo_workgpt_max_messages_id')
GROUP BY 1 ORDER BY 1;
