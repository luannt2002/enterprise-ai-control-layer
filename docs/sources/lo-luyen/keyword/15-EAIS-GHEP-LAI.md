# 15. EAIS ghép lại: lõi tất định bọc quanh phần xác suất

> **Đọc trước:** 01–14. Tệp này không dạy khái niệm mới; nó lắp 14 mảnh vào **một** hệ và chỉ chỗ từng mảnh nằm trong mã EAIS.
> **Mục tương ứng trong roadmap:** 6.1, 6.3, 6.5, 6.6 (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md`); tệp hiểu 1; `nguon/01-LUONG-ROADMAP-EAIS.md`.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → **vẽ tay trước** (TN3) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** chủ dự án EAIS, đã đi qua 14 keyword từng cái một,
> **tôi muốn** thấy 14 mảnh lắp thành một hệ: câu hỏi đi qua đâu, model nằm ở đâu, luồng nào có mã, luồng nào mới trên giấy,
> **để** nói được mỗi luồng đang ở đâu, bước tiếp theo nên làm gì, và **không** nhầm một mảnh đẹp với cả hệ.

**Kịch bản thật** (tệp hiểu 1 §5, `nguon/01-LUONG-ROADMAP-EAIS.md` §5.1):
- từ 26/10, EAIS được đem áp cho tenant thật đầu tiên;
- 9 ngày sau, phần trả lời tốt nhất cho câu khó lại nằm ở **cầu chat**, ngoài luồng S0–S10;
- phần lớn lượt của bot thật không qua S4–S9 và không có vết của EAIS.

Không ai làm sai một mảnh nào cả. Cái thiếu là **bức tranh cả hệ**: một mảnh mọc ra ngoài vỏ mà không ai thấy.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 01–14 | AC của các tệp đó đã tích trong `lab/SO.md` |
| có Go ≥ 1.26 (để chạy test của EAIS) | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw15/...` |
| repo EAIS có mã `f24c0e9` | `git cat-file -t f24c0e9` ra `commit` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | tờ giấy trắng | vẽ lại EAIS | vẽ được 4 luồng a–d, S0 → S10 (hai nhánh), C0 → C7, **không nhìn tài liệu**; mỗi bước ghi được keyword nuôi nó | TN3, 5.2.3 |
| AC2 | bản vẽ đó | đánh dấu model | đánh dấu đúng chỗ model **có thể** xuất hiện (4 vai, 3 bước + lúc nạp, đều tắt mặc định) và chỗ **không bao giờ**; nói được cổng nào ép điều đó | 5.2.2, TN2, câu 1–2 |
| AC3 | lịch sử EAIS | được hỏi "đi tới đây thế nào" | kể 5 chặng (tệp hiểu 1) và nói vì sao chặng "thu lại" là đúng, bằng số trong ADR-0013 | 5.2.5, câu 3 |
| AC4 | 11 luồng L0–L10 | được hỏi "đang ở đâu" | nói mỗi luồng hiện có gì, đích là gì; L4 WORKFLOW, L5 EVENT có 0 mã; MVP chưa ra (0/5 khối) | 5.2.6, TN3, câu 4 |
| AC5 | P1–P10 và cổng năng lực đóng | được hỏi "nguyên lý này để làm gì" | giải thích mỗi nguyên lý bằng **một ca thật** của EAIS; nói ai phải ký độ chính xác và vì sao chưa có ai ký | 5.2.7, 5.2.8, câu 5–6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:` kèm giờ, commit trước khi chạy.
- [ ] TN3: bản vẽ tay chụp vào `SO.md` **trước** khi đọc 5.1; sau khi đọc, ghi chỗ vẽ sai.
- [ ] Đã chạy TN1 (`go test ./kw15/...` xanh, ba đột biến đỏ) và TN2 (hai test của EAIS xanh).
- [ ] Đã trả lời 6 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC5.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** một bức tranh của cả hệ, đủ để chỉ tay vào từng chỗ trong mã.

**Spec:**
- **Gồm:**
  - hình dạng của hệ: lõi tất định, rìa xác suất;
  - model ở đâu, không bao giờ ở đâu;
  - bốn luồng và chuỗi lệnh;
  - lịch sử 5 chặng; luồng L0–L10 hiện có / đích;
  - P1–P10 bằng ca thật; cổng năng lực đóng; ai ký độ chính xác.
- **Không gồm:**
  - chi tiết tenant thật (dữ liệu, tên, mã sản phẩm);
  - bài học rút từ các ca hỏng: để keyword 17;
  - cách nghĩ trước khi build: để keyword 16.

### 5.1 Diagram (workflow)

**Một câu:** EAIS là **phần mềm thường** bọc quanh một model. Mặc định, **không** câu nào gọi model. Khi pack và biến môi trường cùng bật, model chỉ xuất hiện ở 4 vai. Câu trả lời model viết (vai ANSWER) đi qua S9 trước khi tới người hỏi; câu hỏi model viết lại (vai REWRITE) **không** qua S9, mà bị rào bằng `checkRewrite` và luật S4 (`core/pipeline/hoi_thoai.go:116`, `:130-131`).

```text
   NGƯỜI HỎI (token)                                         NGƯỜI RA LỆNH (token)         TỆP csv/xlsx/json/pdf
        │                                                          │                              │
  S0 nhận ─ S1 tenant từ token ─ S2 chuẩn hoá ─ S3 thực thể       C0 nhận ─ C1 tenant           (d) đọc → quan sát
        │                                                          │                              │   hoặc cách ly có lý do
  S4 ý định: LUẬT  ◄─ [REWRITE] viết lại câu, [EMBED] [RERANK] dò   C3 tham số ─ C4 quyền          │
                       (dò = dự phòng S4 hay dò độ phủ của lớp viết lại; đều tắt mặc định)
        │                                                          │                          chống trùng
  S5 route + quyền                                                C4b sổ lệnh (chống trùng)       │
   ┌────┼──────────────┬──────────────────┐                        │                          thay dữ liệu tenant
   ▼    ▼              ▼                  ▼                       C5 luật                     trong MỘT giao dịch
 hỏi  từ chối /    (a) SỐ LIỆU        (b) TRI THỨC                 │                              │
 lại  chuyển người  S6 truy vấn RLS    S6 lọc tenant + quyền       C6 ghi MỘT giao dịch      [EMBED] nhúng đoạn
                    S7 bằng chứng          TRƯỚC khi chấm          │                          (tắt mặc định)
                    S8 MẪU câu          ◄─ [EMBED] [RERANK]       C7 ĐỌC LẠI → DONE
                    S9 kiểm số          S7 đoạn đủ ý                  (mất mạng sau COMMIT = UNKNOWN)
                                        S8 trích nguyên văn
                                        ◄─ [ANSWER] model viết = ĐỀ XUẤT
                                        S9 kiểm số, mã, lượng (03: 5.6)
        └──────────────┴──────────────────┘
  S10 giao hoặc từ chối có lý do · ghi vết (ghi vết hỏng = không giao)

  [VAI] = chỗ model CÓ THỂ có; mọi ô khác: KHÔNG BAO GIỜ (thiết kế giữ). Cổng TestKhongCoDuongGoiModelThat
  (cmd/eais/unit_test.go:209) chỉ ép 4 hàm dựng đúng vai; nó KHÔNG ép chỗ dùng model.
  (a) (c) (d): 0 lời gọi model khi chưa bật nhúng.
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Một nguyên lý sinh ra cả hình dạng: P2

**Cơ chế.** Lõi model có 3 tử huyệt (keyword 01, video QIT): **không tất định**, **bịa**, **tốn compute**. Mỗi tử huyệt sinh ra một lớp vỏ:

| Tử huyệt | Vỏ trong EAIS | Keyword |
|---|---|---|
| không tất định | ý định bằng luật (S4), route bằng code (S5), lệnh C0–C7 không có model | 05, 06 |
| bịa | số chỉ từ truy vấn (S6 số liệu), S8 bằng mẫu, S9 kiểm từng số và chủ thể, biết im khi không có đoạn đủ ý | 03, 08, 10 |
| tốn compute | mặc định 0 lời gọi; mỗi vai bật riêng theo pack; dò luật trước, model sau | 11 |

Thêm hai lớp không sinh từ model mà từ **doanh nghiệp**:
- **quyền và tenant** (S1, S5, C1, C4, RLS): keyword 07;
- **vết và đọc lại** (S10, C7): keyword 08.

Tất cả gói trong một câu của `CLAUDE.md` EAIS: *P2 — Deterministic shell around probabilistic core* (`CLAUDE.md:392`).

**Hệ quả.** Muốn biết một tính năng mới đặt vào đâu, hỏi: nó rào tử huyệt nào, hay nó **là** phần xác suất cần rào?

#### 5.2.2 Model ở đâu, và không bao giờ ở đâu

**Bốn vai, đếm từ mã** (`f24c0e9`, `SOURCE_VERIFIED`):

| Vai | Bước | Dựng ở | Chạy ở | Bật khi |
|---|---|---|---|---|
| REWRITE: viết lại câu hỏi | S4 | `cmd/eais/app.go:139` | trong S4, **sau** luật (`Classify`): khi luật không nhận ra câu, hoặc câu tri thức có lượt trước (`core/pipeline/hoi_thoai.go:74-87`) | pack bật `knowledge_fallback` + biến môi trường (`app.go:134-145`); khi bật, app **cảnh báo** dữ liệu ra ngoài (`:144`) |
| EMBED: nhúng | S6 tri thức; S4 khi có dò: lớp viết lại dò độ phủ (`core/pipeline/hoi_thoai.go:136-139`), và dự phòng S4 (nếu pack bật `knowledge_fallback`, `cmd/eais/app.go:300-302`; chuỗi đọc: `core/pipeline/du_phong_s4.go:38` gọi `Retrieve` → `platform/pgstore/pgstore.go:191` → `:240-245` gắn `ix.Semantic` → `intelligence/rag/rag.go:861-862` → `semantic.go:137` nhúng câu hỏi); lúc nạp | `app.go:200` | câu hỏi: `intelligence/rag/semantic.go:137`; đoạn tài liệu: `platform/pgstore/vector.go:53` | pack bật truy hồi lai + biến môi trường |
| RERANK: xếp lại | S6 tri thức; cả S4 khi có dò (dự phòng S4, hay lớp viết lại dò độ phủ ở `core/pipeline/hoi_thoai.go:136-139`), vì mọi lần `Retrieve` trên chỉ mục lai đều đi qua `hybrid` | `app.go:206` | `semantic.go:188-193` | như trên, thêm biến riêng của xếp lại |
| ANSWER: viết câu trả lời | S8 tri thức | `app.go:154` | `core/pipeline/ask.go:792` | pack bật `answer_model` **và** biến môi trường; thiếu một trong hai thì trích nguyên văn, 0 lời gọi (`app.go:133`, `:148-158`) |

**Không bao giờ:**
- S0, S1, S2, S3, S5, S7, S9, S10;
- nhánh số liệu thuần (SQL, CALCULATION) S6 → S9: S8 dựng câu bằng **mẫu** (`ask.go:646`). Route HYBRID thì khác: cùng nhánh ở `ask.go:280`, nhưng vế tri thức của nó đi `answerKnowledge` (`ask.go:295`), nên S6 có thể nhúng và xếp lại khi pack bật truy hồi lai; chỉ S8 vẫn không ra model (`cmd/eais/app.go:596`);
- toàn bộ C0 → C7 (`execution/commands/pipeline.go:56-59`, 9 bước, không có model);
- **quyết định ý định bằng model** (`models.Decide`): có mã nhưng 0 nơi gọi (`SOURCE_VERIFIED`, lệnh ở 5.10; nguồn đầu tiên ghi điều này là `nguon/01-LUONG-ROADMAP-EAIS.md` §2.2);
- route AGENT, TOOL, WORKFLOW, DIRECT_LLM: chưa nối, bị chặn **lúc nạp pack**: ý định khai route chưa cài thì pack không nạp được (`core/tenant/pack.go:196` → `intelligence/intent/intent.go:206-207`; `TestLoadPackRouteChuaCaiBiChan`, `core/tenant/route_chua_cai_test.go:10`); `core/pipeline/ask.go:318-321` chỉ là lưới thứ hai (trả `FaultCode` nếu lọt tới đó).

**Cổng ép một phần điều đó là lớp cứng** (keyword 14): `TestKhongCoDuongGoiModelThat` (`cmd/eais/unit_test.go:200-217`) giữ "chỉ 4 hàm dựng, mỗi hàm một vai"; nó **không** soát model được dùng ở bước nào (`cmd/eais/unit_test.go:207-208`), nên danh sách "không bao giờ" ở trên do thiết kế giữ, không do cổng này. Cổng làm ba việc:
- đọc cây cú pháp của mọi tệp không-test trong `cmd/eais`;
- chỉ cho dùng 4 hàm dựng, **mỗi hàm đúng vai của nó** (`NewAnswerer` chỉ nhận cấu hình `"ANSWER"`…);
- cấm chuỗi biến môi trường của model, khoá API, điểm cuối giao thức model.

TN2 chạy cổng này và phá thử nó.

**Sửa lại bản đồ cũ.** `README.md` mục 1.3 từng ghi "model chỉ có ở 2 chỗ: S4 và S8". Thiếu S6: nhúng và xếp lại **cũng là model**, chỉ là model khác loại (keyword 09). Đã sửa (5.11).

**Mặc định trong repo:** pack tham chiếu construction không bật vai model nào; pack mẫu `examples/01-knowledge-base` bật `knowledge_fallback` (`examples/01-knowledge-base/pack/intents.yaml:5`), tức cổng phía pack của lớp viết lại và dò dự phòng S4. Repo **có** test cho các vai ở chế độ bật, chạy với máy model giả: `TestSinhCauModelBatTheoPack` (`cmd/eais/sinh_cau_model_test.go:169`), `TestVietLaiQuaApp` (`cmd/eais/viet_lai_test.go:75`); chạy 09/11 ở gốc repo: `ok`. Còn thiếu là chạy với model **thật**, không phải thiếu test.

#### 5.2.3 Bốn luồng, mỗi luồng ghép keyword nào

| Luồng | Đi qua (`tệp:dòng` @`f24c0e9`) | Keyword lắp vào |
|---|---|---|
| **(a) Hỏi số liệu** | S0 `ask.go:117` → S1 `:121` → S2 `:133` → S3 `:137` → S4 `:144` → S5 `:191` → route số liệu `:280` → S6 `:496` → S7 `:509` → S8 mẫu `:646` → S9 `:658` → S10 `:359` | 03 (đọc số, S9) · 06 (S4 luật) · 07 (S1, S5, RLS) · 05 (S6 là "tool" tất định) · 08 (vết) |
| **(b) Hỏi tri thức** | như (a) tới S5 → route tri thức `ask.go:301` → S6 `:708` (lọc tenant + quyền trước khi chấm) → S7 `:754` → S8 `:786` → S9 `:812` → S10 | 09 (nhúng) · 10 (RAG, biết im) · 02 (giữ `knowledgeK = 3` đoạn, `:40-41`) · 01, 04 (S8 gọi model) · 03, 08 (S9) · 11 (mỗi vai một giá) |
| **(c) Lệnh ghi** | C0 → C1 → C2 → C3 → C4 → C4b → C5 → C6 → C7 (`pipeline.go:56-59`) | 05 (cả chuỗi) · 07 (C1, C4) · 08 (C7 đọc lại là bằng chứng) · 12 (nếu chuỗi này chạy trong vòng agent) |
| **(d) Nạp dữ liệu** | đọc → quan sát hoặc cách ly → chống trùng → xoá rồi nạp lại dữ liệu **của tenant đó** trong **một** giao dịch (`platform/pgstore/load.go:125`, `:138-143`, `:144-161`) → nhúng nếu bật (`vector.go:53`) | 03 (đọc số khi nạp) · 07 (`DELETE … WHERE tenant_id = $1`, dù RLS đã lọc) · 09, 10 (nhúng, cắt đoạn) |

**Ngoài bốn luồng** (`nguon/01-LUONG-ROADMAP-EAIS.md` §4, mức `DOC_CLAIM` trừ chỗ ghi):
- **cầu chat** `cmd/chatbridge`: 6 đường; chỉ 2 đường gọi `/v1/ask`. Đường ảnh, câu cố định, chế độ mặc định gọi thẳng model và chân dự phòng **đi vòng lõi**;
- kho báo cáo ngày `execution/reports`: có mã, **chưa nối** vào binary;
- WORKFLOW, EVENT: 0 mã (`git ls-tree` ở TN3 chỉ dò tên thư mục, nên là `SOURCE_VERIFIED` một phần; đã mở `core/contracts/contracts.go:197`, xem 5.6).

#### 5.2.4 Mười bốn mảnh nằm ở đâu

| Keyword | Mảnh | Trong EAIS |
|---|---|---|
| 01 LLM | đoán token, chỉ đề xuất | 4 vai ở 5.2.2; S8 tri thức |
| 02 Context window | cửa sổ có hạn, giữa bị bỏ sót | S7 giữ 3 đoạn (`ask.go:40-41`) |
| 03 Hallucination | số bịa, chủ thể bịa | S2 đọc số; S9 ràng 6 chiều số liệu; tri thức cấm lượng nghiệp vụ từ tài liệu (`ask.go:835`) |
| 04 API | gọi model qua giao thức | `intelligence/models`; tên hãng chỉ ở biến môi trường |
| 05 Tool calling | model đề xuất, code chạy | S6 số liệu; C0–C7 |
| 06 Router / Jev | luật trước, model sau | S4 `intent.go:410`; S5 `router.go:139` |
| 07 Multi-tenant | tenant từ token, RLS | S1; `tenanttx.go:22-31`; từ chối vai bỏ qua RLS (`pgstore.go:55-61`) |
| 08 Eval | người chấm ≠ người làm; đọc lại | vết S10; C7; CI đỏ khi có SKIP ngoài danh sách cho phép 4 test (`ci.yml:89-90`) |
| 09 Embedding | vector, cosine | `semantic.go:85-96`; bảng `document_vectors` |
| 10 RAG | lọc quyền trước, biết im | `rag.go:777`, `:853-858`; RRF `semantic.go:51-52` |
| 11 Compute-aware | tiền trên câu đúng | mặc định 0 lời gọi; `countUsage` (`app.go:562-572`) |
| 12 Agent | vòng lặp có phanh | route AGENT chưa nối: pack khai nó thì không nạp được (`intent.go:206-207`); `ask.go:318-321` là lưới thứ hai |
| 13 MCP | ổ cắm chuẩn | không có (cổng đóng, `CLAUDE.md` §19) |
| 14 Skills & Harness | build bằng agent có cổng | luồng L10; CI; `TestKhongCoDuongGoiModelThat` |

#### 5.2.5 Năm chặng lịch sử, và vì sao "thu lại" là đúng

**Năm chặng** (tệp hiểu 1 §1; số commit đo lại ngày 06/11 bằng `git log --format=%ad` trên `f24c0e9`):

| Chặng | Ngày | Việc | Commit |
|---|---|---|---|
| 1. Ra đời | 19–20/10 | một bài: báo dầu "4k" qua chat; lõi tất định S0–S10, model chỉ diễn đạt, chỉ QUERY | 45 (20/10); mã đầu `977168c` |
| 2. Nở ra | 21–23/10 | roadmap "phạm vi rộng nhất": 7 mặt phẳng, 11 luồng, Phase 0–10; đổi tên 4 lần; nhiều nhánh song song | 119 · 122 · **355** |
| 3. Thu lại | 24–25/10 | audit ⇒ **ADR-0013**: kiến trúc tham chiếu = lõi kiểm soát + module tuỳ chọn + case study; Fuel xuống case study | 178 · 3 |
| 4. Áp cho tenant thật | 26–30/10 | mở model ở S8, cầu chat, truy hồi lai theo pack | 1 · 12 · 3 · 4 · 4 |
| 5. Vấp | 31/10–05/11 | vá ở cây chưa commit; gốc G1–G4; dừng để audit lại | 0 commit trên `main` |

**Vì sao thu lại đúng** (ADR-0013 "Bối cảnh", `docs/adr/0013-dinh-nghia-san-pham-vnext.md:17-24`, đo ở `3f1bf7e`):
- định nghĩa ghi "nền tảng multi-tenant", nhưng repo chỉ có **một** pack;
- Fuel đạt **0/7** cổng trên bộ giữ lại độc lập;
- **0** dòng mã chế độ tích hợp; **0** người dùng ngoài;
- tên hướng sản phẩm đổi **4 lần trong 4 ngày**;
- trong khi phần chín nhất là **lõi kiểm soát**: tenant từ danh tính, quyền đóng mặc định, RLS FORCE, kiểm đầu ra, vết bền, lệnh có đọc lại.

Nói theo QIT: giữ phần đã **chứng minh** được, cắt phần mới là **chữ**. Phạm vi phải đi sau bằng chứng, không đi trước (P7).

**Chặng 5 lặp lại lỗi của chặng 2, ở chỗ khác:** chặng 2 nở **tài liệu** đi trước mã; chặng 5 nở **cầu chat** đi vòng lõi. Cả hai là một mảnh lớn lên ngoài vỏ đã chứng minh. Bài học chi tiết ở keyword 17.

#### 5.2.6 Mười một luồng L0–L10: hiện có, và đích

**Hai hệ mã khác nhau:** **luồng** EAIS ghi `luồng L4`; **bài** lab ghi `bài L4.1` (`README.md` mục 1.5).

| Luồng | Là gì | Hiện có @`f24c0e9` | Đích (DD §5–§6) |
|---|---|---|---|
| L0 | đưa AI vào một việc (cổng 9 câu trước khi làm) | áp một phần cho bài dầu; câu 1 và 8 chưa qua | mọi việc qua cổng |
| L1 | dữ liệu: nạp, chuẩn hoá, cách ly | có mã; nạp **thay trọn** dữ liệu tenant | nạp thêm, không cộng đôi (Phase 0a) |
| L2 | **hỏi** S0–S10 | có mã | qua CỔNG TRƯỚC AI |
| L3 | **làm** C0–C7 | có mã, **đúng một** lệnh `open_discrepancy_ticket` | nhiều lệnh có kiểm |
| L4 | WORKFLOW | **0 mã**; pack khai route này thì không nạp được (`intent.go:206-207`) | điều tra → duyệt → đóng, người trong vòng |
| L5 | EVENT | **0 mã** | sự kiện nạp, vượt ngưỡng, đính chính |
| L6 | RAG | có mã; lai bật theo pack | RAG-0…8; agentic RAG còn đóng |
| L7 | kiểm soát (quyền, tenant, cổng) | một phần; **chưa có xác thực thật**: `serve` chỉ chạy `-dev`, chỉ nghe loopback (`cmd/eais/main.go:182-189` gọi `checkListenAddr`; điều kiện ở `cmd/eais/auth.go:129-141`) | xác thực thật, hạn mức, ngân sách |
| L8 | chứng minh (đo, đột biến, cổng) | CI có PG, SKIP ngoài danh sách cho phép thì đỏ; MVP chưa ra | M1–M5 đạt |
| L9 | vận hành | một phần | HA, sao lưu |
| L10 | điều phối chủ dự án ↔ agent build | đang chạy (keyword 14) | — (không phải tính năng sản phẩm) |

Nguồn bảng: `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` 6.5 và `nguon/01-LUONG-ROADMAP-EAIS.md` §2.2. Ba chỗ đã kiểm trong mã: L4/L5 0 mã (TN3), C0–C7 (`pipeline.go:56-59`), `serve` chỉ `-dev` (`cmd/eais/main.go:182-189`).

**MVP** (`docs/STATUS.md:37`): "CHƯA RA"; dòng đó kê M1–M4, chưa khối nào ra (số 0/5 khối M1–M5 lấy từ tệp hiểu 1, `DOC_CLAIM`, tài liệu EAIS không ghi đúng chữ "0/5"). Ví dụ M1 vế đọc vết 78,9 % < 90 % (số của tài liệu, chưa đo lại).

**Đo lại 06/11:** tệp hiểu 1 (05/11) ghi "24 commit chưa push". Hôm nay `origin/main` là `a16ff7d`, và `git rev-list --count origin/main..f24c0e9` ra **0**: mã `f24c0e9` đã có trên origin. Đây là lý do mọi số trong lò phải ghi **ngày đo**.

#### 5.2.7 P1–P10, mỗi nguyên lý một ca thật

`CLAUDE.md` EAIS §10 (`CLAUDE.md:373-569`). Ca thật lấy từ mã và lịch sử, không lấy ví dụ bịa:

| Nguyên lý | Ca thật trong EAIS |
|---|---|
| **P1** Model ≠ System (`CLAUDE.md:375`) | chặng 4: phần trả lời "tốt nhất" làm ở cầu chat bằng model, không có vết, không qua S9. Model đã thành "hệ thứ hai" |
| **P2** vỏ tất định (`CLAUDE.md:392`) | luồng (a), (c), (d): 0 lời gọi model (TN2: 18 ca con của `TestHoiDauCauDuong` chạy không model) |
| **P3** đầu ra model là đề xuất (`CLAUDE.md:424`) | S8 tri thức → S9 kiểm trước khi giao (`ask.go:792` → `:832-850`); TN1 ca "model bịa" |
| **P4** sự thật từ nguồn có thẩm quyền (`CLAUDE.md:437`) | 4 con số của một ca dầu: kho 3.850 / đội báo 4.000 / cảm biến 3.782 / hoá đơn 4.100 là **4 nghĩa**, không phải 4 phiên bản (TN2, ca con "kho xuất, phiếu kho thắng ERP lệch") |
| **P5** mơ hồ phải lộ ra (`CLAUDE.md:451`) | "máy 03" mơ hồ thì hỏi lại kèm ứng viên; nguồn ngang thẩm quyền thì chuyển người (TN2, hai ca con) |
| **P6** chung nền ≠ chung dữ liệu (`CLAUDE.md:467`) | tenant từ token (S1); RLS; `DELETE … WHERE tenant_id = $1` dù RLS đã lọc (`load.go:139-140`) |
| **P7** phức tạp phải có bằng chứng (`CLAUDE.md:495`) | ADR-0013 thu lại (5.2.5); agent, MCP vẫn đóng |
| **P8** truy được mọi kết quả (`CLAUDE.md:510`) | vết S0–S10; ghi vết hỏng thì không giao câu. Vi phạm thật: bot chạy binary dựng từ cây chưa commit, không truy về commit (tệp hiểu 1 §0) |
| **P9** benchmark ≠ chất lượng nghiệp vụ (`CLAUDE.md:529`) | bộ ca WIN đạt 117/117 (`README.md:26` @`f24c0e9`) mà Fuel vẫn 0/7 cổng trên bộ giữ lại độc lập (`ADR-0013:19-21`; số này đo ở commit `3f1bf7e`, khác commit của số 117/117) |
| **P10** gỡ theo tầng trước khi đổi model (`CLAUDE.md:544`) | ROADMAP-RAG: truy hồi đúng 83/92 mà chỉ 7/92 tới S8; tầng sai đầu tiên là ROUTER (`docs/ROADMAP-RAG.md:571-576`, keyword 06) |

#### 5.2.8 Cổng năng lực đóng, và ai ký độ chính xác

**Cổng năng lực mặc định đóng** (`CLAUDE.md` §19, `CLAUDE.md:853`; roadmap cũ 6.3):
- agent, MCP, reranker, cache, fine-tune chỉ mở khi có **lỗi đo được** và **ca có tên**;
- ca thật **mở**: 4 vai model, mỗi vai mở bằng một quyết định có tên (D-RAG-06, -08, -09). Mỗi lần mở, cổng `TestKhongCoDuongGoiModelThat` được **nới theo đúng quyết định đó**: 3 commit cho 4 vai, nhúng và xếp lại mở cùng D-RAG-09 (`nguon/01-LUONG-ROADMAP-EAIS.md` §3, `DOC_CLAIM`);
- ca thật **đóng**: pack khai route AGENT thì bị từ chối lúc nạp (ý định khai route chưa cài: `intent.go:206-207`; `unmatched_route` chưa cài: `core/tenant/pack.go:311-313`; test `TestLoadPackRouteChuaCaiBiChan` PASS thử AGENT qua `unmatched_route`); MCP 0 dòng (keyword 13); agentic RAG đóng vì cổng RAG-8 chưa đạt (`ROADMAP-RAG.md:534-540`, keyword 12).

**Nhưng cổng cũng đã bị vượt** (`nguon/01-LUONG-ROADMAP-EAIS.md` §5.1 A2): D-AI-00 ghi "không lời gọi model trả tiền trước khi CỔNG TRƯỚC AI đạt", trong khi 4 vai đã mở lúc M5 vẫn chưa đạt. Không có dòng nào ghi quan hệ giữa hai quyết định này. Cổng chỉ thật khi mọi lần mở đều **đi qua** nó (keyword 14, 5.2.7).

**Ai ký độ chính xác.** Cổng QuânIT câu 8 (`docs/ROADMAP-DAY-DU.md:108`): "Ai cam kết độ chính xác?", qua cổng khi **có người nghiệp vụ ký** mức độ chính xác.

🎙 QIT: *"ai là người chịu trách nhiệm"* (`qit/04:22`).

- Việc dính tiền (đối soát dầu) thì "đúng bao nhiêu % mới được dùng" là quyết định **nghiệp vụ**, không phải của kỹ sư hay của model.
- Ở EAIS: chưa có người nghiệp vụ (D-RM-03). `docs/STATUS.md:39` ghi "Trên dữ liệu giả lập, chưa có người nghiệp vụ duyệt".
- Hệ quả: mọi con số ĐẠT trong repo chỉ đúng trên **dữ liệu giả lập**. Đó là lý do câu 8 của cổng chưa qua, và là chỗ trống lớn nhất của L0.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: 4 vai là của `cmd/eais` @`f24c0e9`; cầu chat `cmd/chatbridge` có đường gọi model riêng, ngoài cổng `TestKhongCoDuongGoiModelThat`.
- 5.2.5: "thu lại là đúng" dựa trên số của báo cáo audit đo ở `3f1bf7e`, chưa đo lại.
- 5.2.6: trạng thái L0–L10 là ảnh chụp 05–06/11/2026; đổi theo commit.
- 5.2.7: ca thật là ví dụ minh hoạ nguyên lý, không phải đo tần suất vi phạm.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "EAIS là một hệ RAG." | RAG là **một** luồng (b) trong bốn; ba luồng kia 0 lời gọi model (`CLAUDE.md` §12: "RAG là capability, không phải EAIS"). |
| 2 | "Model chỉ ở S8." | 4 vai ở S4, S6, S8 và lúc nạp; đều tắt mặc định (5.2.2). |
| 3 | "Có mã là luồng xong." | L3 có mã mà bộ P1 mới đạt 153/157 (4 ca đỏ, hai tiêu chí X1, X5 trượt); MVP chưa ra. Có mã ≠ qua cổng ra (5.2.6). |
| 4 | "Bot thật chạy EAIS." | Phần lớn lượt của bot đi qua cầu chat, vòng lõi (5.2.3). |
| 5 | "Thu phạm vi là lùi bước." | Thu về phần đã chứng minh để mọi bước sau đứng trên bằng chứng (5.2.5, P7). |
| 6 | "Cổng năng lực đóng là cấm dùng model." | Cổng mở được, nhưng mở **từng vai**, có quyết định tên và có test giữ vai (5.2.8). |
| 7 | "Test xanh hết là đúng nghiệp vụ." | Xanh trên dữ liệu giả lập; chưa có người nghiệp vụ ký ngưỡng (5.2.8, P9). |

### 5.4 Nối với keyword trước và sau

- **Trước:** 01–14, mỗi keyword một hàng ở 5.2.4.
- **Sau:**
  - **16 Mindset build:** trước khi thêm mảnh thứ 15, hỏi Q1 "đúng bài toán chưa, có cần AI không" (QIT), Q3 "hai bên cùng một bức tranh chưa" (TD).
  - **17 Kinh nghiệm:** các ca hỏng ở 5.2.5 và 5.2.8 (cầu chat mọc ngoài vỏ, cổng bị vượt, đo không cùng câu) rút thành luật.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Ba thí nghiệm:
- TN1 lắp lại các mảnh bằng Go, tất định;
- TN2 chạy test **thật** của EAIS;
- TN3 là giấy bút, cộng vài lệnh `git` để đối chiếu.

**Làm TN3 trước khi đọc 5.1.**

#### Thí nghiệm 1 (Go): EAIS thu nhỏ, đếm lời gọi model

- **Mục tiêu:** thấy cùng một khung S0 → S10 mà mỗi đường gọi model khác nhau, và các lớp vỏ (tenant, quyền, S9, biết im) chặn được gì.
- **Mã:** `lab/kw15/ghep/` (`main.go`: luồng S0 → S10; `ca.go`: model giả và 8 ca).
  - Bốn token: kỹ sư tenant A, lái xe tenant A (không có `metrics.read`), kỹ sư tenant B, kế toán tenant A (chỉ `metrics.read`).
  - S4 bằng luật; S5 kiểm quyền; số liệu dựng câu bằng mẫu; tri thức lọc tài liệu của tenant trước, không có đoạn đủ ý thì im; S9 so số trong câu trả lời với số trong bằng chứng.
  - Model là hàm giả: "tốt" chép ý từ đoạn, "bịa" thêm một con số.
  - 8 câu mẫu; test: số liệu không gọi model (model giả gọi là `t.Fatal`), tenant từ token không từ thân, quyền kiểm ngoài model, S9 chặn số bịa, biết im không gọi model; ca mơ hồ: câu không khớp luật nào, hay khớp cả hai ý định ("đổ bao nhiêu, quy trình duyệt thế nào?"), thì HỎI LẠI, 0 lời gọi model. Bản trước xếp câu hai ý định vào SỐ LIỆU mà không báo; đột biến bỏ nhánh này làm test đỏ (đã chạy 09/11).
- **Đoán trước:** 8 câu, bao nhiêu lời gọi model? Câu nào bị chặn, ở bước nào?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): đúng 2 / 8 lời gọi model và câu bịa bị S9 chặn ⇒ hiểu hình dạng hệ; số lời gọi khác ⇒ đọc lại 5.2.2.
- **Lưu:** đầu ra thô vào `lab/runs/kw15-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw15/ghep | tee runs/kw15-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw15/ghep | tee -a runs/kw15-tn1.txt
  ```
