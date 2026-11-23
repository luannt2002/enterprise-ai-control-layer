---
id: RS-IV-10-AI-HAY-SAI
version: 1
status: approved
---
# Research — 10. Các kiểu AI tổng quát hay trả lời sai về sơn hệ nước
Nguồn research công khai, không phải tài liệu của khách.
Quy ước độ tin: [chắc] = nhiều nguồn khớp nhau; [một nguồn]; [suy luận] = agent research tự tổng hợp, không có nguồn; [kiến thức nền] = biết từ trước, chưa kiểm lại văn bản gốc; NCC = tài liệu nhà cung cấp (có thể thiên vị). Số trong research là giá trị điển hình của một sản phẩm / nguồn, không phải chuẩn ngành.

1. **Mang lời khuyên của sơn dung môi sang sơn nước.**
   - Sai vì: NC khô do bay hơi và hoà tan một phần lớp cũ. Sơn nước khô do hạt hợp nhất, cồn/thinner có thể làm hỏng màng. Mờ trắng của NC là do hơi nước ngưng tụ; của sơn nước là do tạo màng kém hoặc màng nhạy nước. Dung môi kỵ nước còn gây vùng dính trong hạt nhiều pha.
   - Đúng là: pha loãng và chỉnh theo TDS của hệ nước; chà nhám giữa các lớp.
   - Nguồn: Flexner (mục 3); Mohawk; Dow; Multi-Phase 2012. [chắc]
2. **Lẫn 1K với 2K.**
   - Sai vì: 1K vẫn có thể tự khâu mạch (DAAM/ADH, ổn định trong lon). 2K PU cần chất đóng rắn isocyanate (Dow có cả dung môi pha chất đóng rắn riêng). Khái niệm pot life không áp dụng cho 1K.
   - Nguồn: Gantrade; Dow guide. [chắc]
3. **Lẫn đơn vị độ nhớt.**
   - Sai vì: KU (Stormer, 200 vòng/phút), cP Brookfield, và giây cốc (phụ thuộc lỗ 3/4/5/6 mm, chỉ đúng cho chất lỏng gần Newton) **không có công thức quy đổi chung**. Ngay cả cP đọc trên máy Krebs cũng không khớp máy khác.
   - Đúng là: luôn ghi rõ máy, cánh/cốc, nhiệt độ.
   - Nguồn: TCVN 9879; ISO 2431/TCVN 2092; Caltech. [chắc]
4. **Ghi độ bóng không kèm góc**, hoặc dùng 60° cho sơn mờ.
   - Đúng là: < 10 GU ở 60° thì đo thêm 85°; > 70 GU thì đo thêm 20°. Ví dụ sơn mờ của Hoffmann: 60° = 6–17, còn 85° = 13–40.
   - Nguồn: ISO 2813; Hoffmann. [chắc]
5. **Lẫn cách tính liều.**
   - Có ít nhất bốn cách: % trên tổng công thức; % trên nhựa; % chất rắn tính trên bột/bột mờ; % dạng thương phẩm. BYK ghi rõ "% as delivered" khác "% solid on matting agent".
   - **Cùng một dòng HEUR của Arkema**: loại 25% rắn tính liều theo khô, loại 20% tính theo dạng thương phẩm. ASE/HASE có hoạt chất 25–30%.
   - Ví dụ: 1% dạng thương phẩm của sản phẩm 20% chỉ là 0,2% hoạt chất.
   - Nguồn: BYK; https://coatingmaterials.arkema.com/assets/arkema/TDS_COAPUR™%203025_en_WW.pdf ; Elementis. [chắc]
6. **Bịa thông số TDS** (Tg, MFFT, hàm lượng rắn).
   - Sai vì: dải thực tế rất rộng (König 46–140 s, MFFT 0–55 °C ngay trong một NCC). Số TDS còn chỉ là "điển hình, không phải chỉ tiêu". LLM được ghi nhận là tự tin quá mức: ChemBench (Nature Chemistry 2025) thấy mô hình tốt nhất trung bình hơn chuyên gia nhưng sai cả câu cơ bản và quá tự tin. Mức bịa đặt khác nhau theo từng phân ngành (HalluMat).
   - Đúng là: chỉ trích số khi có TDS hoặc COA; không có thì nói "không biết".
   - Nguồn: https://www.ncbi.nlm.nih.gov/pmc/articles/PMC12226332/ ; https://arxiv.org/abs/2512.22396v1 [chắc]
7. **Bỏ qua pH và thứ tự khi dùng ASE/HASE.**
   - Đúng là: NCC giao ở pH 3–5, chỉ đặc lên khi pH ≥ 7, tối ưu 8–10. Cho ở pha hoàn thiện, pha loãng 1:1 với nước hoặc trợ tạo màng để tránh vón hạt/"shock" (nhất là với nhựa hạt rất nhỏ). Trung hoà bằng amin hữu cơ thay vì amoniac. Khoảng 80% độ nhớt đạt sau 2 h, đủ sau 24 h, nên đo KU sau 24 h.
   - Nguồn: Elementis; Scott Bader https://scottbader.com/?p=13359 [chắc]
8. **Khuyên "thêm phá bọt" mà không cảnh báo hố bom.**
   - Sai vì: phá bọt hoạt động nhờ không tương thích; thừa hoặc khuấy thiếu sẽ gây hố bom. Silicone còn ảnh hưởng khả năng sơn chồng. Vi bọt cần chất khử khí hoặc thấm ướt. Lực khuấy khi scale-up làm đổi kết quả.
   - Nguồn: BYK 2020; Nejad. [chắc]
9. **Gợi ý dung môi hoặc phụ gia không hợp hệ nước.** Ví dụ dung môi aprotic dành cho 2K PU, dung môi kỵ nước. Glycol ether và HĐBM làm tụt nhớt HEUR; trợ tạo màng phân cực làm tụt nhớt HASE.
   - Nguồn: Dow; patent 7741402; Elementis. [chắc về cơ chế; việc AI hay gợi ý sai kiểu này là suy luận]
10. **Không biết sơn hiệu ứng**: lẫn sơn rạn hệ nước (lớp rạn co lại, độ dính và độ dày lớp phủ quyết định vết nứt) với sơn rạn NC (NC nhiều bột, dung môi nhanh). Nguồn: mục 6. [chắc]
11. **Lẫn thang đo ngược chiều nhau**: ISO 2409 cấp 0 là tốt nhất, còn ASTM 5B là tốt nhất; Hegman 8 là 0 µm; MFFT khác Tg; ISO 15184 đi từ chì mềm lên, ASTM D3363 đi từ chì cứng xuống. Còn dùng bút chì để so hai loại sơn khác nhau là sai theo chính ISO. [chắc] mục 4.
12. **Trả lời chung chung khi không có dữ liệu riêng**: một thử nghiệm với ChatGPT cho câu trả lời generic; tác nhân AI chuyên ngành hữu ích hơn. [một nguồn] https://ulprospector.ul.com/21860/pc-ai-in-coatings-formulation/
