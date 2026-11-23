-- Dữ liệu UAT còn sống không, và việc nào có nhiều ca thật nhất. CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM VÀ ID (không tên, không nội dung).
\set ON_ERROR_STOP 0
\pset footer off

\echo == 1. tin nhắn theo tháng (12 tháng gần nhất) và tin cuối cùng
SELECT to_char(date_trunc('month', time), 'YYYY-MM') AS thang, count(*) AS tin
FROM zalo_workgpt_messages WHERE time >= now() - interval '12 months' GROUP BY 1 ORDER BY 1;
SELECT max(time) AS tin_cuoi, count(*) FILTER (WHERE time > '2026-07-08') AS tin_sau_08_07_2026 FROM zalo_workgpt_messages;

\echo == 2. 10 bot nhiều tin nhất: số tin, số người gửi khác nhau, tin có số tiền, tin có SĐT
SELECT m.row_bot_id, b.channel_type, count(*) AS tin, count(DISTINCT m.sender_id) AS nguoi_gui,
       count(*) FILTER (WHERE m.content ~* '[0-9][0-9.,]*[[:space:]]*(đ|vnđ|vnd|k|tr|triệu|tỷ|tỉ|nghìn|ngàn)([^[:alpha:]]|$)') AS tin_co_tien,
       count(*) FILTER (WHERE m.content ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)') AS tin_co_sdt,
       to_char(max(m.time), 'YYYY-MM-DD') AS tin_cuoi
FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id = m.row_bot_id
GROUP BY 1, 2 ORDER BY 3 DESC LIMIT 10;

\echo == 3. mọi nhãn audit: lần cuối xuất hiện
SELECT c AS category, count(*), to_char(max(time), 'YYYY-MM-DD') AS lan_cuoi
FROM zalo_workgpt_audit_messages, unnest(category) AS c GROUP BY 1 ORDER BY 2 DESC;
