"""Kiểm mọi link file:/// trỏ vào một repo trong một tài liệu md: tệp có tồn tại không, khoảng dòng #Lx-Ly có nằm trong tệp không.

Dùng: python3 -I -B kiem_duong_dan_tai_lieu.py <tài liệu.md> <gốc repo>
In: mỗi đường dẫn duy nhất một dòng `CO|KHONG|VUOT <đường dẫn tương đối> [số dòng tệp] [khoảng dẫn]`, rồi dòng tổng.
"""
import os
import re
import sys

doc, root = sys.argv[1], os.path.abspath(sys.argv[2])
text = open(doc, encoding="utf-8", errors="replace").read()
pat = re.compile(r"file://(" + re.escape(root) + r"/[^)\s#\]]+)(?:#L(\d+)(?:-L(\d+))?)?")
seen = {}
for m in pat.finditer(text):
    path, a, b = m.group(1).rstrip("/"), m.group(2), m.group(3)
    seen.setdefault(path, set()).add((a, b))
co = khong = vuot = 0
for path in sorted(seen):
    rel = os.path.relpath(path, root)
    if not os.path.exists(path):
        khong += 1
        print(f"KHONG {rel}")
        continue
    if os.path.isdir(path):
        co += 1
        print(f"CO    {rel}/ (thư mục)")
        continue
    n = sum(1 for _ in open(path, "rb"))
    bad = [f"L{a}-L{b or a}" for a, b in seen[path] if a and int(b or a) > n]
    if bad:
        vuot += 1
        print(f"VUOT  {rel} ({n} dòng) dẫn {', '.join(sorted(bad))}")
    else:
        co += 1
        ranges = ", ".join(sorted(f"L{a}-L{b or a}" for a, b in seen[path] if a))
        print(f"CO    {rel} ({n} dòng){' dẫn ' + ranges if ranges else ''}")
print(f"TỔNG: {len(seen)} đường dẫn duy nhất; có {co}; không tồn tại {khong}; dẫn quá cuối tệp {vuot}")
