# C1 — `answer` (hệ RAG chính chủ) + `adaptive-chunking` (bên thứ ba), đọc 100 % mã không-test

> Ngày 05/11/2026. Chỉ đọc, không chạy mã. Mã đọc bằng tool Read, từng tệp tới dòng cuối.
> Gốc: `/home/luannt/application/opensource/` (`answer/`, `adaptive-chunking/`).
> Đối chiếu EAIS: `opensource/eais-wt/w-prov` (HEAD `f24c0e9`, working tree có thay đổi chưa commit; các tệp:dòng EAIS dưới đây do tôi `grep` trên working tree, có chỗ lệch với danh mục, xem mục 5).
> Nhãn: `[ĐỌC]` = thấy trong mã (có tệp:dòng). `[SUY RA]` = lập luận từ mã, chưa kiểm bằng lệnh. "(số của chủ repo)" = con số nằm trong chú thích/tài liệu của repo, tôi chưa tự chạy.
> Không ghi tên hãng/model/endpoint: gọi chung là "nhà cung cấp model", "nhà cung cấp nhúng". Tên tệp có chữ hãng (`jina.go`, `gemini.go`) chỉ là đường dẫn.

---

## 0. Trả lời ngắn cho "vì sao trước đây làm RAG mà chưa thật sự hiểu" (đọc từ chính `answer`)

Công bằng trước: `answer` KHÔNG phải hệ "chưa từng đo". Nó có kỷ luật đo mạnh hơn nhiều dự án: một dòng log kết thúc mỗi request kèm `unaccounted_ms` (`httpapi/api.go:271-300`), đo bằng closure không bằng cặp begin/end (`flow/trace.go:74-79`), test phải đỏ trước (`WORKFLOW.md:86-98`), cổng AST quét bước (`VERIFY_PLAN.md:31-42`), lỗi gắn nhãn "do ai" (`flow/fault.go`, `ingest/.../faults.py`), mã chưa từng chạy thì bị săn ra (`VERIFY_PLAN.md:190-208`, lần chạy đầu của đường retrieval ra 0/14, sửa ba lỗi mới lên 14/14: `:289-298`).

Chỗ hổng nằm ở một tầng khác: **chất lượng truy hồi và độ đúng của câu trả lời chưa có thước**.

| tầng | `answer` làm | lỗ |
|---|---|---|
| ống dẫn (nạp, DB, lỗi, log) | rất kỹ | ít |
| truy hồi: có tìm đúng đoạn không | một probe 2 đoạn đích trên bot 288 chunk (`VERIFY_PLAN.md:350-357`) | **Recall@k chưa đo** (`:60`, `:369-370`); không rerank, không ngưỡng điểm; 20 đoạn luôn vào prompt |
| biết im | giao cho model + câu từ chối của chủ bot (`flow.go:205-207`) | không cổng nào ở phía mã; không đo tỉ lệ từ chối đúng |
| trả lời có bằng chứng | trả `sources` (id, tên, điểm) kèm phản hồi (`flow.go:96-99`) | không trích dẫn, không kiểm số, không ràng mệnh đề; luật HALLU=0 cấm chính app sửa chữ (`WORKFLOW.md:176-193`) |

Ví dụ thật của chính chủ dự án cho hàng cuối: hai lượt cùng binary, cùng 3 chunk, corpus chỉ có `1602000` mà một lượt bot đọc ra "1.600.000đ" (`ingest/migrations/0013_llm_temperature.sql:10-12`). Cách chữa mới đặt `temperature = 0` (`0013:25-27`); "cổng kiểm con số ở tầng ứng dụng" chỉ được nhắc, chưa dựng (`0013:23`).

Một ý quan trọng nữa: ở đường **fulltext** (corpus ≤ 120.000 ký tự) câu trả lời đọc thẳng văn bản thô của tài liệu (`store/store.go:193-220`), nên chất lượng chunk, BM25, vector, RRF **không ảnh hưởng gì** tới câu trả lời. Phần lớn công sức chunker + cổng C1–C7 chỉ bảo vệ đường retrieval và đường lùi. Nên "RAG" mà chủ dự án đã vận hành phần lớn là **nhét-trọn-corpus + prompt cache**, không phải truy hồi. Đó là lý do cảm giác "làm RAG xong mà không thấy vấn đề": vấn đề của RAG chỉ lộ ở nhánh ít chạy nhất.

---

## 1. Bảng phủ

Mọi tệp trong `C1.files` (76 tệp, `wc -l` tổng 18.712 dòng) + `WORKFLOW.md` (441) + `VERIFY_PLAN.md` (425). Tất cả "đọc trọn: có". Tổng đã đọc: 78 tệp, 19.578 dòng.

Đường dẫn tương đối `opensource/`. ID là mục danh mục mà tệp làm mẫu vật.

### answer — Go phục vụ

| tệp | dòng | đọc trọn? | ID |
|---|---|---|---|
| answer/cmd/server/main.go | 57 | có | 6.2 (trần CPU/RAM) |
| answer/cmd/room-sweep/main.go | 93 | có | 2.6, 6.4 (dọn history an toàn) |
| answer/internal/app/app.go | 362 | có | 6.5, 4.4, 6.2 (lắp ráp, chọn nhà cung cấp) |
| answer/internal/config/config.go | 147 | có | 6.2 (cấu hình từ DB, TTL) |
| answer/internal/domain/domain.go | 94 | có | 6.4 |
| answer/internal/embed/jina.go | 191 | có | 0.5, 3.4 |
| answer/internal/flow/flow.go | 748 | có | 3.1, 3.6, 1.4, 6.1 |
| answer/internal/flow/strategy.go | 164 | có | 3.1, 4.1, 6.2 |
| answer/internal/flow/ports.go | 296 | có | 1.2, 6.2 (giá, usage, đồng hồ nhúng) |
| answer/internal/flow/cache.go | 142 | có | 6.2 |
| answer/internal/flow/fault.go | 82 | có | 5.5, 6.1 |
| answer/internal/flow/options.go | 53 | có | 3.8 (`ChiTimKiem`) |
| answer/internal/flow/trace.go | 108 | có | 5.5 |
| answer/internal/httpapi/api.go | 363 | có | 5.5, 6.4 |
| answer/internal/httpapi/requestid.go | 76 | có | 5.5 |
| answer/internal/llm/client.go | 196 | có | 1.1, 1.2 |
| answer/internal/llm/adapter.go | 78 | có | 1.1, 1.2 |
| answer/internal/llm/gemini.go | 207 | có | 1.1, 4.4 |
| answer/internal/store/store.go | 453 | có | 3.3, 3.4, 3.5, 3.6 |
| answer/internal/store/retriever.go | 71 | có | 3.4, 3.5 |
| answer/internal/store/cache.go | 96 | có | 6.2 |
| answer/internal/store/pricing.go | 126 | có | 1.2, 6.2 |
| answer/internal/store/pricing_adapter.go | 24 | có | 6.2 |
| answer/internal/store/room.go | 118 | có | 1.1 (bộ nhớ hội thoại do host giữ), 2.6 |
| answer/scripts/sao-luu-db.sh | 47 | có | 6.4 (vận hành) |

### answer — Python nạp + migrations

| tệp | dòng | đọc trọn? | ID |
|---|---|---|---|
| answer/ingest/src/answer_ingest/chunker.py | 246 | có | 3.2 |
| answer/ingest/src/answer_ingest/chunk_audit.py | 433 | có | 3.2, 5.6 |
| answer/ingest/src/answer_ingest/pipeline.py | 402 | có | 3.2, 6.5 |
| answer/ingest/src/answer_ingest/adapters/parser.py | 789 | có | 3.2 |
| answer/ingest/src/answer_ingest/adapters/writer.py | 209 | có | 3.2, 3.6 |
| answer/ingest/src/answer_ingest/adapters/embedder.py | 343 | có | 0.5, 3.4, 6.2 |
| answer/ingest/src/answer_ingest/adapters/fetcher.py | 637 | có | 6.4 (SSRF, trần byte/thời gian) |
| answer/ingest/src/answer_ingest/adapters/__init__.py | 5 | có | — |
| answer/ingest/src/answer_ingest/app.py | 271 | có | 6.5 |
| answer/ingest/src/answer_ingest/domain.py | 116 | có | 3.2 |
| answer/ingest/src/answer_ingest/faults.py | 36 | có | 5.5 |
| answer/ingest/src/answer_ingest/migrate.py | 71 | có | 6.5 |
| answer/ingest/src/answer_ingest/ports.py | 153 | có | 6.5 |
| answer/ingest/src/answer_ingest/settings.py | 173 | có | 6.2 |
| answer/ingest/src/answer_ingest/trace.py | 88 | có | 5.5 |
| answer/ingest/scripts/debug/upload_link_audit.py | 731 | có | 3.8, 5.1 |
| answer/ingest/migrations/0001_schema.sql | 86 | có | 3.4, 6.4 |
| answer/ingest/migrations/0002_seed_config.sql | 14 | có | 3.5 |
| answer/ingest/migrations/0003_model_pricing.sql | 40 | có | 1.2, 6.2 |
| answer/ingest/migrations/0004_answer_cache.sql | 57 | có | 6.2 |
| answer/ingest/migrations/0005_bot_config_not_empty.sql | 25 | có | 6.1 |
| answer/ingest/migrations/0006_llm_timeout.sql | 18 | có | 6.2 |
| answer/ingest/migrations/0007_embed_query_timeout.sql | 12 | có | 6.2 |
| answer/ingest/migrations/0008_app_roles.sql | 36 | có | 6.4 |
| answer/ingest/migrations/0009_gemini_provider.sql | 42 | có | 4.4 |
| answer/ingest/migrations/0010_seed_read_keys_cache_bypass.sql | 15 | có | 3.8 |
| answer/ingest/migrations/0011_room_messages_message_log.sql | 131 | có | 1.1, 6.4 |
| answer/ingest/migrations/0012_prune_keep_toi_thieu.sql | 64 | có | 6.4 |
| answer/ingest/migrations/0013_llm_temperature.sql | 27 | có | 0.2, 1.5 |
| answer/ingest/migrations/0014_chi_tim_kiem.sql | 18 | có | 3.8 |
| answer/ingest/migrations/0015_documents_va_chien_luoc.sql | 53 | có | 3.1, 3.2 |
| answer/ingest/migrations/0016_gia_ghi_cache_va_bac_dai.sql | 71 | có | 1.2, 6.2 |
| answer/ingest/migrations/0017_chunk_biet_tai_lieu_va_ban.sql | 131 | có | 3.2, 3.6 |
| answer/WORKFLOW.md | 441 | có | 3.9, 5.1, 6.4 |
| answer/VERIFY_PLAN.md | 425 | có | 3.8, 3.9, 5.6 |

