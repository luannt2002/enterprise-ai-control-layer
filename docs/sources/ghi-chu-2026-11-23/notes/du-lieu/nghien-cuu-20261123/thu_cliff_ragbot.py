"""Chạy THẬT hàm _cliff_detect_filter của ragbot (tách bằng ast) trên điểm RRF giả lập, với hằng mặc định của repo.

Dùng: python3 -I -B thu_cliff_ragbot.py <ragbot/src/ragbot>
"""
import ast
import sys
from typing import Any

root = sys.argv[1]
src_path = f"{root}/orchestration/retrieval_filter.py"
tree = ast.parse(open(src_path, encoding="utf-8").read())
fn = next(n for n in tree.body if isinstance(n, ast.FunctionDef) and n.name == "_cliff_detect_filter")
ns: dict[str, Any] = {"Any": Any}
exec(compile(ast.Module(body=[fn], type_ignores=[]), src_path, "exec"), ns)
f = ns["_cliff_detect_filter"]


def const(path, name):
    for n in ast.parse(open(path, encoding="utf-8").read()).body:
        if isinstance(n, ast.AnnAssign) and getattr(n.target, "id", "") == name:
            return ast.literal_eval(n.value)
        if isinstance(n, ast.Assign) and any(getattr(t, "id", "") == name for t in n.targets):
            return ast.literal_eval(n.value)


c01 = f"{root}/shared/constants/_01_http_db_client_construction_.py"
floor = const(c01, "DEFAULT_RERANK_CLIFF_ABSOLUTE_FLOOR")
mink = const(c01, "DEFAULT_RERANK_CLIFF_MIN_KEEP")
gap = const(c01, "DEFAULT_RERANK_CLIFF_GAP_RATIO")
k = const(f"{root}/shared/constants/_00_app_env_taxonomy.py", "DEFAULT_RRF_K")
c02 = f"{root}/shared/constants/_02_per_intent_rerank_skip_gate_.py"
wb, wv = const(c02, "DEFAULT_HYBRID_RRF_BM25_WEIGHT"), const(c02, "DEFAULT_HYBRID_RRF_VECTOR_WEIGHT")
print(f"hằng: floor={floor} min_keep={mink} gap_ratio={gap} rrf_k={k} w_vec={wv} w_bm25={wb}")

# 8 chunk đứng cùng hạng ở cả hai danh sách (trường hợp điểm cao nhất có thể có)
rrf = [{"chunk_id": f"c{r}", "score": wv / (k + r) + wb / (k + r)} for r in range(1, 9)]
print("điểm RRF:", [round(c["score"], 4) for c in rrf])
out, meta = f(rrf, absolute_floor=floor, gap_ratio=gap, min_keep=mink)
print(f"RRF (không reranker): vào {len(rrf)} → giữ {len(out)}; reason={meta.get('reason')}")

# đối chứng: điểm cross-encoder 0..1 (có reranker)
ce = [{"chunk_id": f"c{i}", "score": s} for i, s in enumerate([0.91, 0.88, 0.80, 0.74, 0.35, 0.30, 0.10, 0.05])]
out2, meta2 = f(ce, absolute_floor=floor, gap_ratio=gap, min_keep=mink)
print(f"đối chứng cross-encoder: vào {len(ce)} → giữ {len(out2)}; reason={meta2.get('reason')}")
