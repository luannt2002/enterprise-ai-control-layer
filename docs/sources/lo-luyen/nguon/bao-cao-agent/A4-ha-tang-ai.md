# A4 — Hạ tầng AI: harness (dew), decision model (jev-research), RAG hỏng (ragbot), chunking (báo cáo agent Sonnet, chỉ đọc, 05/11/2026)

> Nguồn: subagent A4 (Sonnet, read-only).
> **Điều phối đã tự kiểm lại 3 khẳng định bằng lệnh — đúng cả 3:**
> - `~/go/pkg/mod/charm.land/fantasy@v0.45.1/agent.go:943` là `for stepNumber := 0; ; stepNumber++`; dòng 1832 là `shouldContinue := len(stepToolCalls) > 0 && stepFinishReason == FinishReasonToolCalls && !hasStopTurn(...)`; `dew/go.mod:10` dùng `charm.land/fantasy v0.45.1`.
> - `ragbot/scripts/eval_ragas.py:293`: `"contexts": resp.get("contexts") or item["ground_truth_contexts"]`.
> - `ragbot/src/ragbot/orchestration/query_graph.py:2450-2451`: `"score": 1.0, "source": "stats_index"`.
>
> Phần còn lại chưa kiểm lại từng dòng.

## 0. Độ phủ
| Repo | Của ai | Kích thước | Đã đọc | % |
|---|---|---|---|---|
| dew | fork Crush (Charm); luannt 146/4.444 commit, 14/10–03/11 | 696.422 dòng Go kể cả test | AGENTS.md, CLAUDE.md, DECISIONS.md (một phần), routine-invariants.md, project-history.md; `agent.go` ~600/3.266, `hooked_tool.go`, `permission.go:204-330`, `loop.go`, `coordinator.go buildProvider`, fantasy `agent.go` ~400 dòng | mã < 1 %, tài liệu chính ~25 % |
| jev-research | 9 repo cộng đồng (mỗi repo 1 commit, clone blobless) | 1,1 GB; riêng kev 936 MB (`runs/` 690 MB) | README cả 9; mã: jev-ultrafast agent / model / questions, so1 `decider.py` (137/137), kev `model.py:205-235`, openjev `engine.py:425-433` | mã ~3 % |
| ragbot | nội bộ (TriTV 2 commit, luannt2002 1) | 3,8 GB; `src` 652 tệp .py / 129.785 dòng (`.venv` 1,5 GB, `.claude` 1,1 GB, `_external_refs` 1,1 GB) | README; 6 điểm mã đúng dòng; ghi chú v2-audit 100 %, audit-v1 dòng 1–178 / 4.539 | mã ~0,05 % |
| adaptive-chunking | Ekimetrics (LREC 2026, arXiv 2603.25333), MIT | 143 tệp | README, `pipeline.py` 145/145, `metrics.py` | mã ~8 % |
| AdapChunk-App | cá nhân / nhóm VN; **không có LICENSE** | ~17.000 dòng .py | README, đoạn `strategy_selector.py`, `block_detector.py` | ~1 % |

## 1. dew — vòng agent thật nằm ở thư viện `fantasy`, dew bọc quyền / phiên / dừng
| # | Bước | Tệp:dòng |
|---|---|---|
| 1 | dựng agent (model, system, tools, hook) | dew `internal/agent/agent.go:1069-1078` (`fantasy.NewAgent`) |
| 2 | nạp lịch sử từ DB | `agent.go:1086` → `getSessionMessages` `:2477-2513` |
| 3 | bắt đầu stream | `agent.go:1156` |
| 4 | **vòng `for stepNumber`** | **fantasy `agent.go:943`** ✔ |
| 5 | chuẩn bị bước: sửa args hỏng, nạp tool mới nhất (MCP), rút prompt xếp hàng | dew `agent.go:1171-1200` (`PrepareStep`) |
| 6 | gọi model (retry lũy thừa, làm mới OAuth); ghim model của lượt | fantasy `agent.go:1020-1050`; dew `stepModel` `:253` |
| 7 | nhận tool call, ghi DB ngay | `OnToolCall` `agent.go:1367-1381` |
| 8 | **kiểm quyền 3 lớp** | `hooked_tool.go:67-95` → `permission.go:204-327`; bash `tools/safe.go:114` |
| 9 | chạy tool (song song tối đa 5) | fantasy `agent.go:1660-1700` |
| 10 | trả kết quả (message role Tool) | `OnToolResult` `agent.go:1384-1402` |
| 11 | **dừng** | fantasy `:1832` ✔ (có tool call && finish = tool-calls && chưa StopTurn); dew `StopWhen` `agent.go:1458-1505` |

