-- ETL mở rộng: các luồng của hệ cũ mà schema chat gốc không có (12-ext-luong.sql). Chạy SAU 10_etl_loi.sql, cùng DB build.
-- Mỗi bảng nguồn có một bảng tạm etl.x_<tên> mang (legacy_id, ok, ly_do) để đối soát; chỉ dòng ok được ghi đích.
\set ON_ERROR_STOP on
BEGIN;
-- room direct theo (connection, uid) và room bất kỳ theo (connection, khoá)
CREATE OR REPLACE FUNCTION etl.room_cua(conn bigint, khoa text) RETURNS bigint LANGUAGE sql STABLE AS $$
  SELECT room_id FROM etl.phong WHERE connection_id = conn AND khoa = btrim($2) $$;
CREATE OR REPLACE FUNCTION etl.tk(tenant text, customer int) RETURNS bigint LANGUAGE sql STABLE AS $$
  SELECT account_id FROM etl.tai_khoan WHERE tenant_id = tenant AND customer_id = customer $$;

-- 1. tin ghim
CREATE TABLE etl.x_ghim AS
SELECT p.id::text AS legacy_id, bc.tenant_id, bc.connection_id, c.uid AS bot_uid, etl.room_cua(bc.connection_id, p.thread_id) AS room_id,
       p.message_row_id, p.pinned_content, btrim(p.pinner_id) AS pinner_uid, p.pinner_name, upper(btrim(p.status)) AS st,
       coalesce(etl.utc(p.pinned_at), etl.utc(p.updated_at)) AS luc
FROM legacy_src.zalo_workgpt_pinned_messages p
LEFT JOIN etl.bot_conn bc ON bc.bot_id = p.row_bot_id LEFT JOIN etl.conn c ON c.connection_id = bc.connection_id;
ALTER TABLE etl.x_ghim ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_ghim SET ok = connection_id IS NOT NULL AND room_id IS NOT NULL AND st IN ('ACTIVE', 'REMOVED') AND luc IS NOT NULL,
  ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' WHEN room_id IS NULL THEN 'khong_xac_dinh_room'
               WHEN st NOT IN ('ACTIVE', 'REMOVED') OR st IS NULL THEN 'trang_thai_la' WHEN luc IS NULL THEN 'thieu_gio' ELSE '' END;
INSERT INTO conversation_pinned_messages (tenant_id, conversation_id, message_seq, pinned_content, pinned_by_connection, pinner_contact_id,
                                          pinner_name, pin_status, pinned_at, created_at, updated_at)
SELECT x.tenant_id, x.room_id, t.seq, coalesce(etl.sach(x.pinned_content, 16384, true), ''), x.pinner_uid = x.bot_uid,
       CASE WHEN x.pinner_uid IS DISTINCT FROM x.bot_uid THEN l.contact_id END, nullif(btrim(x.pinner_name), ''), x.st, x.luc, x.luc, x.luc
FROM etl.x_ghim x
LEFT JOIN etl.tin t ON t.legacy_id = x.message_row_id AND t.giu AND t.room_id = x.room_id
LEFT JOIN etl.lien_he l ON (l.connection_id, l.uid) = (x.connection_id, x.pinner_uid)
WHERE x.ok ORDER BY x.room_id, x.luc, x.legacy_id::bigint;

-- 2. nhật ký giao room
CREATE TABLE etl.x_giao AS
SELECT a.id::text AS legacy_id, bc.tenant_id, etl.room_cua(bc.connection_id, a.user_id) AS room_id,
       etl.tk(bc.tenant_id, a.from_customer_id) AS tu, etl.tk(bc.tenant_id, a.to_customer_id) AS den,
       a.reason, a.rotate_count, a.note, etl.utc(a.created_at) AS luc
