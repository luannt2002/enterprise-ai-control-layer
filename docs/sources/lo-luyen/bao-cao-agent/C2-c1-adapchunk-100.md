# C2 — C-1 (luận văn AdapChunk) + AdapChunk-App: đọc 100 % mã không-test (05/11/2026)

> **Phạm vi:** chỉ đọc. Không chạy mã của repo (luật 2). Mọi số trong báo cáo đến từ lệnh `wc`/`grep`/`python3` chạy trên **tệp kết quả JSON/CSV** (không phải mã repo), hoặc ghi rõ "số trong báo cáo của repo, chưa tự tái lập".
> **Giấy phép:** cả hai là bên thứ ba, không có LICENSE (`ls` thấy không có) ⇒ **chỉ học ý**. Không chép đoạn mã >5 dòng.
> **Nhãn:** `[ĐỌC]` thấy trong mã (tệp:dòng) · `[ĐO]` số từ lệnh tôi vừa chạy · `[SUY RA]` suy luận, kèm cách kiểm.
> **Quy ước tên:** `C-1/` = luận văn, `APP/` = AdapChunk-App. "Nhà cung cấp model" thay cho tên hãng.

---

## 1. Bảng phủ

**Tổng:** 75 tệp, **25.373 dòng**, đọc trọn bằng tool Read từ dòng 1 tới cuối `[ĐO: wc -l từng tệp trong C2.files, cộng = 25373]`.
**9 tệp của APP bị điều phối bỏ vì trùng sha1 với C-1** `[ĐO: sha1sum từng cặp]`: `adapchunk/chunking/{fixed,hdt,semantic,__init__}.py`, `adapchunk/models/{blocks,profile,strategy,__init__}.py`, `adapchunk/ocr_client.py` (tổng 875 dòng). Tôi đọc bản C-1 của chúng; kết luận về 9 tệp này áp cho cả hai repo.
**Tài liệu đọc thêm trọn:** `C-1/docs/specs/EXTERNAL_EVALUATION_GUIDE.md` (177), `TECHNICAL_REVIEW_AdapChunk.md` (521), `EVALUATION_PLAN.md` (238); ngoài yêu cầu: `bao_cao/BAO_CAO_TUAN_…` (162), `MUC_2_…` (75), `MUC_3_…` (93). Không có `EVALUATION_PLAN*.md` nào khác.

### 1a. C-1 (45 tệp, 13.368 dòng) `[ĐO]`

| tệp | dòng | đọc trọn? | ID |
|---|---:|:-:|---|
| adapchunk/__init__.py | 32 | ✔ | — |
| adapchunk/answer_generator.py | 216 | ✔ | 3.7, 1.4 |
| adapchunk/block_detector.py | 296 | ✔ | 3.2 |
| adapchunk/chunking/__init__.py | 17 | ✔ | 3.2 |
| adapchunk/chunking/base.py | 197 | ✔ | 3.2 |
| adapchunk/chunking/fixed.py | 101 | ✔ | 3.2, 3.9 |
| adapchunk/chunking/hdt.py | 150 | ✔ | 3.2 |
| adapchunk/chunking/hybrid.py | 149 | ✔ | 3.2 |
| adapchunk/chunking/proposition.py | 261 | ✔ | 3.2, 1.3 |
| adapchunk/chunking/semantic.py | 221 | ✔ | 3.2, 0.5 |
| adapchunk/config.py | 134 | ✔ | 3.9 |
| adapchunk/cross_checker.py | 256 | ✔ | 4.1, 4.3 |
| adapchunk/feature_extractor.py | 192 | ✔ | 4.1 |
| adapchunk/metadata_utils.py | 94 | ✔ | 3.2, 5.5 |
| adapchunk/models/__init__.py | 16 | ✔ | — |
| adapchunk/models/blocks.py | 55 | ✔ | 3.2 |
| adapchunk/models/chunk.py | 85 | ✔ | 3.2 |
| adapchunk/models/ocr.py | 17 | ✔ | — |
| adapchunk/models/profile.py | 60 | ✔ | 4.1 |
| adapchunk/models/query.py | 43 | ✔ | 3.7 |
| adapchunk/models/strategy.py | 63 | ✔ | 4.4 |
| adapchunk/narrator.py | 217 | ✔ | 3.4, 1.3 |
| adapchunk/ocr_client.py | 192 | ✔ | 3.2 |
| adapchunk/pipeline.py | 159 | ✔ | 6.5 |
| adapchunk/rag_chain.py | 74 | ✔ | 3.1 |
| adapchunk/retriever.py | 418 | ✔ | 3.3–3.6 |
| adapchunk/strategy_selector.py | 434 | ✔ | 4.1, 4.4 |
| adapchunk/vector_store.py | 217 | ✔ | 3.4, 0.5 |
| app.py | 882 | ✔ | 6.5 |
| scripts/__init__.py | 0 | ✔ (rỗng) | — |
| scripts/aggregate_deepeval_reports.py | 318 | ✔ | 5.1 |
| scripts/aggregate_retrieval_reports.py | 243 | ✔ | 3.8 |
| scripts/evaluate.py | 467 | ✔ | 5.1 |
| scripts/evaluate_chunk_boundaries.py | 791 | ✔ | 3.2, 5.1 |
| scripts/evaluate_deepeval.py | 954 | ✔ | 5.1, 5.3 |
| scripts/evaluate_offline.py | 357 | ✔ | 5.1 |
| scripts/evaluate_ragas.py | 1548 | ✔ | 3.8, 5.1, 5.2 |
| scripts/export_chunk_previews.py | 304 | ✔ | 3.2 |
| scripts/export_strategy_selection_report.py | 268 | ✔ | 4.4 |
| scripts/metrics.py | 563 | ✔ | 3.8, 3.9 |
| scripts/repair_deepeval_partial_reports.py | 412 | ✔ | 5.1 |
| scripts/rescore_12docs_reports_using_answer.py | 746 | ✔ | 5.1, 5.2 |
| scripts/rescore_deepeval_from_snapshot.py | 572 | ✔ | 5.1, 5.3 |
| scripts/run_deepeval_parallel_by_doc.py | 276 | ✔ | 5.1 |
| scripts/run_deepeval_snapshot_by_doc.py | 301 | ✔ | 5.1 |

### 1b. APP (30 tệp được giao, 12.005 dòng) `[ĐO]`

| tệp | dòng | đọc trọn? | ID |
|---|---:|:-:|---|
| adapchunk/__init__.py | 37 | ✔ | — |
| adapchunk/answer_generator.py | 676 | ✔ | 3.7, 1.4 |
| adapchunk/block_detector.py | 331 | ✔ | 3.2 |
| adapchunk/chunking/base.py | 200 | ✔ | 3.2 |
| adapchunk/chunking/hybrid.py | 153 | ✔ | 3.2 |
| adapchunk/chunking/proposition.py | 285 | ✔ | 3.2 |
| adapchunk/config.py | 172 | ✔ | 3.9 |
| adapchunk/cross_checker.py | 271 | ✔ | 4.1 |
| adapchunk/docx_parser.py | 236 | ✔ | 3.2, 6.4 |
| adapchunk/feature_extractor.py | 216 | ✔ | 4.1 |
| adapchunk/graph_engine.py | 374 | ✔ | 3.10 (GraphRAG) |
| adapchunk/metadata_utils.py | 179 | ✔ | 3.2 |
| adapchunk/models/chunk.py | 91 | ✔ | 3.2, 6.4 |
| adapchunk/models/ocr.py | 19 | ✔ | — |
| adapchunk/models/query.py | 46 | ✔ | 3.7 |
| adapchunk/narrator.py | 222 | ✔ | 3.4 |
| adapchunk/pipeline.py | 213 | ✔ | 6.5 |
| adapchunk/rag_chain.py | 521 | ✔ | 3.9, 3.10 |
| adapchunk/retriever.py | 716 | ✔ | 3.3–3.6, 3.9 |
| adapchunk/strategy_selector.py | 580 | ✔ | 4.1, 4.4 |
| adapchunk/vector_store.py | 224 | ✔ | 3.4 |
| adapchunk/xlsx_parser.py | 314 | ✔ | 3.2 |
| app.py | 3784 | ✔ (CSS ~840 dòng, UI) | 3.7, 6.5 |
| enterprise/__init__.py | 1 | ✔ | — |
| enterprise/acl_retriever.py | 129 | ✔ | 3.6, 6.4 |
| enterprise/api.py | 1051 | ✔ | 6.4, 5.5 |
| enterprise/bot_intelligence.py | 389 | ✔ | 4.1 |
| enterprise/database.py | 121 | ✔ | 6.4 |
| enterprise/models.py | 271 | ✔ | 6.4 |
| enterprise/security.py | 183 | ✔ | 6.4 |

