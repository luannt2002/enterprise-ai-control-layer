# STEP 1 (DATA DIGESTION) — CẨM NANG GIẢI PHẪU TỪ SỐ 0 ĐẾN TOÀN BỘ LUỒNG CODE & DAY+ FLOW

> **Mục tiêu của tài liệu này:** Viết cho người muốn **đục vào tận ruột** repo `/home/luannt/application/opensource/enterprise-ai-control-layer` từ **Step 1: Data Digestion (Tiêu hóa dữ liệu)** như thể chưa biết gì về repo này.
> Đi từ câu hỏi: *"Tại sao hàm `Normalize` chỉ là một trạm tổng hợp?"* $\rightarrow$ *"Bên dưới `Normalize` có những bánh răng nào (bao gồm cả bộ giải thời gian Day+ Flow)?"* $\rightarrow$ *"Sau khi `Normalize` xong thì dữ liệu chảy tiếp đi đâu trong toàn bộ Step 1 (`S2` $\rightarrow$ `S3` $\rightarrow$ `Ingestion & TR1-TR3` $\rightarrow$ `Source of Truth`)?"*

---

## PHẦN 0: TẠI SAO PHẢI CÓ STEP 1 (DATA DIGESTION)? — NỖI ĐAU NẾU ĐƯA THẲNG CHỮ CHO LLM

Hãy nhìn vào 2 câu chữ đời thực của người Việt trong doanh nghiệp:
1. **Câu công trường (trong `enterprise-ai-control-layer`):**
   `"khoảng 4k dầu cho máy 03 hôm qua, giá 1tr6"`
2. **Câu chốt đơn Zalo (trong `uat_workgpt_ai`, tin nhắn `id=92966`):**
   `"đơn 10 đôi đũa nấu 40cm của anh Trí... Tổng tiền là 520.000đ gồm 500.000đ tiền sản phẩm và 20.000đ phí ship"`

Nếu bạn ném thẳng câu chữ thô này vào Vector DB hay cho LLM đọc:
- LLM thấy `"4k"` có thể đoán là `4.000 VND`, `4 km`, hoặc `4.000 lít`.
- LLM thấy `"DA: 4.000"` sẽ **đoán mò** `"DA"` là `"Dầu"` hoặc `"Dự án"`.
- LLM thấy `"hôm qua"`, `"16/9"`, `"tháng 11"`, hay `"ngày 31/02"` sẽ tự bịa ngày trên lịch (thậm chí không biết `31/02` là ngày không tồn tại và lặng lẽ bỏ qua!).
- LLM thấy `"máy 03"` sẽ tưởng số `03` là một con số lượng (`3 lít`)!
- Đội hiện trường hay nhân viên sale bấm gửi đúp tin nhắn 2 lần trong 5 phút, hoặc gửi bản đính chính sửa lại số $\rightarrow$ LLM cộng trùng gấp đôi doanh thu / lượng dầu!

Vì vậy, **Step 1 (Data Digestion)** trong `/home/luannt/application/opensource/enterprise-ai-control-layer` được thiết kế bằng **100% code Go tất định (0 gọi LLM)**, chia làm **4 Trạm Con nối tiếp nhau**:

```mermaid
flowchart TD
    RAW["Văn bản thô / File Excel / PDF / Tin nhắn Chat<br/>VD: 'khoảng 4k dầu cho máy 03 hôm qua, giá 1tr6'"] --> S2

    subgraph TRAM_1A ["TRẠM 1A — S2: Engine.Normalize (Tổng hợp Chuẩn hóa Văn bản)"]
        S2["data/normalization/engine.go : Normalize()"]
        S2_1["Bước 1: Raw(text) & tokenize(raw)<br/>Gấp ký tự nhìn giống + Unicode NFC + Cắt Token"]
        S2_2["Bước 2: matchCode()<br/>Bắt mã định danh theo Regex của Pack (PX-0912, EX-03)"]
        S2_3["Bước 3: DAY+ FLOW (datetime.go)<br/>matchNumericDate + matchClock + matchDayMonth + matchRelativeDate<br/>& Bắt ngày hỏng InvalidDates ('31/02')"]
        S2_4["Bước 4: matchApprox() + matchQuantity()<br/>Đọc số Việt/Anh (decimal.go), số bằng chữ (numwords_vi.go),<br/>hậu tố nhân ('4k', '1tr6') & đơn vị ('lít', 'm3', 'đ')"]
        S2_5["Bước 5: Viết tắt & Thuật ngữ<br/>matchTerm() + resolveAbbreviations() + unitsFromTerms()<br/>('4k' cạnh 'dầu' -> tự suy đơn vị 'L', Confidence=0.8)"]
        S2 --> S2_1 --> S2_2 --> S2_3 --> S2_4 --> S2_5
    end

    TRAM_1A --> S3

    subgraph TRAM_1B ["TRẠM 1B — S3: Entity Resolution (Nhận diện Thực thể & Khử số trong tên)"]
        S3["data/entityresolution/resolver.go : Resolve()"]
        S3_1["Đưa mọi tên về khóa Key(): 'Máy 03', 'MX-03' -> 'may 3' -> Thực thể chuẩn EX-03"]
        S3_2["Đánh dấu tọa độ byte [Start..End] của 'máy 03'<br/>để số '03' KHÔNG bị tính nhầm thành số lượng!"]
        S3_3["Nếu 1 tên khớp >= 2 thực thể -> trả AmbiguousMention (Cấm chọn bừa)"]
        S3 --> S3_1 --> S3_2 --> S3_3
    end

    TRAM_1B --> ING

    subgraph TRAM_1C ["TRẠM 1C — Ingestion & Khử trùng 3 Tầng TR1–TR3"]
        ING["data/ingestion/ingest.go & execution/reports/tr12.go, tr3.go"]
        ING_1["Cổng Toán Bảng PDF/Excel (table.go): Tổng dòng con != dòng Tổng -> HOLD"]
        ING_2["TR1 (Khóa nguồn) & TR2 (Vân tay nội dung): Chặn nạp trùng file / webhook lặp"]
        ING_3["TR3 (Cửa sổ 60 phút & Điểm bất động settle):<br/>2 tin cùng Thực thể + Ngày + Lượng trong <= 60 phút -> HOLD possible_duplicate"]
        ING_4["Bản ghi lỗi (thiếu số, sai miền, thực thể lạ) -> Đưa vào sổ QUARANTINE (Không nuốt lỗi)"]
        ING --> ING_1 --> ING_2 --> ING_3 --> ING_4
    end

    TRAM_1C --> SOT

    subgraph TRAM_1D ["TRẠM 1D — Source of Truth (Hòa giải đa nguồn theo Thẩm quyền)"]
        SOT["data/sourceoftruth/query.go : Catalog.Query()"]
        SOT_1["Gom Facts theo (Thực thể, Ngày) và theo từng Loại nguồn (Phiếu kho vs ERP vs Chat)"]
        SOT_2["So độ lệch với Dung sai (Tolerance):<br/>Lệch > Tolerance -> Chọn nguồn có Authority cao nhất (Phiếu kho=1 > ERP=2)<br/>và đóng dấu Conflict để báo rõ cho người dùng"]
        SOT --> SOT_1 --> SOT_2
    end
```

