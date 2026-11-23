# TỔNG HỢP TOÀN BỘ LUỒNG LÀM VIỆC ĐỘC LẬP TRÊN `/home/luannt/application/opensource/enterprise-ai-control-layer` (KHÔNG LỆ THUỘC `chat-crm` & `workgpt`)

> **Chốt Kiến Trúc Cốt Lõi:**
> Bạn hiểu **đúng 100%**:
> * **`workgpt` (`uat_workgpt_ai`)** và **`chat-crm`** chỉ là **nguồn cung cấp bài toán nghiệp vụ, tư duy schema sạch và kho dữ liệu thực tế (`152.894` bản ghi đã kéo về Local PostgreSQL `127.0.0.1:25433`)**.
> * Một khi đã lấy dữ liệu thật về máy local và đồng bộ/tiêu hóa qua lớp hợp đồng chuẩn, dự án **[/home/luannt/application/opensource/enterprise-ai-control-layer (EAIS)](file:///home/luannt/application/opensource/enterprise-ai-control-layer)** có **đầy đủ 100% môi trường làm việc độc lập**, tự chạy trọn vẹn **7 Trạm của Mindset Quân IT** mà **không hề phụ thuộc vào tiến trình hay code của `chat-crm` hay `workgpt`**!

---

## PHẦN 1. VÌ SAO `enterprise-ai-control-layer` HOÀN TOÀN ĐỘC LẬP (`ZERO RUNTIME DEPENDENCY`)?

Hãy nhìn ranh giới kiến trúc dưới đây để thấy cách `EAIS` đứng độc lập như một **Lõi Kiểm Soát AI Doanh Nghiệp (`Standalone Enterprise AI Control Layer`)**:

```mermaid
flowchart LR
    subgraph SOURCE_DATA ["1. NGUỒN DỮ LIỆU ĐÃ ĐÓNG BĂNG VỀ LOCAL (127.0.0.1:25433)"]
        UAT[("DB uat_workgpt_ai Local\n(160 bảng - 152.894 dòng)\n+ Tư duy Schema v6 từ chat-crm")]
    end

    subgraph SYNC_ADAPTER ["2. BỘ ĐỒNG BỘ & TIÊU HÓA 1 LẦN (ETL / DIGESTION ADAPTER)"]
        ETL["Đọc tin nhắn, khách hàng, báo giá, file\ntừ Local DB -> Chạy qua Normalizer + Cổng Toán học\n-> Nạp vào 13 bảng chuẩn của EAIS"]
    end

    subgraph EAIS_CORE ["3. MÔI TRƯỜNG ĐỘC LẬP 100%: /home/luannt/application/opensource/enterprise-ai-control-layer"]
        PG_EAIS[("13 Bảng Chuẩn PG17 của EAIS\n(RLS FORCE - Vai thường NOSUPERUSER)\nentities | facts | evidence_chunks\nreports | command_log | audit_traces")]
        PACK["Domain Pack (8 file YAML)\ntenants/<domain>/pack/\ndimensions | units | sources | statuses\nintents | templates | policies | pack"]
        PIPE["Đường ống 7 Trạm Quân IT (S0 -> S10)\nTrạm 1: Data Digestion (S2-S3, TR1-TR3, Reconciler)\nTrạm 2: Jev/Kev Router & Clarification (S4-S5)\nTrạm 3: Hybrid Search 5 Lớp (S6)\nTrạm 4: Context Builder & Conflicts (S7)\nTrạm 5: MCP Calculator & C0..C7 ReadBack Verify\nTrạm 6: Template/LLM (S8) + Khóa số 6 chiều (S9)\nTrạm 7: White-box AuditTrace (S10) -> Tinker/Roboflow"]
        PG_EAIS <--> PIPE
        PACK --> PIPE
    end

    SOURCE_DATA --> SYNC_ADAPTER --> PG_EAIS
```

### Ba lý do giúp bạn chỉ cần mở duy nhất repo `enterprise-ai-control-layer` để làm việc từ nay về sau:
1. **Dữ liệu thật đã nằm ngay trên PostgreSQL 17 Local (`127.0.0.1:25433`):**
   * Toàn bộ `92.356` tin nhắn, `2.391` khách hàng, `6.816` file, `1.189` log rủi ro, `653` cuộc gọi của `uat_workgpt_ai` đã được xuất ra file [uat_workgpt_ai_postgres.sql](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/local_db/uat_workgpt_ai_postgres.sql) và chạy sẵn trên container `uat-workgpt-local-pg` (`127.0.0.1:25433`) với role thường `workgpt_app` (`NOSUPERUSER NOBYPASSRLS`).
   * Bạn không bao giờ cần kết nối lại về server `10.0.1.160` hay `10.0.1.130` nữa.
2. **Tinh hoa Schema & Invariants của `chat-crm` và `workgpt` đã được đúc rút thành Hợp đồng Dữ liệu (`Data Contract`):**
   * Từ `chat-crm` (`application/schema/*.sql`): Ta lấy quy tắc tách 3 danh tính (`portal_accounts` $\ne$ `provider_connections` $\ne$ `provider_contacts`), quy tắc `message_seq` đơn điệu theo room, quy tắc khử trùng 3 hướng (`INBOUND/OUTBOUND/ECHO`), và hợp đồng callback AI bất đồng bộ ([AI-REPLY-CALLBACK.md](file:///home/luannt/application/chat-crm/application/docs/technical/AI-REPLY-CALLBACK.md) khớp trực tiếp với [cmd/chatbridge](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge)).
   * Từ `workgpt` (`uat_workgpt_ai` + 2 repo `130`): Ta lấy 12 luồng nghiệp vụ doanh nghiệp thực tế (Tiêu hóa SĐT/Danh thiếp, Bóc tách Đơn hàng & Bảng giá, Kiểm toán rủi ro `churn_risk / complaint / bot_no_reply`, Định tuyến `Jev/Kev /v1/systemone`, Tìm kiếm lai `RRF + Cliff Filter`) để nạp thành **Domain Pack và Test/Eval Suites ngay bên trong `EAIS`**.
3. **13 Bảng Lõi của `enterprise-ai-control-layer` ([data/pgstore/migrations/001_init.sql](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/pgstore/migrations/001_init.sql)) đủ sức biểu diễn mọi ngành nghề:**
   * Dù là *Ngành Xây dựng Công trường* (`tenants/construction`) hay *Ngành Thương mại Đa kênh Chat-CRM* (`tenants/omnichannel_crm`), khi đi vào `EAIS` thì:
     * Khách hàng, Sản phẩm, Đơn hàng, Dự án, Hạng mục $\longrightarrow$ đều là **`entities`** (có cha–con, alias, scope).
     * Đơn giá, Số lượng, Phí ship, Tổng tiền đơn, Số điện thoại, Khối lượng bê tông, Số lít dầu $\longrightarrow$ đều là **`facts`** (có `Value{Number, Unit, Approx}`, `Dimension`, `Period`, `Authority`, `EffectiveFrom/To`, `SupersededBy`, `Status`).
     * Đoạn tin nhắn tư vấn, File PDF chính sách, Bảng giá Excel, Nội dung cuộc gọi $\longrightarrow$ đều là **`evidence_chunks`** (có vector embedding, chỉ mục từ khóa IDF, phân quyền `Classification`, thời hạn hiệu lực `AsOf`).
     * Lệnh tạo đơn, Duyệt chi, Gộp khách, Tạo phiếu CSKH $\longrightarrow$ đều đi qua **`command_log`** & **`audit_events`** (`C0 -> C7` có `ReadBack Verify`).

---

## PHẦN 2. ÁNH XẠ DỮ LIỆU ĐÃ SYNC Ở LOCAL VÀO 13 BẢNG CHUẨN CỦA `enterprise-ai-control-layer`

Để `enterprise-ai-control-layer` làm việc trực tiếp trên tập dữ liệu `152.894` dòng của `uat_workgpt_ai` (theo chuẩn sạch của `chat-crm`) mà không cần phụ thuộc schema cũ, ta ánh xạ dữ liệu qua **Bộ Chuyển Đổi Tiêu Hóa (`Digestion Sync Adapter`)** vào thẳng cấu trúc của `EAIS`:

| Nguồn từ Local DB (`uat_workgpt_ai` + chuẩn `chat-crm`) | Đi qua Trạm Tiêu Hóa nào của `EAIS`? | Đổ vào Bảng Chuẩn nào của `EAIS` ([001_init.sql](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/pgstore/migrations/001_init.sql))? | Dữ liệu cụ thể được lưu trong `EAIS` |
| :--- | :--- | :--- | :--- |
| `organizations` (`2`), `zalo_workgpt_customer` (`117`), `zalo_workgpt_account_and_bot` (`306`) | **Trạm 0 (`S0–S1`):** Chuẩn hóa Tenant, Actor, Role, Scope & bật `RLS FORCE` | `tenant_id` trên toàn bộ 13 bảng + cấu hình Actor/Role | Cô lập cứng từng doanh nghiệp thuê bao; gán quyền `Role` (Owner, Manager, Sale Agent, Customer). |
| `zalo_workgpt_user_chat` (`2.391`) + Sản phẩm bóc từ tin nhắn (`TA134`, `Đũa nấu 40cm`, `Đũa nấu 30cm`) | **Trạm 1.3 (`S3 Entity Resolution`):** Chuẩn hóa tên, mã SKU, biệt danh, quan hệ cha–con (`Đũa nấu` $\rightarrow$ `30cm`, `40cm`) | Bảng **`entities`** (và danh mục `entities` trong Pack) | Mỗi khách hàng (`khach_anh_tri`), mỗi mặt hàng (`sp_dua_nau_40cm`, `sp_ao_ta134`), mỗi kênh bán (`kenh_zalo`, `kenh_messenger`) là 1 `Entity` chuẩn. |
| `92.356` tin nhắn trong `zalo_workgpt_messages` (`3.323` tin đơn hàng/báo giá + `2.654` tin SĐT + `206` danh thiếp) | **Trạm 1.1 (`TR1–TR3 Dedup`) + Trạm 1.2 (`S2 Vietnamese Normalizer`) + Trạm 1.5 (`Math Gate` $\sum = \text{Total}$) + Trạm 1.6 (`Source of Truth Reconciler`)** | 1. Bảng **`reports`** *(nhật ký báo cáo/tin nhắn đã nhận & khử trùng `TR1–TR3`)*<br>2. Bảng **`facts`** *(số liệu đã qua Cổng Toán học `VERIFIED` hoặc đang tranh chấp `CONTESTED`)* | • `Fact`: `(Subject: "khach_anh_tri", Dimension: "tong_tien_don", Value: 520000 VND, EvidenceID: "msg_92966", Status: VERIFIED)`<br>• `Fact`: `(Subject: "sp_ao_ta134", Dimension: "don_gia", Value: 100000 VND, EvidenceID: "msg_90962")`<br>• Các tin nhắn lệch tổng tiền ($\text{Hàng} + \text{Ship} \ne \text{Tổng}$) bị chặn ở `reports` với trạng thái `HELD`. |
| `140` PDF, `53` XLSX, `98` DOCX (`google_storage_upload`), `39` Google Sheets (`customer_document`), `73` tin ghim (`pinned_messages`), `131` prompts | **Trạm 1.4B (`Borderless Table Parser` + `Cross-Foot Math Gate`) & Trạm 3 (`Chunker & Indexer`)** | Bảng **`evidence_documents`** & **`evidence_chunks`** *(kèm `embeddings` & thống kê `bigram` khôi phục dấu)* | Các đoạn quy định đổi trả, chính sách phí ship, bảng giá sản phẩm kèm thời hạn hiệu lực (`effective_from`, `effective_to`, `superseded_by`) và mức bảo mật (`classification`). |
| Các lệnh Chốt đơn, Duyệt hoàn tiền, Gộp hồ sơ khách trùng SĐT, Tạo phiếu CSKH từ `1.189` ca `audit_messages` | **Trạm 5.2 (`C0 -> C7 Controlled Command Executor` có `ReadBack Verify`)** | Bảng **`commands` / `command_log`** + Bảng nghiệp vụ (`disbursements` / `orders`) + **`audit_events`** | Lưu khóa `command_id` chống chạy đúp, số tiền tự tính lại từ `sourceoftruth`, trạng thái `PENDING_APPROVAL` / `EXECUTED`, và kết quả đọc ngược `ReadBack Verify`. |
| Mọi lượt người dùng hỏi đáp qua `Engine.Ask` (`S0 -> S10`) | **Trạm 2 (`Router`) $\rightarrow$ Trạm 3 (`Hybrid RAG`) $\rightarrow$ Trạm 4 (`Context Builder`) $\rightarrow$ Trạm 6 (`S8 + S9 Khóa số 6 chiều`) $\rightarrow$ Trạm 7 (`S10`)** | Bảng **`audit_traces`** *(Nhật ký hộp trắng bất biến)* | Lưu trọn vẹn dấu vết từng bước `S0..S10` của mỗi câu hỏi để kiểm toán và xuất `Golden Dataset` đi Fine-tune trên **Tinker**. |

---

## PHẦN 3. TỔNG HỢP TẤT CẢ CÁC LUỒNG CHẠY BÊN TRONG `/home/luannt/application/opensource/enterprise-ai-control-layer`

Khi bạn mở workspace `/home/luannt/application/opensource/enterprise-ai-control-layer`, toàn bộ hệ thống vận hành qua **5 Luồng Lõi (`5 Core Execution Pipelines`)** sau đây:

### Luồng 1: Luồng Khởi tạo Cấu hình Ngành (`Domain Pack Loader` — 8 File YAML)
* **Vị trí code:** [core/pack/loader.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pack/loader.go)
* **Cấu trúc 8 file YAML cho một ngành (ví dụ `tenants/construction/pack/` hoặc thêm mới `tenants/omnichannel_crm/pack/`):**
  1. `pack.yaml`: Khai báo tên ngành, ngôn ngữ (`vi`), ngưỡng `rerank_thresholds (model, min_score, chunk_floor, min_ratio)`, cờ `hybrid_retrieval`, `answer_model`.
  2. `dimensions.yaml`: Khai báo mọi chiều số liệu (ví dụ: `don_gia`, `so_luong`, `tien_hang`, `phi_ship`, `chiet_khau`, `tong_tien_don`, `so_dien_thoai`) kèm từ khóa nhận diện và dung sai `tolerance`.
  3. `units.yaml`: Khai báo đơn vị chuẩn và hệ số quy đổi (`đ`, `vnd`, `k` = $10^3$, `cành` = $10^3$, `triệu`/`tr`/`củ` = $10^6$, `đôi`, `cái`, `hộp`).
  4. `sources.yaml`: Khai báo thang thẩm quyền nguồn sự thật (`Authority`: `erp_contract = 100`, `manager_notice = 80`, `sale_chat = 60`, `customer_chat = 30`).
  5. `statuses.yaml`: Khai báo các trạng thái vòng đời thực thể/đơn hàng.
  6. `intents.yaml`: Khai báo các mẫu ý định câu hỏi và luật định tuyến.
  7. `templates.yaml`: Khai báo các khung câu trả lời tất định (`0` gọi LLM cho `RouteStructuredFact`) và mẫu câu hỏi làm rõ (`RouteClarification`).
  8. `policies.yaml`: Khai báo quyền RBAC theo từng `Role`, hạn mức phê duyệt lệnh `C0..C7`, và mức phân loại bảo mật `Classification`.

---

### Luồng 2: Luồng Tiêu Hóa Báo Cáo / Tin Nhắn & Đối Soát Nguồn Sự Thật (`Trạm 1: Data Digestion & Reconciliation`)
* **Điểm vào API / Hàm Go:**
  * `POST /v1/reports` $\rightarrow$ [execution/reports/service.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/service.go) (`Service.Submit`)
  * `POST /v1/evidence` $\rightarrow$ [data/ingestion/service.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/ingestion/service.go) (`Service.Ingest`)
* **Trình tự xử lý tất định bên trong:**
  1. **Khử trùng 3 tầng (`TR1 / TR2 / TR3`):** Kiểm tra `MessageID` (`TR1`) $\rightarrow$ Kiểm tra `ContentHash` trong cửa sổ 5 phút (`TR2`) $\rightarrow$ Xử lý báo cáo sửa lại trong cùng ngày (`TR3`: đánh dấu bản cũ `Superseded`).
  2. **Chuẩn hóa tiếng Việt (`S2`):** Gọi [data/normalization/vietnamese.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/vietnamese.go) tách mọi con số, đơn vị, kỳ thời gian và cờ xấp xỉ `Approx`.
  3. **Phân giải thực thể (`S3`):** Gọi [data/entityresolution/resolver.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go) khớp tên thực thể về `CanonicalID`.
  4. **Cổng Đối Soát Toán Học & Hòa Giải (`settle` + `Reconciler`):** Kiểm tra phương trình cân bằng ($\sum \text{con} == \text{Total}$) và gọi [data/sourceoftruth/reconciler.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go) phân xử theo `Authority` & `Tolerance` $\rightarrow$ Lưu vào bảng `facts` (`VERIFIED` hoặc `CONTESTED`).

---

### Luồng 3: Luồng Hỏi Đáp 11 Bước `S0 -> S10` (`Trạm 2 -> Trạm 6: Engine.Ask`)
* **Điểm vào API / Hàm Go:**
  * `POST /v1/ask` $\rightarrow$ [core/pipeline/ask.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L105-L450) (`Engine.Ask`)
* **Trình tự 11 bước khép kín trong `Engine.Ask`:**
  * **`S0–S1` ([security/auth/authorizer.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/security/auth/authorizer.go)):** Kiểm tra danh tính, vai trò, phạm vi `Scope` và khóa phiên PostgreSQL `RLS FORCE`.
  * **`S2` ([data/normalization/vietnamese.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/vietnamese.go)):** Chuẩn hóa số, đơn vị, ngày tháng và chiều chỉ số (`AsksOf`) trong câu hỏi.
  * **`S3` ([data/entityresolution/resolver.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go)):** Tìm thực thể được hỏi; phát hiện nếu từ khóa là thực thể cha mơ hồ chứa nhiều thực thể con.
  * **`S4` ([intelligence/intent/detector.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/intent/detector.go)) & [intelligence/models/decide.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/models/decide.go):** Tách tín hiệu câu hỏi `QuerySignals` (toán tử gộp `SUM/DIFF/RATIO`, câu hỏi xác nhận Đúng/Sai `ConfirmationQuestion`) + gọi SLM quyết định có kiểu (`typed_questions`).
  * **`S5` ([intelligence/router/router.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/router/router.go)):**
    * Nếu mơ hồ / thiếu tham số $\rightarrow$ Trả ngay `RouteClarification` (hỏi lại người dùng).
    * Nếu hỏi số liệu chuẩn $\rightarrow$ Lái sang `RouteStructuredFact`.
    * Nếu là câu hỏi xác nhận có gài số (*"...600k đúng không?"*) $\rightarrow$ Kích hoạt `Confirmation Gate` fail-closed (so với số thật, sai thì khóa cứng mở đầu bằng `"Không."`).
  * **`S6` ([intelligence/rag/rag.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/rag.go) & [semantic.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/semantic.go)):**
    * Chạy Tìm kiếm Lai 5 lớp: Tiền lọc 4 chiều (`Tenant + Role + Scope + Hiệu lực thời gian AsOf`) $\rightarrow$ Khôi phục dấu tiếng Việt (`restoreDiacritics`) $\rightarrow$ `IDF + Vector Cosine` $\rightarrow$ trộn `RRF (k=60)` $\rightarrow$ `Reranker` $\rightarrow$ cắt vách đá `MinScore + ChunkFloor/MinRatio` $\rightarrow$ mở rộng bảng `extendTableWindow`.
  * **`S7` (`Context Builder` trong `ask.go`):** Lắp ráp `ContextPackage` từ `sourceoftruth` (`Facts` đã lọc theo chiều `AsksOf`) + `EvidenceChunks` + phép tính gộp tất định (`computeAggregate`) + phát hiện mâu thuẫn đa nguồn (`Conflicts`).
  * **`S8` (`Answer Generation` trong `ask.go`):**
    * Với `RouteStructuredFact`: Điền thẳng vào khung `Template` (`0` gọi LLM).
    * Với `RouteKnowledgeRAG / RouteHybrid`: Trích nguyên văn (`Extractive`) hoặc gọi `AnswerModel` (`LLM Temp=0`) sinh câu trả lời kèm mã trích dẫn `[EvidenceID]` và danh sách `Claims`.
  * **`S9` ([reliability/validation/validator.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/validation/validator.go)):**
    * **Cửa Từ Khóa Số Liệu 6 Chiều:** Bộ đếm số độc lập `CountNumbers` quét bề mặt văn bản + `BindClaims` đối chiếu từng con số với `ContextPackage` trên cả 6 chiều (`Number, Unit, Subject, Dimension, Period, Approx`) + chặn rò rỉ `Secret`. Sai bất kỳ chiều nào $\rightarrow$ chặn đứng (`StatusBlockedValidation`).
  * **`S10` ([reliability/audit/logger.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/audit/logger.go)):** Ghi bản ghi hộp trắng `AuditTrace` vào PostgreSQL.

---

### Luồng 4: Luồng Thực Thi Hành Động Ghi 8 Chốt Có Đọc Ngược Kiểm Chứng (`Trạm 5.2: C0 -> C7`)
* **Điểm vào API / Hàm Go:**
  * `POST /v1/commands` $\rightarrow$ [execution/commands/executor.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/commands/executor.go) (`Executor.Execute`)
* **8 chốt tất định:**
  * `C0–C1`: Xác thực Actor & Kiểm quyền kép (`Role + Scope`).
  * `C2`: Kiểm tra khóa chống chạy trùng `Idempotency Key (command_id)`.
  * `C3`: **Tự tính lại giá trị số từ `sourceoftruth`** (không bao giờ tin số tiền do LLM truyền vào lệnh).
  * `C4`: Kiểm tra trần phê duyệt (`Approval Limit` — vượt trần thì treo `PENDING_APPROVAL`).
  * `C5`: Ghi Atomic 3 bảng trong 1 Transaction PostgreSQL.
  * `C6`: **`ReadBack Verify`** (Mở một Transaction mới tinh đọc ngược dòng vừa ghi từ PostgreSQL lên để đối chiếu khớp 100%).
  * `C7`: Trả biên nhận thực thi đã xác nhận.

---

### Luồng 5: Cầu Nối Webhook Chat Đa Kênh (`cmd/chatbridge`)
* **Vị trí code:** [cmd/chatbridge/main.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/main.go) và [cmd/chatbridge/kiem_so.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/cmd/chatbridge/kiem_so.go)
* **Nhiệm vụ:** Nhận webhook câu hỏi bất đồng bộ từ bất kỳ hệ thống chat nào bên ngoài (đã tương thích sẵn với giao thức `CHAT_AI_DISPATCH_URL` $\rightarrow$ `POST /v1/ai/replies` của `chat-crm`), gọi vào `EAIS`, kiểm tra khóa số liệu bằng `kiem_so.go` rồi bắn callback trả lời về kênh chat.

---

## PHẦN 4. KẾ HOẠCH HÀNH ĐỘNG NGAY BÂY GIỜ TRÊN `/home/luannt/application/opensource/enterprise-ai-control-layer`

Bây giờ mọi mảnh ghép đã hội tụ về **đúng 1 nơi duy nhất** là `/home/luannt/application/opensource/enterprise-ai-control-layer` cùng với **Local PostgreSQL 17 (`127.0.0.1:25433/uat_workgpt_ai`)**.

Thứ tự 4 bước để bạn tiếp tục làm việc trực tiếp trên `enterprise-ai-control-layer`:

1. **Bước 1 — Dựng `Domain Pack` thứ hai trong EAIS (`tenants/workgpt_crm/pack/`):**
   * Bên cạnh `tenants/construction/pack/` (mẫu ngành xây dựng đã có sẵn), tạo `tenants/workgpt_crm/pack/` (8 file YAML) định nghĩa các chiều số liệu đơn hàng/báo giá/SĐT/SLA rút ra từ `uat_workgpt_ai` và `chat-crm`.
2. **Bước 2 — Viết CLI/Adapter `Data Digestion` trong EAIS tiêu hóa dữ liệu từ Local DB `127.0.0.1:25433/uat_workgpt_ai` vào 13 bảng của EAIS:**
   * Đọc trực tiếp từ bảng `zalo_workgpt_messages` (`92.356` dòng) trên `127.0.0.1:25433`, cho chảy qua [data/normalization/vietnamese.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/vietnamese.go) + Cổng Đối Soát Toán Học ($\text{Tiền hàng} + \text{Ship} == \text{Tổng tiền}$) + Khử trùng `TR1–TR3` để nạp vào các bảng `entities`, `reports`, `facts`, `evidence_chunks` của `EAIS` (và cập nhật ngược vào các bảng `crm_persons`, `crm_products`, `crm_orders` trên DB local).
3. **Bước 3 — Chạy Bộ Kiểm Thử & Đánh Giá (`Evals`) 7 Trạm Quân IT trên Dữ Liệu Thật:**
   * Chạy `Engine.Ask` (`S0 -> S10`) và `Executor.Execute` (`C0 -> C7`) ngay trên dữ liệu vừa tiêu hóa từ `uat_workgpt_ai`, kiểm chứng:
     * Cổng Toán Học chặn đơn cộng sai tiền (`HELD`).
     * Router hỏi lại khi câu hỏi mơ hồ (`RouteClarification`) và bác bỏ câu hỏi gài số sai (`Confirmation Gate`).
     * Hybrid Search 5 lớp khôi phục dấu tiếng Việt và lọc văn bản theo thời gian hiệu lực (`AsOf`).
     * Cửa từ `S9 Validator` khóa chặt 6 chiều số liệu ở đầu ra.
4. **Bước 4 — Chạy Cổng Kiểm Thử & Đột Biến của EAIS:**
   * Tuân thủ luật máy: `GOMAXPROCS=2 go test -p 2 ./...` để đảm bảo toàn bộ 2.475+ bài test hiện hữu của `EAIS` vẫn xanh 100% cùng với bộ dữ liệu và luồng mới!

---

## PHỤ LỤC: DANH MỤC 8 TÀI LIỆU ĐẶC TẢ ĐÃ HOÀN TẤT ĐỂ BẠN TRA CỨU BẤT CỨ LÚC NÀO

Toàn bộ kho tri thức nghiên cứu, giải phẫu code và thiết kế luồng đã nằm gọn tại `/home/luannt/application/opensource/audit-ai-flow-enterprise/`:
1. [STATION_BY_STATION_MASTER_BLUEPRINT.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/STATION_BY_STATION_MASTER_BLUEPRINT.md) (`956 dòng`): Giải phẫu sâu từng công thức, thuật toán, struct và bảng chân trị của toàn bộ **Trạm 0 $\rightarrow$ Trạm 7** theo Mindset Quân IT.
2. [EAIS_100_PERCENT_FLOW_ANATOMY.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/EAIS_100_PERCENT_FLOW_ANATOMY.md) (`345 dòng`): Giải phẫu 100% mã nguồn của `enterprise-ai-control-layer` (`S0–S10`, `TR1–TR3`, `C0–C7`, 13 bảng PG17 `RLS FORCE`, 8 file YAML).
3. [ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md): Phân tích 6 Case Study doanh nghiệp điển hình, 7 DNA sống còn và ma trận hợp nhất `uat_workgpt_ai` + `130` + `EAIS`.
4. [TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md): Đặc tả 12 Luồng Kiểm Soát phủ kín 10 phân hệ (`160` bảng) của một Tenant doanh nghiệp.
5. [CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md): Mapping chi tiết bảng–cột từ `uat_workgpt_ai` sang `chat-crm` (Schema v6), phân tích Gap 2 chiều và quy trình đồng bộ 7 bước.
6. [UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md) & [UNIVERSAL_AI_BASE_ARCHITECTURE.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/UNIVERSAL_AI_BASE_ARCHITECTURE.md): Báo cáo kiểm toán số liệu `uat_workgpt_ai` và thiết kế kiến trúc Base 5 tầng.
7. [README.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/README.md) & [ENTERPRISE_AI_PLAYBOOK.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ENTERPRISE_AI_PLAYBOOK.md): Tổng quan toàn bộ lý thuyết Quân IT và giải phẫu 2 repo `130`.
8. [EAIS_STANDALONE_MASTER_WORKFLOW.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/EAIS_STANDALONE_MASTER_WORKFLOW.md) *(Tài liệu này)*: Bản đồ tổng hợp để làm việc độc lập 100% trên `/home/luannt/application/opensource/enterprise-ai-control-layer`.
