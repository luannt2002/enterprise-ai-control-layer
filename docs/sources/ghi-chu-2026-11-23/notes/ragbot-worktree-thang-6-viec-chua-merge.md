# ragbot — 24 worktree tháng 6/2026: việc chưa merge và nhánh sao lưu

Ngày ghi: 19/11/2026. Người đo: agent đo chỉ-đọc (brief AUDIT-GIA-TRI-R9). Mọi số là số đã đo bằng lệnh. Số lấy từ tài liệu thì ghi "(theo <tệp>)".

## 1. Bối cảnh và cách đo

- 24 worktree ở `ragbot/.claude/worktrees/` (880.208.480 B, 81.760 tệp) có gitdir trỏ `/var/www/html/ragbot`. Thư mục đó **đã mất** (`ls` báo No such file or directory).
- Repo ragbot hiện tại chỉ có 4 commit, commit đầu ngày 14/07/2026:
  - `5e14085` 14/07 "first commit"
  - `c0a13cc` 14/07
  - `23d9006` 19/08 (HEAD, tritv_dev)
  - `f342a2d` 18/11 (nhánh `backup/20261118/tritv_dev`)
- Sổ "nhánh mắc kẹt" nằm ngay trong HEAD: `reports/APPENDIX_FULL_LEDGERS_20260714.md` §H.4 và `plans/260714-expert-gap-remediation/plan-v2.md` §3. Plan dặn "`git show <sha>` là lấy được", nhưng các sha đó không còn:
  - Lệnh: `git -C ragbot cat-file -t <sha>` với be94f58, cc9880c, 4b94c28, 5d6fb6d, 51c7d20, 548e1c5, dcdc55a.
  - Kết quả: `fatal: Not a valid object name` cho cả 7.
  - Vì vậy **các worktree là bản duy nhất còn lại** của 8 việc dưới đây. Code được giữ trên các nhánh `backup/20261119/wt-<tên worktree>` của remote ragbot.
- **Nhánh sao lưu chứa gì:** commit cha là `23d9006`, nhưng cây là ảnh chụp tháng 6 lọc theo `.gitignore` của worktree.
  - Không có `.claude/` (`.gitignore:64`) và không có `reports/happy_case_clone/` (`.gitignore:107` hoặc `:110`).
  - Có `z_luannt_*.txt` (không bị ignore).
  - Đã kiểm: 0 tệp agent sửa bị ignore. Lệnh `git -c core.excludesFile=<wt>/.gitignore check-ignore --no-index -v --stdin`; mẫu đối chứng `reports/happy_case_clone/xe-3.csv` thì bị bắt.
- **Cách tìm tệp agent đã sửa:** mtime lớn hơn giờ checkout cộng 90 giây (giờ checkout = mtime ở phân vị 90 của worktree). Danh sách tệp ở §2b, vì sau khi xoá worktree thì mtime mất.
- **Cách đo "HEAD đã có tới đâu" (x/y):**
  - y = số dòng agent thêm, dài ít nhất 20 ký tự sau khi bỏ khoảng trắng hai đầu. Lấy bằng difflib, so với bản cùng đường dẫn ở worktree nền.
  - x = số dòng trong y có nguyên văn trong tệp cùng đường dẫn ở `23d9006`.
  - Sau đó kiểm chéo bằng `git grep` tên hàm hoặc hằng (cột "HEAD có tới đâu").
  - Script đo không lưu lại. Lệnh tương đương ở §3; số có thể lệch vài dòng vì `diff` khác difflib.
- **Nền để diff là chính xác:** worktree nền được chọn cùng giờ checkout (hoặc cùng nền) và không sửa chung tệp nào. Đo `diff -rq` giữa 2 cây (bỏ cache): số tệp khác nhau **đúng bằng** tổng tệp hai agent đã sửa, tức ngoài tệp của 2 agent không tệp nào khác:
  - a98b4/a0fa71: 20 = 8+12
  - aeec8/a0fa71: 29 = 17+12
  - a63d8/a7de9: 53 = 29+24
  - a24be/a7de9: 34 = 10+24
  - a9cb0/a8e61: 14 = 7+7
  - aa030/wf_fa3c0391-4ec-2: 10 = 8+2

## 2. Tám việc chưa merge

Tên nhánh có tiền tố `backup/20261119/wt-`. Ví dụ `agent-a98b…` nghĩa là `backup/20261119/wt-agent-a98b47eb8ed705bb5`.