### adaptive-chunking (bên thứ ba)

| tệp | dòng | đọc trọn? | ID |
|---|---|---|---|
| adaptive-chunking/src/adaptive_chunking/__init__.py | 7 | có | — |
| adaptive-chunking/src/adaptive_chunking/chunking_utils.py | 50 | có | 0.1 (đếm token) |
| adaptive-chunking/src/adaptive_chunking/compute_metrics.py | 238 | có | 3.8 |
| adaptive-chunking/src/adaptive_chunking/extract_mentions.py | 70 | có | 3.8 |
| adaptive-chunking/src/adaptive_chunking/jina_embedder.py | 137 | có | 0.5 |
| adaptive-chunking/src/adaptive_chunking/metrics.py | 951 | có | 3.8 |
| adaptive-chunking/src/adaptive_chunking/paper/__init__.py | 1 | có | — |
| adaptive-chunking/src/adaptive_chunking/paper/analysis.py | 883 | có | 3.8, 5.2 |
| adaptive-chunking/src/adaptive_chunking/paper/rag_eval.py | 821 | có | 3.8, 5.3 |
| adaptive-chunking/src/adaptive_chunking/paper/rag_utils.py | 699 | có | 3.5, 3.8 |
| adaptive-chunking/src/adaptive_chunking/paper/replicate.py | 889 | có | 3.2, 3.8 |
| adaptive-chunking/src/adaptive_chunking/paper/splitters.py | 577 | có | 3.2 |
| adaptive-chunking/src/adaptive_chunking/paper/visualization.py | 838 | có | (công cụ xem, không dạy ID) |
| adaptive-chunking/src/adaptive_chunking/parsing.py | 1111 | có | 3.2 |
| adaptive-chunking/src/adaptive_chunking/pipeline.py | 145 | có | 3.2 |
| adaptive-chunking/src/adaptive_chunking/postprocessing.py | 512 | có | 3.2 |
| adaptive-chunking/src/adaptive_chunking/split_documents.py | 230 | có | 3.2 |
| adaptive-chunking/src/adaptive_chunking/splitters.py | 618 | có | 3.2 |

---

## 2. Repo này dạy gì cho từng ID

### 2.1 Chỗ `answer` đứng trong T3 (nhìn một lượt)

- Hai đường lấy ngữ cảnh, chọn theo **cỡ corpus** hoặc theo cờ từng bot: `fulltext` (nhét trọn) và `retrieval` (lai SQL). `flow/strategy.go:17-28` (giao diện), `:137-164` (`Select`).
- Truy hồi lai nằm **trọn trong một câu SQL**: dense + sparse + RRF (`store/store.go:270-324`). Go chỉ nhúng câu hỏi rồi gọi SQL (`store/retriever.go:35-71`).
- Không rerank, không ngưỡng điểm, không HyDE, không viết lại câu hỏi bằng model. Đã grep: `rerank|min_score|score_threshold|cliff` trong `answer/internal`, `cmd`, `ingest/src` ra 0 dòng. Đã đọc hết nên 0 ở đây là "thiếu thật" (`[ĐỌC]`), không phải "mẫu sai".

### 3.1 Vì sao cần RAG, RAG là gì

(a) Cơ chế `[ĐỌC]`:
- `Fulltext.Fits`: `NumChars <= MaxChars` (`strategy.go:60-62`), `MaxChars` mặc định 120.000 (`app/app.go:70`).
- `Fulltext.Gather` gửi văn bản thô từng tài liệu (`strategy.go:64-70`, `store/store.go:193-220`), prompt cache lo phần còn lại (`flow.go:406`, `llm/adapter.go:28-33`).
- `Retrieval` là "đường lui": `Fits` nhận mọi corpus khác rỗng, đứng cuối danh sách (`strategy.go:118-120`).
- Hoà vốn: tại ~23.090 token vào, nhét-trọn bắt đầu đắt hơn RAG, vì token đọc-từ-cache rẻ hơn 6,7 lần nhưng KHÔNG miễn phí (`0003_model_pricing.sql:10-14`).
- Số của chủ repo (chưa tự chạy): corpus 23.220 token, lượt lạnh 3.785 ms, lượt sau 2.154 ms (52 token xử lý); đường truy xuất ~16.700 ms với 3 lời gọi ngoài (`strategy.go:30-38`).

(b) Làm đúng, đáng học:
- Quyết định "có cần RAG không" bằng **số đo** (cỡ corpus tính trên thứ SẼ được gửi đi, không trên bảng phái sinh: `domain.go:74-83`, `store.go:158-161`).
- Tối ưu theo thứ tự "đếm lời gọi ngoài trước, CPU sau": toàn bộ mã cục bộ 16 ms trên 18.784 ms wall = 0,085 %; một lời gọi model chỉ để sinh nhãn `intent` tốn 4.016 ms = 21 % (`WORKFLOW.md:61-66`, số của chủ repo). Họ đã **bỏ** lời gọi đó.

(c) Lỗ:
- Cờ của bot (`knowledge_strategy = fulltext`) **thắng** ngưỡng và không có trần cứng theo cửa sổ ngữ cảnh. `strategy.go:141-155` chỉ kiểm tên hợp lệ. Grep `context_window|max_context` trong `internal`, `ingest/src` ra 0. `0015_documents_va_chien_luoc.sql:12-14` tự nói "corpus vượt cửa sổ ngữ cảnh thì fulltext KHÔNG dùng được, đó là trần cứng" nhưng mã không chặn `[ĐỌC]`. Hệ quả `[SUY RA]`: bot khai fulltext với corpus quá cửa sổ → nhà cung cấp trả 4xx → `llm/client.go:172` → 502 "chưa gắn nhãn" (`WORKFLOW.md:377`).
- Nạp luôn trả tiền chunk + nhúng cho **mọi** bot, kể cả bot chỉ đi fulltext (`pipeline.py:107-146`). Đánh đổi có chủ đích (đường chọn ở lúc hỏi) nhưng chưa được ghi thành quyết định.

(d) So EAIS: khác hẳn. EAIS không có đường nhét-trọn; luôn lấy top-3 (`core/pipeline/ask.go:41`, `knowledgeK = 3`). `answer` nhét 20 đoạn (`0002_seed_config.sql:12`, `rag_top_k = 20`) vào prompt, ~18.818 token ở lượt probe (`VERIFY_PLAN.md:357`, số của chủ repo). Trường hợp nào tốt hơn: kho nhỏ, đổi chậm, hỏi nhiều → `answer` rẻ và đơn giản hơn; kho lớn hoặc cần trích đúng đoạn → đường truy hồi của EAIS (ít token, có thể chấm từng đoạn).

### 3.2 Nạp và chunking

(a) Cơ chế `answer` `[ĐỌC]`:
- Chặng: validate → detect → parse → clean → chunk → chunk_audit → chống trùng nội dung → embed → write (`pipeline.py:91-157`).
- Chunker theo **cấu trúc markdown** (`chunker.py:1-19`): heading là ranh giới và đi theo chunk (`:84-107`, `_prefix` `:99-107`); bảng cắt theo nhóm hàng, **mỗi nhóm lặp header + dòng `---`** (`:165-186`); trần cứng `max_chars=2000`, đoạn dài cắt dòng → câu → từ, từ không cắt nổi thì **ném lỗi `input`** chứ không cắt cụt (`:215-246`).
- Cổng `chunk_audit` tự đọc lại cấu trúc, **không dùng lại bộ phân tích của chunker** (`chunk_audit.py:1-7`): C1 hai chiều (mất dòng, dòng/hàng bịa, heading sai), C2 (làm sạch xoá dòng có số), C3/C4 (hàng bảng đúng header, đúng số ô), C5 (≤ trần), C6 (trùng), C7 (thứ tự). Vi phạm thì **không nhúng, không ghi** (`pipeline.py:113-121`).
- Ghi TẤT CẢ HOẶC KHÔNG, một giao dịch cho cả tài liệu, DELETE theo `document_name` rồi INSERT (`writer.py:162-202`); tài liệu thô vào bảng `documents` trong cùng giao dịch (`:165-177`).
- Parse CSV/XLSX có **hai đường đọc độc lập** và so lại: bộ đếm hàng/ô từ byte nguồn so với bảng đã render (`parser.py:675-710`, `_xlsx_row_counts` `:735-764` đọc thẳng XML, cố ý không dùng thư viện của parser).

