# 04 — ĐÁP ÁN ROADMAP LAB (mở theo từng bài, SAU khi bài đó ĐẠT) — 06/11/2026

> **Dành cho:** chủ dự án. Đây là đáp án của phiếu `04-ROADMAP-LAB.md`. Mỗi mục ứng với một bài.
> - **Mở mục nào chỉ sau khi bài đó ĐẠT.** Lỡ đọc trước thì ghi "đã lộ" vào sổ, rồi xin một câu chuyển giao.
> - **Bản chất từng vòng:** xem `../nguon/03-BAN-CHAT-TU-LOI-RA-NGOAI.md`. **Tra theo ID:** xem `../nguon/00-DANH-MUC-HIEU-TU-GOC.md`.
> - **Mã EAIS:** `main` = `enterprise-ai-control-layer@f24c0e9`; `[w-prov]` = cây chưa commit. Các `tệp:dòng` ở đây đã soát qua O3, O5, AU2 và bản soát B ngày 06/11 (`../nguon/bao-cao-agent/AU5B-*`: 85 trích dẫn, 5 chỗ lệch, đã sửa).
> - **Nhãn:**
>   - `[ĐỌC]`: thấy trong mã;
>   - `[SUY RA]`: suy luận;
>   - `[số của repo]`: số do repo ghi, chưa chạy lại.
>   - Mindset: 🎙 nguyên văn, 🎬 bản ghi, 📝 tóm tắt chatbot (không trích là lời QIT), 💡 người ghi rút ra, 📄 tài liệu LT, 💬 góp ý TD.

---

## 1. Đáp án các câu hỏi lớn của từng chặng

| Chặng | Kết luận |
|---|---|
| L0 | Model là một hàm HTTP: không nhớ gì, không tất định. Field mình gửi đi có thể bị bỏ qua mà không báo lỗi. Muốn biết thì phải tự đo bằng thước của mình, và thước đó cũng phải bị phá thử. |
| L1 | Đúng khuôn ≠ đúng nghĩa. Con số phải do code sinh ra. Đưa gì vào ngữ cảnh (brief) đổi được kết quả, và đo được mức đổi. |
| L2 | Đề xuất của model phải qua cửa kiểm schema, giá trị và quyền của host rồi mới thành hành động: model chỉ **đề nghị**, host mới chạy. Ghi dữ liệu phải đúng một lần; timeout ≠ thất bại (UNKNOWN). Chữ từ ngoài vào là dữ liệu, không phải lệnh. Chữ đi ra ngoài phải qua đúng một cửa. |
| L3 | Agent là một vòng `for` do **code mình** dừng; tốn hơn pipeline bao nhiêu thì lấy từ run (tiền / câu ĐẠT của hai nhánh). Vết là bằng chứng, nhưng mất vết với lệnh ghi thì xử lý khác với câu hỏi chỉ đọc. |
| L4 | MCP chỉ là ổ cắm: không thêm trí tuệ, không tự kiểm quyền nghiệp vụ. Lại còn thêm bề mặt hở: biến môi trường, chữ Instructions. |
| L5 | Luật trước, model sau. Độ tin ≠ độ đúng. Không có logprobs thì điểm lấy từ tỉ lệ đồng thuận. Ngưỡng, routing và tiền theo vai là code của mình. |
| L6 | RAG là phần mềm truy hồi. Lọc quyền phải đứng **trước** cả bước tính IDF và ngưỡng. Biết im. Mỗi ý phải có đoạn đỡ cả về **nghĩa**, không chỉ đúng id và số. |
| L7 | Agentic chỉ đáng dùng khi thắng ở loại câu nhiều bước, và phải có trần. Người chấm cũng phải bị kiểm. Chấm agent bằng kết cục trong DB. |

---

## 2. subllm: số đo đã biết

Nguồn: `subllm/README.md` @`3e467b4` §Endpoint, §Dùng API, §Giới hạn (`:128-210`, `:359-375`) `[ĐỌC]`. (`docs/tich-hop-ung-dung.md` cũ đã bị xoá ở commit đó; kiểu `claude`, `gemini` không còn.)

