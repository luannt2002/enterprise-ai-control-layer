# 09. Embedding: biến cả đoạn chữ thành một vector để đo "gần nghĩa", không đo "đúng"

> **Đọc trước:** `01-LLM.md` (5.2.3 embedding **bên trong** LLM), `02-CONTEXT-WINDOW.md` (5.2.7 chọn đưa gì vào), `07-MULTI-TENANT-AN-NINH.md` (5.2.4 lọc trước khi chấm, 5.2.6 dữ liệu rời máy).
> **Mục tương ứng trong roadmap:** 0.5.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** chưa. **Chỗ chưa chứng minh:** 5.10.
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
| **không cần** subllm: subllm **không có** điểm cuối nhúng (`viet-keyword` mục 5) | — |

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
- nhiều model nhúng **câu hỏi** và **đoạn tài liệu** theo hai cách khác nhau, nên khi gọi phải nói đang nhúng loại nào. EAIS có đúng cờ đó: `query = true` khi nhúng câu hỏi (`intelligence/rag/semantic.go:23` @`f24c0e9`).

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
- con số, chủ thể, phủ định được **kiểm bằng code sau** (S9, keyword 03).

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
1. **"Không gian" = model + số chiều**, và là một phần của **khoá** vector: `(tenant, space, text_hash)` (`db/migrations/0008_vector_tai_lieu.sql:1-5`). Đổi model là không gian khác, nên vector cũ **không bao giờ được lấy ra so**.
2. **Thiếu vector thì lỗi**, không im lặng (`semantic.go:123-130`; dòng `:40` chỉ là comment của trường `Vectors`). Sau khi đổi model mà chưa nhúng lại, truy hồi lai **báo lỗi**, không lặng lẽ trả kết quả sai.

**Nhúng lại tốn gì:**
- gọi model nhúng cho **mọi đoạn** của kho (ca thật: khoảng 33.530 đoạn, tệp hiểu EAIS §9.2, `DOC_CLAIM`);
- thời gian, tiền, và trần tốc độ của bên thứ ba (429, keyword 04).

Khoá có **băm của chữ** nên chữ không đổi giữa các lần nạp thì **không phải nhúng lại** (`0008:3`). Chỉ đổi model mới bắt nhúng lại hết.

#### 5.2.6 Bên thứ ba: dữ liệu rời máy, và hệ phải sống khi nó chết

**Nhúng là gửi dữ liệu ra ngoài** (keyword 07, 5.2.6):
- khi **nạp**: gửi **toàn bộ kho** tài liệu, một lần (và mỗi lần nhúng lại);
- khi **hỏi**: gửi **mọi câu hỏi**.

Bốn câu phải trả lời trước khi bật: gửi gì · tới ai · họ giữ hay huấn luyện không · khách đồng ý chưa. Và **báo trước** chủ dự án.

**Bên thứ ba có thể chết giữa chừng.** Ca thật: hết số dư hai lần trong ba ngày (mục 1). Thiết kế đúng:
- đường **lùi** về tìm theo từ khoá khi bên nhúng lỗi, và **ghi** đã lùi vào vết (keyword 08: không giả thành công);
- **đếm** lỗi của bên nhúng như một chỉ số vận hành (luồng L9);
- không để một bên thứ ba là điểm chết của **mọi** câu hỏi: đường số liệu của EAIS không dùng nhúng.

**Ở lò:** subllm không có điểm cuối nhúng. Lab dùng vector tự chế (thí nghiệm 1–3) để thấy cơ chế mà không gửi gì ra ngoài. Muốn thử model nhúng thật thì cần khoá của bên thứ ba và đồng ý của chủ dự án (5.10).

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
- 5.2.5: đổi model mà không đổi tên không gian thì hệ có thể chạy im lặng sai; EAIS ràng vector theo tên không gian (`intelligence/rag/semantic.go:21-27`).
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
| 7 | "Lọc quyền sau khi lấy top-k theo cosine." | Lọc trước; nếu không thì im sai, hoặc lộ (keyword 07, 5.2.4). EAIS: `0008:4` và `semantic.go:34-35`. |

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

Ba thí nghiệm, đều bằng Go, tất định, không gửi gì ra ngoài.

#### Thí nghiệm 1 (Go): vector khái niệm, và những thứ bị nén mất

- **Mục tiêu:** thấy embedding gom đồng nghĩa về một hướng, và **làm mất** con số, phủ định, năm.
- **Mã:** `lab/kw09/vecto/main.go`.
  - Từ điển 13 cụm từ, mỗi cụm một vector cố định trong 6 chiều khái niệm (minh hoạ): nhiên liệu, máy đào, xe tải, định mức, lượng tiêu thụ, duyệt.
  - Câu = tổng vector các cụm có trong từ điển; cụm dài khớp trước.
  - Thứ không có trong từ điển (số, "không", "năm") bị bỏ.
  - Test: `cosine` của cùng hướng = 1, vuông góc = 0, vector 0 = 0 (không `NaN`); "dầu" ~ "nhiên liệu" = 1.
- **Đoán trước:** 5 cặp câu, cặp nào cosine = 1?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cặp phủ định hay đổi số mà cosine = 1 ⇒ vector nén mất phủ định và số: không dùng một mình cho câu có số.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  cd lab
  GOTOOLCHAIN=local go run ./kw09/vecto
  GOTOOLCHAIN=local go test -count=1 ./kw09/vecto
  ```
- **Vế đỏ:** bỏ dòng `if na == 0 || nb == 0` trong `cosine`. Test phải **đỏ** (ra `NaN`).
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
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): so thẳng hai không gian ra một số "trông hợp lý" mà không lỗi nào báo ⇒ hỏng âm thầm: phải ghi tên không gian và nhúng lại khi đổi model.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw09/doimodel
  GOTOOLCHAIN=local go test -count=1 ./kw09/doimodel
  ```
