# Ghi chú mang theo khi đổi máy (chụp ngày 23/11/2026)

Chép từ các thư mục **ngoài git** trên máy làm việc cũ, để làm tiếp ở máy khác. Đây là bản chụp, không đồng bộ ngược.

| Thư mục | Nguồn trên máy cũ | Nội dung |
|---|---|---|
| `notes/` | `~/application/notes/` (chỉ phần thuộc luồng EAIS và AI) | phân tích, soát tài liệu, nghiên cứu RAG/AI doanh nghiệp, lịch sử EAIS, khảo sát ánh xạ DB, script đo DB, case tenant |
| `VIEC-DANG-MO-20261123.md` | `~/backup-doi-may-20261118/` | danh sách việc đang mở |
| `agents/` | `~/.agents/rules/`, `~/.agents/knowledge/` | luật chung của chủ máy và bài học kỹ thuật (bản gốc base ở repo agent-environment) |

**Không chép** (dự án khác hoặc tài liệu bảo mật): sigforge, asie, testweb, dew, ghi chú máy cũ có tài liệu pentest.

**Không bao giờ có ở đây:** các tệp `.env`, khoá SSH, thư mục bí mật xuất từ DB (`~/bi-mat-workgpt-20261123/`). Mang các thứ đó sang máy mới bằng scp hoặc USB.

Đường dẫn bên trong các ghi chú vẫn là đường dẫn của máy cũ (`~/application/...`).
