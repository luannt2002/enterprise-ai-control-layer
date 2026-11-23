# C-1 (AdapChunk): rút hết giá trị trước khi xoá code (23/11/2026)

> **Nguồn:** `~/application/opensource/C-1`, clone của `github.com/thanhhuy1111/C-1`. Remote nay trả 404. Thùng rác còn **hai** bản, cùng HEAD `95afe36`: `Trash/files/C-1.2` (bản này, xoá 23/11) và `Trash/files/C-1` (lấy từ `ragbot/_external_refs/C-1`, xoá 19/11). Dọn Thùng rác là mất cả hai. Ngoài Thùng rác còn bản thứ ba ở `ragbot/_external_refs/C-1` (server 130 và bản chép audit), nhưng bản này không có `.git` và thiếu 68 mục PDF (§ "Liên quan ragbot").
> - HEAD `main` = `95afe362c428` (04/05/2026); 31 commit trên `main`, 47 commit trên mọi nhánh.
> - Tác giả: Phan Thanh Huy / Thanh Huy / ThanhhuyIT; có 8 commit ký tên "Claude".
> - **Không có commit nào của chủ máy.** Cây làm việc sạch, 0 stash, 0 tệp bị ignore.
> - **Không có tệp LICENSE**, nên mặc định không được chép code. Chỉ lấy ý tưởng.
>
> **Là gì:** đề tài "Chuyên đề 1 / luận văn thạc sĩ" về *chunking thích ứng cho RAG tiếng Việt*: OCR → tách block → LLM chọn chiến lược chunking → luật kiểm chéo → chunk → narrate → Qdrant → hybrid retrieval → trả lời có trích dẫn. Kèm bộ đánh giá RAGAS/DeepEval trên 12 tài liệu tiếng Việt.
>
> **Đọc ngày 23/11:**
> - toàn bộ `adapchunk/` (4.366 dòng), `app.py`;
> - 6 tài liệu `docs/specs/`, 6 báo cáo `bao_cao/`;
> - các bảng điểm `QA/`;
> - nhánh chưa gộp `origin/codex/21-03` (bản thảo luận văn).
>
> Mọi số trong tệp này hoặc chép từ báo cáo của repo (ghi "báo cáo ghi"), hoặc do tôi tự đo lại (ghi "đo 23/11", kèm lệnh ở §11).

## 0. Kết luận một đoạn

**Giá trị thật của C-1 nằm ở bài học đánh giá**, không ở bộ chọn chiến lược:
- Trên chính dữ liệu của C-1, **cắt cố định 512 từ thắng mọi chiến lược "thông minh"**: RAGAS composite 0,829 so với 0,756 của chiến lược tốt nhì; DeepEval 0,844 so với 0,832; Hit@4 0,25 so với 0,217.
- Nhưng **phép so sánh đó lệch**. Đo 23/11: với cùng top-4, cắt cố định đưa trung bình **1.956 từ ngữ cảnh** mỗi câu hỏi, so với 572 từ của HDT và 547 từ của HYBRID.
- Cấu hình chính `adapchunk_full` (LLM chọn + kiểm chéo) **chưa từng có mặt trong bảng điểm 12 tài liệu**.
- Con số "chọn đúng chiến lược 86%" (bộ `data_evaluate`, 29 tài liệu tiếng Việt) được tính lại sau khi sửa nhãn, không gọi lại selector. Một bộ **khác**, 40 tài liệu phần lớn tiếng Anh với nhãn gốc, chỉ đúng 50%. Hai bộ khác nhau nên không nói được "bỏ phần sửa nhãn thì còn 50%"; điều chắc chắn chỉ là con số 86% không đáng tin.
- Kết luận này khớp với ghi chú `rag-va-llm-quyet-dinh-ky-thuat.md` §3 ("chưa nơi nào chứng minh cắt thích ứng thắng cắt cố định").

**Đáng mang theo** (đã chép đủ chi tiết vào §2–§8):
- lược đồ metadata 28 trường cho chunk;
- prompt trả lời tiếng Việt có luật trích dẫn và luật Điều/Khoản;
- thuật toán hybrid vector + BM25 + thưởng khớp mã định danh;
- quy tắc "khối nguyên" (bảng/công thức/ảnh không bị cắt, mang theo 2 câu trước và sau);
- bảng phân loại lỗi RAG 8 mã, bảng trả lời khách theo bằng chứng;
- danh sách bẫy đánh giá (§9).

## 1. Luồng tổng thể

```mermaid
flowchart LR
  PDF[PDF] -->|Mistral OCR, cache SHA256| MD[Markdown + chú thích ảnh/bảng]
  MD --> BD[L2 Block Detector<br/>HEADING/TEXT/TABLE/FORMULA/IMAGE]
  BD --> FE[L3 Feature Extractor<br/>DocumentProfile, tất định]
  FE --> SEL[L4 LLM Selector<br/>Gemini, JSON]
  BD -. danh sách block rút gọn .-> SEL
  SEL -->|lỗi/hết retry| FB[HYBRID, confidence 0]
  SEL --> CC[L5 Cross-check<br/>10 luật, luật đầu tiên trúng thắng]
  FB --> CC
  CC --> CH[L6 Chunker<br/>HDT/SEMANTIC/PROPOSITION/HYBRID/FIXED]
  CH --> MU[enrich metadata<br/>document_id, run_id, version]
  MU --> NA[L7 Narrator<br/>tóm tắt 1–2 câu]
  NA --> QD[(Qdrant<br/>vector 3072 + payload 28 trường)]
  QD --> RT[Retriever<br/>vector ×4 + BM25 ×6 → trộn → rerank → ngưỡng]
  RT --> AG[Answer Generator<br/>Gemini, trích dẫn Nguồn N]
```

Hai lối chạy, **khác nhau ở hai điểm** (đo bằng cách đọc code):
- `AdapChunkPipeline.run()` (`adapchunk/pipeline.py`, các script đánh giá dùng): gửi **cả danh sách block** cho LLM chọn; **có** chạy narrator.
- `app.py` (giao diện Streamlit "AdapChunk Studio"):
  - gọi `select_strategy(profile, config.llm)` **không kèm block**, tức LLM chỉ thấy số liệu thống kê;
  - **không** chạy narrator;
  - mỗi lần tải lên tạo một collection mới `rag_<thời gian>_<md5 8 ký tự>`;
  - "Fast mode": đặt ngưỡng PROPOSITION của HYBRID = 10.000 từ (nghĩa là tắt PROPOSITION) và tắt rerank;
  - top-k mặc định 8, ngưỡng điểm 0,35.

