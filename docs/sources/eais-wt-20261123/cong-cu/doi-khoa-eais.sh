#!/bin/bash
# doi-khoa-eais.sh <PORT> <O> — 03/11/2026: khởi động lại MỘT tiến trình eais (do eais-ko.sh quản: $O/eais, $O/eais.pid) với ĐÚNG binary + tham số + môi
# trường đang chạy, chỉ thay giá trị các biến khoá đọc lại từ .env của repo EAIS (EAIS_EMBED_API_KEY, EAIS_RERANK_API_KEY, EAIS_ANSWER_API_KEY nếu có
# trong tiến trình). KHÔNG build, KHÔNG migrate, KHÔNG nạp lại kho. Khoá không lên argv, không in. Sau khi bật: tên biến cũ = mới, /healthz ok.
set -euo pipefail
PORT=$1 O=$2
ENVF=/home/luannt/application/opensource/enterprise-ai-control-layer/.env
BIN=$O/eais PIDF=$O/eais.pid LOG=$O/eais.log
cu=$(cat "$PIDF"); [ "$(readlink "/proc/$cu/exe")" = "$BIN" ] || { echo "pid $cu không phải $BIN"; exit 1; }
umask 077; envf=$(mktemp); trap 'rm -f "$envf"' EXIT
python3 -I - "/proc/$cu/environ" "$ENVF" "$envf" <<'P'
import re, sys
old = open(sys.argv[1], "rb").read().split(b"\0")
new = {}
for line in open(sys.argv[2], encoding="utf-8"):
    m = re.match(r"^(EAIS_(?:EMBED|RERANK|ANSWER)_API_KEY)=(.*)$", line.strip())
    if m:
        new[m.group(1)] = m.group(2).strip().strip('"').strip("'")
out, changed = [], []
for kv in old:
    if not kv:
        continue
    k, _, v = kv.decode().partition("=")
    if k in new and new[k] and new[k] != v:
        v = new[k]; changed.append(k)
    out.append(f"{k}={v}")
open(sys.argv[3], "wb").write(b"\0".join(x.encode() for x in out) + b"\0")
print("biến khoá đổi:", ",".join(changed) or "(không)")
P
mapfile -d '' argv <"/proc/$cu/cmdline"
kill "$cu"; for _ in $(seq 1 40); do kill -0 "$cu" 2>/dev/null || break; sleep 0.5; done
kill -0 "$cu" 2>/dev/null && { echo "pid $cu chưa thoát"; exit 1; }
(
  for v in $(compgen -e); do declare +x "$v" 2>/dev/null || true; done
  while IFS= read -r -d '' kv; do export "$kv"; done <"$envf"
  exec setsid "$BIN" "${argv[@]:1}" >>"$LOG" 2>&1 </dev/null
) &
moi=$!
for _ in $(seq 1 40); do [ "$(ss -ltnpH "sport = :$PORT" | grep -oP 'pid=\K[0-9]+' | head -1 || true)" = "$moi" ] && break; sleep 0.5; done
[ "$(readlink "/proc/$moi/exe" 2>/dev/null)" = "$BIN" ] || { echo "KHÔNG bật được, cuối log:"; tail -5 "$LOG"; exit 1; }
echo "$moi" >"$PIDF"
diff <(tr '\0' '\n' <"$envf" | cut -d= -f1 | sort) <(tr '\0' '\n' <"/proc/$moi/environ" | cut -d= -f1 | sort) >/dev/null || { echo "SAI: tên biến khác"; exit 1; }
echo "đã khởi động lại: pid $cu → $moi (cổng $PORT, cùng binary, không nạp lại)"; curl -s "http://127.0.0.1:$PORT/healthz"; echo
