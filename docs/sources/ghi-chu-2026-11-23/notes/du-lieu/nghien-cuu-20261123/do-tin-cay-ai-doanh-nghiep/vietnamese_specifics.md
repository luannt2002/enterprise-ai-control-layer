# Đặc thù tiếng Việt khi dựng trợ lý AI doanh nghiệp đáng tin (tính đến 23/11/2026)

> Quy ước nhãn: **[read in full]** = đã lấy toàn văn trang/PDF (qua WebFetch, hoặc tự trích chữ PDF bằng `pdftotext` rồi đọc bảng trực tiếp); **[search snippet only]** = chỉ có đoạn trích của công cụ tìm kiếm, chưa mở nguồn.
> Mọi con số dưới đây là **số trích dẫn, tôi CHƯA tự đo lại**. Riêng hai bảng (Petrov 2023 Table 1, VMLU paper Table 4), tôi tự trích chữ từ PDF và đối chiếu từng ô; việc đó chỉ xác nhận nguồn ghi đúng như vậy, chưa tái lập phép đo.
> Đo tokenizer tại chỗ: **CHƯA ĐO**. Máy không cài `tiktoken`, `transformers`, `tokenizers`; cài thêm là phần mềm bên thứ ba, cần chủ máy duyệt trước.
> Ngoài phạm vi (theo brief): luật/quy định Việt Nam và benchmark truy hồi văn bản pháp luật.

## 1. Năng lực LLM tiếng Việt: VMLU, SEA-HELM, ViLLM-Eval, VLSP; khoảng cách model nhỏ (≤8B) và model lớn

### Takeaway
Với mô hình mở, khoảng cách nhỏ/lớn trong tiếng Việt phụ thuộc mạnh vào loại việc, đo trên cùng một bộ chấm. Đọc hiểu trích xuất có ngữ cảnh và tuân thủ chỉ dẫn chỉ cách nhau 2–5 điểm. Kiến thức/văn hoá, suy luận số học và hội thoại nhiều lượt cách nhau 10–45 điểm. Phần "fine-tuned" của bảng xếp hạng VMLU năm 2026 gồm toàn model riêng của các hãng Việt, điểm 85–90, do người nộp tự gửi kết quả nên không kiểm được. Không nên dùng phần này làm bằng chứng.

### Cited Findings

**VMLU paper (ACL 2025, Zalo AI + HCMUS + JAIST), có kiểm soát, cùng một khung chấm cho mọi model** [read in full: tự trích chữ PDF, đọc Table 4 trực tiếp]
- Bộ benchmark có 4 tập: Vi-MQA (10.880 câu trắc nghiệm, 58 môn), Vi-SQuAD (đọc hiểu, 3.310 câu), Vi-DROP (suy luận số học trên đoạn văn, 3.090 câu, 6 loại), Vi-Dialog (210 hội thoại nhiều lượt, khoảng 1.200 lượt) — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf)
- Table 4 (cột Vi-MQA 0-shot no-CoT / Vi-SQuAD / Vi-DROP no-CoT / Vi-DROP CoT / Vi-Dialog):
  - GPT-4o: 74.0 / 96.3 / 85.1 / 89.4 / 92.7
  - Qwen2.5-72B-Instruct: 72.4 / 96.8 / 81.0 / 89.9 / 88.2
  - Llama-3.3-70B-Instruct: 69.1 / 96.4 / 79.1 / 89.7 / 74.8
  - Qwen2.5-14B-Instruct: 66.4 / 96.1 / 75.1 / 87.7 / 73.1
  - Qwen2.5-7B-Instruct: 59.1 / 91.8 / 63.8 / 81.4 / 65.4
  - Llama-3.1-8B-Instruct: 54.1 / 92.0 / 64.3 / 75.6 / 60.0
  - Qwen2.5-3B-Instruct: 52.9 / 88.3 / 49.1 / 72.4 / 54.4
  - Qwen2.5-0.5B-Instruct: 39.1 / 62.5 / 32.1 / 31.5 / 28.0
  — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf)
- CoT làm Qwen2.5-3B trên Vi-DROP tăng từ 49.1 lên 72.4 (+23.3). Trên Vi-MQA, CoT có lợi chủ yếu cho model trên 14B; model rất nhỏ thì tụt (Qwen2.5-0.5B: 39.1 xuống 26.3 theo Table 4) — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf)
- Ngay model hàng đầu vẫn yếu ở các môn chuyên ngành (Kế toán, Kỹ thuật môi trường) và ở loại câu "count" của Vi-DROP (dưới 78%) — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf)
- Tác giả tự nêu giới hạn: VMLU không có tóm tắt và tuân thủ chỉ dẫn; chấm bằng LLM có thể mang thiên lệch — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf)