(Tổng 13.368 + 12.005 = 25.373 dòng, 45 + 30 = 75 tệp, khớp `wc`.)

**Chỉ đọc bằng grep/đếm, không đọc trọn (không thuộc danh sách):** `tests/*` của hai repo (chỉ `grep` tên test), `QA/*`, `scripts/*.json` (đếm doc/câu), `bao_cao/ket_qua_*` (python đếm). Xem mục 6.

---

## 2. Repo này dạy gì cho từng ID

### Bức tranh một đoạn

AdapChunk = "chunking thích nghi": một **model chọn chiến lược cắt** (HDT / SEMANTIC / PROPOSITION / HYBRID; luận văn thêm FIXED) dựa trên hồ sơ cấu trúc tài liệu → **luật cứng ghi đè** → cắt → (tuỳ chọn) kể lại từng chunk bằng model → nhúng → truy hồi lai vector + BM25 → trả lời có trích dẫn. Luận điểm: "chọn chiến lược theo loại tài liệu thì tốt hơn cắt cố định". **Số trong chính repo không ủng hộ luận điểm đó** (xem 2.8), và bộ thước đo có vài chỗ tự gian lận không chủ ý (2.6, 2.7). Đây là mẫu vật rất tốt cho chữ "chưa từng có một con số tin được" của danh mục mục E.

### 2.1 ID 3.2 — Nạp và chunking

**(a) Cơ chế.**
- Hai lượt phân loại dòng Markdown thành 5 loại block (`C-1/adapchunk/block_detector.py:47-190` lượt 1, `:197-215` lượt 2 gắn `context_before/after` cho block "nguyên tử" = bảng/công thức/ảnh).
- Chunker nào cũng gọi `_respect_atomic_boundaries` (`chunking/base.py:117-154`): mỗi bảng/công thức/ảnh = đúng một chunk, kèm 1–2 câu trước/sau; `original_content` giữ bản gốc.
- 4 chiến lược: HDT cắt theo cây heading (`hdt.py:58-92`), SEMANTIC cắt tại chỗ cosine liên câu thấp hơn phân vị 25 (`semantic.py:116-117`), PROPOSITION nhờ model viết lại thành mệnh đề rồi gói lại (`proposition.py:223-261`), HYBRID chia theo H1/H2 rồi chọn chiến lược con theo từng mục (`hybrid.py:118-133`).
- Giới hạn "token" thực chất đếm **từ** (`fixed.py:39-40`, `hdt.py:36`; `config.py:13`).

**(b) Làm ĐÚNG, đáng học.**
- Block nguyên tử + ngữ cảnh kề (`base.py:117-154`): ý đúng cho bảng/công thức.
- APP có `propagate_table_headers` (`APP/adapchunk/metadata_utils.py:95-130`): bảng nhiều trang → gán lại header cho chunk "đuôi bảng". Đây là đúng bài "ragbot lỗi 2: mất header bảng" của danh mục (heuristic: gán theo thứ tự trang, reset khi gặp chunk >45 từ; chưa kiểm độ chính xác).
- Bộ nạp tách riêng theo loại tệp (docx: `docx_parser.py:56-147`, xlsx: `xlsx_parser.py:148-314`) và **chặn zip-bomb** (`docx_parser.py:23-45`, `xlsx_parser.py:92-131`).
- Lấy mẫu có phân tầng cho prompt chọn chiến lược: giữ TOÀN BỘ heading, lấy đều phần còn lại (`strategy_selector.py:160-208`), sửa đúng lỗi "head+tail" mà `TECHNICAL_REVIEW:63-76` nêu.
- Bộ nhớ đệm OCR theo băm tệp (`ocr_client.py:25-31,159-193`).

**(c) SAI / lỗ.**
1. **Fence ``` không đóng nuốt cả phần còn lại của tài liệu, im lặng.** `[ĐỌC]` `C-1/block_detector.py:51-52` đặt cờ `in_code_block`; `:57-66` bật cờ khi gặp dòng mở; `:67-70` mọi dòng sau đó bị `i += 1; continue` — không phát block, không log; hàm trả kết quả ở `:190` mà **không kiểm cờ còn bật**. Dòng đóng chỉ cần *bắt đầu bằng* ``` (`:63-64`), nên một dòng mở kiểu "```python" cũng đóng nhầm. Nội dung trong fence **bị bỏ hẳn** kể cả khi đóng đúng (có test khẳng định đây là chủ ý: `C-1/tests/test_block_detector.py:100-117`; không có test cho fence không đóng — `grep unclosed|fence` chỉ thấy các test fence đóng).
   - Nguồn gây fence hở là có thật: OCR bằng model viết lại trang thành Markdown có thể bọc ```markdown rồi bị cắt do hết token. APP tự biết chuyện này và vá bằng regex, nhưng vá **không đủ**: `APP/block_detector.py:288-294` chỉ bóc khi *cả* chuỗi bắt đầu bằng ``` và kết thúc bằng ``` (regex đòi dòng đóng); `APP/app.py:1735-1742` còn có nhánh "nếu có ```markdown ở đâu đó thì **thay toàn văn bằng nội dung khối đầu tiên**" — mất mọi chữ ngoài khối. Fence hở ở giữa vẫn lọt xuống lượt 1.
   - Hậu quả đo lường: thước đo độ phủ **không thấy** chữ mất, vì mẫu số lấy từ chính danh sách block (`scripts/metrics.py:107` `source_words = sum(b.word_count for b in blocks)`), không lấy từ văn bản nguồn.
   - `[SUY RA, chưa chạy]` Cách kiểm cho điều phối: tạo chuỗi "Mở đầu.\n\n```\nđoạn A\n\n# Heading B\nđoạn C" → `detect_blocks` chỉ ra 1 block. Chạy bằng `python -I` trong thư mục riêng.
2. **Nhãn chiến lược nói dối.** Khi model mệnh đề lỗi (hết khoá, 401/403, 429 ở APP, JSON hỏng, bị cụt `max_tokens` 4000) thì **cả lô 10 block** rơi về tách câu bằng regex (`proposition.py:121-142`, `APP/proposition.py:140-166`), nhưng chunk vẫn mang `strategy_used=PROPOSITION`. Tương tự SEMANTIC: tên embedder chứa "gemini" bị **đổi lặng lẽ** sang một model nhúng tiếng Anh nhỏ (`semantic.py:50-52`), và nếu không cài được thì dùng "embedder" 3 số (độ dài từ, độ dài ký tự, tổng mã ký tự mod 1000) (`semantic.py:68-88`). Chính báo cáo `MUC_3_…:85-93` tự thú đã chạy bảng so sánh trong chế độ suy giảm này ("proposition_only dùng tách câu", "semantic_only dùng embedder nhẹ") — mà vẫn dùng tên PROPOSITION/SEMANTIC trong các bảng.
3. **HDT bỏ tiêu đề khỏi văn bản chunk và bỏ breadcrumb khỏi bảng:** heading không được đưa vào `current_blocks` (`hdt.py:68-86`), chỉ nằm ở `structural_path`; chunk bảng sinh trước đó không có `structural_path` (`base.py:142-149` không truyền). SEMANTIC/PROPOSITION chỉ lấy block TEXT nên **bỏ heading hẳn** (`semantic.py:95`, `proposition.py:75`); FIXED lại **đưa heading vào văn bản** (`fixed.py:89-97`). Ba chiến lược khác nhau về "có heading trong chữ được nhúng hay không" — một biến gây nhiễu khi so sánh mà không ai kiểm soát.
4. **Cắt SEMANTIC luôn cắt ~25 % điểm nối** vì ngưỡng là phân vị của chính tài liệu (`semantic.py:116-117`): văn xuôi đồng nhất cũng bị cắt "như ngẫu nhiên" (`TECHNICAL_REVIEW:133-135` cũng nêu).
5. **HYBRID gửi mọi mục >300 từ cho model viết lại** (`hybrid.py:125-126`, `config.py:18`) — đắt và có nguy cơ làm sai số (không có bước kiểm "mệnh đề còn khớp nguồn"). Đường dẫn heading cho chunk mệnh đề = nối **mọi** heading trong mục kể cả heading anh em (`hybrid.py:135-145`); nhánh SEMANTIC của HYBRID không gắn đường dẫn nào.
6. **Chunk id = `uuid4()` mỗi lần chạy** (`base.py:97`); nạp lại cùng tài liệu → trùng lặp, không thay thế có phiên bản (APP chỉ xoá theo `source_file` ở tầng UI: `APP/app.py:1021-1051`). Ngược hẳn nạp "thay toàn bộ có phiên bản + băm" của EAIS.
7. **Nạp PDF ở API doanh nghiệp mất cấu trúc:** `enterprise/api.py:240-254` lấy `get_text()` thô (không heading/bảng) rồi mới "chunking thích nghi"; nếu lỗi thì **giải mã byte PDF thành chữ rác rồi lập chỉ mục** với trạng thái COMPLETED (`:252-254`). Ngoài ra `pipeline.run(...)` không truyền `page_markdowns` (`APP/pipeline.py:163`, `api.py:258-264`) nên chunk không có số trang ⇒ trích dẫn trang của API không dùng được.
8. **Trôi số trang `[SUY RA]`:** `block_detector.py:218-229` (C-1) / `:241-252` (APP) giả định các trang nối bằng đúng một dòng trống. OCR bằng model của APP giữ nguyên dấu `<!-- PAGE_BREAK -->` trong `full_markdown` (`APP/app.py:1743-1745`) trong khi `page_markdowns` đã cắt bỏ dấu và `.strip()` ⇒ mỗi ranh trang lệch ≥1–2 dòng, cộng dồn. Cách kiểm: dựng 5 trang có dấu, chạy `detect_blocks(full, page_markdowns=pages)`, so `page_number` với trang thật.
9. **`FIXED` có trong enum và trong prompt chọn chiến lược của luận văn nhưng không đi được qua chuỗi đánh giá:** `app.py:306-313` (C-1) rơi FIXED vào HybridChunker; `evaluate.py:282-288` không có FIXED (ablation ghi `error`, `:333-340`); `evaluate_ragas.py:424` ném `ValueError` và vòng lặp `:1421-1433` không bắt; `export_strategy_selection_report.py:141-143` sẽ `KeyError`. `FixedChunker` (`fixed.py`) **không được script đánh giá nào dùng** (grep `FixedChunker`: chỉ pipeline và `__init__`). APP bỏ FIXED khỏi prompt (`APP/strategy_selector.py:36-40`).

