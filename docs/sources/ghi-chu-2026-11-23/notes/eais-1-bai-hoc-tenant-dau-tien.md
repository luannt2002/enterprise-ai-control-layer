# EAIS: bài học từ tenant đầu tiên và luật chống lặp

> Chắt lọc 18/11/2026 từ các ghi chép 26/10–05/11 của case "chị Kiều Oanh" (R&D sơn gỗ hệ nước). Mọi con số là số ghi trong báo cáo gốc lúc đó. Nguồn gốc từng phần: `00-MUC-LUC.md`.
> Viết CHUNG cho mọi tenant mới. Tên khách và ngành sơn chỉ là ví dụ.

## 1. Chuyện gì đã xảy ra

| Sự kiện | Số |
|---|---|
| Kết quả sau khoảng 1 tuần dựng và 2 ngày sửa liên tục | bộ 24 câu thật của khách ĐẠT **8/24 (33 %)**; trước khi sửa là 7/24 |
| Ảo giác tiến bộ trên đề 13 câu | điểm báo tăng 1 → 8, thực chất chỉ **1 → 3**: đáp án lọt vào lời dặn (bản v4.1 sửa lúc 17:16 ngày 02/11, sau khi có tệp đáp án lúc 16:50), rồi hệ được chỉnh và chấm trên chính 13 câu đó |
| Kết quả sau khi gỡ phần rò | 3 ĐÚNG / 9 MỘT PHẦN / 1 SAI / 0 BỊA; bot thật lúc đó: 1 / 8 / 4 / 0 |
| Vá không hội tụ | hai bản vá cuối (S9 kiểm số, vết `/v1/evidence`) bị người soát độc lập bác sau 2 vòng; vá một từ thì lòi ra từ khác |
| Model KHÔNG phải nút thắt | A/B 05/11, bộ ko25, 3 lượt, 12/12 lượt hợp lệ: cầu dự phòng (model + vai chuyên gia) **16/18**; EAIS chỉ dùng tài liệu **4/53** |
| Nhưng model tự do không thay được tài liệu | câu tra cứu (mã, TDS): model tự do 0/48. Vậy cần hai đường, chia theo LOẠI câu |
| Bot thật lần đầu (28/10) | cùng 10 câu: EAIS 0/10; model + lời dặn nghề 6/10 |
| Nhà cung cấp hết số dư | 2 lần (02/11, 04/11); bot mất phần tra tài liệu khoảng 13 giờ mà không ai biết |

Phễu dò bằng chữ KHÔNG thấy tác hại của chỗ rò: số ý khớp có rò là 8/6, sạch là 7/9. Chấm theo nghĩa mới thấy: số câu đúng giảm từ 6–7 xuống 3. Phễu đo được ý nào có mặt, còn độ sâu thì vẫn phải có người chấm độc lập.

## 2. Sáu gốc kỹ thuật (đếm trên 155 vết)

**Gốc chung:** lõi được đúc cho tenant hỏi SỐ LIỆU, rồi bật cho tenant hỏi KIẾN THỨC chỉ bằng một chuỗi cờ. Không có cổng kiến trúc, không có cổng "tenant sẵn sàng".

1. **Quyết định "im hay trả lời" bị chia ở hai chỗ**: luật phủ chữ 50 % ở S4, và ngưỡng xếp lại 0,175 ở S6. Cả hai đều là tham số mượn từ đường tra cũ.
   - Luật phủ nổ 35 lần, đúng 1 lần, chặn oan 34 câu cần trả lời.
   - Tổng cộng 39/145 câu cần trả lời bị từ chối.
2. **Hợp đồng hỏi chỉ là "một câu lẻ, một chuỗi chữ"**: không có kế hoạch tra, không có danh mục mã sinh từ kho, không có phiên hội thoại. 0/155 vết nhận ra thực thể.
3. **Kho phẳng và mất gốc**:
   - đồ án của nhóm khác chiếm 49 % chỗ khi tra, tài liệu của chính khách chỉ 5 %;
   - nhãn "approved" bị gán hàng loạt;
   - chữ gốc mất khi chuyển tệp.
4. **Cách viết và kiểm câu trả lời vẫn là của bài toán "trích số"**: lời dặn ở S8 là hằng số trong lõi; 7/8 ca bot im là do S9 không có khái niệm "loại số".
5. **Không có ranh giới kênh**, nên cầu thành "bộ não thứ hai": 41 lượt dự phòng KHÔNG ĐẠT mà không để lại vết.
6. **Nền đo bị mù**: 5 lượt ra 135/135 câu "bận" mà vẫn được đóng dấu HỢP-LỆ.

## 3. Bốn gốc quản trị (vì sao vá 9 ngày trong một khuôn sai)

