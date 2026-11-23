# W4 — Các module chưa ai đọc · workgpt_master_ragbot (23/11/2026)

**Phạm vi.** Bản chép `admin_workgpt_dev/workgpt_master_ragbot` (không có git, không có `node_modules`, không có `.env`). Lát: `modules/payment/`, `modules/message/`, `common/`, `modules/bot-death-noti/`, `modules/dashboard/`, `modules/feature-popup/`, `modules/health/`, `modules/ragbot/constants/`. Lượt trước (W1–W3, PHAN-TICH mục 0, 3, 5) chưa trích tệp nào trong các thư mục này; các dữ kiện của lượt trước được coi là đã biết và chỉ trỏ tới bằng mã (H1, H2, M9, M17…).

**Quy ước đường dẫn.**
- Đường dẫn code tính từ `src/`. `prisma/schema.prisma`, `package.json`, `package-lock.json`, `tsconfig.json`, `ecosystem.config.js`, `docs/` tính từ gốc repo.
- Tên tệp đứng một mình thì hiểu như sau:
  - tệp của chính module đang nói tới trong mục đó;
  - `webhook.service.ts` = `modules/webhook/webhook.service.ts`;
  - `master-access.catalog.ts`, `master-permission.ts` nằm ở `modules/auth/access/`;
  - `bankfeeds.service.ts`, `portal-payment.service.ts`, `tool-executor.service.ts`, `bot.service.ts`, `chat.service.ts`, `test-console.service.ts`, `workgpt-internal-url.ts` nằm ở `modules/ragbot/services/`; tiền tố `ragbot/services/…` cũng chỉ thư mục này;
  - `controllers/bankfeeds.controller.ts` = `modules/ragbot/controllers/bankfeeds.controller.ts`.

**Nhãn.**
- **[đã đọc]**: đã mở đúng các dòng code đó trong lượt này.
- **[mới nghi]**: chưa đủ bằng chứng trong code; luôn kèm cách kiểm.
- **[trích]**: dẫn từ mã nguồn thư viện có trên máy, không phải đúng phiên bản trong lock; ghi rõ phiên bản.
- **CHƯA ĐO**: cần chạy app, DB thật hoặc portal; gom ở mục 7.

**Chỉ đọc.** Mọi lệnh là `cat`, `sed -n`, `grep`, `find`, `stat`, `sha256sum`. Không chạy app, test hay trình thông dịch. Lệnh ghi duy nhất là tạo tệp này. Vân tay 54 tệp của lát lúc 11:48:24 (`find <8 thư mục> -type f | sort | xargs sha256sum | sha256sum`): `fd1bd02f…1bb3fa`; đo lại sau khi viết tệp này cho cùng giá trị. `find <repo> -type f -mmin -60` ra 0 tệp. Ba tệp `db-query*` và `sql/2026-11-20_db_query_readonly_role.sql` có mtime 10:12, trước lượt này; W3 đã ghi nhận chúng.

## Độ phủ đọc

| Thư mục | Tệp đã mở / tổng | Ghi chú |
|---|---|---|
| `modules/payment/` | 10/10 | đọc trọn |
| `modules/message/` | 9/9 | đọc trọn |
| `common/` | 12/12 | đọc trọn |
| `modules/bot-death-noti/` | 8/8 | đọc trọn |
| `modules/dashboard/` | 6/6 | đọc trọn |
| `modules/feature-popup/` | 5/5 | đọc trọn |
| `modules/health/` | 2/2 | đọc trọn |
| `modules/ragbot/constants/` | 2/2 | đọc trọn |
| **Tổng lát** | **54/54** | |

Tệp ngoài lát mở để đối chiếu (đọc từng đoạn): `modules/webhook/webhook.service.ts` (40-75, 500-830, 1544-1574, grep URL), `modules/auth/access/master-access.catalog.ts` (55-150, 240-300, 395-460), `modules/auth/access/master-permission.ts` (grep), `main.ts` (1-160), `app.module.ts`, `prisma/prisma.module.ts`, `prisma/schema.prisma` (10-40, 276-300, 413-490, 734-760, 1427-1470), `modules/ragbot/services/bankfeeds.service.ts` (60-72 + grep), `modules/ragbot/services/portal-payment.service.ts` (grep), `modules/ragbot/services/tool-executor.service.ts` (600-720), `modules/ragbot/services/bot.service.ts` (405-425, 555-595), `modules/ragbot/services/workgpt-internal-url.ts`, `modules/tenants/tenants.repository.ts` (95-125), `utils/bot-uid.ts`, `package.json`, `package-lock.json` (grep axios), `tsconfig.json`, `ecosystem.config.js` (grep).

---

## 0. Kết luận ngắn

1. **`modules/payment` không phải cổng thanh toán.** Nó là màn quản trị **bảng giá gói** (`zalo_workgpt_manager_payment`): tạo, sửa, xoá đều chuyển tiếp sang portal bằng một bearer chung; còn lịch sử mua và thống kê thì đọc thẳng DB chính. Module không có webhook, callback, chữ ký hay đơn hàng, và không ghi DB. Tiền thật chỉ chạy qua hai đường đã biết là bankfeeds và portal-payment.
2. **Bảng giá này chính là thứ bankfeeds bảo là "đang trống nên không exact-match được"** (`modules/ragbot/services/bankfeeds.service.ts:65-66`, comment ngày 17/7). Bảng nằm cùng DB chính mà `BankfeedsService` đã có kết nối (`mainPrisma`, `:61`), lại có đủ cột `channel_type`, `payment_type`, `period`, `duration`, `price`, `min_days`, `max_days`. Như vậy H1 sửa được bằng cách tra bảng này thay cho giá do LLM điền. Bảng hiện đã có dữ liệu hay chưa: CHƯA ĐO.
3. **Thống kê doanh thu sai mà không báo lỗi.** Code cộng **giá niêm yết hiện tại** cho **mọi** dòng lịch sử, kể cả `pending` và `failed`, và bỏ qua hai cột `amount`, `days` đang có sẵn (`modules/payment/payment.repository.ts:250-263`; `prisma/schema.prisma:438, 442-443`).
4. **[mới nghi] Có thể tiêm đường dẫn qua `:id` của bot-death-noti.** `:id` là chuỗi không kiểm, được ghép thẳng vào URL portal có gắn bearer quản trị chung. Ai có quyền màn "Cảnh báo bot chết" có thể gọi endpoint khác của portal, ví dụ `DELETE manager/payment/<id>`, vốn đòi quyền `plans.edit`.
5. **Thao tác tiền và cấu hình của admin không lưu vết người làm**, cũng không có người duyệt thứ hai: đổi giá, xoá gói, bật banner, cấu hình cảnh báo. Lát này có **0 test cho 54 tệp**. Prompt nền mặc định cho mọi bot mới dặn "nhắn như người tư vấn thật" và không có dòng công bố AI.