| # | nhánh (worktree) | nền để diff | mốc mtime | tệp | việc làm gì | HEAD `23d9006` có tới đâu | ưu tiên (plan-v2:170) | lưu ý |
|---|---|---|---|---|---|---|---|---|
| 1 | `agent-a98b47eb8ed705bb5` (sổ: cc9880c) | `agent-a0fa71ce3f08c42a8` | 2026-06-24 00:11:41 | 8 | RBAC cho các route ghi/xoá `/test_chat`: thêm `require_min_level_dep` trong `shared/rbac.py`, `Depends(require_min_level_dep(100))` ở router, test 229 dòng | 3/241. `git show 23d9006:src/ragbot/interfaces/http/routes/test_chat/<f>.py \| grep -c require_min_level` ra 0 ở document/chat/admin/bot_admin/monitoring_routes, 2 ở bot_insights. `git grep -l require_min_level_dep 23d9006` ra 0. `router.py:101` include test_chat không có dependencies | **1** (plan-v2:91 "Khôi phục cc9880c, đừng viết lại") | lỗ hổng vẫn mở ở HEAD |
| 2 | `agent-a24be5228e8b4b1ca` (sổ: 548e1c5) | `agent-a7de9273f7913ef58` | 2026-06-24 16:04:13 | 10 | Nối cột `entity_synonyms` (ghi khi insert, tìm OR trong `query_by_name_keyword`), vai cột Aliases, checker/normalizer, 4 tệp test, mục tài liệu trong `HAPPY_CASE_DOCUMENT_FORMAT.md` | 136/455. Migration `20260624_stats_index_entity_synonyms.py` **có** ở HEAD. `git grep -n entity_synonyms 23d9006 -- src` chỉ ra 3 dòng comment (`document_stats.py:198,320,714`); repo không ghi và không đọc cột này | **3** ("test cho migration đang chạy") | lệch nửa vời: schema đã ship, code và test thì chưa |
| 3 | `agent-a9cb02acde213990b` (sổ: dcdc55a) | `agent-a8e616354f7e56248` | 2026-06-30 23:25:38 | 7 | B-FORMAT: tách hàng bảng cho DOCX/PDF/HTML/XLSX qua `normalize_markdown_tables`, `split_structured_markdown_rows`, cờ `DEFAULT_INGEST_ROW_ATOMIC`, 2 test | 22/292. `git grep -l normalize_markdown_tables` và `split_structured_markdown_rows` trên src ra 0. HEAD chỉ có bản 8 dòng (theo APPENDIX §H.4: `7e8dd38`) | **4** | — |
| 4 | `agent-a7de9273f7913ef58` (sổ: be94f58) | `agent-a63d8bbc3a41831eb` | 2026-06-24 01:20:13 | 24 | 6 sửa ở tầng retrieval: `reranker_used` cho litellm reranker; miễn sàn điểm trong grade cho chunk `_safety_injected`; giới hạn song song fan-out ở retrieve; nối entity-fairness (`_merge_multi_query_chunks`); BM25 bỏ tài liệu đã xoá; cổng ngôn ngữ cho `segment_vi_compounds` ở pgvector. Kèm header DEAD-CODE cho `infrastructure/resilience/*` | 10/640. Chỉ BM25 `deleted_at IS NULL` có ở HEAD (đếm 1). `reranker_used` = 0, `_safety_injected` trong grade = 0, `_merge_multi_query_chunks` = 0, `RETRIEVE_FANOUT_CONCURRENCY` = 0, `ENTITY_FAIRNESS_ENABLED` = 0 | ngoài danh sách 170 | plan-v2:208 dặn "**KHÔNG merge gate của be94f58**" (cổng cho lời gọi sắp gỡ), và T2.3 định nghỉ hưu `test_bm25_symmetric_segment.py`. Nhưng HEAD vẫn còn 2 lời gọi `segment_vi_compounds(` trong `pgvector_store.py` |
| 5 | `agent-aeec8ebb27a838533` (sổ: 5d6fb6d) | `agent-a0fa71ce3f08c42a8` | 2026-06-24 00:12:22 | 17 | Gộp sổ token: `GET /metrics/usage/rollup` (gộp theo bot/workspace/tenant, kèm breakdown), `usage_rollup`, phát sổ LLM `_emit_llm_ledger`, `ledger_emitting_decorators.py`, alembic `20260624_token_ledger_rollup_indexes`, RBAC cho admin-metrics, 4 tệp test | 77/773. `_emit_llm_ledger`, `usage_rollup`, `ledger_emitting`, `metrics/usage/rollup` đều = 0 | ngoài danh sách 170 | có migration mới: phải xếp lại `down_revision` |
| 6 | `agent-a63d8bbc3a41831eb` (sổ: 51c7d20) | `agent-a7de9273f7913ef58` | 2026-06-24 01:19:56 | 29 | Chuỗi Block có kiểu từ 4 parser (`StructuredParserPort`, `shared/structured_blocks.py`); chunk theo block nguyên khối sau cờ (mặc định OFF); trần batch cho late-chunking (`DEFAULT_LATE_CHUNKING_MAX_CHUNKS = 500`, `_18_admin_all_tenants_analytics_.py:176` trên nhánh); truyền ngôn ngữ vào narrate; `get_pack` lùi về EN. Có báo cáo `reports/EXPERT_FIX_CHUNK_NARRATE_I18N_20260623.md` | 21/607. `StructuredParserPort`, `structured_blocks`, `ATOMIC_BLOCK_CHUNKING_ENABLED`, `LATE_CHUNKING_MAX_CHUNKS` đều = 0. Cũng = 0 ở mọi worktree tạo sau, tức chưa từng vào main cũ | ngoài danh sách 170 | "167 passed / 1595 passed" là lời agent tự khai (theo báo cáo trên nhánh), **CHUA-DO** |
| 7 | `agent-a8e616354f7e56248` | `agent-a9cb02acde213990b` | 2026-06-30 23:24:31 | 7 | B-SERIES: gom thực thể theo series nhận bằng hình dạng token (`group_entities_by_series`, `aggregate_by_series`, hằng `DEFAULT_STATS_SERIES_*`), dispatch trong query_graph, 2 test (1 test golden cần DB) | 34/410. Ba tên trên đều = 0 ở src. B-AGG đếm thì HEAD làm cách khác (`test_count_operation_dispatch.py`). `plans/20260701-analytical-consolidation/plan.md:26` ghi B-SERIES "❌ PENDING (1b)" | không có trong plan-v2 | sổ §H.4 không nhắc worktree này |
| 8 | `agent-aa03084434bb3c8b7` | `wf_fa3c0391-4ec-2` | 2026-06-30 18:36:31 | 8 | Xem trực quan pipeline ingest trong UI test: `GET /bots/{bot_id}/{channel_type}/documents/{document_id}/ingest-trace`, `POST /bots/{bot_id}/{channel_type}/chunks/metadata` (trần `DEFAULT_INGEST_TRACE_MAX_CHUNK_IDS=200`), `static/js/ingest-pipeline.js` + css, test 357 dòng | 8/656. `ingest-trace`, `chunk_metadata_lookup`, `ingest-pipeline.js` trên src/static/tests đều = 0; không tài liệu HEAD nào nhắc | thấp (UI test nội bộ) | không có trong sổ §H.4 |

