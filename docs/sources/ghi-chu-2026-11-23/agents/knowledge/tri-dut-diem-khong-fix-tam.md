---
name: tri-dut-diem-khong-fix-tam
description: "Luật vận hành chốt 21/08 — cấm fix tạm, không tin agent, tự động có kiểm soát, token không phải ràng buộc"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: b7f118ad-9f39-4104-a321-11893505edaf
  modified: 2026-08-21T01:42:04.160Z
---

Chủ dự án chốt bốn luật vận hành (đã ghi vào `labs_crm/CLAUDE.md` §0′, bản đầy đủ ở đó):

1. **Trị dứt điểm, cấm fix tạm.** "Làm đến đâu là done đến đó." Một việc chỉ xong khi đủ bốn thứ: vá ở
   tầng rẻ nhất khiến lớp lỗi không sinh lại được · có bài test sẽ đỏ nếu thiếu bản vá · **kiểm răng hai
   chiều kèm output THẬT** (phá ⇒ đỏ, khôi phục ⇒ xanh) · chạy lại module không hồi quy. Phạm vi phình
   ra thì làm hết hoặc dừng và nói rõ — cấm làm một nửa rồi báo xong.
2. **Không tin agent.** Agent chỉ đề xuất; phải tự đo lại trước khi gộp. Báo cáo không có output thật =
   chưa chứng minh.
3. **Tự động nhưng có kiểm soát.** Họ *chỉ debug khi đã done all*, nên không bắt lỗi giữa chừng hộ mình
   được. Chạy song song nhiều agent nhưng mọi thứ gộp vào main phải qua tay mình xác minh; agent **ghi**
   phải ở worktree riêng + Postgres riêng.
4. **Token không phải ràng buộc, chất lượng mới là.** Cấm viện lý do ngắn gọn để bỏ bước đo, bỏ kiểm
   răng, hay đoán API thay vì đọc. Đích là expert solution cho đúng bối cảnh, mọi đánh đổi viết tường minh.

**Why:** ngày 20/08 trả giá thật cho cả bốn — một cú `git add -A` trên cây dùng chung ship chốt bảo mật
FLS **đã bị comment** lên HEAD, sửa được nhờ *may* chứ không nhờ test; hai agent pop nhầm `git stash` của
nhau; và hai khẳng định của agent hoá ra sai khi đo lại ("sales không có cổng quyền" — cổng có thật, 14
lời gọi).

**How to apply:** trước khi gộp bất cứ thứ gì, đọc *bằng chứng* chứ không đọc *kết luận*, tự chạy lại
phép đo, và hỏi "nếu điều này sai thì sai ở đâu". Cấm `git add -A`, `git commit -a`, `git stash` trong
kho này. Liên quan: [[docs-khong-viet-so-chua-chay]] · [[lam-ngam-den-khi-done-all]] ·
[[code-read-base-patterns-first]]
