-- Journal external trước mapping; payload là snapshot event, không chứa cookies/token.
CREATE TABLE provider_external_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL,
 provider_connection_id bigint NOT NULL,
 external_owner_id bigint NOT NULL,
 external_provider text NOT NULL CHECK (length(external_provider) BETWEEN 1 AND 512),
 external_own_uid text NOT NULL CHECK (length(external_own_uid) BETWEEN 1 AND 512),
 external_thread_key text NOT NULL CHECK (length(external_thread_key) BETWEEN 1 AND 255),
 external_thread_type smallint NOT NULL CHECK (external_thread_type IN (1,2)),
 external_event_key text NOT NULL CHECK (length(external_event_key) BETWEEN 1 AND 128),
 external_event_kind text NOT NULL CHECK (external_event_kind IN ('MESSAGE','EDIT','DELETE','REACTION')),
 external_fingerprint text NOT NULL,
 external_payload jsonb NOT NULL CHECK (jsonb_typeof(external_payload)='object'),
 external_state text NOT NULL DEFAULT 'PENDING' CHECK (external_state IN ('PENDING','PROCESSING','RETRY','PARKED','PROCESSED','FAILED')),
 external_attempts integer NOT NULL DEFAULT 0 CHECK (external_attempts>=0),
 external_next_attempt_at timestamptz NOT NULL DEFAULT now(),
 external_claim_token text,
 external_claim_until timestamptz,
 external_error_code text,
 version bigint NOT NULL DEFAULT 1,
 creator_id bigint,
 modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 FOREIGN KEY (tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id),
 FOREIGN KEY (tenant_id,external_owner_id) REFERENCES portal_accounts(tenant_id,id),
 UNIQUE (tenant_id,provider_connection_id,external_provider,external_own_uid,external_thread_key,external_thread_type,external_event_kind,external_event_key),
 CHECK ((external_state='PROCESSING' AND external_claim_token IS NOT NULL AND external_claim_until IS NOT NULL) OR (external_state<>'PROCESSING' AND external_claim_token IS NULL AND external_claim_until IS NULL))
);
CREATE INDEX idx_external_connection ON provider_external_events(tenant_id,provider_connection_id,id DESC);
CREATE TRIGGER trg_external_updated BEFORE UPDATE ON provider_external_events FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE provider_external_events IS 'Durable external inbox trước resolve contact/room; không là canonical message hoặc provider protocol ACK. Dòng PROCESSED/FAILED quá CHAT_RETENTION_DAYS bị cronjob retention xoá cứng (không xoá mềm).';
COMMENT ON COLUMN provider_external_events.id IS 'ID work nội bộ.';
COMMENT ON COLUMN provider_external_events.tenant_id IS 'Tenant xác thực từ session source.';
COMMENT ON COLUMN provider_external_events.provider_connection_id IS 'Own provider connection nguồn.';
COMMENT ON COLUMN provider_external_events.external_owner_id IS 'Owner snapshot lúc accept; source cũ không được rebind vào owner mới.';
COMMENT ON COLUMN provider_external_events.external_provider IS 'Provider source snapshot, ví dụ ZALO.';
COMMENT ON COLUMN provider_external_events.external_own_uid IS 'UID tài khoản source; dedupe độc lập khi connection đổi account.';
COMMENT ON COLUMN provider_external_events.external_thread_key IS 'Thread key scoped theo connection/account.';
COMMENT ON COLUMN provider_external_events.external_event_key IS 'Immutable provider event key.';
COMMENT ON COLUMN provider_external_events.external_event_kind IS 'MESSAGE/EDIT/DELETE/REACTION; kind nằm trong identity event.';
COMMENT ON COLUMN provider_external_events.external_fingerprint IS 'Hash semantics, bỏ SentAt để replay time không đổi identity.';
COMMENT ON COLUMN provider_external_events.external_payload IS 'Snapshot normalized external envelope trước mapping; không secrets.';
COMMENT ON COLUMN provider_external_events.external_state IS 'PENDING chưa claim; PROCESSING có lease; RETRY hẹn lại (CHẶN việc mới hơn cùng thread theo FIFO); PARKED đỗ vì chưa map được (thiếu participant, echo của lần gửi chưa rõ kết cục) — KHÔNG chặn thread, tới external_next_attempt_at thì về PENDING thử lại, participant xuất hiện thì về ngay; PROCESSED đã handoff journal/known echo; FAILED cần recovery.';
COMMENT ON COLUMN provider_external_events.external_attempts IS 'Số lần claim, giới hạn retry ở service.';
COMMENT ON COLUMN provider_external_events.external_next_attempt_at IS 'Thời điểm được retry.';
COMMENT ON COLUMN provider_external_events.external_claim_token IS 'Fencing token của claim hiện hành.';
COMMENT ON COLUMN provider_external_events.external_claim_until IS 'Lease deadline; reclaim sau expiry.';
COMMENT ON COLUMN provider_external_events.external_error_code IS 'Category lỗi, không content/secret; với PARKED là lý do đỗ (unmapped_participant, echo_pending_delivery).';
COMMENT ON COLUMN provider_external_events.version IS 'Optimistic version của work.';
COMMENT ON COLUMN provider_external_events.creator_id IS 'Owner lúc accept.';
COMMENT ON COLUMN provider_external_events.modifier_id IS 'Actor recovery khi có.';
COMMENT ON COLUMN provider_external_events.created_at IS 'Thời điểm durable accept.';
COMMENT ON COLUMN provider_external_events.updated_at IS 'Trigger cập nhật khi work đổi.';