FROM legacy_src.conv_assignment_log a LEFT JOIN etl.bot_conn bc ON bc.bot_id = a.row_bot_id;
ALTER TABLE etl.x_giao ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_giao SET ok = tenant_id IS NOT NULL AND room_id IS NOT NULL AND luc IS NOT NULL,
  ly_do = CASE WHEN tenant_id IS NULL THEN 'bot_bi_loai' WHEN room_id IS NULL THEN 'khong_xac_dinh_room' WHEN luc IS NULL THEN 'thieu_gio' ELSE '' END;
INSERT INTO conversation_assignment_log (tenant_id, conversation_id, from_portal_account_id, to_portal_account_id, assignment_reason,
                                         rotate_count, assignment_note, assigned_at, created_at, updated_at)
SELECT tenant_id, room_id, tu, den, nullif(btrim(reason), ''), rotate_count, nullif(btrim(note), ''), luc, luc, luc
FROM etl.x_giao WHERE ok ORDER BY room_id, luc, legacy_id::bigint;

-- 3. chính sách SLA
CREATE TABLE etl.x_sla AS
SELECT s.id::text AS legacy_id, bc.tenant_id, bc.connection_id, s.time_morning, s.time_afternoon, s.time_night, s.time_sla
FROM legacy_src.zalo_workgpt_time_sla s LEFT JOIN etl.bot_conn bc ON bc.bot_id = s.row_bot_id;
ALTER TABLE etl.x_sla ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_sla SET ok = connection_id IS NOT NULL, ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' ELSE '' END;
INSERT INTO sla_policies (tenant_id, provider_connection_id, morning_window, afternoon_window, night_window, sla_minutes)
SELECT tenant_id, connection_id, nullif(btrim(time_morning), ''), nullif(btrim(time_afternoon), ''), nullif(btrim(time_night), ''),
       CASE WHEN time_sla > 0 THEN time_sla END
FROM etl.x_sla WHERE ok ORDER BY connection_id, legacy_id::bigint;

-- 4. vi phạm SLA
CREATE TABLE etl.x_sla_vp AS
SELECT s.id::text AS legacy_id, bc.tenant_id, bc.connection_id, etl.room_cua(bc.connection_id, s.user_id) AS room_id,
       btrim(s.first_msg_id) AS first_msg_id, etl.utc(s.first_msg_time) AS first_at, etl.utc(s.sla_deadline) AS han,
       btrim(s.notify_type) AS kieu, etl.utc(s.replied_at) AS tra_loi, s.late_ms, etl.utc(s.notified_at) AS bao
FROM legacy_src.zalo_workgpt_sla_notification_log s LEFT JOIN etl.bot_conn bc ON bc.bot_id = s.row_bot_id;
ALTER TABLE etl.x_sla_vp ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_sla_vp SET ok = tenant_id IS NOT NULL AND room_id IS NOT NULL AND kieu IN ('overdue', 'late_reply'),
  ly_do = CASE WHEN tenant_id IS NULL THEN 'bot_bi_loai' WHEN room_id IS NULL THEN 'khong_xac_dinh_room'
               WHEN kieu IS NULL OR kieu NOT IN ('overdue', 'late_reply') THEN 'kieu_la' ELSE '' END;
INSERT INTO sla_breach_log (tenant_id, conversation_id, first_message_seq, first_message_at, sla_deadline_at, breach_kind, replied_at,
                            late_ms, notified_at, created_at, updated_at)
SELECT x.tenant_id, x.room_id, m.message_seq, x.first_at, x.han, x.kieu, x.tra_loi, x.late_ms, x.bao,
       coalesce(x.bao, x.han, etl.moc()), coalesce(x.bao, x.han, etl.moc())
FROM etl.x_sla_vp x
LEFT JOIN message_ingestion_keys k ON k.conversation_id = x.room_id AND k.ingestion_direction = 'INBOUND' AND k.ingestion_key = x.first_msg_id
LEFT JOIN messages m ON m.id = k.message_id
WHERE x.ok ORDER BY x.room_id, x.han, x.legacy_id::bigint;

