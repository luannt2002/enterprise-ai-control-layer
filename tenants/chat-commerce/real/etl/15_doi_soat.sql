-- Đối soát: mỗi dòng nguồn trong phạm vi nhận ĐÚNG MỘT kết cục (PK của etl.doi_soat chặn trùng), rồi gộp vào lab_import_report.
-- Chạy sau 10_etl_loi.sql trên cùng DB build. Bảng tra cứu (google_storage_upload: chỉ để lấy URL media) không thuộc phạm vi.
\set ON_ERROR_STOP on
BEGIN;
TRUNCATE etl.doi_soat;
-- mã thật của mọi bảng nguồn có cột id (cổng D08 so với bảng này)
DROP TABLE IF EXISTS etl.nguon_id;
CREATE TABLE etl.nguon_id (bang text NOT NULL, legacy_id text NOT NULL, PRIMARY KEY (bang, legacy_id));
DO $$ DECLARE t text; BEGIN
  FOR t IN SELECT c.table_name FROM information_schema.columns c WHERE c.table_schema = 'legacy_src' AND c.column_name = 'id' ORDER BY 1 LOOP
    EXECUTE format('INSERT INTO etl.nguon_id SELECT %L, id::text FROM legacy_src.%I', t, t);
  END LOOP;
END $$;

-- bot
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_bot', b.bot_id::text,
  CASE WHEN b.provider_type IS NULL OR b.owner IS NULL THEN 'QUARANTINED'
       WHEN b.bot_id IN (SELECT bot_dai_dien FROM etl.ket_noi) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN b.provider_type IS NULL THEN 'kenh_khong_ho_tro' WHEN b.owner IS NULL THEN 'bot_khong_chu'
       WHEN b.bot_id IN (SELECT bot_dai_dien FROM etl.ket_noi) THEN '' ELSE 'gop_cung_tai_khoan' END
FROM etl.bot b;

-- account_and_bot: dòng chủ = chủ connection; dòng chia sẻ = provider_connection_shares
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_account_and_bot', a.id::text,
  CASE WHEN bc.bot_id IS NULL THEN 'QUARANTINED'
       WHEN a.share_rule = 'admin' THEN CASE WHEN a.row_bot_id IN (SELECT bot_dai_dien FROM etl.ket_noi) THEN 'IMPORTED' ELSE 'MERGED' END
       WHEN a.share_rule = 'share' AND tk.account_id = bc.owner_account THEN 'MERGED'
       WHEN a.share_rule = 'share' AND s.provider_connection_id IS NOT NULL THEN
            CASE WHEN a.id = min(a.id) OVER (PARTITION BY bc.connection_id, tk.account_id) THEN 'IMPORTED' ELSE 'MERGED' END
       ELSE 'QUARANTINED' END,
  CASE WHEN bc.bot_id IS NULL THEN 'bot_bi_loai'
       WHEN a.share_rule = 'admin' THEN CASE WHEN a.row_bot_id IN (SELECT bot_dai_dien FROM etl.ket_noi) THEN '' ELSE 'gop_cung_tai_khoan' END
       WHEN a.share_rule = 'share' AND tk.account_id = bc.owner_account THEN 'trung_chu'
       WHEN a.share_rule = 'share' AND s.provider_connection_id IS NOT NULL THEN
            CASE WHEN a.id = min(a.id) OVER (PARTITION BY bc.connection_id, tk.account_id) THEN '' ELSE 'gop_cung_connection' END
       ELSE 'vai_khong_ro' END
FROM legacy_src.zalo_workgpt_account_and_bot a
LEFT JOIN etl.bot_conn bc ON bc.bot_id = a.row_bot_id
LEFT JOIN etl.tai_khoan tk ON (tk.tenant_id, tk.customer_id) = (bc.tenant_id, a.customer_id)
LEFT JOIN provider_connection_shares s ON (s.tenant_id, s.provider_connection_id, s.portal_account_id) = (bc.tenant_id, bc.connection_id, tk.account_id);

-- conv_permission
INSERT INTO etl.doi_soat
SELECT 'conv_permission', cp.id::text, CASE WHEN x.ok THEN 'IMPORTED' ELSE 'QUARANTINED' END, CASE WHEN x.ok THEN '' ELSE 'khong_co_chia_se_theo_room' END
FROM legacy_src.conv_permission cp
LEFT JOIN LATERAL (SELECT true AS ok FROM etl.bot_conn bc
  JOIN etl.tai_khoan tk ON (tk.tenant_id, tk.customer_id) = (bc.tenant_id, cp.customer_id)
  JOIN etl.phong_cu pc ON pc.legacy_id = cp.conversation_id
  JOIN provider_share_conversations sc ON (sc.tenant_id, sc.provider_connection_id, sc.portal_account_id, sc.conversation_id) = (bc.tenant_id, bc.connection_id, tk.account_id, pc.room_id)
  WHERE bc.bot_id = cp.row_bot_id LIMIT 1) x ON true;

