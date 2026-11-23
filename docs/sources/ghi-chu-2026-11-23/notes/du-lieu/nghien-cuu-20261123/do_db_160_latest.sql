-- Bảng zalo_workgpt_messages_latest (bộ dò bot_no_reply cần nó) còn được cập nhật không, và watermark của bộ đồng bộ ở đâu.
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM VÀ ID SỐ.
\set ON_ERROR_STOP 0
\pset footer off

\echo == 1. messages_latest theo tháng của time, và tin mới nhất
SELECT to_char(date_trunc('month', time), 'YYYY-MM') AS thang, count(*) AS dong FROM zalo_workgpt_messages_latest
WHERE time >= '2026-01-01' GROUP BY 1 ORDER BY 1;
SELECT count(*) AS tong, max(time) AS moi_nhat FROM zalo_workgpt_messages_latest;

\echo == 2. tin khách theo tháng (cùng bộ lọc với bộ dò): bao nhiêu tin có message_id khớp một dòng của messages_latest
SELECT to_char(date_trunc('month', m.time), 'YYYY-MM') AS thang,
       count(*) AS tin_khach,
       count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_messages_latest l WHERE l.message_id = m.message_id)) AS khop_latest
FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id = m.row_bot_id
WHERE m.time >= '2026-04-01' AND m.content IS NOT NULL AND b.uid IS NOT NULL AND m.sender_id <> b.uid
  AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_bot b2 WHERE b2.uid = m.sender_id)
  AND EXISTS (SELECT 1 FROM zalo_workgpt_user_chat uc WHERE uc.uid = m.sender_id)
GROUP BY 1 ORDER BY 1;

\echo == 3. watermark của bộ đồng bộ và id lớn nhất của bảng tin nhắn
SELECT (SELECT message_id FROM zalo_workgpt_max_messages_id WHERE id = 1) AS watermark,
       (SELECT max(id) FROM zalo_workgpt_messages) AS max_id_tin;
