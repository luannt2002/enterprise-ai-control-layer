# R3c — ragbot: phần còn lại của `interfaces/` (route HTTP, middleware, worker phụ)

- Bản đọc: `/home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src`. Mọi đường dẫn bên dưới tính từ `src/ragbot/` nếu không ghi khác.
- Danh sách: `ghi-chu-goc-20261123/danh-sach/r3c.txt`, gồm 54 tệp và 12.562 dòng (`wc -l`). Đã mở đủ 54/54 tệp, đọc hết thân.
- Chỉ đọc: không chạy Python, không chạy test. Nhãn dùng trong tệp:
  - **[đã đọc]**: đã mở đúng dòng được dẫn;
  - **[mới nghi]**: suy ra từ code đã đọc nhưng chưa chạy; luôn kèm cách kiểm;
  - **CHƯA ĐO**: phụ thuộc DB, env hoặc gateway thật.
- Đã đọc trước để không lặp lại: mục 0, 3, 5 của `PHAN-TICH-SAU-2-DU-AN-20261123.md`; lướt `r1-ingest.md`, `r2-query.md`; khung tier `~/application/notes/ai-doanh-nghiep-tier-dac-ta.md`.
- Ngoài danh sách, có mở một số tệp để kết luận cho đúng (không tính vào 54): `interfaces/http/router.py`; `interfaces/http/middlewares/tenant_context.py` (dòng 40-200, 360-507); `interfaces/http/middlewares/rbac.py`; `shared/rbac.py`; migration `alembic/versions/20260710_seed_module_permissions_rbac.py` và `20260710_elevate_ai_mutate_super_admin.py`; `scripts/chat_async_worker.py` (dòng 1-206). Phụ lục B liệt kê thêm.
- Sự cố quy trình, ghi để minh bạch: giữa lượt, tôi lỡ ghi 2 tệp tạm `seed_perms.txt` và `used_perms.txt` vào scratchpad của phiên (ngoài repo), trái luật "đúng một tệp". Đã xoá đúng 2 tệp đó ngay sau đó (`ls … | grep -c perms` ra 0) rồi làm lại phép so bằng pipe. Không có tệp nào trong bản chép bị đụng: `find src -newer danh-sach/r3c.txt -type f` ra 0 tệp.

Lệnh tái lập tiêu biểu (đều chỉ đọc), chạy trong `ragbot/src/ragbot`:
```
sed -n 47,52p interfaces/http/middlewares/tenant_context.py   # /health/models là public path
sed -n 92,103p interfaces/http/middlewares/tenant_context.py  # public path → role="system"
sed -n 17,31p shared/rbac.py                                  # "system": 100
sed -n 458,462p interfaces/http/routes/health_models.py       # cổng 80, luôn qua
sed -n 495,641p interfaces/http/app.py                        # thứ tự add_middleware
grep -rn 'bot_identity' --include=*.py . | grep -v bot_rate_limit.py   # 0 dòng: không route nào đặt
comm -13 <(sed -n 62,116p ../../alembic/versions/20260710_seed_module_permissions_rbac.py | grep '("' | sed 's/[ ()"]//g' | awk -F, '{print $1":"$2}' | sort) \
         <( { grep -rhoE 'require_permission(_dep)?\((request, )?"[a-z_]+", "[a-z_]+"' . | sed -E 's/.*"([a-z_]+)", "([a-z_]+)"$/\1:\2/'; \
              grep -hoE 'require_permission_dep\(_AI, "[a-z_]+"' interfaces/http/routes/admin_ai.py | sed -E 's/.*"([a-z_]+)"$/ai:\1/'; } | sort -u)
# → ai:provider_add_key, bot:create, bot:delete, bot:update (code dùng nhưng seed không có)
```

---

## 0. Tóm tắt: 6 phát hiện mới nặng nhất (chi tiết ở mục 3)

1. **`/health/models` mở cho người lạ và tốn tiền thật** (R3C-01, Cao) [đã đọc].
   - Đường này nằm trong `_PUBLIC_PATHS`, và public path được gán `role="system"`, tức mức 100. Vì vậy cổng `require_min_level(80)` ở `health_models.py:461` luôn qua.
   - Một GET không token sẽ lộ tên model, nhà cung cấp và số bot. Nó cũng gọi thật embedding, rerank và LLM cho mọi model đang bật, rồi trả chuỗi exception về.
   - Cả ba lớp giới hạn (IP, sliding, anti-abuse) đều miễn cho `/health`, nên không có trần số lần gọi.
   - Chính test của dự án gọi không token và khẳng định 200 (`tests/unit/test_health_models_endpoint.py:133-140`).
2. **Public path = mức 100, cho mọi method** (R3C-02, Cao) [đã đọc].
   - Danh sách public so khớp đúng chuỗi path mà không xét method. Ví dụ `DELETE /api/ragbot/test/tokens/self` rơi vào nhánh public, nên `revoke_token` (chỉ dành cho owner) chạy được mà không cần token.
   - Đây là gốc của R3C-01. Mọi handler gắn vào một public path trong tương lai sẽ chạy với quyền super admin.
3. **Ba lớp "theo tenant" không bao giờ chạy, vì sai thứ tự middleware** (R3C-03, TB–Cao) [đã đọc].
   - Ba lớp là `BotRateLimitMiddleware`, `SourceRateLimitMiddleware` và `CORSPerTenantMiddleware`. Chúng được thêm sau `TenantContextMiddleware`, nên bọc ngoài và chạy TRƯỚC nó, trong khi docstring của chúng khẳng định điều ngược lại.
   - Hệ quả: rate limit theo 4-key và theo source không bao giờ bắn; whitelist CORS theo tenant không bao giờ được tra; endpoint `rate-limits/inspect` báo cho đối tác bộ đếm luôn bằng 0.
   - Test tích hợp CORS dựng thứ tự ngược với `create_app` mà vẫn ghi là "khớp" (`tests/integration/test_cors_per_tenant_enforce.py:131-152`).
4. **Bộ route `/api/ragbot/test/*` là đường quản trị bot không có RBAC** (R3C-04, Cao nếu ra được từ ngoài; gateway CHƯA ĐO) [đã đọc]. Bất kỳ token nào của tenant (mức viewer là 10) đều làm được:
   - tạo bot, sửa bot (gồm `system_prompt`, `plan_limits`, `callback_url`);
   - **xoá cứng bot**: FK `ON DELETE CASCADE` kéo theo `request_logs` và `messages`, dù comment khai là "giữ nguyên lịch sử chi phí"; không có dòng audit nào;
   - đọc toàn bộ chunk của kho (`chunking-info`, không trần);
   - xoá sạch tài liệu bot demo (`reinit-bots`).

   Trong khi đó, route chính tắc `admin/bots` lại 403 với mọi người, vì `bot:create/update/delete` chưa được seed (R3C-09).
5. **SSRF mới, không cần quyền gì ngoài một token** (R3C-05, TB–Cao) [đã đọc]. `POST /api/ragbot/test/validate-link` gọi ra ngoài theo URL của người dùng. Bộ kiểm chỉ so chuỗi con (`"goo.gl/" in url`, `"google.com" in hostname`), còn client bật `follow_redirects=True`. Kết quả là blind SSRF có oracle ok, private hoặc error.
6. **Kênh cảnh báo dùng chung toàn nền tảng sửa được bằng quyền mức 60** (R3C-06, TB) [đã đọc]. Mức 60 gồm cả token service của đối tác và admin của tenant bất kỳ.
   - Người sửa có thể đổi webhook nhận alert của mọi tenant sang máy của mình, hoặc tắt hẳn alert.
   - Nút `test` bắn POST tới URL tuỳ ý, không chặn IP nội bộ.
   - Không ghi `audit_log`.

