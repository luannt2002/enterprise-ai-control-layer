KET-LUAN: KHONG-DAT

Phần lớn chỗ dẫn mã đều đúng: tôi kiểm 74 dòng, 61 dòng ĐÚNG. Nhưng còn 7 lỗi chặn:
- phiếu B lộ đáp án ngay trong phiếu;
- nhãn 📝/💡 bị viết thành lời QIT 🎙;
- mục 3.0 của A dạy sai kiến thức và dẫn sai chỗ;
- A gán một lỗi cho nhầm repo;
- A và B định nghĩa "đã hiểu" khác nhau;
- A có tên model/hãng;
- `[ĐO]` / "đã đo" / "đã kiểm bằng lệnh" gắn cho thứ chưa đo.

**Viết tắt lệnh trong bảng**
- GS f a,b = `git -C /home/luannt/application/opensource/enterprise-ai-control-layer show f24c0e9:f | sed -n 'a,bp'`
- GG = `git -C …/enterprise-ai-control-layer grep -n <mẫu> f24c0e9`
- LW f a,b = `git -C /home/luannt/application/opensource/learning-with show 19b49fe:f | sed -n 'a,bp'`
- LWG "x" = `git -C …/learning-with grep -n -F "x" 19b49fe`
- OH12 a,b = `sed -n 'a,bp' /home/luannt/application/opensource/omnihub/bases/12-WORKING-WITH-AI.md`
- FT = `/home/luannt/go/pkg/mod/charm.land/fantasy@v0.45.1`; DW = `/home/luannt/application/opensource/dew/internal`
- A = `00-DANH-MUC-HIEU-TU-GOC.md`, B = `02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md`, cùng ở `/home/luannt/application/notes/lo-luyen/`

---

## 1. Bảng lấy mẫu (74 dòng: 61 ĐÚNG · 6 SAI · 6 ĐÚNG MỘT PHẦN / sai nhãn · 1 KHÔNG KIỂM ĐƯỢC)

