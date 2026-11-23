-- Cổng của DB lab: mỗi dòng là (mã kiểm, số vi phạm). Đạt = mọi số vi phạm bằng 0. Chạy: psql -A -t -F '|' -f 20_kiem.sql
-- D*: đối soát nguồn ↔ đích (cần schema etl + legacy_src còn trong DB build).
-- B*: bất biến của schema chat; B01–B05 chép từ danh sách bất biến runtime của chat-crm (bootstrap/benchmark_fixture.go:513-524),
--     B06+ là bất biến lab tự thêm. Chạy được cả trên DB lab cuối (không cần etl).
\set ON_ERROR_STOP on

-- ---------- D: đối soát ----------
-- D01: mỗi bảng nguồn trong phạm vi: số kết cục = số dòng nguồn
SELECT 'D01 so_ket_cuc_khac_so_dong_nguon', count(*) FROM legacy_src._dem_nguon n
LEFT JOIN (SELECT bang, count(*) AS c FROM etl.doi_soat GROUP BY 1) d ON d.bang = n.bang
WHERE n.bang <> 'zalo_workgpt_google_storage_upload' AND n.bang IN (SELECT DISTINCT bang FROM etl.doi_soat)
  AND coalesce(d.c, 0) <> n.so_dong;
-- D02: bảng nguồn nằm trong staging mà chưa có đối soát (ngoài bảng tra cứu) — liệt kê để không bỏ sót im lặng
SELECT 'D02 bang_nguon_chua_doi_soat', count(*) FROM legacy_src._dem_nguon n
WHERE n.bang <> 'zalo_workgpt_google_storage_upload' AND NOT EXISTS (SELECT 1 FROM etl.doi_soat d WHERE d.bang = n.bang);
-- D06: bảng mở rộng — số dòng đích = số IMPORTED của (các) bảng nguồn tương ứng
SELECT 'D06 ' || dich || '_khac_so_imported', abs(n_dich - n_nap) FROM (
  SELECT x.dich, (SELECT count(*) FROM etl.doi_soat d WHERE d.bang = ANY(x.nguon) AND d.ket_cuc = 'IMPORTED') AS n_nap,
         (xpath('/row/c/text()', query_to_xml(format('SELECT count(*) AS c FROM public.%I', x.dich), false, true, '')))[1]::text::bigint AS n_dich
  FROM (VALUES ('conversation_pinned_messages', ARRAY['zalo_workgpt_pinned_messages']), ('conversation_assignment_log', ARRAY['conv_assignment_log']),
               ('sla_policies', ARRAY['zalo_workgpt_time_sla']), ('sla_breach_log', ARRAY['zalo_workgpt_sla_notification_log']),
               ('funnel_stages', ARRAY['funnel_stages']), ('conversation_funnel_log', ARRAY['chat_funnel_logs']),
               ('message_risk_labels', ARRAY['zalo_workgpt_audit_messages']), ('ai_prompts', ARRAY['zalo_workgpt_prompt']),
               ('knowledge_documents', ARRAY['zalo_workgpt_user_documents', 'zalo_workgpt_customer_document']),
               ('call_logs', ARRAY['zalo_workgpt_call_logs']), ('crm_persons', ARRAY['crm_persons']),
               ('crm_person_contacts', ARRAY['crm_person_links']), ('ai_assist_suggestions', ARRAY['ai_assist_suggestions']),
               ('ai_usage_log', ARRAY['ai_assist_usage'])) x(dich, nguon)) y;
