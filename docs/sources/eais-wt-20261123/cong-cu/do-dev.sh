#!/bin/bash
# Bộ phát triển Thông tư 09/2020 (80 câu, ngoài repo) trên MỘT cây: do-dev.sh <cây> <tên-lượt>. Mặc định chỉ luật (bỏ EAIS_REWRITE_*);
# VIETLAI=1 bật lớp viết lại qua proxy cục bộ. Kết quả: ~/application/notes/eais/z-luannt-eais-case-tt09/ra-<tên-lượt>/{tong-hop.md,ket-qua.jsonl}.
set -u
T=$(readlink -f "$1"); TEN=$2; C=$HOME/application/notes/eais/z-luannt-eais-case-tt09; O=$C/ra-$TEN
[ -e "$O" ] && { echo "đã có $O — chọn tên lượt khác" >&2; exit 2; }
sed "s#^pack: .*#pack: $T/examples/01-knowledge-base/pack#; s#^ra: .*#ra: $O#" $C/${CASE:-case.yaml} > $C/case-$TEN.yaml
unset EAIS_REWRITE_PROVIDER EAIS_REWRITE_BASE_URL EAIS_REWRITE_MODEL EAIS_REWRITE_API_KEY
if [ "${VIETLAI:-0}" = 1 ]; then
  export EAIS_REWRITE_PROVIDER=chat_completions EAIS_REWRITE_BASE_URL=http://127.0.0.1:18080/v1 EAIS_REWRITE_MODEL=gpt-6-luna EAIS_REWRITE_API_KEY=khong-dung
fi
B=$(mktemp -d /tmp/claude-1000/dodev.XXXXXX)
(cd "$T" && PATH=/home/luannt/application/opensource/eais-wt/shim:$PATH go test -c -o "$B/rag.test" ./evals/rag) > $C/run-$TEN.log 2>&1 || { echo "build lỗi — $C/run-$TEN.log"; exit 1; }
# PG: DB thử eais_c (mỗi lượt một tenant case-<nano>), lần lượt qua khoá pg.sh
(cd "$T/evals/rag" && EAIS_RAG_CASE=$C/case-$TEN.yaml /home/luannt/application/opensource/eais-wt/bin/pg.sh ${DEV_DB:-eais_c} "$B/rag.test" -test.count=1 -test.run 'TestCaseStudy$' -test.v) >> $C/run-$TEN.log 2>&1
rc=$?; rm -f "$B/rag.test"; rmdir "$B"; echo "go test rc=$rc (log $C/run-$TEN.log)"; cat "$O/tong-hop.md" 2>/dev/null | sed -n '1,40p'
