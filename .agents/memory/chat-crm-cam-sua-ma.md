---
name: chat-crm-cam-sua-ma
description: "Feedback 28/10 — cấm sửa mã chat-crm; chỉ đổi phía EAIS (repo EAIS gồm cmd/chatbridge, kho, pack); việc cần ở chat-crm thì viết prompt cho phiên/agent khác"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-28T12:43:02.606Z
---

Chủ dự án (28/10/2026): **cấm sửa mã chat-crm** (`/home/luannt/application/chat-crm`). Mình chỉ được thay đổi phía EAIS: repo `opensource/enterprise-ai-control-layer` (kể cả cầu `cmd/chatbridge`), script trong `eais-wt/bin`, kho / pack của tenant. Chỗ nào cần chat-crm làm thì **viết prompt** để chủ dự án đưa cho agent / phiên khác sửa.

**Phạm vi:** luật này cho phiên làm EAIS/cầu. Phiên chủ chat-crm (phiên được chủ dự án giao việc chat-crm trực tiếp) vẫn sửa chat-crm theo lời giao đó.

**Chiều ngược lại (chủ dự án 28/10 tối):** phiên chat-crm KHÔNG đụng phía EAIS — không sửa `.env` EAIS, không bật/tắt cầu 18190 hay EAIS 18580, không tự ghi tệp md giao việc cho EAIS. Lỗi nằm bên EAIS (vd `EAIS_CHATBRIDGE_EAIS_ROOMS=2` thay vì 1 khiến nhóm tám đi LLM thuần) ⇒ chỉ đo, chỉ ra bằng chứng, báo chủ dự án; chủ dự án tự giao EAIS.

**Why:** chat-crm có phiên riêng đang sửa (nhiều tệp chưa commit); thiết kế AI của chat-crm (chỉ nhóm bật AI + @tên bot) là chủ ý, không phải lỗi.

**How to apply:** với chat-crm chỉ ĐỌC mã + truy vấn DB trong `BEGIN READ ONLY`. Thiếu gì phía chat-crm thì gom vào tệp prompt (`notes/eais/z-luannt-chat-crm-prompt-cho-phien-khac.md`), không tự sửa, không nhắn thẳng phiên chat-crm khi chưa được bảo. Liên quan [[cau-zalo-chatbridge-2610]], [[chat-crm-chi-only-audit-loi-2710]].