| # | Khẳng định | Chỗ | Lệnh | KQ |
|---|---|---|---|---|
| 1 | meteredModel đếm usage `app.go:556` | A:84 | GS cmd/eais/app.go 550,560 | ĐÚNG |
| 2 | `SaveUsage` `server.go:320` | A:84 | GS cmd/eais/server.go 316,324 | ĐÚNG |
| 3 | `Fidelity` `numeric.go:24` | A:92 | GS reliability/validation/numeric.go 20,28 | ĐÚNG |
| 4 | QIT 🎙 "AI nó là noneterministic" | A:93 | LWG → qit/02:27 🎙 | ĐÚNG |
| 5 | QIT 🎙 "statistical model thôi" | A:93 | LWG → qit/01:9 | ĐÚNG |
| 6 | `knowledgeK = 3`; ContextPackage `ask.go:510-522` | A:106 | GG knowledgeK → ask.go:41; GS ask.go 505,525 | ĐÚNG |
| 7 | QIT 🎙 "hallucination thì là một cái vấn đề lớn" | A:115 | LW qit/02 4,4 | ĐÚNG |
| 8 | thiếu vector thì Retrieve lỗi `semantic.go:40-41` | A:125 | GS intelligence/rag/semantic.go 33,55 | ĐÚNG |
| 9 | `TestKhongCoDuongGoiModelThat` `:209`, cổng AST, 4 vai | A:138 | GS cmd/eais/unit_test.go 195,240 (parser.ParseFile, roleOf 4 vai) | ĐÚNG |
| 10 | `decide.go:48` Choice, `:68` Propositions, không nối binary | A:139,405 | GS decide.go 46,70; GG 'NewDecide\|models.Decide' -- cmd → 0 | ĐÚNG |
| 11 | lịch sử chỉ ghi cho route RAG `ask.go:352-354` | A:149 | GS ask.go 348,356 | ĐÚNG |
| 12 | `http.Client{Timeout: 60s}` `caller.go:49` → "mỗi lần gửi chờ 60 s, rồi answerFallback lùi" | A:157 | GS intelligence/models/caller.go 30,110 | ĐÚNG MỘT PHẦN. Quá giờ trả `retry=true` (`:96`) và `MaxRetries` mặc định 2, nên thực tế chờ khoảng 3×60 s + backoff rồi mới lùi (B1:286). |
| 13 | w-prov đặt ngân sách ANSWER 600 s | A:157 | grep answerBudget eais-wt/wp-a/cmd/eais/app.go → :579 | ĐÚNG (nằm ngoài f24c0e9) |
| 14 | `answerFallback` `app.go:158`, `:595-642`; `Extractive` `models.go:32-35` | A:163 | GS app.go 155,160 / 592,644; GS models.go 28,37 | ĐÚNG |
| 15 | LT 🎙 "onboarded like 5 seconds ago" | A:174 | LWG → lt/01:40 | ĐÚNG |
| 16 | QIT 🎙 "tối ưu cái phần context" | A:176 | LWG → qit/03:85 | ĐÚNG |
| 17 | "Prompt đứng yên = tiền" ở CLAUDE.md | A:177 | grep ~/.claude/CLAUDE.md → :70; GS CLAUDE.md → 0 | ĐÚNG (nhưng là CLAUDE.md toàn cục, không phải của EAIS; A ghi mơ hồ) |
| 18 | QIT 🎙 "100 lần … chết mẹ rồi" | A:183 | LWG → qit/02:29, qit/04:40 | ĐÚNG |
| 19 | C0–C7 `pipeline.go:402-965` | A:192 | GS execution/commands/pipeline.go + grep '// C' | ĐÚNG |
| 20 | fantasy: vòng trong ở `agent.go:943`, dừng ở `:1077-1079`, `shouldContinue` ở `:1832` | A:201-202 | sed FT/agent.go 940,946 / 1074,1081 / 1828,1836 | ĐÚNG |
| 21 | dew `loop.go:263`, ba trạng thái PASS / FAIL / UNMEASURED | A:203 | sed DW/loop/loop.go 260,266; grep Status | ĐÚNG |
| 22 | grep StepCountIs/MaxSteps = 0; phát hiện lặp khi >5 lần trong 10 bước | A:204-206 | `grep -rn 'StepCountIs\|MaxSteps\|maxSteps' dew --include=*.go \| wc -l` → 0; grep loopDetection → loop_detection.go:12-13,33 | ĐÚNG |
| 23 | 7 route đã cài `intent.go:266-267` | A:208 | GS intelligence/intent/intent.go 258,270 | ĐÚNG |
| 24 | `TestTaiLieuNhiemLenhKhongThanhBangChung` `:104` | A:215 | GS intelligence/rag/cong_tiem_lenh_test.go 102,105 | ĐÚNG |
| 25 | MCP stdio kế thừa env `init.go:1212`; Instructions ghép vào system prompt `agent.go:291-320` | A:224 | sed DW/agent/tools/mcp/init.go 1208,1214; DW/agent/agent.go 289,322 | ĐÚNG |
| 26 | MCP rev 2026-07-28; `server/discover`; initialize chỉ còn cho bản ≤ 2025-11-25 | A:227-231 | WebFetch modelcontextprotocol.io/specification/versioning | ĐÚNG |
| 27 | hook fail-open `runner.go:210-218` `[ĐO]` | A:240 | sed DW/hooks/runner.go 205,220; grep C3:238 | ĐÚNG về mã; nhãn SAI (C3 ghi `[ĐỌC]`) |
| 28 | BlockFunc `bash.go:234-281`; `permission.go:204-327` | A:241,247 | sed DW/agent/tools/bash.go 232,283; DW/permission/permission.go 204,260 | ĐÚNG |
| 29 | C4b `607-641`, C6 `821-854`, C7 `910-964` | A:259 | GS pipeline.go 605,643 / 819,856 / 908,966 | ĐÚNG |
| 30 | `pgticket.go:16-23` phân loại theo đo PG17 | A:260 | GS execution/commands/pgticket.go 14,24 | ĐÚNG |
| 31 | test `:238`, `:405` | A:261 | GS k1v2_idem_test.go \| grep '^func Test' | ĐÚNG |
| 32 | 📝 "AI không bao giờ tự nói 'đã đặt'" (qit/04:81) | A:262 | LW qit/04 + grep '^#' → §5 "📝 … (video B)" | ĐÚNG |
| 33 | `toolcall_repair.go:21-48` thuộc fantasy | A:272 | `find FT -name '*repair*'` → chỉ có jsonrepair/; `find DW` → agent/toolcall_repair.go | SAI |
| 34 | ROADMAP-RAG §5: 19 việc, 9 phần mềm / 3 model nhỏ / 1 LLM bắt buộc | A:279 | GS docs/ROADMAP-RAG.md 210,252 | ĐÚNG |
| 35 | đường fulltext `strategy.go:64-70` | A:285 | sed answer/internal/flow/strategy.go 62,71 | ĐÚNG |
| 36 | hoà vốn ~23.090 token ở `strategy.go:30-38` | A:286 | sed strategy.go 28,39 (chỉ có 23.220); sed answer/ingest/migrations/0003_model_pricing.sql 1,14 (23.090 nằm ở :13) | SAI chỗ dẫn |
| 37 | nạp băm trước/sau `app.go:452-527` | A:296 | GS app.go 448,456 / 523,530 | ĐÚNG |
| 38 | RAGAS 0,8294 so với 0,7555; thắng 8/12 | A:299-300 | grep C-1/QA/rescored_12docs_answer/rescored_12docs_answer_scoreboard.md:11,15; C2:236 | ĐÚNG |
| 39 | fence không đóng `block_detector.py:51-70`; adaptive-chunking không có 512 | A:305-306 | sed C-1/adapchunk/block_detector.py 51,70; `grep -rn '\b512\b' adaptive-chunking --include=*.py \| wc -l` → 0 | ĐÚNG |
| 40 | chọn và chấm trên cùng chỉ số `analysis.py:249,606-617` | A:307 | sed adaptive-chunking/src/adaptive_chunking/paper/analysis.py | ĐÚNG |
| 41 | `semantic.go:35` "từ khoá chạy trước" | A:312 | GS semantic.go 33,37 | ĐÚNG MỘT PHẦN: dòng 35 nói **bộ lọc** tenant/vai/phạm vi/phiên bản chạy trước |
| 42 | answer: AND ra 0/14, OR ra 12/14 | A:313 | sed answer/internal/store/store.go 290,302 | ĐÚNG (chú thích ở :290-295) |
| 43 | **AdapChunk-App** so hai thang điểm với một ngưỡng `retriever.py:92-96,141` | A:330 | sed C-1/adapchunk/retriever.py 90,97 ↔ AdapChunk-App/adapchunk/retriever.py 132,142 / 185,190 | SAI. Lỗi nằm ở C-1; APP đã vá bằng sigmoid. |
| 44 | APP nới ngưỡng khi rỗng `:134-137` | A:331 | như #43 | ĐÚNG |
| 45 | 10 lần gọi ra 8 thứ tự `VERIFY_PLAN:379-389` | A:333 | sed answer/VERIFY_PLAN.md 377,390 | ĐÚNG |
| 46 | `hybrid` `:99`, `rrfK=60` `:52`, rerank lỗi `:193-195` | A:337 | GS semantic.go grep '^func'; 188,216 | ĐÚNG |
| 47 | Retrieve `rag.go:755-923`, visible/servable `699-720`, KeepPublished `526` | A:346 | GS intelligence/rag/rag.go \| grep '^func\|^}' | ĐÚNG |
| 48 | test `phien_ban_test.go:122`, `:34`; `BindClaims` `binding.go:45` | A:347,355 | GS grep '^func Test'; GS binding.go 43,46 | ĐÚNG |
| 49 | ragbot chấm RAGAS trên ngữ cảnh vàng `eval_ragas.py:293`; NaN kẹp thành 1.0 | A:361 | sed ragbot/scripts/eval_ragas.py 290,295; grep nan → 0 | ĐÚNG MỘT PHẦN: chỉ là lùi bằng `or` khi response thiếu contexts. Phần NaN: KHÔNG KIỂM ĐƯỢC. |
| 50 | Hit@4 0,25 trong khi Faithfulness 0,94 ⇒ "trung thành với đoạn SAI" | A:362, B:45,131 | grep retrieval_12docs_6cat_scoreboard.md:11; scoreboard.md:11; C2:197,373 | ĐÚNG về số; diễn giải chưa ai phân xử (C2: "hoặc proxy hỏng", "không biết") |
| 51 | `Classify` `intent.go:410`, `Route` `router.go:139` | A:382 | GS | ĐÚNG |
| 52 | 1−H/lnK `engine.py:436-446`; permutations mặc định 1 `so1/decider.py:40-47` | A:392,398 | sed jev-research/openjev/openjev/engine.py 434,447; …/open-alternative-jev/so1/decider.py 38,48 | ĐÚNG |
| 53 | Laya kẹp nhiệt độ vào [0,5; 5,0], 0,1006 thực chạy là 0,5; độ đúng 0,100 ở độ tin 0,949 | A:399-400 | sed laya/laya/common.py 856,876; laya/examples/34_calibration_temperature.py 29,36; laya/LOCAL_SETUP.md 164,172 | ĐÚNG |
| 54 | routeStep.ts `41-63`/`90-99`/`102-106` (0,85)/`129-143` | A:418-420 | sed …/typesafe-playground/lib/routeStep.ts; grep THRESHOLD → :10 = 0.85 | ĐÚNG |
| 55 | MinScore `semantic.go:45-51,205-215`; 4 vai bật khi pack + env `app.go:136-171` | A:421,433 | GS semantic.go; GS app.go 130,172 | ĐÚNG |
| 56 | 4/23/24/25; bớt 1/7 lỗi; cổng "giảm ≥ 30 %" | A:438-445 | GS docs/ROADMAP-RAG.md 618,708 | ĐÚNG |
| 57 | "NO_JEV_NOW (ADR-0010)" | A:445 | GG NO_JEV_NOW → 0; GS docs/adr/0010-y-dinh-s4-theo-bat-bien.md (ngày 21/10, về S4 bất biến, không nhắc Jev); `grep -rln NO_JEV_NOW notes` → notes/eais/z-luannt-eais-jev-audit-2410.md:20 | SAI |
| 58 | lưu ý 23/30 và hai phát hiện (qit/07:85-90) | A:446, B:34 | LW qit/07 70,95 | ĐÚNG |
| 59 | `McNemarExact` `g7.go:322`; tự ĐẠT ở `:239-242` khi < 10 cặp lệch | A:468-469 | GS evals/g7.go 236,243 / 320,323; GG MinDiscordant → :44 = 10 | ĐÚNG |
| 60 | WIN cần ≥ 100 ca, mỗi lớp ≥ 5 ca | A:468 | GS evals/win.go 130,150 | ĐÚNG |
| 61 | `SaveDecision` `vet.go:52` không ghi đè; mutate.sh 0 lần trong CI | A:490,496 | GS vet.go 1,53 (:11); GS .github/workflows/ci.yml \| grep -c mutate → 0 | ĐÚNG |
| 62 | LT 🎙 eval = unit test (lt/06:11) · "YOU are the verifier" (lt/02:18) · "actual tool calls" (lt/01:28) | A:463-483, B:35 | LWG | ĐÚNG |
| 63 | HYBRID vẫn giao phần số liệu `ask.go:728-743` | A:508 | GS ask.go 724,745 | ĐÚNG |
| 64 | QIT 🎬 "What is good?" qit/14:26,112-131 (cả tệp là 🎬) | A:518, B:33 | LW qit/14 1,30 / 90,135 | ĐÚNG |
| 65 | `BeginTenantTx` `:22`; `TestSharedCodeHasNoDomainLiterals` `:111`; answer lấy tenant từ payload (WORKFLOW:140-172) | A:526-532 | GS / GG; sed answer/WORKFLOW.md 140,172 | ĐÚNG |
| 66 | `Ready` kiểm 11/16 bảng, thiếu document_vectors và 4 bảng báo cáo | A:534 | GS platform/pgstore/ready.go 1,60; CREATE TABLE trong db/migrations → 16; 4 bảng ở 0009 | ĐÚNG |
| 67 | LUONG:28 có 4 luật luôn bật; LT 🎙 "waste a lot of tokens" (lt/01:75) | A:560,575; B:223 | LW LUONG-MINDSET.md 20,40; LW lt/01 75,75 | ĐÚNG |
| 68 | R1: 99 nguồn đã mở / 4 chưa mở; 117/117 tệp | A:640-642, B:20 | `grep -c '\[ĐÃ MỞ\]'` → 99, CHƯA MỞ → 4; `git ls-tree -r f24c0e9 \| grep .go \| grep -v _test \| wc -l` → 117 | ĐÚNG |
| 69 | B: QIT 🎙 hỏi "giải quyết vấn đề gì, đem lại giá trị gì" **trước tiên** (qit/01:40-45) | B:33 | LW qit/01 36,46 | SAI nhãn: 🎙 ở :41 là câu hỏi về máy sấy tóc; "Câu đầu tiên luôn là" là 💡 ở :45 |
| 70 | B: "slide video A của QIT", satellite systems (qit/03:21-38), hàng qit/03 gắn 🎙 | B:65,78,175 | LW qit/03 19,45 | SAI nhãn: qit/03:25 ghi "📝 ChatGPT tả lại ảnh… chưa chắc 100 % slide thuộc video A" |
| 71 | B: grep 0 cho các khung, trừ Problem-first và First principles | B:29 | vòng grep (mục 2) | ĐÚNG (còn sót lt/11:376 "Engineering Mindset" và LUONG:24 "Tám bước") |
| 72 | oh/12:292: "đã hiểu" cần 3 điều ở **hai bài liền** | B:243-246 | OH12 290,294 | SAI. Nguồn: đủ (a)(b)(c) **một lần** = đã hiểu; hai lát liền = thoát Chế độ Học. Điều (c) là chính người học bắt được lỗi do người khác cài khi soát mù. |
| 73 | oh/12:20, :185-199, :240-241; oh/10:25; hoc-cung-toi:27; O1 20 bài | B:7,236-291 | OH12 18,22 / 183,200 / 238,243; sed 10-PILOT-S1-WORKSHEET.md 20,30; sed skills/hoc-cung-toi/SKILL.md 20,40; grep O1 → :388 | ĐÚNG |
| 74 | notes/lo-luyen có 20 md, 6.334 dòng, 0 .go; lo-luyen-ai chưa có | B:288-290 | `find . -name '*.md' \| wc -l` → 22; `… \| xargs -0 cat \| wc -l` → 7.104; .go → 0; ls lo-luyen-ai → không có | Phần .go và lo-luyen-ai ĐÚNG; số md/dòng nay đã lệch, không kiểm được tại lúc đo |