-- 5. bước phễu
CREATE TABLE etl.x_pheu AS
SELECT f.id AS legacy_int, f.id::text AS legacy_id, bc.tenant_id, bc.connection_id, btrim(f.name) AS ten, f."order" AS thu_tu,
       f.color, coalesce(f.is_win, false) AS thang, coalesce(f.is_lost, false) AS thua
FROM legacy_src.funnel_stages f LEFT JOIN etl.bot_conn bc ON bc.bot_id = f."botId";
ALTER TABLE etl.x_pheu ADD COLUMN ok boolean, ADD COLUMN ly_do text, ADD COLUMN new_id bigint;
UPDATE etl.x_pheu SET ok = connection_id IS NOT NULL AND coalesce(ten, '') <> '' AND NOT (thang AND thua),
  ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' WHEN coalesce(ten, '') = '' THEN 'ten_rong'
               WHEN thang AND thua THEN 'vua_thang_vua_thua' ELSE '' END;
INSERT INTO funnel_stages (tenant_id, provider_connection_id, stage_name, stage_order, stage_color, is_win, is_lost)
SELECT tenant_id, connection_id, left(ten, 200), thu_tu, nullif(btrim(color), ''), thang, thua
FROM etl.x_pheu WHERE ok ORDER BY connection_id, thu_tu, legacy_int;
UPDATE etl.x_pheu x SET new_id = s.id FROM funnel_stages s
WHERE x.ok AND (s.tenant_id, s.provider_connection_id, s.stage_name) = (x.tenant_id, x.connection_id, left(x.ten, 200))
  AND s.stage_order IS NOT DISTINCT FROM x.thu_tu AND s.is_win = x.thang AND s.is_lost = x.thua;

-- 6. hành trình phễu của room
CREATE TABLE etl.x_pheu_log AS
SELECT f.id::text AS legacy_id, bc.tenant_id, bc.connection_id,
       coalesce(etl.room_cua(bc.connection_id, g.group_id), etl.room_cua(bc.connection_id, u.uid)) AS room_id,
       st.new_id AS stage_id, etl.utc(f.entered_at) AS vao, etl.utc(f.exited_at) AS ra,
       etl.tk(bc.tenant_id, f.changed_by_id) AS boi, f.changed_by_name
FROM legacy_src.chat_funnel_logs f
LEFT JOIN etl.bot_conn bc ON bc.bot_id = f."botId"
LEFT JOIN legacy_src.zalo_workgpt_user_chat u ON u.id = f.row_user_id
LEFT JOIN legacy_src.zalo_workgpt_group g ON g.id = f.row_group_id
LEFT JOIN etl.x_pheu st ON st.legacy_int = f.stage_id AND st.connection_id = bc.connection_id;
ALTER TABLE etl.x_pheu_log ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_pheu_log SET ok = tenant_id IS NOT NULL AND room_id IS NOT NULL AND stage_id IS NOT NULL,
  ly_do = CASE WHEN tenant_id IS NULL THEN 'bot_bi_loai' WHEN room_id IS NULL THEN 'khong_xac_dinh_room'
               WHEN stage_id IS NULL THEN 'buoc_phieu_khong_co' ELSE '' END;
INSERT INTO conversation_funnel_log (tenant_id, conversation_id, funnel_stage_id, entered_at, exited_at, changed_by_portal_account_id,
                                     changed_by_name, created_at, updated_at)
SELECT tenant_id, room_id, stage_id, vao, ra, boi, nullif(btrim(changed_by_name), ''), coalesce(vao, etl.moc()), coalesce(vao, etl.moc())
FROM etl.x_pheu_log WHERE ok ORDER BY room_id, vao, legacy_id::bigint;