Thêm hai lỗi "hỏng âm thầm" cũng đáng chú ý:
- GDPR erase ghi audit "đã scrub N dòng `request_logs`" trong khi hàm scrub chỉ đếm (R3C-07).
- `/test/chat-async` gửi khoá `question` mà worker lại đọc `query`, nên pipeline chạy trên câu rỗng; `callback_url` được nhận nhưng không ai gửi (R3C-08).

---

## 1. Bảng route và handler

Quy ước: `BASE = /api/ragbot` (`config/settings.py:92`). Mức quyền lấy từ `shared/rbac.py:17-31`:
- 100: `super_admin`, `owner`, `system`;
- 80: `tenant`;
- 60: `admin`, `service`;
- 40: `operator`;
- 20: `user`;
- 10: `viewer`.

Mức của các quyền `module:permission` lấy từ seed `20260710_seed_module_permissions_rbac.py:62-116`, sau khi đã áp `20260710_elevate_ai_mutate_super_admin.py:39-59` (migration này chạy sau seed: `down_revision = "seed_module_perms_rbac_260710"`).

"Tenant lấy từ đâu" luôn là `request.state.record_tenant_id`, do `TenantContextMiddleware` lấy từ JWT, trừ khi ghi khác.
- Token service có role `owner` hoặc `super_admin` mà không có claim tenant được gán UUID 0 (`tenant_context.py:377-379`).
- Đường public không có tenant.

### 1.1 Đường public (không qua xác thực, `role="system"` = 100)

| method + path | xác thực/quyền (file:line) | tenant | làm gì | đã mở |
|---|---|---|---|---|
| GET `/health` | public (`tenant_context.py:49`) | — | ping PG, Redis; trả `pool_stats`, version, tình trạng embedded worker; luôn 200 (`health.py:133-189`) | ✔ |
| GET `/health/models` | public (`tenant_context.py:50`); `require_min_level(80)` ở `health_models.py:460-461` **luôn qua** | — (SQL không lọc tenant, `:91-114`) | probe thật mọi embedding, rerank và LLM đang bật (`:505-559`) | ✔ |
| GET `/metrics` | public (`tenant_context.py:51`); chỉ đòi Bearer khi có env `RAGBOT_METRICS_AUTH_TOKEN` (`app.py:672-687`) | — | Prometheus | ✔ |
| GET `/favicon.ico` | public | — | trả tệp hoặc 204 (`app.py:656-660`) | ✔ |
| GET/POST/HEAD 7 honeypot (`/wp-admin`, `/.env`, …) | public (`tenant_context.py:60`) | — | log, thêm IP vào set suspicious, trả 404 (`honeypot.py:72-98`) | ✔ |
| GET `/demo-ragbot`, `/demo-ragbot/reupload`, `/demo-ragbot/bot/{bot}/{ch}`, `/demo-ragbot/admin`; GET `/test-chat.html`, `/ragbot` | public theo tiền tố (`tenant_context.py:94`); riêng `/test-chat.html` và `/ragbot` không public, cần token hợp lệ | — | trả HTML tĩnh (`pages.py:36-96`) | ✔ |
| GET `BASE/test/tokens/self` | public (`tenant_context.py:96`); cờ `RAGBOT_DEV_TOKEN_ENABLED` mặc định False (`_04_jwt_auth.py:7`), chỉ loopback (`pages.py:119-134`) | env `RAGBOT_DEV_TOKEN_TENANT_ID` | mint token **role owner, `rate_limit_value=0`**, cache 5 phút ở `ragbot:self_token` (`pages.py:175-191`) | ✔ |
| **DELETE `BASE/test/tokens/self`** | public, vì khớp đúng chuỗi path ở `tenant_context.py:96` mà không xét method; `_require_owner` qua nhờ role system (`token_routes.py:92-117`) | — | thu hồi token tên `self`, ghi audit với actor `unknown` | ✔ |

### 1.2 Chat, job, feedback, CRM, phân tích

| method + path | xác thực/quyền | tenant | làm gì | đã mở |
|---|---|---|---|---|
| GET `BASE/jobs/{job_id}` | chỉ JWT, không RBAC (`jobs.py:16-22`) | JWT; use case lọc theo tenant | trạng thái job | ✔ |
| POST `BASE/feedback/thumbs` | `chat:feedback` = 10 (`feedback.py:91`) | JWT + tra 4-key (`:110-121`) | ghi `message_feedback`; `message_id` không kiểm, không khử trùng | ✔ |
| GET `BASE/crm/analytics/{tokens,latency,nodes,top-questions,quality}`, `BASE/crm/budget/status` | `require_min_level(60)`; nhánh không có tenant đòi 100 (`crm.py:43-61`) | JWT; nhánh "liên tenant" không bao giờ tới được, vì middleware không để tenant là None | đọc phân tích | ✔ |
| GET `BASE/admin/analytics/bots/{pass-rate,cost,latency}`, `…/{record_bot_id}/drift`, `…/{record_bot_id}/feedback`, `BASE/admin/analytics/usage` | mức 60 hard-code (`admin_analytics.py:52, 69-79`) | JWT | đọc phân tích theo tenant | ✔ |
| GET `BASE/admin/admin/analytics/all-tenants` (prefix bị lặp: `router.py:79` cộng `:410`) | 100 (`:432`) | — | gộp liên tenant qua session RLS (xem R3C-15) | ✔ |
| GET `BASE/admin/analytics/workspace-aggregate` | 60; target khác tenant đòi 100 (`:82-112`) | JWT, hoặc query param khi là super admin | gộp theo workspace | ✔ |
| GET `BASE/admin/metrics/{overview,by-model,top-questions}` | `system:metrics_*` = 60 (`admin_metrics.py:26-81`) | JWT | đọc `request_logs` | ✔ |
| GET `BASE/admin/metrics/steps`, `/metrics/active-models` | 60 (`:84-109`) | JWT; `active-models` là toàn cục | — | ✔ |
| GET `BASE/admin/metrics/usage/timeseries` | 60; `scope=all` đòi 100 (`:130-131`) | JWT | `token_ledger`, cột group by lấy từ whitelist | ✔ |
| GET `BASE/admin/audit/messages/{message_id}` | `admin:audit_message_read` = 60 (`admin_audit.py:32-53`) | JWT | đọc `request_logs`, `steps`, `invocations` | ✔ |
| GET `BASE/admin/audit/{overview,query-detail,verify}` | 60 (`:56-138`) | JWT | tổng hợp; kiểm lại chuỗi hash `audit_log` | ✔ |
| GET `BASE/admin/bots/{bot_id}/refuse_suggestions` | 60 (`admin_refuse_suggestions.py:48-63`) | JWT | **SQL dùng cột không tồn tại, nên 500** (R3C-09b) | ✔ |
| GET `BASE/admin/bots/{bot_id}/faq_candidates` | 60 (`:135-139`) | JWT | embed mọi câu bị từ chối trong cửa sổ (tối đa 365 ngày), gom cụm | ✔ |
| GET `BASE/admin/rate-limits/inspect` | 60 (`admin_rate_limits.py:51-56`) | JWT | đọc bộ đếm của bot RL, **luôn 0** (R3C-03) | ✔ |
| GET `BASE/admin/documents/{id}/debug-view` | 60 cộng kiểm tenant sở hữu tài liệu, trả 404 đồng nhất (`admin_documents_debug.py:51-93`) | JWT | trả bản markdown đã parse | ✔ |

### 1.3 Quản trị nền tảng (`BASE/admin/...`)

