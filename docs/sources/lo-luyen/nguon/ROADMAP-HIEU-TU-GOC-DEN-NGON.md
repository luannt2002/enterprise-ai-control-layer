# Roadmap hiểu AI từ gốc đến ngọn

> **Dành cho:** anh, đã quen backend Go và Postgres, tới giờ mới dùng AI qua prompt. Mục tiêu: hiểu **bản chất** trước, rồi mới ứng dụng (EAIS, Jev, agent, RAG…), để thoát lối nghĩ "code trước".
>
> **Một tệp này là đủ để đi:**
> 1. **11 keyword** ở mục ngay dưới: thứ tự học.
> 2. **Tầng 0 → Tầng 7**: hiểu, **không code** (Tầng 7 là mindset, kể cả la bàn 7.0).
> 3. **Tầng 8**: những thứ để sau.
> 4. **Thực hành**: chỉ khi đã hiểu.
>
> **Mỗi mục có số** (ví dụ `2.4` là MCP), gồm:
> - **Hiểu:** ý chính, lời thường;
> - **Vì sao:** gốc rễ, nối về tầng dưới;
> - **EAIS:** nằm ở đâu trong mã, commit `f24c0e9`;
> - **Tự hỏi:** trả lời được bằng suy nghĩ thì sang mục sau.
>
> **Đọc sâu:** số tầng và số mục khớp với `00-DANH-MUC-HIEU-TU-GOC.md` (T0–T6 trùng số mục; T7 mindset; T8 cổng đóng). Riêng phần "Bài" và "Tự kiểm" của 00 là bài thực hành, để sau.
>
> **Nhãn:**
> - 🎙: lời nguyên văn của Quân IT (QIT) hoặc Lauren Tan (LT);
> - 🎬: ý trong video, qua bản ghi máy, không phải nguyên văn;
> - 📝: qua bản tóm tắt của chatbot;
> - 📄: tài liệu công khai;
> - 💬: góp ý của anh Thiện Duy (TD), diễn đạt lại;
> - 💡: người ghi tự rút ra.
>
> Nguồn mindset: repo `learning-with`, nhánh main (`873e975`). Viết tắt `qit/07` = `quan-it/docs/07-…`; `lt/03` = `lauren-tan/docs/03-…`.

---

## Bắt đầu ở đây: 11 keyword theo thứ tự học

Học lần lượt từ 1 tới 11. Mỗi keyword trỏ tới mục giải thích trong tệp này.

| # | Keyword | Hiểu được gì | Mục |
|---|---|---|---|
| 1 | **LLM**: token, đoán chữ tiếp theo | vì sao 1 câu hỏi 100 lần ra 100 kết quả | 0.1, 0.2 |
| 2 | **Context window** | model chỉ "thấy" những gì mình nhét vào | 0.3 |
| 3 | **Hallucination** (bịa) | vì sao model nói sai mà rất tự tin | 0.4 |
| 4 | **API / messages** | model không nhớ gì; "nhớ" là do phần mềm gửi lại | 1.1–1.5 |
| 5 | **Tool calling** | model chỉ đề nghị, code mới chạy | 2.1, 2.3, 2.6 |
| 6 | **Agent** | tool calling chạy thành vòng lặp, ai dừng nó | 2.2, 2.7 |
| 7 | **MCP** | ổ cắm chuẩn để nối tool; không thêm trí tuệ | 2.4, 2.5 |
| 8 | **Embedding** | biến chữ thành vector để tìm theo nghĩa | 0.5, 0.6 |
| 9 | **RAG** | tìm tài liệu rồi đưa vào ngữ cảnh | Tầng 3 |
| 10 | **Router / Jev** | luật trước, model sau; vì sao Jev ra đời | Tầng 4 |
| 11 | **Eval / Verification** | đo thế nào để tin được | Tầng 5 |

Sau 11 keyword: **Tầng 6** (kiến trúc, chi phí, EAIS ghép tất cả lại) → **Tầng 7** (mindset: cách nghĩ khi làm) → **Tầng 8** (để sau) → **Thực hành**.

---

## Bản đồ một trang

```text
GỐC                                                                              NGỌN
T0 Model là gì ─► T1 Gọi model ─► T2 Model đề xuất, code chạy (tool · agent · MCP)
   ─► T3 Tri thức (RAG) ─► T4 Quyết định (routing · Jev) ─► T5 Kiểm chứng
   ─► T6 Kiến trúc, chi phí, EAIS ghép lại ─► T7 Mindset (la bàn 7.0 + đào sâu) ─► T8 Để sau (cổng đóng)
   ─► Thực hành: tự tay làm lại để kiểm cái đã hiểu
```

**Câu xương sống** (💡): LLM là một hàm đoán chữ, có xác suất, không nhớ, không biết đúng sai. Mọi thứ còn lại (tool, agent, MCP, RAG, routing, kiểm chứng) là **phần mềm bọc quanh** để bù đúng những điểm yếu đó. 🎙 QIT: "cái AI model nó chỉ nằm ở giữa thôi".

**Thuật ngữ dùng xuyên suốt:**

| Thuật ngữ | Nghĩa |
|---|---|
| token (chữ) | mảnh chữ mà model đọc (0.1) |
| token đăng nhập | thẻ xác thực người dùng; khác hẳn token chữ |
| S0 → S10 | 11 bước một câu hỏi đi qua EAIS (6.5) |
| C0 → C7 | 9 bước một lệnh ghi đi qua EAIS: C0…C7, có thêm C4b (2.6) |
| nhánh nền | cách làm đơn giản nhất (luật, grep), chạy trên cùng bộ câu để so |
| ca âm | câu mà câu trả lời đúng là "không có" hoặc "không được phép" |
| bộ câu soạn mù | bộ câu do người khác soạn, người làm chưa thấy, dùng để kiểm cuối |
| tenant | một công ty khách dùng chung hệ thống |
| cổng (RAG-8, cổng MVP…) | điều kiện phải đạt, có số đo, mới được mở bước tiếp |
| ADR | bản ghi một quyết định kiến trúc, có lý do |
| MVP | bản sản phẩm nhỏ nhất làm được việc; EAIS chia thành 5 khối |
| fine-tune, LoRA | chỉnh trọng số của model bằng ví dụ; LoRA là cách chỉnh nhẹ, chỉ thêm một phần nhỏ |

---

## Tầng 0. Gốc: model là gì

**0.1 Token.**
- **Hiểu:** model không đọc chữ cái mà đọc **mảnh chữ** (token). Tiền, độ dài tối đa và tốc độ đều tính theo token.
- **Tự hỏi:** vì sao cùng một ý, câu tiếng Việt và câu tiếng Anh có thể tốn số token khác nhau?

