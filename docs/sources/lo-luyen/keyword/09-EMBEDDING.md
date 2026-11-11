# 09. Embedding: biến cả đoạn chữ thành một vector để đo "gần nghĩa", không đo "đúng"

> **Đọc trước:** `01-LLM.md` (5.2.3 embedding **bên trong** LLM), `02-CONTEXT-WINDOW.md` (5.2.7 chọn đưa gì vào), `07-MULTI-TENANT-AN-NINH.md` (5.2.4 lọc trước khi chấm, 5.2.6 dữ liệu rời máy).
> **Mục tương ứng trong roadmap:** 0.5.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người sắp làm tìm kiếm tài liệu cho bot (quy định, quy trình, sổ tay kỹ thuật),
> **tôi muốn** hiểu embedding đo cái gì, bỏ sót cái gì, và đổi model nhúng thì mất gì,
> **để** dùng nó đúng chỗ (tìm ứng viên khi người hỏi dùng chữ khác tài liệu), và không bao giờ dùng "gần nghĩa" thay cho "đúng".

**Kịch bản thật** (tệp hiểu EAIS §5.2, `DOC_CLAIM`). Tenant thật đầu tiên dùng truy hồi lai (từ khoá + vector) trên kho khoảng 818 tài liệu, nhúng qua **dịch vụ của bên thứ ba**:
- **02/11:** bên nhúng trả lỗi 403 vì hết số dư; truy hồi lai không chạy;
- **04/11:** hết số dư lần hai; **đổi nhà cung cấp nhúng**.

Đổi nhà cung cấp nghĩa là **nhúng lại toàn bộ kho**, vì vector của model cũ không so được với vector của model mới.

Sau keyword này anh nói được:
- vì sao phải nhúng lại;
- vì sao "máy 03 tiêu 400 L" và "máy 03 tiêu 4.000 L" có thể gần nhau tới mức nguy hiểm;
- vì sao EAIS chỉ dùng vector để **tìm** ứng viên, còn **kiểm** thì bằng code.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 01 (token, embedding table) và 02 (cửa sổ, chọn đưa gì vào) | AC của hai tệp đó đã tích trong `lab/SO.md` |
| đã đọc 07 mục 5.2.4 (lọc quyền trước khi chấm) | — |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw09/...` |
| **không cần** subllm: subllm **không có** điểm cuối nhúng (`subllm/README.md:361` @`3e467b4`; `viet-keyword` mục 5) | — |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | hai đoạn chữ | được hỏi "embedding làm gì với chúng" | nói được: một **model riêng** biến cả đoạn thành vector d chiều; đoạn gần nghĩa cho vector gần **hướng**; khác bảng embedding bên trong LLM | 5.2.1, câu 1 |
| AC2 | hai vector | tính độ gần | tự viết `cosine` bằng Go, xử lý vector 0, và giải thích vì sao đo **hướng** chứ không đo độ dài | 5.2.2, TN1, câu 2 |
| AC3 | "tiêu 40 lít" và "tiêu 400 lít" | được hỏi "vector có phân biệt không" | nói được những thứ embedding hay **nén mất**: con số, phủ định, năm / kỳ, chủ thể; và hệ quả: vector chỉ để **tìm**, code mới **kiểm** | 5.2.3, TN1, câu 3 |
| AC4 | kho đã nhúng bằng model A | đổi sang model B | nói được phải **nhúng lại toàn bộ**, vì sao (hai không gian khác nhau), và cách EAIS chặn so nhầm (khoá vector gồm **không gian**, thiếu vector thì **lỗi**) | 5.2.5, TN2, câu 4 |
| AC5 | quyết định bật nhúng của bên thứ ba | được hỏi "rủi ro gì" | kể: dữ liệu rời máy (cả kho + mọi câu hỏi), phụ thuộc số dư / lỗi của bên đó, phải có **đường lùi** về tìm từ khoá, phải **báo trước** | 5.2.6, câu 5 |
| AC6 | một cache câu trả lời theo độ giống | thiết kế khoá | phần phải khớp **tuyệt đối** (tenant, con số, kỳ, phạm vi quyền) nằm trong khoá; độ giống chỉ dùng cho phần còn lại | 5.2.7, TN3, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–3; `go test ./kw09/...` xanh; đã thử đột biến cho từng chương trình và thấy đỏ.
- [ ] Đã trả lời 7 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

AC6 (cache ngữ nghĩa) thêm cùng lúc ở tệp này và ở phiếu 09 của `README.md`, vì thí nghiệm 3 dạy nó.

---

## 5. Description (Request & Spec)

**Request:** hiểu embedding tới cơ chế, đủ để quyết dùng nó ở đâu trong truy hồi, đổi model nhúng thì làm gì, và nó **không** bảo đảm điều gì.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): so với tìm theo từ khoá: 5.2.4 và keyword 10 (5.2.4, 5.2.5) · chi phí nhúng lại: 5.2.5.
  - embedding là gì, khác gì embedding bên trong LLM;
  - cosine;
  - những thứ bị nén mất;
  - vì sao vẫn cần nó (đồng nghĩa);
  - không gian vector và nhúng lại;
  - bên thứ ba và đường lùi;
  - cache ngữ nghĩa.
- **Không gồm:**
  - huấn luyện model nhúng;
  - chỉ mục vector xấp xỉ (HNSW…);
  - cách gộp từ khoá với vector (RRF), xếp lại (rerank), đo Recall@K: keyword 10.

### 5.1 Diagram (workflow)

**Một câu:** embedding đặt mỗi đoạn thành một **điểm** trong không gian d chiều. Câu hỏi cũng thành một điểm. Đoạn có **hướng** gần câu hỏi nhất là ứng viên. Đó chỉ là **ứng viên**: lọc quyền đã xảy ra **trước**, và đúng / sai được kiểm **sau**, bằng code.

```text
 KHI NẠP                                          KHI HỎI
 đoạn tài liệu ──► [model nhúng X, d chiều]       câu hỏi ──► [CÙNG model X] ──► vector q
       │                  │                                             │
       ▼                  ▼                                             ▼
   băm chữ ──► khoá (tenant, không gian "X/d", băm)  ──►  kho vector      │
                                                          │             │
                     lọc tenant + vai + phiên bản TRƯỚC ───┘             │
                                                          ▼             ▼
                                         cosine(q, v) cho đoạn ĐƯỢC THẤY ──► top-k ỨNG VIÊN
                                                          │
                          gộp với hạng từ khoá (keyword 10) · biết im theo ngưỡng
                                                          │
                                   model viết câu ──► S9 kiểm số, chủ thể, trích dẫn (keyword 03)

 ĐỔI model X → Y: không gian khác ⇒ vector cũ KHÔNG so được ⇒ nhúng lại toàn bộ kho
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Embedding là gì, và khác embedding bên trong LLM ra sao