---

## 2. Lỗi chặn (phải sửa trước khi dùng)

**C1. Phiếu B lộ đáp án**, trái `hoc-cung-toi/SKILL.md:22` ("không đưa đáp án trước khi người học đoán"), `:30` ("Câu đoán không lấy từ bài") và `oh/10:22-26`.
- Bằng chứng: đọc B:33-45 và B:173-202, đối chiếu với câu hỏi ở B:104-155.
- Các cặp lộ (chỗ lộ ↔ câu hỏi bị lộ):
  - B:45 "temperature 0 vẫn không tất định" ↔ B:106 "Đặt temperature 0 có hết không?"
  - B:45 "hook của dew fail-open" ↔ B:123 "Hook chết thì tool có còn chạy không?"
  - B:45 "dew không có trần số bước" ↔ B:120
  - B:45 "Faithfulness 0,94 nhưng Hit@4 0,25, tức trung thành với đoạn sai" ↔ B:131 (hỏi y hệt)
  - B:45 "độ tin ≠ độ đúng" ↔ B:139
  - B:45 "G7 tự ĐẠT khi không đủ dữ liệu" ↔ B:147 "PASS hay INCONCLUSIVE?"
  - B:45 "23/30 đến từ bản luật có lỗi" và B:34 "lỗi chính nằm ở cấu hình quyền và tìm tài liệu" ↔ B:140 "đoán số trước… lỗi thật nằm ở tầng nào?"
  - B:43 "timeout ≠ thất bại = UNKNOWN" ↔ B:124
  - B:43 "nhét trọn kho + prompt cache = khi nào không cần RAG" ↔ B:128
  - B:43 "lọc trước = lọc quyền trước khi truy hồi" ↔ B:129
  - B:33 "What is good? = phù hợp nhất + chi phí" ↔ B:93, B:152
  - B:180 "tất định nằm ở code bọc quanh" ↔ B:138
  - B:197 "đọc lời gọi tool thật, đừng đọc lời agent kể" ↔ B:148
  - B:202 "agent biết khi bị chấm" ↔ B:145