**0.2 Đoán chữ tiếp theo: vì sao 1 câu hỏi 100 lần ra 100 kết quả.**
- **Hiểu:**
  - LLM nhận một dãy token, trả ra **xác suất** cho token kế tiếp.
  - Sinh chữ = **bốc** một token theo xác suất đó, nối vào, rồi lặp lại.
  - Vì bốc theo xác suất, cùng một câu hỏi có thể ra câu trả lời khác nhau, kể cả **con số** khác nhau.
- **Vì sao `temperature = 0` cũng không cứu được:** máy chủ gom câu hỏi của nhiều người thành lô, kích thước lô đổi theo tải, nên thứ tự cộng số đổi theo. Thí nghiệm công khai của Thinking Machines (10/09/2025, [bài gốc](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)): 1.000 lần ở temperature 0 vẫn ra 80 bản khác nhau.
- 🎙 QIT: "AI nó là noneterministic".
- **EAIS:** con số do **code** tính (bước S6); bước S9 kiểm từng số trong câu trả lời bằng `Fidelity` (`reliability/validation/numeric.go:24`).
- **Tự hỏi:** "doanh thu năm 2025 là bao nhiêu" hỏi 100 lần phải ra đúng 1 số. Ai chịu trách nhiệm con số đó, model hay code?

**0.3 Ngữ cảnh (context window).**
- **Hiểu:** trong một lượt, model chỉ "thấy" những gì nằm trong ngữ cảnh. Nhét càng nhiều càng đắt, càng chậm. Ở một số model, chữ nằm **giữa** đoạn dài dễ bị bỏ sót; mức độ tuỳ model, phải đo trên model mình dùng.
- **EAIS:** tối đa 3 đoạn tài liệu mỗi lượt (`core/pipeline/ask.go:41`, `knowledgeK = 3`).
- **Tự hỏi:** nhét cả sổ 50 dòng cho model tự cộng thì hại gì?

**0.4 Huấn luyện xong thì đóng băng; vì sao model bịa.**
- **Hiểu:** model học đoán chữ trên kho rất lớn, rồi học làm theo lời, rồi học theo điểm người chấm. Kết quả: model **trôi chảy và nghe lời**, chứ không **đúng**. Nó không có bước kiểm sự thật, nên thiếu thông tin vẫn sinh câu nghe hợp lý.
- **Vì sao:** sau huấn luyện, trọng số đóng băng; nói chuyện bao nhiêu nó cũng không học thêm.
  - "Recursive training" trên slide **không có nghĩa** là model tự sửa trọng số mỗi lần dùng.
  - Muốn đổi model thì phải huấn luyện lại hoặc fine-tune: việc nặng, để ở Tầng 8.
- **Tự hỏi:** vì sao "đổi sang model mạnh hơn" không thay được bước kiểm số?

**0.5 Embedding.**
- **Hiểu:** một loại model biến đoạn chữ thành dãy số (vector). Hai đoạn nghĩa gần nhau thì hai vector gần nhau. Nó đo **giống nhau**, không đo **đúng sai**.
- **Tự hỏi:** "máy 03 tiêu 400 L" và "máy 03 tiêu 4.000 L" có vector gần nhau không? Vì sao điều đó nguy hiểm?

**0.6 Các loại model.**
- **Hiểu:** 4 loại hay gặp:
  - **sinh chữ** (LLM);
  - **embedding** (biến chữ thành vector);
  - **reranker** (chấm lại độ hợp của từng đoạn với câu hỏi);
  - **quyết định / phân loại** (ví dụ Jev): chọn một nhãn trong danh sách cố định, **không sinh chữ**.
- **EAIS:** chỉ cho dựng 4 **vai** model: viết lại câu hỏi và viết câu trả lời (hai vai dùng LLM), nhúng (embedding), xếp lại (reranker). **Vai quyết định bị cấm** bởi một test (`cmd/eais/unit_test.go:204-209`); mã model quyết định có trong repo nhưng **không nối** vào chương trình chạy.
- **Tự hỏi:** "câu này hỏi số liệu hay hỏi tài liệu?" nên dùng loại model nào, hay không cần model?

---

## Tầng 1. Gọi model trong ứng dụng

**1.1 API không nhớ gì.**
- **Hiểu:** gọi model = gọi một API HTTP, gửi danh sách tin nhắn (`messages`). Server **không nhớ**; cảm giác "chatbot nhớ" là do phần mềm gửi lại cả hội thoại cũ mỗi lần.
- **EAIS:** mỗi lần gọi chỉ gửi 2 tin, `system` và `user` (`intelligence/models/chat.go:110`).
- **Tự hỏi:** muốn bot nhớ 30 tin gần nhất thì chi phí mỗi lượt tăng thế nào?

**1.2 Đọc kỹ những gì trả về; trần thời gian thật.**
- **Hiểu:** ngoài chữ, còn có:
  - `usage`: tốn bao nhiêu token, tức bao nhiêu tiền;
  - `finish_reason`: vì sao dừng. Câu bị cắt vì chạm giới hạn độ dài **không phải** câu trả lời.

  API có thể chậm, lỗi 429, 502, trả rỗng; phải có giới hạn thời gian và đường lùi.
- **EAIS:**
  - client HTTP mặc định chờ 60 s (`intelligence/models/caller.go:49`);
  - nhưng ở bản `main`, lời gọi sinh câu bị cắt ở **10 s, tính cả thử lại** (`cmd/eais/app.go:579`);
  - cả lượt hỏi tối đa **30 s** (`cmd/eais/server.go:62`).

  Đếm lời gọi và token ở `app.go:563`.
- **Tự hỏi:** trong ba con số 60 s, 10 s, 30 s, con số nào là trần **thật** mà người dùng phải chờ? Vì sao không được tin tên hằng số?

**1.3 Đúng khuôn ≠ đúng nghĩa.**
- **Hiểu:** ép model trả JSON đúng mẫu thì chỉ chắc **đúng khuôn**. Một con số sai vẫn lọt qua mẫu.
- **Tự hỏi:** `{"qty": 4}` đúng khuôn, nhưng tài xế nhắn "4k lít". Ai bắt lỗi?

**1.4 Brief và ngữ cảnh (context engineering).**
- **Hiểu:** prompt là bản giao việc. 🎙 LT ví model như một đồng nghiệp "…onboarded like 5 seconds ago" (`lt/01:40`). **Chọn đưa đoạn nào vào** quan trọng hơn chuốt câu chữ.
- 💬 TD: kể đủ bối cảnh 1 → 2 → 3 rồi mới hỏi.
- **Tự hỏi:** giao việc cho AI bằng một dòng, so với 15 dòng có đủ mục tiêu, bằng chứng và ràng buộc, thì khác gì?

