# ĐẶC TẢ ĐỐI CHIẾU TOÀN DIỆN, MAPPING BẢNG–CỘT, PHÂN TÍCH GAP 2 CHIỀU & LUỒNG ĐỒNG BỘ DB TỪ `uat_workgpt_ai` (CON CŨ) SANG `chat-crm` (CON MỚI) + `EAIS`

> **Tài liệu này giải quyết 4 bài toán cốt lõi dựa trên mã nguồn và schema thật của cả 2 hệ thống:**
> 1. **Giải phẫu Tư duy Thiết kế DB của Con Mới ([/home/luannt/application/chat-crm](file:///home/luannt/application/chat-crm)) so với Con Cũ (`uat_workgpt_ai` trên Local PG `127.0.0.1:25433`):** Vì sao `chat-crm` phải đập đi viết lại từ `160` bảng xuống còn **`27` bảng Core (`Schema v6`)** theo **9 Nguyên tắc PostgreSQL**?
> 2. **Bảng Mapping Chi tiết Bảng & Cột (`Table-by-Table & Column-by-Column Mapping`):** Từ `uat_workgpt_ai` sang `chat-crm` (`portal.sql`, `chat.sql`, `external_incoming.sql`, `quarantine.sql`) kèm luật biến đổi dữ liệu (`Transformation Rules`).
> 3. **Phân tích Gap 2 Chiều (` cái nào ĐÃ CÓ, cái nào MISS của cả 2 bên`):**
>    * *Chiều 1:* Những gì `chat-crm` **ĐÃ CÓ & VƯỢT TRỘI** mà con cũ bị hỏng/thiếu.
>    * *Chiều 2:* Những gì con cũ (`uat_workgpt_ai`) **ĐÃ CÓ** mà `chat-crm` hiện tại **ĐANG MISS** (cả ở tầng Core Chat `55-CORE-FLOW-COVERAGE-MATRIX.md`, tầng Enterprise `plan44 E01–E07`, lẫn tầng AI/CRM).
> 4. **Thiết kế lại Luồng Database theo Mindset `chat-crm` + Quy trình Đồng bộ / Di trú Dữ liệu (`7-Stage Topological DB Sync Pipeline`) từ DB cũ sang DB mới.**

---

## PHẦN 1. TƯ DUY ĐỘT PHÁ CỦA `chat-crm` (`SCHEMA V6`) SO VỚI CON CŨ (`uat_workgpt_ai`)

Khi đọc toàn bộ [application/schema/chat.sql](file:///home/luannt/application/chat-crm/application/schema/chat.sql), [portal.sql](file:///home/luannt/application/chat-crm/application/schema/portal.sql), [external_incoming.sql](file:///home/luannt/application/chat-crm/application/schema/external_incoming.sql), [quarantine.sql](file:///home/luannt/application/chat-crm/application/schema/quarantine.sql) và các báo cáo [roadmap/09](file:///home/luannt/application/chat-crm/roadmap/09-Nhung-cho-dang-hong.md), [roadmap/13](file:///home/luannt/application/chat-crm/roadmap/13-Ba-su-co-da-tra-gia.md), [roadmap/17](file:///home/luannt/application/chat-crm/roadmap/17-Mo-hinh-du-lieu.md), [CHAT-APP-EXPERT-DESIGN-REPORT.md](file:///home/luannt/application/chat-crm/application/docs/architecture/CHAT-APP-EXPERT-DESIGN-REPORT.md), ta thấy `chat-crm` ra đời để **chữa tận gốc 5 căn bệnh kiến trúc của hệ cũ (`uat_workgpt_ai`)**:

| Căn bệnh của Hệ cũ (`uat_workgpt_ai` - 160 bảng) | Cách Hệ mới (`chat-crm` Schema v6 - 27 bảng) chữa ở tầng Database |
| :--- | :--- |
| **1. Nhập nhằng 3 danh tính:** Dùng chung khái niệm "user / account / bot" (`zalo_workgpt_customer`, `zalo_workgpt_bot`, `zalo_workgpt_user_chat`, `zalo_workgpt_account_and_bot`). | **Tách cứng làm 4 thực thể độc lập:**<br>• `portal_users`: Con người thật đăng nhập SSO (`sso_issuer + sso_subject`).<br>• `portal_accounts`: Tư cách thành viên của người đó trong 1 `tenant_id`.<br>• `provider_connections`: Đầu tài khoản Zalo/Page của doanh nghiệp (`owner_portal_account_id` sở hữu 1–N; chia sẻ N–N qua `provider_connection_shares`).<br>• `provider_contacts`: Khách hàng/bạn bè phía bên kia, gắn chặt vào `provider_namespaces` (vì Zalo cấp UID theo từng tài khoản xem!). |
| **2. Khoá ngoại đơn lẻ không mang `tenant_id`:** Dẫn tới lỗi A2, A3 trong `roadmap/09` (biết ID bot của công ty khác là đọc xuyên tenant được). | **100% Khoá ngoại là Composite FK mang `tenant_id`:**<br>Ví dụ: `FOREIGN KEY (tenant_id, conversation_id) REFERENCES conversations(tenant_id, id)`. Không một dòng dữ liệu nào của Tenant A có thể trỏ sang room hay contact của Tenant B ngay ở tầng PostgreSQL! |
| **3. Không có số thứ tự đơn điệu (`seq`) trong room & Đua giữa luồng gửi với luồng tiếng vọng (`Own Echo` — Sự cố 2 mất 128 mã phụ):** Tin nhắn cũ chỉ sắp theo `created_at` / `timestamp`, khi tin đến trễ hoặc echo về trước lúc lưu tin là gãy. | **Bộ đếm `conversation_latest_seq` + Bảng khử trùng 3 hướng `message_ingestion_keys`:**<br>• Mỗi room có bộ đếm đơn điệu `conversation_latest_seq` cấp chung cho cả `messages.message_seq` và `conversation_events.event_seq` dưới khoá dòng room.<br>• Bảng `message_ingestion_keys` lưu khoá bất biến theo 3 hướng `INBOUND` (ID tin khách), `OUTBOUND` (`<account_id>:<client_msg_id>`), `ECHO` (UID provider của tin mình gửi). |
| **4. Mất tin âm thầm ở 36 nhánh (`roadmap/09 B1`) & Tin nhóm chưa map làm kẹt cả hàng đợi:** Nhận webhook xong xử lý thẳng trên RAM, lỗi mapping là rơi mất tin. | **Kiến trúc Journal Bền 3 Tầng trước khi vào Canonical:**<br>`provider_event_log` (nhật ký thô SDK) $\rightarrow$ `provider_external_events` (inbox bền trước khi map contact/room; có trạng thái **`PARKED`** cho phép đỗ tin chưa map được mà không chặn FIFO của thread!) $\rightarrow$ `provider_incoming_events` (journal đã map room, có 4 partial indexes tách riêng `MESSAGE`, `EDIT/DELETE`, `REACTION`) $\rightarrow$ `messages` + `conversation_events` (Outbox) nguyên tử trong 1 Transaction! |
| **5. Trạng thái đọc/chưa đọc, danh sách hội thoại (`messages_latest`) và trạng thái gửi bị ghi đè lùi:** Tin cũ đến trễ ghi đè lên preview của tin mới hơn. | **Tách rạch ròi `Canonical` vs `Shared State` vs `Projection`:**<br>• `conversation_read_state`: Trạng thái đã đọc dùng chung của cả CRM cho 1 room (`read_seq`, `seen_seq`, `clear_before_seq` chỉ tiến, không lùi).<br>• `conversation_inbox`: Bảng chiếu 1–1 cho từng room do Kafka Projector cập nhật, có `last_event_seq` chống ghi lùi và có thể **`Rebuild` lại 100% từ bảng `messages`**. |

---

## PHẦN 2. BẢNG MAPPING CHI TIẾT BẢNG & CỘT TỪ CON CŨ (`uat_workgpt_ai`) SANG CON MỚI (`chat-crm` SCHEMA V6)

Dưới đây là bản đồ ánh xạ chính xác từ các bảng có dữ liệu thật trong `uat_workgpt_ai` (`127.0.0.1:25433`) sang **27 bảng chuẩn** trong `application/schema/*.sql` của `chat-crm`:

### 2.1. Nhóm Danh tính, Tài khoản, Kết nối Kênh & Phân quyền Chia sẻ (`Portal & Provider Identity`)

| Bảng & Cột bên Con Cũ (`uat_workgpt_ai`) | Số dòng cũ | Bảng & Cột đích bên Con Mới (`chat-crm` v6) | Luật Biến Đổi & Chuẩn Hóa khi Sync (`Transformation Contract`) |
| :--- | :---: | :--- | :--- |
| **`organizations`** (`id`, `name`) + **`zalo_workgpt_customer`** (`id`, `email`, `name`, `phone`, `status`) | `2` orgs<br>`117` customers | **`portal_users`** (`id`, `sso_issuer`, `sso_subject`, `user_name`, `user_email`)<br>**`portal_accounts`** (`id`, `tenant_id`, `portal_user_id`, `account_name`, `account_status`) | • Ở con cũ `zalo_workgpt_customer` vừa là chủ thuê bao vừa là user đăng nhập.<br>• Sang `chat-crm`: Mỗi người dùng tạo 1 dòng `portal_users` (`sso_issuer = 'legacy-workgpt'`, `sso_subject = customer.id::text`, `user_email = lower(email)`).<br>• Tạo tư cách thành viên trong `portal_accounts` với `tenant_id` chuẩn hóa (`'tenant-' || org_id` hoặc theo nhóm chủ sở hữu), `account_status = 1 (ACTIVE)` hoặc `2 (DISABLED)`. |
| **`zalo_workgpt_login_session`** (`id`, `customer_id`, `token`, `expired_at`) | `170` | **`portal_sessions`** (`id`, `session_token_hash`, `portal_user_id`, `tenant_id`, `portal_account_id`, `session_expires_at`, `session_revoked_at`) | • **Không sync phiên cũ sang prod mới:** `chat-crm` chỉ lưu mã băm `SHA-256` (`bytea 32 bytes`) của token `crm_...` do SSO cấp. Người dùng đăng nhập lại qua SSO để sinh phiên mới. |
| **`zalo_workgpt_bot`** (`id`, `bot_name`, `uid_zalo`, `avatar`, `channel_type`, `status`, `customer_id`) | `305` | **`provider_namespaces`** (`id`, `tenant_id`, `provider_type`, `namespace_kind`, `namespace_external_key`)<br>**`provider_connections`** (`id`, `tenant_id`, `owner_portal_account_id`, `provider_namespace_id`, `connection_external_uid`, `connection_name`, `connection_avatar_url`, `connection_enabled`) | • **Bước 1:** Mỗi tài khoản Zalo/Page (`uid_zalo` / `page_id`) tạo 1 dòng trong `provider_namespaces` với `provider_type IN ('ZALO','MESSENGER','WHATSAPP','FAKE')`, `namespace_kind = 'account'`, `namespace_external_key = uid_zalo`.<br>• **Bước 2:** Tạo dòng trong `provider_connections` trỏ về `provider_namespace_id` và `owner_portal_account_id` (chủ sở hữu thật của bot đó).<br>• *Lưu ý:* Cookie/secret trong `zalo_workgpt_bot` tuyệt đối **không** lưu vào bảng `provider_connections`, mà cất ra kho tệp phiên `0600` bên ngoài DB! |
| **`zalo_workgpt_account_and_bot`** (`id`, `account_id`, `bot_id`, `role`, `permission`) + **`conv_permission`** (`3`) | `306` | **`provider_connection_shares`** (`tenant_id`, `provider_connection_id`, `portal_account_id`, `share_can_view`, `share_can_send`, `share_can_edit_message`, `share_can_delete_message`, `share_conversation_scope`, `share_revoked_at`)<br>**`provider_share_conversations`** *(nếu scope = `SELECTED`)* | • Dòng nào trong `zalo_workgpt_account_and_bot` là **chủ bot** $\rightarrow$ đã gán vào `provider_connections.owner_portal_account_id` (không chèn vào bảng share).<br>• Dòng nào là **nhân viên được chia sẻ bot** $\rightarrow$ chèn vào `provider_connection_shares` với các cờ boolean tách biệt (`share_can_view`, `share_can_send`, `share_can_edit_message`, `share_can_delete_message`) và `share_conversation_scope = 'ALL'` (hoặc `'SELECTED'` kèm danh sách room trong `provider_share_conversations`). |
| **`zalo_workgpt_user_chat`** (`id`, `user_id_zalo`, `user_name`, `avatar`, `phone`, `gender`, `dob`, `bot_id`) + **`zalo_identity`** (`21`) + **`zalo_identity_link`** (`30`) | `2.391` | **`provider_contacts`** (`id`, `tenant_id`, `provider_namespace_id`, `provider_type`, `provider_uid`, `provider_global_id`, `contact_name`, `contact_avatar_url`, `contact_phone`, `contact_email`, `contact_gender`, `contact_birth_date`) | • Ở con cũ, `zalo_workgpt_user_chat` gắn lỏng lẻo và `89.3%` bị trống cột `phone`.<br>• Khi sync sang `provider_contacts`:<br>  - `provider_namespace_id` lấy từ `bot_id` tương ứng.<br>  - `provider_uid = user_id_zalo` (1..255 ký tự).<br>  - `provider_global_id` lấy từ `zalo_identity.global_id` (nếu có).<br>  - **Kết hợp Trạm 1 (`Data Digestion`):** Bóc `2.654` SĐT và `206` thẻ `CONTACT_CARD` trong tin nhắn để điền luôn vào `contact_phone` lúc di trú! |

---

### 2.2. Nhóm Hội thoại, Thành viên Nhóm, Trạng thái Đọc & Hộp thư (`Conversations, Participants & Inbox`)

| Bảng & Cột bên Con Cũ (`uat_workgpt_ai`) | Số dòng cũ | Bảng & Cột đích bên Con Mới (`chat-crm` v6) | Luật Biến Đổi & Chuẩn Hóa khi Sync (`Transformation Contract`) |
| :--- | :---: | :--- | :--- |
| **`zalo_workgpt_conversation`** (`id`, `conversation_id`, `bot_id`, `type`, `name`, `avatar`) + **`zalo_workgpt_group`** (`4.084`) | `7.061` convs<br>`4.084` groups | **`conversations`** (`id`, `tenant_id`, `provider_connection_id`, `conversation_external_key`, `conversation_type`, `conversation_name`, `conversation_avatar_url`, `direct_peer_contact_id`, `conversation_latest_seq`, `conversation_member_count`) | • **Đảo mã `conversation_type` (Cực kỳ quan trọng!):**<br>  - Ở Zalo SDK / con cũ: `0` là Direct (1-1), `1` là Group.<br>  - Ở `chat-crm` (`chat.sql` dòng 76): **`1 = direct`** (bắt buộc `direct_peer_contact_id IS NOT NULL`), **`2 = group`** (bắt buộc `direct_peer_contact_id IS NULL`).<br>• **Luật `conversation_external_key` (F05):**<br>  - Nếu `conversation_type = 1` (Direct): `conversation_external_key` **bắt buộc phải bằng đúng `provider_contacts.provider_uid`** của khách đó!<br>  - Nếu `conversation_type = 2` (Group): `conversation_external_key` là `group_id` phía provider. |
| **`zalo_workgpt_group_detail`** (`id`, `group_id`, `member_uid`, `member_name`, `status`) + Người gửi trong Direct room | `22.144` | **`conversation_participants`** (`id`, `tenant_id`, `conversation_id`, `participant_kind`, `provider_contact_id`, `provider_connection_id`, `participant_active`) | • Trong `chat-crm`, **mọi người gửi tin nhắn hoặc thả cảm xúc trong một room (dù là Direct hay Group) đều phải có 1 dòng trong `conversation_participants` của room đó!**<br>• Mỗi room luôn có:<br>  - 1 dòng `participant_kind = 'CONNECTION'` (`provider_connection_id = room.provider_connection_id`, `provider_contact_id = NULL`) đại diện cho chính tài khoản bot/doanh nghiệp.<br>  - $N$ dòng `participant_kind = 'CONTACT'` (`provider_contact_id = contact.id`, `provider_connection_id = NULL`) đại diện cho khách (1 khách nếu Direct, nhiều thành viên từ `zalo_workgpt_group_detail` nếu Group). |
| **`zalo_workgpt_pinned_messages`** (`73`) + **`zalo_workgpt_setting_bot_reply_group`** (`1.021`) | `1.094` | **`conversation_settings`** (`tenant_id`, `conversation_id`, `setting_pinned_at`, `setting_muted_until`, `setting_mute_forever`, `setting_archived_at`, `setting_ai_reply`) | • Mỗi room trong `conversations` có đúng 1 dòng 1–1 trong `conversation_settings`.<br>• Cấu hình bật/tắt bot trả lời theo nhóm ở bảng cũ `zalo_workgpt_setting_bot_reply_group` ánh xạ thẳng vào cột boolean **`setting_ai_reply`** (cột vừa được thêm ở Schema v4 của `chat-crm`!). |
| Cột `is_read` / `unread_count` rải rác trong `zalo_workgpt_conversation` & `messages_latest` | — | **`conversation_read_state`** (`tenant_id`, `conversation_id`, `read_seq`, `seen_seq`, `read_baseline_seq`, `clear_before_seq`) | • Tạo 1 dòng 1–1 cho mỗi room. Khi di trú lịch sử cũ, đặt `read_baseline_seq = conversation_latest_seq` (hoặc `read_seq = conversation_latest_seq` với các room đã đọc) để lịch sử năm ngoái không biến thành hàng vạn tin chưa đọc giả! |
| **`zalo_workgpt_messages_latest`** (`id`, `conversation_id`, `content`, `msg_type`, `created_at`) | `1.071` | **`conversation_inbox`** (`tenant_id`, `conversation_id`, `provider_connection_id`, `last_message_id`, `last_message_seq`, `last_sender_id`, `last_message_preview`, `last_message_type`, `last_message_at`, `inbox_activity_at`, `last_message_deleted`, `last_event_seq`, `inbox_pinned`, `inbox_unread`) | • Ở con cũ `zalo_workgpt_messages_latest` chỉ có `1.071` dòng (thiếu gần 6.000 hội thoại!).<br>• Ở `chat-crm`, `conversation_inbox` bắt buộc có **đúng 1 dòng cho MỌI room** (`7.061` dòng), và **không chép tay từ bảng `messages_latest` cũ**, mà được **tính toán tất định (Rebuild) trực tiếp từ bảng `messages` canonical** sau khi nạp tin nhắn xong! |

---

### 2.3. Nhóm Tin nhắn, Khóa Khử trùng, Cảm xúc, Nhãn & File Đính kèm (`Messages, Dedupe, Reactions, Tags & Storage`)

| Bảng & Cột bên Con Cũ (`uat_workgpt_ai`) | Số dòng cũ | Bảng & Cột đích bên Con Mới (`chat-crm` v6) | Luật Biến Đổi & Chuẩn Hóa khi Sync (`Transformation Contract`) |
| :--- | :---: | :--- | :--- |
| **`zalo_workgpt_messages`** (`id`, `msg_id`, `cli_msg_id`, `conversation_id`, `sender_id`, `content`, `msg_type`, `channel_type`, `is_self`, `quote_msg_id`, `status`, `created_at`) | `92.356` | **`messages`** (`id`, `tenant_id`, `conversation_id`, `message_seq`, `sender_participant_id`, `sent_by_portal_account_id`, `message_content`, `message_content_type`, `message_payload`, `message_reply_to_seq`, `message_status`, `message_sent_at`, `message_ingested_at`, `message_edited_at`) | • **Đánh số `message_seq` đơn điệu (> 0):** Trong từng `conversation_id`, sắp xếp tin theo `(created_at ASC, id ASC)` rồi gán `message_seq = 1, 2, ..., K`. Cập nhật `conversations.conversation_latest_seq = K`.<br>• **Ánh xạ `sender_participant_id`:** Nếu tin do bot/nhân viên mình gửi (`is_self = true`) $\rightarrow$ trỏ vào `participant.id` loại `'CONNECTION'`. Nếu tin của khách $\rightarrow$ trỏ vào `participant.id` loại `'CONTACT'`.<br>• **Chuẩn hóa `message_content_type` & `message_payload` (Ràng buộc CHECK cực gắt của `chat.sql` dòng 160):**<br>  - `message_content_type` chỉ nhận `IN ('text','image','file','video','link','card','sticker')`.<br>  - **Luật CHECK sống còn:** `CHECK ((message_content_type='text') = (message_payload IS NULL) OR message_status=2)`. Nghĩa là: nếu là `'text'` thì `message_payload` **BẮT BUỘC `NULL`**; nếu khác `'text'` (`image`, `file`, `card`...) thì `message_payload` **BẮT BUỘC là JSON object `<= 8192 bytes` khác `NULL`**! |
| Khoá `msg_id` / `cli_msg_id` nằm chung trên dòng `zalo_workgpt_messages` | `92.356` | **`message_ingestion_keys`** (`tenant_id`, `provider_connection_id`, `conversation_id`, `ingestion_direction`, `ingestion_key`, `ingestion_request_fingerprint`, `message_id`) | • Với mỗi tin nhắn được nạp vào `messages`, bắt buộc sinh 1 dòng tương ứng trong `message_ingestion_keys`:<br>  - Tin khách gửi vào $\rightarrow$ `ingestion_direction = 'INBOUND'`, `ingestion_key = coalesce(msg_id, 'legacy_in_' || id)`.<br>  - Tin mình gửi đi $\rightarrow$ `ingestion_direction = 'ECHO'` (hoặc `'OUTBOUND'`), `ingestion_key = coalesce(msg_id, 'legacy_out_' || id)`.<br>  - `ingestion_request_fingerprint = encode(sha256(content), 'hex')`. |
| **`zalo_workgpt_message_reactions`** (`id`, `msg_id`, `user_id`, `reaction_icon`, `created_at`) | `469` | **`message_reactions`** (`id`, `tenant_id`, `conversation_id`, `message_id`, `reactor_participant_id`, `reaction_code`, `reaction_source_at`, `reaction_event_key`, `reacted_by_portal_account_id`) | • Ở con cũ lưu kiểu nhật ký (1 người thả nhiều lần ra nhiều dòng).<br>• Ở `chat-crm` có `UNIQUE(tenant_id, message_id, reactor_participant_id)` (chỉ giữ cảm xúc **hiện hành mới nhất** của mỗi participant trên 1 tin) và `reaction_code ~ '^[a-z0-9_:+-]{1,32}$'` (phải đổi icon `/-heart` hoặc emoji của Zalo về mã chữ thường hợp lệ như `'heart'`, `'like'`, `'haha'`). |
| **`zalo_workgpt_tag`** (`91`) + **`zalo_workgpt_tag_user`** (`144`) | `91` tags<br>`144` links | **`tags`** (`id`, `tenant_id`, `tag_name`, `tag_color`)<br>**`conversation_tags`** (`tenant_id`, `conversation_id`, `tag_id`) | • Ở con cũ gán tag vào `user_chat`; ở `chat-crm` gán tag vào `conversation_id` (room Direct của khách đó).<br>• Lưu ý `idx_tags_active_name`: `UNIQUE (tenant_id, tag_name) WHERE deleted_at IS NULL` — phải khử trùng tên tag trong cùng tenant trước khi chèn. |
| **`zalo_workgpt_google_storage_upload`** (`id`, `file_name`, `file_url`, `mime_type`, `file_size`, `msg_id`) | `6.816` | **`storage_objects`** *(cho file do portal upload gửi đi)* hoặc **`messages.message_payload`** `{"url": "...", "file_name": "...", "mime_type": "..."}` *(cho media nhận từ provider)* | • Theo `chat.sql` dòng 171 & 554: Media nhận từ provider lưu metadata/URL trong `messages.message_payload`; media do nhân viên upload từ CRM để gửi đi lưu vòng đời S3/MinIO trong `storage_objects` (`object_state = 'ATTACHED'`, `attached_message_id`). |
| **`zalo_workgpt_notification`** (`845`) | `845` | **`portal_notifications`** (`id`, `tenant_id`, `recipient_portal_account_id`, `conversation_id`, `notification_event_seq`, `notification_type`, `notification_read_at`) | • Trong `chat-crm`, `portal_notifications` chỉ lưu tham chiếu `(tenant_id, conversation_id, notification_event_seq)` trỏ về `messages(tenant_id, conversation_id, message_seq)` chứ không chép lại nội dung chữ (để khi tin bị ẩn/thu hồi thì thông báo cũng tự che nội dung ngay!). |

---

## PHẦN 3. ĐỊNH NGHĨA RÕ "CÁI NÀO ĐÃ CÓ, CÁI NÀO MISS" CỦA CẢ 2 BÊN (`TWO-WAY GAP MATRIX`)

Để đội kỹ thuật không bị ảo tưởng hoặc bỏ sót bất kỳ nghiệp vụ nào, đây là bảng phân định rạch ròi **2 chiều ĐÃ CÓ vs. ĐANG MISS** giữa `uat_workgpt_ai` (Con Cũ) và `chat-crm` (Con Mới):

---

### CHIỀU 1: Những gì Con Mới (`chat-crm` v6) ĐÃ CÓ mà Con Cũ (`uat_workgpt_ai`) THIẾU HOẶC HỎNG

1. **Hệ thống Journal & Outbox chống mất tin 100% (Con cũ hoàn toàn không có):**
   * `provider_event_log` (lưu thô mọi sự kiện SDK nhận được để đối soát).
   * `provider_external_events` (journal bền trước khi map contact/room, có cơ chế **`PARKED`** đỗ tin chưa map được mà không làm tắc hội thoại).
   * `provider_incoming_events` (journal đã map room, có lease/fencing token `incoming_claim_token` và 4 partial indexes chống nghẽn Head-of-Line).
   * `conversation_events` (Outbox phát sự kiện sang Kafka theo `event_id` tăng dần).
   * `event_quarantines` (cách ly sự kiện lỗi của Kafka projector trước khi ACK offset, cho phép owner bấm `Rebuild` phục hồi hộp thư).
2. **Đường gửi tin Outbound chống gửi đúp mù & Điều nhịp chống khóa tài khoản Zalo (Con cũ không có):**
   * `outbound_deliveries` với máy trạng thái chặt (`PENDING -> PROCESSING -> SENT / DELIVERED / READ / RETRY / UNCERTAIN / FAILED`). Khi mạng đứt giữa chừng rơi vào `UNCERTAIN`, hệ thống bắt buộc tra cứu chứ không bao giờ gửi lại mù (`Never Blind Resend`).
   * `provider_connection_pacing` (`pacing_next_send_at` — khóa nhịp gửi tối thiểu giữa 2 tin trên cùng 1 tài khoản Zalo để không bị Zalo khóa nick).
   * `provider_message_receipts` & `provider_commands` (tách riêng lệnh `edit`, `delete`, `mark-read`, `react`).
3. **Đồng bộ Đa thiết bị theo `seq` & `epoch` + Ẩn tin phía CRM (`Visibility Masking`):**
   * `timeline_state` (`timeline_epoch`), `portal_devices`, `conversation_device_state`.
   * `conversation_hidden_messages` (ẩn lẻ 1 tin) & `conversation_hidden_ranges` (ẩn một dải `int8range` seq) + `clear_before_seq`: che hoàn toàn cả chữ lẫn payload ở HTTP, Search, List Preview và WebSocket mà không xóa mất bằng chứng gốc trong DB.
4. **Cầu nối AI Callback bất đồng bộ ký HMAC (`AI-REPLY-CALLBACK.md`):**
   * Đã có cột `conversation_settings.setting_ai_reply` + luồng đẩy câu hỏi `@bot` sang `CHAT_AI_DISPATCH_URL` kèm `request_id` ký HMAC và nhận câu trả lời qua `POST /v1/ai/replies` (khớp trực tiếp với `cmd/chatbridge` của `enterprise-ai-control-layer`!).

---

### CHIỀU 2: Những gì Con Cũ (`uat_workgpt_ai`) ĐÃ CÓ mà Con Mới (`chat-crm` v6) ĐANG MISS (Chưa có trong `application/schema/*.sql`)

Khi đối chiếu `160` bảng của `uat_workgpt_ai` với `27` bảng hiện tại của `chat-crm` (cùng các tài liệu [55-CORE-FLOW-COVERAGE-MATRIX.md](file:///home/luannt/application/chat-crm/application/docs/architecture/55-CORE-FLOW-COVERAGE-MATRIX.md), [43-CORE-CHAT-FLOW-EXTENSION-PLAN.md](file:///home/luannt/application/chat-crm/application/docs/architecture/43-CORE-CHAT-FLOW-EXTENSION-PLAN.md) và [44-ADVANCED-CHAT-FEATURES-PLAN.md](file:///home/luannt/application/chat-crm/application/docs/architecture/44-ADVANCED-CHAT-FEATURES-PLAN.md)), đây là **4 nhóm tính năng/bảng mà `chat-crm` đang MISS**:

| Nhóm Gap bên `chat-crm` | Bên Con Cũ (`uat_workgpt_ai`) đang có bảng gì? | Hiện trạng bên `chat-crm` (`application/`) | Hướng xử lý chuẩn theo Mindset `chat-crm` + `EAIS` |
| :--- | :--- | :--- | :--- |
| **GAP 1: Mở rộng Kênh & Chiều tin nhắn ở Core Chat** | • 12 `channel_type` (`webchat`, `shopee`, `line`, `telegram`, `viber`, `fb_comment`...)<br>• Tin chủ tài khoản gửi từ điện thoại (`is_self = true` ngoài CRM)<br>• Đồng bộ nhãn Zalo (`zalo_workgpt_tag_zalo_sync` `15` dòng) | • `provider_namespaces.provider_type` mới chỉ `CHECK IN ('ZALO','MESSENGER','WHATSAPP','FAKE')`.<br>• `manual OUT (MSG-03)` (tin chủ gửi từ điện thoại ngoài CRM) đang `CHƯA CÓ` (`55-CORE-FLOW-COVERAGE-MATRIX.md` dòng 90).<br>• Mới chỉ có Portal `tags`, chưa có bảng `provider_labels` đồng bộ với nhãn gốc của Zalo. | 1. Nới `CHECK` của `provider_type` trong `upgrade.sql` khi thêm kênh (`WEBCHAT`, `SHOPEE`, `LINE`...).<br>2. Hoàn thiện nhánh `manual OUT` trong `SessionService` (ghi `messages` với sender là participant `CONNECTION` + khoá `ECHO`, không tăng unread).<br>3. Giữ nguyên luật tách `tags` (nội bộ CRM) khỏi `provider_labels` (nhãn của Zalo). |
| **GAP 2: Phân công Nhân viên, Kiểm toán SLA & Phễu Bán hàng (`Plan 44: E01, E02, E03, E07`)** | • `conv_assignment` & `conv_assignment_log` (`67` dòng)<br>• `zalo_workgpt_time_sla` (`4`), `zalo_workgpt_sla_notification_log` (`28`), `zalo_workgpt_sla_pending`<br>• `funnel_stages` (`27`), `chat_funnel_logs` (`168`)<br>• `zalo_workgpt_audit_messages` (`1.189` dòng: `churn_risk`, `bot_no_reply`, `complaint`) | • **Chưa có bảng nào trong `schema/*.sql`!** (Mới được lên kế hoạch ở [44-ADVANCED-CHAT-FEATURES-PLAN.md](file:///home/luannt/application/chat-crm/application/docs/architecture/44-ADVANCED-CHAT-FEATURES-PLAN.md)).<br>• Hiện `chat-crm` mới có quyền truy cập (`provider_connection_shares`), chưa có khái niệm *"Hội thoại này đang giao cho nhân viên nào phụ trách (`Assignee`)"* và *"Đồng hồ đếm ngược SLA phản hồi"*. | Thiết kế các bảng Projection/State ăn theo consumer Kafka của `conversation_events` (tuyệt đối không nhét vào Transaction gửi/nhận tin nóng!):<br>• `conversation_assignments` (ai đang trực room nào).<br>• `sla_policies` & `conversation_sla_state` (đồng hồ SLA tính từ event `MESSAGE_CREATED` của `CONTACT` tới `MESSAGE_CREATED` của `CONNECTION`).<br>• `funnel_stages` & `conversation_funnel_state`. |
| **GAP 3: Kho Hồ sơ Khách hàng Hợp nhất & Đơn hàng CRM (`CRM Identity, Catalog & Orders`)** | • `crm_persons` (`2`), `crm_person_links` (`2`), `crm_merge_suggestions` (`0`)<br>• `crm_products` (`0`), `crm_orders` (`0`), `crm_order_items` (`0`), `crm_order_fulfilments` (`0`), `crm_payments` (`0`), `crm_activities` (`0`)<br>• `zalo_workgpt_sync_to_abms` (`0`) | • **Chưa có!** Trong `chat-crm` mới chỉ có `provider_contacts` (mỗi tài khoản Zalo nhìn cùng 1 khách ra 1 `provider_contact` riêng theo `provider_namespace_id`). Chưa có thực thể **`crm_persons` hợp nhất xuyên kênh/xuyên namespace** và chưa có bảng Đơn hàng / Sản phẩm. | Đặt lớp **`crm_*` (Hoặc kết nối với `EAIS` `facts` / `entities`)** làm tầng nghiệp vụ phía trên `provider_contacts`:<br>• Một `crm_person` nối `1–N` với `provider_contacts` qua `crm_person_contact_links(tenant_id, person_id, provider_contact_id)`.<br>• Luồng **Trạm 1 (`Data Digestion`)** đọc từ `messages` của `chat-crm`, qua **Cổng Toán Học** rồi ghi vào `crm_orders`, `crm_products`, `crm_persons`! |
| **GAP 4: Lớp Điều khiển AI, Kho Tài liệu RAG, Copilot & Ví Token (`AI Control Layer & FinOps`)** | • `zalo_workgpt_prompt` (`131`), `zalo_workgpt_customer_document` (`39`), `zalo_workgpt_user_documents` (`15`), `zalo_workgpt_auto_bot_off_state`<br>• `ai_assist_suggestions` (`15`), `ai_assist_summary_cache` (`25`), `ai_assist_feedback` (`1`)<br>• `ai_cost_rates` (`12`), `ai_pricing_items` (`23`), `ai_assist_usage` (`54`), `ai_wallets` | • Trong `chat-crm` hiện chỉ có đúng 1 cột `conversation_settings.setting_ai_reply` và hàng đợi RAM bắn webhook sang `CHAT_AI_DISPATCH_URL` ([AI-REPLY-CALLBACK.md](file:///home/luannt/application/chat-crm/application/docs/technical/AI-REPLY-CALLBACK.md#L137-L138) tự ghi nhận giới hạn: *"Câu hỏi nằm trong hàng đợi bộ nhớ trước khi phát: tiến trình chết lúc đó thì mất câu hỏi"*). | 1. Thêm bảng bền **`ai_dispatch_jobs`** trong `chat-crm` (giống `outbound_deliveries`) để tiến trình restart không mất câu hỏi gửi sang AI.<br>2. Toàn bộ phần Não AI (Chuẩn hóa tiếng Việt `S2`, Router `S4–S5`, Hybrid RAG `S6`, Khóa số 6 chiều `S9`, Ghi lệnh `C0–C7`) **không viết nhồi vào `chat-crm`**, mà để **[enterprise-ai-control-layer (EAIS)](file:///home/luannt/application/opensource/enterprise-ai-control-layer)** đảm nhận qua cổng `cmd/chatbridge` + `POST /v1/ai/replies`! |

---

## PHẦN 4. VIẾT LẠI FLOW DATABASE THEO MINDSET `chat-crm` + `EAIS` (KIẾN TRÚC HỢP NHẤT CHUẨN PRODUCTION)

Khi kết hợp **Mindset Database của `chat-crm` (9 nguyên tắc PostgreSQL + Canonical/Outbox/Projection)** với **Mindset AI Control của Quân IT (`EAIS` 7 Trạm)**, toàn bộ hệ thống chia làm **3 Vùng Dữ Liệu (`3 Bounded Database Zones`)** giao tiếp qua **Sự kiện Bền (`Durable Events`)**:

```mermaid
flowchart TB
    subgraph ZONE1 ["VÙNG 1: LÕI CHAT ĐA KÊNH (CHAT-CRM CANONICAL CORE - 27 BẢNG)"]
        Z1_IN["provider_event_log\n-> provider_external_events (có PARKED)\n-> provider_incoming_events"]
        Z1_CAN["conversations (latest_seq)\n+ conversation_participants (CONTACT/CONNECTION)\n+ messages (message_seq) + message_ingestion_keys (IN/OUT/ECHO)"]
        Z1_OUT["conversation_events (Kafka Outbox)\n+ conversation_inbox (1-1 Projection)\n+ outbound_deliveries (Pacing A10 & UNCERTAIN Guard)"]
        Z1_IN --> Z1_CAN --> Z1_OUT
    end

    subgraph ZONE2 ["VÙNG 2: MỞ RỘNG CRM & VẬN HÀNH (CONSUMER KAFKA TỪ CONVERSATION_EVENTS)"]
        Z2_ID["crm_persons + crm_person_contact_links\n+ crm_merge_suggestions (Hợp nhất khách xuyên kênh)"]
        Z2_ORD["crm_products + crm_orders + crm_order_items\n+ crm_order_quarantine (HELD_MATH_MISMATCH)"]
        Z2_OPS["conversation_assignments (Phân công ca)\n+ conversation_sla_state (Đồng hồ SLA)\n+ conversation_risk_audits (Churn/Complaint -> crm_activities)"]
    end

    subgraph ZONE3 ["VÙNG 3: BỘ NÃO KIỂM SOÁT AI (EAIS CONTROL LAYER S0 -> S10)"]
        Z3_DIG["Trạm 1: Data Digestion\n(Normalizer S2 + TR1..TR3 + Cổng Toán Học + Source of Truth Reconciler)"]
        Z3_ASK["Trạm 2 -> 6: Jev/Kev Router (S4-S5) -> Hybrid RAG 5 Lớp (S6)\n-> Context Builder (S7) -> MCP & C0..C7 -> LLM + Khóa Số 6 Chiều (S9)"]
    end

    Z1_OUT -- "1. Kafka Event: MESSAGE_CREATED" --> Z3_DIG
    Z3_DIG -- "2. Ghi dữ liệu đã qua Cổng Toán học (VERIFIED)" --> Z2_ID
    Z3_DIG -- "3. Ghi đơn hàng VERIFIED / HELD" --> Z2_ORD
    Z3_DIG -- "4. Ghi Facts & Evidence Chunks" --> Z3_ASK
    Z1_OUT -- "5. POST CHAT_AI_DISPATCH_URL (Payload v2)" --> Z3_ASK
    Z3_ASK -- "6. POST /v1/ai/replies (Đã khóa số 6 chiều S9)" --> Z1_OUT
    Z1_OUT -- "7. Kafka Event -> Sidecar SLA & Risk" --> Z2_OPS
```

### Ba nguyên tắc vàng khi thiết kế bảng mới theo Mindset `chat-crm`:
1. **Không bao giờ nhét việc nặng (AI, Bóc tách CRM, Tính SLA, Báo cáo) vào Transaction ghi tin nhắn của Vùng 1:**
   * Đường nóng của `chat-crm` chỉ làm đúng 1 việc nguyên tử: cấp `message_seq`, ghi `messages`, ghi `message_ingestion_keys`, ghi `conversation_events` (Outbox), cập nhật `conversation_inbox` rồi `COMMIT` ngay lập tức.
   * Mọi luồng `Data Digestion` (bóc SĐT, bóc đơn hàng, chấm `churn_risk`, đếm SLA) đều là **Consumer đọc từ `conversation_events` (qua Kafka hoặc bảng Outbox)**!
2. **Mọi bảng CRM mở rộng ở Vùng 2 đều tuân thủ đúng 9 Nguyên tắc PostgreSQL của `chat-crm`:**
   * Khoá chính `id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, kèm `UNIQUE (tenant_id, id)`.
   * Mọi khoá ngoại đều là **Composite FK có `tenant_id` ở đầu**:
     * Ví dụ: `crm_person_contact_links` nối `(tenant_id, provider_contact_id) REFERENCES provider_contacts(tenant_id, id)`.
     * `crm_orders` nối `(tenant_id, source_conversation_id, source_message_seq) REFERENCES messages(tenant_id, conversation_id, message_seq)`.
   * Đầy đủ bộ cột vòng đời: `version bigint NOT NULL DEFAULT 1 CHECK(version>0)`, `creator_id`, `modifier_id`, `created_at timestamptz`, `updated_at timestamptz` (có trigger `portal_touch_updated_at()`), `deleted_at`, `deleter_id`, và `COMMENT ON TABLE / COLUMN` cho 100% bảng/cột!
3. **Liên kết `provider_contacts` (của `chat-crm`) với `crm_persons` (Hồ sơ khách hàng toàn doanh nghiệp):**
   * Trong `chat-crm`, nếu khách `"Anh Trí"` nhắn tin cho 2 tài khoản Zalo khác nhau của công ty (2 `provider_namespaces` khác nhau), `chat-crm` tạo ra **2 dòng `provider_contacts` khác nhau** (vì Zalo cấp 2 `provider_uid` khác nhau cho 2 tài khoản).
   * Nhờ có **Flow 2 (`Data Digestion` bóc SĐT `0912345678` từ nội dung tin nhắn)**, lớp CRM ở Vùng 2 phát hiện cả 2 `provider_contacts` đó đều có cùng `contact_phone = '0912345678'`, liền tự động nối cả 2 vào cùng **1 hồ sơ gốc `crm_persons` (`Anh Trí`)** qua bảng `crm_person_contact_links`!

---

## PHẦN 5. QUY TRÌNH ĐỒNG BỘ / DI TRÚ DB TỪ CON CŨ (`uat_workgpt_ai`) SANG CON MỚI (`chat-crm`) (`7-STAGE TOPOLOGICAL DB SYNC PIPELINE`)

**Câu trả lời cho câu hỏi *"Có sync DB từ con cũ qua được không?"*:**
👉 **CÓ — hoàn toàn sync được toàn bộ dữ liệu lịch sử (`117` khách thuê bao, `305` bot, `2.391` khách chat, `7.061` hội thoại, `22.144` thành viên nhóm, `92.356` tin nhắn, `469` cảm xúc, `91` tag) từ DB cũ `uat_workgpt_ai` (`127.0.0.1:25433`) sang schema chuẩn của `chat-crm`!**

Nhưng vì `chat-crm` có hàng chục ràng buộc `CHECK`, `UNIQUE` và `Composite FOREIGN KEY` cực kỳ nghiêm ngặt, bạn **phải chạy script đồng bộ theo đúng 7 Bước Thứ Tự Tô-pô (`Topological Order`)** dưới đây (bước trước tạo khoá cha cho bước sau):

### Bước 1: Sync Danh tính Thuê bao & Nhân viên (`organizations` + `zalo_workgpt_customer` $\rightarrow$ `portal_users` + `portal_accounts`)
* Quét `117` dòng trong `zalo_workgpt_customer`:
  * Chuẩn hóa `user_email = lower(trim(email))` (nếu rỗng hoặc sai định dạng thì gán `NULL` để thoả `CHECK (user_email IS NULL OR (length(user_email) BETWEEN 3 AND 320 AND user_email=lower(user_email)))`).
  * Chèn vào `portal_users` với `sso_issuer = 'legacy-workgpt'`, `sso_subject = 'cust-' || id`.
  * Chèn vào `portal_accounts` với `tenant_id` tương ứng và lưu bảng ánh xạ tạm `map_customer_to_account(old_customer_id -> tenant_id, new_portal_account_id)`.

### Bước 2: Sync Không gian Định danh, Kết nối Bot & Quyền Chia sẻ (`zalo_workgpt_bot` + `zalo_workgpt_account_and_bot` $\rightarrow$ `provider_namespaces` + `provider_connections` + `provider_connection_shares`)
* Với mỗi dòng trong `zalo_workgpt_bot` (`305` dòng):
  * Chuẩn hóa `provider_type`: `'zalo' / 'ZALO'` $\rightarrow$ `'ZALO'`, `'messenger' / 'facebook'` $\rightarrow$ `'MESSENGER'`, `'whatsapp'` $\rightarrow$ `'WHATSAPP'`, các kênh thử nghiệm khác $\rightarrow$ `'FAKE'` (hoặc mở rộng `CHECK` của `provider_namespaces`).
  * `UPSERT` vào `provider_namespaces(tenant_id, provider_type, 'account', coalesce(nullif(uid_zalo,''), 'legacy-bot-' || id))`.
  * `INSERT` vào `provider_connections` và lưu ánh xạ `map_bot_to_connection(old_bot_id -> tenant_id, namespace_id, new_connection_id)`.
* Với mỗi dòng nhân viên được chia sẻ trong `zalo_workgpt_account_and_bot` (`306` dòng):
  * `INSERT` vào `provider_connection_shares` (đảm bảo thoả `CHECK (share_can_view OR NOT(share_can_send OR share_can_edit_message OR share_can_delete_message))`).

### Bước 3: Sync Danh bạ Khách hàng kèm Bóc tách SĐT từ Tin nhắn (`zalo_workgpt_user_chat` + `Trạm 1 Phone Digestion` $\rightarrow$ `provider_contacts`)
* Với mỗi dòng trong `zalo_workgpt_user_chat` (`2.391` dòng):
  * Nếu cột `phone` đang trống (`89.3%`), chạy hàm `ExtractNormalizedVNPhone` trên các tin nhắn của khách đó trong `zalo_workgpt_messages` để điền luôn SĐT chuẩn vào `contact_phone`.
  * Chuẩn hóa `contact_gender` về `1, 2, 3` hoặc `NULL` (thoả `CHECK (contact_gender IN (1,2,3))`).
  * `INSERT` vào `provider_contacts` theo `(tenant_id, provider_namespace_id, provider_uid)` và lưu ánh xạ `map_user_chat_to_contact`.

### Bước 4: Sync Hội thoại, Thành viên Room, Cài đặt & Trạng thái Đọc (`zalo_workgpt_conversation` + `zalo_workgpt_group` + `zalo_workgpt_group_detail` $\rightarrow$ `conversations` + `conversation_participants` + `conversation_settings` + `conversation_read_state`)
* Với mỗi hội thoại trong `zalo_workgpt_conversation` (`7.061` dòng) và `zalo_workgpt_group` (`4.084` dòng):
  * Nếu là Direct (`conversation_type = 1`): đảm bảo đã có dòng `provider_contacts` cho khách đó, gán `direct_peer_contact_id = contact.id` và **`conversation_external_key = contact.provider_uid`** (thoả cả `CHECK` lẫn invariant `F05`!).
  * Nếu là Group (`conversation_type = 2`): gán `direct_peer_contact_id = NULL` và `conversation_external_key = group_external_id`.
  * Tạo ngay dòng `conversation_participants` loại `'CONNECTION'` (cho chính bot của room) và các dòng loại `'CONTACT'` (cho peer của room Direct hoặc các thành viên trong `zalo_workgpt_group_detail`).
  * Tạo dòng 1–1 trong `conversation_settings` (ánh xạ trạng thái ghim và cờ bật AI từ `zalo_workgpt_setting_bot_reply_group` vào `setting_ai_reply`) và `conversation_read_state`.

### Bước 5: Sync `92.356` Tin nhắn, Cấp `message_seq` Đơn điệu & Ghi Khóa Khử trùng (`zalo_workgpt_messages` $\rightarrow$ `messages` + `message_ingestion_keys`)
* Trong từng `conversation_id`, đọc toàn bộ tin nhắn thuộc hội thoại đó từ `zalo_workgpt_messages` sắp xếp theo `(created_at ASC, id ASC)`:
  * Đánh số `message_seq = 1, 2, ..., K`.
  * Chuẩn hóa `message_content` về `UTF-8 NFC` (cắt trần `<= 16384 bytes`).
  * Chuẩn hóa cặp `(message_content_type, message_payload)` để **thoả tuyệt đối ràng buộc `CHECK ((message_content_type='text')=(message_payload IS NULL) OR message_status=2)`**:
    * Nếu tin cũ là `'text'` / `'CHAT'` $\rightarrow$ `message_content_type = 'text'`, `message_payload = NULL`.
    * Nếu tin cũ là `'image'`, `'file'`, `'video'`, `'CONTACT_CARD'`, `'sticker'` $\rightarrow$ đổi về đúng enum (`'image'`, `'file'`, `'video'`, `'card'`, `'sticker'`) và đóng gói URL/thông tin thẻ vào JSON object `message_payload` (`<= 8192 bytes`).
  * Chèn vào `messages` và chèn khoá tương ứng vào `message_ingestion_keys` (`INBOUND` cho tin khách, `ECHO` cho tin của connection).
  * Cập nhật `conversations.conversation_latest_seq = K` và `conversation_read_state.read_baseline_seq = K`.

### Bước 6: Sync Cảm xúc & Nhãn (`zalo_workgpt_message_reactions` + `zalo_workgpt_tag*` $\rightarrow$ `message_reactions` + `tags` + `conversation_tags`)
* Với `469` dòng trong `zalo_workgpt_message_reactions`: Lấy cảm xúc mới nhất của mỗi `(message_id, reactor_participant_id)`, chuẩn hóa mã icon về `[a-z0-9_:+-]{1,32}` rồi chèn vào `message_reactions`.
* Với `91` dòng trong `zalo_workgpt_tag` và `144` dòng trong `zalo_workgpt_tag_user`: Khử trùng `tag_name` theo tenant, chèn vào `tags`, rồi ánh xạ sang room của khách đó chèn vào `conversation_tags`.

### Bước 7: Chạy Hàm `RebuildInbox` Tất Định để Sinh Bảng Chiếu `conversation_inbox`
* Tuyệt đối không chép bảng `zalo_workgpt_messages_latest` cũ bị thiếu dòng!
* Chạy câu lệnh SQL tất định từ chính bảng `messages` vừa nạp ở Bước 5 để điền đủ 100% các dòng `conversation_inbox` (đảm bảo thoả `CHECK (num_nulls(last_message_id, last_message_seq, last_sender_id, last_message_preview, last_message_type, last_message_at) IN (0,6))`), đồng bộ gương `inbox_pinned` và `inbox_unread`.