- **Vế đỏ:** làm từng đột biến, mỗi lần chỉ một, gỡ bằng bản sao: Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw15-s9-bia`, `dotbien:kw15-s9-chan-oan`, `dotbien:kw15-tenant`, `dotbien:kw15-quyen`, `dotbien:kw15-hai-y`.
  1. bỏ S9 ở nhánh tri thức (`kw15-s9-bia`); cho S9 chặn mọi câu (`kw15-s9-chan-oan`: câu của model tốt bị chặn oan);
  2. lấy tenant từ thân (`kw15-tenant`; bảng thay vô điều kiện, nên ngoài `TestTenantTuTokenKhongTuThan` còn đỏ cả `TestSoLieuKhongGoiModel`);
  3. bỏ kiểm quyền ở S5 (`kw15-quyen`);
  4. bỏ luật "hai ý định thì hỏi lại" (`kw15-hai-y`).

  Mỗi đột biến phải làm **test đã khai** đỏ, và đỏ vì **lý do nghiệp vụ**, không vì lỗi biên dịch. Cổng chạy riêng test đã khai, nên chưa kiểm "không test nào khác đỏ".

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
hỏi số                           SỐ LIỆU   model=0  Máy 03 đã xuất 3850 lít (nguồn: phiếu kho).
tenant B ghi tenant A vào thân   SỐ LIỆU   model=0  Máy 03 đã xuất 120 lít (nguồn: phiếu kho).
lái xe hỏi số                    TỪ CHỐI   model=0  lái xe không có quyền metrics.read
hỏi quy trình, model tốt         TRI THỨC  model=1  Theo tài liệu: tắt máy trước 5 phút rồi mới mở nắp bình. [trích: Đổ dầu máy phát: tắt máy trước 5 phút rồi mới mở nắp bình.]
hỏi quy trình, model bịa         TRI THỨC  model=1  S9 chặn: số 4100 không có trong bằng chứng
hỏi quy trình không có           TRI THỨC  model=0  tài liệu không có nội dung này
câu mơ hồ                        HỎI LẠI   model=0  anh muốn hỏi số liệu, hay hỏi quy trình?
câu rỗng                         TỪ CHỐI   model=0  câu hỏi rỗng hoặc quá dài

tổng lời gọi model: 2 / 8 câu
```

