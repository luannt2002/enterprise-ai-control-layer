# W2 — Tri thức và luồng tự động · workgpt_master_ragbot

- Bản đọc: `/home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot` (không có git). Mọi đường dẫn bên dưới tính từ gốc đó.
- Cách làm: CHỈ ĐỌC code, SQL và schema. Không chạy app, không chạm DB, không chạy test. Mọi số đo về DB thật (chỉ mục, độ trễ, số dòng) là **CHƯA ĐO**.
- Nhãn: **[đã đọc]** là đã mở đoạn code được dẫn. **[chỉ thấy tên]** là mới thấy qua grep hoặc outline, chưa đọc thân hàm.
- Lời khai không tin: `README.md` của thư mục audit (không dùng), `CHANGELOG.md`, `RAGBOT_FLOW.md`, comment trong code. Khi trích thì ghi rõ "lời khai".
- Tài liệu ngoài duy nhất được trích: README của pgvector (github.com/pgvector/pgvector, nhánh master, đọc ngày 23/11/2026). Ghi là "trích pgvector".

Độ phủ đọc:
- [đã đọc] toàn tệp: `services/embedding.service.ts`, `services/document-parser.service.ts`, `services/document.service.ts`, `prisma/ragbot-prisma.service.ts`, `src/cron/cron.manager.ts`, `src/cron/bot-cron.manager.ts`, `system-workflow/services/system-workflow.service.ts`, `system-workflow/controllers/workflow-hook.controller.ts`, `customer-flow/customer-flow.service.ts`, `customer-flow/customer-flow.controller.ts`, `services/sales-followup.service.ts`, `cron/handlers/reengage.handler.ts`, `cron/handlers/self-review.handler.ts`, `services/self-review.service.ts` (1–225), các tệp `sql/*.sql` liên quan, `controllers/document.controller.ts`, model `Document`, `AiTool` và `BotAiTool` trong `prisma-ragbot/schema.prisma`.
- [đã đọc] từng đoạn: `tool-executor.service.ts` 1–520, `test-console.service.ts` 160–445, `step-test-run.service.ts` 1–400, `graph-validator.ts` 60–200, `graph-runner.service.ts` 1–200, `google-docs.service.ts` 1–180, `google-sheets-lookup.service.ts` (26–70, 155–215, 438–575), `google-docs-query.service.ts` 29–43, `assist.service.ts` 125–200, `call-qc.service.ts` 250–292, `bot-agent.service.ts` 430–640, `tool-generator.service.ts` 135–200, `customer-flow.policy.ts` 1–150, `pipeline-config.service.ts` 881–920, `campaign.service.ts`, `campaign.repository.ts`, `guards/chat-api-key.guard.ts` 1–80, `utils/anthropic-native.ts` (đầu tệp, 125–150).
- [chỉ thấy tên]: `versioning.service.ts` (outline), `ssrf-guard.ts` (chỉ thấy có `dns.lookup`), `business-report`, `cost-digest`, các handler monitoring, các executor trong `pipeline/executors/`, `db-advisor.service.ts` (chỉ thấy chỗ gọi LLM).

Đường dẫn viết tắt: `S/` = `src/modules/ragbot/services/`, `P/` = `src/modules/ragbot/pipeline/`.

---

## 1. Luồng

### 1.1 Schema kho vector [đã đọc]

`prisma-ragbot/schema.prisma:86-107`, model `Document`, bảng `documents`:

| cột | kiểu | ghi chú |
|---|---|---|
| `id` | text, uuid v7 | |
| `bot_id` | text, FK `bots.id`, ON DELETE CASCADE | **trường lọc duy nhất** khi truy hồi |
| `title` | varchar(512) | "Tên (Dòng n)" hoặc "Tên (Phần i/n)" |
| `content` | text | |
| `url` | varchar(1024) | khoá logic của một tài liệu, không có unique |
| `metadata` | **json** (không phải jsonb) | `rowBased`, `rowNumbers`, `rowHashes`, `chunkIndex`… |
| `embedding` | `Unsupported("vector")?` | **không ghi số chiều, cho phép NULL** |
| `source_type`, `source_id`, `last_synced_at`, `remote_modified_at` | | để đồng bộ lại |

Chỉ mục khai trong schema:
- `ix_documents_bot_id (bot_id)`;
- `ix_documents_source_id (source_id)`;
- `@@index([embedding], map: "idx_documents_embedding_hnsw")` (dòng 105).

Prisma không biểu diễn được HNSW: dòng này không có `type:` và không có opclass. Repo **không có DDL tạo bảng `documents` hay chỉ mục HNSW**: grep `hnsw|ivfflat|vector_cosine_ops|vector(1536` trên cả repo chỉ ra đúng dòng 105. Nguồn duy nhất nói về HNSW là lời khai `CHANGELOG.md:247`: "pgvector HNSW cho `documents.embedding` (search 7ms)". Lúc khởi động app chạy `CREATE EXTENSION IF NOT EXISTS vector` (`prisma/ragbot-prisma.service.ts:59-64`).

Các cột **không có**: phiên bản, trạng thái (nháp/hiệu lực/hết hiệu lực), ngày hiệu lực, chủ tài liệu, ACL, `business_id`, model embedding đã dùng, unique `(bot_id, url, chunk/row)`.

### 1.2 Luồng nạp tài liệu [đã đọc]

Cửa vào:

| # | cửa vào | gọi tới | kiểm trùng? |
|---|---|---|---|
| a | `POST /ragbot/documents/bot/:botUid/import-url` (`controllers/document.controller.ts:41-52`) | `importFromUrl` | **không** |
| b | `POST /ragbot/documents/create` (`document.controller.ts:77-88`) | `createDocument` (`S/document.service.ts:640-687`) | có, check-then-insert theo `(bot_id, url)` (650-653), không khoá |
| c | kích hoạt bot provider ragbot: `S/bot.service.ts:642-650` → `syncDocumentsFromWorkgpt` (389-530) | `createDocument` từng `zalo_workgpt_customer_document.linkurl` | có (476-490) |
| d | tiện ích "Học nhanh từ web": `S/assist-extensions.service.ts:177-198` | `createDocument` cho tối đa 100 URL, rồi tạo hoặc bật bot cron `document_sync` | có |
| e | `POST /ragbot/documents/rechunk` (`document.controller.ts:90-97`) và bot cron `document_sync` (`src/cron/bot-cron.manager.ts:212-238`) | `rechunkDocument` | — |

Mọi route `/ragbot/documents/*` đi qua `ChatApiKeyGuard`. **Chưa đặt `RAGBOT_CHAT_API_KEY` thì guard cho qua hết** (`guards/chat-api-key.guard.ts:35-45`). Có đặt thì một key dùng chung cho mọi bot (không gắn với `botUid`), hoặc JWT admin.

`importFromUrl(botUid, url)` (`S/document.service.ts:266-511`):

1. Tìm `bots` theo `bot_uid`; không có thì 404 (267-274).
2. `detectSourceType` và `extractFileId` (281-282; `S/google-docs.service.ts:40-63`).
3. URL có `docs.google.com` thì lấy OAuth token của tài khoản app chung (`oauth.getAccessToken()`, 286-288), rồi `getFileInfo` lấy tên và `modifiedTime` (291-299). Lỗi Drive thì trả `name:null` và không ném (`google-docs.service.ts:123-126`); tên rơi về "Document".
4. Dựng link tải (`buildGoogleExportUrl`, 231-253):
   - Sheet → `export?format=xlsx`, giữ `gid` nếu link có; không có `gid` thì `firstSheetOnly`.
   - Doc → `export?format=docx`.
   - URL khác: tên tệp là đoạn cuối URL nếu có dấu `.`, không thì `downloaded_<ts>.txt` (309-321).
5. `getGoogleAuthHeader` (257-261): URL Google thì đính `Bearer <token app>`. Header chỉ gửi khi hop hiện tại là host Google (`isGoogleHost` 128-135, dùng ở 156-158).
6. `downloadToTempFile` (137-224):
   - `assertUrlAllowed` chạy ở mỗi hop (152), tối đa 5 redirect;
   - giới hạn 50MB (19, 196-204);
   - tên tệp tạm ngẫu nhiên (145), xoá tệp khi lỗi (211-221).
