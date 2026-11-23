# Đánh giá RAG tin cậy được, cạm bẫy khi đánh giá, và bài học từ production

> Mức kiểm của từng nguồn (đọc trước khi dùng số): **[toàn văn]** = trang gốc đã mở bằng WebFetch trong phiên này (23/11/2026). **[trích]** = chỉ thấy qua đoạn tóm tắt của công cụ tìm kiếm, chưa mở trang gốc. Số của nguồn [trích] nên trích kèm chữ "theo …", và người viết báo cáo cần biết chúng chưa được đối chiếu với trang gốc. **[tự tính]** = số tôi tính bằng lệnh `awk` trong phiên, công thức xấp xỉ chuẩn, không phải số từ nguồn. Nhãn loại bằng chứng: **CÓ KIỂM SOÁT** (paper có thiết kế thí nghiệm), **VENDOR** (bên bán công cụ tự công bố), **Ý KIẾN** (bài của người hành nghề, không thí nghiệm).

## Q0. Bộ chỉ số: retrieval-only, end-to-end, và độ hạt của nhãn liên quan

### Takeaway
Chỉ số retrieval (recall@k, MRR, nDCG, hit rate) rẻ, tất định và nên chạy trước. Chúng chỉ so được giữa các cấu hình khi nhãn liên quan không phụ thuộc cách chunk: nhãn theo span hoặc token như nghiên cứu của Chroma, hoặc theo tài liệu hay trang. Các chỉ số end-to-end (RAGAS, TruLens, DeepEval, ARES) đều dùng LLM chấm. Cùng một tên gọi ("context precision") lại được định nghĩa khác nhau tuỳ công cụ, nên số của công cụ này không so được với số của công cụ kia.