Ba đột biến lúc viết, mỗi cái `rc=1`, gỡ xong `rc=0`:

| Đột biến | Test đỏ | Lý do in ra |
|---|---|---|
| bỏ S9 nhánh tri thức | `TestS9ChanSoBia` | câu "khoảng 4100 lít" được giao kèm trích dẫn |
| tenant lấy từ thân | `TestTenantTuTokenKhongTuThan` | tenant B đọc được 3850 của tenant A |
| bỏ kiểm quyền | `TestQuyenKiemNgoaiModel` | lái xe đọc được số liệu |
</details>

<details><summary>Giải thích</summary>

- **2/8** câu gọi model, cả hai ở nhánh tri thức có đoạn đủ ý. Câu tri thức **không** có đoạn đủ ý thì im **trước** khi gọi model: biết im vừa đúng vừa rẻ (keyword 10, 11).
- Câu "model bịa" **có** gọi model (tốn tiền) nhưng không tới người hỏi. S9 là lớp chặn cuối, không phải lớp tiết kiệm.
- Câu tenant B ghi "a" vào thân vẫn ra số của B: S1 không đọc thân. Đột biến 2 cho thấy chỉ một dòng "tiện tay" là rò dữ liệu chéo tenant.
- Đây là **mô phỏng hình dạng**, không phải EAIS. Bộ đọc số ở đây chỉ bắt chữ số liền nhau; "4k", "4.000", số mơ hồ cần bộ đọc ở `lab/kw03/kiemso` (đã ghi chú `shortcut` trong mã).
</details>

