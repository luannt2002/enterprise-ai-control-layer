---
name: han-che-subagent-lam-truc-tiep
description: "Feedback 12/11 — hạn chế subagent, việc vừa sức thì điều phối tự làm trực tiếp (đọc, sửa, test, đo)"
metadata:
  node_type: memory
  type: feedback
  originSessionId: f23e1abe-da1f-4836-9593-6eafd280288e
  modified: 2026-11-16T08:53:59.829Z
---

Chủ dự án (12/11/2026, planport): "hạn chế dùng sub agent → làm trực tiếp". Sau một đợt dùng 3 agent liên tiếp (phân tích chỉ-đọc không đo được gì, người viết code, người soát) cho một bản sửa ~55 dòng code.

**Why:** agent tốn thời gian chờ + token, và lần đó agent Plan trả về toàn "Mới nghi" — điều phối vẫn phải tự đo lại. Với việc nhỏ, tự làm nhanh và chắc hơn. **Đính chính 16/11:** Plan **có** chạy được lệnh Bash (phép thử 16/11: 2–4 lệnh mỗi lượt, 4/4 lượt); điểm yếu thật của Plan là không nạp CLAUDE.md nên không theo khuôn luật nhà. Người soát dùng agent `reviewer`, không dùng Plan.

**How to apply:** việc vừa sức (vài tệp, < vài trăm dòng) → tự đọc, tự sửa, tự test/đo, tự chạy đột biến. Vẫn giữ luật "soát ≠ làm" của [[cham-2-lop-dat-khong-dat]] ở mức tối thiểu: tối đa MỘT phiên soát độc lập ở cổng cuối trước khi đưa vào repo/commit, không dùng agent cho phân tích/viết code khi tự làm được. Luật này đã chuyển lên `~/.claude/rules/personal.md` (16/11); cách chọn chỗ chạy việc ở skill `delegating-work`.