---

## 1. Từng module

### 1.1 `modules/payment/` — bảng giá gói và lịch sử mua (10 tệp)

**Làm gì** [đã đọc]
- CRUD bảng giá gói (`zalo_workgpt_manager_payment`). Ghi không đi vào DB mà gọi portal:
  - `POST manager/setup/payment`, `PUT manager/payment/:id`, `DELETE manager/payment/:id` (`modules/webhook/webhook.service.ts:723-825`);
  - header `Authorization: Bearer EXTERNAL_API_BEARER_TOKEN`; thiếu token thì ném 400 (`webhook.service.ts:52-61`).
- Kiểm luật gói trước khi gọi portal (`payment.service.ts:92-149`):
  - `channel_type` thuộc 7 kênh, `payment_type` thuộc 5 loại (`dto/upsert-payment.dto.ts:16-27`);
  - `trial_bot` có giá đúng 0 và chu kỳ `daily`; loại khác có giá > 0 và chu kỳ `monthly`/`yearly`; riêng `buy_bot` được thêm `daily` với `min_days ≤ max_days ≤ 3650` (`upsert-payment.dto.ts:26-44, 129-142`);
  - `duration > 0`, trừ `topup_campaign`; `buy_campaign` cần `max_template > 0`; campaign cần `max_messages > 0`.
- Khi sửa, luật được kiểm trên **bản đã ghép** với bản ghi hiện tại (`payment.service.ts:57-79`).
- Khi tạo, code chặn gói trùng `name` + `channel_type` trước, vì portal **ghi đè** gói trùng (`payment.service.ts:36-47`; `payment.repository.ts:144-152`).
- Nếu portal trả lỗi, message của portal được ném lại kèm status (`payment.service.ts:154-167`).
- Đọc: danh sách gói kèm `total_purchases` (`payment.repository.ts:30-106`), lịch sử mua kèm tên và email khách (`:168-230`), thống kê (`:235-271`).
- `min_days`, `max_days` được đọc bằng SQL thô. Nếu cột chưa có thì nuốt lỗi và trả Map rỗng (`:112-130`).

**Được gọi từ đâu** [đã đọc]
- Chỉ có `PaymentController` (`payment.controller.ts:22-24`), gắn `JwtAuthGuard`, `RolesGuard` và `@Roles('ADMIN')`.
  - Route: `GET /payments` (`:33`), `GET /payments/history` (`:48`), `GET /payments/statistics` (`:63`), `POST /payments` (`:78`), `PUT /payments/:id` có `ParseIntPipe` (`:91`), `DELETE /payments/:id` có `ParseIntPipe` (`:104`).
  - Quyền: route `payments` ứng với màn `plans`; GET cần `plans.view`, ghi cần `plans.edit` (`modules/auth/access/master-access.catalog.ts:81, 287`).
- `PaymentService.getPaymentHistoryByCustomerId` và `getCustomerIdsWithPayment` (`payment.service.ts:283-296`) **không được ai gọi**. Grep toàn `src` chỉ ra chính module này, nên đây là code chết (nhắc, không xoá).
- `PaymentModule` được nạp ở `app.module.ts:51`. `WebhookService` đến từ module `@Global` (`modules/webhook/webhook.module.ts:9`).

**Dữ liệu**
- Đọc: `zalo_workgpt_manager_payment`, `zalo_workgpt_manager_payment_history`, `zalo_workgpt_customer` (`user_name`, `mail`).
- Ghi: không ghi DB; ghi qua portal.
- Lịch sử mua do api.workgpt ghi; repo này không có chỗ nào ghi bảng đó (grep `manager_payment` ra `payment.repository.ts`, `database/models.ts`, `tenants.repository.ts:102`, đều chỉ đọc).

### 1.2 `modules/message/` — xem tin nhắn và mức dùng token, storage (9 tệp)

**Làm gì** [đã đọc]
- `GET /messages`: phân trang, lọc theo `content ILIKE` (`message.repository.ts:301-309`), sắp theo `time desc`, trả **nguyên dòng** `zalo_workgpt_messages`, gồm cả `metadata` và tin đã `deleted`/`undo`.
- `GET /messages/:id` (`message.controller.ts:106`).
- `GET /messages/stats`: đếm tin tháng này và hôm nay theo **giờ của máy chủ** (`message.repository.ts:66-97`).
- `GET /messages/chat`: hội thoại giữa `user_id` và `bot_id` trong `row_bot_id` (`:102-141`).
- `GET /messages/usage/customers`: danh sách customer kèm tổng `total_tokens_used` và `storage_used_bytes` gom theo `bot_slot_config.customerId` (`:216-281`).
  - Có `sort` thì nạp **toàn bộ** customer khớp, rồi mới sắp xếp và cắt trang (`:235-242`).
- `GET /messages/usage/by-customer/:customerId`: liệt kê slot của customer (`:151-197`). Tham số đi qua `parseInt` mà không kiểm (`message.controller.ts:97`).

**Được gọi từ đâu**
- Chỉ có `MessageController` (`message.controller.ts:19-21`), gắn JWT + ADMIN.
- Quyền:
  - `messages` ứng với màn `messages`, chỉ có mức `view`;
  - `messages/usage/*` ứng với `token_usage.view` (`master-access.catalog.ts:80, 131, 283-284`);
  - màn chỉ có `view` mà gặp route ghi thì bị coi là chưa ánh xạ, nên chỉ owner được vào (`:417-419`).
- `MessageService` và `MessageRepository` có export nhưng không module nào khác dùng (grep).

**Dữ liệu.** Chỉ đọc: `zalo_workgpt_messages`, `zalo_workgpt_customer` (tên, SĐT, mail), `zalo_workgpt_bot_slot_config`, `zalo_workgpt_bot`.

### 1.3 `common/` — hạ tầng HTTP dùng chung (12 tệp)

[đã đọc]
- **Được dùng:** chỉ `AllExceptionsFilter`, gắn toàn cục ở `main.ts:16, 124`.
  - `HttpException` giữ status và `message`.
  - Lỗi body-parser `entity.too.large` thành 413, `entity.parse.failed` thành 400 (`common/filters/http-exception.filter.ts:95-113`).
  - Mọi lỗi khác thành 500 với câu cố định `'Internal server error'`, không lộ chi tiết (`:70-72`).
  - Log `method url status message`; lỗi 5xx log thêm stack (`:83-90`).
