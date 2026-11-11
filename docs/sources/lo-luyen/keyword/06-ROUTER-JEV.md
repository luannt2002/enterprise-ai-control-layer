# 06. Router / Jev: chọn đường cho câu hỏi bằng luật trước, model sau, có ngưỡng do code giữ

> **Đọc trước:** `01-LLM.md` (5.2.6 lấy mẫu, 5.2.9 vì sao không tất định), `04-API-MESSAGES.md` (5.2.8 đúng khuôn ≠ đúng nghĩa), `05-TOOL-CALLING.md` (model chỉ đề nghị).
> **Mục tương ứng trong roadmap:** 4.1, 4.2, 4.3, 4.5 (4.4 nằm ở keyword 11).
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 **ĐẠT**; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người phải quyết mỗi câu hỏi tới bot đi đường nào (tra sổ số liệu, tìm tài liệu, hỏi lại, từ chối),
> **tôi muốn** hiểu khi nào luật đủ, khi nào cần model, Jev ra đời để giải bài gì, và ngưỡng phải do ai giữ,
> **để** route tin được, rẻ, và không bao giờ để một câu số liệu rơi vào đường tài liệu chỉ vì model "hôm nay nghĩ khác".

**Kịch bản hỏng thật** (EAIS, `docs/ROADMAP-RAG.md:641-656` cho bảng số, `:659-664` cho ca hỏng, @`f24c0e9`):
- Một phương án dò chỉ mục ở S4 cho kết quả 23/30, trông rất tốt.
- Soát độc lập phát hiện nó **đẩy câu số liệu sang đường tài liệu**. Ví dụ "Hôm qua kho xuất mấy lít dầu?" được trả lời bằng một **đoạn quy trình** thay vì con số.
- Nguyên nhân (`docs/ROADMAP-RAG.md:661`): phương án đó dò cả câu "ý định số liệu thiếu khe" và câu "hỏi lại nghĩa số liệu". Câu không có chữ "bao nhiêu" chỉ là **dấu hiệu** làm lỗi lộ ra. Đã sửa: chỉ dò khi luật không nhận ra ý định (`:662`).

Sau keyword này anh nói được:
- vì sao chuyện đó xảy ra;
- vì sao luật đúng phải **hỏi lại** thay vì đoán;
- vì sao Jev 24/30 vẫn **không được dùng**.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 01 (lấy mẫu, không tất định), 04 (khuôn ≠ nghĩa), 05 (model chỉ đề nghị) | AC của ba tệp đó đã tích trong `lab/SO.md` |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw06/...` |
| subllm sống (cho thí nghiệm 4) | `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | luồng hỏi của EAIS | được hỏi "chỗ nào chọn đường, chỗ nào có model" | chỉ ra S4 là **luật** (`intent.go:410`), lớp viết lại câu hỏi (model, khi pack và biến môi trường cùng bật) chạy khi luật **không** nhận ra câu, **hoặc** khi luật đã nhận ra một ý định tri thức mà hội thoại có lượt trước (`hoi_thoai.go:74-87`); câu mở hội thoại mà luật không nhận ra thì dò chỉ mục trước (`ask.go:154-167`), S5 là luật quyền và phạm vi (`router.go:139`) | 5.2.1, 5.6, câu 1 |
| AC2 | câu "dùng structured output / Jev là AI tất định rồi" | phản biện | phân biệt **7 cấp tất định**, nói structured output và Jev chỉ cho **cấp khuôn**, không cho cấp giải mã hay cấp ngữ nghĩa | 5.2.3, câu 2 |
| AC3 | một model quyết định kiểu Jev | được hỏi "nó giải bài gì, không giải bài gì" | nhãn **luôn hợp lệ** (tập đóng, có xác suất), nhưng **vẫn lật** qua ngưỡng; phần tất định nằm ở code bọc quanh | 5.2.4, TN2, câu 3 |
| AC4 | bảng đo Jev của EAIS | được hỏi "vì sao 24/30 mà không dùng" | nói cổng khai trước (bớt ≥ 30 % lỗi), số đã chạy (bớt 1/7 lỗi, 14 %, so với B1 **có lỗi**), vì sao kết cục của cổng là `UNKNOWN` (B1 đã sửa chưa đo), và hai phát hiện đắt hơn (lỗi do cấu hình quyền và do tìm tài liệu) | 5.2.7, 5.6, câu 4 |
| AC5 | một điểm số từ model | đặt ngưỡng | ba vùng (làm / hỏi lại hay chuyển người / từ chối); ngưỡng **chọn trên bộ này, kiểm trên bộ khác**; nói vì sao | 5.2.5, TN3, câu 5 |
| AC6 | hai phương án router | so sánh | đo theo **đường**, đếm riêng "sai tự tin" và "hỏi lại", luôn có **nhánh nền đơn giản nhất** chạy trên **cùng** bộ câu | 5.2.7, TN1, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy đủ 4 thí nghiệm. Đầu ra subllm lưu ở `lab/runs/kw06-*.txt`, ghi nhãn **SMOKE**.
- [ ] Thí nghiệm 1: tự sửa luật cho câu 5, 6, 10, chạy lại, và `go test ./kw06/luat` vẫn xanh.
- [ ] Đã trả lời 7 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Bài lab L5.1 và L5.2 (`lab/04-ROADMAP-LAB.md`) ĐẠT.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** hiểu bước "chọn đường" của một hệ AI doanh nghiệp tới cơ chế, đủ để thiết kế, đo và quyết có thêm model vào bước đó hay không.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 4.1–4.3 và 4.5 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:289-314`, `:321-336`): 5.2.2–5.2.7 · các đường route của EAIS: 5.6 · câu hỏi gốc của anh 100 lần ra 100 kết quả thì Jev giúp gì: 5.2.4 và TN2 (Jev không làm cùng câu ra cùng đáp án; nó giữ đáp án trong tập đóng, phần tất định là ngưỡng và code bọc quanh).
  - router là gì; luật trước, model sau;
  - 7 cấp tất định;
  - Jev là gì, ra đời giải bài gì;
  - ngưỡng ba vùng và cách chọn ngưỡng;
  - đường lùi khi model lỗi;
  - đo router;
  - ca thật của EAIS.
- **Không gồm:**
  - chọn model nào cho việc nào theo **tiền** (specialized model routing, keyword 11);
  - kiểm quyền chi tiết (keyword 07);
  - tự huấn luyện model quyết định (cổng đóng, `README.md` mục 5).

### 5.1 Diagram (workflow)

**Một câu:** router nhận câu hỏi đã chuẩn hoá và người hỏi, rồi trả **một đường đi**. Luật chạy trước. Model, nếu có, chỉ được **đề nghị**: khi luật không nhận ra câu, hoặc để viết lại câu tri thức có ngữ cảnh hội thoại. Code giữ ngưỡng, kiểm lại quyền, và hỏi lại khi không chắc.

```text
 câu đã chuẩn hoá (S2) + thực thể (S3) + người hỏi
              │
              ▼
 ┌─── S4 Ý ĐỊNH ─────────────────────────────────────────────────────────┐
 │  LUẬT từ khoá (tất định, 0 đồng)                                       │
 │    khớp đúng 1 ý định ──────────────────────────────► ý định           │
 │    khớp ≥ 2 (hoà nhau) / thiếu thuật ngữ / thiếu nghĩa ─► S5 HỎI LẠI   │
 │    không khớp gì ──► (nếu bật) dò chỉ mục / model ĐỀ NGHỊ một ý định   │
 │                        dùng: đổi ý định · không dùng / lỗi: giữ luật   │
 │                        (ba vùng có "hỏi lại": thiết kế ở 5.2.5, lab TN3) │
 └────────────────────────────────────────────────────────────────────────┘
              │
              ▼
 ┌─── S5 ROUTE (luật quyền, phạm vi, khe) ────────────────────────────────┐
 │  có quyền? trong phạm vi? đủ khe (kỳ, đơn vị)?                          │
 │    không ──► TỪ CHỐI / HỎI LẠI          có ──► một trong 12 đường        │
 └────────────────────────────────────────────────────────────────────────┘
              │
   SỐ LIỆU (S6 truy vấn, S8 dựng câu bằng mẫu)   TRI THỨC (RAG)   HỎI LẠI   TỪ CHỐI / NGƯỜI
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Router là gì, và vì sao chọn sai đường đắt hơn trả lời sai