### Cited Findings
- **Chroma, "Evaluating Chunking Strategies for Retrieval" (Smith & Troynikov, 07/2024, VENDOR nhưng có công bố dataset và mã):** đo recall, precision và IoU (Jaccard) ở **mức token**, không ở mức tài liệu. Ở text-embedding-3-large với k=5: RecursiveCharacterTextSplitter 200 token, không overlap, đạt recall 88,1% và precision 7,0%. Bản 800 token, overlap 400 (mặc định của OpenAI file search), đạt recall 85,4% và precision 1,5%. Giảm overlap làm IoU tăng, vì IoU phạt token trùng lặp. Chênh lệch recall giữa các chiến lược lên tới khoảng 9%. [trích] — [Chroma Research](https://research.trychroma.com/evaluating-chunking)
- Recall cao ở retrieval chưa chắc cho câu trả lời tốt: semantic chunking đạt recall 91,9% trong đánh giá của Chroma, nhưng chỉ đạt 54% độ chính xác end-to-end trong phép thử của FloTorch, kém recursive splitting 15 điểm. Đây là bài tổng hợp thứ cấp; tôi chưa mở số gốc của FloTorch. [trích] — [Firecrawl blog, 2026](https://www.firecrawl.dev/blog/best-chunking-strategies-rag)
- Ví dụ một bảng chỉ số retrieval chuẩn trong production (LinkedIn, SIGIR 2024): MRR từ 0,522 lên 0,927; Recall@1 từ 0,400 lên 0,860; Recall@3 từ 0,640 lên 1,000; NDCG@3 từ 0,520 lên 0,946. [trích] — [arXiv 2404.17723](https://arxiv.org/abs/2404.17723)
- Jason Liu (Ý KIẾN, 05/2025): tầng đầu là các chỉ số retriever nhanh (precision, recall, MAP@K, MRR@K), "không cần LLM đánh giá" và cho vòng phản hồi nhanh. [trích] — [There Are Only 6 RAG Evals](https://jxnl.co/writing/2025/05/19/there-are-only-6-rag-evals/)
- **RAGAS (Es et al., arXiv 09/2023; EACL 2024 demo):** paper gốc định nghĩa ba chiều là faithfulness, answer relevance và context relevance, và kiểm trên tập WikiEval tự dựng. [trích] — [arXiv 2309.15217](https://arxiv.org/html/2309.15217v1)
- **TruLens RAG triad (tài liệu, không ghi ngày):** gồm context relevance (câu hỏi so với từng chunk), groundedness (tách câu trả lời thành các claim rồi đối chiếu với chunk) và answer relevance (câu hỏi so với câu trả lời). Tài liệu viết rằng đạt cả ba thì "free from hallucination". Đây là phát biểu của vendor; một paper học thuật nhận xét bộ ba này "somewhat underspecified". Trang chủ TruLens tự báo groundedness vượt Bespoke-MiniCheck-7B trên một holdout 11.000 mẫu của LLM-AggreFact (VENDOR). [trích] — [TruLens docs (GitHub)](https://github.com/truera/trulens/blob/main/docs/getting_started/core_concepts/rag_triad.md); [trulens.org](https://www.trulens.org/); [CCRS, arXiv 2506.20128](https://arxiv.org/pdf/2506.20128)
- **DeepEval (tài liệu, truy cập 11/2026, VENDOR):** có 5 chỉ số RAG. Phía generator gồm answer relevancy và faithfulness; phía retriever gồm contextual relevancy, contextual precision (precision tích luỹ có trọng số theo thứ hạng) và contextual recall (số câu của expected output quy được về context, chia cho tổng số câu). Recall "reference-based", tức cần ground truth và dành cho giai đoạn phát triển. DeepEval có bọc lại RAGAS nhưng tự khuyên dùng chỉ số của chính nó. [trích] — [DeepEval contextual recall](https://deepeval.com/docs/metrics-contextual-recall); [DeepEval RAGAS wrapper](https://deepeval.com/docs/metrics-ragas); [GitHub deepeval](https://github.com/confident-ai/deepeval)
- **ARES (Saad-Falcon et al., arXiv 11/2023; NAACL 2024):** đánh giá ba chiều context relevance, answer faithfulness và answer relevance bằng các judge nhỏ được fine-tune trên dữ liệu tổng hợp, rồi hiệu chỉnh bằng prediction-powered inference (PPI) trên một tập nhỏ do người gán nhãn để có khoảng tin cậy. [toàn văn] — [arXiv 2311.09476](https://arxiv.org/html/2311.09476)
- Ví dụ ngưỡng mục tiêu trong hướng dẫn của OpenAI (Q&A trên tài liệu): "Context recall of at least 0.85, context precision of over 0.7, and 70+% positively rated answers". [toàn văn] — [OpenAI evaluation best practices](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- RAGChecker (arXiv 08/2024, CÓ KIỂM SOÁT): context precision giảm khi tăng k nhưng tăng khi chunk lớn hơn, vì chunk lớn mang theo ngữ cảnh quanh fact liên quan. [trích] — [arXiv 2408.08067](https://arxiv.org/pdf/2408.08067)

### Inferences
- Nhãn gắn theo ID chunk mất hiệu lực khi đổi cách chunk: cùng một câu trả lời nằm ở chunk khác, có kích thước khác. Muốn so các cấu hình chunk/retrieval thì nhãn phải gắn với span ký tự hoặc token (cách của Chroma), hoặc gắn ở mức trang hay tài liệu rồi chấm "hit" theo chồng lấn. Hit rate ở mức chunk có lợi cho chunk lớn, vì chunk to dễ chứa span đúng; precision mức token phạt chunk lớn. Vì vậy cần báo cả hai.
- "Context precision" của RAGAS (LLM chấm, có trọng số thứ hạng), "contextual precision" của DeepEval (precision tích luỹ có trọng số) và "precision" của Chroma (tỉ lệ token liên quan) là ba đại lượng khác nhau. Báo cáo phải ghi rõ công cụ, phiên bản và model judge, không gộp chung.

### Gaps
- Chưa mở tài liệu RAGAS hiện hành (các bản v0.2+ đổi tên và định nghĩa một số chỉ số), nên định nghĩa chính xác của bản đang dùng tháng 11/2026 chưa được kiểm.
- Không tìm được nghiên cứu độc lập nào so trực tiếp nhãn mức chunk, passage và page trên cùng một corpus; phần Inferences ở trên là suy luận từ định nghĩa.

## Q1. Điểm yếu đã được ghi nhận của RAGAS và các chỉ số LLM-judge (độ khớp với người, phương sai giữa các judge, nhạy với độ dài, tự thiên vị)

### Takeaway
Độ khớp do chính RAGAS báo cáo (0,95 cho faithfulness) đo trên một phép đối chiếu dễ. Các nghiên cứu độc lập cho kết quả lẫn lộn: Spearman cao nhất chỉ khoảng 0,53 ở một miền chuyên ngành, chấm sai khi có câu thừa, và thua ARES rất xa ở context relevance. LLM judge nói chung có thiên vị vị trí, thiên vị độ dài, xu hướng dễ dãi và tự thiên vị. Judge còn không ổn định giữa các lần chạy. Ngay cả bộ kiểm "faithfulness/grounding" tốt nhất cũng chỉ đạt khoảng 75–78% balanced accuracy trên nhãn người. Vì thế mỗi judge phải được hiệu chỉnh trên nhãn người của chính miền đó và báo bằng kappa/precision/recall, không bằng % đồng ý.

### Cited Findings
**Độ khớp của RAGAS với người**
- Paper RAGAS tự báo trên WikiEval, theo độ chính xác cặp (pairwise accuracy, không phải hệ số tương quan): faithfulness 0,95, answer relevance 0,78, context relevance 0,70, đều vượt baseline ChatGPT. Hai người gán nhãn đồng ý khoảng 95% ở faithfulness và context relevance. Câu trả lời "kém faithfulness" được tạo bằng cách cho ChatGPT trả lời **không có context**, nên đây là phép đối chiếu dễ. [trích] — [arXiv 2309.15217](https://arxiv.org/html/2309.15217v1)
- CEUR-WS Vol-3762 bài 495 (2024): tương quan Spearman giữa người và các chỉ số TruLens/RAGAS thay đổi theo miền. Ở một miền, RAGAS tương quan kém; cao nhất là RAGAS answer correctness với gpt-4-turbo, đạt 0,531. [trích] — [CEUR-WS 3762/495](https://ceur-ws.org/Vol-3762/495.pdf)
- Miền viễn thông (arXiv 2407.12873, 07/2024): mở các bước trung gian của RAGAS thì thấy lỗi kiểu một câu thừa vô ích vẫn được sinh ra và tính vào điểm, làm điểm sai. [trích] — [arXiv 2407.12873](https://arxiv.org/pdf/2407.12873)
- arXiv 2610.29722 (10/2026): hai chuyên gia gán nhãn 50 bộ (câu hỏi, câu trả lời, context) từ SQuAD v2, MuSiQue và HotpotQA. Hai người khớp nhau r=0,96, và mỗi người khớp RAGAS (judge GPT-5.1) với r>0,77. Chính tác giả lưu ý n=50 cho sai số chuẩn của Pearson khoảng 0,14, chưa đủ để khẳng định ở mức xếp hạng cấu hình. [trích] — [arXiv 2610.29722](https://arxiv.org/pdf/2610.29722)
- **ARES so với RAGAS:** Kendall's tau khi xếp hạng hệ thống của ARES cao hơn RAGAS trung bình 0,065 (context relevance) và 0,132 (answer relevance) trên các hệ RAG giả lập; 0,16 và 0,15 trên các hệ RAG thật. Độ chính xác judge ở context relevance cao hơn RAGAS 59,9 điểm phần trăm (phần mở đầu ghi 59,3, tự mâu thuẫn), ở answer relevance cao hơn 14,4 điểm. [toàn văn] — [arXiv 2311.09476](https://arxiv.org/html/2311.09476). Lưu ý: đây là so sánh do tác giả ARES tự chạy.
- Giới hạn của chính ARES: judge không tổng quát khi miền dịch chuyển mạnh (CodeSearchNet tau 0,28; T-Rex trích xuất 0,38; XGLUE xuyên ngôn ngữ 0,33). Dùng nhãn GPT-4 thay nhãn người làm tau giảm 0,05–0,30 ở đa số thiết lập. [toàn văn] — [arXiv 2311.09476](https://arxiv.org/html/2311.09476)
- Barnett et al. (BioASQ, 1.000 câu hỏi): đánh giá tự động (OpenAI evals) **bi quan hơn** người chấm; tác giả nêu mối đe doạ hiệu lực là người chấm không phải chuyên gia miền. [toàn văn] — [arXiv 2401.05856](https://arxiv.org/html/2401.05856)

**Thiên vị và độ tin cậy của LLM-as-judge nói chung**
- Zheng et al. (MT-Bench/Chatbot Arena, 06/2023, CÓ KIỂM SOÁT): GPT-4 khớp người hơn 80%. Ở MT-bench, khi bỏ ca hoà, GPT-4 khớp người 85%, cao hơn mức người khớp người (81%). Paper ghi nhận thiên vị vị trí (đa số judge ưa vị trí đầu), thiên vị độ dài (GPT-3.5 và Claude-v1 ưa câu dài lặp ý trong phép tấn công "repetitive list") và năng lực suy luận hạn chế. Về tự thiên vị, chính paper viết là **không kết luận được** do ít dữ liệu. Các con số "+10% GPT-4, +25% Claude-v1" lưu hành trên mạng là của nguồn thứ cấp. [trích] — [arXiv 2306.05685](https://arxiv.org/pdf/2306.05685)
- InspectorRAGet (IBM, arXiv 04/2024) phân tích lại dữ liệu MT-Bench: độ dài câu trả lời tương quan mạnh với tỉ lệ thắng ở **cả** LLM judge lẫn người, tức thiên vị độ dài không chỉ là lỗi của máy. [trích] — [arXiv 2404.17347](https://arxiv.org/pdf/2404.17347)
- Magesh et al. (pháp lý): Westlaw AI-AR trả lời trung bình 350 từ (SD 120), Lexis+ AI 219 (SD 114), Ask Practical Law AI 175 (SD 67). Tác giả giải thích tỉ lệ hallucination cao hơn của Westlaw một phần bằng việc câu dài chứa nhiều claim hơn, nên nhiều cơ hội sai hơn. Nghĩa là chỉ số "có ít nhất một lỗi" phụ thuộc độ dài. [trích] — [arXiv 2405.20362](https://arxiv.org/pdf/2405.20362)
- Panickssery, Bowman & Feng (NYU và Anthropic, NeurIPS 2024, CÓ KIỂM SOÁT): LLM judge nhận ra được văn bản do chính nó viết và chấm văn bản đó cao hơn, trong khi người coi là ngang nhau. Fine-tune để tăng khả năng tự nhận thì tự thiên vị tăng theo, quan hệ tuyến tính. GPT-4 và GPT-3.5 ưa cả những bản tóm tắt chỉ được **dán nhãn** là của mình. [trích] — [arXiv 2404.13076](https://www.alphaxiv.org/abs/2404.13076); [NeurIPS PDF](https://proceedings.neurips.cc/paper_files/paper/2024/file/7f1f0218e45f5414c79c0679633e47bc-Paper-Conference.pdf)
- Phản biện, Chen et al. (arXiv 04/2025): phần lớn tự thiên vị của model mạnh trùng với chất lượng thật cao hơn. Tuy nhiên model mạnh lại có tự thiên vị **có hại** nhiều hơn ở chính những ca nó trả lời sai. [trích] — [arXiv 2504.03846](https://arxiv.org/pdf/2504.03846)
- "Judging the Judges" (Thakur et al., arXiv 06/2024): % đồng ý che giấu khác biệt. Hai judge cùng khớp người trên 80% vẫn có thể cho điểm lệch nhau 20 điểm, và Cohen's kappa phân biệt judge tốt hơn hẳn. Judge có xu hướng **dễ dãi** (leniency), kém khi câu trả lời thiếu cụ thể, và vẫn dưới mức người khớp người. Các bản sau của paper đổi sang Scott's Pi. [trích] — [arXiv 2406.12624](https://arxiv.org/html/2406.12624v1)
- Kili Technology (VENDOR, ngày chưa xác định): so với Cohen's kappa, % khớp tuyệt đối thổi phồng độ khớp của 21 LLM judge trên MT-Bench thêm 33–41 điểm. [trích] — [Kili blog](https://kili-technology.com/blog/data-story-who-judges-the-judge-llm-as-a-judge)
- "Rating Roulette" (EMNLP 2025 Findings, CÓ KIỂM SOÁT): chạy cùng prompt nhiều lần, các điểm số có độ đồng ý thấp với nhau (đo bằng Krippendorff's alpha). Chạy tới 5 lần không cải thiện, còn ép tắt hẳn ngẫu nhiên thì giảm chất lượng. Biện pháp đề xuất là gộp nhiều lần chạy, ví dụ bỏ phiếu đa số. [trích] — [arXiv 2510.27106](https://arxiv.org/html/2510.27106v1)
- MÖVE (arXiv 06/2026, chỉ số kiểu RAGAS): 10 lần gọi GPT-4o Mini trên 200 mẫu cho độ rộng CI từ 0,009 (Factual Correctness) đến 0,021 (Noise Sensitivity). Nhỏ về tuyệt đối, nhưng **cùng cỡ với khoảng cách giữa hai model xếp liền nhau**, nên tác giả khuyên đọc xếp hạng theo bậc, không theo thứ tự chính xác. [trích] — [arXiv 2606.13111](https://arxiv.org/pdf/2606.13111)
- Ngược lại, một nghiên cứu giáo dục (Springer, 2026) chạy RAGAS 10 lần giống hệt trên 141 câu hỏi ở temperature 0,01 và top_p 0,1, và thấy kết quả rất nhất quán. [trích] — [Springer LSA 2026](https://link.springer.com/article/10.1186/s40536-026-00287-w)
- Hướng dẫn thực hành (không bình duyệt): RAGAS mặc định cache kết quả, nên chạy lại trông ổn định giả. Muốn thấy phương sai thật thì đặt `use_cache=False`. [trích] — [theneuralbase](https://theneuralbase.com/ragas/learn/intermediate/calibrating-llm-judges/)
- **Bộ kiểm grounding/faithfulness cũng không chính xác:** trên LLM-AggreFact (10 tập do người gán nhãn), MiniCheck-FT5 đạt balanced accuracy 74,7%, GPT-4 75,3%, Claude-3 Opus 74,1% (Tang et al., 04/2024). Bản 11 tập có thêm RAGTruth: Qwen3-32B 77,6, Bespoke-MiniCheck-7B 77,4. Tức khoảng một phần tư phán định "có được context hỗ trợ không" là sai. [trích] — [arXiv 2404.10774](https://arxiv.org/pdf/2404.10774); [HalluGuard, arXiv 2510.00880](https://arxiv.org/pdf/2510.00880)
- Bộ kiểm có cửa sổ context ngắn phải tự chunk tài liệu, và cách chunk làm thay đổi kết quả chấm ("Verify with Caution", 01/2025). [trích] — [arXiv 2501.14883](https://arxiv.org/pdf/2501.14883)
- Eugene Yan (Ý KIẾN, tổng hợp khoảng 24 paper, 09/2024): CoT tăng độ chính xác của judge. So cặp khớp người tốt hơn chấm điểm trực tiếp. Tương quan với người dao động mạnh giữa các dataset. Một ensemble 3 judge nhỏ (PoLL) thắng GPT-4. [trích] — [eugeneyan.com/writing/llm-evaluators](https://eugeneyan.com/writing/llm-evaluators/)
- OpenAI liệt kê "Position bias (response order), verbosity bias (preferring longer responses)", khuyên "Control for response lengths" và "Use pairwise comparison or pass/fail for more reliability". [toàn văn] — [OpenAI evaluation best practices](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- Anthropic: "Generally best practice to evaluate with a different model from the one used to generate the evaluated output". [toàn văn] — [Claude docs: Develop tests](https://platform.claude.com/docs/en/test-and-evaluate/develop-tests)
- Một nhà bình luận về phương pháp của Hamel cảnh báo rằng judge luôn đóng dấu PASS vẫn đạt khoảng 90% đồng ý mà không bắt được lỗi nào (Ý KIẾN). [trích] — [Your AI Judge Needs a Judge](https://schristoph.online/blog/your-ai-judge-needs-a-judge/?utm=series)

### Inferences
- Khi lớp lỗi hiếm (ví dụ 10% câu trả lời sai), một judge chấm PASS tất cả vẫn đạt 90% đồng ý. Vì vậy độ khớp của judge phải báo bằng precision và recall **cho lớp FAIL** và bằng kappa, trên một tập người gán nhãn giữ riêng. Điều này nhất quán với Thakur, Hamel và Eugene Yan.
- Câu trả lời dài vừa được judge (và cả người) ưa hơn, vừa có nhiều chỗ để sai hơn (Magesh). Khi so hai cấu hình có độ dài câu trả lời khác nhau, phải báo kèm độ dài, hoặc chuẩn hoá theo claim.
- Nếu cùng một họ model vừa sinh bộ câu hỏi tổng hợp, vừa trả lời, vừa chấm, thì tự thiên vị (Panickssery) và rò rỉ từ vựng (Q3) cộng dồn. Nên đặt judge ở họ model khác với generator, đúng như khuyến nghị của Anthropic.
- Phương sai do judge (MÖVE: CI 0,01–0,02) đã cùng cỡ với khác biệt cần phát hiện, chưa kể phương sai do mẫu câu hỏi (Q2). Hai nguồn sai số này cộng lại.

### Gaps
- Không tìm được nghiên cứu nào đo **phương sai giữa các họ judge** (GPT, Claude, Gemini, mã mở) trên cùng các chỉ số RAGAS với số liệu công bố. MÖVE có đo inter-judge nhưng đoạn trích không có số.
- Chưa có số đo độc lập cho các bản RAGAS gần đây (2025–2026) so với người; các nghiên cứu ở trên phần lớn dùng bản 2023–2024.

## Q2. Thứ tự đánh giá nên làm, và cần bao nhiêu câu hỏi để thấy khác biệt có nghĩa

### Takeaway
Người hành nghề thống nhất một thứ tự: đọc lỗi thật (error analysis), rồi đánh giá retrieval offline bằng chỉ số tất định, rồi mới đánh giá generation bằng judge đã hiệu chỉnh, rồi theo dõi trong production. Lý do: retrieval rẻ, nhanh, và là chỗ hỏng phía trên. Về cỡ mẫu, khung thống kê của Anthropic (Miller, 11/2024) và phép tính lực thống kê cho thấy 100–200 câu chỉ phân biệt được chênh lệch khoảng 10 điểm phần trăm, và chỉ khi phân tích theo cặp. Muốn thấy chênh 3–5 điểm thì cần hàng trăm đến hàng nghìn câu.

### Cited Findings
- Jason Liu (Ý KIẾN, 08/2024): "The biggest mistake I see teams make is spending too much time on complex generation before understanding if their retrieval even works." Eval tổng hợp cho retrieval chạy cỡ mili-giây mỗi câu và làm được trước khi có người dùng thật. [trích] — [The RAG Playbook](https://jxnl.co/writing/2024/08/19/rag-flywheel/)
- Jason Liu (Ý KIẾN, 05/2024): với câu hỏi tổng hợp sinh từ chính các chunk, recall/precision nên đạt khoảng 97%. Một bài năm 2026 đọc con số này như mức sàn, vì người dùng thật sẽ cho kết quả kém hơn. [trích] — [Systematically Improving Your RAG](https://jxnl.co/writing/2024/05/22/systematically-improving-your-rag/); [Low-Hanging Fruit for RAG Search](https://jxnl.co/writing/2024/05/11/low-hanging-fruit-for-rag-search/)
- Hamel Husain (Ý KIẾN): làm error analysis trước khi đặt chỉ số, dùng check bằng code trước khi dùng LLM judge, và dùng pass/fail thay thang Likert. [trích] — [hamelsmu/evals-skills](https://github.com/hamelsmu/evals-skills/blob/main/questions.md)
- OpenAI: "Adopt eval-driven development: Evaluate early and often", đừng đợi tới khi ship, và "Log everything" để đào log ra ca kiểm. [toàn văn] — [OpenAI evaluation best practices](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- Barnett et al.: "validation of a RAG system is only feasible during operation", "Testing performance characteristics are only possible at runtime", "RAG systems require continuous calibration". [toàn văn] — [arXiv 2401.05856](https://arxiv.org/html/2401.05856)
- Anthropic docs: "More questions with slightly lower signal automated grading is better than fewer questions with high-quality human hand-graded evals." [toàn văn] — [Claude docs: Develop tests](https://platform.claude.com/docs/en/test-and-evaluate/develop-tests)
- **Miller, "Adding Error Bars to Evals" (Anthropic, arXiv 2411.00640, 11/2024):** coi bộ câu hỏi là một mẫu từ một quần thể câu hỏi. Năm khuyến nghị: (1) báo sai số chuẩn theo CLT kèm điểm trung bình; (2) dùng **clustered standard errors** khi các câu hỏi gom cụm, ví dụ nhiều câu trên cùng một tài liệu; (3) giảm phương sai trong từng câu bằng cách lấy mẫu lại câu trả lời; (4) phân tích **hiệu theo cặp** ở mức từng câu giữa hai model; (5) dùng **power analysis** để định số câu. Paper cũng ghi bootstrap SE là cách làm phổ biến (như OpenAI evals), và chỉ ra Llama 3 dùng công thức SE ngây thơ cho các eval gom cụm. [trích] — [arXiv 2411.00640](https://arxiv.org/pdf/2411.00640); [ar5iv](https://ar5iv.labs.arxiv.org/html/2411.00640)
- ARES: cần **tối thiểu 150** nhãn người cho PPI. Dưới khoảng 100–150 mẫu thì không phân biệt được các hệ. Thí nghiệm chính dùng 300 nhãn; phần giới hạn viết "roughly 150-300 datapoints but more is better". Với 300 nhãn, CI 95% rộng trung bình 7,4 điểm (context relevance) và 6,1 điểm (answer relevance), và bao được giá trị thật hơn 95% số lần. [toàn văn] — [arXiv 2311.09476](https://arxiv.org/html/2311.09476)
- Cỡ mẫu nhỏ cũng làm yếu chính phép kiểm judge: n=50 thì SE của Pearson khoảng 0,14 (arXiv 2610.29722). [trích] — [arXiv 2610.29722](https://arxiv.org/pdf/2610.29722)

### Inferences
- **[tự tính]** Dùng xấp xỉ chuẩn cho tỉ lệ nhị phân (pass/fail), α=0,05, lực 0,8. Lệnh: `awk` với công thức nửa độ rộng CI = 1,96·√(p(1−p)/n); n mỗi nhánh không cặp = (1,96+0,84)²·2p(1−p)/d²; có cặp nhân thêm (1−ρ), với ρ là tương quan theo câu giữa hai cấu hình (xấp xỉ).
  - Nửa độ rộng CI 95% khi p=0,7: n=50 → ±12,7 điểm; n=100 → ±9,0; n=200 → ±6,4; n=400 → ±4,5; n=800 → ±3,2; n=1600 → ±2,2. Khi p=0,9: n=100 → ±5,9; n=400 → ±2,9.
  - Phát hiện chênh d (không cặp, p=0,7): 3 điểm → khoảng 3.662 câu mỗi nhánh; 5 điểm → khoảng 1.318; 7 điểm → khoảng 672; 9 điểm → khoảng 406.
  - Có cặp (cùng bộ câu cho hai cấu hình): ρ=0,55 → 5 điểm cần khoảng 593 câu, 10 điểm cần khoảng 148; ρ=0,8 → 5 điểm cần khoảng 263, 10 điểm cần khoảng 65.
  - Hệ quả: một golden set 100–200 câu chỉ dùng được làm **cổng chặn hồi quy lớn** (sụt ≥10 điểm) hoặc để so theo cặp các chênh lớn. Muốn kết luận "cấu hình A hơn B 3–5 điểm" thì cần vài trăm tới hơn nghìn câu, hoặc nhiều mẫu mỗi câu để giảm phương sai. Nhiều câu hỏi trên cùng một tài liệu làm giảm cỡ mẫu hiệu dụng, nên cần clustered SE.
- Thứ tự hợp lý rút từ các nguồn: (1) error analysis trên log hoặc ca thật; (2) retrieval offline (recall@k/MRR/nDCG trên nhãn span hoặc tài liệu), vì tất định và rẻ; (3) generation với judge đã hiệu chỉnh trên nhãn người, báo CI; (4) production: guardrail trực tuyến, judge offline trên mẫu traffic, và phản hồi của người dùng đổ ngược về golden set.

### Gaps
- Không nguồn nào đưa ra một con số đồng thuận kiểu "RAG eval cần N câu". Các con số trên là tính toán của tôi trên giả định nhị phân, độc lập, xấp xỉ chuẩn. Với điểm liên tục (0–1) hoặc khi câu hỏi gom cụm, cần tính lại bằng phương sai thật của dữ liệu.
- Chưa mở blog Anthropic "A statistical approach to model evaluations" bản tóm tắt; chi tiết các khuyến nghị lấy qua đoạn trích của arXiv.

## Q3. Xây và duy trì golden set, cổng hồi quy, và rủi ro của bộ câu hỏi tổng hợp

### Takeaway
Cách làm được ghi nhận rộng rãi: chuyên gia miền viết hoặc gán nhãn một tập vừa đủ, Uber dùng hơn 100 câu. Nhãn là pass/fail kèm lời phê. Tập này được dùng để hiệu chỉnh LLM judge, có chia train/dev/test cho chính judge. Sau đó chạy eval ở mỗi thay đổi (continuous evaluation) và liên tục đổ ca lỗi từ production vào bộ test. Bộ câu hỏi tổng hợp sinh từ chunk rẻ và hữu ích cho retrieval, nhưng **thổi phồng BM25 và các phương pháp khớp từ vựng**, vì câu hỏi chép từ ngữ của đoạn nguồn. Cần đo độ chồng từ vựng, paraphrase, và báo kết quả theo từng lớp câu hỏi.

### Cited Findings
**Golden set và hiệu chỉnh judge**
- Uber Genie (blog Uber, 29/05/2025): chuyên gia (SME) bảo mật và quyền riêng tư tuyển chọn "a golden set of 100+ test queries" từ kinh nghiệm trả lời kỹ sư. Quy trình: SME viết câu trả lời tham chiếu một lần, chatbot chạy theo lô, rồi LLM judge chấm thang 0–5 dựa trên câu hỏi, câu trả lời SME, hướng dẫn chấm và context lấy lại từ tài liệu nguồn. Judge xuất kèm nhãn đúng/sai và lý do. Thời gian đánh giá thí nghiệm giảm "from weeks to minutes". Bài **không mô tả** judge được kiểm với SME ra sao. [toàn văn] — [Uber blog](https://www.uber.com/us/en/blog/enhanced-agentic-rag/)
- Hamel Husain, "Critique Shadowing" (Ý KIẾN; 10/2024, cập nhật 09/2026): chọn **một** chuyên gia miền chính, không phải một hội đồng. Chuyên gia chấm pass/fail kèm lời phê đủ chi tiết để dùng làm few-shot ("Binary forces clarity. Scales let people hide in the middle."). Bản 2026 coi judge là một bộ phân loại nhị phân: ví dụ trong prompt thuộc tập train, sửa prompt dùng tập dev, ước lượng cuối trên tập test ẩn sau khi đóng băng prompt, và "measure precision and recall separately". Một ca đạt trên 90% đồng ý sau 3 vòng. "This process never truly ends". [trích] — [hamel.dev: LLM judge guide](https://hamel.dev/blog/posts/llm-judge/index.html)
- Eugene Yan, "Product Evals in Three Simple Steps" (Ý KIẾN, 12/2025): gán nhãn một ít dữ liệu, căn chỉnh judge, chạy harness ở mỗi thay đổi. Mỗi chiều một judge, không dùng "God Evaluator". Đo judge bằng precision, recall và Cohen's kappa. [trích] — [eugeneyan.com/writing/product-evals](https://eugeneyan.com/writing/product-evals/); công cụ AlignEval (11/2024) báo n, recall, precision, F1, κ và TP/FP/TN/FN — [AlignEval](https://eugeneyan.com/writing/aligneval/)
- OpenAI: "Set up continuous evaluation (CE) to run evals on every change", "grow the eval set over time", bao gồm "typical cases, edge cases, and adversarial cases". Gợi ý dùng "hard-coded correct answers to questions created by domain experts" và "human expert labellers". Calibrate judge: "Once the LLM judge reaches a point where it's faster, cheaper, and consistently agrees with human annotations, scale up." Trang này cũng ghi **nền tảng Evals của OpenAI bị khai tử**: chỉ đọc từ 31/10/2026, tắt ngày 30/11/2026. [toàn văn] — [OpenAI evaluation best practices](https://developers.openai.com/api/docs/guides/evaluation-best-practices)
- Anthropic docs: thiết kế eval "mirror your real-world task distribution", gồm cả ca biên: "Irrelevant or nonexistent input data", "Overly long input data", "Ambiguous test cases where even humans would find it hard to reach an assessment consensus". Đo trên held-out test set. Ưu tiên câu hỏi chấm tự động được (multiple-choice, string match, code-graded, LLM-graded). [toàn văn] — [Claude docs: Develop tests](https://platform.claude.com/docs/en/test-and-evaluate/develop-tests)
- DoorDash (blog DoorDash, 2024): LLM Judge offline chấm 5 chiều (retrieval correctness, accuracy, language, coherence, relevance), có người hiệu chỉnh phán định. Theo một bài Substack thứ cấp (2026), trước mỗi lần deploy họ chạy "simulation flywheel" với hơn 200 hội thoại tổng hợp. [trích; trang DoorDash trả 403 khi mở] — [DoorDash blog](https://careersatdoordash.com/blog/large-language-modules-based-dasher-support-automation/); [AI Engineer Substack](https://theaiengineer.substack.com/p/how-doordash-built-their-rag-system)
- Notion (case study do Braintrust đăng, VENDOR, khoảng 10/2024): trước đây Q&A dùng tệp JSONL và người chấm tay, sửa được 3 vấn đề mỗi ngày. Sau đó họ dựng hàng trăm dataset theo từng tiêu chí, chấm tự động, và đổ trace production thành ca test, sửa được 30 vấn đề mỗi ngày. ZenML lưu ý nguồn là vendor và không định nghĩa "issue". [trích] — [Braintrust tweet](https://x.com/braintrust/status/1844071977339978210); [ZenML LLMOps DB](https://www.zenml.io/llmops-database/building-a-scalable-ai-feature-evaluation-system)
- Barnett et al.: sinh câu hỏi/đáp án thử thực tế, sát miền vẫn là **bài toán mở**. Ca BioASQ dùng 1.000 câu hỏi với đáp án do GPT-4 sinh, kiểm tay 40 lỗi lấy mẫu cộng mọi mục bị chấm sai. [toàn văn] — [arXiv 2401.05856](https://arxiv.org/html/2401.05856)
- Ý KIẾN (bài 2026, nguồn phụ): "200 câu viết tay thắng câu tổng hợp"; tôi chưa mở bài này để kiểm số. [trích] — [beri.net](https://www.beri.net/article/rag-evaluation-dataset-200-hand-written-questions-synthetic-ragas-deepeval-langfuse-2026)

**Rủi ro của bộ câu hỏi tổng hợp: rò rỉ từ vựng và thiên vị**
- FormBench (arXiv 10/2026, CÓ KIỂM SOÁT): paraphrase các câu hỏi sinh từ đoạn neo làm tỉ lệ từ vựng (trọng số IDF) có trong đoạn neo giảm từ 0,687 xuống 0,264 (−62%). BM25 sụt 77% (0,3765 → 0,0853), từ hạng 3 xuống hạng 6, trong khi sáu model neural chỉ sụt 43–52%. Ngay cả trước khi paraphrase, điểm BM25 tăng từ 0,1920 lên 0,5076 theo các tứ phân vị độ chồng từ. [trích] — [arXiv 2610.30175](https://arxiv.org/pdf/2610.30175)
- arXiv 2610.10170 (10/2026) dùng "BM25 gold-top-1" làm phép dò mức benchmark giải được chỉ bằng khớp từ, và lọc ROUGE-L/4-gram cộng paraphrase để chống generator chép từ của bằng chứng. [trích] — [arXiv 2610.10170](https://arxiv.org/pdf/2610.10170)
- Phản chứng: "BM25 Wins at Scale" (arXiv 07/2026) có kiểm soát bằng câu hỏi paraphrase và ngân sách top-10 mà BM25 vẫn hơn dense và graph retrieval, nên lợi thế của BM25 ở đó không chỉ do trùng từ. Rahmani et al. (SIGIR 2024) thấy bộ test tổng hợp bằng LLM hầu như không thiên vị loại hệ nào, kể cả BM25; đây là thiên vị theo họ model, không trực tiếp là chồng từ vựng. [trích] — [arXiv 2607.26497](https://arxiv.org/html/2607.26497v2); [Rahmani et al. SIGIR 2024](https://bhaskar-mitra.github.io/files/3626772.3657942.pdf)
- Hướng dẫn thực hành (Ý KIẾN, DEV, 11/2026): tự động đo tỉ lệ token câu hỏi có trong span đáp án, so giữa tập tổng hợp và tập thật. Chia lớp câu hỏi thành lexical, paraphrased, identifier lookup, multi-hop/reasoning, và báo mọi chỉ số theo từng lớp. Bài cũng dẫn BEIR: sau khi gán bổ sung nhãn thiếu của TREC-COVID, nDCG@10 của một dense retriever tăng từ 0,654 lên 0,735, vượt BM25 (thiên vị do pooling bằng hệ lexical). Số BEIR này là thứ cấp. [trích] — [DEV: How to Evaluate RAG Retrieval in 2026](https://dev.to/hussnainoffical/how-to-evaluate-rag-retrieval-in-2026-question-sets-metrics-that-mislead-and-a-practical-recipe-2nh8)
- Jason Liu (Ý KIẾN): cách tạo baseline là sinh câu hỏi từ chunk có sẵn rồi kiểm chunk nguồn có được lấy lại không; khi baseline đứng yên thì dùng dữ liệu production để cải thiện việc sinh câu hỏi. [trích] — [Low-Hanging Fruit for RAG Search](https://jxnl.co/writing/2024/05/11/low-hanging-fruit-for-rag-search/)

**Độ phủ theo lớp câu hỏi (bảng, công thức, multi-hop)**
- Uber: loader PDF thường (SimpleDirectoryLoader, PyPDFLoader) làm mất cấu trúc bảng; ô lồng nhau trong bảng nhiều trang thành chữ rời. PdfPlumber, PyMuPDF và LlamaParse đều không chạy tốt với mọi tài liệu. html2text cộng markdown splitter vẫn mất ngữ cảnh hàng/cột. Cách sửa là loader Google Docs tự viết: LLM chuyển bảng sang markdown, gắn metadata để giữ nguyên chunk bảng, và làm giàu chunk bằng tóm tắt, FAQ, từ khoá. [toàn văn] — [Uber blog](https://www.uber.com/us/en/blog/enhanced-agentic-rag/)

### Inferences
- Golden set nên có hai phần: (a) bộ retrieval nhãn span/tài liệu, có thể tổng hợp nhưng phải đo chồng từ vựng và có phần paraphrase hoặc câu thật; (b) bộ end-to-end do chuyên gia viết hoặc chấm, gắn lớp (bảng, công thức, multi-hop, không có đáp án/được phép từ chối, câu mơ hồ) để báo theo lớp. Ca không có đáp án nối thẳng với FP1 của Barnett (Q4).
- Cổng hồi quy cần một judge có phiên bản cố định và đã đo precision/recall lớp FAIL trên tập test ẩn. Ngưỡng cổng phải lớn hơn nửa độ rộng CI của cỡ tập (Q2), nếu không cổng sẽ báo động giả hoặc bỏ lọt.
- Sinh câu hỏi, trả lời và chấm bằng cùng một họ model là kết hợp rủi ro: rò rỉ từ vựng (FormBench) cộng tự thiên vị (Panickssery).

### Gaps
- Không tìm được nghiên cứu có kiểm soát đo riêng hiệu năng RAG trên câu hỏi về **công thức** hay bảng so với văn bản thường. Ca Uber là tường thuật kỹ thuật, không có số theo lớp.
- Không có số công bố về tần suất cập nhật golden set hay tỉ lệ ca production được thêm vào, từ bất kỳ công ty nào.

## Q4. So sánh cấu hình cho công bằng (ngân sách token bằng nhau hay top-k bằng nhau; một lần chạy mỗi bảng; judge cố định)

### Takeaway
So ở cùng top-k là so lệch nếu kích thước chunk khác nhau, vì context đưa cho model khác cỡ. Các nghiên cứu cẩn thận so ở **ngân sách token bằng nhau** (k·c cố định), hoặc báo cả hai cách. Thêm vào đó: cùng bộ câu hỏi, phân tích theo cặp, judge cố định (model, phiên bản, prompt, nhiệt độ), tắt cache, và đọc xếp hạng theo bậc khi chênh lệch nằm trong CI.

### Cited Findings
- RAGChecker (arXiv 08/2024; NeurIPS 2024 D&B, CÓ KIỂM SOÁT): quét k ∈ {5,10,20} × chunk ∈ {150,300,600}. Kết luận: "given a limited context length, a larger chunk size with a smaller k is preferred", thấy rõ khi so chunk 150/k=20 với chunk 300/k=10, tức cùng 3.000 token. [trích] — [arXiv 2408.08067](https://arxiv.org/pdf/2408.08067)
- Code2LoRA (arXiv 06/2026): định nghĩa ngân sách retrieval là k·c token mỗi câu; bảng chính dùng k=3, chunk 512 cho khớp ngân sách. Ở cùng ngân sách 2.560 token, chunk 512 nhỉnh hơn chunk 256 (47,8 so với 46,9 CR EM), và quét ngân sách để chứng minh kết quả không phải do ngân sách. [trích] — [arXiv 2606.06492](https://arxiv.org/pdf/2606.06492)
- Ý KIẾN (bài viết về Chonkie, DEV, 2026): đánh giá ở cả k cố định lẫn ngân sách context cố định, vì "equal k does not necessarily mean equal context cost" với semantic chunking. Đếm token bằng đúng tokenizer của model. Kích thước danh nghĩa khác thực tế: trong một benchmark, chunk "512" có trung bình chỉ 299 token. [trích] — [DEV: Chonkie for Production RAG](https://dev.to/jangwook_kim_e31e7291ad98/chonkie-for-production-rag-token-vs-semantic-chunking-55hh)
- arXiv 2608.23252 (08/2026): tách hiệu ứng độ rộng context (k) khỏi số lần sinh (T) bằng lưới giai thừa có kiểm soát context cố định; vượt quá 12 slot context không có lợi ích thống kê phát hiện được. arXiv 2610.30755 (10/2026) chạy lại baseline RAG với trần bằng chứng 5.000 token để kiểm độ nhạy theo ngân sách. [trích] — [arXiv 2608.23252](https://arxiv.org/pdf/2608.23252); [arXiv 2610.30755](https://arxiv.org/pdf/2610.30755)
- Precision mức token của Chroma ở k=5 chênh tới khoảng 5 lần giữa chunk 200 (7,0%) và chunk 800 có overlap (1,5%), tức cùng k nhưng lượng nhiễu đưa vào model rất khác. [trích] — [Chroma Research](https://research.trychroma.com/evaluating-chunking)
- Phương sai do judge cùng cỡ chênh lệch giữa hai hệ liền hạng (MÖVE) [trích] — [arXiv 2606.13111](https://arxiv.org/pdf/2606.13111). Judge chạy lại không nhất quán (Rating Roulette) [trích] — [arXiv 2510.27106](https://arxiv.org/html/2510.27106v1). Cache của RAGAS che phương sai [trích] — [theneuralbase](https://theneuralbase.com/ragas/learn/intermediate/calibrating-llm-judges/). Miller khuyên dùng hiệu theo cặp [trích] — [arXiv 2411.00640](https://arxiv.org/pdf/2411.00640).
- Jason Liu (Ý KIẾN): model nhạy với context độ chính xác thấp; thông tin không liên quan khiến model đưa "red herrings" vào câu trả lời. [trích] — [Jason Liu FAQ, 08/2025](https://jxnl.co/writing/2025/08/10/frequently-asked-questions/)

### Inferences
- Quy ước so sánh rút ra: (1) trục chính là ngân sách token context bằng nhau, đếm bằng tokenizer thật, có báo token thực dùng mỗi câu; top-k bằng nhau chỉ là trục phụ. (2) Mỗi bảng là **một lần chạy**: cùng bộ câu, cùng snapshot corpus, cùng judge (model, phiên bản, prompt, nhiệt độ), cache tắt, không ghép số từ các lần chạy khác nhau. (3) Báo hiệu theo cặp kèm CI (bootstrap trên câu, hoặc clustered theo tài liệu). (4) Báo theo lớp câu hỏi. (5) Có nhánh nền đơn giản nhất (BM25, hoặc chunk cố định) chạy trên cùng đầu vào.
- Ghép số từ nhiều lần chạy, hoặc đổi judge giữa các bảng, đưa thêm một nguồn phương sai cùng cỡ với chênh lệch đang đo (MÖVE). Kết luận khi đó không phân biệt được với nhiễu.

### Gaps
- Không tìm được hướng dẫn chính chủ (OpenAI, Anthropic, RAGAS) nói rõ quy tắc "ngân sách token bằng nhau". Quy tắc này đến từ paper nghiên cứu và bài của người hành nghề.

## Q5. Phân loại điểm hỏng (Barnett et al. 2024 và các phân loại khác); kiểu hỏng nào chiếm ưu thế

### Takeaway
Barnett et al. (CAIN 2024) đưa ra 7 điểm hỏng, trải từ thiếu nội dung tới trả lời thiếu ý, rút từ 3 ca triển khai. Paper là báo cáo kinh nghiệm và **không định lượng tần suất**. Các ca production có số liệu cho thấy lỗi tập trung ở ba chỗ: ingestion và parsing (bảng, PDF), retrieval bỏ sót do mất cấu trúc, và grounding hoặc trích dẫn sai.

### Cited Findings
- **Barnett, Kurniawan, Thudumu, Brannelly, Abdelrazek, "Seven Failure Points When Engineering a RAG System"** (arXiv 01/2024; CAIN 2024, Lisbon, 14–15/04/2024; DOI 10.1145/3644815.3644945). [toàn văn] — [arXiv 2401.05856](https://arxiv.org/html/2401.05856); [ACM DOI](https://doi.org/10.1145/3644815.3644945)
  - FP1 Missing Content: câu hỏi không trả lời được từ tài liệu mà hệ vẫn trả lời; hành vi mong muốn là "Sorry, I don't know".
  - FP2 Missed the Top Ranked Documents: đáp án có trong corpus nhưng xếp hạng thấp, nằm ngoài top-K.
  - FP3 Not in Context (giới hạn của chiến lược gộp): tài liệu liên quan được lấy về nhưng không vào context.
  - FP4 Not Extracted: đáp án có trong context nhưng LLM không rút ra được, thường do nhiễu hoặc thông tin mâu thuẫn.
  - FP5 Wrong Format: bỏ qua định dạng yêu cầu (bảng, danh sách).
  - FP6 Incorrect Specificity: quá chung hoặc quá cụ thể so với nhu cầu.
  - FP7 Incomplete: bỏ sót thông tin có trong context.
  - Ba ca: Cognitive Reviewer (nghiên cứu, không có đánh giá định lượng); AI Tutor (giáo dục, thí điểm 200 sinh viên từ 30/10/2023, chưa có số); BioASQ (y sinh, 4.017 tài liệu và 1.000 câu hỏi; phần mở đầu ghi 15.000 tài liệu, mâu thuẫn).
  - Bài học: context lớn hơn tốt hơn (8K so với 4K ở AI Tutor). Metadata như tên tệp và số thứ tự chunk giúp retrieval (gắn với FP2 và FP4). Embedding mã mở ngang mã đóng với văn bản ngắn. Semantic cache chứa sẵn FAQ giảm chi phí và độ trễ. Jailbreak có thể vượt qua RAG. "the robustness of a RAG system evolves rather than designed in at the start".
- Magesh et al. định nghĩa hallucination gồm cả sai nội dung lẫn **misgrounded**: dẫn nguồn có thật nhưng không hỗ trợ cho mệnh đề. Họ tách riêng câu trả lời **incomplete** (từ chối hoặc không trả lời được): Lexis+ AI 18%, Westlaw 25%, Ask Practical Law AI 62%. [trích] — [arXiv 2405.20362](https://arxiv.org/pdf/2405.20362)
- LinkedIn: RAG truyền thống coi ticket là văn bản phẳng, bỏ qua cấu trúc bên trong ticket và quan hệ giữa các ticket. Đó là nguyên nhân retrieval kém (dạng FP2), được sửa bằng knowledge graph. [trích] — [arXiv 2404.17723](https://arxiv.org/abs/2404.17723)
- Uber: lỗi ở tầng parsing (mất cấu trúc bảng) làm hỏng chunking và retrieval, một tầng nằm **trước** cả 7 FP của Barnett. [toàn văn] — [Uber blog](https://www.uber.com/us/en/blog/enhanced-agentic-rag/)
- RAGChecker (08/2024) đưa ra bộ chỉ số chẩn đoán tách lỗi retriever và generator. Chi tiết taxonomy không được mở trong phiên này. [trích] — [arXiv 2408.08067](https://arxiv.org/pdf/2408.08067)

### Inferences
- Taxonomy của Barnett bắt đầu ở retrieval. Các ca production (Uber, Magesh) cho thấy cần thêm hai lớp: lỗi ingestion/parsing ở phía trước, và lỗi trích dẫn sai nguồn (misgrounded citation) ở phía sau. Lớp sau không bị chỉ số "faithfulness to context" bắt được nếu câu trả lời diễn giải sai một nguồn có thật.
- FP1 (thiếu nội dung, phải từ chối) đòi golden set có các câu **không có đáp án** và đo riêng tỉ lệ từ chối đúng. Nếu không, hệ "trả lời mọi thứ" sẽ trông tốt.

### Gaps
- Không tìm được nghiên cứu nào đếm tần suất từng FP trên nhiều hệ production. Câu hỏi "kiểu hỏng nào chiếm ưu thế" chỉ trả lời được định tính từ các ca riêng lẻ.

## Q6. Ca production có số đo: cái gì hỏng, cái gì sửa được, theo dõi chỉ số gì

### Takeaway
Các ca có số đều do chính công ty tự báo (Uber, DoorDash, LinkedIn) hoặc do vendor đăng (Notion/Braintrust). Ngoại lệ duy nhất là nghiên cứu pháp lý của Stanford/Yale (Magesh), độc lập, có đăng ký trước, và cho thấy công cụ RAG thương mại vẫn hallucinate 17–33% dù vendor quảng cáo "hallucination-free". Chỉ số được theo dõi thật: tỉ lệ câu trả lời chấp nhận được hoặc đúng, tỉ lệ khuyên sai, tỉ lệ hallucination và vi phạm chính sách, thời gian giải quyết (median, mean, p90), và tỉ lệ chuyển cho người.

### Cited Findings
**Stanford/Yale, legal RAG — "Hallucination-Free?" (Magesh, Surani, Dahl, Suzgun, Manning, Ho; arXiv 2405.20362, 30/05/2024, cập nhật 06/06/2024; Journal of Empirical Legal Studies 22(2):216–242, 2025). ĐỘC LẬP, CÓ ĐĂNG KÝ TRƯỚC.** [trích] — [arXiv 2405.20362](https://arxiv.org/pdf/2405.20362); [Wiley JELS](https://onlinelibrary.wiley.com/doi/full/10.1111/jels.12413); [Stanford PDF](https://dho.stanford.edu/wp-content/uploads/Legal_RAG_Hallucinations.pdf)
- 202 truy vấn đăng ký trước, thử trên Lexis+ AI, Westlaw AI-Assisted Research, Ask Practical Law AI và GPT-4; công cụ được thử vào 05/2024.
- Hallucination: Lexis+ AI 17%, Ask Practical Law AI 17%, Westlaw AI-AR 33%, GPT-4 43%.
- Chính xác (đúng và có căn cứ): Lexis+ AI 65%, Westlaw 41%, Practical Law 19%, GPT-4 49%. Incomplete: 18%, 25%, 62%.
- Lời quảng cáo bị kiểm: LexisNexis "100% hallucination-free linked legal citations"; một lãnh đạo Thomson Reuters (02/2024) nói RAG giảm hallucination "to nearly zero".
- Bản đầu không có Westlaw vì Thomson Reuters từ chối cấp quyền truy cập, về sau mới cấp.

**LinkedIn — RAG với knowledge graph cho hỗ trợ khách hàng (Xu et al., arXiv 2404.17723, 04/2024; SIGIR 2024). TỰ BÁO.** [trích] — [arXiv 2404.17723](https://arxiv.org/abs/2404.17723); [ZenML](https://www.zenml.io/llmops-database/knowledge-graph-enhanced-rag-for-customer-service-question-answering)
- Offline: MRR tăng 77,6% (0,522 → 0,927), BLEU tăng 0,32; các con số Recall@1/3 và NDCG@3 ở Q0.
- Production: khoảng 6 tháng, nhóm chia ngẫu nhiên giữa dùng hệ và làm thủ công. Thời gian giải quyết median giảm 28,6% (7h → 5h); mean 40h → 15h; p90 87h → 47h.
- Giới hạn: không có cỡ nhóm, số ticket hay kiểm định ý nghĩa thống kê. Graph dựng một lần có thể lỗi thời khi xuất hiện loại sự cố mới.

**Uber — Genie, enhanced agentic RAG (blog, 29/05/2025). TỰ BÁO.** [toàn văn] — [Uber blog](https://www.uber.com/us/en/blog/enhanced-agentic-rag/)
- Hỏng: nối với hơn 40 tài liệu chính sách bảo mật và quyền riêng tư dạng PDF thì lộ "significant accuracy gaps" trên golden set. Nguyên nhân chính là PDF loader làm mất cấu trúc bảng.
- Sửa: chuyển sang Google Docs/HTML, loader tự viết (LLM chuyển bảng sang markdown, metadata giữ chunk bảng), làm giàu chunk, và các agent ở nhiều tầng (Query Optimizer, Source Identifier, Post-Processor).
- Kết quả: câu trả lời chấp nhận được **tăng tương đối 27%**, khuyên sai **giảm tương đối 60%**. **Không có số tuyệt đối** hay baseline. Con số "50% câu sai ban đầu" lưu hành là của một blogger, không phải của Uber ([Medium, thứ cấp](https://medium.com/@itsniharsharmas/how-uber-designed-its-smart-ai-stack-from-genai-gateway-to-enhance-agentic-rag-11730eca09f5)).

**DoorDash — hỗ trợ Dasher bằng RAG (blog DoorDash, 2024; không mở được trang gốc, lỗi 403). TỰ BÁO.** [trích] — [DoorDash blog](https://careersatdoordash.com/blog/large-language-modules-based-dasher-support-automation/); [ZenML](https://www.zenml.io/llmops-database/llm-based-dasher-support-automation-with-rag-and-quality-controls)
- Guardrail trực tuyến hai tầng: kiểm semantic similarity rẻ trước, chỉ gọi LLM evaluator đắt hơn cho câu bị gắn cờ. Một guardrail model phức tạp hơn bị bỏ vì chậm và tốn token.
- Kết quả tự báo: hallucination giảm 90%, vấn đề tuân thủ nghiêm trọng giảm 99%. ZenML lưu ý bài không nêu baseline hay phương pháp đo. Một nguồn thứ cấp (Virtasant) quy mức giảm 90% cho tầng tóm tắt, không cho guardrail. Hai nguồn **mâu thuẫn** về nguyên nhân.
- Đánh đổi: độ trễ (sinh, kiểm guardrail, có thể sinh lại). Ca hiếm có vấn đề được chuyển cho nhân viên người. Không có số tỉ lệ giải quyết tổng thể.

**Notion — Q&A và workspace search (case study Braintrust, khoảng 10/2024). VENDOR.** Từ 3 lên 30 vấn đề được triage và sửa mỗi ngày sau khi chuyển từ JSONL chấm tay sang eval tự động và trace production làm ca test. Không định nghĩa "issue". [trích] — [Braintrust tweet](https://x.com/braintrust/status/1844071977339978210); [ZenML](https://www.zenml.io/llmops-database/building-a-scalable-ai-feature-evaluation-system)

**Bài học vận hành khác**
- Barnett: chi phí, độ trễ và chất lượng LLM thay đổi theo từng bản phát hành, nên cần chỉ số chất lượng để cân đánh đổi. Semantic cache giảm chi phí và độ trễ. [toàn văn] — [arXiv 2401.05856](https://arxiv.org/html/2401.05856)

### Inferences
- Hai ca có số "trước/sau" (Uber, DoorDash) chỉ báo phần trăm **tương đối**, không có baseline tuyệt đối. Không thể suy ra mức chất lượng thật hay so giữa hai công ty.
- Ca duy nhất đo độc lập (Magesh) cho thấy khoảng cách giữa lời vendor ("hallucination-free") và đo thật là 17–33%. Đây là lý do định lượng để không nhận số tự báo của vendor như bằng chứng.
- Chỉ số mà các ca thực sự công bố nghiêng về chất lượng (đúng, sai, hallucination, tuân thủ) và kết quả kinh doanh (thời gian giải quyết). Độ trễ chỉ được nhắc như một đánh đổi, không có số.

### Gaps
- **Klarna, Microsoft, khách hàng của Anthropic:** không tìm hoặc không mở được nguồn chính chủ có số đo cụ thể về RAG trong phiên này (giới hạn số lần gọi công cụ). Các con số Klarna lưu hành trên mạng là về trợ lý chăm sóc khách hàng nói chung, chưa được kiểm là RAG.
- **Độ trễ p95, chi phí mỗi truy vấn, tỉ lệ trích dẫn đúng, tỉ lệ từ chối trong production:** không ca nào ở trên công bố số. Riêng tỉ lệ từ chối hay incomplete chỉ có ở Magesh, và đó là nghiên cứu offline.
- Bài "Contextual Retrieval" của Anthropic (09/2024, VENDOR) báo mức giảm tỉ lệ retrieval thất bại (1 − recall@20). Tôi chưa mở trang này trong phiên nên không trích số; người viết báo cáo nên kiểm ở https://www.anthropic.com/news/contextual-retrieval nếu cần.
- Thomson Reuters/CoCounsel: không tìm được bài kỹ thuật chính chủ có số đánh giá; chỉ có kết quả độc lập của Magesh về Westlaw AI-AR và Ask Practical Law AI.

## Q7. Vận hành RAG doanh nghiệp đa tenant: đánh giá theo tenant, giám sát, vòng phản hồi

### Takeaway
Không tìm được case study hay postmortem của công ty có tên nào về đánh giá theo tenant. Nguồn hiện có là hướng dẫn của người hành nghề, đồng thuận ở ba điểm: cắt mọi chỉ số (chất lượng, độ trễ, chi phí) theo tenant vì trung bình che tenant xấu; giữ eval và config theo phiên bản cho từng tenant; chạy phép dò rò rỉ chéo tenant trong CI.

### Cited Findings
- Cắt log và dashboard theo tenant (token LLM, truy vấn vector DB, dung lượng, số lần gọi API); theo dõi độ trễ từng tenant vì "an average hides the tenant having a bad day" (Ý KIẾN, không ghi ngày). [trích] — [apxml: RAG Multi-Tenancy](https://apxml.com/courses/optimizing-rag-for-production/chapter-7-rag-scalability-reliability-maintainability/rag-multi-tenancy-management); [metacto](https://www.metacto.com/blogs/multi-tenant-ai-application-architecture)
- Chất lượng retrieval có thể giảm khi số và cỡ tenant tăng. Tenant nhỏ thấy trước, còn tenant lớn nhất, vốn chiếm phần lớn mọi pool ứng viên toàn cục, lại báo search vẫn ổn. Seed tài liệu đánh dấu riêng cho mỗi tenant và chứng minh chúng không bao giờ xuất hiện ở tenant khác (retrieval, prompt, response, log, export); phép dò này chạy trong CI (Ý KIẾN, VENDOR dịch vụ). [trích] — [MindInventory: Multi-Tenant RAG in SaaS](https://www.mindinventory.com/blog/multi-tenant-rag/)
- Cập nhật model hoặc prompt có thể chỉ đổi kết quả cho một số tenant, nên cần config có phiên bản và eval theo tenant để rollout và rollback. Chạy eval trong pool chung nhưng gắn tag tenant, gắn tenant vào span OpenTelemetry, và lưu kết quả có kiểm soát truy cập theo tenant. Rủi ro: bộ eval dựng từ lỗi production chép nội dung của tenant vào repo và giữ lại cả sau khi tenant rời đi (Ý KIẾN). [trích] — [theneuralbase: Multi-tenant evaluation isolation](https://theneuralbase.com/ragas/learn/advanced/multi-tenant-evaluation-isolation/)
- Thu phản hồi theo tenant (thumbs up/down, "wrong citation") và fine-tune một LoRA adapter của cross-encoder cho từng tenant (thiết kế đề xuất, không phải ca triển khai đã đo). [trích] — [HLD Handbook: Enterprise RAG](https://hld.handbook.academy/curriculum/case-studies/enterprise-rag/)
- Log mọi tài liệu được lấy về kèm tenant ID, và báo động cả khi một truy cập chéo tenant bị chặn: lần chặn đó cho thấy một nhánh code đã mất ngữ cảnh tenant (Ý KIẾN). [trích] — [MindInventory](https://www.mindinventory.com/blog/multi-tenant-rag/); [theneuralbase: Multi-tenant RAG isolation](https://theneuralbase.com/rag-fundamentals/learn/advanced/multi-tenant-rag-isolation/)
- Một tổng quan arXiv (01/2026) so các nền tảng đánh giá và giám sát RAG doanh nghiệp (Galileo, LangSmith, TruLens, UpTrain), nhưng không tập trung vào đa tenant. [trích] — [arXiv 2601.05264](https://arxiv.org/pdf/2601.05264)
- Liên hệ với vòng phản hồi trong các ca có tên: Notion đổ trace production thành ca test (VENDOR); OpenAI khuyên "Log everything" và nuôi lớn bộ eval; Barnett: "RAG systems require continuous calibration". [trích/toàn văn] — [ZenML Notion](https://www.zenml.io/llmops-database/building-a-scalable-ai-feature-evaluation-system); [OpenAI](https://developers.openai.com/api/docs/guides/evaluation-best-practices); [arXiv 2401.05856](https://arxiv.org/html/2401.05856)

### Inferences
- Theo Q2, cỡ mẫu theo tenant thường nhỏ, ví dụ vài chục câu mỗi tenant cho CI ±10–14 điểm. Đánh giá theo tenant vì vậy hợp làm **cổng chặn hồi quy lớn** cộng phép dò rò rỉ (tất định, nhị phân), hơn là để so tinh giữa các cấu hình. So tinh nên làm trên tập gộp, có phân tầng theo tenant và clustered SE theo tenant.
- Golden set dựng từ dữ liệu tenant mang nghĩa vụ dữ liệu (lưu giữ, xoá khi tenant rời đi). Đây là ràng buộc vận hành, không chỉ là chuyện kỹ thuật.

### Gaps
- Không tìm được nguồn chính chủ của công ty có tên (Glean, Microsoft Copilot, Notion, Salesforce…) mô tả đánh giá theo tenant kèm số đo. Mọi phát hiện ở phần này là hướng dẫn của người hành nghề, chưa được kiểm chứng.