---

## PHẦN 1: GIẢI PHẪU TRẠM 1A (`Engine.Normalize`) — VÌ SAO NÓ LÀ MỘT HÀM TỔNG HỢP?

Mở file [data/normalization/engine.go:62-172](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L62-L172), bạn sẽ thấy hàm `Normalize`:

```go
func (e *Engine) Normalize(text string, opt Options) contracts.NormalizedInput
```

Hàm này ngắn (chỉ khoảng 110 dòng), nhưng nó là **nhạc trưởng** điều phối **6 file con** trong cùng thư mục `data/normalization/`:

| STT | File trong `data/normalization/` | Nhiệm vụ cốt lõi | Hàm chính được `Normalize` gọi |
|---|---|---|---|
| 1 | [lexicon.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/lexicon.go) | Nạp từ điển của Tenant ([lexicon.yaml](file:///home/luannt/application/opensource/enterprise-ai-control-layer/tenants/construction/pack/lexicon.yaml)): Đơn vị (`L`, `m3`, `VND`), Hậu tố nhân (`k`, `tr`), Từ xấp xỉ (`khoảng`, `~`), Thuật ngữ (`dầu`, `giá`), Viết tắt (`DA`, `KL`, `NC`), Mẫu mã (`PX-0912`). | `Compile(lex Lexicon) (*Engine, error)` |
| 2 | [text.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/text.go) | Xử lý tiếng Việt cấp ký tự: Đưa về Unicode `NFC`, bỏ dấu `Fold`, so khớp dấu thanh `ToneKey` (`"hoá"` == `"hóa"`), và cắt chuỗi thành mảng `token` (`tokWord`, `tokNum`, `tokSym`, `tokSpace`). | `NFC()`, `Fold()`, `tokenize()` |
| 3 | [datetime.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go) | **Toàn bộ luồng Thời gian & Ngày tháng (Day+ Flow)**: Đọc ngày số (`16/9`, `19.10.26`), giờ (`14h30`, `2h chiều`), ngày chữ (`ngày 20 tháng 10`), ngày tương đối (`hôm qua`, `tháng này`), và bắt ngày hỏng (`31/02`). | `matchNumericDate()`, `matchClock()`, `matchDayMonth()`, `matchRelativeDate()` |
| 4 | [decimal.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/decimal.go) | Đọc số thập phân kiểu Việt/Anh (`4.000` vs `4,000` vs `0.35` vs `1.602,5`) bằng phân số chính xác tuyệt đối `*big.Rat` (không bao giờ dùng `float64` vì `float64` làm sai số tiền!). | `parseLocaleNumber()` |
| 5 | [numwords_vi.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/numwords_vi.go) | Đọc số viết bằng chữ tiếng Việt (cả có dấu lẫn không dấu): `"bốn ngàn"`, `"ba trăm năm chục"`, `"hai triệu rưỡi"`, `"một trăm linh năm"`. | `readNumberPhrase()` |
| 6 | [qualifier.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/qualifier.go) & [hoi_vi.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/hoi_vi.go) | Nhận biết một con số đứng cạnh chữ chỉ kỳ (`"tuần 43"`, `"quý 3"`, `"7 ngày qua"`) hoặc danh từ nhãn (`"phiếu 912"`, `"ca 2"`) để luồng hỏi không nhầm với số lượng cần đối chiếu. | `PeriodQualifier()`, `AsksOf()` |

Hãy đi từng bước một bên trong vòng lặp của `Normalize(text, opt)`!

---

### BƯỚC 1.1: Làm sạch Ký tự Nhìn Giống (`Raw`) & Cắt Token (`tokenize`)
- **Code:** Dòng [67–68 của engine.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L67-L68):
  ```go
  raw := Raw(text)
  toks := tokenize(raw)
  ```
- **Nó làm gì?**
  1. `foldLookalikes` ([dòng 603](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L603)):
     - Biến chữ/số full-width (`０-９`) về ASCII.
     - Biến ký hiệu lít `ℓ` (U+2113) về chữ `l`.
     - **Chống trò chèn ký tự tàng hình giữa số (`joinDigits` — [dòng 620](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L620)):** Nếu có ký tự vô hình Zero-Width Space (`3<ZWSP>850`), mắt người nhìn thấy `3850` nhưng máy tách thành 2 số `3` và `850`. `joinDigits` xóa ngay `<ZWSP>` nằm giữa hai chữ số để nối lại thành `3850`!
  2. `NFC` ([text.go:16](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/text.go#L16)): Bàn phím Mac/iOS hay gửi tiếng Việt dạng tổ hợp rời `NFD` (`d` + `â` + dấu huyền rời). `NFC` gộp về đúng 1 chuẩn byte để mọi vị trí `Start..End` của `Span` khớp tuyệt đối.
  3. `tokenize(raw)` ([text.go:114](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/text.go#L114)): Cắt chuỗi thành từng mảnh:
     - `tokWord`: Chữ cái (`"khoảng"`, `"dầu"`, `"hôm"`, `"qua"`)
     - `tokNum`: Chữ số kèm dấu `.` hoặc `,` nằm bên trong (`"4"`, `"4.000"`, `"0,35"`, `"19.10.26"`)
     - `tokSym`: Ký hiệu (`"/"`, `"-"`, `"~"`, `"%"`, `":"`)
     - `tokSpace`: Khoảng trắng.

---

### BƯỚC 1.2: Bắt Mã Định Danh (`matchCode` — dòng [80–83](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L80-L83))
Trước khi xét ngày tháng hay số lượng, nó kiểm tra xem tại token `i` có phải là **Mã định danh** (`ValueCode`) đã khai trong `lexicon.yaml` không:
- Ví dụ trong [lexicon.yaml:57-59](file:///home/luannt/application/opensource/enterprise-ai-control-layer/tenants/construction/pack/lexicon.yaml#L57-L59):
  - `PX0912` hoặc `px-0912` $\rightarrow$ khớp regex `(?i)PX-?(?P<n>\d{3,6})` $\rightarrow$ chuẩn hóa theo `Format: "PX-{n}"` thành `ValueCode = "PX-0912"`.
  - `205 55 r16` $\rightarrow$ chuẩn hóa thành mã lốp `205/55R16`.
- **Tại sao `matchCode` phải chạy ĐẦU TIÊN?**
  Vì nếu không bắt mã `PX-12/10` hay `205/55R16` trước, bước đọc ngày tháng và đọc số phía sau sẽ cắt nhầm `12/10` thành "ngày 12 tháng 10" hoặc cắt `0912` thành con số `912`!

---

### BƯỚC 1.3: GIẢI PHẪU SÂU "DAY+ FLOW" (LUỒNG XỬ LÝ NGÀY, GIỜ, KỲ THỜI GIAN & NGÀY HỎNG)

Đây chính là phần bạn muốn hiểu thật sâu: **"Day+ Flow" nằm ở đâu và giải quyết những bẫy nào của tiếng Việt?**
Toàn bộ Day+ Flow được gọi tại dòng [84–118 của engine.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L84-L118) và cài đặt chi tiết trong [data/normalization/datetime.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go) (`571 dòng`).

Mọi hàm trong Day+ Flow đều nhận vào tham số `opt.Now` (đồng hồ tham chiếu của Tenant, ví dụ `now = 2026-10-19 10:00 +07:00`). Nó xử lý **5 bài toán thời gian hóc búa** theo thứ tự sau:

```mermaid
flowchart TD
    TOK["Token hiện tại t = toks[i]"] --> CHECK_TYPE{"t.kind là Số (tokNum)<br/>hay Chữ (tokWord)?"}

    CHECK_TYPE -- "tokNum (và không đứng sau chữ 'tỉ lệ')" --> D1["1. matchNumericDate (datetime.go:135)<br/>Đọc: '16/9', '16/09/2026', '19.10.26', '2025-11-28'<br/>Hoặc khi có chữ 'ngày' đứng trước: 'ngày 16.9', 'ngày 16-9'"]
    D1 --> D1_QF{"Có đơn vị lượng đứng ngay sau?<br/>quantityFollows: 'mỗi ngày 10-12 giờ', 'ngày 2.5 tấn'"}
    D1_QF -- "Có đơn vị theo sau" --> SKIP_DATE["Hủy kết quả ngày -> Nhường cho matchQuantity đọc thành lượng!"]
    D1_QF -- "Không" --> D1_VALID{"Ngày có thật trên lịch?<br/>(Kiểm tra năm nhuận, tháng 30/31 ngày)"}
    D1_VALID -- "Hợp lệ" --> OUT_DATE["Sinh Span Kind='date'<br/>Text='YYYY-MM-DD'"]
    D1_VALID -- "Không có trên lịch ('31/02', '32/10', '29/02/2026')" --> BAD_DATE["KHÔNG sinh Span ngày!<br/>Ghi nguyên văn vào InvalidDates[]<br/>và đặt rào invalidEnd để không đọc mồ côi chữ sau"]

    D1 -- "Không phải ngày số" --> D2["2. matchClock (datetime.go:464)<br/>Phân biệt MỐC GIỜ ('mưa từ 14h', '2h chiều', '14:30')<br/>với THỜI LƯỢNG ('máy chạy 7h', 'máy chạy 7h30')"]

    CHECK_TYPE -- "tokWord (và t.start >= invalidEnd)" --> D3["3. matchDayMonth (datetime.go:329)<br/>Đọc: 'ngày 20 tháng 10', 'ngày 20 tháng 10 năm 2026'<br/>& Mượn tháng cho khoảng: 'từ ngày 10 đến ngày 15 tháng 10'"]
    D3 -- "Nếu 'ngày 31 tháng 2'" --> BAD_DATE
    D3 -- "Không khớp ngày-tháng chữ" --> D4["4. matchRelativeDate (datetime.go:81)<br/>Đọc từ tương đối: 'hôm nay', 'hôm qua', 'hqua', 'tuần này', 'tháng trước'<br/>& Đọc tháng: 'tháng 9', 'tháng 11' (lùi năm nếu tháng > tháng hiện tại)"]
```

Hãy nhìn kỹ **6 cái bẫy chết người** mà Day+ Flow trong `datetime.go` đã chặn đứng:

1. **Bẫy 1 — Phân biệt `"4.000"` (số bốn nghìn) với `"19.10.26"` / `"ngày 16.9"` (ngày tháng):**
   - Trong [splitDotted (datetime.go:304)](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L304): Nhóm sau dấu chấm có `3` chữ số (`"4.000"`, `"1.500"`) là dấu phân cách hàng nghìn của một con số, không bao giờ cắt thành ngày!
   - Hai số nối bằng dấu chấm hoặc gạch ngang (`"19.10"`, `"10-12"`) mặc định là số thập phân hoặc khoảng số; nó **chỉ** được phép thử đọc làm ngày khi có chữ `"ngày"` đứng ngay trước (`afterDayWord`: `"ngày 19.10"`, `"ngày 16-9"`).
2. **Bẫy 2 — `"mỗi ngày 10-12 giờ"` hoặc `"ngày 2.5 tấn"` (Có chữ `"ngày"` đứng trước nhưng thực chất là Số Lượng!):**
   - Nếu người dùng viết `"mỗi ngày 3-4 chuyến"`, hàm `afterDayWord` ([datetime.go:232](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L232)) thấy đứng trước chữ `"ngày"` có từ chỉ tần suất (`"mỗi"`, `"hàng"`, `"mọi"`, `"từng"`, `"một"`, `"cứ"`) $\rightarrow$ trả `false` ngay để không đọc `3-4` thành ngày 03 tháng 04!
   - Thậm chí nếu người dùng viết tắt `"ngày 2.5 tấn"` (không có chữ `"mỗi"`), `matchNumericDate` đánh dấu `Rule = "date:numeric:ctx"`, sau đó hàm `e.quantityFollows(raw, sp)` ([engine.go:86-91, 177](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L86-L91)) nhìn ngay phía sau `2.5` thấy chữ `"tấn"` (là một đơn vị đo trong `lexicon.yaml`) $\rightarrow$ lập tức **hủy kết quả ngày** để nhường cho `matchQuantity` phía dưới đọc thành `2.5 tấn`!
3. **Bẫy 3 — Luật "Không ở tương lai" khi người dùng không ghi năm (`"16/9"`, `"tháng 11"`):**
   - Giả sử hôm nay là `19/10/2026`:
     - Người dùng hỏi `"16/9"` $\rightarrow$ ngày `16/09/2026` đã qua $\rightarrow$ chọn `2026-09-16`.
     - Người dùng hỏi `"tháng 11"` ([datetime.go:102-107](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L102-L107)) $\rightarrow$ tháng 11 năm 2026 chưa tới (báo cáo vận hành hỏi về quá khứ) $\rightarrow$ tự động lùi 1 năm thành `2025-11-01/2025-11-30`!
4. **Bẫy 4 — Mượn tháng cho đầu mút trước (`"từ ngày 10 đến ngày 15 tháng 10"`):**
   - Trong tiếng Việt, người ta không nói `"từ ngày 10 tháng 10 đến ngày 15 tháng 10"` mà bỏ chữ `"tháng 10"` ở vế đầu.
   - Hàm `matchDayMonth` ([datetime.go:363-388](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L363-L388)) khi đứng ở `"ngày 10"`, nhìn qua chữ `"đến"` / `"tới"` thấy `"ngày 15 tháng 10"` phía sau $\rightarrow$ tự động cho `"ngày 10"` mượn luôn `tháng 10` của vế sau (`Rule = "date:day_borrowed"`), biến cả 2 thành 2 Span ngày chuẩn `2026-10-10` và `2026-10-15`!
5. **Bẫy 5 — Ngày hỏng không có trên lịch (`"31/02"`, `"29/02/2026"`, `"ngày 31 tháng 2"`):**
   - Nếu một hệ thống bình thường thấy `"31/02"` không parse được ngày rồi bỏ qua im lặng, câu hỏi `"Dầu cấp ngày 31/02 là bao nhiêu?"` sẽ bị mất mốc ngày và rơi về ngày mặc định là **hôm nay**, rồi trả lời số dầu của hôm nay — một lỗi cực kỳ nguy hiểm!
   - Ở đây ([datetime.go:185-195](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L185-L195) & [engine.go:96-98, 105-113](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L96-L113)):
     - Khi thấy cụm có dạng ngày (`dateLike`) nhưng không tồn tại trên lịch (`t.Day() != d`), nó **không sinh Span ngày**, nhưng ghi nguyên văn `"31/02"` hoặc `"31 tháng 2"` vào mảng `InvalidDates: ["31/02"]`.
     - Đồng thời với `"ngày 31 tháng 2"`, nó cập nhật biến chặn `invalidEnd = bad.End` ([engine.go:105, 112](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L105)) để khi vòng lặp chạy tới chữ `"tháng 2"` nằm bên trong cụm hỏng đó, nó **không đọc lại `"tháng 2"` thành một kỳ tháng 2 mồ côi**!
     - Nhờ có `InvalidDates`, lên đến `S4/S5 (Router)`, hệ thống thấy người dùng gõ ngày không tồn tại trên lịch nên chặn lại hỏi người dùng ngay lập tức!
6. **Bẫy 6 — Phân biệt MỐC GIỜ (`"mưa từ 14h"`, `"2h chiều"`) với THỜI LƯỢNG (`"máy chạy 7h"`, `"máy chạy 7h30"`):**
   - Cùng viết chữ `"h"`, làm sao máy biết lúc nào là `ValueTime` (`14:00`), lúc nào là `ValueQuantity` (`7 giờ` chạy máy)?
   - Hàm `matchClock` ([datetime.go:464-533](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/datetime.go#L464-L533)) kiểm tra ngữ cảnh xung quanh:
     - Có dấu hai chấm `"14:30"` $\rightarrow$ chắc chắn là Mốc giờ (`time:colon`).
     - Phía sau có buổi trong ngày (`"sáng"`, `"trưa"`, `"chiều"`, `"tối"`, `"đêm"`, ví dụ `"2h chiều"`) $\rightarrow$ cộng `+12h` thành Mốc giờ `14:00` (`time:daypart`).
     - Phía trước có động từ chỉ thời lượng (`durationVerbs`: `"chạy"`, `"làm"`, `"hoạt động"`, `"mất"`, `"trong"`, `"tổng"`, ví dụ `"máy chạy 7h"` hoặc `"máy chạy 7h30"`) $\rightarrow$ `matchClock` trả `false` để nhường cho `matchQuantity` phía dưới đọc `"7h"` thành `7 h` và `"7h30"` thành `7.5 h` (`7 + 30/60 giờ`)!
     - Phía trước có giới từ chỉ thời điểm (`timePrepositions`: `"từ"`, `"lúc"`, `"đến"`, `"tới"`, ví dụ `"mưa từ 14h"`) $\rightarrow$ Mốc giờ `14:00` (`time:preposition`).

---

### BƯỚC 1.4: Đọc Từ Ước Lượng (`matchApprox`) & Số Lượng / Tiền Tệ (`matchQuantity`)
Sau khi qua Day+ Flow, vòng lặp trong `Normalize` đi tới dòng [119–135 của engine.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L119-L135):

1. **Dấu ước lượng (`matchApprox` — dòng [119–123](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L119-L123)):**
   - Khi gặp các từ trong `approx_markers` (`"khoảng"`, `"tầm"`, `"cỡ"`, `"gần"`, `"chừng"`, `"~"`, `"≈"`), nó không tạo Span riêng mà đặt bộ đếm cửa sổ:
     `approxUntil = i + 3` (cho phép tối đa 1 từ xen giữa dấu ước lượng và con số).
   - Ngay khi `matchQuantity` bắt được con số ở bước kế tiếp và `i <= approxUntil`, con số đó bị đóng dấu `sp.Value.Approx = true`!
2. **Đọc con số + hậu tố nhân + đơn vị (`matchQuantity` — dòng [243–326](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L243-L326)):**
   - **Nhánh A — Số viết bằng chữ số (`tokNum`):**
     - Kiểm tra nhóm nghìn viết cách nhau 1 dấu cách (`spaceGroups`: `"3 850 lít"` $\rightarrow$ gộp thành `"3850"`). Đặc biệt: nếu `"bể 2 500 lít"` không đứng đầu câu, nó gắn cờ `ruleSpaceThousandsUncertain` (`Confidence = 0.5`) vì không biết là *"bể số 2 với 500 lít"* hay *"bể chứa 2.500 lít"* để bắt hỏi lại chứ không đoán mò!
     - Gọi `parseLocaleNumber` ([decimal.go:30](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/decimal.go#L30)) để giải quyết dấu chấm/phẩy Việt–Anh (`"4.000"` $\rightarrow$ `4000`, `"0,35"` $\rightarrow$ `0.35`, `"1.602,5"` $\rightarrow$ `1602.5`).
   - **Nhánh B — Số viết bằng chữ tiếng Việt (`tokWord`):**
     - Gọi `readNumberPhrase` ([numwords_vi.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/numwords_vi.go)) đọc cả chuỗi `"ba trăm năm chục"` $\rightarrow$ `350`, `"hai triệu rưỡi"` $\rightarrow$ `2500000`, `"một trăm linh năm"` $\rightarrow$ `105`.
     - Chặn bẫy chữ `"năm"`: Trong `"năm 2026"`, chữ `"năm"` đứng một mình không có đơn vị đo phía sau là `year` (năm), không phải số `5`! Chỉ khi viết `"năm người"` (có đơn vị `"người"` ngay sau) thì `"năm"` mới được đọc là số `5`.
   - **Nhân hậu tố (`matchMultiplier` — dòng [281, 409](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L409)):**
     - Gặp `"4k"` $\rightarrow$ `4 * 1000 = 4000`.
     - Gặp phần lẻ viết dính sau hậu tố như `"1tr6"`, `"1tr499"`, `"4k5"` ([dòng 426–438](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L426-L438)) $\rightarrow$ tách phần lẻ `"6"` thành phân số $\frac{6}{10}$, cộng vào $(1 + \frac{6}{10}) \times 1000000 = 1600000$ bằng số hữu tỉ `*big.Rat` chính xác tuyệt đối!
   - **Gắn đơn vị đứng sát sau số (`matchUnit` — dòng [301, 452](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L452)):**
     - Gặp `"4000L"`, `"4 khối"`, `"1.602.000đ"` $\rightarrow$ khớp với `Units` trong `lexicon.yaml`, đổi `Kind` từ `number` sang `quantity` (hoặc `money`), gắn `Unit = "L"`, `"m3"`, `"VND"`.

---

### BƯỚC 1.5: Bắt Viết Tắt (`abbr:pending`), Thuật Ngữ (`matchTerm`) & 2 Pha Hậu Xử Lý Cuối Hàm `Normalize`

Khi vòng lặp duyệt hết các token (dòng [142–157](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L142-L157)):
- Nếu gặp chữ viết tắt khai trong `lexicon.yaml` (như `"DA"`, `"KL"`, `"NC"`), nó **chưa vội đoán nghĩa ngay** mà đánh dấu tạm `Rule: "abbr:pending:DA"`.
- Nếu gặp thuật ngữ (như `"dầu"`, `"dau"` không dấu, `"nhân công"`, `"giá"`), `matchTerm` sinh Span `Kind: "term"`, `Text: "diesel_fuel"` (hoặc `"price"`).

Ngay sau khi thoát vòng lặp token, `Normalize` chạy **2 pha hậu xử lý cực kỳ thông minh** ở dòng [159–160](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L159-L160):

1. **Pha 1: `e.resolveAbbreviations(raw, spans, opt)` ([dòng 665–724](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L665-L724)) — Giải nghĩa viết tắt theo ngữ cảnh:**
   - Ví dụ chữ `"DA"` trong ngành xây dựng có 2 nghĩa: `diesel_fuel` (dầu) hoặc `project` (dự án).
   - **Trường hợp 1 (`"DA 4.000L"`):** Nhìn sang Span đứng ngay sau `"DA"` thấy `4000 L` có chiều đo `Dimension == "volume"` $\rightarrow$ khớp điều kiện `when_next_dimension: volume` $\rightarrow$ chọn chắc chắn `"DA"` là `diesel_fuel` (`Rule = "abbr:next_dimension"`, `Confidence = 1.0`).
   - **Trường hợp 2 (`"DA cầu Bến Lức"`):** Phía sau `"DA"` không phải là một con số trần $\rightarrow$ dùng nghĩa mặc định `project` (`Rule = "abbr:default"`, `Confidence = 0.7`).
   - **Trường hợp 3 (`"DA: 4.000"` khi không có `Scope`):** Phía sau `"DA"` là một con số trần `4000` (chưa có chữ `L`). Lúc này `"DA: 4.000"` vừa có thể là *"Dầu 4.000 lít"*, vừa có thể là *"Dự án mã 4000"*.
     $\rightarrow$ Code **cấm dùng nghĩa mặc định** (`beforeBareNumber := next != nil && next.Kind == contracts.ValueNumber`), đẩy thẳng `"DA"` vào mảng `Ambiguities` với 2 ứng viên `[diesel_fuel, project]` để hệ thống hỏi lại người dùng!
2. **Pha 2: `e.unitsFromTerms(raw, spans)` ([dòng 728–761](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go#L728-L761)) — Suy luận đơn vị cho số trần đứng cạnh thuật ngữ:**
   - Khi người dùng gõ `"dầu 4k"`, `"khoảng 4k dầu"`, `"NC 22"`, hoặc `"giá 1tr6"`:
     - Ban đầu `"4k"` chỉ là số trần `ValueNumber = 4000` (vì người dùng không gõ chữ `"lít"`).
     - `unitsFromTerms` quét mọi số trần `ValueNumber`: nếu trong cùng mệnh đề (cách tối đa 2 từ phía trước, hoặc đứng sát ngay phía sau) có một `ValueTerm` mang `DefaultUnit` (ví dụ `diesel_fuel` có `default_unit: L`, `price` có `default_unit: VND`, `workforce` có `default_unit: person`), nó tự động nâng số trần đó lên thành `ValueQuantity` (`4000 L`) hoặc `ValueMoney` (`1600000 VND`), hạ `Confidence = 0.8` và nối thêm vết `+unit_from_term:diesel_fuel` vào `Rule`!

---

## PHẦN 2: SAU `Normalize` LÀ GÌ? — 3 TRẠM CÒN LẠI CỦA STEP 1 (DATA DIGESTION)

Khi `Normalize` trả về cục `contracts.NormalizedInput`, dữ liệu mới xong bước **"Đọc chữ & số" (Trạm 1A)**. Để hoàn thành trọn vẹn **Step 1 (Data Digestion)**, cục `NormalizedInput` đó chảy tiếp qua **3 Trạm nữa**:

### TRẠM 1B — `S3: Entity Resolution` ([data/entityresolution/resolver.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go))
Hãy nhớ lại câu bạn vừa chạy thử lúc nãy:
`"khoảng 4k dầu cho máy 03 hôm qua, giá 1tr6"`
- Ở `S2 (Normalize)`, vì `Normalize` chưa tra danh mục máy móc trong DB, nó thấy chữ `"03"` đứng sau chữ `"dầu"` nên tạm bắt `"03"` thành một Span số `3`.
- Ngay khi sang `S3`: Hàm `entityresolution.Resolve(ctx, dir, in)` ([resolver.go:49](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go#L49)) nạp danh mục thực thể của Tenant (`entities.yaml` hoặc bảng `entities` trong PostgreSQL).
- Hàm `Key(s)` ([resolver.go:169](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go#L169)) chuẩn hóa mọi kiểu gõ tên máy:
  `"Máy 03"`, `"máy  3"`, `"MX-03"`, `"máy xúc số 03"` $\rightarrow$ bỏ dấu, bỏ gạch ngang, tách chữ với số, cắt số `0` đứng đầu $\rightarrow$ tất cả đều biến thành khóa `"may 3"` hoặc `"mx 3"` và khớp vào thực thể chuẩn **`EX-03`**!
- Quan trọng nhất: `EntityRef` trả về tọa độ byte `Start: 23, End: 29` (ôm trọn cụm `"máy 03"`).
- Khi sang bước trích lượng (`conformer.freeText` tại [data/ingestion/ingest.go:323, 359-368](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go#L323)), code kiểm tra:
  ```go
  inside = inside || (sp.Start < x[1] && sp.End > x[0])
  ```
  Con số `"03"` (byte `27..29`) nằm lọt thỏm bên trong tọa độ của thực thể `"máy 03"` (byte `23..29`) $\rightarrow$ **bị loại bỏ ngay lập tức**, chỉ giữ lại đúng con số `"4k"` (`4000 L`)!

---

### TRẠM 1C — `Ingestion & Khử trùng 3 Tầng TR1–TR3` ([data/ingestion/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go) & [execution/reports/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/doc.go))

Khi nạp dữ liệu từ các nguồn của doanh nghiệp (Excel/CSV từ ERP, Phiếu kho, Báo cáo PDF không kẻ khung, Tin nhắn Chat đội hiện trường), Step 1 chạy qua **4 chốt chặn**:

1. **Chốt 1 — Cổng Toán Học Bảng PDF/Excel ([data/ingestion/table.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/table.go)):**
   - Khi đọc bảng trong file PDF/Word/Markdown (kể cả bảng không kẻ khung *Borderless Table* cắt bằng ≥ 2 dấu cách), nếu bảng có dòng `Tổng cộng / Total`, hàm `checkTableTotals` cộng tất cả các dòng con lại bằng `decimal.Add` rồi so với dòng `Total`.
   - Nếu $\sum \text{dòng con} \neq \text{dòng Total}$ (do OCR đọc nhầm 1 chữ số hoặc kế toán gõ sai) $\rightarrow$ đóng dấu `HoldReason = "table_total_mismatch"` và **giữ toàn bộ tài liệu đó lại (`Held`)**, cấm nạp số sai vào kho!
2. **Chốt 2 — Khử trùng Tầng 1 (`TR1`) & Tầng 2 (`TR2`) ([execution/reports/tr12.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr12.go) & [ingest.go:205, 276](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go#L276)):**
   - **TR1 (Trùng mã bản ghi `record_id`):** Nếu cùng `Key` và cùng băm nội dung `ContentHash` (do webhook bắn lặp hoặc chạy nạp lại cùng 1 file) $\rightarrow$ đánh dấu `DUPLICATE`, không nhân đôi. Nếu cùng `Key` nhưng khác nội dung $\rightarrow$ tách khóa hậu tố băm `Key~<8 ký tự sha256>` và treo vào `HELD (id_conflict)` chờ người duyệt!
   - **TR2 (Trùng vân tay nội dung giữa 2 file khác nhau):** Một phiếu kho được xuất ra ở cả 2 file báo cáo khác nhau $\rightarrow$ vân tay `fp = LoạiNguồn + Ngày + MãPhiếu + ChữChuẩnHóa` bắt trùng ngay và chỉ tính 1 lần.
3. **Chốt 3 — Khử trùng Tầng 3 (`TR3`: Cửa sổ 60 phút & Thuật toán Điểm bất động `settle`) ([ingest.go:416](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go#L416) & [execution/reports/tr3.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr3.go)):**
   - Nếu đội trưởng nhắn tin báo cáo `"máy 03 lấy 4k dầu"` lúc `08:00`, rồi 5 phút sau (`08:05`) mạng lag bấm gửi lại (hoặc một người khác báo lại đúng máy `EX-03`, đúng ngày đó, đúng `4000 L`):
     - Khoảng cách thời gian `gap <= 60 phút` (`resendWindow`) $\rightarrow$ Bản thứ 2 bị treo vào `HELD / Quarantined (possible_duplicate)`, **không cộng vào tổng** cho đến khi có người bấm `KEEP_BOTH` hoặc `MARK_DUPLICATE`!
     - Ngược lại, nếu tin `"máy 03 lấy 2k sáng"` lúc `08:00` và `"máy 03 lấy 2k chiều"` lúc `14:00` (cách nhau 6 tiếng > 60 phút) $\rightarrow$ cả 2 đều được nhận (`ACCEPTED`) và cộng thành `4.000 L`!
4. **Chốt 4 — Sổ Cách Ly `Quarantine` (Không bao giờ nuốt lỗi im lặng):**
   - Mọi dòng dữ liệu lỗi: thiếu số (`missing_value`), không nhắc tên máy (`unknown_entity`), nhắc 2 máy trong 1 tin (`ambiguous_entity`), sai đơn vị chiều đo như lấy `km` nạp vào `lít` (`unit_dimension`), hoặc vượt ngưỡng vật lý (`out_of_range`, ví dụ 1 máy xúc nạp `500.000 lít` trong 1 ngày) $\rightarrow$ đều được ghi rõ lý do vào bảng `quarantine` (xem được bằng lệnh `eais quarantine -tenant T <load_id>`).

---

### TRẠM 1D — `Source of Truth` (Hòa giải Đa nguồn theo Thẩm quyền & Dung sai) ([data/sourceoftruth/query.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/query.go))

Sau khi các bản ghi sạch vượt qua `Ingestion` và trở thành các `Fact` trong DB, chuyện gì xảy ra khi **cùng 1 máy `EX-03`, trong cùng ngày `19/10/2026`, có tới 3 nguồn báo 3 con số khác nhau**?
- Phiếu xuất kho (`warehouse_slip`, thẩm quyền `Authority = 1`): báo `3.850 L`.
- Hệ thống ERP (`erp`, thẩm quyền `Authority = 2`): báo `3.900 L`.
- Tin nhắn Chat của đội trưởng (`chat_message`, thẩm quyền `Authority = 3`): báo `"khoảng 4k"` (`4.000 L`).

Hàm `Catalog.Query` ([data/sourceoftruth/query.go:66-199](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/query.go#L66-L199)) giải quyết cực kỳ chặt chẽ:
1. Gom tất cả `Fact` theo từng cặp `(EntityID, Ngày)` rồi gom theo từng loại nguồn (`SourceType`).
2. Sắp xếp các nguồn theo thứ tự thẩm quyền (`Authority` số nhỏ nhất đứng đầu: `warehouse_slip (1)` < `erp (2)` < `chat_message (3)`).
3. Lấy nguồn có thẩm quyền cao nhất (`best = warehouse_slip = 3850 L`) so với các nguồn còn lại bằng hàm `decimal.Within(best.value, other.value, def.Tolerance)` (dung sai `Tolerance = 10 L`):
   - $|3850 - 3900| = 50\text{ L} > 10\text{ L}$ (vượt quá dung sai!).
   - Nếu hai nguồn lệch nhau mà **khác thẩm quyền** (`1` vs `2`): Tự động chọn số của nguồn thẩm quyền cao nhất (`3.850 L` của Phiếu kho), đồng thời ghi một bản ghi `Conflict` vào kết quả để khi trả lời người dùng, câu trả lời **bắt buộc phải báo rõ**:
     *"Dầu kho xuất của Máy xúc EX-03 ngày 19/10/2026: 3.850 L. Nguồn khác lệch số: ERP 3.900 L; đã dùng nguồn có thẩm quyền cao nhất."*
   - Nếu hai nguồn lệch nhau quá dung sai mà **ngang thẩm quyền** (`other.authority == best.authority`): Đánh dấu `NeedsReview = true`, gán `Total = nil` (**từ chối trả con số** và báo cần người kiểm tra, tuyệt đối không chọn bừa!).

---

## PHẦN 3: BẢNG LỆNH THỰC HÀNH — TỰ TAY TEST TỪNG TRẠM CỦA STEP 1 TRÊN MÁY BẠN

Bạn có thể copy và chạy từng lệnh dưới đây trong terminal (tại `/home/luannt/application/opensource/enterprise-ai-control-layer`) để nhìn tận mắt từng nhánh của Step 1:

### 1. Test riêng nhánh `Day+ Flow` (Ngày thường, Ngày tương đối, Mượn tháng, Ngày hỏng `31/02`, Giờ vs Thời lượng)
```bash
cd /home/luannt/application/opensource/enterprise-ai-control-layer
GOMAXPROCS=2 go run /home/luannt/.gemini/antigravity/brain/2f33da93-7b60-4a1c-b3a5-a03ef09b5a69/scratch/try_normalize.go -mode normalize "từ ngày 10 đến ngày 15 tháng 10 máy chạy 7h30, mưa từ 14h, ngày 31/02"
```

### 2. Test riêng nhánh `Viết tắt mơ hồ` (`"DA: 4.000"` không có scope vs có scope `fuel_report`)
```bash
# Không có scope -> Sinh Ambiguity (Cấm đoán mò giữa Dầu và Dự án):
GOMAXPROCS=2 go run /home/luannt/.gemini/antigravity/brain/2f33da93-7b60-4a1c-b3a5-a03ef09b5a69/scratch/try_normalize.go -mode normalize "DA: 4.000"

# Có scope fuel_report -> Hiểu chắc chắn DA là Dầu (diesel_fuel) và suy luôn 4000 L:
GOMAXPROCS=2 go run /home/luannt/.gemini/antigravity/brain/2f33da93-7b60-4a1c-b3a5-a03ef09b5a69/scratch/try_normalize.go -mode normalize -scope fuel_report "DA: 4.000"
```

### 3. Test trọn vòng `S0 -> S10` khi câu hỏi chạm vào `Source of Truth` có 2 nguồn lệch số (`Phiếu kho 3850 L` vs `ERP 3900 L`)
```bash
GOMAXPROCS=2 go run /home/luannt/.gemini/antigravity/brain/2f33da93-7b60-4a1c-b3a5-a03ef09b5a69/scratch/try_normalize.go -mode ask "EX-03 hôm nay được cấp bao nhiêu lít dầu?"
```
````,Overwrite:true,Path: