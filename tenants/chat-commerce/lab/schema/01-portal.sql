-- Portal: danh tính (portal_users, do SSO xác thực) tách khỏi tư cách thành viên tenant (portal_accounts) và khỏi provider contact.
-- SSO trả lời "người này là ai" (iss+sub); app trả lời "thuộc tenant nào, được làm gì" (portal_accounts + share). Tenant là scope authoritative.
CREATE FUNCTION portal_touch_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 NEW.updated_at := statement_timestamp();
 RETURN NEW;
END;
$$;

CREATE TABLE portal_users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 sso_issuer text NOT NULL CHECK(length(sso_issuer) BETWEEN 1 AND 255),
 sso_subject text NOT NULL CHECK(length(sso_subject) BETWEEN 1 AND 255),
 user_name text NOT NULL CHECK(length(user_name) BETWEEN 1 AND 100),
 user_email text CHECK(user_email IS NULL OR (length(user_email) BETWEEN 3 AND 320 AND user_email=lower(user_email))),
 user_avatar_url text CHECK(user_avatar_url IS NULL OR length(user_avatar_url) BETWEEN 1 AND 2048),
 user_last_login_at timestamptz,
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint REFERENCES portal_users(id),
 modifier_id bigint REFERENCES portal_users(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz,
 deleter_id bigint REFERENCES portal_users(id),
 UNIQUE(sso_issuer,sso_subject),
 CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL)
);
CREATE INDEX idx_portal_users_creator ON portal_users(creator_id) WHERE creator_id IS NOT NULL;
CREATE INDEX idx_portal_users_modifier ON portal_users(modifier_id) WHERE modifier_id IS NOT NULL;
CREATE INDEX idx_portal_users_deleter ON portal_users(deleter_id) WHERE deleter_id IS NOT NULL;
CREATE TRIGGER portal_users_updated_at BEFORE UPDATE ON portal_users
FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();

COMMENT ON TABLE portal_users IS 'Danh tính portal toàn cục, khoá là (sso_issuer, sso_subject); tạo tự động ở lần đăng nhập SSO đầu (JIT). Không mang quyền: quyền nằm ở portal_accounts.';
COMMENT ON COLUMN portal_users.id IS 'ID nội bộ của danh tính; không phải ID của SSO.';
COMMENT ON COLUMN portal_users.sso_issuer IS 'Nguồn SSO do cấu hình SSO_ISSUER đặt; fixture dùng mock-sso, bộ đo dùng bench-sso.';
COMMENT ON COLUMN portal_users.sso_subject IS 'sub bất biến do SSO cấp; cùng sso_issuer là khoá danh tính duy nhất.';
COMMENT ON COLUMN portal_users.user_name IS 'Tên hồ sơ lấy từ SSO mỗi lần đăng nhập; không unique.';
COMMENT ON COLUMN portal_users.user_email IS 'Email hồ sơ chữ thường, chỉ ghi khi SSO báo đã xác minh; NULL khi không có hoặc chưa xác minh. Không phải khoá đăng nhập.';
COMMENT ON COLUMN portal_users.user_avatar_url IS 'Avatar từ SSO; NULL khi chưa có.';
COMMENT ON COLUMN portal_users.user_last_login_at IS 'Lần đăng nhập SSO thành công gần nhất; NULL với danh tính fixture chưa từng qua SSO.';
COMMENT ON COLUMN portal_users.version IS 'Phiên bản optimistic concurrency, tăng mỗi lần sửa.';
COMMENT ON COLUMN portal_users.creator_id IS 'Danh tính tạo row; NULL là system (JIT, fixture).';
COMMENT ON COLUMN portal_users.modifier_id IS 'Danh tính sửa gần nhất; NULL là system.';
COMMENT ON COLUMN portal_users.created_at IS 'Instant tạo row.';
COMMENT ON COLUMN portal_users.updated_at IS 'Instant sửa statement, trigger quản lý.';
COMMENT ON COLUMN portal_users.deleted_at IS 'NULL còn sống; có giá trị thì không đăng nhập được nữa.';
COMMENT ON COLUMN portal_users.deleter_id IS 'Danh tính xoá; NULL cho system hoặc chưa xoá.';

