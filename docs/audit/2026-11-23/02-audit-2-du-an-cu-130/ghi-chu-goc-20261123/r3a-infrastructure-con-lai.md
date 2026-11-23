# R3a — ragbot: các tệp `infrastructure/` chưa ai đọc (23/11/2026)

**Phạm vi.** 136 tệp liệt kê ở `ghi-chu-goc-20261123/danh-sach/r3a.txt` (20.916 dòng), toàn bộ dưới `ragbot/src/ragbot/infrastructure/`. Đã đọc trước mục 0, 3, 5 của `PHAN-TICH-SAU-2-DU-AN-20261123.md`, ghi chú R1, R2 và bảng thành phần của `~/application/notes/ai-doanh-nghiep-tier-dac-ta.md`. Lỗi đã có mã (H5, H10, H12, H14, M23, M27, M34, R-10, R-S2…) chỉ được trỏ tới bằng mã; mục 3 chỉ ghi điều **mới**, hoặc ghi rõ là xác nhận hay bác.

**Quy ước đường dẫn** (giống PHAN-TICH):
- đường dẫn không có tiền tố nằm dưới `src/ragbot/`;
- `DS/` = `application/services/document_service/`;
- `alembic/`, `tests/` tính từ gốc repo `ragbot/`.

**Nhãn.**
- **[đã đọc]**: đã mở đúng các dòng đó trong lượt này.
- **[mới nghi]**: chưa đủ bằng chứng trong code; luôn kèm cách kiểm.
- **[trích]**: dựa vào tài liệu chính chủ của thư viện/CSDL, chưa chạy.
- **CHƯA ĐO**: cần DB, env hoặc chạy app thật.

**Chỉ đọc.** Lệnh dùng: `grep`, `sed -n`, `cat`, `awk`, `find`, `sha256sum`. Không chạy Python, test hay app. Vân tay 136 tệp trong danh sách: `7f2eadef…dd6c69`; vân tay toàn bộ `*.py` trong `src/` (bỏ `_external_refs`): `ce516d7b…8f0459`. Hai giá trị đo lúc 12:09:17 và đo lại lúc 12:28:20 trùng nhau; `find .. -newermt '2026-11-23 12:09'` ra 0 tệp.

**Sự cố quy trình (tự báo).** Ở bước dò nơi import, tôi lỡ ghi kết quả ra một tệp nháp `importers.txt` trong scratchpad của phiên, rồi đọc và xoá ngay. Làm vậy là trái luật "không tạo tệp nháp", dù tệp nằm ngoài repo. Repo không bị chạm (xem vân tay ở trên).

Lệnh tái lập mẫu:
```
cd ragbot/src/ragbot
grep -n 'ensure_affordable' interfaces/workers/chat_worker/pipeline.py application/services/token_budget.py
grep -n 'attach_feedback_by_message' application/use_cases/give_feedback.py infrastructure/repositories/request_log_repository.py
grep -rn 'record_usage(' --include=*.py . ../../tests
grep -n 'source_validator' bootstrap.py interfaces/workers/document_worker.py
sed -n 49,61p infrastructure/guardrails/_default_patterns.py
```

---

## 0. Tóm tắt: các phát hiện mới đáng sửa trước

1. **Worker `/chat` gần như luôn báo "hết hạn mức".**
   - Chỗ gọi `budget.ensure_affordable(record_tenant_id=…)` (`interfaces/workers/chat_worker/pipeline.py:382`) thiếu tham số bắt buộc `estimated_tokens` (`application/services/token_budget.py:15-19`).
   - Hệ quả: `TypeError` bị `except Exception` nuốt, job bị đánh `failed` với mã `QUOTA_EXCEEDED` (`:383-394`).
   - Lỗi xảy ra với mọi bot có `bypass_token_limit=False`, tức là giá trị mặc định (`infrastructure/db/models.py:199`).
   - Song song đó, hạn mức tenant ở bảng `quota` không bao giờ tăng, vì `record_usage` không có nơi gọi nào (N01, N02).
2. **Phản hồi 👍/👎 của người dùng không bao giờ được lưu.**
   - `GiveFeedbackUseCase` truyền `tenant_id=` (`application/use_cases/give_feedback.py:45-46`), trong khi repo nhận `record_tenant_id` (`infrastructure/repositories/request_log_repository.py:393-401`).
   - `TypeError` bị nuốt thành một dòng warning. Mọi `POST /feedback` trả `ok:true` nhưng dữ liệu bị bỏ (N03).
3. **Xoá theo GDPR là giả.**
   - `scrub_pii_for_conversation` chỉ đếm (`request_log_repository.py:242-274`), nhưng route vẫn ghi audit "đã scrub N dòng".
   - `chat_histories` (tin gốc của khách + `served_chunks`) không có cột tenant, không có `deleted_at`, không có RLS, và không đường xoá nào chạm tới.
   - `history_reconcile` tiếp tục đưa nội dung "đã xoá" vào ngữ cảnh LLM (N05).
4. **Allow-list nguồn (chống PoisonedRAG) chưa bao giờ chạy.**
   - Container không có provider `source_validator`, nên worker truyền `None` vào và bước kiểm thoát ngay (N06).
   - Kể cả khi được nối, validator vẫn lách được bằng tiền tố `https://docs.example.com@127.0.0.1/`. Lỗi này nặng hơn H5.
5. **Lớp guardrail regex vừa chặn oan vừa tắt âm thầm.**
   - Luật `prompt_injection` có nhánh `DAN`, không ràng biên từ và bật `IGNORECASE`, nên "cho tôi xem **dan**h sách dịch vụ" bị chặn.
   - Luật `pii_vi_cmnd` xoá mọi số 9 hoặc 12 chữ số khỏi câu hỏi.
   - Khi DB lỗi, loader trả về bộ luật rỗng và cache nó theo TTL, nên mọi luật regex vào/ra tắt mà không ai biết (N07).
6. **JWT hạ cấp âm thầm.**
   - Mặc định là RS256, nhưng thiếu `public_key_path` thì lùi về HS256 với `TENANT_HMAC_SECRET` mà không ghi log.
   - Secret mặc định `change-me-in-prod` chỉ bị chặn khi `APP_ENV` thuộc {uat, staging, production}, trong khi mặc định là `development`. Mức thật phụ thuộc env prod: CHƯA ĐO (N04).
7. **Vết truy hồi tự xoá khi nạp lại.** FK `request_chunk_refs → document_chunks` có `ON DELETE CASCADE` (N09).
8. **Có 46/136 tệp (34%) là code dựng sẵn nhưng không được nối**: 27 tệp đã comment toàn bộ, 19 tệp code còn sống mà không ai gọi (§1, §2).

---

## 1. Bảng mọi tệp

Cột "Dùng ở đâu" ghi nơi import (file:line). "Không nối" nghĩa là chỉ có registry hay gói của chính nó import, và bản thân registry không có nơi gọi. "DEAD" nghĩa là tệp đã bị comment toàn bộ (header `DEAD-CODE NOTICE — 2026-06-03`, 0 dòng code). Lệnh dò: grep `infrastructure.<pkg>.<mod>` và import tương đối trong `src/ragbot`, rồi mở tệp registry để xác nhận.

