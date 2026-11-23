---
id: RS3-DOE-HON-HOP
version: 1
status: approved
---
# Research bổ sung — Thiết kế thí nghiệm dạng hỗn hợp (mixture design), theo NIST/SEMATECH e-Handbook
Nguồn research công khai, không phải tài liệu của khách. Tra cứu web ngày 28/10/2026 (mọi URL dưới đây truy cập ngày này), câu tìm kiếm chỉ dùng từ khoá chung. Nguồn chính là sổ tay thống kê kỹ thuật của NIST/SEMATECH, mục 5.5.4.
Quy ước độ tin: [chắc] = nhiều nguồn khớp nhau; [một nguồn]; [suy luận] = agent research tự tổng hợp, không có nguồn; [kiến thức nền] = biết từ trước, chưa kiểm lại văn bản gốc; NCC = tài liệu nhà cung cấp (có thể thiên vị). Số trong research là giá trị điển hình của một sản phẩm / nguồn, không phải chuẩn ngành.

## Khác gì DOE thường
- Trong thí nghiệm hỗn hợp, biến độc lập là tỉ lệ của các thành phần trong một hỗn hợp. [chắc: sổ tay NIST/SEMATECH] https://www.itl.nist.gov/div898/handbook/pri/section5/pri54.htm
- Các tỉ lệ phải cộng lại bằng 1 (tức 100 %); ràng buộc này làm phức tạp cả việc thiết kế lẫn việc phân tích thí nghiệm. [chắc: NIST/SEMATECH] https://www.itl.nist.gov/div898/handbook/pri/section5/pri54.htm
- Đáp ứng được giả định chỉ phụ thuộc tỉ lệ tương đối của các thành phần; lượng hỗn hợp, nếu muốn xét, thì đưa thêm thành một yếu tố riêng. [chắc: NIST/SEMATECH] https://www.itl.nist.gov/div898/handbook/pri/section5/pri54.htm
- Vì tổng cố định, các thành phần không đổi độc lập được; mô hình dạng chính tắc (Scheffé) không có hệ số tự do riêng, hệ số tự do được gộp vào hệ số của từng thành phần. [chắc: NIST/SEMATECH mục 5.5.4.2] https://www.itl.nist.gov/div898/handbook/pri/section5/pri542.htm
- Dạng bậc nhất: E(Y) = Σ βi·xi; dạng bậc hai thêm các số hạng βij·xi·xj cho từng cặp thành phần. [chắc: NIST/SEMATECH mục 5.5.4.2] https://www.itl.nist.gov/div898/handbook/pri/section5/pri542.htm
- Hệ số cặp dương nghĩa là hai thành phần hiệp đồng; âm là đối kháng (ví dụ của NIST đọc kết quả theo cách này). [chắc: NIST/SEMATECH mục 5.5.4.2] https://www.itl.nist.gov/div898/handbook/pri/section5/pri542.htm

## Các kiểu thiết kế chuẩn
- Simplex-lattice {q, m}: với q thành phần, mỗi thành phần lấy m+1 mức cách đều từ 0 đến 1, dùng mọi tổ hợp có tổng bằng 1. [chắc: NIST/SEMATECH mục 5.5.4.2] https://www.itl.nist.gov/div898/handbook/pri/section5/pri542.htm
- Simplex-centroid: gồm các điểm một thành phần, hỗn hợp đôi bằng nhau, hỗn hợp ba bằng nhau, … tới điểm tâm có mọi thành phần bằng nhau. [chắc: NIST/SEMATECH mục 5.5.4.3] https://www.itl.nist.gov/div898/handbook/pri/section5/pri543.htm
- Ví dụ NIST: ba polymer (polyethylene, polystyrene, polypropylene) theo simplex-lattice {3, 2}, đáp ứng là độ giãn dài sợi; mô hình bậc hai chỉ ra cặp hiệp đồng và cặp đối kháng. [chắc: NIST/SEMATECH mục 5.5.4.2] https://www.itl.nist.gov/div898/handbook/pri/section5/pri542.htm

## Khi thành phần có giới hạn trên / dưới
- Khi mỗi thành phần bị chặn Li ≤ xi ≤ Ui thì dùng thiết kế hỗn hợp có ràng buộc. [chắc: NIST/SEMATECH mục 5.5.4.4] https://www.itl.nist.gov/div898/handbook/pri/section5/pri544.htm
- Chỉ có chặn dưới thì vùng thí nghiệm vẫn là một simplex; đổi sang thành phần giả x*i = (xi − Li)/(1 − L), với L là tổng các chặn dưới, rồi thiết kế trên thành phần giả. [chắc: NIST/SEMATECH mục 5.5.4.4] https://www.itl.nist.gov/div898/handbook/pri/section5/pri544.htm
- NIST khuyên khớp mô hình theo thành phần giả. Vùng hẹp hơn do có cả chặn trên thì dùng thiết kế đỉnh cực trị (extreme vertices) hoặc chọn điểm theo D-optimal. [chắc: NIST/SEMATECH mục 5.5.4.4] https://www.itl.nist.gov/div898/handbook/pri/section5/pri544.htm

## Khi nào dùng
- Dùng DOE hỗn hợp khi biến cần tối ưu là tỉ lệ trong một công thức có tổng cố định; dùng DOE thường khi biến chỉnh độc lập được, như tốc độ khuấy hay nhiệt độ sấy. [suy luận]
- Cách giữ tổng bằng một thành phần gánh phần dư (thêm chất này thì bớt nước) làm hiệu ứng của chất được thêm lẫn với hiệu ứng của việc bớt nước. [suy luận]
- Biến quá trình (khuấy, sấy) có thể ghép chung với biến hỗn hợp trong một thí nghiệm; sổ tay NIST nêu khả năng này nhưng không trình bày chi tiết trong mục đã đọc. [một nguồn: NIST/SEMATECH] https://www.itl.nist.gov/div898/handbook/pri/section5/pri54.htm