**Hai thứ cùng tên, khác việc:**

| | Embedding **bên trong** LLM (keyword 01, 5.2.3) | **Model nhúng** (keyword này) |
|---|---|---|
| đơn vị | **một token** → một vector | **cả đoạn** → một vector |
| dùng để | đầu vào cho các lớp attention, rồi đoán token kế | so độ gần giữa câu hỏi và đoạn tài liệu, để **tìm kiếm** |
| ai thấy | nằm trong model, không lấy ra | trả về qua API thành một dãy số |

**Cơ chế** (mức đủ dùng, `THEORY`):
- model nhúng là một mạng được huấn luyện sao cho đoạn **cùng ý** cho vector **cùng hướng**, đoạn khác ý cho vector khác hướng;
- đầu ra là một vector d chiều, d cỡ vài trăm tới vài nghìn tuỳ model (minh hoạ);
- nhiều model nhúng **câu hỏi** và **đoạn tài liệu** theo hai cách khác nhau, nên khi gọi phải nói đang nhúng loại nào. EAIS có đúng cờ đó: `query = true` khi nhúng câu hỏi (tham số ở `intelligence/rag/semantic.go:25` @`f24c0e9`; lời gọi nhúng câu hỏi truyền `true` ở `semantic.go:137`).

**Hệ quả.** Một vector là một **bản tóm tắt bằng số**, và tóm tắt thì mất chi tiết. Phần còn lại của keyword này là về **mất cái gì**.

#### 5.2.2 Cosine: đo hướng, không đo độ dài

**Công thức:**

```text
              a · b             Σ aᵢ bᵢ
cos(a, b) = ─────────── = ──────────────────────
             |a| × |b|     √(Σ aᵢ²) × √(Σ bᵢ²)
```

- **1**: cùng hướng (gần nghĩa nhất);
- **0**: vuông góc (không liên quan);
- **−1**: ngược hướng (hiếm gặp với model nhúng chữ).

**Vì sao đo hướng.** Ở embedding **đồ chơi** của thí nghiệm 1, câu là **tổng** vector các từ, nên đoạn dài có vector dài; so bằng khoảng cách Euclid thì đoạn dài luôn "xa", còn cosine chia cho độ dài nên chỉ còn **hướng**. Với model nhúng **thật**, điều này thường không còn đúng: nhiều model lấy trung bình rồi **chuẩn hoá** vector về độ dài 1, và khi mọi vector dài 1 thì xếp hạng theo Euclid trùng với xếp hạng theo cosine (`THEORY`, chưa mở tài liệu model cụ thể; 5.10). Lý do thực dụng để dùng cosine: nó **không phụ thuộc** việc model có chuẩn hoá hay không, nên đổi model không phải đổi phép đo.

**Vector 0** (đoạn không có từ nào model nhận ra) thì mẫu số bằng 0. Phải trả 0, không được chia ra `NaN`. `NaN` lọt vào bước sắp xếp làm thứ tự **không xác định**. EAIS làm đúng (`semantic.go:85-96`), và thí nghiệm 1 có test cho ca này: bỏ dòng chặn là test đỏ.

#### 5.2.3 Gần nghĩa ≠ đúng: những thứ embedding hay nén mất

Thí nghiệm 1 dùng một embedding "đồ chơi" 6 chiều khái niệm, cố ý **bỏ** con số và chữ "không". Kết quả:

| Cặp câu | cosine |
|---|---|
| "máy đào tiêu 40 lít dầu" ~ "máy xúc tiêu 400 lít nhiên liệu" | **1,000** |
| "được đổ vượt định mức" ~ "**không** được đổ vượt định mức" | **1,000** |
| "định mức dầu năm 2025" ~ "định mức dầu năm 2026" | **1,000** |
| "máy đào tiêu dầu" ~ "xe tải tiêu dầu" | 0,667 |
| "quy trình xin duyệt" ~ "định mức dầu máy đào" | 0,000 |

Model nhúng thật **không bỏ hẳn** những chi tiết đó, nhưng **yếu** với chúng (tệp hiểu 3 §5.8, `THEORY`): "có quyền" và "không có quyền", "2025" và "2026" **rất gần nhau** về vector.

**Những thứ hay rơi:**

| Thứ | Ví dụ | Vì sao nguy hiểm |
|---|---|---|
| **con số** | 40 / 400 / 4.000 lít | đoạn có **sai số** được kéo lên làm ứng viên hàng đầu |
| **phủ định** | được / không được | đoạn nói **ngược** quy định trông như đúng chỗ |
| **năm, kỳ, phiên bản** | QT-01 bản 2025 / 2026 | bản **hết hiệu lực** được chọn |
| **chủ thể** | máy 03 / máy 05; công ty A / B | lấy nhầm dòng bên cạnh (keyword 02 mồi nhử, keyword 03 trộn chủ thể) |

**Hệ quả, đúng như EAIS làm:**
- vector chỉ dùng để **tìm ứng viên**;
- phiên bản, quyền, tenant được **lọc bằng code trước** (keyword 07);
- phần còn lại được **kiểm bằng code sau** ở S9 (keyword 03), nhưng không đủ cả ba: con số có trong bằng chứng (`Fidelity`) và lượng thuộc chiều đo của chỉ số pack (`ForbidDimensions`) thì có; chủ thể chỉ khi pack khai `exclusive_subjects` (`core/pipeline/ask.go:846`); **phủ định thì S9 của EAIS không có bộ kiểm nào**: gói `reliability/validation` @`f24c0e9` có đúng 8 hàm xuất (`BindClaims`, `Bound`, `CountNumbers`, `Dimensions`, `Fidelity`, `ForbidDimensions`, `ForbidUnitWords`, `Subjects`, trong bốn tệp `binding.go`, `knowledge.go`, `numeric.go`, `subject.go`); đọc từng hàm thì hàm nào cũng xét số, chiều đo, claim hay chủ thể, chữ "không" chỉ có trong câu báo lỗi (`SOURCE_VERIFIED`).

Không có bước nào "tin cosine cao là đúng".

#### 5.2.4 Vậy vì sao vẫn cần embedding: đồng nghĩa

