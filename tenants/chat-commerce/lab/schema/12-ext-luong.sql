-- Mở rộng của EAIS: các luồng nghiệp vụ mà app chat đời trước có dữ liệu nhưng schema chat gốc (01–05) chưa có bảng nhận.
-- Theo đúng quy ước của schema gốc: id IDENTITY + UNIQUE(tenant_id, id); mọi khoá ngoại mang tenant_id ở đầu;
-- cột vòng đời (version, creator_id, modifier_id, created_at, updated_at, deleted_at, deleter_id); comment đủ bảng và cột.
-- Đây là bảng LƯU LỊCH SỬ cho lab (đọc, đo, làm nhãn); EAIS chưa có luồng ghi chạy thật vào các bảng này.

CREATE TABLE conversation_pinned_messages (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL,
  message_seq bigint, pinned_content text NOT NULL DEFAULT '', pinned_by_connection boolean NOT NULL DEFAULT false,
  pinner_contact_id bigint, pinner_name text, pin_status text NOT NULL CHECK(pin_status IN ('ACTIVE','REMOVED')),
  pinned_at timestamptz NOT NULL,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id) REFERENCES conversations(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id, message_seq) REFERENCES messages(tenant_id, conversation_id, message_seq),
  FOREIGN KEY(tenant_id, pinner_contact_id) REFERENCES provider_contacts(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL), CHECK(NOT (pinned_by_connection AND pinner_contact_id IS NOT NULL)));
COMMENT ON TABLE conversation_pinned_messages IS 'Tin được ghim trong room phía provider (khác setting_pinned_at là ghim cả room trên danh sách).';
COMMENT ON COLUMN conversation_pinned_messages.id IS 'Khoá chính.';
COMMENT ON COLUMN conversation_pinned_messages.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN conversation_pinned_messages.conversation_id IS 'Room chứa tin ghim.';
COMMENT ON COLUMN conversation_pinned_messages.message_seq IS 'Seq của tin được ghim; NULL khi tin gốc không có trong lịch sử đã nạp.';
COMMENT ON COLUMN conversation_pinned_messages.pinned_content IS 'Nội dung xem trước của tin ghim như provider báo.';
COMMENT ON COLUMN conversation_pinned_messages.pinned_by_connection IS 'true khi chính tài khoản của connection ghim.';
COMMENT ON COLUMN conversation_pinned_messages.pinner_contact_id IS 'Contact đã ghim; NULL khi connection ghim hoặc không xác định.';
COMMENT ON COLUMN conversation_pinned_messages.pinner_name IS 'Tên người ghim provider báo lúc ghim.';
COMMENT ON COLUMN conversation_pinned_messages.pin_status IS 'ACTIVE đang ghim; REMOVED đã bỏ ghim.';
COMMENT ON COLUMN conversation_pinned_messages.pinned_at IS 'Lúc ghim.';

