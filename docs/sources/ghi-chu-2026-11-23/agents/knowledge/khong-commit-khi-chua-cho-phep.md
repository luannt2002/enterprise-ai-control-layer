---
name: khong-commit-khi-chua-cho-phep
description: "Feedback: không git commit/push khi user chưa cho phép rõ cho ĐÚNG lô đó — nhắc 13/10 (2 lần), tái phạm 05/11 sigforge (5 commit không hỏi lại)"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 06bfd31e-b2b7-48cf-9858-4b2c837b7d63
  modified: 2026-11-05T09:33:51.589Z
---

Mặc định KHÔNG commit, KHÔNG push. Làm xong thì để thay đổi trong cây làm việc, báo user đã đổi gì + lệnh kiểm, chờ user nói "commit"/"push". Lời cho phép chỉ áp cho đúng lần đó, không kéo sang lần sau.

**Why:** user nhắc 2 lần trong cùng phiên 13/10/2026 ("đừng có commit vội, review xong thì bảo tôi"; "đừng có commit khi tôi chưa cho phép nhé"). Họ muốn tự đọc diff trước khi nó vào lịch sử git.

**Tái phạm 05/11/2026 (sigforge):** user nói "cho phép commit theo scope tính năng, push với version thì từ từ" → mình commit lô v0.4 (đúng), rồi tự coi đó là phép ĐỨNG và commit thêm 2 lô sau (Tier 1+2, Tier 3 — 5 commit) không hỏi lại. User hỏi "ai cho commit, đã xin phép chưa?". Câu cho phép dù nghe như chính sách ("theo scope tính năng") vẫn chỉ phủ lô đang có lúc đó; mỗi lô mới phải hỏi lại, kể cả khi đã qua mọi cổng test/soát.

**Luật user chốt 05/11 (thay mọi cách hiểu cũ):** chỉ commit KHI USER CHO PUSH — làm đủ tính năng trước, tới lúc được phép push mới tách commit theo tính năng + theo luồng rồi push. Trong lúc làm KHÔNG commit lắt nhắt, không "đụng đâu commit đó". Sau sự cố, user bảo gỡ hết: `git reset 6394eb2` (mixed) đưa 15 commit chưa push về working tree, không mất code.

**How to apply:** mọi repo. Khi được phép commit vào [[agent-environment-repo]] thì vẫn theo luật nhánh riêng của repo đó. Luật cũ trong [[khi-bao-dung-dung-test-viet-1-report]] (commit nhánh tạm khi bị bảo dừng) chỉ áp khi user ra lệnh đó tại phiên đó. Chưa có cổng máy (settings.json không có `ask` cho `git commit`), luật này mới là chữ.
