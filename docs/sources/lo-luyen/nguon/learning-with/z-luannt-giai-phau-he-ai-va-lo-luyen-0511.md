# Giải phẫu một hệ AI: cái gì nằm trong LLM, cái gì ở ngoài — mổ EAIS làm mẫu — lò luyện bắt đầu từ đâu (05/11/2026)

> Viết cho người **đã dùng AI bằng prompt** nhưng chưa thấy bên trong: agent, LLM, MCP, Jev, RAG, router, tool calling.
> Mẫu vật để mổ: EAIS `main` = `f24c0e9`, tệp:dòng lấy từ bản đồ module `notes/eais/z-luannt-eais-ban-do-module-0511.md` §3 (agent chỉ đọc lập, có tệp:dòng) và `git show f24c0e9:…` lượt này.
> 💡 = mình hệ thống hoá. **Chưa qua soát độc lập.**

## 0. Trả lời ngắn
1. **Bắt đầu từ đâu? KHÔNG phải MCP.** Đi theo thứ tự:
   - **một lời gọi LLM thô** (thấy model chỉ là hàm: chữ vào → chữ ra);
   - **tự viết vòng tool calling bằng tay** (thấy model chỉ *đề xuất*, code mới *chạy*);
   - **rồi mới MCP** — sẽ thấy MCP chỉ là chuẩn hoá cái vòng mình vừa tự viết;
   - sau đó Jev → RAG → bằng chứng / kiểm chứng → định tuyến / compute → agent.
2. **Lò ở đâu?** Một thư mục riêng `opensource/lo-luyen-ai` (**ĐỀ XUẤT — chưa tạo**). **EAIS là mẫu vật để mổ và là "đáp án senior"**: tự làm bài trước rồi mới mở EAIS ra so. **Chỉ đọc**, không làm lò bên trong EAIS (lý do ở §7).
3. **EAIS có rất nhiều mindset hay** (§5). Nó chính là bản "người đã làm" của hầu hết những gì video Quân IT và báo cáo research nói.
4. **OmniHub:** chỉ rút **cách học** (§6), không xây.
5. **Roadmap đục lại EAIS** (lò luyện đơn, 12 dòng P0–P11 = 11 pha cần xây + P10 chỉ đọc, theo phụ thuộc package, có số dòng, điều kiện "hiểu 100 %" = 4 điều): **§10**.

---

## 1. LLM nhìn từ code: chỉ là một hàm
```text
messages (chữ) ──► [ LLM ] ──► chữ tiếp theo, từng token, theo xác suất ──► dừng (stop_reason)
```
- **Không nhớ gì:** mỗi lần gọi phải gửi lại cả hội thoại. "Bộ nhớ" là **code của mình** gửi lại lịch sử.
- **Không biết gì về DB, giờ, quyền, công cụ** của mình, trừ những gì mình nhét vào `messages`.
- **Không chạy gì cả.** Kể cả khi "gọi tool", nó chỉ **viết ra** một đoạn JSON *đề nghị* gọi tool.
- **Không tất định:** cùng câu, gọi lại có thể khác (video Quân IT; tệp 3 §3 K4: thiếu batch invariance).
- ⇒ **Mọi thứ còn lại của một "hệ AI" là code bên ngoài model.** Học hệ AI ≈ học **phần code bên ngoài** ấy.