**(d) So EAIS.** EAIS không chọn chiến lược bằng model; nạp theo quy tắc, thay toàn bộ có phiên bản, băm trước/sau. AdapChunk mạnh hơn ở **bảo toàn bảng/công thức + ngữ cảnh kề + header bảng nhiều trang** (EAIS: chưa có cổng riêng — ghi nhận, chưa kiểm). EAIS tốt hơn ở: idempotent, không có đường "suy giảm im lặng", và không có kẽ hở "mất phần sau fence". Bài học mang đi: *bất biến bảo toàn chữ* — tổng chữ của các block phải bằng tổng chữ nguồn trừ khoảng trắng; nếu không thì dừng, đừng đoán.

### 2.2 ID 3.5 — Lai + xếp lại: lỗi "hai thang điểm, một ngưỡng" xuất hiện lại

**(a) Cơ chế.** Vector query lấy `top_k×4` (`retriever.py:64-70`); BM25 tự cài trên toàn collection bằng cách `scroll` hết payload vào RAM rồi **cache vĩnh viễn theo tên collection** (`:221-264`); gộp bằng **tổng có trọng số** `0.65·cosine + 0.35·(BM25/max)` + thưởng khớp thực thể (`:145-196`); nếu có reranker thì **ghi đè `chunk.score` bằng điểm thô của reranker** (`:140-141`), rồi lọc `score ≥ 0.5` (`:95`).

**(b) Đúng.** Tách đường từ khoá cho mã/số/tên riêng (`_ENTITY_PHRASE_PATTERN`, `:16-19`); BM25 đủ k1/b chuẩn (`:266-288`).

**(c) Sai.**
- `[ĐỌC]` Reranker cross-encoder trả điểm thô không chặn trong [0,1]; ngưỡng 0.5 áp lên nó (`retriever.py:92-96,141`) là đúng bài **ragbot lỗi 7** của danh mục. Reranker còn là tuỳ chọn *im lặng*: thiếu thư viện thì `pass` (`:50-52`) — cùng cấu hình chạy ở máy khác cho kết quả khác.
- APP nhận ra và vá bằng sigmoid (`APP/retriever.py:187-205`, chú thích nói rõ "để tương thích với score_threshold") — bằng chứng sống cho lỗi 7. Nhưng APP lại phá khả năng "biết im": nếu **không** chunk nào qua ngưỡng thì lấy top-k điểm cao nhất bất kể điểm (`APP/retriever.py:134-137`).
- APP gộp RRF hai truy vấn (Việt/Anh) rồi **nhân điểm RRF với 32** cho "giống thang cosine" (`APP/rag_chain.py:294-316`, hằng 32 ở `:314`). Đây là cách vá thang điểm bằng hằng số thần kỳ thay vì dùng hạng.
- APP chồng một thang bậc **thưởng điểm theo mẫu câu hỏi** (0.85 / 0.90 / 0.98 / 0.985 / 0.99 cho "X là gì", "X gồm các nội dung nào", "Điều N"; `APP/retriever.py:321-364`) kèm từ khoá miền cứng ("quản lý", "bảo đảm", "kiểm tra", "rà soát": `:615-628`) và nhánh "kết quả học tập mong đợi của chương N" + "bao nhiêu tiết/tín chỉ" (`APP/rag_chain.py:160-224`, `answer_generator.py:186-240`). Đây là **vá theo từng câu hỏi thử**, không phải năng lực truy hồi: đúng kiểu "9 ngày vá trong khuôn sai" ghi ở `~/.claude/CLAUDE.md`.
- Lexical index cache theo tên collection không bao giờ vô hiệu (`:221-231`); nạp thêm tài liệu vào collection cũ → BM25 cũ. APP chạy một "workspace" nhiều tài liệu trong một collection (`APP/app.py:3678-3704`) nên lỗi này đụng thật `[SUY RA: kiểm bằng nạp tài liệu B sau khi đã hỏi một câu về A]`.

**(d) So EAIS.** EAIS gộp theo **hạng** (RRF, `rrfK=60`), rerank lỗi → lượt lỗi (không lùi im lặng), điểm từ khoá chạy trước. Mẫu EAIS đúng hơn ở mọi điểm trên. AdapChunk có một ý EAIS chưa có: nhận diện *dạng câu hỏi* (định nghĩa / liệt kê / điều luật) để chọn tín hiệu — nhưng nên làm thành **định tuyến có test**, không phải cộng điểm.

### 2.3 ID 3.6 — Lọc quyền trước khi chấm + biết im

**(a)** `enterprise/acl_retriever.py:19-56`: lọc phòng ban + mức mật ngay trong truy vấn vector; sau đó **kiểm lại fail-closed** từng điểm trả về (`:97-120`): thiếu `department_id` → bỏ.
**(b) Đúng:** lọc ở DB rồi kiểm lại ở ứng dụng; test có ca chunk không nhãn phải bị chặn (`tests/test_enterprise_security_features.py:49-96`).
**(c) Sai:**
- `[ĐỌC]` Bộ lọc dùng khoá **gốc** `department_id`/`security_level` (`acl_retriever.py:36-53`), nhưng `_build_payload` **không** ghi hai khoá này ở gốc (`vector_store.py:147-178`); chúng chỉ nằm trong `payload["metadata"]` do `api.py:272-277` gán vào trường extra. Test giả lập điểm có khoá ở gốc (`test_enterprise_security_features.py:62-77`) — **giả định tự bịa, khác payload do mã thật ghi**.
- `[SUY RA]` Với Qdrant thật, điều kiện trên khoá vắng sẽ không khớp điểm nào ⇒ truy vấn trả rỗng cho người không phải super-admin, rồi API trả lời "chưa tìm thấy" (`api.py:721-727`). Cách kiểm: nạp một chunk qua `_process_ingest`, `scroll` đọc payload, chạy `search_with_acl` với user cùng phòng.
- Đường chat doanh nghiệp dùng **chỉ vector**, không ngưỡng điểm, không BM25 (`api.py:671-677`), nên "biết im" chỉ xảy ra khi bộ lọc rỗng. Nếu thêm lai BM25 theo kiểu `Retriever` thì `scroll` toàn collection **không có ACL** (`retriever.py:221-264`) — đây là cái bẫy kế tiếp.
- `security_level` do người tải lên tự nhập, không kiểm với mức của chính họ (`api.py:450,516`). `get_task_status` không kiểm chủ sở hữu (`:579-598`).
- Có bí mật ở `enterprise/security.py:23` (khoá JWT mặc định hard-code) và `enterprise/database.py:73-106` (tài khoản + mật khẩu seed hard-code, kể cả quản trị). Không chép giá trị. Chạy không đặt biến môi trường prod = ký token bằng khoá công khai.
**(d) So EAIS:** EAIS lọc quyền/phiên bản trước khi chấm và có test âm bằng payload do chính mã ghi. Bài học: *test mock phải sinh payload bằng chính hàm ghi*, nếu không thì mock chứng minh giả định chứ không chứng minh hệ.

