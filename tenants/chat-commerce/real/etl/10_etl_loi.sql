-- ETL lõi: legacy_src (bản chép bảng hệ cũ) → schema chat (fork chat-crm v6 + mở rộng EAIS) trong DB build.
-- MỘT giao dịch: hỏng ở đâu thì rollback sạch. Tất định: mọi INSERT có ORDER BY, id cấp theo thứ tự đó trên DB mới.
-- Luật mô phỏng chat-crm (đọc từ mã nguồn, ghi vào docs của EAIS):
--   * bộ đếm seq chung cho tin và event, không khe; room mở bằng CONVERSATION_CREATED (seq 1);
--   * tin: MESSAGE_CREATED có event_seq = message_seq; thu hồi = tombstone + MESSAGE_DELETED ngay sau;
--   * cảm xúc: REACTION_UPDATED; khoá ingestion: INBOUND (khách) / ECHO (chính tài khoản) / OUTBOUND (gửi từ portal);
--   * loại tin không có kiểu riêng → tin chữ tóm tắt "[Nhãn] …" (không bỏ tin nào);
--   * inbox: tin cuối = seq lớn nhất trong các tin có giờ gửi ≥ giờ lớn nhất − 60 giây; gương pinned/unread như chat-crm.
\set ON_ERROR_STOP on
BEGIN;
DROP SCHEMA IF EXISTS etl CASCADE;
CREATE SCHEMA etl;

-- ---------- hàm phụ ----------
CREATE FUNCTION etl.utc(ts timestamp) RETURNS timestamptz LANGUAGE sql IMMUTABLE AS $$ SELECT ts AT TIME ZONE 'UTC' $$;
-- validWebURL (chat-crm message_payload.go:141): http/https, có host, không userinfo, không khoảng trắng/điều khiển, ≤ 2048.
CREATE FUNCTION etl.url_ok(u text) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$
  SELECT u IS NOT NULL AND length(u) BETWEEN 1 AND 2048 AND u !~ '[[:space:][:cntrl:]]'
     AND u ~* '^https?://[^/?#@]+([/?#].*)?$'
     AND u !~ '%([^0-9A-Fa-f]|[0-9A-Fa-f][^0-9A-Fa-f]|[0-9A-Fa-f]?$)' $$;
-- cắt theo byte ở biên ký tự (truncateBytes)
CREATE FUNCTION etl.cat_byte(t text, toi_da int) RETURNS text LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE n int;
BEGIN
  IF t IS NULL OR octet_length(t) <= toi_da THEN RETURN t; END IF;
  n := least(length(t), toi_da);
  WHILE octet_length(left(t, n)) > toi_da LOOP
    n := n - greatest(1, (octet_length(left(t, n)) - toi_da) / 4);
  END LOOP;
  RETURN left(t, n);
END $$;
-- cleanText: bỏ ký tự điều khiển (nhiều dòng thì giữ \n \r \t), rồi cắt theo byte
CREATE FUNCTION etl.sach(t text, toi_da int, nhieu_dong boolean) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT etl.cat_byte(regexp_replace(coalesce(t, ''),
         CASE WHEN nhieu_dong THEN '[\x01-\x08\x0B\x0C\x0E-\x1F\x7F\u0080-\u009F]' ELSE '[\x01-\x1F\x7F\u0080-\u009F]' END, '', 'g'), toi_da) $$;