#### Thí nghiệm 2 (EAIS thật): hai test đầu–cuối và một cổng

- **Mục tiêu:** thấy các khẳng định ở 5.2 là **test chạy được** trong repo EAIS, không phải lời kể.
- **Cố định:** mã EAIS ở cây làm việc (ghi `git rev-parse --short HEAD` vào khối `SO.md`); `tệp:dòng` của tệp này đối chiếu ở `f24c0e9`. Go theo `toolchain` trong `go.mod` của EAIS (go1.26.4): **không** đặt `GOTOOLCHAIN=local` ở đây, vì đó là cho lab (go 1.22.2), còn EAIS đòi go ≥ 1.26 (đo 09/11: đặt vào thì `go test` dừng ngay với `go.mod requires go >= 1.26.0`).
- **Thay đổi:** Vế đỏ thêm đúng một dòng vào `cmd/eais/app.go` của bản chép.
- **Cỡ mẫu:** n = 1 lần mỗi lệnh; test không gọi mạng nên tất định (đo 09/11: chạy hai lần, đầu ra bỏ thời gian giống nhau, 18 ca con PASS). Chỉ đo trên một máy: **SMOKE** cho câu "chạy được ở mọi máy".
- **Chi phí:** 0 lời gọi trả phí, không cần mạng (test không gọi model); trần **3** lần chạy `go test` (hai lệnh ở Làm, một ở vế đỏ).
- **Dọn:** không sửa cây EAIS; Vế đỏ chạy trên bản `git archive` ở thư mục nháp `$D`, để lại đó, không xoá trong kịch bản.
- **Làm** (ở thư mục gốc repo EAIS; không đặt `GOFLAGS=-mod=mod`):
  ```bash
  OUT="$PWD/docs/sources/lo-luyen/lab/runs/kw15-tn2.txt"
  go test -count=1 -run 'TestHoiDauCauDuong' -v ./tenants/construction/ | grep -E '^(=== RUN|--- |ok)' | tee "$OUT"
  go test -count=1 -run 'TestKhongCoDuongGoiModelThat$' -v ./cmd/eais/ | tee -a "$OUT"
  ```