- **Không ai import (code chết):**
  - `HttpExceptionFilter` (`filters/http-exception.filter.ts:11-39`);
  - `TransformInterceptor`, `LoggingInterceptor` (`interceptors/transform.interceptor.ts`); `LoggingInterceptor` dùng `logger.log`, mà app chỉ bật `['error','warn']` (`main.ts:29`);
  - `ZodValidationPipe` (`pipes/zod-validation.pipe.ts`), `ApiPaginatedResponse` (`decorators/api-pagination.decorator.ts`);
  - `PaginatedResult` có `meta.hasNextPage` (`interfaces/pagination.interface.ts`): repo có **5** định nghĩa `PaginatedResult` khác nhau (`common/interfaces`, `types/index.ts:56`, `modules/payment/interfaces:87`, `modules/tenants/interfaces:16`, `modules/ragbot/utils/pagination.util.ts:14`);
  - `guards/index.ts` re-export `JwtAuthGuard`, `RolesGuard`.
  - Lệnh kiểm: `grep -rn "common'" src | grep -v @nestjs/common` chỉ ra `main.ts:16`.
- Các route `ragbot/*` dùng filter riêng `ragbot-exception.filter.ts`, và filter này lộ lỗi nội bộ (L3 đã biết). Filter toàn cục ở đây là bản làm đúng.

### 1.4 `modules/bot-death-noti/` — cấu hình cảnh báo khi bot "chết" (8 tệp)

**Làm gì** [đã đọc]
- Là proxy CRUD tới portal `master/bot-death-noti[/:id]` (`webhook.service.ts:507-700`). Một cấu hình gồm:
  - bot được theo dõi (`bot_id`, một hoặc mảng);
  - bot gửi cảnh báo (`sender_bot_id`);
  - đích nhận (`target_type` là `group`/`user`, `target_id`);
  - `active`, `cron`, `note` (`dto/create-death-noti-config.dto.ts`).
- Việc gửi cảnh báo thật (cron) nằm ở portal; repo này chỉ cấu hình.
- `GET` có `tenantId` thì lọc kết quả portal, chỉ giữ bot thuộc tenant theo điều kiện `share_rule='admin' AND is_connect=true` (`bot-death-noti.service.ts:32-62`, điều kiện ở `:49`). Đây là post-filter, chỉ trên trang portal đã trả về.
- Làm giàu tên và avatar cho bot, group, user (`:113-172`); chọn dòng bot đang sống khi `uid` trùng (`utils/bot-uid.ts:12-24`; `status_cookie=true` nghĩa là cookie hết hạn, theo `ragbot/services/business-report.service.ts:123`).

**Được gọi từ đâu.** `BotDeathNotiController` (`bot-death-noti.controller.ts:23-25`, JWT + ADMIN) với các route `GET /`, `POST /`, `GET /:id` (`:71`), `PATCH /:id` (`:88`), `DELETE /:id` (`:109`). Quyền: `death_noti.view` / `death_noti.edit` (`master-access.catalog.ts:117, 294`).

**Dữ liệu.**
- Đọc DB chính: `zalo_workgpt_account_and_bot`, `zalo_workgpt_bot`, `zalo_workgpt_group`, `zalo_workgpt_user_chat`.
- Ghi: chỉ qua portal.

### 1.5 `modules/dashboard/` — số liệu tổng quan (6 tệp)

[đã đọc]
- `GET /dashboard/statistics` trả bốn số (`dashboard.repository.ts:23-128`):
  - tenant: customer có `deleted` khác `true`;
  - bot: số slot có `botId`;
  - tổng `total_tokens_used`;
  - số slot có `start_date` hôm nay **theo UTC**.
  - Mỗi số **nuốt lỗi và trả 0** (`:54-57, 75-78, 98-101, 124-127`).
- `GET /dashboard/bots/monthly?year=` đếm bot theo tháng của `slot.start_date`, **theo giờ máy** (`:133-168`).
- `GET /dashboard/bots/details?month=&year=` dựng bảng pivot tenant × kênh. Tenant của bot lấy từ `bot.accounts[0]?.customer` (`:215`): không lọc `share_rule`, không `orderBy`.
- Được gọi từ: `DashboardController` (`dashboard.controller.ts:20-22`) với quyền `screen:dashboard` (`master-access.catalog.ts:258`). Lưu ý luật `dashboard/bots` GET cần `['dashboard.view','bots.view']` (`:259`).
- Dữ liệu: chỉ đọc `zalo_workgpt_customer`, `zalo_workgpt_bot_slot_config`, `zalo_workgpt_bot`, `zalo_workgpt_account_and_bot`.

### 1.6 `modules/feature-popup/` — banner tính năng mới (5 tệp)

[đã đọc]
- Đọc thẳng DB các bảng `zalo_workgpt_feature_popup`, `_click`, `_ignore` (`feature-popup.service.ts:13-119`).
  - `detail` trả tên, mail và SĐT của từng customer đã bấm banner (`:89-117`).
- Bật hoặc tắt chỉ qua portal: `PUT /master/features/:id/status` (`:121-140`; `webhook.service.ts:1544-1574`). Comment ghi "Portal là nơi duy nhất ghi `status`".
- Trạng thái hiển thị tính theo **giờ VN** (`feature-popup.util.ts:4-24`), cách duy nhất trong lát xử lý đúng múi giờ.
- Được gọi từ: `FeaturePopupController` (`feature-popup.controller.ts:11-13`), quyền `feature_popup.view` / `.edit` (`master-access.catalog.ts:143-145, 295`). `:id` có `ParseIntPipe` (`:30, :36`).

### 1.7 `modules/health/` (2 tệp)

[đã đọc]
- `GET /health` trả `{status, uptime}`. `GET /health/ready` chạy `SELECT 1` trên DB chính, lỗi thì trả 503 (`health.controller.ts:11-25`).
- Không guard, `@SkipThrottle()` (`:5`), nên vượt `ThrottlerGuard` toàn cục (`app.module.ts:63-68`).
- Được gọi từ kiểm tra tunnel Cloudflare (`docs/CLOUDFLARE_TUNNEL_REPORT.md:14`). Không thấy cron hay pm2 nào gọi.

### 1.8 `modules/ragbot/constants/` (2 tệp)

