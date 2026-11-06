# D1 — V1: phần mềm bọc sát lõi model (trạng thái · gom ngữ cảnh · khuôn đầu ra · kiểm đầu ra · đường lùi · phân luồng)

Nhãn: `[ĐỌC]` thấy trong mã (kèm `tệp:dòng`) · `[SUY RA]` suy luận, chưa chạy · `[ĐO]` lệnh tôi vừa chạy (chỉ `git grep`/`grep`, không chạy mã) · `[dẫn R1]` điều R1 ghi, tôi không mở lại nguồn ngoài.
Mọi `tệp:dòng` EAIS dưới đây tôi tự đọc bằng `git show f24c0e9:<path> | sed -n`. Ngoại lệ ghi `[w-prov]` = cây chưa commit `opensource/eais-wt/w-prov` (HEAD vẫn `f24c0e9`), đọc trực tiếp.
Không chạy test/dịch vụ; không mở `holdout*`, `.env*`, dữ liệu khách.

## 1. Bản chất

V0 là một hàm xác suất chữ→chữ: không giữ trạng thái giữa hai lần gọi, cửa sổ đọc hữu hạn, đầu ra là chữ tự do, và nó không có phép thử "đúng/sai" bên trong `[SUY RA]`, `[dẫn R1 1.1, 1.4]`. V1 tồn tại để bù đúng sáu giới hạn đó bằng code tất định của mình: (a) không nhớ → host tự lưu rồi gửi lại; (b) cửa sổ hữu hạn → code chọn cái gì được vào; (c) chữ tự do → ép khuôn để máy đọc được; (d) không biết đúng → code kiểm những gì máy kiểm được; (e) có thể chậm/hỏng → đường lùi tất định; (f) nhiều câu hỏi không cần model → phân luồng trước khi gọi.
V1 giải được: mọi điều kiểm được bằng quy tắc máy trên thứ nó đang cầm (id có nằm trong ngữ cảnh không, số có nằm trong bằng chứng không, JSON có đúng khuôn không, hết giờ chưa).
V1 KHÔNG giải: (1) **đúng khuôn ≠ đúng nghĩa** (id hợp lệ gắn lên chữ lạc đề vẫn qua, xem §4 H1); (2) đoạn đưa vào có phải đoạn ĐÚNG không (V2b); (3) hành động có tác dụng thật (V2a); (4) tỉ lệ đúng trên cả tập câu (V3). Nó chỉ kiểm từng lượt, bằng thứ có trong tay lượt đó.

## 2. Luồng một request qua V1 (đường RAG tri thức; main `f24c0e9`)

```
host(conversation_id,message_id,text) -> S0 kiểm vào -> S2..S5 luật (KHÔNG model) -> switch route
   route số liệu/CALC: mẫu câu + Fidelity+BindClaims (0 lời gọi model)
   route RAG:  [lớp viết lại <- lịch sử RAM]? -> Retrieve k=3 -> lọc S7 -> đóng gói thẻ -> S8 Generate
               S8 = answerFallback{ model (<=10s) | Extractive }  -> S9 Bound+Fidelity+Forbid*+Subjects
               S9 đỏ -> mẫu "fallback_unverified"   S9 xanh -> citations -> mẫu câu -> S10 vết + ghi lịch sử
```

