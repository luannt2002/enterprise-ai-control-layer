#!/bin/bash
# cau-zalo.sh start|stop|status — cầu webhook chat-crm → model (cmd/chatbridge, chế độ llm) cho bot Zalo cá nhân.
# Cấu hình đọc từ .env của EAIS; tiến trình chỉ nhận đúng các biến EAIS_CHATBRIDGE_* (env -i), không in khoá.
# Log của cầu không chứa câu hỏi / câu trả lời / request_id / khoá (thiết kế của cầu): chỉ mã, thời gian, message_id.
set -euo pipefail
D=/home/luannt/application/opensource/eais-wt
BIN=$D/bin/chatbridge LOG=$D/out/cau-zalo.log PIDF=$D/out/cau-zalo.pid
ENVF=/home/luannt/application/opensource/enterprise-ai-control-layer/.env
ADDR=127.0.0.1:18190

dang_chay() { [ -f "$PIDF" ] && kill -0 "$(cat "$PIDF")" 2>/dev/null; }

case "${1:-status}" in
start)
  if dang_chay; then echo "đang chạy pid $(cat "$PIDF")"; exit 0; fi
  set -a; . "$ENVF"; set +a
  # phòng đi EAIS (EAIS_CHATBRIDGE_EAIS_ROOMS): có danh sách thì phải có URL + token; bật xong kiểm dòng "đang nghe" in đúng danh sách
  if [ -n "${EAIS_CHATBRIDGE_EAIS_ROOMS:-}" ] && { [ -z "${EAIS_CHATBRIDGE_EAIS_URL:-}" ] || [ -z "${EAIS_CHATBRIDGE_EAIS_TOKEN:-}" ]; }; then
    echo "có EAIS_CHATBRIDGE_EAIS_ROOMS mà thiếu EAIS_CHATBRIDGE_EAIS_URL / _TOKEN"; exit 1
  fi
  # 02/11: subllm đòi trường provider — thiếu thì mọi lượt model nhận 400; không bật còn hơn chạy hỏng lặng lẽ
  [ -n "${EAIS_MODEL_GATEWAY_PROVIDER:-}" ] || { echo "thiếu EAIS_MODEL_GATEWAY_PROVIDER trong .env (tên tài khoản ở subllm)"; exit 1; }
  truoc=$(stat -c %s "$LOG" 2>/dev/null || echo 0)
  setsid env -i PATH=/usr/bin:/bin \
    EAIS_CHATBRIDGE_EAIS_ROOMS="${EAIS_CHATBRIDGE_EAIS_ROOMS:-}" EAIS_CHATBRIDGE_EAIS_URL="${EAIS_CHATBRIDGE_EAIS_URL:-}" \
    EAIS_CHATBRIDGE_EAIS_TOKEN="${EAIS_CHATBRIDGE_EAIS_TOKEN:-}" \
    EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM="${EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM:-}" \
    EAIS_CHATBRIDGE_FALLBACK_SYSTEM_PROMPT="${EAIS_CHATBRIDGE_FALLBACK_SYSTEM_PROMPT:-}" EAIS_CHATBRIDGE_FALLBACK_LABEL="${EAIS_CHATBRIDGE_FALLBACK_LABEL:-}" \
    EAIS_CHATBRIDGE_ADDR=$ADDR EAIS_CHATBRIDGE_MODE=llm \
    EAIS_CHATBRIDGE_KEY="$EAIS_CHATBRIDGE_KEY" EAIS_CHATBRIDGE_CALLBACK_HOSTS="$EAIS_CHATBRIDGE_CALLBACK_HOSTS" \
    EAIS_CHATBRIDGE_LLM_BASE_URL="$EAIS_MODEL_BASE_URL" EAIS_CHATBRIDGE_LLM_MODEL="$EAIS_MODEL" \
    EAIS_CHATBRIDGE_LLM_PROVIDER="${EAIS_MODEL_GATEWAY_PROVIDER:-}" \
    EAIS_CHATBRIDGE_LLM_API_KEY="$EAIS_MODEL_API_KEY" \
    EAIS_CHATBRIDGE_LLM_SYSTEM_PROMPT="${EAIS_CHATBRIDGE_LLM_SYSTEM_PROMPT:-}" \
    EAIS_CHATBRIDGE_CHAT_DB_URL="${EAIS_CHATBRIDGE_CHAT_DB_URL:-}" \
    EAIS_CHATBRIDGE_FILE_ROOMS="${EAIS_CHATBRIDGE_FILE_ROOMS:-}" EAIS_CHATBRIDGE_FILE_HOSTS="${EAIS_CHATBRIDGE_FILE_HOSTS:-}" \
    EAIS_CHATBRIDGE_IMAGE_ROOMS="${EAIS_CHATBRIDGE_IMAGE_ROOMS:-}" EAIS_CHATBRIDGE_IMAGE_HOSTS="${EAIS_CHATBRIDGE_IMAGE_HOSTS:-}" \
    "$BIN" >>"$LOG" 2>&1 </dev/null &
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    pid=$(ss -ltnpH "sport = :${ADDR##*:}" | grep -oP 'pid=\K[0-9]+' | head -1 || true)
    [ -n "$pid" ] && break; sleep 0.5
  done
  if [ -z "${pid:-}" ]; then echo "KHÔNG bật được, cuối log:"; tail -5 "$LOG"; exit 1; fi
  echo "$pid" >"$PIDF"; echo "đã bật pid $pid ở http://$ADDR (log $LOG)"
  for _ in 1 2 3 4 5 6 7 8 9 10; do dong=$(tail -c +$((truoc + 1)) "$LOG" | grep 'đang nghe' | tail -1); [ -n "$dong" ] && break; sleep 0.5; done
  echo "$dong"
  if [ -n "${EAIS_CHATBRIDGE_EAIS_ROOMS:-}" ] && ! grep -q "phòng đi EAIS: \[$(echo "$EAIS_CHATBRIDGE_EAIS_ROOMS" | tr ',' ' ')\]" <<<"$dong"; then
    echo "dòng đang nghe không có đúng phòng EAIS (binary cũ?) — tắt"; kill "$pid"; rm -f "$PIDF"; exit 1
  fi
  # bản lai (KO-9): cờ dự phòng bật thì dòng "đang nghe" phải báo "dự phòng model: true" — binary cũ không biết cờ này
  if [ "${EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM:-}" = 1 ] && ! grep -q "dự phòng model: true" <<<"$dong"; then
    echo "cờ dự phòng bật mà dòng đang nghe không báo (binary cũ?) — tắt"; kill "$pid"; rm -f "$PIDF"; exit 1
  fi
  ;;
stop)
  if ! dang_chay; then echo "không chạy"; rm -f "$PIDF"; exit 0; fi
  kill "$(cat "$PIDF")"
  for _ in $(seq 1 50); do dang_chay || break; sleep 0.5; done
  dang_chay && { echo "chưa tắt sau 25 giây, pid $(cat "$PIDF")"; exit 1; }
  rm -f "$PIDF"; echo "đã tắt"; tail -1 "$LOG"
  ;;
status)
  if dang_chay; then echo "đang chạy pid $(cat "$PIDF")"; ss -ltnp "sport = :${ADDR##*:}" | tail -n +2; else echo "không chạy"; fi
  ;;
*) echo "dùng: $0 start|stop|status"; exit 2 ;;
esac