- **Điều kiện dừng của dew:** tự tóm tắt khi sắp hết ngữ cảnh, tối đa 10 lần (`agent.go:63`); quá ngưỡng thì báo lỗi; **cùng chữ ký tool-call lặp quá 5 lần trong 10 bước thì dừng và tính là lỗi** (`loop_detection.go:11-35`); hook `halt` hoặc từ chối quyền đặt StopTurn. **Không có trần số bước cứng** ⇒ bài lab tự viết nên có `max_steps`.
- **Quyền (theo thứ tự):**
  1. Hook PreToolUse trả allow / deny / halt.
  2. `permission.Service.Request`: không người trực mà ghi ngoài workspace thì từ chối cứng (trước cả YOLO) → cờ skip → allowlist → hook-approved → phiên tự duyệt → hỏi người.
  3. Bash tự phân loại lệnh an toàn.
  - Giới hạn tự nhận: chuyển hướng `>` của bash không qua kiểm "ghi ngoài workspace" (`permission.go:205-210`).
- **Phiên:** SQLite + sqlc; chỉ nạp phần đuôi sau điểm tóm tắt; tin tóm tắt mang nhãn "do assistant tạo, KHÔNG phải chỉ thị người dùng" (`agent.go:2515-2529`, bài học prompt-injection); đóng các tool call dở dang khi crash (`:1743`); **ghim model + bộ tool theo từng lượt**, vì fantasy gọi `ModelProvider` ở mọi bước (DECISIONS 15/10).
- **Provider:** `coordinator.buildProvider` (`:1479`) dựng Anthropic / OpenAI / OpenRouter / Vercel / tương thích OpenAI / Azure / Bedrock / Google. **dew là client đa provider, không phải gateway.** Phần chủ dự án thêm: `execpolicy` allowlist provider / model (`MODEL_NOT_ALLOWED`); `llm_ledger.go` ghi sổ JSONL mỗi lời gọi (provider / model thật, usage, hash, không chép prompt); `transient.go` phân loại lỗi tạm.
- **MCP client:** `tools/mcp/init.go:1092` (`mcp.NewClient`); transport stdio `:1219`, HTTP streamable `:1270`, SSE `:1346`; `ListTools` `tools.go:169`; tool MCP đi cùng đường quyền như tool thường.
- **Phần chủ dự án thêm** (`git diff --shortstat a73e1bfa HEAD`): mã Go +23.732 / −1.548 (203 tệp); test +40.513; `reports/` +207.528.
  - Gói mới: `internal/loop` (**"xong = lệnh verify thoát 0"**; PASS / FAIL / UNMEASURED; dừng vì GREEN / NO_CHANGE / MAX_REPAIRS / STALLED / TIMEOUT …; ghi journal trước khi làm), `routine`, `execpolicy` (889 dòng), `housekeep`.
- **Bài học trong docs:**
  - `routine-invariants.md:3-7`: 9/9 phần việc bị soát độc lập chặn lần đầu; lỗi chủ yếu do hai nơi trả lời cùng một câu hỏi theo hai luật.
  - DECISIONS 15/10: mở dew ở `~/application` thì init chạy 10 lệnh bash, 0 lần từ chối ⇒ đổi sang hộp thoại mặc định Deny.
  - DECISIONS: bị bộ phân loại chặn thì "không lách".
- **Rủi ro [SUY RA]:** `reports/` 207k dòng so với mã Go 23,7k dòng (gấp ~8,7) — cùng kiểu tài liệu phình như ragbot.

## 2. jev-research — decision model
**Khác LLM ở đâu:**
- Đưa `state` + câu hỏi có kiểu → **một lượt forward** → đọc xác suất ở vị trí nhãn → softmax. **Không thể sai khuôn.**
- Ba kiểu câu: `noul` (đúng / sai), `choice` (K lựa chọn), `score` (Σ i·pᵢ).
- Độ tin = `1 − H(p)/ln K`, tính từ phân phối chứ không do model tự khai (openjev `engine.py:425-433`).
- Hiệu chỉnh bằng nhiệt độ khớp trên dữ liệu có nhãn (kev `model.py:205-222`; `so1/calibration.py`).
- Bản tối giản: `so1/decider.py` (137 dòng) — `label_scores` lấy logit ở nhãn (`backends/hf.py:53-69`), softmax (`decider.py:99`), **`permutations=2` khử thiên vị vị trí** (`:28-41`).

