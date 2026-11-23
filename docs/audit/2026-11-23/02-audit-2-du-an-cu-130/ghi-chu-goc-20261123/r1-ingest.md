# R1 — ragbot: luồng nạp tài liệu (upload → sẵn sàng truy hồi)

> **Phạm vi:** lát NẠP của ragbot. Bản chép `/home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot`.
> **Đối chiếu bản gốc (đo 23/11):**
> - `diff -rq src <repo>/src | grep -vc __pycache__` = 0;
> - `diff -rq alembic …` = 0;
> - `scripts/init_system_config.py` giống hệt;
> - repo gốc `git rev-parse --short HEAD` = `23d9006`, `git status --porcelain -- src alembic` rỗng.
>
> **Cách làm:** đọc code bằng `sed`/`grep`. **Không chạy test, không chạy code repo, không đọc DB thật.** Mọi hành vi ghi dưới đây đều là "đã đọc code, chưa chạy". Số liệu DB thật (giá trị `system_config` đang chạy, role DSN) đều là **CHƯA ĐO**.
> **Quy ước:** đường dẫn tính từ `src/ragbot/` nếu không ghi khác; `alembic/…` và `scripts/…` tính từ gốc repo. Nhãn [đã đọc] = đã mở và đọc đoạn code đó; [chỉ thấy tên] = mới thấy qua grep hoặc tên, chưa đọc thân.
> `README.md` của thư mục audit **không** dùng làm bằng chứng.

---

## 0. Tóm tắt (5 phát hiện nặng nhất, chi tiết ở §4)

1. **SSRF ở bước nạp** [đã đọc]. Worker GET `source_url` bất kỳ (http/https, `follow_redirects=True`) trước mọi kiểm tra. Không có chặn IP nội bộ. Allow-list nguồn chạy SAU khi đã fetch, chỉ khi bật opt-in, và fail-open.
2. **Bước làm sạch xoá header bảng: CÒN ĐÚNG ở HEAD** trên đường chính `/documents/create` → worker [đã đọc]. Parser CSV/Sheets/XLSX nhét header vào mỗi dòng. Worker nối thành text, rồi `_clean_document_text` xoá mọi dòng lặp ≥3 lần và ngắn <100 ký tự, gồm header, dòng `|---|`, `## section`, và cả dòng dữ liệu trùng.
3. **Đổi embedding → vector NULL không tự hồi phục khi nạp lại** [đã đọc]. Nạp lại đi theo nhánh incremental: so `content_hash` theo `chunk_index`, không xét `embedding IS NULL`, không xét model. Chunk "không đổi" giữ NULL. Kết quả: tài liệu chuyển `failed` trong khi job báo `success`.
4. **Trạng thái không trung thực và không chặn phục vụ** [đã đọc]:
   - finalize ra `failed` nhưng không raise, nên worker vẫn phát `DocumentIngested` và đặt job `success`;
   - lỗi cuối (terminal) trước finalize để tài liệu kẹt `DRAFT`, recovery phát lại mỗi giờ, không có trần;
   - truy hồi vector không lọc theo `documents.state`.
5. **Kho không có phiên bản, hiệu lực, ACL** [đã đọc]:
   - `validity_window=None`, `acl=()`, `"acl": []` ghi cứng; cột hiệu lực và `superseded_by` đã bị drop;
   - `documents.version` chỉ là bộ đếm; nạp lại ghi đè `raw_content` và chunk tại chỗ;
   - `corpus_version` ghi cứng `1`; cột `access_groups` không bao giờ được ghi.

Số điểm chạm model ở luồng nạp: **10** (§2). Trong đó **3 điểm bật theo mặc định trong code**: OCR khi registry trượt, embedding, tách từ underthesea. Với VLM, mặc định code là `vlm_provider="null"`, tức TẮT. Giá trị thật trong DB là CHƯA ĐO.

---

## 1. Luồng nạp

### 1.1 Các cửa vào

| Cửa vào | file:line | Ghi chú |
|---|---|---|
| `POST /documents/create` (partner, đường chính) | `interfaces/http/routes/documents.py:91-192` | 202, bất đồng bộ qua outbox → worker. [đã đọc] |
| `POST /documents/rechunk`, `/rechunk-by-id` | `documents.py:231-314` → `application/use_cases/rechunk_document.py:75-203` | Xoá chunk trước, xếp hàng nạp sau. [đã đọc] |
| `POST /ragbot/sync/documents` (đồng bộ, trong request) | `interfaces/http/routes/sync.py:428-614` | Gọi `DocumentService.ingest()` trực tiếp, có `raw_bytes` nếu có `mime_type`. [đã đọc] |
| test_chat add/upload (demo/admin) | `interfaces/http/routes/test_chat/document_routes.py:171-480` | INSERT `documents` + outbox, nguồn `local://` lưu `raw_content`. [đã đọc lướt] |
| upload-stream | `interfaces/http/routes/documents_stream_upload.py` | **Không mount**, theo docstring dòng 1-6: stream không có consumer. [đã đọc docstring] |

Phần dưới đi theo đường chính `/documents/create`. Chỗ nào `/sync` khác thì ghi chú.

### 1.2 Các stage theo thứ tự

