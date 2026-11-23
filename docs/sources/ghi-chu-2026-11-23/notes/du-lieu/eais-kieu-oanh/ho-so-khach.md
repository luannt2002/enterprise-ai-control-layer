# Hồ sơ khách: chị Kiều Oanh — kỹ sư R&D sơn gỗ hệ nước

> **Dữ liệu thật của khách, chỉ ở máy này.** Không đưa vào git, không dán ra dịch vụ ngoài. Riêng câu hỏi Zalo và đoạn tài liệu đã được duyệt gửi qua proxy cục bộ 18080 (A3).
> Soạn 28/10/2026, ghép từ:
> - tin Zalo của chị (27/10), 6 ảnh, đồ án tốt nghiệp;
> - research công khai về ngành (`00-PROMPT-CHO-EAIS.md` phần III–IV, `eais/research-them/`);
> - bản đồ nghiệp vụ `eais/ban-do/`;
> - phân tích sâu `eais/PHAN-TICH-SAU-NGHIEP-VU.md`;
> - các lượt đo EAIS.
>
> **Nhãn nguồn:**
> - **[THẬT]**: chị nói, hoặc thấy trong đồ án / ảnh.
> - **[RS]**: research công khai.
> - **[suy ra]**: người soạn suy luận, CHƯA hỏi lại chị.

---

## 0. Tóm tắt một đoạn

- **Chị là ai:** kỹ sư hoá polymer mới tốt nghiệp (06/2026). Chị làm R&D sơn phủ ở phòng thí nghiệm của một công ty hoá chất sơn: lên công thức, pha mẫu, đo, chỉnh lại cho tới khi đạt.
- **Dòng sản phẩm:** sơn gỗ hệ nước (thay sơn NC dung môi) và sơn hiệu ứng trang trí. Khách cuối của sơn gỗ là xưởng nội thất, phần lớn làm hàng xuất khẩu sang Mỹ / EU.
- **Chị đang dùng AI** để tra đặc tính nguyên liệu, gợi ý phương án công thức, tìm nguyên nhân khi mẫu không đạt. Chị tự nói: AI gợi ý gì cũng phải thử nghiệm lại.
- **Tài liệu chị đưa:** đồ án "sơn gỗ hệ nước Acrylic 1K" và một phiếu công thức nội bộ của công ty (mật).
- **Trợ lý EAIS ("Đen") đã bật thật cho phòng Zalo của chị từ 28/10.** Mức hiện tại:
  - **biết im tốt:** không bịa, không gán số nhầm sơn bóng / sơn mờ;
  - **trả lời câu chuyên môn còn yếu:** bộ câu kiểm giữ kín đạt khoảng 2/21 câu.
- **Ba việc chị nói là việc hằng ngày, bot đều CHƯA làm được:**
  - đọc TDS;
  - lên công thức theo chức năng nguyên liệu;
  - so 2 phương án / viết test report.

---

## 1. Chị là ai

| mục | nội dung | nguồn |
|---|---|---|
| Học vấn | Kỹ thuật Hoá học, chuyên ngành Hoá Polymer. Đồ án tốt nghiệp 06/2026, trường đại học kỹ thuật ở Đà Nẵng, làm nhóm 2 người | [THẬT] bìa đồ án; "Em học ngành Hóa" |
| Nghề | R&D sơn phủ: "nghiên cứu, thử nghiệm và phát triển công thức để tạo ra các loại sơn dùng cho nhà ở, trang trí nội thất" | [THẬT] tin seq 36 |
| Sản phẩm đang chạm | sơn gỗ; sơn hiệu ứng trang trí (rạn) | [THẬT] seq 43, ảnh 05 |
| Nơi làm | Phòng thí nghiệm của một công ty cổ phần hoá chất sơn (Minh Thanh). Đồ án dùng hệ mã nguyên liệu và nguyên liệu có sẵn của công ty. Ảnh 01 là phiếu TEST REPORT mang logo công ty | [THẬT] đồ án mục 2.1, 2.4; ảnh 01 |
| Chính thức hay thực tập, chức danh, ai duyệt công thức | **chưa biết** | câu 5 ở `03-CAN-XIN-THEM.md` |
| Kênh làm việc với trợ lý | Zalo, nhắn riêng (phòng 2 trên chat-crm) | [THẬT] |
| Cách chị giải thích nghề cho dân IT | "giống bên IT mình viết một chương trình rồi chạy thử… lỗi thì tìm nguyên nhân, sửa code rồi chạy thử lại" | [THẬT] seq 46 |