## 2. Bảng chìa khoá: cái gì nằm ở đâu
| Thành phần | Nằm ở | LLM làm gì | Code của mình làm gì | Trong EAIS | Trong Claude Code (anh đang dùng) |
|---|---|---|---|---|---|
| **Prompt / ngữ cảnh** | **ngoài** | đọc | gom: system + tài liệu + lịch sử + danh sách tool | S7 `ContextPackage` (ask.go:510-522) | `CLAUDE.md`, memory, skill được **nạp như chữ** vào ngữ cảnh |
| **Bộ nhớ hội thoại** | **ngoài** | — | lưu và gửi lại | lịch sử chỉ ghi cho route RAG (ask.go:352-354) | transcript + tệp memory; `/compact` = tóm lại để gửi ít hơn |
| **Structured output** | **trong** bộ giải mã (phía nhà cung cấp) | sinh JSON đúng schema | kiểm **nội dung** (schema đúng ≠ đúng sự thật) | S9 kiểm số / ràng buộc (numeric.go:24, binding.go:45) | — |
| **Tool calling** | **đề xuất trong, chạy ngoài** | viết `{tool, args}` | kiểm schema / quyền / chống trùng → **chạy** → trả kết quả dạng chữ | C0–C7 chạy tool **không cần model** (pipeline.go:402-965); gateway model của EAIS **không** cho model gọi tool | mỗi lần mình "chạy Bash", thực chất mình *đề xuất*, harness *chạy*. **Hôm nay bộ phân loại 2 lần từ chối** lệnh chạy mã zip = chính sách nằm **ngoài model** |
| **MCP** | **ngoài** (giao thức host ↔ server) | không biết MCP tồn tại | host hỏi `tools/list`, gọi `tools/call`, rồi đưa kết quả vào ngữ cảnh | **chưa có** (§19: cổng MCP đóng tới khi có bên dùng thật) | các tool Chrome, Google Drive trong phiên này đến từ **MCP server** |
| **Router / định tuyến** | **ngoài** (luật) hoặc **model nhỏ** | (tuỳ) phân loại | quyết đường đi / chọn model | **S4** ý định theo luật (intent.go:410), **S5** route + quyền + khe (router.go:139-265) — **0 lời gọi model** | — |
| **RAG — truy hồi** | **ngoài** | — | tìm đoạn, **lọc quyền / phiên bản trước**, xếp hạng | S6 `MemoryIndex.Retrieve` (rag.go:755-923) | đọc tệp / tìm kiếm là tool, không phải model |
| **Embedding / rerank** | **model nhỏ** (không phải LLM) | — | gọi để ra vector / điểm, rồi tự gộp (RRF) | `embed.go:95-193`; rag.go:818-862 chỉ rẽ sang `ix.hybrid`, RRF thật ở `semantic.go:99` | — |
| **RAG — viết câu** | **trong** LLM | viết từ đoạn được đưa | mặc định **trích nguyên văn, 0 model**; kiểm sau khi viết | S8 `Model.Generate` → `Extractive` (models.go:53-86) hoặc LLM (chat.go / messages.go) khi pack bật | — |
| **Agent / agentic loop** | **vòng lặp ở ngoài** | mỗi vòng đề xuất bước kế | chạy bước, đếm trần bước / chi phí, quyết **dừng** | **chưa có** (RAG-8 / Phase 7; route AGENT không được cài, intent.go:266-268) | **Claude Code chính là một agent harness**: vòng "model đề xuất → harness kiểm quyền → chạy → đưa kết quả lại" mà anh đang thấy |
| **Jev** | **một loại model khác** (quyết định có kiểu) | trả **xác suất** cho tập nhãn đóng / có-không, **không sinh chữ** | giữ **ngưỡng**, chia 3 vùng, lỗi thì về luật | `decide.go:38-101` (`Choice`, `Propositions`); thí nghiệm S4: Jev 24/30 nhỉnh hơn luật dò chỉ mục 23/30 nhưng chỉ bớt 1/7 lỗi, không qua cổng −30 % lỗi ⇒ NO_JEV_NOW (sửa theo soát O2 05/11) | — |
| **Kiểm chứng** | **ngoài** | (LLM-judge chỉ là tín hiệu) | validator, test, đọc lại sau khi ghi, người chấm | S9 + **C7 đọc lại bằng giao dịch mới** (pipeline.go:910-965) | soát độc lập bằng phiên khác; hook / cổng |
| **Bằng chứng / vết** | **ngoài** | — | ghi từng bước, ràng ID | S10 `SaveDecision`, `X-Trace-Id`, `eais trace` (server.go:248-342) | transcript, tệp kết quả |
| **Chi phí / compute** | **ngoài** | — | đếm token, chọn model rẻ, cache | `meteredModel` (app.go:554-560), `SaveUsage` (server.go:307-342) — **có đếm token, chưa có tiền** | — |
| **Quyền / chính sách** | **ngoài, luôn luôn** | **không bao giờ** tự cấp quyền | quyền đóng mặc định, tenant từ danh tính | S1 tenant từ Principal; S5 capability; RLS FORCE | permission mode, bộ phân loại auto-mode |

**Một câu:** 💡 *LLM viết chữ (kể cả chữ "đề nghị gọi tool"); mọi thứ chạy, nhớ, tìm, kiểm, cho phép, đo, dừng — là code của mình.*

## 3. Một lượt "agent" đi qua đâu (khuôn chung)
```text
người dùng
  → HOST (code của mình): gom ngữ cảnh (system + tài liệu + lịch sử + danh sách tool được phép)
  → LLM: trả CHỮ, hoặc ĐỀ NGHỊ tool {name, args}
  → HOST: kiểm schema → tenant → quyền → luật nghiệp vụ → chống trùng            (EAIS §14; C0–C5)
  → CHẠY: hàm nội bộ, hoặc gửi qua MCP `tools/call` tới server
  → HOST: đọc lại / kiểm kết cục (không tin lời khai)                              (C7)
  → đưa kết quả vào ngữ cảnh dạng DỮ LIỆU (không phải lệnh) → LLM vòng tiếp
  → HOST: dừng khi đủ bằng chứng / hết trần bước / hết ngân sách
  → kiểm đầu ra (S9) → trả lời + vết (S10)
```
💡 Đổi chỗ ai làm gì là đổi kiểu hệ thống:
- **pipeline cố định** — code quyết bước kế: EAIS hôm nay;
- **agentic** — model đề xuất bước kế, code vẫn kiểm và chạy: RAG-8;
- **"autonomous" không kiểm** — model đề xuất và không ai kiểm. Đây là thứ EAIS cấm.

