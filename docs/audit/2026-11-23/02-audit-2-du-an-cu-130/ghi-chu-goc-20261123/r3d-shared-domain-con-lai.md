# R3d — ragbot: shared / domain / config / evaluation / constants còn lại (đọc 23/11/2026)

- Bản đọc: `/home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot`. Mọi đường dẫn dưới đây tương đối với `src/ragbot/` (trừ khi ghi khác).
- Danh sách giao: `ghi-chu-goc-20261123/danh-sach/r3d.txt`, 92 tệp, 15.237 dòng. Đã đối chiếu: 92/92 tệp tồn tại, số dòng khớp danh sách (lệnh `wc -l` từng tệp).
- Chỉ đọc. Không chạy Python, không chạy test. Nhãn: **[đã đọc]** = mở tệp, đọc đúng dòng; **[đã đọc, tính tay]** = lần theo code bằng tay, chưa chạy; **[mới nghi]** = chưa đủ bằng chứng, kèm cách kiểm.
- "Mặc định" = hằng `DEFAULT_*` trong `shared/constants/` + giá trị dự phòng trong 2 bộ dựng `pipeline_config`. Giá trị thật trong `system_config` của DB đang chạy: CHƯA ĐO.
- Repo không đổi: vân tay `find src -type f ! -name '*.pyc' … | md5sum` = `38f3765f2836f04f47cf884d4caf63e0` trước (12:09) và sau (12:30), 652 tệp.
- Sai luật một lần, đã gỡ: tôi lỡ ghi một tệp nháp `importers.txt` vào scratchpad phiên (ngoài repo), đọc xong đã xoá. Không có tệp nào khác ngoài tệp ghi chú này.

Lệnh tái lập (đều chỉ đọc), ví dụ:
```
cd …/ragbot/src/ragbot
sed -n 221,233p shared/constants/_15_m2_neighbor_window_expansion.py   # boilerplate VI + compression ON/500
sed -n 128,132p shared/prompt_compression.py; sed -n 252,286p shared/prompt_compression.py
sed -n 23,37p domain/value_objects/idempotency_key.py; sed -n 62,77p application/use_cases/answer_question.py
sed -n 552,626p shared/bot_limits.py; sed -n 372,377p interfaces/http/routes/test_chat/bot_admin_routes.py
sed -n 297,360p shared/bootstrap_config.py
sed -n 82,103p shared/ingestion_validator.py; sed -n 575,606p application/services/document_service/ingest_stages_store.py
sed -n 54p orchestration/nodes/query_complexity.py; sed -n 120,127p shared/constants/_14_anti_abuse_ip_rate_limit_hon.py
grep -rn "get_with_refresh" .        # 0 nơi gọi ngoài định nghĩa
grep -rn "verify_request_signature" . # 0 nơi gọi
```

---

## 0. Năm phát hiện MỚI nặng nhất

| # | Mức | file:line | Một câu |
|---|---|---|---|
| N1 | **Cao** | `shared/prompt_compression.py:85, 128-132, 256-284`; `shared/constants/_15_m2_neighbor_window_expansion.py:212-213, 221-233`; gọi ở `orchestration/nodes/generate.py:429-455` | Nén prompt **bật mặc định** ở cả code, 2 bộ dựng config và seed: trước khi tới LLM, mỗi chunk văn xuôi bị cắt còn ≤500 ký tự, và regex "boilerplate" (IGNORECASE, không neo đầu dòng) xoá từ "tham khảo:", "nguồn:", "xem thêm …" tới hết dòng. "Giá tham khảo: 1.200.000đ/tháng" mất con số trước khi LLM đọc |
| N2 | **Cao nếu bên gọi không gửi `external_message_id` (CHƯA ĐO)** | `domain/value_objects/idempotency_key.py:36`; `application/use_cases/answer_question.py:62-77, 139`; `interfaces/http/schemas/chat_schema.py:71` | Khoá idempotency của `POST /chat` không có nội dung tin. Thiếu `external_message_id` thì mọi tin sau của cùng user với cùng bot trong 24 giờ trùng khoá: trả lại `job_id` của câu ĐẦU, câu hỏi mới không bao giờ được xử lý |
| N3 | TB | `shared/bot_limits.py:567-568, 604-622`; `interfaces/http/routes/test_chat/bot_admin_routes.py:372-377` | `validate_plan_limits` bỏ mọi khoá không có trong `PLAN_LIMIT_SCHEMA`, rồi ghi ĐÈ cả `plan_limits`. Bốn khoá code đang đọc bị xoá: `allowed_source_domains` (allow-list nguồn chống SSRF/poisoning), `chunking_config`, `sysprompt_rules_disabled` (điều kiện (c) của ngoại lệ ADR-W1-S10), `embedding_text_strategy`. Còn hạ chữ thường mọi `list_str`, làm hỏng regex (`\S`→`\s`) |
| N4 | TB | `shared/bootstrap_config.py:316-344`; 30 nơi gọi, 7 lần mỗi câu hỏi ở `orchestration/nodes/query_complexity.py:118-210` | `get_boot_config` là hàm đồng bộ, mở một kết nối psycopg2 mới mỗi lần hết cache, ngay trong event loop. DB lỗi thì không cache âm, nên mỗi lần gọi chặn tới 3 giây rồi âm thầm trả hằng mặc định (ví dụ `pii_redactor_provider` thành `"null"`). Dùng DSN admin chứ không phải `DATABASE_URL_APP` |
| N5 | TB | `orchestration/nodes/query_complexity.py:54, 174-181, 205-212`; `shared/constants/_14_…:122-127`; `orchestration/nodes/query_decomposer.py:60-63` | Bộ phân loại độ phức tạp đếm `\b\d+\b`, nên "1.500.000" thành 3 số. Câu giá đơn giản kiểu tiếng Việt "Phí ship cho đơn 1.500.000 là bao nhiêu" được 0,9 + 0,4 = 1,3 ≥ 1,2, tức là "complex", và gọi LLM decomposer với lệnh "Be aggressive: over-split" và "split EACH entity (numbers…)". Viết "1500000" thì ra 0,7, tức "simple" |

Phát hiện TB khác: N6 `ingestion_validator` O(N²) chặn event loop (bật mặc định). N7 RAGAS chấm faithfulness = 1,0 khi judge lỗi parse. N8 khoá API xoay vòng trong DB không bao giờ tới embed/rerank. Chi tiết ở §3.

---

## 1. Bảng mọi tệp (92)

Cột "Dùng ở đâu": file:line của câu import (grep `ragbot.<module>` và `from <pkg> import <name>`); "không ai import" = 0 tệp trong `src/ragbot/` ngoài chính nó (có thể vẫn có test hoặc script).

| # | Tệp | Làm gì | Dùng ở đâu | Đã mở |
|---|---|---|---|---|
| 1 | `main.py` | chạy uvicorn + uvloop | script `ragbot-api` (`pyproject.toml:95`); không tệp src nào import | đủ |
| 2 | `config/logging.py` | structlog + contextvars (tenant, workspace, bot, mode…) | `main.py:13`, `infrastructure/db/session.py:58`, `infrastructure/db/uow.py:15`, `infrastructure/llm/dynamic_litellm_router.py:39` (16 tệp) | đủ |
| 3 | `config/settings.py` | pydantic-settings: app, DB, redis, JWT, secret, key map | `bootstrap.py:53`, `document_service/__init__.py:25`, `ingest_helpers.py:25` (15 tệp) | đủ |
| 4 | `shared/api_key_pool.py` | xoay vòng khoá API, cooldown Redis; nhánh đọc khoá từ DB | `bootstrap.py:148, 223`, `reranker_resolver.py:46`, `jina_reranker.py:34` (gọi `.get` :91), `zeroentropy_embedder.py:85`, `jina_embedder.py:140` (10 tệp) | đủ |
| 5 | `shared/chunking_policy.py` | resolve `table_strategy` / `force_strategy` / `style_profile` | `document_service/__init__.py:38`, `ingest_core.py:39`, `ingest_helpers.py:38`, `ingest_phases.py:38` | đủ |
| 6 | `shared/pii_universal.py` | che PII cho audit_log / request_steps / telemetry, opt-in 2 cờ | `application/services/step_tracker.py:23`, `infrastructure/repositories/ai_config_repository.py:31` | đủ |
| 7 | `shared/token_budget.py` | phép tính hạn mức token (pure) | `generate.py:78`, `neighbor_expand.py:67`, `chat_async.py:182`, `chat_worker/pipeline.py:63, 419`, `quota_threshold_notify_hook.py:12` | đủ |
| 8 | `shared/types.py` | NewType, Literal (DocumentState, JobStatus…) | 105 tệp, ví dụ `application/services/token_budget.py:7` | đủ |
| 9 | `shared/anthropic_cache.py` | re-export `_apply_anthropic_cache_control` của router | `structured_output_helper.py:562`, `contextual_chunk_enrichment.py:31` | đủ |
| 10 | `shared/prompt_token_opt.py` | lọc điểm, khử trùng 3-gram, bỏ lịch sử với factoid (mặc định TẮT) | `generate.py:77` | đủ |
| 11 | `shared/embedding_cache.py` | cache vector truy vấn trong Redis, khoá provider+model+dim | `query_graph.py:109`, `retrieve.py:70` | đủ |
| 12 | `shared/autonomy_resolver.py` | dải "autonomy" 0–100 | **không ai import** (chỉ test) | đủ |
| 13 | `shared/request_trace.py` | ghi JSON vết đầy đủ mỗi request (dev/uat) | `persist.py:35`, `generate.py:75` | đủ |
| 14 | `shared/result.py` | Ok/Err, ApiEnvelope | chỉ re-export `shared/__init__.py:31`; grep `ApiEnvelope\|Ok(\|Err(` ngoài 2 tệp này = 0 | đủ |
| 15 | `shared/brand_scope.py` | dò câu "chưa phân phối hãng X" (observe) | `guard_output.py:68` | đủ |
| 16 | `shared/bot_limits.py` | chuỗi resolve plan_limits, schema, validator | 20 tệp: `ingest_core.py:132`, `ingest_stages_enrich.py:93`, `pii_universal.py:30`, `cascade_router_helper.py:33`, `bot_admin_routes.py:373` | đủ |
| 17 | `shared/auto_merge_retrieval.py` | gộp child cùng parent (HiChunk) | **không ai import** | đủ |
| 18 | `shared/text_utils.py` | bỏ từ đệm VN cho nhánh BM25 | `infrastructure/vector/pgvector_store.py:72` (gọi :415) | đủ |
| 19 | `shared/context_utils.py` | LITM reorder, cắt context theo ký tự | `generate.py:70` (gọi :575, :589) | đủ |
| 20 | `shared/bot_bindings.py` | tạo `bot_model_bindings` mặc định | `routes/sync.py:33`, `test_chat/bot_admin_routes.py:22` | đủ |
| 21 | `shared/vn_honorific.py` | dò "anh/chị/em" | **không ai import** | đủ |
| 22 | `shared/chunk_identity.py` | UUID5 (có `chunk_index`) / UUIDv7 | `ingest_stages_store.py:623, 636` | đủ |
| 23 | `shared/perf.py` | timer async | `routes/health.py:28` | đủ |
| 24 | `shared/rate_limit_policy.py` | bảng giới hạn theo path | `middlewares/rate_limit.py:46` | đủ |
| 25 | `shared/chunk_quality.py` | điểm chất lượng chunk (heuristic) | chỉ có trong comment (`chunk_quality/heuristic_chunk_quality_scorer.py:35` bị comment); điểm thật lúc nạp dùng `score_chunk_quality` khác (`ingest_stages_enrich.py:578`) → **chết** | đủ |
| 26 | `shared/context_buffer.py` | gắn 1–2 câu trước/sau cho block nguyên khối | `ingest_stages.py:593`, `ocr/docling_parser.py:21`, `ocr/simple_text_parser.py:25` | đủ |
| 27 | `shared/json_io.py` | orjson wrapper | `pipeline_audit_logger.py:27`, `redis_streams_bus.py:22`, `chat_worker/config.py:14` | đủ |
| 28 | `shared/mime_sniff.py` | đoán MIME theo byte | `ingest_core.py:261`, `parser/registry.py:25` (gọi :139, chỉ zip), `ocr/kreuzberg_parser.py:37` (gọi :265) | đủ |
| 29 | `shared/dedup.py` | Jaccard chunk trùng | **không src**; `scripts/dedup_chunks_per_bot.py:18` | đủ |
| 30 | `shared/proposition_llm.py` | LLM tách mệnh đề | **toàn bộ bị comment**, không ai import | đủ |
| 31 | `shared/single_flight.py` | khoá theo key, LRU | `bot_registry_service.py:38`, `tenant_config_cache.py:47`, `middlewares/rbac.py:49` | đủ |
| 32 | `shared/errors.py` | cây exception + mã HTTP | 92 tệp, ví dụ `ingest_quota_service.py:50` | đủ |
| 33 | `shared/mmr.py` | MMR cosine / trigram | `orchestration/nodes/mmr_dedup.py:17` (gọi :51) | đủ |
| 34 | `shared/condense_gate.py` | vị từ "lịch sử đủ để condense" | `condense_question.py:16`, `understand.py:28` | đủ |
| 35 | `shared/llm_usage.py` | đọc usage, ước lượng token bằng tiktoken | `structured_output_helper.py:306`, `dynamic_litellm_router.py:318` | đủ |
| 36 | `shared/prompt_compression.py` | nén chunk trước khi sinh | `generate.py:76` (gọi :449) | đủ |
| 37 | `shared/sentence_similarity.py` | lexical similarity, cosine | `shared/chunking/strategies.py:374`; import ở infra bị comment | đủ |
| 38 | `shared/ingestion_validator.py` | kiểm chất lượng sau nạp (chỉ log) | `ingest_stages_store.py:101` (gọi :594) + 3 tệp import | đủ |
| 39 | `shared/bootstrap_config.py` | đọc đồng bộ `system_config` (psycopg2, TTL 30 s) | `bootstrap.py:152`, `embedding/registry.py:28`, `model_resolver/service.py:650`, `chunking/blocks.py:13`, `query_complexity.py:36`, `query_decomposer.py:39` (30 nơi gọi) | đủ |
| 40 | `shared/text_normalization.py` | NFC | `text_processing.py:25`, `ingest_core.py:109` (10 tệp) | đủ |
| 41 | `shared/hashing.py` | sha256 sau lower+NFC | `invocation_logger.py:62`, `chunking/__init__.py:832, 899`, `chat_worker/pipeline.py:66` | đủ |
| 42 | `shared/workspace_id_validator.py` | kiểm slug ASCII, fallback UUID tenant | `routes/chat.py` (resolve), `bot_management_service.py:34`, `ingest_core.py:251`, `dto/bot_config.py:166` (17 tệp) | đủ |
| 43 | `shared/hmac_signing.py` | HMAC cho `/sync` | chỉ "touch-import" `interfaces/http/app.py:585` (F401); `verify_request_signature` 0 nơi gọi | đủ |
| 44 | `shared/claim_fidelity.py` | dò mở rộng phạm vi khẳng định (observe) | `guard_output.py:70` | đủ |
| 45 | `shared/markdown_normalizer.py` | CSV → bảng pipe (cờ TẮT) | `document_service/__init__.py:39` (gọi :862) | đủ |
| 46 | `shared/table_shape.py` | phân loại ô theo hình dạng, lọc theo token phân biệt | `document_stats.py:39`, `query_graph.py:111` (gọi :2620, cờ TẮT) | đủ |
| 47 | `shared/degeneration.py` | dò lặp vòng (observe) | `guard_output.py:69` | đủ |
| 48 | `shared/pagination.py` | page_limit | `audit_verifier.py:29`, `audit_repository.py:13`, `routes/sync.py:46`, `test_chat/_shared.py:31` | đủ |
| 49 | `shared/clock.py` | Clock thật / đóng băng | `bootstrap.py:153`, mixin của `model_resolver` (11 tệp) | đủ |
| 50 | `shared/complexity_sizing.py` | cỡ chunk theo độ phức tạp (cờ TẮT) | `shared/chunking/strategies.py:91` | đủ |
| 51 | `shared/prompt_injection_guard.py` | dò tiêm lệnh | **toàn bộ bị comment**, không ai import | đủ |
| 52 | `shared/served_chunks.py` | danh sách chunk đã phục vụ để lưu | chỉ `test_chat/chat_routes.py:23` (harness); đường `/chat` và `/chat/stream` không gọi | đủ |
| 53 | `shared/json_parse.py` | parse JSON LLM 4 chiến lược | **không ai import** (chỉ test) | đủ |
| 54 | `orchestration/state.py` | TypedDict GraphState | 29 tệp, ví dụ `rerank.py:27`, `decompose.py:17`, `graph_retriever.py:13` | đủ |
| 55 | `evaluation/ragas_metrics.py` | đánh giá RAGAS bằng LLM judge | **không src**; `scripts/eval_75q_ragas.py:32` | đủ |
| 56 | `domain/value_objects/versioning.py` | AuthorityScore, ValidityWindow, freshness | `domain/entities/document.py:14`, `document_repository.py:12`, `ingest_document.py:21` | đủ |
| 57 | `domain/value_objects/structural_path.py` | breadcrumb | `value_objects/__init__.py:7`, `entities/document.py:13` | đủ |
| 58 | `domain/value_objects/tenant_scope.py` | ngữ cảnh tenant | `tenant_guard.py:7`, `value_objects/__init__.py:8` | đủ |
| 59 | `domain/value_objects/idempotency_key.py` | khoá idempotency chat / ingest | `answer_question.py:18` (gọi :62), `ingest_document.py:20` | đủ |
| 60 | `domain/entities/conversation.py` | aggregate hội thoại, gộp tin user liền nhau | `answer_question.py:15`, `conversation_repository.py:12`, `repository_ports.py:11` | đủ |
| 61 | `domain/entities/citation.py` | Citation + `validate_citations` | `application/services/citation_policy.py:7`; `CitationPolicyService` đăng ký ở `bootstrap.py:544` nhưng không ai resolve (grep `citation_policy()` = 0) → **chết** | đủ |
| 62 | `domain/entities/message.py` | Message, trần 10.000 ký tự | `answer_question.py:16`, `conversation_repository.py:13`, `chat_worker/callbacks.py:102` | đủ |
| 63 | `domain/entities/document_profile.py` | đặc trưng tài liệu cho AdapChunk | `doc_profile_port.py:30`, `strategy_ports.py:17`, `rule_based_doc_profile.py:39` (7 tệp) | đủ |
| 64 | `domain/events/bot_events.py` | `BotRegistryChanged` | **không ai import** (registry dùng Redis chung + invalidate trực tiếp) | đủ |
| 65 | `domain/events/base.py` | DomainEvent | `bot_events.py:11`, `document_events.py:11`, `chat_events.py:11`, `events/__init__.py:6` | đủ |
| 66 | `domain/events/chat_events.py` | ChatReceived / Answered / Failed… | `answer_question.py:17`, `chat_worker/callbacks.py:21`, `give_feedback.py:17` | đủ |
| 67 | `shared/constants/_07_llm_sampling_defaults.py` | nhiệt độ, SSE, bus, inbox | `constants/__init__.py:15` (chuỗi `import *`, `_08:3`) | đủ |
| 68 | `shared/constants/_03_language_packs_db_driven_pro.py` | khoá prompt, rate limit, giới hạn nội dung | `constants/__init__.py:11`, `_04:3` | đủ |
| 69 | `shared/constants/_17_pipeline_audit.py` | JWT iss, greeting regex, mẫu Điều/Khoản | `constants/__init__.py:25`, `_18:3` | đủ |
| 70 | `shared/constants/_18_admin_all_tenants_analytics_.py` | analytics, context buffer, dò ngôn ngữ VN, late chunking | `constants/__init__.py:26`, `_19:3` | đủ |
| 71 | `shared/constants/_12_multi_stage_retrieval_fallba.py` | multistage, filler, AdapChunk L5, DeepEval | `constants/__init__.py:20`, `_13:3` | đủ |
| 72 | `shared/constants/_23_crm_analytics_readlayer_.py` | cửa sổ CRM | `constants/__init__.py:31`, `_24:3` | đủ |
| 73 | `shared/constants/_22_conversation_state_memory.py` | trần slot, hệ số "k" | `constants/__init__.py:30`, `_23:3` | đủ |
| 74 | `shared/constants/_13_adapchunk_ocr_parser.py` | parser engine, regex PII, header bảo mật | `constants/__init__.py:21`, `_14:3` | đủ |
| 75 | `shared/constants/_08_sentry_otel.py` | circuit breaker, callback SSRF, warmup, SLA | `constants/__init__.py:16`, `_09:3` | đủ |
| 76 | `shared/constants/_16_prompt_token_squeeze.py` | trần context theo intent, top-k, cờ rewrite/MQ | `constants/__init__.py:24`, `_17:3` | đủ |
| 77 | `shared/constants/_26_narrate_prompt_locale_pack.py` | prompt narrate theo ngôn ngữ | `constants/__init__.py:34` | đủ |
| 78 | `shared/constants/_21_streaming_upload.py` | stats index, mẫu mã, dải giá | `constants/__init__.py:29` | đủ |
| 79 | `shared/constants/_25_locale_structure_packs.py` | bộ từ cấu trúc theo ngôn ngữ | `constants/__init__.py:33` | đủ |
| 80 | `shared/constants/_09_message_feedback_thumbs_verd.py` | subject sự kiện, workspace pattern, RAGAS judge, `_LEGACY_ALL` | `constants/__init__.py:17`, `_10:3` | 1–300 đọc thẳng; 300–740 là `_LEGACY_ALL`, kiểm bằng `grep -vn` (434 dòng tên, 6 comment, không code); đã đọc 395–420, 700–740 |
| 81 | `shared/constants/_15_m2_neighbor_window_expansion.py` | neighbor, modality, nén prompt, boilerplate, stopword VI | `constants/__init__.py:23`, `_16:3` | đủ |
| 82 | `shared/constants/_24_structural_markers_by_lang.py` | marker cấu trúc + từ khoá tổng hợp theo ngôn ngữ | `constants/__init__.py:32`, `_26:3`, `_25:42` | đủ |
| 83 | `shared/chunking/blocks.py` | tách block, bảo vệ block nguyên khối | `chunking/__init__.py:106`, `strategies.py:16`, `csv_chunker.py:18` | đủ |
| 84 | `shared/chunking/tenant_style.py` | chuẩn hoá kiểu trình bày của chủ bot (TẮT) | `ingest_stages.py:40`, `chunking_policy.py:30` | đủ |
| 85 | `shared/chunking/coverage.py` | đo phủ ký tự (observe) | `ingest_stages.py:893` | đủ |
| 86 | `orchestration/nodes/query_complexity.py` | điểm độ phức tạp + từ khoá tổng hợp | `retrieve.py:60` (gọi :781), `query_graph.py:57` (gọi :2079, :2832) | đủ |
| 87 | `orchestration/nodes/cascade_router_helper.py` | chọn model theo độ phức tạp (TẮT) | `generate.py:36`, `query_graph.py:312` | đủ |
| 88 | `orchestration/nodes/speculative_retrieve.py` | quyết định giữ kết quả đầu cơ | `retrieve.py:61`, `query_graph.py:84, 309` | đủ |
| 89 | `orchestration/nodes/rewrite_retry.py` | vòng CRAG retry | `query_graph.py:67` | đủ |
| 90 | `orchestration/nodes/rrf_round_robin.py` | RRF có hạn ngạch theo thực thể | **không ai import** (chỉ test) | đủ |
| 91 | `orchestration/nodes/query_decomposer.py` | LLM tách câu (L3) | `adaptive_decompose.py:13` | đủ |
| 92 | `orchestration/system_prompts/context_aware_refusal_template.py` | mẫu sysprompt tham khảo | chỉ re-export `system_prompts/__init__.py:17`; không vào prompt | đủ |

**Code chết hoặc không nối (13):** #12, #14, #17, #21, #25, #29 (chỉ script), #30, #43 (không xác minh), #51, #52 (chỉ harness), #53, #61 (validator), #64, #90; cộng `get_with_refresh` ở #4 và hàm `_understand_greeting_short_circuit` (`query_graph.py:650`, 0 nơi gọi).

---

## 2. Điểm chạm model trong lát này

| ID | Nơi gọi | Model | Mặc định | Đi qua resolver / sổ? | Lỗi thì sao | Mới hay trùng |
|---|---|---|---|---|---|---|
| E1–E4 | `evaluation/ragas_metrics.py:195-216`, dùng ở `:233` (tách claim), `:244` (kiểm claim), `:259` (câu hỏi ngược), `:274` (độ liên quan context) | LLM judge `"openai/gpt-4.1-mini"` ghi cứng (`constants/_09:47`) | chỉ chạy khi chạy script đánh giá | **không**: `litellm.acompletion` gọi thẳng | parse lỗi → claim rỗng → faithfulness **1,0** (N7) | **MỚI** (offline, gửi câu trả lời và chunk của khách ra OpenAI) |
| E5 | `evaluation/ragas_metrics.py:218-229` | embedding `"openai/text-embedding-3-small"` (`_09:48`) | như trên | không | exception nổi lên, hỏng cả lượt | **MỚI** (offline) |
| W1–W2 | hằng `DEFAULT_WARMUP_ENABLED=True`, probe `"ping"` (`constants/_08:159-164`) | LLM + embed lúc khởi động | BẬT | chỗ gọi không thuộc lát: [chỉ thấy hằng] | chỉ cảnh báo | **MỚI** (mỗi lần khởi động tốn một lời gọi) |
| D1 | `orchestration/nodes/query_decomposer.py:173` (thân hàm); wiring ở `adaptive_decompose.py:53-105` | LLM qua `model_resolver.resolve_runtime`; knob `decomposer.model` và `DEFAULT_DECOMPOSER_MODEL="gpt-4.1-mini"` (`_14:161`) **không dùng** (comment ở `adaptive_decompose.py:56-91`) | BẬT (`_14:160`), chỉ chạy khi L1 báo "complex" | có resolver | `[query]` âm thầm; JSON bọc fence cũng thành `[query]` vì dùng `json.loads` thẳng (`:116`), không dùng `json_parse` có sẵn | trùng R2 (adaptive_decompose); thêm: L1 kích hoạt sai với số VN (N5) |
| T1 | `shared/llm_usage.py:20-71` | tokenizer BPE `cl100k_base` (tiktoken, cục bộ) | chỉ khi provider không trả usage | — | không có thì không ước lượng | không phải model thống kê; lưu ý: kết quả ước lượng **không mang cờ** "ước lượng" khi vào sổ token |
| Q1 | `orchestration/nodes/cascade_router_helper.py:96-203` | **code chọn tier model** theo điểm regex | TẮT | resolver | thiếu `complexity_score` → 0,0 → **tier rẻ** (`:80-93`) | quyết định, không phải lời gọi |
| — | `shared/proposition_llm.py` | LLM tách mệnh đề | toàn bộ bị comment | — | — | 0 |
| — | `_26_narrate_prompt_locale_pack.py:34-81` | prompt cho narrate (R1 M7) | narrate TẮT | — | thiếu ngôn ngữ thì rơi về `"vi"` (`:81`): bảng tiếng Anh bị narrate ra tiếng Việt (gắn với R1 L22) | dữ liệu của điểm đã biết |