---

## 2. Công việc hằng ngày

### 2.1 Vòng R&D (ghép từ tin nhắn, ảnh 06 và đồ án)

```
[1] Nhận yêu cầu, chọn sản phẩm mục tiêu (bóng / mờ / hiệu ứng)            [suy ra: ai giao việc? chưa biết]
[2] Benchmark: đo mẫu thị trường ⇒ bộ tiêu chí                               [THẬT: đồ án Bảng 2.3–2.4]
[3] Đọc TDS tiếng Anh + công thức gợi ý của nhà cung cấp                      [THẬT: seq 37–38]
[4] Lên "đơn pha chế": chọn nguyên liệu theo CHỨC NĂNG, tỉ lệ %                [THẬT: ảnh 01, Bảng 2.5–2.6]
      └ dùng AI: đặc tính nguyên liệu, tương thích, phương án công thức
[5] Pha mẫu: thứ tự cho nguyên liệu, tốc độ khuấy 700 / 1000 / 2000 vòng/phút   [THẬT: đồ án 2.4]
[6] Kiểm sơn lỏng: độ mịn, độ nhớt (KU), pH, bọt                              [THẬT: ảnh 06]
[7] Kéo màng ⇒ đo màng: độ cứng bút chì, độ bóng, ráo mặt, chạm tay            [THẬT: ảnh 06]
[8] Không đạt ⇒ tìm nguyên nhân (thành phần / tỉ lệ / tương tác) ⇒ chỉnh ⇒ về [4]
      └ dùng AI: phân tích kết quả test, nguyên nhân, hướng chỉnh — luôn kiểm chứng bằng thực nghiệm
[9] Đạt ⇒ lưu mẫu ⇒ kiểm lại tính chất ⇒ kết luận                              [THẬT: ảnh 06]
[10] Thử trên bề mặt thật: màu, bóng, bám dính, độ bền; hiệu ứng trang trí     [THẬT: seq 43, ảnh 04–05]
[11] Ghi phiếu test report, so 2 phương án (ví dụ 2 mã nhựa)                   [THẬT: ảnh 01]
```

### 2.2 Lời chị về chỗ khó nhất (nguyên văn)

> "Quan trọng nhất là phải xác định được chất nào có thể kết hợp với chất nào, tỷ lệ bao nhiêu thì phù hợp… khi kết hợp các nguyên liệu, chúng có thể hỗ trợ nhau nhưng cũng có thể gây ra những vấn đề không mong muốn." — seq 38

> "những đề xuất của AI vẫn cần được đánh giá và kiểm chứng bằng thực nghiệm chứ không thể chỉ dựa vào kết quả AI đưa ra được." — seq 39

### 2.3 Thiết bị và tiêu chuẩn chị dùng [THẬT: đồ án Bảng 2.2, mục 1.4]

- **Thiết bị:**
  - thước độ mịn Hegman;
  - cốc nhớt Iwata, máy đo KU;
  - máy đo bóng 3 góc (20° / 60° / 85°);
  - máy đo thời gian khô;
  - bộ bút chì độ cứng;
  - thước kéo màng, bàn hút chân không;
  - máy khuấy phân tán (thấy trong ảnh 05).
- **Tiêu chuẩn:**
  - ISO 15184 (độ cứng bút chì);
  - ISO 2813 (độ bóng, GU);
  - ASTM D5895 (thời gian khô);
  - ASTM D1210 (độ mịn).
- **Chưa biết lab có những gì khác** (cắt ô bám dính, buồng lão hoá, máy đo màu): câu 11.

---

## 3. Tri thức và dữ liệu chị đang có

### 3.1 Đồ án "Nghiên cứu phát triển sơn gỗ hệ nước Acrylic một thành phần" (06/2026) [THẬT]

- **Đối tượng:** sơn phủ **bóng** và **mờ** 1K hệ nước cho gỗ nội thất. Đối chứng với sơn nước 1K thị trường và sơn NC thị trường.
- **Chuỗi chỉnh công thức** (tri thức quý nhất, đúng dạng "lỗi → nguyên nhân → sửa → kết quả"):

