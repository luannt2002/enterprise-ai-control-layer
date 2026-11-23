# Luồng 7 trạm: từ dữ liệu thô tới câu trả lời đã kiểm (đối chiếu mã EAIS)

> Tài liệu học. Mọi `tệp:dòng` đối chiếu mã ở commit `b1a1ebd` (23/11/2026). Ví dụ dùng tenant giả lập (công trình `CON`, shop bán qua chat `CHT`), không có dữ liệu thật.
> Trạm 1 có tệp riêng chi tiết hơn: [DATA-DIGESTION.md](DATA-DIGESTION.md). Lộ trình học tổng: [LO-TRINH-HOC.md](LO-TRINH-HOC.md).

## 0. Một câu

**Bảy trạm biến dữ liệu thô của doanh nghiệp thành câu trả lời mà mỗi con số đều truy được về nguồn. Model chỉ được dùng ở chỗ thật sự mơ hồ; mọi chốt đúng/sai, quyền, phép tính là code tất định.**

```
Trạm 1 Data Digestion → Trạm 2 Router → Trạm 3 Hybrid Search → Trạm 4 Context Builder → Trạm 5 Tools
      → Trạm 6 LLM + Guards → Trạm 7 Fine-tuning
```

## 1. Bảy trạm KHÔNG chạy nối một mạch: ba thời điểm

```mermaid
flowchart TD
  subgraph A[Thời điểm A: khi dữ liệu đến — chạy trước]
    T1[Trạm 1 Data Digestion: bản ghi thô → fact có nguồn + tài liệu đã cắt đoạn]
  end
  subgraph B[Thời điểm B: MỖI câu hỏi — core/pipeline/ask.go, S0→S10]
    S01[S0–S3 nhận câu, tenant từ principal, chuẩn hoá, thực thể] --> T2[Trạm 2 Router S4–S5]
    T2 -- mơ hồ / thiếu điều kiện --> CL[hỏi lại · CLARIFICATION]
    T2 -- không đủ quyền / ngoài phạm vi --> RJ[từ chối hoặc chuyển người]
    T2 -- hỏi số liệu --> T5[Trạm 5 tra fact / tính: 0 lần gọi model]
    T2 -- hỏi tài liệu --> T3[Trạm 3 truy xuất S6]
    T3 --> T4[Trạm 4 gom ngữ cảnh S7]
    T5 --> T4
    T4 --> T6[Trạm 6 sinh câu S8 + kiểm S9]
    T6 -- số không khớp bằng chứng --> NO[không giao câu: báo không đủ căn cứ]
    T6 --> OUT[S10 trả lời + ghi vết]
  end
  subgraph C[Thời điểm C: rất lâu sau — ĐANG ĐÓNG]
    T7[Trạm 7 Fine-tuning: chỉ mở khi có dữ liệu đã kiểm + lỗi tái lập]
  end
  T1 -. fact và tài liệu .-> T5
  T1 -. tài liệu .-> T3
  OUT -. vết đã kiểm .-> T7
```

- **Trạm 1** chạy khi dữ liệu đến, không chạy lúc hỏi.
- **Trạm 2→6** là luồng hỏi S0→S10, nằm trọn trong **một hàm**: `Handle` ở `core/pipeline/ask.go:121`.
- Không phải câu hỏi nào cũng đi qua đủ trạm. Câu hỏi số liệu đi thẳng Trạm 2 → 5 → 4 → 6 và **không gọi model lần nào**.
- **Trạm 7** đang đóng.

## 2. Bảng tổng