(b) Làm đúng, đáng học (đây là phần đáng giá nhất của repo cho ID này):
- "Cổng nhìn bằng mắt của thứ nó kiểm thì mù đúng chỗ thứ đó mù" (`chunk_audit.py:3-5`) → kiểm bằng đường độc lập. Đây là luật "người chấm ≠ người làm" áp cho mã.
- Lỗi mất dữ liệu có tên, có số: luật bỏ dòng lặp từng cắt header bảng, 176 → 79 ký tự (`pipeline.py:54-57`, `:345-353`); parse CSV bỏ ô thừa (`VERIFY_PLAN.md:114-125`, số của chủ repo).
- Lỗi "đọc thành công mà sai": byte hỏng bị bóp thành rác khi thử nhiều bảng mã → đổi sang "UTF-8 hợp lệ hoặc từ chối kèm vị trí byte" (`parser.py:460-495`).
- Nạp lại = THAY, không CỘNG (`writer.py:179-194`): nếu CỘNG thì giá cũ nằm cạnh giá mới.
- Trần chunk nằm trong **cấu hình có kiểm tra chéo** (`settings.py:71-74`: trần phải ≥ mục tiêu).

(c) Lỗ / nghi:
- `[ĐỌC]` `clean_text` vẫn xoá dòng lặp ≥ 3 lần, < 100 ký tự, **không có chữ số**, không bắt đầu bằng `|` hay `#` (`pipeline.py:362-367`). Chỉ dòng có số được C2 che (`chunk_audit.py:177-191`). Một danh sách văn bản có dòng "Còn hàng"/"Hết hàng" lặp 3 lần sẽ mất mà không cổng nào đỏ `[SUY RA]` (C1 so chunk với văn bản **đã làm sạch**, `chunk_audit.py:82`). Cách kiểm: mục 6 N1.
- `[ĐỌC]` Chunk nhúng cả dòng heading vào nội dung (`chunker.py:189-190`) → heading vào cả vector lẫn `tsvector` (tốt cho tìm), nhưng cũng làm hai chunk cùng mục có đoạn đầu giống hệt nhau → sparse/dense dễ hoà điểm; đã có tie-break (xem 3.5).
- `[ĐỌC]` `search_vector` băm nguyên văn bằng cấu hình `simple` (`writer.py:134`, `store.go:296-297`). Chủ repo đã đo rằng tách từ tiếng Việt bẻ mã size "205/55R16" (sparse khớp 0/2 so với 2/2 văn bản gốc, `WORKFLOW.md:126-136`), nên bỏ. Phần đổi lại: không bỏ dấu, không chuẩn hoá số kiểu Việt (xem lỗi 9 ở mục 2.4).
- Tiêu đề lỗi doc: `0004_answer_cache.sql:5-11,18` nói cache tra SAU khi câu hỏi "đã phân giải"; mã thật băm câu **thô** và chỉ dùng cache khi room chưa có lịch sử (`flow/cache.go:20-31`, `flow.go:270-277`). Migration đã áp không sửa được (`WORKFLOW.md:116-118`), nên chú thích sai nằm lại mãi.

(d) So EAIS: cùng ý "cấu trúc trước": EAIS cũng giữ đường dẫn tiêu đề (`rag.go` hàm `parseBody`, có `path › `) và gom câu dẫn + mục con đến trần 1.200 ký tự (`intelligence/rag/rag.go:211`, `maxGroup`). Khác: bảng của EAIS là **mỗi hàng một đoạn** (chú thích `shortcut` trước `parseBody`; chỉ `WholeTables` mới gom cả bảng, trần `maxTableRows = 60`, `rag.go:218-221`), còn `answer` gom nhóm hàng và **lặp header** để hàng không mất nghĩa cột. `answer` có cổng audit đa chiều chạy mỗi lần nạp; EAIS gác bằng kiểm chỉ mục + `thieu_rong_test` (tôi chưa đọc sâu EAIS ở đợt này). Chỗ nào hơn: bảng giá rộng nhiều hàng → nhóm-hàng-lặp-header của `answer` giữ được ngữ cảnh cột mà vẫn không phình; bảng ngắn, câu hỏi tra một ô → một-hàng-một-đoạn của EAIS chính xác hơn.

### 3.3 Truy hồi từ khoá

(a) `[ĐỌC]` **Không phải BM25.** `store.go:289-309`: câu hỏi → `to_tsvector('simple', $4)` → `tsvector_to_array` → `quote_literal` từng từ → nối bằng `|` (OR) → `to_tsquery`; xếp hạng bằng `ts_rank_cd(search_vector, q)` DESC, hoà thì `document_name, chunk_index, id`; `LIMIT $3` sau `ORDER BY rnk`.

(b) Làm đúng: 
- AND → OR vì AND đòi chunk chứa "bao", "nhiêu", "nào": đo trên 14 câu golden, AND **0/14**, OR **12/14**, hai câu trượt là hai câu ngoài phạm vi (`store.go:290-293`, `VERIFY_PLAN.md:295`, số của chủ repo).
- Từ đi qua `quote_literal` nên câu hỏi chứa cú pháp tsquery không làm SQL ném lỗi; thử 10 đầu vào xấu (`store.go:294-295`).
- `ORDER BY` **trước** `LIMIT` (`store.go:305-308`): thiếu thì Postgres trả k dòng BẤT KỲ khi số khớp vượt k.

(c) Lỗ `[ĐỌC]`/`[SUY RA]`:
- `ts_rank_cd` là xếp hạng theo mật độ phủ cụm từ, không có IDF toàn corpus và không chuẩn hoá độ dài theo mặc định. Với tiêu chí "từ hiếm quan trọng hơn từ phổ biến" của BM25, OR-query dồn mọi từ vào một túi, nên từ như "giá" khớp gần hết chunk và kéo nhiễu `[SUY RA]`.
- 'simple' không `unaccent`: gõ không dấu ("giao") không khớp có dấu ("giáo"). EAIS đã gặp đúng lỗi này và có chú thích (`semantic.go:173-176`).
- Số kiểu Việt "1tr499", "799k" không có đường chuẩn hoá nào ở cả hai phía (xem 2.4, lỗi 9).

(d) So EAIS: danh mục ghi `MemoryIndex` + từ khoá chạy trước (`semantic.go:35`). `answer` dùng full-text của DB; EAIS tự cài chỉ mục trong RAM, có `idfScore` (`rag.go:1272`) và ngưỡng `MinScore` cho nhánh từ khoá (`semantic.go:173-175`). Cách nào tốt hơn: bảng triệu chunk → full-text DB (index GIN, không nạp RAM); kho vài nghìn đoạn cần ngưỡng "biết im" → chỉ mục tự cài có điểm tuyệt đối.

### 3.4 Truy hồi vector

(a) `[ĐỌC]` Nhúng câu hỏi lúc hỏi (`embed/jina.go:67-130`, chiều phải khớp `dimension`, `:119-128`) → `vectorLiteral` `[a,b,c]` (`store.go:443-453`) → `ORDER BY embedding_1024 <=> $2::vector` (cosine, `store.go:284-288`), index HNSW `vector_cosine_ops` (`0001_schema.sql:47-48`). Cột `embedding_1024 vector(1024) NOT NULL` (`0001:40`).

(b) Làm đúng:
- Nhúng hỏng → **lỗi**, KHÔNG lặng lẽ rơi về chỉ-sparse (`retriever.go:40-46`). Cùng nguyên lý với EAIS (`semantic.go:40-41` theo danh mục).
- Chiều sai là lỗi `code`, không đổ cho nhà cung cấp (`jina.go:119-128`); phía nạp kiểm số lượng, vector rỗng, chiều (`pipeline.py:385-402`).
- Thứ tự: sắp theo `index` dù một phần tử (`jina.go:106-109`, `embedder.py:251-255`).
- Lỗi đã trả giá: pgx gửi `[]float32` thành mảng `{…}`, pgvector từ chối → **nhánh dense chưa từng chạy** cho tới lần ép đầu tiên (`store.go:434-442`, `VERIFY_PLAN.md:294`).

(c) Lỗ:
- `[ĐỌC]` Không có `SET hnsw.iterative_scan` / `ef_search` (grep ra 0). `VERIFY_PLAN.md:301-303` tự nêu: iterative_scan tắt → lọc theo bot có thể trả thiếu k dòng khi bảng lớn; "chưa chứng minh". Truy vấn dense lọc `record_bot_id` + RLS **sau** khi quét ANN `[SUY RA]`. Đây là chỗ "lọc trước khi chấm" (3.6) va vào chỉ mục gần đúng: **recall có thể rớt âm thầm khi một bot nhỏ nằm cạnh bot lớn** (xem lab L6).
- `[ĐỌC]` Hai phía không gửi tham số "loại tác vụ" (truy vấn hay đoạn) trong payload nhúng: `jina.go:68-72` và `embedder.py:174-178` chỉ có model, input, dimensions. Model nhúng của bạn có hỗ trợ tham số này hay không là `[SUY RA]`, kiểm tài liệu nhà cung cấp.
- `[ĐỌC]` Model nhúng khai ở hai nơi độc lập: Go đọc `ANSWER_EMBED_MODEL` (`app/app.go:72`), Python đọc cùng tên biến (`settings.py:89`) trong tiến trình khác. Python ghi `embed_model` vào mỗi chunk (`pipeline.py:254-255`) nhưng Go **không bao giờ đọc nó** (grep `embed_model` trong `internal` ra 0). Đổi model một phía mà cùng 1024 chiều → hai không gian vector lẫn nhau, không lỗi nào nổ `[SUY RA]`. Công cụ audit có kiểm "lẫn model" nhưng chỉ khi người chạy (`upload_link_audit.py:281-285`, `:297-306`).
- `[ĐỌC]` Nhúng câu hỏi chậm: nhà cung cấp nhúng đo 2,6 s / 10,1 s / 15,1 s (`0007_embed_query_timeout.sql:5-9`, số của chủ repo), `gather` p50 2.172 ms, max 14.395 ms (`VERIFY_PLAN.md:298-299`). Với đường retrieval, nhúng là sàn độ trễ.

