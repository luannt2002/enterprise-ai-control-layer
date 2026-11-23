#!/usr/bin/env bash
# Dựng lại DB clone cục bộ GIỐNG DB GỐC của máy test (kiểu cột, index, ràng buộc, sequence, default, trigger), thay cho bản
# dựng qua SQLite (bản đó mất kiểu: timestamp → timestamptz, text[] → text). Lời chủ máy 23/11: "sửa chuẩn bản postgres để
# chạy được, có database để support flow".
#
# An toàn:
#   - DB gốc chỉ bị ĐỌC, mỗi lần bằng một pg_dump trong giao dịch chỉ đọc (pg_dump tự đặt READ ONLY; thêm
#     default_transaction_read_only=on). Không ghi gì lên máy test.
#   - Dữ liệu đi thẳng theo ống pg_dump → pg_restore, không để lại tệp dump trung gian.
#   - Khôi phục vào DB TẠM <db>_goc; chỉ đổi tên sau khi kiểm đạt. Bản cũ giữ dưới tên <db>_tu_sqlite, không xoá. Bước nào
#     gặp tên đã tồn tại thì dừng, không DROP.
#   - Chuỗi kết nối DB gốc lấy từ dòng 3 của ~/application/z-luannt-audit-ai.md vào biến môi trường, chỉ được mở rộng BÊN TRONG
#     container (sh -c '…"$DSN"…'), không nằm trong argv của lệnh docker trên máy, không in, không ghi ra đĩa.
#
# Dùng: bash sao_db_goc_ve_local.sh <bước> [tên DB, mặc định uat_workgpt_ai]
#   kiem-goc   lấy schema DB gốc (không dữ liệu) làm chuẩn so sánh; in phiên bản server và extension
#   sao        pg_dump DB gốc | pg_restore vào DB tạm <db>_goc trong container cục bộ; log lỗi ở local_db/kiem/restore.log
#   kiem       so schema DB tạm với schema gốc (bỏ dòng owner/quyền), so số dòng từng bảng với bản clone hiện hành
#   doi-ten    <db> → <db>_tu_sqlite, <db>_goc → <db> (chỉ khi không có kết nối mở)
#   cap-quyen  vai thường workgpt_app (NOSUPERUSER NOBYPASSRLS): quyền bảng như script cũ, thêm quyền sequence cho INSERT
#   xuat-sql   dời các tệp xuất cũ vào local_db/cu-tu-sqlite/, xuất bản .sql thuần từ DB đã khôi phục (quyền 600)
set -euo pipefail
step=${1:?bước: kiem-goc | sao | kiem | doi-ten | cap-quyen | xuat-sql}
db=${2:-uat_workgpt_ai}
C=uat-workgpt-local-pg
L=$HOME/application/opensource/audit-ai-flow-enterprise/local_db
K=$L/kiem
umask 077
mkdir -p "$K"

source "$(cd "$(dirname "$0")" && pwd)/_dsn_goc.sh"
goc() { # chạy một lệnh client PostgreSQL 17 nối tới DB gốc; kết nối đi qua biến môi trường libpq, không qua argv (lượt soát 3, L-10)
  ( nap_dsn_goc "$db" && export PGOPTIONS='-c default_transaction_read_only=on' &&
    docker run --rm -i --network host -e PGUSER -e PGPASSWORD -e PGHOST -e PGPORT -e PGDATABASE -e PGOPTIONS postgres:17 sh -c "$1" )
}
loc() { docker exec -i "$C" psql -U postgres -X -q -A -t -v ON_ERROR_STOP=1 "$@"; }
co_db() { [ "$(loc -d postgres -c "SELECT count(*) FROM pg_database WHERE datname = '$1'")" = 1 ]; }
chuan_hoa_schema() { # bỏ phần khác nhau không thuộc cấu trúc: chú thích, dòng trống, owner/quyền, SET, lệnh của pg_dump 17.6+
  grep -vE '^(--|$|SET |SELECT pg_catalog\.set_config|ALTER .* OWNER TO|GRANT |REVOKE |\\restrict|\\unrestrict)' | grep -v 'ALTER DEFAULT PRIVILEGES'
}

case "$step" in
kiem-goc)
  goc 'pg_dump --schema-only --no-owner --no-privileges' > "$K/schema_goc.sql"
  echo "schema gốc: $(wc -l < "$K/schema_goc.sql") dòng → $K/schema_goc.sql"
  grep -m1 -E '^-- Dumped from database version' "$K/schema_goc.sql" || true
  echo "extension: $(grep -oE '^CREATE EXTENSION IF NOT EXISTS [a-z_0-9"]+' "$K/schema_goc.sql" | awk '{print $6}' | tr '\n' ' ')"
  echo "bảng: $(grep -cE '^CREATE TABLE ' "$K/schema_goc.sql"), bảng bật RLS: $(grep -cE 'ENABLE ROW LEVEL SECURITY' "$K/schema_goc.sql")"
  ;;
sao)
  co_db "${db}_goc" && { echo "DB tạm ${db}_goc đã có; xoá tay nếu chắc rồi chạy lại" >&2; exit 3; }
  loc -d postgres -c "CREATE DATABASE ${db}_goc"
  set +e
  goc 'pg_dump -Fc --no-owner --no-privileges' \
    | docker exec -i "$C" pg_restore -U postgres -d "${db}_goc" --no-owner --no-privileges 2> "$K/restore.log"
  rc=("${PIPESTATUS[@]}")
  set -e
  echo "pg_dump rc=${rc[0]} pg_restore rc=${rc[1]}; dòng lỗi trong restore.log: $(grep -c 'error:' "$K/restore.log" || true)"
  ;;
