# Báo Cáo Phân Tích 100% Dự Án `enterprise-ai-control-layer` (EAIS) & Chiến Lược Hợp Nhất Với Database `10.0.1.160` + 2 Repo `10.0.1.130`

> **Câu hỏi chiến lược của Chủ dự án:**
> Đã có sẵn dự án [`/home/luannt/application/opensource/enterprise-ai-control-layer`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md) (**EAIS**), cộng với 2 repo đang chạy Production kéo từ `10.0.1.130` (`workgpt_master_ragbot` NestJS & `ragbot` Python) và cụm Database thật trên `10.0.1.160:5432` (`uat_workgpt_ai`, `hieulv_dev_workgptai`, `abms_devnew`, `worklog_uat`):
> **Nên build mới, hay sửa thẳng vào 2 repo clone từ `130`, hay lấy `enterprise-ai-control-layer` (EAIS) làm Base chính rồi custom/rút tinh hoa ghép vào?**

---

## 1. Phán Quyết Kiến Trúc Ngay Ở Dòng Đầu: KHÔNG Build Mới & KHÔNG Lấy 2 Repo `130` Làm Lõi — Hãy Lấy `enterprise-ai-control-layer` (EAIS) Làm Lõi Base Duy Nhất!

Khi đọc 100% mã nguồn và tài liệu của [`enterprise-ai-control-layer`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/AGENTS.md), câu trả lời rõ ràng tuyệt đối:

1. **`enterprise-ai-control-layer` (EAIS) CHÍNH LÀ cái "Universal Enterprise AI Base" mà bạn đã dày công xây dựng theo đúng triết lý của video QuânIT!**
   * Ngay trong [`docs/ROADMAP-DAY-DU.md` §4.1](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/ROADMAP-DAY-DU.md#L95-L110), dự án này đã mã hóa trực tiếp **"Cổng QuânIT (9 câu hỏi)"**, bài toán báo cáo dầu qua Zalo (`"4k" -> 4.000 L`), mô hình quyết định không sinh chữ `ProtocolDecide = "typed_questions"` (tức `Jev/Kev` trong [`intelligence/models/decide.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/models/decide.go)), cổng kiểm chứng 6 chiều ở `S9` ([`reliability/validation/binding.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/validation/binding.go)), và cầu nối ứng dụng chat ([`cmd/chatbridge`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/README.md)).
   * Độ chín kỹ thuật của `enterprise-ai-control-layer` vượt xa một dự án mẫu: **~2.475 tests có PostgreSQL 17 (`RLS FORCE`)**, **69+ phép thử đột biến (mutation tests)**, bộ giữ lại độc lập khoá băm (`H1, H3, H4, P1, 0a`), và cổng kiến trúc AST ([`architecture_test.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/architecture_test.go)) cấm lõi chung mang tên tenant hay nhận `tenant_id` từ request body.
2. **Tại sao EAIS lại đang bị kẹt ở mục `Phụ thuộc số 1 (D-RM-03)`?**
   * Nhìn vào [`README.md` dòng 35](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md#L35) và [`docs/ROADMAP-DAY-DU.md` §7](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/ROADMAP-DAY-DU.md#L367-L380) của EAIS:
     > *"Phụ thuộc số 1: Chưa có doanh nghiệp / người nghiệp vụ thật (D-RM-03) ⇒ mọi kết luận trên dữ liệu giả lập (seed 42). Fuel đạt các câu kỹ thuật và trượt các câu phía doanh nghiệp vì tenant hư cấu, không có khách."*
   * Trong khi đó, cụm DB **`10.0.1.160:5432` (`uat_workgpt_ai` + `hieulv_dev_workgptai` + `abms_devnew` + `worklog_uat`)** chính là **Doanh nghiệp thật 100%** với `92.356` tin nhắn đa kênh, `6.816` file PDF/XLSX/Ảnh/Audio, `141` cuộc gọi ghi âm, `112.615` email ABMS và `9.521` giao dịch tài chính!
   * Đưa dữ liệu thật của `uat_workgpt_ai` (và sau đó là `abms_devnew`) vào làm Tenant/Pack thực tế cho EAIS sẽ **đập tan nút thắt `D-RM-03` của EAIS ngay lập tức**!

### Bảng so sánh 3 phương án để chốt quyết định

| Phương án | Ưu điểm | Nhược điểm chí mạng | Quyết định |
| :--- | :--- | :--- | :---: |
| **1. Build một repo Base mới từ con số 0** | Tự do vẽ lại từ đầu. | Phải viết lại toàn bộ bộ chuẩn hóa số tiếng Việt, bộ đọc vết `S0–S10`, `RLS FORCE`, bộ khử trùng `TR1–TR3`, bộ kiểm 6 chiều `BindClaims` mà EAIS đã mất hàng trăm commit và 2.475 test để rèn ra. | ❌ **BỎ** |
| **2. Sửa thẳng vào 2 repo clone từ `130` (`workgpt_master_ragbot` + `ragbot`) làm Base** | Đang nối sẵn với DB WorkGPT. | • `workgpt_master_ragbot` (NestJS) bị khóa cứng vào 160 bảng `zalo_workgpt_*`, không thể tách làm Base cho `ABMS` hay ngành khác.<br>• `ragbot` (Python) chỉ là động cơ RAG (`L6`), thiếu hoàn toàn mặt phẳng Sự thật/Đối soát đa nguồn (`sourceoftruth`), thiếu Hành động có kiểm soát (`C0–C7`), và RLS đang bị vô hiệu hóa bởi superuser. | ❌ **KHÔNG LẤY LÀM LÕI** *(Chỉ giữ làm Dịch vụ Vệ tinh / Nguồn rút thuật toán)* |
| **3. Lấy `enterprise-ai-control-layer` (EAIS) làm LÕI BASE CHÍNH + Rút tinh hoa từ 2 repo `130` + Cắm vào DB `uat_workgpt_ai` & `abms_devnew`** | • Tận dụng 100% kỷ luật thép của EAIS (Go Control Plane, `S0–S10`, `TR1–TR3`, `C0–C7`, `chatbridge`).<br>• Tuân thủ đúng `CLAUDE.md §18` của EAIS: **Go giữ Control Plane; Python (`ragbot`) chỉ làm specialized compute (OCR/PDF/Embedding/Rerank); NestJS (`workgpt_master_ragbot`) là app kênh chat ở Chế độ A/B**. | Cần viết Adapter/Pack nối EAIS với schema của `uat_workgpt_ai` (Message Log) và bổ sung vài mảnh thuật toán từ `ragbot` sang EAIS. | ✅ **CHỌN (TỐI ƯU 100%)** |

---

## 2. Giải Phẫu 100% Các Luồng Đang Có Trong `enterprise-ai-control-layer` (EAIS)

Để custom và mở rộng đúng chỗ, dưới đây là bản đồ giải phẫu toàn bộ **7 Mặt phẳng (`P1–P7`)** và **11 Luồng (`L0–L10`)** đang chạy trong mã nguồn Go của `enterprise-ai-control-layer`:

```mermaid
flowchart TB
    subgraph ENTRY["CÁC CỔNG VÀO (Entrypoints trong cmd/)"]
        CB["cmd/chatbridge (Cầu Webhook ứng dụng chat)<br/>• Nhận POST /v1/hooks/chat-question -> Trả 202 Queue<br/>• Lọc @bot, lời gọi rỗng, câu trỏ ảnh, che secret (traces.Sanitize)<br/>• Đọc ngữ cảnh & lịch sử từ DB chat (CHAT_DB_URL - ngu_canh.go)<br/>• Định tuyến theo phòng: EAIS_ROOMS -> /v1/ask | Cầu lai fallback | IMAGE_ROOMS / FILE_ROOMS"]
        API["cmd/eais (HTTP Server & CLI)<br/>• POST /v1/ask (Luồng Hỏi S0-S10)<br/>• POST /v1/ingest (Luồng Nạp L1)<br/>• POST /v1/commands/<tool> (Luồng Lệnh C0-C7)<br/>• POST /v1/evidence (Truy hồi bằng chứng cho chatbridge)<br/>• GET /v1/trace/<id> & CLI eais trace diff"]
        CB -- "Gọi /v1/ask hoặc /v1/evidence" --> API
    end

    subgraph L1_DATA["MẶT PHẲNG P1: DỮ LIỆU & SỰ THẬT (L1 Data Digestion & Reconciliation)"]
        ING["data/ingestion (ingest.go, readers.go, sources.go)<br/>• Đọc 6 định dạng: CSV, XLSX, JSON, JSONL, PDF lines, Free-text chat<br/>• Gán nghĩa (Metric) tất định theo loại nguồn (sources.yaml)<br/>• Kế thừa thực thể theo người gửi trong ngày (CarryEntity)<br/>• Cách ly có lý do (Quarantine: duplicate, unparseable, unknown_entity, out_of_range)"]
        REP["execution/reports (Phase 0a - engine.go, tr12.go, tr3.go, pg.go)<br/>• Kho báo cáo ngày: ACCEPTED / HELD / QUARANTINED / DUPLICATE<br/>• Khử trùng 3 tầng: TR1 (khóa nguồn) -> TR2 (vân tay nội dung) -> TR3 (nghi trùng trong cửa sổ W)<br/>• Bất biến settle tới điểm bất động + Khóa tư vấn PG chống deadlock 40P01<br/>• Nguyên thủy Retract (thu hồi), Amend (đính chính), Decide (người duyệt)"]
        SOT["data/sourceoftruth (catalog.go, query.go)<br/>• Xếp hạng thẩm quyền (authority rank) theo từng chỉ số + dung sai (tolerance)<br/>• Phát hiện xung đột nguồn (SOURCE_CONFLICT) & Ngang hạng -> HUMAN_REVIEW_REQUIRED<br/>• Tính chỉ số dẫn xuất (derived metrics) & So sánh 2 nguồn (Compare)"]
        ING --> SOT
        REP --> SOT
    end

    subgraph L2_ASK["MẶT PHẲNG P2, P3, P5: LUỒNG HỎI S0 -> S10 (core/pipeline/ask.go)"]
        S0_1["S0 ACCEPT (Kiểm trần 2000 runes) -> S1 TENANT (Lấy từ token Principal, gắn GUC eais.tenant_id cho PG RLS FORCE)"]
        S2["S2 NORMALIZE (data/normalization/engine.go)<br/>• Gấp ký tự nhìn giống (foldLookalikes) + NFC + ToneKey ('hoá'='hóa', 'bí'!='bị')<br/>• Đọc số Việt (chữ số, chữ 'ba nghìn tám rưỡi', nhóm nghìn cách, số âm, '4k', '4 củ')<br/>• Bắt dấu ước lượng ('~', '≈', 'khoảng'), ngày tương đối, mã quy chuẩn, viết tắt"]
        S3["S3 RESOLVE (data/entityresolution/resolver.go)<br/>• Khớp bí danh dài nhất + Mã theo namespace nguồn<br/>• Mơ hồ -> trả danh sách ứng viên; Gỡ mơ hồ theo thực thể cha (narrow_parent)"]
        S4["S4 INTENT (intelligence/intent + models/decide.go + rewrite.go)<br/>• Luật từ khóa + Mệnh đề trọng tâm + D7 vật tư mặc định<br/>• Dự phòng B1 (dò chỉ mục tri thức) + Viết lại câu nối tiếp + Decide (Jev/Kev typed_questions)"]
        S5["S5 ROUTE & POLICY (intelligence/router + core/policy)<br/>• Quyền đóng mặc định; Quyền + Phạm vi từ CÙNG một vai (Q11)<br/>• Cổng phán quyết câu xác nhận ('...đúng không?') fail-closed (confirmClaims)<br/>• Phân nhánh: SQL_QUERY | CALCULATION | RAG | HYBRID | CLARIFICATION | REJECT | HUMAN_ESCALATION"]
        S6_7["S6 EXECUTE & S7 CONTEXT<br/>• Nhánh Số liệu: Truy vấn sourceoftruth (0 gọi model)<br/>• Nhánh RAG (intelligence/rag): Lọc Tenant + Vai + Phạm vi + Bản hiệu lực TRƯỚC khi chấm<br/>  -> Luật mục không tồn tại ('Điều 999') -> Từ khóa IDF / Hybrid Vector+RRF+Rerank -> Khôi phục dấu"]
        S8["S8 GENERATE<br/>• Route số liệu / Clarify / Reject: Render từ Template YAML (0 gọi model)<br/>• Route RAG: Extractive hoặc gọi Model (answer_mode: chi_bang_chung | bang_chung_va_kien_thuc_nghe)"]
        S9["S9 VALIDATE (reliability/validation)<br/>• BindClaims 6 chiều (chủ thể, chỉ số, kỳ, giá trị, đơn vị, nguồn) bằng bộ đếm số độc lập (CountNumbers)<br/>• Bound + ForbidDimensions + ForbidUnitWords (chặn lấy số vận hành từ văn bản SOP)<br/>• Kiểm số theo loại (number_kinds: số bằng chứng, số người hỏi gõ, phép tính tự tính lại)"]
        S10["S10 RESPOND & TRACE (observability/traces)<br/>• Che thực thể ngoài phạm vi (scopeRedactor) + Che bí mật (Sanitize)<br/>• Ghi vết bền S0-S10 + Dấu vân tay câu giao + Bản ghi Decision phát lại được 100% (Replay)"]
        S0_1 --> S2 --> S3 --> S4 --> S5 --> S6_7 --> S8 --> S9 --> S10
    end

    subgraph L3_CMD["MẶT PHẲNG P4: LUỒNG LỆNH CÓ KIỂM SOÁT C0 -> C7 (execution/commands)"]
        CMD["pipeline.go & pgticket.go<br/>C0 Cấp TraceID -> C1 Kiểm Schema 4 trường -> C2 Kiểm Quyền kép (tickets.create + metrics.read)<br/>-> C3 Tự tính lại chênh lệch từ sourceoftruth -> C4 Khóa Idempotency (command_id) & Chống phiếu mở trùng<br/>-> C5 Ghi PG trong Transaction RLS -> C6 ĐỌC LẠI (Readback Verify) -> C7 Ghi Audit & Trả DONE / UNKNOWN / FAILED"]
    end

    API --> L1_DATA & L2_ASK & L3_CMD
    SOT -.-> S6_7 & CMD
```

---

## 3. Đối Chiếu Khoảng Trống (Gap Analysis): `EAIS` Đang Có Gì, `2 Repo 130` Có Gì, và `uat_workgpt_ai` Cần Gì?

Khi đặt 3 hệ thống cạnh nhau, chúng bổ khuyết cho nhau một cách đáng kinh ngạc:

| Hạng mục | `enterprise-ai-control-layer` (EAIS - Go) đã có gì? | Điểm EAIS đang thiếu / đang cần mở | Thứ rút từ `ragbot` (Python), `workgpt_master_ragbot` (NestJS) & `uat_workgpt_ai` đắp vào EAIS |
| :--- | :--- | :--- | :--- |
| **1. Cầu nối Chat (`chatbridge`) vs. Schema DB Chat thật** | `cmd/chatbridge/ngu_canh.go` đã có sẵn cơ chế đọc trực tiếp DB chat chỉ-đọc (`CHAT_DB_URL`) để lấy ngữ cảnh 5 phút, lịch sử 24h và file đính kèm! Nhưng câu SQL trong `ngu_canh.go:25-41` đang viết cho schema bảng `messages` & `conversation_participants`. | Chưa có driver/query đọc schema `zalo_workgpt_messages`, `zalo_workgpt_conversation`, `zalo_workgpt_google_storage_upload` của `uat_workgpt_ai` (12 kênh `channel_type`). | **Custom thêm 1 Adapter SQL trong `cmd/chatbridge` (hoặc `data/ingestion`)** ánh xạ trực tiếp bảng `zalo_workgpt_messages` + `zalo_workgpt_google_storage_upload` của `uat_workgpt_ai` vào `chatbridge` & `execution/reports`! |
| **2. Bộ Chuẩn Hóa Số & Tiếng Việt (`S2 Normalization`)** | `data/normalization` của EAIS cực mạnh: đọc cả số bằng chữ (*"ba nghìn tám rưỡi"*), nhóm nghìn viết cách (*"3 850 lít"*), dấu ước lượng (`≈`, `~`), ngày tương đối, `ToneKey`, gấp ký tự full-width. | Ở `data/normalization/qualifier.go`, một số từ đếm (`máy`, `xe`, `chuyến`, `lít`, `khối`) còn đang gắn với miền xây dựng (đã ghi nhận tại lỗi `F-030` trong `examples/02-sme-minimal/README.md`). Chưa có bộ đọc số tiền ghép kiểu thương mại Việt Nam `"1tr499"`, `"200k/1kw"`, kích thước `"8m x 45m"`. | • Chuyển danh từ đếm trong `qualifier.go` ra `lexicon.yaml` của từng Pack.<br>• Bổ sung quy tắc số tiền ghép tiếng Việt (`_TR_COMPOUND_RE`: `"1tr499" -> 1499000`) từ [`ragbot/src/ragbot/shared/number_format.py`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py) vào `data/normalization` của EAIS. |
| **3. Luồng Thu Báo Cáo / Tiêu Hóa Tin Nhắn (`L1` & `execution/reports`)** | `execution/reports` đã giải xong bài toán khó nhất: Khử trùng 3 mức `TR1/TR2/TR3`, trạng thái `ACCEPTED / HELD / QUARANTINED / DUPLICATE`, thu hồi (`Retract`), đính chính (`Amend`), khóa tư vấn chống deadlock PG! | Bước đọc chữ tự do (`ingest.go:freeText`) hiện mới chỉ bóc **1 thực thể + 1 con số đơn lẻ** (ví dụ: `"Máy 03 đổ 4k dầu"`). Chưa bóc được **bản ghi nhiều trường (Multi-slot Record)** từ tin nhắn chat thương mại (ví dụ: SĐT + Địa chỉ + Danh sách sản phẩm + Tổng tiền đơn hàng `500k + 20k ship = 520k`). | Mở rộng tầng trích xuất trước khi đưa vào `execution/reports`:<br>• Bóc tất định SĐT, Email, Link Maps, mã SP (`TA134`).<br>• Với đơn hàng/dự toán nhiều món: Dùng `Structured Extractor + Toán đối soát` ($\sum \text{items} + \text{ship} == \text{total}$) rồi đưa qua `execution/reports` để hưởng trọn bộ `TR1/TR2/TR3` & `QUARANTINED`! |
| **4. Hiểu Ý Định (`S4 Intent`) — Nút thắt số 1 của EAIS** | EAIS đã tự đo và kết luận: **S4 chỉ dùng luật từ khóa là SÀN của hệ** (làm trượt 13/15 ca H1, 20/25 ca H3). EAIS đã viết sẵn client `intelligence/models/decide.go` (`ProtocolDecide = "typed_questions"`, tức `Jev/Kev`) và `IntentFallback` B1. | Cần nối kết hợp **Bộ bắt tín hiệu số học/khoảng giá tất định** với **`decide.go` (`Jev/Kev`)** cho các câu hỏi thương mại/CRM (*"áo dưới 100k"*, *"đắt nhất"*, *"có bao nhiêu dịch vụ"*, *"đơn của anh Trí tới đâu"*). | Rút thuật toán bắt tín hiệu khoảng giá/so sánh nhất/đếm danh mục (kèm chốt chặn `"Thông tư 09/2020"` và `"bao nhiêu ngày/bước"`) từ [`ragbot/src/ragbot/shared/query_range_parser.py`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/query_range_parser.py) cài thẳng vào `S4/S5` của EAIS! |
| **5. Hậu Kiểm Số Học & Bảng Biểu (`S9 Validation`)** | `reliability/validation` của EAIS đã có `BindClaims` 6 chiều cho route số liệu và `ForbidUnitWords` / `CountNumbers` cực chặt. Nhưng khi bật `whole_tables: true` cho RAG ([`README.md:33`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md#L33)), chính tài liệu EAIS ghi rõ: *"đánh đổi: S9 không còn bắt được số lấy nhầm hàng khác cùng bảng"*. | Đang thiếu đúng thuật toán bắt lỗi **lấy nhầm số của hàng B gán cho hàng A trong cùng một bảng** khi `whole_tables: true`! | Rút nguyên thuật toán **`detect_cross_row_misattribution`** (dùng *row-discriminative tokens*) và **`detect_scope_overextension`** từ [`ragbot/src/ragbot/shared/numeric_fidelity.py`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/numeric_fidelity.py) & [`claim_fidelity.py`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/claim_fidelity.py) port sang Go trong `reliability/validation/` của EAIS! Đóng được ngay điểm mù của `whole_tables`! |
| **6. Hành Động Có Kiểm Soát (`L3 Command` & `Deterministic Sidecars`)** | `execution/commands` của EAIS đã có quy trình `C0–C7` chuẩn mẫu mực: Kiểm quyền kép $\rightarrow$ Tự tính lại từ nguồn sự thật $\rightarrow$ Khóa Idempotency $\rightarrow$ Ghi PG $\rightarrow$ **Đọc lại (Readback Verify)** $\rightarrow$ Audit. | Hiện `execution/commands` mới cài 1 lệnh duy nhất: `open_discrepancy_ticket` (mở phiếu chênh lệch dầu). Roadmap Phase 4b đang chờ mở lệnh cho **CRM (Chế độ A/B)**. | Rút mẫu hình `Connector -> Enricher -> CrmSink` (kèm `Idempotency-Key` `fb:<page>:<psid>`) từ [`workgpt_master_ragbot/src/modules/ragbot/lead/`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/lead/sinks.ts) đưa vào `execution/commands` của EAIS thành các lệnh có Readback Verify: `upsert_crm_person`, `create_verified_order`, `sync_abms_lead`! |

---

## 4. Kế Hoạch Hành Động Cụ Thể: Custom Mở Rộng Trên `enterprise-ai-control-layer` (EAIS) Với Database `uat_workgpt_ai` Như Thế Nào?

Thay vì viết một dự án mới rời rạc, bạn thực hiện **4 Bước Tích Hợp Phẫu Thuật (Surgical Integration)** ngay bên trong [`/home/luannt/application/opensource/enterprise-ai-control-layer`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md), giữ nguyên 100% các test cũ xanh và mở ra Tenant Doanh Nghiệp Thật đầu tiên từ `10.0.1.160:5432/uat_workgpt_ai`:

### Bước 1: Tạo Pack Doanh Nghiệp Thật từ `uat_workgpt_ai` (Nối tiếp `examples/02-sme-minimal` lên Dữ liệu Thật)
Trong EAIS đã có sẵn [`examples/02-sme-minimal`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/examples/02-sme-minimal/README.md) (mô hình phân cấp **`khach_hang` $\rightarrow$ `don_hang`**, chỉ số xuất kho & doanh thu VND). Bạn nâng cấp hoặc tạo tenant/pack **`workgpt_commerce`** (hoặc **`innocom_crm`**) đọc dữ liệu từ `uat_workgpt_ai`:
* **`pack/lexicon.yaml`:** Khai báo từ điển đơn vị tiền tệ (`đ`, `vnđ`, `k`, `ngàn`, `nghìn`, `tr`, `triệu`, `củ`), đơn vị sản phẩm (`đôi`, `cái`, `chiếc`, `trụ`, `kw`, `m2`), và mẫu mã sản phẩm (`TA[0-9]{3}`, SĐT `0[35789][0-9]{8}`).
* **`pack/sources.yaml`:**
  * Danh mục thực thể (`entity_lists`): `crm_persons` (Khách hàng), `crm_products` (Sản phẩm `TA134`, `TA116`, `Đũa nấu 40cm`), `crm_orders` (Đơn hàng trỏ về Khách hàng).
  * Nguồn dữ liệu (`sources`):
    1. `workgpt_chat_log` (`zalo_workgpt_messages` từ 12 kênh `channel_type`).
    2. `workgpt_product_sheet` (`zalo_workgpt_customer_document` & `zalo_workgpt_google_storage_upload`).
    3. `abms_erp` (bảng `abms_abtransaction` / `abms_deliverynotes` từ `abms_devnew` làm nguồn thẩm quyền bậc 1 để đối soát với đơn chốt trên chat!).

### Bước 2: Cắm Luồng `Data Digestion` Đọc `uat_workgpt_ai` Qua Engine `execution/reports` & `data/ingestion` Của EAIS
1. **Dọn sạch Enum & Chuẩn hóa ở Adapter đọc `uat_workgpt_ai`:**
   * Viết hàm đọc chỉ-đọc (Read-Only) từ `10.0.1.160:5432/uat_workgpt_ai` lấy các tin nhắn trong `zalo_workgpt_messages` (chuẩn hóa `'ZALO' -> 'zalo'`, `'chat' -> 'CHAT'`, `'web' -> 'webbot'`).
2. **Đưa tin nhắn chốt đơn / báo giá / thông tin khách qua `data/normalization` + `execution/reports`:**
   * Bóc SĐT (`2.654` tin) & thẻ `CONTACT_CARD` (`206` tin) $\rightarrow$ giải quyết bài toán định danh đa kênh (`Entity Resolution` `S3` của EAIS), sinh danh mục `crm_persons` & `crm_person_links`.
   * Với các tin nhắn báo giá / đặt hàng (`3.323` tin có số tiền, ví dụ đơn *"10 đôi đũa nấu 40cm, 500.000đ + 20.000đ ship = 520.000đ"*):
     * Chạy bộ chuẩn hóa `S2` của EAIS để đọc các lượng tiền và số lượng.
     * Chạy cổng **Toán đối soát** ($\sum \text{qty} \times \text{price} + \text{ship} == \text{total}$):
       * Khớp 100% $\rightarrow$ nạp vào `execution/reports` với kết cục **`ACCEPTED`** và chiếu sang bảng `facts` / `crm_orders`.
       * Lệch số hoặc thiếu thông tin $\rightarrow$ `execution/reports` tự động đưa vào **`QUARANTINED`** hoặc **`HELD`** (kèm mã lý do đóng và chống trùng 3 tầng `TR1/TR2/TR3` sẵn có của EAIS!).

### Bước 3: Nâng Cấp `S4 (Intent)` và `S9 (Validation)` Của EAIS Bằng 3 Vũ Khí Rút Từ `ragbot`
Chỉ cần 3 thay đổi phẫu thuật nhỏ (Surgical Changes, tuân thủ tuyệt đối `CLAUDE.md §6 & §34` của EAIS):
1. **Tại `data/normalization/`:** Thêm hỗ trợ đọc số tiền ghép kiểu Việt Nam (`"1tr499" -> 1499000`, `"2tr5" -> 2500000`) và tách danh từ đếm khỏi `qualifier.go` đưa về `lexicon.yaml` (đóng nợ kỹ thuật `F-030`).
2. **Tại `intelligence/intent/` & `router/`:** Bổ sung bộ nhận diện câu hỏi khoảng giá / cực trị / đếm số lượng (rút từ `query_range_parser.py` của `ragbot`, có chốt chặn số hiệu văn bản `"09/2020"` và đơn vị thời gian `"bao nhiêu ngày"`) để định tuyến thẳng về `SQL_QUERY` (`0` gọi model).
3. **Tại `reliability/validation/`:** Port hàm `detect_cross_row_misattribution` từ `numeric_fidelity.py` của `ragbot` vào `S9` khi pack bật `whole_tables: true`, giúp `S9` bắt sống lỗi LLM lấy nhầm số của dòng B gán cho dòng A trong cùng một bảng!

### Bước 4: Nối `cmd/chatbridge` Trực Tiếp Với Schema Của `uat_workgpt_ai`
* Trong [`cmd/chatbridge/ngu_canh.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/ngu_canh.go), tách câu SQL đọc lịch sử phòng (`contextSQL`, `historySQL`, `roomFilesSQL`) ra thành 2 chế độ schema (`CHAT_DB_SCHEMA=default | workgpt`):
  * Khi `CHAT_DB_SCHEMA=workgpt`, `chatbridge` truy vấn trực tiếp trên bảng `zalo_workgpt_messages` và `zalo_workgpt_google_storage_upload` của `uat_workgpt_ai`!
* Khi đó, bất kỳ tin nhắn nào từ 12 kênh (`zalo`, `messenger`, `whatsapp`, `shopee`, `webbot`...) đổ vào `uat_workgpt_ai` đều có thể đi qua **`chatbridge` $\rightarrow$ `eais /v1/ask` (`S0 -> S10`) $\rightarrow$ lưu vết bền và xem trực tiếp bằng lệnh `eais trace <trace_id>`**!

---

## 5. Kết Luận: Bản Đồ Hợp Nhất 3 Hệ Thống Thành 1 Đế Chế Duy Nhất

```mermaid
flowchart LR
    subgraph DB160["Database Thực Tế (10.0.1.160:5432)"]
        UAT["uat_workgpt_ai (92.356 msgs, 6.816 files, 141 calls)"]
        ABMS["abms_devnew (112.615 emails, 9.521 txns)"]
    end

    subgraph EAIS["LÕI KIỂM SOÁT CHÍNH: enterprise-ai-control-layer (Go 1.26)"]
        CB2["cmd/chatbridge<br/>(Thêm schema adapter cho zalo_workgpt_messages)"]
        L1_REP["data/ingestion + execution/reports (TR1-TR3)<br/>+ Toán đối soát Đơn hàng/Báo giá"]
        PIPE["core/pipeline (S0-S10)<br/>+ S2 Số tiền ghép ('1tr499')<br/>+ S4 Range/Superlative Signal + Decide (Jev/Kev)<br/>+ S9 BindClaims 6 chiều + Cross-Row Table Check"]
        CMD2["execution/commands (C0-C7)<br/>+ Readback Verify cho CRM Lead / Order / Ticket"]
    end

    subgraph SAT130["Tài Nguyên Từ 2 Repo 10.0.1.130"]
        PY["ragbot (Python)<br/>Rút thuật toán: number_format, query_range_parser, cross_row_misattribution;<br/>Hoặc gọi làm Python Worker cho OCR/PDF/Embedding (CLAUDE.md §18)"]
        NEST["workgpt_master_ragbot (NestJS)<br/>Rút mẫu Connector/Enricher/AbmsSink (Idempotency-Key);<br/>Đóng vai App Kênh Chat gọi webhook vào chatbridge"]
    end

    UAT & ABMS --> CB2 & L1_REP
    CB2 --> PIPE --> CMD2
    PY -. "Cung cấp thuật toán & Specialized Compute" .-> PIPE & L1_REP
    NEST -. "Gửi webhook chat & Nhận kết quả" .-> CB2
```

> **Tóm lại câu trả lời cho quyết định của bạn:**
> 1. **Tuyệt đối không build mới từ đầu**, và **không lấy 2 repo clone từ `130` làm lõi**.
> 2. **Lấy [`/home/luannt/application/opensource/enterprise-ai-control-layer`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md) (EAIS) làm LÕI BASE CHÍNH**, vì toàn bộ kiến trúc 7 mặt phẳng, 11 luồng `L0–L10`, pipeline `S0–S10`, khử trùng `TR1–TR3`, kiểm số 6 chiều `S9`, client `decide.go` (`Jev/Kev`) và cầu `chatbridge` đều đã nằm sẵn ở đó với chất lượng code Go cực cao.
> 3. **Dùng `uat_workgpt_ai` (và `abms_devnew`) làm nguồn dữ liệu doanh nghiệp thật** để xây Pack/Adapter thực tế cho EAIS, đồng thời **rút 4 mảnh tinh hoa từ 2 repo `130`** (bộ đọc số tiền ghép `1tr499`, bộ bắt tín hiệu khoảng giá `query_range_parser`, bộ bắt lỗi trộn dòng bảng `detect_cross_row_misattribution`, và mẫu `AbmsSink` có `Idempotency-Key`) ghép vào EAIS.
