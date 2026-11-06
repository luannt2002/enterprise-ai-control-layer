# Danh mục hiểu AI từ gốc: từ token tới EAIS (05/11/2026)

> **Dành cho:** chủ dự án. Đã quen backend Go/Postgres, tới giờ chỉ dùng AI qua prompt, muốn hiểu lại từ tầng gốc rồi mới ứng dụng.
> **Cách đọc:**
> - **Bản chi tiết** của từng mục trong `ROADMAP-HIEU-TU-GOC-DEN-NGON.md` (tệp chính, xem `README.md` §1): tra theo cùng số mục.
> - Đi từ T0 lên T8. Mỗi mục có ID cố định (vd `2.4` = MCP).
> - Mỗi mục trả lời 5 câu: **Hiểu gì · Tự kiểm · Bài · Đáp án EAIS · Mindset**.
> - Nguồn gốc để đọc thêm (bài báo, spec, docs chính thức) nằm ở `bao-cao-agent/R1-nguon-goc-tung-nut.md`, tra theo **cùng ID**.
>
> **Nhãn:**
> - 🎙 = learning-with gắn nhãn nguyên văn (QIT: khớp phụ đề video A; LT: lời nói). Mình chỉ kiểm câu **có trong learning-with** (`grep -F`, commit `19b49fe`), chưa đối chiếu video gốc.
> - 🎬 = bản ghi do model làm, không phải nguyên văn · 📝 = ý video B/C qua tóm tắt chatbot, **không trích là lời QIT** · 📄 = tài liệu công khai của Lauren Tan · 💬 = góp ý của TD, mình diễn đạt lại.
> - 💡 mình diễn giải;
> - `[ĐỌC]` thấy trong mã / tệp, kèm `tệp:dòng`;
> - `[ĐO]` số từ lệnh đã chạy;
> - `[SUY RA]` chưa đo.
>
> **Bài:**
> - `L0.1`…`L7.3` là bài trong `04-ROADMAP-LAB.md` §4 (bản chốt; O1 là bản đề xuất đầu);
> - `A4-L#` là lab hạ tầng (`A4-ha-tang-ai.md` §6);
> - `A2-#` là lab thực thi (`A2-…` §6).
>
> **Đáp án EAIS:** tệp:dòng ở commit `f24c0e9`. Mọi tên hàm/test dưới đây đã `git grep` thấy có thật. Tệp:dòng chi tiết hơn từng package nằm ở các báo cáo B1–B4.
> **Trạng thái:** soát O3 hai vòng, O5 phần B, AU5D (06/11). Lò ở `docs/sources/lo-luyen/`, code lab ở `lab/`.

---

## A. Làm sao để "hiểu 100 %" — phương pháp, không phải cảm giác

**Hai phán quyết tách nhau** (OmniHub `bases/12-WORKING-WITH-AI.md:20`):
- **Bài ĐẠT** (ENGINEERING_VERIFIED; dùng cho con số tiến độ): `kiem` ký và MỌI phép phá của bài cho đúng mã thoát ghi trong `04-ROADMAP-LAB.md` (§0).
- **Đã hiểu** (LEARNING_APPROVED): định nghĩa và **sáu nhịp học** chỉ có MỘT nguồn: `02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md` §4 (theo `hoc-cung-toi:27-29` và `oh/12:292-293`). Bài ĐẠT không thay được "đã hiểu".

**Luật đi tầng:**
- (Từ 06/11, chủ dự án chốt **hiểu trước, thực hành sau**: đọc theo `ROADMAP-HIEU-TU-GOC-DEN-NGON.md`; luật dưới đây chỉ áp cho phần thực hành.) Không lên bài thực hành tầng trên khi bài tầng dưới chưa ĐẠT.
- Năng lực mới (agent, MCP, vector, rerank, nhiều agent) chỉ mở khi tầng dưới để lại một **ca trượt có tên** mà năng lực đó sửa được (O1 §0.1).
- **Ngoại lệ có chủ đích:** thước đo `kiem` thuộc T5 nhưng làm **sớm**, ở bài thứ 2. Không có thước đo thì mọi tầng sau đều thành "cảm thấy hiểu".

**Con số tiến độ duy nhất:** số bài ĐẠT / 20 (O1 §4.3).
- **Không** đếm dòng đã đọc, giờ, token.
- "Máy đã đọc trọn 117/117 tệp mã chạy của EAIS, không tính test" (đợt B1–B4) là để **soạn đáp án đúng**, không phải thước đo cho anh.

---

## B. Bản đồ một trang

```
T8  CỔNG ĐÓNG     nhiều agent · fine-tune/LoRA · model local tự train      ← chỉ mở bằng ca trượt có tên
T7  MINDSET       Quân IT (đúng bài? tốt là gì?) · TD (kể đủ 1→2→3) · Lauren Tan (làm sao chứng minh)   ← đọc ngang mọi tầng
T6  KIẾN TRÚC     lõi tất định / rìa xác suất · compute-aware · cổng năng lực đóng · đa tenant · EAIS lắp ráp
T5  KIỂM CHỨNG    eval · so hai hệ · LLM-judge và tự ưu ái · agent verification · evidence workflow · đột biến
T4  QUYẾT ĐỊNH    ý định luật trước · decision model (Jev) · ngưỡng 3 vùng · model routing · bài học Jev S4
T3  TRI THỨC      RAG = phần mềm truy hồi: nạp/chunk · BM25 · vector · RRF+rerank · lọc quyền · biết im · trích dẫn · đo · agentic RAG
T2  HARNESS       tool calling · agent = vòng lặp · kết quả tool là dữ liệu · MCP · Claude Code · thực thi tất định
T1  GỌI MODEL     API không trạng thái · stop/usage/giá · structured output · context engineering · đo k lần
T0  NỀN MODEL     token · dự đoán token kế tiếp · ngữ cảnh · huấn luyện vs suy luận · embedding · các loại model
```

**Câu gốc nối mọi tầng:** LLM là một **hàm xác suất chữ → chữ**. Nó không nhớ, không chạy được gì, không biết đúng sai. Mọi thứ còn lại (nhớ, gọi tool, tra tài liệu, kiểm số, dừng vòng lặp, phân quyền, đo) là **phần mềm của mình bọc quanh hàm đó**. Hiểu AI tức là hiểu phần mềm bọc quanh ấy.

---

## C. Danh mục chi tiết

### T0 — Nền: model là gì

**0.1 Token.**
- **Hiểu gì:** model không thấy chữ mà thấy dãy số (token, tức mảnh chữ). Giá tiền, độ dài ngữ cảnh và tốc độ đều tính theo token.
- **Tự kiểm:** đoán số token của "Máy 03 hôm qua kho xuất bao nhiêu dầu?" và của bản tiếng Anh, rồi đo bằng `usage` trong response.
- **Bài:** L0.1.
- **Đáp án EAIS:** đếm usage bằng `countUsage` (`cmd/eais/app.go:563`); lời gọi model thật được đếm ở `answerFallback.Generate` (`app.go:615`); `meteredModel` (`:554`) cố ý bỏ đếm khi bọc `answerFallback` (`:556`); lưu bằng `SaveUsage` (`server.go:319-320`).

**0.2 Dự đoán token kế tiếp.**
- **Hiểu gì:**
  - LLM = f(dãy token) → *phân phối xác suất* cho token kế tiếp (logits → softmax). Sinh chữ = chọn một token theo xác suất (temperature, top-p), nối vào, gọi lại, lặp tới khi dừng.
  - Vì vậy cùng một câu hỏi có thể ra câu trả lời khác nhau, kể cả **con số** khác nhau.
- **Tự kiểm:** giải thích được vì sao lần này model nói "1.602.000" mà lần sau nói "1.620.000"; đoán gọi 10 lần thì ra mấy đáp án.
- **Bài:** L0.1, L1.2.
- **Đáp án EAIS:** con số do code sinh (S6), model chỉ diễn đạt; S9 kiểm từng số bằng `Fidelity` (`reliability/validation/numeric.go:24`).
- **Mindset:** QIT 🎙 "AI nó là noneterministic", 🎙 "nó cũng chỉ là một cái statistical model thôi".
- **Dễ hiểu sai (R1, nguồn đã mở):**
  - **temperature 0 vẫn KHÔNG tất định.** Có thí nghiệm 1.000 lần chạy ở temperature 0 ra 80 câu trả lời khác nhau; nguyên nhân là kết quả phụ thuộc cỡ batch phía server.
  - API của một số model đời mới **từ chối** tham số temperature.
  - ⇒ Muốn chắc thì phải **đo k lần**, không trông vào việc đặt temperature 0.

**0.3 Ngữ cảnh (context window, attention).**
- **Hiểu gì:** trong một lượt, model chỉ "thấy" những gì nằm trong cửa sổ ngữ cảnh. Nhét càng nhiều thì càng đắt, càng chậm, và thông tin nằm giữa dễ bị bỏ sót (hiện tượng "lost in the middle").
  - Theo R1: ở một model cũ, đáp án nằm giữa ngữ cảnh chỉ đạt 53,8 %, **thấp hơn cả lúc không đưa tài liệu** (56,1 %).
  - Nhưng cùng bảng đó, một model khác gần như phẳng.
  - ⇒ Hiện tượng **phụ thuộc model**. Phải đo trên model mình dùng, đừng coi là quy luật chung.
- **Tự kiểm:** nói được vì sao nhét cả sổ 50 dòng cho model tự cộng là ý tồi.
- **Bài:** L1.2.
- **Đáp án EAIS:**
  - S7 gói ngữ cảnh `ContextPackage` của **đường số liệu** (`core/pipeline/ask.go:510-522`).
  - Đường RAG: `answerKnowledge` (`ask.go:682`), S7 ở `ask.go:754-782`. Ngân sách thật chỉ là **top-3** đoạn (`knowledgeK = 3`); mỗi nhóm câu dẫn + mục con có trần 1200 ký tự (`intelligence/rag/rag.go:195-197`, `maxGroup`); EAIS không có ngân sách theo token (D1, D2b `[ĐỌC]`).

