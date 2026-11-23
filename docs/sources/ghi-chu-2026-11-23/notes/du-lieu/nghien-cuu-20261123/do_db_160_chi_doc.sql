-- Đo lại các khẳng định của z-luannt-audit-ai.md trên DB WorkGPT của máy test 10.0.1.160.
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM: không in nội dung tin nhắn, không in SĐT hay tên khách.
-- Chạy: bash chay_do_db_160.sh <tên DB>   (ví dụ uat_workgpt_ai, dev2_uat_workgptai, hieulv_dev_workgptai)
\set ON_ERROR_STOP 0
\pset footer off

\echo == 0. phiên chỉ đọc?
SHOW default_transaction_read_only;

\echo == 1. số dòng chính xác các bảng nguồn và bảng đích (bỏ qua bảng không có)
SELECT t AS bang,
       (xpath('/row/c/text()', query_to_xml(format('select count(*) as c from public.%I', t), false, true, '')))[1]::text::bigint AS so_dong
FROM unnest(ARRAY['zalo_workgpt_messages','zalo_workgpt_user_chat','zalo_workgpt_google_storage_upload',
                  'zalo_workgpt_customer_document','zalo_workgpt_call_logs','zalo_workgpt_audit_messages',
                  'crm_persons','crm_person_links','crm_merge_suggestions','crm_orders','crm_order_items',
                  'crm_products','crm_payments','crm_activities','call_transcripts','conv_assignment',
                  'ai_assist_suggestions','ai_assist_summary_cache','media_dedup']) AS t
WHERE to_regclass('public.' || t) IS NOT NULL
ORDER BY 1;

\echo == 2. msg_type của tin nhắn (bẩn enum: chat/CHAT?)
SELECT coalesce(msg_type, '<NULL>') AS msg_type, count(*) FROM zalo_workgpt_messages GROUP BY 1 ORDER BY 2 DESC LIMIT 20;

\echo == 3. channel_type: tin nhắn, tệp tải lên, bot
SELECT 'messages' AS bang, coalesce(channel_type, '<NULL>') AS channel_type, count(*) FROM zalo_workgpt_messages GROUP BY 2
UNION ALL
SELECT 'upload', coalesce(channel_type, '<NULL>'), count(*) FROM zalo_workgpt_google_storage_upload GROUP BY 2
UNION ALL
SELECT 'bot', coalesce(channel_type, '<NULL>'), count(*) FROM zalo_workgpt_bot GROUP BY 2
ORDER BY 1, 3 DESC;

\echo == 4. hồ sơ khách: có SĐT, có email
SELECT count(*) AS khach,
       count(*) FILTER (WHERE coalesce(phone, '') <> '') AS co_sdt,
       count(*) FILTER (WHERE coalesce(email, '') <> '') AS co_email
FROM zalo_workgpt_user_chat;

\echo == 5. tin có chuỗi giống SĐT di động VN: ai gửi, bao nhiêu số khác nhau
WITH p AS (
  SELECT m.sender_id, m.row_bot_id,
         (regexp_match(m.content, '(?:^|[^0-9])(?:0|\+?84)([35789][0-9]{8})(?:[^0-9]|$)'))[1] AS so
  FROM zalo_workgpt_messages m
  WHERE m.content ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)'
)
SELECT count(*) AS tin_co_sdt,
       count(DISTINCT so) AS so_sdt_khac_nhau,
       count(*) FILTER (WHERE b.uid IS NOT NULL AND p.sender_id = b.uid) AS do_bot_hoac_nhan_vien_gui,
       count(*) FILTER (WHERE b.uid IS NULL OR p.sender_id <> b.uid) AS do_phia_khac_gui
FROM p LEFT JOIN zalo_workgpt_bot b ON b.id = p.row_bot_id;

\echo == 6. khách đang thiếu SĐT mà CHÍNH họ từng gửi tin có chuỗi giống SĐT (cận trên của số điền đúng người)
SELECT count(*) AS khach_thieu_sdt,
       count(*) FILTER (WHERE EXISTS (
         SELECT 1 FROM zalo_workgpt_messages m
         WHERE m.sender_id = u.uid
           AND m.content ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)')) AS chinh_ho_tung_gui_sdt
FROM zalo_workgpt_user_chat u
WHERE coalesce(u.phone, '') = '';

\echo == 7. tin giống "chốt đơn" (có chữ "tổng" và có số tiền)
SELECT count(*) AS tin_giong_chot_don
FROM zalo_workgpt_messages
WHERE content ~* 'tổng' AND content ~* '[0-9][0-9.,]*[[:space:]]*(đ|vnđ|vnd|k|tr|triệu|nghìn|ngàn)([^[:alpha:]]|$)';

\echo == 8. nhãn rủi ro của bảng audit
SELECT c AS category, count(*) FROM zalo_workgpt_audit_messages, unnest(category) AS c GROUP BY 1 ORDER BY 2 DESC LIMIT 15;
