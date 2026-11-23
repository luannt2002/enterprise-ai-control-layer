---
name: ram-do-cot-available
description: "feedback 16/11 — luật \"dưới 2500MB thì đừng phóng thêm phiên\" đo bằng cột `available` của `free -m`, KHÔNG phải cột `free`"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-16T08:10:00.384Z
---

Ngày 16/11, runner thử nghiệm chờ RAM theo cột `free` (1.622–1.793MB) nên chờ oan, trong khi cột `available` là 6.802MB. Chủ máy nhắc: "ram còn nhiều, check lại đi".

**Why:** cột `free` bỏ qua phần buff/cache thu hồi được (lúc đó khoảng 6,4GB), nên trên box này nó gần như luôn dưới 2.500MB. `available` mới là con số kernel ước tính cấp được cho tiến trình mới.

**How to apply:** trước khi mở thêm phiên claude, đọc `free -m | awk '/^Mem:/{print $7}'` và so với 2.500. Luật này đang chép ở 3 nơi (`~/AGENTS.md:88`, `superpower` mục tài nguyên, `flow-tu-dong`), cả 3 đã sửa ngày 16/11. Khi gộp luật box về một chủ (plan sửa skill 16/11), giữ đúng định nghĩa này. Liên quan [[may-luannt-pc-tran-ram-agent]].