**Tìm theo từ khoá im nhầm khi người hỏi dùng chữ khác tài liệu.**
- Tài liệu viết "nhiên liệu", người hỏi gõ "dầu".
- Tài liệu viết "máy xúc", người hỏi gõ "máy đào".

Từ khoá không khớp, nên hệ nói "không có", dù tài liệu có câu trả lời. Thí nghiệm 1: "dầu" và "nhiên liệu" có cosine 1,000, vì chúng cùng một hướng khái niệm.

**EAIS ghi đúng lý do này** (`semantic.go:34-37` @`f24c0e9`):
- luật "biết im" theo từ của đường từ khoá **im nhầm** khi người hỏi dùng chữ khác tài liệu;
- "đúng chỗ embedding giải".

Vì thế EAIS **không thay** từ khoá bằng vector, mà **gộp** hai hạng lại (RRF, keyword 10):
- từ khoá giỏi **chính xác**: mã máy, số hiệu điều, con số;
- vector giỏi **đồng nghĩa**.

#### 5.2.5 Không gian vector: đổi model là phải nhúng lại toàn bộ

**Cơ chế.** Mỗi model nhúng tự học **hệ toạ độ của riêng nó**. Chiều thứ 17 của model A không có nghĩa gì với model B. Cùng một đoạn, nhúng bằng hai model, ra hai vector **không liên quan**.

Thí nghiệm 2:
- cùng một đoạn, model cũ và model mới, so thẳng hai mảng số ra cosine **−0,124**, một con số vô nghĩa;
- trong **cùng** model thì câu hỏi và đoạn so được (0,618 và 0,743).

Nguy hiểm ở chỗ phép so **không báo lỗi**: hai mảng cùng số chiều thì `cosine` vẫn trả một con số.

**EAIS chặn bằng hai luật** (`SOURCE_VERIFIED` @`f24c0e9`):
1. **"Không gian" = model + số chiều**, và là một phần của **khoá** vector: `(tenant, space, text_hash)` (`db/migrations/0008_vector_tai_lieu.sql:12`). Đổi model là không gian khác, nên vector cũ **không bao giờ được lấy ra so**.
2. **Thiếu vector thì lỗi**, không im lặng (`semantic.go:123-130`; dòng `:40` chỉ là comment của trường `Vectors`). Sau khi đổi model mà chưa nhúng lại, truy hồi lai **báo lỗi**, không lặng lẽ trả kết quả sai.

**Nhúng lại tốn gì:**
- gọi model nhúng cho **mọi đoạn** của kho (ca thật: vết một câu ghi 818 tài liệu, 33.530 đoạn **người hỏi được xem**; kho có thể lớn hơn; tệp hiểu EAIS dòng 209, `DOC_CLAIM`);
- thời gian, tiền, và trần tốc độ của bên thứ ba (429, keyword 04).

Khoá có **băm của chữ** nên chữ không đổi giữa các lần nạp thì **không phải nhúng lại**: lúc nạp chỉ nhúng chữ chưa có băm trong không gian đó (`platform/pgstore/vector.go:27`, `:44-48`). Chỉ đổi model mới bắt nhúng lại hết.

#### 5.2.6 Bên thứ ba: dữ liệu rời máy, và hệ phải sống khi nó chết

**Nhúng là gửi dữ liệu ra ngoài** (keyword 07, 5.2.6):
- khi **nạp**: gửi **toàn bộ kho** tài liệu, một lần (và mỗi lần nhúng lại);
- khi **hỏi**: gửi **mọi câu hỏi**.

Bốn câu phải trả lời trước khi bật: gửi gì · tới ai · họ giữ hay huấn luyện không · khách đồng ý chưa. Và **báo trước** chủ dự án.

**Bên thứ ba có thể chết giữa chừng.** Ca thật: hết số dư hai lần trong ba ngày (mục 1). Có hai cách thiết kế, cả hai đều hợp lệ:
- **lùi** về tìm theo từ khoá khi bên nhúng lỗi, và **ghi** đã lùi vào vết (keyword 08: không giả thành công). Bot vẫn trả lời câu tri thức, kém hơn;
- **báo lỗi**, không lùi. EAIS @`f24c0e9` chọn cách này: thiếu vector thì truy hồi **lỗi**, "không âm thầm chỉ dùng từ khoá" (`intelligence/rag/semantic.go:123-130`; ý đồ ghi ở chú thích `:40-41`), và nhúng câu hỏi lỗi thì trả lỗi luôn (`intelligence/rag/semantic.go:137-140`). Người vận hành thấy ngay, nhưng mọi câu tri thức im khi bên nhúng chết, đúng như ca 02/11.

Cách nào thì cũng phải:
- **đếm** lỗi của bên nhúng như một chỉ số vận hành (luồng L9);
- không để một bên thứ ba là điểm chết của **mọi** câu hỏi: đường số liệu của EAIS không dùng nhúng.

**Ở lò:** subllm không có điểm cuối nhúng (`subllm/README.md:361` @`3e467b4`). Lab dùng vector tự chế (thí nghiệm 1–3) để thấy cơ chế mà không gửi gì ra ngoài. Muốn thử model nhúng thật thì cần khoá của bên thứ ba và đồng ý của chủ dự án (5.10).

#### 5.2.7 Cache ngữ nghĩa: một bộ phân loại có rủi ro

**Cơ chế.** Câu hỏi mới **giống** câu đã trả lời (cosine ≥ ngưỡng) thì trả lại câu trả lời cũ, khỏi gọi model. Rẻ và nhanh (keyword 11).

**Nhưng nó là một bộ phân loại** "hai câu này tương đương", và sai theo đúng các kiểu ở 5.2.3. Thí nghiệm 3:

| Câu hỏi | Chỉ so độ giống | Có khoá (tenant + con số) |
|---|---|---|
| cùng công ty, thêm chữ "ạ" | trúng, **đúng** | trúng, đúng |
| cùng công ty, hỏi **năm 2026** | trúng, trả câu của **2025**: **sai** | không trúng |
| **công ty B**, cùng câu | trúng, trả câu của **công ty A**: **rò dữ liệu** | không trúng |

**Khoá đúng** (tệp hiểu 3 §5.8, `THEORY`): phần phải khớp **tuyệt đối** nằm trong khoá: tenant, phạm vi quyền, chỉ số, kỳ, các tham số đã chuẩn hoá, phiên bản dữ liệu, phiên bản policy. Độ giống chỉ dùng cho **phần chữ còn lại**.

