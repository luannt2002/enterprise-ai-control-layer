# W5b — Các module còn lại · workgpt_master_ragbot (23/11/2026)

**Phạm vi.** 94 tệp, 6.323 dòng, theo danh sách `ghi-chu-goc-20261123/danh-sach/w5b.txt`, thuộc bản chép `admin_workgpt_dev/workgpt_master_ragbot/src` (không có git, không có `node_modules`, không có `.env`). Các thư mục: `utils`, `prisma`, `config`, `constants`, `types`, `cron/handlers`, `modules/{bot, bot-audit, tenants, auth, message, campaign, payment, dashboard, feature-popup, health, bot-death-noti, webhook, system-workflow}`.

**Đã đọc trước khi bắt tay:** mục 0, 3, 5 và phụ lục D, E của `PHAN-TICH-SAU-2-DU-AN-20261123.md`; mục luồng và lỗi của W2, W3, W4. Lỗi đã biết chỉ được trỏ tới bằng mã (H1…, M1…, L1…, W4 R…). Khung đối chiếu: `~/application/notes/ai-doanh-nghiep-tier-dac-ta.md`.

**Quy ước đường dẫn.** Đường dẫn tính từ `src/`. `prisma/schema.prisma` và `ecosystem.config.js` tính từ gốc repo. Tệp viết tắt: `catalog` = `modules/auth/access/master-access.catalog.ts`; `cron.manager` = `cron/cron.manager.ts`.

**Nhãn.**
- **[đã đọc]**: đã mở đúng các dòng code đó trong lượt này.
- **[mới nghi]**: chưa đủ bằng chứng trong code; luôn kèm cách kiểm.
- **CHƯA ĐO**: cần DB thật, portal, hoặc chạy app; gom ở mục 6.

**Chỉ đọc.** Mọi lệnh là `cat`, `sed -n`, `grep`, `find`, `wc`, `sha256sum`, `ls`, `du`. Không chạy app, test hay trình thông dịch. Lệnh ghi duy nhất là tạo tệp này. Vân tay 94 tệp (`awk 'NF{print $2}' danh-sach/w5b.txt | sort | xargs sha256sum | sha256sum`, chạy trong `src/`): lúc 12:09:11 là `bd32b61946d3e80b5941168734fd6209284d672521e15eea24dcce75ddb97415`; đo lại lúc 12:20:45 cho đúng giá trị đó. `find <repo> -type f -mmin -90` ra 0 tệp.

**Một phép kiểm bị chặn.** Lệnh grep tự động tìm chuỗi giống khoá bí mật trong 94 tệp bị bộ phân loại quyền chặn (lệnh đó có thể in giá trị). Kết luận về bí mật ở mục 3.4 dựa trên việc đọc tay đủ 94 tệp. Bản quét tự động: **CHƯA ĐO**.

---

## 0. Kết luận ngắn

1. **Lát này có 0 điểm chạm model.** Các cron gọi sang service khác. Riêng `cost-digest` gọi OpenAI Costs API để đọc hoá đơn, không gọi model (mục 2). Phân loại rủi ro hội thoại ở `bot-audit` dùng luật từ khoá, không dùng model.
2. **Cảnh báo "bot không trả lời" ở màn Audit gần như không bao giờ bật (W5-R1).** Có hai lý do độc lập:
   - con trỏ chỉ xét tin mới hơn lần đồng bộ trước, tức tin dưới 5 phút tuổi, trong khi điều kiện lại đòi tin cũ hơn 5 phút;
   - repo tự ghi rằng cột `time` lưu giờ VN như thể là UTC, còn câu SQL so với `NOW() AT TIME ZONE 'UTC'`, nên lệch thêm 7 giờ.
   Mail business-report đếm cùng chỉ tiêu theo một cách khác, nên hai nơi sẽ ra hai số khác nhau.
3. **Đồng bộ audit làm rơi tin âm thầm (W5-R2).** Con trỏ được đọc **sau** lệnh INSERT, ngoài transaction. Tin commit chen vào giữa, kể cả tin "khiếu nại" hay "kiện", bị bỏ vĩnh viễn.
4. **Có hai chỗ lách quyền giữa các nhân viên master:**
   - `tenants.edit` gia hạn slot không giới hạn, tức làm được việc của action nhạy cảm `bots.extend` (W5-R3);
   - `audit.view` đọc được hội thoại bất kỳ, tức làm được việc của `messages.view` (W5-R10).
   Ngoài ra, một nhân viên có quyền chia sẻ có thể cấp `full_access` kèm xuất danh bạ của bot tenant A cho portal tenant B, mà không có vết, không có người duyệt thứ hai (W5-R4).
5. **Trần cứng:** hai pool Prisma cùng trỏ vào DB chính, tổng 10 kết nối, vượt chính con số "Database limit: 9 connections" mà code ghi (W5-R6). Con số trần thật trên prod: CHƯA ĐO.
6. **Bác ở lát này** lớp lỗi "lọc rỗng thành không lọc": repository có bẫy này, nhưng service đều chặn trước (mục 3.3). **Mẫu làm tốt:** chống IDOR theo path ở share bot, kiểm uid thuộc khách ở interaction report, sổ `master_access_log` ghi trong cùng transaction (mục 5).

## Độ phủ đọc

| Nhóm | Tệp đã mở / tổng | Ghi chú |
|---|---|---|
| `utils/`, `prisma/`, `config/`, `constants/`, `types/`, `cron/cron.types.ts` | 14/14 | đọc trọn |
| `cron/handlers/` | 10/10 | đọc trọn |
| `modules/bot/` | 21/21 | module, repository (1.248 dòng), 19 DTO |
| `modules/bot-audit/` | 5/5 | đọc trọn |
| `modules/tenants/` | 11/11 | module, service, 9 DTO |
| `modules/auth/` | 12/12 | repository, 4 DTO, access controller + util, 2 decorator, 2 interface |
| `modules/message/` | 4/4 | W4 đã đọc trọn thư mục này; mở lại, không thấy gì trái W4 |
| `modules/campaign/` | 5/5 | đọc trọn |
| `modules/payment/`, `dashboard/`, `feature-popup/`, `health/`, `bot-death-noti/` | 10/10 | W4 đã đọc trọn các thư mục này; mở lại |
| `modules/webhook/webhook.constants.ts` | 1/1 | |
| `modules/system-workflow/` | 3/3 | module, controller, counter |
| **Tổng** | **94/94** | 6.323 dòng |

Tệp ngoài danh sách được mở để biết nơi gọi và để kiểm giả thuyết (đọc từng đoạn):
- `cron.manager` (20-136): lịch;
- `cron/handlers/index.ts`;
- `app.module.ts`;
- `catalog` (55-80, 250-330, 382-460);
- `modules/auth/access/__tests__/master-access.test.ts` (grep);
- `modules/auth/access/master-access.service.ts` (114-185);
- `modules/auth/auth.service.ts` (40-125, grep);
- `modules/bot/bot.service.ts` (54-80, 256-500, 552-770);
- `modules/tenants/tenants.controller.ts` (grep, 85-101);
- `modules/tenants/tenants.repository.ts` (197-210);
- `modules/webhook/webhook.service.ts` (422-445, grep);
- `modules/system-workflow/services/system-workflow.service.ts` (95-104, 263-280, 365-395);
- `modules/system-workflow/controllers/workflow-hook.controller.ts` (grep);
- `modules/ragbot/pipeline/executors/code.executor.ts` (1-80);
- `modules/ragbot/services/bot-activity-stats.service.ts` (1-20);
- `modules/ragbot/services/business-report.service.ts` (93-139);
- `modules/ragbot/services/cost-digest.service.ts` (grep);
- `prisma/schema.prisma`: các model `zalo_workgpt_customer`, `account_and_bot`, `messages`, `messages_latest`, `audit_messages`, `max_messages_id`.

---

## 1. Bảng mọi tệp

Cột "được gọi từ đâu" ghi chỗ dùng đầu tiên tìm được bằng grep; con số trong ngoặc là tổng số tệp dùng tới.

### 1.1 utils, prisma, config, constants, types

