---
name: background-gate-empty-is-not-green
description: "Lệnh chạy nền dùng đường dẫn tuyệt đối; cổng \"đối chiếu test theo tên\" phải kiểm danh sách KHÔNG rỗng, không chỉ fails=0"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 7c097603-f778-4cbd-b100-fedec48f1034
  modified: 2026-10-09T04:27:57.420Z
---

Lệnh Bash chạy nền (run_in_background) có thể chạy ở thư mục khác phiên → `scripts/lib.sh` không tìm thấy, build rc=127, vậy mà dòng cuối "fails: 0" vẫn in ra vì danh sách tên test rỗng (xanh giả). Đã dính 09/10/2026 ở chat-crm (lát SYNC-01).

**Why:** cổng chỉ đếm fail thì "không chạy gì" cũng ra 0 — đúng họ cổng giả "im lặng bị đọc là ĐẠT".

**How to apply:** lệnh nền luôn `cd` bằng đường dẫn tuyệt đối + `|| exit`, in `pwd` và `build rc`; cổng so test theo tên phải in số tên (phải > 0, khớp baseline) trước khi đọc fails=0. Liên quan [[tri-dut-diem-khong-fix-tam]].