| # | Stage | file:line | Làm gì | Điều kiện lỗi / ghi chú |
|---|---|---|---|---|
| S0 | Xác thực, RBAC, tenant | `documents.py:83-88, 96, 103-113` | `record_tenant_id` lấy từ `request.state` (JWT), không lấy từ body; `require_permission_dep("document","ingest")`; resolve bot theo 4 khoá `(tenant, workspace, bot_id, channel)` | thiếu tenant → 403; bot không có → 404. [đã đọc] |
| S0b | Idempotency (BE-to-BE) | `documents.py:117-161` | header `X-Idempotency-Key` → `check_and_record` theo tenant + workspace | key quá dài → 400; trùng → trả job cũ. [đã đọc] |
| S0c | Hạn mức nạp/ngày | `documents.py:167-169` → `interfaces/http/_ingest_quota_guard.py` | `SELECT FOR UPDATE` + tăng đếm trong session RLS | vượt → 429. `/sync` **không** gọi bước này (`sync.py:428-614`). [đã đọc] |
| S1 | **Đăng ký tài liệu** | `application/use_cases/ingest_document.py:54-155` | `tool_name = slugify(name)[:255]` (dòng 65); dòng còn sống `(tenant, bot, tool_name)` thì dùng lại PK (75-112); `Document.new_draft(state=DRAFT, version=1, content_hash="pending", validity_window=None, acl=())` (93-106); `doc_repo.save`, `job_repo.create(kind="document.ingest")`, outbox `DocumentUploaded` | Ba lần ghi ở **ba transaction riêng**: `document_repository.py:115-146`, `job_repository.py:34-45` tự commit; chỉ outbox nằm trong UoW (`infrastructure/db/uow.py` `commit`). Dùng lại dòng cũ thì đặt ngay `state=DRAFT`, `version=1` trên tài liệu đang sống (`document_repository.py:122-139`). [đã đọc] |
| S2 | Bus → worker | `interfaces/workers/outbox_publisher.py` [chỉ thấy tên], `infrastructure/events/redis_streams_bus.py:335-558` | Redis Streams at-least-once, dedup bằng `event_inbox`, XACK sau khi mark; `recover_pending_messages` khoảng 60 s một lần với `min_idle_ms=30_000` (503-508, 572-); DLQ sau `DEFAULT_BUS_DLQ_MAX_DELIVERIES` | xem N1 (§4.2). [đã đọc] |
| S3 | Worker nhận việc | `interfaces/workers/document_worker.py:188-310` | bind tenant/bot/trace; bind **workspace GUC** (304); job → `running` (310); tạo `request_logs` + `StepTracker` (320-378, lỗi thì bỏ qua) | xem N2 (§4.2). [đã đọc] |
| S4 | **Lấy nội dung** | `document_worker.py:394-466` | nguồn `local://` → đọc `documents.raw_content WHERE deleted_at IS NULL` (400-425); URL Google → `to_export_url` (455-467) | `local://` mà mất `raw_content` → `RuntimeError` (terminal, 559-565). [đã đọc] |
| S5 | **Parse** (registry) | `document_worker.py:477-530`; `infrastructure/parser/registry.py:97-179` | VLM nếu là ảnh và bật (477-480); `_fetch_url_bounded` trần 500 MiB (102-137, 493-498); `detect_parser_robust` (mime/ext → sniff byte); `parser.parse` → **nối mọi `content` bằng `"\n\n"`** (514-516); metadata của parser bị bỏ | `_RemoteBodyTooLarge` → terminal (531-535); lỗi khác → warning rồi rơi xuống OCR (536-543). [đã đọc] |
| S6 | **OCR fallback** | `document_worker.py:545-557`; `infrastructure/ocr/ocr_factory.py:47-95`; `infrastructure/ocr/kreuzberg_parser.py:164-208` | `container.ocr().parse(source_url)` **fetch lại** URL; trả `Block` (type/atomic) + `language=DEFAULT_LANGUAGE` | text rỗng → `RuntimeError("empty document text after parse")` (566). Lần fetch lại không có trần trước khi tải: `r.content` (216-222), sau đó mới so `max_bytes` (170-174). [đã đọc] |
| S7 | Dựng `DocumentService` | `document_worker.py:569-666` | narrate (mặc định tắt), CR provider, stats repo, `corpus_version_service` | lỗi dựng narrate → `None`. [đã đọc] |
| S8 | `ingest()` mở đầu | `application/services/document_service/ingest_core.py:176-302` | sniff MIME (chỉ khi có `raw_bytes`); U1 validate (276-285, **thiếu tenant chỉ warning**); allow-list nguồn (295-302) | `SourceNotAllowedError` → 422. Bước này chạy sau khi worker đã fetch. [đã đọc] |
| S9 | U2 parse (chỉ `/sync`) | `ingest_core.py:313-343`; `document_service/__init__.py:794-863` | có `raw_bytes` → registry → `(joined, parser_row_chunks)` | worker **không** truyền `raw_bytes` (`document_worker.py:669-682`), nên U2 là passthrough và `parser_row_chunks=None`. [đã đọc] |
| S10 | PII, trần kích thước, dedup | `ingest_core.py:346-453` | PII redaction (346-352); `len(content) > 500_000` → `ValueError` (376-383); dedup theo `source_url` (391-416) và theo `content_hash` khi không reindex (428-453) | PII thực tế không bao giờ chạy (F10). Worker luôn truyền `existing_doc_id`, nên dedup hash bị bỏ qua. [đã đọc] |
| S11 | Ghi `documents` | `ingest_core.py:456-550` | reindex: `UPDATE … version=version+1, raw_content, metadata_json` (459-482); mới: `INSERT … state='active', acl=[] ON CONFLICT uq_doc_tool DO UPDATE` (499-549) | commit trước khi có chunk. [đã đọc] |
| S12 | **U3 làm sạch, chuẩn hoá** | `document_service/ingest_stages.py:274-390`; `document_service/text_processing.py:78-105` | Tier-0 sanitizer (310-328, **không bao giờ được nối**, F10); `_clean_document_text`: NFC (82), sửa gạch nối (84), xoá prompt-injection (86), gộp dòng trống, **xoá dòng lặp ≥3 và <100 ký tự** (96-101), gộp khoảng trắng; LLM metadata (374-388, mặc định tắt) | `ingestion_cleaning_enabled` mặc định `True` (296-297). [đã đọc] |
| S13 | **U4 chunk** | `ingest_stages.py:392-956` | whole-doc nếu `len < whole_doc_threshold_chars` và không phải CSV và ≤2 topic (147-173, 409-440, mặc định bật, ngưỡng code 1500, seed 4000); parent-child nếu bật (482-527, **đứng trước** mọi nhánh bảng); còn lại: `promote_vn_hierarchical_headings` → `analyze_document` → `select_strategy` → `apply_cross_check` → `force_strategy` (586-679); `parser_preserve` chỉ khi có `parser_row_chunks` từ excel/sheets (767-772); còn lại `smart_chunk` (774-779); gộp orphan trừ chiến lược hàng (798-809) | **kiểm phủ số và phủ ký tự chỉ quan sát** (868-909), so với `ctx.content` **sau khi đã làm sạch**; tiến độ 20% (912-916). [đã đọc] |
| S14 | U5 làm giàu | `document_service/ingest_stages_enrich.py:120-633` | row-gate (190); CR #1 (214-219, 310-440); CR #4 (243-298); enrich cũ (454-551); điểm chất lượng chỉ quan sát (578-594); `persist_chunks` = text đã làm giàu khi `enriched_prefix_persist_in_content` (mặc định `True`, 600-616) | lỗi LLM → giữ chunk gốc, không báo lên. [đã đọc] |
| S15 | U6 tách từ VN | `ingest_stages.py:958-1037`; `shared/vi_tokenizer.py:117-190` | underthesea trên `persist_chunks`; che mã/số hiệu trước khi tách (`_protect_codes` 48-64) | lỗi hoặc quá dài → giữ text gốc. [đã đọc] |
| S16 | Chọn chunk cần embed (incremental) | `ingest_core.py:599-706` | `new_chunk_hashes` = sha256(text đã làm giàu)[:N]; đọc `chunk_index, content_hash` cũ (628-636); trùng hash → `unchanged` (656-657), **không xét embedding NULL hay model** | (F3). [đã đọc] |
| S17 | **U7 embed** | `document_service/ingest_stages_store.py:154-573`; `document_service/__init__.py:358-562` | spec = per-bot binding → fallback `system_config` (`__init__.py:381-424`); chiến lược embed-text auto (224-238); narrate (283-317); tiền tố passage (322-327); thay input rỗng bằng `"blank"` (335-346); **"late chunking" (mặc định `True`, 359)** chạy trước (425-448); fallback `_embed_in_doc_batches` (timeout 300 s/batch, chuẩn hoá URL) (469-476) | lỗi embed → `UPDATE documents SET state='failed', deleted_at=now()` rồi raise (477-513); lệch số vector → như trên (521-548). [đã đọc] |
| S18 | **U7 lưu** | `ingest_stages_store.py:614-1050`; `document_service/ingest_helpers.py:148-256` | ID chunk: UUIDv7, hoặc UUID5 nếu bật; trong **một session**: DELETE chunk stale (`idx ≥ len`), DELETE chunk đổi, INSERT nhiều dòng (parent/child/flat); `search_vector` do **trigger** `trg_chunk_search_vector` điền (`alembic/squashed_baseline.sql:27-35, 1296`); xoá `semantic_cache` của bot (1056-1073) | INSERT không có cột tenant hay workspace; `document_chunks` không có cột tenant (baseline 278-295). [đã đọc] |
| S19 | **Đếm khớp + trạng thái** | `document_service/ingest_stages_final.py:246-401` | `COUNT(*)`, `COUNT(embedding)`, `null_non_parent` (283-303) → `_decide_ingest_state` (215-242): `total=0` hoặc `embedded=0` → `failed`; NULL lá ≤ 20% → `active` (`DEFAULT_INGEST_MIN_LEAF_EMBED_COVERAGE=0.8`, `shared/constants/_20_cag_mode_cache_augmented_gen.py:239`); một UPDATE gộp state + progress + xoá `deleted_at` khi active (354-386); bust `corpus_version` | lỗi UPDATE chỉ log (388-394). **Không raise khi `failed`.** [đã đọc] |
| S20 | GraphRAG (nền) | `ingest_stages_final.py:428-462` → `ingest_core.py:712-817` | `asyncio.create_task`, mặc định `graph_rag_default_mode="disabled"` | lỗi → warning. [đã đọc] |
| S21 | Stats index (bảng số) | `ingest_stages_final.py:464-630` | `parse_table_chunks` (tất định, NUMBER STANDARD) trên **toàn bộ** chunk → dedup → `delete_by_document` rồi `bulk_insert` (2 bước, không chung transaction) → `summary_json` | mọi lỗi chỉ log; vẫn chạy khi state = `failed`. [đã đọc] |
| S22 | Kết thúc ở worker | `document_worker.py:684-745` | outbox `DocumentIngested` (`corpus_version=1` ghi cứng 685; `embedding_model_version=settings.embedding.model_version` 704-706); job `success`; idempotency `done` | **không đọc lại state** (F4). [đã đọc] |
| S23 | Lỗi ở worker | `document_worker.py:746-817` | webhook; job `failed`; outbox `DocumentFailed`; lỗi transient (`ExternalServiceError`, `EmbeddingError`, `IngestError`, `OSError`, `httpx.HTTPError`…, 156-164) → raise lại để bus phát lại | **không cập nhật `documents.state`**; không có consumer nào của `document.failed.v1` (grep `SUBJECT_DOCUMENT_FAILED|DocumentFailed` trong `src/` chỉ ra định nghĩa và chỗ phát). [đã đọc] |
| S24 | Recovery | `interfaces/workers/document_recovery_worker.py:128-206` | quét `DRAFT` > 900 s hoặc `active` mà 0 chunk; phát lại outbox; cooldown 3600 s | không đếm số lần thử, không có trần. [đã đọc] |