| method + path | xác thực/quyền | tenant | làm gì | đã mở |
|---|---|---|---|---|
| GET `/ai/providers`, GET `/ai/providers/{id}/keys` | `ai:provider_read` = 60 (`admin_ai.py:76, 205`) | — (toàn cục) | liệt kê; key chỉ trả fingerprint | ✔ |
| POST, PATCH, DELETE `/ai/providers…`; POST `/ai/providers/{id}/rotate-key` | đã nâng lên 100 | JWT, chỉ để ghi audit | sửa provider và key dùng chung | ✔ |
| POST `/ai/providers/{id}/test` | `provider_test` = 60 (`:144-154`) | — | GET tới `healthcheck_url` trong metadata provider | ✔ |
| POST `/ai/providers/{id}/keys`, POST `…/keys/{key_id}/verify` | `ai:provider_add_key` **chưa seed, nên 403 với mọi người** (`:182, 222`; `rbac.py:143-146`) | — | thêm hoặc kiểm key: route chết | ✔ |
| GET `/ai/models` | `model_read` = 20 | — | liệt kê | ✔ |
| POST, PATCH, DELETE `/ai/models…` | 100 | — | — | ✔ |
| GET `/bots/{bot_id}/bindings`, GET `/bots/{bot_id}/audit-log` | 60 | JWT | liệt kê | ✔ |
| POST `/bots/{bot_id}/bindings` | `binding_create` = 80; **không kiểm bot có thuộc tenant không** (`:337-365`; `ai_config_service.py:669-675`) | JWT | ghi binding; luồng đọc chỉ lấy binding cùng tenant nên vô hại (`ai_config_repository.py:350-365`) | ✔ |
| PATCH, DELETE `/bots/{bot_id}/bindings/{binding_id}` | 80 cộng `require_binding_ownership` (`_resource_ownership.py:22-44`) | JWT | — | ✔ |
| POST `/ai/cache/reload`, GET `/ai/cache/status` | 60 | — (toàn cục) | nạp lại cache resolver của mọi tenant | ✔ |
| GET `/ai/models/{id}/effective-config?bot_id=` | 60 | `None`, nên chỉ thấy binding toàn cục (`model_resolver/service.py:569-571`) | xem trước cấu hình | ✔ |
| POST `/ai/models/{id}/capability` | `policy:capability_upsert` = 80 (`admin_policy.py:52-79`) | — (bảng toàn cục) | sửa capability của model dùng chung; không có audit (R3C-13) | ✔ |
| GET `/ai/models/{id}/capability`, GET `/policies` | 80 (`:82-101`) | JWT | đọc | ✔ |
| POST `/policies` | `policy_upsert` = 80 | JWT; `bot_id` trong body không kiểm | chỉ ảnh hưởng chuỗi `routing_reason` (`chat_worker/pipeline.py:365-375`) | ✔ |
| POST, PATCH, DELETE `/bots…`; POST `/bots/{uuid}/purge` | `bot:create/update/delete` **chưa seed, nên 403** (`admin_bots.py:58-155`) | JWT; super admin không lọc | CRUD bot chính tắc: chết | ✔ |
| GET `/bots`, GET `/bots/{uuid}/effective-prompt` | `bot:list` = 60 (cộng mức 80 cho effective-prompt) | JWT | liệt kê; xem prompt cuối cùng | ✔ |
| GET `/bots/cache/status`, POST `/bots/cache/reload` | 60 cộng mức 80 (`:236-254`) | — (toàn cục) | cache registry của mọi tenant | ✔ |
| DELETE `/gdpr/erase/message/{id}`, `/gdpr/erase/conversation/{id}` | 80 (`admin_gdpr.py:28-29`) | JWT | xoá `messages.content`; "scrub" `request_logs` chỉ là COUNT (R3C-07) | ✔ |
| GET `/tenants/{id}/policy` | `tenant:policy_read` = 80; chỉ đọc tenant của mình, sai thì 404 (`admin_tenant_policy.py:46-83`) | JWT | đọc rate limit và token cap | ✔ |
| PATCH `/tenants/{id}/policy` | `tenant:policy_update` = 100 | path | sửa, có audit và xoá cache | ✔ |
| POST, GET, PATCH, DELETE `/tenants…` | 100 (`admin_tenants.py:73-75`) | path là tenant đích | CRUD tenant, có audit | ✔ |
| GET, PATCH, DELETE `/notify-channel`; POST `/notify-channel/test` | **60** (`admin_notify.py:35-37`) | — (`system_config` toàn cục) | sửa hoặc xoá webhook alert dùng chung, bắn thử (R3C-06) | ✔ |
| POST `/webhooks/{id}/rotate-secret`, GET `/webhooks/{id}/secret-versions` | 80; khác tenant thì 403, không có thì 404 (`admin_webhooks.py:114-233`) | JWT, so với chủ sở hữu thật | xoay secret; audit cùng transaction | ✔ |

### 1.4 Bộ harness `BASE/test/*` (mount trong app production: `router.py:101, 105`; không có `dependencies` cấp router: `test_chat/__init__.py:99-106`)

| method + path | xác thực/quyền | tenant | làm gì | đã mở |
|---|---|---|---|---|
| GET `/test/bots` | **chỉ JWT** (`bot_admin_routes.py:52-145`) | JWT; UUID 0 thì thấy mọi tenant | liệt kê bot kèm `system_prompt`, `plan_limits` | ✔ |
| POST `/test/bots` | **chỉ JWT**; không có tenant thì đòi owner (`:159-162`); cờ bypass đòi 80 (`:297-308`) | JWT | tạo bot; **xoá cứng bot cũ đã soft-delete cùng 4-key** (`:204-208`) | ✔ |
| PATCH `/test/bots/{uuid}` | **chỉ JWT**; cờ bypass đòi 80 (`:385-392`) | `get_by_id(scope)` | sửa `system_prompt`, `plan_limits`, `callback_url`…; có audit chuỗi | ✔ |
| **DELETE `/test/bots/{uuid}`** | **chỉ JWT** (`:479-543`) | `get_by_id(scope)` | xoá tài liệu, chunk, cache, history; `DELETE FROM bots`, cascade sang `request_logs` và `messages`; **không audit** | ✔ |
| GET `/test/bots/{bot}/{ch}/callback-format` | chỉ JWT | — | trả hằng | ✔ |
| PUT `/test/bots/{bot}/{ch}/max-history` | owner (`:562`) | JWT | sửa và cắt lịch sử | ✔ |
| GET `/test/bots/{bot}/{ch}/chunking-info` | **chỉ JWT** (`:619-835`) | `_find_bot_uuid` theo JWT | dump mọi chunk (1.500 ký tự mỗi chunk); `max_chunks_per_doc` không có trần | ✔ |
| GET, PATCH `/test/bots/{uuid}/vocabulary` | owner (`:844, 868`) | JWT | đọc hoặc gộp từ vựng | ✔ |
| GET `/test/bots/{bot}/{ch}/audit` | 60 (`bot_insights_routes.py:59`) | JWT | thống kê bằng temp table | ✔ |
| GET `/test/bots/{bot}/{ch}/generate-test-questions` | owner (`:230`) | JWT | **gọi LLM** để sinh golden set, ghi vào `src/golden_set/` | ✔ |
| GET `/test/bots/{bot}/{ch}/quality-dashboard` | owner (`:569`) | — (tệp trên đĩa) | đọc `results_*.json` | ✔ |
| GET `/test/seed-sources` | chỉ JWT (`monitoring_routes.py:45-52`) | — | trả `tests/scenarios/bot_sources.json` | ✔ |
| POST `/test/reinit-bots` | **chỉ JWT** (`:55-97`) | `_find_bot_uuid` theo JWT | `DELETE` tài liệu và chunk thô, rồi nạp lại 9 URL | ✔ |
| POST `/test/validate-link` | **chỉ JWT** (`:100-109`) | — | gọi HTTP ra ngoài theo URL của người dùng (R3C-05) | ✔ |
| GET `/test/monitoring` | owner (`:129`) | — | đọc `monitoring_log` liên tenant | ✔ |
| GET `/test/admin/config`; PUT `/test/admin/config/{key}` | owner (`admin_routes.py:26-71`) | — | đọc mọi `system_config` (gồm secret); ghi khoá tuỳ ý | ✔ |
| GET, PUT, DELETE `/test/admin/api-keys…` | owner (`:74-219`) | — | key được mã hoá; chỉ trả fingerprint | ✔ |
| GET `/test/admin/redis/keys`, `/test/admin/redis/key/{path}` | owner (`:222-282`) | — | `KEYS ragbot:*`; đọc khoá bất kỳ | ✔ |
| GET `/test/admin/models` | owner | — | liệt kê model | ✔ |
| POST `/test/tokens`, POST `/tokens/{name}/regenerate`, DELETE `/tokens/{name}`, GET `/tokens` | owner (`token_routes.py:21-128`) | — | CRUD token service; role thuộc {owner, service} (`schemas.py:239`) | ✔ |
| POST `/test/chat-async` | **chỉ JWT** (`chat_async.py:144-287`) | JWT; fallback UUID 1 không bao giờ tới | quota fail-open; XADD `chat.requested` | ✔ |
| GET `/test/chat-async/{job_id}` | **chỉ JWT, không gắn tenant** (`:297-313`) | — | đọc `chat:result:{job_id}`: **IDOR** | ✔ |