| Đường dẫn | Làm gì | Được gọi từ đâu | Đã mở |
|---|---|---|---|
| `utils/validation.ts` | Các hàm kiểm kiểu, email, UUID, phân trang; `isChannelType` dùng `'zalo-oa'` | **không ai import** (grep 0): code chết | có |
| `utils/timezone.ts` | Đổi giờ VN (UTC+7): đầu và cuối ngày, giờ trước | `modules/ragbot/services/monitoring-cron.handler.ts:17`, `bot-monitoring.service.ts:14`, `controllers/bot-monitoring.controller.ts:28`, `modules/bot/bot.service.ts:23` (5) | có |
| `utils/response.ts` | Khung response `{code, message, data}` có phân trang | `modules/message/message.controller.ts:16`, `campaign/campaign.controller.ts:23`, `tenants/tenants.controller.ts:23` (12) | có |
| `utils/jwt.ts` | Ký và kiểm JWT bằng `jsonwebtoken`; `decodeToken` không verify (`:116`) | **không ai import** (grep `utils/jwt` ra 0); auth dùng `@nestjs/jwt` | có |
| `utils/pagination.ts` | Tính skip/take; `limit` vượt trần thì về 10, không kẹp (`:16`) | `campaign.service.ts:4`, `message.service.ts:7`, `bot-audit.service.ts:19`, `bot.service.ts:10` | có |
| `utils/logger.ts` | Log ra console, lỗi thì `appendFileSync` vào `logs/error-<ngày>.log` (`:32-42`) | 57 tệp, ví dụ `config/database.ts:6`, `cron/handlers/execution-log-cleanup.handler.ts:8` | có |
| `prisma/prisma.service.ts` | PrismaClient cho DB chính theo DI, pool 5, timeout 10 giây (`:10-11`) | `prisma/prisma.module.ts:2`; 25 tệp, ví dụ `tenants.repository.ts:8`, `message.repository.ts:6` | có |
| `config/database.ts` | PrismaClient **thứ hai** cho cùng DB chính, ngoài DI, pool 5; comment ghi "Database limit: 9 connections" (`:12`) | 20 tệp, ví dụ `bot-audit.service.ts:345`, `fbcheck-backfill.handler.ts:13`, `ragbot/services/bot-activity-stats.service.ts:18`, `test-console.service.ts:7` | có |
| `cron/cron.types.ts` | Type `CronJobResult`, `SCHEDULES`, `CRON_DEFAULTS`, các hàm dựng lịch | `cron.manager:21`; 15 handler, ví dụ `execution-log-cleanup.handler.ts:6`. `AUDIT_LOG_RETENTION_DAYS`, `ERROR_LOG_RETENTION_DAYS`, `MAX_BATCH_SIZE`, `DEFAULT_BACKFILL_DAYS`, `createSchedule`, `everyN*`, `dailyAt` không ai dùng (grep 0) | có |
| `constants/channel-types.ts` | 11 kênh, có `'zalo_oa'` (`:11`) | `bot.repository.ts:4`, `bot/dto/get-bots.dto.ts:4`, `get-bot-shares.dto.ts:4` | có |
| `constants/features.ts` | Tên feature `care_notification` | `bot.service.ts:40`, `bot.repository.ts:5` | có |
| `constants/bot-share.ts` | `share_rule` `admin`/`share`, scope `custom` (`:8-12`) | `bot.service.ts:41`, `bot.repository.ts:6` | có |
| `types/express.d.ts` | Augmentation **rỗng** cho `Express.Request` | không import; nằm trong `tsconfig` qua `src/**/*`; không có tác dụng | có |

### 1.2 cron/handlers

Tất cả được export qua `cron/handlers/index.ts:11-23`, import ở `cron.manager:24-38`, và đăng ký trong `CRON_JOBS`.

| Đường dẫn | Làm gì | Lịch (`cron.manager`) | Đã mở |
|---|---|---|---|
| `cron/handlers/bot-audit-sync.handler.ts` | Gọi `syncBotAuditMessages` | `:54-58`, mỗi 5 phút | có |
| `cron/handlers/bot-activity-stats.handler.ts` | Gọi `runDailyStats` (bảng `bot_activity_daily`) | `:96-100`, 02:00 | có |
| `cron/handlers/abms-invoice-sync.handler.ts` | Gọi `runAbmsReconcileSync` (kéo invoice ABMS) | `:103-107`, 03:30 | có |
| `cron/handlers/execution-log-cleanup.handler.ts` | Xoá `bot_execution_logs` cũ hơn 14 ngày; đóng run workflow đã "running" quá 30 phút; xoá run workflow cũ | `:75-79`, 02:00 | có |
| `cron/handlers/cost-digest.handler.ts` | Gọi `sendCostDigest` (mail chi phí, đọc OpenAI Costs API) | `:89-93`, 07:00 | có |
| `cron/handlers/monitoring-daily.handler.ts` | Gọi `aggregateDailyMonitoringStats` | `:61-65`, 00:00 | có |
| `cron/handlers/fbcheck-backfill.handler.ts` | Đưa khách Messenger mới vào hàng đợi; tra SĐT/UID qua fbcheck; ghi lead ABMS và hồ sơ api.workgpt | `:82-86`, mỗi 30 phút; bật bằng `FBCHECK_PSID_RESOLVE=1` | có |
| `cron/handlers/business-report.handler.ts` | Gọi `businessReport.send()` (mail báo cáo kinh doanh) | `:124-128`, 07:30 | có |
| `cron/handlers/monitoring-hourly.handler.ts` | Gọi `aggregateHourlyMonitoringStats` | `:68-72`, mỗi giờ | có |
| `cron/handlers/extension-expiry.handler.ts` | `POST {WORKGPT_API_BASE}/ai-assist/internal/installs/expire` để tắt tiện ích hết hạn | `:117-121`, 02:30 | có |

### 1.3 modules: module, service, repository, controller