**Đo cache** bằng tỉ lệ **trúng nhầm** trên bộ **cặp âm khó**: hai câu chỉ khác phủ định, năm, đơn vị, tenant. Đo tỉ lệ trúng thôi là không đủ.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: model nhúng chuẩn hoá vector về độ dài 1 thì Euclid và cosine cùng thứ hạng (`THEORY`, 5.10).
- 5.2.3: model nhúng huấn luyện kỹ cho số hay phủ định có thể đỡ hơn; phải đo trên câu của miền, không giả định.
- 5.2.5: đổi model mà không đổi tên không gian thì hệ có thể chạy im lặng sai; EAIS ràng vector theo tên không gian (lúc đồng bộ: `platform/pgstore/vector.go:20`, `:27` lấy `Embedder.Name()` làm không gian rồi chỉ xét vector của không gian đó; lúc truy hồi: `platform/pgstore/pgstore.go:231` → `vector.go:118-119` chỉ đọc vector `WHERE space = $1`).
- 5.2.7: cache ngữ nghĩa không dùng cho câu khác tenant, khác số, khác kỳ; câu chào, câu cố định thì an toàn hơn.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Cosine cao nghĩa là đoạn đó trả lời đúng." | Cosine đo **gần chủ đề**. Đoạn sai số, sai năm, nói ngược vẫn có thể gần nhất (5.2.3, TN1). |
| 2 | "Embedding thay được tìm từ khoá." | Từ khoá giỏi mã, số; vector giỏi đồng nghĩa. Gộp hai bên (5.2.4, keyword 10). |
| 3 | "Đổi sang model nhúng tốt hơn, dùng luôn kho cũ." | Không gian khác; phải nhúng lại toàn bộ. So thẳng ra con số vô nghĩa mà không báo lỗi (5.2.5, TN2). |
| 4 | "Embedding của LLM và model nhúng là một." | Một cái cho từng token bên trong model; một cái cho cả đoạn để tìm kiếm (5.2.1). |
| 5 | "Nhúng chỉ là tính toán, không gửi dữ liệu gì." | Gọi dịch vụ nhúng là gửi cả kho và mọi câu hỏi ra ngoài (5.2.6). |
| 6 | "Cache ngữ nghĩa ngưỡng 0,95 là an toàn." | Câu khác năm, khác tenant có thể giống hơn 0,95. Phần phải khớp tuyệt đối phải nằm trong khoá (TN3). |
| 7 | "Lọc quyền sau khi lấy top-k theo cosine." | Lọc trước; nếu không thì im sai, hoặc lộ (keyword 07, 5.2.4). EAIS lọc quyền, phiên bản trước khi xếp (`intelligence/rag/semantic.go:114`). |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **01 LLM:** embedding table bên trong model; cùng ý tưởng "chữ thành vector".
  - **02 Context window:** truy hồi tồn tại để chọn **ít mà đúng** cho cửa sổ.
  - **07 Multi-tenant:** lọc trước khi chấm, kể cả cosine; nhúng là dữ liệu rời máy.
- **Sau:**
  - **10 RAG:** gộp từ khoá + vector (RRF), xếp lại, biết im theo ngưỡng, đo Recall@K.
  - **11 Compute-aware:** giá nhúng lại cả kho; cache.
  - **08 Eval:** đo trúng nhầm trên cặp âm khó; không tin "cosine cao".

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Ba thí nghiệm, đều bằng Go, tất định, không gửi gì ra ngoài.

#### Thí nghiệm 1 (Go): vector khái niệm, và những thứ bị nén mất

- **Mục tiêu:** thấy embedding gom đồng nghĩa về một hướng, và **làm mất** con số, phủ định, năm.
- **Mã:** `lab/kw09/vecto/main.go`.
  - Từ điển 13 cụm từ, mỗi cụm một vector cố định trong 6 chiều khái niệm (minh hoạ): nhiên liệu, máy đào, xe tải, định mức, lượng tiêu thụ, duyệt.
  - Câu = tổng vector các cụm có trong từ điển; cụm dài khớp trước.
  - Thứ không có trong từ điển (số, "không", "năm") bị bỏ.
  - Test: `cosine` của cùng hướng = 1, vuông góc = 0, vector 0 = 0 (không `NaN`); "dầu" ~ "nhiên liệu" = 1.
- **Đoán trước:** 5 cặp câu, cặp nào cosine bằng hay gần bằng 1 (in ra `1.000`)?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cặp phủ định hay đổi số mà cosine in ra `1.000` (bằng 1 tới ba chữ số) ⇒ vector nén mất phủ định và số: không dùng một mình cho câu có số; mọi cặp đó có cosine < 1 ⇒ vector của bài này giữ được phủ định và số, model nhúng thật phải đo lại.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw09/vecto | tee runs/kw09-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw09/vecto | tee -a runs/kw09-tn1.txt
  ```
- **Vế đỏ:** bỏ dòng `if na == 0 || nb == 0` trong `cosine`. Test phải **đỏ** (ra `NaN`). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw09-nan`.
- **Làm thêm:** thêm chiều "phủ định" cho chữ "không" (ví dụ thêm chiều thứ 7 cho "phủ định", vector của chữ "không" là `{0, 0, 0, 0, 0, 0, -0.5}` theo cú pháp Go). Cặp 2 còn bằng 1 không? Vì sao model thật vẫn yếu ở chỗ này dù có "chiều" cho nó?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
1.000  "máy đào tiêu 40 lít dầu"    ~ "máy xúc tiêu 400 lít nhiên liệu"
1.000  "được đổ vượt định mức"      ~ "không được đổ vượt định mức"
1.000  "định mức dầu năm 2025"      ~ "định mức dầu năm 2026"
0.667  "máy đào tiêu dầu"           ~ "xe tải tiêu dầu"
0.000  "quy trình xin duyệt"        ~ "định mức dầu máy đào"
```

Lúc viết, đột biến "bỏ chặn vector 0" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- **Cặp 1** vừa thấy mặt tốt (máy xúc ~ máy đào, nhiên liệu ~ dầu: cùng hướng) vừa thấy mặt xấu (40 và 400 biến mất). Với tìm kiếm thì tốt: người hỏi gõ chữ khác vẫn ra. Với trả lời thì nguy hiểm: đoạn ghi **400** được kéo lên cho câu hỏi về **40**.
- **Cặp 2, 3:** phủ định và năm rơi mất, nên hai câu **ngược nghĩa** hay **khác hiệu lực** trông như một.
- **Cặp 4:** cùng "tiêu dầu" nhưng khác chủ thể (máy đào / xe tải) thì gần vừa phải (0,667): vector **phân biệt được chủ thể**, nhưng không mạnh.
- Embedding đồ chơi này **phóng đại** điểm yếu để thấy rõ. Model thật không bỏ hẳn con số, nhưng yếu với chúng. Đó là lý do bước kiểm số (S9) phải là code.
</details>

#### Thí nghiệm 2 (Go): đổi model nhúng, so nhầm không gian

- **Mục tiêu:** thấy vì sao đổi model phải nhúng lại, và vì sao phép so phải **kiểm không gian** thay vì tin số chiều.
- **Mã:** `lab/kw09/doimodel/main.go`.
  - Hai "model" (minh hoạ): mỗi từ có một vector giả ngẫu nhiên sinh từ (seed của model, băm của từ), cùng 16 chiều.
  - `soSanh` chỉ so hai vector **cùng không gian** (tên model + số chiều); khác thì trả lỗi.
  - Test: khác không gian bị từ chối; cùng không gian so được; cùng model cùng câu thì cùng vector.
- **Đoán trước:** cùng một đoạn nhúng bằng hai model, so thẳng mảng số ra khoảng bao nhiêu?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): so thẳng hai không gian ra một số "trông hợp lý" mà không lỗi nào báo ⇒ hỏng âm thầm: phải ghi tên không gian và nhúng lại khi đổi model; so thẳng báo lỗi (lệch số chiều) ⇒ lần này lỗi lộ ra, hai model cùng số chiều thì không lộ: vẫn ghi tên không gian.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw09/doimodel | tee runs/kw09-tn2.txt
  GOTOOLCHAIN=local go test -count=1 ./kw09/doimodel | tee -a runs/kw09-tn2.txt
  ```