7. `parseDocument` (`S/document-parser.service.ts:18-52`):
   - pdf dùng `pdf-parse`, docx/doc dùng `mammoth`, xlsx/xls dùng `exceljs`, txt đọc thô;
   - đuôi khác thì lỗi "Unsupported file type";
   - Excel: dòng 1 là header, mỗi dòng dữ liệu thành object `{row_number, <header>: value}` (91-162). `row_number` đếm lại từ đầu ở mỗi tab (113, 126).
8. Parse lỗi hoặc nội dung rỗng thì ném lỗi, không ghi gì (338-345).
9. Rẽ nhánh theo loại tệp (356):
   - **xlsx có `structuredRows`** → `chunkByRows(rows, RAGBOT_ROWS_PER_CHUNK=1)` (1079-1085) → `formatRowsAsText` thành "--- Dòng n ---\nCột: giá trị" với ô trống ghi "(trống)" (1095-1118) → `rowHashes[row] = md5(JSON.stringify(row))[0:8]` (1123-1126). Embed bằng `batchGenerateEmbeddings(…, 50)` (395, 1131-1141). Ghi bằng `$executeRawUnsafe`, ghép chuỗi 50 dòng một lệnh, escape bằng cách nhân đôi dấu `'` (398-440).
   - **Còn lại** → `chunkText(content, RAGBOT_CHUNK_SIZE=1300, RAGBOT_CHUNK_OVERLAP=200)` (443, 1039-1065): cửa sổ trượt, lùi về `[.!?]\s` trong 200 ký tự cuối. Embed theo lô (446), rồi INSERT từng dòng có tham số (468-489).
10. Xoá tệp tạm trong `finally` (505-510).

Toàn bộ không có transaction, không đếm khớp, không có trạng thái `READY/FAILED`. Embedding tính xong hết rồi mới INSERT, nên lỗi API embedding không để lại chunk dở. Lỗi DB ở lô INSERT thứ k thì các lô trước vẫn nằm lại.

Sau khi import, `createDocumentTool` (694-746) tạo `BotAiTool`:
- `toolName = toToolCode(tên)`;
- `config = {displayName, description:"Use this tool when the user asks about …", mode:'embedding', documentUrl:url, limit:5}`;
- `bot_ai_tools` có unique `(bot_id, tool_name)` (`schema.prisma:177`).

`rechunkDocument(botUid, url)` (796-877):
1. Lấy các chunk của `(bot_id, url)`; không có thì 404 (807-817).
2. URL Google: lấy `modifiedTime`. Nếu `remoteModifiedAt ≤ firstDoc.remoteModifiedAt` thì trả `skipped` (823-841). `firstDoc` là dòng đầu của `findMany`, không có `orderBy`.
3. `metadata.rowBased` → `incrementalSyncSpreadsheet` (847-850).
4. Không phải sheet: import bản mới trước, rồi xoá id cũ. Import lỗi thì xoá phần mới đã ghi, giữ bản cũ (852-868).

`incrementalSyncSpreadsheet` (883-1034):
1. Dựng map `row_number → {docId, hash}` từ metadata (891-904).
2. Tải và parse lại. Parse lỗi thì ném, để khỏi xoá sạch các dòng cũ (929-933).
3. Từng dòng:
   - mới → `generateEmbedding` rồi INSERT (955-983);
   - hash khác → `generateEmbedding` rồi UPDATE (984-1009);
   - mỗi dòng một lời gọi embedding, tuần tự.
4. Dòng cũ không còn trong sheet thì xoá (1017-1022).

```mermaid
flowchart TD
  A1["POST import-url (không kiểm trùng)"] --> IMP["importFromUrl"]
  A2["POST create / syncDocumentsFromWorkgpt / applyWeb"] --> CD{"createDocument: đã có chunk cùng bot_id+url?"}
  CD -->|"có"| TOOL["createDocumentTool: BotAiTool mode=embedding, limit=5"]
  CD -->|"chưa"| IMP
  IMP --> META["Drive getFileInfo bằng OAuth app chung hoặc API key"]
  META --> KIND{"loại URL"}
  KIND -->|"sheet"| X1["export xlsx, giữ gid; không gid thì chỉ tab đầu"]
  KIND -->|"doc"| X2["export docx"]
  KIND -->|"khác"| X3["tên theo đoạn cuối URL, không có dấu chấm thì .txt"]
  X1 --> DL["downloadToTempFile: SSRF mỗi hop, tối đa 5 redirect, 50MB"]
  X2 --> DL
  X3 --> DL
  DL --> PARSE["parseDocument: pdf, docx, xlsx, txt"]
  PARSE -->|"lỗi hoặc rỗng"| ERR["throw, không ghi gì"]
  PARSE --> SP{"xlsx có structuredRows?"}
  SP -->|"có"| ROW["1 dòng = 1 chunk dạng Cột: giá trị, kèm rowHashes"]
  SP -->|"không"| TXT["chunkText 1300 / 200"]
  ROW --> EMB["generateEmbeddings 50 mỗi lô, OpenAI EMBEDDING_MODEL"]
  TXT --> EMB
  EMB --> INS["INSERT documents, không transaction"]
  INS --> TOOL
  R0["POST rechunk / bot cron document_sync"] --> R1{"Drive modifiedTime mới hơn?"}
  R1 -->|"không"| SK["skipped"]
  R1 -->|"có hoặc không biết"| R2{"metadata.rowBased?"}
  R2 -->|"có"| INC["so hash theo row_number: insert hoặc update 1 embedding mỗi dòng, xoá dòng mất"]
  R2 -->|"không"| RE["import bản mới rồi xoá id cũ; lỗi thì xoá phần mới"]
```

### 1.3 Luồng truy hồi [đã đọc]

Đường chat chính (khách hỏi, bot tra tài liệu):

1. Tool tài liệu được đưa cho LLM với schema `{query: string, limit?: number}` (`S/tool-generator.service.ts:141-169`). Mỗi tài liệu là một tool riêng, tên `toolCode`.
2. Vòng agent (lát chat) gọi `toolExecutor.execute(name, args, bot.id, retrievedDocIds, ctx, traceTool)` (`S/bot-agent.service.ts:572-579`). Bộ `retrievedDocIds` tạo mới mỗi lượt (449).
3. `ToolExecutorService.execute` (`S/tool-executor.service.ts:176-268`):
   - tìm `BotAiTool` theo `(botId, toolName, enabled:true, tool.isActive)` (184-192);
   - gộp template (209-210);
   - trừ hạn mức `consumeForTool` (241-247);
   - dispatch theo `tool.code` (251-253).
4. `executeDocumentSearch` (275-313): `documentUrl` lấy từ `config` phía server, **không lấy từ tham số LLM**. `mode` là `embedding` hoặc `live_db`; mode khác thì trả lỗi.
5. `searchDocuments` (315-389), mode embedding:
   - `requestLimit = clamp(limit + retrievedDocIds.size, 1, 10)` (325);
   - `generateEmbedding(query)` (326);
   - `vectorSearch(botId, emb, requestLimit, query /*keyword*/, documentUrl)` (329-335);
   - bỏ id đã lấy trong lượt (345), cắt còn `limit` (346);
   - ghi trace chỉ ở chế độ chi tiết (352-359);
   - rỗng thì trả `success:true` với `{documents:[],sources:[]}` (361-370);
   - có thì ghép `content` bằng `\n\n---\n\n` (372-380): **không có id, tiêu đề, url hay điểm**;
   - lỗi (kể cả lỗi embedding) thì trả `success:false`, "Lỗi khi tìm kiếm" (381-388).
6. Kết quả về LLM thành tin `role:'tool'`. Lỗi thì thành `{"error": …}` (`bot-agent.service.ts:598-600`), và vòng agent đi tiếp. `allSources` chỉ nhận `data.sources` (594), mà `data` ở nhánh có kết quả là chuỗi, nên nguồn luôn rỗng.

Câu SQL truy hồi (`prisma/ragbot-prisma.service.ts:105-184`), mọi giá trị động đều qua `$n`:

