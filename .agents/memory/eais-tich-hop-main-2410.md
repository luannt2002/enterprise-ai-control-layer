---
name: eais-tich-hop-main-2410
description: "EAIS 24/10 tối — mọi nhánh (22/22) đã gộp về main 3f1bf7e theo D-RAG-05; cách gộp, nợ mang theo, việc còn mở, bộ giữ lại chưa chạy"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-24T06:31:11.335Z
---

Chủ dự án ra lệnh "merge hết về main, main là đồng bộ mới nhất" (D-RAG-05, 24/10 tối) ⇒ main `3f1bf7e` chứa cả 22 nhánh: 7 gộp nội dung (5a v5, vết S8–S10, S4 vòng sửa ĐÃ KHOÁ, lead nợ S4, mã 0a, giấy 0a giữ khoá vòng 6 + nháp vòng 7 ở `nhap-vong-7/`, RAG), 13 ghi nhận `-s ours` (đã vào main theo patch-id / bị bản sau thay). Báo cáo: `docs/bao-cao/2026-10-24-tich-hop-main.md`.

Nợ mang theo vào main: S4CS-02 (hồi quy S1 của vòng sửa S4 — 7 câu trả số không nhãn), S4CS-01/03/04; R-01 chết khoá PG của mã 0a; vết S8–S10 chờ soát vòng 2; 5a vòng 5 chờ soát. **H6 và bộ ca 0a CHƯA chạy** (dùng một lần — chờ chủ dự án). Migration tiếp theo **0010** (0a đổi 0006 → 0009).

Đo trên main: 2398 test theo tên 0 đỏ; winreport 117/117, H1 96, H3 122, H4 109 (bộ đã công bố), 0 xanh → đỏ; smoke 21/21.

**Why:** gộp hết theo lệnh nhưng không phá luật dùng-một-lần của bộ giữ lại và không gộp nội dung cũ đè mã mới.
**How to apply:** trước khi gộp nhánh: gộp khô vào main trước/sau để tách xung đột có sẵn; nhánh đã vào / bị thay ⇒ `-s ours`; sau gộp phải soát giao nhau (lần này bắt 1 P1 + 6 P2: "mấy" của S4 × chốt lượng RAG, vết lối ra tri thức); script dùng chung ở `scripts/cong/`, cách làm ở `docs/viec/2-tra-quy-trinh/CACH-LAM-PHIEN-RAG.md`. Liên quan [[eais-jev-s4-cham-doan-2410]], [[eais-rag-nhanh-s7-2310]].
