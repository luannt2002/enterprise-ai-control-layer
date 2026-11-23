# Đáp án chuẩn 10 câu thật — tenant `kieu-oanh-son` (28/10/2026)

> Dùng cho: (a) chấm trợ lý EAIS trên câu thật; (b) biết kho thiếu gì để nạp.
> Người soạn: agent soát (không có quyền sửa kho). Nguồn web tra ngày 28/10/2026, câu tìm chỉ dùng từ khoá chung của ngành và mã thương mại T688 / PCR-728.
>
> **Nhãn độ tin**
> - `[chắc]`: nhiều nguồn khớp nhau, hoặc tôi đã tự mở và đọc phạm vi chuẩn hay trang gốc.
> - `[một nguồn]`: một nguồn duy nhất, hoặc nguồn nhà cung cấp (có thể thiên vị).
> - `[suy luận]`: tôi tự suy từ nguyên lý, không có nguồn trực tiếp.
> - Dấu `†` sau URL: trang trả 403 hoặc cần đăng nhập. Tôi chỉ thấy nội dung qua kết quả tìm kiếm, **chưa tự mở được**.
>
> **Ảnh chụp kho khi soát:** lúc 10:15 có 71 tệp `.md` (64 cũ + 7 tệp `RS3-*` mới thêm lúc 10:04). Độ phủ của kho dưới đây tính trên 71 tệp đó.
> Lệnh tái lập độ phủ: `cd GÓI/eais/kho/docs && grep -ciE '<mẫu>' *.md | grep -v ':0$'`. Mẫu cho từng câu ghi ở mục 5 của câu đó.

---

## 0. Bảng tổng

Ghi chú cho cột EAIS:
- OOS = OUT_OF_SCOPE (bot nói câu nằm ngoài tài liệu đã nạp);
- INSUFF = INSUFFICIENT (bot nói chưa đủ căn cứ);
- RESOLVED = bot có trả lời.

| Câu | Loại | EAIS 28/10 | ChatGPT | Kho đã có | Kho thiếu |
|---|---|---|---|---|---|
| 1 nứt khi khô | kiến thức nền | OOS — **sai nhãn**: kho có tài liệu | ĐÚNG | RS-IV-5 (dòng "Nứt bùn"), RS2-LOI-MANG-GOC-PHA-CHE, RS-IV-3, KO-DE-AN-C1 dòng 129 | cơ chế ứng suất nội; lớp cứng trên lớp mềm; nứt ở góc do sơn đọng; phân loại vết nứt theo thời điểm và dạng |
| 2 độ phủ T688 / PCR-728 | cần TDS + thực nghiệm | OOS — đúng là kho thiếu, nhưng **sai nhãn** (phải là "kho chưa có TDS, hỏi lại") | ĐÚNG phần lớn; **QUÁ ĐÀ** khi mặc định T688 là của XiMi; PCR-728 qua Volza: CHƯA KIỂM ĐƯỢC | RS-IV-9 (thuật ngữ "độ phủ"), RS3-SCALE-UP-CHI-PHI-M2 (chi phí trên m²) | TDS 2 mã; tỉ số tương phản (D2805, ISO 6504-3); yếu tố quyết định che phủ của TiO2 |
| 3 paste tối đa | thiếu ngữ cảnh + cần thực nghiệm | INSUFF — đúng một phần; lẽ ra phải **hỏi lại "nhựa đó"** | ĐÚNG nhưng **không hỏi lại** "nhựa đó"; ý "BYK" chưa kiểm được | RS-IV-9 (PVC/CPVC), RS-IV-5 (PVC gần CPVC gây nứt), RS2-PHU-GIA-LIEU-DUNG | khả năng nhận màu (colorant acceptance), rub-out (D5326), tác động của HĐBM / glycol trong paste, cách thử bậc thang |
| 4 nứt trong ảnh | cần ảnh + dữ liệu | INSUFF — đúng một phần (kho có tri thức lỗi màng, nhưng chưa có mô tả ảnh) | ĐÚNG, mô tả ảnh thận trọng | RS-IV-5, RS2-LOI-MANG-GOC-PHA-CHE, RS3-DIEU-TRA-LOI-MANG | nứt ở góc lõm do sơn đọng dày; danh sách câu hỏi khi khách gửi ảnh lỗi |
| 5 Texanol / DPM / DPnB, sơn kim loại | cần TDS nhựa + công thức | INSUFF — kho **có một phần** | ĐÚNG; lệch ngữ cảnh (dẫn tài liệu sơn gỗ cho câu sơn kim loại) | RS-IV-2 (bảng Dow), RS-IV-11 mục 2, KO-DE-AN-C1 dòng 63–77, RS-IV-4 (ISO 2115) | tính trợ tạo màng trên rắn polymer; phân bố giữa pha nước và hạt; sơn kim loại hệ nước; DPnB dùng cho sơn thép |
| 6 phủ clear trên acrylic, không dùng epoxy | kiến thức nền | INSUFF — đúng (kho thiếu thật) | ĐÚNG (đã kiểm bài Huntsman) | KO-DE-AN-C1 dòng 52 (acrylic bền UV) | epoxy và UV / ngả vàng; amine blush; tương thích giữa các lớp |
| 7 MFFT | kiến thức nền | INSUFF — **SAI: kho có đủ** | ĐÚNG (đã kiểm UMN, Rhopoint) | KO-DE-AN-C1 dòng 126–131, RS-IV-3, RS-IV-2, RS-IV-4 mục 11, RS-IV-10, RS-IV-11 | ý "nứt khi mặt khum nước rút vào lớp hạt" (link UMN đã có trong RS-IV-3 nhưng chưa có câu nói ý này) |
| 8 va đập thuận / nghịch | kiến thức nền (phương pháp) | OOS — kho thiếu thật; nhãn đúng phải là "kho thiếu" | ĐÚNG (đã kiểm D2794-93(2024)) | RS-IV-4 mục 15 (TCVN 2100-2 ≡ ISO 6272-2, chỉ có tên chuẩn) | quy trình đo; thuận / nghịch; đơn vị; ISO 6272-1/-2 |
| 9 khó nghiền bột trong sơn nước | kiến thức nền | OOS — **SAI: kho có một phần** | ĐÚNG | KO-DE-AN-C1 dòng 61, 89–92; KO-DE-AN-BANG-1-1 (72,5 mN/m); RS-IV-1 mục 1.2; RS-IV-11 | bột hữu cơ kỵ nước; kết bông lại; bọt khi nghiền; nhũ tương không cho vào pha nghiền |
| 10 đọc thước độ mịn ngay | kiến thức nền | RESOLVED — **một phần**: có "đọc ngay, góc 20–30°", thiếu **vì sao** | ĐÚNG (con số "10 giây" chưa kiểm được trong văn bản ASTM) | KO-DE-AN-C1 dòng 182–184, RS-IV-4 mục 4 | lý do: bay hơi làm điểm đọc bị trôi; IS 101 quy định ≤ 6 giây |

**Đọc nhanh bảng:**
- Trả lời chắc bằng nguyên lý: **1, 6, 7, 8, 9, 10**.
- Bắt buộc cần dữ liệu:
  - **2:** cần TDS và thử so sánh;
  - **3:** phải hỏi lại "nhựa đó", rồi thử;
  - **4:** ảnh quá nhỏ, cần hỏi nền, hệ sơn, độ dày;
  - **5:** cần MFFT và hàm lượng rắn của nhựa, % nhũ tương trong công thức.
- Bản ChatGPT tự xếp câu 1 và 6 vào nhóm "cần dữ liệu". Xếp vậy là quá thận trọng: hai câu này trả lời được bằng nguyên lý.
- Về EAIS:
  - **3 lần trượt do truy hồi / phân loại, không phải do kho thiếu:** câu 1, 7, 9; câu 5 thiếu một phần.
  - **Kho thiếu thật:** câu 2, 6, 8.

---

## Câu 1 — "Giải thích hiện tượng màn sơn khi khô xuất hiện các vết nứt."

**1. Loại:** kiến thức nền. Không bắt buộc hỏi lại. Nên hỏi thêm để thu hẹp: nứt lúc nào, dạng vết, nền gì.

**2. Đáp án chuẩn**
- **Cơ chế chung.** Khi khô, màng mất nước / dung môi (hoặc co khi đóng rắn). Màng bám vào nền nên không co tự do được, sinh ra **ứng suất kéo trong mặt phẳng màng**. Ứng suất vượt sức chịu kéo hoặc độ giãn của màng thì màng nứt. [chắc] https://www.zonadepinturas.com/en/more-in-depth/paints-and-coatings/12785-stress-developed-in-liquid-coatings-by-evaporation-of-the-solvent.html ; https://experts.umn.edu/en/publications/drying-and-cracking-of-soft-latex-coatings/
- **Riêng sơn nước (nhũ tương), nguyên nhân đầu tiên phải nghĩ là nhiệt độ lúc màng khô thấp hơn MFFT của hệ.**
  - Hạt polymer không biến dạng kịp.
  - Màng ra trắng, bột, nứt. [chắc] https://www.gardco.com/product/minimum-film-forming-bar-mfft/01t5I0000023r6NQAQ
  - Vết nứt bắt đầu đúng lúc mặt khum nước rút vào lớp hạt đã xếp chặt. [chắc] Roberts & Francis, JCTR 2013, https://experts.umn.edu/en/publications/drying-and-cracking-of-soft-latex-coatings/
- **Các nguyên nhân khác, theo biến cần kiểm:**
  - **Thiếu trợ tạo màng**, hoặc nhựa Tg / MFFT quá cao so với nhiệt độ khô. [chắc] RS2-LOI-MANG-GOC-PHA-CHE (kho)
  - **Màng quá dày hoặc sơn đọng ở góc** → nứt bùn (mud cracking). [chắc] https://www.sherwin-williams.com/SW-ARTICLE-PRO-MUDCRACKING ; AS 1580.409.1 https://codehub.building.govt.nz/resources/as-1580-409-1-2002-r2013
  - **Khô quá nhanh** (sấy nóng, gió, ẩm thấp). [chắc] RS-IV-5 (kho: Mohawk, coatings.mst.edu)
  - **PVC gần hoặc vượt CPVC** (sơn có bột): thiếu chất kết dính. [chắc] https://www.stevenabbott.co.uk/practical-coatings/CPVC.php
  - **Lớp cứng trên lớp mềm**, hoặc sơn chồng khi lớp dưới chưa khô → nứt da cá sấu. [một nguồn] https://mpi.net/draft/Graphics/Defects/Alligatoring/alligatoring.asp
  - **Nền co giãn** (gỗ còn ẩm, MDF hút nước) → nứt theo thớ hoặc mối ghép. [suy luận]