-- khách hàng (người dùng portal của hệ cũ)
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_customer', c.id::text,
  CASE WHEN EXISTS (SELECT 1 FROM etl.thanh_vien t WHERE t.customer_id = c.id) THEN 'IMPORTED' ELSE 'QUARANTINED' END,
  CASE WHEN EXISTS (SELECT 1 FROM etl.thanh_vien t WHERE t.customer_id = c.id) THEN '' ELSE 'khong_co_quyen_tren_bot_nao' END
FROM legacy_src.zalo_workgpt_customer c;

-- hồ sơ khách chat: theo uid, tách thành contact mỗi namespace
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_user_chat', u.id::text,
  CASE WHEN EXISTS (SELECT 1 FROM provider_contacts k WHERE k.provider_uid = u.uid) THEN 'IMPORTED' ELSE 'QUARANTINED' END,
  CASE WHEN EXISTS (SELECT 1 FROM provider_contacts k WHERE k.provider_uid = u.uid) THEN '' ELSE 'khong_xuat_hien_o_ket_noi_nao' END
FROM legacy_src.zalo_workgpt_user_chat u;

-- bạn bè của bot → contact của connection
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_bot_connect_user', f.id::text,
  CASE WHEN bc.bot_id IS NULL THEN 'QUARANTINED' WHEN l.contact_id IS NULL THEN 'QUARANTINED'
       WHEN f.id = min(f.id) OVER (PARTITION BY l.contact_id) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN bc.bot_id IS NULL THEN CASE WHEN f.row_bot_id IS NULL THEN 'thieu_row_bot_id' ELSE 'bot_bi_loai' END
       WHEN l.contact_id IS NULL THEN 'uid_khong_hop_le'
       WHEN f.id = min(f.id) OVER (PARTITION BY l.contact_id) THEN '' ELSE 'trung_contact' END
FROM legacy_src.zalo_workgpt_bot_connect_user f
LEFT JOIN etl.bot_conn bc ON bc.bot_id = f.row_bot_id
LEFT JOIN etl.lien_he l ON (l.connection_id, l.uid) = (bc.connection_id, btrim(f.user_id));

-- hội thoại cũ
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_conversation', c.id::text,
  CASE WHEN n.legacy_id IS NULL THEN 'QUARANTINED' WHEN NOT n.hop_le THEN 'QUARANTINED'
       WHEN c.id = min(c.id) FILTER (WHERE n.hop_le) OVER (PARTITION BY n.connection_id, n.khoa) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN n.legacy_id IS NULL THEN 'bot_bi_loai' WHEN NOT n.hop_le THEN 'khoa_khong_hop_le'
       WHEN c.id = min(c.id) FILTER (WHERE n.hop_le) OVER (PARTITION BY n.connection_id, n.khoa) THEN '' ELSE 'gop_room' END
FROM legacy_src.zalo_workgpt_conversation c
LEFT JOIN etl.phong_nguon n ON n.nguon = 'conv' AND n.legacy_id = c.id;

-- nhóm
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_group', g.id::text,
  CASE WHEN n.connection_id IS NULL OR NOT n.hop_le THEN 'QUARANTINED'
       WHEN EXISTS (SELECT 1 FROM etl.phong_nguon c WHERE c.nguon = 'conv' AND c.hop_le AND (c.connection_id, c.khoa) = (n.connection_id, n.khoa)) THEN 'MERGED'
       WHEN g.id = min(g.id) OVER (PARTITION BY n.connection_id, n.khoa) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN n.connection_id IS NULL THEN 'khong_xac_dinh_bot' WHEN NOT n.hop_le THEN 'khoa_khong_hop_le'
       WHEN EXISTS (SELECT 1 FROM etl.phong_nguon c WHERE c.nguon = 'conv' AND c.hop_le AND (c.connection_id, c.khoa) = (n.connection_id, n.khoa)) THEN 'trung_hoi_thoai'
       WHEN g.id = min(g.id) OVER (PARTITION BY n.connection_id, n.khoa) THEN '' ELSE 'gop_room' END
FROM legacy_src.zalo_workgpt_group g
JOIN etl.phong_nguon n ON n.nguon = 'group' AND n.legacy_id = g.id;