| vòng | sản phẩm | gặp gì | đồ án giải thích | sửa | kết quả |
|---|---|---|---|---|---|
| 0 | bóng | bọt khí lớn không tự vỡ | MT-902 chủ yếu xử lý vi bọt | +0.2 % MT-024 (phá bọt polysiloxane) | bọt giảm |
| 1 | bóng | còn ít bọt | phá bọt chưa đủ | MT-024 lên 0.3 % | hết bọt, nhưng **sơn lên gỗ bị hố bom** |
| 2 | bóng | hố bom | polysiloxane làm chênh sức căng bề mặt | +0.2 % W-6169 (thấm ướt organosilicon) | hết hố bom; chưa mướt tay |
| 3 | bóng | chưa mướt tay | — | +2 % Wax 2516 | phẳng mịn, trơn láng |
| 1 | mờ | độ cứng thấp (3B–2B) | Tg nhựa PA-4853 (47 ℃) cao hơn PA-4855 (34 ℃) | đổi nhựa | 2B–B |
| 2 | mờ | vẫn mềm | wax hạt nhỏ tăng chống trầy | Wax 2546 → 2515 | B–HB |

- **Bài học nghề thấy trong chuỗi** [suy ra]:
  - sửa một lỗi có thể đẻ ra lỗi khác (phá bọt mạnh ⇒ hố bom);
  - thêm phụ gia thì bớt nước để tổng vẫn 100 %.
- **Kết luận đồ án:**
  - sơn nước đạt độ bóng / mờ / độ cứng tiệm cận NC;
  - **điểm yếu là thời gian ráo mặt** (nước khó bay hơi, phụ thuộc nhiệt độ / độ ẩm) và độ cứng còn thấp hơn NC;
  - hướng tiếp: acrylic–PU tự liên kết ngang, tối ưu trợ tạo màng (giảm MFFT), đóng rắn kép UV, thử chịu nước / hoá chất / mài mòn.
- **Chỗ dữ liệu phải cẩn thận:**
  - thời gian chạm tay của mẫu mờ ghi **13 phút ở Bảng 3.10 nhưng 23 phút ở Bảng 3.12** (mâu thuẫn thật);
  - tỉ lệ MT-902 / MT-024 đổi chiều giữa Bảng 2.6 và 3.8 mà không giải thích;
  - Bảng 3.3 cộng ra 100.1;
  - vài lỗi đánh máy (ISO 151184).
- **17 phụ lục TDS là ảnh**, không có chữ. Bot chưa đọc được.

### 3.2 Phiếu công thức nội bộ công ty (ảnh 01) — MẬT [THẬT]

- Phiếu TEST REPORT so 2 mã nhựa acrylic PA4855 / PA4867 cho sơn phủ **bóng** (đủ trang) và sơn phủ **mờ** (trang 2 bị cắt).
- Hai cột bóng khác nhau đúng một chỗ: chất tạo đặc U6105 1.00 → 0.50, bù bằng nước / BCS.
- **Không phải công thức của đồ án.** Khác nhựa, khác phụ gia. Bot phải tách bạch, không trộn số.
- Chủ dự án đã quyết: nạp vào kho, chỉ vai của chị xem được. Kết quả test của 2 phương án thì **chưa có**.

### 3.3 Ảnh 02–06 [THẬT, chép tay, chưa được chị xác nhận]

- **02–03:** 4 hũ mẫu sau pha (2 trắng đục, 2 trong vàng / hổ phách). Chưa biết là mẫu gì.
- **04:** tấm thử sơn đỏ rất bóng.
- **05:** hộp phủ sơn rạn đỏ–vàng; phía sau là phòng thí nghiệm (máy khuấy, máy đo, kệ mẫu).
- **06:** sơ đồ phương pháp nghiên cứu = vòng R&D ở mục 2.1.

### 3.4 Thuật ngữ của chị

"ráo mặt", "chạm tay", "hố bom", "láng mặt", "căng mặt" (mơ hồ — câu 19a), "BCS" (butyl glycol? — câu 19a). Bot có bộ từ điển 45 thuật ngữ + 44 viết tắt Việt ↔ Anh trong pack.

---

## 4. Môi trường làm việc

### 4.1 Văn hoá phòng R&D sơn [RS + suy ra]

- **Bảo mật công thức là văn hoá nghề.**
  - Đồ án cố ý mã hoá nguyên liệu "để bảo mật thông tin thương mại" [THẬT].
  - Thường có NDA, không dán công thức đầy đủ ra chat / AI công cộng [suy ra].
  - Luật SHTT chỉ bảo hộ bí mật kinh doanh khi công ty có biện pháp bảo mật [RS].
  - ⇒ Trợ lý không bao giờ đòi chị dán công thức đầy đủ.