-- 7. nhãn rủi ro: gắn vào tin đã nạp (message_id của hệ cũ = id tin)
CREATE TABLE etl.x_rui_ro AS
SELECT a.id::text AS legacy_id, t.tenant_id, t.room_id, t.seq, t.giu,
       ARRAY(SELECT DISTINCT lower(btrim(c)) FROM unnest(a.category) c WHERE btrim(coalesce(c, '')) <> '' ORDER BY 1) AS nhan,
       etl.utc(a."time") AS luc
FROM legacy_src.zalo_workgpt_audit_messages a LEFT JOIN etl.tin t ON t.legacy_id = a.message_id;
ALTER TABLE etl.x_rui_ro ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_rui_ro SET ok = coalesce(giu, false) AND cardinality(nhan) > 0,
  ly_do = CASE WHEN room_id IS NULL THEN 'tin_khong_duoc_nap' WHEN NOT giu THEN 'tin_khong_duoc_nap'
               WHEN cardinality(nhan) = 0 THEN 'khong_co_nhan' ELSE '' END;
INSERT INTO message_risk_labels (tenant_id, conversation_id, message_seq, risk_categories, labeled_at, created_at, updated_at)
SELECT tenant_id, room_id, seq, nhan, luc, coalesce(luc, etl.moc()), coalesce(luc, etl.moc())
FROM etl.x_rui_ro WHERE ok ORDER BY room_id, seq, legacy_id::bigint;

-- 8. prompt
CREATE TABLE etl.x_prompt AS
SELECT p.id::text AS legacy_id, coalesce(bc.tenant_id, (SELECT DISTINCT tenant_id FROM etl.ket_noi k WHERE k.owner = p.customer_id)) AS tenant_id,
       bc.connection_id, nullif(btrim(p.workflow_id), '') AS workflow, p.prompt
FROM legacy_src.zalo_workgpt_prompt p LEFT JOIN etl.bot_conn bc ON bc.bot_id = p.row_bot_id;
ALTER TABLE etl.x_prompt ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_prompt SET ok = tenant_id IS NOT NULL AND btrim(coalesce(prompt, '')) <> '',
  ly_do = CASE WHEN tenant_id IS NULL THEN 'khong_xac_dinh_tenant' WHEN btrim(coalesce(prompt, '')) = '' THEN 'prompt_rong' ELSE '' END;
INSERT INTO ai_prompts (tenant_id, provider_connection_id, workflow_ref, prompt_text)
SELECT tenant_id, connection_id, workflow, prompt FROM etl.x_prompt WHERE ok ORDER BY tenant_id, connection_id, legacy_id::bigint;

-- 9. tài liệu tri thức: tệp tải lên (theo bot) + liên kết theo workflow (tenant lấy từ prompt cùng workflow)
CREATE TABLE etl.x_tl_tai AS
SELECT u.id::text AS legacy_id, bc.tenant_id, bc.connection_id, u.doc_type, u.display_name, u.original_name, u.note, u.url, u.thumbnail_url,
       u.mime_type, u.size_bytes, u.duration_sec, coalesce(u.is_deleted, false) AS xoa, etl.utc(u.created_at) AS luc
FROM legacy_src.zalo_workgpt_user_documents u LEFT JOIN etl.bot_conn bc ON bc.bot_id = u.row_bot_id;
ALTER TABLE etl.x_tl_tai ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_tl_tai SET ok = connection_id IS NOT NULL, ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' ELSE '' END;
CREATE TABLE etl.x_tl_wf AS
SELECT d.id::text AS legacy_id, w.tenant_id, w.connection_id, nullif(btrim(d.workflow_id), '') AS workflow, d.type, d.document_name, d.linkurl,
       etl.utc(d.created_at) AS luc
FROM legacy_src.zalo_workgpt_customer_document d
LEFT JOIN LATERAL (SELECT x.tenant_id, x.connection_id FROM etl.x_prompt x WHERE x.ok AND x.workflow = btrim(d.workflow_id)
                   ORDER BY x.legacy_id::bigint LIMIT 1) w ON true;