| Tệp (`infrastructure/…`) | Làm gì | Dùng ở đâu / trạng thái nối | Đã mở |
|---|---|---|---|
| `parser/docx_parser.py` | DOCX → 1 khối markdown, duyệt thân tài liệu theo thứ tự đoạn và bảng (`rows_to_structured_markdown`); Heading 1–3 | `parser/registry.py:26` → registry dùng ở `DS/ingest_core.py`, `ingest_helpers.py`, worker | ✓ |
| `parser/markdown_parser.py` | md/txt/`text/plain`: bỏ front-matter, tách theo H1/H2; decode `utf-8, errors=replace` | `parser/registry.py:32` | ✓ |
| `parser/pdf_parser.py` | pypdfium2, mỗi trang một khối `## Page N`; chạy đồng bộ trong event loop | `parser/registry.py:34` (đứng sau kreuzberg) | ✓ |
| `parser/kreuzberg_markdown_parser.py` | Kreuzberg → structured markdown (PDF/PPTX/HTML) qua `asyncio.to_thread`, không có timeout | `parser/registry.py:27` | ✓ |
| `parser/null_parser.py` | Null: `supports()=False`, `parse` raise | `parser/registry.py:33` | ✓ |
| `convo_summary/null_convo_summary.py` | (comment) tóm tắt rỗng | DEAD; `convo_summary/registry.py:45` cũng đã comment | ✓ |
| `convo_summary/llm_convo_summary.py` | (comment) LLM tóm tắt hội thoại | DEAD | ✓ |
| `chunk_quality/null_chunk_quality_scorer.py` | (comment) điểm luôn 1.0 | DEAD | ✓ |
| `chunk_quality/heuristic_chunk_quality_scorer.py` | (comment) re-export `shared.chunk_quality` | DEAD (lớp thật được gọi thẳng từ `shared/`) | ✓ |
| `ocr/simple_text_parser.py` | OCRPort cơ bản: GET URL, PDF pypdfium2, HTML bằng `HTMLParser`, DOCX; dựng Block heading/bảng | `ocr/ocr_factory.py:62, 84` (fallback khi thiếu kreuzberg, hoặc engine=`simple`), `ocr/__init__.py:3` | ✓ |
| `ocr/docling_parser.py` | Docling layout → Block; GET URL | `ocr/ocr_factory.py:78` (engine=`docling`) | ✓ |
| `cache/embed_cache.py` | Redis cache vector câu hỏi, khoá theo `model + sha256(lower(strip(q)))[:16]` | `bootstrap.py:245` khai báo Singleton nhưng không ai resolve (grep `embed_cache()` = 0) → **không nối** | ✓ |
| `cache/redis_cache.py` | tạo client Redis (cache và streams) + `CachePort` | `bootstrap.py:55`, `cache/__init__.py:3` | ✓ |
| `notify/webhook_dispatcher.py` | POST cảnh báo lỗi tới kênh admin; dedup Redis, rate-limit theo phút, retry | `bootstrap.py:89` | ✓ |
| `notify/webhook_notifier.py` | POST `bot_quota_exhausted` tới URL lấy từ env; throttle SETNX theo bot | `bootstrap.py:90`; được gọi từ `chat_hooks/quota_threshold_notify_hook.py:72` | ✓ |
| `metadata_filter/llm_metadata_cache.py` | Redis cache metadata do LLM trích, khoá theo hash câu hỏi (không theo bot) | **không ai import** (chỉ docstring `metadata_filter/generic_llm_extractor.py:99`) | ✓ |
| `metadata_filter/article_aware_filter.py` | regex do operator cấu hình → filter JSONB `<name>_no` (chỉ lấy lần khớp đầu) | `metadata_filter/registry.py:22` → `bootstrap.py:417`; mặc định `null` (`shared/constants/_17_…:109`) | ✓ |
| `metadata_filter/null_filter.py` | Null → `{}` | `metadata_filter/registry.py:28` | ✓ |
| `tools/null_tool_client.py` | (comment) không có tool | DEAD | ✓ |
| `tools/mcp_tool_client.py` | (comment) stub MCP, raise | DEAD | ✓ |
| `observability/p99_outlier.py` | đếm request vượt ngưỡng p99 | `interfaces/workers/chat_worker/callbacks.py:27` (chỉ worker; SSE không đếm) | ✓ |
| `observability/metrics.py` | khoảng 45 collector Prometheus | 39 nơi import; 7 metric không ai tăng (N18) | ✓ |
| `observability/prometheus_metrics_adapter.py` | `MetricsPort` | `bootstrap.py:95` | ✓ |
| `observability/null_audit_logger.py` | no-op | **không ai import** (chỉ tests) | ✓ |
| `observability/sla_metrics.py` | phân loại OK/WARN/CRITICAL | **không ai import** (tests; `scripts/sla_alerting_rules.yaml` có nhắc) | ✓ |
| `observability/pipeline_audit_logger.py` | ghi JSONL theo bot/ngày vào `reports/`; mặc định TẮT (`_14_…:73`) | `bootstrap.py:92`; ghi từ `orchestration/query_graph.py:1025` | ✓ |
| `observability/warmup.py` | probe embed, LLM, rerank, tokenizer lúc boot | `interfaces/http/app.py:421` | ✓ |
| `observability/tracing.py` | OTel/Sentry tuỳ chọn, lùi về no-op | `interfaces/http/app.py:282`, `observability/invocation_logger.py:60` | ✓ |
| `rate_limiter/in_memory.py` | sliding window trong RAM | `rate_limiter/registry.py:17` (fallback khi provider lạ) | ✓ |
| `rate_limiter/sliding_window.py` | sliding window trên Redis ZSET | `rate_limiter/registry.py:18` → `bootstrap.py:577` | ✓ |
| `repositories/request_log_repository.py` | request_logs, steps, chunk_refs, `monitoring_log`; feedback; thống kê tổng quan | `bootstrap.py:126, 508`; `application/use_cases/give_feedback.py:20`; `repositories/__init__.py:18` | ✓ |
| `repositories/audit_chain_writer.py` | INSERT `audit_log` kèm `row_hash` nối chuỗi | `bootstrap.py:104`, `application/services/bot_management_service.py:31`, `tenant_policy_repository.py:17`, `ai_config_repository.py:29` (+3) | ✓ |
| `repositories/workspace_repository.py` | CRUD `workspaces` theo tenant | `bootstrap.py:135` | ✓ |
| `repositories/_base.py` | `TenantScopedRepository` (`_ensure_tenant`) | 6 repo (`workspace`, `job`, `conversation`, `quota`, `bot`…) | ✓ |
| `repositories/tenant_repository.py` | policy tenant + CRUD cho super-admin | `bootstrap.py:131`, `routes/admin_tenant_policy.py:23`, `routes/admin_tenants.py:49` | ✓ |
| `repositories/outbox_repository.py` | poll outbox `FOR UPDATE SKIP LOCKED` | `bootstrap.py:122`, `repositories/__init__.py:14` | ✓ |
| `repositories/history_reconcile.py` | gộp `chat_histories` và `messages` lúc đọc | `chat_worker/pipeline.py:50`, `routes/chat_stream.py:37`, `routes/test_chat/chat_routes.py:20` | ✓ |
| `repositories/message_repository.py` | CRUD `messages` + soft-delete cho GDPR | `bootstrap.py:121`; `routes/admin_gdpr.py` | ✓ |
| `repositories/quota_repository.py` | `quota` theo tenant: get, increment, check | `bootstrap.py:125, 489` → `TokenBudgetPolicy` (`bootstrap.py:545`) | ✓ |
| `repositories/stats_index_repository.py` | `document_service_index`: bulk insert, lọc giá, keyword, count | `bootstrap.py:127` | ✓ |
| `repositories/conversation_repository.py` | aggregate conversations + messages | `bootstrap.py:107` | ✓ |
| `repositories/guardrail_repository.py` | INSERT/list `guardrail_events` | `bootstrap.py:113, 363, 518` → `LocalGuardrail._persist` | ✓ |
| `repositories/bot_repository.py` | `bots` theo khoá 4 phần | `bootstrap.py:106`, `bot_management_service.py:32` | ✓ |
| `repositories/audit_repository.py` | thống kê audit (request_logs, documents) | `bootstrap.py:105` | ✓ |
| `repositories/tenant_policy_repository.py` | `model_capabilities` + `tenant_model_policy` | `bootstrap.py:128`; đọc ở `chat_worker/pipeline.py:257, 365` | ✓ |
| `repositories/ai_config_repository.py` | provider, model, binding, prompt, key, audit | `bootstrap.py:101` | ✓ |
| `repositories/message_feedback_repository.py` | bảng `message_feedback` (thumbs), dùng `session_with_tenant` | `bootstrap.py:118` | ✓ |
| `repositories/token_ledger_analytics_repository.py` | time-series từ `token_ledger` | `bootstrap.py:132` | ✓ |
| `repositories/language_pack_repository.py` | đọc `language_packs` | `bootstrap.py:115` | ✓ |
| `safety/vn_recognizers.py` | 15 regex PII tiếng Việt (có CMND 9 số, BANK_ACC 10–16 số) | `safety/pii_detector.py:120` | ✓ |
| `safety/sanitizer.py` | CleanBase Tier-0 (bỏ HTML, NFC, bỏ zero-width, lọc câu tiêm lệnh) | `safety/registry.py:37`; `build_sanitizer` không có nơi gọi → **không nối** (xác nhận R1 F10) | ✓ |
| `safety/null_sanitizer.py` | null | `safety/registry.py:35` → **không nối** | ✓ |
| `safety/domain_allowlist_validator.py` | allow-list URL nguồn | `safety/registry.py:32` → **không nối** (N06) | ✓ |
| `safety/pii_detector.py` | `RecapPiiDetector`: 2 cổng + telemetry | `DS/ingest_helpers.py:341`; nối nhưng không bao giờ chạy (R1 F10) | ✓ |
| `safety/null_source_validator.py` | null | `safety/registry.py:36` → **không nối** | ✓ |
| `embedding_text/null_embedding_text_strategy.py` | prefix + raw (lưới an toàn khi cấu hình sai) | `embedding_text/registry.py:22` → `DS/__init__.py:124`, `DS/ingest_core.py:120`, `DS/ingest_phases.py:121` | ✓ |
| `embedding_text/prefix_plus_raw_strategy.py` | `"{prefix}\n\n{raw}"` | `embedding_text/registry.py:25` | ✓ |
| `embedding_text/raw_only_strategy.py` | chỉ raw | `embedding_text/registry.py:28` | ✓ |
| `embedding_text/field_selective_strategy.py` | bỏ "ô lũ alias" khỏi text đem embed | `embedding_text/registry.py:19` | ✓ |
| `reranker/_modality_boost.py` | nhân điểm theo cặp intent × chunk_type | **không ai import** (tests). Intent seed `table_lookup`… không có trong taxonomy thật | ✓ |
| `reranker/litellm_reranker.py` | `litellm.arerank`; lỗi thì trả thứ tự gốc | `reranker/registry.py:22`, `bootstrap.py:136`, `reranker/__init__.py:8` | ✓ |
| `reranker/viranker_local_reranker.py` | stub, raise `NotImplementedError` | `reranker/registry.py:24` | ✓ |
| `reranker/null_reranker.py` | trả `top_n` theo thứ tự truy hồi | `application/services/reranker_resolver.py:44`, `reranker/registry.py:23`, `routes/health_models.py:49` | ✓ |
| `reranker/jina_reranker.py` | Jina v3 qua HTTP; CB, key pool, ledger, tie-break tất định | `reranker/registry.py:21`, `reranker/__init__.py:7` | ✓ |
| `reranker/voyage_reranker.py` | Voyage qua HTTP; CB, key pool | `reranker/registry.py:25` | ✓ |
| `llm/anthropic_haiku_batch.py` | Protocol + Null + hàm tính giá batch (khung, chưa có client thật) | **không ai import** (chỉ docstring `chunk_context_enricher.py:27`) | ✓ |
| `llm/tpm_rate_limiter.py` | điều nhịp token/phút theo model, trong RAM | `llm/dynamic_litellm_router.py:70`, `embedding/jina_embedder.py:44` | ✓ |
| `token_ledger/aux_usage.py` | ghi dòng ledger rerank/embed từ contextvar | `reranker/jina_reranker.py:33`, `embedding/jina_embedder.py:45` | ✓ |
| `token_ledger/null_token_ledger.py` | no-op | `llm/dynamic_litellm_router.py:48`, `token_ledger/registry.py:8` | ✓ |
| `token_ledger/async_db_token_ledger.py` | queue 10k trong RAM + drainer INSERT theo lô | `token_ledger/registry.py:7` → `bootstrap.py:143` | ✓ |
| `delivery/noop_delivery.py` | chế độ poll | `delivery/__init__.py:19` → `chat_worker/callbacks.py:22, 165, 292` | ✓ |
| `delivery/callback_delivery.py` | POST callback có ký HMAC + chặn SSRF ngay lúc gửi | `delivery/__init__.py:14` | ✓ |
| `guardrails/math_lockdown.py` | trích số tiền, %, thời lượng, số hiệu văn bản | `orchestration/nodes/persist.py:154` (chỉ dùng để quyết có cache hay không); `find_ungrounded_numbers` không ai gọi | ✓ |
| `guardrails/_default_patterns.py` | 12 luật regex mặc định (SSoT) | `guardrails/local_guardrail.py:34`, `application/services/guardrail_rule_loader.py:49`; seed `alembic/_archive_pre_squash_20260618/20260516_010f_…:68-142` | ✓ |
| `guardrails/null_guardrail.py` | cho qua tất cả | `guardrails/registry.py:21` | ✓ |
| `sentence_similarity/null_sentence_similarity.py` | (comment) | DEAD | ✓ |
| `sentence_similarity/embedding_sentence_similarity.py` | (comment) cosine embedding để chia chunk | DEAD | ✓ |
| `retrieval/null_lexical_retrieval.py` | trả `[]` | `retrieval/lexical_registry.py:23` | ✓ |
| `retrieval/lexical_registry.py` | chọn `pg_textsearch` hoặc `null` | `bootstrap.py:140` (mặc định `null`) | ✓ |
| `cag/null_cag.py` | (comment) | DEAD | ✓ |
| `cag/anthropic_cag.py` | (comment) CAG bằng prompt-cache | DEAD | ✓ |
| `doc_profile/null_doc_profile.py` | profile toàn số 0 | `doc_profile/registry.py:21` → DS (`ingest_core.py:108`, `ingest_stages_enrich.py:76`…) | ✓ |
| `entity_extractor/vi_underthesea_extractor.py` | NER + POS bằng underthesea trên câu hỏi | `entity_extractor/registry.py:25` → `bootstrap.py:401`; mặc định `null` (`_11_…:316`) | ✓ |
| `entity_extractor/en_simple_extractor.py` | regex chữ hoa, chữ in, số | `entity_extractor/registry.py:21` | ✓ |
| `entity_extractor/null_extractor.py` | trả `[]` | `entity_extractor/registry.py:24` | ✓ |
| `hyde/null_hyde.py` | (comment) | DEAD | ✓ |
| `hyde/llm_hyde.py` | (comment); HyDE thật nằm ở `application/services/hyde_generator.py` | DEAD | ✓ |
| `narrate/llm_narrate.py` | LLM tường thuật bảng, công thức, ảnh trước khi embed | `narrate/registry.py:20` → `interfaces/workers/document_worker.py`, `routes/sync.py` | ✓ |
| `narrate/null_narrate.py` | passthrough | `narrate/registry.py:21` | ✓ |
| `conversation_state/null_conversation_state.py` | no-op | `conversation_state/registry.py:20` → `bootstrap.py:69, 655` | ✓ |
| `conversation_state/jsonb_conversation_state.py` | `conversations.action_state` JSONB + phát hiện lệch giá/dịch vụ | `conversation_state/registry.py:17` | ✓ |
| `db/models_monitoring.py` | ORM request_logs, steps, chunk_refs, capability, policy | 10 nơi (`cost_cap_alerter.py:30`, `invocation_logger.py:51`, `request_log_repository.py:14`…) | ✓ |
| `db/models_guardrail.py` | ORM `guardrail_events`, `guardrail_rules` | `db/models.py:772`, `guardrail_repository.py:11` | ✓ |
| `db/refuse_suggestion_model.py` | ORM khung cho `refuse_suggestions` | **không ai import** (kể cả `db/models.py`) | ✓ |
| `db/models_invocation.py` | ORM `prompt_versions`, `model_invocations` | `db/models.py:775`, `observability/invocation_logger.py:48` | ✓ |
| `db/message_feedback_model.py` | ORM `message_feedback` | `message_feedback_repository.py:31` | ✓ |
| `pii/vn_regex_pii_redactor.py` | 11 regex VN, xử lý chồng lấn theo `(start, -length)` | `pii/registry.py:17` → `bootstrap.py`; mặc định `null` (`_13_…:100`) | ✓ |
| `pii/presidio_pii_redactor.py` | stub, raise | `pii/registry.py:16` | ✓ |
| `pii/null_pii_redactor.py` | passthrough | `pii/registry.py:15` | ✓ |
| `self_rag_router/intent_based_self_rag_router.py` | (comment) | DEAD | ✓ |
| `self_rag_router/null_self_rag_router.py` | (comment) | DEAD | ✓ |
| `vector/null_vector_store.py` | trả rỗng, `health_check=True` | `vector/registry.py:24, 66, 92` (fallback), `vector/__init__.py:3` | ✓ |
| `chunking_strategy/rule_resolver.py` | resolver chọn chiến lược chunk theo luật (header ghi DISABLED, code vẫn còn) | `chunking_strategy/registry.py:30`; registry không ai import → **không nối** | ✓ |
| `proximity_cache/lsh_proximity_cache.py` | (comment) LSH trong RAM, không phân tenant | DEAD | ✓ |
| `proximity_cache/null_proximity_cache.py` | (comment) | DEAD | ✓ |
| `chat_hooks/quota_threshold_notify_hook.py` | post-commit: bắn notify khi quota bot vừa cạn | `bootstrap.py:62` | ✓ |
| `chat_hooks/token_usage_redis_hook.py` | INCR Redis `tokens_used`, TTL 60 s | `bootstrap.py:66` | ✓ |
| `chat_hooks/token_usage_db_hook.py` | `UPDATE bots.tokens_used` với SERIALIZABLE | `bootstrap.py:65` | ✓ |
| `tenant_model_tier/static_tenant_model_tier.py` | (comment) tenant lạ → toàn bộ tier | DEAD | ✓ |
| `tenant_model_tier/null_tenant_model_tier.py` | (comment) | DEAD | ✓ |
| `resilience/failover_orchestrator.py` | cache circuit breaker theo tài nguyên | chỉ import trong gói → **không nối** (xác nhận R2) | ✓ |
| `resilience/_base.py` | adapter dùng chung | trong gói | ✓ |
| `resilience/db_circuit_breaker.py` | CB cho DB | trong gói → không nối | ✓ |
| `resilience/llm_circuit_breaker.py` | CB cho LLM theo provider | trong gói → không nối | ✓ |
| `resilience/redis_circuit_breaker.py` | CB cho Redis | trong gói → không nối | ✓ |
| `resilience/null_circuit_breaker.py` | luôn CLOSED | trong gói → không nối | ✓ |
| `embedding/sentence_split_multi_vector.py` | (comment) | DEAD | ✓ |
| `embedding/jina_embedder.py` | Jina v3 qua HTTP; late-chunking, TPM và concurrency theo key, ledger | `embedding/registry.py:24` | ✓ |
| `embedding/multi_vector_registry.py` | (comment) | DEAD | ✓ |
| `embedding/litellm_embedder.py` | `litellm.aembedding`; CB, key pool cho Jina | `bootstrap.py:80`, `embedding/__init__.py:4`, `embedding/registry.py:25` | ✓ |
| `embedding/null_embedder.py` | (comment) | DEAD (không có trong `_REGISTRY`) | ✓ |
| `embedding/openai_embedder.py` | (comment) | DEAD | ✓ |
| `embedding/null_multi_vector.py` | (comment) | DEAD | ✓ |
| `embedding/bkai_vn_embedder.py` | PhoBERT 768 chiều qua TEI HTTP | `embedding/__init__.py:3`, `embedding/registry.py:23` (cờ `bkai_vn_embedder_enabled`) | ✓ |
| `text_normalizer/null_normalizer.py` | (comment) | DEAD | ✓ |
| `text_normalizer/bartpho_accent_normalizer.py` | (comment) stub khôi phục dấu | DEAD | ✓ |
| `tokenizer/simple_tokenizer.py` | (comment) | DEAD | ✓ |
| `tokenizer/null_tokenizer.py` | (comment) | DEAD | ✓ |
| `security/env_secrets.py` | đọc `env:VAR`, hoặc giải mã AES-GCM bằng KEK | `bootstrap.py:141`, `application/services/ai_config_service.py:343, 405, 470` | ✓ |
| `security/hmac_signer.py` | ký/kiểm HMAC-SHA256 | chỉ re-export ở `security/__init__.py:3`; grep `sign_payload\|verify_signature` ngoài gói = 0 → **không nối** (`callback_delivery` tự ký riêng) | ✓ |
| `security/jwt_auth.py` | `JwtVerifier` RS256/HS256 | `bootstrap.py:142, 459-466` → `interfaces/http/middlewares/tenant_context.py:397` | ✓ |
| `retrieval_fallback/parent_expand_stage4.py` | thêm chunk cha | `retrieval_fallback/registry.py:34` → `orchestration/nodes/retrieve.py:1639-1665` (multistage S8, mặc định OFF) | ✓ |
| `retrieval_fallback/keyword_stage3.py` | ILIKE theo neo regex ("Điều N") | như trên | ✓ |
| `retrieval_fallback/bm25_only_stage2.py` | chỉ dùng tsvector | như trên | ✓ |
| `retrieval_fallback/hybrid_stage1.py` | bọc `hybrid_search` | như trên | ✓ |
| `retrieval_fallback/null_stage.py` | trả lại kết quả của bước trước | như trên | ✓ |