**Cơ chế.** Router là một hàm `(câu hỏi, người hỏi) → đường đi`. Ở EAIS nó gồm hai bước:
- **S4 Ý định:** câu này muốn gì? Hỏi số liệu, hỏi tài liệu, hay chưa rõ?
- **S5 Route:** với ý định đó, người này **được phép** không, câu đã **đủ khe** chưa (đủ kỳ, đủ đơn vị), và đi **đường nào**?

EAIS khai 12 đường (`core/contracts/contracts.go:204-215` @`f24c0e9`): `DIRECT_LLM`, `SQL_QUERY`, `FULL_TEXT_SEARCH`, `RAG`, `HYBRID_RETRIEVAL`, `CALCULATION`, `TOOL`, `WORKFLOW`, `AGENT`, `CLARIFICATION`, `HUMAN_ESCALATION`, `REJECT`. Luồng hỏi hiện mới nối 7 đường (`ask.go:252`, `:276`, `:280`, `:301`); còn `DIRECT_LLM`, `FULL_TEXT_SEARCH`, `TOOL`, `WORKFLOW`, `AGENT` thì chưa nối (`ask.go:319`).

**Vì sao quan trọng.** Mỗi đường có **nguồn sự thật riêng** (keyword 03, mục 5.2.8). Chọn sai đường là **mất hẳn** nguồn đúng:
- câu số liệu đi vào đường tài liệu thì trả về một đoạn quy trình. Câu trả lời trôi chảy, có trích dẫn, nhưng **không trả lời câu hỏi**;
- bộ kiểm ở S9 không cứu được, vì nó kiểm câu trả lời **khớp với bằng chứng của đường đã chọn**. Đường sai thì bằng chứng cũng sai theo.

**Hệ quả.** Router sai là lỗi **khó thấy nhất**: không có lỗi nào ném ra, chỉ có câu trả lời "đúng nhưng lạc đề". Phải đo router riêng (5.2.7), đừng chỉ đo câu trả lời cuối.

**Khi nào điều này không áp dụng:** bot chỉ có **một** đường (ví dụ chỉ hỏi tài liệu) thì không cần router; chỉ cần bước "trong phạm vi hay không".

#### 5.2.2 Luật trước: vì sao luật là nhánh nền mạnh

**Cơ chế.** Luật từ khoá: mỗi ý định một danh sách từ, câu chứa từ nào thì khớp ý định đó.

**Vì sao đặt trước model:**

| Luật có | Model không có (keyword 01) |
|---|---|
| **cùng câu, cùng kết quả**, mọi lần | lấy mẫu và số thực theo lô làm kết quả dao động |
| 0 đồng, vài micro giây | tiền mỗi lần gọi, hàng trăm mili giây trở lên |
| giải thích được: "khớp từ X" ghi vào vết | lý do là phân phối xác suất, không đọc được |
| test được bằng `go test`, đột biến làm đỏ | phải đo nhiều lần, chỉ ra tỉ lệ |

**Luật đúng phải biết mình không chắc.** Đây là chỗ hay làm sai. Luật tốt có **ba** lối ra, không phải hai:
- khớp đúng **một** ý định → nhận;
- khớp **hai trở lên** (hoà nhau) → **hỏi lại**;
- **không khớp** gì → **hỏi lại**, hoặc chuyển sang bước dự phòng.

EAIS làm hai lối đầu ở S5 (`intelligence/router/router.go:150`, `:156`, `:162` @`f24c0e9`): "nhiều ý định cùng khớp", "thiếu thuật ngữ bắt buộc", "hỏi lại nghĩa số liệu" đều ra `CLARIFICATION`, không đoán. Lối thứ ba thì EAIS chọn **từ chối**, không hỏi lại: câu không khớp ý định nào ra `unmatched_route: REJECT` (`tenants/construction/pack/intents.yaml:4`), và dự phòng S4 chỉ chạy khi pack khai `knowledge_fallback` (pack construction không khai). Lab TN1 cho câu không khớp ra hỏi lại: đó là chỗ lab khác EAIS.

**Điểm yếu của luật** (thí nghiệm 1 cho thấy cả ba):
- **câu nói lạ:** "mấy lít" thay vì "bao nhiêu" thì không khớp;
- **chữ con:** "tổng" nằm trong "tổng quan", nên khớp **nhầm** mà vẫn tự tin. Đây là lỗi nguy hiểm nhất của luật, vì nó không hỏi lại;
- **câu hai ý:** khớp cả hai, nên phải hỏi lại hoặc tách câu.

**Hệ quả.** Luật hỏng theo cách **thấy được và sửa được**: thêm từ, thêm ranh giới từ, thêm test. Mỗi câu luật để lọt thành một ca test (bài L5.1).

#### 5.2.3 Bảy cấp "tất định": đừng gộp làm một

"Tất định" bị dùng cho bảy điều khác nhau. Danh sách lấy từ báo cáo research (tệp hiểu 3 §5.2, `THEORY`):

| Cấp | Nghĩa | Router cần cấp này? | Cách đạt |
|---|---|---|---|
| A **khuôn** | đầu ra đúng dạng: là một nhãn trong danh sách | có | structured output, model quyết định (Jev), **code kiểm nhãn ∈ tập** |
| B **giải mã** | cùng đầu vào, cùng đầu ra, mọi lần | có | luật; hoặc cố định model, seed, kernel, lô (keyword 01, 5.2.9) |
| C **tính toán** | phép tính tái lập (thập phân, múi giờ) | ít | code |
| D **ngữ nghĩa** | nhãn **đúng** với ý người hỏi | có, quan trọng nhất | không kỹ thuật nào **bảo đảm**; chỉ **đo** được (5.2.7) |
| E **bằng chứng** | bằng chứng ràng đúng đối tượng | không ở bước này | keyword 08 |
| F **chính sách** | đúng quyền, đúng tách vai | có, ở S5 | **luật** quyền, không bao giờ để model |
| G **vận hành** | đúng hạn, không cũ, chạy lại không đổi | có | code, cache có khoá đúng |

**Kết luận** của chính báo cáo: ổn định hình thức, tái lập phép tính và đúng sự thật là **ba mục tiêu khác nhau**. Nói "AI tất định rồi" mà không nói cấp nào là chưa nói gì.

#### 5.2.4 Jev là gì, và ra đời để giải bài gì

**Bài toán.** Rất nhiều quyết định trong doanh nghiệp **không cần sinh chữ**, chỉ cần **chọn một trong N nhãn**: câu này hỏi số liệu hay tài liệu? Đơn này duyệt hay chuyển người?

**Dùng LLM sinh chữ cho việc chọn nhãn thì dính hai lỗi:**
- trả **nhãn ngoài danh sách**: "Nhãn: SO_LIEU (vì hỏi lượng)", "có lẽ là tài liệu" (💡 dạng minh hoạ do người viết soạn để thử bộ kiểm ở thí nghiệm 4; model thật trả dạng nào thì phải đo) → hỏng **cấp A**;
- mỗi lần một nhãn (keyword 01) → hỏng **cấp B**.

**Cơ chế của model quyết định** như Jev (`qit/07:45`, theo mô tả của chính hãng):
- gửi một trạng thái và các **câu hỏi có kiểu**: chọn 1 trong N, chấm thang điểm, có / không;
- nhận **xác suất cho từng đáp án**, trong một lượt, **không sinh chữ**.

**Nó giải được gì, không giải được gì** (`qit/07:47-53`):

