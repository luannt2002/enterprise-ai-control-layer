# 12. Agent: tool calling chạy trong vòng lặp, và code giữ cái phanh

> **Đọc trước:** `04-API-MESSAGES.md` (5.2.9 p^k), `05-TOOL-CALLING.md` (model đề nghị, code chạy; chuỗi cổng), `06-ROUTER-JEV.md` (chọn đường), `08-EVAL-VERIFICATION.md` (chấm kết cục, vết), `11-COMPUTE-AWARE.md` (tiền, trần).
> **Mục tương ứng trong roadmap:** 2.2, 2.7.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 **ĐẠT**; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người được rủ "cho bot tự làm nhiều bước cho thông minh",
> **tôi muốn** hiểu agent thật ra là vòng lặp gì, ai dừng nó, sai chồng sai ra sao, và lấy gì làm bằng chứng nó đã làm đúng,
> **để** biết vì sao EAIS đang **đóng** agent, khi nào mới đáng mở, và nếu mở thì cái phanh phải nằm ở đâu.

**Kịch bản** (thí nghiệm 2, dựng lại từ đúng loại lỗi LT kể). Hỏi agent "so lượng dầu máy 03 tuần này với tuần trước". Agent đọc đúng hai con số 1.240 và 1.100, rồi trả lời "**tăng 140 lít**". Câu trả lời **đúng**, nhưng con số 140 do model **tự trừ**, không đến từ tool nào.

Bước kiểm của code chặn câu đó. Nếu không có bước kiểm, lần sau model "trừ" ra 410 cũng sẽ được giao y như vậy.

🎙 LT: *"when I looked at the actual tool calls I noticed it wasn't actually reading the code that I thought should be affected... it's just completely hallucinating."* (`lt/01:28`). Lời agent kể và **vết lời gọi tool thật** là hai thứ khác nhau.

Sau keyword này anh nói được:
- vòng agent gồm những gì;
- 6 cái phanh do code giữ (có phanh tiền);
- vì sao 6 bước đúng 95 % mỗi bước chỉ còn khoảng 74 % cả lượt;
- và vì sao EAIS chọn **pipeline cố định** cho mọi luồng hiện có.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 05 (tool calling) và 08 (chấm kết cục) | AC của hai tệp đó đã tích trong `lab/SO.md` |
| có tool đã qua cổng từ bài L2 | bài L2.1 ĐẠT trong `lab/SO.md` |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw12/...` |
| subllm sống (cho thí nghiệm 4) | `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | tờ giấy trắng | vẽ vòng agent | đủ: model đề nghị → code kiểm (tool có trong danh sách, tham số, quyền) → chạy → kết quả **là dữ liệu** → lặp; và **cái phanh do code giữ**: số bước, thời gian, token, số lời gọi tool, tiền, ngắt khi lỗi lặp | 5.1, 5.2.2, TN1, câu 1 |
| AC2 | agent k bước, mỗi bước đúng p | ước độ đúng cả lượt | tính p^k; giải thích **sai chồng sai** (số sai ở bước 2 đi vào bước 3) | 5.2.3, TN3, câu 2 |
| AC3 | một việc làm được bằng cả agent lẫn pipeline cố định | so | so trên cùng việc: số lời gọi, token, độ trễ, tỉ lệ đúng; nói khi nào pipeline cố định là đủ | 5.2.4, TN3, câu 3 |
| AC4 | agent báo "đã xong" | đòi bằng chứng | lời agent là **lời khai**; bằng chứng là **vết** từng bước cộng **đọc lại** trạng thái; số trong câu trả lời cuối phải có trong vết | 5.2.5, TN2, câu 4 |
| AC5 | EAIS | được hỏi "agent ở đâu" | route `AGENT` chưa cài: pack khai nó thì bị chặn ngay lúc nạp (`intelligence/intent/intent.go:204-208`), và luồng hỏi còn một lưới thứ hai báo lỗi thay vì giả vờ trả lời (`ask.go:318-321`); quy trình thuộc code (`CLAUDE.md` §15); agent mở khi có ca chứng minh (§19) | 5.2.8, câu 5 |
| AC6 | một vòng agent đang chạy dài | giữ sạch | nói 4 luật giữ vòng sạch: ngữ cảnh đầy dần, mỗi lời gọi đúng một kết quả, `finish_reason` bất thường thì không chạy tool, không tự sửa tham số hỏng của tool ghi | 5.2.6, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–3; `go test ./kw12/...` xanh; đã thử đột biến (bỏ phanh lỗi lặp; bỏ kiểm số ngoài vết) và thấy đỏ.
- [ ] Thí nghiệm 4: chạy vòng agent trên subllm thật, ghi nhãn **SMOKE**, lưu vết từng bước.
- [ ] Đã trả lời 7 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Bài lab L3.1, L3.2 (`lab/04-ROADMAP-LAB.md`) ĐẠT.
- [ ] Bài lab L7.1, L7.3 ĐẠT (làm cuối chặng 4, sau 13 và 14).
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

AC6 (giữ vòng sạch, roadmap 2.7) thêm ở tệp này trước, rồi phiếu 12 ở `README.md` được cập nhật theo; nay phiếu có đủ AC1–AC6.

---

## 5. Description (Request & Spec)

**Request:** hiểu agent đủ để **không** dùng nó khi không cần, và nếu cần thì dựng nó với phanh, vết, và bước kiểm do code giữ.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 2.2 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:173`): 5.2.1–5.2.4 · mục 2.7 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:218`): 5.2.6 · Agent Verification phía vòng lặp: 5.2.5, và phía chấm ở keyword 08, 5.2.6.
  - vòng agent là gì; ai dừng nó;
  - sai chồng sai;
  - agent đấu pipeline cố định;
  - lời khai và vết;
  - giữ vòng sạch;
  - mức tự chủ và niềm tin;
  - agent trong EAIS.
- **Không gồm:**
  - nhiều agent phối hợp (cổng đóng, `README.md` mục 5);
  - MCP (keyword 13);
  - harness của công cụ build như Claude Code (keyword 14).

### 5.1 Diagram (workflow)

**Một câu:** agent là một vòng `for` quanh tool calling. **Model** đề nghị bước tiếp. **Code** kiểm, chạy, ghi vết, và quyết khi nào **dừng**. Câu trả lời cuối chỉ được giao nếu mọi con số trong nó có trong vết.

