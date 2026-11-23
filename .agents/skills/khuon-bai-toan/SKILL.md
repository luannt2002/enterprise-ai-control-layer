---
name: khuon-bai-toan
description: Dùng khi nhận case / tenant mới, trước MỌI thay đổi phục vụ case (mã, pack, kho, lời dặn, kênh, bộ đo), khi lập lộ trình sửa cho case, và khi một chuỗi sửa trên bộ câu thật của khách không tăng. Phiếu nhận case, năng lực trước — tinh chỉnh sau, nhánh nền bắt buộc, chốt dừng có định nghĩa, quyết định khuôn có hạn ngày.
---

# Khuôn bài toán — nhận case, chọn khuôn, làm đúng thứ tự

**Lỗi có tên: VÁ TRONG KHUÔN SAI / SAI THỨ TỰ.** Đã trả giá (một case khách thật, 10–11/2026, 9 ngày): năng lực case cần (model trả lời chung,
có nhãn, trong hệ) chủ dự án đã chọn từ ngày đầu và khách đã trả lời gián tiếp (muốn ý kiến chuyên môn, không muốn im); nhưng nó được làm ở
KÊNH (ngoài hệ), dòng quyết định không được đóng, kênh mọc thành "bộ não thứ hai"; lộ trình của điều phối đặt việc đưa nó vào hệ ở bước 10,
sau các bước tinh chỉnh, bó bằng luật chính sách do điều phối đề xuất. Bốn bản phân tích gốc đầu tiên sai vì đọc sổ ghi chưa đủ.

## 0. Cổng máy

- Harness đo của case thoát rc ≠ 0 khi thiếu `PHIEU-NHAN-CASE.md` có `TRANG-THAI: DU`, đủ 6 mục `## 1.`–`## 6.` (đúng mục 1 dưới), không
  còn ô `<?>`. Không có biến ghi đè đường dẫn phiếu. Cổng chỉ chặn HÌNH THỨC; nội dung do người soát chấm.
- A/B trên bộ thật không có nhánh nền (mục 2) = KHÔNG HỢP LỆ để mở bước kế. Bước kế chỉ mở khi A/B có nhánh nền của bước trước đã **CHẤM xong**.
- Người soát nhận phiếu + **lời gốc của khách lấy từ nguồn thô** (không qua phiếu của người làm), được chấm KHONG-DAT vì sai bài toán.

## 1. Phiếu nhận case (6 mục) — trước MỌI thay đổi phục vụ case

1. **Việc của khách bằng lời khách** (trích nguồn thô): các bước một ngày làm việc; bước nào muốn AI giúp; khi không chắc khách muốn gì
   (đề xuất kèm cảnh báo? im?). Câu chờ khách quá 24 giờ ⇒ chủ dự án chọn mặc định, ghi GIẢ ĐỊNH.
2. **Loại câu:** tra sự thật (số, mã, phiếu, tồn) · kiến thức nghề (vì sao, chẩn đoán, đề xuất, so sánh) · hành động / quy trình. Đếm trên
   câu do khách viết. **Chưa có câu nào của khách** ⇒ suy loại chủ đạo từ "bước khách muốn AI giúp" ở mục 1, ghi GIẢ ĐỊNH. Trước khi DỰNG
   phải CÓ bộ vàng theo Cổng 0 của `docs/ops/QUY-TRINH-TENANT-MOI.md` (≥ 30 câu THẬT của khách có đáp án + nguồn, biết tỉ lệ từng loại câu,
   khách đồng ý phạm vi dữ liệu, chia phát triển / giữ lại); trước đó chỉ viết phiếu, kể cả việc treo > 24 giờ ở §4 cũng chờ Cổng 0.
3. **Bảng việc → năng lực → hệ có chưa.** "Hệ" = luồng hỏi của EAIS có kiểm + vết; kênh / cầu / dự phòng KHÔNG tính là hệ. Dẫn tệp:dòng.
   **Loại câu chủ đạo cần năng lực hệ chưa có ⇒ DỪNG: không thay đổi nào (kể cả cho loại câu phụ) trước khi chủ dự án chọn khuôn (§4).**
4. **Hai cổng của ADR-0013 Quyết định 4:** cổng QuânIT 9 câu (Q9 giải pháp có sẵn phải ĐO; chưa có đồng ý dữ liệu ⇒ đo trên câu tổng hợp
   không chứa dữ liệu khách, hoặc dừng); cổng gốc `docs/ROADMAP-DAY-DU.md` §4.2 đủ 4 điều.
5. **Câu chính sách cho chủ dự án** (vd số liệu nghề chung không nguồn — P4 vùng xám ⇒ ADR theo tenant). Không tự quyết.
6. **Dữ liệu khách:** không xếp hạng / bỏ / ưu tiên theo loại tệp khi khách coi tất cả là dataset của họ; ACL, ghi đúng tác giả / đối
   tượng, báo mâu thuẫn nguồn LUÔN giữ (§13, §20, §21).

## 2. Đo

- **Nhánh nền:** cùng model, lời dặn vai đã băm, không dữ liệu khách, chạy trên MỌI câu của bộ, phòng sạch, cùng ngày, ≥ 3 lượt; so theo
  cùng mã câu. Nhánh nền **chưa chuẩn mà đã thắng** ⇒ dừng vá tới khi chạy nhánh nền chuẩn.
- **Bộ thật** = câu do khách viết, chia phát triển / giữ lại theo ADR-0006. Bộ do model / agent sinh chỉ là bộ phụ: không bắn, không gỡ chốt dừng.
- **Tăng** = mọi lượt B > lượt cao nhất của A (≥ 3 lượt mỗi nhánh, cùng ngày, cùng người chấm hoặc chấm chéo).
- **ĐẠT tách theo đường × loại câu**; tầng hỏng có **KHUÔN** (câu cần kiểu trả lời mà hệ không có).

