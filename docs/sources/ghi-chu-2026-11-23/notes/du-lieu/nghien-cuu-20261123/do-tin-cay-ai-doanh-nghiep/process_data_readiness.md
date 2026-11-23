# Phase zero của AI doanh nghiệp: chuẩn hoá quy trình và độ sẵn sàng của dữ liệu tri thức

Cách đọc nhãn (phiên nghiên cứu ngày 23/11/2026):
- **[read in full]** nghĩa là trang đã được tải về và đọc qua công cụ fetch. Công cụ này tóm tắt trang bằng một model nhỏ, nên câu trích "nguyên văn" là do nó trích ra, không phải do tôi đối chiếu từng chữ. Trang dài trên 100k ký tự chỉ được đọc tới ký tự 100.000; chỗ nào bị cắt như vậy đều ghi rõ.
- **[read: abstract+intro]** nghĩa là tôi tự trích văn bản PDF bằng `pdftotext` và chỉ đọc phần tóm tắt và phần mở đầu.
- **[search snippet only]** nghĩa là thông tin chỉ đến từ đoạn tóm tắt của kết quả tìm kiếm, chưa mở nguồn gốc ra đọc.
- Loại bằng chứng: **CONTROLLED** là thí nghiệm có đối chứng hoặc benchmark. **CASE** là báo cáo triển khai thật của chính công ty đó, có số. **VENDOR** là lời tự nhận của nhà cung cấp. **OPINION** là hướng dẫn, quan điểm hoặc khung khuyến nghị. **LEGAL** là phán quyết.
- Không bàn tới: calibration của model, tính tất định của output, thuật toán chunking hay retrieval. Các phần này có nghiên cứu viên khác lo.

## 1. Chọn việc: chỗ nào LLM tạo giá trị, chỗ nào nên dùng code tất định (rule, SQL)

### Takeaway
Cả ba nguồn hướng dẫn chính (Anthropic, OpenAI, Google) đều mặc định chọn giải pháp đơn giản hoặc tất định trước. Chỉ dùng LLM hoặc agent khi việc cần phán đoán trên dữ liệu phi cấu trúc, hoặc khi bộ luật đã quá khó bảo trì. Sự cố thật thường xảy ra khi để model sinh tự do nội dung chính sách mà doanh nghiệp vốn đã có bản chuẩn (Air Canada, Cursor). Ở pháp lý, cấu trúc tất định (lọc theo ngày hiệu lực) nâng độ chính xác từ khoảng 3% lên khoảng 98%; model lớn hơn không làm được điều đó.

### Cited Findings
- [OPINION][read in full] Anthropic, "Building effective agents" (Erik S., Barry Zhang, 19/12/2024):
  - Khuyến nghị gốc: "we recommend finding the simplest solution possible, and only increasing complexity when needed… This might mean not building agentic systems at all."
  - Về đánh đổi: "Agentic systems often trade latency and cost for better task performance"; "workflows offer predictability and consistency for well-defined tasks".
  - Về mức tối thiểu: "For many applications, however, optimizing single LLM calls with retrieval and in-context examples is usually enough."
  - Nguồn: [Anthropic](https://www.anthropic.com/engineering/building-effective-agents).
- [OPINION][search snippet only] OpenAI, "A practical guide to building agents" (2025, chưa xác minh tháng; PDF khoảng 34 trang):
  - Agent hợp với ba loại workflow mà cách làm tất định và dựa trên rule không theo kịp: (1) quyết định phức tạp, ví dụ duyệt hoàn tiền có nhiều ngoại lệ; (2) bộ rule khó bảo trì, ví dụ vendor security review; (3) phụ thuộc nhiều vào dữ liệu phi cấu trúc.
  - Câu chốt: "Before committing to building an agent, validate that your use case can meet these criteria clearly. Otherwise, a deterministic solution may suffice."
  - Guardrail cũng khuyên dùng biện pháp tất định như blocklist, regex, giới hạn độ dài.
  - Nguồn: [OpenAI](https://openai.com/business/guides-and-resources/a-practical-guide-to-building-ai-agents/), [PDF](https://cdn.openai.com/business-guides-and-resources/a-practical-guide-to-building-agents.pdf).
- [OPINION][read in full] Google, "Rules of ML" (Martin Zinkevich; trang không ghi ngày cập nhật):
  - Rule #1 "Don't be afraid to launch a product without machine learning… If machine learning is not absolutely required for your product, don't use it until you have data."
  - Ước lượng của tác giả: "If you think that machine learning will give you a 100% boost, then a heuristic will get you 50% of the way there."
  - Rule #2 "First, design and implement metrics", tức là đo hệ hiện tại trước khi đưa ML vào.
  - Rule #3 "A complex heuristic is unmaintainable", nghĩa là chỉ chuyển sang ML khi đã có dữ liệu.
  - Nguồn: [Google Developers](https://developers.google.com/machine-learning/guides/rules-of-ml).
- [LEGAL][search snippet only] Moffatt v. Air Canada, 2024 BCCRT 149 (14/02/2024):
  - Diễn biến: chatbot trên website nói khách được xin giá vé tang lễ (bereavement fare) hồi tố trong 90 ngày. Điều này trái với chính trang chính sách "Bereavement travel" của hãng.
  - Phán quyết: tribunal bác lập luận chatbot là "separate legal entity". Hãng chịu trách nhiệm về mọi thông tin trên website, dù đến từ trang tĩnh hay chatbot, và phải bồi thường CA$812,02 vì negligent misrepresentation.
  - Đại diện hãng nói đã "noted the issue so it could update the chatbot".
  - Nguồn: [ABA Business Law Today, 02/2024](https://www.americanbar.org/groups/business_law/resources/business-law-today/2024-february/bc-tribunal-confirms-companies-remain-liable-information-provided-ai-chatbot/), [bản quyết định PDF](https://loyaltylobby.com/wp-content/uploads/2024/02/Air-Canada-Tribunal-2024bccrt149.pdf).
- [CASE/incident][search snippet only] Cursor (Anysphere), tháng 4/2025:
  - Bot hỗ trợ ký tên "Sam" trả lời rằng việc người dùng bị đăng xuất là "expected behavior" theo chính sách mới "một thiết bị mỗi subscription". Chính sách này không tồn tại; nguyên nhân thật là bug.
  - Người dùng huỷ subscription. Cursor xác nhận "incorrect response from a front-line AI support bot" và hứa gắn nhãn cho câu trả lời có AI hỗ trợ.
  - Nguồn: [AI Incident Database #1039 (19/04/2025)](https://incidentdatabase.ai/cite/1039/). Bài gốc là Ars Technica 17/04/2025 và The Register 18/04/2025; cả hai chưa mở ra đọc.
- [CONTROLLED][read in full] "Temporal Misgrounding in Legal RAG" (Cymbler, Guez – Talia; Fabre – Databricks; arXiv 2608.09393, 10/08/2026). Benchmark gồm 209 câu hỏi về luật thuế Pháp, chạy trên 11 model:
  - LLM không retrieval đạt 3,0%; static RAG trên corpus chỉ có bản hiện hành đạt 2,7% (truy đúng bản có hiệu lực theo ngày: 0%).
  - RAG có version và lọc theo ngày đạt 98,3% khi chạy end-to-end và 99,1% khi dùng oracle.
  - Kết luận của tác giả: temporal grounding "requires structural changes to retrieval (version indexing, date-conditioning), not bigger models".
  - Tác giả cũng khuyên chấm bằng regex hoặc so số học thay vì dùng LLM-judge, vì "an LLM judge would inherit the temporal bias it is meant to score".
  - Hạn chế: điểm thấp của điều kiện B một phần là do cách dựng đề (câu hỏi được lọc để bản hiện hành không chứa đáp án); retriever là đồ độc quyền.
  - Nguồn: [arXiv](https://arxiv.org/html/2608.09393v1).
- [OPINION/research][search snippet only] SAT-Graph RAG (arXiv 2505.00039, 05/2025) có tiêu đề "A Structural, Temporal, and Deterministic Approach" cho văn bản quy phạm. Mỗi lần sửa đổi một thành phần vào một ngày cụ thể sẽ tạo ra một Temporal Version mới. Nguồn: [arXiv](https://arxiv.org/html/2505.00039v5).

### Inferences
- Ranh giới thực dụng rút ra từ các nguồn trên: phần nào đã có câu trả lời chuẩn và tất định (giá, chính sách, điều kiện hoàn tiền, phiên bản luật áp dụng theo ngày) thì nên do code, SQL hoặc lookup trả lời, hoặc ít nhất là lọc tất định trước khi đưa cho LLM. LLM nên làm phần hiểu câu hỏi và diễn đạt câu trả lời.
- Air Canada và Cursor không phải lỗi "model kém". Trong cả hai vụ, hệ cho model tự phát biểu chính sách thay vì trích từ nguồn chuẩn. Đó là lỗi chọn ranh giới việc ở phase zero.
- Rule #2 của Google (đo hệ hiện tại trước) tương ứng với việc phải có golden set và baseline trước khi thêm AI. Uber cũng làm như vậy (xem mục 2).

### Gaps
- Không tìm thấy nghiên cứu có đối chứng nào so sánh trực tiếp "LLM với rule engine cho cùng một quyết định nghiệp vụ" về tỉ lệ lỗi, chi phí và độ trễ trong doanh nghiệp.
- Chưa xác minh trong phiên này: các vụ thường được nhắc như Klarna thuê lại nhân viên CSKH năm 2025, chatbot MyCity của NYC (2024) tư vấn sai luật, bot đại lý Chevrolet "bán Tahoe giá 1 USD" (2023). Không đưa vào phần bằng chứng.
- Chưa xác định ngày chính xác của bản hướng dẫn OpenAI, cũng như năm gốc của Rules of ML (thường được biết là khoảng 2016–2017, nhưng chưa kiểm).

## 2. Chất lượng dữ liệu tác động thế nào lên RAG và trợ lý AI

### Takeaway
Có bằng chứng có đối chứng rằng chỉ riêng việc tài liệu lỗi thời nằm trong ngữ cảnh đã làm độ chính xác giảm ít nhất 20% (HOH, ACL 2025). Bằng chứng tài liệu lỗi thời "lật" câu trả lời vốn đúng là 17–91% (Stale-Document Poisoning, 2026). Nhiễu OCR ở mức nặng làm hiệu năng giảm gần 50% (OHRBench, ICCV 2025). Ở các ca triển khai thật (Uber, LinkedIn, Intercom), phần lớn mức cải thiện đến từ việc sửa nguồn nội dung, cấu trúc và metadata, không phải từ việc đổi model. Kiểu hỏng nguy hiểm nhất là hỏng âm thầm: model trả lời tự tin và trích dẫn có thật, nhưng sai.

### Cited Findings
- [CONTROLLED][read: abstract+intro] HOH (Ouyang và cs., USTC; ACL 2025, tập 1, tr. 6036–6063, 27/07–01/08/2025):
  - Benchmark gồm 96.124 cặp QA và 219.463 tài liệu, dựng từ diff các snapshot Wikipedia.
  - Kết quả 1: "even when current information is successfully retrieved, the mere presence of outdated information in the context leads to at least 20% performance drop in mainstream LLMs, with some models performing worse than random guessing (-2.77%)".
  - Kết quả 2: khi không retrieve được gì, model biết nói "Unknown"/"Unsure"; gặp thông tin lỗi thời thì chúng "become highly prone to generating confident but incorrect responses".
  - Nguồn: [ACL Anthology](https://aclanthology.org/2025.acl-long.301.pdf).
- [CONTROLLED][read in full, 0–100k/105k ký tự] Stale-Document Poisoning (Ahmed, Galke Poech, Röttger – Univ. of Southern Denmark; arXiv 2609.31342, 09/2026):
  - Tỉ lệ bị lật: bằng chứng lỗi thời lật 30% câu trả lời của Llama và 37% của Qwen vốn đúng khi không có retrieval. Khi có lệnh "follow the evidence", tỉ lệ tăng lên 66% và 75%. Qua 4 model mở và 4 lĩnh vực, poisoning dao động 17–91%.
  - Nhóm đối chứng: bằng chứng cập nhật tương ứng được làm theo trong 97–100% số lượt.
  - Ghi chú quan trọng của tác giả: "models can label evidence as superseded and still follow it". Nghĩa là model nhận ra tài liệu đã bị thay thế mà vẫn làm theo nó.
  - Nguồn: [arXiv](https://arxiv.org/html/2609.31342v1).
- [CONTROLLED][read in full, 0–100k/104k ký tự] OHRBench, "OCR Hinders RAG" (Zhang và cs.; arXiv 2412.02592, v1 12/2024, v4 08/2025; ICCV 2025):
  - Quy mô: 8.561 ảnh tài liệu, 7 lĩnh vực, 8.498 cặp QA.
  - Khoảng cách với ground truth: giải pháp OCR tốt nhất vẫn kém dữ liệu cấu trúc ground-truth "a performance gap of 14% at least". Qwen2.5-VL-72B đạt F1 31,1 so với 36,1 của ground truth.
  - Semantic noise: từ mức nhẹ lên mức nặng (tỉ lệ > 0,6), hiệu năng giảm "nearly a 50%" ở hầu hết retriever và LLM.
  - Formatting noise: chủ yếu hại câu hỏi về bảng, công thức, biểu đồ; mất tối đa 12,7% ở retrieval (BGE-M3) và 9,1% ở generation (Llama3.1-8B).
  - Kết luận của tác giả: không giải pháp OCR nào "competent for constructing high-quality knowledge bases for RAG systems".
  - Nguồn: [arXiv HTML v4](https://arxiv.org/html/2412.02592v4), [abstract](https://arxiv.org/abs/2412.02592).
- [CASE][read in full] Uber Genie, "Enhanced Agentic-RAG" (Chakraborty, Settles, Raghavendra; 29/05/2025):
  - Bối cảnh: hơn 40 tài liệu chính sách bảo mật và quyền riêng tư ở dạng PDF.
  - Vấn đề: "existing PDF loaders often fail to correctly capture structured text and formatting". Họ đã thử PdfPlumber, PyMuPDF, LlamaParse. Bảng lồng nhiều trang bị vỡ thành các ô rời.
  - Cách sửa nguồn: chuyển sang Google Docs và trích HTML bằng loader riêng. Bảng được LLM đổi sang markdown và gắn metadata để giữ nguyên khi chunk. Thêm summary cho từng tài liệu và FAQ, keyword cho từng chunk. Song song, họ thêm agent tiền xử lý (query optimizer, source identifier).
  - Cách đo: golden set hơn 100 câu do SME soạn, chấm bằng LLM-as-judge thang 0–5 dựa trên câu trả lời của SME ("from weeks to minutes").
  - Kết quả: số câu trả lời đạt yêu cầu tăng 27% tương đối; tư vấn sai giảm 60% tương đối. Không công bố số tuyệt đối hay baseline.
  - Nguồn: [Uber Engineering](https://www.uber.com/us/en/blog/enhanced-agentic-rag/).
- [CASE][read in full – trang abstract] LinkedIn, "RAG with Knowledge Graphs for Customer Service QA" (Xu và cs.; arXiv 2404.17723, 26/04/2024; DOI ACM 10.1145/3626772.3661370):
  - Vấn đề: RAG thường "treat a large corpus of past issue tracking tickets as plain text", làm mất cấu trúc bên trong ticket và quan hệ giữa các ticket.
  - Cách sửa: dựng knowledge graph từ ticket.
  - Kết quả: MRR tăng 77,6%, BLEU tăng 0,32. Sau khoảng 6 tháng triển khai, "reduced the median per-issue resolution time by 28.6%".
  - Nguồn: [arXiv](https://arxiv.org/abs/2404.17723).
- [CONTROLLED][search snippet only] Xung đột giữa các tài liệu:
  - Benchmark CONFLICTS (458 ví dụ) có 62 ví dụ thuộc loại "Conflict due to outdated information". Nguồn: [trích trong arXiv 2605.05632](https://arxiv.org/pdf/2605.05632).
  - Ragability (LREC 2026) thử 7 LLM. Gợi ý cho model rằng "các ngữ cảnh có thể mâu thuẫn" lại làm giảm độ chính xác ở tất cả LLM. Nguồn: [LREC 2026](http://www.lrec-conf.org/proceedings/lrec2026/pdf/2026.lrec2026-1.182.pdf).
  - Mâu thuẫn với kết quả trên: một nghiên cứu taxonomy (được trích qua arXiv 2605.05632, snippet không nêu tác giả) báo rằng nói cho model biết loại xung đột tăng khoảng 24 điểm phần trăm. Nguồn: [arXiv 2605.05632](https://arxiv.org/pdf/2605.05632).
  - Corpus y khoa TGA-PubMed (400.000 tài liệu, 1975–2025) có hơn 5.400 cặp tài liệu mâu thuẫn cao. Nguồn: [arXiv 2511.06668](https://arxiv.org/pdf/2511.06668).
- [VENDOR][search snippet only] Intercom Recommendations (Fin):
  - Tính năng này đọc các hội thoại Fin không trả lời được. Nó chỉ ra khoảng trống nội dung khi help content "missing, unclear, duplicated, or contradictory".
  - Nguồn: [Intercom Help](https://www.intercom.com/help/en/articles/11390088-optimize-fin-instantly-with-the-help-of-ai).

### Inferences
- Bốn lớp lỗi dữ liệu đều đã có số đo: lỗi thời (HOH, Stale-Doc), mâu thuẫn hoặc trùng lặp (CONFLICTS, Intercom), parse sai (OHRBench, Uber), mất cấu trúc hay quan hệ (LinkedIn).
- Cả bốn lớp có chung một điểm nguy hiểm: model không báo lỗi mà trả lời tự tin. Không có golden set hay đo lường thì những lỗi này không lộ ra (xem HOH, Temporal Misgrounding).
- Ca Uber và LinkedIn đều trộn thay đổi dữ liệu với thay đổi pipeline, nên không tách được bao nhiêu % cải thiện đến từ riêng dữ liệu. Báo cáo cuối nên nói rõ điều này, không nên ghi "dữ liệu tạo ra 27%".
- Stale-Doc cho thấy không thể giao cho model tự lọc tài liệu cũ: nó gắn nhãn được là tài liệu đã bị thay thế nhưng vẫn làm theo. Việc lọc phải làm ở tầng dữ liệu và metadata.

### Gaps
- Chưa đọc toàn văn số liệu từng model trong HOH, mới đọc abstract và phần mở đầu.
- Không tìm được ca doanh nghiệp nào đo riêng tác động của việc khử trùng lặp hoặc khử mâu thuẫn trong KB lên tỉ lệ trả lời đúng, có đối chứng trước và sau.
- Không tìm được nguồn sơ cấp cho câu "Intercom đã rà hơn 700 bài trước khi bật Fin". Câu này chỉ có ở snippet, không có trên trang hướng dẫn chính thức đã đọc.

## 3. Vòng đời và phiên bản tài liệu: ngày hiệu lực, bản bị thay thế, bản nháp, độ tươi

### Takeaway
Nghiên cứu năm 2025–2026 thống nhất ở một điểm: ngày xuất bản không phải là ngày hiệu lực. Corpus phải lưu khoảng hiệu lực (từ ngày – đến ngày), trạng thái (còn hiệu lực, đã sửa, đã bãi bỏ, có hiệu lực trong tương lai) và quan hệ thay thế. Truy vấn phải điều kiện hoá theo ngày tham chiếu của câu hỏi. Khi làm được như vậy, luật thuế Pháp tăng từ 2,7% lên 98,3%. Về freshness SLA và chiến lược re-index, gần như chỉ có lời tự nhận của vendor, không có số đo độc lập.

### Cited Findings
- [CONTROLLED][read in full] Temporal Misgrounding (arXiv 2608.09393, 08/2026):
  - Corpus: 32.436 phiên bản điều luật trong giai đoạn 1938–2031, gồm cả bản có hiệu lực trong tương lai. Riêng CGI có trung bình 5,69 phiên bản mỗi điều.
  - Metadata: mỗi phiên bản có `date_debut`, `date_fin` và trường état (in force / modified / repealed / future-effective).
  - Kết quả: static RAG "confidently citing a real but inapplicable version". Versioned RAG đạt 98,3%.
  - Lời khuyên của tác giả: định khung lại bài toán thành "temporally-indexed retrieval problem".
  - Chưa được đánh giá: rò rỉ luật tương lai, chọn nhầm lần sửa đổi, lẫn lộn nhiều phiên bản.
  - Nguồn: [arXiv](https://arxiv.org/html/2608.09393v1).
- [CONTROLLED][read in full] Stale-Document Poisoning (arXiv 2609.31342, 09/2026):
  - Thiết kế: 50 ca đảo ngược đã xác minh nguồn; cùng một bằng chứng được đưa ra ở hai ngày (khi còn hiệu lực và khi đã bị thay thế).
  - Chỉ có ngày thì model thích nghi kém: chênh lệch tỉ lệ dùng đáp án cũ trước và sau khi bị thay thế chỉ 0,04–0,14. Nguyên văn: "dates alone produce only modest adaptation".
  - Thêm ranh giới hiệu lực tường minh thì model lớn chuyển đúng 47–50/50 ca (Qwen-72B 50/50; Llama-70B 47/50 với văn xuôi, 50/50 với bảng). Model nhỏ cải thiện ít (Qwen-7B đạt 0,18 với văn xuôi, 0,42 với bảng).
  - Re-ranker có tính độ mới giảm poisoning 4,6–10 điểm khi ngày đúng. Khi ngày sai, nó còn tệ hơn dense retrieval.
  - Khuyến nghị: biểu diễn hiệu lực bằng "effective dates, supersession relations, or validity intervals". Nguyên văn: "Knowing when a document was written does not tell a system when its recommendation ceased to apply."
  - Nguồn: [arXiv](https://arxiv.org/html/2609.31342v1).
- [research][search snippet only] Controlling Authority Retrieval (arXiv 2604.14488, 04/2026):
  - Thứ bậc hiệu lực khác thứ tự thời gian: văn bản thay thế có thể có ngày xuất bản sớm hơn văn bản bị thay thế, khi ngày hiệu lực khác ngày công bố.
  - Bài này trích Zhang và cs. (2025): LLM dùng RAG chuẩn liên tục thất bại trong việc nhận ra án lệ đã bị overrule.
  - Nguồn: [arXiv](https://arxiv.org/pdf/2604.14488).
- [research][search snippet only] TimelyRAG (arXiv 2609.11572, 09/2026): khớp thời điểm sự kiện trong câu hỏi với khoảng hiệu lực ở mức điều khoản (clause), không dùng ngày ở mức tài liệu. Nguồn: [arXiv](https://arxiv.org/pdf/2609.11572).
- [research][search snippet only] LexKairos (arXiv 2608.09106, 08/2026): benchmark luật Trung Quốc với các tác vụ Effective Date Inquiry, Effective Version Identification, Effective Status Verification. Nguồn: [arXiv](https://arxiv.org/pdf/2608.09106).
- [research][search snippet only] SAT-Graph RAG (arXiv 2505.00039, 05/2025): mô hình hoá các hành động lập pháp (Action) sinh ra phiên bản như thực thể hạng nhất, theo hướng ontology LRMoo. Nguồn: [arXiv](https://arxiv.org/html/2505.00039v5).
- [VENDOR][search snippet only] Độ tươi:
  - Glean tự nhận dữ liệu và quyền "reflected immediately" khi nguồn thay đổi. Nguồn: [Glean connectors](https://www.glean.com/platform/connectors).
  - Một hướng dẫn bên thứ ba lại ghi nhận quyền bị cũ sau khi đổi IdP, do connector đồng bộ chậm, và phải resync thủ công. Nguồn: [lobehub](https://lobehub.com/skills/jeremylongshore-claude-code-plugins-plus-skills-glean-enterprise-rbac).
- [OPINION/vendor][search snippet only] Pageloop khuyên làm mới bài viết không ai đụng tới từ 6 tháng trở lên, ưu tiên bài nhiều lượt dùng, có ảnh UI cũ, tính năng đã gỡ, hoặc bị trùng. Nguồn: [Pageloop](https://www.pageloop.ai/blog/how-to-improve-intercom-fin-resolution-rate).

### Inferences
- Bộ metadata vòng đời tối thiểu suy ra từ các nguồn trên: `effective_from`, `effective_to`, `status` (draft / in-force / superseded / repealed / future), `supersedes` và `superseded_by`, `published_at`. Trong đó `published_at` phải tách riêng khỏi ngày hiệu lực.
- Bản nháp và bản đã bị thay thế phải bị loại bằng bộ lọc tất định trước khi đưa vào model. Stale-Doc cho thấy nhắc model "đây là bản cũ" vẫn không đủ, nhất là với model nhỏ.
- Re-ranker có tính độ mới chỉ có ích khi ngày trong dữ liệu đúng. Ngày sai còn làm hệ tệ hơn. Như vậy chất lượng của chính metadata ngày tháng cũng là một hạng mục cần kiểm, không được mặc định là đúng.

### Gaps
- Không tìm được số đo độc lập về freshness SLA, ví dụ "độ trễ từ lúc sửa nguồn tới lúc trợ lý trả lời theo bản mới". Cũng không tìm được so sánh re-index tăng dần với re-index toàn phần trong doanh nghiệp.
- Không tìm được ca doanh nghiệp, ngoài pháp lý, đo tác động của việc gắn ngày hiệu lực cho SOP hay chính sách nội bộ.

## 4. Metadata về quyền truy cập: retrieval tôn trọng quyền và lỗi cấu hình phổ biến

### Takeaway
Trợ lý AI doanh nghiệp không tạo quyền mới. Nó kế thừa nguyên ACL hiện có, nên mọi chỗ chia sẻ quá rộng có sẵn sẽ bị phơi ra ngay khi tìm kiếm tốt lên. Gartner (khảo sát 132 lãnh đạo IT, khả năng cao là 06/2024) ghi nhận 40% tổ chức hoãn triển khai Copilot từ 3 tháng trở lên vì oversharing. Chính Microsoft gọi các biện pháp chặn tạm (Restricted SharePoint Search) là "không phải ranh giới bảo mật". Cách sửa bền vững duy nhất là sửa quyền tại nguồn.

### Cited Findings
- [OPINION/analyst][search snippet only] Gartner, khảo sát 132 lãnh đạo IT:
  - Số liệu: 40% hoãn triển khai từ 3 tháng trở lên vì lo oversharing. 64% nói rủi ro quản trị thông tin và bảo mật "required significant time and resources". 57% giới hạn triển khai cho nhóm người dùng "low-risk or trusted".
  - Analyst Max Goss: "The better the information retrieval tool, the better your information governance has to be."
  - Mâu thuẫn về ngày: phần lớn nguồn dẫn Computerworld 09/2024, tức khảo sát 06/2024; một số nguồn ghi 06/2025, và có nguồn thừa nhận chép lại qua bên thứ ba.
  - Nguồn: [Apex Digital](https://apexdigital.com/microsoft-365-governance-explained/), [Uprite](https://uprite.com/copilot-data-oversharing/), [MyWorkDrive (ghi 2025)](https://www.myworkdrive.com/blog/microsoft-365-copilot-oversharing).
- [VENDOR][read in full] Microsoft Learn, "Restricted SharePoint Search" (ms.date 06/07/2026, cập nhật 18/08/2026):
  - Bản chất: là "short-term solution that gives your organization's administrators time to review and audit site and file permissions… not intended or scalable for long-term use".
  - Giới hạn: "isn't a security boundary and doesn't change any permissions"; allow-list tối đa 100 site.
  - Lỗ hổng của allow-list: site mà người dùng vừa truy cập, hoặc được chia sẻ qua Teams hay Outlook, vẫn hiện ra dù không nằm trong allow-list. Nhóm "frequently visited / shared / viewed" bị giới hạn ở 2.000 thực thể gần nhất.
  - Trạng thái: tính năng đang bị khai tử; từ 31/07/2026 không bật mới được nữa, chuyển sang Restricted Content Discovery.
  - Ví dụ Contoso: site ngân sách không ai rà quyền, "hasn't set up proper permissions", nên Copilot trả nội dung ngân sách cho nhân viên marketing.
  - Quy trình khuyến nghị: dùng SharePoint Advanced Management để tìm và sửa oversharing; dùng Purview cho sensitivity label, DLP và audit; sau đó tắt RSS và báo cho chủ agent rằng câu trả lời sẽ dựa trên quyền SharePoint thật.
  - Nguồn: [Microsoft Learn](https://learn.microsoft.com/en-us/sharepoint/restricted-sharepoint-search).
- [VENDOR][read in full – trang dẫn, 312 từ] Microsoft, "Secure & Governed Data Foundation for Microsoft Copilot" (ms.date 11/11/2026):
  - Blueprint có ba trụ: "Remediate oversharing", "Set up guardrails", "Meet regulations".
  - Copilot "grounding responses in the data users already have permission to access".
  - SAM đi kèm license Copilot.
  - Nguồn: [Microsoft Learn](https://learn.microsoft.com/en-us/copilot/plan/secure-govern-copilot-foundational-deployment-guidance).
- [OPINION/secondary][search snippet only] Restricted Content Discovery không đổi quyền, nên oversharing vẫn còn nguyên. Nó chỉ áp cho SharePoint, không áp cho OneDrive. Nguồn: [comparethecloud](https://www.comparethecloud.net/articles/stop-microsoft-copilot-surfacing-confidential-data-wrong-people-365-tenant).
- [VENDOR][search snippet only] Concentric AI (2025): trung bình mỗi tổ chức có 802.000 tệp bị rủi ro oversharing; 16% dữ liệu quan trọng lộ cho người không nên có quyền. Đây là lời tự nhận của vendor, chưa rõ phương pháp. Nguồn: [trích lại qua comparethecloud](https://www.comparethecloud.net/articles/stop-microsoft-copilot-surfacing-confidential-data-wrong-people-365-tenant).
- [VENDOR][search snippet only] Glean:
  - Connector lấy cả nội dung lẫn "permissions map" từ hệ nguồn, rồi thực thi quyền "at the time of the query". Nguồn: [Glean docs – Google Drive](https://docs.glean.com/connectors/native/gdrive/about), [Glean docs – connectors](https://docs.glean.com/connectors/about).
  - Với connector tự viết, phải cung cấp ACL từng tài liệu (`allowed_users`, `allowed_groups`, `allowed_group_intersections`) và danh tính (user, group, membership). Cả hai đều bắt buộc. Nguồn: [Glean Indexing SDK](https://developers.glean.com/libraries/indexing-sdk/permissions).
  - Glean còn tự nhận kiểm quyền tới mức field và câu. Câu này đến từ blog so sánh với đối thủ, không phải tài liệu kỹ thuật. Nguồn: [Glean blog](https://www.glean.com/perspectives/understanding-gleans-data-protection-vs-claude-enterprise).
- [OPINION/analyst][search snippet only] Gartner, 03/2026 (Sydney Security Summit, Dennis Xu): rủi ro số 1 trong 5 rủi ro bảo mật của Copilot là oversharing do quyền SharePoint hỏng. Nguồn: [ABT](https://www.myabt.com/blog/gartner-copilot-security-risks-financial-institutions).

### Inferences
- Các lỗi cấu hình có nguồn ghi nhận:
  1. Site không ai rà ACL (ví dụ Contoso).
  2. Đường lách allow-list qua "recently accessed / shared in Teams/Outlook".
  3. Coi biện pháp ẩn khỏi tìm kiếm (RSS, RCD) là sửa quyền.
  4. Connector đồng bộ quyền chậm sau khi đổi IdP.
  5. Connector tự viết thiếu ACL hoặc danh tính.
- Thiết kế retrieval tôn trọng quyền đòi ba điều kiện cùng lúc ở phase zero: ACL tại nguồn đúng, ACL được đồng bộ kịp vào index, và lọc theo danh tính người hỏi lúc truy vấn. Hai điều đầu là việc dữ liệu và quy trình, không phải việc model.
- Hạn chế quyền quá tay cũng có giá: chính Microsoft ghi rằng RSS làm Copilot "has less information available… can affect its ability to provide accurate and comprehensive responses". Bảo mật và độ đầy đủ của câu trả lời là một đánh đổi cần đo.

### Gaps
- Không mở được bài gốc trên Computerworld để chốt ngày khảo sát Gartner. Không có số liệu độc lập về tỉ lệ sự cố lộ dữ liệu thật qua Copilot.
- Chưa xác minh trong phiên này một số lỗi cấu hình hay được nhắc: nhóm "Everyone except external users", link "Anyone" trong OneDrive, site không còn chủ. Không đưa vào phần bằng chứng.
- Không có tài liệu kỹ thuật độc lập nào kiểm chứng tuyên bố "real-time" của Glean.

## 5. Vận hành bảo trì tri thức: chủ sở hữu, vòng phản hồi, chi phí, chỉ số

### Takeaway
Nguồn cụ thể nhất là quy trình nội bộ mà Intercom tự công bố (10/2026). Họ sắp nội dung theo involvement rate và resolution rate, mỗi tháng sửa 10 bài, mỗi tuần có 15–20 cải tiến, tốn khoảng 30 giờ mỗi tuần cho cập nhật nội dung sản phẩm, và tự nhận đạt 97% tự động hoá cho câu hỏi thông tin. KCS đưa ra các mức cải thiện điển hình, nhưng đó là lời của tổ chức sở hữu phương pháp, không phải nghiên cứu độc lập.

### Cited Findings
- [VENDOR/CASE][read in full] Intercom, "Mastering knowledge management for great AI support" (Beth-Ann Sher, 02/10/2026):
  - Cách chọn bài để sửa: "Focus on the top 20% of content by Fin involvement rate"; "Flag items with a resolution rate below 90% as candidates for optimization".
  - Nhịp nội bộ: "Every month we identify 10 articles with a high involvement rate but low resolution rate"; "support teammates often surface 15-20 content improvements per week".
  - Kết quả tự nhận: "97% automation rate for informational queries which are directly served through our content".
  - Bảng chi phí công sức: cập nhật nội dung theo thay đổi sản phẩm hằng tuần khoảng 30 giờ; rà gợi ý nội dung của Fin hằng tuần khoảng 1 giờ; rà phản hồi của nhân viên hằng tuần khoảng 5 giờ; tối ưu AI và ghi lại hành vi sản phẩm hằng tháng khoảng 1 giờ mỗi việc.
  - Trang không có hướng dẫn riêng về chủ sở hữu nội dung.
  - Nguồn: [Intercom Help](https://www.intercom.com/help/en/articles/11782981-mastering-knowledge-management-for-great-ai-support).
- [OPINION/third-party][search snippet only] Mâu thuẫn ngưỡng: Pageloop ghi ngưỡng gắn cờ là resolution dưới 50%, còn trang chính thức của Intercom ghi dưới 90%. Theo trang chính thức. Nguồn: [Pageloop](https://www.pageloop.ai/blog/how-to-improve-intercom-fin-resolution-rate).
- [VENDOR/competitor][search snippet only] Resolution rate của Fin được báo rất khác nhau:
  - Intercom tự quảng cáo 71% hoặc 76%.
  - Đối thủ CloneDesk nói 45–53% trong production. Nguồn: [CloneDesk](https://clonedesk.ai/blog/intercom-fin-limitations).
  - Một bài review ước lượng 25–40% khi tài liệu tạm được nhưng có lỗ hổng và bài cũ, và dưới 25% khi tài liệu mỏng. Nguồn: [myaskai](https://myaskai.com/blog/intercom-fin-ai-agent-complete-guide-2026).
- [OPINION/practitioner body][search snippet only] KCS v6 (Consortium for Service Innovation):
  - 3–9 tháng đầu: thời gian xử lý cải thiện 25–50%, giải quyết ngay lần đầu tăng, escalation giảm. 9–18 tháng: self-service thành công hơn rõ rệt. 18–36 tháng: cải thiện dựa trên xu hướng.
  - Nguồn: [KCS v6 Adoption Guide – Benefits](https://library.serviceinnovation.org/KCS/KCS_v6/KCS_v6_Adoption_Guide/000_Introduction/020_KCS_Benefits).
  - Bộ chuẩn HDI KCS v6 ghi thời gian xử lý cải thiện 50–60% và thời gian thành thạo cải thiện 70%. Con số này không khớp với mức 25–50% ở trên. Nguồn: [HDI KCS Standard v6](https://www.thinkhdi.com/-/media/HDICorp/Files/Standards/KCS-Standard-v-6.pdf).
  - Định nghĩa chỉ số (HDI, "KCS Measurement Matters"): self-service success là % lần khách tìm được thứ cần qua self-service; self-service use là % lần khách dùng self-service trước khi mở ticket. Nguồn: [HDI white paper](https://www.thinkhdi.com/~/media/HDICorp/Files/White-Papers/whtppr-1107-kcs-measurement-matters-george.pdf).
- [CASE][read in full] Uber dùng golden set hơn 100 câu do SME soạn, chấm tự động bằng LLM-as-judge, rút thời gian đánh giá "from weeks to minutes". Đây là nền của vòng phản hồi từ câu trả lời sai về việc sửa nội dung hoặc pipeline. Nguồn: [Uber](https://www.uber.com/us/en/blog/enhanced-agentic-rag/).
- [LEGAL][search snippet only] Air Canada sau sự cố mới "noted the issue so it could update the chatbot". Cách sửa ở đây là phản ứng sau khi đã có thiệt hại, không phải vòng phản hồi chủ động. Nguồn: [ABA](https://www.americanbar.org/groups/business_law/resources/business-law-today/2024-february/bc-tribunal-confirms-companies-remain-liable-information-provided-ai-chatbot/).

### Inferences
- Bộ chỉ số vận hành tối thiểu có nguồn ủng hộ:
  - mức tham gia và resolution rate của từng bài (Intercom);
  - golden set do SME soạn, chạy lại sau mỗi lần sửa (Uber);
  - self-service success (KCS/HDI);
  - đếm các lượt không trả lời được, quy về khoảng trống nội dung: thiếu, mơ hồ, trùng, mâu thuẫn (Intercom Recommendations).
- Chi phí curation không nhỏ. Riêng việc cập nhật nội dung theo thay đổi sản phẩm của Intercom đã khoảng 30 giờ mỗi tuần, gần một người làm toàn thời gian, cho một sản phẩm SaaS. Đây là số tự công bố nên chỉ dùng làm mốc tham khảo.

### Gaps
- Không tìm được số đo "stale-document rate" (tỉ lệ tài liệu quá hạn rà soát) hay "coverage of top intents" từ một nguồn sơ cấp có số, kể cả Atlassian và ServiceNow.
- Không tìm được nghiên cứu độc lập, có đối chứng, chứng minh KCS hoặc quy trình sửa nội dung làm tăng độ chính xác của trợ lý AI. Hiện chỉ có số của vendor hoặc tổ chức sở hữu phương pháp.
- Không có nguồn sơ cấp nào về mô hình chủ sở hữu nội dung (RACI, owner theo từng bài) kèm số đo hiệu quả.

## 6. Bằng chứng về chuẩn hoá quy trình: SOP, cây quyết định, process mining trước khi tự động hoá

### Takeaway
Bằng chứng "chuẩn hoá trước, tự động hoá sau" chủ yếu đến từ thời RPA và process mining (Celonis, van der Aalst). Quy trình có nhiều biến thể thì tốn kém khi tự động hoá; nên dùng process mining để tìm biến thể, chuẩn hoá lại, rồi mới tự động hoá theo tần suất biến thể. Ca LinkedIn cho thấy giữ cấu trúc của quy trình hỗ trợ (cấu trúc ticket, liên kết giữa các sự cố) giúp giảm 28,6% thời gian xử lý. Chưa tìm được nghiên cứu có đối chứng nào riêng cho trợ lý LLM theo kiểu "viết SOP trước rồi đo".

### Cited Findings
- [research/vendor-authored][search snippet only] Geyer-Klingeberg và cs. (Celonis), "Process Mining and Robotic Process Automation: A Perfect Match", BPM 2018:
  - Khi quy trình có nhiều biến thể, tăng tỉ lệ tự động hoá bằng RPA "would cost much effort to train robots such that they handle all deviations".
  - Process mining chỉ ra nguyên nhân phức tạp để chuẩn hoá trước khi làm RPA; "variation in business processes should be minimized before starting RPA".
  - Ví dụ Vodafone: phát hiện các đơn mua hàng đi lệch quy trình chuẩn trước khi gửi nhà cung cấp.
  - Nguồn: [CEUR-WS Vol-2196](https://ceur-ws.org/Vol-2196/BPM_2018_paper_28.pdf).
- [research][search snippet only] Wil van der Aalst, "Process Mining and RPA: How To Pick Your Automation Battles" (khoảng 2021, chưa xác minh ngày):
  - Process mining dùng để chọn ứng viên tự động hoá trước, rồi giám sát sau khi đã tự động hoá.
  - Sắp biến thể theo tần suất: biến thể phổ biến hợp với tự động hoá truyền thống, nhóm giữa hợp với RPA, biến thể hiếm thì giữ thủ công.
  - Nguồn: [ResearchGate PDF](https://www.researchgate.net/profile/Wil-Aalst/publication/357933625_Process_Mining_and_RPA_How_To_Pick_Your_Automation_Battles/links/61e82caa9a753545e2e0f0d0/Process-Mining-and-RPA-How-To-Pick-Your-Automation-Battles.pdf).
- [research][search snippet only] Bài review năm 2025 về tích hợp RPA với process mining:
  - Process mining giúp đánh giá độ trưởng thành và chỉ ra chỗ cần chuẩn hoá trước khi làm RPA.
  - Lĩnh vực này còn thiếu khung chuẩn và tiêu chí rõ ràng để chọn ứng viên.
  - Nguồn: [ResearchGate](https://www.researchgate.net/publication/389050588_Bridging_the_Gap_A_Review_of_Robotic_Process_Automation_and_Process_Mining_Integration).
  - Một khung khác, dựng từ tổng quan tài liệu cộng nghiên cứu Delphi với người làm RPA, đưa ra 32 tiêu chí cần cân nhắc trước khi chọn quy trình để tự động hoá. Nguồn: [ResearchGate](https://www.researchgate.net/publication/384880177_A_Standardized_Framework_for_the_Discovery_of_Potential_Tasks_for_Robotic_Process_Automation_A_Process_Mining_Approach).
- [CASE][read in full – abstract] LinkedIn giữ "intra-issue structure and inter-issue relations" của ticket thay vì coi chúng là văn bản phẳng. Kết quả: thời gian xử lý trung vị mỗi sự cố giảm 28,6%, sau khoảng 6 tháng triển khai. Nguồn: [arXiv 2404.17723](https://arxiv.org/abs/2404.17723).
- [OPINION][search snippet only] OpenAI liệt kê "Difficult-to-maintain rules" là một tiêu chí để dùng agent. Ví dụ là vendor security review với "dozens of brittle if-then rules". Hàm ý: một cây quyết định đã được ghi ra rõ ràng, ổn định và dễ bảo trì thì có thể không cần agent. Nguồn: [OpenAI](https://openai.com/business/guides-and-resources/a-practical-guide-to-building-ai-agents/).
- [OPINION/practitioner body][search snippet only] KCS coi việc ghi tri thức ngay trong quy trình xử lý ticket là phương pháp chuẩn hoá cách giải quyết. Lợi ích điển hình được báo ở mục 5, và chỉ là lời tự nhận. Nguồn: [KCS v6 Benefits](https://library.serviceinnovation.org/KCS/KCS_v6/KCS_v6_Adoption_Guide/000_Introduction/020_KCS_Benefits).

### Inferences
- Áp logic RPA sang trợ lý AI: nếu chưa chuẩn hoá quy trình, model sẽ "học" mọi biến thể và ngoại lệ không chính thức có trong tài liệu và ticket. Khi đó câu trả lời phản ánh đúng sự không nhất quán của tổ chức. Đây là suy luận từ bằng chứng RPA, chưa có thí nghiệm riêng cho LLM.
- Khung tần suất của van der Aalst có thể dùng để chia việc trong phase zero:
  - biến thể phổ biến, ổn định: viết thành code tất định hoặc tra bảng;
  - nhóm giữa, có văn bản SOP: dùng LLM có retrieval trên SOP;
  - biến thể hiếm hoặc cần phán đoán: escalation cho người.
- Thứ tự ưu tiên rút ra từ toàn bộ ghi chú: chuẩn hoá quy trình và luật escalation, rồi tới nguồn chuẩn duy nhất kèm metadata vòng đời và ACL, rồi tới golden set do SME soạn. Chỉ sau đó mới chọn model hay pipeline. Cả Uber, LinkedIn lẫn bài luật thuế Pháp đều cho thấy nút thắt nằm ở các lớp trước model.

### Gaps
- Không tìm được nghiên cứu có đối chứng hoặc ca doanh nghiệp có số đo trước và sau cho riêng việc "ghi SOP hay cây quyết định rồi mới triển khai trợ lý LLM" (CSKH, IT helpdesk). Đây là khoảng trống lớn nhất của phần này.
- Không tìm được ca agentic AI năm 2025–2026 dùng process mining (Celonis, UiPath) mà có số độc lập. Kết quả tìm kiếm chỉ ra tài liệu thời RPA.
- Các ca ServiceNow, Atlassian về chuẩn hoá trước khi tự động hoá chưa được tìm trong phiên này, vì đã hết ngân sách tool call (25 lượt).
