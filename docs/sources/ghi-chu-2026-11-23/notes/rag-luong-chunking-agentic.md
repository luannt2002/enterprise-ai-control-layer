# Sửa truy hồi trước, thêm agent sau

Những mảnh của luồng RAG có bằng chứng vững nhất lại là những mảnh ít hào nhoáng nhất. Đó là: parse giữ nguyên bảng; cắt theo cấu trúc tài liệu, ghép đường dẫn mục vào chữ đem embed nhưng **vẫn embed toàn văn**; truy hồi lai lexical + dense với phép trộn theo hạng hoặc có chuẩn hoá; rerank cross-encoder rồi cắt theo ngân sách token; prompt bắt trích dẫn kèm bước kiểm lại; và một bộ đo tách tầng, chấm bằng nhãn span ở **cùng ngân sách token**. Bảy trong chín ý của C-1 đi đúng hướng đó, nhưng có ba chỗ hỏng. Ý "narrate-then-embed" (tạo vector từ bản tóm tắt thay cho toàn văn) bị chính Anthropic báo là kém. Hai chỗ cài đặt đi ngược tài liệu chính chủ: cộng cosine thô với BM25 chia cho max, và đặt ngưỡng 0,5 lên logit chưa chuẩn hoá của reranker. Ý trung tâm, LLM chọn chiến lược chunking cho từng tài liệu, không có nghiên cứu nào ủng hộ, và chính hệ của C-1 thua cắt cố định ở **4/4 tài liệu** đo Context Recall. Về chunking, nghiên cứu trực tiếp duy nhất về chọn chiến lược theo tài liệu (Ekimetrics, LREC 2026) mới thắng cấu hình mặc định, chưa đấu với phương pháp đơn tốt nhất. Gần như mọi benchmark lại cố định top-k chứ không cố định token, nên "chunk to thắng" thường chỉ là "đọc nhiều chữ hơn": baseline của C-1 đưa **1.956 từ mỗi câu so với 572 của HDT**. Về agentic, bản chạy lại độc lập FlashRAG cho IRCoT **+6,2 đến +11,4 điểm ở câu đa bước nhưng −1,8 và −2,0 ở NQ và TriviaQA**, còn FLARE và Self-RAG thua RAG thường. Cái giá là 1,4–9 lần độ trễ, trong khi chỉ thay retriever tốt hơn đã được +14,2 điểm với ít lượt tìm hơn. Với ragbot và EAIS, kết luận là dựng một tầng single-pass hybrid + rerank thật mạnh làm mặc định, và chỉ mở router luật-trước cùng vòng sửa có trần cho đúng lớp câu mà số đo chỉ ra là đang hỏng. GraphRAG không làm mặc định. Bằng chứng tiếng Việt còn mỏng, mới phủ truy hồi văn bản luật và hybrid, nên bước nào cũng phải đo trên corpus của chính mình, ở cùng ngân sách token.

> **Cách đọc nhãn.** Mỗi trích dẫn mang hai nhãn.
>
> Nhãn thứ nhất là **loại bằng chứng**:
>
> | Nhãn | Nghĩa |
> |---|---|
> | **KS** | Thí nghiệm có kiểm soát do chính tác giả phương pháp chạy |
> | **ĐL** | Chạy lại hoặc đo độc lập, bởi bên không bán thứ được đo |
> | **VENDOR** | Bên bán sản phẩm tự chạy |
> | **TL** | Tài liệu chính chủ mô tả hành vi sản phẩm, không phải thí nghiệm |
> | **TQ** | Bài tổng quan |
> | **YK** | Ý kiến hoặc hướng dẫn của người làm nghề |
> | **SL** | Suy luận của báo cáo này |
> | **C-1** | Số của repo C-1, do repo tự báo cáo hoặc đo lại ngày 23/11 trong phiên phân tích C-1 |
> | **NỘI BỘ** | Số đo của chủ máy trong ragbot/EAIS |
>
> Nhãn thứ hai là **mức truy cập**, giữ đúng như ghi chú nghiên cứu:
>
> | Nhãn | Nghĩa |
> |---|---|
> | [PDF], [HTML], [đã đọc], [toàn văn], [F] | Đã mở nguồn gốc |
> | [snippet], [trích], [S] | Chỉ thấy đoạn trích của công cụ tìm kiếm; **số đi kèm chưa được đối chiếu với trang gốc** |
> | [mở trang] | Dòng trong ghi chú về C-1 không gắn nhãn riêng và không thuộc diện "search summary", nên được coi là đã mở |
> | [đo 23/11] | Lệnh tôi chạy lại khi viết báo cáo |
>
> Số chưa ai đo ghi là "chưa đo". Khi hai ghi chú mâu thuẫn, bản đã mở nguồn gốc thắng bản chỉ có đoạn trích.

## Bảy ý của C-1 đúng hướng, nhưng tóm tắt thay toàn văn và bộ chọn LLM thì không

C-1 là một đề tài luận văn về chunking thích ứng cho RAG tiếng Việt. Luồng của nó: OCR → tách block → LLM chọn một trong năm chiến lược → mười luật kiểm chéo → chunk → narrator → Qdrant → hybrid retrieval → trả lời có trích dẫn. Trên 12 tài liệu × 10 câu của chính repo, baseline cắt cố định 512 từ đứng đầu với **RAGAS composite 0,829**, so với 0,756 của semantic và 0,720 của HDT. DeepEval cho cùng thứ hạng (0,844 so với 0,832) ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, repo báo cáo). Có hai điều phải trừ đi. Thứ nhất, bảng đó ghép số từ nhiều lượt chạy và hai judge. Thứ hai, chủ máy đo lại ngày 23/11 thì thấy cùng top-4 nhưng **baseline đưa 1.956 từ ngữ cảnh mỗi câu, gấp 3,4 lần HDT (572)** ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đo 23/11). Cấu hình chính `adapchunk_full` chưa từng có trong bảng 12 tài liệu. Trên bộ 4 tài liệu có nó, nó thua Context Recall cả 4, ví dụ 0,858 so với 0,508 ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, repo báo cáo). Câu hỏi đáng hỏi vì thế không phải "C-1 có thắng không", mà là từng mảnh có đứng được khi đặt cạnh bằng chứng bên ngoài không. Bảng dưới gom phán quyết; các tiểu mục sau giải thích từng ý.

| # | Ý của C-1 | Phán quyết | Bằng chứng nặng ký nhất | Chuyên gia làm thay bằng |
|---|---|---|---|---|
| 1 | LLM chọn 1 trong 5 chiến lược cho mỗi tài liệu, 10 luật ghi đè | **Không có bằng chứng**; bằng chứng gián tiếp nghiêng về phía ngược lại | Fixed ≥ semantic trên 4/4 bộ tài liệu thật (KS); selector C-1 đúng 50% trên nhãn chưa sửa | Một chunker cấu trúc tất định có cửa sổ dự phòng; chỉnh kích thước theo corpus bằng eval |
| 2 | Bảng/công thức/ảnh nguyên khối, 2 câu ngữ cảnh, giữ `original_content` | **Đúng** ở chỗ không cắt bảng và đưa bản gốc cho LLM; lệch ở chỗ chunk bảng không mang heading | Element chunking 53,19% so với 48,23% (VENDOR); mẫu multi-vector (YK) | Caption hoặc mô tả bảng + đường dẫn mục để tìm; trả bảng gốc cho LLM |
| 3 | Ghép `structural_path` vào chữ embed | **Đúng hướng**; khi retriever mạnh, tiền tố miễn phí ngang hoặc hơn enrichment bằng LLM | −35% failure@20 với ngữ cảnh do LLM viết (VENDOR); tiền tố mục thắng enrichment +3,4 đến +6,3 điểm (ĐL) | Tiêu đề + đường dẫn trước; ngữ cảnh LLM chỉ khi đo thấy lợi, chủ yếu cho nhánh lexical |
| 4 | Narrate-then-embed: vector từ bản tóm tắt 1–2 câu | **Bị bác** ở dạng chỉ embed tóm tắt | "Summary-based indexing performed poorly" (VENDOR); BM25 71,2 so với DPR 49,7 ở câu hỏi về thực thể (KS) | Mở rộng chứ không thay thế: toàn văn + tiền tố, hoặc vector tóm tắt đặt cạnh vector toàn văn |
| 5 | Metadata 28 trường | **Đúng như thực hành**; không có số nào về nên lưu bao nhiêu trường | Unstructured trả sẵn bộ trường gần trùng (TL) | Quyết từng trường: đem embed, đưa LLM, hay chỉ để lọc và gỡ lỗi |
| 6 | Dense + BM25 tự dựng, `0,65·cosine + 0,35·BM25/max` + thưởng khớp mã | Hybrid **đúng**; phép trộn **cài sai**; thưởng khớp mã **chưa ai đo** | Bruch: convex có chuẩn hoá thắng RRF (KS); Qdrant cảnh báo alpha cố định trên điểm thô (TL); fusion tốt nhất vẫn làm tụt 13–48% truy vấn (ĐL) | Sparse/BM25 có sẵn trong DB; RRF khi chưa có eval, convex có chuẩn hoá khi đã có; đo mức tụt theo từng truy vấn |
| 7 | Rerank bge-reranker-v2-m3 + ngưỡng 0,5 | Rerank **đúng**; ngưỡng cố định trên logit **bị bác** | Điểm thô là logit không chặn, ví dụ −5,65 (TL); Cohere: điểm phụ thuộc truy vấn, phải hiệu chỉnh (TL) | Top-k theo ngân sách token sau rerank; ngưỡng từ chối chỉ dùng khi đã hiệu chỉnh |
| 8 | Prompt: chỉ dùng Nguồn, `[Nguồn N]`, trích nguyên văn, Điều → Khoản → Điểm, câu từ chối cố định | **Khớp hướng dẫn chính chủ**; không có số đo hiệu ứng | Hướng dẫn chống ảo giác của Anthropic (TL); ALCE: thiếu hỗ trợ trích dẫn 50% số lần (KS) | Thêm bước kiểm sau khi sinh: claim không có câu trích thì rút |
| 9 | Đánh giá tách tầng + 8 mã lỗi | **Khớp** Barnett, đầy đủ hơn ở phía nạp; thiếu 3 mã phía trả lời | 7 điểm hỏng của Barnett, rút từ 3 ca (YK) | Thêm `CONTEXT_DROPPED`, `WRONG_FORMAT`, `WRONG_SPECIFICITY`; chạy trên trace production |

### Bộ chọn chiến lược theo tài liệu là mảnh yếu nhất

Đợt tìm này không thấy nghiên cứu nào đặt một LLM "router chiến lược chunking" theo từng tài liệu đấu với chiến lược đơn tốt nhất ở cùng ngân sách token. Đó là một câu hỏi chưa ai đo.