| bước V1 | `tệp:dòng` (đã tự kiểm) | làm gì |
|---|---|---|
| Kiểm vào | `core/pipeline/ask.go:118`, `validateRequest :1617-1629` | text rỗng / >2000 rune / NUL / thiếu `conversation_id`,`message_id` → `FaultInput`; không gọi model |
| Phân luồng | `ask.go:147` (`Classify`), `:200-201` (`router.Route`), `:251` (`switch plan.Route`), `:318-321` (default → `FaultCode`) | luật tất định quyết route; route chưa cài chết to, không âm thầm trả lời |
| "Cần model?" | `core/contracts/contracts.go:236-243` (`NeedsModel`) | **chỉ phục vụ vết**: `[ĐO]` `git grep NeedsModel` ngoài test = 4 dòng, đều ở `observability/traces/step.go:299,383,397,411`. Luật "route số liệu không gọi model" được ép bởi CẤU TRÚC `switch`, không bởi hàm này |
| Route thật sự tới model | `ask.go:792`; `cmd/eais/app.go:595-598` | `[ĐO]` chỉ **1** chỗ gọi `Model.Generate` ngoài test (`ask.go:792`). HYBRID có `NeedsModel()==true` nhưng `answerFallback` trích nguyên văn khi `req.Hybrid` (`app.go:596-598`) |
| Trạng thái hội thoại | `hoi_thoai.go:43-47` (giao diện), `:237-300` (`MemoryHistory`), `:49` (3 lượt), `:303` (cắt 1000 rune), `ask.go:352-354` (chỉ ghi route RAG), `app.go:143,644-646` | "nhớ" = bộ nhớ RAM 1 tiến trình, khoá tenant+người hỏi+hội thoại. Chỉ đọc ở `hoi_thoai.go:81` cho **lớp viết lại**; `models.Request` (`models.go:16-27`) không có trường lịch sử ⇒ model trả lời **không thấy** lịch sử |
| Gom ngữ cảnh | `ask.go:41` (`knowledgeK=3`), `:716` (Retrieve), `:757-781` (lọc theo `AsksOf`), `:783-785` (điền `Values`), `intelligence/rag/rag.go:197` (`maxGroup=1200`) | top-3 đoạn, mỗi đoạn ≤1200 ký tự. Đoạn mang số liệu bị tính `Values` để S9 đối chiếu |
| Đóng gói cho model | `intelligence/models/chat.go:54` (`chatSystem`), `:65-79` (`tagRe`,`packEvidence`), `messages.go:82-94` | lời dặn hằng số đứng trước; mỗi đoạn trong thẻ `<bang_chung id nguon>`; thẻ giả trong nội dung bị vô hiệu |
| Khuôn đầu ra | `chat.go:91-98` | yêu cầu `{"answer","evidence_ids"}`; sai khuôn → giữ chữ thô, KHÔNG claim, KHÔNG `Refused` ⇒ S9 chặn; `answer` rỗng = `Refused`; **một claim cho cả câu** (`:98`) |
| Đường lùi | `app.go:158` (lắp), `:579` (`answerBudget=10s`), `:595-624` (`Generate`), `:627-643` (`unusable`), `models.go:53-86` (`Extractive`) | model lỗi / hết giờ / sai khuôn (`Bound`) / câu có bí mật / hạn lượt không đủ ⇒ trích nguyên văn đoạn đầu. Usage chỉ tính lời gọi thật (`app.go:554-562`) |
| Kiểm đầu ra (tri thức) | `ask.go:805` (Refused), `:832-836`, `:846`, `:852-855`; `reliability/validation/knowledge.go:306-327` (`Bound`), `numeric.go:24-51` (`Fidelity`), `subject.go:29` (`Subjects`) | id có trong ngữ cảnh → số/mã có trong bằng chứng → không lượng nghiệp vụ → đúng đối tượng. Một vi phạm chặn CẢ câu |
| Kiểm đầu ra (số liệu) | `ask.go:659-669`; `binding.go:45-95` | câu do MẪU dựng; `Fidelity` + `BindClaims` 6 chiều. Model **không có mặt** ở đây ⇒ đây là kiểm code-của-mình, không phải kiểm model |
| Vết/chi phí | `app.go:540-572` (`meteredModel`,`countUsage`), `server.go:269` (`recover`) | mỗi lời gọi (kể cả lỗi) cộng vào usage của lượt |

`[w-prov]` thêm khuôn có kiểu: `models/che_do.go:50-67` (`typedDraft` đọc `{"claims":[{kind,text,evidence_ids}]}`), `core/pipeline/che_do.go:16-33` (`typedBody`), `validation/y_co_kieu.go:23-51` (`TypedClaims`), cổng tắt khi câu/lịch sử mang số `ask.go:720,726,735`. Tức: **chế độ chuyên gia bật/tắt theo nội dung TRẠNG THÁI** — V1 nối hai mảng với nhau vì S9 không kiểm được nghĩa của "mức đó là chuẩn".