### 2.4 ID 3.4 + 0.5 — Vector, embedding

- Văn bản được nhúng = `đường_dẫn_heading + (narrative || text)` (`vector_store.py:117-123`). Nghĩa là nếu bật Narrator, **vector đại diện là bản kể lại của model**, không phải chữ nguồn. `[ĐỌC]` Không script đánh giá nào gọi `Narrator` (`grep Narrator|narrat scripts/` → chỉ nhãn chuỗi và đếm; `app.py` C-1 không import) ⇒ **tầng 7 chưa bao giờ nằm trong số đo**, trong khi tài liệu kỹ thuật coi nó là đóng góp (`TECHNICAL_REVIEW:21`).
- Hai không gian nhúng khác nhau cho cắt và lập chỉ mục: SEMANTIC cắt bằng model nhỏ cục bộ (`semantic.py:50-52`), lập chỉ mục bằng model nhúng 3072 chiều từ API (`app.py:89-92` C-1; `config.py:72-75`). Không sai bản chất, nhưng là ví dụ sống cho "đổi model nhúng = đổi không gian".
- `APP/vector_store.py:40-63`: không nối được DB vector → **lùi im lặng sang bộ nhớ trong tiến trình** (mất dữ liệu khi khởi động lại, chỉ có `logger.warning`).
- Cắt chuỗi gửi nhúng ở 12.000 ký tự không báo (`app.py:82` C-1; `APP/app.py:1113`).

### 2.5 ID 3.7 — Trả lời có bằng chứng

- Lời nhắc ép dạng `[Nguồn N]` (`answer_generator.py:13-60`), phần trình bày chỉ **lọc số thứ tự hợp lệ** (`APP/app.py:1593-1628`); **không kiểm nguồn đó có đỡ mệnh đề hay không**. Còn tệ hơn: nếu mô hình không trích dẫn thì APP hiện **tất cả** nguồn như "đã trích" ("DO NOT HIDE SOURCES", `APP/app.py:1631-1661`). Hiển thị nguồn ≠ bằng chứng. EAIS có `BindClaims` (mệnh đề ↔ đoạn).
- Công tắc "CoVe" (kiểm chứng 3 bước theo `help` ở `APP/app.py:3583`) thực chất chỉ **thêm 3 câu vào prompt** và đặt nhiệt độ 0 cho nhánh stream (`APP/answer_generator.py:263-276, 416-422`); nhánh không-stream không đặt nhiệt độ. Lời khai UI ≠ cơ chế.
- Chuẩn tắc đúng: dữ liệu miền (KQHT = kết quả học tập mong đợi, chương) nhúng thẳng vào `build_context` dùng chung (`APP/answer_generator.py:186-240`) — vi phạm tinh thần cổng "chữ miền không vào mã dùng chung" của EAIS.

### 2.6 ID 3.8 — Đo RAG (đây là mẫu vật chính)

**(a) Cơ chế đo, đúng như tài liệu của repo.** `EXTERNAL_EVALUATION_GUIDE.md:5-16` đặt khung tách tầng (nạp → chunk → metadata → truy hồi → sinh); `:18-40` nói thẳng: "chunk đúng không vào top-k ⇒ lỗi truy hồi/chunk; vào top-k mà trả lời sai ⇒ lỗi sinh"; `:140-151` có bảng mã lỗi (`RETRIEVAL_MISS`, `RANKING_LOW`, `GENERATION_UNGROUNDED`, `SYNTHESIS_FAIL`, `INSUFFICIENT_SOURCE`…). Mã: mỗi câu hỏi lưu `retrieved_chunk_ids`, điểm, trang, đường dẫn, độ trễ (`evaluate_ragas.py:161-179`) — nguyên liệu đủ để tách tầng.

**(b) Làm đúng.**
- Giữ **toàn bộ đầu ra thô theo câu** (`per_question`) và cho phép **chấm lại bằng bộ chấm khác mà không chạy lại truy hồi/sinh** (`rescore_deepeval_from_snapshot.py:1-14`). Đây là cách làm đúng để so bộ chấm.
- Có chạy **hai bộ chấm** (RAGAS và DeepEval) trên **cùng** đầu ra `[ĐO]`: kết luận thứ hạng giống nhau (xem 2.8).
- Tách theo 6 loại câu hỏi (`evaluate_ragas.py:1172-1179`; `validate_dataset` ép đủ hạn mức loại, id duy nhất, nhãn khớp manifest: `evaluate_offline.py:43-156`).
- Ghi trạng thái `completed/partial/failed`, lỗi hạn mức theo câu (`evaluate_ragas.py:887-918`).

**(c) Sai / lỗ — gắn tệp:dòng.**
1. **Truy hồi được đo bằng chuỗi con so với *đáp án*, không bằng id chunk vàng.** `compute_retrieval_metrics_by_substring` (`scripts/metrics.py:449-527`) coi một chunk "đúng" nếu 50 ký tự đầu của một đơn vị đáp án nằm trong chunk (hoặc ngược lại, hoặc chuỗi con chung dài ≥50). Hai khuyết tật: (i) đơn vị đáp án ngắn hơn 50 ký tự → `b[:50] in a` thành phép tìm chuỗi con **không có độ dài tối thiểu** (`:535-540`), dễ khớp bừa; (ii) đáp án được diễn đạt lại → khớp trượt. Gọi `evaluate_ragas.py:1449-1453` truyền `qr.answer`.
2. **Hàm đo theo id chunk có sẵn nhưng 0 nơi gọi** `[ĐO: grep "compute_retrieval_metrics(" → 0 caller]` (`metrics.py:388-446`). `relevant_chunk_ids` — thứ tài liệu mô tả ở `EXTERNAL_EVALUATION_GUIDE:84-97` và `TECHNICAL_REVIEW:252` — chỉ xuất hiện trong 2 tệp .md, không trong mã hay bộ dữ liệu `[ĐO: grep -rln]`. ⇒ **khung tách lỗi theo tầng là lời khai trên giấy**: mã không phân biệt được "chunk đúng không vào top-k" với "chunk đúng vào top-k".
3. **Hai số mâu thuẫn không ai gọi tên:** trên chính bảng của repo, Hit@4 (proxy) chỉ **0,25** cho baseline trong khi Faithfulness **0,94** `[ĐO: đọc retrieval_12docs_6cat_scoreboard.csv và rescored_12docs_answer_scoreboard.csv]`. Faithfulness đo "câu trả lời bám ngữ cảnh đã lấy", **không đo "đã lấy đúng"**; Hit thấp + Faithfulness cao = hệ trả lời trung thành với đoạn sai (hoặc proxy hỏng). Không có công cụ nào trong repo phân xử.
4. **Không có ca âm** (không đáp án / ngoài quyền): `evaluate_offline.py:54-60` chốt đúng 6 loại câu hỏi, không có loại "không có trong tài liệu". Khi không lấy được gì, chuỗi từ chối cố định được trả (`evaluate_ragas.py:689`) nhưng không có phép chấm "im đúng chỗ".
5. **Điểm gộp tự rơi thành trung bình của thứ còn lại:** `_summarize_metrics` (`evaluate_ragas.py:955-964`) bỏ metric thiếu (`None`/NaN) khi tính `composite_score`; bảng xếp hạng vẫn sắp theo `composite` kể cả `partial` (`:1513-1517`). Biến thể bị mất metric khó (vì lỗi/hạn mức) trông **tốt lên**. Danh mục (5.1) nói ngược: thiếu = INCONCLUSIVE.
6. **Phần mẫu số của độ phủ lấy từ chính block** (xem 2.1(c)1) ⇒ metric không thấy mất chữ.
7. **Điểm "chất lượng chunk" tổng hợp** (`metrics.py:316-343`): trọng số 25/25/15/15/10/10 do tác giả chọn; coherence cho chunk 1 câu điểm tuyệt đối 1.0 (`:188-192`) — thưởng chunk vụn; 10 % điểm là "có `structural_path` hay không" ⇒ HDT thắng theo định nghĩa.
8. **Số liệu đầu vào không nằm trong repo:** `rescore_12docs_reports_using_answer.py:15-17,34-37` dùng đường dẫn tuyệt đối trên máy tác giả và 3 tệp QA `evaluate_new/*.json` mà thư mục đó **không có** `[ĐO: ls C-1/evaluate_new → không tồn tại]`. Bộ `scripts/ragas_eval_dataset.json` (12 tài liệu, 120 câu `[ĐO]`) có id **khác hoàn toàn** với 12 id trong bảng điểm (`tech_spec,cdc_faq,…` so với `pl_*, gd_*, yt_*,…`) `[ĐO]`. ⇒ bảng điểm đầu bài **không tái lập được từ repo**.
9. **Bảng điểm ghép từ nhiều lượt chạy và nhiều bộ chấm.** `rescore_12docs…:56-67` lấy mỗi tài liệu từ **hai** báo cáo cũ (một chứa các biến thể, một chứa `baseline_fixed`, thư mục khác nhau); `:69-77` giữ Faithfulness/AnswerRelevancy từ lượt cũ, **chấm lại** ContextPrecision/Recall bằng bộ chấm khác và theo `answer` thay vì `reference` — tức **chuẩn vàng bị đổi sau khi đã có kết quả**; `repair_deepeval_partial_reports.py:56-59` sửa các ô thiếu bằng bộ chấm *lớn hơn* mặc định của lượt chính (`rescore_deepeval_from_snapshot.py:113-116`). Một hàng trong bảng có thể chứa điểm của hai bộ chấm.
10. **Tập tài liệu không đều giữa các cột:** `baseline_fixed` và `semantic_only` n=12, ba biến thể còn lại n=11 (thiếu `trustworthy_ml`) `[ĐO]`; trung bình theo cột không so được cùng tập.
11. **Một lượt chạy (k=1) mỗi câu**, không có `pass^k`/lặp; nhiệt độ sinh 0,1 (`config.py:45`) và nhánh Gemini-SDK của `answer_generator.generate` không đặt nhiệt độ (`:128-131`).
12. **Cùng một chuỗi tên model** là mặc định của bộ chọn chiến lược, bộ trả lời (`C-1/config.py:36,118`) và bộ chấm (`evaluate_ragas.py:1245`, `evaluate_deepeval.py:630`); lượt rescore chính lại chấm bằng nhà cung cấp trùng với nhà cung cấp của bước kể lại/mệnh đề (`config.py:37-38`, `rescore_12docs…:85-95`). Tự ưu ái (5.3) chưa được kiểm.

