-- Bộ dò bot_no_reply của workgpt (modules/bot-audit/bot-audit.service.ts:403-428; điều kiện 5 phút ở :426; chỉ tin gửi THẲNG tới bot:
-- latest.receiver_id = b.uid ở :425; watermark ở :371-376, :479-491) có bắt được ca nó định bắt không.
-- Sửa 23/11 theo lượt soát 3 (CHẶN-5): bản trước thiếu điều kiện :425 nên đếm cả tin nhóm vào mẫu số, và chỉ báo tỉ số nhãn / ca.
-- Bản này:
--   ca_dinh_nghia_code  = tin của khách (cùng bộ lọc với code), gửi thẳng tới bot (receiver = uid của bot), vẫn là tin cuối của hội thoại
--                         ít nhất 5 phút — đúng thứ code định bắt;
--   ca_co_nhan          = phần GIAO: ca_dinh_nghia_code mà chính tin đó có nhãn bot_no_reply;
--   nhan_tong           = mọi nhãn bot_no_reply của tháng (để so);
--   ca_nhom             = ca giống vậy nhưng ở chat nhóm (receiver không phải bot) — NGOÀI định nghĩa của code, chỉ để biết cỡ.
-- Hội thoại = (row_bot_id, peer): peer là khách với chat 1-1, là receiver (nhóm) với chat nhóm.
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM. Chạy: bash chay_do_db_local.sh do_db_160_bot_no_reply.sql
\set ON_ERROR_STOP 0
\pset footer off

WITH b AS (SELECT id, uid FROM zalo_workgpt_bot WHERE uid IS NOT NULL),
m AS (
  SELECT m.id, m.row_bot_id, m.sender_id, m.receiver_id, m.time, m.content, bb.uid AS bot_uid,
         CASE WHEN m.sender_id = bb.uid THEN m.receiver_id
              WHEN m.receiver_id = bb.uid THEN m.sender_id
              ELSE m.receiver_id END AS peer
  FROM zalo_workgpt_messages m JOIN b bb ON bb.id = m.row_bot_id
),
w AS (
  SELECT m.*,
         LEAD(time) OVER (PARTITION BY row_bot_id, peer ORDER BY time, id) AS next_time,
         MAX(CASE WHEN sender_id = bot_uid THEN time END) OVER (PARTITION BY row_bot_id, peer) AS last_bot_time
  FROM m
),
cust AS (
  SELECT w.*, (w.next_time IS NULL OR w.next_time > w.time + interval '5 minutes') AS cuoi_5p
  FROM w
  WHERE w.content IS NOT NULL AND w.sender_id <> w.bot_uid
    AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_bot b2 WHERE b2.uid = w.sender_id)
    AND EXISTS (SELECT 1 FROM zalo_workgpt_user_chat uc WHERE uc.uid = w.sender_id)
),
nhan AS (SELECT DISTINCT message_id FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category)),
lab AS (
  SELECT date_trunc('month', time) AS thang, count(*) AS nhan
  FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category) GROUP BY 1
)
SELECT to_char(date_trunc('month', c.time), 'YYYY-MM') AS thang,
       count(*) FILTER (WHERE c.receiver_id = c.bot_uid AND c.cuoi_5p) AS ca_dinh_nghia_code,
       count(*) FILTER (WHERE c.receiver_id = c.bot_uid AND c.cuoi_5p AND EXISTS (SELECT 1 FROM nhan n WHERE n.message_id = c.id)) AS ca_co_nhan,
       coalesce(max(l.nhan), 0) AS nhan_tong,
       count(*) FILTER (WHERE c.receiver_id = c.bot_uid AND (c.last_bot_time IS NULL OR c.last_bot_time < c.time)) AS khong_tra_loi_ve_sau_1_1,
       count(*) FILTER (WHERE c.receiver_id <> c.bot_uid AND c.cuoi_5p) AS ca_nhom
FROM cust c LEFT JOIN lab l ON l.thang = date_trunc('month', c.time)
WHERE c.time >= '2025-05-01'
GROUP BY 1 ORDER BY 1;

\echo == kiểm định nghĩa bằng dữ liệu: tin mang nhãn bot_no_reply là tin 1-1 tới bot hay tin nhóm
WITH nhan AS (SELECT DISTINCT message_id FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category))
SELECT count(*) AS tin_co_nhan,
       count(*) FILTER (WHERE m.receiver_id = bb.uid) AS gui_thang_toi_bot,
       count(*) FILTER (WHERE m.receiver_id <> bb.uid) AS khac
FROM nhan n JOIN zalo_workgpt_messages m ON m.id = n.message_id JOIN zalo_workgpt_bot bb ON bb.id = m.row_bot_id;