## 3. Đối chứng

| mảng | EAIS (main) | `answer` (C1, chính chủ) | `typesafe-playground/lib/routeStep.ts` (jev-research) | `dew` |
|---|---|---|---|---|
| trạng thái | RAM, 3 lượt, chỉ cho lớp viết lại (`hoi_thoai.go:49,237`) | DB, 30 tin thật vào prompt, trần 24.000 ký tự (`flow.go:47,62`, `promptHistory :611`); retry cùng `message_id` trả LẠI nguyên câu (`flow.go:256`) | trạng thái là một object `RouterState` đi vào/đi ra mỗi bước, có `log`, trần 20 bước (`routeStep.ts:25-37`) | tin trong DB, tóm tắt bằng model khi sắp đầy (`agent.go:1458-1476`, `:2005`), tóm tắt gắn nhãn nguồn (`:2515`) |
| gom ngữ cảnh | k=3 đoạn đã lọc quyền/phiên bản, ≤1200 ký tự/đoạn | 20 đoạn, hoặc **nhét trọn** corpus ≤120.000 ký tự (`flow.go` + `strategy.go` theo C1) | tập ứng viên do LUẬT dựng trước (`routeStep.ts:41-64`) | tự tóm tắt khi `remaining <= threshold` |
| khuôn đầu ra | JSON `{answer, evidence_ids}`, một claim/câu | chữ tự do nguyên văn (HALLU=0, `WORKFLOW.md:176-193`) | model chỉ **chọn trong tập đóng** — đúng khuôn = đúng nghĩa theo cấu tạo | chữ tự do + tool call |
| kiểm đầu ra | Bound+Fidelity+Forbid*+Subjects (mã kiểm số) | **không** kiểm số/mệnh đề; chỉ kiểm `stop_reason=max_tokens` và chữ rỗng (`adapter.go:64-76`) | kiểm lại thuộc tập + chính sách SAU model (`routeStep.ts:129`) + cổng độ tin 0,85 (`:10,106`) | không kiểm nghĩa |
| đường lùi | `Extractive` tất định (`app.go:621`) | không có (lỗi → 502 có nhãn) | hỏi lại (`needs_clarification`), không đoán | thử lại/tóm tắt |
| tất định | không đặt temperature (`chat.go:27,39` = nil) | ép `temperature=0` từ 16/09 (`0013_llm_temperature.sql:25-27`) | không lấy mẫu, đọc xác suất nhãn | — |
| prompt cache | `[ĐỌC]` thân yêu cầu Chat không có trường cache và usage chỉ đọc prompt/completion (`chat.go:104-134`); lời dặn hằng số đứng đầu nên *có thể* cache tiền tố, nhưng không ai xin | **có**: `CacheableSystem` (`flow.go:406`) → `cache_control` (`adapter.go:28-33`); khung prompt là hằng số để khóa cache | — | — |

Đúng/sai/đánh đổi:
- `answer` đúng ở **kinh tế**: kho nhỏ + nhét trọn + cache rẻ hơn truy hồi tới điểm hoà vốn (~23.090 token theo bảng giá của repo, `0003_model_pricing.sql:10-14`, `[số của repo, chưa chạy lại]`). Nó sai ở **tin cậy** ở mức chủ repo tự biết: "1.602.000" bị đọc thành "1.600.000" (`0013_llm_temperature.sql:10-12`) và cổng kiểm số mới chỉ "được nhắc" (`:21-22`). HALLU=0 là lựa chọn có chủ đích, giá phải trả là không có V1-kiểm.
- EAIS đúng ở kiểm số có mã, trả giá bằng độ phức tạp (hàng nghìn dòng validation) và bằng việc **kiểm chỉ ở mức "có trong bằng chứng"**, không ở mức nghĩa.
- `routeStep.ts` cho thấy cách rẻ nhất để làm "đúng khuôn = đúng nghĩa": thu hẹp đầu ra về tập đóng do code dựng. Dùng được cho phân loại/chọn đường, KHÔNG dùng được cho câu trả lời văn xuôi, nơi EAIS buộc phải kiểm hậu kỳ.
- `dew` chọn **tóm tắt bằng model** để giữ trạng thái dài; EAIS chọn **cắt cứng 3 lượt** và để mất ngữ cảnh khi khởi động lại. Tóm tắt giữ được nhiều hơn nhưng bản tóm tắt chính là chữ model viết, nên dew phải dán nhãn "không phải chỉ dẫn" (`agent.go:2508-2526`, `[dẫn C3]`).

