# Điểm tin cậy của LLM cho định tuyến, chặn cổng và từ chối trả lời: hiệu chỉnh (calibration), dự đoán có chọn lọc, bộ kiểm groundedness và cách đặt ngưỡng

> Ghi chú cho người viết báo cáo. Thời điểm: 23/11/2026. Nhãn mức đọc của từng nguồn:
> - **[read in full]**: tôi nhận được nguyên văn toàn bộ trang (chỉ áp dụng cho trang docs của AWS và Azure).
> - **[full text, passages read]**: tôi tự trích văn bản PDF ra (`pdftotext`) rồi đọc trực tiếp các đoạn liên quan (Kadavath 2022, Rodrigues & Vas 2026).
> - **[full HTML via fetch-summary]**: công cụ fetch tải toàn văn HTML, một mô hình tóm tắt trích số liệu cho tôi. Tôi không tự đối chiếu từng con số với bảng gốc.
> - **[abstract page read]**: chỉ đọc trang tóm tắt arXiv, cũng qua mô hình tóm tắt.
> - **[search snippet only]**: chỉ thấy trong đoạn trích kết quả tìm kiếm.
> - **[own computation]**: tôi tự tính bằng `awk` trong phiên này.
>
> Ngoài hai nhãn đầu, mọi nhãn khác đều nghĩa là **chưa đọc toàn văn**.
> Tôi ghi tháng của các bài arXiv theo mã bài (ví dụ 2303 = tháng 3/2023). Hội nghị chỉ ghi khi trang arXiv có ghi.

## 1. Xác suất token của LLM có được hiệu chỉnh (calibrated) không, và có ổn định quanh ngưỡng không?

### Takeaway
Xác suất token chỉ được hiệu chỉnh khá tốt ở **mô hình nền (base) cỡ lớn**, với **đúng định dạng** câu hỏi (lựa chọn có gắn chữ cái, few-shot). Hậu huấn luyện (RLHF/post-training) làm hiệu chỉnh tệ đi rõ rệt. Xác suất cũng nhạy với thứ tự lựa chọn, token nhãn, định dạng prompt và ngôn ngữ ngoài tiếng Anh. Ở `temperature=0`, kết quả vẫn dao động giữa các lần chạy vì nhân tính toán phía server không bất biến theo kích thước lô (batch size).

Vì vậy, luận điểm "một lượt forward cho ra xác suất thật, nên `if prob < 0.90` là an toàn" **không đứng vững** nếu chưa đo hiệu chỉnh trên dữ liệu có nhãn của chính miền đó.