**Đếm built-but-not-wired:**
- DEAD (comment toàn bộ): 27 tệp (`convo_summary` 2, `chunk_quality` 2, `tools` 2, `sentence_similarity` 2, `cag` 2, `hyde` 2, `self_rag_router` 2, `proximity_cache` 2, `tenant_model_tier` 2, `embedding` 5, `text_normalizer` 2, `tokenizer` 2).
- Code còn sống nhưng không nối: 19 tệp (`rule_resolver`, `_modality_boost`, `anthropic_haiku_batch`, `llm_metadata_cache`, `sla_metrics`, `null_audit_logger`, `refuse_suggestion_model`, `embed_cache`, 4 tệp `safety/` qua registry, `resilience` 6 tệp, `hmac_signer`).
- Tổng **46/136**.
- Nối nhưng không bao giờ chạy: `safety/pii_detector.py` và `safety/vn_recognizers.py` (R1 F10).

---

## 2. Điểm chạm model mới (chưa có trong 33 điểm của R1 + R2)

| # | Điểm chạm | file:line | Loại | Chạy theo mặc định? | Kiểm TRƯỚC / SAU | Lỗi thì sao |
|---|---|---|---|---|---|---|
| T1 | Trích thực thể cho câu hỏi (NER + POS) | `entity_extractor/vi_underthesea_extractor.py:209, 230` | model thống kê underthesea | TẮT (`entity_extractor_provider` mặc định `null`, `_11_…:316`; bootstrap `:396-407`) | TRƯỚC: cổng ngôn ngữ `VI_DOMAIN_LANGUAGES`. SAU: dedup | lỗi → `[]` âm thầm. Chạy đồng bộ trong hàm async (chặn event loop). Log `query_preview` 80 ký tự câu của khách (`:214, 234`) |
| T2 | Probe lúc khởi động | `observability/warmup.py:100` (embedding thật), `:204` (rerank thật), `:147` (LLM: chỉ refresh routing, không completion), `:263` (tokenizer) | embedding + reranker | BẬT ở mỗi lần boot (`DEFAULT_WARMUP_ENABLED`, env `RAGBOT_WARMUP_ENABLED`) | không đi qua token ledger | lỗi chỉ log `warmup_failed`, không chặn readiness. Chỉ bắt `OSError/ConnectionError/ValueError` và timeout; lỗi kiểu khác của SDK có thể thoát khỏi task "never raises" [mới nghi] |
| T3 | Parse PDF/PPTX/HTML bằng Kreuzberg trên đường registry (khác đường OCR fallback mà R1 M2 đã đếm) | `parser/kreuzberg_markdown_parser.py:129-136` | layout/OCR bên trong thư viện | BẬT nếu đã cài kreuzberg | TRƯỚC: trần `DEFAULT_PDF_MAX_BYTES`. SAU: markdown rỗng → raise | `to_thread` không có timeout: một PDF bệnh lý giữ thread mãi mãi. Kreuzberg có tự OCR ảnh với cấu hình mặc định không: [mới nghi] — kiểm bằng một PDF scan, xem log/thời gian |

