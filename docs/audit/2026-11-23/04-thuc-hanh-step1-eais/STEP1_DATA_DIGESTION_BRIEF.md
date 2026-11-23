# Brief STEP-01-DATA-DIGESTION · role: worker · 2026-11-23

## 1. User story
As a **kỹ sư hệ thống tiếp nhận repo `enterprise-ai-control-layer` (EAIS) và chủ vận hành dữ liệu Tenant**, I want **một luồng `Data Digestion` (Trạm 1) tất định biến dữ liệu thô phi cấu trúc từ tin nhắn Chat Zalo/Messenger, file PDF bảng biểu, Excel/CSV thành các bản ghi số liệu có kiểu (`Observation` / `Fact` / `Record`) đã qua chuẩn hóa tiếng Việt (`S2`), phân giải thực thể (`S3`), khử trùng 3 tầng (`TR1–TR3`), kiểm tra miền giá trị/cổng toán học và hòa giải thẩm quyền nguồn sự thật (`Source of Truth`)**, so that **dữ liệu bẩn/trùng/lệch toán học ở "vùng xám 95%" không bao giờ lọt vào bảng sự thật chính thức để gây sai lệch báo cáo tài chính/đơn hàng (như nỗi đau thực tế tại `uat_workgpt_ai` nơi có `92.356` tin nhắn nhưng `crm_orders = 0` và tại `execution/reports` nơi nhân viên nhắn gửi đúp hoặc sửa lại số liệu dầu trong ngày)**.
- Trigger: Nhận một lô dữ liệu nạp (`ingestion.Ingest` hoặc `POST /v1/reports` / `reports.Store.Submit`) hoặc truy vấn số liệu đối soát từ kho sự thật (`sourceoftruth.Catalog.Query`) · Linked modules / dependencies: `core/contracts`, `core/decimal`, `core/tenant`, `data/normalization`, `data/entityresolution`, `data/ingestion`, `execution/reports`, `data/sourceoftruth`, `platform/pgstore`.

## 2. Pre-condition
- Actor & permission:
  - Với đường API (`POST /v1/reports`, `POST /v1/reports/decide`): Bắt buộc có danh tính đã xác thực `contracts.Principal` (`TenantID` lấy từ token xác thực, không lấy từ body request; role có quyền `submit_report` hoặc `review_report` trong `policy.yaml`) [observed].
  - Với tầng Database PostgreSQL (`platform/pgstore`): Kết nối DB bắt buộc dùng role thường `NOSUPERUSER NOBYPASSRLS` (cổng `pgstore.Open` chặn superuser ngay lúc khởi động) và mọi giao dịch phải gọi `set_config('app.current_tenant', tenantID, true)` dưới `ROW LEVEL SECURITY FORCE` [observed].
- Environment:
  - Go `1.26` (`go.mod`), giới hạn tài nguyên máy `GOMAXPROCS=2 go test -p 2` [observed].
  - Thư mục cấu hình `Domain Pack` của tenant (`lexicon.yaml`, `metrics.yaml`, `entities.json`, `sources.yaml`) phải hợp lệ và vượt qua bộ kiểm biên dịch lúc khởi động `tenant.Load(dir)` [observed].
  - Local PostgreSQL 17 (`127.0.0.1:25433/uat_workgpt_ai` hoặc `eais-pg` trên `127.0.0.1:25432`) sẵn sàng khi chạy kiểm thử tầng DB [observed].
- Input data:
  - Từ điển ngành `lexicon.yaml` (khai báo `units`, `multipliers`, `approx_markers`, `terms`, `abbreviations`, `codes`) và `metrics.yaml` (khai báo `unit`, `tolerance`, `min`, `max`, `sources` kèm `authority`).
  - Dữ liệu đầu vào thô: chuỗi tin nhắn tiếng Việt tự do (`"dầu 4k"`, `"DA 4.000L"`, `"đơn 10 đôi đũa nấu 40cm tổng 520.000đ"`), bảng CSV/Excel/PDF (`FileSpec`).