(d) So EAIS: EAIS lưu vector ở `document_vectors` (`0008_vector_tai_lieu.sql` theo danh mục) và coi thiếu vector là lỗi. Khác ở chỗ EAIS chỉ chạy truy hồi trên tập đoạn mà người hỏi được thấy, `answer` chạy trên toàn bot rồi RLS lọc tenant.

### 3.5 Lai RRF + xếp lại

(a) `[ĐỌC]` `score = 1.0 / ($5 + rnk)`, cộng theo `id` giữa hai nhánh (`store.go:318-323`), `rrfK = 60` từ `system_config` (`0002:13`, `app.go:190`), mỗi nhánh `LIMIT 20` rồi cắt `LIMIT 20` sau hợp nhất (`store.go:324`). Mỗi chunk trả kèm `DenseRank`, `SparseRank` (0 = không lọt nhánh) (`domain.go:60-65`, `store.go:315-316`), đi vào log và `sources`.

(b) Làm đúng:
- RRF theo **hạng**, nên không phải so thang điểm khác nhau. Và vì `answer` không có ngưỡng điểm nào, nó không dính lỗi 7 của ragbot.
- **Tie-break ở cả window lẫn `ORDER BY` cuối** (`store.go:284-288`, `:300-301`, `:324`): đo 10 lần gọi ra **8 thứ tự khác nhau** nếu thiếu; 11 chunk hoà cùng điểm ở mốc top-20 sparse (`VERIFY_PLAN.md:379-389`, số của chủ repo). Đây là bài học "xếp hạng phải tất định" mà danh mục chưa có.
- `document_name` đứng trước `chunk_index` vì `chunk_index` đếm lại từ 0 cho từng tài liệu; so hai chunk bằng `chunk_index` mà không biết tài liệu là so hai vị trí vô nghĩa (`store.go:279-282`).

(c) Lỗ:
- Không rerank. Chủ repo cố ý: "Rerank KHÔNG chữa truy xuất trượt, chỉ xếp lại thứ đã lấy" và "chưa bắn thì không làm", với trigger đo được (Recall@5 trên corpus > 120.000 ký tự thấy chunk đúng trong top-20 nhưng rơi khỏi top-5) (`VERIFY_PLAN.md:210-232`). Kỷ luật tốt, nhưng trigger đang chờ một phép đo (Recall@k) mà chưa có (`:60`).
- 20 đoạn luôn vào prompt, không cắt theo điểm (cliff-filter mới ở dạng kế hoạch, `:226-228`).

(d) So EAIS: giống RRF (`rrfK = 60`, `semantic.go:56` trên working tree). EAIS có thêm bước **xếp lại** và **ngưỡng `MinScore` cho điểm xếp lại** (`semantic.go:45-51`, `:205-215`), rerank lỗi thì Retrieve trả lỗi (danh mục `:193-195`). Cách nào tốt hơn: EAIS tốt hơn ở chỗ "không đoạn nào đủ tốt thì dừng trước khi gọi model" (tiết kiệm tiền, chống bịa); `answer` tốt hơn ở độ tất định của thứ tự (tie-break) và ở việc chứng minh bằng số rằng nó cần được tất định.

### 3.6 Lọc quyền và phiên bản trước khi chấm; biết im

(a) Cơ chế `[ĐỌC]`:
- Tenant: mọi truy vấn chạy trong `inTenant` → `set_config('app.tenant_id', $1, true)` cùng giao dịch (`store.go:36-43`); RLS `ENABLE + FORCE` + `current_setting(..., true)` thiếu GUC thì 0 dòng (`0001:58-75`); hai vai không superuser, không BYPASSRLS (`0008:18-37`).
- Bot: lọc `record_bot_id` trong từng CTE (`store.go:287`, `:303`).
- Phiên bản: nạp lại thay tài liệu trong một giao dịch (`writer.py:190-193`); `documents.version` + `document_chunks.document_version` ghi lại (`0017:75-102`) nhưng truy vấn đọc **không** lọc theo bản (`store.go` không có `document_version` trong WHERE; chỉ `Measure` lấy `max(version)` làm vân tay cache, `:127-129`).
- Biết im: câu từ chối là `bots.oos_answer_template` do chủ bot viết, nhúng vào prompt (`flow.go:700-702`); trống thì **409** (`flow.go:205-207`, `0005_bot_config_not_empty.sql:23-25`); `gather` ra 0 chunk thì lỗi (`flow.go:318-323`), không gọi model với ngữ cảnh rỗng.

(b) Làm đúng:
- Mọi truy vấn có tenant tường minh, kể cả `answer_cache`; nhận ra "RLS chỉ có hiệu lực khi vai không phải superuser" ở chính bản đầu (`store.go:29-35`, `flow/ports.go:18-21`).
- `connect_id` bắt buộc: rỗng nghĩa là "một room chung của mọi khách"; khách sau hỏi "nhắc lại tên và SĐT em vừa đưa" nhận đúng tên/SĐT khách trước (đo thật, `WORKFLOW.md:246-251`). Đây là ca "lộ chéo người dùng" đã bị bắt bằng kịch bản đối kháng.
- `oos_answer_template` từng được SELECT mà không dòng nào đọc, nên model tự nghĩ cách từ chối, khách hỏi số tài khoản nhận về bảng giá (`flow.go:35-39`, `WORKFLOW.md:206-210`).
- Thẻ khung trong chunk/lịch sử bị escape để chunk chứa `</knowledge_base>` không đóng khung và mở khung giả (`flow.go:659-673`).

(c) Lỗ:
- `[ĐỌC]` **Tenant đến từ payload** (`httpapi/api.go:119`, `WORKFLOW.md:140-172`). Chủ dự án đã quyết định có chủ đích: dịch vụ nội bộ, tin bên gọi. Chính tài liệu nêu cái giá: ai tới được cổng là hỏi được bot của mọi tenant (`WORKFLOW.md:161-164`). Đây là quyết định ngược với danh mục 6.4 ("tenant lấy từ token").
- `[ĐỌC]` **Không có kiểm tra khi khởi động rằng vai DB không phải superuser/BYPASSRLS.** `VerifySchema` chỉ kiểm cột (`store.go:393-432`); grep `bypassrls|rolsuper|pg_roles` ra 0 ngoài một chú thích. `VERIFY_PLAN.md:79` thừa nhận: "RLS dưới vai `app` … chưa có test chứng minh nó chặn thật". `WORKFLOW.md:51` ghi một kết luận sai ("RLS vô hiệu vì role superuser" do đọc nhầm DSN), tức đã từng nhầm hai chiều.
- `[ĐỌC]` **Không có cổng điểm** cho "biết im": retrieval luôn trả top-20 rồi để model tự quyết từ chối (đã nói ở 0). Không có số đo tỉ lệ từ chối đúng/sai ở đường retrieval (golden chỉ có 2 câu ngoài phạm vi, `VERIFY_PLAN.md:295`).
- `[ĐỌC]` Truy vấn nối tiếp (D2): `followUpQuery` = tin user liền trước + `\n` + câu hiện tại (`flow.go:591-598`, gọi duy nhất ở `:306`; grep xác nhận). Cứu được "mã hàng của loại đó là gì?" từ 0/20 lên 2/2 chunk đích (`VERIFY_PLAN.md:350-357`, số của chủ repo). Nhưng không cắt độ dài (xem N3, mục 6) và tin trước không liên quan ("cảm ơn") sẽ làm nhiễu truy vấn `[SUY RA]`.

(d) So EAIS: danh mục có `Retrieve` lọc "visible/servable" TRƯỚC khi chấm (`rag.go`, và `KeepPublished` ở `rag.go:550` trên working tree), test `TestRetrievePhamViKhongLo`; **IDF cũng chỉ tính trên đoạn người hỏi THẤY** (`rag.go:844-845`) để điểm không rò thông tin về tài liệu người hỏi không được đọc. `answer` lọc ở tầng DB (RLS) theo **tenant và bot**, không có khái niệm quyền theo người dùng hay trạng thái xuất bản. Cách nào tốt hơn: đa tenant cô lập mạnh → RLS của `answer` đơn giản, chắc; quyền theo người + tài liệu hết hiệu lực → cần lớp của EAIS.

### 3.7 Trả lời có bằng chứng

(a) `[ĐỌC]` `Result.Sources` = id, tên tài liệu, điểm fused, hạng dense/sparse, **không có nội dung** (`flow.go:96-99`, `:148-156`); `sources` là các chunk model ĐÃ thấy, theo đúng thứ tự trong prompt (`VERIFY_PLAN.md:243-252`). Câu trả lời là `completion.Text` nguyên văn (`flow.go:470-486`).

(b) Làm đúng: tách "đoạn nào vào prompt" khỏi "câu trả lời" để đo được lost-in-the-middle theo vị trí (`VERIFY_PLAN.md:241-271`); kiểm `stop_reason = max_tokens` TRƯỚC chữ rỗng, câu cụt thành lỗi 502 có nhãn, không vào cache/history (`llm/adapter.go:64-76`, `gemini.go:193-205`).

(c) Lỗ `[ĐỌC]`: không trích dẫn trong chữ khách đọc, không ràng mệnh đề với đoạn đỡ, không kiểm con số. HALLU=0 (`WORKFLOW.md:176-193`) cấm app thêm/sửa chữ, nên **chủ động chọn** không có lớp kiểm. Hậu quả đã thấy ở `0013` (1.602.000 → 1.600.000). `temperature = 0` giảm nhiễu (hai lượt golden lệch 3/69 câu = 4,3 %, `0013:5-9`, số của chủ repo) nhưng không chứng minh con số đúng.