- **Vế đỏ:** trong `soSanh`, chỉ kiểm số chiều, bỏ kiểm không gian. Test phải **đỏ**: hai model **cùng 16 chiều** lọt qua. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw09-khong-gian`, `dotbien:kw09-khong-gian-rong`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
cùng model cũ : câu hỏi ~ đoạn = 0.618
cùng model mới: câu hỏi ~ đoạn = 0.743
CÙNG một đoạn, hai model, so thẳng mảng số: -0.124  ← con số vô nghĩa
so có kiểm không gian: khác không gian (model-moi/16 ≠ model-cu/16): phải nhúng lại bằng cùng một model
```

Lúc viết, đột biến "bỏ kiểm không gian" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Trong cùng một model, câu hỏi và đoạn có chung nhiều từ nên gần nhau (0,618; 0,743). Hai con số khác nhau vì **mỗi model đo theo cách riêng**: điểm và ngưỡng của model này không chép sang model kia được.
- Cùng **một** đoạn mà hai model ra −0,124: hai hệ toạ độ không liên quan. Phép so vẫn trả một số, **không lỗi gì**. Đó là kiểu hỏng âm thầm.
- Kiểm **số chiều** là không đủ: hai model khác nhau hoàn toàn có thể cùng 16 chiều. Phải kiểm **tên không gian**, như khoá `(tenant, space, text_hash)` của EAIS.
</details>

#### Thí nghiệm 3 (Go): cache ngữ nghĩa trúng nhầm

- **Mục tiêu:** thấy cache theo độ giống trả câu trả lời của **năm khác**, của **công ty khác**, và cách đặt khoá để chặn.
- **Mã:** `lab/kw09/cache/main.go`.
  - "Embedding" túi từ, chữ số có trọng số rất nhỏ (0,1), để minh hoạ điểm yếu ở 5.2.3.
  - Ngưỡng 0,90 (minh hoạ).
  - Kho có một mục của công ty A, năm 2025. Ba câu hỏi: cùng câu thêm "ạ", năm 2026, công ty B.
  - Hai cách tra: chỉ so độ giống; có khoá (cùng tenant, cùng khoá cứng: số, đơn vị, phủ định). Khoá cứng tách từ theo chữ và số, nên dấu câu dính ("khối?", "không?") không giấu được từ cứng; đổi lại "có … không?" không trúng "có …?": thà trượt cache còn hơn trúng nhầm. Chữ gõ kiểu tổ hợp (NFD, "o" + dấu mũ) thì tách theo chữ cắt "không" thành "kho" + "ng"; EAIS chuẩn hoá NFC trước khi tách từ (`intelligence/rag/rag.go:140-141`), lab chỉ có thư viện chuẩn nên gặp dấu tổ hợp thì trượt cache (`TestChuToHopKhongTrungNham`, `dotbien:kw09-to-hop`).
  - Test: có khoá thì không trúng khi khác năm hay khác tenant, nhưng vẫn trúng câu chỉ thêm "ạ".
- **Đoán trước:** mỗi câu, hai cách tra cho trúng hay không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cache trúng câu khác tenant hay khác số ⇒ khoá cache phải chứa phần cần khớp tuyệt đối; không câu nào trúng nhầm ⇒ ngưỡng giống chặt hơn bộ câu này, thử câu sát hơn trước khi tin.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw09/cache | tee runs/kw09-tn3.txt
  GOTOOLCHAIN=local go test -count=1 ./kw09/cache | tee -a runs/kw09-tn3.txt
  ```
- **Vế đỏ:** bỏ điều kiện tenant khỏi khoá. Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw09-cache-tenant`, `dotbien:kw09-cache-nguong`, `dotbien:kw09-cache-don-vi`, `dotbien:kw09-cache-hai-muc`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
[cong-ty-a] "định mức dầu máy đào năm 2025 là bao nhiêu ạ"
  chỉ so độ giống : trúng=true  400 lít (QT-01 bản 2025)
  có khoá tenant+số: trúng=true  400 lít (QT-01 bản 2025)
[cong-ty-a] "định mức dầu máy đào năm 2026 là bao nhiêu"
  chỉ so độ giống : trúng=true  400 lít (QT-01 bản 2025)
  có khoá tenant+số: trúng=false 
[cong-ty-b] "định mức dầu máy đào năm 2025 là bao nhiêu"
  chỉ so độ giống : trúng=true  400 lít (QT-01 bản 2025)
  có khoá tenant+số: trúng=false 
