#!/usr/bin/env bash
# Nạp các bảng nguồn cần cho ETL vào schema legacy_src của DB build (DB lab), CHỈ ĐỌC phía nguồn.
# - Nguồn: container bản chép local của hệ cũ, vai thường + default_transaction_read_only=on (không ghi được).
# - Bỏ hẳn cột bí mật ngay từ lúc chép (mật khẩu, khoá API, token, imei, agent, mã mời).
# - Kiểu do người dùng định nghĩa (enum/domain) đổi thành text; cột giữ đúng tên (kể cả chữ hoa như "cliMsgId").
# - Ghi số dòng nguồn từng bảng vào legacy_src._dem_nguon (đầu vào của cổng đối soát).
# Dùng: 00_nap_nguon.sh <db build>
set -euo pipefail
DB="${1:?thiếu tên DB build}"
SRC_CT="${SRC_CT:-uat-workgpt-local-pg}"; SRC_DB="${SRC_DB:-uat_workgpt_ai}"; SRC_ROLE="${SRC_ROLE:-workgpt_app}"
DST_CT="${DST_CT:-eais-lab-pg}"
RO='-c default_transaction_read_only=on -c statement_timeout=300000'
src() { docker exec -i -e PGOPTIONS="$RO" "$SRC_CT" psql -U "$SRC_ROLE" -d "$SRC_DB" -X -q -v ON_ERROR_STOP=1 "$@"; }
dst() { docker exec -i "$DST_CT" psql -U postgres -d "$DB" -X -q -v ON_ERROR_STOP=1 "$@"; }

TABLES="zalo_workgpt_customer zalo_workgpt_bot zalo_workgpt_account_and_bot conv_permission zalo_workgpt_user_chat
zalo_workgpt_bot_connect_user zalo_workgpt_conversation zalo_workgpt_group zalo_workgpt_group_detail
zalo_workgpt_setting_bot_reply_group zalo_workgpt_messages zalo_workgpt_message_reactions zalo_workgpt_tag
zalo_workgpt_tag_user zalo_workgpt_pinned_messages conv_assignment_log zalo_workgpt_time_sla
zalo_workgpt_sla_notification_log funnel_stages chat_funnel_logs zalo_workgpt_audit_messages zalo_workgpt_prompt
zalo_workgpt_customer_document zalo_workgpt_user_documents zalo_workgpt_call_logs crm_persons crm_person_links
ai_assist_suggestions ai_assist_feedback ai_assist_usage organizations organization_members organization_bots
zalo_workgpt_google_storage_upload"
SECRET="'user_password','key_customer','key_token','imei','agent','invite_token_hash'"

dst -c "DROP SCHEMA IF EXISTS legacy_src CASCADE; CREATE SCHEMA legacy_src; CREATE TABLE legacy_src._dem_nguon (bang text PRIMARY KEY, so_dong bigint NOT NULL)"
for t in $TABLES; do
  # DDL (cột + kiểu) và danh sách cột SELECT, sinh từ catalog nguồn; kiểu ngoài pg_catalog → text / text[].
  meta=$(src -A -t -F $'\t' -c "SELECT string_agg(format('%I %s', a.attname, CASE WHEN n.nspname <> 'pg_catalog' THEN CASE WHEN t.typcategory = 'A' THEN 'text[]' ELSE 'text' END ELSE format_type(a.atttypid, a.atttypmod) END), ', ' ORDER BY a.attnum),
       string_agg(CASE WHEN n.nspname <> 'pg_catalog' THEN format('%I::text', a.attname) ELSE format('%I', a.attname) END, ', ' ORDER BY a.attnum),
       string_agg(format('%I', a.attname), ', ' ORDER BY a.attnum)
FROM pg_attribute a JOIN pg_type t ON t.oid = a.atttypid JOIN pg_namespace n ON n.oid = t.typnamespace
WHERE a.attrelid = 'public.$t'::regclass AND a.attnum > 0 AND NOT a.attisdropped AND a.attname NOT IN ($SECRET)")
  ddl=$(cut -f1 <<<"$meta"); sel=$(cut -f2 <<<"$meta"); cols=$(cut -f3 <<<"$meta")
  dst -c "CREATE TABLE legacy_src.$t ($ddl)"
  src -c "\\copy (SELECT $sel FROM public.$t) TO STDOUT" | dst -c "\\copy legacy_src.$t ($cols) FROM STDIN"
  n_src=$(src -A -t -c "SELECT count(*) FROM public.$t")
  n_dst=$(dst -A -t -c "SELECT count(*) FROM legacy_src.$t")
  [ "$n_src" = "$n_dst" ] || { echo "LỆCH khi chép $t: nguồn $n_src, staging $n_dst" >&2; exit 1; }
  dst -c "INSERT INTO legacy_src._dem_nguon VALUES ('$t', $n_src)"
  printf '%-40s %8s\n' "$t" "$n_src"
done