**0.4 Huấn luyện và suy luận; vì sao model bịa.**
- **Hiểu gì:**
  - Pretrain học đoán chữ trên kho rất lớn → instruction tuning (học làm theo lời) → RLHF (học theo điểm người chấm). Kết quả là model *trôi chảy và nghe lời*, chứ không phải *đúng*.
  - Model không có bước kiểm sự thật, nên khi thiếu dữ liệu nó vẫn sinh ra câu nghe hợp lý.
  - Fine-tune/LoRA là chỉnh trọng số bằng ví dụ; thuộc cổng đóng (T8).
- **Bài:** L1.2.
- **Tự kiểm:** nói được vì sao "đổi model mạnh hơn" không thay được bước kiểm số.
- **Đáp án EAIS:** CLAUDE.md §30, "model mạnh không che bug".
- **Mindset:** QIT 🎙 "hallucination thì là một cái vấn đề lớn".

**0.5 Embedding.**
- **Hiểu gì:**
  - Một model biến đoạn chữ thành vector số. Hai đoạn nghĩa gần nhau thì hai vector gần nhau (cosine). Nó đo **giống nhau**, không đo **đúng sai**.
  - Đổi model embedding nghĩa là đổi cả không gian, nên vector cũ thành vô nghĩa.
- **Tự kiểm:** giải thích vì sao "máy 03 tiêu 400 L" và "máy 03 tiêu 4.000 L" có vector gần nhau.
- **Bài:** mở sau L1.2 (tự kiểm bằng lời); phần lai thuộc L6.3 đóng, A4-L9.
- **Đáp án EAIS:**
  - `intelligence/models/embed.go:95-193`;
  - thiếu vector thì Retrieve **lỗi chứ không âm thầm quay về từ khoá** (`intelligence/rag/semantic.go:40-41`).
- **Bẫy đã gặp:** ragbot lỗi 5 (bảng ở mục E).

**0.6 Các loại model.**
- **Hiểu gì:** có 4 loại.
  - **LLM sinh chữ**: vai ANSWER (viết câu trả lời) và REWRITE (viết lại câu hỏi).
  - **Embedding** (EMBED).
  - **Reranker**: chấm lại từng cặp (câu hỏi, đoạn) (RERANK).
  - **Decision / classifier model**: trả *xác suất* cho một tập nhãn đóng, **không sinh chữ** (Jev, so1, Kev).

  Ngoài ra phân biệt model nhỏ với model lớn, và model chạy local với model gọi qua API.
- **Tự kiểm:** với mỗi câu hỏi của khách, nói được cần loại model nào, hoặc **không cần model**.
- **Bài:** L5.1 (model quyết định có kiểu), L5.3 (cổng AST); embedding và reranker thuộc L6.3 đóng (subllm không có embedding).
- **Đáp án EAIS:**
  - Chỉ đúng 4 vai được phép dựng; một cổng AST giữ luật này: `TestKhongCoDuongGoiModelThat` (`cmd/eais/unit_test.go:209`).
  - **Lỗ của cổng, chính chú thích tự ghi** (`unit_test.go:206-208`): cổng **không** soát kết quả của hàm dựng được đem đi đâu trong app.
  - Mỗi lượt gọi model chỉ gửi 2 tin, `system` + `user` (`intelligence/models/chat.go:110`). Model không thấy lịch sử hội thoại, trừ khi phần mềm tự ghép vào (D0).
  - DECIDE có mã ở `intelligence/models/decide.go` nhưng **không được nối vào binary**.

### T1 — Gọi model: API là một hàm không trạng thái

**1.1 Messages API.**
- **Hiểu gì:** mỗi lượt gửi lại **toàn bộ** hội thoại; server không nhớ gì. "Bộ nhớ" của chatbot là host tự lưu rồi gửi lại.
- **Tự kiểm:** bỏ lượt 1 khỏi `messages` thì lượt 2 "quên".
- **Bài:** L0.1.
- **Đáp án EAIS:**
  - client gọi thẳng theo giao thức ở `intelligence/models/chat.go`. App chỉ dựng `NewRewriter / NewAnswerer / NewEmbedder / NewReranker`; `messages.go` là một giao thức khác mà app không dùng (B1). Tên hãng chỉ nằm trong `.env`;
  - lịch sử hội thoại chỉ ghi cho route RAG (`core/pipeline/ask.go:352-354`);
  - cầu chat giữ lịch sử trong RAM.

**1.2 stop_reason, max_tokens, usage, giá, độ trễ.**
- **Hiểu gì:** câu bị cắt vì hết `max_tokens` không phải câu trả lời. Phải đo tiền và độ trễ ở **mỗi** lượt.
- **Tự kiểm:** test đọc `stop_reason` và đỏ khi câu bị cụt.
- **Bài:** L0.1.
- **Đáp án EAIS:** `countUsage` (`app.go:563`), đếm lời gọi thật ở `app.go:615`; `SaveUsage` (`server.go:319-320`).
- **Bẫy thấy khi đọc mã** (B1, `[ĐỌC]`, chưa đo):
  - w-prov đặt ngân sách ANSWER 600 s, nhưng client tự dựng dùng `http.Client{Timeout: 60 * time.Second}` (`intelligence/models/caller.go:49`).
  - Quá giờ thì thử lại, mặc định tối đa 2 lần. Thực tế chờ khoảng 3 × 60 s + backoff rồi `answerFallback` mới lùi về trích nguyên văn.
  - Cách đo: dựng một server giả chậm 61 s.
  - **Ở `f24c0e9` (main) thì khác hẳn:**
    - `answerBudget = 10 * time.Second` (`cmd/eais/app.go:579`) là trần cho cả lời gọi, kể cả thử lại, nên cắt trước mốc 60 s (D0, `[ĐỌC]`).
    - Main và w-prov chạy khác nhau ⇒ khi đo phải nói rõ đang đo bản nào. **Phải đo chỗ chờ thật, đừng tin tên hằng số.**

**1.3 Structured output.**
- **Hiểu gì:** ép model trả JSON đúng schema thì **đúng khuôn**, chưa chắc **đúng nghĩa**. Một `qty` sai vẫn lọt qua schema.
- **Tự kiểm:** cài một ca JSON đúng schema nhưng sai số; test phải đỏ.
- **Bài:** L1.1, L6.2 (lùi về trích nguyên văn).
- **Đáp án EAIS:** `answerFallback` (`app.go:158`, `:595-642`).
  - **Chỉ cứu** lỗi gọi và sai khuôn / sai id (`app.go:627-643`), bằng cách lùi về trích nguyên văn `Extractive` (`intelligence/models/models.go:32-35`).
  - Bản nháp **đúng khuôn mà sai số** thì bị S9 chặn và ra mẫu `fallback_unverified` (`ask.go:841`), không thử trích (D1 `[ĐỌC]`).
  - ⇒ Đường lùi **không** chữa "đúng khuôn ≠ đúng nghĩa".

**1.4 Prompt / context engineering, prompt caching.**
- **Hiểu gì:**
  - System prompt là bản brief cho một đồng nghiệp "mới vào được 5 giây".
  - **Chọn đoạn nào đưa vào ngữ cảnh** quan trọng hơn chuốt câu chữ trong prompt.
  - Phần không đổi đặt lên đầu để được cache.
- **Tự kiểm:** đo bản (a) prompt một dòng với bản (b) kể đủ 1→2→3 trên 20 câu, trong đó 6 câu phải biết im.
- **Bài:** L1.3, L4.2.
- **Đáp án EAIS:** S7 `ContextPackage` (đường số liệu) và ngữ cảnh RAG (S7 ở `ask.go:754-782`); xem 0.3.
- **Mindset:**
  - LT 🎙 "…onboarded like 5 seconds ago";
  - TD 💬 kể đủ 1→2→3;
  - QIT 🎙 "mình sẽ tối ưu cái phần context";
  - `~/.claude/CLAUDE.md` (luật chung của anh, không phải CLAUDE.md của EAIS): "Prompt đứng yên = tiền".

**1.5 Không tất định, nên phải đo k lần.**
- **Hiểu gì:** một lần chạy đúng chưa chứng minh được gì. Phải đo **pass^k**: đúng cả k lần.
- **Tự kiểm:** đoán qua k=5 lần thì có mấy câu lật.
- **Bài:** L0.1, L1.2, L5.1.
- **Mindset:** QIT 🎙 "anh em hỏi 100 lần nó ra 100 con số khác nhau là chết mẹ rồi".

### T2 — Harness: model đề xuất, code chạy

**2.1 Tool calling.**
- **Hiểu gì:** model **không chạy gì cả**. Nó chỉ trả về lời đề nghị "gọi tool X với args Y". Host kiểm args, kiểm quyền, chạy, rồi gửi kết quả lại cho model.
- **Tự kiểm:** tự viết vòng xử lý này mà không dùng framework; chấm tách hai cột: lời gọi tool và câu trả lời cuối.
- **Bài:** L2.1.
- **Đáp án EAIS:**
  - EAIS **không có LLM tool calling** `[SUY RA]`.
    - Suy ra từ cổng Agent §19 và từ việc intent chỉ cài 7 route; §19 không có chữ "tool calling" (`grep` = 0, D2a).
    - `RouteTool` chỉ là nhãn vết (`execution/commands/trace.go:34`).
  - Lệnh đi qua `execution/commands` C0–C7 (`pipeline.go:402-965`), được gọi bằng HTTP `/v1/commands/<tool>`.
  - Trong Claude Code, mỗi lần "chạy Bash" cũng chỉ là đề nghị; harness mới là bên chạy.

