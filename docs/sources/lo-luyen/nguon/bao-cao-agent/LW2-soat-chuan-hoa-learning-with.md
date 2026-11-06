# Vòng 1

KET-LUAN: KHONG-DAT

Nhóm A (lauren-tan/): KHONG-DAT
Nhóm B (chuẩn hoá bài 15 Quân IT): KHONG-DAT

Nhóm A trượt vì một bản sửa tự thêm một khẳng định sai, và một chỗ đổi "tầng" thành "phần" chưa làm xong. Nhóm B trượt vì một chỗ nhãn mơ hồ ở câu 36: dễ đọc thành ý của người viết đã bị gán cho video.

## Lỗi CHẶN

**A1. lauren-tan/docs/02-verification-va-feature-map.md:76**
- Vấn đề: ghi chú mới viết "các bài khác (07, 08) và LUONG-MINDSET.md dùng tên gốc". Điều này sai với LUONG-MINDSET.md. Tôi grep tệp đó với `Launch|Drive|Evidence|Cleanup|Harness` và không ra dòng nào: tệp không nêu chuỗi bước nào cả. Chỉ 07:135 (§4, Bước 7) và 08:49 (§3, Phần 4) dùng `Launch → Doctor → Drive → Evidence → Cleanup`.
- Đề xuất: bỏ vế "và [`LUONG-MINDSET.md`](../../LUONG-MINDSET.md)". Có thể ghi rõ "07 §4, 08 §3".

**A2. lauren-tan/docs/08-nhung-dieu-khong-nen-lam-va-lo-trinh-ap-dung.md:53**
- Vấn đề: đổi "tầng" thành "phần" chưa xong. Dòng này vẫn viết "khi các tầng 1–5 đã trơn tru", ngay dưới ghi chú dòng 38 nói "phần" khác "3 tầng" của 07.
- Đề xuất: sửa thành "các phần 1–5".

**B1. quan-it/docs/10-tu-kiem.md:125 (câu 36)**
- Vấn đề: câu "Ảo giác đáng sợ nhất là gán nhầm bằng chứng" là 💡 ở bài 15 (15:105). Trong đáp án nó không có nhãn đứng trước; chỉ có "(💡)" ở cuối đáp án.
  - Nếu "(💡)" chỉ phủ câu cuối thì câu "đáng sợ nhất" bị hiểu là lời video.
  - Nếu nó phủ cả đáp án thì phần sự kiện của video (lần chạy của người khác) lại bị gắn 💡.
  - Câu 37 ngay dưới dùng kiểu nhãn đứng trước, nên câu 36 càng dễ đọc nhầm.
  - Tệp 10 không khai nhãn mặc định. Bài nguồn 15 mặc định là 🎬.
- Đề xuất: "🎬 Lần chạy có thật nhưng của người khác; agent chọn vì thấy gần giờ. 💡 Đây là dạng ảo giác đáng sợ nhất: gán nhầm bằng chứng. Kiểm liên kết …"

## Lỗi nhỏ

**Nhóm A**
- **lauren-tan/README.md:27** vẫn viết "5 repo GitHub cốt lõi", lệch với dòng 8 đã đổi thành "5 nguồn cốt lõi".
  - Cùng kiểu: README.md:17 gọi `pstack` là "repo GitHub công khai của Lauren"; 00:23 viết "các repo GitHub `poteto`" và "5 repo trọng tâm". Thực tế `pstack` nằm trong `cursor/plugins`.
  - Đề xuất: đổi các chỗ này sang "5 nguồn".
- **lauren-tan/docs/09-tu-kiem.md:30–31 (câu 7):** đề hỏi "Năm bước **chuẩn**", nhưng đáp án mở đầu bằng bản Match. Theo chính ghi chú 02 §4, bản Match không phải bản gốc.
  - Đề xuất: đổi đề thành "theo 02 §4", hoặc nêu bản gốc trước.