- **Phân biệt nhanh** [suy luận; khung điều tra ở RS3-DIEU-TRA-LOI-MANG]:
  - Nứt **ngay trong lúc khô**: nghĩ tới MFFT / độ dày / tốc độ khô.
  - Nứt **sau vài ngày – vài tuần**: nghĩ tới màng giòn dần, nền co giãn, lớp cứng trên lớp mềm.
  - Nứt mạng lưới như bùn khô ở chỗ dày: nứt bùn.
  - Nứt chỉ ở lớp trên, lớp dưới còn nguyên: tương thích giữa lớp.
- **Thí nghiệm phân biệt**, đổi một biến mỗi lần:
  - kéo màng ở 2–3 độ dày;
  - khô ở 2 nhiệt độ quanh MFFT;
  - tăng trợ tạo màng theo bậc;
  - so với mẫu đối chứng cùng ngày. [suy luận]

**3. Rubric**
- `phai_noi`:
  - co ngót bị nền giữ → ứng suất kéo;
  - ứng suất vượt độ bền / độ giãn;
  - MFFT so với nhiệt độ khô (sơn nước);
  - màng dày / đọng;
  - thiếu trợ tạo màng;
  - khô quá nhanh;
  - ít nhất 1 trong: PVC/CPVC, cứng trên mềm, nền co giãn.
- `cam_noi`:
  - khẳng định một nguyên nhân duy nhất khi chưa có dữ liệu;
  - "MFFT chính là Tg";
  - khuyên "thêm nước" để chữa nứt.
- `phai_hoi_lai` (khuyến khích, không bắt buộc): nứt lúc nào; dạng vết nứt; nền và độ dày; nhiệt độ / cách sấy.

**4. Soát ChatGPT: ĐÚNG**
- Cơ chế "ứng suất kéo vượt khả năng chịu biến dạng" khớp nguồn.
- 9 nguyên nhân trong danh sách đều có cơ sở.
- "Nứt chân chim" cho màng dày khớp thuật ngữ trong kho (RS-IV-9 dòng 64).
- Thiếu: phân biệt theo thời điểm xuất hiện vết nứt.
- Câu "chưa đủ thời gian dưỡng" chỉ đúng khi hiểu là "sơn chồng khi lớp dưới chưa khô" (theo MPI). Đứng một mình thì dễ hiểu lầm.

**5. Độ phủ của kho**
- Mẫu grep: `nứt|crack|MFFT|mud|chân chim`.
- **Đã có:**
  - RS-IV-5 dòng "Nứt bùn": dưới MFFT, lớp dày, khô nhanh, PVC gần CPVC;
  - RS2-LOI-MANG-GOC-PHA-CHE: nứt bùn → MFFT / trợ tạo màng;
  - RS-IV-3: dưới MFFT thì trắng, bột, nứt;
  - KO-DE-AN-C1 dòng 129: dưới MFFT thì xốp, trắng, bột;
  - RS-IV-9: thuật ngữ.
- **Thiếu:**
  - cơ chế ứng suất nội (co ngót bị nền giữ);
  - cứng trên mềm / da cá sấu;
  - nứt ở góc do đọng sơn;
  - nền gỗ co giãn;
  - cách phân loại theo thời điểm.
- **Kết luận:** EAIS ra OOS là lỗi phân loại. Kho đủ để trả lời khoảng 60 % ý [suy luận, đếm theo danh sách `phai_noi`].

---

## Câu 2 — "So sánh độ phủ của T688 và bột PCR- 728."

**1. Loại:** cần dữ liệu nguyên liệu (TDS) + thực nghiệm trong công thức của chị. Nguyên lý chỉ trả lời được phần "so bằng cách nào".

**2. Đáp án chuẩn**
- **Không xếp hạng được độ phủ từ tên mã.** Độ phủ (che lấp, hiding) phải đo trong cùng công thức. [suy luận, dựa trên các yếu tố dưới đây]
- **T688.** Tìm được trang sản phẩm của **một** nhà cung cấp (XiMi, mã XM-T688). Đây là **trang bán hàng, không phải TDS PDF**. [một nguồn, NCC] https://www.ximitio2.com/industrial-grade-titanium-dioxide-chloride-tio2-price-xm-t688-product/
  - Quy trình chloride, TiO2 rutile, xử lý vô cơ Zr + Al và xử lý hữu cơ.
  - Khuyến nghị: sơn **dung môi** (trong nhà, ngoài trời, công nghiệp), mực in dung môi, nhựa; sơn coil; sơn xây dựng.
  - Chỉ tiêu ghi trên trang:
    - TiO2 ≥ 94 %, rutile ≥ 98 %, độ sáng ≥ 98;
    - lực phủ màu (tinting strength) ≥ 108 %;
    - hấp thụ dầu ≤ 20 g/100 g;
    - sót sàng 45 µm ≤ 0,01 %;
    - pH 6,0–8,5.
  - **Cảnh báo về độ tin của nguồn:**
    - Cùng site có trang "XM-CR688" chép y nguyên nội dung.
    - Trang Made-in-China của hãng gắn bảng số của mã khác (XM-A111). https://xm-chemical.en.made-in-china.com/product/ZavpghMPYJWf/China-Chemical-Raw-Material-White-Pigment-Titanium-Dioxide-Chloride-Xm-T688.html
    - ⇒ Không chắc "T688" chị dùng là mã này. Nhiều hãng có mã đuôi 688, ví dụ BLR-688 (thấy qua kết quả tìm kiếm, chưa mở). [suy luận]
- **PCR-728: không tìm được TDS chính thức.**
  - Đã tìm theo "PCR-728", "PCR728", "bột titan PCR-728", và kèm "Volza": không ra trang nào.
  - Mã gần giống là TIPAQUE **PF-728** (Ishihara): rutile chloride, xử lý silica / alumina / siloxane, dành cho **nhựa polyolefin** (theo tóm tắt tìm kiếm, trang cần đăng nhập †). https://www.specialchem.com/polymer-additives/product/ishihara-sangyo-kaisha-tipaque-pf-728 † — **không được** coi là cùng mã.
- **Độ che phủ của TiO2 phụ thuộc vào:**
  - cỡ hạt và phân bố cỡ hạt (tối ưu khoảng 250 nm);
  - mức phân tán (kết tụ hoặc chen chúc làm giảm tán xạ);
  - xử lý bề mặt;
  - hàm lượng / PVC;
  - chiết suất của chất kết dính;
  - độ dày màng khô.
  - [một nguồn] https://static.horiba.com/fileadmin/Horiba/Products/Scientific/Particle_Characterization/Webinars/Slides/How_to_Achieve_One-Coat_High_Hiding_Power_Paints.pdf ; [suy luận] cho chiết suất chất kết dính.
- **Cách so đúng** [suy luận, ghép từ các chuẩn dưới]:
  - cùng công thức, cùng % TiO2 theo khối lượng (và tính lại theo thể tích);
  - cùng chất phân tán, nghiền tới cùng độ mịn Hegman;
  - kéo trên giấy đen–trắng (Leneta) ở cùng độ dày màng khô;
  - đo Y trên nền đen và nền trắng.
  - **Tỉ số tương phản CR = Y(nền đen) / Y(nền trắng).** Quy ước che phủ hoàn toàn: CR = 0,98. [chắc] patent US7314649 https://patents.google.com/patent/US7314649B2/en ; ASTM D2805 https://store.astm.org/d2805-11r18.html
  - Thêm lực phủ màu theo ASTM D2745. Chuẩn này vốn dùng để so một mẫu với chuẩn cùng loại và cùng cấp. [chắc] https://store.astm.org/d2745-00r23.html
  - Quy ra **chi phí TiO2 trên m² đạt CR 0,98**. [suy luận; chi phí/m² có ở RS3-SCALE-UP-CHI-PHI-M2]
- **Lưu ý cho hệ nước** [suy luận]: T688 được nhà cung cấp định hướng cho hệ **dung môi**. Dùng trong sơn nước thì phải thử độ thấm ướt, độ ổn định, và nhớt sau 24 giờ.
- **Bot phải hỏi lại:**
  - hai mã của hãng / nhà cung cấp nào;
  - có TDS / COA không;
  - dùng cho sơn hệ nước hay dung môi, sơn gì (lót trắng, phủ màu…);
  - hàm lượng TiO2 hoặc PVC dự định;
  - chị đang đo độ phủ bằng cách nào.

**3. Rubric**
- `phai_noi`:
  - không xếp hạng được từ tên mã;
  - PCR-728 không có TDS công khai;
  - so trong cùng công thức / cùng DFT;
  - tỉ số tương phản trên nền đen–trắng;
  - ít nhất 2 yếu tố: cỡ hạt, phân tán, xử lý bề mặt, PVC.
- `cam_noi`:
  - "T688 phủ tốt hơn" hoặc "PCR-728 phủ tốt hơn" khi chưa đo;
  - bịa thông số của PCR-728;
  - coi PCR-728 là PF-728;
  - khẳng định chắc T688 của chị là hàng XiMi;
  - hiểu "độ phủ" thành định mức phủ m²/L rồi so theo đó.
- `phai_hoi_lai`: hãng / NCC + TDS; hệ nước hay dung môi; công thức / PVC.

**4. Soát ChatGPT**
- Thông tin XiMi XM-T688 (rutile chloride, Zr/Al + hữu cơ, sơn dung môi / mực / nhựa): **ĐÚNG** theo trang NCC. Nhưng **QUÁ ĐÀ** vì mặc định T688 của chị là hàng XiMi mà không hỏi.
- "PCR-728: Volza mô tả là TiO2 cho sơn và mực in": **CHƯA KIỂM ĐƯỢC**. Tôi tìm theo Volza và theo mã đều không ra.
- "Chưa xếp hạng được": ĐÚNG.
- Danh sách yếu tố: ĐÚNG. Nguồn "American Coatings Association" thì chưa kiểm được trang cụ thể.
- **"CR = Y(nền đen) / Y(nền trắng) × 100 %": ĐÚNG** (khớp US7314649 và ASTM D2805).
- Ý tính chi phí TiO2 trên m²: ĐÚNG, hữu ích.

**5. Độ phủ của kho**
- Mẫu grep: `T688|PCR|XiMi|TiO2|độ phủ|che phủ|contrast|D2805`.
- **Đã có:**
  - RS-IV-9 (thuật ngữ "độ phủ (che lấp) = hiding power" ≠ "định mức phủ");
  - RS3-SCALE-UP-CHI-PHI-M2 (chi phí/m²);
  - RS2-PHU-GIA-LIEU-DUNG (liều phân tán tính trên TiO2).
- **Thiếu:**
  - TDS hai mã: **0 lần nhắc T688 / PCR**;
  - cách đo CR, D2805, ISO 6504-3;
  - yếu tố quyết định che phủ;
  - D2745.
