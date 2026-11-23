#!/bin/bash
# bat-doc-tep.sh [hoan-tac] — 02/11/2026: bật cho cầu Zalo (18190) đọc tệp / ảnh chị gửi trong nhóm (phòng 1).
#   1. tạo vai eais_doc_chat trong Postgres CÓ SẴN của chat-crm (container chat-crm-lite-pg, không tạo container / DB mới):
#      CHỈ SELECT messages + conversation_participants, mật khẩu ngẫu nhiên chỉ nằm trong .env EAIS
#   2. thêm EAIS_CHATBRIDGE_{CHAT_DB_URL,FILE_ROOMS,FILE_HOSTS,IMAGE_ROOMS,IMAGE_HOSTS} vào .env EAIS (sao lưu .env.truoc-tep-0211)
#   3. thay bin/chatbridge bằng bản build từ w-prov (sao lưu chatbridge.truoc-tep-0211), khởi động lại cầu, kiểm dòng "đang nghe"
# hoan-tac: trả .env + binary cũ, khởi động lại cầu (vai DB để lại, vô hại: chỉ SELECT).
set -euo pipefail
D=/home/luannt/application/opensource/eais-wt
E=/home/luannt/application/opensource/enterprise-ai-control-layer/.env
PG=chat-crm-lite-pg
umask 077

if [ "${1:-}" = hoan-tac ]; then
  cp -p "$E.truoc-tep-0211" "$E" && cp -p "$D/bin/chatbridge.truoc-tep-0211" "$D/bin/chatbridge"
  "$D/bin/cau-zalo.sh" stop && "$D/bin/cau-zalo.sh" start
  exit
fi

grep -q '^EAIS_CHATBRIDGE_CHAT_DB_URL=' "$E" && { echo ".env đã có EAIS_CHATBRIDGE_CHAT_DB_URL — đã chạy rồi?"; exit 1; }
grep -q 'EAIS_CHATBRIDGE_CHAT_DB_URL' "$D/bin/cau-zalo.sh" || { echo "cau-zalo.sh chưa truyền biến CHAT_DB_URL / FILE_*"; exit 1; }
(cd "$D/w-prov" && go build -o "$D/out/chatbridge.moi" ./cmd/chatbridge)

# 1. vai chỉ đọc — mật khẩu đi qua stdin, không qua argv
PW=$(python3 -I -c 'import secrets; print(secrets.token_hex(16))')
docker exec -i "$PG" psql -v ON_ERROR_STOP=1 -q -U postgres -d portal_dev <<SQL
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'eais_doc_chat') THEN CREATE ROLE eais_doc_chat LOGIN; END IF;
END \$\$;
ALTER ROLE eais_doc_chat PASSWORD '$PW';
ALTER ROLE eais_doc_chat SET default_transaction_read_only = on;
GRANT CONNECT ON DATABASE portal_dev TO eais_doc_chat;
GRANT USAGE ON SCHEMA public TO eais_doc_chat;
GRANT SELECT ON public.messages, public.conversation_participants TO eais_doc_chat;
SQL
q() { docker exec -i -e PGPASSWORD="$PW" "$PG" psql -h 127.0.0.1 -U eais_doc_chat -d portal_dev -Atc "$1"; }
# tự kiểm: đọc được tin; KHÔNG đọc được bảng khác; KHÔNG ghi được
q "SELECT 'đọc tin phòng 1: ' || count(*) FROM messages WHERE conversation_id = 1"
if q "SELECT 1 FROM portal_accounts LIMIT 1" >/dev/null 2>&1; then echo "SAI: vai đọc được portal_accounts"; exit 1; fi
if q "BEGIN READ WRITE; UPDATE messages SET version = version WHERE false; COMMIT" >/dev/null 2>&1; then echo "SAI: vai ghi được messages"; exit 1; fi
echo "vai eais_doc_chat: chỉ đọc 2 bảng — đã kiểm (đọc được tin, bảng khác bị chặn, ghi bị chặn)"

# 2. .env
cp -p "$E" "$E.truoc-tep-0211"
cat >>"$E" <<EOF

# 02/11: cầu đọc tệp / ảnh chị gửi trong nhóm (vai eais_doc_chat: chỉ SELECT 2 bảng của chat-crm) — hoàn tác: eais-wt/bin/bat-doc-tep.sh hoan-tac
EAIS_CHATBRIDGE_CHAT_DB_URL=postgres://eais_doc_chat:$PW@127.0.0.1:15434/portal_dev?sslmode=disable
EAIS_CHATBRIDGE_FILE_ROOMS=1
EAIS_CHATBRIDGE_FILE_HOSTS=dlfl.vn,flchat.vn
EAIS_CHATBRIDGE_IMAGE_ROOMS=1
EAIS_CHATBRIDGE_IMAGE_HOSTS=zdn.vn
EOF

# 3. binary + khởi động lại
cp -p "$D/bin/chatbridge" "$D/bin/chatbridge.truoc-tep-0211"
mv "$D/out/chatbridge.moi" "$D/bin/chatbridge"
"$D/bin/cau-zalo.sh" stop
"$D/bin/cau-zalo.sh" start | tee "$D/out/bat-doc-tep.log"
grep -q 'phòng đọc tệp: \[1\], ngữ cảnh DB chat: true' "$D/out/bat-doc-tep.log" || { echo "SAI: dòng đang nghe không bật đọc tệp — chạy: $0 hoan-tac"; exit 1; }
echo "XONG: cầu đọc tệp + ảnh ở phòng 1."