| Hiểu "tất định" là… | Đúng? | Vì sao |
|---|---|---|
| đầu ra luôn thuộc tập đáp án | **đúng** (cấp A) | thiết kế câu hỏi có kiểu |
| cùng câu → cùng đáp án | **sai** (cấp B) | tài liệu của chính hãng: cùng câu, xác suất dao động 0,43–0,53, cắt qua ngưỡng 0,5 |
| "không bịa" | **một phần** | nghĩa thật là không lệch schema; vẫn **sai nghĩa** được (cấp D) |
| router đúng 100 % | **chỉ trên bài dễ** | 30 task tổng hợp, chạy **một** lần |

**Kết luận** (📝 người ghi learning-with, `qit/07:55`): gọi đúng tên là "model quyết định zero-shot, tập đáp án đóng, có xác suất". Phần **tất định** nằm ở **code bọc quanh**: ngưỡng do ứng dụng giữ, ba vùng, lỗi thì quay về đường tất định. Thí nghiệm 2 cho anh tự thấy điều này.

**Câu QIT nói** "đưa về một cái hệ nhất định" (`qit/07:34`) **đúng nếu "hệ" là cả hệ thống** (model + code bọc quanh), sai nếu hiểu là bản thân model.

#### 5.2.5 Ngưỡng ba vùng, và ai giữ ngưỡng

**Cơ chế.** Một điểm số p (xác suất model báo) được chia ba vùng:

```text
 0 ──────── 0,3 ──────────────── 0,7 ──────── 1     (số minh hoạ)
   "không"      HỎI LẠI / NGƯỜI        "có"
```

**Vì sao ba, không phải hai.**
- Một ngưỡng 0,5 thì mọi câu sát 0,5 đều **lật** theo nhiễu (thí nghiệm 2: 48 "có", 52 "không" trên cùng một câu).
- Ba vùng biến chính các câu đó thành **"hỏi lại"**: một quyết định **ổn định** và **an toàn**.

**Ngưỡng do code giữ, không do model.** Model chỉ báo điểm. Ngưỡng nằm trong cấu hình của ứng dụng, có phiên bản, ghi vào vết.

**Chọn ngưỡng thế nào:**
1. **Bộ có nhãn**, tách hai phần: **phát triển** (nhìn để chọn) và **giữ riêng** (chưa nhìn).
2. Chọn ngưỡng trên phần phát triển, theo yêu cầu đặt **trước**. Ví dụ: trong vùng "làm", ≥ 90 % phải đúng.
3. **Kiểm trên phần giữ riêng.** Thí nghiệm 3: phần phát triển đạt 91,3 %, phần giữ riêng chỉ còn **84,6 %**, tức là trượt yêu cầu.
   - Chọn và kiểm trên **cùng** một bộ là tự chấm bài: con số luôn đẹp hơn thật.
4. Hoà thì chọn mức **bảo thủ** hơn (`qit/07:103`).

**Bẫy đã có người gặp** (`DOC_CLAIM`: báo cáo agent C4, `nguon/bao-cao-agent/C4-jev-research-decision-model.md` §0, chưa tự đọc mã gốc):
- **"độ tin" không có một định nghĩa chung**: ít nhất 5 công thức khác nhau trong 5 repo. Ngưỡng của công cụ này không chép sang công cụ kia được;
- một công cụ **bỏ** nhóm có ít hơn 10 mẫu khỏi bản đồ ngưỡng, và khi đó ngưỡng là 0, tức là **không bao giờ từ chối**. Cổng mở toang đúng lúc ít dữ liệu nhất.

**Hệ quả.** Ngưỡng là một **quyết định có số đo**, ghi ai chọn, chọn trên bộ nào, kiểm trên bộ nào. "Dùng 0,5 / 0,7 mặc định" là đoán (`qit/07:111`).

#### 5.2.6 Model lỗi hoặc trả bậy thì sao: đường lùi

Router có model thì phải trả lời trước ba câu:

| Ca | Làm gì | Không làm gì |
|---|---|---|
| model **lỗi** (429, 5xx, quá giờ; keyword 04) | quay về kết quả của **luật**, đếm lỗi | đoán một ý định |
| model trả **nhãn ngoài tập** | coi như **không chắc** → hỏi lại | sửa chữ cho "gần đúng" rồi dùng |
| model chọn một ý định | code **kiểm lại** quyền, phạm vi, khe | tin quyết định của model về quyền |

EAIS làm đúng hàng thứ ba (`core/pipeline/ask.go:55-57` @`f24c0e9`):
- lớp dự phòng của S4 (`IntentFallback`) **chỉ được đổi** kết quả của luật sang **đúng một** ý định tri thức mà nó khai;
- "quyền, phạm vi, khe vẫn do router (S5) quyết";
- lỗi thì "luồng giữ kết quả của luật".

💡 Mẫu tốt nhất cho ba vùng mà báo cáo C4 tìm thấy (`DOC_CLAIM`, chưa tự đọc): luật cứng chạy **trước** model, model lỗi thì **hỏi lại** chứ không đoán, sau khi model chọn thì **kiểm lại luật**, và "cần phê duyệt" là **luật** chứ không phải điểm số.

#### 5.2.7 Đo router, và bài học Jev ở EAIS

**Đo đúng cách:**
- **Bộ câu soạn mù** (người soạn không xem mã luật), **băm trước** khi chạy, **dùng một lần**. Đã đọc kết quả thì bộ đó không còn là bộ giữ kín.
- Đếm theo **đường**, ba cột riêng: **đúng** · **sai tự tin** · **hỏi lại**. Sai tự tin là cột phải gần 0. Hỏi lại thì chấp nhận được, có giá là phiền người hỏi.
- **Nhánh nền đơn giản nhất** (luật) chạy trên **cùng** bộ câu. Không có nhánh nền thì không biết model đáng tiền không.
- **Cổng khai trước:** mức cải thiện tối thiểu để được thêm model, viết **trước** khi chạy.

**Ca thật của EAIS** (`docs/ROADMAP-RAG.md:641-656` @`f24c0e9`). Bộ 64 câu soạn mù, mỗi phương án chạy **một lần** (SMOKE theo chuẩn của lò, xem 5.10):

| Phương án | S4 đúng (trên 30 câu `tra_loi`) | Số câu phải hỏi model (trên cả 64 câu) |
|---|---|---|
| B0 luật cũ | 4 | 0 |
| B1 dò chỉ mục, 0 lời gọi model | 23 | 0 |
| B2 model ở câu kẹt | 24 | 33 |
| B3 model mọi câu | 24 | 37 |
| B4 dò chỉ mục rồi mới hỏi model | 25 | 10 |

- **Cổng khai trước:** bớt ≥ 30 % lỗi S4 so với phương án tất định tốt nhất. **Theo số đã chạy thì không đạt:** B2 chỉ bớt 1/7 lỗi so với B1 (14 %), và số đoạn trích đúng không tăng (`docs/ROADMAP-RAG.md:656`). Nhưng mốc so là B1 **có lỗi** (lưu ý 1). Với B1 đã sửa, ước 21/30, thì B1 sai 9, B2 sai 6, bớt 3/9 ≈ 33 %, vượt ngưỡng 30 %. Bản sửa chưa đo, nên kết cục thật của cổng là `UNKNOWN`, có thể ĐẠT. Chỉ đo B1 đã sửa trên một bộ mới mới quyết được.
- **Lưu ý 1:** bản B1 đã chạy **có lỗi**: đẩy câu số liệu không có chữ "bao nhiêu" sang đường tài liệu (kịch bản ở mục 1). Bản đã sửa ước khoảng 21/30, **chưa đo** (`qit/07:85`).
- **Lưu ý 2, phát hiện đắt hơn cả Jev** (`qit/07:89-90`):
  - phần lớn câu trượt do **cấu hình quyền** thiếu: hiểu đúng ý mà vẫn bị chặn;
  - tầng sai kế tiếp là **tìm tài liệu**, không phải phân loại.
  - Sửa cấu hình lợi hơn mọi phương án có model, và **không tốn đồng nào**.
