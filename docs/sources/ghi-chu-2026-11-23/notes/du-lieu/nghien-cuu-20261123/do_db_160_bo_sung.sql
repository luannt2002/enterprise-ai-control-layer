-- Bổ sung cho do_db_160_chi_doc.sql: kiểm độ nhạy của các phép đếm. CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM.
\set ON_ERROR_STOP 0
\pset footer off

\echo == A. tin có SĐT di động VN theo 3 mẫu: chặt (số liền) / cho phép dấu cách-chấm-gạch / lỏng (mọi chuỗi 0 + 9 chữ số)
SELECT
  count(*) FILTER (WHERE content ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)') AS mau_chat,
  count(*) FILTER (WHERE regexp_replace(content, '([0-9])[ .-]([0-9])', '\1\2', 'g')
                         ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)') AS mau_cho_phep_ngan_cach,
  count(*) FILTER (WHERE content ~ '0[0-9]{9}') AS mau_long_moi_chuoi_0_va_9_so
FROM zalo_workgpt_messages;

\echo == B. số SĐT khác nhau theo mẫu cho phép ngăn cách
SELECT count(DISTINCT so) AS so_sdt_khac_nhau
FROM (SELECT (regexp_match(regexp_replace(content, '([0-9])[ .-]([0-9])', '\1\2', 'g'),
                           '(?:^|[^0-9])(?:0|\+?84)([35789][0-9]{8})(?:[^0-9]|$)'))[1] AS so
      FROM zalo_workgpt_messages) x
WHERE so IS NOT NULL;

\echo == C. khách thiếu SĐT mà chính họ từng gửi số (mẫu cho phép ngăn cách)
SELECT count(*) AS khach_thieu_sdt,
       count(*) FILTER (WHERE EXISTS (
         SELECT 1 FROM zalo_workgpt_messages m
         WHERE m.sender_id = u.uid
           AND regexp_replace(m.content, '([0-9])[ .-]([0-9])', '\1\2', 'g')
               ~ '(?:^|[^0-9])(?:0|\+?84)[35789][0-9]{8}(?:[^0-9]|$)')) AS chinh_ho_tung_gui_sdt
FROM zalo_workgpt_user_chat u
WHERE coalesce(u.phone, '') = '';

\echo == D. tin có số tiền (số + đ/vnd/k/tr/triệu/tỷ/nghìn/ngàn)
SELECT count(*) AS tin_co_so_tien
FROM zalo_workgpt_messages
WHERE content ~* '[0-9][0-9.,]*[[:space:]]*(đ|vnđ|vnd|k|tr|triệu|tỷ|tỉ|nghìn|ngàn)([^[:alpha:]]|$)';

\echo == E. dòng bot_no_reply theo tháng (cảnh báo có còn bắn không)
SELECT to_char(date_trunc('month', time), 'YYYY-MM') AS thang, count(*) AS so_dong
FROM zalo_workgpt_audit_messages
WHERE 'bot_no_reply' = ANY(category)
GROUP BY 1 ORDER BY 1;
SELECT max(time) AS lan_cuoi_bot_no_reply FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category);
