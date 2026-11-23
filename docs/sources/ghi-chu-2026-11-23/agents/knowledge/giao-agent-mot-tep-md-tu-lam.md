---
name: giao-agent-mot-tep-md-tu-lam
description: feedback — giao việc cho agent/hệ khác (EAIS…) bằng MỘT tệp md tự chứa để nó tự làm; không dựng sẵn kết quả hộ
metadata:
  node_type: memory
  type: feedback
  originSessionId: db24c346-83f9-4be3-bc5f-39d824202952
  modified: 2026-10-28T02:11:54.632Z
---

Khi giao việc cho agent của hệ khác (ví dụ agent EAIS dựng kho cho tenant), viết **một tệp md lớn, tự chứa** (bối cảnh + dữ liệu + research + tiêu chí xong + ràng buộc) để agent đó **tự** chuẩn hoá/nạp/đo. Không tự dựng sẵn thư mục kết quả (kho `docs/*.md`, pack…) thay nó; không tách thành nhiều tệp phải đọc chéo.

**Why:** 27/10/2026, đang dựng sẵn `kho/` ingest-ready cho EAIS thì chủ dự án chặn: "không có đưa thẳng, 1 file md cho eais agent nó tự làm".
**How to apply:** gom mọi phần vào 1 tệp (ghép bằng script, kiểm không mất dòng); tệp câu hỏi cho NGƯỜI (không phải cho agent) được để riêng. Dữ liệu gốc (ảnh, tệp) để cạnh tệp. Liên quan [[kieu-oanh-eais-case-2710]].