(d) So EAIS: **khác bản chất.** EAIS mặc định `Extractive` (không gọi model), kiểm `BindClaims` (`reliability/validation/binding.go:45`) và `Fidelity` từng số. `answer` là "sinh rồi tin". Hai triết lý về "ai chịu trách nhiệm chữ khách đọc": `answer` = chủ bot chịu qua prompt; EAIS = mã chịu qua kiểm chứng.

### 3.8 Đo RAG

(a) `[ĐỌC]` Cờ `chi_tim_kiem` dừng lượt ngay sau `gather`: không gọi model, không cache, không ghi room (`flow/options.go:10-18`, `flow.go:341-359`, `api.go:137-141`). Đặt mặc định TẮT vì lượt này trả danh sách chunk của corpus ra ngoài ("ống hút tài liệu của khách", `0014:6-9`). Một lượt golden 69 câu tốn $0,19 và ~7 phút nếu gọi model; chỉ tiền nhúng thì ~$0,0006, rẻ hơn ~300 lần (`0014:11-14`, số của chủ repo). `Result.CostEmbedUSD` tách khỏi `CostLLMUSD` để thấy chênh lệch giữa hai đường (`flow.go:111-131`).

(b) Làm đúng: đo **truy hồi tách khỏi trả lời** bằng chính đường đang phục vụ (không dựng endpoint riêng, vì hai trình tự sẽ có ngày lệch nhau, `options.go:13-17`); `BypassCache` vì golden từng xanh 14/14 mà không gọi model lần nào vì toàn trúng cache (`options.go:5-9`); `step_registry` AST (`VERIFY_PLAN.md:31-42`); "cổng giữ luật" có `len(...) > 30` kiểm phép quét không rỗng (`WORKFLOW.md:94-98`).

(c) Lỗ: **Recall@k chưa đo** (`VERIFY_PLAN.md:60`, `:369-370`); golden mỗi ca một room, một lượt (`:368-370`); không có nhãn vàng ở mức chunk; `cmd/golden` và thư mục `golden/` được nhắc nhiều lần nhưng **không có trong bản sao này** (`ls answer` không thấy `golden/`), nên tôi không kiểm được bộ câu. Test DB `SKIP` khi thiếu `ANSWER_TEST_DATABASE_URL`: "go test xanh chưa phải bằng chứng" (`WORKFLOW.md:233-235`), chính tài liệu đã nói.

(d) So EAIS: EAIS có `McNemarExact` (`evals/g7.go:322`), nhánh nền, ca âm. `answer` có công cụ đo **rẻ** (`chi_tim_kiem`) mà EAIS chưa có tương đương; EAIS có phép so **thống kê** mà `answer` chưa có. Bổ sung nhau.

### 3.9 Retrieval engineering

Đây là chỗ `answer` dạy nhiều nhất. `[ĐỌC]` Các bài học có số của chủ repo:
- **Mã chưa từng chạy = chưa có.** `Retrieval`, `HybridSearch` và bộ nhúng câu hỏi (`internal/embed`) ship mà log phục vụ 0 lời gọi nhúng (`VERIFY_PLAN.md:192-195`); lần ép chạy đầu 0/14 → sửa ba lỗi (định dạng vector, AND/OR, timeout) → 14/14 (`:289-298`). Chủ repo đã dự báo "rất có thể đỏ ngay, đó là mục đích" (`:207-208`).
- **Fake chỉ chứng minh fake chạy.** Bước chạm ngoài tiến trình bắt buộc L2 (`VERIFY_PLAN.md:25-26`); và `retriever.go:53-62`: thay dòng nối bằng `_ = nhung` vẫn xanh 11/11 gói vì Retriever giả tự gọi `BaoNhung`; vì vậy có test riêng gác dòng nối.
- **Kết luận sai năm lần** vì không hỏi "chỉ số này ĐO CÁI GÌ" (`WORKFLOW.md:44-55`), điển hình "endpoint chậm" do quên trừ token đã cache.
- **Đếm đúng ba khoản chi phí** (LLM, nhúng, ghi cache) và phân biệt `nil` (chưa khai giá) với `0` (biết chắc là 0) (`flow.go:111-131`, `:489-530`).

Lỗ: bảng trước/sau **theo từng câu** (danh mục 3.9) chưa có; mới có probe một cặp câu (`VERIFY_PLAN.md:350-357`).

### 3.10 Agentic RAG

`answer` không có. Thứ gần nhất là `Strategy` (`strategy.go:17-28`), cách lấy ngữ cảnh do **mã** chọn theo cỡ corpus hoặc cờ, không phải do model. Không có vòng lặp, không tool, không trần bước. Danh mục nói đúng "chưa có"; nên giữ như vậy cho `answer`.

### 4.1 Phân loại ý định: luật trước, model sau

`[ĐỌC]` Chủ repo **bỏ hẳn** lời gọi model sinh nhãn `intent` (4.016 ms = 21 % lượt, `WORKFLOW.md:61-66`). Còn lại một "bộ định tuyến" duy nhất: `Select` theo cỡ corpus/cờ bot, tất định, 0 lời gọi ngoài (`strategy.go:137-164`). Không có chitchat/greeting riêng, nên không dính lỗi 6 của ragbot; đổi lại lời chào ở đường retrieval vẫn bị nhúng và truy hồi, rồi nhận top-20 nhiễu `[SUY RA]`.
So EAIS: EAIS có S4 `Classify` + S5 `Route` tất định với 7 route (`intent.go:410`, `router.go:139`, theo danh mục). `answer` chỉ có một "năng lực" (trả lời từ tài liệu) nên 2 đường là đủ. Khi thêm năng lực khác (tính số, lệnh), `answer` sẽ cần đúng thứ EAIS đã có.

### 2.2 Adaptive-chunking: 3.2 và 3.8 — "chọn và chấm trên cùng bộ chỉ số"

**Repo này làm gì.** `[ĐỌC]`
- 8 phương pháp cắt (`replicate.py:73-82`): theo trang, theo câu (5 câu/chunk), hai bản cắt đệ quy của thư viện phổ biến, hai bản `RecursiveSplitter` của repo (1100 và 600 token), cắt theo ngữ nghĩa, và `llm_regex` (model chọn một regex cắt cho từng tài liệu, `paper/splitters.py:532-554`). Bộ phân cấp ngăn cách: heading 1–6 → dấu đầu dòng → đoạn → dòng → câu → dấu phẩy → khoảng trắng → ký tự (`replicate.py:56-71`).
- Bất biến quý: các chunk phải **lát kín** văn bản, không hở (`postprocessing.py:66-98`, `check_chunk_gaps`); khe hở được dán vào chunk trước (`:128-151`); vi phạm → `assert` (`split_documents.py:83-84`, `:101-102`, `:122-123`).
- Năm chỉ số "nội tại" (`replicate.py:84-90`): `size_compliance`, `block_integrity`, `intrachunk_cohesion`, `document_contextual_coherence`, `references_completeness`. Trọng số bằng nhau 0,2 (`replicate.py:92`).

**Chỗ "chọn và chấm trên cùng bộ chỉ số".** `[ĐỌC]`
1. **Chọn:** `output_best_chunks` chọn phương pháp tốt nhất **cho từng tài liệu** bằng `find_best_method(scores, weights)` (`analysis.py:249`, hàm ở `:294-327`) với `WEIGHTS` (`replicate.py:92`, truyền ở `:662-667`). Tập chunk "best" này là thứ đem đi so RAG (`replicate.py:658-667`).
2. **Chấm:** bảng báo cáo cũng dùng **đúng hàm** và đúng trọng số: `show_chunking_overall_report` chọn `best` mỗi tài liệu (`analysis.py:606-617`) rồi tính `final_weighted_score` của cột `best` bằng trung bình các điểm đó theo cùng trọng số (`:680-686`). Cột "best" là **trung bình của các giá trị lớn nhất** theo tài liệu của chính điểm này, nên theo cấu tạo nó ≥ điểm của bất kỳ phương pháp đơn lẻ nào `[SUY RA]` (max trên 8 ứng viên có nhiễu luôn lệch lên). Thêm một phương pháp tồi vào tập ứng viên không thể làm cột "best" giảm.
3. **Ba cái chạm cùng chỉ số trước khi chấm:**
   - Hậu xử lý ép chunk vào khoảng [100, 1100–1150] token (`replicate.py:283-284`, `:305-307`) rồi `size_compliance` chấm đúng khoảng [100, 1100] (`compute_metrics.py:96-100`). Phương pháp được ép đạt ~100 %, phương pháp để thô (`semantic`, `sentence`) bị chấm 48,1 % và 67,2 % (`replicate.py:505-506`). Một phần trọng số 20 % là thứ có thể thoả bằng cơ học.
   - "Vàng" của `block_integrity` là `split_points` do **chính bộ parse** sinh ra bằng luật tay (`parsing.py:429-442`, `:870-880`), trong đó hết trang là điểm cắt (`PAGE_BREAK`, `:418-419`), nên `page` đạt ~99,9 (`replicate.py:501`) gần như theo định nghĩa.
   - `intrachunk_cohesion` bỏ chunk có < 2 câu (`metrics.py:148-151`) và so câu với embedding chính chunk chứa nó; `sentence` đạt ICC cao nhất 78,4 mà tổng điểm thấp nhất 73,26 (`replicate.py:506`): chỉ số thưởng chunk ngắn, cân bằng chỉ nhờ các chỉ số khác.
   - `block_integrity` trả 1,0 khi chỉ có 1 chunk (`metrics.py:294-296`) `[ĐỌC]`: chia tài liệu làm một chunk không bao giờ bị phạt chỗ này.