### 2b. Danh sách tệp agent đã sửa (dùng cho `-- <danh sách tệp>`)

- **a98b4:** `src/ragbot/interfaces/http/router.py src/ragbot/interfaces/http/routes/chat_async.py src/ragbot/interfaces/http/routes/test_chat/bot_admin_routes.py src/ragbot/interfaces/http/routes/test_chat/chat_routes.py src/ragbot/interfaces/http/routes/test_chat/document_routes.py src/ragbot/interfaces/http/routes/test_chat/monitoring_routes.py src/ragbot/shared/rbac.py tests/unit/test_rbac_test_chat_destructive.py`
- **a24be:** `alembic/versions/20260624_stats_index_entity_synonyms.py docs/dev/HAPPY_CASE_DOCUMENT_FORMAT.md scripts/check_happy_case.py scripts/normalize_to_happy_case.py src/ragbot/infrastructure/repositories/stats_index_repository.py src/ragbot/shared/document_stats.py tests/unit/test_check_happy_case_unassigned_column.py tests/unit/test_document_stats_aliases.py tests/unit/test_normalize_header_rename.py tests/unit/test_stats_index_entity_synonyms.py`
- **a9cb0:** `src/ragbot/infrastructure/parser/docx_parser.py src/ragbot/infrastructure/parser/excel_openpyxl_parser.py src/ragbot/infrastructure/parser/kreuzberg_markdown_parser.py src/ragbot/shared/constants/_13_adapchunk_layer_1_ocr_parser.py src/ragbot/shared/tabular_markdown.py tests/unit/test_multiformat_table_row_split.py tests/unit/test_tabular_markdown_backward_compat_pin.py`
- **a7de9:** `src/ragbot/infrastructure/reranker/__init__.py src/ragbot/infrastructure/reranker/litellm_reranker.py src/ragbot/infrastructure/resilience/_base.py src/ragbot/infrastructure/resilience/db_circuit_breaker.py src/ragbot/infrastructure/resilience/failover_orchestrator.py src/ragbot/infrastructure/resilience/__init__.py src/ragbot/infrastructure/resilience/llm_circuit_breaker.py src/ragbot/infrastructure/resilience/null_circuit_breaker.py src/ragbot/infrastructure/resilience/redis_circuit_breaker.py src/ragbot/infrastructure/resilience/registry.py src/ragbot/infrastructure/retrieval_fallback/bm25_only_stage2.py src/ragbot/infrastructure/vector/pgvector_store.py src/ragbot/orchestration/nodes/grade.py src/ragbot/orchestration/nodes/rerank.py src/ragbot/orchestration/nodes/retrieve.py src/ragbot/shared/constants/_01_http_db_client_construction_.py src/ragbot/shared/constants/_03_language_packs_db_driven_pro.py tests/unit/test_bm25_only_stage2_soft_delete.py tests/unit/test_bm25_symmetric_segment.py tests/unit/test_grade_safety_injected_floor_exempt.py tests/unit/test_litellm_reranker_reranker_used.py tests/unit/test_pgvector_segment_language_gate.py tests/unit/test_retrieve_entity_fairness_wire.py tests/unit/test_retrieve_fanout_concurrency.py`
- **aeec8:** `alembic/versions/20260624_token_ledger_rollup_indexes.py src/ragbot/config/logging.py src/ragbot/infrastructure/embedding/jina_embedder.py src/ragbot/infrastructure/embedding/registry.py src/ragbot/infrastructure/llm/dynamic_litellm_router.py src/ragbot/infrastructure/repositories/token_ledger_analytics_repository.py src/ragbot/infrastructure/reranker/jina_reranker.py src/ragbot/infrastructure/reranker/registry.py src/ragbot/infrastructure/token_ledger/aux_usage.py src/ragbot/infrastructure/token_ledger/ledger_emitting_decorators.py src/ragbot/interfaces/http/routes/admin_metrics.py src/ragbot/interfaces/http/routes/test_chat/chat_routes.py src/ragbot/interfaces/workers/chat_worker/pipeline.py tests/unit/test_admin_metrics_rollup_rbac.py tests/unit/test_ledger_emitting_decorators.py tests/unit/test_token_ledger_emit_coverage.py tests/unit/test_token_ledger_rollup_repository.py`
- **a63d8:** `reports/EXPERT_FIX_CHUNK_NARRATE_I18N_20260623.md src/ragbot/application/ports/document_parser_port.py src/ragbot/application/ports/narrate_port.py src/ragbot/application/services/document_service/ingest_stages.py src/ragbot/application/services/document_service/ingest_stages_store.py src/ragbot/application/services/narrate_dispatch.py src/ragbot/application/services/narrate_service.py src/ragbot/infrastructure/chunking_strategy/__init__.py src/ragbot/infrastructure/narrate/llm_narrate.py src/ragbot/infrastructure/narrate/null_narrate.py src/ragbot/infrastructure/parser/docx_parser.py src/ragbot/infrastructure/parser/excel_openpyxl_parser.py src/ragbot/infrastructure/parser/google_sheets_parser.py src/ragbot/infrastructure/parser/kreuzberg_markdown_parser.py src/ragbot/interfaces/workers/document_worker.py src/ragbot/shared/constants/_00_app_env_taxonomy.py src/ragbot/shared/constants/_09_message_feedback_thumbs_verd.py src/ragbot/shared/constants/_18_admin_all_tenants_analytics_.py src/ragbot/shared/i18n.py src/ragbot/shared/late_chunking.py src/ragbot/shared/structured_blocks.py tests/unit/test_atomic_block_chunking_flag.py tests/unit/test_document_service_narrate_dispatch.py tests/unit/test_i18n_get_pack_fallback.py tests/unit/test_late_chunking_batch_ceiling.py tests/unit/test_narrate_language_threading.py tests/unit/test_narrate_then_embed.py tests/unit/test_structured_blocks.py tests/unit/test_structured_parser_blocks.py`
- **a8e61:** `src/ragbot/infrastructure/repositories/stats_index_repository.py src/ragbot/orchestration/query_graph.py src/ragbot/shared/constants/_21_streaming_upload_wb_2_p1_5.py src/ragbot/shared/document_stats.py src/ragbot/shared/query_range_parser.py tests/unit/test_stats_aggregate_count_golden.py tests/unit/test_stats_aggregate_count.py`
- **aa030:** `src/ragbot/interfaces/http/routes/test_chat/bot_admin_routes.py src/ragbot/interfaces/http/routes/test_chat/schemas.py src/ragbot/shared/constants/_17_260509_a1_pipeline_audit_6_c.py static/css/ingest-pipeline.css static/js/ingest-pipeline.js static/js/test-bot-detail-page.js static/test-bot-detail.html tests/unit/test_ingest_trace_endpoint.py`