ALTER TABLE etl.x_tl_wf ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_tl_wf SET ok = tenant_id IS NOT NULL, ly_do = CASE WHEN tenant_id IS NULL THEN 'workflow_khong_co_prompt' ELSE '' END;
INSERT INTO knowledge_documents (tenant_id, provider_connection_id, source_kind, workflow_ref, document_kind, display_name, original_name,
                                 document_note, source_url, thumbnail_url, mime_type, size_bytes, duration_sec, document_removed, created_at, updated_at)
SELECT tenant_id, connection_id, 'UPLOAD', NULL, nullif(btrim(doc_type), ''), nullif(btrim(display_name), ''), nullif(btrim(original_name), ''),
       nullif(btrim(note), ''), CASE WHEN etl.url_ok(btrim(url)) THEN btrim(url) END, CASE WHEN etl.url_ok(btrim(thumbnail_url)) THEN btrim(thumbnail_url) END,
       nullif(btrim(mime_type), ''), size_bytes, duration_sec, xoa, coalesce(luc, etl.moc()), coalesce(luc, etl.moc())
FROM etl.x_tl_tai WHERE ok
UNION ALL
SELECT tenant_id, connection_id, 'WORKFLOW_LINK', workflow, nullif(btrim(type), ''), nullif(btrim(document_name), ''), NULL, NULL,
       CASE WHEN etl.url_ok(btrim(linkurl)) THEN btrim(linkurl) END, NULL, NULL, NULL, NULL, false, coalesce(luc, etl.moc()), coalesce(luc, etl.moc())
FROM etl.x_tl_wf WHERE ok
ORDER BY 1, 3, 15, 6;

-- 10. cuộc gọi
CREATE TABLE etl.x_goi AS
SELECT g.id::text AS legacy_id, bc.tenant_id, bc.connection_id,
       coalesce(pc.room_id, etl.room_cua(bc.connection_id, g.peer_uid)) AS room_id, g.message_id, l.contact_id AS peer,
       coalesce(nullif(btrim(g.zalo_call_id), ''), nullif(btrim(g.call_uuid), '')) AS khoa, g.direction, coalesce(g.is_video, false) AS video,
       g.state, g.error, g.started_at, g.answered_at, g.ended_at, g.duration_sec, g.recording_bytes
FROM legacy_src.zalo_workgpt_call_logs g
LEFT JOIN etl.bot_conn bc ON bc.bot_id = g.row_bot_id
LEFT JOIN etl.phong_cu pc ON pc.legacy_id = g.conversation_id
LEFT JOIN etl.lien_he l ON (l.connection_id, l.uid) = (bc.connection_id, btrim(g.peer_uid));
ALTER TABLE etl.x_goi ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_goi x SET room_id = NULL WHERE room_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM etl.phong r WHERE r.room_id = x.room_id AND r.connection_id = x.connection_id);
UPDATE etl.x_goi SET ok = connection_id IS NOT NULL, ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' ELSE '' END;
INSERT INTO call_logs (tenant_id, provider_connection_id, conversation_id, message_seq, peer_contact_id, call_external_key, call_direction,
                       is_video, call_state, call_error, started_at, answered_at, ended_at, duration_sec, recording_bytes, created_at, updated_at)
SELECT x.tenant_id, x.connection_id, x.room_id, CASE WHEN t.room_id = x.room_id THEN t.seq END, x.peer, x.khoa, nullif(btrim(x.direction), ''),
       x.video, nullif(btrim(x.state), ''), nullif(btrim(x.error), ''), x.started_at, x.answered_at, x.ended_at, x.duration_sec, x.recording_bytes,
       coalesce(x.started_at, etl.moc()), coalesce(x.started_at, etl.moc())
FROM etl.x_goi x LEFT JOIN etl.tin t ON t.legacy_id = x.message_id AND t.giu
WHERE x.ok ORDER BY x.connection_id, x.started_at, x.legacy_id::bigint;

