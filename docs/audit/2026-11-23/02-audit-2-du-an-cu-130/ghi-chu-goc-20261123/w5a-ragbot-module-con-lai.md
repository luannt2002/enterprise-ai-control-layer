# W5a — Phần còn lại của module ragbot · workgpt_master_ragbot (23/11/2026)

**Phạm vi.** 76 tệp, 11.948 dòng, theo danh sách `ghi-chu-goc-20261123/danh-sach/w5a.txt`. Gồm: `ragbot.module.ts`; tiện ích pipeline (`sensitive-key`, `sandbox-helpers`, `turn-counter`, `interfaces`, `log-mask`, `step-validator`); `trace/` (2 tệp); `sales-core/core-blocks.ts`; 12 DTO; 19 controller quản trị; 4 tệp `utils/`; `prisma/ragbot-prisma.module.ts`; 16 service (monitoring, ai-tool, tool-template, callcenter, cost-digest…); `pipeline/graph/` (3 tệp); 11 executor (sheet, CRM, if/switch/branch, state, counter, debug).

**Đã biết, không lặp lại.** Mục 0, 3, 5 và phụ lục D, E của `PHAN-TICH-SAU-2-DU-AN-20261123.md`: H1–H14, M1–M34, L1–L30, D1–D6. Khi một phát hiện ở đây xác nhận hay mở rộng lỗi đã biết, tôi ghi rõ mã của lỗi đó.

**Quy ước đường dẫn.** Tính từ `src/modules/ragbot/`, trừ khi ghi khác. `src/…` tính từ gốc repo. `prisma-ragbot/schema.prisma` nằm ở gốc repo.

**Nhãn.**
- **[đã đọc]**: đã mở đúng các dòng đó trong lượt này.
- **[mới nghi]**: chưa đủ bằng chứng trong code; luôn kèm cách kiểm.
- **[trích]**: hành vi của thư viện, nói theo tài liệu hay hiểu biết sẵn có, chưa chạy trên đúng phiên bản dự án dùng.
- **CHƯA ĐO**: cần DB thật, app chạy, hoặc model thật.

**Chỉ đọc.** Chỉ dùng `cat`, `sed -n`, `grep`, `find`, `wc`, `sha256sum`, `awk`. Không chạy app, test hay trình thông dịch. Lệnh ghi duy nhất là tạo tệp này.
- Vân tay 76 tệp (`awk '{print $2}' danh-sach/w5a.txt | xargs sha256sum | sha256sum`, chạy trong `src/`): `2a493b94…3b17e2` lúc 12:08:38, trước khi đọc. Đo lại hai lần, cả hai cho cùng giá trị: lúc 12:20:06 (sau khi đọc) và lúc 12:23:39 (sau khi viết tệp này).
- `find <repo> -type f -mmin -90` ra 0 tệp.

**Tệp ngoài danh sách đã mở để đối chiếu** (đọc từng đoạn): `services/chat.service.ts` (138-159, 608-735, 901-1012), `services/versioning.service.ts` (grep + 485-515), `services/pricing.service.ts` (grep), `services/business-report.service.ts` (193-205 + grep), `services/assist.service.ts` (136-168), `services/tool-executor.service.ts` (80-100), `pipeline/pipeline.service.ts` (25-115), `pipeline/step-types.constants.ts` (276-352), `pipeline/executors/ai-call.executor.ts` (60-80), `controllers/bot.controller.ts` (110-130), `src/main.ts` (116-120), `src/cron/cron.manager.ts` (grep), `src/cron/cron.types.ts:74`, `src/cron/handlers/monitoring-daily.handler.ts`, `src/cron/handlers/execution-log-cleanup.handler.ts` (grep), `prisma-ragbot/schema.prisma` (226-311).

---

## 0. Kết luận ngắn

1. **Giám sát nói dối theo hai cách.**
   - Lỗi bị đếm hai lần. `chat.service` ghi `bot_error_logs` ngay lúc lỗi. Cron 00:00 lại đọc `messages.metadata.errorType` và chèn thêm một bản nữa, đặt giờ là đầu ngày. `skipDuplicates` không có tác dụng vì bảng chỉ có khoá chính uuid.
   - Lỗi âm thầm (H6) lại được đếm là "thành công", vì monitoring chỉ nhìn `errorType`. Bot không có tin nào hiện 100% thành công.
2. **Không dựng lại được bot đã chạy cấu hình gì vào một ngày đã qua.**
   - Có 4 đường ghi `bots.system_prompt`, chỉ 1 đường đi qua bảng phiên bản.
   - Bản prompt cũ (ARCHIVED) bị xoá sau 7 ngày.
   - Cấu hình pipeline bị ghi đè tại chỗ, không có lịch sử, không ghi người sửa.
   - `publishedBy` lấy từ body. Các endpoint đổi hành vi AI không ghi ai làm.
   - Sau 14 ngày, khi log thực thi bị xoá, không còn dấu vết nào.
3. **Hai luồng ghi sheet và CRM để model hoặc thời điểm quyết dữ liệu nghiệp vụ.**
   - `google_sheets_append` tính dòng cần ghi bằng cách đọc số dòng hiện có, rồi ghi vào dòng tiếp theo. Hai khách chốt đơn cùng lúc thì đè lên nhau.
   - `crm_order_format` có nhánh dự phòng "đọc form trong tin khách", nhưng code thật đọc **câu trả lời của AI**. Số tiền, SĐT và sản phẩm do model viết đi thẳng tới nhóm chuyên viên.
4. **Quản trị tool không kiểm loại tool rủi ro.**
   - `bankfeeds_payment`, `fb_check`, `zalo_handoff` nhận mọi config và tự bật ngay khi config không rỗng.
   - API trả nguyên `signing.secret` và `headers`.
   - Bind template ghi đè tool cùng tên đã cấu hình tay.
5. **Mẫu tốt có thật và nên nhân rộng.** `counter_next` (một câu UPSERT nguyên tử, lỗi nổi lên), `state_set` (merge jsonb ở tầng SQL), `if`/`switch` (biểu thức lỗi thì báo, không nuốt), `sheet_formula_render` (số do công thức sheet tính, không do LLM), `trace-hints` (gợi ý tất định, có test), helpers định nghĩa **bên trong** sandbox.

---

## 1. Bảng mọi tệp (76)

"Gọi từ đâu" là nơi import, đo bằng `grep -rnE "from '…/<tên>'"` trên `src/` (bỏ tệp test). Tên tệp ghi tắt theo thư mục.