| Đường dẫn | Làm gì | Được gọi từ đâu | Đã mở |
|---|---|---|---|
| `modules/message/message.service.ts` | Danh sách tin, thống kê tháng/ngày, mức dùng token theo customer | `message.controller.ts:7`; `message.module.ts:7` | có |
| `modules/message/message.module.ts` | Khai báo module | `app.module.ts:13, 54` | có |
| `modules/campaign/campaign.module.ts` | Khai báo module | `app.module.ts:9, 50` | có |
| `modules/campaign/campaign.controller.ts` | 4 route `campaign` (JWT + ADMIN): danh sách, bot theo khách, `config` và `bots` chuyển tiếp webhook | `campaign.module.ts:9`; quyền `catalog:290` (`screen:campaigns`) | có |
| `modules/payment/payment.module.ts` | Khai báo module | `app.module.ts:10, 51` | có |
| `modules/tenants/tenants.module.ts` | Khai báo module, import `BotModule` | `app.module.ts:11, 52` | có |
| `modules/tenants/tenants.service.ts` | Liệt kê tenant (mỗi khách 3 truy vấn, `:68-88`), slot; chuyển tiếp lên portal: tạo, sửa, đổi mật khẩu, hạn mức, feature, thời hạn slot | `tenants.controller.ts:8`; `tenants.module.ts:7` | có |
| `modules/feature-popup/feature-popup.module.ts` | Khai báo module | `app.module.ts:19, 59` | có |
| `modules/health/health.module.ts` | Khai báo module | `app.module.ts:20, 60` | có |
| `modules/bot-audit/bot-audit.constants.ts` | 7 nhóm từ khoá rủi ro (`:5-85`) | `bot-audit.service.ts:8`; `bot-audit/index.ts:5` | có |
| `modules/bot-audit/bot-audit.repository.ts` | SQL đếm và đọc tin audit (`Prisma.sql` có tham số); ngữ cảnh 20 tin quanh một tin | `bot-audit.service.ts:6`; `bot-audit.module.ts:8` | có |
| `modules/bot-audit/bot-audit.module.ts` | Khai báo module, import `BotModule` | `app.module.ts:14, 55` | có |
| `modules/bot-audit/bot-audit.service.ts` | API stats/detail/context; hàm cron `syncBotAuditMessages` (`:363-510`) | `bot-audit.controller.ts:7`; `cron/handlers/bot-audit-sync.handler.ts:7` | có |
| `modules/auth/auth.repository.ts` | Tìm customer theo mail hoặc phone (không lọc `deleted`), theo id; đổi mật khẩu | `auth.service.ts:10, 51`; `auth.module.ts:7` | có |
| `modules/bot-death-noti/bot-death-noti.module.ts` | Khai báo module | `app.module.ts:18, 58` (qua `bot-death-noti/index.ts`) | có |
| `modules/webhook/webhook.constants.ts` | Tên env `PORTAL_WORKGPT_URL`, `FEATURE_POPUP_API_URL`; timeout 30 giây; header mặc định | `webhook.service.ts:13`; `ragbot/services/bankfeeds.service.ts:20` | có |
| `modules/dashboard/dashboard.service.ts` | Uỷ quyền cho repository | `dashboard.controller.ts:13`; `dashboard.module.ts:7` | có |
| `modules/dashboard/dashboard.module.ts` | Khai báo module | `app.module.ts:12, 53` | có |
| `modules/bot/bot.repository.ts` | Truy vấn bot, share, interaction report, page content, thống kê, quantity. Có các hàm bản sao không ai gọi (`:1004-1025, 1068-1180`) | `bot.service.ts:9`; `bot.module.ts:4` | có |
| `modules/bot/bot.module.ts` | Khai báo module, export `BotService` | `app.module.ts:8, 49`; `tenants.module.ts:10`; `bot-audit.module.ts:10` | có |
| `modules/system-workflow/system-workflow.module.ts` | Gói controller quản trị, hook và service; import `RagbotModule` | `app.module.ts:16, 57` | có |
| `modules/system-workflow/controllers/system-workflow.controller.ts` | CRUD workflow hệ thống, kiểm sơ đồ, chạy thử, lịch sử chạy (JWT + ADMIN, `@SkipThrottle`) | `system-workflow.module.ts:7, 13`; quyền `catalog:323-325` | có |
| `modules/system-workflow/services/fixed-window-counter.ts` | Đếm lượt theo khoá trong cửa sổ cố định, nằm trong RAM; dọn khoá khi quá 5.000 khoá | `system-workflow.service.ts:21, 102, 104` | có |
| `modules/auth/access/master-access.controller.ts` | API màn Phân quyền (`auth/access`): list, catalog, log, upsert, xoá; ghi người làm bằng `ssoEmail` | `auth.module.ts:13`; quyền `catalog:255` (`access.manage`, chỉ owner) | có |
| `modules/auth/access/master-access.util.ts` | Hàm thuần: phân loại lỗi, env fallback, validate input, chuẩn hoá email, `keepsAnOwner`, `TtlCache` | `master-access.service.ts:17`; `master-access.controller.ts:26`; `__tests__/master-access.test.ts:37` | có |
| `modules/auth/decorators/roles.decorator.ts` | `@Roles` (SetMetadata) | `guards/roles.guard.ts:8`; `decorators/index.ts:1`; dùng ở 39 tệp | có |
| `modules/auth/decorators/current-user.decorator.ts` | `@CurrentUser` lấy `request.user` | `decorators/index.ts:2`; ví dụ `system-workflow.controller.ts:96`, `assist-callcenter.controller.ts:59` | có |
| `modules/auth/interfaces/auth-response.interface.ts` | Type `LoginResponse`, `RefreshTokenResponse`, `ChangePasswordResponse` | `auth.service.ts:15-17` | có |
| `modules/auth/interfaces/jwt-payload.interface.ts` | Payload JWT; SSO: `email` là email người thật (= `ssoEmail`, `:3-8`) | `current-user.decorator.ts:2`; `system-workflow.controller.ts:12` | có |

### 1.4 DTO

| Đường dẫn | Làm gì | Được gọi từ đâu | Đã mở |
|---|---|---|---|
| `modules/message/dto/usage-stats.dto.ts` | `GetCustomerUsageDto`: page, limit ≤ 100, search, sort, sortBy (enum) | `message.controller.ts:79`; `message.service.ts:78` | có |
| `modules/message/dto/get-messages.dto.ts` | `GetMessagesDto`, `GetMessageByIdDto`, `GetChatMessagesDto` | `message.controller.ts:45, 63` | có |
| `modules/campaign/dto/setup-campaign-bots.dto.ts` | `customer_id` + `bot_ids[]` | `campaign.controller.ts:84-91` | có |
| `modules/campaign/dto/setup-campaign-config.dto.ts` | `max_template`, `max_messages`, `period`, `duration`, **không có trần**; `period` là chuỗi tự do (`:10-28`) | `campaign.controller.ts:66-73` | có |
| `modules/campaign/dto/get-campaign-customers.dto.ts` | page, limit ≤ 100, search ≤ 255 | `campaign.controller.ts:40` | có |
| `modules/feature-popup/dto/feature-popup.dto.ts` | List / clicks / update status (enum) | `feature-popup.controller.ts:26, 32, 38` | có |
| `modules/bot-audit/dto/get-bot-audit-stats.dto.ts` | Stats, detail (category enum), context (`message_id`, `row_bot_id`, `bot_uid`, `user_id`); `from` và `to` là chuỗi bất kỳ (`:13-21`) | `bot-audit.controller.ts:29, 47, 68` | có |
| `modules/payment/dto/get-payments.dto.ts` | Lọc bảng giá; `sortBy` là whitelist enum (`:51`); `is_active` lạ thì bị bỏ qua (`:27-31`) | `payment.controller.ts:39` | có |
| `modules/tenants/dto/create-tenant.dto.ts` | mail, name, password ≥ 6, phone | `tenants.controller.ts:107`; `tenants.service.ts:154` | có |
| `modules/tenants/dto/get-tenants.dto.ts` | page, limit ≤ 100, search, loginState, inactiveDays, botState | `tenants.controller.ts:40` | có |
| `modules/tenants/dto/update-slot-duration.dto.ts` | `action` tăng/giảm, `duration ≥ 1` **không trần**, `period` ∈ daily/monthly/yearly | `tenants.controller.ts:92`; `tenants.service.ts:212` | có |
| `modules/tenants/dto/update-tenant-features.dto.ts` | `phone` + `feature[]` tuỳ chọn | `tenants.controller.ts:149`; `tenants.service.ts:238` | có |
| `modules/tenants/dto/create-max-request.dto.ts` | `phone` + `max_request ≥ 0`, không trần | `tenants.controller.ts:121`; `tenants.service.ts:193` | có |
| `modules/tenants/dto/update-customer.dto.ts` | name, mail, phone (trim) | `tenants.controller.ts:169`; `tenants.service.ts:166` | có |
| `modules/tenants/dto/reset-customer-password.dto.ts` | password ≥ 6 | `tenants.controller.ts:191`; `tenants.service.ts:186` | có |
| `modules/tenants/dto/get-tenant-slots.dto.ts` | Lọc slot theo health, mode, channel, bot, q | `tenants.controller.ts:77`; `tenants.service.ts:106` | có |
| `modules/tenants/dto/delete-max-request.dto.ts` | `phone` | `tenants.controller.ts:135` | có |
| `modules/auth/dto/refresh-token.dto.ts` | refreshToken tuỳ chọn (dùng cookie là chính) | `auth.controller.ts:192` | có |
| `modules/auth/dto/innocom-callback.dto.ts` | code ≤ 2048, state ≤ 256 | `auth.controller.ts:144` | có |
| `modules/auth/dto/change-password.dto.ts` | current, new ≥ 8 | `auth.controller.ts:285`; `auth.service.ts:245` | có |
| `modules/auth/dto/login.dto.ts` | username (mail hoặc phone), password | `auth.controller.ts:103`; `auth.service.ts:42` | có |
| `modules/bot-death-noti/dto/get-death-noti-config.dto.ts` | Lọc `bot_id`, `active`, `cron`, `tenantId` | `bot-death-noti.controller.ts:41` | có |
| `modules/bot-death-noti/dto/update-death-noti-config.dto.ts` | `sender_bot_id`, `target_type`, `target_id` (không trần độ dài), active, cron, note | `bot-death-noti.controller.ts:94` | có |
| `modules/bot/dto/get-conv-feature-bots.dto.ts` | page, limit, search | `bot.controller.ts:117` | có |
| `modules/bot/dto/get-n8n-image-config-bots.dto.ts` | page, limit, search, tenantId | `bot.controller.ts:135` | có |
| `modules/bot/dto/delete-bot.dto.ts` | `CustomerIdentityDto` + `channel_type` tự do + `bot_active` | `bot.controller.ts:409-413`; `bot.service.ts:714` | có |
| `modules/bot/dto/get-bots.dto.ts` | page, limit, status, channel_type (enum), search, tenantId | `bot.controller.ts:45` | có |
| `modules/bot/dto/get-bot-by-uid.dto.ts` | `uid` | `bot.controller.ts:391` | có |
| `modules/bot/dto/conv-feature-bot.dto.ts` | `bot_uid` + `enabled` | `bot.controller.ts:449, 467` | có |
| `modules/bot/dto/increase-bot.dto.ts` | quantity 1–100, duration **1–3650 ngày**, `channel_type` tự do | `bot.controller.ts:356-360`; `bot.service.ts:677` | có |
| `modules/bot/dto/enable-interaction-report-feature.dto.ts` | `phone` ≤ 15 | `bot.controller.ts:191`; `bot.service.ts:383` | có |
| `modules/bot/dto/update-interaction-report.dto.ts` | `customer_id` + `uids[]` (≤ 500) hoặc `'all'` + `enabled` | `bot.controller.ts:239`; `bot.service.ts:459` | có |
| `modules/bot/dto/get-interaction-report-customers.dto.ts` | page, limit, search | `bot.controller.ts:171` | có |
| `modules/bot/dto/get-bot-shares.dto.ts` | page, limit, search, channel_type, ownerPortalId, onlyShared | `bot.controller.ts:261` | có |
| `modules/bot/dto/extend-bot.dto.ts` | `bot_id`, `duration ≥ 1` **không trần**, `period` **chuỗi tự do**, `channel_type` | `bot.controller.ts:427-431`; `bot.service.ts:728` | có |
| `modules/bot/dto/page-content.dto.ts` | Lọc bot Messenger; update `bot_ids[]` (≤ 200) + `enabled` | `bot.controller.ts:88-92`; `bot.service.ts:400, 421` | có |
| `modules/bot/dto/create-bot-share.dto.ts` | `customer_ids[]` (≤ 100), `share_mode` ∈ chat/full_access, `export_contacts` | `bot.controller.ts:292-297`; `bot.service.ts:260` | có |
| `modules/bot/dto/get-user-info-by-bot.dto.ts` | row_bot_id, bot_id, page, limit | `bot.controller.ts:341` | có |
| `modules/bot/dto/bot-share-params.dto.ts` | `rowBotId`, `shareId` (int dương) | `bot.controller.ts:282, 297, 313, 328` | có |
| `modules/bot/dto/create-n8n-image-config.dto.ts` | `bot_id` | `bot.controller.ts:154`; `bot.service.ts:760` | có |
| `modules/bot/dto/customer-identity.dto.ts` | `customer_id`, `email` hoặc `phone` (portal ưu tiên theo thứ tự đó) | lớp cha của `IncreaseBotDto`, `DeleteBotDto`; `bot.service.ts:658` | có |
| `modules/bot/dto/update-bot-share.dto.ts` | `share_mode`, `export_contacts` | `bot.controller.ts:307-313` | có |

