---
name: khong-lam-trong-worktree-rieng-sua-thang-cay-chinh
description: User ghét việc sửa code trong worktree tách riêng vì không thấy diff để review; muốn sửa thẳng cây chính
metadata:
  node_type: memory
  type: feedback
  originSessionId: 69462d97-b529-4f1a-822e-5eb84638f2f8
  modified: 2026-10-16T04:40:22.111Z
---

Khi sửa code (kể cả khi giao subagent), sửa THẲNG trong cây làm việc chính để user thấy `git diff` trong IDE và review được. Không dựng worktree riêng rồi báo "nằm ở nhánh/đường dẫn X".

**Why:** 16/10/2026, user phàn nàn: worktree "không changes code trực tiếp mà tách riêng… không review gì được hết". F2 + sửa tóm tắt đã làm trong worktree nên user không thấy gì trong IDE.

**How to apply:** Mặc định sửa trong cây chính bằng đoạn sửa nhỏ (Edit), nhưng KHÔNG đè tệp phiên khác đang sửa dở: đọc `git status`/mtime trước, chỉ chạm đúng vùng mình cần. Subagent ghi code thì cho chạy cây chính và giao-nhau-0 tệp với việc khác (đo trước), thay vì `isolation: worktree`. Luật "agent ghi phải ở worktree riêng" trong [[tri-dut-diem-khong-fix-tam]] chỉ còn dùng khi nhiều agent GHI SONG SONG chung tệp. Vẫn không commit khi chưa được phép ([[khong-commit-khi-chua-cho-phep]]).