- Dependencies: `core/decimal` và `core/contracts` phải nạp trước; không cần gọi bất kỳ dịch vụ LLM bên ngoài nào (Trạm 1 trong EAIS chạy tất định 100% với `0` token LLM).
- Must read first:
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/core/contracts/contracts.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/decimal.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/engine.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/ingest.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/engine.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr12.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/tr3.go`
  - `/home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/query.go`
- If unmet:
  - Thiếu hoặc sai xác thực `Principal` / sai quyền RBAC $\rightarrow$ trả lỗi `HTTP 401/403` (`contracts.FaultAuth`).
  - Kết nối PostgreSQL bằng tài khoản `superuser` hoặc `bypassrls` $\rightarrow$ `pgstore.Open` từ chối khởi động ngay lập tức.
  - File YAML trong `Domain Pack` khai báo thiếu đơn vị/chỉ số hoặc sai cú pháp $\rightarrow$ `tenant.Load` trả lỗi danh sách `problems` và dừng khởi động (`Fail-Closed`).
  - Dữ liệu đầu vào không đọc được số, thiếu thực thể, thực thể mơ hồ, ngoài miền `[min, max]`, hoặc trùng lặp $\rightarrow$ **tuyệt đối không đoán mò và không rơi im lặng**, bắt buộc đẩy vào `Quarantined` hoặc `DispHeld` kèm mã `Reason` cụ thể.

## 3. Acceptance criteria
| ID | Given / When | Then (observable) | Verify by | Status |
|---|---|---|---|---|
| AC-01 | **Chuẩn hóa số, đơn vị & tiếng Việt tự do (`S2`):** Cho 49 mẫu người Việt gõ thật (`"dầu 4k"`, `"DA 4.000L"`, `"bốn ngàn lít"`, `"khoảng 4k dầu"`, `"giá 1tr6"`, `"1.602.000đ"`, `"dau 4k"` không dấu, NFD Unicode) chạy qua `Engine.Normalize` | Trả về đúng `Span` với `Value{Number, Unit, Approx}` chuẩn thập phân (`"4000" L`, `"1600000" VND`, `Approx: true` khi có `"khoảng"`), `0` sai số dấu phẩy động | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./core/decimal ./data/normalization -run "TestPhepTinhChinhXac|TestNormalizeVectors"` | PASS |
| AC-02 (neg) | **Chặn viết tắt mơ hồ & ngày sai lịch ở `S2` (Fail-Closed):** Cho chuỗi mơ hồ `"DA: 4.000"` (không có scope nên `"DA"` vừa là Dầu vừa là Dự án) hoặc ngày vô lý `"31/2"` vào `Engine.Normalize` | Không tự đoán `"DA"` là Dầu (`len(got.Ambiguities) == 1`), và không sinh span ngày cho `"31/2"` (ghi vào `InvalidDates`) | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./data/normalization -run "TestNormalizeVectors/NRM-V-003|TestNormalizeVectors/NRM-V-043"` | PASS |
| AC-03 | **Phân giải thực thể & Bắt thực thể mơ hồ (`S3`):** Cho câu chứa mã/bí danh thực thể (`"máy 3"`, `"EX-03"`, hoặc tên trùng nhiều thực thể con) chạy qua `entityresolution.Resolver.Resolve` | Khớp đúng `EntityRef{ID, Key, Start, End}`; nếu một bí danh khớp nhiều thực thể thì đẩy vào `Resolution.Ambiguous` chứ không chọn bừa | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./data/entityresolution` | PASS |
| AC-04 | **Tiêu hóa đa nguồn & Cách ly dữ liệu bẩn (`Ingestion Gate`):** Nạp thư mục nguồn gồm CSV, Excel, PDF, tin nhắn chat vào `ingestion.Ingest` (có cả bản ghi đúng lẫn bản ghi lỗi mã thực thể, trống số, vượt trần `[min, max]`, trùng vân tay `TR2`) | Bản ghi hợp lệ vào `Result.Observations` ở đúng đơn vị chuẩn; mọi bản ghi lỗi vào `Result.Quarantined` với đúng `Reason` (`unknown_entity`, `missing_value`, `out_of_range`, `duplicate`), `0` bản ghi rơi im lặng | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./data/ingestion` | PASS |
| AC-05 | **Khử trùng 3 tầng `TR1 / TR2 / TR3` & Ghi đè báo cáo sửa lại (`execution/reports`):** Gửi các báo cáo chat trùng khoá (`TR1`), trùng vân tay nội dung (`TR2`), gửi lặp cùng `(Entity, Kind, Day, Number, Unit)` trong cửa sổ $W$ (`TR3`), hoặc sửa/thu hồi báo cáo cũ | `TR1/TR2` chặn `DUPLICATE`; cùng khoá khác nội dung bị treo `HELD (id_conflict)`; `TR3` treo bản gửi sau trong cửa sổ $W$ vào `HELD (possible_duplicate)` chờ người quyết; khi bản chính bị thu hồi/thay thế thì `settle()` tự động đưa bản bị đánh trùng quay lại `HELD` | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./execution/reports` | PASS |
| AC-06 (guard) | **Hòa giải Nguồn Sự Thật theo Thẩm quyền & Dung sai (`Source of Truth`):** Truy vấn `Catalog.Query` khi nhiều nguồn (`warehouse_slip`, `erp`, `chat_message`) báo số liệu cùng ngày, có ca lệch trong `Tolerance`, ca lệch vượt `Tolerance` khác `Authority`, và ca lệch vượt `Tolerance` ngang `Authority` | Nguồn `Authority` cao hơn thắng khi khác cấp (vẫn ghi `Conflicts` minh bạch); khi 2 nguồn ngang `Authority` lệch vượt `Tolerance` thì `NeedsReview = true` và `Total = nil` (cấm trả số bừa) | `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -v -p 2 ./data/sourceoftruth` | PASS |