[đã đọc]
- `output-mapping.constants.ts:5-15`: `buildDefaultOutput(response)` trả `{output: response}`. Gọi ở `ragbot/services/chat.service.ts:329` (câu trả lời lịch sự khi moderation chặn), `:905` (đầu ra thường) và `test-console.service.ts:531`.
- `default-bot-config.ts`: cấu hình gắn cho bot khi provision từ workgpt sang ragbot (`ragbot/services/bot.service.ts:420, 569, 578, 589`):
  - `DEFAULT_BASE_TEMPLATE` (`:12-48`): system prompt nền, chỉ đặt khi **tạo mới** bot ragbot (`bot.service.ts:420`);
  - `UPDATE_INFO_TOOL_CONFIG` (`:51-63`): tool webhook `PUT https://api.workgpt.ai/ai/user/update-updateUserMultiFields`; `phone` và `email` do LLM điền (`:56-57`); `userId`, `botId` lấy từ ngữ cảnh; `responseToAi:false` (`:61`);
  - `DEFAULT_PIPELINE_CONFIG` (`:66-71`): `debounce` 5 giây rồi `ai_call`;
  - `IMAGE_OUTPUT_TRANSFORMER` (`:74-75`): regex lấy mọi URL ảnh `http(s)` trong câu trả lời của LLM, đưa vào trường `image` để api.workgpt gửi kèm ảnh.

---

## 2. Luồng tiền của `modules/payment`, so với portal-payment và bankfeeds

### 2.1 Bảng so sánh

| Tiêu chí | `modules/payment` (lát này) | portal-payment (W3, đã biết) | bankfeeds bán bot (H1, đã biết) |
|---|---|---|---|
| Vai trò | CRUD **bảng giá** + xem lịch sử, thống kê. Không tạo đơn, không thu tiền | Tạo QR Bankfeeds cho một dòng history do api.workgpt tạo | LLM gọi tool tạo đơn và QR, callback thì provision |
| Cổng thanh toán | không có | Bankfeeds | Bankfeeds |
| Webhook hoặc callback vào | **không có** | callback Bankfeeds, HMAC theo đơn | callback Bankfeeds, HMAC theo đơn (`controllers/bankfeeds.controller.ts:52-55`) |
| Gọi ra | portal `manager/setup/payment`, `manager/payment/:id` bằng `EXTERNAL_API_BEARER_TOKEN` (`webhook.service.ts:723-825`) | api `/manager/payment-success` | portal `/customer/create`, `/updateBotQuantity` |
| Số tiền lấy từ đâu | admin nhập giá gói (server); kiểm luật ở `payment.service.ts:92-149` | api.workgpt (server); lệch tiền thì 409 (`portal-payment.service.ts:84-85`) | **LLM điền**, chỉ kiểm dải 500k–200tr (`bankfeeds.service.ts:97-109`). Comment `:65-66` nói bảng giá đang trống, mà bảng giá đó chính là bảng của lát này |
| Idempotency | tạo: check-then-act theo `name` + `channel_type`, không khoá (`payment.service.ts:41-47`); sửa, xoá theo `id` thì tự nhiên idempotent | theo `history_id`, có unique index (`portal-payment.service.ts:76-121`) | `markPaidIdempotent` + claim `provisioned` |
| Trạng thái đơn | chỉ đọc `history.status` (chuỗi `pending`/`success`/…, `prisma/schema.prisma:438`); bộ lọc chỉ hiểu `true`→`success`, `false`→`pending` (`payment.repository.ts:368-372`; `dto/get-payment-history.dto.ts:35-43`) | `provisioned` claim, nhả claim khi lỗi | `paid` → provision |
| Ai được gọi | JWT ADMIN + `plans.view`/`plans.edit` (SSO), hoặc phiên mật khẩu (toàn quyền trừ màn Phân quyền) | `StrictInternalKeyGuard` (khoá chung) | khách chat (LLM) + Bankfeeds |
| Transaction | không có ghi DB nào nên không cần; nhưng hai request tạo cùng lúc thì portal ghi đè gói | INSERT có unique, claim bằng UPDATE có điều kiện | INSERT lỗi vẫn trả QR (M1) |
| Vết người làm | **không có** (mục 5, R3) | Telegram mỗi đơn | Telegram mỗi đơn |

### 2.2 Luồng

```mermaid
flowchart LR
  ADM["Nhân viên master<br/>JWT ADMIN + plans.edit"] -->|"POST/PUT/DELETE /payments"| PS["PaymentService<br/>validatePackageRules :92-149<br/>kiểm trùng :41-47"]
  PS -->|"Bearer EXTERNAL_API_BEARER_TOKEN<br/>webhook.service.ts:723-825"| PORTAL["Portal api.workgpt<br/>ghi zalo_workgpt_manager_payment"]
  PORTAL --> TBL[("zalo_workgpt_manager_payment<br/>price, period, duration, min/max_days")]
  TBL -->|"api tính giá khi tạo QR"| PP["portal-payment: tiền từ api"]
  TBL -.->|"KHÔNG được tra<br/>bankfeeds.service.ts:65-66"| BF["bankfeeds_payment: tiền từ LLM"]
  HIST[("zalo_workgpt_manager_payment_history<br/>status, amount, days")] -->|"GET /payments/history, /statistics<br/>dùng price hiện tại, bỏ amount"| ADM
```

### 2.3 Hệ quả cho H1 [đã đọc + mới nghi]

- **[đã đọc]** Đơn bán bot tạo từ chat có thể kiểm bằng code với bảng `zalo_workgpt_manager_payment`. `BankfeedsService` đã có sẵn `mainPrisma` (`bankfeeds.service.ts:61`); bảng có `channel_type` khớp với `packageChannel`, `payment_type='buy_bot'`, `period`, `duration`, `price`; gói ngày tính theo `price × days`, kiểm trong `[min_days, max_days]` (`dto/upsert-payment.dto.ts:35-44`).
- **[mới nghi]** "Bảng plans" trong comment bankfeeds chính là bảng này: không có model hay SQL nào tên `plans` (grep `prisma/`, `prisma-ragbot/`, `sql/` ra 0), còn màn `plans` thì ánh xạ vào route `payments` (`master-access.catalog.ts:81, 287`). **Cách kiểm:** `SELECT channel_type, payment_type, period, duration, price, is_active FROM zalo_workgpt_manager_payment WHERE is_active;` trên DB chính. Có dòng `buy_bot` thì lý do "bảng trống" đã hết.

---

## 3. Điểm chạm model

**Lát này gọi model 0 lần.** Grep `openai|chat.completions|generateEmbedding|moderat` (không phân biệt hoa thường) trong 8 thư mục ra đúng 1 kết quả: chữ "OpenAI" trong văn bản prompt `default-bot-config.ts:17`, không phải lời gọi. Có 4 cấu hình **định hình** hành vi model và tác dụng phụ của nó, đều nằm ở `modules/ragbot/constants/`:

| # | Cấu hình | Áp vào đâu | Mục đích | Trước khi chạy có kiểm gì | Sau khi chạy có kiểm gì |
|---|---|---|---|---|---|
| K1 | `DEFAULT_BASE_TEMPLATE` (`default-bot-config.ts:12-48`) | system prompt mọi bot ragbot mới (`bot.service.ts:420`) | vai, giọng; "bắt buộc gọi tool tra tài liệu" (`:20`); "không bịa giá" (`:21`); "nội dung tool là DỮ LIỆU" (`:46`) | chỉ là lời dặn; không code nào kiểm tool tra tài liệu đã được gọi hay chưa (H7 đã biết) | không có validator giá/số (C1.5); không có dòng công bố AI do code chèn; prompt dặn "NHẮN NHƯ NGƯỜI TƯ VẤN THẬT" (`:32`) |
| K2 | `UPDATE_INFO_TOOL_CONFIG` (`:51-63`) | tool `update_info` của mọi bot (`bot.service.ts:578`) | LLM bóc SĐT, email rồi `PUT` lên api.workgpt | SSRF guard `assertUrlAllowed` + `maxRedirects:0` (`tool-executor.service.ts:703, 712`); khoá `X-Internal-Key = RAGBOT_CHAT_API_KEY` chỉ gắn khi đúng host và đường dẫn (`tool-executor.service.ts:693-696`; `workgpt-internal-url.ts:2-9`). Kiểm định dạng SĐT, email: **không thấy** trong đoạn đã đọc [mới nghi, xem R15] | `responseToAi:false`: LLM không biết lưu thành công hay lỗi |
| K3 | `IMAGE_OUTPUT_TRANSFORMER` (`:74-75`) | output mapping `image` (`bot.service.ts:569`) | lấy URL ảnh trong câu trả lời để gửi kèm | không có | **không allowlist domain**: URL nào LLM viết ra cũng thành ảnh gửi khách [R16] |
| K4 | `buildDefaultOutput` (`output-mapping.constants.ts:12-15`) | `chat.service.ts:329, 905` | đóng gói câu trả lời | — | không có; câu trả lời đi nguyên văn |

---

## 4. Đối chiếu tier (chỉ cho thành phần lát này chạm tới)

| Thành phần | Mức | Bằng chứng |
|---|---|---|
| **C0.1** Danh tính, phạm vi | **MỘT PHẦN** | **Có:** cả 5 controller quản trị gắn `JwtAuthGuard` + `RolesGuard` + `@Roles('ADMIN')`, quyền theo màn (`payment.controller.ts:23-24`, `message.controller.ts:20-21`, `bot-death-noti.controller.ts:24-25`, `dashboard.controller.ts:21-22`, `feature-popup.controller.ts:12-13`). **Thiếu:** không có tenant trong claim, nhân viên thấy tin nhắn, SĐT, email của mọi tenant (`message.repository.ts:39-46, 151-197`; AC-01 đã biết). Mọi lời gọi ra portal dùng **một** bearer chung (`webhook.service.ts:52-61`). [mới nghi] `:id` của death-noti đi vòng qua ranh giới quyền theo màn (R2). `health` công khai là có chủ ý |
| **C0.3** Code nghiệp vụ + validator | **MỘT PHẦN** | **Tốt:** luật gói được kiểm bằng code trên bản đã ghép (`payment.service.ts:57-79, 92-149`). **Thiếu ở phía dùng:** bảng giá không được dùng để kiểm đơn bán bot (`bankfeeds.service.ts:65-66`; mục 2.3). Prompt nền giao việc "không bịa giá" cho model (K1) |
| **C0.4** Lọc theo tenant | **MỘT PHẦN** | Death-noti lọc tenant bằng `share_rule='admin' AND is_connect` nhưng là post-filter trên trang portal (`bot-death-noti.service.ts:32-62`). Dashboard gán tenant bằng `accounts[0]` (`dashboard.repository.ts:215`). Trong repo có ít nhất 3 định nghĩa "bot thuộc tenant" (R8). Lát không có truy hồi |
| **C0.5** Kết thúc an toàn | **MỘT PHẦN** | **Có:** `AllExceptionsFilter` trả 500 bằng câu cố định, lỗi parser thành 4xx (`common/filters/http-exception.filter.ts:52-72`); `/health/ready` trả 503 khi DB down (`health.controller.ts:17-25`). **Thiếu:** dashboard nuốt lỗi và trả 0 (`dashboard.repository.ts:54-127`); doanh thu sai không cờ (R1); `ready` không kiểm DB ragbot, gateway LLM, embedding, Bankfeeds (R12); `findDayLimitsByIds` nuốt mọi lỗi (`payment.repository.ts:125-128`) |
| **C0.6** Vết có phiên bản | **THIẾU** | Đổi giá, xoá gói, bật banner, sửa cảnh báo: không ghi người làm, giá cũ hay giá mới (`payment.service.ts:38-87`; `feature-popup.service.ts:122-140`; `bot-death-noti.service.ts:174-184`). Grep `ssoEmail` ngoài `modules/auth` ra 0. Thống kê tiền không đọc sổ `amount` (R1) |
| **C0.7** Bộ đo, test | **THIẾU** | 20 tệp test trong `src`; 0 tệp import một trong 8 thư mục của lát (`find src -name '*.test.ts' -o -name '*.spec.ts' \| xargs grep -l …` ra 0). `validatePackageRules`, `resolveDisplayState`, `filterByTenant`, `getPaymentStatistics` đều chưa có test |
| **C0.8** Pháp lý tối thiểu | **THIẾU** | Prompt nền: "Xưng em", "NHẮN NHƯ NGƯỜI TƯ VẤN THẬT", không có dòng công bố AI (`default-bot-config.ts:13, 32`; bổ sung cho M9). PII vào log qua URL có query (R14) |
| **C1.5** Kiểm đầu ra bằng code | **THIẾU** | K3, K4: URL ảnh và câu trả lời của LLM đi thẳng ra khách |
| **C1.6** Định tuyến luật trước | **THIẾU** | Pipeline mặc định chỉ có `debounce` → `ai_call` (`default-bot-config.ts:66-71`); không có nhánh luật hay nghiệp vụ |
| **C1.7** Người duyệt hành động rủi ro cao | **THIẾU** (ở master) | Đổi giá gói là hành động tiền nhưng chỉ cần một người có `plans.edit`. Bảng banner có cột `approved_by` (`prisma/schema.prisma:1437`) nhưng master bật banner mà không ghi người duyệt |
| C0.2, C1.1–C1.4, C1.8, C2.x | không áp dụng | lát không chạm kho tri thức hay truy hồi |

---

## 5. Lỗi và rủi ro

### 5.1 Đã đọc