-- thành viên nhóm → participant của mọi room nhóm cùng mã nhóm
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_group_detail', d.id::text,
  CASE WHEN x.co_room IS NULL THEN 'QUARANTINED' WHEN x.co_contact IS NULL THEN 'QUARANTINED' ELSE 'IMPORTED' END,
  CASE WHEN x.co_room IS NULL THEN 'nhom_khong_co_room' WHEN x.co_contact IS NULL THEN 'uid_khong_hop_le' ELSE '' END
FROM legacy_src.zalo_workgpt_group_detail d
LEFT JOIN LATERAL (SELECT bool_or(true) AS co_room, bool_or(l.contact_id IS NOT NULL) FILTER (WHERE l.contact_id IS NOT NULL) AS co_contact
                   FROM etl.phong r LEFT JOIN etl.lien_he l ON (l.connection_id, l.uid) = (r.connection_id, btrim(d.user_id))
                   WHERE r.loai = 2 AND r.khoa = btrim(d.group_id)) x ON true;

-- cài đặt bot trả lời nhóm → setting_ai_reply của room nhóm
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_setting_bot_reply_group', s.id::text,
  CASE WHEN EXISTS (SELECT 1 FROM etl.conn c JOIN etl.phong r ON r.connection_id = c.connection_id
                    WHERE c.uid = btrim(s.bot_id) AND r.loai = 2 AND r.khoa = btrim(s.group_id)) THEN 'IMPORTED' ELSE 'QUARANTINED' END,
  CASE WHEN EXISTS (SELECT 1 FROM etl.conn c JOIN etl.phong r ON r.connection_id = c.connection_id
                    WHERE c.uid = btrim(s.bot_id) AND r.loai = 2 AND r.khoa = btrim(s.group_id)) THEN '' ELSE 'khong_co_room' END
FROM legacy_src.zalo_workgpt_setting_bot_reply_group s;

-- tin nhắn
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_messages', m.id::text,
  CASE WHEN t.legacy_id IS NULL THEN 'QUARANTINED' WHEN t.giu THEN 'IMPORTED'
       WHEN t.ly_do_bo = 'trung_y_het' THEN 'DUPLICATE_DROPPED' ELSE 'QUARANTINED' END,
  CASE WHEN t.legacy_id IS NOT NULL THEN t.ly_do_bo
       WHEN m.row_bot_id IS NULL THEN 'tin_khong_gan_bot'
       WHEN NOT EXISTS (SELECT 1 FROM etl.bot_conn bc WHERE bc.bot_id = m.row_bot_id) THEN 'bot_bi_loai'
       ELSE 'khong_xac_dinh_room' END
FROM legacy_src.zalo_workgpt_messages m LEFT JOIN etl.tin t ON t.legacy_id = m.id;

-- cảm xúc
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_message_reactions', r.id::text,
  CASE WHEN c.legacy_id IS NULL THEN 'QUARANTINED' WHEN c.giu THEN 'IMPORTED'
       WHEN c.ly_do_bo = 'thay_bang_ban_moi_hon' THEN 'MERGED' ELSE 'QUARANTINED' END,
  CASE WHEN c.legacy_id IS NULL THEN 'tin_dich_khong_duoc_nap' ELSE c.ly_do_bo END
FROM legacy_src.zalo_workgpt_message_reactions r LEFT JOIN etl.cam_xuc c ON c.legacy_id = r.id;

-- tag (gộp theo tenant + tên)
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_tag', t.legacy_id::text,
  CASE WHEN t.connection_id IS NULL OR t.ten = '' THEN 'QUARANTINED'
       WHEN t.legacy_id = min(t.legacy_id) FILTER (WHERE t.connection_id IS NOT NULL AND t.ten <> '') OVER (PARTITION BY c.tenant_id, t.ten) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN t.connection_id IS NULL THEN 'khong_xac_dinh_bot' WHEN t.ten = '' THEN 'ten_rong'
       WHEN t.legacy_id = min(t.legacy_id) FILTER (WHERE t.connection_id IS NOT NULL AND t.ten <> '') OVER (PARTITION BY c.tenant_id, t.ten) THEN '' ELSE 'gop_ten' END
FROM etl.tag_nguon t LEFT JOIN etl.conn c ON c.connection_id = t.connection_id;

-- gắn tag → conversation_tags
INSERT INTO etl.doi_soat
SELECT 'zalo_workgpt_tag_user', tu.id::text,
  CASE WHEN x.legacy_id IS NULL THEN 'QUARANTINED' WHEN x.dau THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN x.legacy_id IS NULL THEN 'khong_xac_dinh_room' WHEN x.dau THEN '' ELSE 'trung_gan_tag' END
