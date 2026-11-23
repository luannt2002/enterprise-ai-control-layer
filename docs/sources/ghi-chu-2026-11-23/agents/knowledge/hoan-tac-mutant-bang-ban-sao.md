---
name: hoan-tac-mutant-bang-ban-sao
description: "Hoàn tác mutant/thử nghiệm trong worktree có thay đổi chưa commit: chép bản sao trước, KHÔNG dùng git checkout -- <tệp>"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 1ba1a44b-c74c-4a9d-b148-f58af7166a87
  modified: 2026-10-19T17:27:10.143Z
---

Khi cài mutant (kiểm răng test) vào một tệp đang có thay đổi CHƯA commit, hoàn tác bằng cách chép lại bản sao đã lưu trước (`cp -p` sang scratchpad) hoặc sed đảo đúng dòng — KHÔNG `git checkout -- <tệp>`: lệnh đó trả cả tệp về HEAD, xoá luôn bản sửa thật.

**Why:** 20/10 (agent-cli V3, POC P3-a) `git checkout -- internal/agent/agent.go` để gỡ mutant đã xoá luôn bản sửa của agent viết (chưa commit); may còn diff in ra trước đó nên dựng lại được nguyên văn.

**How to apply:** trước mỗi mutant: `cp -p <tệp> <scratchpad>/<tên>.bak`; sau: `cp -p` ngược lại rồi `git diff --stat` so với trước. Ghi luôn câu cấm này vào brief cho agent viết. Liên quan [[do-do-phu-test-bang-dot-bien]], [[tri-dut-diem-khong-fix-tam]].
