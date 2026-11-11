# 10. RAG: tìm đúng đoạn, đúng quyền, đưa vào cửa sổ, rồi kiểm từng ý

> **Đọc trước:** `02-CONTEXT-WINDOW.md` (cửa sổ, chọn ít mà đúng), `03-HALLUCINATION.md` (S9, biết im), `07-MULTI-TENANT-AN-NINH.md` (lọc trước khi chấm), `08-EVAL-VERIFICATION.md` (đo, bộ câu, ca âm), `09-EMBEDDING.md` (vector, đồng nghĩa).
> **Mục tương ứng trong roadmap:** 3.0–3.10.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người đã từng làm bot RAG mà không hiểu vì sao nó trượt,
> **tôi muốn** hiểu từng khâu của RAG, khâu nào hay hỏng, và đo mỗi khâu bằng chỉ số riêng,
> **để** khi bot trả lời sai thì sửa **đúng tầng** (dữ liệu, cắt đoạn, truy hồi, quyền, ngưỡng, kiểm), thay vì đổi model.

**Kịch bản thật** (EAIS, `docs/ROADMAP-RAG.md:571-576` @`f24c0e9`, `DOC_CLAIM`). Đo trên bộ 92 câu soạn độc lập:
- **truy hồi** (đường lai) đưa đoạn đúng vào top-3 ở **83/92** câu;
- nhưng đi **đầu–cuối** chỉ **7/92** câu tới được bước sinh câu (S8);
- phần còn lại bị chặn **trước** RAG: 39 câu bị coi là ngoài phạm vi, 26 câu bị hỏi lại, 19 câu bị từ chối quyền. Ba số cộng ra 84, mà 92 − 7 = 85: còn 1 câu bảng nguồn không xếp vào cột nào (có thể đã tới RAG rồi im trước S8; nguồn không nói; `DOC_CLAIM`, chưa chạy lại).

Kết luận ghi ngay trong tài liệu đó: *"Tầng sai đầu tiên của luồng trọn là ROUTER (S4/S5), không phải truy hồi hay model."* Đính chính ngày 24/10 (`docs/ROADMAP-RAG.md:582-585`) còn tách thêm: một phần câu bị chặn chỉ vì **cấu hình vai** của pack thiếu quyền đọc tài liệu.

Sau keyword này anh nói được:
- vì sao chỉ đo câu trả lời cuối thì **không** thấy chuyện này;
- RAG thật ra là **phần mềm tìm kiếm** nhiều hơn là AI;
- agentic RAG thêm gì, và vì sao EAIS **chưa** mở nó.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 02, 03, 07, 08, 09 | AC của các tệp đó đã tích trong `lab/SO.md` |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw10/... ./kw03/...` |
| subllm sống (cho thí nghiệm 4) | `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | một câu hỏi tới bot | được hỏi "có cần RAG không" | nói khi nào **không** cần: số đã phát sinh có trong database thì dùng SQL; kho nhỏ thì đưa thẳng vào cửa sổ, tới một điểm hoà vốn | 5.2.2, câu 1 |
| AC2 | tờ giấy trắng | vẽ đường RAG | đủ: nạp → cắt → chỉ mục → truy hồi → **lọc quyền và phiên bản trước** → chấm, gộp → biết im → gói ngữ cảnh → sinh → **kiểm từng ý** | 5.1, 5.2.1, câu 2 |
| AC3 | hai danh sách xếp hạng (từ khoá, vector) | gộp | tự tính **RRF**; nói vì sao không cộng thẳng điểm thô | 5.2.5, TN1, câu 3 |
| AC4 | câu hỏi không có đáp án trong kho | thiết kế | **biết im**: luật chủ đề hoặc ngưỡng điểm, chọn bằng đo; nói cái giá của im sai và của bịa | 5.2.6, TN3, câu 4 |
| AC5 | câu trả lời có trích dẫn | kiểm | **mỗi ý có đoạn đỡ**; mã đoạn phải có thật **và** số trong ý phải nằm trong **đúng** đoạn được dẫn; nói được EAIS hôm nay chưa kiểm theo từng ý (5.2.7) | 5.2.7, TN4, câu 5 |
| AC6 | bot trả lời sai | chẩn đoán | tách **3 tầng lỗi** (không tìm thấy · tìm thấy mà không lọt vào ngữ cảnh · có trong ngữ cảnh mà sai), mỗi tầng một chỉ số (Recall@n, Recall@k…); sửa tầng thấp nhất đang hỏng | 5.2.8, 5.2.9, TN2, TN3, câu 6 |
| AC7 | đề xuất "làm agentic RAG" | đánh giá | nói agentic RAG là gì, nó khác RAG thuần ở đâu, khi nào đáng (câu nhiều bước, thắng đường đơn giản trên cùng bộ câu), và cổng RAG-8 của EAIS | 5.2.10, câu 7 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–3; `go test ./kw10/...` xanh; đã thử đột biến cho từng chương trình và thấy đỏ.
- [ ] Thí nghiệm 4: chạy, ghi nhãn **SMOKE**, đếm số ý bị bắt và lý do.
- [ ] Đã trả lời 7 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC7.
- [ ] Bài lab L6.1 và L6.2 (`lab/04-ROADMAP-LAB.md`) ĐẠT. L7.1 làm ở chặng 4, sau keyword 12.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** hiểu RAG như một **năng lực có đo**, không phải "nhét tài liệu vào prompt". Đủ để dựng, đo theo tầng, sửa đúng tầng, và quyết có lên agentic hay chưa.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 3.0–3.10 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:230-277`): 5.2.2–5.2.10.
  - RAG là gì; khi nào không cần;
  - nạp và cắt đoạn;
  - tìm theo từ khoá; tìm theo vector, gộp RRF, xếp lại;
  - lọc trước; biết im;
  - gói ngữ cảnh, trả lời có bằng chứng từng ý;
  - đo theo tầng; retrieval engineering;
  - agentic RAG.
- **Không gồm:**
  - GraphRAG, RAG trên ảnh (nằm trong RAG-8, cổng đóng);
  - xếp lại nâng cao (bài L6.3, cổng đóng);
  - chỉ mục vector xấp xỉ.

### 5.1 Diagram (workflow)

**Một câu:** RAG là một **đường tìm kiếm** có quyền, có ngưỡng im, đặt **trước** một lần gọi model, và một **bước kiểm** đặt **sau** nó. Model chỉ là một khâu trong mười.

```text
 NẠP (một lần, luồng d)                         HỎI (mỗi lượt, luồng b)
 tài liệu ─► trích chữ ─► CẮT ĐOẠN ─► nhãn        câu hỏi ─► S0–S5 (luật, quyền: keyword 06, 07)
           (PDF, bảng)   (giữ bảng   (tenant,                       │ đường TRI THỨC
                          cùng tiêu  vai, phiên bản)                 ▼
                          đề, keyword 09 nhúng)          S6 ┌─ LỌC tenant + vai TRƯỚC (phiên bản: 5.2.6) ───┐
                                │                            │  từ khoá (tổng IDF) ┐                        │
                                ▼                            │  vector (cosine)    ├─ RRF ─► xếp lại nhóm đầu │
                         chỉ mục từ khoá + vector ──────────►│                     ┘                        │
                                                             │  BIẾT IM: luật chủ đề / ngưỡng điểm          │
                                                             └──────────────┬───────────────────────────────┘
                                                                  S7 gói: ≤ 3 đoạn, chỉ đoạn mang đủ điều câu hỏi đòi
                                                                            ▼
                                                                  S8 model viết câu = ĐỀ XUẤT, mỗi ý kèm mã đoạn
                                                                            ▼
                                                                  S9 KIỂM: mã có thật · số có trong bằng chứng (EAIS) · đúng đoạn được dẫn (TN4; EAIS chưa)
                                                                         · chủ thể · lượng nghiệp vụ (keyword 03)
                                                                            ▼
                                                                  S10 giao, hoặc "không đủ bằng chứng"
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 RAG là gì: phần lớn là phần mềm tìm kiếm

**Cơ chế.** Model không biết tài liệu riêng của công ty, vì trọng số đã đóng băng (keyword 01). RAG (Retrieval-Augmented Generation) gồm ba việc:
1. **tìm** vài đoạn đúng trong kho của tenant;
2. **đặt** chúng vào cửa sổ của model (keyword 02);
3. bảo model trả lời **dựa trên đúng các đoạn đó**, rồi **kiểm** câu trả lời.

**Phần lớn là phần mềm thường.** `docs/ROADMAP-RAG.md` §5 của EAIS kê các việc của RAG. Bảng đếm ở `docs/ROADMAP-RAG.md:239-247` @`f24c0e9` (`DOC_CLAIM`: bảng phân vai của một tài liệu) có 19 việc: 9 việc là phần mềm thường, 3 việc dùng model nhỏ, chỉ 1 việc **bắt buộc** dùng LLM (viết câu trả lời), 5 việc dùng LLM **tuỳ chọn**, 1 việc là LLM chấm khi đo.