- **G1.** Lời giải đã quyết (đường 2: model trả lời kiến thức chung, có nhãn, NGAY TRONG EAIS) lại được làm ở cầu, không có hạn, không có việc đưa về hệ.
- **G2.** Năng lực chủ đạo đó bị xếp ở bước 10, sau toàn bộ việc tinh chỉnh.
- **G3.** Đo không cùng bộ câu, thiếu nhánh nền chạy trên cùng câu.
- **G4.** Luật "2 vòng soát KHÔNG ĐẠT cùng lớp lỗi ⇒ đổi thiết kế" được áp 5 lần rồi vẫn bị vượt, vì nó chỉ là lời dặn, không phải cổng máy.

**Luật rút ra.** Đã ghi vào skill `khuon-bai-toan` trong repo EAIS và vào luật chung, mục "Tự hỏi" số 5 của `~/.agents/AGENTS.md`.
- Lời giải tạm nằm ngoài hệ phải có hạn ngày, có ADR, và việc đưa nó vào hệ phải đứng ĐẦU lộ trình.
- Việc treo chờ bên ngoài quá 24 giờ thì chủ dự án chọn mặc định.
- Làm năng lực trước, tinh chỉnh sau.
- A/B thiếu nhánh nền là A/B không hợp lệ.
- Thiếu phiếu nhận case thì cổng máy chặn (`kiem-thu.sh` trả rc=4; đã phá thử 9 ca).

## 4. Bài học đo được

- **Chốt chặn phải quyết theo LOẠI câu, không theo hình thức chữ.**
  - Câu bị S4 chặn là câu cần tài liệu: model không có tài liệu chỉ ĐẠT 3/39.
  - Câu bị S6 làm im là câu kiến thức chung: cùng model ĐẠT 5/9.
- **Ngưỡng mượn từ chỗ khác phải hiệu chỉnh lại**, đặt trong pack và gắn tên model.
- **Câu do agent soạn từ kho làm điểm cao giả**: bộ cs100 ĐẠT 73 %, câu thật chỉ 14 %.
- **Cổng hợp lệ phải kiểm điều kiện DƯƠNG** (đúng là gì), không liệt kê các dạng lỗi.
- **Một lượt chạy là nhiễu.** Cùng một bản, 9–10/52 ý đổi tầng giữa hai lần chạy, nên mỗi bản phải chạy ≥ 3 lượt.
- **Đếm lưu lượng thật theo đường trước khi sửa.** Đường câu lẻ có 6/7 lượt thật, nhưng hai ngày chỉ vá đường "đề kèm tệp".

## 5. Quy trình đưa khách mới lên (6 pha, có cổng)

| Pha | Việc | Cổng |
|---|---|---|
| 0. Nhận case | phiếu nhận case; ≥ 30 câu THẬT có đáp án, tách sẵn phát triển / giữ lại; đếm loại câu; hỏi mức dữ liệu được ra ngoài (M0–M3, xem `eais-2`) | không có bộ câu + đáp án của khách thì CHƯA dựng |
| 1. Dữ liệu | nạp TRỌN văn bản (bảng chỉ là phần thêm); kho trả lời chỉ chứa nguồn có thẩm quyền; ma trận phủ; danh mục mã sinh từ kho. Trợ lý chuyên gia: mọi tệp khách gửi là MỘT dataset | có ma trận phủ trước khi dựng |
| 2. Cấu hình | cấu hình theo loại câu, CHỈ bằng pack | lõi không có `if tenant` |
| 3. Đo | phễu tầng; người chấm độc lập; ≥ 3 lượt; nhánh nền "model + vai" chạy trên cùng câu | người sửa không được thấy bộ giữ lại; có cổng soi rò |
| 4. Sửa | sửa theo gốc, mỗi bước đổi đúng một thứ, so theo mã ca | cấm vá theo từ, theo câu |
| 5. Vận hành | cảnh báo nhà cung cấp trả 4xx; môi trường đo tách khỏi bot thật; mỗi bản chạy có tag hay băm; mọi đường đều có vết | kết luận phải qua người soát độc lập; chấm 2 lớp ĐẠT / KHÔNG ĐẠT |

## 6. Dấu hiệu sớm là đang đi sai

- Thêm regex hay danh sách từ cho câu của khách.
- Lời dặn có chữ trùng với đáp án.
- Điểm tăng mà chưa chạy bộ giữ lại.
- Năng lực mới được viết ở kênh, không ở hệ.
- Nhánh nền thắng nhánh hệ.
- 2 bước liên tiếp không tăng.
- Mục "trợ lý cần giỏi gì" toàn viết bằng động từ của năng lực đang có.

## 7. Câu quyết còn treo (05/11)

**Câu hỏi:** câu kiến thức nghề có được nêu số liệu nghề chung lấy từ model, có nhãn, không cần nguồn không?

**Khuyên: có.** Giữ luật tuyệt đối "mọi số phải có nguồn" thì:
- không đóng được: 6 vòng soát đều tìm ra đường lách;
- câu trả lời còn tệ hơn: 10/72 so với 20/72.

S9 vẫn chặn cứng mọi số hay mã gắn với sản phẩm, công thức, TDS của khách khi chúng không có trong tài liệu.
