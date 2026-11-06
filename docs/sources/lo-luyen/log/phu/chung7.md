# Audit roadmap lab `04-ROADMAP-LAB.md` (chỉ đọc, người soát ≠ người viết)

**Đối tượng soát:** `/home/luannt/application/notes/lo-luyen/04-ROADMAP-LAB.md`.
- Gồm 20 bài bắt buộc từ L0.1 tới L7.3, cộng 2 cổng đóng là L6.3 và L8.
- §7 là bảng phủ do chính người viết tự lập. **Đừng tin bảng đó**: tự đối chiếu lại.

**Người dùng tệp:** chủ dự án, backend Go/Postgres, mới dùng AI qua prompt. Anh ấy sắp bắt đầu làm lab và muốn biết roadmap còn thiếu gì.

**Ràng buộc đã chốt** (đừng đề xuất ngược các điểm này):
- Gọi LLM qua subllm. Giới hạn đã đo, xem `opensource/subllm/README.md` §Giới hạn và `docs/tich-hop-ung-dung.md` §9:
  - chỉ đọc 6 field; `temperature` và `tools` bị bỏ qua;
  - không có embedding, `logprobs`, `response_format`.
- Dùng Go 1.22.
- Bỏ cầu chat và chat-crm.
- Không gửi dữ liệu khách ra ngoài.
- Postgres chỉ dùng bản chạy một lần, và phải hỏi trước.

**Nguồn để đối chiếu.** Các tệp trong `/home/luannt/application/notes/lo-luyen/`:
- `00-DANH-MUC-HIEU-TU-GOC.md`: danh mục ID 0.1–6.6, kể cả 2.7, 3.0, T7.1, T8;
- `03-BAN-CHAT-TU-LOI-RA-NGOAI.md`;
- `01-LUONG-ROADMAP-EAIS.md`;
- `02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md`;
- trong `bao-cao-agent/`: B1–B4 (mã EAIS), C1–C5, A1–A4, D0–D4, O1, R1.

Mã EAIS đọc bằng `git -C /home/luannt/application/opensource/enterprise-ai-control-layer show f24c0e9:<path>`. Mindset đọc ở `learning-with@19b49fe`.

## Luật
1. Chỉ đọc. Không chạy mã repo. Không mở `holdout*`, `.env*`, dữ liệu khách. Không ghi tên hãng, model, endpoint.
2. Mỗi phát hiện ghi kèm `tệp:dòng` của 04 và của nguồn, cộng lệnh bạn đã chạy. Gắn nhãn `[ĐỌC]` hoặc `[SUY RA]`.
3. Mỗi đề xuất thêm phải **tối thiểu**:
   - ưu tiên gắn vào một bài sẵn có;
   - chỉ đề xuất bài mới khi không gắn được;
   - ghi rõ "thêm vào bài nào, một câu đề, một phép phá".
4. Xếp mọi phát hiện theo mức **CHẶN** (sai, hoặc không làm được) / **NÊN** / **CÓ THỂ**. Nghi ngờ thì ghi rõ là nghi.

## Đầu ra
Văn bản cuối của bạn, tối đa 120 dòng:
- dòng đầu: `KET-LUAN: DAT` hoặc `KET-LUAN: KHONG-DAT`;
- bảng phát hiện;
- danh sách đề xuất thêm hoặc sửa;
- những gì không kiểm được.
