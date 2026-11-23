#!/bin/bash
# winreport ĐƯỜNG BỘ NHỚ (không đụng PG chung) 117 / H1 / H3 / H4 trên MỘT cây, dữ liệu sinh dùng chung (functional seed 42):
# win-bo-nho.sh <cây> <thư mục ra>. In dòng TỔNG mỗi bộ; danh sách ca ĐỎ theo TÊN ở <ra>/<bộ>.do để so với mốc (comm).
set -u
T=$(readlink -f "$1"); O=$(readlink -m "$2"); D=/home/luannt/application/opensource/eais-wt/out/win-data
export PATH=/home/luannt/application/opensource/eais-wt/shim:$PATH
mkdir -p "$O"; cd "$T" || exit 2
go build -o "$O/winreport" ./tenants/construction/win/winreport || exit 1
for c in tenants/construction/win/cases-independent.yaml docs/g7/holdout/h1.yaml docs/g7/holdout-h3/h3.yaml docs/g7/holdout-h4/h4.yaml; do
  t=$(basename $c .yaml); "$O/winreport" -v -data "$D" -cases $c > "$O/$t.txt" 2>&1
  grep -o 'ĐỎ  WIN-[A-Za-z0-9-]*' "$O/$t.txt" | awk '{print $2}' | sort > "$O/$t.do"
  echo "$t: $(grep -m1 'TỔNG' "$O/$t.txt" | tr -s ' ') · đỏ $(wc -l < "$O/$t.do")"
done