**(d) So EAIS.** EAIS tách đo truy hồi (Recall@k) khỏi đo trả lời, có ca âm, nhánh nền chạy cùng bộ ca, `evals/runner.go` ép mã thoát PASS/FAIL/INCONCLUSIVE và cổng cấm SKIP. Repo này giống EAIS về **ý** (tách tầng, nhánh nền, chia theo loại câu) và kém ở **ép bằng máy**: mọi điều trên là chữ trong .md. Điểm repo có mà EAIS nên học: chấm lại từ bản chụp (không chạy lại hệ) để so bộ chấm.

### 2.7 ID 3.9 — Retrieval engineering: baseline có thật chạy cùng bộ ca không?

**Trả lời kiểm bằng mã: CÓ chạy cùng bộ ca, cùng bộ truy hồi, cùng bộ trả lời — nhưng baseline chịu bất lợi cấu trúc ở hai thước và lợi thế cấu trúc ở một thước.**

`[ĐỌC]` Trong `evaluate_ragas.py` mọi biến thể (kể cả `baseline_fixed`) đi qua cùng `_prepare_variant_document` → cùng `Retriever(config)` (`:1380`) → cùng `AnswerGenerator` → cùng `questions` của tài liệu (`:1421-1443`); `top_k=4`, ngưỡng 0,3, `use_rerank=False` cho tất cả (`:1238-1239, 1331-1333`).

Khác biệt chưa được kiểm soát:
- **Baseline = 512 từ cắt qua `markdown.split()` rồi nối bằng một dấu cách** (`:433,445`): mất xuống dòng, bảng Markdown thành một dòng dài, cắt giữa câu. Một baseline công bằng cho bảng nên cắt theo dòng. Chunk thích nghi tối đa 1000 từ (`config.py:13`) ⇒ cùng top_k=4 nhưng **ngân sách ngữ cảnh khác nhau** (tối đa ~2.000 so với ~4.000 từ).
- **Chunk thích nghi mang metadata mà baseline không có** (đường dẫn heading được nhúng và lọt vào văn bản BM25: `vector_store.py:117-123`, `retriever.py:361-374`; baseline `structural_path=None`, `evaluate_ragas.py:454`). Nghĩa là "chunking" và "thêm đường dẫn heading vào văn bản" bị nhập một; không có nhánh nền "cắt cố định + thêm đường dẫn".
- **Baseline có lợi thế ẩn ở dữ liệu ra:** `retrieved_contexts = original_content or text` (`:731`); baseline đặt `original_content = text` (`:456`).
- **Bộ đo ranh giới** thì thiên vị đến mức tautology (xem 2.8).

**Cái repo cho thấy về 3.9:** thiếu "bảng trước/sau theo từng câu: cứu được mấy câu, làm hỏng mấy câu" — chỉ có trung bình theo tài liệu.

### 2.8 ID 5.1 + 5.2 — Eval và so hai hệ (số của chính repo)

**Số tôi chạy trên tệp kết quả** (`C-1/QA/rescored_12docs_answer/…`, đọc bằng `cat`/`python3`, **không** chạy mã repo; đây là số trong báo cáo của repo, tôi chỉ tổng hợp lại, chưa tái lập lượt chạy):

| biến thể | n tài liệu | Faith. | CtxPrec | CtxRec | AnsRel | composite (RAGAS) | composite (DeepEval, bộ chấm lớn hơn) | Hit@4 (proxy) |
|---|--:|--:|--:|--:|--:|--:|--:|--:|
| baseline_fixed | 12 | 0,9402 | 0,7808 | 0,8817 | 0,7151 | **0,8294** | **0,8437** | **0,2500** |
| semantic_only | 12 | 0,8396 | 0,7345 | 0,7482 | 0,6996 | 0,7555 | 0,8321 | 0,2167 |
| hdt_only | 11 | 0,8448 | 0,6727 | 0,6564 | 0,7059 | 0,7199 | 0,7915 | 0,2000 |
| hybrid_only | 11 | 0,8278 | 0,6758 | 0,6477 | 0,6746 | 0,7065 | 0,7906 | 0,1727 |
| proposition_only | 11 | 0,7657 | 0,5899 | 0,5691 | 0,6347 | 0,6399 | 0,7305 | 0,1545 |

- Theo từng tài liệu (composite RAGAS): `baseline_fixed` thắng **8/12**, `semantic_only` thắng 4/12, hdt/hybrid/proposition thắng 0 `[ĐO]`.
- Với 9 tài liệu mà nhãn "oracle" trong manifest hiện hành ánh xạ được sang một biến thể đã chạy, **baseline ≥ biến thể-oracle ở 9/9** `[ĐO]` (ví dụ `pl_huongdan_dkdn_05`: oracle HYBRID 0,616 so baseline 0,926). Lưu ý: nhãn hiện hành đã bị sửa sau khi thấy dự đoán (xem 2.9), nên đây là phép thử *thuận lợi* cho bộ chọn mà baseline vẫn thắng.
- **Không có biến thể "thích nghi đầy đủ" (`adapchunk_full`, `oracle`, `llm_selector_only`, `rule_based_adaptive`) nào trong bảng RAG** `[ĐO: grep trong *.json chỉ thấy khoá oracle ở file ranh giới và 1 file dataset]`. Bảng chứng minh "mỗi chiến lược đơn lẻ kém baseline", **không** chứng minh/bác bỏ "chọn chiến lược theo tài liệu".
- DeepEval chấm lại **cùng đầu ra** cho thứ hạng như RAGAS ⇒ đồng thuận bộ chấm, **không** phải tái lập độc lập.

**Thiếu so hai hệ đúng nghĩa (5.2):**
- `[ĐO: grep -riE "bootstrap|confidence.interval|wilcoxon|mcnemar|p.value|ci95" trên scripts/, adapchunk/, app.py → 0 khớp]`; tôi đã đọc trọn mọi script nên 0 này là thật, không phải "mẫu sai". `EVALUATION_PLAN:162-176` quy định bootstrap 95 % + kiểm định ghép + Bonferroni α=0,0025; `EXTERNAL_EVALUATION_GUIDE:108` hứa "bảng có CI". **Lời hứa trên giấy, mã không có.**
- Không so từng câu (không có bảng "câu nào chỉ baseline đúng / chỉ thích nghi đúng"). Mọi so sánh là trung bình theo tài liệu, 12 điểm, rất không đều.
- Nếu làm bootstrap, **phải bootstrap theo tài liệu (cluster)**: 10 câu/tài liệu không độc lập; hiệu 8/12 vs 4/12 tài liệu có n=12, khoảng tin cậy sẽ rộng — đừng để 120 câu tạo ảo giác n=120.