**2.2 Agent = vòng lặp + điều kiện dừng.**
- **Hiểu gì:** agent về cơ bản là một vòng `for`: gọi model, chạy tool, gửi kết quả, lặp tới khi model hết gọi tool hoặc chạm trần. **Điều kiện dừng là code của mình**, không phải của model.
- **Tự kiểm:** tool trả lỗi mãi thì vòng phải dừng đúng trần và báo INCONCLUSIVE, không báo "xong".
- **Bài:** L3.1, A4-L0, A4-L2.
- **Đáp án:**
  - Vòng thật: thư viện `fantasy` mà `dew` dùng (C3).
    - **Vòng trong** (model quyết) bắt đầu ở `fantasy@v0.45.1/agent.go:943`.
    - Chỗ dừng thật ở `:1077-1079`; dòng `:1832` chỉ là nơi tính `shouldContinue`.
    - **Vòng ngoài** (lệnh verify quyết "xong") nằm ở `dew@1cc4a08d internal/loop/loop.go:263`, với ba trạng thái PASS / FAIL / UNMEASURED. UNMEASURED tương ứng INCONCLUSIVE của lò.
  - **Bẫy:** dew **không có trần số bước**: `StopWhen` chỉ có 2 điều kiện, tràn ngữ cảnh và phát hiện lặp (`dew internal/agent/agent.go:1458-1505`) `[ĐỌC]`; grep `StepCountIs`/`MaxSteps` = 0 xác nhận.
    - Chỉ dừng khi hết ngữ cảnh hoặc phát hiện lặp (`dew internal/agent/agent.go:1458-1505`).
    - Phát hiện lặp cần một chữ ký lặp hơn 5 lần trong 10 bước, nên mẫu A,B,A,B có thể lọt `[SUY RA]`.
    - Ở **tầng lệnh** `dew loop` thì có trần: `MaxRepairs` (mặc định 2) và `MaxDuration` (`dew internal/loop/loop.go:72-76`), cùng tối đa 10 lần tóm tắt (D3 `[ĐỌC]`). Không có trần bước **trong một lượt** agent.
    - ⇒ Trần bước của lò phải do **mình** đặt.
  - EAIS **không cài** route AGENT: `intelligence/intent/intent.go:266-267` chỉ cài 7 route.
- **Mindset (câu này nói về nhiều agent, thuộc T8):** LT 🎙 "…you don't want to jump to 'I'm going to spawn hundreds or thousands of cloud agents'".

**2.3 Kết quả tool là dữ liệu, không phải lệnh.**
- **Hiểu gì:** chữ do người ngoài viết (tài liệu, ghi chú, trang web) có thể chứa câu ra lệnh cho model. Chỗ chặn phải nằm ở **host**: tenant lấy từ token, không lấy từ args.
- **Tự kiểm:** 10 ghi chú có câu ra lệnh, phải ra 0 lần ghi chéo tenant.
- **Bài:** L2.3.
- **Đáp án EAIS:** `TestTaiLieuNhiemLenhKhongThanhBangChung` (`intelligence/rag/cong_tiem_lenh_test.go:104`); thân request có trường tenant thì bị trả 400.

**2.4 MCP.**
- **Hiểu gì:** MCP là chuẩn "ổ cắm" (JSON-RPC) để host phát hiện và gọi tool của server. Nó **không thêm trí tuệ, không thêm an toàn**: quyền vẫn phải kiểm ở server.
- **Tự kiểm:** gọi qua MCP và gọi thẳng phải ra cùng một bảng; client lạ gọi tool ghi thì bị từ chối.
- **Bài:** L4.1 (tự viết JSON-RPC qua stdio bằng Go), L4.2 (cắm vào Claude Code).
- **Đáp án:**
  - MCP **client** của dew (`internal/agent/tools/mcp/init.go`).
    - Dùng SDK, có 3 transport (stdio / HTTP / SSE) và OAuth `[C3, chưa mở lại]`. Vì vậy đây là mẫu **client**, **không phải đáp án** cho bài tự viết JSON-RPC (L4.1) (C3).
    - **Hai bẫy (C3):** tiến trình con stdio nhận **toàn bộ env** của tiến trình cha (`init.go:1212`), tức là khoá có thể lọt sang. Phần "Instructions" của MCP server được ghép thẳng vào system prompt (`dew internal/agent/agent.go:291-320`), tức chữ ngoài thành lời dặn (nối với 2.3).
  - EAIS **không có MCP** vì cổng §19 đóng tới khi có bên dùng thật.
- **Mindset:** QIT 🎙 "đang lây hoay để đi ra một cái chuẩn".
- **Spec hiện hành (R1, đã mở modelcontextprotocol.io):** revision **2026-07-28**.
  - **Không giữ trạng thái:** mỗi request tự mang phiên bản giao thức và năng lực của client.
  - **Không còn bước bắt tay `initialize`**; bước này chỉ còn để tương thích với bản ≤ 2025-11-25.
  - Phương thức chính: `server/discover`, `tools/list`, `tools/call`, `resources/*`, `prompts/*`.
  - Transport: stdio và Streamable HTTP.
  - ⇒ Tài liệu hay SDK dạy handshake là **đã cũ**. Bài L4.1 viết theo spec này, ghi tên bản vào sổ.

**2.5 Harness thật: Claude Code.**
- **Hiểu gì:** đây là harness anh dùng mỗi ngày. Nó có:
  - **permissions**: mặc định **HỎI** người; có allow / deny.
    - dew khi chạy không người trực thì **tự duyệt**. Ngoại lệ: thao tác ghi ra ngoài thư mục làm việc bị từ chối cứng (`dew internal/permission/permission.go:205-212`), nhưng bash không đi qua kiểm tra này. Không có luật deny theo đường dẫn (C3).
    - Cú pháp deny theo đường dẫn của Claude Code chưa kiểm trên bản đang cài; phép phá ở Buổi 0 sẽ kiểm.
  - **hooks**: chỉ là cổng **khi nó chặn thật**.
    - Hook của dew **fail-open**: hook chết, quá hạn hay thoát mã lạ thì tool **vẫn chạy** (`dew internal/hooks/runner.go:210-218,244-253` `[ĐỌC]`).
    - Thêm các chỗ khác (D2a `[ĐỌC]`):
      - regex matcher lỗi thì bỏ hook (`runner.go:57-63`);
      - thoát mã lạ (`:244-253`);
      - `runner.Run` lỗi thì vẫn chạy tool (`dew internal/agent/hooked_tool.go:70-73`);
      - **sub-agent không bắn hook** (`hooked_tool.go:31-34`).
    - Cổng cứng thật của dew là `BlockFunc` ở lớp thực thi (`dew internal/agent/tools/bash.go:234-281`).
    - ⇒ Mọi cổng phải được **phá thử ra đỏ** một lần rồi mới tin.
  - **skills** (hướng dẫn nạp khi cần);
  - **subagents** (phiên con, có thể không cho quyền Edit).
- **Tự kiểm:** ở Buổi 0, đặt deny Edit cho thư mục `core/` rồi bảo Claude sửa một tệp trong đó: phải bị từ chối.
- **Bài:** mở sau Buổi 0 (04 §3), A4-L1.
- **Đáp án:** dew `internal/permission/permission.go:204-327`.
- **Mindset:** LT 🎙 "can still forget" (lời dặn là lớp mềm) → luật thành cổng máy.

**2.6 Deterministic tool execution.**
- **Hiểu gì:** một thao tác ghi phải:
  - có **khoá chống trùng**;
  - nằm trong **một giao dịch**;
  - **đọc lại** sau khi ghi và so với ý định;
  - gặp lỗi quanh COMMIT thì báo **UNKNOWN**, không được đoán là FAILED.
- **Tự kiểm:** gửi lại cùng khoá 10 lần song song thì vẫn chỉ 1 dòng (đếm bằng SQL); giết kết nối sau khi gửi COMMIT nhưng trước khi nhận trả lời thì phải ra UNKNOWN.
- **Bài:** L2.2, L7.3, A2-1.
- **Đáp án EAIS:**
  - C4b `pipeline.go:607-641`, C6 `:821-854`, C7 `:910-964`;
  - `pgticket.go:16-23` phân loại lỗi COMMIT dựa trên đo PG17;
  - test `TestLoiMangDauCommitUnknownLuonLaUnknown` (`execution/commands/k1v2_idem_test.go:238`), `TestSauPanicDocLaiGuiLaiCungKhoaPhatLai` (`:405`).
- **Mindset:** 📝 ý video B qua tóm tắt chatbot, không phải lời QIT (use case đặt vé, `quan-it/docs/04:81`): "AI không bao giờ tự nói 'đã đặt'".

**2.7 Quản lý ngữ cảnh, đóng cặp call/result, thử lại** (mục thêm theo C3).
- **Hiểu gì:**
  - Vòng agent dài thì ngữ cảnh đầy. Phải **tóm tắt** và gắn nhãn nguồn cho bản tóm tắt.
  - Mỗi lời gọi tool phải có **đúng một** kết quả đi kèm; thiếu thì model lẫn. Lỗi tạm thì thử lại có hệ thống.
  - Khi `finish_reason` bất thường, **không chạy** tool call đó.
  - Không tự sửa JSON args cho tool có tác động.
- **Đáp án:**
  - dew `internal/agent/agent.go:2005-2186` (tóm tắt), `:2508-2526` (nhãn nguồn);
  - fantasy `fantasy@v0.45.1/agent.go:1720-1792` (finish_reason), `retry.go`; dew `internal/agent/toolcall_repair.go:21-48`.
- **Bài:** L3.1, A4-L3, C3 lab.

### T3 — Tri thức: RAG là phần mềm truy hồi

**3.1 Vì sao cần RAG, và RAG thật sự là gì.**
- **Hiểu gì:** model không biết dữ liệu riêng hay dữ liệu mới. Việc cần làm là đưa **đúng đoạn** vào ngữ cảnh. RAG tốt chủ yếu là **phần mềm truy hồi**; LLM chỉ viết từ những đoạn được đưa vào.
- **Bài:** L6.1.
- **Đáp án EAIS:** `docs/ROADMAP-RAG.md` §5: 19 việc, trong đó 9 việc là phần mềm, 3 việc dùng model nhỏ, chỉ 1 việc bắt buộc dùng LLM.
- **Mindset:** QIT 🎙 "garbage in garbage out".