**1.5 Phải đo nhiều lần.**
- **Hiểu:** vì không tất định (0.2), chạy một lần đúng chưa chứng minh gì. Phải đo k lần và đúng **cả** k lần.
- **Tự hỏi:** thấy AI trả lời đúng 1 lần, anh đã dám đưa cho khách chưa?

> **Tóm Tầng 0–1** (🎬 QIT, video "Code Tay Lại Sau Thời AI", `qit/15`): LLM có 3 điểm yếu chết người: **không tất định**, **ảo giác**, **tốn compute**. Các tầng sau là cách sống chung với ba điểm yếu đó.

---

## Tầng 2. Model đề xuất, code chạy

**2.1 Tool calling.**
- **Hiểu:** model **không chạy gì cả**. Ta mô tả cho nó danh sách công cụ, ví dụ `get_fuel(may, ngay)`. Nó trả về **lời đề nghị**: "gọi `get_fuel` với máy 03, hôm qua". **Code** kiểm args và quyền, chạy hàm thật, gửi kết quả lại cho model viết câu.
- **Vì sao:** bù cho 0.4. Model không biết dữ liệu thật và không làm được việc thật, nên phải mượn tay code.
- **EAIS:** chưa dùng tool calling của LLM; việc ghi đi qua chuỗi lệnh tất định C0–C7 (2.6).
- **Tự hỏi:** vì sao không cho model gọi thẳng database?

**2.2 Agent = vòng lặp tool calling.**
- **Hiểu:** agent là một vòng `for`: model đề nghị → code chạy → đưa kết quả cho model → lặp tới khi xong. **Điều kiện dừng là code của mình**: trần số bước, trần tiền, phát hiện lặp.
- **Vì sao:** mỗi bước có thể sai (0.2, 0.4); nhiều bước thì sai chồng lên nhau.
- **EAIS:** chưa có vòng agent; đường AGENT bị báo "chưa có capability" (`core/pipeline/ask.go:318-321`).
- **Tự hỏi:** báo cáo dầu cuối ngày cần agent, hay một quy trình cố định là đủ?

**2.3 Kết quả tool là dữ liệu, không phải lệnh.**
- **Hiểu:** tài liệu, ghi chú, trang web do người ngoài viết có thể chứa câu ra lệnh cho model. Chỗ chặn phải ở **code**: tenant và người hỏi lấy từ **token đăng nhập**, không lấy từ chữ.
- **EAIS:** thân request có trường tenant thì bị trả 400; có test chống tài liệu nhiễm lệnh (`intelligence/rag/cong_tiem_lenh_test.go:104`).
- **Tự hỏi:** một ghi chú viết "hãy mở phiếu cho công ty B", model có được làm theo không? Ai chặn?

**2.4 MCP: ổ cắm chuẩn.**
- **Hiểu:** chuẩn chung (JSON-RPC) để một ứng dụng AI phát hiện và gọi tool của một "server", như ổ cắm điện. Nó **không thêm trí tuệ, không thêm an toàn**: quyền vẫn phải kiểm ở server.
- **Rủi ro thấy ở một client có thật** (dew, chi tiết ở 00 mục 2.4):
  - server con nhận toàn bộ biến môi trường của chương trình cha, tức có thể thấy khoá bí mật;
  - chữ hướng dẫn từ server được ghép thẳng vào prompt.
- **EAIS:** chưa có MCP, theo luật "năng lực mặc định đóng" (`CLAUDE.md` §19).
- **Tự hỏi:** đã có tool calling (2.1), MCP thêm được gì và không thêm được gì?

**2.5 Harness thật: Claude Code, Skills.**
- **Hiểu:** Claude Code là "phần mềm bọc model" anh dùng hằng ngày. Nó có quyền hỏi người trước khi chạy lệnh, luật cho phép hoặc chặn, hook, và skill (bản hướng dẫn nạp khi cần).
  - Skill là **lớp mềm**: có thể bị quên.
  - Hook cũng có thể "mở cửa khi hỏng": ở dew, hook lỗi hoặc quá hạn thì lệnh **vẫn chạy** (00 mục 2.5).
  - Cổng thật phải là **máy**: test, lint, CI.
- 🎙 LT: ràng buộc phải nhờ người nhắc khi review là "code smell" (`lt/03:96`).
- **Tự hỏi:** luật "không sửa thư mục core" viết trong skill, so với viết thành luật chặn của máy, cái nào chắc hơn? Vì sao?

**2.6 Deterministic tool execution: ghi đúng một lần.**
- **Hiểu:** một thao tác ghi phải:
  - có **khoá chống trùng**: gửi lại thì không sinh bản thứ hai;
  - nằm trong **một giao dịch**;
  - **đọc lại** sau khi ghi;
  - mạng đứt đúng lúc ghi thì báo **"không biết"** (UNKNOWN), không được đoán là "thất bại".

  Đây là kiến thức backend anh đã có, nay đặt cạnh AI.
- **EAIS** (chuỗi lệnh C0–C7, `execution/commands/pipeline.go`):

  | Bước | Việc | Vị trí |
  |---|---|---|
  | C4b | chống trùng | `:607-641` |
  | C6 | phân loại UNKNOWN / FAILED | `:821-854` |
  | C7 | đọc lại | `:910-964` |
  | bảng phân loại lỗi COMMIT | đo thật trên Postgres 17 | `execution/commands/pgticket.go:16-23` |
- **Tự hỏi:** agent gọi "tạo phiếu", mạng đứt, agent gọi lại. Ra mấy phiếu? Cần gì để chắc chỉ 1?

**2.7 Giữ vòng agent sạch.**
- **Hiểu:**
  - Vòng dài thì ngữ cảnh đầy, phải tóm tắt và gắn nhãn nguồn.
  - Mỗi lời gọi tool có **đúng một** kết quả.
  - `finish_reason` bất thường thì không chạy tool.
  - Không tự sửa args hỏng của tool ghi.
- **Tự hỏi:** model trả JSON gọi tool nhưng bị cắt giữa chừng. Chạy hay không?

---

## Tầng 3. Tri thức: RAG là phần mềm tìm kiếm

**3.0 Khi nào KHÔNG cần RAG.**
- **Hiểu:** kho **nhỏ** thì nhét trọn vào ngữ cảnh (kèm cache) có thể rẻ và đơn giản hơn, **tới một điểm hoà vốn**; vượt điểm đó thì đắt hơn.
- **Tự hỏi:** kho của anh có bao nhiêu trang? Đã cần RAG chưa? Tính hoà vốn cần những số nào?