- **Sổ tay thí nghiệm, lưu mẫu:** ghi theo mã mẻ, lưu mẫu ướt + tấm màng khô, ghi lô nguyên liệu (COA) để truy khi khiếu nại [suy ra].
- **An toàn lab sơn nước:**
  - nguồn hại: bụi TiO2 / bột độn, amin trung hoà, chất bảo quản isothiazolinone (gây mẫn cảm da), chất trợ tạo màng;
  - bảo hộ: kính, găng nitrile, khẩu trang, tủ hút.
  - Luật Hoá chất 2025 bắt buộc huấn luyện và bảo hộ [RS].
- **Nhịp:** nhiều doanh nghiệp nội làm thứ Hai – thứ Bảy. Áp lực giá rất lớn vì cạnh tranh hàng Trung Quốc và nguyên liệu tăng giá [RS].

### 4.2 Chị làm việc với ai, nói chuyện gì [RS + suy ra]

| với ai | chủ đề |
|---|---|
| Sếp / trưởng phòng R&D | duyệt công thức, chi phí, tiến độ, báo cáo, benchmark đối thủ |
| QC | tiêu chuẩn thành phẩm, mẻ lệch chuẩn (nhớt, màu, mịn, bóng), mẫu lưu, COA |
| Sản xuất | thứ tự nạp liệu, scale-up khác lab, bọt, lắng, tách lớp khi lưu kho |
| Kinh doanh | khách đòi "rẻ hơn X %", "khô nhanh hơn", "giống mẫu đối thủ"; khiếu nại |
| Nhà cung cấp (thường bằng tiếng Anh) | TDS, SDS, COA, công thức gợi ý, mẫu thử, nguyên liệu thay thế rẻ hơn (R&D phải thẩm định) |
| Xưởng gỗ (tổ trưởng sơn, QA nhà máy nội thất) | lỗi trên chuyền phun, tỉ lệ pha, thời gian khô, bám dính, giấy test cho người mua nước ngoài |
| Lab ngoài / tổ chức chứng nhận | test chì, VOC, chỉ tiêu hợp quy |

---

## 5. Ngành và thị trường quanh chị [RS — chỉ số có nguồn, có năm]

### 5.1 Ngành sơn Việt Nam

- **Năm 2023** (VPIA, qua B&Company):
  - giá trị sản xuất 1.559 triệu USD, 454 triệu lít;
  - **sơn gỗ khoảng 20 % thị phần**;
  - so với 2022, sơn gỗ giảm 29 %.
- **Đầu 2024** (VPIA): sơn gỗ +25 % so với cùng kỳ.
- **Cấu trúc:**
  - khoảng 70 % nguyên liệu nhập khẩu;
  - khoảng 70 doanh nghiệp FDI nắm 65 % thị phần;
  - lo lớn nhất của doanh nghiệp nội là hãng Trung Quốc chuyển sản xuất sang Việt Nam.
- **Xu hướng:** sơn tường đã chủ yếu là hệ nước. Áp lực chuyển dung môi → hệ nước nằm ở **sơn gỗ và sơn công nghiệp** — đúng mảng của chị [suy ra].

### 5.2 Ngành gỗ nội thất — khách của sơn gỗ

- **Năm 2025:** gỗ và sản phẩm gỗ xuất khẩu đạt **17,2 tỷ USD**; Mỹ chiếm khoảng 55 %, Nhật hơn 2,1 tỷ.
- **Thuế Mục 232 của Mỹ:** đang áp 25 % lên tủ bếp / tủ phòng tắm / ghế bọc. Lộ trình tăng thêm đã hoãn sang 1/1/2027.
- **Vùng tập trung:** TP.HCM (gồm Bình Dương cũ), Đồng Nai, và Gia Lai (gồm Bình Định cũ). Bình Định cũ là cụm khách gần miền Trung nhất [suy ra].

### 5.3 Quy định chị sẽ phải biết

- **Việt Nam:**
  - Luật Hoá chất 2025 (hiệu lực 1/1/2026; SDS 16 mục theo Thông tư 01/2026);
  - QCVN 08:2020/BCT chì trong sơn: ≤ 600 ppm, tiến tới ≤ 90 ppm từ khoảng 7/2027;
  - QCVN 16:2023/BXD: VOC sơn tường nhũ tương ≤ 50 g/L;
  - QCVN 19:2024 khí thải.
