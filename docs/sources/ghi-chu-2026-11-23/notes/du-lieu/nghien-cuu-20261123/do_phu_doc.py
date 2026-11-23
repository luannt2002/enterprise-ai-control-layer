"""Đo độ phủ đọc code của một bản chép: tệp nào đã được "mở theo danh sách giao" hoặc "được trích tên trong ghi chú".

Dùng:
  python3 -I -B do_phu_doc.py --src DIR --ext .ts [--skip-test] \
      [--list DANH_SACH.txt]... [--dir-opened THU_MUC_TUONG_DOI]... --notes TEP_HOAC_THU_MUC...

- --list: tệp danh sách "số-dòng đường-dẫn-tính-từ-src" mà agent đã khai mở hết (bảng tệp trong ghi chú của agent).
- --dir-opened: thư mục (tính từ src) mà agent khai đã đọc trọn.
- --notes: ghi chú/báo cáo; tệp được coi là "được trích" nếu tên tệp (basename) xuất hiện trong đó. Đây là CẬN TRÊN:
  trích tên chưa chắc đã đọc hết, và hai tệp trùng tên ở hai thư mục bị đếm gộp.
In: tổng, phủ theo danh sách, phủ theo tên trích, hợp hai cách (tệp và dòng), rồi 15 tệp lớn nhất chưa phủ.
"""
import argparse
import os
import re

ap = argparse.ArgumentParser()
ap.add_argument("--src", required=True)
ap.add_argument("--ext", required=True)
ap.add_argument("--skip-test", action="store_true", help="bỏ __tests__/, *.test.*, *.spec.*")
ap.add_argument("--list", action="append", default=[])
ap.add_argument("--dir-opened", action="append", default=[])
ap.add_argument("--notes", nargs="+", required=True)
ap.add_argument("--show", type=int, default=15, help="số tệp chưa phủ được in (lớn trước)")
a = ap.parse_args()

files = {}
for root, dirs, names in os.walk(a.src):
    dirs[:] = [d for d in dirs if d not in ("__pycache__", "node_modules", ".git")]
    for n in names:
        if not n.endswith(a.ext):
            continue
        rel = os.path.relpath(os.path.join(root, n), a.src)
        if a.skip_test and ("__tests__" in rel.split(os.sep) or re.search(r"\.(test|spec)\.", n)):
            continue
        with open(os.path.join(root, n), "rb") as fh:
            files[rel] = sum(1 for _ in fh)

opened = set()
for lf in a.list:
    for ln in open(lf, encoding="utf-8"):
        parts = ln.split(None, 1)
        if len(parts) == 2 and parts[1].strip() in files:
            opened.add(parts[1].strip())
for d in a.dir_opened:
    d = d.rstrip("/") + "/"
    opened |= {f for f in files if f.startswith(d)}

text = []
for p in a.notes:
    paths = [p] if os.path.isfile(p) else [os.path.join(r, n) for r, _, ns in os.walk(p) for n in ns if n.endswith(".md")]
    for q in paths:
        text.append(open(q, encoding="utf-8", errors="replace").read())
blob = "\n".join(text)
cited = {f for f in files if re.search(r"(?<![\w.-])" + re.escape(os.path.basename(f)) + r"(?![\w-])", blob)}

tot_f, tot_l = len(files), sum(files.values())
def row(name, s):
    n, l = len(s), sum(files[f] for f in s)
    print(f"{name:<28} tệp {n:>5}/{tot_f} ({100*n/tot_f:5.1f}%)   dòng {l:>7}/{tot_l} ({100*l/tot_l:5.1f}%)")
row("mở theo danh sách giao", opened)
row("trích tên (cận trên)", cited)
row("hợp hai cách", opened | cited)
left = sorted((f for f in files if f not in opened | cited), key=lambda f: -files[f])
print(f"chưa phủ: {len(left)} tệp, {sum(files[f] for f in left)} dòng; lớn nhất:")
for f in left[:a.show]:
    print(f"  {files[f]:>6} {f}")