## 4. Mổ 4 luồng EAIS — đánh dấu chỗ có model
| Luồng | Đường đi (tệp:dòng ở bản đồ module §3) | Lời gọi model | Chủ đề luyện được |
|---|---|---|---|
| **(a) Hỏi số liệu Fuel** — "Máy 03 hôm qua kho xuất bao nhiêu dầu?" | HTTP → S0 kiểm đầu vào → S1 tenant **từ danh tính** → S2 chuẩn hoá → S3 thực thể → **S4 ý định theo luật** → **S5 router**: capability + phạm vi + thiếu khe thì hỏi lại → S6 `Catalog.Query` qua RLS, xếp **thẩm quyền nguồn** → S7 bằng chứng → **S8 điền mẫu câu** → **S9 kiểm số khớp bằng chứng** → S10 vết bền, lưu vết hỏng thì không trả lời | **0** | lõi tất định, router, bằng chứng, kiểm chứng — **mindset dầu 4k của Quân IT ở dạng mã** |
| **(b) Hỏi tri thức (RAG)** | như (a) tới S5 (`documents.read`) → giữ vai có quyền → câu nhiều ý tách ≤ 3 → **S6 lọc quyền / phiên bản TRƯỚC khi chấm** → "biết im" → lai (nếu bật) → top-3 → S7 bỏ đoạn thiếu điều được hỏi → **S8 mặc định trích nguyên văn** → S9 kiểm → S10 | **0 mặc định; tối đa 4 vai khi pack bật:** viết lại câu (rewrite.go, S4, LLM nhỏ) · nhúng + xếp lại (embed.go, model nhỏ) · viết câu trả lời (chat.go / messages.go, LLM); Jev ở S4 chỉ là thí nghiệm | retrieval engineering, routing theo vai, compute (đếm token), evidence (trích dẫn) |
| **(c) Lệnh C0–C7** — mở phiếu chênh lệch | C0 kiểm → C1 tenant → C3 tham số → **C4 quyền** → **C4b sổ lệnh** (cùng khoá thì phát lại; khác thì `IDEMPOTENCY_KEY_REUSED`) → C5 luật (vượt ngưỡng, không trùng phiếu) → **C6 MỘT giao dịch**: phiếu + sổ + audit → **C7 đọc lại; lệch thì `VERIFY_MISMATCH`** | **0** | **deterministic tool execution thuần.** Một agent gọi tool đúng cách thì phải đi đúng đường này *sau* khi model đề xuất |
| **(d) Nạp dữ liệu** | băm thư mục → đọc 5 định dạng → mỗi dòng thành quan sát hoặc **cách ly có lý do** → chống trùng / gửi lại → lưu cách ly TRƯỚC → thay toàn bộ dữ liệu trong MỘT giao dịch có khoá → (nhúng vector nếu bật lai) | **0** (trừ nhúng) | "rác vào thì rác ra" (Quân IT); không mất dữ liệu âm thầm |

💡 **Bài học lớn nhất khi mổ:** đường chạy chính của EAIS **gần như không gọi LLM**. LLM chỉ ở rìa (viết câu, viết lại câu). **Đường lùi KHÔNG đồng đều:** vai viết câu (ANSWER) lỗi thì lùi về trích nguyên văn (`answerFallback`); nhưng **embed / rerank lỗi thì Retrieve trả lỗi, không hạ về từ khoá** (`intelligence/rag/semantic.go:40-41` chú thích, `:137-139` Embed, `:193-195` Rerank) ⇒ route RAG lỗi cả lượt; route HYBRID vẫn giao phần số liệu đã kiểm, chỉ bỏ phần tri thức (`core/pipeline/ask.go:728-743`) — soát O2 lần 2. Đây đúng là P2 "deterministic shell around probabilistic core".