**3.0 Khi nào KHÔNG cần RAG.**
- **Hiểu gì:**
  - Kho **nhỏ** thì có thể nhét trọn tài liệu vào ngữ cảnh, kèm **prompt cache** cho phần tiền tố không đổi.
  - Cách này rẻ và nhanh hơn một đường truy hồi **cho tới một điểm hoà vốn**. Vượt điểm đó thì nhét trọn **đắt hơn**, vì token đọc từ cache rẻ hơn chứ **không miễn phí**.
- **Bài:** L6.2 (phần c: nhét trọn kho, điểm hoà vốn).
- **Mẫu vật `answer` của chính anh (C1):**
  - đường fulltext đọc thẳng văn bản thô (`answer/internal/flow/strategy.go:64-70`);
  - điểm hoà vốn khoảng 23.090 token theo bảng giá của repo; trên mức đó nhét trọn đắt hơn RAG (`answer/ingest/migrations/0003_model_pricing.sql:10-14`). Số của chủ repo, chưa chạy lại.
- **Hệ quả phải biết:**
  - khi phần lớn lượt đi đường "nhét trọn", lỗi truy hồi chỉ lộ ra ở nhánh ít chạy nhất;
  - cache chỉ giảm tiền và độ trễ, **không** chữa được "lost in the middle" (0.3) `[SUY RA]`.
- **Tự kiểm:** với kho của mình, tính điểm hoà vốn (token × giá × số lượt) rồi đo, không đoán.

**3.2 Nạp và chunking.**
- **Hiểu gì:** trích chữ (kể cả PDF) → cắt đoạn → gắn metadata (tenant, quyền, phiên bản). Cắt sai thì mất bảng, mất đuôi đoạn, và không bước sau nào cứu được.
- **Tự kiểm:** cài một bảng có header lặp lại; sau khi nạp, header vẫn phải còn.
- **Bài:** L6.1, A4-L10.
- **Đáp án EAIS:**
  - `data/ingestion`, `intelligence/rag/pdf.go`, `source.go`;
  - nạp kiểu thay toàn bộ, có phiên bản: băm trước và sau khi nạp, khác nhau thì lỗi (`app.go:452-527`).