## 3. Chốt dừng

**Bước** = mỗi thay đổi được giao hoặc được soát cho case; bước chưa đo trên bộ thật tính là KHÔNG TĂNG. Mỗi bản vá có dòng "khuôn khác có cần
sửa này không?" do **người soát** ghi (không phải người làm); "không" ⇒ tính vào chốt. **Miễn trừ** (chỉ lỗi đã tái hiện): lộ bí mật /
dữ liệu, hoặc bot thật ngừng trả lời — không tính bước, không bị khoá. "Chống bịa", "chất lượng" không phải miễn trừ.
Dừng vá, viết XÉT LẠI KHUÔN khi BẤT KỲ (tính trên loại câu bước đó nhắm):
- nhánh nền thắng hệ trên một loại câu;
- 2 bước liên tiếp không tăng;
- **2 vòng soát KHONG-DAT cùng lớp lỗi** (vd "luôn còn đường lách");
- đang thêm danh sách từ / regex / ngưỡng để ép câu khách qua khuôn;
- đường tốt nhất nằm ngoài hệ. Lời giải tạm ngoài hệ phục vụ người dùng thật ⇒ hạn ngày + ADR + việc đưa nó vào hệ đứng **ĐẦU** lộ trình,
  kể cả khi chủ dự án duyệt (hạn mặc định 5 ngày nếu không ai nêu); còn lời giải tạm chưa vào hệ ⇒ **cấm mở năng lực mới ở kênh / cầu**; tới hạn chưa vào hệ ⇒ tính là chốt dừng.

## 4. Xét lại khuôn, quyết định khuôn, và THỨ TỰ sau quyết định

- Xét lại khuôn: một tệp, chuỗi vì sao, mỗi tầng một nguồn — dựng từ **sổ ghi đầy đủ** (quét mọi quyết định / mọi bản xét lại trước đó),
  không kể từ trí nhớ. Kết thúc bằng các khuôn ứng viên + A/B có nhánh nền cho từng khuôn + một câu cho chủ dự án.
- Từ lúc có bản xét lại tới lúc chủ dự án chọn khuôn: cấm **MỌI** thay đổi phục vụ case — lõi, kênh / cầu, pack, kho, lời dặn (trừ miễn trừ
  §3); chỉ đo. **Chọn khuôn** = câu trả lời của chủ dự án cho câu cuối bản xét lại, trích nguyên văn. Lệnh của chủ dự án trái BẤT KỲ
  điều nào của skill (§3, §4) ⇒ nêu điều khoản + số đo, làm khi chủ dự án nhắc lại, ghi vào sổ quyết định.
- Quyết định khuôn ghi **hạn ngày + ngưỡng**; chủ dự án không nêu ⇒ ghi mặc định 5 ngày + "≥ nhánh nền trên bộ thật", nhãn ĐỀ XUẤT, báo trong
  cùng tin. Tới hạn chưa đạt ⇒ trình lại với số mới. Chỉ ĐÚNG chốt đã trình, trên ĐÚNG loại câu đó, không bắn lại trước hạn (trừ khi số mới xấu hơn); chốt khác vẫn bắn.
- **Việc đã quyết mà treo chờ trả lời bên ngoài** (khách, bên thứ ba) quá 24 giờ ⇒ chủ dự án chọn mặc định, ghi GIẢ ĐỊNH, làm tiếp ĐÚNG việc đã quyết, ĐÚNG chỗ (trong hệ); đóng dòng quyết định gốc trong ngày.
- **NĂNG LỰC TRƯỚC, TINH CHỈNH SAU:** loại câu chủ đạo cần năng lực hệ chưa có (kênh / dự phòng không tính, §1.3), **dù khuôn nào được
  chọn** ⇒ năng lực đó đi đầu lộ trình, đo với nhánh nền; mọi việc khác — ngưỡng, từ vựng, luật số MỚI, truy hồi, kể cả mở năng lực ở kênh — là
  tinh chỉnh, làm sau. Kiểm hiện hành (P4, S9) giữ nguyên, không phải "tinh chỉnh" để hoãn. Lộ trình nào để năng lực thiếu sau tinh chỉnh = người soát chấm KHONG-DAT.
- Mở năng lực trong lõi: khuôn cố định trước (vd định tuyến theo loại câu trong luồng hỏi — định tuyến là chính sách pack, §16–§17), đo; Agent (§19) chỉ khi khuôn cố định thua nhánh
  nền trên bộ thật. Thay đổi lõi qua §34 + ADR.

## 5. Giao việc

- Đề bài cho agent làm: "Bài toán có đúng khuôn không? Thấy sai khuôn thì phản biện trước khi làm."
- Đề xuất chính sách của điều phối ghi nhãn **ĐỀ XUẤT** trong mọi brief tới khi có lời chủ dự án (trích nguồn); không được dùng như ràng buộc đã chốt.

## 6. Ca âm của chính skill

Chạy mục 1 trên tệp giao việc gốc của case khách thật 10/2026 (ngày nhận case, chưa có câu khách): mục 2 phải ra GIẢ ĐỊNH "kiến thức nghề chủ đạo"
(từ bước "dùng AI phân tích / đề xuất"), mục 3 phải có dòng "kiến thức nghề — hệ chưa có" ⇒ DỪNG theo mục 3 (không vì ô trống). Chạy mục 4 trên
lộ trình ngày thứ 9 (năng lực trả lời câu nghề ở bước 10/12) ⇒ phải chấm KHONG-DAT. Không ra như vậy ⇒ sửa skill trước.
