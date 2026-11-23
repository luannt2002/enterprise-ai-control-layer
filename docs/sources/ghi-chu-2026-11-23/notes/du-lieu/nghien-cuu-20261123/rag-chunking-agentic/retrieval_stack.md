# Retrieval stack của "advanced RAG" (không agentic): từng tầng chứa gì, mua được gì

> Ghi chú cho người viết báo cáo. Ngày soát: 23/11/2026. Mỗi dòng có nhãn độ tin:
> **[đã đọc]** = đã mở trang hoặc abstract trong phiên này; **[snippet]** = chỉ thấy qua tóm tắt kết quả tìm kiếm, chưa mở trang gốc; **[nhớ abstract]** = trích abstract theo trí nhớ, chưa mở lại trong phiên (coi là CHƯA ĐO cho tới khi kiểm).
> **[vendor]** = benchmark do chính hãng bán sản phẩm chạy. Ngoài phạm vi: agentic RAG và so sánh chiến lược chunking (researcher khác lo).

## Bản đồ tầng: naive → advanced → modular (khung của Gao et al.) và bằng chứng từng tầng

### Takeaway
Khung Gao et al. chia RAG thành Naive (Retrieve-Read), Advanced (thêm tối ưu trước truy xuất: index + query; sau truy xuất: rerank + nén ngữ cảnh) và Modular (module thay thế/ghép được: Search, RAG-Fusion, Memory, Routing, Predict, Task Adapter). Bằng chứng có kiểm soát mạnh nhất nằm ở tầng parsing/OCR (OHRBench: lỗi OCR lan xuống RAG), tầng hybrid/fusion (BGE-M3, Bruch et al., "Fusion Tax") và tầng ngữ cảnh ("Lost in the Middle", LongLLMLingua); tầng rerank và query transformation có lợi ích **phụ thuộc mạnh vào độ mạnh của retriever tầng đầu**.

### Cited Findings

