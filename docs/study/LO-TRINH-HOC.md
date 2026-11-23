# Lộ trình học EAIS: từ bước đầu đưa AI vào doanh nghiệp tới phần nâng cao

> **Viết cho:** chủ dự án, để tự "đục" EAIS: từ chọn bài toán, qua luồng chuẩn, tới từng dòng mã.
>
> **Bản 3, 23/11/2026, mốc mã `b1a1ebd` (main).** Thay lộ trình 2.1 ở `docs/study/README.md` (21/10, mốc `5ee31c8`, còn dùng tên cũ của dự án); bản đó giữ làm lịch sử.
>
> **Trạng thái repo khi viết:** MVP chưa ra. Main dừng vá, chờ chủ dự án chọn khuôn gộp logic (`docs/STATUS.md` đầu tệp; `docs/bao-cao/2026-11-11-gop-main.md` §9).
>
> **Nhãn:**
> - [CODE]: đọc thấy trong mã ở `b1a1ebd`, kèm `tệp:dòng`;
> - [REPO]: tài liệu repo tự ghi, chưa chạy lại;
> - [ĐO]: phiên viết tự chạy lệnh;
> - [NGOÀI]: nghiên cứu công khai, hoặc bài học từ audit hệ thật khác (ẩn danh, không mang dữ liệu của tổ chức nào);
> - [ĐỀ XUẤT]: chưa quyết.
>
> **Học xong thì đục ở đâu:** case study tenant bán hàng qua chat, `docs/tenants/chat-commerce/00-ROADMAP.md`. Case study này áp mọi luồng L0–L10 vào một tenant, dùng DB mẫu cục bộ làm dữ liệu. Mục lục mọi roadmap: `docs/MUC-LUC-ROADMAP.md`.
>
> **Không chép lại.** Luồng L0–L10 nằm ở `docs/ROADMAP-DAY-DU.md` §5 (bản hiện hành, D-RM-01). Tệp này chỉ thêm bốn thứ: thứ tự học, luồng chuẩn đối chiếu với mã, chỗ còn thiếu, bài thực hành.
>
> **Bài thực hành có lệnh chạy** lấy từ `docs/ops/README.md` [REPO]; phiên viết chưa chạy lại.

## 0. Một câu và cách đi

**Code giữ sự thật và ra quyết định; model chỉ hiểu đầu vào phi cấu trúc và diễn đạt câu trả lời; mọi thứ còn lại phải đo được.** Đây là bản gọn của `AGENTS.md` §10 (P1–P4) và §37.

| Bậc | Học gì | Đọc gốc | Mã chính | Xong khi tự trả lời được |
|---|---|---|---|---|
| 1 | Chọn việc trước, chọn công nghệ sau (L0) | `ROADMAP-DAY-DU.md` §4, §5 L0 | `docs/viec/*/CONG-QUANIT.md` | Việc đầu tiên là gì, sai thì mất gì, ai ký độ chính xác? |
| 2 | AI nằm ở đâu, code nằm ở đâu | `AGENTS.md` §10–§11 | `core/pipeline/ask.go` | Route nào gọi model, route nào không, vì sao? |
| 3 | Luồng hỏi S0–S10 | `ROADMAP-DAY-DU.md` §5 L2 | `core/pipeline/ask.go:121-378` | Câu này đi qua bước nào, sai ở bước nào? |
| 4 | Dữ liệu và nguồn sự thật | §5 L1; `docs/01-architecture.md` §5; `AGENTS.md` §20 | `data/`, `execution/reports/` | Con số này lấy từ đâu, nguồn nào có thẩm quyền? |
| 5 | Kiểm soát, quyền, vết | §5 L7; `AGENTS.md` §16, §21 | `platform/pgstore/`, `observability/traces/` | Tenant khác có đọc được không? Hôm đó vì sao hệ trả lời vậy? |
| 6 | Hành động: lệnh, quy trình, sự kiện | §5 L3–L5; `AGENTS.md` §14–§15 | `execution/commands/pipeline.go` | Lệnh đã làm, chưa biết hay thất bại, và làm sao biết? |
| 7 | Chứng minh | §5 L8; `AGENTS.md` §22–§24 | `evals/`, `scripts/mutate.sh` | Thay đổi này tốt hơn thật, hay do may? |
| 8 | Tri thức (RAG) làm đúng | §5 L6; `docs/ROADMAP-RAG.md` | `intelligence/rag/` | Câu trả lời có căn cứ chưa, căn cứ có đúng bản hiệu lực không? |
| 9 | Nâng cao (T2) | `AGENTS.md` §19, §38 | — | Đã có lỗi đo được đòi thứ này chưa? |

**Lối vào nhỏ nhất.** Trước Bậc 1, chạy và đọc hai ví dụ giả lập. Cả hai không phụ thuộc pack tham chiếu ở `tenants/` [REPO]:
- `examples/01-knowledge-base/`: kho tri thức trung tính, chỉ có RAG, có tài liệu nhiều phiên bản (một bản hết hiệu lực, một bản đang hiệu lực);
- `examples/02-sme-minimal/`: nhà phân phối hư cấu, có chuỗi khách hàng → đơn hàng, đơn vị thùng và tiền. Đây là ví dụ gần nhất với bài toán bán hàng qua chat.

Cả hai mới ở mức TESTED trên dữ liệu giả lập, chưa phải BUSINESS_VALIDATED (xem README của từng ví dụ).

Mỗi bậc đi theo khuôn: **luồng chuẩn → trong mã → còn thiếu → thực hành → tự kiểm**. Các phần tham chiếu:
- mục 10: bảng đối chiếu 26 thành phần với mã;
- mục 11: phản mẫu đã gặp ở hệ thật;
- mục 12: chỗ tài liệu lệch mã;
- mục 13: những gì chưa kiểm.

---

## Bậc 1. Chọn việc trước, chọn công nghệ sau (L0)

**Vì sao:** cổng QuânIT (9 câu) và cổng gốc nằm ở `ROADMAP-DAY-DU.md` §4. Bài học từ hai dự án thật [NGOÀI]:
- kế hoạch đi từ công nghệ ("thêm router SLM, MCP, vector") sinh ra một chuỗi tính năng;
- đo trên dữ liệu thật thì phần "mỏ vàng" nhỏ hơn kế hoạch nhiều lần;
- lỗi đắt nhất là hỏng âm thầm, không phải thiếu AI.

