#!/usr/bin/env bash
# Vân tay DB nguồn (chỉ đọc): số dòng ghi/sửa/xoá tích luỹ của mọi bảng (pg_stat_user_tables) + số dòng sống.
# Chạy trước và sau khi dựng: diff rỗng = không có lệnh ghi nào vào nguồn.
docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on' uat-workgpt-local-pg psql -U workgpt_app -d uat_workgpt_ai -X -A -t -F '|' \
  -c "SELECT relname, n_tup_ins, n_tup_upd, n_tup_del, n_tup_hot_upd FROM pg_stat_user_tables ORDER BY relname"