| # | Mức | file:line | Kịch bản hỏng | Cách phá thử (test âm) |
|---|---|---|---|---|
| R1 | **Trung bình** | `modules/payment/payment.repository.ts:246-263, 214-225, 295-304`; `prisma/schema.prisma:438, 442-443` | `total_revenue` = tổng `payment.price` **hiện tại** của mọi dòng history:<br>• tính cả `pending`/`failed`;<br>• gói ngày thực thu `price × days` nhưng chỉ cộng giá một ngày;<br>• đổi giá gói hôm nay thì doanh thu quá khứ đổi theo;<br>• `total_transactions` đếm cả đơn chưa trả.<br>API lịch sử cũng trả `payment_price` (giá hiện tại) thay cho `amount`. Báo cáo tiền sai mà không lỗi nào bắn. Cùng lớp lỗi: `tenants.repository.ts:100-112` đếm "khách có thanh toán" gồm cả `pending` | fixture 3 dòng history: `success amount=300000 days=10` của gói ngày `price=30000`, một dòng `pending`, một dòng `failed` → `total_revenue === 300000` và số giao dịch thành công là 1; đổi `price` gói xong → doanh thu không đổi |
| R3 | **Trung bình** | `payment.controller.ts:78-111`; `payment.service.ts:38-87`; `webhook.service.ts:52-61` | Ai có `plans.edit` (hoặc phiên mật khẩu bất kỳ) đổi được giá, xoá được gói mà không để lại dấu: controller không nhận principal, service không log, portal chỉ thấy bearer chung. Đổi giá là đổi số tiền mọi khách trả qua portal-payment. Không có người duyệt thứ hai. Cùng lớp với M17 | `PUT /payments/1 {price}` → có dòng audit `{ssoEmail, id, price_cũ, price_mới, time}`; test tĩnh: mọi route ghi trong `payments`, `feature-popup`, `bot-death-noti` đều đi qua hàm ghi audit |
| R4 | Thấp | `payment.service.ts:36-50`; `payment.repository.ts:144-152`; `dto/upsert-payment.dto.ts:53-57` | Kiểm trùng là check-then-act; portal **ghi đè** gói trùng (comment `:36`). Hai request `POST /payments` cùng `name` + `channel_type` chạy song song → cả hai qua kiểm → gói sau đè giá gói trước, không báo. `name` không trim, so chính xác còn `channel_type` không phân biệt hoa thường; portal so khớp `name` thế nào: CHƯA ĐO | `Promise.all` hai lần create cùng tên → đúng 1 thành công, 1 trả 400/409; create `"Gói X "` khi đã có `"Gói X"` → 400 |
| R5 | Thấp | `payment.repository.ts:364-366` và `389-395` | Có `search` thì `where.cid` bị ghi đè: `GET /payments/history?customer_id=5&search=a` trả lịch sử của **mọi** khách có tên hay mail chứa "a", không phải khách 5 | gọi với cả hai tham số → mọi dòng có `cid=5` |
| R6 | Thấp | `dto/get-payment-history.dto.ts:35-43`; `payment.repository.ts:368-372` | Bộ lọc `status` chỉ nhận `true`/`false`. Không lọc được `failed`/`expired`; `false` chỉ ra `pending` | `?status=failed` → chỉ dòng `failed` (hiện tại: không lọc gì) |
| R7 | Thấp | `dashboard.repository.ts:54-57, 75-78, 98-101, 124-127` | DB lỗi thì dashboard hiện 0 tenant, 0 bot, 0 token, chỉ có `console.error`. Người xem tưởng số thật | mock `count` ném lỗi → response 5xx, hoặc có cờ `degraded` |
| R8 | Thấp | `dashboard.repository.ts:190-216`; so với `bot-death-noti.service.ts:48-50` và `prisma/schema.prisma:734-737` | `bots/details` gán bot cho `accounts[0]`, không lọc `share_rule='admin'`, không `orderBy`. Bot được chia sẻ có thể bị tính cho người được chia sẻ. Trong khi đó slot đã có `customerId` (chủ slot). Đây là 3 định nghĩa "bot thuộc tenant" khác nhau | bot có 2 liên kết: B (`share_rule='shared'`, id nhỏ hơn), A (`admin`) → bot tính cho A |
| R9 | Thấp | `dashboard.repository.ts:110-112` (UTC); `message.repository.ts:67-69, 85-87` và `dashboard.repository.ts:134-135, 175-176` (giờ máy); `feature-popup.util.ts:4-6` (Asia/Ho_Chi_Minh) | Ba cách hiểu "hôm nay". `ecosystem.config.js` không đặt `TZ` nên giờ máy CHƯA ĐO. Nếu máy chạy UTC, bot tạo lúc 00:00–07:00 giờ VN bị tính sang hôm trước | test với `now = 2026-11-23T18:30:00Z` (01:30 giờ VN ngày 24) → cả ba màn đều coi là ngày 24 |
| R10 | Thấp | `message.controller.ts:96-98`; `dashboard.controller.ts:48, 62-63`; `dashboard.repository.ts:134-135, 175-176` | `usage/by-customer/abc` → `parseInt` ra `NaN` vào Prisma. `bots/monthly?year=abc` → `new Date(NaN)`. `month=13` lặng lẽ cuộn sang tháng 1 năm sau. Prisma có ném lỗi khi gặp `NaN`/Invalid Date (thành 500) không: CHƯA ĐO | `GET /messages/usage/by-customer/abc` → 400; `?month=13` → 400 |
| R11 | Thấp | `feature-popup.service.ts:124-136`; `webhook.service.ts:53, 1549` (cùng mẫu ở `:317`, đường gia hạn bot) | (a) Câu báo 403 bảo kiểm `EXTERNAL_API_MASTER_BEARER_TOKEN`, nhưng biến này không có trong `src` (grep chỉ ra chính dòng `:135`); code dùng `EXTERNAL_API_BEARER_TOKEN`, nên người vận hành sửa nhầm biến. (b) `${baseUrl}/master/…` thừa một `/` so với 34 chỗ khác dùng `${baseUrl}xxx`, ra `//master`; chạy được hay không tuỳ portal và nginx (CHƯA ĐO). (c) Lỗi mạng bị `WebhookService` gói thành `BadRequestException` rồi được ném lại, nên ra 400; nhánh 502 "Không gọi được Portal" (`:128`) gần như không bao giờ chạy | portal giả trả 403 → message nêu đúng tên biến; URL gửi đi không chứa `//`; portal tắt → 502 |
| R12 | Thấp | `health.controller.ts:5, 17-25` | `/health/ready` công khai, không throttle, mỗi lần gọi là một `SELECT 1`, và chỉ kiểm DB chính. DB ragbot, gateway LLM, embedding chết thì vẫn `ready`. Đây đúng là ca "13 giờ mất tra tài liệu mà không ai biết" (H6) | tắt DB ragbot → `ready` trả 503 hoặc `degraded`; 1.000 request `ready` từ một IP → bị giới hạn |
| R13 | Thấp | `common/*` (trừ filter toàn cục); `payment.service.ts:283-296` | Code chết: 6 export của `common` và 2 hàm của `PaymentService` không ai gọi. Repo có 5 kiểu `PaginatedResult` khác nhau | nhắc, không xoá; `grep` dùng ra 0 |
| R14 | Thấp | `common/filters/http-exception.filter.ts:84-89`; `main.ts:36` | Log chứa `request.url` đủ query: `GET /messages?search=<SĐT>`, `usage/customers?search=<email>` (khi lỗi), cộng `morgan('dev')` ghi mọi URL. PII nằm trong log (C0.8, C0.6 AC-03) | request lỗi có `?search=0912345678` → log không chứa chuỗi số đó |
| R15 | Thấp | `default-bot-config.ts:5, 53, 56-57, 61`; `tool-executor.service.ts:693-696` | URL `api.workgpt.ai` ghi cứng trong code (trái luật "không hard-code endpoint"), cả ở `workgpt-internal-url.ts:5`. LLM điền SĐT, email rồi ghi vào api; khoá gắn kèm là `RAGBOT_CHAT_API_KEY` chung (H2). `responseToAi:false`: model không biết lưu được hay không. Comment trỏ tới đường dẫn tuyệt đối `/root/ragbot-migration/…` | grep `https://api.workgpt.ai` trong `src` ra 0 (chuyển vào env) |
| R17 | Thấp | `message.repository.ts:39-46, 235-242`; `payment.repository.ts:76-92, 196-227, 250-258` | Tải nặng phía admin: N+1 truy vấn (đếm theo gói, khách theo dòng); `getPaymentStatistics` nạp **toàn bộ** history mỗi lần gọi; `usage/customers?sort=` nạp toàn bộ customer; tìm `content ILIKE` chạy `count` + `findMany` trên bảng tin nhắn. Có chỉ mục phục vụ ILIKE không: CHƯA ĐO (schema ghi "có expression index", `prisma/schema.prisma:448`) | `EXPLAIN ANALYZE` câu tìm tin; đếm số query của `GET /payments/history?limit=100` (mong đợi ≤ 3) |