### 1.3 Sơ đồ

```mermaid
flowchart TD
  U[Partner POST /documents/create<br/>documents.py:91] --> A{JWT tenant + RBAC<br/>bot 4-key}
  A -->|thiếu tenant 403 / bot 404| X0[Từ chối]
  A --> Q{Idempotency + quota/ngày}
  Q -->|trùng| R0[Trả job cũ]
  Q -->|vượt| X1[429]
  Q --> S1[S1 Đăng ký: documents DRAFT, acl=(), validity=None<br/>jobs queued, outbox: 3 transaction riêng]
  S1 --> BUS[Redis Streams at-least-once]
  BUS --> W[S3 Worker: bind tenant + workspace GUC<br/>job running]
  W --> F{S4 local:// ?}
  F -->|có| RC[Đọc raw_content]
  F -->|http/https| GET[S5 GET source_url, follow_redirects<br/>KHÔNG chặn IP nội bộ]
  GET --> P{Registry parser?}
  P -->|có| J[parse → NỐI text, bỏ metadata parser]
  P -->|không / lỗi / rỗng| OCR[S6 OCR: fetch LẠI URL]
  OCR -->|rỗng| XF[RuntimeError → job failed<br/>doc vẫn DRAFT → recovery mỗi giờ]
  RC --> I
  J --> I
  OCR --> I[S8 DocumentService.ingest<br/>allow-list opt-in, PII = không bao giờ]
  I --> D[S11 UPDATE/UPSERT documents version+1]
  D --> C3[S12 U3 làm sạch: NFC + XOÁ DÒNG LẶP ≥3]
  C3 --> C4[S13 U4 chunk: whole-doc / parent-child / HDT / table_csv / recursive]
  C4 --> C5[S14 U5 CR/enrich tuỳ cờ → prefix ghi vào content]
  C5 --> C6[S15 U6 underthesea → content_segmented]
  C6 --> H{S16 hash đổi?}
  H -->|không đổi| KEEP[Giữ dòng cũ, KỂ CẢ embedding NULL]
  H -->|đổi / mới| E[S17 embed: late-chunk prefix 200 ký tự → fallback batch]
  E -->|lỗi| EF[doc failed + deleted_at → ẩn cả bản cũ<br/>raise → bus phát lại]
  E --> ST[S18 DELETE stale/changed + INSERT; trigger điền tsvector]
  KEEP --> FIN
  ST --> FIN[S19 COUNT total/embedded → active hoặc failed]
  FIN --> SI[S21 stats index: delete rồi insert, best-effort]
  SI --> OK[S22 DocumentIngested + job success<br/>KỂ CẢ khi state=failed]
```

### 1.4 Gắn tenant / ACL / phiên bản / hiệu lực ở đâu

| Thuộc tính | Gắn ở đâu | Tình trạng |
|---|---|---|
| **tenant** | JWT → `request.state.record_tenant_id` (`documents.py:83-88`) → command → payload outbox → worker `TenantId(payload["record_tenant_id"])` (`document_worker.py:275`) → mọi session qua `session_with_tenant` (`infrastructure/db/engine.py:134-194`, `SET LOCAL app.tenant_id`) → `documents.record_tenant_id`. `document_chunks` **không có cột tenant**: tenant suy qua FK `record_document_id` + policy `EXISTS(documents …)`; có thêm `record_bot_id` để lọc khi truy hồi | CÓ. [đã đọc] |
| **workspace** | `resolve_workspace_id(req.workspace_id, tenant)` (`documents.py:104-106`) → `documents.workspace_id`. `jobs.workspace_id` ghi cứng `"system"` (`job_repository.py:39`). `/sync` không truyền workspace, nên dùng `str(tenant)` (`sync.py:559-569`, `ingest_core.py:250-254`) | MỘT PHẦN, xem N2 và N4. [đã đọc] |
| **ACL** | `acl=()` (`ingest_document.py:104`), `"acl": []` (`ingest_core.py:533`). Cột `documents.access_groups` (baseline 335) **không có chỗ nào ghi** (grep `access_groups` trong `src/`: chỉ đọc ở `orchestration/nodes/retrieve.py:1850-1868`, là post-filter, mặc định tắt) | THIẾU. [đã đọc] |
| **phiên bản** | `documents.version`: 1 khi tạo, `+1` mỗi lần nạp lại (`ingest_core.py:464, 513`). Use case đặt lại `version=1` khi dùng lại dòng cũ (`ingest_document.py:93-112`). Không giữ bản cũ: `raw_content` và chunk ghi đè tại chỗ. Domain có `SUPERSEDED`/`supersede_by` (`domain/entities/document.py:32-34, 151-158`) nhưng **không ai gọi** (grep `supersede_by|SUPERSEDED` trong `application/ interfaces/ infrastructure/` = 0). `corpus_version` ghi cứng `CorpusVersion(1)` (`document_worker.py:685, 716`); docstring use case ghi "Versioning columns dropped in migration 0011" (`ingest_document.py:55-57`) | THIẾU (chỉ có bộ đếm). [đã đọc] |
| **ngày hiệu lực** | `validity_window=None` (`ingest_document.py:103`); repo ghi "Migration 0010: authority_score / validity_window / superseded_by dropped" (`document_repository.py:30-31, 75-76`; `infrastructure/db/models.py:339`) | THIẾU. [đã đọc] |
| **model embedding cạnh vector** | `document_chunks.embedding vector(1280)` (sau `alembic/versions/20260626_embed_swap_to_zeroentropy_1280.py`), không có cột model hay dimension trên dòng chunk (baseline 278-295) | THIẾU (bước G của chủ máy). [đã đọc] |

### 1.5 RLS ở các bảng của luồng nạp

| Bảng | ENABLE | FORCE | Policy | Nguồn |
|---|---|---|---|---|
| `documents` | có | có | tenant + workspace, đọc GUC dạng missing-ok (`, true`) | `alembic/squashed_baseline.sql:343, 1435, 1479` |
| `document_chunks` | có | có | `EXISTS (documents p WHERE p.id = record_document_id AND p.record_tenant_id = GUC)`, **không có chiều workspace** | baseline 297, 1431, 1471-1475 |
| `document_service_index` | baseline: có | baseline: **không** | baseline: `current_setting('app.tenant_id')` **thiếu `, true`** | baseline 1433, 1477 |
| ↳ sau migration | có | **có** | tenant + workspace, missing-ok | `alembic/versions/20260626_rls_missing_ok_setting.py:77-81`; nằm trong chuỗi `down_revision` (đã liệt kê 38 revision, chuỗi thẳng) |
| `jobs`, `outbox`, `semantic_cache`, `request_logs`, `request_steps` | có | có | tenant + workspace | baseline 412/575/745/682/704 |
| `knowledge_edges` | có | có | `EXISTS(bots …)` | baseline 427, 1485 |
| **`ingest_idempotency_keys`** | **không** | **không** | — (có cột `record_tenant_id`) | baseline: script so khớp bảng với ENABLE/FORCE |
| bảng có `record_tenant_id` mà không RLS, ngoài lát nạp | — | — | `token_ledger`, `monitoring_log`, `bot_token_usage_log`, `guardrail_rules`, `tenant_webhooks`, `tenant_webhook_secrets`, `token_budgets`, `workspaces` | cùng lệnh |

**RLS có hiệu lực hay không còn tuỳ role DSN.** Engine runtime từ chối chạy khi thiếu `DATABASE_URL_APP`, trừ khi bật biến thoát (`engine.py:60-92`). Session factory runtime luôn gắn hook GUC (`bootstrap.py:186` → `infrastructure/db/session.py:221-234`). Engine "system" fallback về DSN admin (superuser) khi thiếu `DATABASE_URL_SYSTEM` (`engine.py:110-113`). Role thật trên DB: **CHƯA ĐO**.

### 1.6 Bảng có được giữ nguyên khối không