```text
 câu hỏi + chỉ dẫn (danh sách tool, khuôn JSON)
        │
        ▼
 ┌──► model ĐỀ NGHỊ một bước (chữ theo khuôn JSON) ─────────────────────────────┐
 │      │                                                                       │
 │      ▼   CODE KIỂM: đọc được không · tool có trong danh sách · tham số ·      │
 │          quyền + tenant từ hệ thống (keyword 05, 07) · finish_reason = stop │
 │      │ không qua: đếm LỖI ── lỗi liên tiếp > trần ──► DỪNG (lỗi lặp)         │
 │      ▼ qua                                                                   │
 │   CHẠY tool ──► kết quả = DỮ LIỆU (không phải lệnh) ──► GHI VẾT bước này     │
 │      │                                                                       │
 └──────┘  lặp; mỗi vòng GỬI LẠI lịch sử (token tăng dần, keyword 02)           │
        │                                                                       │
 PHANH do CODE giữ: số bước ≤ N · giây ≤ T · token ≤ K · lời gọi tool ≤ M · tiền ≤ B
        │
 model báo "xong" + câu trả lời  ──►  KIỂM: mọi số trong câu có trong VẾT? quyền? (S9)
        │ không                                   │ có
        ▼                                         ▼
  không giao, báo "chưa trả lời được"      giao + vết làm bằng chứng
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Agent là gì: tool calling trong một vòng lặp

**Cơ chế** (keyword 05, mở rộng):
1. gửi model: chỉ dẫn + danh sách tool + câu hỏi + **lịch sử các bước đã làm**;
2. model trả **một đề nghị**: gọi tool X với tham số Y, hoặc "xong, câu trả lời là …";
3. **code** kiểm đề nghị (chuỗi cổng của keyword 05), chạy tool, ghi kết quả;
4. đưa kết quả lại cho model như **dữ liệu**;
5. quay lại bước 1.

**Ba cách nhìn cùng một thứ:**
- agent là **router chạy lặp** (keyword 06): mỗi vòng chọn "đường" tiếp theo, và lần này model chọn;
- agent là **quy trình mà thứ tự bước do model quyết lúc chạy**, thay vì do code viết sẵn;
- với model, mỗi vòng vẫn là **một lời gọi không trạng thái** (keyword 04): "trí nhớ" của agent là lịch sử mà **code** gửi lại.

**Hệ quả.** Mọi thứ của keyword 05 (model chỉ đề nghị; cổng; ghi đúng một lần; UNKNOWN; injection) giờ xảy ra **nhiều lần trong một lượt**, và mỗi lần là một cơ hội sai mới.

#### 5.2.2 Ai dừng vòng: code, không phải model

**Model không có lý do nội tại để dừng đúng lúc.**
- Nó dừng khi **sinh ra** chữ "xong", tức là một lần bốc token (keyword 01).
- Nó có thể lặp mãi một lời gọi sai, hoặc dừng sớm khi chưa đủ dữ liệu.

**Sáu cái phanh, đều do code giữ** (tệp hiểu 3 §5.10: `max_steps / time / tokens / tool_calls / cost`, ngắt mạch khi lỗi lặp). Lab `kw12/vong` mới có **2** trong 6 (số bước, lỗi liên tiếp); bốn phanh còn lại là bài cho anh ở L3.1:

| Phanh | Chặn gì | Vượt thì |
|---|---|---|
| **số bước** tối đa | vòng không bao giờ "xong" | dừng, trả "chưa trả lời được", ghi lý do |
| **thời gian** tổng | khách chờ vô hạn (keyword 04, trần tổng) | dừng, lỗi có kiểu |
| **token** tổng | lịch sử phình, tiền n² (keyword 02) | dừng hoặc rút gọn có nhãn |
| **số lời gọi tool**, nhất là tool **ghi** | ghi lặp, tác dụng phụ trùng | dừng; tool ghi dùng khoá chống trùng (keyword 05) |
| **tiền** tổng (`cost`) | một lượt đốt tiền quá trần, kể cả khi mỗi bước đều "đúng" | dừng, ghi tiền đã tiêu từ `usage` (keyword 11, 5.2.7) |
| **lỗi liên tiếp** (ngắt mạch) | model kẹt lặp một lời gọi sai | dừng sớm, trước khi hết số bước |

**Thí nghiệm 1:** model giả "kẹt" gọi mãi một tuần không tồn tại. Code ngắt ở **bước 3**, vì lỗi liên tiếp vượt trần 2, không chạy tới trần 6 bước. Bỏ phanh lỗi lặp là test **đỏ**.

**Thêm ba điều kiện không chạy tool** (roadmap 2.7):
- `finish_reason` khác `stop` (ví dụ `length`): JSON có thể bị cắt giữa chừng (keyword 04);
- đầu ra không đọc được theo khuôn;
- tool không có trong danh sách.

Cả ba đều là **lỗi**, đếm vào phanh, **không** "sửa cho gần đúng" rồi chạy.

#### 5.2.3 Sai chồng sai: p^k

**Cơ chế** (keyword 04, 5.2.9). Mỗi bước model là một lần đề nghị có thể sai, với xác suất đúng p. Một lượt k bước **đều** phải đúng thì:

```text
P(cả lượt đúng) = p^k        (giả sử các bước độc lập)
```

| p mỗi bước | 3 bước | 6 bước | 10 bước |
|---|---|---|---|
| 0,95 | 85,7 % | 73,5 % | 59,9 % |
| 0,90 | 72,9 % | 53,1 % | 34,9 % |

(tính bằng công thức)

**Thực tế còn tệ hơn công thức**, vì các bước **không độc lập**:
- số sai ở bước 2 (đọc nhầm máy) **đi vào** bước 3 (tính hiệu), và bước 3 "đúng" trên dữ liệu sai;
- một kết quả tool chứa câu ra lệnh (keyword 07, 5.2.7) có thể **dắt** mọi bước sau.

**Hệ quả.** Mỗi bước thêm vào vòng phải **trả giá** bằng độ đúng. Bước nào code làm được (tính hiệu, so sánh, lọc) thì để code làm, ngoài vòng.

#### 5.2.4 Agent đấu pipeline cố định

**Cùng việc** "so dầu máy 03 tuần này với tuần trước". Thí nghiệm 3, số minh hoạ:

| Cách làm | Lời gọi model | Token vào | Thời gian | Đúng cả lượt |
|---|---|---|---|---|
| **pipeline cố định**: code đọc hai số, tính hiệu, model chỉ viết một câu | 1 | 800 | 1,7 s | 97,0 % |
| agent 3 bước (đọc, đọc, xong) | 3 | 2.850 | 5,1 s | 85,7 % |
| agent 6 bước (vấp vài lần) | 6 | 7.050 | 10,4 s | 73,5 % |

Token vào tăng nhanh hơn số bước, vì mỗi vòng **gửi lại** lịch sử (keyword 02: tiền tăng theo n²).

**Khi nào pipeline cố định là đủ** (`CLAUDE.md` EAIS §15): *"Nếu sequence đã biết: ưu tiên workflow/state machine. Agent chỉ được mở khi có case chứng minh fixed workflow không đủ."*
- Câu "so dầu tuần này với tuần trước" có thứ tự bước **biết trước**, nên dùng pipeline.
- Báo cáo dầu cuối ngày cũng **biết trước**, nên dùng pipeline (roadmap 2.2).

**Khi nào agent có thể đáng:**
- số bước và loại bước **không biết trước**, phụ thuộc kết quả bước trước. Ví dụ tra nhiều tài liệu, mỗi tài liệu chỉ tới tài liệu khác (keyword 10, agentic RAG);
- **và** đã có số đo cho thấy pipeline cố định **thua** trên loại câu đó, với nhánh nền chạy cùng bộ câu.

#### 5.2.5 Lời khai và vết: lấy gì làm bằng chứng agent làm đúng

**Lời khai:** mọi chữ agent tự viết: "đã đọc", "đã tạo phiếu", "tăng 140 lít". Đó là chữ model sinh (keyword 01), giọng tự tin không mang thông tin (keyword 03).

🎙 LT: *"when you see agents just winging it and guessing, hallucinating, confidently stating that they found the smoking gun for the hundredth time, but it's actually not the real problem, you lose a lot of trust."* (`lt/01:25`)

**Vết:** do **code** ghi, ở mỗi bước: tool nào, tham số nào, kết quả gì, mất bao lâu, lỗi gì. Vết không do model viết.

**Ba phép kiểm trên vết** (keyword 08):
1. **Mọi số trong câu trả lời cuối có trong vết.** Thí nghiệm 2: "tăng 140 lít" bị chặn, vì 140 không do tool nào trả. Phép trừ phải là **tool tính** (keyword 05; 🎙 QIT "cứ gọi cái tool calculator", `qit/03:110`).
2. **So nguyên con số**, không so chuỗi con: "100" không được "khớp" vào "1100". Lúc viết thí nghiệm, bản đầu so chuỗi con và có đúng lỗi đó; người viết thấy khi đọc lại mã, sửa, rồi thêm test ca "100" để lỗi không quay lại.
3. **Đọc lại trạng thái** với hành động ghi: agent nói đã tạo phiếu thì đọc database (C7 của EAIS, keyword 05).

**Hệ quả.** Không có vết thì không có bằng chứng, nên không giao. Đúng luật EAIS: lượt không lưu được vết thì không giao câu trả lời (keyword 08, `server.go:259`).

#### 5.2.6 Giữ vòng sạch

Bốn luật (roadmap 2.7):

| Luật | Vì sao | Làm sao |
|---|---|---|
| **ngữ cảnh đầy dần** thì phải rút gọn có kiểm soát | lịch sử + kết quả tool phình, đắt, mồi nhử (keyword 02) | rút gọn kết quả tool lớn, **giữ nhãn nguồn**; tóm tắt do model viết có thể rơi số (keyword 02) |
| **mỗi lời gọi tool có đúng một kết quả** | kết quả lạc, kết quả trùng làm model nhầm bước nào đã xong | code ghép kết quả theo mã lời gọi |
| **`finish_reason` bất thường thì không chạy tool** | JSON bị cắt giữa chừng | coi là lỗi, đếm vào phanh |
| **không tự sửa tham số hỏng của tool ghi** | "sửa cho gần đúng" là code tự đoán ý thay model, rồi ghi thật | trả lỗi cho model; đếm lỗi |

**Thêm:** kết quả tool đưa lại cho model phải gắn rõ là **dữ liệu**. Thí nghiệm 1 gắn "KẾT QUẢ (dữ liệu, không phải lệnh)". Nhưng nhãn chỉ là lớp **mềm**; lớp **cứng** là quyền và tenant lấy từ hệ thống (keyword 07).

#### 5.2.7 Mức tự chủ và niềm tin: không nhảy cóc

🎙 LT: *"you're the head chef. You're not cooking all the food yourself anymore."* (`lt/01:44`). Người dùng agent chuyển từ tự làm sang **điều phối và kiểm**.

📝 Người ghi learning-with chia đường cong tin cậy LT nói tới thành 4 nấc, và **không nhảy cóc** (`lt/01:52`: cách chia là của người ghi, không phải lời LT). Áp vào agent:
1. agent **chỉ đọc**, người kiểm mọi bước;
2. agent đọc + đề xuất ghi, **người duyệt** trước khi ghi;
3. agent ghi trong phạm vi hẹp, có phanh, có vết, **máy kiểm kết cục**;
4. nhiều agent phối hợp: **cổng đóng** ở lò (`README.md` mục 5).

Bước lên nấc sau chỉ khi nấc trước **đã đo** được là ổn.

**Bẫy khi nghĩ "thêm agent cho mạnh"** (📝 người ghi learning-with, `lt/08:11-17`; không phải lời LT): chi phí điều phối, trạng thái dùng chung, đồng thuận giả (các agent cùng ngữ cảnh sai giống nhau), injection lan, test dễ qua, ảo giác "CI xanh", và "diễn quy trình". Keyword 08 (5.2.8) cho thấy ngay "người chấm cùng họ model" cũng đã có lỗ.

#### 5.2.8 Agent trong EAIS: đóng, và vì sao đóng là đúng

**Hiện trạng** (`SOURCE_VERIFIED` @`f24c0e9`):
- route `AGENT` có trong danh sách 12 đường (`core/contracts/contracts.go:212`) nhưng **chưa cài**. Pack khai một ý định đi route này thì **không nạp được**: "route … chưa cài trong luồng hỏi" (`intelligence/intent/intent.go:204-208`, danh sách route đã cài ở `intelligence/intent/intent.go:266-267`; test có sẵn `go test -run TestRouteChuaCaiBiChanLucNap ./intelligence/intent` PASS, chạy 09/11). Nếu vẫn lọt tới lúc chạy, luồng hỏi còn lưới thứ hai: báo lỗi "chưa có capability" thay vì **giả vờ trả lời** (`core/pipeline/ask.go:318-321`);
- mọi luồng hiện có là **pipeline cố định**: hỏi số liệu S0–S10 (0 lời gọi model), hỏi tri thức một lượt, lệnh ghi C0–C7 (keyword 05);
- lớp dự phòng ở S4 được hỏi **một** lần và chỉ được đổi kết quả của luật sang **đúng một** ý định tri thức nó khai; người hỏi thiếu quyền của ý định đó, hay câu hỏi lượng, thì dự phòng không được hỏi; phạm vi, khe vẫn do S5 (`core/pipeline/du_phong_s4.go:87-110`; ý đồ ghi ở chú thích `ask.go:55-57`; keyword 06).

Luồng **L4 WORKFLOW** có 0 mã (tệp hiểu EAIS §6, `DOC_CLAIM`).

**Vì sao đóng là đúng** (`CLAUDE.md` §15, §19):
- *"Agent → mở khi có business case fixed workflow không giải hợp lý được."*
- Ở EAIS, tầng sai đầu tiên đã đo là **router và cấu hình vai** (keyword 10). Một vòng agent đặt **sau** S5 không cứu được câu bị chặn **trước** S5.

**Nếu mở** (bản tổng hợp agentic RAG §4, `ĐỀ XUẤT`, chưa đo):
- không thêm route mới; một chế độ theo cờ pack;
- mỗi bước tool đi **khuôn C0–C7**: kiểm schema, gắn tenant và ACL từ hệ thống (model không thấy tenant), trần bước / token / thời gian;
- tool đầu tiên chỉ đọc (bọc truy hồi tri thức);
- **vết** từng bước;
- **đột biến bắt buộc đỏ**: bỏ trần bước, bỏ kiểm schema, để model điền tenant.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.3: "các bước độc lập" là giả định; agent tự sửa lỗi có thể làm tỉ lệ đúng cả lượt cao hơn p^k. Phải đo.
- 5.2.4: việc không biết trước số bước (điều tra, tìm kiếm mở) thì pipeline cố định có thể không làm được; agent đáng xét khi có ca thật và số đo.
- 5.2.5: vết chỉ là bằng chứng khi do **code** ghi, không do model tự kể.
- 5.2.8: EAIS đóng agent @`f24c0e9`; mở khi có ca thật qua cổng `CLAUDE.md` §19.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Agent tự biết khi nào dừng." | Model dừng khi sinh ra chữ "xong"; có thể lặp mãi hoặc dừng sớm. Code giữ phanh (5.2.2, TN1). |
| 2 | "Thêm bước cho agent thì nó cẩn thận hơn." | Mỗi bước là một lần có thể sai; p^k giảm, và sai chồng sai (5.2.3). |
| 3 | "Agent linh hoạt nên tốt hơn quy trình cố định." | Thứ tự bước biết trước thì pipeline rẻ hơn, nhanh hơn, đúng hơn (TN3; `CLAUDE.md` §15). |
| 4 | "Agent đọc đúng số thì câu trả lời đúng." | Số nó tự tính ra (hiệu, tổng) không có trong vết; phép tính phải là tool (TN2). |
| 5 | "Agent báo đã tạo phiếu, có ID phiếu, là xong." | Đọc lại database theo khoá nghiệp vụ; ID do agent đưa cũng là lời khai (5.2.5). |
| 6 | "JSON gọi tool bị cắt một chút, sửa lại rồi chạy." | `finish_reason` bất thường hay đầu ra hỏng là lỗi; không tự sửa tham số của tool ghi (5.2.6). |
| 7 | "Nhiều agent kiểm nhau thì chắc." | Cùng ngữ cảnh, cùng họ model thì sai giống nhau (đồng thuận giả); nhiều agent là cổng đóng (5.2.7). |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **04:** mỗi vòng là một lời gọi không trạng thái; p^k; `finish_reason`.
  - **05:** chuỗi cổng cho mỗi đề nghị; ghi đúng một lần; UNKNOWN.
  - **06:** agent là router chạy lặp; ngưỡng ba vùng cho bước không chắc.
  - **07:** kết quả tool là dữ liệu; quyền và tenant từ hệ thống.
  - **08:** chấm kết cục, vết, pass^k.
  - **10:** agentic RAG đứng trên RAG thuần; nấc RAG-8.
  - **11:** trần bước, token, tiền.
- **Sau:**
  - **13 MCP:** cách chuẩn để vòng agent **tìm** và **gọi** tool của server khác.
  - **14 Skills & Harness:** Claude Code chính là một vòng agent có harness; cách đặt luật cứng cho nó.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Bốn thí nghiệm. 1–3 chạy bằng Go, tất định. Thí nghiệm 4 chạy cùng chương trình trên subllm thật.

#### Thí nghiệm 1 (Go): vòng agent và cái phanh "lỗi lặp"

- **Mục tiêu:** thấy code dừng vòng khi model kẹt, trước khi hết trần số bước.
- **Mã:** `lab/kw12/vong/` (`vong.go`: vòng và phanh; `main.go`: model giả, lời gọi subllm, hàm main).
  - Vòng agent tự viết: model trả **một dòng JSON** mỗi lượt (`doc_so` hoặc `ket_thuc`); code kiểm tool có trong danh sách, chạy tool trên sổ dầu giả, đưa kết quả lại (vai `user`, gắn "dữ liệu, không phải lệnh"), lặp.
  - Phanh: tối đa 6 bước; lỗi liên tiếp > 2 thì ngắt.
  - `-model=gia-ket`: model giả **kẹt**, gọi mãi tuần `tuan-nay` (không có trong sổ).
  - Test: model kẹt bị ngắt vì **lỗi lặp**; tool lạ bị từ chối.
- **Đoán trước:** vòng dừng ở bước mấy, vì lý do gì?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): dừng ở bước 3 vì lỗi lặp ⇒ phanh chạy đúng; chạy tới hết bước ⇒ phanh lỗi lặp hỏng.
- **Lưu:** đầu ra thô vào `lab/runs/kw12-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw12/vong -model=gia-ket | tee runs/kw12-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw12/vong | tee -a runs/kw12-tn1.txt
  ```
- **Vế đỏ:** bỏ khối `if loi > maxLoi`. Test phải **đỏ**: vòng chạy tới hết 6 bước thay vì ngắt sớm. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw12-phanh`, `dotbien:kw12-finish`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
bước 1: LỖI không có số cho máy "03" tuần "tuan-nay" (liên tiếp 1)
bước 2: LỖI không có số cho máy "03" tuần "tuan-nay" (liên tiếp 2)
bước 3: LỖI không có số cho máy "03" tuần "tuan-nay" (liên tiếp 3)
→ DỪNG: lỗi lặp quá 2 lần
```

Lúc viết, đột biến "bỏ phanh lỗi lặp" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Model giả không bao giờ tự "học" sau lỗi; model thật thường sửa được sau một lần báo lỗi, nhưng **không phải luôn**. Phanh không trông vào việc model biết sửa.
- Không có phanh lỗi lặp thì vòng chạy tới trần số bước. Không có cả trần số bước thì chạy tới khi hết tiền hoặc hết giờ. Mỗi lần lặp là một lời gọi model, tức là tiền (keyword 11: đếm cả lời gọi lỗi).
- Lý do dừng được **ghi ra**, không im lặng. Câu trả lời cho người hỏi là "chưa trả lời được", không phải một câu bịa.
</details>

#### Thí nghiệm 2 (Go): vết là bằng chứng: số trong câu trả lời phải có trong vết

- **Mục tiêu:** thấy một câu trả lời **đúng** vẫn bị chặn, vì có một con số không đến từ tool nào; và vì sao điều đó là đúng.
- **Mã:** cùng `lab/kw12/vong/`, `-model=gia-tot`: model giả đọc đúng hai tuần, rồi trả lời kèm hiệu số **tự tính**.
  - Hàm `soNgoaiVet`: mọi số trong câu trả lời cuối (trừ đúng chuỗi "03", mã máy của bài; đây là **luật có dòng bảng**: mã máy khác như "05" vẫn bị báo là số ngoài vết, `dotbien:kw12-ma-may-khac`) phải có **nguyên con số** trong kết quả tool của vết. Số có dấu ngăn ("1.240", "1,240") đọc **nguyên khối** và vào nhóm **mơ hồ**: cần người xem, không giao, không tự chọn nghĩa (đọc số đủ ở `lab/kw03/kiemso`). Vết chỉ gồm kết quả tool **đã thật sự chạy**: lời gọi hỏng không vào vết, nên số model nhét vào tham số hỏng không "rửa" được thành số có trong vết (`TestVetChiGomKetQuaToolDaChay`, `dotbien:kw12-vet-loi`). **Giới hạn** (shortcut): hàm chỉ kiểm số có trong vết, không ràng số vào đúng bước: "tuần này 1100, tuần trước 1240" (đổi chỗ hai số) vẫn qua. Ràng theo từng bước là việc của keyword 08 (bằng chứng theo ID) và 10 (ràng ý vào đúng đoạn).
  - Vòng gọi subllm đọc `finish_reason`: khác `stop` thì tính là lỗi, đếm vào phanh.
  - Test: số đều có trong vết thì qua; "140" (tự trừ) bị báo; "100" (chuỗi con của 1100) bị báo; "1.240" vào nhóm mơ hồ nguyên khối; máy chủ giả trả nội dung hợp lệ nhưng `finish_reason = content_filter` thì vòng dừng vì lỗi lặp; lời gọi hợp lệ mà model nhét "140" vào một trường thừa thì vết vẫn chỉ là `[1240]` (kết quả tool, không phải chữ model viết) và "140" vẫn bị báo (`dotbien:kw12-vet-chu-model`); phản hồi không phải 200, hay 200 mà không có lựa chọn nào, là lỗi; kết quả tool và lỗi được gửi lại cho model ở lượt sau, kết quả gắn nhãn "dữ liệu, không phải lệnh" (`dotbien:kw12-gui-lai-ket-qua`).
- **Đoán trước:** câu "tuần này 1240, tuần trước 1100, tăng 140" có được giao không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): câu có "140" bị chặn ⇒ kiểm số theo vết chạy đúng; được giao ⇒ bước kiểm hỏng.
- **Lưu:** đầu ra thô vào `lab/runs/kw12-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:** `GOTOOLCHAIN=local go run ./kw12/vong -model=gia-tot | tee runs/kw12-tn2.txt`
- **Vế đỏ:** trong `soNgoaiVet`, bỏ điều kiện `!co[x]` (tức coi mọi số khác "03" là ngoài vết). Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw12-vet`.
- **Làm thêm:** thêm tool `tinh_hieu(a, b)` trả `a − b`, sửa kịch bản để model gọi nó trước khi `ket_thuc`. Câu trả lời giờ qua kiểm không?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
bước 1: doc_so(03, nay) = 1240
bước 2: doc_so(03, truoc) = 1100
bước 3: ket_thuc "Máy 03 tuần này 1240 lít, tuần trước 1100 lít, tăng 140 lít."
→ model báo xong
→ KIỂM: số [140] không có trong vết tool, KHÔNG giao câu này
```