### 5.2 Mới nghi (kèm cách kiểm)

| # | Mức nếu đúng | file:line | Giả thuyết | Bằng chứng đã có | Cách kiểm |
|---|---|---|---|---|---|
| R2 | **Trung bình** | `bot-death-noti.controller.ts:75, 93, 113`; `webhook.service.ts:554, 649, 689` | `:id` là chuỗi không kiểm (không `ParseIntPipe`), ghép thẳng vào `${baseUrl}master/bot-death-noti/${id}` và gửi kèm bearer quản trị chung. Gọi `GET /api/v2/bot-death-noti/..%2F..%2Fmanager%2Fpayment` với quyền `death_noti.view` thì: Express giải mã `%2F` trong param; axios dựng path từ `new URL()`, mà WHATWG URL chuẩn hoá `..`. Kết quả là master gọi `GET manager/payment` của portal và trả body cho người gọi. Với `death_noti.edit`, `DELETE …/..%2F..%2Fmanager%2Fpayment%2F12` thành xoá gói 12, việc vốn đòi `plans.edit`. Thêm `%3F` thì chèn được query | [đã đọc] guard quyền xét theo **route pattern** (`master-permission.ts:18`) nên chỉ thấy `bot-death-noti/:id`. Cùng tệp có chỗ đã làm đúng: `encodeURIComponent(tenantId)` (`webhook.service.ts:1333`). [trích] Express 4.22.1 `lib/router/layer.js:166-172` gọi `decodeURIComponent` cho param (dự án dùng Express ^5.1.0, hành vi bản 5: CHƯA ĐO). [trích] axios 1.13.6 `lib/adapters/http.js:423-424, 620-621` dựng `path` từ `parsed.pathname` của `new URL(fullPath)` (lock là 1.17.0, `package-lock.json:1504-1505`) | (1) Unit test có mock `axios`: `getBotDeathNotiById('../../manager/payment')` → URL gửi đi phải giữ tiền tố `…/master/bot-death-noti/`, hoặc bị từ chối. (2) Staging: `curl --path-as-is -H 'Authorization: Bearer <JWT chỉ có death_noti.view>' 'https://<host>/api/v2/bot-death-noti/..%2F..%2Fmanager%2Fpayment'` → mong đợi 400/404, không phải danh sách gói. Sửa: `ParseIntPipe` hoặc `encodeURIComponent` |
| R16 | Thấp → Trung bình | `default-bot-config.ts:74-75`; `bot.service.ts:569` | URL ảnh nào xuất hiện trong câu trả lời của LLM cũng thành ảnh gửi khách. Nếu URL đó tới từ tài liệu web nạp thô (L6) hay từ tin của chính khách, bot có thể gửi một **ảnh QR thanh toán giả** dưới danh nghĩa doanh nghiệp. api.workgpt có tự tải URL đó về phía server không (nếu có thì là SSRF ở repo kia): CHƯA ĐO | regex không lọc domain [đã đọc] | fixture: câu trả lời chứa `https://evil.example/qr.png` → trường `image` rỗng nếu domain không thuộc allowlist của tenant |
| R18 | Thấp | `message.repository.ts:287`; `dashboard.repository.ts:46-50`; `prisma/schema.prisma:289` | `deleted Boolean?` cho phép NULL. `NOT: {deleted: true}` và `{not: true}` có thể sinh `"deleted" <> true`, loại luôn dòng NULL, nên customer có `deleted IS NULL` mất khỏi danh sách mức dùng và khỏi số tenant | chưa đọc SQL Prisma sinh ra | `SELECT count(*) FROM zalo_workgpt_customer WHERE deleted IS NULL;` > 0, và bật log query của Prisma để xem SQL |
| R19 | Thấp | `bot-death-noti.service.ts:40-61` | Nếu portal phân trang danh sách, lọc tenant sau khi nhận trang làm meta (`total`, trang) sai và trang có thể rỗng dù tenant có cấu hình | chưa thấy dạng response portal | gọi portal với >1 trang, so `total` trước và sau lọc |
| R20 | Thấp | `bot-death-noti.controller.ts:44, 61, 78, 99, 117` | Portal trả 401/403 vì bearer sai → master trả nguyên 401/403 cho FE. FE có thể hiểu là phiên hết hạn rồi tự đăng xuất | chưa đọc FE | đổi token sai → FE vẫn giữ phiên, hiện lỗi "portal từ chối" |