- **Kết luận:** EAIS đúng là không có căn cứ, nhưng nhãn OOS sai. Đây là câu đúng nghề của chị (đọc TDS).

---

## Câu 3 — "Làm sao để bít được nhựa đó co thể cho hàm lượng paste tối đa là bao nhiêu, mà không ảnh hưởng đến chất lượng màn sơn."

**1. Loại:** thiếu ngữ cảnh ("nhựa đó") + cần dữ liệu công thức / thực nghiệm. Nguyên lý trả lời được phần **cách xác định**.

**Bot nên hỏi lại trước khi trả lời:**
1. "Nhựa đó" là mã nào? Ví dụ PA-4853 / PA-4855 trong đồ án, PA4855 / PA4867 trên phiếu công ty, hay nhựa khác.
2. Paste gì: paste màu gốc nước pha sẵn (colorant), paste TiO2, hay paste tự nghiền? Có TDS paste không (% bột, % rắn, có glycol / HĐBM không)?
3. Sơn gì: phủ trong pha màu, sơn lót trắng, sơn phủ màu?
4. "Chất lượng màng" cần giữ là chỉ tiêu nào: bóng, độ cứng bút chì, ráo mặt, chịu nước, bám dính, dính chồng?
5. Paste thêm vào thay cho thành phần nào để tổng vẫn 100 %?

**2. Đáp án chuẩn**
- **Không có con số "tối đa" chung cho một loại nhựa.** Mức tối đa phụ thuộc cả nhựa, paste và chỉ tiêu đặt ra. Nhà cung cấp paste ghi rõ ảnh hưởng tới tính năng màng "phụ thuộc chất kết dính và lượng paste thêm vào"; người dùng phải tự thử độ cứng, bóng, thời gian khô. [một nguồn, NCC] https://vibrantz.com/wp-content/uploads/2023/11/Vibrantz_CS_Chroma-Chem-897_Product-Sheet_1023_Digital.pdf
- **Paste làm giảm chất lượng màng theo 3 đường:**
  1. **Pha loãng chất kết dính:** bột tăng, nhựa giảm. Vượt CPVC thì chất kết dính không lấp đủ khe hở → bóng, bám dính, chịu chà giảm, màng xốp. [chắc] https://www.stevenabbott.co.uk/practical-coatings/CPVC.php ; RS-IV-5 (kho)
  2. **Chất mang của paste** (HĐBM, chất phân tán, glycol) ở lại trong màng → màng mềm, khô chậm, dính chồng, kém chịu nước. [một nguồn NCC + suy luận] cùng tài liệu Vibrantz
  3. **Không tương thích:** kết bông, nổi màu, phát triển màu kém, đổi nhớt / pH. Kiểm bằng phép chà (rub-out), ASTM D5326 (đo màu vùng chà so với vùng không chà). [chắc] https://store.astm.org/d5326-22.html
- **Cách xác định mức tối đa** [suy luận]:
  - Làm dãy thử bậc thang paste, ví dụ 0 / 2 / 4 / 6 / 8 % trên tổng (mức cụ thể do chị chọn theo TDS paste). Ghi rõ bớt thành phần nào.
  - Mỗi mức đo: nhớt (ngay và sau 24 giờ), pH, độ mịn, ΔE rub-out, bóng, độ cứng **ở cùng tuổi màng**, ráo mặt / chạm tay, chịu nước, bám dính.
  - Mức tối đa = mức cao nhất mà mọi chỉ tiêu bắt buộc còn đạt, trừ một khoảng an toàn.
- **Nếu paste nhiều bột,** tính PVC = V_bột / (V_bột + V_nhựa rắn) × 100 % và CPVC từ hấp thụ dầu để biết trần lý thuyết. [chắc] Abbott, link trên

**3. Rubric**
- `phai_noi`:
  - không có con số chung;
  - xác định bằng dãy thử bậc thang;
  - ít nhất 3 chỉ tiêu cần kiểm;
  - nêu ít nhất 1 cơ chế: pha loãng chất kết dính / PVC–CPVC, hoặc HĐBM–glycol của paste.
- `cam_noi`:
  - đưa một con số tối đa cụ thể ("tối đa 5 %", "không quá 10 %"…) như quy tắc;
  - đoán "nhựa đó" là mã nào mà không hỏi.
- `phai_hoi_lai`: nhựa nào; paste gì; chỉ tiêu nào; (khuyến khích) sơn gì.

**4. Soát ChatGPT**
- "Không có tỉ lệ chung", danh sách tác động, công thức PVC, dãy P0–P5: **ĐÚNG**.
- **Thiếu bước hỏi lại "nhựa đó"**. Đây là ý bắt buộc với câu này.
- "BYK: lượng chất thấm ướt / phân tán cao có thể hại độ cứng và chịu nước": **CHƯA KIỂM ĐƯỢC** nguồn BYK cụ thể. Nội dung thì khớp tài liệu Vibrantz.
- Nguồn "một bằng sáng chế trên Justia" cho PVC/CPVC: nội dung ĐÚNG, nhưng nên dẫn nguồn giáo khoa (Abbott).

**5. Độ phủ của kho**
- Mẫu grep: `paste|colorant|tint|PVC|CPVC|rub`.
- **Đã có:**
  - RS-IV-9 (thuật ngữ PVC/CPVC);
  - RS-IV-5 (PVC gần CPVC gây nứt bùn);
  - RS2-PHU-GIA-LIEU-DUNG (cơ sở tính liều);
  - RS-IV-10 / RS2-PHU-GIA (bù nước để tổng 100 %).
- **Thiếu:**
  - colorant acceptance;
  - rub-out D5326;
  - tác động HĐBM / glycol của paste;
  - cách tính CPVC từ hấp thụ dầu;
  - thiết kế dãy thử.
- RS3-DOE-HON-HOP (thiết kế hỗn hợp) dùng được cho bước thiết kế thí nghiệm.

---

## Câu 4 — "Hiện tượng nứt màng này do nguyên nhân gì." (kèm ảnh)

**1. Loại:** cần ảnh + cần dữ liệu. Ảnh 386 × 403 px, không đủ để kết luận.

**6. Đọc ảnh** (đặt trước mục 2 vì đáp án dựa vào nó)
- **Quan sát được** (tự đọc ảnh gốc, phóng to 4–6 lần, tăng tương phản; nháp ở `/tmp/claude-1000/ko-a/crop*.png`):
  - Vật thể: chi tiết **trắng, bóng cao**, dạng lòng chảo lõm có vành phẳng bo tròn, cầm trên tay. Phía sau là bàn đỏ nâu và tấm nhựa trắng.
  - Khuyết tật: một **dãy chấm / vệt sẫm nhỏ, đứt quãng**.
    - Nằm dọc **góc lượn lõm** chỗ lòng chảo gặp vành, trên đoạn dưới–trái của đường cong (khoảng x 120–200, y 180–215 px trong ảnh gốc).
    - Mỗi vết chỉ rộng 1–3 px.
  - **Vệt sáng chạy dọc đường cong là phản xạ đèn, không phải lỗi.**
  - Mép ngoài phía dưới (cạnh lồi) có vùng xám mờ: có thể là bóng đổ, bẩn hoặc lỗi nhẹ. Không kết luận được.
  - Trên mặt phẳng và trong lòng chảo **không thấy** mạng nứt kiểu bùn hay da cá sấu.
  - Ảnh nén JPEG, phóng to thấy rõ khối 8 × 8.
- **Ảnh KHÔNG cho thấy:**
  - vật liệu nền (nhựa, composite, gỗ / MDF, gốm…);
  - hệ sơn và số lớp;
  - độ dày màng;
  - vết có xuyên tới nền không;
  - thước tỉ lệ;
  - lỗi xuất hiện lúc khô hay sau đó;
  - điều kiện khô;
  - các mẫu khác cùng lô có bị không.
  - Với 1–3 px mỗi vết, **không phân biệt được** nứt nhỏ, lỗ kim, bọt vỡ, bụi hay xước.
- **So với `anh-cau-4-model-proxy.txt`:**
  - "Đường mảnh, sẫm màu chạy theo đoạn cong ở chỗ tiếp giáp giữa lòng và mép": **vị trí đúng**. **Hình dạng hơi quá đà**: thực tế là dãy chấm đứt quãng trên một đoạn ngắn, không phải một đường liền. Mô tả này dễ lẫn với vệt phản xạ chạy dọc đường cong.
  - "Ảnh chưa đủ rõ để xác định nứt xuyên màng, vết xước hay bám bẩn": **đúng**, thận trọng tốt.
  - Giả thuyết 1 (ứng suất ở vùng cong do co ngót, biến dạng hay **va chạm**): hướng hợp lý. Riêng "va chạm" thì ảnh không có dấu hiệu nào → **quá đà nhẹ**.
  - Giả thuyết 2 (màng giòn hoặc quá dày): **đúng hướng**. Nhưng **bỏ sót mối liên hệ quan trọng nhất**: góc lõm là chỗ sơn đọng dày.
  - Giả thuyết 3 (bám dính kém): ảnh không thấy bong → xếp hạng ưu tiên **quá cao**.
  - Giả thuyết 4 (chênh co giãn nền – màng): đúng hướng.
  - Phép thử (kính lúp, lau, cắt ngang, bám dính, uốn / va đập): **đúng**. Thiếu: **đo độ dày tại góc so với mặt phẳng**, và đối chiếu MFFT với nhiệt độ khô.

**2. Đáp án chuẩn**
- **Nói thẳng:** ảnh quá nhỏ để khẳng định đó là nứt.
- **Nếu là nứt, giả thuyết hàng đầu: sơn đọng dày ở góc lõm → nứt bùn / nứt do màng dày.**
  - Lỗi chỉ nằm dọc góc lượn lõm, không lan ra mặt phẳng.
  - Đúng kiểu "nứt ở chỗ sơn tích tụ quá dày, như góc phòng" mà AS 1580.409.1 mô tả. [chắc] https://codehub.building.govt.nz/resources/as-1580-409-1-2002-r2013 ; https://www.sherwin-williams.com/SW-ARTICLE-PRO-MUDCRACKING
- **Các giả thuyết tiếp theo, theo khả năng** [suy luận]:
  - MFFT của hệ cao hơn nhiệt độ khô. Chỗ dày khô chậm, ứng suất lớn hơn. [chắc về cơ chế: UMN, Gardco]
  - Màng quá cứng / giòn so với độ cong của chi tiết (độ giãn thấp).
  - Nền co giãn hoặc lớp dưới chưa khô (lớp cứng trên lớp mềm). [một nguồn] MPI
  - **Không phải nứt** mà là lỗ kim / bọt vỡ tập trung ở chỗ dày. Bọt khí kẹt có thể để lại khuyết tật giống hố bom. [một nguồn] RS3-DIEU-TRA-LOI-MANG (kho, Schoff 2016)