- **Tín hiệu dương duy nhất của Jev** (roadmap cũ mục 4.5, `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:334`, nguồn ghi theo `qit/07` §4): dùng để **chấm đoạn bổ sung** cho xếp hạng thì chặn được 8/8 câu không có đáp án bị lọt đoạn, nhưng loại oan 6 đoạn đúng. Chỉ chạy thử, chưa dùng thật. Ở đây model làm việc **hẹp**, có số đo, và vẫn có giá (loại oan): đúng vai "model nhỏ cho việc hẹp" của keyword 11.

**Hệ quả.** Trước khi thêm model vào router, phải đo xem lỗi **có nằm ở router không**. Đây là P10 của EAIS: tìm tầng hỏng trước khi đổi hay thêm model.

#### 5.2.8 Khi nào nên dùng model (hay Jev) ở bước chọn đường

**Nên**, khi đủ cả bốn (`qit/07:118`):
1. quyết định ngữ nghĩa **mơ hồ thật**, luật không viết nổi;
2. **chưa có nhãn** để huấn luyện một bộ phân loại nhỏ;
3. **chấp nhận dữ liệu ra ngoài** (bên thứ ba, phải báo trước);
4. có **code giữ ngưỡng và đường lùi**.

**Không nên:**
- đã có nhãn: huấn luyện bộ phân loại nhỏ (`qit/07:68`: 79,7–81,4 điểm so với Jev 72,5, `[ĐO-NGOÀI]`, số của repo cộng đồng, chưa chạy lại);
- việc đã có công cụ chuyên dụng: dùng công cụ đó;
- **quyền, tenant, phiên bản, số liệu, giao dịch**: không bao giờ giao cho model (`qit/07:83`).


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: luật thắng khi tập câu hẹp và ổn định; câu tự do đa dạng thì luật vỡ dần, phải đo tỉ lệ "không nhận ra".
- 5.2.4: Jev chỉ bảo đảm nhãn **hợp lệ** (cấp khuôn), không bảo đảm nhãn **đúng**; số đúng ở EAIS đo trên 30 câu `tra_loi` của bộ 64 câu (SMOKE).
- 5.2.5: ngưỡng chọn trên một bộ câu không chuyển nguyên sang bộ khác (TN3).
- 5.2.8: luật đã đạt ngưỡng trên bộ giữ riêng thì thêm model không đáng; câu đa dạng ngoài luật nhiều thì model chọn đường có thể đáng, nhưng phải qua cổng `CLAUDE.md` §19.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Router là chỗ cần AI thông minh nhất." | Phần lớn câu chọn đường được bằng luật; ở EAIS luật dò chỉ mục kém model 1–2 câu trên 30 theo số đã chạy; bản luật đã sửa ước kém 3–4 câu, chưa đo (5.2.7). |
| 2 | "Structured output / Jev = AI tất định." | Chỉ tất định **cấp khuôn**. Cùng câu vẫn lật, và vẫn có thể sai nghĩa (5.2.3, 5.2.4). |
| 3 | "Luật không chắc thì chọn ý định gần nhất." | Luật không chắc phải **hỏi lại**. Đoán là biến "không chắc" thành "sai tự tin" (5.2.2). |
| 4 | "Ngưỡng 0,5 là mặc định hợp lý." | Câu sát 0,5 lật theo nhiễu; ngưỡng phải chọn bằng số đo, có vùng giữa (5.2.5, TN2). |
| 5 | "Chọn ngưỡng trên bộ đo rồi báo số trên chính bộ đó." | Tự chấm bài: số đẹp hơn thật (TN3: 91,3 % → 84,6 %). |
| 6 | "Model chọn được ý định thì nó cũng biết người này có quyền không." | Quyền luôn do luật ở S5: capability của ý định (`intelligence/router/router.go:215`), phạm vi dữ liệu (`intelligence/router/router.go:247`); câu "hỏi lại nghĩa số liệu" có nhánh từ chối riêng (`router.go:171-173`). |
| 7 | "Trả lời sai thì đổi model phân loại." | Lỗi thường nằm ở cấu hình quyền hay tìm tài liệu (5.2.7). Đo tầng hỏng trước. |
| 8 | "24/30 > 23/30 nên dùng Jev." | Phải qua **cổng khai trước** và tính tiền mỗi câu (33 câu phải hỏi model). Chênh 1 câu trên 30 nằm trong dao động của một lần chạy. |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **01 LLM:** lấy mẫu và số thực theo lô là lý do model **lật** (5.2.4).
  - **04 API:** đúng khuôn ≠ đúng nghĩa; model lỗi thì có mã lỗi để quay về luật (5.2.6).
  - **05 Tool calling:** model chỉ **đề nghị**; ở đây model đề nghị **ý định**, code quyết.
- **Sau:**
  - **07 Multi-tenant & an ninh:** S5 kiểm quyền và phạm vi, phần router không bao giờ giao cho model.
  - **08 Eval:** đo router (bộ câu mù, ma trận nhầm, pass^k).
  - **10 RAG:** đường `RAG` là một lối ra của router; "biết im" dùng lại ngưỡng ba vùng.
  - **11 Compute-aware:** chọn **model nào** cho việc nào theo tiền (specialized model routing).
  - **12 Agent:** agent là router chạy **lặp**: mỗi vòng chọn tool tiếp theo.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Bốn thí nghiệm. 1–3 chạy bằng Go, tất định, không tốn tiền. Thí nghiệm 4 gọi model.

#### Thí nghiệm 1 (Go): router bằng luật trên 12 câu kho dầu

- **Mục tiêu:** thấy luật đúng ở đâu, sai ở đâu, và vì sao "không chắc thì hỏi lại" là lối ra đúng.
- **Mã:** `lab/kw06/luat/main.go`.
  - Hai ý định: `SO_LIEU` (từ: "bao nhiêu", "tổng") và `TAI_LIEU` (từ: "quy trình", "quy định", "định mức", "ai duyệt").
  - Khớp đúng 1 ý định thì nhận; khớp 0 hoặc ≥ 2 thì `HOI_LAI`. Đầu ra in riêng hai lối: **hoà** (≥ 2 ý định, EAIS cũng hỏi lại) và **không nhận ra** (0 ý định; lab hỏi lại, còn pack construction của EAIS từ chối, 5.2.2). Test `TestHaiLoiKhongChac` giữ chỗ tách (đếm ý định khớp), `TestTenLoiKhongChac` giữ tên lối in ra (`dotbien:kw06-ten-loi`).
  - Test: `lab/kw06/luat/main_test.go`.
- **Đoán trước:** trong 12 câu, mấy câu đúng, mấy câu **sai tự tin**, mấy câu hỏi lại? Câu nào sai tự tin?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 câu sai tự tin ⇒ ở câu đó luật phải hỏi lại thay vì đoán; 0 câu sai tự tin ⇒ bộ 12 câu quá dễ, tìm câu khó hơn trước khi tin.
- **Lưu:** đầu ra thô vào `lab/runs/kw06-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw06/luat | tee runs/kw06-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw06/luat | tee -a runs/kw06-tn1.txt
  ```
- **Làm thêm:**
  - sửa luật để câu 5, 6 ("mấy lít", "số dầu") ra `SO_LIEU`, và câu 10 ("tổng quan") **không** ra `SO_LIEU`;
  - mỗi sửa thêm một dòng vào test; chạy lại cả hai lệnh.