- **Vế đỏ:** trong `soSanh`, chỉ kiểm số chiều, bỏ kiểm không gian. Test phải **đỏ**: hai model **cùng 16 chiều** lọt qua.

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
  - Hai cách tra: chỉ so độ giống; có khoá (cùng tenant, cùng tập con số).
  - Test: có khoá thì không trúng khi khác năm hay khác tenant, nhưng vẫn trúng câu chỉ thêm "ạ".
- **Đoán trước:** mỗi câu, hai cách tra cho trúng hay không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cache trúng câu khác tenant hay khác số ⇒ khoá cache phải chứa phần cần khớp tuyệt đối.
- **Lưu:** đầu ra thô vào `lab/runs/kw09-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw09/cache
  GOTOOLCHAIN=local go test -count=1 ./kw09/cache
  ```
- **Vế đỏ:** bỏ điều kiện tenant khỏi khoá. Test phải **đỏ**.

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
- **Lúc viết đã vấp một lỗi thật:** ngưỡng 0,95 làm câu thêm "ạ" **không trúng** (cosine 0,949), nên cache vô dụng, và test "vẫn trúng câu giống" đỏ. Hạ xuống 0,90 thì đúng. Bài học: ngưỡng của cache là một **số đo**, phải chọn trên bộ cặp dương **và** cặp âm, không đặt theo cảm giác (keyword 06, 5.2.5).
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| không gian vector, nhúng câu hỏi khác nhúng đoạn (5.2.1, 5.2.5) | `Embedder.Name()` định danh không gian (model + số chiều); `Embed(…, query bool)` | `intelligence/rag/semantic.go:21-27` |
| vì sao cần embedding (5.2.4) | truy hồi lai: lọc tenant, vai, phạm vi, phiên bản **trước**, rồi RRF hạng từ khoá + hạng cosine, xếp lại, biết im theo ngưỡng; luật biết im theo từ "im nhầm khi người hỏi dùng chữ khác tài liệu" | `semantic.go:34-38` |
| thiếu vector thì lỗi (5.2.5) | đoạn ứng viên thiếu vector làm `Retrieve` lỗi | `semantic.go:123-130` |
| cosine chặn vector 0 (5.2.2) | `na == 0 || nb == 0` trả 0 | `semantic.go:85-96` |
| khoá vector, không nhúng lại chữ không đổi (5.2.5) | khoá `(tenant, space, text_hash)`; đổi model là không gian khác; cosine tính trong ứng dụng chỉ trên đoạn được đọc | `db/migrations/0008_vector_tai_lieu.sql:1-5`, bảng `:7-13` |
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
  - câu hỏi xác nhận con số được xử lý bằng luật ở S5 (`confirmClaims`, gọi ở `core/pipeline/ask.go:212`, định nghĩa ở `:1204-1208`; keyword 06);
  - nếu đi vào sinh câu thì S9 kiểm số: câu trả lời nói "đúng, 40 lít" mà đoạn ghi 400 thì `Fidelity` / `BindClaims` báo vi phạm (keyword 03).
- Không bước nào tin "cosine cao là đúng".
</details>

**Câu 4.** Sếp: "đổi sang model nhúng mới rẻ hơn, chạy luôn chiều nay". Kể đúng những việc phải làm và chuyện gì xảy ra ở EAIS nếu quên.

<details><summary>Đáp án</summary>

- Phải **nhúng lại toàn bộ kho** bằng model mới (cả chục nghìn đoạn: tiền, thời gian, trần tốc độ của bên đó), và **chọn lại ngưỡng** "biết im" (điểm của model mới khác: TN2 0,618 / 0,743).
- Báo trước vì là bên thứ ba mới; hỏi khách đồng ý.
- Quên nhúng lại thì ở EAIS: không gian mới không có vector nào, đoạn ứng viên thiếu vector làm `Retrieve` **lỗi** (`semantic.go:123-130`). Hệ báo lỗi chứ không lặng lẽ so nhầm, vì khoá vector có không gian (`0008:1-5`).
</details>

**Câu 5.** Bên nhúng hết số dư lúc 19:00. Bot nên làm gì? Thiết kế nào để chuyện đó không làm chết mọi câu hỏi?

<details><summary>Đáp án</summary>

- Lùi về **tìm theo từ khoá** cho câu tri thức, **ghi** đã lùi vào vết, và báo người vận hành. Không giả là đã dùng truy hồi lai.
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
| ba chương trình thí nghiệm 1–3 | `TEST_VERIFIED` (`go test`, đột biến đỏ) | — |

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 09 của `README.md`; thêm AC6 (cache ngữ nghĩa) vào phiếu | — |
| 06/11/2026 | thí nghiệm 3: ngưỡng 0,95 → 0,90, vì test "vẫn trúng câu giống" đỏ (cosine 0,949) | người viết, nhờ test |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): lý do "cosine thay Euclid" lấy tính chất của embedding đồ chơi làm luật chung → tách rõ đồ chơi / model thật (`THEORY`); `semantic.go:40` (comment) → `:123-130` (mã báo lỗi); vector `−0,5` mơ hồ dấu phẩy → cú pháp Go | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