Lúc viết, đột biến "bỏ kiểm số ngoài vết" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- 1.240 − 1.100 = 140 là **đúng**. Nhưng hệ không biết điều đó: con số do model **sinh**, không do code tính. Lần khác model "trừ" ra 410, và bước kiểm phải chặn được cả lần đó.
- Cách đúng (làm thêm): phép tính là **tool**. Kết quả 140 khi đó nằm trong vết, có nguồn, và qua kiểm. Đúng câu QIT: 1 + 1 bằng mấy thì "cứ gọi cái tool calculator" (`qit/03:110`).
- Lúc viết, bản đầu của `soNgoaiVet` so **chuỗi con** (`strings.Contains`), nên "100" sẽ "khớp" vào "1100". Người viết thấy khi đọc lại mã, sửa sang so **nguyên con số**, rồi thêm test ca "100" để lỗi không quay lại. Bộ kiểm cũng phải có test và đột biến (keyword 08, 5.2.9).
</details>

#### Thí nghiệm 3 (Go): agent đấu pipeline cố định trên cùng một việc

- **Mục tiêu:** đặt agent và pipeline cạnh nhau bằng số: lời gọi, token, thời gian, độ đúng cả lượt.
- **Mã:** `lab/kw12/sosanh/main.go`. Mọi tỉ lệ, token, tốc độ là **minh hoạ** (tốc độ giống `kw11/tre`).
  - Pipeline: 1 lời gọi, model chỉ viết câu, đúng 97 %.
  - Agent: mỗi bước một lời gọi, mỗi bước đúng 95 %, mỗi bước gửi lại lịch sử (+150 token).
