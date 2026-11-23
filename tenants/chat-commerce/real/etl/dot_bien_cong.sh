#!/usr/bin/env bash
# Phá thử cổng 20_kiem.sql: mỗi đột biến chạy trên MỘT bản chép mới của DB build (TEMPLATE), kỳ vọng đúng mục đích đỏ.
# Dùng: dot_bien_cong.sh <db build>
set -uo pipefail
cd "$(dirname "$0")"; SRC="${1:?db build}"; CT=eais-lab-pg
q() { docker exec -i "$CT" psql -U postgres -X -q -v ON_ERROR_STOP=1 "$@"; }
chay() {  # $1 tên, $2 mục kỳ vọng đỏ, $3 câu phá
  q -d postgres -c "DROP DATABASE IF EXISTS lab_chat_mut" >/dev/null 2>&1
  q -d postgres -c "CREATE DATABASE lab_chat_mut TEMPLATE $SRC" >/dev/null || { echo "$1: KHÔNG TẠO ĐƯỢC BẢN CHÉP"; return; }
  if ! q -d lab_chat_mut -c "$3" >/dev/null 2>&1; then echo "$1: CÂU PHÁ KHÔNG ÁP DỤNG ĐƯỢC"; return; fi
  out=$(q -d lab_chat_mut -A -t -F '|' < 20_kiem.sql 2>&1)
  do=$(awk -F'|' '$2 != 0 {print $1}' <<<"$out" | paste -sd',' -)
  if grep -q "^$2" <<<"$(awk -F'|' '$2 != 0 {print $1}' <<<"$out")"; then echo "$1: ĐỎ đúng mục [$2] (mục đỏ: $do)"; else echo "$1: KHÔNG BẮT ĐƯỢC (mục đỏ: ${do:-không có})"; fi
}
chay M1 "B10" "DELETE FROM conversation_settings WHERE conversation_id = (SELECT min(id) FROM conversations)"
chay M2 "B01" "UPDATE conversations SET conversation_latest_seq = conversation_latest_seq + 1 WHERE id = (SELECT min(id) FROM conversations)"
chay M3 "B06" "DELETE FROM conversation_events WHERE (tenant_id, conversation_id, event_seq) = (SELECT tenant_id, conversation_id, event_seq FROM conversation_events WHERE event_type = 'REACTION_UPDATED' AND event_seq < (SELECT max(e2.event_seq) FROM conversation_events e2 WHERE e2.conversation_id = conversation_events.conversation_id) ORDER BY event_id LIMIT 1)"
chay M4 "B08" "UPDATE conversations SET conversation_external_key = conversation_external_key || 'x' WHERE id = (SELECT min(id) FROM conversations WHERE conversation_type = 1)"
chay M5 "D03 messages" "WITH m AS (SELECT x.id FROM messages x WHERE NOT EXISTS (SELECT 1 FROM message_reactions r WHERE r.message_id = x.id) AND NOT EXISTS (SELECT 1 FROM conversation_inbox h WHERE h.last_message_id = x.id) AND x.message_status = 1 ORDER BY x.id LIMIT 1), k AS (DELETE FROM message_ingestion_keys WHERE message_id IN (SELECT id FROM m)) DELETE FROM messages WHERE id IN (SELECT id FROM m)"
chay M6 "B12" "UPDATE message_ingestion_keys SET ingestion_direction = 'ECHO' WHERE (tenant_id, provider_connection_id, conversation_id, ingestion_direction, ingestion_key) = (SELECT tenant_id, provider_connection_id, conversation_id, ingestion_direction, ingestion_key FROM message_ingestion_keys WHERE ingestion_direction = 'INBOUND' ORDER BY message_id LIMIT 1)"
chay M7 "B15" "UPDATE conversation_inbox SET inbox_unread = NOT inbox_unread WHERE conversation_id = (SELECT min(conversation_id) FROM conversation_inbox)"
chay M8 "B16" "UPDATE conversation_inbox h SET last_message_id = (SELECT min(m.id) FROM messages m WHERE m.conversation_id = h.conversation_id) WHERE conversation_id = (SELECT conversation_id FROM messages GROUP BY 1 HAVING count(*) > 2 ORDER BY 1 LIMIT 1)"
chay M9 "B17" "UPDATE messages SET message_payload = '{\"x\": 1}' WHERE id = (SELECT min(id) FROM messages WHERE message_content_type = 'image' AND message_status = 1)"
chay M11 "D06 message_risk_labels" "DELETE FROM message_risk_labels WHERE id = (SELECT min(id) FROM message_risk_labels)"
chay M12 "B14" "UPDATE conversation_events SET event_payload = jsonb_set(event_payload, '{reactor_participant_id}', '\"0\"') WHERE event_id = (SELECT min(event_id) FROM conversation_events WHERE event_type = 'REACTION_UPDATED')"
chay M13 "B07" "INSERT INTO conversation_participants (tenant_id, conversation_id, participant_kind, provider_connection_id) SELECT v.tenant_id, v.id, 'CONNECTION', c.id FROM conversations v JOIN provider_connections c ON c.tenant_id = v.tenant_id AND c.id <> v.provider_connection_id WHERE v.id = (SELECT min(v2.id) FROM conversations v2 WHERE (SELECT count(*) FROM provider_connections c2 WHERE c2.tenant_id = v2.tenant_id) > 1) LIMIT 1"
chay M14 "D07" "UPDATE etl.doi_soat SET ly_do = '' WHERE (bang, legacy_id) = (SELECT bang, legacy_id FROM etl.doi_soat WHERE ket_cuc = 'QUARANTINED' LIMIT 1)"
chay M15 "D08" "UPDATE etl.doi_soat SET legacy_id = '999999999' WHERE (bang, legacy_id) = (SELECT bang, legacy_id FROM etl.doi_soat WHERE bang = 'zalo_workgpt_conversation' LIMIT 1)"
chay M10 "D01" "DELETE FROM etl.doi_soat WHERE (bang, legacy_id) = (SELECT bang, legacy_id FROM etl.doi_soat WHERE bang = 'zalo_workgpt_conversation' LIMIT 1)"
q -d postgres -c "DROP DATABASE IF EXISTS lab_chat_mut" >/dev/null 2>&1
echo "bản thật:"; q -d "$SRC" -A -t -F '|' < 20_kiem.sql | awk -F'|' '{n++; if ($2 != 0) bad++} END {print n " mục, " bad+0 " đỏ"}'