Bằng chứng gần nhất lại nói điều ngược lại. Qu, Tu và Bao (Findings NAACL 2025) thấy cắt cố định thắng cả semantic kiểu breakpoint lẫn kiểu clustering trên cả 4/4 bộ tài liệu thật. Ở HotpotQA, F1@5 là **90,59 so với 87,37 và 84,79**; ở ConditionalQA là 68,11 so với 64,44 và 65,94. Semantic chỉ thắng trên tài liệu "ghép" nhân tạo (NQ*: 43,79 so với 63,93). BERTScore của câu trả lời trùng nhau, 0,65 cả ba. Đổi embedding, từ bge-large sang stella, tạo khác biệt **7,44% F1**, lớn hơn đổi chunker ([arXiv 2410.13070](https://arxiv.org/html/2410.13070v1) · KS, hai đồng tác giả làm ở Vectara · [HTML]).

Số của chính C-1 khớp với bức tranh đó. Trên bộ 40 tài liệu, phần lớn tiếng Anh, với nhãn gốc, selector chỉ đúng **50%**: SEMANTIC bị xếp nhầm 7/10 lần, HYBRID 8/10 lần. Con số 86,2% thuộc một bộ khác (29 tài liệu tiếng Việt) và chỉ có sau khi sửa nhãn mà không gọi lại selector; tệp JSON mang cờ `recomputed_from_existing_predictions: true`. Hai bộ khác nhau, nên 50% không phải "số trước khi sửa nhãn" của 86%. Ngoài ra, prompt hiện tại xếp văn bản luật là HDT, trong khi nhãn đáp án lại xếp là PROPOSITION ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, repo báo cáo).

Suy luận hợp lý nhất (SL): trên tài liệu thật các chiến lược khác nhau rất ít, nên nhãn "chiến lược đúng" mang ít tín hiệu cho truy hồi. Vì vậy cả LLM lẫn người đều không thể "chọn đúng" theo cách làm thay đổi kết quả. Mười luật ghi đè, kiểu `mixed_content_score > 0,4`, là các ngưỡng chỉnh tay chưa được kiểm chứng ở đâu (SL).

Chuyên gia xử lý chuyện "tài liệu khác nhau về cấu trúc" bằng **một chunker cấu trúc tất định**: có heading và element thì cắt theo chúng, không có thì rơi về cửa sổ theo kích thước, rồi chỉnh kích thước cho từng corpus bằng eval. Trong 36 chiến lược mà Shaukat và cộng sự thử, gom theo đoạn văn (paragraph-group) đạt nDCG@5 khoảng 0,459. Con số này cao hơn cách để LLM tự dò ranh giới (0,415) và bỏ xa cắt cố định theo ký tự (0,244). Cần lưu ý nghiên cứu này chỉ dùng một judge LLM và không kiểm soát token ([arXiv 2603.06976](https://arxiv.org/html/2603.06976) · KS, preprint · [HTML]).

### Khối nguyên, đường dẫn mục và metadata đúng, với điều kiện embed toàn văn

**Khối nguyên.** Không cắt bảng và đưa bảng gốc cho LLM đọc là cách làm phổ biến. Unstructured mở một chunk mới cho mỗi bảng, "preserving the entire table", và lưu `text_as_html` cho phần tử bảng ([Unstructured docs](https://docs.unstructured.io/open-source/concepts/document-elements) · TL · [mở trang]). Trong paper của chính họ trên FinanceBench (141 câu, chấm tay), chunk theo element đạt **53,19% so với 48,23% của Base 512 token** ([arXiv 2402.05131](https://arxiv.org/html/2402.05131) · VENDOR · [HTML]). Tuy vậy, paper không có cấu hình element nào không kèm metadata, nên không tách được phần đóng góp của cấu trúc khỏi phần của metadata. Mẫu multi-vector của LangChain embed bản tóm tắt bảng để tìm, rồi trả bảng thô cho bước tổng hợp ([LangChain](https://www.langchain.com/blog/semi-structured-multi-modal-rag) · YK · [mở trang]).

Ca Uber Genie cho thấy điều này ở production. Nguyên nhân chính gây "significant accuracy gaps" là loader PDF làm mất cấu trúc bảng. Cách sửa: cho LLM chuyển bảng sang markdown và gắn metadata để chunk bảng không bị cắt. Uber báo câu trả lời chấp nhận được tăng tương đối 27%, khuyên sai giảm tương đối 60%, nhưng không công bố số tuyệt đối ([Uber](https://www.uber.com/us/en/blog/enhanced-agentic-rag/) · VENDOR, tự báo · [toàn văn]).

C-1 lệch chuẩn ở chỗ chunk bảng đứng riêng, chỉ mang 2 câu trước và 2 câu sau, **không mang heading**. Bảng thường đứng ngay sau heading chứ không sau văn xuôi, nên `context_before` dễ rỗng (SL). Regex tách câu `(?<=[.!?])\s+` còn gãy ở "TP.HCM" và "v.v." ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đọc code).

Bảng quá lớn còn đụng trần độ dài. C-1 cắt chữ đem embed ở 12.000 ký tự; ví dụ trên model card của bge-reranker-v2-m3 dùng `max_length=512` ([Hugging Face](https://huggingface.co/BAAI/bge-reranker-v2-m3) · TL · [mở trang]). Cách "chia theo nhóm hàng, lặp lại hàng tiêu đề" được dùng nhiều, nhưng đợt này không tìm được nguồn nào đo nó, nên vẫn là chưa đo. Muốn biết thì A/B trên lớp câu hỏi về bảng trong corpus của mình.

**Đường dẫn mục.** Ghép đường dẫn mục vào chữ embed có bằng chứng tốt hơn người ta tưởng, và rẻ hơn lựa chọn thay thế nổi tiếng. Contextual Retrieval của Anthropic ghép vào mỗi chunk 50–100 token ngữ cảnh do Claude 3 Haiku viết riêng cho chunk đó ([Anthropic](https://www.anthropic.com/news/contextual-retrieval) · VENDOR, tiếng Anh, chỉ đo recall@20 · [đã đọc]):

| Cấu hình | failure@20 | So với baseline |
|---|---|---|
| Baseline | 5,7% | |
| Contextual embedding | **3,7%** | −35% |
| + contextual BM25 | 2,9% | −49% |
| + rerank | 1,9% | −67% |

Chi phí khoảng 1,02 USD mỗi triệu token tài liệu nhờ prompt caching. Cũng bài đó ghi "adding generic document summaries gave very limited gains".

Bằng chứng quyết định cho C-1 là nghiên cứu độc lập có đăng ký trước của Mangla (bản v4; v1–v2 đã rút). Với retriever mạnh, **tiền tố đường dẫn mục (miễn phí) thắng enrichment bằng LLM 7B từ +3,4 đến +6,3 điểm**. Enrichment chỉ hơn tiền tố +5,5 recall trên Qasper với hybrid. Trên FreshStack nó chỉ hơn +2,7, và mức này mất ý nghĩa sau hiệu chỉnh Holm. Khi retriever là BM25 thì enrichment hơn +8,7. Contextual retrieval cho kết quả ngang enrichment nhưng tốn **5,8–8,7 lần token đầu vào**. Lời khuyên của tác giả là "upgrade the retriever first, chunk at headers, and enrich mainly for lexical retrieval" ([arXiv 2603.23533](https://arxiv.org/abs/2603.23533) · ĐL, đăng ký trước · [HTML]).

Với tiếng Việt, bài VLSP 2025 của FPT IS chunk văn bản luật theo cấp điều → khoản/điểm, gắn đường dẫn và metadata. Trên hơn 2.000 văn bản, với BGE-M3 + BGE-Reranker-v2-M3, cách này đạt **P = R = 0,7981**, còn bỏ hai bước đó thì chỉ được P 0,4341, R 0,4992. Ablation gộp chung metadata với chunking nên không tách được phần đóng góp của riêng đường dẫn ([ACL 2025.vlsp-1.18](https://aclanthology.org/2025.vlsp-1.18.pdf) · KS · [PDF]). Lỗi của C-1 lại rơi đúng vào chỗ tiếng Việt cần nhất: heading **bị chặn ở H3**, nên Điều > Khoản > Điểm (H4, H5) bị dồn vào một cấp, và chữ heading không nằm trong chunk text ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đọc code).

**Narrate-then-embed.** Đây là ý duy nhất bị bác thẳng. Anthropic ghi "summary-based indexing performed poorly", dù không công bố bảng số cho kết luận này ([Anthropic](https://www.anthropic.com/news/contextual-retrieval) · VENDOR · [đã đọc]). Dense retriever vốn yếu với thực thể hiếm: trên EntityQuestions, **BM25 đạt 71,2% so với 49,7% của DPR** ([ACL Anthology](https://aclanthology.org/2021.emnlp-main.496/) · KS · [mở trang]). Bản tóm tắt 1–2 câu có xu hướng đánh rơi đúng những token đó (SL).

Mọi thiết kế chuyên gia tìm được đều **giữ toàn văn trong index**. Anthropic ghép ngữ cảnh vào chunk thô. Doc2Query nối truy vấn sinh ra vào tài liệu, và lọc bỏ các bản mở rộng bị ảo giác giúp tăng hiệu quả tới 16% ([arXiv 2301.03266](https://arxiv.org/abs/2301.03266) · KS · [mở trang]). Multi-vector thêm vector tóm tắt đặt cạnh tài liệu thô.

Ca hỏng của chính C-1: chunk chứa "Gemini 2.5 Flash" có trong Qdrant mà vector search không đưa lên. Triệu chứng được chữa bằng BM25, còn quan hệ nhân quả với narrator chỉ ghi "nghi, CHƯA ĐO". App Streamlit lại bỏ hẳn narrator, nên app và bộ đánh giá index theo hai cách khác nhau ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đọc code). Cách kiểm đúng cho ragbot và EAIS là A/B ba cách embed (chỉ tóm tắt, toàn văn, toàn văn + tóm tắt) với BM25 tắt, trên lớp câu hỏi có mã định danh, ở cùng ngân sách token. Narrator đáng giữ ở một chỗ: mô tả cho khối không phải chữ như bảng và ảnh, đúng nơi LangChain và Unstructured dùng tóm tắt (SL).

**Metadata.** Lược đồ 28 trường của C-1 gần như trùng một-một với bộ trường Unstructured trả về sẵn: `page_number`, `coordinates`, `parent_id`, `category_depth`, `text_as_html`, `languages`, `orig_elements` ([Unstructured docs](https://docs.unstructured.io/open-source/concepts/document-elements) · TL · [mở trang]). C-1 thêm các trường truy vết (`ingest_run_id`, `chunker_version`, `override_reason`), và chính các trường này giúp chẩn đoán được mã lỗi `CHUNK_BOUNDARY` hay `METADATA_LOSS`. Barnett và cộng sự rút từ ba ca triển khai rằng "adding meta-data improves retrieval" ([arXiv 2401.05856](https://arxiv.org/html/2401.05856) · YK từ ca thật · [toàn văn]). Chưa có nghiên cứu nào đo nên lưu bao nhiêu trường.

Bẫy nằm ở vận hành. LlamaIndex mặc định đưa mọi metadata vào cả chữ đem embed lẫn chữ đưa LLM; muốn loại thì phải khai từng khoá bằng `excluded_embed_metadata_keys` ([LlamaIndex](https://docs.llamaindex.ai/en/stable/api_reference/schema/) · TL · [mở trang]). Một người làm nghề còn báo rằng hash của node tính cả metadata biến động, nên đổi một trường là phải embed lại nội dung không đổi ([blog](https://sebastiantirelli.com/writing/llamaindex-embedding-churn/) · YK · [mở trang]). Quy tắc rút ra: mỗi trường phải được quyết rõ là đem embed, đưa LLM, hay chỉ để lọc và gỡ lỗi; trường biến động không bao giờ vào chữ embed hay vào hash (SL).

### Hybrid và rerank đúng hướng, phép trộn và ngưỡng thì sai

Thêm kênh lexical là một trong những can thiệp có nhiều bằng chứng nhất. Ngoài con số −49% so với −35% của Anthropic, Microsoft báo hybrid RRF hơn vector-only ở cả ba bộ dữ liệu (NDCG@3 trên dữ liệu khách hàng: 48,4 so với 43,8). Trang gốc trả lỗi 403, nên các số này chỉ đến từ đoạn trích và **chưa được đối chiếu** ([Microsoft](https://techcommunity.microsoft.com/blog/azure-ai-foundry-blog/azure-ai-search-outperforming-vector-search-with-hybrid-retrieval-and-reranking/3929167) · VENDOR · [snippet]). Tác giả BGE-M3 tự đo trên MIRACL: dense 69,2, dense + sparse 70,4, cả ba biểu diễn 71,5. Với tài liệu dài (MLDR), **sparse thắng dense 9,7 điểm** (62,2 so với 52,5) ([arXiv 2402.03216](https://arxiv.org/html/2402.03216v5) · KS, tác giả model tự chạy · [đã đọc]).

Với tiếng Việt, bức tranh chia theo miền. Trên MKQA tiếng Việt, hybrid bên trong BGE-M3 gần như không thêm gì: Recall@100 dense 76,6, cả ba biểu diễn 76,9 (cùng nguồn). Trên văn bản luật thì tín hiệu lexical mạnh: BM25 đạt MRR@10 51,53 trên Legal Zalo 21, không xa BGE-M3 gốc 64,43 ([arXiv 2412.00657](https://arxiv.org/html/2412.00657) · KS · [đã đọc]). Các benchmark luật Việt đều xếp hybrid lên đầu. Benchmark đa miền ở EACL 2026 Findings ghi các hybrid nội suy tuyến tính "consistently occupy leading positions" ([ACL Anthology](https://aclanthology.org/2026.findings-eacl.110v2.pdf) · KS · [snippet]). ViLegalExpert báo hybrid đạt F1 18,06, BM25 16,03, dense 12,40 ([arXiv 2609.39189](https://arxiv.org/pdf/2609.39189) · KS · [snippet]). Một repo thi DSC 2026 báo `0,7·dense + 0,3·BM25` đạt 0,8633, dense 0,8307, BM25 0,8112 ([GitHub](https://github.com/nlmhoagn/LawRetrieval) · đội thi tự báo · [mở trang]).

**Phép trộn.** Vấn đề của C-1 nằm ở phép trộn, không ở ý hybrid. C-1 tính `0,65·cosine + 0,35·(bm25/bm25_max) + 0,12·thưởng`, tức BM25 chỉ chia cho max còn cosine để thô ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đọc code). Đây đúng là ca tài liệu Qdrant cảnh báo: điểm dense (bị chặn) và BM25 (không bị chặn) "live on different scales that also shift per query". Vì vậy một alpha cố định trên điểm thô sẽ bị chi phối bởi retriever nào có độ lớn thô lớn hơn ở từng truy vấn ([Qdrant](https://qdrant.tech/documentation/concepts/hybrid-queries/) · TL · [đã đọc]).

Bản thân họ tổ hợp có trọng số thì không sai. Bruch, Gai và Ingber cho thấy convex combination **thắng RRF cả trong lẫn ngoài miền**, ít nhạy với cách chuẩn hoá, và chỉ cần ít mẫu để chỉnh tham số duy nhất của nó; ngược lại, RRF nhạy với tham số của chính nó ([arXiv 2210.11934](https://arxiv.org/abs/2210.11934) · KS · [đã đọc]). Nhưng nghiên cứu "Fusion Tax" (7 bộ BEIR; BM25, 5 dense encoder, SPLADE, một cross-encoder) cho thấy ngay cả phép trộn tốt nhất, nội suy điểm nghiêng về dense, vẫn **xếp tài liệu đúng thấp hơn thành phần mạnh hơn ở 13–48% truy vấn**, và thấp hơn dense-only ở 8–21%, dù thắng trung bình ở mọi corpus. RRF chịu "thuế" nặng hơn ở những nơi dense rõ ràng mạnh hơn, và "không trộn" cũng là một kết quả hợp lệ ([arXiv 2610.30612](https://arxiv.org/abs/2610.30612) · ĐL · [đã đọc]).

Hằng số RRF cũng không mang từ hệ này sang hệ khác được. Qdrant mặc định k = 2, hạng đếm từ 0 ([Qdrant](https://qdrant.tech/documentation/concepts/hybrid-queries/) · TL · [đã đọc]); Azure dùng k = 60 ([Azure](https://learn.microsoft.com/en-us/azure/search/hybrid-search-ranking) · TL · [đã đọc]). ragbot v2 từng mắc đúng lớp lỗi này: điểm `ILIKE` cộng thẳng vào cosine, câu 10 từ được cộng tới +1,5, và "em" khớp với "kem" ([ghi chú quyết định RAG](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md) · NỘI BỘ).

**Thưởng khớp mã và chỉ mục BM25.** Phần thưởng khớp mã định danh không có đối chứng công bố nào. Mẫu có nguồn là **tokenizer giữ nguyên số hiệu điều luật**, cộng với tách từ. Một benchmark LLM luật Việt dùng "legal-specific tokenization that preserves article numbers and legal references", cộng PhoBERT dense và exact match của Elasticsearch, trộn bằng RRF ([arXiv 2512.14554](https://arxiv.org/html/2512.14554v5) · KS · [snippet]). Một repo RAG luật Việt ghi rằng Underthesea cắt "59/2020/QH14" thành nhiều mảnh. Vì vậy họ tách tham chiếu luật ra trước, chuẩn hoá NFC và vị trí dấu thanh, rồi mới tách từ ([GitHub PR](https://github.com/Banh-Van-Hiep/vietnamese-legal-rag/pull/25) · YK · [snippet]).

Bộ kích hoạt thưởng của C-1 là regex `\b[a-zA-Z]+(?:\s+[0-9][\w.\-]*)(?:\s+[a-zA-Z][\w.\-]*)*\b` với cờ `IGNORECASE` (`adapchunk/retriever.py:16-19`). Tôi chạy đúng regex đó, đọc thẳng từ tệp nguồn, bằng Python trên 9 chuỗi mẫu ([đo 23/11]; chạy lại: `python3 -I -B ~/application/notes/du-lieu/nghien-cuu-20261123/thu_regex_c1.py <retriever.py>`).
- "Điều 5", "Khoản 2 Điều 5", "Nghị định 15/2020", "Thông tư 09/2020", "theo Điều 35 Luật 134": **không khớp chuỗi nào**. Lý do: `\b` của Python hiểu Unicode, nên giữa "ề" và "u" không có ranh giới từ, và từ có dấu không bao giờ khớp `[a-zA-Z]+`.
- Khớp: "Gemini 2.5 Flash", "Luat 59", "Dieu 5".
- "Thong tu 09/2020" chỉ khớp "tu 09", vì "/" không nằm trong `[\w.\-]`.

Regex này chỉ quyết định hai việc: **đổi trọng số** sang lexical, và nhánh thưởng khớp nguyên cụm. Với số hiệu văn bản có dấu, cả hai đều không bao giờ bật. Phần thưởng còn một nhánh thứ ba: tỉ lệ token "giống mã" (token có chữ số, dấu chấm hoặc gạch ngang) xuất hiện trong chunk. Tôi chạy thật hàm `_exact_entity_bonus` trên 4 câu hỏi, mỗi câu với 3 chunk ([đo 23/11]; script `thu_bonus_c1.py` cùng thư mục). Kết quả: chunk đúng được 1,00; chunk của **văn bản khác** chỉ trùng chữ số cũng được 1,00; chunk đối chứng không trùng số được 0,00. Lý do là token được so bằng chuỗi con, nên "Điều 5" khớp mọi chunk có chữ số 5, còn "Thông tư 09/2020" khớp cả "Nghị định 09/2020". Kết luận đúng: thưởng có bật, nhưng **không phân biệt được** văn bản đúng với văn bản sai, đúng ở loại thực thể nó cần nhất. Làm lại thì phải so đủ cặp loại văn bản và số hiệu, có ranh giới token, sau khi chuẩn hoá dấu.

Bản trước của đoạn này ghi "bật hay không tuỳ chữ cái cuối". Câu đó sai, vì lúc ấy tôi thử phần đầu regex bằng `grep -oP` ở locale C, và ở chế độ byte `\b` của grep coi byte ngoài ASCII là ký tự không thuộc từ, nên "Điều 5" khớp "u 5". Người soát độc lập chỉ ra lỗi này và kết luận "không bao giờ bật". Kết luận đó đúng với regex, nhưng chưa đúng với cả phần thưởng.

Chỉ mục BM25 của C-1 dựng bằng cách quét cả collection, cache theo tên collection, và **không bao giờ được làm mới**. Với một Retriever sống lâu, tài liệu tải lên sau lần truy vấn đầu vì thế vô hình với kênh lexical. `app.py` của C-1 tránh được nhờ dựng lại Retriever mỗi lần tải tệp, nhưng một server dùng lại thư viện thì không. Đây là lỗi hỏng âm thầm, chỉ thấy được bằng phép đếm số tài liệu trong chỉ mục lexical so với số trong collection ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · đọc code 23/11: `retriever.py:43, 222, 263`, không chỗ nào xoá cache; `app.py:848`).

**Rerank.** Rerank cross-encoder có lợi rõ khi tầng truy hồi đầu chưa mạnh. Ở Anthropic, failure@20 giảm từ 2,9% xuống 1,9% (VENDOR · [đã đọc]). Microsoft báo semantic ranker kéo NDCG@3 trên dữ liệu khách hàng từ 48,4 lên 60,1 (VENDOR · [snippet], chưa đối chiếu). BEIR xếp rerank và late-interaction có điểm zero-shot trung bình tốt nhất, đổi lại tốn tính toán ([arXiv 2104.08663](https://arxiv.org/abs/2104.08663) · KS · [đã đọc]). Nhưng giá trị của rerank phụ thuộc vào retriever tầng đầu. Trên HAKARI-Bench, tính trên mọi tác vụ, bge-reranker-v2-m3 (63,07) còn **hơi dưới** dense tốt nhất ([arXiv 2606.22778](https://arxiv.org/pdf/2606.22778) · KS · [snippet]). Vì vậy rerank cần A/B có nhánh "không rerank" trên corpus thật (SL).

**Ngưỡng 0,5.** Ngưỡng của C-1 sai về nguyên tắc. Model card ghi `compute_score` trả **logit không bị chặn**, ví dụ −5,65; chỉ khi đặt `normalize=True` điểm mới qua sigmoid về [0, 1] (0,0035 cho cùng cặp đó). Model card không đưa hướng dẫn ngưỡng nào ([Hugging Face](https://huggingface.co/BAAI/bge-reranker-v2-m3) · TL · [mở trang]). Cohere, dù điểm đã chuẩn hoá về [0, 1], vẫn ghi điểm là "query dependent" và không tuyến tính. Họ khuyên hiệu chỉnh bằng 30–50 truy vấn đại diện, mỗi truy vấn kèm một tài liệu liên quan ở mức biên ([Cohere](https://docs.cohere.com/docs/reranking-best-practices) · TL · [mở trang]). Ngưỡng 0,5 đặt trên logit tương đương sigmoid ≈ 0,62: một mốc tuỳ ý, có thể trả về 0 chunk hoặc rất nhiều chunk (SL, phép tính).

Kinh nghiệm EAIS đi cùng chiều. Ngưỡng rerank 0,19 chặn được 7/12 câu ngoài chủ đề, nhưng câu hỏi về một mục không tồn tại dao động 0,212 ↔ 0,179 giữa hai lần chạy. Lỗi chỉ hết khi thêm phép kiểm tất định `missingSections`: 0/94 câu bị chặn oan, 18 đột biến đều bị bắt ([ghi chú quyết định RAG](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md) · NỘI BỘ).

Còn một điểm C-1 chưa kiểm: chunk dài tới 1.000 từ mà chấm bằng reranker 512 token thì chỉ phần đầu được chấm (SL). Cách kiểm: đọc giá trị `max_length` mặc định của FlagEmbedding, rồi chấm một chunk dài có câu then chốt nằm ở cuối.

### Prompt và khung lỗi khớp hướng dẫn, nhưng thiếu khâu kiểm máy móc

**Prompt.** Mọi luật trong prompt của C-1, trừ luật giữ cấu trúc Điều → Khoản → Điểm, đều có bản tương ứng trong hướng dẫn chính chủ của Anthropic. Hướng dẫn đó cho phép nói "không biết", chỉ dùng tài liệu được cấp, trích nguyên văn trước khi trả lời tài liệu dài, và đòi "if it can't find a quote, it must retract the claim". Chính trang đó ghi các kỹ thuật này "don't eliminate them entirely", và không đưa số đo hiệu ứng nào ([Claude docs](https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/reduce-hallucinations) · TL/VENDOR · [mở trang]).

C-1 dặn trích dẫn nhưng không **kiểm** trích dẫn, trong khi bằng chứng cho thấy trích dẫn hay sai. ALCE thấy model tốt nhất trên ELI5 vẫn thiếu hỗ trợ trích dẫn đầy đủ **50% số lần** ([arXiv 2305.14627](https://arxiv.org/abs/2305.14627) · KS · [đã đọc]). Nghiên cứu Stanford/Yale tách hẳn thành một lớp lỗi riêng ca "misgrounded": dẫn nguồn có thật, nhưng nguồn không đỡ mệnh đề ([arXiv 2405.20362](https://arxiv.org/pdf/2405.20362) · ĐL · [đọc một phần, khoảng 100k/169k ký tự; định nghĩa "misgrounded" nằm trong phần đã đọc]). Khâu kiểm claim–quote là nâng cấp rẻ và máy móc, nhưng chính bộ kiểm cũng sai. Trên LLM-AggreFact, MiniCheck-FT5 đạt balanced accuracy 74,7% và GPT-4 đạt 75,3% ([arXiv 2404.10774](https://arxiv.org/pdf/2404.10774) · KS · [trích]). Nghĩa là khoảng một phần tư phán định "có được hỗ trợ hay không" là sai, nên bộ kiểm phải được đo trên nhãn người trước khi dùng làm cổng.

**Khung lỗi.** Khung 8 mã lỗi của C-1 khớp với 7 điểm hỏng của Barnett, và ở một mặt còn đầy đủ hơn. Barnett bắt đầu từ truy hồi; C-1 có thêm `OCR_PARSE`, `CHUNK_BOUNDARY`, `METADATA_LOSS` ở phía nạp, đúng nơi ca Uber hỏng ([arXiv 2401.05856](https://arxiv.org/html/2401.05856) · YK từ 3 ca · [toàn văn]). Ngược lại, C-1 thiếu ba mã phía trả lời (SL, đối chiếu định nghĩa). Đó là FP3, tức tài liệu đã lấy về nhưng bị bỏ trước khi vào ngữ cảnh, đúng thứ ngưỡng rerank và `top_k = 3` gây ra; FP5, sai định dạng; và FP6, sai độ cụ thể. Barnett còn nhấn mạnh "validation of a RAG system is only feasible during operation". Nghĩa là khung lỗi phải chạy trên trace production, không chỉ trên 120 câu thử.

## Chunking theo cấu trúc đáng tiền, còn chọn chiến lược theo tài liệu chưa thắng baseline tốt

### Trên tài liệu liền mạch, cắt cố định ngang hoặc hơn semantic chunking

Các benchmark có kiểm soát đồng ý ở một điểm: trên tài liệu thật, cửa sổ cố định hoặc recursive khoảng 200–512 token ngang hoặc hơn semantic chunking dựa trên embedding. Ngoài kết quả của Qu và cộng sự đã nêu ở trên, có thêm ba nguồn. Śmigielski và cộng sự (Đại học Wrocław; 8 bộ dữ liệu; bge-m3 + bge-reranker-v2-m3) thấy fixed 512/50 đạt Acc@5 87,71, recursive semantic đạt 89,36, và kết luận "advanced methods give at most marginal gains" ([arXiv 2606.00881](https://arxiv.org/html/2606.00881) · ĐL · [HTML]). Taiwo và Yusoff, trên 60 tài liệu dầu khí, xếp semantic đứng cuối gần như mọi metric, với MRR 0,557 so với 0,575 của fixed ([arXiv 2603.24556](https://arxiv.org/abs/2603.24556) · KS · [PDF]). PIC (Findings ACL 2025) thấy semantic chỉ nhỉnh fixed ở Hits@5 trung bình (56,0 so với 54,5), nhưng thua hẳn trên SQuAD (EM 28,3 so với 33,8) ([ACL 2025](https://aclanthology.org/2025.findings-acl.422.pdf) · KS · [PDF]).

Chroma, một vendor vector DB, đo ở mức token ([Chroma](https://www.trychroma.com/research/evaluating-chunking) · VENDOR · [HTML]):

| Cấu hình | Recall | Ghi chú |
|---|---|---|
| Recursive 200 token, không overlap | 88,1% | precision 7,0% |
| Recursive 800 token, overlap 400 | 85,4% | precision 1,5% |
| Semantic mặc định kiểu Kamradt | 83,6% | |
| LLM chunker GPT-4o | 91,9%, cao nhất | IoU 3,9 so với 6,9 của recursive 200; mất "tens of minutes" |

Độ lệch chuẩn của recall là ±25–37 điểm, lớn hơn mọi khác biệt trong bảng.

Cần cảnh giác với blog tóm tắt. PremAI và Firecrawl gán con số 91,9% cho "semantic chunking", nhưng 91,9 là của LLM chunker. Con số FloTorch "semantic 54% so với recursive 69%" chỉ có qua nguồn thứ cấp, không tìm được bản gốc ([PremAI](https://www.premai.io/blog/rag-chunking-strategies-the-2026-benchmark-guide/) · VENDOR thứ cấp · [snippet]). Báo cáo này không dùng hai con số đó làm bằng chứng.

Về kích thước chunk, ba nguồn đi cùng chiều. Wang và cộng sự thấy 256–512 token tốt nhất trên một báo cáo 10-K: faithfulness 97,59 ở 512 token so với 80,37 ở 2048, do LLM chấm ([arXiv 2407.01219](https://arxiv.org/html/2407.01219) · KS · [HTML]). Bhat và cộng sự thấy chunk nhỏ hợp với câu trả lời khu trú: SQuAD R@5 đạt 0,8742 ở 64 token và tụt còn 0,7113 ở 1024. Chunk lớn hợp với câu trả lời phân tán: NarrativeQA tăng từ 0,1079 lên 0,2695 ([arXiv 2505.21700](https://arxiv.org/html/2505.21700v2) · KS · [HTML]). Bennani và Moslonka (ghi chú chỉ đọc abstract) thấy overlap "no measurable benefit", và chất lượng có "vách" sau khoảng 2,5 nghìn token ngữ cảnh ([arXiv 2601.14123](https://arxiv.org/abs/2601.14123) · KS · [HTML]).

### Cấu trúc thắng ở luật, tài chính và kỹ thuật, nhưng thường là trước baseline yếu

Chunk theo cấu trúc là hướng cho kết quả nhất quán nhất ở các miền tài liệu có cấu trúc. Taiwo và Yusoff đo structure-aware theo H1/H2/H3 ([arXiv 2603.24556](https://arxiv.org/abs/2603.24556) · KS · [PDF]):

| Chiến lược | MRR | NDCG@3 | MAP@5 | F1@5 |
|---|---|---|---|---|
| Structure-aware (H1/H2/H3) | **0,644** | **0,409** | 0,117 | 0,152 |
| Recursive 1024/100 | 0,589 | 0,398 | 0,124 | 0,184 |
| Fixed 512 ký tự | 0,575 | 0,366 | 0,124 | 0,183 |

Structure-aware dẫn ở MRR và NDCG nhưng **thua** ở MAP@5 và F1@5. Với bản vẽ P&ID, mọi phương pháp chỉ dựa trên chữ đều hỏng (MRR 0,049–0,106).

StrucChunk mô hình hoá văn bản luật thành một DAG điều khoản có giải tham chiếu chéo, rồi truy hồi bằng BM25 + BGE-M3 trộn RRF. Tác giả báo Recall@5 trên CrPC tăng từ 0,557 lên 0,804, trong đó chunking chiếm 88% mức tăng. Char-Recall@8 trên LegalBench-RAG là 48,18% so với 23,59%, và HR@5 trên bộ tiếng Thái NitiBench là 0,856 so với 0,594. Ghi chú chỉ đọc abstract, và đối chứng là baseline do tác giả tự chọn ([arXiv 2610.26313](https://arxiv.org/abs/2610.26313) · KS · [HTML], chỉ abstract).

Phép thử khó nhất cho luận điểm "cấu trúc thắng" đến từ Mangla. Trên FreshStack, chunk theo header thắng cửa sổ 512 ký tự nhưng **thua cửa sổ 256 token có overlap** ([arXiv 2603.23533](https://arxiv.org/abs/2603.23533) · ĐL · [HTML]). Nghĩa là lợi thế cấu trúc có thật ở văn bản luật và báo cáo, nhưng với văn bản kỹ thuật dạng hỏi đáp thì một cửa sổ token đã chỉnh tốt có thể đuổi kịp.

**Proposition** là kỹ thuật duy nhất được chứng minh có lợi **dưới ngân sách token cố định**. Dense X tăng EM@500 từ +2,7 đến +4,1 điểm. Lợi lớn với retriever không giám sát (SimCSE Recall@5 tăng từ 34,3 lên 46,3), nhỏ với retriever có giám sát (GTR từ 65,2 lên 68,0) ([arXiv 2312.06648](https://arxiv.org/html/2312.06648) · KS · [HTML]). Đổi lại, nó tốn khoảng 500 giờ GPU để xử lý Wikipedia và sinh số đơn vị index gấp 6,2 lần. Nó còn **sụp trên tiếng Ba Lan**: Acc@5 trên PoQuAD chỉ 25,80, trong khi các phương pháp khác đạt 88–98 ([arXiv 2606.00881](https://arxiv.org/html/2606.00881) · ĐL · [HTML]). Đây là rủi ro trực tiếp cho tiếng Việt (SL).

**Late chunking** của Jina báo lợi tương đối 2,70–3,63% ([arXiv 2409.04701](https://arxiv.org/html/2409.04701) · VENDOR · [HTML]). Nhưng một bản đo độc lập thấy **BGE-M3 sụp từ NDCG@5 0,246 xuống 0,070** trên NFCorpus, và Stella tụt từ 0,630 xuống 0,503 trên MS MARCO ([arXiv 2504.19754](https://arxiv.org/html/2504.19754) · ĐL · [HTML]). BGE-M3 là nền của hầu hết stack tiếng Việt, nên không nên thử late chunking trước khi các tầng khác ổn định (SL).

### Nghiên cứu duy nhất về chọn theo tài liệu chỉ thắng cấu hình mặc định

Ekimetrics (LREC 2026) là bằng chứng trực tiếp duy nhất cho ý "chọn chiến lược theo từng tài liệu". Họ chọn bằng 5 metric nội tại, không bằng LLM. Corpus gồm 33 PDF, khoảng 1,18 triệu token, thuộc các mảng kỹ thuật, pháp lý và khoa học xã hội. Bộ chọn giao page-level cho 48% số tài liệu và recursive s = 1100 cho 42%. Pipeline là BM25 top-50 + Qwen3-Embedding-4B top-50, rerank còn top-10, rồi GPT-4.1 sinh câu trả lời. Kết quả ([LREC 2026](https://aclanthology.org/2026.lrec-1.903.pdf) · KS · [PDF]):

| Chỉ số | Adaptive | Recursive mặc định của LangChain | Page thô |
|---|---|---|---|
| Retrieval Completeness | **67,68** | 58,08 | 59,09 |
| Answer Correctness | 78,01 | 70,11 | 73,33 |

Ghi chú nghiên cứu đã tự kiểm PDF và tìm ra ba chỗ phải trừ đi (cùng nguồn). Thứ nhất, con số "72% (from 62-64%)" ở abstract thực ra là hàng Mean, không phải Answer Correctness. Thứ hai, Answer Correctness **bỏ qua các câu mô hình từ chối trả lời**, nên mẫu số là 65 câu cho Adaptive nhưng chỉ 49 câu cho baseline, trên tổng 99 câu. Thứ ba, phương pháp đơn có điểm nội tại cao nhất, recursive s = 1100, **không được chạy** làm baseline RAG. Ngoài ra, chỉ Retrieval Completeness có kiểm định thống kê (Wilcoxon p < 0,05), và cả 99 câu hỏi đều do GPT-4.1 vừa sinh vừa chấm. Điểm mạnh đáng ghi nhận: kích thước chunk trung bình gần nhau (669–773 token, top-10), nên lợi thế không đến từ việc nhồi thêm ngữ cảnh.

Kết luận đúng mức: chọn theo tài liệu thắng cấu hình mặc định chưa chỉnh. Nó có thắng phương pháp đơn tốt nhất đã chỉnh hay không thì **chưa đo**. Ghi chú quyết định trước đây của chủ máy viết rằng "Ekimetrics tự chọn metric rồi tự chấm trên chính metric đó, và chỉ hơn +0,39 pp". Con số đó khớp với mức chênh nội tại 0,4–2,4 điểm giữa các phương pháp dẫn đầu mà ghi chú chunking đọc được trong PDF (SL, đối chiếu hai ghi chú).

Động cơ của ý chọn theo tài liệu thì có thật: cấu hình tối ưu đổi theo bộ dữ liệu và theo ngành. Ở NVIDIA, page-level tốt nhất cho KG-RAG, 1024 token tốt nhất cho FinanceBench, 512 token cho Earnings ([NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/) · VENDOR · [HTML]). Ở Shaukat, dynamic token-size tốt nhất cho sinh học, y tế, vật lý, còn paragraph-group tốt nhất cho pháp lý ([arXiv 2603.06976](https://arxiv.org/html/2603.06976) · KS · [HTML]). Nhưng đòn bẩy thực dụng là phân loại theo **loại tài liệu** (có bảng không, có heading không, trang có mang nghĩa không) rồi chỉnh theo corpus, chứ không phải một phán quyết LLM cho từng tệp (SL).

Một kết quả lâm sàng "adaptive 87% so với fixed 50%" (Gomez-Cabello 2025) chỉ thấy qua đoạn trích. Các blog trích baseline không nhất quán, khi thì 13%, khi thì 50%, nên con số này **chưa kiểm chứng** ([arXiv 2604.17677](https://arxiv.org/pdf/2604.17677) · KS · [snippet]).

### Cùng top-k không phải cùng ngân sách: phần lớn lợi thế là đọc nhiều chữ hơn

Gần như mọi benchmark chunking **cố định top-k, không cố định token**. Khi chunk to hơn, LLM đọc nhiều chữ hơn, nên "chunk to thắng" lẫn với "ngữ cảnh dài thắng". Bảng dưới gom cách các nghiên cứu chính kiểm soát ngân sách.

| Nghiên cứu | Cố định | Hệ quả cho kết luận |
|---|---|---|
| [Qu et al. 2024](https://arxiv.org/html/2410.13070v1) | top-5 | Lượng token thay đổi theo chunker |
| [Chroma 2024](https://www.trychroma.com/research/evaluating-chunking) | top-5/10, precision mức token | Phạt trực tiếp token thừa, nên ưu ái chunk nhỏ |
| [NVIDIA 2025](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/) | top-10 | Page-level đưa vào 10 trang, so với 10 × 128 token |
| [Unstructured 2024](https://arxiv.org/html/2402.05131) | top-10 | Chipper Aggregation truy hồi tốt nhất nhưng vượt giới hạn token của GPT-4 |
| [Taiwo & Yusoff 2026](https://arxiv.org/abs/2603.24556) | top-K | 911 chunk cấu trúc so với 4.014 chunk fixed: độ dài khác hẳn |
| [Ekimetrics 2026](https://aclanthology.org/2026.lrec-1.903.pdf) | top-10 | Độ dài trung bình gần nhau, 669–773 token |
| [Dense X 2024](https://arxiv.org/html/2312.06648) | **token** (EM@100, EM@500) | Lợi của proposition vẫn còn |
| [Śmigielski 2026](https://arxiv.org/html/2606.00881) | top-5, trần 4.000 token | Không chuẩn hoá kích thước chunk |
| [C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) | top-4 | 1.956 từ mỗi câu (fixed) so với 572 (HDT) |

Confound này lớn tới mức nào? Han và cộng sự, trong một nghiên cứu độc lập so RAG với GraphRAG, cho RAG thường được lấy **cùng số token** với GraphRAG trên MultiHop-RAG. Khi đó điểm RAG tăng từ 65,77 lên 71,01, so với 71,17 của GraphRAG: phần lớn khoảng cách vốn là do độ dài ngữ cảnh ([arXiv 2502.11371](https://arxiv.org/html/2502.11371) · ĐL · [F]). RAGChecker quét k ∈ {5, 10, 20} × chunk ∈ {150, 300, 600} và kết luận "given a limited context length, a larger chunk size with a smaller k is preferred" ([arXiv 2408.08067](https://arxiv.org/pdf/2408.08067) · KS · [trích]). Ngược lại, ở cùng top-k chunk to không phải lúc nào cũng thắng: ở Chroma, cấu hình 800/400 có recall **thấp hơn** 200/0 (85,4 so với 88,1) dù mang nhiều token hơn (VENDOR · [HTML]).

Không tìm được nghiên cứu nào chạy cùng một cấu hình ở cả hai chế độ (cùng top-k và cùng token) để chỉ ra một lần đảo chiều. Đây là khoảng trống lớn nhất của tài liệu hiện có. Suy luận từ số chunk (SL) cho thấy kết quả dễ đảo chiều nhất khi cân token là page-level của NVIDIA; structure-aware của Taiwo, vốn có 911 chunk so với 4.014, tức chunk dài hơn nhiều lần mà vẫn thua MAP và F1; và việc Base 512 thắng 128/256 ở FinanceBench. Ngược lại, có bốn kết quả vẫn đứng dù bất lợi về ngân sách: PIC thắng fixed với chunk ngắn hơn (42,8 so với 87,8 từ); Dense X; Ekimetrics; và element-based của Unstructured, với 20.843 chunk so với 16.046 của Base 512 cho cùng 80 tài liệu, tức chunk ngắn hơn.

C-1 là minh hoạ sát nhất. Proposition đọc 1.139 từ mỗi câu mà vẫn kém nhất (0,640), nên chất lượng cắt vẫn có ảnh hưởng. Nhưng khoảng cách 0,829 so với 0,720 giữa fixed và HDT không thể quy cho chunking khi một bên đọc gấp 3,4 lần chữ ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1, đo 23/11).

Thước đo cũng tự nghiêng. Metric kiểu "chunk có chứa đáp án" ưu ái chunk dài; đó là Hits@k, và cả cách C-1 định nghĩa "liên quan" là chung một chuỗi con ≥ 50 ký tự, cho Hit@4 chỉ 0,155–0,250. Precision mức token thì phạt chunk dài. MRR/NDCG và MAP/F1 xếp hạng ngược nhau ngay trên cùng thí nghiệm của Taiwo. Recall và độ chính xác end-to-end cũng có thể đi ngược nhau: LumberChunker có Recall@10 78,16 so với 44,75 của fixed, nhưng Acc@5 chỉ 85,44 so với 87,71 ([arXiv 2606.00881](https://arxiv.org/html/2606.00881) · ĐL · [HTML]).

### Chi phí tăng theo bậc độ lớn, lợi ích thì không

| Phương pháp | Thời gian cắt, chi phí | Lợi đo được |
|---|---|---|
| Fixed, recursive | dưới 1 giây ([Śmigielski](https://arxiv.org/html/2606.00881)); 0,04 giây cho 1,18 triệu token ([Ekimetrics](https://aclanthology.org/2026.lrec-1.903.pdf)) | mốc nền |
| Structure-aware | 911 chunk, index 15 MB, truy hồi 431 ms; fixed là 4.014 chunk, 63,8 MB, 510 ms ([Taiwo](https://arxiv.org/abs/2603.24556)) | MRR +0,07; thua MAP và F1 |
| Semantic | 4,90 phút (Śmigielski); 389 giây (Ekimetrics); 10.685 chunk, 169,7 MB, 846 ms (Taiwo) | 0 hoặc âm trên tài liệu thật |
| Adaptive (Ekimetrics) | 210,66 giây | +9,6 Retrieval Completeness so với cấu hình mặc định |
| LLM chunker | LumberChunker 8,37 giờ; GPT-4o mất "tens of minutes" cho 328 nghìn token ([Chroma](https://www.trychroma.com/research/evaluating-chunking)) | recall cao, Acc@5 thấp hơn |
| Proposition | Dense X 15,05 giờ (Śmigielski); 500 giờ GPU cho Wikipedia; số đơn vị index gấp 6,2 lần ([Dense X](https://arxiv.org/html/2312.06648)) | +2,7 đến +4,1 EM ở cùng token; sụp với tiếng Ba Lan |
| Contextual retrieval | 1,02 USD mỗi triệu token tài liệu, có caching ([Anthropic](https://www.anthropic.com/news/contextual-retrieval)); token đầu vào gấp 5,8–8,7 lần enrichment ([Mangla](https://arxiv.org/abs/2603.23533)) | −35% failure@20 (VENDOR); ngang tiền tố miễn phí khi retriever mạnh (ĐL) |

Trong cùng một nghiên cứu, structure-aware là phương pháp duy nhất vừa rẻ hơn vừa tốt hơn baseline, nên có tỉ lệ chi phí trên lợi ích tốt nhất trong bộ bằng chứng. Proposition và LLM chunker mất 8–15 giờ ngay trên corpus nhỏ, nên khó biện minh cho corpus doanh nghiệp lớn hoặc thay đổi thường xuyên (SL).

Độ trễ end-to-end theo kích thước chunk hầu như chưa ai đo. Con số time-to-first-token 2,0 giây ở chunk 256 so với 7,1 giây ở 1024 chỉ đến từ một blog Splunk dẫn lại NVIDIA ([Splunk](https://www.splunk.com/en_us/blog/artificial-intelligence/chunking-techniques.html) · VENDOR thứ cấp · [snippet]). Với ragbot và EAIS, đây là số chưa đo. Cách đo: quét kích thước chunk ở cùng ngân sách token, ghi p50 và p95 của time-to-first-token.

## Agentic RAG thắng câu đa bước, hoà hoặc thua câu tra cứu đơn

### Naive, advanced, modular: phần lớn lợi ích có trước khi cần tới agent

Khung của Gao và cộng sự là ngôn ngữ chung để nói về các tầng RAG ([arXiv 2312.10997](https://arxiv.org/html/2312.10997v5) · TQ · [đã đọc]). Naive RAG là "Retrieve-Read": làm sạch → chunk → vector → top-K. Advanced RAG thêm hai nhóm tối ưu. Trước truy hồi có độ mịn dữ liệu, cấu trúc index, metadata, mixed retrieval, viết lại và mở rộng truy vấn. Sau truy hồi có rerank đặt mục liên quan nhất ở hai mép prompt, và nén ngữ cảnh. Modular RAG biến các bước thành module thay được (Search, RAG-Fusion, Memory, Routing, Predict, Task Adapter), với các mẫu như Rewrite-Retrieve-Read, HyDE, ITER-RETGEN; FLARE và Self-RAG nằm ở rìa adaptive.

Anthropic vẽ ranh giới tiếp theo bằng một câu: workflow là "LLMs and tools orchestrated through predefined code paths", còn agent là "LLMs dynamically direct their own processes and tool usage" ([Anthropic](https://www.anthropic.com/engineering/building-effective-agents) · TL/YK · [F]). Định nghĩa này trùng với định nghĩa chủ máy đã chốt cho EAIS: workflow là code quyết bước, agent là LLM quyết bước.

Ở các tầng advanced, bằng chứng mạnh nhất nằm ở hai đầu luồng. Ở đầu parsing, OHRBench thấy không công cụ OCR nào đủ tốt để dựng knowledge base chất lượng cao. Nhiễu ngữ nghĩa nặng làm đa số retriever và LLM tụt gần 50%. Edit distance cũng **không dự báo được** chất lượng RAG: MinerU có edit distance thấp hơn Marker mà truy hồi lại kém hơn ([arXiv 2412.02592](https://arxiv.org/abs/2412.02592) · KS · [snippet]). Leaderboard OmniDocBench v1.6 xếp PaddleOCR-VL 0.9B (94,18) và MinerU-2.5 (93,04) trên Marker (78,44); Docling, Unstructured và LlamaParse không có mặt ([OmniDocBench](https://github.com/opendatalab/OmniDocBench) · ĐL · [đã đọc]). Ở đầu ngữ cảnh, "Lost in the Middle" thấy hiệu năng cao nhất khi thông tin liên quan nằm ở đầu hoặc cuối input ([arXiv 2307.03172](https://arxiv.org/abs/2307.03172) · KS · [đã đọc]). LongLLMLingua tăng tới 21,4% trên NaturalQuestions mà dùng ít hơn khoảng 4 lần token ([arXiv 2310.06839](https://arxiv.org/abs/2310.06839) · KS · [đã đọc]).

Biến đổi truy vấn là tầng dễ gây hại nhất. HyDE thắng Contriever ở chế độ zero-shot ([arXiv 2212.10496](https://arxiv.org/abs/2212.10496) · KS · [đã đọc]). Nhưng Weller và cộng sự (EACL 2024 Findings) thấy mở rộng truy vấn bằng LM giúp retriever yếu và thường **làm hại retriever mạnh**, trừ khi corpus khác hẳn định dạng dữ liệu huấn luyện ([ACL Anthology](https://aclanthology.org/2024.findings-eacl.134/) · KS · [snippet]). Một nghiên cứu năm 2026 với SPLADE-v3 thấy chỉ cần giữ trọng số truy vấn gốc α ≥ 0,3 là không cấu hình nào thua baseline ([arXiv 2609.37911](https://arxiv.org/html/2609.37911) · KS · [snippet]). Bài học thiết kế: biến đổi truy vấn phải là **nhánh cộng thêm**, luôn giữ truy vấn gốc làm một nhánh truy hồi (SL).

Viết lại câu hỏi theo lịch sử chat, như C-1 làm với 3 lượt gần nhất, là yêu cầu chức năng của hội thoại nhiều lượt. Tuy vậy, đợt tìm này không thấy số đo nào về lợi hay hại của bước đó, nên vẫn là chưa đo. Cách kiểm: chạy lớp câu hỏi có đại từ hoặc tỉnh lược, một lần có và một lần không có bước viết lại.

### Chạy lại độc lập: IRCoT thắng câu đa bước, FLARE và Self-RAG thua RAG thường

Bằng chứng quan trọng nhất về agentic không đến từ paper gốc mà từ FlashRAG. Nhóm RUC-NLPIR chạy lại khoảng 23 phương pháp dưới **một thiết lập chung**: generator Llama3-8B-instruct (input 2.048 token), retriever e5-base-v2, top-5, cùng prompt. Repo tự ghi rằng thiết lập chung có thể khác thiết lập gốc của từng paper ([FlashRAG](https://github.com/RUC-NLPIR/FlashRAG) · ĐL · [F]).

| Phương pháp | NQ (EM) | TriviaQA (EM) | HotpotQA (F1) | 2Wiki (F1) | PopQA (F1) | WebQA (EM) |
|---|---|---|---|---|---|---|
| Không truy hồi | 22,6 | 55,7 | 28,4 | 33,9 | 21,7 | 18,8 |
| RAG thường, một lượt | 35,1 | 58,9 | 35,3 | 21,0 | 36,7 | 15,7 |
| IRCoT | 33,3 | 56,9 | **41,5** | 32,4 | **45,6** | 20,7 |
| Adaptive-RAG | 35,1 | 56,6 | 39,1 | 28,4 | 40,4 | 16,0 |
| Iter-RetGen | 36,8 | **60,1** | 38,3 | 21,6 | 37,9 | 18,2 |
| FLARE | 22,5 | 55,8 | 28,0 | 33,9 | 20,7 | 20,2 |
| Self-RAG | 36,4 | 38,2 | 29,6 | 25,1 | 32,7 | 21,9 |

Đọc bảng theo loại câu (Δ tính từ bảng [F]). Ở câu tra cứu đơn (NQ, TriviaQA), IRCoT **mất 1,8 và 2,0 điểm** so với RAG thường, còn Adaptive-RAG hoà ở NQ và mất 2,3 ở TriviaQA. Ở câu đa bước, IRCoT thêm **+6,2 ở HotpotQA, +11,4 ở 2Wiki và +8,9 ở PopQA**, Adaptive-RAG thêm +3,8 và +7,4 ở HotpotQA và 2Wiki. FLARE thua RAG thường 12,6 điểm ở NQ và 16,0 ở PopQA; Self-RAG thua 20,7 điểm ở TriviaQA.

Hai chi tiết đáng chú ý. Trên 2Wiki, không truy hồi (33,9) lại thắng RAG thường (21,0), nên "thắng single-pass" chưa chắc đã là "thắng không truy hồi". Và FLARE trên 2Wiki trùng đúng điểm của không truy hồi (33,9). Điều đó gợi ý rằng dưới thiết lập này FLARE gần như không kích hoạt truy hồi (SL; FLARE cần log-prob của token).

Paper gốc cho số đẹp hơn vì đấu với baseline yếu do chính tác giả chọn (KS). FLARE đẩy 2Wiki EM từ 39,4 lên 51,0 với text-davinci-003 và BM25 ([arXiv 2305.06983](https://arxiv.org/html/2305.06983) · KS · [F]). IRCoT báo truy hồi tăng tới 21 điểm và QA tăng tới 15 điểm với GPT-3 ([arXiv 2212.10509](https://arxiv.org/abs/2212.10509) · KS · [F]). CRAG nâng PopQA từ 50,5 lên 54,9 và PubHealth từ 48,9 lên 59,5 trên LLaMA2-7B. Họ dùng một evaluator T5 0,77B đã tinh chỉnh, đạt độ chính xác 84,3%, so với 58,0–64,7% khi dùng ChatGPT làm judge ([arXiv 2401.15884](https://arxiv.org/html/2401.15884) · KS · [F]).

Cũng trong paper CRAG có một phép thử chuyển giao quan trọng. Cài lại Self-RAG bằng prompt trên LLaMA2 chưa huấn luyện thì kết quả **sụp**: PubHealth chỉ 0,7, so với 48,9 của RAG thường. Lý do là reflection token cần đúng critic model đã được huấn luyện (cùng nguồn). Hệ quả: các bản "Self-RAG" hay "CRAG" viết bằng prompt trong tutorial LangGraph không thừa hưởng số đo của paper gốc ([LangChain docs](https://docs.langchain.com/oss/python/langgraph/agentic-rag) · TL · [S]).

FRAMES của Google (824 câu đa bước) cho mức lợi lớn nhất có kiểm soát ([arXiv 2409.12941](https://arxiv.org/html/2409.12941) · KS · [F]):

| Cấu hình | Điểm |
|---|---|
| Không truy hồi | 0,408 |
| BM25 top-4 | 0,474 |
| Đa bước, không lập kế hoạch | khoảng 0,52 |
| **Đa bước có chỉ dẫn lập kế hoạch** (5 vòng, 10 tài liệu mỗi vòng) | **0,66** |
| Oracle | 0,729 |

Ở chế độ oracle, khoảng 80% lỗi còn lại là lỗi suy luận số, đọc bảng và hậu xử lý, chứ không phải lỗi truy hồi.

Search-R1 dùng RL để dạy model tự phát truy vấn, và tự báo hơn RAG +41% tương đối với Qwen2.5-7B ([arXiv 2503.09516](https://arxiv.org/abs/2503.09516) · KS · [F]). Ra ngoài phân phối huấn luyện thì nó sụp: trên BrowseComp-Plus với BM25 chỉ đạt **3,86%**, so với 55,9% của GPT-5 ([arXiv 2508.06600](https://arxiv.org/abs/2508.06600) · ĐL · [F]).

GraphRAG là một nhánh riêng, thắng ở vùng câu hỏi riêng. Edge và cộng sự (Microsoft) thấy global GraphRAG thắng vector RAG về độ đầy đủ ở 72–83% số cặp, trên câu hỏi "sensemaking" về toàn corpus. Nhưng **vector RAG thắng về độ trực tiếp ở mọi phép so**, và câu hỏi cục bộ không được thử. Index khoảng 1 triệu token mất 281 phút với gpt-4-turbo ([arXiv 2404.16130](https://arxiv.org/html/2404.16130) · KS, Microsoft · [F]).

Han và cộng sự, một nghiên cứu độc lập, chia kết quả theo loại câu ([arXiv 2502.11371](https://arxiv.org/html/2502.11371) · ĐL · [F]). RAG thường tốt nhất ở câu đơn NQ, F1 64,78, so với 61,03 của HippoRAG2 và 54,48 của community-global. Graph thắng ở câu so sánh (64,02 so với 57,59) và câu về thời gian (53,34 so với 30,70). Nhưng community-global chỉ trả lời đúng **19,27% câu "null"** (câu không có đáp án), so với 96,01% của RAG, tức nó bịa ra câu trả lời khi lẽ ra phải im. Dựng đồ thị mất 5.560–7.702 giây, so với 135 giây của RAG.

LazyGraphRAG của Microsoft tự báo chi phí index chỉ bằng 0,1% GraphRAG, và truy vấn global rẻ hơn hơn 700 lần với chất lượng tương đương ([MSR](https://www.microsoft.com/en-us/research/blog/lazygraphrag-setting-a-new-standard-for-quality-and-cost/) · VENDOR · [F]). Chính repo microsoft/graphrag nay ghi "largely in maintenance mode" ([GitHub](https://github.com/microsoft/graphrag) · TL · [F]). Đây là tín hiệu từ chính nhà làm rằng GraphRAG đầy đủ hiếm khi đáng chi phí index nếu dùng làm mặc định (SL).

Ở đầu kia của phổ là deep research. OpenAI báo điểm HLE 26,6% (VENDOR · [F]). Trên BrowseComp, điểm tăng từ 1,9% (GPT-4o có duyệt web) lên 51,5%, nhưng câu hỏi được lọc sao cho GPT-4o và o1 không giải được, nên baseline gần 0 là do cách dựng bộ đề ([alphaXiv](https://www.alphaxiv.org/abs/2504.12516) · VENDOR · [S]). Anthropic báo hệ đa agent thắng một agent Opus 4 đơn lẻ tới 90,2% trên eval nội bộ. Họ cũng thấy riêng lượng token đã giải thích 80% phương sai điểm BrowseComp ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system) · VENDOR · [F]).

Gom lại theo loại câu (SL từ các nguồn trên):

| Loại câu | Agentic giúp được bao nhiêu |
|---|---|
| Tra cứu đơn | 0 hoặc âm |
| Thực thể đuôi dài (PopQA) | Lợi chủ yếu đến từ lọc theo độ liên quan (CRAG +4,4), không phải từ nhiều bước |
| Đa bước, ghép điều kiện | +3 đến +12 điểm với 2–5 lần gọi; tới +18,6 khi có lập kế hoạch (FRAMES) |
| So sánh, theo thời gian, hỏi về toàn corpus | Graph hoặc community giúp |
| Câu mơ hồ (ASQA) | FLARE chỉ +1,3; gần như không có bằng chứng agent giải được câu mơ hồ |

### Đa bước tốn 1,4–9 lần độ trễ và hỏng theo những kiểu đã biết

Adaptive-RAG đo chi phí rõ nhất. Trên hỗn hợp 6 bộ dữ liệu, một truy vấn đa bước mất **27,18 giây, so với 3,08 giây** của một bước và 0,35 giây khi không truy hồi. IRCoT tốn 3,33–8,81 lần độ trễ của một bước, tuỳ generator ([arXiv 2403.14403](https://arxiv.org/html/2403.14403) · KS · [F]). CRAG tốn 1,41 lần và Self-RAG khoảng 2,0 lần thời gian mỗi mẫu, chưa tính thời gian truy hồi ([arXiv 2401.15884](https://arxiv.org/html/2401.15884) · KS · [F]). Anthropic ước agent dùng khoảng 4 lần token so với chat, hệ đa agent khoảng 15 lần, nên "economic viability requires high-value tasks" (VENDOR · [F]). OpenAI deep research mất 5–30 phút cho mỗi việc, và gói Plus bị giới hạn 25 truy vấn mỗi tháng ([OpenAI](https://openai.com/index/introducing-deep-research/) · VENDOR · [F]). Độ trễ p95/p99 và chi phí bằng tiền cho mỗi truy vấn trên cùng một model thì **không paper nào báo**. Với ragbot và EAIS, đây là số chưa đo.

Các kiểu hỏng lặp lại giữa các nguồn. Truy hồi thừa thêm nhiễu: trên StrategyQA, FLARE tụt điểm khi truy hồi ở quá khoảng 50% số câu, và riêng việc truy hồi một lần đã làm điểm tụt từ 72,9 xuống 68,6 ([arXiv 2305.06983](https://arxiv.org/html/2305.06983) · KS · [F]). Search-R1-GRPO có 21,10% bước tìm thừa và 42,04% bước lẽ ra phải tìm mà không tìm ([arXiv 2505.17281](https://arxiv.org/abs/2505.17281) · KS · [S]). Tìm nhiều làm giảm khả năng từ chối ở câu không có đáp án, ví dụ từ 52,3% xuống 46,3% ([arXiv 2601.05503](https://arxiv.org/html/2601.05503) · KS · [S]). 47% lỗi của ReAct trên HotpotQA là lỗi suy luận, kể cả vòng lặp, và 23% là tìm không ra thông tin; ReAct một mình (27,4 EM) còn thua CoT (29,4) ([arXiv 2210.03629](https://arxiv.org/html/2210.03629) · KS · [F]). Agent đời đầu của Anthropic sinh tới 50 subagent cho một câu đơn giản, tìm mãi những nguồn không tồn tại, và ưa trang SEO hơn nguồn có thẩm quyền ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system) · VENDOR · [F]).

Hai phát hiện làm đổi thứ tự đầu tư. Thứ nhất, **router mới là nút thắt** của thiết kế phân luồng. Bộ phân loại của Adaptive-RAG chỉ đúng 54,52%, và khoảng 31% câu thật sự đa bước bị đẩy sang đường một bước. Một router oracle sẽ thêm khoảng 9,7 EM (47,70 so với 37,97), nhiều hơn mức lợi của mọi cỗ máy đa bước. Cỡ bộ phân loại, từ 60M đến 770M tham số, gần như không làm đổi kết quả ([arXiv 2403.14403](https://arxiv.org/html/2403.14403) · KS · [F]). Thứ hai, **retriever đặt trần cho agent**. Trên BrowseComp-Plus, chỉ đổi retriever sang Qwen3-Embedding-8B đã đưa GPT-5 từ 55,9% lên 70,1%, **với ít lượt tìm hơn** ([arXiv 2508.06600](https://arxiv.org/abs/2508.06600) · ĐL · [F]).

### Người làm sản phẩm nhét "agentic" vào bên trong công cụ truy hồi

Các bên làm sản phẩm cùng hội tụ về một nguyên tắc: làm đơn giản trước, chỉ thêm tự chủ ở nơi không đoán được số bước. Anthropic viết "this might mean not building agentic systems at all". Họ dành routing cho các lớp câu phân loại được chính xác, và dành agent cho bài toán mở, chấp nhận "the potential for compounding errors" ([Anthropic](https://www.anthropic.com/engineering/building-effective-agents) · TL/YK · [F]). Trong hệ research của họ, câu tìm sự thật dùng 1 agent với 3–10 lần gọi tool, còn câu so sánh dùng 2–4 subagent, mỗi subagent 10–15 lần gọi ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system) · VENDOR · [F]).

LlamaIndex mô tả một tiến trình nhiều bậc: từ top-k ngây thơ tới các chế độ truy hồi `chunk`, `files_via_metadata`, `files_via_content`; rồi `auto_routed`, một agent nhẹ chọn chế độ cho từng câu; rồi truy hồi tổng hợp qua nhiều index, định tuyến bằng mô tả của từng index. Bài không kèm số độ trễ hay chi phí ([LlamaIndex](https://www.llamaindex.ai/blog/rag-is-dead-long-live-agentic-retrieval) · VENDOR/YK · [F]).

OpenAI file search viết lại truy vấn, tách câu phức thành nhiều lượt tìm song song, kết hợp keyword và semantic, rerank, rồi đưa tối đa 20 chunk vào ngữ cảnh, tất cả trong một lần gọi tool ([Azure docs](https://learn.microsoft.com/en-us/azure/foundry-classic/openai/how-to/file-search) · TL · [S]). Glean tự báo rằng một model lập kế hoạch tìm kiếm nhỏ chạy trước model lớn cho P50 khoảng 250 ms, so với khoảng 3 giây, và khoảng một nửa câu hỏi doanh nghiệp đi được đường nhanh ([Glean](https://www.glean.com/blog/waldo-launch) · VENDOR · [S]).

Mẫu sản phẩm rút ra (SL): phần lớn lợi ích của đa bước được gói **bên trong** primitive truy hồi, tức viết lại + tách câu + hybrid song song + rerank trong một lời gọi. Vòng lặp mở thì được bán thành sản phẩm riêng, có hạn mức. Đợt này không tìm được A/B production công khai nào so single-pass, router và agentic theo chi phí thật của mỗi truy vấn. Vì vậy cách chia tầng ở phần cuối báo cáo là suy luận từ benchmark offline và hướng dẫn của vendor.

### Đánh giá agentic phải cố định corpus và retriever trước

Phép so đáng tin nhất giữ nguyên corpus và retriever, để lợi của agent không lẫn với lợi của truy hồi hay của độ dài ngữ cảnh. Ba ví dụ là thiết lập chung của FlashRAG, corpus cố định có bằng chứng do người kiểm của BrowseComp-Plus, và biến thể cân token của Han và cộng sự (ĐL · [F]).

Đánh giá có ba lớp: độ đúng end-to-end theo từng loại câu; chất lượng quỹ đạo, gồm tool-call accuracy và tỉ lệ tìm thừa, tức bước truy hồi mà bỏ đi vẫn ra đáp án ([arXiv 2505.17281](https://arxiv.org/abs/2505.17281) · KS · [S]); và hiệu suất, gồm số bước, token, độ trễ. Câu trả lời đúng có thể đến từ một quỹ đạo sai, nên cần chấm cả độ đúng lẫn quỹ đạo ([arXiv 2605.23459](https://arxiv.org/pdf/2605.23459) · YK · [S]). Ragas có ToolCallAccuracy (đòi đúng thứ tự và khớp tuyệt đối tham số) và ToolCallF1 ([Ragas](https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/agents/) · TL · [S]).

Judge LLM có thiên vị vị trí rất lớn trong loại so sánh này. Khi GPT-4o chấm độ đầy đủ trên QMSum, GraphRAG-local có tỉ lệ thắng **0,97 khi đứng trước và 0,12 khi đứng sau** ([arXiv 2502.11371](https://arxiv.org/html/2502.11371) · ĐL · [F]). Vì vậy mọi phép so cặp phải đảo thứ tự rồi lấy trung bình.

Anthropic khuyên ba điều ([Anthropic](https://www.anthropic.com/engineering/multi-agent-research-system) · VENDOR/YK · [F]). Một, bắt đầu với khoảng 20 truy vấn thật, vì các thay đổi ban đầu có hiệu ứng lớn. Hai, dùng một judge có rubric (đúng sự thật, đúng trích dẫn, đầy đủ, chất lượng nguồn, dùng tool hiệu quả), chấm 0–1 kèm pass/fail. Ba, với agent có trạng thái, chấm trạng thái cuối thay vì từng bước.

Bộ đo tối thiểu cho quyết định "có mở tầng agentic không" (SL) gồm: cùng bộ câu đã gắn lớp, cùng corpus và retriever; độ đúng theo từng lớp; độ trễ trung bình và p95; số lời gọi LLM, số lần tìm kiếm và số token; độ chính xác từ chối trên câu không có đáp án; tỉ lệ tìm thừa; và một biến thể single-pass được cấp cùng số token.

## Thước đo quyết định ai thắng: ngân sách token, nhãn span, judge đã hiệu chỉnh

Ở cả C-1 lẫn tài liệu bên ngoài, cách đo ảnh hưởng tới kết luận "ai thắng" nhiều hơn chính phương pháp được đo. Retrieval metric (recall@k, MRR, nDCG) rẻ, tất định và nên chạy trước. Nhưng chúng chỉ so được giữa các cách chunk khi nhãn gắn với span ký tự/token hoặc với trang/tài liệu, như Chroma làm; nhãn theo ID chunk mất hiệu lực ngay khi đổi cách cắt (SL từ định nghĩa · [HTML]). Các metric end-to-end (RAGAS, TruLens, DeepEval, ARES) đều dựa vào LLM chấm. Cùng một tên "context precision" mang ba nghĩa khác nhau ở RAGAS, DeepEval và Chroma ([DeepEval](https://deepeval.com/docs/metrics-contextual-recall) · TL · [trích]), nên báo cáo nào cũng phải ghi rõ công cụ, phiên bản và judge.

### Judge LLM khớp người kém hơn con số tự báo

Paper RAGAS tự báo độ chính xác theo cặp 0,95 cho faithfulness trên WikiEval. Nhưng câu trả lời "kém" trong phép thử được tạo bằng cách cho ChatGPT trả lời **không có ngữ cảnh**, tức là một phép phân biệt dễ ([arXiv 2309.15217](https://arxiv.org/html/2309.15217v1) · KS, tác giả tự đo · [trích]). Các phép đo độc lập cho số thấp hơn nhiều. Tương quan Spearman giữa người và RAGAS/TruLens đổi theo miền, cao nhất chỉ 0,531 ([CEUR-WS](https://ceur-ws.org/Vol-3762/495.pdf) · ĐL · [trích]). ARES, theo phép so do chính tác giả ARES chạy, có Kendall tau xếp hạng hệ cao hơn RAGAS 0,16 (context relevance) và 0,15 (answer relevance) trên hệ RAG thật. ARES cần tối thiểu khoảng 150 nhãn người cho prediction-powered inference; với 300 nhãn, khoảng tin cậy 95% rộng 7,4 và 6,1 điểm ([arXiv 2311.09476](https://arxiv.org/html/2311.09476) · KS · [toàn văn]).

Judge LLM nói chung có thiên vị vị trí, thiên vị độ dài và tự thiên vị. GPT-4 khớp người 85% trên MT-bench, cao hơn mức người khớp người (81%), nhưng cùng paper đó ghi nhận cả thiên vị vị trí lẫn thiên vị độ dài ([arXiv 2306.05685](https://arxiv.org/pdf/2306.05685) · KS · [trích]). Judge nhận ra văn bản do chính nó viết và chấm văn bản đó cao hơn ([NeurIPS 2024](https://proceedings.neurips.cc/paper_files/paper/2024/file/7f1f0218e45f5414c79c0679633e47bc-Paper-Conference.pdf) · KS · [trích]). Hai judge cùng khớp người trên 80% vẫn có thể lệch nhau 20 điểm, nên phải báo kappa chứ không báo % đồng ý ([arXiv 2406.12624](https://arxiv.org/html/2406.12624v1) · ĐL · [trích]). Chạy cùng một prompt nhiều lần cho điểm ít nhất quán ([arXiv 2510.27106](https://arxiv.org/html/2510.27106v1) · KS · [trích]). Phương sai do judge (khoảng tin cậy 0,009–0,021 sau 10 lần gọi trên 200 mẫu) đã cùng cỡ với khoảng cách giữa hai hệ xếp liền nhau ([arXiv 2606.13111](https://arxiv.org/pdf/2606.13111) · KS · [trích]). Ngoài ra, RAGAS mặc định cache kết quả, nên chạy lại trông ổn định giả, trừ khi tắt cache ([theneuralbase](https://theneuralbase.com/ragas/learn/intermediate/calibrating-llm-judges/) · YK · [trích]).

Hướng dẫn chính chủ đi cùng chiều. Anthropic coi "evaluate with a different model from the one used to generate the evaluated output" là best practice ([Claude docs](https://platform.claude.com/docs/en/test-and-evaluate/develop-tests) · TL · [toàn văn]). OpenAI liệt kê position bias và verbosity bias, khuyên "control for response lengths", và dùng so cặp hoặc pass/fail ([OpenAI](https://developers.openai.com/api/docs/guides/evaluation-best-practices) · TL · [toàn văn]).

Những thất bại đo lường chủ máy đã gặp ở ragbot v1 cùng lớp với việc C-1 ghép điểm từ nhiều lượt chạy và hai judge: RAGAS chấm trên ngữ cảnh vàng thay vì ngữ cảnh bot thật lấy về; NaN bị kẹp thành 1,0; và lỗi 429/5xx bị tính là câu sai, chiếm 26% câu golden ([ghi chú quyết định RAG](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md) · NỘI BỘ).

### 100–200 câu chỉ thấy được chênh lệch khoảng 10 điểm

Miller (Anthropic) coi bộ câu hỏi là một mẫu lấy từ quần thể câu hỏi. Ông khuyên báo sai số chuẩn, dùng clustered standard error khi nhiều câu hỏi cùng một tài liệu, phân tích hiệu theo cặp ở mức từng câu, và dùng power analysis để định số câu ([arXiv 2411.00640](https://arxiv.org/pdf/2411.00640) · KS · [trích]).

Tôi tính xấp xỉ chuẩn cho tỉ lệ pass/fail với p = 0,7, α = 0,05 và lực 0,8 ([tự tính], chạy lại ngày 23/11 bằng `awk`, khớp số của ghi chú). Nửa độ rộng khoảng tin cậy 95% theo số câu:

| Số câu | 100 | 200 | 400 | 800 |
|---|---|---|---|---|
| Nửa độ rộng | **±9,0 điểm** | ±6,4 | ±4,5 | ±3,2 |

Số câu cần để phát hiện một mức chênh (ρ là tương quan theo câu giữa hai cấu hình khi ghép cặp):

| Chênh cần thấy | Không ghép cặp (mỗi nhánh) | Ghép cặp, ρ = 0,55 | Ghép cặp, ρ = 0,8 |
|---|---|---|---|
| 3 điểm | khoảng 3.663 | 1.648 | 733 |
| 5 điểm | khoảng 1.319 | 593 | 264 |
| 10 điểm | khoảng 330 | 148 | 66 |

Nghĩa là một golden set 100–200 câu chỉ dùng được làm **cổng chặn hồi quy lớn** (sụt ≥ 10 điểm). Muốn kết luận "A hơn B 3–5 điểm" thì cần vài trăm tới hơn nghìn câu (SL).

120 câu của C-1 dồn trên 12 tài liệu, nên sau khi gom cụm, cỡ mẫu hiệu dụng còn nhỏ hơn 120. Phân tích bootstrap + Bonferroni đã lên kế hoạch thì chưa từng chạy ([C-1](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) · C-1). Các khác biệt cỡ 0,720 so với 0,707 giữa HDT và HYBRID nằm trong nhiễu (SL).

### Câu hỏi tổng hợp thổi phồng BM25; ca production chỉ tự báo số tương đối

Bộ câu hỏi sinh từ chunk rẻ và hữu ích cho việc đo truy hồi, nhưng câu hỏi chép lại từ ngữ của đoạn nguồn. FormBench paraphrase các câu sinh từ đoạn neo, làm tỉ lệ từ vựng có trong đoạn neo giảm từ 0,687 xuống 0,264. Kết quả là BM25 sụt 77% (từ 0,3765 xuống 0,0853), trong khi sáu model neural chỉ sụt 43–52% ([arXiv 2610.30175](https://arxiv.org/pdf/2610.30175) · KS · [trích]). Phản chứng đến từ "BM25 Wins at Scale": BM25 vẫn hơn dense sau khi đã paraphrase ([arXiv 2607.26497](https://arxiv.org/html/2607.26497v2) · KS · [trích]). Hệ quả trực tiếp cho phần thưởng khớp mã của C-1 và cho hybrid của ragbot: lợi ích của kênh lexical đo trên câu tổng hợp sẽ cao hơn thực tế. Vì vậy phải đo độ chồng từ vựng, và báo kết quả theo lớp câu: lexical, paraphrase, tra mã định danh, đa bước (SL).

Gần như mọi ca production có số đều là số tự báo. Ngoại lệ duy nhất là nghiên cứu Stanford/Yale, có đăng ký trước 202 truy vấn. Công cụ RAG pháp lý thương mại vẫn ảo giác **17% (Lexis+ AI) và 33% (Westlaw AI-AR)**, GPT-4 là 43%, dù vendor quảng cáo "100% hallucination-free linked legal citations" ([arXiv 2405.20362](https://arxiv.org/pdf/2405.20362) · ĐL, đăng ký trước · [trích]; bài được đọc một phần, khoảng 100k/169k ký tự, và số 43% của GPT-4 nằm ở phần chưa đọc nên chưa đối chiếu). Uber Genie báo tương đối +27% câu chấp nhận được và −60% khuyên sai sau khi sửa tầng nạp (VENDOR · [toàn văn]). DoorDash dùng guardrail hai tầng: kiểm semantic similarity rẻ trước, chỉ gọi LLM evaluator cho câu bị gắn cờ. Họ tự báo giảm 90% ảo giác, nhưng không có baseline, và hai nguồn thứ cấp mâu thuẫn nhau về nguyên nhân ([DoorDash](https://careersatdoordash.com/blog/large-language-modules-based-dasher-support-automation/) · VENDOR · [trích], trang gốc trả 403). LinkedIn báo RAG + knowledge graph nâng MRR từ 0,522 lên 0,927 và giảm 28,6% thời gian giải quyết median trong khoảng 6 tháng, nhưng không có cỡ nhóm hay kiểm định ([arXiv 2404.17723](https://arxiv.org/abs/2404.17723) · VENDOR · [trích]). Không ca nào công bố p95 độ trễ, chi phí mỗi truy vấn, tỉ lệ trích dẫn đúng hay tỉ lệ từ chối trong production. Ở mọi nguồn tìm được, các chỉ số đó là chưa đo.

### Đa tenant rò dữ liệu ở đường code quên filter và ở thống kê dùng chung

OWASP xếp rủi ro này vào LLM08:2025 Vector and Embedding Weaknesses, với ba kịch bản: embedding của nhóm này được truy hồi cho truy vấn của nhóm khác trong một DB dùng chung; embedding inversion khôi phục được phần lớn nội dung gốc; và đầu độc dữ liệu bằng chữ ẩn trong tài liệu ([OWASP](https://genai.owasp.org/llmrisk/llm082025-vector-and-embedding-weaknesses/) · TL · [đã đọc]).

Qdrant khuyên dùng một collection, cô lập tenant bằng payload `group_id` cộng filter trong **mọi** truy vấn. Họ có `is_tenant` từ v1.11.0 và tiered multitenancy từ v1.16.0. Tài liệu ghi rõ **thống kê IDF của BM25 mặc định dùng chung giữa các tenant**, và chỉ giới hạn được bằng tham số `idf` từ v1.19.0 ([Qdrant](https://qdrant.tech/documentation/guides/multiple-partitions/) · TL · [đã đọc]). Thống kê dùng chung vừa là một dạng rò rỉ, vừa làm lệch xếp hạng của tenant nhỏ. Milvus nêu đích danh hybrid search và batch search là đường rò khi một nhánh code bỏ sót filter ([Milvus](https://milvus.io/ai-quick-reference/how-do-i-handle-multitenancy-in-semantic-search-applications) · TL · [snippet]). Hybrid làm tăng số nhánh truy vấn, nên cũng tăng số chỗ có thể quên filter (SL).

Hướng dẫn của người làm nghề về eval đa tenant đồng thuận ở ba điểm: cắt mọi chỉ số chất lượng, độ trễ và chi phí theo tenant, vì số trung bình che đi tenant đang hỏng; gieo tài liệu đánh dấu riêng cho mỗi tenant, rồi chứng minh trong CI rằng chúng không bao giờ xuất hiện ở tenant khác, trong retrieval, prompt, response, log và export; và giữ config cùng eval có phiên bản theo tenant ([MindInventory](https://www.mindinventory.com/blog/multi-tenant-rag/) · YK · [trích]; [theneuralbase](https://theneuralbase.com/ragas/learn/advanced/multi-tenant-evaluation-isolation/) · YK · [trích]). Không tìm được case study có tên nào về eval theo tenant kèm số đo. ragbot v1 đã trả giá đúng lớp lỗi này: lọc quyền `access_groups` không có tác dụng, và app kết nối DB bằng superuser nên RLS vô hiệu ([ghi chú quyết định RAG](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md) · NỘI BỘ).

## Luồng khuyến nghị cho ragbot và EAIS: một tầng đơn thật mạnh, chỉ leo nấc khi số đo đòi

Ghép các bằng chứng lại, thứ tự đầu tư khá rõ: parse → chunk cấu trúc + đường dẫn + toàn văn → hybrid → rerank → sinh có trích dẫn được kiểm → router → vòng sửa có trần → đa bước. Thứ tự này khớp với khung chủ máy đã chốt: bốn luồng nạp, hỏi, đo, vận hành; nấc RAG-0 làm trước mọi dòng code; và các bậc agentic của EAIS, đi từ đồ có sẵn → router → vòng sửa có trần → RAG-8 ([ghi chú quyết định RAG](file:///home/luannt/application/notes/rag-va-llm-quyet-dinh-ky-thuat.md)). Phần này chỉ ra bằng chứng mới thêm, sửa hay siết chỗ nào trong khung đó.

### Luồng nạp: cấu trúc đủ cấp, embed toàn văn, chỉ mục lexical cập nhật cùng transaction

Đăng ký tenant, chủ sở hữu, phiên bản, hiệu lực và ACL trước khi đọc bất kỳ chữ nào (bước A của chủ máy) chính là "permission-aware partitioning" mà OWASP yêu cầu. Parser phải được chọn bằng chính nhiệm vụ RAG trên corpus của mình, không bằng edit distance hay leaderboard parse, vì OHRBench cho thấy edit distance có thể xếp hạng ngược với chất lượng truy hồi ([arXiv 2412.02592](https://arxiv.org/abs/2412.02592) · KS · [snippet]). Bảng phải ra markdown hoặc HTML nguyên khối, như Uber và Unstructured làm.

Cấu trúc phải được nhận tới đủ cấp: Phần > Chương > Mục > Điều > Khoản > Điểm, không chặn ở H3 như C-1. Với văn bản luật, đơn vị chunk mặc định là Điều; Khoản và Điểm là con, mang đường dẫn. Đây đúng là mẫu của VLSP 2025: điều → khoản/điểm, lá nào dài hơn 4 nghìn token mới cắt tiếp ([ACL 2025.vlsp-1.18](https://aclanthology.org/2025.vlsp-1.18.pdf) · KS · [PDF]). Văn xuôi không có cấu trúc thì rơi về cửa sổ 256–512 token, không cần overlap (Wang, Chroma, Bennani); con số chính xác chỉnh bằng eval. Bảng nguyên khối mang caption hoặc mô tả, cộng đường dẫn mục, trong chữ đem embed; bảng gốc nằm trong payload để LLM đọc số. Bảng quá cỡ thì chia theo nhóm hàng, lặp lại hàng tiêu đề; cách này phải A/B vì chưa có nguồn đo. Quyết định port chunker split-then-merge của Ekimetrics sang Go vẫn hợp lý nếu coi nó là một ứng viên chunker. Còn tầng chọn chiến lược theo tài liệu chỉ nên bật khi nó thắng cấu hình đơn tốt nhất ở cùng ngân sách token trên corpus của mình, điều Ekimetrics chưa chứng minh (SL).

Chữ đem embed là tiêu đề tài liệu + đường dẫn mục + **toàn văn**. Ngữ cảnh do LLM viết chỉ thêm cho khối không phải chữ, hoặc khi đo thấy nhánh lexical yếu (Mangla). Chỉ mục lexical dùng chung một pipeline cho index và cho truy vấn: tách tham chiếu luật ("59/2020/QH14", "Điều 5") ra trước, chuẩn hoá NFC và dấu thanh, rồi mới tách từ. Chỉ mục này cập nhật trong **cùng transaction** với upsert vector (bước H), không bao giờ là một cache không được làm mới như ở C-1. Bước I, vốn so số chunk sinh ra với số chunk đã nhúng, mở rộng thành so cả số chunk trong chỉ mục lexical. Về metadata, mỗi trường được quyết rõ là đem embed, đưa LLM hay chỉ để lọc; tên model và số chiều nằm cạnh từng vector (bước G); trường biến động không vào hash.

Về model embed, BGE-M3 là nền đa ngữ mạnh (MKQA tiếng Việt: Recall@100 dense 76,6). Fine-tune theo miền là đòn bẩy lớn nhất ở luật Việt: trên TVPL, MRR@10 tăng từ 32,68 (BGE-M3 gốc) lên 74,61 (CoT-MAE ColBERT fine-tune). Nhưng nó mất khả năng khái quát ngoài miền: trên Zalo QA 19, BGE-M3 gốc đạt 76,69, còn chính CoT-MAE ColBERT chỉ 72,38; ColBERT fine-tune thường cũng vậy, 73,90 trên TVPL nhưng chỉ 70,34 trên Zalo QA 19 ([arXiv 2412.00657](https://arxiv.org/html/2412.00657) · KS · [đã đọc]). Với hệ đa tenant, đa miền, nên giữ model gốc làm một nhánh (SL).

Riêng EAIS đang giữ vector trong Postgres và tính cosine trong Go (22–115 ms ở 1–5 nghìn tài liệu, NỘI BỘ). Hai điều còn **chưa đo**: Postgres full-text tách chữ tiếng Việt ra sao, và IDF được xử lý theo tenant thế nào nếu BM25 viết trong Go. Cách kiểm: so các token sinh ra từ văn bản thô và từ văn bản đã tách từ trên một mẫu câu luật, rồi đo Recall@k của hai cách trên golden set.

### Luồng hỏi: bốn tầng, mỗi tầng chỉ mở cho lớp câu đã đo là đang hỏng

Tầng 1 là mặc định và nhận phần lớn công sức. Câu hỏi được viết lại theo lịch sử chat, nhưng câu gốc vẫn giữ làm một nhánh truy hồi. Dense và lexical chạy song song, với filter tenant/ACL đặt **bên trong từng nhánh**. Dùng pre-filter, không dùng post-filter, vì post-filter vừa làm hụt kết quả, vừa để chunk trái phép đi qua reranker, LLM và log. Kết quả được trộn bằng RRF với hằng số k ghi rõ, cho tới khi có tập eval; sau đó chuyển sang convex có chuẩn hoá, chỉnh trên tập eval đó (Bruch), và báo "fusion tax" theo từng truy vấn, đồng thời giữ dense-only và BM25-only làm cấu hình ứng viên (Fusion Tax). Rerank bằng model đa ngữ (bge-reranker-v2-m3) trên vài chục tới khoảng 150 ứng viên, rồi cắt top-k theo **ngân sách token**, không theo ngưỡng điểm. Khi xếp ngữ cảnh, mục liên quan nhất nằm ở hai mép. Anthropic chọn top-20 sau rerank trên dữ liệu tiếng Anh của họ; với tiếng Việt, k tối ưu ở mỗi ngân sách token là chưa đo, và cách đo là quét k ở ngân sách cố định trên golden set.

Quyết định "biết im" giữ đúng bài học EAIS: đó là phán đoán về nghĩa (`evidence_sufficiency`) cộng phép kiểm tất định (`missingSections`), không phải một ngưỡng điểm. Nếu vẫn dùng ngưỡng rerank, thì hiệu chỉnh theo cách Cohere (30–50 truy vấn, mỗi truy vấn kèm tài liệu ở mức biên) trên điểm đã qua sigmoid, và đếm số lần ngưỡng làm rỗng ngữ cảnh.

Khâu sinh câu trả lời dùng lại các luật prompt của C-1: `[Nguồn N]`, trích nguyên văn Điều/Khoản, câu từ chối cố định, nêu cả hai phía khi các nguồn mâu thuẫn. Thêm một bước kiểm sau khi sinh: mỗi claim phải có câu trích trong nguồn được dẫn, không có thì rút claim hoặc gắn cờ. Chính bộ kiểm này cũng phải được đo precision và recall trên nhãn người.

Tầng 2 (EAIS nấc 1–2) chỉ mở khi tầng 1 đã ổn và số đo chỉ ra một lớp câu đang hỏng. Phần đầu là router luật trước: EAIS đã đo luật tất định B1 đạt 23/30 với 0 lời gọi model, so với 24/30 của Jev, khớp với phát hiện của Adaptive-RAG rằng cỡ bộ phân loại không quan trọng. Phần sau là vòng sửa có trần, chấm đoạn truy hồi bằng cách tất định: không đủ bằng chứng thì viết lại câu hỏi một lần và truy hồi lại, vẫn không đủ thì từ chối. Không có nhánh web search như CRAG, vì corpus của tenant là dữ liệu riêng (SL). Chi phí kỳ vọng khoảng 1,0–1,5 lần tầng 1 (Adaptive-RAG 1,46×, CRAG 1,41×).

Tầng 3 (RAG-8, nấc 3) là truy hồi lặp, hoặc tách câu thành các truy vấn con chạy song song, cho lớp câu đa bước, so sánh và nhiều điều kiện. Tầng này có trần 3–5 vòng, dừng khi "đủ bằng chứng", luôn có đường từ chối, và có chỉ dẫn lập kế hoạch (FRAMES: 0,66 khi có kế hoạch, so với khoảng 0,52 khi không). Mức lợi kỳ vọng là +3 đến +12 điểm trên lớp đa bước, với 2–9 lần độ trễ; con số này phải kiểm lại trên lớp câu của chính mình.

Tầng graph không phải mặc định. Chỉ mở khi lưu lượng thật có câu hỏi về toàn corpus, theo thời gian hay so sánh, trên một corpus ổn định, và khi mở thì ưu tiên biến thể có index rẻ kiểu LazyGraphRAG hoặc HippoRAG 2. Không bao giờ đẩy câu tra cứu đơn sang community-global, vì nó chỉ đúng 19,27% ở câu null.

### Luồng đo và vận hành: cùng ngân sách token, nhãn khoá trước, cổng theo tenant

Golden set có hai phần. Phần thứ nhất là bộ truy hồi, gắn nhãn span hoặc trang chứ không gắn ID chunk; nó có thể sinh tổng hợp, nhưng phải đo độ chồng từ vựng và có phần câu paraphrase hoặc câu thật. Phần thứ hai là bộ end-to-end, do một chuyên gia miền chấm pass/fail kèm lời phê, gắn lớp: bảng, công thức, Điều/Khoản, tra mã định danh, đa bước, so sánh, không có đáp án, mơ hồ ([hamel.dev](https://hamel.dev/blog/posts/llm-judge/index.html) · YK · [trích]). Cả hai bộ **khoá trong git trước khi chạy dự đoán**; đó là bài học của C-1, nơi nhãn bị sửa sau khi đã có dự đoán và con số 86% vì thế không đáng tin.

Quy ước so sánh như sau. Trục chính là ngân sách token bằng nhau, đếm bằng tokenizer thật, có báo số token mỗi câu cho từng biến thể. Mỗi bảng là một lượt chạy, với một judge cố định thuộc họ model khác với generator, và cache tắt. Hiệu được báo theo cặp, kèm khoảng tin cậy, gom cụm theo tài liệu hoặc tenant. Và luôn có nhánh nền đơn giản nhất. Judge được hiệu chỉnh như một bộ phân loại: precision và recall của lớp FAIL, cùng kappa, trên một tập nhãn người giữ riêng. Muốn có khoảng tin cậy thì cần khoảng 150 nhãn người trở lên (ARES).

Khung lỗi dùng 8 mã của C-1, cộng thêm bốn mã (SL): `CONTEXT_DROPPED` (FP3), `WRONG_FORMAT` (FP5), `WRONG_SPECIFICITY` (FP6), và `CITATION_MISGROUNDED`. Mã cuối dành cho ca dẫn nguồn có thật nhưng nguồn không đỡ mệnh đề, lớp mà Magesh tách riêng và faithfulness không bắt được. Mỗi mã được quyết bằng phép kiểm máy móc khi có thể: span vàng có nằm trong ứng viên, trong ngữ cảnh cuối, trong phần được trích không; bộ đếm ngữ cảnh rỗng; và kiểm claim–quote. Không có fallback âm thầm: thiếu thư viện hay thiếu khoá thì lượt chạy phải hỏng, hoặc ghi `degraded=true`.

Về vận hành đa tenant, chất lượng, độ trễ và chi phí được cắt theo tenant. Mỗi tenant thường chỉ có vài chục câu (khoảng tin cậy ±10–14 điểm), nên eval theo tenant chỉ dùng làm cổng chặn hồi quy lớn và phép dò rò rỉ: gieo tài liệu đánh dấu, kiểm 0 kết quả chéo, và báo động cả khi một truy cập chéo bị chặn. So sánh tinh thì làm trên tập gộp, phân tầng theo tenant. Golden set dựng từ dữ liệu tenant mang nghĩa vụ lưu giữ, và phải xoá khi tenant rời đi.

### Lộ trình chín nấc, mỗi nấc một cổng ra

| Nấc | Việc | Cổng ra đo được | Đường lui |
|---|---|---|---|
| R0 | Chọn việc có người nghiệm thu; dựng golden set (span/trang, có lớp câu, có câu không có đáp án); chạy nhánh nền: cửa sổ cố định + dense + BM25 đã tách từ | Số nền có khoảng tin cậy theo lớp; token ngữ cảnh mỗi câu; tỉ lệ từ chối đúng; 0 fallback âm thầm | — |
| R1 | Parse và nạp: bảng nguyên khối, đo độ phủ chữ; đếm chunk so với vector so với chỉ mục lexical | Tỉ lệ `OCR_PARSE`, `METADATA_LOSS` trên mẫu chấm tay; mọi tài liệu có số đếm khớp, hoặc mang trạng thái FAILED | parser cũ |
| R2 | Chunk cấu trúc (Điều/Khoản/Điểm đủ cấp; bảng nguyên khối + caption + đường dẫn); embed đường dẫn + toàn văn | Recall@k theo nhãn span ở cùng ngân sách token ≥ nhánh nền; không lớp nào tụt quá nửa độ rộng khoảng tin cậy | cửa sổ cố định |
| R3 | Hybrid: tách từ giữ số hiệu; RRF rồi convex đã chỉnh; IDF theo tenant | % truy vấn tụt so với retriever đơn mạnh hơn; Recall@k của lớp tra mã định danh | dense-only hoặc BM25-only |
| R4 | Rerank đa ngữ, cắt theo token; từ chối bằng `evidence_sufficiency` + kiểm tất định; bộ đếm ngữ cảnh rỗng | Recall/nDCG khi có và không có rerank; precision/recall của việc từ chối trên câu không có đáp án | tắt rerank |
| R5 | Prompt có trích dẫn + kiểm claim–quote; khung 12 mã lỗi chạy trên trace | Tỉ lệ claim không có câu trích; độ chính xác của bộ kiểm trên nhãn người | chỉ dùng prompt |
| R6 | Router luật trước (EAIS nấc 1) | Lỗi trên lớp mục tiêu giảm ≥ cổng đặt trước (EAIS từng dùng ≥ 30%); độ trễ trong ngân sách | tầng 1 cho mọi câu |
| R7 | Vòng sửa có trần, chấm đoạn tất định (EAIS nấc 2) | Lợi theo lớp trên mỗi đơn vị độ trễ thêm; tỉ lệ từ chối đúng không giảm | tắt vòng sửa |
| R8 | Truy hồi lặp hoặc tách câu cho lớp đa bước (RAG-8, nấc 3) | Lợi trên lớp đa bước so với tầng 1 trên cùng đầu vào và so với bản cân token; tỉ lệ tìm thừa; p95 | router đẩy về tầng 1 |

Thí nghiệm đáng chạy đầu tiên sau R0 là một lưới 2 × 4 ở cùng ngân sách token, chấm bằng nhãn span. Trục chunk có hai mức: cửa sổ cố định, và chunk theo cấu trúc + đường dẫn + toàn văn. Trục truy hồi có bốn mức: dense-only, BM25 theo âm tiết, BM25 đã tách từ có giữ số hiệu, và hybrid RRF. Một lưới này trả lời cùng lúc ba câu hỏi mà cả C-1 lẫn tài liệu quốc tế còn để ngỏ cho tiếng Việt (SL): chunk theo cấu trúc có thắng cắt cố định khi đã cân token không; tách từ có giúp BM25 không, trong khi chưa có ablation công bố nào trên Zalo Legal, ALQAC hay corpus luật Việt; và trên corpus của chính mình, phép trộn làm tụt bao nhiêu truy vấn.

## Kết luận

Hai confound giải thích phần lớn các "chiến thắng thông minh" trong tài liệu: ngân sách ngữ cảnh và chất lượng retriever. Cân token thì lợi thế của GraphRAG gần như biến mất. Đổi embedding tạo khác biệt lớn hơn đổi chunker. Chỉ đổi retriever đã cho agent thêm 14,2 điểm với ít lượt tìm hơn. Và baseline "ngây thơ" của C-1 thắng một phần vì được đọc gấp 3,4 lần chữ. Vì vậy tài sản đáng giá nhất của ragbot và EAIS không phải bộ chọn chunking hay agent, mà là **bộ đo cân token, có nhãn span và judge đã hiệu chỉnh**. Có bộ đo này, mọi tranh luận ở trên chuyển thành một lệnh chạy lại được; không có nó, không thể phân xử giữa tài liệu ngoài và C-1.

Agentic RAG là bài toán định tuyến chi phí nhiều hơn là bài toán năng lực. Khoảng cách giữa router học được và router oracle (khoảng 9,7 EM) lớn hơn mức lợi của mọi cỗ máy đa bước, và EAIS đã đo được rằng luật tất định gần ngang model phân loại mà không tốn lời gọi model nào. Nên tiền đổ vào phân lớp câu hỏi và retriever trước, vòng lặp sau. Chỗ tiếng Việt khác tiếng Anh nằm ở kênh lexical: số hiệu văn bản, từ ghép nhiều âm tiết, dấu thanh. Đây đúng là chỗ chưa có ablation công bố nào, nên ở mảng này chủ máy phải tự đo, không có kết quả bên ngoài để mượn.