- **Đọc:** tên 18 ca con của `TestHoiDauCauDuong` (`tenants/construction/construction_test.go:74`). Mỗi ca ứng với một nguyên lý nào ở 5.2.7?
- **Vế đỏ** (cho cổng): **không** sửa cây EAIS. Chép mã ra chỗ khác rồi cài một đường gọi model sai vai:
  ```bash
  D=<thư mục nháp mới>; mkdir "$D" && git archive f24c0e9 | tar -x -C "$D" && cd "$D"
  printf '\n// ĐỘT BIẾN: dựng model trả lời bằng cấu hình của vai khác\nvar _, _ = models.NewAnswerer(models.ServiceFromEnv("REWRITE"))\n' >> cmd/eais/app.go
  go test -count=1 -run 'TestKhongCoDuongGoiModelThat$' ./cmd/eais/ | tee -a "$OUT"
  ```
- **Đoán trước:** cổng đỏ vì lý do gì?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cổng đỏ vì dựng model sai vai ⇒ cổng thật; đỏ vì `build failed` ⇒ đột biến hỏng, sửa cho biên dịch được rồi chạy lại.
- **Lưu:** đầu ra thô vào `lab/runs/kw15-tn2.txt` (đã che khoá và dữ liệu khách).

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

Lượt chạy lại 09/11 (`go1.26.4`, cây `fe5d89e`; `git diff --stat f24c0e9 HEAD` ngoài `docs/sources` chỉ đổi `.gitignore`, `architecture_test.go` và hai tệp tài liệu). Đầu ra thô của hai lệnh ở Làm (ca con PASS in thụt lề nên `grep '^--- '` không giữ):

```text
=== RUN   TestHoiDauCauDuong
=== RUN   TestHoiDauCauDuong/kho_xuất,_phiếu_kho_thắng_ERP_lệch
=== RUN   TestHoiDauCauDuong/đội_báo_cộng_hai_tin
=== RUN   TestHoiDauCauDuong/cảm_biến
=== RUN   TestHoiDauCauDuong/hoá_đơn
=== RUN   TestHoiDauCauDuong/câu_chung_chung_là_kho_xuất
=== RUN   TestHoiDauCauDuong/dự_án_gộp_máy_con_theo_tháng
=== RUN   TestHoiDauCauDuong/chênh_lệch_là_phép_tính
=== RUN   TestHoiDauCauDuong/phiếu_kho_ghi_khối_đổi_về_lít
=== RUN   TestHoiDauCauDuong/số_ước_lượng_phải_lộ_ra
=== RUN   TestHoiDauCauDuong/không_có_dữ_liệu_thì_nói_không_có
=== RUN   TestHoiDauCauDuong/thiếu_máy/dự_án_thì_hỏi_lại
=== RUN   TestHoiDauCauDuong/máy_03_mơ_hồ_thì_hỏi_lại_kèm_ứng_viên
=== RUN   TestHoiDauCauDuong/nguồn_ngang_thẩm_quyền_thì_chuyển_người
=== RUN   TestHoiDauCauDuong/kỹ_sư_ngoài_phạm_vi_bị_chặn
=== RUN   TestHoiDauCauDuong/kỹ_sư_dự_án_cha_thì_xem_được_máy_con
=== RUN   TestHoiDauCauDuong/lái_xe_không_có_quyền_đọc_số_liệu
=== RUN   TestHoiDauCauDuong/ngoài_phạm_vi
=== RUN   TestHoiDauCauDuong/chào_hỏi
--- PASS: TestHoiDauCauDuong (0.09s)
ok  	github.com/luannt2002/enterprise-ai-control-layer/tenants/construction	0.098s
=== RUN   TestKhongCoDuongGoiModelThat
--- PASS: TestKhongCoDuongGoiModelThat (0.01s)
PASS
ok  	github.com/luannt2002/enterprise-ai-control-layer/cmd/eais	0.021s
```

Phá thử cổng trên bản `git archive f24c0e9` ở thư mục nháp, chạy lại 09/11, đầu ra thô:

```text
--- FAIL: TestKhongCoDuongGoiModelThat (0.01s)
    unit_test.go:271: app.go:671:12: models.NewAnswerer chỉ được dùng đúng dạng New<Vai>(ServiceFromEnv("<VAI>")) của roleOf
    unit_test.go:271: app.go:671:31: models.ServiceFromEnv chỉ được dùng đúng dạng New<Vai>(ServiceFromEnv("<VAI>")) của roleOf
FAIL
FAIL	github.com/luannt2002/enterprise-ai-control-layer/cmd/eais	0.022s
FAIL
```

Lần phá đầu lúc viết dùng `var _ = …` (một giá trị) nên **không biên dịch**: đỏ vì `build failed`, lượt đó bị bỏ. Sửa thành `var _, _ = …`, chạy `go vet` qua, rồi mới có lượt đỏ đúng lý do ở trên. Đúng cái bẫy đã ghi ở keyword 14, TN1.
</details>

<details><summary>Giải thích</summary>

- `TestHoiDauCauDuong` chạy luồng (a) **trong bộ nhớ, không model**, cho 18 ca: bốn nghĩa của một con số (P4), phép tính chênh lệch (P2), số ước lượng phải lộ ra (P5), hỏi lại (P5), chuyển người (P5), quyền theo vai và phạm vi (P6).
- Cổng `TestKhongCoDuongGoiModelThat` là **lớp cứng** của nguyên lý "model chỉ ở 4 vai": thêm một hàm dựng model mới, hay dựng sai vai, là CI đỏ, không phải nhờ ai nhớ. Dùng lại model đã dựng ở một bước khác thì cổng **không** bắt (chính cổng ghi giới hạn này, `unit_test.go:207-208`).
- Nhưng cổng tự ghi giới hạn của nó: "Cổng KHÔNG soát: kết quả hàm dựng được đem đi đâu trong app" (`unit_test.go:207-208`). Và cổng chỉ soát `cmd/eais`, **không** soát `cmd/chatbridge` (có test riêng `TestKhongCoDuongGoiModelThatCauChat`, `:309`, lúc viết chưa đọc thân). Biết cổng **không** chặn gì cũng quan trọng như biết nó chặn gì.
</details>

#### Thí nghiệm 3 (giấy bút + `git`): vẽ lại cả hệ, rồi đối chiếu

- **Mục tiêu:** AC1, AC2, AC4 bằng tay, không nhìn.
- **Làm:**
  1. Tờ giấy trắng, 15 phút: vẽ 4 luồng, S0 → S10 hai nhánh, C0 → C7. Mỗi bước ghi keyword nuôi nó.
  2. Tô một màu cho chỗ model **có thể** có, ghi vai; tô màu khác cho chỗ **không bao giờ**.
  3. Bên cạnh, viết 11 luồng L0–L10, mỗi luồng một chữ: **có mã / một phần / 0 mã**.
  4. Chụp vào `SO.md`. **Rồi** mới đọc 5.1 và 5.2.2, ghi chỗ vẽ sai.
  5. Đối chiếu ba chỗ bằng lệnh (ở thư mục gốc repo EAIS):
     ```bash
     OUT=docs/sources/lo-luyen/lab/runs/kw15-tn3.txt
     git ls-tree -r --name-only f24c0e9 | grep -iE 'workflows?/|events?/' | tee "$OUT"   # L4, L5 có mã không?
     git show f24c0e9:execution/commands/pipeline.go | sed -n '56,59p' | tee -a "$OUT"     # C0–C7 có mấy bước?
     git grep -n 'NewEmbedder\|NewReranker\|NewRewriter\|NewAnswerer' f24c0e9 -- cmd/eais/app.go | tee -a "$OUT"   # mấy vai model?
     ```
