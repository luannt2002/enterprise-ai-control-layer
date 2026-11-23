"""Chạy THẬT compress_chunks của ragbot (shared/prompt_compression.py) với hằng mặc định của repo.

Đo: chunk văn xuôi chứa "Giá tham khảo: ..." hoặc "Nguồn: ..." còn lại gì khi tới LLM; chunk >500 ký tự bị cắt ra sao.
Dùng: python3 -I -B thu_nen_prompt_ragbot.py <ragbot/src>   (-B để không ghi __pycache__ vào bản chép)
"""
import inspect
import os
import sys
import types

src = sys.argv[1]
sys.path.insert(0, src)
# Bỏ qua ragbot/shared/__init__.py (kéo pydantic, máy không có): đăng ký gói rỗng có __path__,
# để prompt_compression và constants vẫn chạy đúng mã gốc.
for name, rel in (("ragbot", "ragbot"), ("ragbot.shared", "ragbot/shared")):
    m = types.ModuleType(name)
    m.__path__ = [os.path.join(src, rel)]
    sys.modules[name] = m
from ragbot.shared import prompt_compression as pc  # noqa: E402

print("chữ ký:", inspect.signature(pc.compress_chunks))
cases = [
    "Gói Premium dành cho doanh nghiệp. Giá tham khảo: 1.200.000đ/tháng.",
    "Lãi suất áp dụng theo quy định. Nguồn: Thông tư 09/2020/TT-NHNN.",
    "Khách hàng xem thêm điều kiện tại Điều 7 của hợp đồng.",
    "Gói Basic không có hỗ trợ ưu tiên.",  # đối chứng: không có từ boilerplate
    " ".join(["Câu mở đầu dài về dịch vụ của công ty."] * 14) + " Giá cuối cùng là 9.900.000đ.",
]
for text in cases:
    out = pc.compress_chunks([{"content": text}], language="vi")
    got = out[0]["content"] if out else None
    print(f"VÀO ({len(text)} ký tự): {text[-70:]!r}")
    print(f"RA  ({len(got or '')} ký tự): {(got or '')[-70:]!r}\n")