## 4. Hỏng ở đâu, đo bằng gì

Đã chứng minh = có lệnh tái lập. Mới nghi = kèm cách kiểm.

**Đã chứng minh (đọc mã + `git grep` tôi chạy)**
- **H0 [ĐO]** `ContextPackage.Chars` và `.Dropped` không ai gán: `git grep -n '\bChars\b' f24c0e9 -- '*.go'` = 1 dòng (khai báo, `contracts.go:444`); `Dropped` chỉ là kiểu + 2 chuỗi "chưa xuất" ở `step.go:375-376`. ⇒ "ngân sách ngữ cảnh" của đường tri thức không phải ngân sách token mà là `k=3 × ≤1200 ký tự`; `ContextPackage{Evidence: ev}` ở `ask.go:834` chỉ là vật chứa để gọi `Fidelity`. Lệch với `00:92` (xem §8).
- **H1 `Bound` chỉ kiểm id tồn tại, không kiểm chữ** (`knowledge.go:316-325`). `TestBound` (`knowledge_test.go:50-65`) có 3 ca xấu (không claim / không id / id ngoài ngữ cảnh), **không có ca "id hợp lệ + chữ lạc đề"**. Mutant tái lập: thêm ca đó, kỳ vọng hiện tại là PASS (tức là lỗ), `go test ./reliability/validation -run TestBound`. (B1 M1 nêu ca tương đương cho chế độ w-prov.)
- **H2 `Fidelity` đối chiếu số với MỌI đoạn, không với đoạn claim dẫn** (`numeric.go:128-151`; gói truyền vào `ask.go:834` là toàn bộ `ev`). Số trần không đơn vị chỉ cần bằng một số bất kỳ trong bất kỳ đoạn nào (`:133-138`). Hệ quả `[SUY RA]`: model dẫn đoạn A nhưng nói con số của đoạn B vẫn qua. Cách kiểm: hai đoạn, A chứa "30 ngày", B chứa "5"; draft dẫn B nói "5 ngày... 30" → xem S9.
- **H3 một claim cho cả câu** (`chat.go:98`): `subject.go:27` tự khai "gộp MỌI đoạn được claim dẫn thành một nguồn ... một đoạn đúng đối tượng 'che' đoạn sai". Hạt kiểm là CÂU, không phải mệnh đề.
- **H4 hai tầng lùi không nối nhau.** `unusable` chỉ xét lỗi gọi + `Bound` (`app.go:627-643`). Bản nháp sai SỐ chỉ lộ ở S9 sau đó và rơi vào mẫu `fallback_unverified` + `OutcomeSystemFailure` (`ask.go:841`), **không thử lại bằng `Extractive`**; `models.go:51` tự ghi "chặn hẳn cần S9 thử lại với đoạn đầu ... (pipeline)" — chưa làm. Lượt có model + 1 số thừa ⇒ người dùng nhận câu từ chối chung dù nguyên văn đoạn đầu có thể đúng.
- **H5 `Bound` là lưới an toàn cho một lỗi khác**: `cited[0]` ở `ask.go:855` sẽ chỉ số vượt nếu `draft.Claims` rỗng; chỉ `Bound` (chạy trước ở `:833`) chặn. Panic được `recover` ở `server.go:269` biến thành `FaultCode` — vẫn có vết nhưng là 500.
- **H6 trạng thái mất khi khởi động lại, không lỗi** (`app.go:644-646` tự ghi `shortcut`): `hasHistory` trả false (`hoi_thoai.go:178`) ⇒ câu "còn X thì sao" bị coi như mở đầu hội thoại. Trần 10.000 hội thoại quét O(n) khi đầy (`hoi_thoai.go:241,275-284`).
- **H7 `message_id` không dùng để khử trùng**: `[ĐO]` trong `core/pipeline` chỉ 2 chỗ (`ask.go:474` Replay, `:1623` kiểm NUL); `cmd/eais/server.go:76,240` chỉ chuyển tiếp. Gọi lại cùng `message_id` chạy lại cả lượt (có thể ra câu khác nếu bật model). `answer` thì trả lại câu đã lưu (`flow.go:256`). Cầu chat có thể đã chặn ở trên — **chưa kiểm** (thuộc B4).
- **H8 [w-prov] trần thật của lời gọi model ≠ tên hằng số**: `app.go:611` đặt `answerBudget=600s` nhưng `Chat` không gán `Client` ⇒ `caller.post` dùng 60 s/lần (`caller.go:49`), `MaxRetries` mặc định 2 (`embed.go:60`) ⇒ trần thực ≈ 3×60 s + backoff `[SUY RA]` số học; `server.go:65` `askTimeout=660s`. Main thì `answerBudget=10s` (`app.go:579`) nên không dính. Phá: `httptest` chậm 61 s qua `NewAnswerer`.
- **H9 không đặt temperature** (`chat.go:27,39`): cùng câu có thể ra hai bản nháp khác. Đây là lựa chọn hợp lệ nếu API mới từ chối tham số `[dẫn R1 ghi chú 2]`, nhưng đồng nghĩa một lần chạy xanh không chứng minh gì (cần pass^k).