## 4. Definition of Done
- [x] Entry point exists:
  - `data/normalization/engine.go:62` (`Engine.Normalize`)
  - `data/entityresolution/resolver.go:93` (`Resolver.Resolve`)
  - `data/ingestion/ingest.go:134` (`Ingest`)
  - `execution/reports/engine.go:161` & `execution/reports/tr3.go:28` (`settle`)
  - `data/sourceoftruth/query.go:66` (`Catalog.Query`)
- [x] Test red before, green after: `cd /home/luannt/application/opensource/enterprise-ai-control-layer && GOMAXPROCS=2 go test -p 2 ./core/decimal ./data/normalization ./data/entityresolution ./data/ingestion ./execution/reports ./data/sourceoftruth`
- [x] Mutation check: Đảo luật dấu nghìn trong `data/normalization/decimal.go:81` (`len(frac) == 3` $\rightarrow$ `len(frac) == 4`) hoặc bỏ kiểm tra `other.authority == best.authority` trong `data/sourceoftruth/query.go:155` $\rightarrow$ `TestNormalizeVectors/NRM-V-002` và `TestReconcile` lập tức ĐỎ.
- [x] Project gates clean: `python3 -I -B /home/luannt/.gemini/config/skills/defining-tasks/check_task.py /home/luannt/application/opensource/audit-ai-flow-enterprise/STEP1_DATA_DIGESTION_BRIEF.md` thoát `0`.
- [x] Evidence attached: commands + raw output; tests compared by name.
- Return: first line `DONE`, kèm bảng giải phẫu chi tiết từng file code phải đọc và sửa ở Step 1 (`Data Digestion`).

## 5. Description (Request & Spec)
- Problem & evidence:
  - Khi nhận một repo lớn như `/home/luannt/application/opensource/enterprise-ai-control-layer` (không phải tự tay gõ từ đầu), nếu không đóng khung rõ **Step 1 (`Data Digestion`)** gồm những cổng nào, nằm ở file nào, input/output ra sao thì người đọc sẽ bị lạc trong hơn 800 files.
  - Trên thực tế ở dự án cũ (`uat_workgpt_ai` & 2 repo `130`), vì thiếu đúng Step 1 này nên `92.356` tin nhắn chat không thể chảy vào `crm_orders` (`0` dòng) và `crm_products` (`0` dòng).