### 1.1 Gốc module, pipeline, trace, sales-core (10)

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `ragbot.module.ts` | Khai 37 controller và các provider của module (service, 22 executor, guard), xuất 8 service | `src/app.module.ts:15`; `index.ts:1`; `src/modules/system-workflow/system-workflow.module.ts:6` | có |
| `pipeline/sensitive-key.ts` | Regex tên khoá nhạy cảm, dùng chung cho request-vars và trace-redact | `pipeline/request-vars.ts:3`; `trace/trace-redact.ts:13` | có |
| `pipeline/sandbox-helpers.ts` | Mã nguồn `helpers.*` và `extract*` chạy **trong** sandbox (bóc JSON, SHA-256/HMAC, lấy URL ảnh) | `services/chat.service.ts:16`; `services/test-console.service.ts:12`; `pipeline/executors/code.executor.ts:6` | có |
| `pipeline/turn-counter.ts` | Đếm lượt theo số tin của bot, cờ `capped` | `services/chat.service.ts:51` | có |
| `pipeline/interfaces.ts` | Kiểu `ExecutionContext`, `StepResult`, `PipelineStep`, các config step | `pipeline/index.ts:2`; `pipeline/request-vars.ts:1`; `services/pipeline-config.service.ts:3`; mọi executor (vd `switch.executor.ts:2`) | có |
| `pipeline/log-mask.ts` | Che giá trị nhạy cảm theo tên khoá và theo giá trị bí mật | `pipeline/pipeline.service.ts:16`; `src/modules/system-workflow/services/system-workflow.service.ts:19` | có |
| `pipeline/step-validator.ts` | Kiểm config step theo `configSchema`; cấm `if`/`switch` và `debounce` sai chỗ trong pipeline tuần tự | `services/pipeline-config.service.ts:5`; `pipeline/graph/graph-validator.ts:14`; `src/cron/bot-cron.manager.ts:30` | có |
| `trace/trace-hints.ts` | Tính tối đa 8 gợi ý tất định cho lượt chat thử (kb_not_found, tool_failed…) | `trace/turn-trace.recorder.ts:32` | có |
| `trace/turn-trace.types.ts` | Hợp đồng dữ liệu trace v1 dùng chung với app và api | `trace/trace-hints.ts:8`; `trace/turn-trace.recorder.ts:27` | có |
| `sales-core/core-blocks.ts` | Khối prompt tĩnh "nền tảng hành xử" và "Sales Core"; `SALES_CORE_VERSION` | `services/chat.service.ts:13`; `services/bot-agent.service.ts:12` | có |

### 1.2 DTO (12)

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `dto/rechunk-document.dto.ts` | `uid` + `url` (IsUrl) để chunk lại | `dto/index.ts:8` → `controllers/document.controller.ts:94` | có |
| `dto/versioning.dto.ts` | DTO lưu nháp, publish, rollback prompt và output mapping; có `publishedBy` từ body | `services/versioning.service.ts:17`; `controllers/versioning.controller.ts:30` | có |
| `dto/activate-provider.dto.ts` | Chọn provider `ragbot` hoặc `n8n` | `dto/index.ts:5` → `controllers/bot.controller.ts:93` | có |
| `dto/output-mapping.dto.ts` | Upsert, toggle, xoá mapping đầu ra (transformer là chuỗi JS) | `dto/index.ts:7` → `controllers/output-mapping.controller.ts:59` | có |
| `dto/update-document-tool.dto.ts` | Đổi mode (embedding/live_db), mô tả, limit 1–10 của tool tài liệu | `dto/index.ts:11` → `controllers/document.controller.ts:103` | có |
| `dto/import-url.dto.ts` | `url` (IsUrl) để nạp | `dto/index.ts:2` → `controllers/document.controller.ts:47` | có |
| `dto/system-prompt.dto.ts` | CRUD template prompt; gán, gỡ template cho bot | `dto/index.ts:6` → `controllers/system-prompt.controller.ts:50` | có |
| `dto/update-temperature.dto.ts` | `temperature` 0–2 | `dto/index.ts:3` → `controllers/bot.controller.ts:71` | có |
| `dto/callcenter-config.dto.ts` | Cấu hình máy lẻ SIP; regex `tenant_id` trước khi ghép đường dẫn portal | `services/callcenter.service.ts:12`; `controllers/assist-callcenter.controller.ts:15`; `dto/index.ts:12` | có |
| `dto/active-ragbot.dto.ts` | `uid` | `dto/index.ts:4` → `controllers/bot.controller.ts:84` | có |
| `dto/create-document.dto.ts` | `uid`, `urlDocument` (IsUrl), `toolName` | `dto/index.ts:9` → `controllers/document.controller.ts:81` | có |
| `dto/ai-tool.dto.ts` | DTO loại tool và tool của bot; `config` là object tự do | `controllers/ai-tool.controller.ts:31`; `dto/index.ts:10` | có |

### 1.3 Controller (19)

Mọi controller trong bảng này đều chạy sau `JwtAuthGuard` + `RolesGuard` + `@Roles('ADMIN')`, **trừ** `kb-search` và `prompt-hygiene`: hai controller đó dùng `StrictInternalKeyGuard`. Mọi controller được import ở `ragbot.module.ts` tại dòng ghi trong cột "Gọi từ đâu", và được khai trong mảng `controllers` (`:127-165`).

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `controllers/kb-search.controller.ts` | `POST ragbot/internal/kb-search`: trả đoạn tài liệu thô cho api.workgpt (MCP); `@SkipThrottle` | `ragbot.module.ts:75` | có |
| `controllers/prompt-hygiene.controller.ts` | `POST ragbot/internal/prompt-hygiene`: quét bí mật trong prompt, không dùng LLM | `ragbot.module.ts:76` | có |
| `controllers/assist-callcenter.controller.ts` | Gán, sửa, gỡ máy lẻ tổng đài cho customer; ghi người làm | `ragbot.module.ts:23` | có |
| `controllers/tool-template.controller.ts` | CRUD template tool; bind, unbind hàng loạt; không ghi người làm | `ragbot.module.ts:81` | có |
| `controllers/assist-pricing.controller.ts` | Version giá, đơn giá chi phí, ví khách, điều chỉnh ví tay | `ragbot.module.ts:28` | có |
| `controllers/assist-report.controller.ts` | Báo cáo kinh doanh JSON/HTML; gửi mail tới `to[]` bất kỳ | `ragbot.module.ts:29` | có |
| `controllers/assist-catalog.controller.ts` | Sửa thẳng `ai_extension_catalog` ở DB chính (giá, apply_meta) | `ragbot.module.ts:21` | có |
| `controllers/conversation-state.controller.ts` | Xem, xoá `pipeline_state`; xoá ngữ cảnh một khách | `ragbot.module.ts:113` | có |
| `controllers/output-mapping.controller.ts` | CRUD mapping đầu ra, ghi thẳng, không qua version | `ragbot.module.ts:15` | có |
| `controllers/ai-tool.controller.ts` | CRUD loại tool và tool của bot | `ragbot.module.ts:14` | có |
| `controllers/test-console.controller.ts` | Chat thử, xoá phiên thử | `ragbot.module.ts:38` | có |
| `controllers/bot-cron-jobs.controller.ts` | CRUD cron theo bot, kiểm sơ đồ, chạy ngay | `ragbot.module.ts:19` | có |
| `controllers/pipeline-config.controller.ts` | Lưu step, sơ đồ, layout; chạy thử node hoặc cả luồng; log cũ | `ragbot.module.ts:41` | có |
| `controllers/assist-db-advisor.controller.ts` | Xem truy vấn chậm, EXPLAIN, nhờ AI gợi ý (đã biết: `db-advisor.service.ts:382`) | `ragbot.module.ts:26` | có |
| `controllers/admin-reports.controller.ts` | Báo cáo hoạt động bot, tenant, tool, hạn gói; đối soát ABMS | `ragbot.module.ts:17` | có |
| `controllers/versioning.controller.ts` | Lưu nháp, publish, rollback prompt và mapping; dọn bản hết hạn | `ragbot.module.ts:39` | có |
| `controllers/assist-billing.controller.ts` | Hoá đơn, đặt tay hạn gói, xác nhận đã nhận tiền | `ragbot.module.ts:27` | có |
| `controllers/system-prompt.controller.ts` | CRUD template prompt; gán template vào bot (ghi đè prompt) | `ragbot.module.ts:16` | có |
| `controllers/bot-monitoring.controller.ts` | Số liệu theo giờ, lỗi theo giờ, timeline thực thi, backfill, chạy thử step | `ragbot.module.ts:40` | có |