- `smart_chunk` recursive: một khối bảng ≤ 3 × `chunk_size` giữ nguyên; lớn hơn thì cắt theo nhóm hàng, **lặp lại header** cho mỗi nhóm (`shared/chunking/strategies.py:140-170`). [đã đọc]
- `table_csv`: mỗi dòng một chunk, kèm header (`shared/chunking/csv_chunker.py:251-`). `table_dual_index`: chunk dòng + chunk cả bảng. [đã đọc docstring]
- `parser_preserve` (excel/sheets, mỗi chunk = section + header + một dòng): **chỉ chạy khi có `parser_row_chunks`**, tức chỉ ở `/sync` có `mime_type` (`ingest_stages.py:767-772`). Đường worker không bao giờ vào nhánh này. [đã đọc]
- `parent_child_enabled` (code mặc định `False`; `scripts/init_system_config.py:84` seed `true`) **đứng trước** mọi nhánh bảng (`ingest_stages.py:485-527`). Cha cắt bằng HDT hoặc `_chunk_recursive_with_tables` (`shared/chunking/__init__.py:129-151`). [đã đọc phần cha; phần cắt con chưa đọc]
- FORMULA/IMAGE/CODE được bảo vệ nguyên khối khi bật cờ `_atomic_protect_enabled` (`shared/chunking/__init__.py:483-492`). [đã đọc]
- **Nhưng U3 chạy TRƯỚC U4 và xoá dòng lặp**, nên bảng có thể mất header trước khi tới chunker (F2).

### 1.7 "NUMBER STANDARD" (4k so với 4.000) áp ở đâu

Định nghĩa: `shared/number_format.py:13-37`.
- `.` `,` hoặc dấu cách + đúng 3 chữ số → phân cách hàng nghìn;
- 1–2 chữ số → phần thập phân;
- hậu tố `k`/`nghìn` = ×1e3, `tr`/`triệu`/`M` = ×1e6, `tỷ` = ×1e9;
- `1tr499` = 1.499.000;
- hàm `parse_money_vn` (156-199).

Áp ở luồng nạp:
1. **stats index** (giá tách từ bảng): `shared/document_stats.py:37, 150` → `ingest_stages_final.py:532`. Ở đây "4k" và "4.000" cùng thành `4000`.
2. **parser bảng**, phân biệt cột tên và cột giá: `shared/tabular_markdown.py:31, 68`.
3. **kiểm phủ số** (khớp chuỗi literal, chỉ quan sát): `ingest_stages.py:872-883` → `number_format.find_dropped_numbers` (224-255).
4. Đầu truy vấn dùng chung hàm: `shared/query_range_parser.py:30, 68` (lát khác).

**Không** áp lên text chunk, embedding hay BM25: `content` giữ nguyên dạng gốc. Vì vậy truy hồi lexical sẽ không khớp "4k" với "4.000". Chỉ đường SQL qua stats index mới khớp. [đã đọc; hành vi `parse_money_vn` chưa chạy]

---

## 2. Bảng điểm chạm model (10)

| # | Điểm chạm | file:line | Mục đích · Vào → Ra | Code làm gì TRƯỚC / SAU | Lỗi thì sao | Mặc định (code) |
|---|---|---|---|---|---|---|
| M1 | **VLM chú thích ảnh** (LLM vision) | `document_worker.py:215-269, 477-480`; `infrastructure/parser/vlm_image_parser.py` (`parse`, `llm.complete`) | ảnh base64 + prompt từ `system_config.vlm_caption_prompt` → **caption trở thành NỘI DUNG tài liệu** | TRƯỚC: cổng `vlm_provider != "null"`, `resolve_llm(intent="enrichment")`, bắt buộc `supports_vision`. SAU: nối text, **bỏ metadata `parser=vlm_image`**, đi tiếp như văn bản gốc | lỗi dựng → `None`, đi OCR (266-269); lỗi gọi model hoặc caption rỗng → warning rồi OCR (536-543). **Fallback âm thầm**, không gắn cờ `degraded`, không ghi nguồn gốc model. Không có FAILED | TẮT (`DEFAULT_VLM_PROVIDER="null"`, `_00_app_env_taxonomy.py:167`) |
| M2 | **OCR** (Kreuzberg/tesseract; Docling layout; Simple) | `document_worker.py:545-557`; `ocr/ocr_factory.py:47-95`; `ocr/kreuzberg_parser.py:164-208, 216-222` | URL (fetch lại) → `Block` (type/atomic, page) + `language=DEFAULT_LANGUAGE` | TRƯỚC: chỉ khi registry không xử lý được. SAU: chuyển `parsed_blocks` vào `ingest(blocks=…)`, nối text | thiếu kreuzberg → SimpleTextParser lúc boot, có WARN (52-73); lỗi parse → raise; httpx/OSError là transient → bus phát lại; rỗng → terminal, doc kẹt DRAFT (S23/S24) | BẬT (engine mặc định `kreuzberg`) |
| M3 | **LLM trích metadata** | `ingest_stages.py:374-388` → `document_service/__init__.py:865-901` (`litellm.acompletion` gọi thẳng) | tiêu đề + `content[:N]` → JSON → `chunk_meta.extracted_metadata` | cổng `metadata_extraction_enabled` và `system_prompt` không rỗng | mọi exception → `{}` + warning. Âm thầm | TẮT |
| M4 | **Contextual Retrieval #1** (CR inline) | `ingest_stages_enrich.py:214-219, 333-440`; `application/services/contextual_chunk_enrichment.py:90-200` (`litellm.acompletion`) | chunk + **toàn văn tài liệu** → `"<chunk_context>…</chunk_context>\n\n{chunk}"` → **ghi vào `content`** (BM25/rerank/LLM đều thấy) + embed | cổng: `contextual_retrieval_enabled`, có model, `len ≤ cr_max_doc_chars`, không row-gate; warm-up cache. SAU: tính `cr_failed`, `raw_chunk` vào metadata | timeout hoặc lỗi → chunk gốc (đếm trong log). Âm thầm | TẮT (`DEFAULT_CONTEXTUAL_RETRIEVAL_ENABLED=False`); **seed script = `true`** (`scripts/init_system_config.py:102`) |
| M5 | **Enhanced CR #4** (WA-3) | `ingest_stages_enrich.py:243-298` → `application/services/chunk_context_enricher.py:~200-255` → `infrastructure/llm/llm_chunk_context_provider.py:69-154` (LLM port + resolver) | toàn văn + chunk → cột `chunk_context` (chỉ lưu; vào index lexical gộp `idx_chunks_search_vector_combined`, baseline 1094) | cổng: hệ thống + `plan_limits` của bot | lỗi từng chunk → `""`; lỗi toàn bộ → tất cả `""`. Âm thầm | TẮT |
| M6 | **Enrichment cũ #2** | `ingest_stages_enrich.py:454-551` (`litellm.acompletion`) → `shared/contextual_enrichment.py:~80-160` | chunk + preview tài liệu → tiền tố + chunk | cổng: `enrichment_enabled` (fallback `settings`), bỏ qua khi tài liệu <50.000 ký tự hoặc row-gate | lỗi LLM → **tiền tố template** (149-157). Âm thầm | theo `settings.enrichment` [chỉ thấy tên]; seed = `true` (`init_system_config.py:90`) |
| M7 | **Narrate-then-embed #3** | `document_worker.py:603-635`; `ingest_stages_store.py:283-317`; `application/services/narrate_dispatch.py:107-167` | chunk TABLE/FORMULA/IMAGE → câu tường thuật → **chỉ thay text đem embed**; `narrated_text` vào metadata | phân loại block-type → narrate | strategy lỗi → text gốc; quá 240 s tổng → text gốc + log error. Âm thầm | TẮT (`DEFAULT_NARRATE_THEN_EMBED_ENABLED=False`) |
| M8 | **Embedding** (ZeroEntropy / LiteLLM / Jina / BKAI qua registry) | spec: `__init__.py:358-424`; gọi: `ingest_stages_store.py:389-476`; `shared/late_chunking.py:54-99`; batch: `__init__.py:464-562`; `infrastructure/embedding/zeroentropy_embedder.py:187-`; chọn provider: `infrastructure/embedding/registry.py:66-122`, `bootstrap.py:308-318` | text (chiến lược embed-text → narrate → tiền tố passage → `"[Document context: <200 ký tự đầu>]"`) → vector | TRƯỚC: resolve spec, **thay input rỗng bằng `"blank"`**. SAU: kiểm số vector, finalize đếm phủ ≥0.8 | `ExternalServiceError` → doc `failed` + `deleted_at` → raise (bus phát lại); lỗi late-chunk → gọi lại theo batch; lỗi resolver → spec từ `system_config` (warning, `binding_id` ngẫu nhiên); provider lạ hoặc cờ tắt → **LiteLLM, không log** (`registry.py:88-93`) | BẬT; late-chunk BẬT (`cfg.get("late_chunking_enabled", True)`, 359) |
| M9 | **Tách từ VN underthesea** (model thống kê) | `ingest_stages_enrich.py:348-354`; `ingest_stages.py:999-1018`; `shared/vi_tokenizer.py:117-190` | text → `content_segmented` → trigger `to_tsvector('simple', COALESCE(content_segmented, content))` | TRƯỚC: cổng ngôn ngữ (`VI_DOMAIN_LANGUAGES`), che mã/số hiệu (`_protect_codes`). SAU: chỉ lưu khi text có đổi | lỗi hoặc quá dài → text gốc + warning. Âm thầm | BẬT (`DEFAULT_VI_COMPOUND_SEGMENTATION_INGEST_ENABLED=True`) |
| M10 | **GraphRAG trích thực thể/quan hệ** | `ingest_stages_final.py:428-462` → `ingest_core.py:712-817` (`litellm.acompletion`, model từ `system_config`, fallback `DEFAULT_METADATA_EXTRACTION_MODEL="gpt-4.1-mini"`) | chunk → triple → `knowledge_edges` | chạy nền (`create_task`) sau finalize | mọi lỗi → warning. Âm thầm | TẮT (`graph_rag_default_mode="disabled"`) |