COMMENT ON COLUMN provider_external_events.external_thread_type IS '1 direct, 2 group; thuộc scoped identity để không va chạm thread key.';
-- Hai index của ClaimExternal; thứ tự cột phải khớp so sánh bộ trong claimExternalSQL. idx_external_thread_order cho quét
-- nhảy thread, dò đầu hàng và phép thử FIFO của loại khác MESSAGE; idx_external_message_order cho dò MESSAGE còn chờ đầu tiên
-- và phép thử FIFO "MESSAGE cũ hơn" (không có nó hai dò này tốn O(k) qua chuỗi k REACTION/EDIT chưa sẵn sàng ở đầu thread).
-- Đừng thêm index một phần khác mà các dò còn lại suy ra được — xem chú thích idx_incoming_connection_order trong chat.sql
-- (kể cả ghi chú DB cũ còn idx_external_pending: scripts/app.sh reset).
CREATE INDEX idx_external_thread_order ON provider_external_events(tenant_id,provider_connection_id,external_provider,external_own_uid,external_thread_type,external_thread_key,id) WHERE external_state IN ('PENDING','RETRY','PROCESSING');
CREATE INDEX idx_external_message_order ON provider_external_events(tenant_id,provider_connection_id,external_provider,external_own_uid,external_thread_type,external_thread_key,id) WHERE external_state NOT IN ('PROCESSED','FAILED','PARKED') AND external_event_kind='MESSAGE';
-- PARKED (D-e): hai index một phần cho tập dòng đỗ (nhỏ: chỉ dòng chưa map được). idx_external_parked_due cho vòng
-- quét đưa dòng tới hạn về PENDING; idx_external_parked_thread cho lúc participant xuất hiện đưa ngay dòng đỗ của
-- thread đó về PENDING. Dòng đỗ không nằm trong hai index của ClaimExternal nên không chặn việc khác của thread.
CREATE INDEX idx_external_parked_due ON provider_external_events(external_next_attempt_at) WHERE external_state='PARKED';
CREATE INDEX idx_external_parked_thread ON provider_external_events(tenant_id,provider_connection_id,external_provider,external_own_uid,external_thread_type,external_thread_key) WHERE external_state='PARKED';