CREATE TABLE conversation_assignment_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL,
  from_portal_account_id bigint, to_portal_account_id bigint, assignment_reason text, rotate_count int, assignment_note text,
  assigned_at timestamptz NOT NULL,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id) REFERENCES conversations(tenant_id, id),
  FOREIGN KEY(tenant_id, from_portal_account_id) REFERENCES portal_accounts(tenant_id, id),
  FOREIGN KEY(tenant_id, to_portal_account_id) REFERENCES portal_accounts(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE conversation_assignment_log IS 'Nhật ký giao room cho nhân viên phụ trách (ai chuyển cho ai, vì sao).';
COMMENT ON COLUMN conversation_assignment_log.id IS 'Khoá chính.';
COMMENT ON COLUMN conversation_assignment_log.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN conversation_assignment_log.conversation_id IS 'Room được giao.';
COMMENT ON COLUMN conversation_assignment_log.from_portal_account_id IS 'Người giao trước đó; NULL khi chưa có ai hoặc người đó không là thành viên tenant.';
COMMENT ON COLUMN conversation_assignment_log.to_portal_account_id IS 'Người nhận; NULL khi không là thành viên tenant.';
COMMENT ON COLUMN conversation_assignment_log.assignment_reason IS 'Lý do giao (mã của hệ nguồn).';
COMMENT ON COLUMN conversation_assignment_log.rotate_count IS 'Số lần đã xoay vòng tới lần giao này.';
COMMENT ON COLUMN conversation_assignment_log.assignment_note IS 'Ghi chú tự do.';
COMMENT ON COLUMN conversation_assignment_log.assigned_at IS 'Lúc giao.';

CREATE TABLE sla_policies (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint NOT NULL,
  morning_window text, afternoon_window text, night_window text, sla_minutes int CHECK(sla_minutes IS NULL OR sla_minutes > 0),
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE sla_policies IS 'Chính sách thời hạn phản hồi theo connection: các khung giờ trực và số phút phải trả lời.';
COMMENT ON COLUMN sla_policies.id IS 'Khoá chính.';
COMMENT ON COLUMN sla_policies.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN sla_policies.provider_connection_id IS 'Connection áp chính sách.';
COMMENT ON COLUMN sla_policies.morning_window IS 'Khung giờ sáng dạng HH:MM-HH:MM như hệ nguồn ghi (múi giờ CHƯA RÕ).';
COMMENT ON COLUMN sla_policies.afternoon_window IS 'Khung giờ chiều, cùng định dạng.';
COMMENT ON COLUMN sla_policies.night_window IS 'Khung giờ tối, cùng định dạng; NULL khi không trực tối.';
COMMENT ON COLUMN sla_policies.sla_minutes IS 'Thời hạn phản hồi; đơn vị phút theo cách hệ nguồn dùng (CHƯA KIỂM bằng mã nguồn).';

CREATE TABLE sla_breach_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL,
  first_message_seq bigint, first_message_at timestamptz, sla_deadline_at timestamptz,
  breach_kind text NOT NULL CHECK(breach_kind IN ('overdue','late_reply')), replied_at timestamptz, late_ms bigint, notified_at timestamptz,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id) REFERENCES conversations(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id, first_message_seq) REFERENCES messages(tenant_id, conversation_id, message_seq),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE sla_breach_log IS 'Lần vi phạm thời hạn phản hồi: tin khách đầu tiên chưa được trả lời đúng hạn.';
COMMENT ON COLUMN sla_breach_log.id IS 'Khoá chính.';
COMMENT ON COLUMN sla_breach_log.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN sla_breach_log.conversation_id IS 'Room vi phạm.';
COMMENT ON COLUMN sla_breach_log.first_message_seq IS 'Seq của tin khách mở đầu khoảng chờ; NULL khi tin đó không có trong lịch sử đã nạp.';
COMMENT ON COLUMN sla_breach_log.first_message_at IS 'Giờ tin khách mở đầu khoảng chờ.';
COMMENT ON COLUMN sla_breach_log.sla_deadline_at IS 'Hạn phải trả lời.';
COMMENT ON COLUMN sla_breach_log.breach_kind IS 'overdue: quá hạn chưa trả lời; late_reply: đã trả lời nhưng trễ.';
COMMENT ON COLUMN sla_breach_log.replied_at IS 'Lúc trả lời; NULL khi chưa trả lời.';
COMMENT ON COLUMN sla_breach_log.late_ms IS 'Số mili giây trễ so với hạn.';
COMMENT ON COLUMN sla_breach_log.notified_at IS 'Lúc hệ nguồn phát cảnh báo.';

CREATE TABLE funnel_stages (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint NOT NULL,
  stage_name text NOT NULL CHECK(length(stage_name) BETWEEN 1 AND 200), stage_order int, stage_color text,
  is_win boolean NOT NULL DEFAULT false, is_lost boolean NOT NULL DEFAULT false,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL), CHECK(NOT (is_win AND is_lost)));