**Mới nghi**
- **N1** `NeedsModel` có `RouteAgent` (`contracts.go:238`) nhưng `TestRouteKindDuMuoiHaiVaNeedsModel` (`fault_test.go:53`) theo B1 không kiểm hàng đó; tác động nhỏ vì route chưa cài (`intent.go:266-267`). Kiểm: đổi dòng 238, chạy test.
- **N2** token vào không được đo TRƯỚC khi gọi (chỉ `Usage` sau, `app.go:554-562`). `[w-prov]` mở rộng bảng/đoạn kề (B1 §3.3) ⇒ ngữ cảnh to hơn mà không có cổng trần. Kiểm: đặt cờ w-prov, đếm `InputTokens` theo `usage`.
- **N3** chưa có số "tỉ lệ `fallback_unverified` / lượt có model" — không đếm được = không thấy (luật lõi: coi như đang hỏng). Cách kiểm: đếm `template`+`outcome` trong vết đã lưu.

## 5. Vì sao vòng ngoài kế tiếp phải tồn tại

- **Sang V2b (RAG/router/quyết định):** V1 chỉ kiểm thứ được đưa vào. Nếu truy hồi đưa nhầm đoạn, `Bound` và `Fidelity` vẫn xanh (câu trung thành với đoạn sai). R1/C2 có một cặp số của repo khác: Faithfulness cao + Hit thấp `[số của repo, chưa chạy lại; O3 #50: diễn giải chưa ai phân xử]`. Việc *tìm đúng đoạn, lọc quyền trước khi chấm, biết im* là phần mềm khác.
- **Sang V2a (hành động):** V1 kiểm CHỮ. Lệnh ghi DB/đặt vé cần khoá chống trùng, giao dịch, đọc lại sau ghi, quyền — kiểm câu "đã đặt" không kiểm được việc đã đặt thật.
- **Số liệu có thẩm quyền:** V1 chặn số lấy từ tài liệu (`ask.go:697-704`, `ForbidDimensions` `ask.go:835`) nhưng không *sinh* được số; số phải đến từ truy vấn tất định (`ask.go:496-508`).
- **Sang V3:** V1 phán từng lượt. Câu hỏi "tỉ lệ đúng là bao nhiêu, đổi V1 có tốt hơn không, ai ký" cần bộ ca, nhánh nền, k lần, đột biến, người chấm — V1 không tự chứng minh được chính nó (`[SUY RA]`; ví dụ H1: không test nào bắt, là lỗ chỉ V3 lộ ra).

