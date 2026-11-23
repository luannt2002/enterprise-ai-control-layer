---
name: tu-chung-minh-bang-test-khong-hoi-chon
description: "feedback 16/11 — quyết định thiết kế quy trình/skill/agent: user KHÔNG chọn; tự quyết bằng tài liệu chính thức + paper + phép thử tự chạy (đỏ→xanh), rồi báo kết quả"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-16T08:10:10.187Z
---

Chủ máy (16/11, lúc mình hỏi chọn giữa 3 điểm lệch của skill `delegating-work`): "tôi sẽ không chọn … phải đọc thêm tài liệu docs … viết skill và tự test … tôi sẽ không quyết, phải tự chứng minh bằng test và bằng tài liệu research paper".

**Why:** hỏi "bạn chọn A hay B" về quy trình/skill là đẩy việc phán đoán về cho chủ máy; chủ máy muốn quyết định đi kèm bằng chứng tái lập được, không phải ý kiến.

**How to apply:** với câu hỏi thiết kế (skill nói gì, agent nào, luật nhà sửa ra sao, ngưỡng nào):
1. đọc tài liệu chính thức + paper;
2. dựng phép thử có nhánh đỏ (không có thay đổi) và nhánh xanh (có thay đổi), cùng prompt, cùng điều kiện;
3. chấm theo tiêu chí viết TRƯỚC khi chạy;
4. quyết theo kết quả, ghi rõ n nhỏ là bằng chứng mỏng;
5. báo lại.

Báo cáo cuối **không để mục "Mới nghi"** (chủ máy, 16/11: "không có nghi, mọi việc đều khẳng định + có bằng chứng rõ ràng, không đoán"). Điểm nào chưa rõ thì dựng phép thử cho tới khi rõ; không thử được thì ghi "ngoài phạm vi" kèm lý do cụ thể. Không hỏi chọn. Vẫn phải hỏi: commit/push/phát hành, xoá dữ liệu, gọi bên thứ ba mới (chỉ chủ dự án quyết). Liên quan [[khong-bo-khong-an-tu-quyet]], [[khuon-bai-toan-truoc-khi-va]], [[hoi-quyet-dinh-bang-report]].

**Lặp lại 17/11 (sigforge), mở rộng phạm vi:** chủ dự án được hỏi chọn khuôn bảo mật A/B/C, trả lời "phải review kỹ" rồi "phân tích rõ nguyên nhân + tìm solution fix đi, đừng hỏi". Luật áp cả cho **lựa chọn kỹ thuật, bảo mật trong dự án** (kể cả đổi hành vi nhỏ có đánh đổi), không chỉ quy trình/skill: tự audit lớp lỗi, đo bằng probe, chọn giải pháp giữ tính năng ([[khong-bo-khong-an-tu-quyet]]), ghi lý do vào báo cáo, rồi làm. (Gộp từ memory do phiên 61562eb3 ghi nhầm vào thư mục chứa `~/application`.)