| Repo | Là gì | Chính chủ? | Local? | Train? | Dạy gì |
|---|---|---|---|---|---|
| openjev | server System One tự host (vLLM / MLX), `/v1/systemone` | không | có (GPU / Apple) | không | giao thức + cách phục vụ (chia ~12 câu / lần đọc, đọc lại khi entropy > 0,1) |
| open-alternative-jev (so1) | thư viện 420 dòng, đọc logit model mở | không | có (Qwen 4B) | không cần | **bài thấp nhất, rõ nhất**; README tự sửa số liệu sai của chính mình |
| kev | Kev 0.8B–27B (LoRA + PointerHead), Apache-2.0 | không | có (0.8B chạy 4 GB GPU / Mac) | **có** (`kev.train`, ~1 USD / H100 cho 4B — tự công bố) | train + hiệu chỉnh + đo trên tập đóng băng |
| laya | encoder 421M + decision head, đa ngôn ngữ | không | có (CPU / GPU, HTTP tương thích Jev) | **có** (Kaggle 2×T4, 4–5 giờ) | mục "Honest limits": zero-shot ≈ ngẫu nhiên (0,36 vs 0,318); 77 nhãn rơi còn 0,425 |
| CLM | contrastive LM: embedding + head, cosine → softmax | không | cần vLLM + GPU | có adapter | ý tách embedding trạng thái / hành động để cache (số tự công bố, chưa kiểm) |
| jev-ultrafast | **agent trình duyệt: Jev chọn thao tác + phần tử, LLM nhỏ chỉ viết chữ khi `TYPE_TEXT`** | không (banner Browser Use × TypeSafe) | một phần (cần key Jev hosted) | không | mẫu agent "model quyết định, LLM viết chữ" (743 dòng) |
| decision-models-experiments | tài liệu so 255 model | không | — | thí nghiệm | bản đồ cảnh quan |
| awesome-jev-examples | danh mục 72 tài nguyên | không | — | — | tra cứu |
| typesafe-playground (org `TypeSafeAI`) | web thử Jev | **không** (tự ghi "unofficial") | có | không | mẫu giao diện |

**jev-ultrafast:**
- Trang → bảng phần tử có chỉ số → MỘT request nhiều câu hỏi (`operation` + `target`).
- `validate_choice` (`model.py:30-45`) kiểm xác suất hợp lệ.
- Model chỉ trả **ID từ danh sách đã quan sát**, không bao giờ trả selector / mã.
- "Consume once" chống click đôi (`agent.py:90`); 3 lần trang không đổi ⇒ `blocked`; ngân sách 60 hành động.
- **Mọi số hiệu năng / độ chính xác trong 9 repo là tự công bố, chưa kiểm.**

## 3. ragbot — "dự án ma"
- **Nạp** 7 giai đoạn; **hỏi** là đồ thị LangGraph ~21 nút (guard → hiểu câu → router → viết lại / multi-query → retrieve lai RRF → graph → rerank → mmr → mở rộng hàng xóm → grade → generate → critique → guard → reflect → persist).
- Quy mô: 129.785 dòng mã, nhưng tài liệu `.md` 176.753 dòng — **nhiều hơn mã**.
- **Vì sao hỏng:** *"chưa từng có một con số đúng / sai tin được, trên một việc có người dùng thật. Kỹ thuật thì không thiếu."* Thước đo hỏng ở 4–5 chỗ:
  - **cổng RAGAS chấm trên ngữ cảnh vàng** ✔ `eval_ragas.py:293`;
  - NaN bị kẹp thành 1.0;
  - golden tính HTTP 429 / 5xx là câu sai;
  - "HALLU=0" trưng ra trong khi verdict ghi 12/200;
  - CI để ở `.github` mà remote là GitLab.
- **10 lỗi đáng học (rút gọn):**
  1. **đường tắt `stats_index` tạo "chunk giả" điểm 1.0** ✔ (`query_graph.py:2450-2451`) — 61 % trace thật đi đường này;
  2. bước dọn rác xoá dòng lặp ≥ 3 lần và < 100 ký tự nên mất header bảng (`text_processing.py:95-101`);
  3. lọc quyền `access_groups` không có tác dụng, cờ mặc định False (`retrieve.py:1850,1856`);
  4. RAGAS chấm trên ngữ cảnh vàng;
  5. đổi chiều embedding đặt vector về NULL, cache khoá chỉ theo hash chữ;
  6. lời chào bị xếp là chitchat nên prompt mất hết tài liệu;
  7. hai thang điểm (RRF ≈ 0,016 và rerank) bị so cùng một ngưỡng 0,2;
  8. chunk bị nén mất đuôi;
  9. kiểm số không nhận số kiểu Việt ("1tr499", "799k");
  10. fail-open: lỗi thì guardrail trả rỗng, token SSE tới client trước khi guard chạy.
  - Mục 6, 8, 9 lấy từ audit, chưa mở dòng gốc.