### Luồng chuẩn: năm bước đầu

```mermaid
flowchart LR
  B0[Bước 0: gỡ quyết định đang treo] --> B1{Bước 1: một việc qua cổng 9 câu?}
  B1 -- thiếu điều kiện: chưa có người nghiệp vụ ký --> X[Dừng: chưa mở việc, ghi vào CHO-QUYET-DINH]
  B1 -- qua --> B2[Bước 2: 30–100 ca thật, nhãn tay, khoá git]
  B2 --> B3[Bước 3: chạy hệ hiện tại và nhánh nền đơn giản nhất trên cùng bộ ca]
  B3 -- lỗi hoặc 0 ca chạy --> B2
  B3 --> B4[Bước 4: tầng sai đầu tiên, sửa tối thiểu, đo lại, cổng hồi quy]
  B4 -- hai vòng KHONG-DAT cùng lớp --> B0
```

1. **Bước 0, gỡ quyết định đang treo.** Hiện có hai:
   - khuôn gộp logic ngày 11/11: logic đổi hành vi mặc định thì đặt sau cờ pack (`docs/bao-cao/2026-11-11-gop-main.md` §9);
   - chế độ sở hữu A/B của việc sắp làm (`AGENTS.md` §9).
2. **Bước 1, chọn MỘT việc** qua cổng 9 câu và cổng gốc (`ROADMAP-DAY-DU.md` §4.1, §4.2). Không có người cho câu 8 ("ai ký độ chính xác") thì dừng. Đây là phụ thuộc số 1 của cả roadmap (D-RM-03, §9).
3. **Bước 2, bộ ca thật.**
   - Lấy 30–100 câu thật của việc đó, gán nhãn tay, khoá trong git trước khi chạy.
   - Tách bộ phát triển và bộ giữ lại; bộ giữ lại chỉ chạy một lần (ADR-0006).
   - Đủ các lớp câu: bảng, Điều/Khoản, mã định danh, câu nhiều vế, câu không có đáp án, câu không dấu.
   - Định dạng ca theo `docs/CONVENTIONS.md` §5.
4. **Bước 3, số nền.** Chạy hệ hiện tại và **nhánh nền đơn giản nhất** (luật, hoặc "model + kiểm cơ bản") trên cùng bộ ca. Tìm **tầng sai đầu tiên** theo danh mục `AGENTS.md` §10 P10 (DATA, PARSING, NORMALIZATION…). Không đổi model trước.
5. **Bước 4, sửa tối thiểu đúng tầng đó** theo chuỗi `AGENTS.md` §24, đo lại, thêm cổng hồi quy. Nếu nhánh nền thắng, hoặc hai vòng soát KHONG-DAT cùng lớp, thì dừng vá và xét lại khuôn. Đây đúng là điều đã xảy ra ngày 11/11.

### Trong repo [REPO]
- Bốn việc đã đi qua cổng, mỗi việc có `CONG-QUANIT.md` và `HOP-DONG.md`:
  - `docs/viec/0a-thu-bao-cao-ngay/`;
  - `docs/viec/1-hanh-dong/`;
  - `docs/viec/2-tra-quy-trinh/`;
  - `docs/viec/m5-cong-truoc-ai/` (riêng thư mục này chỉ có `S9-HOP-DONG-DO.md`).
- Fuel là case study (ADR-0013). `ROADMAP-DAY-DU.md` §7 chấm Fuel theo cổng QuânIT.

### Dữ liệu thật dùng để học
- **Repo PUBLIC** (`docs/CONVENTIONS.md` §7): chỉ dữ liệu giả lập được vào git. Bộ ca trích từ dữ liệu thật đặt ở `tenants/<tenant>/real/`.
  - [ĐO 23/11] `git check-ignore -v tenants/construction/real/x.yaml` khớp dòng 12 của `.gitignore`.
- **Bản clone cục bộ.** Máy của chủ dự án có bản clone DB của một hệ chat thật, dựng bằng `pg_dump` và `pg_restore`, đã so schema và số dòng với bản gốc. Bản này dùng để trích bộ ca và để đo.
  - Kết nối, cách dựng lại và các bộ đo: `docs/study/LO-TRINH-HOC.local.md`.
  - Tệp đó chỉ có trên máy (`*.local.md` bị `.gitignore`).
- **Chế độ A.** Đọc thẳng DB của app khách khi app đó có API là trái chế độ A (`AGENTS.md` §9).
  - Ngoại lệ hợp lý duy nhất là trích bộ ca đánh giá offline, không phục vụ người dùng.
  - Dùng ngoại lệ này thì phải ghi quyết định vào `docs/CHO-QUYET-DINH.md`.

### Thực hành 1
- Đọc `docs/viec/1-hanh-dong/CONG-QUANIT.md`. Theo đúng khuôn đó, viết 9 câu trả lời cho **một** việc mới mà bạn muốn làm.
- Viết 10 ca đầu tiên của việc đó theo `docs/CONVENTIONS.md` §5. Mỗi ca có đáp án do người nghiệp vụ xác nhận, và ít nhất 2 ca không có đáp án.

### Tự kiểm
- Việc này sai thì mất gì, tính bằng tiền hay giờ công?
- Phần nào của việc không cần AI (câu 5 của cổng)?
- Nhánh nền đơn giản nhất của việc này là gì?

---

## Bậc 2. AI nằm ở đâu, code nằm ở đâu

**Đọc gốc:**
- `AGENTS.md` §10: P1 Model ≠ System; P2 vỏ tất định quanh lõi xác suất; P3 đầu ra model là đề xuất; P4 sự thật lấy từ nguồn có thẩm quyền.
- `AGENTS.md` §11: bất biến của luồng hỏi.

### EAIS gọi model ở đúng ba chỗ, chỗ nào cũng có đường tất định [CODE]