## 2. Từng tầng: thuật toán và tham số

### L1 OCR (`ocr_client.py`)
- Gọi Mistral `mistral-ocr-latest` với `bbox_annotation_format` và `document_annotation_format` (lược đồ pydantic `Image`, `Document`). Trả về Markdown cùng danh sách chú thích `{image_type: image|table|graph, description, bounding_box, page_number}`.
- Có cache theo SHA256 của tệp, đặt trong `.ocr_cache/`. Timeout 60 s, thử lại 2 lần.
- Giới hạn đã gặp (báo cáo ghi): một PDF y tế 176.354 token vượt ngữ cảnh 131.072 của bộ parse, không chạy được.

### L2 Block Detector (`block_detector.py`, quét 2 lượt bằng regex)

| Loại | Nhận diện | Nguyên khối (atomic)? |
|---|---|---|
| HEADING | `^(#{1,6})\s+(.+)$`; cấp **bị chặn ở H3** | không |
| TABLE | các dòng liên tiếp bắt đầu bằng `\|` (gom tham lam) | có |
| FORMULA | khối `$$…$$`, tối đa 30 dòng; không thấy `$$` đóng thì coi là TEXT để khỏi nuốt tài liệu | có |
| IMAGE | `^!\[.*?\]\(.*?\)`; chú thích OCR gắn vào ảnh **theo thứ tự xuất hiện** | có |
| TEXT | phần còn lại, cắt ở dòng trống hoặc ở block loại khác | không |

