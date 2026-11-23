#!/usr/bin/env bash
# Chạy một bộ đo .sql trên một DB của máy test 10.0.1.160, bằng psql trong image postgres:17 có sẵn (không kéo, không cài gì).
# TỪ 23/11 TỐI: chủ máy dặn dùng DB clone cục bộ để không chạm DB gốc → dùng chay_do_db_local.sh. Tệp này giữ để tái lập số cũ.
# Chuỗi kết nối lấy từ dòng 3 của ~/application/z-luannt-audit-ai.md, nạp thành biến môi trường libpq (_dsn_goc.sh): mật khẩu không
# nằm trong argv của lệnh nào (lượt soát 3, L-10: bản trước mở rộng "$DSN" trên máy nên lộ qua `ps`). Không in, không ghi ra đĩa.
# PGOPTIONS xin mặc định phiên chỉ đọc (default_transaction_read_only=on) và statement_timeout 60 giây. Đây là mặc định do client
# xin, không phải khoá phía server: vai superuser có thể SET lại.
# Dùng: bash chay_do_db_160.sh <tên DB> [tệp .sql trong thư mục này, mặc định do_db_160_chi_doc.sql]
set -euo pipefail
db=${1:?tên DB}
sql=${2:-do_db_160_chi_doc.sql}
here=$(cd "$(dirname "$0")" && pwd)
source "$here/_dsn_goc.sh"
nap_dsn_goc "$db"
export PGOPTIONS='-c default_transaction_read_only=on -c statement_timeout=60000'
timeout 600 docker run --rm -i --network host -e PGUSER -e PGPASSWORD -e PGHOST -e PGPORT -e PGDATABASE -e PGOPTIONS postgres:17 \
  psql -X -q -A -F $'\t' < "$here/$(basename "$sql")"
