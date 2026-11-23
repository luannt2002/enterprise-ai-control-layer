-- Cột time của tin nhắn lưu giờ UTC hay giờ VN? Đếm tin theo giờ trong ngày, trước và sau 07/07/2026.
-- Người thật nhắn nhiều vào giờ hành chính VN (8–22h). Đỉnh ở 1–15h nghĩa là cột lưu UTC; đỉnh ở 8–22h nghĩa là cột lưu giờ VN.
-- CHỈ ĐỌC, CHỈ TRẢ SỐ ĐẾM.
\set ON_ERROR_STOP 0
\pset footer off
\echo == tin theo giờ trong ngày: messages (trước / sau 07/07/2026) và messages_latest
SELECT h AS gio,
       (SELECT count(*) FROM zalo_workgpt_messages WHERE extract(hour FROM time) = h AND time <  '2026-07-07') AS truoc_0707,
       (SELECT count(*) FROM zalo_workgpt_messages WHERE extract(hour FROM time) = h AND time >= '2026-07-07') AS tu_0707,
       (SELECT count(*) FROM zalo_workgpt_messages_latest WHERE extract(hour FROM time) = h) AS latest
FROM generate_series(0, 23) AS h ORDER BY h;