### 1.4 Utils, prisma (5)

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `utils/reply-patterns.ts` | Regex `INFO_GAP_RE`, `ASK_CONTACT_RE`, `MARKDOWN_RE` | `services/chat.service.ts:47`; `trace/trace-hints.ts:9`; `trace/turn-trace.recorder.ts:33` | có |
| `utils/vi-style.ts` | Luật văn phong tiếng Việt chèn vào prompt | `services/bot-agent.service.ts:11`; `services/assist.service.ts:11`; `services/call-qc.service.ts:21` | có |
| `utils/memory-reset.ts` | Mốc xoá ngữ cảnh; danh sách trường hồ sơ được giữ | `services/conversation-state.service.ts:7`; `services/customer-profile.service.ts:17`; `services/step-test-run.service.ts:11` | có |
| `utils/response.util.ts` | Re-export `successResponse`… | `utils/index.ts:1` → mọi controller (vd `controllers/kb-search.controller.ts:12`) | có |
| `prisma/ragbot-prisma.module.ts` | Module Global cấp `RagbotPrismaService` | `ragbot.module.ts:6`; `src/modules/bot/bot.module.ts:6` | có |

### 1.5 Service (16)

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `services/system-prompt.service.ts` | CRUD template; `assignToBot` chép template đè `bots.system_prompt` | `ragbot.module.ts:57`; `controllers/system-prompt.controller.ts:20` | có |
| `services/google-oauth.service.ts` | Đổi refresh token của app@innocom.vn thành access token (scope drive full), cache trong RAM | `ragbot.module.ts:117`; `services/document.service.ts:7`; 4 executor sheet (vd `google-sheets-bulk-upsert.executor.ts:7`) | có |
| `services/google-sheets-query.service.ts` | Tra sheet bằng API key, tính điểm theo từ khớp | **0 nơi import, không có trong providers: code chết** | có |
| `services/monitoring-cron.handler.ts` | Tổng hợp `bot_daily_stats` và `bot_hourly_stats`, chèn `bot_error_logs`; backfill | `src/cron/handlers/monitoring-daily.handler.ts:7`; `src/cron/handlers/monitoring-hourly.handler.ts:7`; `controllers/bot-monitoring.controller.ts:27` | có |
| `services/telegram-alert.service.ts` | Gửi cảnh báo Telegram, throttle theo khoá | `ragbot.module.ts:82`; `services/bankfeeds.service.ts:19`; `services/portal-payment.service.ts:18` | có |
| `services/output-mapping.service.ts` | CRUD `bot_output_mappings` | `ragbot.module.ts:56`; `controllers/output-mapping.controller.ts:20` | có |
| `services/bot-monitoring.service.ts` | Số liệu hôm nay (đọc thời gian thực từ `messages`), lỗi và thành công theo giờ, timeline thực thi | `ragbot.module.ts:60`; `controllers/bot-monitoring.controller.ts:20` | có (1-1242) |
| `services/ai-tool.service.ts` | CRUD loại tool và tool của bot; validator config cho email, webhook, document_search | `ragbot.module.ts:55`; `services/tool-template.service.ts:14`; `services/assist-extensions.service.ts:15` | có (1-788) |
| `services/monitoring-aggregator.service.ts` | Bản sao cũ của tổng hợp ngày, dùng giờ máy | **0 nơi import, không có trong providers: code chết** | có |
| `services/callcenter.service.ts` | Chuyển tiếp cấu hình máy lẻ sang portal, ghép tên và SĐT customer | `ragbot.module.ts:62`; `controllers/assist-callcenter.controller.ts:14` | có |
| `services/conversation-state.service.ts` | Đọc, xoá `pipeline_state`; `resetMemory` bằng SQL jsonb | `ragbot.module.ts:114`; `controllers/conversation-state.controller.ts:13` | có |
| `services/bot-activity-stats.service.ts` | Dựng `bot_activity_daily` từ DB chính và ragbot | `src/cron/handlers/bot-activity-stats.handler.ts:6` | có |
| `services/cost-digest.service.ts` | Mail chi phí AI: OpenAI Costs API + ước tính theo token nội bộ + funnel Sales OS | `src/cron/handlers/cost-digest.handler.ts:5` | có |
| `services/credits.util.ts` | Hàm thuần: nhãn hoá đơn, kiểm điều chỉnh credit, gộp số liệu chép lời | `services/credits-admin.service.ts:9`; `services/billing.service.ts:12` | có |
| `services/email.service.ts` | Gửi mail qua nodemailer bằng SMTP truyền vào | `ragbot.module.ts:64`; `services/business-report.service.ts:11`; `services/self-review.service.ts:21` | có |
| `services/tool-template.service.ts` | Template tool dùng chung; bind hàng loạt bằng `INSERT … ON CONFLICT DO UPDATE` | `ragbot.module.ts:79`; `services/tool-executor.service.ts:17`; `services/bot-agent.service.ts:21` | có |

### 1.6 Graph và executor (14)

Mọi executor được import ở `ragbot.module.ts` (dòng ghi trong bảng) và đăng ký vào pipeline tại `services/chat.service.ts:138-159`.