4. **Chỉ số không phải là kết quả:** không chỉ số nào trong năm là Recall@k hay độ đúng câu trả lời; tương quan giữa chỉ số và kết quả RAG không được đo. Bảng tương quan chỉ ở giữa các chỉ số với nhau (`analysis.py:773-884`).

**Đo RAG dưới nó** (`replicate.py:627-799`, `rag_eval.py`, `rag_utils.py`). `[ĐỌC]`
- Câu hỏi do model sinh từ **10.000 token đầu** mỗi tài liệu (`replicate.py:710`, `rag_utils.py:428-433`), 3 cặp mỗi tài liệu (`replicate.py:709`): đoạn cuối tài liệu không bao giờ được hỏi.
- Cùng một tham số tên model (`openai_model` trong mã) dùng để sinh QA, sinh câu trả lời và **chấm** (`replicate.py:631`, `:697`, `:760`, `:780`): người chấm = người làm (danh mục 5.3).
- Ba nhánh so: `best`, `langch_recurs_default`, `page` (`replicate.py:714-718`); đều lấy `top_k_reranker = 10` đoạn (`rag_utils.py:231`) nên lượng token vào khác nhau theo cỡ chunk (chunk lớn → nhiều chữ hơn) `[SUY RA]`.
- `reference_answer_doc_name` được mang theo (`rag_utils.py:146`) nhưng **không chỉ số nào dùng** để tính Recall mức tài liệu/chunk; "Retrieval Completeness" do model chấm xem ngữ cảnh có đỡ đáp án (`rag_eval.py:37-143`).
- Correctness bỏ các câu trả lời "I don't know…" (`rag_eval.py:372-375`) và trung bình chỉ trên các câu còn lại (`:788-790`): hệ từ chối nhiều hơn được chấm trên tập dễ hơn; "Final Score" là trung bình phẳng của hai chỉ số (`:811-815`). Có in "Answered Queries" riêng (`:817`) nên không giấu, nhưng điểm chính thì có thiên lệch.
- Lỗi chấm: nếu model chấm ném lỗi thì điểm = 0 (`rag_eval.py:115-117`) — hướng thận trọng (không thổi lên 1.0 như ragbot), nhưng trộn lỗi hạ tầng với "không đỡ".
- Bản đồ khóa theo `query_text` (`rag_eval.py:172-181`, `:318`): hai câu cùng chữ gộp làm một `[SUY RA]`.
- `titles_context` được tính cho mọi chunk (`postprocessing.py:42-64`) nhưng khi nạp vào bộ truy hồi chỉ `chunk_text` và `chunk_pages` được dùng (`rag_utils.py:304-313`): đặc tính "đưa tiêu đề cha vào ngữ cảnh" **không được thực thi** trong phép đo RAG của chính repo.
- Nhúng khi tính chỉ số cắt bớt im lặng ở 20.000 ký tự (`jina_embedder.py:22`, `:49`): chunk dài hơn bị đo bằng phần đầu `[ĐỌC]`.

**So `answer` (3.2 + 3.8).** `answer` cổng bằng **bất biến xác định** (mất dòng? dòng bịa? header đúng? thứ tự?) và ép theo ngay lúc nạp; `adaptive-chunking` chấm bằng **chỉ số xấp xỉ** (độ giống embedding, ranh giới do luật parse) và chọn trên chính chúng. Hai tầng khác nhau, nên đừng so điểm với điểm. Nên mượn từ repo này: bất biến lát kín (`check_chunk_gaps`) và ý tưởng giữ tiêu đề cha ngoài thân (`titles_context`). Không nên mượn: chọn phương pháp theo điểm xấp xỉ mà không có nhãn vàng độc lập.
Tên "adaptive" trong repo = (1) model chọn regex theo tài liệu (`paper/splitters.py:553-554`), (2) chọn phương pháp theo điểm (`analysis.py:167-292`). Không có bộ cắt nào tự thích ứng trong lúc cắt.

### 2.3 ID phụ mà `answer` làm mẫu vật tốt (ngắn)

- **0.2 / 1.5** — `0013_llm_temperature.sql`: nhiễu 4,3 % lớn hơn phần lớn thay đổi muốn đo, "làm hỏng cây thước"; lùi lại bằng `DELETE` khoá (`:17-20`).
- **1.4** — thứ tự prompt quyết định kinh tế: khối ổn định đứng đầu (`flow.go:683-689`), chunk của đường truy xuất dời sang lượt user để không vỡ tiền tố cache (`:361-364`, `:401-406`); cache key băm cả `MaxTokens` và khung prompt lấy từ chính builder (`flow/cache.go:57-70`). Số của chủ repo: rag chỉ đạt cache 21–50 % khi chunk nằm trong system (`flow.go:403-405`).
- **1.2 / 6.2** — giá có 4 khoản + bậc ngữ cảnh dài; "không khai giá" ≠ 0 đồng (`flow/ports.go:161-209`, `store/pricing.go:91-117`).
- **2.6** — `Persist` một round-trip một giao dịch, `ON CONFLICT DO NOTHING`, tin bot cách 1 µs để thứ tự toàn phần mà không cần Sort (`room.go:70-118`, `:92-105`); retry cùng `message_id` trả nguyên câu đã lưu, không gọi model (`flow.go:251-268`); giới hạn nói thẳng: "retry tới khi lượt đầu còn chờ model thì vẫn gọi model lần hai" (`WORKFLOW.md:277-278`).
- **6.4** — SSRF: ghim IP đã duyệt lúc connect, kiểm lại mọi bước redirect, trần byte đo SAU giải nén theo mẩu 16 KiB (bom gzip nở 67 MB trước kiểm trần, đo thật) (`fetcher.py:1-32`, `:221-247`, `:313-343`).

### 2.4 `answer` có dính 10 lỗi ragbot (mục E danh mục) không?

| # | lỗi ragbot | `answer` | bằng chứng |
|---|---|---|---|
| 1 | đường tắt sinh "đoạn giả" điểm 1.0 | **Không.** Fulltext để `Score = 0` và ghi rõ "0 là không xếp hạng, không phải không liên quan" | `domain.go:55-58`, `flow.go:327` |
| 2 | dọn rác làm mất header bảng | **Từng có, đã vá; còn lỗ ở dòng không số.** Luật không động `|` và `#`; dòng không chữ số vẫn bị xoá | `pipeline.py:54-57`, `:362-367`; `chunk_audit.py:177-191` |
| 3 | lọc quyền không có tác dụng | **Chưa chứng minh có tác dụng.** RLS đúng thiết kế nhưng không kiểm vai lúc khởi động và "chưa có test chứng minh nó chặn thật"; tenant từ payload là quyết định có chủ đích | `store.go:393-432`, `VERIFY_PLAN.md:79`, `WORKFLOW.md:140-172` |
| 4 | RAGAS chấm trên ngữ cảnh vàng | **Không.** Thước đo lấy từ đường đang phục vụ (`chi_tim_kiem`). Nhưng chưa có thước Recall@k | `options.go:10-18`, `VERIFY_PLAN.md:60` |
| 5 | đổi chiều embedding thì vector thành NULL | **Chiều: không.** `NOT NULL`, kiểm chiều hai phía. **Model đổi mà cùng chiều: có thể.** Go không đọc `embed_model`; hai biến env độc lập | `0001:40`, `pipeline.py:385-402`, `jina.go:119-128`; `app.go:72`, `settings.py:89` |
| 6 | lời chào bị xếp chitchat nên mất tài liệu | **Không** (không có phân loại). Đổi lại lời chào vẫn đi truy hồi và nhận top-20 | `WORKFLOW.md:61-66`, `flow.go:304-307` |
| 7 | hai thang điểm dùng chung một ngưỡng | **Không**, vì RRF theo hạng và không có ngưỡng điểm nào. Cái giá: không có cổng "biết im" bằng mã | `store.go:318-323` |
| 8 | đoạn bị nén mất đuôi | **Không.** Cắt dòng → câu → từ; không cắt nổi thì lỗi `input`; C1 kiểm mọi dòng có trong chunk | `chunker.py:215-246`, `chunk_audit.py:148-153` |
| 9 | không nhận số kiểu Việt ("1tr499", "799k") | **Dính ở đường retrieval** `[SUY RA]`: không chuẩn hoá ở nạp lẫn hỏi; chỉ `normalizeQuestion` cho khoá cache | `store.go:296-297`, `writer.py:134`, `flow/cache.go:78-82` |
| 10 | fail-open: lỗi thì guard trả rỗng, chữ tới tay người dùng | **Hạ tầng: fail-closed** (nhúng hỏng, đọc lịch sử hỏng, `max_tokens`, 200 rỗng đều thành lỗi có nhãn). **Nhưng không có guard nội dung nào để fail**: chữ model sinh ra đi thẳng tới khách | `retriever.go:40-46`, `flow.go:246-247`, `adapter.go:64-76` |

Kết quả: sạch 1, 6, 7, 8; 4 sạch về thiết kế, thiếu về đo; 2, 5, 9 dính một phần; 3 và 10 là hai chỗ đáng lo nhất (3 vì vai DB, 10 vì không có lớp kiểm).

---

## 3. Luồng chính (một lượt `POST /v1/answer`)

`[ĐỌC]`. Đánh dấu: **DB** = một giao dịch tenant (`inTenant`, `store.go:36-43`) hoặc một batch; **NET-EMB** = HTTP tới nhà cung cấp nhúng; **NET-LLM** = HTTP tới nhà cung cấp model.