**Bộ đo ranh giới `evaluate_chunk_boundaries.py` — tautology, bằng mã:**
- Chunk baseline dựng với `original_content=None`, `block_types=["TEXT"]`, `structural_path=None` (`:150-158`).
- Một bảng/công thức chỉ được tính "bảo toàn" nếu chunk khớp có `original_content` **và** loại block chứa TABLE/FORMULA (`:247-254`) ⇒ baseline **luôn** bị tính `table_split`/`formula_split` cho mọi bảng, bất kể có bị cắt thật hay không.
- Với tài liệu "có cấu trúc", mọi chunk TEXT không có `structural_path` bị tính `heading_context` (`:268-273`) ⇒ baseline và cả SEMANTIC/PROPOSITION (vốn không sinh đường dẫn) **thua theo định nghĩa**; HDT thắng 11/11 (`MUC_3_…:65`) vì chính nó là chiến lược duy nhất điền `structural_path`. Con số "HDT 77 vi phạm so với SEMANTIC 389" đo "ai điền metadata", không đo "ai giữ ranh giới".
- `Table Split = 63` y hệt ở cả 4 chiến lược (`MUC_3_…:56-61`) dù bảng là block nguyên tử không bao giờ bị chẻ ⇒ không đo chẻ. `[SUY RA]`: đối sánh chỉ dùng 80 ký tự đầu (`:194-207`), nhiều bảng chung dòng tiêu đề ⇒ `len(matches) != 1` ⇒ bị tính. Cách kiểm: in số khớp cho 63 bảng đó.
- Tài liệu lỗi bị `skipped` rồi **loại khỏi tổng hợp** (`:370-372,576-591`) — không tính như thất bại.

### 2.9 ID 4.1 + 4.4 (+4.3) — "Chỗ model chọn chiến lược TRƯỚC khi đo"

Câu hỏi của điều phối: model chọn chiến lược trước khi có bất kỳ phép đo nào? **Có, và chưa từng được đo lại bằng hiệu quả truy hồi.**

- **Đầu vào** chỉ là hồ sơ cấu trúc + mẫu block (`strategy_selector.py:211-225`), không hề có thứ đo hiệu quả. Không có bước "thử 2–3 ứng viên trên vài câu hiệu chỉnh của chính tài liệu rồi chọn theo Hit@k".
- **Hồi quy "luật mềm → luật cứng":** `cross_checker.py:232-256` có 10 luật ngưỡng viết tay, **luật đầu tiên khớp thắng**; ngưỡng (0,4 / 0,25 / 0,08 / 50 từ / 300 từ / 20 heading…) không dựa dữ liệu nào trong repo. Có luật "tín hiệu thấp → HYBRID" chạy sau cùng (`:197-205`) nên một lần model lỗi (bị trả `HYBRID` conf 0 ở `strategy_selector.py:374-380`) vẫn có thể bị luật khác ghi đè trước đó mà không ai biết là lỗi (chỉ `risk_factors=["llm_failure"]`).
- **Chuẩn "đúng" = nhãn người**, và **nhãn bị sửa sau khi thấy dự đoán:** `MUC_2_…:5` ghi rõ "nhãn `expected_strategy` đã được cập nhật … bảng này được đồng bộ lại từ dự đoán cũ ... không gọi lại selector". Độ chính xác 86,21 % (25/29) là "khớp nhãn người", không phải "chọn đúng thì RAG tốt hơn". `[ĐO]` manifest `data_evaluate` có HDT 11, HYBRID 11, PROPOSITION 8, **SEMANTIC 0**; `eval_manifest_40.json` cân bằng 10/10/10/10.
- **APP: prompt chọn chiến lược đã bị "luyện" lên đúng các tài liệu đánh giá.** `APP/strategy_selector.py:57-92` có 5 "cổng cứng" kèm ngưỡng số, một cổng gọi đích danh "trustworthy ML" (`:75`) — tên một tài liệu trong bảng điểm; các mẫu A/B/C của HYBRID/PROPOSITION/HDT (`:99-124, :144-153, :166-181`) là tổ hợp ngưỡng khớp từng loại tài liệu cụ thể (`has_toc=truex` gõ sai ở `:167`). Đó là **đưa tập test vào prompt**, rồi báo độ chính xác trên chính tập đó. Hơn nữa: nếu luật viết được bằng ngưỡng số thì để mã chạy (đã có `cross_checker`), không cần model đọc ngưỡng rồi "đoán lại" — đúng nguyên tắc 4.1 "luật trước, model sau" của EAIS.
- **Dự phòng sang model chưa đo:** `APP/strategy_selector.py:386-415` thử lần lượt 4 tên model; `APP/answer_generator.py:326-341, 306-318` chuyển model/nhà cung cấp khi gặp hạn mức; vết không ghi model nào đã trả lời. Danh mục 4.4: "**không bao giờ** fallback sang model chưa đo".
- **Ba bản chọn khác nhau trong một repo:** `pipeline.py:117` và `evaluate.py` truyền `blocks`; `app.py:455` (C-1) KHÔNG truyền; `evaluate_ragas.py:1233-1237` mặc định KHÔNG truyền ("để khớp app") ⇒ phần lớn thực nghiệm RAG chạy bộ chọn **chỉ với hồ sơ số**, trong khi tài liệu mô tả "model thấy cây cấu trúc".
- **Điểm tốt:** `StrategyDecision` ghi `was_overridden / original_strategy / override_reason` (`models/strategy.py:61-63`; `cross_checker.py:213-225`) — vết tốt cho 5.5. `TECHNICAL_REVIEW` (do một phiên AI soát) đã chỉ ra 5 lỗi thật và mã sau đó sửa được vài lỗi (`or`→`and` ở `cross_checker.py:162-166`; lấy mẫu phân tầng) — nhưng CI bootstrap (P2-D) và chunk-id (P1-C) thì **không** được làm.

**(d) So EAIS:** EAIS S4/S5 phân loại ý định bằng luật tất định + chỉ 4/12 route cần model. Ở đây thì "loại tài liệu" (đầu vào) bị giao cho model trước khi có số đo — còn đắt (mỗi tài liệu 1 lượt model + thêm mệnh đề/kể lại) và không ổn định. Khi nào AdapChunk tốt hơn: tài liệu lạ, nhiều loại trộn, chưa có luật. Khi nào EAIS tốt hơn: khi tập loại ổn định (ca khách cố định) — tức hầu hết.

### 2.10 ID 5.3 + 5.6 — Giám khảo và cổng phải đỏ được

- Hai bộ chấm cùng họ prompt (RAGAS và DeepEval); ghi bộ chấm trong metadata nhưng không có "đo bộ chấm bằng lỗi cài sẵn" (5.3). `EXTERNAL_EVALUATION_GUIDE:121-138` đặt chính sách "một evaluator chính", nhưng bảng chính lại pha điểm của hai bộ chấm (2.6(c)9).
- Test: nhiều test dùng mock/stub (`tests/`: 16 mục ở C-1, 27 ở APP theo `ls`; chỉ `grep`, không đọc trọn). Mẫu đáng cảnh: test ACL mock payload sai khuôn (2.3); test fence chỉ khẳng định "bỏ nội dung fence" (2.1). Chưa thấy đột biến (`mutate`). `[chưa đo]` số test và độ phủ — tôi cố ý không chạy.

---

## 3. Luồng chính

### 3.1 Nạp (C-1 `pipeline.run`, `pipeline.py:77-159`)

| bước | gọi | model/DB/mạng |
|---|---|---|
| đầu vào | OCR PDF `ocr_client.py:78-102` (hoặc JSON/MD) | **mạng** (OCR từ nhà cung cấp, cache theo băm tệp `:159-193`) |
| 2 | `detect_blocks` (`block_detector.py:265-296`) | cục bộ |
| 3 | `extract_features` (`feature_extractor.py:31-150`); `langdetect` cho ngôn ngữ (`:153-163`) | cục bộ |
| 4 | `select_strategy` (`strategy_selector.py:383-434`) | **1 lượt model** (≤3 lần thử, ngủ giữa các lần), lỗi → HYBRID conf 0 |
| 5 | `cross_check` (`cross_checker.py:246-256`) | cục bộ, 10 luật, khớp-đầu-thắng |
| 6 | `chunker.chunk` (`pipeline.py:128-138`) | HDT/FIXED cục bộ; SEMANTIC model nhúng nhỏ cục bộ (hoặc embedder 3 số); PROPOSITION **model theo lô 10 block**; HYBRID tuỳ mục (>300 từ → PROPOSITION) |
| 6b | `enrich_chunks_metadata` (`metadata_utils.py:48-94`) | cục bộ |
| 7 | `Narrator.narrate` (`narrator.py:72-117`) | **model theo lô 20 chunk** |
| lưu | `QdrantStore.upsert` (`vector_store.py:173-201`) | **mạng**: nhúng từng lô + **DB vector** |