- Câu hỏi tự mang sẵn đáp án:
  - B:129 "Vì sao lọc quyền phải đứng **trước**…" — câu hỏi đã khẳng định đáp án;
  - B:152 "điểm số, hay tiền trên mỗi câu ĐẠT?" — câu hỏi dẫn tới đáp án.
- Cách sửa:
  - Ở §0.2 chỉ giữ **tên chủ đề**, bỏ kết luận. Dời các kết luận sang A hoặc một phụ lục "mở sau bài".
  - Ở §3, gập cột "Ý" (hoặc chỉ ghi tên tệp + nhãn).
  - Viết lại B:129 và B:152 cho trung tính, ví dụ "Lọc quyền đặt ở đâu trong chuỗi truy hồi? Đặt chỗ khác thì hỏng gì?".

**C2. Nhãn 📝/💡 bị viết thành lời QIT 🎙**, trái luật của chính B:13 ("📝 … Không trích là lời QIT").
- B:33: "QIT 🎙: hỏi … trước tiên (qit/01:40-45)". Phần "trước tiên" là 💡 ở qit/01:45; 🎙 ở :41 là câu hỏi về máy sấy tóc.
  - Sửa: "QIT 🎙 'nó đem lại giá trị gì cho người dùng' (qit/01:41); 💡 người ghi rút ra: câu đầu tiên luôn là… (:45)".