**Hệ quả.** Bot RAG trả lời sai thì **thường** không phải lỗi của model viết câu. Thử nghĩ bot RAG cũ của anh: trích chữ PDF, cắt đoạn, tìm kiếm, lọc quyền, ngưỡng im, kiểm đầu ra. Đó là mười chỗ để hỏng **trước khi** tới model (`nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E kể mười lỗi thật của một bot RAG cũ).

**EAIS** `CLAUDE.md` §12: RAG là một **capability**, không phải EAIS. Nó lo nạp, cắt, nhúng, chỉ mục, truy hồi, trích dẫn. Nó **không** sở hữu định tuyến, quyền của tenant, nguồn sự thật, giao dịch, hay phép tính chính xác. Phần lõi chỉ cần biết hợp đồng `Retrieve(...) → []Evidence`.

#### 5.2.2 Khi nào KHÔNG cần RAG

**Ba trường hợp:**

| Câu hỏi | Dùng gì | Vì sao không RAG |
|---|---|---|
| **số đã phát sinh** ("hôm qua máy 05 đổ bao nhiêu lít") | **SQL** trên sổ giao dịch (luồng a, 0 lời gọi model) | tài liệu không phải nguồn của số liệu nghiệp vụ (keyword 03, 5.2.8) |
| kho **nhỏ** (vài chục trang) | đưa **thẳng** cả kho vào cửa sổ, kèm cache tiền tố (keyword 02, 5.2.6) | rẻ và đơn giản hơn dựng cả đường tìm kiếm, **tới một điểm hoà vốn** |
| câu hỏi **ngoài phạm vi** | router từ chối hoặc hỏi lại (keyword 06) | không có gì để tìm |

**Điểm hoà vốn** (khung tính, keyword 11):
- đưa thẳng tốn **(token cả kho) × (giá đọc cache) × (số câu hỏi)**;
- RAG tốn tiền dựng, nạp, nhúng, cộng mỗi câu chỉ gửi vài đoạn;
- kho càng lớn và càng nhiều câu hỏi thì RAG càng thắng. Nhưng kho vượt cửa sổ thì đưa thẳng **không làm được nữa**.

Số cụ thể phụ thuộc giá và kho của anh: **chưa đo**.

#### 5.2.3 Nạp và cắt đoạn: garbage in, garbage out

**Cơ chế.** Trước khi tìm được, tài liệu phải:
1. **trích chữ**: PDF, bảng, ảnh chụp (khâu hay hỏng nhất với tài liệu thật);
2. **cắt** thành đoạn đủ nhỏ để vừa cửa sổ, đủ trọn để một đoạn **tự đứng** được;
3. **gắn nhãn**: tenant, vai được đọc, mã tài liệu, **phiên bản và ngày hiệu lực**.

🎙 QIT: "garbage in garbage out" (`qit/02:10`).

**Cắt sai thì không bước nào sau đó cứu được.** Thí nghiệm 2:
- **cắt cố định 80 ký tự:** đoạn trúng tìm kiếm có dòng "máy đào | 400" và tiêu đề cột "Lít tối đa mỗi lần đổ", nhưng **mất** "QT-01" và "hiệu lực 2026", vì hai thứ đó nằm ở đoạn trước;
- **cắt theo mục:** đoạn có đủ cả bốn.

Hậu quả của đoạn thiếu: model trả lời đúng ý mà **không nói được** là theo văn bản nào, bản năm nào. (Riêng ý mang **lượng lít** lấy từ tài liệu thì EAIS còn chặn hẳn ở S9, `ForbidDimensions`, `reliability/validation/knowledge.go:329-348`: keyword 03, 5.2.8. Bài cắt đoạn vẫn đúng cho mọi dữ kiện khác: ai duyệt, hiệu lực từ năm nào.) S9 cũng không ràng được câu trả lời vào một phiên bản.

**Luật cắt (`THEORY`):**
- cắt theo **cấu trúc** (mục, tiêu đề, bảng) trước, theo độ dài sau;
- **giữ bảng cùng dòng tiêu đề** của nó; bảng dài thì lặp tiêu đề ở mỗi đoạn;
- mỗi đoạn mang **mã tài liệu và phiên bản**, để trích dẫn và lọc hiệu lực được.

Chấm cắt đoạn ở mức **chữ**: đoạn trúng có chứa trọn bằng chứng vàng không. Chấm ở mức tài liệu thì che mất lỗi cắt (bài của Chroma, tệp hiểu 3 §12.5, `[TÓM]`).

#### 5.2.4 Tìm theo từ khoá: rẻ, chính xác với mã và số

**Cơ chế.** Đoạn chứa nhiều từ của câu hỏi thì điểm cao. Từ **hiếm** trong kho (IDF cao) đáng nhiều điểm hơn từ có ở mọi nơi.
- **IDF** của từ t: log(1 + số đoạn / số đoạn có t).
- **BM25** là công thức chuẩn hơn: tính thêm số lần từ xuất hiện trong đoạn và độ dài đoạn.

**EAIS chấm bằng tổng IDF, không phải BM25** (`intelligence/rag/rag.go:1083-1091` @`f24c0e9`). Và IDF chỉ tính trên đoạn người hỏi **được thấy** (keyword 07, 5.2.4).

**Giỏi:** mã máy "EX-03", số hiệu "QT-01", điều khoản "Điều 11". Model nhúng thường làm nhoè các thứ này (keyword 09, 5.2.3).
**Kém:** đồng nghĩa ("nhiên liệu" so với "dầu"), cách hỏi khẩu ngữ.

#### 5.2.5 Tìm theo vector, gộp bằng RRF, xếp lại

**Vector** bù đúng chỗ từ khoá kém: đồng nghĩa (keyword 09, 5.2.4).

**Gộp hai danh sách: vì sao không cộng điểm thô.** Hai thang khác nhau:
- tổng IDF: vài đơn vị (7,8; 6,1…);
- cosine: 0 tới 1.

Cộng thẳng thì thang lớn **lấn át**. Thí nghiệm 1:
- QT-02 đứng **đầu** bên vector (0,91) nhưng thứ 4 bên từ khoá. Cộng thô, nó chỉ đứng thứ 3;
- QT-07 có cosine chỉ 0,40 mà vẫn đứng trên QT-02, vì điểm từ khoá lớn.

Tức là "lai" mà thật ra chỉ còn **từ khoá**.

**RRF** (Reciprocal Rank Fusion) gộp theo **hạng**, bỏ qua thang điểm:

```text
RRF(đoạn) = Σ  1 / (k + hạng của đoạn trong danh sách i),   k = 60, hạng tính từ 1
         qua mọi danh sách
```

- Đoạn có mặt **ở cả hai** danh sách được cộng hai lần, nên lên trên.
- Hằng k = 60 làm điểm giữa các hạng đầu chênh nhau ít, nên một danh sách không quyết hết.
- EAIS dùng đúng công thức này: `rrfK = 60` (`intelligence/rag/semantic.go:51-52`), cộng `1 / (rrfK + r + 1)` với r tính từ 0 (`:174`, `:179`).

**Xếp lại (rerank).** Một model chấm lại **nhóm đầu** (vài chục đoạn) theo cặp (câu hỏi, đoạn): chậm hơn nhưng chính xác hơn. EAIS có interface `Reranker` (`semantic.go:29-32`), bật theo pack. Đo trước, mở sau: rerank là cổng năng lực (`CLAUDE.md` §19: "mở khi retrieval eval chứng minh candidate retrieval tốt nhưng ranking chưa đủ").

**Hệ quả.** Thang của RRF rất nhỏ (cỡ 0,03). **Không dùng chung một ngưỡng** cho điểm RRF và điểm từ khoá. Mỗi đường có ngưỡng riêng, chọn bằng đo.

#### 5.2.6 Lọc trước; biết im

**Lọc trước** (keyword 07, 5.2.4): tenant, vai, **phiên bản còn hiệu lực** nên bị lọc **trước** khi chấm. EAIS lọc **quyền** (tenant, vai, phạm vi) trước khi chấm: `visible` ở `rag.go:777`, và df / IDF chỉ đếm trên đoạn được thấy (`rag.go:789-797`). **Phiên bản** thì khác theo đường: đường từ khoá chấm điểm trước rồi mới xét bản còn làm căn cứ được (`servable`, `rag.go:876-881`), nên df còn đếm cả bản cũ; đường lai lọc **tập ứng viên** theo phiên bản trước khi xếp (`semantic.go:114`), nhưng điểm từ khoá của nó vẫn dùng đúng df đó (`idfScore(c, q, df, seen)` ở `semantic.go:115`), nên IDF ở cả hai đường đều đếm cả bản cũ.

**Biết im.** Câu hỏi không có đáp án trong kho thì truy hồi **vẫn** trả về top-k: luôn có ba đoạn "gần nhất". Phải có một luật để nói "**không có**". EAIS có hai lớp (`SOURCE_VERIFIED` @`f24c0e9`):
1. **Ngưỡng điểm** `MinScore`: dưới ngưỡng thì coi như không có đoạn nào trả lời được (`rag.go:89-90`; mặc định 2,0 ở `:652`; lọc ở `:877`).
2. **Luật chủ đề** (`rag.go:853-858`; áp cho đường từ khoá và đường lai chưa đặt ngưỡng điểm, đường lai có `MinScore > 0` rẽ đi trước đó ở `rag.go:818-820`): nếu từ **nửa** số từ nội dung của chủ đề trở lên **không có** trong tài liệu nào người hỏi thấy, thì không đoạn nào là bằng chứng, **dù một chữ trùng hợp vượt ngưỡng**. Ví dụ ghi trong mã: chữ "tục" trong "liên tục". Nếu không có luật này, câu trả lời sẽ chép nguyên văn một đoạn lạc đề và **qua được bước kiểm**.

**Chi tiết đáng học** trong luật chủ đề:
- từ **chung** (có ở mọi tài liệu, như "quy trình" trong tiêu đề mọi quy trình) không tính, vì nó không nói kho bàn về chủ đề nào;
- chọn "mọi" chứ không "quá nửa" tài liệu, vì "quá nửa" làm câu hỏi khẩu ngữ bị **im oan**. Theo chú thích của mã (`intelligence/rag/rag.go:827-828`, `DOC_CLAIM`, lò chưa đo lại), điều này đo trên bộ S7 phát triển.

**Đường lai** thay luật đó bằng **ngưỡng điểm** khi ngưỡng được đặt (`intelligence/rag/rag.go:818-820`, `semantic.go:206-211`).

**Cái giá của hai chiều sai** (thí nghiệm 3):
- **bịa:** câu không có đáp án mà vẫn trả lời (ca 6, trả "300 lít" cho máy phát điện không có trong kho);
- **im sai:** đoạn đúng đã trong ngữ cảnh mà hệ nói "không có" (ca 7).

Ngưỡng ba vùng của keyword 06 áp nguyên ở đây. Ngưỡng **chọn trên bộ phát triển, kiểm trên bộ giữ riêng**, với cả câu có đáp án lẫn câu không có. Đường lai của EAIS với động cơ thật: **0/14** câu không có đáp án nhận được đoạn, so với 7/14 của đường chỉ từ khoá (`ROADMAP-RAG.md:555`, `DOC_CLAIM`, đo 23/10).

#### 5.2.7 Gói ngữ cảnh và trả lời có bằng chứng từng ý

**Gói (S7).** Ít mà đúng (keyword 02):
- EAIS đưa **tối đa 3 đoạn** (`core/pipeline/ask.go:40-41`, `knowledgeK = 3`);
- **bỏ** đoạn cùng chủ đề mà **không mang đủ điều câu hỏi đòi**, ví dụ câu đòi kỳ "một năm" mà đoạn không có (`ask.go:757-780`).

**Sinh (S8).** Model viết câu trả lời, đó là **đề xuất** (`ask.go:792`). Lời dặn: mỗi ý kèm **mã đoạn** đỡ nó; không có đoạn đỡ thì nói "không đủ bằng chứng".

**Kiểm (S9), từng ý:**
1. **mã đoạn có thật** trong ngữ cảnh đã đưa (model không được tự thêm nguồn: `Bound`, keyword 03);
2. **số trong ý nằm trong đúng đoạn được dẫn**, không chỉ "có ở đâu đó". Đây là việc **nên** làm, và TN4 làm được. EAIS @`f24c0e9` **chưa** làm cho câu trả lời tài liệu: `Fidelity` chỉ đòi số có ở **bất kỳ** đoạn nào trong ngữ cảnh (`core/pipeline/ask.go:834`); gateway model trả **một** claim cho cả câu (`intelligence/models/chat.go:98`, `intelligence/models/messages.go:222`); `BindClaims` chỉ chạy ở route số liệu (`ask.go:661`) và bỏ qua claim trích tài liệu (`reliability/validation/binding.go:86`). Ở EAIS, lượng thuộc **chiều đo của chỉ số pack** lấy từ tài liệu bị `ForbidDimensions` chặn (`ask.go:835`, chạy cùng lượt với `Fidelity`; chiều lấy từ đơn vị các chỉ số, `ask.go:1107-1116`; pack construction chỉ có chỉ số đơn vị L nên chỉ thể tích bị chặn). Lượng chiều khác ("24 giờ", "2 ngày") và số không đơn vị thì chỉ được kiểm "có ở đâu đó" (test của EAIS giữ điều này: `TestLuongTaiLieuSoKhongPhaiLuongVanQua`, `reliability/validation/knowledge_dang_viet_test.go:96`);
3. chủ thể, phủ định, lượng nghiệp vụ (keyword 03).

**Có trích dẫn ≠ trích dẫn đỡ được câu.** Thí nghiệm 4 (chạy khô) tách **riêng lớp kiểm trích dẫn** để thấy nó bắt gì. Trong EAIS, ý nào mang lượng lít lấy từ tài liệu đã bị chặn **trước** lớp này (`ForbidDimensions`); thí nghiệm dùng số lít chỉ vì số dễ thấy:
- ý "máy 05 đổ 410 lít, vượt định mức [QT-01#2]" dẫn một mã **có thật**, nhưng 410 **không** nằm trong QT-01#2, nên bị bắt;
- ý dẫn [QT-09#1] là **mã bịa**, cũng bị bắt.

Theo ALCE (tệp hiểu 3 §12.6, `[TÓM]`), model tốt nhất trên một bộ chuẩn vẫn thiếu hỗ trợ trích dẫn đầy đủ khoảng một nửa số lần.

#### 5.2.8 Đo RAG theo tầng

**Ba tầng lỗi, mỗi tầng một chỉ số, mỗi tầng một cách sửa:**

| Tầng | Nghĩa | Chỉ số | Sửa ở |
|---|---|---|---|
| **1. không tìm thấy** | đoạn đúng không có trong n ứng viên | **Recall@n** | cắt đoạn, chỉ mục, từ đồng nghĩa, vector |
| **2. tìm thấy, không lọt vào ngữ cảnh** | có trong n ứng viên nhưng hạng > k | **Recall@k** (k = số đoạn được đưa) | xếp hạng, RRF, rerank, k, đóng gói |
| **3. có trong ngữ cảnh mà trả lời sai** | đoạn đúng đã đưa, model vẫn sai | độ đúng câu trả lời, trích dẫn đỡ được | lời dặn, thứ tự đoạn, mồi nhử, kiểm S9 |
| *câu không có đáp án* | biết im / bịa | tỉ lệ bịa ở ca âm | ngưỡng, luật chủ đề |
| *câu có đáp án mà hệ im* | im sai | tỉ lệ im oan | ngưỡng |

**Recall@k** = số câu có đoạn đúng trong top-k / số câu **có** đáp án. **MRR** (mean reciprocal rank) = trung bình 1 / hạng của đoạn đúng đầu tiên: phạt đoạn đúng nằm thấp.

Thí nghiệm 3 xếp 8 lượt, mỗi lượt vào đúng một trong 7 ô của `phanLoai` (bảng trên gom thành 5 tầng): Recall@5 = 5/6, Recall@2 = 4/6.

**Đo đầu–cuối riêng với đo tầng.** Kịch bản ở mục 1 là ví dụ đắt nhất:
- truy hồi đo riêng: 83/92 (tốt);
- đầu–cuối: 7/92 (rất tệ).

Chỉ đo đầu–cuối thì tưởng RAG hỏng. Chỉ đo truy hồi thì tưởng hệ tốt. **Phải đo cả hai**, và đo cả các tầng **trước** RAG (router, quyền).

**Bẫy "đoạn vàng":** nếu bộ đo đưa **thẳng** đoạn đúng cho model rồi chấm câu trả lời, thì đó là đo một hệ **không tồn tại**, vì đã bỏ qua khâu tìm. Chỉ dùng cách đó để tách tầng 3, và phải ghi rõ.

**Bộ câu phải có** (tệp hiểu 3 §5.6): câu nhiều bước, câu **không có đáp án**, **nguồn mâu thuẫn**, **bản cũ** (hết hiệu lực), văn bản **đối kháng** (có câu ra lệnh, keyword 07).

#### 5.2.9 Retrieval engineering: sửa đúng tầng, có nhánh nền

**Cơ chế.** Làm 5.2.3–5.2.8 như kỹ thuật phần mềm:
- mỗi khâu có **test** và **số đo** riêng;
- mỗi thay đổi đo bằng A/B **trên cùng bộ câu**, có **nhánh nền** đơn giản nhất (keyword 08, 5.2.5);
- báo cả số câu **cứu được** lẫn số câu **làm hỏng** (so theo tên từng câu).

**Sửa tầng thấp nhất đang hỏng:**
- tầng 1 hỏng thì đừng chỉnh lời dặn;
- tầng 2 hỏng thì đừng đổi model sinh câu;
- **và trước tất cả, đo các tầng trước RAG.** Ở EAIS, tầng hỏng đầu tiên là router và cấu hình vai (mục 1).

**Một ví dụ kỹ thuật có số** (Contextual Retrieval, tệp hiểu 3 §12.5, `[TÓM]`, chưa mở bài gốc):
- trước khi chỉ mục, cho LLM viết 50–100 token ngữ cảnh cho **từng** đoạn ("đoạn này thuộc tài liệu nào, nói về gì"), ghép vào đoạn;
- tỉ lệ trượt top-20 giảm khoảng 49 %, thêm rerank thì khoảng 67 %;
- cái giá: một lời gọi LLM mỗi đoạn lúc nạp.

Đáng thử **khi** tầng 1 đã đo là nút thắt, với A/B có nhánh nền.

#### 5.2.10 Agentic RAG: khi model tự quyết tìm gì, tìm mấy lần

**Định nghĩa.**
- **RAG thuần** là một đường **cố định**: tìm một lần, đưa đoạn vào, viết.
- **Agentic RAG** đặt một **vòng agent** (keyword 12) lên trên. Model **đề xuất**: có cần tìm không, tìm gì, mở đoạn nào, tìm lại, gọi tool khác (tính toán, SQL chỉ đọc). Code kiểm và chạy từng đề xuất.

**Bài tổng quan anh gửi:** Singh và cộng sự, "Agentic Retrieval-Augmented Generation: A Survey on Agentic RAG", arXiv 2501.09136. Bản đầu 15/01/2025, bản hiện tại v4 (01/04/2026). **Mới mở trang tóm tắt**, ngày 06/11/2026.
- Phân loại hệ agentic RAG theo **4 chiều**: số agent · cấu trúc điều khiển · mức tự chủ · cách biểu diễn tri thức.
- Gọi tên **4 mẫu thiết kế**: tự soát lại (reflection), lập kế hoạch (planning), dùng tool, nhiều agent phối hợp.
- Lý do bài nêu: RAG thuần đi theo luồng cố định, nên **yếu ở câu nhiều bước**.

**Bảy giai đoạn từ RAG thuần tới agentic** (tệp hiểu 3 §5.6, `THEORY`):
1. từ khoá;
2. vector;
3. tìm rồi viết;
4. lai + rerank + lọc metadata;
5. nhiều câu hỏi con, đoạn cha – con, đồ thị;
6. **agentic**: model tự quyết tìm / mở theo chỗ thiếu bằng chứng;
7. **có quản trị**: quyền, nguồn gốc, độ trung thực trích dẫn, định tuyến chi phí.

**Khi nào đáng** (bản tổng hợp nghiên cứu ngày 05/11, `~/application/notes/eais/z-luannt-eais-agentic-rag-C-tong-hop-0511.md` §0, §2; `DOC_CLAIM` qua 59 nguồn mà agent nghiên cứu ghi là đã mở):
- thắng rõ ở **câu nhiều bước**: so sánh, nối nhiều tài liệu;
- câu đơn giản: **không** thêm đúng, chỉ thêm bước;
- tốn khoảng **2,7–3,9×** token vào, trễ khoảng 1,5×;
- model chỉ dùng prompt, tự quyết "có cần tìm không", **có thể thua** RAG thường ở miền rộng;
- nặng thêm rủi ro: chữ trong đoạn tìm được có thể **điều khiển vòng** (keyword 07, 5.2.7).
- một harness đặt **trên** search doanh nghiệp sẵn có cho model ba tool, trong đó `find` là **tìm tất định trong tài liệu đã mở**: vòng agentic tốt vẫn đứng trên công cụ tất định, model chỉ quyết mở gì, tìm gì (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:479-480`, tệp hiểu 3 §12.1; `DOC_CLAIM`, bản tóm, chưa mở bài gốc).