COMMENT ON TABLE funnel_stages IS 'Các bước của phễu bán hàng theo connection.';
COMMENT ON COLUMN funnel_stages.id IS 'Khoá chính.';
COMMENT ON COLUMN funnel_stages.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN funnel_stages.provider_connection_id IS 'Connection dùng phễu này.';
COMMENT ON COLUMN funnel_stages.stage_name IS 'Tên bước.';
COMMENT ON COLUMN funnel_stages.stage_order IS 'Thứ tự hiển thị.';
COMMENT ON COLUMN funnel_stages.stage_color IS 'Màu hiển thị như hệ nguồn ghi.';
COMMENT ON COLUMN funnel_stages.is_win IS 'Bước chốt thắng.';
COMMENT ON COLUMN funnel_stages.is_lost IS 'Bước mất khách.';

CREATE TABLE conversation_funnel_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL,
  funnel_stage_id bigint NOT NULL, entered_at timestamptz, exited_at timestamptz, changed_by_portal_account_id bigint, changed_by_name text,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id) REFERENCES conversations(tenant_id, id),
  FOREIGN KEY(tenant_id, funnel_stage_id) REFERENCES funnel_stages(tenant_id, id),
  FOREIGN KEY(tenant_id, changed_by_portal_account_id) REFERENCES portal_accounts(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE conversation_funnel_log IS 'Room đi qua các bước phễu: vào lúc nào, ra lúc nào, ai chuyển.';
COMMENT ON COLUMN conversation_funnel_log.id IS 'Khoá chính.';
COMMENT ON COLUMN conversation_funnel_log.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN conversation_funnel_log.conversation_id IS 'Room (khách hoặc nhóm) trong phễu.';
COMMENT ON COLUMN conversation_funnel_log.funnel_stage_id IS 'Bước phễu.';
COMMENT ON COLUMN conversation_funnel_log.entered_at IS 'Lúc vào bước.';
COMMENT ON COLUMN conversation_funnel_log.exited_at IS 'Lúc rời bước; NULL khi đang ở bước này.';
COMMENT ON COLUMN conversation_funnel_log.changed_by_portal_account_id IS 'Người chuyển bước; NULL khi không là thành viên tenant hoặc hệ tự chuyển.';
COMMENT ON COLUMN conversation_funnel_log.changed_by_name IS 'Tên người chuyển như hệ nguồn ghi.';

CREATE TABLE message_risk_labels (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint NOT NULL, message_seq bigint NOT NULL,
  risk_categories text[] NOT NULL CHECK(cardinality(risk_categories) > 0), labeled_at timestamptz,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, conversation_id, message_seq) REFERENCES messages(tenant_id, conversation_id, message_seq),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE message_risk_labels IS 'Nhãn rủi ro gắn vào tin (churn_risk, complaint, bot_no_reply, …) do hệ nguồn chấm; dùng làm nhãn tham chiếu cho lab, KHÔNG phải sự thật đã kiểm.';
COMMENT ON COLUMN message_risk_labels.id IS 'Khoá chính.';
COMMENT ON COLUMN message_risk_labels.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN message_risk_labels.conversation_id IS 'Room của tin.';
COMMENT ON COLUMN message_risk_labels.message_seq IS 'Seq của tin được gắn nhãn.';
COMMENT ON COLUMN message_risk_labels.risk_categories IS 'Các nhãn rủi ro (mã chữ thường của hệ nguồn), ít nhất một.';
COMMENT ON COLUMN message_risk_labels.labeled_at IS 'Giờ hệ nguồn ghi nhãn.';

CREATE TABLE ai_prompts (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint,
  workflow_ref text, prompt_text text NOT NULL,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE ai_prompts IS 'Prompt cấu hình bot trả lời tự động của hệ nguồn (để đối chiếu, không chạy).';
COMMENT ON COLUMN ai_prompts.id IS 'Khoá chính.';
COMMENT ON COLUMN ai_prompts.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN ai_prompts.provider_connection_id IS 'Connection dùng prompt; NULL khi prompt gắn với người dùng chứ không với bot.';
COMMENT ON COLUMN ai_prompts.workflow_ref IS 'Mã workflow của hệ nguồn, nối prompt với tài liệu.';
COMMENT ON COLUMN ai_prompts.prompt_text IS 'Nội dung prompt.';

CREATE TABLE knowledge_documents (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint,
  source_kind text NOT NULL CHECK(source_kind IN ('UPLOAD','WORKFLOW_LINK')), workflow_ref text, document_kind text,
  display_name text, original_name text, document_note text, source_url text, thumbnail_url text, mime_type text,
  size_bytes bigint, duration_sec int, document_removed boolean NOT NULL DEFAULT false,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE knowledge_documents IS 'Tài liệu tri thức của bot (tệp tải lên hoặc liên kết theo workflow): đầu vào cho lab RAG. Chỉ lưu tham chiếu, chưa tải nội dung.';
COMMENT ON COLUMN knowledge_documents.id IS 'Khoá chính.';
COMMENT ON COLUMN knowledge_documents.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN knowledge_documents.provider_connection_id IS 'Connection dùng tài liệu; NULL khi chỉ biết workflow.';
COMMENT ON COLUMN knowledge_documents.source_kind IS 'UPLOAD: tệp người dùng tải lên; WORKFLOW_LINK: liên kết khai trong workflow.';
COMMENT ON COLUMN knowledge_documents.workflow_ref IS 'Mã workflow của hệ nguồn (với WORKFLOW_LINK).';
COMMENT ON COLUMN knowledge_documents.document_kind IS 'Loại tài liệu như hệ nguồn ghi.';
COMMENT ON COLUMN knowledge_documents.display_name IS 'Tên hiển thị.';
COMMENT ON COLUMN knowledge_documents.original_name IS 'Tên tệp gốc.';
COMMENT ON COLUMN knowledge_documents.document_note IS 'Ghi chú.';
COMMENT ON COLUMN knowledge_documents.source_url IS 'Đường dẫn tài liệu (có thể đã hết hạn; CHƯA KIỂM còn sống).';
COMMENT ON COLUMN knowledge_documents.thumbnail_url IS 'Ảnh thu nhỏ.';
COMMENT ON COLUMN knowledge_documents.mime_type IS 'Kiểu MIME.';
COMMENT ON COLUMN knowledge_documents.size_bytes IS 'Kích thước byte.';
COMMENT ON COLUMN knowledge_documents.duration_sec IS 'Độ dài (âm thanh/video).';
COMMENT ON COLUMN knowledge_documents.document_removed IS 'Hệ nguồn đã đánh dấu xoá.';

CREATE TABLE call_logs (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint NOT NULL,
  conversation_id bigint, message_seq bigint, peer_contact_id bigint, call_external_key text,
  call_direction text, is_video boolean NOT NULL DEFAULT false, call_state text, call_error text,
  started_at timestamptz, answered_at timestamptz, ended_at timestamptz, duration_sec int, recording_bytes bigint,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id, conversation_id) REFERENCES conversations(tenant_id, provider_connection_id, id),
  FOREIGN KEY(tenant_id, conversation_id, message_seq) REFERENCES messages(tenant_id, conversation_id, message_seq),
  FOREIGN KEY(tenant_id, peer_contact_id) REFERENCES provider_contacts(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL), CHECK(message_seq IS NULL OR conversation_id IS NOT NULL));
COMMENT ON TABLE call_logs IS 'Cuộc gọi thoại/video qua tài khoản provider (không lưu bản ghi âm, chỉ siêu dữ liệu).';
COMMENT ON COLUMN call_logs.id IS 'Khoá chính.';
COMMENT ON COLUMN call_logs.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN call_logs.provider_connection_id IS 'Connection thực hiện/nhận cuộc gọi.';
COMMENT ON COLUMN call_logs.conversation_id IS 'Room với người gọi; NULL khi chưa có room.';
COMMENT ON COLUMN call_logs.message_seq IS 'Seq của tin báo cuộc gọi trong room; NULL khi không có.';
COMMENT ON COLUMN call_logs.peer_contact_id IS 'Contact phía bên kia; NULL khi không xác định.';
COMMENT ON COLUMN call_logs.call_external_key IS 'Mã cuộc gọi phía provider.';
COMMENT ON COLUMN call_logs.call_direction IS 'Chiều gọi như hệ nguồn ghi.';
COMMENT ON COLUMN call_logs.is_video IS 'Gọi video.';
COMMENT ON COLUMN call_logs.call_state IS 'Trạng thái cuối như hệ nguồn ghi.';
COMMENT ON COLUMN call_logs.call_error IS 'Mã lỗi khi cuộc gọi hỏng.';
COMMENT ON COLUMN call_logs.started_at IS 'Lúc bắt đầu.';
COMMENT ON COLUMN call_logs.answered_at IS 'Lúc nhấc máy.';
COMMENT ON COLUMN call_logs.ended_at IS 'Lúc kết thúc.';
COMMENT ON COLUMN call_logs.duration_sec IS 'Thời lượng giây.';
COMMENT ON COLUMN call_logs.recording_bytes IS 'Kích thước bản ghi âm của hệ nguồn (không chép bản ghi).';

CREATE TABLE crm_persons (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, display_name text, person_phone text, person_email text,
  person_stage text, person_source text, person_tags text[], person_custom_fields jsonb, last_contact_at timestamptz, merged_into_person_id bigint,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, merged_into_person_id) REFERENCES crm_persons(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE crm_persons IS 'Hồ sơ người (khách) hợp nhất xuyên connection: một người có thể là nhiều contact ở nhiều namespace.';
COMMENT ON COLUMN crm_persons.id IS 'Khoá chính.';
COMMENT ON COLUMN crm_persons.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN crm_persons.display_name IS 'Tên hiển thị.';
COMMENT ON COLUMN crm_persons.person_phone IS 'Số điện thoại như hệ nguồn ghi (chưa chuẩn hoá).';
COMMENT ON COLUMN crm_persons.person_email IS 'Email.';
COMMENT ON COLUMN crm_persons.person_stage IS 'Giai đoạn khách hàng như hệ nguồn ghi.';
COMMENT ON COLUMN crm_persons.person_source IS 'Nguồn khách.';
COMMENT ON COLUMN crm_persons.person_tags IS 'Nhãn tự do.';
COMMENT ON COLUMN crm_persons.person_custom_fields IS 'Trường tuỳ biến (JSON).';
COMMENT ON COLUMN crm_persons.last_contact_at IS 'Lần liên hệ gần nhất.';
COMMENT ON COLUMN crm_persons.merged_into_person_id IS 'Hồ sơ đã gộp vào hồ sơ này; NULL khi còn độc lập.';

CREATE TABLE crm_person_contacts (
  tenant_id text NOT NULL, crm_person_id bigint NOT NULL, provider_contact_id bigint NOT NULL,
  PRIMARY KEY(tenant_id, crm_person_id, provider_contact_id),
  FOREIGN KEY(tenant_id, crm_person_id) REFERENCES crm_persons(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_contact_id) REFERENCES provider_contacts(tenant_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE crm_person_contacts IS 'Nối hồ sơ người với contact của từng namespace.';
COMMENT ON COLUMN crm_person_contacts.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN crm_person_contacts.crm_person_id IS 'Hồ sơ người.';
COMMENT ON COLUMN crm_person_contacts.provider_contact_id IS 'Contact thuộc hồ sơ đó.';

CREATE TABLE ai_assist_suggestions (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, conversation_id bigint, provider_connection_id bigint NOT NULL,
  model_name text, prompt_version text, suggestion_tone text, suggestion_text text NOT NULL, suggestion_sources jsonb,
  confidence numeric, regenerated boolean NOT NULL DEFAULT false, feedback_vote text, feedback_reason text,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id, conversation_id) REFERENCES conversations(tenant_id, provider_connection_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE ai_assist_suggestions IS 'Câu trả lời gợi ý do AI soạn cho nhân viên (kèm phản hồi đúng/sai nếu có): dữ liệu tham chiếu cho lab đánh giá.';
COMMENT ON COLUMN ai_assist_suggestions.id IS 'Khoá chính.';
COMMENT ON COLUMN ai_assist_suggestions.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN ai_assist_suggestions.conversation_id IS 'Room được gợi ý; NULL khi không xác định.';
COMMENT ON COLUMN ai_assist_suggestions.provider_connection_id IS 'Connection của room.';
COMMENT ON COLUMN ai_assist_suggestions.model_name IS 'Model đã dùng như hệ nguồn ghi.';
COMMENT ON COLUMN ai_assist_suggestions.prompt_version IS 'Phiên bản prompt.';
COMMENT ON COLUMN ai_assist_suggestions.suggestion_tone IS 'Giọng văn yêu cầu.';
COMMENT ON COLUMN ai_assist_suggestions.suggestion_text IS 'Nội dung gợi ý.';
COMMENT ON COLUMN ai_assist_suggestions.suggestion_sources IS 'Nguồn trích dẫn (JSON) như hệ nguồn ghi.';
COMMENT ON COLUMN ai_assist_suggestions.confidence IS 'Độ tin cậy hệ nguồn tự chấm (không phải số đã kiểm).';
COMMENT ON COLUMN ai_assist_suggestions.regenerated IS 'Gợi ý được sinh lại.';
COMMENT ON COLUMN ai_assist_suggestions.feedback_vote IS 'Phản hồi của nhân viên như hệ nguồn ghi; NULL khi chưa có.';
COMMENT ON COLUMN ai_assist_suggestions.feedback_reason IS 'Lý do phản hồi.';

CREATE TABLE ai_usage_log (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, tenant_id text NOT NULL, provider_connection_id bigint NOT NULL, conversation_id bigint,
  endpoint text, model_name text, duration_ms int, called_at timestamptz NOT NULL,
  UNIQUE(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id) REFERENCES provider_connections(tenant_id, id),
  FOREIGN KEY(tenant_id, provider_connection_id, conversation_id) REFERENCES conversations(tenant_id, provider_connection_id, id),
  version bigint NOT NULL DEFAULT 1 CHECK(version>0), creator_id bigint, modifier_id bigint,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz, deleter_id bigint,
  CHECK(deleted_at IS NOT NULL OR deleter_id IS NULL));
COMMENT ON TABLE ai_usage_log IS 'Lượt gọi tính năng AI (endpoint, model, thời gian chạy) để đo tải và chi phí.';
COMMENT ON COLUMN ai_usage_log.id IS 'Khoá chính.';
COMMENT ON COLUMN ai_usage_log.tenant_id IS 'Tenant sở hữu.';
COMMENT ON COLUMN ai_usage_log.provider_connection_id IS 'Connection phát sinh lượt gọi.';
COMMENT ON COLUMN ai_usage_log.conversation_id IS 'Room liên quan; NULL khi không xác định.';
COMMENT ON COLUMN ai_usage_log.endpoint IS 'Tính năng/endpoint đã gọi.';
COMMENT ON COLUMN ai_usage_log.model_name IS 'Model đã dùng.';
COMMENT ON COLUMN ai_usage_log.duration_ms IS 'Thời gian chạy mili giây.';
COMMENT ON COLUMN ai_usage_log.called_at IS 'Lúc gọi.';

CREATE TRIGGER conversation_pinned_messages_updated_at BEFORE UPDATE ON conversation_pinned_messages FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER conversation_assignment_log_updated_at BEFORE UPDATE ON conversation_assignment_log FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER sla_policies_updated_at BEFORE UPDATE ON sla_policies FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER sla_breach_log_updated_at BEFORE UPDATE ON sla_breach_log FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER funnel_stages_updated_at BEFORE UPDATE ON funnel_stages FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER conversation_funnel_log_updated_at BEFORE UPDATE ON conversation_funnel_log FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER message_risk_labels_updated_at BEFORE UPDATE ON message_risk_labels FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER ai_prompts_updated_at BEFORE UPDATE ON ai_prompts FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER knowledge_documents_updated_at BEFORE UPDATE ON knowledge_documents FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER call_logs_updated_at BEFORE UPDATE ON call_logs FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER crm_persons_updated_at BEFORE UPDATE ON crm_persons FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER crm_person_contacts_updated_at BEFORE UPDATE ON crm_person_contacts FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER ai_assist_suggestions_updated_at BEFORE UPDATE ON ai_assist_suggestions FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();
CREATE TRIGGER ai_usage_log_updated_at BEFORE UPDATE ON ai_usage_log FOR EACH ROW EXECUTE FUNCTION portal_touch_updated_at();

-- Cột vòng đời của 14 bảng trên: cùng nghĩa với schema gốc (02-chat.sql).
COMMENT ON COLUMN conversation_pinned_messages.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN conversation_pinned_messages.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN conversation_pinned_messages.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN conversation_pinned_messages.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN conversation_pinned_messages.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_pinned_messages.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN conversation_pinned_messages.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN conversation_assignment_log.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN conversation_assignment_log.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN conversation_assignment_log.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN conversation_assignment_log.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN conversation_assignment_log.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_assignment_log.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN conversation_assignment_log.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN sla_policies.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN sla_policies.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN sla_policies.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN sla_policies.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN sla_policies.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN sla_policies.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN sla_policies.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN sla_breach_log.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN sla_breach_log.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN sla_breach_log.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN sla_breach_log.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN sla_breach_log.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN sla_breach_log.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN sla_breach_log.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN funnel_stages.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN funnel_stages.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN funnel_stages.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN funnel_stages.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN funnel_stages.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN funnel_stages.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN funnel_stages.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN conversation_funnel_log.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN conversation_funnel_log.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN conversation_funnel_log.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN conversation_funnel_log.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN conversation_funnel_log.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN conversation_funnel_log.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN conversation_funnel_log.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN message_risk_labels.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN message_risk_labels.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN message_risk_labels.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN message_risk_labels.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN message_risk_labels.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN message_risk_labels.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN message_risk_labels.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN ai_prompts.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN ai_prompts.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN ai_prompts.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN ai_prompts.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN ai_prompts.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN ai_prompts.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN ai_prompts.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN knowledge_documents.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN knowledge_documents.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN knowledge_documents.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN knowledge_documents.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN knowledge_documents.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN knowledge_documents.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN knowledge_documents.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN call_logs.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN call_logs.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN call_logs.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN call_logs.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN call_logs.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN call_logs.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN call_logs.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN crm_persons.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN crm_persons.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN crm_persons.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN crm_persons.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN crm_persons.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN crm_persons.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN crm_persons.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN crm_person_contacts.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN crm_person_contacts.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN crm_person_contacts.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN crm_person_contacts.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN crm_person_contacts.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN crm_person_contacts.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN crm_person_contacts.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN ai_assist_suggestions.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN ai_assist_suggestions.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN ai_assist_suggestions.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN ai_assist_suggestions.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN ai_assist_suggestions.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN ai_assist_suggestions.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN ai_assist_suggestions.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
COMMENT ON COLUMN ai_usage_log.version IS 'Phiên bản dòng cho optimistic concurrency; tăng mỗi lần sửa.';
COMMENT ON COLUMN ai_usage_log.creator_id IS 'Account tạo dòng; không FK; NULL với dòng nạp từ dữ liệu đời trước.';
COMMENT ON COLUMN ai_usage_log.modifier_id IS 'Account sửa gần nhất.';
COMMENT ON COLUMN ai_usage_log.created_at IS 'Instant tạo dòng (dòng nạp từ dữ liệu đời trước: giờ của sự kiện gốc).';
COMMENT ON COLUMN ai_usage_log.updated_at IS 'Instant UPDATE gần nhất; trigger portal_touch_updated_at đặt statement_timestamp().';
COMMENT ON COLUMN ai_usage_log.deleted_at IS 'Thời điểm xoá mềm; NULL = còn dùng.';
COMMENT ON COLUMN ai_usage_log.deleter_id IS 'Account xoá; NULL khi chưa xoá.';