FROM legacy_src.zalo_workgpt_tag_user tu
LEFT JOIN (SELECT legacy_id, legacy_id = min(legacy_id) OVER (PARTITION BY room_id, tag_id) AS dau FROM etl.tag_room) x ON x.legacy_id = tu.id;

-- lớp tổ chức của hệ cũ: không dùng (tenant = chủ bot)
INSERT INTO etl.doi_soat
SELECT 'organizations', id::text, 'QUARANTINED', 'mo_hinh_to_chuc_khong_dung' FROM legacy_src.organizations
UNION ALL SELECT 'organization_members', id::text, 'QUARANTINED', 'mo_hinh_to_chuc_khong_dung' FROM legacy_src.organization_members
UNION ALL SELECT 'organization_bots', row_bot_id || ':' || org_id, 'QUARANTINED', 'mo_hinh_to_chuc_khong_dung' FROM legacy_src.organization_bots;

-- phần mở rộng (12_etl_mo_rong.sql): mỗi bảng tạm etl.x_* mang (legacy_id, ok, ly_do)
INSERT INTO etl.doi_soat
SELECT b, legacy_id, CASE WHEN ok THEN 'IMPORTED' ELSE 'QUARANTINED' END, CASE WHEN ok THEN '' ELSE ly_do END FROM (
  SELECT 'zalo_workgpt_pinned_messages' b, legacy_id, ok, ly_do FROM etl.x_ghim
  UNION ALL SELECT 'conv_assignment_log', legacy_id, ok, ly_do FROM etl.x_giao
  UNION ALL SELECT 'zalo_workgpt_time_sla', legacy_id, ok, ly_do FROM etl.x_sla
  UNION ALL SELECT 'zalo_workgpt_sla_notification_log', legacy_id, ok, ly_do FROM etl.x_sla_vp
  UNION ALL SELECT 'funnel_stages', legacy_id, ok, ly_do FROM etl.x_pheu
  UNION ALL SELECT 'chat_funnel_logs', legacy_id, ok, ly_do FROM etl.x_pheu_log
  UNION ALL SELECT 'zalo_workgpt_audit_messages', legacy_id, ok, ly_do FROM etl.x_rui_ro
  UNION ALL SELECT 'zalo_workgpt_prompt', legacy_id, ok, ly_do FROM etl.x_prompt
  UNION ALL SELECT 'zalo_workgpt_user_documents', legacy_id, ok, ly_do FROM etl.x_tl_tai
  UNION ALL SELECT 'zalo_workgpt_customer_document', legacy_id, ok, ly_do FROM etl.x_tl_wf
  UNION ALL SELECT 'zalo_workgpt_call_logs', legacy_id, ok, ly_do FROM etl.x_goi
  UNION ALL SELECT 'crm_persons', legacy_id, ok, ly_do FROM etl.x_nguoi
  UNION ALL SELECT 'ai_assist_suggestions', legacy_id, ok, ly_do FROM etl.x_goi_y
  UNION ALL SELECT 'ai_assist_usage', legacy_id, ok, ly_do FROM etl.x_dung_ai) x;
INSERT INTO etl.doi_soat
SELECT 'crm_person_links', legacy_id,
  CASE WHEN NOT ok THEN 'QUARANTINED' WHEN legacy_id::bigint = min(legacy_id::bigint) OVER (PARTITION BY person_id, contact_id) THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN NOT ok THEN ly_do WHEN legacy_id::bigint = min(legacy_id::bigint) OVER (PARTITION BY person_id, contact_id) THEN '' ELSE 'trung_lien_ket' END
FROM etl.x_nguoi_lh;
INSERT INTO etl.doi_soat
SELECT 'ai_assist_feedback', legacy_id,
  CASE WHEN NOT coalesce(co_goi_y, false) THEN 'QUARANTINED' WHEN n = 1 THEN 'IMPORTED' ELSE 'MERGED' END,
  CASE WHEN NOT coalesce(co_goi_y, false) THEN 'goi_y_khong_duoc_nap' WHEN n = 1 THEN '' ELSE 'thay_bang_ban_moi_hon' END
FROM etl.x_phan_hoi;

TRUNCATE lab_import_report;
INSERT INTO lab_import_report (source_table, outcome, reason, row_count)
SELECT bang, ket_cuc, ly_do, count(*) FROM etl.doi_soat GROUP BY 1, 2, 3 ORDER BY 1, 2, 3;
COMMIT;