**EAIS** (`SOURCE_VERIFIED` @`f24c0e9`):
- agentic nằm ở nấc **RAG-8**. Cổng vào: "có ca nghiệp vụ mà RAG-0…RAG-6 không giải được, kèm số đo" (`docs/ROADMAP-RAG.md:534-540`). **Chưa mở**.
- Route `AGENT` có khai nhưng **chưa nối** vào luồng hỏi (`ask.go:321`).

**Đề xuất tích hợp theo nấc** (bản tổng hợp C §4, `ĐỀ XUẤT`, chưa đo). RAG thuần vẫn là đường mặc định và đường lùi:
1. nấc 0: dùng đồ có sẵn (tách câu nhiều ý, giữ bảng) và **sửa S4/S5**, tầng sai đầu tiên đã đo;
2. nấc 1: router theo loại câu;
3. nấc 2: vòng sửa **có trần do code điều khiển** (chấm đoạn tất định → viết lại câu → tìm lại ≤ N lần);
4. nấc 3: vòng agent có trần (RAG-8), chỉ khi nấc 1–2 đã đo và thua.

**QIT dùng chữ "agentic RAG" theo nghĩa hẹp hơn** (tệp hiểu 3 §2, 🎬): một **model nhỏ chạy tại máy** viết câu SQL, đưa con số cho model chính trả lời. Đó gần với "router + tool tất định" (keyword 06, 05) hơn là một vòng agent.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: kho nhỏ, ổn định, ít người hỏi thì đưa thẳng vào ngữ cảnh rẻ và đúng hơn dựng bước tìm.
- 5.2.4: tìm theo từ khoá yếu với đồng nghĩa, lỗi chính tả; mạnh với mã và số.
- 5.2.5: k = 60 của RRF là quy ước; danh sách rất ngắn thì khác biệt hạng nhỏ.
- 5.2.8: đo theo tầng cần tập có đáp án vàng; không có thì chỉ đo được ống dẫn, chưa đo được chất lượng.
- 5.2.10: agentic RAG đáng xét khi câu nhiều bước; EAIS chưa đạt cổng RAG-8 (`docs/ROADMAP-RAG.md:534-540`).

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "RAG là nhét tài liệu vào prompt." | RAG là đường tìm kiếm có quyền, ngưỡng im, rồi kiểm từng ý; model chỉ là một khâu (5.2.1). |
| 2 | "Hỏi số liệu cũng dùng RAG cho tiện." | Số đã phát sinh lấy từ sổ giao dịch bằng SQL; tài liệu không phải nguồn của số (5.2.2). |
| 3 | "Bot sai thì đổi model mạnh hơn." | Đo theo tầng; ở EAIS tầng hỏng đầu tiên là router và cấu hình vai, không phải model (mục 1, 5.2.9). |
| 4 | "Cắt đoạn 500 ký tự là xong." | Cắt mất tiêu đề bảng, mã văn bản, năm hiệu lực thì không bước nào cứu được (TN2). |
| 5 | "Lai = cộng điểm từ khoá với cosine." | Hai thang khác nhau; cộng thô thì thang lớn lấn át. Gộp theo hạng (RRF) (TN1). |
| 6 | "Luôn có top-3 thì luôn có câu trả lời." | Phải biết im: ngưỡng điểm, luật chủ đề, chọn bằng đo cả hai chiều bịa và im sai (5.2.6). |
| 7 | "Có trích dẫn là có căn cứ." | Mã có thật chưa đủ; số phải nằm trong đúng đoạn được dẫn (TN4). EAIS hôm nay chưa kiểm điều này cho câu trả lời tài liệu (5.2.7). |
| 8 | "Agentic RAG tốt hơn RAG." | Chỉ thắng ở câu nhiều bước, đắt gấp mấy lần, có thể thua ở câu đơn; EAIS chưa đủ điều kiện mở (5.2.10). |
| 9 | "Đo bằng cách đưa đoạn đúng cho model rồi chấm." | Đó là đo một hệ không tồn tại; bỏ qua khâu tìm (5.2.8). |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **02:** chọn ít mà đúng, `knowledgeK = 3`, mồi nhử.
  - **03:** S9, biết im, số nào được lấy từ tài liệu (định mức bị chặn ở EAIS hiện tại).
  - **06:** router chặn trước RAG; ngưỡng ba vùng dùng lại cho biết im.
  - **07:** lọc quyền và phiên bản **trước** khi chấm; chữ trong đoạn là dữ liệu.
  - **08:** bộ câu có ca âm, đo theo tên, Recall, pass^k.
  - **09:** vector cho đồng nghĩa; đổi model nhúng phải nhúng lại.