**Không phải model** (đã kiểm):
- `extract_structured_refs` là regex (`application/services/structured_ref_extractor.py:24-80`). Comment ở `ingest_stages_store.py:683-692` ghi "sends the FULL legal doc to the LLM" là **sai**.
- `select_strategy`/Ekimetrics là luật cộng chỉ số lexical (`shared/intrinsic_metrics.py:15, 125, 199`).
- PII là regex (`infrastructure/pii/regex_pii_redactor.py:3`).
- doc profile: `rule_based_doc_profile.py` [chỉ thấy tên].
- `infrastructure/entity_extractor/*` chỉ dùng ở đầu truy vấn (`application/services/multi_query_expansion.py:440-546`), không nằm trên luồng nạp.
- `infrastructure/chunking_strategy/llm_resolver.py` [chỉ thấy tên]: grep không thấy import nào trong `application/ interfaces/ shared/`.

**Bốn điểm chạm gọi `litellm` thẳng** (M3, M4, M6, M10) đi vòng qua LLM port và model resolver. Đường đi cho trace và ledger của chúng: **CHƯA ĐO**. Cách kiểm: grep `mode_ctx`/ledger trong `litellm` callback.

---

## 3. Đối chiếu đặc tả tier (`~/application/notes/ai-doanh-nghiep-tier-dac-ta.md`)

| Mã | Phần áp cho luồng nạp | Kết luận | Bằng chứng |
|---|---|---|---|
| C0.1 | tenant từ principal, không từ body; hạn mức | **CÓ** ở đường chính · **MỘT PHẦN** ở `/sync` | `documents.py:83-88`, `_ingest_quota_guard.py`; `/sync` nhận tenant INT trong body, đối chiếu JWT trừ owner/super_admin (`sync.py:86-122`; middleware chỉ để `None` cho owner/super_admin, `tenant_context.py:146`); `/sync` không trừ quota |
| **C0.2** | kho có phiên bản, vòng đời, ACL; đếm khớp | **THIẾU** (lõi) | xem từng AC bên dưới |
| ↳ AC-01 bản mới → bản cũ `superseded`, tra theo ngày | THIẾU | ghi đè tại chỗ (`ingest_core.py:459-482`); không có đường gọi `supersede_by` |
| ↳ AC-02 lọc theo ngày X | THIẾU | không có cột hiệu lực (`document_repository.py:30-31`) |
| ↳ AC-03 thiếu ACL thì không vào chỉ mục | THIẾU | `acl=[]` vẫn được index (`ingest_core.py:533`) |
| ↳ AC-04 chunk = vector = lexical, lệch → FAILED | MỘT PHẦN | đếm `COUNT(*)` so với `COUNT(embedding)` (`ingest_stages_final.py:283-303`). Cho NULL tới 20% (`_decide_ingest_state` 215-242). Lexical không đếm (do trigger nên ngầm bằng nhau). **Không so với `len(chunks)` của chunker.** Không có UNIQUE(doc, chunk_index). `failed` vẫn báo job `success` (F4) |
| ↳ flow "embed + lexical trong cùng transaction, giữ bản cũ tới khi bản mới sẵn sàng" | MỘT PHẦN | INSERT chunk + tsvector cùng transaction (trigger) ✔. Nhưng rechunk và `/sync` xoá trước nạp sau (F7); lỗi embed ẩn luôn bản cũ (F6) |
| ↳ "thiếu trường bắt buộc → FAILED, không mặc định âm thầm" | THIẾU | `validity_window=None`, `acl=()`, `language` mặc định `"vi"` |
| ↳ "bảng giữ nguyên khối" | MỘT PHẦN | §1.6; header bị xoá trên đường worker (F2) |
| ↳ "cấu trúc tới Điều > Khoản > Điểm" | MỘT PHẦN | Chương/Mục/Điều → H1/H2/H3; Khoản để inline; **Điểm không xử lý** (`shared/chunking/vn_structural.py:57, 288-330`); `structured_ref_extractor` có article/clause/section/appendix/chapter, không có điểm |
| C0.3 | — | ngoài lát | stats index là code tất định ✔ (`ingest_stages_final.py:464-630`) |
| C0.4 | phần GHI: filter tenant/ACL/hiệu lực có đủ dữ liệu để lọc | **MỘT PHẦN** | tenant + `record_bot_id` ghi đúng; ACL và hiệu lực không ghi; lọc quyền ở truy hồi là post-filter, mặc định tắt (`orchestration/nodes/retrieve.py:1850-1868`, lát khác) |
| C0.5 | không fallback âm thầm; có cờ `degraded` | **MỘT PHẦN** | TỐT: lỗi embed → failed (477-513), lệch số vector → failed (521-548), 0 chunk → failed, body quá cỡ → terminal. XẤU: M1, M3–M7, M9, M10 lùi âm thầm; registry → OCR; provider lạ → LiteLLM không log; allow-list fail-open (`ingest_helpers.py:413, 432`); PII/sanitizer không nối (F10); **không có cờ `degraded` lưu trên document**, chỉ có log + `request_steps` |
| C0.6 | vết của lần nạp | **MỘT PHẦN** | có `request_logs`/`request_steps` U1–U7 (`document_worker.py:320-378`, `ingest_phases.py:168-266`). Nhưng `embedding_model_version` lấy từ `settings`, không phải spec đã resolve (`document_worker.py:704-706`); `corpus_version=1` ghi cứng; mất nguồn gốc parser/VLM; không có model trên dòng chunk |
| C0.7 | — | ngoài lát | kiểm phủ số/ký tự là tín hiệu quan sát, có ích cho bộ đo (`ingest_stages.py:868-909`) |
| C0.8 | — | không áp dụng | — |
| C1.1 | chuẩn hoá phía corpus | **MỘT PHẦN** | NFC (`text_processing.py:82`); sửa gạch nối (35-52); che mã/số hiệu như "59/2020/QH14", "4k" trước khi tách từ (`vi_tokenizer.py:31-34, 175-181`). Số trong `content` không chuẩn hoá (§1.7). Ngôn ngữ request bị bỏ ở worker (F14) |
| **C1.2** | phần chunk/embed | **MỘT PHẦN** | TỐT: chunk theo cấu trúc (HDT, bảng có bảo vệ); gắn lại heading cho mỗi chunk (`shared/chunking/__init__.py:542-547`); embed toàn văn, không embed bản tóm tắt; `content_segmented` → tsvector (hybrid); `raw_only` cho văn bản cấu trúc. XẤU: "late chunking" ghép cùng 200 ký tự đầu tài liệu vào mọi vector, vô hiệu `raw_only` (F8); header bảng mất (F2); vector NULL lâu dài (F3) |
| C1.3–C1.7 | — | ngoài lát | — |
| C1.8 | vô hiệu cache khi corpus đổi | **CÓ** (phần nạp) | xoá `semantic_cache` theo bot khi có thay đổi (`ingest_stages_store.py:1056-1073`) + bust `corpus_version` (`ingest_stages_final.py:395-401`). Khoá theo phiên bản: lát khác |
| C2.1–C2.5 | — | ngoài lát | — |
| C2.6 | GraphRAG lúc nạp | CÓ, đang TẮT, **không có cổng đo** | `ingest_core.py:712-817` |
| **C2.7** | ngữ cảnh do LLM viết cho chunk | **MỘT PHẦN** | có HAI bản CR (M4, M5), cờ mặc định tắt trong code (seed script lại `true`). Không có cổng A/B so với nhánh nền "tiền tố đường dẫn" (AC-01/02). Tiền tố LLM **ghi vào `content`** theo mặc định (`DEFAULT_ENRICHED_PREFIX_PERSIST=True`). Lý do tắt CR ghi trong code ("Jina late_chunking" `ingest_stages_enrich.py:201-210`) không khớp code: embedder đang dùng là ZeroEntropy (migration 20260626), còn "late chunking" chỉ là ghép tiền tố |
| C2.8–C2.9 | — | không áp dụng | — |
| C2.10 | chọn chiến lược chunk theo tài liệu | **MỘT PHẦN** | chọn bằng luật, không LLM (`shared/chunking/analyze.py:407-`); có `force_strategy` theo bot (`ingest_stages.py:677-679`); cờ Ekimetrics; không có phiếu đo |

