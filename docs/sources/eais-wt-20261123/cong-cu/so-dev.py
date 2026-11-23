#!/usr/bin/env python3
"""So hai lượt case study theo MÃ CÂU: so-dev.py <ra-mốc> <ra-mới>. In tổng đạt từng bên, câu được / mất / đổi câu trả lời."""
import json, sys
def load(d):
    out = {}
    for l in open(d.rstrip('/') + '/ket-qua.jsonl', encoding='utf-8'):
        r = json.loads(l)
        out[(r['Bo'], r['Ma'])] = r
    return out
a, b = load(sys.argv[1]), load(sys.argv[2])
assert a and set(a) == set(b), f"tập câu khác nhau: {len(a)} vs {len(b)}"
cham = lambda d: [k for k, r in d.items() if not r.get('KhongCham')]
print(f"mốc {sum(a[k]['Dat'] for k in cham(a))}/{len(cham(a))} · mới {sum(b[k]['Dat'] for k in cham(b))}/{len(cham(b))}")
for k in sorted(a):
    x, y = a[k], b[k]
    if x['Dat'] != y['Dat']:
        print(('ĐƯỢC ' if y['Dat'] else 'MẤT  ') + f"{k[0]}/{k[1]} [{y['Nhom']}] {x['Outcome']}→{y['Outcome']}")
    elif x['TraLoi'] != y['TraLoi']:
        print(f"đổi-câu {k[0]}/{k[1]} dat={y['Dat']} {x['Outcome']}→{y['Outcome']}")