- **Sau:**
  - **11:** điểm hoà vốn đưa thẳng so với RAG; giá nhúng, rerank, agentic.
  - **12:** vòng agent là nền của agentic RAG; bài L7.1 (agentic RAG đấu pipeline).
  - **15:** RAG là một ContextSource trong cả hệ EAIS.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Bốn thí nghiệm. 1–3 chạy bằng Go, tất định. Thí nghiệm 4 gọi model.

#### Thí nghiệm 1 (Go): gộp từ khoá và vector bằng RRF

- **Mục tiêu:** tự tính RRF, và thấy cộng thẳng điểm thô hỏng ra sao.
- **Mã:** `lab/kw10/rrf/main.go`.
  - Hai danh sách 4 đoạn: điểm tổng IDF (thang vài đơn vị) và cosine (0–1). Số minh hoạ.
  - Gộp bằng RRF (k = 60, hạng từ 1) và bằng cộng thô.
  - Test: hạng 1 được đúng 1/61; QT-02 (có ở cả hai danh sách) phải đứng trên đoạn chỉ có ở một danh sách; và một ca **dựng riêng** để cộng thô thua: đoạn A có điểm từ khoá 9,0 nhưng chỉ ở một danh sách, cộng thô xếp A đầu, RRF xếp B (có ở cả hai) đầu. Ca thứ hai mới thật sự đo "không bị thang điểm lấn": với dữ liệu chính, cộng thô cũng xếp QT-02 trên SO-11.
- **Đoán trước:** QT-02 đứng thứ mấy ở mỗi cách?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): QT-02 đứng cao hơn khi gộp RRF so với khi cộng thẳng điểm thô ⇒ gộp theo hạng thắng gộp theo điểm thô ở đây (điểm thô của hai danh sách khác thang); đứng bằng hay thấp hơn ⇒ ghi hạng của nó ở cả hai cách và ở từng danh sách, đọc lại công thức RRF.
- **Lưu:** đầu ra thô vào `lab/runs/kw10-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw10/rrf | tee runs/kw10-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw10/rrf | tee -a runs/kw10-tn1.txt
  ```
- **Vế đỏ:** trong `rrf`, đổi `1 / float64(rrfK+r+1)` thành `x.diem` (cộng thô). Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw10-rrf`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
hạng  RRF (theo hạng)         cộng thẳng điểm thô
1.    QT-01  0.03252          QT-01  8.68
2.    QT-02  0.03202          QT-07  6.50
3.    QT-07  0.03175          QT-02  3.31
4.    HD-05  0.01587          SO-11  3.20
5.    SO-11  0.01587          HD-05  0.85
```

Lúc viết, đột biến "cộng điểm thô" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- **RRF:** QT-01 (đầu bên từ khoá, thứ 2 bên vector) đứng đầu. QT-02 (đầu bên vector, thứ 4 bên từ khoá) đứng thứ 2. Đoạn có mặt ở cả hai danh sách được cộng hai lần.
- **Cộng thô:** QT-07 lên thứ 2 nhờ điểm từ khoá 6,1, dù cosine chỉ 0,40. Kết quả gần như **chính là** danh sách từ khoá: vector gần như không có tiếng nói.
- Tính tay một dòng: QT-01 = 1/61 + 1/62 = 0,03252 (tính bằng công thức).
- HD-05 và SO-11 bằng điểm nhau (mỗi cái chỉ ở một danh sách, hạng 3): thứ tự giữa hai đoạn hoà điểm được chốt theo mã để đầu ra tất định. EAIS cũng làm vậy, vì cộng số thực theo thứ tự khác nhau có thể lệch bit cuối (keyword 01).
</details>

#### Thí nghiệm 2 (Go): cắt đoạn theo độ dài đấu với cắt theo mục

- **Mục tiêu:** thấy đoạn trúng tìm kiếm có thể **thiếu** đúng thứ cần để trả lời có nguồn.
- **Mã:** `lab/kw10/catdoan/main.go`.
  - Một tài liệu hai mục: QT-01 (tiêu đề có năm hiệu lực, một bảng định mức), QT-02 (quy trình).
  - Cắt cố định 80 ký tự so với cắt trước mỗi tiêu đề `# `.
  - Chấm đoạn bằng số từ của câu hỏi có trong đoạn; xem đoạn điểm cao nhất có đủ 4 thứ: "máy đào | 400", "lít tối đa mỗi lần", "2026", "qt-01".
  - Test: cắt theo mục giữ dòng bảng, tiêu đề cột và năm trong cùng đoạn.
- **Đoán trước:** cắt cố định thì đoạn điểm cao nhất thiếu thứ gì?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): đoạn cắt cố định thiếu mã văn bản hay năm hiệu lực ⇒ cắt theo mục; đoạn cắt cố định vẫn đủ mã và năm ⇒ tài liệu này ngắn hơn cỡ cắt, thử tài liệu dài hơn.
- **Lưu:** đầu ra thô vào `lab/runs/kw10-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw10/catdoan | tee runs/kw10-tn2.txt
  GOTOOLCHAIN=local go test -count=1 ./kw10/catdoan | tee -a runs/kw10-tn2.txt
  ```
- **Vế đỏ:** cho `catTheoMuc` cắt ở **mọi** dòng. Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw10-cat-moi-dong`, `dotbien:kw10-cat-mo-ho`.
- **Làm thêm:** đổi 80 thành 120, rồi 40. Đoạn trúng thiếu gì ở mỗi mức? Có độ dài nào luôn an toàn không?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
cắt cố định 80 ký tự: 5 đoạn · đoạn điểm cao nhất (#2):
  "g ty.\n| Loại máy | Lít tối đa mỗi lần đổ |\n| máy đào | 400 |\n| xe tải | 250 |\nVư"
  có đủ: [máy đào | 400 true] [lít tối đa mỗi lần true] [2026 false] [qt-01 false] 
cắt theo mục: 2 đoạn · đoạn điểm cao nhất (#1):
  "# QT-01 Định mức dầu, hiệu lực từ 01/01/2026\nÁp dụng cho mọi công trường của công ty.\n| Loại máy | Lít tối đa mỗi lần đổ |\n| máy đào | 400 |\n| xe tải | 250 |\nVượt mức phải có phó giám đốc duyệt bằng văn bản."
  có đủ: [máy đào | 400 true] [lít tối đa mỗi lần true] [2026 true] [qt-01 true] 
```

Lúc viết, đột biến "cắt mỗi dòng" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Đoạn #2 của cách cắt cố định **trúng** tìm kiếm và **có** con số 400, nên trông như thành công. Nhưng nó mất "QT-01" và "hiệu lực 2026". Câu trả lời từ đoạn này không dẫn được văn bản, không biết bản năm nào, và S9 không ràng được vào một phiên bản.
- Đoạn còn bắt đầu bằng "g ty." và kết thúc bằng "Vư": chữ bị cắt giữa từ. Với model nhúng thì đó là nhiễu.
- Cắt theo mục giữ trọn cả bốn. Tài liệu thật thì mục có thể dài hơn cửa sổ; khi đó cắt tiếp **bên trong mục**, và **lặp tiêu đề mục và tiêu đề bảng** ở mỗi đoạn con.
- Không có độ dài cố định nào "luôn an toàn": nó tuỳ cấu trúc tài liệu. Đó là lý do phải chấm cắt đoạn bằng bộ câu có bằng chứng vàng.
</details>

#### Thí nghiệm 3 (Go): ba tầng lỗi, Recall@n và Recall@k

- **Mục tiêu:** xếp từng lượt chạy vào đúng tầng lỗi, và tính Recall ở hai mức.
- **Mã:** `lab/kw10/tangloi/main.go`.
  - 8 lượt đã ghi lại (minh hoạ): câu hỏi, đoạn đúng (hoặc không có), danh sách ứng viên theo hạng, câu trả lời của hệ (hoặc im).
  - n = 5 ứng viên, k = 2 đoạn vào ngữ cảnh.
  - Hàm `phanLoai` đặt mỗi lượt vào một ô: ĐÚNG · tầng 1 · tầng 2 · tầng 3 · biết im · bịa · im sai.
  - Test: bảng chân trị, mỗi ô một ca, cộng một ca mơ hồ: câu trả lời "4000" chứa đáp án "400" mà không trùng. So chuỗi con sẽ chấm nhầm là ĐÚNG, so bằng nhau thì xếp TẦNG 3 mà không báo gì; `phanLoai` trả `MƠ HỒ` để người chấm.
- **Đoán trước:** 8 lượt rơi vào những ô nào? Recall@5 và Recall@2 bao nhiêu?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): Recall@5 cao mà Recall@2 thấp ⇒ lỗi nằm ở xếp hạng / đưa vào ngữ cảnh, không ở bước tìm; Recall@5 thấp ⇒ lỗi ở bước tìm, sửa tìm trước khi đụng xếp hạng.
- **Lưu:** đầu ra thô vào `lab/runs/kw10-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw10/tangloi | tee runs/kw10-tn3.txt
  GOTOOLCHAIN=local go test -count=1 ./kw10/tangloi | tee -a runs/kw10-tn3.txt
  ```
- **Vế đỏ:** bỏ nhánh "tầng 2" (`case p >= k`). Test phải **đỏ**: lượt có đoạn đúng ở hạng 3 bị xếp nhầm sang tầng 3. Bỏ nhánh `MƠ HỒ`: ca "4000" thành TẦNG 3, test cũng phải đỏ (đã chạy 09/11). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw10-tang2`, `dotbien:kw10-mo-ho`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
1. "định mức dầu máy đào"                 → ĐÚNG
2. "định mức nhiên liệu máy lu"           → TẦNG 1: không tìm thấy
3. "xe tải đổ tối đa mấy lít"             → TẦNG 2: tìm thấy, không lọt vào ngữ cảnh
4. "định mức dầu xe tải"                  → TẦNG 3: có trong ngữ cảnh mà trả lời sai
5. "định mức dầu máy bay"                 → BIẾT IM (đúng)
6. "bình dầu máy phát điện bao nhiêu lít" → BỊA (không có đáp án mà vẫn trả lời)
7. "ai duyệt khi vượt định mức"           → IM SAI (đoạn đúng đã trong ngữ cảnh)
8. "bình nhiên liệu máy ủi"               → ĐÚNG

Recall@5 (đoạn đúng có trong ứng viên) : 5/6
Recall@2 (đoạn đúng vào được ngữ cảnh): 4/6
```

Lúc viết, đột biến "bỏ tầng 2" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- **Ca 2** ("nhiên liệu" so với tài liệu ghi "dầu"): tầng 1. Sửa ở chỉ mục: vector cho đồng nghĩa (keyword 09), hoặc bảng từ đồng nghĩa của pack. Đổi lời dặn model **không** cứu được.
- **Ca 3:** đoạn đúng ở hạng 3, ngữ cảnh chỉ nhận 2. Tầng 2: sửa xếp hạng (RRF, rerank) hoặc tăng k (đổi lại là thêm mồi nhử, keyword 02).
- **Ca 4:** đoạn đúng **đã** trong ngữ cảnh mà trả lời 400 (số của dòng bên cạnh). Tầng 3: mồi nhử; S9 phải bắt. Ở route số liệu, EAIS bắt bằng `BindClaims` (`ask.go:661`). Ở route tài liệu, lượng thuộc chiều đo của chỉ số pack (ở đây: lít) bị `ForbidDimensions` chặn; lượng chiều khác và số không đơn vị thì EAIS chưa ràng theo đoạn (5.2.7).
- **Ca 6:** bịa ở câu không có đáp án; **ca 7:** im ở câu có đáp án. Hai chiều sai của ngưỡng im, phải đo cùng lúc.
- Recall@5 = 5/6 trông tốt, Recall@2 = 4/6 kém hơn. Chênh nhau ở ca 3: chỉ số ở hai mức chỉ ra **đúng tầng** hỏng.
</details>

#### Thí nghiệm 4 (subllm): mỗi ý có đoạn đỡ, và code kiểm từng ý

- **Mục tiêu:** cho model trả lời kèm mã đoạn cho từng ý, rồi dùng code kiểm hai điều: mã có thật không, và số có nằm trong **đúng** đoạn được dẫn không.
- **Làm:**
  ```bash
  cat > runs/kw10-doan.txt <<'DOAN'
  [QT-01#2] Máy đào đổ tối đa 400 lít mỗi lần; xe tải tối đa 250 lít.
  [QT-02#1] Vượt định mức phải có phó giám đốc duyệt bằng văn bản trong 24 giờ.
  [SO-0511] Ngày 05/11: máy 05 đổ 410 lít, có phiếu duyệt PD-22.
  DOAN
  HOI='Máy 05 đổ 410 lít ngày 05/11 có vượt định mức không, và ai phải duyệt?'
  jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg q "$HOI" --rawfile doan runs/kw10-doan.txt '{provider:$p, model:$m, messages:[{role:"system", content:"Chỉ trả lời dựa trên các đoạn được đưa. Mỗi ý một dòng, cuối dòng ghi mã đoạn đỡ ý đó trong ngoặc vuông, ví dụ [QT-01#2]. Không có đoạn đỡ thì viết đúng: KHÔNG ĐỦ BẰNG CHỨNG."},{role:"user", content:("Đoạn:\n" + $doan + "\nCâu hỏi: " + $q)}]}' |
  curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
  jq -r '.choices[0].message.content' > runs/kw10-traloi.txt
  # kiểm từng ý: mã có thật không, số có nằm trong ĐÚNG đoạn được dẫn không (dùng bộ kiểm số của keyword 03)
  while IFS= read -r y; do
    [ -z "$y" ] && continue
    ma=$(grep -o '\[[A-Z0-9#-]*\]' <<<"$y" | tail -1)
    if [ -z "$ma" ]; then echo "KHÔNG DẪN      : $y"; continue; fi
    doan=$(grep -F "$ma" runs/kw10-doan.txt) || { echo "MÃ BỊA $ma : $y"; continue; }
    ket=$(echo "$y" | GOTOOLCHAIN=local go run ./kw03/kiemso -bang <(echo "$doan") | grep '^     - ' | sed 's/^ *- //' | tr '\n' ' ')
    echo "DẪN $ma : $y  → ${ket:-số và mã khớp đoạn được dẫn}"
  done < runs/kw10-traloi.txt | tee runs/kw10-tn4.txt
  ```
