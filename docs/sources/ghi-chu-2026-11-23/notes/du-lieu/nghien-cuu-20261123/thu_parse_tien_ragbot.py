"""Chạy THẬT parse_money_vn (number_format.py) và bộ parse khoảng giá (query_range_parser.py) của ragbot
trên đúng các ví dụ mà tài liệu z-luannt-audit-ai.md dùng để đề xuất "port sang EAIS".

Dùng: python3 -I -B thu_parse_tien_ragbot.py <ragbot/src>
"""
import os
import sys
import types

src = sys.argv[1]
sys.path.insert(0, src)
for name, rel in (("ragbot", "ragbot"), ("ragbot.shared", "ragbot/shared")):
    m = types.ModuleType(name)
    m.__path__ = [os.path.join(src, rel)]
    sys.modules[name] = m
from ragbot.shared import number_format as nf  # noqa: E402

mong_doi = {  # giá trị đúng theo cách đọc tiếng Việt thông thường
    "4k": 4000, "4.000": 4000, "4 ngàn": 4000, "4 nghìn": 4000, "1tr499": 1499000, "1tr5": 1500000,
    "2tr5": 2500000, "200tr": 200000000, "100 triệu": 100000000, "520.000đ": 520000, "520k": 520000,
    "0,52 triệu": 520000,
}
print("== parse_money_vn (number_format.py)")
dung = 0
for s, want in mong_doi.items():
    try:
        got = nf.parse_money_vn(s)
    except Exception as exc:  # noqa: BLE001
        got = f"lỗi {type(exc).__name__}"
    ok = got == want
    dung += ok
    print(f"{'ĐÚNG' if ok else 'SAI '}  {s!r:14} → {got!r:>12}   (đúng phải là {want})")
print(f"đúng {dung}/{len(mong_doi)}")

print("== query_range_parser")
try:
    from ragbot.shared import query_range_parser as q  # noqa: E402
except Exception as exc:  # noqa: BLE001
    print(f"không import được: {type(exc).__name__}: {exc}")
    sys.exit(0)
for s in ["dưới 2tr", "từ 500k đến 1tr5", "trên 1000 lít", "Có mẫu nào dưới 100k không?", "đắt nhất", "bao nhiêu mẫu"]:
    try:
        r = q.parse_range_query(s)
    except Exception as exc:  # noqa: BLE001
        r = f"lỗi {type(exc).__name__}: {exc}"
    print(f"{s!r:32} → {r}")