**Kết luận tier cho lát nạp:**
- `KET-LUAN T0: KHONG-DAT`: C0.2 thiếu phiên bản, hiệu lực, ACL; C0.5 có nhiều lối lùi âm thầm; trạng thái không trung thực.
- `T1 (phần nạp): KHONG-DAT`: F2, F3, F8.
- `T2 (C2.7): KHONG-DAT`: không có cổng đo.

---

## 4. Lỗi và rủi ro

### 4.1 Đã đọc code (chưa chạy; mỗi mục có cách tái hiện)

**F1 · CAO · SSRF khi nạp theo URL**
- Bằng chứng:
  - `document_schema.py:54` chỉ có `source_url: HttpUrl`;
  - use case không kiểm (`ingest_document.py:54-155`);
  - worker chỉ kiểm scheme (`document_worker.py:140-146, 444-448`), rồi `httpx.AsyncClient(follow_redirects=True)` → `_fetch_url_bounded` (493-498);
  - OCR fetch lại (`kreuzberg_parser.py:216-222`);
  - allow-list chạy SAU fetch, là opt-in hai khoá và fail-open (`ingest_core.py:295-302`; `ingest_helpers.py:356-500`).
  - grep `ssrf|is_private|ip_address(|169.254|loopback` trong `interfaces/workers`, `application/use_cases`, `routes/documents.py`, `schemas/document_schema.py` = 0.
  - Module chống SSRF có sẵn (`shared/callback_validator.py`) chỉ dùng cho callback.
- Kịch bản: user của tenant có quyền `document.ingest` gửi `source_url=http://127.0.0.1:<port>/…` hoặc metadata cloud. Worker GET, body thành tài liệu, rồi hỏi chat là đọc được. Cũng làm được bằng URL công khai redirect về IP nội bộ.
- Cách tái hiện: unit test với `httpx.MockTransport` cho `handle_document_uploaded`, payload `source_url="http://10.0.0.1/x"`. Kỳ vọng bị từ chối trước khi fetch; code hiện tại sẽ fetch.

**F2 · CAO · làm sạch xoá header bảng (đường worker)**
- Bằng chứng:
  - mỗi chunk dòng = `## section` + header + `|---|` + một dòng (`shared/tabular_markdown.py:358-396`; `parser/excel_openpyxl_parser.py:115-122`; `parser/google_sheets_parser.py` ~84-92);
  - worker nối (`document_worker.py:514-516`) và không truyền `raw_bytes`, nên `parser_row_chunks=None` (`ingest_core.py:317`);
  - `_clean_document_text` xoá **mọi lần xuất hiện** của dòng lặp ≥3 và <100 ký tự khi tài liệu >10 dòng (`text_processing.py:96-101`), mặc định bật (`ingest_stages.py:296-297`).
- Hệ quả:
  - (a) dòng mất nhãn cột, stats index không thấy header, rơi về `col_N` (header detection: `shared/document_stats.py:156-…`);
  - (b) **dòng dữ liệu trùng ≥3 lần bị xoá**, mất dữ liệu;
  - (c) sheet nhỏ bị gộp thành 1 chunk vì cổng whole-doc dựa vào `parser_row_chunks` (`ingest_stages.py:147-173, 433-440`);
  - (d) kiểm phủ chạy trên text **đã** làm sạch nên không phát hiện (`ingest_stages.py:873, 894`).
- `/sync` có `mime_type` thì chunk lấy thẳng từ parser (767-772), không bị lỗi này (trừ khi `parent_child_enabled` bật).
- Cách tái hiện (chưa chạy):
  ```
  python -B -c "from ragbot.shared.tabular_markdown import rows_to_structured_markdown as r, split_markdown_to_row_chunks as s; from ragbot.application.services.document_service.text_processing import _clean_document_text as c; t='\n\n'.join(s(r([['Tên','Giá']]+[[f'SP{i}',f'{i}000'] for i in range(12)]))); print(c(t))"
  ```
  Kỳ vọng còn header; dự đoán theo code: header biến mất.

**F3 · CAO · đổi embedding → vector NULL kéo dài**
- Bằng chứng:
  - migration `UPDATE document_chunks SET embedding = NULL` và ghi "re-ingest repopulates" (`alembic/versions/20260626_embed_swap_to_zeroentropy_1280.py:12-13, 20, 45`);
  - nạp lại qua `/documents/create` dùng lại dòng cũ (`ingest_document.py:75-112`), worker truyền `existing_doc_id`, nhánh incremental so `chunk_index → content_hash` (`ingest_core.py:628-659`), hash chỉ tính trên text (`__init__.py:773-784`), nên chunk không đổi **không được embed lại**;
  - finalize: `embedded=0` → `failed` (`ingest_stages_final.py:236-237`), nhưng worker vẫn báo `success` (F4).
  - Chỉ `rechunk` (xoá trước: `rechunk_document.py:87, 152`) hoặc DELETE rồi nạp lại mới điền lại vector.
  - Không có cột model trên chunk, nên lần đổi model **cùng số chiều** sẽ trộn hai không gian vector mà không ai biết.
- Cách tái hiện: test tích hợp. Nạp tài liệu A, `UPDATE document_chunks SET embedding=NULL`, nạp lại A qua use case + worker, rồi kiểm `COUNT(embedding)=0` và `documents.state='failed'` trong khi `jobs.status='success'`.

**F4 · CAO · trạng thái không trung thực, không chặn**
- (a) `_stage_finalize` không raise khi `failed` (`ingest_stages_final.py:320-386, 657-666`). Worker phát `DocumentIngested` và `job success` không điều kiện (`document_worker.py:684-718`).
- (b) Lỗi terminal trước finalize (rỗng sau parse, quá 500.000 ký tự, allow-list từ chối, `local://` mất nội dung) không cập nhật `documents.state` (`document_worker.py:746-817`), nên tài liệu kẹt `DRAFT`. Recovery phát lại sau 900 s, rồi cứ mỗi 3600 s, **không có trần lần thử** (`document_recovery_worker.py:175-196`; constants `_20_…:220-249`). Mỗi lần lại fetch, OCR, có thể gọi LLM.
- (c) Truy hồi vector chỉ lọc `record_bot_id` + `doc_deleted_at IS NULL`, không lọc `state` (`infrastructure/vector/pgvector_store.py:257-270`). Docstring "readiness gate serves only state='active'" (`ingest_stages_final.py:224`) không khớp đường vector.
- (d) NULL ≤ 20% → `active` mà không có cờ degraded.
- Cách tái hiện: unit test `handle_document_uploaded` với `DocumentService.ingest` giả trả `IngestResult` trong khi DB state=`failed`, assert `job_repo.update_status` được gọi với `"success"`. Với (b): payload URL trả body rỗng, assert `documents.state` vẫn `DRAFT` và `_scan_stuck_documents` chọn lại sau cooldown.

**F5 · CAO · không có phiên bản, hiệu lực, ACL** (§1.4)
- Kịch bản: thông tư mới thay thông tư cũ cùng tên thì cũ bị ghi đè, không còn tra được theo ngày; thông tư khác tên thì cả hai cùng được phục vụ, không có `superseded`. Mọi user của bot thấy mọi tài liệu.
- Cách kiểm: grep `validity|superseded|access_groups` trong ghi (đã chạy: 0 chỗ ghi).