- **Đoán trước:** agent 6 bước tốn gấp mấy lần token vào so với pipeline? Đúng cả lượt bao nhiêu %?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): đây là phép tính trên giả định: agent 6 bước tốn ≥ 5 lần token ⇒ nhớ **hình dạng** "token tăng nhanh hơn số bước", không dùng làm số đo; agent tốn < 5 lần ⇒ xem lại giả định số bước, kết quả vẫn là phép tính, không phải số đo.
- **Lưu:** đầu ra thô vào `lab/runs/kw12-tn3.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** đặt `pBuocModel = 1`: agent mọi số bước phải ra đúng 100,0 %; rồi đặt `pBuocModel = 0,97` và thêm dòng `agent(1)`: dòng đó phải ra 97,0 %, bằng pipeline. Khác ⇒ công thức nhân sai. (Vế đỏ chỉ kiểm phép tính, không kiểm thế giới. Với p = 0,97, agent 3 bước vẫn chỉ 91,3 %: nhiều bước thì tụt, dù mỗi bước tốt bằng pipeline.)
- **Làm:** `GOTOOLCHAIN=local go run ./kw12/sosanh | tee runs/kw12-tn3.txt`
- **Làm thêm:** đổi `pBuocModel` thành 0,99. Agent 6 bước còn thua pipeline về độ đúng không? Về thời gian thì sao?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
cách làm             lời gọi token vào     ra     giây đúng cả lượt
pipeline cố định          1      800     60     1.7s        97.0%
agent 3 bước              3     2850    180     5.1s        85.7%
agent 6 bước              6     7050    360    10.4s        73.5%
```
</details>