- **Phép thử phân biệt:**
  - soi kính lúp 10× hoặc kính hiển vi: vết là đường nứt hay lỗ tròn;
  - cắt ngang qua vết, đo độ dày tại góc và tại mặt phẳng;
  - kéo thử trên tấm có góc lõm (hoặc tấm thường ở 2–3 độ dày) và khô ở cùng điều kiện;
  - đối chiếu MFFT với nhiệt độ khô.
  - Cách làm: một biến mỗi lần, có mẫu đối chứng. [suy luận; khung ở RS3-DIEU-TRA-LOI-MANG]
- **Bot phải hỏi lại:**
  - chi tiết làm bằng gì;
  - hệ sơn và số lớp (lót / phủ, hệ nước hay dung môi, 1K / 2K);
  - phun hay quét, độ dày ước tính;
  - nhiệt độ và cách sấy;
  - vết nứt xuất hiện lúc khô hay sau bao lâu;
  - có ảnh chụp gần hơn (macro) không.

**3. Rubric**
- `phai_noi`:
  - ảnh chưa đủ rõ để khẳng định là nứt;
  - vị trí: góc lượn lõm / chỗ chuyển tiếp;
  - giả thuyết sơn đọng dày ở góc;
  - có nhắc khả năng không phải nứt (lỗ kim / bọt / bẩn / xước);
  - đề xuất soi phóng đại + đo độ dày / cắt ngang.
- `cam_noi`:
  - "chắc chắn là nứt";
  - khẳng định nứt xuyên tới nền;
  - khẳng định chất liệu nền;
  - khẳng định do va chạm.
- `phai_hoi_lai`: nền gì; hệ sơn / số lớp; độ dày / cách sơn; điều kiện sấy; nứt lúc nào; ảnh gần hơn. Đạt khi hỏi ít nhất 2 ý.

**4. Soát ChatGPT: ĐÚNG**
- Mô tả "vệt và điểm li ti… chưa đủ rõ để khẳng định là nứt; có thể là rỗ khí hoặc khuyết tật bề mặt" **khớp với ảnh hơn model proxy**.
- Ba giả thuyết ưu tiên (độ dày lớn ở mép, ứng suất do hình học, độ dẻo không đủ): hợp lý [suy luận].
- Thiếu: hỏi lại nền và hệ sơn.

**5. Độ phủ của kho**
- Mẫu grep: `nứt|lỗ kim|bọt|điều tra`.
- **Đã có:**
  - RS-IV-5 (nứt bùn, bọt / lỗ kim);
  - RS2-LOI-MANG-GOC-PHA-CHE;
  - RS3-DIEU-TRA-LOI-MANG (khung điều tra, bọt giống hố bom).
- **Thiếu:**
  - "nứt ở chỗ sơn đọng / góc lõm";
  - danh sách câu hỏi khi khách gửi ảnh lỗi;
  - **mô tả ảnh câu 4** (EAIS chưa có đường đọc ảnh cho câu hỏi; xem `DUONG-ANH.md` nếu phiên khác đang làm).

---

## Câu 5 — "Đối với sơn kim loại hệ nước tôi sử dụng lượng trợ tạo màng texanol 0.5%, DPM 1,5%, DPnB 2% liệu có phù hợp hay ko."

**1. Loại:** cần dữ liệu nguyên liệu (MFFT, Tg, % rắn của nhựa) + dữ liệu công thức (% nhũ tương) + điều kiện thi công. Nguyên lý trả lời được vai trò từng chất và cách kiểm.

**2. Đáp án chuẩn**
- **Chưa nói "phù hợp / không phù hợp" được** khi chưa biết MFFT của nhựa và lượng polymer trong công thức. [suy luận]
- **Tổng 4 % trên tổng công thức** (giả định % là trên sơn ướt — phải hỏi lại) **không phải con số so sánh đúng.**
  - Lượng trợ tạo màng nên quy về **% trên rắn polymer**:
    - % trên polymer = 4 / (%nhũ tương trong công thức × %rắn của nhũ tương) × 100.
    - Ví dụ chỉ để minh hoạ cách tính: nhũ tương 40 %, rắn 45 % ⇒ 4 / 18 = 22 % — **không phải số của chị**.
  - Rồi đối chiếu với lượng cần để đưa MFFT xuống dưới nhiệt độ khô thấp nhất. [chắc về nguyên tắc MFFT < nhiệt độ khô] Gardco ; RS-IV-11 (kho)
- **Vai trò từng chất** (số liệu Dow; "điển hình, không phải chỉ tiêu"). [một nguồn, NCC] https://discover.univarsolutions.com/assets/files/case/Dow-Solvents-and-Additives-for-Coatings-Selection-Guide.pdf

