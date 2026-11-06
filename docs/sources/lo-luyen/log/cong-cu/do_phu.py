# Đo độ phủ đọc từ transcript JSONL của agent: chỉ tính số dòng mà tool Read THẬT SỰ trả về (tiền tố "N\t").
import json, sys, os, re, collections
transcript, listfile, root = sys.argv[1], sys.argv[2], sys.argv[3]
reads, seen = {}, collections.defaultdict(set)
num = re.compile(r"^\s*(\d+)\t", re.M)
for line in open(transcript, encoding="utf-8", errors="replace"):
    try: d = json.loads(line)
    except Exception: continue
    c = (d.get("message") or {}).get("content")
    if not isinstance(c, list): continue
    for b in c:
        if not isinstance(b, dict): continue
        if b.get("type") == "tool_use" and b.get("name") == "Read":
            reads[b["id"]] = os.path.realpath(b["input"].get("file_path", ""))
        elif b.get("type") == "tool_result" and b.get("tool_use_id") in reads:
            cc = b.get("content")
            text = cc if isinstance(cc, str) else "\n".join(x.get("text", "") for x in cc or [] if isinstance(x, dict))
            seen[reads[b["tool_use_id"]]].update(int(m) for m in num.findall(text))
tot = got = 0; thieu = []
for rel in open(listfile).read().split():
    p = os.path.realpath(os.path.join(root, rel))
    n = sum(1 for _ in open(p, encoding="utf-8", errors="replace"))
    k = len({i for i in seen.get(p, ()) if 1 <= i <= n})
    tot += n; got += k
    if k < n: thieu.append(f"{rel}: {k}/{n}")
print(f"PHU {got}/{tot} = {100*got/max(tot,1):.1f}%  tep_thieu={len(thieu)}")
for t in thieu: print("  THIEU", t)