-- D03: số dòng đích khớp số IMPORTED (1–1)
SELECT 'D03 messages_khac_so_imported', abs((SELECT count(*) FROM messages) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_messages' AND ket_cuc = 'IMPORTED'));
SELECT 'D03 reactions_khac_so_imported', abs((SELECT count(*) FROM message_reactions) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_message_reactions' AND ket_cuc = 'IMPORTED'));
SELECT 'D03 connections_khac_so_bot_imported', abs((SELECT count(*) FROM provider_connections) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_bot' AND ket_cuc = 'IMPORTED'));
SELECT 'D03 portal_users_khac_so_customer_imported', abs((SELECT count(*) FROM portal_users) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_customer' AND ket_cuc = 'IMPORTED'));
SELECT 'D03 tags_khac_so_imported', abs((SELECT count(*) FROM tags) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_tag' AND ket_cuc = 'IMPORTED'));
SELECT 'D03 conversation_tags_khac_so_imported', abs((SELECT count(*) FROM conversation_tags) - (SELECT count(*) FROM etl.doi_soat WHERE bang = 'zalo_workgpt_tag_user' AND ket_cuc = 'IMPORTED'));
-- D04: tin IMPORTED nào cũng có đúng một tin đích (theo bảng ánh xạ)
SELECT 'D04 tin_imported_khong_co_dich', count(*) FROM etl.doi_soat d JOIN etl.tin t ON t.legacy_id::text = d.legacy_id
WHERE d.bang = 'zalo_workgpt_messages' AND d.ket_cuc = 'IMPORTED'
  AND NOT EXISTS (SELECT 1 FROM messages m WHERE (m.tenant_id, m.conversation_id, m.message_seq) = (t.tenant_id, t.room_id, t.seq));
-- D05: báo cáo đối soát trong DB khớp bảng kết cục
SELECT 'D05 lab_import_report_lech', abs((SELECT coalesce(sum(row_count), 0) FROM lab_import_report) - (SELECT count(*) FROM etl.doi_soat));
-- D07 (lượt soát 23/11, ghi chú 9): mọi kết cục không phải IMPORTED phải có mã lý do
SELECT 'D07 khong_nap_ma_khong_co_ly_do', count(*) FROM etl.doi_soat WHERE ket_cuc <> 'IMPORTED' AND btrim(ly_do) = '';
-- D08 (lượt soát 23/11, ghi chú 9): mã nguồn trong bảng kết cục phải có thật ở nguồn (bắt mã "ma" bù cho một dòng thiếu)
SELECT 'D08 ma_nguon_khong_co_that', count(*) FROM etl.doi_soat d
WHERE d.bang IN (SELECT n.bang FROM legacy_src._dem_nguon n JOIN information_schema.columns c ON c.table_schema = 'legacy_src' AND c.table_name = n.bang AND c.column_name = 'id')
  AND NOT EXISTS (SELECT 1 FROM etl.nguon_id s WHERE s.bang = d.bang AND s.legacy_id = d.legacy_id);

-- ---------- B: bất biến ----------
SELECT 'B01 latest_seq_khac_max_event_seq', count(*) FROM conversations v
WHERE v.conversation_latest_seq <> coalesce((SELECT max(event_seq) FROM conversation_events e WHERE e.tenant_id = v.tenant_id AND e.conversation_id = v.id), 0);
SELECT 'B02 tin_khong_co_dung_mot_khoa_INBOUND_hoac_ECHO', count(*) FROM messages m
WHERE (SELECT count(*) FROM message_ingestion_keys k WHERE k.tenant_id = m.tenant_id AND k.message_id = m.id AND k.ingestion_direction IN ('INBOUND', 'ECHO')) <> 1;
SELECT 'B03 so_thanh_vien_khac_participant_dang_o', count(*) FROM conversations v
WHERE v.conversation_member_count <> (SELECT count(*) FROM conversation_participants x WHERE x.tenant_id = v.tenant_id AND x.conversation_id = v.id AND x.participant_active);
SELECT 'B04 tin_khong_co_MESSAGE_CREATED_cung_seq', count(*) FROM messages m
WHERE NOT EXISTS (SELECT 1 FROM conversation_events e WHERE (e.tenant_id, e.conversation_id, e.event_seq) = (m.tenant_id, m.conversation_id, m.message_seq) AND e.event_type = 'MESSAGE_CREATED');
SELECT 'B05 inbox_room_co_tin_khong_o_latest_seq', count(*) FROM conversations v
JOIN conversation_inbox h ON (h.tenant_id, h.conversation_id) = (v.tenant_id, v.id)
WHERE EXISTS (SELECT 1 FROM messages m WHERE m.tenant_id = v.tenant_id AND m.conversation_id = v.id) AND h.last_event_seq IS DISTINCT FROM v.conversation_latest_seq;
SELECT 'B05b event_chua_phat', count(*) FROM conversation_events WHERE event_published_at IS NULL;
SELECT 'B05c read_vuot_timeline', count(*) FROM conversation_read_state s JOIN conversations v ON (v.tenant_id, v.id) = (s.tenant_id, s.conversation_id) WHERE s.read_seq > v.conversation_latest_seq;
SELECT 'B06 seq_co_khe_hoac_khong_bat_dau_tu_1', count(*) FROM (
  SELECT tenant_id, conversation_id, count(*) AS n, min(event_seq) AS lo, max(event_seq) AS hi FROM conversation_events GROUP BY 1, 2) x
WHERE x.lo <> 1 OR x.n <> x.hi;
SELECT 'B07 room_khong_co_dung_mot_CONNECTION', count(*) FROM conversations v
WHERE (SELECT count(*) FROM conversation_participants p WHERE p.tenant_id = v.tenant_id AND p.conversation_id = v.id AND p.participant_kind = 'CONNECTION') <> 1
   OR NOT EXISTS (SELECT 1 FROM conversation_participants p WHERE p.tenant_id = v.tenant_id AND p.conversation_id = v.id AND p.participant_kind = 'CONNECTION' AND p.provider_connection_id = v.provider_connection_id);
SELECT 'B08 room_direct_khoa_khac_uid_peer', count(*) FROM conversations v JOIN provider_contacts k ON (k.tenant_id, k.id) = (v.tenant_id, v.direct_peer_contact_id)
WHERE v.conversation_type = 1 AND v.conversation_external_key <> k.provider_uid;
SELECT 'B09 room_direct_peer_khong_la_participant', count(*) FROM conversations v
WHERE v.conversation_type = 1 AND NOT EXISTS (SELECT 1 FROM conversation_participants p WHERE p.tenant_id = v.tenant_id AND p.conversation_id = v.id AND p.participant_kind = 'CONTACT' AND p.provider_contact_id = v.direct_peer_contact_id);
SELECT 'B10 room_thieu_settings_readstate_inbox', count(*) FROM conversations v
WHERE NOT EXISTS (SELECT 1 FROM conversation_settings s WHERE (s.tenant_id, s.conversation_id) = (v.tenant_id, v.id))
   OR NOT EXISTS (SELECT 1 FROM conversation_read_state s WHERE (s.tenant_id, s.conversation_id) = (v.tenant_id, v.id))
   OR NOT EXISTS (SELECT 1 FROM conversation_inbox s WHERE (s.tenant_id, s.conversation_id) = (v.tenant_id, v.id));
SELECT 'B11 seq_1_khong_phai_CONVERSATION_CREATED', count(*) FROM conversations v
WHERE NOT EXISTS (SELECT 1 FROM conversation_events e WHERE (e.tenant_id, e.conversation_id, e.event_seq) = (v.tenant_id, v.id, 1) AND e.event_type = 'CONVERSATION_CREATED');
SELECT 'B12 khoa_sai_huong_theo_nguoi_gui', count(*) FROM messages m
JOIN conversation_participants p ON (p.tenant_id, p.conversation_id, p.id) = (m.tenant_id, m.conversation_id, m.sender_participant_id)
JOIN message_ingestion_keys k ON k.tenant_id = m.tenant_id AND k.message_id = m.id AND k.ingestion_direction IN ('INBOUND', 'ECHO')
WHERE (p.participant_kind = 'CONTACT') <> (k.ingestion_direction = 'INBOUND');
SELECT 'B13 thu_hoi_khong_co_MESSAGE_DELETED', count(*) FROM messages m WHERE m.message_status = 2
  AND NOT EXISTS (SELECT 1 FROM conversation_events e WHERE (e.tenant_id, e.conversation_id) = (m.tenant_id, m.conversation_id) AND e.event_type = 'MESSAGE_DELETED' AND e.event_target_message_seq = m.message_seq);
-- B14 (siết theo lượt soát 23/11): TỪNG cảm xúc có REACTION_UPDATED trỏ đúng tin và đúng người thả; không có event thừa
SELECT 'B14 cam_xuc_khong_co_REACTION_UPDATED', (SELECT count(*) FROM message_reactions r JOIN messages m ON (m.tenant_id, m.id) = (r.tenant_id, r.message_id)
  WHERE NOT EXISTS (SELECT 1 FROM conversation_events e WHERE (e.tenant_id, e.conversation_id) = (r.tenant_id, r.conversation_id) AND e.event_type = 'REACTION_UPDATED'
                    AND e.event_target_message_seq = m.message_seq AND e.event_payload->>'reactor_participant_id' = r.reactor_participant_id::text))
  + abs((SELECT count(*) FROM message_reactions) - (SELECT count(*) FROM conversation_events WHERE event_type = 'REACTION_UPDATED'));
-- B15: gương pinned/unread lệch canonical — chép nguyên countInboxMirrorDriftSQL của chat-crm (chat_inbox_repository.go:57)
SELECT 'B15 guong_inbox_lech', count(*)
FROM (SELECT v.tenant_id, v.id, st.setting_pinned_at IS NOT NULL AS pinned,
       EXISTS (SELECT 1 FROM messages x
    JOIN conversation_participants xp ON (xp.tenant_id, xp.conversation_id, xp.id) = (x.tenant_id, x.conversation_id, x.sender_participant_id)
    WHERE x.tenant_id = v.tenant_id AND x.conversation_id = v.id
      AND x.message_seq > GREATEST(s.read_seq, s.read_baseline_seq, s.clear_before_seq)
      AND x.message_status = 1 AND xp.participant_kind = 'CONTACT'
      AND NOT EXISTS (SELECT 1 FROM conversation_hidden_messages hh WHERE hh.tenant_id = x.tenant_id AND hh.conversation_id = x.conversation_id AND hh.message_seq = x.message_seq)
      AND NOT EXISTS (SELECT 1 FROM conversation_hidden_ranges hh WHERE hh.tenant_id = x.tenant_id AND hh.conversation_id = x.conversation_id AND hh.hidden_seq_range @> x.message_seq)) AS unread
FROM conversations v
JOIN conversation_read_state s ON (s.tenant_id, s.conversation_id) = (v.tenant_id, v.id)
JOIN conversation_settings st ON (st.tenant_id, st.conversation_id) = (v.tenant_id, v.id)) want
LEFT JOIN conversation_inbox h ON (h.tenant_id, h.conversation_id) = (want.tenant_id, want.id)
WHERE h.conversation_id IS NULL OR (h.inbox_pinned, h.inbox_unread) IS DISTINCT FROM (want.pinned, want.unread);
-- B16: tin cuối của inbox đúng luật chiếu của chat-crm (seq lớn nhất trong các tin có giờ ≥ giờ lớn nhất − 60 giây)
SELECT 'B16 inbox_tin_cuoi_sai_luat_chieu', count(*) FROM conversation_inbox h
LEFT JOIN LATERAL (SELECT m.id FROM messages m, (SELECT max(message_sent_at) AS mx FROM messages WHERE tenant_id = h.tenant_id AND conversation_id = h.conversation_id) n
                   WHERE m.tenant_id = h.tenant_id AND m.conversation_id = h.conversation_id AND m.message_sent_at >= n.mx - interval '60 seconds'
                   ORDER BY m.message_seq DESC LIMIT 1) p ON true
WHERE h.last_message_id IS DISTINCT FROM p.id;
SELECT 'B17 payload_sai_hop_dong_loai_tin', count(*) FROM messages m WHERE m.message_status = 1 AND (
     m.message_content_type IN ('image', 'video', 'file', 'link') AND NOT (m.message_payload ? 'url')
  OR m.message_content_type = 'card' AND NOT (m.message_payload ? 'phone' OR m.message_payload ? 'contact_uid')
  OR m.message_content_type = 'sticker' AND (NOT (m.message_payload ? 'sticker_id') OR m.message_content <> ''));
SELECT 'B18 MESSAGE_CREATED_khong_co_tin', count(*) FROM conversation_events e WHERE e.event_type = 'MESSAGE_CREATED'
  AND NOT EXISTS (SELECT 1 FROM messages m WHERE (m.tenant_id, m.conversation_id, m.message_seq) = (e.tenant_id, e.conversation_id, e.event_seq));