Các route khác của harness (`chat_routes.py`, `document_routes.py`) không thuộc lượt này.

### 1.5 Middleware: thứ tự chạy THẬT, và mỗi lớp lấy tenant ở đâu

Starlette chèn middleware vào đầu danh sách (`add_middleware` gọi `user_middleware.insert(0, …)`), rồi bọc theo `reversed(...)`. Hệ quả: lớp thêm sau cùng nằm ngoài cùng và chạy trước. Phần này trích từ mã nguồn Starlette 1.8.0 cài sẵn trên máy (`~/.venvs/semgrep/.../starlette/applications.py:81, 107`); phiên bản dự án dùng thật là CHƯA ĐO. Comment ở `app.py:495-499` cũng tự nói đúng như vậy.

Từ thứ tự `add_middleware` ở `app.py:500-641`, một request đi qua các lớp theo thứ tự:

**IpRateLimit → AntiAbuse → BodySize → CORSPerTenant → SourceRateLimit → BotRateLimit → SlidingRateLimit → SecurityHeaders → GZip → TraceContext → TenantContext → SchemaVersion → Logging → route**

| lớp | file:line | cần tenant? | thấy tenant lúc chạy? | hệ quả |
|---|---|---|---|---|
| IpRateLimit | `ip_rate_limit.py:149-221` | không | — | fail-closed khi Redis lỗi; miễn `/health*` (`_14_…:35-43`) |
| AntiAbuse | `anti_abuse.py:140-286` | không | — | đếm mọi 401/403, **kể cả 403 do RBAC**, để ban IP |
| BodySize | `body_size.py:35-83` | không | — | 413; chặn chunked với POST, PUT, PATCH |
| CORSPerTenant | `cors_per_tenant.py:219-261` | **có** | **không** (`:231-236`, luôn rơi về danh sách toàn cục) | whitelist theo tenant không có hiệu lực |
| SourceRateLimit | `source_rate_limit.py:151-246` | **có** | **không** (`:166-168`, luôn bỏ qua) | giới hạn theo source không bao giờ bắn |
| BotRateLimit | `bot_rate_limit.py:167-253` | **có** | **không** (`:104-124`); `bot_identity` thì không route nào đặt (grep ra 0) | giới hạn theo 4-key không bao giờ bắn |
| SlidingRateLimit | `rate_limit.py:134-241` | không bắt buộc | không, nên khoá theo băm token (`:62-71`) | chạy được; mỗi token rác là một bucket mới |
| TraceContext | `trace_context.py:20-31` | — | — | làm sạch `X-Trace-Id` |
| TenantContext | `tenant_context.py:89-431` | — | đặt tenant | public path thành `role="system"` |
| SchemaVersion | `schema_version.py:60-96` | — | có | trả 400 khi header lạ |
| Logging | `logging_mw.py:17-38` | — | có | nhãn Prometheus `route=` là path thô |

### 1.6 Worker và tiến trình nền

| thành phần | kích hoạt | tenant | làm gì | đã mở |
|---|---|---|---|---|
| `embedded_workers.start_embedded_workers` | lifespan, khi `APP_EMBED_WORKERS_ENABLED` (mặc định true, `settings.py:124`) | từ payload outbox; hai sweep dùng `system_session_factory` (BYPASSRLS) | 5 task: document consumer, outbox publisher, recovery, cost-cap alerter, cache purge (`embedded_workers.py:242-275`); **không tự khởi động lại** khi chết | ✔ |
| `ai_config_listener` | `python -m …` (`ai_config_listener.py:3`) | payload | xoá cache config, resolver, token, registry | ✔; **không có unit hay embedded nào khởi chạy nó** (grep trong `deploy/`, `ops/`, `docker/`, compose ra 0) |
| `chat_worker/config.py`, `payload.py` | worker `/chat` | `payload.record_tenant_id`, hoặc INT qua `tenants.config` | 172 khoá config gom một lần đọc (đếm `sed -n 104,309p … \| grep -cE '^\s+"[a-z_0-9]+",'`); che PII là tuỳ chọn theo bot, mặc định tắt (`payload.py:61-63`) | ✔ |

---

## 2. Điểm chạm model MỚI (ngoài 33 điểm của R1, R2)

| # | file:line | model | ai kích hoạt được | đi qua resolver, ledger, vết? | lỗi thì sao |
|---|---|---|---|---|---|
| N1 | `health_models.py:156-172` | embedding (`build_embedder` theo registry) | **người không xác thực** | không resolver; tenant `UUID(0)` | chuyển thành status; trả `str(exc)[:200]` cho người gọi |
| N2 | `health_models.py:212-234` | reranker (`build_reranker`, key lấy từ env) | **người không xác thực** | không | như N1 |
| N3 | `health_models.py:294-299` | LLM qua `llm_router.complete` | **người không xác thực** | router có; tenant `UUID(0)`; ghi ledger hay không: CHƯA ĐO | như N1 |
| N4 | `admin_refuse_suggestions.py:167-181` → `faq_candidate_service.py:161` | embedding cho **mọi** câu bị từ chối trong cửa sổ (SQL không LIMIT, `faq_candidate_service.py:319-340`; cửa sổ tới 365 ngày, `_09_…:122`) | admin mức 60 | spec lấy từ resolver | lỗi lan lên |
| N5 | `bot_insights_routes.py:368-378` | LLM qua `litellm.acompletion` gọi thẳng; model lấy từ `system_config`; `temperature=0.7`, `timeout=120` ghi cứng; tới 16k token ra; gửi đi 50k ký tự kho | owner | **đi vòng resolver, ledger, `invocation_logger`** | 500 kèm `{exc}` (`:389`) |
| N6 | `app.py:421-422` → `infrastructure/observability/warmup.py:314-339` (mới đọc phần đầu hàm) | embed, LLM, rerank, tokenizer lúc khởi động | tự chạy mỗi lần boot, **×2 nếu `--workers 2`** | CHƯA ĐO | best-effort |
| N7 | `chat_async.py:266-269` → `scripts/chat_async_worker.py:157` | cả graph hỏi đáp (điểm chạm như R2) | mọi token | — | chạy trên `query=""`, không có sysprompt và `pipeline_config` (R3C-08) |

Probe nhà cung cấp, không phải gọi model sinh nội dung: `admin_ai.py:152` (`test_provider` GET tới `healthcheck_url`, `ai_config_service.py:312-320`); `:189, :229` (thêm hoặc kiểm key, nhưng route chết vì chưa seed quyền).

Không có điểm chạm model ở: middleware, `admin_notify` (chỉ là webhook), `admin_gdpr`, `crm`, `admin_analytics`, `admin_metrics`, `admin_audit`, `admin_tenants`, `chat_worker/config.py`, `payload.py` (`pii_redactor` là regex hay model: CHƯA ĐO).