---

## 2. Điểm chạm model

**Soi 94 tệp, 0 điểm chạm model.** Lệnh: `grep -n -i -E 'openai|anthropic|chat\.completions|generateEmbedding|embedding|moderat|llm|gpt-|claude|qwen|ai_call|messages\.create'` trên 94 tệp. Kết quả chỉ có 2 dòng khớp nhầm chữ "allMessages" (`bot-audit.repository.ts:349, 355`).

Các nơi gọi gián tiếp từ lát này, đã kiểm bằng grep trong service đích:

| Cron | Service đích | Có gọi model? |
|---|---|---|
| `cost-digest` | `cost-digest.service.ts` | **Không gọi model**. Gọi OpenAI **Costs API** để đọc hoá đơn, cần env `OPENAI_ADMIN_KEY` (`:11, 19, 30`). Đây là bên thứ ba nhận dữ liệu tổ chức, không nhận dữ liệu khách |
| `business-report`, `monitoring-*`, `abms-invoice-sync` | service tương ứng | 0 lần gọi (grep 0) |
| `bot-activity-stats` | `bot-activity-stats.service.ts` | 0; dòng khớp duy nhất là comment |
| `fbcheck-backfill` | dịch vụ fbcheck (tra Facebook) | không phải model; gửi **tên khách + page_id** ra ngoài (`fbcheck-backfill.handler.ts:111-118`), đã nằm trong W3 R10 |
| `system-workflow` | engine graph | validator `purpose:'system'` không cho node `ai_call` (W2 §1.4) |

**Nơi lẽ ra có thể dùng model nhưng code đang quyết:** `bot-audit` phân loại rủi ro bằng luật từ khoá. Hướng "luật trước" là đúng (C1.6), nhưng luật quá thô (W5-R9).

---

## 3. Lỗi và rủi ro MỚI

Mã `W5-R*` là mã mới của lượt này. Mức: Cao / Trung bình (TB) / Thấp.

### 3.1 Đã đọc code