**Khung thuật ngữ (Gao et al.)**
- Survey "Retrieval-Augmented Generation for Large Language Models: A Survey", Gao Yunfan et al.; v1 18/12/2023, v5 27/03/2024; nền ba phần retrieval, generation, augmentation. [đã đọc] — [arXiv 2312.10997](https://arxiv.org/abs/2312.10997)
- Naive RAG = "Retrieve-Read": làm sạch PDF/HTML/Word/Markdown → text → chunk → vector → vector DB; query mã hoá bằng cùng model, lấy top-K. Nhược điểm được nêu: precision/recall truy xuất kém, ảo giác, output dư thừa/rời rạc, cần nhiều lượt truy xuất cho câu phức tạp, LLM "chép lại" nội dung truy xuất. [đã đọc] — [arXiv 2312.10997 HTML v5](https://arxiv.org/html/2312.10997v5)
- Advanced RAG: pre-retrieval = tối ưu index (độ mịn dữ liệu, cấu trúc index, thêm metadata, alignment, mixed retrieval, sliding window) + tối ưu query (rewriting, transformation, expansion); post-retrieval = rerank (đặt mục liên quan nhất ở **hai mép** prompt) + context compression. [đã đọc] — [arXiv 2312.10997 HTML v5](https://arxiv.org/html/2312.10997v5)
- Modular RAG: module mới Search, RAG-Fusion (multi-query + tìm song song + rerank), Memory, Routing, Predict, Task Adapter; pattern mới Rewrite-Retrieve-Read, Generate-Read, Recite-Read, hybrid retrieval, sub-queries, HyDE, DSP, ITER-RETGEN, FLARE/Self-RAG (hai cái cuối là adaptive, gần agentic). [đã đọc] — [arXiv 2312.10997 HTML v5](https://arxiv.org/html/2312.10997v5)

**Tầng 1 — Parsing / OCR (bảng, layout)**
- OHRBench ("OCR Hinders RAG", Zhang et al., arXiv 12/2024, ICCV 2025): 8.561 ảnh trang từ 1.261 PDF, 8.498 cặp QA, 7 miền; hai loại nhiễu Semantic Noise và Formatting Noise. Kết luận: không công cụ OCR nào "đủ năng lực dựng knowledge base chất lượng cao cho RAG". [snippet] — [arXiv 2412.02592](https://arxiv.org/abs/2412.02592); [bản ICCV](https://openaccess.thecvf.com/content/ICCV2025/papers/Zhang_OCR_Hinders_RAG_Evaluating_the_Cascading_Impact_of_OCR_on_ICCV_2025_paper.pdf)
- OHRBench, số theo công cụ (edit distance / retrieval / generation / end-to-end): Marker 0.28 / 56.6 / 35.9 / 29.5; MinerU 0.24 / 50.1 / 36.7 / 30.0. MinerU có edit distance thấp hơn nhưng retrieval kém hơn ⇒ **edit distance không dự báo được chất lượng RAG**. Tốt nhất là VLM Qwen2.5-VL-72B, end-to-end F1 31.1, vẫn thấp hơn ground truth khoảng 5 điểm (~14%). Tăng Semantic Noise từ nhẹ lên nặng làm hiệu năng của đa số retriever và LLM giảm gần 50%; LLM lớn chịu nhiễu tốt hơn. [snippet] — [arXiv 2412.02592](https://arxiv.org/abs/2412.02592)
- OmniDocBench (CVPR 2025), leaderboard v1.6_full (bản cập nhật 10/04/2026), Overall / Table TEDS: PaddleOCR-VL 0.9B 94.18 / 90.65; MinerU-2.5 (VLM 1.2B) 93.04 / 87.88; dots.ocr 3B 90.77 / 87.18; MinerU-Pipeline 86.47 / 81.88; Mistral OCR 85.66 / 76.78; Marker 78.44 / 65.77. Docling, Unstructured, LlamaParse **không có** trên leaderboard này. [đã đọc] — [OmniDocBench GitHub](https://github.com/opendatalab/OmniDocBench)
- Benchmark độc lập cỡ nhỏ (40 tài liệu, 223 phép thử olmOCR-Bench), tỉ lệ đạt Tables / Overall: Mistral OCR 4 94.3 / 74.9%; Marker 65.7 / 55.2%; Docling 64.3 / 37.7%; LlamaParse 51.4 / 32.7%. Mẫu nhỏ, một tác giả. [snippet] — [ukanwat/ocr4-structure-benchmark](https://github.com/ukanwat/ocr4-structure-benchmark)
- LlamaIndex (hãng làm LlamaParse) chạy ParseBench của chính mình: LlamaParse Agentic Plus 86.69, Mistral OCR 4 68.23, Docling 50.65. **[vendor]** [snippet] — [LlamaIndex](https://www.llamaindex.ai/agents/best-ocr-models-in-2026-accuracy-speed-and-cost-compared)
- Procycons (2025, blog) so Docling / Unstructured / LlamaParse: Docling dùng TableFormer giữ cấu trúc bảng tốt; LlamaParse nhanh nhất, ~6 giây/tài liệu bất kể kích thước. [snippet] — [Procycons](https://procycons.com/en/blogs/pdf-data-extraction-benchmark/)
- InduOCRBench (arXiv 2605.00911, "When Good OCR Is Not Enough"): kiểm giả thuyết "WER hoàn hảo có kéo theo truy xuất tốt không" trên 10 model OCR (PP-StructureV3, MinerU2/2.5, DeepSeek-OCR, PaddleOCR-VL, GPT-4o, Qwen3-VL, Gemini-2.5 Pro…). [snippet, chưa đọc kết quả] — [arXiv 2605.00911](https://arxiv.org/pdf/2605.00911)

**Tầng 2 — Indexing (dense, sparse/BM25, learned sparse, multi-vector/late interaction)**
- BGE-M3 (Chen et al., v1 05/02/2024, v5 12/12/2025): một model cho dense + sparse (lexical weights) + multi-vector (ColBERT-style); >100 ngôn ngữ; input tới 8.192 token. [đã đọc] — [arXiv 2402.03216](https://arxiv.org/abs/2402.03216)
- BGE-M3, MIRACL dev nDCG@10 trung bình (Table 1, v5): BM25 31.9; mDPR 41.8; mContriever 43.1; mE5-large 66.6; E5-mistral-7b 63.4; OpenAI text-embedding-3-large 54.9; M3 Dense 69.2; M3 Sparse 53.9; M3 Multi-vec 70.5; M3 Dense+Sparse 70.4; M3 All 71.5. **Do chính tác giả model chạy.** [đã đọc] — [arXiv 2402.03216v5 HTML](https://arxiv.org/html/2402.03216v5)
- BGE-M3, MLDR (tài liệu dài) nDCG@10: Dense 52.5; Sparse 62.2; All 65.0 ⇒ với văn bản dài, sparse **thắng** dense 9.7 điểm. [đã đọc] — [arXiv 2402.03216v5 HTML](https://arxiv.org/html/2402.03216v5)
- BEIR (Thakur et al., NeurIPS 2021 Datasets & Benchmarks): BM25 là baseline bền; rerank và late-interaction có zero-shot trung bình tốt nhất nhưng tốn tính toán; dense/sparse rẻ hơn nhưng thường kém, khái quát hoá còn nhiều chỗ cải thiện. [đã đọc] — [arXiv 2104.08663](https://arxiv.org/abs/2104.08663)
- Qdrant: multi-stage — lấy nhiều ứng viên bằng biểu diễn rẻ (vd vector MRL ngắn dạng byte, 1000 kết quả) rồi chấm lại bằng biểu diễn đắt (full vector, hoặc ColBERT multi-vector trên 100 ứng viên); đặt `m=0` trong HNSW cho vector chỉ dùng để rescore (không dựng index). [đã đọc] — [Qdrant hybrid queries](https://qdrant.tech/documentation/concepts/hybrid-queries/)

**Tầng 3 — Query transformation** (xem chi tiết ở mục câu hỏi 3)

**Tầng 4 — Hybrid + fusion** (xem câu hỏi 1–2)

**Tầng 5 — Metadata filter / ACL** (xem câu hỏi 5)

**Tầng 6 — Reranking**
- Azure AI Search: semantic ranker chạy **sau** khi RRF trộn xong, điểm `@search.rerankerScore` 0.00–4.00 báo riêng. [đã đọc] — [Azure hybrid ranking, ms.date 09/11/2026](https://learn.microsoft.com/en-us/azure/search/hybrid-search-ranking)
- Anthropic: lấy top-150, rerank (Cohere reranker) xuống top-20; rerank kéo tỉ lệ truy xuất hỏng (1 − recall@20) từ 2.9% xuống 1.9%. **[vendor]** [đã đọc] — [Anthropic Contextual Retrieval, 19/09/2024](https://www.anthropic.com/news/contextual-retrieval)

**Tầng 7 — Context assembly (thứ tự, lost in the middle, nén)**
- "Lost in the Middle" (Liu et al., v1 06/07/2023, TACL): hiệu năng cao nhất khi thông tin liên quan ở đầu hoặc cuối input, giảm đáng kể khi nằm giữa, kể cả với model long-context; tác vụ multi-document QA và key-value retrieval. Abstract không có số. [đã đọc] — [arXiv 2307.03172](https://arxiv.org/abs/2307.03172)
- LongLLMLingua (Jiang et al., ACL 2024): trên NaturalQuestions với GPT-3.5-Turbo tăng tới 21.4% với ~4× ít token hơn; prompt ~10k token nén 2×–6×; latency end-to-end nhanh 1.4×–2.6×; giảm chi phí 94.0% trên LooGLE. [đã đọc] — [arXiv 2310.06839](https://arxiv.org/abs/2310.06839)
- Anthropic: đưa top-20 chunk vào model tốt hơn top-10 hay top-5 trên bộ test của họ. **[vendor]** [đã đọc] — [Anthropic Contextual Retrieval](https://www.anthropic.com/news/contextual-retrieval)

**Tầng 8 — Grounded generation có trích dẫn**
- ALCE (Gao Tianyu et al., EMNLP 2023): benchmark tự động chấm trích dẫn theo fluency, correctness, citation quality (tương quan mạnh với người chấm); trên ELI5, model tốt nhất vẫn **thiếu hỗ trợ trích dẫn đầy đủ 50% số lần**. [đã đọc] — [arXiv 2305.14627](https://arxiv.org/abs/2305.14627)

### Inferences
- Thứ tự ưu tiên đầu tư theo bằng chứng: (1) parsing đúng (lỗi semantic ở đây giảm ~50% về sau, và không tầng nào sau sửa được); (2) hybrid lexical + dense khi corpus có nhiều mã số/thuật ngữ/văn bản dài; (3) rerank; (4) sắp ngữ cảnh/nén. Query transformation là tầng **có rủi ro âm** cao nhất (xem câu 3).
- Chọn parser phải đo trên **nhiệm vụ RAG của chính corpus**, không theo edit distance hay leaderboard parse: OHRBench cho thấy edit distance đảo thứ hạng so với retrieval.
- Leaderboard parse 2026 nghiêng về VLM nhỏ chuyên OCR (PaddleOCR-VL, MinerU-2.5, dots.ocr) hơn Marker/Mistral OCR; Docling chưa có số trên OmniDocBench v1.6 nên không xếp hạng được bằng nguồn độc lập.

### Gaps
- Không mở được số TableFormer gốc của Docling (arXiv 2408.09869) và không có số Unstructured trên benchmark độc lập nào trong phiên này.
- Không có số đo độc lập về chi phí/latency theo trang của từng parser (chỉ có "LlamaParse ~6 s/tài liệu" từ blog).
- Chưa có nguồn đã đọc cho deduplication ngữ cảnh (near-duplicate chunk) và cho "reorder" kiểu LongContextReorder có cải thiện đo được hay không.
- Chưa mở nguồn chính chủ cho API citation có cấu trúc (Anthropic Citations, Cohere grounded generation) — không có số đo.

## Câu hỏi 1 — Hybrid search và reranking cải thiện bao nhiêu so với dense-only? RRF hay weighted fusion?

### Takeaway
Hybrid thường thắng dense-only **trung bình**, nhưng biên độ phụ thuộc vào cân bằng sparse–dense của corpus: với retriever dense mạnh, lợi ích nhỏ (BGE-M3 MIRACL +1.2 nDCG@10 dense→dense+sparse) và tới 13–48% truy vấn bị fusion xếp tài liệu đúng **thấp hơn** retriever tốt hơn trong hai cái ("Fusion Tax", 10/2026). Bằng chứng có kiểm soát (Bruch et al. 2023; Fusion Tax 2026) ủng hộ **convex/weighted combination có tinh chỉnh trên tập đánh giá nhỏ** hơn RRF; RRF là mặc định an toàn khi **không có** tập đánh giá. Rerank cross-encoder mạnh khi tầng đầu yếu, nhưng trên dense mạnh chỉ thêm vài điểm và có dataset bị tụt.

### Cited Findings
**Hybrid vs dense-only**
- BGE-M3 trên MIRACL: Dense 69.2 → Dense+Sparse 70.4 (+1.2) → All (dense+sparse+multi-vec) 71.5 (+2.3); Sparse một mình 53.9; BM25 31.9. **Tác giả model tự chạy.** [đã đọc] — [arXiv 2402.03216v5](https://arxiv.org/html/2402.03216v5)
- BGE-M3 trên MLDR tài liệu dài: Dense 52.5, Sparse 62.2, All 65.0 (+12.5 so dense). [đã đọc] — [arXiv 2402.03216v5](https://arxiv.org/html/2402.03216v5)
- Anthropic (bộ nội bộ: codebase, tiểu thuyết, ArXiv, bài khoa học; embedding Gemini Text 004): 1 − recall@20 = 5.7% (embedding) → 3.7% (contextual embeddings, −35%) → 2.9% (+ contextual BM25, −49%) → 1.9% (+ rerank, −67%). Chi phí ngữ cảnh hoá ~1.02 USD / triệu token tài liệu một lần nhờ prompt caching (Claude 3 Haiku). **[vendor]** [đã đọc] — [Anthropic Contextual Retrieval, 19/09/2024](https://www.anthropic.com/news/contextual-retrieval)
- "The Fusion Tax" (Chauhan & Agarwal, arXiv 22/10/2026, IEEE Access vol. 14): BM25 (Anserini), 5 dense encoder 22M–596M tham số, SPLADE, một cross-encoder, 7 dataset BEIR. Phương pháp tốt nhất là **dense-weighted score interpolation**; dù vậy nó xếp tài liệu đúng thấp hơn thành phần tốt hơn trên 13–48% truy vấn và thấp hơn dense-only trên 8–21% (14–48% và 11–25% khi chọn trọng số bằng leave-one-corpus-out). Thiệt hại chủ yếu do **xếp hạng**, không phải mất recall, và xảy ra nhiều ở truy vấn chỉ một retriever bao phủ. Dưới đánh giá risk-sensitive, downside có ý nghĩa ở 6/7 corpus. Với encoder chính, phương pháp tốt nhất vẫn thắng dense-only **trung bình** ở mọi corpus. Cross-encoder bù được một phần "thuế" nhưng chỉ ở nơi bản thân nó đáng tin. Khuyến nghị: quyết fusion theo cân bằng sparse–dense đo được của corpus đích; "không fuse" là kết quả hợp lệ. [đã đọc] — [arXiv 2610.30612](https://arxiv.org/abs/2610.30612)
- Vespa tutorial hybrid (dataset của tutorial, rerank top-100 ở global-phase): hybrid-rrf NDCG@10 0.3233 vs hybrid-linear-normalize 0.3423. Blog "Embedding Tradeoffs, Quantified": mọi model trong benchmark của họ đều điểm cao hơn với hybrid so với semantic-only. **[vendor]** [snippet] — [Vespa hybrid tutorial](https://docs.vespa.ai/en/learn/tutorials/hybrid-search.html); [Vespa blog](https://blog.vespa.ai/embedding-tradeoffs-quantified/)

**RRF vs weighted/convex**
- Bruch, Gai, Ingber, "An Analysis of Fusion Functions for Hybrid Retrieval" (arXiv 21/10/2022, v2 04/05/2023; DOI 10.1145/3596512): convex combination (CC) **thắng RRF cả in-domain lẫn out-of-domain**; RRF **nhạy với tham số** (trái với các nghiên cứu trước); CC học được không nhạy với lựa chọn normalization; CC chỉ cần **ít mẫu huấn luyện** để chỉnh tham số duy nhất cho miền đích. [đã đọc] — [arXiv 2210.11934](https://arxiv.org/abs/2210.11934)
- Fusion Tax: RRF chịu "thuế" cao hơn ở mọi nơi dense rõ ràng mạnh hơn; RRF chỉ thắng dense-only khi hai retriever cân bằng. [đã đọc] — [arXiv 2610.30612](https://arxiv.org/abs/2610.30612)
- Qdrant docs: dùng weighted RRF nếu có tập eval (chỉnh trên train/validation), DBSF nếu tin điểm thô mà không có eval, RRF là mặc định an toàn; **cảnh báo** không dùng tổ hợp tuyến tính alpha cố định trên điểm dense và BM25 chưa chuẩn hoá. [đã đọc] — [Qdrant hybrid queries](https://qdrant.tech/documentation/concepts/hybrid-queries/)
- OpenSearch docs: RRF hợp với dữ liệu có outlier vì min-max và L2 nhạy với giá trị cực; rank aggregation tránh một outlier làm lệch xếp hạng. [snippet] — [OpenSearch RRF](https://docs.opensearch.org/latest/vector-search/ai-search/hybrid-search/rrf/)
- Azure docs: RRF "hoạt động tốt nhất khi k nhỏ, như 60" (lời docs, không kèm thí nghiệm). [đã đọc] — [Azure hybrid ranking](https://learn.microsoft.com/en-us/azure/search/hybrid-search-ranking)

**Reranking**
- BEIR: rerank (BM25 + cross-encoder) và late-interaction đạt zero-shot trung bình tốt nhất, đổi lại chi phí tính toán cao. [đã đọc] — [arXiv 2104.08663](https://arxiv.org/abs/2104.08663)
- Querit-Reranker (arXiv 2606.19037): trong bảng BEIR nDCG@10, bge-reranker-v2-m3 trung bình ~56.42; Querit-Reranker-A0.4B 59.28, "+5.17 so với retriever tầng đầu" ⇒ tầng đầu ~54.1, bge-reranker-v2-m3 thêm ~+2.3 (phép trừ của search tool, header bảng bị cắt — **cần kiểm**). [snippet] — [arXiv 2606.19037](https://arxiv.org/pdf/2606.19037)
- HAKARI-Bench (arXiv 2606.22778, 551 tác vụ): trên tác vụ đa ngữ query ngắn/doc ngắn bge-reranker-v2-m3 macro 67.4 > dense tốt nhất 65.9; nhưng tính trên mọi tác vụ, cross-encoder đa ngữ cổ điển (bge-reranker-v2-m3 63.07, gte-multilingual-reranker-base 62.97) **hơi dưới** dense tốt nhất. [snippet] — [arXiv 2606.22778](https://arxiv.org/pdf/2606.22778)
- arXiv 2505.19274: rerank kết quả BGE bằng RankT5-3B làm **tụt** điểm trên FEVER, Climate-FEVER, ArguAna, SCIDOCS; tác giả nghi do dữ liệu huấn luyện BGE đã khớp với BEIR (contamination). [snippet] — [arXiv 2505.19274](https://arxiv.org/pdf/2505.19274)
- arXiv 2509.07163: trên retrieval nặng suy luận, BGE-Large 13.7 → 25.3 nDCG@10 khi rerank tuần tự top-100; trên một bộ khác (BGE-Large 49.9) không phương pháp rerank nào cải thiện được. [snippet] — [arXiv 2509.07163](https://arxiv.org/pdf/2509.07163)
- arXiv 2409.15700 (BGE): tương quan dương giữa chất lượng truy xuất ban đầu và hiệu năng sau rerank (rerank top-100 của bge-large-en-v1.5 và E5-Mistral trên BEIR). [snippet] — [arXiv 2409.15700](https://arxiv.org/pdf/2409.15700)
- Một trang tổng hợp ghi "BEIR NDCG@10 uplift +10" cho bge-reranker-v2-m3 không kèm phương pháp — bằng chứng yếu, không dùng. [snippet] — [learn.engineering.vips.edu](https://learn.engineering.vips.edu/ai-models/bge-reranker-v2-m3)

### Inferences
- Khuyến nghị có cơ sở: (a) có tập eval ≥ vài chục truy vấn có nhãn → convex/weighted combination với normalization (min-max đủ), chỉnh 1 tham số; (b) không có eval → RRF (k≈60) làm mặc định, chấp nhận thua CC đã chỉnh; (c) luôn đo **theo từng truy vấn** (tỉ lệ truy vấn bị tụt), không chỉ trung bình, vì "thuế fusion" ẩn trong trung bình.
- Lợi ích hybrid lớn nhất khi tín hiệu lexical mạnh: văn bản dài (MLDR +12.5), mã số/tên riêng/thuật ngữ, ngôn ngữ mà dense yếu. Với dense mạnh trên miền phổ thông, lợi ích ~1–2 nDCG@10.
- Rerank: giá trị phụ thuộc retriever tầng đầu và miền; con số "+10 nDCG" chung chung là marketing. Cần A/B trên corpus thật, và có nhánh nền "không rerank".

### Gaps
- Không mở được bảng đầy đủ của BEIR (số BM25+CE từng dataset) và của Querit/HAKARI để kiểm phép trừ +2.3.
- Không tìm được nghiên cứu độc lập có kiểm soát cho Cohere Rerank (mọi số thấy được đều do Cohere hoặc đối tác chạy) — chưa đo.
- Latency/chi phí rerank (ms trên 100 ứng viên, GPU vs CPU) không có nguồn đã đọc trong phiên.
- LLM reranker (RankGPT, Sun et al. 2023, [arXiv 2304.09542](https://arxiv.org/abs/2304.09542)) — [nhớ abstract]: GPT-4 listwise cạnh tranh/vượt reranker có giám sát trên TREC/BEIR; chưa mở lại để kiểm số.
- "Generated Query Expansion Still Helps Strong Sparse Retrieval" (arXiv 2609.37911) và "Query Expansion Should Be Coordinated: Dense Expands, Sparse Anchors" (arXiv 2608.15851) xuất hiện trong tìm kiếm nhưng chưa đọc.

## Câu hỏi 2 — Tài liệu sản phẩm (Azure, Elastic, Weaviate, Qdrant, Pinecone, Vespa, OpenSearch) làm hybrid và normalization ra sao?

### Takeaway
Hai họ: **rank-based** (RRF: Azure mặc định duy nhất; Elastic `rrf` retriever; Qdrant RRF/weighted RRF; OpenSearch `score-ranker-processor`; Vespa `reciprocal_rank_fusion`) và **score-based có chuẩn hoá** (Weaviate `relativeScoreFusion` mặc định từ v1.24; Elastic `linear` retriever minmax/l2_norm; OpenSearch `normalization-processor` min_max/l2/z_score; Qdrant DBSF μ±3σ; Vespa `normalize_linear`; Pinecone convex combination alpha qua tích vô hướng). Lưu ý hằng số RRF khác nhau giữa hãng (Azure k=60, Qdrant mặc định k=2).

### Cited Findings
- **Azure AI Search** (ms.date 09/11/2026, trang đổi tên "Foundry IQ (Azure AI Search)"): RRF dùng mỗi khi có ≥2 truy vấn song song (hybrid, nhiều vector query); điểm `1/(rank + k)`, k=60; vector weighting là hệ số nhân vào điểm RRF từng danh sách, mặc định 1.0; mặc định trả top 50; `maxTextRecallSize` mặc định 1.000 (phía text); full-text dừng ở 1.000 match; điểm RRF bị chặn trên bởi số truy vấn × ~1/k; semantic ranker (L2) chạy sau RRF, điểm 0–4; có tham số `debug` để tách subscore. [đã đọc] — [Azure hybrid search ranking](https://learn.microsoft.com/en-us/azure/search/hybrid-search-ranking)
- **Elastic**: `linear` retriever có `normalizer` = `minmax` | `l2_norm` | `none` (mặc định `none`), đặt được theo từng sub-retriever kèm `weight`, có `min_score`, `rank_window_size`, và định dạng multi-field (`fields` có boost `^N`) chỉ gom đúng khi normalizer khác `none`. `rrf` retriever có `rank_constant` và `rank_window_size`; lồng được rrf trong linear. Search Labs: `minmax` phổ biến nhất. [snippet] — [Elastic linear retriever](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/retrievers/linear-retriever); [Elastic retrievers](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/retrievers); [Search Labs blog](https://www.elastic.co/search-labs/blog/linear-retriever-hybrid-search)
- **Weaviate**: `alpha` 1 = thuần vector, 0 = thuần keyword; mặc định thực tế "tuỳ client"; fusion `RelativeScore` (mặc định từ v1.24) hoặc `Ranked`; `maxVectorDistance` là ngưỡng duy nhất; BM25 mặc định tokenizer `word` (giữ ký tự chữ-số, lowercase, tách theo khoảng trắng). [đã đọc] — [Weaviate hybrid search](https://docs.weaviate.io/weaviate/search/hybrid)
- **Qdrant**: hybrid qua Query API `prefetch` (v1.10.0, lồng được); `offset` chỉ áp lên query chính nên `limit` của prefetch phải ≥ limit + offset; BM25 cần full-text index trên payload. RRF `1/(k + r_d)` với rank đếm từ 0, **k mặc định 2**, đặt k được từ v1.16.0; weighted RRF từ v1.17.0. DBSF từ v1.11.0: chuẩn hoá theo μ ± 3σ của từng tập kết quả, không cắt về [0,1], một điểm hoặc toàn điểm bằng nhau → 0.5, outlier làm lệch nên tăng `limit` prefetch. Formula query (v1.14.0) cộng decay theo thời gian lên điểm RRF. [đã đọc] — [Qdrant hybrid queries](https://qdrant.tech/documentation/concepts/hybrid-queries/)
- **Pinecone**: một index lưu dense + sparse mỗi record, metric bắt buộc `dotproduct`; client nhân dense với alpha và sparse với (1 − alpha) (`hybrid_score_norm` / `hybrid_convex_scale`) để tích vô hướng thành convex combination; có hướng dẫn "separate indexes". Ví dụ sparse model `pinecone-sparse-english-v0`. [snippet] — [Pinecone single-index hybrid](https://docs.pinecone.io/guides/search/hybrid-search/single-index); [pinecone-text hybrid_convex](https://pinecone-io.github.io/pinecone-text/pinecone_text/hybrid/hybrid_convex.html)
- **Vespa**: global-phase (từ 8.246) chạy trên container với danh sách hit đã gộp từ mọi content node, nên làm được normalization toàn cục: `normalize_linear`, `reciprocal_rank`, `reciprocal_rank_fusion`; đối số phải là một rank-feature hoặc tên function; `rerank-count` quyết bao nhiêu ứng viên được fuse; hai hàm này "gần như miễn phí". [snippet] — [Vespa phased ranking](https://docs.vespa.ai/en/ranking/phased-ranking.html); [Vespa hybrid tutorial](https://docs.vespa.ai/en/learn/tutorials/hybrid-search.html)
- **OpenSearch**: `normalization-processor` (từ 2.10) chuẩn hoá `min_max` (mặc định) | `l2` | `z_score`, gộp `arithmetic_mean` | `geometric_mean` | `harmonic_mean`; trọng số phải cộng bằng 1; `z_score` chỉ đi với `arithmetic_mean`; có `lower_bounds`/`upper_bounds`; `l2` khi tỉ lệ điểm trong một mệnh đề mang thông tin. `score-ranker-processor` RRF (từ 2.19), `rank_constant`, trọng số tuỳ chọn. Amazon OpenSearch Serverless chỉ hỗ trợ min-max và L2. Có `hybrid_score_explanation` để gỡ lỗi. [snippet] — [OpenSearch normalization processor](https://docs.opensearch.org/latest/search-plugins/search-pipelines/normalization-processor/); [OpenSearch RRF](https://docs.opensearch.org/latest/vector-search/ai-search/hybrid-search/rrf/); [OpenSearch hybrid search](https://docs.opensearch.org/latest/vector-search/ai-search/hybrid-search/index/)

### Inferences
- Hằng số RRF không chuyển giữa hệ được: Qdrant k=2 (rank từ 0) dồn trọng lượng vào top rất mạnh so với Azure k=60; ai chuyển cấu hình giữa hai hệ mà giữ "RRF mặc định" sẽ đổi hành vi xếp hạng âm thầm.
- Min-max theo **từng truy vấn** (Elastic, OpenSearch, Weaviate, Vespa) làm điểm top luôn = 1 kể cả khi cả danh sách tệ ⇒ không dùng điểm đã chuẩn hoá làm ngưỡng "có liên quan hay không"; ngưỡng phải đặt trên điểm thô hoặc điểm reranker.
- Sparse model tiếng Anh của Pinecone (`-english-`) và tokenizer `word` của Weaviate tách theo khoảng trắng ⇒ với tiếng Việt, BM25 thành **BM25 theo âm tiết** trừ khi tự tách từ trước khi index (xem câu 4).

### Gaps
- Giá trị mặc định của `rank_constant` trong Elastic RRF retriever không được trang đã thấy xác nhận (nhiều nguồn nói 60) — chưa đo.
- Không đọc được tài liệu chính chủ Pinecone về chi phí read unit của hybrid; không có số latency so sánh giữa các hệ.

## Câu hỏi 3 — Kỹ thuật query transformation nào có bằng chứng có kiểm soát, và khi nào chúng gây hại?

### Takeaway
Có bằng chứng có kiểm soát cho HyDE (zero-shot, thắng Contriever), Query2doc, step-back, Rewrite-Retrieve-Read; nhưng nghiên cứu rộng nhất (Weller et al., EACL 2024) cho thấy mở rộng truy vấn/tài liệu bằng LM **giúp retriever yếu, thường làm hại retriever mạnh** — trừ khi corpus khác hẳn định dạng huấn luyện. Bằng chứng 2026 (snippet) gợi ý giữ trọng số lớn cho truy vấn gốc (α ≥ 0.3) thì không hại với SPLADE-v3.

### Cited Findings
- HyDE (Gao Luyu, Ma, Lin, Callan, 20/12/2022): LLM sinh "tài liệu giả định" (có thể sai chi tiết), encoder contrastive không giám sát (vd Contriever) nhúng nó, dùng vector đó tìm tài liệu thật; "nút cổ chai dense lọc bớt chi tiết sai". Thắng đáng kể Contriever, ngang retriever đã fine-tune; đánh giá trên web search, QA, fact verification và đa ngữ (sw, ko, ja). [đã đọc] — [arXiv 2212.10496](https://arxiv.org/abs/2212.10496)
- Weller et al., "When do Generative Query and Document Expansions Fail?" (arXiv 15/09/2023; Findings EACL 2024, tr. 1987–2003): khuyến nghị "dùng expansion cho model yếu hoặc khi dataset đích khác nhiều về định dạng so với corpus huấn luyện; ngược lại tránh expansion để giữ tín hiệu liên quan rõ". [snippet] — [ACL Anthology 2024.findings-eacl.134](https://aclanthology.org/2024.findings-eacl.134/); [code](https://github.com/orionw/LM-expansions)
- "Generated Query Expansion Still Helps Strong Sparse Retrieval: A Controlled Study with SPLADE-v3" (arXiv 2609.37911): mọi cấu hình với α ≥ 0.3 (tỉ trọng truy vấn gốc) đều thắng baseline; mọi thất bại xảy ra khi truy vấn gốc chỉ được 10–20% trọng số — phản bác một phần Weller et al. [snippet] — [arXiv 2609.37911](https://arxiv.org/html/2609.37911)
- Gao et al. survey xếp Rewrite-Retrieve-Read, sub-queries, HyDE, RAG-Fusion (multi-query + rerank) vào Modular RAG, và query rewriting/transformation/expansion vào pre-retrieval của Advanced RAG. [đã đọc] — [arXiv 2312.10997 HTML v5](https://arxiv.org/html/2312.10997v5)
- Query2doc (Wang et al., 2023) — [nhớ abstract]: sinh pseudo-document bằng LLM ghép vào truy vấn, tăng BM25 3–15% trên MS MARCO / TREC DL không cần fine-tune. — [arXiv 2303.07678](https://arxiv.org/abs/2303.07678)
- Step-Back Prompting (Zheng et al., 2023) — [nhớ abstract]: hỏi câu trừu tượng hơn trước rồi suy luận; PaLM-2L tăng ~7% / 11% trên MMLU Physics / Chemistry, 27% TimeQA, 7% MuSiQue. — [arXiv 2310.06117](https://arxiv.org/abs/2310.06117)
- Rewrite-Retrieve-Read (Ma et al., EMNLP 2023) — [nhớ abstract]: module viết lại truy vấn huấn luyện bằng RL theo phản hồi của reader LLM. — [arXiv 2305.14283](https://arxiv.org/abs/2305.14283)

### Inferences
- Thiết kế an toàn: dùng biến đổi truy vấn **cộng thêm**, không thay thế — luôn giữ truy vấn gốc làm một nhánh retrieval (hoặc trọng số ≥ ~0.3) rồi fuse; như vậy bản sinh lỗi chỉ thêm ứng viên chứ không đánh mất tín hiệu gốc.
- HyDE/Query2doc gây hại khi LLM không biết miền (tài liệu nội bộ, luật Việt Nam mới): tài liệu giả định kéo vector về kiến thức phổ thông sai; và mỗi kỹ thuật thêm ít nhất một lượt gọi LLM vào đường găng latency.
- Viết lại theo lịch sử chat (giải đại từ, ellipsis) là bắt buộc về chức năng cho hội thoại nhiều lượt, khác loại với expansion; nhưng không tìm được số đo trong phiên này (xem Gaps).

### Gaps
- Chưa có nguồn đã đọc về conversational query rewriting (TREC CAsT/iKAT, CANARD) và số đo gain/hại.
- Chưa có bằng chứng có kiểm soát về multi-query/RAG-Fusion ngoài mô tả trong survey; không có số latency/chi phí đo được cho từng kỹ thuật.
- Query decomposition (least-to-most, sub-question) ở dạng không agentic: chưa thu thập bằng chứng.
- Ba dòng [nhớ abstract] ở trên cần mở lại abstract để chuyển thành [đã đọc].

## Câu hỏi 4 — Xây RAG đa ngữ / tiếng Việt thế nào?

### Takeaway
Với tiếng Việt, **fine-tune theo miền** là đòn bẩy lớn nhất (luật TVPL: BGE-M3 32.7 → ColBERT fine-tune 74.6 MRR@10), nhưng model fine-tune hẹp có thể **kém hơn BGE-M3 gốc ngoài miền** (Zalo QA 19: 76.7 vs 72.4). BGE-M3 là nền đa ngữ mạnh; hybrid của nó gần như không thêm gì trên Vietnamese MKQA (Recall@100 76.6 → 76.9). BM25 tiếng Việt chạy được nhưng cần tách từ và chuẩn hoá Unicode/dấu; chưa tìm được ablation đo tác động tách từ lên BM25 trên benchmark luật.

### Cited Findings
**Embedding model và benchmark**
- BGE-M3, MKQA tiếng Việt (vi), Recall@100: BM25 46.6; mDPR 63.4; mContriever 70.9; mE5-large 75.4; E5-mistral-7b 70.9; OpenAI-3 71.1; M3 Dense 76.6; M3 Sparse 51.8; M3 Multi-vec 76.7; M3 Dense+Sparse 76.8; M3 All 76.9. [đã đọc] — [arXiv 2402.03216v5](https://arxiv.org/html/2402.03216v5)
- Pham Tien Son et al. (BKAI, ĐH Bách khoa Hà Nội), "Improving Vietnamese Legal Document Retrieval using Synthetic Data" (arXiv 01/12/2024). MRR@10 (%) — TVPL / Legal Zalo 21 / Zalo QA 19 (ngoài miền):
  - BM25: 21.60 / 51.53 / 45.33
  - vietnamese-sbert: 48.93 / 46.31 / 48.93 (dòng Zalo QA 19 trùng y dòng TVPL — có thể lỗi chép trong bài)
  - vietnamese-bi-encoder: 48.38 / 80.69 / 68.15
  - mE5-base: 19.39 / 59.72 / 72.76
  - BGE-M3: 32.68 / 64.43 / **76.69**
  - Bi-encoder fine-tune: 70.37 / 79.31 / 69.57
  - ColBERT fine-tune: 73.90 / **84.15** / 70.34
  - CoT-MAE ColBERT: **74.61** / 84.08 / 72.38
  Baseline đều dùng nguyên bản, không fine-tune; dữ liệu fine-tune gồm MS-MARCO, SQuAD 2.0 (dịch), 80% train Legal Zalo 21, TVPL; hard negative đào bằng BGE-M3; văn bản tách từ bằng Underthesea lúc pre-training. [đã đọc] — [arXiv 2412.00657](https://arxiv.org/html/2412.00657)
- AITeamVN/Vietnamese_Embedding: fine-tune từ BGE-M3 trên ~300.000 bộ ba (query, positive, negative), max 2048 token, 1024 chiều, dot product, Apache 2.0. Trên Legal Zalo 2021 theo đánh giá của họ: BGE-M3 gốc Acc@1 0.5682, MRR@10 0.6822; v1 MRR@10 0.8181 (Acc@1 72.74% — số từ trang tổng hợp PromptLayer); v2 Acc@1 0.7262, MRR@10 0.8149. **Tự báo cáo**, split có thể khác bài BKAI nên không so trực tiếp. [snippet] — [HF AITeamVN/Vietnamese_Embedding](https://huggingface.co/AITeamVN/Vietnamese_Embedding); [HF Vietnamese_Embedding_v2](https://huggingface.co/AITeamVN/Vietnamese_Embedding_v2); [PromptLayer](https://www.promptlayer.com/models/vietnameseembedding/)
- hiieu/halong_embedding dựa trên multilingual-e5-base; một dự án fine-tune nó cho luật bằng Matryoshka Loss + Multiple Negatives Ranking Loss trên Zalo AI 2021 + Legal Conversation v2. [snippet] — [trungmac07/VN_Law_Embedding](https://github.com/trungmac07/VN_Law_Embedding)
- VN-MTEB (Pham Loc et al., arXiv 2507.21500; Findings EACL 2026): 41 dataset, 6 loại tác vụ, phần lớn **dịch máy** từ MTEB bằng LLM (Aya của Cohere); model dùng Rotary Positional Embedding lớn hơn thắng model Absolute PE. Một tóm tắt bên thứ ba (alphaXiv) ghi điểm: Vietnamese-Embedding 63.34%, Vietnamese-bi-encoder 54.89%, Vietnamese SimCSE có giám sát 50.59%. [snippet] — [ACL Anthology 2026.findings-eacl.86](https://aclanthology.org/2026.findings-eacl.86/); [alphaXiv](https://www.alphaxiv.org/fr/abs/2507.21500); [dataset HF GreenNode](https://huggingface.co/collections/GreenNode/vn-mteb-68871433f0f7573b8e1a6686)
- NAACL 2025 short: fine-tune BGE-M3 cho truy xuất luật chéo ngữ Việt–Anh (dữ liệu ZaloLegal2021, hard negative từ BGE-M3); chế độ có rerank luôn thắng dense một mình. [snippet] — [ACL Anthology 2025.naacl-short.12](https://aclanthology.org/2025.naacl-short.12.pdf)
- Một hệ thống thi UIT Data Science Challenge 2026: BM25 + ba dense encoder (Vietnamese Embedding v2, BGE-M3 fine-tune, F2LLM LoRA) rồi rerank bằng BGE-Reranker-v2-M3 fine-tune — mô tả kiến trúc, không phải nghiên cứu có kiểm soát. [snippet] — [Soraishiro/Vietnamese-Legal-Information-Retrieval](https://github.com/Soraishiro/Vietnamese-Legal-Information-Retrieval)

**Tách từ cho BM25**
- Tiếng Việt viết từ ghép thành nhiều âm tiết cách nhau khoảng trắng; tách từ nối lại ("học sinh" → "học_sinh"). Pyvi: nhanh, chính xác vừa; Underthesea: cân bằng chính xác/tốc độ. [snippet] — [BlueCat215/RAG-For-Vietnamese-Documents](https://github.com/BlueCat215/RAG-For-Vietnamese-Documents)
- Bẫy miền luật: Underthesea cắt số hiệu văn bản "59/2020/QH14" thành nhiều mảnh; một repo tách tham chiếu luật (Điều/Khoản/Điểm/Chương, số hiệu) ra trước, chuẩn hoá NFC, lowercase, chuẩn hoá vị trí dấu thanh, rồi mới tách từ. [snippet] — [vietnamese-legal-rag PR #25](https://github.com/Banh-Van-Hiep/vietnamese-legal-rag/pull/25)
- Một benchmark nhỏ 119 câu: Underthesea 74.23%, Pyvi 71.37% độ chính xác tách từ (mẫu rất nhỏ). [snippet] — [Janehuynh1411/vietnamese-word-seg](https://github.com/Janehuynh1411/vietnamese-word-seg)
- arXiv 2507.14619 (truy xuất luật tiếng Việt, semi-hard negative): chạy Pyvi trên train và corpus, cho rằng giúp bi-encoder/cross-encoder — không có ablation số. [snippet] — [arXiv 2507.14619](https://arxiv.org/pdf/2507.14619)
- BM25 theo âm tiết trên UIT-ViQuAD 2.0 (không phải luật) đạt ~0.90 recall@10; phép thử có tách từ ghi là "bước tiếp theo", chưa chạy. [snippet] — [vi-rag-agent PR #5](https://github.com/itsmarcusduong/vi-rag-agent/pull/5)
- VnCoreNLP (RDRSegmenter) là toolkit NLP tiếng Việt có tách từ; bộ VLQA dùng Underthesea hoặc VnCoreNLP. [snippet] — [VnCoreNLP](https://www.researchgate.net/publication/325449322_VnCoreNLP_A_Vietnamese_Natural_Language_Processing_Toolkit)

### Inferences
- Trên Legal Zalo 21, BM25 (51.5) **không thua xa** BGE-M3 gốc (64.4) và mạnh hơn vietnamese-sbert (46.3) ⇒ trong luật tiếng Việt, tín hiệu lexical (số hiệu, thuật ngữ cố định) có giá trị; đây là điều kiện "sparse–dense cân bằng" mà Fusion Tax nói fusion có lợi nhất. Nhưng chưa có phép đo hybrid trực tiếp trên bộ này trong nguồn đã đọc.
- vietnamese-bi-encoder (BKAI) đạt 80.69 trên Legal Zalo 21 nhưng chỉ 48.38 trên TVPL: dấu hiệu nó đã học dữ liệu kiểu Zalo Legal (cùng nhóm tác giả; cần kiểm model card trước khi coi là "zero-shot").
- Fine-tune hẹp đánh đổi khái quát: ColBERT fine-tune thắng 20–40 điểm trong miền nhưng thua BGE-M3 gốc 4–6 điểm ngoài miền (Zalo QA 19). Với RAG đa miền, giữ BGE-M3 gốc làm một nhánh hoặc trộn dữ liệu fine-tune rộng.
- Tách từ phải giữ nguyên số hiệu văn bản và dùng **cùng** pipeline cho index và truy vấn (NFC, dấu thanh); vector store có tokenizer theo khoảng trắng (Weaviate `word`, Qdrant full-text) cần nhận text đã tách sẵn.

### Gaps
- Không có ablation công bố đo BM25 âm tiết vs Pyvi vs Underthesea vs VnCoreNLP trên Zalo Legal / ALQAC / BKAI Legal — CHƯA ĐO; cần tự chạy.
- Chưa thu thập kết quả ALQAC (Automated Legal Question Answering Competition) và leaderboard gốc của Zalo AI 2021 legal text retrieval.
- Chưa đọc model card bkai-foundation-models/vietnamese-bi-encoder để xác nhận dữ liệu huấn luyện; số VN-MTEB chỉ có qua tóm tắt bên thứ ba.
- Không có số đo độc lập cho reranker tiếng Việt (vd AITeamVN reranker, bge-reranker-v2-m3 trên luật Việt).

## Câu hỏi 5 — Multi-tenant RAG: cô lập tenant và ACL mức tài liệu trong vector store; bẫy rò rỉ đã biết

### Takeaway
Các hãng hội tụ về **một cấu trúc chung được địa chỉ hoá theo tenant** cho số tenant lớn (Qdrant payload partition + `is_tenant`, Weaviate một shard/tenant, Pinecone namespace/tenant, Milvus partition key), và shard/index riêng cho tenant lớn hoặc khi cần ranh giới bảo mật mạnh. Bẫy chính: một đường code quên filter, tenant ID lấy từ client thay vì token đã xác thực, thống kê BM25/IDF dùng chung giữa tenant, và coi namespace là ranh giới bảo mật trong khi khoá API có quyền cả index. OWASP xếp đây là LLM08:2025.

### Cited Findings
- OWASP Top 10 for LLM Applications 2025, **LLM08:2025 Vector and Embedding Weaknesses**: ví dụ lỗ hổng gồm truy cập trái phép/rò dữ liệu, rò chéo ngữ cảnh trong vector DB multi-tenant, embedding inversion (khôi phục đáng kể thông tin gốc từ embedding), data poisoning, behavior alteration. Giảm thiểu: vector store "permission-aware" phân vùng logic và quyền chặt giữa nhóm người dùng; xác thực nguồn; gắn nhãn phân loại dữ liệu; log bất biến cho truy xuất. Kịch bản 2: embedding của nhóm này được truy xuất cho truy vấn của nhóm khác trong DB dùng chung. Kịch bản 1: CV chứa chữ ẩn "Ignore all previous instructions…" đầu độc hệ sàng lọc. [đã đọc] — [OWASP LLM08:2025](https://genai.owasp.org/llmrisk/llm082025-vector-and-embedding-weaknesses/)
- **Qdrant**: mặc định khuyên một collection, cô lập bằng payload (`group_id`) + filter trong **mọi** truy vấn; "collection riêng cho từng tenant hiếm khi là cách hiệu quả" (Qdrant Cloud mặc định tối đa 1.000 collection). Keyword index `is_tenant: true` (v1.11.0) xếp dữ liệu tenant liền nhau; `payload_m` (vd 16) + `m: 0` để dựng HNSW theo tenant, truy vấn toàn cục không filter sẽ chậm. User-defined sharding (v1.7.0) cho tenant lớn; tiered multitenancy (v1.16.0) đẩy tenant lớn từ shard `default` sang shard riêng, ngưỡng ~20.000 điểm, ≤ ~1.000 shard riêng/cluster. Tham số `idf` (v1.19.0) giới hạn thống kê BM25/IDF trong một tenant; **mặc định thống kê IDF dùng chung giữa tenant**; filter khớp rỗng thì mọi term cùng trọng số và tắt length normalization. Strict mode trên Cloud chặn filter trên field chưa index. Trang không nêu rủi ro rò rỉ cụ thể; cô lập phụ thuộc vào việc mọi request mang filter tenant hoặc shard key. [đã đọc] — [Qdrant multitenancy](https://qdrant.tech/documentation/guides/multiple-partitions/)
- **Weaviate**: multi-tenancy tắt mặc định, bật bằng `multiTenancyConfig`; mỗi tenant một shard và vector index riêng; mọi truy vấn Get/Aggregate phải mang tên tenant; xoá tenant nhanh, không ảnh hưởng tenant khác; ~50.000+ shard active/node (≈20 node cho 1 triệu tenant active). [snippet] — [Weaviate multi-tenancy ops](https://docs.weaviate.io/weaviate/manage-collections/multi-tenancy); [Weaviate blog kiến trúc](https://weaviate.io/blog/weaviate-multi-tenancy-architecture-explained)
- **Pinecone**: khuyến nghị một namespace/tenant; truy vấn namespace 1 GB tốn 1 read unit, còn namespace chung 100 GB + metadata filter tốn 100 RU (theo tóm tắt). Một hướng dẫn hardening bên thứ ba: namespace là phân vùng logic trong một index, **không phải ranh giới bảo mật** — khoá API có quyền index đọc được mọi namespace; khi cần bảo mật nên index riêng + khoá riêng mỗi tenant. [snippet, chưa mở docs Pinecone] — [securetom hardening](https://securetom.com/blog/vector-database-hardening-pinecone-pgvector-guide); [vertexfrontier](https://vertexfrontier.com/multitenant-vector-database-isolation/)
- **Milvus**: cô lập ở mức database, collection, partition hoặc partition key; partition key là tối ưu tìm kiếm (hash field, filter chọn partition); rủi ro: rò rỉ từ bất kỳ đường code nào bỏ qua filter, vd hybrid search hay batch search. [snippet] — [Milvus multitenancy](https://milvus.io/ai-quick-reference/how-do-i-handle-multitenancy-in-semantic-search-applications); [vertexfrontier](https://vertexfrontier.com/multitenant-vector-database-isolation/)
- Khuyến nghị chung (bên thứ ba): backend lấy danh tính tenant từ token đã xác thực, không tin tenant context client gửi. [snippet] — [vertexfrontier](https://vertexfrontier.com/multitenant-vector-database-isolation/)

### Inferences
- Lớp ép filter phải nằm ở **một chỗ duy nhất phía server** (wrapper/repository bọc mọi lời gọi search, kể cả prefetch con của hybrid, batch, rerank, recommend, scroll/export), có test âm tính: truy vấn của tenant A với nội dung chỉ tenant B có phải trả 0 kết quả. Hybrid làm số nhánh truy vấn tăng ⇒ số chỗ có thể quên filter tăng (Qdrant: filter đặt trong từng `prefetch`; Milvus: hybrid search được nêu đích danh là đường rò).
- ACL mức tài liệu nên là **pre-filter/in-filter** trong ANN (payload filter), không post-filter sau top-k: post-filter vừa làm hụt kết quả vừa để chunk trái phép đi qua reranker/LLM/log trung gian.
- Thống kê dùng chung (IDF của BM25 trong Qdrant mặc định) là rò rỉ **thống kê** giữa tenant và làm lệch xếp hạng; dùng `idf` theo tenant hoặc tách collection khi tenant lớn.
- Embedding inversion (OWASP) nghĩa là vector và snapshot/backup phải được bảo vệ như bản rõ; cache truy vấn/semantic cache phải khoá theo tenant + phiên bản ACL.

### Gaps
- Chưa đọc tài liệu chính chủ về security trimming / document-level security của Azure AI Search, Elastic DLS, OpenSearch FGAC, và docs multitenancy chính chủ của Pinecone.
- Không tìm được sự cố rò rỉ chéo tenant công khai có hậu kiểm (postmortem) trong vector store — chưa có bằng chứng thực địa.
- Chưa có nguồn về độ trễ đồng bộ ACL (thu hồi quyền ở hệ gốc → cập nhật payload trong vector store) và cách đo nó.