**Biến thể của điểm chạm đã đếm** (cùng mục đích; khác cách xử lý lỗi):
- Reranker R2 #23:
  - `jina_reranker.py` và `voyage_reranker.py` raise `RetrievalError`, đúng hợp đồng;
  - **`litellm_reranker.py:146-155` nuốt mọi lỗi** (N08);
  - Voyage không ghi ledger.
- Embedding R1 M8 / R2 #21:
  - Jina dùng `truncate: True` (`jina_embedder.py:305`) và lấy `dimensions` từ constructor, không từ spec (`:299`);
  - BKAI bỏ qua `spec.model_name` (`bkai_vn_embedder.py:220-221`) và gửi text chưa tách từ;
  - LiteLLM không ghi ledger.
- Narrate R1 M7: `llm_narrate.py:146-174` lỗi thì trả text gốc, có log, không có cờ.
- OCR R1 M2: Simple và Docling tải URL không chặn SSRF (N14).

**Có code gọi model nhưng 0 lượt chạy:** `LLMHyDEGenerator`, `LLMConvoSummary`, `AnthropicCAGService`, `EmbeddingSentenceSimilarity`, `OpenAIEmbedder`, `SentenceSplitMultiVectorEmbedder` (đã comment); `BartphoAccentNormalizer`, `PresidioPiiRedactor`, `ViRankerLocalReranker`, `McpToolClient` (stub raise); `NullAnthropicHaikuBatchClient` (khung).

---

## 3. Lỗi và rủi ro MỚI

### 3.1 Đã đọc code (mỗi mục có test âm: đỏ trên bản hiện tại, xanh trên bản vá)