`app.py` (C-1) **bỏ tầng 7**, dùng `select_strategy` không có `blocks` (`app.py:455`), FIXED→Hybrid (`:306-313`); APP thêm `propagate_table_headers` (`APP/app.py:2084`).

### 3.2 Hỏi (`rag_chain.py:43-74` C-1; APP `:318-423`)

1. `_rewrite_query` — 1 lượt model nếu có lịch sử (C-1 `:25-41`; APP bỏ qua với câu "tự đủ" `:48-72`).
2. (APP) dịch câu hỏi sang tiếng Anh bằng model + truy hồi lần 2 + RRF×32 (`APP/rag_chain.py:276-316, 352-363`).
3. `Retriever.retrieve` (`retriever.py:54-96`): nhúng câu hỏi (**mạng**) → truy vấn vector (**DB**) → BM25 cục bộ trên bản `scroll` toàn collection → trộn có trọng số → (tuỳ chọn) rerank → ngưỡng → cắt top_k.
4. (APP) mở rộng: trang kề cho câu liệt kê, cùng trang cho "KQHT chương N", từ khoá "bao nhiêu X" (`APP/rag_chain.py:369-393`).
5. `build_context` (`answer_generator.py:98-115`): **dùng `chunk.text` + `original_content`**, *không* dùng narrative dù chú thích nói "narrated".
6. `generate_stream` (**model**) → trích `[Nguồn N]` → UI lọc chỉ số.
7. Không có bước kiểm câu trả lời sau sinh (khác S9 của EAIS).

---

## 4. Bài lab đề xuất (thấp → cao)

> Luật chung: viết bằng Go, dữ liệu giả, **không** gọi model thật trừ bài L5; mỗi bài phải có phép phá làm kiểm tra ĐỎ.

**L1 — Bảo toàn chữ khi tách khối (ID 3.2, 5.1).**
- *Đề:* nhận Markdown, trả danh sách khối. Với **mọi** đầu vào hợp lệ hoặc dị dạng, tổng chữ của các khối cộng chữ "bị bỏ có khai báo" phải bằng chữ nguồn (so theo băm từng dòng). Fence mở không đóng không được làm mất dòng nào.
- *Phép phá:* (1) fence mở giữa tài liệu không có đóng; (2) fence 4 dấu `` ` ``, `~~~`; (3) dòng "```python" nằm trong fence.
- *Đáp án:* lỗi gốc `C-1/adapchunk/block_detector.py:51-70,190`; vá một phần nhưng chưa đủ `APP/block_detector.py:288-294`, `APP/app.py:1735-1742`; mẫu số sai `scripts/metrics.py:107`. Thiết kế đúng = kiểm bất biến ở cuối `detect_blocks`, không dựa vào regex đoán.

**L2 — Ngưỡng sau gộp hai thang điểm (ID 3.5, 4.3).**
- *Đề:* cho hai danh sách xếp hạng (BM25 + vector), gộp, rồi giữ lại các mục "đủ tốt". Mục đúng không được bị loại chỉ vì đổi bộ xếp hạng.
- *Phép phá:* thêm một "reranker" trả điểm thô trong [-10, +10]; cùng ngưỡng 0,5 phải đỏ. Rồi cho trường hợp "không mục nào qua ngưỡng": hệ phải *im*, không được nới ngưỡng.
- *Đáp án:* lỗi `C-1/retriever.py:92-96,141`; vá sigmoid `APP/retriever.py:187-205`; nới ngưỡng phá im `APP/retriever.py:134-137`; hằng ×32 `APP/rag_chain.py:314`; mẫu đúng EAIS `semantic.go:99`/`:52` (RRF theo hạng).

**L3 — Thước đo không được phép thiên vị (ID 5.1, 5.6).**
- *Đề:* viết đếm "bảng bị cắt thật" = số bảng nguồn mà các dòng của nó không nằm trọn trong một chunk. Chạy trên hai bộ cắt: cắt 512 từ **theo dòng** và cắt 512 từ **qua khoảng trắng**.
- *Phép phá:* đổi `structural_path` của chunk sang rỗng — kết quả "vi phạm" không được đổi; đổi baseline sang cắt theo dòng giữ bảng — số "bảng bị cắt" của baseline phải về 0.
- *Đáp án:* thước gốc tautology `scripts/evaluate_chunk_boundaries.py:150-158,247-254,268-273`; 63 giống nhau `MUC_3_…:56-61` (nghi va chạm 80 ký tự, `:194-207`).

**L4 — Tách lỗi theo tầng bằng nhãn chunk vàng (ID 3.8, 3.9).**
- *Đề:* 30 câu hỏi có `gold_chunk_id` gán bằng cách tìm trong NGUỒN (mù hệ), tính bảng 2×2 (chunk vàng trong top-k? × câu trả lời đúng?) và gọi tên bốn ô: lỗi truy hồi / lỗi sinh / đúng / may.
- *Phép phá:* thay chunk vàng bằng một chunk *trùng chữ đáp án nhưng sai ngữ cảnh*; thước dựa chuỗi con vẫn "Hit", thước dựa id phải "Miss". Rồi đo thêm câu *không có đáp án*.
- *Đáp án:* thước chuỗi con `scripts/metrics.py:449-527,535-540`; thước id có sẵn nhưng 0 caller `:388-446`; khung tách tầng trên giấy `EXTERNAL_EVALUATION_GUIDE:18-40,140-151`; mâu thuẫn Hit@4 0,25 vs Faith 0,94 ở 2.6(c)3; mẫu EAIS `evals/runner.go`.

**L5 — Nhánh nền và so từng câu (ID 5.2, 3.9).**
- *Đề:* với 2 hệ cắt (A = cắt cố định theo dòng, B = cắt theo heading), cùng ngân sách ngữ cảnh (tổng từ đưa vào bằng nhau), cùng bộ ca; xuất bảng *từng câu*: A đúng-B sai, A sai-B đúng; kèm McNemar chính xác và CI bootstrap **theo tài liệu**.
- *Phép phá:* hoán đổi tên A/B → kết luận phải đảo dấu; nhân đôi bộ ca bằng cách lặp từng câu → CI **không** được hẹp đi (vì cluster theo tài liệu).
- *Đáp án:* baseline gốc `evaluate_ragas.py:433,445,568-574`; ngân sách ngữ cảnh khác `config.py:13` vs 512; không CI (grep 0); mẫu EAIS `McNemarExact` `evals/g7.go:322`.

**L6 — Chọn chiến lược bằng đo, không bằng lời (ID 4.4, 6.2).**
- *Đề:* với mỗi tài liệu, chạy 2–3 ứng viên cắt trên 10 câu hiệu chỉnh *của chính tài liệu* rồi chọn theo Hit@k/đồng; so với nhánh nền "luôn cắt theo heading" trên 10 câu *giữ lại*. Báo đồng/câu ĐẠT.
- *Phép phá:* rò nhãn — cho bộ chọn thấy câu giữ lại, phải thấy điểm giữ lại phồng lên so với điểm giữ-kín.
- *Đáp án:* chọn-trước-đo `strategy_selector.py:211-225,383-434`; nhãn đổi sau dự đoán `MUC_2_…:5`; prompt luyện lên tập test `APP/strategy_selector.py:57-92`; kết quả "oracle thua baseline 9/9" ở 2.8.

**L7 — ACL: test sinh payload bằng chính mã ghi (ID 3.6, 6.4).**
- *Đề:* hai phòng ban A, B; người A hỏi, tuyệt đối không thấy chunk của B, và vẫn thấy chunk của A.
- *Phép phá:* đổi tên trường ACL trong hàm ghi — test phải đỏ (không được xanh vì mock). Thêm đường BM25 — kiểm vẫn không rò.
- *Đáp án:* `enterprise/acl_retriever.py:36-53` vs `adapchunk/vector_store.py:147-178` vs `enterprise/api.py:272-277`; mock sai khuôn `tests/test_enterprise_security_features.py:62-77`; `Retriever._get_lexical_index` không ACL `retriever.py:221-264`.

---