| Tệp | Làm gì | Gọi từ đâu | Đã mở |
|---|---|---|---|
| `pipeline/graph/graph-converter.ts` | Đổi `steps[]` cũ (kể cả `branch`) thành sơ đồ; tự dàn toạ độ | `services/pipeline-config.service.ts:8`; `src/cron/bot-cron.manager.ts:27` | có |
| `pipeline/graph/graph-types.ts` | Kiểu node, edge; cổng ra của `if`/`switch`; `nodeToStep` | `services/pipeline-config.service.ts:6`; `services/test-console.service.ts:20`; `src/cron/bot-cron.manager.ts:24` | có |
| `pipeline/graph/graph-sanitize.ts` | Cắt field lạ của node trước khi kiểm và lưu | `services/pipeline-config.service.ts:9`; `customer-flow/customer-flow.service.ts:14`; `src/cron/bot-cron.manager.ts:26` | có |
| `pipeline/executors/crm-order-format.executor.ts` | Bóc `<CRM>{…}</CRM>` từ câu AI (hoặc lấy từ structured_extract), đánh số đơn theo ngày, định dạng tin và tin báo nội bộ | `ragbot.module.ts:100`; `services/chat.service.ts:29` | có |
| `pipeline/executors/switch.executor.ts` | Rẽ nhiều hướng, case khớp đầu tiên thắng | `ragbot.module.ts:111`; `services/chat.service.ts:40` | có |
| `pipeline/executors/google-sheets-bulk-upsert.executor.ts` | Upsert nhiều dòng theo khoá, ghi theo lô 1.000 ô | `ragbot.module.ts:107`; `services/chat.service.ts:36` | có |
| `pipeline/executors/if.executor.ts` | Node điều kiện hai cổng; biểu thức lỗi thì báo lỗi | `ragbot.module.ts:110`; `services/chat.service.ts:39` | có |
| `pipeline/executors/property-location-match.executor.ts` | Đọc cả sheet bất động sản, khớp tên ga tiếng Nhật, nối kết quả vào tin khách | `ragbot.module.ts:104`; `services/chat.service.ts:33` | có |
| `pipeline/executors/branch.executor.ts` | Nhánh kiểu cũ (sub-pipeline); lỗi điều kiện bị nuốt | `ragbot.module.ts:95`; `services/chat.service.ts:24`; `services/test-console.service.ts:16` | có |
| `pipeline/executors/state-set.executor.ts` | Ghi, xoá cờ `pipeline_state` bằng merge jsonb | `ragbot.module.ts:115`; `services/chat.service.ts:42` | có |
| `pipeline/executors/sheet-formula-render.executor.ts` | Đọc dòng sheet đã có công thức tính sẵn, thay `[[P]]` trong câu AI | `ragbot.module.ts:103`; `services/chat.service.ts:32` | có |
| `pipeline/executors/counter-next.executor.ts` | Bộ đếm theo kỳ, một câu UPSERT nguyên tử | `ragbot.module.ts:112`; `services/chat.service.ts:41` | có |
| `pipeline/executors/debug.executor.ts` | Ghi giá trị biểu thức vào log, không bao giờ làm hỏng pipeline | `ragbot.module.ts:96`; `services/test-console.service.ts:17`; `pipeline/index.ts:11` | có |
| `pipeline/executors/google-sheets-append.executor.ts` | Upsert hoặc append một dòng, chỉ ghi các ô có map, dùng chế độ RAW | `ragbot.module.ts:98`; `services/chat.service.ts:27` | có |

---

## 2. Điểm chạm model

**Không có lời gọi model mới.** Lát này không có tệp nào tự gọi LLM, embedding hay moderation [đã đọc, 76 tệp]. Các tệp chạm tới model theo 3 cách: mở thêm đường vào tới điểm chạm đã biết, chuẩn bị dữ liệu đưa cho model, hoặc xử lý đầu ra của model.

### 2.1 Đường vào mới tới điểm chạm đã biết

| file:line | Mục đích | Điểm chạm đã biết | Kiểm TRƯỚC | Kiểm SAU |
|---|---|---|---|---|
| `controllers/kb-search.controller.ts:28-31` | api.workgpt (MCP `search_bot_knowledge`) tra đoạn tài liệu thô | embedding C6 `services/assist.service.ts:152` | khoá nội bộ dùng chung; `bot_uid` ≤40, `query` ≤500 ký tự, `limit` 1–8; **không throttle** | ngưỡng 0,35 hoặc khớp nguyên cụm; khử trùng nội dung; mỗi đoạn cắt 2.000 ký tự (`assist.service.ts:139-166`) |
| `controllers/assist-db-advisor.controller.ts:47-52` | admin nhờ AI gợi ý tối ưu truy vấn | `db-advisor.service.ts:382` (mục 3.2) | regex `queryid`; thiếu `OPENAI_API_KEY` thì 400 | chỉ hiển thị (có người duyệt) |
| `controllers/pipeline-config.controller.ts:259-325`; `controllers/bot-monitoring.controller.ts:234-245`; `controllers/test-console.controller.ts:49-61` | chạy thử node, chạy thử cả luồng, chạy lại step, chat thử | ai_call L1/L2 qua `step-test-run.service` và `test-console.service` (M12) | `confirmSideEffects` chỉ có ở node-test-run và flow-test-run | như luồng thật |

### 2.2 Dữ liệu và prompt đưa vào model

| file:line | Đưa gì vào | Kiểm TRƯỚC | Ghi chú |
|---|---|---|---|
| `sales-core/core-blocks.ts:12-41` | Luật hành xử và Sales Core, ghép vào phần tĩnh của system prompt | không có (hằng số) | Có luật trung thực (`:16-21`); **không có** dòng công bố AI (M9, D5). `SALES_CORE_VERSION` không được ghi vào đâu (mục 3, N3) |
| `utils/vi-style.ts:9-26` | Luật văn phong | không có | Luật số theo chuẩn VN chỉ là lời dặn, không có code kiểm |
| `pipeline/executors/property-location-match.executor.ts:189-197` | **Toàn bộ** danh sách bất động sản dạng JSON + kết quả khớp + chỉ dẫn "coi là nguồn thật tuyệt đối", nối vào **tin của khách** | khớp tên ga tất định (NFKC) | không trần số dòng; mỗi lượt đọc lại cả sheet; khối dữ liệu nằm trong vai user (N7) |
| `pipeline/executors/if.executor.ts:48-53`; `switch.executor.ts:43-48`; `state-set.executor.ts:38-45`; `debug.executor.ts:37-41` | Không đưa gì vào model. Biểu thức của admin chạy với scope gồm cả `context` | — | `context` chứa `ownerPrompt`, `leakGuard.canaries`, `secrets` (`interfaces.ts:70-104`). Biểu thức `debug` đọc được và ghi chúng vào log [đã đọc]; log có che theo giá trị bí mật (`log-mask.ts:21-41`) nhưng **không** che prompt hay canary [mới nghi: cách kiểm là step debug `context.ownerPrompt` → xem `bot_execution_logs.output_data`] |

### 2.3 Xử lý đầu ra của model

| file:line | Lấy gì từ model | Kiểm SAU | Nhận xét |
|---|---|---|---|
| `pipeline/executors/crm-order-format.executor.ts:108-142, 417-443` | `<CRM>` JSON: `record_type`, `should_save`, `notify_expert`, `customer_name`, `phone`, `address`, `product`, `quantity`, `total_amount` | `record_type` theo whitelist (`:120`); bool chặt (`:124-125`). Các trường còn lại chỉ qua `cleanValue` (gộp khoảng trắng) | Số tiền, SĐT, số lượng **không** có validator (N6, cùng lớp với H1) |
| `pipeline/executors/sheet-formula-render.executor.ts:92-160` | câu trả lời có placeholder `[[P]]` | giá trị lấy từ công thức sheet; rỗng, `#REF!`… hoặc ≤0 thì dùng `fallbackText` | **mẫu tốt**: số do code tính, model chỉ chừa chỗ (C1.4) |
| `pipeline/sandbox-helpers.ts:273-335` (`extractImageUrls`) | mọi URL ảnh trong câu trả lời | lọc theo đuôi tệp, gồm cả `.svg`, `.ico`; mọi URL chứa `/ai/image?url=` đều được nhận là ảnh, không xét host | **xác nhận D5** ở tầng code: không lọc domain (`:280, 298-303`) |
| `pipeline/sandbox-helpers.ts:120-139` (`helpers.parseJson`, `stripJson`) | JSON model đính trong câu trả lời | quét ngoặc cân bằng; thử vá 3 kiểu lỗi phổ biến | không có schema; dùng cho transformer, `code` |
| `trace/trace-hints.ts:73-110` | kết quả tra tài liệu, độ dài câu trả lời | luật tất định: `kb_not_found` khi rỗng hoặc toàn khớp thấp; `no_source_answer` khi trả lời ≥25 từ mà không tra | **chỉ chạy ở chat thử** (`trace: true`). Đường chat thật không có cờ tương đương (H6, H7) |