---

## 3. Lỗi và rủi ro MỚI

Cột "Nhãn": **[đã đọc]** là đã lần theo code đến đúng dòng; **[mới nghi]** kèm cách kiểm. Mỗi mục có một test âm: test đó đỏ trên bản hiện tại và phải xanh trên bản vá.

| ID | Mức | file:line | Kịch bản hỏng | Test âm | Nhãn |
|---|---|---|---|---|---|
| **R3C-01** | **Cao** | `middlewares/tenant_context.py:47-51, 92-103`; `shared/rbac.py:27`; `routes/health_models.py:442-461, 505-559, 364-376, 474`; `shared/constants/_14_anti_abuse_ip_rate_limit_hon.py:35-43`; `shared/rate_limit_policy.py:54-62` | GET `/health/models` không token: public path đặt `role="system"` (100), nên cổng 80 ở `:461` qua. Response lộ model, provider, số bot dùng. Handler gọi thật embedding, rerank, LLM cho mọi model đang bật, và trả chuỗi exception của nhà cung cấp. IP RL, sliding RL và anti-abuse đều miễn `/health*`, nên lặp vô hạn để đốt tiền và quota key. Tình trạng hiện tại được chính test khẳng định: `tests/unit/test_health_models_endpoint.py:133-140` gọi `create_app()` không header và assert 200 | `TestClient(create_app())`: GET `/health/models` không header phải ra 401 hoặc 403; với token role `user` cũng 403; mock embedder và LLM không được gọi. Test ở `:133` phải sửa để gửi token admin, nếu không nó tiếp tục khoá lỗi lại | [đã đọc] |
| **R3C-02** | **Cao** (hệ thống) | `tenant_context.py:92-103` (so path đúng chuỗi, mọi method); `token_routes.py:92-117` | Public path nghĩa là mức 100 cho mọi handler khớp path. `DELETE /api/ragbot/test/tokens/self` không token: `_require_owner` qua, thu hồi token tên `self`, ghi audit với actor `unknown`. Ai thêm route vào `/health/...`, `/demo-ragbot...`, `/static/...` sau này cũng thừa hưởng quyền super admin | Không token: DELETE `/api/ragbot/test/tokens/self` ra 401 và `revoke_token` không được gọi. Thêm kiểm tĩnh: mọi public path được gán `role="guest"` (0) | [đã đọc] |
| **R3C-03** | **TB–Cao** | `app.py:502` so với `:541, 554, 564`; `bot_rate_limit.py:3-4, 104-124`; `source_rate_limit.py:91-102, 166-168`; `cors_per_tenant.py:9-14, 231-236`; `admin_rate_limits.py:72-102`; `tests/integration/test_cors_per_tenant_enforce.py:131-152` | Ba middleware "theo tenant" chạy trước `TenantContext`:<br>(a) bot RL không bao giờ 429, vì không route nào đặt `request.state.bot_identity` (grep ra 0) và tenant chưa có. Kể cả khi sửa thứ tự, regex chỉ phủ `/api/ragbot/test/bots/...`, không phủ `/chat` production;<br>(b) source RL luôn bỏ qua; header `X-Source-Tag` lại tự khai, bỏ header là thoát;<br>(c) CORS luôn dùng danh sách env toàn cục, nên `PATCH allowed_origins` của tenant không có tác dụng;<br>(d) `rate-limits/inspect` trả `current_count=0` cho đối tác, vì khoá đó không ai INCR.<br>Unit test đặt `state` bằng tay; test tích hợp CORS dựng thứ tự ngược với `create_app` mà vẫn ghi "khớp" | Kiểm tĩnh trên `create_app().user_middleware`: `TenantContextMiddleware` phải nằm ngoài CORS, Source RL và Bot RL. Tích hợp với `create_app()` thật: 121 request `/api/ragbot/chat` cùng bot trong 60 giây thì request 121 ra 429; tenant có `allowed_origins=["https://a.test"]` thì Origin `https://b.test` (nằm trong danh sách env) bị 403 ở preflight | [đã đọc]; thứ tự trích Starlette 1.8.0 cục bộ |
| **R3C-04** | **Cao** nếu `/api/ragbot/test/*` tới được từ ngoài (uvicorn bind `0.0.0.0:3004` ở `start.sh:9-11`; gateway: CHƯA ĐO) | `bot_admin_routes.py:52, 148, 333, 479-543, 619-835`; `monitoring_routes.py:55-97`; `alembic/squashed_baseline.sql:1364, 1373` | Token bất kỳ của tenant (viewer 10, service 60):<br>• xoá cứng bot: `DELETE FROM bots` (`:530-533`) cascade sang `request_logs` và `messages`, trái với comment `:500-502, 528-529` khai "không có FK, lịch sử chi phí được giữ"; không có `audit_log`, chỉ log;<br>• sửa `system_prompt`, `plan_limits` (tắt `pii_redaction_enabled`, thêm `sysprompt_rules_disabled`), `callback_url`;<br>• `chunking-info?max_chunks_per_doc=1000000` dump cả kho, đi vòng mọi ACL tương lai;<br>• `reinit-bots` xoá thô `documents` và `chunks` (`:76-81`) của bot trùng slug seed.<br>Route chính tắc `admin/bots` thì 403 với mọi người (R3C-09), nên đây là đường quản trị bot DUY NHẤT đang dùng được | Token viewer: DELETE `/test/bots/{uuid}` ra 403. Sau khi owner xoá, `COUNT(*) FROM request_logs WHERE record_bot_id=…` không đổi và có một dòng `audit_log` action `bot_delete`. Token viewer: PATCH `system_prompt` ra 403 | [đã đọc] |
| **R3C-05** | **TB–Cao** | `monitoring_routes.py:100-109` → `application/services/google_link_service.py:39, 66-70, 84, 259-266` | `POST /test/validate-link` với token bất kỳ:<br>• `{"url":"http://169.254.169.254/latest?x=goo.gl/"}` thoả `"goo.gl/" in url`, nên server HEAD tới IP nội bộ;<br>• `https://docs.google.com.attacker.test/document/d/x` thoả `"google.com" in hostname`, nên `_check_access` GET tới máy đó, theo cả redirect 302 về `10.x`.<br>Phân biệt được ok, private, error, nên quét được cổng nội bộ. Khác H5: H5 là ở đường nạp, cần quyền `document.ingest`; ở đây không cần RBAC | `httpx.MockTransport`: hai URL trên không phát sinh request nào; redirect về IP private không được theo; host phải khớp chính xác hoặc là hậu tố `.google.com` | [đã đọc] |
| **R3C-06** | **TB** | `admin_notify.py:35-37, 56-134`; `application/dto/notify_channel.py:40, 68-71`; `infrastructure/notify/webhook_dispatcher.py:110-236` | `NOTIFY_CHANNEL_CONFIG_KEY` là một dòng `system_config` toàn nền tảng, nhưng cổng chỉ ở mức 60, tức token service của đối tác hoặc admin tenant nào cũng được:<br>(a) PATCH `domain` sang máy mình thì nhận mọi alert của mọi tenant (message, `record_bot_id`);<br>(b) DELETE thì alert tắt âm thầm (C0.5);<br>(c) `/test` POST tới `AnyHttpUrl` tuỳ ý, không chặn IP nội bộ.<br>Chỉ có `logger.info`, không có `audit_log` | Admin tenant mức 80: PATCH ra 403 (phải đòi 100). `domain=http://127.0.0.1:6379` bị từ chối 422. PATCH thành công ghi một dòng `audit_log` | [đã đọc] |
| **R3C-07** | **TB** (C0.8) | `admin_gdpr.py:73-78, 95-109, 131-166`; `infrastructure/repositories/request_log_repository.py:242-273`; `infrastructure/db/models_monitoring.py:115-116` | `scrub_pii_for_conversation` chỉ `SELECT COUNT`, nhưng route ghi audit `gdpr_erasure_request_logs_scrubbed` với `rows_scrubbed=N`: **audit khai đã xoá trong khi không xoá gì**. `request_logs.question_text` và `answer_text` (khi bật lưu plaintext) giữ nguyên PII. `chat_histories` (`/chat/stream` lưu nguyên văn, R2 L27), `semantic_cache` (câu trả lời) và `message_feedback.comment` cũng không bị chạm | Seed `request_logs.question_text` có SĐT, gọi erase conversation: `question_text` và `answer_text` thành NULL; `rows_scrubbed` bằng số dòng thật sự UPDATE; `chat_histories` của connect đó rỗng | [đã đọc] |
| **R3C-08** | **TB** | `chat_async.py:144-287, 297-355`; `scripts/chat_async_worker.py:87-128, 130-206` | (a) Route đẩy `"question"` (`:259`), worker đọc `req.get("query","")` (`worker:107`): pipeline chạy trên chuỗi rỗng; route không gửi `bot_system_prompt` hay `pipeline_config`, nên bot chạy không prompt của chủ bot.<br>(b) `callback_url` được kiểm SSRF rồi đẩy đi (`:241-264`), nhưng worker không đọc (grep `callback_url` trong worker ra 0; đã đọc `:87-206`): docstring `:131-141` hứa "worker POSTs … marks delivered" là sai.<br>(c) Không RBAC.<br>(d) Quota fail-open (`:228-235`).<br>(e) **IDOR**: `GET /test/chat-async/{job_id}` không gắn tenant, ai biết `job_id` (uuid4) là đọc được câu trả lời và trích dẫn của tenant khác.<br>(f) Trả chuỗi exception của worker cho client | Đưa payload của route vào `_build_initial_state`: `state["query"] == req.question`. Token tenant B poll job của tenant A: 404. Quota service ném lỗi: 503 hoặc 429, không XADD | [đã đọc] |
| **R3C-09** | **TB** (fail-closed nhưng chết; tác dụng phụ) | seed `20260710_seed_module_permissions_rbac.py:62-116`; `admin_bots.py:60, 81, 107, 124`; `admin_ai.py:182, 222`; `middlewares/rbac.py:143-146`; `anti_abuse.py:238-254`; constants `_14_…:7-9` | `bot:create/update/delete` và `ai:provider_add_key` được code dùng nhưng không có trong 45 dòng seed, nên luôn 403 với mọi người, kể cả super admin. Hệ quả phụ: đối tác gọi các route này 10 lần trong 5 phút (403 bị anti-abuse đếm như lỗi xác thực) là **IP máy chủ đối tác bị ban 1 giờ**, kéo chết cả traffic chat của họ | Kiểm tĩnh "mọi `(module, permission)` dùng trong code đều có trong seed" (hiện đỏ với 4 cặp). Anti-abuse không tăng bộ đếm khi 403 có `error.code == "FORBIDDEN"` từ RBAC | [đã đọc] |
| R3C-09b | **TB** | `admin_refuse_suggestions.py:77-97`; `alembic/squashed_baseline.sql` (bảng `request_logs`); `models_monitoring.py:75-175` | SQL dùng `rl.intent`, `rl.answer_type`, `rl.created_at`, `rl2.question`, nhưng `request_logs` không có cột nào trong số đó (baseline chỉ có `started_at`, `question_hash`, `refusal_reason`…; migration duy nhất thêm cột là `question_text`, `answer_text`). Endpoint ra 500 mọi lần: vòng phản hồi D12 chết | Gọi endpoint trên DB dựng từ migration: 200 kèm danh sách | [đã đọc]; chạy thật: CHƯA ĐO |
| R3C-10 | Thấp–TB | `start.sh:9-12`, `deploy.sh:110-113` (`--workers 2`); `app.py:432-442`; `embedded_workers.py:242-275`; `shared/bootstrap_config.py:269-279`; `ai_config_listener.py` | (a) Mỗi tiến trình uvicorn tự chạy đủ 5 embedded worker: 2 recovery sweep chạy song song, mà chống trùng chỉ là `LEFT JOIN outbox` rồi INSERT, không có khoá; cộng với việc thiếu UNIQUE chunk (R1 L24) thì có thể nạp trùng [mới nghi]; alert cost-cap ra 2 lần.<br>(b) `PUT /test/admin/config` chỉ xoá cache trong tiến trình xử lý request; tiến trình kia giữ giá trị cũ tới hết TTL.<br>(c) `ai_config_listener` không được unit, compose hay embedded nào chạy. Kể cả khi chạy, nó là tiến trình riêng, nên không xoá được cache trong RAM của API | Hai `_run_one_sweep` song song trên cùng một tài liệu DRAFT kẹt: đúng 1 dòng outbox. Đổi config ở worker A thì request vào worker B thấy giá trị mới | (a, b) [đã đọc] phần code, hậu quả [mới nghi]; prod chạy `start.sh` hay không: CHƯA ĐO |
| R3C-11 | **TB** (chỉ owner) | `test_chat/admin_routes.py:26-71, 222-282`; `chat_worker/config.py:187`; `pages.py:146, 190` | (a) `GET /test/admin/config` trả mọi `system_config`, gồm `callback_hmac_secret` và `webhook_key` của kênh notify.<br>(b) PUT ghi `before` và `after` dạng rõ vào `audit_log` (bất biến, nên secret nằm lại vĩnh viễn).<br>(c) Đọc được mọi khoá Redis, gồm `ragbot:self_token` (JWT owner thô) và `chat:result:*` của mọi tenant.<br>(d) `KEYS ragbot:*` là O(N) và chặn Redis; trong khi IP RL fail-closed khi Redis treo, nên cả hệ trả 503 | `GET /test/admin/config` che các khoá có hậu tố `_secret` hoặc `_key`. Audit của khoá nhạy cảm chỉ lưu fingerprint. `redis/key` từ chối `ragbot:self_token`; dùng `SCAN` thay `KEYS` | [đã đọc] |
| R3C-12 | Thấp | `bot_insights_routes.py:216-483` | Golden set do LLM sinh (`temperature=0.7`), là đúng anti-pattern C0.7 "câu do agent soạn". Kết quả ghi vào `src/golden_set/{bot}_{ch}.json` (`:441-458`): tên tệp không có tenant, nên hai tenant trùng slug thì đè nhau; dữ liệu khách (giá, ground truth) nằm trong cây mã nguồn. Dashboard đọc tệp trên đĩa, không theo tenant. Gọi LLM đi vòng ledger (N5) | Sinh golden set ghi kèm `record_tenant_id` vào DB, không ghi đĩa trong `src/`; có dòng `model_invocations` | [đã đọc] |
| R3C-13 | Thấp | `admin_policy.py:52-79`; seed `:93`; `20260710_elevate_…:39-45`; `tenant_policy_repository.py:148-160` | `model_capabilities` là bảng toàn cục, nhưng admin tenant (80) sửa được, không có audit; migration nâng quyền chỉ phủ provider và model. Tác động thấp vì capability chỉ dùng để kiểm policy, và policy chỉ sinh chuỗi `routing_reason` | Admin tenant: POST capability ra 403 | [đã đọc] |
| R3C-14 | Thấp | `tenant_context.py:65-83`; `test_chat/_shared.py:186-211`; `infrastructure/repositories/tenant_repository.py:170-185`; `schemas/admin_tenants.py:62-69` | `config.upstream_tenant_id` không unique; khi phân giải INT sang UUID thì dùng `LIMIT 1` không `ORDER BY` và không lọc `deleted_at`. Hai tenant cùng INT (hoặc một tenant đã soft-delete) làm token mang `tenant_id` INT trỏ ngẫu nhiên, có thể sang tenant khác | Tạo tenant thứ hai cùng `upstream_tenant_id`: 409 | [đã đọc] |
| R3C-15 | Thấp | `admin_analytics.py:410-460` + `application/services/tenant_analytics_service.py:507`; `crm.py:51-55`; `router.py:79` | `all-tenants` đọc qua `session_factory` RLS (GUC là tenant của người gọi, thường là UUID 0), nên tổng liên tenant có thể rỗng mà không báo lỗi [mới nghi]. Path thật bị lặp `/api/ragbot/admin/admin/...`. Nhánh liên tenant của CRM không bao giờ tới được | Super admin gọi `all-tenants` trên DB có 2 tenant: 2 dòng | [mới nghi]: đọc hook GUC `infrastructure/db/session.py:221-234` để xác nhận |
| R3C-16 | Thấp (thiết kế) | `shared/rbac.py:26` (`service`: 60) so với `_10_rbac.py:12` (`DEFAULT_SERVICE_LEVEL`: 50) | Token service bằng mức admin, nên qua mọi cổng `_ADMIN` (60): đọc audit, đọc binding, `document:delete_by_tool_name`, `sync:*`, `notify-channel`, `ai:cache_reload`. Hai hằng cho cùng một vai lệch nhau | Kiểm tĩnh: `ROLE_LEVELS["service"] == DEFAULT_SERVICE_LEVEL` | [đã đọc] |
| R3C-17 | Thấp | `logging_mw.py:31`; `admin_webhooks.py:130-140`; `feedback.py:4-10, 77-80`; `schemas/admin_ai_schemas.py:42-51`; `admin_rate_limits.py:133-135` | Các lỗi nhỏ:<br>• nhãn Prometheus `route=` là path thô có UUID, số series tăng không trần;<br>• `tenant_webhooks` không có RLS (M34), và route phân biệt 403 với 404, thành oracle dò tồn tại UUID webhook;<br>• docstring nói feedback "chưa wire", nhưng `router.py:54` đã wire;<br>• thumbs không khử trùng, `message_id` không kiểm, nên bơm được phân tích;<br>• `temperature`, `max_tokens`, `top_p` của binding không có trần;<br>• `inspect` báo hằng code, không phải policy thật | — | [đã đọc] |