- **Xuất khẩu:**
  - Mỹ: 16 CFR 1303 (chì 90 ppm), TSCA Title VI (formaldehyde ván);
  - EU: REACH mục 77 (formaldehyde đồ gỗ ≤ 0,062 mg/m³ từ 6/8/2026), Decopaint (VOC vecni hệ nước 130 g/L);
  - đồ chơi gỗ: EN 71-3.
- Chi tiết và nguồn: `00-PROMPT-CHO-EAIS.md` phần III mục 2–3, `eais/research-them/RS2-*.md`.

### 5.4 Nghề và lộ trình [RS: tin tuyển dụng thật 2026 + suy ra]

- **Lương tham khảo:** kỹ sư R&D sơn từ 8–15 triệu (người mới) tới 17–25 triệu (3 năm kinh nghiệm).
- **Kỹ năng hay được đòi:**
  - đọc tài liệu tiếng Anh;
  - thực hành lab;
  - phân tích dữ liệu, trình bày bảng / đồ thị;
  - giao tiếp với thợ xưởng;
  - SDS / SAP (ở hãng FDI).
- **Lộ trình:** nhân viên lab (0–2 năm) → formulator / kỹ sư R&D (2–5 năm) → trưởng nhóm / trưởng phòng R&D (cần hiểu ISO và quản lý chất lượng). Hai nhánh rẽ: technical service (đi xưởng khách), technical sales (bên nhà cung cấp).

---

## 6. Chị cần gì ở trợ lý

| nhu cầu | nguồn |
|---|---|
| Tra chức năng / đặc tính nguyên liệu, khả năng tương thích | [THẬT] seq 39 |
| Gợi ý phương án công thức và hướng chỉnh khi mẫu không đạt — luôn kèm "cần thử nghiệm" | [THẬT] seq 39 |
| Phân tích kết quả test, tìm nguyên nhân (ví dụ độ bóng / bám dính chưa đạt) | [THẬT] seq 39 |
| Đọc TDS tiếng Anh của nhà cung cấp | [THẬT] seq 37–38 |
| Không bịa số; không chắc thì nói không chắc | [THẬT] seq 39 + persona "Đen" |
| Việc nào tốn thời gian nhất / muốn bot làm hộ nhất | **chưa hỏi** (câu 8) |
| Mấy câu chị đã hỏi AI thật gần đây | **chưa có** (câu 9) |

---

## 7. Trợ lý EAIS hiện giúp chị được gì (đo 27–28/10)

### 7.1 Đường đi thật (bật từ 28/10 09:04)

```
Zalo của chị ─► chat-crm ─► cầu 18190 ─► phòng 2 ─► EAIS 18580 (kho 64 tài liệu, model qua proxy cục bộ)
                                       └► phòng khác ─► model thuần, persona "Đen"
```

- **Còn thiếu một mắt xích:** chat-crm mới chỉ chuyển tin NHÓM có tag. Tin nhắn riêng của chị tới bot khi chat-crm làm luật từ gọi bot ("Đen ơi", "@Đen").
- **Lưới an toàn đang chạy:**
  - không đủ căn cứ thì im;
  - chặn câu gán số của sơn mờ cho sơn bóng (và ngược lại), hay lẫn phiếu công ty với đồ án;
  - kiểm số phải có trong tài liệu;
  - câu do model viết mang nhãn "Diễn đạt lại từ tài liệu…";
  - câu có chuỗi giống mật khẩu / khoá không gửi ra model.

### 7.2 Theo từng việc (phân tích KO-7, tự chấm trên bộ dev)

| việc của chị | mức |
|---|---|
| So mẫu thí nghiệm với thị trường / NC | **hỗ trợ** |
| Tra lý thuyết nền, kết luận đồ án | **hỗ trợ** |
| Tra công thức đồ án; xử lý lỗi màng; tra kết quả thí nghiệm; phương pháp đo; quy trình pha; sơn hiệu ứng (chỉ tri thức chung) | một phần |
| Tra phiếu công ty; lập / chỉnh công thức mới; **đọc TDS**; chức năng phụ gia; **so 2 công thức**; **tính toán** (tổng 100 %, % → gam); **viết test report**; quy định / xuất khẩu | **chưa** |
| Biết im với câu ngoài kho; giữ bí mật ảnh 01 | **hỗ trợ** |

