# Giải Phẫu 100% Mã Nguồn & Luồng Thực Thi Của Dự Án `enterprise-ai-control-layer` (EAIS)

> **Mục đích tài liệu:** Cung cấp bản giải phẫu kỹ thuật chi tiết 100% từng luồng chạy, từng gói mã nguồn (`package`), từng cấu trúc dữ liệu (`struct`), từng bảng PostgreSQL (`0001 -> 0011`) và từng chốt chặn an toàn bên trong [`/home/luannt/application/opensource/enterprise-ai-control-layer`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/README.md) để bạn nắm trọn vẹn hệ thống trước khi cắm vào database thật `10.0.1.160:5432/uat_workgpt_ai` và `abms_devnew`.

---

## Mục Lục
1. [PHẦN 1: Kiến Trúc Tổng Thể, 2 Binary (`eais`, `chatbridge`) & 13 Bảng PostgreSQL 17 (`RLS FORCE`)](#phần-1-kiến-trúc-tổng-thể-2-binary-eais-chatbridge--13-bảng-postgresql-17-rls-force)
2. [PHẦN 2: Giải Phẫu Luồng 1 — Nạp Dữ Liệu (`data/ingestion`) & Kho Báo Cáo Ngày (`execution/reports` Phase 0a: `TR1/TR2/TR3`)](#phần-2-giải-phẫu-luồng-1--nạp-dữ-liệu-dataingestion--kho-báo-cáo-ngày-executionreports-phase-0a-tr1tr2tr3)
3. [PHẦN 3: Giải Phẫu Luồng 2 — Hòa Giải & Đối Soát Nguồn Sự Thật (`data/sourceoftruth`)](#phần-3-giải-phẫu-luồng-2--hòa-giải--đối-soát-nguồn-sự-thật-datasourceoftruth)
4. [PHẦN 4: Giải Phẫu Luồng 3 — Pipeline Hỏi `S0 -> S10` (`core/pipeline/ask.go`)](#phần-4-giải-phẫu-luồng-3--pipeline-hỏi-s0---s10-corepipelineaskgo)
5. [PHẦN 5: Giải Phẫu Luồng 4 — Động Cơ Tri Thức RAG (`intelligence/rag/rag.go` & `semantic.go`)](#phần-5-giải-phẫu-luồng-4--động-cơ-tri-thức-rag-intelligenceragraggo--semanticgo)
6. [PHẦN 6: Giải Phẫu Luồng 5 — Hành Động Có Kiểm Soát `C0 -> C7` (`execution/commands`)](#phần-6-giải-phẫu-luồng-5--hành-động-có-kiểm-soát-c0---c7-executioncommands)
7. [PHẦN 7: Giải Phẫu Luồng 6 — Cầu Webhook Ứng Dụng Chat (`cmd/chatbridge`)](#phần-7-giải-phẫu-luồng-6--cầu-webhook-ứng-dụng-chat-cmdchatbridge)
8. [PHẦN 8: Giải Phẫu Luồng 7 — Cấu Trúc Tenant Pack (8 File YAML) & Vết Hộp Trắng (`observability/traces`)](#phần-8-giải-phẫu-luồng-7--cấu-trúc-tenant-pack-8-file-yaml--vết-hộp-trắng-observabilitytraces)

---

## PHẦN 1: Kiến Trúc Tổng Thể, 2 Binary (`eais`, `chatbridge`) & 13 Bảng PostgreSQL 17 (`RLS FORCE`)

### 1.1. Hai Binary thực thi (`cmd/`)
Hệ thống gồm 2 chương trình Go độc lập giao tiếp với nhau qua HTTP:
1. **`cmd/eais` ([main.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/eais/main.go), [server.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/eais/server.go), [app.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/eais/app.go)):**
   * **Các lệnh CLI:**
     * `eais migrate`: Chạy 11 file SQL migration bằng quyền admin (`EAIS_PG_ADMIN_DSN`), kiểm tra checksum từng file migration (ADR-0017).
     * `eais ingest -pack <P> -data <D>`: Nạp toàn bộ danh mục thực thể (`entities`), dữ liệu sự thật (`facts`), bản ghi cách ly (`quarantine_records`), tài liệu RAG (`documents`), sổ nạp (`load_records`), và đồng bộ vector (`document_vectors`) bằng quyền ứng dụng `eais_app` (`EAIS_PG_DSN`).
     * `eais serve -dev -pack <P> -world <W> -data <D>`: Mở HTTP Server (chỉ gắn IP loopback, có `guardHost` chống DNS Rebinding).
     * `eais trace -tenant <T> <trace_id>` & `eais trace diff -tenant <T> <id1> <id2>`: In bảng vết chi tiết `S0 -> S10` hoặc `C0 -> C7`, và tìm đúng bước đầu tiên mà 2 lượt chạy lệch nhau.
     * `eais quarantine -tenant <T> <load_id>`: Xem danh sách bản ghi bị cách ly kèm lý do của một lần nạp.
     * `eais gaps -tenant <T>`: Thống kê lỗ hổng kho (các câu hỏi rơi vào `INSUFFICIENT_EVIDENCE`, `OUT_OF_SCOPE`, `SOURCE_CONFLICT` hoặc tài liệu bị giữ `hold`).
   * **Các HTTP Endpoints của `eais serve` ([server.go:94-109](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/eais/server.go#L94-L109)):**
     * `GET /healthz`: Ping PostgreSQL.
     * `POST /v1/ask`: Chạy luồng hỏi `S0 -> S10`, lưu vết bền vào `decision_records` + `usage_records` (với `context.WithoutCancel` để client ngắt kết nối cũng không mất vết; nếu lưu vết thất bại thì **từ chối giao câu trả lời** — đóng mặc định theo nguyên lý P8).
     * `POST /v1/evidence`: Chỉ chạy `S2 (Normalize) + S6 (Retrieve)` để trả về danh sách đoạn tài liệu (`[]contracts.Evidence`) mà người hỏi có quyền đọc (phục vụ `chatbridge` ở lượt có file đính kèm).
     * `POST /v1/ingest`: Nạp lại dữ liệu qua HTTP (chỉ vai có capability `system.ingest`).
     * `POST /v1/commands/<tool>`: Chạy pipeline lệnh có kiểm soát `C0 -> C7` cho từng tool khai trong `tools.yaml` (ví dụ: `/v1/commands/open_discrepancy_ticket`).
     * `GET /v1/trace/{id}`: Trả vết JSON hoặc bảng ASCII (`?format=table`).

2. **`cmd/chatbridge` ([main.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/main.go), [bridge.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/bridge.go)):**
   * Cầu nối giữa ứng dụng Chat (nhận webhook `POST /v1/hooks/chat-question`, trả `202 Accepted` ngay lập tức, đẩy vào hàng đợi `queue` có `MAX_INFLIGHT` workers) với `eais` (`/v1/ask`, `/v1/evidence`) và `LLM Gateway` (`/chat/completions`), sau đó gửi kết quả về `callback_url`.

---

### 1.2. Toàn bộ 13 Bảng PostgreSQL 17 & Cơ chế Cách ly Đa Tenant (`db/migrations/0001 -> 0011` & `platform/pgstore`)

Điểm khác biệt lớn nhất giữa `enterprise-ai-control-layer` và `ragbot` (nơi RLS bị vô hiệu hóa do chạy bằng user `postgres`) nằm ở [`platform/pgstore/pgstore.go:44-64`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/platform/pgstore/pgstore.go#L44-L64):
* Ngay khi `pgstore.Open` mở kết nối, nó chạy câu SQL kiểm tra `SELECT rolname, rolsuper, rolbypassrls FROM pg_catalog.pg_roles WHERE rolname = current_user`. **Nếu tài khoản DB là `superuser` hoặc có `rolbypassrls = true`, hàm `Open` lập tức đóng kết nối và từ chối chạy!**
* Ứng dụng bắt buộc chạy bằng role `eais_app` (`NOSUPERUSER NOBYPASSRLS`). Mọi truy vấn đều phải đi qua hàm `inTenant(ctx, tenant, fn)` thực thi `SELECT set_config('eais.tenant_id', $1, true)` (`SET LOCAL` trong giao dịch). Mọi bảng đều bật `ENABLE ROW LEVEL SECURITY` + `FORCE ROW LEVEL SECURITY` với policy `tenant_id = current_setting('eais.tenant_id', true)` và `CHECK (tenant_id <> '')` (`0010`).

| Nhóm bảng | Tên bảng (File Migration) | Khóa chính & Chỉ mục | Quyền của `eais_app` | Vai trò trong luồng |
| :--- | :--- | :--- | :--- | :--- |
| **1. Dữ liệu Sự thật & Tri thức** | `entities` (`0001`) | `PK (tenant_id, id)` | `SELECT, INSERT, DELETE` | Danh mục thực thể (Dự án, Thiết bị, Khách hàng, Đơn hàng, Sản phẩm). |
| | `entity_aliases` (`0001`) | `FK (tenant_id, entity_id)` | `SELECT, INSERT, DELETE` | Bí danh và mã theo từng `source` namespace. |
| | `facts` (`0001`, `0011`) | `PK (tenant_id, id)`<br>`IDX (tenant_id, metric, entity_id, occurred_on)` | `SELECT, INSERT, DELETE` | Các quan sát số liệu đã chuẩn hóa (`metric`, `entity_id`, `occurred_on`, `value numeric`, `unit`, `approx`, `source_type`, `note`). |
| | `documents` (`0001`, `0007`) | `PK (tenant_id, id, version)` | `SELECT, INSERT, DELETE` | Tài liệu RAG có phiên bản (`version`, `status`, `effective_from`, `effective_to`, `acl text[]`, `scope text[]`, `hold`). |
| | `document_vectors` (`0008`) | `PK (tenant_id, space, text_hash)` | `SELECT, INSERT, DELETE` | Vector nhúng (`vec real[]`) lưu theo không gian model (`space`) và băm SHA-256 của chữ (`text_hash`). Chữ không đổi giữa các lần nạp thì không phải nhúng lại! |
| **2. Sổ Nạp & Vết Kiểm Toán** | `load_records` (`0006`) | `PK (tenant_id, id)` | **Chỉ `SELECT, INSERT`** *(Không sửa/xóa)* | Ghi nhận mỗi lần nạp đã commit (`load_id`, `data_version` SHA-256) trong cùng giao dịch với `Load`. |
| | `decision_records` (`0003`) | `PK (tenant_id, trace_id)` | **Chỉ `SELECT, INSERT`** | Lưu vết bền `S0–S10` / `C0–C7` của **mọi lượt đã xác thực** (kể cả lượt lỗi/panic), kèm `content_sha256`. |
| | `quarantine_records` (`0003`) | `PK (tenant_id, load_id, record_key, reason)` | **Chỉ `SELECT, INSERT`** | Lưu mọi bản ghi bị cách ly khi `ingest`, bắt buộc `reason <> ''`. |
| | `usage_records` (`0003`) | `PK (tenant_id, trace_id, model)` | **Chỉ `SELECT, INSERT`** | Đếm số lần gọi model, `input_tokens`, `output_tokens`, `cache_read/write` gắn khóa ngoại vào `decision_records`. |
| **3. Hành động Có Kiểm soát (Phase 1)** | `discrepancy_tickets` (`0004`) | `PK (tenant_id, id)`<br>`UNIQUE (tenant_id, subject_key, metric, day) WHERE status='OPEN'` | **Chỉ `SELECT, INSERT`** | Phiếu kiểm tra chênh lệch; chống mở phiếu trùng ngay bằng Partial Unique Index của PostgreSQL. |
| | `commands` (`0004`) | `PK (tenant_id, caller_id, command_id)` | **Chỉ `SELECT, INSERT`** | Sổ lệnh Idempotency: lưu `fingerprint` SHA-256 của `{subject_key, metric, day}` và `ticket_id`. |
| | `audit_log` (`0004`, `0005`) | `PK (tenant_id, id)` | `INSERT` + `SELECT` *(cấm đọc cột `reason_detail` ở `0005`)* | Lưu audit `EXECUTED`, `REPLAYED`, `REFUSED`, `VERIFY_FAILED`. Cột `reason_detail` bị thu quyền `SELECT` khỏi `eais_app` để ứng dụng không bao giờ vô tình lộ lý do nội bộ ra API. |
| **4. Kho Báo Cáo Ngày (Phase 0a)** | `report_records` (`0009`) | `PK (tenant_id, unit_key)`<br>`IDX (tenant_id, entity, occurred_on)` | `SELECT, INSERT` + `UPDATE` *(trừ khóa)* | Bản ghi hiện hành của từng báo cáo ngày (`ACCEPTED`, `HELD`, `QUARANTINED`, `SUPERSEDED`, `RETRACTED`, `REJECTED`). |
| | `report_versions` (`0009`) | `PK (tenant_id, unit_key, version)`<br>`IDX (tenant_id, fingerprint)` | **Chỉ `SELECT, INSERT`** | Lịch sử các phiên bản nội dung (`content_sha256` cho TR1, `fingerprint` cho TR2, `raw bytea`). |
| | `report_history` (`0009`) | `PK (tenant_id, unit_key, seq)` | **Chỉ `SELECT, INSERT`** | Lịch sử chuyển trạng thái của từng bản ghi báo cáo. |
| | `delivery_ledger` (`0009`) | `PK (tenant_id, batch_id, ordinal)` | **Chỉ `SELECT, INSERT`** | Sổ biên nhận từng lô giao (nơi duy nhất ghi nhận kết cục `DUPLICATE`). |

---

## PHẦN 2: Giải Phẫu Luồng 1 — Nạp Dữ Liệu (`data/ingestion`) & Kho Báo Cáo Ngày (`execution/reports` Phase 0a: `TR1/TR2/TR3`)

Trong EAIS có **2 cơ chế tiêu hóa dữ liệu đầu vào (`Data Digestion`)**:
1. **`data/ingestion` ([ingest.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go), [readers.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/readers.go)):** Bộ nạp lô đa định dạng (CSV, XLSX, JSON, JSONL, PDF lines, Free-text chat) theo cấu hình `sources.yaml`.
2. **`execution/reports` ([engine.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/engine.go), [tr12.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr12.go), [tr3.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr3.go), [decide.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/decide.go)):** Kho bản ghi báo cáo ngày thời gian thực có khử trùng 3 tầng `TR1–TR3` và vòng đời con người duyệt/đính chính/thu hồi.

### 2.1. Luồng `data/ingestion/ingest.go` (6 bước tiêu hóa 1 dòng dữ liệu)
Khi gọi `ingestion.Ingest(ctx, dir, rt, sm, extractor)`:
1. **Nạp danh mục thực thể (`loadIndex` — dòng 65–115):** Đọc `entities.json` theo lược đồ `entity_lists` trong `sources.yaml` (ví dụ: `projects` $\rightarrow$ `equipment`, hoặc `khach_hang` $\rightarrow$ `don_hang`), lập bảng tra cứu bí danh chung và bảng mã riêng theo từng `EntityNamespace` (`warehouse_slip`, `erp`, `fuel_sensor`, `site_report_form`).
2. **Chống mất tệp âm thầm (Dòng 153–155):** Vì `Load` thay toàn bộ dữ liệu của tenant, nếu một tệp cố định đã khai trong `sources.yaml` (không phải `optional: true`, không phải glob `*`) mà bị thiếu trên đĩa, bộ nạp **chặn đứng toàn bộ lần nạp** để dữ liệu cũ không bị thay bằng rỗng trong im lặng!
3. **Phân nhánh Đọc Có Cấu Trúc vs. Chữ Tự Do (`conformer.add` — dòng 198–288):**
   * **Nhánh Có cấu trúc (CSV / XLSX / JSON):**
     * Tra `code` thực thể trong `ix.sourceIDs[EntityNamespace]` $\rightarrow$ không có thì đưa vào `Quarantine` với mã `ReasonUnknownEntity`.
     * Parse ngày `YYYY-MM-DD`, kiểm tra ô `quantity` trống (`ReasonMissingValue`), rồi gọi bộ chuẩn hóa `S2` với cờ `Options{Cell: true}` (ô bảng đã tách sẵn nên nhóm nghìn viết cách luôn chắc chắn).
   * **Nhánh Chữ tự do (`freeText` — Tin nhắn Zalo JSONL & Báo cáo PDF từng dòng):**
     * Chạy bộ chuẩn hóa `rt.Normalizer.Normalize(raw, Options{Now: day, Scope: c.spec.Type})`.
     * Tìm thực thể trong câu qua `entityresolution.Resolve`:
       * Nếu câu nhắn Zalo không nhắc tên máy (ví dụ tin trước nhắn *"Máy 03 đổ 3k"*, tin sau cùng người gửi nhắn tiếp *"thêm 1k nữa"*), và nguồn bật `carry_entity: true`, bộ nạp tự động **kế thừa thực thể từ tin gần nhất của cùng `sender` trong cùng ngày** (`c.last[sender+"|"+day]`) và ghi rõ vào cột `Note`!
       * Nếu câu nhắc $\ge 2$ thiết bị khác nhau hoặc bí danh mơ hồ $\rightarrow$ đưa vào `Quarantine` (`ReasonAmbiguousEntity` / `ReasonMultipleItems`).
       * Nếu nhóm số nghìn viết bằng dấu cách không đứng đầu câu (ví dụ `"bể 2 500 lít"` không biết là `bể 2` với `500 lít` hay `2.500 lít`) $\rightarrow$ cách ly `ReasonUncertainNumber`.
4. **Kiểm ngưỡng vật lý (`c.def.InRange(value.Number)` — dòng 269):** Đối chiếu với `[min, max]` của chỉ số trong `metrics.yaml`. Vượt ngưỡng (ví dụ số âm hoặc lớn vô lý) $\rightarrow$ cách ly `ReasonOutOfRange`.
5. **Khử trùng nội dung xuất hiện ở 2 tệp (`TR2 vế b` — dòng 277–283) & Giữ tin gửi lại (`holdResends`):**
   * Nếu 2 dòng ở 2 file báo cáo không có giờ gửi mà trùng `(loại nguồn, ngày, record_id, chữ chuẩn hóa)` $\rightarrow$ chỉ giữ bản đầu, bản sau vào cách ly `ReasonDuplicate`.
   * Hàm `holdResends`: Nếu cùng một người gửi trong cùng một ngày gửi 2 tin nhắn chữ tự do cho cùng một thực thể với cùng một con số trong khoảng thời gian ngắn $\rightarrow$ giữ lại để tránh cộng đôi!

---

### 2.2. Luồng `execution/reports` (Phase 0a — Đỉnh cao kỹ thuật xử lý báo cáo hiện trường)
Gói `execution/reports` giải quyết trọn vẹn bài toán: **Khi tin nhắn Zalo/báo cáo chảy vào liên tục, có tin gửi trùng, tin sửa lại, tin thu hồi, tin nghi trùng trong cửa sổ thời gian `W`, làm sao để không bao giờ cộng đôi, không bao giờ mất dấu và không bao giờ deadlock DB?**

```mermaid
flowchart TD
    In["Đơn vị báo cáo mới (Item)<br/>{Key, Sender, SentAt, OccurredOn, Entity, Value, Kind, Raw}"] --> TR1{"1. Kiểm TR1 (tr12.go):<br/>Đã có unit_key trong report_records?"}
    TR1 -- "Có & Trùng ContentHash với 1 version bất kỳ" --> DupKey["Ghi delivery_ledger: DUPLICATE (duplicate_key)<br/>(Không tạo bản ghi mới)"]
    TR1 -- "Có nhưng Khác ContentHash (id_conflict)" --> IDConf["Đổi Key = Key + '~' + hash[:8]<br/>Đặt Verdict = HELD (id_conflict)"]
    TR1 -- "Chưa có unit_key" --> TR2{"2. Kiểm TR2 (tr12.go):<br/>Đã có bản ghi nào trùng Fingerprint?"}
    TR2 -- "Có" --> DupFP["Ghi delivery_ledger: DUPLICATE (duplicate_fingerprint)"]
    TR2 -- "Không" --> WriteRec["3. Tạo/Cập nhật report_records<br/>theo Verdict (ACCEPTED / HELD / QUARANTINED)"]
    IDConf --> WriteRec
    WriteRec --> Settle["4. Bước Bất Biến settle() (tr3.go):<br/>Khóa tư vấn FNV-64a theo thứ tự tăng dần trên ô (Entity, Day)<br/>Chạy vòng lặp tới điểm bất động (Fixed-Point)"]
    Settle --> Rule1["Luật (1): 2 bản ACCEPTED liền kề cùng nhóm (Entity, Kind, Day, Value, Unit)<br/>cách nhau <= W mà chưa KEEP_BOTH -> Hạ bản sau xuống HELD (possible_duplicate)"]
    Settle --> Rule2["Luật (2): Bản HELD (possible_duplicate) luôn nối duplicate_of<br/>trỏ đúng bản đứng ngay trước nó trong nhóm"]
    Settle --> Rule3["Luật (3): Bản từng bị bác REJECTED (MARK_DUPLICATE) mà bản được giữ của nó<br/>rời nhóm (bị thu hồi / đính chính / sửa số) -> Tự động sống lại về HELD!"]
```

**3 cơ chế đặc biệt trong `execution/reports` bạn cần nắm rõ:**
1. **Bất biến theo trạng thái (`settle()` trong [tr3.go:28-115](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr3.go#L28-L115)):**
   * Thay vì viết hàng chục nhánh `if/else` dễ sót khi có người thu hồi (`Retract`), đính chính (`Amend`) hay duyệt (`Decide`), mọi thao tác làm thay đổi kho đều kết thúc bằng đúng 1 hàm `c.settle()`.
   * Đặc biệt là **Luật (3)**: Giả sử Bản A và Bản B cùng báo `4.000 L`, người duyệt bấm `MARK_DUPLICATE` bác Bản B (giữ Bản A). Hôm sau tài xế thu hồi Bản A (hoặc sửa Bản A sang ngày khác). Ngay trong cùng giao dịch đó, `settle()` thấy Bản A đã rời nhóm nên **tự động hồi sinh Bản B từ `REJECTED` quay về `HELD (possible_duplicate)`** để dữ liệu không bị mất oan!
2. **Triệt tiêu Deadlock PostgreSQL `40P01` bằng Thứ tự Toàn phần trên Khóa Tư Vấn ([engine.go:67-102, 169-255](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/engine.go#L67-L102)):**
   * Gói này không dùng `SELECT ... FOR UPDATE` (vì giữ khóa hàng trong lúc xin khóa ô đích khi sửa thực thể/ngày sẽ gây chờ vòng tròn Deadlock `40P01` giữa 2 giao dịch).
   * Thay vào đó, cả khóa bản ghi (`recordLockKey`) lẫn khóa ô `(Entity, Day)` (`slotLockKey`) đều được băm ra số nguyên 64-bit `int64` (`FNV-64a`) và luôn xin `pg_advisory_xact_lock` theo **thứ tự số `int64` tăng dần**. Nếu đang giữ khóa lớn mà phát hiện cần khóa nhỏ hơn, hàm trả về `relockError` để hủy giao dịch và chạy lại từ đầu với toàn bộ danh sách khóa đã sắp xếp tăng dần!
3. **Chống quyết định trên màn hình cũ (`StaleDecisionError` trong [decide.go:130-143](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/decide.go#L130-L143)):**
   * Khi người duyệt bấm `KEEP_BOTH` hoặc `MARK_DUPLICATE`, lệnh bắt buộc phải gửi kèm `SeenDuplicateOf` (mã bản ghi đứng trước mà người duyệt nhìn thấy trên màn hình). Nếu trong lúc người duyệt đang nhìn màn hình, một tin nhắn khác chen vào làm `r.DuplicateOf` thay đổi, lệnh bị từ chối ngay lập tức (`StaleDecisionError`) và ghi 1 dòng audit `EventRefused`!

---

## PHẦN 3: Giải Phẫu Luồng 2 — Hòa Giải & Đối Soát Nguồn Sự Thật (`data/sourceoftruth`)

File [`data/sourceoftruth/query.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/query.go) hiện thực hóa Nguyên lý **P4 (Facts come from authoritative sources)** và **§20 (Authority $\neq$ Recency $\neq$ Similarity)**:

### Cách `Catalog.Query` hòa giải số liệu từ nhiều nguồn ([query.go:66-199](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/query.go#L66-L199)):
1. **Gom nhóm theo từng ô `(EntityID, Ngày YYYY-MM-DD)` rồi gom theo `SourceType`:**
   * Trong cùng 1 loại nguồn của cùng 1 ngày (ví dụ kho xuất 2 phiếu trong ngày), hàm `aggregate` cộng tổng các phiếu đó lại (`sum`) hoặc lấy bản cuối (`last` tùy cấu hình chỉ số).
2. **Sắp xếp các nguồn trong ngày đó theo Hạng Thẩm Quyền (`authority` nhỏ hơn = thẩm quyền cao hơn):**
   * Ví dụ với chỉ số `issued_fuel` (Dầu cấp): `warehouse_slip` (`authority = 1`) đứng trên `erp` (`authority = 2`) và `excel_summary` (`authority = 3`).
   * Nguồn đứng đầu (`best = cands[0]`) được chọn làm ứng viên sự thật của ngày hôm đó.
3. **So khớp Dung sai (`decimal.Within(best.value, other.value, def.Tolerance)` — dòng 139–164):**
   * So sánh `best` với từng nguồn khác (`other`) trong cùng ngày:
     * Nếu độ lệch $\le \text{Tolerance}$: Coi như đồng nhất, không có xung đột.
     * Nếu độ lệch $> \text{Tolerance}$: Tạo bản ghi `contracts.Conflict` ghi rõ `"warehouse_slip=3850 L, erp=3900 L, lệch quá dung sai 20"`.
       * **Trường hợp 1 (`other.authority > best.authority` — Khác bậc thẩm quyền):** Hệ thống **vẫn trả lời con số của nguồn thẩm quyền cao hơn (`3.850 L`)**, nhưng đính kèm ghi chú xung đột (`conflict_note`: *"ERP ghi 3.900 L"*) để người hỏi biết!
       * **Trường hợp 2 (`other.authority == best.authority` — Hai nguồn NGANG thẩm quyền lệch nhau quá dung sai):** Hệ thống đặt `res.NeedsReview = true`, `res.Total = nil` $\rightarrow$ Luồng hỏi `S6` lập tức chuyển route sang **`HUMAN_ESCALATION` (`OutcomeHumanReviewRequired`)**, tuyệt đối không tự chọn bừa một số!
4. **Tính chỉ số dẫn xuất (`Derive` & `Compare` — dòng 253–335):**
   * Khi tính hiệu 2 chỉ số (ví dụ `issued_vs_consumed = issued_fuel - measured_consumption`), hàm `combine` kiểm tra một điều kiện cực kỳ tinh tế ở **dòng 300**:
     * `if !slices.Equal(subjects(left.Evidence), subjects(right.Evidence))`: Khi hỏi ở cấp **Dự án (nhiều máy)**, nếu Dự án có 5 máy được xuất dầu nhưng chỉ có 4 máy gắn cảm biến đo tiêu thụ (1 máy thiếu dữ liệu cảm biến), hệ thống **từ chối trừ gộp** (vì trừ gộp sẽ biến toàn bộ lượng dầu của máy không gắn cảm biến thành "chênh lệch thất thoát"!) và trả về `OutcomeInsufficientEvidence`.

---

## PHẦN 4: Giải Phẫu Luồng 3 — Pipeline Hỏi `S0 -> S10` (`core/pipeline/ask.go`)

Mỗi khi có một request gọi vào `Ask.Handle(ctx, pr, req)`, nó đi qua đúng **11 chặng (`S0` đến `S10`)**, mỗi chặng đều được bấm giờ (`traces.Measure`) và ghi lời giải thích (`traces.Why`):

### Chặng `S0 (Accept)` & `S1 (Tenant)` ([ask.go:126-142](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L126-L142))
* **S0:** Kiểm tra câu hỏi không rỗng, không vượt trần `MaxTextRunes = 2000` ký tự.
* **S1:** Kiểm tra `pr.TenantID == a.RT.Meta.Tenant`, sau đó đóng dấu `ctx = contracts.WithTenant(ctx, pr.TenantID)` để mọi truy vấn PostgreSQL bên dưới tự động kích hoạt `RLS FORCE`. Khởi tạo sổ bản nháp `draftLedger` để `S10` đối chiếu vân tay câu giao cuối cùng với bản nháp ở `S8`.

### Chặng `S2 (Normalize)` ([data/normalization/engine.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go))
Biến chuỗi câu hỏi thô thành `contracts.NormalizedInput` qua 7 bộ nhận diện tất định theo thứ tự ưu tiên:
1. **`Raw(text)`:** Gấp toàn bộ ký tự Unicode nhìn giống ASCII (chữ/số full-width `０-９`, `ａ-ｚ`, ký hiệu lít `ℓ -> l`, khoảng trắng đặc biệt `NBSP`, `U+202F`, `U+3000` $\rightarrow$ dấu cách) rồi chuẩn hóa Unicode `NFC`.
2. **`matchCode`:** Bắt các mã định dạng của Pack (ví dụ `EX-03`, `PRJ-A`).
3. **`matchNumericDate` & `matchClock`:** Bắt ngày dạng số (`19/10/2026`, `19-10`) và giờ (`14:30`). Nếu gặp ngày không tồn tại trên lịch (như `"31/02"` hoặc `"ngày 31 tháng 2"`), nó **không bỏ qua im lặng** mà ghi vào mảng `InvalidDates` để `S5` chặn lại và hỏi người dùng!
4. **`matchDayMonth` & `matchRelativeDate`:** Bắt ngày tiếng Việt (*"hôm qua"*, *"hôm kia"*, *"tuần trước"*, *"tháng này"*, *"7 ngày qua"*) theo đúng múi giờ của Tenant.
5. **`matchApprox`:** Bắt dấu ước lượng (`~`, `≈`, *"khoảng"*, *"tầm"*, *"xấp xỉ"*) và gắn cờ `Approx = true` cho con số đứng ngay sau nó (cho phép tối đa 1 từ đệm ở giữa).
6. **`matchQuantity`:**
   * Đọc số chữ số (kể cả số âm, nhóm nghìn ngăn bằng dấu chấm `"3.850"`, hoặc nhóm nghìn ngăn bằng dấu cách `"3 850 lít"`). Nếu nhóm nghìn viết bằng dấu cách trong văn bản tự do có nguy cơ nhập nhằng với số hiệu thiết bị (`"bể 2 500 lít"`, `"lu 2 850 lít"`), hàm `markUncertainGroup` gắn cờ để `S5` bắt hỏi lại!
   * Đọc số viết bằng chữ tiếng Việt (`readNumberPhrase` trong `numwords_vi.go`: đọc được cả *"một nghìn hai"* = `1200`, *"ba nghìn tám rưỡi"* = `3850`, *"hai trăm triệu"*).
   * Nhân với hậu tố cấp số nhân (`builtinMultipliers`: `nghìn/ngàn`, `triệu`, `tỷ`, `trăm`, `chục` + hậu tố lóng của Pack như `k`, `tr`, `củ`), hỗ trợ cả hàng ghép (`"100 nghìn tỷ"`).
   * Ánh xạ đơn vị đi kèm (`lít`, `khối`, `m3`, `thùng`, `VND`...) và tự động quy đổi về đơn vị chuẩn của chỉ số (ví dụ `4 khối` $\rightarrow 4000\text{ L}$).
7. **`matchTerm` & `resolveAbbreviations`:** Bắt thuật ngữ chuyên ngành trong `lexicon.yaml` và giải quyết từ viết tắt theo `Scope` (nếu từ viết tắt có nhiều nghĩa trong ngữ cảnh đó thì ghi vào `Ambiguities`).

### Chặng `S3 (Entity Resolution)` ([data/entityresolution/resolver.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go))
* Tìm các thực thể xuất hiện trong câu theo thuật toán **Khớp bí danh dài nhất (Longest-Match)**, không ăn vào giữa từ hoặc giữa mã số.
* Nếu một cụm từ khớp với $\ge 2$ thực thể khác nhau (ví dụ nói *"máy 07"* mà công ty có cả *Máy xúc EX-07* lẫn *Xe lu RL-07*), `S3` trả về `AmbiguousMention` chứa danh sách ứng viên `[EX-07, RL-07]`.

### Chặng `S4 (Intent Classification)` ([ask.go:154-200](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L154-L200) & [intelligence/intent/intent.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/intent/intent.go))
1. **Luật tất định (`a.RT.Intents.Classify`):**
   * Tìm mệnh đề trọng tâm của câu hỏi, khớp `keywords` + `terms` của từng Intent trong `intents.yaml` theo độ ưu tiên (`priority`) và độ dài từ khóa.
   * Phát hiện câu hỏi so sánh 2 nghĩa (*"đội báo nhiều hơn kho xuất bao nhiêu"* $\rightarrow$ điền `cls.Compare`) và câu hỏi ghép Số liệu + Quy trình (*"Máy 03 cấp bao nhiêu dầu và quy trình xử lý khi lệch thế nào"* $\rightarrow$ điền `cls.Knowledge` để lên route `HYBRID`).
   * Nếu câu có Thực thể + Thuật ngữ (ví dụ *"Máy 03 dầu hôm qua"*) mà không có từ khóa chỉ hành động (không rõ muốn hỏi dầu *cấp*, dầu *tiêu thụ*, hay dầu *báo cáo*):
     * Nếu câu không nói gì thêm và Pack có khai ý định mặc định có ghi chú giả định (`Assumption`) $\rightarrow$ chọn ý định đó kèm `assumption_note`.
     * Ngược lại $\rightarrow$ đưa danh sách các ý định có thể vào `cls.NeedMeaning` để `S5` hỏi lại người dùng!
2. **Dự phòng `S4` (`IntentFallback` B1 & `QueryRewriter` — dòng 158–187):**
   * Nếu luật từ khóa không nhận ra ý định nào (`r.Intent.Name == ""`):
     * Nếu là câu mở đầu hội thoại (chưa có lịch sử): **Dò chỉ mục tri thức (`probe`) trước** (tất định, tốn 0 token). Nếu chỉ mục RAG có đoạn tài liệu khớp vượt ngưỡng $\rightarrow$ chuyển sang intent tri thức (`route RAG`).
     * Nếu là câu hỏi nối tiếp trong hội thoại (có lịch sử, ví dụ *"còn trường hợp kia thì sao?"*): Gọi `Rewriter` viết lại câu hỏi dựa trên lịch sử các lượt `RAG` trước đó rồi phân loại lại.
3. **Lọc quyền trên danh sách gợi ý hỏi lại (Dòng 194–200):**
   * Trước khi chuyển sang `S5`, mọi danh sách ý định mơ hồ (`cls.Ambiguous`, `cls.NeedTerm`, `cls.NeedMeaning`) đều bị lọc qua `a.RT.Policy.Allows(pr, d.Capability)` — **người hỏi không có quyền đọc chỉ số nào thì ngay cả trong câu hỏi lại cũng không được lộ tên chỉ số đó ra!**

### Chặng `S5 (Router, Policy & Cổng Phán Quyết Câu Xác Nhận)` ([intelligence/router/router.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/router/router.go) & [ask.go:210-255](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L210-L255))
1. **Gỡ mơ hồ thực thể theo ngữ cảnh (`narrow` — [router.go:33-98](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/router/router.go#L33-L98)):**
   * **Cách (a) — Gỡ theo Thực thể Cha (`narrow_parent`):** Người dùng hỏi *"Máy 07 của Dự án A"* (hoặc *"Đơn 7 của khách Minh Phát"*). Dù *"Máy 07"* có 2 ứng viên `EX-07` (thuộc Dự án A) và `RL-07` (thuộc Dự án B), hàm `narrow` kiểm tra `lineage` thấy chỉ có đúng `EX-07` thuộc `Dự án A` $\rightarrow$ tự động gỡ mơ hồ chọn `EX-07`!
   * **Cách (b) — Gỡ theo Phạm vi Quyền của Người hỏi (`NarrowByScope`):** Kỹ sư công trường B (chỉ có quyền xem `PRJ-B`) hỏi *"Máy 07 hôm qua cấp bao nhiêu?"*. Hàm `narrow` lọc ứng viên theo `pol.InScope(held, lineage(c))` — chỉ giữ các ứng viên nằm trong phạm vi của vai mang capability đó. Nếu chỉ còn đúng 1 ứng viên (`RL-07` ở Dự án B) $\rightarrow$ chọn luôn!
2. **Kiểm tra Quyền & Phạm vi (`Q11` — Quyền và Phạm vi phải đến từ CÙNG một vai):**
   * Một người có thể có 2 vai: Vai A có quyền `metrics.read` nhưng chỉ ở phạm vi `PRJ-A`; Vai B không có quyền `metrics.read` nhưng có phạm vi `all`. Hàm `pol.Holding(pr, def.Capability)` chỉ trích xuất những vai thực sự sở hữu `def.Capability` để kiểm tra `InScope` — ngăn chặn hoàn toàn lỗi "mượn phạm vi của vai khác"!
3. **Cổng Phán Quyết Câu Xác Nhận Fail-Closed (`confirmClaims` & `verdictGap` — ADR-0009, [ask.go:222-250, 617-655](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L617-L655)):**
   * Khi người dùng hỏi câu dạng xác nhận: *"Hôm qua máy 03 cấp 4.000 lít đúng không?"*:
     * Nếu câu hỏi nêu $\ge 2$ con số khác nhau (`rival`), hoặc có mốc thời gian không đọc được (`doubt`), hoặc có nhóm số viết cách chưa phân định (`"bể 2 500 lít"`) $\rightarrow$ **Cấm phán quyết Đúng/Sai**, chuyển ngay sang `RouteClarification` hỏi lại người dùng!
     * Nếu còn bất kỳ chiều nào của claim chưa tường minh (`verdictGap != ""`: ví dụ câu hỏi không nêu rõ nguồn nào trong khi chỉ số có nhiều nguồn, hoặc câu hỏi dùng dấu ước lượng) $\rightarrow$ Hệ thống **trả lời con số thực tế kèm câu `confirm_withheld` (*"Chưa kết luận đúng hay sai vì..."*)**, tuyệt đối không trả lời chữ *"Đúng."* hay *"Không."* bừa bãi!

### Chặng `S6 (Execute)` & `S7 (Context)` ([ask.go:506-532, 753-827](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L506-L532))
* **Với `SQL_QUERY` / `CALCULATION`:** Gọi `a.RT.Metrics.Query / Derive / Compare` trên `sourceoftruth.Store`. Hoàn toàn không gọi LLM (`0 token`).
* **Với `RAG` / `HYBRID`:**
  * Nếu câu hỏi ở route `RAG` mà lại đòi hỏi một **con số lượng nghiệp vụ** (`a.asksFactQuantity(in, now) == true`, ví dụ hỏi *"bao nhiêu lít dầu"* nhưng bị rơi vào route tài liệu) $\rightarrow$ **Chặn ngay trước khi truy xuất**, trả `OutcomeInsufficientEvidence` (vì tài liệu quy trình không bao giờ là nguồn của số liệu vận hành — Nguyên lý P4!).
  * Xác định ngày hiệu lực cần tra (`askedMark`: nếu câu hỏi mở đầu bằng *"Năm 2024, quy trình..."* thì tra văn bản có hiệu lực tại `31/12/2024` và khi trả lời tự động gắn nhãn cảnh báo *"Theo mốc Năm 2024 trong câu hỏi..."*).
  * Nếu câu hỏi có nhiều ý (*"Quy trình nghỉ phép thế nào và quy trình mua sắm ra sao?"*), hàm `SplitQuestions` tách thành từng ý; nếu các ý trỏ vào các tài liệu khác nhau (`!a.sameLead`), hàm `answerParts` chạy `S6 -> S9` độc lập cho từng ý rồi ghép lại.
  * Tại `S7`, hàm `normalization.AsksOf(in.Raw)` kiểm tra xem câu hỏi có đòi điều kiện bắt buộc nào không (ví dụ câu hỏi đòi tần suất *"một năm mấy lần"* mà đoạn tài liệu lấy lên không có chữ thời gian nào $\rightarrow$ loại đoạn đó ngay tại `S7`, không đưa cho model!).

### Chặng `S8 (Generate)` ([ask.go:656-667, 828-880](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L828-L880))
* **Route Số liệu / Clarify / Reject / Escalation:** Điền biến vào `templates.yaml` của Pack (`a.render(tmpl, vars)`).
* **Route RAG:**
  * Kiểm tra cờ `secret`: Nếu câu hỏi (ở dạng gốc hoặc dạng đã gấp ký tự `in.Raw`) chứa chuỗi giống API Key/Password (`traces.Sanitize`), cờ `Secret = true` được bật $\rightarrow$ Gateway **chặn không gửi câu hỏi ra dịch vụ LLM bên ngoài** mà tự động hạ về trích xuất nguyên văn (`Extractive`)!
  * Hỗ trợ 2 chế độ `answer_mode` của Pack:
    1. `chi_bang_chung` (Mặc định): Mọi câu chữ và con số chỉ được dựa trên đoạn bằng chứng đã truy hồi.
    2. `bang_chung_va_kien_thuc_nghe` (`ExpertMode`): Model trả về mảng các ý có kiểu (`bang_chung` kèm `evidence_id`, và `kien_thuc_nghe` không có `evidence_id`). Nếu câu hỏi hoặc lịch sử hội thoại có chứa bất kỳ con số nào (`validation.AsksNumber`), chế độ `ExpertMode` tự động **tắt về `chi_bang_chung`** cho lượt đó để ngăn model dùng ý "kiến thức nghề" xác nhận mù con số của người hỏi!

### Chặng `S9 (Validate)` ([reliability/validation/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/validation/binding.go) & [ask.go:669-679, 881-960](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L881-L960))
Đây là bức tường lửa chống ảo giác số liệu mạnh nhất của EAIS:
1. **Trên Route Số liệu:**
   * Chạy `validation.Fidelity` + `validation.BindClaims`: Dùng bộ đếm regex độc lập `CountNumbers` quét mọi con số và ngày tháng trong câu trả lời, bắt buộc mỗi con số phải khớp với một `Claim`, và mỗi `Claim` phải khớp **đủ 6 chiều (`Subject`, `Metric`, `Period`, `Source`, `Unit`, `Value == SUM(Evidence)`)** với các bằng chứng trong `ContextPackage`!
2. **Trên Route Tri thức (RAG):**
   * `validation.Bound(draft, ev)`: Mọi `evidence_id` mà model trích dẫn phải có thật trong tập `ev` đã đưa cho model ở `S7`.
   * `validation.Fidelity` / `validation.TypedFidelity` (khi bật `number_kinds: true`): Kiểm tra mọi con số trong câu trả lời phải thuộc 1 trong 3 loại hợp lệ: (a) Số có trong đoạn bằng chứng, (b) Số tiền đề người hỏi gõ trong câu hỏi không phải câu hỏi Yes/No (`AskedNumbers`), hoặc (c) Kết quả của phép tính viết tường minh / phép nhân phần trăm (`lenientNumbers` trong `so_tinh.go`, ví dụ tài liệu ghi *"Nhựa: 87%"*, người hỏi *"pha 500g sơn"* $\rightarrow$ code tự tính $500 \times 87\% = 435\text{g}$ để xác thực số `435`!).
   * `validation.ForbidDimensions` + `validation.ForbidUnitWords`: Hai lớp độc lập chặn tuyệt đối việc lấy con số thuộc chiều đo vận hành (như số lít dầu) từ văn bản quy trình SOP (kể cả khi model bọc Markdown `**4.000** lít`, thẻ HTML `<b>4.000</b> lít` hay ô bảng `| 4.000 | lít/ca |`).
   * `validation.Subjects`: Kiểm tra nhóm đối tượng loại trừ nhau (`ExclusiveSubjects` của Pack) — nếu người dùng hỏi về *Đối tượng A* mà bản nháp lại lấy dữ kiện của *Đối tượng B* cùng nhóm $\rightarrow$ chặn ngay và trả `OutcomeInsufficientEvidence`!

### Chặng `S10 (Respond, Redact & White-Box Trace)` ([ask.go:333-378](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L333-L378))
* `newScopeRedactor`: Nếu người hỏi không có quyền phạm vi `all`, mọi mã/tên thực thể nằm ngoài phạm vi của họ (lỡ xuất hiện trong danh sách ứng viên nội bộ của vết) đều bị che thành `[ngoài phạm vi]` ở một chỗ duy nhất trước khi lưu vết.
* Ghi dấu vân tay SHA-256 của chính câu trả lời đã giao (`noteDelivered`) để đối chiếu với bản nháp ở `S8`.
* Đóng gói toàn bộ vào `traces.Decision` (có thể chạy `Ask.Replay(ctx, decision)` để phát lại và so khớp từng chặng `S0 -> S10` với độ lệch bằng `0`).

---

## PHẦN 5: Giải Phẫu Luồng 4 — Động Cơ Tri Thức RAG (`intelligence/rag/rag.go` & `semantic.go`)

Khác với các hệ thống RAG thông thường (tìm Vector Top-K trước rồi mới lọc quyền hoặc phó mặc cho LLM), `intelligence/rag` của EAIS hoạt động theo 6 bước tất định:

1. **Cắt đoạn có bảo toàn Cấu trúc & Bảng (`parseBody` — [rag.go:227-330](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/rag.go#L227-L330)):**
   * Duyệt cây tiêu đề Markdown (`#` $\rightarrow$ `######`) để tạo **đường dẫn mục** (`"Chương II › Mục 3 › Điều 18"`). Tiêu đề trống bên dưới (như *"Điều 10. (Đã bãi bỏ)"*) vẫn được giữ thành 1 đoạn riêng để không biến mất khỏi chỉ mục.
   * **Gom câu dẫn + danh sách con (`groupList`):** Một dòng kết thúc bằng dấu `:` đi kèm các mục `1.`, `a)`, `(i)`, `-`, `+` bên dưới được gom thành một khối nguyên tử (trần `maxGroup = 1200` ký tự; nếu dài hơn phải tách thì mỗi mảnh tách ra đều được gắn lặp lại dòng câu dẫn ở đầu).
   * **Bảng Markdown:** Mỗi hàng dữ liệu (`row`) là một đoạn luôn gắn kèm dòng `header` của bảng đó. Đồng thời hệ thống dựng sẵn đối tượng `wholeTable` (nếu bảng $\le 60$ hàng và $\le 8.000$ ký tự) để khi Pack bật `whole_tables: true`, trúng 1 hàng sẽ mở rộng lấy **cả bảng** cho các câu hỏi liệt kê/so sánh cột.
2. **Tiền lọc 4 lớp TRƯỚC khi tính điểm IDF hay Cosine (`Retrieve` — [rag.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/rag.go)):**
   * Chỉ những tài liệu của đúng `Tenant`, có `ACL` chứa vai của người hỏi (vai đã giữ capability tri thức), có `Scope` nằm trong phạm vi thực thể của vai đó (`InScope`), và đang ở trạng thái `approved` + còn hiệu lực tại ngày `AsOf` mới được đưa vào tập `vis` (tài liệu người hỏi được phép thấy).
   * Tần số từ `IDF` chỉ được tính trên tập `vis` này — vì vậy người không có quyền đọc một tài liệu mật sẽ nhận kết quả và điểm số giống hệt như tài liệu mật đó chưa từng tồn tại (0 rò rỉ qua điểm IDF hay thông báo lỗi!).
3. **Luật "Biết Im" Tất Định:**
   * Nếu câu hỏi nhắc tới một mục đánh số (ví dụ `"Điều 999"`, `"Khoản 5 Điều 3"`) mà quét trong tập tài liệu người hỏi được thấy không có mục đó (`lazySections`), hệ thống **im ngay lập tức (trả 0 đoạn)**, không cho phép Vector Search hay từ khóa kéo một Điều khác có chữ gần giống lên để LLM bịa!
4. **Khôi phục dấu cho câu hỏi gõ không dấu (`restoreDiacritics` — [semantic.go:260-355](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/semantic.go#L260-L355)):**
   * Khi người dùng gõ câu hỏi tiếng Việt không dấu, điểm của các model Embedding và Cross-Encoder Reranker bị tụt thê thảm.
   * EAIS giải quyết bằng cách dựng từ điển cặp 2 từ liền kề (`docVocab`: bigram) từ chính các tài liệu mà người hỏi được phép đọc (`vis`). Nếu cặp từ không dấu trong câu hỏi chỉ khớp duy nhất (hoặc áp đảo) với một cặp từ có dấu trong tài liệu, nó tự động khôi phục dấu cho câu hỏi trước khi gửi sang Embedder và Reranker!
5. **Truy hồi Lai (`hybrid` — [semantic.go:103-256](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/semantic.go#L103-L256)):**
   * Kết hợp hạng từ khóa (`idfScore`, có phân biệt khóa giữ dấu `"="+ToneKey` và khóa bỏ dấu `"~"+Fold`) với hạng `cosine` qua công thức **Reciprocal Rank Fusion (`RRF`, `k = 60`)**.
   * Lấy `Pool` đoạn dẫn đầu (mặc định `30`) đưa qua `Reranker` chấm điểm lại.
   * Áp dụng 2 tầng ngưỡng:
     * `MinScore`: Điểm của đoạn Top-1 không qua ngưỡng $\rightarrow$ trả rỗng (`0` đoạn).
     * `ChunkFloor` & `MinRatio`: Loại bỏ các đoạn phía sau trong Top-K nếu điểm của nó $< \text{ChunkFloor}$ hoặc $< \text{MinRatio} \times \text{gate}$ (tương đương *Cliff Filter*!).
6. **Mở rộng ngữ cảnh (`extend` & `widen`):**
   * Tự động kéo thêm đoạn liền kề (`AdjacentChunks`) hoặc hàng bảng khớp khe (`TableSlots`) và mở rộng thành cả bảng (`widen` khi `WholeTables = true`).

---

## PHẦN 6: Giải Phẫu Luồng 5 — Hành Động Có Kiểm Soát `C0 -> C7` (`execution/commands`)

File [`execution/commands/pipeline.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/commands/pipeline.go) và [`pgticket.go`](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/commands/pgticket.go) là hình mẫu chuẩn mực cho mọi lệnh ghi (Write / Side-effect Action) trong doanh nghiệp:

```mermaid
sequenceDiagram
    participant Caller as Client / Workflow
    participant P as commands.Pipeline (C0 -> C7)
    participant SOT as sourceoftruth.Catalog
    participant PG as PostgreSQL (RLS Transaction)

    Caller->>P: POST /v1/commands/open_discrepancy_ticket<br/>{command_id, subject_key, metric, day}
    Note over P: C0 (Accept) & C1 (Tenant):<br/>Kiểm Principal.TenantID == Runtime.Tenant, gắn GUC RLS
    Note over P: C2 (Understand) & C3 (Params):<br/>Kiểm UUID command_id, metric có trong tools.yaml,<br/>day là ngày YYYY-MM-DD đã qua theo múi giờ tenant
    Note over P: C4 (Permission Kép):<br/>1. Có capability của Tool (tickets.create)?<br/>2. Có capability đọc số liệu (metrics.read) VÀ subject_key nằm trong InScope?<br/>(Mọi lý do từ chối đều trả chung 1 câu PERMISSION_DENIED để chống dò thực thể!)
    P->>PG: C4b (Ledger Check): FindLedger(caller, command_id)
    alt Đã có command_id trong bảng commands
        PG-->>P: Trả LedgerRecord cũ
        Note over P: • Khác fingerprint {subject_key, metric, day} -> FAILED (IDEMPOTENCY_KEY_REUSED)<br/>• Cùng fingerprint -> Chuyển thẳng tới C7 (ReadBack) để trả DONE (replayed=true)
    else Chưa có command_id
        P->>SOT: C5 (Business Rules): Derive(metric, entityID, day, day)
        SOT-->>P: Kết quả tự tính lại từ nguồn sự thật (Không tin số của bên gọi!)
        Note over P: Kiểm 3 luật ở C5:<br/>• Thiếu 1 vế -> FAILED (INSUFFICIENT_EVIDENCE)<br/>• 2 nguồn ngang hạng lệch nhau -> FAILED (HUMAN_REVIEW_REQUIRED)<br/>• |diff| <= MinAbsDiff -> FAILED (NO_DISCREPANCY)<br/>• FindOpenTicket == true -> FAILED (DUPLICATE_OPEN_TICKET)
        P->>PG: C6 (WriteUnit - 1 Transaction):<br/>1. INSERT discrepancy_tickets<br/>2. INSERT commands (ledger)<br/>3. INSERT audit_log (EXECUTED)<br/>4. COMMIT
        P->>PG: C7 (ReadBack Verify - Giao dịch MỚI độc lập):<br/>Đọc lại cả 3 bảng từ Master DB và so khớp từng trường với WriteUnit
        PG-->>Caller: Trả Status = DONE (200 OK) kèm Ticket & TraceID
    end
```

* **Sự tinh tế ở bước `C6` & `C7` (Phân biệt `FAILED` vs. `UNKNOWN`):**
  * Nếu lỗi xảy ra **trước khi gửi lệnh `COMMIT`** (`ErrBeforeCommit`): Hệ thống biết chắc 100% chưa có phiếu nào được ghi $\rightarrow$ trả `Status = FAILED`.
  * Nếu lỗi mạng hoặc hết giờ xảy ra **ngay lúc đang gửi `COMMIT`** (`ErrCommitUnknown`), hoặc ghi xong nhưng bước `C7 (ReadBack)` không đọc lại được (`READBACK_UNAVAILABLE`): Hệ thống **không bao giờ nói dối là `FAILED` hay `DONE`**, mà trả đúng `Status = UNKNOWN` kèm hướng dẫn `Retry = same_key` (bên gọi chỉ việc gửi lại đúng `command_id` đó, bước `C4b` sẽ bắt được và đọc lại kết quả thật!).

---

## PHẦN 7: Giải Phẫu Luồng 6 — Cầu Webhook Ứng Dụng Chat (`cmd/chatbridge`)

`cmd/chatbridge` là lớp mặt tiền tiếp nhận tin nhắn thực tế từ người dùng trong các phòng chat. Toàn bộ luồng xử lý của một tin nhắn trong `chatbridge` diễn ra qua **6 nhánh điều phối thông minh** ([bridge.go:121-165](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/bridge.go#L121-L165)):

1. **Làm giàu ngữ cảnh từ DB của ứng dụng Chat (`b.enrich` — [ngu_canh.go:60-106](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/ngu_canh.go#L60-L106)):**
   * Mở pool kết nối **chỉ đọc (`default_transaction_read_only = on`, `statement_timeout = 5000ms`)** vào DB của ứng dụng chat (`CHAT_DB_URL`).
   * Khi người dùng gõ một câu tag `@bot`, cầu tự động truy vấn ngược lên các tin nhắn trong vòng **5 phút trước đó** (sau câu trả lời gần nhất của bot) của chính người hỏi và tin nhắn được reply (`quoted`), tự động gom cả **các tin nhắn chữ gửi rời rạc trước đó (`in.Context`)** lẫn **ảnh/file người dùng vừa thả lên trước khi gõ câu hỏi (`in.Attachments`)**!
2. **Đường Ảnh & Đường Tệp (`IMAGE_ROOMS` & `FILE_ROOMS` — `imageAnswerer` trong [bridge.go:192-395](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/bridge.go#L192-L395)):**
   * **Chặn SSRF 3 tầng & Bảo vệ RAM ([tep.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/tep.go)):** Kiểm tra hậu tố host ASCII trong `IMAGE_HOSTS`/`FILE_HOSTS`, cấm redirect `3xx`, kiểm tra IP công khai ngay ở tầng `net.Dialer` sau khi phân giải DNS (chặn mọi dải loopback/private/link-local/CGNAT/IPv6-mapped), giới hạn `IMAGE_MAX_INFLIGHT = 2` slot đồng thời để không tràn RAM, và tự nhận diện định dạng ảnh/file (PDF, DOCX, XLSX, TXT, CSV, JPEG, PNG, WebP, GIF) từ magic bytes.
   * **Kỹ thuật A1 — Đọc mã sản phẩm từ ảnh rồi tra kho EAIS (`imageCodePrompt` & [kho.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/kho.go)):**
     * Khi người dùng gửi ảnh chụp bảng công thức / tài liệu kỹ thuật ở phòng `EAIS_ROOMS`, mã nguyên liệu (`U-6299`, `SG-120W`) chỉ nằm trong ảnh chứ không nằm trong câu chữ.
     * `chatbridge` gọi 1 lượt model ngắn với `imageCodePrompt` để đọc toàn bộ mã sản phẩm có trong ảnh $\rightarrow$ lấy danh sách mã đó cộng với các dòng câu hỏi trong file gửi song song vào **`EAIS POST /v1/evidence`** (`khoFetch`) $\rightarrow$ lấy các đoạn tài liệu chuẩn trong kho EAIS ghép vào prompt (`khoBlock`, chia đều theo hạng của từng câu) rồi mới gọi model trả lời!
   * **Kỹ thuật A5 — Trả lời đề nhiều câu song song (`perQuestion` — [tung_cau.go:77-231](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/tung_cau.go#L77-L231)):**
     * Nếu file người dùng gửi là một danh sách từ 3 đến 20 câu hỏi (`Câu 1... Câu N`), việc bắt LLM trả lời cả 13 câu trong 1 lần gọi sẽ làm câu trả lời bị cụt (~365 ký tự/câu).
     * Hàm `perQuestion` tự động tách từng câu, lọc các đoạn tài liệu kho liên quan đến đúng câu đó (`relatedTo`), rồi bắn song song `perQuestionParallel = 3` lời gọi model riêng cho từng câu và gom lại!
   * **Kỹ thuật A4 — Đường hội thoại trỏ ngược (`FILE_ROOM_WINDOW` — [tung_cau.go:53-70](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/tung_cau.go#L53-L70)):**
     * Khi người dùng nhắn câu đính chính hoặc đối chiếu (*"đối với câu 1 sửa lại là..."*, *"so sánh với câu trả lời trước đó"*), `chatbridge` tự động lôi lại các file của chính người đó gửi trong `FILE_ROOM_WINDOW` (ví dụ `60m`) cùng lịch sử 40 tin nhắn gần nhất trong DB chat (`historySQL`) để đối chiếu liền mạch!
   * **Kỹ thuật A8 — Hậu kiểm số chưa đối chiếu ([kiem_so.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/kiem_so.go)):**
     * Quét mọi cụm `số + đơn vị kỹ thuật` (`%`, `°C`, `μm`, `mPa.s`, `cP`, `KU`, `mm`, `phút`, `giây`...) trong câu trả lời của model; nếu con số đó không xuất hiện trong chữ của file hay đoạn tài liệu kho đã đưa vào, cầu tự động nối một dòng cảnh báo rõ ràng ở cuối tin nhắn: *"Số chưa đối chiếu được với chữ của tệp / tài liệu đã nạp: ..."*.
3. **Đường Cầu Lai (`EAIS_ROOMS` + `EAIS_FALLBACK_LLM=1` — [answer.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/answer.go)):**
   * Phòng thuộc `EAIS_ROOMS` luôn hỏi `EAIS POST /v1/ask` trước.
   * **Chỉ khi** EAIS trả về `OUT_OF_SCOPE` (ở route `REJECT`) hoặc `INSUFFICIENT_EVIDENCE` (ở route `RAG`), **VÀ** `verdict.pass == true` (tức không phải bị `S9` chặn do sai đối tượng `SUBJECT_MISMATCH`), **VÀ** câu hỏi không chứa chuỗi bí mật, cầu mới fallback sang hỏi LLM chung kèm nhãn bắt buộc ở dòng đầu:
     `Kiến thức chung (không có trong tài liệu đã nạp) — cần kiểm chứng:`
   * Mọi route số liệu (`SQL_QUERY`, `CALCULATION`, `HYBRID_RETRIEVAL`) hoặc lỗi `SYSTEM_FAILURE` (do `S9` bắt được số bịa) **tuyệt đối không bao giờ được fallback sang LLM**!

---

## PHẦN 8: Giải Phẫu Luồng 7 — Cấu Trúc Tenant Pack (8 File YAML) & Vết Hộp Trắng (`observability/traces`)

Trong EAIS, để thêm một doanh nghiệp/ngành mới, bạn không sửa `core/` mà cấu hình một thư mục **Pack** ([core/tenant/pack.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/tenant/pack.go)) gồm 8 file YAML được băm SHA-256 thành `PackVersion`:

1. **`pack.yaml`:** Định danh `tenant`, `timezone`, `knowledge_fallback`, `answer_model`, `answer_mode`, `number_kinds`, `hybrid_retrieval`, `rerank_thresholds`, `knowledge_k`, `whole_tables`, `exclusive_subjects`.
2. **`lexicon.yaml`:** Khai báo `units` (đơn vị chuẩn, hệ số nhân quy đổi, chiều đo `dimension`), `multipliers` (`k`, `tr`, `củ`), `approx_markers` (`~`, `≈`, `khoảng`), `terms` (thuật ngữ nghiệp vụ và `default_unit`), `abbreviations` (từ viết tắt theo `scope`), `codes` (regex nhận diện mã thực thể).
3. **`sources.yaml`:** Khai báo `entities_file`, cấu trúc cây thực thể `entity_lists` (ví dụ `khach_hang -> don_hang`), `free_text_entity`, và danh sách các nguồn nạp `sources` (loại nguồn, chỉ số `metric`, định dạng file, ánh xạ tên cột `fields`, `entity_namespace`, `free_text`, `carry_entity`).
4. **`metrics.yaml`:** Khai báo các chỉ số gốc (`id`, `label`, `unit`, `entity_types`, ngưỡng `[min, max]`, kiểu gộp `aggregate: sum|last`, dung sai `tolerance`, và danh sách nguồn kèm hạng thẩm quyền `authority: 1, 2, 3...`) cùng các chỉ số dẫn xuất (`derived_metrics`: `subtract`, `add`).
5. **`intents.yaml`:** Khai báo `unmatched_route`, kiểu thực thể cha để gỡ mơ hồ `narrow_parent`, và danh sách các ý định (`name`, `route: SQL_QUERY | CALCULATION | RAG`, `keywords`, `terms`, `metric_by_term`, `priority`, `template`, `capability`, danh sách `slots` bắt buộc/mặc định, và `unsupported_meanings`).
6. **`policy.yaml`:** Khai báo danh sách vai (`roles`), mỗi vai sở hữu những `capabilities` nào (`metrics.read`, `knowledge.read`, `tickets.create`, `system.ingest`) và phạm vi thực thể (`entity_scope: all | assigned`).
7. **`templates.yaml`:** Toàn bộ mẫu câu trả lời tất định cho các route không gọi model (`metric_total`, `compare_total`, `confirm_yes`, `confirm_no`, `confirm_withheld`, `clarify_missing`, `clarify_intent`, `needs_review`, `no_data`, `no_knowledge`, `forbidden`, `out_of_scope`, `fallback_unverified`).
8. **`tools.yaml`:** Khai báo các công cụ lệnh cho pipeline `C0 -> C7` (`capability`, danh sách `metrics` được phép mở phiếu, ngưỡng chênh lệch tối thiểu `min_abs_diff`, `timeout`).

---

### Tổng kết: Bức tranh 100% đã sáng rõ

Khi nắm trọn 8 phần trên, bạn có thể thấy **`enterprise-ai-control-layer` (EAIS)** đã giải quyết sẵn gần như toàn bộ phần khó nhất của một hệ thống AI Enterprise:
* **Đã có sẵn:** Lõi điều phối Go `S0 -> S10`, `C0 -> C7`, khử trùng báo cáo ngày `TR1 -> TR3` (`execution/reports`), hòa giải thẩm quyền đa nguồn (`sourceoftruth`), kiểm chứng 6 chiều `BindClaims` + `TypedFidelity` (`reliability/validation`), RAG tiền lọc ACL/Phiên bản + khôi phục dấu + RRF/Rerank (`intelligence/rag`), client `decide.go` (`Jev/Kev`), cầu chat (`cmd/chatbridge`), và PostgreSQL 17 `RLS FORCE` thật.
* **Việc duy nhất cần làm để đưa nó vào vận hành thật với `10.0.1.160:5432/uat_workgpt_ai` và `abms_devnew`:**
  1. Tạo Pack **`workgpt_commerce`** (8 file YAML theo khuôn trên).
  2. Viết Adapter đọc luồng `zalo_workgpt_messages` + `zalo_workgpt_customer_document` + `zalo_workgpt_google_storage_upload` của `uat_workgpt_ai` (nối vào `cmd/chatbridge/ngu_canh.go` và `data/ingestion` + `execution/reports`).
  3. Ghép thêm 3 mảnh nhỏ từ `ragbot` (`1tr499` compound money, `query_range_parser` cho câu hỏi khoảng giá, và `detect_cross_row_misattribution` khi bật `whole_tables: true`).