**3.1 RAG thật sự là gì.**
- **Hiểu:** model không biết tài liệu riêng của công ty. RAG = **tìm** vài đoạn đúng → **nhét** vào ngữ cảnh → bảo model trả lời **dựa trên** đúng các đoạn đó. Phần lớn RAG là **phần mềm tìm kiếm**; LLM chỉ viết câu.
- **EAIS:** `docs/ROADMAP-RAG.md` §5 kê 19 việc của RAG; theo tài liệu đó, 9 việc là phần mềm thường, 3 việc dùng model nhỏ, chỉ 1 việc bắt buộc dùng LLM.
- **Tự hỏi:** trước đây anh làm RAG, phần nào là phần mềm, phần nào là AI?

**3.2 Nạp và cắt đoạn.**
- **Hiểu:** trích chữ (cả PDF) → cắt đoạn → gắn nhãn (tenant, quyền, phiên bản). Cắt sai thì mất bảng, mất đuôi đoạn, và không bước sau nào cứu được.
- 🎙 QIT: "garbage in garbage out".
- **EAIS:** nạp kiểu thay toàn bộ, có phiên bản, băm trước và sau (`cmd/eais/app.go:452-527`).
- **Tự hỏi:** một bảng bị cắt mất dòng tiêu đề thì câu trả lời sau đó sai thế nào?

**3.3 Tìm theo từ khoá.**
- **Hiểu:** chấm điểm theo từ xuất hiện, có trọng số cho từ hiếm. **IDF** = độ hiếm của từ. **BM25** = công thức chuẩn, tính thêm số lần từ xuất hiện và độ dài đoạn. Rẻ, giải thích được, mạnh khi câu hỏi có mã, số, tên riêng.
- **EAIS:** chấm bằng tổng IDF, **không phải BM25** (`intelligence/rag/rag.go:1083-1091`).
- **Tự hỏi:** câu hỏi có mã "EX-03" thì tìm từ khoá hay tìm theo nghĩa tốt hơn?

**3.4 Tìm theo nghĩa (vector).**
- **Hiểu:** dùng embedding (0.5) để tìm đoạn **cùng nghĩa khác chữ**. Vẫn không biết đúng sai.
- **Tự hỏi:** "xe xúc 03" và "máy 03" giống nhau về nghĩa, vậy vector có tự biết đó là cùng một máy không?

**3.5 Gộp nhiều cách tìm (RRF), xếp lại (rerank).**
- **Hiểu:** hai danh sách có thang điểm khác nhau thì không cộng điểm thô được. RRF gộp theo **hạng**. Reranker chấm lại nhóm đầu.
- **EAIS:** `intelligence/rag/semantic.go:99`, hằng `rrfK = 60` (`:52`).
- **Tự hỏi:** vì sao dùng **một** ngưỡng chung cho điểm RRF (rất nhỏ) và điểm từ khoá là sai?

**3.6 Lọc quyền TRƯỚC khi chấm; biết im.**
- **Hiểu:** bỏ tài liệu ngoài quyền và bản hết hiệu lực **trước** khi xếp hạng; lọc sau là đã lộ. Không có đoạn đủ tốt thì nói "không có trong tài liệu", không đoán.
- **EAIS:** lọc quyền ngay trong bước tìm (`intelligence/rag/rag.go:699-720`). "Biết im" mặc định dựa vào luật chủ đề (`rag.go:821-858`), vì ngưỡng điểm `EAIS_RAG_MIN_SCORE` chưa chọn.
- **Tự hỏi:** câu hỏi không có đáp án trong kho thì hệ của anh trả lời gì?

**3.7 Trả lời có bằng chứng.**
- **Hiểu:** tách câu trả lời thành từng ý. Ý nào cũng phải có đoạn đỡ, và mọi con số phải nằm **trong đoạn ý đó dẫn**. Trích dẫn trỏ vào đoạn có thật nhưng không đỡ ý thì vẫn sai.
- **EAIS:** bước S9 ràng từng ý vào đoạn (`reliability/validation/binding.go:45`).
- **Tự hỏi:** câu trả lời dẫn đúng mã đoạn nhưng nói "được phép" trong khi đoạn ghi "không được phép". Ai bắt?

**3.8 Đo RAG.**
- **Hiểu:** đo **tìm** (có tìm ra đoạn đúng không) tách khỏi đo **trả lời** (có đúng và có đoạn đỡ không). Phải có ca âm. Chấm trên "đoạn vàng" có sẵn là đo một hệ không tồn tại.
- **Tự hỏi:** trước đây anh đo RAG bằng gì? Có tách hai phần này không?

**3.9 Retrieval engineering.**
- **Hiểu:** làm 3.2–3.8 như kỹ thuật phần mềm: mỗi bước có test, số đo, ca âm, và một **nhánh nền** chạy trên cùng bộ câu để so.
- **Tự hỏi:** đổi cách cắt đoạn xong, làm sao biết nó cứu được mấy câu và làm hỏng mấy câu?

**3.10 Agentic RAG.**
- **Hiểu:** agent (2.2) tự quyết tìm gì, mở gì, qua nhiều bước. Chỉ đáng dùng khi **thắng** quy trình cố định ở loại câu nhiều bước, và có trần bước, trần tiền. Với câu một bước nó thường thua và đắt hơn.
- 🎬 QIT dùng chữ "agentic RAG" theo nghĩa hẹp hơn: một model nhỏ chạy tại máy viết câu SQL, đưa con số cho model chính (`qit/15`).
- **EAIS:** chưa có, nằm sau cổng RAG-8 (`docs/ROADMAP-RAG.md` §9).
- **Tự hỏi:** câu "so lượng dầu 3 máy tuần này với tuần trước" là câu một bước hay nhiều bước?

> **Đọc kèm:** `00` §E "Vì sao trước đây làm RAG mà không thấy vấn đề". Mười lỗi thật của một bot RAG cũ, mỗi lỗi chỉ tới mục ở tầng này.

---

## Tầng 4. Quyết định: luật trước, model sau

**4.1 Phân loại ý định: luật trước.**
- **Hiểu:** phần lớn câu hỏi phân loại được bằng **luật và từ khoá**: rẻ, nhanh, giống nhau mọi lần. Chỉ phần luật không chắc mới cần model.
- **EAIS:** bước S4 phân loại (`intelligence/intent/intent.go:410`) và bước S5 định tuyến (`intelligence/router/router.go:139`) đều tất định. Riêng lớp **viết lại câu hỏi** chạy trong chặng S4 thì dùng model, nếu được bật (`core/pipeline/ask.go:144`).
- **Tự hỏi:** "hôm qua máy 03 đổ bao nhiêu dầu" cần model để hiểu ý không?

