# Bằng chứng định lượng về chiến lược chunking cho RAG (cập nhật 23/11/2026)

> **Số liệu lấy từ đâu (đọc trước khi dùng số).** `[PDF]` = tôi tự đọc văn bản trích bằng `pdftotext` từ PDF gốc (PIC/ACL 2025, Taiwo & Yusoff 2026, Ekimetrics LREC 2026, VLSP 2025). `[HTML]` = số do công cụ WebFetch trích từ trang HTML/abstract chính chủ (arXiv, blog vendor). Tôi chưa dò lại từng ô với PDF, nên trước khi đưa vào báo cáo cuối phải đối chiếu lại các ô quan trọng. `[snippet]` = chỉ có trong đoạn trích kết quả tìm kiếm hoặc nguồn thứ cấp; chưa mở được nguồn gốc. Nghiên cứu do vendor tự chạy được gắn nhãn **VENDOR**.

## Câu 1. Các benchmark có kiểm soát báo cáo gì cho từng phương pháp chunking?

### Takeaway
Không có phương pháp nào thắng ở mọi bộ dữ liệu. Trên tài liệu thật, chunk cố định hoặc recursive đã tinh chỉnh (khoảng 200–512 token, ít hoặc không overlap) ngang hoặc hơn semantic chunking dựa trên embedding. Semantic chỉ thắng rõ trên tài liệu "ghép" nhân tạo, nơi chủ đề đổi đột ngột. Mức lợi lớn và đều tay hơn đến từ ba nguồn. Một là bám cấu trúc tài liệu (heading, section, element, bảng) ở tài liệu có cấu trúc: tài chính, pháp lý, kỹ thuật. Hai là gắn thêm ngữ cảnh vào chunk (contextual retrieval, prefix đường dẫn section). Ba là đơn vị nhỏ kiểu proposition khi ngân sách token cố định. Cần lưu ý hai điều: số liệu đẹp nhất về contextual retrieval và late chunking là của vendor, còn các bản lặp độc lập cho hiệu ứng nhỏ hơn hẳn và phụ thuộc vào retriever.

### Cited Findings