-- phoneDigits (chat-crm zalo/client.go:752): chữ số, '+' đầu, bỏ qua ' ' '.' '-', ký tự khác → NULL; 6–20 chữ số
CREATE FUNCTION etl.so_dt(t text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN s ~ '^\+?[0-9 .-]+$' AND length(replace(d, '+', '')) BETWEEN 6 AND 20 THEN d END
  FROM (SELECT btrim(t) s, regexp_replace(btrim(t), '[ .-]', '', 'g') d) x $$;
CREATE FUNCTION etl.so(t text) RETURNS bigint LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN btrim(t) ~ '^[0-9]{1,15}$' THEN btrim(t)::bigint END $$;
CREATE FUNCTION etl.ngay(t text) RETURNS date LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE d date;
BEGIN
  t := btrim(t);
  IF t ~ '^\d{4}-\d{2}-\d{2}' THEN d := substr(t, 1, 10)::date;
  ELSIF t ~ '^\d{1,2}/\d{1,2}/\d{4}$' THEN d := to_date(t, 'DD/MM/YYYY');
  ELSE RETURN NULL; END IF;
  IF d < date '1900-01-01' OR d > date '2026-12-31' THEN RETURN NULL; END IF;
  RETURN d;
EXCEPTION WHEN others THEN RETURN NULL;
END $$;
CREATE FUNCTION etl.json_obj(t text) RETURNS jsonb LANGUAGE plpgsql IMMUTABLE AS $$
BEGIN
  IF t ~ '^\s*\{' THEN RETURN t::jsonb; END IF; RETURN NULL;
EXCEPTION WHEN others THEN RETURN NULL;
END $$;

-- chuyển một tin cũ → (loại, nội dung, payload) theo luật của chat-crm (zalo/client.go:600-730, message_payload.go)
CREATE TYPE etl.tin_moi AS (loai text, noi_dung text, payload jsonb);
CREATE FUNCTION etl.tm(l text, n text, p jsonb) RETURNS etl.tin_moi LANGUAGE sql IMMUTABLE AS $$ SELECT ROW(l, n, p)::etl.tin_moi $$;
CREATE FUNCTION etl.chuyen_tin(mt text, content text, link text, title text, meta text, up_url text, up_name text)
RETURNS etl.tin_moi LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE
  t text := upper(btrim(coalesce(mt, '')));
  c text := coalesce(content, '');
  m jsonb := etl.json_obj(meta);
  cj jsonb := etl.json_obj(content);
  u text; p jsonb; nhan text; ph text; parts text[] := '{}'; x text; href text;
  la_url_hay_json boolean;
BEGIN
  la_url_hay_json := etl.url_ok(btrim(c)) OR cj IS NOT NULL OR btrim(c) ~ '^\[';
  IF t = 'CHAT' THEN RETURN etl.tm('text', etl.cat_byte(c, 16384), NULL); END IF;
  IF t IN ('', 'NULL') THEN
    IF btrim(c) <> '' THEN RETURN etl.tm('text', etl.cat_byte(c, 16384), NULL); END IF;
    RETURN etl.tm('text', '[Tin chữ]', NULL);
  END IF;
  u := CASE WHEN etl.url_ok(btrim(up_url)) THEN btrim(up_url)
            WHEN etl.url_ok(btrim(link)) THEN btrim(link)
            WHEN etl.url_ok(btrim(c)) THEN btrim(c) END;
  -- media mang một URL tệp
  IF t IN ('IMAGE', 'VIDEO', 'FILE', 'DOCUMENT', 'VOICE') AND u IS NOT NULL THEN
    p := jsonb_build_object('url', u);
    IF etl.url_ok(m->>'thumb') THEN p := p || jsonb_build_object('thumbnail_url', m->>'thumb'); END IF;
    IF t IN ('FILE', 'DOCUMENT') THEN
      x := etl.sach(coalesce(nullif(btrim(up_name), ''), nullif(btrim(title), ''), ''), 255, false);
      IF x <> '' THEN p := p || jsonb_build_object('file_name', x); END IF;
    ELSIF t = 'VOICE' THEN p := p || jsonb_build_object('file_name', 'Tin nhắn thoại');
    END IF;
    IF etl.so(m->>'FILE_SIZE') > 0 THEN p := p || jsonb_build_object('size_bytes', etl.so(m->>'FILE_SIZE')); END IF;
    IF t = 'VIDEO' AND etl.so(m->>'DURATION') > 0 THEN p := p || jsonb_build_object('duration_ms', etl.so(m->>'DURATION')); END IF;
    RETURN etl.tm(CASE t WHEN 'IMAGE' THEN 'image' WHEN 'VIDEO' THEN 'video' ELSE 'file' END,
            CASE WHEN la_url_hay_json THEN '' ELSE etl.cat_byte(c, 16384) END, p);
  END IF;
  IF t = 'LINK' AND u IS NOT NULL THEN
    p := jsonb_build_object('url', u);
    x := etl.sach(coalesce(nullif(btrim(title), ''), m->>'title', ''), 255, true);
    IF x <> '' THEN p := p || jsonb_build_object('title', x); END IF;
    x := etl.sach(coalesce(m->>'description', ''), 1024, true);
    IF x <> '' THEN p := p || jsonb_build_object('description', x); END IF;
    IF etl.url_ok(m->>'thumb') THEN p := p || jsonb_build_object('thumbnail_url', m->>'thumb'); END IF;
    -- quá trần 8128 byte: bỏ description, rồi thumbnail (như chat-crm)
    IF octet_length(p::text) > 8128 THEN p := p - 'description'; END IF;
    IF octet_length(p::text) > 8128 THEN p := p - 'thumbnail_url'; END IF;
    IF octet_length(p::text) <= 8128 THEN
      RETURN etl.tm('link', CASE WHEN la_url_hay_json THEN '' ELSE etl.cat_byte(c, 16384) END, p);
    END IF;
  END IF;
  IF t = 'CONTACT_CARD' THEN
    ph := coalesce(etl.so_dt(m->>'description'), etl.so_dt(c));
    IF ph IS NOT NULL THEN
      p := jsonb_build_object('phone', ph);
      x := etl.sach(coalesce(nullif(btrim(title), ''), m->>'title', ''), 255, false);
      IF x <> '' THEN p := p || jsonb_build_object('name', x); END IF;
      RETURN etl.tm('card', '', p);
    END IF;
  END IF;
  IF t = 'STICKER' AND etl.so(cj->>'sticker_id') > 0 THEN
    RETURN etl.tm('sticker', '', jsonb_build_object('sticker_id', etl.so(cj->>'sticker_id'),
            'sticker_category_id', greatest(coalesce(etl.so(cj->>'cat_id'), 0), 0),
            'sticker_type', greatest(coalesce(etl.so(cj->>'sticker_type'), 0), 0)));
  END IF;
  -- không có kiểu riêng (hoặc thiếu dữ liệu cho kiểu riêng) → tin chữ tóm tắt "[Nhãn] tiêu đề mô tả url"
  nhan := CASE
    WHEN t = 'CALL_TIME' THEN CASE m->>'action' WHEN 'recommened.misscall' THEN 'Cuộc gọi nhỡ' ELSE 'Cuộc gọi' END
    WHEN t = 'IMAGE' THEN 'Ảnh' WHEN t = 'VIDEO' THEN 'Video' WHEN t IN ('FILE', 'DOCUMENT') THEN 'Tệp'
    WHEN t = 'VOICE' THEN 'Tin nhắn thoại' WHEN t = 'LINK' THEN 'Liên kết' WHEN t = 'CONTACT_CARD' THEN 'Danh thiếp'
    WHEN t = 'STICKER' THEN 'Sticker' WHEN t = 'LOCATION' THEN 'Vị trí' WHEN t LIKE 'GROUP_POLL%' THEN 'Bình chọn'
    WHEN t = 'BANK_CARD' THEN 'Thẻ ngân hàng'
    ELSE 'Tin ' || etl.sach(t, 64, false) END;
  IF t <> 'BANK_CARD' THEN  -- thẻ ngân hàng: không chép số tài khoản/tên chủ thẻ (giảm dữ liệu nhạy cảm)
    FOREACH x IN ARRAY ARRAY[coalesce(nullif(btrim(title), ''), m->>'title'), m->>'description',
                             CASE WHEN NOT la_url_hay_json THEN c END] LOOP
      x := btrim(etl.sach(x, 1024, true));
      IF x <> '' AND NOT x = ANY(parts) THEN parts := parts || x; END IF;
    END LOOP;
    href := CASE WHEN etl.url_ok(m->>'href') THEN m->>'href' ELSE u END;
    IF href IS NOT NULL THEN parts := parts || href; END IF;
  END IF;
  RETURN etl.tm('text', etl.cat_byte(btrim('[' || nhan || '] ' || array_to_string(parts, ' ')), 16384), NULL);
END $$;

-- ---------- chỉ mục trên staging (chỉ để ETL chạy nhanh) ----------
CREATE INDEX ON legacy_src.zalo_workgpt_messages (conversation_id);
-- mốc nguồn: giờ ghi muộn nhất của bảng hội thoại cũ; dùng thay now() khi thiếu giờ, để dựng lại cho cùng kết quả
CREATE TABLE etl.moc_nguon AS SELECT max(updated_at) AT TIME ZONE 'UTC' AS moc FROM legacy_src.zalo_workgpt_conversation;
CREATE FUNCTION etl.moc() RETURNS timestamptz LANGUAGE sql STABLE AS $$ SELECT moc FROM etl.moc_nguon $$;
CREATE INDEX ON legacy_src.zalo_workgpt_messages (row_bot_id);
CREATE INDEX ON legacy_src.zalo_workgpt_group_detail (group_id);
CREATE INDEX ON legacy_src.zalo_workgpt_group_detail (user_id);
CREATE INDEX ON legacy_src.zalo_workgpt_user_chat (uid);
CREATE INDEX ON legacy_src.zalo_workgpt_account_and_bot (row_bot_id);

CREATE TABLE etl.doi_soat (
  bang text NOT NULL, legacy_id text NOT NULL,
  ket_cuc text NOT NULL CHECK (ket_cuc IN ('IMPORTED', 'MERGED', 'DUPLICATE_DROPPED', 'QUARANTINED')),
  ly_do text NOT NULL DEFAULT '', PRIMARY KEY (bang, legacy_id));

-- ========== A. bot → tenant (chủ bot), kênh, khoá connection ==========
CREATE TABLE etl.bot AS
SELECT b.id AS bot_id, b.name, b.avatar, coalesce(b.is_deleted, false) AS da_xoa, nullif(btrim(b.uid), '') AS uid,
       CASE lower(btrim(b.channel_type))
         WHEN 'zalo' THEN 'ZALO' WHEN 'messenger' THEN 'MESSENGER' WHEN 'whatsapp' THEN 'WHATSAPP'
         WHEN 'zalo_oa' THEN 'ZALO_OA' WHEN 'zalo_miniapp' THEN 'ZALO_MINIAPP' WHEN 'web' THEN 'WEB'
         WHEN 'line' THEN 'LINE' WHEN 'shopee' THEN 'SHOPEE' WHEN 'tiktok_shop' THEN 'TIKTOK_SHOP' WHEN 'kakaotalk' THEN 'KAKAOTALK'
       END AS provider_type,
       (SELECT a.customer_id FROM legacy_src.zalo_workgpt_account_and_bot a
         WHERE a.row_bot_id = b.id AND a.share_rule = 'admin' ORDER BY a.id LIMIT 1) AS owner
FROM legacy_src.zalo_workgpt_bot b;
ALTER TABLE etl.bot ADD COLUMN tenant_id text, ADD COLUMN khoa text;
UPDATE etl.bot SET tenant_id = 'lab-t' || owner, khoa = coalesce(uid, 'legacy-bot-' || bot_id)
WHERE provider_type IS NOT NULL AND owner IS NOT NULL;

CREATE TABLE etl.ket_noi AS
SELECT DISTINCT ON (tenant_id, provider_type, khoa) tenant_id, provider_type, khoa, owner, bot_id AS bot_dai_dien,
       bool_or(NOT da_xoa) OVER (PARTITION BY tenant_id, provider_type, khoa) AS bat
FROM etl.bot WHERE tenant_id IS NOT NULL
ORDER BY tenant_id, provider_type, khoa, da_xoa, (nullif(btrim(name), '') IS NULL), bot_id;

-- thành viên tenant: chủ + người được chia sẻ bot
CREATE TABLE etl.thanh_vien AS
SELECT DISTINCT tenant_id, owner AS customer_id FROM etl.ket_noi
UNION
SELECT DISTINCT b.tenant_id, a.customer_id
FROM legacy_src.zalo_workgpt_account_and_bot a JOIN etl.bot b ON b.bot_id = a.row_bot_id
WHERE b.tenant_id IS NOT NULL AND a.share_rule = 'share' AND a.customer_id IS NOT NULL;

INSERT INTO portal_users (sso_issuer, sso_subject, user_name, user_avatar_url, created_at, updated_at)
SELECT 'lab-import', 'legacy-customer-' || x.customer_id,
       left(coalesce(nullif(btrim(etl.sach(c.user_name, 400, false)), ''), 'Khách ' || x.customer_id), 100),
       CASE WHEN etl.url_ok(c.avatar) THEN c.avatar END,
       coalesce(etl.utc(c.created_at), etl.moc()), coalesce(etl.utc(c.created_at), etl.moc())
FROM (SELECT DISTINCT customer_id FROM etl.thanh_vien) x
LEFT JOIN legacy_src.zalo_workgpt_customer c ON c.id = x.customer_id
ORDER BY x.customer_id;

INSERT INTO portal_accounts (tenant_id, portal_user_id, account_name, account_status, created_at, updated_at)
SELECT t.tenant_id, u.id, u.user_name, CASE WHEN coalesce(c.deleted, false) THEN 2 ELSE 1 END, u.created_at, u.created_at
FROM etl.thanh_vien t
JOIN portal_users u ON u.sso_issuer = 'lab-import' AND u.sso_subject = 'legacy-customer-' || t.customer_id
LEFT JOIN legacy_src.zalo_workgpt_customer c ON c.id = t.customer_id
ORDER BY t.tenant_id, t.customer_id;

CREATE TABLE etl.tai_khoan AS
SELECT a.tenant_id, substr(u.sso_subject, length('legacy-customer-') + 1)::int AS customer_id, a.id AS account_id
FROM portal_accounts a JOIN portal_users u ON u.id = a.portal_user_id;

-- ========== B. namespace + connection (gộp bot trùng tài khoản), chia sẻ ==========
INSERT INTO provider_namespaces (tenant_id, provider_type, namespace_kind, namespace_external_key)
SELECT tenant_id, provider_type, 'account', khoa FROM etl.ket_noi ORDER BY tenant_id, provider_type, khoa;

INSERT INTO provider_connections (tenant_id, owner_portal_account_id, provider_namespace_id, connection_external_uid,
                                  connection_name, connection_avatar_url, connection_enabled)
SELECT k.tenant_id, tk.account_id, ns.id, k.khoa,
       left(coalesce(nullif(btrim(etl.sach(b.name, 400, false)), ''), 'Bot ' || k.bot_dai_dien), 100),
       CASE WHEN etl.url_ok(b.avatar) THEN b.avatar END, k.bat
FROM etl.ket_noi k
JOIN provider_namespaces ns ON (ns.tenant_id, ns.provider_type, ns.namespace_kind, ns.namespace_external_key) = (k.tenant_id, k.provider_type, 'account', k.khoa)
JOIN etl.tai_khoan tk ON (tk.tenant_id, tk.customer_id) = (k.tenant_id, k.owner)
JOIN legacy_src.zalo_workgpt_bot b ON b.id = k.bot_dai_dien
ORDER BY k.tenant_id, k.provider_type, k.khoa;

CREATE TABLE etl.bot_conn AS
SELECT b.bot_id, b.tenant_id, b.uid, b.provider_type, c.id AS connection_id, c.provider_namespace_id AS namespace_id,
       c.owner_portal_account_id AS owner_account
FROM etl.bot b
JOIN provider_namespaces ns ON (ns.tenant_id, ns.provider_type, ns.namespace_external_key) = (b.tenant_id, b.provider_type, b.khoa)
JOIN provider_connections c ON c.tenant_id = b.tenant_id AND c.provider_namespace_id = ns.id;
CREATE UNIQUE INDEX ON etl.bot_conn (bot_id);
-- uid bot → connection, chỉ khi duy nhất (dùng cho dòng thiếu row_bot_id)
CREATE TABLE etl.uid_conn AS
SELECT uid, min(connection_id) AS connection_id FROM etl.bot_conn WHERE uid IS NOT NULL
GROUP BY uid HAVING count(DISTINCT connection_id) = 1;
CREATE TABLE etl.conn AS
SELECT DISTINCT connection_id, tenant_id, namespace_id, provider_type, uid, owner_account FROM etl.bot_conn;
CREATE UNIQUE INDEX ON etl.conn (connection_id);

INSERT INTO provider_connection_shares (tenant_id, provider_connection_id, portal_account_id, share_can_view, share_can_send,
                                        share_can_edit_message, share_can_delete_message, share_conversation_scope)
SELECT bc.tenant_id, bc.connection_id, tk.account_id, true,
       bool_or(a.share_mode IN ('full_access', 'chat')), bool_or(a.share_mode = 'full_access'), bool_or(a.share_mode = 'full_access'),
       CASE WHEN bool_or(coalesce(a.conv_share_scope, 'all') <> 'custom') THEN 'ALL' ELSE 'SELECTED' END
FROM legacy_src.zalo_workgpt_account_and_bot a
JOIN etl.bot_conn bc ON bc.bot_id = a.row_bot_id
JOIN etl.tai_khoan tk ON (tk.tenant_id, tk.customer_id) = (bc.tenant_id, a.customer_id)
WHERE a.share_rule = 'share' AND tk.account_id <> bc.owner_account
GROUP BY bc.tenant_id, bc.connection_id, tk.account_id
ORDER BY bc.tenant_id, bc.connection_id, tk.account_id;

-- ========== C. room (hội thoại cũ ∪ nhóm ∪ room suy từ tin chưa gắn hội thoại) ==========
CREATE TABLE etl.phong_nguon AS
SELECT 'conv'::text AS nguon, c.id::bigint AS legacy_id, bc.connection_id,
       CASE c.type WHEN 'USER' THEN 1 WHEN 'GROUP' THEN 2 END AS loai, btrim(c.participant_id) AS khoa,
       etl.utc(c.created_at) AS tao_luc, c.unread, etl.utc(c.pinned_at) AS ghim_luc,
       CASE WHEN c.is_archived THEN coalesce(etl.utc(c.updated_at), etl.utc(c.created_at)) END AS luu_tru_luc
FROM legacy_src.zalo_workgpt_conversation c JOIN etl.bot_conn bc ON bc.bot_id = c.row_bot_id
UNION ALL
SELECT 'group', g.id, coalesce(bc.connection_id, uc.connection_id), 2, btrim(g.group_id), NULL, NULL, NULL, NULL
FROM legacy_src.zalo_workgpt_group g
LEFT JOIN etl.bot_conn bc ON bc.bot_id = g.row_bot_id
LEFT JOIN etl.uid_conn uc ON g.row_bot_id IS NULL AND uc.uid = btrim(g.bot_id)
UNION ALL
SELECT 'msg', m.id, bc.connection_id, CASE m.type WHEN 'USER' THEN 1 WHEN 'GROUP' THEN 2 END,
       btrim(CASE WHEN m.type = 'GROUP' THEN m.receiver_id WHEN m.sender_id = bc.uid THEN m.receiver_id ELSE m.sender_id END),
       etl.utc(m."time"), NULL, NULL, NULL
FROM legacy_src.zalo_workgpt_messages m JOIN etl.bot_conn bc ON bc.bot_id = m.row_bot_id
WHERE m.conversation_id IS NULL AND m.type IN ('USER', 'GROUP') AND bc.uid IS NOT NULL;
ALTER TABLE etl.phong_nguon ADD COLUMN hop_le boolean;
UPDATE etl.phong_nguon p SET hop_le = p.connection_id IS NOT NULL AND p.loai IS NOT NULL AND coalesce(p.khoa, '') <> ''
  AND length(p.khoa) <= 255 AND p.khoa IS DISTINCT FROM (SELECT uid FROM etl.conn WHERE connection_id = p.connection_id);

-- một room cho mỗi (connection, khoá); loại lấy theo hội thoại cũ trước
CREATE INDEX ON etl.phong_nguon (connection_id, khoa);
CREATE INDEX ON etl.phong_nguon (nguon, legacy_id);
ANALYZE etl.phong_nguon;
CREATE TABLE etl.phong_goc AS
SELECT DISTINCT ON (connection_id, khoa) connection_id, khoa, loai
FROM etl.phong_nguon WHERE hop_le ORDER BY connection_id, khoa, (nguon <> 'conv'), (nguon <> 'group'), legacy_id;

-- ========== D. liên hệ: (namespace của connection, uid) ==========
CREATE TABLE etl.lien_he_nguon AS
SELECT p.connection_id, p.khoa AS uid FROM etl.phong_goc p WHERE p.loai = 1
UNION
SELECT p.connection_id, btrim(d.user_id) FROM etl.phong_goc p
JOIN legacy_src.zalo_workgpt_group_detail d ON btrim(d.group_id) = p.khoa WHERE p.loai = 2
UNION
SELECT bc.connection_id, btrim(m.sender_id) FROM legacy_src.zalo_workgpt_messages m JOIN etl.bot_conn bc ON bc.bot_id = m.row_bot_id
UNION
SELECT bc.connection_id, btrim(r.user_id) FROM legacy_src.zalo_workgpt_message_reactions r
JOIN legacy_src.zalo_workgpt_messages m ON m.id = r.row_message_id JOIN etl.bot_conn bc ON bc.bot_id = m.row_bot_id
UNION
SELECT bc.connection_id, btrim(f.user_id) FROM legacy_src.zalo_workgpt_bot_connect_user f JOIN etl.bot_conn bc ON bc.bot_id = f.row_bot_id;
DELETE FROM etl.lien_he_nguon l USING etl.conn c
WHERE c.connection_id = l.connection_id AND (coalesce(l.uid, '') = '' OR length(l.uid) > 255 OR l.uid = c.uid);

INSERT INTO provider_contacts (tenant_id, provider_namespace_id, provider_type, provider_uid, provider_global_id, contact_name,
                               contact_avatar_url, contact_phone, contact_email, contact_gender, contact_birth_date)
SELECT x.tenant_id, x.namespace_id, x.provider_type, x.uid, nullif(btrim(u.global_id), ''),
       coalesce(nullif(btrim(etl.sach(u.name, 400, false)), ''), nullif(btrim(etl.sach(gd.user_name, 400, false)), ''), x.uid),
       CASE WHEN etl.url_ok(u.avatar) THEN u.avatar END, nullif(btrim(u.phone), ''), nullif(lower(btrim(u.email)), ''),
       CASE WHEN u.gender IN (0, 1, 2) THEN u.gender + 1 END, etl.ngay(u.dob)
FROM (SELECT DISTINCT c.tenant_id, c.namespace_id, c.provider_type, l.uid
      FROM etl.lien_he_nguon l JOIN etl.conn c ON c.connection_id = l.connection_id) x
LEFT JOIN legacy_src.zalo_workgpt_user_chat u ON u.uid = x.uid
LEFT JOIN LATERAL (SELECT d.user_name FROM legacy_src.zalo_workgpt_group_detail d
                   WHERE d.user_id = x.uid AND nullif(btrim(d.user_name), '') IS NOT NULL ORDER BY d.id LIMIT 1) gd ON true
ORDER BY x.tenant_id, x.namespace_id, x.uid;

CREATE TABLE etl.lien_he AS
SELECT c.connection_id, k.provider_uid AS uid, k.id AS contact_id
FROM etl.conn c JOIN provider_contacts k ON (k.tenant_id, k.provider_namespace_id) = (c.tenant_id, c.namespace_id);
CREATE UNIQUE INDEX ON etl.lien_he (connection_id, uid);
ANALYZE etl.lien_he;

-- ========== E. room, participant, cài đặt ==========
INSERT INTO conversations (tenant_id, provider_connection_id, conversation_external_key, conversation_type, conversation_name,
                           conversation_avatar_url, direct_peer_contact_id, created_at, updated_at)
SELECT c.tenant_id, p.connection_id, p.khoa, p.loai,
       CASE WHEN p.loai = 2 THEN nullif(btrim(etl.sach(g.name, 400, false)), '') END,
       CASE WHEN p.loai = 2 AND etl.url_ok(g.avatar) THEN g.avatar END,
       CASE WHEN p.loai = 1 THEN l.contact_id END,
       coalesce(t.tao_luc, etl.moc()), coalesce(t.tao_luc, etl.moc())
FROM etl.phong_goc p
JOIN etl.conn c ON c.connection_id = p.connection_id
LEFT JOIN etl.lien_he l ON p.loai = 1 AND (l.connection_id, l.uid) = (p.connection_id, p.khoa)
LEFT JOIN LATERAL (SELECT min(n.tao_luc) AS tao_luc FROM etl.phong_nguon n
                   WHERE n.hop_le AND (n.connection_id, n.khoa) = (p.connection_id, p.khoa)) t ON true
LEFT JOIN LATERAL (SELECT gg.name, gg.avatar FROM legacy_src.zalo_workgpt_group gg
                   LEFT JOIN etl.bot_conn bb ON bb.bot_id = gg.row_bot_id
                   WHERE p.loai = 2 AND btrim(gg.group_id) = p.khoa
                   ORDER BY (bb.connection_id IS DISTINCT FROM p.connection_id), gg.id LIMIT 1) g ON true
ORDER BY c.tenant_id, p.connection_id, p.khoa;

CREATE TABLE etl.phong AS
SELECT v.id AS room_id, v.tenant_id, v.provider_connection_id AS connection_id, v.conversation_external_key AS khoa,
       v.conversation_type AS loai, v.created_at AS tao_luc
FROM conversations v;
CREATE UNIQUE INDEX ON etl.phong (connection_id, khoa);
CREATE UNIQUE INDEX ON etl.phong (room_id);
ANALYZE etl.phong;
CREATE TABLE etl.phong_cu AS  -- hội thoại cũ → room
SELECT n.legacy_id, r.room_id FROM etl.phong_nguon n JOIN etl.phong r ON (r.connection_id, r.khoa) = (n.connection_id, n.khoa)
WHERE n.nguon = 'conv' AND n.hop_le;
CREATE UNIQUE INDEX ON etl.phong_cu (legacy_id);

-- participant CONNECTION cho mọi room
INSERT INTO conversation_participants (tenant_id, conversation_id, participant_kind, provider_connection_id, created_at, updated_at)
SELECT tenant_id, room_id, 'CONNECTION', connection_id, tao_luc, tao_luc FROM etl.phong ORDER BY room_id;
-- CONTACT: peer của room direct; thành viên nhóm (old_member = 1 là đã rời → không hoạt động)
CREATE TABLE etl.tv AS
SELECT r.room_id, r.tenant_id, l.contact_id, true AS dang_o
FROM etl.phong r JOIN etl.lien_he l ON (l.connection_id, l.uid) = (r.connection_id, r.khoa) WHERE r.loai = 1
UNION ALL
SELECT r.room_id, r.tenant_id, l.contact_id, coalesce(d.old_member, 0) = 0
FROM etl.phong r JOIN legacy_src.zalo_workgpt_group_detail d ON btrim(d.group_id) = r.khoa
JOIN etl.lien_he l ON (l.connection_id, l.uid) = (r.connection_id, btrim(d.user_id)) WHERE r.loai = 2;
INSERT INTO conversation_participants (tenant_id, conversation_id, participant_kind, provider_contact_id, participant_active, created_at, updated_at)
SELECT t.tenant_id, t.room_id, 'CONTACT', t.contact_id, bool_or(t.dang_o), min(r.tao_luc), min(r.tao_luc)
FROM etl.tv t JOIN etl.phong r ON r.room_id = t.room_id
GROUP BY t.tenant_id, t.room_id, t.contact_id ORDER BY t.room_id, t.contact_id;

-- ========== F. tin nhắn ==========
CREATE TABLE etl.tin AS
SELECT m.id::bigint AS legacy_id, r.room_id, r.tenant_id, r.connection_id, c.uid AS bot_uid, btrim(m.sender_id) AS sender_id,
       (c.uid IS NOT NULL AND btrim(m.sender_id) = c.uid) AS cua_minh,
       coalesce(nullif(btrim(m.message_id), ''), 'legacy-msg-' || m.id) AS khoa,
       etl.utc(m."time") AS gio_goc, coalesce(m.undo, 0) <> 0 AS thu_hoi, coalesce(m.deleted, 0) <> 0 AS an,
       coalesce(m.is_portal, false) AS tu_portal, m.customer_id, m.replyid,
       m.msg_type, m.content, m.link, m.msg_title, m.metadata, up.url AS up_url, up.file_name AS up_name,
       true AS giu, ''::text AS ly_do_bo, 0 AS thu_tu
FROM legacy_src.zalo_workgpt_messages m
JOIN etl.bot_conn bc ON bc.bot_id = m.row_bot_id
JOIN etl.conn c ON c.connection_id = bc.connection_id
LEFT JOIN etl.phong_cu pc ON pc.legacy_id = m.conversation_id
LEFT JOIN etl.phong rr ON m.conversation_id IS NULL AND m.type IN ('USER', 'GROUP') AND c.uid IS NOT NULL
     AND (rr.connection_id, rr.khoa) = (bc.connection_id, btrim(CASE WHEN m.type = 'GROUP' THEN m.receiver_id
                                                                     WHEN m.sender_id = c.uid THEN m.receiver_id ELSE m.sender_id END))
JOIN etl.phong r ON r.room_id = coalesce(pc.room_id, rr.room_id)
LEFT JOIN legacy_src.zalo_workgpt_google_storage_upload up ON up.id = m.attachment_id;
CREATE UNIQUE INDEX ON etl.tin (legacy_id);
ANALYZE etl.tin;
-- tin khách không xác định được người gửi (uid rỗng / quá dài) → cách ly, KHÔNG để JOIN lặng lẽ bỏ
UPDATE etl.tin t SET giu = false, ly_do_bo = 'khong_xac_dinh_nguoi_gui'
WHERE NOT t.cua_minh AND NOT EXISTS (SELECT 1 FROM etl.lien_he l WHERE (l.connection_id, l.uid) = (t.connection_id, t.sender_id));
-- khoá trùng trong cùng (room, hướng): bản y hệt bỏ; khác nội dung giữ với khoá "#dupN"
UPDATE etl.tin t SET thu_tu = x.n FROM (
  SELECT legacy_id, row_number() OVER (PARTITION BY room_id, cua_minh, khoa ORDER BY legacy_id) AS n FROM etl.tin WHERE giu) x
WHERE x.legacy_id = t.legacy_id;
UPDATE etl.tin t SET giu = false, ly_do_bo = 'trung_y_het'
FROM etl.tin f
WHERE t.thu_tu > 1 AND f.thu_tu = 1 AND (f.room_id, f.cua_minh, f.khoa) = (t.room_id, t.cua_minh, t.khoa)
  AND f.sender_id IS NOT DISTINCT FROM t.sender_id AND f.gio_goc IS NOT DISTINCT FROM t.gio_goc
  AND f.msg_type IS NOT DISTINCT FROM t.msg_type AND md5(coalesce(f.content, '')) = md5(coalesce(t.content, ''))
  AND f.link IS NOT DISTINCT FROM t.link AND f.thu_hoi = t.thu_hoi;
UPDATE etl.tin SET khoa = khoa || '#dup' || (thu_tu - 1) WHERE giu AND thu_tu > 1;
UPDATE etl.tin SET giu = false, ly_do_bo = 'khoa_qua_dai' WHERE giu AND length(khoa) > 255;
-- giờ gửi thiếu: lấy giờ tin trước (theo id) trong room, rồi tin sau, rồi giờ mở room
ALTER TABLE etl.tin ADD COLUMN gio timestamptz;
UPDATE etl.tin t SET gio = coalesce(t.gio_goc, x.truoc, x.sau, r.tao_luc)
FROM (SELECT legacy_id,
             max(gio_goc) OVER (PARTITION BY room_id ORDER BY legacy_id ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) AS truoc,
             min(gio_goc) OVER (PARTITION BY room_id ORDER BY legacy_id ROWS BETWEEN 1 FOLLOWING AND UNBOUNDED FOLLOWING) AS sau
      FROM etl.tin WHERE giu) x, etl.phong r
WHERE x.legacy_id = t.legacy_id AND r.room_id = t.room_id;
ALTER TABLE etl.tin ADD COLUMN moi etl.tin_moi;
UPDATE etl.tin SET moi = etl.chuyen_tin(msg_type, content, link, msg_title, metadata, up_url, up_name) WHERE giu;

-- cảm xúc: đích = row_message_id (tin đã giữ); mỗi (tin, người thả) giữ bản mới nhất
CREATE TABLE etl.cam_xuc AS
SELECT r.id::bigint AS legacy_id, t.legacy_id AS tin_legacy, t.room_id, t.tenant_id, t.connection_id,
       (coalesce(r.is_self, false) OR btrim(r.user_id) = t.bot_uid) AS cua_minh, btrim(r.user_id) AS uid,
       coalesce(etl.utc(r.updated_at), etl.utc(r.created_at), t.gio) AS luc, r.icon, r.rtype,
       coalesce(nullif(btrim(r.last_action_id), ''), 'legacy-reaction-' || r.id) AS khoa_su_kien,
       true AS giu, ''::text AS ly_do_bo
FROM legacy_src.zalo_workgpt_message_reactions r JOIN etl.tin t ON t.legacy_id = r.row_message_id AND t.giu;
UPDATE etl.cam_xuc c SET giu = false, ly_do_bo = 'khong_xac_dinh_nguoi_tha'
WHERE NOT c.cua_minh AND NOT EXISTS (SELECT 1 FROM etl.lien_he l WHERE (l.connection_id, l.uid) = (c.connection_id, c.uid));
UPDATE etl.cam_xuc c SET giu = false, ly_do_bo = 'thay_bang_ban_moi_hon' FROM (
  SELECT legacy_id, row_number() OVER (PARTITION BY tin_legacy, cua_minh, CASE WHEN cua_minh THEN '' ELSE uid END
                                       ORDER BY luc DESC, legacy_id DESC) AS n FROM etl.cam_xuc WHERE giu) x
WHERE x.legacy_id = c.legacy_id AND x.n > 1;

-- người gửi/thả chưa là participant của room → thêm participant CONTACT không hoạt động (như thành viên đã rời)
CREATE TABLE etl.thieu_tv AS
SELECT DISTINCT t.room_id, t.tenant_id, l.contact_id FROM etl.tin t
JOIN etl.lien_he l ON (l.connection_id, l.uid) = (t.connection_id, t.sender_id) WHERE t.giu AND NOT t.cua_minh
UNION
SELECT DISTINCT c.room_id, c.tenant_id, l.contact_id FROM etl.cam_xuc c
JOIN etl.lien_he l ON (l.connection_id, l.uid) = (c.connection_id, c.uid) WHERE c.giu AND NOT c.cua_minh;
INSERT INTO conversation_participants (tenant_id, conversation_id, participant_kind, provider_contact_id, participant_active, created_at, updated_at)
SELECT x.tenant_id, x.room_id, 'CONTACT', x.contact_id, false, r.tao_luc, r.tao_luc
FROM etl.thieu_tv x JOIN etl.phong r ON r.room_id = x.room_id
WHERE NOT EXISTS (SELECT 1 FROM conversation_participants p WHERE p.tenant_id = x.tenant_id AND p.conversation_id = x.room_id
                    AND p.participant_kind = 'CONTACT' AND p.provider_contact_id = x.contact_id)
ORDER BY x.room_id, x.contact_id;
-- participant của người gửi / người thả (CONNECTION cho chính tài khoản)
ALTER TABLE etl.tin ADD COLUMN nguoi_gui bigint;
UPDATE etl.tin t SET nguoi_gui = p.id FROM conversation_participants p
WHERE t.giu AND t.cua_minh AND p.tenant_id = t.tenant_id AND p.conversation_id = t.room_id AND p.participant_kind = 'CONNECTION';
UPDATE etl.tin t SET nguoi_gui = p.id FROM etl.lien_he l, conversation_participants p
WHERE t.giu AND NOT t.cua_minh AND (l.connection_id, l.uid) = (t.connection_id, t.sender_id)
  AND p.tenant_id = t.tenant_id AND p.conversation_id = t.room_id AND p.participant_kind = 'CONTACT' AND p.provider_contact_id = l.contact_id;
ALTER TABLE etl.cam_xuc ADD COLUMN nguoi_tha bigint, ADD COLUMN ma text;
UPDATE etl.cam_xuc c SET nguoi_tha = p.id FROM conversation_participants p
WHERE c.giu AND c.cua_minh AND p.tenant_id = c.tenant_id AND p.conversation_id = c.room_id AND p.participant_kind = 'CONNECTION';
UPDATE etl.cam_xuc c SET nguoi_tha = p.id FROM etl.lien_he l, conversation_participants p
WHERE c.giu AND NOT c.cua_minh AND (l.connection_id, l.uid) = (c.connection_id, c.uid)
  AND p.tenant_id = c.tenant_id AND p.conversation_id = c.room_id AND p.participant_kind = 'CONTACT' AND p.provider_contact_id = l.contact_id;
-- mã cảm xúc như normalizeReaction của chat-crm (zalo/client.go:478-499; hằng icon của SDK model/reaction.go)
UPDATE etl.cam_xuc SET ma = CASE
    WHEN coalesce(btrim(icon), '') = '' AND rtype = -1 THEN NULL
    WHEN btrim(icon) = '/-heart' THEN 'heart' WHEN btrim(icon) = '/-strong' THEN 'like' WHEN btrim(icon) = ':>' THEN 'haha'
    WHEN btrim(icon) = ':o' THEN 'wow' WHEN btrim(icon) = ':-((' THEN 'cry' WHEN btrim(icon) = ':-h' THEN 'angry'
    WHEN rtype >= 0 THEN 'zalo:' || rtype END
WHERE giu;

-- dòng thời gian mỗi room → seq chung (CONVERSATION_CREATED luôn là seq 1)
CREATE TABLE etl.su_kien AS
SELECT u.*, row_number() OVER (PARTITION BY room_id ORDER BY hang, luc, phu, cx_legacy NULLS FIRST) AS seq
FROM (SELECT room_id, tenant_id, 0 AS hang, tao_luc AS luc, 0::bigint AS phu, 'CONVERSATION_CREATED'::text AS kieu,
             NULL::bigint AS tin_legacy, NULL::bigint AS cx_legacy FROM etl.phong
      UNION ALL
      SELECT room_id, tenant_id, 1, gio, legacy_id * 4, 'MESSAGE_CREATED', legacy_id, NULL FROM etl.tin WHERE giu
      UNION ALL
      SELECT room_id, tenant_id, 1, gio, legacy_id * 4 + 1, 'MESSAGE_DELETED', legacy_id, NULL FROM etl.tin WHERE giu AND thu_hoi
      UNION ALL
      SELECT c.room_id, c.tenant_id, 1, greatest(c.luc, t.gio), t.legacy_id * 4 + 2, 'REACTION_UPDATED', t.legacy_id, c.legacy_id
      FROM etl.cam_xuc c JOIN etl.tin t ON t.legacy_id = c.tin_legacy WHERE c.giu) u;
ALTER TABLE etl.tin ADD COLUMN seq bigint;
UPDATE etl.tin t SET seq = s.seq FROM etl.su_kien s WHERE s.kieu = 'MESSAGE_CREATED' AND s.tin_legacy = t.legacy_id;

-- tài khoản gửi từ portal: chỉ khi customer là thành viên tenant đó
ALTER TABLE etl.tin ADD COLUMN gui_boi bigint;
UPDATE etl.tin t SET gui_boi = tk.account_id FROM etl.tai_khoan tk
WHERE t.giu AND t.cua_minh AND t.tu_portal AND (tk.tenant_id, tk.customer_id) = (t.tenant_id, t.customer_id);

UPDATE conversations v SET conversation_latest_seq = x.mx FROM (
  SELECT room_id, max(seq) AS mx FROM etl.su_kien GROUP BY room_id) x WHERE v.id = x.room_id;

INSERT INTO messages (tenant_id, conversation_id, message_seq, sender_participant_id, sent_by_portal_account_id, message_content,
                      message_content_type, message_payload, message_reply_to_seq, message_status, message_sent_at,
                      message_ingested_at, created_at, updated_at)
SELECT t.tenant_id, t.room_id, t.seq, t.nguoi_gui, t.gui_boi,
       CASE WHEN t.thu_hoi THEN '' ELSE (t.moi).noi_dung END, (t.moi).loai,
       CASE WHEN t.thu_hoi THEN NULL ELSE (t.moi).payload END,
       q.seq, CASE WHEN t.thu_hoi THEN 2 ELSE 1 END, t.gio, t.gio, t.gio, t.gio
FROM etl.tin t
LEFT JOIN etl.tin q ON q.legacy_id = t.replyid AND q.giu AND q.room_id = t.room_id AND q.seq < t.seq
WHERE t.giu
ORDER BY t.room_id, t.seq;

-- khoá ingestion: INBOUND (khách) / ECHO (chính tài khoản), thêm OUTBOUND cho tin gửi từ portal
INSERT INTO message_ingestion_keys (tenant_id, provider_connection_id, conversation_id, ingestion_direction, ingestion_key,
                                    ingestion_request_fingerprint, message_id, created_at, updated_at)
SELECT t.tenant_id, t.connection_id, t.room_id, k.huong, k.khoa, 'legacy-import', m.id, t.gio, t.gio
FROM etl.tin t
JOIN messages m ON (m.tenant_id, m.conversation_id, m.message_seq) = (t.tenant_id, t.room_id, t.seq)
CROSS JOIN LATERAL (SELECT CASE WHEN t.cua_minh THEN 'ECHO' ELSE 'INBOUND' END AS huong, t.khoa AS khoa
                    UNION ALL
                    SELECT 'OUTBOUND', t.gui_boi || ':legacy-' || t.legacy_id WHERE t.gui_boi IS NOT NULL) k
WHERE t.giu
ORDER BY t.room_id, t.seq, k.huong;

-- tin ẩn phía CRM (cờ deleted của hệ cũ)
INSERT INTO conversation_hidden_messages (tenant_id, conversation_id, message_seq, created_at, updated_at)
SELECT tenant_id, room_id, seq, gio, gio FROM etl.tin WHERE giu AND an ORDER BY room_id, seq;

-- cảm xúc hiện hành
INSERT INTO message_reactions (tenant_id, conversation_id, message_id, reactor_participant_id, reaction_code, reaction_source_at,
                               reaction_event_key, created_at, updated_at)
SELECT c.tenant_id, c.room_id, m.id, c.nguoi_tha, c.ma, c.luc, left(c.khoa_su_kien, 255), c.luc, c.luc
FROM etl.cam_xuc c JOIN etl.tin t ON t.legacy_id = c.tin_legacy
JOIN messages m ON (m.tenant_id, m.conversation_id, m.message_seq) = (t.tenant_id, t.room_id, t.seq)
WHERE c.giu
ORDER BY c.room_id, t.seq, c.nguoi_tha;

-- sự kiện (outbox): đánh dấu đã phát (event_published_at) vì lab không chạy relay Kafka
INSERT INTO conversation_events (tenant_id, conversation_id, event_seq, event_type, event_target_message_seq, event_actor_account_id,
                                 event_payload, event_epoch, event_published_at, created_at, updated_at)
SELECT s.tenant_id, s.room_id, s.seq, s.kieu,
       CASE WHEN s.kieu = 'CONVERSATION_CREATED' THEN NULL ELSE t.seq END, c.owner_account,
       CASE s.kieu WHEN 'CONVERSATION_CREATED' THEN jsonb_build_object('conversation_id', s.room_id)
                   WHEN 'REACTION_UPDATED' THEN jsonb_build_object('reactor_participant_id', x.nguoi_tha::text, 'reaction_code', x.ma)
                   ELSE '{}'::jsonb END,
       (SELECT timeline_epoch FROM timeline_state WHERE scope_key), s.luc, s.luc, s.luc
FROM etl.su_kien s
JOIN etl.phong r ON r.room_id = s.room_id JOIN etl.conn c ON c.connection_id = r.connection_id
LEFT JOIN etl.tin t ON t.legacy_id = s.tin_legacy
LEFT JOIN etl.cam_xuc x ON x.legacy_id = s.cx_legacy
ORDER BY s.room_id, s.seq;

-- ========== G. cài đặt, trạng thái đọc, số thành viên, tag, chia sẻ theo room ==========
INSERT INTO conversation_settings (tenant_id, conversation_id, setting_pinned_at, setting_archived_at, setting_ai_reply, created_at, updated_at)
SELECT r.tenant_id, r.room_id, x.ghim, x.luu_tru, coalesce(ai.bat, false), r.tao_luc, r.tao_luc
FROM etl.phong r
LEFT JOIN LATERAL (SELECT max(n.ghim_luc) AS ghim, max(n.luu_tru_luc) AS luu_tru FROM etl.phong_nguon n
                   WHERE n.nguon = 'conv' AND n.hop_le AND (n.connection_id, n.khoa) = (r.connection_id, r.khoa)) x ON true
LEFT JOIN LATERAL (SELECT bool_or(s.status_reply AND NOT coalesce(s.is_deleted, false)) AS bat
                   FROM legacy_src.zalo_workgpt_setting_bot_reply_group s
                   JOIN etl.conn c ON c.connection_id = r.connection_id AND c.uid = btrim(s.bot_id)
                   WHERE r.loai = 2 AND btrim(s.group_id) = r.khoa) ai ON true
ORDER BY r.room_id;

-- đã đọc: unread cũ = N → mốc đọc ngay trước tin khách thứ N tính từ cuối; không có số → đã đọc hết
INSERT INTO conversation_read_state (tenant_id, conversation_id, read_seq, seen_seq, created_at, updated_at)
SELECT r.tenant_id, r.room_id, coalesce(m.moc, v.conversation_latest_seq), coalesce(m.moc, v.conversation_latest_seq), r.tao_luc, r.tao_luc
FROM etl.phong r JOIN conversations v ON v.id = r.room_id
LEFT JOIN LATERAL (SELECT max(n.unread) AS n FROM etl.phong_nguon n
                   WHERE n.nguon = 'conv' AND n.hop_le AND (n.connection_id, n.khoa) = (r.connection_id, r.khoa)) u ON true
LEFT JOIN LATERAL (SELECT coalesce((SELECT x.message_seq - 1 FROM messages x
                     JOIN conversation_participants xp ON xp.id = x.sender_participant_id AND xp.participant_kind = 'CONTACT'
                     WHERE x.tenant_id = r.tenant_id AND x.conversation_id = r.room_id AND x.message_status = 1
                     ORDER BY x.message_seq DESC OFFSET greatest(u.n - 1, 0) LIMIT 1), 0) AS moc
                   WHERE u.n > 0) m ON true
ORDER BY r.room_id;

UPDATE conversations v SET conversation_member_count = x.n FROM (
  SELECT conversation_id, count(*) FILTER (WHERE participant_active) AS n FROM conversation_participants GROUP BY 1) x
WHERE v.id = x.conversation_id;

-- tag: gộp theo (tenant, tên); màu không phải hex → mặc định của chat-crm
CREATE TABLE etl.tag_nguon AS
SELECT tg.id AS legacy_id, coalesce(bc.connection_id, uc.connection_id) AS connection_id,
       left(btrim(etl.sach(tg.tag_name, 400, false)), 80) AS ten,
       CASE WHEN btrim(tg.color) ~ '^#[0-9A-Fa-f]{6}$' THEN btrim(tg.color) END AS mau
FROM legacy_src.zalo_workgpt_tag tg
LEFT JOIN etl.bot_conn bc ON bc.bot_id = tg.row_bot_id
LEFT JOIN etl.uid_conn uc ON tg.row_bot_id IS NULL AND uc.uid = btrim(tg.botid);
INSERT INTO tags (tenant_id, tag_name, tag_color)
SELECT DISTINCT ON (c.tenant_id, t.ten) c.tenant_id, t.ten, coalesce(t.mau, '#888888')
FROM etl.tag_nguon t JOIN etl.conn c ON c.connection_id = t.connection_id
WHERE t.ten <> '' ORDER BY c.tenant_id, t.ten, t.legacy_id;
CREATE TABLE etl.tag_room AS
SELECT tu.id AS legacy_id, tg.id AS tag_id, r.room_id, r.tenant_id
FROM legacy_src.zalo_workgpt_tag_user tu
JOIN etl.tag_nguon t ON t.legacy_id = tu.tag_id
JOIN etl.conn c ON c.connection_id = t.connection_id
JOIN tags tg ON (tg.tenant_id, tg.tag_name) = (c.tenant_id, t.ten) AND tg.deleted_at IS NULL
LEFT JOIN legacy_src.zalo_workgpt_user_chat u ON u.id = tu.row_user_id
LEFT JOIN legacy_src.zalo_workgpt_group g ON g.id = tu.row_group_id
JOIN etl.phong r ON r.connection_id = t.connection_id
     AND r.khoa = btrim(coalesce(CASE WHEN tu.row_group_id IS NOT NULL THEN g.group_id ELSE u.uid END, tu.entity_id));
INSERT INTO conversation_tags (tenant_id, conversation_id, tag_id)
SELECT DISTINCT tenant_id, room_id, tag_id FROM etl.tag_room ORDER BY room_id, tag_id;

-- quyền xem theo room (chia sẻ phạm vi SELECTED)
INSERT INTO provider_share_conversations (tenant_id, provider_connection_id, portal_account_id, conversation_id)
SELECT DISTINCT s.tenant_id, s.provider_connection_id, s.portal_account_id, pc.room_id
FROM legacy_src.conv_permission cp
JOIN etl.bot_conn bc ON bc.bot_id = cp.row_bot_id
JOIN etl.tai_khoan tk ON (tk.tenant_id, tk.customer_id) = (bc.tenant_id, cp.customer_id)
JOIN provider_connection_shares s ON (s.tenant_id, s.provider_connection_id, s.portal_account_id) = (bc.tenant_id, bc.connection_id, tk.account_id)
     AND s.share_conversation_scope = 'SELECTED'
JOIN etl.phong_cu pc ON pc.legacy_id = cp.conversation_id
JOIN etl.phong rp ON rp.room_id = pc.room_id AND rp.connection_id = bc.connection_id
ORDER BY 1, 2, 3, 4;

-- ========== H. inbox: đúng luật chiếu của chat-crm (chat_inbox_repository.go:316-360, :34-55) ==========
INSERT INTO conversation_inbox (tenant_id, conversation_id, provider_connection_id, inbox_activity_at)
SELECT tenant_id, id, provider_connection_id, created_at FROM conversations ORDER BY id;
WITH newest AS (SELECT tenant_id, conversation_id, max(message_sent_at) AS sent_at FROM messages GROUP BY 1, 2),
pick AS (SELECT DISTINCT ON (m.tenant_id, m.conversation_id) m.*
         FROM messages m JOIN newest n ON (n.tenant_id, n.conversation_id) = (m.tenant_id, m.conversation_id)
         WHERE m.message_sent_at >= n.sent_at - interval '60 seconds'
         ORDER BY m.tenant_id, m.conversation_id, m.message_seq DESC)
UPDATE conversation_inbox h
SET last_message_id = p.id, last_message_seq = p.message_seq, last_sender_id = p.sender_participant_id,
    last_message_preview = CASE WHEN p.message_status = 2 THEN '' ELSE left(p.message_content, 120) END,
    last_message_type = p.message_content_type, last_message_at = p.message_sent_at,
    inbox_activity_at = GREATEST(h.inbox_activity_at, p.message_ingested_at),
    last_message_deleted = p.message_status = 2, last_event_seq = v.conversation_latest_seq
FROM pick p JOIN conversations v ON (v.tenant_id, v.id) = (p.tenant_id, p.conversation_id)
WHERE (h.tenant_id, h.conversation_id) = (p.tenant_id, p.conversation_id);
-- gương pinned/unread: chép nguyên câu refreshAllInboxMirrorsSQL của chat-crm
UPDATE conversation_inbox h
SET inbox_pinned = want.pinned, inbox_unread = want.unread
FROM (SELECT v.tenant_id, v.id, st.setting_pinned_at IS NOT NULL AS pinned,
       EXISTS (SELECT 1 FROM messages x
    JOIN conversation_participants xp ON (xp.tenant_id, xp.conversation_id, xp.id) = (x.tenant_id, x.conversation_id, x.sender_participant_id)
    WHERE x.tenant_id = v.tenant_id
      AND x.conversation_id = v.id
      AND x.message_seq > GREATEST(s.read_seq, s.read_baseline_seq, s.clear_before_seq)
      AND x.message_status = 1
      AND xp.participant_kind = 'CONTACT'
      AND NOT EXISTS (SELECT 1 FROM conversation_hidden_messages hh
            WHERE hh.tenant_id = x.tenant_id AND hh.conversation_id = x.conversation_id AND hh.message_seq = x.message_seq)
      AND NOT EXISTS (SELECT 1 FROM conversation_hidden_ranges hh
            WHERE hh.tenant_id = x.tenant_id AND hh.conversation_id = x.conversation_id AND hh.hidden_seq_range @> x.message_seq)) AS unread
FROM conversations v
JOIN conversation_read_state s ON (s.tenant_id, s.conversation_id) = (v.tenant_id, v.id)
JOIN conversation_settings st ON (st.tenant_id, st.conversation_id) = (v.tenant_id, v.id)) want
WHERE (h.tenant_id, h.conversation_id) = (want.tenant_id, want.id)
  AND (h.inbox_pinned, h.inbox_unread) IS DISTINCT FROM (want.pinned, want.unread);

COMMIT;