## 6. Mindset gắn với vòng

- QIT 🎙 "cái AI model nó chỉ nằm ở giữa thôi" (`quan-it/docs/03-phan-mem-quanh-model.md:5`) ↔ §2: model chỉ một ô giữa S7 và S9.
- QIT 🎙 "mình sẽ tối ưu cái phần context" (`quan-it/docs/03-phan-mem-quanh-model.md:85`) và 🎙 "gom hết cái đống thông tin đó mới quăng qua cho cái con model" (`:92`) ↔ gom ngữ cảnh là việc của hệ, không của model.
- QIT 🎙 "AI nó là noneterministic" (`quan-it/docs/02-bon-van-de-loi.md:27`) và 🎙 "hỏi 100 lần nó ra 100 con số khác nhau" (`:29`) ↔ H9: không đặt temperature, một lần xanh chưa là bằng chứng.
- QIT 💡 (người ghi, không phải lời QIT) "Phần tất định nằm ở code bọc quanh" (`quan-it/docs/07-jev-deterministic-ai.md:55`) ↔ chính là V1, nhưng nguồn đó nói về model quyết định (Jev), không về sinh câu.
- LT 🎙 "onboarded like 5 seconds ago" (`lauren-tan/docs/01-duong-cong-tin-cay-va-vai-tro-moi.md:40`) ↔ `chatSystem` + thẻ `<bang_chung>` là bản brief cho người mới vào 5 giây.
- LT 🎙 "your agents can still forget" (`lauren-tan/docs/03-kien-truc-cho-agent-dune-va-5-lop-chan.md:83`) ↔ lời dặn trong prompt là lớp mềm; chỗ cứng là S9 (§2).
- LT 🎙 "you should consider that as a code smell" (`lauren-tan/docs/03-...md:96`) ↔ chế độ w-prov bị tắt khi lịch sử có số: một ràng buộc người phải nhớ → đẩy xuống code.
- TD 💬 (người ghi diễn đạt lại, không nguyên văn) "Kể đủ 1 → 2 → 3 rồi mới hỏi chặng 2" (`lauren-tan/docs/07-ket-noi-3-mindset-vao-luong-8-buoc.md:25`) ↔ H6/§2: model trả lời không thấy lịch sử; "mức đó" sống nhờ lớp viết lại, tức host phải kể đủ.
- EAIS: `CLAUDE.md:392` P2 "Deterministic shell around probabilistic core", `:424` P3 "Model output is a proposal, not truth", `:544` P10 (chọn miền lỗi trước khi đổi model). Luật lõi của chủ: "Đòi LỆNH, không nhận LỜI KHAI" — mỗi H ở §4 có mutant/lệnh.

## 7. 5 câu suy luận ngược