**Bảng xếp hạng VMLU (vmlu.ai, xem ngày 23/11/2026; mục mới nhất ghi 23/10/2026)** [read in full]
- Bảng from-scratch (zero-shot): QwQ-32B 76.13 (13/03/2025); Qwen2.5-72B-Instruct-AWQ 69.17; Llama-3-70B 66.44; GPT-4 65.53 (08/01/2024); GPT-4o-mini 62.87; gemma-2-9b-it 59.04; Qwen2.5-7B-Instruct 57.51; PhoGPT-7B5-Instruct 24.01 (08/01/2024) — [VMLU Leaderboard](https://vmlu.ai/leaderboard)
- Bảng fine-tuned, phần lớn là model riêng: VAI-LLM-v1.6+ 90.04 (06/08/2026); V-LLM v2.1 (VinSmart Future) 89.85; MISA-AI-2.0 87.93 (23/10/2026); Vi-Qwen3.6 (Zoom AI Lab) 85.36; Vi-Sovereign-Medium (gốc Qwen3-32B) 80.57; VNPTAI.IO-Medium-R1.2 79.61. Model mở của Việt Nam thì thấp hơn nhiều: Vistral-7B-Chat 50.07, SeaLLM-7B-v2.5 53.30, Vintern-3B-beta 54.81 — [VMLU Leaderboard](https://vmlu.ai/leaderboard)
- Trang tự cảnh báo rằng điểm có thể bị thao túng và đổi prompt nhỏ cũng làm điểm dịch chuyển. Ai cũng nộp được kết quả dự đoán; trang không ghi rõ kết quả nào do đội VMLU tự chạy — [VMLU Leaderboard](https://vmlu.ai/leaderboard)

**SEA-HELM / SEA-LION leaderboard (AI Singapore), trang Vietnamese, dữ liệu cập nhật 20/11/2026** [read in full]
- Cùng một khung chấm, mỗi điểm lấy trung bình 2.000 bootstrap. Cột: VI tổng / Cultural / Instruction Following / Knowledge / Multi-turn / NLG / NLR / NLU / Safety:
  - SEA-LION v5 (Qwen) 397B MoE: 78.87 / 85.85 / 95.63 / 86.79 / 87.15 / 55.79 / 78.05 / 71.04 / 70.67
  - Qwen 3.5 397B MoE: 78.43 / 83.27 / 96.13 / 86.20 / …
  - Gemma 4 31B: 77.48 / 78.52 / 96.21 / 84.09 / 87.14 / 56.21 / 77.20 / 68.11 / 72.36
  - SEA-LION v5 (Qwen) 27B: 76.24 / 71.41 / 95.53 / 82.95 / 82.58 / …
  - SEA-LION v5 (Nemotron) 4B: 69.46 / 45.10 / 93.24 / 72.49 / 82.49 / 55.37 / 74.25 / 70.17 / 62.57
  - SEA-LION v5 (Qwen) 9B: 68.13 / 40.52 / 92.72 / 75.75 / 79.11 / 54.23 / 72.29 / 68.41 / 61.96
  - GPT OSS 120B: 65.95 / 35.24 / 88.25 / 74.77 / …
  - Gemma 4 E2B (2B): 55.45 / 0.31 / 86.79 / 55.41 / …
  — [SEA-LION Leaderboard, Vietnamese detail](https://leaderboard.sea-lion.ai/detailed/VI)
- Trang có ghi chú cập nhật là đã thêm GPT 6 và Gemini 4, nhưng bảng VI tôi lấy được không có dòng nào cho GPT, Gemini hay Claude — [SEA-LION Leaderboard](https://leaderboard.sea-lion.ai/)
- Bài báo SEA-HELM (Findings ACL 2025): bản 2025 phủ 5 ngôn ngữ (có VI), 5 trụ cột (NLP classics, LLM-specifics, SEA linguistics, SEA culture, safety), chạy một lần ở temperature 0 nên không có thanh sai số. Điểm VI đọc được (thứ tự cột không chắc vì bảng bị vỡ khi trích): gemma2-9b SEA-LION v3 ≈64.2, llama3.1-8b SEA-LION v3 ≈59.9, Qwen2.5-7B-Instruct ≈56.6 — [Susanto et al., SEA-HELM](https://arxiv.org/abs/2502.14301) [search snippet only]

**ViLLM-Eval / "Crossing Linguistic Horizons" (NAACL Findings 2024, Stanford)** [read in full: phần văn bản; số liệu robustness nằm trong hình, chưa đọc]
- Khung đánh giá 10 tác vụ, 31 metric, 14 LLM tiếng Việt. GPT-4 dẫn đầu mọi tác vụ; URA-LLaMa 70B tốt nhất trong nhóm mở. Ví dụ zero-shot: XQuAD F1 của URA-LLaMa 70B là 0.30, của bản 13B và 7B đều 0.14 — [Truong et al., arXiv 2403.02715v2](https://arxiv.org/html/2403.02715v2)
- Kết luận của tác giả: model lớn có năng lực mới nhưng thiên lệch nhiều hơn, kém hiệu chuẩn hơn và nhạy với prompt hơn. Few-shot không cải thiện độ tin cậy một cách đồng đều — [Truong et al.](https://arxiv.org/html/2403.02715v2)

**VLSP 2025 shared tasks (theo từng kỹ năng, không có leaderboard LLM tổng)** [search snippet only]
- TemporalQA: đội nhất F1 81.89, EM 47.52; RAG và fine-tune vượt prompting thuần — [VLSP 2025 TemporalQA](https://aclanthology.org/2025.vlsp-1.35.pdf)
- Numerical Reasoning QA (ViNumQA, tài chính): track ràng buộc PA 76.6%; agent chỉ suy luận đạt EA 84.0% — [VLSP 2025 NumQA](https://aclanthology.org/2025.vlsp-1.25.pdf)
- VLSP-LLM 2023 là bản tiếng Việt của Open LLM Leaderboard (ARC, HellaSwag, MMLU, TruthfulQA dịch sang tiếng Việt) — [VinaLLaMA, arXiv 2312.11011](https://arxiv.org/pdf/2312.11011)

**Model Việt và model card (số tự báo cáo)**
- Arcee-VyLinh: 3B, gốc Qwen2.5-3B, 32K context, Apache-2.0. Hãng tự báo cáo win rate trên m-ArenaHard tiếng Việt, giám khảo là Claude 3.5 Sonnet; tôi chưa lấy được số cụ thể. Đây là **lời hãng tự khai** — [Arcee blog](https://www.arcee.ai/blog/introducing-arcee-vylinh-a-powerful-3b-parameter-vietnamese-language-model) [search snippet only]

### Inferences
- Phân việc rút ra từ VMLU Table 4 và SEA-HELM VI:
  - Việc model 7–9B đảm được: đọc hiểu trích xuất có ngữ cảnh (Vi-SQuAD 91.8 so với 96.8), tuân thủ chỉ dẫn (92.7 so với 95.6), NLU/NLG (chênh 1–3 điểm).
  - Việc nên giao model lớn: hội thoại nhiều lượt (65.4 so với 88.2), suy luận số học không CoT (63.8 so với 81.0), kiến thức và văn hoá Việt (Cultural 40.5 so với 85.9; Knowledge 75.8 so với 86.8), an toàn (62.0 so với 70.7).
- CoT bù được phần lớn khoảng cách suy luận số cho model 3–7B (Vi-DROP 7B: 81.4 có CoT so với 89.9 của 72B). Đổi lại, số token sinh ra tăng, tức trễ và chi phí tăng.
- AI Singapore vừa chạy SEA-HELM vừa làm SEA-LION, và các biến thể SEA-LION đứng đầu bảng VI. Phép đo có kiểm soát (cùng khung chấm) nhưng người chấm có lợi ích.
- Bảng fine-tuned của VMLU (85–90 điểm, model riêng, không rõ gốc) không đủ làm căn cứ chọn nhà cung cấp. Cần tự đo trên bộ câu hỏi nội bộ.
- Các model Việt thời 2023–24 (PhoGPT, Vistral, vinallama, URA-LLaMa) đã bị Qwen2.5/Qwen3 bản gốc vượt trên VMLU. Lựa chọn on-prem thực tế hiện nay là họ Qwen3.x/Gemma 4 hoặc biến thể SEA-LION v5.

### Gaps
- Bảng SEA-HELM VI không có GPT/Gemini/Claude, nên chưa có so sánh frontier API với model mở trên cùng khung tiếng Việt cho năm 2026. VMLU paper chỉ có GPT-4o.
- Chưa tìm được kết quả độc lập cho Qwen3-8B, Gemma 3 4B/12B, Llama 3.1 8B trên bộ tiếng Việt năm 2026.
- VMLU không đo faithfulness hay tóm tắt. Chưa tìm thấy nghiên cứu nào đo **tỉ lệ bịa (hallucination rate) khi sinh câu trả lời** của model nhỏ so với model lớn trong tiếng Việt.
- Chưa lấy được số win rate của Arcee-VyLinh và model card của Vistral, PhoGPT, SeaLLMs-v3.

## 2. Chi phí token: số token tiếng Việt so với tiếng Anh theo tokenizer; hệ số chi phí và trễ

### Takeaway
Tokenizer đời mới (o200k của GPT-4o/4.1, Qwen2.5/Qwen3) chỉ tốn khoảng 1.26–1.34 lần số token so với tiếng Anh cho cùng nội dung. cl100k (GPT-3.5/GPT-4) tốn khoảng 2.1–2.5 lần, còn tokenizer kiểu GPT-2/RoBERTa tốn khoảng 4–4.5 lần. Con số "đắt gấp 4.5 lần" hay được nhắc là số của tokenizer GPT-2, không áp cho model hiện nay. Chưa có số đo công khai đáng tin cho Llama 3 và Gemma trên tiếng Việt.

### Cited Findings
- Petrov et al. (NeurIPS 2023), đo trên FLORES-200 (2.000 câu dịch song song bởi người), premium tiếng Việt so với tiếng Anh: GPT-2/RoBERTa (và r50k/p50k) **4.54×**; ChatGPT/GPT-4 (cl100k_base) **2.45×**; FlanT5 không tính vì quá 10% ký tự thành UNK — [Petrov et al., arXiv 2305.15425](https://arxiv.org/pdf/2305.15425) [read in full: tự trích chữ PDF, Table 1]
- Cùng bài: tokenizer đơn ngữ PhoBERT có premium 1.00 với tiếng Việt (Table 2: tiếng Việt qua PhoBERT dài ngang tiếng Anh). Tác giả kết luận tokenizer nhắm tiếng Pháp, Đức, Việt lại gần cân bằng nhất với tiếng Anh, chứ không với ngôn ngữ cùng họ — [Petrov et al.](https://arxiv.org/pdf/2305.15425) [read in full]
- Bài Viblo của Minh Le Duc (8/9, năm không hiển thị, có dấu hiệu là 2026): tỉ lệ token tiếng Việt/tiếng Anh trên **một** cặp đoạn văn tự viết song song: gpt2 4.03×, roberta 3.98×, phobert 0.87× (cận dưới vì đầu vào chưa tách từ), gpt2-vietnamese 1.05×, xlm-roberta 1.14×, mmBERT 1.24×, qwen2.5-7b 1.26×, qwen3-8b 1.26×, **o200k_base 1.34×**, deepseek-v3.2 1.88×, **cl100k_base 2.14×**. Llama 3 8B và Gemma 2 9B không đo được vì repo bị khoá (gated) — [Viblo](https://viblo.asia/p/chi-phi-token-tieng-viet-thuc-te-khong-phai-dat-gap-45-lan-y0VGwyn7VPA) [read in full]
- Bài Viblo cho rằng con số "4.54×" lan truyền bắt nguồn từ phép đo GPT-2/RoBERTa. Con số này trùng đúng với Table 1 của Petrov (4.54× cho GPT-2/RoBERTa) — [Viblo](https://viblo.asia/p/chi-phi-token-tieng-viet-thuc-te-khong-phai-dat-gap-45-lan-y0VGwyn7VPA); [Petrov et al.](https://arxiv.org/pdf/2305.15425)
- Hai nguồn lệch nhau ở cl100k: 2.45× (FLORES-200, 2.000 câu) so với 2.14× (một đoạn văn). Nguồn FLORES có mẫu lớn hơn nên đáng tin hơn — [Petrov et al.](https://arxiv.org/pdf/2305.15425); [Viblo](https://viblo.asia/p/chi-phi-token-tieng-viet-thuc-te-khong-phai-dat-gap-45-lan-y0VGwyn7VPA)
- Bối cảnh: các bài đo fertility năm 2026 (African Language Tax, Indic study) dùng o200k, Llama 3.1, Gemma 4, Qwen3 trên FLORES-200 nhưng các bảng tôi thấy không có dòng tiếng Việt. Tiếng Anh ở đó khoảng 1.22–1.25 token/từ — [African Language Tax, arXiv 2606.24460](https://arxiv.org/pdf/2606.24460) [search snippet only]

### Inferences
- Giá API tính theo token, nên hệ số chi phí bằng premium: khoảng 1.3× với o200k/Qwen, khoảng 2.1–2.5× với model còn dùng cl100k. Đổi từ cl100k sang o200k cắt khoảng 37–45% token tiếng Việt (1.34/2.14 và 1.34/2.45).
- Trễ sinh (decode) tỉ lệ với số token đầu ra, nên câu trả lời tiếng Việt chậm hơn câu tương đương tiếng Anh khoảng 1.3× trên tokenizer đời mới. Cửa sổ context hiệu dụng cũng hẹp lại theo cùng hệ số.
- Tiếng Việt viết cách theo âm tiết, nên chỉ số "token/từ" (tách theo khoảng trắng) không so được với ngôn ngữ khác. Nên dùng premium trên dữ liệu song song, hoặc token/ký tự.
- Muốn có ngân sách chi phí và trễ chắc chắn cho Llama/Gemma: tự đo trên FLORES-200 `vie_Latn` và trên chính log hội thoại nội bộ. Cần chủ máy cho cài tokenizer, và với Llama, Gemma cần đồng ý giấy phép gated.

### Gaps
- Chưa có số đo công bố cho tokenizer Llama 3.x và Gemma 2/3/4 trên tiếng Việt (bài Viblo không truy cập được repo gated).
- Phụ lục Petrov có cột ghi "Qwen" (tokenizer Qwen-VL 2023), dòng Vietnamese đọc ra 1.41. Tiêu đề cột bị xoay khi trích chữ nên **chưa xác nhận được cột nào ứng với số nào**; không dùng làm kết luận.
- Chưa tìm được số đo trễ thật (ms/token) cho tiếng Việt so với tiếng Anh trên cùng model và phần cứng.

## 3. Việc cho model nhỏ: phân loại ý định và NER bằng PhoBERT / ViSoBERT / XLM-R fine-tune, so với LLM zero-shot

### Takeaway
Trên mọi bộ dữ liệu tiếng Việt tôi tìm được, encoder nhỏ fine-tune (PhoBERT, ViSoBERT, cỡ khoảng 100–370M tham số) thắng LLM zero-shot hoặc few-shot (kể cả GPT-4o, GPT-4.1) ở phân loại, thường cách 5–25 điểm F1/accuracy. Với ý định có nhãn cố định, bộ PhoATIS khoảng 4.5 nghìn câu huấn luyện cho intent accuracy khoảng 97.6%. Chưa nghiên cứu nào báo trễ, cũng chưa có đường cong "cần bao nhiêu nhãn".

### Cited Findings
- **JointIDSF trên PhoATIS** (VinAI, Interspeech 2021): 28 intent, 82 slot; chia 4.478 câu train / 500 dev / 893 test. Bản mức từ (tách từ bằng RDRSegmenter): intent accuracy 97.62, slot F1 94.98, sentence accuracy 86.25 — [Dao et al., arXiv 2104.02021](https://arxiv.org/pdf/2104.02021); [NLP-progress Vietnamese](http://nlpprogress.com/vietnamese/vietnamese.html) [search snippet only]
- Một bảng ở PACLIC 2022 có hai dòng JointIDSF: 97.56/94.95/86.17 và 97.62/94.98/86.25. Có thể đó là mức âm tiết và mức từ, nhưng nhãn dòng chưa xác nhận — [PACLIC 2022](https://aclanthology.org/2022.paclic-1.85.pdf) [search snippet only]
- **ViSoBERT** (EMNLP 2023), 98M tham số, đơn ngữ, huấn luyện trên văn bản mạng xã hội. Macro-F1: cảm xúc UIT-VSMEC 65.88; hate speech UIT-HSD 68.77; spam review 79.06; hate-span ViHOS 86.8. Vượt PhoBERT ở cảm xúc; ở sentiment, mức hơn XLM-R nhỏ — [Nguyen et al., arXiv 2310.11166](https://arxiv.org/pdf/2310.11166); [HF 5CD-AI](https://huggingface.co/5CD-AI/visobert-14gb-corpus) [search snippet only]
- **PACLIC 2024 (Thin, Hao, Nguyen), "Prompt Engineering with LLMs for Vietnamese"**: GPT-4o/GPT-4 ở 0, 1 và 3 shot, temperature 0. Ba điểm tóm tắt của PhoBERT fine-tune là 82.82 / 79.90 / 86.46; zero-shot tốt nhất 71.90 / 73.71 / 73.75; few-shot tốt nhất 75.66 / 74.99 / 75.07 — [Thin et al., PACLIC 2024](https://aclanthology.org/2024.paclic-1.17.pdf) [search snippet only]
- **Ha et al. (UIT, arXiv 2610.31422, 22/10/2026)**, 13 thiết lập phân loại trên 12 bộ (UIT-VSFC, UIT-VSMEC, ViHSD, UIT-ViCTSD, UIT-ViOCD, NEU-ESC, PhoATIS, ViMQ, ViNLI, ViANLI, ViMedNLI, vnNLI). Baseline BERT fine-tune (chú thích gọi là PhoBERT) so với model quyết định zero-shot tốt nhất (JEV): UIT-VSFC sentiment 82.83 so với 73.44; ViHSD 64.76 so với 59.34; UIT-VSMEC 59.06 so với 49.99; NEU-ESC 62.73 so với 37.31; ViMQ (intent y tế) 89.50 so với 80.20. Riêng ViNLI, JEV nhỉnh hơn (81.00 so với 80.69). GPT-4.1 zero-shot hơn JEV 7.66 điểm trên UIT-VSMEC. Số của các LLM lấy lại từ Thin et al. (2024), không chạy lại. Bài **không báo trễ** — [Ha et al., arXiv 2610.31422](https://arxiv.org/html/2610.31422) [read in full]
- NEU-ESC: PhoBERT-base-v2 fine-tune đạt 83.66% accuracy sentiment, cao nhất; GPT-4o zero-shot khoảng 72.8 — [NEU-ESC, arXiv 2506.23524](https://arxiv.org/pdf/2506.23524v1) [search snippet only]
- ViNumFCR (INLG 2025, kiểm chứng sự kiện có suy luận số): zero-shot tốt nhất (Qwen2.5-7B-Instruct) khoảng 45% accuracy; PhoBERT-large fine-tune khoảng 88.7; Gemma-2 fine-tune khoảng 90.7 — [ViNumFCR](https://aclanthology.org/2025.inlg-main.9.pdf) [search snippet only]
- LLM làm giám khảo bằng tiếng Việt: trên 1.405 câu Vi-DROP, GPT-4o khớp người 97.2%, Qwen2.5-72B khớp người 96.9%, hai model khớp nhau 97.3%. Trên Vi-Dialog, Pearson r giữa GPT-4o và Qwen2.5-72B là 0.9736. Tác giả kết luận model mở dùng được làm giám khảo rẻ cho việc so câu ngắn — [Bui et al., ACL 2025](https://aclanthology.org/2025.acl-long.563.pdf) [read in full]

### Inferences
- Với intent, phân loại, cảm xúc, hate hay spam có tập nhãn cố định: encoder tiếng Việt fine-tune là nhánh nền mạnh nhất và rẻ nhất. LLM zero-shot (kể cả frontier) nên làm phương án dự phòng cho nhãn mới hoặc nhãn ít dữ liệu, không làm lớp chính.
- Ước lượng cho UIT-VSMEC: GPT-4.1 zero-shot ≈ 49.99 + 7.66 = 57.65, vẫn dưới PhoBERT fine-tune 59.06. Đây là phép cộng từ hai số trong cùng bài, không phải số bài báo công bố.
- Tầm 4–5 nghìn câu có nhãn (cỡ PhoATIS) đủ đưa intent accuracy lên khoảng 97% trên miền hẹp (đặt vé máy bay). Không suy rộng được sang miền doanh nghiệp nhiều ý định chồng lấn.

### Gaps
- Không tìm thấy nghiên cứu tiếng Việt nào báo **trễ** (ms/câu) của encoder so với LLM, hay **đường cong học** (bao nhiêu nhãn thì encoder vượt LLM few-shot).
- Chưa lấy được số NER (VLSP 2016/2018, PhoNER_COVID19) với PhoBERT, hay so sánh LLM zero-shot trên NER tiếng Việt.
- Số liệu PACLIC 2024 chỉ có ở mức đoạn trích; chưa biết ba cột ứng với ba bộ dữ liệu nào.

## 4. Bẫy xử lý văn bản tiếng Việt: tách từ, thiếu dấu, teencode, viết tắt

### Takeaway
Mất dấu là nhiễu gây hại lớn nhất đã được đo: macro-F1 tụt 9.5–15.5 điểm với các model phân loại zero-shot. Teencode chỉ làm tụt 0.5–1.1 điểm, typo 2.9–4.5 điểm. Phương ngữ làm LLM tụt trung bình 2.82%. Tách từ (VnCoreNLP, underthesea) đạt khoảng 97.5–98 F1 trên VLSP 2013, nhưng tụt mạnh khi đổi miền. Chưa có benchmark nào chuyên đo LLM trên tiếng Việt không dấu.

### Cited Findings
- **Nhiễu đầu vào** (Ha et al., 22/10/2026), mức thay đổi macro-F1 trung bình trên 12 thiết lập. Bỏ dấu (cả đ→d): JEV −9.51, LAYA −13.77, GLiNER −14.75, Quyet −15.47. Teencode: −0.47 đến −1.10. Typo: −2.87 đến −4.54. JEV tụt từ 69.44 xuống 59.93 khi bỏ dấu. Đối tượng đo là model quyết định zero-shot, không phải LLM tổng quát — [Ha et al., arXiv 2610.31422](https://arxiv.org/html/2610.31422) [read in full]
- ViLLM-Eval cài typo vào 10% số từ, gồm cả bỏ dấu, nhân đôi ký tự, xoá ký tự, đảo ký tự, cộng thêm nhiễu khoảng trắng, chữ hoa và số viết bằng chữ. Kết quả: typo làm tụt mọi model trừ họ GPT; model lớn nhạy typo hơn "một chút". Số cụ thể chỉ có trong hình — [Truong et al., arXiv 2403.02715v2](https://arxiv.org/html/2403.02715v2) [read in full: phần văn bản]
- VialectBench (arXiv 2608.10414, 2026): đầu vào phương ngữ làm 10 model instruction-tuned tụt trung bình 2.82%; không model nào bất biến với phương ngữ — [VialectBench](https://arxiv.org/pdf/2608.10414) [search snippet only]
- **Tách từ, VLSP 2013**: VnCoreNLP (RDRSegmenter) tự báo F1 97.90, tốc độ 62K từ/giây trên Core i7 2.2GHz (2018) — [Vu et al., VnCoreNLP](https://datquocnguyen.github.io/resources/VnCoreNLP_NAACL2018.pdf). FreeTxt-Vi (3/2026): VnCoreNLP 97.8 F1 / 5.000 câu/giây; VnCoreNLP+BPE 98.1; underthesea 97.5 / 2.800 câu/giây; NlpHUST 98.3 — [FreeTxt-Vi, arXiv 2603.05690](https://arxiv.org/html/2603.05690) [search snippet only]
- Đổi miền (UD_Vietnamese-VTB, blog độc lập, khoảng 2021, tác giả tự dặn coi kết quả dè dặt): độ chính xác tách từ của pyvi 0.579, underthesea 0.800, VnCoreNLP 0.784; pyvi nhanh gấp khoảng 2 lần — [huybik benchmark](https://huybik.github.io/Word-Tokenizer-Benchmark/) [search snippet only]
- Mất dấu gây nhập nhằng thật: "ma" không dấu có thể là "ma", "mợ", "mà"…; nhiều model tiếng Việt không tổng quát được sang văn bản không dấu — [PLOS One, phát hiện ngôn ngữ tiếng Việt](https://pmc.ncbi.nlm.nih.gov/articles/PMC12904414/) [search snippet only]
- Khôi phục dấu bằng model chuyên dụng: Transformer + 4-gram đạt 99.00% đúng từ nhưng chỉ 82.5% câu đúng trọn vẹn, đo trên tin tức — [hoang-stack](https://github.com/hoang-stack/vietnamese-diacritic-restoration). Bigram Viterbi: tin tức 98.5%, hợp đồng 95.1%, hội thoại 89.9% — [vndiacritics](https://github.com/dmoreq/vndiacritics) [search snippet only; số repo tự báo]
- Kinh nghiệm thực hành (một repo, chưa bình duyệt): thêm bước so khớp ví dụ route ở dạng đã bỏ dấu làm độ chính xác router tăng từ 74.1% lên 86.2%, số câu lạc đề bắt được tăng từ 0 lên 19/40. Một bước LLM khôi phục dấu kích hoạt trên 77/81 câu không dấu — [GitHub PR #57](https://github.com/lcduc/automatic-octo-computing-machines/pull/57) [search snippet only]

### Inferences
- Trợ lý doanh nghiệp tiếng Việt cần lớp chuẩn hoá đầu vào có đo được: phát hiện câu không dấu, khôi phục dấu bằng model chuyên dụng hoặc LLM, đồng thời so khớp và truy hồi ở cả dạng bỏ dấu. Câu đúng trọn vẹn chỉ khoảng 82%, nên bản đã khôi phục dấu không được thay bản gốc mà phải đi kèm bản gốc.
- Teencode ít nguy hiểm hơn mất dấu theo số đo hiện có. Thứ tự ưu tiên xử lý: mất dấu, rồi typo, rồi teencode.
- Bộ test hồi quy nên có biến thể không dấu, typo và phương ngữ của từng câu chuẩn. Chi phí dựng thấp, vì phép biến đổi tự động được.

### Gaps
- Chưa có benchmark công khai đo **LLM tổng quát** (GPT-4o, Qwen3, Gemma) trên câu hỏi tiếng Việt không dấu với số trước/sau. ViHallu có prompt "noisy" (bỏ dấu) nhưng không tách điểm theo loại prompt.
- Chưa tìm được dữ liệu đo về viết tắt doanh nghiệp/hành chính, hay định dạng đánh số văn bản (không đào sâu vì gần mảng pháp luật, ngoài phạm vi).
- Chưa có phép đo tách từ mới (2025–26) của cả ba công cụ trên cùng dữ liệu và phần cứng.

## 5. Đánh giá faithfulness/hallucination tiếng Việt; benchmark RAG/QA ngoài mảng pháp luật

### Takeaway
UIT-ViHallu (DSC 2025) là bộ phát hiện hallucination tiếng Việt quy mô lớn đầu tiên: 10.000 mẫu, CC-BY-SA 4.0. Hệ thống tốt nhất là LLM 4–7B fine-tune, đạt khoảng 84.8 macro-F1; baseline PhoBERT chỉ 32.8. Phần RAG ngoài pháp luật mới có benchmark truy hồi (VN-MTEB, EACL 2026 IR) và QA có nhiễu (ViSQA). Chưa thấy benchmark RAG đầu cuối tiếng Việt đo faithfulness của câu trả lời.

### Cited Findings
- **UIT-ViHallu / DSC2025** (arXiv 2601.04711, 1/2026): 10.000 bộ (ngữ cảnh, prompt, câu trả lời) lấy từ UIT-ViQuAD 2.0; câu trả lời do GPT-4o sinh. Nhãn gồm: không bịa 3.269, bịa nội tại (mâu thuẫn ngữ cảnh) 3.464, bịa ngoại lai 3.267. Ba loại prompt: factual, noisy (như bỏ dấu), adversarial (tiền đề sai). 12 người gán nhãn, soát chéo 10–15%, có trọng tài cấp cao; **không báo độ đồng thuận giữa người gán**. 111 đội tham gia — [Nguyen et al., arXiv 2601.04711](https://arxiv.org/html/2601.04711) [read in full]
- Kết quả: nhất là HCMUS-ThangQuang, 84.80 macro-F1 (private test), dùng một Qwen3-4B với prompt có cấu trúc; baseline PhoBERT 32.83. Bảy đội đầu đều trên 0.84, đa số dùng LLM 4–7B + LoRA + ensemble. Hệ duy nhất dùng encoder (DeBERTa/RoBERTa-MNLI + XGBoost) xếp 6, đạt 84.19. Tác giả nhận định bịa nội tại khó nhất nhưng không công bố điểm theo từng nhãn — [Nguyen et al.](https://arxiv.org/html/2601.04711) [read in full]
- Fine-tune 8 model Qwen (0.5B–8B) trên UIT-ViHallu đạt 84.55% accuracy (0.8454 macro-F1) trên 2.000 mẫu test; chương sách cũng phân tích độ bền phản thực tế (counterfactual robustness) — [Springer chapter](https://link.springer.com/chapter/10.1007/978-3-032-37933-7_22) [search snippet only]
- **VN-MTEB** (arXiv 2507.21500, 29/7/2025): 41 bộ, 6 tác vụ (retrieval, classification, pair-classification, clustering, reranking, STS), 18 model embedding. Dữ liệu dịch tự động từ MTEB bằng LLM, lọc bằng embedding, **không thấy nói có người kiểm**. Phát hiện: model lớn dùng RoPE tốt hơn model dùng absolute position embedding — [Pham et al., VN-MTEB](https://arxiv.org/abs/2507.21500) [read in full: trang abstract]
- **"Which Works Best for Vietnamese?"** (Findings EACL 2026): benchmark IR tiếng Việt đa miền đầu tiên, 6 miền (giáo dục, pháp luật, y tế, chăm sóc khách hàng, review, kiến thức mở với UIT-ViQuAD), 10 bộ dữ liệu, so lexical / neural-sparse / late-interaction / dense / hybrid trong khung RAG. Tác giả tự nhận chưa phủ multi-hop và long-context — [EACL 2026 Findings](https://aclanthology.org/2026.findings-eacl.110.pdf) [search snippet only: PDF vượt giới hạn 10MB nên không tải được]
- **ViSQA** (PLOS ONE, 12/1/2026): QA tiếng nói dựng từ UIT-ViQuAD, 10.441 cặp train, 1.507 cặp test sạch, thêm tập test nhiễu để đo ảnh hưởng của lỗi ASR — [ViSQA](https://journals.plos.org/plosone/article?id=10.1371%2Fjournal.pone.0340771) [search snippet only]
- ViHERMES (arXiv 2602.07361): QA multi-hop dựa đồ thị cho quy định y tế (gần mảng quy định, chỉ ghi nhận) — [ViHERMES](https://arxiv.org/pdf/2602.07361) [search snippet only]

### Inferences
- Phát hiện hallucination tiếng Việt (câu trả lời có đúng với ngữ cảnh không) là việc **model nhỏ fine-tune làm tốt**: model 4B fine-tune ngang các hệ lớn hơn. Encoder NLI cũng chỉ kém 0.6 điểm. Đây là ứng viên tốt cho lớp "kiểm faithfulness" chạy on-prem, rẻ.
- Trần khoảng 85 macro-F1 nghĩa là cứ khoảng 1/7 phán đoán sai. Không dùng làm cổng duy nhất; nên ghép với trích dẫn bắt buộc hoặc kiểm chứng nguồn.
- VN-MTEB là dữ liệu dịch máy chưa có người kiểm, nên chỉ dùng chọn sơ bộ embedding. Cần đo lại trên kho văn bản nội bộ tiếng Việt thật.

### Gaps
- Không tìm thấy benchmark RAG đầu cuối tiếng Việt (truy hồi + sinh + chấm faithfulness) ngoài mảng pháp luật, cũng không có số tỉ lệ bịa khi sinh theo cỡ model.
- Chưa lấy được bảng kết quả EACL 2026 IR (BM25 có/không tách từ, dense, hybrid), nên câu "tách từ có giúp BM25 tiếng Việt không" vẫn chưa có số.
- UIT-ViHallu không báo độ đồng thuận giữa người gán nhãn, cũng không tách điểm theo loại prompt (noisy/adversarial). Chưa biết detector tụt bao nhiêu trên câu không dấu.
