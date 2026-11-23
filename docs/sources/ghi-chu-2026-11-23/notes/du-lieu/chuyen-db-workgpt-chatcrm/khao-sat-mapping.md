# Khảo sát ánh xạ: DB hệ cũ (Node.js, Prisma) → chat-crm (Go)

> Ngày 23/11/2026 · vai: người khảo sát, chỉ đọc · brief: `brief-khao-sat-mapping.md` (scratchpad của phiên giao việc).
> Trạng thái: **DONE** — đủ mục cho AC-01…AC-06; những gì chưa đo được ghi ở §8, không làm tròn thành đạt.

---

## 0. Đọc trước

**Phát hiện CHẶN, phải xử lý trước khi viết dòng mã nào của bộ chuyển.** Sổ quyết định
`roadmap/25-So-quyet-dinh.md:707-730` có mục **E1 "Làm mới hoàn toàn. Không di trú dữ liệu từ hệ cũ"**,
chốt ngược với lời chủ dự án ngày 23/11. Theo `AGENTS.md:78`, sổ 25 có quyền cao hơn mọi tệp khác.
`roadmap/01-He-thong-nay-la-gi.md:203`, `05:6`, `06:8` và `09:5` cũng nói như vậy. Sổ đã ghi sẵn điều kiện
đảo ngược ở `25:727-728`: "có khách hàng thật đang chạy trên hệ cũ và họ không chấp nhận đăng ký lại".
Vì vậy câu **Q1** ở §7 là câu chặn.

Kết quả chính (số đo ở §3–§6, lệnh tái lập ở §9):

| mục | số |
|---|---|
| bảng chat-crm (schema v6, 5 tệp) | **36** |
| bảng hệ cũ / có dữ liệu / tổng dòng | **160 / 104 / 152.896** (S01, S02) |
| bảng cũ có dữ liệu **có** chỗ nhận ở chat-crm | **25** (§4.1) |
| bảng cũ có dữ liệu **không** có bảng nhận | **79** (§5.1) |
| tin nhắn cũ / chuyển được về mặt khoá / không có đích | **92.356 / 80.945 / 11.411** (S51) |
| dòng ánh xạ AC-03 | **95**: 53 CHẮC · 36 NGHI · 6 CHƯA RÕ (§4) |
| câu hỏi cho chủ dự án | **10** (§7), Q1 chặn |

Trong 80.945 tin chuyển được, **54.445 tin (67 %) thuộc bot đã xoá** (S51). Vì vậy câu "có chuyển lịch sử của
bot đã xoá không" (Q4) quyết định khối lượng nhiều hơn mọi chi tiết kỹ thuật khác.

---

## 1. Nguồn, quy ước, cách đọc

**Viết tắt `tệp:dòng`:**

| viết tắt | tệp |
|---|---|
| `chat:N`, `portal:N`, `ext:N`, `quar:N`, `ver:N` | `<bản chép>/application/schema/{chat,portal,external_incoming,quarantine,version}.sql` |
| `goc:N` | `~/application/opensource/audit-ai-flow-enterprise/local_db/kiem/schema_goc.sql` (pg_dump `--schema-only` của bản gốc, PostgreSQL 16.10) |
| `prisma:N` | `~/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/prisma/schema.prisma` |
| `application/...` | mã Go trong bản chép |
| `S-NN` | câu SQL ở §9, chạy trên DB clone |

`<bản chép>` = `/tmp/claude-1000/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/scratchpad/chatcrm-ban-chep`
(HEAD `40e509f`; `git status` chỉ có `AGENTS.md`, `CLAUDE.md` sửa dở từ trước). Cây thật `~/application/chat-crm` không được đọc.

**Lệnh đọc DB clone (đúng như brief, chỉ đọc):**

```bash
P() { docker exec -e PGOPTIONS='-c default_transaction_read_only=on -c statement_timeout=60000' uat-workgpt-local-pg psql -U workgpt_app -d uat_workgpt_ai -X -A -F '|' -c "$1"; }
```

Đã kiểm môi trường (S03): `default_transaction_read_only=on`, `statement_timeout=1min`, vai `workgpt_app`, 160 bảng `public`,
extension `pg_trgm`, `unaccent`. DB clone chạy **PostgreSQL 17.11**, khác bản gốc 16.10; với các câu đếm ở đây, sự khác biệt này không ảnh hưởng.

**Prisma không phải sự thật về schema.** `prisma:480-489` khai 10 chỉ mục trên `zalo_workgpt_messages`, nhưng DB thật chỉ có
4 (PK, `ix_messages_bot_sender_time`, `ix_messages_content_trgm`, `ix_messages_conv_history`; `goc:6923`, `goc:8271-8285`).
Tên PK cũng khác (`prisma:42` `idx_642895_primary` so với `goc:6683` `idx_91425_primary`). Khảo sát này lấy `schema_goc.sql` cùng
catalog DB làm sự thật; Prisma chỉ dùng để đọc ghi chú nghĩa cột (`///`).

**Độ chắc của một dòng ánh xạ:**
- **CHẮC**: đã mở cả cột nguồn lẫn cột đích (ghi `tệp:dòng`), nghĩa rõ từ schema, comment hoặc mã. Phép biến đổi
  tất định, và dữ liệu thật đã được đếm: hoặc không vi phạm ràng buộc đích, hoặc số dòng vi phạm đã có luật xử lý.
- **NGHI**: hợp lý nhưng còn một giả định chưa kiểm; cột "lý do" ghi cách kiểm.
- **CHƯA RÕ**: phụ thuộc một quyết định của chủ dự án (trỏ Qx), hoặc schema cùng dữ liệu không cho biết nghĩa của cột cũ.

**Nhãn biến đổi:** `GIỮ` chép nguyên · `ĐỔI-KHOÁ` đổi khoá/khoá ngoại qua bảng ánh xạ · `ENUM` chuẩn hoá tập giá trị ·
`KIỂU` đổi kiểu · `SUY-TENANT` suy ra tenant · `SINH` cột đích không có nguồn, tự sinh · `LỌC` bỏ hoặc gộp dòng ·
`KHÔNG CHUYỂN` có bảng đích nhưng không nên nạp.

---

## 2. AC-01 — Schema mới của chat-crm

### 2.1 Chín luật thiết kế bảng và hệ quả cho bộ chuyển

Nguồn: `<bản chép>/skill/db-table-design-9-rules/SKILL.md` (gọi tắt `skill:N`); bản tóm tắt một dòng ở `skill:34-44`.

| # | luật | `tệp:dòng` | hệ quả cho bộ chuyển |
|---|---|---|---|
| 1 | cột mặc định `version`, `creator_id`, `modifier_id`, `created_at`, `updated_at` | `skill:48-53` | `version=1`; `creator_id`/`modifier_id` = membership của người làm khi có, NULL = hệ thống (vd `portal:43-44`, `chat:51-52`); `created_at` lấy từ dữ liệu cũ |
| 2 | mọi bảng, mọi cột có `COMMENT ON`; cột trạng thái ghi nghĩa từng giá trị | `skill:55-61` | bảng ánh xạ phụ (nếu đặt trong DB) cũng phải có comment, vì cổng `TestCanonicalSchemaCommentsAreMeaningful` (`skill:23`) |
| 3 | xoá mềm `deleted_at` + `deleter_id` | `skill:63-69` | chỉ ghi `deleted_at` ở bảng xoá mềm **thật** (§2.2 cột "xoá"); ở bảng "dự phòng" mọi truy vấn lọc `deleted_at IS NULL` (`chat:33`), nên đặt giá trị sẽ làm dữ liệu biến mất khỏi giao diện |
| 4 | đặt tên có tiền tố theo bảng | `skill:71-75` | chỉ cần đọc đúng tên (`connection_*`, `contact_*`, `message_*`…) |
| 5 | tách bảng: cột nóng, cột nặng tách riêng | `skill:77-83`, `skill:195` | một dòng `zalo_workgpt_conversation` cũ tách thành 4 bảng: `conversations`, `conversation_settings`, `conversation_read_state`, `conversation_inbox` |
| 6 | kiểu và độ dài vừa đủ | `skill:85-98`, `skill:188` | `varchar(n)` cũ → `text` + `CHECK` độ dài; `timestamp` không múi giờ → `timestamptz`; `integer` → `bigint` |
| 7 | mặc định `NOT NULL`, NULL phải có lý do | `skill:100-106` | chuỗi `''` của hệ cũ → NULL ở cột cho phép NULL; cột `NOT NULL` không có nguồn → §5.3 |
| 8 | chỉ mục trên cột ít trùng, tên `idx_` | `skill:108-121` | không ảnh hưởng dữ liệu; nạp lô lớn thì có thể tạo chỉ mục sau (CHƯA ĐO) |
| 9 | giữ 3NF; phá chuẩn phải có lý do | `skill:123-126` | hệ cũ phi chuẩn (`last_*` ở hội thoại, `zalo_workgpt_messages_latest`, `unread` ở 4 chỗ) → chỉ nạp nguồn sự thật; bản chiếu dựng lại |
| B.11 | khoá `GENERATED ALWAYS AS IDENTITY` từ chối id có sẵn nếu thiếu `OVERRIDING SYSTEM VALUE` | `skill:198` | có hai đường: DB cấp id mới kèm bảng ánh xạ, hoặc `OVERRIDING SYSTEM VALUE` kèm `setval` (khuôn `application/internal/platform/bootstrap/benchmark_fixture.go:317-338`, `:470`) |
| B.12 | enum = `smallint`/`text` + `CHECK` + comment từng giá trị | `skill:199` | mọi enum chuỗi tự do của hệ cũ phải qua bảng chuẩn hoá ở §6 |
| D | ngoại lệ: bảng sự kiện, con trỏ, bản chiếu không gắn cột luật 1 và 3 nếu không ai ghi | `skill:232-237` | các cột audit "luôn NULL" (76/164 comment, `skill:24`) cứ để NULL, không bịa giá trị |

`application/CLAUDE.md:70-74` tóm tắt lại 9 luật và thêm: "State/control/work không áp entity lifecycle máy móc".
`application/CLAUDE.md:98`: "không copy bot/AI/schema từ zalo-be". Câu này ảnh hưởng tới Q9.

### 2.2 Kiểm kê 36 bảng

Chung cho mọi bảng: **cột thời gian đều `timestamptz`**, trừ một cột `date` là `provider_contacts.contact_birth_date`
(grep ở §9 phần lệnh vỏ). 23 bảng có khoá `bigint GENERATED ALWAYS AS IDENTITY`, 10 bảng khoá ghép, 3 bảng khoá đặc biệt.
31 bảng có `tenant_id text`, mọi khoá ngoại trong phạm vi tenant đều **ghép** `(tenant_id, …)`. 32 bảng có `deleted_at`.
Cột audit chung `version bigint`, `creator_id`, `modifier_id`, `created_at`, `updated_at`; trigger `portal_touch_updated_at` (`portal:3-8`).

| bảng (`tệp:dòng`) | khoá chính | tenant | khoá ngoại | CHECK / enum / UNIQUE | cột thời gian riêng | xoá |
|---|---|---|---|---|---|---|
| portal_users (`portal:10`) | id identity | không (toàn cục) | creator/modifier/deleter → portal_users | sso_issuer, sso_subject 1..255; user_name 1..100; email chữ thường 3..320; UNIQUE(sso_issuer,sso_subject) | user_last_login_at | **mềm thật** (`portal:47`: không đăng nhập được) |
| portal_accounts (`portal:50`) | id identity | `tenant_id` 1..128 | portal_user_id → portal_users; (tenant,creator\|modifier\|deleter) → portal_accounts | `account_status IN (1,2)`: 1 ACTIVE, 2 DISABLED (`portal:84`); UNIQUE(tenant,portal_user_id) | — | **mềm thật** |
| portal_sessions (`portal:94`) | id identity | `tenant_id` NULL được | portal_user_id → portal_users; (tenant,account,user) → portal_accounts | token_hash 32 byte UNIQUE; (tenant NULL) = (account NULL) | session_expires_at, session_revoked_at | không; thu hồi = `session_revoked_at` (`portal:93`) |
| portal_login_states (`portal:126`) | login_state_hash bytea | không | — | hash 32 byte; verifier 43..128 | login_expires_at | xoá cứng khi dùng (`portal:125`) |
| provider_namespaces (`chat:2`) | id identity | có, 1..128 | — | `provider_type IN ('ZALO','MESSENGER','WHATSAPP','FAKE')`; `namespace_kind IN ('account')`; UNIQUE(tenant,type,kind,key) | — | dự phòng, luôn NULL (`chat:15`) |
| provider_connections (`chat:17`) | id identity | có | (tenant,owner) → portal_accounts; (tenant,namespace) → provider_namespaces | external_uid 1..512; name 1..100; UNIQUE(tenant,namespace,external_uid) | — | dự phòng; mọi câu đọc lọc `deleted_at IS NULL` (`chat:33`) |
| provider_contacts (`chat:35`) | id identity | có | (tenant,namespace) → provider_namespaces | provider_uid 1..255; `contact_gender IN (1,2,3)`; UNIQUE(tenant,namespace,uid) | contact_birth_date **date** | dự phòng (`chat:55`) |
| provider_connection_shares (`chat:57`) | (tenant, connection, account) | có | → provider_connections; → portal_accounts | `scope IN ('ALL','SELECTED')`; quyền khác ⇒ có `can_view` | share_revoked_at | thu hồi = `share_revoked_at` |
| conversations (`chat:76`) | id identity | có | → provider_connections; (tenant,direct_peer) → provider_contacts | `conversation_type IN (1,2)` + direct ⇔ có peer; UNIQUE(tenant,connection,external_key) | — | "Không xoá" (`chat:77`) |
| provider_share_conversations (`chat:96`) | (tenant, connection, account, conversation) | có | → shares; (tenant,connection,conversation) → conversations | — | — | xoá cứng khi PUT danh sách (`chat:97`) |
| conversation_participants (`chat:110`) | id identity | có | → conversations, provider_contacts, provider_connections | `participant_kind IN ('CONTACT','CONNECTION')`, đúng một cột; unique một phần `chat:391-392` | — | rời nhóm = `participant_active=false` (`chat:111`) |
| conversation_read_state (`chat:127`) | (tenant, conversation) | có | → conversations | read_seq ≥ 0; seen_seq ≥ read_seq; clear_before_seq ≥ 0 | — | dự phòng |
| conversation_settings (`chat:143`) | (tenant, conversation) | có | → conversations | — | setting_pinned_at, setting_muted_until, setting_archived_at | dự phòng |
| messages (`chat:160`) | id identity | có | → conversations; (tenant,conv,sender) → participants; sent_by → portal_accounts; (tenant,conv,reply_seq) → messages(seq) | seq > 0; content ≤ 16 384 byte; `content_type IN (text,image,file,video,link,card,sticker)`; payload object ≤ 8 KiB; text ⇔ payload NULL (trừ status 2); `message_status IN (1,2)`; UNIQUE(tenant,conv,seq) | message_sent_at, message_ingested_at, message_edited_at | `deleted_at` = giờ thu hồi, đi cùng status 2 (`chat:182`) |
| message_ingestion_keys (`chat:190`) | (tenant, connection, conv, direction, key) | có | (tenant,message) → messages | `direction IN ('INBOUND','OUTBOUND','ECHO')`; key 1..255 | — | dự phòng; retention không dọn (`chat:191`) |
| conversation_events (`chat:210`) | event_id identity | có | → conversations | seq > 0; schema_version = 1; `event_type` không CHECK (17 mã, `chat:217`); UNIQUE(tenant,conv,seq) | event_published_at | dự phòng |
| conversation_inbox (`chat:231`) | (tenant, conversation) | có | → conversations; (tenant,connection,conv) → conversations | 6 cột tin cuối cùng NULL hoặc cùng có giá trị | last_message_at, inbox_activity_at | dự phòng; bản chiếu dựng lại được (`chat:232`) |
| outbound_deliveries (`chat:255`) | id identity | có | → messages; → provider_connections | hình dạng payload; `delivery_state` 8 giá trị; UNIQUE(tenant,message,connection); unique request_key (`chat:478`) | next_attempt_at, claim_until | không dùng; retention xoá cứng (`chat:274`) |
| provider_message_receipts (`chat:276`) | id identity | có | → messages (không FK connection) | `receipt_kind IN (SENT,DELIVERED,READ,FAILED)`; UNIQUE(tenant,connection,event_key) | receipt_provider_at | dự phòng |
| conversation_hidden_messages (`chat:293`) | (tenant, conv, seq) | có | → messages(tenant,conv,seq) | — | — | dự phòng |
| conversation_hidden_ranges (`chat:306`) | id identity | có | → conversations | int8range hữu hạn, đầu > 0 | — | dự phòng |
| tags (`chat:320`) | id identity | có, 1..128 | — | tag_name 1..80; unique tên **còn sống** (`chat:405`) | — | **mềm thật**, có kiểm version (`chat:321`) |
| conversation_tags (`chat:334`) | (tenant, conv, tag) | có | → conversations; → tags | — | — | bỏ gắn = xoá cứng (`chat:335`) |
| portal_devices (`chat:347`) | id identity | có | → portal_accounts | device_key 1..64 byte; UNIQUE(tenant,account,key) | device_last_ack_at | xoá cứng (30 ngày / quá 8 thiết bị, `chat:348`) |
| conversation_device_state (`chat:362`) | (tenant, conv, device) | có | → conversations; → portal_devices ON DELETE CASCADE | delivered_seq ≥ 0 | — | xoá theo thiết bị |
| timeline_state (`chat:379`) | scope_key boolean (một dòng) | không | — | epoch > 0 | — | — |
| provider_commands (`chat:408`) | id identity | có | (tenant,connection,conv) → conversations; → messages; creator/modifier/deleter → portal_accounts (`chat:456-458`) | `command_type IN (edit,delete,mark-read,react)`; `command_state` 6 giá trị | next_attempt_at, claim_until | huỷ mềm dự phòng; retention xoá cứng (`chat:450`) |
| provider_connection_pacing (`chat:464`) | (tenant, connection) | có | → provider_connections | — | pacing_next_send_at | dự phòng |
| provider_incoming_events (`chat:481`) | id identity | có | (tenant,connection,conv) → conversations; → messages; creator/modifier/deleter → portal_accounts | state 5 giá trị; `kind IN (MESSAGE,EDIT,DELETE,REACTION)`; target_key ⇔ kind ≠ MESSAGE; payload ≤ 64 KB | next_attempt_at, claim_until | không dùng; retention xoá cứng (`chat:551`) |
| storage_objects (`chat:553`) | id identity | có | → conversations; uploader → portal_accounts; attached_message → messages | `object_kind IN (image,video,file)`; `object_state` 6 giá trị + luật vòng đời | upload_expires_at, expires_at | không dùng; vòng đời theo `object_state` (`chat:580`) |
| message_reactions (`chat:584`) | id identity | có | → messages; (tenant,conv,reactor) → participants; reacted_by/creator/modifier/deleter → portal_accounts | `reaction_code ~ '^[a-z0-9_:+-]{1,32}$'` hoặc NULL; UNIQUE(tenant,message,reactor) | reaction_source_at | không dùng: gỡ = code NULL (`chat:624`) |
| portal_notifications (`chat:626`) | id identity | có | → portal_accounts; (tenant,conv,seq) → messages(seq) | `notification_type IN ('MESSAGE_RECEIVED')`; UNIQUE(tenant,recipient,conv,seq) | notification_read_at | không dùng; xoá cứng theo hạn (`chat:643`) |
| provider_external_events (`ext:2`) | id identity | có | → provider_connections; owner → portal_accounts | thread_type 1,2; kind 4 giá trị; state 6 giá trị; claim token ⇔ PROCESSING | next_attempt_at, claim_until | **không có** `deleted_at`; retention xoá cứng (`ext:33`) |
| provider_event_log (`ext:72`) | id identity | có | → provider_connections | `event_channel` 19 giá trị; payload ≤ 64 KB | — | dự phòng (`ext:101`) |
| event_quarantines (`quar:2`) | id identity | không (vận chuyển toàn cục, `quar:1`) | modifier_id → portal_accounts(id), **một cột** (`quar:43`) | reason 4 giá trị; resolution `REBUILT` | quarantine_resolved_at | không dùng; retention xoá cứng (`quar:38`) |
| schema_version (`ver:3`) | scope_key boolean | không | — | schema_version > 0 (hiện là 6, `ver:14`) | — | — |