| # | Mức | file:line | Kịch bản hỏng | Test âm (đỏ trên bản hiện tại, xanh trên bản vá) | Nhãn |
|---|---|---|---|---|---|
| W5-R1 | **TB** | `bot-audit.service.ts:404-428` (bot_no_reply: `m.id > lastMessageId` **và** `latest.time <= (NOW() AT TIME ZONE 'UTC') - 5 phút`); `cron.manager:54-58` (mỗi 5 phút); comment của repo `ragbot/services/bot-activity-stats.service.ts:10-12` ("`zalo_workgpt_messages.time` = giờ VN lưu như UTC") | **Cảnh báo "bot không trả lời" gần như chết.** Lý do 1: con trỏ chỉ xét tin đến sau lần sync trước, tức dưới 5 phút tuổi, mà điều kiện đòi từ 5 phút trở lên; sync sau thì con trỏ đã đi qua. Lý do 2: nếu `messages_latest.time` theo cùng quy ước với `messages.time`, thì giá trị đó lớn hơn `now()` UTC khoảng 7 giờ, nên điều kiện không bao giờ đúng. Ví dụ: khách nhắn 10:01, bot im; sync 10:05 thấy tin 4 phút tuổi nên bỏ qua; 10:10 không xét lại; màn Audit báo 0. Trong khi đó mail `business-report` đếm "Khách nhắn, bot chưa đáp" theo bảng `zalo_workgpt_conversation` (`business-report.service.ts:95-97`), nên hai nơi ra hai số khác nhau | Fixture: tin khách ở t0; chạy sync ở t0+1 phút; không có tin bot; chạy sync ở t0+10 phút → có dòng audit `bot_no_reply` | [đã đọc]; dữ liệu thật CHƯA ĐO (SQL ở mục 6) |
| W5-R2 | **TB** | `bot-audit.service.ts:449-492`: INSERT…SELECT (`:477`), rồi đọc `max(id)` (`:480-483`), rồi upsert con trỏ (`:488-492`); không có transaction, không có chặn trên `m.id <= max` | **Đồng bộ audit làm rơi tin vĩnh viễn.** Tin commit giữa lệnh INSERT và lệnh đọc `max(id)` (câu INSERT gồm 8 nhánh `LIKE`, chạy lâu), hoặc tin có id nhỏ nhưng commit muộn, đều có id nhỏ hơn con trỏ mới nên không bao giờ được xét. Mất cả nhóm `complaint`, `legal_risk`, `privacy_risk`. Không có lỗi nào bắn | Mock: chèn tin "khiếu nại" sau bước INSERT và trước bước đọc `max(id)` → lần sync sau vẫn có dòng audit cho tin đó. Sửa: đọc `max(id)` **trước**, lọc `m.id <= max`, chừa một độ trễ an toàn | [đã đọc]; số tin rơi CHƯA ĐO |
| W5-R3 | **TB** | `tenants/tenants.controller.ts:87-101` (`PUT tenants/slots/:slotId/duration`); khớp luật `tenants` (`catalog:262`) nên cần `tenants.edit`; `catalog:70, 273-274` xếp "Gia hạn bot / tăng số lượng bot" là action nhạy cảm `bots.extend`; `update-slot-duration.dto.ts:10-18` không có trần | **Lách quyền:** người chỉ có quyền sửa thông tin khách vẫn cộng được `duration=1000, period=yearly` cho mọi slot, tức gia hạn miễn phí. Không có vết (cùng lớp M17). Bảng test `master-access.test.ts:171-172` có `tenants/:customerId` và `/password`, nhưng không có route slot | `resolveRequiredPerm('PUT','tenants/slots/:slotId/duration') === 'bots.extend'` (hiện ra `tenants.edit`); DTO với `duration=1000, period='yearly'` → 400 | [đã đọc]; portal có kẹp trần không: CHƯA ĐO |
| W5-R4 | **TB** | `bot.service.ts:260-298` (createBotShare); `bot/dto/create-bot-share.dto.ts:16-46`; quyền `bot_shares.edit` (`catalog:275-276`) | **Cấp dữ liệu chéo tenant không có người duyệt, không có vết.** Một nhân viên chia sẻ bot của tenant A cho portal tenant B với `full_access` và `export_contacts=true`. Portal B thấy mọi hội thoại và xuất được danh bạ khách của A. Không cần portal chủ đồng ý, không có người duyệt thứ hai; controller không nhận principal, webhook không gửi người làm. Nhập nhầm `customer_ids` là lộ dữ liệu khách. Phần kiểm hiện có là tốt: portal phải tồn tại, không share cho chủ, không trùng | POST share có `export_contacts=true` hoặc `full_access` → trạng thái chờ duyệt; mọi share tạo dòng audit `{ssoEmail, bot, customer_ids, mode}` | [đã đọc] |
| W5-R5 | Thấp–TB | `bot/dto/increase-bot.dto.ts:13-18` (≤ 3650 ngày) so với `bot/dto/extend-bot.dto.ts:10-19` (`duration` không trần, `period` tự do) và `tenants/dto/update-slot-duration.dto.ts:10-18` (không trần); `campaign/dto/setup-campaign-config.dto.ts:10-28` (`max_messages`, `duration` không trần, `period` tự do) | Ba cửa cấp **thời hạn trả phí** và một cửa cấp **hạn mức chiến dịch** (bảng giá có `buy_campaign`/`topup_campaign`) có ba luật biên khác nhau. Chỉ một cửa có trần. Gõ nhầm `duration=3650` với `period=monthly` là tặng 304 năm. `period` lạ đi thẳng sang portal | `ExtendBotDto{period:'abc'}` → 400; `{duration:100000}` → 400; `SetupCampaignConfigDto{max_messages:1e9}` → 400 | [đã đọc]; portal có kiểm không: CHƯA ĐO |
| W5-R6 | **TB** | `prisma/prisma.service.ts:10-11` (pool 5) + `config/database.ts:12, 18-19` (pool 5, comment "Database limit: 9 connections"), cộng `ragbot/pipeline/executors/db-query.executor.ts:74-75` (pool 3, URL chỉ đọc); `fbcheck-backfill.handler.ts:16-20` tạo thêm một `RagbotClient` riêng ngoài singleton `ragbot-prisma.service.ts:9`; `tenants.service.ts:68-88` chạy tới 3 × 100 truy vấn song song mỗi trang | **Trần cứng tự vượt:** 2 pool × 5 = 10 kết nối vào DB chính, trong khi chính code ghi trần là 9. Lúc tải cao, Postgres từ chối kết nối, hoặc Prisma báo P2024 sau 10 giây chờ, và cả màn admin lẫn đường chat dùng `mainDb` đều ra 500. Một trang `GET tenants?limit=100` đủ làm cạn pool | Đo: `SHOW max_connections;` `SELECT rolconnlimit FROM pg_roles WHERE rolname=current_user;` và `SELECT count(*) FROM pg_stat_activity WHERE usename=current_user;` lúc tải. Test tĩnh: chỉ có một `PrismaClient` cho mỗi URL | [đã đọc]; trần thật CHƯA ĐO |
| W5-R7 | Thấp–TB | `fbcheck-backfill.handler.ts:131-140` (`axios.patch(...).catch(() => undefined)`, `axios.put(...).catch(() => undefined)`, rồi `status='done'`) | Tra được SĐT nhưng ghi lead ABMS hay hồ sơ api.workgpt lỗi: dòng vẫn thành `done`, không thử lại, không có bộ đếm lỗi. Lead trong CRM thiếu SĐT mà không ai biết (C0.5) | Mock `axios.patch` reject → dòng không thành `done`; kết quả cron có `sync_failed > 0` | [đã đọc] |
| W5-R8 | Thấp–TB | `extension-expiry.handler.ts:11, 17-20` (`success: !d.failed`); so với `fbcheck-backfill.handler.ts:26` | Base URL sai (ví dụ trang HTML trả 200) hoặc body khác dạng → "0 tới hạn, tắt 0", cron báo xanh, **tiện ích hết hạn vẫn chạy**, tức rò doanh thu âm thầm. Cùng một api có hai tên env với hai mặc định: `WORKGPT_API_BASE` = `http://127.0.0.1:3001/ai`, còn `WORKGPT_API_URL` = `https://api.workgpt.ai` (mặc định trỏ prod) | Mock trả 200 với body `"<html>"` → `success=false`; thiếu cả hai env → khởi động báo lỗi | [đã đọc] |
| W5-R9 | Thấp–TB | `bot-audit.constants.ts:5-85` + `LOWER(m.content) LIKE '%kw%'` (`bot-audit.service.ts:351-356`); mức nghiêm trọng (`:32-43`) | Từ khoá được so như **chuỗi con**: `'kiện'` (`:44`) khớp "điều kiện", "sự kiện", "linh kiện", "kiện hàng"; `'bỏ'` (`:38`) khớp "bỏ giỏ", "bỏ qua"; `'hợp đồng'`, `'hotline'`, `'tổng đài'`, `'bảo mật'` (`:52, 81-82, 59`) là chữ thường gặp trong chat bán hàng. Mặc định đếm cả tháng, và đếm trên 20 là `critical`, nên gần như luôn đỏ, mất tín hiệu. Không chuẩn hoá NFC; `LOWER` phụ thuộc locale DB (W2 N5) | "cho em hỏi điều kiện bảo hành" → không vào `legal_risk`; "KHIẾU NẠI" viết hoa → vào `complaint`; tin dạng NFD → vẫn khớp | [đã đọc]; tỉ lệ khớp nhầm CHƯA ĐO |
| W5-R10 | Thấp | `bot-audit.repository.ts:268-356` (tin đích lấy theo `id`, không lọc bot hay khách: `:275-278, 312-321`); route `bot-audit` → `audit.view` (`catalog:293`); màn tin nhắn cần `messages.view` (`catalog:80, 271, 283`) | Người chỉ có `audit.view` truyền `message_id` hay bộ `(row_bot_id, bot_uid, user_id)` bất kỳ là đọc được tin đích cùng 19 tin quanh nó của mọi hội thoại. Lặp theo thời gian là đọc hết. Đây là lách quyền giữa hai màn trong P1, không phải giữa các tenant | `context` với `message_id` không thuộc cặp `(bot_uid, user_id)` → 404; hoặc route này đòi thêm `messages.view` | [đã đọc] |
| W5-R11 | Thấp | `bot-audit.repository.ts:30-44` (cùng mẫu ở `:124-138, 171-185`) | Có `tenantId` thì nhánh `botIds` bỏ mất `row_bot_id`. Lọc theo tenant + một bot ra số của **cả tenant** | stats với `tenantId` + `row_bot_id` → chỉ đếm bot đó | [đã đọc] |
| W5-R12 | Thấp–TB | `system-workflow.controller.ts:110-114` (summary ghi "bỏ qua secret, chạy được khi đang tắt") → `system-workflow.service.ts:263-271` gọi cùng `execute` với `secrets` thật | "Chạy thử" workflow hệ thống chạy thật: node `webhook` và `google_sheets_*` bắn thật, dùng secret thật (ví dụ PayOS). Không có `needConfirm` như `step-test-run`. Cùng lớp M12 nhưng ở module khác | Test-run sơ đồ có webhook POST → trả `needConfirm`, axios không bị gọi | [đã đọc] |
| W5-R13 | Thấp | `auth.repository.ts:11-17` (`findFirst` theo mail hoặc phone, không lọc `deleted`, không `orderBy`); `auth.service.ts:51-69` (đường mật khẩu không kiểm `deleted`, trong khi đường SSO có kiểm ở `:142`); thông báo `:54` / `:61` / `:67-68` | Khi bật `MASTER_PASSWORD_LOGIN=1`: (a) tài khoản ADMIN đã xoá mềm vẫn đăng nhập được; (b) ba thông báo khác nhau ("không tồn tại" / "sai mật khẩu" / "Admin access required"), mà bảng này chứa **cả tài khoản tenant**, nên master thành máy dò tài khoản và kiểm mật khẩu tenant. Có giới hạn 5 lần / 15 phút / IP (W3); dùng nhiều IP thì lách được | ADMIN `deleted=true` → 401; mật khẩu đúng của tenant → cùng thông báo với mật khẩu sai | [đã đọc]; bật hay tắt trên prod: CHƯA ĐO |
| W5-R14 | Thấp | `master-access.service.ts:147, 177` (đọc danh sách owner ngoài transaction; transaction chỉ bọc lệnh ghi ở `:151-162, 180-186`); `master-access.util.ts:63-68` | Check-then-act: hai owner hạ quyền nhau cùng lúc thì cả hai lệnh đều qua, còn 0 owner. Khi đó chỉ còn đường env fallback lúc DB lỗi | Hai upsert hạ owner chạy song song → đúng 1 lệnh bị từ chối | [đã đọc] |
| W5-R15 | Thấp | `utils/validation.ts` (0 import; `isChannelType` dùng `'zalo-oa'`, hằng chuẩn là `'zalo_oa'` ở `constants/channel-types.ts:11`); `utils/jwt.ts` (0 import; `decodeToken` không verify, `:116`); `cron.types.ts:70-127` (hằng và hàm không dùng); `types/express.d.ts` rỗng; `bot.repository.ts:1004-1025, 1068-1180` + `bot.service.ts:566, 700-708` (bản sao của dashboard, không route nào gọi); `getTotalTokensByCustomerId` cộng cả bot được share | Bẫy: ai đó import `isChannelType` thì `zalo_oa` bị từ chối; ai đó dùng `decodeToken` để phân quyền là tin token không có chữ ký. **Nhắc, không xoá** | grep import ra 0 (đã chạy) | [đã đọc] |
| W5-R16 | Thấp | `utils/logger.ts:32-42` (`appendFileSync`, không dọn tệp cũ); `fbcheck-backfill.handler.ts:126, 148` (log tên khách) | Khi có bão lỗi (DB chết), mỗi request ghi đĩa đồng bộ, chặn event loop; tệp log theo ngày tích mãi không dọn. Tên khách nằm trong log (cùng lớp M8 và W4 R14). Thư mục `logs/` của bản chép rỗng, nên dung lượng trên prod CHƯA ĐO | Log lỗi chạy bất đồng bộ; tệp quá N ngày bị dọn; log không chứa `name` của khách | [đã đọc] |
| W5-R17 | Thấp | `execution-log-cleanup.handler.ts:11, 13, 40-54`; `cron.types.ts:74`; lịch 02:00 (`cron.manager:75-79`) | Vết theo lượt (`bot_execution_logs`) chỉ giữ **14 ngày**, nên tranh chấp cũ hơn không tra được (C0.6). Run workflow "treo" chỉ được đóng lúc 02:00, nên có thể hiện "đang chạy" tới 24 giờ; run thật dài hơn 30 phút bị đánh lỗi nhầm | Retention theo cấu hình có ghi lại; run còn heartbeat thì không bị đóng | [đã đọc] |