- **Vế đỏ:** đổi `if k := khop(cau); len(k) == 1` thành `len(k) >= 1`, tức là bỏ luật "hoà nhau thì hỏi lại". Test phải **đỏ**. Gỡ bằng bản sao. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw06-hoa`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
 1. Hôm qua máy 03 đổ bao nhiêu lít dầu?                 luật: SO_LIEU  đáp án: SO_LIEU  ĐÚNG
 2. Tổng dầu tuần này của đội A?                         luật: SO_LIEU  đáp án: SO_LIEU  ĐÚNG
 3. Quy trình xin vượt định mức dầu thế nào?             luật: TAI_LIEU đáp án: TAI_LIEU ĐÚNG
 4. Ai duyệt khi đổ quá 400 lít?                         luật: TAI_LIEU đáp án: TAI_LIEU ĐÚNG
 5. Hôm qua kho xuất mấy lít dầu?                        luật: HOI_LAI  đáp án: SO_LIEU  KHÔNG CHẮC (không nhận ra) → hỏi lại
 6. Cho xin số dầu đội báo hôm qua                       luật: HOI_LAI  đáp án: SO_LIEU  KHÔNG CHẮC (không nhận ra) → hỏi lại
 7. Định mức dầu máy đào là bao nhiêu?                   luật: HOI_LAI  đáp án: TAI_LIEU KHÔNG CHẮC (hoà) → hỏi lại
 8. Máy 03 có cần bảo dưỡng không?                       luật: HOI_LAI  đáp án: NGOAI    KHÔNG CHẮC (không nhận ra) → hỏi lại
 9. Thời tiết mai thế nào?                               luật: HOI_LAI  đáp án: NGOAI    KHÔNG CHẮC (không nhận ra) → hỏi lại
10. Tổng quan về kho B                                   luật: SO_LIEU  đáp án: NGOAI    SAI (tự tin mà sai)
11. Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao? luật: HOI_LAI  đáp án: HAI_Y    KHÔNG CHẮC (hoà) → hỏi lại
12. máy 05 đổ bao nhiêu lit hôm 05/11                    luật: SO_LIEU  đáp án: SO_LIEU  ĐÚNG

Đúng 5 · Sai tự tin 1 · Không chắc (hỏi lại) 6 · Tổng 12
```

Lúc viết, đột biến `>= 1` làm `go test` **đỏ**; gỡ đột biến thì xanh lại.
</details>

<details><summary>Giải thích</summary>

- **Câu 5, 6** chính là lỗi thật của EAIS (mục 1): câu số liệu không có chữ "bao nhiêu". Ở đây luật **không đoán** nên chỉ thành "hỏi lại". Bản B1 của EAIS thì đoán, và đẩy câu sang đường tài liệu. Cùng một lỗ hổng từ khoá, hai kết cục khác hẳn: một bên **phiền**, một bên **sai**.
- **Câu 10** là lỗi nguy hiểm nhất: "tổng" khớp **chữ con** trong "tổng quan". Luật **tự tin mà sai**, không hỏi lại. Cách chữa là so theo **ranh giới từ**, và thêm câu này vào test.
- **Câu 7** khớp cả "bao nhiêu" lẫn "định mức" nên hỏi lại. Đúng: câu này cần biết người hỏi muốn **định mức** (tài liệu) hay **lượng đã đổ** (sổ). Và nhớ: EAIS hiện chặn lượng lít lấy từ tài liệu (keyword 03, mục 5.2.8).
- **Câu 11** hai ý: hỏi lại, hoặc tách thành hai câu (EAIS tách câu nhiều ý ở đường tri thức, tối đa 3 ý).
- 5/12 đúng trông thấp. Nhưng cột quan trọng là **sai tự tin = 1**. Hỏi lại 6 câu là cái giá của một luật chưa đủ từ, và cái giá đó **thấy được**.
</details>

#### Thí nghiệm 2 (Go): "Jev giả": nhãn luôn hợp lệ, vẫn lật qua ngưỡng

- **Mục tiêu:** tự thấy câu "Jev tất định" đúng ở cấp nào, sai ở cấp nào, và ba vùng cứu được gì.
- **Mã:** `lab/kw06/modelgia/main.go`.
  - Model giả trả P("có") = sigmoid(logit gốc + nhiễu nhỏ mỗi lần gọi). Nhiễu là **minh hoạ** cho lấy mẫu và số thực theo lô.
  - Hai câu: một câu **rõ** (logit −2,2) và một câu **sát ngưỡng** (logit 0).
  - Gọi 100 lần mỗi câu. Đếm theo một ngưỡng 0,5, rồi theo ba vùng 0,3 / 0,7.
  - Seed cố định, nên đầu ra tất định.
- **Đoán trước:** câu sát ngưỡng, 100 lần, mấy lần "có"? Ba vùng thì mấy lần "hỏi lại"?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): câu sát ngưỡng lật cả hai phía trong 100 lần ⇒ một ngưỡng không đủ; vùng "hỏi lại" hút phần lớn lần lật ⇒ dùng ba vùng.
- **Lưu:** đầu ra thô vào `lab/runs/kw06-tn2.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** đưa điểm câu ra xa ngưỡng (ví dụ 0,9): không được lật lần nào. Còn lật ⇒ mô phỏng nhiễu sai.
- **Làm:** `GOTOOLCHAIN=local go run ./kw06/modelgia | tee runs/kw06-tn2.txt`
- **Làm thêm:** tăng `nhieu` lên 0,5, hoặc đổi logit câu rõ thành −0,6. Câu rõ có còn ổn định không? Ba vùng còn giữ được không?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
câu rõ: "đổ 380 lít có cần phó giám đốc duyệt không?"
  P(có) dao động 0.077 – 0.122 qua 100 lần gọi
  một ngưỡng 0,5 : "có" 0 lần, "không" 100 lần
  ba vùng 0,3/0,7: "có" 0 · hỏi lại 0 · "không" 100

câu sát ngưỡng: "đổ đúng 400 lít có cần duyệt không?"
  P(có) dao động 0.445 – 0.573 qua 100 lần gọi
  một ngưỡng 0,5 : "có" 48 lần, "không" 52 lần
  ba vùng 0,3/0,7: "có" 0 · hỏi lại 100 · "không" 0

```
</details>

<details><summary>Giải thích</summary>

- **Cấp A (khuôn) đạt** ở cả 200 lần: đầu ra luôn là một xác suất cho "có / không", không bao giờ ra chữ lạ.
- **Cấp B (cùng câu, cùng kết quả) trượt** ở câu sát ngưỡng: cùng một câu, 48 lần "có", 52 lần "không". Dải 0,445–0,573 giống dải 0,43–0,53 mà tài liệu Jev tự ghi (`qit/07:50`). Số ở đây là **minh hoạ**, không phải số đo Jev thật.
- **Ba vùng** biến 100 lần dao động thành 100 lần "hỏi lại": cùng một quyết định mọi lần. Tức là **tính tất định đến từ code**, không đến từ model.
- Câu rõ thì ổn định ở cả hai cách. Model quyết định tốt ở câu rõ; chính câu mơ hồ mới cần code giữ.
</details>

#### Thí nghiệm 3 (Go): chọn ngưỡng trên bộ này, kiểm trên bộ khác

- **Mục tiêu:** thấy vì sao không được chọn và kiểm ngưỡng trên cùng một bộ (roadmap 4.3).
- **Mã:** `lab/kw06/nguong/main.go`.
  - 80 câu sinh bằng seed cố định (minh hoạ), mỗi câu có điểm do model báo và nhãn đúng / sai.
  - Chia đôi: 40 câu **phát triển**, 40 câu **giữ riêng**.
  - Yêu cầu: trong vùng "làm", ≥ 90 % đúng. Chọn ngưỡng **thấp nhất** đạt yêu cầu trên bộ phát triển (để phủ nhiều câu nhất).