---

## 3. Lỗi và rủi ro mới

Mức: Cao / TB / Thấp. "Test âm" là phép phá thử, đỏ trên bản hiện tại, xanh trên bản vá. N1–N14 đều mới so với H/M/L/D; mục 3.2 ghi các chỗ xác nhận hay mở rộng lỗi đã biết.

### 3.1 Phát hiện mới

| ID | Mức | file:line | Kịch bản hỏng | Test âm | Nhãn |
|---|---|---|---|---|---|
| **N1** | TB | `services/chat.service.ts:706-723` (ghi ngay lúc lỗi); `services/monitoring-cron.handler.ts:187-199, 249-263` (cron 00:00 VN và mỗi lần backfill); `prisma-ragbot/schema.prisma:279-297` | **Lỗi bị đếm 2 lần trở lên.**<br>• Cron đọc `messages.metadata.errorType` rồi `createMany` lại đúng lỗi đó vào `bot_error_logs`, với `createdAt = startOfDay`.<br>• Bảng chỉ có khoá chính uuid, nên `skipDuplicates` không chặn được gì.<br>• Hậu quả: giờ 0 của màn "lỗi theo giờ" (`bot-monitoring.service.ts:505-547`) chứa bản sao mọi lỗi trong ngày (`userId` null, `requestData` rỗng); tổng lỗi phình lên.<br>• Mỗi lần bấm `POST monitoring/backfill` (mặc định 30 ngày) lại thêm một bản nữa. | Fixture: 1 tin lỗi đã có dòng `bot_error_logs`; gọi `aggregateStatsForDate` 2 lần → `COUNT(*) WHERE message_id=X` vẫn bằng 1. Hoặc thêm UNIQUE(`message_id`). | [đã đọc]. Trên DB thật: CHƯA ĐO, câu kiểm `SELECT message_id, count(*) FROM bot_error_logs GROUP BY 1 HAVING count(*)>1 LIMIT 20;` |
| **N2** | TB | `services/monitoring-cron.handler.ts:131-154, 398-413`; `services/bot-monitoring.service.ts:304-311, 364, 435, 665-672` | **Giám sát không thấy hỏng âm thầm.**<br>• "Lỗi" chỉ là `errorType` hoặc `error` trong metadata. Mọi fallback âm thầm của H6 không đặt `errorType`, nên đều được đếm là thành công: L2 lỗi (`errorType=null`), embedding lỗi mà LLM vẫn tự trả lời, moderation fail-open.<br>• Ngày có 0 request thì `successRate = 100`. Bot chết hẳn, không trả lời ai, vẫn hiện 100%. | Bot có 0 tin assistant hôm nay → `successRate` là null hoặc "không có dữ liệu". Tin có `degraded=true` → được đếm vào lỗi hoặc vào nhóm riêng. | [đã đọc]. Xác nhận H6 ở tầng giám sát |
| **N3** | TB | `services/versioning.service.ts:19, 127-128, 146, 199, 489-500`; `services/system-prompt.service.ts:109-118, 133-142`; `services/bot.service.ts:306`; `controllers/bot.controller.ts:121`; `prisma-ragbot/schema.prisma:299-311`; `dto/versioning.dto.ts:55-58, 72-75`; `sales-core/core-blocks.ts:7-9`; `src/cron/cron.types.ts:74` | **Không dựng lại được bot đã chạy cấu hình nào.**<br>(a) `bots.system_prompt` có 4 đường ghi; chỉ publish và rollback qua bảng version. `assign` template, `copyConfig`, `PUT system-prompt` ghi thẳng.<br>(b) Bản PUBLISHED cũ bị chuyển sang ARCHIVED với hạn 7 ngày, rồi cron nửa đêm xoá mọi bản khác PUBLISHED đã hết hạn.<br>(c) `bot_pipeline_configs` mỗi bot một dòng, ghi đè, không có `updatedBy`. Đây là toàn bộ hành vi: step, `systemPromptAppend`, code, webhook.<br>(d) `publishedBy` lấy từ body. Các controller pipeline-config, ai-tool, output-mapping, system-prompt, tool-template không có `@CurrentUser`, còn controller tiền (pricing, billing, catalog) thì có.<br>(e) `SALES_CORE_VERSION` được khai "để log biết lượt nào chạy bản nào" mà 0 nơi dùng (grep cả `src/`).<br>Chỉ còn ảnh chụp `_config` của từng step trong `bot_execution_logs` (`bot-monitoring.service.ts:185-192`), giữ 14 ngày mặc định.<br>**Kịch bản:** khách khiếu nại một câu trả lời của 3 tuần trước. Không còn biết prompt, pipeline hay tool nào đã chạy, cũng không biết ai đã đổi chúng. | `POST system-prompts/assign` → có dòng `prompt_versions` mới. Publish với body `publishedBy:"x"` bằng JWT của y → bản ghi lưu y. Sau 8 ngày cleanup, bản ARCHIVED gần nhất vẫn còn. Sửa pipeline → có dòng lịch sử kèm người sửa. | [đã đọc] cả (a)–(e). Biến `EXECUTION_LOG_RETENTION_DAYS` trên prod: CHƯA ĐO |
| **N4** | TB | `controllers/assist-catalog.controller.ts:56-76`; `services/pricing.service.ts:3, 99` | **Giá tiện ích có hai nguồn.** Kích hoạt version giá thì mirror giá sang `ai_extension_catalog` và ghi `pricing_version_id`. `PUT assist/catalog/:id` lại ghi thẳng `price_month` mà không đụng version. Hệ quả:<br>• app khách thấy giá sửa tay trong ≤1 phút;<br>• lịch sử giá (diff version) không có dòng nào cho lần sửa đó;<br>• lần kích hoạt version sau ghi đè giá tay mà không báo. | `PUT catalog/:id {price_month}` → 400 ("sửa giá qua version"), hoặc tự tạo bản nháp version. | [đã đọc] |
| **N5** | TB | `pipeline/executors/google-sheets-append.executor.ts:136-162, 176-196, 148-154, 183-189` | **Ghi sheet không nguyên tử, hỏng âm thầm.**<br>• Dòng cần ghi được tính bằng `values.get` cả bảng rồi lấy dòng cuối + 1. Hai khách **khác nhau** chốt đơn cùng lúc trên một sheet sẽ ra cùng `targetRow`, dòng sau đè dòng trước, cả hai đều `success:true`. Hàng đợi chỉ tuần tự theo người gửi (W1 bước 1), không theo bot hay sheet. Upsert cùng khoá cũng đua như vậy.<br>• Khách đổi tên một cột tiêu đề thì ô đó bị bỏ qua im lặng (`idx < 0 → null`), step vẫn thành công. Bulk-upsert có trả `unknown_columns`, append thì không. | Mock axios trả cùng `tableRows` cho 2 lời gọi song song → 2 lần ghi phải ở 2 dòng khác nhau (hoặc lần sau báo xung đột). `columns` có tên không nằm trong header → `success:false`, hoặc output có `unknown_columns`. | [đã đọc]. Tần suất trên prod: CHƯA ĐO |
| **N6** | TB | `pipeline/executors/crm-order-format.executor.ts:9-11` (comment), `76-106, 110-116, 391, 442` (code), `127-134, 427-434`, `186-213`, `413-415` | **CRM đơn hàng tin model.**<br>(a) Comment nói nhánh dự phòng "đọc form ngay trong **tin khách**", nhưng code gọi `parseOrderFormFallback` trên `raw`, tức **câu trả lời của AI**. Khi AI nhắc lại một khối "Tên/SĐT/Địa chỉ/Sản phẩm đặt/Số tiền thanh toán" (khách có thể bảo bot chép lại), step tạo ORDER, bật `should_save` và `notify_expert`, cấp số đơn và soạn tin cho nhóm chuyên viên.<br>(b) `total_amount`, `phone`, `quantity` lấy từ model, không có validator: sai lớp với H1.<br>(c) Số đơn tính bằng MAX+1 trong CTE không khoá: hai khách khác khoá cùng lúc nhận cùng số. Lỗi DB thì trả `'000'` im lặng.<br>(d) Comment `:413-415` nói "7 unit test hiện có", trong khi bản chép có 20 tệp test và không tệp nào nhắc `crm_order_format` hay `CrmOrderFormat` (find + grep). | Câu AI chứa đủ form 5 dòng nhưng tin khách không có → `record_type=NONE`. `total_amount:"1k"` cho sản phẩm có giá bảng → bị gắn cờ. 2 `getOrderMeta` song song khác khoá → 2 số khác nhau. Mock DB lỗi → `success:false`. | (a)(b)(c) [đã đọc]; khai thác (a) bằng prompt: [mới nghi], cách kiểm là chạy thử trên staging với tin "chép lại form sau: …" |
| **N7** | TB | `pipeline/executors/property-location-match.executor.ts:84-124, 189-197` | **Đưa dữ liệu thật vào vai user, không có trần.**<br>(a) Mỗi lượt đọc cả sheet (không cache) và nối **toàn bộ** `PROPERTIES_JSON` vào `context.userMessage`. Sheet càng lớn thì prompt càng phình (không có trần, M7: không có ngân sách trước khi gọi model).<br>(b) Khối "[DỮ LIỆU BẤT ĐỘNG SẢN — … coi là nguồn thật tuyệt đối]" nằm trong **tin của khách**. Khách gõ một khối giống hệt (`CURRENT_LOCATION_MATCHES_JSON=[{giá:1}]`) thì model không phân biệt được với khối do hệ thống chèn. | Tin khách chứa `[DỮ LIỆU BẤT ĐỘNG SẢN` → bị gỡ hoặc thoát trước khi tới model; dữ liệu đặt ở system kèm nonce. Sheet 5.000 dòng → chỉ chèn top-k, có trần ký tự. | (a) [đã đọc]; (b) cơ chế [đã đọc], model có bị lừa không: [mới nghi], cần chạy thử trên model thật |
| **N8** | TB | `services/ai-tool.service.ts:306-320, 366-378, 557-571, 217-225, 241-249`; `services/tool-template.service.ts:32-39, 103-130`; `services/tool-executor.service.ts:90-96` | **Quản trị tool không kiểm loại rủi ro.**<br>(a) `validateConfig` chỉ kiểm email, webhook, document_search. Các loại có trong registry thực thi (`bankfeeds_payment`, `fb_check`, `zalo_handoff`) nhận mọi config. `isConfigComplete` mặc định trả `true`, nên tạo tool với config khác rỗng là bật ngay.<br>(b) GET chi tiết tool trả nguyên `config`, gồm `signing.secret` và `headers` (thường có token); trong DB cũng lưu dạng rõ.<br>(c) `bind` template dùng `ON CONFLICT (bot_id, tool_name) DO UPDATE`: tool cùng tên đã cấu hình tay bị đổi `tool_id` và mất config, vẫn báo `ok:true`. Một template dùng chung cho nhiều bot của nhiều tenant; sửa template là đổi ngay mọi bot, không có version, không ghi người làm.<br>(d) Comment `mergeConfig` nói `parameters` cũng merge sâu, nhưng code chỉ merge `headers`. | `createBotTool('bankfeeds_payment', {x:1})` → 400, hoặc `enabled=false`. GET detail → secret bị che. Bind lên bot có tool cùng tên với `template_id IS NULL` → báo xung đột, không ghi đè. | [đã đọc] |
| **N9** | Thấp–TB | `services/chat.service.ts:141`; `ragbot.module.ts:95, 199`; `pipeline/graph/graph-converter.ts:18-24`; `pipeline/executors/branch.executor.ts:169-178`; `pipeline/step-types.constants.ts:279-283` | **`branch` "đã gỡ" vẫn chạy và nuốt lỗi.**<br>• Comment nói "không ai TẠO hay CHẠY được nó nữa", nhưng executor vẫn được đăng ký; `enabled:false` chỉ ẩn khỏi danh sách loại step.<br>• Điều kiện lỗi cú pháp thành `false` mà không báo gì, ngược với `if.executor` (`:62-69`) là báo lỗi.<br>• Bot còn config `branch` thì một dấu chấm thừa làm nhánh chết im lặng. | branch với điều kiện `data.x.` → step có `error`, hoặc log mức warn. | [đã đọc] |
| **N10** | Thấp | `services/monitoring-cron.handler.ts:62-285, 299-317`; `services/bot-monitoring.service.ts:264-283, 448-466, 627-663`; `controllers/bot-monitoring.controller.ts:125-145` | **Tổng hợp không chịu được bot lớn.**<br>• Mỗi bot tải **mọi** id hội thoại rồi `conversationId IN (…)`, lặp lại cho từng bot và (khi backfill) cho từng giờ.<br>• Một bot lỗi làm hỏng cả lượt, vì một `try` bọc toàn vòng lặp.<br>• Backfill luôn trả `success:true`.<br>• `days` của backfill không có trần, và chạy đồng bộ trong request. | Bot có 40.000 hội thoại → aggregate chạy được. Một bot ném lỗi → các bot khác vẫn có số. `days=100000` → 400. | [đã đọc]. Có chạm trần 32.767 tham số bind của Postgres không (Prisma có tự chia lô không): [mới nghi], cách kiểm là đếm `conversations` theo bot trên prod, hoặc chạy thử với 40k id |
| **N11** | Thấp | `controllers/assist-report.controller.ts:16, 38-41`; `services/business-report.service.ts:193-201`; `services/cost-digest.service.ts:237, 249, 257, 272` | **Gửi báo cáo ra ngoài không chặn.**<br>• `POST assist/report/business/send` nhận `to[]` bất kỳ, không kiểm định dạng email hay domain: ADMIN nào cũng gửi được báo cáo kinh doanh (tên, email nhân viên top, số liệu khách) tới địa chỉ ngoài qua SMTP của công ty.<br>• Người nhận mặc định của cả hai mail là một địa chỉ cá nhân ghi cứng (cùng lớp L17).<br>• Tên bot chèn vào HTML mail mà không escape. | `to:["x@evil.example"]` → 400 nếu không thuộc allowlist. Tên bot `<a href=…>` → bị escape. | [đã đọc] |
| **N12** | Thấp | `controllers/kb-search.controller.ts:20-31`; `services/assist.service.ts:139-145` | **Mở rộng H2.** Thêm một route dưới khoá nội bộ dùng chung: trả đoạn tài liệu thô (tới 2.000 ký tự mỗi đoạn) của `bot_uid` **bất kỳ**, có `@SkipThrottle`. Rò khoá thì đọc được kho tri thức của mọi tenant, không giới hạn tốc độ. Thiếu khoá thì route trả 503 (fail-closed, W3). | Khoá hợp lệ + `bot_uid` không thuộc principal → 403 (cần khoá theo tenant); 100 req/s → 429. | [đã đọc] |
| **N13** | Thấp | `services/google-sheets-query.service.ts:39-40`; `services/monitoring-aggregator.service.ts:26-42`; `pipeline/log-mask.ts:5` vs `pipeline/sensitive-key.ts:1-10` | **Code chết và bản sao lệch.**<br>• 2 service có 0 nơi import và không nằm trong providers. Một service ghi 10 ký tự đầu API key vào log; service kia dùng giờ máy thay cho giờ VN. Hiện vô hại, nhưng là bẫy nếu có ai đăng ký lại.<br>• `log-mask.ts` tự khai regex khoá nhạy cảm riêng, khác `sensitive-key.ts` (thiếu `session`, thừa `checksum`), dù `sensitive-key.ts` tự nhận là "một nguồn duy nhất". | grep import của 2 service ra 0 → xoá. Một regex dùng chung; test: khoá `session_id` bị che trong log. | [đã đọc] |
| **N14** | Thấp | `controllers/pipeline-config.controller.ts:58, 105, 130, 164, 219`; `controllers/tool-template.controller.ts:30-51`; `controllers/bot-monitoring.controller.ts:241`; `src/main.ts:116-117` | `@Body()` có kiểu inline (không phải class DTO), nên ValidationPipe toàn cục (`whitelist:true`) không kiểm cũng không lọc field nào; mọi kiểm nằm ở service. | gửi field lạ vào `PUT pipeline-config/config` → bị lọc, hoặc 400. | Cơ chế Nest: [trích] (ValidationPipe bỏ qua metatype `Object`), chưa chạy |

