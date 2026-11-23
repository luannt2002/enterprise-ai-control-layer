# C-1 (AdapChunk) design ideas vs published evidence and expert practice (as of 2026-11-23)

Scope note for the report writer: the C-1 facts below (parameters, measured results) come from the local file `/home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md` (§0–§9). That file is the only source for C-1 facts and is cited as "[C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md)". Every external claim has a URL. Vendor-run benchmarks are flagged **[VENDOR]**. Comparisons that did not control total context tokens are flagged **[NO TOKEN CONTROL]**. The search tool did 25 calls; anything not fetched or seen in a search result is listed under Gaps, not asserted.

Verdict scale: supported / mixed / refuted / no evidence.

| # | Idea | Verdict |
|---|---|---|
| 1 | LLM picks one chunking strategy per document, ~10 rules override | **no direct evidence**; indirect evidence mixed-to-negative |
| 2 | Atomic table/formula/image blocks + 1–2 sentences of context + raw content in metadata | **supported** (not splitting tables, keeping raw for the reader); **mixed** for "own chunk without the heading" |
| 3 | Heading breadcrumb prefixed to embedded text | **supported in direction, no isolated evidence** for heading paths specifically |
| 4 | Embed an LLM summary instead of raw text ("narrate then embed") | **refuted for summary-only embedding**; supported only as an *extra* representation |
| 5 | 28-field metadata schema | **supported as practice**, no controlled evidence on field count |
| 6 | Dense + in-app BM25, weighted sum 0.65/0.35, max-normalized BM25, exact-entity bonus | hybrid: **supported**; the specific raw-score blend: **mixed**; the entity bonus: **no evidence** (ad hoc) |
| 7 | Cross-encoder rerank + fixed threshold 0.5 | rerank: **supported**; fixed threshold on raw logits: **refuted by the model's own docs** |
| 8 | Answer-prompt rules (sources only, [Nguồn N], verbatim quotes, Điều→Khoản→Điểm, explicit refusal) | **supported as vendor guidance**; no controlled effect sizes found |
| 9 | Layered evaluation + 8-code failure taxonomy | **supported / consistent** with Barnett et al. 2024; C-1 adds ingestion codes Barnett lacks, but lacks 3 of Barnett's answer-side codes |

## Idea 1 — LLM per-document chunking-strategy selection (+ ~10 deterministic override rules)

### Takeaway
No published study found that tests "an LLM picks one of N chunking strategies per document" against the best single strategy. The closest controlled evidence says fixed-size chunking matches or beats semantic chunking on real (non-stitched) documents, and that the embedding model matters more than the chunker. Structure-aware chunking (by document elements or paragraphs) has positive evidence, but it is a single deterministic method, not an LLM router. C-1's own data agrees: fixed 512-word windows beat every "smart" strategy. That comparison is confounded by context volume (1,956 vs 572 words per question).