-- Nhật ký thô sự kiện listener (v5, 27/10/2026).
CREATE TABLE provider_event_log (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL,
 provider_connection_id bigint NOT NULL,
 event_channel text NOT NULL CHECK(event_channel IN ('message','old_message','reaction','old_reaction','undo','typing','seen','delivered','upload','friend','group','connected','disconnected','error','unread_cleared','unread_mark','pin_conversations','voip','unhandled')),
 event_type text NOT NULL DEFAULT '' CHECK(length(event_type)<=64),
 event_thread_key text CHECK(event_thread_key IS NULL OR length(event_thread_key) BETWEEN 1 AND 255),
 event_payload jsonb NOT NULL CHECK(octet_length(event_payload::text)<=65536),
 FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint, modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz, deleter_id bigint
);
CREATE INDEX idx_event_log_connection ON provider_event_log(tenant_id,provider_connection_id,created_at);
CREATE TRIGGER provider_event_log_updated_at BEFORE UPDATE ON provider_event_log FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE provider_event_log IS 'Nhật ký THÔ mọi sự kiện listener provider nhận được (tin, cảm xúc, thu hồi, đang gõ, đã xem/đã nhận, tải tệp, kết bạn, nhóm, kết nối) để xem lại và đối soát; KHÔNG phải đường xử lý (tin vẫn đi journal). Ghi best-effort: ghi hỏng chỉ log, không chặn tin. Không ghi khoá mã hoá của SDK. Cronjob retention xoá dòng quá CHAT_RETENTION_DAYS.';
COMMENT ON COLUMN provider_event_log.id IS 'ID tăng dần của dòng nhật ký; retention quét theo id.';
COMMENT ON COLUMN provider_event_log.tenant_id IS 'Tenant của connection nhận sự kiện.';
COMMENT ON COLUMN provider_event_log.provider_connection_id IS 'Connection (tài khoản provider) đã nhận sự kiện qua listener.';
COMMENT ON COLUMN provider_event_log.event_channel IS 'Kênh listener của SDK: message (tin mới), old_message (tin backfill), reaction (cảm xúc), old_reaction (cảm xúc backfill), undo (thu hồi), typing (đang gõ), seen (đã xem), delivered (đã nhận), upload (tải tệp của SDK), friend (sự kiện kết bạn), group (sự kiện nhóm), connected và disconnected (trạng thái kết nối listener), error (lỗi listener; lỗi giải mã kèm msg_id + khung thô), unread_cleared (đã đọc ở thiết bị khác), unread_mark (đánh dấu/bỏ đánh dấu chưa đọc ở thiết bị khác), pin_conversations (ghim/bỏ ghim hội thoại), voip (sự kiện cuộc gọi), unhandled (khung SDK chưa định tuyến).';
COMMENT ON COLUMN provider_event_log.event_type IS 'Loại con SDK báo (msg_type của tin, action của sự kiện nhóm/kết bạn, kiểu thread của đang gõ); rỗng khi kênh không có loại con. Tối đa 64 ký tự.';
COMMENT ON COLUMN provider_event_log.event_thread_key IS 'Khoá thread provider (uid peer hoặc id nhóm) khi sự kiện gắn một thread; NULL khi không gắn (kết nối, lỗi, lô đã xem/đã nhận).';
COMMENT ON COLUMN provider_event_log.event_payload IS 'Dữ liệu gốc của SDK dạng JSON, tối đa 64 KB; lớn hơn thì chỉ ghi {"truncated":true,"bytes":N}. Có thể chứa nội dung tin và tên/ảnh thành viên: cùng mức nhạy cảm với messages.';
COMMENT ON COLUMN provider_event_log.version IS 'Phiên bản dòng; nhật ký không sửa nên luôn 1.';
COMMENT ON COLUMN provider_event_log.creator_id IS 'Không dùng, luôn NULL (dòng do listener ghi, không có người thao tác).';
COMMENT ON COLUMN provider_event_log.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN provider_event_log.created_at IS 'Instant BE nhận sự kiện từ listener; retention dọn theo cột này.';
COMMENT ON COLUMN provider_event_log.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp() (nhật ký không sửa nên bằng created_at).';
COMMENT ON COLUMN provider_event_log.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN provider_event_log.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
COMMENT ON INDEX idx_event_log_connection IS 'Xem nhật ký của một connection theo thời gian: tiền tố (tenant_id, provider_connection_id) rồi created_at.';