| Trạm | Bước S | Mã chính | Mặc định | Trạng thái trong EAIS | Chặn lỗi gì |
|---|---|---|---|---|---|
| 1 Data Digestion | (trước S0) | `data/ingestion/ingest.go:134`, `data/normalization/`, `data/entityresolution/`, `data/sourceoftruth/` | tất định | **CÓ** | số sai nguồn, đếm trùng, đoán thực thể, mất dữ liệu im lặng |
| 2 Router | S4–S5 | `intelligence/intent/intent.go:410`, `intelligence/router/router.go:139` | **luật của pack**; model tắt | **CÓ** (7/12 route được cài) | đoán khi câu mơ hồ; đi sai đường; vượt quyền |
| 3 Hybrid Search | S6 | `intelligence/rag/rag.go:812`, `intelligence/rag/semantic.go` | từ khoá IDF; vector + reranker bật theo cấu hình | **CÓ** | lấy tài liệu hết hạn, tài liệu người hỏi không được xem, câu gõ không dấu |
| 4 Context Builder | S7 | `core/pipeline/ask.go:519`, `ContextPackage` `core/contracts/contracts.go:440` | tất định | **CÓ** | trộn hai nguồn lệch số mà không báo; nhồi ngữ cảnh thừa |
| 5 Tools | S6 (route số liệu) · C0–C7 (lệnh ghi) | `data/sourceoftruth/query.go:66`, `execution/commands/tools.go:82`, `execution/commands/pipeline.go:280` | tất định | **MỘT PHẦN**: tra và tính có; route `TOOL` chưa cài; **MCP chưa có** | model tự tính tiền; ghi đúp; ghi vượt quyền; ghi xong không kiểm |
| 6 LLM + Guards | S8–S10 | `core/pipeline/ask.go:656`, `:828`; `intelligence/models/models.go:40`; `reliability/validation/binding.go:26`, `:45`; `cmd/eais/app.go:628` | **trích nguyên văn** (Extractive), không gọi LLM | **CÓ** (kiểm 6 chiều); "sidecar" chưa có | bịa số, sai đơn vị, sai chủ thể, sai kỳ, mất chữ "khoảng" |
| 7 Fine-tuning | — | chưa có mã; tiền đề: `observability/traces/`, `evals/` | — | **ĐÓNG** | (chưa mở) |

## 3. Từng trạm

### Trạm 1: Data Digestion (tiêu hoá dữ liệu)

Biến bản ghi thô thành **fact có nguồn**, gồm 5 giai đoạn và 12 khâu. Bản ghi nào không chắc thì cách ly kèm lý do. Chi tiết: [DATA-DIGESTION.md](DATA-DIGESTION.md).

Đầu ra dùng cho các trạm sau:
- **fact**: thực thể, chỉ số, ngày, giá trị, nguồn;
- **tài liệu đã cắt đoạn** cho Trạm 3;
- **danh mục thực thể** cho S3.

### Trạm 2: Router (S4 ý định, S5 định tuyến)

**Làm gì:** xác định câu hỏi muốn gì, rồi chọn **một đường**.

| Khâu | Mã | Ghi chú |
|---|---|---|
| S4 ý định bằng luật | `intelligence/intent/intent.go:410` (`Classify`); luật trong `tenants/<tenant>/pack/intents.yaml` | mặc định: **luật tất định**, không model |
| S4 viết lại câu hỏi theo lịch sử hội thoại | `core/pipeline/hoi_thoai.go:69`; bật bằng `Rewriter` (`ask.go:82-83`, nil = tắt) | model, mặc định tắt |
| S4 dự phòng khi luật không ra ý định | `IntentFallback` (`ask.go:64-81`, nil = tắt); bản có sẵn là phép **dò truy xuất tất định** `KnowledgeProbe` (`core/pipeline/du_phong_s4.go:40`, `:57`) | chỉ được đổi sang đúng một ý định tri thức |
| Giao thức model "quyết định có kiểu" | `intelligence/models/decide.go` (`typed_questions`): model trả **xác suất cho các lựa chọn**, không sinh chữ | có giao thức, không phải mặc định |
| S5 định tuyến + thu hẹp quyền | `intelligence/router/router.go:139` (`Route`), `:33` (`narrow`) | quyền kiểm **ngoài** model |

12 route được khai báo (`core/contracts/contracts.go:204-215`); **7 route đã cài** đường chạy (`intelligence/intent/intent.go:266`): `SQL_QUERY`, `CALCULATION`, `HYBRID_RETRIEVAL`, `RAG`, `CLARIFICATION`, `HUMAN_ESCALATION`, `REJECT`. Chưa cài: `DIRECT_LLM`, `FULL_TEXT_SEARCH`, `TOOL`, `WORKFLOW`, `AGENT`.

"Jev/Kev SLM Router" trong khung tham khảo **không phải mặc định của EAIS**. EAIS chạy luật trước, model chỉ là lớp dự phòng **tắt sẵn**, và chỉ mở khi luật trượt có đo được (`AGENTS.md` §19).

**Chặn lỗi:**
- câu mơ hồ → **hỏi lại** (`ask.go:262`), không đoán;
- ngoài quyền → từ chối hoặc chuyển người (`ask.go:286`);
- hỏi số liệu → không đưa cho model.