## 3. Khôi phục một việc

```bash
git fetch origin 'refs/heads/backup/20261119/*:refs/remotes/backup/*'
# ví dụ việc 1 (RBAC): patch đúng phần agent đã làm
git diff backup/wt-agent-a0fa71ce3f08c42a8 backup/wt-agent-a98b47eb8ed705bb5 -- <danh sách tệp của a98b4 ở §2b> > rbac.patch
# đo lại x/y cho 1 tệp p (tương đương cách đo ở §1)
diff <(git show backup/wt-<nền>:$p) <(git show backup/wt-<việc>:$p) | sed -n 's/^> *//p' | sed 's/ *$//' | awk 'length>=20' | sort -u > /tmp/added
git show 23d9006:$p | sed 's/^ *//;s/ *$//' | sort -u > /tmp/head; comm -12 /tmp/added /tmp/head | wc -l
```

- **Phải có `-- <danh sách tệp>`.** Diff cả cây sẽ trộn việc của agent nền (đảo chiều) vào patch.
- **Patch KHÔNG áp sạch lên HEAD.** Nền là trạng thái 24–30/6, còn HEAD đã sửa tiếp các tệp đó. Ví dụ `query_graph.py`, `document_stats.py`, `stats_index_repository.py` bị sửa nhiều lần, có 7 patch vào cụm stats (theo APPENDIX phụ lục I). Phải chuyển tay từng hunk theo TDD.
- Tên hằng ở nền là tên cũ, đã đổi ở HEAD: `_13_adapchunk_layer_1_ocr_parser`→`_13_adapchunk_ocr_parser`, `_17_260509_a1_pipeline_audit_6_c`→`_17_pipeline_audit`, `_21_streaming_upload_wb_2_p1_5`→`_21_streaming_upload`.
- Migration của nhánh trỏ `down_revision` cũ; phải nối lại chuỗi.
- Áp được hay test xanh là **CHUA-DO** (lần đo này cấm chạy code). Cách kiểm: `git apply --check` sau khi port, rồi chạy pytest đúng các tệp test ở §2b.