1. `api.go:80` route → `answer` `:157` → `serve` `:175`. Đọc JSON ≤ 64 KiB (`:53`, `:166`, `:176`), `requiredMissing` đủ 7 khoá (`:345-357`), parse UUID (`:195`), cổng cờ `bypass_cache` / `chi_tim_kiem` (`:202-212`).
2. `FindBot` `api.go:214` → `store.go:46` — **DB**.
3. `Answerer.Answer` `flow.go:159`: kiểm `system_prompt`, `oos_answer_template` (`:202-207`).
4. `corpus_measure` `:209` → `store.go:104` — **DB** (đếm cả `document_chunks` lẫn `documents`, `:120-130`).
5. `Select` `:222` → `strategy.go:137` (không I/O).
6. `history_read` `:240` → `room.go:29` — **DB**.
7. Phát lại nếu cùng `message_id` (`:256-268`, `savedAnswer` `:576`).
8. Khoá cache `:276` → `cache.go:48`; `cache_get` `:279` → `store/cache.go:26` — **DB**, chỉ khi room chưa có lịch sử (`:277`).
9. `query = followUpQuery(...)` nếu đường retrieval (`:304-307`).
10. `gather` `:312`:
    - fulltext: `Fulltext.Gather` `strategy.go:64` → `ReadRaw` `store.go:193` — **DB** (nếu rỗng: `ReadAll` `:222` — **DB**, kèm WARN `strategy.go:96-102`);
    - retrieval: `Retrieval.Gather` `strategy.go:122` → `HybridRetriever.Search` `retriever.go:35` → `EmbedQuery` `jina.go:67` — **NET-EMB** → `BaoNhung` `retriever.go:64` → `HybridSearch` `store.go:270` — **DB**.
11. `len(chunks) == 0` → lỗi (`:318-323`). `chi_tim_kiem` thì trả luôn (`:341-359`).
12. `prompt_build` `:372`: `escapeFrame(question)` (`:379`), `BuildSystem` (`:696`), `buildUser` (`:714`), `promptHistory` cắt tin cũ vượt 24.000 ký tự (`:611-628`). Không I/O.
13. `model_call` `:396` → `llm.Adapter.Complete` `adapter.go:26` → `Client.Complete` `client.go:114` — **NET-LLM** (tối đa 2 lần: thử lại 1 lần sau 500 ms với lỗi mạng và 5xx, không thử lại 4xx: `client.go:117-134`), hoặc bộ chuyển đổi nhà cung cấp thứ hai `gemini.go:115`.
14. Tính tiền `flow.go:420-444` (`PriceBook.Lookup` có thể nạp lại bảng giá mỗi 60 s — **DB**, `store/pricing.go:96-102`).
15. `Cache.Put` `:455` → `store/cache.go:63` — **DB** (lỗi chỉ WARN).
16. `record` → `persist` `:461` → `room.go:70` — **DB** (một batch, một giao dịch ngầm). Lỗi chỉ ERROR log, không hỏng lượt (`:553-558`).
17. `logEnd` `api.go:170`, `:271-300`: đúng MỘT dòng log mọi lối ra.

Đếm (từ đọc, chưa đo ms): đường fulltext không trúng cache dùng ~6 lần mở giao dịch tenant + 1 batch ghi + 1 lời gọi NET-LLM; đường retrieval thêm 1 NET-EMB và thay `ReadRaw` bằng `HybridSearch`. Nếu mỗi `inTenant` là BEGIN + `set_config` + truy vấn + COMMIT thì số round-trip tới DB không nhỏ `[SUY RA]`, chưa đo ms. Chủ repo đã đo toàn mã cục bộ 16 ms trên 18.784 ms wall (`WORKFLOW.md:61-63`, số của chủ repo), nên bài học của họ là đếm lời gọi **ngoài** trước.

---

## 4. Bài lab đề xuất (thấp → cao)

Mỗi bài: đề nêu hành vi, không nêu cơ chế.

**L1 — Thứ tự kết quả không được đổi giữa hai lần chạy** (ID 3.5)
- Đề: cho hai bảng xếp hạng (vector và từ khoá) có nhiều chunk hoà điểm. Gọi truy hồi 10 lần trên cùng dữ liệu (kể cả sau khi nạp lại); danh sách trả về phải GIỐNG NHAU từng phần tử, từng thứ tự.
- Phép phá: bỏ tiêu chí phụ khỏi `row_number()` trong CTE, giữ ở `ORDER BY` cuối; test phải đỏ. Số quan sát của chủ repo: 8 thứ tự khác nhau / 10 lần.
- Đáp án: `store/store.go:284-288`, `:300-301`, `:324`; `VERIFY_PLAN.md:379-389` (tên test `TestHoaDiemTrongWindowKhongPhuThuocThuTuVatLy`, cần DB; tôi không chạy).

**L2 — Vector đi vào cột phải đúng dạng** (ID 0.5, 3.4)
- Đề: truy hồi vector qua Postgres bằng Go phải lấy được đúng đoạn gần nhất cho một câu hỏi mẫu; vector sai chiều phải bị chặn bằng lỗi nói rõ vì sao, không trả rỗng.
- Phép phá: (a) đổi dạng chuỗi vector từ `[…]` sang `{…}` → pgvector từ chối (22P02); (b) đưa vector 768 chiều vào cột 1024 → phải ra lỗi nhãn `code`.
- Đáp án: `store.go:434-453`; `embed/jina.go:119-128`; `VERIFY_PLAN.md:294`.

**L3 — Cắt bảng không mất header, không mất hàng** (ID 3.2)
- Đề: nạp một CSV bảng giá 60 hàng, chunk ~900 ký tự. Mọi chunk bảng còn header và dòng phân cách; mỗi hàng dữ liệu nằm ĐÚNG một chunk; thứ tự giữ nguyên.
- Phép phá: (a) sửa chunker để không lặp header ở nhóm hàng thứ hai → cổng phải đỏ (C3 "hàng bảng không kèm header"); (b) cho `clean_text` xoá dòng bắt đầu bằng `|` lặp → phải đỏ (C1 mất hàng).
- Đáp án: `chunker.py:165-186`; `chunk_audit.py:96-103`, `:117-144`; `pipeline.py:345-367`. Bài phụ: viết 3 dòng "Còn hàng" lặp, chạy `clean_text`, xem cổng có đỏ không (xem N1, thuộc "mới nghi", chưa chứng minh).

**L4 — Chọn tốt nhất và chấm có đúng không** (ID 3.2, 3.8, 5.1) — dùng `adaptive-chunking`
- Đề: có K phương pháp cắt và N tài liệu. Viết lệnh chọn "phương pháp tốt nhất mỗi tài liệu" theo điểm tổng, rồi báo điểm của phương án chọn. Rồi tự trả lời: điểm đó có đo được độ hữu ích cho truy hồi không?
- Phép phá: thêm một phương pháp **cố ý tồi** (cắt ngẫu nhiên) vào tập ứng viên và chạy lại; điểm cột "best" tăng hoặc không giảm trong khi chất lượng truy hồi thật không đổi → chứng minh thiên lệch chọn. Rồi đo lại bằng Recall@k trên nhãn vàng viết tay độc lập với chỉ số.
- Đáp án: `analysis.py:294-327`, `:606-617`, `:680-686`; `replicate.py:84-92`, `:283-307`; `compute_metrics.py:96-100`; `metrics.py:294-296`.

**L5 — Biết im bằng mã** (ID 3.6, 4.3)
- Đề: 10 câu ngoài phạm vi trên đường retrieval. Đo tỉ lệ bot từ chối đúng khi (a) luôn đưa top-20 và (b) khi có ngưỡng điểm xếp lại: nếu đoạn đầu dưới ngưỡng thì không gọi model. Báo tiền model đã tiết kiệm.
- Phép phá: (i) xoá `oos_answer_template` khỏi prompt, model tự nghĩ cách từ chối (đã gặp thật: hỏi số tài khoản, nhận bảng giá); (ii) hạ ngưỡng về 0, ca âm phải đỏ.
- Đáp án: `answer/internal/flow/flow.go:35-39`, `:205-207`, `:318-323` (mặt "model quyết"); EAIS `intelligence/rag/semantic.go:45-51`, `:205-215`, `rag.go:103-104`, `:804` (mặt "mã quyết").

**L6 — Bot nhỏ cạnh bot lớn trên chỉ mục gần đúng** (ID 3.4, 3.6) — đang ở diện nghi, chưa chứng minh
- Đề: hai bot cùng bảng `document_chunks`, một bot 50 chunk, một bot 50.000 chunk. Với câu hỏi của bot nhỏ, truy hồi dense phải trả đủ k đoạn và đúng đoạn đích. Đo số dòng thật trả về.
- Phép phá: bật/tắt `hnsw.iterative_scan` và `ef_search`; so `EXPLAIN (ANALYZE)` xem có dùng index HNSW không.
- Đáp án: `store.go:283-288` (câu SQL), `0001:47-48` (index); `VERIFY_PLAN.md:301-303` (tự nêu rủi ro). Cần PG + pgvector, dữ liệu giả.

**L7 — Mã chưa từng chạy** (ID 3.9, 5.6)
- Đề: dựng đường nhúng + hybrid với Retriever giả, đạt test xanh; rồi thay bằng DB + nhà cung cấp thật và ghi lại mọi lỗi lần chạy đầu.
- Phép phá: xoá một dòng nối (báo token nhúng lên đồng hồ của lượt) → test cũ vẫn xanh; viết test sao cho đỏ.
- Đáp án: `retriever.go:47-64`; `VERIFY_PLAN.md:289-298`, `:25-26`.

---

## 5. Điều danh mục đang thiếu hoặc nói sai (đối chiếu với mã đã đọc)