```sql
-- Nhánh LAI: khi keyword có ít nhất một từ dài từ 2 ký tự (117-121).
-- Cả 3 caller đều truyền keyword = câu hỏi.
-- weight: 0.3 nếu từ khớp /^[A-Za-z]{1,3}\d{2,6}$/ (mã sản phẩm), ngược lại 0.15 (124, 136)
SELECT id, title, content, url, metadata,
  (1 - (embedding <=> $1::vector)) + (CASE WHEN content ILIKE $3 OR title ILIKE $3 THEN w ELSE 0 END + …) AS similarity,
  (CASE WHEN content ILIKE $3 OR title ILIKE $3 THEN 1 ELSE 0 END + …) >= ceil(W/2) AS is_exact_match
FROM documents
WHERE bot_id = $2 [AND url = $k]
ORDER BY similarity DESC
LIMIT $n;                                     -- $3.. = '%từ%' (148-158)

-- Nhánh THUẦN: chỉ khi không có keyword, hoặc mọi từ ngắn hơn 2 ký tự (162-183)
SELECT …, 1 - (embedding <=> $1::vector) AS similarity
FROM documents WHERE bot_id = $2 [AND url = $3]
ORDER BY embedding <=> $1::vector LIMIT $n;
```

Lọc theo bot và tenant:
- Chỉ lọc `bot_id = <bots.id nội bộ>` ngay trong `WHERE` của cùng câu SQL. Phần dense và phần ILIKE dùng chung một filter.
- Không lọc theo `business_id`, ACL hay hiệu lực.
- `bot.id` lấy từ `botUid` của request chat (xác thực thuộc lát khác).

Đường `live_db` (`tool-executor.service.ts:395-490`):
1. Lấy `documents` distinct `sourceId` của bot (và `url`), theo `source_type` (420-433).
2. Sheet: `GoogleSheetsLookupService.lookupMultipleSheetsWithParams` gọi gviz `tq`:
   - sheet ≤ 200 dòng thì trả nguyên sheet (`google-sheets-lookup.service.ts:507-516`);
   - lớn hơn thì đi các tầng: tier 0 `product_code` khớp chính xác, tier 1 AND từ khoá, tier 2 OR có chấm điểm, tier 3 theo `raw_intent` (523-575).
3. Doc: `export?format=txt` cả tài liệu, mỗi lần gọi (`google-docs-query.service.ts:29-43`), rồi lọc theo từ khoá.
4. Cả hai **không đính OAuth** (`axios.get(url, {timeout})`, `google-sheets-lookup.service.ts:68,176`; `google-docs-query.service.ts:33`).

Caller khác dùng chung `vectorSearch` (ngoài lát, chỉ ghi phần truy hồi):
- `S/assist.service.ts:148-167` `kbCandidates`: lấy `limit*4` (156), lọc `is_exact_match || similarity >= 0.35` (48, 159), khử trùng theo thân nội dung (160-165).
- `S/call-qc.service.ts:264-292` `kbContext`: 10 kết quả mỗi query (271), ngưỡng 0.35 (51, 276), lấy 5, chạy đua với timeout (289).
- Cả hai **không truyền `documentUrl`** và không xét `BotAiTool.enabled`.

```mermaid
flowchart TD
  U["Tin khách"] --> AG["bot-agent: vòng tool, lát chat"]
  AG -->|"LLM gọi tool tài liệu: query, limit"| EX["ToolExecutorService.execute: BotAiTool enabled + hạn mức"]
  EX --> MODE{"config.mode"}
  MODE -->|"embedding"| QE["generateEmbedding(query)"]
  QE -->|"lỗi"| E1["success:false, LLM nhận error rồi vẫn trả lời"]
  QE --> VS["vectorSearch: bot_id, url = config.documentUrl, LIMIT tối đa 10"]
  VS --> HY{"có từ dài từ 2 ký tự?"}
  HY -->|"có, gần như luôn"| SQLH["SQL lai: cosine + điểm ILIKE, ORDER BY similarity DESC, không dùng được chỉ mục ANN"]
  HY -->|"không"| SQLP["SQL thuần: ORDER BY khoảng cách cosine tăng dần"]
  SQLH --> F["bỏ id đã lấy trong lượt, cắt limit, KHÔNG có ngưỡng"]
  SQLP --> F
  F --> OUT["ghép content bằng ---, không id, tiêu đề, điểm; về LLM dạng role=tool"]
  MODE -->|"live_db"| LD["gviz Sheets / export txt Docs, không OAuth"]
  LD --> OUT
  AS["assist.kbCandidates / call-qc.kbContext"] --> VS2["vectorSearch không lọc url, ngưỡng 0.35 trên điểm lai"]
```

### 1.4 Luồng flow, workflow, cron [đã đọc]

Có **bốn** cơ chế chạy nền. Cả bốn đều chạy trong tiến trình, không có khoá phân tán:

| cơ chế | ở đâu | job |
|---|---|---|
| `node-cron` hệ thống | `src/cron/cron.manager.ts`, gọi từ `src/main.ts:158-159` | 13 job trong `CRON_JOBS` (45-137): db-perf-snapshot, bot-audit-sync, monitoring ngày/giờ, execution-log-cleanup, fbcheck-backfill, cost-digest, bot-activity-stats, abms-invoice-sync, reengage-24h (mặc định **tắt**, 110-115), extension-expiry, business-report, bot-self-review |
| `node-cron` theo bot | `src/cron/bot-cron.manager.ts`, gọi từ `main.ts:160-165` | các dòng `bot_cron_jobs` (`sql/2026-09-03_bot_cron_jobs.sql`) |
| `setInterval` | `S/sales-followup.service.ts:64` (5 phút); `S/chat-job.service.ts:70-71` (lát chat) | nhắc khách im lặng |
| `@nestjs/schedule` | `S/versioning.service.ts:490` | dọn phiên bản prompt cũ lúc 00:00 [chỉ thấy tên] |

Cron hệ thống (`cron.manager.ts`):
1. `initializeCronJobs` đọc override trong `cron_job_settings` (288-298). Lịch sai cú pháp thì quay về lịch trong code (300-315).
2. `scheduleTask` dùng `noOverlap`, múi giờ VN (269-280).
3. `executeJob` (196-267):
   - cờ `running` nằm trong RAM (198-204);
   - INSERT `cron_job_runs`, chạy handler, UPDATE kết quả;
   - dọn lịch sử quá 90 ngày (248-265).
4. Bấm tay: `triggerCronJob` (473-479).
5. Controller có `JwtAuthGuard + Roles('ADMIN')` (`controllers/cron-jobs.controller.ts:32-34`).

Bot cron (`bot-cron.manager.ts`):
1. `initializeBotCronJobs` nạp mọi job một lần lúc khởi động (342-359). Job sửa thẳng trong DB, không qua API, chỉ được nhận sau khi restart.
2. Kiểm hợp lệ (103-147): `job_type ∈ {pipeline, document_sync}`; graph kiểm với `purpose:'cron'`; cấm `debounce`; tối đa 30 step.
3. `pipeline` → `runPipelineJob` (163-210): dựng `ExecutionContext` với `sender_id = cron:<id>`, history rỗng, `maxIterations: 3`, `data.cron`, rồi gọi `graphRunner.execute` hoặc `pipelineService.execute`. Node `ai_call` **được phép** trong cron, nên cron có thể gọi LLM qua lát chat.
4. `document_sync` → `runDocumentSyncJob` (212-238): `SELECT DISTINCT url FROM documents WHERE bot_id=$1`, gọi `rechunkDocument` tuần tự từng URL. Job thành công khi `failed === 0`.

Engine sơ đồ (`P/graph/graph-runner.service.ts:10-41, 43-`):
- chạy topo, tuần tự;
- `joinMode` any/all;
- node `disabled` thì luồng chảy qua;
- `condition` sai chỉ bỏ đúng node đó;
- `onError` là stop hoặc continue.

Workflow hệ thống (`system-workflow.service.ts`):
1. URL công khai `GET|POST|PUT|PATCH|DELETE /workflows/hooks/:key`, có `@SkipThrottle` (`workflow-hook.controller.ts:15-60`).
2. `trigger` (237-260):
   - rate limit trong RAM theo key+IP và theo IP (371-391);
   - tìm theo `key`; sai method thì 405; đang tắt thì 403;
   - chỉ kiểm `x-workflow-secret` nếu workflow có `secret` (255), so bằng `timingSafeEqual` (414-419).
3. `execute` (274-313):
   - ghi `system_workflow_runs`;
   - `buildContext` không có bot, `logTarget:'system'`, có `secrets` (315-341);
   - chạy `graphRunner.execute`;
   - mode `immediate` trả 200 trước rồi chạy nền (307-311).
