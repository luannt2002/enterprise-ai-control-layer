---
name: eais-audit-0511-trang-thai
description: "Trạng thái 05/11 khi chuyển sang giai đoạn AUDIT EAIS — tiến trình đã dừng hết, tệp hiểu EAIS + learning-with ở đâu, việc còn treo"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-05T09:43:09.540Z
---

05/11/2026 chủ dự án: tạm gác case Kiều Oanh, "giai đoạn audit", dừng hết tiến trình để trả RAM.

- **Đã dừng 15:58:** chat-crm API 18081, cầu 18190, EAIS 18580 (bot thật) + 18581/18583/18584/18585, subllm 18080; `docker stop` eais-pg, chat-crm-lite-pg, MinIO, Redpanda (volume đĩa, dữ liệu còn; eais-pg `unless-stopped` không tự bật). Bot Zalo của khách TẮT. Bật lại: `eais-wt/bin/bat-lai.sh` (dựng từ w-prov bẩn — cảnh báo).
- **Tệp hiểu EAIS** (tính tới main `f24c0e9`, origin `c4f6f6e`, 24 commit chưa push, 46 dòng `KO-xx` ⇒ chặn push): `notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md` (lịch sử + §9 toàn bộ luồng; soát ĐẠT) + `…-ban-do-module-0511.md` (41 package, 17,5 % dòng Go đọc từng dòng) + kiểm kê `…-audit-tinh-nang-E-kiem-ke-0511.md` (soát ĐẠT) + thước chấm 24 câu `…-audit-tinh-nang-M-mindset-0511.md`.
- **Tệp hiểu learning-with** (tính tới `19b49fe`): `notes/learning-with/z-luannt-learning-with-hieu-toan-bo-0511.md` (soát ĐẠT).
- **Tệp hiểu thứ 3** (video Quân IT "tử huyệt LLM" + báo cáo research 19.760 dòng (94 % khuôn) + lab zip + phần AI/mindset OmniHub + §12 đào sâu 7 chủ đề): `notes/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md` — CHƯA soát độc lập (user cấm subagent lúc đó). Repo omnihub đã clone 05/11 tối (xem [[omnihub-repo]]); §13 đính chính: repo chốt 3 mindset QIT/LT/TD, Phạm Hiếu chỉ có trong bản ChatGPT ⇒ bỏ đề xuất mindset thứ 4. §14 case study tự-ưu-ái (arXiv 2404.13076 + Chen 2025 + Chae EMNLP 2026): đo 76 lượt soát của phiên ⇒ 14 người chấm có quyền ghi (general-purpose, gồm 4 lượt chấm A/B KO), 9 prompt kèm lý lẽ người làm, 0 khác họ model; đề xuất khuôn soát mù (Plan, không lý lẽ, ghi họ model, đo bằng lỗi cài) CHỜ quyết. Đề xuất dọn (§10) chưa làm. Chạy mã zip tải về bị classifier chặn — không lách.
- **Mục lục + luồng mindset hợp nhất** cho 3 tệp: `notes/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md` (5 câu hỏi Q1–Q5 × 8 bước × 9 luật; 67 link đã kiểm khớp đề mục).
- **Audit roadmap + tích hợp** `notes/eais/z-luannt-eais-audit-roadmap-tich-hop-0511.md`: 8 chủ đề có đủ ở mindset (CLAUDE.md P2/§14/§18/§19/§23/§30), mã mạnh 3 (tool C0–C7, truy hồi, vết) / một phần 2 (định tuyến theo luật+vai, compute chỉ đếm token) / giấy 3 (agentic RAG-8, train, judge); 24 câu: ĐẠT 11 · KHÔNG 12 · chưa chấm 1 (câu 21); STATUS.md dừng 25/10; đề xuất "một lò ba tầng" + Giai đoạn 0; CHỜ chủ dự án chọn A/B/C (khuyến nghị B = đúng ADR-0013).
- **Treo:** chạy 221 test cần PG (đề xuất a = Postgres dùng-một-lần, chờ user); bản audit tính năng EAIS chấm bằng 24 câu (chưa viết); skill `w-prov/.claude/skills/khuon-bai-toan` chưa commit; learning-with 5 tệp sửa chưa commit.

**Why:** sau /compact cần biết ngay cái gì đang tắt, tệp nào là nguồn hiểu, việc nào chờ quyết.
**How to apply:** đừng bật lại dịch vụ khi chưa được bảo; đọc 2 tệp hiểu trước khi audit tiếp. Liên quan [[khuon-bai-toan-truoc-khi-va]], [[learning-with-repo]], [[kieu-oanh-eais-case-2710]].
