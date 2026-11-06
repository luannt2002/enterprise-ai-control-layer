import json,sys
T,OUT,MARK=sys.argv[1],sys.argv[2],sys.argv[3]; last=None
for l in open(T,encoding="utf-8"):
    try: d=json.loads(l)
    except Exception: continue
    m=d.get("message") or {}
    if m.get("role")!="assistant": continue
    c=m.get("content") if isinstance(m.get("content"),list) else []
    xs=[b.get("text","") for b in c if isinstance(b,dict) and b.get("type")=="text"]
    for b in c:
        if isinstance(b,dict) and b.get("type")=="tool_use" and "Handback" in b.get("name",""):
            xs+=[v for v in (b.get("input") or {}).values() if isinstance(v,str)]
    t="\n".join(x for x in xs if x.strip())
    if MARK in t: last=t
open(OUT,"w",encoding="utf-8").write((last or "KHONG-TIM-THAY")+"\n"); print(len((last or "").splitlines()),"dòng ->",OUT)