### 3.1 Xác nhận hoặc bác các lỗi đã biết

- **R2 R-S3** ("R-09 khai thác được bằng token người dùng thường?"): **trả lời được một phần từ seed** [đã đọc]. `chat:stream` = 50, `chat:submit` = 10 (seed `:101-103`). Token service (60) gọi được `/chat/stream` và đổi `user_id` trong body. User JWT role `user` (20) thì không gọi được `/chat/stream`, nhưng gọi được `/chat`. Role thật trong token prod: CHƯA ĐO.
- **L26** (chuỗi exception lộ ra client): **bác cho handler toàn cục, xác nhận cho đường riêng**. `errors.py:69-83` trả envelope cố định, không lộ gì. Chỗ lộ mới: `health_models.py:364, 366, 376, 474` (cho người không xác thực), `bot_insights_routes.py:389`, poll `chat_async.py:323-327`.
- **M34** (bảng có `record_tenant_id` mà không RLS): **xác nhận tác động ở tầng route**. `admin_webhooks._resolve_webhook_owner` đọc liên tenant (thiết kế như một guard, nhưng thành oracle 403/404). `monitoring_log` chỉ owner đọc. `token_ledger` timeseries lọc tenant bằng SQL (`token_ledger_analytics_repository.py:67-68`), không nhờ RLS.
- **L29** (hai bộ dựng `pipeline_config`): **giảm một phần**. Tuple 172 khoá ở `chat_worker/config.py:104-309` có test parity với `_PIPELINE_CFG_KEYS` (comment `:189-205`), nên lệch về khoá đã được khoá lại. Lệch về logic của hai bộ dựng thì không kiểm lại ở lượt này.
- **H5** (SSRF khi nạp): **mở rộng**. Thêm hai bề mặt SSRF ngoài đường nạp: `validate-link` (R3C-05) và `notify-channel/test` (R3C-06).
- **R1** ("upload-stream không mount"): **xác nhận**, `router.py:56-64` đã comment.
- **R2 mẫu tốt** "tenant chỉ lấy từ JWT": **xác nhận** ở mọi route admin đã đọc. Ngoại lệ duy nhất là `record_tenant_id` trong query param cho super admin (`admin_bots.py:164`, `admin_analytics.py:486`), và hai chỗ này đã khoá đúng mức 100.