| Chỗ | Mã | Khi nào gọi | Đường tất định và rào |
|---|---|---|---|
| S4: viết lại câu nối tiếp | `core/pipeline/hoi_thoai.go:106` | câu có lịch sử hội thoại, và pack bật | câu mở đầu thì dò chỉ mục trước; dò trúng thì không gọi model (`core/pipeline/ask.go:164-178`) |
| S4: dự phòng ý định | `core/pipeline/ask.go:64-70` (`IntentFallback`) | luật S4 không nhận ra câu | chỉ được đổi sang **đúng một** ý định tri thức; quyền và phạm vi vẫn do router quyết; mặc định là dò chỉ mục tất định (`core/pipeline/du_phong_s4.go:48`) |
| S8: sinh câu cho tri thức | `core/pipeline/ask.go:845` | route RAG và phần tri thức của HYBRID | mặc định là `Extractive`: trả nguyên văn đoạn bằng chứng, không sáng tác (`intelligence/models/models.go:37-40`). Model thật chỉ chạy khi pack bật (D-RAG-08). Câu có vế số liệu, câu mang chuỗi giống bí mật, hay lượt đã hết hạn thì quay về trích nguyên văn (`cmd/eais/app.go:628-646`) |

- **Route số liệu gọi model 0 lần.** Đó là SQL_QUERY, CALCULATION và phần số của HYBRID. Số lấy bằng `Metrics.Query`, `Metrics.Derive` hoặc `Metrics.Compare` (`core/pipeline/ask.go:506-514`); câu dựng bằng mẫu của tenant (`ask.go:656-657`).
- **Ngoài lõi: cầu chat** (`cmd/chatbridge/`).
  - Phòng không thuộc EAIS thì cầu gọi model thẳng.
  - Phòng EAIS chỉ hỏi model ở hai kết cục: `OUT_OF_SCOPE` của route REJECT, và `INSUFFICIENT_EVIDENCE` của route RAG.
  - Cờ này mặc định tắt, câu trả lời có nhãn, và câu số liệu không bao giờ đi ra model (`cmd/chatbridge/answer.go:347-355`; mục "Cầu lai" ở `cmd/chatbridge/README.md`).

### 12 route, 7 route có đường chạy [CODE]
- Danh sách route: `core/contracts/contracts.go:204-215`.
- Có đường trong luồng hỏi: CLARIFICATION, REJECT, HUMAN_ESCALATION, SQL_QUERY, CALCULATION, HYBRID_RETRIEVAL, RAG (`ask.go:261-327`).
- Năm route còn lại (DIRECT_LLM, FULL_TEXT_SEARCH, TOOL, WORKFLOW, AGENT) trả lỗi `FaultCode` "chưa có capability", không giả vờ trả lời (`ask.go:328-331`). Đây là cài đặt đúng của `AGENTS.md` §19: capability mặc định ĐÓNG.

### Thực hành 2
- Đọc `ask.go:290-331`. Với hai câu "Máy 03 hôm qua được cấp bao nhiêu dầu?" và "Quy trình báo hỏng máy gồm mấy bước?", ghi ra: route, số lời gọi model, mẫu câu được dùng.
- Chạy `grep -rn 'Generate(ctx\|Rewrite(ctx' core intelligence cmd/eais`. Với mỗi dòng trúng, chỉ ra nó thuộc ô nào của bảng trên.

### Tự kiểm
- Vì sao model không được giữ con số (P4)?
- Nếu tắt model hoàn toàn, câu nào của tenant tham chiếu vẫn trả lời được?

---

## Bậc 3. Luồng hỏi S0–S10, đối chiếu mã

**Đọc gốc:** sơ đồ và phần "hiện có / thiếu" ở `ROADMAP-DAY-DU.md` §5 L2 (ghi ở mốc `d6afad7`). Bảng dưới gắn từng bước vào mã ở `b1a1ebd`, và vào thành phần chuẩn ở mục 10.

| Bước | Việc | Mã [CODE] | Bất biến | Thành phần |
|---|---|---|---|---|
| S0 | kiểm đầu vào | `ask.go:126-129`; `validateRequest` ở `:1742` | câu rỗng hay dài quá trần bị từ chối | — |
| S1 | tenant lấy từ principal đã xác thực, không từ thân request | `ask.go:130-136` | principal của tenant khác không chạm được runtime của tenant này | C0.1 |
| S2 | chuẩn hoá | `ask.go:143-146`; `data/normalization/engine.go:62` | gấp ký tự nhìn giống nhau, NFC, đọc số tiếng Việt | C1.1 |
| S3 | nhận dạng thực thể | `ask.go:147-153`; `data/entityresolution/resolver.go:49` | không đọc được danh mục thì báo lỗi hạ tầng, không mở toang (`ask.go:213-216`) | C1.1 |
| S4 | ý định: luật chạy trước | `ask.go:154-191`; `intelligence/intent/intent.go:410` | câu ngoài mọi luật đi REJECT, không ép vào ý định gần nhất (`tenants/construction/pack/intents.yaml:4-5`) | C1.6 |
| S5 | định tuyến, kiểm quyền và phạm vi | `ask.go:201-216`; `intelligence/router/router.go:139` | quyền kiểm ngoài model; câu hỏi lại chỉ kể ý định mà người hỏi có quyền (`ask.go:192-200`) | C0.1, C1.6 |
| S6 | thực thi | số liệu `ask.go:506-514`; tri thức `ask.go:747-757` | số lấy từ nguồn có thẩm quyền; truy xuất lọc theo tenant và capability | C0.3, C0.4, C1.2 |
| S7 | gói bằng chứng | `ask.go:519-526`; `ask.go:796-824` | chỉ giữ đoạn mang đủ điều câu hỏi đòi; thiếu thì `INSUFFICIENT_EVIDENCE` | C1.3 |
| S8 | sinh câu | mẫu `ask.go:656-657`; model `ask.go:828-845` | đầu ra model là bản nháp, chưa phải câu trả lời | C1.4 |
| S9 | kiểm bằng code | `ask.go:668-671` (`Fidelity`, `BindClaims`); `ask.go:880-957` | số phải có trong bằng chứng; không đạt thì không giao như thành công (mẫu `fallback_unverified`) | C1.5 |
| S10 | trả kết quả và bản ghi quyết định | `ask.go:355-373`; `decision` ở `:406`; `Replay` ở `:474` | dấu vân tay lấy từ chính câu đã giao | C0.6 |