4. Validator `purpose:'system'` chỉ cho các node `webhook, transformer, code, if, switch, foreach, google_sheets_*` (`P/graph/graph-validator.ts:81-84, 151`). **Không có `ai_call`**, nên workflow hệ thống không gọi LLM.

Khách tự sửa luồng (`customer-flow/`):
1. Route nội bộ có `StrictInternalKeyGuard` (`customer-flow.controller.ts:12-15`).
2. `requireDesigner` đòi tiện ích `flow_designer` đang hiệu lực (`customer-flow.service.ts:44-55`).
3. `check` (97-105): `checkCustomerGraph` áp các luật:
   - nút khoá, cấm `code/debug/branch`, trường chỉ admin chỉnh (`customer-flow.policy.ts:13-16, 140-`);
   - ngữ pháp biểu thức hẹp (52-);
   - sau đó `validateGraphOnly`.
4. `saveDraft` (108-117).
5. `publish` (120-154): lần đầu lưu version 0 là bản gốc (135-140) → `pipelineConfig.saveGraph` (validate lại, `S/pipeline-config.service.ts:881-920`) → INSERT `bot_flow_versions` → xoá nháp.
6. `rollback` (157-182): xuất bản lại bản cũ thành phiên bản mới.

Bảng thử (admin):
- **Test console** `S/test-console.service.ts:160-400`:
  - bot n8n thì gửi sang webhook n8n (183-193, 405-444);
  - bot ragbot chạy pipeline hoặc sơ đồ với `SKIP_TYPES = ['debounce','webhook','google_sheets_append']` (275). Ở sơ đồ thì node bị đánh `disabled`, không xoá.
- **Step/flow test run** `S/step-test-run.service.ts`:
  - `SIDE_EFFECT_TYPES` gồm `google_sheets_append`, `google_sheets_bulk_upsert`, `multi_message_send`, `counter_next` (149-154), cộng webhook không phải GET (384-388);
  - có tác dụng phụ thì trả `needConfirm` cho tới khi người dùng xác nhận (317, 409);
  - node có output ghim thì thay bằng step `code` trả giá trị cố định (300-304).

Nhắc khách im lặng (`S/sales-followup.service.ts`):
1. `onModuleInit` (52-66): cần `ANTHROPIC_API_KEY`. Tắt bằng `SALES_FOLLOWUP=0`, chạy khô bằng `SALES_FOLLOWUP_DRY=1`. Tạo bảng `sales_followups` ngay lúc chạy.
2. `tick` (72-100):
   - đánh dấu `replied_at` cho tin nhắc đã được khách trả lời;
   - lấy bot có `bot_ai_tools.tool_name='sales_os'` và `config.followup='true'`;
   - giờ không nhắc mặc định 21h–8h;
   - mức nhắc `tat/nhe/vua`.
3. `runBot` (110-126): chỉ kênh zalo/messenger. Hội thoại phải có `muc_dich='mua'`, khách nhắn trong hôm nay giờ VN, khách im ≥ 30 phút, bot nói sau cùng.
4. `maybeFollow` (128-173):
   - chặn: tối đa 3 lần mỗi đợt im lặng, ≤ 6 lần mỗi tuần, khách đã xin dừng, `STOP_RE`, tin cuối là tin nhóm;
   - mốc thời gian 30 phút / 3 giờ / 20 giờ;
   - `compose` dùng Claude;
   - `POST ${WORKGPT_API_URL}/ai/bot/send/message-users` **không có header xác thực** (157-162);
   - INSERT `sales_followups`, rồi INSERT tin `messages` role assistant.

Cron khác trong lát:
- `reengage-24h` (`cron/handlers/reengage.handler.ts`): nội dung tin cố định do admin đặt, **không có LLM**; chặn dội backlog theo `activated_at` (70-71); có hạn mức (88-89); ghi log cả khi lỗi để không retry dồn (99-103).
- `bot-self-review` (`S/self-review.service.ts`): gom ≤ 12 hội thoại 24h qua, LLM chấm theo rubric, ghi tệp JSON, đẩy ticket devsheet, gửi email.
- Module `campaign`: CRUD đọc DB chính, `setupCampaignConfig/Bots` chỉ chuyển tiếp webhook (`campaign.service.ts:53-71`). Không có AI, không có lịch.

```mermaid
flowchart LR
  subgraph NC["node-cron trong tiến trình, cờ running nằm trong RAM"]
    CM["cron.manager: 13 job, override cron_job_settings"] --> RUN1["executeJob: ghi cron_job_runs"]
    RUN1 --> SR["bot-self-review: OpenAI chấm rubric"]
    RUN1 --> RG["reengage-24h: tin cố định, mặc định tắt"]
    BCM["bot-cron.manager: bot_cron_jobs"] --> RUN2["executeBotJob"]
    RUN2 -->|"pipeline"| GR["GraphRunner / PipelineService, có thể gọi ai_call"]
    RUN2 -->|"document_sync"| RC["rechunkDocument từng URL"]
  end
  SI["setInterval 5 phút"] --> SF["SalesFollowup: chọn hội thoại, Claude soạn, gửi qua api.workgpt"]
  HOOK["/workflows/hooks/:key công khai"] --> SW["trigger: rate limit, method, enabled, secret tuỳ chọn"]
  SW --> GR2["GraphRunner: node không cần bot, không ai_call"]
  CF["api.workgpt: customer-flow, internal key"] --> CFS["draft / check / publish / rollback, saveGraph + bot_flow_versions"]
  TC["Test console / step-test-run, admin"] --> GR3["GraphRunner: tắt 3 loại node / hỏi xác nhận side effect"]
```

---

## 2. Bảng điểm chạm model

Reranker: **0**. `grep -rn rerank src` không ra dòng nào.

