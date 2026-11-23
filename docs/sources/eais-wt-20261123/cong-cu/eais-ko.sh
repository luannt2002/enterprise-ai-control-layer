#!/bin/bash
# eais-ko.sh start|stop|status|doi-ban — EAIS cho MỘT tenant chỉ-tài-liệu, CHỈ TRÊN MÁY (KO-3). Ngoài repo; dữ liệu thật không vào repo.
#   start: build eais từ cây $W · tạo DB nếu PG (tmpfs) vừa khởi động lại · migrate · chép kho (rsync, mirror) · ingest · serve -dev loopback
#   Tiến trình eais chỉ nhận PATH + DSN — không nạp .env, nên không có biến model / embedding / rerank / viết lại nào. migrate / ingest chạy dưới
#   `env -i`. serve: môi trường dựng bằng builtin (`declare +x` mọi biến rồi export đúng PATH + DSN [+ biến vai ANSWER]) để khoá không lên argv —
#   KHÔNG tương đương `env -i`: mục môi trường có tên không phải định danh shell và hàm export (BASH_FUNC_…) vẫn lọt sang serve; soat_bien bên dưới
#   bắt chúng và TẮT (đóng khi lỗi), nên chạy script từ môi trường có các mục đó thì serve không bật được.
#   Ngoại lệ DUY NHẤT (KO-5s, D-RAG-08): TRA_LOI_MODEL=1 thì thêm biến vai ANSWER (model sinh câu S8) EAIS_ANSWER_PROVIDER / _BASE_URL /
#   _MODEL / _API_KEY / _MAX_RETRIES / _GATEWAY_PROVIDER (02/11: cổng subllm đòi trường provider — BẮT BUỘC), lấy TRỌN MỘT vai từ .env của repo EAIS chính, không ghép: .env có bất kỳ EAIS_ANSWER_* nào thì chỉ dùng
#   vai ANSWER, không thì chép vai MODEL (EAIS_MODEL cho _MODEL); thiếu biến nào (trừ MAX_RETRIES) hay BASE_URL không phải loopback (A3 của tenant:
#   chỉ gửi qua proxy cục bộ) thì không bật. Không sửa .env, không in giá trị. Serve chỉ gọi model khi pack cũng bật answer_model.
#   Không đặt TRA_LOI_MODEL=1 thì EAIS_ANSWER_* là biến lạ như mọi biến khác (status của tiến trình bật model cũng cần TRA_LOI_MODEL=1).
#   Sau khi bật, soát /proc/<pid>/environ: có biến ngoài danh sách cho phép, hoặc KHÔNG đọc được environ, thì tắt ngay (đóng khi lỗi).
#   stop và nhánh hết giờ của start chỉ kill khi /proc/<pid>/exe đúng là binary eais của script (pid có thể đã bị tiến trình khác dùng lại).
#   Mọi lần kill chờ tiến trình thoát (trần 20 giây) rồi mới trả về.
# Biến đè được: W (cây mã), GOI (thư mục có pack/, world.yaml, kho/), PORT, DB, O (thư mục chạy: binary, log, pid, bản chép kho),
# CHO (số nhịp 0,5 giây chờ cổng, mặc định 40), ENVF (.env để lấy biến vai ANSWER khi TRA_LOI_MODEL=1), PATH_SERVE (PATH của tiến trình serve và
# của lệnh bật nó, mặc định /usr/bin:/bin — chỉ để phép thử đặt bộ ghi argv đứng đầu; chỉ nhận đường TUYỆT ĐỐI, không phần tử rỗng: phần tử
# rỗng / tương đối là tra lệnh theo thư mục hiện tại; start in ra giá trị khi nó khác mặc định).
# Nạp bằng `source` để thử hàm (không chạy lệnh nào).
set -euo pipefail
D=/home/luannt/application/opensource/eais-wt
W=${W:-/tmp/claude-1000/-home-luannt-application/477a7da9-11cb-4a8e-ad01-6f9902c41f60/scratchpad/wt/ko3}
GOI=${GOI:-/home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/eais}
PORT=${PORT:-18580} DB=${DB:-eais_ko} O=${O:-$D/out/eais-ko} CHO=${CHO:-40}
TENANT=kieu-oanh-son
BIN=$O/eais LOG=$O/eais.log PIDF=$O/eais.pid
ADMIN="postgres://postgres@127.0.0.1:25432/$DB?sslmode=disable" APP="postgres://eais_app@127.0.0.1:25432/$DB?sslmode=disable"
CHO_PHEP='^(PATH|EAIS_PG_DSN|EAIS_PG_ADMIN_DSN)$' # biến được phép có trong tiến trình eais
ENVF=${ENVF:-/home/luannt/application/opensource/enterprise-ai-control-layer/.env}
PATH_SERVE=${PATH_SERVE:-/usr/bin:/bin}
[ "${TRA_LOI_MODEL:-}" != 1 ] || CHO_PHEP='^(PATH|EAIS_PG_DSN|EAIS_PG_ADMIN_DSN|EAIS_ANSWER_(PROVIDER|BASE_URL|MODEL|API_KEY|MAX_RETRIES|GATEWAY_PROVIDER))$'
# TRUY_HOI_LAI=1 (D-RAG-09, chủ dự án bật cho tenant 30/10): thêm vai EMBED (+ RERANK nếu .env có) + EAIS_RAG_MIN_SCORE / POOL — pack phải bật
# hybrid_retrieval mới có tác dụng. Chữ tài liệu của tenant + câu hỏi gửi ra dịch vụ nhúng / xếp lại (https).
LAI_TEN='EAIS_EMBED_(PROVIDER|BASE_URL|MODEL|API_KEY|DIM|BATCH|QUERY_TASK|PASSAGE_TASK|MAX_RETRIES|FIELD_NAMES)|EAIS_RERANK_(PROVIDER|BASE_URL|MODEL|API_KEY|MAX_RETRIES|FIELD_NAMES)|EAIS_RAG_(MIN_SCORE|POOL)' # FIELD_NAMES: 04/11 nhà cung cấp dự phòng khác tên trường
[ "${TRUY_HOI_LAI:-}" != 1 ] || CHO_PHEP="${CHO_PHEP%)\$}|$LAI_TEN)\$"