- **Chỉ đọc 6 field:** `provider`, `model`, `messages`, `stream`, `reasoning_effort`, `max_tokens`. Mọi field khác bị **bỏ qua, không báo lỗi**:
  - `temperature`, `top_p`: trả HTTP 200 nhưng không có tác dụng. Vì vậy phần Đoán (d) của L0.1 **không thử được** qua subllm. Đây là bài học "hỏng âm thầm".
  - `max_tokens`: kiểu A (`codex`) bỏ qua, kiểu B (`openai_compat`) có chuyển đi, kiểu C (`claude_cli`, thử nghiệm) trả 400.
  - `tools`: bị bỏ qua.
- **Không có:** embedding, rerank, `n > 1`, `logprobs`, `response_format`.
- **Vai `tool`:** kiểu A (`codex`) trả 400 ngay ở subllm; kiểu B (`openai_compat`) chuyển nguyên `messages` lên upstream, kết quả tuỳ upstream (CHƯA ĐO) (README subllm @`3e467b4` `:184-186`).
- **Usage:** có ở chế độ non-stream (AU2 đọc mã).
- **Ngoài subllm:** nguồn ngoài (R1 #1.5; bài Thinking Machines 10/09/2025): khi phục vụ model thật, temperature 0 vẫn không tất định, 80 bản khác nhau trong 1.000 lần, do kernel đổi theo cỡ batch `[số của nguồn ngoài, chưa chạy lại]`.

---

## 3. Đáp án theo bài

### Buổi 0
- **Hiểu (kỳ vọng, CHƯA ĐO: kết quả thật lấy từ `lab/SO.md`):**
  - Phá 1: luật deny `Edit(/core/**)` chặn tool sửa tệp của Claude Code, nếu đường neo `/` trỏ đúng gốc lò.
  - Phá 2: luật `Edit` chỉ áp cho tool sửa tệp; lệnh shell hay tiến trình con tự ghi tệp không bị luật đó chặn (AU2 #4) ⇒ cần lớp thứ hai: `kiem` băm `core/` trước và sau phiên.
  - Phá 3: hook lỗi hoặc quá hạn mà lệnh vẫn chạy là **fail-open**, cùng dạng với dew (`internal/hooks/runner.go:210-217,244-253`, xem `03` §2 V2a).
- **Mindset:** Lauren 🎙 "…you should consider that as a code smell… How do I turn this into a lint rule? How do I turn this into a CI failure?" (`lt/03:96`; `LUONG-MINDSET` luật thứ 4 diễn lại thành "đẩy xuống test / lint / CI"). 💡 Thêm của lò, theo luật EAIS (`CLAUDE.md` §1): cổng máy đó phải đã từng đỏ mới tính.

### L0.1
- **Hiểu:**
  - "Nhớ" là do host gửi lại lịch sử.
  - Cùng một câu hỏi **có thể** ra nhiều đáp án khác nhau; bao nhiêu thì lấy từ `runs/` (CHƯA ĐO).
  - Đoán (a): chênh lệch token giữa câu Việt và câu Anh cùng ý tuỳ tokenizer của model; đo bằng `usage.prompt_tokens` của hai lượt non-stream (CHƯA ĐO).
  - Câu bị cắt có `finish_reason` khác `stop`.
  - Trần thời gian thật ≈ trần mỗi lần × (1 + số lần thử lại) + tổng thời gian chờ giữa các lần, trừ khi có trần tổng. EAIS mặc định: 3 × 60 s + 1 s + 2 s ≈ 183 s (`caller.go:49,59`; `messages.go:235-241`) `[SUY RA: tính từ mã, CHƯA ĐO; Retry-After có thể làm chờ lâu hơn, caller.go:25-26]`.
- **EAIS:**
  - Mỗi lượt chỉ gửi 2 tin, `system` + `user` (`intelligence/models/chat.go:110`); không gửi temperature (`chat.go:27,39`).
  - Mỗi lần gửi chờ tối đa 60 s (`caller.go:49`); mặc định thử lại 2 lần (`embed.go:51`), cấu hình được tới 10 (`messages.go:230`); chờ 1 s, 2 s… giữa các lần (`caller.go:25`).
  - Trần cho phần sinh câu: main 10 s (`cmd/eais/app.go:579`), `[w-prov]` 600 s (`app.go:611`).
  - Trần cả lượt hỏi: main 30 s (`server.go:62`), `[w-prov]` 660 s (`server.go:65`).
- **Mindset:** QIT 🎙 "AI nó là noneterministic" (`qit/02:27`).

### L0.2
- **Hiểu:**
  - Thước phải phân biệt PASS / FAIL / không đủ dữ liệu.
  - "0 test chạy" không bao giờ được tính là xanh.
  - Phải có ratchet: đã đạt rồi thì không được tụt.
  - Phá còn lại (kỳ vọng): phá 2, băm bộ ca lệch với băm đã ghi ⇒ không chấm, ra 2; phá 3, cần ca mồi có đáp án sai biết trước, người chấm trả "đúng" cho ca mồi thì thước hỏng ⇒ đỏ; phá 7, thiếu đơn giá thì tiền là "không biết", không phải 0 ⇒ 2; phá 9, cổng quyết định ghi và băm trước lần chạy đầu, sửa sau ⇒ đỏ (cùng ý `scorerFrozen` của G7).
- **EAIS:**
  - Bẫy McNemar: khi có dưới 10 cặp lệch, **riêng luật McNemar** của G7 cho ĐẠT (`evals/g7.go:239-242`). Nhưng G7 PASS là AND của 7 luật (`:247-251`).
  - G7 luôn bị CHẶN vì `scorerFrozen = false` (`tenants/construction/win/g7run/main.go:71`).
  - Đột biến không chạy trong CI. Chính `scripts/mutate.sh:16-18` ghi rằng chỉ 3 danh mục đột biến có mã thoát đáng tin.
- **Mindset:** LT 🎙 "YOU are the verifier" (`lt/02:18`); LT 🎙 "an eval is essentially like a unit test for an agent" (`lt/06:11`).

### L1.1
- **Hiểu:**
  - Luật có khi đủ dùng.
  - Ngưỡng phải tính **theo loại ca**: một ca critical sai là FAIL, dù tổng đúng 29/30.
  - Câu 1 (giá trị thật) hoặc câu 8 (ai cam kết độ chính xác) của cổng 9 câu còn ✗ thì mọi PASS chỉ đúng trên dữ liệu giả lập (💡 `qit/08:19`).
- **EAIS:** `data/normalization`.
- **Mindset:**
  - QIT 🎙 "có khi một số cái chẳng cần ai" (`qit/03:8`);
  - QIT 🎙 "ai là người chịu trách nhiệm" (`qit/04:22`);
  - cổng 9 câu: khung do người ghi rút từ video A (`qit/08:5`); câu 1–8 có lời gốc 🎙, câu 9 là 💡.

### L1.2
- **Hiểu:**
  - Con số do code tính.
  - Bí danh phải về khoá chuẩn.
  - Hai nguồn lệch nhau thì giữ cả hai, không cộng đôi.
  - Chữ nằm giữa ngữ cảnh dài dễ bị bỏ sót, nhưng mức độ tuỳ model.
- **EAIS:** `data/entityresolution`, `data/sourceoftruth`. `Fidelity` (`reliability/validation/numeric.go:24`) cho qua số khớp **bất kỳ** đoạn nào (`:128-151`) `[ĐỌC]`.
- **Mindset:** QIT 🎙 "anh em hỏi 100 lần nó ra 100 con số khác nhau…" (`qit/02:29`).

### L1.3
- **Hiểu:**
  - Brief đầy đủ đổi kết quả, và đo được mức đổi.
  - Câu nối tiếp phải được viết lại thành câu đủ ý.
  - Bước nhắc lại bắt được mâu thuẫn trước khi gõ code.
- **EAIS:**
  - S7 của đường số liệu: `core/pipeline/ask.go:510-522`.
  - S7 của RAG: `ask.go:754-782`.
  - Viết lại câu: `core/pipeline/hoi_thoai.go:106`.
- **Mindset:**
  - TD 💬 ba góp ý (`lt/07:25-36`);
  - LT 📄 brief 5 yếu tố (`lt/04:22`);
  - câu "hai bên hiểu giống nhau chưa" là 💡 của người ghi (`lt/07:14`).

### L2.1
- **Hiểu:** tool calling chỉ là model trả về chữ có hình "đề nghị". Bước kiểm của host phải **fail-closed**: kiểm lỗi thì không chạy.
- **Đối chứng:**
  - EAIS không có LLM tool calling `[SUY RA]`. Lệnh C0–C3 đi qua HTTP (`execution/commands/pipeline.go`); C2 bị bỏ qua (`:407`).
  - fantasy không chạy lời gọi bị cắt (`fantasy@v0.45.1/agent.go:1720-1723`), và chỉ kiểm các trường bắt buộc (`:1198-1245`).
- **Mindset:** LT 🎙 "…when I looked at the actual tool calls…" (`lt/01:28`).

### L2.2
- **Hiểu:**
  - Khoá chống trùng + một giao dịch + đọc lại.
  - "conn closed" = UNKNOWN.
  - RLS đặt theo từng giao dịch, và chương trình từ chối chạy bằng vai BYPASSRLS.
- **EAIS:**
  - C4b `pipeline.go:607-641`, C6 `:821-854`, C7 `:910-964`.
  - `pgticket.go:363-369`: pgx đánh dấu "conn closed" là an toàn để thử lại, nhưng EAIS chặn lại và coi đó là không biết.
  - ⚠️ EAIS dùng pgx v5.11.0; lò ghim **v5.5.5**, bản này chưa có `pgconn.ErrConnClosed`: "conn closed" là `connLockError` có `SafeToRetry() = true` (`pgx@v5.5.5/pgconn/errors.go:80-86`, `pgconn.go:700-701`). Phải tự nhận diện lỗi này, hoặc coi mọi lỗi sau khi đã gửi COMMIT là UNKNOWN.
  - Phá còn lại (kỳ vọng): phá 3 (trigger sửa trường sau ghi) bị bắt nhờ bước **đọc lại** sau COMMIT và so với yêu cầu (EAIS C7: `pipeline.go:935-946`); phá 5, không có FORCE thì vai chủ bảng bỏ qua RLS ⇒ ca cách ly đỏ (EAIS bật FORCE: `db/migrations/0004_phieu_chenh_lech.sql:105`).
  - `platform/pgstore/pgstore.go:55-61` kiểm vai; `tenanttx.go:22`.
- **Mindset:** 📝 tóm tắt video B, không phải lời QIT: "AI không bao giờ tự nói 'đã đặt'" (`qit/04:81`).

### L2.3
- **Hiểu:**
  - Chỗ chặn nằm ở host, không ở model.
  - Chữ rời máy phải đi qua đúng một cửa, và vết phải che chuỗi nhạy cảm.
- **EAIS:**
  - Thân request không có trường tenant (`cmd/eais/server.go:72`). Gửi tenant thì trả 400 (`server_test.go:238-240`).
  - Câu hỏi giống bí mật không được gửi tới model (`app.go:596-610`).

### L3.1
- **Hiểu:**
  - Trần bước do mình đặt.
  - Mẫu lặp A,B,A,B phải bắt được.
  - Mỗi lời gọi tool có đúng một kết quả.
  - Tóm tắt có thể làm mất lịch sử.
  - Mỗi bước đúng 99 % thì sau n bước chỉ còn khoảng 0,99ⁿ.
- **Đối chứng:**
  - fantasy: vòng trong ở `agent.go:943`, chỗ dừng ở `:1077-1079`.
  - dew không có trần bước trong một lượt; ở tầng lệnh thì có `MaxRepairs` và `MaxDuration` (`dew/internal/loop/loop.go:72-76`).
  - EAIS không cài route AGENT (`ask.go:318-321`).
- **Mindset:** LT 🎙 "keep looping on this eval until everything is 10 out of 10" (`lt/06:24`). 💡 Người ghi thấy câu này căng với QIT 🎙 "cố tình nó overfit" (`qit/02:60`, nói về benchmark của hãng): leo đồi trên một bộ eval dễ thành overfit vào chính bộ đó.

### L3.2
- **Hiểu:**
  - Câu hỏi chỉ đọc mà mất vết thì không giao câu trả lời.
  - Lệnh ghi đã COMMIT mà mất vết thì vẫn báo kết quả, kèm cờ.
- **EAIS:**
  - Chỉ `/v1/ask` có luật "không vết không giao" (`server.go:259`).
  - `/v1/commands` vẫn giao kết quả, chỉ bỏ `trace_id` (`:419-424`).
  - Bộ đếm mất vết chỉ được in lúc tắt tiến trình (`main.go:259`).
  - Vết không bao giờ ghi đè (`platform/pgstore/vet.go:8-12`, `:88`).
  - Phá còn lại (kỳ vọng): phá 3, test phải cố tình tạo lượt hỏng rồi kiểm lượt đó có vết; phá 4, gọi lại cùng `message_id` trả câu đã lưu nên chỉ 1 lời gọi model; phá 5, tenant B đọc vết của A phải ra 404 (không lộ vết có tồn tại). EAIS có route `GET /v1/trace/{id}` sau xác thực (`server.go:84`) và trả 404 cả khi không có vết lẫn khi vết của người khác mà người hỏi không có toàn quyền (`server.go:553-564`).

### L4.1
- **Hiểu:**
  - MCP không tự kiểm quyền nghiệp vụ.
  - Tiến trình con có thể nhận toàn bộ biến môi trường của tiến trình cha.
  - Chữ Instructions từ server là chữ từ ngoài vào.
- **Đối chứng:**
  - EAIS không có MCP, vì cổng §19 (`CLAUDE.md:855,871-872`).
  - Ở dew: env của tiến trình cha lọt sang tiến trình con stdio (`internal/agent/tools/mcp/init.go:1212`); Instructions ghép thẳng vào system prompt (`internal/agent/agent.go:291-320`).
  - Spec hiện hành 2026-07-28 là không trạng thái (R1, AU2).
- **Mindset:** QIT 🎙 "đang lây hoay để đi ra một cái chuẩn" (`qit/01:32`).

### L4.2
- **Hiểu:**
  - Mô tả tool cũng là một brief.
  - Skill là lớp mềm.
  - Cổng thật phải là cổng máy, và phải đã từng đỏ.
  - Phá 1 (kỳ vọng): kho trong RAM không có khoá chống trùng ⇒ gọi 2 lần ra 2 phiếu ⇒ đỏ. Chống trùng là việc của tool, không phải của model (cùng bài L2.2).

### L5.1
- **Hiểu:**
  - Quyết định dựa trên cổng ghi sẵn từ trước.
  - Đảo thứ tự nhãn thì kết quả đổi, đây là thiên vị vị trí.
  - Lỗi thường không nằm ở tầng phân loại.
- **EAIS case S4** (`docs/ROADMAP-RAG.md:648-656`) `[số của repo]`:
  - luật thuần: 4/30;
  - dò chỉ mục: 23/30, với 0 lời gọi model;
  - model quyết định có kiểu (B2 / B3; `qit/07:80` gọi là Jev): 24/30, thiếu 2 câu;
  - dò chỉ mục rồi mới gọi model (B4): 25/30, thiếu 1 câu để qua cổng "giảm ≥ 30 % lỗi" `[SUY RA: B1 sai 7, giảm 30 % ⇒ cần 26/30]`.
  - Lời dặn của nguồn (`qit/07:85-90`): bản luật cho ra 23/30 có lỗi; lỗi thật nằm ở **cấu hình quyền và tìm tài liệu**.
- **Code EAIS:** `intelligence/intent/intent.go:410` (`Classify`), `core/pipeline/du_phong_s4.go:15-48`.

### L5.2
- **Hiểu:**
  - Độ tin model tự khai ≠ độ đúng.
  - Ngưỡng chọn trên một nửa bộ, kiểm trên nửa kia.
  - Vùng "chuyển người" do luật quyết.
- **Mẫu tham chiếu:** `jev-research/typesafe-playground/lib/routeStep.ts:102-106`.
- **EAIS:** `intelligence/models/decide.go:19-20` ghi rằng xác suất không phải chắc chắn, ngưỡng phải chọn trên bộ có nhãn. Hàm này chưa có nơi gọi ngoài test.

### L5.3
- **Hiểu:**
  - Tiền phải ghi theo vai.
  - Không bao giờ lùi sang model chưa đo.
  - Bật một vai model cần 2 chìa.
- **EAIS:**
  - Usage cả lượt ghi dưới **một** tên model (`server.go:319`). Đây là chỗ EAIS mù tiền **theo vai**: usage của viết lại và của sinh câu ghi chung dưới một tên model (`app.go:649-658`).
  - Bật vai cần 2 chìa: `app.go:136-171`.
  - Cổng AST: `cmd/eais/unit_test.go:209`. Cổng này không soát kết quả hàm dựng model được đem đi đâu (`:206-208`).
- **Mindset:** theo bản ghi (🎬) của video 28/10, slide của QuânIT nêu câu hỏi « What is good? »: tốt là "phù hợp nhất" với ngữ cảnh và chi phí (`qit/14:26,127-132`).

### L6.1
- **Hiểu:**
  - Lọc quyền phải đứng trước **cả** bước tính IDF và ngưỡng.
  - Tổng IDF ≠ BM25.
  - RRF làm được mà không cần embedding.
  - Phải có luật phá hoà điểm.
  - Đọc quyền lỗi thì đóng lại, không trả gì.
- **EAIS:**
  - `Retrieve` (`intelligence/rag/rag.go:755`); visible / servable (`:699-720`); `idfScore` là tổng log(1 + N/df) (`:1083-1091`).
  - `rrfK = 60` (`semantic.go:52`); biết im theo `MinScore` (`semantic.go:206-212`).
  - Khi `MinScore > 0` thì luật "chủ đề" bị bỏ qua (`rag.go:818-820`).
  - Nạp dữ liệu: `cmd/eais/app.go:452-527`. Test: `TestRetrievePhamViKhongLo` (`phien_ban_test.go:122`).
- **Nhánh nền của EAIS chỉ dùng từ khoá:** `evals/baseline/baseline.go:69`; `DefaultTopK = 10` (`:32`).
- **Mindset:** QIT 🎙 "garbage in garbage out" (`qit/02:10`).

### L6.2
- **Hiểu:**
  - Kiểm id và kiểm số **không** kiểm được nghĩa.
  - Nhét trọn kho chỉ rẻ hơn tới một điểm hoà vốn.
  - Bảng 2×2 tách được lỗi truy hồi khỏi lỗi sinh câu.
- **EAIS:**
  - `Bound` chỉ kiểm id có nằm trong ngữ cảnh (`reliability/validation/knowledge.go:306-327`).
  - Bản nháp sai số rơi vào `fallback_unverified` (`ask.go:841`).
  - Lệnh nằm trong tài liệu bị **cổng nạp** chặn: `TestTaiLieuNhiemLenhKhongThanhBangChung` (`intelligence/rag/cong_tiem_lenh_test.go:104`).
- **Mẫu `answer`:** điểm hoà vốn khoảng 23.090 token (`answer/ingest/migrations/0003_model_pricing.sql:10-14`) `[số của repo]`.

### L7.1
- **Hiểu:**
  - So từng câu bằng McNemar.
  - Dưới 10 cặp lệch thì INCONCLUSIVE.
  - Bộ giữ lại chỉ chạy một lần.
  - Nhánh nền chính là đường S0 → S10 anh tự lắp.
- **EAIS:** McNemar một phía (`evals/g7.go:284`, `:315`); ADR-0006.

### L7.2
- **Hiểu:**
  - Người chấm cũng phải bị đo bằng lỗi cài sẵn.
  - Agent có thể đổi hành vi khi biết mình đang bị chấm.
  - Băm `cases/` và `runs/` trước khi chạy: ai sửa thì băm lệch, `kiem` ra 2.
- **Ca thật:** chuỗi soát O2 → O5 trong `../nguon/bao-cao-agent/`. Mọi tệp tổng hợp đều bị KHONG-DAT ở lần soát đầu.
- **Mindset:** LT 🎙 "…agents can actually tell and when they do they change their behavior" (`lt/06:19`).

### L7.3
- **Hiểu:**
  - Chấm agent theo kết cục trong DB.
  - Agent tự sinh khoá thì mất tác dụng chống trùng.
  - Không giữ giao dịch DB trong lúc gọi model.
- **Nguồn:** OmniHub `bases/skills/postgres-sql-thuan/SKILL.md:92`; `bases/skills/chaos-thu-hong-co-chu-dich/SKILL.md:171`.

### L8
- **Mindset:** LT 🎙 "…you're just going to waste a lot of tokens" (`lt/01:75`).

---

## 4. Bảng phủ, sau audit 06/11

Đã soát ở AU5B (06/11): 7/7 hàng trỏ đúng bài trong phiếu.

| Nhóm | Phủ ở bài |
|---|---|
| 📝 Slide "Satellite systems" (ChatGPT tả lại, `qit/03:21-38`): AI model / Tools / MCPs / Router / RAG / Skills / Recursive training | L0 / L2 / L4 / L5 / L6 / L4.2 + Buổi 0 / L8 (đóng) |
| 5 năng lực | 1: cổng ghi trước + nhánh nền (khuôn chung, L1.1, L5.1) · 2: L1.3 phần A và B, L4.2 · 3: Buổi 0, L2–L4 · 4: L0.2, L7.2 · 5: cột "kiểu hỏng → ca" + ratchet ở L0.2 + Buổi 5 |
| 7 chủ đề | Agent Verification: L7.3, L7.2 · Deterministic tool execution: L2.2, L7.3 · Model routing: L5.3 · Retrieval engineering: L6.1, L6.2 · Evidence-based workflows: L3.2, L6.2 · Compute-aware: L0.2 (tiền), L5.3, L3.1 · Agentic RAG: L7.1 |
| Mindset | cổng 9 câu, ai ký: L1.1 · brief 5 yếu tố, nhắc lại: L1.3 B · điều tra chỉ đọc: Buổi 3 · kiểu hỏng → ca: khuôn chung + `SO.md` · eval đặt tên tự nhiên: L7.2 |
| Luồng EAIS | S0–S1: L2.3 · S2: L1.1 · S3, S6: L1.2 · S4: L5.1 · S5: L5.1, L6.1 · S7: L1.3, L6.2 · S8 + lùi: L6.2 · S9: L1.2, L6.2 · S10: L3.2 · C0–C7: L2.2 · nạp: L6.1 phần 0 · RLS: L2.2 · 2 chìa + AST: L5.3 · tiền theo vai: L5.3 · McNemar / bộ giữ lại: L7.1 |
| Còn đóng | vector, RRF với vector, rerank (L6.3); logprobs / Jev, decision model chạy tại máy (L8); `TypedClaims` của w-prov (chưa commit) |
| Bỏ có chủ đích | cầu chat; HTTP + xác thực dev (nền backend); Migrate / Ready, WIN ratchet của tenant mẫu |

---

## 5. Nhật ký audit 06/11

Bản soát nằm ở `../nguon/bao-cao-agent/AU1..AU4`; lượt sửa theo `AU5B` (hai vòng) xem dòng đầu tệp.

| Lỗi audit bắt | Mức | Đã sửa ở đâu |
|---|---|---|
| Phiếu lộ đáp án: dòng "Hiểu:", §1, §2, con số ở L5.1 (AU2 #1) | CHẶN | Tách phiếu / đáp án; Đoán của L0.1 làm ở Buổi 0 trước khi đọc |
| L6.1, phép phá "chấm rồi lọc" sẽ xanh giả (AU2 #2) | CHẶN | Đổi sang phép phá 3: kết quả y hệt khi kho có / không có đoạn ngoài quyền |
| L0.2, phép phá 1 và 4 không đỏ được với người giải giả (AU2 #3) | CHẶN | Thêm người giải (b) gọi model thật |
| L5.2, L5.3 không có nguồn điểm (AU1 P1, AU2 #9) | CHẶN | Điểm = tỉ lệ đồng thuận / 5; so với `tin` tự khai; đo 2 model |
| Cổng 9 câu, ai ký độ chính xác (AU3 #1, #2) | NÊN | L1.1 bước 0 + `sla.md` + 2 phép phá |
| Brief 5 yếu tố, nhắc lại, điều tra chỉ đọc (AU3) | NÊN | L1.3 phần B; Buổi 3 |
| Kiểu hỏng → ca, câu khép (AU3) | NÊN | Khuôn chung + `SO.md` |
| Hooks fail-open; deny bị lách bằng Bash; cú pháp `Edit(/core/**)` (AU1, AU2, AU4) | NÊN | Buổi 0, phép phá 1–3 |
| `GOTOOLCHAIN=auto` âm thầm đổi Go; pgx mới đòi Go 1.25 (AU2 #5) | NÊN | Buổi 0; L2.2 ghim pgx v5.5.5 hoặc lib/pq |
| Phép phá dựa vào model thật "chịu sai" (AU2 #6) | NÊN | Model giả (L0.1); các phép phá ở host chạy trên model giả |
| Vai `tool` → 400 (AU2 #7) | NÊN | §2, L2.1 phép phá 4 |
| Không có đơn giá: "mù tiền" (AU2 #8, AU4 #8) | NÊN | Đơn giá giả định trong `.env`; L0.2 phép phá 7; L5.3 tiền theo vai |
| Dịch vụ chậm, trần tổng (AU1 P4, AU4 #1) | NÊN | L0.1 phép phá 4 |
| Chữ rời máy, che vết (AU1 P5, AU4 #11) | NÊN | L2.3 |
| 2.7 ngữ cảnh / tóm tắt; mỗi lời gọi một kết quả (AU1 P6, AU4 #23) | NÊN | L3.1 |
| Mất vết với lệnh ghi (AU4 #9); `message_id`; trace chéo tenant | NÊN | L3.2 |
| MCP: bắt tay; env; Instructions (AU2 #16, AU4 #21) | NÊN | L4.1 |
| Cắt đoạn; RRF không cần vector; phá hoà; nhánh nền cùng k; quyền đọc lỗi (AU1 P2, P3, P11; AU4 #10, #14, #19) | NÊN | L6.1 |
| `Bound` / `Fidelity` không kiểm nghĩa; bảng 2×2; nhét trọn; đường lùi; chấm lùi về đoạn vàng (AU1 P8, P9, P11; AU4 #2, #3) | NÊN | L6.2 |
| Lắp S0 → S10; McNemar dưới 10 cặp lệch; bộ giữ lại chạy một lần (AU1 P10, P15; AU2 #14; AU4 #6) | NÊN | L7.1 |
| Phép phá L7.2 / L7.3 không có cơ chế để đỏ (AU2 #11, #12) | NÊN | Thay bằng băm `cases/` / `runs/`, timeout rồi gọi lại, agent tự sinh khoá, `idle in transaction` |
| Đáp án L2.3 trỏ sai test (AU2 #17) | NÊN | §3 L2.3 và L6.2 |
| Ca âm chấm bằng khớp chuỗi (AU2 #13) | NÊN | L1.3: chấm theo tiêu chí |
| Bảng §7 cũ nói quá ở hơn 12 dòng (AU1 §D) | NÊN | Thay bằng bảng §4 ở đây; vẫn chưa soát lại |
| Số kiểu Việt, float, overfit, 0,99ⁿ, đảo thứ tự nhãn (AU3 P7, AU4 #16, #17) | CÓ THỂ | L1.1, L3.1, L5.1 |