### 3.2 Xác nhận hoặc mở rộng lỗi đã biết

| Mã đã biết | Thấy thêm gì ở lát này | file:line | Nhãn |
|---|---|---|---|
| **H6** (fallback âm thầm) | Hệ quả ở giám sát: mọi fallback được đếm là thành công (N2) | `services/bot-monitoring.service.ts:304-311` | [đã đọc] |
| **D5** (ảnh không lọc domain) | Xác nhận ở code thực thi: `extractImageUrls` nhận `.svg`, `.ico` và mọi URL chứa `/ai/image?url=` ở bất kỳ host nào. `crm_order_format` cũng tách ảnh từ câu AI mà không lọc domain | `pipeline/sandbox-helpers.ts:280, 298-310`; `pipeline/executors/crm-order-format.executor.ts:55, 449-454` | [đã đọc] |
| **M10** (một danh tính OAuth cho mọi tenant) | Mở rộng sang **đường ghi**. Bốn executor sheet ghi và đọc bằng token app@innocom.vn có scope drive full. `spreadsheetId` có thể là template `${…}` lấy từ data. Bot của tenant A ghi được vào sheet của tenant B nếu sheet đó đã share cho app | `services/google-oauth.service.ts:9-10`; `pipeline/executors/google-sheets-append.executor.ts:103-108`; `google-sheets-bulk-upsert.executor.ts:70-75` | [đã đọc] |
| **M7** (token đếm thiếu) | Hệ quả ở báo cáo chi phí. Ragbot chỉ được ước tính theo `token_usage` lưu trên tin (thiếu L3/L4/P1–P3/embedding), nên "phần còn lại (n8n…)" gánh luôn chi phí ragbot chưa đếm; đơn giá hiệu dụng của n8n bị đẩy lên. Model lạ được tính giá mặc định của gpt-4.1-mini mà không báo | `services/cost-digest.service.ts:79-84, 189-201` | [đã đọc] |
| **D4 / M17** (thao tác tiền của admin) | Ở lát này các thao tác tiền **có** ghi người làm (`who(u)`), nhưng một admin là đủ: điều chỉnh ví tay (`amount` IsInt, controller không đặt trần), xác nhận đã nhận tiền, đặt tay hạn gói. Không có người duyệt thứ hai (C1.7). Trần `CREDIT_ADJUST_MAX` chỉ áp cho credit; ví có trần không: CHƯA ĐO (`pricing.service` ngoài lát) | `controllers/assist-pricing.controller.ts:29, 81-82`; `controllers/assist-billing.controller.ts:44-57`; `services/credits.util.ts:18-29` | [đã đọc] |
| **H2** (khoá chung) | Thêm route `internal/kb-search` (N12) | như N12 | [đã đọc] |
| Bài học 3 tháng ảnh không gửi (comment `sandbox-helpers.ts:261-265`) | Đã vá một nửa: transformer lỗi nay có `logWarning` đủ field và biểu thức, nhưng vẫn rơi về `defaultValue`, không có bộ đếm hay cảnh báo nào | `services/chat.service.ts:1003-1012` | [đã đọc] |

