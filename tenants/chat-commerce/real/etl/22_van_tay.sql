-- Vân tay nội dung đích: mỗi bảng của schema public một dòng (bảng | số dòng | md5 nội dung), bỏ cột vòng đời
-- (version, creator_id, modifier_id, created_at, updated_at, deleted_at, deleter_id) và bảng lab_meta (ghi giờ dựng).
-- Hai lần dựng từ cùng nguồn phải cho vân tay giống hệt (AC-07); khôi phục từ dump cũng vậy (AC-08).
SELECT format('SELECT %L, count(*), coalesce(md5(string_agg(j::text, E''\n'' ORDER BY j::text)), ''-'') FROM (SELECT to_jsonb(t) - ARRAY[''version'',''creator_id'',''modifier_id'',''created_at'',''updated_at'',''deleted_at'',''deleter_id''] AS j FROM public.%I t) x', table_name, table_name)
FROM information_schema.tables
WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND table_name <> 'lab_meta'
ORDER BY table_name
\gexec
