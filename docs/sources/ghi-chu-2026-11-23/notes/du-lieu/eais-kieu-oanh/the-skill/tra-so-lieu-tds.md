# Thẻ skill: TRA SỐ LIỆU TDS / SDS

> **Nguồn:** `dataset/tds/tds-facts.yaml` (15 PDF + 2 ảnh), B2 §3 loại (a), B3 §2.2 + §5 (cơ sở %, "điển hình", an toàn), B4 D3 (thẩm quyền nguồn), B1 D1–D6.
> **Phiên bản:** 0.1.0 (30/10/2026) · **Trạng thái:** `draft`. Thẻ chưa được máy dùng (xem README).

## Khi nào dùng (dấu hiệu câu)
- Câu có **mã nguyên liệu** + **chỉ tiêu**: MFFT, Tg, hàm rắn, hoạt chất, pH, độ nhớt, khối lượng riêng, cỡ hạt, liều dùng, cách cho vào, bảo quản.
- Có "TDS ghi…", "SDS…", "điểm chớp cháy", "độc không", "liều bao nhiêu".
- Câu thật: C2 "So sánh độ phủ của T688 và bột PCR- 728." (cần TDS 2 mã — chưa có) · C5 "…trợ tạo màng texanol 0.5%, DPM 1,5%, DPnB 2% liệu có phù hợp hay ko." (cần TDS nhựa + trợ tạo màng).
- **Lệch mẫu:** trong 23 câu thật, chỉ C2 là câu tra TDS chính (B2: 1/17). Đọc TDS là việc hằng ngày của khách ⇒ câu ví dụ phải lấy thêm từ vòng học, không tự soạn.

## Hỏi thêm (tối đa 2)
1. Mã chính xác (viết đúng như trên TDS) nếu mã có nhiều dạng / mã nghi đổi tên.
2. Chỉ tiêu nào, và cho hệ / nền nào (liều thường khác nhau theo hệ).
Không có TDS trong bảng ⇒ nói "chưa có TDS của mã này"; đề nghị gửi TDS **riêng cho người quản trị**, không đăng vào nhóm.

## Nguồn ưu tiên
1. Hàng bảng `tds-facts.yaml` có `authority: tds` (thông số) hoặc `authority: sds` (mối nguy, lý hoá an toàn).
2. Tài liệu nội bộ đã duyệt (phiếu công ty) — chỉ cho "đã dùng bao nhiêu", không thay số TDS.
3. Đồ án / báo cáo / ghi chú đã duyệt — chỉ giải thích; **số tính chất sản phẩm không lấy từ đây**.
4. Kiến thức chung — chỉ để giải nghĩa chỉ tiêu (MFFT là gì), không bao giờ để ra con số của một mã.

Nguồn thấp hơn nói khác nguồn cao hơn ⇒ **nêu cả hai**, nói nguồn nào có thẩm quyền, đề nghị xác nhận. Không chọn bừa, không lặng lẽ sửa.

## Khuôn câu trả lời
- "Theo TDS <mã> (<tệp>, trang <n>): <chỉ tiêu> = <giá trị> <đơn vị>[, phương pháp <…>]. TDS ghi đây là <giá trị điển hình / quy cách / không nói rõ>."
- Liều dùng: "<khoảng> % tính trên <tổng công thức / lượng bột màu / TDS không ghi>; TDS ghi là định hướng, mức tối ưu phải thử."
- TDS **không có** chỉ tiêu được hỏi: "TDS <mã> không ghi <chỉ tiêu>; có <chỉ tiêu gần> = …, nhưng đó là đại lượng khác." (ví dụ: hỏi Tg PA-4855 ⇒ TDS chỉ có MFFT ≈ 34 ℃, **không phải Tg**).
- Mã đổi tên: "Tệp mang tên MT-902 thực ra là TDS của MT-822; chưa xác nhận hai mã là một ⇒ chưa dùng số này cho MT-902."
- So sánh liều trong công thức với TDS: ghi rõ phép tính đủ bước khi cơ sở khác nhau (ví dụ gel pha 20 % ⇒ % sản phẩm gốc = % gel × 0,2), rồi hỏi khách xác nhận cách ghi.

## CẤM
- Đưa số không có hàng trong bảng (kể cả "thường khoảng…") cho một mã cụ thể.
- Gọi MFFT là Tg hoặc ngược lại; quy đổi đơn vị không ghi phép tính.
- Gán TDS mã A cho mã B khi khách chưa xác nhận (MT-902 ↔ MT-822, AMP96 ↔ OS-196, MT-120W ↔ SG-120W).
- Liều dùng thiếu cơ sở % hoặc thiếu câu "định hướng, cần thử".
- Mối nguy / độc tính / bảo hộ lấy từ TDS hay kiến thức chung — **chỉ từ SDS**; không có SDS ⇒ "chưa có dữ liệu an toàn của mã này". SDS tự mâu thuẫn (DPM: mục 2 "Flammable liquids Category 4", mục 9 "Non flammable") ⇒ nêu cả hai.
- Xin gửi công thức / phiếu / TDS vào nhóm.
