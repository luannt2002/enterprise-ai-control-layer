---
name: bao-truoc-moi-ben-thu-ba
description: "Mọi thứ cần bên thứ ba (LLM, embedding, rerank, OCR, API, phần mềm cài thêm) phải báo user trước — nói rõ khi nào cần, cần user cung cấp gì, dữ liệu có ra ngoài không"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-23T06:38:22.764Z
---

User (23/10/2026, dự án EAIS / nhánh RAG): "tất cả cái cần bên thứ 3 thì phải nói tôi biết — rerank, model LLM, embedding hay gì đó".

**Why:** bên thứ ba kéo theo chi phí, khoá API, và gửi dữ liệu nội bộ ra ngoài — quyết định của user, không phải của agent.
**How to apply:** trước khi đề xuất / dùng bất kỳ dịch vụ, model, API, phần mềm cài thêm hay thư viện mới: nêu rõ (1) dùng cho gì, (2) đã có bằng chứng cần chưa, (3) phương án API hay chạy trên máy, (4) user phải cung cấp / quyết gì (khoá, ngân sách, máy), (5) dữ liệu có ra ngoài không. Với EAIS, bảng sống ở `docs/viec/2-tra-quy-trinh/BEN-THU-BA.md` (nhánh rag/0-viec) — cập nhật bảng đó khi có món mới. Liên quan [[eais-rag-nhanh-s7-2310]] [[khong-commit-khi-chua-cho-phep]].