### 3.2 Mới nghi (kèm cách kiểm)

| # | Mức nếu đúng | file:line | Giả thuyết | Cách kiểm |
|---|---|---|---|---|
| W5-N1 | **TB** | `tenants.service.ts:166-181`; `tenants/dto/update-customer.dto.ts`; test `master-access.test.ts:172` (`PUT tenants/:customerId` → `tenants.edit`); action riêng `tenants.password` (`catalog:64, 265`) | Người có `tenants.edit` đổi được **email/SĐT đăng nhập** của khách. Nếu portal có "quên mật khẩu" qua email hay SĐT, thì đó là chiếm tài khoản tenant, lách action `tenants.password` | Đọc luồng quên mật khẩu của portal (repo api.workgpt, không có trong thư mục audit); hoặc thử trên staging với tài khoản test |
| W5-N2 | **TB** | `tenants.service.ts:238-259` (`feature` vắng thì gửi `[]`); `bot.service.ts:394` (gửi **chuỗi đơn** `'care_notification'`); `webhook.service.ts:422-434` (`POST customer/feature {phone, feature}`) | Hai nơi gọi cùng endpoint với hai dạng dữ liệu. Nếu portal **ghi đè** danh sách: bật báo cáo tương tác sẽ xoá `sla`/`funnel`/`audit`; gọi update-features mà thiếu `feature` sẽ xoá hết. Nếu portal **cộng thêm**: màn update-features không gỡ được feature nào | Đọc handler `customer/feature` ở portal; staging: khách có `["sla","audit"]`, bật interaction report, rồi đọc lại `zalo_workgpt_customer_features.feature` |
| W5-N3 | Thấp–TB | `prisma/schema.prisma:278` (`phone VarChar(15)`, không `@unique`); `tenants.repository.ts:197-202`; `bot.repository.ts:880-889`; `create-max-request.dto.ts`, `delete-max-request.dto.ts` | Feature, hạn mức request và báo cáo tương tác đều định danh tenant bằng **SĐT**; `findFirst` không `orderBy`; portal tự resolve theo SĐT. SĐT trùng thì feature hay hạn mức rơi vào khách khác | `SELECT phone, count(*) FROM zalo_workgpt_customer WHERE coalesce(deleted,false)=false AND coalesce(phone,'')<>'' GROUP BY phone HAVING count(*)>1;` |
| W5-N4 | Thấp | `fixed-window-counter.ts:15, 22-37`; `system-workflow.service.ts:372-377`; `workflow-hook.controller.ts:56` (`clientIp`) | Có trên 5.000 khoá còn sống thì **mỗi lượt** đều quét O(n). Giới hạn theo IP chặn khoảng 601 khoá mỗi IP mỗi phút, nên cần từ 9 IP trở lên, hoặc IP giả qua header nếu `clientIp` tin header, thì CPU tăng theo số IP | Đọc `clientIp` (`admin-ip.guard.ts`) và cấu hình nginx (có ghi đè `X-Real-IP` không); benchmark `hit()` với 50.000 khoá |
| W5-N5 | Thấp | `bot-audit.service.ts:58-63, 90-94` (`new Date(y, m, 1)` theo giờ máy); cột `time` lưu "giờ VN như UTC" (comment `bot-activity-stats.service.ts:10-12`) | Thống kê audit lệch 7 giờ ở biên ngày và tháng nếu `TZ` của máy là `Asia/Ho_Chi_Minh`; tình cờ đúng nếu `TZ=UTC`. Đây là **bằng chứng mới** cho W4 R9: lệch do quy ước lưu, không chỉ do giờ máy | `cat /proc/<pid>/environ \| tr '\0' '\n' \| grep ^TZ` trên prod; so `max(time)` với `now()` trong `zalo_workgpt_messages` |

### 3.3 Xác nhận hoặc bác lỗi đã biết

