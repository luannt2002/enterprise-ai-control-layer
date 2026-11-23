---
id: RS-IV-8-AI-ML
version: 1
status: approved
---
# Research — 8. AI/ML trong phát triển công thức sơn
Nguồn research công khai, không phải tài liệu của khách.
Quy ước độ tin: [chắc] = nhiều nguồn khớp nhau; [một nguồn]; [suy luận] = agent research tự tổng hợp, không có nguồn; [kiến thức nền] = biết từ trước, chưa kiểm lại văn bản gốc; NCC = tài liệu nhà cung cấp (có thể thiên vị). Số trong research là giá trị điển hình của một sản phẩm / nguồn, không phải chuẩn ngành.

- **DoE / thiết kế hỗn hợp (mixture design)**: miền thí nghiệm là một simplex; mô hình bậc hai; tìm vùng "sweet spot" đạt mọi chỉ tiêu. Ví dụ dự đoán độ cứng Martens bên trong miền đã thiết kế. [chắc] https://pcimag.com/articles/86576-computer-aided-tools-for-optimal-mixture-design ; https://radtech.org/proceedings/2014/papers/Waterborne/
- **ML dự đoán tính chất**
  - Tổng quan Le et al., ACS Appl. Mater. Interfaces 17 (2025) 39795–39808: mạng nơ-ron (ANN) phổ biến nhất. Điểm nghẽn là dữ liệu (số lượng, chất lượng, chuẩn hoá), khả năng giải thích, và việc tích hợp vào quy trình. [một nguồn] https://www.european-coatings.com/news/coatings-technologies/machine-learning-transforms-design-of-surface-coatings/
  - Hồi quy tuyến tính dự đoán KU, bóng, độ phủ, DFT với sai số tương đối < 10%. ANN tốt hơn khi nguyên liệu lệch > 20% so với công thức chuẩn. [một nguồn] ECCE6 2007, https://skoge.folk.ntnu.no/prost/proceedings/ecce6_sep07/cdrom/abstract/2778/index.html
  - Mô hình lý–hoá **vẫn cần kiểm chứng thực nghiệm**. [một nguồn] DTU review https://orbit.dtu.dk/en/publications/a-review-of-computer-aided-design-of-paints-and-coatings/
- **Tối ưu Bayes**: **không tìm thấy** nghiên cứu bình duyệt nào cho công thức sơn (chỉ có mô phỏng hoặc mô tả dự án).
- **LLM + RAG tra cứu TDS**: RAG giảm bịa đặt nhờ dựa trên nguồn kiểm được. [chắc] LLaMP https://arxiv.org/abs/2401.17244 ; RAG chemistry survey https://www.cambridge.org/engage/coe/article-details/6960605c5c91413e6ee2de6a
- **Giới hạn**: bịa số; tự tin quá mức; không thay được thử nghiệm phòng lab và hiện trường. [chắc] mục 10; https://www.plasticsengineering.org/2026/06/optimizing-polymeric-coating-formulations-using-ai-011408/