kiem)
  docker exec "$C" pg_dump -U postgres --schema-only --no-owner --no-privileges -d "${db}_goc" > "$K/schema_ban_sao.sql"
  if diff <(chuan_hoa_schema < "$K/schema_goc.sql") <(chuan_hoa_schema < "$K/schema_ban_sao.sql") > "$K/schema.diff"; then
    echo "schema: KHỚP gốc (đã bỏ dòng owner/quyền/SET/chú thích)"
  else
    echo "schema: LỆCH $(grep -c '^[<>]' "$K/schema.diff") dòng → $K/schema.diff"
  fi
  # PG17 in lại biểu thức "varchar = ANY (ARRAY[…])" của CHECK và điều kiện index khác PG16 (cùng nghĩa). Bỏ riêng phần ép kiểu và
  # ngoặc rồi so lại. Đã phá thử 23/11: đổi một giá trị cho phép → 4 dòng lệch; đổi kiểu timestamp → 6 dòng lệch (vẫn bắt).
  bieu_thuc() { sed -E 's/::character varying//g; s/::text\[\]//g; s/::text//g; s/[()]//g'; }
  n=$(diff <(chuan_hoa_schema < "$K/schema_goc.sql" | bieu_thuc) <(chuan_hoa_schema < "$K/schema_ban_sao.sql" | bieu_thuc) | grep -c '^[<>]' || true)
  echo "schema sau khi bỏ khác biệt cách in biểu thức PG16 → PG17: $n dòng lệch"
  dem='SELECT table_name, (xpath($$/row/c/text()$$, query_to_xml(format($$select count(*) as c from public.%I$$, table_name), false, true, $$$$)))[1]::text::bigint FROM information_schema.tables WHERE table_schema = $$public$$ AND table_type = $$BASE TABLE$$ ORDER BY 1'
  loc -F ' ' -d "${db}_goc" -c "$dem" > "$K/dem_ban_sao.txt"
  if co_db "$db"; then
    loc -F ' ' -d "$db" -c "$dem" > "$K/dem_clone_cu.txt"
    echo "số bảng: bản sao $(wc -l < "$K/dem_ban_sao.txt"), clone cũ $(wc -l < "$K/dem_clone_cu.txt")"
    echo "tổng dòng: bản sao $(awk '{s+=$2} END {print s}' "$K/dem_ban_sao.txt"), clone cũ $(awk '{s+=$2} END {print s}' "$K/dem_clone_cu.txt")"
    diff "$K/dem_clone_cu.txt" "$K/dem_ban_sao.txt" > "$K/dem.diff" && echo "số dòng từng bảng: khớp clone cũ" || echo "số dòng lệch ở $(grep -c '^>' "$K/dem.diff") bảng → $K/dem.diff"
  fi
  loc -F ' | ' -d "${db}_goc" -c "SELECT table_name, column_name, data_type FROM information_schema.columns WHERE (table_name, column_name) IN (('zalo_workgpt_messages','time'), ('zalo_workgpt_audit_messages','category'), ('zalo_workgpt_conversation','last_time')) ORDER BY 1"
  ;;
doi-ten)
  co_db "${db}_tu_sqlite" && { echo "${db}_tu_sqlite đã có; dừng" >&2; exit 3; }
  co_db "${db}_goc" || { echo "chưa có ${db}_goc; chạy bước sao trước" >&2; exit 3; }
  n=$(loc -d postgres -c "SELECT count(*) FROM pg_stat_activity WHERE datname IN ('$db', '${db}_goc')")
  [ "$n" = 0 ] || { echo "còn $n kết nối mở tới $db / ${db}_goc; đóng rồi chạy lại" >&2; exit 3; }
  co_db "$db" && loc -d postgres -c "ALTER DATABASE $db RENAME TO ${db}_tu_sqlite"
  loc -d postgres -c "ALTER DATABASE ${db}_goc RENAME TO $db"
  loc -d postgres -c "SELECT datname FROM pg_database WHERE NOT datistemplate ORDER BY 1" | tr '\n' ' '; echo
  ;;
cap-quyen)
  loc -d "$db" <<SQL
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'workgpt_app') THEN
    CREATE ROLE workgpt_app WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS;
  END IF;
END \$\$;
GRANT CONNECT ON DATABASE $db TO workgpt_app;
GRANT USAGE, CREATE ON SCHEMA public TO workgpt_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO workgpt_app;
GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO workgpt_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO workgpt_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO workgpt_app;
SQL
  loc -F ' | ' -d "$db" -c "SELECT rolname, rolsuper, rolbypassrls FROM pg_roles WHERE rolname = 'workgpt_app'"
  ;;
xuat-sql)
  mkdir -p "$L/cu-tu-sqlite"
  for f in "${db}_postgres.sql" export_manifest.json "$db.sqlite"; do
    [ -e "$L/$f" ] && [ ! -e "$L/cu-tu-sqlite/$f" ] && mv "$L/$f" "$L/cu-tu-sqlite/$f"
  done
  docker exec "$C" pg_dump -U postgres --no-owner --no-privileges -d "$db" > "$L/${db}_postgres.sql"
  chmod 600 "$L/${db}_postgres.sql"
  ls -la "$L/${db}_postgres.sql"
  ;;
*) echo "bước lạ: $step" >&2; exit 2 ;;
esac