| Lỗi đã biết | Kết quả ở lát này | Bằng chứng |
|---|---|---|
| (lớp) "Lọc tenant rỗng thành không lọc" | **Bác** ở các đường đã đọc. Repository có bẫy, vì `botIds.length > 0` thì mới lọc, nhưng service đều chặn trước. Riêng `buildN8nImageConfigWhereClause` lọc đúng `in: []` | Bẫy: `bot-audit.repository.ts:30, 124, 171`; `bot.repository.ts:1193`. Chặn: `bot-audit.service.ts:113-133, 221-234`; `bot.service.ts:72-79`; `bot.repository.ts:373-380` |
| W4 R8 / D6 (`accounts[0]`, 3 định nghĩa "bot thuộc tenant") | **Xác nhận và mở rộng** sang danh sách bot chính, conv-feature, n8n-image | `bot.repository.ts:78-85, 106`; `:230-251`; `:335-356`; `:1130-1159` (bản sao không dùng) |
| W4 R18 (`deleted IS NULL` bị loại) | **Mở rộng:** `deleted: false` loại cả dòng NULL ở bước validate portal nhận share (portal có `deleted IS NULL` báo "không tồn tại"), ở tìm khách theo SĐT, và ở feature | `bot.repository.ts:598, 887`; `tenants.repository.ts:199`; schema `:289` (`deleted Boolean?`) |
| W4 R7 (dashboard nuốt lỗi, trả 0) | **Mở rộng:** `getSystemStatistics` cũng trả 0 khi lỗi | `bot.repository.ts:980-983` |
| W4 R10 (tham số NaN, ngày không hợp lệ) | **Mở rộng** | `campaign.controller.ts:57` (`Number(customerId)` không có pipe); `get-bot-audit-stats.dto.ts:13-21` + `bot-audit.service.ts:69-75` (`new Date('abc')`) |
| W4 R9 (3 cách hiểu "hôm nay") | **Mở rộng:** thêm `bot.repository.ts:932-934` và `bot-audit.service.ts:58-63`; xem W5-N5 | như cột trái |
| W4 R17 (N+1 phía admin) | **Mở rộng:** danh sách tenant | `tenants.service.ts:68-88` |
| H2 (khoá chung dùng hai chiều) | **Xác nhận:** cron gửi `RAGBOT_CHAT_API_KEY \|\| API_KEY_RAGBOT \|\| ''` làm `X-Internal-Key` | `fbcheck-backfill.handler.ts:138`; `extension-expiry.handler.ts:16` |
| L17 (endpoint ghi cứng, mặc định trỏ prod) | **Xác nhận** | `fbcheck-backfill.handler.ts:22, 26` |
| L8 / W2 R15 (cron chỉ khoá trong RAM) | **Xác nhận**; chi tiết theo từng handler ở mục 3.4 | `cron.manager:278` (`noOverlap` trong tiến trình) |
| M12 (chạy thử có tác dụng phụ thật) | **Mở rộng** sang workflow hệ thống | W5-R12 |
| D4 / E4 ("thao tác admin không có vết") | **Đính chính một phần.** Có `master_access_log` ghi trước/sau và người làm, trong cùng transaction (W3 đã ghi). `system_workflows` ghi `created_by`/`updated_by` bằng `who()` (= `ssoEmail` ở phiên SSO, `jwt-payload.interface.ts:3`). Nhưng `remove` workflow không ghi người xoá; share bot, thời hạn slot, campaign, feature, đổi email khách đều không có vết | `master-access.service.ts:151-162, 180-186`; `system-workflow.controller.ts:48, 97, 102, 105-108` |
| W4 phần `modules/message`, `dashboard`, `payment`… | 14 tệp của danh sách này nằm trong thư mục W4 đã đọc trọn. Mở lại, **không thấy gì trái W4** | mục Độ phủ |

### 3.4 Kiểm riêng các lớp lỗi được giao

**Phân quyền tenant và IDOR**

Mọi controller trong lát đều có `JwtAuthGuard + RolesGuard + @Roles('ADMIN')`, kể cả `campaign.controller.ts:26-28` và `system-workflow.controller.ts:52-53`; `master-access.controller.ts:54` có thêm `AdminIpGuard`. Đây là principal P1, nhân viên thấy mọi tenant theo thiết kế (W3), nên không có IDOR chéo tenant theo nghĩa cổ điển. Rủi ro thật nằm ở ba chỗ:
1. lách quyền giữa các màn: W5-R3, W5-R10, W5-N1;
2. một nhân viên cấp dữ liệu chéo tenant: W5-R4;
3. định danh tenant bằng SĐT không unique: W5-N3.

Chống IDOR theo path làm đúng ở hai chỗ (mục 5): `findEditableShare` và `updateInteractionReport`. Không có route nào trong lát lấy tenant từ body cho một principal tenant, vì lát này không có principal tenant.

**Cron chạy trùng** (khi có từ 2 tiến trình trở lên; số tiến trình trên prod: CHƯA ĐO; `ecosystem.config.js:10` của bản dev là `instances: 1`)

| Handler | Hai lượt chạy song song thì sao | Idempotent? |
|---|---|---|
| `bot-audit-sync` | `ON CONFLICT (message_id)` nên không trùng dòng; con trỏ ghi đè | có, nhưng vẫn dính W5-R2 |
| `fbcheck-backfill` | `SELECT … LIMIT` không giữ chỗ (`:99-105`, không có `FOR UPDATE SKIP LOCKED`), nên hai lượt tra cùng khách, PATCH ABMS hai lần, PUT api hai lần. fbcheck chạy tuần tự với timeout 90 giây (`:117`), nên nghẽn gấp đôi | **không** |
| `execution-log-cleanup` | DELETE và UPDATE lặp lại vô hại | có |
| `cost-digest`, `business-report` | hai email | **không** |
| `bot-activity-stats` | upsert theo (ngày, bot), theo comment `bot-activity-stats.service.ts:13` | có (theo comment, chưa đọc code) |
| `extension-expiry` | phía api quyết; có thể bắn Telegram hai lần | CHƯA ĐO |
| `monitoring-*`, `abms-invoice-sync` | chưa đọc service đích | CHƯA ĐO |

**Secret**
- Đọc tay đủ 94 tệp: **0 giá trị bí mật ghi cứng**. Bản quét grep tự động bị chặn (xem đầu tệp): CHƯA ĐO.
- Tên env bí mật có mặt trong lát (chỉ tên): `JWT_ACCESS_SECRET`, `JWT_REFRESH_SECRET` (`utils/jwt.ts`, code chết), `DATABASE_URL`, `FBCHECK_API_KEY`, `ABMS_LEAD_API_KEY`, `RAGBOT_CHAT_API_KEY`, `API_KEY_RAGBOT`.
- Lát này không có `|| 'default-secret'`.
- Thiếu env thì hành vi như sau:
  - thiếu `FBCHECK_API_KEY`: cron tắt (`:81`);
  - thiếu `ABMS_LEAD_API_KEY`: bỏ qua ghi ABMS (`:131`);
  - thiếu khoá nội bộ: gửi header rỗng (`:138`; `extension-expiry.handler.ts:16`), phía nhận sẽ từ chối, tức fail-closed ở phía nhận (CHƯA ĐO).
- Workflow hook che `secrets` khi ghi log request (`system-workflow.service.ts:276`, `requestForLog`).

---

## 4. Đối chiếu tier (chỉ những thành phần lát này chạm tới)

| Thành phần | Mức trong lát | Bằng chứng ngắn |
|---|---|---|
| **C0.1** Danh tính, phạm vi, hạn mức | MỘT PHẦN | **Có:** danh mục quyền theo route, fail-closed, có test hàm thuần (`catalog:382-460`); share và interaction report kiểm chủ sở hữu. **Thiếu:** lách quyền W5-R3, W5-R10, W5-N1; đường mật khẩu không kiểm `deleted` (W5-R13); cron dùng chung khoá nội bộ (H2) |
| **C0.2** Kho có phiên bản | không chạm | — |
| **C0.3** Luật nghiệp vụ bằng code + validator | MỘT PHẦN | DTO có `class-validator` ở mọi route. Nhưng ba cửa cấp thời hạn trả phí có ba luật biên khác nhau, `period` tự do, hạn mức chiến dịch không trần (W5-R5) |
| **C0.4** Lọc trước theo tenant | ĐẠT ở các đường đã đọc (cho màn admin) | lọc tenant chặn mảng rỗng (mục 3.3). Định danh theo SĐT là kẽ hở (W5-N3) |
| **C0.5** Kết thúc an toàn, không lùi âm thầm | **THIẾU** | W5-R1 (cảnh báo chết), W5-R2 (rơi tin), W5-R7 (`done` dù lỗi), W5-R8 (200 lạ coi là thành công), `getSystemStatistics` trả 0 (mục 3.3) |
| **C0.6** Vết có phiên bản | MỘT PHẦN | **Có:** `master_access_log`, `created_by` của workflow, `cron_job_runs`. **Thiếu:** share, thời hạn slot, campaign, feature, đổi email khách; vết theo lượt chỉ giữ 14 ngày (W5-R17) |
| **C0.7** Bộ đo, golden set, cổng hồi quy | THIẾU | trong 94 tệp chỉ `master-access` có test (`find src -name '*.test.ts'`: 20 tệp, 1 tệp chạm lát). Không có test cho `syncBotAuditMessages`, các cron, `bot.repository` |
| **C0.8** Pháp lý tối thiểu | MỘT PHẦN | PII (tên khách) đi ra fbcheck và vào log (W5-R16); chia sẻ dữ liệu khách cho tenant khác không có đồng ý (W5-R4) |
| **C1.1** Chuẩn hoá tiếng Việt | THIẾU (ở audit) | không NFC; `LOWER` phụ thuộc locale; so chuỗi con (W5-R9) |
| **C1.6** Định tuyến luật trước | CÓ hướng, CHẤT LƯỢNG THẤP | audit dùng luật từ khoá thay vì model (đúng thứ tự), nhưng luật thô nên báo nhầm và luôn `critical` (W5-R9) |
| **C1.7** Người duyệt hành động rủi ro cao | **THIẾU** | share `full_access` + `export_contacts`, gia hạn slot, hạn mức chiến dịch, đổi email khách: một người làm là xong (W5-R3, W5-R4, W5-R5, W5-N1) |
| C1.2–C1.5, C1.8, C2.1–C2.10 | không chạm | lát này không có truy hồi, sinh câu trả lời hay cache |