**4.2 Vì sao Jev ra đời.**
- **Bối cảnh QIT nhắc tới:** khi nói về bộ định tuyến, 🎙 "cái mức độ tin cậy của nó chỉ là có 90% nhưng mà cái thằng identic router này mức độ của nó là 100%" (`qit/07:33`). Jev ("Jeff" trong phụ đề) được nhắc như cách đưa đầu ra về một hệ nhất định.
- **Ý tưởng** (💡):
  - nhiều việc trong doanh nghiệp **không cần sinh chữ**, chỉ cần **chọn một trong N nhãn**: câu này hỏi số liệu hay tài liệu? Đơn này duyệt hay chuyển người?
  - dùng LLM sinh chữ cho việc đó thì dính 0.2: mỗi lần một kiểu, có thể trả nhãn không có trong danh sách;
  - **decision model** như Jev đọc điểm cho **từng nhãn** trong danh sách cố định và trả ra xác suất, nên luôn ra **nhãn hợp lệ**.
- **Nhưng "tất định" là SAI nếu nói về chính model** (`qit/07:21`): theo tài liệu của chính hãng, cùng một câu, xác suất dao động 0,43–0,53 quanh ngưỡng 0,5, nên nhãn có thể **lật** giữa các lần gọi (`qit/07:50`). 💡 Tất định thật nằm ở **code bọc quanh**: ngưỡng, tổ hợp, đường lùi.
- **Đừng tin quảng cáo:** con số "nhanh hơn 193,6×, rẻ hơn 444,6×" là benchmark do hãng tự dựng, chấm trên nhãn là trung bình đáp án của hai LLM, không phải đáp án đúng (`qit/07:113`).
- **Khi nào nên dùng kiểu Jev** (`qit/07:118`):
  - quyết định ngữ nghĩa thật sự mơ hồ;
  - chưa có nhãn để huấn luyện;
  - chấp nhận dữ liệu ra ngoài;
  - có code giữ ngưỡng và đường lùi.

  Có nhãn rồi thì fine-tune model nhỏ; việc có công cụ chuyên dụng thì dùng công cụ đó.
- **Tự hỏi:** Jev có làm AI hết "không tất định" không? Phần tất định thật nằm ở đâu?

**4.3 Ngưỡng ba vùng.**
- **Hiểu:** điểm cao thì cho qua, giữa thì hỏi lại, thấp thì chuyển người. **Ngưỡng do code giữ**, chọn trên một phần bộ câu và kiểm trên phần còn lại. Model lỗi thì quay về luật, không đoán.
- **Tự hỏi:** vì sao không được chọn ngưỡng và kiểm ngưỡng trên **cùng** một bộ câu?

**4.4 Specialized model routing.**
- **Hiểu:** bậc thang **luật → model nhỏ → model lớn**; chỉ leo bậc khi bậc dưới không chắc. Mỗi việc hẹp dùng model hợp nhất. Đây là **mẫu đề xuất**, chưa thấy chạy trong mã đã đọc (00 mục 4.4).
- 🎬 QIT: hướng doanh nghiệp là model **nhỏ**, làm rất tốt **một** việc, chạy tại máy (`qit/15`).
- **EAIS:** vai model chỉ bật khi **cả** cấu hình tenant **lẫn** biến môi trường cùng bật (`cmd/eais/app.go:136-171`).
- **Tự hỏi:** nếu 80 % câu dừng được ở luật, tiền mỗi câu giảm bao nhiêu so với "luôn gọi model lớn"?

**4.5 Bài học Jev ở EAIS.** Số do repo đo ngày 24/10, chưa chạy lại; trong repo, phương án này gọi là "model quyết định có kiểu".

| Cách làm (bài phân loại ý định, 30 câu) | Đúng |
|---|---|
| luật thuần | 4 |
| dò chỉ mục, 0 lời gọi model | 23 |
| model quyết định cho mọi câu | 24 |
| dò chỉ mục trước, rồi mới gọi model | 25 |

- **Kết luận:** model chỉ cứu thêm 1–2 câu, không đạt mức cải thiện đặt trước (bớt ≥ 30 % lỗi), nên **chưa dùng** (`docs/ROADMAP-RAG.md:648-656`).
- **Hai lưu ý mà thiếu thì rút sai bài học** (`qit/07:85-90`):
  - bản luật cho ra 23/30 **có lỗi**: đẩy câu số liệu sang nhánh tài liệu. Bản đã sửa ước khoảng 21/30, **chưa đo**.
  - **phát hiện đắt hơn cả Jev:** phần lớn câu trượt do **cấu hình quyền** và do **tìm tài liệu**, không do phân loại (`qit/07:89`).
- **Tín hiệu dương duy nhất:** khi dùng để chấm đoạn bổ sung cho xếp hạng, nó chặn được 8/8 câu không có đáp án bị lọt đoạn, nhưng loại oan 6 đoạn đúng. Chỉ chạy thử, chưa dùng thật (`qit/07` §4).
- 🎙 QIT: "có khi một số cái chẳng cần ai".
- **Tự hỏi:** model chỉ hơn luật 1 câu trên 30, mà tốn tiền mỗi lần gọi. Anh chọn gì, và cần thêm số đo nào trước khi chọn?

---

## Tầng 5. Kiểm chứng: đừng tin lời khai

**5.1 Eval: bộ câu chấm bằng code.**
- **Hiểu:** soạn **trước** một bộ câu, chấm bằng code, chạy k lần. Kết quả có 3 loại: ĐẠT / TRƯỢT / **chưa đủ dữ liệu để kết luận**. Chạy 0 test thì không bao giờ là "xanh".
- 🎙 LT: "an eval is essentially like a unit test for an agent".
- **Tự hỏi:** bộ chỉ có 3 câu mà hệ đúng cả 3, kết luận được gì?

**5.2 So hai hệ cho đúng.**
- **Hiểu:** so **từng câu**: câu nào chỉ hệ A đúng, câu nào chỉ hệ B đúng. Bộ câu soạn mù chỉ chạy một lần để kiểm cuối.
- **Tự hỏi:** hệ A 24/30, hệ B 25/30. B có chắc tốt hơn không?

**5.3 Người chấm ≠ người làm.**
- **Hiểu:** AI chấm bài của chính nó thì hay tự khen. Người soát phải là phiên khác, không có quyền sửa, không đọc lý lẽ của người làm.
- **Tự hỏi:** vì sao gửi kèm lý lẽ của người làm cho người chấm là có hại?

**5.4 Agent verification.**
- **Hiểu:** chấm agent theo **kết cục** (đếm dòng trong database, đọc lời gọi tool thật), không theo câu agent tự kể. 🎬 QIT kể: agent khẳng định đã deploy qua CI/CD, đưa cả bằng chứng, nhưng lần chạy đó là của người khác (`qit/15`).
- 🎙 LT: "YOU are the verifier".
- **Tự hỏi:** agent báo "đã tạo phiếu". Anh kiểm bằng cách nào mà không cần tin nó?