### 2.3 Bất biến mà bộ chuyển phải giữ

chat-crm đã có một "bộ nạp lô" thật là fixture benchmark, kèm danh sách bất biến "runtime phụ thuộc"
(`application/internal/platform/bootstrap/benchmark_fixture.go:509-524`). Bộ chuyển nên chép khuôn và chép cả phép kiểm:

1. Một tin có đúng một event `MESSAGE_CREATED` với `event_seq = message_seq` (`:519`; khi chạy thật, seq của event được cấp
   trước rồi tin dùng lại số đó, `application/internal/service/chat_transaction_service.go:150`).
2. `conversation_latest_seq` = max `event_seq` của room (`:514`). Bộ đếm chung cho tin và event, không có khe (`chat:87`).
3. `conversation_inbox.last_event_seq` = `conversation_latest_seq` (`:520`).
4. `conversation_member_count` = 1 + số participant CONTACT (`:518`).
5. Hướng khoá ingestion (`chat_transaction_service.go:81-91`): tin khách gửi tới → `INBOUND` + id tin provider; tin chính tài khoản
   gửi từ thiết bị khác → `ECHO` + id tin provider; tin gửi từ portal → `OUTBOUND` + `"<account_id>:<khoá client>"`.
6. Namespace Zalo: `namespace_external_key = connection_external_uid = uid Zalo` (`application/internal/service/provider/zalo_login_strategy.go:164`),
   `namespace_kind='account'` (`application/internal/repository/chat_connections_repository.go:13-17`). Một namespace không được có
   connection sống của owner khác trong cùng tenant (`chat_connections_repository.go:19-26`).
7. Nạp có id thì dùng `OVERRIDING SYSTEM VALUE` rồi `setval` (`benchmark_fixture.go:317-338`, `:470`).

Còn `provider_incoming_events` (`:523`, "inbound journaled") và `outbound_deliveries` (`:522`, "outbound delivered"): runtime xoá cứng chúng theo
retention (`chat:551`, `chat:274`), nên không thể là bất biến bắt buộc cho dữ liệu cũ. Xem M81 ở §4.

---

## 3. AC-02 — Schema cũ: 160 bảng theo miền, kèm số dòng

Số dòng **chính xác** (`count(*)` từng bảng, S01). Phân nhóm bằng một câu `CASE` duy nhất (S02), không bảng nào rơi vào nhóm
"chưa xếp". Ngoài 11 miền brief gợi ý, khảo sát thêm 3 nhóm vì có dữ liệu thật và không lọt vào nhóm nào trong 11 miền:
*tài khoản & tổ chức*, *chiến dịch*, *thông báo & SLA*.

| nhóm | bảng | có dữ liệu | dòng | bảng (số dòng) |
|---|---|---|---|---|
| 01 tài khoản & tổ chức | 9 | 8 | 674 | zalo_workgpt_account_and_bot 306, zalo_workgpt_login_session 170, zalo_workgpt_customer 117, zalo_workgpt_customer_manager_bot 52, zalo_workgpt_account_google_login 23, organization_members 3, organizations 2, organization_bots 1, zalo_agent_accounts 0 |
| 02 bot & kênh | 18 | 14 | 478 | zalo_workgpt_bot 305, fb_page_comment 70, fb_page_post 47, zalo_workgpt_customs_web_bot 15, fb_page_reaction 9, bot_connection_state 8, zalo_workgpt_bot_access_token_facebook 5, bot_channel_session 4, shopee_bridge_conversation 4, fb_page_sync_state 3, zalo_workgpt_bot_automation_providers 3, line_session 2, zalo_workgpt_bot_zalo_oa_config 2, zalo_workgpt_facebook_secret_key 1, bot_channel_session_key 0, marketplace_shop 0, shopee_bridge_command 0, zalo_workgpt_webhook_facebook 0 |
| 03 khách & liên hệ | 5 | 5 | 7.778 | zalo_workgpt_bot_connect_user 5.331, zalo_workgpt_user_chat 2.391, zalo_identity_link 30, zalo_identity 21, zalo_view_key 5 |
| 04 hội thoại | 9 | 9 | 34.618 | zalo_workgpt_group_detail 22.144, zalo_workgpt_conversation 7.061, zalo_workgpt_group 4.084, zalo_workgpt_messages_latest 1.071, zalo_workgpt_tag_user 144, zalo_workgpt_tag 91, zalo_workgpt_tag_zalo_sync 15, bot_conv_feature 5, conv_permission 3 |
| 05 tin nhắn | 5 | 5 | 92.917 | zalo_workgpt_messages 92.356, zalo_workgpt_message_reactions 469, zalo_workgpt_pinned_messages 73, zalo_workgpt_bot_message_templates 18, zalo_workgpt_max_messages_id 1 |
| 06 tệp | 4 | 3 | 6.943 | zalo_workgpt_google_storage_upload 6.816, media_dedup 112, zalo_workgpt_user_documents 15, media_storage_optout 0 |
| 07 audit | 4 | 3 | 1.227 | zalo_workgpt_audit_messages 1.189, master_access_log 36, zalo_workgpt_audit_filters 2, agent_api_call_log 0 |
| 08 cuộc gọi | 12 | 3 | 696 | zalo_workgpt_call_logs 653, callcenter_cdrs 41, zalo_workgpt_callcenter_config 2; 0 dòng: agent_call, ai_call_audio, ai_call_campaign_targets, ai_call_campaigns, ai_call_feedback, ai_call_script_versions, ai_call_scripts, call_transcripts, callcenter_ai_settings |
| 09 CRM (phễu, phân công, đồng bộ) | 23 | 6 | 271 | chat_funnel_logs 168, conv_assignment_log 67, funnel_stages 27, hubspot_portal_config 5, crm_person_links 2, crm_persons 2; 0 dòng: conv_agent_setting, conv_agent_state, conv_assignment, crm_activities, crm_backfill_state, crm_merge_suggestions, crm_order_counters, crm_order_fulfilments, crm_order_items, crm_orders, crm_payments, crm_products, crm_settings, zalo_workgpt_cskh_staff, zalo_workgpt_group_cskh_standby, zalo_workgpt_sync_to_abms, zalo_workgpt_sync_to_abms_custom |
| 10 AI | 23 | 12 | 1.447 | zalo_workgpt_setting_bot_reply_group 1.021, zalo_workgpt_manager_option_workflow 134, zalo_workgpt_prompt 131, ai_assist_usage 54, zalo_workgpt_customer_document 39, ai_assist_summary_cache 25, ai_assist_suggestions 15, zalo_workgpt_n8n_image_config 13, ai_extension_installs 9, ai_extension_catalog 4, ai_assist_feedback 1, zalo_workgpt_system_prompt 1; 0 dòng: agent_api_key, ai_assist_bot_config, ai_assist_telemetry, ai_export_jobs, ai_extension_usage, ai_reengage_log, bot_external_responder, zalo_workgpt_auto_bot_off_state, zalo_workgpt_n8n_bot_used_request, zalo_workgpt_n8n_customer_request_config, zalo_workgpt_prompt_history |
| 11 thanh toán & gói | 15 | 8 | 448 | zalo_workgpt_bot_slot_config 238, zalo_workgpt_bot_quantity 100, zalo_workgpt_manager_payment_history 59, ai_pricing_items 23, ai_cost_rates 12, zalo_workgpt_customer_features 9, zalo_workgpt_manager_payment 6, ai_pricing_versions 1; 0 dòng: ai_credit_accounts, ai_credit_tx, ai_extension_orders, ai_wallet_tx, ai_wallets, zalo_workgpt_bot_request_count, zalo_workgpt_token |
| 12 chiến dịch | 12 | 11 | 4.110 | zalo_workgpt_campaign_history 1.897, zalo_workgpt_campaign_setup_uid 941, zalo_workgpt_campaign_manager_history 420, zalo_workgpt_campaign 264, zalo_workgpt_campaign_setup_content 209, zalo_workgpt_campaign_setting 206, zalo_workgpt_campaign_receiver_group_member 136, zalo_workgpt_campaign_receiver_group 19, zalo_workgpt_campaign_config_bot 8, zalo_workgpt_campaign_setup_template_content 6, zalo_workgpt_campaign_history_message_today 4, zalo_workgpt_campaign_config_payment_bot 0 |
| 13 thông báo & SLA | 8 | 7 | 985 | zalo_workgpt_notification 845, zalo_workgpt_care_reminder_notification 89, zalo_workgpt_sla_notification_log 28, mobile_push_devices 8, config_notification_message 6, zalo_workgpt_bot_death_notification_config 5, zalo_workgpt_time_sla 4, zalo_workgpt_sla_pending 0 |
| 14 hệ thống | 13 | 10 | 304 | zalo_workgpt_timezone 98, zalo_workgpt_customer_timezone_config 74, bak_zaloteam_bot 36, bak_zaloteam_slot_config 36, zalo_workgpt_cors_domain 24, bak_zaloteam_bot_quantity 21, master_access 8, zalo_workgpt_feature_popup 3, zalo_workgpt_feature_popup_click 2, zalo_workgpt_feature_popup_ignore 2, bak_zaloteam_auto_bot_off_state 0, bak_zaloteam_manager_payment 0, bak_zaloteam_sync_abms 0 |
| **tổng** | **160** | **104** | **152.896** | |

Đặc điểm của schema cũ (đo bằng S04 và grep trên `schema_goc.sql`, lệnh ở §9):
- 0/160 bảng có `COMMENT`; trong dump chỉ có 3 dòng `COMMENT ON`, thuộc schema và extension (`goc:33,47,61`).
- 154 PRIMARY KEY; 6 bảng không có PK, đều là `bak_zaloteam_*`. 67 FOREIGN KEY, 34 chỉ mục UNIQUE, 138 chỉ mục thường.
- Không có khái niệm tenant: phạm vi nằm rải ở `customer_id` (người dùng portal) và `row_bot_id` (bot).
- Khoá là `integer` serial. Khoá nghiệp vụ là chuỗi `varchar(255)` không ràng buộc (`bot_id`, `user_id`, `group_id` = uid hoặc id phía provider).
- Enum là `varchar` tự do; các bảng lõi không có `CHECK` nào.
- Thời gian lẫn kiểu: 73 cột `timestamp without time zone` nằm ở 38 bảng (56 cột thuộc các bảng `zalo_workgpt_*`, gồm mọi
  bảng lõi trong ánh xạ). Các bảng `zalo_workgpt_*` cũng có 13 cột `timestamptz` (bảng mới hơn như call_logs; `user_chat.fb_uid_at`).
  Toàn DB: 158 cột `timestamptz`, 3 cột `date`, 4 cột `varchar`, 1 cột `text` (S04).
- Có một ràng buộc lạ: `zalo_workgpt_user_chat.uid` **duy nhất toàn bảng** (`goc:8698`) và là đích FK của
  `zalo_workgpt_bot_connect_user.user_id` (`goc:9047`). Trong khi đó UID Zalo là "theo tài khoản đang xem" (`chat:42`).

---

## 4. AC-03 — Ánh xạ cột

### 4.1 Quyết định cấp bảng (25 bảng cũ có dữ liệu và có chỗ nhận)

| bảng cũ | dòng | đích | quyết định |
|---|---|---|---|
| zalo_workgpt_customer | 117 | portal_users + portal_accounts | chuyển; chờ Q2 (tenant) và Q3 (SSO) |
| zalo_workgpt_account_google_login | 23 | portal_users.user_email | chỉ dùng để khớp SSO (Q3); `token` không chuyển |
| zalo_workgpt_login_session | 170 | portal_sessions | không chuyển (M10) |
| organizations, organization_members, organization_bots | 2, 3, 1 | tenant | chờ Q2 |
| zalo_workgpt_customer_manager_bot | 52 | trùng quan hệ owner | không chuyển (M12) |
| zalo_workgpt_account_and_bot | 306 | provider_connections.owner, provider_connection_shares | chuyển |
| conv_permission | 3 | provider_share_conversations | chuyển |
| zalo_workgpt_bot | 305 | provider_namespaces + provider_connections | chuyển bot có uid, thuộc 3 kênh hỗ trợ, có owner; chờ Q4, Q5 |
| zalo_workgpt_user_chat | 2.391 | provider_contacts | chuyển, tách theo namespace |
| zalo_workgpt_bot_connect_user | 5.331 | cặp (namespace, uid) của provider_contacts | chuyển cặp; các cột CRM không có chỗ nhận (§5.2) |
| zalo_identity, zalo_identity_link | 21, 30 | provider_global_id | không chuyển, vì thừa (M40) |
| zalo_workgpt_conversation | 7.061 | conversations + settings + read_state (+ inbox dựng lại) | chuyển; phòng không có tin: Q4 |
| zalo_workgpt_group | 4.084 | conversations loại 2 | chuyển phần có hội thoại (1.169 nhóm không có hội thoại cũng không có tin, S47) |
| zalo_workgpt_group_detail | 22.144 | conversation_participants + provider_contacts | chuyển |
| zalo_workgpt_messages_latest | 1.071 | conversation_inbox | không chuyển, dựng lại (M52) |
| zalo_workgpt_tag, zalo_workgpt_tag_user | 91, 144 | tags, conversation_tags | chuyển |
| zalo_workgpt_messages | 92.356 | messages + message_ingestion_keys + conversation_events | chuyển 80.945; chờ Q4, Q5 |
| zalo_workgpt_message_reactions | 469 | message_reactions | chuyển |
| zalo_workgpt_google_storage_upload | 6.816 | `message_payload.url`, không vào storage_objects | chờ Q6 |
| zalo_workgpt_setting_bot_reply_group | 1.021 | conversation_settings.setting_ai_reply | chờ Q9 |
| zalo_workgpt_notification | 845 | portal_notifications | không chuyển (M93) |

**Đề xuất kỹ thuật về khoá** (người viết bộ chuyển tự quyết, không cần hỏi chủ dự án):
- Dùng id mới do DB cấp, kèm bảng ánh xạ `old → new` cho từng loại thực thể, đặt **ngoài** schema canonical.
- Lý do: connection, contact và tag gộp hoặc tách nhiều-một, một-nhiều (M13, M27, M57), nên không giữ được id cũ cho mọi bảng.
  Trộn hai kiểu (giữ id cũ ở bảng này, id mới ở bảng kia) làm khó gỡ lỗi hơn.
- CHƯA ĐO: cổng so catalog của `scripts/app.sh upgrade` (`application/CLAUDE.md:38`) có chấp nhận một schema phụ nằm cạnh
  schema canonical hay không. Cần kiểm trước khi chọn nơi đặt bảng ánh xạ.

### 4.2 A — Danh tính, tenant

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M01 | zalo_workgpt_customer.id (`goc:3752`) | portal_users.id (`portal:11`) | ĐỔI-KHOÁ int → identity mới + ánh xạ | CHẮC | 1 customer = 1 danh tính; hàng có tồn tại hay không phụ thuộc Q3 |
| M02 | zalo_workgpt_customer.user_name (`goc:3755`) | portal_users.user_name (`portal:14`), portal_accounts.account_name (`portal:54`) | GIỮ | CHẮC | varchar(50) lọt trần 1..100; 0/117 rỗng (S54) |
| M03 | zalo_workgpt_customer.mail (`goc:3757`) | portal_users.user_email (`portal:15`) | KIỂU `lower()`, `''` → NULL | NGHI | cột đích chỉ nhận email "SSO báo đã xác minh" (`portal:39`); 2 mail chưa chữ thường, 4 thiếu (S54); chốt theo Q3 |
| M04 | zalo_workgpt_customer.avatar (`goc:3768`) | portal_users.user_avatar_url (`portal:16`) | GIỮ | CHẮC | 5/5 giá trị là http(s), còn lại NULL (S46) |
| M05 | zalo_workgpt_customer.created_at (`goc:3759`) | portal_users.created_at (`portal:21`), portal_accounts.created_at (`portal:59`) | KIỂU naive → `AT TIME ZONE 'UTC'`; NULL → giờ chạy | NGHI | múi giờ mới đo trên 2 cột khác (§6 D21); 7 NULL (S54) |
| M06 | zalo_workgpt_customer.deleted (`goc:3764`) | portal_accounts.account_status (`portal:55`, `:84`) | ENUM true → 2 (DISABLED), còn lại → 1 | NGHI | 1 true, 2 NULL (S54); chọn DISABLED thay vì `deleted_at` vì không có giờ xoá và vẫn giữ FK attribution |
| M07 | (suy) | portal_accounts.tenant_id (`portal:52`) | SUY-TENANT | CHƯA RÕ | Q2 |
| M08 | zalo_workgpt_customer.id (`goc:3752`) | portal_accounts.portal_user_id (`portal:53`) | ĐỔI-KHOÁ qua M01 | CHẮC | UNIQUE(tenant_id, portal_user_id) (`portal:64`): mỗi tenant một membership |
| M09 | zalo_workgpt_account_google_login.email (`goc:2628`) | portal_users.user_email (`portal:15`) khi mail thiếu; khoá để khớp SSO | GIỮ `lower()` | NGHI | 18/23 trùng mail customer (S54); `token` (`goc:2630`) là bí mật, không chuyển |
| M10 | zalo_workgpt_login_session.* (`goc:4204-4219`) | portal_sessions (`portal:94`) | KHÔNG CHUYỂN | CHẮC | đích chỉ lưu SHA-256 của token do chat-crm cấp (`portal:96`, `:115`); phiên cũ là refresh token trên Redis (`prisma:1634`, `:1640`), không có gì để băm; người dùng đăng nhập lại |
| M11 | organizations (`goc:2406`), organization_members (`goc:2364`), organization_bots (`goc:2352`) | tenant (`portal:52`) | SUY-TENANT | CHƯA RÕ | 2 tổ chức, đều `is_personal`; 3 thành viên (S22); Q2 |
| M12 | zalo_workgpt_customer_manager_bot (`goc:3860-3865`) | — | KHÔNG CHUYỂN | NGHI | 47/52 trùng owner ở account_and_bot; 5 dòng chưa rõ nghĩa; 1 dòng trỏ customer không tồn tại (S39). Kiểm: đọc mã Node dùng bảng này |

