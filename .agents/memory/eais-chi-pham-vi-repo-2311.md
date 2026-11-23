---
name: eais-chi-pham-vi-repo-2311
description: "Feedback 23/11 — phiên ở repo EAIS chỉ làm và chỉ báo cáo trong repo này; EAIS tự đứng với DB lab_chat, không sang đọc hay báo trạng thái chat-crm, workgpt"
metadata:
  type: feedback
---

Chủ dự án nói ngày 23/11/2026: "đúng scope của dự án này thôi nhé". Câu này đến sau khi báo cáo đổi máy của mình có kèm "chat-crm còn 2 thay đổi chưa commit", và mình đã `cd` sang chat-crm để chạy `git status`.

Bối cảnh: từ 23/11, EAIS tự đứng.
- Schema chat-crm đã được fork vào `tenants/chat-commerce/lab/schema/`.
- Dữ liệu workgpt đã chuyển vào DB `lab_chat`; bản dump ở `tenants/chat-commerce/real/db/`.
- Chủ dự án đã quyết "quên 2 dự án kia".

**Why:** việc ngoài repo làm loãng báo cáo và kéo phiên ra khỏi mạch chính.

**How to apply:**
- Mọi lệnh, đọc, ghi và báo cáo chỉ diễn ra trong `opensource/enterprise-ai-control-layer`. Không `cd` sang repo khác, kể cả để chạy lệnh chỉ đọc.
- Báo cáo đồng bộ hoặc đổi máy chỉ liệt kê thứ phục vụ repo EAIS: `.env` trong repo, khoá SSH để clone repo này. Không nhắc trạng thái chat-crm hay workgpt.
- Chỉ lấy dữ kiện từ repo khác khi chủ dự án giao đích danh.

Liên quan:
- [[chat-crm-cam-sua-ma]]: luật 28/10 chỉ cấm sửa; luật này siết thêm, không sang đọc khi chưa được giao.
- [[eais-chi-lam-lo-khong-lac-de]].