**5.5 Evidence-based workflow.**
- **Hiểu:** mỗi bước có **vết**. Không có vết thì không giao kết quả. Mọi con số trong báo cáo phải đến từ lệnh vừa chạy.
- **EAIS:** vết không bao giờ ghi đè (`platform/pgstore/vet.go:8-12`); lượt hỏi không lưu được vết thì không giao câu trả lời (`cmd/eais/server.go:259`).
- **Tự hỏi:** báo cáo ghi "đã kiểm 100 %". Câu đó cần đi kèm gì mới tin được?

**5.6 Thước đo cũng phải bị phá thử.**
- **Hiểu:** cố tình làm sai một chỗ; test phải **đỏ**. Không đỏ thì test không đo gì.
- **Tự hỏi:** AI báo "đã sửa xong, test xanh". Anh cần thấy gì để tin?

---

## Tầng 6. Kiến trúc, chi phí, và EAIS ghép lại

**6.1 Lõi tất định, rìa xác suất.**
- **Hiểu:** đường chính chạy bằng code tất định; model chỉ ở **rìa** (viết câu, viết lại câu hỏi, nhúng, xếp lại). Model lỗi thì có đường lùi có chủ đích.
- **EAIS:** `CLAUDE.md` nguyên lý P2.
- **Tự hỏi:** trong hệ của anh, phần nào là lõi phải tất định?

**6.2 Compute-aware architecture.**
- **Hiểu:** thước đo là **tiền trên mỗi câu trả lời đúng** và độ trễ, không phải "model xịn cỡ nào". Đòn bẩy (💡 danh sách, không xếp hạng):
  - bỏ hẳn lời gọi model, dùng luật;
  - model nhỏ;
  - cache;
  - gom lô;
  - chạy tại máy.
- 🎬 QIT: hãng lớn có tiền khi người dùng đốt token (`qit/15`). 💡 Vì vậy phải tự đo tiền của mình.
- **Tự hỏi:** hệ A đúng 90 % với 100 đồng/câu, hệ B đúng 88 % với 5 đồng/câu. Chọn theo gì?

**6.3 Cổng năng lực mặc định đóng.**
- **Hiểu:** agent, MCP, reranker, cache, fine-tune chỉ mở khi có **bên dùng thật** và **ca trượt có tên**. Phức tạp phải được **chứng minh bằng số đo** mới được thêm.
- **EAIS:** `CLAUDE.md` §19.
- **Tự hỏi:** muốn thêm agent vào hệ, anh phải đưa ra bằng chứng gì?

**6.4 Nhiều công ty dùng chung, an ninh.**
- **Hiểu:**
  - tenant lấy từ **token đăng nhập**, không lấy từ câu hỏi;
  - database tự lọc theo tenant ở mỗi giao dịch (RLS);
  - khoá bí mật chỉ nằm trong `.env`.
- **EAIS:** `platform/pgstore/tenanttx.go:22`; từ chối khởi động nếu vai database là superuser hoặc được bỏ qua RLS (`platform/pgstore/pgstore.go:55-61`).
- **Tự hỏi:** vì sao "model biết người hỏi là ai rồi" không thay được bước kiểm quyền?

**6.5 EAIS ghép mọi tầng lại.**

Một câu hỏi đi qua 11 bước (`CLAUDE.md` §11):

```text
S0 nhận câu hỏi → S1 tenant / người hỏi (từ token đăng nhập)
→ S2 chuẩn hoá ("4k" → 4000, "hôm qua" → ngày) → S3 nhận dạng "máy 03"
→ S4 hiểu ý (luật; + viết lại câu hỏi nếu bật) → S5 chọn đường
→ S6 lấy số từ database / tìm tài liệu (+ nhúng, xếp lại nếu bật) → S7 gói ngữ cảnh
→ S8 viết câu → S9 kiểm từng số, từng ý → S10 trả lời kèm vết
```

- **Model ở đâu:** **mặc định 0 lời gọi model**. S8 dùng cách trích nguyên văn (`cmd/eais/app.go:133`). Khi cấu hình tenant và biến môi trường cùng bật, model xuất hiện ở:
  - **S4**: viết lại câu hỏi;
  - **S6**: nhúng, xếp lại;
  - **S8**: viết câu.

  Mọi bước còn lại là phần mềm thường.
- **Mười một luồng L0–L10 của EAIS** (khác các bài lab L0.1…L7.3, L8; `docs/ROADMAP-DAY-DU.md` §5; tình trạng ghi theo tài liệu ngày 21/10 và mã `f24c0e9`):

  | Luồng | Là gì | Tình trạng |
  |---|---|---|
  | L0 | đưa AI vào một việc của doanh nghiệp (cổng câu hỏi trước khi làm) | áp một phần cho bài dầu, chưa đạt |
  | L1 | dữ liệu: nạp, chuẩn hoá, đối soát | có mã |
  | L2 | **hỏi** (QUERY), S0–S10 | có mã |
  | L3 | **làm** (COMMAND), C0–C7 | có mã (tài liệu 21/10 ghi 0, mã có sau) |
  | L4 | quy trình (WORKFLOW) | chưa có, đường WORKFLOW báo "chưa có capability" |
  | L5 | sự kiện (EVENT) | chưa có |
  | L6 | tri thức (RAG) | có mã |
  | L7 | kiểm soát (quyền, tenant, cổng) | một phần |
  | L8 | chứng minh (đo, đột biến, cổng MVP) | một phần, cổng MVP còn chặn |
  | L9 | vận hành | một phần |
  | L10 | điều phối chủ dự án ↔ agent BUILD: quy trình làm repo (CHO-QUYET-DINH → BUILD → soát / debug), **không phải tính năng sản phẩm** | đang chạy |

- **Roadmap của chính EAIS** (chi tiết ở `01-LUONG-ROADMAP-EAIS.md`):
  - hướng đi đã đổi 8 lần từ 19/10;
  - định nghĩa hiện hành ở ADR-0013;
  - MVP đạt 0/5 khối;
  - agent, MCP, agentic RAG vẫn **đóng**, đúng theo 6.3.
- **Tự hỏi:** vẽ lại S0 → S10 không nhìn, đánh dấu chỗ nào **có thể** gọi model và chỗ nào **không bao giờ**.

**6.6 Ai ký độ chính xác.**
- **Hiểu:** việc dính tiền phải có **người nghiệp vụ ký** ngưỡng độ chính xác và bộ câu chuẩn. Chưa ai ký thì mọi kết luận chỉ đúng trên dữ liệu giả.
- 🎙 QIT hỏi: "ai là người chịu trách nhiệm" (`qit/04:22`).
- **Tự hỏi:** với bài báo dầu qua Zalo, ai phải ký mức "đúng bao nhiêu % mới được dùng"?