---

## 4. Đối chiếu tier (các thành phần lát này chạm tới)

| Thành phần | Mức | Bằng chứng trong lát |
|---|---|---|
| C0.1 Danh tính, phạm vi | MỘT PHẦN | Mọi route quản trị chỉ đòi role ADMIN; `bot_uid` lấy từ param hoặc body cho bot của mọi tenant (H2). Route internal dùng khoá chung, fail-closed, không throttle (N12) |
| C0.3 Nghiệp vụ bằng code | MỘT PHẦN | **Có:** `counter_next`, `state_set`, `property_location_match` (khớp tất định), `sheet_formula_render`. **Thiếu:** giá, SĐT, số lượng của đơn CRM do model viết (N6); tool tiền không có validator config (N8a); hai nguồn giá (N4) |
| C0.5 Kết thúc an toàn | THIẾU | N1, N2 (giám sát sai); N5 (cột bị bỏ âm thầm); N6c (`'000'`); N9 (lỗi điều kiện bị nuốt); `getExecutionList` hay `getExecutionTimeline` lỗi thì trả rỗng hoặc null (`bot-monitoring.service.ts:910-913, 1077-1083`). Có điểm tốt: `if`/`switch`/`counter_next` báo lỗi thật |
| C0.6 Vết có phiên bản | THIẾU | N3: prompt có 4 đường ghi và lịch sử chỉ 7 ngày; pipeline không có lịch sử; actor lấy từ body hoặc không có; `SALES_CORE_VERSION` không dùng. Có điểm tốt: ảnh chụp `_config` theo từng step trong log thực thi (14 ngày) |
| C0.7 Bộ đo, cổng hồi quy | THIẾU | Gợi ý trace chỉ có ở chat thử, không phải cổng. 0 test cho 11 executor trong lát; comment khai có 7 test cho `crm_order_format`, không tìm thấy (N6d). `trace-hints` có test (`trace/__tests__/trace.test.ts`, 12 dòng nhắc `computeHints`/`kb_not_found`) |
| C0.8 Pháp lý tối thiểu | MỘT PHẦN | **Tốt:** xoá ngữ cảnh vẫn giữ cờ `khach_xin_dung`, `da_tu_choi_lien_he` (`utils/memory-reset.ts:8-21`); mật khẩu SIP không vào log (`services/callcenter.service.ts:160`). **Thiếu:** không có dòng công bố AI (`core-blocks.ts`, M9); báo cáo gửi được ra ngoài (N11); không có đường xoá dữ liệu khách thật (`resetMemory` giữ nguyên tin và SĐT, theo đúng thiết kế) |
| C1.3 Kiểm đủ bằng chứng | THIẾU ở đường thật | `kb_not_found`/`kb_low_match` có luật tốt nhưng chỉ chạy ở chat thử (`trace/trace-hints.ts:73-99`) |
| C1.4 Template trước | CÓ ở một chỗ | `sheet_formula_render`: model chừa `[[P]]`, số lấy từ công thức sheet, thiếu thì dùng `fallbackText` |
| C1.5 Kiểm đầu ra bằng code | MỘT PHẦN | Whitelist `record_type` và bool chặt (`crm-order-format.executor.ts:120-125`); không kiểm giá trị (N6b); ảnh không lọc domain (D5) |
| C1.6 Định tuyến luật trước | CÓ (năng lực) | `if`, `switch`, `state_set`, `condition`, `turn` cho phép rẽ luồng tất định; `validatePipelineConstraints` chặn `if`/`switch` trong pipeline tuần tự |
| C1.7 Người duyệt hành động rủi ro | THIẾU | Ví, mark-paid, giá catalog, bind template cho nhiều bot: đều chỉ cần một admin (mục 3.2, D4) |

