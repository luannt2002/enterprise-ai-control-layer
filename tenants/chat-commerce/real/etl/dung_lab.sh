#!/usr/bin/env bash
# Dựng DB lab của tenant app chat TỪ ĐẦU, kiểm, rồi mới đổi tên thành DB dùng thật. Không đụng DB nguồn (chỉ đọc).
#   1. DB build mới (tên có giờ) trên container lab   2. schema fork 01–05 + mở rộng 1x   3. nạp nguồn vào legacy_src
#   4. ETL lõi   5. đối soát   6. cổng (D*, B*) — trượt là dừng, DB cũ giữ nguyên
#   7. vân tay đích   8. bỏ schema tạm (legacy_src, etl), ghi lab_meta   9. đổi tên: lab_chat → lab_chat_cu_<giờ>, build → lab_chat
#  10. dump lab_chat vào thư mục real/db/ (có trên git: repo private; token trong nội dung tin đã che trước khi commit)
# Dùng: dung_lab.sh [--khong-doi-ten]   (--khong-doi-ten: dựng + kiểm, giữ DB build để so, không đổi tên, không dump)
set -euo pipefail
cd "$(dirname "$0")"
CT="${DST_CT:-eais-lab-pg}"
SCHEMA_DIR="../../lab/schema"
TS="$(date -u +%Y%m%d%H%M%S)"
BUILD="lab_chat_build_$TS"
DOI_TEN=1; [ "${1:-}" = "--khong-doi-ten" ] && DOI_TEN=0
q() { docker exec -i "$CT" psql -U postgres -X -q -v ON_ERROR_STOP=1 "$@"; }

echo "== 1. tạo $BUILD"
q -d postgres -c "CREATE DATABASE $BUILD"
echo "== 2. schema fork + mở rộng"
cat "$SCHEMA_DIR"/0[1-5]-*.sql "$SCHEMA_DIR"/1[0-9]-*.sql | q -d "$BUILD" >/dev/null
echo "== 3. nạp nguồn (chỉ đọc)"
bash 00_nap_nguon.sh "$BUILD" >/dev/null
echo "== 4. ETL lõi + mở rộng"
q -d "$BUILD" < 10_etl_loi.sql >/dev/null
q -d "$BUILD" < 12_etl_mo_rong.sql >/dev/null
echo "== 5. đối soát"
q -d "$BUILD" < 15_doi_soat.sql >/dev/null
echo "== 6. cổng"
ket=$(q -d "$BUILD" -A -t -F '|' < 20_kiem.sql)
echo "$ket"
loi=$(awk -F'|' '$2 != 0' <<<"$ket" | wc -l)
so_kiem=$(wc -l <<<"$ket")
if [ "$so_kiem" -lt 20 ] || [ "$loi" -ne 0 ]; then
  echo "CỔNG TRƯỢT: $loi/$so_kiem mục vi phạm (hoặc thiếu mục kiểm). Giữ $BUILD để xem; DB lab cũ không đổi." >&2
  exit 1
fi
echo "CỔNG ĐẠT: $so_kiem/$so_kiem mục = 0"
echo "== 7. vân tay đích"
q -d "$BUILD" -A -t -F '|' < 22_van_tay.sql > "van_tay_$BUILD.txt"
wc -l < "van_tay_$BUILD.txt"
[ "$DOI_TEN" = 1 ] || { echo "giữ $BUILD (không đổi tên)"; exit 0; }
echo "== 8. bỏ schema tạm, ghi lab_meta"
nguon=$(q -d "$BUILD" -A -t -c "SELECT md5(string_agg(bang || '=' || so_dong, ',' ORDER BY bang)) FROM legacy_src._dem_nguon")
q -d "$BUILD" -c "DROP SCHEMA legacy_src CASCADE; DROP SCHEMA etl CASCADE;
  INSERT INTO lab_meta (schema_fork_from, etl_version, source_fingerprint, note)
  VALUES ('chat-crm 40e509f (schema đổi lần cuối 1b64ad7, 2026-10-29)', 'etl-lab-chat 2026-11-23', '$nguon',
          'Dữ liệu thật của app chat đời trước, nạp một lần; không đồng bộ tiếp.')"
echo "== 9. đổi tên"
co_cu=$(q -d postgres -A -t -c "SELECT count(*) FROM pg_database WHERE datname = 'lab_chat'")
if [ "$co_cu" = 1 ]; then q -d postgres -c "ALTER DATABASE lab_chat RENAME TO lab_chat_cu_$TS"; fi
q -d postgres -c "ALTER DATABASE $BUILD RENAME TO lab_chat"
# vai thường cho code lab của EAIS (không superuser, không BYPASSRLS), chỉ đọc/ghi dữ liệu
q -d lab_chat -c "DO \$\$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'lab_app') THEN
    CREATE ROLE lab_app LOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE; END IF; END \$\$;
  GRANT CONNECT ON DATABASE lab_chat TO lab_app; GRANT USAGE ON SCHEMA public TO lab_app;
  GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO lab_app;
  GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO lab_app;"
echo "== 10. dump"
mkdir -p ../db
docker exec "$CT" pg_dump -U postgres -d lab_chat -Fc > "../db/lab_chat_$TS.dump"
sha256sum "../db/lab_chat_$TS.dump" | tee "../db/lab_chat_$TS.dump.sha256"
echo "XONG: lab_chat (dump ../db/lab_chat_$TS.dump)"