CREATE TABLE portal_accounts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 tenant_id text NOT NULL CHECK(length(tenant_id) BETWEEN 1 AND 128),
 portal_user_id bigint NOT NULL REFERENCES portal_users(id),
 account_name text NOT NULL CHECK(length(account_name) BETWEEN 1 AND 100),
 account_status smallint NOT NULL DEFAULT 1 CHECK(account_status IN (1,2)),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 creator_id bigint,
 modifier_id bigint,
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz,
 deleter_id bigint,
 UNIQUE(tenant_id,id),
 UNIQUE(tenant_id,portal_user_id),
 UNIQUE(tenant_id,id,portal_user_id),
 FOREIGN KEY(tenant_id,creator_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,modifier_id) REFERENCES portal_accounts(tenant_id,id),
 FOREIGN KEY(tenant_id,deleter_id) REFERENCES portal_accounts(tenant_id,id),
 CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL)
);
CREATE INDEX idx_portal_accounts_live_tenant_id ON portal_accounts(tenant_id,id) WHERE deleted_at IS NULL;
CREATE INDEX idx_portal_accounts_user ON portal_accounts(portal_user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_portal_accounts_creator ON portal_accounts(tenant_id,creator_id) WHERE creator_id IS NOT NULL;
CREATE INDEX idx_portal_accounts_modifier ON portal_accounts(tenant_id,modifier_id) WHERE modifier_id IS NOT NULL;
CREATE INDEX idx_portal_accounts_deleter ON portal_accounts(tenant_id,deleter_id) WHERE deleter_id IS NOT NULL;
CREATE TRIGGER portal_accounts_updated_at BEFORE UPDATE ON portal_accounts
FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();

COMMENT ON TABLE portal_accounts IS 'Tư cách thành viên của một portal_user trong một tenant (membership); mọi bảng chat tham chiếu (tenant_id,id). Giữ tên cũ để không đổi FK.';
COMMENT ON COLUMN portal_accounts.id IS 'ID nội bộ của membership; là "account" mà bảng chat ghi làm owner/sharer/actor.';
COMMENT ON COLUMN portal_accounts.tenant_id IS 'Scope tenant đáng tin; kiểu text; chỉ CLI/fixture cấp, không lấy từ claim SSO.';
COMMENT ON COLUMN portal_accounts.portal_user_id IS 'Danh tính sở hữu membership; một user có tối đa một membership mỗi tenant.';
COMMENT ON COLUMN portal_accounts.account_name IS 'Tên hiển thị trong tenant, không unique; khởi tạo từ portal_users.user_name.';
COMMENT ON COLUMN portal_accounts.account_status IS '1 ACTIVE; 2 DISABLED (mọi request sau đó bị từ chối ngay).';
COMMENT ON COLUMN portal_accounts.version IS 'Phiên bản optimistic concurrency, writer phải kiểm expected version.';
COMMENT ON COLUMN portal_accounts.creator_id IS 'Portal actor cùng tenant; NULL là system/bootstrap/CLI.';
COMMENT ON COLUMN portal_accounts.modifier_id IS 'Actor sửa cùng tenant; NULL là system/seed/CLI.';
COMMENT ON COLUMN portal_accounts.created_at IS 'Instant tạo row.';
COMMENT ON COLUMN portal_accounts.updated_at IS 'Instant sửa statement, trigger quản lý.';
COMMENT ON COLUMN portal_accounts.deleted_at IS 'NULL còn sống; có giá trị đã xoá mềm.';
COMMENT ON COLUMN portal_accounts.deleter_id IS 'Actor xoá cùng tenant; NULL cho system hoặc chưa xoá.';

-- Bảng trạng thái (ngoại lệ có chủ đích của chín nguyên tắc): không creator/modifier/xoá mềm; session_revoked_at là kết thúc vòng đời.
CREATE TABLE portal_sessions (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 session_token_hash bytea NOT NULL UNIQUE CHECK(octet_length(session_token_hash)=32),
 portal_user_id bigint NOT NULL REFERENCES portal_users(id),
 tenant_id text,
 portal_account_id bigint,
 session_expires_at timestamptz NOT NULL,
 session_revoked_at timestamptz,
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK((tenant_id IS NULL)=(portal_account_id IS NULL)),
 FOREIGN KEY(tenant_id,portal_account_id,portal_user_id) REFERENCES portal_accounts(tenant_id,id,portal_user_id)
);
CREATE INDEX idx_portal_sessions_user ON portal_sessions(portal_user_id);
CREATE INDEX idx_portal_sessions_membership ON portal_sessions(tenant_id,portal_account_id) WHERE tenant_id IS NOT NULL;
CREATE TRIGGER portal_sessions_updated_at BEFORE UPDATE ON portal_sessions
FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();

COMMENT ON TABLE portal_sessions IS 'Phiên của app sau khi SSO xác thực (D1); client chỉ cầm token mờ, ở đây chỉ có băm. Không refresh token (D2). Thu hồi = đặt session_revoked_at.';
COMMENT ON COLUMN portal_sessions.id IS 'ID nội bộ của phiên.';
COMMENT ON COLUMN portal_sessions.session_token_hash IS 'SHA-256 của token phiên; token gốc không bao giờ được lưu.';
COMMENT ON COLUMN portal_sessions.portal_user_id IS 'Danh tính đã đăng nhập.';
COMMENT ON COLUMN portal_sessions.tenant_id IS 'Tenant đã chọn; NULL khi user có nhiều membership và chưa chọn.';
COMMENT ON COLUMN portal_sessions.portal_account_id IS 'Membership đã chọn; FK ghép bảo đảm thuộc đúng tenant và đúng user; NULL cùng tenant_id.';
COMMENT ON COLUMN portal_sessions.session_expires_at IS 'Hạn tuyệt đối của phiên; quá hạn thì từ chối với mã phiên hết hạn.';
COMMENT ON COLUMN portal_sessions.session_revoked_at IS 'Thời điểm đăng xuất/thu hồi; NULL là còn hiệu lực.';
COMMENT ON COLUMN portal_sessions.version IS 'Phiên bản row, tăng khi chọn tenant hoặc thu hồi.';
COMMENT ON COLUMN portal_sessions.created_at IS 'Instant tạo phiên (đăng nhập thành công).';
COMMENT ON COLUMN portal_sessions.updated_at IS 'Instant sửa statement, trigger quản lý.';

-- Bảng trạng thái ngắn hạn (ngoại lệ chín nguyên tắc): mỗi dòng sống tối đa 10 phút, lấy ra đúng một lần bằng DELETE … RETURNING.
CREATE TABLE portal_login_states (
 login_state_hash bytea PRIMARY KEY CHECK(octet_length(login_state_hash)=32),
 login_code_verifier text NOT NULL CHECK(length(login_code_verifier) BETWEEN 43 AND 128),
 login_expires_at timestamptz NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_portal_login_states_expires ON portal_login_states(login_expires_at);

COMMENT ON TABLE portal_login_states IS 'Lượt đăng nhập SSO đang chờ quay về: state chống giả mạo + code_verifier PKCE; xoá khi dùng hoặc quá hạn.';
COMMENT ON COLUMN portal_login_states.login_state_hash IS 'SHA-256 của state gửi sang SSO; state gốc chỉ nằm trong URL.';
COMMENT ON COLUMN portal_login_states.login_code_verifier IS 'code_verifier PKCE gửi kèm lúc đổi code; chỉ máy chủ giữ.';
COMMENT ON COLUMN portal_login_states.login_expires_at IS 'Hạn của lượt đăng nhập; quá hạn coi như không tồn tại.';
COMMENT ON COLUMN portal_login_states.created_at IS 'Instant bắt đầu lượt đăng nhập.';