## 5. Mindset đáng rút từ EAIS (đọc ở `CLAUDE.md` và roadmap tại `f24c0e9`)
| # | Mindset | Ở đâu | Một câu |
|---|---|---|---|
| E1 | **P1 Model ≠ System** · **P2 vỏ tất định quanh lõi xác suất** | `CLAUDE.md` §10 | auth, quyền, SQL, giao dịch, idempotency → phần mềm; hiểu ngôn ngữ mơ hồ, tóm tắt, sinh câu → model |
| E2 | **P3 Đầu ra model là đề xuất** · **P4 Sự thật từ nguồn có thẩm quyền** | §10 | model không tự thành sự thật, không tự cấp quyền |
| E3 | **P7 Phức tạp phải có bằng chứng** — 6 câu: failure nào đòi? tái lập được? abstraction hiện tại giải được không? có cách nhỏ hơn? số nào chứng minh? cổng hồi quy nào giữ? | §10 | trùng câu 5 của CLAUDE.md của anh và Q1 |
| E4 | **P8 Mọi kết quả quan trọng phải truy vết được:** request → tenant → … → model / tool → validation → response | §10 | đúng chủ đề *evidence-based workflow* |
| E5 | **P9 Benchmark ≠ chất lượng nghiệp vụ** · **P10 Debug theo tầng trước khi đổi model** (16 miền lỗi: DATA … ROUTER … RETRIEVAL … MODEL … TOOL) | §10 | "output sai → đổi model" là phản xạ cấm |
| E6 | **§14 Biên tool:** Proposal → Schema → Tenant → Permission → Policy → Rules → Idempotency → Execute → Verify → Audit | §14 | *deterministic tool execution* trong 1 dòng |
| E7 | **§18 Go giữ control plane; Python chỉ cho tính toán chuyên dụng** (OCR, embedding local, train) sau ranh giới | §18 | chỗ đặt "LLM chuyên sâu / train" |
| E8 | **§19 Cổng năng lực mặc định ĐÓNG** (Agent, MCP, Reranker, Cache, Fine-tune…); **cổng chưa từng từ chối phải có test âm** | §19 | 💡 diễn giải: cổng phải đỏ được (luật "Cổng" ở ~/.claude/CLAUDE.md — không phải lời nguyên văn của Lauren Tan) |
| E9 | **§23 Đo theo thành phần:** intent / router accuracy, Recall@K, citation, tool success, latency, **cost**; không dùng LLM-judge làm bằng chứng duy nhất | §23 | *agent verification* |
| E10 | **§30 Model mạnh hơn không được dùng để che** lỗi dữ liệu / route / truy hồi / ngữ cảnh / tool | §30 | — |
| E11 | **Phân vai 19 việc của một hệ RAG:** 9 phần mềm · 3 model nhỏ · LLM bắt buộc **chỉ 1** (viết câu) | `ROADMAP-RAG.md` §5 | "RAG tốt là bài toán kỹ thuật phần mềm nhiều hơn bài toán model" |
| E12 | **15 lỗi đã thấy ở các hệ RAG khác** + **bài "dự án ma"** (hệ RAG chạy nhiều tháng mà thước đo hỏng) | `ROADMAP-RAG.md` §7, §8 | đọc trước khi tự làm RAG |
| E13 | **Bộ giữ lại độc lập:** soạn mù, băm trước, chạy MỘT lần (ADR-0006) · **S4 sửa bằng luật bất biến trước khi gọi model** (ADR-0010) | `docs/adr/` | — |
| E14 | **RAG-0…RAG-8:** nấc nào mở bằng lỗi đo được nào | `ROADMAP-RAG.md` §9 | lộ trình học RAG có sẵn |

## 6. Rút giá trị OmniHub — chỉ lấy CÁCH HỌC, không xây
- **5–6 nhịp mỗi bài:** đoán (ghi giờ) → tự làm → bị chấm theo cơ chế → phá thử → câu mang đi → ghi sổ.
- **Sổ học là trạng thái**, không phải chat; một con số tiến độ = số bài có bằng chứng ĐẠT / tổng.
- **Hai chế độ:** Học (người làm trước, AI chấm) / Thực thi (chỉ khi đã "thoát Học").
- **"Đã hiểu" một cơ chế** = giảng lại không sai cơ chế + đúng 2 câu chuyển giao chưa lộ + tự bắt được lỗi người khác cài.
- **Brief 6 dòng** (1→2→3 · mục tiêu · xong khi · bằng chứng · đã biết · ràng buộc).
- **Phán quyết từ mã thoát; SKIP là đỏ; thiếu môi trường là INCONCLUSIVE.**
- **Cổng chống vòng tài liệu G1–G4.**

## 7. Lò luyện: ở đâu và vì sao không đặt trong EAIS
- **Ở đâu (ĐỀ XUẤT, chưa tạo):** `~/application/opensource/lo-luyen-ai/` — thư mục riêng.
- **Vì sao không nằm trong EAIS:**
  - EAIS có hợp đồng `CLAUDE.md` + cổng CI (cổng danh tính, cổng tên hãng, cấm SKIP) — bài thử dở dang sẽ làm cổng đỏ hoặc phải lách;
  - đang có 24 commit chưa push và một case khách thật;
  - trộn bài luyện vào kiến trúc tham chiếu chính là phương án C đã cân nhắc (rủi ro nở phạm vi).
- **Quan hệ:** EAIS là **mẫu vật + đáp án senior**, chỉ đọc. Mỗi bài trong lò ghi "đáp án senior: tệp:dòng EAIS" để mở **sau khi** tự làm.