```

Lúc viết, đột biến "bỏ tenant khỏi khoá" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Câu năm 2026 nhận câu trả lời của **bản 2025**: sai nghĩa, mà trông hoàn toàn hợp lý.
- Câu của công ty B nhận câu trả lời của **công ty A**: rò dữ liệu qua cache, đúng loại lỗi ở keyword 07 (5.2.7, H35).
- Có khoá thì cả hai ca không trúng, mà câu chỉ khác "ạ" vẫn trúng: cache vẫn có ích.
- **Lúc viết đã vấp một lỗi thật:** ngưỡng 0,95 làm câu thêm "ạ" **không trúng** (cosine 0,9487 ở câu của `main`, 0,9355 ở câu của test; đo 09/11), nên cache vô dụng, và test "vẫn trúng câu giống" đỏ. Hạ xuống 0,90 thì đúng. Bài học: ngưỡng của cache là một **số đo**, phải chọn trên bộ cặp dương **và** cặp âm, không đặt theo cảm giác (keyword 06, 5.2.5).
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| không gian vector, nhúng câu hỏi khác nhúng đoạn (5.2.1, 5.2.5) | `Embedder.Name()` định danh không gian (model + số chiều); `Embed(…, query bool)` | `intelligence/rag/semantic.go:25-26`; `platform/pgstore/vector.go:20`, `:27` |
| vì sao cần embedding (5.2.4) | truy hồi lai: lọc tenant, vai, phạm vi, phiên bản **trước**, rồi RRF hạng từ khoá + hạng cosine, xếp lại, biết im theo ngưỡng; luật biết im theo từ "im nhầm khi người hỏi dùng chữ khác tài liệu" | lọc trước: `semantic.go:114`; hạng từ khoá vào RRF: `:171-174`; ý đồ ghi ở chú thích `:34-37` |
| thiếu vector thì lỗi (5.2.5) | đoạn ứng viên thiếu vector làm `Retrieve` lỗi | `semantic.go:123-130` |
| cosine chặn vector 0 (5.2.2) | `na == 0 || nb == 0` trả 0 | `semantic.go:85-96` |
| khoá vector, không nhúng lại chữ không đổi (5.2.5) | khoá `(tenant, space, text_hash)`; đổi model là không gian khác; cosine tính trong ứng dụng chỉ trên đoạn được đọc | `db/migrations/0008_vector_tai_lieu.sql:12`, bảng `:7-13`; lọc đoạn được đọc trước khi tính cosine ở `intelligence/rag/semantic.go:114` |
| vector cũng cách ly tenant (keyword 07) | `ENABLE` + `FORCE` RLS cho `document_vectors` | `0008_vector_tai_lieu.sql:15-20` |

**Trạng thái** (tệp hiểu EAIS §6, `DOC_CLAIM`):
- truy hồi lai **bật theo pack**;
- **0 pack trong repo** bật nó, nên trong repo **chưa có ví dụ và test hồi quy** cho đường lai với model nhúng thật. Đường đó mới chạy với pack ngoài repo của tenant thật.

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(b) Hỏi tri thức** | S6 truy hồi lai: cosine trên đoạn được thấy, gộp với từ khoá |
| **(d) Nạp dữ liệu** | nhúng đoạn khi nạp (nếu pack bật); chữ không đổi thì không nhúng lại |
| **L6 TRI THỨC** | toàn bộ keyword này là một phần của L6 |
| **L9 VẬN HÀNH** | bên nhúng hết số dư, đổi nhà cung cấp, nhúng lại cả kho |

### 5.7 Mindset

- 💡 Tệp hiểu 3 (M5, §5.8): cache, model nhỏ, truy hồi là các cách **tiết kiệm**, nhưng mỗi cái **tạo lỗi mới**. Semantic cache là "một bộ phân loại có rủi ro", phải đo tỉ lệ trúng nhầm.
- 💡 Tệp hiểu 3 (M2): **lõi tất định, rìa xác suất**. Embedding là rìa: đề xuất **ứng viên**. Quyền, phiên bản, con số là lõi: lọc và kiểm bằng code.
- **EAIS** `CLAUDE.md` §12: RAG lo truy hồi, nhúng, chỉ mục; **không** sở hữu quyền của tenant, nguồn sự thật, hay phép tính chính xác.
- **Luật của anh:** báo trước mọi bên thứ ba: dùng gì, dữ liệu có ra ngoài không.
- 💡 Người viết: hỏi "**cái gì hỏng âm thầm?**". So vector khác không gian, cache trúng nhầm, cosine ra `NaN` đều không ném lỗi. EAIS chặn đúng ba chỗ đó bằng khoá có không gian, thiếu vector thì lỗi, chặn vector 0.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q2** (vector là rìa xác suất; kiểm là lõi) |
| chuỗi Goal-first | **First Principles** (vector là bản tóm tắt bằng số, nên mất chi tiết) → **Solution & Trade-offs** (từ khoá hay vector, ngưỡng cache) |
| 5 năng lực | **Specification & Context Engineering** (chọn ứng viên cho cửa sổ) · **Engineering Mindset** (trade-off, bên thứ ba) |
| Known / Unknown | "đổi model nhúng phải nhúng lại toàn bộ" và "cache trúng nhầm khác tenant" từ *unknown unknowns* sang *known* |

### 5.8 Tự kiểm

**Câu 1.** Embedding trong một LLM và một model nhúng khác nhau ở đâu? Cái nào anh gọi qua API để làm tìm kiếm?

<details><summary>Đáp án</summary>

- Embedding **bên trong** LLM: mỗi **token** một vector, làm đầu vào cho attention; nằm trong model.
- **Model nhúng:** cả **đoạn** thành **một** vector, trả về qua API, dùng để so độ gần giữa câu hỏi và tài liệu. Đây là cái dùng cho tìm kiếm.
</details>

**Câu 2.** Vì sao dùng cosine chứ không dùng khoảng cách Euclid giữa hai vector? Vector 0 thì sao?

<details><summary>Đáp án</summary>

- Ở embedding đồ chơi (tổng vector từ), đoạn dài có vector dài; Euclid xếp đoạn dài là "xa" chỉ vì dài, cosine chia cho độ dài nên chỉ giữ **hướng**.
- Với model thật hay chuẩn hoá về độ dài 1, Euclid và cosine cho **cùng** thứ hạng; lý do dùng cosine là nó đúng **dù** model có chuẩn hoá hay không (`THEORY`).
- Vector 0 làm mẫu số bằng 0. Phải trả 0, không để ra `NaN`, vì `NaN` làm thứ tự sắp xếp không xác định (`semantic.go:85-96`; TN1 test).
</details>

**Câu 3.** Người hỏi: "máy 03 tiêu 40 lít đúng không?". Truy hồi theo vector trả lên đầu đoạn "máy 03 tiêu 400 lít". Chuyện gì xảy ra tiếp ở EAIS, và chỗ nào chặn?

<details><summary>Đáp án</summary>

- Vector gần vì con số bị nén (5.2.3). Đoạn đó **đúng** là ứng viên tốt để **tìm**.
- Chặn ở **sau**:
  - đoạn tìm bằng vector nghĩa là câu đang ở **route tri thức**. Ở đó `confirmClaims` không xét gì: nó được gọi cho mọi route (`core/pipeline/ask.go:212`) nhưng trả rỗng khi route không phải SQL, CALCULATION hay HYBRID (`core/pipeline/ask.go:1209-1213`);
  - câu trả lời mang lượng dầu ("40 lít" hay "400 lít") lấy từ tài liệu bị S9 chặn ở `ForbidDimensions` (`reliability/validation/knowledge.go:329-348`, lý do `QUANTITY_FROM_DOCUMENT`). Điều kiện: pack có chỉ số nghiệp vụ đo chiều đó (chiều bị cấm lấy từ đơn vị các chỉ số của pack, `core/pipeline/ask.go:1107-1116`); pack construction có, nên lượng dầu bị chặn. Pack không khai chỉ số đo thể tích thì luật này không chặn "40 lít". Bộ kiểm này chạy **cùng lượt** với `Fidelity` (`core/pipeline/ask.go:833-836`), không chờ biết số có khớp hay không;
  - route HYBRID (câu vừa hỏi số vừa hỏi tài liệu) có truy hồi, và ở đó `confirmClaims` **vẫn** chạy (`ask.go:1210`): phần số liệu đi đường SQL, phần tài liệu đi đường tìm kiếm;
  - nếu luật S4 xếp câu vào route **số liệu** thì không có truy hồi vector: S5 xử lý câu xác nhận bằng luật (`confirmClaims`, keyword 06), số lấy bằng SQL.
- Không bước nào tin "cosine cao là đúng".
</details>

**Câu 4.** Sếp: "đổi sang model nhúng mới rẻ hơn, chạy luôn chiều nay". Kể đúng những việc phải làm và chuyện gì xảy ra ở EAIS nếu quên.

<details><summary>Đáp án</summary>

- Phải **nhúng lại toàn bộ kho** bằng model mới (cả chục nghìn đoạn: tiền, thời gian, trần tốc độ của bên đó), và **chọn lại ngưỡng** "biết im" (điểm của model mới khác: TN2 0,618 / 0,743).
- Báo trước vì là bên thứ ba mới; hỏi khách đồng ý.
- Quên nhúng lại thì ở EAIS: không gian mới không có vector nào, đoạn ứng viên thiếu vector làm `Retrieve` **lỗi** (`semantic.go:123-130`). Hệ báo lỗi chứ không lặng lẽ so nhầm, vì khoá vector có không gian (`db/migrations/0008_vector_tai_lieu.sql:12`).
</details>

**Câu 5.** Bên nhúng hết số dư lúc 19:00. Bot nên làm gì? Thiết kế nào để chuyện đó không làm chết mọi câu hỏi?

<details><summary>Đáp án</summary>

- Hai lựa chọn hợp lệ, phải chọn và ghi ra: (1) lùi về **tìm theo từ khoá** cho câu tri thức, **ghi** đã lùi vào vết, báo người vận hành, không giả là đã dùng truy hồi lai; (2) **báo lỗi**, không lùi. EAIS @`f24c0e9` chọn (2) (`intelligence/rag/semantic.go:123-130`, `:137-140`; ý đồ ghi ở chú thích `:40-41`): lỗi vận hành phải thấy, đổi lại mọi câu tri thức im khi bên nhúng chết.
- Câu số liệu đi đường SQL, không dùng nhúng, nên không bị ảnh hưởng.
- Đếm lỗi của bên nhúng như một chỉ số vận hành; có ngưỡng báo động.
</details>

**Câu 6.** Thiết kế khoá cho một cache câu trả lời theo độ giống của bot dầu. Thứ gì phải khớp tuyệt đối?

<details><summary>Đáp án</summary>

Trong khoá (khớp tuyệt đối): **tenant**, **phạm vi quyền** của người hỏi, **chỉ số** (định mức, lượng đã đổ), **kỳ / năm**, các **con số** và thực thể đã chuẩn hoá (máy 03), **phiên bản dữ liệu / tài liệu**, phiên bản policy.

Độ giống chỉ dùng cho phần chữ còn lại ("là bao nhiêu", "ạ", cách hỏi). Đo bằng tỉ lệ trúng nhầm trên cặp âm khó (TN3; tệp hiểu 3 §5.8).
</details>

**Câu 7.** Truy hồi lai có thêm vector mà vẫn trả "không đủ bằng chứng" cho câu "định mức nhiên liệu máy xúc". Tài liệu ghi "định mức dầu máy đào". Kể 3 chỗ có thể hỏng, theo thứ tự nên kiểm.

<details><summary>Đáp án</summary>

1. **Quyền / phiên bản lọc trước:** đoạn có bị lọc vì vai hay vì hết hiệu lực không (keyword 07). In danh sách đoạn trước và sau lọc.
2. **Vector:** đoạn đó có vector trong **không gian hiện tại** không (đổi model chưa nhúng lại thì lỗi, không phải "không đủ"); cosine của nó xếp hạng mấy.
3. **Ngưỡng biết im:** điểm gộp có dưới ngưỡng không; ngưỡng chọn cho model cũ thì sai với model mới.

Sửa ở tầng thấp nhất đang hỏng, đừng đổi model sinh câu (P10).
</details>

### 5.9 Đọc thêm

- **Trong EAIS:** `intelligence/rag/semantic.go`; `db/migrations/0008_vector_tai_lieu.sql`; `docs/ROADMAP-RAG.md` §6.4 (truy hồi lai; chưa mở khi viết).
- **Trong lò:**
  - tệp hiểu 3 §5.6, §5.8, §12.5;
  - tệp hiểu EAIS §5.2, §9.2;
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` mục 0.5.
- **Ngoài:** tài liệu model nhúng của nhà cung cấp anh định dùng (số chiều, giới hạn độ dài, cờ câu hỏi / tài liệu, điều khoản giữ dữ liệu). Chưa mở khi viết.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| Euclid và cosine cho cùng thứ hạng với model nhúng chuẩn hoá về độ dài 1 | `THEORY` | mở tài liệu model nhúng định dùng (có chuẩn hoá không); đo trên 20 cặp |
| model nhúng thật yếu với con số, phủ định, năm | `THEORY` (tệp hiểu 3 §5.8) | nhúng các cặp ở TN1 bằng model thật, đo cosine (cần khoá bên thứ ba và đồng ý của chủ dự án) |
| đường lai của EAIS chạy đúng như mô tả | `SOURCE_VERIFIED`; 0 pack trong repo bật, chưa có test hồi quy với model thật | một pack ví dụ trong repo bật lai với embedder giả tất định, có test |
| số đoạn của kho tenant thật | `DOC_CLAIM` (tệp hiểu EAIS §9.2) | — |
| ba chương trình thí nghiệm 1–3 | `TEST_VERIFIED` cho các luật có đột biến đỏ trong `lab/cong/dotbien`; các luật soát vòng 4 tìm ra (đột biến sống) đã có test và dòng bảng ngày 09/11 (xem cuối mục này); luật chưa có dòng trong bảng vẫn là `UNKNOWN` | người soát tự nghĩ đột biến mới; luật nào còn sống thì thêm test và dòng `dotbien.tsv` |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw09`: `TestCosineChiaDoDai` (`dotbien:kw09-chia-do-dai`); `TestPhuDinhChiKhoaChan`: ca phủ định vượt ngưỡng (0,9355), chỉ khoá cứng chặn (`dotbien:kw09-cache-phu-dinh`).
- dẫn mã `db/migrations/0008_vector_tai_lieu.sql:12`, `semantic.go:114`, `:171-174`.
- "subllm không có nhúng" ghim `subllm/README.md:361` @`3e467b4`; câu 3 ghi điều kiện pack (`core/pipeline/ask.go:1107-1116`).

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `confirmClaims` mô tả theo mã: gọi mọi route ở `ask.go:212`, trả rỗng ở `:1209-1213`.
- dẫn mã thay chú thích: `platform/pgstore/vector.go:27`, `:44-48`; `semantic.go:114`.
- `kw09/cache`: test từng từ cứng (`dotbien:kw09-cache-chua`, `dotbien:kw09-cache-kg`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw09/doimodel`: test một bên không gian rỗng (`dotbien:kw09-rong-mot-ben`); dẫn mã thay chú thích (`semantic.go:25`, `:137`, `platform/pgstore/vector.go:20`, `:27`, `semantic.go:114`).

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- `kw09/cache`: test tenant trùng tiền tố hay khác hoa thường (`dotbien:kw09-tenant-tien-to`); `kw09/doimodel`: test hai tên không gian cùng độ dài (`dotbien:kw09-ten-khong-gian`).
- nhỏ: dẫn mã thay chú thích (`semantic.go:123-130`, `0008_vector_tai_lieu.sql:12`).

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: ĐẠT):
- nhỏ: câu "S9 không có bộ kiểm phủ định" nay dựa vào việc đọc 8 hàm xuất của `reliability/validation`, không dựa `grep = 0`.
- nhỏ: `kw09/cache` test từ cứng viết hoa (`dotbien:kw09-chu-hoa`).
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): hai mục trúng cùng câu trả lời vẫn trúng; cùng tên không gian mà khác số chiều bị từ chối; vector 0 ở vế đầu ra 0 (`dotbien:kw09-hai-muc-cung`, `dotbien:kw09-cung-ten-khac-chieu`, `dotbien:kw09-vecto-0-dau`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): khoá cứng tách từ bằng dấu cách nên "khối?" giấu chữ "khối" và câu trúng cache sai đơn vị → tách theo chữ và số (`TestDauCauKhongGiauTuCung`, `dotbien:kw09-dau-cau`; mã cũ làm ca này đỏ). Đánh đổi ghi ở TN3: "có … không?" không còn trúng "có …?".
- nên sửa: số một chữ số chưa có ca (đột biến `\d{2,}` sống) → `TestSoMotChuSoTrongKhoa` với câu 13 từ (câu ngắn thì độ giống tự rơi dưới ngưỡng, test không phân biệt được; cổng đột biến bắt lần thử đầu).
- nhỏ: chỗ đọc vector theo không gian tách hai lúc: đồng bộ (`vector.go:20`, `:27`) và truy hồi (`pgstore.go:231` → `vector.go:118-119`).

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- trọng số chữ số 0,1 trong túi từ; vector câu dùng đủ số chiều; nhúng khái niệm đủ 6 chiều (`dotbien:kw09-trong-so-so`, `dotbien:kw09-du-chieu`, `dotbien:kw09-sau-chieu`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: ĐẠT):
- nhỏ: 33.530 là số đoạn người hỏi được xem (vết một câu), không phải cỡ kho.

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): chữ gõ kiểu tổ hợp (NFD) làm "không" tách thành "kho" + "ng", phủ định rơi khỏi khoá cứng → gặp dấu tổ hợp thì trượt cache (thư viện chuẩn không có NFC; EAIS chuẩn hoá NFC ở `rag.go:140-141`); mã cũ làm ca mới đỏ (`TestChuToHopKhongTrungNham`, `dotbien:kw09-to-hop`).
- nhỏ: `semantic.go:34-37` (bỏ dòng `type`).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 09 của `README.md`; thêm AC6 (cache ngữ nghĩa) vào phiếu | — |
| 06/11/2026 | thí nghiệm 3: ngưỡng 0,95 → 0,90, vì test "vẫn trúng câu giống" đỏ (cosine 0,949) | người viết, nhờ test |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): lý do "cosine thay Euclid" lấy tính chất của embedding đồ chơi làm luật chung → tách rõ đồ chơi / model thật (`THEORY`); `semantic.go:40` (comment) → `:123-130` (mã báo lỗi); vector `−0,5` mơ hồ dấu phẩy → cú pháp Go | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: EAIS không lùi về từ khoá (`semantic.go:40-41`, `:137-140`), nêu hai lựa chọn; câu 3: `confirmClaims` chỉ ở route số liệu (`ask.go:1206`), route tri thức chặn ở `ForbidDimensions`; cosine 0,9487 / 0,9355 (đo 09/11). Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: `kw09/cache` có khoá cứng (số, đơn vị, phủ định), ca âm khó và ca hai mục khác câu trả lời; `kw09/doimodel` không gian rỗng là MƠ HỒ; HYBRID vẫn chạy `confirmClaims`; `ForbidDimensions` chạy cùng lượt với `Fidelity`. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | quét đột biến tự sinh trước soát vòng 10: thêm ca biên và dòng bảng (cuối 5.10) | người viết (công cụ `log/cong-cu/tusinh.py`) |
| 10/11/2026 | soát độc lập vòng 10: ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