### Trạm 3: Hybrid Search (S6 truy xuất tài liệu)

**Làm gì:** tìm đoạn tài liệu liên quan **mà người hỏi được phép xem**.

| Khâu | Mã |
|---|---|
| Cửa vào truy xuất (tenant + ACL tài liệu kiểm trước khi xếp hạng) | `core/pipeline/ask.go:747`; `intelligence/rag/rag.go:812` (`Retrieve`) |
| Lọc theo thời điểm hiệu lực (`AsOf`) | `rag.go:821` |
| Điểm từ khoá IDF, chỉ tính trên đoạn người hỏi thấy | `rag.go:844`, `:1272` (`idfScore`) |
| Đường lai: từ khoá + vector (cosine) | `rag.go:858`; vector của tài liệu: `db/migrations/0008_vector_tai_lieu.sql`; dịch vụ nhúng cấu hình qua môi trường: `intelligence/models/embed.go:46` |
| Xếp lại bằng reranker (khi có cấu hình) | `rag.go:859` |
| Khôi phục dấu cho câu gõ không dấu | `intelligence/rag/semantic.go:322` |

Trong mã **không có từ "RRF"**. Cách trộn điểm là đường lai ở `rag.go:858`; đừng mặc định nó là RRF chỉ vì tài liệu ngoài nói vậy.

**Chặn lỗi:**
- lấy bảng giá đã hết hạn;
- lộ tài liệu của vai khác;
- trượt khi khách gõ không dấu.

### Trạm 4: Context Builder (S7 gom ngữ cảnh)

**Làm gì:** gom **đúng** những gì câu trả lời được dùng vào một gói `ContextPackage` (`core/contracts/contracts.go:440`). Gói gồm:
- `Evidence`: bằng chứng có nguồn (`:392`);
- `Conflicts`: chỗ hai nguồn lệch nhau (`:413`);
- `Dropped`: đoạn bị bỏ, kèm lý do;
- `Chars`: cỡ gói.

| Khâu | Mã |
|---|---|
| Gói bằng chứng cho route số liệu | `core/pipeline/ask.go:519-526` |
| Chỉ giữ đoạn mang đủ điều câu hỏi đòi (kỳ, đơn vị thời gian) | `ask.go:796` |
| Giá trị có kiểu trong từng đoạn, để S9 kiểm số | `ask.go:824` |
| Xung đột nguồn (đến từ phân xử ở Trạm 1/5) | `data/sourceoftruth/query.go:155` |

**Chặn lỗi:**
- model nhận hai số lệch nhau mà không biết là lệch;
- nhồi ngữ cảnh thừa làm loãng.

### Trạm 5: Tools (tra, tính, lệnh ghi)

| Việc | Mã | Model? |
|---|---|---|
| Tra fact + phân xử nguồn theo thẩm quyền và dung sai | `data/sourceoftruth/query.go:66`; gọi từ route số liệu `ask.go:290` → S6 thực thi `ask.go:506` | **0 lần** |
| Tính toán bằng số thập phân chính xác (không float) | `core/decimal/` | 0 |
| Công cụ do pack khai | `execution/commands/tools.go:82` (`LoadTools`, đọc `tools.yaml`) | 0 |
| **Lệnh ghi C0→C7** | `execution/commands/pipeline.go:280` (`Run`), gồm C0 nhận lệnh `:421`, C1 tenant `:488`, C3 tham số `:511`, C4 quyền `:547`, C4b sổ chống đúp `:602`, C5 luật nghiệp vụ `:651`, C6 ghi `:816`, **C7 đọc lại kiểm chứng** `:905` | 0 |

**Chưa có:**
- route `TOOL` cho luồng hỏi;
- **MCP**: trong mã sản phẩm không có; chỉ có bài lab học ở `docs/sources/`. Theo `AGENTS.md` §19, MCP chỉ mở khi có bên dùng thật sự cần giao thức đó.

**Chặn lỗi:**
- model tự tính tiền;
- ghi đúp khi gửi lại lệnh;
- ghi vượt quyền;
- báo "xong" mà kho không có. C7 đọc lại để chắc rằng đã thật sự ghi.

### Trạm 6: LLM + Guards (S8 sinh câu, S9 kiểm, S10 trả + vết)

