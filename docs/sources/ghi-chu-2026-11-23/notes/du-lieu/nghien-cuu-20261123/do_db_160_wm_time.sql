-- Các mốc watermark trong log cron ứng với tin lúc nào. CHỈ ĐỌC, chỉ in id và thời điểm.
\set ON_ERROR_STOP 0
\pset footer off
SELECT id, time FROM zalo_workgpt_messages WHERE id IN (55958, 91065, 92030, 93348) ORDER BY id;
SELECT count(*) AS tin_giua_55958_va_91065, min(time) AS tu, max(time) AS den
FROM zalo_workgpt_messages WHERE id > 55958 AND id <= 91065;