**F6 · TRUNG BÌNH–CAO · lỗi embed tạm thời khi nạp lại làm ẩn bản cũ đang phục vụ**
- Bằng chứng:
  - nhánh lỗi embed đặt `state='failed', deleted_at=now()` (`ingest_stages_store.py:498-508`) **trước** khi xoá chunk cũ (710-730);
  - trigger `sync_doc_deleted_at_to_chunks` đặt `doc_deleted_at` cho mọi chunk (baseline 14-25, 1298);
  - truy hồi loại các chunk đó (`pgvector_store.py:270`);
  - recovery bỏ qua tài liệu đã xoá (`document_recovery_worker.py:184`);
  - với `local://`, lần thử lại không đọc được `raw_content` vì lọc `deleted_at IS NULL` (`document_worker.py:404-407`), thành terminal.
- Kịch bản: nhà cung cấp trả 429 vài phút trong lúc nạp lại thì bot mất tài liệu đang chạy tốt. Bus thử lại hết lượt thì DLQ, tài liệu bị ẩn vĩnh viễn.
- Cách tái hiện: embedder giả raise `ExternalServiceError` trên tài liệu đã `active`. Assert chunk cũ có `doc_deleted_at IS NOT NULL`.

**F7 · TRUNG BÌNH · xoá trước, nạp sau, không nguyên tử**
- Bằng chứng: `rechunk` xoá chunk (commit) rồi mới phát outbox (`rechunk_document.py:87-123`). `/sync` purge + soft-delete rồi nạp tuần tự ngay trong request (`document_service/__init__.py:903-985`; `sync.py:543-569`).
- Kịch bản: lỗi giữa chừng để lại tài liệu 0 chunk cho tới lần chạy sau. Trong lúc nạp (có thể vài phút), bot không trả lời được phần đó.
- Cách tái hiện: embedder giả lỗi ở tài liệu thứ 2/3 của `/sync`. Assert tài liệu 2–3 có `deleted_at` và 0 chunk.

**F8 · TRUNG BÌNH · "late chunking" chỉ là ghép tiền tố, và đi vòng đường an toàn**
- Bằng chứng:
  - `late_chunk_embed` ghép `"[Document context: {content[:200]}]"` vào **mọi** chunk rồi gọi `embed_batch` một lần (`shared/late_chunking.py:80-99`);
  - mặc định bật (`ingest_stages_store.py:359`), chạy trước `_embed_in_doc_batches`;
  - nên bỏ qua timeout 300 s/batch và bước bỏ URL (`__init__.py:518-525`);
  - vô hiệu chiến lược `raw_only` dành cho văn bản cấu trúc (224-226);
  - tiền tố passage bị đẩy ra sau tiền tố late-chunk (322-327 rồi 86-89).
- Cách kiểm: unit test với embedder giả ghi lại input. Assert input có tiền tố `[Document context:`; một tài liệu HDT với `raw_only` vẫn có tiền tố.

**F9 · TRUNG BÌNH · hai cách suy `tool_name`**
- Bằng chứng: `slugify(name)[:255]` bỏ dấu và cắt cụt (`ingest_document.py:65`); còn `derive_tool_name` giữ dấu, nối `_`, có hash chống trùng (`ingest_helpers.py:505-528`, dùng ở `ingest_core.py:524`).
- Kịch bản:
  - cùng tài liệu đi qua `/documents/create` và `/sync` thành 2 dòng, trùng khi truy hồi;
  - hai tên chỉ khác dấu ("Bảng giá – bản 1" và "Bang gia ban 1") thành cùng slug, nên lần upload sau **ghi đè** tài liệu trước (`ingest_document.py:75-112`).
- Cách tái hiện: `slugify("Bảng giá – bản 1") == slugify("Bang gia ban 1")`, và `!= derive_tool_name("Bảng giá – bản 1")`.

**F10 · TRUNG BÌNH · lớp an toàn lúc nạp có nhưng không chạy**
- PII: `ingest_core.py:346-352` gọi `_maybe_redact_ingest_content` **không truyền `config_service`**, nên `feature_enabled = DEFAULT_RECAP_PII_ENABLED = False` (`ingest_helpers.py:320, 335`; `_19_…:108`). Bot opt-in `pii_redaction_enabled` không có tác dụng.
- Tier-0 sanitizer: `_sanitizer` chỉ được đọc bằng `getattr` (`ingest_stages.py:310`); grep `sanitizer` trong `src/` không có chỗ nào gán; `build_sanitizer` không có nơi gọi. `DEFAULT_CLEANBASE_TIER0_ENABLED=True` gây hiểu nhầm.
- Cách tái hiện: unit test `DocumentService.ingest` với redactor giả và bot `pii_redaction_enabled=True`. Assert redactor **không** được gọi.

**F11 · TRUNG BÌNH · text do model viết thành "nguồn"**
- Caption VLM là toàn bộ nội dung tài liệu, nguồn gốc bị bỏ khi nối (M1).
- Tiền tố CR, khi bật, ghi vào `content`, cột BM25/rerank/ngữ cảnh LLM đọc (`ingest_stages_enrich.py:600-616`). Text gốc chỉ còn trong `metadata.raw_chunk`.
- Hệ quả: phép kiểm trích dẫn bằng chuỗi con (C1.5) sẽ kiểm trên chính text LLM viết.

**F12 · TRUNG BÌNH · đăng ký không nguyên tử; nạp lại hạ trạng thái tài liệu đang sống**
- Bằng chứng: §1.2 S1 (`document_repository.py:115-146`, `job_repository.py:34-45`, `uow.py commit`).
- Kịch bản: lỗi giữa ba lần ghi để lại tài liệu `DRAFT` không có job, chỉ cứu được nhờ recovery sau 15 phút. Nạp lại tài liệu đang `active` lập tức thành `DRAFT`, `version=1`, `content_hash='pending'`.

**F13 · THẤP–TRUNG BÌNH · fallback âm thầm khác**
- provider embedding lạ → LiteLLM, không log (`embedding/registry.py:88-93`);
- resolver lỗi → spec `system_config` (`__init__.py:396-424`);
- registry parser lỗi → OCR (`document_worker.py:536-543`);
- kreuzberg thiếu → Simple (`ocr_factory.py:52-73`, có WARN).

**F14 · THẤP · mất ngôn ngữ của request**
- `DocumentUploaded` không có trường `language` (`domain/events/document_events.py:23-41`); worker truyền `parsed_language or "auto"` (`document_worker.py:675`).
- Hệ quả: tài liệu không phải tiếng Việt vẫn bị tách từ VN, `effective_language=DEFAULT_LANGUAGE`.

**F15 · THẤP · OCR fetch lại không có trần trước khi tải**: `kreuzberg_parser.py:216-222` so với `document_worker.py:102-137`.

**F16 · THẤP · không có UNIQUE(record_document_id, chunk_index)**
- Bằng chứng: chỉ có PK và FK (baseline 940-941, 1342-1346). Finalize không so với `len(chunks)`.
- Hệ quả: xử lý trùng (N1) sinh chunk trùng mà không bị phát hiện.

Dead code liên quan (nhắc, không xoá): `PgVectorStore.upsert_chunks` (`pgvector_store.py:111-166`) không có nơi gọi (grep `upsert_chunks(` = 0 ngoài định nghĩa). Nó INSERT thiếu `id` và `record_bot_id`, nên nếu có ai gọi thì sẽ hỏng.

### 4.2 Mới nghi (kèm cách kiểm)

- **N1 · bus XCLAIM khi tin còn đang xử lý.**
  - Nghi vì: `recover_pending_messages(min_idle_ms=30_000)` chạy khoảng 60 s một lần trong vòng lặp của **mỗi** consumer (`redis_streams_bus.py:503-508, 572-640`), còn idle trong PEL không reset khi đang xử lý. Có ≥2 consumer và một lần nạp >30 s thì consumer khác nhận lại tin, chạy song song, chunk trùng (F16), có thể DLQ trong khi việc vẫn đang chạy.
  - Cách kiểm: `XINFO CONSUMERS <stream> documents` để đếm consumer; test 2 consumer với handler `sleep(90)`, đếm số lần chạy.
- **N2 · `jobs.workspace_id='system'` so với GUC workspace của worker.**
  - Nghi vì: worker bind `app.workspace_id = <bot slug>` (`document_worker.py:304`), hook GUC luôn gắn ở runtime (`bootstrap.py:186`), policy `jobs` đòi `workspace_id = GUC` khi GUC có giá trị (baseline 1483), còn `update_status` không kiểm `rowcount` (`job_repository.py:64-77`). Dưới role NOBYPASSRLS, trạng thái job cập nhật 0 dòng mà không báo, nên partner thấy `queued` mãi.
  - Cách kiểm: trên DB thử với role `ragbot_app`: `BEGIN; SET LOCAL app.tenant_id='<t>'; SET LOCAL app.workspace_id='<slug>'; UPDATE jobs SET status='running' WHERE id='<job>';`, kỳ vọng `UPDATE 0`. Hoặc đếm `jobs` của `document.ingest` kẹt `queued` có `documents.state='active'`.