- **Đoán trước:** trên bộ giữ riêng, tỉ lệ đúng cao hơn, bằng, hay thấp hơn 90 %?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): bộ giữ riêng thấp hơn bộ chọn ngưỡng ≥ 5 điểm ⇒ ngưỡng quá khớp: chỉ báo số trên bộ giữ riêng; chênh < 5 điểm ⇒ ngưỡng giữ được trên bộ này, vẫn chỉ báo số trên bộ giữ riêng.
- **Lưu:** đầu ra thô vào `lab/runs/kw06-tn3.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** chọn ngưỡng trên **chính** bộ giữ riêng: số phải cao hơn số kiểm đúng cách. Không cao hơn ⇒ hai bộ quá giống nhau, phép kiểm không phân biệt được.
- **Làm:** `GOTOOLCHAIN=local go run ./kw06/nguong | tee runs/kw06-tn3.txt`
- **Làm thêm:** đổi seed (`rand.NewPCG(6, 7)`) vài lần; ghi tỉ lệ trên bộ giữ riêng. Bao nhiêu lần trượt 90 %?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
ngưỡng chọn trên bộ phát triển: 0.35 (yêu cầu ≥ 90 % đúng trong vùng "làm")

bộ phát triển (đã nhìn để chọn): phủ 23/40 câu, đúng 91.3 %
bộ giữ riêng (chưa nhìn)        : phủ 26/40 câu, đúng 84.6 %
```
</details>

<details><summary>Giải thích</summary>

- Trên bộ đã nhìn, ngưỡng 0,35 "đạt" 91,3 %. Trên bộ chưa nhìn, cùng ngưỡng chỉ được 84,6 %, **trượt** yêu cầu.
- Lý do: khi chọn ngưỡng **thấp nhất** vừa đủ đạt, mình đã tận dụng đúng những câu may mắn của bộ phát triển. Bộ khác không có cùng may mắn đó.
- Vì vậy con số **báo cáo** phải lấy từ bộ giữ riêng. Bộ giữ riêng chỉ dùng **một lần**: đã nhìn rồi thì nó thành bộ phát triển.
- 40 câu mỗi bộ vẫn là ít; đổi seed sẽ thấy con số nhảy. Đó chính là bài học: ngưỡng chọn trên ít dữ liệu thì dao động lớn, nên chọn mức bảo thủ hơn.
</details>

#### Thí nghiệm 4 (subllm): dùng LLM sinh chữ để phân loại, đếm nhãn lạc

