---
name: eais-rag-gia-tri-2610
description: "EAIS 26/10 — rút giá trị RAG v1/v2 nội bộ vào EAIS (patch v5, 40 tệp) đã ÁP vào repo chính nhưng CHƯA commit; bộ giữ lại holdout-2610 đã dùng hết (21→30→32/60); D-RAG-03/06 (mã cũ D-RAG-04 trùng, đổi 26/10); nợ biết im"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-10-26T05:58:06.821Z
---

26/10/2026: chủ dự án "rút hết giá trị … về eais + case study rag … nối vào cái real thật" ⇒ patch v5 (sha256 ef39b98e…, 40 tệp) ÁP vào
`~/application/opensource/enterprise-ai-control-layer` trên c4f6f6e, CHƯA commit (chờ lời cho phép). Cây tích hợp: `~/application/opensource/eais-wt/tich-hop`
(+ worktree base, a-rag, b-pipeline, c-app, do4; DB thử eais_base/eais_a/b/c trong container eais-pg).

Đã có: biết im bỏ chữ chung, câu dẫn ":" mang bảng, khử trùng, cổng nạp giữ câu lệnh nhắm trợ lý (chỉ bản có phiên bản), lọc đoạn sai thuộc tính,
câu nhiều ý, mốc thời gian (đứng đầu câu người hỏi + câu giao nói mốc), dò kho theo pack có MinCover 0.5, lớp viết lại câu hỏi bằng model
(D-RAG-06: chỉ pack bật knowledge_fallback, kiểu Rewriter hẹp, cổng TestKhongCoDuongGoiModelThat soát theo import), `eais gaps`, bộ đo tách hạ tầng.
Soát độc lập 4 vòng → DAT. Cổng v5: 2.530 test, 0 fail, so tên/thân xanh.

Số: thăm dò 16→23/26 · bộ phát triển Thông tư 09/2020 37→60/80 (câu bẫy 11→5/11) · bộ giữ lại 21 (main) → 30 (luật) → 32/60 (luật + model, 10 lời gọi).
Kết quả + nợ: `~/application/notes/eais/z-luannt-eais-plan-rag-crm-2610.md` §10. Bộ đo ngoài repo: `~/application/notes/eais/z-luannt-eais-case-tt09/` (sổ đăng ký, kết quả), `~/application/notes/eais/z-luannt-eais-tham-do-2610/` (thăm dò, trình chạy bộ giữ lại).

**Why:** biết im vẫn là tầng yếu nhất (8/15 câu "không có" bị trả lời) — bước kế: kiểm "đoạn có TRẢ LỜI câu hỏi không".
**How to apply:** bộ giữ lại holdout-2610 ĐÃ DÙNG (PA-0/1/2, điều phối đã thấy câu trượt) — KHÔNG chạy lại làm bằng chứng; cần bộ giữ lại MỚI do agent khác soạn.
Proxy model cục bộ 127.0.0.1:18080 (gpt-6-luna dùng được 26/10; claude-* qua proxy đang 429) — tên model / endpoint chỉ ở biến môi trường, không vào repo.
Liên quan [[eais-vnext-audit-2410]], [[rag-4-nguon-audit-2210]], [[khong-commit-khi-chua-cho-phep]].
**Đính chính 26/10 (audit):** v5 làm construction H1 96→95, H3 122→121, H4 109→108 (luật "từ chung" + tách câu nhiều ý không theo cờ pack); cổng 2.530 test KHÔNG bắt vì không test nào chấm H1/H3/H4 — trước khi gộp bất kỳ thay đổi RAG/pipeline nào phải chạy winreport (scripts/cong/win-so.sh, chỉ đường bộ nhớ nếu DB dùng chung) so với mốc.
**Audit theo tính năng 26/10:** `~/application/notes/eais/z-luannt-eais-audit-tinh-nang-2610.md` (một tệp: bảng tính năng, 7 lỗi trả-sai-tự-tin ✔ĐO, RAG chấm điểm / RAG-0..8 / RC-0..6, giá trị 6 nguồn đã/chưa rút, đề xuất dọn tệp — CHƯA dọn). Server dev :18181 (PID trong eais-wt/run/serve.pid) đang chạy do phiên này bật.