### 4.3 B — Bot → namespace + connection, chia sẻ

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M13 | zalo_workgpt_bot.id (`goc:2766`) | provider_connections.id (`chat:17`, `:20`) | ĐỔI-KHOÁ nhiều → một: gộp các bot cùng (tenant, provider_type, uid) | CHẮC | UNIQUE(tenant_id, provider_namespace_id, connection_external_uid) (`chat:17`); 20 uid lặp trên 69 dòng (S19) |
| M14 | zalo_workgpt_bot.channel_type (`goc:2769`) | provider_namespaces.provider_type (`chat:2`, `:7`) | ENUM `lower(trim())`: zalo → ZALO, messenger → MESSENGER, whatsapp → WHATSAPP | CHẮC | 221/305 bot thuộc 3 giá trị (S05, S40); 84 bot kênh khác → §5, Q5 |
| M15 | (hằng) | provider_namespaces.namespace_kind (`chat:8`) | SINH `'account'` | CHẮC | đường ghi duy nhất cũng ghi `'account'` (`chat_connections_repository.go:13-14`) |
| M16 | zalo_workgpt_bot.uid (`goc:2767`) | provider_namespaces.namespace_external_key (`chat:9`) + provider_connections.connection_external_uid (`chat:24`) | GIỮ, cả hai = uid | CHẮC (ZALO) | `zalo_login_strategy.go:164`; 172 bot có uid NULL (S19) thì không tạo được connection (§5.3) |
| M17 | zalo_workgpt_bot.uid (MESSENGER, WHATSAPP) | như M16 | GIỮ | NGHI | hai kênh chỉ có mock (`application/CLAUDE.md:98`), nghĩa của namespace chưa định; kiểm khi có adapter thật |
| M18 | zalo_workgpt_bot.name (`goc:2773`) | provider_connections.connection_name (`chat:25`) | GIỮ; NULL hoặc `''` → uid | NGHI | 176/305 thiếu tên (S40); 0 dòng > 100; cách điền thay chưa chốt |
| M19 | zalo_workgpt_bot.avatar (`goc:2774`) | provider_connections.connection_avatar_url (`chat:26`) | GIỮ | CHẮC | cùng nghĩa; 84 dòng có giá trị (S40) |
| M20 | zalo_workgpt_bot.is_deleted (`goc:2778`) | connection_enabled (`chat:27`) / deleted_at (`chat:33`) | ENUM | CHƯA RÕ | Q4: 100/305 bot có is_deleted (S19); tin của bot đã xoá là 57.140, trong đó 54.445 tin chuyển được về mặt khoá (S20, S51) |
| M21 | zalo_workgpt_account_and_bot.customer_id với share_rule='admin' (`goc:2588`, `:2591`) | provider_connections.owner_portal_account_id (`chat:17`, `:22`) | ĐỔI-KHOÁ customer → membership | CHẮC | 296 dòng admin; 0 bot có > 1 admin; 9 bot không có admin (S21, S38) |
| M22 | zalo_workgpt_account_and_bot.customer_id với share_rule='share' (`goc:2588`, `:2591`) | provider_connection_shares.portal_account_id (`chat:57`, `:62`) | ĐỔI-KHOÁ | CHẮC | 10 dòng (S21); FK (tenant_id, portal_account_id) buộc người nhận có membership trong cùng tenant (`chat:57`), xem Q2 |
| M23 | zalo_workgpt_account_and_bot.share_mode (`goc:2590`) | share_can_view, share_can_send, share_can_edit_message, share_can_delete_message (`chat:63-66`) | ENUM view_only → (t,f,f,f); full_access → (t,t,t,t); chat → (t,t,?,?) | NGHI | 3 view_only, 3 chat, 4 full_access (S21); chưa rõ 'chat' có cho sửa hay thu hồi không. Kiểm: đọc mã Node |
| M24 | zalo_workgpt_account_and_bot.conv_share_scope (`goc:2595`) | share_conversation_scope (`chat:67`) | ENUM all → ALL, custom → SELECTED, NULL → ALL | NGHI | 2 dòng share có scope NULL (S21); cột đích mặc định 'ALL' (`chat:57`) |
| M25 | conv_permission (row_bot_id, user_id, customer_id) (`goc:1501-1509`) | provider_share_conversations (`chat:96`, `:99-102`) | ĐỔI-KHOÁ (bot, uid) → room | CHẮC | 3/3 thuộc share 'custom' và 3/3 tìm được room (S38) |
| M26 | bot_connection_state.state (`goc:1099`) | provider_connections.connection_enabled (`chat:27`) | ENUM | NGHI | chỉ 8 dòng (S53); khi chuyển không kèm credential (Q7), đề xuất `false` cho tới khi quét QR lại |

### 4.4 C — Liên hệ

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M27 | cặp (row_bot_id, user_id) của zalo_workgpt_bot_connect_user (`goc:2864`, `:2858`) và zalo_workgpt_conversation loại USER (`goc:3659`, `:3662`) | provider_contacts (tenant_id, provider_namespace_id, provider_uid) (`chat:35`, `:40`, `:42`) | ĐỔI-KHOÁ một → nhiều: một dòng user_chat (uid duy nhất toàn bảng, `goc:8698`) thành một contact cho mỗi namespace đã thấy uid đó | CHẮC | UID Zalo theo tài khoản đang xem (`chat:42`); 34 uid nối với > 1 bot uid, 86 global_id có > 1 uid (S42) |
| M28 | zalo_workgpt_group_detail (group_id, user_id) qua bot của nhóm (`goc:4154-4155`, `goc:4098`) | provider_contacts (`chat:35`) | ĐỔI-KHOÁ | NGHI | 40 group_id có > 1 bot uid (S31): không biết uid thành viên thuộc góc nhìn nào. Kiểm: đối chiếu với uid người gửi tin nhóm theo từng bot |
| M29 | zalo_workgpt_user_chat.uid (`goc:5167`) | provider_uid (`chat:42`) | GIỮ | CHẮC | 0 dòng > 255 (S32) |
| M30 | zalo_workgpt_user_chat.global_id (`goc:5168`) | provider_global_id (`chat:43`) | `''` → NULL | CHẮC | 77 dòng `''` (S33) |
| M31 | zalo_workgpt_user_chat.name (`goc:5169`) | contact_name (`chat:44`) | `''` → NULL | CHẮC | 96 dòng rỗng hoặc NULL (S32) |
| M32 | zalo_workgpt_user_chat.avatar (`goc:5170`) | contact_avatar_url (`chat:45`) | GIỮ | CHẮC | cùng nghĩa |
| M33 | zalo_workgpt_user_chat.phone (`goc:5171`) | contact_phone (`chat:46`) | `''` → NULL | CHẮC | 2.093 dòng `''`; 256 dòng còn lại khớp `^\+?[0-9]{6,20}$` (S33) |
| M34 | zalo_workgpt_user_chat.email (`goc:5175`) | contact_email (`chat:47`) | `''` → NULL | CHẮC | 892 dòng `''`; cột đích ghi rõ "không xác minh" (`chat:47`) |
| M35 | zalo_workgpt_user_chat.gender (`goc:5172`) | contact_gender (`chat:48`) | ENUM ? | CHƯA RÕ | Q8 |
| M36 | zalo_workgpt_user_chat.dob (`goc:5173`) | contact_birth_date (`chat:49`) | KIỂU text → date | NGHI | 762 dạng D/M/YYYY, 3 ISO; 371 dạng DD/MM không năm → NULL (S32, S33). Kiểm thứ tự ngày/tháng bằng các giá trị > 12 |
| M37 | (namespace) | provider_contacts.provider_type (`chat:41`) | SINH, chép từ namespace | CHẮC | theo comment `chat:41`; **không** lấy user_chat.channel_type (143 NULL, 19 'ZALO'; S05) |
| M38 | zalo_workgpt_user_chat.created_at (`goc:5176`) | provider_contacts.created_at (`chat:53`) | KIỂU naive → UTC | NGHI | múi giờ (D21) |
| M39 | zalo_workgpt_group_detail.user_name, user_avatar (`goc:4157`, `:4156`) | contact_name, contact_avatar_url (`chat:44-45`) cho thành viên không có trong user_chat | GIỮ | NGHI | 18.070/22.144 thành viên không có trong user_chat (S31: 4.074 có); tên có thể là biệt danh trong nhóm |
| M40 | zalo_identity.global_id qua zalo_identity_link (`goc:2509`, `:2540-2543`) | provider_global_id (`chat:43`) | KHÔNG CHUYỂN, thừa | CHẮC | 30/30 trùng user_chat.global_id (S46) |

### 4.5 D — Hội thoại, thành viên, cài đặt, tag

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M41 | zalo_workgpt_conversation.id (`goc:3658`) | conversations.id (`chat:76`, `:79`) | ĐỔI-KHOÁ | CHẮC | 1–1 trong phạm vi chuyển |
| M42 | zalo_workgpt_conversation.row_bot_id (`goc:3659`) | conversations.provider_connection_id (`chat:81`) | ĐỔI-KHOÁ qua M13 | CHẮC | 0 hội thoại trỏ tới bot không tồn tại (S16) |
| M43 | zalo_workgpt_conversation.type (`goc:3661`) | conversation_type (`chat:83`) | ENUM USER → 1, GROUP → 2 | CHẮC | chỉ có đúng 2 giá trị (S16) |
| M44 | zalo_workgpt_conversation.participant_id (`goc:3662`) | conversation_external_key (`chat:82`) | GIỮ | CHẮC | direct = provider_uid của khách (`application/CLAUDE.md:58`), group = id nhóm; UNIQUE cũ (row_bot_id, type, participant_id) (`goc:8425`) chặt hơn UNIQUE mới (`chat:76`) |
| M45 | zalo_workgpt_conversation.row_user_id (`goc:3663`) | direct_peer_contact_id (`chat:86`) | ĐỔI-KHOÁ (namespace, participant_id) → contact | CHẮC | 4.146/4.146 hội thoại USER có row_user_id (S16); CHECK direct ⇔ có peer (`chat:76`) |
| M46 | zalo_workgpt_group.name (`goc:4100`) qua row_group_id (`goc:3664`) | conversation_name (`chat:84`) | GIỮ cho nhóm; direct để NULL | CHẮC | theo comment `chat:84` |
| M47 | zalo_workgpt_group.avatar, full_avatar (`goc:4101-4102`) | conversation_avatar_url (`chat:85`) | chọn một cột | NGHI | kiểm xem cột nào là URL đầy đủ |
| M48 | zalo_workgpt_conversation.created_at (`goc:3678`) | conversations.created_at (`chat:92`) | KIỂU + LEAST(created_at, giờ tin đầu) | NGHI | bảng hội thoại được dựng lại từ 2026-07-09 (min created_at, S14) trong khi tin có từ 2025-05 (S15) |
| M49 | zalo_workgpt_conversation.pinned_at (`goc:3680`) | conversation_settings.setting_pinned_at (`chat:143`, `:148`) | KIỂU | CHẮC | 0 dòng có giá trị (S16) |
| M50 | zalo_workgpt_conversation.is_archived (`goc:3681`) | setting_archived_at (`chat:151`) | bool → timestamptz (lấy updated_at) | NGHI | 4 dòng (S16); cột đích cần một thời điểm |
| M51 | zalo_workgpt_conversation.unread (`goc:3669`) | conversation_read_state.read_seq (`chat:127`, `:132`) | SINH: seq của tin khách thứ `unread` tính từ cuối | NGHI | 162 hội thoại có unread > 0 (S16); hệ cũ có 4 bộ đếm chưa đọc (§6 D24) |
| M52 | zalo_workgpt_conversation.last_* (`goc:3670-3677`) + zalo_workgpt_messages_latest (`goc:4468`) | conversation_inbox (`chat:231`) | KHÔNG CHUYỂN, dựng lại | CHẮC | `chat:232` "Dựng lại được từ canonical"; bất biến `benchmark_fixture.go:520` |
| M53 | (sinh) | conversation_participants (`chat:110`) | SINH: 1 CONNECTION mỗi room + CONTACT cho peer, thành viên, người gửi | CHẮC | CHECK `chat:110`, unique một phần `chat:391-392`; 27 cặp (nhóm, người gửi) không có trong group_detail (S49) → thêm với `participant_active=false` |
| M54 | zalo_workgpt_group_detail.old_member (`goc:4158`) | participant_active (`chat:119`) | ENUM 0 → true, 1 → false | NGHI | 509 dòng = 1 (S31); nghĩa mới suy từ tên cột |
| M55 | zalo_workgpt_group.count_member (`goc:4104`) | conversation_member_count (`chat:88`) | không dùng; tính lại = 1 + CONTACT đang hoạt động | CHẮC | công thức ở `benchmark_fixture.go:518`; 3.291/4.055 nhóm lệch giữa count_member và group_detail (S49) |
| M56 | zalo_workgpt_setting_bot_reply_group.status_reply (`goc:4758`), zalo_workgpt_group.status_reply (`goc:4107`) | conversation_settings.setting_ai_reply (`chat:159`) | ENUM | CHƯA RÕ | Q9: hai nguồn mâu thuẫn, 27 so với 2.677 giá trị true (S37, S30); nghĩa đích là "chỉ khi được tag" (`chat:159`) |
| M57 | zalo_workgpt_tag.id (`goc:4963`) | tags.id (`chat:320`) | ĐỔI-KHOÁ nhiều → một: gộp tag trùng tên trong tenant | CHẮC | tên phải duy nhất trong các tag còn sống của tenant (`chat:405`); 2 nhóm trùng (S35) |
| M58 | zalo_workgpt_tag.row_bot_id (`goc:4967`) | tags.tenant_id (`chat:320`) | SUY-TENANT: tenant của owner bot | CHẮC | sau khi Q2 chốt; 14 tag thiếu row_bot_id, 5 trong đó suy được qua `botid` (S35) |
| M59 | zalo_workgpt_tag.tag_name (`goc:4966`) | tags.tag_name (`chat:325`) | GIỮ | CHẮC | 0 rỗng, 0 dòng > 80 (S35) |
| M60 | zalo_workgpt_tag.color (`goc:4965`) | tags.tag_color (`chat:326`) | ENUM lớp CSS → mã hex | NGHI | 83/91 là tên lớp `kt-badge-*` (S35); bảng màu tương ứng nằm ở FE hệ cũ |
| M61 | zalo_workgpt_tag_user (tag_id, row_user_id hoặc row_group_id) (`goc:4997`, `:5000-5001`) | conversation_tags (`chat:334`, `:337-339`) | ĐỔI-KHOÁ | CHẮC | 122/144 tìm được room (S35); 22 dòng bỏ |
| M62 | zalo_workgpt_tag_user.date (`goc:4999`) | conversation_tags.created_at (`chat:343`) | KIỂU | NGHI | múi giờ |

### 4.6 E — Tin nhắn

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M63 | zalo_workgpt_messages.id (`goc:4416`) | messages.id (`chat:160`, `:163`) | ĐỔI-KHOÁ + ánh xạ (dùng cho replyid và reactions) | CHẮC | 1–1 |
| M64 | zalo_workgpt_messages.conversation_id (`goc:4440`) | messages.conversation_id (`chat:165`) | ĐỔI-KHOÁ qua M41 | CHẮC | 81.369 dòng có conversation_id (92.356 − 10.987, S07) |
| M65 | (row_bot_id, type, sender_id, receiver_id) (`goc:4430`, `:4422`, `:4418`, `:4419`) | messages.conversation_id (`chat:165`) | ĐỔI-KHOÁ suy ra khi conversation_id NULL | NGHI | 1.629/10.987 tìm lại được (S18); phần còn lại ở §5 |
| M66 | (sinh) | message_seq (`chat:166`) | SINH: ROW_NUMBER() trong mỗi room, ORDER BY "time", id | CHẮC | nếu đánh số theo id thì 239 tin trong 16 room bị lùi giờ (S13); UNIQUE(tenant,conv,seq) (`chat:160`) |
| M67 | zalo_workgpt_messages.sender_id (`goc:4418`) | sender_participant_id (`chat:167`) | ĐỔI-KHOÁ: bằng uid bot → CONNECTION, khác → CONTACT | CHẮC | 39.880 tin đi, 45.166 tin vào (S44); tin nhóm thì receiver = id nhóm (S17) |
| M68 | zalo_workgpt_messages.customer_id + is_portal (`goc:4435`, `:4439`) | sent_by_portal_account_id (`chat:168`) | ĐỔI-KHOÁ customer → membership | NGHI | 1.528/2.758 customer không có quyền gì trên bot (S45) nên không có membership; đề xuất NULL và đếm số dòng bị NULL |
| M69 | zalo_workgpt_messages.content (`goc:4420`) | message_content (`chat:169`) | NULL → `''`; tin thu hồi → `''`; sticker → `''`; > 16 384 byte → cắt | CHẮC | CHECK `chat:160`; 7.416 NULL; 1 dòng 30.572 byte (S07, S43) |
| M70 | zalo_workgpt_messages.msg_type (`goc:4423`) | message_content_type (`chat:170`) | ENUM theo bảng 4.9 | CHẮC | cho CHAT, IMAGE, VIDEO, FILE, LINK, STICKER (CHECK `chat:160`); các loại khác xem bảng 4.9 |
| M71 | link, content dạng URL, zalo_workgpt_google_storage_upload.url (`goc:4426`, `:4420`, `:4060`) | message_payload.url (`chat:171`; `message_payload_model.go:10`) | GIỮ URL hợp lệ theo `validWebURL` (`message_payload.go:141-147`) | NGHI | Q6; URL còn sống bao lâu: CHƯA ĐO |
| M72 | zalo_workgpt_google_storage_upload.file_name, zalo_workgpt_messages.msg_title (`goc:4064`, `:4424`) | payload.file_name, payload.title (`message_payload_model.go:14`, `:12`) | cắt còn 255 | NGHI | 20 tên tệp > 255 (S43) |
| M73 | content JSON: sticker_id, cat_id, sticker_type (`goc:4420`) | payload.sticker_id, sticker_category_id, sticker_type (`message_payload_model.go:23-25`) | KIỂU JSON → số | NGHI | 225/226 tin STICKER có đủ khoá (S25); kiểu số chưa kiểm |
| M74 | zalo_workgpt_messages.metadata (`goc:4438`) | payload.size_bytes, payload.duration_ms (`message_payload_model.go:16`, `:19`) | KIỂU | NGHI | ít dòng có: FILE_SIZE ở 37 FILE, 22 IMAGE, 20 VIDEO, 1 VOICE; DURATION ở 20 VIDEO, 1 VOICE (S25) |
| M75 | zalo_workgpt_messages.replyid (`goc:4433`) | message_reply_to_seq (`chat:172`) | ĐỔI-KHOÁ id cũ → seq mới trong cùng room | CHẮC | 1.236 tìm được, 1.228 cùng room; 8 khác room → NULL (S44); FK `chat:160` |
| M76 | zalo_workgpt_messages.undo (`goc:4434`) | message_status (`chat:173`) | ENUM 1 → 2 (tombstone: content `''`, payload NULL), 0 → 1 | CHẮC | 309 dòng (S08); `chat:161` |
| M77 | zalo_workgpt_messages.deleted (`goc:4441`) | conversation_hidden_messages (`chat:293`)? | ? | CHƯA RÕ | Q10: 12 dòng |
| M78 | zalo_workgpt_messages."time" (`goc:4428`) | message_sent_at (`chat:174`) | KIỂU naive → UTC | NGHI | 119/126 tin CALL_TIME khớp giờ bắt đầu cuộc gọi (cột timestamptz) với độ lệch 0 giờ (S14); 89 NULL và 2 dòng năm 1970 (§5.3, §6) |
| M79 | (sinh) | message_ingested_at, created_at (`chat:175`, `:180`) | SINH = message_sent_at | NGHI | không có nguồn: tin cũ không có created_at |
| M80 | zalo_workgpt_messages.message_id (`goc:4417`) | message_ingestion_keys.ingestion_key (`chat:190`, `:200`); direction INBOUND cho tin vào, ECHO cho tin đi | GIỮ + suy hướng | CHẮC | `chat_transaction_service.go:81-91`; trùng khoá xem §6 D08 |
| M81 | (sinh, cho tin đi qua portal) | message_ingestion_keys OUTBOUND `"<account_id>:legacy-<id cũ>"` + outbound_deliveries SENT (`chat:255`, `:262-263`) | SINH | NGHI | chỉ cần nếu muốn sửa, thu hồi hoặc thả cảm xúc tin cũ qua provider (`chat:256`); 1.371 tin is_portal (S07) |
| M82 | (sinh) | ingestion_request_fingerprint (`chat:201`) | SINH hằng `'legacy-import'` | NGHI | benchmark dùng hằng `'bench-fixture'` (`benchmark_fixture.go:419-421`); tin cũ không bị phát lại |
| M83 | (sinh) | conversation_events MESSAGE_CREATED (`chat:210`, `:216-223`) | SINH: event_seq = message_seq, event_epoch = timeline_epoch, event_published_at đặt sẵn | CHẮC | `chat_transaction_service.go:150`; bất biến `benchmark_fixture.go:514`, `:519` |