### 3.2 Soi mà không thấy lỗi (kết quả 0 cũng là kết quả)

`jobs.py` (lọc theo tenant); `admin_documents_debug.py` (404 đồng nhất, tên tệp lấy từ UUID); `admin_tenant_policy.py`; `admin_tenants.py` (trừ R3C-14); `admin_audit.py`; `admin_metrics.py` (cột `group_by` lấy từ whitelist); `_resource_ownership.py`; `security_headers.py`; `schema_version.py`; `body_size.py`; `trace_context.py`; `loadtest_bypass.py`; `honeypot.py`; `_action_conversation.py`; `schemas/common_schema.py`; `schemas/admin_tenant_policy_schema.py`; `schemas/chat_schema.py` (`extra="forbid"`); route liệt kê, thêm, xoá API key (mã hoá, chỉ trả fingerprint). Tổng cộng đã soi 126 route (119 decorator `@router/@app.*` đếm theo từng tệp, cộng 7 route honeypot đăng ký bằng vòng lặp) và 12 middleware.

---

## 4. Đối chiếu tier (`ai-doanh-nghiep-tier-dac-ta.md`)

| Thành phần | Mức | Bằng chứng ở lát này |
|---|---|---|
| **C0.1** Danh tính, phạm vi, hạn mức | **THIẾU** | Tenant lấy từ JWT ở mọi route (đạt AC-01, AC-02). Trượt: public path thành mức 100 (R3C-01, R3C-02); harness đi vòng RBAC (R3C-04); seed thiếu 4 quyền (R3C-09); `service` bằng admin (R3C-16). AC-04 "vượt hạn mức thì 429": bot RL và source RL chết (R3C-03); quota của chat-async fail-open (R3C-08); `/health/models` tốn tiền không trần (R3C-01) |
| **C0.2** Kho có phiên bản, vòng đời | THIẾU (lát này làm nặng thêm) | `reinit-bots` và `delete_bot` xoá thô hoặc xoá cứng, không giữ bản cũ, không audit (R3C-04) |
| **C0.4** Lọc trước theo tenant, ACL | MỘT PHẦN | Query ở route đều lọc theo tenant. Trượt: IDOR poll của chat-async (R3C-08); `chunking-info` dump cả kho, đi vòng mọi ACL (R3C-04); webhook dò được qua oracle (R3C-17) |
| **C0.5** Kết thúc an toàn, không fallback âm thầm | MỘT PHẦN | Tốt: health báo worker chết; fail-closed khi role DB có BYPASSRLS; preflight key và reranker. Trượt: quota fail-open (R3C-08); xoá kênh alert không ai biết (R3C-06); refuse suggestions 500 (R3C-09b); worker chat-async chạy câu rỗng mà trả `done` (R3C-08); BotRL, SourceRL, CORS tắt âm thầm (R3C-03) |
| **C0.6** Vết có phiên bản | MỘT PHẦN | Tốt: `audit_log` chuỗi hash, bất biến (`squashed_baseline.sql:1-10, 1294`), có `/audit/verify`, audit cùng transaction ở webhook rotate. Trượt: `delete_bot` không audit và cascade xoá `request_logs` (R3C-04); notify không audit (R3C-06); audit GDPR khai sai (R3C-07); capability không audit (R3C-13); N5 đi vòng ledger (R3C-12) |
| **C0.7** Bộ đo, golden set, cổng hồi quy | **THIẾU** | Golden set do LLM sinh (R3C-12). Test khoá lỗi lại: `test_health_models_endpoint.py:133` assert 200 khi không token; test CORS dựng thứ tự ngược prod (R3C-03) |
| **C0.8** Pháp lý tối thiểu | THIẾU | GDPR erase thiếu, và audit khai đã xoá (R3C-07) |
| **C1.7** Người duyệt hành động rủi ro cao | THIẾU | Xoá bot, wipe kho, đổi kênh alert, xoá tenant: không có người duyệt thứ hai; vài thao tác còn không cần RBAC (R3C-04, R3C-06) |
| **C1.8** FAQ đã duyệt | MỘT PHẦN (hướng đúng, đang hỏng) | `faq_candidates` chỉ đưa ra để người duyệt, không tự chèn câu trả lời (đúng). Nhưng `refuse_suggestions` 500 (R3C-09b), và N4 embed không trần |