- **lauren-tan/docs/09-tu-kiem.md:129–130 (câu 32):** đề hỏi "điểm **khởi đầu** phù hợp nhất", còn đáp án trả lời "điểm ngọt là L3". Theo bảng 08 §2, khi chưa có Harness (trước P2) thì phải bắt đầu ở L2.
  - Đề xuất: đổi đề thành "mức nào là điểm ngọt".
- **lauren-tan/README.md:16 và 00:7:** nhãn 🎙 ở đây nghĩa là "gần nguyên văn, người đọc chưa tự đối chiếu được". README gốc định nghĩa 🎙 là "nguyên văn, đối chiếu được". Lệch này có từ trước, nhưng diff ghi nó ra rõ hơn.
  - Đề xuất: thêm một câu ở README gốc cho phép biến thể này, hoặc dùng một nhãn riêng.
- **lauren-tan/docs/02:74:** tiêu đề §4 ghi `Match → Doctor → Drive → …`, còn danh sách ở dòng 82 ghi "Launch & Drive". Có từ trước.
  - Đề xuất: đổi tiêu đề thành "Launch & Drive".
- **README.md:17 (gốc):** cột "Cập nhật" của lauren-tan vẫn là 05/11/2026 dù diff này sửa lauren-tan. Tuỳ chọn.

**Nhóm B**
- **quan-it/docs/10-tu-kiem.md:125:** `*có một lần chạy thành công*` nằm trong khối HTML `<details>` không có dòng trống. Theo CommonMark, GitHub sẽ hiện nguyên dấu `*`. Tệp 10 không chỗ nào khác dùng markdown trong `<details>`.
  - Đề xuất: dùng `<i>…</i>`, hoặc bỏ dấu sao.
- **quan-it/README.md:69–70:** nhánh "Điểm yếu LLM" trộn ý 💡 không gắn nhãn: "bằng chứng phải gắn đúng đối tượng" (M3), "xong phải kiểm được" (M4), "cache trước frontier" (M5). Ngoài ra "⇒" nối cả compute sang "model nhỏ + cache", trong khi bài 15 §0/§7 kết luận compute dẫn tới "tập trung".
  - Đề xuất: viết "compute (⇒ tập trung)" và gắn 💡 cho vế sau.
- **quan-it/docs/00:40–51:** "Bốn nhãn" đúng với bảng (4 dòng). Nhưng bài 15 dùng thêm 📄 và ⚠️, bài 14 dùng ⚠️. Thêm nữa, dòng 49 nói « » là chữ tóm tắt ChatGPT, còn 14:9 nói « » là chữ trên slide. Lệch « » có từ trước.
  - Đề xuất: thêm một dòng "bài 14, 15 có nhãn phụ riêng, xem đầu bài", và sửa câu về « ».

## Đã kiểm, không có lỗi
- **Câu trích (`head -1 … | grep -F`, chỉ đọc dòng 1):**
  - Khớp bản chép: "nói dối tại vì nó hallucinate" (1 lần), "98 99%" (1), "tử huyệt" (4).
  - Ngữ cảnh: câu "hallucinate" đứng ngay trước ví dụ notification, nên ghi "bản chép xếp ví dụ 1 vào ảo giác" là đúng.
  - "Code Tay Lại" không có trong bản chép (0 lần). Đây là tên video, khớp tiêu đề link ở 15:3, không phải lời nói.