- **Đoán trước:** anh sẽ quên S6 nhánh tri thức có model không? Quên C4b không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): quên S6 nhánh tri thức hay C4b ⇒ đọc lại keyword 09–10 hay 05 trước khi sang 16; vẽ đủ cả hai và ba lệnh khớp bản vẽ ⇒ sang 16.
- **Lưu:** đầu ra thô vào `lab/runs/kw15-tn3.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** không áp dụng (giấy bút). Đối chiếu thay thế là ba lệnh `git` ở bước 5: kết quả lệnh khác bản vẽ thì bản vẽ sai.

<details><summary>Đầu ra lệnh lúc viết</summary>

Đầu ra thô ba lệnh ở bước 5, chạy lại 09/11:

```text
.github/workflows/ci.yml
var stages = [numStages]struct{ code, name string }{
	{"C0", "accept"}, {"C1", "tenant"}, {"C2", "understand"}, {"C3", "params"}, {"C4", "permission"},
	{"C4b", "ledger"}, {"C5", "rules"}, {"C6", "write"}, {"C7", "verify"},
}
f24c0e9:cmd/eais/app.go:139:		r, err := models.NewRewriter(models.ServiceFromEnv("REWRITE"))
f24c0e9:cmd/eais/app.go:154:		g, err := models.NewAnswerer(models.ServiceFromEnv("ANSWER"))
f24c0e9:cmd/eais/app.go:200:	e, err := models.NewEmbedder(models.ServiceFromEnv("EMBED"))
f24c0e9:cmd/eais/app.go:206:		r, err := models.NewReranker(models.ServiceFromEnv("RERANK"))
```

(Dòng đầu là tệp CI, không phải WORKFLOW của EAIS: lệnh đầu chỉ trả đúng một dòng đó. Tệp `docs/tenants/construction/04-workflow-map.md` có ở `f24c0e9` nhưng **không** khớp mẫu `workflows?/` vì tên nó không có dấu `/` sau chữ workflow. Bản trước của tệp này ghi lệnh trả cả tệp đó: một đầu ra không hề xảy ra, soát vòng 2 bắt được. Bẫy `grep` theo tên vẫn đứng: 1 dòng khớp là `ci.yml` của CI, phải mở ra mới biết không phải WORKFLOW của EAIS.)
</details>

<details><summary>Giải thích</summary>

- C0–C7 thật ra có **9** bước: thêm C4b sổ lệnh (chống trùng), và C2 có mặt nhưng bỏ qua. Vẽ thiếu C4b là quên keyword 05 (ghi đúng một lần).
- Hay quên nhất là S6 nhánh tri thức: nhúng và xếp lại **là model**. Chính bản đồ `README.md` 1.3 của lò cũng từng quên (5.11).
- So bản vẽ với 5.1: chỗ nào anh vẽ **khác** là chỗ cần đọc lại keyword tương ứng, không phải chỗ cần học thuộc hình.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

| Ý trong keyword này | Ở đâu | Vị trí | Mức |
|---|---|---|---|
| 4 vai model (5.2.2) | hàm dựng trong app | `cmd/eais/app.go:139`, `:154`, `:200`, `:206` | `SOURCE_VERIFIED` |
| S8 model chỉ khi pack + biến môi trường | app | `app.go:133`, `:148-158` | `SOURCE_VERIFIED` |
| nhúng, xếp lại ở S6 và lúc nạp | truy hồi lai | `semantic.go:137`, `:193`; `vector.go:53` | `SOURCE_VERIFIED` |
| cổng "model chỉ ở 4 vai" | test CI | `cmd/eais/unit_test.go:200-217` | `TEST_VERIFIED` (TN2, cả vế đỏ) |
| 18 ca đầu–cuối luồng (a) | test | `tenants/construction/construction_test.go:74` | `TEST_VERIFIED` (TN2) |
| C0–C7 là 9 bước | lệnh | `execution/commands/pipeline.go:56-59` | `SOURCE_VERIFIED` |
| nạp thay dữ liệu tenant trong một giao dịch | kho PG | `platform/pgstore/load.go:125` (mở giao dịch) → `:138-143` (xoá) → `:144-161` (nạp lại) | `SOURCE_VERIFIED` |
| route AGENT / TOOL / WORKFLOW chưa nối | nạp pack; pipeline là lưới thứ hai | `intelligence/intent/intent.go:206-207`, `core/tenant/route_chua_cai_test.go:10`; `core/pipeline/ask.go:318-321` | `TEST_VERIFIED` (`TestLoadPackRouteChuaCaiBiChan`: người viết chạy lại 09/11, `ok`) |
| L4, L5 chưa có xử lý (chỉ có hằng `EntryEvent`, `core/contracts/contracts.go:197`) | cây mã | `git ls-tree` (TN3) chỉ dò tên thư mục: grep ra ít không chứng minh là không có; đã mở `contracts.go` | `SOURCE_VERIFIED` (một phần) |
| `serve` chỉ `-dev`, loopback | CLI | `cmd/eais/main.go:182-189`, `cmd/eais/auth.go:129-141` | `SOURCE_VERIFIED` |
| định nghĩa hiện hành, lý do thu lại | ADR-0013 | `docs/adr/0013-dinh-nghia-san-pham-vnext.md:17-24`, `:32-37` | `SOURCE_VERIFIED` (số trong đó đo ở `3f1bf7e`, chưa đo lại) |
| P1–P10 | hợp đồng vận hành | `CLAUDE.md:375-544` | `SOURCE_VERIFIED` |
| MVP chưa ra; chưa có người nghiệp vụ | trạng thái | `docs/STATUS.md:37`, `:39` | `DOC_CLAIM` |
| cổng QuânIT câu 8 | roadmap | `docs/ROADMAP-DAY-DU.md:108` | `SOURCE_VERIFIED` (lời trong bảng); trạng thái câu 8 chưa qua là `DOC_CLAIM` |
| cầu chat đi vòng lõi | `cmd/chatbridge` | `nguon/01-LUONG-ROADMAP-EAIS.md` §4 | `DOC_CLAIM` (lúc viết chưa đọc `bridge.go`) |

**Luồng EAIS liên quan:** cả 11 luồng L0–L10 (5.2.6); 4 luồng a–d (5.2.3); S0–S10 và C0–C7 (5.1).

### 5.7 Mindset

- 🎙 QIT: *"có khi một số cái chẳng cần ai"* (`qit/03:8`; EAIS dùng câu này ở cổng QuânIT câu 5, `docs/ROADMAP-DAY-DU.md:105`). Ba trong bốn luồng của EAIS không cần AI.
- 🎙 QIT: *"ai là người chịu trách nhiệm"* (`qit/04:22`).
- 🎙 LT: *"The first two actually make CI red, so there's a hard constraint where the agent can't just write crappy code."* (`lt/03:83`). `TestKhongCoDuongGoiModelThat` là đúng loại đó.
- 💬 TD (repo ghi "một anh đi trước", `lt/07:34`): câu đã trả lời thì khép lại. 📝 Người ghi learning-with rút ra từ ý đó (`lt/07:35`, "Bài học tư duy"): thống nhất trên **mô hình tối giản chạy được đầu–cuối** trước khi mở nhánh. Chặng 3 "thu lại" là làm đúng điều đó cho cả repo.
- 💡 Người viết: khi một mảnh mới chạy tốt **ngoài** vỏ (cầu chat), đó là tín hiệu đưa nó **vào** vỏ, có hạn ngày, không phải tín hiệu để vỏ khỏi cần.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q1** (ba luồng không cần AI) · **Q2** (lõi tất định, model ở rìa: 5.2.2) |
| chuỗi Goal-first | **First Principles** (P1–P10) → **Solution & Trade-offs** (mở vai theo pack) |
| 5 năng lực | **Engineering Mindset** (chính: bức tranh cả hệ, P1–P10) · **Agentic Workflow & Harness** (cổng 4 vai model chạy trong CI) · **Verification-Driven Engineering** (TN2: test đầu–cuối và phá cổng). Bốn kỹ thuật deterministic tool execution, model routing, retrieval engineering, compute-aware nằm trong "7 chủ đề" của tệp hiểu 3, không phải 5 năng lực |
| Known / Unknown | *known unknown*: ai ký độ chính xác (chưa có người) · *unknown known*: S6 có model mà bản đồ quên |

### 5.8 Tự kiểm

**Câu 1.** Mặc định (pack trong repo, không đặt biến môi trường), một câu hỏi tri thức gọi model mấy lần? Bật đủ cả 4 vai thì tối đa mấy loại lời gọi cho một ý?

<details><summary>Đáp án</summary>

- **Mặc định: 0.** S8 trích nguyên văn (`app.go:133`, `:148-158`); không có truy hồi lai nên không nhúng.
- **Bật đủ: 4 loại** cho một ý: viết lại câu (S4) · nhúng câu hỏi (S6) · xếp lại (S6) · viết câu (S8). Câu nhiều ý tách tối đa 3 ý (tệp hiểu 1 §9.1), nên số lời gọi nhân lên theo số ý.
- Ngoài ra, mỗi lần nạp thì nhúng mọi đoạn (`vector.go:53`).
</details>

**Câu 2.** Kể 5 chỗ **không bao giờ** có model, và với mỗi chỗ, nói tử huyệt nào sẽ hại nếu đặt model vào đó.

<details><summary>Đáp án</summary>

Ví dụ:
- **S1 tenant:** model đoán tenant ⇒ rò dữ liệu chéo (không tất định);
- **S5 quyền:** "model biết người hỏi" không phải kiểm quyền ⇒ vượt quyền (không tất định);
- **S8 số liệu:** model viết số ⇒ số bịa (bịa);
- **S9:** model chấm model ⇒ tự ưu ái (bịa, keyword 08);
- **C6 ghi:** model quyết ghi ⇒ ghi trùng, ghi sai (không tất định);
- **S4 quyết định ý định:** `Decide` có mà 0 nơi gọi; S4 bằng luật rẻ và kiểm được (tốn compute, keyword 06).
</details>

**Câu 3.** Vì sao ADR-0013 thu phạm vi lại là đúng? Trả lời bằng số, không bằng cảm giác.

<details><summary>Đáp án</summary>

Đo ở `3f1bf7e` (ADR-0013:19-24):
- một pack, nhưng định nghĩa ghi "nền tảng multi-tenant";
- Fuel 0/7 cổng trên bộ giữ lại độc lập;
- 0 dòng mã chế độ tích hợp, 0 người dùng ngoài;
- tên đổi 4 lần trong 4 ngày.

Trong khi lõi kiểm soát đã chín. Giữ phần có bằng chứng, cắt phần chỉ có chữ (P7).
</details>

**Câu 4.** Một người nói "EAIS đã có lệnh ghi, workflow chỉ là thêm vài bước". Trả lời bằng trạng thái thật của L3 và L4.

<details><summary>Đáp án</summary>

- **L3:** có mã C0–C7, nhưng **đúng một** lệnh (`open_discrepancy_ticket`); bộ P1 đạt 153/157, 4 ca đỏ, hai tiêu chí X1, X5 trượt, "M4 chưa ra" (`docs/STATUS.md:58-61`, `DOC_CLAIM`). Có mã ≠ qua cổng ra.
- **L4:** **0 mã**; pack khai route WORKFLOW thì không nạp được (`intent.go:206-207`), `ask.go:318-321` là lưới thứ hai. Workflow cần **trạng thái bền**, chuyển trạng thái hợp lệ, người duyệt trong vòng, phục hồi sau khởi động lại (`CLAUDE.md` §15). Đó là một luồng mới, không phải "vài bước".
- Cổng gốc: pha trước (Phase 1) phải đạt mới mở Phase 2.
</details>

**Câu 5.** Chọn ba nguyên lý trong P1–P10. Với mỗi cái, kể một ca thật trong EAIS mà nguyên lý đó **bị vi phạm** hay **cứu** hệ.

<details><summary>Đáp án</summary>

Ví dụ (5.2.7):
- **P1 bị vi phạm:** cầu chat thành "bộ não thứ hai" bằng model, ngoài vỏ;
- **P8 bị vi phạm:** bot chạy binary từ cây chưa commit;
- **P4 cứu:** 4 con số của một ca dầu là 4 nghĩa; kho thắng ERP nhưng vẫn báo lệch (TN2);
- **P10 cứu:** truy hồi đúng 83/92 mà chỉ 7/92 tới S8 ⇒ lỗi ở ROUTER, không phải ở model.
</details>

**Câu 6.** Bài báo dầu cần "đúng bao nhiêu %" mới được dùng? Ai trả lời câu này?

<details><summary>Đáp án</summary>

- **Không phải kỹ sư, không phải model.** Người nghiệp vụ chịu trách nhiệm về tiền dầu phải **ký** ngưỡng và bộ câu chuẩn (cổng QuânIT câu 8; `qit/04:22`).
- EAIS hiện **chưa có** người đó (D-RM-03; `docs/STATUS.md:39`). Mọi số ĐẠT trong repo chỉ đúng trên dữ liệu giả lập.
- Việc của kỹ sư: đưa ra **số đo** (bao nhiêu % đúng, hỏng kiểu gì, giá bao nhiêu) để người nghiệp vụ ký trên số, không ký trên cảm giác.
</details>

### 5.9 Đọc thêm

- **Trong repo EAIS (@`f24c0e9`):** `CLAUDE.md` §10–§19; `docs/adr/0013-dinh-nghia-san-pham-vnext.md`; `docs/ROADMAP-DAY-DU.md` §4–§6; `docs/STATUS.md`.
- **Trong lò:**
  - tệp hiểu 1 (`~/application/notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md`), §1, §5, §6, §9;
  - `nguon/01-LUONG-ROADMAP-EAIS.md` (bản đồ pha, cổng, mâu thuẫn);
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` tầng 6.
- **Chưa đọc khi viết:** thân `cmd/chatbridge/bridge.go`; thân `TestKhongCoDuongGoiModelThatCauChat`; `docs/01-architecture.md` (tự ghi STALE).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| cầu chat có 6 đường, 4 đường đi vòng lõi | `DOC_CLAIM` | đọc `cmd/chatbridge/bridge.go:109-133` |
| MVP 0/5, M1 đọc vết 78,9 %, P1 153/157 | `DOC_CLAIM` (`docs/STATUS.md`) | chạy lại bộ đo theo lệnh ở báo cáo ca |
| quyết định ý định bằng model: 0 nơi gọi | `SOURCE_VERIFIED` khi soát: `git grep -n 'NewDecider' f24c0e9 -- ':!*_test.go'` chỉ ra định nghĩa ở `intelligence/models/decide.go:38` (grep `Decide(` thì trúng cả phương thức `Decide` khác ở `execution/reports`) | — |
| ba luồng (a), (c), (d) 0 lời gọi model trên **PG thật** | TN2 chỉ chạy luồng (a) trong bộ nhớ | chạy bộ test có PG (`ci.yml:82`); hỏi chủ dự án trước khi dựng PG |
| số trong ADR-0013 (1 pack, 0/7, 4 lần đổi tên) | đo ở `3f1bf7e` bởi báo cáo audit, chưa đo lại | 1 pack: chạy lệnh ghi trong ADR ở `docs/adr/0013-dinh-nghia-san-pham-vnext.md:19` (`git ls-files \| grep 'pack.yaml$'`); 4 lần đổi tên: đối chiếu `docs/history/NAME-EVOLUTION.md:8-12`; 0/7: chạy lại bộ giữ lại (cần quyết của chủ dự án) |
| EAIS thu nhỏ ở TN1 phản ánh đúng hình dạng EAIS | mô phỏng; `TEST_VERIFIED` cho chính nó, không cho EAIS | đối chiếu từng bước TN1 với `ask.go` (TN3) |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw15/ghep`: `TestTriThucChiTaiLieuCuaTenant` (`dotbien:kw15-tai-lieu-tenant`), `TestS0TuChoiDauVao` (`dotbien:kw15-s0-rong`, `dotbien:kw15-s0-dai`).
- dẫn mã `cmd/eais/main.go:182-189`.
- khối đầu ra TN2, TN3 nay là đầu ra thô, chạy lại 09/11.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw15/ghep`: test S1 token lạ (`dotbien:kw15-s1-token-la`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- route chưa nối ghi bị chặn lúc nạp pack (`intelligence/intent/intent.go:206-207`), `ask.go:318-321` là lưới thứ hai.
- `kw15/ghep`: test biên 500 ký tự, quyền `documents.read` của nhánh tri thức (`dotbien:kw15-bien-500`, `dotbien:kw15-quyen-tai-lieu`).
- nhãn WORKFLOW / EVENT, ghi chú 0/7 đo ở commit khác, chú thích S9 lab, DoD có ô "Đoán" kèm giờ.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- câu "pack ngoài repo, không có test ở chế độ bật" sửa: pack mẫu trong repo bật `knowledge_fallback`; test chế độ bật có và chạy 09/11 `ok`.
- `kw15/ghep`: S9 so nguyên con số (`dotbien:kw15-s9-nguyen-con`); luật "số liệu dựng câu bằng mẫu", "biết im không gọi model" vào bảng (`dotbien:kw15-so-lieu-mau`, `dotbien:kw15-biet-im`).
- nhỏ: chuỗi đọc của EMBED ở dự phòng S4; sơ đồ S4 có [EMBED]; `rag.go:853-858`; câu MVP 0/5 ghi rõ nguồn; nhãn route chặn lúc nạp do người viết tự chạy.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: S0 đếm byte thay vì ký tự vẫn qua test → `TestS0DemKyTuKhongDemByte` (`dotbien:kw15-ky-tu`).
- nên sửa: S9 so nguyên con số mới giữ một chiều → `TestS9SoNguyenConChieuNguoc` ("5" so với đoạn có "15"; `dotbien:kw15-so-con-nguoc`).
- nhỏ: "mọi thứ model viết ra đều qua S9" sai với vai REWRITE → sửa: câu hỏi viết lại bị rào bằng `checkRewrite` và luật S4 (`core/pipeline/hoi_thoai.go:116`, `:130-131`), không qua S9.
- nhỏ: "chỉ nghe loopback" nay trỏ tới điều kiện quyết định `checkListenAddr` (`cmd/eais/auth.go:129-141`); trỏ mã thay chú thích ở bảng 4 vai và P3 (`ask.go:792`, `:832-850`, `app.go:133`, `:148-158`).
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): hỏi máy không có dữ liệu thì trả "không có dữ liệu", không trả số máy 03; một trong hai từ khoá đã đủ là ý định tri thức (`dotbien:kw15-may-khac`, `dotbien:kw15-mot-tu-khoa`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: "CI cấm SKIP" (5.6, bảng L8) sửa: SKIP ngoài danh sách cho phép mới đỏ.
- nhỏ: "Ba token" → bốn (có `tok-kt`); giao dịch nạp dữ liệu trỏ đủ `load.go:125` (mở giao dịch) → `:136-142` → `:144-161`; "(5.6)" ở sơ đồ → "(03: 5.6)".
- ngoài bảng, để lại: tắt S9 ở nhánh số liệu vẫn qua test (tương đương: mẫu câu chỉ dùng số có trong bằng chứng).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): S6 so chuỗi con "máy 03" nên "Máy 031" trả số máy 03 và câu hai máy chỉ trả máy 03 → đọc nguyên mã máy bằng `máy (\d+)`, câu nhắc nhiều máy thì hỏi lại; mã cũ làm ca mới đỏ (`TestMaMayNguyenVaHaiMay`, `dotbien:kw15-ma-may-nguyen`, `dotbien:kw15-hai-may`); dữ liệu giả tách sang `lab/kw15/ghep/du_lieu.go`.
- nên sửa: S9 lấy cả câu hỏi làm bằng chứng mà test không đỏ → `TestS9KhongLayCauHoiLamBangChung` (`dotbien:kw15-s9-cau-hoi`).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa (câu sai cơ chế EAIS): sơ đồ và bảng vai đặt nhúng, xếp lại chỉ ở S6 → khi bật truy hồi lai, mọi lần dò ở S4 (dự phòng S4, lớp viết lại dò độ phủ `core/pipeline/hoi_thoai.go:136-139`) cũng nhúng và xếp lại (`intelligence/rag/semantic.go:188-193`); README 1.1, 1.2, 1.3 sửa theo.
- nhỏ: vòng xoá của giao dịch nạp ở `load.go:138-143`; test `TestLoadPackRouteChuaCaiBiChan` nói rõ phủ AGENT qua `unmatched_route`.
- nhỏ, đã sửa luôn: câu số liệu không nói máy nào thì hỏi lại như EAIS, không trả "không có dữ liệu" (`TestThieuMayThiHoiLai`, `dotbien:kw15-thieu-may`).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 15 của `README.md` | — |
| 06/11/2026 | `README.md` 1.3 ghi "model chỉ có ở 2 chỗ: S4, S8": thiếu S6 (nhúng, xếp lại) và nhúng lúc nạp. Đã sửa dòng đó thành 3 bước + lúc nạp | người viết, khi đếm 4 hàm dựng trong `app.go` |
| 06/11/2026 | tệp hiểu 1 (05/11) ghi "24 commit chưa push"; đo 06/11: `origin/main` = `a16ff7d`, `origin/main..f24c0e9` = 0. Tệp này ghi số mới kèm ngày | người viết, khi đo lại số commit |
| 06/11/2026 | tự soát: câu 8 cổng QuânIT ở `:108` (không phải `:107`); lời "Cổng KHÔNG soát" ở `unit_test.go:207-208`; bỏ câu "nới đúng một vai" (một commit mở cả nhúng lẫn xếp lại) | người viết (SELF REVIEW) |
| 06/11/2026 | lần phá cổng đầu ở TN2 không biên dịch (`var _ =` với hàm hai giá trị); bỏ lượt, sửa, `go vet` qua rồi chạy lại | người viết, nhờ dòng `build failed` |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): hàng "5 năng lực" dùng nhầm 4 trong 7 chủ đề → đúng 5 năng lực của khung; câu "mô hình tối giản" gán nhầm cho TD → tách 💬 TD (`lt/07:34`) với 📝 người ghi (`:35`); 117/117 trích nhầm ADR → `README.md:26`; lệnh nâng mức ADR `:24-28` → `:19`; lệnh vế đỏ TN2 thiếu dòng comment nên ra `:670` chứ không `:671` → in đúng lệnh đã chạy; P1 "2 ca đỏ" → 153/157 (4 ca, 2 tiêu chí); grep `Decide(` → `NewDecider` | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: ghi chú grep `04-workflow-map` sai (chạy lại chỉ ra `ci.yml`); `kw15/ghep`: câu hai ý định thì HỎI LẠI, có test; 🎙 QIT dẫn `qit/03:8`; TN2 không đặt `GOTOOLCHAIN=local` (EAIS cần go ≥ 1.26), đủ hợp đồng. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: `kw15/ghep` có ca dương S9 (model tốt qua) và ca số có dấu ngăn; `NAME-EVOLUTION.md:8-12`; §10 tới `:569`; L4, L5 chỉ có hằng `EntryEvent`; TN2 thành nhóm riêng (toolchain EAIS). Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | soát độc lập vòng 10: KHÔNG ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