- Lượt 2: mỗi block nguyên khối nhận `context_before` (2 câu cuối của TEXT liền trước) và `context_after` (2 câu đầu của TEXT liền sau). Tách câu bằng `(?<=[.!?])\s+`.
- Số trang lấy từ khoảng dòng của từng trang (các trang nối bằng `\n\n`).
- **Mất dữ liệu ngầm:** nội dung trong khối mã ```` ``` ```` bị **bỏ hẳn**, không thành block nào.

### L3 Feature Extractor (`feature_extractor.py`, không dùng LLM, tất định)

Các trường của `DocumentProfile`:
- Cấu trúc tiêu đề:
  - `heading_counts{H1,H2,H3}`;
  - `has_toc`: có cụm "mục lục", "table of contents" hoặc "nội dung";
  - `heading_ratio`: số heading / tổng block;
  - `max_heading_depth`;
  - `rule_like_heading_ratio`: tỉ lệ heading bắt đầu bằng "điều", "khoản", "mục", "article", "clause", "section".
- Bảng, công thức, ảnh:
  - `table_count`, `table_avg_rows`;
  - `formula_count`, `image_count`;
  - `mixed_content_score = (TABLE+FORMULA+IMAGE)/tổng block`;
  - `table_ratio`, `formula_ratio`.
- Văn bản:
  - `avg_text_block_length` (chỉ tính TEXT) và `text_block_length_std`;
  - `list_count` và `list_ratio`: block TEXT được coi là danh sách khi có từ 2 dòng gạch đầu dòng hoặc đánh số trở lên, hoặc khi các dòng như vậy chiếm ≥50%.
- Khác:
  - `detected_language`: `langdetect` trên 10 block TEXT đầu tiên;
  - `total_blocks`, `total_words`.

### L4 LLM Strategy Selector (`strategy_selector.py`)
- **Mô hình:** `gemini-3.1-flash-lite-preview` qua SDK google-genai, `thinking_level=MEDIUM`, temperature 0,1, tối đa 4.096 token ra. Mô hình không phải Gemini thì gọi API kiểu OpenAI.
- **Đầu vào:** profile (JSON) + cây block rút gọn:
  - `[H2] tên`, thụt lề theo cấp;
  - `[TEXT] (n từ) 100 ký tự đầu`;
  - `[TABLE] (r hàng × c cột) hàng tiêu đề`;
  - `[FORMULA] LaTeX`;
  - `[IMAGE] mô tả OCR`.
- **Lấy mẫu khi tài liệu có trên 150 block:** giữ **mọi heading**, rải đều các block còn lại cho đủ 150, giữ đúng thứ tự gốc. Bản cũ lấy 100 block đầu và 50 block cuối, bỏ mất 70% phần giữa.
- **Prompt hiện tại ("5 lực hấp dẫn") xét theo thứ tự ưu tiên:**
  1. Báo cáo tài chính, thống kê → HYBRID.
  2. Tiêu chuẩn kỹ thuật, luật phân cấp sâu → HDT.
  3. Học thuật, y tế, sách → SEMANTIC (bỏ qua số bảng hay heading).
  4. Hồ sơ, tóm tắt sự kiện dày → PROPOSITION.
  5. Văn bản hành chính, danh mục, hướng dẫn rời rạc → FIXED.
- **Đầu ra:** JSON `{strategy, confidence, detected_type, reasoning theo khuôn "DNA [X]… lực [Z] thắng [W]", risk_factors}`.
- **Khi lỗi:**
  - chiến lược lạ → HYBRID;
  - confidence không phải số → 0,3; ép vào khoảng [0, 1];
  - lỗi 401/403 → không thử lại;
  - lỗi 429 → chờ theo `Retry-After` hoặc lùi luỹ thừa từ 8 s, tối đa 60 s;
  - hết số lần thử → HYBRID với confidence 0.
- **Mâu thuẫn:** prompt hiện tại trái với nhãn đáp án trong repo. Nhãn xếp giáo trình là HDT và văn bản luật là PROPOSITION, còn prompt xếp sách là SEMANTIC và luật là HDT. Kết quả chọn chiến lược trong báo cáo lại chạy bằng prompt cũ hơn (§7.1).

### L5 Cross-check (`cross_checker.py`): 10 luật, luật đầu tiên trúng thắng

| # | Điều kiện | Kết quả |
|---|---|---|
| 1 | `mixed_content_score >0,4`, kèm `rule_like ≥0,4` và `avg_text <120` | PROPOSITION |
| 1b | `mixed_content_score >0,4` (các ca còn lại) | HYBRID |
| 2 | `rule_like ≥0,4` và `avg_text <120` | PROPOSITION |
| 3 | chọn HDT mà tổng heading <5 | SEMANTIC nếu `avg_text ≥80`, không thì HYBRID |
| 4 | chọn HDT, có ≥5 heading nhưng không có mục lục, `heading_ratio <0,08` và độ sâu <2 | SEMANTIC nếu `mixed ≤0,25`, không thì HYBRID |
| 5 | chọn HDT, `mixed >0,25`, kèm `table_ratio >0,10` hoặc `formula >0,05` hoặc `list >0,15` | HYBRID |
| 6 | chọn SEMANTIC mà `avg_text <50` | PROPOSITION |
| 7 | chọn SEMANTIC mà `list >0,30` hoặc `table >0,20` hoặc `formula >0,10` | HYBRID |
| 8 | chọn PROPOSITION, `avg_text >300` **và** heading >20, `rule_like <0,3` | HDT nếu có mục lục hoặc độ sâu ≥2, không thì HYBRID |
| 9 | chọn HYBRID trên văn xuôi sạch: mixed <0,2, heading_ratio <0,05, avg_text ≥100, heading <5, list <0,2, table <0,1 | SEMANTIC |
| 10 | confidence <0,5 (đặt **cuối** có chủ ý) | HYBRID |

Mỗi lần đổi đều ghi `was_overridden`, `override_reason`, `original_strategy`.

Tài liệu thiết kế ghi ngưỡng khác (confidence <0,6; luật 4 dùng `or`). Bài phản biện ngày 15/03 đã chỉ ra `or` sai với văn bản luật nhiều Điều ngắn, nên code đã sửa sang `and`.

### L6 Chunker (`adapchunk/chunking/`)

Tham số chung (`ChunkingConfig`): `max_chunk_tokens=1000`, thực ra đếm **từ**; `overlap_tokens=50`; `min_chunk_size=100`; `percentile_threshold=25`; `hybrid_proposition_threshold=300`.

- **Khối nguyên (mọi chiến lược):** mỗi TABLE, FORMULA hoặc IMAGE thành **một chunk riêng** = `context_before` + nội dung + `context_after`; lưu `original_content` = khối gốc. Tài liệu thiết kế nói "gắn vào chunk gần nhất", nhưng code tách riêng.
- **HDT:**
  - dựng ngăn xếp heading, mỗi đoạn nội dung giữa hai heading là một section;
  - `structural_path = "H1 > H2 > H3"`. **Chữ heading không nằm trong chunk text**, chỉ có trong path;
  - section >1000 từ thì cắt theo câu, gối đầu ≤50 từ.
- **SEMANTIC:**
  - gộp mọi câu TEXT rồi embed từng câu; tên model có chữ "gemini" thì đổi sang `all-MiniLM-L6-v2`;
  - cắt ở chỗ cosine giữa hai câu liền nhau nhỏ hơn **phân vị 25**;
  - chunk <100 từ thì gộp vào chunk trước; chunk >1000 từ thì cắt cưỡng bức.
  - **Khi thiếu `sentence-transformers`, dùng embedder "giả"** `[số từ, số ký tự, tổng mã ký tự mod 1000]`, gần như cắt ngẫu nhiên.
- **PROPOSITION:**
  - gửi mỗi lượt 10 block cho `mistral-small-latest`, prompt: *"Break the following text into a list of self-contained propositions… Return ONLY a JSON object mapping each block index…"*;
  - gom mệnh đề lại thành chunk;
  - không có khoá API hoặc parse lỗi thì **lặng lẽ quay về tách câu**.
- **HYBRID:**
  - cắt section ở H1 hoặc H2;
  - mỗi section: TEXT >300 từ → PROPOSITION; ≥2 heading → HDT; còn lại → SEMANTIC.
- **FIXED:** cửa sổ câu ≤1000 từ, gối đầu 50 từ; khối nguyên giữ đúng thứ tự.
- **`baseline_fixed`** trong bộ đánh giá (khác FIXED): cửa sổ **512 từ** cắt thẳng trên Markdown thô, không tách câu, không để khối nguyên riêng, không có path.

### L7 Narrator và lưu trữ
- **Narrator** (`narrator.py`):
  - `mistral-small-latest` viết **tóm tắt 1–2 câu cho mọi chunk** (mỗi lượt 20 chunk), cùng ngôn ngữ với chunk;
  - lỗi thì lấy 2 câu đầu;
  - tài liệu thiết kế mô tả "diễn giải công thức/bảng thành câu", nhưng code chỉ tóm tắt chung.
- **Chữ đem đi embed** (`QdrantStore._build_embedding_text`) = `structural_path + "\n" + (narrative or text)`.
  - Có narrative thì vector được tạo **từ bản tóm tắt chứ không từ toàn văn**.
  - Đây là một ứng viên cho gốc của ca "chunk có chứa *Gemini 2.5 Flash* mà trả lời không thấy" (§4). CHƯA ĐO, vì phải gọi embedding Gemini (bên thứ ba, cần khoá). Cách kiểm: lấy chunk đó, embed hai biến thể (narrative và toàn văn) bằng cùng model, rồi so cosine với câu hỏi; nếu toàn văn xếp cao hơn hẳn thì đúng là gốc. Ứng viên thứ hai thì đã đo được: thưởng khớp mã cho chunk chứa "2.5" ở **văn bản khác** cũng 1,00, bằng chunk đúng (xem mục hybrid bên dưới), nên kênh lexical không kéo được chunk đúng lên.
- **Embedding:** `gemini-embedding-2-preview`, 3.072 chiều, lô 12, cắt ở 12.000 ký tự. Lớp `QdrantStore` mặc định nạp `SentenceTransformer(tên model Gemini)`, chỉ chạy được khi được tiêm embedder Gemini như `app.py` làm.
- **Qdrant:**
  - cosine; id điểm = 63 bit của blake2b(chunk.id); upsert mỗi lô 8;
  - payload lưu cả `metadata` lồng nhau lẫn các trường chính ở mức đầu;
  - **gặp collection lệch số chiều thì xoá và tạo lại.** Mất dữ liệu nếu lỡ trỏ nhầm collection.

## 3. Lược đồ metadata 28 trường (đáng dùng lại)

| Nhóm | Trường |
|---|---|
| Chiến lược | `strategy_used`, `document_type`, `confidence_score`, `override_reason` |
| Cấu trúc | `structural_path`, `section_title`, `heading_level`, `block_types`, `block_count`, `is_atomic`, `content_format` (`plain_text`, `markdown_table`, `latex_formula`, `image_ocr`, `heading_only`, `mixed`), `line_start`, `line_end` |
| Nội dung | `chunk_id`, `text`, `narrative`, `original_content` (bảng hoặc LaTeX gốc, để LLM đọc số chính xác) |
| Nguồn | `document_id` (ổn định, kèm vân tay), `source_file`, `source_type`, `language`, `page_number` |
| OCR | `ocr_provider`, `image_type`, `description`, `bounding_box` |
| Truy vết | `ingest_run_id`, `chunker_version` (= `adapchunk-metadata-v2`) |

Ý chính: mỗi chunk truy ngược được về tài liệu, trang, dòng, loại khối, chiến lược, và cho biết selector có bị luật đổi không.

## 4. Hybrid retrieval (`retriever.py`, thêm ngày 04/05/2026)

- **Ca gốc:** chunk chứa "Gemini 2.5 Flash" đã có trong Qdrant, nhưng tìm bằng vector chỉ đưa lên chunk nói chung chung.
- **Thuật toán:**
  1. Lấy `top_k × 4` ứng viên vector (có lọc metadata `strategy`, `block_types`, `path_contains`).
  2. **Chỉ mục từ vựng dựng tại chỗ:** quét (`scroll`) toàn collection theo lô 128. Văn bản chỉ mục = `text + original_content + structural_path + section_title + document_type + source_file + narrative + description`. Tách token bằng `\b[\w]+(?:[.\-_/][\w]+)*\b` rồi hạ chữ thường. Cache theo tên collection, **không bao giờ làm mới**. Đọc code 23/11: `_lexical_cache` khai ở `retriever.py:43`, ghi ở `:263`, đọc ở `:222`, và không chỗ nào xoá. `app.py` tránh được lỗi này vì mỗi lần tải tệp lên lại dựng một Retriever mới (`app.py:848`). Nhưng dùng như thư viện với một Retriever sống lâu, ví dụ một server, thì tài liệu upsert sau lần truy vấn đầu sẽ vô hình với kênh lexical.
  3. Chấm BM25 (`k1=1,5`, `b=0,75`, `idf=ln(1+(N−df+0,5)/(df+0,5))`), lấy `top_k × 6`.
  4. Trộn: `điểm = wv·vector + wl·(bm25/bm25_max) + 0,12·thưởng`, trong đó `wv=0,65`, `wl=0,35`. Nếu câu hỏi có cụm dạng "chữ + số" (regex `[a-zA-Z]+\s+[0-9][\w.\-]*…`, ví dụ "Gemini 2.5 Flash") thì đổi thành `wv ≤0,45`, `wl ≥0,55`, rồi chuẩn hoá cho tổng bằng 1.
     - **Đo 23/11.** Tôi chạy thật `_extract_entity_phrases` và `_exact_entity_bonus` của `retriever.py`, có giả lập phần import qdrant. Script: `notes/du-lieu/nghien-cuu-20261123/thu_regex_c1.py` và `thu_bonus_c1.py`; chạy bằng `python3 -I -B <script> <retriever.py>`.
       - Regex cụm (`:16-19`, có `\b`) **không khớp** "Điều 5", "Khoản 2 Điều 5", "Nghị định 15/2020", "Thông tư 09/2020". Lý do: `\b` của Python hiểu Unicode, còn từ có dấu không khớp `[a-zA-Z]+`. Vì vậy với số hiệu văn bản có dấu, hệ **không đổi trọng số** sang lexical.
       - Thưởng **không phân biệt** chunk đúng với chunk sai. Ở cả 4 câu thử, chunk đúng được 1,00; chunk của văn bản khác chỉ trùng chữ số cũng được 1,00; chunk đối chứng không trùng số được 0,00. Có hai lý do. Thứ nhất, token "giống mã" (`5`, `09/2020`, `2.5`) được so bằng chuỗi con (`token in haystack`, `:306`), nên "Điều 5" khớp mọi chunk có chữ số 5, còn "Thông tư 09/2020" khớp cả "Nghị định 09/2020". Thứ hai, regex cụm nuốt luôn các từ đứng sau thực thể (ra "gemini 2.5 flash giá bao nhiêu"), nên nhánh thưởng nguyên cụm hầu như không khớp.
       - Bài học khi làm lại: so khớp định danh **đủ cặp loại văn bản + số hiệu**, có ranh giới token, sau khi chuẩn hoá dấu. Không so chữ số bằng chuỗi con.
     - **thưởng** = tỉ lệ token "giống mã" có mặt trong chunk (token chứa số, dấu chấm hoặc gạch ngang), cộng thêm 0,5 nếu cả cụm khớp liền; khớp nguyên cụm thực thể thì thưởng = 1; tối đa 1.
  5. Rerank bằng `BAAI/bge-reranker-v2-m3` (FlagEmbedding) nếu đã cài, rồi lọc `điểm ≥ ngưỡng` (mặc định 0,5, app dùng 0,35) và cắt lấy top_k (mặc định 3). Đọc code 23/11: `_rerank` gọi `compute_score(pairs)` mà không có `normalize=True` (`retriever.py:134`), rồi ghi đè điểm hybrid bằng điểm đó (`:141`); bộ lọc ngưỡng chạy sau rerank (`:95`). Model card ghi điểm không chuẩn hoá là logit không bị chặn, ví dụ −5,65 [trích]. Vì vậy cùng ngưỡng 0,35 mang hai nghĩa:
     - tắt rerank (chế độ nhanh, `app.py:112-114`): ngưỡng áp lên điểm hybrid thang 0–1;
     - bật rerank (mặc định `use_rerank=True`, `config.py:116`): ngưỡng áp lên logit, tương đương sigmoid ≈ 0,59; ngưỡng 0,5 tương đương ≈ 0,62.
     - Lọc mất hết hay để lọt nhiều tuỳ câu hỏi; chưa chạy reranker thật nên CHƯA ĐO. Cách kiểm: cài FlagEmbedding, chạy 20 câu của `data_evaluate` với rerank bật, đếm số câu ra 0 chunk.
- **Bằng chứng (báo cáo ghi):** 2 test (`test_vector_only_can_miss_exact_model_name`, `test_hybrid_retrieval_promotes_exact_model_name_chunk`) qua, 1,60 s. Chưa có benchmark vector-only so với hybrid trên bộ câu hỏi.
- **Biến môi trường:**
  - `RAG_USE_HYBRID_RETRIEVAL=1`;
  - `RAG_HYBRID_VECTOR_WEIGHT=0.65`, `RAG_HYBRID_LEXICAL_WEIGHT=0.35`;
  - `RAG_HYBRID_EXACT_MATCH_BONUS=0.12`;
  - `RAG_HYBRID_VECTOR_LIMIT_FACTOR=4`, `RAG_HYBRID_LEXICAL_LIMIT_FACTOR=6`;
  - `RAG_HYBRID_SCROLL_BATCH_SIZE=128`.
- **Hướng đi tiếp mà tác giả tự ghi:** dùng sparse vector hoặc BM25 có sẵn của Qdrant thay cho chỉ mục dựng tại chỗ.

## 5. Sinh câu trả lời (`answer_generator.py`, `rag_chain.py`)

- **Mô hình:** `gemini-3.1-flash-lite-preview`; trả về dạng stream.
- **Viết lại câu hỏi khi có lịch sử chat:** lấy 3 lượt gần nhất, nhờ LLM viết thành một câu hỏi đầy đủ ngữ cảnh; lỗi thì dùng nguyên câu gốc.
- **Khuôn ngữ cảnh:** `[Nguồn N] (path) [trang X]` + phần text + `[Dữ liệu gốc]` (bảng, công thức hoặc điều khoản nguyên bản).
- **Luật trong prompt (tóm tắt):**
  - Chỉ dùng thông tin trong Nguồn.
  - Không đủ thông tin thì nói đúng câu: "Các đoạn trích từ tài liệu không chứa đủ thông tin…".
  - Các Nguồn mâu thuẫn thì nêu cả hai phía.
  - Có bảng gốc thì đọc số trên bảng gốc, không đọc bản diễn giải. Có công thức thì trích LaTeX dạng `$$…$$`, viết đúng `_`, `^`. Có điều khoản thì trích nguyên văn, vì sai một từ là đổi nghĩa pháp lý.
  - Trả lời thẳng câu hỏi, không mở đầu bằng "Dựa trên tài liệu…".
  - Trích dẫn đúng dạng `[Nguồn N]`. Cấm dạng `[Nguồn 1, mục 3]`; muốn nêu vị trí thì viết ra ngoài ngoặc.
  - Câu hỏi kiểu liệt kê, "yêu cầu là gì": mỗi gạch đầu dòng có ít nhất một trích dẫn, không bỏ sót ý.
  - Câu hỏi pháp lý: giữ đúng cấu trúc Điều → Khoản (số) → Điểm (a, b, c), không gộp các khoản; điều được viện dẫn tách thành mục "Tham chiếu" riêng; ưu tiên Nguồn có path khớp câu hỏi.
  - Trả lời bằng ngôn ngữ của câu hỏi. Câu hỏi mơ hồ thì trả lời theo nghĩa hợp lý nhất, rồi gợi ý khía cạnh khác.
- **App:** chỉ hiện những nguồn thật sự được trích dẫn (`_filter_cited_sources`); có chuẩn hoá Markdown cho công thức.

## 6. Bộ đánh giá: thiết kế đáng dùng lại

- **4 câu hỏi nghiên cứu:**
  - RQ1: chọn chiến lược có đúng không (accuracy, ma trận nhầm lẫn 4×4, tỉ lệ bị luật đổi, đổi đúng/sai);
  - RQ2: chất lượng chunk tự thân (phân bố cỡ, độ phủ, giữ khối nguyên, vi phạm ranh giới);
  - RQ3: chỉ đo truy hồi (Hit@k, MRR@k, NDCG@k, Recall@k);
  - RQ4: đo đầu-cuối (Faithfulness, Context Precision, Context Recall, Answer Relevancy).
- **Biến thể so sánh:**
  - `baseline_fixed` (512 từ);
  - `hdt_only`, `semantic_only`, `proposition_only`, `hybrid_only`;
  - `adapchunk_full` (LLM + luật), `llm_selector_only` (không có luật), `rule_based_adaptive` (chỉ dùng profile);
  - `oracle` (chiến lược do người gán).
- **Loại câu hỏi:** factual, heading (cần ngữ cảnh mục), table, formula, multi_chunk, cross_ref (thêm detail và hard_case ở bộ 4 tài liệu). Mỗi tài liệu 10 câu.
  - Lược đồ: `{id, category, question, reference}`.
  - Bản đầy đủ đề xuất thêm `relevant_chunk_ids` và `relevant_pages`.
  - Ví dụ: *"Luật Xây dựng số 135/2025/QH15 được Quốc hội thông qua ngày nào và có hiệu lực từ ngày nào?"* → *"…thông qua ngày 10/12/2025, hiệu lực từ 01/7/2026."*
- **Thống kê:** bootstrap CI 95% (1.000 mẫu); kiểm cặp có hiệu chỉnh Bonferroni (5 baseline × 4 metric, α = 0,0025); tách kết quả theo loại câu hỏi. Đây là kế hoạch, **chưa từng chạy**.
- **Chính sách giám khảo:**
  - một giám khảo chính (RAGAS) cho cả tập, DeepEval chỉ để đối chiếu xu hướng;
  - ghi rõ model giám khảo, temperature, prompt, phiên bản, ngày chạy;
  - lưu đầu ra thô;
  - metric tự viết phải kèm công thức.
- **Bảng phân loại lỗi 8 mã:**

  | Mã | Dấu hiệu |
  |---|---|
  | `OCR_PARSE` | OCR hay parse hỏng |
  | `CHUNK_BOUNDARY` | bảng, công thức, heading bị cắt |
  | `METADATA_LOSS` | thiếu trang, path, loại khối |
  | `RETRIEVAL_MISS` | chunk đúng không vào top-k |
  | `RANKING_LOW` | có chunk đúng nhưng hạng thấp |
  | `GENERATION_UNGROUNDED` | câu trả lời nói ngoài nguồn |
  | `SYNTHESIS_FAIL` | đủ nguồn nhưng tổng hợp sai |
  | `INSUFFICIENT_SOURCE` | tài liệu không có đáp án |

- **Trả lời khách bằng bằng chứng:**
  - "có trong tài liệu mà không nói" → xem Hit@K; nguồn đúng không vào top-k là lỗi truy hồi hoặc chunking;
  - "đúng mà không có nguồn" → claim không có nguồn thì chấm trượt;
  - "đọc sai bảng" → xem `block_types`, `original_content`, giữ khối nguyên;
  - "câu nhiều bước yếu" → tách nhóm multi-hop, đo Context Recall riêng.
  - Ngưỡng nghiệm thu (Hit@5, Faithfulness, độ đúng trích dẫn, p95 độ trễ) **để trống** cho tới khi có benchmark: không hứa con số chưa đo.
- **Script chính trong `scripts/`:**
  - `evaluate_ragas.py` (1.548 dòng): chạy mọi biến thể, mỗi biến thể một collection riêng;
  - `evaluate_deepeval.py`;
  - `rescore_*` và `repair_deepeval_partial_reports.py`: chấm lại từ snapshot khi hết quota;
  - `run_deepeval_parallel_by_doc.py`: chia tài liệu xoay vòng cho nhiều khoá API;
  - `evaluate_chunk_boundaries.py`, `metrics.py`: metric tự thân và metric truy hồi;
  - `export_strategy_selection_report.py`, `test_until_crosscheck.py`.
  - 14 tệp `tests/test_*.py` và `conftest.py`, tổng 126 hàm test (đếm 23/11). Tôi chưa chạy (CHƯA ĐO). Cách kiểm: tạo venv riêng theo `requirements.txt` của C-1, chạy `python3 -m pytest -q tests/` trong bản ở Thùng rác (`C-1.2`), rồi đối chiếu theo tên test. Mã này của bên ngoài, nên chạy trong venv riêng, không có khoá API thật.

## 7. Kết quả số

### 7.1 Chọn chiến lược (RQ1)

| Bộ | Tài liệu | Accuracy | Theo loại | Luật đổi | Ghi chú |
|---|---:|---:|---|---|---|
| 40 tài liệu (10/loại, chủ yếu tiếng Anh) | 40 | **50,0%** | HDT 80%, SEMANTIC 30%, PROPOSITION 70%, HYBRID 20% | 5 lần: 2 đúng, 2 sai | độ trễ trung bình 1,4 s |
| `data_evaluate` (tiếng Việt: giáo dục, pháp luật, tài chính, y tế) | 29/30 | **86,2%** | HDT 90,9%, PROPOSITION 75%, HYBRID 90%, không có mẫu SEMANTIC | 0 | 23,1 s; confidence 0,90 |

**Đừng tin con số 86,2%:**
- báo cáo tự ghi nhãn `expected_strategy` được cập nhật, còn bảng được "đồng bộ lại từ dự đoán cũ, không gọi lại selector"; JSON có cờ `recomputed_from_existing_predictions: true`;
- lịch sử git chỉ còn **một** phiên bản nhãn (commit `3fc7dfb`, 15/03; nhánh `codex/21-03` chỉ dời tệp sang `draft/scripts_old/`, nội dung không đổi), nên không đối chiếu được nhãn trước khi sửa;
- không có mẫu SEMANTIC nào;
- prompt hiện có trong code mới hơn lần chạy đó và chưa được chấm lại (CHƯA ĐO). Cách kiểm: chạy lại selector với prompt hiện tại trên 29 tài liệu của `data_evaluate`, dùng bộ nhãn khoá **trước** khi chạy, rồi so accuracy theo loại. Phép này gọi LLM của bên thứ ba, nên phải báo trước khi chạy.

Ma trận nhầm lẫn của bộ 40 tài liệu: SEMANTIC bị xếp nhầm sang HDT hoặc PROPOSITION 7/10 lần; HYBRID bị xếp nhầm sang HDT hoặc PROPOSITION 8/10 lần.

### 7.2 Ranh giới chunk (RQ2): 11 tài liệu, báo cáo ghi

Vi phạm = cắt bảng + cắt công thức + mất ngữ cảnh heading + mất hàng/cột:

| Chiến lược | Tổng vi phạm | Cắt bảng | Mất heading | Chunk/tài liệu | Độ dài chunk | Quá ngắn |
|---|---:|---:|---:|---:|---:|---:|
| semantic_only | 389 | 63 | 326 | 69,5 | 202 | 36,5% |
| hdt_only | **77** | 63 | 14 | 71,9 | 197 | 55,0% |
| proposition_only | 183 | 63 | 120 | 50,7 | 276 | 49,6% |
| hybrid_only | 289 | 63 | 226 | 73,1 | 192 | 55,6% |

- HDT thắng 11/11 tài liệu, nhưng đây là thước **nghiêng về HDT**: "mất ngữ cảnh heading" là đúng thứ HDT được thiết kế để giữ.
- Số cắt bảng = 63 ở **cả bốn** chiến lược, tức thước này không phân biệt được chiến lược.
- Lần chạy dùng PROPOSITION ở chế độ tách câu (không có khoá) và SEMANTIC với embedder giả, nên chỉ dùng được để gỡ lỗi.
- Bộ 4 tài liệu "máy lệch người": máy tốt hơn nhãn người ở 3 tài liệu; nhãn người tốt hơn hẳn ở `yt_benh_khong_lay_02` (6 vi phạm so với 71).

### 7.3 Đầu-cuối RAGAS, 12 tài liệu × 10 câu (báo cáo ghi)

| Chiến lược | Faithfulness | Context Precision | Context Recall | Answer Relevancy | **Composite** | Thắng ở số tài liệu |
|---|---:|---:|---:|---:|---:|---:|
| baseline_fixed (512 từ) | 0,940 | 0,781 | 0,882 | 0,715 | **0,829** | 8/12 |
| semantic_only | 0,840 | 0,735 | 0,748 | 0,700 | 0,756 | 4/12 |
| hdt_only | 0,845 | 0,673 | 0,656 | 0,706 | 0,720 | 0 |
| hybrid_only | 0,828 | 0,676 | 0,648 | 0,675 | 0,707 | 0 |
| proposition_only | 0,766 | 0,590 | 0,569 | 0,635 | 0,640 | 0 |

- Context Precision và Context Recall được chấm lại theo đáp án bằng `mistral-small-latest`; Faithfulness và Answer Relevancy **giữ từ báo cáo cũ**.
- Các biến thể được ghép từ **các lần chạy khác nhau**: baseline lấy từ `evaluate_new/baseline_fixed_11docs`, các biến thể còn lại từ `runs_completed_docs`.

### 7.4 DeepEval cùng snapshot (judge `mistral-large-2411`, theo tên thư mục kết quả)

| | baseline | semantic | hdt | hybrid | proposition |
|---|---:|---:|---:|---:|---:|
| Composite | **0,844** | 0,832 | 0,792 | 0,791 | 0,731 |

Thứ hạng giống RAGAS. DeepEval chấm cao hơn RAGAS từ 0,01 đến 0,09.

### 7.5 Chỉ đo truy hồi, Hit@4 (relevance đoán bằng chuỗi con, §9)

| | baseline | semantic | hdt | hybrid | proposition |
|---|---:|---:|---:|---:|---:|
| Hit@4 | 0,250 | 0,217 | 0,200 | 0,173 | 0,155 |
| MRR | 0,197 | 0,189 | 0,168 | 0,145 | 0,110 |

### 7.6 Bộ 4 tài liệu có `adapchunk_full` và `oracle` (nhánh `codex/21-03`, báo cáo ghi)

Context Recall:

| Tài liệu | baseline | adapchunk_full | oracle |
|---|---:|---:|---:|
| pl_gioithieu_luatxd_04 | 0,858 | 0,508 | 0,485 |
| pl_huongdan_dkdn_05 | 0,955 | 0,465 | 0,465 |
| pl_tcvn_7572_4 | 0,983 | 0,917 | 0,667 |
| yt_benh_khong_lay_02 | 0,942 | 0,550 | 0,550 |

Hệ thống chính thua cắt cố định ở cả 4 tài liệu.

### 7.7 Tôi đo lại 23/11: lượng chữ ngữ cảnh đưa vào LLM

Đếm từ của `retrieved_contexts` trong 12 báo cáo theo tài liệu (lệnh ở §11):

| | baseline | semantic | hdt | hybrid | proposition |
|---|---:|---:|---:|---:|---:|
| Số câu hỏi | 120 | 120 | 110 | 110 | 110 |
| Từ ngữ cảnh mỗi câu (trung bình) | **1.956** | 886 | 572 | 547 | 1.139 |

Cùng top-4, nhưng baseline cho LLM đọc nhiều hơn HDT 3,4 lần. **Phần lớn lợi thế của baseline là do được đọc nhiều chữ hơn.** Riêng PROPOSITION đọc nhiều chữ mà vẫn kém nhất, nên chất lượng cắt vẫn có ảnh hưởng: mệnh đề rời rạc làm hỏng việc tổng hợp.

## 8. Rủi ro và lỗi trong code (đọc code 23/11; chưa chạy)

| Mức | Chỗ | Vấn đề |
|---|---|---|
| cao | embedding | Có narrator thì vector tạo từ bản tóm tắt 1–2 câu, nên mất tên riêng và mã số. BM25 mới vá phần triệu chứng |
| cao | `semantic.py` | Embedder giả khi thiếu thư viện, **không báo lỗi**; kết quả SEMANTIC không có giá trị |
| cao | `proposition.py` | Không có khoá thì lặng lẽ quay về tách câu; "PROPOSITION" trong bảng có thể chỉ là tách câu |
| cao | `app.py` | Selector không nhận block, lệch với lối chạy dùng để đánh giá |
| trung bình | `block_detector.py` | Bỏ nội dung khối mã; chặn heading ở H3, nên Điều > Khoản > Điểm (H4, H5) bị dồn lại |
| trung bình | `feature_extractor.py` | `mixed_content_score` chia cho tổng block (tài liệu ít chữ nhiều bảng bị đẩy sang HYBRID); `langdetect` chỉ xét 10 block đầu |
| trung bình | `retriever.py` | Chỉ mục BM25 cache theo collection, không làm mới; ngưỡng 0,5 áp lên logit của reranker |
| trung bình | `vector_store.py` | Collection lệch số chiều thì **xoá và tạo lại** |
| thấp | tách câu | Regex `(?<=[.!?])\s+` sai với "TP.HCM", "v.v."; nên dùng `underthesea` cho tiếng Việt |
| thấp | `metrics.py` | NDCG lấy IDCG từ chính danh sách đã truy hồi, không từ số chunk liên quan thật, nên NDCG bị thổi lên |

## 9. Bài học đánh giá: mang sang ragbot và EAIS

1. **So sánh chunking phải cùng ngân sách token ngữ cảnh**, không cùng top-k. Báo cáo kèm "số từ ngữ cảnh mỗi câu" cho từng biến thể (§7.7).
2. **Đo truy hồi bằng nhãn chunk thật** (`relevant_chunk_ids`/trang), không bằng chuỗi con. C-1 coi chunk là liên quan khi nó chứa một đoạn chung ≥50 ký tự với đáp án viết tay. Đáp án viết lại câu chữ thì hiếm khi trùng 50 ký tự liền, nên Hit@4 chỉ còn 0,1–0,3, và chunk to được lợi.
3. **Chốt nhãn trước khi chạy dự đoán**, và lưu nhãn trong git. Sửa nhãn sau khi thấy dự đoán thì con số accuracy mất giá trị (86% trên bộ đã sửa nhãn; một bộ khác giữ nhãn gốc chỉ được 50%).
4. **Không để fallback lặng lẽ:** thiếu thư viện hay thiếu khoá phải làm lượt chạy hỏng, hoặc ít nhất ghi `degraded=true` vào báo cáo.
5. **Không ghép điểm từ nhiều lượt chạy** với giám khảo hay metric khác nhau. Mỗi bảng một lượt chạy, một giám khảo.
6. **Thước tự thân phải trung lập với giả thuyết.** "Mất ngữ cảnh heading" mặc nhiên ưu ái HDT. Thước cho cùng một số ở mọi biến thể (cắt bảng = 63) là thước hỏng.
7. **Luôn có nhánh nền đơn giản nhất chạy trên cùng đầu vào.** Ở C-1, nhánh nền đã thắng, nhưng bản thảo luận văn (`ABLATION_STUDY_BASELINE_LLM_RULE.md`, nhánh `codex/21-03`) vẫn viết "baseline yếu thảm hại ở Faithfulness: 58,4% trên amt_translation", trong khi chính bảng của repo ghi 0,90–0,92. **Viết kết luận từ số đo, không từ luận điểm muốn bảo vệ.**
8. **Đặt cấu hình chính (`adapchunk_full`) vào bảng chính.** Một hệ thống chưa từng xuất hiện trong bảng điểm chính là chưa được đánh giá.
9. **Hướng đáng thử, chưa ai đo:** lấy cấu hình nền (cửa sổ cố định) rồi chỉ thêm 3 ý của AdapChunk: giữ bảng/công thức nguyên khối kèm 2 câu ngữ cảnh, tiền tố `structural_path` vào chữ đem đi embed, và hybrid BM25 cho mã định danh. Đo bằng nhãn chunk thật, cùng ngân sách token.

## 10. Những gì mất khi xoá C-1 (đã cân nhắc)

- **Code** (Python 16.111 dòng): không có LICENSE nên đằng nào cũng không chép được. Thuật toán, tham số và prompt chính đã nằm trong tệp này.
- **Liên quan ragbot:** `STATE_SNAPSHOT.md` dòng 412 của ragbot ghi "AdapChunk(MIT…)", **không khớp** với việc C-1 không có tệp LICENSE (đo 23/11). Đo 23/11 trên ragbot bản mới nhất từ server 130 (`audit-ai-flow-enterprise/ragbot`) bằng `phu.py`, so theo blob id:
  - `src/` và `tests/`: **0/28** tệp `adapchunk` trùng nguyên văn. Đối chứng: C-1 so với chính nó ra 28/28.
  - Ragbot có một bản C-1 ở `ragbot/_external_refs/C-1`. Bản này **không** đầy đủ: không có `.git` (mất 47 commit và nhánh `codex/21-03`) và thiếu 68 mục PDF so với bản clone. Các tệp còn lại trùng nội dung, 0 tệp khác [đo 23/11 bằng `diff -rq -x .git`]. Bản này không có LICENSE và bị `.gitignore` của ragbot (dòng 114), nên không vào git của ragbot.
  - 48 tệp trong `src/ragbot` nhắc AdapChunk như **thiết kế tham chiếu** (Layer 2/3/6/7, "Narrate-then-Embed", "AdapChunk reorg plan"). Tức ragbot lấy ý tưởng rồi viết lại, không chép tệp.
  - Còn một việc cần làm: sửa câu "AdapChunk(MIT…)" trong `STATE_SNAPSHOT.md` cho khỏi gây hiểu lầm về giấy phép. Ragbot đã có ánh xạ 7 tầng riêng ở dòng 304–316.
- **Tài liệu đầu vào** (PDF công khai, tải lại được theo tên):
  - `data_evaluate/` 32M, 30 tệp: giáo trình PPNCKH, quản trị học, văn hoá Việt Nam, y học cổ truyền, giáo dục chính trị; TT 24/2024/TT-BTC, TT 26/2025/TT-BTP, giới thiệu Luật Xây dựng, dự thảo Luật GTGT, TCVN 7572-4:2006, hướng dẫn đăng ký doanh nghiệp; báo cáo thường niên VietCredit 2024, QUI 2025, thu chi NSNN 2024, quản trị DZM 2025; hướng dẫn chẩn đoán THA, bệnh không lây nhiễm, tai mũi họng;
  - `data/sample_docs_strategy/` (CDC, IRS, NASA, Fed);
  - `data/Medical_documents/` (PJI, chỉnh hình; chỉ còn trong lịch sử git);
  - `sách_finance/` 88M (sách "Kết nối tập 1", mẫu hợp đồng, chương trình ICCIES 2026, báo cáo DZM).
- **Paper tham khảo** (`paper/`, tải lại từ arXiv hoặc ACL):

  | Nhóm | Paper |
  |---|---|
  | Chunking | Document Segmentation Matters for RAG (Findings ACL 2025) · HDT: Hierarchical Document Transformer (2407.08330) · Late Chunking (2409.04701) · PropRAG (2504.18070) · Reconstructing Context: Evaluating Advanced Chunking (2504.19754) · Rethinking Chunk Size for Long-Document Retrieval (2505.21700) · Vision-Guided Chunking (2506.16035) · Domain-Aware Semantic Segmentation for RAG (2512.00367) · Systematic Investigation of Document Chunking Strategies and Embedding Sensitivity (2603.06976) |
  | Layout | LayoutLM (1912.13318) · DocLLM (ACL 2024) · SelfDoc (CVPR 2021) |
  | Agent | LLM-based Agents survey (2309.07864) · Build the web for agents (2506.10953, 2511.11287) |

  Danh sách đọc thêm trong repo: Lewis 2020 RAG (2005.11401), RAGAS (2309.15217), RAG survey Gao (2312.10997), Gupta (2410.12837), ARES (2311.09476), Self-RAG (2310.11511), CRAG (2401.15884), FLARE (2305.06983), Taiwo & Yusoff 2026 chunking cho tài liệu dầu khí (2603.24556), tài liệu hybrid search và sparse vector của Qdrant.
- **Nhánh chưa gộp `origin/codex/21-03`** (15 commit): bản thảo luận văn (đề cương, kiến trúc, ablation, "bảng điểm chính thức chương 4", so sánh selector v3.1, mẫu DOCX của trường), 51 báo cáo lưu trữ, 33 + 39 tệp nháp QA và báo cáo cũ. Giá trị đã rút ở §7.6 và §9 ý 7; phần còn lại là bản nháp cũ hơn `main`.
- **Báo cáo thô theo từng câu hỏi** (`QA/rescored_12docs_answer/`, 12M): đã rút bảng tổng hợp ở §7.3–§7.7.

## 11. Cách đo (tự chạy lại được khi còn bản trong Thùng rác)

```bash
cd ~/.local/share/Trash/files/C-1.2   # thư mục cũ ~/application/opensource/C-1 đã vào Thùng rác ngày 23/11
git log --all --format=%an | sort | uniq -c                      # 0 commit của chủ máy
git status --porcelain --ignored | wc -l                         # 0
ls | grep -ic licen                                              # 0 → không có LICENSE
jq '.recomputed_from_existing_predictions' bao_cao/ket_qua_json/strategy_selection_report_data_evaluate.json   # true
cd QA/rescored_12docs_answer/reports && for v in baseline_fixed semantic_only hdt_only hybrid_only proposition_only; do
  jq -r --arg v $v '.variants[$v].per_question[]? | (.retrieved_contexts // []) | map(split(" ")|length) | add // 0' */report_*.json |
  awk -v v=$v '{s+=$1;n++} END {printf "%s %d câu, %.0f từ/câu\n", v, n, s/n}'; done              # §7.7
```

Khôi phục bản gốc: xoá ngày 23/11 vào Thùng rác (sổ `~/backup-doi-may-20261118/da-xoa-20261119.txt`, mục 16). Remote đã 404. Dọn Thùng rác rồi thì chỉ còn bản thiếu lịch sử git và thiếu PDF ở `ragbot/_external_refs/C-1`, có trên server 130 và trong bản chép audit trên máy này. Bản chép audit cũng sẽ bị xoá sau L5.