1. **Nếu model hoàn hảo (không bịa, nhớ vô hạn, luôn đúng khuôn) V1 còn cần không?** Còn, thu hẹp nhưng không biến mất: (a) *ai được đọc đoạn nào* do code quyết (`ask.go:716` truyền `pr` chỉ mang vai có capability; model không biết ACL); (b) tài liệu không phải nguồn của số nghiệp vụ dù model đúng (`ask.go:697-704`); (c) chi phí/độ trễ: trong 7 route đã cài (`intent.go:266-267`) chỉ RAG gọi model thật — HYBRID có `NeedsModel()==true` nhưng bị trích (`app.go:596-598`), 5 route còn lại `false` (`contracts.go:236-243`); (d) vết để tái lập (`Replay` `ask.go:464`). Phần co lại là kiểm khuôn và kiểm số.
2. **Bỏ `Bound` (`knowledge.go:306-327`) thì cái gì vỡ?** Hai thứ: câu không gắn bằng chứng được giao, và `cited[0]` (`ask.go:855`) chỉ số vượt khi claim rỗng → panic → `server.go:269` đổi thành 500. Dấu hiệu bắt: mutant xoá `known[id]`, `TestBound` ca "bằng chứng ngoài ngữ cảnh" phải đỏ (`knowledge_test.go:57`).
3. **Bỏ `answerFallback` thì sao?** Lượt RAG non-hybrid trả lỗi ngay khi model hết giờ/429/5xx (`ask.go:794-801`, `return err`) ⇒ 502 do bên thứ ba; HYBRID thì bỏ phần quy trình (`:795-799`). `Extractive` biến "model chết" thành "câu cứng nhưng đúng", đúng với mục tiêu "tin được kết quả" nhưng chỉ khi S9 sau đó không chặn (H4).
4. **Nếu host không gửi lại/không lưu lịch sử (đúng bản chất API không trạng thái) thì sao?** Câu nối tiếp mất chủ ngữ; EAIS giảm thiểu bằng lớp viết lại + RAM (`hoi_thoai.go:69`), và chấp nhận mất khi restart (H6). `[dẫn R1 1.1]`: mỗi lượt phải gửi lại toàn bộ lịch sử — EAIS chọn *không* gửi lịch sử cho model trả lời (`models.go:16-27`) để giảm bề mặt rò bí mật (`hoi_thoai.go:103`), `answer` chọn gửi (`flow.go:241`) và trả bằng token.
5. **Nếu ép đầu ra bằng JSON Schema (constrained decoding) thì `chat.go:91-98` còn cần?** Nhánh "sai khuôn" co lại nhưng không mất: `[dẫn R1 1.3]` vẫn lệch ở `refusal`/`max_tokens`, và Schema không ép được "id nằm trong ngữ cảnh" hay "số có trong bằng chứng". Cổng `finish_reason` ở `chat.go:127-134` giữ nguyên vai.

## 8. Chưa kiểm / không chắc

- Không chạy test, build, dịch vụ ⇒ mọi "test X phải đỏ" là suy từ đọc tên/thân test (đã đọc thân `TestBound`; chưa đọc thân `fault_test.go:53`).
- H2 chưa dựng ca; H8 chưa đo (60 s là đọc mã). `[w-prov]` chưa commit: có thể đã đổi sau lúc tôi đọc.
- Cầu chat (`cmd/chatbridge`) có thể đã khử trùng `message_id` / giữ lịch sử riêng (H7): chưa mở, thuộc B4.
- Chưa mở cách `server.go` dựng `conversation_id` thật từ host; chưa kiểm RLS/PG phía lưu vết.
- `dew`/`fantasy`: chỉ đọc `agent.go:1458-1476,2005,2515`; chưa kiểm cơ chế `afterSummary` đầy đủ. `answer`: dựa `flow.go`+C1, chưa đọc `strategy.go` lại.
- **Lệch với báo cáo trước:**
  - `00:92` ghi "S7 gói ngữ cảnh `ContextPackage` (`ask.go:510-522`)" — đó là đường SỐ LIỆU; đường tri thức không dựng `ContextPackage` có ngân sách (H0).
  - `00:146`/B1 D1 nói "chờ cổng LLM tới 10 phút" — đúng cho `[w-prov]` (`app.go:611`), main là 10 giây (`app.go:579`); cả hai không nói rõ bản nào.
  - `00:157` coi `answerFallback` là đường lùi cho "đúng khuôn ≠ đúng nghĩa" — thực tế nó chỉ lùi cho lỗi gọi + sai khuôn/id (`app.go:627-643`); lỗi nghĩa/số còn lại thành `fallback_unverified` (H4).
  - B1 §2 ghi `NeedsModel` "chỉ để vết đọc" — tôi xác nhận (`[ĐO]` 4 dòng); thêm: HYBRID `NeedsModel=true` nhưng app trích, nên predicate này là "có thể", không phải "chắc".
