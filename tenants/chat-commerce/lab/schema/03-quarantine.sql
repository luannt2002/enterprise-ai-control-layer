-- Global transport work: không suy tenant từ envelope chưa xác thực; quản trị ngoài portal API.
CREATE TABLE event_quarantines (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 event_consumer_group text NOT NULL CHECK(length(event_consumer_group) BETWEEN 1 AND 255),
 event_topic text NOT NULL CHECK(length(event_topic) BETWEEN 1 AND 255),
 event_partition integer NOT NULL CHECK(event_partition>=0),
 event_offset bigint NOT NULL CHECK(event_offset>=0),
 event_payload_hash text NOT NULL CHECK(event_payload_hash ~ '^[0-9a-f]{64}$'),
 event_reference jsonb NOT NULL CHECK(jsonb_typeof(event_reference)='object'),
 quarantine_reason text NOT NULL CHECK(quarantine_reason IN ('ENVELOPE_REJECTED','PERMANENT_PROJECTION_FAILURE','RETRY_EXHAUSTED','PERMANENT_NOTIFICATION_FAILURE')),
 quarantine_attempts integer NOT NULL CHECK(quarantine_attempts>=0),
 quarantine_resolved_at timestamptz,
 quarantine_resolution text CHECK(quarantine_resolution IS NULL OR quarantine_resolution='REBUILT'),
 CHECK((quarantine_resolved_at IS NULL)=(quarantine_resolution IS NULL)),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint, modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz, deleter_id bigint,
 UNIQUE(event_consumer_group,event_topic,event_partition,event_offset,event_payload_hash)
);
CREATE INDEX idx_event_quarantines_created ON event_quarantines(created_at,id) WHERE deleted_at IS NULL;
CREATE TRIGGER event_quarantines_updated_at BEFORE UPDATE ON event_quarantines FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE event_quarantines IS 'Durable quarantine trước broker ACK; chỉ hash/source và signed reference, không raw content. Owner resolve bằng rebuild; quarantine đã resolve quá CHAT_RETENTION_DAYS bị cronjob retention xoá cứng.';
COMMENT ON COLUMN event_quarantines.id IS 'ID nội bộ identity.';
COMMENT ON COLUMN event_quarantines.event_consumer_group IS 'Consumer scope của broker record.';
COMMENT ON COLUMN event_quarantines.event_topic IS 'Tên topic nguồn.';
COMMENT ON COLUMN event_quarantines.event_partition IS 'Partition nguồn không âm.';
COMMENT ON COLUMN event_quarantines.event_offset IS 'Offset record nguồn không âm.';
COMMENT ON COLUMN event_quarantines.event_payload_hash IS 'SHA256 key/value phân biệt topic recreate và dedupe khi reconsume.';
COMMENT ON COLUMN event_quarantines.event_reference IS 'Reference đã xác thực; object rỗng giá trị khi envelope rejected, không dùng tenant chưa tin cậy.';
COMMENT ON COLUMN event_quarantines.quarantine_reason IS 'ENVELOPE_REJECTED, PERMANENT_PROJECTION_FAILURE, RETRY_EXHAUSTED (projector) hoặc PERMANENT_NOTIFICATION_FAILURE (consumer thông báo C11 — không vào danh sách rebuild theo room vì rebuild dựng inbox, không sinh lại thông báo); không raw error chứa dữ liệu.';
COMMENT ON COLUMN event_quarantines.quarantine_attempts IS 'Số lần projection đã thử trước quarantine, zero khi envelope rejected.';
COMMENT ON COLUMN event_quarantines.version IS 'Version record cho lifecycle sau này.';
COMMENT ON COLUMN event_quarantines.creator_id IS 'NULL khi transport worker tạo, không gán account từ envelope.';
COMMENT ON COLUMN event_quarantines.modifier_id IS 'NULL khi transport worker xử lý.';
COMMENT ON COLUMN event_quarantines.created_at IS 'Instant durable persist trước offset ACK.';
COMMENT ON COLUMN event_quarantines.updated_at IS 'Instant update do trigger.';
COMMENT ON COLUMN event_quarantines.deleted_at IS 'Không dùng cho vòng đời (luôn NULL); index lọc deleted_at IS NULL. Dọn là xoá cứng bởi retention sau khi resolve.';
COMMENT ON COLUMN event_quarantines.deleter_id IS 'Không dùng, luôn NULL (xem deleted_at).';

CREATE INDEX idx_event_quarantines_room ON event_quarantines((event_reference->>'TenantID'),(event_reference->>'ConversationID'),id DESC) WHERE deleted_at IS NULL AND quarantine_reason<>'ENVELOPE_REJECTED';
CREATE INDEX idx_event_quarantines_modifier ON event_quarantines(modifier_id) WHERE modifier_id IS NOT NULL;
ALTER TABLE event_quarantines ADD FOREIGN KEY(modifier_id) REFERENCES portal_accounts(id);
COMMENT ON COLUMN event_quarantines.quarantine_resolved_at IS 'Instant owner đã rebuild current canonical và resolve cùng transaction.';
COMMENT ON COLUMN event_quarantines.quarantine_resolution IS 'NULL chưa resolve; REBUILT đã dựng lại inbox canonical, không replay untrusted payload.';