- **N3 · `statement_timeout=30 s` trên session nạp.**
  - Nghi vì: `session_with_tenant` luôn `SET LOCAL statement_timeout = 30000` (`engine.py:189`; `_04_jwt_auth.py:186`), trái với comment "bulk ingestion uses its own sessions". INSERT nhiều dòng (tới khoảng 2.700 dòng một batch, có cast vector + trigger + cập nhật HNSW) có thể vượt 30 s, gây `QueryCanceled`. Lỗi DBAPI không nằm trong danh sách transient, nên thành terminal và tài liệu kẹt `DRAFT`.
  - Cách kiểm: nạp tài liệu khoảng 3.000 chunk trên DB cỡ prod, grep log `QueryCanceled`/`canceling statement due to statement timeout`.
- **N4 · `/sync` ghi `documents.workspace_id = str(tenant)`.**
  - Nghi vì: `sync.py:559-569` không truyền workspace. Bot có slug khác thì tài liệu và chunk vô hình khi GUC workspace được bind.
  - Cách kiểm: `SELECT count(*) FROM documents d JOIN bots b ON b.id=d.record_bot_id WHERE d.workspace_id <> b.workspace_id;`
- **N5 · giá trị cờ thật trong DB không rõ, các nguồn mâu thuẫn nhau.**
  - Nghi vì:
    - baseline chỉ có schema (`alembic/versions/20260618_squash_baseline.py`);
    - `scripts/init_system_config.py` seed `parent_child_enabled=true` (84), `enrichment_enabled=true` (90), `contextual_retrieval_enabled=true` (102), `whole_doc_threshold_chars=4000` (80);
    - migration đã lưu trữ 0023/0228/0230/0231 đặt các cờ này về tắt;
    - code mặc định: parent_child `False`, CR `False`, ngưỡng whole-doc 1500.
  - Nếu `parent_child_enabled=true` thì không bao giờ vào nhánh bảng/hàng (§1.6).
  - Cách kiểm: `SELECT key,value FROM system_config WHERE key IN ('parent_child_enabled','contextual_retrieval_enabled','enrichment_enabled','late_chunking_enabled','ingestion_cleaning_enabled','whole_doc_enabled','whole_doc_threshold_chars','cr_enhanced_enabled','embedding_provider','vlm_provider','ingest_min_leaf_embed_coverage');`

### 4.3 Kiểm lại ghi chú của chủ máy

| Ghi chú | Kết quả kiểm | Bằng chứng |
|---|---|---|
| `document_service_index` thiếu ENABLE/FORCE RLS | **Đã sửa ở HEAD (theo code)**: baseline có ENABLE, không FORCE, policy thiếu `, true`; migration `20260626_rls_missing_ok_setting` thêm ENABLE + FORCE + policy missing-ok/workspace và nằm trong chuỗi revision. DB thật đã chạy tới head chưa: **CHƯA ĐO**. Còn `ingest_idempotency_keys` (cùng lát) và 8 bảng có tenant khác chưa có RLS | baseline 1433, 1477; migration 77-81; §1.5 |
| Đổi embedding thì vector về NULL | **CÒN ĐÚNG**, và nặng hơn ghi chú: nạp lại thường không điền lại vector (F3) | migration :45; `ingest_core.py:628-659` |
| Bước làm sạch xoá header bảng | **CÒN ĐÚNG** trên đường worker `/documents/create` (đường chính của partner); `/sync` có `mime_type` thì không bị | F2 |

(Ghi chú "ragbot v1" trong `rag-va-llm-quyet-dinh-ky-thuat.md:25-31` còn nêu "lọc quyền `access_groups` không có tác dụng" và "app kết nối bằng superuser". Ở HEAD: `access_groups` vẫn không được ghi (F5). Superuser: runtime đã đòi `DATABASE_URL_APP` (`engine.py:60-92`), nhưng role thật CHƯA ĐO.)

---

## 5. Mẫu làm tốt đáng giữ

1. **Tenant chỉ lấy từ JWT** ở route, rồi đi theo command → payload → `session_with_tenant`. Session này raise nếu thiếu tenant (`engine.py:153-166`), UoW cũng vậy (`uow.py __aenter__`). `save()` dùng `UPDATE … WHERE id AND record_tenant_id` để chặn IDOR khi ghi (`document_repository.py:116-142`).
2. **Fail-loud khi embed**: lỗi hoặc lệch số vector → `failed`, không bao giờ lưu NULL âm thầm (`ingest_stages_store.py:477-548`). Timeout cứng 300 s/batch (`__init__.py:519-544`).
3. **Một hàm purge dùng chung** cho mọi bảng nội dung (`_CONTENT_TABLES`, `document_service/__init__.py:155-188`): thêm bảng là sửa một chỗ.
4. **Stats index dựng lại từ toàn bộ chunk** (không chỉ chunk đổi) + xoá trước khi chèn để idempotent khi at-least-once + dedup tất định (`ingest_stages_final.py:138-212, 524-620`). **NUMBER STANDARD dùng chung** cho phía nạp và phía hỏi (`shared/number_format.py`).
5. **Fetch có trần byte** (Content-Length + đếm khi stream) và coi vượt trần là terminal để không OOM lặp lại (`document_worker.py:92-137, 531-535`).
6. **Bus**: chỉ XACK sau khi dòng `event_inbox` đã commit; DLQ theo thứ tự XADD rồi mới XACK (`redis_streams_bus.py:375-466, 644-690`).
7. **Che mã/số hiệu trước khi tách từ VN** (`vi_tokenizer.py:24-64`). Gắn lại heading mục cho từng chunk (`shared/chunking/__init__.py:542-547`). Bảng lớn cắt theo nhóm hàng, lặp lại header (`strategies.py:140-170`).
8. **Kiểm phủ số và ký tự sau chunk** (chỉ quan sát, tất định). Đây là tín hiệu tốt để nâng thành cổng, với điều kiện so với text **trước** làm sạch (`ingest_stages.py:868-909`).
9. **Trạng thái và tiến độ đổi trong một UPDATE** để UI không thấy trạng thái nửa vời (`ingest_stages_final.py:354-386`). Có test ghim hành vi kreuzberg fallback (theo comment `ocr_factory.py:24-26`, [chỉ thấy tên test]).

---

## Phụ lục A — mặc định cờ ảnh hưởng luồng nạp (code; seed script; DB thật = CHƯA ĐO)

| Cờ | Mặc định trong code | `scripts/init_system_config.py` |
|---|---|---|
| `ingestion_cleaning_enabled` | `True` (`ingest_stages.py:296-297`) | `true` (231) |
| `whole_doc_enabled` / `whole_doc_threshold_chars` | `True` / 1500 (`ingest_stages.py:412-413`; `_06_llm_defaults.py:106`) | `true` / 4000 (80-81) |
| `parent_child_enabled` | `False` (`ingest_stages.py:483`) | `true` (84) |
| `late_chunking_enabled` | `True` (`ingest_stages_store.py:359`) | `true` (76) |
| `late_chunking_sliding_enabled` | `True` (`_18_…:167`) | — |
| `contextual_retrieval_enabled` | `False` (`_11_…:111`) | `true` (102) |
| `cr_enhanced_enabled` | `False` (`_11_…:145`) | — |
| `enrichment_enabled` | `settings.enrichment.enabled` [chỉ thấy tên] | `true` (90) |
| `enriched_prefix_persist_in_content` | `True` (`_11_…:95`) | — |
| `narrate_then_embed_enabled` | `False` (`_20_…:81`) | — |
| `vi_compound_segmentation_ingest_enabled` | `True` (`_12_…:48`) | `true` (219) |
| `structured_ref_extraction_enabled` | `True` (`_02_…:144`; regex, không phải LLM) | — |
| `metadata_extraction_enabled` | `False` | `false` (234) |
| `graph_rag_default_mode` | `"disabled"` | `"disabled"` (178) |
| `vlm_provider` | `"null"` | — |
| `ingest_min_leaf_embed_coverage` | 0.8 (`_20_…:239`) | — |
| `embedding_provider` | env `EMBEDDING_PROVIDER` → `system_config` → `"litellm"` (`bootstrap.py:308-318`); migration 20260626 đặt `"zeroentropy"`, 1280 chiều | — |