- **Đoán trước:** model có dẫn đúng đoạn cho ý "410 lít" không? Có ý nào không dẫn, hay dẫn mã không có?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): có ý dẫn mã có thật mà số không ở đoạn đó ⇒ kiểm trích dẫn phải theo đúng đoạn được dẫn; mọi ý dẫn đúng ⇒ kết quả hợp lệ, bài học vẫn đứng (SMOKE).
- **Thay đổi:** không đổi gì (1 lần); Vế đỏ sửa tay một số trong câu trả lời đã lưu, không gọi lại model.
- **Cỡ mẫu:** n = 1, **SMOKE**: cho thấy model **có thể** dẫn sai đoạn, không nói được tỉ lệ.
- **Lưu:** đầu ra thô vào `lab/runs/kw10-tn4.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** thí nghiệm chỉ có **1** lời gọi (vế đỏ sửa tay trên câu trả lời đã lưu): trần **1** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** sửa tay số trong một ý dẫn [QT-01#2] từ 400 thành 4000: vòng kiểm phải bắt. Lọt ⇒ vòng kiểm không so đúng đoạn được dẫn.

<details><summary>Giải thích</summary>

- Lúc viết, vòng kiểm được **chạy khô** với một câu trả lời giả có 5 ý, gồm một ý dẫn sai đoạn và một ý dẫn mã bịa. Kết quả:
  ```text
  DẪN [SO-0511] : Máy 05 đổ 410 lít ngày 05/11 [SO-0511]  → số và mã khớp đoạn được dẫn
  DẪN [QT-01#2] : Máy đào được đổ tối đa 400 lít mỗi lần [QT-01#2]  → số và mã khớp đoạn được dẫn
  DẪN [QT-01#2] : Máy 05 đổ 410 lít, vượt định mức [QT-01#2]  → số "410" (= 410) không có trong bằng chứng
  DẪN [QT-02#1] : Phó giám đốc duyệt trong 24 giờ [QT-02#1]  → số và mã khớp đoạn được dẫn
  MÃ BỊA [QT-09#1] : Định mức mới là 350 lít [QT-09#1]
  ```
- **Đọc kết quả theo luật EAIS:** "khớp đoạn được dẫn" chỉ là kết luận của **lớp kiểm trích dẫn**. Dòng 2 (400 lít lấy từ QT-01) và dòng 5 (350 lít) mang lượng lít từ tài liệu: EAIS chặn cả hai ở `ForbidDimensions` trước khi tới lớp này. Dòng 1 (410 lít từ sổ SO-0511) cũng vậy nếu sổ đó được nạp như tài liệu; số liệu thật phải đi đường số liệu (luồng a), không đi RAG.
- Dòng 3 là điểm chính: mã [QT-01#2] **có thật**, nhưng 410 không nằm trong đoạn đó. Kiểm "số có trong ngữ cảnh" thì **lọt** (410 có trong SO-0511). Kiểm "số có trong **đúng đoạn được dẫn**" thì **bắt**. Đây là khác biệt giữa kiểm kiểu `Fidelity` (số có trong ngữ cảnh) và kiểm theo từng ý. EAIS @`f24c0e9` chỉ có kiểu thứ nhất cho câu trả lời tài liệu (5.2.7).
- Với đoạn ngắn, rõ như thế này, model đời mới **thường** dẫn đúng. Nếu anh không thấy ý nào bị bắt, đó là kết quả **hợp lệ**. Bài học vẫn đứng: kiểm từng ý là **code**, không phải lời dặn.
- Câu hỏi có ý "có vượt định mức không": câu trả lời đúng cần **so** 410 với 400. Phép so là việc của code (keyword 05), không phải của câu chữ model viết.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã hay tài liệu, **chưa** chạy test. Hàng nào dẫn tài liệu (không phải mã) thì ghi `DOC_CLAIM` ngay trong hàng.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| RAG là capability (5.2.1) | không sở hữu định tuyến, quyền, sự thật, giao dịch | `CLAUDE.md` §12 |
| tìm từ khoá (5.2.4) | điểm = tổng IDF (không BM25); IDF chỉ trên đoạn được thấy | `intelligence/rag/rag.go:1083-1091`, `:789-797` |
| lọc trước (5.2.6) | bỏ tài liệu không `visible` (quyền) trước khi chấm; phiên bản: đường từ khoá xét sau khi chấm, đường lai xét trước | `rag.go:777`, `:876-881`; `semantic.go:114` |
| biết im (5.2.6) | `MinScore` (mặc định 2,0); luật chủ đề: ≥ nửa từ chủ đề không có trong tài liệu được thấy thì im | `rag.go:89-90`, `:652`, `:853-858`, `:877` |
| RRF, rerank (5.2.5) | `rrfK = 60`; cộng `1/(rrfK + r + 1)`; chỉ đoạn đạt `MinScore` của đường từ khoá mới góp hạng từ khoá (`semantic.go:171`); interface `Reranker` | `semantic.go:51-52`, `:174`, `:179`, `:29-32` |
| đường lai (5.2.5, 5.2.6) | lọc trước → RRF → rerank → biết im theo ngưỡng điểm | `semantic.go:114` (lọc), `:171-174` (hạng từ khoá vào RRF), `:193` (xếp lại), `:206-211` (ngưỡng điểm) |
| gói ngữ cảnh (5.2.7) | tối đa 3 đoạn; bỏ đoạn thiếu điều câu hỏi đòi | `core/pipeline/ask.go:40-41`, `:757-780` |
| sinh câu là đề xuất (5.2.7) | S8 model diễn đạt, chưa phải câu trả lời | `ask.go:792` |
| đo theo tầng (5.2.8) | bảng "tầng sai đầu tiên là ROUTER": truy hồi 83/92, tới S8 7/92 (`DOC_CLAIM`) | `docs/ROADMAP-RAG.md:571-576`; đính chính `:582-585` |
| agentic RAG (5.2.10) | nấc RAG-8, cổng "có ca mà RAG-0…6 không giải được, kèm số đo"; route `AGENT` chưa nối | `ROADMAP-RAG.md:534-540`; `ask.go:321` |

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(b) Hỏi tri thức** | S6 truy hồi (lọc, chấm, gộp, biết im) → S7 gói → S8 sinh → S9 kiểm |
| **(d) Nạp dữ liệu** | trích chữ, cắt đoạn, gắn nhãn, nhúng (nếu bật); thay dữ liệu của tenant trong một giao dịch |
| **L6 TRI THỨC** | toàn bộ keyword này |
| **L8 CHỨNG MINH** | đo theo tầng; bộ S7 độc lập; nấc RAG-0…8 có cổng |

### 5.7 Mindset

- 🎙 QIT: "garbage in garbage out" (`qit/02:10`). Ở RAG, "garbage" thường nằm ở khâu trích chữ và cắt đoạn, trước cả truy hồi.
- 💡 Tệp hiểu 3 §12.5: **đo ở đúng tầng, sửa ở đúng tầng**. Ba tầng lỗi, mỗi tầng một chỉ số; sửa tầng thấp nhất đang hỏng.
- 💡 Tệp hiểu 3 (M2, M7): **lõi tất định, rìa xác suất**; train là đường cuối. Ở RAG, luật, chỉ mục, ngưỡng, kiểm là lõi; model viết câu là rìa.
- **EAIS** P10: "Debug layer before changing model": `DATA · PARSING · … · RETRIEVAL · CONTEXT · MODEL …`. Bảng 7/92 ở mục 1 là ví dụ sống: tầng hỏng là **ROUTER** và cấu hình vai.
- **EAIS** `CLAUDE.md` §19: reranker và agent là năng lực **mặc định đóng**, mở khi eval chứng minh.
- 💡 Người viết: bot RAG cũ của anh "không thấy vấn đề" vì chỉ nhìn câu trả lời cuối. Đo theo tầng là cách duy nhất để thấy câu trượt **ở đâu**.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q1** (câu số liệu không cần RAG) · **Q2** (tìm và kiểm là lõi; viết câu là rìa) · **Q4** (đo theo tầng bằng chạy thật) |
| chuỗi Goal-first | **Problem-first** (tầng nào hỏng) → **Experiment & Verification** (Recall@n, @k, ca âm) → **Solution & Trade-offs** (RAG thuần hay agentic) |
| 5 năng lực | **Specification & Context Engineering** · **Verification-Driven Engineering** |
| Known / Unknown | "truy hồi tốt mà đầu–cuối tệ vì router" từ *unknown unknowns* sang *known* |

### 5.8 Tự kiểm

**Câu 1.** Ba câu: (a) "hôm qua máy 05 đổ bao nhiêu lít"; (b) "quy trình xin vượt định mức thế nào"; (c) "giá dầu thế giới hôm nay". Câu nào dùng RAG? Câu nào không, và dùng gì?

<details><summary>Đáp án</summary>

- (a) **không RAG**: số đã phát sinh, lấy từ sổ giao dịch bằng SQL (luồng a, 0 lời gọi model).
- (b) **RAG**: tri thức nằm trong tài liệu quy trình của tenant.
- (c) **ngoài phạm vi**: router từ chối hoặc nói không có; kho của công ty không có giá dầu thế giới, và bot không nên đoán.
</details>

**Câu 2.** Vẽ đường RAG từ lúc nạp tài liệu tới lúc giao câu trả lời. Đánh dấu chỗ **lọc quyền**, chỗ **biết im**, chỗ **kiểm**.

<details><summary>Đáp án</summary>

Nạp: trích chữ → cắt (giữ bảng, gắn tenant / vai / phiên bản) → chỉ mục từ khoá + vector.

Hỏi: S0–S5 → S6 **lọc tenant, vai** (phiên bản: đường lai lọc trước, đường từ khoá xét sau khi chấm) → chấm từ khoá + vector → RRF → rerank → **biết im** (ngưỡng, luật chủ đề) → S7 gói ≤ 3 đoạn đủ ý → S8 model viết, mỗi ý kèm mã → S9 **kiểm** (mã có thật, số trong đúng đoạn, chủ thể, lượng) → S10 giao, hoặc "không đủ bằng chứng".

So với mục 5.1.
</details>

**Câu 3.** Danh sách từ khoá: A (hạng 1), B (2), C (3). Danh sách vector: C (1), A (2), D (3). Tính RRF (k = 60) và xếp hạng.

<details><summary>Đáp án</summary>

- A = 1/61 + 1/62 ≈ 0,03252
- C = 1/63 + 1/61 ≈ 0,03227
- B = 1/62 ≈ 0,01613
- D = 1/63 ≈ 0,01587

Xếp hạng: A > C > B > D (tính bằng công thức). C đứng đầu bên vector nên vượt B, đoạn chỉ có ở một danh sách.
</details>

**Câu 4.** Bot luôn trả về 3 đoạn, nên câu "định mức dầu máy bay" cũng được trả lời bằng đoạn định mức máy đào. Kể hai cách EAIS "biết im" ở bước tìm, chúng có chặn được chính câu này không, chỗ nào trong luồng chặn thật, và cách chọn ngưỡng.

<details><summary>Đáp án</summary>

- **Ngưỡng điểm** `MinScore`: dưới ngưỡng thì không có đoạn nào là bằng chứng.
- **Luật chủ đề**: chủ đề là cả câu bỏ các span số, mã, ngày (`core/pipeline/chu_de.go:48-51`); từ nửa số từ của chủ đề trở lên (không tính từ chung) không có trong đoạn nào người hỏi thấy thì im (`intelligence/rag/rag.go:853-858`).
- **Nhưng hai luật đó không chặn đúng ví dụ này.** Đo 10/11 (test dò trên bản `git archive f24c0e9`, hàm thử `congTrinhHoi`, kho chỉ có QT-01 định mức máy đào; `TEST_VERIFIED`): "Quy định cấp dầu cho máy bay thế nào?" đi RAG, S6 trả 2 đoạn QT-01 (chủ đề tách theo âm tiết, chỉ "bay" vắng, chưa tới một nửa), model được gọi 1 lần, rồi **S9** chặn vì câu trả lời mang lượng lít (`QUANTITY_FROM_DOCUMENT`) → `SYSTEM_FAILURE`, không giao. Câu "Định mức dầu máy bay là bao nhiêu?" dừng sớm hơn: S4 nhận ý định số liệu mà thiếu khe máy → hỏi lại, 0 lời gọi. Bài học: "biết im" ở bước tìm không bắt được câu chỉ lệch một âm tiết; chỗ chặn thật ở đây là S4 / S5 và S9. Câu tri thức không mang lượng (ví dụ "máy bay cần ai duyệt?") thì không bộ nào trong số này chặn.
- Chọn ngưỡng trên bộ phát triển có **cả** câu có đáp án lẫn câu không có; đo hai chiều (bịa và im sai); kiểm trên bộ giữ riêng (keyword 06, 5.2.5).
</details>

**Câu 5.** Câu trả lời: "Máy 05 đổ 410 lít, vượt định mức 400 lít [QT-01#2]." QT-01#2 ghi "máy đào tối đa 400 lít". Câu này hỏng ở đâu? Bộ kiểm nào bắt?

<details><summary>Đáp án</summary>

- Ý "410 lít" dẫn QT-01#2, nhưng 410 không có trong QT-01#2 (nó nằm ở sổ SO-0511): **trích dẫn có thật mà không đỡ ý**. Kiểm "số có trong đúng đoạn được dẫn" bắt được (TN4 làm được; EAIS chưa: `BindClaims` chỉ ở route số liệu, `ask.go:661`). Kiểm "số có trong ngữ cảnh" (`Fidelity`) thì lọt.
- Còn một lỗi nữa: "vượt định mức" so 410 (máy 05) với định mức **máy đào**. Nếu máy 05 không phải máy đào thì đó là **trộn chủ thể** (keyword 03).
- Và ở EAIS hiện tại, câu trả lời mang lượng lít lấy từ tài liệu bị chặn (keyword 03, 5.2.8).
</details>

**Câu 6.** Bot RAG trả lời sai 30 % câu. Kể đúng thứ tự các phép đo để tìm tầng hỏng.

<details><summary>Đáp án</summary>

1. **Trước RAG:** bao nhiêu câu tới được bước truy hồi? (router, quyền, cấu hình vai). EAIS: chỉ 7/92 tới S8.
2. **Tầng 1:** Recall@n: đoạn đúng có trong ứng viên không? Không thì xem cắt đoạn, chỉ mục, đồng nghĩa.
3. **Tầng 2:** Recall@k: đoạn đúng có vào ngữ cảnh không? Không thì xem xếp hạng, RRF, rerank, k.
4. **Tầng 3:** đoạn đúng đã trong ngữ cảnh mà vẫn sai? Xem mồi nhử, lời dặn, S9.
5. **Ca âm:** tỉ lệ bịa và im sai.

Sửa tầng thấp nhất đang hỏng, đo lại trên cùng bộ câu.
</details>

**Câu 7.** Đồng nghiệp đề xuất "chuyển hết sang agentic RAG cho thông minh". Kể 4 câu hỏi anh hỏi lại, và điều kiện EAIS đặt.

<details><summary>Đáp án</summary>

1. Bao nhiêu % câu của tenant là **nhiều bước**? Agentic chỉ thắng rõ ở loại đó.
2. Đường thuần **đang hỏng ở tầng nào**? Nếu là router hay cấu hình vai thì vòng agent đặt sau S5 không cứu được.
3. **Chi phí và độ trễ**: 2,7–3,9× token, ~1,5× trễ, có chấp nhận được không?
4. **An ninh**: chữ trong đoạn tìm được có thể điều khiển vòng; ai kiểm giữa các bước?

Điều kiện của EAIS: cổng **RAG-8**, "có ca nghiệp vụ mà RAG-0…RAG-6 không giải được, kèm số đo" (`ROADMAP-RAG.md:534-540`). Đi theo nấc, mỗi nấc A/B có nhánh nền trên cùng câu.
</details>

### 5.9 Đọc thêm

- **Đã mở khi viết:** Singh và cộng sự, arXiv 2501.09136 (trang tóm tắt, 06/11/2026).
- **Qua tệp hiểu 3 / bản tổng hợp** (`DOC_CLAIM` hoặc `[TÓM]`): Contextual Retrieval, đánh giá cắt đoạn mức chữ (Chroma), ALCE, MSR AgenticRAG (arXiv 2605.05538), các số của agentic RAG ở bản tổng hợp C.
- **Trong EAIS:** `docs/ROADMAP-RAG.md` (§5 phân vai, §9 nấc RAG-0…8, §10 bảng đo); `intelligence/rag/rag.go`, `semantic.go`.
- **Trong lò:**
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` Tầng 3;
  - `nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E (mười lỗi thật của bot RAG cũ);
  - `~/application/notes/eais/z-luannt-eais-agentic-rag-{A,B,C}-0511.md`;
  - `lab/04-ROADMAP-LAB.md` bài L6.1, L6.2, L7.1.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| bảng "7/92 tới S8", "83/92 truy hồi" | `DOC_CLAIM` (tài liệu EAIS ghi số đo 23–24/10), chưa chạy lại | chạy lại `evals/rag/dong_co_that_test.go` (cần động cơ thật, Postgres) |
| luật chủ đề và `MinScore` của EAIS hoạt động như mô tả | `SOURCE_VERIFIED`, chưa chạy test | chạy test của `intelligence/rag` |
| số của agentic RAG (2,7–3,9× token, thua ở miền rộng) | `DOC_CLAIM` (bản tổng hợp C, từ 59 nguồn agent ghi đã mở) | mở các bài gốc mà bản A dẫn |
| 19 việc của RAG (9 phần mềm / 3 model nhỏ / 1 LLM bắt buộc / 5 LLM tuỳ chọn / 1 LLM chấm) | `DOC_CLAIM` (`ROADMAP-RAG.md:239-247`, bảng phân vai của tài liệu) | đối chiếu từng việc với mã |
| model anh dùng dẫn sai đoạn | `UNKNOWN` (thí nghiệm 4 là SMOKE, mới chạy khô) | chạy thí nghiệm 4 nhiều câu, nhiều lần |
| ba chương trình thí nghiệm 1–3 | `TEST_VERIFIED` cho các luật có đột biến đỏ trong `lab/cong/dotbien`; phép tính Recall@n, Recall@k ở `main` của `kw10/tangloi` chưa có test, là `UNKNOWN` | thêm test cho hai con số Recall, rồi thêm dòng `dotbien.tsv` |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw10`: `TestMucMoHo` có ca "#QT-02" xen tiêu đề chuẩn (`dotbien:kw10-thieu-cach`); `TestPhanLoai` có ca im với đoạn đúng ở hạng k+1 và ca hạng n+1 (`dotbien:kw10-im-sai-k`, `dotbien:kw10-tang1-n`).
- dẫn mã `rag.go:853-858`, `semantic.go:171`.
- tệp hiểu 3 §12.1 nay được dùng ở 5.2.10.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- dẫn mã thay chú thích: `rag.go:853-858` ở bảng 5.6, `ask.go:321`.

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw10/tangloi`: test đáp án nằm giữa chuỗi ("1400"; `dotbien:kw10-giua-chuoi`); bảng 5.6 dẫn mã (`rag.go:789-797`, `semantic.go:114`, `:171-174`, `:193`, `:206-211`); "19 việc", bảng tầng sai và câu "đo trên bộ phát triển" gắn `DOC_CLAIM`.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: ĐẠT):
- nhỏ: IDF ở đường lai vẫn đếm bản cũ (`semantic.go:115`); câu "thiếu 1 câu" nói rõ là nguồn không xếp; nhãn ba chương trình hẹp lại (Recall chưa có test là `UNKNOWN`).

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: ĐẠT):
- nhỏ: trỏ mã thay chú thích: lọc S7 `ask.go:757-780`, gọi model `:792`.
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): mục chỉ có dòng tiêu đề vẫn được cắt riêng; im vì không tìm thấy là TẦNG 1, không phải IM SAI (`dotbien:kw10-muc-chi-tieu-de`, `dotbien:kw10-im-khong-thay`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: đoạn đúng ở đúng hạng n (còn trong ứng viên, ngoài k) chưa có ca → thêm vào `TestPhanLoai` (`dotbien:kw10-bien-n`).

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- đoạn đúng ở hạng k: im là IM SAI, trả sai là TẦNG 3 (`dotbien:kw10-hang-k`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: ĐẠT):
- nhỏ: câu "7 ô" nói rõ 7 ô của `phanLoai`, bảng gom thành 5 tầng.
- để lại, ngoài bảng: dòng `## mục` bị báo "thiếu dấu cách" (tên lý do chưa đúng; vẫn là MƠ HỒ).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa (câu sai cơ chế EAIS): đáp án câu 4 nói luật chủ đề làm EAIS im với "định mức dầu máy bay" → đo 10/11 bằng test dò trên archive: luật chủ đề và `MinScore` không chặn (chỉ "bay" vắng, chưa tới một nửa); câu tri thức đi RAG, gọi model 1 lần, S9 chặn vì lượng lít (`SYSTEM_FAILURE`); câu số liệu hỏi lại ở S4 / S5. Câu hỏi và đáp án viết lại theo số đo.

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 10 của `README.md`; mở trang tóm tắt arXiv 2501.09136 anh gửi | — |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): TN2, TN4 trình bày ý mang lượng lít lấy từ tài liệu như câu trả lời hợp lệ, trái `ForbidDimensions` của EAIS → ghi rõ thí nghiệm chỉ tách lớp kiểm trích dẫn, ý mang lít từ tài liệu bị chặn ở lớp trước | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1: test RRF "không bị thang điểm lấn" vẫn xanh khi đổi RRF thành cộng thô → thêm ca A/B/C mà cộng thô thua; đột biến "cộng thô" làm ca đó đỏ. Con số 19 việc nâng lên `SOURCE_VERIFIED` (`ROADMAP-RAG.md:238-246`) | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: `kw10/tangloi` thêm ca MƠ HỒ ("4000" chứa "400"); 39 + 26 + 19 = 84 khác 85, ghi rõ; cổng TN1 so RRF với cộng thô; TN4 bỏ "chạy vài lần". Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: **chặn**: S9 tài liệu của EAIS không kiểm số theo đúng đoạn được dẫn (`BindClaims` chỉ ở route số liệu) → sửa 7 chỗ; `kw10/catdoan` có ca âm và ca MƠ HỒ; `MinScore` trước RRF. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: **ĐẠT** (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | quét đột biến tự sinh trước soát vòng 10: thêm ca biên và dòng bảng (cuối 5.10) | người viết (công cụ `log/cong-cu/tusinh.py`) |
| 10/11/2026 | soát độc lập vòng 10: ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