---

## 5. Mẫu làm tốt đáng nhân rộng

1. **Chống IDOR theo path cho tài nguyên con.** `findEditableShare` đòi `share.row_bot_id === rowBotId` và `share_rule === 'share'`, nên không sửa hay gỡ được dòng của bot khác hoặc dòng chủ sở hữu (`bot.service.ts:363-375`).
2. **Kiểm "thuộc khách" trước khi gọi hệ ngoài.** `updateInteractionReport` lấy danh sách bot đủ điều kiện của `customer_id` rồi từ chối uid lạ, kèm lý do trong comment (`bot.service.ts:448-493`). `updatePageContent` thì chưa làm vậy (`:421-427`): nên áp cùng mẫu.
3. **Validate hết trước khi gọi API all-or-nothing:** portal phải tồn tại, không share cho chủ, không trùng (`bot.service.ts:260-286`).
4. **Sổ phân quyền ghi trong cùng transaction với thay đổi**, có trước/sau và người làm; chặn xoá owner cuối (`master-access.service.ts:141-185`); input bị kiểm theo danh mục, quyền lạ thì từ chối (`master-access.util.ts`). Đây là khuôn có sẵn cho `admin_audit_log` mà E4 đề xuất.
5. **Service chặn "lọc rỗng"** trước khi gọi repository (`bot-audit.service.ts:113-133`; `bot.service.ts:72-79`).
6. **SQL động có tham số** bằng `Prisma.sql` / `Prisma.join` (`bot-audit.repository.ts:27-49`); `sortBy` là whitelist enum (`payment/dto/get-payments.dto.ts:51`).
7. **Cron gọi hệ ngoài có rào chắn tải:** kiểm cookie còn sống trước, lô nhỏ, trần số lần thử, có guard chống khớp nhầm, khách chưa phải lead thì không để lại dấu, throttle giữa các lời gọi (`fbcheck-backfill.handler.ts:33-39, 81-85, 112-113, 161, 172`).
8. **Dọn dẹp cô lập lỗi theo phần:** lỗi ở phần workflow không làm hỏng phần dọn log bot; run treo được đóng thành lỗi có lý do rõ (`execution-log-cleanup.handler.ts:33-57`).
9. **Rate limit đếm theo IP trước rồi mới tới key**, nên quét key ngẫu nhiên không làm bảng đếm phình; key bị cắt 100 ký tự (`system-workflow.service.ts:372-377`).
10. **Một nguồn đếm có giải thích:** quantity lấy từ `bot_slot_config`, lọc `channel_type` rác theo `CHANNEL_TYPES` (`bot.repository.ts:1027-1063`).
11. **Đổi múi giờ tường minh** (`utils/timezone.ts`); repo còn ghi rõ "bẫy timezone" của từng DB (`bot-activity-stats.service.ts:10-12`). Nên đưa quy ước này thành hằng dùng chung, vì W5-R1 và W5-N5 hỏng đúng ở chỗ này.

---

## 6. Còn CHƯA ĐO

| Mục | Vì sao cần | Lệnh hoặc cách đo (chỉ đọc) |
|---|---|---|
| W5-R1 có thật trên dữ liệu không | quyết mức của R1 | `SELECT count(*) FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category) AND time > now() - interval '30 days';` so với `SELECT count(*) FROM zalo_workgpt_messages_latest l JOIN zalo_workgpt_bot b ON b.id=l.row_bot_id WHERE l.receiver_id=b.uid AND l.sender_id<>b.uid AND l.time > now() - interval '30 days';` |
| Quy ước giờ của `messages_latest.time` | lý do 2 của R1 | `SELECT max(time), now() FROM zalo_workgpt_messages_latest;` (lệch khoảng 7 giờ nghĩa là "giờ VN như UTC") |
| W5-R2 rơi bao nhiêu tin | mức của R2 | `SELECT count(*) FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.time > now()-interval '7 days' AND m.sender_id<>b.uid AND LOWER(m.content) LIKE '%khiếu nại%' AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_audit_messages a WHERE a.message_id=m.id);` |
| Trần kết nối DB chính | W5-R6 | `SHOW max_connections;` `SELECT rolconnlimit FROM pg_roles WHERE rolname=current_user;` `SELECT count(*) FROM pg_stat_activity WHERE usename=current_user;` |
| Portal có kẹp trần thời hạn, `period` | W5-R3, W5-R5 | đọc handler `manager/…` và `bot/update/enddate` ở repo portal; hoặc log truy cập của portal |
| Ngữ nghĩa `POST customer/feature` | W5-N2 | đọc handler ở portal; staging |
| Portal có quên mật khẩu qua email/SĐT | W5-N1 | đọc repo portal |
| SĐT trùng giữa các customer | W5-N3 | SQL ở W5-N3 |
| `MASTER_PASSWORD_LOGIN` trên prod | W5-R13 | đọc `.env` prod (chỉ tên biến và có/không, không in giá trị) |
| Số tiến trình prod; `TZ` của tiến trình | mục 3.4, W5-N5 | `pm2 describe <app>`; `cat /proc/<pid>/environ \| tr '\0' '\n' \| grep ^TZ` |
| `clientIp` có tin header từ client không | W5-N4 | đọc `admin-ip.guard.ts` và cấu hình nginx |
| Quét grep tự động tìm bí mật trong 94 tệp | mục 3.4 | bị chặn trong lượt này; cần một lệnh chỉ in tên tệp và số dòng, không in giá trị |
| Tỉ lệ khớp nhầm của từ khoá audit | W5-R9 | lấy mẫu 100 dòng `legal_risk` gần nhất, đếm tay số dòng chỉ khớp "điều kiện" hay "sự kiện" |

---

## Phụ lục. Lệnh đã chạy (đều chỉ đọc)

- `cat …/danh-sach/w5b.txt`; `wc -l`: 94 tệp, 6.323 dòng.
- `cat -n` hoặc `sed -n` từng tệp trong danh sách. Một số lần `cat -n` nhiều tệp liền nhau làm số dòng cộng dồn; mọi số dòng trích trong tệp này đã được lấy lại bằng `grep -n` theo từng tệp.
- Vân tay trước và sau: `awk 'NF{print $2}' danh-sach/w5b.txt | sort | xargs sha256sum | sha256sum` (chạy trong `src/`): hai lần đều ra `bd32b61946d3e80b5941168734fd6209284d672521e15eea24dcce75ddb97415`; `find .. -type f -mmin -90` ra 0 tệp.
- Nơi gọi: `grep -rn -E "from ['\"][./]*.*/<tên>['\"]"` cho từng tệp utils và constants; `grep -rn -w <TênDto> --include=*.controller.ts --include=*.service.ts`; `grep -n Module app.module.ts`; `sed -n 20,40p cron/cron.manager.ts`; `cat -n cron/handlers/index.ts`.
- Lịch cron: `grep -n -E "Handler|schedule:|name:|enabled:" cron/cron.manager.ts`.
- Quyền: `grep -n -E "'(campaign|bots|tenants|bot-audit|messages|system-workflows)" catalog`; `grep -n -A22 'function ruleMatches' catalog`; `grep -rn -E "slots|duration|tenants/" modules/auth/access/__tests__/`.
- Model: `grep -n -i -E 'openai|anthropic|…|messages\.create'` trên 94 tệp (2 dòng khớp nhầm), và trên 5 service đích của cron.
- Schema: `grep -n -A14/-A40 '^model <tên>' prisma/schema.prisma` cho `messages_latest`, `audit_messages`, `max_messages_id`, `messages`, `customer`, `account_and_bot`.
- Pool: `grep -rn -E 'new PrismaClient\(|new RagbotClient\(|connection_limit' --include=*.ts src`.
- Test: `find src -name '*.test.ts' -o -name '*.spec.ts'`: 20 tệp; lọc theo các module của lát: 1 tệp (`master-access.test.ts`).
- Bị chặn: một lệnh grep tìm chuỗi giống khoá bí mật trong 94 tệp (bộ phân loại quyền từ chối; không tìm cách lách).

đã mở 94/94 tệp