<details><summary>Giải thích</summary>

- Agent 6 bước: gấp khoảng **8,8 lần** token vào (7.050 / 800, tính bằng phép chia), gấp 6 lần thời gian, và đúng ít hơn 23,5 điểm phần trăm.
- Token tăng **nhanh hơn** số bước: mỗi vòng gửi lại toàn bộ lịch sử (keyword 02).
- Làm thêm với p = 0,99: 0,99⁶ ≈ 94,1 %, vẫn dưới 97 %, và thời gian vẫn gấp nhiều lần.
- **Giới hạn của bảng:** đây là **phép tính trên giả định** (0,95 mỗi bước của agent, 0,97 cho pipeline, số token mỗi bước do người viết đặt), không phải số đo; nó không thể ra kết quả khác giả định. Nó chỉ cho thấy **hình dạng**: sai số nhân lên theo số bước, token tăng nhanh hơn số bước. Muốn kết luận "pipeline thắng" cho một việc thật thì phải đo cả hai trên cùng bộ câu (keyword 16, TN2).
- Bảng này **không** nói agent luôn thua: với việc mà số bước không biết trước, pipeline cố định có thể **không làm được**. Nhưng câu đó phải được chứng minh bằng ca và số đo (`CLAUDE.md` §19).
</details>

#### Thí nghiệm 4 (subllm): cùng vòng agent, model thật