-- 11–12. hồ sơ người + nối contact (tenant = tenant của chủ hồ sơ)
CREATE TABLE etl.x_nguoi AS
SELECT p.id AS legacy_int, p.id::text AS legacy_id,
       coalesce((SELECT DISTINCT tenant_id FROM etl.ket_noi k WHERE k.owner = p.owner_customer_id),
                (SELECT DISTINCT k.tenant_id FROM legacy_src.organizations o JOIN etl.ket_noi k ON k.owner = o.owner_customer_id WHERE o.id = p.org_id)) AS tenant_id,
       p.display_name, p.phone, p.email, p.stage, p.source, p.tags, p.custom_fields, p.last_contact_at, p.merged_into, p.created_at
FROM legacy_src.crm_persons p;
ALTER TABLE etl.x_nguoi ADD COLUMN ok boolean, ADD COLUMN ly_do text, ADD COLUMN new_id bigint;
UPDATE etl.x_nguoi SET ok = tenant_id IS NOT NULL, ly_do = CASE WHEN tenant_id IS NULL THEN 'khong_xac_dinh_tenant' ELSE '' END;
INSERT INTO crm_persons (tenant_id, display_name, person_phone, person_email, person_stage, person_source, person_tags, person_custom_fields,
                         last_contact_at, created_at, updated_at)
SELECT tenant_id, nullif(btrim(display_name), ''), nullif(btrim(phone), ''), nullif(lower(btrim(email)), ''), nullif(btrim(stage), ''),
       nullif(btrim(source), ''), tags, custom_fields, last_contact_at, coalesce(created_at, etl.moc()), coalesce(created_at, etl.moc())
FROM etl.x_nguoi WHERE ok ORDER BY tenant_id, legacy_int;
UPDATE etl.x_nguoi x SET new_id = y.id FROM (
  SELECT p.id, row_number() OVER (PARTITION BY p.tenant_id ORDER BY p.id) AS n, p.tenant_id FROM crm_persons p) y,
  (SELECT legacy_int, row_number() OVER (PARTITION BY tenant_id ORDER BY legacy_int) AS n, tenant_id FROM etl.x_nguoi WHERE ok) z
WHERE z.legacy_int = x.legacy_int AND y.tenant_id = z.tenant_id AND y.n = z.n;
UPDATE crm_persons c SET merged_into_person_id = m.new_id
FROM etl.x_nguoi x JOIN etl.x_nguoi m ON m.legacy_int = x.merged_into AND m.ok AND m.tenant_id = x.tenant_id
WHERE c.id = x.new_id;
CREATE TABLE etl.x_nguoi_lh AS
SELECT pl.id::text AS legacy_id, x.tenant_id, x.new_id AS person_id, l.contact_id
FROM legacy_src.crm_person_links pl
LEFT JOIN etl.x_nguoi x ON x.legacy_int = pl.person_id AND x.ok
LEFT JOIN etl.bot_conn bc ON bc.bot_id = pl.row_bot_id AND bc.tenant_id = x.tenant_id
LEFT JOIN etl.lien_he l ON (l.connection_id, l.uid) = (bc.connection_id, btrim(pl.uid));
ALTER TABLE etl.x_nguoi_lh ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_nguoi_lh SET ok = person_id IS NOT NULL AND contact_id IS NOT NULL,
  ly_do = CASE WHEN person_id IS NULL THEN 'ho_so_khong_duoc_nap' WHEN contact_id IS NULL THEN 'khong_xac_dinh_contact' ELSE '' END;
INSERT INTO crm_person_contacts (tenant_id, crm_person_id, provider_contact_id)
SELECT DISTINCT tenant_id, person_id, contact_id FROM etl.x_nguoi_lh WHERE ok ORDER BY 1, 2, 3;

-- 13. gợi ý AI (+ phản hồi)
CREATE TABLE etl.x_goi_y AS
SELECT s.id AS legacy_id, bc.tenant_id, bc.connection_id, pc.room_id, s.model, s.prompt_version, s.tone, s.text, s.sources, s.confidence,
       coalesce(s.regenerate, false) AS lai, s.created_at, f.vote, f.reason
