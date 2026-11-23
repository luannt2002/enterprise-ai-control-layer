---
name: kieu-oanh-eais-case-2710
description: "Khách thật đầu tiên cho EAIS — chị Kiều Oanh (R&D sơn gỗ hệ nước); gói giao việc 1 tệp ở notes/eais/z-luannt-eais-case-kieu-oanh/, chờ chị gửi câu hỏi + PDF, chưa có đồng ý dữ liệu"
metadata:
  node_type: memory
  type: project
  originSessionId: db24c346-83f9-4be3-bc5f-39d824202952
  modified: 2026-11-05T00:25:00.000Z
---

Case 27/10/2026: chị Kiều Oanh (Zalo uid …9194, chat-crm room 2, chat 1–1 với tài khoản của chủ dự án) — kỹ sư R&D sơn phủ, đồ án sơn gỗ hệ nước acrylic 1K.

- Gói: `~/application/notes/eais/z-luannt-eais-case-kieu-oanh/` — `00-PROMPT-CHO-EAIS.md` (TỆP DUY NHẤT giao agent EAIS: giao việc + dữ liệu thật + research ngành/kỹ thuật + ánh xạ), `03-CAN-XIN-THEM.md` (31 câu cho chủ dự án/chị, 6 câu 🔴 chặn), `anh/` (6 ảnh công việc), `tep/` (đồ án docx + bản chữ đã bỏ danh tính). Chưa giao cho phiên EAIS nào.
- 27/10 15:54 đã gửi chị 2 tin xin 20–30 câu hỏi thật + PDF đồ án/TDS; chị hẹn "tối gửi", tới 28/10 09:00 chưa gửi. **Câu đồng ý A1–A3 (đưa dữ liệu vào AI, ảnh 01 là công thức mật của công ty, dữ liệu có ra ngoài máy không) CHƯA hỏi.**
- Chị chỉ ở room 2, KHÔNG ở nhóm bật AI. Chủ dự án chốt 28/10: hoàn thiện flow xong **tự thêm** chị vào nhóm đã setting — không tự thêm/không bật AI cho chị.
- Bộ câu chị gửi về = holdout ⇒ tách tệp riêng, băm, KHÔNG đưa vào tệp agent EAIS đọc.

- **DỪNG 30/10 ~17:20 — BÀN GIAO ở `notes/eais/z-luannt-eais-ko-handoff-3010.md` (đọc TRƯỚC).** Kho 818 / 33 514 vector, truy hồi lai bật; mock 23 câu 13/2/8; plan sửa ở `GÓI/audit-uc-2026-10-30/PLAN-SUA-LOI-MOCK-3010.md` CHỜ duyệt (3 câu); bộ mock ở `GÓI/audit-uc-2026-10-30/mock-3010/` (chay.sh dòng 5 còn trỏ scratchpad cũ). Chị chưa test được vì chat-crm tắt.

- **02/11: khôi phục bot sau khởi động lại + holdout lượt `live-0211` (bot thật, kho 818):** cần trả lời 5/21 (+3 một phần), phải im 5/7, bịa 3; 14/28 câu rơi về dự phòng. Lỗi nặng: đồ án KHÁC «Sơn hệ nước» (`VN-SHN-*`) bị gán là đồ án của chị; câu nối tiếp hỏng 5/6. Báo cáo `holdout/chay/ra-live-0211/BAO-CAO.md`. Holdout đã chạy ≥7 lần ⇒ cần bộ câu mù MỚI (chị ký) cho số chính thức.

- **02/11 chiều: luồng kiểm thử vận hành** — `GÓI/kiem-thu/kiem-thu.sh <kb> <lượt> [hệ số]` + brief chấm độc lập `GÓI/kiem-thu/CHAM-DIEM.md`; bộ 100 case `GÓI/kiem-thu/case-study-0211/kb.json` (Sonnet, vai người trong nghề). Test chạy trên EAIS riêng cổng 18581 với `eais-wt/env-kiem-thu` (LLM acc_luannt) để không đốt hạn mức codex của bot thật. Bot thật: codex + prompt v3.4 + `knowledge_k: 6`; chat-crm + Zalo SỐNG từ 12:32.