## 4. Playbook "10 điểm đau RAG" (viết lại từ `.claude/commands/rag-painpoints.md`)

Bản gốc 7.466 B chỉ còn ở worktree. Nhánh sao lưu không có nó vì `.claude/` bị ignore. Cột "trạng thái" của bản gốc ghi ngày 24/6 nên **đã cũ**; dưới đây ghi trạng thái HEAD mà tôi đo được nếu có.

**Tư duy gốc:** tầng chunking không phải chỗ hỏng. Hỏng là bắt nó làm việc của tầng tiền xử lý. Phải ép mọi định dạng bẩn về một chuẩn "happy-case structured markdown" **trước** khi chunk. Rác vào thì bịa ra.

| # | điểm đau | triệu chứng | cách sửa chuẩn | chỗ kiểm trong ragbot |
|---|---|---|---|---|
| P1 | dữ liệu quá lớn, cắt quá nhỏ → OOM | sheet 224KB → 2643 chunk con → 27 batch embed → OOM khi tải đồng thời (theo bản gốc) | chặn cứng ở checker (422); map-reduce tách tệp lớn thành tài liệu con theo sheet/chương → mỗi cái một task stream; batch embed 16–32 | `MAX_DOCUMENT_CONTENT_CHARS` (`document_service/ingest_core.py`…), `shared/late_chunking.py`. Trần late-chunk A-I4 **chưa có ở HEAD** (việc 6) |
| P2 | mất cấu trúc bảng | Excel thành text phẳng, hàng mất header, không biết "500.000" thuộc cột nào | tuyến tính hoá từng hàng ("dòng 5: Tên=…, Giá=…") hoặc giữ bảng nguyên khối kèm chỉ mục stats `{name, price, category, aliases}` | `tabular_markdown.rows_to_structured_markdown`, `document_stats._column_roles`. B-FORMAT đầy đủ **chưa có** (việc 3) |
| P3 | định dạng lạ của chủ bot | dùng chữ đậm cỡ 14 thay heading, phát hiện block sai | hồ sơ theo tenant: luật meta theo bot trong DB (`heading_indicator`, `table_separator`), không dùng luật toàn cục | `shared/chunking/tenant_style.py` `apply_tenant_style` (có ở HEAD) |
| P4 | hàng xóm ồn (đa tenant) | tệp 50MB của bot A làm tệp 5KB của bot B chờ hàng giờ | hàng đợi ưu tiên (làn nhanh / làn tải nặng), autoscale worker, cô lập tài nguyên theo bot | một stream ingest duy nhất, 5 worker nhúng (theo bản gốc); ADR-W2-D8 ingest-fairness |
| P5 | rác vào → bịa ra | chunk xấu → embedding sai → rerank bỏ → LLM trả lời theo ngữ cảnh sai | chặn dữ liệu bẩn ở checker; HALLU=0 bằng bẫy từ chối + grounding | grounding judge; lỗi thật thường là **từ chối sai im lặng** (coverage), không phải bịa |
| P6 | ingest đồng bộ | người dùng chờ OCR/chunk/embed trong request rồi timeout | 2 bước: lưu thô → 202 → worker rút hàng đợi | `documents.py` trả 202 + outbox → `document_worker` |
| P7 | một parser cho mọi định dạng | ép OCR lên Excel, mất hàng/cột | parser riêng theo định dạng → MỘT markdown thống nhất | `parser/registry.py` + adapter theo định dạng |
| P8 | rơi im lặng dữ liệu ngoài phạm vi | cột không nhận ra bị dồn vào `attributes_json`, không cảnh báo, không tìm được | bất biến "không thể rơi im lặng": checker cảnh báo/từ chối mọi cột chưa map; normalizer đổi tên về chuẩn | `scripts/check_happy_case.py`, `scripts/normalize_to_happy_case.py`, `document_stats._extract_entity_from_row` |
| P9 | vai cột theo từ điển đóng | header lạ ("Mặt hàng", "Từ khoá") bắt sai; ví dụ sheet kho lấy "Tên kho" làm tên trước "Tên hàng" (theo bản gốc) | dò theo tầng: khớp đúng → chuỗi con → mờ → vị trí → báo UNKNOWN; `column_role_tokens[locale]` seed từ DB; thêm vai aliases/qty/unit/sku/tier | `document_stats._NAME_COL_TOKENS`, `_PRICE_COL_TOKENS`… (tập đóng). Vai Aliases chỉ có ở parser (việc 2) |
| P10 | retrieval phủ thiếu (từ chối sai im lặng) | kho có đáp án nhưng không lấy được hoặc không gom được → bot từ chối, hoặc chỉ 1 chunk tới LLM | tìm theo aliases (`entity_synonyms`); top_n theo intent; điền `entity_category` (lúc đó trống 152/163, theo bản gốc); miễn sàn grade cho chunk safety-net | `query_by_name_keyword` (HEAD chỉ OR theo `custom_vocabulary` synonyms của bot, `stats_index_repository.py:447,561-593`). Tìm theo `entity_synonyms` và miễn sàn grade **chưa có** (việc 2, việc 4) |

