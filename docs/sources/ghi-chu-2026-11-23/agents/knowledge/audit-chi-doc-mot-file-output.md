---
name: audit-chi-doc-mot-file-output
description: "Task \"chỉ đọc + đúng 1 file output\" (audit/report): không tạo tệp nháp nào, tự chứng minh repo không bị chạm bằng lệnh, chạy song song tối đa và báo % + ETA khi bị hỏi"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 26e57b06-c964-4cfe-9697-5a0a42a05eb1
  modified: 2026-10-09T09:48:06.976Z
---

Task kiểu audit chỉ-đọc mà brief chỉ định đúng một file output: chỉ được ghi đúng file đó. Không để agent ghi notes/tệp nháp, kể cả trong `/tmp`. Mọi vai đọc/soát trả kết quả qua structured output (journal workflow) và dùng loại agent không có Write/Edit (`Plan`).

**Why:** Ngày 09/10/2026, lúc audit plan51 chat-crm, chủ dự án nổi nóng hỏi "ai cho mày sửa file khác??" khi thấy IDE có nhiều file đổi. Thực tế các file đó là của phiên code chạy song song, nhưng việc agent ghi 31 tệp notes ra `/tmp` làm họ mất niềm tin. Họ cũng hỏi tiến độ liên tục ("sao rồi", "bao nhiêu %", "tăng tốc").

**How to apply:**
- Ngay đầu task, nói rõ file duy nhất sẽ ghi.
- Khi bị hỏi đã sửa file khác chưa, trả bằng lệnh, không trả bằng lời: liệt kê đích Write/Edit trong transcript agent, md5 file nhạy cảm, diff `git status` so với lúc bắt đầu. Chỉ rõ thay đổi nào là của phiên khác.
- Muốn nhanh thì song song tối đa:
  - các mục report viết song song, dùng placeholder `{F:trục:id}`;
  - ghép bằng script tất định, không để agent chép lại;
  - không chờ vòng critic.
- Khi được hỏi tiến độ: trả % (ghi rõ là ước tính), ETA và bước còn lại, gọn trong vài dòng.
- `rm -rf` dọn `/tmp` có thể bị chặn quyền. Không né bằng lệnh khác; báo lại cho user.
- Liên quan: [[khong-tu-mo-rong-pham-vi]], [[lam-ngam-den-khi-done-all]], [[background-gate-empty-is-not-green]].

**Cập nhật 23/11/2026: luật chữ không đủ, phải có cơ chế.** Trong một phiên, 7 lượt agent chỉ-đọc vẫn ghi tệp ngoài tệp kết quả, dù brief có nhắc luật này:
- người soát độc lập tạo `rbcopy/`, `wgcopy/`, `t_*.py`;
- r1 tạo `tables.txt`; r3a và r3d tạo `importers.txt`; r3b tạo `usage.txt`; r3c tạo 2 tệp;
- lượt soát playbook ghi 6 tệp `.pyc` vào **bản chép repo** vì chạy `python3 -I` mà thiếu `-B`.
Agent nào cũng tự báo và tự dọn; không có dữ liệu bị mất. Nhưng chính việc tự dọn đã làm đổi mtime của 2 thư mục trong bản chép.
- Đo 23/11 trên Python 3.12.3: `PYTHONDONTWRITEBYTECODE=1 python3 -I` vẫn ghi 1 tệp `.pyc`, còn `python3 -I -B` ghi 0, vì `-I` bỏ qua mọi biến `PYTHON*`.
- Cơ chế, theo thứ tự ưu tiên:
  1. đưa agent **bản chép dùng-xong-bỏ** thay vì cây thật; cổng soát thì dùng `review_copy.py` của skill `delegating-work`;
  2. chụp vân tay cây thật trước và sau;
  3. brief ghi rõ "không ghi tệp nào, kể cả scratchpad hay `/tmp`; dùng pipe; Python luôn `-I -B`".
- Đề xuất nâng tầng: thêm dòng này vào khuôn brief của skill `delegating-work`, và cân nhắc một hook chặn ghi ngoài đường cho phép cho subagent chỉ-đọc. Cả hai thuộc repo `agent-environment`, đang ở luồng KDC-04, nên chưa làm; xem harvest `~/application/notes/box/harvest/`.