# giá trị biến $1 trong .env: nạp trong tiến trình MỚI có môi trường rỗng — chỉ .env là nguồn, biến đang có trong shell không lọt vào; không in ra
doc_env() { env -i PATH=/usr/bin:/bin bash -c 'set -a; . "$1" >/dev/null 2>&1; printf "%s" "${!2-}"' _ "$ENVF" "$1"; }
# .env khai bất kỳ biến EAIS_ANSWER_* nào (kể cả để rỗng)
co_bien_answer() { env -i PATH=/usr/bin:/bin bash -c 'set -a; . "$1" >/dev/null 2>&1; compgen -v' _ "$ENVF" | grep -q '^EAIS_ANSWER_'; }
# URL tới 127.0.0.1 / localhost / [::1]: proxy cục bộ
loopback() { [[ "$1" =~ ^https?://(127\.0\.0\.1|localhost|\[::1\])(:[0-9]+)?(/|$) ]]; }
# MODEL_ENV: các "EAIS_ANSWER_<X>=<giá trị>" truyền cho serve khi TRA_LOI_MODEL=1 (rỗng khi không đặt). TRỌN MỘT vai, không ghép (soát KO-5S P1-4:
# ghép khoá vai MODEL với điểm cuối vai ANSWER là gửi khoá tới nơi khác); thiếu biến hay BASE_URL không loopback ⇒ mã 1, MODEL_ENV rỗng.
bien_model() {
  local x v ten vai=EAIS_ANSWER
  MODEL_ENV=()
  [ "${TRA_LOI_MODEL:-}" = 1 ] || return 0
  [ -r "$ENVF" ] || { echo "TRA_LOI_MODEL=1 mà không đọc được $ENVF"; return 1; }
  co_bien_answer || vai=EAIS_MODEL
  for x in PROVIDER BASE_URL MODEL API_KEY MAX_RETRIES GATEWAY_PROVIDER; do
    ten=${vai}_$x; [ "$ten" != EAIS_MODEL_MODEL ] || ten=EAIS_MODEL
    v=$(doc_env "$ten")
    if [ -z "$v" ]; then
      [ $x = MAX_RETRIES ] && continue # không đặt: serve dùng mặc định (GATEWAY_PROVIDER thì BẮT BUỘC: thiếu là subllm trả 400 mà EAIS lặng lẽ trích nguyên văn)
      MODEL_ENV=(); echo "TRA_LOI_MODEL=1 mà .env thiếu $ten — lấy trọn một vai (ANSWER, hoặc MODEL khi .env không có biến ANSWER nào), không ghép"; return 1
    fi
    if [ $x = BASE_URL ] && ! loopback "$v"; then
      MODEL_ENV=(); echo "TRA_LOI_MODEL=1 mà $ten không phải loopback (127.0.0.1 / localhost / [::1]) — A3: chỉ gửi qua proxy cục bộ"; return 1
    fi
    MODEL_ENV+=("EAIS_ANSWER_$x=$v")
  done
}

# LAI_ENV: "<biến>=<giá trị>" của vai EMBED (+ RERANK) cho ingest / serve khi TRUY_HOI_LAI=1. TRỌN vai, không ghép; BASE_URL phải https.
bien_lai() {
  local x v vai bat
  LAI_ENV=()
  [ "${TRUY_HOI_LAI:-}" = 1 ] || return 0
  [ -r "$ENVF" ] || { echo "TRUY_HOI_LAI=1 mà không đọc được $ENVF"; return 1; }
  for vai in EAIS_EMBED EAIS_RERANK; do
    [ $vai = EAIS_EMBED ] || [ -n "$(doc_env EAIS_RERANK_PROVIDER)" ] || continue # không có RERANK: không xếp lại
    if [ $vai = EAIS_EMBED ]; then bat="PROVIDER BASE_URL MODEL API_KEY DIM"; else bat="PROVIDER BASE_URL MODEL API_KEY"; fi
    for x in PROVIDER BASE_URL MODEL API_KEY DIM BATCH QUERY_TASK PASSAGE_TASK MAX_RETRIES FIELD_NAMES; do
      [ $vai = EAIS_EMBED ] || [[ " PROVIDER BASE_URL MODEL API_KEY MAX_RETRIES FIELD_NAMES " == *" $x "* ]] || continue
      v=$(doc_env "${vai}_$x")
      if [ -z "$v" ]; then
        [[ " $bat " != *" $x "* ]] && continue
        LAI_ENV=(); echo "TRUY_HOI_LAI=1 mà .env thiếu ${vai}_$x"; return 1
      fi
      if [ $x = BASE_URL ] && [[ ! "$v" =~ ^https:// ]]; then LAI_ENV=(); echo "TRUY_HOI_LAI=1 mà ${vai}_BASE_URL không phải https"; return 1; fi
      LAI_ENV+=("${vai}_$x=$v")
    done
  done
  for x in MIN_SCORE POOL; do v=$(doc_env "EAIS_RAG_$x"); [ -z "$v" ] || LAI_ENV+=("EAIS_RAG_$x=$v"); done
}
# ingest có vai lai: môi trường dựng bằng builtin như serve (khoá không lên argv), giữ khoá PG toàn máy
nap_lai() {
  local bin=$1
  (
    # export -n, KHÔNG declare +x: trong hàm, declare tạo biến CỤC BỘ rỗng ⇒ O / GOI truyền qua môi trường mất giá trị (02/11)
    for v in $(compgen -e); do export -n "$v" 2>/dev/null || true; done
    export PATH=/usr/bin:/bin EAIS_PG_DSN="$APP"
    for kv in ${LAI_ENV[@]+"${LAI_ENV[@]}"}; do export "$kv"; done
    exec flock -w 900 /tmp/claude-1000/agent-pg.lock "$bin" ingest -pack "$GOI/pack" -data "$O/data"
  )
}

# so_vector_lai: số vector của không gian nhúng đang dùng ở DB $DB — tên không gian như Embeddings.Name (intelligence/models/embed.go):
# model/dim[/kiểu nhiệm vụ của đoạn]. Không đếm được (DB chưa có, PG / docker lỗi) ⇒ "?".
so_vector_lai() {
  local kv m="" d="" t="" sp
  for kv in ${LAI_ENV[@]+"${LAI_ENV[@]}"}; do
    case $kv in EAIS_EMBED_MODEL=*) m=${kv#*=} ;; EAIS_EMBED_DIM=*) d=${kv#*=} ;; EAIS_EMBED_PASSAGE_TASK=*) t=${kv#*=} ;; esac
  done
  sp="$m/$d${t:+/$t}"; sp=${sp//\'/\'\'} # thoát dấu nháy: chuỗi đi vào SQL chạy quyền superuser
  docker exec eais-pg psql -U postgres -d "$DB" -Atc "select count(*) from document_vectors where space = '$sp'" 2>/dev/null || echo "?"
}
# chot_nhung_ca_kho (02/11): đường lai mà không gian đang dùng có 0 vector (DB mất, PG dựng lại thiếu override, nạp nhầm dump cũ chỉ có
# vector không gian khác) thì ingest sẽ nhúng lại CẢ kho (~48 phút, tốn tiền khoá, gửi lại chữ của khách ra ngoài) ⇒ dừng, trừ khi
# NHUNG_LAI_CA_KHO=1. Không đếm được cũng dừng (câu báo tách riêng). GIỚI HẠN: chỉ chặn khi đúng 0 — kho có vài vector
# của không gian đang dùng vẫn qua, và ingest sẽ nhúng gần hết kho.
chot_nhung_ca_kho() {
  local n
  [ ${#LAI_ENV[@]} -gt 0 ] && [ "${NHUNG_LAI_CA_KHO:-}" != 1 ] || return 0
  n=$(so_vector_lai)
  [[ "$n" =~ ^[0-9]+$ ]] && [ "$n" -gt 0 ] && return 0
  [[ "$n" =~ ^[0-9]+$ ]] || { echo "DB $DB: không đếm được vector (DB chưa có, hoặc PG / docker lỗi) — kiểm PG trước; DB mất thật thì nạp dump mới nhất ở /home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/sao-luu-db"; exit 1; }
  echo "DB $DB không có vector của không gian nhúng đang dùng (được: ${n:-?}): nạp dump mới nhất ở /home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/sao-luu-db (tạo vai eacl_app + eais_app trước), hoặc đặt NHUNG_LAI_CA_KHO=1 để nhúng lại cả kho"
  exit 1
}

# pid $1 còn sống VÀ đúng là binary eais của script
la_eais() { [ -n "${1:-}" ] && [ "$(readlink "/proc/$1/exe" 2>/dev/null)" = "$BIN" ]; }
dang_chay() { [ -f "$PIDF" ] && la_eais "$(cat "$PIDF")"; }
# SIGTERM pid $1 rồi chờ nó thoát, trần 20 giây; chưa thoát thì báo, mã 1
tat() { kill "$1" 2>/dev/null || true; for _ in $(seq 1 40); do kill -0 "$1" 2>/dev/null || return 0; sleep 0.5; done; echo "pid $1 chưa thoát sau 20 giây"; return 1; }
# chạy eais với môi trường sạch; giữ khoá PG toàn máy (cùng khoá với pg.sh) để không chen vào lượt đo của agent khác
eais_sach() { flock -w 900 /tmp/claude-1000/agent-pg.lock env -i PATH=/usr/bin:/bin "$@"; }
# tên biến (không in giá trị) của tiến trình $1; không đọc được environ hoặc environ rỗng ⇒ mã 1
ten_bien() { local e; e=$(tr '\0' '\n' <"/proc/$1/environ") || return 1; [ -n "$e" ] || return 1; cut -d= -f1 <<<"$e"; }
# in tên biến ngoài danh sách cho phép; mã 0 = sạch, khác 0 = có biến lạ HOẶC không soát được
soat_bien() {
  local ten la rc=0
  ten=$(ten_bien "$1") || { echo "không đọc được /proc/$1/environ"; return 2; }
  la=$(grep -Ev "$CHO_PHEP" <<<"$ten") || rc=$?
  case $rc in
  0) echo "biến ngoài danh sách: $(tr '\n' ' ' <<<"$la")"; return 1 ;;
  1) return 0 ;; # grep không chọn dòng nào: mọi biến đều được phép
  *) echo "grep lỗi khi soát environ"; return 2 ;;
  esac
}

[ "${BASH_SOURCE[0]}" = "$0" ] || return 0

case "${1:-status}" in
nap)
  # nạp + nhúng bằng binary RIÊNG trong lúc serve cũ vẫn phục vụ (nhúng lâu không làm bot ngừng); sau đó stop + start bật lên ngay
  bien_lai || exit 1
  chot_nhung_ca_kho
  mkdir -p "$O/data/$TENANT"
  echo "build eais-nap từ $W ($(git -C "$W" rev-parse --short HEAD), $(git -C "$W" status --porcelain | wc -l) tệp chưa commit)"
  (cd "$W" && PATH=$D/shim:$PATH go build -o "$O/eais-nap" ./cmd/eais)
  rsync -a --delete "$GOI/kho/" "$O/data/$TENANT/"
  nap_lai "$O/eais-nap"
  ;;
start)
  if dang_chay; then echo "đang chạy pid $(cat "$PIDF")"; exit 0; fi
  # lấy hết đầu ra ss rồi mới xét: `ss | grep -q` dưới pipefail báo "không có" khi ss nhận SIGPIPE
  if [ -n "$(ss -ltnH "sport = :$PORT")" ]; then echo "cổng $PORT đang bị chiếm"; exit 1; fi
  bien_model || exit 1
  bien_lai || exit 1
  [[ "$PATH_SERVE" =~ ^/[^:]*(:/[^:]*)*$ ]] || { echo "PATH_SERVE chỉ nhận đường tuyệt đối, không phần tử rỗng: «$PATH_SERVE»"; exit 1; }
  [ "$PATH_SERVE" = /usr/bin:/bin ] || echo "PATH_SERVE khác mặc định: $PATH_SERVE"
  for f in "$GOI/pack/pack.yaml" "$GOI/world.yaml" "$GOI/kho/docs/acl.json"; do [ -f "$f" ] || { echo "thiếu $f (KO-1 chưa xong?)"; exit 1; }; done
  [ ! -e "$GOI/pack/sources.yaml" ] || { echo "pack có sources.yaml — script này chỉ cho pack chỉ-tài-liệu"; exit 1; }
  mkdir -p "$O/data/$TENANT"
  echo "build eais từ $W ($(git -C "$W" rev-parse --short HEAD), $(git -C "$W" status --porcelain | wc -l) tệp chưa commit)"
  (cd "$W" && PATH=$D/shim:$PATH go build -o "$BIN" ./cmd/eais)
  chot_nhung_ca_kho
  if [ -z "$(docker exec eais-pg psql -U postgres -Atc "select 1 from pg_database where datname='$DB'")" ]; then
    echo "DB $DB chưa có (PG tmpfs vừa khởi động lại?): tạo"; docker exec eais-pg createdb -U postgres "$DB"
  fi
  eais_sach EAIS_PG_ADMIN_DSN="$ADMIN" "$BIN" migrate
  rsync -a --delete "$GOI/kho/" "$O/data/$TENANT/" # eais đòi <data>/<tenant>/; bản chép trên cùng máy, mirror mỗi lần bật
  if [ ${#LAI_ENV[@]} -gt 0 ]; then nap_lai "$BIN"; else eais_sach EAIS_PG_DSN="$APP" "$BIN" ingest -pack "$GOI/pack" -data "$O/data"; fi
  : >"$LOG"
  # Môi trường của serve dựng bằng builtin trong tiến trình con (bỏ cờ xuất của mọi biến — giá trị vẫn còn cho chính script, vì W / GOI / PORT…
  # có thể đến từ môi trường —, export đúng PATH + DSN + MODEL_ENV) rồi exec: khoá không bao giờ nằm trên argv (/proc/<pid>/cmdline ai cũng đọc
  # được; soát KO-5S P2-A) — `env -i KHOÁ=… lệnh` thì có. Không bật job control nên setsid không fork: $! là pid của chính eais (la_eais kiểm).
  (
    for v in $(compgen -e); do declare +x "$v" 2>/dev/null || true; done
    export PATH="$PATH_SERVE" EAIS_PG_DSN="$APP"
    for kv in ${MODEL_ENV[@]+"${MODEL_ENV[@]}"} ${LAI_ENV[@]+"${LAI_ENV[@]}"}; do export "$kv"; done
    exec setsid "$BIN" serve -dev -addr "127.0.0.1:$PORT" -pack "$GOI/pack" -world "$GOI/world.yaml" -data "$O/data" >>"$LOG" 2>&1 </dev/null
  ) &
  pid=$!
  nghe=""
  for _ in $(seq 1 "$CHO"); do
    nghe=$(ss -ltnpH "sport = :$PORT" | grep -oP 'pid=\K[0-9]+' | head -1 || true)
    [ "$nghe" = "$pid" ] && break; sleep 0.5
  done
  if [ "$nghe" != "$pid" ]; then
    # chỉ kill khi pid còn là eais của script (chết rồi thì pid có thể đã thuộc tiến trình khác); tiến trình con → setsid → eais có thể chưa exec
    # xong (CHO nhỏ): chờ tối đa 2 giây tới khi pid là eais hoặc đã thoát
    for _ in $(seq 1 20); do { la_eais "$pid" || ! kill -0 "$pid" 2>/dev/null; } && break; sleep 0.1; done
    if la_eais "$pid"; then tat "$pid" && kq="đã kill pid $pid" || kq="đã gửi SIGTERM pid $pid nhưng chưa thoát"
    elif kill -0 "$pid" 2>/dev/null; then kq="KHÔNG kill pid $pid: đang là $(readlink "/proc/$pid/exe" 2>/dev/null || echo '?'), không phải $BIN"
    else kq="pid $pid đã thoát"; fi
    echo "KHÔNG bật được (pid $pid chưa nghe cổng $PORT${nghe:+; cổng đang do pid $nghe giữ}), $kq; cuối log:"; tail -5 "$LOG"; exit 1
  fi
  # pid đang nghe cổng của script ⇒ là tiến trình script vừa bật (exe khác $BIN: binary bị build đè trong lúc bật) ⇒ tắt và chờ thoát
  la_eais "$pid" || { echo "TẮT: pid $pid không phải $BIN"; tat "$pid"; exit 1; }
  if ! loi=$(soat_bien "$pid"); then echo "TẮT pid $pid: $loi"; tat "$pid"; exit 1; fi
  echo "$pid" >"$PIDF"
  echo "đã bật pid $pid ở http://127.0.0.1:$PORT (log $LOG); biến môi trường: $(ten_bien "$pid" | tr '\n' ' ')"
  ;;
stop)
  [ -f "$PIDF" ] || { echo "không chạy (không có $PIDF)"; exit 0; }
  pid=$(cat "$PIDF")
  if ! kill -0 "$pid" 2>/dev/null; then echo "không chạy (pid $pid đã thoát)"; rm -f "$PIDF"; exit 0; fi
  la_eais "$pid" || { echo "TỪ CHỐI: pid $pid đang sống nhưng là $(readlink "/proc/$pid/exe" 2>/dev/null || echo '?'), không phải $BIN — không kill"; exit 1; }
  tat "$pid"
  rm -f "$PIDF"; echo "đã tắt pid $pid"; [ -z "$(ss -ltnH "sport = :$PORT")" ] || echo "CẢNH BÁO: cổng $PORT vẫn có tiến trình nghe"
  ;;
doi-ban)
  # 02/11: thay binary (build từ $W) rồi chạy lại với ĐÚNG môi trường + tham số của tiến trình đang chạy — KHÔNG migrate, KHÔNG nạp lại
  # kho (start thì nạp lại). Môi trường chép thẳng từ /proc/<pid>/environ vào tiến trình con (không qua argv, không in giá trị); sau khi
  # bật, tên biến mới phải khớp tên biến cũ. Binary cũ giữ ở $BIN.truoc-doi-ban để hoàn tác (cp lại rồi doi-ban với W cũ, hoặc start).
  dang_chay || { echo "không chạy — dùng start"; exit 1; }
  cu=$(cat "$PIDF"); umask 077; envf=$(mktemp); cp "/proc/$cu/environ" "$envf"
  mapfile -d '' argv <"/proc/$cu/cmdline"
  echo "build eais từ $W ($(git -C "$W" rev-parse --short HEAD), $(git -C "$W" status --porcelain | wc -l) tệp chưa commit)"
  (cd "$W" && PATH=$D/shim:$PATH go build -o "$O/eais.moi" ./cmd/eais) || { rm -f "$envf"; exit 1; }
  cp -p "$BIN" "$BIN.truoc-doi-ban"
  tat "$cu" || { rm -f "$envf" "$O/eais.moi"; exit 1; }
  mv "$O/eais.moi" "$BIN"
  (
    for v in $(compgen -e); do declare +x "$v" 2>/dev/null || true; done
    while IFS= read -r -d '' kv; do export "$kv"; done <"$envf"
    exec setsid "$BIN" "${argv[@]:1}" >>"$LOG" 2>&1 </dev/null
  ) &
  moi=$!
  for _ in $(seq 1 "$CHO"); do [ "$(ss -ltnpH "sport = :$PORT" | grep -oP 'pid=\K[0-9]+' | head -1 || true)" = "$moi" ] && break; sleep 0.5; done
  if ! la_eais "$moi" || [ "$(ss -ltnpH "sport = :$PORT" | grep -oP 'pid=\K[0-9]+' | head -1 || true)" != "$moi" ]; then
    rm -f "$envf"; echo "KHÔNG bật được bản mới, cuối log:"; tail -5 "$LOG"; echo "hoàn tác: cp -p $BIN.truoc-doi-ban $BIN rồi chạy lại"; exit 1
  fi
  echo "$moi" >"$PIDF"
  if ! diff <(tr '\0' '\n' <"$envf" | cut -d= -f1 | sort) <(ten_bien "$moi" | sort) >/dev/null; then
    rm -f "$envf"; echo "SAI: tên biến môi trường bản mới khác bản cũ — tắt"; tat "$moi"; rm -f "$PIDF"; exit 1
  fi
  rm -f "$envf"; echo "đã thay binary: pid $cu → $moi (cổng $PORT, không nạp lại kho)"
  curl -s "http://127.0.0.1:$PORT/healthz"; echo
  ;;
status)
  if dang_chay; then
    pid=$(cat "$PIDF"); echo "đang chạy pid $pid"; ss -ltnp "sport = :$PORT" | tail -n +2
    if loi=$(soat_bien "$pid"); then echo "environ sạch: $(ten_bien "$pid" | tr '\n' ' ')"; else echo "environ KHÔNG sạch: $loi"; exit 1; fi
  else echo "không chạy"; fi
  ;;
*) echo "dùng: $0 start|stop|status"; exit 2 ;;
esac