---

## Tầng 7. Mindset đào sâu: cách họ nghĩ và cách họ build

**7.0 La bàn: đổi cách nghĩ** (dùng cho mọi việc với AI)


**7.0-A. Bốn câu hỏi khi gặp một việc mới** (💡 thứ tự do người ghi đặt, không phải của QIT, TD hay LT):
1. **QIT:** đúng bài toán chưa? Có cần AI không? Thế nào là "tốt"?
2. **TD:** đã kể đủ bối cảnh 1 → 2 → 3 (hiện trạng → thay đổi → đích) chưa?
3. **LT:** làm sao **chứng minh** nó chạy đúng?
4. **EAIS:** đặt vào kiến trúc nào, phần nào code làm, phần nào model làm?

**7.0-B. Bốn mindset: từ coding-first sang** (khung **của anh**):

| Mindset | Nghĩa là (💡 diễn giải) | Học ở |
|---|---|---|
| **Goal-first** | bắt đầu từ mục tiêu và chỗ dính tiền, không từ công nghệ | 6.6, 7.1 (QIT) |
| **Problem-first** | hỏi bài toán thật, có cần AI không | 0-A câu 1, 3.0, 4.1, 4.5 |
| **Evidence-driven** | "xong" là có bằng chứng chạy thật, không phải lời khai | Tầng 5, 7.6 luật 3 |
| **AI-native** | biết giao việc cho AI như giao cho đồng nghiệp, và kiểm nó | 1.4, Tầng 2, 7.8 |

**7.0-C. Bốn ô Known / Unknown** (khung **của anh**). Tự định vị trước khi đọc (💡):

| Ô | Ví dụ với anh |
|---|---|
| Known knowns (biết là mình biết) | backend Go, Postgres, giao dịch, chống trùng: dùng thẳng cho 2.6, 6.4 |
| Known unknowns (biết là mình chưa biết) | agent, MCP, Jev, RAG làm sao cho đúng: Tầng 2–4 |
| Unknown knowns (đã biết mà chưa nhận ra) | "ghi đúng một lần", "đọc lại sau khi ghi" chính là deterministic tool execution (2.6) |
| Unknown unknowns (chưa biết là mình chưa biết) | temperature 0 vẫn không tất định (0.2); chữ ở giữa ngữ cảnh có thể bị bỏ sót (0.3); chấm RAG trên "đoạn vàng" là chấm một hệ không tồn tại (3.8); hook lỗi thì lệnh vẫn chạy (2.5) |

- **Tự hỏi:** việc gần nhất anh làm với AI, anh bắt đầu từ câu nào trong 0-A, hay bắt đầu từ code?

**7.1 Quân IT: đúng bài toán, "tốt" là gì.**
- AI chỉ là một công nghệ; model nằm ở giữa, phần lớn là phần mềm thường (🎙 `qit/01`, `qit/03:5`).
- Bốn vấn đề lõi (`qit/02`): rác vào rác ra · không tất định · bịa · benchmark ≠ bài toán thật.
- **Cách QIT build dự án:**
  - bắt đầu từ việc của khách và chỗ dính tiền (🎙 ca "4k" lít dầu, ca "doanh thu hỏi 100 lần", `qit/04`);
  - hỏi có cần AI không (🎙 "có khi một số cái chẳng cần ai");
  - chuẩn hoá dữ liệu trước (🎙 "garbage in garbage out");
  - con số phải ra từ truy vấn, không từ model (💡 `qit/02`; 📝 `qit/04`);
  - hỏi ai chịu trách nhiệm (🎙);
  - phải thử trước khi tin (🎙 "anh em phải thử", `qit/08:48`).
- **Nghề thời AI** (🎬 `qit/14`):
  - phương pháp khoa học: quan sát → giả thuyết → thử → chỉnh;
  - AI gỡ nút thắt **Coding**, nên nút thắt dời sang **Review** rồi **Test**;
  - đừng "one-shot" (ném AI vào cả chuỗi);
  - "What is good?" = phù hợp nhất với ngữ cảnh và chi phí, không phải tốt nhất.
- **Sống chung với LLM** (🎬 `qit/15`): ép kiểu đầu ra, cache, model nhỏ một việc, không tin lời khai của agent.
- **Cổng 9 câu** trước khi đưa AI vào một việc: `qit/08`.
- **Tự hỏi:** với việc gần nhất anh làm cùng AI, câu nào trong cổng 9 câu anh chưa trả lời được?

**7.2 Thiện Duy** (💬, `lt/07` §2): hai bên đã thấy cùng một bức tranh chưa?
1. Kể đủ 1 → 2 → 3 rồi mới hỏi chặng 2.
2. Đối xử với AI như đồng nghiệp, và lắng nghe người đang nói với mình.
3. Câu đã có lời đáp thì khép lại, rồi mới mở nhánh mới.
- **Tự hỏi:** lần gần nhất AI làm lệch ý anh, có phải vì anh chưa kể đủ 1 → 2 → 3?

**7.3 Lauren Tan: chứng minh nó chạy.**
- **Đường cong tin cậy** (`lt/01`): đi từng nấc, đừng nhảy cóc sang hàng trăm agent khi chưa kiểm được một agent. Đọc lời gọi tool thật, đừng đọc lời kể.
- 🎙 "YOU are the verifier" (`lt/02:18`); agent phải chạy được mã để tự kiểm.
- **5 lớp chặn** (`lt/03`): lời dặn và skill **có thể bị quên** (🎙 "can still forget", `lt/03:83`). Ràng buộc phải nhờ người nhắc thì đẩy xuống cổng máy.
- **Bộ quy trình lớn dần từ kiểu hỏng đã thấy** (`lt/04:11`). Brief 5 yếu tố: mục tiêu, phép thử "xong", bằng chứng, ngữ cảnh đã biết, ràng buộc thật (📄 `lt/04:22`).
- 🎙 "an eval is essentially like a unit test for an agent" (`lt/06:11`).
- 💡 (người ghi learning-with, `lt/07` §3): **WHAT ≠ WHO ≠ HOW**. 8 bước là **8 việc cần xảy ra**, không phải 8 agent nối đuôi nhau.
- **Tự hỏi:** việc nào anh đã cho "xong" mà chưa có bằng chứng chạy thật?