| ID | Mức | file:line | Kịch bản hỏng | Nhãn | Test âm | Tier |
|---|---|---|---|---|---|---|
| N01 | **Cao** nếu prod dùng `POST /chat` (worker) cho bot không bypass; số job thật: CHƯA ĐO | `interfaces/workers/chat_worker/pipeline.py:377-394`; `application/services/token_budget.py:15-19`; `infrastructure/db/models.py:199` | `await budget.ensure_affordable(record_tenant_id=…)` thiếu tham số bắt buộc `estimated_tokens`, nên ném `TypeError` ngay lúc gọi. `except Exception` biến nó thành `token_budget_exceeded`, đặt job `failed` với `error="QUOTA_EXCEEDED"` rồi `return` trước khi chạy pipeline. Mọi bot có `bypass_token_limit=False` (mặc định) đều không trả lời được qua worker; khách thấy "hết hạn mức" | [đã đọc] | test worker với `TokenBudgetPolicy` thật trên quota repo giả trả "còn hạn mức" → job không `failed`. Thêm cổng tĩnh: mọi lời gọi `ensure_affordable` truyền đủ tham số (mypy hoặc test chữ ký). Hiện không có test nào phủ đường này (grep `QUOTA_EXCEEDED` trong `tests/` = 0) | C0.1, C0.5 |
| N02 | TB | `application/services/token_budget.py:31-41`; `repositories/quota_repository.py:45-66` | `record_usage` không có nơi gọi nào (grep `record_usage(` chỉ ra `tests/unit/test_token_budget.py:89`), nên `quota.used_tokens` luôn bằng 0. `ensure_affordable` ở `/chat` (`application/use_cases/answer_question.py:57`) luôn cho qua, trừ khi ai đó bật `blocked` bằng tay. Thêm: `increment_usage` không kiểm `rowcount`, nên khi dòng quota chưa có thì việc cộng mất âm thầm | [đã đọc] | gọi `/chat` 2 lần với bot có `monthly_limit=1` → lần 2 bị 429; `increment_usage` trên tenant chưa có dòng → raise hoặc tạo dòng | C0.1 |
| N03 | TB–Cao (mất toàn bộ tín hiệu chất lượng) | `application/use_cases/give_feedback.py:45-60`; `repositories/request_log_repository.py:393-425`; `interfaces/http/routes/chat.py:95-134` | `attach_feedback_by_message(tenant_id=…)` không khớp tham số `record_tenant_id` và hàm không có `**kwargs`, nên `TypeError` bị `except Exception` nuốt thành `feedback.persist_failed`. `POST /feedback` vẫn trả 202 `ok:true`. `request_logs.feedback_score/is_correct` không bao giờ được ghi, nên `get_overview.accuracy` luôn `None`. Kể cả khi sửa tên tham số, UPDATE vẫn áp cho **mọi** request_log có cùng `(tenant, message_id)`, xuyên bot và kênh; docstring nói "newest" là sai | [đã đọc] | test use case với `create_autospec(RequestLogRepository)` → `attach_feedback_by_message` được gọi đúng một lần; 2 bot cùng `message_id` → chỉ dòng của bot đó đổi | C0.6, C0.7 |
| N04 | **Cao** nếu prod thiếu `JWT_PUBLIC_KEY_PATH` và `APP_ENV` không thuộc {uat, staging, production} (CHƯA ĐO); Thấp nếu cấu hình đúng | `infrastructure/security/jwt_auth.py:33-40`; `config/settings.py:385, 390-412` (mặc định `APP_ENV=development`, `:397`); `shared/constants/_05_…:85`; `interfaces/http/middlewares/tenant_context.py:395-405` | Thuật toán mặc định là RS256. Nếu `public_key_path=None`, verifier lùi về HS256 với `tenant_hmac_secret` mà không có log nào. Secret mặc định `"change-me-in-prod"` chỉ bị chặn khi `APP_ENV` thuộc nhóm strict. Ai biết secret là tự ký được JWT với `record_tenant_id` bất kỳ, và tenant được lấy từ chính claim đó | [đã đọc] | `JwtVerifier(algorithm="RS256", public_key_path=None)` → raise khi khởi tạo; boot với `APP_ENV` chưa đặt + secret mặc định → báo lỗi | C0.1 |
| N05 | **Cao** (C0.8); phần `question_text`/`answer_text` chỉ áp khi `APP_REQUEST_LOG_STORE_PLAINTEXT=true` (CHƯA ĐO) | `repositories/request_log_repository.py:92, 139-140, 242-274`; `interfaces/http/routes/admin_gdpr.py:55-150`; `repositories/history_reconcile.py:201-231`; `alembic/squashed_baseline.sql:243-251`; `alembic/versions/20260703_add_served_chunks_chat_histories.py:1-7` | (a) `scrub_pii_for_conversation` chỉ COUNT. Nó không xoá `question_text`, `answer_text`, `citations`, `error_message`, trong khi route vẫn ghi audit `gdpr_erasure_request_logs_scrubbed` với `rows_scrubbed=N`, tức vết audit nói sai. (b) `chat_histories` chứa tin gốc của khách (`chat_stream.py:415-438`, xem L27) và `served_chunks`; bảng không có `record_tenant_id`, không có `deleted_at`, không có RLS, và không đường GDPR nào chạm tới (grep `DELETE FROM chat_histories` chỉ ra các chỗ cắt bớt lịch sử và route test). (c) `history_reconcile._read_chat_histories` không lọc gì ngoài bot + `connect_id`, nên nội dung "đã xoá" vẫn được nạp làm lịch sử cho LLM | [đã đọc] | xoá GDPR một conversation → `question_text`/`answer_text`/`citations` của nó là NULL, và `history_reconcile.load` không còn trả nội dung cũ; audit chỉ ghi số dòng thực sự đổi | C0.8, C0.1 |
| N06 | **Cao** (mở rộng H5/F1) | `interfaces/workers/document_worker.py:574-582`; `bootstrap.py` (grep `source_validator` = 0); `DS/ingest_helpers.py:395-401`; `infrastructure/safety/domain_allowlist_validator.py:164-173` | (a) Container không có provider `source_validator`, nên `hasattr()` trả False, `_src_validator=None`, và bước kiểm allow-list trả về ngay ở điều kiện đầu. Bot owner có cấu hình `allowed_source_domains` cũng không có tác dụng. (b) Kể cả khi được nối: mục tiền tố được so bằng `url.startswith(entry)`, nên với mục `https://docs.example.com` thì `https://docs.example.com@127.0.0.1/x` và `https://docs.example.com.evil.io/x` đều qua; mục regex dùng `re.search` không neo | [đã đọc] | worker có bot cấu hình allow-list, `source_url` ngoài list → từ chối trước khi fetch; `is_allowed("https://docs.example.com@127.0.0.1/", ["https://docs.example.com"]) == (False, …)` | C0.2 (tiền điều kiện); an ninh |
| N07 | TB–Cao | `guardrails/_default_patterns.py:50-61, 162-171`; `guardrails/local_guardrail.py:122-143, 769-790, 979-988`; `application/services/guardrail_rule_loader.py:205-206, 251-266`; `alembic/versions/20260710_seed_prompt_injection_vi.py` | (a) Regex `prompt_injection` có nhánh `…|DAN|…`, không ràng biên từ, bật `IGNORECASE`, dùng `findall`, nên "cho tôi xem **dan**h sách / danh mục" bị chặn như prompt injection và khách nhận câu oos. Áp cho đường fallback, và cho DB nếu còn hàng do seed 010f tạo; DB thật: CHƯA ĐO. Test false-positive hiện chỉ có cho luật `prompt_injection_vi` (`tests/unit/test_injection_vn_patterns.py:69-73`). (b) Luật `pii_vi_cmnd` `\b(\d{9}\|\d{12})\b` có action `redact`, nên số 9/12 chữ số trong câu hỏi bị thay trước khi truy hồi (giá viết liền "500000000", mã đơn hàng); `pii_vi_phone` thì không có `\b`. (c) Khi DB lỗi, loader trả `[]`, dựng RuleSet rỗng và **cache** nó, nên trong một TTL mọi luật regex vào/ra (injection, PII, SQLi, `secret_leak`) đều tắt mà không có cờ nào | [đã đọc] | `InputGuardrail.prompt_injection_patterns("cho tôi xem danh sách dịch vụ") is None`; câu "giá 500000000 phải không" giữ nguyên số sau `guard_input`; loader với session ném `SQLAlchemyError` → không cache, và guardrail dùng bộ mặc định trong code | C0.5, C1.1, C1.5 |
| N08 | TB (mở rộng H10) | `reranker/litellm_reranker.py:135-155` | `except Exception` trả `chunks[:top_n]` theo thứ tự gốc, với `score` vẫn là điểm RRF. Node rerank không thấy `RetrievalError`, nên không vào `rerank_fallback`, không bắn webhook, mode vẫn ghi `rerank`. Khi đó cliff 0,2 áp lên thang RRF, rồi safety-net thêm lại top-2. Sự cố của reranker qua LiteLLM hoàn toàn không ai thấy | [đã đọc] | `litellm.arerank` giả ném lỗi → adapter raise `RetrievalError`; node ghi `rerank_fallback` + có cờ `degraded` | C0.5, C1.2 |
| N09 | TB | `db/models_monitoring.py:236-240` (`ForeignKey("document_chunks.id", ondelete="CASCADE")`); R1 S18 (nạp lại xoá cứng chunk đổi) | Mỗi lần tài liệu được nạp lại hoặc rechunk, các dòng `request_chunk_refs` trỏ vào chunk cũ bị xoá theo. Câu hỏi "câu trả lời hôm qua dựa trên đoạn nào" không còn trả lời được đúng lúc cần nhất (sau khi tài liệu đổi). Không lưu hash hay phiên bản nội dung chunk vào vết | [đã đọc] | tạo request_log có ref → nạp lại tài liệu đổi chunk đó → ref vẫn còn, hoặc vết có `chunk_content_hash` + `corpus_version` | C0.6 |
| N10 | TB (mở rộng H12) | `repositories/stats_index_repository.py:57-58, 311, 386, 496, 530, 642, 675` | Mọi đường đọc stats chỉ lọc `d.deleted_at IS NULL`, không lọc `d.state`. R1 S21 đã ghi stats index vẫn được dựng khi tài liệu ở `failed`. Đường stats lại trả kết quả sớm (R2 bước 4a), bỏ qua rerank và grade. Giá của tài liệu nạp hỏng hoặc kẹt `DRAFT` vẫn tới tay khách | [đã đọc] | tài liệu `state='failed'` có thực thể trong `document_service_index` → `query_by_price_range` trả 0 dòng | C0.2, C0.4 |
| N11 | TB (mở rộng R-10) | `interfaces/workers/chat_worker/callbacks.py:273-278`; `routes/test_chat/chat_routes.py:720-722`; `chat_hooks/token_usage_db_hook.py:30-44`; `application/events/chat_completed.py:110-141` | (a) `/chat/stream` không bắn chat hook nào (grep `chat_hook_registry` trong `chat_stream.py` = 0), nên `bots.tokens_used` không tăng cho lưu lượng SSE: đã không kiểm hạn mức (R-10) mà còn không đếm. (b) Hook DB đặt `SERIALIZABLE` cho một UPDATE vốn đã nguyên tử. Hai lượt chat đồng thời cùng bot thì lượt sau lỗi `could not serialize access due to concurrent update` [trích tài liệu PostgreSQL, mục Serializable Isolation]; lỗi bị hook runner nuốt nên mất một lần cộng. Comment khai "FOR UPDATE" nhưng SQL không có | [đã đọc] + [trích] | 1 lượt SSE → `bots.tokens_used` tăng đúng bằng số token; 2 lượt worker đồng thời → tăng đủ cả 2 | C0.1 |
| N12 | TB (điều kiện cho bản vá M34) | `token_ledger/async_db_token_ledger.py:79-107, 128-135`; `db/session.py:149-167` | Drainer được tạo lười trong request đầu tiên, nên task mang theo contextvar của request đó. Hook `after_begin` sẽ `SET LOCAL app.tenant_id=<tenant đầu tiên>` cho **mọi** lần flush. Hiện `token_ledger` chưa có RLS (M34) nên vô hại. Khi vá M34 bằng cách bật RLS, dòng ledger của các tenant khác sẽ trượt WITH CHECK và bị nuốt (`:133`). Ngoài ra: `stop()` huỷ task mà không flush; queue 10k nằm trong RAM nên mất khi restart, và đầy thì bỏ dòng. Chi phí bị đếm thiếu âm thầm | [đã đọc] cơ chế; hệ quả RLS: [mới nghi] | tạo drainer trong context tenant A, emit dòng của tenant B, flush dưới role có RLS → dòng B có trong bảng; `stop()` → queue được flush hết | C0.6, C0.1 |
| N13 | TB (mở rộng H14, M27) | `guardrails/math_lockdown.py:10, 35-44`; `orchestration/nodes/persist.py:149-157`; `conversation_state/jsonb_conversation_state.py:61-63, 318-339` | Danh sách đơn vị tiền thiếu "ngàn"/"ngan", nên câu trả lời "giá 500 ngàn" không được coi là có số. Persist vì thế vẫn ghi cache cosine, và câu gần giống sẽ nhận giá cũ: đúng loại rủi ro mà cờ `semantic_cache_skip_numeric` muốn chặn. Docstring hứa "1tr2 → 1.200.000", nhưng regex dừng ở "tr" nên ra 1.000.000. Bộ phát hiện lệch giá của `JsonbConversationState` cũng mù "triệu"/"ngàn": "1,2 triệu" bị trích thành 12 rồi bị loại | [đã đọc] | `extract_numeric_claims("giá 500 ngàn") == {("500000","VND")}`; `"1tr2"` → `1200000`; lệch giá với giá chốt 1.200.000 và câu "1,5 triệu" → có hit | C1.1, C1.5, C2.3 |
| N14 | TB (mở rộng H5, L23) | `ocr/simple_text_parser.py:63, 74-77, 85-90, 106-109, 365-375, 433-451`; `ocr/docling_parser.py:87-92`; `ocr/ocr_factory.py:52-87` | Khi thiếu kreuzberg (fallback có WARN) hoặc khi chọn `simple`/`docling`: tải URL bằng GET không chặn IP nội bộ, không có trần byte (`r.content`). HTML: nội dung `<script>`/`<style>` bị giữ làm text tài liệu, mở đường tiêm lệnh từ web. DOCX không có mime hint bị decode như text rác, vì biểu thức `or`/`and` không có ngoặc. Mọi dòng dưới 120 ký tự bắt đầu bằng "số + khoảng trắng" (như "2 phòng ngủ giá 3 tỷ") và mọi dòng IN HOA dưới 80 ký tự đều thành HEADING atomic. Bảng DOCX bị dồn xuống cuối tài liệu (lỗi B3 mà `parser/docx_parser.py` đã sửa vẫn còn ở đây) | [đã đọc] | `httpx.MockTransport` với `parse("http://10.0.0.1/x")` → bị từ chối; HTML có `<script>x</script>` → text không chứa "x"; DOCX không hint → ra text đúng | C0.2; an ninh |
| N15 | Thấp–TB | `rate_limiter/sliding_window.py:93-153` (docstring `:31-35` khai "single Redis pipeline… exact") | Đếm ở một pipeline, thêm ở một pipeline khác: N tiến trình cùng thấy `used = limit-1` thì cùng được nhận. Member `str(now_ms)` trùng khi 2 request rơi cùng mili-giây, nên đếm thành 1. Burst vượt limit | [đã đọc] | 50 coroutine gọi đồng thời với `limit=10` → đúng 10 được nhận | C0.1 |
| N16 | Thấp | `vector/registry.py:61-92`; `vector/null_vector_store.py:119-121` | Provider lạ hoặc lỗi khi khởi tạo pgvector → `NullVectorStore`. DI không trả 503 (đối tượng không phải `None`), mọi câu bị từ chối vì 0 chunk, và `health_check` vẫn `True` | [đã đọc] | `vector_store_provider="pgvectr"` → boot báo lỗi, hoặc health báo `degraded` | C0.5 |
| N17 | Thấp | `observability/metrics.py:20-54, 254-266` | Có metric định nghĩa nhưng không ai tăng (grep ngoài `metrics.py` và `__init__` = 0): `rag_cost_usd_total{tenant_id,…}`, `rag_tokens_total`, `rag_stage_latency_seconds`, `cache_hit_total`, `reasoning_iteration_count`, `ragbot_tenant_token_warn_total`, `ragbot_tenant_token_blocked_total`. Dashboard hiện 0 không có nghĩa là không có sự kiện. Không có metric nào cho grade, understand hay rerank chạy chế độ fallback (chỉ có `grounding_degraded_total`) | [đã đọc] | test tĩnh: mọi collector trong `__all__` có ít nhất một chỗ `.inc/.observe/.set` | C0.5, C0.6 |
| N18 | Thấp | `repositories/tenant_policy_repository.py:224-245, 266-286`; `chat_worker/pipeline.py:365-374` | Chính sách model của tenant (`private_doc/web_search/general_knowledge_ratio`, kiểm capability) chỉ được ghi vào chuỗi `routing_reason`, không chi phối hành vi nào (grep ra 0 nơi đọc khác): một nút điều khiển admin tưởng là có. `get_policy` không ORDER BY, nên khi có nhiều policy thì chọn ngẫu nhiên. `disable_policy` không ghi audit, trong khi `upsert_policy` có | [đã đọc] | `general_knowledge_ratio=0` → không có đường LLM trả lời không ngữ cảnh; hoặc xoá hẳn tính năng | C0.3, C0.6 |
| N19 | Thấp | `notify/webhook_dispatcher.py:146-150, 211-303` | Khoá dedup được đặt **trước** khi gửi. Gửi lỗi (timeout, 5xx) thì cảnh báo cùng nội dung bị coi là trùng và nuốt suốt cửa sổ dedup. Dedup không phân theo tenant | [đã đọc] | POST giả lỗi lần 1 → lần 2 trong cửa sổ vẫn được gửi | C0.5 |
| N20 | Thấp | `repositories/request_log_repository.py:304-308`; `repositories/guardrail_repository.py:77-88` | `add_step` lấy `workspace_id` của request cha chỉ theo `request_id`, không lọc tenant. `list_by_message` không lọc tenant (hiện không ai gọi; dựa vào RLS) | [đã đọc] | `list_by_message` với `message_id` của tenant khác → 0 dòng khi gọi bằng role không có RLS | C0.1 |
| N21 | Thấp | `embedding/jina_embedder.py:299, 305`; `embedding/bkai_vn_embedder.py:220-221, 239`; `embedding/litellm_embedder.py:135-215` | Jina dùng `truncate: True`, nên phần đuôi chunk dài không vào vector và không có cờ. `dimensions` lấy từ constructor, không từ spec của binding. BKAI bỏ qua `spec.model_name` (TEI phục vụ model nào thì dùng model đó), nên binding ghi một đằng, chạy một nẻo. LiteLLM và Voyage không ghi token ledger | [đã đọc] | spec `dimension=768` cho Jina → body gửi 768; chunk vượt giới hạn → có cờ `truncated` | C0.6, C1.2 |