## 8. Thứ tự bài (mỗi bài: đoán → làm → đo → phá → câu mang đi)
| Bài | Làm gì | Hiểu ra được gì | Đáp án senior (mở SAU) |
|---|---|---|---|
| **t0-1 LLM thô** | gọi API bằng `curl` / Go: xem `messages`, token vào / ra, `stop_reason`; cùng câu gọi 10 lần | LLM là hàm, không nhớ, không tất định; **pass^k** | `chat.go:82`, `messages.go:135` |
| **t0-2 Structured output** | JSON schema; cố tình cho câu mơ hồ | đúng khuôn ≠ đúng nghĩa | S9 `numeric.go:24`, `binding.go:45` |
| **t1-1 Lõi tất định** | parser dầu `4k` / `4.000` / `bốn nghìn` / `-50 lít` + máy trạng thái `Raw → Candidate → NEEDS_REVIEW` (vá 2 lỗ của lab zip) | phần nào **không cần AI** (Quân IT) | `data/normalization/engine.go:62` |
| **t1-2 Tự viết vòng tool calling, không framework** | model đề xuất `get_fuel(period)`; host kiểm schema / quyền / idempotency → chạy → trả kết quả | **model chỉ đề xuất, code chạy** | C0–C7 `pipeline.go:402-965` |
| **t2-1 MCP** | bọc chính tool của t1-2 thành MCP server (SDK Python v2: `from mcp.server import MCPServer`); host gọi qua `tools/list`, `tools/call` | MCP chỉ chuẩn hoá *quảng bá + gọi tool*, không thêm trí tuệ | EAIS **không có** MCP — tự trả lời vì sao cổng §19 đóng |
| **t2-2 Jev** | cùng 40 câu phân loại ý định giả: **luật (nhánh nền)** vs **LLM structured output** vs **Jev Choice / Noul**; mỗi câu gọi 5 lần; đặt ngưỡng 3 vùng | quyết định có xác suất ≠ tất định; ngưỡng do mình giữ | `decide.go:48-101`, `evals/rag/s4_test.go`, kết quả NO_JEV_NOW |
| **t3-1 RAG thuần** | BM25 → trích nguyên văn → LLM viết từ đoạn | truy hồi là phần mềm; LLM chỉ viết | `rag.go:755-923`, `models.go:53-86` |
| **t3-2 Lọc quyền / phiên bản TRƯỚC khi chấm** | thêm ca âm: tài liệu ngoài quyền, bản hết hiệu lực | rò dữ liệu xảy ra ở đâu | `rag.go:699-720`, `policy.go:68-80` |
| **t3-3 Lai + rerank** | thêm vector, RRF, cross-encoder; đo Recall@K từng bước | mỗi thứ thêm vào phải thắng trên cùng bộ | `semantic.go`, `embed.go:95-193` |
| **t4-1 Bằng chứng** | tách câu trả lời thành claim → gắn trích dẫn → bắt số bịa | trích dẫn có ≠ trích dẫn đỡ được câu | S9 `binding.go`, S10 vết |
| **t4-2 Kiểm chứng người chấm** | code grader vs LLM-judge chấm bài có **lỗi cài sẵn**, chấm mù | tự ưu ái, soát mù (tệp 3 §14) | — |
| **t5-1 Compute** | đếm token và tiền trên mỗi câu ĐẠT; cache có khoá quyền + phiên bản | đơn vị là chi phí / câu ĐẠT | `meteredModel` app.go:554-560, `SaveUsage` |
| **t5-2 Định tuyến model** | luật → model nhỏ → model lớn (cascade) trên cùng bộ câu | router là hệ thống; chọn theo độ khó | `answerFallback` app.go:595-624 (chọn theo vai), S4 / S5 |
| **t6-1 Agentic RAG** | vòng `search` / `find` / `open` có trần bước; so với t3 trên câu nhiều bước | agentic chỉ thắng ở câu khó; tốn hơn | EAIS chưa có (RAG-8) — đọc §9 cổng vào |
| **t6-2 Agent có tool ghi** | agent đề xuất mở phiếu → đi qua đúng C0–C7 + đọc lại | agent an toàn = vòng đề xuất + biên tool tất định | `pipeline.go` C4b, C6, C7 |
| **t7 Model riêng** | model nhỏ chạy local / LoRA, **chỉ khi** t0–t6 để lại một lỗi đo được do năng lực model | train là đường cuối | §18, §19 |

**Luật của lò:**
- bài nào cũng có **nhánh nền không AI** (Quân IT);
- giao việc cho AI bằng brief 1→2→3 + bắt nhắc lại (TD);
- **phép phá phải đỏ**, `make kiem` ra PASS / FAIL / INCONCLUSIVE (Lauren Tan);
- chấm mù;
- **không có tệp plan dài hơn 1 trang**, tuần nào cũng có ít nhất một dòng "ĐÃ CHẠY";
- bên thứ ba (LLM API, Jev, embedding): **báo trước**, chỉ dùng **dữ liệu giả**, khoá nằm trong `.env`.