### Chín nhánh kết thúc chuẩn so với tám kết cục của EAIS
- EAIS có 8 kết cục (`core/contracts/contracts.go:326-333`): RESOLVED, CLARIFICATION_REQUIRED, INSUFFICIENT_EVIDENCE, SOURCE_CONFLICT, PERMISSION_DENIED, HUMAN_REVIEW_REQUIRED, OUT_OF_SCOPE, SYSTEM_FAILURE.
- Chuẩn [NGOÀI] có 9 nhánh: trả lời, trả lời một phần, hỏi lại, thiếu bằng chứng, ngoài phạm vi, không có quyền, lỗi hệ, chuyển người, hết hạn mức.
- EAIS **có thêm** SOURCE_CONFLICT (hai nguồn ngang thẩm quyền lệch nhau). Đây là nhánh mà chuẩn cũng nên có.
- EAIS **chưa có** kết cục riêng cho "trả lời một phần", và chưa có "hết hạn mức".

### Thực hành 3 [REPO, chưa chạy lại]
Chạy theo `docs/ops/README.md` §3–§4: dựng PG dev, `go test ./...`, rồi các lệnh WIN rời. Sau đó dùng hai lệnh vết (`cmd/eais/main.go:35-46`):
```bash
go run ./cmd/eais trace -tenant <T> <trace_id>          # bảng vết S0→S10 của một lượt
go run ./cmd/eais trace diff -tenant <T> <id1> <id2>    # bước đầu tiên mà hai lượt cho kết quả khác nhau
```

### Tự kiểm
- Gặp một câu trả lời sai: bạn mở vết ở bước nào trước, và vì sao không đổi model trước?

---

## Bậc 4. Dữ liệu và nguồn sự thật (L1, I1–I4)

**Đọc gốc:**
- `ROADMAP-DAY-DU.md` §5 L1;
- `docs/01-architecture.md` §5: bốn tầng dữ liệu sự thật, các đường nạp I1–I4;
- `AGENTS.md` §20: Authority ≠ Recency ≠ Similarity ≠ Frequency.

### Luồng chuẩn nạp dữ liệu [NGOÀI]
Đăng ký nguồn (chủ, số hiệu, phiên bản, ngày hiệu lực, ACL) → parse → kiểm trường bắt buộc → chuẩn hoá → lưu → đếm khớp → `READY` hoặc `FAILED`. Kèm ba luật:
- thiếu trường bắt buộc thì `FAILED`, **không điền mặc định âm thầm**;
- bản mới không xoá bản cũ: bản cũ thành `superseded` và vẫn tra được theo ngày;
- bản ghi nào không thành quan sát đều phải có lý do và người nhận.

### Trong mã [CODE]
- **Nạp:** `data/ingestion/ingest.go:134` (`Ingest`). Bản ghi cách ly "luôn kèm lý do, không bao giờ rơi im lặng" (`ingest.go:38-46`).
- **Nguồn sự thật:** `data/sourceoftruth/query.go:66` (`Query`).
  - Hệ chọn nguồn theo thẩm quyền rồi so dung sai (`query.go:109-151`).
  - Hai nguồn ngang thẩm quyền mà lệch quá dung sai thì `NeedsReview`, và không đưa con số nào ra như sự thật. Luồng hỏi xử lý ca này ở `ask.go:543-559`.
- **Kho báo cáo ngày (Phase 0a):** `execution/reports/`, có bốn kết cục ACCEPTED / HELD / QUARANTINED / DUPLICATE và khử trùng ba mức TR1–TR3 (`execution/reports/doc.go:1-12`).
- **Lược đồ:** 16 bảng qua 11 migration (`db/migrations/`). Tài liệu có phiên bản ở `0007_tai_lieu_phien_ban.sql`.

### Còn thiếu
Danh sách "lỗi im lặng đã đo" ở `ROADMAP-DAY-DU.md` §5 L1 ghi ở mốc `d6afad7` [REPO]. Phiên viết chưa kiểm lại từng mục ở `b1a1ebd`.

### Thực hành 4 [REPO, chưa chạy lại]
Chạy `eais ingest`, rồi `eais quarantine -tenant T <mã lần nạp>` và `eais gaps -tenant T` (`cmd/eais/main.go:35-46`). Đọc từng bản ghi cách ly và phân loại lý do.

### Tự kiểm
- "Kho xuất 3.850 L", "đội báo ~4.000 L", "cảm biến đo 3.782 L", "hoá đơn ghi 4.100 L": đây là bốn phiên bản của một sự thật, hay bốn nghĩa khác nhau (`AGENTS.md` §20)?

---

## Bậc 5. Kiểm soát, quyền và vết (L7)

**Đọc gốc:** `ROADMAP-DAY-DU.md` §5 L7; `AGENTS.md` §16 (tenant), §21 (bảo mật), §10 P8 (truy vết).

### Đã có [CODE]
- **Tenant chỉ lấy từ principal** (`ask.go:130-136`).
- **RLS FORCE trên cả 16/16 bảng**, mỗi bảng một policy `tenant_isolation`.
  - Phần lớn được bật bằng vòng `FOREACH … EXECUTE format(…)`: `db/migrations/0001_win.sql:68-71`, `0003_kho_vet_ben.sql:77-81`, `0004_phieu_chenh_lech.sql:103-107`, `0009_kho_bao_cao_ngay.sql:142-144`.
  - Phần còn lại viết thẳng: `0006_so_nap_du_lieu.sql:31-34`, `0008_vector_tai_lieu.sql:15-18`.
  - [ĐO 23/11] Grep theo mẫu "ALTER TABLE x FORCE" chỉ ra 2 bảng; mở tệp ra đọc thì đủ 16. Đây là ví dụ thật của luật "grep ra 0 chưa phải bằng chứng là thiếu".
