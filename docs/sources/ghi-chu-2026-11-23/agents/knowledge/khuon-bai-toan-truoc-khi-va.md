---
name: khuon-bai-toan-truoc-khi-va
description: "Feedback 05/11 — cấm vá trong khuôn sai; nhận case phải có phiếu (việc khách → loại case → năng lực → hệ có chưa), mọi A/B có nhánh nền đơn giản nhất + ĐẠT theo đường, chốt dừng 2 bước không tăng ⇒ xét lại khuôn"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-05T03:02:50.779Z
---

Chủ dự án yêu cầu 05/11 ("viết lại skill local và claude code và luồng… cấm bị như này nữa") sau khi case Kiều Oanh vướng 9 ngày: mình ép nhu cầu **trợ lý chuyên gia** vào khuôn **tra tài liệu chỉ-bằng-chứng** của EAIS, vá S4/S6/S2/S9/bước 10 trong khuôn. Soát độc lập 05/11 sửa mình: tín hiệu có từ **28/10** (cùng 10 câu thật: model + vai 6/10, EAIS 0/10); mình biết, chọn "lai ở cầu" (đường tốt đặt ngoài hệ) rồi vá lõi tiếp; 3 bản xét lại khuôn (H 03/11, L 04/11, T 05/11) vẫn không dừng chuỗi vá. Bản W 5 (sau 4 vòng soát KHONG-DAT cùng lớp "đọc nguồn chưa đủ"): chỉ giữ sự kiện đã đối chiếu. Gốc: G1 lời giải đã quyết (D-RAG-08 đường 2, 26/10; khách trả lời gián tiếp 28/10 "muốn ý kiến chuyên môn"; chủ dự án duyệt lai có nhãn 28–29/10) được làm ở CẦU, không hạn, không đưa về EAIS — cầu mọc thành "bộ não thứ hai"; G2 lộ trình L của mình đặt việc đưa về EAIS ở bước 10 sau tinh chỉnh + luật số do mình đề xuất; G3 A/B 03–05/11 không cùng câu; G4 luật 2 vòng áp 5 lần rồi bị vượt. KHÔNG được nói "khách chưa bao giờ trả lời câu 21" (sai). Mình từng ghi giờ BỊA vào changelog — luôn lấy giờ bằng `date` / mtime. Lần sau viết phân tích gốc: chỉ khẳng định đã đối chiếu nguồn, không dựng cả lịch sử.

**Why:** không có luật mặc định cho việc treo chờ bên ngoài, không hạn ngày cho lời giải tạm ngoài hệ, không có luật "năng lực trước, tinh chỉnh sau"; đề xuất chính sách của mình bị dùng như ràng buộc đã chốt; A/B 03–05/11 không có nhánh nền cùng câu. Phân tích gốc phải dựng từ sổ ghi đầy đủ, không từ trí nhớ. Lỗi lặp lớp "tối ưu nhầm tầng" (2026-09-10).

**How to apply:** đã đặt ở 4 chỗ máy/người soát ép — `~/.claude/CLAUDE.md` mục "Tự hỏi TRƯỚC" câu 5; skill repo EAIS `.claude/skills/khuon-bai-toan/SKILL.md` (phiếu, nhánh nền định nghĩa chặt, chốt dừng, ĐIỀU KIỆN ĐÓNG, Agent chỉ sau khi khuôn cố định đo và thua — P7); cổng máy `kiem-thu.sh` rc=4 khi thiếu `GÓI/PHIEU-NHAN-CASE.md` đủ (đã phá thử 4 ca); `GÓI/kiem-thu/CHAM-DIEM.md` (người chấm phải có bảng theo đường + ghi "TÍN HIỆU KHUÔN SAI"); `notes/eais/z-luannt-eais-bai-hoc-tenant-dau-tien.md` §3. Phân tích gốc: `GÓI/audit-uc-2026-11-02/W-PHAN-TICH-GOC-VUONG-KO-0511.md`. Liên quan [[ko-dataset-agent-ca-nhan]], [[kieu-oanh-eais-case-2710]].
