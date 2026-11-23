#!/usr/bin/env bash
# Chạy một bộ đo .sql trên DB CLONE CỤC BỘ (container uat-workgpt-local-pg, cổng chỉ nghe 127.0.0.1), CHỈ ĐỌC, bằng vai thường
# workgpt_app (không superuser, không BYPASSRLS). Dùng bản clone để không chạm DB gốc của máy test (lời chủ máy 23/11).
# Phiên bị ép chỉ đọc phía server (default_transaction_read_only=on) và có statement_timeout 60 giây. Không cần mật khẩu, không in DSN.
# Bản clone chỉ có DB uat_workgpt_ai; bộ đo cron (do_db_160_cron_*.sql) cần DB ragbot_dev, không có trong bản clone.
# Dùng: bash chay_do_db_local.sh <tệp .sql trong thư mục này> [tên DB, mặc định uat_workgpt_ai]
set -euo pipefail
sql=${1:?tệp .sql}
db=${2:-uat_workgpt_ai}
here=$(cd "$(dirname "$0")" && pwd)
docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on -c statement_timeout=60000' uat-workgpt-local-pg \
  psql -U workgpt_app -d "$db" -X -q -A -F $'\t' < "$here/$(basename "$sql")"