### Cited Findings
- **Kadavath và cộng sự (Anthropic, 07/2022, sửa lại 11/2022) [full text, passages read].**
  - Nguyên văn: "when we use a format with visible lettered answer options, large models are very well calibrated on diverse multiple choice questions". Hiệu chỉnh tốt lên khi mô hình lớn hơn, và khi chuyển từ zero-shot sang few-shot.
  - Thay một lựa chọn bằng "none of the above" thì "reduces accuracy and calibration significantly".
  - Các mô hình được nghiên cứu có cỡ 800M, 3B, 12B và 52B. Ở các tác vụ khó, nhóm mô hình nhỏ "are only well-calibrated because they are making trivial predictions".
  - Tự đánh giá: "Self-evaluations are well-calibrated few-shot, though models aren't as well-calibrated zero-shot."
  - Nguồn: [arXiv 2207.05221](https://arxiv.org/abs/2207.05221)
- **Kadavath 2022, phần RLHF [full text, passages read].**
  - Chính sách RLHF "naively appear very miscalibrated". Một nhiệt độ chung T = 2.5 "largely fixes calibration issues" trên ba bài đánh giá.
  - Tác giả tự cảnh báo: "more intensive RL training might distort calibration in ways that cannot be remedied in this way". Mô hình tinh chỉnh cho mục đích riêng "will not be so well-calibrated".
  - Nguồn: [arXiv 2207.05221](https://arxiv.org/abs/2207.05221)
- **Báo cáo kỹ thuật GPT-4 (OpenAI, 03/2023) [full HTML via fetch-summary].**
  - "the pre-trained model is highly calibrated… after the post-training process, the calibration is reduced".
  - Chú thích Hình 8: "The post-training hurts calibration significantly" (đo trên một tập con MMLU).
  - Phần chữ không có giá trị ECE; con số chỉ nằm trong ảnh và tôi chưa kiểm.
  - Nguồn: [arXiv 2303.08774](https://arxiv.org/html/2303.08774v6)
- **Kalai, Nachum, Vempala, Zhang (09/2025) [full HTML via fetch-summary].**
  - Nhắc lại: "base models are often found to be calibrated, in contrast to post-trained models". Hình 2 so sánh hiệu chỉnh của GPT-4 trước và sau RL.
  - Nguồn: [arXiv 2509.04664](https://arxiv.org/html/2509.04664)
- **Tian và cộng sự (EMNLP 2023) [abstract page read].**
  - Với mô hình RLHF (ChatGPT, GPT-4, Claude), độ tin cậy do mô hình tự nói ra bằng chữ (verbalized) thường hiệu chỉnh tốt hơn xác suất có điều kiện của token. Đo trên TriviaQA, SciQ và TruthfulQA.
  - Cách này "often reducing the expected calibration error by a relative 50%".
  - Nguồn: [arXiv 2305.14975](https://arxiv.org/abs/2305.14975)
- **Xiong và cộng sự (ICLR 2024) [abstract page read].**
  - Độ tin cậy nói bằng chữ "tend to be overconfident".
  - Khả năng phân biệt câu đúng với câu sai rất yếu: khoảng cách giữa phương pháp white-box và black-box hẹp, "0.522 to 0.605 in AUROC". AUROC 0.5 tương đương đoán ngẫu nhiên.
  - Lấy mẫu nhiều lần và đo độ nhất quán giữa các câu trả lời giúp giảm tự tin thái quá.
  - Nguồn: [arXiv 2306.13063](https://arxiv.org/abs/2306.13063)
- **Zheng và cộng sự (ICLR 2024 Spotlight) [abstract page read].**
  - LLM có "selection bias": thích một mã lựa chọn (ví dụ "A") bất kể nội dung, nên đổi thứ tự lựa chọn là đáp án đổi theo.
  - Nguyên nhân chính là "token bias": mô hình đã gán xác suất tiên nghiệm cao hơn cho một số token nhãn ngay trước khi đọc các lựa chọn.
  - PriDe khử thiên lệch bằng cách hoán vị nội dung lựa chọn trên một tập mẫu nhỏ.
  - Nguồn: [arXiv 2309.03882](https://arxiv.org/abs/2309.03882)
- **Pezeshkpour & Hruschka (08/2023) [abstract page read].**
  - Đổi thứ tự lựa chọn tạo khoảng cách hiệu năng "approximately 13% to 75%" trên các benchmark, kể cả khi có ví dụ few-shot.
  - Nguyên nhân: mô hình phân vân giữa 2–3 lựa chọn đứng đầu, cộng với thiên lệch vị trí.
  - Hai cách hiệu chỉnh cải thiện được tối đa 8 điểm phần trăm.
  - Nguồn: [arXiv 2308.11483](https://arxiv.org/abs/2308.11483)
- **Sclar và cộng sự (ICLR 2024) [search snippet only].**
  - Thay đổi định dạng prompt rất nhỏ (dấu phân cách, khoảng trắng, chữ hoa) làm điểm chênh tới 76 điểm accuracy với LLaMA-2-13B few-shot.
  - Độ nhạy này vẫn còn khi tăng cỡ mô hình, thêm ví dụ few-shot hay dùng instruction tuning.
  - Theo một bản tóm tắt bên thứ ba, GPT-3.5-Turbo có độ chênh trung vị 6.4 điểm, tối đa 56.2 điểm.
  - Nguồn: [arXiv 2310.11324](https://arxiv.org/pdf/2310.11324v2), [kỷ yếu ICLR](https://proceedings.iclr.cc/paper_files/paper/2024/file/6c0e99d736da621403018ca7b32b1a4d-Paper-Conference.pdf)
- **Atil và cộng sự (08/2024, sửa lại 04/2025) [abstract page read].**
  - Năm LLM "configured to be deterministic", tám tác vụ, chạy 10 lần mỗi tác vụ.
  - Kết quả: "accuracy variations up to 15% across naturally occurring runs". Khoảng cách giữa lần tốt nhất và tệ nhất có thể tới 70%.
  - Không mô hình nào cho chuỗi output giống hệt nhau một cách đáng tin.
  - Nguồn: [arXiv 2408.04667](https://arxiv.org/abs/2408.04667)
- **Horace He / Thinking Machines (10/09/2025) [full HTML via fetch-summary; blog kỹ thuật của chính nhóm tác giả].**
  - Nguyên nhân gốc của tính không tất định ở `temperature=0`: nhân tính toán không bất biến theo batch size, mà batch size lại đổi theo tải server.
  - Thí nghiệm: 1000 lần sinh ở T=0 với Qwen3-235B-A22B ra 80 kết quả khác nhau. Bật nhân bất biến theo batch thì 1000 kết quả giống hệt nhau.
  - Cái giá: thời gian chạy tăng từ 26 s lên 42 s (khoảng 1.6 lần) với Qwen3-8B.
  - Nguồn: [Thinking Machines](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)
- **Hiệu chỉnh đa ngôn ngữ [search snippet only].**
  - XQuAD zero-shot: ECE trung bình ở các ngôn ngữ ngoài tiếng Anh là 18%, tiếng Anh là 7.32%. Mức tăng ECE (+145%) lớn hơn mức tăng lỗi (+69.7%). Nguồn: [arXiv 2311.08669](https://arxiv.org/pdf/2311.08669)
  - LLaMA3: ECE trung bình 23.1% ngoài tiếng Anh, 4.6% với tiếng Anh. Khảo sát trên hơn 100 ngôn ngữ và 6 họ mô hình. Chiều lệch phụ thuộc mô hình: LLaMA3 thiếu tự tin ở ngôn ngữ ngoài tiếng Anh, Aya tự tin thái quá ở cả hai nhóm. Nguồn: [arXiv 2510.03136](https://arxiv.org/abs/2510.03136), 10/2025
  - mBERT/XLM-R: ECE ở trường hợp xấu nhất cao gấp 2–5 lần tiếng Anh. Temperature scaling hạ ECE trung bình ngoài tiếng Anh trên XNLI từ 13.34 xuống 6.74. Nguồn: [arXiv 2210.12265](https://arxiv.org/html/2210.12265), 2022

### Inferences
- "Xác suất" lấy từ softmax của một lượt forward chỉ là một con số đã chuẩn hoá. Hiệu chỉnh là tính chất thực nghiệm của cặp (mô hình, prompt, phân phối dữ liệu): phải đo trên dữ liệu có nhãn. Các bằng chứng thuận lợi nhất (Kadavath, GPT-4) đều nói về mô hình nền lớn với định dạng chuẩn. Trong khi đó, "mô hình quyết định cỡ nhỏ" của các framework doanh nghiệp thường là mô hình đã instruction-tune hoặc RLHF, chạy zero-shot. Đây chính là vùng mà các nguồn trên cho thấy hiệu chỉnh tệ đi.
- Dữ liệu của chủ máy khớp với hiện tượng đã được ghi nhận. Cùng một câu hỏi cho xác suất 0.43–0.53 quanh ngưỡng 0.5, đảo kết quả 3/132 lần. Tỉ lệ đảo là 2.3%, khoảng tin cậy Wilson 95% là [0.8%, 6.5%] [own computation]. Có ba lời giải thích bổ sung cho nhau:
  - (a) Không tất định phía server do batch size (He 2025; Atil 2024).
  - (b) Một điểm số quanh 0.5 tự nó cho biết mô hình đang phân vân giữa các lựa chọn hàng đầu. Pezeshkpour cho thấy đây đúng là vùng mà nhiễu (thứ tự, định dạng) lật được kết quả.
  - (c) Đầu vào tiếng Việt, ngôn ngữ mà ECE được dự báo là xấu hơn tiếng Anh. Tôi nhớ XQuAD có tiếng Việt, nhưng chưa kiểm lại trong phiên này.
- Một ngưỡng cố định 0.90 không chuyển được từ framework này sang framework khác. Với mô hình hậu huấn luyện tự tin thái quá, phần lớn câu sai vẫn có xác suất trên 0.90 và lọt qua. Với mô hình thiếu tự tin ở ngôn ngữ ngoài tiếng Anh (LLaMA3), quá nhiều câu đúng sẽ bị chuyển sang người. Chiều lệch là của riêng từng mô hình, nên chỉ đo mới biết.
- Hệ quả thiết kế: đầu ra của mô hình quyết định nên coi là một **điểm số (score)** cần hiệu chỉnh và đặt ngưỡng bằng dữ liệu, không phải một xác suất có thể dùng thẳng.

### Gaps
- Chưa lấy được giá trị ECE trước và sau hậu huấn luyện của GPT-4: chỉ có trong ảnh Hình 8, phần chữ không có.
- Chưa đọc toàn văn Zhao và cộng sự 2021 ("Calibrate Before Use", contextual calibration, các thiên lệch majority-label, recency và common-token). Tôi chỉ biết qua kiến thức nền, nên không trích.
- Không tìm thấy nghiên cứu hiệu chỉnh nào riêng cho tiếng Việt với SLM zero-shot ở dạng câu hỏi đóng. Chưa xác minh XQuAD có tiếng Việt trong phiên này.
- Chưa có số đo về độ dao động xác suất giữa các lần chạy **trên chính xác suất của token nhãn**. He 2025 và Atil 2024 đo trên chuỗi output và accuracy, không đo trên phân phối xác suất.

## 2. Các phương pháp hiệu chỉnh và đặt ngưỡng; cần bao nhiêu mẫu có nhãn để có bảo đảm?

### Takeaway
Có công cụ đặt ngưỡng với bảo đảm thống kê: temperature scaling, conformal prediction, conformal risk control, Learn-then-Test và selective evaluation. Tất cả đều cần một **tập hiệu chỉnh có nhãn, cùng phân phối với dữ liệu thật (exchangeable)**:
- vài chục mẫu cho bảo đảm lỏng;
- khoảng 1000 mẫu theo khuyến nghị thực hành;
- vài nghìn mẫu cho bảo đảm chặt.

Bảo đảm mất hiệu lực khi phân phối dịch chuyển (ngôn ngữ mới, intent mới, prompt hay mô hình mới).

### Cited Findings
- **Temperature scaling.**
  - Kadavath: một nhiệt độ duy nhất T = 2.5 sửa phần lớn hiệu chỉnh của chính sách RLHF [full text, passages read]. Nguồn: [arXiv 2207.05221](https://arxiv.org/abs/2207.05221)
  - Desai & Durrett (EMNLP 2020): BERT và RoBERTa được hiệu chỉnh tốt ngay trong miền khi chưa xử lý gì thêm. Temperature scaling giảm thêm sai số hiệu chỉnh trong miền. Label smoothing giúp ngoài miền. Ngoài miền, sai số hiệu chỉnh thấp hơn các baseline không pretrain tới 3.5 lần [abstract page read]. Nguồn: [arXiv 2003.07892](https://arxiv.org/abs/2003.07892)
- **Angelopoulos & Bates, "A Gentle Introduction to Conformal Prediction" (v6, 12/2022) [full HTML via fetch-summary].**
  - "choosing a calibration set of size n=1000 is sufficient for most purposes". Với n=1000 và α=0.1, độ phủ "typically between .88 and .92".
  - Độ phủ, có điều kiện theo tập hiệu chỉnh, tuân theo phân phối Beta(n+1−l, l) và hội tụ với tốc độ O(n^-1/2).
  - Bảng 1 (δ=0.1, α=0.1) cho cỡ n cần để đạt độ lệch ε:

    | ε | n cần |
    |---|---|
    | 0.1 | 22 |
    | 0.05 | 102 |
    | 0.01 | 2491 |
    | 0.005 | 9812 |
    | 0.001 | 244390 |

  - Conformal risk control chọn ngưỡng λ̂ sao cho kỳ vọng mất mát ≤ α. "Learn then Test" kiểm soát cả các rủi ro không đơn điệu.
  - Mọi bảo đảm dựa trên giả định exchangeability.
  - Nguồn: [arXiv 2107.07511](https://arxiv.org/html/2107.07511)
- **Kumar và cộng sự (ICML 2023 workshop) [abstract page read].**
  - Conformal prediction cho câu hỏi trắc nghiệm với LLM: độ bất định conformal "tightly correlated" với accuracy, dùng được cho selective classification.
  - Bài có xét việc exchangeability có còn đúng khi câu hỏi đến từ môn học nằm ngoài tập hiệu chỉnh hay không, nhưng tôi chưa đọc kết quả phần này.
  - Nguồn: [arXiv 2305.18404](https://arxiv.org/abs/2305.18404)
- **Quach và cộng sự (ICLR 2024) [abstract page read].** Conformal language modeling: lấy mẫu dần, dùng quy tắc dừng và quy tắc loại đã hiệu chỉnh. Tập kết quả chứa ít nhất một câu trả lời chấp nhận được với xác suất cao. Nguồn: [arXiv 2306.10193](https://arxiv.org/abs/2306.10193)
- **Mohri & Hashimoto (02/2024; trang arXiv không ghi hội nghị) [abstract page read].**
  - "Conformal factuality": cơ chế back-off làm câu trả lời bớt cụ thể hoặc bỏ bớt claim cho tới khi bảo đảm đứng vững.
  - Đạt bảo đảm đúng 80–90% mà vẫn giữ phần lớn nội dung. Chỉ cần "very few human-annotated samples".
  - Đánh giá trên FActScore, NaturalQuestions và MATH.
  - Nguồn: [arXiv 2402.10978](https://arxiv.org/abs/2402.10978)
- **Jung, Brahman, Choi (07/2024; trang arXiv không ghi hội nghị) [abstract page read].**
  - Selective evaluation: LLM judge chỉ phán khi đủ tin cậy, kèm bảo đảm có thể chứng minh về mức đồng thuận với người.
  - Cascade: mô hình rẻ phán trước, khó thì đẩy lên mô hình mạnh hơn.
  - Trên tập con Chatbot Arena mà GPT-4 hầu như không bao giờ đạt 80% đồng thuận, phương pháp dùng Mistral-7B bảo đảm được trên 80% đồng thuận với độ phủ gần 80%.
  - Nguồn: [arXiv 2407.18370](https://arxiv.org/abs/2407.18370)
- **Joren và cộng sự (Google, 11/2024, sửa lại 04/2025) [full HTML via fetch-summary].**
  - Selective generation: hồi quy logistic gộp hai tín hiệu, tự đánh giá của mô hình (P(True) với mô hình mở, P(Correct) với mô hình đóng) và nhãn "đủ ngữ cảnh" (sufficient context).
  - Mô hình từ chối trả lời khi điểm thấp hơn ngưỡng. Ngưỡng được đặt theo mức độ phủ (coverage) ước lượng.
  - Nguồn: [arXiv 2411.06037](https://arxiv.org/html/2411.06037)
- **AWS Bedrock Guardrails (docs, truy cập 11/2026) [read in full].**
  - Ngưỡng nhận giá trị từ 0 đến 0.99. Khi đổi tier, "test your grounding and relevance thresholds with your own data before you deploy".
  - Với Standard tier, ngưỡng 0.7 là "reasonable starting point".
  - Nguồn: [AWS docs](https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html)
- **Cỡ mẫu tối thiểu khi không có lỗi nào [own computation].** Để khẳng định tỉ lệ lỗi trong vùng tự trả lời ≤ p ở độ tin cậy 95%, công thức m ≥ ln(0.05)/ln(1−p) cho:

  | p | m tối thiểu |
  |---|---|
  | 10% | 29 |
  | 5% | 59 |
  | 2% | 149 |
  | 1% | 299 |

  Đây là số mẫu **được tự trả lời** (đã vượt ngưỡng) mà phải không có lỗi nào. Mỗi lỗi quan sát được sẽ làm số mẫu cần tăng thêm.

### Inferences
- Thay `if prob < 0.90` bằng quy trình: (1) lấy một tập hiệu chỉnh có nhãn của đúng miền và đúng ngôn ngữ; (2) chọn ngưỡng theo mục tiêu rủi ro, ví dụ "lỗi trong vùng tự trả lời ≤ 2% với độ tin cậy 95%", bằng Learn-then-Test hoặc chặn trên Clopper-Pearson theo từng ngưỡng ứng viên; (3) đặt lại ngưỡng mỗi khi đổi mô hình, prompt, nhãn, ngôn ngữ hoặc phiên bản server.
- Mục tiêu lỗi 1–2% cần vài trăm tới vài nghìn mẫu có nhãn (bảng của Angelopoulos và phép tính ở trên). 30 hay 132 mẫu chỉ đủ phát hiện các khác biệt rất lớn.
- Kadavath (T = 2.5) và Desai & Durrett đều cho thấy temperature scaling là bước rẻ, nên làm trước. Nó giữ nguyên thứ hạng nên không đổi accuracy, chỉ làm cho giá trị điểm có nghĩa hơn khi đặt ngưỡng. Nó không sửa được lỗi phân biệt kém (AUROC thấp, xem Xiong 2024).

### Gaps
- Chưa có nguồn đã đọc về Platt scaling hay isotonic regression áp riêng cho LLM. Đây là phương pháp chuẩn (Guo 2017, Platt 1999), nhưng tôi không tải nguồn trong phiên này.
- Chưa đọc kết quả thực nghiệm của Kumar 2023 về việc vi phạm exchangeability ngoài môn học.
- Chưa có số đo nào cho thấy một ngưỡng đặt bằng conformal còn giữ được bảo đảm sau khi nhà cung cấp cập nhật mô hình. Mới chỉ là suy luận từ giả định exchangeability.

## 3. Bộ phân loại nhỏ đã tinh chỉnh so với định tuyến zero-shot bằng LLM; cascade và router

### Takeaway
Với intent cố định và có nhãn, encoder nhỏ tinh chỉnh (RoBERTa, SetFit) bằng hoặc hơn LLM zero-shot về accuracy, và nhanh và rẻ hơn khoảng 100–1000 lần. LLM thắng khi phải nhận diện câu ngoài phạm vi (out-of-scope, OOS), khi schema thay đổi, khi thiếu nhãn, hoặc khi đầu vào nhiễu.

Kiến trúc lai được đo nhiều nhất: bộ phân loại rẻ chạy trước, ca bất định thì đẩy lên LLM. Cascade và router (FrugalGPT, RouteLLM) báo tiết kiệm chi phí lớn, nhưng các số liệu đó do chính tác giả tự đo.

### Cited Findings
- **Rodrigues & Vas (arXiv 2608.20371, ngày 19/06/2026; preprint, chưa qua bình duyệt, tác giả từ một công ty voice-AI) [full text, passages read].**
  - Dữ liệu tiếng Anh: ATIS (893 câu test) và CLINC150 (5,500 câu test), có khoảng tin cậy bootstrap 95% và kiểm định McNemar.
  - Accuracy:
    - ATIS: RoBERTa 95.9, Claude Haiku zero-shot 84.1 (p < 10⁻³).
    - CLINC150: 89.1 và 88.5, coi là hoà (p = 0.24).
  - Những chỗ LLM hơn:
    - Recall câu OOS: 85.6 so với 58.1 của RoBERTa.
    - Nhiễu ASR ở mức 0 dB: 92.5 so với 80.0.
    - Schema mới của một app khác: bộ phân loại đạt 0%, LLM đạt khoảng 94%.
  - Độ trễ đo qua 1000 lần gọi: RoBERTa p50 là 2.4 ms; Claude p50 là 981 ms, p95 là 1,787 ms; chi phí $0.25 cho 1000 lần gọi.
  - Khuyến nghị: dùng fallback "when confidence is low". Giới hạn tác giả tự nêu: chỉ tiếng Anh, một LLM, chỉ zero-shot.
  - Nguồn: [arXiv 2608.20371](https://arxiv.org/pdf/2608.20371)
- **Arora, Jain, Merugu (Amazon; EMNLP 2024 Industry) [abstract page read].**
  - So bảy LLM (in-context learning thích ứng, chain-of-thought) với SetFit.
  - Hệ lai định tuyến theo độ bất định đạt accuracy kém LLM thuần không quá 2%, với độ trễ giảm 50%.
  - Khả năng phát hiện OOS của LLM "depends significantly" vào độ rộng của nhãn intent và kích thước không gian nhãn.
  - Phương pháp OOS hai bước dựa trên biểu diễn nội bộ cho Mistral-7B cải thiện trên 5%.
  - Nguồn: [arXiv 2410.01627](https://arxiv.org/abs/2410.01627)
  - Theo đoạn trích tìm kiếm, SetFit nhanh hơn LLM tốt nhất (Claude 3 Haiku) khoảng 56 lần [search snippet only].
- **SetFit (Tunstall và cộng sự, 09/2022) [abstract page read].** Tinh chỉnh few-shot Sentence Transformer không cần prompt. Kết quả "comparable" với PEFT và PET, huấn luyện nhanh hơn một bậc độ lớn, dùng ít tham số hơn nhiều bậc. Nguồn: [arXiv 2209.11055](https://arxiv.org/abs/2209.11055)
- **arXiv 2602.18922 (02/2026) [search snippet only].** SetFit 22M tham số đạt 91.1% ± 1.7, hơn GPT-oss-20b. Con số 4-shot "~79%" của LLM là ngoại suy, không phải đo thật. Độ trễ của LLM cao hơn trên 700 lần. Nguồn: [arXiv 2602.18922](https://arxiv.org/html/2602.18922v1)
- **arXiv 2607.27421 (07/2026) [search snippet only].** 41 mô hình open-weight phân loại intent zero-shot. Accuracy trung bình 0.468 trên CLINC150 và 0.388 trên Banking77. Nguồn: [arXiv 2607.27421](https://arxiv.org/pdf/2607.27421)
- **FrugalGPT (Chen, Zaharia, Zou, 05/2023) [abstract page read].** Cascade học cách chọn tổ hợp LLM cho từng truy vấn. Bằng GPT-4 với "up to 98% cost reduction", hoặc hơn GPT-4 4% accuracy ở cùng chi phí. Do tác giả tự đo. Nguồn: [arXiv 2305.05176](https://arxiv.org/abs/2305.05176)
- **RouteLLM (Ong và cộng sự, 06/2024, sửa lại 02/2025) [abstract page read].**
  - Router huấn luyện bằng dữ liệu preference, có tăng cường dữ liệu. Tiết kiệm "over 2 times in certain cases" mà không giảm chất lượng. Vẫn hoạt động khi đổi cặp mô hình.
  - Nguồn: [arXiv 2406.18665](https://arxiv.org/abs/2406.18665)
  - Blog LMSYS ngày 01/07/2024 của chính nhóm tác giả, số tự báo [full HTML via fetch-summary]:
    - Tiết kiệm "over 85% on MT Bench, 45% on MMLU, and 35% on GSM8K" mà vẫn đạt 95% hiệu năng GPT-4.
    - Ngưỡng được báo theo **tỉ lệ số lần gọi sang mô hình mạnh** (ví dụ 14–26% lượt gọi GPT-4 trên MT Bench).
    - Bằng chất lượng của Martian và Unify AI nhưng rẻ hơn trên 40%.
  - Nguồn: [LMSYS blog](https://lmsys.org/blog/2024-07-01-routellm/)
- **So sánh router của chủ máy [own computation].** Khoảng tin cậy Wilson 95%:
  - 24/30 = 0.800, khoảng [0.627, 0.905].
  - 23/30 = 0.767, khoảng [0.591, 0.882].

### Inferences
- Kết quả "24/30 so với 23/30" của chủ máy không phân biệt được mô hình quyết định với quy tắc tất định: hai khoảng tin cậy gần như trùng nhau. Muốn biết bên nào hơn cần vài trăm câu có nhãn và kiểm định McNemar trên các cặp bất đồng (như Rodrigues & Vas làm với 893 và 5,500 câu).
- Kết quả này khớp với hình mẫu chung: khi không gian intent hẹp và ổn định, một quy tắc hoặc bộ phân loại rẻ ngang hoặc hơn LLM zero-shot. LLM chỉ đáng tiền ở lớp OOS và schema động.
- Chỗ đặt "điểm tin cậy" đáng tin hơn là xác suất đầu ra của một encoder tinh chỉnh, đã temperature-scale và đặt ngưỡng trên tập hiệu chỉnh (Desai & Durrett), rồi đẩy ca bất định lên LLM (Arora) hoặc lên người. Cách này tốt hơn xác suất token của một SLM zero-shot.
- Số tiết kiệm của RouteLLM và FrugalGPT do tác giả tự đo trên benchmark tiếng Anh công khai. Không được dùng thẳng làm kỳ vọng cho luồng doanh nghiệp tiếng Việt.

### Gaps
- Chưa đọc FrugalGPT bản đầy đủ: chưa biết bộ chấm điểm dùng để quyết dừng hay leo thang, và cách đặt ngưỡng của nó.
- Không tìm thấy so sánh có kiểm soát giữa SLM zero-shot và encoder tinh chỉnh **trên intent tiếng Việt**.
- Chưa có số ECE của SetFit hay RoBERTa trên tập intent trong các nguồn đã đọc (Rodrigues & Vas không báo ECE).

## 4. Bộ kiểm groundedness ("ngữ cảnh có đủ hay có hỗ trợ câu trả lời không")

### Takeaway
Các bộ kiểm tốt nhất trên LLM-AggreFact chỉ đạt khoảng 75–80% balanced accuracy (BAcc), dù là mô hình nhỏ 0.4–8B hay LLM lớn. Các checker nhỏ (MiniCheck 770M, HHEM 0.1B) gần bằng GPT-4 với chi phí thấp hơn hàng trăm lần. Hai sản phẩm thương mại (AWS, Azure) không công bố accuracy trong docs.

Hầu hết các bộ này kiểm **câu trả lời sau khi sinh** so với nguồn, không kiểm "ngữ cảnh có đủ để trả lời câu hỏi không" trước khi sinh. Chúng chấm từng câu hoặc từng claim một cách khắt khe, và được ghi nhận là yếu khi phải suy luận qua nhiều câu hoặc nhiều bước nhảy (multi-hop).

### Cited Findings
- **MiniCheck (Tang, Laban, Durrett; EMNLP 2024) [full HTML via fetch-summary].**
  - BAcc trên tập test LLM-AggreFact: MiniCheck-FT5 (770M) đạt 74.7, GPT-4 đạt 75.3, AlignScore đạt 70.4.
  - Ngưỡng cố định t = 0.5, không tinh chỉnh trên tập validation: "we do not follow this trend in order to focus on building systems that can be deployed zero-shot".
  - Chi phí trên 13K câu test: $0.24 so với $107 của GPT-4, tức rẻ hơn trên 400 lần.
  - Mỗi câu được kiểm riêng và được coi là supported nếu có bất kỳ tài liệu nào hỗ trợ. Tách claim (claim decomposition) không giúp ích.
  - Các checker chuyên dụng trước đó "struggle with reasoning across multiple sentences". Suy luận qua nhiều tài liệu không nằm trong phạm vi benchmark.
  - Nguồn: [arXiv 2404.10774](https://arxiv.org/html/2404.10774v2)
- **Bảng xếp hạng LLM-AggreFact (truy cập 23/11/2026; trang không ghi ngày cập nhật) [full HTML via fetch-summary].**

  | Hạng | Mô hình | Cỡ | Điểm trung bình |
  |---|---|---|---|
  | 1 | nimble-v4-max | 27B | 79.5 |
  | 9 | Bespoke-MiniCheck-7B | 7B | 77.4 |
  | 10 | Claude-3.5 Sonnet | không ghi | 77.2 |
  | 13 | Granite Guardian 3.3 | 8B | 76.5 |
  | 15 | gpt-4o-2024-05-13 | không ghi | 75.9 |
  | — | FactCG-DeBERTa-L | 0.4B | 75.6 |
  | — | MiniCheck-Flan-T5-L | 0.8B | 75.0 |

  - Nhiều mục đứng đầu là sản phẩm thương mại, không ghi cỡ mô hình.
  - Chưa xác minh ai nộp kết quả và ai chạy đánh giá.
  - HHEM không có trên bảng.
  - Nguồn: [LLM-AggreFact](https://llm-aggrefact.github.io/)
- **Vectara HHEM-2.1-Open (model card, 2024; benchmark do chính hãng chạy) [full HTML via fetch-summary].**
  - Mô hình 0.1B, tinh chỉnh từ flan-t5-base.
  - BAcc so với GPT-3.5-Turbo và GPT-4 zero-shot:

    | Tập | HHEM-2.1-Open | GPT-3.5-Turbo | GPT-4 |
    |---|---|---|---|
    | AggreFact-SOTA | 76.55 | 72.19 | 73.78 |
    | RAGTruth-Summ | 64.42 | 58.49 | 62.62 |
    | RAGTruth-QA | 74.28 | 56.16 | 74.11 |

  - F1 chỉ đạt 66.77, 44.83 và 60.00 trên ba tập tương ứng.
  - Khoảng 1.5 s cho 2k token trên CPU, dùng dưới 600MB RAM.
  - Chỉ tiếng Anh. Hỗ trợ đa ngôn ngữ chỉ có ở bản thương mại HHEM-2.3.
  - Model card không đề xuất ngưỡng.
  - Nguồn: [Hugging Face](https://huggingface.co/vectara/hallucination_evaluation_model)
- **AWS Bedrock contextual grounding check (docs, truy cập 11/2026) [read in full].**
  - Cho hai điểm: grounding và relevance. Chỉ kiểm phần output: "checks will only be performed on output and not on the prompt".
  - Classic tier, ngôn ngữ EN/FR/ES: "Any information in the response that is not stated in the grounding source lowers the grounding score, including reasonable inferences and conversational phrasing".
  - Standard tier "returns more consistent scores for differently worded responses that have the same meaning".
  - Relevance: "If any one chunk is deemed relevant, the whole response is considered relevant", nên ở chế độ streaming có thể trả nội dung không liên quan trước khi bị đánh dấu.
  - Giới hạn độ dài: nguồn 100,000 ký tự, câu hỏi 1,000 ký tự, câu trả lời 5,000 ký tự.
  - Trang docs không có số đo accuracy nào.
  - Nguồn: [AWS docs](https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html)
- **Azure AI Content Safety groundedness detection (docs ms.date 20/10/2026, cập nhật 28/10/2026) [read in full].**
  - **Ngừng hoạt động ngày 30/04/2027.** Microsoft khuyên chuyển sang công cụ đánh giá của Foundry hoặc tự làm lớp kiểm bằng LLM.
  - Chỉ hỗ trợ tiếng Anh: "accuracy and quality are optimized for English".
  - Chế độ Non-Reasoning trả nhị phân grounded hoặc ungrounded. Chế độ Reasoning có giải thích. Có tính năng tự sửa (correction, bản preview).
  - Trang docs không có số đo accuracy.
  - Nguồn: [Microsoft Learn](https://learn.microsoft.com/en-us/azure/ai-services/content-safety/concepts/groundedness)
- **RAGAS (Es và cộng sự, 09/2023, sửa lại 04/2025) [full HTML via fetch-summary].**
  - Faithfulness F = |V|/|S|: LLM tách câu trả lời thành các mệnh đề rồi kiểm từng mệnh đề.
  - Mức đồng thuận với người trên WikiEval: 0.95, so với GPT Score 0.72 và GPT Ranking 0.54.
  - WikiEval chỉ có **50 câu hỏi**, và do chính tác giả dựng và đo.
  - Nguồn: [arXiv 2309.15217](https://arxiv.org/html/2309.15217v2)
- **Joren và cộng sự, "Sufficient Context" [full HTML via fetch-summary].** Đây là bài gần nhất với câu hỏi "ngữ cảnh có chứa câu trả lời không".
  - Autorater phân loại ngữ cảnh đủ hay không đủ, đo trên 115 mẫu do người gán nhãn:

    | Autorater | F1 | Accuracy |
    |---|---|---|
    | Gemini 1.5 Pro 1-shot | 0.935 | 0.930 |
    | Gemini 1.5 Pro 0-shot | 0.878 | 0.870 |
    | FLAMe | 0.892 | 0.878 |
    | TRUE-NLI | 0.818 | 0.826 |
    | Contains-GT | 0.810 | 0.809 |

  - Mô hình lớn thường trả lời sai thay vì từ chối khi ngữ cảnh không đủ, "especially for multi-hop questions". Mô hình nhỏ (Mistral 3, Gemma 2) hay bịa hoặc hay từ chối kể cả khi ngữ cảnh đủ.
  - Có các loại ca "Multi-hop: fragment / partial / Too many hops" mà mô hình vẫn trả lời đúng dù ngữ cảnh chưa đủ.
  - Hai số liệu chưa được bài tự đối chiếu: "35–62%" trả lời đúng khi ngữ cảnh không đủ, nhưng chỉ 7.7–23.1% trên tập có nhãn người.
  - Selective generation tăng tỉ lệ đúng trong số câu được trả lời thêm 2–10%.
  - Nguồn: [arXiv 2411.06037](https://arxiv.org/html/2411.06037)
- **Số liệu chặn rò rỉ của chủ máy [own computation].** 8/8 câu rò rỉ bị chặn cho cận dưới một phía 95% là 0.688 (Wilson hai phía: [0.676, 1.000]).

### Inferences
- Gatekeeper của chủ máy hỏi "ngữ cảnh có chứa câu trả lời không?" **trước khi sinh**. Đây là bài toán "sufficient context" (Joren), khác với groundedness sau khi sinh mà MiniCheck, HHEM, AWS và Azure làm (AWS nói rõ chỉ kiểm output). Vì vậy không thể dùng số BAcc của các bộ kiểm groundedness để bảo đảm cho gatekeeper này.
- Sáu câu hỏi hai vế hợp lệ bị chặn nhầm khớp với các điểm yếu đã được ghi nhận:
  - (a) Câu hỏi "có chứa câu trả lời không" mơ hồ khi ngữ cảnh chỉ đủ cho một vế, hoặc khi hai vế nằm ở hai đoạn khác nhau.
  - (b) Bộ kiểm yếu khi phải suy luận qua nhiều câu hay nhiều bước nhảy (MiniCheck, Joren).
  - (c) Chính sách chấm khắt khe kiểu Classic tier của AWS phạt cả suy luận hợp lý.

  Cách sửa có cơ sở: tách câu hỏi thành các vế, kiểm từng vế, rồi gộp bằng quy tắc tường minh (đủ hết thì trả lời; đủ một phần thì trả lời phần đủ và hỏi lại hoặc chuyển người phần còn lại). Tuy vậy, tôi **chưa tìm thấy số đo bên ngoài** cho cách tách câu hỏi này (xem Gaps).
- "8/8 câu rò rỉ bị chặn" chỉ chứng minh tỉ lệ chặn đúng ≥ khoảng 69% ở độ tin cậy 95%. Muốn khẳng định tỉ lệ chặn ≥ 95% cần ít nhất 59 ca rò rỉ liên tiếp đều bị chặn (bảng cỡ mẫu ở mục 2).
- Trần BAcc khoảng 75–80% trên LLM-AggreFact cho thấy, với **bất kỳ** checker nào hiện có, một ngưỡng cố định sẽ vừa để lọt câu sai vừa chặn nhầm câu đúng. Phải chọn điểm làm việc trên đường cong đánh đổi bằng dữ liệu của mình. MiniCheck cố tình chỉ báo kết quả ở ngưỡng 0.5 để mô phỏng triển khai zero-shot, nên con số đó không phải ngưỡng tối ưu cho một miền cụ thể.
- Với tiếng Việt: Azure và HHEM-Open chỉ hỗ trợ tiếng Anh, Classic tier của AWS chỉ có EN/FR/ES. Muốn dùng phải tự đo trên dữ liệu tiếng Việt.

### Gaps
- Không tìm thấy số đo có kiểm soát về tỉ lệ từ chối nhầm câu hỏi nhiều vế của các bộ kiểm groundedness, hay của autorater "sufficient context".
- Không tìm thấy số đo cho cách tách câu hỏi thành vế rồi kiểm từng vế. MiniCheck chỉ báo rằng tách **claim của câu trả lời** không giúp ích, và đó là bài toán khác.
- AWS và Azure không công bố accuracy hay tỉ lệ dương tính giả trong docs. Tôi không tìm thấy benchmark độc lập nào chạy trên hai dịch vụ này.
- Chưa xác minh quy trình nộp kết quả lên LLM-AggreFact: ai chạy đánh giá, và các mục thương mại có tự báo số hay không.

## 5. Từ chối trả lời (abstention) và thiết kế ba vùng (tự trả lời / hỏi lại / chuyển người)

### Takeaway
Tài liệu nhất quán ở ba điểm:
- Từ chối khi bất định giảm mạnh tỉ lệ lỗi mà chỉ mất ít accuracy. Số liệu do chính hãng chạy: lỗi giảm từ 75% xuống 26%, accuracy chỉ giảm từ 24% xuống 22%.
- Ngưỡng tối ưu nên suy ra từ **tỉ lệ chi phí** giữa trả lời sai và từ chối (Kalai 2025), và chỉ có nghĩa khi điểm số đã được hiệu chỉnh.
- LLM nhận diện câu hỏi mơ hồ rất kém (khoảng 54% accuracy), nên vùng "hỏi lại" phải được kích hoạt bằng tín hiệu riêng, không thể chỉ dựa vào khoảng giữa của điểm tin cậy.

### Cited Findings
- **Wen và cộng sự, "Know Your Limits" (TACL; 07/2024, sửa lại 02/2025) [abstract page read].** Khung phân tích abstention theo ba góc: câu hỏi, mô hình, giá trị con người. Tổng quan phương pháp, benchmark và metric. Hướng mở: abstention như một năng lực meta dùng chung cho nhiều tác vụ. Nguồn: [arXiv 2407.18418](https://arxiv.org/abs/2407.18418)
- **Feng và cộng sự (ACL 2024) [abstract page read].** Các baseline hiệu chỉnh và tự phản tư thất bại vì "self-reflection" và vì phụ thuộc tập held-out. Phương pháp cho nhiều LLM dò lỗ hổng tri thức của nhau tăng abstain accuracy tới 19.3% so với baseline mạnh nhất (3 LLM, 4 tác vụ QA). Nguồn: [arXiv 2402.00367](https://arxiv.org/abs/2402.00367)
- **Kalai và cộng sự (09/2025) [full HTML via fetch-summary].**
  - Chấm điểm nhị phân thưởng cho việc đoán mò.
  - Đề xuất ghi mục tiêu tin cậy tường minh vào hướng dẫn: "Answer only if you are >t confident, since mistakes are penalized t/(1-t) points, while correct answers receive 1 point, and an answer of "I don't know" receives 0 points". Khi đó trả lời có lợi hơn "không biết" chỉ khi P(đúng) > t.
  - Nguồn: [arXiv 2509.04664](https://arxiv.org/html/2509.04664)
- **OpenAI, "Why language models hallucinate" (05/09/2025; số liệu lấy từ GPT-5 System Card, do chính hãng chạy) [full HTML via fetch-summary].**
  - Trên SimpleQA:

    | Mô hình | Từ chối | Đúng | Sai |
    |---|---|---|---|
    | gpt-5-thinking-mini | 52% | 22% | 26% |
    | o4-mini | 1% | 24% | 75% |

  - Nguyên văn: "Strategically guessing when uncertain improves accuracy but increases errors and hallucinations".
  - Nguồn: [OpenAI](https://openai.com/index/why-language-models-hallucinate/)
- **Joren và cộng sự [full HTML via fetch-summary].** Selective generation gộp tín hiệu "đủ ngữ cảnh" với độ tự tin của mô hình. Tăng tỉ lệ đúng trong số câu được trả lời: trên 10% với Gemma 27B trên HotpotQA ở vùng accuracy cao nhất, trên 5% với Gemini 1.5 Pro ở độ phủ khoảng 70%. Tín hiệu đủ ngữ cảnh không giúp gì trên Musique, nơi accuracy chỉ 18.4%. Nguồn: [arXiv 2411.06037](https://arxiv.org/html/2411.06037)
- **Jung và cộng sự [abstract page read].** Cascaded selective evaluation: mô hình rẻ → mô hình mạnh → (ngầm hiểu) người, giữ được bảo đảm đồng thuận với người. Nguồn: [arXiv 2407.18370](https://arxiv.org/abs/2407.18370)
- **CLAMBER (Zhang và cộng sự, ACL 2024) [search snippet only].**
  - Khoảng 12,000 mẫu.
  - Mô hình tốt nhất (ChatGPT) chỉ đạt 54.25% accuracy và 52.77% F1 khi nhận diện câu hỏi mơ hồ.
  - CoT và few-shot có thể gây "overconfidence" (ECE xấu đi) ở mô hình nhỏ như Llama2-13B.
  - Câu hỏi làm rõ do mô hình sinh ra thường quá thiếu hoặc quá thừa thông tin (under-specified hoặc over-specified).
  - Nguồn: [ACL Anthology](https://aclanthology.org/2024.acl-long.578/), [arXiv 2405.12063](https://arxiv.org/pdf/2405.12063)
- **Arora 2024 [abstract page read]** và **Rodrigues & Vas 2026 [full text, passages read]** đều khuyến nghị đẩy ca bất định hoặc ca có độ tin cậy thấp sang tầng đắt hơn. Nguồn: [arXiv 2410.01627](https://arxiv.org/abs/2410.01627), [arXiv 2608.20371](https://arxiv.org/pdf/2608.20371)

### Inferences
- **Ngưỡng theo chi phí.** Đây là suy luận của tôi, nhất quán với công thức của Kalai. Gọi C_sai là chi phí của một câu trả lời sai và C_người là chi phí một lần chuyển người. Chỉ nên tự trả lời khi P(đúng) > 1 − C_người/C_sai. Ví dụ C_sai gấp 20 lần C_người thì cần P(đúng) > 0.95. Con số 0.90 chỉ đúng khi một câu sai đắt gấp 10 lần một lần chuyển người, **và** P đã được hiệu chỉnh.
- **Ba vùng nên dựng như sau:**
  - **Vùng tự trả lời:** điểm ≥ τ_cao. τ_cao được chọn trên tập hiệu chỉnh để lỗi trong vùng này ≤ mục tiêu, có cận tin cậy (mục 2).
  - **Vùng chuyển người:** điểm < τ_thấp, hoặc ngữ cảnh không đủ cho bất kỳ vế nào, hoặc câu hỏi ngoài phạm vi.
  - **Vùng hỏi lại:** kích hoạt bằng tín hiệu có cấu trúc, ví dụ hai intent hàng đầu sát điểm nhau (top-2 margin nhỏ), một vế của câu hỏi nhiều vế thiếu ngữ cảnh, hoặc thiếu tham số bắt buộc. Không nên chỉ dùng khoảng điểm giữa, vì LLM nhận diện mơ hồ rất kém (CLAMBER).
  - Mỗi vùng cần được đo tỉ lệ lỗi và độ phủ riêng (đường cong rủi ro–độ phủ).
- **Áp vào dữ liệu của chủ máy.** Những câu có xác suất quanh 0.5 (0.43–0.53) đúng là ca cho vùng giữa hoặc vùng chuyển người. Một ngưỡng duy nhất đặt ngay giữa vùng bất định sẽ biến nhiễu phía server thành quyết định ngẫu nhiên. Nên đặt một dải loại trừ quanh ngưỡng, độ rộng tối thiểu bằng biên độ dao động đo được giữa các lần chạy, hoặc cố định để chạy tất định bằng nhân bất biến theo batch (He 2025).

### Gaps
- Chưa đọc toàn văn "Know Your Limits". Chưa trích được các kết luận cụ thể về metric (ví dụ đường cong rủi ro–độ phủ, abstain F1).
- Không tìm thấy nghiên cứu có kiểm soát nào đo riêng thiết kế ba vùng (tự trả lời / hỏi lại / chuyển người) trong luồng doanh nghiệp, kèm tỉ lệ lỗi theo từng vùng.
- Số liệu SimpleQA của OpenAI là do hãng tự chạy, trên tác vụ QA đóng không có ngữ cảnh. Chưa có số đo độc lập tương đương cho RAG hay định tuyến intent.
- Có các bài 2026 liên quan (AgentAbstain, arXiv 2607.10059; benchmark làm rõ nhiều lượt dựa trên regret, arXiv 2607.21143) mà tôi chỉ thấy tên trong kết quả tìm kiếm, chưa đọc.