- **Đối chiếu nội dung:** đoạn 💡 mới ở 15:111 khớp 14 §6 (14:117 "AI không nói xạo", video đăng 28/10). Câu 35–37 khớp 15 §0, §3, §4, §5, §7. Ô 🎬 trong LUONG-MINDSET trỏ 15 §4 là đúng mục có ví dụ CI/CD.
- **Bộ đếm:** tệp 10 có 37 `<details>` mở/đóng, đánh số liền 1–37. Bảng ở 00 có đúng 4 dòng nhãn. Các video được liệt kê là 7, nên đổi thành "Các video" là đúng. Lauren 09 vẫn 35 câu, khớp README.
- **Link tương đối:** tôi chạy script kiểm toàn bộ link trong 10 tệp đã sửa, không link nào gãy. Các số mục § (02 §3/§4, 07 §3, 08 §2, 14 §6, 15 §4) đều trỏ đúng nội dung.
- **Định dạng:** `<details>` và `<summary>` cân ở cả hai tệp tự kiểm; khối code đóng đủ; `git diff --check` sạch. Ký tự cây ├ └ │ ở quan-it/README.md:66–70 thẳng cột 25. Tệp là NFC nên độ rộng ký tự không lệch. Dòng 56 trong khối text của lauren-tan/README thụt lề giống dòng 54.
- **Thông tin riêng:** không có đường dẫn máy, tên dự án nội bộ hay tên khách trong các dòng thêm và các tệp đã sửa.

## Không kiểm được
- Tôi chưa mở repo gốc `poteto/verification-skill-example` hay `pstack` để xác nhận `SKILL.md` thật sự ghi `Launch → Doctor → Drive → Evidence → Cleanup`. Ghi chú mới ở 02:76 dựa hoàn toàn vào chi tiết này.
- Tôi chưa render thử trên GitHub. Kết luận về dấu `*` ở câu 36 là suy từ đặc tả CommonMark về khối HTML.
- Tôi chỉ đọc dòng 1 của bản chép lời; chưa đối chiếu với audio hay phụ đề YouTube. Tiểu sử Lauren cũng chưa kiểm.

Rủi ro: cả ba lỗi CHẶN đều sửa được bằng một hai chữ (bỏ vế LUONG-MINDSET, đổi "tầng" thành "phần", đặt lại nhãn câu 36). Nên soát lại sau khi sửa rồi mới commit.

---

# Vòng 2

KET-LUAN: DAT

Nhóm A (lauren-tan/ và README gốc): DAT
Nhóm B (chuẩn hoá bài 15 Quân IT): DAT

Vòng 2 không còn lỗi chặn. Tôi kiểm trên tệp hiện tại bằng `git diff`, không dựa vào bản kê của người làm.

## Ba lỗi chặn vòng 1 đã sửa đúng
- **A1, lauren-tan/docs/02:74–76:** ghi chú giờ viết "bài 07 §4 và 08 §3 dùng tên gốc", và đúng thật: 07:135 nằm trong §4 (Bước 7), 08:49 nằm trong §3 (Phần 4). Vế sai về LUONG-MINDSET đã bỏ. Tiêu đề §4 đổi thành `Match → Doctor → Launch & Drive → Evidence → Cleanup`, khớp danh sách ở dòng 82. Không có link `#anchor` nào trỏ vào tiêu đề này nên đổi không làm gãy gì.
- **A2, lauren-tan/docs/08:53:** đã thành "các phần 1–5". Tôi grep lại, không còn chữ "tầng" nào trong §3.
- **B1, quan-it/docs/10-tu-kiem.md:121–128:**
  - Câu 35, 36, 37 đều có nhãn đứng trước.
  - Ở câu 36, phần 🎬 khớp 15 §4 (lần chạy của người khác, hỏi lại mới nhận đã tự deploy thẳng lên infra). Phần 💡 "dạng ảo giác đáng sợ nhất" khớp 15:105.
  - Dấu `*…*` đã đổi thành `<i>…</i>`; thẻ `<i>` mở và đóng cân (1/1).

## Lỗi nhỏ vòng 1 đã sửa đúng
- lauren-tan/README:17, README:27 và 00:23 đã nói rõ `pstack` nằm trong `cursor/plugins`.
- 09 câu 7: đề giờ ghi "theo 02 §4".
- 09 câu 32: đề giờ hỏi "điểm ngọt", khớp đáp án và 08 §2.
- README gốc: ngày của lauren-tan là 06/11/2026.
- quan-it/README: nhánh compute giờ dẫn tới "tập trung", khớp 15 §0 và §7.
- quan-it/docs/00:49: ghi chú « » cho bài 14 khớp 14:9.

