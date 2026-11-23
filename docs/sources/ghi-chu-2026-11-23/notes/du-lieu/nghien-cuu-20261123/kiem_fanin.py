"""Cổng: bảng "Dựa vào", cột fan-in, tiêu đề thành phần và cạnh mermaid của đặc tả tier phải khớp nhau.

Dùng: python3 -I -B kiem_fanin.py <tệp đặc tả>   → exit 0 nếu khớp, 1 và liệt kê chỗ lệch nếu không.
"""
import re
import sys

lines = open(sys.argv[1], encoding="utf-8").read().split("\n")
deps, order, col = {}, [], {}
for ln in lines:
    m = re.match(r"^\| (C[012]\.\d+) \|", ln)
    if m and ln.count("|") >= 8:
        cells = ln.split("|")
        c = m.group(1)
        raw = cells[4].strip()
        deps[c] = set() if raw in ("—", "-", "") else {d.strip() for d in raw.split(",")}
        order.append(c)
        col[c] = cells[5].strip()

direct = {c: {x for x in order if c in deps[x]} for c in order}


def closure(c):
    seen, stack = set(), [c]
    while stack:
        cur = stack.pop()
        for x in direct[cur]:
            if x not in seen:
                seen.add(x)
                stack.append(x)
    return seen


trans = {c: len(closure(c)) for c in order}
bad = []

# cột fan-in
for c in order:
    m = re.match(r"^trực tiếp (\d+)(?:: (.+?))? · gián tiếp (\d+)$", col[c])
    if not m:
        bad.append(f"{c}: cột fan-in sai dạng: {col[c]!r}")
        continue
    n, lst, t = int(m.group(1)), m.group(2), int(m.group(3))
    listed = set() if not lst else {x.strip() for x in lst.split(",")}
    if n != len(direct[c]) or listed != direct[c]:
        bad.append(f"{c}: cột ghi trực tiếp {n} {sorted(listed)}, đếm được {len(direct[c])} {sorted(direct[c])}")
    if t != trans[c]:
        bad.append(f"{c}: cột ghi gián tiếp {t}, đếm được {trans[c]}")

# tiêu đề thành phần
seen_head = set()
for ln in lines:
    m = re.match(r"^\*\*(C[012]\.\d+) [^*]+\*\* · T[012] · fan-in trực tiếp (\d+), gián tiếp (\d+)", ln)
    if m:
        c, n, t = m.group(1), int(m.group(2)), int(m.group(3))
        seen_head.add(c)
        if c not in direct:
            bad.append(f"{c}: tiêu đề có, bảng không có")
        elif (n, t) != (len(direct[c]), trans[c]):
            bad.append(f"{c}: tiêu đề ghi {n}/{t}, đếm được {len(direct[c])}/{trans[c]}")
    elif re.match(r"^\*\*C[012]\.\d+ [^*]+\*\* · T[012] · fan-in", ln):
        bad.append(f"tiêu đề có fan-in sai dạng: {ln[:80]}")

# cạnh mermaid
node = lambda c: "C" + c[1:].replace(".", "")
want = {f"{node(x)}-->{node(d)}" for x in order for d in deps[x]}
got = set()
for ln in lines:
    if re.match(r"^  C\d+-->", ln):
        got |= {e.strip() for e in ln.split(";") if "-->" in e}
for e in sorted(want - got):
    bad.append(f"đồ thị thiếu cạnh {e}")
for e in sorted(got - want):
    bad.append(f"đồ thị thừa cạnh {e}")

# câu kết luận về fan-in (lượt soát 2, N7: đột biến câu này từng lọt qua cổng)
sent = next((ln for ln in lines if "**Fan-in trực tiếp**" in ln and "**Fan-in gián tiếp**" in ln), None)
if sent is None:
    bad.append("không thấy câu kết luận fan-in")
else:
    d_part, t_part = sent.split("**Fan-in gián tiếp**", 1)
    d_part = d_part.split("**Fan-in trực tiếp**", 1)[1]
    t_part = t_part.split(". ")[0]
    for part, val, name in ((d_part, lambda c: len(direct[c]), "trực tiếp"), (t_part, lambda c: trans[c], "gián tiếp")):
        pairs = re.findall(r"(C[012]\.\d+) \((\d+)\)", part)
        if not pairs:
            bad.append(f"câu kết luận: không đọc được danh sách {name}")
            continue
        for c, v in pairs:
            if c not in direct or int(v) != val(c):
                bad.append(f"câu kết luận: {c} {name} ghi {v}, đếm được {val(c) if c in direct else 'không có'}")
        lo, named = min(int(v) for _, v in pairs), {c for c, _ in pairs}
        miss = sorted(c for c in order if val(c) >= lo and c not in named)
        if miss:
            bad.append(f"câu kết luận: danh sách {name} thiếu {miss} (giá trị ≥ {lo})")
    g = re.search(r"kế đó ((?:C[012]\.\d+, )*C[012]\.\d+) cùng (\d+)", d_part)
    if g:
        grp, k = {x.strip() for x in g.group(1).split(",")}, int(g.group(2))
        real = {c for c in order if len(direct[c]) == k}
        if grp != real:
            bad.append(f"câu kết luận: nhóm 'cùng {k}' ghi {sorted(grp)}, đếm được {sorted(real)}")
        top_lo = min(int(v) for _, v in re.findall(r"(C[012]\.\d+) \((\d+)\)", d_part))
        gap = sorted(c for c in order if k < len(direct[c]) < top_lo)
        if gap:
            bad.append(f"câu kết luận: bỏ sót {gap}, fan-in trực tiếp nằm giữa {k} và {top_lo}")
for ln in lines:
    for c, v in re.findall(r"(C[012]\.\d+) hỏng thì (\d+) thành phần", ln):
        if c in trans and int(v) != trans[c]:
            bad.append(f"câu '{c} hỏng thì {v} thành phần': đếm được {trans[c]}")
    # lượt soát 3, L-4 (đột biến F5): câu "Cx.y (…) chỉ có fan-in N theo cột" kế bên câu kết luận
    for c, v in re.findall(r"(C[012]\.\d+)(?: \([^)]*\))? chỉ có fan-in (\d+) theo cột", ln):
        if c in direct and int(v) != len(direct[c]):
            bad.append(f"câu '{c} chỉ có fan-in {v} theo cột': đếm được {len(direct[c])}")

print(f"thành phần={len(order)} cạnh-bảng={len(want)} cạnh-đồ-thị={len(got)} tiêu-đề-có-fan-in={len(seen_head)} lệch={len(bad)}")
for b in bad:
    print("LỆCH", b)
sys.exit(1 if bad or len(order) != 26 else 0)