- **Từ chối vai vượt RLS** (superuser hay BYPASSRLS) ngay lúc mở kết nối: `platform/pgstore/pgstore.go:42-61`, `platform/pgstore/knowledge_sql.go:53-57`.
- **Quyền là của phần mềm, không nằm trong prompt:** vai nghiệp vụ ánh xạ sang capability và phạm vi dữ liệu (`tenants/construction/pack/policy.yaml:1-11`).
- **Che dữ liệu trong vết:**
  - người không toàn quyền chỉ thấy phạm vi của mình (`core/pipeline/scope_redact.go`, gọi ở `ask.go:333-344`);
  - câu mang chuỗi giống bí mật thì không trích chữ nào vào vết (`ask.go:345-351`).
- **Vết bền:**
  - bản ghi quyết định và phát lại (`ask.go:406`, `ask.go:474`), lưu ở `platform/pgstore/vet.go`;
  - token theo lượt và theo model ghi vào `usage_records` (`vet.go:252`);
  - lưu vết lỗi thì **không giao câu trả lời** (`cmd/eais/server.go:267-275`). Riêng lượt lệnh đã thực thi xong thì vẫn trả kết quả, chỉ bỏ `trace_id` (`server.go:512-523`).

### Còn thiếu [CODE]
- **Xác thực thật.** `eais serve` chỉ chạy `-dev` và chỉ nghe loopback; token dev là thông tin công khai suy từ `world.yaml` (`cmd/eais/auth.go:41-43`; `cmd/eais/main.go:35-46`).
- **Hạn mức theo tenant** (trả 429 khi vượt). `usage_records` ghi token, nhưng phiên viết không thấy chỗ nào chặn.
- **Dòng công bố "bạn đang trao đổi với AI" do code chèn.** Không có trong `tenants/construction/pack/templates.yaml` (đã đọc trọn 50 dòng). Cần có trước khi phục vụ người ngoài; luật AI Việt Nam (Luật 134/2025/QH15) [NGOÀI] đòi điều này.
- **Câu hứa chuyển người mà không chuyển.**
  - Mẫu `needs_review` báo "đã chuyển người phụ trách đối soát" (`tenants/construction/pack/templates.yaml:24`).
  - Nhưng luồng hỏi chỉ đặt `ActionEscalate` (`ask.go:558`), và chỗ duy nhất đọc nó là phần hiển thị vết (`observability/traces/step.go:444`).
  - Không có hàng chờ hay phiếu nào được tạo. `ROADMAP-DAY-DU.md` §5 L2 đã ghi một lỗi cùng lớp từ ngày 21/10.

### Thực hành 5
- Viết một test âm: principal của tenant A hỏi thực thể của tenant B thì ra 0 kết quả, kể cả trong vết. Có mẫu sẵn ở `tenants/construction/pham_vi_cheo_test.go` [REPO].
- Đột biến bằng `scripts/mutate.sh`: bỏ dòng `FORCE ROW LEVEL SECURITY` của một bảng trong một bản migration tạm, rồi xem test PG nào phải đỏ. Danh mục đột biến có sẵn ở `scripts/dot-bien/` (44 tệp).

### Tự kiểm
- Vì sao vai ứng dụng không được là superuser, dù nó "chỉ đọc"?

---

## Bậc 6. Hành động: lệnh, quy trình, sự kiện (L3–L5)

**Đọc gốc:** `AGENTS.md` §14 (model chỉ đề xuất, hệ quyết) và §15 (workflow sở hữu trạng thái); hợp đồng việc `docs/viec/1-hanh-dong/HOP-DONG.md`.

### Luồng lệnh C0–C7 đã có, gọi model 0 lần [CODE]

| Bước | Việc | Mã `execution/commands/pipeline.go` |
|---|---|---|
| C0 | nhận, kiểm hình dạng yêu cầu | `:421` |
| C1 | tenant | `:488` |
| C2 | hiểu lệnh: bỏ qua ở Phase 1, vì đầu vào đã có cấu trúc | `:57`, `:407` |
| C3 | tham số | `:511` |
| C4 | quyền | `:547` |
| C4b | sổ chống trùng (idempotency) | `:602` |
| C5 | luật nghiệp vụ | `:651` |
| C6 | ghi | `:816` |
| C7 | **đọc lại để xác minh** | `:905`, `:926` |

Kết quả chỉ có ba trạng thái (`execution/commands/command.go:37-39`):
- **DONE:** đã ghi, và đọc lại thấy đúng ngay trong lượt này;
- **UNKNOWN:** không biết đã ghi hay chưa, hoặc đọc lại không xác nhận được. Thử lại thì phải dùng cùng khoá chống trùng;
- **FAILED:** biết chắc lượt này không để lại phiếu mới.

Một hệ chỉ báo "thành công / thất bại" sẽ nói dối đúng vào lúc mạng đứt sau COMMIT.

### Còn thiếu
- **WORKFLOW và EVENT.** Route WORKFLOW hiện trả lỗi (`ask.go:328-331`); `ROADMAP-DAY-DU.md` §5 L4 và L5 mới là kế hoạch. Trước khi tự viết máy trạng thái, hãy so với các công cụ có sẵn (câu 9 của cổng QuânIT).
- **Người duyệt hành động rủi ro cao.** Đã có mã lý do `HUMAN_REVIEW_REQUIRED` (`command.go:174`). Hàng chờ duyệt gắn băm nội dung bản nháp thì phiên viết chưa kiểm (mục 13).

### Thực hành 6 [REPO]
- Đọc `execution/commands/k1v2_doclai_test.go` (đọc lại) và `k1v2_idem_test.go` (chống trùng). Ghi ra những ca nào dẫn tới UNKNOWN.
- Tự trả lời: rút dây mạng ngay sau COMMIT thì lượt này trả gì, và lượt thử lại trả gì?

---

## Bậc 7. Chứng minh: đo trước, mở sau (L8)

**Đọc gốc:** `ROADMAP-DAY-DU.md` §5 L8; `AGENTS.md` §22–§24; ADR-0006 (bộ giữ lại độc lập); ADR-0007 (bộ chấm G7 v2).

### Trong repo [REPO]
- **Bộ chạy và bộ ca:** `evals/runner.go`, `evals/cases.go`. Nhánh nền ở `evals/baseline/`; so cặp ở `evals/mcnemar/`; G7 ở `evals/g7.go`.
- **Đột biến:** `scripts/mutate.sh <tệp> <chuỗi gốc> <chuỗi đột biến> [nhãn]`, danh mục ở `scripts/dot-bien/`.
- **Bộ giữ lại:** `scripts/chay-giu-lai.sh`, chỉ chạy trên database riêng `eais_giu_lai` (`docs/ops/README.md` §3).

