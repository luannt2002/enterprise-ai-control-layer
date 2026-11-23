# Thẻ skill: SO SÁNH / THIẾT KẾ CÔNG THỨC

> **Nguồn:** HO-SO §2.1–2.2 (vòng R&D 11 bước, lời khách về chỗ khó), B3 §3.1 (vòng làm việc, DoE hỗn hợp), KO14b (lỗi C02 xếp hạng không căn cứ), tds-facts.yaml (cơ sở %), B1 §3.1 (13 nguyên liệu kim loại, 7 không có TDS).
> **Phiên bản:** 0.1.0 (30/10/2026) · **Trạng thái:** `draft`. Thẻ chưa được máy dùng.

## Khi nào dùng (dấu hiệu câu)
- "So sánh A và B", "… có phù hợp không", "tối đa bao nhiêu", "thay X bằng Y được không", "đề xuất công thức / hướng chỉnh".
- Câu thật: C2 "So sánh độ phủ của T688 và bột PCR- 728." · C3 "Làm sao để bít được nhựa đó co thể cho hàm lượng paste tối đa là bao nhiêu, mà không ảnh hưởng đến chất lượng màn sơn." · C5 "Đối với sơn kim loại hệ nước tôi sử dụng lượng trợ tạo màng texanol 0.5%, DPM 1,5%, DPnB 2% liệu có phù hợp hay ko."

## Hỏi thêm (tối đa 2)
1. Đối tượng: nhựa / nguyên liệu nào ("nhựa đó" ở C3 phải hỏi lại), cho nền nào (gỗ / kim loại), 1K hay 2K.
2. Mục tiêu đo: chỉ tiêu nào phải giữ hoặc đạt (bóng, cứng, bám dính, gỉ chớp, khô…).
Hỏi theo nhóm chức năng và xu hướng; **không xin công thức đầy đủ, mã, tỉ lệ vào nhóm**.

## Nguồn ưu tiên
1. TDS của từng nguyên liệu (`tds-facts.yaml`): MFFT, hàm rắn, liều + cơ sở %, cách cho vào.
2. Phiếu / báo cáo nội bộ đã duyệt (số đã dùng, kết quả đã đo của khách) — chỉ cho đúng người có quyền (xem role/GHI-CHU §Vai).
3. Kiến thức nghề (cơ chế) + thiết kế thí nghiệm.

## Khuôn câu trả lời
1. **Kết luận có điều kiện**: đủ dữ kiện ⇒ "trong / ngoài khoảng TDS, vì…"; thiếu ⇒ nói ngay thiếu dữ kiện gì để kết luận (vd C5: cần MFFT và hàm rắn của nhựa, % nhũ tương, nhiệt độ khô — TDS nhựa chưa có).
2. **Cơ chế**: vì sao biến này ảnh hưởng chỉ tiêu kia (vd trợ tạo màng tan trong nước hay phân bố vào hạt; bay hơi nhanh / chậm; với kim loại: khô chậm làm tăng nguy cơ gỉ chớp).
3. **Thiết kế thử**: một biến ⇒ dãy bậc thang 3–5 mức quanh khoảng TDS + mẫu đối chứng; nhiều biến tương tác ⇒ thiết kế thí nghiệm hỗn hợp (mixture DoE). Mỗi mức ghi chỉ tiêu theo phép thử có tên.
4. So sánh hai nguyên liệu: chỉ nêu khác biệt **trên TDS** (cùng cơ sở) + phép thử so sánh công bằng (cùng PVC, cùng độ dày, cùng nền); không xếp hạng khi chưa đo.

## CẤM
- Xếp hạng "A tốt hơn B" khi chưa có số đo (lỗi KO14b C02: "T688 thường cho độ phủ tốt hơn").
- Lấy mức tối ưu của một mẫu làm quy luật; gán số của mẫu này sang mẫu khác.
- So liều trên hai cơ sở khác nhau mà không quy đổi kèm phép tính (gel 20 %, dung dịch pha loãng 50 %, % trên bột màu vs trên tổng công thức).
- Khuyên liều ngoài khoảng TDS mà không cảnh báo; khuyên liều cho mã chưa có TDS.
- Đề xuất công thức đầy đủ có tỉ lệ vào nhóm chat chung.