- **03/11 trưa — ĐIỂM TRUNG THỰC 3/9/1/0 (tin 984, 13 câu), không lên bot.** Lời dặn EXPERT v4/v4.1 RÒ đáp án (cơ chế câu 1/3/9 + "Bảng 3.11") ⇒ điểm 6–8 trước đó bị thổi; bản sạch `chuan-hoa/role/EXPERT-PROMPT-v4.2-sach.txt`. Audit + phản biện: tư duy gốc sai 2 điểm (hiểu ngôn ngữ "luật trước" D-AI-02/04; S8 "chỉ bằng chứng" là hằng lõi), thi công lệch (9 cụm logic gắn khách đều ở cầu, cầu 0 lần đọc pack). Chờ chủ dự án trả lời Q1–Q3 ở `GÓI/audit-uc-2026-11-02/H-BAO-CAO-XIN-QUYET-DINH-0311.md`. Phễu chung `w-prov/scripts/phieu-kiem.py` + ca `GÓI/audit-uc-2026-11-02/cham-dap-an/ca-984.yaml` (52 ý, chưa khách duyệt). **Chạy lại 984 TUẦN TỰ** — song song làm EAIS 503 (lần chạy bẩn). Cần chị: 20–30 câu + đáp án mới làm bộ giữ lại, TDS MT-CIDE.

- **03/11 chiều — đánh giá năng lực (đã soát ĐẠT):** `GÓI/audit-uc-2026-11-02/I-DANH-GIA-NANG-LUC-EAIS-KO-0311.md`. Bộ câu THẬT của chị (2 docx chat riêng → `kiem-thu/bo-chi-mu-0311/kb.json`, 25 ca) đạt 8/24 (33 %, 2 lớp); đường EAIS đúng 2/14; gốc: S6 tra sai, S8 nhận đoạn lệch đề, S4 chặn nhầm (bộ 30 câu 14/26). Hai bộ mới đã lộ với điều phối ⇒ cần bộ mù mới từ chị. Luồng test: `kiem-thu/kiem-thu.sh` (thêm CAU_BIN), chạy TUẦN TỰ.

- **04–05/11 — bot thật 18580 đổi nhúng/xếp lại sang Voyage (chủ dự án duyệt, ra ngoài TẠM thời; CHƯA có đồng ý của chị); nhánh S4 'luật phủ chữ' A/B (bước 1, `knowledge_fallback_min_cover: 0`) ⇒ KHÔNG bật đứng một mình:** ko25 A 4,33 vs B 4,67/24 (KO21 tụt 3/3→0/3); cm30 cần-trả-lời A 3,0 vs B 5,0/26 nhưng B bịa 3 lượt + trả lời bừa câu phải im CM028. Nút thắt = đường EAIS chỉ-tài-liệu (đúng 23–33 %), dự phòng không tài liệu 0/45 cho câu cần tài liệu ⇒ đòn bẩy là bước 10 (chế độ trả lời theo pack + claim có kiểu) + 4a, bật cùng bước 1 rồi đo A/B tổ hợp. Bước 3 (S9 đoán loại số) KHÔNG ĐẠT ×3, cờ tắt, đã gộp vào bước 10 dạng model KHAI loại số / S9 kiểm. Báo cáo: `GÓI/audit-uc-2026-11-02/L…S-*-0411.md`, chấm `kiem-thu/luot/CHAM-AB-VP-*-0411.md`.

**Why:** chủ dự án muốn EAIS hiểu chuyên môn khách sâu hơn AI trên mạng; dữ liệu là thật và có tài liệu mật của công ty khách.
**How to apply:** đọc gói trước khi làm tiếp; tin chuyện riêng (game) không đưa vào gói; ảnh/tệp mới tải tay từ CDN Zalo (chat-crm chưa lưu media). Liên quan [[cau-zalo-chatbridge-2610]], [[bao-truoc-moi-ben-thu-ba]], [[giao-agent-mot-tep-md-tu-lam]].