## 9. Chưa kiểm
- Tệp:dòng EAIS lấy từ bản đồ module (05/11) và `git show` lượt này; **chưa mở lại từng dòng**.
- Cột "Claude Code" là mô tả theo những gì thấy được trong phiên (tool được đề xuất rồi harness chạy, permission / auto-mode, MCP server, `CLAUDE.md` và skill nạp vào ngữ cảnh), không phải đọc mã nguồn Claude Code.
- SDK MCP cho Go: **chưa kiểm** tình trạng hiện tại. Bài t2-1 ghi theo SDK Python v2 đã kiểm (tệp 3 K6).
- Thứ tự bài và thời lượng: **chưa đo**.

---

## 10. Roadmap ĐỤC LẠI EAIS — lò luyện đơn của chính mình (thêm theo yêu cầu 05/11 tối)

> Đích: **hiểu 100 % EAIS bằng cách tự xây lại từng phần**, rồi mới mở mã thật ra so.
> Đo hiện tại [ĐO `git grep -c '' f24c0e9`]: **35.944 dòng Go** (không tính test) + **60.618 dòng test**. Đã đọc từng dòng: **6.280 / 35.944 = 17,5 %** (tệp 1 §9.3).
> Thứ tự theo **phụ thuộc giữa các package**, không theo độ hấp dẫn. Bảng §8 là thứ tự theo chủ đề; các bài ở đó cắm vào đúng pha dưới đây.

**Lò đặt ở (ĐỀ XUẤT, chưa tạo):** `~/application/opensource/lo-luyen-ai/eais-tu-lam/` — một Go module riêng, **chép hình dạng thư mục của EAIS ở cỡ nhỏ**. Chỉ dùng **dữ liệu giả**. EAIS chỉ đọc.

**"Hiểu 100 %" một pha = đủ 4 điều** (gộp luật "đã hiểu" của OmniHub và luật cổng của Lauren Tan):
1. **Tự làm** bản nhỏ chạy được, có test, có ít nhất một phép phá làm test đỏ — **trước** khi mở mã EAIS.
2. **Đọc hết** package thật của pha. Ghi khoảng dòng đã đọc vào sổ (cộng vào con số 17,5 %).
3. **Chạy test thật** của package đó + **tự cài một đột biến** vào bản sao ⇒ test của EAIS phải đỏ.
4. **Giảng lại không nhìn:** luồng đi qua những hàm nào, bất biến nào, vì sao thiết kế như vậy. Chỗ lệch giữa bản mình và EAIS ghi "sai ở cơ chế nào".

| Pha | Package EAIS (dòng Go, không test) | Tự xây bản nhỏ gì | Chủ đề luyện | Mindset luyện |
|---|---|---|---|---|
| **P0 Nền** | `core/contracts` 784 · `core/decimal` 101 · `core/policy` 102 · `core/tenant` 553 | kiểu Request / Plan / Evidence / Outcome (DONE / FAILED / UNKNOWN); Principal → tenant; quyền đóng mặc định; pack nạp từ YAML | evidence (kiểu dữ liệu của bằng chứng) | P1–P4; TD (đặt tên cùng nghĩa giữa các phần) |
| **P1 Dữ liệu vào** | `data/ingestion` 886 · `data/normalization` 3.021 · `data/entityresolution` 287 · `data/sourceoftruth` 550 | nạp 2 định dạng → quan sát hoặc **cách ly có lý do**; chuẩn hoá `4k` / `4.000` / `bốn nghìn`; thực thể mơ hồ ⇒ ứng viên; hai nguồn lệch ⇒ chọn theo thẩm quyền, ngang hạng ⇒ người duyệt | lõi tất định | **Quân IT:** rác vào thì rác ra, phần nào không cần AI |
| **P2 Quyết định** | `intelligence/intent` 2.095 · `intelligence/router` 312 | S4 ý định theo **luật**; S5 route + capability + phạm vi + thiếu khe ⇒ hỏi lại | **routing** (dạng tất định) | P10 debug theo tầng; ADR-0010 |
| **P3 Sự thật + vết** | `platform/pgstore` 1.495 · `db/` migration · `observability/traces` 1.383 | PG 17 **dùng một lần**, RLS FORCE theo GUC tenant, truy vấn trong giao dịch; vết bền từng bước | **evidence**, kiểm soát | P8 truy vết; 💡 diễn giải: chạy thật, không mock DB (không phải lời nguyên văn của Lauren Tan) |
| **P4 Lõi hỏi đầu–cuối** | `core/pipeline` 3.894 · `reliability/validation` 753 | ghép S0 → S10 cho luồng (a) Fuel, **0 lời gọi model**; S9 bắt số không khớp bằng chứng | **verification** (S9), evidence | **P2** vỏ tất định |
| **P5 Lệnh có kiểm soát** | `execution/commands` 2.044 | một tool C0 → C7: quyền, **sổ lệnh chống trùng**, MỘT giao dịch, **đọc lại**, UNKNOWN | **deterministic tool execution** | §14 biên tool; Lauren: cổng đỏ được |
| **P6 Tri thức (RAG không model)** | `intelligence/rag` 2.181 | chỉ mục từ khoá; **lọc quyền / phiên bản TRƯỚC khi chấm**; "biết im"; top-k; trích nguyên văn | **retrieval engineering** | ROADMAP-RAG §5 (9/19 việc là phần mềm), §7 15 lỗi |
| **P7 Model ở rìa** | `intelligence/models` 1.342 | **tự viết client thô** (bài t0-1); structured output (t0-2); viết lại câu; nhúng + RRF + rerank (t3-3); **Jev** `Choice` / `Propositions` với ngưỡng 3 vùng (t2-2); đường lùi khi model lỗi | **routing model theo vai**, **compute** (đếm token) | P3 đầu ra là đề xuất; §30 không lấy model che bug |
| **P8 Ứng dụng** | `cmd/eais` 2.126 | HTTP `/v1/ask`, `/v1/commands/*`, `trace`; nối vai model theo pack + env; `meteredModel` | compute, vận hành | fail-fast vs tắt mềm (bài học câu 19) |
| **P9 Chứng minh** | `evals` 1.392 (+ `baseline` 124, `mcnemar` 114) · `scripts/cong` 265 · `tenants/construction/win` | bộ giữ lại soạn mù + băm + chạy một lần; baseline; McNemar so hai nhánh; cổng CI cấm SKIP; danh mục đột biến | **agent verification** | ADR-0006; case study tự ưu ái (tệp 3 §14) |
| **P10 Đọc thêm, không xây lại** | `cmd/chatbridge` 2.037 (kênh + model dự phòng — **bài học G1**) · `execution/reports` 2.703 (0a, chưa nối) · `tenants/construction` 5.233 (case study) | không xây; đọc để hiểu một case kéo lõi ra sao, và vì sao cầu chat thành "bộ não thứ hai" | — | Q1 khuôn bài toán |
| **P11 Vượt EAIS** (EAIS chưa có) | — | **MCP** bọc tool của P5 (t2-1) · **LLM đề xuất tool rồi đi qua đúng C0–C7** (t6-2) · **agentic RAG** có trần bước (t6-1, cổng RAG-8) · chi phí / câu ĐẠT + cache có khoá quyền + phiên bản (t5-1) · cascade model (t5-2) · pass^k, soát mù · model nhỏ / LoRA chỉ khi có lỗi đo được (t7) | **agentic RAG, MCP, compute, LLM chuyên sâu** | §19 cổng năng lực: mỗi thứ mở bằng một lỗi đo được trong chính lò |

