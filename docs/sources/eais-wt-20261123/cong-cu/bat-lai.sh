#!/bin/bash
# bat-lai.sh — bật lại bot của chị Kiều Oanh sau khi máy khởi động lại (02/11/2026). Chạy lại khi đang chạy thì không làm gì (mỗi bước tự bỏ qua).
# Thứ tự: PG eais-pg (dữ liệu trên volume eais_eais-pg-data, override pg-ben.override.yml) → proxy LLM planport 18080 → EAIS 18580 → cầu 18190.
# Mọi tiến trình bật bằng môi trường sạch (env -i): không mang biến của phiên đang gõ lệnh (bài học 02/11: proxy LLM — tên cũ subllm — từng giữ token phiên Claude).
# Volume mất / DB eais_ko trống / thiếu vector không gian đang dùng ⇒ DỪNG (ở đây và ở chốt của eais-ko.sh), không nhúng lại cả kho (~48 phút, tốn tiền khoá).
set -euo pipefail
D=/home/luannt/application/opensource/eais-wt
REPO=/home/luannt/application/opensource/enterprise-ai-control-layer
SACH=(env -i HOME="$HOME" USER="$(id -un)" PATH=/usr/bin:/bin) # id -un: cron/systemd có thể không đặt USER (set -u)

"${SACH[@]}" docker compose -p eais -f "$REPO/deploy/docker-compose.yml" -f "$D/pg-ben.override.yml" up -d --wait
so=$(docker exec eais-pg psql -U postgres -d eais_ko -Atc "select count(*) from documents" 2>/dev/null || echo 0)
# Vector của không gian nhúng đang dùng do chốt chot_nhung_ca_kho của eais-ko.sh kiểm (đếm đúng không gian; dump cũ có vector Gemini mà 0 Jina)
[ "$so" -gt 0 ] || { echo "DB eais_ko trống, chưa có, hoặc không đọc được (PG lỗi — kiểm \`docker ps\` trước): nạp dump mới nhất ở /home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/sao-luu-db (tạo vai eacl_app + eais_app trước) rồi chạy lại"; exit 1; }
echo "PG: eais_ko có $so tài liệu"

mkdir -p /tmp/claude-1000 # eais-ko.sh giữ khoá flock ở đây; thiếu thư mục thì flock trả 66
if [ -z "$(ss -ltnH 'sport = :18080')" ]; then
  # exec: subshell thành chính planport — không để bash đứng chờ giữ stdout của người gọi (lỗi lượt thử đầu 02/11)
  (umask 077 && cd /home/luannt/application/opensource/planport && exec setsid nohup "${SACH[@]}" bin/planport >>/tmp/planport.log 2>&1 </dev/null) & # umask: log nêu đường dẫn file credential
  for _ in $(seq 1 20); do [ -n "$(ss -ltnH 'sport = :18080')" ] && break; sleep 0.5; done
  [ -n "$(ss -ltnH 'sport = :18080')" ] || { echo "planport không lên — xem /tmp/planport.log"; exit 1; }
fi
echo "planport: đang nghe 18080"

"${SACH[@]}" TRA_LOI_MODEL=1 TRUY_HOI_LAI=1 W="$D/w-prov" "$D/bin/eais-ko.sh" start
"${SACH[@]}" "$D/bin/cau-zalo.sh" start