**A. Chunk cố định, recursive và kích thước chunk**
- **Chroma, "Evaluating Chunking Strategies for Retrieval" (Smith & Troynikov, 03/07/2024; VENDOR, công ty vector DB) [HTML].**
  - Thiết lập: 5 corpus (State of the Union, Wikitext, Chatlogs/UltraChat, Finance/ConvFinQA, PubMed), khoảng 328k token, 472 truy vấn do LLM sinh. Relevance tính ở mức token. Embedding text-embedding-3-large, top-5 cố định.
  - Kết quả recall / precision / IoU (%):

    | Chiến lược | Recall | Precision | IoU |
    |---|---|---|---|
    | Recursive 200, không overlap | 88.1 | 7.0 | 6.9 |
    | Recursive 400/0 | 89.5 | 3.6 | 3.6 |
    | Recursive 800, overlap 400 | 85.4 | 1.5 | 1.5 |
    | TokenTextSplitter 800/400 (tác giả giả định là mặc định của OpenAI Assistants) | 87.9 | 1.4 | 1.4 |
    | Kamradt semantic (mặc định, trung bình khoảng 660 token) | 83.6 | 1.5 | 1.5 |
    | ClusterSemanticChunker 400 | 91.3 | 4.5 | 4.5 |
    | ClusterSemanticChunker 200 | 87.3 | 8.0 (cao nhất) | 8.0 (cao nhất) |
    | LLM chunker GPT-4o (trung bình khoảng 240 token) | 91.9 (cao nhất) | 3.9 | 3.9 |

  - Độ lệch chuẩn recall rất lớn, khoảng ±25–37 điểm.
  - Kết luận của tác giả: Recursive 200/0 "performs well"; cấu hình 800/400 có "particularly poor recall-efficiency tradeoffs" — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **Chroma, embedding all-MiniLM-L6-v2 [HTML].** TokenText 250/125 có recall cao nhất (82.4). Cluster 200 có precision cao nhất (7.2) và IoU cao nhất (7.2) — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **Qu, Tu & Bao, "Is Semantic Chunking Worth the Computational Cost?" (arXiv 16/10/2024; Findings of NAACL 2025) [HTML].** Embedder stella_en_1.5B_v5, top-5, siêu tham số chỉnh riêng cho từng bộ dữ liệu.
  - **Truy hồi tài liệu, F1@5, tài liệu thật:**

    | Bộ dữ liệu | Fixed-size | Breakpoint semantic | Clustering semantic |
    |---|---|---|---|
    | HotpotQA | 90.59 | 87.37 | 84.79 |
    | MSMARCO | 93.58 | 92.23 | 93.18 |
    | ConditionalQA | 68.11 | 64.44 | 65.94 |
    | Qasper | 90.99 | 89.27 | 90.77 |

  - **Truy hồi tài liệu, F1@5, tài liệu ghép nhân tạo:**

    | Bộ dữ liệu | Fixed-size | Breakpoint semantic |
    |---|---|---|
    | Miracl* | 69.45 | 81.89 |
    | NQ* | 43.79 | 63.93 |

  - **Truy hồi bằng chứng:** fixed thắng 3/5 bộ, chênh lệch phần lớn dưới 1 điểm (ví dụ ExpertQA 47.11 / 47.08 / 46.87).
  - **Sinh câu trả lời (BERTScore):** gần như trùng nhau, ví dụ ExpertQA 0.65 / 0.65 / 0.65.
  - Kết luận: fixed-size "remains a more efficient and reliable choice" — [arXiv 2410.13070](https://arxiv.org/html/2410.13070v1); [bản NAACL Findings 2025](https://aclanthology.org/2025.findings-naacl.114.pdf)
- **Bhat et al., "Rethinking Chunk Size for Long-Document Retrieval" (arXiv 27/05/2025) [HTML].** TokenTextSplitter không overlap với 64/128/256/512/1024 token; Stella và Snowflake-arctic-l-v2; top-k cố định.

  | Bộ dữ liệu (R@5) | Mô hình | 64 token | 512 token | 1024 token |
  |---|---|---|---|---|
  | SQuAD* | Stella | 0.8742 | — | 0.7113 (giảm) |
  | NarrativeQA | Stella | 0.1079 | — | 0.2695 |
  | TechQA* | Stella | 0.1497 | 0.8805 | — |
  | TechQA* | Snowflake | — | — | 0.9107 |
  | NQ | Snowflake | — | — | 0.8982 (cao nhất) |
  | NQ | Stella | — | 0.7954 (cao nhất) | 0.7720 |

  - Kết luận: chunk nhỏ (64–128) hợp với câu trả lời ngắn, khu trú; chunk lớn (512–1024) hợp với câu trả lời phân tán. Chiều hướng còn phụ thuộc vào embedder — [arXiv 2505.21700](https://arxiv.org/html/2505.21700v2)
- **NVIDIA, "Finding the Best Chunking Strategy for Accurate AI Responses" (Steve Han, 18/06/2025; VENDOR, quảng bá NeMo Retriever) [HTML].**
  - Thiết lập: top-10 cố định, embed llama-3.2-nv-embedqa-1b-v2, có reranker, generator Nemotron-70B. Metric là RAGAS "answer accuracy" do LLM chấm.
  - Trung bình: page-level 0.648 (độ lệch chuẩn 0.107); các mức token 128–2048 (overlap 15%) nằm trong khoảng 0.603–0.645.
  - Theo bộ dữ liệu:

    | Bộ dữ liệu | Kết quả |
    |---|---|
    | KG-RAG | page 0.520 (tốt nhất), 128 token 0.421 |
    | FinanceBench | 1024 token 0.579 (tốt nhất), page 0.566, 2048 token 0.506 |
    | Earnings | 512 token 0.681 (đỉnh) |
    | RAGBattlePacket | 1024 token 0.804, page 0.790 |

  - Section-level chỉ thắng page-level trên FinanceBench, và chỉ nhỉnh hơn một chút — [NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)
- **Wang et al., "Searching for Best Practices in RAG" (arXiv 01/07/2024) [HTML].**
  - Corpus là 60 trang đầu báo cáo 10-K lyft_2021, khoảng 170 truy vấn do LLM sinh. Metric faithfulness và relevancy do gpt-3.5 chấm qua LlamaIndex.

    | Kích thước chunk (token) | Faithfulness | Relevancy |
    |---|---|---|
    | 2048 | 80.37 | 91.11 |
    | 1024 | 94.26 | 95.56 |
    | 512 | 97.59 | 97.41 |
    | 256 | 97.22 | 97.78 |
    | 128 | 95.74 | 97.22 |

  - Nghĩa là 256–512 tốt nhất, còn 2048 tụt mạnh — [arXiv 2407.01219](https://arxiv.org/html/2407.01219)
- **Bennani & Moslonka (arXiv 20/01/2026), chỉ đọc abstract [HTML].** Natural Questions, SPLADE + Mistral-8B.
  - Overlap "no measurable benefit" và làm tăng chi phí index.
  - Sentence chunking ngang semantic tới khoảng 5k token.
  - Có "vách" chất lượng sau khoảng 2.5k token ngữ cảnh — [arXiv 2601.14123](https://arxiv.org/abs/2601.14123)
- **Śmigielski et al., Đại học Wrocław (arXiv 30/05/2026) [HTML].** 8 bộ dữ liệu (GutenQA, LiteraryQA, NovelQA, Qasper, TriviaQA, SQuAD, PoQuAD, NQ); bge-m3 + bge-reranker-v2-m3; generator kiêm judge là GPT-OSS-20B.

  | Phương pháp | Acc@5 | Recall@10 | Judge (1–5) |
  |---|---|---|---|
  | Fixed 512/50 | 87.71 | 44.75 | 3.76 |
  | Recursive Semantic | 89.36 | 53.81 | 3.86 |

  - Kết luận: "advanced methods give at most marginal gains" — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)

**B. Semantic chunking (ngắt theo embedding hoặc gom cụm)**
- Chroma: Kamradt mặc định đạt recall 83.6, dưới mức trung bình. Bản sửa KamradtMod 300 đạt 87.1. ClusterSemantic là semantic duy nhất đứng đầu vài cột — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- Qu et al. (bảng ở mục A): semantic chỉ thắng trên dữ liệu ghép; trên 4/4 bộ tài liệu thật, fixed thắng — [arXiv 2410.13070](https://arxiv.org/html/2410.13070v1)
- **Taiwo & Yusoff 2026 (dầu khí) [PDF].** Breakpoint semantic đứng cuối gần như mọi metric quan trọng: MRR 0.557, NDCG@3 0.305, so với fixed 0.575 / 0.366 — [arXiv 2603.24556](https://arxiv.org/abs/2603.24556)
- **PIC, Findings ACL 2025 [PDF].** Semantic Kamradt (ngưỡng phân vị 20) so với fixed 100 từ:
  - Hits@5 trung bình 56.0 so với 54.5.
  - EM Qwen2.5-7B top-5 45.1 so với 45.5.
  - Trên SQuAD, semantic kém hẳn: EM 28.3 so với 33.8 — [ACL 2025.findings-acl.422](https://aclanthology.org/2025.findings-acl.422.pdf)
- **Ekimetrics LREC 2026 [PDF].** Semantic có điểm nội tại trung bình 76.49 so với 88.62 của LangChain recursive. Size Compliance chỉ 48.1. Chunk dài nhất 17,146 token, độ lệch chuẩn 1,095 token — [LREC 2026](https://aclanthology.org/2026.lrec-1.903.pdf)

**C. Chunking bám cấu trúc hoặc layout (heading, element, bảng, page)**
- **Jimeno Yepes et al., "Financial Report Chunking for Effective RAG" (arXiv 2402.05131 v3, 16/03/2024; VENDOR: Unstructured Technologies) [HTML].** FinanceBench (80 tài liệu, 141 câu hỏi), multi-qa-mpnet, top-10, GPT-4.
  - Độ chính xác chọn trang khi truy hồi:

    | Chiến lược | Page accuracy |
    |---|---|
    | Base 128 | 72.34 |
    | Base 256 | 73.05 |
    | Base 512 | 68.09 |
    | Element-based (Prefix & Table Description) | 67.38 |
    | Chipper Aggregation | 84.40 |

  - Q&A chấm tay:

    | Chiến lược | Q&A chấm tay |
    |---|---|
    | Base 128 | 35.46 |
    | Base 256 | 36.88 |
    | Base 512 | 48.23 |
    | Element (Keywords) | 53.19 |
    | Element (Prefix & Table) | 53.19 |
    | Element (Summary) | 51.77 |

  - Tác giả bỏ GPT-4 auto-eval vì không tin được với câu trả lời dài — [arXiv 2402.05131](https://arxiv.org/html/2402.05131)
- NVIDIA: page-level là mặc định tốt nhất trung bình (0.648); bảng và biểu đồ được giữ nguyên khối — [NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)
- **Taiwo & Yusoff, "Evaluating Chunking Strategies For RAG in Oil and Gas Enterprise Documents" (arXiv 25/03/2026; CS & IT pp. 49–67, CCSEIT 2026) [PDF].**
  - Thiết lập: 60 tài liệu nội bộ, chia 20 tài liệu thiên về văn bản, 20 thiên về bảng, 20 P&ID. 60 truy vấn bán tự động, có pooling kiểu TREC. Trích xuất bằng Azure Document Intelligence; embed text-embedding-3-large.
  - Kết quả toàn corpus:

    | Chiến lược | MRR | NDCG@3 | MAP@5 | F1@5 |
    |---|---|---|---|---|
    | Structure-aware (theo H1/H2/H3) | **0.644** | **0.409** | 0.117 | 0.152 |
    | Recursive 1024/100 | 0.589 | 0.398 | 0.124 | 0.184 |
    | Fixed 512 ký tự/128 | 0.575 | 0.366 | 0.124 | 0.183 |
    | Semantic | 0.557 | 0.305 | 0.115 | 0.167 |

  - Structure-aware thắng MRR và NDCG, nhưng **thua** recursive và fixed ở MAP và F1.
  - Với P&ID, mọi phương pháp đều rất kém; structure-aware vẫn hơn: MRR 0.106 so với 0.070 — [arXiv 2603.24556](https://arxiv.org/abs/2603.24556)
- **Shaukat et al., "A Systematic Investigation of Document Chunking Strategies and Embedding Sensitivity" (arXiv 07/03/2026) [HTML].** 36 chiến lược, UltraDomain (6 ngành), top-5, Mixtral-8x22B chấm 0/1/2.
  - Paragraph-group (PGC) đạt nDCG@5 khoảng 0.459, Hit@5 khoảng 59%.
  - Fixed character (FCC) chỉ đạt 0.244, Precision@1 khoảng 2–3%.
  - Không có chiến lược nào tốt nhất ở mọi ngành — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)
- **StrucChunk (Singh et al., arXiv 19/10/2026), chỉ đọc abstract [HTML].** Văn bản pháp lý được mô hình hoá thành DAG điều khoản, có giải quyết tham chiếu chéo, kết hợp BM25 + BGE-M3 bằng RRF.

  | Corpus | Metric | Kết quả |
  |---|---|---|
  | CrPC | Recall@5 | 0.557 → 0.804 (chunking chiếm 88% mức tăng) |
  | LegalBench-RAG | Char-Recall@8 | 48.18% so với 23.59% |
  | NitiBench-CCL (tiếng Thái) | HR@5 | 0.856 so với 0.594 |

  - Lưu ý: đây là so với baseline do chính tác giả chọn — [arXiv 2610.26313](https://arxiv.org/abs/2610.26313)
- **Mangla, "Upgrade the Retriever First" (arXiv 08/03/2026, v4 có kế hoạch đăng ký trước, 16/10/2026; v1–v2 đã rút) [HTML].** Chunk theo header thắng cửa sổ 512 ký tự, nhưng **thua** cửa sổ 256 token có overlap trên FreshStack — [arXiv 2603.23533](https://arxiv.org/abs/2603.23533)

**D. Proposition / atomic fact (Dense X Retrieval)**
- **Chen et al., "Dense X Retrieval" (arXiv 12/2023; EMNLP 2024) [HTML].** Trung bình 5 bộ (NQ, TQA, WebQ, SQuAD, EQ).
  - Recall@5, passage → proposition:

    | Retriever | Passage | Proposition |
    |---|---|---|
    | SimCSE | 34.3 | 46.3 |
    | Contriever | 43.0 | 52.7 |
    | DPR | 57.3 | 59.9 |
    | GTR | 65.2 | 68.0 |

  - Lợi lớn với retriever không giám sát, nhỏ với retriever có giám sát.
  - QA với LLaMA-2-7B dưới **ngân sách token cố định**: EM@500 tăng +2.7 đến +4.1. Ví dụ GTR 38.5 → 41.3.
  - Bài có một chỗ lệch: chữ ghi Contriever +9.3, bảng cho +9.7 — [arXiv 2312.06648](https://arxiv.org/html/2312.06648)
- **PIC, ACL 2025 [PDF].** Proposition (100 từ rồi viết lại) đạt Hits@5 trung bình 57.7 so với fixed 54.5. Trên SQuAD nó thắng: 56.0 so với 47.1. EM Qwen top-5 47.9 so với 45.5 — [ACL 2025](https://aclanthology.org/2025.findings-acl.422.pdf)
- **Śmigielski 2026 [HTML].** Dense X là **tệ nhất**: Acc@5 69.10, Recall@10 27.43. Riêng trên PoQuAD (tiếng Ba Lan) Acc@5 chỉ 25.80, trong khi các phương pháp khác khoảng 88–98 — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)

**E. Late chunking (Jina)**
- **Günther et al., "Late Chunking" (arXiv 2409.04701, v3 07/07/2025; VENDOR: Jina) [HTML].** nDCG@10 trung bình trên SciFact, NFCorpus, FiQA, TREC-COVID × 3 mô hình:

  | Kiểu chunk | Naive | Late |
  |---|---|---|
  | Fixed 256 token | 52.2 | 54.0 |
  | 5 câu | 52.4 | 54.3 |
  | Semantic | 52.4 | 53.8 |

  - Lợi tương đối trung bình 2.70–3.63%, lớn nhất khi chunk nhỏ. Với một số bài đọc hiểu, naive chunk lớn lại tốt hơn.
  - Overlap không giúp mà cũng không hại — [arXiv 2409.04701](https://arxiv.org/html/2409.04701)
- **Merola & Singh, "Reconstructing Context" (arXiv 28/04/2025; preprint workshop ECIR 2025) [HTML], độc lập.**

  | Mô hình | Corpus | Metric | Early | Late |
  |---|---|---|---|---|
  | Stella-V5 | NFCorpus | NDCG@5 | 0.443 | 0.445 (ngang) |
  | Jina-V3 | NFCorpus | NDCG@5 | 0.374 | 0.380 |
  | BGE-M3 | NFCorpus | NDCG@5 | 0.246 | **0.070** (sụp) |
  | Stella-V5 | MS MARCO | NDCG@5 | 0.630 | 0.503 (late tệ hơn) |

  - [arXiv 2504.19754](https://arxiv.org/html/2504.19754)
- Mangla 2026: late chunking **làm giảm** recall trên Qasper. Bài không nêu độ lớn — [arXiv 2603.23533](https://arxiv.org/abs/2603.23533)

**F. Contextual retrieval và contextual chunk header (Anthropic)**
- **Anthropic, "Introducing Contextual Retrieval" (19/09/2024; VENDOR) [HTML].** Metric là failure@20 = 1 − recall@20, trung bình qua codebase, tiểu thuyết, ArXiv, bài khoa học; embedding Gemini Text 004.

  | Cấu hình | Failure@20 | Giảm so với baseline |
  |---|---|---|
  | Baseline | 5.7% | — |
  | Contextual embeddings | 3.7% | −35% |
  | + Contextual BM25 | 2.9% | −49% |
  | + reranker Cohere | 1.9% | −67% |

  - Ngữ cảnh 50–100 token mỗi chunk, sinh bằng Claude 3 Haiku. Top-20 tốt hơn top-10 và top-5 — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Merola & Singh 2025 [HTML].** Jina-V3, tập con NFCorpus: fixed không ngữ cảnh + truy hồi truyền thống đạt NDCG@10 0.291; fixed có ngữ cảnh + rank fusion + reranker đạt 0.308. Late chunking cùng điều kiện đạt 0.294, contextual đạt 0.308. Lưu ý: phép so này trộn lẫn hiệu ứng của ngữ cảnh với hybrid và reranker — [arXiv 2504.19754](https://arxiv.org/html/2504.19754)
- **Mangla 2026 [HTML], độc lập, có đăng ký trước.** Qasper (951 câu hỏi), FreshStack (235 câu hỏi), 8 retriever.
  - Enrichment bằng 7B hơn prefix đường dẫn section (miễn phí) +5.5 điểm recall trên Qasper với hybrid retriever.
  - Trên FreshStack chỉ +2.7, và mức này không còn ý nghĩa sau hiệu chỉnh Holm.
  - Với qwen3-embedding + reranker thì tương đương.
  - Với BM25 thì +8.7.
  - Contextual retrieval cho kết quả tương đương enrichment nhưng tốn **5.8–8.7× token đầu vào**.
  - Có retriever mạnh thì prefix miễn phí thắng hybrid enrichment +3.4 đến +6.3 điểm.
  - Answer F1 tương đương — [arXiv 2603.23533](https://arxiv.org/abs/2603.23533)

**G. Parent-child, small-to-big, sentence-window**
- **Wang et al. 2024 [HTML].** Faithfulness / relevancy: small2big (175 → 512 token) 96.67 / 95.37; original 95.74 / 95.37; sliding window 97.41 / 96.85. Chênh lệch chỉ khoảng 1 điểm, trên một tài liệu duy nhất, do LLM chấm — [arXiv 2407.01219](https://arxiv.org/html/2407.01219)
- **"The Chronicles of RAG" (arXiv 2401.07883) [snippet].** Sentence-window **tệ hơn** naive khoảng −23.5% với gpt-4 và −24.7% với gpt-4-1106-preview trên sách Harry Potter, vì câu đơn lẻ mơ hồ khi embed — [arXiv 2401.07883](https://arxiv.org/pdf/2401.07883)
- Shaukat 2026 có nhánh Parent-Child (PCC), nhưng tôi không lấy được số riêng của nó — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)

**H. Chunking do LLM thực hiện hoặc kiểu agentic**
- Chroma: LLM chunker GPT-4o đạt recall cao nhất (91.9) nhưng IoU chỉ 3.9 (Recursive 200 đạt 6.9), và mất "tens of minutes" — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **LumberChunker (Duarte et al., arXiv 25/06/2024; Findings EMNLP 2024).** GutenQA (100 sách, 3,000 câu hỏi): hơn baseline mạnh nhất +7.37% DCG@20 — [arXiv 2406.17526](https://arxiv.org/abs/2406.17526)
- **Śmigielski 2026.** So LumberChunker với fixed: Recall@10 78.16 so với 44.75; judge 4.35 so với 3.76; nhưng Acc@5 85.44 so với 87.71. Chỉ tính trên các lượt chạy xong; nhiều cấu hình chết ở giới hạn 48 giờ — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)
- Shaukat 2026: LLM boundary detection (LBDC) đạt nDCG@5 0.415, thấp hơn paragraph-group 0.459 — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)
- **PIC (Wang et al., Findings ACL 2025) [PDF].** Mỗi tài liệu gọi GPT-4o-mini một lần để tóm tắt, rồi gom câu theo độ giống với bản tóm tắt.

  | Chỉ số | PIC | Proposition | Semantic | Fixed |
  |---|---|---|---|---|
  | Hits@5 trung bình | 58.4 | 57.7 | 56.0 | 54.5 |
  | EM Qwen top-5 | 49.9 | — | — | 45.5 |
  | EM Llama-3-8B top-5 | 51.0 | 50.1 | — | 46.9 |

  - Corpus là Wikipedia tiếng Anh; 6 bộ QA mở. PIC thua proposition trên SQuAD: Hits@5 53.0 so với 56.0 — [ACL 2025](https://aclanthology.org/2025.findings-acl.422.pdf)

**I. Ngôn ngữ khác tiếng Anh, có tiếng Việt**
- **Tiếng Việt, VLSP 2025 DRiLL.** Bài của Le Ba Hoai et al., FPT IS [PDF]. Hơn 2000 văn bản luật; BGE-M3 + BGE-Reranker-v2-M3.
  - Bổ sung metadata + chunk phân cấp (điều → khoản/điểm, gắn đường dẫn; lá dài hơn 4k token thì cắt 2048 overlap 1024) đạt P = R = 0.7981, F2-macro 0.7426.
  - Không có hai bước đó: P 0.4341, R 0.4992, F2 0.4847.
  - Ablation **gộp chung** metadata và chunking, nên không tách được phần đóng góp của riêng chunking — [ACL 2025.vlsp-1.18](https://aclanthology.org/2025.vlsp-1.18.pdf)
- **Tiếng Việt, "Optimizing Retrieval Strategies for Vietnamese Legal RAG Systems" (Springer 2026) [snippet].** Hybrid sparse+dense thắng; có đề xuất cách chunk văn bản luật. Tôi không xem được toàn văn — [Springer](https://link.springer.com/chapter/10.1007/978-3-032-14674-8_9)
- Tiếng Thái: StrucChunk HR@5 0.856 so với 0.594 trên NitiBench-CCL — [arXiv 2610.26313](https://arxiv.org/abs/2610.26313)
- Tiếng Ba Lan: Dense X sụp trên PoQuAD (25.80 Acc@5) — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)
- Ekimetrics: metric References Completeness chỉ tính được cho tiếng Anh vì mô hình coreference Maverick — [LREC 2026](https://aclanthology.org/2026.lrec-1.903.pdf)
- Các bài chỉ dùng tiếng Anh: Late Chunking, Shaukat 2026, Chroma — [arXiv 2409.04701](https://arxiv.org/html/2409.04701); [arXiv 2603.06976](https://arxiv.org/html/2603.06976)

### Inferences
- Dưới retriever có giám sát và mạnh, khoảng cách giữa các chiến lược chunk chỉ vài điểm. Ví dụ: Dense X với GTR chỉ +2.8 R@5; Mangla thấy enrichment tương đương khi có reranker. Khoảng cách lớn chủ yếu xuất hiện ở retriever yếu (SimCSE, BM25) hoặc ở tài liệu có cấu trúc mạnh như luật và báo cáo tài chính.
- Kết quả "semantic thắng" thường gắn với dữ liệu ghép nhân tạo (Qu et al.; 4/6 bộ của Bhat et al. là dữ liệu ghép). Không nên ngoại suy ra tài liệu doanh nghiệp liền mạch.
- Structure-aware là hướng nhất quán nhất qua các domain: tài chính (Unstructured, NVIDIA), dầu khí, pháp lý (StrucChunk, VLSP), học thuật (Mangla). Nhưng nhiều bài trong số này là của vendor hoặc tự so với baseline yếu (fixed 512 ký tự, recursive mặc định).
- Proposition là kỹ thuật duy nhất được chứng minh có lợi dưới ngân sách token cố định (Dense X). Lợi đó lại phụ thuộc mô hình propositionizer tiếng Anh: sụp trên tiếng Ba Lan, nên rủi ro cho tiếng Việt.

### Gaps
- Không lấy được số parent-child của Shaukat 2026 và số của HiChunk/HiCBench ([arXiv 2509.11552](https://arxiv.org/abs/2509.11552)); chỉ đọc được abstract.
- Không có số định lượng riêng cho FAQ.
- Benchmark FloTorch (02/2026; recursive 512 đạt 69%, semantic 54% với chunk trung bình 43 token; ngân sách khoảng 2K token) chỉ thấy qua nguồn thứ cấp như [PremAI](https://www.premai.io/blog/rag-chunking-strategies-the-2026-benchmark-guide/). Tôi không tìm thấy bản gốc, và nguồn thứ cấp còn ghi lẫn tác giả (FloTorch, Vecta hay Vectara). Coi là **chưa kiểm chứng, vendor**.
- Bản của PremAI gán 91.9% recall cho "semantic chunking" của Chroma. Thực tế 91.9 là **LLM chunker (GPT-4o)**; ClusterSemantic 400 là 91.3. Đây là ví dụ blog tóm tắt sai.
- Chưa có nghiên cứu nào so chunking trực tiếp trên văn bản tiếng Việt ngoài miền pháp lý. Ngay trong miền pháp lý cũng chưa có ablation tách riêng chunking.

## Câu 2. Chọn chiến lược theo từng tài liệu có thắng một baseline cố định đã tinh chỉnh tốt không? Với loại tài liệu nào?

### Takeaway
Bằng chứng trực tiếp chỉ có một nghiên cứu: Ekimetrics, LREC 2026. Nó thắng recursive **mặc định** của LangChain và cắt-theo-trang thô, nhưng **không** so ở downstream với phương pháp đơn lẻ tốt nhất đã tinh chỉnh. Nghiên cứu này cũng chỉ dùng 1 corpus, 99 câu hỏi do LLM sinh và LLM chấm. Vì vậy "per-document beats a tuned fixed baseline" **chưa được chứng minh**. Bằng chứng gián tiếp thì mạnh và nhất quán: cấu hình tối ưu đổi theo bộ dữ liệu, loại câu hỏi và embedder.

### Cited Findings
- **Ekimetrics, "Adaptive Chunking: Optimizing Chunking-Method Selection for RAG" (de Moura Júnior, Lelong, Blangero; LREC 2026, 11–16/05/2026, pp. 11535–11551; arXiv 2603.25333) [PDF].**
  - **Corpus:** 33 PDF (9 kỹ thuật, 16 pháp lý, 8 khoa học xã hội), khoảng 1.18M token o200k. Mỗi tài liệu dài 523–391,660 token.
  - **Cách chọn:** chấm 5 metric nội tại (RC, ICC, DCC, BI, SC; trọng số bằng nhau) rồi chọn chunker cho từng tài liệu. Kết quả: page (đã hậu xử lý) cho 48% tài liệu, recursive s=1100 cho 42%, LLM-regex 6%, recursive s=600 3%.
  - **Pipeline:** BM25 top-50 + Qwen3-Embedding-4B top-50, rerank snowflake-arctic còn top-10, generator GPT-4.1 với T=0. QA sinh bằng GPT-4.1, chấm bằng G-Eval với GPT-4.1.
  - **Kết quả (Bảng 5):**

    | Chỉ số | Adaptive | LangChain recursive mặc định | Page thô |
    |---|---|---|---|
    | Retrieval Completeness | 67.68 | 58.08 | 59.09 |
    | Answer Correctness | 78.01 | 70.11 | 73.33 |
    | Số câu trả lời được (/99) | 65 | 49 | 49 |

  - Chỉ Retrieval Completeness có kiểm định: Wilcoxon p < 0.05 — [LREC 2026 PDF](https://aclanthology.org/2026.lrec-1.903.pdf); [GitHub ekimetrics/adaptive-chunking](https://github.com/ekimetrics/adaptive-chunking)
- **Ekimetrics: ba điểm tôi tự kiểm trong PDF.**
  - Abstract ghi "answers correctness to 72% (from 62-64%)". Con số này thực ra là hàng **Mean** (trung bình RC và AC: 71.77 so với 62.07 và 63.80), không phải Answer Correctness (78.01 so với 70.11 và 73.33).
  - Answer Correctness **bỏ qua các câu mô hình từ chối trả lời**: 65 câu cho Adaptive, 49 câu cho baseline. Mẫu số khác nhau.
  - Bài viết: "Although the recursive splitter with s=1100 achieves the highest average intrinsic score…". Nghĩa là phương pháp đơn lẻ tốt nhất (s=1100) **không** được chạy làm baseline RAG ở Bảng 5.
  - [LREC 2026 PDF](https://aclanthology.org/2026.lrec-1.903.pdf)
- Ekimetrics: chênh lệch metric nội tại giữa các phương pháp đứng đầu chỉ 0.4–2.4 điểm, nhưng ra tới 8–10 điểm Retrieval Completeness. Tác giả nói có "validated our approach on additional datasets" nhưng không công bố số — [LREC 2026 PDF](https://aclanthology.org/2026.lrec-1.903.pdf)
- Ekimetrics: tác giả cho rằng tài liệu có trang mang nghĩa (bảng, chú thích, tiêu đề điều khoản trùng trang) hợp với page-level, còn nội dung tường thuật dài hoặc phân cấp hợp với recursive — [LREC 2026 PDF](https://aclanthology.org/2026.lrec-1.903.pdf)
- **Gián tiếp: tối ưu đổi theo bộ dữ liệu.**
  - NVIDIA: page tốt nhất cho KG-RAG, 1024 token cho FinanceBench và RAGBattlePacket, 512 cho Earnings — [NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)
  - Bhat et al.: SQuAD đỉnh ở 64 token, NarrativeQA và TechQA ở 512–1024; Stella và Snowflake phản ứng khác nhau — [arXiv 2505.21700](https://arxiv.org/html/2505.21700v2)
  - Shaukat: dynamic token-size (DFC) tốt nhất ở Sinh học (0.534), Y tế (0.621), Vật lý (0.648); paragraph-group tốt nhất ở Pháp lý (Hit@5 khoảng 78%) — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)
- **Theo loại tài liệu.**
  - *Bảng và báo cáo tài chính:* element-based chunking (giữ bảng, thêm mô tả bảng) đạt QA 53.19 so với 48.23 của Base 512 — [arXiv 2402.05131](https://arxiv.org/html/2402.05131). NVIDIA giữ bảng nguyên khối; section-level chỉ thắng ở FinanceBench — [NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)
  - *Pháp lý:* bám ranh giới điều khoản là yếu tố "dominant" — [StrucChunk](https://arxiv.org/abs/2610.26313). Tiếng Việt: chunk phân cấp + metadata — [VLSP 2025](https://aclanthology.org/2025.vlsp-1.18.pdf)
  - *Bản vẽ kỹ thuật P&ID:* mọi phương pháp chỉ dựa trên văn bản đều hỏng, MRR từ 0.049 đến 0.106 — [arXiv 2603.24556](https://arxiv.org/abs/2603.24556)
  - *Truyện dài:* LumberChunker có lợi — [arXiv 2406.17526](https://arxiv.org/abs/2406.17526)
- **[snippet], chưa kiểm chứng.** Một bài trích dẫn Gomez-Cabello et al. (2025, hỗ trợ quyết định lâm sàng): recursive token cố định được 50% câu trả lời đánh giá đúng, adaptive được 87% (p = 0.001). Tôi không mở được bài gốc và không biết ngân sách token có được kiểm soát không — [arXiv 2604.17677](https://arxiv.org/pdf/2604.17677)

### Inferences
- Nếu baseline là cấu hình đã chỉnh theo từng corpus (như Qu et al. làm cho fixed-size), khoảng lợi còn lại của adaptive có thể nhỏ hơn nhiều so với 8–10 điểm Ekimetrics báo. Đây là suy luận, chưa được đo.
- Ngân sách token ở Ekimetrics khá cân: top-10, chunk trung bình 724 token (Adaptive), 773 (LangChain recursive mặc định), 669 (page thô). Vì vậy mức lợi của họ không đến từ việc nhồi thêm ngữ cảnh.
- Lợi ích thực tế của "chọn theo tài liệu" có lẽ nằm ở **phân loại theo loại tài liệu** (có bảng hay không, có heading hay không, có trang mang nghĩa hay không), hơn là tối ưu metric nội tại cho từng tài liệu. Quan sát chọn page cho 48% và recursive cho 42% gợi ý điều này.

### Gaps
- Không có nghiên cứu nào so adaptive với **cùng phương pháp đơn lẻ tốt nhất đã tinh chỉnh** trên downstream.
- Không có dữ liệu FAQ.
- Không có bản lặp độc lập của Ekimetrics.
- Ngôn ngữ corpus Ekimetrics không được nêu rõ. Chỉ có ghi chú rằng RC "can only be computed for English-language documents".

## Câu 3. Các nghiên cứu cố định tổng ngữ cảnh hay cố định top-k? Kích thước chunk tương tác với top-k và ngân sách thế nào? Kết quả nào đảo chiều khi cân ngân sách?

### Takeaway
Gần như mọi benchmark đều **cố định top-k**, không cố định số token. Vì vậy "chunk lớn thắng" (NVIDIA page-level, NarrativeQA ở 1024 token, structure-aware ở dầu khí, Base 512 ở FinanceBench) bị trộn với việc đưa nhiều văn bản hơn cho LLM. Chỉ Dense X cố định token khi chấm QA, và Śmigielski đặt trần 4000 token. Không có nghiên cứu nào chạy cả hai chế độ và báo trực tiếp một lần đảo chiều. Bằng chứng gián tiếp: metric hiệu quả theo token của Chroma đảo ngược lợi thế của chunk lớn.

### Cited Findings
- **Bảng kiểm soát ngân sách:**

  | Nghiên cứu | Cố định | Ghi chú |
  |---|---|---|
  | Chroma 2024 | top-k (5, 10) và "Min" | Precision và IoU ở mức token phạt trực tiếp token thừa ([Chroma](https://www.trychroma.com/research/evaluating-chunking)) |
  | Qu et al. 2024 | top-k (F1@5; sinh câu trả lời top-5) | Kích thước chỉnh riêng từng bộ dữ liệu ([arXiv 2410.13070](https://arxiv.org/html/2410.13070v1)) |
  | Bhat et al. 2025 | top-k (R@1–5) | Không bàn về confound ([arXiv 2505.21700](https://arxiv.org/html/2505.21700v2)) |
  | NVIDIA 2025 | top-10 | Page-level đưa vào khoảng 10 trang, so với 10×128 token ([NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)) |
  | Jimeno Yepes 2024 | top-10 | Aggregation vượt giới hạn token của GPT-4 ([arXiv 2402.05131](https://arxiv.org/html/2402.05131)) |
  | Taiwo & Yusoff 2026 | top-K, độ dài chunk khác nhau | 911 chunk (structure-aware) so với 4014 (fixed) ([arXiv 2603.24556](https://arxiv.org/abs/2603.24556)) |
  | PIC 2025 | top-5 và top-20 | Độ dài chunk khác nhau: PIC 42.8 từ, fixed 87.8, semantic 78.6 (độ lệch chuẩn 88.9), proposition 58.1 ([PDF](https://aclanthology.org/2025.findings-acl.422.pdf)) |
  | Dense X 2024 | **token** (EM@100, EM@500) | Lợi của proposition vẫn còn ([arXiv 2312.06648](https://arxiv.org/html/2312.06648)) |
  | Śmigielski 2026 | top-5, trần 4000 token | Không chuẩn hoá kích thước chunk ([arXiv 2606.00881](https://arxiv.org/html/2606.00881)) |
  | Ekimetrics 2026 | top-10 | Kích thước chunk trung bình gần nhau, 669–773 token ([PDF](https://aclanthology.org/2026.lrec-1.903.pdf)) |
  | Anthropic 2024 | top-5/10/20 | Top-20 tốt nhất; mỗi chunk thêm 50–100 token ([Anthropic](https://www.anthropic.com/news/contextual-retrieval)) |

- **Dense X dưới ngân sách token.** Proposition hơn passage +2.4 đến +3.4 EM ở mức 100 token (SimCSE 25.8 → 28.2; GTR 35.0 → 38.4) và +2.7 đến +4.1 EM ở mức 500 token — [arXiv 2312.06648](https://arxiv.org/html/2312.06648)
- **Chroma, top-5.** Chunk 800/400 có recall **thấp hơn** 200/0 (85.4 so với 88.1) dù mang nhiều token hơn, và IoU tệ hơn khoảng 4.6 lần (1.5 so với 6.9). Tác giả gợi ý recall đạt đỉnh rồi bị pha loãng — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **Bhat et al.** Trên SQuAD, R@5 giảm khi chunk lớn lên (Stella 0.8742 → 0.7113 từ 64 lên 1024) dù lượng văn bản tăng 16 lần. Trên NarrativeQA, R@5 tăng 0.1079 → 0.2695. Tác giả thừa nhận top-k cố định nên không tách được hiệu ứng kích thước khỏi lượng ngữ cảnh — [arXiv 2505.21700](https://arxiv.org/html/2505.21700v2)
- **Bennani & Moslonka 2026.** Có "vách" chất lượng ở khoảng 2.5k token. EM hưởng lợi từ ngữ cảnh lớn hơn, còn chất lượng ngữ nghĩa đạt đỉnh ở ngữ cảnh nhỏ — [arXiv 2601.14123](https://arxiv.org/abs/2601.14123)
- **[snippet], chưa kiểm chứng.**
  - Code2LoRA (miền code) cố định ngân sách k·c: chunk 512 nhỉnh hơn 256 (47.8 so với 46.9 EM ở 2,560 token); trên 5 cấu hình EM dao động tối đa 1.3 điểm — [arXiv 2606.06492](https://arxiv.org/pdf/2606.06492)
  - Splunk dẫn hướng dẫn của NVIDIA: time-to-first-token khoảng 2.0 giây ở chunk 256 so với 7.1 giây ở 1024; tăng top-k từ 4 lên 10 thì 3.6 → 7.9 giây — [Splunk](https://www.splunk.com/en_us/blog/artificial-intelligence/chunking-techniques.html)
- **FloTorch [snippet, vendor, chưa có nguồn gốc].** Ngân sách bằng nhau khoảng 2K token. Semantic với chunk trung bình 43 token đạt 54% độ chính xác end-to-end, thấp hơn recursive 512 (69%) 15 điểm — [PremAI (thứ cấp)](https://www.premai.io/blog/rag-chunking-strategies-the-2026-benchmark-guide/)

### Inferences
- **Ứng viên dễ đảo chiều nhất khi cân ngân sách token** (đều là suy luận, chưa đo):
  - Page-level của NVIDIA: top-10 trang so với top-10 chunk 128 token.
  - Structure-aware ở dầu khí: 911 chunk so với 4014. Nếu fixed có bước nhảy 384 ký tự thì chunk structure-aware dài trung bình khoảng 1,690 ký tự, tức khoảng 3.3 lần chunk 512 ký tự. Ở cùng top-K, structure-aware được nhiều văn bản hơn mà vẫn **thua** MAP và F1.
  - Base 512 thắng 128/256 ở FinanceBench.
- **Ngược chiều, có kết quả vẫn đứng dù kiểm soát hoặc bất lợi về ngân sách:**
  - PIC thắng fixed với chunk **ngắn hơn** (42.8 so với 87.8 từ).
  - Element-based của Unstructured: 20,843 chunk so với 16,046 của Base 512 cho cùng 80 tài liệu, tức chunk trung bình khoảng 394 token nếu phủ cùng lượng văn bản (ước lượng của tôi). Vẫn thắng QA 53.19 so với 48.23.
  - Proposition dưới ngân sách token cố định.
  - Ekimetrics, với kích thước chunk gần nhau.
- Một giả thuyết hợp lý từ Chroma và Bhat et al.: với câu hỏi factoid khu trú, chunk lớn làm **giảm** cả recall lẫn độ hiệu quả token. Với câu hỏi cần ngữ cảnh rộng, chunk lớn có lợi nhưng một phần lợi đó là do thêm ngữ cảnh. Muốn tách bạch thì phải chạy so sánh cùng ngân sách token: k × kích thước chunk = hằng số.

### Gaps
- Không tìm thấy nghiên cứu nào có bảng chạy **cùng cấu hình với cả top-k bằng nhau lẫn token bằng nhau** để chỉ ra đảo chiều. Đây là khoảng trống lớn nhất của tài liệu hiện có.
- Không có số đo ảnh hưởng của ngân sách lên contextual retrieval hay late chunking.

## Câu 4. Các nghiên cứu dùng metric nào, và mỗi metric thiên lệch ra sao?

### Takeaway
Metric quyết định "ai thắng". Recall hoặc Hits@k kiểu "chunk có chứa chuỗi đáp án" ưu ái chunk dài. Precision và IoU ở mức token (Chroma) phạt chunk dài và overlap. MRR/NDCG và MAP/F1 có thể cho thứ hạng ngược nhau trên cùng một thí nghiệm. LLM-judge và BERTScore thì bão hoà hoặc tự thiên vị, khi cùng một LLM vừa sinh QA vừa chấm.

### Cited Findings
- **Chroma.** Relevance chỉ là các đoạn trích do LLM sinh, không tìm các đoạn liên quan khác. Truy vấn tổng hợp có "specific style". IoU phạt token trùng do overlap, nên ưu ái không overlap. Precision và IoU gần như trùng nhau trong hầu hết bảng. Corpus nhỏ (472 truy vấn; có chỗ ghi 474). Không đo thời gian chunking — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **Bhat et al.** Đánh giá bằng so khớp chuỗi, ưu ái chunk lớn và bỏ sót truy hồi đúng về nghĩa. Một số khẳng định trong bài lệch với bảng: chữ nói NQ đạt đỉnh ở 1024 với cả hai mô hình, nhưng R@1 của Stella đạt đỉnh ở 512 — [arXiv 2505.21700](https://arxiv.org/html/2505.21700v2)
- **Qu et al.** Tài liệu ghép (Miracl*, NQ*) tạo ranh giới chủ đề nhân tạo, ưu ái semantic. BERTScore gần như không phân biệt được các phương pháp: 0.65 / 0.65 / 0.65 — [arXiv 2410.13070](https://arxiv.org/html/2410.13070v1)
- **PIC.** Hits@k = chunk chứa đáp án, metric ưu ái chunk dài. PIC vẫn thắng dù chunk ngắn hơn. EM thấp hơn retrieval rất nhiều, ví dụ Qwen top-5: 58.4 Hits nhưng 49.9 EM — [ACL 2025](https://aclanthology.org/2025.findings-acl.422.pdf)
- **Śmigielski.** Relevance = chunk chồng lên span đáp án trích xuất; nếu không có span thì mọi chunk của tài liệu liên quan đều tính là đúng. Tác giả nói chênh lệch có thể do "dataset selection and implementation effects" — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)
- **Taiwo & Yusoff.** Structure-aware thắng MRR (0.644) và NDCG nhưng thua MAP@5 và F1@5 (0.117 / 0.152 so với recursive 0.124 / 0.184). Bài ghi nhầm semantic có "lowest average retrieval time", trong khi bảng cho thấy chậm nhất (846 ms) — [arXiv 2603.24556](https://arxiv.org/abs/2603.24556)
- **Jimeno Yepes.** GPT-4 auto-eval không đáng tin với câu trả lời dài (29.08–43.97% so với chấm tay 35.46–53.19%), nên tác giả dùng chấm tay — [arXiv 2402.05131](https://arxiv.org/html/2402.05131)
- **Ekimetrics.** GPT-4.1 vừa sinh 99 cặp QA vừa chấm. Answer Correctness chỉ tính trên câu được trả lời — [LREC 2026](https://aclanthology.org/2026.lrec-1.903.pdf)
- **NVIDIA.** Thang 0–4 của RAGAS, LLM judge; không rõ cách quy về 0–1 — [NVIDIA](https://developer.nvidia.com/blog/finding-the-best-chunking-strategy-for-accurate-ai-responses/)
- **Shaukat.** Một judge LLM duy nhất, không có người kiểm mẫu. Bài nói tương quan "positive" giữa kích thước index và độ trễ, trong khi r khoảng −0.4 — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)
- **Anthropic.** Chỉ báo 1 − recall@20 ở mức chunk, không báo độ chính xác câu trả lời end-to-end — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Wang et al.** Faithfulness và relevancy do gpt-3.5 chấm, trên một tài liệu 10-K, khoảng 170 truy vấn sinh tự động — [arXiv 2407.01219](https://arxiv.org/html/2407.01219)

### Inferences
- Khi đọc một kết quả "phương pháp X thắng", cần hỏi ba câu: (1) metric có ưu ái độ dài không, (2) top-k hay ngân sách token, (3) truy vấn tổng hợp hay thật. Chroma (phạt độ dài) và Bhat, PIC (ưu ái độ dài) đo hai hướng ngược nhau, nên không cộng gộp được.
- Recall ở mức truy hồi và độ chính xác end-to-end có thể ngược nhau. Ví dụ LumberChunker trong Śmigielski: Recall@10 cao nhưng Acc@5 thấp hơn fixed. Báo cáo nên luôn có metric end-to-end.

### Gaps
- Không có nghiên cứu nào chấm cùng một thí nghiệm bằng cả metric ưu ái độ dài lẫn metric phạt độ dài để đo độ lớn của thiên lệch.

## Câu 5. Chi phí (số lần gọi LLM, độ trễ, kích thước index) của semantic, proposition, contextual so với mức lợi?

### Takeaway
Chi phí tăng theo bậc độ lớn: fixed dưới 1 giây; semantic vài phút; LLM hoặc proposition hàng giờ hoặc hàng trăm giờ GPU. Mức lợi đo được thì thường chỉ 0–5 điểm, ngoại trừ structure-aware. Structure-aware thường **rẻ hơn** (ít chunk, index nhỏ) mà vẫn có lợi. Đây là tỉ lệ chi phí/lợi ích tốt nhất trong bộ bằng chứng.

### Cited Findings
- **Thời gian chunking trung bình (Śmigielski 2026):** fixed dưới 1 giây; Recursive Semantic 4.90 phút; Max-Min 2.44 phút; GraphSeg 3.09 giờ; LumberChunker (GPT-OSS-20B) 8.37 giờ; Dense X 15.05 giờ. Nhiều lượt chạy chết vì giới hạn 48 giờ hoặc lỗi bộ nhớ spaCy với tài liệu trên 1 triệu ký tự — [arXiv 2606.00881](https://arxiv.org/html/2606.00881)
- **Dense X.** Khoảng 500 giờ GPU P100 để propositionize Wikipedia. Số đơn vị index: 256.9M proposition so với 41.4M passage, khoảng 6.2 lần. Propositionizer là Flan-T5-Large, huấn luyện trên 42,857 cặp do GPT-4 gán nhãn — [arXiv 2312.06648](https://arxiv.org/html/2312.06648)
- **Anthropic (VENDOR).** Chi phí một lần khoảng $1.02 cho mỗi triệu token tài liệu, dùng Claude 3 Haiku với prompt caching (giả định chunk 800 token, tài liệu 8k token). Prompt caching giảm chi phí tới 90%. Mỗi chunk thêm 50–100 token vào index — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Mangla 2026.** Contextual retrieval tốn 5.8–8.7 lần token đầu vào so với enrichment theo chunk, mà hiệu quả tương đương. Prefix đường dẫn section (không cần LLM) tương đương hoặc hơn khi retriever mạnh. Lời khuyên: "upgrade the retriever first, chunk at headers, and enrich mainly for lexical retrieval" — [arXiv 2603.23533](https://arxiv.org/abs/2603.23533)
- **Merola & Singh.** Contextualization dùng khoảng 20 GB VRAM trên RTX 4090 với tài liệu dài. Embedding NFCorpus mất khoảng 30 phút với fixed hoặc semantic; segmenter Qwen mất khoảng 2 lần (simple) và 4 lần (topic) thời gian đó. Late chunking rẻ hơn nhưng không thắng ổn định — [arXiv 2504.19754](https://arxiv.org/html/2504.19754)
- **Taiwo & Yusoff [PDF]:**

  | Chiến lược | Số chunk | Index | Thời gian truy hồi trung bình |
  |---|---|---|---|
  | Structure-aware | 911 | 15 MB | 431 ms |
  | Fixed | 4014 | 63.8 MB | 510 ms |
  | Recursive | 2637 | 41.9 MB | 567 ms |
  | Semantic | 10685 | 169.7 MB | 846 ms |

  - [arXiv 2603.24556](https://arxiv.org/abs/2603.24556)
- **Ekimetrics [PDF].** Thời gian chunking toàn corpus khoảng 1.18M token: LangChain recursive mặc định 0.04 giây; page thô 0.01 giây; recursive của nhóm 28–31 giây; LLM-regex (GPT-5) 146.85 giây; semantic 389.25 giây; Adaptive Chunking 210.66 giây — [LREC 2026](https://aclanthology.org/2026.lrec-1.903.pdf)
- **Shaukat 2026.** Topic-based chunking mất 133.79 giây so với 6.26 giây của paragraph-group. LLM segment-then-chunk dùng khoảng 5,672 MB RAM so với khoảng 873 MB. Truy vấn dưới 7 ms với mọi phương pháp — [arXiv 2603.06976](https://arxiv.org/html/2603.06976)
- **Unstructured.** Số chunk: Base 128 có 64,058; Base 512 có 16,046; element-based 20,843; Chipper Aggregation 62,529 — [arXiv 2402.05131](https://arxiv.org/html/2402.05131)
- **PIC.** Một lần gọi tóm tắt (GPT-4o-mini) cho mỗi tài liệu. Tác giả nói chi phí "significantly lower than methods requiring multiple LLM calls per document" nhưng không đưa số — [ACL 2025](https://aclanthology.org/2025.findings-acl.422.pdf)
- **Chroma.** LLM chunker mất "tens of minutes" trên khoảng 328k token. ClusterSemantic phải tính lại khi thêm dữ liệu — [Chroma](https://www.trychroma.com/research/evaluating-chunking)
- **Qu et al.** Không đo chi phí. Kết luận chi phí của semantic "not justified by consistent performance gains" — [arXiv 2410.13070](https://arxiv.org/html/2410.13070v1)
- **Bennani & Moslonka.** Overlap làm tăng chi phí index mà không có lợi đo được — [arXiv 2601.14123](https://arxiv.org/abs/2601.14123)

### Inferences
- Thứ tự đầu tư hợp lý theo bằng chứng:
  1. Retriever, hybrid và reranker trước. Mangla và Anthropic đều cho thấy reranker hoặc hybrid đóng góp phần lớn.
  2. Chunk theo cấu trúc hoặc header, kèm prefix đường dẫn (gần như miễn phí).
  3. Chỉ sau đó mới cân nhắc LLM-per-chunk (contextual hoặc enrichment), và chủ yếu khi dùng BM25 hoặc retriever yếu.
- Proposition và LLM chunker (8–15 giờ trên các corpus nhỏ) khó biện minh cho corpus doanh nghiệp lớn hoặc đổi thường xuyên, nhất là với ngôn ngữ ngoài tiếng Anh như tiếng Việt, nơi propositionizer chưa được kiểm chứng.

### Gaps
- Không có số chi phí bằng tiền độc lập cho contextual retrieval; con số $1.02 là của Anthropic.
- Không có số chi phí của late chunking: thời gian embed ngữ cảnh dài, yêu cầu mô hình 8k token trở lên.
- Không có số độ trễ end-to-end so sánh giữa các phương pháp, ngoài thời gian truy hồi của Taiwo và đoạn [snippet] về time-to-first-token của NVIDIA qua Splunk.
