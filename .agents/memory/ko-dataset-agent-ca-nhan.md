---
name: ko-dataset-agent-ca-nhan
description: "Case Kiều Oanh — mọi tệp chị gửi là MỘT dataset của chị (không phân loại đồ án / PDF / sách); đích là agent cá nhân (vai kiểu Hermes + dataset làm ngữ cảnh + tool/luồng theo nghề), không phải RAG tài liệu"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-05T02:52:24.708Z
---

05/11/2026 chủ dự án sửa (nói "nói lại 1 lần nữa"): tất cả tệp đưa vào là dataset / docs data của chị — đừng phân biệt đồ án hay PDF hay sách, đừng đề xuất "ưu tiên tài liệu của chị hơn sách" hay "giữ/bỏ sách". Dataset dùng làm ngữ cảnh cho vai (role kiểu Hermes) để EAIS làm **agent cá nhân** cho chị. Việc đúng: audit công việc nghề nghiệp thật của chị → hiểu → thêm tool / luồng cho EAIS theo case study.

**Why:** mình đã đóng khung bài toán thành "RAG chỉ tài liệu + phân loại nguồn" (khuyên thứ bậc nguồn, câu hỏi giữ/bỏ sách) trong khi khách muốn trợ lý chuyên gia dùng dataset + kiến thức nghề + công cụ. Bằng chứng sạch (cùng câu): 28/10, 10 câu thật — model + vai 6/10, EAIS 0/10. (16/18 vs 4/53 ngày 05/11 là LƯỢT trên câu khác nhau — đừng trích như cùng câu.)

**How to apply:** khi thiết kế cho tenant KO, xuất phát từ việc nghề của chị (chẩn đoán lỗi màng, chỉnh công thức, tra TDS, tính toán, lên thí nghiệm…) rồi mới chọn tool/luồng; dataset là một khối ngữ cảnh, không gắn hạng theo loại tệp. Vẫn giữ: ACL (ảnh công thức mật chỉ vai chị xem), ghi đúng tác giả / đối tượng (đồ án nhóm khác ≠ đồ án chị), báo mâu thuẫn giữa nguồn — "một dataset" là không xếp hạng theo loại tệp, KHÔNG phải bỏ quyền. Số liệu nghề chung không nguồn: chủ dự án quyết (câu a/b/c ở T-…-0511), không tự quyết. Thứ tự mở năng lực (P7): định tuyến theo loại câu (khuôn cố định) đo trước, Agent / vòng tool chỉ khi khuôn cố định thua. Liên quan [[kieu-oanh-eais-case-2710]], [[eais-ko-tu-lam-theo-khuyen-nghi]].
