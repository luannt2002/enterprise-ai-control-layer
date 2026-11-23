"""Chạy đúng regex _ENTITY_PHRASE_PATTERN của C-1 (đọc từ tệp nguồn bằng ast, không chép tay) trên các chuỗi mẫu.

Dùng: python3 -I -B thu_regex_c1.py <đường dẫn retriever.py>
"""
import ast
import re
import sys

src = open(sys.argv[1], encoding="utf-8").read()
pat, flags = None, 0
for node in ast.walk(ast.parse(src)):
    if isinstance(node, ast.Assign) and any(getattr(t, "id", "") == "_ENTITY_PHRASE_PATTERN" for t in node.targets):
        call = node.value
        pat = call.args[0].value
        for kw in call.keywords:
            if kw.arg == "flags":
                flags = eval(compile(ast.Expression(kw.value), "<flags>", "eval"), {"re": re})
print("regex:", pat, "flags:", flags)
rx = re.compile(pat, flags)
cases = ["Điều 5", "Khoản 2 Điều 5", "Nghị định 15/2020", "Thông tư 09/2020",
         "Gemini 2.5 Flash", "Luat 59", "Dieu 5", "Thong tu 09/2020", "theo Điều 35 Luật 134"]
for s in cases:
    print(f"{s!r:28} → {rx.findall(s)}")
