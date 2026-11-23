"""Cổng: mỗi thành phần ở mục 6 của đặc tả tier phải có sơ đồ 5.1 đủ ba loại nhánh, và sơ đồ đọc được trọn.

Quy ước mà cổng đọc được (theo skill defining-tasks: nhánh đúng, nhánh lỗi hoặc hết giờ, nhánh thiếu tiền điều kiện):
- nhánh thiếu tiền điều kiện: một cạnh có nhãn bắt đầu bằng "thiếu điều kiện";
- nhánh lỗi: một cạnh có nhãn chứa "lỗi", "hết giờ", "timeout", "quá tải" hoặc "quá hạn", trừ khi đứng sau "không"
  (nhãn "không lỗi" là nhánh thành công);
- cạnh viết được theo hai cú pháp của mermaid: `A -- nhãn --> B` và `A -->|nhãn| B`; cạnh không nhãn `A --> B`;
- dòng nào có dấu cạnh (`--`) mà không đọc ra được cạnh có đích là cạnh treo: báo lỗi;
- số thành phần ở mục 6 phải bằng số hàng của bảng thành phần (mục "Bảng thành phần"), và khác 0.

Cổng chỉ kiểm CÓ nhánh và sơ đồ đọc được. Nó không biết nhánh vẽ có đúng với AC và "If unmet" hay không; việc đó cần người đọc.
Sửa 23/11 theo lượt soát 3 (L-3): thêm cạnh treo, nhãn phủ định, đếm thành phần, cú pháp `-->|nhãn|`.

Dùng: python3 -I -B kiem_so_do.py <tệp đặc tả>   → exit 0 nếu đạt; 1 và liệt kê chỗ thiếu nếu không.
"""
import re
import sys

text = open(sys.argv[1], encoding="utf-8").read()
sec = text.split("\n## 6.", 1)
if len(sec) < 2:
    print("không thấy mục 6 (Đặc tả từng thành phần)")
    sys.exit(1)
body = sec[1].split("\n## 7.", 1)[0]
table_rows = re.findall(r"^\| (C[012]\.\d+) \|", sec[0], flags=re.M)

parts = re.split(r"^\*\*(C[012]\.\d+) ", body, flags=re.M)
comps = list(zip(parts[1::2], parts[2::2]))
NODE = r"([A-Za-z0-9_]+)(?:\[[^\]]*\]|\{[^}]*\}|\([^)]*\))?"
EDGE = re.compile(r"^\s*" + NODE + r"\s*--\s*(.+?)\s*-->\s*([A-Za-z0-9_]+)")
PIPE = re.compile(r"^\s*" + NODE + r"\s*-->\|([^|]+)\|\s*([A-Za-z0-9_]+)")
PLAIN = re.compile(r"^\s*" + NODE + r"\s*-->\s*([A-Za-z0-9_]+)")
FAIL = re.compile(r"lỗi|hết giờ|timeout|quá tải|quá hạn")
NEG = re.compile(r"không\s+(lỗi|hết giờ|timeout|quá tải|quá hạn)")
bad = []
for c, chunk in comps:
    m = re.search(r"5\.1 Diagram.*?```mermaid\n(.*?)```", chunk, flags=re.S)
    if not m:
        bad.append(f"{c}: không có khối mermaid sau 5.1 Diagram")
        continue
    labels = []
    for ln in m.group(1).split("\n"):
        e = EDGE.match(ln) or PIPE.match(ln)
        if e:
            labels.append(e.group(2).strip())
        elif "--" in ln and not PLAIN.match(ln):
            bad.append(f"{c}: cạnh treo hoặc không đọc được: {ln.strip()[:60]}")
    if not any(lb.startswith("thiếu điều kiện") for lb in labels):
        bad.append(f"{c}: thiếu nhánh 'thiếu điều kiện'")
    if not any(FAIL.search(lb) and not NEG.search(lb) for lb in labels):
        bad.append(f"{c}: thiếu nhánh lỗi hoặc hết giờ")

if not comps:
    bad.append("0 thành phần: rỗng không phải xanh")
if len(comps) != len(table_rows):
    bad.append(f"mục 6 có {len(comps)} thành phần, bảng thành phần có {len(table_rows)} hàng")
print(f"{len(comps)} thành phần (bảng {len(table_rows)}), {len(bad)} chỗ thiếu")
for b in bad:
    print(" -", b)
sys.exit(1 if bad else 0)