### 7.3 Đo mù (bộ câu kiểm giữ kín 28 câu, `holdout/SO-DANG-KY.md`)

| | lượt 1 (trước sửa) | lượt 3–4 (sau sửa) |
|---|---|---|
| câu cần trả lời đúng | 1 / 21 | 2 / 21 |
| câu phải im đúng | 6 / 7 | 6–7 / 7 |
| câu bịa | 1 | 0–1 |

- **Gốc trượt chính:** truy hồi ra sai đoạn; bước phân loại câu chặn nhầm; kho thiếu dữ liệu (TDS là ảnh, kết quả test phiếu công ty không có).
- **Sửa tận gốc phần truy hồi** cần tìm kiếm theo nghĩa (embedding). Việc này gửi chữ tài liệu ra dịch vụ ngoài, **chờ chủ dự án quyết**.

---

## 8. Ranh giới dữ liệu

- Chị đồng ý đưa tin nhắn công việc, 6 ảnh và đồ án vào kho; chỉ trên máy (A1).
- Ảnh 01 (công thức công ty) được nạp, chỉ vai của chị xem.
- Được gửi qua proxy cục bộ 18080 (A3). Dịch vụ ngoài khác (embedding, rerank, OCR online) phải hỏi trước.
- **KHÔNG vào repo EAIS công khai:** kho, pack, ảnh, đồ án, bộ câu đều nằm ở `notes/eais/z-luannt-eais-case-kieu-oanh/`.
- Đồ án là bài chung của 2 người. Bạn cùng làm có cần biết không: chưa hỏi.

---

## 9. Còn chưa biết — nên hỏi chị (xếp theo giá trị)

1. **Việc nào tốn thời gian nhất, muốn bot làm hộ nhất; 3–5 câu chị đã hỏi AI thật gần đây** (câu 8–9). Hiện bộ đo lệch về "tra đồ án", gần như không đo đọc TDS / so công thức / tính toán.
2. **Bot không chắc thì im hẳn, hay gợi ý kèm cảnh báo "chưa có căn cứ, cần thử nghiệm"?** (câu 21). Quyết định này mở đường model trả lời chung khi kho không có.
3. **Có TDS bản PDF có chữ** của các nguyên liệu không? (câu 18). Không có thì phải OCR; OCR cần chủ dự án duyệt.
4. **Kết quả test 2 phương án PA4855 / PA4867 và trang 2 của ảnh 01** (câu 15).
5. **Số đo chị có mà đồ án chưa ghi:** tuổi màng khi đo, MFFT, bám dính, chịu nước / chịu cồn (câu 19b).
6. **Mâu thuẫn 13 / 23 phút; MT-902 / MT-024 đổi chiều** là cố ý hay nhầm? (câu 16–17).
7. **Có cần bot tính toán không:** tổng 100 %, quy % → gam cho mẻ X g, so 2 công thức (câu 22).
8. **Chức danh, chính thức / thực tập, ai duyệt công thức, dòng sản phẩm đang làm, yêu cầu đến từ đâu** (câu 5–7).
9. **Sơn rạn:** kiểu "kẹp" (nền → lớp tạo rạn → phủ) hay nền tan nước; có quy trình viết ra không (câu 14).
10. **"Căng mặt" khác "láng mặt" thế nào; "BCS" có phải butyl glycol** (câu 19a).

Danh sách đầy đủ: `03-CAN-XIN-THEM.md`.

---

## 10. Tệp liên quan

| tệp | nội dung |
|---|---|
| `00-PROMPT-CHO-EAIS.md` | toàn bộ dữ liệu thật (phần II) + research ngành / nghề / kỹ thuật (phần III–IV) |
| `03-CAN-XIN-THEM.md` | 31 câu cần hỏi |
| `eais/ban-do/01–08` | bản đồ nghiệp vụ, domain, dữ liệu, quy trình, kịch bản, cơ hội AI, lỗi, ca kiểm |
| `eais/PHAN-TICH-SAU-NGHIEP-VU.md` | mổ từng câu trượt, danh sách sửa xếp hạng |
| `eais/research-them/` | 11 tài liệu research bổ sung (phụ gia, lỗi màng, VOC, SDS, xuất khẩu, an toàn lab…) |
| `holdout/SO-DANG-KY.md` | sổ chạy bộ câu kiểm giữ kín (chỉ số tổng) |
| `notes/eais/z-luannt-eais-base-core-changelog.md` | nhật ký mọi bước dựng và đo |
