---
name: khong-bo-khong-an-tu-quyet
description: "feedback 09/11 — không bỏ tính năng, không ẩn lead/dữ liệu; khi phải đánh đổi thì gắn nhãn/hạ mức chứ không bỏ, tự quyết, đừng hỏi lặp"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 61562eb3-65d7-4e56-b439-7939762b73f4
  modified: 2026-11-09T09:37:39.798Z
---

Chủ dự án (09/11, sigforge/ASIE v0.5): "không bỏ thiếu tính năng, làm hết, không bỏ gì, không ẩn gì" và "hỏi quài mấy cái này nhỉ".

**Why:** sau 4 vòng soát, mỗi lần đánh đổi "lead giả vs giấu lead thật" mình lại hỏi chọn khuôn/tắt tính năng — chủ dự án thấy thừa: nguyên tắc đã rõ (unknown ≠ clean, lead ≠ proof, không giấu).

**How to apply:** khi một bản sửa phải chọn giữa bỏ dữ liệu/tính năng và giữ: luôn GIỮ — lead không chắc thì gắn nhãn + hạ mức (potentially_affected / Info, ghi lý do), không bao giờ bỏ âm thầm; không tắt tính năng để né lỗi. Tự quyết theo nguyên tắc này, không hỏi. Vẫn hỏi: commit/push/phát hành, gọi bên thứ ba mới, xoá dữ liệu — những thứ chỉ chủ dự án quyết. Liên quan [[khuon-bai-toan-truoc-khi-va]] (luật 2 vòng vẫn áp, nhưng khuôn mặc định là "giữ + gắn nhãn") và [[hoi-quyet-dinh-bang-report]].