| Khâu | Mã | Ghi chú |
|---|---|---|
| S8 route số liệu: câu dựng bằng **mẫu của tenant** | `core/pipeline/ask.go:656` | **không gọi model** |
| S8 route tài liệu: model diễn đạt **bản nháp** | `ask.go:828` | mặc định `Extractive` (`intelligence/models/models.go:40`, `:58`): **trích nguyên văn**, không gọi LLM |
| Lớp bảo vệ trước khi gọi model thật | `cmd/eais/app.go:628-646` | câu có vế số liệu: không ra model; câu chứa chuỗi giống bí mật: không gửi ra ngoài; hết hạn: không gọi |
| S9 đếm và trích mọi số trong câu trả lời | `reliability/validation/binding.go:26` (`CountNumbers`) | |
| S9 ràng buộc **6 chiều** cho từng số | `binding.go:45` (`BindClaims`), gọi ở `ask.go:668`, `:880`, `:952` | giá trị, đơn vị, chủ thể, chỉ số, kỳ, xấp xỉ |
| S10 ghi vết từng bước | `ask.go:369`; `observability/traces/` | |

**"Sidecars" (bộ chạy nền sau câu trả lời, ví dụ bắt khiếu nại, đếm SLA):** **chưa có trong mã EAIS**. Đây là khái niệm của khung tham khảo. Với tenant chat, bộ dò "khách chờ quá hạn" là ứng viên sidecar đầu tiên (`docs/tenants/chat-commerce/03-data-map.md` §6).

**Chặn lỗi:**
- bịa số, sai đơn vị, gán số của người này cho người khác;
- sai kỳ;
- bỏ chữ "khoảng" để nói như số chắc chắn;
- gửi bí mật ra model bên ngoài.

### Trạm 7: Fine-tuning

**Chưa có mã. Trạm này đang đóng có chủ đích** (`AGENTS.md` §19: "Vision/Fine-tuning → mở khi có data + reproducible failure mà context/tool/prompt/rules không giải được").

Đã có sẵn các tiền đề:
- **vết** của từng lượt (`observability/traces/`), là nguồn cho tập dữ liệu "vàng" về sau;
- **khung đo** (`evals/`: bộ ca `cases.go`, chạy `runner.go`, kiểm định thống kê `evals/mcnemar/`, nhánh nền `evals/baseline/`), để chứng minh bản tinh chỉnh thắng bản không tinh chỉnh.

Fine-tuning qua dịch vụ ngoài thì **dữ liệu rời máy**, nên phải được chủ dự án duyệt riêng.

## 4. Với tenant chat (`CHT`): trạm nào đã sẵn, trạm nào còn thiếu

| Trạm | Đã có cho CHT | Còn thiếu |
|---|---|---|
| 1 | dữ liệu thật đã chuẩn hoá trong DB lab `lab_chat` | pack chat (đơn vị, chỉ số, nguồn và thẩm quyền); bộ đọc từ `lab_chat` vào luồng nạp |
| 2 | khung luật + route | `intents.yaml` của shop chat |
| 3 | khung truy xuất | nạp tài liệu tri thức (bảng `knowledge_documents` mới là tham chiếu, chưa có nội dung) |
| 4 | khung gói ngữ cảnh | — (đi theo 1 và 3) |
| 5 | tra/tính/lệnh ghi | lệnh của tenant (ví dụ tạo phiếu "khách chờ quá hạn") |
| 6 | mẫu câu + kiểm 6 chiều | `templates.yaml` của tenant, có dòng công bố AI |
| 7 | đóng | — |

**Thứ tự làm đề xuất:** Trạm 1 (bài "khách chờ quá hạn", đáp án tự tính) → pack (Trạm 1–2) → Trạm 5 + 6 cho câu hỏi số liệu → Trạm 3 + 4 khi có tài liệu tri thức → Trạm 7 sau cùng.

## 5. Tự kiểm

1. Câu "EX-03 hôm nay được cấp bao nhiêu lít dầu?" đi qua những trạm nào? Gọi model mấy lần?
2. Khách gõ "bang gia dua nau" (không dấu): trạm nào giúp tìm ra "bảng giá đũa nấu"?
3. Model viết "khoảng 4.000 lít" thành "4.000 lít". Khâu nào chặn, ở tệp nào?
4. Vì sao Router không cho model quyết định câu hỏi số liệu?
5. Muốn bật Fine-tuning thì phải chứng minh được điều gì trước?