## 5. Danh mục đang thiếu hoặc nói sai (so với điều tôi đọc)

1. **3.2 "Bẫy: baseline cắt cố định 512 thắng mọi cách cắt thích ứng" — đúng về số, nhưng bằng chứng yếu hơn câu chữ.** Số xác nhận `[ĐO]` (2.8): baseline composite 0,8294 so với 0,7555/0,7199/0,7065/0,6399; thắng 8/12 tài liệu; DeepEval cùng thứ hạng. Nhưng danh mục nên ghi thêm 4 giới hạn: (a) bảng RAG **không có** nhánh "thích nghi đầy đủ"; (b) hai chiến lược trong bảng chạy ở **chế độ suy giảm** (tách câu / embedder 3 số) theo chính báo cáo `MUC_3_…:85-93`; (c) "512" là 512 **từ** qua khoảng trắng, không phải token, không theo dòng; (d) ngân sách ngữ cảnh khác nhau. Kết luận an toàn: *"bản cài đặt này, ở cấu hình này, không thắng nhánh nền"*, chưa phải *"chunking thích nghi sai"*.
2. **3.8 cần thêm một dòng:** "Faithfulness cao + Hit thấp = trung thành với đoạn sai." Repo có cả hai số trái chiều và không ai gọi tên.
3. **3.8/5.1 cần thêm "ca âm"** là bắt buộc ở bộ ca: bộ ở đây không có loại "không có trong tài liệu".
4. **3.6 "biết im" nên thêm phản mẫu "nới ngưỡng khi rỗng"** (`APP/retriever.py:134-137`) và **"thay chữ im bằng hỏi-lại"** (`enterprise/bot_intelligence.py:164-244`, `api.py:721-727`): hai cách phổ biến phá bất biến "không có đoạn đủ tốt thì nói không biết".
5. **3.2/5.5 nên thêm "nhãn nói dối"** (chunk ghi `PROPOSITION` nhưng được tạo bằng tách câu): vết phải ghi **đường thực sự đã chạy** (đây chính là 5.5 "vết không ghi đè" nhưng cho chunk).
6. **3.2 nên thêm "mất chữ âm thầm do bộ tách khối"** cạnh "mất header bảng": fence hở, chuỗi chú thích HTML `<!-- PAGE_BREAK -->` làm lệch số trang (2.1(c)8).
7. **4.1 nên có phản mẫu "model đọc bảng ngưỡng số"** (`APP/strategy_selector.py:57-224`): nếu viết được thành ngưỡng thì là code, không phải prompt. Mục 4.1 hiện chỉ nêu mặt tích cực "luật trước, model sau".
8. **5.1: mã thoát PASS/FAIL/INCONCLUSIVE — repo không có; `completed/partial` và composite bỏ-thiếu là đối chứng sống** cho điều "thiếu = INCONCLUSIVE, không phải PASS".
9. **5.2: "chấm lại cùng đầu ra bằng bộ chấm khác" ≠ tái lập.** Danh mục nên tách "đồng thuận bộ chấm" khỏi "tái lập lượt chạy".
10. **5.6: "mock chứng minh giả định chứ không chứng minh hệ"** — ví dụ ACL ở đây; thêm vào cạnh cổng phải đỏ được.
11. **6.4 nên thêm hai lỗ lặp lại ở nhiều repo bên thứ ba:** khoá/mật khẩu mặc định trong mã (`security.py:23`, `database.py:73-106`) và "lùi im lặng sang bộ nhớ trong tiến trình" khi DB vector không nối được (`APP/vector_store.py:40-63`).
12. **Danh mục không nói đến 3.10 GraphRAG dạng regex:** `APP/graph_engine.py:247-374` trích "thực thể" bằng regex (tên công nghệ viết cứng, cụm viết hoa, phần trăm/tiền) và nối cạnh "đồng xuất hiện" (`:353-372`); không có kiểm chứng quan hệ. Đây là phản mẫu đối chứng cho mục "agentic RAG/đồ thị": đẹp trên màn hình, không có số đo.
13. **Danh mục 5.3 chép đúng:** self-preference nên được kiểm; ở repo này chưa có ai kiểm (2.6(c)12).

---

## 6. Chưa đọc / không chắc (kèm cách kiểm)

| điều | trạng thái | cách kiểm |
|---|---|---|
| Fence hở nuốt phần sau (2.1(c)1) | `[ĐỌC]` từ mã; **chưa chạy** (luật 2) | Điều phối chạy `python -I` trong thư mục riêng: `detect_blocks("A.\n\n```\nB\n\n# H\nC")` → mong đợi 1 block |
| Trôi số trang do `<!-- PAGE_BREAK -->` | `[SUY RA]` | dựng 5 trang có dấu; so `page_number` với trang thật |
| ACL: payload gốc vắng → truy vấn rỗng | `[SUY RA]` (suy từ hai tệp + semantic của DB vector) | nạp 1 chunk qua `_process_ingest` bằng DB vector dạng bộ nhớ; `scroll` payload; `search_with_acl` |
| 63 `table_split` giống nhau = va chạm 80 ký tự | `[SUY RA]` | in `len(matches)` cho từng bảng |
| `_rewrite_via_gemini` trả nguyên prompt khi mọi phản hồi rỗng; `logger` không định nghĩa trong `rag_chain.py` | `[ĐỌC]` (grep thấy 0 định nghĩa, 1 chỗ dùng `:102`) ⇒ nhánh lỗi sẽ ném NameError (được `_rewrite_query` bắt) | gọi hàm với client giả luôn lỗi |
| `_THANKS`/`_GOODBYE` dùng `[\w\s\W]*$` nên **nuốt cả câu hỏi thật** bắt đầu bằng "tuyệt…", "ok nhé…", "thôi nhé…" (`bot_intelligence.py:60-75`) | `[ĐỌC]` | chạy `classify("Tuyệt đối cấm điều gì ở Điều 5?")` |
| Hit@4 = 0,25 là do proxy hay do truy hồi thật | **không biết** | L4 |
| Cách sinh bộ QA (tự động hay tay?) và rò rỉ "cùng model sinh câu hỏi/trả lời" (`TECHNICAL_REVIEW:175-177`) | **chưa thấy mã sinh QA** | tìm lệnh sinh QA trong `QA/RUN_4DOCS_EVAL.md` (chưa đọc) |
| Số test, tỉ lệ đỏ nền, độ phủ | `[chưa đo]` — cố ý không chạy | điều phối chạy với `--maxWorkers`/cách tương đương trong môi trường cách ly |
| Tệp chưa đọc trọn: `AdapChunk_TaiLieuKyThuat.md` (592), `DEPLOYMENT_AND_USAGE_GUIDE.md`, `RELATED_WORK_READING_MAP.md`, `BAO_CAO_TEMPLATE_DANH_GIA.md`, `MUC_4_…`, `paper/*`, `tests/*`, `QA/*.md` | không thuộc phạm vi | — |
| Điều tôi nói về EAIS (`evals/runner.go`, `g7.go:322`, `semantic.go:52,99`, `BindClaims`) lấy từ danh mục, **không tự `git grep`** lại | số/tệp:dòng là của danh mục | `git grep` ở commit `f24c0e9` |
| Bí mật | có ở `enterprise/security.py:23`, `enterprise/database.py:73-106` — **không chép giá trị**; không mở `.env*` | — |

---

## Phụ lục — lệnh tôi đã chạy cho các số `[ĐO]`

- Tổng dòng + số tệp: `while read f; do wc -l < $f; done < C2.files | paste -sd+ | bc` → 25373; `wc -l < C2.files` → 75.
- Tệp trùng sha1 giữa hai repo: so `sha1sum` từng cặp → đúng 9 tệp (liệt kê ở mục 1).
- Bootstrap/CI/kiểm định: `grep -rniE "bootstrap|confidence.interval|wilcoxon|mcnemar|p-value|…" --include=*.py scripts adapchunk app.py` → không khớp tệp mã nào.
- `compute_retrieval_metrics(` callers → 0; `relevant_chunk_ids` → 2 tệp .md.
- `Narrator|narrat` trong `scripts/` → chỉ nhãn chuỗi/đếm; `run_boundary_real*` → không tồn tại.
- Số bảng điểm: `cat` hai CSV (`rescored_12docs_answer_scoreboard.csv`, `retrieval_12docs_6cat_scoreboard.csv`, `deepeval_12docs_scoreboard.csv`) và `python3` đọc `rescored_12docs_answer_summary.json` + `scripts/eval_manifest_data_evaluate.json` + `scripts/ragas_eval_dataset.json` (đếm tài liệu/câu, so id, so composite baseline với biến thể-oracle).