- B:65 ("slide video A của QIT"), B:78 và hàng qit/03 ở B:175 (nhãn 🎙 phủ cả "slide vệ tinh"). Nguồn qit/03:25 ghi 📝, và chưa chắc slide thuộc video A.
  - Sửa: ghi "📝 slide do chatbot tả lại, chưa chắc thuộc video A". Hình ở B:67-76 là hình B tự vẽ thì ghi 💡.

**C3. A 3.0 dạy sai và dẫn sai chỗ.**
- A:286: "điểm hoà vốn ~23.090 token (`strategy.go:30-38`)". Chỗ đúng là `answer/ingest/migrations/0003_model_pricing.sql:10-14` (bằng chứng ở #36).
- A:287: "câu 'nhét càng nhiều càng đắt' ở 0.3 chỉ đúng khi **không** cache được tiền tố" là SAI.
  - Chính nguồn ghi token đọc từ cache "rẻ hơn 6,7 lần nhưng KHÔNG miễn phí", và trên ~23.090 token thì nhét trọn **đắt hơn** RAG (`0003:10-13`; C1:145).
  - `[SUY RA]` Cache không làm mất hiện tượng "lost in the middle".
- Sửa: "Có cache tiền tố thì nhét trọn kho nhỏ có thể rẻ và nhanh hơn RAG, tới điểm hoà vốn (~23.090 token theo giá của repo). Trên mức đó vẫn đắt hơn. Cache không chữa lost-in-the-middle."

**C4. A 3.5 gán lỗi cho nhầm repo.**
- A:330: "AdapChunk-App lại so hai thang điểm với một ngưỡng (`retriever.py:92-96,141`)".
- Lỗi này nằm ở **C-1** (`C-1/adapchunk/retriever.py:94-95`). AdapChunk-App đã vá bằng sigmoid (`AdapChunk-App/adapchunk/retriever.py:187-205`; C2:151-152,316). Bằng chứng ở #43.
- Sửa: "C-1 so hai thang điểm với một ngưỡng (`C-1/…/retriever.py:92-96,141`). APP vá bằng sigmoid nhưng lại nới ngưỡng khi kết quả rỗng (`APP/…:134-137`)."

**C5. A và B mâu thuẫn về "đã hiểu" và về sáu nhịp.**
- A:29-32 định nghĩa ĐÃ HIỂU bằng: (a) `kiem` ký ĐẠT, (b) có phép phá, (c) giảng lại 3 bậc.
- B:243-246 định nghĩa bằng 3 điều khác, lấy từ oh/12, và còn diễn sai nguồn (xem #72).
- A:39-45 vẫn dùng "sáu nhịp phỏng theo O1" làm quy trình chạy, trong khi B:236 bảo dùng "sáu nhịp gốc, không đảo thứ tự".
- Sửa: chọn một định nghĩa và một quy trình. A §A chỉ trỏ sang B (hoặc ngược lại). Sửa B:243 theo đúng oh/12:292-293.

**C6. A có tên hãng/model, trái luật an toàn.**
- Lệnh: `grep -n -i -E 'gemini|chatgpt|…' A B` → A:11 "bản ghi Gemini", "tóm tắt ChatGPT"; A:262 "tóm tắt ChatGPT"; A:518 "bản ghi Gemini".
- B đã viết đúng: "bản ghi do model làm", "tóm tắt chatbot".
- Sửa A theo cách của B.

**C7. `[ĐO]` / "đã đo" / "đã kiểm bằng lệnh" gắn cho thứ chưa đo.** Theo chú giải A:14, `[ĐO]` = số từ lệnh đã chạy.
- A:157 "Bẫy đã đo (B1)… `[ĐO]`":
  - B1:286 chỉ đọc mã và còn đề nghị cách kiểm (dựng httptest chậm 61 s), tức chưa đo;
  - A còn bỏ sót chuyện thử lại, nên con số chờ sai (#12).
  - Sửa: "`[ĐỌC]` … mỗi lần gửi bị cắt ở 60 s, thử lại tối đa 2 lần (≈ 3×60 s + backoff) rồi mới lùi; chưa đo".
- A:240: hook fail-open `[ĐO]`, trong khi C3:238 ghi `[ĐỌC]`.
- A:436: số §10.2b gắn `[ĐO]` như số mình đo. Đây là số của repo, chạy 24/10, chưa chạy lại (qit/07:8 gắn `[ĐO-THỬ]`). Sửa thành "`[ĐO của repo, chưa chạy lại]`".
- B:45, tiêu đề "đã kiểm bằng lệnh": pgvector lấy từ README, temperature 0 lấy từ blog ngoài, hook là `[ĐỌC]`, cặp Faithfulness/Hit chưa phân xử (#50). Sửa thành "đã thấy trong mã / nguồn (xem nhãn từng ý)".

---

## 3. Lỗi nhỏ

1. A:445: "NO_JEV_NOW (ADR-0010)" sai (#57). Nguồn thật là `notes/eais/z-luannt-eais-jev-audit-2410.md:20`. ADR-0010 có trước thí nghiệm và không nhắc Jev.
2. A:272: `toolcall_repair.go:21-48` thuộc `dew/internal/agent/`, không thuộc fantasy (#33).
3. A:312: `semantic.go:35` nói **bộ lọc** chạy trước, không nói "từ khoá chạy trước" (#41).
4. A:361: ngữ cảnh vàng chỉ được dùng khi response thiếu `contexts` (`or`, `eval_ragas.py:293`). Phần "NaN kẹp thành 1.0" chưa có dòng gốc (A4:84 không có ✔).
5. A:148: app không dùng `messages.go` (B1:93: chỉ gọi `NewRewriter/NewAnswerer/NewEmbedder/NewReranker`).
6. A:631: 6,5 giờ là cả Tuần 1 (Buổi 0–5, gồm cả L1.1 phần 1), không chỉ Buổi 0 → L0.2 (O1:374-383).
7. A:478: "case study ở tệp 3 §14" không tra được. Cần đường dẫn đầy đủ (O2:3 cho biết T3 = `notes/eais/z-luannt-eais-audit-roadmap-tich-hop-0511.md`).
8. A:550 và B:159: "Hai bên hiểu bài toán giống nhau chưa?" bị gán cho TD. Nguồn lt/07:14 ghi "💡 câu do người ghi đặt".
9. B:61: nhãn 💡 cho oh/12:92. Nguồn dẫn qit/14:84 (BG) và LUONG:24 ghi 🎬 ("vòng quay lại là lời ông nói").
10. B:202: "Căng với chuyện overfit của QIT" không có trong lt/06 (`LW lt/06 | grep -i overfit` → 0). Cần gắn 💡.
11. B:185-191 "QIT build dự án thế nào" trộn 🎙/📝/💡 mà không gắn nhãn. Ví dụ "con số phải ra từ truy vấn" là 💡 ở qit/02:34 và 📝 ở qit/04:43-46.
12. B:256 diễn sai oh/12:104: nguồn nói "AI không soạn hộ Bước 1–4", không phải "phần hiểu gì".
13. B:240 diễn lệch nhịp ④: nguồn là "④ cơ chế tầng dưới (trang 8 KB, fsync, khoá…)" (hoc-cung-toi:27-28), không phải "chấm bằng path:line".
14. B:253: "≤ 15 dòng" bỏ mất nhãn [GIẢ ĐỊNH] của oh/12:185.
15. Phiếu trỏ sang đáp án không có:
    - B:145 trỏ (5.1), nhưng A 5.1 không có ý "agent biết khi bị chấm";
    - B:153 "làm chậm hay làm chết" trỏ (6.1), A 6.1 không trả lời thẳng;
    - B:155 "Ai ký độ chính xác?" trỏ (6.4), nhưng A 6.4 là đa tenant.
16. B:29 nói "8 bước … khung anh mang về; grep 0", trong khi LUONG:24 có "🎬 Tám bước là slide của Quân IT". Cần nói rõ: chỉ "8 bước **của anh**" mới là của anh.
17. B:20 viết "đọc trọn 117/117 tệp" mà thiếu chữ "không-test". A:648 thừa nhận thân 1.320 hàm test mới chỉ lướt tên.
18. A:237 "dew không người trực = tự duyệt tất cả" bỏ ngoại lệ: khi Unattended, ghi ra ngoài thư mục bị từ chối cứng (`permission.go:205-212`; C3:219 có nêu).
19. `[SUY RA]` A:320: thiếu `iterative_scan` của pgvector (C1 §5 mục 3 đã đề nghị). Người học Postgres sẽ tưởng không có cách giảm hiện tượng thiếu hàng.
20. `[SUY RA]` A:472: arXiv 2404.13076 đo model ưu ái **bài của chính nó**; "của cùng họ" là mở rộng, nên ghi `[SUY RA]`.
21. `[SUY RA]` A:256: "giết kết nối **sau** COMMIT" nên đổi thành "sau khi gửi COMMIT, trước khi nhận trả lời" (pgticket.go:14-23). Nếu COMMIT đã được xác nhận thì không phải UNKNOWN.
22. A:11-12: nhãn 📝 bị khai hai lần. A:35: "khác ở 3/6 nhịp", nhưng đếm theo vị trí thì 4/6 nhịp mang tên khác.

---

## 4. Các mục kiểm khác (lệnh đã chạy)

**Mục 2, nhãn nguồn.** Đã chạy LWG cho 19 câu trích của A/B và đọc nhãn ở đầu mục chứa câu (qit/00, qit/02:4, qit/03:19-45, qit/04 các tiêu đề, qit/05-06-08-11 phần đầu, qit/14:1-12, lt/00, lt/07:1-40, LUONG:20-40).
- Mọi câu 🎙 trong A đều có thật và mang 🎙 ở nguồn.
- Các lỗi nhãn: C2, lỗi nhỏ 8–11.
- Các khung "Goal-first / 8 bước / 5 năng lực / 4 ô" **không** bị gán cho QIT, LT hay TD (B:29 tự cảnh báo).
- Kết quả vòng grep (lw = learning-with, oh = omnihub):

| Cụm | lw | oh |
|---|---|---|
| Goal-first | 0 | 0 |
| Evidence-driven | 0 | 0 |
| AI-native | 0 | 0 |
| Known known | 0 | 0 |
| 5 năng lực | 0 | 0 |
| Verification-Driven | 0 | 0 |
| Problem-first | 3 | 0 |
| Engineering Mindset | 1 | 0 |
| First principles | 0 | 1 |

**Mục 5, an toàn.** `grep -n -i -E 'openai|anthropic|gemini|chatgpt|gpt|mistral|z\.ai|qwen|llama|vllm|cohere|sonnet|opus|zalo|https?://|sk-|api_key|\.com|\.io'` trên A và B.
- Chỉ ra Gemini/ChatGPT (C6) và `modelcontextprotocol.io` (trang spec, chấp nhận được).
- Không có khoá, không có endpoint API, không có tên khách. A:623 nói về "case khách" nhưng không nêu tên.

---

## 5. Không kiểm được

- Nguồn ngoài trong R1: 80/1.000 ở temperature 0; 53,8/56,1 % lost-in-the-middle; RRF "near-optimal"; Contextual Retrieval −67 %; arXiv 2404.13076; README pgvector. Tôi chỉ mở lại trang versioning của MCP.
- Phần w-prov chưa commit: `TypedClaims`, `/v1/evidence` không có vết (B4:166,172). Chỉ thấy được 600 s ở `eais-wt/wp-a`.
- Mười lỗi ragbot (trừ `eval_ragas.py:293`); NaN→1.0.
- Các ý C4: số thùng ECE 10 so với 15; "nhóm < 10 mẫu, ngưỡng 0"; Kev, CLM.
- Số md/dòng của B:288 tại giờ đo; thân 1.320 hàm test; video gốc (🎙 mới chỉ đối chiếu learning-with); ô "Known knowns" về người học (B:42).

---

## Tệp cần sửa
- /home/luannt/application/notes/lo-luyen/02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md (C1, C2, C5, C7, lỗi nhỏ 8–17)
- /home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md (C3, C4, C5, C6, C7, lỗi nhỏ 1–7, 18–22)
- Đối chiếu khi sửa: /home/luannt/application/notes/lo-luyen/bao-cao-agent/C1-answer-chunking-100.md, C2-c1-adapchunk-100.md, B1-loi-duong-hoi-100.md

Phần chưa làm: không mở lại nguồn ngoài của R1 (trừ spec MCP), không đọc thân test, không đối chiếu video gốc. Rủi ro: còn có thể sót thêm lỗi nhãn ở những câu không nằm trong mẫu.

---
## Vòng 2 (soát lại sau khi sửa) — KET-LUAN: KHONG-DAT, còn đúng 1 lỗi chặn
- **Đã sửa đúng nguồn:** C1–C5, C7; 21/22 lỗi nhỏ cũ.
- **Lỗi chặn còn lại:** B:78 còn tên một chatbot thương mại.
- **Lỗi nhỏ còn lại:**
  - 4 câu hỏi hơi dẫn tới đáp án;
  - A:466 và A:489 còn nhãn "đã đo";
  - T7.1 dẫn qit/07:100 (đúng ra :59);
  - "nâng độ khó" chưa có nguồn;
  - Buổi 0 lệch O1 (45 phút).
- **Điều phối đã sửa cả 1 lỗi chặn và 5 lỗi nhỏ, kiểm bằng lệnh:**
  - grep tên hãng = 0;
  - `hoc-cung-toi:78`;
  - O1 §4.2.
- **Lần sửa này CHƯA có vòng soát thứ 3.**