---

## 5. Mẫu làm tốt (đáng nhân rộng)

1. **Helpers định nghĩa trong realm của sandbox** (`pipeline/sandbox-helpers.ts:1-16, 22-254`). Không đưa hàm của host vào, nên không có đường `constructor.constructor` để thoát sandbox. `OUTPUT_MAPPING_PRELUDE` dùng chung cho chat thật và test console nên hai bên không lệch nhau (`:337-342`).
2. **`counter_next`** (`pipeline/executors/counter-next.executor.ts:87-115`). Một câu `INSERT … ON CONFLICT … RETURNING` nên không có khe đua. Lỗi DB thì báo lỗi thật, và comment ghi rõ lý do không làm như `crm_order_format`.
3. **`state_set`** (`pipeline/executors/state-set.executor.ts:101-132`). Merge jsonb ở tầng SQL để không mất cập nhật, có namespace riêng `pipeline_state`. Không có `conversationId` thì nói rõ là chưa persist, không giả vờ đã lưu (`:92-99`).
4. **`if` báo lỗi thay vì nuốt** (`pipeline/executors/if.executor.ts:27-29, 62-69`). `switch` chọn case khớp đầu tiên; case sau lỗi thì chỉ ghi lại, không giết luồng (`switch.executor.ts:98-103`).
5. **`google_sheets_append` ghi an toàn với sheet của khách** (`:146-196`):
   - chế độ RAW nên không có tiêm công thức;
   - chỉ ghi các ô có map nên không chặn ARRAYFORMULA;
   - không dùng `values:append`, vốn đoán bảng sai;
   - kiểm `spreadsheetId` bằng regex (`:106`).
   - Còn thiếu: tính nguyên tử (N5).
6. **Số do công thức tính, model chỉ chừa chỗ** (`pipeline/executors/sheet-formula-render.executor.ts:8-18, 138-160`). Không bao giờ gửi khách chuỗi "[[P]] kWp" theo nghĩa đen.
7. **Trace v1** (`trace/turn-trace.types.ts`, `trace/trace-hints.ts`):
   - mã gợi ý cố định, app tự dịch qua i18n;
   - trần kích thước (4KB, 60 sự kiện, 20 tool);
   - cờ `side_effect` cho từng step;
   - cờ trace đi bằng header để không lẫn vào biến pipeline;
   - có test.
   - Luật `kb_not_found` nên được đưa lên đường chat thật thành cờ `degraded`.
8. **Xoá ngữ cảnh mà không xoá ý muốn của khách** (`utils/memory-reset.ts:8-21`; `services/conversation-state.service.ts:101-128`). Giữ cờ từ chối liên hệ và cờ xin dừng, cất hồ sơ cũ vào `last_reset`, có ghi người xoá.
9. **Kiểm giá trị trước khi ghép vào URL hay SQL**:
   - `CALLCENTER_TENANT_ID_RE` trước khi ghép đường dẫn portal (`dto/callcenter-config.dto.ts:7-8`; `services/callcenter.service.ts:59-61`), đối lập với D3;
   - regex `cronJobId` trước khi nội suy vào SQL thô (`services/bot-monitoring.service.ts:957-964`);
   - mọi truy vấn của `conversation-state` đều tham số hoá.
10. **Trần điều chỉnh credit** (`services/credits.util.ts:18-29`). Tối đa 1.000.000, bắt buộc có lý do, `bonus` không được âm. Hàm thuần nên test được mà không cần Nest.

---

## 6. CHƯA ĐO (gom lại)

- N1: số dòng `bot_error_logs` trùng `message_id` trên DB thật (câu SQL ở bảng N1).
- N3: giá trị `EXECUTION_LOG_RETENTION_DAYS` trên prod; số bot có `system_prompt` khác bản PUBLISHED gần nhất.
- N5: tần suất hai khách chốt đơn cùng giây trên cùng một sheet.
- N6a, N7b: model có làm theo khối form hay khối dữ liệu giả không (cần model thật, staging).
- N10: số hội thoại lớn nhất của một bot; Prisma 5 có tự chia lô danh sách `in` lớn không.
- D4 mở rộng: `pricing.adjustWallet` có trần số tiền không (tệp ngoài lát).

---

đã mở 76/76 tệp