FROM legacy_src.ai_assist_suggestions s
LEFT JOIN etl.bot_conn bc ON bc.bot_id = s.row_bot_id
LEFT JOIN etl.phong_cu pc ON pc.legacy_id = s.conversation_id
LEFT JOIN LATERAL (SELECT vote, reason FROM legacy_src.ai_assist_feedback fb WHERE fb.suggestion_id = s.id
                   ORDER BY fb.updated_at DESC NULLS LAST LIMIT 1) f ON true;
ALTER TABLE etl.x_goi_y ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_goi_y x SET room_id = NULL WHERE room_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM etl.phong r WHERE r.room_id = x.room_id AND r.connection_id = x.connection_id);
UPDATE etl.x_goi_y SET ok = connection_id IS NOT NULL AND btrim(coalesce(text, '')) <> '',
  ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' WHEN btrim(coalesce(text, '')) = '' THEN 'goi_y_rong' ELSE '' END;
INSERT INTO ai_assist_suggestions (tenant_id, conversation_id, provider_connection_id, model_name, prompt_version, suggestion_tone, suggestion_text,
                                   suggestion_sources, confidence, regenerated, feedback_vote, feedback_reason, created_at, updated_at)
SELECT tenant_id, room_id, connection_id, nullif(btrim(model), ''), nullif(btrim(prompt_version), ''), nullif(btrim(tone), ''), text, sources,
       confidence, lai, nullif(btrim(vote), ''), nullif(btrim(reason), ''), coalesce(created_at, etl.moc()), coalesce(created_at, etl.moc())
FROM etl.x_goi_y WHERE ok ORDER BY connection_id, created_at, legacy_id;
-- phản hồi: đối soát theo gợi ý đích
CREATE TABLE etl.x_phan_hoi AS
SELECT fb.suggestion_id || ':' || coalesce(fb.customer_id::text, '') AS legacy_id, g.ok AS co_goi_y,
       row_number() OVER (PARTITION BY fb.suggestion_id ORDER BY fb.updated_at DESC NULLS LAST) AS n
FROM legacy_src.ai_assist_feedback fb LEFT JOIN etl.x_goi_y g ON g.legacy_id = fb.suggestion_id;

-- 14. lượt gọi AI
CREATE TABLE etl.x_dung_ai AS
SELECT u.id::text AS legacy_id, bc.tenant_id, bc.connection_id, pc.room_id, u.endpoint, u.model, u.duration_ms, u.created_at
FROM legacy_src.ai_assist_usage u
LEFT JOIN etl.bot_conn bc ON bc.bot_id = u.row_bot_id
LEFT JOIN etl.phong_cu pc ON pc.legacy_id = u.conversation_id;
ALTER TABLE etl.x_dung_ai ADD COLUMN ok boolean, ADD COLUMN ly_do text;
UPDATE etl.x_dung_ai x SET room_id = NULL WHERE room_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM etl.phong r WHERE r.room_id = x.room_id AND r.connection_id = x.connection_id);
UPDATE etl.x_dung_ai SET ok = connection_id IS NOT NULL AND created_at IS NOT NULL,
  ly_do = CASE WHEN connection_id IS NULL THEN 'bot_bi_loai' WHEN created_at IS NULL THEN 'thieu_gio' ELSE '' END;
INSERT INTO ai_usage_log (tenant_id, provider_connection_id, conversation_id, endpoint, model_name, duration_ms, called_at, created_at, updated_at)
SELECT tenant_id, connection_id, room_id, nullif(btrim(endpoint), ''), nullif(btrim(model), ''), duration_ms, created_at, created_at, created_at
FROM etl.x_dung_ai WHERE ok ORDER BY connection_id, created_at, legacy_id::bigint;
COMMIT;