### Luật về con số [NGOÀI; ĐO 23/11 bằng awk]
- **Ngưỡng tự trả lời suy từ chi phí, không chọn số đẹp.** Hệ tự trả lời khi P(đúng) > 1 − C_người / C_sai.
  - Câu sai đắt gấp 5, 10, 20, 50 lần một lần chuyển người thì ngưỡng lần lượt là 0,80; 0,90; 0,95; 0,98.
  - Giữ một dải chết quanh ngưỡng.
- **Muốn nói "lỗi ≤ 1%" với độ tin 95%** thì cần 299 ca liên tiếp không lỗi, chấm mù. Nếu có 1 lỗi thì cần 473 ca; có 2 lỗi thì cần 628 ca.
  - 50 ca không lỗi chưa chứng minh gì: một nhánh có lỗi thật 2% vẫn có 36,4% khả năng không lộ lỗi nào trong 50 ca.
- **Cỡ mẫu:** 100–200 câu chỉ thấy được chênh lệch khoảng 10 điểm, khi so theo cặp. Luôn báo kèm khoảng tin cậy ([Miller, 2024](https://arxiv.org/pdf/2411.00640)).
- **temperature 0 vẫn không tất định:** một model ở temperature 0 vẫn cho 80 bản khác nhau trên 1.000 lần gọi ([Thinking Machines, 2025](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)). Câu trả lời nhất quán đến từ mẫu câu, kho đáp án và việc lưu nguyên văn, không đến từ temperature.
- **Hệ không bịa phải chấp nhận nhịn** ("không biết") ([Kalai và cộng sự, 2025](https://arxiv.org/html/2509.04664)).

### Bẫy đánh giá đã gặp [NGOÀI]
- Nhãn sửa sau khi đã có dự đoán: bộ đó đạt 86%, còn bộ giữ nhãn gốc chỉ đạt 50%.
- Câu hỏi do agent soạn đạt 73%, trong khi câu hỏi thật chỉ đạt 14%.
- Bộ golden do LLM sinh ở temperature 0,7.
- "PASS" của bảng phân tích thật ra là tỉ lệ có trả lời.
- Điểm NaN của bộ chấm bị kẹp thành 1,0.
- Xanh rỗng: 0 test được chạy vì bộ lọc không khớp.

### Thực hành 7
- Chạy một dòng của `scripts/dot-bien/` theo `docs/ops/README.md` §3; kỳ vọng ra "BỊ BẮT".
- Tự viết một đột biến mới cho S9 (đổi một con số trong bản nháp), rồi xem test nào đỏ.

---

## Bậc 8. Tri thức (RAG) làm đúng (L6)

**Đọc gốc:**
- `ROADMAP-DAY-DU.md` §5 L6;
- `docs/ROADMAP-RAG.md`: mindset, 4 luồng, các nấc RAG-0…RAG-8. Theo D-RAG-00, phần này làm sau MVP;
- `AGENTS.md` §12–§13: RAG chỉ là một nguồn ngữ cảnh.

### Chuỗi chuẩn [NGOÀI]
1. chunk theo cấu trúc: Điều → Khoản → Điểm đủ cấp, bảng giữ nguyên khối;
2. embed **đường dẫn mục cộng toàn văn**;
3. hybrid BM25 + dense, trộn bằng RRF;
4. rerank, chỉ khi đo thấy cần;
5. **kiểm đủ bằng chứng bằng phép kiểm tất định trước**;
6. sinh câu có trích dẫn;
7. kiểm câu trích khớp chuỗi trong nguồn, và mọi số đều có nguồn;
8. thiếu thì nói là thiếu.

Bằng chứng định hướng [NGOÀI]:
- Kho có phiên bản, lọc theo ngày hiệu lực, đưa độ đúng từ 2,7% lên 98,3% ([Temporal Misgrounding](https://arxiv.org/html/2608.09393v1)).
- Ở 32K token, 11/13 model tụt dưới một nửa so với khi ngữ cảnh ngắn ([NoLiMa](https://arxiv.org/abs/2502.05167)). Vì vậy "nhét cả tài liệu" phải đo trước.

### Trong mã [CODE]
- Truy xuất lọc theo tenant và capability trước khi xếp hạng (`ask.go:747-757`).
- **Vector của đoạn tài liệu:** bảng `document_vectors`; cosine tính trong ứng dụng, chỉ trên những đoạn người hỏi được đọc (`db/migrations/0008_vector_tai_lieu.sql:1-7`). Thiếu vector thì **báo lỗi, không âm thầm lui về chỉ dùng từ khoá** (`intelligence/rag/semantic.go:40-41`, `:134`).
- **Tài liệu có phiên bản** (migration `0007`). Nhiều bản cùng hiệu lực, hoặc không có bản nào đang hiệu lực, thì hệ nói rõ, không chọn bừa (mẫu `knowledge_version_conflict` và `knowledge_no_effective` trong `templates.yaml`).
- **S9 cho tri thức nhiều lớp:** số có căn cứ, số theo loại, đối tượng thuộc nhóm loại trừ nhau (`ask.go:880-957`).

### Không làm trước khi có số đo đòi [NGOÀI]
- **Để LLM chọn cách chunk cho từng tài liệu.** Chưa nghiên cứu nào chứng minh cách này thắng cấu hình đơn tốt nhất. Một dự án chunking thích ứng mã mở, khi đo lại, thua cách cắt cố định ở 4/4 tài liệu.
- **Ngữ cảnh do LLM viết cho từng chunk** (contextual retrieval). Một bản lặp độc lập cho thấy chỉ ghép đường dẫn mục đã ngang hoặc hơn, trong khi tốn gấp 5,8–8,7 lần token.
- **Agentic RAG đa bước, GraphRAG.** Có lợi ở câu đa bước, có hại ở câu tra cứu đơn, và chậm hơn nhiều lần. Khi cân bằng ngân sách token, phần lớn lợi thế biến mất.

### Thực hành 8 [REPO]
- Đọc `examples/01-knowledge-base/README.md` và `examples/01-knowledge-base/kho_test.go`. Với tài liệu nghỉ phép có hai bản, ghi ra câu trả lời mong đợi khi hỏi theo ngày nằm trước và sau ngày bản 1 hết hiệu lực.
- Đọc `tenants/construction/pipeline_rag_test.go` và `cmd/eais/rag_e2e_test.go`. Tìm một ca "không có tài liệu" và một ca "nhiều bản cùng hiệu lực", rồi ghi kết cục mong đợi của từng ca.

---

## Bậc 9. Nâng cao: chỉ mở khi số đo đòi (T2)

**Đọc gốc:** `AGENTS.md` §19 (capability gates) và §38 ("Failure cụ thể nào đang buộc EAIS phải có thứ này?").

| Thành phần | Chỉ mở khi | Hiện ở EAIS |
|---|---|---|
| Router học (encoder tiếng Việt fine-tune, hoặc SLM) | luật trượt trên ca đo được; giảm ≥30% lỗi so với luật **và** so với encoder, qua ≥3 lượt; có ba vùng (tự xử lý / hỏi lại / chuyển người) và dải chết | chưa; `IntentFallback` chỉ cho đổi sang một ý định tri thức (`ask.go:64-70`) |
| Detector "câu trả lời có ra ngoài nguồn không" | đã đo precision và recall trên nhãn người | chưa. Luật dùng: chỉ là **tín hiệu** chạy sau phép kiểm tất định; báo bịa thì đưa vào vùng duyệt, **không tự chặn** |
| Semantic cache | chỉ ở dạng **gợi ý** "Có phải bạn hỏi…?", không bao giờ tự trả lời | chưa (đúng hướng) |
| Full-text (nhét nguyên tài liệu) | đã đo độ dài hiệu dụng trên chính tác vụ | chưa |
| Vòng sửa, truy hồi đa bước | đo được là lớp câu đa bước đang hỏng; trần 3–5 vòng | chưa; mới có tách câu nhiều vế bằng luật tất định (`ask.go:1000`) |
| GraphRAG | lưu lượng thật có lớp câu tổng quát toàn kho | chưa |
| Contextual retrieval | thắng tiền tố đường dẫn mục ở cùng ngân sách token | chưa |
| Mở tự động theo nhánh | đi shadow → canary → tự động; ≥299 ca liên tiếp không lỗi; đổi model, prompt hay index thì quay về canary | chưa |
| Tự host với kernel batch-invariant | cần tái lập từng chữ cho kiểm toán | chưa; thường không cần, vì vết đã lưu nguyên văn |
| Chunk theo từng tài liệu | thắng cấu hình đơn tốt nhất, với nhãn khoá trước | chưa (đúng hướng) |

Router học (SLM) là thứ hay bị đòi sớm nhất. Ngay tác giả của một SLM router mã mở cũng dặn phải kiểm ngưỡng trên dữ liệu của chính mình trước khi dựa vào nó [NGOÀI].

---

## 10. Bản đồ 26 thành phần sang EAIS ở `b1a1ebd`

Ba tier:
- **T0** nền bắt buộc: thiếu thì không bật AI;
- **T1** lõi chất lượng;
- **T2** mở rộng: chỉ làm khi số đo đòi.

Trạng thái (CÓ / MỘT PHẦN / CHƯA) xét theo mã [CODE]. "Chưa kiểm" nghĩa là phiên viết chưa đọc tới.

| # | Thành phần | Trạng thái | Căn cứ |
|---|---|---|---|
| C0.1 | Danh tính, phạm vi, hạn mức | MỘT PHẦN | có: tenant lấy từ principal, vai ánh xạ sang capability và phạm vi. Thiếu: xác thực thật, hạn mức theo tenant (Bậc 5) |
| C0.2 | Kho tri thức có phiên bản, vòng đời, ACL | MỘT PHẦN | có: phiên bản (migration 0007) và ACL theo chủ sở hữu (ADR-0016). Chưa kiểm: đếm khớp chunk = vector = mục lexical |
| C0.3 | Logic nghiệp vụ bằng code + validator | CÓ | route số liệu gọi model 0 lần; tham số và luật của lệnh (C3, C5) tất định |
| C0.4 | Lọc trước theo tenant, ACL, hiệu lực | CÓ | RLS FORCE 16/16; truy xuất lọc trước khi xếp hạng; vector chỉ tính trên đoạn được đọc |
| C0.5 | Kết thúc an toàn, không fallback âm thầm | MỘT PHẦN | có: 8 kết cục và mẫu câu cố định. Thiếu: "trả lời một phần", "hết hạn mức", và câu hứa chuyển người mà không chuyển |
| C0.6 | Vết có phiên bản | CÓ | bản ghi quyết định, phát lại, phiên bản mã và pack; lưu vết lỗi thì không giao câu trả lời (`server.go:267-275`) |
| C0.7 | Bộ đo, golden set, cổng hồi quy | MỘT PHẦN | có: bộ giữ lại, nhánh nền, McNemar, đột biến. Chưa có: CI chạy PostgreSQL, bộ chấm v2 khoá (`ROADMAP-DAY-DU.md` §5 L8, L9 [REPO]) |
| C0.8 | Pháp lý tối thiểu | CHƯA | không có dòng công bố AI do code chèn; chưa có phiếu phân loại rủi ro cho từng use case |
| C1.1 | Chuẩn hoá đầu vào tiếng Việt | CÓ | `data/normalization/`. Chưa kiểm: khôi phục dấu chạy song song với bản gốc |
| C1.2 | Truy hồi một lượt mạnh | MỘT PHẦN | có: từ khoá và vector đã lọc quyền. Chưa kiểm: rerank |
| C1.3 | Kiểm đủ bằng chứng | CÓ | S7 tất định; thiếu thì `INSUFFICIENT_EVIDENCE` |
| C1.4 | Sinh câu: mẫu trước, LLM có trích dẫn | CÓ | mẫu cho số liệu; `Extractive` mặc định; model chỉ khi pack bật |
| C1.5 | Kiểm đầu ra bằng code | CÓ | `Fidelity`, `BindClaims`, `TypedFidelity`, `Subjects` |
| C1.6 | Định tuyến: luật trước, ba vùng | CÓ (phần luật) | câu ngoài luật đi REJECT, có hỏi lại. Ba vùng xác suất chưa áp dụng vì chưa có router học |
| C1.7 | Người duyệt hành động rủi ro cao | MỘT PHẦN | có mã lý do `HUMAN_REVIEW_REQUIRED`. Chưa kiểm: hàng chờ duyệt gắn băm |
| C1.8 | FAQ đã duyệt, cache chính xác | CHƯA | không thấy cache câu trả lời; đúng hướng khi chưa có số đo đòi |
| C2.1–C2.10 | Mở rộng | CHƯA | xem Bậc 9 |

---

## 11. Phản mẫu đã gặp ở hệ thật [NGOÀI, ẩn danh]

Rút từ audit hai hệ chatbot đa tenant thật ngày 23/11/2026. Không mang tên, số liệu hay dữ liệu của tổ chức nào. Cột phải ghi EAIS đã chặn lỗi đó bằng gì, hay chưa.

| Phản mẫu | Cơ chế hỏng | Ở EAIS |
|---|---|---|
| Bộ dò "khách không được trả lời" đọc một bảng mà nền tảng đã thôi cập nhật | báo 0 suốt nhiều tháng trong khi khách vẫn chờ; cron vẫn chạy đều nên không lỗi nào nổi lên | chưa có cảnh báo "nguồn ngừng có dòng mới". `eais gaps` báo lỗ hổng kho, không báo nguồn ngừng [ĐỀ XUẤT] |
| Con trỏ quét tăng dần đi cùng điều kiện "tin đã cũ hơn N phút" | mỗi tin chỉ được xét một lần, đúng lúc nó chưa đủ tuổi, nên điều kiện gần như không bao giờ đúng | bài học cho mọi bộ dò chạy định kỳ: con trỏ chỉ được đi tới phần đã đủ điều kiện |
| Câu hứa "đã chuyển người" mà không tạo việc nào | khách tin là có người xử lý | **EAIS đang mắc** (Bậc 5) |
| Tool thanh toán lấy số tiền và thời hạn do LLM điền | khách thương lượng trong chat là đổi được giá | route số liệu không gọi model; tham số và luật của lệnh do code xử lý (C3, C5) |
| Nén ngữ cảnh cắt mất dòng "Giá tham khảo" trước khi tới model | câu trả lời thiếu giá mà không ai biết | chưa có bước nén; nếu thêm thì phải đo recall trước và sau bước nén |
| Cache câu trả lời không gồm người hỏi và lịch sử | hai người hỏi "chi tiết" nhận cùng một câu | chỉ lượt route tri thức được ghi vào lịch sử (`ask.go:361-364`); chưa có cache |
| Đường xoá dữ liệu cá nhân bỏ sót một bảng lịch sử không có cột tenant, không có RLS | xoá "xong" nhưng dữ liệu vẫn được nạp lại cho model | mọi bảng có tenant và RLS FORCE; chưa có đường xoá dữ liệu cá nhân |
| Bộ đo tự lừa (xem Bậc 7) | số đẹp mà không phản ánh chất lượng | bộ giữ lại khoá băm, đột biến, soát độc lập |
| Dựng bản sao DB qua một định dạng trung gian | kiểu cột bị đổi (`timestamp` thành `timestamptz`, mảng thành chữ), nên SQL chạy khác bản gốc | dùng `pg_dump` và `pg_restore`, rồi so schema và số dòng với bản gốc |

---

## 12. Tài liệu lệch với mã (phát hiện khi viết, chưa sửa)

Theo `AGENTS.md` §26 và §33: báo lại, không tự sửa ngoài phạm vi.

| Observed | Impact | Suggested follow-up |
|---|---|---|
| `AGENTS.md` §25 ghi `execution/` là "đích, chưa có thư mục", nhưng đã có `execution/commands/` và `execution/reports/` | người đọc tưởng chưa có luồng lệnh | sửa §25 trong lần cập nhật repo map tới |
| `ROADMAP-DAY-DU.md` §3 (P4) và §5 L3 ghi "0 dòng" (mốc `d6afad7`), nhưng luồng lệnh C0–C7 đã có ở `execution/commands/pipeline.go` | cột "Hiện có" của roadmap đã cũ | đo lại cột "Hiện có" theo mốc mới và ghi rõ mốc |
| `ROADMAP-DAY-DU.md` §5 L7 ghi "chi phí theo lượt (chưa có)", nhưng `usage_records` đã ghi token theo lượt và theo model (`platform/pgstore/vet.go:252`) | như trên | như trên |
| Luồng L0–L10 có hai bản: `ROADMAP-DAY-DU.md` §5 và `docs/01-architecture.md` §4 | hai bản sẽ lệch dần | giữ một bản chính, bản kia trỏ sang |
| `docs/CONVENTIONS.md` §8 trỏ tới `core_has_no_tenant_names_test.go`, nhưng tệp này không còn; test thật là `TestSharedCodeHasNoTenantLiterals` (`architecture_test.go:59`), danh sách tên ở `:57` | người đọc không tìm được cổng | sửa tên tệp ở §8 |

## 13. Chưa kiểm

| Unknown | Impact | How to verify | Blocked work |
|---|---|---|---|
| Các lệnh thực hành có chạy ra đúng như mô tả ở `b1a1ebd` không | bài thực hành có thể lệch | chạy `docs/ops/README.md` §3 và so với mốc | không |
| Đường truy xuất có rerank không | C1.2 có thể là CÓ | đọc `intelligence/rag/rag.go` và `semantic.go` | không |
| Có đếm khớp chunk = vector = mục lexical sau mỗi lần nạp không | C0.2 | đọc đường nạp tài liệu, viết test | không |
| Hàng chờ duyệt hành động có gắn băm bản nháp không | C1.7 | đọc `execution/commands/` và hợp đồng việc 1 | không |
| Danh sách lỗi im lặng L1 (mốc `d6afad7`) còn đúng ở `b1a1ebd` không | Bậc 4 | chạy lại bộ H1 | không |