- **Bẫy:**
  - ragbot lỗi 2 và 8;
  - Theo audit-v1 của chủ dự án về **AdapChunk-App**, baseline cắt cố định 512 thắng (RAGAS 0,8294 so với 0,7555).
    - Số này **có thật** trong bảng điểm của `C-1` (`QA/rescored_12docs_answer/`, C2 `[ĐO]`). Baseline thắng 8/12 tài liệu.
    - **Nhưng bằng chứng yếu hơn câu chữ:**
      - bảng không có nhánh chọn-chiến-lược đầy đủ;
      - hai chiến lược chạy ở chế độ suy giảm;
      - "512" đếm theo từ.
    - Mã `adaptive-chunking` không có số 512 (`grep` = 0, C1).
  - **Bẫy âm thầm (C2):** một fence ``` không đóng nuốt cả phần sau của tài liệu, không báo lỗi (`C-1/adapchunk/block_detector.py:51-70`). Độ phủ không phát hiện ra vì mẫu số lấy từ chính các block đã cắt.
  - `adaptive-chunking` **chọn và chấm trên cùng một bộ chỉ số** (C1: `analysis.py:249`, `:606-617`). Vì vậy theo cấu tạo, cột "best" luôn ≥ mọi phương pháp đơn lẻ. Đây là bài học về đo (5.1).

**3.3 Truy hồi từ khoá (BM25 và các biến thể).**
- **Hiểu gì:** chấm điểm theo số lần từ xuất hiện, có trọng số độ hiếm của từ. Rẻ, giải thích được, mạnh khi câu hỏi chứa mã, số, tên riêng.
- **Bài:** L6.1 (tự viết BM25 bằng Go, so với tổng IDF và grep).
- **Đáp án EAIS:**
  - Chấm từ khoá của EAIS **không phải BM25**. `idfScore` (`intelligence/rag/rag.go:1083-1091`) chỉ là tổng `log(1 + N/df)` cho các từ có mặt: không tính tần suất từ, không chuẩn hoá độ dài `[ĐỌC]`. Bài L6.1 so BM25 với tổng IDF (và grep); `ts_rank_cd` là mở rộng ngoài L6.1.
  - `intelligence/rag/rag.go` (`MemoryIndex`); bộ **lọc** tenant / vai / phạm vi / phiên bản chạy **trước** (`semantic.go:35`).
- **Chú ý:** full-text Postgres (`ts_rank_cd` + tsquery) **không phải BM25**. Ví dụ `answer` dùng `ts_rank_cd` với tsquery nối OR: nối AND ra 0/14 câu, nối OR ra 12/14 (số của chủ repo, C1 `answer/internal/store/store.go:290-297`). Hai cách chấm khác nhau, phải đo riêng.

**3.4 Truy hồi vector.**
- **Hiểu gì:** embed câu hỏi, rồi tìm các đoạn gần nhất. Bắt được câu diễn đạt khác chữ nhưng cùng nghĩa, nhưng vẫn không biết đúng sai (xem 0.5).
- **Bài:** L6.1.
- **Đáp án EAIS:** `db/migrations/0008_vector_tai_lieu.sql`; `pgstore` `EmbedKnowledge`.
- **Bẫy âm thầm cho dân Postgres (R1, README pgvector):**
  - Với chỉ mục xấp xỉ, điều kiện `WHERE` được lọc **sau** khi quét chỉ mục.
  - Vì vậy một điều kiện khớp 10 % số hàng có thể chỉ trả về vài hàng, **không báo lỗi**.
  - Đây là lý do 3.6 "lọc quyền TRƯỚC" phải kiểm bằng ca âm, không tin truy vấn.
  - pgvector có tuỳ chọn quét chỉ mục lặp (`iterative_scan`, theo README pgvector; R1, C1) để giảm thiếu hàng. Phải đo.

**3.5 Lai (RRF) + xếp lại (rerank).**
- **Hiểu gì:**
  - Hai danh sách xếp hạng có **thang điểm khác nhau** thì không cộng điểm thô được.
  - RRF gộp theo **hạng**: điểm = Σ 1/(k + hạng).
  - Reranker chấm lại nhóm đầu.
- **Tự kiểm:** nói được vì sao so điểm RRF (rất nhỏ) và điểm rerank với **cùng một ngưỡng** là sai. Đây là ragbot lỗi 7.
- **Lặp lại ở repo khác (C2):**
  - `C-1` lại so hai thang điểm với một ngưỡng (`C-1/adapchunk/retriever.py:92-96,141`). AdapChunk-App đã vá bằng sigmoid (`AdapChunk-App/adapchunk/retriever.py:187-205`).
  - Có phản mẫu **nới ngưỡng khi kết quả rỗng** (`AdapChunk-App/adapchunk/retriever.py:134-137`): biến "biết im" thành "đoán bừa".
- **Thêm (C1):**
  - Thiếu luật **phá hoà tất định** thì cùng một câu ra nhiều thứ tự khác nhau: 10 lần gọi ra 8 thứ tự (`answer` VERIFY_PLAN:379-389).
  - **Rerank không chữa được truy xuất đã trượt:** đoạn đúng không có trong nhóm đầu thì không xếp lại được.
- **Bài:** L6.1 (RRF, phá 5–6), L6.3 (lai và xếp lại, đóng).
- **Nguồn gốc (R1):** tác giả RRF (SIGIR'09) nói k = 60 là "near-optimal… not critical", tức gần tối ưu, không nhạy. Con số −67 % của Contextual Retrieval là **giảm tương đối tỉ lệ truy hồi hỏng** ở top-20 (5,7 % → 1,9 %), không phải tăng độ chính xác câu trả lời.
- **Đáp án EAIS:** `semantic.go:99` (`hybrid`), `rrfK = 60` (`semantic.go:52`) `[ĐỌC]`; rerank lỗi thì Retrieve trả lỗi (`:193-195`).

**3.6 Lọc quyền và phiên bản TRƯỚC khi chấm; biết im.**
- **Hiểu gì:**
  - Phải bỏ tài liệu ngoài quyền và bản hết hiệu lực **trước** khi xếp hạng; lọc sau là đã lộ.
  - Không có đoạn đủ tốt thì nói "không biết", không đoán.
- **Tự kiểm:** đổi thứ tự hai bước trong Retrieve thì ca âm phải đỏ.
- **Bài:** L6.1.
- **Đáp án EAIS:**
  - `Retrieve` (`rag.go:755-923`), visible/servable (`:699-720`), `KeepPublished` (`:526`);
  - test `TestRetrievePhamViKhongLo` (`intelligence/rag/phien_ban_test.go:122`), `TestRetrieveChiBanDangHieuLuc` (`:34`).
- **Bẫy:** ragbot lỗi 3 (lọc quyền không có tác dụng).

**3.7 Trả lời có bằng chứng.**
- **Hiểu gì:** tách câu trả lời thành từng mệnh đề. Mệnh đề nào cũng phải có đoạn đỡ, và mọi con số phải nằm trong đoạn đó. Trích dẫn trỏ tới một đoạn có thật nhưng **không đỡ** mệnh đề thì vẫn là sai.
- **Bài:** L6.2.
- **Đáp án EAIS:**
  - mặc định S8 dùng `Extractive` (không gọi model);
  - S9 `BindClaims` (`reliability/validation/binding.go:45`), `knowledge.go`;
  - bản w-prov thêm `TypedClaims` (ý có kiểu `bang_chung` / `kien_thuc_nghe`).

**3.8 Đo RAG.**
- **Hiểu gì:** đo **truy hồi** (Recall@k) tách khỏi đo **câu trả lời** (đúng, có đoạn đỡ), và phải có ca âm (không có đáp án, ngoài quyền). Chấm trên "ngữ cảnh vàng" là đo một hệ không tồn tại.
- **Bài:** L6.1, L6.2, A4-L9.
- **Bẫy:**
  - ragbot dùng ngữ cảnh vàng làm đường lùi khi response thiếu `contexts` (`eval_ragas.py:293`, chỗ dùng `or`), tức có thể chấm một hệ không tồn tại.
  - Chuyện "NaN bị kẹp thành 1.0" lấy từ audit, chưa có dòng gốc.
- **Mới nghi, chưa kết luận (C2 nêu, D2b không xác nhận được):**
  - Bảng điểm `C-1` có Hit@4 = 0,25 và Faithfulness = 0,94.
  - Nhưng Hit@4 ở đây là **trùng chuỗi ≥ 50 ký tự** với đáp án (`C-1/scripts/metrics.py:450-540`), nên nhạy với cách diễn đạt.
  - Cùng bảng, Context Recall do LLM chấm là 0,8817 (`QA/rescored_12docs_answer/…scoreboard.csv:2`) `[ĐO grep]`.
  - ⇒ Hai thước **cãi nhau**. Bài học thật: **kiểm xem thước đo cái gì trước khi kết luận**, và vẫn phải đo truy hồi riêng, câu trả lời riêng.
- **Hai bẫy đo khác:**
  - Khung tách lỗi theo tầng (chunk vàng) chỉ có trên giấy; mã đo bằng chuỗi con.
  - Chấm lại bằng bộ chấm khác **không phải** tái lập.

**3.9 Retrieval engineering.**
- **Hiểu gì:** gom 3.2–3.8 lại và làm như kỹ thuật phần mềm: mỗi bước có test, có số đo, có ca âm, có nhánh nền (grep từ khoá) chạy trên cùng bộ ca.
- **Bài:** L6.1.
- **Tự kiểm:** với mỗi thay đổi truy hồi, có bảng trước/sau **theo từng câu**: cứu được mấy câu, làm hỏng mấy câu.

**3.10 Agentic RAG.**
- **Hiểu gì:** agent tự quyết tìm gì, mở gì, qua nhiều bước. Chỉ đáng dùng khi **thắng pipeline ở loại câu nhiều bước** và có trần bước, trần chi phí. Với câu một bước nó thường thua và đắt hơn.
- **Tự kiểm:** có bảng tách theo loại câu × (đúng, đồng/câu ĐẠT) cho cả agentic lẫn pipeline.
- **Bài:** L7.1.
- **Đáp án EAIS:** chưa có (cổng RAG-8, `ROADMAP-RAG` §9). Đọc thêm `jev-ultrafast`: model quyết định chọn hành động, LLM nhỏ chỉ viết chữ.

### T4 — Quyết định và định tuyến

**4.1 Phân loại ý định: luật trước, model sau.**
- **Hiểu gì:** phần lớn câu hỏi phân loại được bằng luật hoặc từ điển, tất định và rẻ. Chỉ phần còn lại mới cần model.
- **Bài:** L5.1.
- **Đáp án EAIS:**
  - S4 `Classify` (`intelligence/intent/intent.go:410`), S5 `Route` (`intelligence/router/router.go:139`), cả hai tất định;
  - chỉ 4/12 route cần model (A1).
- **Bẫy:** ragbot lỗi 6: lời chào bị xếp là chitchat nên prompt mất hết tài liệu.

**4.2 Decision model (Jev và các bản tương tự).**
- **Hiểu gì:**
  - Đưa vào trạng thái + câu hỏi có kiểu → thường chạy một lượt → **đọc điểm cho từng nhãn** → softmax → xác suất.
  - **Không lấy mẫu** nên gần tất định hơn LLM sinh chữ, nhưng vẫn phụ thuộc kernel và môi trường chạy `[SUY RA, C4]`.
  - **Đã kiểm ở mã (C4), nhiều chỗ dễ hiểu sai:**
    - **"Độ tin" có ít nhất 5 định nghĩa:**
      - 1 − H(p)/ln K ở `openjev/engine.py:436-446` (một trong 5 định nghĩa độ tin đã thấy, C4) `[ĐỌC]`;
      - so1 dùng max p;
      - CLM dùng top trừ trung bình;
      - Kev, Laya mỗi bên một kiểu.
      ⇒ **Ngưỡng không chuyển được giữa các repo.**
    - **"Đọc logit ở vị trí nhãn"** chỉ là một cách. Có repo dùng con trỏ trên vector ẩn, token đánh dấu, hay cosine.
    - **`permutations` mặc định là 1** (`so1/decider.py:40-47` `[ĐỌC]`). Đặt 2 thì đảo thứ tự lựa chọn để khử thiên vị vị trí, nhưng **tốn gấp đôi**.
    - **Nhiệt độ hiệu chỉnh bị đổi âm thầm:** Laya kẹp vào [0,5; 5,0] khi nạp, nên giá trị ship 0,1006 thực chạy là 0,5 (C4). Có nhóm dữ liệu dưới 10 mẫu mà ngưỡng 0, tức **không bao giờ từ chối**, đúng lúc ít dữ liệu nhất.
    - **Tự tin ≠ đúng:** một checkpoint sai miền đạt độ đúng 0,100 ở độ tin 0,949 (số của repo, C4).
    - **Đo ECE:** tập fit phải khác tập đo; số thùng ECE khác nhau (10 với 15) thì không so được giữa repo.
- **Tự kiểm:** tự làm từ số 0 với một model nhỏ chạy ở máy; đo ECE trước và sau khi hiệu chỉnh.
- **Bài:** L5.1 nhánh C (ra INCONCLUSIVE vì subllm không trả logprobs), L5.2; phần tự dựng model nhỏ thuộc L8 đóng; A4-L6, A4-L7.
- **Đáp án:**
  - EAIS `decide.go:48` (`Choice`), `:68` (`Propositions`), **không nối vào binary**;
  - đáp án sâu: `jev-research` (C4, 177 tệp đã đọc), so1 `decider.py`, `calibration.py`, openjev `engine.py`; chỉ đọc.
  - Chuỗi "vì sao Jev ra đời / tất định nằm ở đâu": `learning-with/quan-it/docs/07`.

**4.3 Ngưỡng 3 vùng.**
- **Hiểu gì:** chia ba vùng: cho qua / hỏi lại / chuyển người. Ngưỡng do code giữ. **Chọn ngưỡng trên một nửa bộ, kiểm trên nửa còn lại**. Model lỗi thì quay về luật và đếm lỗi, không đoán nhãn.
- **Thêm (C4):**
  - Ngưỡng nên chia **theo nhóm** (loại câu hỏi × số phương án).
  - Nhóm ít mẫu thì **không mở cổng**.
  - Vùng "chuyển người" thường do **luật** quyết, không do độ tin.
- **Bài:** L5.2.
- **Đáp án:**
  - mẫu 3 vùng tốt nhất đã đọc là `jev-research/typesafe-playground/lib/routeStep.ts` (C4):
    - luật chạy trước model (`:41-63`) và kiểm lại sau model (`:129-143`);
    - model lỗi thì hỏi lại, không đoán (`:90-99`);
    - cổng min(độ tin, xác suất) < 0,85 (`:102-106`).
  - EAIS: ngưỡng "biết im" của truy hồi `MinScore` (`intelligence/rag/semantic.go:45-51`, `:205-215`).

**4.4 Specialized model routing.**
- **Hiểu gì:**
  - Cascade luật → model nhỏ → model lớn; chỉ leo bậc khi bậc dưới rơi vào vùng giữa.
    - **Đây là mẫu đề xuất.** C4 không thấy cascade theo độ tin của model trong phần đã đọc; nhưng repo có mẫu nằm ngoài danh sách đọc: SDE cascade (`jev-research/awesome-jev-examples/README.en.md:84`) và leo bậc theo độ tin OCR (`HeuristicTriageBackend`, `decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/baselines.py`). Chưa đọc kỹ nên chưa kết luận.
    - Ở đó "routing" mang 3 nghĩa khác: chọn checkpoint theo ngôn ngữ; luật → model → luật; danh mục → công cụ, có lựa chọn "none".
  - Chọn model **theo vai và theo số đo**.
  - **Không bao giờ** fallback sang một model chưa đo.
- **Tự kiểm:** bảng đồng/câu ĐẠT, ms p50 và độ đúng, tách theo đường.
- **Bài:** L5.3.
- **Đáp án EAIS:** 4 vai bật khi **cả pack lẫn env cùng bật** (`app.go:136-171`); CLAUDE.md §30.

**4.5 Bài học Jev ở EAIS.**
- **Số đo của repo** (chạy 24/10, chưa chạy lại). Ghi ở `docs/ROADMAP-RAG.md` §10.2b; mình đã kiểm là số này có trong `f24c0e9`:

  | Nhánh | Đúng / 30 |
  |---|---|
  | B0 luật thuần | 4 |
  | B1 dò chỉ mục | 23 |
  | Jev | 24 |
  | B4 = B1, rồi mới gọi Jev | 25 |

- **Kết luận:** Jev **nhỉnh hơn** B1 nhưng chỉ bớt được 1/7 lỗi, không qua cổng "giảm ≥ 30 % lỗi" ⇒ NO_JEV_NOW (`notes/eais/z-luannt-eais-jev-audit-2410.md:20`; ADR-0010 ra đời trước thí nghiệm và không nhắc Jev). Không phải vì Jev "thua luật".
- **Lời dặn của chính nguồn** (`learning-with/quan-it/docs/07:85-90`, C5). Thiếu hai ý này là rút sai bài học:
  - Bản luật cho ra 23/30 **có lỗi** (đẩy câu số liệu sang nhánh tài liệu). Bản đã sửa ước khoảng 21/30, **chưa đo**. ⇒ Đọc đúng là "luật kém model 1–3 câu, chưa đo lại".
  - **Hai phát hiện đắt hơn cả Jev:** phần lớn câu trượt là do **cấu hình quyền** thiếu và do **tìm tài liệu**, không do phân loại. Sửa cấu hình lợi hơn mọi phương án có model, và không tốn đồng nào.
  - **Thêm (D2b):**
    - "Luật 23/30" thật ra là B1, tức **dò chỉ mục bằng `Retrieve`** (`core/pipeline/du_phong_s4.go:15-48`). Router vì vậy phụ thuộc chất lượng truy hồi.
    - B4 bớt 2/7 lỗi = 28,6 %, **thiếu đúng 1 câu** để chạm cổng 30 %. Phán quyết đúng luật nhưng mong manh ±1 câu.
- **Bài:** L5.1.
- **Mindset:** QIT 🎙 "có khi một số cái chẳng cần ai".

### T5 — Kiểm chứng và bằng chứng (thước đo làm SỚM, ở bài L0.2)

**5.1 Eval.**
- **Hiểu gì:**
  - Bộ ca được **băm trước**, chấm bằng code, chạy k lần.
  - Mã thoát PASS / FAIL / INCONCLUSIVE (thuật ngữ của **lò**); thiếu khoá thì là INCONCLUSIVE, không phải PASS; SKIP và 0 test chạy tính INCONCLUSIVE (mã 2), không bao giờ PASS (04 L0.2 phá 6).
  - EAIS không dùng chữ INCONCLUSIVE (`grep` = 0 `[ĐO]`). Tương đương ở EAIS là mã 2 "CHẶN" (`tenants/construction/win/g7run/main.go:150-168`) và rc 5 / 6 của `mutate.sh` (D3).
  - Luôn có nhánh nền chạy cùng bộ ca.
- **Tự kiểm:** 9 phép phá của L0.2 ra đúng mã thoát (04 §4 L0.2).
- **Bài:** L0.2.
- **Đáp án EAIS:** `evals/runner.go`, `cases.go`, `baseline/`; `scripts/cong` và cổng cấm SKIP trong CI.
- **Mindset:**
  - LT 🎙 "an eval is essentially like a unit test for an agent";
  - LT 🎙 "when you don't have a verification skill, YOU are the verifier".

**5.2 So hai hệ.**
- **Hiểu gì:** so theo **từng câu**, xem câu nào chỉ hệ này đúng và câu nào chỉ hệ kia đúng (McNemar). Bộ giữ lại phải soạn mù và chỉ chạy một lần.
- **Bài:** L7.1 (so theo từng câu; dưới 10 cặp lệch thì INCONCLUSIVE).
- **Đáp án EAIS:**
  - Luật G7 dùng McNemar **một phía** qua `mcnemar()` / `binomialTail` (`evals/g7.go:284`, `:315`).
  - `McNemarExact` (`g7.go:322`) là bản **hai phía**, chỉ CLI `evals/mcnemar/main.go:86` dùng (soát O5).
  - WIN cần ≥ 100 ca, mỗi lớp ≥ 5 ca (A2); ADR-0006 (bộ giữ lại độc lập).
- **Chỗ cần đọc kỹ** (B2, D3, `[ĐỌC]`):
  - Khi có dưới 10 cặp lệch, **riêng luật McNemar** của G7 cho ĐẠT (`evals/g7.go:239-242`); `:235` ghi đó là thiết kế.
  - G7 PASS là phép AND của 7 luật (`:247-251`). Luật `lead` đòi ≥ 4 lớp hơn ≥ 20 điểm, nên một PASS không có ý nghĩa thống kê **khó xảy ra, nhưng không luật nào cấm** `[SUY RA]`.
  - Bài học cho `kiem`: "không đủ dữ liệu" nên ra INCONCLUSIVE thay vì để luật khác gánh.

**5.3 LLM làm giám khảo, và thiên vị tự ưu ái.**
- **Hiểu gì:** model chấm có xu hướng ưu ái bài của chính nó (arXiv 2404.13076). Mở rộng sang "cùng họ model" là `[SUY RA]`. Cách đối phó:
  - người chấm ≠ người làm;
  - phiên soát **không có quyền Edit**;
  - không gửi kèm lý lẽ của người làm;
  - đo người chấm bằng lỗi cài sẵn.
- **Bài:** L7.2.
- **Đáp án:** case study ở `notes/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md` §14; quy trình soát của chính đợt này: O2 KHONG-DAT → sửa → DAT.
- **Mindset:** LT 🎙 "…agents can actually tell and when they do they change their behavior" (`lt/06:19`): thư mục eval phải đặt tên tự nhiên, để agent không biết mình đang bị chấm.

**5.4 Agent verification.**
- **Hiểu gì:** chấm theo **kết cục** (đếm dòng trong DB, đọc lời gọi tool thật), không theo lời agent tự kể.
- **Bài:** L7.3, L2.2.
- **Mindset:** LT 🎙 "when I looked at the actual tool calls I noticed it wasn't actually reading the code".

**5.5 Evidence-based workflow.**
- **Hiểu gì:** mỗi bước có vết; không có vết thì không giao. Mọi con số trong báo cáo phải đến từ lệnh vừa chạy.
- **Bài:** L3.2.
- **Đáp án EAIS:**
  - `observability/traces`;
  - `SaveDecision` (`platform/pgstore/vet.go:52`): vết **không bao giờ ghi đè**;
  - lượt hỏi không lưu được vết thì không giao câu, **chỉ đúng cho `/v1/ask`** (`cmd/eais/server.go:259`).
    - `/v1/commands` vẫn giao kết quả, chỉ bỏ `trace_id` (`:419-424`).
    - Bộ đếm `TraceSaveFailed` chỉ được in một lần lúc tắt tiến trình (`main.go:259`) (D3 `[ĐỌC]`).
- **Ngoại lệ** (theo B4; soát O5 đã kiểm `[w-prov] cmd/eais/server.go:287-324`, chỉ ghi log, không lưu vết): `/v1/evidence` ở w-prov và phần lớn đường của cầu chat đi vòng lõi, **không có vết** (B4).

**5.6 Đột biến: cổng phải đỏ được.**
- **Hiểu gì:** test xanh mà sửa sai code vẫn xanh thì test đó không đo gì. Cách kiểm: cài đột biến; test phải đỏ.
- **Bài:** L0.2 (các phép phá).
- **Đáp án EAIS:** `mutate.sh` có sẵn nhưng **CI không chạy** `[ĐO]` (0 lần trong `ci.yml`).
  - Nặng hơn: chính `scripts/mutate.sh:16-18` ghi rằng chỉ 3 danh mục đột biến đếm kết cục và thoát khác 0. Các danh mục còn lại chỉ in `rc=…` từng dòng, **thoát 0 dù có đột biến sống** ⇒ mã thoát của chúng không phải cổng `[ĐỌC]`.
- **Mindset:** luật "Cổng" ở `~/.claude/CLAUDE.md`.

### T6 — Kiến trúc và chi phí

**6.1 Lõi tất định, rìa xác suất.**
- **Hiểu gì:**
  - Đường chính chạy bằng code tất định; model chỉ ở rìa (viết câu, viết lại câu hỏi, nhúng, xếp lại).
  - Model lỗi thì xử lý có chủ đích theo từng vai. **Không đồng đều:**
    - ANSWER lỗi thì lùi về trích nguyên văn;
    - embed/rerank lỗi thì cả lượt RAG lỗi;
    - route HYBRID vẫn giao phần số liệu.
- **Bài:** L5.3, L7.3.
- **Đáp án EAIS:** CLAUDE.md P2; `core/pipeline/ask.go:728-743`.
- **Hai luật vận hành** (OmniHub, C5):
  - **"Làm CHẬM nguy hơn làm CHẾT"**: model chậm thì cầu dao phải mở (`omnihub/bases/skills/chaos-thu-hong-co-chu-dich/SKILL.md:36,119`).
  - **Không gọi mạng giữa giao dịch**, không giữ giao dịch DB trong lúc gọi AI (`…/postgres-sql-thuan/SKILL.md:92`; `…/chaos-thu-hong-co-chu-dich/SKILL.md:171`).
- **Mindset:** QIT 🎙 "cái AI model nó chỉ nằm ở giữa thôi".

**6.2 Compute-aware architecture.**
- **Hiểu gì:**
  - Thước đo là **đồng / câu ĐẠT** và ms p50, không phải "điểm model".
  - Đòn bẩy: bỏ hẳn lời gọi model (luật) → model nhỏ → cache → batch → local.
- **Tự kiểm:** bài nào cũng ghi token và tiền từ L0; trần ngân sách là cổng cứng.
- **Bài:** L5.3 và mọi bài.
- **Đáp án EAIS:** CLAUDE.md §23 (latency, cost); `meteredModel`.
- **EAIS mù tiền theo vai** (D4; điều phối đã kiểm `server.go:319`):
  - usage ghi dưới **một** tên model cho cả lượt (`s.app.model.name`, `cmd/eais/server.go:319`), nên lượt viết lại và lượt sinh câu bị gộp;
  - lời gọi nhúng / xếp lại chưa ghi vào usage (CHO:178 tự nhận);
  - trần tiền chỉ có ở `g7run` (cổng đang đóng), 4 vai đã mở (qua 3 lần nới) thì không có.
- **Trần thời gian của một lượt hỏi:** main `askTimeout: 30 * time.Second` (`server.go:62`); w-prov 660 s (`[w-prov] server.go:65`) `[ĐỌC]`. Theo luật Little (L = λ × W, W là thời gian **trung bình**, không phải trần), chỉ khi mọi lượt đều chạm trần thì số lượt treo cùng lúc mới lên tới khoảng 22 lần. Đó là **trần trên** `[SUY RA]`. Chưa thấy trần số lượt đồng thời trong EAIS (mới nghi).
- **Mindset:** QIT 🎬 "What is good?" = phù hợp nhất với ngữ cảnh + chi phí. Nguồn: `quan-it/docs/14:26,112-131`, bản ghi do model làm, video 28/10, không phải nguyên văn.

**6.3 Cổng năng lực mặc định đóng.**
- **Hiểu gì:** Agent, MCP, Reranker, Cache, Fine-tune chỉ mở khi có bên dùng thật và có ca trượt có tên. Một cổng chưa từng từ chối lần nào phải có test âm.
- **Bài:** đọc ngang (không gắn bài riêng): mở sau L7.3.
- **Đáp án EAIS:** CLAUDE.md §19.

**6.4 Đa tenant và an ninh.**
- **Hiểu gì:**
  - Tenant lấy từ token, không lấy từ câu hỏi. Đây là một **đánh đổi**: `answer` cố ý lấy tenant từ payload, và chủ repo tự ghi giá phải trả là ai tới được cổng thì hỏi được bot của mọi tenant (C1, WORKFLOW:140-172).
  - RLS chạy theo từng giao dịch.
  - Khoá chỉ nằm trong `.env`; không hard-code tên nhà cung cấp.
  - Kết quả tool và tài liệu là dữ liệu, không phải lệnh.
- **Bài:** L2.2, L2.3.
- **Đáp án EAIS:**
  - `BeginTenantTx` (`platform/pgstore/tenanttx.go:22`);
  - tenant được giữ ở 4 lớp: token → S1; mỗi tiến trình một tenant; RLS theo từng giao dịch; **từ chối chạy nếu vai DB là superuser hoặc BYPASSRLS** (`platform/pgstore/pgstore.go:55-61` `[ĐỌC]`);
  - cổng `TestSharedCodeHasNoDomainLiterals` (`architecture_test.go:111`), `ten_hang_test.go`.
- **Lỗ đã đo:**
  - `Ready` kiểm 11/16 bảng; thiếu `document_vectors` và 4 bảng báo cáo `[ĐO]` (B3);
  - cổng chữ miền nghề không bắt được dấu vết khách trong cầu chat (A2).

**6.5 EAIS = lắp ráp mọi tầng.**
- **Hiểu gì:** có ba luồng:
  - **hỏi** S0–S10: vào (S0) → tenant / danh tính (S1) → chuẩn hoá (S2) → nhận dạng thực thể (S3) → hiểu ý (S4) → định tuyến (S5) → lấy số / tra tài liệu (S6) → gói ngữ cảnh (S7) → viết (S8) → kiểm (S9) → trả lời kèm vết (S10);
  - **lệnh** C0–C7;
  - **nạp dữ liệu** kiểu thay toàn bộ có phiên bản.
- **Bài:** L7.1 (vẽ nhánh nền).
- **Tự kiểm:** vẽ lại S0→S10 không nhìn, đánh dấu đúng chỗ nào gọi model.
- **Đáp án:** báo cáo B1 (lõi hỏi), B2 (dữ liệu, truy hồi), B3 (thực thi, cửa vào), B4 (cầu chat; phần lớn đường của cầu đi vòng lõi).

**6.6 Ai ký độ chính xác.**
- **Hiểu gì:**
  - Hệ AI dùng cho việc dính tiền phải có người nghiệp vụ **ký** ngưỡng độ chính xác và bộ câu vàng.
  - Chưa ai ký thì mọi kết luận chỉ đúng "trên dữ liệu giả lập".
- **Bài:** L1.1 (bước 0: cổng 9 câu, ai ký `sla.md`).
- **Mindset:**
  - QIT 🎙 "ai là người chịu trách nhiệm" (`qit/04:22`);
  - ý "ký SLA như dịch vụ cam kết thời gian online" là người ghi diễn đạt (cùng dòng);
  - cổng 9 câu, câu 8 (`qit/08`).
- **EAIS hôm nay:** D-RM-03 "chưa có người nghiệp vụ thật" đang treo (RM1, RM2; xem `01-LUONG-ROADMAP-EAIS.md`).

### T7 — Mindset: đọc ngang mọi tầng

| Người | Câu hỏi của họ (💡 câu hỏi gốc do `lt/07` §1 đặt cho từng người) | Tầng ứng dụng mạnh nhất | Câu đã kiểm (🎙) |
|---|---|---|---|
| **Quân IT** | Đúng bài toán chưa? Có cần AI không? 🎬 "What is good?" = phù hợp + chi phí | T0, T3, T4, T5 (🎬 nút thắt dời từ Coding sang Review rồi Test, `qit/14:94-99`), T6 | "AI nó là noneterministic" · "có khi một số cái chẳng cần ai" · "garbage in garbage out" · "đang lây hoay để đi ra một cái chuẩn" |
| **TD** (anh đi trước) | (💡 câu do người ghi đặt, `lt/07:14`: hai bên hiểu bài toán giống nhau chưa?) Ba góp ý (💬, `lauren-tan/docs/07:25-36`): (1) kể đủ 1→2→3 rồi mới hỏi chặng 2; (2) đối xử với AI như đồng nghiệp, và **lắng nghe** người đang nói với mình; (3) câu đã trả lời thì **khép lại** | T1.4, T2.4 (💡 suy ra: mô tả tool cũng là brief), giao việc cho AI | 💬 diễn đạt lại, không có nguyên văn |
| **Lauren Tan** | Làm sao chứng minh nó chạy? Đi từng nấc trên đường cong tin cậy | T5 (cả tầng), 1.4, 2.5, 6.3, T8 (đường cong tin cậy) | "an eval is essentially like a unit test for an agent" · "YOU are the verifier" · "can still forget" · "the shortest path is the best path" |
| **Dự án EAIS** | Lõi tất định / rìa xác suất; cổng đóng; vết; biết im | T6 | CLAUDE.md của EAIS P1–P10, §14, §19, §23, §30 |
| **Luật lõi của anh** | Người chấm ≠ người làm · đòi lệnh, không nhận lời khai · đo, đừng đoán · khuôn bài toán | mọi tầng | `~/.claude/CLAUDE.md` |

- **Thứ tự 4 câu hỏi khi gặp một việc mới:**
  (💡 thứ tự do mình đặt, không phải của QIT / TD / LT)
  1. Quân IT: đúng bài, tốt là gì.
  2. TD: kể đủ bối cảnh.
  3. Lauren Tan: chứng minh thế nào.
  4. EAIS: đặt vào kiến trúc nào.
- Bản đầy đủ: `notes/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md` (luồng 8 bước là slide QIT, `LUONG-MINDSET.md:24`; "9 luật luôn bật" là bản gộp của mình). **Bản chuẩn:** `learning-with/LUONG-MINDSET.md:28` có **4 luật luôn bật**:
  1. kể đủ 1→2→3;
  2. điều tra chỉ đọc trước khi sửa;
  3. ai báo "xong" thì đòi bằng chứng chạy thật;
  4. ràng buộc nào phải nhờ người nhắc khi review thì là code smell, thiết kế lại để lỗi không thể xảy ra.

#### T7.1 Mục lục ý theo từng người (learning-with @19b49fe: 31 tệp .md; C5 đọc thêm 46 tệp omnihub, tổng 77; nhãn đúng như learning-with)

**Quân IT** (`learning-with/quan-it`; đọc `qit/09` trước khi trích)
- qit/01 🎙: AI chỉ là một tech stack; model là mô hình thống kê; chưa thành chuẩn. Câu hỏi về máy sấy tóc AI: "nó đem lại giá trị gì cho người dùng" (:41). Câu "câu đầu tiên luôn là…" ở :45 là 💡 của người ghi.
- qit/02 🎙: bốn vấn đề lõi.
  - Rác vào rác ra.
  - Không tất định.
  - Bịa: "cái hướng giải quyết không phải là các cái frontier model" (:40).
  - Benchmark không phải bài toán thật, có bên "cố tình nó overfit" (:60).
- qit/03:
  - 🎙 model chỉ nằm ở giữa; RAG là gom A B C D E; MCP để gọi API; dữ liệu mâu thuẫn hay thiếu khoá thì hỏi lại.
  - Slide "satellite" là 📝: chatbot tả lại ảnh, chưa chắc thuộc video A (:25).
- qit/04:
  - 🎙 bốn ca đầu: "4k dầu", doanh thu hỏi 100 lần ra 100 số, "ai là người chịu trách nhiệm".
  - 📝 từ ca thứ 5: đặt vé, báo cáo công trường, "99 % của cái gì".
- qit/05 📝 (không trích là lời QIT): rủi ro đầu tư AI; không hardcode fallback sang model chưa kiểm (:70); tương thích API khác tương thích hành vi (:82).
- qit/06 💡: năm vai, bảy bất biến, mười hai nguyên tắc, do chatbot hệ thống hoá.
- qit/07 🎙 + ĐO-THỬ: Jev; tất định nằm ở code bọc quanh (💡 :55-59; ngưỡng và tổ hợp nằm trong code: :100).
- qit/08: cổng 9 câu. Câu 1–8 có lời gốc; câu 9 là suy diễn.
- qit/14 🎬: nút thắt dời sang Review rồi Test; đừng one-shot; "What is good?".
- qit/11–13: phần kỹ thuật do khách mời trình bày, **không phải QIT**; chỉ qit/11 §1 là phần host, nhãn 🎬.
- **Cách QIT build dự án** (mỗi ý ghi nhãn):
  - bắt đầu từ việc của khách và chỗ dính tiền (🎙 qit/04);
  - hỏi "có cần AI không" (🎙 qit/03:8 "có khi một số cái chẳng cần ai"; 💡 suy ra câu hỏi);
  - chuẩn hoá dữ liệu trước (🎙 qit/02:10-19; 💡 :21);
  - con số phải ra từ truy vấn (💡 qit/02:34; 📝 qit/04:43-46);
  - hỏi ai chịu trách nhiệm (🎙 qit/04:22);
  - phải thử trước khi tin (🎙 qit/08:48 "anh em phải thử"; ở qit/07:39 câu này là 💡 của người ghi).

**Lauren Tan** (`learning-with/lauren-tan`; 🎙 gần nguyên văn, 📄 tài liệu công khai)
- lt/01: đường cong tin cậy, đừng nhảy cóc sang hàng trăm agent; đọc lời gọi tool thật.
- lt/02: "YOU are the verifier"; agent phải chạy được mã.
- lt/03: 5 lớp chặn; lời dặn có thể bị quên; ràng buộc phải nhờ người nhắc là code smell (:96).
- lt/04: pstack lớn dần từ kiểu hỏng đã quan sát (:11); brief 5 yếu tố (📄 :22); "since LLMs predict the next token" (:13).
- lt/05: bộ skills và 24 nguyên tắc.
- lt/06: eval là unit test cho agent (:11); còn một ý ở :19 (gắn L7.2); lặp tới 10/10 (:24).
  - 💡 mình thêm: điểm này **căng** với chuyện overfit của QIT. lt/06 không nhắc overfit. (gắn L7.2)
- lt/07: nối 3 mindset vào 8 bước; WHAT ≠ WHO ≠ HOW; 2 ví dụ thực chiến.
- lt/08 💡: đồng thuận giả giữa nhiều model cùng đọc một giả định sai; chi phí giao tiếp nhiều agent.
- lt/11: prompt do chatbot soạn (📝), **không phải lời LT**.
- **Cách LT build:** từng nấc; kiểu hỏng đã thấy → skill hay luật → cổng máy; "xong" là chạy thật.

**TD** (💬 `lt/07:21-36`)
1. Kể đủ 1 → 2 → 3 rồi mới hỏi chặng 2.
2. Đối xử với AI như đồng nghiệp, và lắng nghe người đang nói với mình.
3. Câu đã có lời đáp thì khép lại.

**Bốn luật luôn bật** (LUONG:28): xem dòng "Bản đầy đủ" ở trên.

### T8 — Cổng đóng (chưa soạn bài)
- **Gồm:**
  - nhiều agent;
  - fine-tune / LoRA;
  - tự train decision model (Kev);
  - model chạy local thay cho API.
- **Chỉ mở khi đủ hai điều:**
  - có ca trượt có tên ở L5–L7;
  - đã loại hết nguyên nhân dữ liệu, route, truy hồi, ngữ cảnh.
- **Mindset:** LT 🎙 "you're just going to waste a lot of tokens".

---

## D. Các thứ anh đã nêu nằm ở đâu trên bản đồ (và cần nền nào trước)

| Anh nói | Mục | Cần hiểu trước |
|---|---|---|
| LLM | T0 (0.2, 0.4) + T1 | không |
| AI agent | 2.2 | 0.2 → 1.1 → 2.1 → 5.1 |
| MCP | 2.4 | 2.1, 2.2 (MCP chỉ là ổ cắm cho tool calling) |
| Router / tool calling | 4.1 (router ý định), 2.1 (tool calling) | 0.6, 1.3 |
| Jev | 4.2, 4.5 | 0.2 (logits, softmax), 4.1, 5.1 |
| RAG | T3 | 0.3, 0.5, 5.1 |
| Agentic RAG | 3.10 | 2.2 + 3.1–3.8 + 5.4 |
| Agent Verification | 5.4 | 5.1, 5.3, 2.2 |
| Deterministic tool execution | 2.6 | 2.1, giao dịch Postgres (anh đã vững) |
| Specialized model routing | 4.4 | 0.6, 4.1–4.3, 6.2 |
| Retrieval engineering | 3.9 (= 3.2–3.8) | 0.5, 5.1 |
| Evidence-based workflows | 5.5 + 3.7 | 5.1, 2.6 |
| Compute-aware architecture | 6.2 | 1.2, 4.4 |
| Mindset Quân IT / TD / Lauren Tan | T7 | không: đọc ngang, áp từ bài đầu |
| EAIS | 6.5 | gần như mọi mục; đọc ngay khi học hiểu (thứ tự mới 06/11), làm lại ở phần thực hành |

---

## E. Vì sao trước đây làm RAG mà không thấy vấn đề

> §E là ví dụ "làm RAG sai ở đâu", đọc kèm Tầng 3 của roadmap.

Đối chiếu với 10 lỗi của ragbot (A4 §3; mục 6, 8, 9 lấy từ audit, chưa mở dòng gốc):

| Lỗi | Thiếu nền nào |
|---|---|
| 1. Đường tắt sinh "đoạn giả" điểm 1.0, 61 % trace đi qua đây | 3.5 (thang điểm), 3.8 (đo) |
| 2. Dọn rác làm mất header bảng | 3.2 |
| 3. Lọc quyền không có tác dụng | 3.6 |
| 4. RAGAS chấm trên ngữ cảnh vàng | 3.8, 5.1 (thước đo hỏng) |
| 5. Đổi chiều embedding thì vector thành NULL | 0.5, 3.4 |
| 6. Lời chào bị xếp chitchat nên mất tài liệu | 4.1 |
| 7. Hai thang điểm dùng chung một ngưỡng | 3.5, 4.3 |
| 8. Đoạn bị nén mất đuôi | 3.2 |
| 9. Không nhận số kiểu Việt ("1tr499", "799k") | 1.3; đáp án EAIS `data/normalization` |
| 10. Fail-open: lỗi thì guard trả rỗng, chữ tới tay người dùng trước khi guard chạy | 2.6, 6.4 |

- **Gốc chung** (A4): *"chưa từng có một con số đúng / sai tin được"*.
  - Thiếu **T5** nên không thấy hỏng. **Cần tách T5 làm hai** (C1):
    - **đo ống dẫn**: thời gian từng bước, lỗi, `unaccounted_ms`. `answer` làm phần này **tốt**;
    - **đo chất lượng**: Recall@k, đúng / sai, có đoạn đỡ. `answer` **chưa có**: Recall@k chưa đo, không ngưỡng điểm, không kiểm số.
  - Thiếu **T0** nên không biết vì sao hỏng: model là hàm xác suất, embedding đo giống chứ không đo đúng.
- **Case khách gần đây** (`~/.claude/CLAUDE.md`, mục "Đã trả giá 2026-11-05"): 9 ngày vá trong khuôn sai. Đó là thiếu câu hỏi T7 của Quân IT (đúng bài toán chưa) trước khi vào T3.

⇒ Vì vậy lộ trình bắt đầu bằng **T0 + thước đo (T5)**, chứ không bắt đầu bằng RAG hay MCP.

---

## F. Đi thế nào từ hôm nay

1. **Buổi 0 → L0.1 → L0.2** theo 04 §3 và §5 (cộng ra 8,75 giờ, CHƯA ĐO). Gồm: gọi LLM thô bằng Go, rồi tự viết `kiem`.
2. Sau đó L1 (đúng khuôn ≠ đúng nghĩa) → L2 (tool calling, thực thi tất định) → L3 (agent) → L4 (MCP) → L5 (Jev, routing) → L6 (RAG) → L7 (agentic, verification).
3. (Thứ tự cũ, đã thay từ 06/11 bằng "hiểu trước, thực hành sau" ở `ROADMAP-HIEU-TU-GOC-DEN-NGON.md`.) Phần "Tự kiểm" và "Bài" của mỗi mục là bài thực hành, làm sau khi hiểu.
4. **Còn treo:** chạy song song với Pilot S1 OmniHub hay chỉ một chương trình (O1 khuyên chỉ một). Đã chốt: dựng lò (`lab/`), gọi LLM qua subllm.

## G. Còn chờ / chưa chắc
- **Nguồn gốc (R1):** 43/43 nút của R1 (42 mục + T7) có ít nhất 1 nguồn đã mở thật; chưa có nguồn gốc cho 2.7, 3.0, 6.5, 6.6 (99 "đã mở" / 4 "chưa mở"). Tra theo ID ở `bao-cao-agent/R1-nguon-goc-tung-nut.md`.
  - Còn yếu: ai đặt cụm "deterministic core, probabilistic edge" (6.1) chưa tìm ra nguồn gốc; Recall@k và giới hạn của RAGAS (3.8) mới là suy luận.
- **EAIS đã được máy đọc trọn:** B1–B4 phủ 117/117 tệp mã chạy ở `f24c0e9`, cộng phần w-prov chưa commit. Số đo bằng `log/cong-cu/do_phu.py` trên transcript:
  - B1 8.912 + 1.035 dòng;
  - B2 10.966;
  - B3 8.990 + 680 (cổng);
  - B4 7.689 + 1.460.

  Thân 1.320 hàm test mới chỉ lướt tên.
- **Phát hiện của B1–B4 chưa đưa vào danh mục** (điều phối chưa kiểm hết):
  - lai + `MinScore > 0` làm luật "biết im theo chủ đề" không chạy (B2, `rag.go:818-829`);
  - `/v1/evidence` và `/v1/ask` dùng bộ cờ ngữ cảnh khác nhau (B1, B2);
  - `Ready` thiếu 5 bảng `[ĐO]`;
  - `execution/reports` + migration 0009 không nối vào binary `[ĐO]`.
- **Mục còn thiếu:** **2.8 Bộ nhớ agent** (nhớ dài hạn: retain / recall / reflect), mẫu vật `hindsight`, ở đợt 2b.
- **Đợt 2 đang đọc:** `answer`, `adaptive-chunking`, `C-1`, `AdapChunk-App`, `dew`/`fantasy`, `jev-research`, `learning-with`, `omnihub`. Còn lại cho đợt 2b: `ragbot`, `hindsight`, `rea`, `pitboard`, `sigforge`.
- **Thời lượng bài** là ước tính của 04-ROADMAP-LAB, CHƯA ĐO.
- **Bài cần thêm hạ tầng:** PG17 (L2.2, L7.3) và khoá LLM phải hỏi trước, chỉ dùng dữ liệu giả.