**Lăng kính đa ngôn ngữ:** token vai cột, định dạng số, prompt narrate, câu từ chối phải theo `language_packs[locale]`, không đóng cứng tiếng Việt. Bốn chỗ bản gốc chỉ ra: `document_stats` (token ưu tiên vi), `llm_narrate.py` (prompt VN), `i18n.get_pack` (lùi về VN), `pgvector_store` (segment cả câu hỏi tiếng Anh). Ba chỗ đầu thuộc việc 6, chỗ cuối thuộc việc 4; cả hai chưa merge.

**Cách dùng:**
1. Map câu hỏi hay vùng code vào P1–P10, kèm bằng chứng `file:line`.
2. Kiểm từng điểm ✅/🟡/🔴 bằng grep, không đoán.
3. Sửa đúng tầng, giữ domain-neutral, đa tenant, đa ngôn ngữ.
4. Ưu tiên điểm hại độ chính xác (T1); đo lại Coverage sau khi sửa.

## 5. Giá trị còn lại của ghi chú `z_luannt_*`

- Nguồn: `z_luannt_question.txt` 105.096 B (giống hệt ở 24 worktree, nên có mặt trên nhánh sao lưu) và `z_luannt_deubg.txt` bản 8.964 B (chỉ ở agent-a0e94, **không** có trên nhánh nào).
- `z_luannt_question.txt` tháng 6 **khác hẳn** tệp cùng tên ở `23d9006`: 0/821 dòng ý nghĩa (từ 20 ký tự) trùng.
- Bản deubg 6.463 B (ở 23 worktree) là prompt gom migration; việc này đã xong (HEAD có `alembic/_archive_pre_squash_20260618/` và `alembic/squashed_baseline.sql`).

**Hai lỗi thực địa** (bot dịch vụ, tháng 6, theo `z_luannt_question.txt`):

1. **Liệt kê thiếu.** Hỏi "nhóm X có bao nhiêu loại" thì bot trả 1 trong khi kho có 4 (dòng 7).
   - Nghi điểm trong notes: top-K = 5; chunk theo từng mục; `mmr_dedup` coi là trùng; grade (CRAG) lọc quá tay; intent bị phân loại thành factoid nên bỏ qua rewrite/multi-query.
   - Cách kiểm trong notes: bật debug, đếm chunk sau retrieve → rerank → mmr_dedup → grade.
   - Đã xử lý ở HEAD: B-AGG đếm bằng `COUNT(*)` (`tests/unit/test_count_operation_dispatch.py`). B-SERIES vẫn PENDING (việc 7).
2. **"chi tiết" nhảy sang dịch vụ khác.** Turn trước hỏi dịch vụ A, turn sau hỏi "chi tiết" thì bot trả lời dịch vụ B (dòng 26).
   - Nghi điểm: câu ngắn đi thẳng vào vector search mà không viết lại theo lịch sử. Cổng condense mặc định 6 lượt (dòng 400) trong khi history giữ 5 tin (dòng 1054), nên condense bị bỏ qua (dòng 637). Khoá L2 semantic cache có thể không có conversation/connect_id (dòng 262, 661).
   - HEAD hiện tại (đo): `DEFAULT_CONDENSE_MIN_HISTORY_TURNS = 2` (`_10_rbac.py:227`), `DEFAULT_CONDENSE_HISTORY_LIMIT = 6` (`_00_app_env_taxonomy.py:148`). Giá trị DB đang chạy là **CHUA-DO** (đọc `system_config`).
   - Khoá cache có scope theo conversation hay không: **CHUA-DO**. Cách kiểm: đọc hàm dựng khoá semantic cache trong `infrastructure/cache/` và test liên quan.