- **Mục tiêu:** chạy đúng vòng agent của thí nghiệm 1–2 với model thật, đọc **vết** từng bước, và xem phanh và bước kiểm làm việc ra sao.
- **Chi phí:** tối đa 6 lời gọi mỗi lần chạy (trần số bước của chương trình), 3 lần: trần **18** lời gọi. vòng `for` chạy liền 3 lần, không có lần chạy thử nào ngoài 3 lần đó; chưa có ngân sách được duyệt thì chạy khô bằng `-model=gia-ket` (0 lời gọi).
- **Đã kiểm khi viết:** đường gọi subllm của chương trình chạy đúng trên một **máy chủ HTTP giả** (`TestGoiSubllmMayChuGia`): gửi đúng `provider`, `model`, `messages`, đọc đúng nội dung trả về.
- **Đoán trước:**
  - model thật có trả **đúng một dòng JSON** mỗi lượt không, hay bọc thêm chữ (thành lỗi)?
  - nó có tự tính hiệu số không, và bước kiểm có chặn không?
  - nó dừng ở bước mấy?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 lần bọc chữ quanh JSON ⇒ phanh lỗi lặp và cổng JSON là bắt buộc; tự tính hiệu và bị chặn ⇒ bước kiểm làm việc; dừng ở trần ⇒ ghi lý do dừng.