1. **0.3 và 1.4 chưa nói tới "nhét-trọn + prompt cache".** Danh mục 0.3: "nhét càng nhiều thì càng đắt, càng chậm". Số của chủ repo cho thấy với tiền tố cache được, 23.220 token nhét-trọn chạy 2.154 ms lượt sau, nhanh hơn đường truy xuất ~16.700 ms (`strategy.go:30-38`); hoà vốn ~23.090 token chứ không "luôn đắt hơn" (`0003:10-14`). Nên thêm vào 3.1 một mục "khi nào KHÔNG cần RAG" và vào 6.2 phép tính hoà vốn. Đây là phát hiện lớn nhất của `answer` mà danh mục bỏ sót. (Số của chủ repo, chưa tự chạy.)
2. **3.3 viết "BM25".** `answer` dùng `ts_rank_cd` trên `tsvector` cấu hình `simple` với OR-tsquery (`store.go:296-301`). Cần một mục "full-text của Postgres": `tsvector/tsquery`, AND vs OR (0/14 → 12/14), `quote_literal`, vì sao tách từ bẻ mã size, không `unaccent`. Người học Go/Postgres sẽ gặp đúng thứ này trước khi gặp BM25.
3. **3.4 thiếu "lọc + chỉ mục gần đúng".** Cần nói: HNSW là gần đúng, lọc đặt sau quét có thể làm thiếu k dòng; `iterative_scan`; tránh "lọc quyền trước khi chấm" tưởng là hiển nhiên khi dùng vector index (`VERIFY_PLAN.md:301-303`).
4. **3.5 thiếu hai ý:** (a) **tie-break** làm kết quả tất định (8 thứ tự / 10 lần), cần cho mọi phép đo vị trí (`VERIFY_PLAN.md:379-389`); (b) "rerank không chữa truy xuất trượt, chỉ xếp lại thứ đã lấy" và cách đặt **trigger đo được** trước khi mở cổng (`:210-232`, khớp với 6.3).
5. **3.8 thiếu cơ chế đo rẻ** — cờ dừng-sau-truy-hồi trên đúng đường phục vụ (`options.go:10-18`, `0014:11-14`) — và thiếu ba bẫy thấy ở `adaptive-chunking`: chọn-và-chấm cùng chỉ số (`analysis.py:249`, `:680-686`), vàng do chính bộ parse sinh (`parsing.py:429-442`), câu hỏi do model sinh từ đầu tài liệu + cùng model chấm (`rag_utils.py:428-433`, `replicate.py:697-780`). Hiện danh mục chỉ có bẫy "ngữ cảnh vàng" của ragbot.
6. **3.2 ghi: "baseline cắt cố định 512 thắng mọi cách cắt thích ứng (A4 §4, theo audit-v1)".** Trong mã của `adaptive-chunking` không có baseline 512: `grep 512 adaptive-chunking/src` ra 0 dòng. Các đối chứng trong bảng của repo là `page`, `sentence`, hai bản cắt đệ quy của thư viện phổ biến (`replicate.py:73-82`). Trên chính bảng giá trị bài báo, `our_recurs_1100` (90,68) và `page` (90,52) cách nhau 0,16 điểm (`replicate.py:498-500`). Câu của danh mục chỉ đúng nếu `audit-v1` chạy một lượt khác mà tôi không thấy; cần ghi nguồn lượt chạy, không nên để người học tin rằng repo này chứng minh điều đó. Tôi chưa mở `audit-v1`: chưa đối chiếu.
7. **Mục E (gốc chung) nói `answer`-kiểu hệ "thiếu T5 nên không thấy hỏng".** Với `answer` thì sai nửa: T5 theo nghĩa kỷ luật đo ống dẫn có đủ. Cái thiếu là **thước chất lượng truy hồi và thước độ đúng nội dung** (Recall@k, tỉ lệ từ chối đúng, kiểm số). Nên tách T5 thành "đo ống dẫn" và "đo chất lượng"; hai thứ không thay nhau.
8. **6.4 "tenant lấy từ token"** — `answer` chọn ngược có chủ đích và nêu cái giá (`WORKFLOW.md:140-172`). Danh mục nên trình bày thành **đánh đổi có điều kiện** ("tin payload chỉ khi mạng nội bộ; auth phải có TRƯỚC khi mở ra ngoài, không phải sau", `:168-172`), kèm lỗ `VerifySchema` không kiểm vai DB (`store.go:393-432`).
9. **Thiếu ý "ai chịu trách nhiệm chữ khách đọc".** `answer`: HALLU=0, app không viết/sửa chữ, chủ bot chịu qua prompt (`WORKFLOW.md:176-193`). EAIS: mã chịu qua Extractive + kiểm số. Đây là một quyết định kiến trúc (ADR) mà danh mục 1.3, 3.7, 6.1 chạm tới nhưng chưa nói thành lựa chọn.
10. **Tệp:dòng của danh mục là của commit `f24c0e9`; working tree `w-prov` đã lệch.** Ví dụ: `rrfK` danh mục `semantic.go:52`, working tree `:56`; `Retrieve` danh mục `rag.go:755-923`, working tree bắt đầu `:812`; `KeepPublished` `:526` → `:550`. Người học mở working tree sẽ thấy lệch; nên đính kèm lệnh `git grep` theo tên hàm thay vì số dòng.
11. **Ví dụ thật cho 1.3/0.2/3.7:** `1602000` bị đọc thành `1.600.000đ` ở một lượt không đổi gì (`0013:10-12`) — chủ dự án tự có sẵn ca cần "đúng khuôn ≠ đúng nghĩa" và "kiểm số" mà không phải mượn ví dụ ngoài.
12. **Doc lệch mã, trong chính `answer`:** `WORKFLOW.md:201-204` nói "câu hỏi hiện tại cũng không [escape]… Chỗ này chưa chặn"; mã `flow.go:372-379` đã `escapeFrame(question)` (grep xác nhận). `0004_answer_cache.sql:5-11,18` nói khoá cache là câu "đã phân giải"; mã băm câu thô (`flow/cache.go:20-31`). Hai chỗ này minh hoạ luật "mở tệp đọc, đừng tin tài liệu": ngay tài liệu của dự án tốt nhất cũng trôi khỏi mã.

---

## 6. Chưa đọc / không chắc, kèm cách kiểm

Chưa đọc (đúng phạm vi giao):
- 35 tệp `*_test.go` và 20 tệp test Python của `answer`; 7 tệp test của `adaptive-chunking`. Mọi chỗ tôi viết "test khoá X" là **lấy từ tài liệu**, không tự mở test. Kiểm: `go test -list '.*' ./...` và đọc tên.
- `answer/z-luannt-learn-ai-with-quan-ai.v0.md`, `.v1.md` (không yêu cầu).
- Thư mục `golden/`, `reports/`, `cmd/golden` mà tài liệu nhắc: **không có trong bản sao này**. Kiểm: `ls answer`.
- `adaptive-chunking/data/clair/` (dữ liệu), `docs/`, `README.md`, `LLM.md`.
- Mã EAIS: chỉ `grep` vài mốc để so; chưa đọc `rag.go` (1.483 dòng) hay `semantic.go` (400 dòng) trọn vẹn trong đợt này.

Không chắc (mới nghi, kèm cách kiểm; KHÔNG phải đã chứng minh):

| # | nghi | cách kiểm |
|---|---|---|
| N1 | `clean_text` xoá dòng lặp không số (vd "Còn hàng") mà không cổng nào đỏ (`pipeline.py:362-367`) | tạo văn bản có "Còn hàng" × 3 trong danh sách, chạy `clean_text`, rồi `audit_chunks(cleaned, chunks, parsed=parsed)`; xem C2 (chỉ dòng có số) có bắt không |
| N2 | dense + lọc bot trên HNSW trả thiếu k khi bảng lớn (`store.go:283-288`; chủ repo cũng nêu `VERIFY_PLAN.md:301-303`) | lab L6 |
| N3 | `followUpQuery` nối nguyên tin trước, không cắt; tin dán dài → nhúng nhận input quá giới hạn → 502 (`flow.go:591-598`, `jina.go:90-94`) | gửi tin 20.000 ký tự rồi hỏi tiếp trên bot retrieval |
| N4 | sparse không khớp "1tr499"/"799k" với "1.499.000đ" (`store.go:296-297`) | `SELECT to_tsquery('simple', '''1tr499''') @@ to_tsvector('simple','1.499.000đ')` |
| N5 | 'simple' không bỏ dấu: truy vấn không dấu trượt sparse | cùng cách, với "giao" và "giáo" |
| N6 | thiếu tham số loại tác vụ khi nhúng truy vấn/đoạn | đọc tài liệu API của nhà cung cấp nhúng bạn đang dùng |
| N7 | bot khai `fulltext` với corpus quá cửa sổ → 502 không nhãn (`strategy.go:141-155`) | đặt `knowledge_strategy='fulltext'` cho bot ~600.000 ký tự, dữ liệu giả |
| N8 | Go và Python nhúng bằng hai model khác nhau cùng 1024 chiều → lẫn không gian, không lỗi | đổi `ANSWER_EMBED_MODEL` một phía, so thứ hạng một câu hỏi mẫu |
| N9 | cột "best" thiên lệch lên theo cấu tạo (`analysis.py:680-686`); `block_integrity` = 1 khi chỉ 1 chunk (`metrics.py:294-296`, đã đọc thấy) | lab L4 |
| N10 | `find_chunks_start_and_end` dùng `rfind` trong cửa sổ hẹp: đoạn trùng chữ (boilerplate lặp) có thể được định vị nhầm, lệch mọi chỉ số theo vị trí (`postprocessing.py:100-126`) | tài liệu có hai đoạn giống hệt, kiểm offset |
| N11 | mọi con số ms/token/% trong tài liệu `answer` | tôi chưa tự chạy lệnh nào; muốn dùng phải chạy lại (ghi "chưa đo") |

---

Ngày viết: 05/11/2026. Chưa qua soát độc lập.
