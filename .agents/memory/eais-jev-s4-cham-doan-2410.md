---
name: eais-jev-s4-cham-doan-2410
description: "Thí nghiệm model quyết định có kiểu (Jev) ở S4 và chấm đoạn RAG 24/10 — kết quả, nhánh, bộ độc lập, phát hiện lỗi cấu hình vai, khoá ở .env"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-24T04:55:46.186Z
---

Nhánh `rag/1-quyet-dinh` (đỉnh e923517, đã push; main = 5ea3ae3 = gộp RAG D-RAG-01 cùng ngày). Báo cáo đủ (được nêu tên hãng, NGOÀI repo): `~/application/notes/eais/z-luannt-eais-jev-audit-2410.md`; trong repo chỉ gọi theo vai (giao thức `typed_questions`, `EAIS_DECIDE_*`) — xem [[khong-hard-code-nha-cung-cap]].

Kết quả bộ độc lập `z-luannt-eais-case-study/bo-s4-moi/bo.yaml` (64 câu, soạn mù, sha256 f4b1d9e3…, đã DÙNG MỘT LẦN — lần sau cần bộ MỚI):
- S4 (policy phủ vai): B0 4 · B1 dò chỉ mục 23 · B2/B3 Jev 24 · B4 25 /30 ⇒ Jev không qua cổng −30% lỗi ⇒ NO_JEV_NOW ở S4.
- Chấm đoạn: thay rerank THUA (27 vs 31) ⇒ bác bỏ; bổ sung chặn 8/8 lọt của đường từ khoá nhưng loại oan 6 đoạn — cả 6 là câu hai ý ⇒ vòng 2: chấm theo phần tri thức, chế độ bóng.
- Bộ phát triển đánh lừa: C trông thắng ở dev, thua ở bộ độc lập.

**Phát hiện đắt nhất:** pack policy 5 vai, ACL kho tri thức 16 vai ⇒ 12 vai không có documents.read; số "7/92 tới S8" cũ trộn lỗi vai với lỗi S4 (D-RAG-02, D-RAG-03 chờ chủ dự án).

**Why:** chủ dự án muốn "chỉ học cái hay, bỏ cái dở" của Jev và đã cấp khoá để thử trong ngày.
**How to apply:** đừng tích hợp Jev vào app khi chưa có bộ mới thắng B1; khoá: `.env` có TYPESAFE_API_KEY (EAIS_DECIDE_API_KEY tham chiếu nó), embedding/rerank dùng khoá thứ 4 trong 5 khoá được cấp (4 khoá kia hết số dư), Google key mới thay, cũ giữ ở _CU. Người dùng hay dán khoá vào chat — ghi vào .env, không lặp lại giá trị, nhắc đổi khoá.