---

## 6. Mẫu làm tốt

1. **Kiểm luật gói trên bản đã ghép** (`payment.service.ts:57-79`). Bản sửa một phần được ghép với bản ghi hiện tại rồi mới kiểm, đúng như portal kiểm. Nhờ vậy không lách được luật bằng cách chỉ gửi một trường. Luật trial / daily / campaign viết tường minh (`:92-149`), có hằng số dùng chung với api (`HARD_MAX_DAYS`, `dto/upsert-payment.dto.ts:43-44`).
2. **Chặn trước thứ mà hệ nguồn sẽ ghi đè** (`payment.service.ts:36-47`). Hành vi nguy hiểm của portal (ghi đè gói trùng) được ghi lại trong comment và chặn ở master. Chỉ còn thiếu khoá cho ca chạy song song (R4).
3. **Một chỗ ghi, nhiều chỗ đọc.** Feature-popup ghi `status` qua portal, đọc DB trực tiếp, và nói rõ trong comment (`feature-popup.service.ts:121`). Bảng giá cũng vậy (`payment.service.ts:49, 77, 85`).
4. **Múi giờ tường minh** cho cột DATE theo giờ VN (`feature-popup.util.ts:1-24`): so chuỗi `YYYY-MM-DD`, không lệch giờ. Nên áp sang dashboard và message (R9).
5. **Filter lỗi toàn cục không lộ nội bộ** (`common/filters/http-exception.filter.ts:41-114`): 500 trả câu cố định; lỗi parser thành 413/400 thay vì 500. Đây là khuôn để thay `ragbot-exception.filter.ts` (L3).
6. **Gắn khoá nội bộ theo đúng host và đường dẫn** (`workgpt-internal-url.ts:2-9`, dùng ở `tool-executor.service.ts:693-696`): kiểm `protocol`, `hostname`, `pathname` bằng `new URL`, không so tiền tố chuỗi, nên khoá không rò sang URL do LLM chèn. Cộng `maxRedirects:0` và SSRF guard trước khi gọi (`:703, 712`).
7. **Định danh `uid` trùng có thứ hạng rõ** (`utils/bot-uid.ts:1-24`): ưu tiên dòng chưa xoá, cookie còn sống, id lớn hơn; comment nêu lý do (uid không unique).
8. **Readiness tách khỏi liveness** (`health.controller.ts:10-25`): liveness không chạm DB, readiness trả 503. Chỉ cần mở rộng danh sách phụ thuộc (R12).
9. **Prompt nền nói rõ dữ liệu không phải mệnh lệnh** (`default-bot-config.ts:45-47`) và "chỉ trả lời theo tài liệu" (`:21`). Hướng đúng, nhưng phải có code kiểm phía sau (C1.3, C1.5).

---

## 7. Còn CHƯA ĐO

| Mục | Vì sao cần | Lệnh hoặc cách đo |
|---|---|---|
| Bảng `zalo_workgpt_manager_payment` có gói `buy_bot` đang bật không | quyết định cách sửa H1 (mục 2.3) | `SELECT channel_type,payment_type,period,duration,price,is_active FROM zalo_workgpt_manager_payment;` |
| R2 có khai thác được không (Express 5, axios 1.17.0, portal hoặc nginx có chuẩn hoá `..`, `//` không) | mức của R2 | unit test mock axios; `curl --path-as-is` trên staging (mục 5.2) |
| Giờ máy (`TZ`) của tiến trình prod | R9 | `cat /proc/<pid>/environ \| tr '\0' '\n' \| grep ^TZ`, `date` trên máy chạy |
| Có dòng customer `deleted IS NULL` không | R18 | SQL ở mục 5.2 |
| Chỉ mục cho `content ILIKE`, cỡ bảng tin nhắn | R17 | `SELECT indexdef FROM pg_indexes WHERE tablename='zalo_workgpt_messages';` và `SELECT reltuples FROM pg_class WHERE relname='zalo_workgpt_messages';` |
| Portal xử lý `//master/features/…` và `//bot/update/enddate` | R11(b) | log truy cập của portal khi bật hoặc tắt một banner |
| Prisma xử lý `NaN` / Invalid Date | R10 | test e2e `GET /messages/usage/by-customer/abc` |
| api.workgpt có tải URL ảnh về phía server không | R16 | đọc repo api.workgpt (không có trong thư mục audit) |
| Kiểm định dạng SĐT, email của `update_info` | K2 | đọc `mergeWebhookArgs` trong `tool-executor.service.ts` (lát W1) |

---

## Phụ lục. Lệnh đã chạy (đều chỉ đọc)

- `find <8 thư mục> -type f | xargs wc -l`: đếm 54 tệp.
- `cat -n` hoặc `sed -n` từng tệp trong lát; các đoạn ngoài lát liệt kê ở mục "Độ phủ đọc".
- `grep -rn "PaymentService|…|getCustomerIdsWithPayment"`, `grep -rn "MessageService|DashboardService|BotDeathNotiService|FeaturePopupService|HealthController"`: tìm nơi dùng.
- `grep -rn "common'" src | grep -v @nestjs/common`: chỉ ra `main.ts:16`.
- `grep -rn manager_payment src`: chỉ `payment.repository.ts`, `database/models.ts`, `tenants.repository.ts:102`. `grep -n -i '^model .*plan' prisma*/schema.prisma`: ra 0.
- `grep -rn -i -E 'openai|chat\.completions|generateEmbedding|moderat' <8 thư mục>`: 1 kết quả, là văn bản prompt `default-bot-config.ts:17`.
- `grep -n 'const url = \`${baseUrl}' modules/webhook/webhook.service.ts`: 36 chỗ, 2 chỗ có dấu `/` thừa (`:317`, `:1549`).
- `grep -rn EXTERNAL_API_MASTER_BEARER_TOKEN src`: 1 kết quả (`feature-popup.service.ts:135`).
- `find src -name '*.test.ts' -o -name '*.spec.ts' | wc -l` ra 20; lọc theo 8 thư mục ra 0.
- `grep '"axios"' package.json` (^1.7.0); `grep -A3 node_modules/axios package-lock.json` (1.17.0); bản axios 1.13.6 trên máy (`~/.local/share/Trash/files/node_modules/axios/lib/adapters/http.js:423-424, 620-621`); express 4.22.1 (`…/express/lib/router/layer.js:166-172`).
- `stat -c '%y'` ba tệp `db-query*`; `find <repo> -type f -mmin -30` ra 0; vân tay lát `fd1bd02f…1bb3fa`.