### 3.2 Mới nghi (kèm cách kiểm)

| ID | Nghi | Vì sao nghi | Cách kiểm |
|---|---|---|---|
| S01 | Chuỗi hash `audit_log` bị rẽ nhánh khi có 2 lần ghi đồng thời | `repositories/audit_chain_writer.py:62-78` khoá dòng cuối bằng `ORDER BY … LIMIT 1 FOR UPDATE`. Ở READ COMMITTED, snapshot của câu lệnh không thấy dòng mới do bên thắng chèn, nên bên thua đọc lại chính dòng cũ, và hai dòng cùng `prev_hash`. Tenant chưa có dòng nào thì không có gì để khoá | 2 phiên psql: `BEGIN` → cùng gọi `insert_audit_row` cho một tenant → commit → kiểm `row_hash` có hai dòng nối sau cùng một tiền nhiệm không; chạy verifier chuỗi |
| S02 | Bảng giá lớn mất stats âm thầm | `stats_index_repository.py:184-227` gói mọi thực thể vào **một** INSERT, 7 tham số mỗi thực thể; asyncpg giới hạn 32.767 tham số mỗi câu [trích tài liệu asyncpg, chưa chạy], nên khoảng 4.680 thực thể trở lên là lỗi; R1 S21 ghi lỗi stats chỉ được log | nạp sheet 5.000 dòng → grep log `stats_index` lỗi; `SELECT count(*) FROM document_service_index WHERE record_document_id=…` |
| S03 | `guardrail_events` không ghi được dòng nào khi RLS FORCE và GUC workspace đã gắn | `guardrail_repository.py:51-59` lùi `workspace_id='system'` khi thiếu `request_id`; `LocalGuardrail._persist` truyền `tenant_id` có thể là `None` (`local_guardrail.py:979-988`); bảng có FORCE + policy tenant/workspace (`alembic/squashed_baseline.sql:366, 1437, 1481`); lỗi bị nuốt thành `guardrail_persist_failed` | đếm log `guardrail_persist_failed` trên prod; `SELECT count(*) FROM guardrail_events WHERE detected_at > now()-interval '1 day'` so với `guardrail_triggered_total` |
| S04 | DB dựng mới từ squash baseline chỉ có luật VN, thiếu PII, SQLi, injection tiếng Anh, `secret_leak` | baseline chỉ có schema (R1 N5); seed 010f nằm trong `_archive_pre_squash`; seed mới chỉ thêm `prompt_injection_vi`. Có loader thì code dùng **chỉ** hàng trong DB (`local_guardrail.py:769-790`) | `SELECT rule_id, enabled FROM guardrail_rules WHERE record_tenant_id IS NULL;` trên từng môi trường |
| S05 | BKAI cho vector kém khi nhận text chưa tách từ | `bkai_vn_embedder.py:239` gửi `inputs` thô; model card BKAI (PhoBERT) yêu cầu tách từ trước khi encode [chưa trích được; cần mở model card] | mở model card HF; so recall@5 trên golden set: text thô vs text đã qua `shared/vi_tokenizer` |
| S06 | Kreuzberg tự OCR PDF scan trên đường registry và chạy không có trần thời gian | `kreuzberg_markdown_parser.py:129-136`: `ExtractionConfig(output_format=MARKDOWN)`, không đặt `ocr`; `to_thread` không có timeout | nạp một PDF scan 50 trang → đo thời gian, xem log có tesseract không; PDF bệnh lý → worker có bị treo không |
| S07 | Prod đang chạy JWT bằng HS256 | N04 | xem `.env` prod (không in giá trị): có `JWT_PUBLIC_KEY_PATH` không, `APP_ENV` là gì; log boot có `jwt` nào không |