- As-is → To-be:
  - **Entry (`Đầu vào thô`):** Tin nhắn chat tự do / Dòng báo cáo PDF / Dòng CSV–Excel + Cấu hình `tenant.Runtime` (`lexicon.yaml`, `metrics.yaml`).
  - **Guard 1 (`S2 Normalization` — `data/normalization`):** Gấp ký tự lạ + đưa về Unicode `NFC` $\rightarrow$ tách token $\rightarrow$ nhận diện mã (`matchCode`), ngày tháng (`matchNumericDate`, bắt ngày sai lịch vào `InvalidDates`), dấu ước lượng (`matchApprox`), số lượng & tiền tệ (`matchQuantity` + `parseLocaleNumber` + `matchMultiplier`) $\rightarrow$ giải nghĩa từ viết tắt theo ngữ cảnh (`resolveAbbreviations`, không rõ thì sinh `Ambiguity`) $\rightarrow$ suy đơn vị từ thuật ngữ đứng cạnh (`unitsFromTerms`).
  - **Guard 2 (`S3 Entity Resolution` — `data/entityresolution`):** Tìm thực thể theo tên chuẩn, mã nguồn và bí danh (`Aliases`); nếu trùng nhiều thực thể thì trả về `AmbiguousMention`.
  - **Guard 3 (`Ingestion & TR1–TR3 Dedup` — `data/ingestion` & `execution/reports`):**
    - Kiểm tra miền giá trị `def.InRange(value.Number)` (`[min, max]`).
    - Khử trùng `TR1` (theo `Key` + `ContentHash`; cùng `Key` khác nội dung thì tách khoá `key~hash8` và giữ ở `HELD id_conflict`).
    - Khử trùng `TR2` (theo `Fingerprint` nội dung chuẩn hóa).
    - Khử trùng `TR3` (`settle()` trong `execution/reports/tr3.go`): Trong cùng ô `(Entity, Day)`, nếu 2 báo cáo cùng `(Entity, Kind, Day, Number, Unit)` gửi cách nhau $\le W$, tự động treo bản sau vào `HELD (possible_duplicate)` bajo khoá tư vấn FNV-64a tăng dần (`slotLockKey`).
  - **Output / Store (`Source of Truth` — `data/sourceoftruth`):** Ghi bản ghi đạt chuẩn vào bảng `facts` / `reports`, và khi truy vấn qua `Catalog.Query` thì tự động hòa giải theo `Authority` & `Tolerance`.
- Interface / contract:
  - `normalization.Engine.Normalize(text string, opt Options) contracts.NormalizedInput`
  - `entityresolution.Resolver.Resolve(ctx context.Context, tenant contracts.TenantID, in contracts.NormalizedInput) (contracts.Resolution, error)`
  - `ingestion.Ingest(ctx context.Context, dir string, rt *tenant.Runtime, sm SourceMap, x TextExtractor) (Result, error)`
  - `sourceoftruth.Catalog.Query(ctx context.Context, store Store, q MetricQuery) (Result, error)`
- Impact & rollback:
  - Toàn bộ Step 1 là các package độc lập, thuần túy tất định (`0` gọi LLM ngoài), có thể chạy kiểm thử cô lập trong `< 1 giây` mà không làm ảnh hưởng các bước `S4..S10`.
- **Allowed files:**
  - Read-only trên `/home/luannt/application/opensource/enterprise-ai-control-layer/core/contracts/contracts.go`, `core/decimal/decimal.go`, `core/tenant/pack.go`, `data/normalization/*`, `data/entityresolution/*`, `data/ingestion/*`, `execution/reports/*`, `data/sourceoftruth/*`.
  - Ghi tài liệu đặc tả tại `/home/luannt/application/opensource/audit-ai-flow-enterprise/STEP1_DATA_DIGESTION_BRIEF.md`.
- **Out of scope:** Chưa sang Step 2 (`S4–S5 Router`), Step 3 (`S6 Hybrid RAG`), Step 4 (`C0..C7 Commands`) hay Step 5 (`S8–S9 LLM & 6D Validator`). Work found outside scope goes in the report, not into the diff.