---

## 5. Mẫu làm tốt đáng nhân rộng

- **Từ chối khởi động khi role DB đi vòng RLS** (`app.py:170-250`): superuser hoặc BYPASSRLS thì RuntimeError, trừ khi bật lối thoát có tên rõ ràng. Đây đúng là "tiền điều kiện T0 kiểm bằng code".
- **Fail-loud lúc boot** ở môi trường nghiêm: thiếu key nhà cung cấp (`app.py:124-167`), reranker bật mà không dựng được (`:57-121, 392-415`). Không để lỗi tới request đầu tiên.
- **RBAC từ chối khi quyền chưa định nghĩa** (`middlewares/rbac.py:143-146`). Nhờ vậy 4 quyền thiếu seed (R3C-09) là fail-closed chứ không phải fail-open. Chỉ còn thiếu một kiểm tĩnh "code dùng ⊆ seed".
- **Kiểm sở hữu trước khi sửa, gộp về 404** (`_resource_ownership.py:22-44`), cộng với `WHERE tenant` nguyên tử ở repo. Tương tự ở `admin_documents_debug.py:62-93`.
- **Xác định IP thật đúng chuẩn**: chỉ tin XFF khi peer nằm trong `trusted_proxies`, và lấy hop không tin cậy ngoài cùng bên phải (`ip_rate_limit.py:77-107`). IP RL fail-closed khi Redis lỗi (`:202-208`).
- **Bypass loadtest có 3 cổng** (`loadtest_bypass.py:44-63`): env, so khớp hằng thời gian bằng `compare_digest`, chỉ loopback.
- **Audit trong cùng transaction với thay đổi** (`admin_webhooks.py:147-164`); secret chỉ hiện một lần. Audit của tenant policy và tenant CRUD không nuốt lỗi.
- **Kiểm tenant chéo hai tầng** ở analytics: `_resolve_tenant_scope` trả 403 khi tham số khác JWT, trừ super admin (`admin_analytics.py:82-112`).
- **Làm sạch input trước khi echo**: `X-Trace-Id` (`trace_context.py:17-23`); tên tệp tải về lấy từ UUID, không lấy từ tên do người dùng đặt (`admin_documents_debug.py:182-191`); `ChatRequest` đặt `extra="forbid"` để chặn lén đưa `system_prompt` (`schemas/chat_schema.py:35-41`).
- **Handler 500 toàn cục không lộ exception** (`errors.py:69-83`).
- **Key nhà cung cấp**: dùng `SecretStr`, mã hoá qua SecretsPort, chỉ trả fingerprint, thiếu KEK thì 500 trước khi ghi (`admin_routes.py:149-157`, `schemas/admin_ai_schemas.py:22-25`).
- **Liveness thật của embedded worker** (`health.py:107-130`): task đã `done()` thì báo `down`, không giả là xanh.

---

## Phụ lục A. Câu hỏi để chủ dự án đo (không tự đoán)

1. Gateway có chặn `/api/ragbot/test/*` và `/health/models` từ ngoài không? Prod chạy `start.sh` (uvicorn `0.0.0.0:3004`, `--workers 2`) hay Docker (`:8000`, 1 worker)?
2. `trusted_proxies` trong `.env` prod đang đặt gì? Nếu để trống mà reverse proxy không nằm trên loopback, thì mọi client chung một IP, và 10 lần 403 sẽ ban cả hệ.
3. Bảng `module_permissions` trên DB thật có `bot:create/update/delete` và `ai:provider_add_key` không? Kiểm bằng `SELECT * FROM module_permissions WHERE module IN ('bot','ai')`.
4. Có bật lưu plaintext `request_logs.question_text` và `answer_text` không? Cờ này quyết định độ nặng của R3C-07.
5. `ragbot-chat-worker.service` (`scripts.chat_async_worker`) có đang chạy không? Quyết định R3C-08 có đang trả câu trả lời rỗng cho ai đó không.

## Phụ lục B. Tệp đã mở

**Trong danh sách r3c: 54/54 tệp, 12.562/12.562 dòng.**
- `interfaces/workers`: `ai_config_listener.py`; `chat_worker/config.py`; `chat_worker/payload.py`.
- `interfaces/http`: `app.py`, `embedded_workers.py`, `errors.py`, `_resource_ownership.py`.
- `routes/`: `admin_gdpr`, `admin_bots`, `admin_documents_debug`, `admin_policy`, `crm`, `admin_tenant_policy`, `admin_audit`, `admin_analytics`, `health`, `admin_notify`, `admin_ai`, `admin_webhooks`, `health_models`, `admin_refuse_suggestions`, `honeypot`, `jobs`, `admin_metrics`, `_action_conversation`, `feedback`, `admin_tenants`, `chat_async`, `admin_rate_limits`.
- `schemas/`: `chat_schema`, `common_schema`, `admin_tenant_policy_schema`, `admin_tenants`, `admin_ai_schemas`.
- `middlewares/`: `logging_mw`, `loadtest_bypass`, `trace_context`, `ip_rate_limit`, `schema_version`, `rate_limit`, `security_headers`, `body_size`, `cors_per_tenant`, `bot_rate_limit`, `anti_abuse`, `source_rate_limit`.
- `routes/test_chat/`: `admin_routes`, `schemas`, `pages`, `token_routes`, `bot_admin_routes`, `monitoring_routes`, `bot_insights_routes`, `_shared`.

**Ngoài danh sách**, mở để đối chiếu (đọc đoạn hoặc grep, không tính vào tỷ lệ):
- trong `src/ragbot`: `interfaces/http/router.py`; `middlewares/tenant_context.py`; `middlewares/rbac.py`; `shared/rbac.py`; `shared/rate_limit_policy.py:40-130`; `shared/constants/_14_…:1-60`; `routes/test_chat/__init__.py` (grep); `application/services/google_link_service.py:33-140, 259-266`; `application/dto/notify_channel.py`; `infrastructure/notify/webhook_dispatcher.py:110-236`; `infrastructure/repositories/request_log_repository.py:242-273`; `application/services/faq_candidate_service.py:300-345`; `infrastructure/repositories/tenant_policy_repository.py:140-245`; `application/services/ai_config_service.py:650-700, 835-845`; `application/services/model_resolver/service.py:550-592`; `infrastructure/repositories/ai_config_repository.py:335-390`;
- ngoài `src/ragbot`: `alembic/versions/20260710_seed_module_permissions_rbac.py`; `alembic/versions/20260710_elevate_ai_mutate_super_admin.py`; `alembic/squashed_baseline.sql` (bảng `request_logs`, FK tới `bots`, trigger `audit_log`); `scripts/chat_async_worker.py:1-206`; `start.sh`, `deploy.sh:104-120`, `docker/Dockerfile.api:50-60`;
- test: `tests/unit/test_health_models_endpoint.py:15-147`; `tests/integration/test_cors_per_tenant_enforce.py` (grep); mã nguồn Starlette 1.8.0 cục bộ (`applications.py`, `requests.py`).

**Đã mở 54/54 tệp.**