Lát này thêm **5 điểm chạm offline** (E1–E5) và **2 điểm lúc khởi động** (W1–W2, chưa thấy chỗ gọi). Các điểm trên đường hỏi đều trùng R2.

---

## 3. Lỗi và rủi ro

### 3.1 Mới (chưa có trong mục 0/5 của PHAN-TICH và R1/R2)

| ID | Mức | file:line | Kịch bản hỏng | Test âm (đỏ bản cũ, xanh bản vá) | Nhãn |
|---|---|---|---|---|---|
| N1 | **Cao** | `shared/prompt_compression.py:85` (cờ IGNORECASE cho mẫu không có `^`), `:128-132`, `:256-258` (xoá boilerplate luôn chạy, bất kể độ dài), `:266-284` (cắt ≤ `max_chars`), `:141` (xoá mọi `_` và `*`), `:343-345` (chỉ tha chunk dạng bảng/toàn văn); `constants/_15:212-213` (BẬT, 500), `:222-226` (`Xem thêm…`, `Nguồn\s*:.*`, `Tham khảo\s*:.*`); `generate.py:429-455`; `chat_worker/pipeline_config.py:146-147`; `test_chat/_pipeline_config.py:731-735`; `scripts/init_system_config.py:133-134` | (a) Chunk văn xuôi "Gói Premium dành cho doanh nghiệp. Giá tham khảo: 1.200.000đ/tháng." còn "Gói Premium dành cho doanh nghiệp. Giá" khi tới LLM. Bot từ chối oan hoặc đoán giá. "Nguồn: Thông tư 09/2020/TT-NHNN" bị xoá; "Khách hàng xem thêm điều kiện tại Điều 7" bị cụt. (b) Mỗi chunk văn xuôi dài hơn 500 ký tự (chunk mặc định 1.024, `_00:59`; cha của parent-child còn lớn hơn) chỉ còn các câu đầu ≤500 ký tự, nên dữ kiện ở nửa sau chunk không bao giờ tới LLM. Không có cờ `degraded`. (c) Mã có `_` (ví dụ `SKU_123`) mất dấu gạch dưới | `compress_chunks([{"content":"Gói Premium. Giá tham khảo: 1.200.000đ/tháng."}], language="vi")[0]["content"]` chứa "1.200.000". Chunk 3 câu × 300 ký tự, dữ kiện ở câu 3 → câu 3 có trong `<documents>` gửi LLM. Test hiện có (`tests/unit/test_prompt_compression.py:23-26`) khẳng định "Nguồn:" bị xoá: đó là thiết kế, không phải test âm | [đã đọc, tính tay]; độ dài chunk thật trong DB: CHƯA ĐO |
| N2 | **Cao nếu caller không gửi `external_message_id`** (CHƯA ĐO caller thật gửi gì) | `domain/value_objects/idempotency_key.py:23-37` (dòng 36 `external_message_id or "no-ext-id"`); `answer_question.py:62-77` (trùng khoá → trả `job_id` cũ), `:139` (đăng ký); `schemas/chat_schema.py:71` (`external_message_id: str \| None = None`); TTL 86.400 s (`constants/_04_jwt_auth.py:103`) | User U hỏi bot B "giá gói A?" rồi 5 phút sau hỏi "giá gói B?", cả hai không có `external_message_id`. Cả hai cùng khoá `sha256("chat\|tenant\|bot\|U\|no-ext-id")`, nên lần 2 nhận lại `job_id` của lần 1. Câu B không được đưa vào hàng đợi; caller poll và nhận câu trả lời cho câu A. Áp cho `POST /chat` (202 + job); `/chat/stream` không đi qua use case này | 2 lần `AnswerQuestionUseCase.execute` cùng user, khác `content`, `external_message_id=None` → 2 `job_id` khác nhau và 2 sự kiện outbox. Test hiện có (`tests/unit/test_domain_basics.py:53-60`) chỉ thử khi có id `"x"` | [đã đọc] |
| N3 | TB | `shared/bot_limits.py:565-568` (bỏ khoá lạ), `:604-622` (`list_str` hạ chữ thường); `test_chat/bot_admin_routes.py:372-377` (ghi đè cả `plan_limits`); nơi đọc: `ingest_helpers.py:442` (`allowed_source_domains`), `chunking_policy.py:90` (`chunking_config`), `sysprompt_assembler.py:59` (`sysprompt_rules_disabled`), `document_service/__init__.py:696` (`embedding_text_strategy`); `domain_allowlist_validator.py:85-99` (comment tin rằng validator đã hạ chữ thường `list_str` cho khoá này) | Admin sửa bất kỳ trường nào của `plan_limits` qua route harness (đường ghi duy nhất tìm thấy) thì allow-list nguồn, chính sách chunk và danh sách rule tắt bị xoá im lặng. Không đặt được `allowed_source_domains` qua đường có validator, nên H5 (SSRF lúc nạp) không có lối bật allow-list bằng API. Điều kiện (c) của ngoại lệ ADR-W1-S10 trong CLAUDE.md của dự án không thực hiện được qua admin. Regex `^chào\S*` trong `understand_greeting_patterns` thành `^chào\s*` | `validate_plan_limits({"allowed_source_domains":["a.vn"],"chunking_config":{"force_strategy":"hdt"},"sysprompt_rules_disabled":["rule_17"]})` giữ đủ 3 khoá; `validate_plan_limits({"understand_greeting_patterns":[r"^hi\S*$"]})` giữ nguyên `\S` | [đã đọc]; đường ghi `plan_limits` nào được dùng ở prod: CHƯA ĐO |
| N4 | TB | `shared/bootstrap_config.py:316-333` (mỗi lần hết cache mở một kết nối psycopg2 đồng bộ, timeout 3 s, `_01:12`), `:331-333` và `:340-342` (lỗi thì trả `default`, **không** cache âm), `:284` (DSN admin `DATABASE_URL_SYNC`/`DATABASE_URL`); `:345-349` (cache âm lưu `default` của người gọi ĐẦU, người sau truyền default khác vẫn nhận default đầu) | Postgres chậm hoặc mất mạng: mỗi câu hỏi chạy `classify_query_complexity` với 7 lần `get_boot_config` (`query_complexity.py:118-210`), mỗi lần chặn event loop tới 3 s, tức tới khoảng 21 s cho mọi request đang chạy trong tiến trình. Sau đó hệ âm thầm dùng hằng mặc định: `pii_redactor_provider` thành `"null"`, `lexical_retrieval_provider` thành `"null"`. Bình thường: cứ 30 s mỗi khoá lại một lần connect đồng bộ trên đường nóng | `psycopg2.connect` giả, ngủ 3 s rồi ném `OperationalError` → gọi `get_boot_config(k, d)` 2 lần liên tiếp chỉ chạm DB 1 lần (cache âm), và không chặn loop (chạy trong thread hoặc async) | [đã đọc]; độ trễ thật: CHƯA ĐO |
| N5 | TB | `orchestration/nodes/query_complexity.py:54` (`\b\d+\b`), `:174-181`, `:203-212`; `constants/_14:122-127` (số 0,3, dài /20, ngưỡng 1,2); `query_decomposer.py:60-63` ("split EACH entity (numbers…)", "Be aggressive"); `constants/_14:160` (decomposer BẬT); thêm `has_aggregation_keyword` `:216-237` + `constants/_24:53-72` có "bao nhiêu", làm top_k 15 → 40 (`retrieve.py:778-785`) | "Phí ship cho đơn 1.500.000 là bao nhiêu": 8 từ (0,4) + 3 "số" (0,9) = 1,3, tức "complex" → `adaptive_decompose` gọi LLM với lệnh tách mạnh, có thể tách giá thành nhiều câu con. Cùng câu viết "1500000" thì ra 0,7, tức "simple". Ngày "23/11/2026" cũng thành 3 số. Mọi câu "… bao nhiêu" (giá, không phải đếm) được nâng top_k lên 40. Nếu bật cascade, tier model cũng chọn theo điểm sai này | `classify_query_complexity("Phí ship cho đơn 1.500.000 là bao nhiêu")[0] == "simple"`; `has_aggregation_keyword("Gói A giá bao nhiêu")` không kéo top_k lên 40 | [đã đọc, tính tay] |
| N6 | TB | `shared/ingestion_validator.py:82-103` (so cặp O(N²), mỗi cặp tách từ lại ở `:18-19`), `:96-99` (danh sách `issues` không trần); bật mặc định (`ingest_stages_store.py:576, 580`); worker chạy trong tiến trình API (`config/settings.py:124` `embed_workers_enabled=True`) | Sheet 3.000 dòng (mỗi dòng một chunk, R1) → 4,5 triệu cặp tách từ trong một coroutine không `await`, nên chat của mọi tenant trên tiến trình đó đứng chờ. Chunk dòng có header dài thì Jaccard ≥ 0,95 giữa nhiều cặp, `issues` phình tới hàng triệu chuỗi rồi đổ vào một dòng log | 3.000 chunk giả cùng header → `validate_ingestion` xong dưới 1 s, hoặc chạy ngoài event loop; `len(issues)` có trần | [đã đọc]; thời gian thật: CHƯA ĐO |
| N7 | TB (C0.7) | `evaluation/ragas_metrics.py:136-161, 233-242, 288-300` | Judge trả JSON hỏng hoặc rỗng → `_extract_claims` trả `[]` → faithfulness = **1,0** "vacuously faithful". Câu từ chối cũng được 1,0. Cùng lúc đó, lỗi ở bước kiểm claim/context lại tính là "sai" (`:251-257, 278-284`), nên hai chiều lỗi ngược nhau. Judge cố định `gpt-4.1-mini` (`_09:47`), chạy 1 lượt, không CI. Đây là cùng lớp "RAGAS kẹp NaN thành 1.0" mà spec tier nhắc, còn nguyên trong code hiện tại | judge giả trả `"not json"` → faithfulness = `None` hoặc `KHONG-DAT`, không phải 1,0; báo cáo phải đếm `n_claims=0` riêng | [đã đọc] |
| N8 | Thấp-TB | `shared/api_key_pool.py:292-406` (`DBBackedApiKeyPoolFactory.get_with_refresh`), 0 nơi gọi; mọi adapter gọi `.get()` đồng bộ chỉ đọc khoá từ env (`jina_reranker.py:91`, `jina_embedder.py:140`, `zeroentropy_embedder.py:85`, `bkai_vn_embedder.py:132`, `litellm_embedder.py:68`, `voyage_reranker.py:90`, `zeroentropy_reranker.py:94`) | Admin xoay hoặc thu hồi khoá trong bảng `ai_keys` (docstring hứa "hot reload không restart") thì pool embed/rerank vẫn dùng khoá env cũ. Khoá bị lộ không cắt được bằng admin. `asyncio.timeout(5)` ở `:330` không bao giờ chạy | thu hồi khoá trong `ai_keys` → lần gọi embed kế tiếp (sau TTL) không dùng khoá đó | [đã đọc]; adapter có đường khoá khác qua binding hay không: [mới nghi], kiểm bằng `grep api_key` trong `infrastructure/embedding/*.py` |
| N9 | Thấp | `shared/hmac_signing.py` (cả tệp); `interfaces/http/app.py:585-587` | Docstring mô tả lớp chữ ký `X-Signature` cho `/sync`, nhưng `verify_request_signature` không ai gọi. `/sync` chỉ dựa vào bearer | POST `/sync` sai chữ ký (với tenant có `sync_hmac_secret`) → 401 | [đã đọc] |
| N10 | Thấp | `shared/mime_sniff.py:61-63, 153` | Byte thứ 1024 rơi vào giữa một ký tự UTF-8 nhiều byte (rất hay gặp với tiếng Việt) → `UnicodeDecodeError` → không nhận ra là text → giữ `octet-stream`. Ảnh hưởng đường OCR fallback (`kreuzberg_parser.py:265`) và `/sync` có `raw_bytes` (`ingest_core.py:261`). CSV tiếng Việt dùng `;` (Excel locale VN) bị định tuyến sang markdown (`:159`) | `sniff_real_mime(("a"*1023+"ạ").encode(), "", "application/octet-stream") == "text/markdown"` | [đã đọc, tính tay] |
| N11 | Thấp | `shared/brand_scope.py:25` | Dải `[A-ZÀ-Ỹ]` (U+00C0..U+1EF8) chứa cả chữ thường tiếng Việt (`đ`, `ư`, `ạ`…), nên "chưa phân phối hãng này **được** ạ" trả về brand = "được". Chỉ observe | `detect_denied_brand("Shop chưa phân phối hãng này được ạ", negation_phrases=["chưa phân phối hãng"]) is None` | [đã đọc, tính tay] |
| N12 | Thấp (cờ TẮT) | `shared/table_shape.py:122-128` | Lặp trên `set` token: thứ tự phụ thuộc hash seed của từng tiến trình. Hai token chọn hai tập ứng viên khác nhau thì kết quả khác nhau giữa các worker, nên cùng câu có thể ra hai giá | `PYTHONHASHSEED=0..20`, `discriminating_token_filter("brandx tốt", ["brandx thường","brandy tốt"])` cho cùng kết quả | [đã đọc, tính tay] |
| N13 | Thấp (điều kiện) | `config/settings.py:397`; `shared/request_trace.py:33` | Hai chỗ đọc `os.getenv("APP_ENV")`, không đọc `settings.app.env` (pydantic đọc cả `.env`). Nếu APP_ENV chỉ nằm trong `.env` mà không export: secret HMAC yếu "change-me-in-prod" được chấp nhận, và vết đầy đủ (prompt, câu trả lời thô) bị ghi ra `logs/trace` ở prod. **Đo để bác:** các unit systemd trong `deploy/*.service` đều có `EnvironmentFile=`, `start.sh:3` có `set -a; source .env`, nên hiện an toàn | `.env` có `APP_ENV=production` và secret yếu, không export → `Settings()` báo lỗi; `is_request_trace_enabled()` là False | [đã đọc] |
| N14 | Thấp | `shared/bot_limits.py:98-103, 103, 116-120, 149, 198-203, 301-304` | Sáu knob chủ bot đặt được nhưng không ai đọc (grep tên trong ngoặc = 0 ngoài schema): `enrichment_mode`, `cache_ttl_s`, `priority_tier`, `guard_output_min_score`, `pdf_max_bytes`, `blocks_api_enabled`. Thêm `skip_understand_for_greeting`: hàm chặn ở `query_graph.py:650` không ai gọi. `DEFAULT_GUARD_OUTPUT_MIN_SCORE=0,5` (`_15:109`) lệch với schema 0,15 nhưng cả hai đều chết | test tĩnh: mọi khoá trong `PLAN_LIMIT_SCHEMA` có ít nhất 1 nơi đọc | [đã đọc] |
| N15 | Thấp | `constants/_07:111-129`; `infrastructure/events/redis_streams_bus.py:342, 398-400` | Trần công bằng lúc nạp không có tác dụng với mặc định: theo bot+kênh 5 = tổng 5, theo workspace 10 > tổng; theo tenant (2) bị bỏ (F401). Một bot nạp hàng loạt chiếm hết 5 slot của mọi tenant | 1 bot đẩy 20 tài liệu → bot khác vẫn có slot ngay | [đã đọc]; `concurrency` mà caller truyền vào `subscribe`: CHƯA ĐO |
| N16 | Thấp (tiềm ẩn) | `shared/mmr.py:174-196` | `relevance` lấy `score`. Khi không có reranker, `score` là điểm RRF ≤ 0,0164, còn similarity trong khoảng 0..1, nên thứ tự MMR thành "ít giống chunk đầu nhất trước", rồi `apply_context_char_cap` (`generate.py:575`) cắt theo thứ tự đó. Hiện H10 thường cắt còn 1 chunk ở các mode này nên chưa nổ | 4 chunk điểm RRF, chunk 2 gần giống chunk 1 → chunk 2 không bị đẩy xuống sau chunk lạc đề | [đã đọc, tính tay] |
| N17 | Thấp (opt-in) | `constants/_13:122-199`; `infrastructure/safety/vn_recognizers.py:205` (IGNORECASE); `shared/pii_universal.py:101-108` | Regex địa chỉ có "Số" + IGNORECASE: "số tiền phạt theo Nghị định 100/2019 là bao nhiêu" bị che tới hết câu (tối đa 80 ký tự). CMND `\b\d{9}\b` che giá "150000000"; BANK_ACC che số 10–16 chữ số. `DefaultRedactor` không dùng mẫu SĐT có dấu cách, nên "0901 234 567" lọt vào audit_log | khi bật PII: câu trên giữ "Nghị định 100/2019"; "0901 234 567" bị che ở surface audit | [đã đọc]; recognizer nào chạy ở prod: [mới nghi] (provider mặc định `"null"`, `_13:100`) |
| N18 | Thấp | `constants/_16:23-27` | Comment viện dẫn ngưỡng ">2900 **tokens**" của Chroma, nhưng hằng là 2.900 **ký tự** (khoảng 800–1.000 token tiếng Việt). Cộng với N1: factoid thấy khoảng 5 mẩu ≤500 ký tự | — (ghi phiếu đo khi chỉnh) | [đã đọc] |
| N19 | Thấp | `constants/_22:40-45` → `infrastructure/conversation_state/jsonb_conversation_state.py:323-336` | Bộ parse giá thứ ba (ngoài `number_format` và `query_range_parser`): "1500k" ra 1.500 rồi bị loại dưới sàn 10.000; "1.5k" thành "15" × 1000 = 15.000 | `_extract_prices("1500k") == [1500000]`; `_extract_prices("1.5k") == [1500]` | [đã đọc, tính tay] |
| N20 | Thấp | `shared/dedup.py:59-60`; `scripts/dedup_chunks_per_bot.py:44-47` | Khi `--apply`: hai chunk Jaccard ≥ 0,85 (chunk dài, chỉ khác giá) thì giữ chunk CŨ, gắn cờ `deduped` cho chunk MỚI. Giá cũ thắng | 2 chunk 50 từ chỉ khác giá, chunk mới tạo sau → chunk mới không bị gắn cờ | [đã đọc] |
| N21 | Thấp | `shared/text_utils.py:10-15, 40`; `pgvector_store.py:415` | Danh sách từ đệm VN ghi cứng, áp cho mọi bot. Knob `vn_filler_tokens` (docstring, `_12:91-100`) không được nối. Xoá cả "không", "cho", "với", "đi" khỏi nhánh BM25 ("cho thuê" thành "thuê") | `strip_vn_filler_tokens` nhận override từ `system_config` | [đã đọc] |
| N22 | Thấp (cờ TẮT) | `shared/prompt_token_opt.py:112-156`; `_16:18` | Khi bật: khử trùng 3-gram ≥ 0,85 trên chunk dòng bảng có header dài → hai dòng khác giá bị coi là trùng, mất một dòng | 2 chunk dòng cùng header, khác giá → giữ cả 2 | [mới nghi]; kiểm bằng test trên |
| N23 | Thấp (cờ TẮT) | `cascade_router_helper.py:80-93, 167` | `complexity_score` chỉ có khi node L1 chạy. Intent `multi_hop` đi thẳng `_router_route` (R2 §1.2 #3), không có điểm, nên rơi về 0,0, tức tier RẺ cho câu khó nhất | state multi_hop không có điểm, cascade bật → không chọn tier rẻ | [đã đọc] + luồng theo R2 |
| N24 | Thấp | `config/logging.py:178-185` | `clear_request_context` không reset `tenant_id_ctx`, `bot_id_ctx`, `record_bot_id_ctx`, `mode_ctx`… Docstring worker (`document_worker.py:194-197`) nói nhờ hàm này mà không lộ sang tin sau. Thực tế cô lập là nhờ `asyncio.create_task` chép context (`redis_streams_bus.py:524, 635`) | gọi 2 handler nối tiếp trong cùng một task → handler 2 không thấy tenant của handler 1 | [đã đọc] |
| N25 | Thấp | `domain/entities/message.py:47-50`; `constants/_03:76`; `chat_worker/callbacks.py:102` | Câu trả lời dài hơn 10.000 ký tự → `InvariantViolation` lúc lưu tin trợ lý | answer 10.001 ký tự → lưu được, hoặc cắt có cờ | [đã đọc]; tác động thật tuỳ trần token đầu ra |
| N26 | Thấp | `shared/constants/_03:72`; `_09:242` | `DEFAULT_BOT_ID = "1774946011723"` trông như id bot thật của một tenant, nằm trong hằng dùng chung. Grep ngoài constants = 0 nơi dùng | grep literal ra 0 | [đã đọc] |
| N27 | Thấp (vệ sinh dữ liệu) | thư mục `ragbot/logs/trace/` của **bản chép audit** | 2.908 tệp vết request (prompt, câu trả lời thô, có thể chứa PII) nằm trong bản chép. Đếm bằng `ls \| wc -l`, **không mở nội dung**. Cùng lớp với L19 | bản chép không chứa `logs/trace` | [đã đo số tệp] |

Thấy ngoài lát (ghi lại, không chấm): `application/use_cases/answer_question.py:55` gọi `TenantGuardService.assert_owns(cmd.record_tenant_id, cmd.record_tenant_id)`, tức so tenant với chính nó, luôn qua [đã đọc]. Không gây rò vì tenant lấy từ JWT, nhưng đây là một "cổng" chưa từng chặn được gì.

### 3.2 Xác nhận hoặc bác lỗi đã biết

| Lỗi đã biết | Kết quả | Bằng chứng |
|---|---|---|
| H14 "ngàn" (number_format) | ngoài lát. **Xác nhận lớp lỗi rộng hơn**: có thêm bộ parse giá thứ 3 sai với "1500k" (N19), và L1 đếm "1.500.000" thành 3 số (N5) | `_22:40-45`; `query_complexity.py:54` |
| M23 PII lúc nạp không chạy | **xác nhận thêm nguồn**: provider mặc định `"null"` (`_13:100`); `pii_redaction_enabled` và `pii_redaction_universal` mặc định False (`bot_limits.py:126, 134`); bootstrap_config lỗi DB thì rơi về `"null"` (N4) | như cột trái |
| L25 `gpt-4.1-mini` ghi cứng | **xác nhận, thêm 4 chỗ**: `DEFAULT_RAGAS_JUDGE_MODEL` (`_09:47`), `DEFAULT_DEEPEVAL_JUDGE_MODEL` (`_12:227`), `DEFAULT_DECOMPOSER_MODEL` (`_14:161`, knob chết), `DEFAULT_METADATA_EXTRACTION_FALLBACK_MODEL="gpt-4.1-nano"` (`_17:130`) | — |
| R1 M6 enrichment "theo `settings.enrichment` [chỉ thấy tên]" | **đã đọc**: `EnrichmentSettings.enabled = False` (`config/settings.py:322`) | — |
| R1 "Điểm không xử lý" | **xác nhận**: marker VN chỉ có `("Chương","Phần","Mục","Điều")` (`_24:28`), không có Khoản hay Điểm. Mẫu keyword stage (`_12:29-31`) đòi số sau "Điểm" trong khi điểm dùng chữ a, b, c, nên không bao giờ khớp. `DEFAULT_ARTICLE_REF_PATTERNS` (`_17:97-103`) không có Điểm, không có số hiệu văn bản ("59/2020/QH14"), không nhận "Điều 10a" (`\d{1,4}\b`) | — |
| R2 R-S1 (ghi `state[...] =` tại chỗ không tới state cuối) | **vẫn [mới nghi]**. `orchestration/state.py:237-245` khai báo các khoá này kèm comment "declared so the reducer keeps them"; `retrieve.py:1984` lại nói ghi tại chỗ không lan truyền. Khai báo khoá không biến phép ghi tại chỗ thành cập nhật kênh. Cách kiểm giữ nguyên như R2 | — |
| R2 "`rewrite` chạy một mình không có try/except" | **xác nhận cho đường retry**: `rewrite_retry.py:32` gọi `await rewrite(state)` không bọc; LLM lỗi trong vòng CRAG retry làm hỏng cả lượt. Thêm: `n_chunks_after` (`:35`) đọc chunk TRƯỚC khi truy hồi lại, nên đặt tên sai | — |
| R2 grounding chỉ đọc 500 ký tự mỗi chunk | **xác nhận nguồn hằng**: `DEFAULT_GROUNDING_CONTEXT_PREVIEW_CHARS=500` (`_16:200`) | — |
| M27 semantic cache | **thêm**: `resolve_semantic_cache_threshold` nhận ngưỡng per-bot tới 0,0 (schema min 0,0, `bot_limits.py:160-165`; chỉ cảnh báo ở `:528-535`). Đặt 0,5 là cache trả câu của câu hỏi khác | — |
| M29 `/chat/stream` lấy `user_id` từ body | **bác giả thuyết phụ của tôi**: fallback `DEFAULT_CONNECT_ID="test-user"` (`chat_stream.py:151`) không bao giờ chạy, vì `ChatRequest.user_id` có `min_length=1` (`chat_schema.py:66`). Không có chuyện mọi user dùng chung một lịch sử | — |
| Ngưỡng phân loại heuristic | **mẫu tốt, đã sửa**: STRONG 0,90 > ngưỡng 0,85 > WEAK 0,80 (`_21:226-238`); comment ghi rõ lỗi cũ "0.85 >= 0.85" | — |

---

## 4. Đối chiếu tier (`~/application/notes/ai-doanh-nghiep-tier-dac-ta.md`), phần thuộc lát này

| Mã | Kết luận cho lát | Bằng chứng chính |
|---|---|---|
| C0.1 | MỘT PHẦN | TỐT: `DATABASE_URL_APP` bắt buộc (`settings.py:222-236`), CORS chặt ở env nghiêm (`:133-190`), rate limit fail-closed (`_03:131`). XẤU: idempotency nuốt câu hỏi (N2); trần token tenant chỉ cảnh báo (`DEFAULT_TENANT_TOKEN_CAP_ENFORCE_PREFLIGHT=False`, `_03:98`); `can_answer` chỉ chặn trước lời gọi, theo bot (`token_budget.py:81-95`); công bằng lúc nạp không có tác dụng (N15) |
| C0.2 | THIẾU (domain có khung, không nối) | `ValidityWindow`, `AuthorityScore` có (`versioning.py:18-47`); `DocumentState` Literal có `SUPERSEDED` (`types.py:64-72`) nhưng runtime dùng `active`/`failed` (R1); `GraphState` không có ngày tra cứu (`state.py`); allow-list nguồn không đặt được qua admin (N3) |
| C0.3 | MỘT PHẦN | code quyết: `table_shape` theo hình dạng, `query_complexity`, cascade theo điểm. Nhưng decomposer được dặn "over-split" (N5) và câu từ chối dựa vào LLM tự đọc điểm reranker (`context_aware_refusal_template.py:84-106`) |
| C0.5 | MỘT PHẦN | âm thầm: bootstrap_config lỗi DB → hằng (N4); redactor lỗi → giữ nguyên văn (`pii_universal.py:218-227`); quá 200.000 ký tự thì bỏ qua che (`:208-217`); nén prompt mất dữ kiện không cờ (N1). Tốt: lỗi decomposer → `[query]` có log |
| C0.6 | MỘT PHẦN | `request_trace` chỉ dev/uat (đúng); `served_chunks` chỉ harness (#52); `ChatAnswered` không có phiên bản prompt/model (`chat_events.py:56-73`); token ước lượng không gắn cờ (`llm_usage.py:46-71`) |
| C0.7 | THIẾU | RAGAS: faithfulness 1,0 khi judge lỗi (N7), judge cố định một họ model, 1 lượt, không CI; ngưỡng cổng là hằng (`_07:51-63`) |
| C0.8 | MỘT PHẦN | PII universal opt-in, mặc định TẮT (`_13:117`); regex có lỗ (N17); băm không muối (`hashing.py:10-27`); 2.908 tệp vết trong bản chép (N27) |
| C1.1 | MỘT PHẦN | TỐT: NFC thống nhất (`text_normalization.py`), workspace ASCII. XẤU: số kiểu VN làm lệch phân loại (N5); "bao nhiêu" vừa là "bao nhiêu tiền" vừa là "bao nhiêu cái" (`_24:57-58`); từ đệm xoá "không" (N21); MIME cắt giữa ký tự (N10); brand regex (N11); không nhận số hiệu văn bản (§3.2) |
| C1.2 | MỘT PHẦN, có lỗi giảm recall âm thầm | nén 500 ký tự + xoá "tham khảo/nguồn/xem thêm" (N1); trần 2.900 ký tự (N18); MMR thang điểm (N16) |
| C1.3 | THIẾU trong lát | mẫu từ chối giao cho LLM tự đọc "reranker score" mà nó không được thấy (`context_aware_refusal_template.py:89-103`); `claim_fidelity` chỉ observe, mặc định không có cụm từ (`claim_fidelity.py:15-22`) |
| C1.4 | [mới nghi] AC-02 | mặc định `temperature=0.3`, `top_p=0.4` (`_07:6, 18`); binding chèn `temperature` + `top_p=1.0` (`bot_bindings.py:107-129`). Model không còn nhận `temperature` có trả 400 không: kiểm ở router (`dynamic_litellm_router.py`), ngoài lát |
| C1.5 | MỘT PHẦN | kiểm tất định có (degeneration, brand, claim) nhưng chỉ observe; `validate_citations` chết (#61) và không kiểm `quote_span` là chuỗi con (`citation.py:16-47`) |
| C1.6 | MỘT PHẦN | luật trước LLM: heuristic 2 tầng (tốt); L1 regex độ phức tạp (lỗi N5); hàm bỏ understand cho lời chào là code chết |
| C1.8 | MỘT PHẦN | idempotency (N2); khoá embedding cache đủ provider+model+dim (tốt); ngưỡng semantic cache per-bot tới 0,0 (§3.2) |
| C2.x | built-but-not-wired | `auto_merge_retrieval`, `rrf_round_robin`, `proposition_llm`, `json_parse`, `complexity_sizing` (TẮT), cascade (TẮT, N23), `tenant_style` (TẮT) |

---

## 5. Mẫu làm tốt đáng giữ

1. `shared/workspace_id_validator.py:41, 68`: `re.ASCII` + `fullmatch`; thiếu slug thì về UUID tenant và có cảnh báo (`:99-106`).
2. `shared/embedding_cache.py:34-52`: khoá có provider + model + dim; thiếu model thì để `"unknown"` hiện trong khoá và có log, không gom âm thầm.
3. `shared/chunk_identity.py:52-112`: UUID5 có `chunk_index`, rút từ lỗi mất dữ liệu (2 dòng trùng nội dung đè nhau); nơi gọi truyền đúng (`ingest_stages_store.py:625-634`).
4. `shared/condense_gate.py`: một vị từ dùng chung thay cho 2 bản chép từng lệch nhau. Đây là cách chữa đúng lớp lỗi "hai bản thì sẽ lệch".
5. `shared/api_key_pool.py:228-236`: Redis chỉ giữ sha256 rút gọn của khoá, không giữ khoá.
6. `config/settings.py:222-236`: không có `DATABASE_URL_APP` thì không khởi động (fail-closed), trừ khi đặt cờ thoát hiểm có tên rõ.
7. `shared/chunking/coverage.py`: đo phủ theo offset ký tự, thuần hàm, có ánh xạ ngược về offset gốc. Nên chuyển từ observe sang cổng sau khi đặt nó TRƯỚC bước làm sạch (R1 F2).
8. `constants/_08:28-49`: chế độ circuit breaker theo tỉ lệ, kèm số đo (236 lỗi, 0 lần mở) và phép tính nhị thức cho cỡ cửa sổ. Quyết định ngưỡng từ đo, không đoán.
9. `constants/_08:98-105`: kiểm SSRF lúc gửi callback, bật mặc định, có lý do DNS-rebinding.
10. `shared/hmac_signing.py:40-110`: `compare_digest`, danh sách thuật toán đóng. Đúng kỹ thuật, chỉ thiếu nối (N9).
11. `constants/_21:226-238`: ngưỡng heuristic hai tầng nằm hai phía ngưỡng, comment chỉ rõ lỗi cũ.

---

## 6. Còn CHƯA ĐO trong lát

- Caller thật của `POST /chat` có gửi `external_message_id` không (quyết định mức N2).
- Độ dài chunk thật trong DB và tỉ lệ chunk chứa "tham khảo:" / "nguồn:" / "xem thêm" (quyết định độ rộng N1).
- Thời gian chặn event loop của N4 và N6 trên máy thật.
- Đường ghi `plan_limits` nào được dùng ở prod (N3).
- `concurrency` thật truyền vào `subscribe` (N15).

---

đã mở 92/92 tệp (91 tệp đọc trọn; `_09_message_feedback_thumbs_verd.py` đọc trọn 1–300, 395–420, 700–740, đoạn 300–740 còn lại kiểm bằng `grep -vn` là chỉ danh sách tên).