**Một con số tiến độ:** dòng EAIS đã đọc / 35.944 (hiện 17,5 %) + số pha đủ 4 điều / 11.
**Gắn 8 chủ đề:**
- routing: P2, P7, P11;
- retrieval: P6, P7;
- tool exec: P5, P11;
- evidence: P0, P3, P4;
- verification: P4, P9;
- compute: P7, P8, P11;
- agentic RAG, MCP, train: P11.

**Điều kiện hạ tầng, cần hỏi trước:**
- P3 trở đi cần **PostgreSQL 17 dùng một lần** (`docker run --rm`, cổng khác, volume tạm). Luật 30/10: **không tạo DB test trong PG thật**, không chạy compose của repo.
- P7 cần **khoá LLM / Jev / embedding**: báo trước bên thứ ba, chỉ dùng dữ liệu giả.

**Chặn kiểu hỏng:**
- pha trước chưa đủ 4 điều thì không sang pha sau;
- mỗi pha tối đa 1 trang ghi chú (sổ, không phải tài liệu);
- tuần nào cũng phải có dòng "ĐÃ CHẠY";
- **hai vòng là hết.**

---

## 11. Bức tranh tổng: các thư mục của anh = các tầng của MỘT hệ AI (thêm 05/11 tối)

**Kiểm kê [ĐO `find` / `wc` lượt này]:**
- `notes/` có 14 thư mục. Lớn nhất là `notes/eais/`: 3.054 tệp md / ~207 nghìn dòng, trong đó **2.922 tệp là case khách** (dữ liệu case, có `holdout/` cấm mở).
- Các thư mục khác: `asie/` 149 tệp, `sigforge/` 17, `rag/` 5 (6.691 dòng), `chat-crm/` 9, `dew/` 3, `learning-with/` 4…
- `opensource/jev-research` = **9 repo clone ngày 24/10**: 279 md, 1.193 tệp mã.

