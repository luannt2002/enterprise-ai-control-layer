---
id: RS-IV-1-QUY-TRINH-RD
version: 1
status: approved
---
# Research — 1. Quy trình R&D công thức
Nguồn research công khai, không phải tài liệu của khách.
Quy ước độ tin: [chắc] = nhiều nguồn khớp nhau; [một nguồn]; [suy luận] = agent research tự tổng hợp, không có nguồn; [kiến thức nền] = biết từ trước, chưa kiểm lại văn bản gốc; NCC = tài liệu nhà cung cấp (có thể thiên vị). Số trong research là giá trị điển hình của một sản phẩm / nguồn, không phải chuẩn ngành.

#### 1.1 Các giai đoạn
1. **Yêu cầu (spec)**: độ bóng ở góc nào, độ cứng, mức kháng chất lỏng, VOC, cách thi công, thời gian khô. Mọi lớp phủ đều phải cân nhiều yêu cầu cùng lúc: ngoại quan, cơ tính, độ bền, tính thi công. [một nguồn] CoatingsTech 2005, https://www.paint.org/?p=233462
2. **Benchmark mẫu thị trường**: đo mẫu đối thủ bằng đúng bộ phép thử của mình. Nếu cần biết thành phần thì phân tích ngược (deformulation): FTIR trên màng khô chỉ cho biết **loại nhựa**. Phụ gia ở hàm lượng rất thấp thì FTIR "gần như không thấy". TGA/tro cho biết phần vô cơ. [một nguồn] https://www.eag.com/app-note/the-art-and-science-of-paint-deformulation/
3. **Chọn nguyên liệu qua TDS/SDS**. Số trong TDS là "giá trị điển hình, không phải chỉ tiêu bán hàng". [một nguồn, NCC] Dow guide, chú thích dưới bảng: https://discover.univarsolutions.com/assets/files/case/Dow-Solvents-and-Additives-for-Coatings-Selection-Guide.pdf
4. **Công thức khởi điểm (starting-point formulation) của NCC**: tiết kiệm thời gian nhưng không phải lời giải có sẵn. [một nguồn] https://ulprospector.ul.com/knowledge/wp-json/wp/v2/posts/11380
5. **Mẻ phòng thí nghiệm → đo → lặp**. Cách phổ biến là đổi một biến mỗi lần (OFAT), nhưng cách này bỏ sót tương tác giữa các biến. DoE thì nên chạy theo thứ tự ngẫu nhiên. [chắc] https://www.paint.org/wp-content/uploads/2021/09/JUNE00_Coating-Process-Quality-Improvement-through-Designed-Experiments.pdf ; https://www.paint.org/wp-content/uploads/2021/09/Hard-to-Change-Factors-in-a-Designed-Experiment_Feb-2018.pdf
6. **Độ ổn định trong lon và lão hoá cấp tốc** (xem 4.14 và 11.6).
7. **Scale-up/pilot**: lực cắt thay đổi theo kích thước nồi và cánh khuấy, làm hiệu quả phá bọt khác với lúc ở phòng thí nghiệm. [một nguồn, NCC] BYK, PCI 06/2020, https://cdn.byk.com/fileadmin/BYK/Company_News/Press_and_Media/Articles/PCIMAG_202006_Understanding_Defoamer_Chemistry.pdf
8. **QC sản xuất**: giữ mẻ sau giống mẻ trước. **Hỗ trợ kỹ thuật (technical service)**: thử trên dây chuyền của khách. [suy luận, dựa trên mô tả công việc R&D/QC trong kết quả tìm kiếm]

#### 1.2 Pha nghiền (grind) và pha hoàn thiện (let-down)
- **Grind**: bột màu khô được trộn dưới lực cắt cao, hỗn hợp đặc, hàm lượng rắn cao, để thấm ướt và phá kết tụ. **Let-down**: thêm nhựa và các thành phần chỉ cần khuấy vừa. Chất diệt khuẩn thường cho ở cuối để tránh nhiệt. [chắc] US8952081, https://patents.google.com/patent/US8952081
- **Sơn bóng gỗ trong (clear)** thường không có pha nghiền màu. Chỉ có phân tán bột mờ (silica) [suy luận].
- **Thứ tự cho trong một ví dụ sơn gỗ (bằng sáng chế)**: nhũ tương → nước → chất trợ tạo màng → phá bọt → thấm ướt → bột mờ → nước → chất tạo đặc, rồi khuấy thêm 15 phút. Tổng 45 phút, 300–500 vòng/phút. [một nguồn] https://image-ppubs.uspto.gov/dirsearch-public/print/downloadPdf/9862856
- **Thông số máy phân tán tốc độ cao (HSD)**:
  - Tốc độ đầu cánh khoảng 4.800–5.200 ft/min (≈24–26 m/s).
  - Cánh đường kính ≈ 1/3 đường kính nồi, cách đáy ≥ 0,5 đường kính cánh.
  - Kiểm Hegman sau khoảng 15–20 phút.
  - [chắc] https://www.mixers.com/resources/mixing-technology-reports/designing-high-speed-dispersers-for-large-scale-mixing-processes/ ; https://pcimag.com/articles/90302-a-practical-guide-to-high-speed-dispersion
- **Bột mờ dạng bột**: silica fumed cần lực cắt cao; silica kết tủa cần 10–15 phút. [một nguồn, NCC] Hoffmann poster (link ở 11.5). Hướng dẫn của cùng NCC ghi "15 phút dissolver ở 4,2 m/s" [một nguồn, tôi chỉ thấy qua tóm tắt tìm kiếm].
- **Phá bọt trong thí nghiệm của BYK**: 0,3% thêm sau, khuấy 3 phút ở 2 m/s. [một nguồn, NCC] BYK PCI 2020.