### 4.7 F — Cảm xúc

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M84 | zalo_workgpt_message_reactions.row_message_id (`goc:4377`) | message_reactions.message_id, conversation_id (`chat:587-588`) | ĐỔI-KHOÁ qua M63 | CHẮC | 438/469 tìm được (S29) |
| M85 | zalo_workgpt_message_reactions.message_id + bot_id (`goc:4375`, `:4378`) | message_reactions.message_id (`chat:588`) | ĐỔI-KHOÁ suy ra | NGHI | 31 dòng còn lại (22 row_message_id treo, 9 NULL); message_id của provider lặp giữa các bot (S09) |
| M86 | zalo_workgpt_message_reactions.user_id + is_self (`goc:4379`, `:4382`) | reactor_participant_id (`chat:589`, `:614`) | ĐỔI-KHOÁ: is_self → CONNECTION, khác → CONTACT | CHẮC | 149 dòng self (S50); comment `chat:614` |
| M87 | zalo_workgpt_message_reactions.icon + rtype (`goc:4380-4381`) | reaction_code (`chat:590`, `:615`) | ENUM theo `normalizeReaction` (`application/internal/platform/zalo/client.go:480-499`) | CHẮC | /-heart → heart, /-strong → like, :> → haha (test `listener_events_test.go:85-93`), /-fade → `zalo:121`: 419 dòng (S29) |
| M88 | zalo_workgpt_message_reactions.icon :o, :-((, :-h (`goc:4380`) | reaction_code (`chat:590`) | ENUM | NGHI | 50 dòng; giá trị hằng ReactionWow, ReactionCry, ReactionAngry nằm trong thư viện zalo-api-unofficial v0.2.0, ngoài phạm vi được đọc |
| M89 | zalo_workgpt_message_reactions.updated_at (`goc:4385`) | reaction_source_at (`chat:591`) | KIỂU naive → UTC | NGHI | múi giờ |
| M90 | zalo_workgpt_message_reactions.last_action_id (`goc:4387`) | reaction_event_key (`chat:592`) | GIỮ | CHẮC | 469/469 có giá trị (S50) |
| M91 | nhiều icon cho cùng (message_id, user_id) | UNIQUE(tenant_id, message_id, reactor_participant_id) (`chat:598`) | LỌC: giữ dòng updated_at mới nhất | NGHI | 19 nhóm (S29) |

### 4.8 G, H — Tệp, thông báo, thiết bị, con trỏ

| # | cũ | mới | biến đổi | độ chắc | lý do / số đo |
|---|---|---|---|---|---|
| M92 | zalo_workgpt_google_storage_upload (`goc:4058-4070`) | storage_objects (`chat:553`) | KHÔNG CHUYỂN vào bảng này | CHẮC | bảng đích dành cho media **gửi đi** (`chat:554`); uploader_portal_account_id, object_mime_type, object_declared_size là NOT NULL mà không có nguồn (`chat:553`). Media đi theo đường M71 |
| M93 | zalo_workgpt_notification (`goc:4606-4620`) | portal_notifications (`chat:626`) | KHÔNG CHUYỂN | NGHI | đích là dữ liệu dẫn xuất, xoá cứng theo hạn (`chat:643`), FK tới đúng một tin theo seq (`chat:626`) trong khi thông báo cũ chỉ có entity_id; 6/9 loại cũ không có loại đích (chỉ noti_message_user, noti_message_group, noti_mention_group gần với MESSAGE_RECEIVED; S36) |
| M94 | mobile_push_devices (`goc:2309-2326`) | portal_devices (`chat:347`) | KHÔNG CHUYỂN | CHẮC | portal_devices là thiết bị xác nhận đồng bộ (device_key do client sinh, `chat:348`, `:353`), không có cột push token |
| M95 | zalo_workgpt_max_messages_id (`goc:4363`) | — | KHÔNG CHUYỂN | CHẮC | con trỏ nội bộ của hệ cũ; chat-crm dùng conversation_latest_seq (`chat:87`) |

### 4.9 Bảng chuẩn hoá loại tin (chi tiết của M70, M71, M73)

chat-crm đã có luật cho loại tin không có kiểu riêng ở core: lưu thành **tin chữ tóm tắt** `"[Nhãn] tiêu đề mô tả url"`
(`contentSummary`, `client.go:702-730`; nhãn ở `client.go:690-698`). Ghi âm được lưu thành `file` với tên "Tin nhắn thoại"
(`client.go:620`, `:664-666`). Đề xuất bộ chuyển áp **đúng luật đó**, chỉ thay khoá: dùng enum của hệ cũ thay cho msg_type thô của Zalo.

| msg_type cũ (S06) | số tin | content_type mới | nguồn payload | không có nguồn thì | độ chắc |
|---|---|---|---|---|---|
| CHAT | 75.467 | text | — | — | CHẮC |
| IMAGE | 11.029 | image | url: attachment 4.836 · link 2.956 · content 2.307 (S28) | 930 tin → text "[Ảnh]" | CHẮC (loại), NGHI (URL còn sống không) |
| VIDEO | 1.505 | video | 847 · 188 · 449 | 21 → "[Video]" | như trên |
| FILE | 1.042 | file | 713 · 129 · 178; tên tệp từ upload hoặc msg_title | 22 → "[Tệp]" | như trên |
| CALL_TIME | 952 | text | — | "[Cuộc gọi] …" (`client.go:698`) | NGHI |
| ACTION_LIST | 517 | text | — | "[Tin ACTION_LIST] …" (nhãn mặc định, `client.go:713-714`) | NGHI |
| NULL | 503 | text | content (234 tin có nội dung, S24) | "[Tin chữ]" | NGHI |
| LINK | 394 | link | url: link 125, content thêm 204 | 65 → "[Liên kết]" | CHẮC (loại) |
| CONTACT_CARD | 343 | card | số điện thoại hoặc uid: chưa xác định cột nguồn | "[Danh thiếp] tiêu đề" | NGHI |
| STICKER | 226 | sticker | content JSON (225) | 1 → "[Sticker]" | NGHI (M73) |
| LOCATION | 138 | text | — | "[Vị trí] …" | NGHI |
| CARD_REMINDER | 106 | text | — | nhãn mặc định | NGHI |
| VOICE | 76 | file, tên "Tin nhắn thoại" | content là URL (76/76, S27) | — | NGHI |
| BANK_CARD | 21 | text | — | nhãn mặc định; **nhạy cảm**: Q10 | CHƯA RÕ (gộp vào Q10) |
| GROUP_POLL_CREATE / VOTE / SHARE | 9 / 9 / 4 | text | — | "[Bình chọn]" | NGHI |
| UNKNOWN / chuỗi 'NULL' / một giá trị rác là tên tệp | 8 / 1 / 1 | text | — | nhãn mặc định | NGHI |
| DOCUMENT | 5 | file | content URL (4) | 1 → "[Tệp]" | NGHI |

Cộng cột "số tin" ra đúng 92.356.

---

## 5. AC-04 — Khoảng trống (không ép vào bảng gần nhất)

### 5.1 Bảng cũ có dữ liệu mà chat-crm KHÔNG có bảng nhận: 79 bảng

| nhóm | bảng (số dòng) | ghi chú |
|---|---|---|
| bot & kênh (13) | fb_page_comment 70, fb_page_post 47, zalo_workgpt_customs_web_bot 15, fb_page_reaction 9, bot_connection_state 8, zalo_workgpt_bot_access_token_facebook 5, bot_channel_session 4, shopee_bridge_conversation 4, fb_page_sync_state 3, zalo_workgpt_bot_automation_providers 3, line_session 2, zalo_workgpt_bot_zalo_oa_config 2, zalo_workgpt_facebook_secret_key 1 | chat-crm không lưu credential trong DB (`chat:18`; lưu ở thư mục `ZALO_CREDENTIALS_DIR`, `application/internal/app/application.go:232`); không có khái niệm bài đăng hay bình luận trang |
| khách & liên hệ (1) | zalo_view_key 5 | khoá xem, tính chất bí mật |
| hội thoại (2) | zalo_workgpt_tag_zalo_sync 15, bot_conv_feature 5 | nhật ký đồng bộ nhãn; bot_conv_feature chưa rõ nghĩa |
| tin nhắn (3) | zalo_workgpt_pinned_messages 73, zalo_workgpt_bot_message_templates 18, zalo_workgpt_max_messages_id 1 | chat-crm chỉ ghim **room** (`chat:148`), không ghim tin; không có mẫu tin |
| tệp (2) | media_dedup 112, zalo_workgpt_user_documents 15 | thư viện tài liệu của bot |
| audit (3) | zalo_workgpt_audit_messages 1.189, master_access_log 36, zalo_workgpt_audit_filters 2 | phân loại tin bằng AI |
| cuộc gọi (3) | zalo_workgpt_call_logs 653, callcenter_cdrs 41, zalo_workgpt_callcenter_config 2 | |
| CRM (6) | chat_funnel_logs 168, conv_assignment_log 67, funnel_stages 27, hubspot_portal_config 5, crm_person_links 2, crm_persons 2 | |
| AI (11) | zalo_workgpt_manager_option_workflow 134, zalo_workgpt_prompt 131, ai_assist_usage 54, zalo_workgpt_customer_document 39, ai_assist_summary_cache 25, ai_assist_suggestions 15, zalo_workgpt_n8n_image_config 13, ai_extension_installs 9, ai_extension_catalog 4, ai_assist_feedback 1, zalo_workgpt_system_prompt 1 | `application/CLAUDE.md:98` |
| thanh toán & gói (8) | zalo_workgpt_bot_slot_config 238, zalo_workgpt_bot_quantity 100, zalo_workgpt_manager_payment_history 59, ai_pricing_items 23, ai_cost_rates 12, zalo_workgpt_customer_features 9, zalo_workgpt_manager_payment 6, ai_pricing_versions 1 | |
| chiến dịch (11) | toàn bộ `zalo_workgpt_campaign*` có dữ liệu (4.110 dòng, §3) | |
| thông báo & SLA (6) | zalo_workgpt_care_reminder_notification 89, zalo_workgpt_sla_notification_log 28, mobile_push_devices 8, config_notification_message 6, zalo_workgpt_bot_death_notification_config 5, zalo_workgpt_time_sla 4 | |
| hệ thống (10) | zalo_workgpt_timezone 98, zalo_workgpt_customer_timezone_config 74, bak_zaloteam_bot 36, bak_zaloteam_slot_config 36, zalo_workgpt_cors_domain 24, bak_zaloteam_bot_quantity 21, master_access 8, zalo_workgpt_feature_popup 3, zalo_workgpt_feature_popup_click 2, zalo_workgpt_feature_popup_ignore 2 | các bảng bak_* không có PK (S04) |

Kiểm số: 13 + 1 + 2 + 3 + 2 + 3 + 3 + 6 + 11 + 8 + 11 + 6 + 10 = 79; cộng 25 bảng ở §4.1 = 104 bảng có dữ liệu (S02).

### 5.2 Cột có dữ liệu, trong bảng ĐÃ có đích, nhưng không có cột nhận

| bảng cũ | cột (số dòng có giá trị nếu đã đo) |
|---|---|
| zalo_workgpt_customer | role (2 ADMIN, S22); phone; user_password (bỏ có chủ ý); key_customer; bot_quantity; type_token; amount_tokens; active_token; logo; change_logo; is_onboarding_completed; zalo_id |
| zalo_workgpt_account_and_bot | active_notification, export_contacts, can_config_funnel, page_content_access, call_ringing_enabled, is_connect; pinned_at (1 dòng, S21) |
| organization_members, organizations | role, crm_scope, status (quyền CRM); name, logo, settings |
| zalo_workgpt_bot | phone, gender, dob, global_id (57, S19), lid, description, domain, used_tokens, automationProviderId, auto_friend_request, storage_limit_bytes; credential: imei, agent, key_token, status_cookie (Q7) |
| zalo_workgpt_bot_connect_user | name_alias (89), note (21), contact_id_hubspot (7), status_friend (4.236 true), status_active (5.284 true), unread (200 > 0), conversation_id (8) — S23. Theo `application/CLAUDE.md:30`, provider_contacts cố ý không có "contact status" |
| zalo_workgpt_conversation | name_alias (51, S16) |
| zalo_workgpt_group | creator_id (uid người tạo nhóm), note (9), unread (47), is_deleted (29) — S30 |
| zalo_workgpt_messages | tokens, total_tokens (AI); group_layout_id; "cliMsgId" (20.395 = 92.356 − 71.961, S07); channel_type theo tin (cố ý bỏ: provider_type chỉ ở cấp connection) |
| zalo_workgpt_message_reactions | count (52 dòng > 1), cli_msg_id, channel_type (S29) |
| zalo_workgpt_tag_user | is_main (3), main_source, main_updated_at, main_updated_by (S35) |
| zalo_workgpt_google_storage_upload | folder_id, status, processing_at, marked_delete_at, attempt_count, customer_id |

### 5.3 Cột bắt buộc ở chat-crm mà DB cũ không có nguồn

| cột đích | vì sao không có nguồn | xử lý đề xuất |
|---|---|---|
| portal_users.sso_issuer, sso_subject (`portal:12-13`) | hệ cũ đăng nhập bằng PASSWORD (151), GOOGLE (11), ZALO (8) phiên (S54), không có SSO | Q3 |
| `tenant_id` của mọi bảng (vd `portal:52`) | hệ cũ không có tenant | Q2 |
| provider_connections.owner_portal_account_id (`chat:17`) | 9 bot không có dòng admin (S38); 223 tin của chúng | bỏ, hoặc gán owner tay |
| provider_connections.connection_external_uid, namespace_external_key (`chat:24`, `:9`) | 172 bot có uid NULL (S19); 1 hội thoại, 2 liên hệ, 2 tin (S40, S51) | bỏ |
| provider_connections.connection_name (`chat:25`) | 176 bot thiếu tên (S40) | điền uid (M18) |
| messages.message_seq (`chat:166`) | hệ cũ không có seq | SINH (M66) |
| messages.message_sent_at (`chat:174`) | 89 NULL; 2 dòng năm 1970 do lỗi đơn vị epoch (S07, S15) | lấy giờ tin liền trước trong room và gắn cờ; nếu không có thì đưa vào hàng cách ly |
| messages.message_ingested_at (`chat:175`) | không có cột tương ứng | = message_sent_at (M79) |
| messages.deleted_at khi thu hồi (`chat:182`) | không có giờ thu hồi | để NULL; status 2 vẫn hợp lệ, CHECK không đòi |
| messages.conversation_id cho 9.358 tin | 7.308 không gắn bot + 2.050 có bot nhưng không tìm được room (S18) | Q4 |
| message_payload.url cho 974 tin media chưa thu hồi (S28) | không có attachment, link hay content là URL | text "[Ảnh]/[Video]/[Tệp]" (bảng 4.9) |
| message_ingestion_keys.ingestion_request_fingerprint (`chat:201`) | không có băm | hằng (M82) |
| conversation_events.* (`chat:210`), conversation_inbox.inbox_activity_at (`chat:231`) | khái niệm mới | SINH (M83, M52) |
| storage_objects.uploader_portal_account_id, object_mime_type, object_declared_size (`chat:553`) | upload cũ không có người tải, MIME, kích thước | không dùng storage_objects (M92) |
| conversation_settings.setting_archived_at (`chat:151`) | cột cũ chỉ là boolean | lấy updated_at (M50) |
| payload thẻ (card: contact_uid hoặc phone, `message_payload.go:75-82`) | chưa xác định cột nguồn trong 343 tin CONTACT_CARD | tóm tắt chữ (bảng 4.9) |

---

## 6. AC-05 — Dữ liệu bẩn và luật chuẩn hoá theo chuẩn chat-crm

Không in nội dung tin, số điện thoại hay tên. Chỉ in tên bảng, tên cột, số đếm, giá trị enum và tên khoá JSON.
Có một giá trị msg_type rác là tên một tệp hướng dẫn sản phẩm; khảo sát này không chép lại giá trị đó.

| # | vấn đề | số đếm | SQL | luật chuẩn hoá đề xuất |
|---|---|---|---|---|
| D01 | `channel_type` bẩn: chữ hoa lẫn thường, rác, NULL, lệch với bot | bot: 'gói test zalo_oa  ch' 4, 'payment 1.7 million ' 2; 'ZALO' viết hoa: upload 148, user_chat 19; NULL: conversation 2.638, user_chat 143; 32 tin 'zalo' thuộc bot whatsapp; 1 hội thoại 'zalo' thuộc bot messenger | S05, S41 | provider_type **chỉ** lấy từ bot (cấp connection), `lower(trim())`; bot giá trị rác thì không chuyển; bỏ cột kênh theo tin |
| D02 | `msg_type` 21 giá trị, có giá trị rác | NULL 503; chuỗi 'NULL' 1; một tên tệp 1; UNKNOWN 8 | S06 | bảng 4.9; loại lạ → tin chữ tóm tắt |
| D03 | `type` (loại luồng) của tin bẩn | NULL 238, NEW_USER 44, IMAGE 5 | S06 | lấy loại từ hội thoại (273 tin đã có hội thoại, S17); 14 tin còn lại không có bot nên đã bị loại |
| D04 | tin không gắn bot | 7.308 (web 1.733, webbot 1.182, zalo 3.353, whatsapp 669, zalo_oa 242, messenger 129) | S07, S19 | tìm bot theo uid chỉ được khi **duy nhất** (zalo 1, whatsapp 59, zalo_oa 241); còn lại đưa vào hàng cách ly (Q4) |
| D05 | tin không gắn hội thoại | 10.987; tìm lại được 1.629 | S07, S18 | M65; còn lại đưa vào hàng cách ly |
| D06 | id không tăng theo thời gian | trong room: 239 tin, 16 room; toàn bảng: 1.531 (1.159 lùi > 1 ngày, 42 lùi > 30 ngày) | S13 | seq đánh theo ("time", id) (M66), không theo id |
| D07 | giờ gửi thiếu hoặc vô lý | NULL 89; năm 1970: 2 (messenger); sớm nhất hợp lý 2024-07-31 | S07, S15 | §5.3 |
| D08 | message_id trùng | toàn cục 6.914 nhóm (6.383 message_id có ở > 1 bot: bình thường, mỗi connection một bản); trong cùng (bot, room): 343 nhóm, 386 dòng thừa (53 khác người gửi, 25 khác nội dung theo md5, 21 khác giờ) | S09–S12 | cùng (connection, room, hướng, khoá) chỉ giữ một dòng (PK `chat:190`); trùng y hệt thì bỏ; khác nội dung thì giữ cả hai với khoá `<id>#dupN` và đếm |
| D09 | uid bot trùng giữa nhiều dòng bot | 20 uid / 69 dòng; 3 uid có > 1 dòng bot còn sống | S19, S20 | gộp theo (tenant, provider, uid) (M13); hai owner khác nhau trong cùng tenant là cấm (`chat_connections_repository.go:19-26`) |
| D10 | bot thiếu uid hoặc tên | uid NULL 172; tên NULL hoặc rỗng 176 | S19, S40 | §5.3 |
| D11 | `''` thay cho NULL | user_chat: phone 2.093, email 892, global_id 77, dob 1.186 | S33, S32 | `NULLIF(trim(x),'')` |
| D12 | dob nhiều dạng | D/M/YYYY 762, DD/MM không năm 371, chữ số 8, ISO 3, rỗng 1.186, NULL 61 | S32, S33 | M36 |
| D13 | gender ngoài CHECK mới | 0: 1.060; 1: 898; 2: 33; NULL: 400. Đích cho (1,2,3) và nghĩa đích CHƯA RÕ (`chat:48`; `application/docs/ba/03-PHAN-QUYEN-KET-NOI.md:123`) | S32 | Q8 |
| D14 | icon cảm xúc không khớp regex đích | 441/469 không khớp `^[a-z0-9_:+-]{1,32}$`; 19 nhóm nhiều icon; 22 row_message_id treo | S29 | M87, M88, M91 |
| D15 | media thiếu hoặc hỏng URL | 974 tin media chưa thu hồi không có URL; 2 link có khoảng trắng; 68 content-URL quá dài hoặc có khoảng trắng; 4 URL upload hỏng; 20 tên tệp > 255 | S28, S43 | bảng 4.9; URL hỏng thì chuyển thành tóm tắt chữ |
| D16 | nội dung quá trần | 1 tin 30.572 byte (trần 16 384) | S43 | cắt ở ranh giới UTF-8 và gắn cờ |
| D17 | trả lời chéo room | 8 tin | S44 | message_reply_to_seq = NULL |
| D18 | tag | 83/91 màu là lớp CSS; 2 nhóm trùng tên trong cùng owner; 14 tag thiếu row_bot_id | S35 | M57–M60 |
| D19 | thành viên nhóm | count_member lệch 3.291/4.055; 2 group_id mồ côi; 1 cặp trùng; 27 cặp người gửi không có trong danh sách thành viên | S49, S31 | M53, M55 |
| D20 | tham chiếu lệch hoặc treo | 4 hội thoại có bot_id ≠ uid của row_bot_id; 6 dòng bot_connect_user có bot_id ≠ uid của row_bot_id; 439 bot_connect_user thiếu row_bot_id; 620 nhóm thiếu row_bot_id; 1 customer_manager_bot trỏ customer không tồn tại; 1.219 cặp (uid bot, user) lặp vì bot trùng uid | S16, S23, S30, S39 | khoá theo row_bot_id, không theo chuỗi bot_id; dòng thiếu row_bot_id chỉ tìm bot qua uid khi duy nhất |
| D21 | múi giờ | 73 cột timestamp không múi giờ ở 38 bảng (56 ở bảng `zalo_workgpt_*`), 158 cột timestamptz (S04). Đo được: (a) max(updated_at) hội thoại = 2026-11-23 07:37:45, trong khi bản dump ghi lúc 14:38 +07 = 07:38 UTC (`stat`, `date`); (b) 119/126 tin CALL_TIME lệch 0 giờ so với `call_logs.started_at` tính theo UTC (S14) | S04, S14 | `col AT TIME ZONE 'UTC'`; cột khác chưa đo từng cột (§8) |
| D22 | Prisma lệch DB thật | messages: Prisma khai 10 chỉ mục (`prisma:480-489`), DB có 4 (`goc:6923`, `goc:8271-8285`) | S04 | tin dump, không tin Prisma |
| D23 | attribution tin đi | 1.528/2.758 tin có customer_id mà customer không có quyền trên bot; 52 tin portal không có customer | S45, S44 | M68 |
| D24 | 4 bộ đếm chưa đọc | conversation.unread (162 > 0), bot_connect_user.unread (200), group.unread (47), setting_bot_reply_group.un_read (83) | S16, S23, S30, S37 | chỉ dùng conversation.unread (M51) |
| D25 | phòng rỗng | 6.123/7.061 hội thoại không có tin; 1.169 nhóm không có dòng hội thoại (và 0 tin) | S16, S47 | Q4 |

---

## 7. AC-06 — Câu hỏi cho chủ dự án

Mỗi câu có các lựa chọn, hệ quả và một đề xuất. Q1 chặn; các câu khác chỉ chặn phần liên quan.

**Q1 — Đảo E1 thế nào?** Sổ 25 E1 (`roadmap/25-So-quyet-dinh.md:707-730`) chốt không di trú, và nói thêm việc bỏ E1 sẽ mở lại
luồng "chạy song song, đối soát, cắt chuyển, đường lùi" (`25:712-713`).
- (a) Đảo E1 cho production: ghi mục mới vào sổ 25 theo khuôn `AGENTS.md:110-121` (cột bốn loại, dòng "cách đơn giản nhất",
  Bằng chứng, Người canh), quyết thêm chuyển một lần hay đồng bộ dần, rồi mới viết mã. *Hệ quả:* phải thiết kế thêm cắt chuyển và đường lùi.
- (b) Chỉ nạp vào DB lab để làm tải thật; E1 vẫn giữ cho production. *Hệ quả:* nhẹ nhất, và lấy lại được ba số đo mà E1 đã mất
  (`25:715-722`, mục M2). Nhưng dữ liệu cá nhân thật vào môi trường lab, nên cần luật che hoặc xoá.
- (c) Giữ E1, không chuyển. *Hệ quả:* mất lịch sử; khảo sát này chỉ còn giá trị tham khảo.
- Đề xuất: (b) trước, rồi xét (a) khi bộ chuyển đã chạy và đo được trên lab.

**Q2 — Tenant là gì?**
- (a) Mỗi owner là một tenant (47 owner, S55). Người được chia sẻ có thêm một membership trong tenant của owner;
  7 customer vừa sở hữu vừa nhận chia sẻ sẽ có ≥ 2 membership. *Hệ quả:* khớp FK chia sẻ cùng tenant (`chat:57`).
  70 customer không sở hữu và không được chia sẻ gì thì không có tenant.
- (b) Mỗi customer là một tenant (117). *Hệ quả:* 10 chia sẻ không biểu diễn được.
- (c) Một tenant chung. *Hệ quả:* phá ranh giới cô lập (`portal:2`, `:81`).
- (d) Theo organizations: chỉ có 2 tổ chức, đều cá nhân (S22), nên thực chất giống (a).
- Đề xuất: (a).

**Q3 — Danh tính SSO cho 117 customer?** portal_users bắt buộc (iss, sub) (`portal:12-13`).
- (a) Xin nhà cung cấp SSO xuất danh sách (iss, sub) theo email: 113/117 có mail (4 thiếu), 0 mail trùng (S22, S54).
- (b) Dùng issuer giả kèm subject = id cũ, và thêm đường "liên kết theo email đã xác minh ở lần SSO đầu". *Hệ quả:* phải sửa luồng đăng nhập, vùng 🔴.
- (c) Không chuyển người dùng; tạo người dùng bằng JIT khi họ đăng nhập SSO, rồi gán quyền sở hữu theo bảng email → owner.
  *Hệ quả:* attribution (M68) phải chờ tới lúc đó.
- Đề xuất: (a) nếu SSO cho xuất, không thì (c). Tránh (b).

**Q4 — Phạm vi lịch sử?** Số đo: 54.445 tin chuyển được thuộc bot đã xoá (100 bot có is_deleted); 26.500 tin của bot còn sống; 7.308 tin không gắn bot;
2.019 tin không tìm được room; 6.123 hội thoại rỗng (S51, S52, S16).
- (a) Chỉ chuyển bot còn sống.
- (b) Chuyển cả bot đã xoá với `connection_enabled=false`. *Hệ quả:* khối lượng gấp ba. Không được dùng `deleted_at`, vì mọi câu đọc
  lọc `deleted_at IS NULL` (`chat:33`) nên dữ liệu sẽ vô hình.
- (c) Như (b), thêm phần tin không gắn bot gán được bằng uid duy nhất.
- Kèm câu: có tạo room rỗng không?
- Đề xuất: (b) không kèm room rỗng.

**Q5 — Kênh chưa hỗ trợ?** CHECK hiện chỉ cho ZALO, MESSENGER, WHATSAPP, FAKE (`chat:2`). 84 bot thuộc web, webbot, line, shopee,
tiktok_shop, kakaotalk, zalo_oa, zalo_miniapp hoặc rác (S05); 1.859 tin có bot thuộc nhóm này (S51).
- (a) Bỏ.
- (b) Thêm giá trị provider_type, dạng lịch sử chỉ đọc. *Hệ quả:* lên schema v7, kèm `upgrade.sql` và test nâng cấp (`application/CLAUDE.md:38`).
- (c) Gộp zalo_oa, zalo_miniapp vào ZALO. **Không nên**: không gian UID khác nhau.
- Lưu ý: MESSENGER và WHATSAPP hiện chỉ có mock (`application/CLAUDE.md:98`), nên lịch sử của hai kênh này chỉ đọc được.

**Q6 — Byte media nằm ở đâu?** 6.795/6.816 URL upload trỏ miền của hệ cũ (`uatzalo.workgpt.ai`); link trong tin trỏ CDN Zalo
`*.zdn.vn` (S26, S27). Liên kết còn sống bao lâu: CHƯA ĐO.
- (a) Giữ nguyên URL. *Hệ quả:* gãy khi tắt hệ cũ.
- (b) Chép byte sang kho S3 của chat-crm rồi viết lại `payload.url`. *Hệ quả:* storage_objects không nhận được media chiều vào (M92),
  nên cần bucket hoặc tiền tố riêng, hoặc đổi schema.
- (c) Như (b) nhưng chỉ cho bot còn sống.

**Q7 — Credential Zalo?**
- (a) Chuyển cookie, imei, agent (bot.imei, agent, key_token; bot_channel_session.credentials_enc đang mã hoá) sang `ZALO_CREDENTIALS_DIR`.
  *Hệ quả:* phải giải mã khoá của hệ cũ.
- (b) Owner quét QR lại; connection để `enabled=false` cho tới lúc đó.
- Đề xuất: (b).

**Q8 — Mã giới tính?** Cũ 0/1/2/NULL = 1.060/898/33/400 (S32); đích (1,2,3) và nghĩa CHƯA RÕ.
- (a) Đặt NULL hết. *Hệ quả:* mất 1.991 giá trị.
- (b) Chốt bảng mã (vd theo API Zalo) rồi ánh xạ.

**Q9 — Dữ liệu CRM, AI không có chỗ ở?** alias (51 + 89), ghi chú (21 + 9), contact_id_hubspot 7, ghim tin 73, mẫu tin 18,
tag chính 3, cài đặt trả lời AI (hai nguồn mâu thuẫn: 27 và 2.677), phân công 67 bản ghi, phễu 27 + 168, cùng cả §5.1.
- (a) Bỏ.
- (b) Lưu trữ chỉ đọc ở schema riêng.
- (c) Mở rộng schema chat-crm cho từng khái niệm. *Hệ quả:* nếu chép nguyên thì trái `application/CLAUDE.md:98`.

**Q10 — Tin thu hồi và dữ liệu nhạy cảm?**
- 309 tin `undo=1` vẫn còn nội dung trong DB cũ (S08). chat-crm coi thu hồi là tombstone xoá trắng (`chat:161`): xoá trắng khi chuyển
  thì mất vĩnh viễn, còn giữ thì trái nghĩa.
- 12 tin `deleted=1` chưa rõ nghĩa: là ẩn phía CRM (sang `conversation_hidden_messages`) hay là xoá?
- 21 tin BANK_CARD có khoá JSON `account_number`, `account_name` (S25): chuyển nguyên, che bớt hay bỏ?

---

## 8. CHƯA ĐO, giới hạn, việc không làm

- **CHƯA ĐO: URL media còn sống không.** Muốn đo phải gọi mạng ra miền của hệ cũ và CDN Zalo, việc này nằm ngoài phạm vi chỉ đọc.
  Cách đo: lấy mẫu 100 URL mỗi host, gửi `HEAD`, đếm mã 200.
- **CHƯA ĐO: hằng ReactionWow, Cry, Angry** (M88). Chúng nằm trong module Go `zalo-api-unofficial v0.2.0`, ngoài danh sách tệp được đọc.
- **CHƯA ĐO: múi giờ của từng cột naive** ngoài hai cột đã đo (D21).
- **CHƯA ĐO: bảng ánh xạ đặt ở schema phụ có làm cổng so catalog của `upgrade` từ chối hay không** (§4.1).
- **Nghĩa chưa rõ, cần đọc mã Node của hệ cũ** (ngoài phạm vi): share_mode 'chat' (M23), messages.deleted (M77),
  bot_conv_feature, 5 dòng customer_manager_bot (M12), cột nguồn của thẻ liên hệ (bảng 4.9).
- Số dòng là ảnh chụp DB clone lúc đo (23/11, khoảng 15:00 +07). `kiem/dem.diff` của người dựng clone ghi `callcenter_cdrs` là 39 ở một
  bản và 41 ở bản kia; khảo sát này đo được 41.
- Không chạy build, test hay `go run` của chat-crm. Không ghi vào DB nào: mọi câu chạy với `default_transaction_read_only=on`.
  Không đọc cây thật `~/application/chat-crm`. Không in nội dung tin, số điện thoại hay tên.
- Chỉ ghi đúng tệp này. Lưu ý minh bạch: harness của công cụ tự lưu một số output, không phải tệp do khảo sát tạo ra:
  output quá dài của một lệnh `ls` ở `~/.claude/projects/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/tool-results/`,
  và output của các lượt chạy lại phụ lục SQL (chạy nền) ở `/tmp/claude-1000/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/tasks/`.
- Phụ lục §9.2 đã được chạy lại nguyên khối (154 câu, một phiên `psql -v ON_ERROR_STOP=1`, chỉ đọc): `rc=0`, số ra khớp các số trong tệp.
  Sau đó S04 được thêm 2 câu (đếm cột không múi giờ theo bảng); khối S04 đã chạy lại riêng, `rc=0`. Tổng hiện là 156 câu.
  Lượt chạy lại đầu tiên dừng ở câu "upload không được tin nào trỏ" (S27) vì vượt `statement_timeout` 60 s. Câu đó đã được thay bằng
  dạng anti-join cho cùng kết quả 6816|1078 (0,2 s).

---

## 9. Phụ lục — lệnh tái lập

### 9.1 Lệnh vỏ (đọc tệp)

```bash
F=~/application/opensource/audit-ai-flow-enterprise/local_db/kiem/schema_goc.sql
grep -c "^CREATE TABLE" $F                       # 160
grep -c "PRIMARY KEY" $F; grep -c "FOREIGN KEY" $F  # 154; 67
grep -c "^CREATE UNIQUE INDEX" $F; grep -c "^CREATE INDEX" $F  # 34; 138
grep -n "^COMMENT ON" $F                         # 3 dòng: schema + 2 extension
C=/tmp/claude-1000/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/scratchpad/chatcrm-ban-chep
grep -c "CREATE TABLE" $C/application/schema/{portal,chat,external_incoming,quarantine,version}.sql   # 4+28+2+1+1 = 36
grep -c "GENERATED ALWAYS AS IDENTITY" $C/application/schema/*.sql   # 3+17+2+1 = 23
grep -c "deleted_at timestamptz" $C/application/schema/*.sql          # 2+28+1+1 = 32
grep -c "tenant_id text" $C/application/schema/*.sql                  # 2+27+2 = 31
grep -nE "[a-z_]+ timestamp( |,|\)|$)" $C/application/schema/*.sql | grep -v statement_timestamp   # rỗng: không có cột timestamp không múi giờ
grep -rl "zalo_workgpt" $C | grep -v "/.git/" | wc -l                  # 0
stat -c '%y' $F; date; date -u                                        # dump 14:38 +07; máy ở +07
```

### 9.2 SQL (chạy bằng `P "<câu>"` ở §1, hoặc đưa cả khối vào `psql` qua stdin)

#### S01 — số dòng chính xác của 160 bảng
```sql
SELECT table_name, (xpath('/row/cnt/text()', query_to_xml(format('select count(*) as cnt from %I.%I', table_schema, table_name), false, true, '')))[1]::text::bigint AS n FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE' ORDER BY 1;
```

#### S02 — nhóm theo miền (tổng, rồi danh sách)
```sql
WITH c AS (SELECT table_name t, (xpath('/row/cnt/text()', query_to_xml(format('select count(*) as cnt from %I.%I', table_schema, table_name), false, true, '')))[1]::text::bigint n FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'), g AS (SELECT t, n, CASE
 WHEN t IN ('zalo_workgpt_customer','zalo_workgpt_account_google_login','zalo_workgpt_login_session','organizations','organization_members','organization_bots','zalo_workgpt_customer_manager_bot','zalo_workgpt_account_and_bot','zalo_agent_accounts') THEN '01 tai khoan & to chuc'
 WHEN t IN ('zalo_workgpt_bot','bot_channel_session','bot_channel_session_key','bot_connection_state','line_session','marketplace_shop','shopee_bridge_command','shopee_bridge_conversation','zalo_workgpt_bot_access_token_facebook','zalo_workgpt_facebook_secret_key','zalo_workgpt_bot_zalo_oa_config','zalo_workgpt_customs_web_bot','zalo_workgpt_bot_automation_providers','zalo_workgpt_webhook_facebook') OR t LIKE 'fb_page%' THEN '02 bot & kenh'
 WHEN t IN ('zalo_workgpt_user_chat','zalo_workgpt_bot_connect_user','zalo_identity','zalo_identity_link','zalo_view_key') THEN '03 khach & lien he'
 WHEN t IN ('zalo_workgpt_conversation','zalo_workgpt_group','zalo_workgpt_group_detail','zalo_workgpt_messages_latest','zalo_workgpt_tag','zalo_workgpt_tag_user','zalo_workgpt_tag_zalo_sync','conv_permission','bot_conv_feature') THEN '04 hoi thoai'
 WHEN t IN ('zalo_workgpt_messages','zalo_workgpt_message_reactions','zalo_workgpt_pinned_messages','zalo_workgpt_max_messages_id','zalo_workgpt_bot_message_templates') THEN '05 tin nhan'
 WHEN t IN ('zalo_workgpt_google_storage_upload','media_dedup','media_storage_optout','zalo_workgpt_user_documents') THEN '06 tep'
 WHEN t IN ('zalo_workgpt_audit_messages','zalo_workgpt_audit_filters','master_access_log','agent_api_call_log') THEN '07 audit'
 WHEN t IN ('zalo_workgpt_call_logs','zalo_workgpt_callcenter_config','callcenter_cdrs','callcenter_ai_settings','call_transcripts','agent_call') OR t LIKE 'ai_call%' THEN '08 cuoc goi'
 WHEN t LIKE 'crm%' OR t IN ('funnel_stages','chat_funnel_logs','hubspot_portal_config','conv_assignment','conv_assignment_log','conv_agent_setting','conv_agent_state','zalo_workgpt_sync_to_abms','zalo_workgpt_sync_to_abms_custom','zalo_workgpt_cskh_staff','zalo_workgpt_group_cskh_standby') THEN '09 CRM'
 WHEN t IN ('ai_assist_bot_config','ai_assist_feedback','ai_assist_suggestions','ai_assist_summary_cache','ai_assist_telemetry','ai_assist_usage','ai_export_jobs','ai_extension_catalog','ai_extension_installs','ai_extension_usage','ai_reengage_log','zalo_workgpt_prompt','zalo_workgpt_prompt_history','zalo_workgpt_system_prompt','zalo_workgpt_manager_option_workflow','zalo_workgpt_customer_document','zalo_workgpt_auto_bot_off_state','zalo_workgpt_setting_bot_reply_group','bot_external_responder','agent_api_key') OR t LIKE 'zalo_workgpt_n8n%' THEN '10 AI'
 WHEN t IN ('zalo_workgpt_manager_payment','zalo_workgpt_manager_payment_history','zalo_workgpt_bot_quantity','zalo_workgpt_bot_slot_config','zalo_workgpt_bot_request_count','zalo_workgpt_token','zalo_workgpt_customer_features','ai_credit_accounts','ai_credit_tx','ai_wallets','ai_wallet_tx','ai_pricing_items','ai_pricing_versions','ai_extension_orders','ai_cost_rates') THEN '11 thanh toan & goi'
 WHEN t LIKE 'zalo_workgpt_campaign%' THEN '12 chien dich'
 WHEN t IN ('zalo_workgpt_notification','config_notification_message','mobile_push_devices','zalo_workgpt_bot_death_notification_config','zalo_workgpt_care_reminder_notification','zalo_workgpt_sla_pending','zalo_workgpt_sla_notification_log','zalo_workgpt_time_sla') THEN '13 thong bao & SLA'
 WHEN t IN ('zalo_workgpt_cors_domain','zalo_workgpt_timezone','zalo_workgpt_customer_timezone_config','master_access') OR t LIKE 'zalo_workgpt_feature_popup%' OR t LIKE 'bak_zaloteam%' THEN '14 he thong'
 ELSE '?? chua xep' END grp FROM c) SELECT grp, count(*) tables, count(*) FILTER (WHERE n>0) with_data, sum(n) rows_total FROM g GROUP BY ROLLUP(grp) ORDER BY grp NULLS LAST;
WITH c AS (SELECT table_name t, (xpath('/row/cnt/text()', query_to_xml(format('select count(*) as cnt from %I.%I', table_schema, table_name), false, true, '')))[1]::text::bigint n FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE'), g AS (SELECT t, n, CASE
 WHEN t IN ('zalo_workgpt_customer','zalo_workgpt_account_google_login','zalo_workgpt_login_session','organizations','organization_members','organization_bots','zalo_workgpt_customer_manager_bot','zalo_workgpt_account_and_bot','zalo_agent_accounts') THEN '01'
 WHEN t IN ('zalo_workgpt_bot','bot_channel_session','bot_channel_session_key','bot_connection_state','line_session','marketplace_shop','shopee_bridge_command','shopee_bridge_conversation','zalo_workgpt_bot_access_token_facebook','zalo_workgpt_facebook_secret_key','zalo_workgpt_bot_zalo_oa_config','zalo_workgpt_customs_web_bot','zalo_workgpt_bot_automation_providers','zalo_workgpt_webhook_facebook') OR t LIKE 'fb_page%' THEN '02'
 WHEN t IN ('zalo_workgpt_user_chat','zalo_workgpt_bot_connect_user','zalo_identity','zalo_identity_link','zalo_view_key') THEN '03'
 WHEN t IN ('zalo_workgpt_conversation','zalo_workgpt_group','zalo_workgpt_group_detail','zalo_workgpt_messages_latest','zalo_workgpt_tag','zalo_workgpt_tag_user','zalo_workgpt_tag_zalo_sync','conv_permission','bot_conv_feature') THEN '04'
 WHEN t IN ('zalo_workgpt_messages','zalo_workgpt_message_reactions','zalo_workgpt_pinned_messages','zalo_workgpt_max_messages_id','zalo_workgpt_bot_message_templates') THEN '05'
 WHEN t IN ('zalo_workgpt_google_storage_upload','media_dedup','media_storage_optout','zalo_workgpt_user_documents') THEN '06'
 WHEN t IN ('zalo_workgpt_audit_messages','zalo_workgpt_audit_filters','master_access_log','agent_api_call_log') THEN '07'
 WHEN t IN ('zalo_workgpt_call_logs','zalo_workgpt_callcenter_config','callcenter_cdrs','callcenter_ai_settings','call_transcripts','agent_call') OR t LIKE 'ai_call%' THEN '08'
 WHEN t LIKE 'crm%' OR t IN ('funnel_stages','chat_funnel_logs','hubspot_portal_config','conv_assignment','conv_assignment_log','conv_agent_setting','conv_agent_state','zalo_workgpt_sync_to_abms','zalo_workgpt_sync_to_abms_custom','zalo_workgpt_cskh_staff','zalo_workgpt_group_cskh_standby') THEN '09'
 WHEN t IN ('ai_assist_bot_config','ai_assist_feedback','ai_assist_suggestions','ai_assist_summary_cache','ai_assist_telemetry','ai_assist_usage','ai_export_jobs','ai_extension_catalog','ai_extension_installs','ai_extension_usage','ai_reengage_log','zalo_workgpt_prompt','zalo_workgpt_prompt_history','zalo_workgpt_system_prompt','zalo_workgpt_manager_option_workflow','zalo_workgpt_customer_document','zalo_workgpt_auto_bot_off_state','zalo_workgpt_setting_bot_reply_group','bot_external_responder','agent_api_key') OR t LIKE 'zalo_workgpt_n8n%' THEN '10'
 WHEN t IN ('zalo_workgpt_manager_payment','zalo_workgpt_manager_payment_history','zalo_workgpt_bot_quantity','zalo_workgpt_bot_slot_config','zalo_workgpt_bot_request_count','zalo_workgpt_token','zalo_workgpt_customer_features','ai_credit_accounts','ai_credit_tx','ai_wallets','ai_wallet_tx','ai_pricing_items','ai_pricing_versions','ai_extension_orders','ai_cost_rates') THEN '11'
 WHEN t LIKE 'zalo_workgpt_campaign%' THEN '12'
 WHEN t IN ('zalo_workgpt_notification','config_notification_message','mobile_push_devices','zalo_workgpt_bot_death_notification_config','zalo_workgpt_care_reminder_notification','zalo_workgpt_sla_pending','zalo_workgpt_sla_notification_log','zalo_workgpt_time_sla') THEN '13'
 WHEN t IN ('zalo_workgpt_cors_domain','zalo_workgpt_timezone','zalo_workgpt_customer_timezone_config','master_access') OR t LIKE 'zalo_workgpt_feature_popup%' OR t LIKE 'bak_zaloteam%' THEN '14'
 ELSE '??' END grp FROM c) SELECT grp, string_agg(t||' '||n, ', ' ORDER BY n DESC, t) FROM g GROUP BY grp ORDER BY grp;
```

#### S03 — môi trường
```sql
SELECT table_schema, table_type, count(*) FROM information_schema.tables WHERE table_schema NOT IN ('pg_catalog','information_schema') GROUP BY 1,2 ORDER BY 1,2;
SELECT extname, extversion FROM pg_extension ORDER BY 1;
SELECT version(), current_user, current_setting('default_transaction_read_only'), current_setting('statement_timeout');
```

#### S04 — bảng không PK, comment, kiểu cột thời gian, chỉ mục của bảng lõi
```sql
SELECT c.relname FROM pg_class c WHERE c.relkind='r' AND c.relnamespace='public'::regnamespace AND NOT EXISTS (SELECT 1 FROM pg_constraint k WHERE k.conrelid=c.oid AND k.contype='p') ORDER BY 1;
SELECT count(*) FILTER (WHERE obj_description(c.oid,'pg_class') IS NOT NULL) tables_with_comment, count(*) tables FROM pg_class c WHERE c.relkind='r' AND c.relnamespace='public'::regnamespace;
SELECT data_type, count(*) FROM information_schema.columns WHERE table_schema='public' AND (column_name ~ '(_at|time|date)$' OR data_type LIKE 'timestamp%') GROUP BY 1 ORDER BY 2 DESC;
SELECT count(DISTINCT table_name) tables_with_naive, count(*) naive_cols, count(*) FILTER (WHERE table_name LIKE 'zalo_workgpt%') naive_in_zalo_workgpt FROM information_schema.columns WHERE table_schema='public' AND data_type='timestamp without time zone';
SELECT count(*) FILTER (WHERE data_type='timestamp with time zone') tz_cols_in_zalo_workgpt FROM information_schema.columns WHERE table_schema='public' AND table_name LIKE 'zalo_workgpt%';
SELECT tablename, indexname FROM pg_indexes WHERE schemaname='public' AND tablename IN ('zalo_workgpt_messages','zalo_workgpt_bot_connect_user','zalo_workgpt_group','zalo_workgpt_group_detail','zalo_workgpt_user_chat','zalo_workgpt_tag_user','zalo_workgpt_bot','zalo_workgpt_conversation') ORDER BY 1,2;
```

#### S05 — channel_type theo bảng
```sql
SELECT 'bot' t, channel_type, count(*) FROM zalo_workgpt_bot GROUP BY 2 UNION ALL SELECT 'conversation', channel_type, count(*) FROM zalo_workgpt_conversation GROUP BY 2 UNION ALL SELECT 'messages', channel_type, count(*) FROM zalo_workgpt_messages GROUP BY 2 UNION ALL SELECT 'user_chat', channel_type, count(*) FROM zalo_workgpt_user_chat GROUP BY 2 UNION ALL SELECT 'bot_connect_user', channel_type, count(*) FROM zalo_workgpt_bot_connect_user GROUP BY 2 UNION ALL SELECT 'reactions', channel_type, count(*) FROM zalo_workgpt_message_reactions GROUP BY 2 UNION ALL SELECT 'notification', channel_type, count(*) FROM zalo_workgpt_notification GROUP BY 2 UNION ALL SELECT 'storage_upload', channel_type, count(*) FROM zalo_workgpt_google_storage_upload GROUP BY 2 UNION ALL SELECT 'bot_channel_session', channel_type, count(*) FROM bot_channel_session GROUP BY 2 UNION ALL SELECT 'bot_connection_state', channel, count(*) FROM bot_connection_state GROUP BY 2 ORDER BY 1,2;
```

#### S06 — type và msg_type của tin
```sql
SELECT type, count(*) FROM zalo_workgpt_messages GROUP BY 1 ORDER BY 2 DESC;
SELECT msg_type, count(*) FROM zalo_workgpt_messages GROUP BY 1 ORDER BY 2 DESC;
```

#### S07 — NULL và cờ của tin
```sql
SELECT count(*) total, count(*) FILTER (WHERE row_bot_id IS NULL) no_bot, count(*) FILTER (WHERE conversation_id IS NULL) no_conv, count(*) FILTER (WHERE message_id IS NULL) no_msgid, count(*) FILTER (WHERE message_id = '') empty_msgid, count(*) FILTER (WHERE "time" IS NULL) no_time, count(*) FILTER (WHERE customer_id IS NULL) no_customer, count(*) FILTER (WHERE is_portal) portal, count(*) FILTER (WHERE is_portal IS NULL) portal_null, count(*) FILTER (WHERE "cliMsgId" IS NULL) no_cli, count(*) FILTER (WHERE attachment_id IS NOT NULL) with_att, count(*) FILTER (WHERE reply_msg_id IS NOT NULL AND reply_msg_id<>'') with_reply_msgid, count(*) FILTER (WHERE replyid IS NOT NULL) with_replyid, count(*) FILTER (WHERE content IS NULL) content_null, count(*) FILTER (WHERE content = '') content_empty FROM zalo_workgpt_messages;
```

#### S08 — undo × deleted
```sql
SELECT undo, deleted, count(*) FROM zalo_workgpt_messages GROUP BY 1,2 ORDER BY 1,2;
```

#### S09 — message_id trùng
```sql
SELECT count(*) dup_groups, coalesce(sum(c),0) rows_in_dup, coalesce(sum(c-1),0) extra_rows FROM (SELECT message_id, count(*) c FROM zalo_workgpt_messages GROUP BY message_id HAVING count(*)>1) d;
SELECT count(*) dup_groups, coalesce(sum(c-1),0) extra_rows FROM (SELECT row_bot_id, message_id, count(*) c FROM zalo_workgpt_messages GROUP BY row_bot_id, message_id HAVING count(*)>1) d;
SELECT count(*) dup_groups, coalesce(sum(c-1),0) extra_rows FROM (SELECT row_bot_id, conversation_id, message_id, count(*) c FROM zalo_workgpt_messages GROUP BY 1,2,3 HAVING count(*)>1) d;
SELECT count(*) msgid_multi_bot FROM (SELECT message_id FROM zalo_workgpt_messages GROUP BY message_id HAVING count(DISTINCT coalesce(row_bot_id,-1))>1) d;
```

#### S10 — định dạng message_id, số bản sao, cột khác nhau trong nhóm trùng theo bot
```sql
SELECT CASE WHEN message_id ~ '^[0-9]+$' THEN 'digits' WHEN message_id ~ '^m_' THEN 'm_ prefix' WHEN message_id ~ '^wamid' THEN 'wamid' WHEN message_id ~ '^[0-9a-f-]{36}$' THEN 'uuid' ELSE 'other' END kind, channel_type, count(*), min(length(message_id)), max(length(message_id)) FROM zalo_workgpt_messages GROUP BY 1,2 ORDER BY 2,1;
SELECT d.c copies, count(*) groups FROM (SELECT row_bot_id, message_id, count(*) c FROM zalo_workgpt_messages GROUP BY 1,2 HAVING count(*)>1) d GROUP BY 1 ORDER BY 1;
SELECT count(*) FILTER (WHERE n_type>1) diff_type, count(*) FILTER (WHERE n_conv>1) diff_conv, count(*) FILTER (WHERE n_sender>1) diff_sender, count(*) FILTER (WHERE n_time>1) diff_time, count(*) FILTER (WHERE n_portal>1) diff_portal, count(*) FILTER (WHERE n_msgtype>1) diff_msgtype, count(*) total FROM (SELECT row_bot_id, message_id, count(DISTINCT type) n_type, count(DISTINCT coalesce(conversation_id,-1)) n_conv, count(DISTINCT sender_id) n_sender, count(DISTINCT "time") n_time, count(DISTINCT is_portal) n_portal, count(DISTINCT coalesce(msg_type,'~')) n_msgtype FROM zalo_workgpt_messages GROUP BY 1,2 HAVING count(*)>1) d;
```

#### S11 — trùng theo bot, chia theo kênh
```sql
SELECT ch, count(*) groups, sum(c-1) extra, count(*) FILTER (WHERE n_sender>1) diff_sender FROM (SELECT row_bot_id, message_id, min(channel_type) ch, count(*) c, count(DISTINCT sender_id) n_sender FROM zalo_workgpt_messages GROUP BY 1,2 HAVING count(*)>1) d GROUP BY 1 ORDER BY 2 DESC;
SELECT count(*) FILTER (WHERE row_bot_id IS NULL) null_bot_groups FROM (SELECT row_bot_id, message_id FROM zalo_workgpt_messages GROUP BY 1,2 HAVING count(*)>1) d;
```

#### S12 — trùng trong cùng (bot, room), cả hai khác NULL
```sql
SELECT count(*) groups, sum(c-1) extra, count(*) FILTER (WHERE n_sender>1) diff_sender, count(*) FILTER (WHERE n_content>1) diff_content_hash, count(*) FILTER (WHERE n_time>1) diff_time FROM (SELECT row_bot_id, conversation_id, message_id, count(*) c, count(DISTINCT sender_id) n_sender, count(DISTINCT md5(coalesce(content,''))) n_content, count(DISTINCT "time") n_time FROM zalo_workgpt_messages WHERE row_bot_id IS NOT NULL AND conversation_id IS NOT NULL GROUP BY 1,2,3 HAVING count(*)>1) d;
```

#### S13 — id không tăng theo thời gian
```sql
SELECT count(*) FILTER (WHERE t < prev_t) inversions_vs_prev, count(*) FILTER (WHERE t < run_max) behind_running_max, count(*) FILTER (WHERE prev_t IS NOT NULL) compared, count(DISTINCT conversation_id) FILTER (WHERE t < run_max) convs_affected FROM (SELECT conversation_id, id, "time" t, lag("time") OVER w prev_t, max("time") OVER (PARTITION BY conversation_id ORDER BY id ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) run_max FROM zalo_workgpt_messages WHERE conversation_id IS NOT NULL AND "time" IS NOT NULL WINDOW w AS (PARTITION BY conversation_id ORDER BY id)) x;
SELECT count(*) FILTER (WHERE t < run_max) behind_global_max, count(*) FILTER (WHERE t < run_max - interval '1 day') behind_more_1d, count(*) FILTER (WHERE t < run_max - interval '30 days') behind_more_30d, count(*) n FROM (SELECT id, "time" t, max("time") OVER (ORDER BY id ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) run_max FROM zalo_workgpt_messages WHERE "time" IS NOT NULL) x;
```

#### S14 — múi giờ
```sql
SHOW timezone;
SELECT round(d_h::numeric,0) h, count(*) FROM (SELECT c.id, (SELECT extract(epoch FROM (m."time" - (c.started_at AT TIME ZONE 'UTC')))/3600 FROM zalo_workgpt_messages m WHERE m.conversation_id = c.conversation_id AND m.msg_type='CALL_TIME' AND m."time" IS NOT NULL ORDER BY abs(extract(epoch FROM (m."time" - (c.started_at AT TIME ZONE 'UTC')))) LIMIT 1) d_h FROM zalo_workgpt_call_logs c WHERE c.conversation_id IS NOT NULL) x WHERE d_h IS NOT NULL GROUP BY 1 ORDER BY 2 DESC LIMIT 10;
SELECT round(extract(epoch FROM (c.created_at - f.first_t))/3600) h, count(*) FROM zalo_workgpt_conversation c JOIN (SELECT conversation_id, min("time") first_t FROM zalo_workgpt_messages WHERE conversation_id IS NOT NULL GROUP BY 1) f ON f.conversation_id=c.id GROUP BY 1 ORDER BY 2 DESC LIMIT 8;
SELECT min(created_at), max(created_at), max(updated_at) FROM zalo_workgpt_conversation;
SELECT count(*) FILTER (WHERE message_id IS NOT NULL) with_msg, count(*) FILTER (WHERE conversation_id IS NOT NULL) with_conv, count(*) total FROM zalo_workgpt_call_logs;
```

#### S15 — thời gian vô lý, phân bố theo tháng
```sql
SELECT count(*) FILTER (WHERE "time" < '2000-01-01') before_2000, count(*) FILTER (WHERE "time" > '2026-11-24') future, count(*) FILTER (WHERE "time" >= '2000-01-01' AND "time" < '2025-01-01') y2000_2024, min("time") FILTER (WHERE "time" >= '2000-01-01') min_sane FROM zalo_workgpt_messages;
SELECT channel_type, count(*) FROM zalo_workgpt_messages WHERE "time" < '2000-01-01' GROUP BY 1;
SELECT date_trunc('month', "time") m, count(*) FROM zalo_workgpt_messages WHERE "time" >= '2000-01-01' GROUP BY 1 ORDER BY 1;
SELECT min("time"), max("time") FROM zalo_workgpt_messages;
```

#### S16 — hồ sơ hội thoại
```sql
SELECT type, count(*), count(*) FILTER (WHERE row_user_id IS NOT NULL) w_user, count(*) FILTER (WHERE row_group_id IS NOT NULL) w_group, count(*) FILTER (WHERE row_user_id IS NULL AND row_group_id IS NULL) w_none, count(*) FILTER (WHERE channel_type IS NULL) ch_null, count(*) FILTER (WHERE pinned_at IS NOT NULL) pinned, count(*) FILTER (WHERE is_archived) archived, count(*) FILTER (WHERE unread>0) unread_pos, count(*) FILTER (WHERE name_alias IS NOT NULL) w_alias, count(*) FILTER (WHERE last_time IS NULL) no_last FROM zalo_workgpt_conversation GROUP BY 1;
SELECT count(*) conv_total, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.conversation_id=c.id)) conv_without_msgs FROM zalo_workgpt_conversation c;
SELECT count(*) FILTER (WHERE b.id IS NULL) conv_bot_missing, count(*) FILTER (WHERE b.uid IS DISTINCT FROM c.bot_id) bot_uid_mismatch, count(*) FILTER (WHERE b.channel_type IS DISTINCT FROM c.channel_type AND c.channel_type IS NOT NULL) ch_mismatch FROM zalo_workgpt_conversation c LEFT JOIN zalo_workgpt_bot b ON b.id=c.row_bot_id;
```

#### S17 — nghĩa sender_id / receiver_id
```sql
SELECT m.type mtype, c.type ctype, count(*) n, count(*) FILTER (WHERE m.receiver_id=c.participant_id) recv_is_part, count(*) FILTER (WHERE m.sender_id=c.participant_id) send_is_part, count(*) FILTER (WHERE m.sender_id=c.bot_id) send_is_bot, count(*) FILTER (WHERE m.receiver_id=c.bot_id) recv_is_bot, count(*) FILTER (WHERE m.row_bot_id=c.row_bot_id) same_bot, count(*) FILTER (WHERE m.row_bot_id IS NULL) m_bot_null FROM zalo_workgpt_messages m JOIN zalo_workgpt_conversation c ON c.id=m.conversation_id GROUP BY 1,2 ORDER BY 1,2;
```

#### S18 — tin thiếu conversation_id tìm lại được
```sql
WITH m AS (SELECT m.*, b.uid AS bot_uid FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.conversation_id IS NULL) SELECT m.type, m.channel_type, count(*) n, count(*) FILTER (WHERE m.row_bot_id IS NULL) no_bot, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_bot_id=m.row_bot_id AND ((m.type='GROUP' AND c.type='GROUP' AND c.participant_id=m.receiver_id) OR (m.type<>'GROUP' AND c.type='USER' AND c.participant_id IN (m.sender_id, m.receiver_id))))) resolvable FROM m GROUP BY 1,2 ORDER BY 3 DESC;
```

#### S19 — uid bot; tin không gắn bot tìm bot theo uid
```sql
SELECT count(*) bots, count(uid) with_uid, count(DISTINCT uid) distinct_uid, count(*) FILTER (WHERE uid='') empty_uid, count(*) FILTER (WHERE is_deleted) deleted, count(*) FILTER (WHERE is_deleted IS NULL) deleted_null, count(*) FILTER (WHERE status_cookie) cookie_ok, count(*) FILTER (WHERE global_id IS NOT NULL) w_global FROM zalo_workgpt_bot;
SELECT count(*) uid_groups_dup, sum(c) rows FROM (SELECT uid, count(*) c FROM zalo_workgpt_bot WHERE uid IS NOT NULL AND uid<>'' GROUP BY uid HAVING count(*)>1) d;
SELECT m.channel_type, count(*) n, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_bot b WHERE b.uid IN (m.sender_id, m.receiver_id))) bot_by_uid, count(*) FILTER (WHERE (SELECT count(DISTINCT b.id) FROM zalo_workgpt_bot b WHERE b.uid IN (m.sender_id, m.receiver_id))=1) unique_bot FROM zalo_workgpt_messages m WHERE m.row_bot_id IS NULL GROUP BY 1 ORDER BY 2 DESC;
```

#### S20 — uid trùng và chủ; bot theo kênh; tin của bot đã xoá
```sql
SELECT count(*) dup_uid_groups, count(*) FILTER (WHERE live>1) groups_multi_live, count(*) FILTER (WHERE owners>1) groups_multi_owner FROM (SELECT b.uid, count(*) FILTER (WHERE NOT b.is_deleted) live, count(DISTINCT ab.customer_id) owners FROM zalo_workgpt_bot b LEFT JOIN zalo_workgpt_account_and_bot ab ON ab.row_bot_id=b.id WHERE b.uid IS NOT NULL AND b.uid<>'' GROUP BY b.uid HAVING count(DISTINCT b.id)>1) d;
SELECT channel_type, count(*) bots, count(uid) w_uid, count(*) FILTER (WHERE NOT is_deleted) live FROM zalo_workgpt_bot GROUP BY 1 ORDER BY 2 DESC;
SELECT count(*) bots_with_msgs FROM zalo_workgpt_bot b WHERE EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.row_bot_id=b.id);
SELECT count(*) msgs_of_deleted_bots FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE b.is_deleted;
```

#### S21 — account_and_bot
```sql
SELECT share_mode, share_rule, conv_share_scope, is_connect, count(*) FROM zalo_workgpt_account_and_bot GROUP BY 1,2,3,4 ORDER BY 5 DESC;
SELECT count(*) total, count(*) FILTER (WHERE row_bot_id IS NULL) no_bot, count(*) FILTER (WHERE customer_id=0) cust0, count(DISTINCT row_bot_id) bots, count(*) FILTER (WHERE pinned_at IS NOT NULL) pinned FROM zalo_workgpt_account_and_bot;
SELECT n_links, count(*) bots FROM (SELECT row_bot_id, count(*) n_links FROM zalo_workgpt_account_and_bot WHERE row_bot_id IS NOT NULL GROUP BY 1) d GROUP BY 1 ORDER BY 1;
SELECT count(*) dup_pairs FROM (SELECT customer_id, row_bot_id FROM zalo_workgpt_account_and_bot GROUP BY 1,2 HAVING count(*)>1) d;
```

#### S22 — customer, tổ chức, google login
```sql
SELECT role, deleted, count(*), count(mail) w_mail, count(zalo_id) w_zalo, count(phone) w_phone, count(user_password) w_pwd, count(key_customer) w_key FROM zalo_workgpt_customer GROUP BY 1,2 ORDER BY 3 DESC;
SELECT role, status, crm_scope, count(*) FROM organization_members GROUP BY 1,2,3;
SELECT is_personal, count(*) FROM organizations GROUP BY 1;
SELECT count(*) total, count(DISTINCT customer_id) custs, count(DISTINCT lower(email)) emails FROM zalo_workgpt_account_google_login;
SELECT count(*) FROM (SELECT lower(email) FROM zalo_workgpt_account_google_login GROUP BY 1 HAVING count(DISTINCT customer_id)>1) d;
```

#### S23 — bot_connect_user
```sql
SELECT count(*) total, count(*) FILTER (WHERE row_bot_id IS NULL) no_rowbot, count(*) FILTER (WHERE status_active) active, count(*) FILTER (WHERE status_friend) friend, count(*) FILTER (WHERE name_alias IS NOT NULL) alias, count(*) FILTER (WHERE note IS NOT NULL AND note<>'') note, count(*) FILTER (WHERE contact_id_hubspot IS NOT NULL) hubspot, count(*) FILTER (WHERE conversation_id IS NOT NULL) w_convid, count(*) FILTER (WHERE unread>0) unread_pos FROM zalo_workgpt_bot_connect_user;
SELECT count(*) dup_groups, sum(c-1) extra FROM (SELECT bot_id, user_id, count(*) c FROM zalo_workgpt_bot_connect_user GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) dup_groups, sum(c-1) extra FROM (SELECT row_bot_id, user_id, count(*) c FROM zalo_workgpt_bot_connect_user WHERE row_bot_id IS NOT NULL GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) FILTER (WHERE b.id IS NOT NULL AND b.uid IS DISTINCT FROM cu.bot_id) uid_mismatch, count(*) FILTER (WHERE cu.row_bot_id IS NULL AND EXISTS (SELECT 1 FROM zalo_workgpt_bot b2 WHERE b2.uid=cu.bot_id)) null_rowbot_resolvable_by_uid FROM zalo_workgpt_bot_connect_user cu LEFT JOIN zalo_workgpt_bot b ON b.id=cu.row_bot_id;
```

#### S24 — msg_type × cột có giá trị
```sql
SELECT coalesce(msg_type,'<NULL>') mt, count(*) n, count(attachment_id) att, count(*) FILTER (WHERE image IS NOT NULL AND image<>'') img, count(*) FILTER (WHERE link IS NOT NULL AND link<>'') lnk, count(*) FILTER (WHERE msg_title IS NOT NULL AND msg_title<>'') title, count(*) FILTER (WHERE metadata IS NOT NULL AND metadata<>'') meta, count(*) FILTER (WHERE content IS NOT NULL AND content<>'') cont, count(*) FILTER (WHERE link ~ '^https?://') lnk_http, count(*) FILTER (WHERE image ~ '^https?://') img_http, count(*) FILTER (WHERE octet_length(content)>16384) cont_over_16k FROM zalo_workgpt_messages GROUP BY 1 ORDER BY 2 DESC;
```

#### S25 — JSON trong content/metadata (chỉ đếm và tên khoá)
```sql
SELECT msg_type, count(*) FILTER (WHERE content ~ '^\s*\{') content_json_like, count(*) FILTER (WHERE metadata ~ '^\s*\{') meta_json_like FROM zalo_workgpt_messages WHERE msg_type IN ('STICKER','CONTACT_CARD','VOICE','LOCATION','CALL_TIME','IMAGE','VIDEO','FILE','LINK','BANK_CARD','ACTION_LIST','CARD_REMINDER','GROUP_POLL_CREATE','GROUP_POLL_VOTE','GROUP_POLL_SHARE','UNKNOWN','DOCUMENT','CHAT') GROUP BY 1 ORDER BY 1;
SELECT 'content' src, msg_type, k, count(*) FROM zalo_workgpt_messages, LATERAL jsonb_object_keys(content::jsonb) k WHERE msg_type IN ('STICKER','BANK_CARD','LOCATION','UNKNOWN') AND pg_input_is_valid(content,'jsonb') AND jsonb_typeof(content::jsonb)='object' GROUP BY 1,2,3 UNION ALL SELECT 'metadata', msg_type, k, count(*) FROM zalo_workgpt_messages, LATERAL jsonb_object_keys(metadata::jsonb) k WHERE msg_type IN ('IMAGE','VIDEO','FILE','CONTACT_CARD','LINK','CALL_TIME','LOCATION','STICKER','VOICE') AND pg_input_is_valid(metadata,'jsonb') AND jsonb_typeof(metadata::jsonb)='object' GROUP BY 1,2,3 ORDER BY 1,2,4 DESC;
```

#### S26 — tham chiếu media, host và trạng thái upload
```sql
SELECT msg_type, count(*) n, count(*) FILTER (WHERE attachment_id IS NULL AND (link IS NULL OR link !~ '^https?://')) no_media_ref, count(*) FILTER (WHERE attachment_id IS NOT NULL AND link ~ '^https?://') both FROM zalo_workgpt_messages WHERE msg_type IN ('IMAGE','VIDEO','FILE','VOICE','DOCUMENT') GROUP BY 1;
SELECT substring(url from '^[a-z]+://[^/]+') host_prefix, count(*) FROM zalo_workgpt_google_storage_upload GROUP BY 1 ORDER BY 2 DESC LIMIT 10;
SELECT msg_type, status, (marked_delete_at IS NOT NULL) marked_del, count(*) FROM zalo_workgpt_google_storage_upload GROUP BY 1,2,3 ORDER BY 4 DESC;
```

#### S27 — URL trong content, host của link, liên kết attachment
```sql
SELECT msg_type, count(*) FILTER (WHERE content ~ '^https?://') content_is_url, count(*) FILTER (WHERE attachment_id IS NULL AND (link IS NULL OR link !~ '^https?://') AND content ~ '^https?://') rescued_by_content FROM zalo_workgpt_messages WHERE msg_type IN ('IMAGE','VIDEO','FILE','VOICE','DOCUMENT','STICKER','LINK','CONTACT_CARD') GROUP BY 1;
SELECT substring(link from '^[a-z]+://[^/]+') host, count(*) FROM zalo_workgpt_messages WHERE link ~ '^https?://' GROUP BY 1 ORDER BY 2 DESC LIMIT 12;
SELECT count(*) msgs_att, count(*) FILTER (WHERE g.id IS NULL) att_missing FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_google_storage_upload g ON g.id=m.attachment_id WHERE m.attachment_id IS NOT NULL;
-- dạng anti-join: dạng NOT EXISTS trong FILTER (subplan theo từng dòng, không có chỉ mục trên attachment_id) từng vượt statement_timeout 60 s khi chạy lại; hai dạng cho cùng 6816|1078
SELECT count(*) uploads, count(*) FILTER (WHERE r.attachment_id IS NULL) not_ref_by_msg FROM zalo_workgpt_google_storage_upload g LEFT JOIN (SELECT DISTINCT attachment_id FROM zalo_workgpt_messages WHERE attachment_id IS NOT NULL) r ON r.attachment_id=g.id;
```

#### S28 — media không có URL nào dùng được
```sql
SELECT m.msg_type, count(*) n, count(*) FILTER (WHERE g.url ~ '^https?://' ) via_att, count(*) FILTER (WHERE (g.url IS NULL OR g.url !~ '^https?://') AND m.link ~ '^https?://') via_link_only, count(*) FILTER (WHERE (g.url IS NULL OR g.url !~ '^https?://') AND (m.link IS NULL OR m.link !~ '^https?://') AND m.content ~ '^https?://') via_content_only, count(*) FILTER (WHERE (g.url IS NULL OR g.url !~ '^https?://') AND (m.link IS NULL OR m.link !~ '^https?://') AND (m.content IS NULL OR m.content !~ '^https?://')) no_url, count(*) FILTER (WHERE m.undo=1 OR m.deleted=1) recalled FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_google_storage_upload g ON g.id=m.attachment_id WHERE m.msg_type IN ('IMAGE','VIDEO','FILE','VOICE','DOCUMENT') GROUP BY 1 ORDER BY 2 DESC;
SELECT count(*) FILTER (WHERE (g.url IS NULL OR g.url !~ '^https?://') AND (m.link IS NULL OR m.link !~ '^https?://') AND (m.content IS NULL OR m.content !~ '^https?://') AND m.undo=0 AND m.deleted=0) no_url_not_recalled FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_google_storage_upload g ON g.id=m.attachment_id WHERE m.msg_type IN ('IMAGE','VIDEO','FILE','VOICE','DOCUMENT');
```

#### S29 — cảm xúc
```sql
SELECT icon, rtype, count(*), count(*) FILTER (WHERE icon ~ '^[a-z0-9_:+-]{1,32}$') passes_new_check FROM zalo_workgpt_message_reactions GROUP BY 1,2 ORDER BY 3 DESC;
SELECT count(*) total, count(row_message_id) w_rowmsg, count(*) FILTER (WHERE is_self) self, count(*) FILTER (WHERE count>1) cnt_gt1, count(*) FILTER (WHERE created_at IS NULL) no_created FROM zalo_workgpt_message_reactions;
SELECT count(*) multi_icon_groups FROM (SELECT message_id, user_id FROM zalo_workgpt_message_reactions GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) FILTER (WHERE m.id IS NOT NULL) rowmsg_found, count(*) FILTER (WHERE r.row_message_id IS NOT NULL AND m.id IS NULL) rowmsg_dangling, count(*) FILTER (WHERE m.id IS NOT NULL AND m.message_id <> r.message_id) rowmsg_msgid_mismatch FROM zalo_workgpt_message_reactions r LEFT JOIN zalo_workgpt_messages m ON m.id=r.row_message_id;
SELECT count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.message_id=r.message_id)) msgid_found FROM zalo_workgpt_message_reactions r;
```

#### S30 — nhóm
```sql
SELECT count(*) total, count(*) FILTER (WHERE row_bot_id IS NULL) no_rowbot, count(*) FILTER (WHERE is_deleted) deleted, count(*) FILTER (WHERE group_id IS NULL OR group_id='') no_gid, count(*) FILTER (WHERE status_reply) reply_on, count(*) FILTER (WHERE unread>0) unread_pos, count(*) FILTER (WHERE name_alias IS NOT NULL) alias, count(*) FILTER (WHERE note IS NOT NULL AND note<>'') note FROM zalo_workgpt_group;
SELECT group_kind, count(*) FROM zalo_workgpt_group GROUP BY 1;
SELECT count(*) dup_groups, sum(c-1) extra FROM (SELECT row_bot_id, group_id, count(*) c FROM zalo_workgpt_group GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) dup_groups, sum(c-1) extra FROM (SELECT bot_id, group_id, count(*) c FROM zalo_workgpt_group GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) groups_total, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_group_id=g.id)) with_conv FROM zalo_workgpt_group g;
```

#### S31 — group_detail
```sql
SELECT count(*) group_ids, count(*) FILTER (WHERE n_uid>1) seen_by_multi_bot_uid, count(*) FILTER (WHERE n_row>1) seen_by_multi_bot_row FROM (SELECT group_id, count(DISTINCT bot_id) n_uid, count(DISTINCT row_bot_id) n_row FROM zalo_workgpt_group GROUP BY 1) d;
SELECT count(*) total, count(DISTINCT group_id) gids, count(*) FILTER (WHERE group_id IS NULL) no_gid, count(*) FILTER (WHERE user_id IS NULL) no_uid, count(*) FILTER (WHERE old_member<>0) old_member_nz, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_group g WHERE g.group_id=d.group_id)) orphan_gid FROM zalo_workgpt_group_detail d;
SELECT old_member, count(*) FROM zalo_workgpt_group_detail GROUP BY 1;
SELECT count(*) dup_groups, sum(c-1) extra FROM (SELECT group_id, user_id, count(*) c FROM zalo_workgpt_group_detail GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) members, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_user_chat u WHERE u.uid=d.user_id)) in_user_chat FROM zalo_workgpt_group_detail d;
```

#### S32 — user_chat
```sql
SELECT count(*) total, count(*) FILTER (WHERE uid IS NULL OR uid='') no_uid, count(global_id) w_global, count(*) FILTER (WHERE name IS NULL OR name='') no_name, count(phone) w_phone, count(email) w_email, count(dob) w_dob, count(gender) w_gender, count(fb_uid) w_fbuid, count(avatar) w_avatar FROM zalo_workgpt_user_chat;
SELECT gender, count(*) FROM zalo_workgpt_user_chat GROUP BY 1 ORDER BY 1;
SELECT CASE WHEN dob IS NULL THEN 'null' WHEN dob ~ '^\d{4}-\d{2}-\d{2}$' THEN 'YYYY-MM-DD' WHEN dob ~ '^\d{1,2}/\d{1,2}/\d{4}$' THEN 'D/M/YYYY' WHEN dob ~ '^\d+$' THEN 'digits' WHEN dob='' THEN 'empty' ELSE 'other' END f, count(*) FROM zalo_workgpt_user_chat GROUP BY 1;
SELECT count(*) FILTER (WHERE phone IS NOT NULL AND phone !~ '^\+?[0-9]{6,20}$') phone_not_digits, count(*) FILTER (WHERE email IS NOT NULL AND email !~ '^[^@ ]+@[^@ ]+$') email_bad, count(*) FILTER (WHERE length(uid)>255) uid_long FROM zalo_workgpt_user_chat;
```

#### S33 — chuỗi rỗng, hình dạng dob (chỉ in mẫu chữ số)
```sql
SELECT count(*) FILTER (WHERE phone='') phone_empty, count(*) FILTER (WHERE phone<>'' AND phone !~ '^\+?[0-9]{6,20}$') phone_nonempty_bad, count(*) FILTER (WHERE email='') email_empty, count(*) FILTER (WHERE email<>'' AND email !~ '^[^@ ]+@[^@ ]+$') email_nonempty_bad, count(*) FILTER (WHERE email<>'' AND email ~ '^[^@ ]+@[^@ ]+$') email_ok FROM zalo_workgpt_user_chat;
SELECT regexp_replace(regexp_replace(dob,'[0-9]','9','g'),'[A-Za-z]','a','g') shape, count(*) FROM zalo_workgpt_user_chat WHERE dob IS NOT NULL AND dob<>'' AND dob !~ '^\d{1,2}/\d{1,2}/\d{4}$' GROUP BY 1 ORDER BY 2 DESC LIMIT 8;
SELECT count(*) FILTER (WHERE global_id='') empty_global FROM zalo_workgpt_user_chat;
```

#### S34 — bảng định danh
```sql
SELECT viewer_kind, source, count(*) FROM zalo_identity_link GROUP BY 1,2;
SELECT count(*) total, count(s_id) w_sid, count(global_id) w_global FROM zalo_identity;
SELECT viewer_kind, source, verified, count(*) FROM zalo_view_key GROUP BY 1,2,3;
SELECT count(*) links, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_bot b WHERE b.uid=l.viewer_uid)) viewer_is_bot, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_user_chat u WHERE u.uid=l.uid)) uid_in_user_chat FROM zalo_identity_link l;
```

#### S35 — tag
```sql
SELECT count(*) total, count(*) FILTER (WHERE row_bot_id IS NULL) no_rowbot, count(*) FILTER (WHERE tag_name IS NULL OR tag_name='') no_name, count(*) FILTER (WHERE length(tag_name)>80) name_gt80, count(*) FILTER (WHERE color IS NULL) no_color, count(*) FILTER (WHERE color !~ '^#[0-9A-Fa-f]{6}$') color_not_hex FROM zalo_workgpt_tag;
SELECT type, is_main, main_source, count(*), count(*) FILTER (WHERE tag_id IS NULL) no_tag, count(*) FILTER (WHERE t.id IS NULL AND tu.tag_id IS NOT NULL) tag_dangling, count(row_user_id) w_ruser, count(row_group_id) w_rgroup FROM zalo_workgpt_tag_user tu LEFT JOIN zalo_workgpt_tag t ON t.id=tu.tag_id GROUP BY 1,2,3 ORDER BY 4 DESC;
SELECT regexp_replace(regexp_replace(color,'[0-9]','9','g'),'[a-f]','x','gi') shape, count(*) FROM zalo_workgpt_tag GROUP BY 1 ORDER BY 2 DESC LIMIT 8;
SELECT count(*) FILTER (WHERE tu.type='USER' AND EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_user_id=tu.row_user_id AND c.row_bot_id=t.row_bot_id)) user_conv_found, count(*) FILTER (WHERE tu.type='GROUP' AND EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_group_id=tu.row_group_id)) group_conv_found, count(*) total FROM zalo_workgpt_tag_user tu JOIN zalo_workgpt_tag t ON t.id=tu.tag_id;
SELECT count(*) collide_groups, coalesce(sum(c-1),0) extra FROM (SELECT o.customer_id, t.tag_name, count(*) c FROM zalo_workgpt_tag t JOIN zalo_workgpt_account_and_bot o ON o.row_bot_id=t.row_bot_id AND o.share_rule='admin' GROUP BY 1,2 HAVING count(*)>1) d;
SELECT count(*) FILTER (WHERE row_bot_id IS NULL AND EXISTS (SELECT 1 FROM zalo_workgpt_bot b WHERE b.uid=t.botid)) norow_resolvable FROM zalo_workgpt_tag t;
```

#### S36 — thông báo
```sql
SELECT type, status, is_deleted, count(*) FROM zalo_workgpt_notification GROUP BY 1,2,3 ORDER BY 4 DESC;
SELECT min("time"), max("time") FROM zalo_workgpt_notification;
```

#### S37 — cài đặt trả lời nhóm, ghim tin, conv_permission
```sql
SELECT status_reply, is_deleted, count(*), count(*) FILTER (WHERE un_read>0) unread_pos FROM zalo_workgpt_setting_bot_reply_group GROUP BY 1,2 ORDER BY 3 DESC;
SELECT count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_group g WHERE g.group_id=s.group_id AND g.bot_id=s.bot_id)) matches_group FROM zalo_workgpt_setting_bot_reply_group s;
SELECT status, thread_type, count(*), count(message_row_id) w_rowmsg, count(topic_id) w_topic FROM zalo_workgpt_pinned_messages GROUP BY 1,2;
SELECT count(*) FILTER (WHERE user_id IS NOT NULL) w_user, count(*) FILTER (WHERE group_id IS NOT NULL) w_group, count(conversation_id) w_conv FROM conv_permission;
```

#### S38 — conv_permission × chia sẻ; owner
```sql
SELECT count(*) perm, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot ab WHERE ab.customer_id=p.customer_id AND ab.row_bot_id=p.row_bot_id AND ab.share_rule='share')) has_share, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot ab WHERE ab.customer_id=p.customer_id AND ab.row_bot_id=p.row_bot_id AND ab.conv_share_scope='custom')) custom_scope, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_bot_id=p.row_bot_id AND c.type='USER' AND c.participant_id=p.user_id)) conv_resolvable FROM conv_permission p;
SELECT count(*) shares, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot o WHERE o.row_bot_id=s.row_bot_id AND o.share_rule='admin')) has_owner, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot o WHERE o.row_bot_id=s.row_bot_id AND o.share_rule='admin' AND o.customer_id=s.customer_id)) self_share FROM zalo_workgpt_account_and_bot s WHERE s.share_rule='share';
SELECT count(*) bots_no_owner FROM zalo_workgpt_bot b WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot o WHERE o.row_bot_id=b.id AND o.share_rule='admin');
SELECT count(*) bots_multi_owner FROM (SELECT row_bot_id FROM zalo_workgpt_account_and_bot WHERE share_rule='admin' GROUP BY 1 HAVING count(*)>1) d;
```

#### S39 — customer_manager_bot
```sql
SELECT count(*) total, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot ab WHERE ab.customer_id=m.customer_id AND ab.row_bot_id=m.row_bot_id AND ab.share_rule='admin')) same_as_owner, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot ab WHERE ab.customer_id=m.customer_id AND ab.row_bot_id=m.row_bot_id AND ab.share_rule='share')) same_as_share, count(*) FILTER (WHERE row_bot_id IS NULL) no_rowbot, count(*) FILTER (WHERE customer_id IS NULL) no_cust FROM zalo_workgpt_customer_manager_bot m;
SELECT c.role, count(*) FROM zalo_workgpt_customer_manager_bot m LEFT JOIN zalo_workgpt_customer c ON c.id=m.customer_id GROUP BY 1;
```

#### S40 — tên/uid bot, tin theo kênh của bot, đã xoá × kênh hỗ trợ
```sql
SELECT count(*) FILTER (WHERE name IS NULL OR name='') no_name, count(*) FILTER (WHERE length(name)>100) name_gt100, count(*) FILTER (WHERE avatar IS NOT NULL AND avatar<>'') w_avatar, count(*) FILTER (WHERE uid IS NULL) no_uid, count(*) FILTER (WHERE uid IS NULL AND EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_bot_id=b.id)) no_uid_w_conv, count(*) FILTER (WHERE uid IS NULL AND EXISTS (SELECT 1 FROM zalo_workgpt_bot_connect_user cu WHERE cu.row_bot_id=b.id)) no_uid_w_contacts FROM zalo_workgpt_bot b;
SELECT b.channel_type, count(DISTINCT b.id) bots_with_msgs, count(*) msgs FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id GROUP BY 1 ORDER BY 3 DESC;
SELECT b.is_deleted, b.channel_type IN ('zalo','messenger','whatsapp') supported, count(DISTINCT b.id) bots, count(m.id) msgs FROM zalo_workgpt_bot b LEFT JOIN zalo_workgpt_messages m ON m.row_bot_id=b.id GROUP BY 1,2 ORDER BY 1,2;
```

#### S41 — lệch kênh giữa tin/hội thoại và bot
```sql
SELECT m.channel_type msg_ch, b.channel_type bot_ch, count(*) FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.channel_type IS DISTINCT FROM b.channel_type GROUP BY 1,2 ORDER BY 3 DESC;
SELECT c.channel_type conv_ch, b.channel_type bot_ch, c.type, count(*) FROM zalo_workgpt_conversation c JOIN zalo_workgpt_bot b ON b.id=c.row_bot_id WHERE c.channel_type IS DISTINCT FROM b.channel_type GROUP BY 1,2,3 ORDER BY 4 DESC;
```

#### S42 — UID theo góc nhìn
```sql
SELECT count(*) global_ids_multi_uid, coalesce(sum(n),0) uids_involved FROM (SELECT global_id, count(DISTINCT uid) n FROM zalo_workgpt_user_chat WHERE global_id IS NOT NULL AND global_id<>'' GROUP BY 1 HAVING count(DISTINCT uid)>1) d;
SELECT count(*) uids, count(*) FILTER (WHERE nb>1) uid_seen_by_multi_bot_uid, count(*) FILTER (WHERE nb=0) uid_not_linked FROM (SELECT u.uid, (SELECT count(DISTINCT cu.bot_id) FROM zalo_workgpt_bot_connect_user cu WHERE cu.user_id=u.uid) nb FROM zalo_workgpt_user_chat u) d;
```

#### S43 — giới hạn URL, nội dung, tên tệp
```sql
SELECT count(*) FILTER (WHERE link ~ '^https?://' AND length(link)>2048) link_gt2048, count(*) FILTER (WHERE link ~ '^https?://' AND link ~ ' ') link_has_space, count(*) FILTER (WHERE content ~ '^https?://' AND msg_type IN ('IMAGE','VIDEO','FILE','VOICE','DOCUMENT') AND (length(content)>2048 OR content ~ '\s')) content_url_bad, count(*) FILTER (WHERE octet_length(content)>16384) content_gt16k, max(octet_length(content)) max_content_bytes FROM zalo_workgpt_messages;
SELECT count(*) FILTER (WHERE url ~ '^https?://' AND (length(url)>2048 OR url ~ '\s')) upload_url_bad, count(*) FILTER (WHERE file_name IS NOT NULL AND length(file_name)>255) fname_gt255, count(*) FILTER (WHERE file_name IS NULL OR file_name='') no_fname FROM zalo_workgpt_google_storage_upload;
```

#### S44 — replyid, attribution, hướng tin
```sql
SELECT count(*) w_replyid, count(*) FILTER (WHERE r.id IS NOT NULL) found_by_id, count(*) FILTER (WHERE r.id IS NOT NULL AND r.conversation_id IS NOT DISTINCT FROM m.conversation_id) same_conv, count(*) FILTER (WHERE r.id IS NOT NULL AND r.row_bot_id IS NOT DISTINCT FROM m.row_bot_id) same_bot, count(*) FILTER (WHERE r.id IS NULL) dangling FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_messages r ON r.id=m.replyid WHERE m.replyid IS NOT NULL;
SELECT count(*) w_customer, count(*) FILTER (WHERE is_portal) w_customer_portal, count(*) FILTER (WHERE customer_id IS NULL AND is_portal) portal_no_customer FROM zalo_workgpt_messages WHERE customer_id IS NOT NULL OR is_portal;
SELECT count(*) FILTER (WHERE b.id IS NOT NULL AND m.sender_id=b.uid) outgoing, count(*) FILTER (WHERE b.id IS NOT NULL AND m.sender_id<>b.uid) incoming, count(*) FILTER (WHERE b.id IS NOT NULL AND b.uid IS NULL) bot_no_uid, count(*) FILTER (WHERE b.id IS NULL) no_bot FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id;
```

#### S45 — tin đi theo cờ portal; customer không có quyền trên bot
```sql
SELECT (m.sender_id=b.uid) outgoing, m.is_portal, (m.customer_id IS NOT NULL) has_customer, count(*) FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id GROUP BY 1,2,3 ORDER BY 1,2,3;
SELECT count(*) FILTER (WHERE m.customer_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot ab WHERE ab.customer_id=m.customer_id AND ab.row_bot_id=m.row_bot_id)) sender_customer_not_linked_to_bot, count(*) FILTER (WHERE m.customer_id IS NOT NULL) with_customer FROM zalo_workgpt_messages m;
```

#### S46 — identity × user_chat; avatar customer
```sql
SELECT count(*) links, count(*) FILTER (WHERE u.global_id = i.global_id) same_global, count(*) FILTER (WHERE u.global_id IS NULL OR u.global_id='') user_global_empty, count(*) FILTER (WHERE u.global_id IS NOT NULL AND u.global_id<>'' AND u.global_id<>i.global_id) differ FROM zalo_identity_link l JOIN zalo_identity i ON i.id=l.identity_id JOIN zalo_workgpt_user_chat u ON u.uid=l.uid;
SELECT count(*) FILTER (WHERE avatar ~ '^https?://') http, count(*) FILTER (WHERE avatar IS NOT NULL AND avatar !~ '^https?://') non_http FROM zalo_workgpt_customer;
```

#### S47 — nhóm không có hội thoại; nhất quán liên kết
```sql
SELECT count(*) groups_wo_conv, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.row_bot_id=g.row_bot_id AND m.receiver_id=g.group_id)) with_msgs FROM zalo_workgpt_group g WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_group_id=g.id);
SELECT count(*) FILTER (WHERE c.type='USER' AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_bot_connect_user cu WHERE cu.row_bot_id=c.row_bot_id AND cu.user_id=c.participant_id)) user_conv_wo_connect, count(*) FILTER (WHERE c.type='GROUP' AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_group g WHERE g.id=c.row_group_id AND g.row_bot_id=c.row_bot_id)) group_conv_bot_mismatch FROM zalo_workgpt_conversation c;
```

#### S48 — người gửi tin vào có hồ sơ không
```sql
SELECT m.type, count(*) incoming, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_user_chat u WHERE u.uid=m.sender_id)) sender_not_in_user_chat, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_user_chat u WHERE u.uid=m.sender_id) AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_group_detail d WHERE d.user_id=m.sender_id)) sender_no_profile FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.sender_id<>b.uid GROUP BY 1 ORDER BY 2 DESC;
```

#### S49 — người gửi trong nhóm × danh sách thành viên; count_member lệch
```sql
WITH s AS (SELECT DISTINCT m.receiver_id gid, m.sender_id uid FROM zalo_workgpt_messages m JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.type='GROUP' AND m.sender_id<>b.uid) SELECT count(*) sender_pairs, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_group_detail d WHERE d.group_id=s.gid AND d.user_id=s.uid)) not_in_group_detail, count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_user_chat u WHERE u.uid=s.uid) AND NOT EXISTS (SELECT 1 FROM zalo_workgpt_group_detail d WHERE d.user_id=s.uid)) no_profile_anywhere FROM s;
SELECT count(*) groups, count(*) FILTER (WHERE count_member <> coalesce((SELECT count(*) FROM zalo_workgpt_group_detail d WHERE d.group_id=g.group_id AND d.old_member=0),0)) count_mismatch FROM zalo_workgpt_group g WHERE NOT g.is_deleted;
```

#### S50 — last_action_id, is_self
```sql
SELECT count(*) total, count(last_action_id) w_action, count(cli_msg_id) w_cli, count(*) FILTER (WHERE updated_at IS NULL) no_updated FROM zalo_workgpt_message_reactions;
SELECT count(*) FILTER (WHERE r.is_self) self, count(*) FILTER (WHERE NOT r.is_self AND EXISTS (SELECT 1 FROM zalo_workgpt_bot b WHERE b.uid=r.user_id)) user_is_bot_uid FROM zalo_workgpt_message_reactions r;
```

#### S51 — phễu tin chuyển được
```sql
WITH m AS (SELECT m.id, m.row_bot_id, m.conversation_id, b.channel_type bch, b.is_deleted bdel, b.uid buid, EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot o WHERE o.row_bot_id=b.id AND o.share_rule='admin') has_owner, (m.conversation_id IS NOT NULL OR EXISTS (SELECT 1 FROM zalo_workgpt_conversation c WHERE c.row_bot_id=m.row_bot_id AND ((m.type='GROUP' AND c.type='GROUP' AND c.participant_id=m.receiver_id) OR (coalesce(m.type,'')<>'GROUP' AND c.type='USER' AND c.participant_id IN (m.sender_id,m.receiver_id))))) has_conv FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id) SELECT CASE WHEN row_bot_id IS NULL THEN '1 khong bot' WHEN bch NOT IN ('zalo','messenger','whatsapp') THEN '2 kenh chua ho tro' WHEN buid IS NULL THEN '3 bot khong uid' WHEN NOT has_owner THEN '4 bot khong owner' WHEN NOT has_conv THEN '5 khong tim duoc hoi thoai' WHEN bdel THEN '6 duoc - bot da xoa' ELSE '7 duoc - bot song' END k, count(*) FROM m GROUP BY 1 ORDER BY 1;
```

#### S52 — phễu hội thoại; liên kết liên hệ theo trạng thái bot
```sql
SELECT CASE WHEN b.channel_type NOT IN ('zalo','messenger','whatsapp') THEN '2 kenh chua ho tro' WHEN b.uid IS NULL THEN '3 bot khong uid' WHEN NOT EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot o WHERE o.row_bot_id=b.id AND o.share_rule='admin') THEN '4 bot khong owner' WHEN b.is_deleted THEN '6 duoc - bot da xoa' ELSE '7 duoc - bot song' END k, count(*) convs, count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.conversation_id=c.id)) with_msgs FROM zalo_workgpt_conversation c JOIN zalo_workgpt_bot b ON b.id=c.row_bot_id GROUP BY 1 ORDER BY 1;
SELECT CASE WHEN b.channel_type NOT IN ('zalo','messenger','whatsapp') THEN 'unsupported' WHEN b.is_deleted THEN 'deleted' ELSE 'live' END k, count(DISTINCT cu.user_id) uids, count(*) links FROM zalo_workgpt_bot_connect_user cu JOIN zalo_workgpt_bot b ON b.id=cu.row_bot_id GROUP BY 1;
```

#### S53 — trạng thái kết nối, phiên kênh, cookie bot Zalo
```sql
SELECT state, channel, count(*) FROM bot_connection_state GROUP BY 1,2;
SELECT status, source, channel_type, count(*) FROM bot_channel_session GROUP BY 1,2,3;
SELECT status_cookie, is_deleted, count(*) FROM zalo_workgpt_bot WHERE channel_type='zalo' GROUP BY 1,2;
```

#### S54 — trường danh tính customer, mail trùng, google trùng mail, phương thức đăng nhập
```sql
SELECT count(*) total, count(*) FILTER (WHERE user_name IS NULL OR user_name='') no_name, count(*) FILTER (WHERE mail IS NULL OR mail='') no_mail, count(*) FILTER (WHERE mail IS NOT NULL AND mail<>lower(mail)) mail_not_lower, count(*) FILTER (WHERE mail IS NOT NULL AND mail !~ '^[^@ ]+@[^@ ]+$') mail_bad, count(*) FILTER (WHERE created_at IS NULL) no_created, count(*) FILTER (WHERE deleted IS NULL) deleted_null FROM zalo_workgpt_customer;
SELECT count(*) dup_mail FROM (SELECT lower(mail) FROM zalo_workgpt_customer WHERE mail IS NOT NULL AND mail<>'' GROUP BY 1 HAVING count(*)>1) d;
SELECT count(*) google_mail_eq_customer_mail FROM zalo_workgpt_account_google_login g JOIN zalo_workgpt_customer c ON c.id=g.customer_id WHERE lower(g.email)=lower(c.mail);
SELECT login_method, count(*) FROM zalo_workgpt_login_session GROUP BY 1;
```

#### S55 — owner và người nhận chia sẻ
```sql
SELECT owns, recv, count(*) FROM (SELECT c.id, EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot a WHERE a.customer_id=c.id AND a.share_rule='admin') owns, EXISTS (SELECT 1 FROM zalo_workgpt_account_and_bot a WHERE a.customer_id=c.id AND a.share_rule='share') recv FROM zalo_workgpt_customer c) d GROUP BY 1,2 ORDER BY 1,2;
SELECT count(DISTINCT customer_id) owners_total FROM zalo_workgpt_account_and_bot WHERE share_rule='admin';
SELECT count(*) FROM zalo_workgpt_account_and_bot a WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_customer c WHERE c.id=a.customer_id);
SELECT count(DISTINCT o.customer_id) owner_tenants_with_live_supported_bots FROM zalo_workgpt_account_and_bot o JOIN zalo_workgpt_bot b ON b.id=o.row_bot_id WHERE o.share_rule='admin' AND NOT b.is_deleted AND b.channel_type IN ('zalo','messenger','whatsapp');
```
