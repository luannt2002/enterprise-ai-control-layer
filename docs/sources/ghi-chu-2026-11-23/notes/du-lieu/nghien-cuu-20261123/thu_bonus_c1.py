"""Chạy THẬT các hàm thưởng của C-1 (retriever.py), giả lập các import nặng (qdrant, config, model) bằng module rỗng.

Đo: với câu hỏi có số hiệu văn bản tiếng Việt, (1) có đổi trọng số sang lexical không, (2) thưởng bằng bao nhiêu
cho chunk đúng và chunk SAI (khác văn bản, chỉ trùng chữ số).

Dùng: python3 -I -B thu_bonus_c1.py <đường dẫn retriever.py>
"""
import sys
import types


def stub(name, **attrs):
    m = types.ModuleType(name)
    m.__dict__.update(attrs)
    sys.modules[name] = m


class _Any:
    def __init__(self, *a, **k):
        pass


stub("qdrant_client", QdrantClient=_Any)
stub("qdrant_client.models", FieldCondition=_Any, Filter=_Any, MatchAny=_Any, MatchText=_Any, MatchValue=_Any)
stub("adapchunk")
stub("adapchunk.config", AdapChunkConfig=_Any)
stub("adapchunk.models")
stub("adapchunk.models.query", RetrievedChunk=_Any)

mod = types.ModuleType("retriever_under_test")
sys.modules["retriever_under_test"] = mod  # dataclass cần module có trong sys.modules
ns = mod.__dict__
exec(compile(open(sys.argv[1], encoding="utf-8").read(), sys.argv[1], "exec"), ns)
R = next(v for k, v in ns.items() if isinstance(v, type) and hasattr(v, "_exact_entity_bonus"))


class Chunk:  # chỉ các trường mà _build_search_text đọc
    def __init__(self, text):
        self.text, self.original_content, self.structural_path = text, None, None
        self.section_title, self.document_type, self.source_file = None, None, None


obj = R.__new__(R)  # không gọi __init__ (không cần qdrant)
cases = [
    ("Thông tư 09/2020 quy định gì?", "Thông tư 09/2020/TT-BGDĐT quy định về ...", "Nghị định 09/2020/NĐ-CP về thuế ...", "Thông tư 12/2021 về học phí ..."),
    ("Điều 5 nói gì?", "Điều 5. Phạm vi điều chỉnh ...", "Năm 2015, doanh thu đạt 35 tỷ ...", "Điều 7. Đối tượng áp dụng ..."),
    ("Dieu 5 noi gi?", "Dieu 5. Pham vi ...", "Nam 2015, doanh thu 35 ty ...", "Dieu 7. Doi tuong ..."),
    ("Gemini 2.5 Flash giá bao nhiêu?", "Gemini 2.5 Flash có giá ...", "Gemini 1.5 Pro có giá 2.5 USD ...", "Claude có giá ..."),
]
for q, right, wrong, ctrl in cases:
    phrases = R._extract_entity_phrases(q)
    b_right = obj._exact_entity_bonus(q, Chunk(right), entity_phrases=phrases)
    b_wrong = obj._exact_entity_bonus(q, Chunk(wrong), entity_phrases=phrases)
    b_ctrl = obj._exact_entity_bonus(q, Chunk(ctrl), entity_phrases=phrases)
    print(f"{q!r:34} cụm={phrases!s:22} đổi-trọng-số={'có' if phrases else 'KHÔNG'}  thưởng chunk-đúng={b_right:.2f}  chunk-SAI={b_wrong:.2f}  đối-chứng-không-trùng-số={b_ctrl:.2f}")