### Cited Findings
- **Vectara / Qu, Tu, Bao, "Is Semantic Chunking Worth the Computational Cost?" (arXiv 2410.13070, 16 Oct 2024).** Compares fixed-size with breakpoint-based and clustering-based semantic chunking on document retrieval, evidence retrieval and answer generation. Conclusion: "the computational costs associated with semantic chunking are not justified by consistent performance gains"; recommends fixed-size as "a more efficient and reliable choice for practical RAG applications." — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - Semantic chunking won only on artificially "stitched" documents (e.g., NQ* F1@5: fixed 43.79 vs breakpoint 63.93). On original long documents fixed-size won: HotpotQA 90.59 vs 87.37 vs 84.79; ConditionalQA 68.11 vs 64.44 vs 65.94. — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - Answer-generation BERTScore was essentially identical across chunkers (e.g., ExpertQA 0.65/0.65/0.65). — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - Embedding model choice mattered more: stella beat bge-large by 7.44% F1 on average (p = 1.59×10⁻⁵). — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - Two authors are Vectara employees. Generator top-5 chunks; **[NO TOKEN CONTROL]**: chunk count is fixed, so the token volume varies by chunker. — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - A search-result summary says this paper appeared at NAACL 2025. Not verified on the ACL Anthology. — [search summary pointing to arXiv](https://arxiv.org/abs/2410.13070)
- **Unstructured / Jimeno Yepes et al., "Financial Report Chunking for Effective RAG" (arXiv 2402.05131, Feb 2024). [VENDOR]**: Unstructured's own Chipper model.
  - Element-based (structure-aware) chunking: a Title element starts a new chunk, a table starts a new chunk "preserving the entire table". — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
  - On FinanceBench (80 reports, 141 questions per a reimplementation), manual Q&A accuracy: Base 512 tokens 48.23%; Keywords Chipper 53.19%; Prefix & Table Description Chipper 53.19%; Summary Chipper 51.77%. Base 128 was 35.46%; Base 256 was 36.88%. — [arXiv HTML](https://arxiv.org/html/2402.05131v2); size from [GitHub FinRAG](https://github.com/Mayur404/FinRAG)
  - Authors: "best basic chunk size varies from data to data", which motivates structure-based chunking over per-corpus size tuning. — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
  - Caveat: no plain Chipper configuration without metadata exists, so the structure effect and the metadata effect cannot be separated. The Discussion cites "50% vs 53.19%", which matches no table row. — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- **Shaukat, Adnan, Kuhn (Univ. Canberra), "A Systematic Investigation of Document Chunking Strategies and Embedding Sensitivity" (arXiv 2603.06976, 7 Mar 2026, preprint).** 36 strategies × 6 domains × 5 embedders; relevance judged by an LLM (Mixtral-8x22B); metric nDCG@5. — [arXiv HTML](https://arxiv.org/html/2603.06976)
  - Results: paragraph-group chunking was best (≈0.459); dynamic token-size adaptive chunking ≈0.441; LLM boundary detection ≈0.415 (second tier); naive fixed character chunking 0.244. No number is given for token-based fixed chunking. — [arXiv HTML](https://arxiv.org/html/2603.06976)
  - **[NO TOKEN CONTROL]**: the paper does not describe controlling chunk size or context tokens. — [arXiv HTML](https://arxiv.org/html/2603.06976)
  - Authors: "stronger embeddings amplify the gains from good chunking rather than replacing the need for it." bge-m3 mean 0.456 vs MiniLM 0.416. — [arXiv HTML](https://arxiv.org/html/2603.06976)
  - LLM-based chunkers used the most RAM (≈5.4–5.7 GB). — [arXiv HTML](https://arxiv.org/html/2603.06976)
- **"Rethinking Chunk Size for Long-Document Retrieval" (arXiv 2505.21700, Fraunhofer, 2025)** studies fixed-size chunking only. It argues no chunk size is optimal for all datasets, and that document length, domain and dataset diversity affect retrieval. This supports tuning size per corpus, not per-document LLM routing. — [arXiv PDF](https://arxiv.org/pdf/2505.21700) (seen via search summary only)
- **Microsoft Azure AI Search (Berntson, 2023). [VENDOR]** Chunk-boundary strategies barely differed. Recall@50 (vector only, Ada-002): 512 tokens 42.4; 512 tokens preserving sentence boundaries 42.4; 512 tokens with 25% overlap 43.9. — [Microsoft Tech Community](https://techcommunity.microsoft.com/blog/azure-ai-foundry-blog/azure-ai-search-outperforming-vector-search-with-hybrid-retrieval-and-reranking/3929167) (numbers from search snippet; the page itself returned 403)
- **Anthropic (19 Sep 2024)**: chunk size, boundaries and overlap affect performance, but no optimum is given; "run evals on your own use case". — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Barnett et al. 2024** call heuristic versus semantic chunking an open research question, and list chunk size and strategy as things to calibrate. — [arXiv HTML](https://arxiv.org/html/2401.05856)
- **Other reported findings (secondary, not verified at the primary source):**
  - A clinical study (Gomez-Cabello et al., 2025) reportedly found adaptive chunking 87% accurate vs 50% for fixed recursive chunking (p = 0.001). Blogs quote the baseline inconsistently (13% vs 50%).
  - "Query-Adaptive Semantic Chunking" (arXiv 2605.22834, 2026) adapts chunks per query, not per document.
  - Both via [search summary](https://arxiv.org/pdf/2605.22834).
- **C-1's own measurements:**
  - RAGAS composite: baseline_fixed 512 words 0.829, semantic 0.756, hdt 0.720, hybrid 0.707, proposition 0.640.
  - DeepEval: 0.844 vs 0.832, 0.792, 0.791, 0.731.
  - The headline configuration `adapchunk_full` (LLM + rules) never appears in the 12-document table. On 4 documents it lost Context Recall to fixed chunking on all 4 (e.g., 0.858 vs 0.508).
  - Selector accuracy: 50% on the 40-document set with original labels; 86.2% only after labels were edited post hoc.
  - Context volume (re-measured 23/11): fixed 1,956 words/question vs HDT 572, HYBRID 547, SEMANTIC 886.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §0, §7.

### Inferences
- The defensible core of idea 1 is "documents differ structurally". Expert practice handles that with **one deterministic structure-aware chunker** that uses headings and elements when they exist and falls back to size-based windows: Unstructured's element/title chunking, or paragraph grouping. Size and overlap are then **tuned per corpus by eval**. A per-document LLM verdict that nobody can test is not the expert answer.
- The C-1 selector's failure mode (SEMANTIC and HYBRID misclassified 7/10 and 8/10) is consistent with the Vectara finding: the strategies differ little on real documents. The label being predicted carries little retrieval-relevant signal, so neither LLM nor human labels can be "right" in a way that changes outcomes.
- The ~10 override rules have no external evidence base. They are hand-tuned thresholds on a profile. No study validates thresholds such as `mixed_content_score > 0.4`.
- Any claim that adaptive beats fixed must be re-run at an equal context-token budget. The C-1 fixed baseline read 3.4× more words than HDT. None of the external chunking studies found controls tokens either (Vectara, Shaukat, Unstructured all fix top-k).

### Gaps
- No paper found that evaluates an LLM "chunking-strategy router" per document against the best single strategy at equal tokens.
- The Chroma chunking study (Smith & Troynikov 2024) and NVIDIA's 2025 chunking benchmark (page-level chunking) were not fetched in this session; their numbers are not reported here.
- The Gomez-Cabello clinical result was seen only in a search summary.

## Idea 2 — Atomic blocks (tables/formulas/images never split; own chunk with 1–2 context sentences; raw table/LaTeX kept for the answer LLM)

### Takeaway
"Never split a table" and "give the reader the raw table" are mainstream expert practice. Unstructured starts a new chunk per table and stores `text_as_html`. LangChain's multi-vector pattern retrieves by a table summary but hands the raw table to the LLM. What is weaker is C-1's choice to make each table its own chunk with only 2 neighbouring sentences and **no section heading in the chunk text**. Experts attach a caption or description and section context instead. No study isolates "2 sentences before/after".

### Cited Findings
- **Unstructured financial-chunking paper. [VENDOR]**
  - "If a table element is found, a new chunk is started, preserving the entire table"; basic chunking has no table identification. — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
  - Its "Prefix & Table Description" variant uses the first two sentences of a chunk and, for tables, a caption-based description. Results: manual Q&A 53.19%, best BLEU 0.400 among single-metadata variants. — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- **Unstructured docs.**
  - Tables are `Table` elements; `text_as_html` is the "HTML representation of extracted tables. Only applicable to table elements."
  - "By default, Unstructured will automatically extract all tables for all doc types."
  - `CompositeElement` is "a chunk formed from text (non-Table) elements".
  - After chunking, `image_base64` is not preserved.
  - — [Unstructured docs](https://docs.unstructured.io/open-source/concepts/document-elements)
- **LangChain multi-vector retriever (2023):** "embed a doc reference (e.g., summary) that is optimized for search … but retrieve the raw doc (table, text, image) to give complete context for LLM answer synthesis." Summaries are linked by ID to raw tables in a docstore. The motivation given: naive chunking "may split tables". — [LangChain blog](https://www.langchain.com/blog/semi-structured-multi-modal-rag)
- **Cohere Rerank** (v3.0+) accepts structured data as YAML strings. Key order matters because long documents are truncated. — [Cohere docs](https://docs.cohere.com/docs/reranking-best-practices)
- **bge-reranker-v2-m3:** the model card's Transformers example tokenizes with `max_length=512`. — [Hugging Face](https://huggingface.co/BAAI/bge-reranker-v2-m3)
- **C-1 implementation:**
  - Each TABLE/FORMULA/IMAGE becomes its own chunk: 2 last sentences of the previous TEXT + content + 2 first sentences of the next TEXT. `original_content` holds the raw block.
  - The design doc said "attach to nearest chunk"; the code isolates the block instead.
  - Sentence split regex `(?<=[.!?])\s+` breaks on "TP.HCM", "v.v.".
  - The C-1 table-cut metric gave 63 for every strategy, so it cannot discriminate.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §2 L2/L6, §7.2, §8

### Inferences
- An isolated table chunk without its heading path or caption in the chunk text depends on those 2 sentences to be findable. Tables are often preceded by headings, not prose, so context_before can be empty. The expert alternative is to embed a **caption or LLM table description plus the section heading**, and return the raw table to the reader (multi-vector). This combines ideas 2, 3 and 4 correctly.
- Very large tables collide with model limits: C-1 truncates embedding text at 12,000 characters, and the reranker example uses 512 tokens. "Never split" needs a fallback. A common approach is row-group splitting that repeats the header row; no source was found for it in this session (see Gaps).
- Keeping `original_content` for the answer LLM is well aligned with practice (`text_as_html`, docstore raw retrieval).

### Gaps
- No controlled study found on how many context sentences an isolated table chunk should carry.
- No source fetched for "repeat header row when splitting large tables". It is common folklore but unverified here.
- No evidence found specific to LaTeX formulas as atomic chunks.

## Idea 3 — Prefixing the heading breadcrumb to the embedded text

### Takeaway
The direction is strongly supported. Anthropic's Contextual Retrieval prepends 50–100 tokens of chunk-specific context and cuts top-20 retrieval failures by 35% (embeddings only) and 49% (with contextual BM25). But Anthropic's context is LLM-written and chunk-specific, and Anthropic reports that *generic* document summaries gave "very limited gains". A heading path sits between the two. It is cheap and deterministic, but no controlled study isolating the heading-path prefix was found.

### Cited Findings
- **Anthropic, "Introducing Contextual Retrieval" (19 Sep 2024). [VENDOR]**
  - Prepended context is "usually 50–100 tokens"; Claude 3 Haiku wrote it.
  - Top-20 failure rate (1 − recall@20, averaged over codebases, fiction, ArXiv and science papers; Gemini Text 004 embeddings):
    - baseline 5.7%;
    - contextual embeddings 3.7% (−35%);
    - plus contextual BM25 2.9% (−49%);
    - plus reranking 1.9% (−67%).
  - Cost about $1.02 per million document tokens with prompt caching.
  - "Adding generic document summaries gave very limited gains, and summary-based indexing performed poorly."
  - — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Barnett et al. 2024, lesson:** "Adding meta-data improves retrieval". Adding file name and chunk number to the retrieved context helped the reader (AI Tutor case). — [arXiv HTML](https://arxiv.org/html/2401.05856)
- **LlamaIndex:** by default "any metadata that is set will be used in both embeddings generation and LLM". `excluded_embed_metadata_keys` / `excluded_llm_metadata_keys` control which keys go into the embedded text and the LLM text. This makes "prefix structure into the embedded text" the framework default. — [LlamaIndex schema docs](https://docs.llamaindex.ai/en/stable/api_reference/schema/); [Medium tutorial](https://medium.com/@abul.aala.fareh/customizing-documents-in-llamaindex-357de97d3917)
- **Unstructured financial paper:** its "Prefix" variant (first two sentences, or caption description for tables) was the best single-metadata variant on page accuracy (67.38%, vs summary 62.41%, keywords 46.10%). — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- **C-1 implementation:**
  - Embedded text = `structural_path + "\n" + (narrative or text)`.
  - In HDT the heading text is *not* in the chunk text, only in the path.
  - The heading level is capped at H3, so Điều > Khoản > Điểm (H4/H5) collapse into one level.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §2 L2/L6/L7, §8

### Inferences
- The heading path is a deterministic, zero-cost subset of what contextual retrieval provides. It should help most when chunks are ambiguous without their section (legal clauses, "Chương 3 > 3.1"). For Vietnamese legal text the H3 cap loses the Điều/Khoản identity that the path is supposed to carry. Fix the cap before measuring this idea.
- The expert upgrade path is to start with path + document title (free), then A/B against Anthropic-style chunk-specific LLM context on the same eval at equal tokens. Anthropic's own result implies chunk-specific context beats generic document-level context.
- Anthropic's evaluation is vendor-run, English, recall@20 only. It is not evidence for Vietnamese, and not an end-to-end answer-quality number.

### Gaps
- No controlled study found that isolates "heading breadcrumb prefix" vs "no prefix" vs "LLM contextual prefix" on the same corpus.
- dsRAG "contextual chunk headers" and Jina "late chunking" (arXiv 2409.04701) were not fetched; their numbers are not reported.

## Idea 4 — "Narrate then embed" (embed a 1–2 sentence LLM summary instead of the raw chunk)

### Takeaway
Summary-*only* embedding is the weak variant. Anthropic explicitly reports "summary-based indexing performed poorly". Dense retrievers are already weak on rare entities (BM25 beat DPR 71.2 vs 49.7 on entity questions), and a 1–2 sentence summary is likely to drop exactly those tokens. The expert pattern keeps the raw text: **expansion, not replacement**. Examples are doc2query appending queries, Anthropic prepending context, and multi-vector indexing that adds a summary vector *alongside* the raw one and returns the raw document.

### Cited Findings
- **Anthropic (19 Sep 2024)**: "summary-based indexing performed poorly"; generic document summaries gave "very limited gains". Its recommended method prepends context to the *raw* chunk before embedding and also builds BM25 on the contextualized chunk. — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Sciavolino, Zhong, Lee, Chen, "Simple Entity-Centric Questions Challenge Dense Retrievers" (EMNLP 2021).**
  - On EntityQuestions, DPR averaged 49.7% vs BM25 71.2% retrieval accuracy.
  - Attributed to dense models' difficulty with infrequent entities.
  - — [ACL Anthology](https://aclanthology.org/2021.emnlp-main.496/); [arXiv](https://arxiv.org/pdf/2109.08535v3)
- **Doc2Query-- (Gospodinov, MacAvaney, Macdonald; ECIR 2023).**
  - Doc2Query *appends* generated queries to the document.
  - Hallucinated expansions "harm retrieval effectiveness and inflate the index"; filtering them with a relevance model improved effectiveness by up to 16%.
  - Sources disagree on the side effects: query time −23% and index −33% per the authors' page, vs −30% and −48% per a ResearchGate listing.
  - — [arXiv](https://arxiv.org/abs/2301.03266); [authors' page](https://smac.pub/ecir2023-doc2querymm); [ResearchGate](https://www.researchgate.net/publication/369320122_Doc2Query-_When_Less_is_More)
- **LangChain multi-vector retriever (2023):** embed a summary *for search* but return the raw document for synthesis; summary and raw are linked by ID. — [LangChain blog](https://www.langchain.com/blog/semi-structured-multi-modal-rag)
- **Unstructured financial paper. [VENDOR]**
  - Page accuracy: Summary Chipper 62.41% vs Prefix 67.38% vs Keywords 46.10%.
  - Manual Q&A: summary 51.77% vs prefix/keywords 53.19%.
  - Not a clean ablation; whether metadata was embedded is not stated.
  - — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- **C-1:**
  - Mistral-small writes a 1–2 sentence summary per chunk; the vector is built from `path + narrative`, not the full text, whenever a narrative exists.
  - The known failure: a chunk containing "Gemini 2.5 Flash" was not retrieved by vector search. BM25 was added afterwards. Its causal link to the narrator is marked "suspected, NOT MEASURED".
  - The BM25 index does include `text + original_content`, so the lexical path still sees raw tokens.
  - The Streamlit app path skips the narrator entirely, so the app and the eval pipeline index differently.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §1, §2 L7, §4, §8

### Inferences
- Verdict **refuted for summary-only embedding**. The published expert designs all keep the raw text in the index: Anthropic (context + raw), doc2query (raw + queries), multi-vector (summary vector + raw vector, or summary vector pointing to raw). C-1's design is an outlier.
- Cheap fix in line with expert practice: embed `path + raw text` (optionally + narrative as a prefix, or as a second vector per chunk with the same parent id). Keep BM25 on raw text. Then run the "Gemini 2.5 Flash" test with BM25 off to check whether the narrator was the cause.
- The narrator looks most useful for **non-text blocks** (table and image descriptions), which is where LangChain and Unstructured apply summaries. Prose chunks gain little from it.

### Gaps
- No controlled A/B found of "summary-only" vs "raw" vs "raw+summary" dense embeddings with exact-term/ID queries. Anthropic states the result but publishes no table for it.
- HyDE (Gao et al. 2022) and RAPTOR (Sarthi et al. 2024) were not fetched.

## Idea 5 — 28-field chunk metadata schema (strategy, structural path, block types, page, line range, OCR bbox, ingest run id, chunker version)

### Takeaway
Rich provenance metadata is standard practice. Unstructured ships a similar field set out of the box (page_number, coordinates, parent_id, category_depth, text_as_html, languages, orig_elements, detection_class_prob, is_continuation). Barnett et al. found adding metadata improves retrieval. No study evaluates how many fields to store. The known pitfalls are operational: which fields go into the embedded text vs the LLM context vs filters only, and keeping volatile fields (run ids) out of hashing and embedding.

### Cited Findings
- **Unstructured element metadata:** `filename`, `file_directory`, `last_modified`, `filetype`, `coordinates` (points + system), `parent_id` ("may be used to infer where an element resides within the overall hierarchy"), `category_depth`, `image_base64`, `text_as_html`, `languages`, `emphasized_text_*`, `orig_elements`, `is_continuation`, `detection_class_prob`, `page_number`, `element_id` (UUIDs via `unique_element_ids=True`). — [Unstructured docs](https://docs.unstructured.io/open-source/concepts/document-elements)
- **LlamaIndex:**
  - `metadata` is "a flat dictionary … used by vector DBs for metadata filtering".
  - Per-key exclusion from embedding text vs LLM text; excluding a key from embedding does not delete it.
  - — [LlamaIndex schema docs](https://docs.llamaindex.ai/en/stable/api_reference/schema/); [community thread](https://community.llamaindex.ai/llamaindex-excluded-embed-metadata-keys-yWvhmrJdNjjV)
- **LlamaIndex hashing pitfall (practitioner report):** `Node.hash` and the `IngestionCache` key include all metadata (`MetadataMode.ALL`) and ignore the exclusion lists. A change to any volatile metadata field therefore forces re-embedding of unchanged content. Fix proposed in PR #21462 (merge status unknown). — [blog](https://sebastiantirelli.com/writing/llamaindex-embedding-churn/); [GitHub PR](https://github.com/run-llama/llama_index/pull/21462)
- **Barnett et al. 2024:** "Adding meta-data improves retrieval" (file name + chunk number). — [arXiv HTML](https://arxiv.org/html/2401.05856)
- **C-1 fields:** strategy group (`strategy_used`, `document_type`, `confidence_score`, `override_reason`); structure (`structural_path`, `section_title`, `heading_level`, `block_types`, `is_atomic`, `content_format`, `line_start/end`); content (`text`, `narrative`, `original_content`); source (`document_id`, `source_file`, `page_number`, `language`); OCR (`ocr_provider`, `image_type`, `bounding_box`); trace (`ingest_run_id`, `chunker_version`). Embedded text uses only path + narrative/text. — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §3

### Inferences
- C-1's schema maps almost one-to-one onto Unstructured's (page, coordinates, hierarchy, table HTML, language) plus pipeline-trace fields (`ingest_run_id`, `chunker_version`, override reason). The trace fields are what make the failure taxonomy (idea 9) diagnosable, e.g., METADATA_LOSS and CHUNK_BOUNDARY. That is the strongest argument for keeping them.
- Expert rule of thumb from the LlamaIndex design: decide per field whether it is **embedded**, **shown to the LLM**, or **filter/debug only**. Volatile fields (`ingest_run_id`, timestamps) must stay out of embedding text and content hashes.
- C-1 also stores both nested `metadata` and flattened copies in the Qdrant payload. That doubles the places that can drift. Single source plus payload indexes on the filter fields is the leaner design (inference, not sourced).

### Gaps
- No published study found that measures which metadata fields production RAG teams actually filter or cite on, or the effect of metadata richness on answer quality.
- Azure AI Search / Vectara metadata-filtering docs were not fetched.

## Idea 6 — Hybrid retrieval: dense + in-app BM25, weighted sum 0.65/0.35, BM25 normalized, exact-entity bonus for tokens with digits/dots

### Takeaway
Adding a lexical channel is one of the best-supported RAG interventions: Anthropic −49% vs −35% failure, Microsoft hybrid > vector on every dataset, BM25 ≫ DPR on entity questions, and hybrid leads on Vietnamese legal benchmarks. C-1's *specific* fusion is the weak part. It sums raw cosine with max-normalized BM25, the scheme Qdrant's docs call unreliable because scales "shift per query". A 2026 study shows any fusion can push relevant documents below the better single retriever on 13–48% of queries. The exact-entity bonus has no published counterpart beyond "legal-specific tokenization" and exact-match channels. The in-app, never-refreshed BM25 index is the opposite of the native sparse or full-text indexes vendors provide.

### Cited Findings
- **Microsoft Azure AI Search (Berntson, 2023). [VENDOR]**
  - Setup: 512-token chunks, 25% overlap, Ada-002.
  - NDCG@3 on customer data / NDCG@10 BEIR / NDCG@10 MIRACL:

    | Method | Customer | BEIR | MIRACL |
    |---|---:|---:|---:|
    | Keyword | 40.6 | 40.6 | 49.6 |
    | Vector | 43.8 | 45.0 | 58.3 |
    | Hybrid (RRF) | 48.4 | 48.4 | 58.8 |
    | Hybrid + semantic ranker | 60.1 | 50.0 | 72.0 |

  - Fusion is RRF.
  - — [Microsoft Tech Community](https://techcommunity.microsoft.com/blog/azure-ai-foundry-blog/azure-ai-search-outperforming-vector-search-with-hybrid-retrieval-and-reranking/3929167) (numbers from search snippet; page returned 403)
- **Anthropic (2024)**: contextual BM25 on top of contextual embeddings: 3.7% → 2.9% top-20 failure. Results are combined with "rank fusion techniques"; no weights are given. — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Sciavolino et al. (EMNLP 2021)**: BM25 71.2% vs DPR 49.7% on entity-centric questions. — [ACL Anthology](https://aclanthology.org/2021.emnlp-main.496/)
- **Qdrant docs (accessed Nov 2026).**
  - "Dense (cosine, bounded) and BM25 (unbounded) scores live on different scales that also shift per query … a fixed alpha over raw scores tends to be dominated by whichever retriever has larger raw magnitudes on a given query."
  - Native options by version:
    - RRF (v1.10; default k = 2);
    - DBSF distribution-based score fusion (v1.11; μ ± 3σ normalization);
    - parameterized RRF k (v1.16);
    - weighted RRF (v1.17).
  - Native sparse vectors (e.g., SPLADE++) and BM25 full-text on payload fields.
  - Weights should be tuned on an eval set; otherwise keep the defaults.
  - — [Qdrant docs](https://qdrant.tech/documentation/concepts/hybrid-queries/)
- **Weaviate. [VENDOR]**
  - `relativeScoreFusion` (min-max normalize each list, then weighted sum) became the default in v1.24; `rankedFusion` (RRF) was the default before that.
  - Weaviate's internal FIQA benchmark claimed ~6% better recall than RRF; the full numbers are unpublished.
  - Default alpha is 0.75. Pre-1.24 upgrades silently switch fusion type.
  - Third-party caveat: min-max is unstable when top scores are bunched or lists are short.
  - — [Weaviate blog](https://weaviate.io/blog/hybrid-search-fusion-algorithms); [Weaviate docs](https://docs.weaviate.io/weaviate/api/graphql/search-operators); [BigDataBoutique](https://bigdataboutique.com/blog/hybrid-search-fusion-methods-compared)
- **"The Fusion Tax: A Diagnostic Analysis of When Hybrid Retrieval Hurts" (Chauhan & Agarwal, arXiv 2610.30612, 22 Oct 2026; IEEE Access vol. 14).**
  - Setup: BM25, 5 dense encoders, SPLADE, a cross-encoder; 7 BEIR datasets; 3 fusion functions.
  - The best fusion (dense-weighted score interpolation) ranks relevant documents below the better component on 13–48% of queries, and below dense-only on 8–21%, even though hybrid wins in aggregate.
  - RRF carries a higher tax wherever dense is clearly stronger.
  - Fusion failure transfers unreliably across corpora; "do not fuse" is a valid outcome; decide from the measured sparse–dense balance of the target corpus.
  - — [arXiv](https://arxiv.org/abs/2610.30612)
- **Vietnamese-specific.**
  - EACL 2026 Findings multi-domain Vietnamese IR benchmark (uses ALQAC and the Zalo Legal Text Retrieval Challenge): BM25 alone is strong; linear-interpolation hybrids with BM25 "consistently occupy leading positions"; MRR@10 > 95 on ALQAC. — [ACL Anthology PDF](https://aclanthology.org/2026.findings-eacl.110v2.pdf) (via search summary)
  - ViLegalExpert (arXiv 2609.39189, 2026), real consultation questions: hybrid F1 18.06 vs BM25 16.03 vs dense 12.40. — [arXiv PDF](https://arxiv.org/pdf/2609.39189) (via search summary)
  - Pham et al. 2022 (arXiv 2209.14494): word segmentation (VnCoreNLP) + BM25+ and combined scoring (√BM25 × cosine) gave the best results. — [arXiv PDF](https://arxiv.org/pdf/2209.14494) (via search summary)
  - A Vietnamese legal LLM benchmark (arXiv 2512.14554) uses "legal-specific tokenization that preserves article numbers and legal references" + PhoBERT dense + Elasticsearch exact match, fused by RRF. — [arXiv HTML](https://arxiv.org/html/2512.14554v5) (via search summary)
  - A DSC 2026 repo notes that compound words such as "mức lương cơ sở" are split into loose unigrams without segmentation. It reports BM25 0.8112, dense 0.8307, 0.7·dense + 0.3·BM25 hybrid 0.8633. — [GitHub LawRetrieval](https://github.com/nlmhoagn/LawRetrieval)
- **C-1 implementation:**
  - Pipeline: vector top_k×4 + BM25 top_k×6 → `0.65·cosine + 0.35·(bm25/bm25_max) + 0.12·bonus`. When the query matches an ASCII-letter+digit pattern, weights become ≤0.45/≥0.55.
  - The BM25 index is built in app by scrolling the whole collection, cached per collection and **never refreshed**.
  - The tokenizer `\b[\w]+(?:[.\-_/][\w]+)*\b` (syllable-level for Vietnamese) keeps "2.5"-style IDs whole.
  - Only 2 unit tests exist; no benchmark of vector-only vs hybrid.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §4

### Inferences
- Correction to the brief: C-1 normalizes BM25 by **max only** (`bm25/bm25_max`), not min-max, and leaves cosine raw. That is exactly the scale-mismatch case Qdrant warns about.
- Expert alternative, in rough order of evidence:
  1. Native sparse/BM25 in the vector DB (Qdrant sparse vectors or full-text index; Elastic, Weaviate and Vespa equivalents), updated at upsert.
  2. RRF or DBSF fusion with weights tuned on an eval set.
  3. A cross-encoder over the fused list.
  4. Measure per-query whether fusion hurts (Fusion Tax), and keep "dense-only" or "BM25-only" as candidate configurations.
- The exact-entity bonus is a hand-made version of an exact-match channel. For Vietnamese legal text the stronger, sourced pattern is tokenization that preserves article/decree numbers (e.g., "135/2025/QH15", "Điều 5") plus word segmentation. Note the C-1 trigger regex uses `[a-zA-Z]` and will not reliably fire on Vietnamese-diacritic words (inference from the regex, not measured).
- Because the BM25 cache is never refreshed, new uploads are invisible to the lexical channel. This is a silent failure in the "hỏng âm thầm" class; it needs a count check (indexed docs vs collection size).

### Gaps
- No controlled comparison found of C-1-style "raw cosine + max-normalized BM25 + entity bonus" vs RRF/DBSF on the same corpus.
- SPLADE papers, the Elastic RRF docs, Vespa hybrid docs, and the Qdrant BM42 benchmark controversy (2024) were not fetched this session.
- No primary-source number found comparing Vietnamese syllable-level vs word-segmented BM25 on a current benchmark (only Pham et al. 2022 via summary).

## Idea 7 — Cross-encoder reranking (bge-reranker-v2-m3) + fixed score threshold 0.5

### Takeaway
Reranking is well supported: Anthropic 2.9% → 1.9% failure; Microsoft +11.7 NDCG@3 on customer data, vendor-run. A fixed 0.5 threshold on bge-reranker-v2-m3 output is unsafe by the model's own documentation. `compute_score` returns **unbounded raw logits** (e.g., −5.65) unless `normalize=True` applies a sigmoid (e.g., 0.0035). Cohere says even its normalized [0, 1] scores are query-dependent and non-linear, and must be **calibrated** per domain. The expert default is rank-based top-k after reranking (Anthropic: ~150 → top-20), or a calibrated threshold.

### Cited Findings
- **BAAI bge-reranker-v2-m3 model card.**
  - The output is a relevance score, not an embedding; "the score can be mapped to a float value in [0,1] by sigmoid function".
  - Example: `compute_score(['query','passage'])` → −5.65234375; with `normalize=True` → 0.003497.
  - Raw examples range from −8.19 to 5.26. No threshold guidance is given.
  - Multilingual; based on bge-m3; the example uses `max_length=512`.
  - — [Hugging Face](https://huggingface.co/BAAI/bge-reranker-v2-m3)
- **Cohere rerank best practices (undated, accessed Nov 2026).**
  - "Relevance scores are normalized to be in the range [0, 1]", but "you can't assume that a document with a relevance score of 0.9109375 is twice as relevant" as one at 0.044, and "the score is query dependent".
  - Recommended calibration: 30–50 representative queries, each paired with a borderline-relevant document; use the average score as the reference threshold.
  - — [Cohere docs](https://docs.cohere.com/docs/reranking-best-practices)
- **Anthropic (2024):** retrieve ~150 chunks, rerank (Cohere), pass the top 20. Among 5, 10 and 20, 20 performed best. Reranking more chunks costs latency. — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Microsoft (2023). [VENDOR]** Semantic ranker on top of hybrid: customer NDCG@3 48.4 → 60.1; BEIR 48.4 → 50.0; MIRACL 58.8 → 72.0. — [Microsoft Tech Community](https://techcommunity.microsoft.com/blog/azure-ai-foundry-blog/azure-ai-search-outperforming-vector-search-with-hybrid-retrieval-and-reranking/3929167)
- **Fusion Tax (2026):** a cross-encoder recovers part of the fusion loss "but only where it is itself reliable". — [arXiv](https://arxiv.org/abs/2610.30612)
- **C-1:** rerank with bge-reranker-v2-m3 if installed, then keep `score ≥ threshold` (default 0.5, app 0.35), then top_k (default 3). The notes flag "threshold applied to raw logits may filter everything (NOT MEASURED)". Chunks are up to 1,000 words; the fixed baseline uses 512 words. — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §2 L6, §4, §8

### Inferences
- With raw logits, a threshold of 0.5 means sigmoid ≈ 0.62. It is an arbitrary, uncalibrated cut whose effect varies by query and language, so it can return zero chunks or many. With `normalize=True` it means logit 0. Either way it has no calibration evidence behind it.
- Expert alternative:
  - Rank-only top-k after rerank, sized by token budget.
  - If abstention or noise filtering is needed, a threshold calibrated per corpus, Cohere-style, with logging of how often it empties the context (silent-failure counter).
  - Rerank is conditional: "if installed". A missing FlagEmbedding silently disables it and changes the threshold's meaning. That is the same "silent fallback" class as C-1's fake embedder.
- Truncation: if the reranker runs at 512 tokens, a 1,000-word Vietnamese chunk is scored on its head only (inference; C-1's actual max_length not checked).

### Gaps
- No published study found that quantifies failure rates of fixed raw-logit thresholds on bge rerankers.
- Not verified whether FlagEmbedding's default `max_length` for `compute_score` is 512 or larger in current versions.

## Idea 8 — Answer-prompt rules (sources only, cite [Nguồn N], verbatim tables/formulas/legal clauses, Điều→Khoản→Điểm structure, explicit "not enough information" refusal)

### Takeaway
Every rule except the Vietnamese-legal structure rule has a direct counterpart in Anthropic's official hallucination-reduction guidance: allow "I don't know", restrict to provided documents, ground in word-for-word quotes, cite per claim and retract unsupported claims. The explicit refusal targets Barnett's FP1 (Missing Content). These are vendor recommendations, not controlled studies; no effect sizes were found. The legal-structure rule has no external evidence. The nearest sourced practice is preserving article numbers at tokenization time.

### Cited Findings
- **Anthropic "Reduce hallucinations" (Claude docs, undated, accessed Nov 2026).**
  - "Allow Claude to say 'I don't know' … This technique can drastically reduce false information."
  - For long documents (>20k tokens), "extract word-for-word quotes first".
  - "Verify with citations … If it can't find a quote, it must retract the claim."
  - "External knowledge restriction: explicitly instruct Claude to only use information from provided documents."
  - Best-of-N and chain-of-thought verification are listed as advanced techniques.
  - The page says these "don't eliminate them entirely".
  - — [Claude docs](https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/reduce-hallucinations)
- **Anthropic Contextual Retrieval:** separating the added context from the chunk text during response generation may help. — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- **Barnett et al. 2024 answer-side failure points:**
  - FP1 Missing Content: the system answers even though the documents do not contain the answer.
  - FP4 Not Extracted.
  - FP5 Wrong Format.
  - FP6 Incorrect Specificity.
  - FP7 Incomplete: the answer omits available information.
  - — [arXiv HTML](https://arxiv.org/html/2401.05856)
- **Vietnamese legal benchmark (arXiv 2512.14554)** preserves article numbers and legal references at tokenization (retrieval side). — [arXiv HTML](https://arxiv.org/html/2512.14554v5) (via search summary)
- **C-1 rules:**
  - Fixed refusal sentence; contradictions stated from both sides; read numbers from the raw table, not the narrative; LaTeX verbatim; legal clauses verbatim.
  - `[Nguồn N]` format only; ≥1 citation per bullet on list questions.
  - Keep Điều → Khoản → Điểm, with a separate "Tham chiếu" section.
  - The app shows only sources actually cited.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §5

### Inferences
- Mapping onto Barnett:
  - The refusal rule targets FP1.
  - "Each bullet ≥1 citation, don't drop items" targets FP7.
  - Format rules target FP5.
  - The legal-structure rule is a domain-specific FP5/FP7 guard.
- C-1 instructs citation but does not *verify* it. The Anthropic guidance adds a post-hoc check: each claim must have a supporting quote, or it is removed. That check is the cheap, machine-checkable upgrade, and it feeds the GENERATION_UNGROUNDED code in idea 9.
- The "read the raw table" rule only works if the raw table reaches the LLM. C-1's context template includes `[Dữ liệu gốc]`, which is consistent with multi-vector practice (idea 2).

### Gaps
- No controlled study found measuring the effect of "explicit refusal" or "verbatim-quote" instructions on faithfulness or citation accuracy.
- The ALCE citation benchmark and the Anthropic Citations API were not fetched, so they are not cited.
- No evidence found on answer formats for Vietnamese legal Q&A (Điều/Khoản/Điểm).

## Idea 9 — Layered evaluation (ingestion / chunking / metadata / retrieval / generation / human) and the 8-code failure taxonomy

### Takeaway
The taxonomy is consistent with, and in one way more complete than, Barnett et al. 2024's seven failure points. Barnett's points are all query- or answer-time. C-1 adds ingestion-time codes (OCR_PARSE, CHUNK_BOUNDARY, METADATA_LOSS) and an explicit hallucination code (GENERATION_UNGROUNDED). C-1 lacks codes for Barnett's FP3 (Not in context / consolidation), FP5 (Wrong format) and FP6 (Incorrect specificity). Barnett's lessons ("validation only feasible during operation", "continuous calibration") argue for running the taxonomy on production traces, not just a 120-question test set. C-1's own most valuable lesson, comparing chunkers at an equal context-token budget, is not followed by any external chunking study found here.

### Cited Findings
- **Barnett, Kurniawan, Thudumu, Brannelly, Abdelrazek, "Seven Failure Points When Engineering a RAG System" (arXiv 2401.05856, 11 Jan 2024).**
  - Venue listed as the 3rd International Conference on AI Engineering – Software Engineering for AI, Lisbon, April 2024.
  - Failure points:
    - FP1 Missing Content;
    - FP2 Missed the Top Ranked Documents;
    - FP3 Not in Context – Consolidation strategy Limitations;
    - FP4 Not Extracted;
    - FP5 Wrong Format;
    - FP6 Incorrect Specificity;
    - FP7 Incomplete.
  - Three case studies:
    - Cognitive Reviewer: research;
    - AI Tutor: education, piloted with 200 students;
    - BioASQ: 4,017 docs and 1,000 questions in §4.3, but 15,000 docs in §1/§7, an internal inconsistency.
  - Lessons quoted: "validation of a RAG system is only feasible during operation"; "the robustness of a RAG system evolves rather than designed in at the start"; "Adding meta-data improves retrieval"; "RAG systems require continuous calibration"; "Testing performance characteristics are only possible at runtime".
  - — [arXiv abstract](https://arxiv.org/abs/2401.05856); [arXiv HTML](https://arxiv.org/html/2401.05856)
- **Context-budget confound in published studies:**
  - Vectara fixed top-5 chunks. — [arXiv HTML](https://arxiv.org/html/2410.13070)
  - Shaukat et al. did not control chunk size or tokens. — [arXiv HTML](https://arxiv.org/html/2603.06976)
  - In the Unstructured paper, "Chipper Aggregation" had the highest retrieval but "the Q&A exceeded the GPT-4 token limit". The token budget decides which configurations are even viable. — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- **C-1's taxonomy and evaluation design:**
  - The 8 codes; RQ1–RQ4 (selection, intrinsic chunk quality, retrieval Hit/MRR/NDCG/Recall, end-to-end RAGAS).
  - A planned but never-run bootstrap and Bonferroni analysis.
  - Recorded evaluation pitfalls:
    - equal top-k ≠ equal tokens (1,956 vs 572 words);
    - substring-based relevance (≥50 shared chars) giving Hit@4 0.15–0.25;
    - labels edited after predictions (86% vs 50%);
    - silent fallbacks (fake embedder, sentence-split "proposition");
    - scores stitched from different runs and judges;
    - a hypothesis-biased intrinsic metric ("lost heading context" favours HDT);
    - a non-discriminating metric (table cuts = 63 for all);
    - NDCG with IDCG computed from the retrieved list.
  - — [C-1 notes](file:///home/luannt/application/notes/c1-adapchunk-rut-gia-tri.md) §6, §7, §9

### Inferences
- Mapping C-1 → Barnett:

  | C-1 code | Barnett counterpart |
  |---|---|
  | INSUFFICIENT_SOURCE | FP1 |
  | RETRIEVAL_MISS, RANKING_LOW | split FP2 into "not in candidates" vs "ranked below cutoff" (useful) |
  | SYNTHESIS_FAIL | ≈ FP4 + FP7 |
  | GENERATION_UNGROUNDED | no Barnett counterpart (hallucination) |
  | OCR_PARSE, CHUNK_BOUNDARY, METADATA_LOSS | no Barnett counterpart (ingestion stage) |
  | (none) | FP3: retrieved but dropped before generation; in C-1 exactly what the rerank threshold or top_k=3 cut would cause |
  | (none) | FP5 Wrong format, FP6 Incorrect specificity |

- Suggested expert-style union: 8 C-1 codes + `CONTEXT_DROPPED` (FP3) + `WRONG_FORMAT` (FP5) + `WRONG_SPECIFICITY` (FP6). Each code should be decided by a mechanical check where possible:
  - gold chunk id present in candidates / in final context / cited;
  - threshold-emptied counter;
  - claim–quote verification.
- The layered evaluation is sound only if each layer has gold labels (chunk ids or pages) fixed before running. C-1's own §9 lessons are stricter than the external chunking literature reviewed here, which mostly fixes top-k and ignores token volume.

### Gaps
- Other RAG failure taxonomies (e.g., RAGChecker, ARES, RAGAS metric definitions, the Vectara hallucination leaderboard) were not fetched this session.
- No source found that proposes ingestion-stage codes like OCR_PARSE as part of a published taxonomy.

## Cross-cutting key questions

### Takeaway
1. **Controlled evidence of improvement, by size:**
   - lexical + dense hybrid: Anthropic −49% vs −35% failure; Microsoft +4.6 to +8.3 NDCG over the single best; entity questions BM25 +21.5 points over DPR;
   - cross-encoder reranking: Anthropic 2.9 → 1.9% failure; Microsoft +11.7 NDCG@3;
   - chunk-specific context prefixed to the raw chunk before embedding and BM25: Anthropic −35%;
   - structure-aware chunking with whole tables: Unstructured +5 points manual Q&A over 512-token chunks, vendor-run, 141 questions.
2. **Shown not to help, or anti-patterns:**
   - semantic chunking over fixed on real documents (Vectara);
   - summary-only indexing (Anthropic: "performed poorly");
   - raw-score alpha blending across retrievers (Qdrant docs; Fusion Tax shows even good fusion hurts 13–48% of queries);
   - fixed thresholds on uncalibrated reranker scores (BAAI model card; Cohere calibration guidance);
   - per-document LLM strategy routing: no evidence found either way, and C-1's own data shows it losing to fixed chunks.
3. **What experts recommend instead:** a structure-aware default chunker plus per-corpus size tuning by eval; contextual retrieval (prefix context to raw chunks, contextual BM25); native sparse/BM25 + RRF/DBSF in the vector DB; rerank to a token-budgeted top-k; multi-vector indexing (summary for search, raw for generation); vendor-documented grounding prompts with post-hoc citation verification; failure taxonomies run on production traces.

### Cited Findings
- Anthropic contextual retrieval numbers and the summary-indexing remark. — [Anthropic](https://www.anthropic.com/news/contextual-retrieval)
- Microsoft hybrid + semantic-ranker table. **[VENDOR]** — [Microsoft Tech Community](https://techcommunity.microsoft.com/blog/azure-ai-foundry-blog/azure-ai-search-outperforming-vector-search-with-hybrid-retrieval-and-reranking/3929167)
- Entity-centric dense-retriever gap. — [ACL Anthology](https://aclanthology.org/2021.emnlp-main.496/)
- Semantic vs fixed chunking. — [arXiv HTML](https://arxiv.org/html/2410.13070)
- Element-based chunking. **[VENDOR]** — [arXiv HTML](https://arxiv.org/html/2402.05131v2)
- Fusion scale problems and native fusion options. — [Qdrant docs](https://qdrant.tech/documentation/concepts/hybrid-queries/)
- Fusion tax. — [arXiv](https://arxiv.org/abs/2610.30612)
- Reranker score semantics. — [Hugging Face](https://huggingface.co/BAAI/bge-reranker-v2-m3); [Cohere docs](https://docs.cohere.com/docs/reranking-best-practices)
- Multi-vector pattern. — [LangChain blog](https://www.langchain.com/blog/semi-structured-multi-modal-rag)
- Grounding prompts. — [Claude docs](https://platform.claude.com/docs/en/test-and-evaluate/strengthen-guardrails/reduce-hallucinations)
- Failure points. — [arXiv HTML](https://arxiv.org/html/2401.05856)

### Inferences
- The C-1 notes' own proposal (§9.9) is the configuration best supported by this evidence: fixed or structure-aware windows + atomic tables with context + structural-path prefix + hybrid BM25. It should be upgraded with:
  1. raw text, not narrative, in the embedding;
  2. native sparse/BM25 with RRF or DBSF instead of raw-score blending;
  3. rerank → token-budgeted top-k, with no uncalibrated threshold;
  4. Vietnamese word segmentation, plus tokenization that preserves legal and model identifiers;
  5. evaluation at equal context tokens with gold chunk ids.
- Most quantitative support comes from vendor-run or single-team studies on English data. Nothing found measures these ideas end-to-end on Vietnamese documents except the hybrid-retrieval results on Vietnamese legal benchmarks.

### Gaps
- No Vietnamese-language study found on chunking strategy, contextual prefixes or summary embedding. Vietnamese evidence found covers only hybrid retrieval and tokenization.
- Several commonly cited sources were not fetched in this session's budget and are deliberately not used: Chroma's chunking evaluation (2024), NVIDIA's chunking benchmark (2025), Late Chunking (Jina, 2409.04701), SPLADE, Elastic/Vespa hybrid docs, ALCE, the Anthropic Citations API, RAPTOR and HyDE.