- **Mục tiêu:** thấy LLM sinh chữ hỏng **cấp A** và **cấp B** khi làm việc chọn nhãn, và code phải chặn ra sao.
- **Cỡ mẫu:** n = 10 mỗi câu, **SMOKE**: cho thấy hiện tượng **có thể** xảy ra trên model anh dùng, không đủ để nói tỉ lệ. Muốn nói tỉ lệ thì ≥ 20 lần mỗi câu, có ngân sách được duyệt.
- **Thay đổi:** chỉ câu hỏi (4 câu); prompt hệ thống và model giữ nguyên qua 40 lần.
- **Chi phí:** 4 câu × 10 lần = 40 lời gọi ngắn. Chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; trần **40** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Đoán trước:** trong 40 lần, mấy lần model trả nhãn **ngoài tập** (thêm chữ, sai tên)? Câu nào lật nhãn giữa các lần?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 nhãn ngoài tập trong 40 lần ⇒ bắt buộc kiểm nhãn trong tập đóng sau model; có câu lật nhãn ⇒ không quyết bằng một lần gọi, phải hỏi lại hay có luật.
- **Lưu:** đầu ra thô vào `lab/runs/kw06-tn4.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** cho model giả trả đúng nhãn mọi lần: bộ đếm nhãn lạc phải ra 0. Ra > 0 ⇒ bộ đếm sai.
- **Làm:**
  ```bash
  for q in "Hôm qua kho xuất mấy lít dầu?" "Định mức dầu máy đào là bao nhiêu?" "Tổng quan về kho B" "Đội A tuần này đổ bao nhiêu, quy trình duyệt ra sao?"; do
    for k in $(seq 10); do
      jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg q "$q" '{provider:$p, model:$m, messages:[{role:"system", content:"Phân loại câu hỏi vào đúng MỘT nhãn: SO_LIEU (hỏi con số đã phát sinh), TAI_LIEU (hỏi quy định, quy trình, định mức), NGOAI (ngoài việc kho dầu). Chỉ trả về đúng tên nhãn, không thêm chữ nào."},{role:"user", content:$q}]}' |
      curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
      jq -r --arg q "$q" '"\($q)\t\(.choices[0].message.content | gsub("\\s+"; " ") | ltrimstr(" ") | rtrimstr(" "))"'
    done
  done > runs/kw06-tn4.txt
  sort runs/kw06-tn4.txt | uniq -c
  echo "--- nhãn ngoài tập (code phải coi là KHÔNG CHẮC):"
  awk -F'\t' '$2 !~ /^(SO_LIEU|TAI_LIEU|NGOAI)$/' runs/kw06-tn4.txt
  ```
- **Quan sát:** mỗi câu ra mấy nhãn khác nhau; dòng nào bị `awk` lọc ra.

<details><summary>Giải thích</summary>

- Lúc viết, lệnh chỉ được **chạy khô** bằng `curl` giả (người viết không gọi model thật). Chạy khô cho thấy dòng có xuống dòng được gộp lại, khoảng trắng thừa bị cắt, và một câu dạng "Nhãn: SO_LIEU (vì hỏi lượng)" bị `awk` lọc ra là **ngoài tập**.
- Model đời mới **thường** trả đúng tên nhãn khi lời dặn rõ. Nếu anh được 40/40 trong tập, đó là kết quả **hợp lệ**, không phải thí nghiệm hỏng. Bài học vẫn đứng: **code phải kiểm** nhãn ∈ tập, vì "thường" không phải "luôn".
- Câu "Định mức dầu máy đào là bao nhiêu?" và câu hai ý là chỗ **hay lật**: chính là những câu luật ở thí nghiệm 1 cũng phải hỏi lại. Model không làm chỗ mơ hồ hết mơ hồ, nó chỉ **chọn bừa một bên**, và mỗi lần chọn một kiểu.
- So với thí nghiệm 2: LLM sinh chữ hỏng được cả cấp A lẫn cấp B; model quyết định chỉ hỏng cấp B. Cả hai đều cần code giữ.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test của từng dòng.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| luật trước (5.2.2) | S4 gọi bộ phân loại theo luật trước mọi thứ khác | `core/pipeline/ask.go:144`, `:147`; `intelligence/intent/intent.go:410` |
| luật không chắc thì hỏi lại (5.2.2) | S5: "nhiều ý định cùng khớp", "thiếu thuật ngữ bắt buộc", "hỏi lại nghĩa số liệu" đều ra `CLARIFICATION` | `intelligence/router/router.go:150`, `:156`, `:162` |
| tất định trước, model sau (5.2.2, 5.2.8) | câu **mở** hội thoại mà luật không nhận ra thì **dò chỉ mục** (tất định) trước; dò bắt được thì **không gọi model**. Câu **nối tiếp** thì lớp viết lại (model, nếu bật) chạy trước, kể cả khi luật đã nhận ra ý định tri thức | `ask.go:154-170`; `hoi_thoai.go:74-87` |
| model chỉ đề nghị, quyền vẫn ở S5 (5.2.6) | `IntentFallback` chỉ được đổi sang **đúng một** ý định tri thức; quyền, phạm vi, khe do router quyết; lỗi thì giữ kết quả của luật | `ask.go:55-57` |
| quyền không giao cho model (5.2.8) | thiếu capability hay ngoài phạm vi dữ liệu thì `REJECT`, mẫu `forbidden`, kết cục `PERMISSION_DENIED` | `router.go:215`, `:247`; nhánh riêng của câu hỏi nghĩa số liệu `:171-173` |
| không lộ nhãn cho người không có quyền | hỏi lại về ý định chỉ kể ý định người hỏi **có quyền** | `ask.go:182-190` |
| 12 đường, 7 đường đã nối (5.2.1) | danh sách `RouteKind`; switch theo đường; các đường còn lại "cần capability chưa nối" | `core/contracts/contracts.go:204-215`; `ask.go:252`, `:276`, `:280`, `:301`, `:319` |
| hỏi lại khi con số mơ hồ | con số viết tách bằng dấu cách có thể là một lượng hay số hiệu + lượng, nên hỏi lại | `ask.go:233-239` |
| đo trước khi thêm model (5.2.7) | bảng 5 phương án S4, cổng "bớt ≥ 30 % lỗi", kết luận không dùng model | `docs/ROADMAP-RAG.md:641-656` |

**Một điểm đáng nghi** (`SOURCE_VERIFIED`): luật S4 gán `Confidence: 1` cho mọi ý định nó nhận (`intent.go:788`). Tức là trường "độ tin" của luật luôn là 1, **không mang thông tin**. Không sao khi chỉ có luật. Nhưng nếu sau này trộn luật với model và so "độ tin" của hai bên thì sẽ **so táo với cam** (5.2.5: "độ tin" không có định nghĩa chung).

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a) Hỏi số liệu** | S4 luật nhận ý định số liệu, S5 kiểm `metrics.read` và phạm vi, thiếu khe thì hỏi lại. **0 lời gọi model** |
| **(b) Hỏi tri thức** | S4 có thể dò chỉ mục / gọi model khi luật không nhận ra, và gọi model viết lại câu tri thức có lượt trước (`hoi_thoai.go:74-87`); S5 kiểm `documents.read`, rồi mới tới RAG (keyword 10) |
| **L2 HỎI** | S4, S5 là trái tim chọn đường |
| **L8 CHỨNG MINH** | bảng đo S4 có cổng khai trước là mẫu cho mọi lần muốn thêm model (keyword 08) |

### 5.7 Mindset

- 🎙 QIT, khi nói về bộ định tuyến: "cái mức độ tin cậy của nó chỉ là có 90% nhưng mà cái thằng identic router này mức độ của nó là 100%" (`qit/07:33`).
- 🎙 QIT về Jev: "một số thằng như thằng Jeff hay là những cái thằng gì đó nó đang giải quyết á nó đưa nó đưa về một cái hệ nhất định thôi", rồi 🎙 "anh em phải thử" (`qit/07:34`). Tệp `qit/07` (người ghi) kết luận: đúng nếu "hệ" là cả hệ thống, sai nếu là bản thân model (`qit/07:59`).
- 🎙 QIT: "có khi một số cái chẳng cần ai" (`qit/03:8`; người ghi nhắc lại câu này ở ca Jev, `qit/07:92`). Ở router của EAIS: luật 0 đồng kém model 1–2 câu trên 30 theo số đã chạy (bản luật có lỗi); bản đã sửa ước kém 3–4 câu, chưa đo.
- 💡 Tệp hiểu 3 (M2): **lõi tất định, rìa xác suất**. Router là lõi: chọn đường, quyền, ngưỡng đều là code. Model chỉ ở rìa: đề nghị khi luật không nhận ra, hoặc viết lại câu tri thức theo hội thoại; quyết định vẫn là code.
- **EAIS** `CLAUDE.md` §19: "Model Intent Classifier → mở khi deterministic rules fail measurable cases." Bảng ở 5.2.7 là đúng phép thử đó, và kết quả là **chưa mở**.
- 💡 Người viết: câu hỏi đầu tiên khi router sai không phải "model nào phân loại giỏi hơn" mà là "**lỗi có nằm ở router không**". Ở EAIS, câu trả lời là phần lớn không: lỗi nằm ở cấu hình quyền và tìm tài liệu.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q1** (có cần AI không: luật thường đủ) và **Q2** (router là lõi tất định) |
| chuỗi Goal-first | **First Principles** (7 cấp tất định) → **Solution & Trade-offs** (luật hay model, ngưỡng) → **Experiment & Verification** (bộ mù, cổng khai trước) |
| 5 năng lực | **Engineering Mindset** (trade-off luật / model) · **Verification-Driven Engineering** (đo router) |
| Known / Unknown | "Jev tất định" từ *unknown unknowns* (tưởng đã biết) sang *known*: chỉ tất định cấp khuôn |

### 5.8 Tự kiểm

**Câu 1.** Câu "hôm qua máy 03 đổ bao nhiêu dầu" đi qua S4, S5 của EAIS thế nào? Có gọi model lần nào không?

<details><summary>Đáp án</summary>

- S4: luật khớp ý định số liệu (`ask.go:147`, `intent.go:410`). Luật nhận ra nên không dò chỉ mục, không gọi model.
- S5: với pack construction, "máy 03" khớp **hai** máy (DZ-03, EX-03), nên S5 **hỏi lại** "Bạn cho biết thêm máy hoặc dự án. Có thể là: Máy ủi DZ-03 (DZ-03), Máy xúc EX-03 (EX-03)." (đo 09/11 bằng test dò trên bản `git archive f24c0e9` ở thư mục nháp, hàm thử `congTrinhHoi` của gói pipeline). Đó chính là bài học của keyword này: luật biết mình không chắc thì hỏi lại.
- Hỏi "EX-03" thì đủ khe: ra đường số liệu (`router.go:139`), S6 truy vấn, S8 dựng câu bằng **mẫu**. Cả hai đường đều 0 lời gọi model (README mục 1.2, luồng a).
</details>

**Câu 2.** Đồng nghiệp nói: "Mình dùng structured output với `enum` 3 nhãn rồi, router của mình tất định." Phản biện bằng 7 cấp.

<details><summary>Đáp án</summary>

`enum` chỉ bảo đảm **cấp A (khuôn)**: đầu ra là một trong 3 nhãn. Nó **không** bảo đảm:
- **cấp B**: cùng câu vẫn có thể ra nhãn khác giữa các lần (lấy mẫu, số thực theo lô);
- **cấp D**: nhãn đúng với ý người hỏi;
- **cấp F**: người hỏi có quyền đi đường đó.

Muốn "tin được" thì phải có code: ngưỡng ba vùng, đường lùi, S5 kiểm quyền, và **đo** cấp D trên bộ mù.
</details>

**Câu 3.** Vì sao một model quyết định kiểu Jev "luôn ra nhãn hợp lệ" mà vẫn không tất định? Phần tất định thật nằm ở đâu?

<details><summary>Đáp án</summary>

- Hợp lệ vì nó trả **xác suất cho từng nhãn trong tập đóng**, không sinh chữ (cấp A).
- Không tất định vì xác suất **dao động** giữa các lần gọi; câu sát ngưỡng thì lật (TN2: 48 / 52; tài liệu Jev: 0,43–0,53 quanh 0,5).
- Tất định thật nằm ở **code**: ngưỡng ba vùng biến dao động thành "hỏi lại" ổn định; lỗi thì về luật; quyền vẫn ở S5.
</details>

**Câu 4.** Ở EAIS, model phân loại được 24/30, luật dò chỉ mục 23/30. Vì sao kết luận là không dùng model? Kể hai lý do nằm ngoài con số 24/30.

<details><summary>Đáp án</summary>

- **Cổng khai trước** là bớt ≥ 30 % lỗi; số đã chạy chỉ bớt 1/7 lỗi (14 %), trích đúng không tăng (`ROADMAP-RAG.md:656`). Mốc so là B1 có lỗi; với B1 đã sửa (ước 21/30, chưa đo) thì ước bớt 33 %: kết cục của cổng là `UNKNOWN`.
- Tiền: B2 phải hỏi model 33 câu; chênh 1 câu trên 30, chạy một lần, nằm trong dao động.
- Ngoài con số:
  1. phần lớn câu trượt do **cấu hình quyền** thiếu, sửa cấu hình lợi hơn và 0 đồng;
  2. tầng sai kế tiếp là **tìm tài liệu**: câu model "cứu" vẫn kết thúc "không đủ bằng chứng" (`qit/07:89-90`).
</details>

**Câu 5.** Anh chọn ngưỡng 0,35 trên 40 câu, đạt 91,3 %. Báo sếp "đạt 91 %" được không? Phải làm gì?

<details><summary>Đáp án</summary>

Không. 91,3 % là số trên bộ **đã nhìn** để chọn ngưỡng, tức là tự chấm bài. Phải:
- kiểm trên **bộ giữ riêng** chưa nhìn (TN3: 84,6 %, trượt);
- báo số của bộ giữ riêng, kèm cỡ bộ;
- bộ giữ riêng chỉ dùng một lần; bộ nhỏ thì chọn ngưỡng bảo thủ hơn.
</details>

**Câu 6.** Luật của anh: đúng 5, sai tự tin 1, hỏi lại 6 (TN1). Một model: đúng 9, sai tự tin 3, hỏi lại 0. Chọn bên nào cho bot báo dầu? Cần đo thêm gì?

<details><summary>Đáp án</summary>

- Với việc dính tiền, cột **sai tự tin** quan trọng nhất: model sai tự tin 3 câu (25 %), luật 1. Hỏi lại thì phiền nhưng **thấy được**; sai tự tin thì **không thấy**.
- Thường chọn luật + sửa từ khoá, hoặc **luật trước, model chỉ cho câu luật không nhận**, có ba vùng.
- Đo thêm: chạy cả hai trên **cùng** bộ mù, nhiều lần (pass^k, keyword 08), tách theo đường; tính tiền mỗi câu đúng (keyword 11). 12 câu là quá ít để quyết.
</details>

**Câu 7.** Model trả về "Nhãn: SO_LIEU (vì hỏi lượng)". Code nên làm gì? Vì sao không sửa chữ cho khớp rồi dùng?

<details><summary>Đáp án</summary>

Coi là **không chắc** (nhãn ngoài tập) → hỏi lại hoặc giữ kết quả luật, và đếm vào số "nhãn lạc". Không sửa chữ cho khớp:
- "sửa cho gần đúng" là code tự **đoán** thay model, mất ranh giới cấp A;
- lần sau model trả "có lẽ SO_LIEU hoặc TAI_LIEU" thì không còn quy tắc sửa nào đúng;
- đếm nhãn lạc mới biết lời dặn hay model có vấn đề.
</details>

### 5.9 Đọc thêm

- **Trong lò:**
  - `qit/07`: `learning-with/quan-it/docs/07-jev-deterministic-ai.md` @`873e975` (đã đọc trọn khi viết);
  - tệp hiểu 3: `nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md` §3 (K1, K2), §5.2, §5.9, §12.4 (đã đọc trọn);
  - `nguon/bao-cao-agent/C4-jev-research-decision-model.md`: báo cáo agent đọc 9 repo Jev (lời khai, chỉ đọc §0);
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` Tầng 4.
- **Trong EAIS:** `docs/ROADMAP-RAG.md` §10.2 (bảng S4), ADR-0010 (ý định S4 theo bất biến; chưa mở khi viết).
- **Ngoài:** tài liệu Jev của TypeSafe (chưa mở khi viết; số 0,43–0,53 lấy qua `qit/07:50`, nhãn `[VENDOR]`).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| luật S4 / S5 của EAIS chạy đúng như mô tả ở 5.6 | `SOURCE_VERIFIED`, chưa chạy test | chạy test của `intelligence/intent`, `intelligence/router` trên EAIS |
| bảng 5 phương án S4 | `DOC_CLAIM` (tài liệu EAIS ghi số đã chạy 24/10), mỗi phương án chạy **một** lần | đo lại trên một bộ mù **mới**, nhiều lần mỗi phương án |
| Jev dao động 0,43–0,53 | `DOC_CLAIM` qua `qit/07:50` (`[VENDOR]`) | gọi thật nhiều lần một câu sát ngưỡng (cần khoá và đồng ý gửi dữ liệu ra ngoài) |
| LLM sinh chữ trả nhãn lạc trên model anh dùng | `UNKNOWN` (thí nghiệm 4 là SMOKE, mới chạy khô) | chạy thí nghiệm 4; muốn tỉ lệ thì ≥ 20 lần mỗi câu |
| luật nhỏ ở thí nghiệm 1 | `TEST_VERIFIED` (`go test`, đột biến đỏ) | — |
| mẫu "ba vùng" và bẫy ngưỡng 0 của báo cáo C4 | `DOC_CLAIM` (lời khai agent) | tự đọc các tệp:dòng mà C4 dẫn |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- lab TN1 in riêng hai lối không chắc (hoà, không nhận ra); `TestHaiLoiKhongChac` (`dotbien:kw06-hai-loi`).
- bảng 5.2.7 ghi rõ mẫu số: S4 đúng trên 30 câu `tra_loi`, số câu hỏi model trên cả 64 câu.
- mọi khối Làm chạy từ `lab/` (README 6.1); đã bỏ `cd lab` ở mọi tệp.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- sơ đồ S4 vẽ đúng ba lối của dự phòng EAIS (dùng / không dùng / lỗi); ba vùng có "hỏi lại" ghi là thiết kế của 5.2.5.
- đầu ra S5 chép nguyên văn (đo lại 09/11); ví dụ nhãn ngoài tập gắn 💡 minh hoạ.
- quyền ở S5 dẫn `router.go:215` (capability), `:247` (phạm vi); `:171-173` ghi là nhánh riêng.
- `kw06/luat`: test chữ hoa (`dotbien:kw06-hoa-thuong`); thư mục `kw06/jevgia` đổi tên thành `kw06/modelgia`, bỏ tên "Jev" khỏi chú thích mã lab.

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- vế đỏ TN1 ghi đúng dòng mã; dải roadmap bỏ mục 4.4 (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:289-314`, `:321-333`).
- còn lại (nhỏ, giữ): dòng in hai lối không chắc chưa có test riêng (chỉ `khop` có).

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: ĐẠT):
- nhỏ: dải roadmap 4.5 tới `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:336`, thêm tín hiệu dương duy nhất của Jev (8/8, loại oan 6); `kw06/luat`: tên lối in ra có hàm và test riêng (`dotbien:kw06-ten-loi`).

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: ĐẠT):
- nhỏ: sơ đồ S4 ghi rõ "hỏi lại" do S5 quyết (`router.go:150`, `:156`, `:162`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: chữ hoa giữa câu ("BAO NHIÊU") chưa có ca → thêm vào `TestPhanLoai` (`dotbien:kw06-hoa-giua-cau`).
- nhỏ, giữ: `kw06/modelgia` (ba vùng ngưỡng) không có test; là chương trình minh hoạ, đầu ra khớp tệp.

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: ĐẠT):
- nhỏ: AC5 của tệp và phiếu thống nhất "ba vùng (làm / hỏi lại hay chuyển người / từ chối)".

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: ĐẠT):
- nhỏ: khối đầu ra TN2 thêm dòng trống cuối (nay khớp từng byte).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 06 của `README.md` | — |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): AC1 và 4 chỗ khác nói "model chỉ chạy khi luật không nhận ra" — sai với luồng (b): lớp viết lại còn chạy khi luật đã nhận ra ý định tri thức mà hội thoại có lượt trước (`hoi_thoai.go:74-87`); dải ca hỏng `ROADMAP-RAG:641-656` → `:659-664`, nguyên nhân gốc là `:661` | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: cổng Jev "14 %" so với B1 có lỗi, nên kết cục là `UNKNOWN` (B1 sửa ước bớt 33 %); "kém 1–2 câu" ghi rõ là theo số đã chạy; TN4 có cỡ mẫu, thay đổi, trần 40. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: nhãn 📝 cho kết luận của người ghi; dòng "Theo phiếu" trỏ mục 4.1–4.5 roadmap cũ, câu hỏi gốc về Jev. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5: **ĐẠT** (3/17 cả lò, ngưỡng trượt ⇒ khuôn B) | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: **ĐẠT** (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: **ĐẠT** (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | soát độc lập vòng 10: ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
