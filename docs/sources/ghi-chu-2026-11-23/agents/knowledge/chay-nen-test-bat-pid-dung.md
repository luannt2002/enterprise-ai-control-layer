---
name: chay-nen-test-bat-pid-dung
description: "Chạy server/fake upstream nền để test: `cd X && cmd & P=$!` bắt pid SUBSHELL → kill không trúng, tiến trình sót lại; 3 lần sót cổng 23–26/10"
metadata:
  node_type: memory
  type: feedback
  originSessionId: da0affb4-6104-4ec6-a577-fe9b480a17c2
  modified: 2026-10-26T03:12:28.469Z
---

Khi chạy nền một tiến trình để test (server tạm, upstream giả, bản dò), KHÔNG viết `cd X && cmd & P=$!` hay `(cd X && cmd &)`: `&` áp cho cả danh sách `&&` nên `$!` là pid của subshell, `kill $P` không giết `cmd`.

**Why:** 23–26/10 khi test subllm đã để sót 3 tiến trình nghe cổng (subllm-final :18189 chạy 17 phút với `.env` thật, fake upstream :18191, bản dò :18099) — cùng một lỗi. Tiến trình sót còn giữ cổng và có thể đọc credential thật.

**How to apply:**
- `cd X` ở lệnh riêng rồi `cmd & P=$!`, hoặc `(cd X; exec cmd) & P=$!`.
- Sau khi tắt luôn kiểm bằng cổng: `ss -ltnp 'sport = :PORT'`; còn thì lấy pid từ đó mà kill.
- `pgrep -af tên` hay khớp cả chính dòng lệnh bash — kiểm bằng cổng hoặc `pgrep -x`.

Liên quan: [[subllm-live-2610]].