### 3.3 Xác nhận / bác lỗi đã biết

| Mã | Kết quả | Bằng chứng (lượt này) |
|---|---|---|
| R-S2 (lexical, parent-child, graph mở session thường nên không có `SET LOCAL app.tenant_id`) | **Bác phần lớn.** Hook `after_begin` gắn `app.tenant_id` (và `app.workspace_id`) từ contextvar cho mọi session thường. Còn hở ở hai chỗ: khi contextvar chưa gắn (job nền, worker chưa bind) và khi task nền mang contextvar cũ (N12) | `infrastructure/db/session.py:95-167` |
| R1 F10 / M23 (PII lúc nạp và Tier-0 sanitizer không chạy) | **Xác nhận và mở rộng.** `build_sanitizer`/`build_source_validator` không có nơi gọi; `RecapPiiDetector` fail-open khi strategy lỗi. Nếu bật bằng bộ `vn_recognizers` (khi không có redactor nào được truyền), CMND `\b\d{9}\b` và BANK_ACC `\b\d{10,16}\b` sẽ che luôn giá viết liền trong bảng | `safety/registry.py:57, 88`; `safety/pii_detector.py:185-187, 282-308`; `shared/constants/_13_…:133, 137` |
| H5 / F1 (SSRF khi nạp) | **Mở rộng**: allow-list chưa bao giờ được nối và có thể lách (N06); thêm 2 engine OCR tải URL không chặn (N14) | xem N06, N14 |
| H10 (rerank lỗi → thứ tự RRF) | **Mở rộng**: adapter LiteLLM nuốt lỗi nên còn không vào nhánh fallback (N08). Jina và Voyage raise đúng hợp đồng | `reranker/jina_reranker.py:266-301`; `reranker/voyage_reranker.py:248-293` |
| H12 (truy hồi không lọc `state`) | **Mở rộng sang đường stats** (N10) | xem N10 |
| H14 ("ngàn") | **Mở rộng** sang `math_lockdown` và bộ phát hiện lệch giá (N13) | xem N13 |
| R-10 (`/chat/stream` không kiểm quota) | **Mở rộng**: SSE còn không đếm usage (N11). Đường worker hỏng theo hướng ngược lại (N01), và hạn mức tenant là một cổng chết (N02) | xem N01, N02, N11 |
| M34 (bảng có tenant mà không có RLS) | **Mở rộng**: `chat_histories` còn không có cột tenant (N05). Bản vá RLS cho `token_ledger` phải sửa luôn bẫy contextvar (N12) | `alembic/squashed_baseline.sql:243-251` |
| R2 "built-but-not-wired" (`cag`, `proximity_cache`, `resilience`) | **Xác nhận** bằng cách đọc thân tệp; danh sách đủ ở §1 (46 tệp) | §1 |
| R2 §4.3 "cache embedding khoá theo (text, provider, model, dim)" | Đúng cho cache đang chạy ở `query_graph`. `infrastructure/cache/embed_cache.py` thì khoá chỉ theo model + câu đã lowercase, nhưng **không được dùng**, nên không gây hại | `bootstrap.py:245`; grep `embed_cache()` = 0 |