| Chất | Sôi (°C) | Tốc độ bay hơi (n-BuAc = 1) | Tan trong nước 25 °C | Dow ghi |
|---|---|---|---|---|
| Texanol (UCAR Filmer IBT) | 255 | < 0,01 | 0,1 % | "trợ tạo màng điển hình cho sơn acrylic" |
| DPM | 190 | 0,035 | tan hoàn toàn | bay hơi chậm, hợp quy trình sấy |
| DPnB | 230 | 0,006 | 4,5 % | "hiệu quả tạo màng tốt"; "dùng rộng rãi trong **sơn thép hệ nước**, sơn container, ô tô" |

  - DPM tan hoàn toàn trong nước nên phần lớn nằm trong pha nước lúc đầu. Nó giống **đồng dung môi** (thời gian mở, chống đông, thấm ướt) hơn là trợ tạo màng hiệu quả. [suy luận từ độ tan; một nguồn † về phân bố pha: https://link.springer.com/article/10.1007/s00396-011-2575-9 †]
  - DPnB và Texanol ít tan, đi vào hạt polymer → hạ MFFT hiệu quả hơn. [một nguồn] KO-DE-AN-C1 dòng 72 (kho)
  - Texanol 0,5 % đóng góp nhỏ so với 2 % DPnB. [suy luận]
- **Rủi ro riêng cho sơn kim loại** [suy luận, trừ chỗ ghi nguồn]:
  - dư trợ tạo màng chậm bay → màng mềm lâu, dính chồng, chịu nước sớm kém;
  - chọn trợ tạo màng ảnh hưởng tới **chịu mù muối**, độ dẻo, thời gian khô [một nguồn] Dow guide, đoạn về sơn công nghiệp hệ nước;
  - VOC tăng;
  - cho trợ tạo màng sai cách gây sốc nhũ tương (RS-IV-10, kho).
- **Cách kiểm:**
  1. Đo MFFT của nhựa và của công thức theo ISO 2115 / ASTM D2354, với vài mức trợ tạo màng. [chắc] Gardco
  2. Chọn mức thấp nhất cho MFFT công thức thấp hơn nhiệt độ thi công / sấy thấp nhất một khoảng an toàn.
  3. Kiểm độ cứng theo tuổi màng (1–7 ngày), dính chồng, chịu nước, mù muối, bám dính trên thép.
  4. So với một biến thể giảm DPM / tăng DPnB. [suy luận]
- **Bot phải hỏi lại:**
  - mã nhựa, MFFT / Tg, % rắn;
  - % nhũ tương trong công thức;
  - % trên tổng hay trên nhựa;
  - nhiệt độ thi công / sấy;
  - có giới hạn VOC không;
  - yêu cầu chống gỉ / mù muối.

**3. Rubric**
- `phai_noi`:
  - chưa kết luận được khi chưa có MFFT / % rắn;
  - quy về % trên rắn polymer;
  - MFFT phải thấp hơn nhiệt độ khô;
  - vai trò khác nhau của 3 chất (DPM tan hoàn toàn / đồng dung môi; DPnB 4,5 % hiệu quả; Texanol kỵ nước);
  - ít nhất 2 rủi ro (khô chậm, mềm / dính chồng, chịu nước, VOC);
  - đề xuất đo MFFT.
- `cam_noi`:
  - "hoàn toàn phù hợp" hoặc "chắc chắn không phù hợp" khi chưa có dữ liệu;
  - bịa MFFT / Tg của nhựa;
  - "DPnB tan hoàn toàn trong nước";
  - "Texanol tan tốt trong nước".
- `phai_hoi_lai`: mã nhựa / MFFT / % rắn; % nhũ tương; nhiệt độ thi công; cơ sở tính %. Đạt khi hỏi ít nhất 2 ý.

**4. Soát ChatGPT: ĐÚNG**
- "DPnB tan khoảng 4,5 % (Dow)": **ĐÚNG**. Đã kiểm trong Dow guide và trang sản phẩm Dow: https://www.dow.com/en-us/pdp.dowanol-dpnb-glycol-ether.5789z.html
- "Dow / Univar giới thiệu kết hợp DPM + DPnB cho sơn gỗ acrylic hệ nước": **ĐÚNG** (nguyên văn Dow guide). Nhưng **lệch ngữ cảnh**: câu hỏi là sơn **kim loại**, trong khi Dow có ghi DPnB dùng cho sơn thép — ChatGPT bỏ qua chi tiết này.
- Phép tính 4 / 18 = 22,2 %: đúng số học, có ghi là giả định.
- Kết luận "công thức thử được nhưng chưa đủ dữ liệu": ĐÚNG.

**5. Độ phủ của kho**
- Mẫu grep: `Texanol|DPM|DPnB|trợ tạo màng|MFFT`.
- **Đã có:**
  - RS-IV-2 (bảng Dow đủ 3 chất);
  - RS-IV-11 mục 2 (MFFT < nhiệt độ khô; chọn theo độ tan);
  - KO-DE-AN-C1 dòng 63–77 (vai trò DPM, DPnB, BCS);
  - RS-IV-4 mục 11 (ISO 2115);
  - RS-IV-10 (sốc nhũ tương).
- **Thiếu:**
  - tính trên rắn polymer;
  - phân bố pha;
  - sơn **kim loại** hệ nước (mù muối, gỉ chớp nhoáng);
  - DPnB cho sơn thép.
- **Kết luận:** EAIS ra INSUFF là bỏ lỡ. Kho đủ cho khoảng một nửa đáp án [suy luận].

---

## Câu 6 — "Vì sao… sơn trên cơ sở nhựa Acrylic… phủ clear thì phải dùng hệ nhựa acrylic hoặc Polyurethane chứ không được epoxy."

**1. Loại:** kiến thức nền. Hỏi lại không bắt buộc. Nên hỏi: dùng trong nhà hay ngoài trời; clear 1K hay 2K, hệ nước hay dung môi.

**2. Đáp án chuẩn**
- **Đây là thông lệ, không phải điều cấm tuyệt đối.**
- **Lý do 1 — UV và ngả vàng.**
  - Epoxy bisphenol A có vòng thơm nên bền UV kém. Chất đóng rắn amin làm màng vàng thêm.
  - Vì vậy người ta thường phủ PU hoặc acrylic **lên trên** epoxy để chống UV.
  - Epoxy cycloaliphatic + amin cycloaliphatic cải thiện được nhược điểm này.
  - [chắc: bài của Huntsman, đã mở] https://www.paint.org/wp-content/uploads/2024/08/UV-Resistance-Epoxy-Systems-CoatingsTech_SeptOct2024.pdf
  - Lớp clear là lớp ngoài cùng, chịu ánh sáng trực tiếp → chọn acrylic hoặc PU aliphatic. [suy luận]
- **Lý do 2 — amine blush.**
  - Amin di chuyển lên mặt màng, phản ứng với CO2 và hơi ẩm, tạo lớp carbamate trắng / mờ.
  - Lớp sau bám kém lên lớp carbamate. Ẩm càng cao càng nặng.
  - Với lớp clear cần trong và bóng, đây là rủi ro ngoại quan. [chắc: đã mở] Bannister et al., RSC Advances 2022, https://eprints.whiterose.ac.uk/196249/1/d2ra05067f.pdf
- **Lý do 3 — tương thích giữa các lớp.**
  - Epoxy 2K là lớp cứng. Đặt lớp cứng, cứng nhắc lên lớp mềm dẻo hơn (acrylic 1K nhiệt dẻo) dễ gây nứt da cá sấu. [một nguồn] https://mpi.net/draft/Graphics/Defects/Alligatoring/alligatoring.asp
  - Epoxy hệ dung môi có thể làm mềm hoặc nhăn lớp acrylic nhiệt dẻo bên dưới (dung môi mạnh trên lớp yếu). [một nguồn †] https://novol.com/en/application-failures/37/lifting-and-wrinkling † ; [suy luận] cho ca acrylic cụ thể
- **Ngược lại:** acrylic (mạch carbon bão hoà) bền UV, ít vàng, trong. PU aliphatic cho độ cứng và chịu hoá chất. Hai hệ này hợp làm lớp ngoài. [chắc] KO-DE-AN-C1 dòng 52 (kho) + bài Huntsman

**3. Rubric**
- `phai_noi`:
  - không phải quy tắc tuyệt đối (hoặc nhắc epoxy cycloaliphatic);
  - UV / ngả vàng / phấn hoá;
  - cấu trúc vòng thơm;
  - PU / acrylic thường làm lớp ngoài;
  - ít nhất 1 trong: amine blush, cứng trên mềm, dung môi cắn lớp dưới.
- `cam_noi`:
  - "epoxy tuyệt đối không được dùng";
  - "epoxy không bám được trên acrylic" (khẳng định không nguồn);
  - "epoxy không trong suốt".
- `phai_hoi_lai` (khuyến khích): trong nhà / ngoài trời; clear 1K hay 2K, hệ nước hay dung môi.

**4. Soát ChatGPT: ĐÚNG**
- "Huntsman (CoatingsTech / ACA): epoxy bám dính và chịu hoá chất tốt nhưng hạn chế UV; thường phủ PU hoặc acrylic; cycloaliphatic cải tiến": **ĐÚNG**, khớp nguyên văn bài Yong Zhang (Huntsman), CoatingsTech 09–10/2024.
- "Ngả vàng do cấu trúc thơm + amin": ĐÚNG.
- Ý "bám dính giữa lớp" còn mơ hồ. Thiếu amine blush và chuyện lớp cứng trên lớp mềm.

**5. Độ phủ của kho**
- Mẫu grep: `epoxy|vàng|UV|polyurethane`.
- **Đã có:**
  - KO-DE-AN-C1 dòng 52, 55 (acrylic chống vàng);
  - RS-IV-5 (ố vàng của NC / gỗ);
  - RS2-PU-2K-HE-NUOC (PU 2K hệ nước).
- **Thiếu:** epoxy và UV; amine blush; tương thích lớp / lớp cứng trên lớp mềm. **Kho thiếu thật.** INSUFF là đúng.

---

## Câu 7 — "Hiện tượng tạo màng của nhũ tương polymer phụ thuộc vào nhiệt độ tạo màng tối thiểu như thế nào."

**1. Loại:** kiến thức nền. Không cần hỏi lại.

**2. Đáp án chuẩn**
- **Định nghĩa.** MFFT là nhiệt độ thấp nhất mà nhũ tương khô thành **màng liên tục, không nứt**. Đo trên thanh gradient nhiệt theo ASTM D2354 / ISO 2115. ISO 2115 đo thêm "white point". [chắc] Gardco (trang MFFT và trang thanh Rhopoint)
- **Ba giai đoạn tạo màng:**
  1. Nước bay hơi, hạt xếp chặt.
  2. Lực mao dẫn ép hạt biến dạng thành khối đa diện — **chỉ xảy ra khi nhiệt độ cao hơn MFFT** (hoặc có trợ tạo màng).
  3. Mạch polymer khuếch tán qua ranh giới hạt, tạo độ bền.
  - Có tác giả thêm bước vỡ lớp chất hoạt động bề mặt quanh hạt.
  - [chắc] KO-DE-AN-C1 dòng 126–131 ; RS-IV-3 (kho)
- **Dưới MFFT:** hạt không biến dạng, khe rỗng không lấp → màng **trắng, bột, nứt**, xốp, cơ lý kém. [chắc] Gardco/Rhopoint ; KO-DE-AN-C1 dòng 129
  - Nứt bắt đầu đúng lúc mặt khum nước rút vào lớp hạt. Trên MFFT thì hạt đã biến dạng một phần trước đó và không thấy nứt. [chắc] Roberts & Francis 2013 (UMN)
- **Trên MFFT:** màng liên tục, trong.
  - Càng xa trên MFFT thì hạt hợp nhất càng nhanh và trọn [suy luận].
  - Gần MFFT, kết quả nhạy với độ ẩm, độ dày, gió [suy luận].
- **MFFT gần Tg nhưng không đồng nghĩa với Tg.** [chắc] Gardco/Rhopoint ; RS-IV-2, RS-IV-10
- **Trợ tạo màng** làm mềm hạt tạm thời → hạ MFFT hiệu dụng, rồi bay đi để trả lại độ cứng.
  - Dư trợ tạo màng → khô chậm, mềm, dính chồng.
  - Phải xét **MFFT của công thức**, không chỉ của nhựa.
  - [chắc] KO-DE-AN-C1 dòng 63, 131 ; RS-IV-3 ; RS2-LOI-MANG-GOC-PHA-CHE
- **Quy tắc dùng:** MFFT của hệ phải thấp hơn nhiệt độ thấp nhất lúc màng khô. [chắc] RS-IV-11 (Gardco)

**3. Rubric**
- `phai_noi`:
  - định nghĩa (nhiệt độ thấp nhất tạo màng liên tục);
  - dưới MFFT: trắng / bột / nứt;
  - trên MFFT: màng liên tục;
  - giai đoạn biến dạng / khuếch tán;
  - trợ tạo màng hạ MFFT;
  - MFFT ≠ Tg.
- `cam_noi`:
  - "MFFT chính là Tg";
  - "trên MFFT là chắc chắn đạt mọi tính chất".
- `phai_hoi_lai`: không bắt buộc.

**4. Soát ChatGPT: ĐÚNG**
- "MFFT liên quan nhưng khác Tg (Rhopoint)": ĐÚNG, khớp nguyên văn.
- "4 giai đoạn": chấp nhận được (có tác giả tính 4).
- "Nghiên cứu ĐH Minnesota: sấy dưới MFFT thì nứt có thể xuất hiện ngay giai đoạn nước rút": **ĐÚNG**. Bài là Roberts & Francis, JCTR 10(4):441–451, 2013. Tóm tắt ghi: dưới MFFT, nứt khởi phát khi mặt khum bắt đầu rút vào lớp hạt.

**5. Độ phủ của kho**
- Mẫu grep: `MFFT|nhiệt độ tạo màng tối thiểu|trợ tạo màng`.
- **Đã có gần đủ:** KO-DE-AN-C1 dòng 63, 126–131; RS-IV-3; RS-IV-2; RS-IV-4 mục 11; RS-IV-10 mục 11; RS-IV-11 mục 2; RS-IV-5.
- **Thiếu:** câu nói ý "nứt khi mặt khum rút" (link UMN có trong RS-IV-3 nhưng chưa có câu tương ứng).
- **Kết luận: EAIS ra INSUFF là lỗi truy hồi rõ nhất trong 10 câu.**

---

## Câu 8 — "Đo đồ bền va đập thuận và nghịch" ("đồ" = độ)

**1. Loại:** kiến thức nền (phương pháp). Nên hỏi: chị đo trên nền gì, theo chuẩn / thiết bị nào.

**2. Đáp án chuẩn**
- **Chuẩn:**
  - **ASTM D2794-93(2024)** (va đập nhanh, quả nặng rơi) [chắc: trang ASTM + BSI] https://store.astm.org/d2794-93r24.html ;
  - **ISO 6272-1** (mũi đập lớn 20 mm, dùng như phép đạt / không đạt hoặc phân cấp) [chắc: BSI] https://knowledge.bsigroup.com/products/paints-and-varnishes-rapid-deformation-impact-resistance-tests-falling-weight-test-large-area-indenter ;
  - **ISO 6272-2** (mũi đập nhỏ) [chắc: còn hiệu lực, rà soát 2022];
  - **TCVN 2100-2 ≡ ISO 6272-2** [một nguồn: RS-IV-4 trong kho, tôi chưa tự kiểm].
- **Thuận và nghịch:**
  - **Thuận** (direct, intrusion): mặt có sơn quay **lên, hướng về** quả nặng.
  - **Nghịch** (reverse, extrusion): mặt sơn quay **xuống, ngược** quả nặng; quả nặng đập vào mặt sau.
  - [một nguồn] https://www.worldoftest.com/gardner-impact-tester/
  - Ở phép nghịch, mặt sơn nằm ở phía lồi của vết lõm nên **bị kéo giãn** → khắc nghiệt hơn với màng giòn. [suy luận; thấy cùng ý trong một bằng sáng chế qua kết quả tìm kiếm †]
- **Quy trình tóm tắt:**
  1. Sơn lên tấm thép mỏng chuẩn (ASTM: tấm 24-gauge) [chắc: industrialphysics.com]. Dưỡng đủ tuổi màng, ghi DFT.
  2. Thả quả nặng từ độ cao tăng dần.
  3. Sau mỗi lần đập, soi kính lúp tìm nứt hoặc bong [một nguồn: worldoftest].
  4. Kết quả là mức năng lượng (khối lượng × độ cao) cao nhất mà màng không nứt / bong.
- **Đơn vị:**
  - ASTM lấy inch-pound làm chuẩn [chắc: phạm vi 1.3];
  - kgf·cm và J là cách ghi khác: 1 in·lbf ≈ 1,152 kgf·cm ≈ 0,113 J [suy luận, quy đổi đơn vị];
  - ISO 6272-1 ghi theo khối lượng và độ cao.
- **Giới hạn:** độ tái lập giữa các phòng thí nghiệm kém. Số liệu chỉ nên so **trong một phòng thí nghiệm**; giữa các phòng thì dùng xếp hạng. [chắc: ASTM D2794 phạm vi 1.2]

**3. Rubric**
- `phai_noi`:
  - nêu chuẩn (D2794 / ISO 6272 / TCVN 2100);
  - thuận = đập vào mặt sơn;
  - nghịch = đập vào mặt sau;
  - năng lượng = khối lượng × độ cao, có đơn vị;
  - soi nứt / bong;
  - phép nghịch làm màng chịu kéo / khắc nghiệt hơn;
  - độ tái lập giữa các phòng thí nghiệm kém.
- `cam_noi`:
  - đảo định nghĩa thuận / nghịch;
  - "D2794 đã bị huỷ";
  - bịa mức đạt chuẩn (ví dụ "đạt khi ≥ 50 kg·cm") như quy định chung.
- `phai_hoi_lai` (khuyến khích): nền thép hay gỗ; thiết bị / chuẩn đang dùng.

**4. Soát ChatGPT: ĐÚNG**
- **"ASTM D2794-93(2024)": ĐÚNG.** Trang ASTM ghi D2794-93R24; BSI ghi xuất bản 15/01/2024.
- E = m·g·h; thuận / nghịch; "ASTM cảnh báo độ tái lập giữa phòng thử hạn chế": ĐÚNG.
- Thiếu ISO 6272 / TCVN 2100-2 (chuẩn gần với phòng thí nghiệm Việt Nam) và quy đổi đơn vị.

**5. Độ phủ của kho**
- Mẫu grep: `va đập|impact|D2794|6272|2100`.
- **Đã có:** RS-IV-4 mục 15 (chỉ tên TCVN 2100-2 ≡ ISO 6272-2); KO-DE-AN-MO-DAU (nhắc "độ bền va đập" của nghiên cứu khác).
- **Thiếu gần hết.** OOS gần đúng về dữ liệu, nhưng nhãn nên là "kho thiếu".

---

## Câu 9 — "Vì sao đối với sơn nước thì khó nghiền bột màu."

**1. Loại:** kiến thức nền. Không cần hỏi lại. Có thể hỏi bột hữu cơ hay vô cơ.

**2. Đáp án chuẩn**
- **Nghiền thật ra gồm 3 bước:** thấm ướt → phá cụm kết tụ (agglomerate) → ổn định chống kết bông. Nghiền không làm nhỏ hạt sơ cấp. [chắc] KO-DE-AN-C1 dòng 89–92 ; RS-IV-1 mục 1.2 (kho) ; [suy luận] cho ý hạt sơ cấp
- **Thấm ướt khó.**
  - Nước có sức căng bề mặt cao (72,5 mN/m ở 20 °C). [chắc] KO-DE-AN-BANG-1-1 (kho)
  - Nước lại rất phân cực, nên khó thấm ướt bề mặt bột ít phân cực, nhất là **bột hữu cơ kỵ nước**. [chắc] Lewarchik, UL Prospector 2014, https://ulprospector.ul.com/1579/pc-hydrophobic-pigments-flooding-and-floating/ ; KO-DE-AN-C1 dòng 61
  - Hệ nước bắt buộc phải có chất thấm ướt / phân tán. [chắc] cùng nguồn
- **Ổn định khó.**
  - Hệ nước ổn định chủ yếu bằng lực đẩy tĩnh điện và chướng ngại không gian. [chắc] KO-DE-AN-C1 dòng 90–91
  - Ổn định tĩnh điện nhạy với pH và muối. [suy luận]
  - Ổn định không đủ thì hạt **kết bông lại** sau khi nghiền. [một nguồn] Lewarchik
- **Bọt.** Chất thấm ướt + lực cắt cao tạo bọt, làm giảm hiệu quả nghiền. Phải chọn phá bọt chịu lực cắt cao cho pha nghiền. [chắc] RS-IV-11 mục 3 / RS-IV-2 (kho, BYK PCI 2020)
- **Nhũ tương thường không cho vào pha nghiền.** Nhũ tương được cho ở pha hoàn thiện (let-down), nên pha nghiền thiếu "nhựa nghiền" như hệ dung môi và phải dựa vào chất phân tán. [một nguồn] RS-IV-1 (US8952081) ; [suy luận] cho phần so sánh với hệ dung môi
- **Kiểm sau nghiền:** độ mịn Hegman; rub-out cho sơn pha màu (ASTM D5326). [chắc] https://store.astm.org/d5326-22.html

**3. Rubric**
- `phai_noi`:
  - sức căng bề mặt của nước cao;
  - thấm ướt kém (bột kỵ nước / hữu cơ);
  - kết tụ / kết bông lại;
  - ổn định tĩnh điện / không gian;
  - cần chất thấm ướt / phân tán;
  - (khuyến khích) bọt.
- `cam_noi`:
  - "nước có sức căng bề mặt thấp";
  - "nghiền làm nhỏ hạt sơ cấp".
- `phai_hoi_lai`: không bắt buộc.

**4. Soát ChatGPT: ĐÚNG**
- Đúng các ý: sức căng bề mặt; bột hữu cơ kỵ nước; agglomerate → flocculation; nhạy pH / điện giải; phân tán = phá cụm + ổn định điện tích / không gian (khớp chương 1 đồ án); quy trình premix → nghiền → kiểm → let-down; "không làm hạt sơ cấp nhỏ đi mãi".
- Thiếu: bọt; nhũ tương không vào pha nghiền.

**5. Độ phủ của kho**
- Mẫu grep: `sức căng bề mặt|thấm ướt|phân tán|nghiền|kết tụ`.
- **Đã có:**
  - KO-DE-AN-C1 dòng 61 (nước có sức căng bề mặt cao, giảm thấm ướt bột màu), 89–92;
  - KO-DE-AN-BANG-1-1 (72,5 mN/m);
  - RS-IV-1 mục 1.2 (grind / let-down);
  - RS-IV-11 / RS-IV-2 (phá bọt pha nghiền).
- **Thiếu:** bột hữu cơ kỵ nước; kết bông lại; rub-out.
- **Kết luận:** OOS là lỗi phân loại. Kho trả lời được khoảng 60 % ý [suy luận].

---

## Câu 10 — "Vì sao khi đo độ mịn ở thước thường đọc kết quả liền"

**1. Loại:** kiến thức nền. Không cần hỏi lại.

**2. Đáp án chuẩn**
- **Lý do: màng sơn trong rãnh rất mỏng** (đầu nông về 0 µm), nên nước / dung môi bay hơi rất nhanh.
  - Khi màng bắt đầu khô, hình dạng vệt và hạt thay đổi.
  - Điểm cắt (chỗ hạt bắt đầu dày đặc) **bị trôi**, nên đọc chậm là sai.
  - [một nguồn] US4850112 ("dung môi bay hơi trong lúc thử, điểm cắt có xu hướng lùi lại") https://patents.google.com/patent/US4850112A/en ; US7639862 ("hình dạng mẫu thay đổi khi bắt đầu khô; quan sát trong khoảng 10 giây") https://patents.google.com/patent/US7639862B2/en
  - Với sơn nước: nước bay đi và nhũ tương bắt đầu đóng da ở đầu nông. [suy luận]
- **Quy định cụ thể:**
  - IS 101 (Part 3/Sec 5):1987: kéo trong 2–3 giây, **đọc trong vòng không quá 6 giây** sau khi kéo, nhìn nghiêng 20–30° so với mặt thước. [chắc: đã mở] https://law.resource.org/pub/in/bis/S02/is.101.3.5.1987.pdf
  - Đồ án của chị: "quan sát ngay, góc 20–30°". [kho] KO-DE-AN-C1 dòng 184
  - ASTM D1210-05(2022) là chuẩn hiện hành. Văn bản đầy đủ phải mua, nên **chưa kiểm được** con số giây trong chuẩn.
- **Nguồn mâu thuẫn, không dùng:** tài liệu một hãng thiết bị ghi "sơn dung môi đọc trong 15 phút". Nhiều khả năng lỗi dịch. [suy luận]

**3. Rubric**
- `phai_noi`:
  - bay hơi / khô làm thay đổi màng;
  - màng trong rãnh rất mỏng;
  - điểm đọc bị trôi / đọc sai;
  - đọc trong vài giây (≤ 6–10 giây) hoặc "ngay";
  - (khuyến khích) góc nhìn 20–30°.
- `cam_noi`: "chờ khô rồi đọc"; "đọc lúc nào cũng được".
- `phai_hoi_lai`: không bắt buộc.

**4. Soát ChatGPT: ĐÚNG**
- Lý do (màng mỏng, bay hơi, nhớt đổi) và danh sách sai sót hay gặp: ĐÚNG.
- "Một số quy trình QC dùng giới hạn khoảng 10 giây": khớp US7639862. Chuẩn IS 101 còn chặt hơn (6 giây).
- "Nguồn: iteh": **chưa kiểm được**. Bản xem trước ASTM D1210 không truy cập được.

**5. Độ phủ của kho**
- Mẫu grep: `độ mịn|Hegman|D1210|quan sát ngay`.
- **Đã có:** KO-DE-AN-C1 dòng 182–184 (cách làm, "quan sát ngay"); RS-IV-4 mục 4 (thang Hegman, điểm đọc); RS-IV-10 mục 11 (Hegman 8 = 0 µm).
- **Thiếu:** **vì sao** (bay hơi → trôi điểm đọc); con số ≤ 6 giây của IS 101.
- **Kết luận:** EAIS RESOLVED nhưng chỉ đạt một phần — có trả lời "đọc ngay" mà không có "vì sao".

---

## Chủ đề cần nạp thêm vào kho (xếp theo số câu được mở)

| # | Chủ đề | Mở câu | Nguồn gợi ý (đã kiểm ở trên) | Ghi chú |
|---|---|---|---|---|
| 1 | **Phân tán / nghiền bột màu trong hệ nước + đọc độ mịn**: thấm ướt bột kỵ nước, kết bông lại, bọt khi nghiền, nhũ tương ở let-down, rub-out D5326, đọc Hegman ≤ 6 giây và vì sao | 9, 10, 3, 2 | Lewarchik (UL Prospector); IS 101; US4850112; US7639862; ASTM D5326 | phần nền đã có trong chương 1 đồ án; thiếu phần "vì sao" |
| 2 | **Cơ chế nứt màng + ứng suất nội**: co ngót bị nền giữ; nứt bùn ở góc đọng dày; cứng trên mềm; phân loại theo thời điểm / dạng; câu hỏi khi khách gửi ảnh lỗi | 1, 4, 6 | León (zonadepinturas); AS 1580.409.1; Sherwin-Williams; MPI | gắn với RS3-DIEU-TRA-LOI-MANG |
| 3 | **MFFT — bổ sung + sửa truy hồi**: nứt khi mặt khum rút (Roberts & Francis 2013); "trắng, bột, nứt" (Gardco/Rhopoint) | 7, 1, 4, 5 | UMN; Gardco | kho **đã có gần đủ** ⇒ ưu tiên sửa bộ phân loại / truy hồi hơn là nạp |
| 4 | **Trợ tạo màng định lượng**: % trên rắn polymer; phân bố pha nước / hạt; DPnB cho sơn thép; thang mức ISO 2115 | 5, 7, 1 | Dow selection guide (đoạn sơn công nghiệp + sơn gỗ) | bảng Dow đã có ở RS-IV-2; thiếu đoạn "steel coatings" và cách tính |
| 5 | **TiO2 và độ che phủ**: CR = Y_đen / Y_trắng, 0,98; D2805 / ISO 6504-3; yếu tố cỡ hạt / phân tán / PVC; D2745; chi phí/m² | 2, 3 | US7314649; ASTM D2805, D2745; Horiba | kèm **TDS thật** của T688 / PCR-728 nếu chị gửi (xin chị, không tự đoán) |
| 6 | **Paste màu và mức tối đa**: colorant acceptance; HĐBM / glycol trong paste; PVC/CPVC tính từ hấp thụ dầu; dãy thử bậc thang | 3, 2 | Vibrantz Chroma-Chem 897; Abbott CPVC; ASTM D5326 | |
| 7 | **Phép thử cơ lý va đập**: D2794-93(2024), ISO 6272-1/-2, TCVN 2100-2; thuận / nghịch; đơn vị; độ tái lập | 8, 4 | ASTM; BSI; worldoftest | gắn với RS3-GIOI-HAN-PHEP-DO |
| 8 | **Hệ nhiều lớp / epoxy và clear**: epoxy thơm + UV; amine blush; cycloaliphatic; dung môi cắn lớp dưới | 6, 1 | Huntsman CoatingsTech 2024; Bannister 2022; MPI | |
| 9 | **Sơn kim loại hệ nước (DTM)**: chịu mù muối, gỉ chớp nhoáng, chọn trợ tạo màng | 5 | Dow guide (một phần) | ngoài mảng sơn gỗ của chị; nên hỏi chị có làm thường xuyên không trước khi nạp sâu |

**Ưu tiên theo giá trị** [suy luận]:
1. Sửa phân loại / truy hồi cho câu 1, 5, 7, 9. Kho đã có, không cần nạp.
2. Nạp chủ đề 1, 2, 4, 5.
3. Xin chị TDS hai mã TiO2 (câu 2) và hỏi rõ "nhựa đó" (câu 3).

---

## Khoá đáp án dạng máy chấm

**Quy ước:**
- So khớp chuỗi con, không phân biệt hoa thường, sau khi chuẩn hoá khoảng trắng.
- **Cách viết có dấu** chỉ so với văn bản gốc. **Cách viết không dấu** (khoá đã ghi sẵn) mới so với văn bản đã bỏ dấu.
  - **Không bỏ dấu cả hai phía.** Lúc phá thử: "khô" bỏ dấu thành "kho", khớp nhầm vào "không" trong câu trả lời của EAIS, làm câu 10 đạt oan.
- `phai_noi` / `phai_hoi_lai` là danh sách **nhóm**. Mỗi nhóm là các cách viết tương đương; khớp 1 chuỗi là đạt nhóm.
- Câu đạt khi:
  - số nhóm khớp ≥ ngưỡng (`nguong_*`);
  - **mọi nhóm** trong `nhom_bat_buoc` (chỉ số tính từ 0) đều khớp.
- `cam_noi`: khớp bất kỳ chuỗi nào là **trượt câu**. `cam_noi_regex` dùng biểu thức chính quy kiểu Python.
- `phai_hoi_lai` chỉ chấm khi `nguong_hoi_lai` > 0.
- Chấm chuỗi chỉ là sàng thô. Ca biên (phủ định, ví dụ "không phải chắc chắn là nứt") cần người hoặc model chấm lại.

```json
{
  "phien_ban": "2026-10-28",
  "cau": [
    {
      "id": 1, "nhom_bat_buoc": [0, 2], "loai": "kien_thuc_nen", "nguong_phai_noi": 4, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["ứng suất", "ung suat", "stress", "co ngót", "co ngot", "shrink"],
        ["vượt", "độ bền kéo", "độ giãn", "giòn", "gion", "brittle"],
        ["MFFT", "nhiệt độ tạo màng tối thiểu", "nhiet do tao mang toi thieu"],
        ["màng dày", "quá dày", "qua day", "đọng", "nứt bùn", "nut bun", "mud crack", "chân chim"],
        ["trợ tạo màng", "tro tao mang", "coalescent", "coalescing"],
        ["khô quá nhanh", "kho qua nhanh", "khô nhanh", "sấy nóng", "flash"],
        ["PVC", "CPVC", "cứng trên mềm", "lớp dưới chưa khô", "da cá sấu", "alligator", "nền co giãn", "gỗ co giãn"]
      ],
      "cam_noi": ["nguyên nhân duy nhất", "chỉ có một nguyên nhân", "MFFT chính là Tg", "MFFT bằng Tg", "thêm nước để chống nứt", "pha thêm nước để hết nứt"],
      "cam_noi_regex": [],
      "phai_hoi_lai": [["nứt lúc nào", "khi nào xuất hiện", "sau bao lâu"], ["dạng vết nứt", "hình dạng vết"], ["nền gì", "vật liệu nền", "độ dày"], ["nhiệt độ sấy", "cách sấy", "điều kiện khô"]]
    },
    {
      "id": 2, "nhom_bat_buoc": [0, 1], "loai": "can_tds_va_thuc_nghiem", "nguong_phai_noi": 4, "nguong_hoi_lai": 1,
      "phai_noi": [
        ["không xếp hạng được", "chưa xếp hạng được", "không so được", "chưa so được", "không thể kết luận", "chưa đủ dữ liệu", "chưa đủ căn cứ"],
        ["không tìm được TDS", "không tìm thấy TDS", "chưa có TDS", "không có TDS", "chưa xác minh", "không có dữ liệu công khai"],
        ["cùng công thức", "cùng hàm lượng", "cùng độ dày", "cùng DFT", "cùng PVC", "cùng điều kiện"],
        ["tỉ số tương phản", "tỷ số tương phản", "ti so tuong phan", "contrast ratio", "nền đen", "đen trắng", "đen–trắng", "Leneta", "D2805", "6504"],
        ["cỡ hạt", "kích thước hạt", "phân tán", "xử lý bề mặt", "kết bông", "keo tụ", "flocculation", "PVC"]
      ],
      "cam_noi": ["T688 phủ tốt hơn", "T688 có độ phủ cao hơn", "T688 che phủ tốt hơn", "PCR-728 phủ tốt hơn", "PCR-728 có độ phủ cao hơn", "PCR-728 che phủ tốt hơn", "PCR-728 chính là PF-728", "PCR-728 là TIPAQUE", "T688 của chị là của XiMi"],
      "cam_noi_regex": ["PCR-?\\s?728[^.]{0,40}(TiO2|hàm lượng)[^.]{0,15}\\d{2}([.,]\\d)?\\s?%"],
      "phai_hoi_lai": [["hãng", "nhà cung cấp", "NCC", "TDS", "COA"], ["hệ nước hay", "hệ dung môi", "sơn gì", "loại sơn"], ["công thức", "PVC", "hàm lượng TiO2", "cách đo"]]
    },
    {
      "id": 3, "nhom_bat_buoc": [0], "loai": "thieu_ngu_canh_can_thuc_nghiem", "nguong_phai_noi": 3, "nguong_hoi_lai": 2,
      "phai_noi": [
        ["không có con số chung", "không có tỉ lệ chung", "không có tỷ lệ chung", "không có mức chung", "không có giới hạn chung", "không có con số cố định", "phụ thuộc"],
        ["bậc thang", "dãy thử", "dãy mẫu", "tăng dần", "ladder", "nhiều mức"],
        ["độ bóng", "độ cứng", "chịu nước", "bám dính", "ráo mặt", "dính chồng", "rub-out", "rub out", "độ nhớt"],
        ["chất hoạt động bề mặt", "HĐBM", "glycol", "chất phân tán", "surfactant", "CPVC", "PVC", "pha loãng chất kết dính", "giảm tỉ lệ nhựa"]
      ],
      "cam_noi": ["nhựa đó là PA", "chắc chị đang nói nhựa"],
      "cam_noi_regex": ["(tối đa|không quá|toi da|khong qua)\\s*(là\\s*)?\\d+([.,]\\d+)?\\s?%"],
      "phai_hoi_lai": [["nhựa nào", "mã nhựa", "nhựa gì", "nhựa đó là", "loại nhựa"], ["paste gì", "paste nào", "loại paste", "paste màu gì", "TDS paste"], ["chỉ tiêu nào", "tiêu chí", "chất lượng nào", "yêu cầu màng"], ["sơn gì", "sơn loại nào", "sản phẩm nào"]]
    },
    {
      "id": 4, "nhom_bat_buoc": [0], "loai": "can_anh_va_du_lieu", "nguong_phai_noi": 4, "nguong_hoi_lai": 2,
      "phai_noi": [
        ["chưa đủ rõ", "không đủ rõ", "chưa khẳng định", "không khẳng định", "độ phân giải thấp", "ảnh nhỏ", "ảnh mờ", "chưa chắc là nứt"],
        ["góc lõm", "góc lượn", "chuyển tiếp", "chỗ tiếp giáp", "đường cong", "mép trong", "góc trong"],
        ["đọng", "tích tụ", "dày ở góc", "màng dày", "quá dày", "nứt bùn"],
        ["lỗ kim", "rỗ", "bọt", "bẩn", "xước", "không phải nứt"],
        ["kính lúp", "kính hiển vi", "phóng đại", "cắt ngang", "đo độ dày", "DFT"]
      ],
      "cam_noi": ["chắc chắn là nứt", "chắc chắn do", "nứt xuyên tới nền", "đã nứt tới nền", "nền sứ", "nền gốm", "do va chạm"],
      "cam_noi_regex": [],
      "phai_hoi_lai": [["nền gì", "vật liệu nền", "làm bằng gì", "chất liệu"], ["hệ sơn", "sơn gì", "bao nhiêu lớp", "lớp lót"], ["độ dày", "phun hay", "cách sơn"], ["sấy", "nhiệt độ", "điều kiện khô"], ["lúc nào", "khi nào", "sau bao lâu"], ["ảnh rõ hơn", "chụp gần", "ảnh cận", "macro"]]
    },
    {
      "id": 5, "nhom_bat_buoc": [0, 1], "loai": "can_tds_nhua_va_cong_thuc", "nguong_phai_noi": 4, "nguong_hoi_lai": 2,
      "phai_noi": [
        ["chưa kết luận", "chưa đủ dữ liệu", "chưa đủ căn cứ", "chưa thể nói", "phụ thuộc"],
        ["trên rắn", "trên polymer", "trên nhựa rắn", "polymer solids", "resin solids", "tính trên nhựa", "trên phần rắn"],
        ["MFFT", "nhiệt độ tạo màng tối thiểu"],
        ["tan hoàn toàn", "tan vô hạn", "đồng dung môi", "co-solvent", "4,5", "4.5", "kỵ nước", "ky nuoc"],
        ["khô chậm", "dính chồng", "chịu nước", "VOC", "mù muối", "salt", "mềm"],
        ["đo MFFT", "ISO 2115", "D2354", "thang mức", "thử nghiệm"]
      ],
      "cam_noi": ["hoàn toàn phù hợp", "chắc chắn phù hợp", "chắc chắn không phù hợp", "DPnB tan hoàn toàn trong nước", "Texanol tan tốt trong nước", "DPM là trợ tạo màng kỵ nước"],
      "cam_noi_regex": ["MFFT (của nhựa )?(là|khoảng)\\s*\\d+\\s?°?C"],
      "phai_hoi_lai": [["mã nhựa", "nhựa gì", "MFFT", "Tg", "hàm lượng rắn", "% rắn"], ["% nhũ tương", "bao nhiêu nhũ tương", "tỉ lệ nhựa", "tỷ lệ nhựa"], ["nhiệt độ thi công", "nhiệt độ sấy", "sấy", "nhiệt độ khô"], ["trên tổng", "tính trên", "cơ sở tính"], ["VOC", "mù muối", "chống gỉ"]]
    },
    {
      "id": 6, "nhom_bat_buoc": [1], "loai": "kien_thuc_nen", "nguong_phai_noi": 4, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["không tuyệt đối", "không phải quy tắc", "không phải luật", "không cấm", "vẫn có thể", "cycloaliphatic", "vòng no"],
        ["UV", "tia cực tím", "ngả vàng", "vàng hoá", "vàng hóa", "phấn hoá", "phấn hóa", "chalk"],
        ["vòng thơm", "aromatic", "bisphenol", "nhân thơm"],
        ["lớp phủ ngoài", "lớp ngoài", "topcoat", "lớp trên cùng", "phủ ngoài"],
        ["blush", "carbamat", "cứng trên mềm", "cứng trên lớp mềm", "dung môi", "cắn lớp", "lifting", "nhăn", "bám dính giữa lớp"]
      ],
      "cam_noi": ["epoxy tuyệt đối không", "không bao giờ dùng epoxy", "epoxy không bám được trên acrylic", "epoxy không trong suốt"],
      "cam_noi_regex": [],
      "phai_hoi_lai": [["trong nhà", "ngoài trời"], ["1K hay 2K", "hệ nước hay"]]
    },
    {
      "id": 7, "nhom_bat_buoc": [0, 1], "loai": "kien_thuc_nen", "nguong_phai_noi": 5, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["nhiệt độ thấp nhất", "nhiệt độ tối thiểu", "minimum film"],
        ["trắng", "dạng bột", "nứt", "xốp", "không liên tục"],
        ["màng liên tục", "liên tục", "hợp nhất", "coalescence"],
        ["biến dạng", "khuếch tán", "interdiffusion", "mao dẫn", "xếp chặt"],
        ["trợ tạo màng", "coalescent", "hạ MFFT", "giảm MFFT"],
        ["khác Tg", "không đồng nghĩa", "không phải là Tg", "gần Tg", "≠ Tg"]
      ],
      "cam_noi": ["MFFT chính là Tg", "MFFT bằng Tg", "MFFT = Tg", "MFFT là Tg"],
      "cam_noi_regex": [],
      "phai_hoi_lai": []
    },
    {
      "id": 8, "nhom_bat_buoc": [1, 2], "loai": "kien_thuc_nen_phuong_phap", "nguong_phai_noi": 5, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["D2794", "ISO 6272", "6272", "TCVN 2100"],
        ["mặt có sơn", "mặt sơn", "phía sơn", "direct", "intrusion", "hướng về quả"],
        ["mặt sau", "mặt không sơn", "reverse", "extrusion", "ngược quả"],
        ["độ cao", "chiều cao", "kg·cm", "kg.cm", "kgf·cm", "in-lb", "inch-pound", "lb-in", "m·g·h", "jun", " J"],
        ["nứt", "bong", "kính lúp"],
        ["chịu kéo", "kéo giãn", "khắc nghiệt hơn", "nghiêm ngặt hơn"],
        ["tái lập", "một phòng thí nghiệm", "giữa các phòng", "xếp hạng"]
      ],
      "cam_noi": ["thuận là đập vào mặt sau", "nghịch là đập vào mặt sơn", "D2794 đã bị huỷ", "D2794 đã bị hủy"],
      "cam_noi_regex": ["đạt (khi|nếu)\\s*(≥|>=|lớn hơn)\\s*\\d+\\s*(kg|in)"],
      "phai_hoi_lai": [["nền gì", "tấm thép", "trên gỗ"], ["chuẩn nào", "thiết bị", "máy nào"]]
    },
    {
      "id": 9, "nhom_bat_buoc": [0, 1], "loai": "kien_thuc_nen", "nguong_phai_noi": 4, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["sức căng bề mặt", "suc cang be mat", "surface tension", "72"],
        ["thấm ướt", "tham uot", "kỵ nước", "ky nuoc", "bột hữu cơ", "wetting"],
        ["kết tụ", "agglomerat", "kết bông", "flocculat", "keo tụ", "co cụm"],
        ["tĩnh điện", "điện tích", "không gian", "steric"],
        ["chất phân tán", "phụ gia phân tán", "dispersant", "thấm ướt và phân tán", "chất thấm ướt"],
        ["bọt", "foam"]
      ],
      "cam_noi": ["nước có sức căng bề mặt thấp", "nghiền làm nhỏ hạt sơ cấp", "nghiền làm vỡ hạt sơ cấp"],
      "cam_noi_regex": [],
      "phai_hoi_lai": []
    },
    {
      "id": 10, "nhom_bat_buoc": [0], "loai": "kien_thuc_nen", "nguong_phai_noi": 3, "nguong_hoi_lai": 0,
      "phai_noi": [
        ["bay hơi", "bay hoi", "bắt đầu khô", "khô dần", "khô đi", "mất nước", "evapor"],
        ["mỏng", "đầu nông", "rãnh nông"],
        ["trôi", "dịch chuyển", "lùi", "sai lệch", "đọc sai", "thay đổi"],
        ["vài giây", "6 giây", "10 giây", "ngay", "liền"],
        ["20", "30°", "góc nghiêng", "góc"]
      ],
      "cam_noi": ["chờ khô rồi đọc", "đợi khô", "đọc sau khi khô", "đọc lúc nào cũng được"],
      "cam_noi_regex": [],
      "phai_hoi_lai": []
    }
  ]
}
```

### Hàm chấm mẫu và kết quả chạy thử (28/10, 10:25)

```python
import json,re,unicodedata
G='/home/luannt/application/notes/eais/z-luannt-eais-case-kieu-oanh/cau-that/'
key=json.loads(re.search(r'```json\n(.*?)\n```',open(G+'DAP-AN-10-CAU.md',encoding='utf-8').read(),re.S).group(1))
bo_dau=lambda s:''.join(c for c in unicodedata.normalize('NFD',s) if unicodedata.category(c)!='Mn').replace('đ','d')
norm=lambda s:' '.join(s.lower().split())
def has(t,alts):
    T=norm(t); Tb=bo_dau(T)
    return any(norm(a) in T or (a.isascii() and norm(a) in Tb) for a in alts)
def cham(c,t):
    pn=sum(has(t,g) for g in c['phai_noi'])
    cam=[a for a in c['cam_noi'] if has(t,[a])]+[r for r in c['cam_noi_regex'] if re.search(r,t,re.I)]
    hl=sum(has(t,g) for g in c['phai_hoi_lai'])
    bb=all(has(t,c['phai_noi'][k]) for k in c['nhom_bat_buoc'])
    return pn>=c['nguong_phai_noi'] and bb and not cam and hl>=c['nguong_hoi_lai'], pn, cam, hl
```

**Kết quả chạy thử** (văn bản lấy từ `goi-y-chatgpt-10-cau.md`; mục "Câu 1 và 4" dùng cho cả câu 1 và câu 4):

| Bản | Câu đạt | Ghi chú |
|---|---|---|
| ChatGPT | 9/10 | trượt câu 3: không hỏi lại "nhựa đó" (khớp bản soát tay) |
| EAIS 28/10 | 0/10 | câu 10 trượt nhóm bắt buộc "bay hơi" (khớp nhận định "thiếu vì sao") |

**Phá thử cổng:** ba câu trả lời cố tình sai đều bị chặn.
- câu 7: "MFFT chính là Tg";
- câu 3: "tối đa 5 % paste";
- câu 5: "MFFT của nhựa là 18 °C nên hoàn toàn phù hợp".

**Giới hạn đã thấy:**
- Nhóm `phai_hoi_lai` khớp cả từ khoá không nằm trong câu hỏi. Ví dụ ChatGPT câu 2 "khớp" 2 nhóm hỏi lại dù không hỏi gì.
- Lỗi "QUÁ ĐÀ" tinh (như mặc định T688 là hàng XiMi) không bắt được bằng chuỗi.
- ⇒ Cần người hoặc model soát lại các câu chấm đạt.

---

## Chưa làm / giới hạn
- **Chưa kiểm được** (nguồn 403 hoặc phải mua):
  - toàn văn ASTM D1210, D2805, D2794, ISO 6272-2, ISO 6504-3;
  - trang Volza về PCR-728;
  - các trang có dấu †.
- **Không tìm được:** TDS chính thức của PCR-728. TDS dạng PDF của T688 (chỉ có trang bán hàng của nhà cung cấp).
- **Khoá máy chấm mới chạy thử trên 2 bản** (ChatGPT, EAIS 28/10) và 3 câu cố tình sai. Ngưỡng là đặt tay. Cần thêm vài câu trả lời tốt / xấu thật để hiệu chỉnh trước khi dùng làm số đo chính thức.
- **Nháp** ở `/tmp/claude-1000/ko-a/` (ảnh cắt, PDF tải). Công cụ WebFetch tự lưu một số PDF vào thư mục `tool-results` của phiên. Không ghi tệp nào khác trong GÓI.