**Bốn bộ test đề xuất** (theo notes, dòng 764–805):
1. Coref nhiều lượt: A → B → "chi tiết" thì phải retrieve về B. Biến thể: "thêm", "còn gì nữa", "cái đầu tiên", "cái rẻ hơn".
2. Hồi quy số chunk: câu liệt kê phải có `retrieve_count` ≥ số mục trong kho; log số chunk ở từng chặng, fail nếu rơi quá X%.
3. Tách retrieval: đưa query thẳng vào hybrid_search, assert golden `chunk_id` nằm trong top-K. Mục đích là phân biệt "retrieval trượt" với "LLM lười".
4. Đúng khoá cache: 2 `connect_id`, cùng câu "chi tiết" nhưng lịch sử khác, thì phải ra 2 câu trả lời khác nhau.
- HEAD có `tests/integration/test_multiturn_dialogue.py` và `tests/unit/orchestration/test_condense_rewrite_multi_turn.py` (gần bộ 1). Bộ 2–4 tìm theo tên tệp ra 0. Chưa đọc nội dung, nên "thiếu" là **CHUA-DO**. Cách kiểm: `git grep -n -E "retrieve_count|golden.*chunk_id|connect_id.*cache" 23d9006 -- tests`.

**Bài học biến thể quy cách** (bản deubg của a0e94, test bot ngày 23/6):
- Sheet gốc có một cột "question" chứa danh sách biến thể ghi kích thước sản phẩm, cách nhau bằng dấu phẩy (có/không "/", "R", "-", dấu cách).
- Trong bản ghi test: hỏi theo một kiểu ghi thì bot ra đúng (1 chunk stats, score 1,000); hỏi theo kiểu ghi khác thì bot lấy sai chunk (1 chunk, score 0,049). Đoạn chat ghi lại một sản phẩm tìm không ra.
- Nguyên nhân theo tài liệu: cột biến thể không phải vai cột được nhận nên bị dồn vào thuộc tính, không tìm được (theo P8/P9 ở §4 và dòng "Synonym-export" trong `docs/dev/HAPPY_CASE_DOCUMENT_FORMAT.md` ở HEAD).
- Hướng sửa đã chọn: vai cột Aliases → cột `entity_synonyms` có index trigram → `query_by_name_keyword` OR thêm cột này. Ở HEAD việc này mới xong phần schema và parser (việc 2).

## 6. Ý từ `agent-a0fa71ce3f08c42a8`: unit test tĩnh cho FORCE RLS

- **Vì sao cần:** test RLS ở HEAD là integration, cần DB (`tests/integration/test_rls_cross_tenant.py`, `test_rls_tenant_isolation.py`). Một bảng ENABLE mà không FORCE RLS, hoặc policy thiếu `, true` trong `current_setting('app.tenant_id', true)`, sẽ lọt CI khi không có DB.
- **Ý:** một unit test không cần DB.
  - Đọc `alembic/squashed_baseline.sql` cộng mọi tệp `alembic/versions/*.py`.
  - Với từng bảng tenant (lúc đó là 21 bảng, theo docstring test gốc), assert có `FORCE ROW LEVEL SECURITY`, có policy `tenant_isolation`, và predicate dùng dạng missing-ok.
  - Bản 164 dòng có trên nhánh: `tests/unit/test_rls_policy_force_coverage.py` (`backup/20261119/wt-agent-a0fa71ce3f08c42a8`).
- Ca thật lúc đó: `document_service_index` thiếu cả hai. HEAD đã sửa bằng `alembic/versions/20260626_rls_missing_ok_setting.py:79` (`FORCE ROW LEVEL SECURITY`).

## 7. Mười sáu worktree BO (đã có ở HEAD hoặc bị thay thế)

x/y = số dòng thêm có ở tệp cùng đường dẫn ở `23d9006` / tổng số dòng thêm (cách đo ở §1).