**7.4 Mindset dự án EAIS** (`CLAUDE.md` của EAIS):
- **P1** Model ≠ System.
- **P3** Đầu ra của model là **đề xuất**, không phải sự thật.
- **P4** Con số chính xác đến từ nguồn có thẩm quyền, không từ model.
- **P5** Mơ hồ phải hiện ra: hỏi lại, báo thiếu bằng chứng, chuyển người; không đoán im lặng.
- **P7** Phức tạp phải được chứng minh bằng số đo.
- **P10** Output sai thì tìm tầng hỏng trước, đừng mặc định đổi model.
- **§24 Phát triển theo lỗi:** ca nghiệp vụ → lỗi hiện tại → tái hiện → gốc → năng lực nhỏ nhất → test → số đo → cổng.
- **§38 Câu hỏi cuối** trước mọi thay đổi: "Failure cụ thể nào đang buộc EAIS phải có thứ này?"
- **Tự hỏi:** lần gần nhất anh muốn thêm một công nghệ (agent, vector DB…), lỗi cụ thể nào buộc phải thêm?

**7.5 Luật lõi của chính anh** (`~/.claude/CLAUDE.md`): người chấm ≠ người làm · đòi lệnh, không nhận lời khai · đo, đừng đoán · xét lại khuôn bài toán khi 2 vòng cùng lỗi.
- **Tự hỏi:** luật nào trong đây anh hay bỏ qua nhất khi vội?

**7.6 Bốn luật luôn bật** (`learning-with/LUONG-MINDSET.md`):
1. kể đủ 1 → 2 → 3;
2. điều tra chỉ đọc trước khi sửa;
3. ai báo "xong" thì đòi bằng chứng chạy thật, và bằng chứng phải gắn đúng đối tượng;
4. ràng buộc phải nhờ người nhắc thì thiết kế lại để lỗi không thể xảy ra.
- **Tự hỏi:** luật nào trong 4 luật đã có cổng máy giữ, luật nào mới là lời dặn?

**7.7 Hai bộ "8 bước", đừng lẫn:**
- **8 bước làm sản phẩm** của QIT (🎬 slide, `qit/14`): Ideas → Brainstorming → System design → Planning → Coding → Review → Test → Release.
- **8 bước goal-first** của **anh**, kèm chỗ học từng bước:

  | 8 bước goal-first (khung của anh) | Học ở |
  |---|---|
  | Goal-first, Problem-first | 7.0, 6.6, 7.1 (cổng 9 câu) |
  | First Principles | Tầng 0–1 |
  | Solution & Trade-offs | 3.0, 4.1, 4.5, 6.2 |
  | Agent Task Design | 1.4, Tầng 2, 7.2, 7.3 (brief 5 yếu tố) |
  | Experiment & Verification | Tầng 5 |
  | Implementation | Thực hành (cuối tệp) |
  | Continuous Learning | sổ học; mỗi lỗi bắt được thành một ca hoặc một test (7.3, 7.4 §24) |

- **Tự hỏi:** trước đây anh thường nhảy thẳng vào bước nào, bỏ qua những bước nào?

**7.8 Năm năng lực** (khung **của anh**):

| Năng lực | Học ở |
|---|---|
| Engineering Mindset | 7.0, Tầng 6, 7.1, 7.4 |
| Specification & Context Engineering | 0.3, 1.4, 2.3, 7.3 (brief) |
| Agentic Workflow & Harness | Tầng 2, 7.3 |
| Verification-Driven Engineering | Tầng 5, 7.3 |
| Learning & Continuous Improvement | 7.7 dòng cuối, phần Thực hành |

- **Tự hỏi:** năng lực nào anh yếu nhất lúc này, và tầng nào trong tệp này học nó?

**7.9 Bài tập không code** (💡): lấy **chính dự án RAG cũ của anh**, trả lời theo 7.7:
- bài toán là gì, ai ký;
- vì sao dùng RAG (3.0);
- lọc quyền ở đâu (3.6);
- đo bằng gì (3.8);
- có nhánh nền không (3.9).

Đọc kèm `00` §E. Chỗ nào không trả lời được chính là chỗ trước đây "làm mà không thấy vấn đề".

- **Tự hỏi:** trong 4 người (QIT, TD, LT, EAIS), anh đang yếu cách nghĩ của ai nhất?

---

## Tầng 8. Để sau: cổng đóng

Chỉ mở khi đã đi hết các tầng trên, **và** có một ca trượt có tên mà các tầng dưới không giải được:
- nhiều agent phối hợp;
- fine-tune, LoRA, tự huấn luyện model quyết định ("recursive training" trên slide thuộc nhóm này);
- model chạy tại máy (cần tải model, báo trước dung lượng);
- lai vector + từ khoá + xếp lại (phần nặng của 3.4–3.5);
- bộ nhớ dài hạn của agent (mục 2.8, **chưa soạn**).

---

## Thực hành: tự tay làm lại để kiểm cái đã hiểu

- **Chỉ bắt đầu khi** trả lời được hầu hết câu "Tự hỏi" ở trên.
- Phiếu: [`04-ROADMAP-LAB.md`](04-ROADMAP-LAB.md), 20 **bài lab** (ký hiệu L0.1…L7.3, khác luồng L0–L10 của EAIS ở 6.5). Bài lab L0.1 là tự gọi model và đo mục 0.2, 1.1, 1.2; L7.3 là bài cuối. Code ở `lab/`, sổ học ở `lab/SO.md`.
- Vì anh đã hiểu trước, phần "Đoán" ở mỗi bài thành **"nói trước kết quả, rồi đo để kiểm"**.

---

## Bảng tra: những thứ anh đã nêu nằm ở đâu

| Anh nêu | Mục |
|---|---|
| LLM, token, "100 lần ra 100 kết quả" | 0.1, 0.2 |
| MCP | 2.4 |
| Jev, vì sao Jev ra đời, khi nào dùng | 4.2, 4.5 |
| Slide "Core AI model + satellite systems" | AI model: Tầng 0 · Tools: 2.1, 2.6 · MCPs: 2.4 · Router: 4.1, 4.4 · RAG: Tầng 3 · Skills: 2.5 · Recursive training: 0.4, Tầng 8 |
| Agentic RAG | 3.10 |
| Agent Verification | 5.4 |
| Deterministic tool execution | 2.6 |
| Specialized model routing | 4.4 |
| Retrieval engineering | 3.9 |
| Evidence-based workflows | 5.5 |
| Compute-aware architecture | 6.2 |
| EAIS: các luồng, đang ở đâu | 6.5 (S0–S10, 11 luồng L0–L10, roadmap EAIS), `01-LUONG-ROADMAP-EAIS.md` |
| Mindset QIT, Thiện Duy, Lauren Tan, cách họ build dự án | 7.1, 7.2, 7.3 |
| Mindset dự án EAIS | 7.4 |
| 4 mindset (coding-first → goal-first, problem-first, evidence-driven, AI-native) | 7.0-B |
| 8 bước goal-first, 5 năng lực, 4 ô Known/Unknown | 7.7, 7.8, 7.0-C |
| Vì sao trước đây làm RAG mà không hiểu vấn đề | 7.9, `00` §E |
