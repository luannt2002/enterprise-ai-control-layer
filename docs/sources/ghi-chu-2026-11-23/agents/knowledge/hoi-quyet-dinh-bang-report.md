---
name: hoi-quyet-dinh-bang-report
description: "feedback 03–04/11 — cần user quyết: hỏi TỪNG câu một (một câu mỗi lượt), nói rõ ngữ cảnh + phương án + hệ quả + gợi ý của mình; không dồn danh sách, không câu chọn nhanh thiếu bối cảnh"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-04T07:26:07.439Z
---

Khi cần user (chủ dự án) quyết: hỏi **mỗi lượt đúng MỘT câu**, trong tin nhắn chat, gồm: ngữ cảnh (chuyện gì, vì sao giờ phải quyết, bằng chứng đo được) · các phương án + hệ quả (chi phí, rủi ro, ảnh hưởng khách) · **gợi ý của mình + lý do** · đúng câu user cần trả lời. Còn nhiều câu thì nói "còn N câu, sẽ hỏi lần lượt" rồi chờ trả lời mới hỏi câu sau. Report dài (tệp) chỉ khi quyết định cần nhiều bằng chứng; vẫn hỏi từng câu.

**Why:** 03/11 hỏi 3 quyết định bằng câu chọn nhanh (AskUserQuestion) → "chưa rõ? viết report để hỏi, cấm hỏi như này". 04/11 sau khi mình dồn 5–7 quyết định vào một danh sách cuối tin nhắn → "cái gì cần hỏi tôi thì hỏi từng câu, nói rõ ngữ cảnh và nên gợi ý như nào".

**How to apply:** không dùng AskUserQuestion cho quyết định sản phẩm / kiến trúc; không liệt kê nhiều quyết định treo trong một tin; ưu tiên câu gấp nhất trước (an toàn dữ liệu khách > bot thật hỏng > kỹ thuật). Vẫn làm tiếp phần không phụ thuộc câu hỏi. Liên quan [[tu-kiem-truoc-khi-hoi]].