---

## 4. Đối chiếu tier (phần lát này chạm tới)

| Mã | Kết luận cho lát `infrastructure/` còn lại | Bằng chứng |
|---|---|---|
| C0.1 Danh tính, phạm vi, hạn mức | **MỘT PHẦN, có lỗ mới** | Tốt: repo chặn IDOR khi ghi (`conversation_repository.py:170-185`, `ai_config_repository.py:497-517`); schema binding `extra="forbid"` (`interfaces/http/schemas/admin_ai_schemas.py:42-51`). Hỏng: JWT hạ cấp âm thầm (N04); hạn mức worker gãy (N01), hạn mức tenant chết (N02), SSE không đếm (N11); rate limiter không nguyên tử (N15) |
| C0.2 Kho có phiên bản, vòng đời, ACL | **THIẾU ở lát này** | stats phục vụ tài liệu `failed` (N10); allow-list nguồn không nối (N06); OCR không chặn SSRF (N14) |
| C0.3 Logic nghiệp vụ bằng code | **MỘT PHẦN** | stats index là SQL tất định, đếm bằng COUNT chính xác (tốt); policy model chỉ để trang trí (N18) |
| C0.4 Lọc trước theo tenant, ACL, hiệu lực | **MỘT PHẦN** | đọc stats lọc theo bot + `deleted_at` (tốt), nhưng không theo state, ACL hay hiệu lực (N10); `chat_histories` không có tenant (N05); retrieval fallback S8 (đang tắt) chỉ lọc bot + `d.deleted_at` |
| C0.5 Kết thúc an toàn, không fallback âm thầm | **THIẾU ở lát này** | reranker LiteLLM nuốt lỗi (N08); guardrail tắt khi DB lỗi (N07c); quota/feedback lỗi lập trình bị nuốt (N01, N03); `NullVectorStore` báo health xanh (N16); metric fallback không tồn tại (N17) |
| C0.6 Vết có phiên bản | **MỘT PHẦN, có lỗ mới** | Tốt: `monitoring_log` là bản sao bền không FK (`request_log_repository.py:169-192`); `served_chunks` lưu đúng những gì model đã thấy. Hỏng: chunk_refs bị cascade (N09); ledger mất khi restart (N12); feedback không lưu (N03); chuỗi audit có thể rẽ nhánh (S01) |
| C0.7 Bộ đo, golden set | **THIẾU tín hiệu đầu vào** | phản hồi người dùng không bao giờ vào `request_logs` (N03), nên không dựng được vòng đo từ người dùng thật |
| C0.8 Pháp lý tối thiểu | **TRƯỢT** | GDPR erase không xoá, audit nói sai, `chat_histories` ngoài phạm vi xoá (N05) |
| C1.1 Chuẩn hoá tiếng Việt | **MỘT PHẦN** | PII regex che số 9/12 chữ số trong câu hỏi (N07b); "ngàn" (N13); `DAN` khớp "danh" (N07a); markdown decode `errors=replace` (`parser/markdown_parser.py:101`) và Simple decode `errors=ignore` (`ocr/simple_text_parser.py:106, 109`) làm hỏng âm thầm tệp CP1258/UTF-16 |
| C1.2 Truy hồi một lượt | **MỘT PHẦN** | Jina tie-break tất định + giới hạn concurrency theo key (tốt); embed bị cắt âm thầm, binding không khớp (N21) |
| C1.5 Kiểm đầu ra bằng code | **MỘT PHẦN** | `math_lockdown.find_ungrounded_numbers` có nhưng không ai gọi; `extract_numeric_claims` chỉ dùng để quyết có cache không, và thiếu "ngàn" (N13) |
| C2.3 Semantic cache dạng gợi ý | **TRÁI** (như R2) | N13 làm câu trả lời có số kiểu "ngàn" lọt vào cache cosine |
| C2.6, C2.7, C2.10 | ngoài lát / đã tắt | narrate (C2.7) lỗi thì giữ text gốc; `rule_resolver` (C2.10) không nối |

---

## 5. Mẫu làm tốt đáng nhân rộng

1. **Chặn SSRF ngay lúc gửi callback**: `delivery/callback_delivery.py:89-101` resolve lại host ngay trước khi POST (`shared/callback_validator._is_url_safe`), ký HMAC có timestamp (`:110-119`), `httpx` mặc định không theo redirect. Đây là mẫu nên mang sang `document_worker`, `simple_text_parser`, `docling_parser`. Còn hở: chỉ kiểm một lần trước vòng retry, chưa ghim IP đã kiểm.
2. **Outbox đúng một lần**: `repositories/outbox_repository.py:60-92` giữ khoá `SKIP LOCKED` trong chính transaction của người gọi, có rollback khi lỗi.
3. **Chặn IDOR khi ghi bằng UPDATE có lọc tenant**: `conversation_repository.py:162-209` dùng `UPDATE … WHERE id AND record_tenant_id RETURNING`, và message luôn mang tenant của request; `ai_config_repository.py:497-537` gộp kiểm sở hữu vào câu UPDATE để tránh TOCTOU.
4. **Stats trung thực về số lượng**: `stats_index_repository.py:86-136` lọc dải giá theo từng cột (tránh ghép biên của hai cột khác nhau); `count_by_name_keyword` dùng COUNT thật, không `len(rows)` (`:442-503`); join `documents` để tài liệu đã xoá không bao giờ quay lại (`:49-58`).
5. **Allow-list fail-closed khi cấu hình hỏng hết**: `domain_allowlist_validator.py:121-125`; so khớp subdomain chặt (`:178-187`). Chỉ cần sửa thêm phần tiền tố (N06b).
6. **Adapter nhà cung cấp kỷ luật**: Jina/Voyage có circuit breaker, key pool với cooldown 403/429 kèm metric failover, giới hạn concurrency theo key, tie-break tất định (`jina_reranker.py:118-139, 162-185, 331-342`).
7. **Request log mặc định chỉ lưu hash**, plaintext là opt-in có tên rõ (`request_log_repository.py:26-40`; `config/settings.py:125-129`).
8. **Sanitize blob state theo danh sách cho phép**: `jsonb_conversation_state.py:201-220` bỏ khoá lạ, cắt số slot; `SET LOCAL` chỉ nhận chuỗi đã parse thành UUID (`:183-199`). Cùng tinh thần với `db/session.py:95-133`.
9. **Guardrail event không lưu nội dung thô**: PII chỉ lưu số đếm theo loại (`local_guardrail.py:146-172`); luật nằm ở một nguồn sự thật cho cả code lẫn seed (`_default_patterns.py`).
10. **`served_chunks`**: lưu đúng danh sách chunk đã đưa cho model ở mỗi lượt trả lời (migration `20260703_…:1-7`). Đây là mẫu tốt cho C0.6, chỉ cần đặt vào bảng có tenant, RLS và nằm trong phạm vi xoá GDPR.
11. **Parser DOCX duyệt theo thứ tự thân tài liệu**: `parser/docx_parser.py:91-117` giữ bảng dưới đúng heading (sửa lỗi B3). Bản OCR cũ chưa được sửa theo (N14).

---

## 6. Độ phủ

- Đã mở **136/136 tệp** trong `danh-sach/r3a.txt`. Tệp đã comment toàn bộ được mở và đọc phần thân sau header; với vài tệp ORM/metrics, các dòng comment được lọc khi in, còn toàn bộ code đều đã đọc.
- Ngoài danh sách, tôi mở thêm để xác nhận hoặc bác: `interfaces/workers/chat_worker/pipeline.py:365-400`, `application/services/token_budget.py`, `application/use_cases/give_feedback.py`, `interfaces/http/routes/chat.py:95-140`, `interfaces/http/routes/admin_gdpr.py:55-150`, `infrastructure/db/session.py:84-167`, `infrastructure/guardrails/local_guardrail.py:118-175, 748-792, 825-880, 965-1000`, `application/services/guardrail_rule_loader.py:200-266`, `application/events/chat_completed.py:80-141`, `interfaces/workers/chat_worker/callbacks.py:262-290`, `interfaces/workers/document_worker.py:540-582`, `infrastructure/ocr/ocr_factory.py`, `config/settings.py:120-130, 334-412`, `interfaces/http/middlewares/tenant_context.py:385-410`, `DS/ingest_helpers.py:336-410`.
- Soi khoảng 150 vị trí; 21 phát hiện đã đọc code (N01–N21), 7 mục mới nghi (S01–S07), 9 mục xác nhận hoặc bác lỗi đã biết.

đã mở 136/136 tệp
