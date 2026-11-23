#!/bin/bash
# thu-proxy-da-phuong-thuc.sh — gửi 5 payload (chữ · ảnh base64 · ảnh URL https · PDF base64 · gộp) tới proxy model cục bộ.
# Dữ liệu thử TỰ TẠO (ảnh có chữ "EAIS-TEST 123" + hình tròn đỏ; PDF "HOP DONG SO 456", giá trị 12.500.000) — KHÔNG dùng dữ liệu khách.
# Đúng khi: T2 nêu "EAIS-TEST 123" / hình tròn đỏ; T3 nêu vật trong ảnh; T4 nêu số 456 / 12.500.000. Model nói "chưa thấy ảnh/tệp" = proxy bỏ phần đó.
set -eu; cd /tmp/claude-1000/-home-luannt-application/477a7da9-11cb-4a8e-ad01-6f9902c41f60/scratchpad/thu-da-phuong-thuc; set -a; . /home/luannt/application/opensource/enterprise-ai-control-layer/.env; set +a
python3 -I /tmp/claude-1000/-home-luannt-application/477a7da9-11cb-4a8e-ad01-6f9902c41f60/scratchpad/thu-da-phuong-thuc/goi.py "$EAIS_MODEL_BASE_URL" "$EAIS_MODEL" "$EAIS_MODEL_API_KEY"
