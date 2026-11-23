---
name: eais-audit-3010
description: Audit toàn dự án EAIS 30/10/2026 (4 agent + phản biện chéo) và audit use case R&D sơn cho tenant chị Kiều Oanh — nơi để báo cáo, kết luận chính, việc chờ quyết
metadata:
  type: project
---

Hai audit ngày 30/10/2026 (chủ dự án yêu cầu multi agent):

- **Toàn dự án EAIS** (mốc HEAD `ed3f14a`): `docs/audit/EAIS-AUDIT-2026-10-30.md` trong repo (CHƯA commit). Bằng chứng từng agent ở `scratchpad/audit-eais/` (/tmp, mất khi khởi động lại). Kết luận: trước MVP (cổng 0/5, thi công ước ~37 %); đường găng MVP đứng từ 24/10, sức làm dồn vào bot tài liệu qua cầu chat; P0 = PG sống trên container dev (tmpfs, trust, chung DB test, sát trần RAM); P1 = serve chỉ -dev, cầu hỏi model cả khi EAIS chưa tra kho + không vết + phòng llm không chặn bí mật, không hãm chi phí, dịch vụ sống mồ côi trong cgroup phiên VS Code; 20 commit chưa push mang mã việc là chữ viết tắt tên khách.
- **Use case R&D sơn** (32 tài liệu chị cấp): `notes/eais/z-luannt-eais-case-kieu-oanh/audit-uc-2026-10-30/AUDIT-USE-CASE-RD-SON.md`. Kết luận: KHÔNG đổ sách vào RAG từ khoá (câu Việt không với tới sách Anh; PDF 2 cột cắt hỏng ở `data/ingestion/readers.go:30`); phương án E' — lời dặn nghề + checklist + bảng TDS có cấu trúc + ghi chú tri thức tiếng Việt có trang (sau cổng pháp lý, chị duyệt); TDS mới là của đồ án GỖ, thiếu TDS công thức kim loại; ảnh TDS PA-4855 ghi MFFT 34 ℃ (không phải Tg) — kho / khoá chấm đang sai.
- Sao lưu DB tenant thật: `GÓI/sao-luu-db/eais_ko-20261030-1021.dump` (1 lần, chưa có lịch).

**Why:** phiên sau cần biết trạng thái đã đo và các quyết định còn chờ, không audit lại.
**How to apply:** trước khi làm tiếp EAIS / bot chị Oanh, đọc §1 + §8 của hai báo cáo; các việc chờ chủ dự án quyết nằm ở §8. Liên quan [[cau-zalo-chatbridge-2610]], [[repo-cong-khai-che-ten-rieng]], [[eais-rag-gia-tri-2610]].
