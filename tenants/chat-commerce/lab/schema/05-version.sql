-- Phiên bản schema: đúng một dòng. install ghi phiên bản hiện tại; upgrade.sql nâng số này từ bản liền trước.
-- Bảng trạng thái (ngoại lệ có chủ đích của chín nguyên tắc như timeline_state): không creator/modifier/xoá mềm.
CREATE TABLE schema_version (
 scope_key boolean PRIMARY KEY DEFAULT true CHECK(scope_key),
 schema_version integer NOT NULL CHECK(schema_version>0),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now()
);
COMMENT ON TABLE schema_version IS 'Phiên bản schema của DB, đúng một dòng. App (postgres.SchemaReady) từ chối khởi động khi số này khác schema.Version của mã; nâng bằng scripts/app.sh upgrade.';
COMMENT ON COLUMN schema_version.scope_key IS 'Khoá cố định true; CHECK(scope_key) cùng PRIMARY KEY giữ bảng tối đa một dòng.';
COMMENT ON COLUMN schema_version.schema_version IS 'Phiên bản schema hiện tại (số nguyên tăng dần); 2 = danh tính SSO tách portal_users khỏi membership portal_accounts, trần độ dài khoá, comment có nghĩa; 3 = bảng chiếu hộp thư đúng một dòng mỗi room (connection, gương ghim và chưa đọc, index trang theo connection), bỏ index thừa idx_incoming_room; 4 = cột conversation_settings.setting_ai_reply (bật trả lời AI theo room); 5 = bảng provider_event_log (nhật ký thô mọi sự kiện listener provider); 6 = provider_event_log nhận thêm kênh unread_cleared, unread_mark, pin_conversations, voip, unhandled (thư viện Zalo v0.2.0).';
COMMENT ON COLUMN schema_version.created_at IS 'Instant dòng được tạo: lúc install, hoặc lúc nâng từ v1 (v1 chưa có bảng này).';
COMMENT ON COLUMN schema_version.updated_at IS 'Instant lần nâng phiên bản gần nhất; upgrade đặt tay, không có trigger.';
INSERT INTO schema_version(scope_key,schema_version) VALUES(true,6);