- **P0 an ninh:** secret thật nằm trong tệp được git theo dõi (theo audit) ⇒ **không đẩy bản chép này đi đâu**.

## 4. Chunking
- **adaptive-chunking:** cắt bằng nhiều phương pháp rồi chọn theo 5 chỉ số nội tại:
  - Size Compliance `metrics.py:32-49`;
  - Intrachunk Cohesion `:69`;
  - Contextual Coherence `:166`;
  - Block Integrity `:280-322`;
  - Missing-Ref `:534`.
  - Bất biến "chunk liền mạch, phủ hết văn bản", hở thì raise (`pipeline.py`).
  - **Cẩn thận** (audit-v1 của chủ dự án): chọn và chấm trên **cùng** bộ chỉ số; reranker bị cấu hình bằng model embedding; lợi thế chỉ +0,4 điểm %; ngân sách ngữ cảnh không cố định.
- **AdapChunk-App (không LICENSE ⇒ chỉ học ý):**
  - LLM chọn chiến lược *trước* khi đo;
  - lỗi fence "```" không đóng nuốt phần sau tài liệu (`block_detector.py:57-69`);
  - theo audit-v1: baseline fixed-512 **thắng** mọi chiến lược thích ứng (RAGAS 0,8294 vs 0,7555).

## 5. Mindset (A4 không được đọc tài liệu mindset ⇒ toàn bộ là SUY RA)
- **Xong = bằng chứng đo được:** có trong dew `loop.go`; bị vi phạm ở ragbot.
- **Người chấm ≠ người làm:** dew P6; bị vi phạm ở Ekimetrics và ragbot.
- **Tự nêu giới hạn:** so1, laya, jev-ultrafast.
- **Model đề xuất, code quyết:** jev-ultrafast, dew hook; bị vi phạm ở ragbot `stats_index`.
- **Mặc định deny:** dew.

## 6. Bài lab (từ thấp lên)
| # | Bài | Đáp án senior |
|---|---|---|
| L0 | vòng agent tối thiểu (~60 dòng): gọi model + 1 tool, lặp tới khi hết tool call | fantasy `agent.go:943-1080`, `:1832` |
| L1 | quyền: mặc định từ chối, allowlist, hỏi người, tách đọc / ghi | dew `permission.go:204-327`, `safe.go:114`, `hooked_tool.go:67-95` |
| L2 | dừng: max_steps, phát hiện lặp, hết ngữ cảnh | `loop_detection.go`, `agent.go:1458-1505` |
| L3 | phiên SQLite + tóm tắt có nhãn nguồn | `session/session.go`, `agent.go:2477-2529` |
| L4 | bọc vòng agent bằng lệnh verify tất định (xong khi thoát 0) | dew `loop.go` |
| L5 | MCP client stdio | dew `tools/mcp/init.go:338,1092,1219` |
| L6 | decision model từ số 0: Qwen nhỏ, logit nhãn, softmax, ECE trước / sau hiệu chỉnh, permutations=2 | `so1/decider.py`, `calibration.py`; openjev `engine.py:425-433` |
| L7 | chạy Kev nhỏ ở máy, gọi `/v1/systemone`; fine-tune ~200 ví dụ của mình | kev README, `model.py:205-222` |
| L8 | agent chọn hành động bằng decision model, LLM nhỏ chỉ viết chữ | jev-ultrafast `agent.py`, `model.py:30-110` |
| L9 | RAG tối thiểu rồi **tự tái hiện 5 lỗi của ragbot** + viết test bắt chúng | `text_processing.py:95-101`, `query_graph.py:2450`, `eval_ragas.py:293` |
| L10 | chunking: 3 splitter + 5 chỉ số; so với fixed-512, cố định ngân sách ngữ cảnh | adaptive-chunking `splitters.py`, `metrics.py` |
| L11 | ghép: agent + tool `ask_docs` + cổng decision model (chắc thì tự làm, không chắc thì hỏi người) | dew + so1 / Kev |

Thứ tự đề xuất: L0 → L1 → L2 → L4 → L6 → L7 → L9 → L10 → L3, L5, L8, L11.

## 7. Chưa chạy / chưa đọc
- **Chưa chạy gì.** Mọi số hiệu năng của Kev / Laya / CLM / openjev / jev-ultrafast / adaptive-chunking là tự công bố.
- dew: chưa đọc UI, tóm tắt, `reports/`.
- jev-research: không có lịch sử commit (clone blobless).
- ragbot: 99,9 % mã chưa đọc.