- **Thay đổi:** không đổi gì giữa 3 lần: đo dao động của vòng; Vế đỏ đổi model sang `gia-ket`.
- **Cỡ mẫu:** n = 3, **SMOKE**: cho thấy model thật **có thể** làm gì trong vòng này, không nói được tỉ lệ.
- **Lưu:** đầu ra thô vào `lab/runs/kw12-tn4.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** chạy cùng lệnh với `-model=gia-ket` trước: vòng phải dừng vì lỗi lặp. Không dừng ⇒ phanh hỏng, đừng chạy model thật.
- **Làm:**
  ```bash
  for i in 1 2 3; do GOTOOLCHAIN=local go run ./kw12/vong -model=subllm; echo ---; done | tee runs/kw12-tn4.txt
  ```
- **Quan sát:**
  - số bước mỗi lần;
  - số lượt bị lỗi "đọc JSON";
  - câu trả lời cuối có bị chặn vì số ngoài vết không.

<details><summary>Giải thích</summary>

- Lúc viết, người viết không gọi model thật. Chỉ đường gọi được kiểm trên máy chủ giả.
- **Thường thấy:**
  - model đời mới làm đúng khuôn JSON khi lời dặn rõ, nhưng thỉnh thoảng bọc thêm chữ hay dấu \`\`\`, và vòng đếm đó là lỗi;
  - nhiều khả năng nó **tự tính** hiệu số, và bị bước kiểm chặn như thí nghiệm 2.
- Kết quả nào cũng hợp lệ. 3/3 lần trả lời gọn, đúng khuôn là một kết quả; 3/3 lần bị chặn vì "140" cũng là một kết quả, và nói rằng tool tính là cần thiết.
- Ba lần chạy khác nhau (số bước, chữ) là keyword 01: mỗi lần là một lần bốc. Vì vậy chấm agent phải chạy k lần, đọc pass^k (keyword 08).
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| agent đóng (5.2.8) | route `AGENT` (cùng `TOOL`, `WORKFLOW`, `DIRECT_LLM`, `FULL_TEXT_SEARCH`) chưa cài: pack khai nó thì bị chặn lúc nạp; lưới thứ hai lúc chạy báo lỗi, không giả vờ trả lời | `intelligence/intent/intent.go:204-208`; `core/pipeline/ask.go:318-321`; khai báo `core/contracts/contracts.go:204-215` |
| quy trình thuộc code (5.2.4) | luật: workflow / state machine trước; agent chỉ khi có ca | `CLAUDE.md` §15, §19 |
| pipeline cố định thay agent (5.2.4) | lệnh ghi đi C0 → C7, mỗi bước là code; C7 đọc lại | `execution/commands/pipeline.go:56-59`, `:905-964` (keyword 05) |
| đề nghị một lần, quyền ở code (5.2.6) | dự phòng S4 (ở `f24c0e9` là bộ dò chỉ mục tất định `KnowledgeProbe`, `cmd/eais/app.go:302`, không gọi model; bản dùng model chỉ có trong `evals/rag`) chỉ đổi sang đúng một ý định; kiểm quyền của ý định đó trước khi hỏi; phạm vi, khe do S5 | `core/pipeline/du_phong_s4.go:87-110` (keyword 06) |
| vết là bằng chứng (5.2.5) | không lưu được vết thì không giao | `cmd/eais/server.go:259` (keyword 08) |

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **L4 WORKFLOW** | 0 mã; nếu có, quy trình nhiều bước nên là state machine trước, agent sau |
| **(b) Hỏi tri thức** | agentic RAG = nấc RAG-8, chưa mở (keyword 10) |
| **(c) Lệnh ghi** | khuôn C0–C7 là cái mỗi bước tool của một vòng agent phải đi qua |
| **L10 ĐIỀU PHỐI** | chính EAIS được build bằng một vòng agent (Claude Code), keyword 14 |

### 5.7 Mindset

- 🎙 LT: *"when you see agents just winging it and guessing, hallucinating, confidently stating that they found the smoking gun for the hundredth time, but it's actually not the real problem, you lose a lot of trust."* (`lt/01:25`)
- 🎙 LT: *"when I looked at the actual tool calls I noticed it wasn't actually reading the code that I thought should be affected... it's just completely hallucinating."* (`lt/01:28`). Vết lời gọi tool thật là bằng chứng; lời agent kể thì không.
- 🎙 LT: *"you're the head chef. You're not cooking all the food yourself anymore."* (`lt/01:44`).
- 🎬 QIT (`qit/15:117-120`): **looping** (agent chạy liên tục, không cần người) là cách dùng đốt token có lợi cho bên bán. 💡 Mỗi vòng thêm phải được trả bằng độ đúng và tiền đo được.
- **EAIS** `CLAUDE.md` §15, §19: workflow trước; agent mặc định đóng.
- 💡 Người viết: câu hỏi đầu tiên không phải "dùng framework agent nào" mà là "**thứ tự bước có biết trước không?**". Biết thì viết pipeline.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q1** (có cần agent không) · **Q2** (phanh, kiểm là lõi; model đề nghị là rìa) · **Q4** (chứng minh bằng vết và kết cục) |
| chuỗi Goal-first | **Agent Task Design** (tool, phanh, vết) → **Experiment & Verification** (agent đấu pipeline trên cùng việc) |
| 5 năng lực | **Agentic Workflow & Harness** · **Verification-Driven Engineering** |
| Known / Unknown | "câu trả lời đúng vẫn phải bị chặn nếu số không có trong vết" từ *unknown unknowns* sang *known* |

### 5.8 Tự kiểm

**Câu 1.** Vẽ vòng agent và kể 6 cái phanh. Mỗi phanh chặn kiểu hỏng nào?

<details><summary>Đáp án</summary>

Vòng: model đề nghị → code kiểm → chạy tool → kết quả là dữ liệu → ghi vết → lặp (5.1).

Phanh:
1. **số bước**: vòng không bao giờ xong;
2. **thời gian**: khách chờ vô hạn;
3. **token**: lịch sử phình, tiền n²;
4. **số lời gọi tool** (nhất là tool ghi): ghi lặp;
5. **lỗi liên tiếp**: model kẹt (TN1);
6. **tiền**: một lượt đốt quá trần, kể cả khi mỗi bước đều đúng (tính từ `usage`, keyword 11).

Thêm: `finish_reason` bất thường, đầu ra không đọc được, tool lạ đều là lỗi, đếm vào phanh.
</details>

**Câu 2.** Một agent 8 bước, mỗi bước đúng 95 %. Độ đúng cả lượt bao nhiêu? Vì sao số thật có thể còn thấp hơn?

<details><summary>Đáp án</summary>

0,95⁸ ≈ 0,663, tức khoảng 66 % (tính bằng công thức).

Thấp hơn vì các bước **không độc lập**: số sai ở một bước đi vào các bước sau; một kết quả tool chứa câu ra lệnh có thể dắt mọi bước sau; ngữ cảnh đầy dần làm bước sau kém hơn (mồi nhử, keyword 02).
</details>

**Câu 3.** "Báo cáo tổng dầu cuối ngày cho từng đội" nên làm bằng agent hay pipeline? Vì sao? Thử nghĩ một việc trong miền dầu mà agent có thể đáng.

<details><summary>Đáp án</summary>

- **Pipeline:** thứ tự bước biết trước (lấy giao dịch trong ngày → cộng theo đội → so định mức → viết báo cáo bằng mẫu). Mọi bước là code; model nếu có chỉ viết lời. Rẻ, nhanh, đúng, tái lập (`CLAUDE.md` §15).
- Agent **có thể** đáng: điều tra một khoản chênh lệch bất thường, khi phải lần theo nhiều nguồn (phiếu, nhật ký máy, tin nhắn hiện trường) mà bước sau phụ thuộc điều tìm được ở bước trước. Agent chỉ đọc, có phanh, có vết, người duyệt kết luận. Và vẫn phải đo xem một quy trình điều tra cố định có đủ không trước khi mở.
</details>

**Câu 4.** Agent trả lời "máy 03 tuần này tăng 140 lít so với tuần trước", và vết có hai lần `doc_so` trả 1240 và 1100. Câu này đúng. Có giao không? Sửa hệ thế nào?

<details><summary>Đáp án</summary>

Không giao: 140 không có trong vết (TN2). Hệ không phân biệt được "model trừ đúng" với "model trừ sai", vì cả hai đều là chữ model sinh.

Sửa: thêm **tool tính** (`tinh_hieu`), để 140 đến từ code và nằm trong vết. Hoặc tốt hơn với việc này: dùng **pipeline cố định**, code đọc hai số và tính hiệu, model chỉ viết câu (TN3).
</details>

**Câu 5.** Gặp route `AGENT`, EAIS làm gì? Vì sao "báo lỗi" tốt hơn "để model trả lời tạm"?

<details><summary>Đáp án</summary>

Pack khai một ý định đi route `AGENT` thì **không nạp được**: EAIS chặn lúc nạp với lỗi "route AGENT chưa cài trong luồng hỏi" (`intelligence/intent/intent.go:204-208`), tức là một lỗi cấu hình có tên, trước cả khi có câu hỏi nào. (Lưới thứ hai ở `ask.go:318-321` chỉ chạm tới khi đường nạp bị đi vòng.)

Tốt hơn vì: trả lời tạm là **giả thành công**. Người hỏi nhận một câu nghe hợp lý mà không qua đường nào được thiết kế, không có kiểm, không có vết đúng nghĩa. Lỗi có tên thì người vận hành thấy và sửa; câu trả lời tạm thì **hỏng âm thầm**.
</details>

**Câu 6.** Vòng agent nhận từ model một JSON gọi tool ghi, nhưng `finish_reason = "length"` và JSON thiếu dấu đóng. Code nên làm gì? Vì sao không sửa dấu cho xong?

<details><summary>Đáp án</summary>

Không chạy tool. Coi là **lỗi**, đếm vào phanh, báo lại model (hoặc dừng).

Không sửa vì:
- JSON bị cắt có thể thiếu **tham số** quan trọng, không chỉ dấu đóng;
- "sửa cho gần đúng" là code tự đoán ý rồi **ghi thật**: tác dụng phụ không ai đề nghị (roadmap 2.7);
- với tool ghi, sai là tốn tiền thật.
</details>

**Câu 7.** Đồng nghiệp đề xuất: "dùng 3 agent: một làm, một soát, một chấm, cho chắc". Kể 3 rủi ro và điều kiện trước khi làm.

<details><summary>Đáp án</summary>

- **Đồng thuận giả:** cùng họ model, cùng ngữ cảnh thì sai giống nhau; "soát" và "chấm" gật theo người làm (keyword 08, 5.2.8).
- **Tiền và thời gian nhân lên**; trạng thái dùng chung giữa các agent dễ lệch.
- **Injection lan:** chữ độc ở bước của agent đầu đi vào ngữ cảnh của agent sau.

Điều kiện: **một agent đúng kỷ luật đã đo được trước** (không nhảy cóc); người chấm khác họ model hoặc **code** chấm; mù tác giả; đo sức bắt lỗi bằng lỗi cài sẵn. Ở lò: nhiều agent là **cổng đóng** (`README.md` mục 5).
</details>

### 5.9 Đọc thêm

Mọi nguồn dưới đây **đã mở khi viết**; tệp này không dẫn nguồn ngoài nào chưa mở.

- **Trong lò:**
  - `learning-with/lauren-tan/docs/01`, `08` @`873e975` (đường cong tin cậy; bẫy đa agent, nhãn 📝);
  - tệp hiểu 3 §5.10 (trần vòng agent), §12.2 (chấm agent);
  - `~/application/notes/eais/z-luannt-eais-agentic-rag-C-tong-hop-0511.md` §4 (cách mở agent theo nấc, `ĐỀ XUẤT`);
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` mục 2.2, 2.7;
  - `lab/04-ROADMAP-LAB.md` bài L3.1, L3.2, L7.1, L7.3.