| # | file:line | nhà cung cấp · biến cấu hình | mục đích | đầu vào → đầu ra | TRƯỚC / SAU | lỗi thì sao |
|---|---|---|---|---|---|---|
| E1 | `S/embedding.service.ts:28` `generateEmbedding` | OpenAI SDK · `OPENAI_API_KEY`, `EMBEDDING_MODEL` (mặc định `text-embedding-3-small`, dòng 18) · timeout 30s, `maxRetries:2` (17) | embed 1 chuỗi | chuỗi cắt còn 8000 **ký tự** (23-26) → `number[]` | — | ném `Failed to generate embedding` (34-38). Thiếu key chỉ `console.warn` lúc khởi động (13-15) và hỏng ở lần gọi đầu. Số chiều không được kiểm; `getEmbeddingDimension` (65-73) không ai gọi |
| E2 | `S/embedding.service.ts:49` `generateEmbeddings` | như E1 | embed theo lô (100 mỗi lô bên trong) | `string[]` → `number[][]`, **không cắt** độ dài | — | ném lỗi, hỏng cả lô |
| C1 | `S/document.service.ts:395` → 1136 | E2 | embed chunk dòng sheet khi nạp | text "Cột: giá trị" của mỗi dòng → vector | TRƯỚC: parse, chunk theo dòng, hash. SAU: INSERT ghép chuỗi 50 dòng mỗi lệnh | lỗi thì `importFromUrl` ném trước khi INSERT, không ghi gì. `createDocument` trả `failed:1`; route import-url trả lỗi |
| C2 | `S/document.service.ts:446` → 1136 | E2 | embed chunk văn bản khi nạp | chunk 1300 ký tự → vector | TRƯỚC: `chunkText`. SAU: INSERT từng dòng | như C1. Rechunk: giữ bản cũ (858-863) |
| C3 | `S/document.service.ts:958` | E1 | embed dòng sheet mới khi đồng bộ tăng dần | 1 dòng → vector | TRƯỚC: so hash. SAU: INSERT | ném lỗi giữa vòng: các dòng trước đã ghi, vòng xoá chưa chạy; cron ghi `LỖI` cho URL đó (`bot-cron.manager.ts:231-234`) |
| C4 | `S/document.service.ts:987` | E1 | embed lại dòng đã đổi | như C3 | SAU: UPDATE theo `docId` | như C3 |
| C5 | `S/tool-executor.service.ts:326` | E1 | embed câu truy vấn của đường chat | `args.query` do LLM viết, không chuẩn hoá → vector | SAU: SQL lai (329-335), bỏ id đã lấy, cắt `limit`, ghép content | **có fallback âm thầm**: `success:false` → LLM nhận `{"error":…}` (`bot-agent.service.ts:598-600`) rồi vẫn tự viết câu trả lời; không có cờ `degraded` |
| C6 | `S/assist.service.ts:152` (ngoài lát) | E1 | embed câu hỏi cho trợ lý nhân viên | `query.slice(0,1000)` | SAU: `vectorSearch` ×4, ngưỡng 0.35, khử trùng | `kbSearch` nuốt lỗi, trả context rỗng (182-185); chỉ có log warn |
| C7 | `S/call-qc.service.ts:268` (ngoài lát) | E2 | embed các truy vấn khi chấm cuộc gọi | `queries[i].slice(0,1000)` | SAU: `vectorSearch` 10 mỗi query, ngưỡng 0.35, top 5 | lỗi hoặc timeout thì trả `''` âm thầm (289-292) |
| L1 | `S/sales-followup.service.ts:182` | Anthropic Messages API gọi bằng `fetch` (`utils/anthropic-native.ts:131-150`) · `ANTHROPIC_API_KEY` · **model hard-code `'claude-sonnet-5-5'`** (107) · timeout 45s (56) | soạn tin nhắc khách im lặng | system cố định "nhân viên tư vấn WorkGPT (Innocom)…" + hướng dẫn chiến thuật (177-180); user: profile ≤ 800 ký tự + 14 tin gần nhất, mỗi tin ≤ 500 ký tự (176, 181) → văn bản ≤ 600 ký tự, bỏ ngoặc kép (183) | TRƯỚC: 7 cổng chặn (128-149). SAU: gửi tin thật qua api.workgpt, ghi `sales_followups` + `messages` | ném lỗi thì `maybeFollow` bắt, chỉ log (125); không gửi, không ghi, 5 phút sau thử lại (mất tiền gọi lại, khách không bị ảnh hưởng). Kết quả rỗng thì bỏ qua (152). Đầu ra **không có kiểm nào bằng code** ngoài trim/slice |
| L2 | `S/self-review.service.ts:142` | OpenAI SDK · `OPENAI_API_KEY` · `SELF_REVIEW_MODEL` (mặc định `'gpt-5.6-luna'`, 27; comment đầu tệp vẫn ghi gpt-4.1-mini) · `temperature:0`, `max_tokens:1600`, `json_object` | QA hội thoại 24h, đề xuất nâng cấp | ≤ 12 hội thoại × 16 tin × 260 ký tự, cắt còn 24k ký tự (120-152) → JSON `{diem_manh, van_de, de_xuat}` (153-154) | SAU: ghi tệp `/var/www/html/ragbot.workgpt.ai/self_reviews/<ngày>_<bot>.json` (197-198), tạo ticket devsheet, gửi email `DIGEST_EMAIL_TO` | `JSON.parse` hoặc API lỗi thì bỏ qua bot đó, chỉ log (200-202). Job vẫn trả `ok:true`; số bot lỗi không có trong summary |
| G | gián tiếp: bot cron `pipeline`, test console, step/flow test → `ai_call` → `S/bot-agent.service.ts:468,618`; `structured_extract` (`P/executors/structured-extract.executor.ts:72`); `vision_extract` (`P/executors/vision-extract.executor.ts:70`) | thuộc lát chat [chỉ thấy tên] | | | | |

Tham chiếu ngoài lát (không đếm): `S/db-advisor.service.ts:382`, `DB_ADVISOR_MODEL` mặc định `gpt-4.1-mini`. Admin bấm tay mới chạy; cron `db-perf-snapshot` chỉ chụp `pg_stat_statements`, không gọi LLM (`cron/handlers/db-perf-snapshot.handler.ts`).

**Kết quả đếm:**
- 9 điểm chạm trực tiếp: 7 điểm embedding (C1–C7, đi qua 2 hàm gốc E1, E2) và 2 điểm LLM sinh (L1, L2).
- Trong 9 điểm đó, 7 điểm thuộc lát này. Hai điểm C6 và C7 là caller ngoài lát dùng chung hàm truy hồi.
- 0 reranker.
- Cộng 1 nhóm gián tiếp (G) thuộc lát chat.

---

## 3. Đối chiếu đặc tả tier (`notes/ai-doanh-nghiep-tier-dac-ta.md`, bảng C0.1–C2.10)

Chỉ chấm phần thuộc lát này. Phần nằm ở lát khác ghi "ngoài lát".

| mã | kết quả | bằng chứng |
|---|---|---|
| C0.1 Danh tính, phạm vi, hạn mức | MỘT PHẦN | Route nạp tài liệu: guard cho qua hết khi chưa đặt `RAGBOT_CHAT_API_KEY` (`chat-api-key.guard.ts:35-45`); key dùng chung, không gắn bot; `botUid` lấy từ path (`document.controller.ts:36,46`). Có hạn mức theo tool (`tool-executor.service.ts:241-247`); embedding không có hạn mức theo tenant. Customer-flow có internal key + kiểm tiện ích (tốt) |
| **C0.2** Kho có phiên bản, vòng đời, ACL | **THIẾU** | `documents` không có version, trạng thái, ngày hiệu lực, chủ hay ACL (`schema.prisma:86-107`). Rechunk ghi đè hoặc xoá bản cũ, không giữ `superseded` (`document.service.ts:866-868, 998-1022`). Không có transaction nạp, không đếm khớp chunk/vector, không có `FAILED`. Tài liệu thiếu trường vẫn vào chỉ mục với tên "Document". Chỉ có mầm: `remote_modified_at`, `last_synced_at`, `rowHashes`. Prompt và output mapping thì có phiên bản (`versioning.service.ts`, dùng `$transaction`) nhưng tri thức thì không |
| C0.3 Logic nghiệp vụ bằng code + validator | ngoài lát (phần sơ đồ: có) | Validator sơ đồ `graph-validator.ts`; policy của khách `customer-flow.policy.ts:13-16, 52-, 140-` |
| **C0.4** Lọc trước theo tenant, ACL, hiệu lực | MỘT PHẦN | Có: `WHERE bot_id = $2` nằm trong cùng câu SQL nên dense và ILIKE chung một filter (`ragbot-prisma.service.ts:155,180`); `documentUrl` lấy từ config server (`tool-executor.service.ts:282`). Thiếu: không có ACL hay hiệu lực. assist và call-qc bỏ qua `enabled` và `documentUrl` (`assist.service.ts:156`, `call-qc.service.ts:271`). Danh tính OAuth Google dùng chung cho mọi tenant khi nạp (rủi ro R5). Nếu planner có dùng HNSW thì filter thành post-filter (trích pgvector: "filtering is applied _after_ the index is scanned"), nhưng hiện câu SQL không dùng HNSW (R1) |
| C0.5 Kết thúc an toàn, không fallback âm thầm | THIẾU (nhánh truy hồi) · CÓ một phần (nhánh nạp) | Truy hồi: embedding lỗi thì LLM vẫn trả lời (C5); kết quả rỗng thì vẫn để LLM viết (`tool-executor.service.ts:361-370`); live_db với sheet/doc private thì ra "Không tìm thấy" (R9); assist và call-qc trả `''` (C6, C7). Nạp (tốt): parse lỗi thì dừng (929-933); rechunk giữ bản cũ (852-864) |
| C0.6 Vết có phiên bản | MỘT PHẦN | Trace KB (scanned, returned, điểm) chỉ ghi ở chế độ chi tiết (`tool-executor.service.ts:86-88, 352-359`). Lượt chat thật không lưu chunk id, model embedding hay phiên bản chỉ mục. Có `cron_job_runs`, `system_workflow_runs`, `system_workflow_step_logs` và đã che bí mật (`system-workflow.service.ts:296-304`) |
| C0.7 Bộ đo, golden set, cổng hồi quy | THIẾU | Không có test cho `document.service`, `vectorSearch` hay `chunkText`. `__tests__` chỉ có `trace.test.ts` chạm `scoreKbDoc`. Ngưỡng ghi "cần đo lại trên dữ liệu thật" (`trace/trace-redact.ts:21-23`) |
| C0.8 Pháp lý tối thiểu | THIẾU, và **trái** ở L1 | Prompt nhắc khách ra lệnh "không nói đây là tin tự động" (`sales-followup.service.ts:179`). Tin do AI soạn được gửi cho khách không có dòng công bố |
| C1.1 Chuẩn hoá đầu vào tiếng Việt | THIẾU | Không `normalize('NFC')` ở nạp lẫn truy vấn (grep `normalize(` không ra dòng nào trong `document.service` hay `tool-executor`). Tách từ bằng `split(/\s+/)`, tức theo âm tiết (`ragbot-prisma.service.ts:119`) |
| **C1.2** Truy hồi một lượt mạnh | MỘT PHẦN | Có hybrid: cosine + ILIKE `%từ%`, cộng điểm cố định 0.15/0.3. Không có BM25, IDF hay tách từ, không có rerank, cắt theo số lượng (≤ 10) chứ không theo token. Chunk theo dòng cho sheet (tốt), cửa sổ cố định cho văn bản. Embed toàn văn chunk (đúng tinh thần đặc tả) |
| C1.3 Kiểm đủ bằng chứng | THIẾU | Đường chat không có ngưỡng nào (`tool-executor.service.ts:345-380`). assist và call-qc dùng ngưỡng 0.35 trên điểm lai, thang trộn lẫn (R2) |
| C1.4 Sinh có trích dẫn | THIẾU (ở đầu ra truy hồi) | Kết quả chỉ có `content` ghép, không id, tiêu đề hay url (372-380), nên model không có gì để trích; `sources` luôn rỗng (`bot-agent.service.ts:594`). assist có `[n] tiêu đề` (`assist.service.ts:181`) |
| C1.5 Kiểm đầu ra bằng code | THIẾU (trong lát) | L1 gửi thẳng văn bản LLM cho khách (`sales-followup.service.ts:151-162`) |
| C1.6 Định tuyến luật | ngoài lát | — |
| C1.7 Người duyệt hành động rủi ro cao | MỘT PHẦN | Tốt: đề xuất của self-review chờ admin duyệt, bot không tự sửa (`self-review.service.ts:10`, email 212-224); step-test-run hỏi xác nhận side effect (317, 409). Thiếu: test console chạy tool AI có tác dụng phụ mà không hỏi (R8); L1 tự gửi (rủi ro thấp, có chế độ khô) |
| C1.8 FAQ đã duyệt, cache chính xác | THIẾU (trong repo) | Không có cache câu trả lời hay cache embedding câu hỏi. Chỉ có prompt cache phía nhà cung cấp (`prompt_cache_key`, CLAUDE_CACHE_BREAK), đó là cache token chứ không phải cache đáp án. assist nói "cache" nằm ở api.workgpt (lời khai, `assist.service.ts:3`): CHƯA ĐO |
| C2.1 Router học | THIẾU | — |
| C2.2 Detector faithfulness | THIẾU | — |
| C2.3 Semantic cache | THIẾU | — |
| C2.4 Chế độ full-text | MỘT PHẦN | live_db trả nguyên sheet ≤ 200 dòng, gọi là "parity n8n" (`google-sheets-lookup.service.ts:507-516`). Không có cổng đo |
| C2.5 Vòng sửa có trần, truy hồi đa bước | MỘT PHẦN | LLM được gọi tool tài liệu nhiều lần trong một lượt, có trần `maxIterations` (cron đặt 3) và khử id đã lấy (`tool-executor.service.ts:325, 345`). Không đo |
| C2.6 GraphRAG | THIẾU | — |
| C2.7 Ngữ cảnh do LLM viết cho chunk | THIẾU | Tiêu đề chunk chỉ là "Tên (Phần i/n)" (453-455) |
| C2.8 Mở tự động theo nhánh | MỘT PHẦN | L1 có `SALES_FOLLOWUP_DRY` (chạy bóng) và bảng đo `replied_at` theo chiến thuật (78-82), nhưng không có cổng số để bật/tắt |
| C2.9 Tự host | THIẾU (trong lát) | OpenAI và Anthropic qua API |
| C2.10 Chọn chiến lược chunk theo tài liệu | MỘT PHẦN | Luật cứng: xlsx thì theo dòng, còn lại theo cửa sổ (356, 443). Không dùng LLM, không đo |

