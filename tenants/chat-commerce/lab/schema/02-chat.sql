-- Schema canonical lõi chat (v2): dựng bằng install/init; DB v1 nâng bằng upgrade.sql (giữ hai đường khớp nhau).
CREATE TABLE provider_namespaces (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL CHECK(length(tenant_id) BETWEEN 1 AND 128), provider_type text NOT NULL CHECK(provider_type IN ('ZALO','MESSENGER','WHATSAPP','FAKE')), namespace_kind text NOT NULL CHECK(namespace_kind IN ('account')), namespace_external_key text NOT NULL CHECK(length(namespace_external_key) BETWEEN 1 AND 512), UNIQUE(tenant_id,id), UNIQUE(tenant_id,provider_type,namespace_kind,namespace_external_key), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_namespaces IS 'Không gian định danh UID của provider trong tenant (vd một tài khoản Zalo): contact thuộc namespace, connection trỏ vào namespace. Upsert lúc tạo connection; chưa có đường sửa/xoá.';
CREATE TRIGGER provider_namespaces_updated_at BEFORE UPDATE ON provider_namespaces FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_namespaces.id IS 'ID nội bộ; FK ghép (tenant_id,id) từ provider_connections và provider_contacts.';
COMMENT ON COLUMN provider_namespaces.tenant_id IS 'Tenant sở hữu. Bảng gốc không có FK về portal_accounts nên tự giữ CHECK độ dài 1..128 như portal_accounts.';
COMMENT ON COLUMN provider_namespaces.provider_type IS 'Provider: ZALO, MESSENGER, WHATSAPP hoặc FAKE (provider giả cho fixture/test).';
COMMENT ON COLUMN provider_namespaces.namespace_kind IS 'Loại không gian UID trong provider; CHECK chỉ cho ''account'' (UID theo tài khoản đăng nhập) — đường ghi duy nhất (tạo connection) ghi đúng giá trị này. Thêm loại mới (vd UID theo app/OA) là đổi schema có chủ đích.';
COMMENT ON COLUMN provider_namespaces.namespace_external_key IS 'Khoá namespace phía provider do client khai lúc tạo connection (service giới hạn 1..255 byte, DB trần 512 ký tự); cùng tenant/provider_type/namespace_kind là duy nhất.';
COMMENT ON COLUMN provider_namespaces.version IS 'Phiên bản dòng; chưa có đường sửa (upsert lúc tạo connection không tăng) nên giữ 1.';
COMMENT ON COLUMN provider_namespaces.creator_id IS 'Portal account tạo namespace (owner của connection đầu tiên); không FK, NULL là seed/hệ thống.';
COMMENT ON COLUMN provider_namespaces.modifier_id IS 'Account ghi gần nhất; hiện luôn bằng creator_id.';
COMMENT ON COLUMN provider_namespaces.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_namespaces.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_namespaces.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN provider_namespaces.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE provider_connections (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, owner_portal_account_id bigint NOT NULL, provider_namespace_id bigint NOT NULL, connection_external_uid text NOT NULL CHECK(length(connection_external_uid) BETWEEN 1 AND 512), connection_name text NOT NULL CHECK(length(connection_name) BETWEEN 1 AND 100), connection_avatar_url text, connection_enabled boolean NOT NULL DEFAULT true, UNIQUE(tenant_id,id), UNIQUE(tenant_id,provider_namespace_id,connection_external_uid), FOREIGN KEY(tenant_id,owner_portal_account_id) REFERENCES portal_accounts(tenant_id,id), FOREIGN KEY(tenant_id,provider_namespace_id) REFERENCES provider_namespaces(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_connections IS 'Đầu kết nối provider của MỘT owner (tài khoản provider đã đăng nhập); owner 1─N connection, người được chia sẻ N─N qua provider_connection_shares. Credentials không nằm ở đây.';
CREATE TRIGGER provider_connections_updated_at BEFORE UPDATE ON provider_connections FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_connections.id IS 'ID nội bộ của connection; FK ghép (tenant_id,id) từ room, share, delivery, journal.';
COMMENT ON COLUMN provider_connections.tenant_id IS 'Tenant sở hữu; FK ghép buộc owner và namespace cùng tenant.';
COMMENT ON COLUMN provider_connections.owner_portal_account_id IS 'Membership owner (portal_accounts cùng tenant): người duy nhất được chia sẻ, đăng nhập lại và gửi lệnh owner-only.';
COMMENT ON COLUMN provider_connections.provider_namespace_id IS 'Namespace chứa UID của connection và contact của nó.';
COMMENT ON COLUMN provider_connections.connection_external_uid IS 'UID tài khoản provider của connection (vd uid Zalo đã đăng nhập); duy nhất trong namespace; service giới hạn 1..255 byte, DB trần 512 ký tự.';
COMMENT ON COLUMN provider_connections.connection_name IS 'Tên hiển thị trong portal, 1..100 ký tự.';
COMMENT ON COLUMN provider_connections.connection_avatar_url IS 'Ảnh đại diện; NULL khi chưa có.';
COMMENT ON COLUMN provider_connections.connection_enabled IS 'true thì listener/worker chạy cho connection; false thì claim delivery/command/journal bỏ qua connection. Chưa có API đổi cờ này.';
COMMENT ON COLUMN provider_connections.version IS 'Phiên bản dòng; chưa có đường sửa nên giữ 1.';
COMMENT ON COLUMN provider_connections.creator_id IS 'Owner tạo connection; không FK, NULL là seed/hệ thống.';
COMMENT ON COLUMN provider_connections.modifier_id IS 'Account ghi gần nhất; hiện luôn bằng creator_id.';
COMMENT ON COLUMN provider_connections.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_connections.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_connections.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN provider_connections.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE provider_contacts (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_namespace_id bigint NOT NULL, provider_type text NOT NULL, provider_uid text NOT NULL CHECK(length(provider_uid) BETWEEN 1 AND 255), provider_global_id text, contact_name text, contact_avatar_url text, contact_phone text, contact_email text, contact_gender smallint CHECK(contact_gender IN (1,2,3)), contact_birth_date date, UNIQUE(tenant_id,id), UNIQUE(tenant_id,provider_namespace_id,provider_uid), FOREIGN KEY(tenant_id,provider_namespace_id) REFERENCES provider_namespaces(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_contacts IS 'Khách/peer phía provider, UID theo namespace (cùng người ở hai namespace là hai contact). Upsert từ danh bạ/tin vào; trường vắng trong lần upsert bị ghi đè thành NULL.';
CREATE TRIGGER provider_contacts_updated_at BEFORE UPDATE ON provider_contacts FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_contacts.id IS 'ID nội bộ; direct room trỏ tới qua direct_peer_contact_id, participant CONTACT qua provider_contact_id.';
COMMENT ON COLUMN provider_contacts.tenant_id IS 'Tenant sở hữu; FK ghép tới namespace cùng tenant.';
COMMENT ON COLUMN provider_contacts.provider_namespace_id IS 'Namespace chứa provider_uid.';
COMMENT ON COLUMN provider_contacts.provider_type IS 'Provider của contact, chép từ connection lúc ghi (cùng giá trị provider_type của namespace); không CHECK riêng.';
COMMENT ON COLUMN provider_contacts.provider_uid IS 'UID của khách trong namespace (Zalo: UID theo tài khoản đang xem, khác nhau giữa các tài khoản); 1..255 ký tự; khoá upsert.';
COMMENT ON COLUMN provider_contacts.provider_global_id IS 'ID toàn cục của khách nếu provider có (Zalo Global ID, chung giữa các tài khoản); NULL khi provider không trả.';
COMMENT ON COLUMN provider_contacts.contact_name IS 'Tên hiển thị provider trả; NULL khi chưa biết.';
COMMENT ON COLUMN provider_contacts.contact_avatar_url IS 'Ảnh đại diện; NULL khi chưa biết.';
COMMENT ON COLUMN provider_contacts.contact_phone IS 'Số điện thoại provider trả; NULL khi chưa biết. Tìm list lọc theo chữ số của cột này.';
COMMENT ON COLUMN provider_contacts.contact_email IS 'Email provider trả, không xác minh; NULL khi chưa biết.';
COMMENT ON COLUMN provider_contacts.contact_gender IS 'Giới tính provider trả, mã 1, 2 hoặc 3; chưa có bảng nghĩa chốt (CORE-CHAT-API ghi CHƯA RÕ) nên app chỉ lưu và trả nguyên số; NULL khi chưa biết.';
COMMENT ON COLUMN provider_contacts.contact_birth_date IS 'Ngày sinh provider trả; NULL khi chưa biết.';
COMMENT ON COLUMN provider_contacts.version IS 'Phiên bản dòng; tăng mỗi lần upsert ghi đè hồ sơ.';
COMMENT ON COLUMN provider_contacts.creator_id IS 'Account (owner connection) lúc tạo; không FK, NULL là seed/hệ thống.';
COMMENT ON COLUMN provider_contacts.modifier_id IS 'Account của lần upsert gần nhất.';
COMMENT ON COLUMN provider_contacts.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_contacts.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_contacts.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN provider_contacts.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE provider_connection_shares (tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, portal_account_id bigint NOT NULL, share_can_view boolean NOT NULL DEFAULT true, share_can_send boolean NOT NULL DEFAULT false, share_can_edit_message boolean NOT NULL DEFAULT false, share_can_delete_message boolean NOT NULL DEFAULT false, share_conversation_scope text NOT NULL DEFAULT 'ALL' CHECK(share_conversation_scope IN ('ALL','SELECTED')), share_revoked_at timestamptz, PRIMARY KEY(tenant_id,provider_connection_id,portal_account_id), CHECK(share_can_view OR NOT(share_can_send OR share_can_edit_message OR share_can_delete_message)), FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id), FOREIGN KEY(tenant_id,portal_account_id) REFERENCES portal_accounts(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_connection_shares IS 'Chia sẻ một connection cho một membership khác cùng tenant: chỉ quyền chat (xem/gửi/sửa/thu hồi), phạm vi ALL hoặc SELECTED. Người nhận không chia sẻ tiếp; thu hồi bằng share_revoked_at, cấp lại thì upsert hồi sinh.';
CREATE TRIGGER provider_connection_shares_updated_at BEFORE UPDATE ON provider_connection_shares FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_connection_shares.tenant_id IS 'Tenant của connection và người nhận (FK ghép cả hai).';
COMMENT ON COLUMN provider_connection_shares.provider_connection_id IS 'Connection được chia sẻ.';
COMMENT ON COLUMN provider_connection_shares.portal_account_id IS 'Membership người nhận chia sẻ.';
COMMENT ON COLUMN provider_connection_shares.share_can_view IS 'Quyền xem room/tin; CHECK: có quyền gửi/sửa/thu hồi thì bắt buộc có quyền xem.';
COMMENT ON COLUMN provider_connection_shares.share_can_send IS 'Quyền gửi tin qua connection.';
COMMENT ON COLUMN provider_connection_shares.share_can_edit_message IS 'Quyền sửa tin đã gửi.';
COMMENT ON COLUMN provider_connection_shares.share_can_delete_message IS 'Quyền thu hồi tin.';
COMMENT ON COLUMN provider_connection_shares.share_conversation_scope IS 'ALL = mọi room của connection (không materialize từng room); SELECTED = chỉ các room trong provider_share_conversations.';
COMMENT ON COLUMN provider_connection_shares.share_revoked_at IS 'Thời điểm thu hồi; NULL = còn hiệu lực. Cấp lại (upsert) đặt về NULL.';
COMMENT ON COLUMN provider_connection_shares.version IS 'Phiên bản dòng; tăng khi cấp lại hoặc thu hồi.';
COMMENT ON COLUMN provider_connection_shares.creator_id IS 'Owner cấp chia sẻ lần đầu; không FK.';
COMMENT ON COLUMN provider_connection_shares.modifier_id IS 'Owner của lần cấp lại/thu hồi gần nhất.';
COMMENT ON COLUMN provider_connection_shares.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_connection_shares.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_connection_shares.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN provider_connection_shares.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversations (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, conversation_external_key text NOT NULL CHECK(length(conversation_external_key) BETWEEN 1 AND 512), conversation_type smallint NOT NULL CHECK(conversation_type IN (1,2)), conversation_name text, conversation_avatar_url text, direct_peer_contact_id bigint, conversation_latest_seq bigint NOT NULL DEFAULT 0 CHECK(conversation_latest_seq>=0), conversation_member_count integer NOT NULL DEFAULT 0 CHECK(conversation_member_count>=0), UNIQUE(tenant_id,id), UNIQUE(tenant_id,provider_connection_id,id), UNIQUE(tenant_id,provider_connection_id,conversation_external_key), CHECK((conversation_type=1 AND direct_peer_contact_id IS NOT NULL) OR (conversation_type=2 AND direct_peer_contact_id IS NULL)), FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id), FOREIGN KEY(tenant_id,direct_peer_contact_id) REFERENCES provider_contacts(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversations IS 'Room (hội thoại) của MỘT connection: direct (1 khách) hoặc group. conversation_latest_seq là bộ đếm seq chung cho cả tin lẫn event của room; ghi tin/event khoá dòng room. Không xoá.';
CREATE TRIGGER conversations_updated_at BEFORE UPDATE ON conversations FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversations.id IS 'ID nội bộ của room; FK ghép (tenant_id,id) hoặc (tenant_id,provider_connection_id,id) từ các bảng con.';
COMMENT ON COLUMN conversations.tenant_id IS 'Tenant sở hữu; FK ghép tới connection cùng tenant.';
COMMENT ON COLUMN conversations.provider_connection_id IS 'Connection sở hữu room; room không chuyển connection.';
COMMENT ON COLUMN conversations.conversation_external_key IS 'Khoá thread phía provider (direct: provider_uid của khách; group: id nhóm); duy nhất trong connection; 1..512 ký tự.';
COMMENT ON COLUMN conversations.conversation_type IS '1 direct (bắt buộc direct_peer_contact_id), 2 group (direct_peer_contact_id NULL).';
COMMENT ON COLUMN conversations.conversation_name IS 'Tên room (tên nhóm provider trả); NULL với direct (hiển thị tên contact) hoặc khi chưa biết.';
COMMENT ON COLUMN conversations.conversation_avatar_url IS 'Ảnh room; NULL khi chưa có.';
COMMENT ON COLUMN conversations.direct_peer_contact_id IS 'Khách của room direct; NULL với group (CHECK theo conversation_type).';
COMMENT ON COLUMN conversations.conversation_latest_seq IS 'Seq lớn nhất đã cấp trong room cho tin VÀ event (bộ đếm chung, không khe); tăng dưới khoá dòng room.';
COMMENT ON COLUMN conversations.conversation_member_count IS 'Số participant đang hoạt động (participant_active), tính lại khi thành viên vào/ra; 0 khi chưa biết.';
COMMENT ON COLUMN conversations.version IS 'Phiên bản dòng; tăng khi đếm lại thành viên (tăng seq không tăng version).';
COMMENT ON COLUMN conversations.creator_id IS 'Account tạo room (owner khi room sinh từ tin vào hoặc tạo tay); không FK.';
COMMENT ON COLUMN conversations.modifier_id IS 'Account ghi gần nhất; NULL khi worker/provider ghi.';
COMMENT ON COLUMN conversations.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversations.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversations.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN conversations.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE provider_share_conversations (tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, portal_account_id bigint NOT NULL, conversation_id bigint NOT NULL, PRIMARY KEY(tenant_id,provider_connection_id,portal_account_id,conversation_id), FOREIGN KEY(tenant_id,provider_connection_id,portal_account_id) REFERENCES provider_connection_shares(tenant_id,provider_connection_id,portal_account_id), FOREIGN KEY(tenant_id,provider_connection_id,conversation_id) REFERENCES conversations(tenant_id,provider_connection_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_share_conversations IS 'Danh sách room của chia sẻ phạm vi SELECTED. FK ghép buộc room thuộc đúng connection của share. PUT danh sách xoá cứng rồi chèn lại; thu hồi share không xoá các dòng này.';
CREATE TRIGGER provider_share_conversations_updated_at BEFORE UPDATE ON provider_share_conversations FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_share_conversations.tenant_id IS 'Tenant của share và room.';
COMMENT ON COLUMN provider_share_conversations.provider_connection_id IS 'Connection của share; cùng FK ghép tới room nên room phải thuộc connection này.';
COMMENT ON COLUMN provider_share_conversations.portal_account_id IS 'Membership người nhận chia sẻ.';
COMMENT ON COLUMN provider_share_conversations.conversation_id IS 'Room được phép trong phạm vi SELECTED.';
COMMENT ON COLUMN provider_share_conversations.version IS 'Phiên bản dòng; dòng chỉ chèn/xoá nên giữ 1.';
COMMENT ON COLUMN provider_share_conversations.creator_id IS 'Owner đặt danh sách; không FK.';
COMMENT ON COLUMN provider_share_conversations.modifier_id IS 'Bằng creator_id (dòng không bị sửa).';
COMMENT ON COLUMN provider_share_conversations.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_share_conversations.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_share_conversations.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN provider_share_conversations.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_participants (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, participant_kind text NOT NULL CHECK(participant_kind IN ('CONTACT','CONNECTION')), provider_contact_id bigint, provider_connection_id bigint, participant_active boolean NOT NULL DEFAULT true, UNIQUE(tenant_id,conversation_id,id), CHECK((participant_kind='CONTACT' AND provider_contact_id IS NOT NULL AND provider_connection_id IS NULL) OR (participant_kind='CONNECTION' AND provider_connection_id IS NOT NULL AND provider_contact_id IS NULL)), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), FOREIGN KEY(tenant_id,provider_contact_id) REFERENCES provider_contacts(tenant_id,id), FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_participants IS 'Thành viên room: CONTACT (khách) hoặc CONNECTION (chính connection, người gửi của tin đi). Direct và group dùng chung bảng; sender của tin tham chiếu participant cùng room. Rời nhóm = participant_active false, không xoá.';
CREATE TRIGGER conversation_participants_updated_at BEFORE UPDATE ON conversation_participants FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_participants.id IS 'ID nội bộ; messages.sender_participant_id và message_reactions.reactor_participant_id trỏ tới (FK ghép cùng room).';
COMMENT ON COLUMN conversation_participants.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_participants.conversation_id IS 'Room chứa participant.';
COMMENT ON COLUMN conversation_participants.participant_kind IS 'CONTACT (provider_contact_id có giá trị) hoặc CONNECTION (provider_connection_id có giá trị); CHECK buộc đúng một trong hai.';
COMMENT ON COLUMN conversation_participants.provider_contact_id IS 'Khách khi participant_kind = CONTACT; NULL khi CONNECTION.';
COMMENT ON COLUMN conversation_participants.provider_connection_id IS 'Connection khi participant_kind = CONNECTION; NULL khi CONTACT.';
COMMENT ON COLUMN conversation_participants.participant_active IS 'true = còn trong room; false = đã rời nhóm (giữ dòng vì tin cũ vẫn trỏ tới).';
COMMENT ON COLUMN conversation_participants.version IS 'Phiên bản dòng; tăng khi rời/vào lại.';
COMMENT ON COLUMN conversation_participants.creator_id IS 'Account ghi lúc thêm; không FK, NULL khi worker/provider thêm.';
COMMENT ON COLUMN conversation_participants.modifier_id IS 'Account của thay đổi gần nhất; NULL khi worker/provider.';
COMMENT ON COLUMN conversation_participants.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_participants.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_participants.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN conversation_participants.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_read_state (tenant_id text NOT NULL, conversation_id bigint NOT NULL, read_seq bigint NOT NULL DEFAULT 0 CHECK(read_seq>=0), seen_seq bigint NOT NULL DEFAULT 0 CHECK(seen_seq>=read_seq), read_baseline_seq bigint NOT NULL DEFAULT 0, clear_before_seq bigint NOT NULL DEFAULT 0 CHECK(clear_before_seq>=0), PRIMARY KEY(tenant_id,conversation_id), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_read_state IS 'Trạng thái đọc DÙNG CHUNG của cả CRM cho một room (1─1 với room), không theo từng portal account và không phải read receipt của provider. Các con trỏ chỉ tăng.';
CREATE TRIGGER conversation_read_state_updated_at BEFORE UPDATE ON conversation_read_state FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_read_state.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_read_state.conversation_id IS 'Room (khoá chính cùng tenant_id).';
COMMENT ON COLUMN conversation_read_state.read_seq IS 'Seq tin lớn nhất CRM đã đọc (chung mọi người xem room); chỉ tăng; tin khách có seq lớn hơn là chưa đọc.';
COMMENT ON COLUMN conversation_read_state.seen_seq IS 'Seq đã hiển thị tới client; CHECK seen_seq >= read_seq; hiện được đẩy cùng read_seq.';
COMMENT ON COLUMN conversation_read_state.read_baseline_seq IS 'Mốc nền tính chưa đọc (chưa đọc = seq > GREATEST(read_seq, read_baseline_seq, clear_before_seq)); chưa có đường ghi nên luôn 0.';
COMMENT ON COLUMN conversation_read_state.clear_before_seq IS 'Mốc xoá lịch sử phía CRM: tin có seq <= mốc này không trả ở timeline/list; 0 = chưa xoá lần nào. Không xoá dữ liệu.';
COMMENT ON COLUMN conversation_read_state.version IS 'Phiên bản dòng; tăng mỗi lần đọc/xoá lịch sử thực sự đổi con trỏ.';
COMMENT ON COLUMN conversation_read_state.creator_id IS 'Không dùng: dòng tạo cùng room, luôn NULL.';
COMMENT ON COLUMN conversation_read_state.modifier_id IS 'Account đọc/xoá lịch sử gần nhất (chỉ ghi nhận, không phải trạng thái riêng của account).';
COMMENT ON COLUMN conversation_read_state.created_at IS 'Instant tạo dòng (cùng lúc tạo room).';
COMMENT ON COLUMN conversation_read_state.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_read_state.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_read_state.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_settings (tenant_id text NOT NULL, conversation_id bigint NOT NULL, setting_pinned_at timestamptz, setting_muted_until timestamptz, setting_mute_forever boolean NOT NULL DEFAULT false, setting_archived_at timestamptz, PRIMARY KEY(tenant_id,conversation_id), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint, setting_ai_reply boolean NOT NULL DEFAULT false);
COMMENT ON TABLE conversation_settings IS 'Ghim/tắt tiếng/lưu trữ/bật trả lời AI của một room, CHUNG cho owner và mọi người được chia sẻ (không theo từng account). Owner đặt bằng PUT (ghim/tắt tiếng/lưu trữ thay toàn bộ; ai_reply bỏ trống = giữ nguyên).';
CREATE TRIGGER conversation_settings_updated_at BEFORE UPDATE ON conversation_settings FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_settings.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_settings.conversation_id IS 'Room (khoá chính cùng tenant_id).';
COMMENT ON COLUMN conversation_settings.setting_pinned_at IS 'Thời điểm ghim; NULL = không ghim. List xếp room ghim lên đầu.';
COMMENT ON COLUMN conversation_settings.setting_muted_until IS 'Tắt tiếng tới thời điểm này (thông báo bỏ qua khi > now()); NULL = không hẹn giờ. Chưa có đường ghi.';
COMMENT ON COLUMN conversation_settings.setting_mute_forever IS 'true = tắt tiếng vô hạn (consumer thông báo bỏ qua room).';
COMMENT ON COLUMN conversation_settings.setting_archived_at IS 'Thời điểm lưu trữ; NULL = không lưu trữ.';
COMMENT ON COLUMN conversation_settings.version IS 'Phiên bản dòng; tăng mỗi lần PUT cài đặt.';
COMMENT ON COLUMN conversation_settings.creator_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN conversation_settings.modifier_id IS 'Owner đặt cài đặt gần nhất.';
COMMENT ON COLUMN conversation_settings.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_settings.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_settings.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_settings.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
COMMENT ON COLUMN conversation_settings.setting_ai_reply IS 'true = tin nhóm tag đúng tài khoản của connection được gửi sang dịch vụ AI để trả lời (AIReplyService, mô hình callback); mặc định false = không hỏi AI.';
CREATE TABLE messages (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, message_seq bigint NOT NULL CHECK(message_seq>0), sender_participant_id bigint NOT NULL, sent_by_portal_account_id bigint, message_content text NOT NULL CHECK(octet_length(message_content)<=16384), message_content_type text NOT NULL DEFAULT 'text' CHECK(message_content_type IN ('text','image','file','video','link','card','sticker')), message_payload jsonb CHECK(message_payload IS NULL OR (jsonb_typeof(message_payload)='object' AND octet_length(message_payload::text)<=8192)), CHECK((message_content_type='text')=(message_payload IS NULL) OR message_status=2), message_reply_to_seq bigint, message_status smallint NOT NULL DEFAULT 1 CHECK(message_status IN (1,2)), message_sent_at timestamptz NOT NULL, message_ingested_at timestamptz NOT NULL DEFAULT now(), message_edited_at timestamptz, UNIQUE(tenant_id,id), UNIQUE(tenant_id,conversation_id,message_seq), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), FOREIGN KEY(tenant_id,conversation_id,sender_participant_id) REFERENCES conversation_participants(tenant_id,conversation_id,id), FOREIGN KEY(tenant_id,sent_by_portal_account_id) REFERENCES portal_accounts(tenant_id,id), FOREIGN KEY(tenant_id,conversation_id,message_reply_to_seq) REFERENCES messages(tenant_id,conversation_id,message_seq), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE messages IS 'Tin canonical của room: một dòng mỗi tin, seq duy nhất trong room (chung bộ đếm với event). Thu hồi là tombstone toàn cục (message_status 2, xoá trắng nội dung), không xoá dòng; retention KHÔNG dọn bảng này.';
CREATE TRIGGER messages_updated_at BEFORE UPDATE ON messages FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN messages.id IS 'ID nội bộ của tin; FK ghép (tenant_id,id) từ delivery, khoá ingestion, receipt, reaction.';
COMMENT ON COLUMN messages.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN messages.conversation_id IS 'Room chứa tin.';
COMMENT ON COLUMN messages.message_seq IS 'Seq của tin trong room (> 0), cấp từ conversation_latest_seq dưới khoá room; duy nhất cùng (tenant_id, conversation_id).';
COMMENT ON COLUMN messages.sender_participant_id IS 'Participant gửi (CONTACT với tin khách, CONNECTION với tin đi); FK ghép buộc cùng room.';
COMMENT ON COLUMN messages.sent_by_portal_account_id IS 'Membership đã bấm gửi trên portal (attribution); NULL với tin khách và tin chủ gửi từ thiết bị khác.';
COMMENT ON COLUMN messages.message_content IS 'Nội dung chữ (<= 16384 byte); rỗng sau khi thu hồi. Đọc qua VisibleSQL nên tin ẩn/thu hồi trả rỗng.';
COMMENT ON COLUMN messages.message_content_type IS 'Loại tin: text, image, file, video, link, card hoặc sticker; khác text thì message_payload bắt buộc (trừ tin đã thu hồi).';
COMMENT ON COLUMN messages.message_payload IS 'message_payload: phần có kiểu của tin không phải text (C06): media đã upload (attachment_id + metadata do server điền), media provider lưu (url), link, card, sticker. NULL khi tin text hoặc đã thu hồi; đọc ra theo cùng luật hiển thị với message_content. Trần 8 KiB.';
COMMENT ON COLUMN messages.message_reply_to_seq IS 'Seq của tin được trả lời trong cùng room (FK ghép); NULL khi không trả lời.';
COMMENT ON COLUMN messages.message_status IS '1 normal, 2 global tombstone; content response rỗng khi tombstone.';
COMMENT ON COLUMN messages.message_sent_at IS 'Giờ gửi gốc (provider báo với tin vào, giờ nhận lệnh với tin đi); preview list chọn theo cột này.';
COMMENT ON COLUMN messages.message_ingested_at IS 'Instant core ghi tin (khác message_sent_at khi tin đến trễ).';
COMMENT ON COLUMN messages.message_edited_at IS 'Lần sửa gần nhất; NULL = chưa sửa.';
COMMENT ON COLUMN messages.version IS 'Phiên bản dòng; tăng mỗi lần sửa/thu hồi; khoá command sửa/thu hồi dùng version + 1.';
COMMENT ON COLUMN messages.creator_id IS 'Account gửi (tin đi) hoặc owner connection (tin vào); không FK.';
COMMENT ON COLUMN messages.modifier_id IS 'Account của lần sửa/thu hồi gần nhất.';
COMMENT ON COLUMN messages.created_at IS 'Instant ghi dòng (cùng message_ingested_at).';
COMMENT ON COLUMN messages.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN messages.deleted_at IS 'Thời điểm thu hồi (đi cùng message_status 2); NULL = chưa thu hồi.';
COMMENT ON COLUMN messages.deleter_id IS 'Account thu hồi; NULL khi chưa thu hồi.';
-- MSG-01: preview chọn theo giờ gửi gốc (max theo room + cửa sổ biên) — cần quét ngược theo giờ gửi trong room.
CREATE INDEX idx_messages_room_sent_at ON messages(tenant_id,conversation_id,message_sent_at);
-- Retention delivery (cronjob retention) đi từ tin đã thu hồi thay vì quét mọi delivery: index một phần chỉ chứa tin
-- message_status 2 nên nhỏ, và chỉ được ghi thêm khi một tin bị thu hồi.
CREATE INDEX idx_messages_recalled ON messages(id) WHERE message_status=2;
COMMENT ON INDEX idx_messages_recalled IS 'Tin đã thu hồi theo id: retention dọn delivery của tin đã thu hồi quá hạn đi theo index này (không quét cả outbound_deliveries).';
CREATE TABLE message_ingestion_keys (tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, conversation_id bigint NOT NULL, ingestion_direction text NOT NULL CHECK(ingestion_direction IN ('INBOUND','OUTBOUND','ECHO')), ingestion_key text NOT NULL CHECK(length(ingestion_key) BETWEEN 1 AND 255), ingestion_request_fingerprint text NOT NULL, message_id bigint NOT NULL, PRIMARY KEY(tenant_id,provider_connection_id,conversation_id,ingestion_direction,ingestion_key), FOREIGN KEY(tenant_id,message_id) REFERENCES messages(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE message_ingestion_keys IS 'Khoá idempotency bất biến của tin theo hướng: INBOUND (id tin provider), OUTBOUND (khoá gửi của client), ECHO (uid provider của tin mình đã gửi). Ghi cùng giao dịch với tin; retention KHÔNG dọn (nguồn dedupe).';
-- Command react trên tin không có delivery (tin khách) tra khoá provider theo message_id; khoá chính bắt đầu bằng room nên không phục vụ được.
CREATE INDEX idx_message_ingestion_keys_message ON message_ingestion_keys(tenant_id,message_id);
COMMENT ON INDEX idx_message_ingestion_keys_message IS 'Tra khoá provider (INBOUND/ECHO) theo tin cho ExternalUID của command react; tránh quét dải khoá của room.';
CREATE TRIGGER message_ingestion_keys_updated_at BEFORE UPDATE ON message_ingestion_keys FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN message_ingestion_keys.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN message_ingestion_keys.provider_connection_id IS 'Connection nguồn của khoá.';
COMMENT ON COLUMN message_ingestion_keys.conversation_id IS 'Room của tin.';
COMMENT ON COLUMN message_ingestion_keys.ingestion_direction IS 'INBOUND = tin khách từ provider; OUTBOUND = tin gửi qua API (khoá client); ECHO = provider báo lại tin mình đã gửi (ghi khi delivery SENT có uid).';
COMMENT ON COLUMN message_ingestion_keys.ingestion_key IS 'Khoá trong hướng: INBOUND/ECHO là id tin provider; OUTBOUND là "<account_id>:<client_msg_id>"; 1..255 ký tự.';
COMMENT ON COLUMN message_ingestion_keys.ingestion_request_fingerprint IS 'Băm nội dung ngữ nghĩa của lần ghi đầu; cùng khoá khác băm thì từ chối 409 thay vì tạo tin thứ hai.';
COMMENT ON COLUMN message_ingestion_keys.message_id IS 'Tin đã ghi cho khoá này.';
COMMENT ON COLUMN message_ingestion_keys.version IS 'Phiên bản dòng; khoá bất biến nên giữ 1.';
COMMENT ON COLUMN message_ingestion_keys.creator_id IS 'Account gửi (OUTBOUND) hoặc owner connection (INBOUND); NULL với ECHO do worker gửi ghi. Không FK.';
COMMENT ON COLUMN message_ingestion_keys.modifier_id IS 'Bằng creator_id (dòng không bị sửa).';
COMMENT ON COLUMN message_ingestion_keys.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN message_ingestion_keys.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN message_ingestion_keys.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN message_ingestion_keys.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_events (event_id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, event_seq bigint NOT NULL CHECK(event_seq>0), event_type text NOT NULL, event_target_message_seq bigint, event_actor_account_id bigint, event_payload jsonb NOT NULL DEFAULT '{}', event_epoch bigint NOT NULL, event_schema_version integer NOT NULL DEFAULT 1 CHECK(event_schema_version=1), event_published_at timestamptz, UNIQUE(tenant_id,conversation_id,event_seq), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_events IS 'Outbox kiêm log đồng bộ của room: mỗi thay đổi một event, seq chung bộ đếm với tin. Relay publish Kafka theo event_id rồi đặt event_published_at; client đồng bộ theo seq + epoch. Retention KHÔNG dọn (nguồn sync).';
CREATE TRIGGER conversation_events_updated_at BEFORE UPDATE ON conversation_events FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_events.event_id IS 'ID toàn cục tăng dần; relay publish theo thứ tự này (khớp thứ tự commit).';
COMMENT ON COLUMN conversation_events.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_events.conversation_id IS 'Room của event.';
COMMENT ON COLUMN conversation_events.event_seq IS 'Seq trong room (> 0), cùng bộ đếm conversation_latest_seq với tin; duy nhất trong room.';
COMMENT ON COLUMN conversation_events.event_type IS 'Loại event, không CHECK; mã hiện ghi: CONVERSATION_CREATED, MESSAGE_CREATED, MESSAGE_EDITED, MESSAGE_DELETED, MESSAGE_HIDDEN, RANGE_HIDDEN, HISTORY_CLEARED, READ_UPDATED, SETTINGS_UPDATED, TAGS_UPDATED, REACTION_UPDATED, MEMBER_JOINED, MEMBER_LEFT, DELIVERY_UPDATED, PROVIDER_COMMAND_UPDATED, RECONCILIATION_REQUESTED, INBOX_REBUILT.';
COMMENT ON COLUMN conversation_events.event_target_message_seq IS 'Seq của tin bị tác động (tạo/sửa/thu hồi/ẩn/delivery); NULL với event cấp room.';
COMMENT ON COLUMN conversation_events.event_actor_account_id IS 'Membership gây ra event; NULL (0 ở mã) khi worker/provider.';
COMMENT ON COLUMN conversation_events.event_payload IS 'Dữ liệu quan sát nhỏ (vd trạng thái delivery, tag_id); nội dung tin KHÔNG nằm ở đây mà đọc lại từ messages qua luật hiển thị.';
COMMENT ON COLUMN conversation_events.event_epoch IS 'timeline_state.timeline_epoch lúc ghi; client thấy epoch đổi thì đồng bộ lại từ đầu.';
COMMENT ON COLUMN conversation_events.event_schema_version IS 'Phiên bản hình dạng event; hiện chỉ 1 (CHECK).';
COMMENT ON COLUMN conversation_events.event_published_at IS 'Lúc relay đã publish Kafka; NULL = còn chờ (idx_events_pending).';
COMMENT ON COLUMN conversation_events.version IS 'Phiên bản dòng; tăng khi relay đánh dấu đã publish.';
COMMENT ON COLUMN conversation_events.creator_id IS 'Không dùng, luôn NULL (người gây event ở event_actor_account_id).';
COMMENT ON COLUMN conversation_events.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN conversation_events.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_events.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_events.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_events.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_inbox (tenant_id text NOT NULL, conversation_id bigint NOT NULL, provider_connection_id bigint NOT NULL, last_message_id bigint, last_message_seq bigint, last_sender_id bigint, last_message_preview text, last_message_type text, last_message_at timestamptz, inbox_activity_at timestamptz NOT NULL, last_message_deleted boolean NOT NULL DEFAULT false, last_event_seq bigint NOT NULL DEFAULT 0, inbox_pinned boolean NOT NULL DEFAULT false, inbox_unread boolean NOT NULL DEFAULT false, PRIMARY KEY(tenant_id,conversation_id), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), CONSTRAINT conversation_inbox_connection_fkey FOREIGN KEY(tenant_id,provider_connection_id,conversation_id) REFERENCES conversations(tenant_id,provider_connection_id,id), CONSTRAINT conversation_inbox_last_message_check CHECK(num_nulls(last_message_id,last_message_seq,last_sender_id,last_message_preview,last_message_type,last_message_at) IN (0,6)), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_inbox IS 'Bản chiếu cho list inbox, đúng MỘT dòng mỗi room (tạo cùng room, kể cả room chưa có tin). Projector (consumer Kafka) ghi các cột tin cuối và inbox_activity_at; hai cột gương inbox_pinned, inbox_unread được đặt lại từ canonical cuối mỗi giao dịch ghi room và mỗi lần chiếu. Dựng lại được từ canonical (rebuild tạo lại cả dòng của room chưa có tin). last_event_seq chặn ghi lùi khi event đến lệch thứ tự.';
CREATE TRIGGER conversation_inbox_updated_at BEFORE UPDATE ON conversation_inbox FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_inbox.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_inbox.conversation_id IS 'Room (khoá chính cùng tenant_id).';
COMMENT ON COLUMN conversation_inbox.last_message_id IS 'Tin làm preview (tin có giờ gửi gốc mới nhất); NULL khi room chưa có tin (sáu cột tin cuối cùng NULL hoặc cùng có giá trị, CHECK conversation_inbox_last_message_check).';
COMMENT ON COLUMN conversation_inbox.last_message_seq IS 'Seq của tin preview; NULL khi room chưa có tin.';
COMMENT ON COLUMN conversation_inbox.last_sender_id IS 'Participant gửi tin preview (conversation_participants.id); NULL khi room chưa có tin.';
COMMENT ON COLUMN conversation_inbox.last_message_preview IS 'Đoạn đầu nội dung tin preview lúc chiếu; NULL khi room chưa có tin. List hiện đọc preview thẳng từ messages qua VisibleSQL (120 ký tự đầu), không hiển thị cột này.';
COMMENT ON COLUMN conversation_inbox.last_message_type IS 'message_content_type của tin preview (text, image, file, video, link, card, sticker); NULL khi room chưa có tin.';
COMMENT ON COLUMN conversation_inbox.last_message_at IS 'Giờ gửi gốc của tin preview; NULL khi room chưa có tin.';
COMMENT ON COLUMN conversation_inbox.inbox_activity_at IS 'Khoá sắp xếp list (mới trước), cùng inbox_pinned và conversation_id làm keyset. Room chưa có tin: giờ tạo room; mỗi lần chiếu tin chỉ tăng, lấy giờ nhận tin mới nhất.';
COMMENT ON COLUMN conversation_inbox.last_message_deleted IS 'true khi tin preview đã thu hồi lúc chiếu.';
COMMENT ON COLUMN conversation_inbox.last_event_seq IS 'Seq event mới nhất đã chiếu (0 khi chưa chiếu tin nào); projector bỏ event có seq nhỏ hơn (chống ghi lùi).';
COMMENT ON COLUMN conversation_inbox.provider_connection_id IS 'Connection của room, chép từ conversations lúc tạo dòng và không đổi (khoá ngoại ghép giữ đúng cặp room–connection). Có cột này thì trang list đọc theo index của từng connection thay vì dựng mọi room nhìn thấy.';
COMMENT ON COLUMN conversation_inbox.inbox_pinned IS 'Gương của conversation_settings.setting_pinned_at IS NOT NULL, đặt lại cuối mỗi giao dịch ghi room (cùng giao dịch với cài đặt) và mỗi lần chiếu. Đứng đầu thứ tự trang: room ghim lên trước.';
COMMENT ON COLUMN conversation_inbox.inbox_unread IS 'true khi room còn tin khách chưa đọc, CÙNG điều kiện với số chưa đọc của list (tin của contact sau mốc read/baseline/clear, chưa thu hồi, chưa ẩn). Đặt lại cuối mỗi giao dịch ghi room và mỗi lần chiếu; lọc chưa đọc đi index một phần idx_inbox_unread.';
COMMENT ON COLUMN conversation_inbox.version IS 'Phiên bản dòng; tăng mỗi lần chiếu lại.';
COMMENT ON COLUMN conversation_inbox.creator_id IS 'Không dùng, luôn NULL (projector ghi).';
COMMENT ON COLUMN conversation_inbox.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN conversation_inbox.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_inbox.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_inbox.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_inbox.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE outbound_deliveries (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, message_id bigint NOT NULL, provider_connection_id bigint NOT NULL, delivery_request_key text NOT NULL DEFAULT gen_random_uuid()::text CHECK(length(delivery_request_key) BETWEEN 1 AND 512), delivery_payload jsonb NOT NULL CHECK(jsonb_typeof(delivery_payload)='object' AND delivery_payload ?& ARRAY['content','content_type'] AND jsonb_typeof(delivery_payload->'content')='string' AND octet_length(delivery_payload->>'content')<=16384 AND delivery_payload->>'content_type' IN ('text','image','file','video','link','card','sticker') AND (NOT delivery_payload ? 'payload' OR jsonb_typeof(delivery_payload->'payload')='object')), delivery_state text NOT NULL DEFAULT 'PENDING' CHECK(delivery_state IN ('PENDING','PROCESSING','SENT','DELIVERED','READ','RETRY','UNCERTAIN','FAILED')), delivery_external_message_uid text, delivery_attempts integer NOT NULL DEFAULT 0, delivery_next_attempt_at timestamptz NOT NULL DEFAULT now(), delivery_claim_token text, delivery_claim_until timestamptz, delivery_last_error_code text, UNIQUE(tenant_id,message_id,provider_connection_id), FOREIGN KEY(tenant_id,message_id) REFERENCES messages(tenant_id,id), FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE outbound_deliveries IS 'Việc gửi một tin đi qua một connection (1─1 tin × connection) VÀ ánh xạ lâu dài tin ↔ uid provider: lệnh sửa/thu hồi/cảm xúc, echo và trạng thái hiển thị đều đọc dòng này. Retention chỉ xoá dòng đã kết thúc của tin đã thu hồi.';
CREATE TRIGGER outbound_deliveries_updated_at BEFORE UPDATE ON outbound_deliveries FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN outbound_deliveries.id IS 'ID việc gửi; claim theo id tăng dần.';
COMMENT ON COLUMN outbound_deliveries.tenant_id IS 'Tenant của tin.';
COMMENT ON COLUMN outbound_deliveries.message_id IS 'Tin cần gửi.';
COMMENT ON COLUMN outbound_deliveries.provider_connection_id IS 'Connection gửi tin.';
COMMENT ON COLUMN outbound_deliveries.delivery_state IS 'PENDING chờ gửi; PROCESSING đang giữ lease; SENT provider nhận; DELIVERED/READ provider báo đã tới/đã đọc (không hạ cấp); RETRY lỗi tạm, hẹn lại; UNCERTAIN không rõ đã gửi chưa, phải tra cứu trước khi gửi lại; FAILED dừng (lỗi vĩnh viễn, hết lượt hoặc huỷ).';
COMMENT ON COLUMN outbound_deliveries.delivery_external_message_uid IS 'uid tin phía provider sau khi gửi được; lệnh sửa/thu hồi/cảm xúc và khớp echo cần nó. NULL khi chưa gửi được.';
COMMENT ON COLUMN outbound_deliveries.delivery_attempts IS 'Số lần claim tự động (dừng ở 5); reconcile của owner đặt lại 0.';
COMMENT ON COLUMN outbound_deliveries.delivery_next_attempt_at IS 'Sớm nhất được claim lại (backoff).';
COMMENT ON COLUMN outbound_deliveries.delivery_claim_token IS 'Fencing token của lần claim hiện hành; mọi lần ghi kết cục phải khớp token. NULL khi chưa claim hoặc đã ghi kết cục.';
COMMENT ON COLUMN outbound_deliveries.delivery_claim_until IS 'Hạn lease; PROCESSING quá hạn thì worker khác claim lại (đi đường tra cứu). NULL ngoài PROCESSING.';
COMMENT ON COLUMN outbound_deliveries.delivery_last_error_code IS 'Mã lỗi gần nhất (vd cancelled_by_delete, cancelled_permission_revoked), không chứa nội dung/secret; NULL khi chưa lỗi.';
COMMENT ON COLUMN outbound_deliveries.version IS 'Phiên bản dòng; tăng mỗi lần đổi trạng thái; reconcile của owner kiểm expected version.';
COMMENT ON COLUMN outbound_deliveries.creator_id IS 'Account gửi tin; không FK.';
COMMENT ON COLUMN outbound_deliveries.modifier_id IS 'Account reconcile gần nhất; worker không ghi.';
COMMENT ON COLUMN outbound_deliveries.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN outbound_deliveries.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN outbound_deliveries.deleted_at IS 'Không dùng; dòng hết hạn bị retention xoá cứng. Luôn NULL.';
COMMENT ON COLUMN outbound_deliveries.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE provider_message_receipts (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, message_id bigint NOT NULL, provider_connection_id bigint NOT NULL, receipt_kind text NOT NULL CHECK(receipt_kind IN ('SENT','DELIVERED','READ','FAILED')), receipt_external_event_key text NOT NULL CHECK(length(receipt_external_event_key) BETWEEN 1 AND 512), receipt_provider_at timestamptz, UNIQUE(tenant_id,provider_connection_id,receipt_external_event_key), FOREIGN KEY(tenant_id,message_id) REFERENCES messages(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_message_receipts IS 'Receipt provider báo cho tin đã gửi (đã gửi/đã tới/đã đọc/lỗi), khử trùng theo khoá sự kiện provider. Không đổi trạng thái đọc của CRM; chỉ nâng (không hạ) delivery_state.';
CREATE TRIGGER provider_message_receipts_updated_at BEFORE UPDATE ON provider_message_receipts FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_message_receipts.id IS 'ID nội bộ.';
COMMENT ON COLUMN provider_message_receipts.tenant_id IS 'Tenant của tin.';
COMMENT ON COLUMN provider_message_receipts.message_id IS 'Tin được báo.';
COMMENT ON COLUMN provider_message_receipts.provider_connection_id IS 'Connection nhận receipt.';
COMMENT ON COLUMN provider_message_receipts.receipt_kind IS 'SENT, DELIVERED, READ hoặc FAILED theo provider báo.';
COMMENT ON COLUMN provider_message_receipts.receipt_external_event_key IS 'Khoá sự kiện receipt của provider; cùng connection là duy nhất (phát lại không ghi hai lần); 1..512 ký tự.';
COMMENT ON COLUMN provider_message_receipts.receipt_provider_at IS 'Thời điểm provider gắn cho receipt; NULL khi provider không gửi.';
COMMENT ON COLUMN provider_message_receipts.version IS 'Phiên bản dòng; receipt bất biến nên giữ 1.';
COMMENT ON COLUMN provider_message_receipts.creator_id IS 'Không dùng, luôn NULL (provider ghi).';
COMMENT ON COLUMN provider_message_receipts.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN provider_message_receipts.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_message_receipts.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_message_receipts.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN provider_message_receipts.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_hidden_messages (tenant_id text NOT NULL, conversation_id bigint NOT NULL, message_seq bigint NOT NULL, PRIMARY KEY(tenant_id,conversation_id,message_seq), FOREIGN KEY(tenant_id,conversation_id,message_seq) REFERENCES messages(tenant_id,conversation_id,message_seq), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_hidden_messages IS 'Ẩn từng tin phía CRM (mọi người xem room, không gửi provider). Tin ẩn vẫn trả ở timeline với nội dung rỗng, hidden = true.';
CREATE TRIGGER conversation_hidden_messages_updated_at BEFORE UPDATE ON conversation_hidden_messages FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_hidden_messages.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_hidden_messages.conversation_id IS 'Room của tin.';
COMMENT ON COLUMN conversation_hidden_messages.message_seq IS 'Seq của tin bị ẩn (FK ghép tới messages).';
COMMENT ON COLUMN conversation_hidden_messages.version IS 'Phiên bản dòng; chỉ chèn nên giữ 1.';
COMMENT ON COLUMN conversation_hidden_messages.creator_id IS 'Account ẩn tin; không FK.';
COMMENT ON COLUMN conversation_hidden_messages.modifier_id IS 'Bằng creator_id (dòng không bị sửa).';
COMMENT ON COLUMN conversation_hidden_messages.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_hidden_messages.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_hidden_messages.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_hidden_messages.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_hidden_ranges (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, hidden_seq_range int8range NOT NULL CHECK(NOT isempty(hidden_seq_range) AND NOT lower_inf(hidden_seq_range) AND NOT upper_inf(hidden_seq_range) AND lower(hidden_seq_range)>0), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_hidden_ranges IS 'Ẩn một khoảng seq phía CRM (mọi tin trong khoảng, kể cả tin đến sau mà rơi vào khoảng). Các khoảng được chồng nhau, không có exclusion constraint.';
CREATE TRIGGER conversation_hidden_ranges_updated_at BEFORE UPDATE ON conversation_hidden_ranges FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_hidden_ranges.id IS 'ID nội bộ.';
COMMENT ON COLUMN conversation_hidden_ranges.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN conversation_hidden_ranges.conversation_id IS 'Room của khoảng ẩn.';
COMMENT ON COLUMN conversation_hidden_ranges.hidden_seq_range IS 'Khoảng seq bị ẩn dạng int8range [đầu, cuối); không rỗng, hữu hạn hai đầu, đầu > 0.';
COMMENT ON COLUMN conversation_hidden_ranges.version IS 'Phiên bản dòng; chỉ chèn nên giữ 1.';
COMMENT ON COLUMN conversation_hidden_ranges.creator_id IS 'Account ẩn khoảng; không FK.';
COMMENT ON COLUMN conversation_hidden_ranges.modifier_id IS 'Bằng creator_id (dòng không bị sửa).';
COMMENT ON COLUMN conversation_hidden_ranges.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_hidden_ranges.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_hidden_ranges.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_hidden_ranges.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE tags (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL CHECK(length(tenant_id) BETWEEN 1 AND 128), tag_name text NOT NULL CHECK(length(tag_name) BETWEEN 1 AND 80), tag_color text NOT NULL DEFAULT '#888888', UNIQUE(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE tags IS 'Tag của portal dùng chung trong tenant (khác nhãn của provider). Tên duy nhất chỉ giữa tag còn sống; xoá là xoá mềm có kiểm version.';
CREATE TRIGGER tags_updated_at BEFORE UPDATE ON tags FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN tags.id IS 'ID nội bộ của tag.';
COMMENT ON COLUMN tags.tenant_id IS 'Tenant sở hữu. Bảng gốc không có FK về portal_accounts nên tự giữ CHECK độ dài 1..128.';
COMMENT ON COLUMN tags.tag_name IS 'Tên tag 1..80 ký tự; duy nhất trong tenant giữa tag chưa xoá (idx_tags_active_name).';
COMMENT ON COLUMN tags.tag_color IS 'Màu hiển thị dạng chuỗi (mặc định #888888); DB không kiểm định dạng.';
COMMENT ON COLUMN tags.version IS 'Phiên bản cho optimistic concurrency: đổi tên/xoá phải gửi đúng version.';
COMMENT ON COLUMN tags.creator_id IS 'Account tạo tag; không FK.';
COMMENT ON COLUMN tags.modifier_id IS 'Account sửa/xoá gần nhất.';
COMMENT ON COLUMN tags.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN tags.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN tags.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng. Tag đã xoá không giữ chỗ tên.';
COMMENT ON COLUMN tags.deleter_id IS 'Account xoá tag; NULL khi chưa xoá.';
CREATE TABLE conversation_tags (tenant_id text NOT NULL, conversation_id bigint NOT NULL, tag_id bigint NOT NULL, PRIMARY KEY(tenant_id,conversation_id,tag_id), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), FOREIGN KEY(tenant_id,tag_id) REFERENCES tags(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_tags IS 'Gắn tag vào room; bỏ gắn là xoá cứng dòng.';
CREATE TRIGGER conversation_tags_updated_at BEFORE UPDATE ON conversation_tags FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN conversation_tags.tenant_id IS 'Tenant của room và tag.';
COMMENT ON COLUMN conversation_tags.conversation_id IS 'Room được gắn tag.';
COMMENT ON COLUMN conversation_tags.tag_id IS 'Tag được gắn.';
COMMENT ON COLUMN conversation_tags.version IS 'Phiên bản dòng; chỉ chèn/xoá nên giữ 1.';
COMMENT ON COLUMN conversation_tags.creator_id IS 'Account gắn tag; không FK.';
COMMENT ON COLUMN conversation_tags.modifier_id IS 'Bằng creator_id (dòng không bị sửa).';
COMMENT ON COLUMN conversation_tags.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_tags.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_tags.deleted_at IS 'Dự phòng xoá mềm: chưa có đường mã nào ghi (luôn NULL), nhưng mọi truy vấn đọc đã lọc deleted_at IS NULL.';
COMMENT ON COLUMN conversation_tags.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE portal_devices (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, portal_account_id bigint NOT NULL, device_key text NOT NULL CHECK(octet_length(device_key) BETWEEN 1 AND 64), device_last_ack_at timestamptz NOT NULL DEFAULT now(), UNIQUE(tenant_id,id), UNIQUE(tenant_id,portal_account_id,device_key), FOREIGN KEY(tenant_id,portal_account_id) REFERENCES portal_accounts(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE portal_devices IS 'Thiết bị (trình duyệt/app) của một membership, khoá do client sinh. Xoá cứng: quá 30 ngày không ACK, hoặc vượt 8 thiết bị mỗi account (bỏ thiết bị ACK cũ nhất).';
CREATE TRIGGER portal_devices_updated_at BEFORE UPDATE ON portal_devices FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN portal_devices.id IS 'ID nội bộ; conversation_device_state trỏ tới (ON DELETE CASCADE).';
COMMENT ON COLUMN portal_devices.tenant_id IS 'Tenant của membership.';
COMMENT ON COLUMN portal_devices.portal_account_id IS 'Membership sở hữu thiết bị.';
COMMENT ON COLUMN portal_devices.device_key IS 'Khoá thiết bị do client sinh, 1..64 byte; duy nhất trong account.';
COMMENT ON COLUMN portal_devices.device_last_ack_at IS 'Lần ACK gần nhất; prune xoá thiết bị quá 30 ngày không ACK.';
COMMENT ON COLUMN portal_devices.version IS 'Phiên bản dòng; ACK không tăng.';
COMMENT ON COLUMN portal_devices.creator_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN portal_devices.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN portal_devices.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN portal_devices.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN portal_devices.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN portal_devices.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE conversation_device_state (tenant_id text NOT NULL, conversation_id bigint NOT NULL, portal_device_id bigint NOT NULL, device_delivered_seq bigint NOT NULL DEFAULT 0 CHECK(device_delivered_seq>=0), PRIMARY KEY(tenant_id,conversation_id,portal_device_id), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), FOREIGN KEY(tenant_id,portal_device_id) REFERENCES portal_devices(tenant_id,id) ON DELETE CASCADE, version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE conversation_device_state IS 'Con trỏ đã giao tới từng thiết bị theo room (ACK). Hiện chỉ được ghi, chưa có đường đọc; dòng tự xoá theo thiết bị (FK ON DELETE CASCADE).';
CREATE TRIGGER conversation_device_state_updated_at BEFORE UPDATE ON conversation_device_state FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
-- FK (tenant_id,portal_device_id) → portal_devices ON DELETE CASCADE: prune thiết bị (cronjob) xoá portal_devices kéo theo dòng
-- ở đây; khoá chính bắt đầu bằng room nên không phục vụ được, thiếu index này mỗi thiết bị bị xoá là một lượt quét cả bảng.
CREATE INDEX idx_conversation_device_state_device ON conversation_device_state(tenant_id,portal_device_id);
COMMENT ON COLUMN conversation_device_state.tenant_id IS 'Tenant của room và thiết bị.';
COMMENT ON COLUMN conversation_device_state.conversation_id IS 'Room.';
COMMENT ON COLUMN conversation_device_state.portal_device_id IS 'Thiết bị (xoá thiết bị kéo theo dòng; idx_conversation_device_state_device phục vụ cascade).';
COMMENT ON COLUMN conversation_device_state.device_delivered_seq IS 'Seq lớn nhất thiết bị đã ACK trong room; chỉ tăng (upsert GREATEST).';
COMMENT ON COLUMN conversation_device_state.version IS 'Phiên bản dòng; ACK không tăng.';
COMMENT ON COLUMN conversation_device_state.creator_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN conversation_device_state.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN conversation_device_state.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN conversation_device_state.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_device_state.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN conversation_device_state.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE TABLE timeline_state (scope_key boolean PRIMARY KEY DEFAULT true CHECK(scope_key), timeline_epoch bigint NOT NULL CHECK(timeline_epoch>0), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE timeline_state IS 'Dòng đơn toàn cục giữ timeline_epoch; đổi epoch (CLI epoch-bump) buộc mọi client đồng bộ lại timeline từ đầu.';
CREATE TRIGGER timeline_state_updated_at BEFORE UPDATE ON timeline_state FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN timeline_state.scope_key IS 'Khoá cố định true; CHECK(scope_key) cùng PRIMARY KEY giữ bảng đúng một dòng.';
COMMENT ON COLUMN timeline_state.timeline_epoch IS 'Epoch hiện hành (> 0); ghi vào mỗi event; tăng tới ít nhất số micro giây hiện tại khi bump.';
COMMENT ON COLUMN timeline_state.version IS 'Phiên bản dòng; tăng mỗi lần bump epoch.';
COMMENT ON COLUMN timeline_state.creator_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN timeline_state.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN timeline_state.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN timeline_state.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN timeline_state.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN timeline_state.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';
CREATE UNIQUE INDEX idx_participants_contact ON conversation_participants(tenant_id,conversation_id,provider_contact_id) WHERE participant_kind='CONTACT';
CREATE UNIQUE INDEX idx_participants_connection ON conversation_participants(tenant_id,conversation_id,provider_connection_id) WHERE participant_kind='CONNECTION';
CREATE INDEX idx_connections_owner ON provider_connections(tenant_id,owner_portal_account_id,id) WHERE deleted_at IS NULL;
CREATE INDEX idx_shares_recipient ON provider_connection_shares(tenant_id,portal_account_id,provider_connection_id) WHERE share_revoked_at IS NULL AND deleted_at IS NULL;
CREATE INDEX idx_events_pending ON conversation_events(event_id) WHERE event_published_at IS NULL;
CREATE INDEX idx_inbox_page ON conversation_inbox(tenant_id,provider_connection_id,inbox_pinned,inbox_activity_at,conversation_id);
COMMENT ON INDEX idx_inbox_page IS 'Trang list theo từng connection: dò ngược (inbox_pinned, inbox_activity_at, conversation_id) sau tiền tố (tenant_id, provider_connection_id), dừng sau limit+1 dòng mỗi connection.';
CREATE INDEX idx_inbox_unread ON conversation_inbox(tenant_id,provider_connection_id,inbox_pinned,inbox_activity_at,conversation_id) WHERE inbox_unread;
COMMENT ON INDEX idx_inbox_unread IS 'Như idx_inbox_page nhưng chỉ room còn tin khách chưa đọc: lọc chưa đọc không phải thử từng room.';
CREATE INDEX idx_deliveries_pending ON outbound_deliveries(delivery_next_attempt_at,id) WHERE delivery_state IN ('PENDING','RETRY','UNCERTAIN','PROCESSING');
CREATE INDEX idx_deliveries_active_connection ON outbound_deliveries(tenant_id,provider_connection_id,id) WHERE delivery_state IN ('PENDING','RETRY','PROCESSING');
CREATE INDEX idx_hidden_ranges_room ON conversation_hidden_ranges(tenant_id,conversation_id);
CREATE INDEX idx_tags_reverse ON conversation_tags(tenant_id,tag_id,conversation_id);
-- Tên tag duy nhất trong tenant CHỈ giữa tag còn sống: tag đã xoá mềm không giữ chỗ tên.
CREATE UNIQUE INDEX idx_tags_active_name ON tags(tenant_id,tag_name) WHERE deleted_at IS NULL;
INSERT INTO timeline_state(scope_key,timeline_epoch) VALUES(true,1);
-- Command side effects (edit/delete/mark-read) không chung logical send job.
CREATE TABLE provider_commands (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL,
 provider_connection_id bigint NOT NULL,
 conversation_id bigint NOT NULL,
 message_id bigint,
 command_type text NOT NULL CHECK(command_type IN ('edit','delete','mark-read','react')),
 command_key text NOT NULL CHECK(length(command_key) BETWEEN 1 AND 512),
 command_content text NOT NULL DEFAULT '' CHECK(octet_length(command_content)<=16384),
 command_read_seq bigint NOT NULL DEFAULT 0 CHECK(command_read_seq>=0),
 command_state text NOT NULL DEFAULT 'PENDING' CHECK(command_state IN ('PENDING','PROCESSING','SENT','RETRY','UNCERTAIN','FAILED')),
 command_attempts integer NOT NULL DEFAULT 0,
 command_next_attempt_at timestamptz NOT NULL DEFAULT now(),
 command_claim_token text,
 command_claim_until timestamptz,
 command_error_code text,
 version bigint NOT NULL DEFAULT 1,creator_id bigint,modifier_id bigint,created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),deleted_at timestamptz,deleter_id bigint,
 UNIQUE(tenant_id,provider_connection_id,command_key),
 FOREIGN KEY(tenant_id,provider_connection_id,conversation_id) REFERENCES conversations(tenant_id,provider_connection_id,id),
 FOREIGN KEY(tenant_id,message_id) REFERENCES messages(tenant_id,id)
);
CREATE INDEX idx_provider_commands_pending ON provider_commands(command_next_attempt_at,id) WHERE command_state IN ('PENDING','RETRY','UNCERTAIN','PROCESSING');
CREATE TRIGGER provider_commands_updated_at BEFORE UPDATE ON provider_commands FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE provider_commands IS 'Durable command ngoài transaction: fake edit/delete/mark-read; real provider chưa triển khai.';
COMMENT ON COLUMN provider_commands.id IS 'ID lệnh; claim theo id tăng dần.';
COMMENT ON COLUMN provider_commands.tenant_id IS 'Tenant của room.';
COMMENT ON COLUMN provider_commands.provider_connection_id IS 'Connection thực hiện lệnh.';
COMMENT ON COLUMN provider_commands.conversation_id IS 'Room của lệnh (FK ghép buộc thuộc connection); thứ tự lệnh giữ theo room.';
COMMENT ON COLUMN provider_commands.message_id IS 'Tin đích của edit/delete/react; NULL với mark-read.';
COMMENT ON COLUMN provider_commands.command_type IS 'Loại lệnh: edit (sửa), delete (thu hồi), mark-read (đánh dấu đã đọc ở provider, chỉ owner yêu cầu rõ), react (thả/gỡ cảm xúc).';
COMMENT ON COLUMN provider_commands.command_key IS 'Khoá idempotency trong connection: "<message_id>:<edit|delete>:<version mới>", "<message_id>:react:<khoá sự kiện>" hoặc "read:<room>:<seq>"; 1..512 ký tự.';
COMMENT ON COLUMN provider_commands.command_state IS 'PENDING chờ; PROCESSING đang giữ lease; SENT provider nhận; RETRY lỗi tạm, hẹn lại; UNCERTAIN không rõ đã thực hiện chưa; FAILED dừng (lỗi vĩnh viễn, hết lượt hoặc huỷ).';
COMMENT ON COLUMN provider_commands.command_attempts IS 'Số lần claim tự động (dừng ở 5); reconcile của owner đặt lại 0.';
COMMENT ON COLUMN provider_commands.command_next_attempt_at IS 'Sớm nhất được claim lại (backoff).';
COMMENT ON COLUMN provider_commands.command_claim_token IS 'Fencing token của lần claim hiện hành; NULL khi chưa claim hoặc đã ghi kết cục.';
COMMENT ON COLUMN provider_commands.command_claim_until IS 'Hạn lease; NULL ngoài PROCESSING.';
COMMENT ON COLUMN provider_commands.command_error_code IS 'Mã lỗi gần nhất, không chứa nội dung/secret; NULL khi chưa lỗi.';
COMMENT ON COLUMN provider_commands.version IS 'Phiên bản dòng; tăng mỗi lần đổi trạng thái; reconcile của owner kiểm expected version.';
COMMENT ON COLUMN provider_commands.creator_id IS 'Account yêu cầu lệnh (FK ghép cùng tenant).';
COMMENT ON COLUMN provider_commands.modifier_id IS 'Account reconcile gần nhất (FK ghép); worker không ghi.';
COMMENT ON COLUMN provider_commands.created_at IS 'Instant tạo dòng.';
COMMENT ON COLUMN provider_commands.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_commands.deleted_at IS 'Dự phòng huỷ mềm: claim bỏ qua dòng có giá trị; chưa đường mã nào ghi (luôn NULL). Dòng kết thúc quá hạn bị retention xoá cứng.';
COMMENT ON COLUMN provider_commands.deleter_id IS 'Dự phòng huỷ mềm: luôn NULL.';

COMMENT ON COLUMN provider_commands.command_content IS 'Payload edit bất biến tại thời điểm enqueue; react mang mã cảm xúc (rỗng = gỡ); delete và mark-read không chứa content.';
COMMENT ON COLUMN provider_commands.command_read_seq IS 'Watermark provider mark-read được yêu cầu rõ, khác shared read tự động.';
ALTER TABLE provider_commands ADD CHECK(command_attempts>=0), ADD CHECK(version>0);
ALTER TABLE provider_commands ADD FOREIGN KEY(tenant_id,creator_id) REFERENCES portal_accounts(tenant_id,id);
ALTER TABLE provider_commands ADD FOREIGN KEY(tenant_id,modifier_id) REFERENCES portal_accounts(tenant_id,id);
ALTER TABLE provider_commands ADD FOREIGN KEY(tenant_id,deleter_id) REFERENCES portal_accounts(tenant_id,id);
CREATE INDEX idx_provider_commands_message ON provider_commands(tenant_id,message_id) WHERE message_id IS NOT NULL;
CREATE INDEX idx_provider_commands_room ON provider_commands(tenant_id,provider_connection_id,conversation_id);

COMMENT ON COLUMN outbound_deliveries.delivery_request_key IS 'Idempotency key bất biến của logical provider send, giữ nguyên qua retry/reconcile.';
COMMENT ON COLUMN outbound_deliveries.delivery_payload IS 'Snapshot nội dung/loại lúc enqueue; retry/reconcile gửi đúng bản này (không đọc bản đã sửa). Mất cùng dòng khi retention xoá delivery của tin đã thu hồi.';
CREATE TABLE provider_connection_pacing (tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, pacing_next_send_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(tenant_id,provider_connection_id), FOREIGN KEY(tenant_id,provider_connection_id) REFERENCES provider_connections(tenant_id,id), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE provider_connection_pacing IS 'provider_connection_pacing: trạng thái nóng nhịp gửi theo connection (A10), tách khỏi provider_connections vì bảng đó bị khoá FOR SHARE suốt transaction gửi/nhận; row tạo lười lúc claim delivery đầu tiên.';
CREATE TRIGGER provider_connection_pacing_updated_at BEFORE UPDATE ON provider_connection_pacing FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON COLUMN provider_connection_pacing.tenant_id IS 'tenant_id: tenant của connection, cùng khoá composite FK tới provider_connections.';
COMMENT ON COLUMN provider_connection_pacing.provider_connection_id IS 'provider_connection_id: connection được điều nhịp; mỗi connection tối đa một row.';
COMMENT ON COLUMN provider_connection_pacing.pacing_next_send_at IS 'pacing_next_send_at: thời điểm sớm nhất được claim delivery tiếp theo của connection; claim đặt now()+khoảng tối thiểu dưới khoá row nên nhiều worker không vượt nhịp.';
COMMENT ON COLUMN provider_connection_pacing.version IS 'Phiên bản dòng; tăng mỗi lần claim đặt nhịp mới.';
COMMENT ON COLUMN provider_connection_pacing.creator_id IS 'Không dùng, luôn NULL (worker tạo lười).';
COMMENT ON COLUMN provider_connection_pacing.modifier_id IS 'Không dùng, luôn NULL.';
COMMENT ON COLUMN provider_connection_pacing.created_at IS 'Instant claim delivery đầu tiên của connection (tạo lười).';
COMMENT ON COLUMN provider_connection_pacing.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN provider_connection_pacing.deleted_at IS 'Dự phòng xoá mềm: không đường mã nào ghi, luôn NULL.';
COMMENT ON COLUMN provider_connection_pacing.deleter_id IS 'Dự phòng xoá mềm: luôn NULL (đi cùng deleted_at).';

CREATE UNIQUE INDEX idx_deliveries_request_key ON outbound_deliveries(tenant_id,provider_connection_id,delivery_request_key);

-- Journal lưu normalized event trước khi core xử lý; không lưu provider credentials.
CREATE TABLE provider_incoming_events (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL,
 provider_connection_id bigint NOT NULL,
 conversation_id bigint NOT NULL,
 incoming_event_key text NOT NULL CHECK(length(incoming_event_key) BETWEEN 1 AND 128),
 incoming_fingerprint text NOT NULL,
 incoming_payload jsonb NOT NULL CHECK(jsonb_typeof(incoming_payload)='object' AND octet_length(incoming_payload::text)<=65536),
 incoming_state text NOT NULL DEFAULT 'PENDING' CHECK(incoming_state IN ('PENDING','PROCESSING','PROCESSED','RETRY','FAILED')),
 incoming_attempts integer NOT NULL DEFAULT 0 CHECK(incoming_attempts>=0),
 incoming_next_attempt_at timestamptz NOT NULL DEFAULT now(),
 incoming_claim_token text,
 incoming_claim_until timestamptz,
 incoming_error_code text,
 incoming_message_id bigint,
 incoming_event_kind text NOT NULL DEFAULT 'MESSAGE' CHECK(incoming_event_kind IN ('MESSAGE','EDIT','DELETE','REACTION')),
 incoming_target_key text CHECK(incoming_target_key IS NULL OR length(incoming_target_key) BETWEEN 1 AND 255),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint,modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(),updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz,deleter_id bigint,
 CHECK((incoming_event_kind='MESSAGE')=(incoming_target_key IS NULL)),
 UNIQUE(tenant_id,provider_connection_id,conversation_id,incoming_event_key),
 FOREIGN KEY(tenant_id,provider_connection_id,conversation_id) REFERENCES conversations(tenant_id,provider_connection_id,id),
 FOREIGN KEY(tenant_id,incoming_message_id) REFERENCES messages(tenant_id,id),
 FOREIGN KEY(tenant_id,creator_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,modifier_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,deleter_id) REFERENCES portal_accounts(tenant_id,id)
);
-- Bốn index của ClaimIncoming, cổng TestJournalClaimPlanIgnoresHistoryAndStaleStatistics giữ alias nào dò index nào:
-- idx_incoming_connection_order chỉ cho quét nhảy connection; ba index theo loại cho các dò trong một connection —
-- message_order (MESSAGE còn chờ đầu tiên + phép thử FIFO "MESSAGE cũ hơn"), mutation_order (EDIT/DELETE còn chờ đầu tiên +
-- phép thử FIFO EDIT/DELETE), reaction_order (cửa sổ REACTION). Không có chúng, các dò này lọc kind/deleted_at trên heap nên
-- tốn O(k) khi đầu connection là chuỗi k dòng loại khác chưa sẵn sàng. Mỗi dòng nằm trong đúng một index theo loại, nên ghi
-- thêm một mục index mỗi dòng. Vị từ ghi trạng thái NOT IN ('PROCESSED','FAILED') có chủ ý (xem claimIncomingSQL) để dò theo
-- loại không suy ra được vị từ của connection_order. Đừng thêm index một phần khác mà các dò còn lại suy ra được: khi thống
-- kê cũ (hàng chờ dồn lên sau lần ANALYZE cuối) planner coi index một phần như rỗng và có thể quét trọn nó cho MỖI lần dò (đã
-- đo 09/10/2026). connection_order không lọc deleted_at: nếu sau này có đường xoá mềm dòng chưa terminal, quét nhảy sẽ phải
-- bước qua chúng. DB đã init trước 10/10/2026 còn idx_incoming_pending cũ và thiếu index mới: chạy scripts/app.sh reset (DROP
-- TABLE cả journal nên index cũ mất theo); upgrade.sql chỉ nâng từ v1 (c20fd49), DB cũ hơn v1 thì cổng so catalog từ chối.
CREATE INDEX idx_incoming_connection_order ON provider_incoming_events(tenant_id,provider_connection_id,id) WHERE incoming_state IN ('PENDING','RETRY','PROCESSING');
CREATE INDEX idx_incoming_message_order ON provider_incoming_events(tenant_id,provider_connection_id,id) WHERE incoming_state NOT IN ('PROCESSED','FAILED') AND incoming_event_kind='MESSAGE' AND deleted_at IS NULL;
CREATE INDEX idx_incoming_mutation_order ON provider_incoming_events(tenant_id,provider_connection_id,id) WHERE incoming_state NOT IN ('PROCESSED','FAILED') AND incoming_event_kind IN ('EDIT','DELETE') AND deleted_at IS NULL;
CREATE INDEX idx_incoming_reaction_order ON provider_incoming_events(tenant_id,provider_connection_id,id) WHERE incoming_state NOT IN ('PROCESSED','FAILED') AND incoming_event_kind='REACTION' AND deleted_at IS NULL;
CREATE INDEX idx_incoming_message ON provider_incoming_events(tenant_id,incoming_message_id) WHERE incoming_message_id IS NOT NULL;
-- Requeue sự kiện sửa/thu hồi khi tin gốc tới chạy trong transaction ghi tin (đường nóng): tra theo khoá đích, không quét cả room.
CREATE INDEX idx_incoming_target ON provider_incoming_events(tenant_id,provider_connection_id,conversation_id,incoming_target_key) WHERE incoming_target_key IS NOT NULL;
CREATE TRIGGER provider_incoming_events_updated_at BEFORE UPDATE ON provider_incoming_events FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE provider_incoming_events IS 'Normalized ingress journal: commit trước core apply; lease/replay/dedupe khi worker restart.';
COMMENT ON COLUMN provider_incoming_events.id IS 'ID nội bộ journal identity.';
COMMENT ON COLUMN provider_incoming_events.tenant_id IS 'Tenant từ connection authoritative, không body client.';
COMMENT ON COLUMN provider_incoming_events.provider_connection_id IS 'Connection nguồn; FK composite chống room khác connection.';
COMMENT ON COLUMN provider_incoming_events.conversation_id IS 'Room đã normalize; phải thuộc connection nguồn.';
COMMENT ON COLUMN provider_incoming_events.incoming_event_key IS 'Provider event identity scoped tenant/connection/room; giữ qua replay.';
COMMENT ON COLUMN provider_incoming_events.incoming_fingerprint IS 'Hash semantic payload; khác content cùng key bị conflict.';
COMMENT ON COLUMN provider_incoming_events.incoming_payload IS 'Normalized MessageInput snapshot, không raw secrets/provider credentials.';
COMMENT ON COLUMN provider_incoming_events.incoming_state IS 'PENDING nhận durable; PROCESSING leased; PROCESSED core committed; RETRY lỗi tạm; FAILED cần sửa/replay.';
COMMENT ON COLUMN provider_incoming_events.incoming_attempts IS 'Số lần claim; service quyết định retry budget.';
COMMENT ON COLUMN provider_incoming_events.incoming_next_attempt_at IS 'Mốc retry của service policy.';
COMMENT ON COLUMN provider_incoming_events.incoming_claim_token IS 'Fencing token mỗi claim; NULL ngoài PROCESSING.';
COMMENT ON COLUMN provider_incoming_events.incoming_claim_until IS 'Lease deadline; NULL ngoài PROCESSING.';
COMMENT ON COLUMN provider_incoming_events.incoming_error_code IS 'Error category; không chứa message content/secret.';
COMMENT ON COLUMN provider_incoming_events.incoming_message_id IS 'Canonical message sau apply, NULL khi chưa thành công.';
COMMENT ON COLUMN provider_incoming_events.incoming_event_kind IS 'MESSAGE tin mới; EDIT/DELETE là provider báo sửa/thu hồi tin đã có; REACTION là thả/gỡ cảm xúc lên tin đã có. Mặc định MESSAGE.';
COMMENT ON COLUMN provider_incoming_events.incoming_target_key IS 'Khoá provider của tin bị sửa/thu hồi/thả cảm xúc (ingestion key INBOUND hoặc ECHO); NULL cho MESSAGE, bắt buộc cho EDIT/DELETE/REACTION.';
COMMENT ON COLUMN provider_incoming_events.version IS 'Optimistic version của work state/replay.';
COMMENT ON COLUMN provider_incoming_events.creator_id IS 'Portal/source owner cùng tenant; NULL khi system.';
COMMENT ON COLUMN provider_incoming_events.modifier_id IS 'Actor sửa/replay cùng tenant; NULL khi worker.';
COMMENT ON COLUMN provider_incoming_events.created_at IS 'Instant accept journal.';
COMMENT ON COLUMN provider_incoming_events.updated_at IS 'Trigger cập nhật khi work thay đổi.';
COMMENT ON COLUMN provider_incoming_events.deleted_at IS 'Không dùng cho vòng đời (luôn NULL); index thứ tự claim lọc deleted_at IS NULL. Dòng PROCESSED/FAILED quá hạn bị cronjob retention xoá cứng.';
COMMENT ON COLUMN provider_incoming_events.deleter_id IS 'Không dùng, luôn NULL (xem deleted_at).';
CREATE TABLE storage_objects (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, uploader_portal_account_id bigint NOT NULL, object_upload_key text NOT NULL CHECK(length(object_upload_key) BETWEEN 1 AND 512), object_key text CHECK(object_key IS NULL OR length(object_key) BETWEEN 1 AND 512), object_upload_expires_at timestamptz NOT NULL, object_upload_swept boolean NOT NULL DEFAULT false, object_kind text NOT NULL CHECK(object_kind IN ('image','video','file')), object_file_name text NOT NULL CHECK(length(object_file_name) BETWEEN 1 AND 255), object_mime_type text NOT NULL CHECK(length(object_mime_type) BETWEEN 1 AND 255), object_declared_size bigint NOT NULL CHECK(object_declared_size>0), object_size bigint CHECK(object_size IS NULL OR object_size>0), object_state text NOT NULL DEFAULT 'PENDING' CHECK(object_state IN ('PENDING','VERIFYING','AVAILABLE','ATTACHED','DELETING','DELETED')), object_expires_at timestamptz, attached_message_id bigint, UNIQUE(tenant_id,id), UNIQUE(tenant_id,object_upload_key), UNIQUE(tenant_id,object_key), FOREIGN KEY(tenant_id,conversation_id) REFERENCES conversations(tenant_id,id), FOREIGN KEY(tenant_id,uploader_portal_account_id) REFERENCES portal_accounts(tenant_id,id), FOREIGN KEY(tenant_id,attached_message_id) REFERENCES messages(tenant_id,id), CHECK(object_state<>'ATTACHED' OR attached_message_id IS NOT NULL), CHECK(object_state NOT IN ('PENDING','VERIFYING','AVAILABLE') OR (attached_message_id IS NULL AND object_expires_at IS NOT NULL)), CHECK(object_state NOT IN ('AVAILABLE','ATTACHED') OR (object_size IS NOT NULL AND object_key IS NOT NULL)), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE storage_objects IS 'storage_objects: metadata + vòng đời object trong kho S3-compatible (R2/MinIO) cho media gửi đi (C06b); byte không nằm ở PostgreSQL, không lưu URL ký. Object thuộc một room và một người upload; gắn vào tin trong cùng transaction gửi.';
CREATE TRIGGER storage_objects_updated_at BEFORE UPDATE ON storage_objects FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE INDEX idx_storage_objects_cleanup ON storage_objects(object_expires_at,id) WHERE object_state IN ('PENDING','VERIFYING','AVAILABLE','DELETING');
CREATE INDEX idx_storage_objects_upload_sweep ON storage_objects(object_upload_expires_at,id) WHERE NOT object_upload_swept;
CREATE INDEX idx_storage_objects_message ON storage_objects(tenant_id,attached_message_id) WHERE attached_message_id IS NOT NULL;
COMMENT ON COLUMN storage_objects.id IS 'id: định danh object (attachment_id ở API); không lộ khoá kho.';
COMMENT ON COLUMN storage_objects.tenant_id IS 'tenant_id: tenant sở hữu object; mọi FK composite theo tenant.';
COMMENT ON COLUMN storage_objects.conversation_id IS 'conversation_id: room được phép gắn object; tạo object cần quyền gửi ở room này, gắn vào room khác bị từ chối.';
COMMENT ON COLUMN storage_objects.uploader_portal_account_id IS 'uploader_portal_account_id: người xin URL upload; chỉ người này gắn được object vào tin.';
COMMENT ON COLUMN storage_objects.object_upload_key IS 'object_upload_key: khoá client PUT vào bằng URL ký (server sinh: tenant/room/ngẫu nhiên, không chứa tên file client). URL còn dùng được tới object_upload_expires_at nên byte ở đây KHÔNG được tin sau khi xác minh.';
COMMENT ON COLUMN storage_objects.object_key IS 'object_key: khoá đã xác minh — server sao chép từ object_upload_key với điều kiện ETag khớp bản vừa kiểm; không URL upload nào ký cho khoá này nên byte không bị ghi đè. NULL tới khi xác minh xong.';
COMMENT ON COLUMN storage_objects.object_upload_expires_at IS 'object_upload_expires_at: hạn URL upload; sau hạn (+biên lệch đồng hồ) worker xoá khoá upload ở MỌI trạng thái để PUT muộn không để byte mồ côi.';
COMMENT ON COLUMN storage_objects.object_upload_swept IS 'object_upload_swept: worker đã xoá khoá upload sau khi URL hết hạn.';
COMMENT ON COLUMN storage_objects.object_kind IS 'object_kind: image | video | file — phải trùng message_content_type của tin gắn vào.';
COMMENT ON COLUMN storage_objects.object_file_name IS 'object_file_name: tên file client khai (hiển thị/tải về), đã kiểm độ dài và ký tự điều khiển.';
COMMENT ON COLUMN storage_objects.object_mime_type IS 'object_mime_type: MIME client khai, nằm trong danh sách cho phép của loại; được ký vào URL upload (Content-Type) và kiểm lại bằng sniff lúc xác minh.';
COMMENT ON COLUMN storage_objects.object_declared_size IS 'object_declared_size: số byte client khai lúc xin upload; xác minh đòi kích thước thật trong kho khớp đúng.';
COMMENT ON COLUMN storage_objects.object_size IS 'object_size: số byte thật đọc từ kho lúc xác minh; NULL khi chưa xác minh (PENDING).';
COMMENT ON COLUMN storage_objects.object_state IS 'object_state: PENDING (đã cấp URL upload) → VERIFYING (một lần xác minh đang giữ lease, trước mọi I/O kho) → AVAILABLE (đã xác minh) → ATTACHED (đã gắn vào tin); DELETING (chờ worker xoá byte: hết hạn chưa gắn, lease xác minh hết, hoặc tin bị thu hồi) → DELETED.';
COMMENT ON COLUMN storage_objects.object_expires_at IS 'object_expires_at: hạn của object chưa gắn (PENDING/AVAILABLE) hoặc lease xác minh (VERIFYING); worker dọn object quá hạn. NULL khi đã gắn.';
COMMENT ON COLUMN storage_objects.attached_message_id IS 'attached_message_id: tin đã gắn object; dùng kiểm quyền và hiển thị khi tải về.';
COMMENT ON COLUMN storage_objects.version IS 'Phiên bản cho optimistic concurrency: mỗi chuyển trạng thái tăng 1; xác minh giữ version làm claim (chỉ người giữ đúng version được hoàn tất/huỷ).';
COMMENT ON COLUMN storage_objects.creator_id IS 'Người upload (bằng uploader_portal_account_id); không FK.';
COMMENT ON COLUMN storage_objects.modifier_id IS 'Account của chuyển trạng thái gần nhất; worker dọn kho không ghi.';
COMMENT ON COLUMN storage_objects.created_at IS 'Instant cấp URL upload.';
COMMENT ON COLUMN storage_objects.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN storage_objects.deleted_at IS 'Không dùng: vòng đời theo object_state (DELETED); luôn NULL.';
COMMENT ON COLUMN storage_objects.deleter_id IS 'Không dùng, luôn NULL.';
-- C07: cảm xúc HIỆN HÀNH của từng người thả trên một tin (một row mỗi (tin, participant)); gỡ = reaction_code NULL, giữ
-- row để mốc thứ tự (reaction_source_at, reaction_event_key) chặn sự kiện cũ đến muộn. Không là log lịch sử cảm xúc.
CREATE TABLE message_reactions (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL,
 conversation_id bigint NOT NULL,
 message_id bigint NOT NULL,
 reactor_participant_id bigint NOT NULL,
 reaction_code text CHECK(reaction_code IS NULL OR reaction_code ~ '^[a-z0-9_:+-]{1,32}$'),
 reaction_source_at timestamptz NOT NULL,
 reaction_event_key text NOT NULL CHECK(length(reaction_event_key) BETWEEN 1 AND 255),
 reacted_by_portal_account_id bigint,
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint, modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz, deleter_id bigint,
 UNIQUE(tenant_id,message_id,reactor_participant_id),
 FOREIGN KEY(tenant_id,message_id) REFERENCES messages(tenant_id,id),
 FOREIGN KEY(tenant_id,conversation_id,reactor_participant_id) REFERENCES conversation_participants(tenant_id,conversation_id,id),
 FOREIGN KEY(tenant_id,reacted_by_portal_account_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,creator_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,modifier_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,deleter_id) REFERENCES portal_accounts(tenant_id,id)
);
-- Timeline đếm cảm xúc đang bật theo trang tin (message_id = ANY(trang)); row đã gỡ không vào index.
CREATE INDEX idx_message_reactions_active ON message_reactions(tenant_id,message_id,reaction_code) WHERE reaction_code IS NOT NULL;
CREATE TRIGGER message_reactions_updated_at BEFORE UPDATE ON message_reactions FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
COMMENT ON TABLE message_reactions IS 'message_reactions: cảm xúc hiện hành của mỗi participant trên mỗi tin (C07). Ghi dưới khoá room; thứ tự theo (reaction_source_at, reaction_event_key) nên sự kiện trùng/đến muộn không đè sự kiện mới hơn. Tin thu hồi/ẩn thì không trả cảm xúc (cùng luật VisibleSQL), row không bị xoá.';
COMMENT ON COLUMN message_reactions.id IS 'id: định danh nội bộ row.';
COMMENT ON COLUMN message_reactions.tenant_id IS 'tenant_id: tenant của tin; mọi FK composite theo tenant.';
COMMENT ON COLUMN message_reactions.conversation_id IS 'conversation_id: room của tin, chép từ messages lúc ghi (INSERT…SELECT); FK cùng participant đảm bảo người thả thuộc đúng room.';
COMMENT ON COLUMN message_reactions.message_id IS 'message_id: tin được thả cảm xúc.';
COMMENT ON COLUMN message_reactions.reactor_participant_id IS 'reactor_participant_id: participant thả cảm xúc — contact với khách; participant CONNECTION khi nhân viên thả từ portal hoặc chủ tài khoản thả trên điện thoại (nhân viên thả THAY connection).';
COMMENT ON COLUMN message_reactions.reaction_code IS 'reaction_code: mã cảm xúc trung lập provider, 1–32 byte [a-z0-9_:+-] (vd heart, like); NULL = đã gỡ.';
COMMENT ON COLUMN message_reactions.reaction_source_at IS 'reaction_source_at: thời điểm nguồn của sự kiện đã áp cuối (provider gắn, hoặc giờ core nhận; portal = now()). Sự kiện chỉ áp khi (source_at, event_key) lớn hơn cặp đang lưu.';
COMMENT ON COLUMN message_reactions.reaction_event_key IS 'reaction_event_key: khoá sự kiện đã áp cuối (khoá journal provider hoặc portal:<account>:<ngẫu nhiên>); phân xử khi trùng source_at, trùng cả cặp là duplicate.';
COMMENT ON COLUMN message_reactions.reacted_by_portal_account_id IS 'reacted_by_portal_account_id: tài khoản portal đã bấm (attribution); NULL khi provider đổi mã. Provider báo lại đúng mã đang có (echo) chỉ tiến mốc, giữ người bấm.';
COMMENT ON COLUMN message_reactions.version IS 'version: tăng mỗi lần sự kiện mới hơn được áp.';
COMMENT ON COLUMN message_reactions.creator_id IS 'creator_id: actor tạo row (portal account hoặc owner connection với sự kiện provider).';
COMMENT ON COLUMN message_reactions.modifier_id IS 'modifier_id: actor của lần áp cuối.';
COMMENT ON COLUMN message_reactions.created_at IS 'created_at: lần đầu participant thả cảm xúc lên tin.';
COMMENT ON COLUMN message_reactions.updated_at IS 'updated_at: trigger cập nhật mỗi lần áp.';
COMMENT ON COLUMN message_reactions.deleted_at IS 'deleted_at: không dùng — gỡ cảm xúc là reaction_code NULL, row giữ làm mốc thứ tự; NULL.';
COMMENT ON COLUMN message_reactions.deleter_id IS 'deleter_id: không dùng, luôn NULL (xem deleted_at).';
CREATE TABLE portal_notifications (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, recipient_portal_account_id bigint NOT NULL, conversation_id bigint NOT NULL, notification_event_seq bigint NOT NULL CHECK(notification_event_seq>0), notification_type text NOT NULL CHECK(notification_type IN ('MESSAGE_RECEIVED')), notification_read_at timestamptz, UNIQUE(tenant_id,recipient_portal_account_id,conversation_id,notification_event_seq), FOREIGN KEY(tenant_id,recipient_portal_account_id) REFERENCES portal_accounts(tenant_id,id), FOREIGN KEY(tenant_id,conversation_id,notification_event_seq) REFERENCES messages(tenant_id,conversation_id,message_seq), version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint);
COMMENT ON TABLE portal_notifications IS 'portal_notifications: thông báo theo TỪNG người nhận (C11), sinh từ event canonical bởi consumer Kafka riêng. Không chép nội dung tin: list đọc tin qua cùng luật che (VisibleSQL) và kiểm lại quyền xem lúc đọc, nên thu hồi/ẩn/revoke có hiệu lực ngay. Khoá duy nhất (người nhận, room, event) làm phát lại Kafka vô hại.';
CREATE TRIGGER portal_notifications_updated_at BEFORE UPDATE ON portal_notifications FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE INDEX idx_portal_notifications_recipient ON portal_notifications(tenant_id,recipient_portal_account_id,id DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_portal_notifications_unread ON portal_notifications(tenant_id,recipient_portal_account_id,id) WHERE notification_read_at IS NULL AND deleted_at IS NULL;
COMMENT ON COLUMN portal_notifications.id IS 'id: định danh thông báo; cũng là khoá keyset của list (mới trước).';
COMMENT ON COLUMN portal_notifications.tenant_id IS 'tenant_id: tenant sở hữu; mọi FK composite theo tenant.';
COMMENT ON COLUMN portal_notifications.recipient_portal_account_id IS 'recipient_portal_account_id: người nhận — owner của connection hoặc người được share còn hiệu lực có quyền xem room tại lúc event được xử lý.';
COMMENT ON COLUMN portal_notifications.conversation_id IS 'conversation_id: room của tin gây ra thông báo. Không FK thẳng tới conversations: FK qua messages đã bảo đảm room tồn tại, còn FK tới conversations lấy KEY SHARE trên dòng room nóng và va với LockRoom (FOR UPDATE) của ingest tin kế tiếp.';
COMMENT ON COLUMN portal_notifications.notification_event_seq IS 'notification_event_seq: seq của event canonical (MESSAGE_CREATED) trong room; trùng message_seq của tin (FK tới messages theo tenant+room+seq).';
COMMENT ON COLUMN portal_notifications.notification_type IS 'notification_type: MESSAGE_RECEIVED — tin mới từ khách/thành viên (participant CONTACT); tin gửi đi và tin chủ tài khoản tự gửi trên điện thoại không sinh thông báo.';
COMMENT ON COLUMN portal_notifications.notification_read_at IS 'notification_read_at: lúc CHÍNH người nhận đánh dấu đã đọc; NULL = chưa đọc. Riêng từng người, khác shared read của room.';
COMMENT ON COLUMN portal_notifications.version IS 'Phiên bản dòng; tăng khi người nhận đánh dấu đã đọc.';
COMMENT ON COLUMN portal_notifications.creator_id IS 'Không dùng, luôn NULL (consumer thông báo tạo).';
COMMENT ON COLUMN portal_notifications.modifier_id IS 'Người nhận khi đánh dấu đã đọc.';
COMMENT ON COLUMN portal_notifications.created_at IS 'Instant consumer tạo thông báo; retention thông báo tính theo cột này.';
COMMENT ON COLUMN portal_notifications.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN portal_notifications.deleted_at IS 'deleted_at: không dùng — ngoại lệ có chủ đích: thông báo là dữ liệu dẫn xuất, quá hạn giữ (CHAT_NOTIFICATION_RETENTION) thì xoá CỨNG theo lô.';
COMMENT ON COLUMN portal_notifications.deleter_id IS 'Không dùng, luôn NULL (xem deleted_at).';
-- C14 tìm NỘI DUNG tin (khác search metadata của list): khớp chuỗi con trên nội dung đã gấp (thường hoá + bỏ dấu) trong một
-- CỬA SỔ tin có trần mỗi request — KHÔNG có index nội dung. Đã thử GIN trigram: không chứa tenant/room nên một từ có trigram
-- phổ biến đọc posting list của cả bảng (đo 1,5K buffer/213 ms trong khi cửa sổ cần ~100), planner còn tự chọn nó cho
-- câu cửa sổ và phá trần. KHÔNG viết DROP INDEX IF EXISTS idx_messages_content_search ở đây: snapshot này chỉ chạy trên
-- schema mới (init từ chối schema đã có) hoặc sau reset (DROP TABLE messages kéo index theo), nên lệnh đó luôn là no-op; DB
-- dev dựng từ bản nhánh cũ mà không reset phải DROP INDEX bằng tay. Extension đặt CỐ ĐỊNH ở public vì app/test/bench
-- chạy với search_path chỉ có schema riêng; IF NOT EXISTS gặp extension đã cài ở schema khác thì hàm dưới gọi
-- public.unaccent sẽ lỗi lúc init (fail rõ).
CREATE EXTENSION IF NOT EXISTS unaccent SCHEMA public;
-- IMMUTABLE để planner gấp câu hỏi MỘT lần thay vì mỗi dòng (unaccent() của extension chỉ STABLE vì từ điển đổi được). Không
-- index nào lưu kết quả hàm này, nên đổi từ điển chỉ đổi cách khớp từ lúc đó, không có dữ liệu cũ lệch âm thầm. Ai thêm index
-- trên hàm này phải REINDEX mỗi khi từ điển unaccent đổi. Thân dạng SQL chuẩn (RETURN) được phân giải lúc tạo nên không phụ
-- thuộc search_path lúc chạy. OR REPLACE để reset dựng lại được.
CREATE OR REPLACE FUNCTION chat_search_fold(value text) RETURNS text LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
RETURN public.unaccent('public.unaccent'::regdictionary, lower(value));
COMMENT ON FUNCTION chat_search_fold(text) IS 'Gấp chuỗi cho tìm nội dung tin: lower + bỏ dấu (đ→d, NFD cũng gấp). Nội dung và câu hỏi PHẢI cùng gọi hàm này; lệch một phía là có dấu/không dấu không khớp nhau.';