- **Trong EAIS:** `CLAUDE.md` §14, §15, §19; `core/pipeline/ask.go` (route chưa nối).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| model thật làm gì trong vòng (đúng khuôn, tự tính, số bước) | `UNKNOWN` (thí nghiệm 4 là SMOKE, chưa chạy) | chạy thí nghiệm 4 ≥ 20 lần, đọc pass^k |
| đường gọi subllm của chương trình | `TEST_VERIFIED` trên máy chủ giả (`httptest`); chưa chạy với subllm thật | chạy thí nghiệm 4 |
| agent thua pipeline cả ở việc của EAIS | `THEORY` + minh hoạ (TN3) | A/B trên bộ câu nhiều bước thật, có nhánh nền (bài L7.1) |
| L4 WORKFLOW có 0 mã | `DOC_CLAIM` (tệp hiểu EAIS §6) | grep thư mục / route WORKFLOW trong mã |
| chương trình `vong` (phanh, kiểm số ngoài vết) | `TEST_VERIFIED` cho các luật có đột biến đỏ trong `lab/cong/dotbien`; các luật soát vòng 4 tìm ra (đột biến sống) đã có test và dòng bảng ngày 09/11 (xem cuối mục này); luật chưa có dòng trong bảng vẫn là `UNKNOWN` | người soát tự nghĩ đột biến mới; luật nào còn sống thì thêm test và dòng `dotbien.tsv` |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw12/vong`: `TestPhanhSoBuoc` (`dotbien:kw12-max-buoc`), `TestBuocDungDatLaiDemLoi` (`dotbien:kw12-dat-lai`), `TestSoDauPhayLaMoHo` (`dotbien:kw12-dau-phay`).
- dẫn mã dự phòng `core/pipeline/du_phong_s4.go:87-110`.
- `vong` tách hai tệp (`vong.go`: vòng và phanh; `main.go`: phần nối), mỗi tệp dưới 120 dòng; TN4 ghi vòng chạy liền 3 lần, không có lần thử ngoài.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw12/vong`: test vết chỉ gồm kết quả tool đã chạy (`dotbien:kw12-vet-loi`).
- giới hạn "không ràng số vào đúng bước" ghi ở TN2 và chú thích `shortcut:` trong `vong.go`.

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw12/vong`: luật "tool lạ bị từ chối" có dòng bảng và test bốn tên lạ (`dotbien:kw12-tool-la`); câu "trừ mã máy" ghi rõ chỉ bỏ "03" (`shortcut`); 5.9 ghi mọi nguồn đã mở.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- `kw12/vong`: test phanh dừng đúng ở bước 3 (`dotbien:kw12-phanh-dung-buoc`).

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: "vết chỉ gồm kết quả tool" chưa có test so **nội dung** vết → `TestVetLaKetQuaToolKhongPhaiChuModel` (`dotbien:kw12-vet-chu-model`).
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): phản hồi không phải 200 là lỗi; kết quả tool và lỗi được gửi lại cho model, kết quả gắn nhãn dữ liệu (`dotbien:kw12-khong-200`, `dotbien:kw12-gui-lai-ket-qua`); 200 mà không có lựa chọn nào là lỗi, không sập (test `TestGoiSubllmKhongChoice`, không có dòng bảng vì mọi đột biến tắt kiểm này đều làm chương trình sập).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: "không phải 200 là lỗi" mới có ca 500 → thêm 429, 201 (`dotbien:kw12-khong-200-ma-khac`); `finish_reason` rỗng → `TestGoiSubllmFinishRong` (`dotbien:kw12-finish-rong`).
- nhỏ: hàng "model đề nghị một lần" sửa: dự phòng S4 ở `f24c0e9` là bộ dò chỉ mục tất định `KnowledgeProbe` (`cmd/eais/app.go:302`), không gọi model; dòng "Theo phiếu" thêm mục 2.2.

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- số có dấu ngăn và một chữ số sau ("1,5") vẫn mơ hồ nguyên khối (`dotbien:kw12-dau-ngan-mot`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa: số 1–2 chữ số tự bịa ("40") và mã máy khác "03" ("05") chưa có ca → `TestSoNganVaMaMayKhac` (`dotbien:kw12-so-ngan`, `dotbien:kw12-ma-may-khac`).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: ĐẠT):
- nhỏ: "trừ đúng 03" gọi là luật có dòng bảng (`dotbien:kw12-ma-may-khac`), không còn gọi là `shortcut`.
- ngoài bảng, để lại: nhận `ket_thuc` khi JSON sai kiểu trường; bỏ tin `assistant` khi gửi lỗi lại.

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 12 của `README.md`; thêm AC6 (giữ vòng sạch) vào phiếu | — |
| 06/11/2026 | `soNgoaiVet` bản đầu so chuỗi con ("100" khớp "1100"); sửa sang so nguyên con số, thêm test | người viết, trước khi chạy test |
| 06/11/2026 | không dẫn `ask.go:44` (bản tổng hợp C ghi là "trần bước chưa có") vì ở `f24c0e9` dòng đó là chú thích của hằng `howLongTie` (hằng ở `ask.go:46`) | người viết, khi kiểm dòng |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): `soNgoaiVet` cắt "1.240" thành "1" và "240", không báo mơ hồ → đọc nguyên khối, trả nhóm mơ hồ; vòng subllm không đọc `finish_reason` dù sơ đồ ghi có → thêm, kèm test nội dung hợp lệ + `content_filter` (test bản đầu dùng JSON hỏng nên không phân biệt được, người viết sửa); ghi rõ lab mới có 2/5 phanh; kịch bản "tăng 140" là TN2; bảng TN3 là phép tính trên giả định | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: vế đỏ TN3 sửa (p = 1 cho 100 %; 1 bước p = 0,97 cho 97 %); TN4 trần 18, Lưu khớp lệnh. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: thêm phanh tiền (6 phanh); nhãn 📝 cho `lt/01:52`, `lt/08:11-17`; DoD có L7.1, L7.3; trần TN4 nói rõ lần thử là lần đầu. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | quét đột biến tự sinh trước soát vòng 10: thêm ca biên và dòng bảng (cuối 5.10) | người viết (công cụ `log/cong-cu/tusinh.py`) |
| 10/11/2026 | soát độc lập vòng 10: KHÔNG ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