---

## 4. Lỗi và rủi ro

### 4.A Kiểm riêng khẳng định "RAG của workgpt không dùng được chỉ mục HNSW"

**Kết luận: ĐÚNG cho mọi lời gọi truy hồi thật [đã đọc]. Lý do là hình dạng câu SQL, không phụ thuộc chỉ mục được định nghĩa thế nào.**

1. Luật của pgvector (trích pgvector): *"the `ORDER BY` must be the result of a distance operator (not an expression) in ascending order"*. README còn ghi rõ ví dụ `ORDER BY 1 - (embedding <=> '[3,1,2]') DESC LIMIT 5; -- no index`.
2. Nhánh lai của workgpt là `ORDER BY similarity DESC` với `similarity = (1 - (embedding <=> $1::vector)) + (Σ CASE … ILIKE …)` (`ragbot-prisma.service.ts:152,156`). Đây đúng là dạng "no index", lại còn cộng thêm biểu thức. Planner bắt buộc phải tính khoảng cách cho **mọi dòng** khớp `bot_id = $2` (quét theo `ix_documents_bot_id` hoặc seq scan), rồi sort top-N.
3. Ba caller đều bật nhánh lai: `tool-executor.service.ts:333` (truyền `query`), `assist.service.ts:156` (truyền `query`), `call-qc.service.ts:271` (truyền `queries[k]`). Chỉ cần câu hỏi có một từ dài từ 2 ký tự là vào nhánh lai (117-121). Vì vậy nhánh thuần (dạng index được) gần như là code chết.
4. Phần chưa rõ, **CHƯA ĐO**: dù nhánh thuần có được gọi thì vẫn có thể không dùng được chỉ mục, vì:
   - (a) DDL thật không có trong repo;
   - (b) schema ghi `Unsupported("vector")` không số chiều. Nếu cột thật không có chiều thì HNSW chỉ dựng được dưới dạng expression index `((embedding::vector(1536)) …)`, mà `ORDER BY embedding <=> …` không khớp expression đó;
   - (c) opclass phải là `vector_cosine_ops` mới khớp `<=>` (trích pgvector: "Add an index for each distance function you want to use");
   - (d) nếu index được dùng, `WHERE bot_id` là post-filter: với `hnsw.ef_search` mặc định 40, một bot chiếm 10% bảng chỉ còn trung bình khoảng 4 dòng (trích pgvector), trừ khi bản ≥ 0.8.0 bật `hnsw.iterative_scan`.
5. Hệ quả:
   - Kết quả hiện tại **chính xác** (quét đủ trong một bot, không mất recall do ANN). Đây là chuyện hiệu năng, không phải chuyện đúng sai.
   - Chi phí mỗi lời gọi là O(số chunk của bot × (1 phép cosine 1536 chiều + 4·W phép ILIKE)): mỗi từ có 2 CASE, mỗi CASE so 2 cột. Không có chỉ mục trigram.
   - HNSW (nếu có) chỉ tốn công ghi mà không được dùng.
   - Con số "7ms" trong CHANGELOG là lời khai, CHƯA ĐO.
6. Lệnh tự kiểm (chỉ đọc, chạy trên DB ragbot):
   ```sql
   SELECT indexdef FROM pg_indexes WHERE tablename='documents';
   SELECT format_type(atttypid, atttypmod) FROM pg_attribute WHERE attrelid='documents'::regclass AND attname='embedding';
   SELECT idx_scan FROM pg_stat_user_indexes WHERE indexrelname='idx_documents_embedding_hnsw';  -- ~0 nghĩa là không dùng
   SELECT extversion FROM pg_extension WHERE extname='vector';
   EXPLAIN (ANALYZE, BUFFERS) <câu lai ở 145-158, thay $n bằng giá trị thật của một bot lớn>;
   ```

### 4.B Đã đọc code (có bằng chứng file:line)

