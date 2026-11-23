#!/bin/bash
# 26 câu thăm dò kiểu hỏng RAG trên MỘT cây: do-thamdo.sh <cây> <tệp ra>. Cây đã có test trong repo (tham_do_kieu_hong_test.go, gói E) thì chạy
# test đó — mỗi câu có kết quả mong đợi, lỗ đã biết là bánh cóc; cây cũ thì chép tạm tệp thăm dò ngoài repo vào, chạy, LUÔN gỡ ra.
set -u
T=$(readlink -f "$1"); OUT=$(readlink -m "$2"); D=$T/examples/01-knowledge-base; export PATH=/home/luannt/application/opensource/eais-wt/shim:$PATH
if [ -e $D/tham_do_kieu_hong_test.go ]; then
  cd "$T" && go test -count=1 -v -run 'TestThamDoKieuHongRAG$' ./examples/01-knowledge-base > "$OUT" 2>&1; rc=$?
  echo "rc=$rc (test trong repo: $(grep -cE '^\s+--- PASS' "$OUT") ca con PASS, $(grep -cE '^\s+--- FAIL' "$OUT") FAIL)"; exit $rc
fi
P=$D/zz_tham_do_prod_test.go
cp $HOME/application/notes/eais/z-luannt-eais-tham-do-2610/zz_tham_do_prod_test.go "$P"; trap 'rm -f "$P"' EXIT
cd "$T" && go test -count=1 -run TestZZThamDoProd -v ./examples/01-knowledge-base > "$OUT" 2>&1
echo "rc=$? DAT=$(grep -c 'THAMDO|P[0-9]*|DAT' "$OUT") TRUOT=$(grep -c 'THAMDO|P[0-9]*|TRUOT' "$OUT") / $(grep -c 'THAMDO|P[0-9]*|' "$OUT")"