| worktree | việc | x/y | ghi chú |
|---|---|---|---|
| agent-a0e94eaf9224e9633 | model mặc định theo mục đích (alembic `20260630_canonical_default_model_per_purpose`) | 214/217 | nền của nó có bản `rag-painpoints.md` mới nhất (§4) |
| agent-a494a3facac6db249 | ingest lỗi embed không để lại bản ghi mồ côi | 203/203 | |
| agent-adf4abcf3101cd5cd | model_resolver lùi về system_config | 379/379 | |
| agent-af42ada8fa2307938 | quan sát lỗi gọi bên ngoài (litellm router, zeroentropy) | 162/162 | |
| agent-a0fa71ce3f08c42a8 | chặn IDOR khi ghi trên 4 repo + RLS FORCE | 236/628 | **nhánh nền.** IDOR đã có (test cùng hash `ee1d3d52` với HEAD; sổ §H.4 ghi "MẤT" là cũ); RLS thay bằng migration 20260626; ý ở §6 |
| wf_010411a2-303-1 | RLS missing_ok + conversation_state + test cô lập | 361/361 | |
| wf_010411a2-303-2 | structured_output_helper | 400/402 | |
| wf_010411a2-303-3 | history_reconcile đa kênh | 277/277 | |
| wf_1b986f6a-ee6-1 | document_stats late-binding + canary ingest nhiều bot | 468/491 | |
| wf_1b986f6a-ee6-2 | seed luật chống bịa + grounding fail-closed | 354/354 | |
| wf_1b986f6a-ee6-3 | xoá tài liệu thì xoá stats (ING-7) | 309/397 | chỉ thiếu `test_stats_index_serving_filter_deleted.py` (85 dòng); code mà nó kiểm có ở HEAD (40/41) |
| wf_8b1f25be-baf-1 | seed prompt VLM caption | 124/127 | |
| wf_8b1f25be-baf-2 | cho phép bỏ qua rate-limit khi loadtest | 169/169 | |
| wf_8b1f25be-baf-3 | chống SSRF lúc giao callback | 101/121 | phần còn lại là sửa vặt trong test |
| wf_fa3c0391-4ec-1 | bộ cấu trúc theo locale | 15/509 | HEAD viết lại với tên khác (`_25_locale_structure_packs.py`, `DEFAULT_STATS_DISCOURSE_OPENERS_BY_LANG`…) |
| wf_fa3c0391-4ec-2 | cổng phủ chunk `coverage.py` (263 dòng) | 395/407 | **nhánh nền**; HEAD có bản 255 dòng |

**Phần nền chung** (nội dung có ở ≥22 worktree, 223 nội dung) cũng là BO:
- 194 tệp còn ở HEAD có tổng 62.754 dòng tháng 6; chỉ 2.378 dòng (3,8%) vắng ở HEAD, và HEAD thêm 11.526 dòng.
- `query_router/*` bị xoá có chủ đích (`plans/20260703-query-flow-bestpractice/plan.md:73-76`).

## 8. Sáu CSV `reports/happy_case_clone` (dữ liệu tenant, chỉ mô tả)

- **Chỗ ở:** `reports/happy_case_clone/` trong 23 worktree (giống hệt nhau; a0e94 không có). Thư mục này bị ignore nên **không có trên nhánh sao lưu**: xoá worktree là mất.
- **Nguồn:** tài liệu thật trong DB tenant (theo `MANIFEST.md` cùng thư mục). DB đó còn hay không là **CHUA-DO**.
- **So với bản chuẩn hoá trên đĩa:** `ragbot/reports/happy_case_clone/canonical/` (gitignore) có bản đã chuẩn hoá cùng tên, nhưng 0 dòng trùng nguyên văn. So số liệu bằng các chuỗi 6 chữ số (cho phép một dấu chấm ở giữa), đếm số giá trị khác nhau:

| tệp | B / dòng (thô) | dòng canonical | khác bản canonical thế nào |
|---|---|---|---|
| spa-1.csv | 814 / 18 | 20 | thô: cột dịch vụ, giá lẻ, nhiều cột giá gói; canonical: dòng nhóm `##` + Tên/Nhóm/Giá/Giá combo. Cùng 7/7 con số |
| spa-2.csv | 5.640 / 92 | 62 | thô có hàng tiêu đề và cột STT; canonical: dòng nhóm + Tên/Nhóm/Giá. Cùng 27/27 con số |
| spa-3.csv | 387 / 12 | 14 | thô: STT, vùng, giá lẻ, giá combo; canonical: dòng nhóm `##` + Tên/Nhóm/Giá/Giá combo. Cùng 15/15 con số |
| xe-1.csv | 53.674 / 212 | 209 | thô là tồn kho với header 2 tầng, hàng nhóm "Tên kho : … (N)", nhiều cột ảnh (link); canonical là Tên/Nhóm/Mã/Kho/Aliases. Con số: 3 so với 89, trùng 0 |
| xe-2.csv | 2.715 / 65 | 63 | thô là phiếu hàng về, header song ngữ (có tiếng Trung); canonical là Tên/Nhóm/Ngày về/Aliases. Con số: 0 so với 42 |
| xe-3.csv | 244.292 / 173 | 173 | thô có Tên/Giá/Mã/Số lượng/Ngày/Ảnh/Aliases; canonical bỏ Mã/SL/Ngày/Ảnh, thêm Nhóm. Cùng 184/184 con số |

- **Giá trị:** fixture "định dạng bẩn có thật" cho parser. Có link ảnh riêng tư, là nội dung tenant, không đưa lên git.
- Tổng 307.522 B. **Chủ máy tự quyết giữ hay bỏ.**
