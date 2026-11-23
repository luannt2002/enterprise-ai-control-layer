# Phần nội bộ của lộ trình học (gắn máy, dữ liệu thật; chỉ ở repo private)

> Repo private (chủ dự án quyết 23/11/2026): tệp `*.local.md` được đưa lên git để đổi máy làm tiếp. Tệp chứa thứ gắn với máy của chủ dự án và dữ liệu thật, nên không chép sang repo PUBLIC nào. Phần công khai: `docs/study/LO-TRINH-HOC.md`.

## 1. DB clone cục bộ của hệ chat thật (dựng 23/11/2026)

- **Container:** `uat-workgpt-local-pg` (PostgreSQL 17). Cổng `127.0.0.1:25433`, chỉ nghe loopback.
- **DB:** `uat_workgpt_ai`. Đây là bản giống DB gốc (PostgreSQL 16.10, 160 bảng), dựng bằng `pg_dump` cộng `pg_restore`.
  - Schema khớp DB gốc, sau khi bỏ khác biệt cách in biểu thức của PG17 (0 dòng lệch).
  - 159/160 bảng khớp số dòng với bản xuất lúc 14:26; bảng `callcenter_cdrs` có thêm 2 dòng phát sinh sau đó.
  - Bản cũ, dựng qua SQLite và mất kiểu cột, giữ dưới tên `uat_workgpt_ai_tu_sqlite`.
- **Vai:**
  - `workgpt_app`: NOSUPERUSER, NOBYPASSRLS. EAIS không từ chối vai này.
  - `postgres`: quản trị.
  - Trên loopback không cần mật khẩu.
- **Tệp:** thư mục `~/application/opensource/audit-ai-flow-enterprise/local_db/`.
  - `uat_workgpt_ai_postgres.sql`: bản `.sql` thuần, quyền 600.
  - `kiem/`: schema gốc, schema bản sao, các bản diff.
  - `cu-tu-sqlite/`: các tệp xuất cũ.
- **Dựng lại từ DB gốc** (đọc DB gốc, chỉ đọc; ghi vào container cục bộ): `bash ~/application/notes/du-lieu/nghien-cuu-20261123/sao_db_goc_ve_local.sh <bước>`. Các bước theo thứ tự: `kiem-goc`, `sao`, `kiem`, `doi-ten`, `cap-quyen`, `xuat-sql`. Bước nào gặp tên DB đã tồn tại thì dừng, không xoá.
- **Chạy một bộ đo, chỉ đọc, bằng vai thường:** `bash ~/application/notes/du-lieu/nghien-cuu-20261123/chay_do_db_local.sh <tệp .sql>`. Các bộ đo nằm trong cùng thư mục (`do_db_160_*.sql`).

## 2. Dùng DB này với EAIS thế nào

- **Dùng được ngay:**
  - trích bộ ca đánh giá offline cho Bậc 1, bước 2, đặt ở `tenants/<tenant>/real/` (lên git được vì repo private; trước khi commit quét bí mật theo giá trị);
  - đo các lỗi hỏng âm thầm.
- **Chưa dùng được:** bộ đọc ngữ cảnh của `cmd/chatbridge/ngu_canh.go` đọc schema khác (bảng `messages` và `conversation_participants` có `tenant_id`). DB này không có hai bảng đó.
- **Đang làm (23/11):** khảo sát ánh xạ DB cũ sang schema của ứng dụng chat viết lại bằng Go, để chuyển dữ liệu sang schema mới theo chuẩn mới. Kết quả khảo sát: `~/application/notes/du-lieu/chuyen-db-workgpt-chatcrm/`.
- **Trước khi cho EAIS đọc DB này lúc phục vụ người dùng:** chủ dự án phải chốt chế độ A hay B cho hệ này và ghi ADR. Đọc thẳng DB của app có API là trái chế độ A (`AGENTS.md` §9).