### 5.1 Diagram (Work flow)
```mermaid
flowchart TD
    A["Đầu vào thô: Tin nhắn Chat / Dòng PDF / Excel\n+ Cấu hình Pack (lexicon.yaml, metrics.yaml)"] --> B{"Pre-condition:\nPrincipal Auth + Pack hợp lệ\n+ PG NOSUPERUSER RLS?"}
    B -- "no (If unmet)" --> X["Dừng ngay / Trả lỗi Fail-Closed\n(FaultAuth / Pack Invalid / Reject Superuser)"]
    B -- "yes" --> C["Chặng S2: Engine.Normalize()\n(UTF-8 NFC -> parseLocaleNumber -> Multiplier -> Unit -> Approx)"]
    C --> C_CHK{"Có Ambiguity hoặc\nInvalidDates hoặc thiếu số?"}
    C_CHK -- "yes" --> Q1["Đẩy vào Quarantined / Held\n(ReasonAmbiguous / ReasonUnparseable / ReasonMissingValue)"]
    C_CHK -- "no" --> D["Chặng S3: Resolver.Resolve()\n(Khớp mã SKU / Tên / Bí danh thực thể)"]
    D --> D_CHK{"Không tìm thấy hoặc\ntrùng nhiều thực thể?"}
    D_CHK -- "yes" --> Q2["Đẩy vào Quarantined / Held\n(ReasonUnknownEntity / ReasonAmbiguousEntity)"]
    D_CHK -- "no" --> E{"Kiểm tra Miền giá trị &\nCổng Toán Học (InRange / Sum == Total)"}
    E -- "Lệch toán học / Vượt trần" --> Q3["Đẩy vào Quarantined / Held\n(ReasonOutOfRange / MathMismatch)"]
    E -- "Khớp 100%" --> F["Khử trùng 3 Tầng: TR1 (Key) -> TR2 (Fingerprint) -> TR3 (settle() cửa sổ W)"]
    F -- "Trùng TR1/TR2" --> Q4["Bỏ qua an toàn (Duplicate Hit)"]
    F -- "Nghi trùng TR3 hoặc ID Conflict" --> Q5["Treo vào DispHeld (possible_duplicate / id_conflict)\nchờ người quyết KEEP_BOTH / MARK_DUPLICATE"]
    F -- "Sạch 100% (DispAccepted)" --> G["Lưu vào Kho Sự Thật (Facts)\n& Hòa giải Authority + Tolerance ở Catalog.Query()"]
    G --> H{"2 nguồn ngang Authority\nlệch quá Tolerance?"}
    H -- "yes" --> Q6["Đánh dấu Conflict (NeedsReview = true, Total = nil)"]
    H -- "no" --> I["Trả về Sự Thật Chuẩn (Verified Result + Evidence)"]
```

| Node trên Diagram | Vị trí Code thật trong `EAIS` (`path:line`) | Trạng thái |
|---|---|---|
| `Pre-condition: Pack & RLS` | `core/tenant/pack.go:149` (`Load`) & `platform/pgstore/store.go:45` (`Open`) | `OBSERVED` |
| `Chặng S2: Engine.Normalize()` | `data/normalization/engine.go:62` & `data/normalization/decimal.go:30` | `OBSERVED` |
| `Chặng S3: Resolver.Resolve()` | `data/entityresolution/resolver.go:93` | `OBSERVED` |
| `Ingestion Gate & InRange` | `data/ingestion/ingest.go:198` (`conformer.add`) | `OBSERVED` |
| `Khử trùng TR1 & TR2` | `execution/reports/tr12.go:31` (`tr12` & `idConflict`) | `OBSERVED` |
| `Khử trùng TR3 & Điểm bất động` | `execution/reports/tr3.go:28` (`settle` & `settleSlot`) | `OBSERVED` |
| `Hòa giải Authority & Tolerance` | `data/sourceoftruth/query.go:66` (`Catalog.Query`) | `OBSERVED` |
