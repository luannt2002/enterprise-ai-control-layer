---
name: lam-ngam-den-khi-done-all
description: "Feedback — chạy ngầm liên tục tới khi xong HẾT phạm vi, tự sang mẻ tiếp, không dừng lại xin phép"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: b7f118ad-9f39-4104-a321-11893505edaf
  modified: 2026-08-12T13:43:03.419Z
---

Khi user đã chốt phạm vi (ví dụ 78 cơ chế của 5 luồng ABMS): **chạy ngầm liên tục cho tới khi xong hết và có test tính năng chứng minh** — tự động phóng mẻ workflow tiếp theo cho phần còn nợ, **không dừng lại báo cáo rồi chờ lệnh**.

**Why:** user đã nói nhiều lần "làm ngầm đi", "đừng hỏi gì nữa", "chưa hoàn thiện ai cho dừng". Dừng ở mốc 60/78 để hỏi bị coi là thiếu tự tin vào code chứ không phải cẩn thận. Việc còn nợ đã liệt kê rõ ràng trong `PHAM-VI-5-LUONG.md` thì cứ thế mà làm.

**How to apply:**
- Sau mỗi mẻ, **đo** phủ so với phạm vi đã chốt → còn nợ thì **phóng mẻ kế ngay**, chỉ báo tiến độ.
- Vẫn ping ~5 phút/lần (user yêu cầu: "đừng im im mãi không biết đang làm hay treo"); ping là **báo tiến độ**, không phải xin phép.
- Chỉ thật sự dừng khi: 100% phạm vi có test tính năng xanh, hoặc gặp việc cần **quyết định sản phẩm** của user (ví dụ có port `custom_report` không).
- Báo cáo phải trung thực: đã đo thì ghi số, chưa làm thì ghi 🔴 — xem [[docs-khong-viet-so-chua-chay]].

Liên quan: [[abms-ranh-gioi-mock-4luong]] · [[khong-tu-mo-rong-pham-vi]] (phạm vi do user chốt; trong phạm vi đó thì làm hết, không tự thu hẹp)