| # | mức | phát hiện | bằng chứng | kịch bản hỏng |
|---|---|---|---|---|
| R1 | Trung bình | HNSW không được dùng (mục 4.A) | `ragbot-prisma.service.ts:145-158` | bot có hàng chục nghìn dòng sheet thì mỗi lần tra phải quét toàn bộ dòng của bot |
| R2 | **Cao** | Điểm lai cộng hai thang khác nhau và không có trần. Mỗi âm tiết khớp chuỗi con được +0.15 (mã SP +0.3). Ngưỡng 0.35 của assist/call-qc áp trên **điểm lai**, trong khi trace ghi 0.35 là ngưỡng trên **điểm ngữ nghĩa đã trừ điểm từ khoá** | `ragbot-prisma.service.ts:119,136,152`; `assist.service.ts:159`; `call-qc.service.ts:276`; `trace/trace-redact.ts:21-27`; `trace/turn-trace.recorder.ts:113-133` | câu "giá bao nhiêu vậy shop" có 5 âm tiết phổ biến. Một chunk không liên quan nhưng chứa đủ 5 âm tiết được +0.75 và vượt chunk đúng có cosine khoảng 0.5. `ILIKE '%ao%'` khớp cả "bao", "sao". Một từ khớp (+0.15) cộng cosine 0.2 là qua ngưỡng 0.35 của assist. Biên độ: CHƯA ĐO (lấy từ trace: `scoreKbDoc` có tách `semantic`/`keyword_bonus`) |
| R3 | **Cao** | Đường chat không có ngưỡng hay kiểm đủ bằng chứng; lỗi embedding thì LLM vẫn tự trả lời | `tool-executor.service.ts:345-388`; `bot-agent.service.ts:598-600` | OpenAI embedding lỗi hoặc hết quota: mọi lượt chat mất phần tra tài liệu, bot vẫn trả lời bằng phỏng đoán, không có cờ nào (đúng ca "13 giờ mất phần tra tài liệu" mà C0.5 nêu) |
| R4 | Cao | Chunk trùng: route import-url không kiểm trùng; `createDocument` kiểm rồi mới chèn mà không khoá; bảng không có unique; tool-executor không khử trùng nội dung | `document.controller.ts:41-52`; `document.service.ts:650-662`; `schema.prisma:102-106`; `tool-executor.service.ts:345-346`. Comment `assist.service.ts:153-155` khai đã gặp trùng ở prod ("đồng bộ hai lần") | gọi import hai lần thì top-k toàn bản sao; model không thấy biến thể khác |
| R5 | Trung bình | Danh tính OAuth Google dùng chung cho mọi tenant khi nạp, kiểu "confused deputy": tenant A nạp được Doc/Sheet private của tenant B, miễn tài liệu đó đã share cho tài khoản app | `document.service.ts:255-261, 286-288, 324`; `google-docs.service.ts:30-35`; guard cho qua hết hoặc key chung (`chat-api-key.guard.ts:35-45`) | người giữ key (hoặc bất kỳ ai, nếu chưa đặt key) cùng với link tài liệu private của tenant khác thì đọc được nội dung qua bot của mình. Cần biết ID tài liệu (khó đoán) |
| R6 | Trung bình | Vòng đời tài liệu: tắt tool tài liệu chỉ có tác dụng ở tool-executor; assist và call-qc vẫn tra mọi chunk của bot, kể cả chunk mồ côi do route import-url tạo (không có tool) | `tool-executor.service.ts:184-192`; `assist.service.ts:156`; `call-qc.service.ts:271`; `document.service.ts:266` (không tạo tool) | admin tắt bảng giá cũ, nhưng trợ lý nhân viên và bộ chấm cuộc gọi vẫn dùng giá cũ |
| R7 | Trung bình | Sales-followup: persona cứng "WorkGPT (Innocom)" và lời mời "nhắn THỬ… kích hoạt" áp cho **mọi** bot bật `sales_os.followup`; ra lệnh giấu chuyện tin tự động; hard-code model; chạy bằng `setInterval` nằm ngoài trang Cron (không có `cron_job_runs`, master không tắt được, chỉ tắt bằng env); gọi api.workgpt không có header xác thực | `sales-followup.service.ts:26-37, 84-85, 107, 157-162, 177-180, 64` | bot bán hàng của một tenant khác bật followup thì khách của họ nhận tin xưng là nhân viên WorkGPT và mời "dùng thử" WorkGPT |
| R8 | Trung bình | Test console chỉ bỏ `debounce/webhook/google_sheets_append`, còn sót `google_sheets_bulk_upsert`, `multi_message_send`, `counter_next`, trong khi chính repo xếp các loại này là side effect. Tool AI (email, webhook update_info, zalo_handoff, bankfeeds) chạy thật vì executor không có chế độ thử; chỉ tool CRM issue bỏ qua sender test | `test-console.service.ts:275`; so với `step-test-run.service.ts:149-154` và `graph-validator.ts:61-66`; `crm-issue-tool.ts:82-89` | admin thử bot ở console: ghi đè sheet của khách, gửi tin hay email thật, tăng bộ đếm đơn, tạo đơn thanh toán |
| R9 | Trung bình | live_db không đính OAuth: tài liệu private được nạp nhờ OAuth, nhưng tra trực tiếp thì thất bại rồi trả "Không tìm thấy" với `success:true`. Ngoài ra dòng đầu của sheet khách bị log mỗi lần gọi | `google-sheets-lookup.service.ts:68,176,207,461-479`; `google-docs-query.service.ts:33-42` | bot ở chế độ live_db với sheet private trả lời khách "không có thông tin", không có cảnh báo nào |
| R10 | Thấp–TB | Đồng bộ sheet tăng dần khoá theo `row_number`, và hash gồm cả `row_number`. Chèn 1 dòng giữa sheet là đổi hash mọi dòng phía sau; đổi tên cột là đổi cả sheet. Embedding lại tuần tự 1 lời gọi mỗi dòng, không lô, không transaction. Nếu `RAGBOT_ROWS_PER_CHUNK>1` thì UPDATE ghi đè chunk nhiều dòng bằng 1 dòng, và xoá cả chunk khi chỉ 1 dòng mất, tức **mất dữ liệu âm thầm** (chỉ khi đổi env; mặc định là 1) | parser 126; `document.service.ts:1123-1126, 900, 958, 987, 1007, 1019` | sheet 5.000 dòng đổi header thì 5.000 lời gọi OpenAI tuần tự trong cron |
| R11 | Thấp | xlsx nhiều tab nạp qua link trực tiếp (không phải Google): `row_number` trùng giữa các tab, map bị ghi đè, sinh chunk mồ côi và cập nhật qua lại mỗi lần đồng bộ | parser 100-101, 113-127; `document.service.ts:897-903` | mỗi lần đồng bộ là embedding lại liên tục |
| R12 | Thấp | `chunkText` sinh chunk đuôi thừa (≤ 200 ký tự, nằm trọn trong chunk trước) khi phần còn lại của cửa sổ cuối dài trong khoảng (1100, 1300]. Lần theo tay: L=2400, không có dấu câu → [0,1300), [1100,2400), [2200,2400). Nếu đặt `RAGBOT_CHUNK_SIZE ≤ overlap+200` thì vòng lặp có thể không tiến (vô hạn) | `document.service.ts:1039-1065` | chunk ngắn chiếm một chỗ trong top-k. Kiểm bằng unit test `chunkText('x'.repeat(2400))` chờ 2 phần tử. **Đã lần theo tay, chưa chạy** |
| R13 | Thấp | "Học nhanh từ web" nạp HTML thô: URL không có đuôi thì thành `.txt` và đọc nguyên HTML; URL `.html` hoặc chỉ có tên miền thì ra "Unsupported file type" | `document.service.ts:309-321`; parser 29-45, 197-214; `assist-extensions.service.ts:177-185` | chunk đầy thẻ, script, CSS. Nội dung web (có thể chứa prompt injection) đi thẳng vào ngữ cảnh. Đồng bộ hằng tuần nạp lại toàn bộ (URL không phải Google nên không có `modifiedTime`) |
| R14 | Thấp | Không lưu model embedding theo chunk và không kiểm số chiều. Đổi `EMBEDDING_MODEL` sang model khác chiều thì mọi lần tra lỗi (rồi rơi vào R3); đổi sang model cùng chiều (ada-002 với 3-small) thì điểm vô nghĩa mà không ai biết | `embedding.service.ts:18, 65-73`; schema không có cột model | đổi env một dòng là toàn bộ hệ thống hỏng truy hồi |
| R15 | Thấp | Cron không có khoá phân tán: cờ `running`/`busy` nằm trong RAM. `ecosystem.config.js` (bản dev) đặt `instances: 1` | `cron.manager.ts:198-204`; `bot-cron.manager.ts:244-248`; `sales-followup.service.ts:73-74` | nếu prod chạy từ 2 tiến trình (cấu hình prod CHƯA ĐO): email self-review ×2, tin nhắc ×2, đồng bộ tài liệu chạy song song rồi INSERT trùng (bảng không có unique) |
| R16 | Thấp | `customer-flow.publish` không có transaction: `saveGraph` chạy trước, INSERT version chạy sau. Hai lần xuất bản đồng thời tính cùng `next`, vi phạm UNIQUE **sau khi** sơ đồ đã được áp | `customer-flow.service.ts:132-146` | bot chạy một sơ đồ không có dòng phiên bản tương ứng |
| R17 | Thấp | Workflow hook: `secret` là tuỳ chọn, `null` thì ai cũng gọi được; `secrets` lưu jsonb dạng rõ; `toDto` trả `secret` của hook dạng rõ cho admin; rate limit chỉ trong RAM | `system-workflow.service.ts:255, 653`; `sql/2026-10-08_system_workflows.sql` (cột `secrets jsonb`) | workflow PayOS quên đặt secret thì bất kỳ ai cũng kích hoạt được (sơ đồ có node `code` và `webhook`) |
| R18 | Thấp | Bulk INSERT sheet ghép chuỗi bằng `$executeRawUnsafe`, chỉ nhân đôi `'`. An toàn khi `standard_conforming_strings=on` (mặc định PG). Đây là mẫu dễ vỡ nằm cạnh nhánh có tham số. Chưa chứng minh được injection | `document.service.ts:403-437` | ai đó đổi cấu hình PG thì tên tệp Drive hoặc nội dung ô trở thành đường injection |
| R19 | Thấp | Bảng RAG của test console luôn rỗng: lọc `tc.tool === 'search_documents'` trong khi tên tool là `toToolCode(tên)`, và regex `\[\d+\]` không khớp định dạng `---` | `test-console.service.ts:312, 325`; `document.service.ts:701`; `tool-executor.service.ts:372-374` | admin tưởng bot không tra tài liệu (trace chi tiết vẫn có) |
| R20 | Thấp | self-review: job báo `ok:true` dù có bot lỗi; tệp JSON chứa trích hội thoại khách nằm dưới `/var/www/html/...` | `self-review.service.ts:24, 197-202, 226` | xem mục 4.C, rủi ro lộ PII |

