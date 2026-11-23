# Phần nội bộ của roadmap `CHT` (tên hệ thật, số đo thật; chỉ ở repo private)

> Repo private (chủ dự án quyết 23/11/2026): tệp `*.local.md` được đưa lên git để đổi máy làm tiếp. Tệp chứa tên hệ thật, đường dẫn máy và số đo trên dữ liệu thật, nên không chép sang repo PUBLIC nào. Phần công khai: `docs/tenants/chat-commerce/00-ROADMAP.md`.

## 1. Ba lớp dữ liệu trên máy này

| Lớp | Ở đâu | Ghi chú |
|---|---|---|
| DB hệ cũ (nguồn) | container `uat-workgpt-local-pg`, `127.0.0.1:25433`, DB `uat_workgpt_ai` | bản clone của hệ chat Node.js (WorkGPT, 160 bảng, bản gốc PostgreSQL 16.10); vai thường `workgpt_app`. Kết nối, cách dựng lại, bộ đo: `docs/study/LO-TRINH-HOC.local.md` §1 |
| DB mẫu chuẩn hoá (đích) | ứng dụng `~/application/chat-crm/application` (Go): DB `portal_dev`, `127.0.0.1:15433`, dựng bằng `scripts/portal.sh db-up` rồi `init` | schema canonical ở `application/schema/*.sql`. Luật: Go, SQL thuần, mọi lab bằng Go, quyết định mới vào `roadmap/25-So-quyet-dinh.md` |
| Dữ kiện EAIS | kho sự thật của EAIS (DB `eais`) | chế độ B cho dữ kiện rút từ chat (đề xuất, chờ `Q-CHT-1`) |

## 2. Cửa nạp của ứng dụng chat mới (Pha 1, bước 3)

- Đường tin vào: listener → external → normalized → canonical (`application/CLAUDE.md`, mục "Dev schema/init/seed" và "Luồng và dependencies").
- Khuôn mẫu sẵn có: `seed-functional` bơm tin qua service và worker thật, với provider giả (`internal/platform/bootstrap/seed_functional_runtime.go`, hàm `emit` ở dòng 155).
- Service nhận tin: `internal/service/message_service.go:69` (`IngestSessionMessage`).

## 3. Bảng ánh xạ cũ sang mới (Pha 1, bước 2)

Đang khảo sát (23/11), làm trên bản chép dùng-xong-bỏ của chat-crm. Kết quả sẽ ở `~/application/notes/du-lieu/chuyen-db-workgpt-chatcrm/khao-sat-mapping.md`.

## 4. Số đo trên DB hệ cũ (chỉ đọc)

Số và lệnh đầy đủ:
- `~/application/notes/soat-z-luannt-audit-ai-20261123.md` §11.4;
- `~/application/notes/soat-case-studies-synthesis-20261123.md` §2 và §6.

Các số chính, dùng cho mục 4–5 của roadmap công khai:
- **Tin nhắn:** 92.356, tin cuối ngày 20/11/2026. Kênh của tin nhắn có 9 giá trị.
- **SĐT trong hồ sơ khách:** 256/2.391 khách có SĐT (10,71%). Trong 2.135 khách thiếu SĐT, chỉ 49–53 người từng tự gửi số của mình, nên trần độ phủ là 12,76–12,92%.
- **Tin giống chốt đơn:** 34 tin của khách, 42 tin tính mọi phía. Tin có số tiền: 2.066.
- **Bộ dò `bot_no_reply`:**
  - từ 08/2026 bắt 0/266 ca;
  - 05/2025–07/2026 bắt 295/2.148 ca (13,7%);
  - bảng `zalo_workgpt_messages_latest` ngừng cập nhật từ 09/07/2026;
  - lệnh đo: `notes/du-lieu/nghien-cuu-20261123/do_db_160_bot_no_reply.sql`.
- **Tệp và cuộc gọi:**
  - ảnh khách gửi: 5.803;
  - tệp tải lên: 140 PDF, 61 Excel/CSV, 107 Word;
  - tài liệu của khách: 34 Google Sheets và 5 Google Docs;
  - cuộc gọi có ghi âm: 141/653.