**Ghép lại thành một hệ (💡):**
```text
TẦNG                          THƯ MỤC CỦA ANH (= mẫu vật để mổ)                                     ĐÃ ĐỌC SÂU?
Kênh / người dùng             chat-crm (Zalo) · omnihub (chỉ rút cách học)                          chat-crm: một phần · omnihub: phần AI 100 %
Agent harness (vòng lặp)      dew (fork Crush: session, job, quyền, bằng chứng) · Claude Code        dew: CHƯA (chỉ README + memory)
Lõi kiểm soát tất định        EAIS: S0–S10, C0–C7, vết                                               17,5 % mã
Tri thức (RAG)                EAIS intelligence/rag · notes/rag (ragbot v1 "dự án ma", v2 audit)     EAIS: một phần · notes/rag: CHƯA đọc lại
Model chuyên biệt / routing   jev-research: Jev, OpenJev, open-alternative-jev (so1), Kev (TỰ TRAIN, 0.8B–27B), Laya,
                              decision-models-experiments, jev-ultrafast (agent: model quyết định chọn hành động,
                              LLM nhỏ chỉ viết chữ) · EAIS decide.go                                 CHƯA (chỉ README)
Gateway model / compute       subllm (proxy tương thích OpenAI, chọn provider) · EAIS models + đếm token   subllm: CHƯA (chỉ README + memory)
Bằng chứng / kiểm chứng       EAIS evals + cổng · asie / sigforge (finding có bằng chứng, không nâng heuristic) · tệp 3 §14   một phần
Mindset                       learning-with (QIT, LT, TD) · quanit-docs · CLAUDE.md của anh · CLAUDE.md của EAIS   100 % (learning-with)
```
💡 **Bức tranh "khủng" không cần dựng thêm gì.** Anh đã có mảnh của **mọi tầng**, nhưng các mảnh được làm **rời nhau, cho từng việc**. Lò luyện **nối chúng lại bằng hiểu biết**: mỗi pha của §10 có **một mẫu vật chính** để mổ sau khi tự làm.

| Pha lò (§10) / bài (§8) | Mẫu vật chính (đáp án senior) | Mẫu vật phụ |
|---|---|---|
| t0-1 LLM thô | — (tự gọi API) | `subllm` (gateway đổi giao thức thế nào) |
| P0–P5 lõi tất định, router, vết, lệnh | **EAIS** | — |
| t1-2 vòng tool calling + P11 agent | **dew** (vòng agent, quyền, phiên) | Claude Code (quan sát từ ngoài) |
| t2-1 MCP | — (tự viết theo SDK v2) | các MCP server trong phiên Claude Code |
| t2-2 decision model | **EAIS `decide.go` + kết quả NO_JEV_NOW** | `jev-research`: OpenJev / so1 (chạy local), jev-ultrafast (dùng trong agent) |
| P6 RAG | **EAIS `intelligence/rag`** | `notes/rag` (lỗi thật của ragbot v1 / v2) |
| P7 model ở rìa, compute | **EAIS `intelligence/models` + `meteredModel`** | `subllm` |
| P9 kiểm chứng | **EAIS `evals` + cổng CI** | tệp 3 §14; asie / sigforge |
| t7 model riêng / train | — | `jev-research/kev` (decision model nhỏ tự train), `laya` |

### 11.1 Hiểu từ đâu — đọc CÓ ĐÍCH, không đọc hết 207 nghìn dòng
1. **Tệp này §1–§4** — cái gì trong / ngoài LLM, 4 luồng EAIS. Khoảng 150 dòng.
2. **`CLAUDE.md` của EAIS: P1–P10, §14, §19** — mindset của người đã làm. Khoảng 255 dòng (`git show f24c0e9:CLAUDE.md`, các dải 373–570, 681–706, 853–883).
3. **`ROADMAP-RAG.md` §5, §7, §8** — RAG là bài toán phần mềm, 15 lỗi, "dự án ma".
4. **Không đọc lúc đầu:**
   - 2.922 tệp case khách (dữ liệu, không phải kiến thức);
   - `asie/`, `security-innocom/` (miền khác; có lỗ hổng thật);
   - tài liệu dài của OmniHub, dew, research (đã rút giá trị).

### 11.2 Làm từ đâu
- **Bài t0-1** (gọi LLM thô, 10 lần cùng câu) → **t1-2** (tự viết vòng tool calling ~100 dòng) → **P0** (kiểu dữ liệu nền của EAIS-tự-làm).
- Ba bài này **không cần PG, không cần MCP, không cần framework**, chỉ cần một khoá API hoặc một gateway.

### 11.3 Labs theo thứ tự
`t0-1 → t1-2 → P0 → P1 → P2 → P3 → P4 → P5 → t2-1 MCP → t2-2 decision model → P6 RAG → P7 → P9 → t6 agentic / agent → t7 (chỉ khi có lỗi đo được)`.

Mỗi bước: tự làm → mở mẫu vật chính → mẫu vật phụ (nếu có) → đủ 4 điều mới sang bước sau.

### 11.4 Chưa kiểm ở §11
- `dew`, `subllm`, `jev-research`, `notes/rag`: vai trên dựa vào README + memory, **chưa đọc mã / tài liệu sâu**.
- `typesafe-playground` trong `jev-research` thuộc tổ chức `TypeSafeAI` — **không phải chính chủ** (chính chủ là `typesafe-ai`, theo `quanit-docs/03`).
- Mã trong `jev-research` là của bên thứ ba: **đọc, không chạy** khi chưa xem kỹ.