### 4.C Mới nghi (kèm cách kiểm)

| # | nghi gì | cách kiểm (chỉ đọc) |
|---|---|---|
| N1 | Chỉ mục HNSW thật có dạng gì (cột có chiều không, opclass, expression index), có được dùng lần nào không | các lệnh SQL ở mục 4.A |
| N2 | Độ trễ của câu lai trên bot lớn vượt ngưỡng chấp nhận | `EXPLAIN (ANALYZE, BUFFERS)` câu lai với bot có nhiều chunk nhất: `SELECT bot_id, count(*) FROM documents GROUP BY 1 ORDER BY 2 DESC LIMIT 5` |
| N3 | Có dòng `embedding IS NULL` (dữ liệu cũ từ thời n8n/Python). Với `ORDER BY similarity DESC`, PG mặc định `NULLS FIRST` nên các dòng đó lên **đầu** | `SELECT count(*) FROM documents WHERE embedding IS NULL` |
| N4 | Dữ liệu cũ được embed bằng model khác nhưng cùng 1536 chiều | lấy 1 chunk, embed lại bằng model hiện tại, cosine với vector đã lưu phải ≈ 1.0 |
| N5 | `ILIKE` không gập hoa/thường được chữ có dấu tiếng Việt nếu DB dùng `LC_CTYPE=C` (trace dùng JS `toLowerCase`, nên hai bên tính điểm khác nhau) | `SELECT datctype FROM pg_database WHERE datname=current_database()`; thử `SELECT 'ĐỒNG' ILIKE '%đồng%'` |
| N6 | Thư mục `self_reviews` được web server phục vụ công khai | đọc cấu hình nginx của `ragbot.workgpt.ai`; không gọi URL thật |
| N7 | Endpoint `/ai/bot/send/message-users` của api.workgpt không đòi xác thực (sales-followup gọi trơn) | đọc code api.workgpt (repo khác) |
| N8 | Prod chạy nhiều instance (R15) | `pm2 describe <app>` trên server prod (đọc) |
| N9 | Chạy `prisma db push`/`migrate` với `prisma-ragbot/schema.prisma` có thể dựng lại `idx_documents_embedding_hnsw` thành btree hoặc xoá nó (Prisma không biết HNSW). Các tệp SQL đều dặn "KHÔNG prisma db push" | `prisma migrate diff --from-url <bản sao DB> --to-schema-datamodel prisma-ragbot/schema.prisma --script` trên **bản sao**, đọc script sinh ra |
| N10 | DNS rebinding TOCTOU: `assertUrlAllowed` resolve một lần, axios resolve lại | đọc thân `P/ssrf-guard.ts`, xem có ghim IP (custom `lookup`/agent) không [chỉ thấy tên] |
| N11 | Google export Doc private không có OAuth trả trang đăng nhập HTML với mã 200, live_db coi đó là nội dung tài liệu | gọi thử `export?format=txt` cho một Doc private trên môi trường thử |

---

## 5. Mẫu làm tốt đáng giữ [đã đọc]

- **Truy hồi đã tham số hoá hết**: mọi giá trị động đi qua `$n`, chỉ có trọng số và ngưỡng do code sinh là literal (`ragbot-prisma.service.ts:112-158`). Theo lời khai, đây là bản sửa từ đợt GĐ0.
- **Tải tài liệu an toàn**:
  - SSRF kiểm ở mỗi hop vì redirect được theo tay;
  - Bearer chỉ gửi cho host Google;
  - trần 50MB, tên tệp tạm ngẫu nhiên, dọn tệp khi lỗi;
  - code ở `document.service.ts:127-224`.
- **Đồng bộ không làm mất bản cũ**: import trước, xoá sau, lỗi thì dọn phần mới (852-868). Đồng bộ tăng dần dừng khi parse lỗi để khỏi xoá sạch (929-933). Có comment giải thích lý do ngay tại chỗ.
- **Chunk dòng sheet tự mang header**: "Cột: giá trị", ô trống ghi "(trống)" (1095-1118). Hợp với bảng giá và danh mục sản phẩm.
- **`documentUrl` lấy từ config server**, không từ tham số LLM (`tool-executor.service.ts:282`). Model không tự trỏ được sang tài liệu khác.
- **Khử id đã lấy trong một lượt** khi LLM gọi tra cứu nhiều lần (325, 345-347). assist lấy dư ×4 rồi khử trùng nội dung trước khi cắt (`assist.service.ts:152-166`).
- **Trace KB tách điểm ngữ nghĩa và điểm từ khoá** (`turn-trace.recorder.ts:113-133`). Đây là công cụ để đo R2.
- **Cron quản trị được**:
  - lịch override trong DB, áp ngay không cần restart;
  - lịch sử `cron_job_runs` giữ 90 ngày;
  - `noOverlap`, bấm chạy tay, lịch sai cú pháp thì quay về mặc định (`cron.manager.ts`);
  - job có rủi ro cao (`reengage`) mặc định tắt.
- **Thử có xác nhận side effect** (`step-test-run.service.ts:317, 380-395`), và tắt node thay vì xoá để giữ nguyên topo sơ đồ (`test-console.service.ts:276-292`).
- **Khách tự sửa luồng có hàng rào nhiều lớp**:
  - nút do Innocom dựng thì khoá;
  - cấm `code`;
  - ngữ pháp biểu thức hẹp với danh sách từ cấm;
  - trường chỉ admin chỉnh;
  - version 0 giữ bản gốc; rollback là xuất bản mới, không xoá lịch sử;
  - code ở `customer-flow.policy.ts`, `customer-flow.service.ts:135-182`.
- **Workflow hệ thống**:
  - danh sách node trắng (không có LLM);
  - so secret bằng `timingSafeEqual`;
  - bỏ header `x-workflow-secret` khỏi dữ liệu;
  - `redactSecrets` trên log và phản hồi;
  - rate limit theo key+IP và theo IP, ghi log từ chối có giới hạn;
  - code ở `system-workflow.service.ts:86, 296-304, 371-412`.
- **Gửi tin tự động có phanh**:
  - sales-followup có chế độ khô, `STOP_RE`, giờ yên lặng, trần theo tuần và theo đợt, đo `replied_at` theo chiến thuật;
  - reengage chỉ nhắc hội thoại sau `activated_at`, có hạn mức, ghi log cả khi lỗi để không dội retry.