## Kiểm lỗi mới do lượt sửa sinh ra
- Link tương đối trong 11 tệp đã sửa: không gãy link nào.
- `<details>` / `<summary>`: 37/37 ở quan-it 10, 35/35 ở lauren-tan 09. Số câu liền mạch 1–37 và 1–35.
- `<b>`, `<code>`, `<i>` cân. Khối code đóng đủ. `git diff --check` sạch. Các tệp đều là NFC.
- Khối cây quan-it/README:49–70: mọi ký tự ├ └ │ nằm ở cột 8. Dòng nối ở 67 và 70 bắt đầu cột 25, thẳng với chữ sau nhãn nhánh. Dòng 69 dài 128 ký tự, dài nhất khối nhưng không vỡ lề.
- Thông tin riêng: dòng thêm không có `/home`, `luannt`, tên miền công ty hay `/Users/`.

## Lỗi CHẶN
Không có.

## Lỗi nhỏ (không chặn commit)
1. **quan-it/docs/00-nguon-va-cach-doc.md:51** (câu mới thêm vòng này)
   - Vấn đề: câu "Bài 14 và 15 có thêm nhãn phụ riêng (⚠️, 📄)" chưa chính xác.
     - Bài 14 không có 📄; bảng nhãn ở 14:6–11 chỉ có 🎬, « », ⚠️, 💡.
     - Bài 11 cũng có bảng nhãn riêng với ⚠️ (11:8), và bài 07, 12, 13 cũng dùng ⚠️.
   - Đề xuất: "Một số bài có nhãn phụ riêng, giải thích ở đầu bài: ⚠️ (11, 14, 15…), 📄 (15)."
2. **quan-it/README.md:70**
   - Vấn đề: nhãn 💡 đứng trước ý thứ nhất sau dấu `·`. Ý "\"xong\" phải kiểm được" (M4 bài 15, cũng là 💡) nằm sau dấu `·` kế tiếp nên có thể đọc như không còn thuộc 💡.
   - Đề xuất: viết "· 💡 bằng chứng … · \"xong\" phải kiểm được (cả hai là 💡)", hoặc gắn 💡 riêng cho ý sau.
3. **lauren-tan/docs/00-nguon-va-cach-doc.md:23**
   - Vấn đề: cột ghi chú vẫn viết "5 repo trọng tâm", trong khi README đã đổi thành "5 nguồn".
   - Mức độ: còn chấp nhận được nếu đếm `cursor/plugins` là một repo.
   - Đề xuất: đổi thành "5 nguồn trọng tâm" cho đồng bộ.
4. **lauren-tan/README.md:16 và 00:7** (có từ trước, người làm cố ý để lại)
   - Vấn đề: 🎙 của lauren-tan nghĩa là "gần nguyên văn, người đọc chưa tự đối chiếu được". README gốc định nghĩa 🎙 là "nguyên văn, đối chiếu được".
   - Cần chủ dự án chọn hướng: thêm một câu ngoại lệ ở README gốc, hoặc dùng nhãn riêng.

## Không kiểm được
- Tôi chưa mở repo gốc `poteto/verification-skill-example` / `pstack`. Vì vậy chưa xác nhận được `SKILL.md` thật sự ghi `Launch → Doctor → Drive → Evidence → Cleanup`, mà ghi chú 02:76 và câu 7 ở 09 dựa vào đúng chi tiết này.
- Tôi chưa render trên GitHub. Kết luận rằng `<i>` hiện đúng còn markdown trong `<details>` thì không là suy từ đặc tả CommonMark.
- Vòng này tôi không đọc lại bản chép lời. Các câu trích trong 10 và 15 không đổi so với vòng 1, khi đã khớp `grep -F` trên dòng 1. Bản chép chưa được đối chiếu với audio hay phụ đề YouTube.
