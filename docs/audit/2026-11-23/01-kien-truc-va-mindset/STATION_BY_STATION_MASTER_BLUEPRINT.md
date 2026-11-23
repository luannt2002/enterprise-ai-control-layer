# ĐẶC TẢ KỸ THUẬT CHUYÊN SÂU TOÀN DIỆN (DEEP-DIVE BLUEPRINT): GIẢI PHẪU 100% CÁC TRẠM AI DOANH NGHIỆP TỪ GỐC ĐẾN NGỌN

> **Tài liệu này là Bản Thiết Kế Gốc (Master Engineering Blueprint)** giải phẫu tới từng công thức toán học, từng cấu trúc dữ liệu (`struct` / `SQL schema`), từng nhánh thuật toán, từng bảng chân trị chặn lỗi (`Fail-Closed Truth Table`), và ánh xạ 1-1 vào:
> 1. **Mindset ứng dụng AI thực chiến của Quân IT** (`https://www.youtube.com/watch?v=RNU7WCBjyT0`)
> 2. **Dữ liệu thật 100% trên cụm PostgreSQL `10.0.1.160:5432/uat_workgpt_ai`** (`160` bảng, `92.356` tin nhắn, `6.816` file, `653` cuộc gọi)
> 3. **2 Repo Production trên Server `10.0.1.130`** ([admin_workgpt_dev](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev) & [ragbot](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot))
> 4. **Hệ thống Lõi Kiểm Soát AI Doanh Nghiệp Go 1.26** ([enterprise-ai-control-layer (EAIS)](file:///home/luannt/application/opensource/enterprise-ai-control-layer))

---

## MỤC LỤC TỔNG THỂ CÁC TRẠM

* **PHẦN MỞ ĐẦU:** Tư duy gốc của Quân IT — Vì sao 95% dự án AI doanh nghiệp thất bại và Quy luật "Kẹp bánh mì" (*Deterministic Sandwich*).
* **NHÁNH A — LUỒNG NẠP & TIÊU HÓA DỮ LIỆU (`WRITE / DATA DIGESTION PATH`)**
  * **TRẠM 0:** Cổng Thu Nhận Đa Kênh, Phong Bì Chuẩn Hóa & Cô Lập Đa Thuê Bao (`Trạm 0.1` $\rightarrow$ `Trạm 0.3`)
  * **TRẠM 1:** `Data Digestion` — Tiêu Hóa Dữ Liệu Phi Cấu Trúc & Cổng Đối Soát Toán Học (`Trạm 1.1` $\rightarrow$ `Trạm 1.6`)
* **NHÁNH B — LUỒNG HỎI ĐÁP, SUY LUẬN & HÀNH ĐỘNG (`READ / QUERY & ACTION PATH`)**
  * **TRẠM 2:** `Jev/Kev SLM Router` — Bộ Định Tuyến Quyết Định & Cổng Hỏi Lại Khi Mơ Hồ (`Trạm 2.1` $\rightarrow$ `Trạm 2.4`)
  * **TRẠM 3:** `Vector Embedding + Hybrid Semantic Search` — Tìm Kiếm Lai 5 Lớp Có Tiền Lọc Cứng (`Trạm 3.1` $\rightarrow$ `Trạm 3.5`)
  * **TRẠM 4:** `Context Builder (RAG)` — Lắp Ráp Gói Sự Thật Đa Nguồn & Phát Hiện Xung Đột (`Trạm 4.1` $\rightarrow$ `Trạm 4.3`)
  * **TRẠM 5:** `MCP Tools & Controlled Actions` — Công Cụ Tính Toán Tất Định & Thực Thi Lệnh Có Kiểm Chứng Đọc Ngược (`Trạm 5.1` $\rightarrow$ `Trạm 5.2`)
  * **TRẠM 6:** `LLM + Deterministic Sidecars & Fidelity Guards` — Diễn Đạt Đầu Ra, Khóa Số Liệu 6 Chiều & Hậu Kiểm Chạy Nền (`Trạm 6.1` $\rightarrow$ `Trạm 6.4`)
* **NHÁNH C — LUỒNG TỰ HỌC & TINH CHỈNH MÔ HÌNH (`FEEDBACK & FINE-TUNING LOOP`)**
  * **TRẠM 7:** `White-box Trace & Domain Fine-tuning` — Thu Hoạch Nhật Ký Hộp Trắng, Fine-tune SLM Bằng `Tinker` & Computer Vision `YOLO` Bằng `Roboflow` (`Trạm 7.1` $\rightarrow$ `Trạm 7.3`)
* **PHẦN THỰC THI:** Thứ tự đặt bút code từng file từ con số 0 & Cách ghép trực tiếp `uat_workgpt_ai` vào `enterprise-ai-control-layer`.

---

## PHẦN MỞ ĐẦU: TƯ DUY GỐC CỦA QUÂN IT — QUY LUẬT "BÁNH MÌ KẸP TẤT ĐỊNH" (`DETERMINISTIC SANDWICH`)

### 1. Hai cực đoan làm chết dự án trong doanh nghiệp
1. **Cực đoan 1 — Phần mềm truyền thống thuần túy (`100% if/else`):**
   * Phần mềm truyền thống chỉ hiểu nhị phân `True (100%)` hoặc `False (0%)`.
   * Nhưng dữ liệu con người sinh ra hàng ngày trong doanh nghiệp (tin nhắn Zalo công trường báo số lít dầu, tin nhắn sale chốt đơn đũa nấu, bảng báo giá PDF không kẻ khung, câu hỏi viết tắt không dấu của sếp) luôn nằm ở **"Vùng xám 95%"** (*95% có vẻ là ý A, nhưng cách viết lệch đi 5%*).
   * Trong code truyền thống: `if (input == A)` gặp dữ liệu `95% giống A` vẫn trả về `False` $\rightarrow$ Hệ thống từ chối xử lý, bắt con người phải ngồi nhập liệu bằng tay từ Zalo/PDF vào ERP/CRM.
2. **Cực đoan 2 — "Máy giặt AI / Slap AI" (`100% giao phó cho LLM`):**
   * Đổ nguyên đống tin nhắn Zalo và file PDF vào Vector DB hoặc nhét thẳng vào prompt của GPT-4/Claude rồi bảo LLM tự đọc, tự cộng tiền, tự trả lời khách, tự ghi vào DB.
   * **Hậu quả:** LLM là cỗ máy đoán từ tiếp theo theo xác suất ($\arg\max P(w_t \mid w_{<t})$). Độ chính xác `95%` ở mỗi bước nhân qua 5 bước chuỗi sẽ tụt xuống $0.95^5 \approx 77.3\%$. Trong môi trường doanh nghiệp có **cam kết SLA và trách nhiệm tài chính/pháp lý**, báo sai giá 1 đơn hàng hay cộng thiếu 1 dòng trong báo cáo tài chính là phải đền tiền thật.

### 2. Kiến trúc chuẩn Quân IT: Kẹp AI ở giữa các Cổng Tất Định (`Deterministic Gates`)
Nguyên lý bất di bất dịch xuyên suốt cả 7 trạm dưới đây là:
* **Dùng AI (SLM / Vector / LLM / YOLO) ở nơi dữ liệu là ngôn ngữ/hình ảnh mờ (`Vùng xám 95%`)** để kéo `95%` đó về một **Cấu trúc Định kiểu (`Typed Struct`)**.
* **Ngay lập tức dùng Code Phần Mềm Tất Định (`100% Deterministic Code & Math`)** để kiểm toán cấu trúc đó ($\sum \text{con} == \text{Total}$, kiểm tra 6 chiều số liệu, kiểm tra quyền RLS, đọc ngược DB `ReadBack Verify`).
* Nếu phép kiểm tất định báo `PASS (100%)` $\rightarrow$ Cho đi tiếp. Nếu báo `FAIL` $\rightarrow$ **Chặn đứng (`Fail-Closed`)**, đẩy sang luồng hỏi lại (`Clarification`) hoặc tạm giam (`Held/Quarantine`).

---

# NHÁNH A — LUỒNG NẠP & TIÊU HÓA DỮ LIỆU (`WRITE / DATA DIGESTION PATH`)

---

## TRẠM 0: CỔNG THU NHẬN ĐA KÊNH, PHONG BÌ CHUẨN HÓA & CÔ LẬP ĐA THUÊ BAO (`INGESTION GATEWAY & RLS AUTH`)

### 0.1. Bài toán thực tế trên `uat_workgpt_ai`
Khi kiểm toán bảng `zalo_workgpt_messages` (`92.356` dòng) trên `10.0.1.160:5432/uat_workgpt_ai`, ta thấy dữ liệu đầu vào bị phân mảnh và bẩn ngay từ tên kênh và loại tin nhắn:
* Cột `channel_type` có **12 giá trị lộn xộn hoa/thường**: `'chat'`, `'CHAT'`, `'zalo'`, `'ZALO'`, `'web'`, `'webbot'`, `'messenger'`, `'facebook'`, `'telegram'`, `'viber'`, `'whatsapp'`, `'api'`.
* Cột `msg_type` chứa cả dữ liệu rác: `'text'`, `'TEXT'`, `'image'`, `'file'`, `'CONTACT_CARD'`, `'sticker'`, và cả chuỗi lỗi `'payment 1.7 million '` bị ghi nhầm vào cột `msg_type`!
* Ngoài tin nhắn text, dữ liệu doanh nghiệp còn nằm ở:
  * `zalo_workgpt_google_storage_upload` (`6.816` file: `140` PDF, `53` Excel `.xlsx`, `98` Word `.docx`, `5.371` ảnh, `148` audio `.webm/.m4a`).
  * `zalo_workgpt_customer_document` (`39` link Google Sheets / Google Docs).
  * `zalo_workgpt_call_logs` (`653` cuộc gọi Zalo, `141` cuộc có URL file ghi âm).

Nếu không có **Trạm 0** làm phẳng và làm sạch ngay ở cửa ngõ, mọi trạm phía sau sẽ phải viết 12 bộ `if/else` cho 12 kênh khác nhau.

---

### Trạm 0.1 — Chuẩn hóa Phong bì Sự kiện (`Unified Event Envelope`)

#### 1. Cấu trúc dữ liệu chuẩn (`Struct / Schema`)
Mọi nguồn dữ liệu (dù là 1 tin nhắn Zalo, 1 dòng thay đổi trên Google Sheet, 1 file PDF upload, hay 1 cuộc gọi kết thúc) khi đi qua Adapter của Trạm 0.1 đều phải được bọc vào đúng một cấu trúc `UnifiedEventEnvelope` duy nhất:

```go
type ChannelKind string
const (
    ChannelZaloOA       ChannelKind = "zalo_oa"
    ChannelZaloPersonal ChannelKind = "zalo_personal"
    ChannelMessenger    ChannelKind = "messenger"
    ChannelWebchat      ChannelKind = "webchat"
    ChannelFileUpload   ChannelKind = "file_upload"
    ChannelGoogleSheet  ChannelKind = "google_sheet"
    ChannelCallLog      ChannelKind = "call_log"
)

type ContentKind string
const (
    ContentText        ContentKind = "text"
    ContentContactCard ContentKind = "contact_card"
    ContentDocument    ContentKind = "document" // PDF, XLSX, DOCX, Sheet
    ContentImage       ContentKind = "image"
    ContentAudio       ContentKind = "audio"
    ContentNoise       ContentKind = "noise"    // Sticker, emoji rỗng, реакt
)

type UnifiedEventEnvelope struct {
    EventID        string            // Mã định danh duy nhất từ nguồn (vd: "zalo_msg_92966")
    TenantID       string            // Mã công ty/thuê bao (bắt buộc cho RLS)
    ScopeID        string            // Mã phòng ban / chi nhánh / nhóm chat / project
    Channel        ChannelKind       // Đã chuẩn hóa chữ thường (không còn 'CHAT' vs 'chat')
    ContentKind    ContentKind       // Đã phân loại sạch
    ConversationID string            // Mã luồng hội thoại
    SenderID       string            // ID người gửi trên kênh
    SenderRole     string            // "customer" | "sale_agent" | "manager" | "system_bot"
    SenderName     string            // Tên hiển thị (vd: "Anh Trí")
    RawText        string            // Nội dung chữ thô (UTF-8 NFC chuẩn)
    Attachments    []AttachmentMeta  // Danh sách file đính kèm (URL, MimeType, Size, SHA256)
    OccurredAt     time.Time         // Thời điểm sự kiện xảy ra thật ngoài đời (AsOf)
    IngestedAt     time.Time         // Thời điểm hệ thống nhận sự kiện
    RawPayload     map[string]any    // Giữ nguyên JSON gốc để đối chiếu hộp trắng
}
```

#### 2. Thuật toán làm sạch tại Trạm 0.1
1. **Chuẩn hóa bảng mã Unicode (`UTF-8 NFC`):** Tiếng Việt trên Zalo/iOS/Windows hay bị trộn giữa Unicode dựng sẵn (`NFC`) và Unicode tổ hợp (`NFD` — chữ `a` và dấu `´` nằm rời thành 2 ký tự). Nếu không đưa toàn bộ `RawText` về `NFC` ở Trạm 0.1, chữ `"đũa nấu"` (`NFD`) và `"đũa nấu"` (`NFC`) sẽ có mã hash khác nhau và trượt mọi phép so khớp chuỗi ở Trạm 1–6!
2. **Chuẩn hóa `Channel` và `ContentKind`:**
   * `strings.ToLower(strings.TrimSpace(rawChannel))` $\rightarrow$ ánh xạ `'zalo'`, `'ZALO'` về `zalo_oa` hoặc `zalo_personal`; `'web'`, `'webbot'`, `'chat'`, `'CHAT'` về `webchat`.
   * Nếu `msg_type` không nằm trong tập enum hợp lệ (như trường hợp `'payment 1.7 million '` bị lỗi code cũ ghi nhầm vào `msg_type`), tự động đẩy chuỗi đó sang `RawText` và gán `ContentKind = ContentText`.
3. **Bộ lọc rác tầng 0 (`Zero-Cost Noise Filter`):**
   * Nếu `ContentKind == ContentNoise` (tin nhắn chỉ có sticker, icon mặt cười, hoặc tin hệ thống `"Đã xem"`) $\rightarrow$ dừng tại Trạm 0.1, không gọi bất kỳ hàm AI hay DB nặng nào phía sau.

---

### Trạm 0.2 — Xác thực, Phân quyền RBAC & Cô lập Đa thuê bao bằng PostgreSQL `RLS FORCE` (`S0–S1`)

#### 1. Tại sao không được dùng `WHERE tenant_id = ?` ở tầng ứng dụng làm chốt bảo mật duy nhất?
Trong hệ thống AI doanh nghiệp phục vụ nhiều công ty hoặc nhiều phòng ban (`Multi-tenant`), nếu lập trình viên viết 100 câu SQL hay 100 truy vấn Vector mà chỉ quên gõ `WHERE tenant_id = $1` ở **1 câu duy nhất**, toàn bộ báo cáo tài chính và tin nhắn mật của Công ty A sẽ bị lộ sang câu trả lời của Công ty B.

#### 2. Cơ chế Khóa Cứng 3 Lớp ở Trạm 0.2 (Đã hiện thực trong EAIS)
1. **Lớp 1 — Chặn Superuser ngay lúc mở kết nối (`pgstore.Open`):**
   * Khi ứng dụng khởi động kết nối vào PostgreSQL, chạy câu kiểm tra:
     ```sql
     SELECT usesuper, usebypassrls FROM pg_user WHERE usename = current_user;
     ```
   * Nếu user kết nối DB có quyền `usesuper = true` hoặc `usebypassrls = true` (quyền đi xuyên tường RLS) $\rightarrow$ **Hệ thống từ chối khởi động ngay lập tức!**
2. **Lớp 2 — Bật `ROW LEVEL SECURITY` + `FORCE` trên toàn bộ bảng dữ liệu:**
   ```sql
   ALTER TABLE facts ENABLE ROW LEVEL SECURITY;
   ALTER TABLE facts FORCE ROW LEVEL SECURITY;
   CREATE POLICY tenant_isolation_policy ON facts
       USING (tenant_id = current_setting('app.current_tenant', true))
       WITH CHECK (tenant_id = current_setting('app.current_tenant', true));
   ```
3. **Lớp 3 — Ghim biến phiên trong từng Transaction (`withTenantTx`):**
   * Mọi thao tác đọc/ghi ở mọi trạm chỉ được chạy bên trong hàm bọc:
     ```go
     // Bắt buộc mở Transaction và gán biến phiên cục bộ trước mọi câu SQL
     _, err := tx.Exec(ctx, "SELECT set_config('app.current_tenant', $1, true)", env.TenantID)
     ```
   * Nhờ đó, dù code bên trên có lỗi `SELECT * FROM facts` không có `WHERE`, PostgreSQL engine vẫn chỉ trả về đúng các dòng của `env.TenantID`!

#### 3. Ánh xạ vào Code thực tế
* **Trong `enterprise-ai-control-layer` (EAIS):**
  * Kiểm tra quyền `S0–S1`: [security/auth/authorizer.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/security/auth/authorizer.go#L1-L140)
  * Chặn superuser & bọc Transaction RLS `app.current_tenant`: [data/pgstore/store.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/pgstore/store.go#L1-L160)
  * Migration 13 bảng với `RLS FORCE`: [data/pgstore/migrations/001_init.sql](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/pgstore/migrations/001_init.sql#L1-L260)

---

## TRẠM 1: `DATA DIGESTION` (TIÊU HÓA DỮ LIỆU PHI CẤU TRÚC & CỔNG ĐỐI SOÁT TOÁN HỌC)

> **Mục tiêu của Trạm 1:** Biến mọi tin nhắn Zalo, file PDF bảng giá, file Excel, link Google Sheet, file ghi âm cuộc gọi ở trạng thái **"Vùng xám 95%"** thành **Dữ liệu có cấu trúc đúng 100% (`VERIFIED`)** trong bảng SQL (`facts`, `crm_orders`, `crm_order_items`, `crm_products`, `crm_persons`) và các đoạn văn bản sạch trong `evidence_chunks`.

Dưới đây là giải phẫu chi tiết **6 trạm con (1.1 $\rightarrow$ 1.6)** bên trong Trạm 1:

---

### Trạm 1.1 — Khử trùng 3 tầng (`TR1 / TR2 / TR3 Three-Tier Deduplication`)

#### 1. Tại sao trong doanh nghiệp khử trùng 1 tầng (`MessageID`) là không đủ?
Trong thực tế vận hành Zalo/Messenger của `uat_workgpt_ai` và báo cáo hiện trường:
* **Tình huống 1 (Lỗi mạng/Webhook retry):** Zalo server gửi lại đúng 1 webhook sự kiện 3 lần $\rightarrow$ trùng `EventID`.
* **Tình huống 2 (Con người bấm gửi đúp):** Nhân viên sale hoặc tài xế mạng lag bấm nút Gửi 2 lần liên tiếp cách nhau 10 giây $\rightarrow$ tạo ra 2 `EventID` khác nhau nhưng nội dung chữ giống hệt nhau! Nếu chỉ chặn theo `EventID` thì hệ thống sẽ tạo ra **2 đơn hàng trùng nhau** (khách đặt 10 đôi đũa thành 20 đôi đũa!).
* **Tình huống 3 (Báo cáo sửa lại / Chốt lại đơn trong ngày):**
  * Lúc 09:00 sale nhắn: *"Đơn anh Trí 10 đôi đũa nấu 40cm tổng 520.000đ"*.
  * Lúc 09:15 sale nhắn lại: *"Đơn anh Trí đổi thành miễn phí ship nên tổng 500.000đ nhé"*.
  * Nếu hệ thống cộng cả 2 tin nhắn thì doanh thu của anh Trí bị tính thành $520.000 + 500.000 = 1.020.000\text{đ}$ (sai gấp đôi!).

#### 2. Thuật toán Khử trùng 3 tầng `TR1 -> TR2 -> TR3`
1. **Tầng `TR1` (Khử trùng vật lý theo `EventID`):**
   * Tra bảng `ingested_events(tenant_id, event_id)`. Nếu đã tồn tại $\rightarrow$ trả về kết quả cũ ngay lập tức (`Idempotent Hit`).
2. **Tầng `TR2` (Khử trùng nội dung theo `ContentHash` trong cửa sổ thời gian $\Delta t = 5\text{ phút}$):**
   * Tính mã băm chuẩn hóa:
     $$H_{\text{content}} = \text{SHA256}\Big(\text{TenantID} \;\parallel\; \text{ConversationID} \;\parallel\; \text{SenderID} \;\parallel\; \text{Lower}(\text{CollapseSpaces}(\text{RawText}))\Big)$$
   * Nếu trong vòng `5 phút` gần nhất (`|OccurredAt - prev.OccurredAt| <= 5m`) đã có bản ghi cùng $H_{\text{content}}$ $\rightarrow$ đánh dấu `DuplicateTR2` và bỏ qua.
3. **Tầng `TR3` (Ghi đè ngữ nghĩa cùng kỳ — `Semantic Supersede / Settle`):**
   * Sau khi bóc tách ra khóa nghiệp vụ `(TenantID, SubjectEntityID, Dimension, PeriodDay)` (ví dụ: `(workgpt, "khach_anh_tri", "tong_tien_don_dua_nau_40cm", "2026-11-23")`):
   * Kiểm tra xem trong cùng ngày `"2026-11-23"` đã có bản ghi `Fact` nào của cùng khóa nghiệp vụ đó đang ở trạng thái `Active` chưa.
   * Nếu có:
     * Cập nhật bản ghi cũ: `superseded_by = new_fact_id`, `effective_to = new_fact.OccurredAt`.
     * Chèn bản ghi mới với `effective_from = new_fact.OccurredAt`, `effective_to = NULL`.
   * **Hiệu quả:** Khi truy vấn số liệu hiện tại, hệ thống chỉ lấy bản mới nhất (`500.000đ`), nhưng khi kiểm toán lịch sử thời điểm 09:05 (`AsOf = 09:05`), hệ thống vẫn truy xuất lại được con số cũ (`520.000đ`)!

#### 3. Ánh xạ vào Code thực tế
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem trực tiếp hàm `Submit` và `settle` tại [execution/reports/service.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/service.go#L45-L215).

---

### Trạm 1.2 — Bộ Chuẩn Hóa Tiếng Việt Tất Định (`S2: Deterministic Vietnamese Normalizer` — 0% AI)

#### 1. Bài toán thực tế trên `uat_workgpt_ai`
Trong `92.356` tin nhắn của `zalo_workgpt_messages`, cùng một con số `520.000 đồng`, khách hàng và nhân viên viết theo hơn 15 kiểu:
* `"520.000đ"`, `"520,000 vnđ"`, `"520.000VND"`, `"520k"`, `"520K"`, `"520 ngàn"`, `"520 nghìn"`, `"520 cành"`, `"0,52 triệu"`, `"0.52tr"`, `"5 trăm 20 nghìn"`, `"tầm 520k"`, `"~520.000đ"`.
* Với số điện thoại (`2.654` tin nhắn): `"0912.345.678"`, `"0912 345 678"`, `"+84912345678"`, `"84-912-345-678"`, `"O912345678"` (gõ chữ `O` hoa thay vì số `0`!).

Nếu đưa thẳng các chuỗi này cho LLM hay SQL thì SQL không `SUM()` được, còn parser tiếng Anh sẽ hiểu `"520.000"` là `520` phẩy `0` (mất đi 1.000 lần!).

#### 2. Thuật toán Chuẩn hóa Số, Đơn vị, SĐT & Cờ Xấp Xỉ (Code tất định 100%)
Bộ `Normalizer` hoạt động dựa trên cấu hình từ điển đơn vị (`units.yaml`) và bộ quy tắc hình thức tiếng Việt:

1. **Quy tắc phân biệt dấu chấm (`.`) và dấu phẩy (`,`) trong số tiếng Việt:**
   * Nếu chuỗi số có dạng `\d{1,3}(\.\d{3})+` (ví dụ `520.000` hoặc `1.500.000` — sau dấu chấm có đúng 3 chữ số): Dấu chấm là **dấu phân cách hàng nghìn** $\rightarrow$ Xóa dấu chấm (`520000`, `1500000`).
   * Nếu chuỗi số đi kèm hệ số lớn (`triệu`, `tr`, `tỷ`, `củ`, `k`, `ngàn`) và sau dấu chấm/phẩy có 1 hoặc 2 chữ số (ví dụ `1,5 triệu` hoặc `1.5tr` hoặc `0,52 triệu`): Dấu phẩy/chấm là **dấu thập phân** $\rightarrow$ Đổi về dấu chấm thập phân chuẩn `1.5`, sau đó nhân với hệ số $10^6 \rightarrow 1500000$.
2. **Bảng hệ số nhân (`Multiplier Map` từ `units.yaml`):**
   * `"k"`, `"K"`, `"ngàn"`, `"nghìn"`, `"cành"`, `"lít"` (lóng tiền tệ khi đi sau ngữ cảnh giá) $\rightarrow \times 10^3$, `Unit = "VND"`.
   * `"tr"`, `"triệu"`, `"củ"`, `"m"` (khi đi kèm ngữ cảnh tiền) $\rightarrow \times 10^6$, `Unit = "VND"`.
   * `"tỷ"`, `"tỉ"`, `"tỏi"` $\rightarrow \times 10^9$, `Unit = "VND"`.
3. **Phát hiện Cờ Xấp Xỉ (`Approx Detection`):**
   * Kiểm tra cửa sổ 3 từ đứng ngay trước con số: nếu xuất hiện $\in \{\text{"khoảng"}, \text{"tầm"}, \text{"cỡ"}, \text{"chừng"}, \text{"xấp xỉ"}, \text{"gần"}, \text{"hơn"}, \text{"~"}, \text{"≈"}\}$ $\rightarrow$ gán `Value.Approx = true`.
   * *Ý nghĩa sống còn:* Một con số có `Approx = true` sẽ bị đánh dấu xuyên suốt tới tận Trạm 6 (`Fidelity Guard`). Ở Trạm 6, nếu LLM lấy con số `Approx = true` mà viết câu trả lời khẳng định tuyệt đối (bỏ mất chữ *"khoảng/xấp xỉ"*), Trạm 6 sẽ chặn lại!
4. **Chuẩn hóa Số điện thoại Việt Nam (`NormalizeVNPhone`):**
   * Thay chữ `'O'`/`'o'` đứng đầu dãy số thành `'0'`.
   * Xóa các ký tự phân cách `[\.\-\s\(\)]` nằm giữa các cụm số.
   * Đổi tiền tố `+84` hoặc `84` (khi tổng độ dài 11 số) về `0`.
   * Kiểm tra khớp đầu số nhà mạng Việt Nam hợp lệ: `^0(3[2-9]|5[25689]|7[06-9]|8[1-9]|9[0-9])\d{7}$`.

#### 3. Đầu ra của Trạm 1.2 (`NormalizedSpan`)
Với câu *"Dạ em gửi thông tin đơn 10 đôi đũa nấu 40cm của anh Trí ạ. Tổng tiền là 520.000đ gồm 500.000đ tiền sản phẩm và 20.000đ phí ship"*, Trạm 1.2 trả ra mảng `Tokens`:
```json
[
  {"raw": "10 đôi",    "number": "10",     "unit": "đôi", "dimension_hint": "so_luong",      "approx": false},
  {"raw": "40cm",      "number": "40",     "unit": "cm",  "dimension_hint": "kich_thuoc_sp", "approx": false},
  {"raw": "520.000đ",  "number": "520000", "unit": "VND", "dimension_hint": "tong_tien_don", "approx": false},
  {"raw": "500.000đ",  "number": "500000", "unit": "VND", "dimension_hint": "tien_hang",     "approx": false},
  {"raw": "20.000đ",   "number": "20000",  "unit": "VND", "dimension_hint": "phi_ship",      "approx": false}
]
```

#### 4. Ánh xạ vào Code thực tế
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem trọn bộ thuật toán tại [data/normalization/vietnamese.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/vietnamese.go#L1-L260).

---

### Trạm 1.3 — Phân Giải Thực Thể & Hợp Nhất Hồ Sơ Khách Hàng (`S3: Entity Resolution & CRM Identity Graph`)

#### 1. Bài toán thực tế trên `uat_workgpt_ai`
Trên `uat_workgpt_ai`:
* Bảng `zalo_workgpt_user_chat` có `2.391` người dùng chat từ Zalo, Messenger, Webchat, nhưng **`89.3%` (`2.135` dòng) có cột `phone` bị trống (`NULL` hoặc `""`)**.
* Bảng `crm_persons` (hồ sơ khách hàng chuẩn của CRM) chỉ có đúng **`2` dòng**!
* Bảng `crm_merge_suggestions` đang có **`0` dòng**!
* Trong khi đó, bên trong nội dung chữ của `zalo_workgpt_messages` lại có **`2.654` tin nhắn khách gõ SĐT** và **`206` tin nhắn dạng thẻ danh thiếp `CONTACT_CARD`**!
* Ngoài ra, về mặt sản phẩm: lúc nhân viên gõ `"đũa nấu 40cm"`, lúc gõ `"đũa cả 40"`, lúc gõ mã `"TA134"`, lúc gõ `"áo thun TA 134"`.

#### 2. Thuật toán Phân giải Thực thể 3 bước tại Trạm 1.3
1. **Bước 1 — Phân giải Thực thể Danh mục (`Catalog Entity Resolution` cho Sản phẩm / Dự án / Phòng ban):**
   * Mỗi thực thể chuẩn trong bảng `entities` (hoặc `crm_products`) có: `CanonicalID` (`"prod_dua_nau_40cm"`), `CanonicalName` (`"Đũa nấu 40cm"`), và danh sách `Aliases` (`["đũa nấu 40", "đũa cả 40cm", "đũa nấu dài 40cm"]`).
   * Khi câu tin nhắn đi vào:
     * So khớp chính xác theo `SKU Code` trước (ví dụ Regex `\b[A-Z]{2,4}[- ]?\d{2,5}\b` bắt ngay `"TA134"`).
     * So khớp theo chuỗi `Aliases` đã bỏ dấu/chuẩn hóa chữ thường (`Longest Prefix/Substring Match` để `"đũa nấu 40cm"` thắng `"đũa nấu"` chung chung).
     * Nếu chỉ khớp với từ khóa cha chung chung (`"đũa nấu"`) mà trong danh mục có tới 2 thực thể con (`"đũa nấu 30cm"` và `"đũa nấu 40cm"`), Trạm 1.3 gắn cờ **`AmbiguousCandidates: ["prod_dua_nau_30cm", "prod_dua_nau_40cm"]`** (cờ này sẽ kích hoạt Cổng Hỏi Lại ở Trạm 2.3!).
2. **Bước 2 — Khâu danh tính khách hàng (`Customer Identity Stitching`):**
   * Khi Trạm 1.2 bắt được một số điện thoại chuẩn `phone_norm` (từ tin nhắn text hoặc từ payload JSON của `CONTACT_CARD` trong cuộc hội thoại của `user_chat_id`):
     * **Trường hợp A:** `zalo_workgpt_user_chat.phone` đang trống và chưa có ai trong `crm_persons` mang `phone_norm` này $\rightarrow$ Tạo mới (hoặc cập nhật) hồ sơ trong `crm_persons` và điền `phone_norm` vào `zalo_workgpt_user_chat`.
     * **Trường hợp B (Phát hiện 1 khách hàng chat trên 2 kênh khác nhau):** `phone_norm` này đã thuộc về `person_id = P1` (trước đó chat qua Facebook Messenger), nay xuất hiện từ `zalo_user_id = Z2` trên Zalo $\rightarrow$ Tự động ghi một bản ghi vào bảng `crm_merge_suggestions`:
       ```sql
       INSERT INTO crm_merge_suggestions (primary_person_id, duplicate_channel_user_id, match_reason, confidence_score, evidence_msg_id)
       VALUES ($1, $2, 'EXACT_NORMALIZED_PHONE_MATCH', 1.0, $3)
       ON CONFLICT DO NOTHING;
       ```

#### 3. Ánh xạ vào Code thực tế
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem bộ nhận diện thực thể, alias và thực thể cha/con tại [data/entityresolution/resolver.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/entityresolution/resolver.go#L1-L185).

---

### Trạm 1.4 — Bóc Tách Cấu Trúc Đa Phương Thức (`Multi-Modal Structured Extraction`)

#### 1. Bốn nguồn dữ liệu phi cấu trúc trên `uat_workgpt_ai` cần bóc tách
Tại Trạm 1.4, tùy theo `ContentKind` của phong bì `UnifiedEventEnvelope`, dữ liệu đi vào 1 trong 4 dây chuyền bóc tách chuyên biệt để ra **Struct có kiểu (`Typed Draft`)**:

1. **Dây chuyền 1.4A — Tin nhắn Chốt đơn & Báo giá (`3.323` tin trong `zalo_workgpt_messages`):**
   * Kết hợp danh sách số/đơn vị đã chuẩn hóa ở Trạm 1.2 + thực thể ở Trạm 1.3 + gọi SLM với `response_format = TypedOrderDraftSchema`:
     ```go
     type OrderDraft struct {
         SourceMessageID string          `json:"source_message_id"`
         CustomerName    string          `json:"customer_name"`
         CustomerPhone   string          `json:"customer_phone,omitempty"`
         Items           []OrderLineItem `json:"items"`
         SubtotalAmount  Decimal         `json:"subtotal_amount"`
         ShippingFee     Decimal         `json:"shipping_fee"`
         DiscountAmount  Decimal         `json:"discount_amount"`
         TotalAmount     Decimal         `json:"total_amount"`
         Currency        string          `json:"currency"` // "VND"
     }
     type OrderLineItem struct {
         ProductID   string  `json:"product_id"`
         ProductName string  `json:"product_name"`
         SKU         string  `json:"sku,omitempty"`
         Attributes  string  `json:"attributes,omitempty"` // vd: "40cm", "size S, M, L"
         Quantity    Decimal `json:"quantity"`
         Unit        string  `json:"unit"`
         UnitPrice   Decimal `json:"unit_price,omitempty"`
         LineAmount  Decimal `json:"line_amount"`
     }
     ```
2. **Dây chuyền 1.4B — Bảng PDF / Excel Không Kẻ Khung (`140` PDF + `53` XLSX trong `zalo_workgpt_google_storage_upload` & `39` Google Sheets):**
   * Như video Quân IT nhấn mạnh: các file báo cáo tài chính, bảng kê vật tư hay bảng giá PDF không có đường kẻ dọc ngang (*Borderless Tables*), ngay cả công cụ mạnh nhất như `LlamaParse` cũng chỉ đọc đúng ~95% (hay bị lệch cột hoặc mất số 0).
   * **Cơ chế bóc tách của Trạm 1.4B:**
     * Không bao giờ chỉ cắt PDF thành đoạn chữ (*text chunk*) vô nghĩa.
     * Bắt buộc bóc tách bảng thành cấu trúc `ExtractedTable { Headers: []string, Rows: [][]Cell, DeclaredTotalRow: []Cell }` — giữ nguyên tọa độ `(RowIndex, ColIndex)` của từng ô và **bắt buộc tách riêng dòng `Total / Tổng cộng` ở cuối bảng** để giao cho Trạm 1.5 đối soát toán học!
3. **Dây chuyền 1.4C — File Ghi Âm Cuộc Gọi (`141` cuộc gọi có audio trong `zalo_workgpt_call_logs` + `148` file `.webm/.m4a`):**
   * Đưa qua mô hình Speech-to-Text (`Whisper / Faster-Whisper`) có phân tách người nói (`Speaker Diarization`: `Agent` vs `Customer`) $\rightarrow$ lưu văn bản đầy đủ vào bảng `call_transcripts` (hiện đang `0` dòng trên `uat_workgpt_ai`).
   * Sau đó đẩy văn bản `call_transcripts` quay lại qua Trạm 1.2 $\rightarrow$ 1.4A để bóc cam kết giá/đơn hàng trong cuộc gọi.
4. **Dây chuyền 1.4D — Hình ảnh Biên lai / Kho bãi (`5.371` ảnh trong `zalo_workgpt_google_storage_upload`):**
   * Đưa qua model Thị giác máy tính (**YOLO** đã huấn luyện trên **Roboflow** hoặc OCR chuyên biệt cho hóa đơn chuyển khoản ngân hàng) để bóc `TransactionID`, `TransferAmount`, `BankName`, `Timestamp`.

---

### Trạm 1.5 — Cổng Đối Soát Toán Học Tất Định (`Deterministic Math Reconciliation Gate`)

> **Đây là viên ngọc quý nhất trong Mindset Quân IT ở Trạm 1:**
> Làm sao để dùng một mô hình AI/Parser chỉ đúng `95%` ở Trạm 1.4 mà dữ liệu nạp vào Database lại đạt độ chính xác **`100%`**?
> $\Rightarrow$ **Nhờ Cổng Đối Soát Toán Học ở Trạm 1.5!**

#### 1. Vì sao Cổng Toán Học bắt được 99.99% lỗi đọc sai của AI/OCR?
Xác suất để AI đọc nhầm một con số ở dòng con (ví dụ đọc nhầm `500.000` thành `50.000`), và **đồng thời** cũng đọc nhầm dòng `Tổng tiền` ở cuối bảng sao cho tổng các số đọc nhầm vẫn tình cờ cộng lại bằng đúng số Tổng đọc nhầm là $\approx 0\%$.
Do đó, hễ phương trình cân bằng toán học đúng thì cả các dòng con lẫn dòng Tổng đều đúng 100%!

#### 2. Bốn phương trình kiểm toán tất định tại Trạm 1.5

1. **Phương trình 1 — Cân bằng dòng chi tiết đơn hàng (`Line-Item Check`):**
   Với mỗi dòng hàng $i$ có cả `Quantity`, `UnitPrice` và `LineAmount`:
   $$\text{Quantity}_i \times \text{UnitPrice}_i \stackrel{?}{=} \text{LineAmount}_i$$
2. **Phương trình 2 — Cân bằng tổng tiền hàng (`Subtotal Check`):**
   $$\sum_{i=1}^{n} \text{LineAmount}_i \stackrel{?}{=} \text{SubtotalAmount}$$
3. **Phương trình 3 — Cân bằng tổng thanh toán đơn hàng (`Grand Total Check`):**
   $$\text{SubtotalAmount} + \text{ShippingFee} - \text{DiscountAmount} + \text{TaxAmount} \stackrel{?}{=} \text{TotalAmount}$$
   *(Thử với tin nhắn thật `id=92966` của `uat_workgpt_ai`: $500.000 + 20.000 - 0 = 520.000 \equiv 520.000 \rightarrow \text{PASS 100\%}$!)*
4. **Phương trình 4 — Cân bằng cột và hàng của Bảng PDF / Excel (`Borderless Table Cross-Foot Check`):**
   Với mọi bảng tài chính/vật tư đọc từ PDF:
   $$\forall \text{ cột số } j: \quad \sum_{r=1}^{R-1} \text{Cell}[r][j] \stackrel{?}{=} \text{DeclaredTotalRow}[j]$$

#### 3. Bảng chân trị phán quyết của Trạm 1.5 (`Fail-Closed Truth Table`)

| Trường hợp kiểm tra tại Trạm 1.5 | Kết quả Toán học | Trạng thái bản ghi | Hành động của hệ thống |
| :--- | :---: | :---: | :--- |
| Có đủ dòng con + dòng Tổng, và $\sum \text{con} == \text{Tổng}$ | **KHỚP (`==`)** | `VERIFIED` | Ghi thẳng vào bảng SQL chính (`facts`, `crm_orders`, `crm_order_items`) để sẵn sàng phục vụ truy vấn. |
| Có dòng con + dòng Tổng, nhưng $\sum \text{con} \ne \text{Tổng}$ (vd: $500k + 20k \ne 550k$) | **LỆCH (`!=`)** | `HELD_MATH_MISMATCH` | **CẤM ghi vào bảng chính!** Ghi vào bảng tạm giam `ingestion_quarantine` kèm chi tiết độ lệch $\Delta = -30.000\text{đ}$ và bắn cảnh báo yêu cầu xác nhận lại. |
| Tin nhắn chỉ nêu 1 con số đơn lẻ không có phép cộng kiểm chứng (vd: báo giá `"Mã TA134 giá 100.000đ"`) | **KHÔNG CÓ TỔNG ĐỐI CHIẾU** | `SINGLE_NUMBER_CHECK` | Kiểm tra **Ràng buộc Miền giá trị (`Domain Bounds`)**: Giá sản phẩm phải $> 0$ và nằm trong khung `[MinPrice, MaxPrice]` của danh mục, số lượng phải nguyên dương. Đạt thì chuyển sang Trạm 1.6. |

---

### Trạm 1.6 — Hòa Giải Nguồn Sự Thật Theo Thẩm Quyền & Dung Sai (`Source of Truth Reconciler`)

#### 1. Bài toán thực tế trong doanh nghiệp
Sau khi vượt qua Cổng Toán Học 1.5, giả sử về cùng một chỉ số (ví dụ: **Giá bán mẫu áo `TA134`** hoặc **Khối lượng bê tông/số lượng hàng đã giao của đơn `#102`**), hệ thống nhận được dữ liệu từ **2 nguồn khác nhau**:
* **Nguồn 1 (`erp_price_table` / `signed_pdf`):** Bảng giá PDF có đóng dấu công ty ghi `TA134 = 120.000đ` (`Authority = 100`).
* **Nguồn 2 (`zalo_sale_chat`):** Tin nhắn Zalo của nhân viên sale nhắn cho khách ghi `TA134 = 100.000đ` (`Authority = 60`).
* Hoặc: Hai nhân viên hiện trường (`Authority = 70` bằng nhau) cùng báo cáo số lượng hàng tồn kho nhưng người A báo `100 hộp`, người B báo `92 hộp`.

#### 2. Thuật toán Hòa giải `Reconcile()` (Đang chạy trong EAIS)
Định nghĩa trong file cấu hình `sources.yaml` và `dimensions.yaml` 2 tham số cho mỗi chỉ số:
* `Authority(source)`: Điểm thẩm quyền của nguồn (ví dụ: `ERP/Hợp đồng ký = 100`, `Kế toán trưởng = 90`, `Quản lý = 80`, `Nhân viên hiện trường/Sale = 60`, `Khách hàng = 30`).
* `Tolerance(dimension)`: Ngưỡng sai số cho phép (ví dụ: với tiền tệ kế toán/đơn hàng `Tolerance = 0%`; với đo đạc vật liệu thô ngoài công trường `Tolerance = 2%`).

Khi có tập các `Fact` $F = \{f_1, f_2, \dots, f_k\}$ cùng nói về `(Subject, Dimension, Period)`:
1. **Bước 1 — Tính độ lệch tương đối ($\delta$) giữa các nguồn:**
   $$\delta = \frac{|V_{\max} - V_{\min}|}{\max(|V_{\max}|, 1)}$$
2. **Bước 2 — Nếu $\delta == 0$ (Các nguồn hoàn toàn khớp số nhau):**
   * Trạng thái: **`StatusConfirmed`** (Độ tin cậy cao nhất vì được xác nhận chéo bởi nhiều nguồn).
3. **Bước 3 — Nếu $0 < \delta \le \text{Tolerance}$ (Lệch nhẹ nằm trong dung sai cho phép):**
   * Chọn con số của nguồn có `Authority` cao nhất (nếu `Authority` bằng nhau thì chọn bản có `OccurredAt` mới nhất).
   * Trạng thái: **`StatusReconciledWithinTolerance`** (vẫn lưu lại các bản ghi phụ làm `SupportingEvidence`).
4. **Bước 4 — Nếu $\delta > \text{Tolerance}$ (Lệch vượt ngưỡng dung sai):**
   * Nếu có một nguồn có `Authority` vượt trội hẳn và được cấu hình quyền ghi đè (`AuthoritativeOverride = true`, ví dụ biên bản nghiệm thu cuối ngày của Giám đốc ghi đè báo cáo nháp buổi sáng của công nhân) $\rightarrow$ Chọn nguồn thẩm quyền cao nhất, đánh dấu bản thấp hơn là `Overridden`.
   * Nếu hai nguồn có thẩm quyền tương đương nhau hoặc quy tắc ngành cấm tự động ghi đè $\rightarrow$ **KHÔNG ĐƯỢC CHỌN BỪA!** Gán trạng thái **`StatusContested` (Đang tranh chấp / Mâu thuẫn)** và lưu cả 2 con số kèm `ConflictRecord` để khi ai hỏi tới chỉ số này, Trạm 4 và Trạm 6 bắt buộc phải báo cáo rõ sự mâu thuẫn giữa 2 nguồn!

#### 3. Ánh xạ vào Code thực tế
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem toàn bộ thuật toán hòa giải thẩm quyền và dung sai tại [data/sourceoftruth/reconciler.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go#L1-L195).

---

# NHÁNH B — LUỒNG HỎI ĐÁP, SUY LUẬN & HÀNH ĐỘNG (`READ / QUERY & ACTION PATH`)

---

## TRẠM 2: `JEV/KEV SLM ROUTER` (BỘ ĐỊNH TUYẾN QUYẾT ĐỊNH & CỔNG HỎI LẠI KHI MƠ HỒ)

> **Tư duy Quân IT tại Trạm 2:**
> Khi người dùng gõ một câu hỏi vào hệ thống:
> 1. **Tuyệt đối không đẩy thẳng vào LLM lớn:** Vì LLM lớn vừa chậm (2–5 giây), vừa đắt, vừa có tật **luôn cố gắng bịa ra một câu trả lời nghe thật hợp lý** ngay cả khi câu hỏi bị thiếu thông tin hoặc dữ liệu đang mâu thuẫn.
> 2. **Dùng một mô hình nhỏ tốc độ cao (`SLM Router` như `Jev/Kev` qua `/v1/systemone`) kết hợp Bộ tách tín hiệu tất định (`Signal Detector`)** đóng vai trò như người gác cổng:
>    * Câu hỏi thiếu thông tin / mơ hồ? $\rightarrow$ **Hỏi lại người dùng (`Clarification Question`)**.
>    * Câu hỏi đã có công cụ cố định (`Report Builder` / `SQL Fact Lookup`)? $\rightarrow$ **Đẩy thẳng vào công cụ đó (`0` gọi LLM)**.
>    * Câu hỏi cần tra cứu tài liệu quy định / tổng hợp nhiều nguồn? $\rightarrow$ **Mới cho đi xuống Trạm 3 & Trạm 4**.

Dưới đây là giải phẫu chi tiết **4 trạm con (2.1 $\rightarrow$ 2.4)** bên trong Trạm 2:

---

### Trạm 2.1 — Tách Tín Hiệu Câu Hỏi Tất Định (`S4: Deterministic Query Signal Detector`)

Trước khi hỏi ý kiến SLM, code thuần quét câu hỏi của người dùng (sau khi đã chạy qua hàm chuẩn hóa số `S2` và nhận diện thực thể `S3`) để dựng bảng hồ sơ tín hiệu `QuerySignals`:

```go
type QuerySignals struct {
    RawQuery               string
    NormalizedQuery        string
    ResolvedEntities       []EntityMatch // Các thực thể rõ ràng tìm thấy (vd: ["anh Trí", "TA134"])
    AmbiguousEntities      []Ambiguity   // Từ khóa khớp nhiều thực thể con (vd: "đũa nấu" -> [30cm, 40cm])
    AskedDimensions        []string      // Chiều số liệu được hỏi (vd: ["tong_tien_don", "phi_ship", "don_gia"])
    AggregationOp          string        // "", "SUM", "AVG", "MAX", "MIN", "COUNT", "DIFF", "RATIO"
    TimeRange              *TimeWindow   // Khoảng thời gian (vd: "tuần này", "tháng 10/2026", "hôm qua")
    IsConfirmationQuestion bool          // Câu hỏi dạng xác nhận Đúng/Sai ("...đúng không?", "...phải không?")
    EmbeddedNumbers        []Value       // Con số người dùng gài trong câu hỏi (vd: "Đơn anh Trí 600k đúng không?")
    IsActionCommand        bool          // Câu mệnh lệnh ("Chốt đơn...", "Tạo phiếu...", "Xuất báo cáo...")
}
```

#### Các tín hiệu quan trọng nhất bắt được ở Trạm 2.1:
1. **`AmbiguousEntities` (Phát hiện mơ hồ thực thể):** Người dùng hỏi *"Báo giá đũa nấu"* $\rightarrow$ `ResolvedEntities` rỗng, nhưng `AmbiguousEntities` chứa `["đũa nấu 30cm", "đũa nấu 40cm"]`.
2. **`IsConfirmationQuestion` + `EmbeddedNumbers` (Phát hiện câu hỏi gài số xác nhận):** Người dùng hỏi *"Đơn đũa nấu của anh Trí là 600k đúng không?"* $\rightarrow$ Hệ thống bắt được `IsConfirmationQuestion = true` và `EmbeddedNumbers = [600000 VND]`.

---

### Trạm 2.2 — Giao Thức SLM Phán Quyết Có Kiểu (`SLM Typed Decision / Jev-Kev /v1/systemone`)

#### 1. Tại sao SLM ở Trạm 2 không được sinh văn bản tự do (`Free-text Generation`)?
Nếu bảo SLM sinh văn bản tự do, nó sẽ tốn hàng trăm token để viết câu giải thích dài dòng.
Thay vào đó, ở cả repo `130` (`kev_service.py`) lẫn `enterprise-ai-control-layer` ([intelligence/models/decide.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/models/decide.go)), SLM chỉ được gọi qua **Giao thức Phán quyết Định kiểu (`ProtocolDecide = "typed_questions"`)**:

* **Cách 1 (Trong `ragbot` trên server `130` — Endpoint `POST /v1/systemone` của Kev/Jev):**
  * Truyền vào: `query`, `conversation_history`, và danh sách các `candidate_actions` (`["SQL_FACT_LOOKUP", "REPORT_BUILDER", "RAG_POLICY_SEARCH", "ORDER_CREATE_CMD", "CLARIFY_MISSING_PARAM"]`).
  * SLM chỉ tính một lượt Forward Pass (System 1 — phản xạ nhanh) và trả về phân phối xác suất:
    ```json
    {
      "action_probabilities": {
        "SQL_FACT_LOOKUP": 0.94,
        "RAG_POLICY_SEARCH": 0.04,
        "REPORT_BUILDER": 0.01,
        "CLARIFY_MISSING_PARAM": 0.01
      },
      "extracted_slots": {
        "entity": "anh Trí",
        "metric": "tong_tien_don"
      },
      "latency_ms": 18
    }
    ```
* **Cách 2 (Trong `enterprise-ai-control-layer` — Giao thức `DecideRequest` trong `decide.go`):**
  * Hệ thống gửi một danh sách câu hỏi đóng có kiểu dữ liệu cứng:
    * `Choice`: Ép model chọn đúng 1 nhãn trong tập `Options` cho trước.
    * `Propositions`: Ép model đánh giá từng mệnh đề logic là `"true"`, `"false"`, hoặc `"noul"` (*không đủ căn cứ biết*).
  * Mọi câu trả lời của model lệch khỏi tập nhãn cho phép đều bị coi là `noul` (Fail-Closed).

---

### Trạm 2.3 — Cổng Hỏi Lại Khi Mơ Hồ (`Deterministic & Probabilistic Clarification Gate`)

Đây là tính năng mà Quân IT nhấn mạnh trong video: *"Khi sếp hoặc khách hỏi một câu thiếu dữ kiện, người nhân viên giỏi không đoán mò mà sẽ hỏi lại sếp cho rõ. AI doanh nghiệp cũng bắt buộc phải biết hỏi lại!"*

#### Bốn điều kiện kích hoạt Cổng Hỏi Lại (`RouteClarification`) ngay tại Trạm 2.3:
1. **Điều kiện 1 — Thiếu thực thể bắt buộc (`Missing Required Subject`):**
   * Câu hỏi hỏi về một chiều số liệu cụ thể (`AskedDimensions = ["don_gia"]`, ví dụ *"Giá bao nhiêu tiền một cái?"*) nhưng `ResolvedEntities` rỗng và trong lịch sử hội thoại gần nhất cũng không có thực thể nào đang được nhắc tới.
   * $\Rightarrow$ Sinh câu hỏi làm rõ: *"Bạn muốn hỏi giá của sản phẩm nào ạ?"*
2. **Điều kiện 2 — Thực thể cha mơ hồ chứa nhiều thực thể con khác giá trị (`Parent/Scope Ambiguity`):**
   * Câu hỏi nhắc tới `"đũa nấu"`, nhưng trong DB có `"Đũa nấu 30cm"` (giá `40.000đ/đôi`) và `"Đũa nấu 40cm"` (giá `50.000đ/đôi`).
   * Hàm `narrow()` trong [intelligence/router/router.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/router/router.go) kiểm tra: Nếu các thực thể con dưới cùng một tên cha có giá trị số liệu khác nhau $\rightarrow$ **Bắt buộc bắn `RouteClarification`** liệt kê rõ các lựa chọn: *"Hiện có Đũa nấu 30cm và Đũa nấu 40cm, bạn cần xem thông tin của loại nào?"*
3. **Điều kiện 3 — Thiếu tham số bắt buộc của Tool/Báo cáo (`Missing Tool Slot`):**
   * Người dùng yêu cầu *"Làm cho tôi cái báo cáo doanh thu"*, nhưng tool `Report Builder` yêu cầu bắt buộc 2 tham số `(Kỳ báo cáo, Kênh bán hàng)`.
   * $\Rightarrow$ Bắn câu hỏi làm rõ: *"Anh/chị muốn xuất báo cáo doanh thu cho kỳ nào (hôm nay, tuần này, tháng này) và trên kênh nào (tất cả kênh hay riêng Zalo) ạ?"*
4. **Điều kiện 4 — Độ tự tin của SLM Router dưới ngưỡng (`Confidence < Threshold`):**
   * Khi $\max_a P(a \mid \text{query}) < 0.85$ hoặc khoảng cách giữa 2 nhánh cao nhất $(P_{(1)} - P_{(2)}) < 0.15$ $\rightarrow$ Hệ thống không đoán bừa mà hỏi lại người dùng xác nhận ý định.

---

### Trạm 2.4 — Bàn Xoay Điều Hướng 4 Ngả & Cổng Câu Hỏi Xác Nhận (`S5: Route Dispatcher & Confirmation Gate`)

Nếu câu hỏi đã rõ ràng (vượt qua Trạm 2.3), Bàn xoay `S5` điều hướng câu hỏi đi theo đúng 1 trong 4 đường ray:

| Đường ray (`RouteType`) | Điều kiện đi vào đường ray | Đi tới Trạm nào tiếp theo? | Có gọi Vector RAG không? | Có gọi LLM sinh chữ không? |
| :--- | :--- | :--- | :---: | :---: |
| **1. `RouteClarification`** | Bị chặn ở Trạm 2.3 do thiếu tham số / mơ hồ thực thể | Trả thẳng câu hỏi làm rõ về cho người dùng | ❌ Không | ❌ Không (`0` token) |
| **2. `RouteStructuredFact`** | Có thực thể rõ + hỏi chỉ số có trong `dimensions.yaml` (giá, tồn kho, tổng đơn, SĐT) | Đi thẳng vào bảng SQL `sourceoftruth` (Trạm 4.1) $\rightarrow$ Trạm 6.1 (`Template`) | ❌ Không | ❌ Không (Dùng khung Template tất định, trả lời trong `2ms`) |
| **3. `RouteCommand` / `ReportBuilder`** | Khớp lệnh hành động (`IsActionCommand`) hoặc yêu cầu xuất báo cáo cố định | Đi thẳng sang Trạm 5 (`MCP Tools / Command Executor`) | ❌ Không | ❌ Không |
| **4. `RouteKnowledgeRAG` / `RouteHybrid`** | Hỏi quy định, chính sách, hợp đồng, lịch sử chat, hoặc kết hợp cả số liệu SQL lẫn tài liệu văn bản | Đi qua Trạm 3 (`Hybrid Search`) $\rightarrow$ Trạm 4 (`Context Builder`) $\rightarrow$ Trạm 5 $\rightarrow$ Trạm 6 | ✅ Có | ✅ Có (Kèm khóa số 6 chiều ở Trạm 6.2) |

#### Chốt đặc biệt tại Trạm 2.4 — Cổng Phán Quyết Câu Hỏi Xác Nhận (`Confirmation Question Gate` Fail-Closed):
Khi người dùng hỏi câu xác nhận Đúng/Sai có gài số (ví dụ: *"Đơn đũa nấu của anh Trí tổng là 600.000đ đúng không?"*):
* Hệ thống lấy con số người dùng gài trong câu hỏi ($V_{\text{user}} = 600.000$) so sánh trực tiếp với con số sự thật trong `sourceoftruth` ($V_{\text{truth}} = 520.000$).
* Nếu $V_{\text{user}} == V_{\text{truth}}$ $\rightarrow$ Đóng dấu phán quyết cứng `Verdict = "Đúng."` kèm số liệu thật.
* Nếu $V_{\text{user}} \ne V_{\text{truth}}$ $\rightarrow$ Đóng dấu phán quyết cứng `Verdict = "Không."` kèm số liệu thật (*"Không. Tổng tiền đơn đũa nấu 40cm của anh Trí là 520.000đ [msg_92966]."*).
* **Tác dụng:** Triệt tiêu 100% căn bệnh "xu nịnh" (*Sycophancy*) của LLM (khi người dùng hỏi *"600k đúng không?"* LLM rất hay trả lời kiểu ba phải hoặc đồng tình theo số sai của người dùng).

---

## TRẠM 3: `VECTOR EMBEDDING + HYBRID SEMANTIC SEARCH` (TÌM KIẾM LAI 5 LỚP CÓ TIỀN LỌC CỨNG)

> **Tư duy Quân IT & Bài học thực chiến từ 2 repo `130` + `EAIS` tại Trạm 3:**
> Khi câu hỏi thực sự cần tìm trong kho tài liệu chữ (file PDF quy định, hợp đồng, bảng hướng dẫn sản phẩm, lịch sử tin nhắn tư vấn trong `uat_workgpt_ai`), **Vector Embedding chỉ là 1 trong 5 bánh răng của cỗ máy tìm kiếm**. Nếu chỉ lấy câu hỏi đem nhúng Vector rồi tìm `Cosine Similarity Top-5`, hệ thống sẽ mắc 3 lỗi chết người:
> 1. **Lỗi mù mã chính xác:** Vector không phân biệt được mã sản phẩm `TA134` với `TA135`, số điều khoản `Điều 12` với `Điều 21`, hay số điện thoại `0912345678` với `0912345679`.
> 2. **Lỗi đào mộ văn bản hết hạn:** Vector bốc cả quy định/bảng giá cũ năm 2024 đã bị hủy bỏ lên trộn chung với quy định mới năm 2026 vì ngữ nghĩa câu chữ giống hệt nhau.
> 3. **Lỗi nhồi rác vào Top-K:** Khi kho tài liệu chỉ có đúng 1 đoạn nói về chủ đề đó (điểm `0.91`),การ lấy cố định `Top-5` sẽ kéo theo 4 đoạn rác không liên quan (điểm `0.25`) nhồi vào prompt làm LLM bị ảo giác.

Để diệt sạch 3 lỗi trên, Trạm 3 chạy tuần tự qua **5 lớp lọc (Trạm 3.1 $\rightarrow$ 3.5)** dưới đây:

---

### Trạm 3.1 — Tiền Lọc Cứng 4 Chiều Trước Khi Chấm Điểm (`4-Layer Hard Pre-Filter`)

**Quy tắc vàng:** Không bao giờ tìm Vector xong rồi mới lọc quyền (`Post-filtering`), vì nếu `Top-10` Vector toàn là tài liệu của phòng ban khác bị cắt bỏ sau khi tìm, kết quả trả về sẽ bị rỗng dù trong kho có tài liệu đúng của phòng ban mình ở vị trí thứ 11!
Do đó, phải **Tiền lọc cứng (`Pre-filter`)** ngay trong câu truy vấn dữ liệu theo 4 chiều:

1. **Chiều 1 (`TenantID`):** Cô lập cứng theo công ty qua PostgreSQL `RLS FORCE`.
2. **Chiều 2 (`Role & Classification Clearance`):**
   * Mỗi đoạn tài liệu `EvidenceChunk` có nhãn bảo mật `Classification` $\in \{\text{Public}, \text{Internal}, \text{Confidential}, \text{Secret}\}$.
   * Nếu người hỏi không có quyền đọc mức `Confidential`/`Secret` (hoặc tài liệu chứa dữ liệu nhạy cảm bị cấm đưa ra kênh chat ngoài) $\rightarrow$ Loại ngay từ câu `WHERE`.
3. **Chiều 3 (`Scope / Project / Department`):**
   * Nếu câu hỏi đã xác định thuộc phạm vi dự án/nhóm sản phẩm nào thì ưu tiên khoanh vùng trong phạm vi đó và quy định chung toàn công ty (`global`).
4. **Chiều 4 (`Temporal Validity & Supersede Filter` — Lọc hiệu lực thời gian `AsOf`):**
   * Mỗi tài liệu/đoạn văn bản trong doanh nghiệp đều có ngày bắt đầu hiệu lực (`EffectiveFrom`), ngày hết hiệu lực (`EffectiveTo`), và mã văn bản thay thế nó (`SupersededBy`).
   * Với thời điểm truy vấn `AsOf` (mặc định là `time.Now()`, hoặc ngày cụ thể nếu người dùng hỏi *"Theo quy định hồi tháng 6/2025..."*):
     $$\text{Valid}(chunk, \text{AsOf}) \iff \big(\text{SupersededBy} == \text{""}\big) \;\land\; \big(\text{EffectiveFrom} \le \text{AsOf} < \text{EffectiveTo}\big)$$
   * **Luật Im Lặng Khi Văn Bản Bị Bãi Bỏ (`Revoked Document Silence Rule` — như `Điều 999` trong EAIS):** Nếu một văn bản mới tuyên bố **bãi bỏ hoàn toàn** một điều khoản/quy định cũ mà không thay bằng con số mới, hệ thống đánh dấu điều khoản cũ là `Revoked` để Trạm 3 tuyệt đối không bốc con số đã bị bãi bỏ lên nữa!

---

### Trạm 3.2 — Khôi Phục Dấu Tiếng Việt Theo Thống Kê Cặp Từ (`Corpus-Driven Diacritic Restoration`)

#### 1. Bài toán thực tế trên `uat_workgpt_ai`
Khách hàng và nhân viên chat Zalo trên điện thoại rất hay gõ tiếng Việt không dấu hoặc mất dấu nửa chừng:
* *"dua nau 40cm gia bao nhieu"*
* *"chinh sach doi tra hang loi"*

Nếu đem câu không dấu `"dua nau 40cm"` đi tìm từ khóa hoặc nhúng bằng các model embedding đa ngữ cỡ nhỏ, điểm khớp với `"đũa nấu 40cm"` bị tụt mạnh (hoặc bị nhầm `"dua"` thành `"dưa"`, `"dừa"`, `"đưa"`!).

#### 2. Thuật toán `restoreDiacritics` (Đang chạy trong EAIS `intelligence/rag/rag.go`)
Thay vì dùng một từ điển tiếng Việt chung chung ngoài xã hội (sẽ sửa `"dua nau"` thành `"dưa nấu"` thay vì `"đũa nấu"`), hệ thống **học bảng tần suất từ đơn (`unigram`) và cặp từ đứng cạnh nhau (`bigram`) ngay từ chính kho tài liệu & danh mục sản phẩm của doanh nghiệp đó**:
1. Khi nạp tài liệu vào kho của doanh nghiệp, hệ thống tự động lập chỉ mục:
   * Bản đồ từ không dấu $\rightarrow$ các từ có dấu xuất hiện trong kho của doanh nghiệp:
     * `"dua"` $\rightarrow \{\text{"đũa"}: 450, \text{"đưa"}: 12\}$
     * `"nau"` $\rightarrow \{\text{"nấu"}: 480, \text{"nâu"}: 35\}$
   * Bản đồ cặp từ đi liền nhau (`Bigram Count`):
     * `("đũa", "nấu")` xuất hiện `445` lần; `("đưa", "nâu")` xuất hiện `0` lần.
2. Khi câu hỏi không dấu `w_1, w_2, ..., w_n` đi vào:
   * Với mỗi từ không dấu $w_i$, chọn ứng viên có dấu $c_i$ sao cho tối đa hóa điểm kết hợp cặp từ liền trước và liền sau:
     $$\hat{c}_i = \arg\max_{c \in \text{Candidates}(w_i)} \Big( \lambda_1 \cdot \text{Count}(c_{i-1}, c) + \lambda_2 \cdot \text{Count}(c, c_{i+1}) + \text{UnigramCount}(c) \Big)$$
3. Kết quả: `"dua nau 40cm"` được khôi phục chính xác 100% thành **`"đũa nấu 40cm"`** theo đúng ngữ cảnh ngành hàng của doanh nghiệp!

---

### Trạm 3.3 — Tìm Kiếm Song Song: Từ Khóa (`BM25 / IDF`) + Ngữ Nghĩa (`Dense Vector Cosine`)

Sau khi câu hỏi đã được chuẩn hóa và khôi phục dấu, Trạm 3.3 chạy song song 2 nhánh chấm điểm trên tập các `EvidenceChunk` đã vượt qua Tiền lọc 3.1:

1. **Nhánh 1 — Chấm điểm Từ khóa Trọng số Độ hiếm (`Lexical BM25 / IDF Scoring`):**
   * Tách câu hỏi thành các token từ đơn và cụm từ ghép (`shingles / 2-grams`), loại bỏ hư từ tiếng Việt (`stopwords`: *"là", "của", "cho", "hỏi", "với", "ạ", "nhé"*).
   * Tính trọng số nghịch đảo tần suất tài liệu (`IDF`) cho từng từ $t$:
     $$\text{IDF}(t) = \ln\left(1 + \frac{N - df(t) + 0.5}{df(t) + 0.5}\right)$$
     *(Trong đó $N$ là tổng số chunk, $df(t)$ là số chunk chứa từ $t$. Những mã hiếm như `"TA134"` hay `"anh Trí"` chỉ xuất hiện ở vài chunk sẽ có $\text{IDF}$ cực cao, trong khi từ phổ biến như `"sản phẩm"` có $\text{IDF}$ thấp).*
   * Cộng thêm điểm thưởng (`Exact Phrase & Code Boost`) nếu chunk chứa chính xác cụm từ khóa hoặc mã SKU/SĐT nguyên vẹn.
2. **Nhánh 2 — Chấm điểm Vector Ngữ nghĩa (`Dense Vector Cosine Similarity`):**
   * Nhúng câu hỏi thành vector $\mathbf{q} \in \mathbb{R}^d$ (trong `ragbot 130` là `bge-m3` 1024 chiều trên Qdrant; trong `EAIS` là `Embedder` interface trên `pgvector` / in-memory index).
   * Tính độ tương đồng Cosine giữa vector câu hỏi $\mathbf{q}$ và vector của từng đoạn văn bản $\mathbf{v}_d$:
     $$\text{Cosine}(\mathbf{q}, \mathbf{v}_d) = \frac{\mathbf{q} \cdot \mathbf{v}_d}{\|\mathbf{q}\|_2 \, \|\mathbf{v}_d\|_2}$$

---

### Trạm 3.4 — Hợp Nhất Xếp Hạng `RRF (k=60)` & Chấm Lại Bằng `Cross-Encoder Reranker`

#### 1. Tại sao không cộng trực tiếp điểm `BM25` với điểm `Cosine`?
Điểm `BM25 / IDF` là số thực không giới hạn trần (có thể là `3.5`, `12.8`, `45.0`), trong khi điểm `Cosine Similarity` nằm trong đoạn `[-1, 1]` (thường từ `0.50` đến `0.95`). Nếu cộng trực tiếp hai điểm này lại thì điểm `BM25` sẽ nuốt chửng điểm `Cosine`.

#### 2. Công thức trộn thứ hạng `Reciprocal Rank Fusion (RRF)`
Đổi điểm của mỗi nhánh thành **Thứ hạng (`Rank` = $1, 2, 3, \dots$)** trong nhánh đó, rồi tính điểm hợp nhất `RRF` với hằng số làm mượt $k = 60$:

$$\text{Score}_{\text{RRF}}(d) = \frac{w_{\text{lex}}}{60 + \text{rank}_{\text{lexical}}(d)} + \frac{w_{\text{vec}}}{60 + \text{rank}_{\text{vector}}(d)}$$

* Đoạn văn bản nào vừa chứa đúng mã từ khóa (`rank_lexical = 1`) vừa đúng ngữ nghĩa (`rank_vector = 1`) sẽ vọt lên đỉnh bảng xếp hạng!
* Đoạn nào chỉ có ngữ nghĩa chung chung (`rank_vector = 2`) nhưng sai mã sản phẩm `TA135 != TA134` (không có từ `"TA134"` nên `rank_lexical = \infty`) sẽ bị tụt hạng xuống dưới đoạn có đúng mã `"TA134"`.

#### 3. Chấm lại bằng `Cross-Encoder Reranker`
* Lấy `Top-M` ứng viên cao nhất sau bước `RRF` (ví dụ `M = 15..20` đoạn) đưa qua mô hình **`Cross-Encoder Reranker`** (trong `130` là `bge-reranker-v2-m3`; trong `EAIS` là `Reranker` interface trong [intelligence/rag/semantic.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/semantic.go)).
* Khác với Vector Embedding (nén câu hỏi và đoạn văn thành 2 vector độc lập nên mất tương tác chéo từng từ), `Cross-Encoder` ghép trực tiếp `[CLS] Câu hỏi [SEP] Đoạn văn [SEP]` vào cùng một mạng Transformer Attention để so khớp từng từ của câu hỏi với từng từ của đoạn văn, cho ra điểm tương thích chuẩn xác $\text{Score}_{\text{final}}(d) \in [0, 1]$.

---

### Trạm 3.5 — Cắt Vách Đá (`Adaptive Cliff Filter / MinRatio`) & Mở Rộng Cửa Sổ Bảng (`Table Window Extension`)

Sau khi có danh sách ứng viên đã sắp xếp giảm dần theo $\text{Score}_{\text{final}}$: $s_1 \ge s_2 \ge \dots \ge s_M$:

1. **Cổng 1 — Ngưỡng sàn tuyệt đối (`MinScore Floor`):**
   * Nếu ngay cả đoạn cao điểm nhất $s_1 < \text{MinScore}$ $\rightarrow$ Kho tài liệu **không có thông tin** về câu hỏi này. Trả về danh sách rỗng `[]` (để hệ thống trung thực báo *"Chưa có tài liệu quy định về vấn đề này"* chứ không bốc rác lên bịa!).
2. **Cổng 2 — Bộ lọc Vách đá Tương đối (`Adaptive Cliff Filter / MinRatio`):**
   * Chỉ giữ lại đoạn $d_i$ nếu điểm của nó đạt ít nhất tỷ lệ `MinRatio` (ví dụ `0.55` đến `0.70`) so với điểm của đoạn tốt nhất $s_1$:
     $$\text{Keep}(d_i) \iff \big(s_i \ge \text{MinScore}\big) \;\land\; \big(s_i \ge s_1 \times \text{MinRatio}\big)$$
   * **Ví dụ:** Nếu đoạn 1 đạt điểm `0.92`, đoạn 2 đạt `0.88`, còn đoạn 3 rơi thẳng xuống vách đá chỉ còn `0.30` ($0.30 < 0.92 \times 0.60 = 0.552$) $\rightarrow$ Cắt bỏ ngay từ đoạn 3 trở đi! Chỉ đưa đúng 2 đoạn chất lượng cao vào `Context Builder`.
3. **Cổng 3 — Mở rộng Cửa sổ Bảng biểu (`extendTableWindow` & `widenTableWindow` trong EAIS):**
   * Nếu một đoạn `d_i` được giữ lại có nguồn gốc từ một bảng biểu (`SourceKind == "table"` hoặc cùng `DocumentID` có cấu trúc dòng bảng), việc chỉ lấy 1 dòng lẻ của bảng sẽ làm mất dòng tiêu đề cột (`Header`) hoặc mất các dòng anh em cần để cộng tổng.
   * Hàm `extendTableWindow` tự động kéo thêm các chunk lân cận thuộc cùng bảng đó trong cùng tài liệu (`DocumentID`) để bức tranh bảng dữ liệu nguyên vẹn 100%!

#### Ánh xạ vào Code thực tế của Trạm 3
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem toàn bộ 5 trạm con 3.1 $\rightarrow$ 3.5 tại [intelligence/rag/rag.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/rag.go#L45-L320) và [intelligence/rag/semantic.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/semantic.go#L1-L140).
* **Trong repo `130` (`ragbot`):** Xem tại [qdrant_service.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/app/services/qdrant_service.py) và [rerank_service.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/app/services/rerank_service.py).


---

## TRẠM 4: `CONTEXT BUILDER (RAG)` (LẮP RÁP GÓI SỰ THẬT ĐA NGUỒN & PHÁT HIỆN XUNG ĐỘT)

> **Tư duy Quân IT tại Trạm 4:**
> Trong các hệ thống RAG nghiệp dư, "Context" chỉ là nối vài đoạn văn bản (`string.join(chunks, "\n")`) rồi nhét vào prompt.
> Trong hệ thống AI doanh nghiệp chuẩn Quân IT, **`Context Builder` là một Bộ Lắp Ráp Hồ Sơ Sự Thật Đa Nguồn (`Multi-Source Truth Assembler`)**:
> * Nó hợp nhất **Số liệu có cấu trúc từ SQL (`Structured Facts`)** + **Đoạn văn bản quy định từ Hybrid Search (`Evidence Chunks`)** + **Kết quả tính toán/tra cứu từ `MCP Tools` (`Tool Outputs`)**.
> * Quan trọng nhất: Nó **kiểm toán chéo giữa các nguồn** ngay trước khi gọi LLM. Nếu Nguồn A (bảng SQL/PDF) và Nguồn B (tin nhắn Zalo) nói 2 con số lệch nhau, `Context Builder` đóng dấu **`Conflicts`** ngay trong hồ sơ để cấm LLM tự ý chọn bừa!

Dưới đây là giải phẫu chi tiết **3 trạm con (4.1 $\rightarrow$ 4.3)** bên trong Trạm 4:

---

### Trạm 4.1 — Lọc Chiều Chỉ Số & Gom Số Liệu SQL (`Structured Facts & AsksOf Filtering`)

Khi câu hỏi có liên quan đến thực thể (`ResolvedEntities`, ví dụ `"anh Trí"`, `"TA134"`, hoặc dự án `"Cầu Biên Hòa"`):
1. **Truy vấn kho `sourceoftruth` (`Facts`):**
   * Lấy toàn bộ các `Fact` đang còn hiệu lực tại thời điểm `AsOf` (`EffectiveFrom <= AsOf < EffectiveTo` và `SupersededBy == ""`) của các thực thể đó.
2. **Lọc theo chiều chỉ số câu hỏi yêu cầu (`AsksOf Dimension Filtering`):**
   * Một thực thể như đơn hàng của `"anh Trí"` có hàng chục chỉ số (`tong_tien_don = 520.000đ`, `tien_hang = 500.000đ`, `phi_ship = 20.000đ`, `so_luong = 10 đôi`, `kich_thuoc = 40cm`, `so_dien_thoai = 0912...`).
   * Nếu câu hỏi chỉ hỏi *"Phí ship đơn anh Trí là bao nhiêu?"* (`AskedDimensions = ["phi_ship"]`), hàm lọc trong [core/pipeline/ask.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go) chỉ giữ lại đúng các `Fact` có `Dimension == "phi_ship"` (hoặc các chỉ số liên đới trực tiếp).
   * **Tại sao phải lọc chặt `AsksOf`?** Vì nếu nhồi cả 10 con số không được hỏi vào `ContextPackage`, LLM rất dễ nhìn nhầm dòng rồi bốc số `500.000đ` (`tien_hang`) trả lời cho câu hỏi `phi_ship`! Càng ít số thừa trong Context, xác suất LLM gán nhầm số càng tiến về `0%`.

---

### Trạm 4.2 — Phát Hiện Xung Đột Chéo Giữa Số Liệu SQL & Văn Bản RAG (`Cross-Source Conflict Detection`)

Đây là lớp bảo vệ mà 99% hệ thống RAG trên thị trường không có:
Giả sử trong `ContextPackage` vừa kéo lên có:
* Từ **SQL `sourceoftruth`**: `Fact { Subject: "TA134", Dimension: "don_gia", Value: 100.000 VND, Source: "zalo_msg_90962" }`.
* Từ **Hybrid RAG `evidence_chunks`**: Một đoạn trích từ file PDF bảng giá `"Mã áo TA134: đơn giá niêm yết 120.000đ/cái"`.

#### Thuật toán Phát hiện Xung đột tại Trạm 4.2:
1. Chạy bộ `Normalizer` (`S2`) và `EntityResolver` (`S3`) ngay trên các đoạn văn bản `Chunks` vừa tìm được ở Trạm 3 để trích xuất các số liệu ngầm nằm trong văn bản (`ChunkFacts`).
2. So sánh từng cặp `(Fact_A, Fact_B)` có cùng `(Subject, Dimension, Period)`:
   $$\delta = \frac{|V_A - V_B|}{\max(|V_A|, 1)}$$
3. Nếu $\delta > \text{Tolerance}(\text{Dimension})$:
   * Tạo bản ghi `Conflict`:
     ```go
     type Conflict struct {
         Subject    string
         Dimension  string
         Period     string
         LeftValue  Value  // 100.000 VND (Nguồn: zalo_msg_90962, Authority: 60)
         RightValue Value  // 120.000 VND (Nguồn: pdf_bang_gia_2026, Authority: 100)
         Reason     string // "VALUE_MISMATCH_BEYOND_TOLERANCE"
     }
     ```
   * Đính kèm mảng `Conflicts` này vào `ContextPackage`. Khi `len(ContextPackage.Conflicts) > 0`, hệ thống ép buộc câu trả lời ở Trạm 6 phải liệt kê minh bạch cả 2 con số kèm nguồn trích dẫn (hoặc báo trạng thái `StatusContested`), tuyệt đối không được âm thầm giấu đi 1 nguồn!

---

### Trạm 4.3 — Đóng Gói Tờ Giấy Nháp Sự Thật (`ContextPackage` Struct & Evidence Indexing)

Trước khi bước sang Trạm 5 và Trạm 6, toàn bộ dữ kiện được đóng gói thành một struct bất biến `ContextPackage` mà **mọi con số và đoạn văn đều có Mã Bằng Chứng (`EvidenceID`)**:

```go
type ContextPackage struct {
    QuerySignals   QuerySignals
    Route          RouteType
    Facts          []Fact            // Mỗi Fact có FactID, Subject, Dimension, Value{Number, Unit, Approx}, Period, EvidenceID
    Chunks         []EvidenceChunk   // Mỗi Chunk có ChunkID, DocumentID, Content, Score, AsOf, Classification
    ToolOutputs    []ToolResult      // Kết quả tính toán từ Trạm 5 (MCP Calculator / External API)
    Conflicts      []Conflict        // Các mâu thuẫn phát hiện ở Trạm 4.2
    AllowedNumbers map[string]Claim  // Bảng tra cứu toàn bộ con số hợp lệ để Trạm 6.2 đối chiếu 6 chiều
}
```

#### Ánh xạ vào Code thực tế của Trạm 4
* **Trong `enterprise-ai-control-layer` (EAIS):** Xem trực tiếp quá trình lắp ráp `S6–S7`, lọc chiều chỉ số `AsksOf`, mở rộng bảng và phát hiện `Conflicts` tại [core/pipeline/ask.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/core/pipeline/ask.go#L250-L445).

---

## TRẠM 5: `MCP TOOLS & CONTROLLED ACTIONS` (CÔNG CỤ TÍNH TOÁN TẤT ĐỊNH & THỰC THI LỆNH CÓ KIỂM CHỨNG ĐỌC NGƯỢC)

> **Tư duy Quân IT tại Trạm 5:**
> Trong video, Quân IT lấy 2 ví dụ kinh điển:
> 1. **Khi cần tính toán số học:** LLM không biết làm toán chính xác (nhân chia số lẻ hay cộng 20 dòng đơn hàng bằng LLM rất dễ sai chữ số hàng đơn vị). Do đó, phải nối LLM/Pipeline với **MCP Tool `Calculator`** để máy tính thực hiện phép tính.
> 2. **Khi cần dữ liệu ngoại vi thời gian thực:** Hỏi lịch đổ bê tông ở Biên Hòa thì hệ thống gọi **MCP Tool `Weather API Biên Hòa`** để biết ngày mai có mưa lớn không, rồi kết hợp với tiến độ trong DB để lập lịch.
> 3. **Khi cần thực thi hành động ghi xuống hệ thống (`Write Action`):** Tuyệt đối không cho LLM cầm quyền gọi SQL `INSERT/UPDATE` tự do, mà phải đi qua **Đường ống Thực thi Lệnh 8 Chốt (`C0 -> C7`) có Đọc Ngược Kiểm Chứng (`ReadBack Verify`)**.

Dưới đây là giải phẫu chi tiết **2 trạm con (5.1 & 5.2)** bên trong Trạm 5:

---

### Trạm 5.1 — Công Cụ Tính Toán Tất Định & API Ngoại Vi (`Read / Compute MCP Tools`)

#### 1. Bộ tính toán gộp tất định (`Deterministic Aggregator & MCP Calculator`)
Khi Trạm 2.1 phát hiện câu hỏi có toán tử gộp (`AggregationOp != ""` như *"Tổng doanh thu 10 đơn hàng hôm nay?"*, *"Chênh lệch giữa giá niêm yết và giá sale của TA134?"*, *"Phí ship chiếm bao nhiêu phần trăm tổng đơn anh Trí?"*):
* Hệ thống **KHÔNG** đưa các con số lẻ cho LLM tự cộng hay tự chia `%`.
* Bộ `ComputeAggregate` (code thuần dùng số học `Decimal` chính xác tuyệt đối) lấy danh sách `Facts` trong `ContextPackage` và tự tính:
  * `SUM`: $V_{\text{sum}} = \sum_{i=1}^k V_i$ (chỉ cho phép cộng khi tất cả $V_i$ có **cùng đơn vị `Unit`**! Nếu 1 dòng là `VND`, 1 dòng là `USD` hoặc `đôi` $\rightarrow$ chặn ngay, không cộng bừa).
  * `DIFF`: $\Delta = V_A - V_B$.
  * `RATIO / PERCENT`: $P = \text{Round}\left(\frac{V_{\text{part}}}{V_{\text{total}}} \times 100, \; 2\right)\%$.
* Kết quả tính xong được đóng thành một `DerivedFact` có `EvidenceID = "calc_derived"` và nạp thẳng vào `ContextPackage.AllowedNumbers` để cả bước sinh câu trả lời lẫn bước khóa số `S9` đều công nhận con số vừa tính!

#### 2. Giao thức gọi `MCP External Tools` (Chuẩn Model Context Protocol)
Mỗi MCP Tool đăng ký với hệ thống qua một hợp đồng kiểu dữ liệu cứng (`ToolManifest`):
* **Trên `uat_workgpt_ai`, các MCP Tools thực tế gồm:**
  1. `mcp_order_calculator`: Tính tổng tiền giỏ hàng nhiều sản phẩm + áp mã voucher + biểu phí vận chuyển theo tỉnh/thành.
  2. `mcp_shipping_tracker`: Tra cứu trạng thái vận đơn thời gian thực từ GHN / ViettelPost / GHTK theo mã vận đơn hoặc SĐT khách.
  3. `mcp_google_sheet_live_reader`: Đọc trực tiếp ô/bảng tồn kho realtime từ `39` link Google Sheets trong bảng `zalo_workgpt_customer_document`.
  4. `mcp_report_builder`: Xuất báo cáo tổng hợp cố định ra bảng chuẩn hoặc file Excel theo đúng mẫu kế toán.

---

### Trạm 5.2 — Đường Ống Thực Thi Lệnh Ghi 8 Chốt (`C0 -> C7 Controlled Write Executor & ReadBack Verify`)

Khi người dùng (nhân viên sale, quản lý, hoặc khách hàng) ra một lệnh làm thay đổi dữ liệu trong hệ thống (ví dụ: *"Chốt đơn 10 đôi đũa nấu 40cm cho anh Trí tổng 520.000đ"*, hoặc *"Duyệt chi hoàn tiền 520.000đ cho đơn #92966"*), lệnh đó **bắt buộc** phải đi qua **8 chốt kiểm soát `C0 -> C7`** (đã được hiện thực tại [execution/commands/executor.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/commands/executor.go#L1-L235)):

```mermaid
flowchart LR
    C0["C0: Xác thực Actor\n& Tenant RLS"] --> C1["C1: Kiểm quyền kép\n(Role + Scope)"]
    C1 --> C2["C2: Khóa Idempotency\n(command_id chống đúp)"]
    C2 --> C3["C3: Tự tính số từ\nSource of Truth (0 tin LLM)"]
    C3 --> C4["C4: Cổng Hạn mức\n(Vượt trần -> PENDING_APPROVAL)"]
    C4 --> C5["C5: Ghi Atomic 1 Tx\n(Nghiệp vụ + Log + Audit)"]
    C5 --> C6["C6: ReadBack Verify\n(Mở Tx mới đọc ngược so khớp)"]
    C6 --> C7["C7: Trả biên nhận\nConfirmed Receipt"]
```

1. **Chốt `C0` (`Actor & Tenant Authentication`):** Xác thực danh tính người ra lệnh và khóa `TenantID` vào phiên RLS.
2. **Chốt `C1` (`Dual Authorization — Role & Scope Check`):** Người này có quyền thực hiện hành động `ActionType` (ví dụ `CREATE_ORDER`, `APPROVE_PAYMENT`) trên phạm vi `ScopeID` (cửa hàng/chi nhánh này) không? Không có $\rightarrow$ trả về `403 Forbidden`.
3. **Chốt `C2` (`Idempotency Lock`):** Kiểm tra khóa `command_id` trong bảng `command_log`. Nếu lệnh này đã từng chạy thành công trước đó $\rightarrow$ trả về ngay biên nhận cũ, tuyệt đối không tạo 2 đơn hàng hay chuyển tiền 2 lần.
4. **Chốt `C3` (`Deterministic Value Recomputation from Source of Truth`):**
   * **Quy tắc sống còn:** Không bao giờ tin con số tiền do LLM hoặc client truyền vào payload lệnh!
   * Hệ thống tự tra ngược vào `sourceoftruth` (ví dụ lấy đúng đơn giá chuẩn của `"đũa nấu 40cm"` $\times$ số lượng `10` + phí ship chuẩn) để tự tính ra `VerifiedAmount`. Nếu số tiền trong lệnh gửi lên lệch với số hệ thống tự tính từ `sourceoftruth` $\rightarrow$ **CHẶN ĐỨNG (`AMOUNT_MISMATCH_WITH_SOT`)**!
5. **Chốt `C4` (`Approval Threshold Gate`):**
   * So sánh `VerifiedAmount` với hạn mức được phép tự quyết của vai trò người dùng (`RoleLimit`). Nếu vượt hạn mức (ví dụ nhân viên sale chỉ được duyệt giảm giá tối đa `50.000đ`, đơn này giảm `100.000đ`) $\rightarrow$ Không ghi vào bảng chính mà chuyển trạng thái lệnh sang **`PENDING_APPROVAL`** chờ quản lý bấm duyệt.
6. **Chốt `C5` (`Atomic Triple-Write Transaction`):**
   * Trong **cùng 1 Transaction PostgreSQL**, ghi đồng thời vào 3 nơi:
     1. Bảng dữ liệu nghiệp vụ (`crm_orders` / `disbursements` / `facts`).
     2. Bảng `command_log` (đánh dấu `command_id` đã thực thi).
     3. Bảng `audit_events` (lưu dấu vết ai làm gì, số trước và sau khi sửa).
   * Commit Transaction.
7. **Chốt `C6` (`Independent ReadBack Verification` — Đọc ngược kiểm chứng bằng Transaction mới):**
   * Ngay sau khi `Commit` ở `C5` báo thành công, hệ thống **mở một Transaction đọc mới hoàn toàn**, chạy câu lệnh `SELECT` đọc ngược dòng dữ liệu vừa ghi từ đĩa PostgreSQL lên.
   * So khớp từng trường (`ID`, `TenantID`, `Subject`, `VerifiedAmount`, `Status`) giữa bản ghi đọc lên và bản ghi vừa yêu cầu ghi.
   * Nếu vì bất kỳ lỗi trigger, lỗi RLS, hay lỗi DB ngầm nào mà dòng đọc lên không khớp 100% $\rightarrow$ Báo động đỏ `CRITICAL_READBACK_FAILURE`!
8. **Chốt `C7` (`Confirmed Execution Receipt`):** Chỉ khi `C6` khớp 100% mới trả biên nhận thành công kèm mã `ReceiptID` về cho người dùng.

---

## TRẠM 6: `LLM + DETERMINISTIC SIDECARS & FIDELITY GUARDS` (DIỄN ĐẠT ĐẦU RA, KHÓA SỐ LIỆU 6 CHIỀU & HẬU KIỂM CHẠY NỀN)

> **Tư duy Quân IT tại Trạm 6:**
> Đến Trạm 6, mọi dữ liệu cần thiết đã nằm gọn trong `ContextPackage` với độ chính xác 99.9%.
> Lúc này, **LLM chỉ được phép làm một công việc duy nhất: "Thông dịch viên ngôn ngữ"** — biến gói dữ liệu khô khan trong `ContextPackage` thành câu trả lời tiếng Việt lịch sự, mạch lạc cho con người đọc.
> Và ngay sau lưng LLM là **Cổng Khóa Số Liệu 6 Chiều (`6-Dimensional Numeric Fidelity Guard`)**: hễ LLM "ngứa miệng" bịa thêm 1 con số, đổi đơn vị, làm tròn bừa, hay gắn nhầm số của khách A sang khách B, cổng này sẽ **bắt sống trong `< 1ms` và hủy câu trả lời của LLM ngay lập tức!**

Dưới đây là giải phẫu chi tiết **4 trạm con (6.1 $\rightarrow$ 6.4)** bên trong Trạm 6:

---

### Trạm 6.1 — Ba Chế Độ Sinh Câu Trả Lời (`S8: Template vs. Extractive vs. Constrained LLM Synthesis`)

Hệ thống không gọi LLM một cách mù quáng cho mọi câu trả lời, mà chọn 1 trong 3 chế độ dựa theo `RouteType` và cấu hình `answer_mode`:

1. **Chế độ 1 — Khung Tất Định (`Template Mode` — `0` gọi LLM):**
   * *Áp dụng cho:* `RouteStructuredFact` (hỏi giá sản phẩm, hỏi tổng tiền đơn hàng, hỏi số lượng tồn kho, hỏi số điện thoại).
   * *Cơ chế:* Điền trực tiếp struct `Fact` từ `ContextPackage` vào khung câu trả lời chuẩn:
     * Ví dụ: `"Tổng tiền đơn hàng đũa nấu 40cm của anh Trí là 520.000 VND (kỳ: 2026-11-23) [Nguồn: msg_92966]."`
   * *Ưu điểm tuyệt đối:* Thời gian phản hồi `< 2ms`, chi phí token `= 0đ`, xác suất ảo giác `= 0.000%`.
2. **Chế độ 2 — Trích Xuất Nguyên Văn (`Extractive Mode` — `0` gọi LLM sinh tự do):**
   * *Áp dụng cho:* Khi tra cứu điều khoản pháp lý/quy định nghiêm ngặt hoặc khi cổng LLM bị lỗi/timeout.
   * *Cơ chế:* Trích nguyên văn các câu khớp nhất trong `EvidenceChunk` kèm mã tài liệu `[ChunkID]`.
3. **Chế độ 3 — Tổng Hợp Có Ràng Buộc Bằng LLM (`Constrained LLM Synthesis` với `Temperature = 0`):**
   * *Áp dụng cho:* Câu hỏi tổng hợp từ nhiều đoạn văn bản và số liệu (`RouteKnowledgeRAG` / `RouteHybrid`).
   * *Cấu trúc đầu ra bắt buộc của LLM (`Structured Answer Output`):*
     Không cho LLM chỉ trả về một cục chữ `string` suông, mà ép LLM trả về cả **Văn bản trả lời (`Text`)** lẫn **Bảng kê khai từng con số đã dùng (`Claims`)**:
     ```go
     type GeneratedAnswer struct {
         Text      string   `json:"text"`      // "Dạ đơn 10 đôi đũa nấu 40cm của anh Trí có tổng tiền 520.000đ, trong đó phí ship là 20.000đ [msg_92966]."
         Citations []string `json:"citations"` // ["msg_92966"]
         Claims    []Claim  `json:"claims"`    // Bắt buộc kê khai mọi con số xuất hiện trong Text!
     }

     type Claim struct {
         Subject    string `json:"subject"`     // "anh Trí"
         Dimension  string `json:"dimension"`   // "tong_tien_don"
         Value      Value  `json:"value"`       // {Number: 520000, Unit: "VND", Approx: false}
         Period     string `json:"period"`      // "2026-11-23"
         EvidenceID string `json:"evidence_id"` // "msg_92966"
     }
     ```

---

### Trạm 6.2 — Cổng Khóa Số Liệu 6 Chiều (`S9: 6-Dimensional Numeric Fidelity Guard` — 100% Code Thuần)

> **Tại sao hầu hết các hệ thống dùng "LLM-as-a-Judge" (dùng 1 con AI thứ hai để chấm câu trả lời của con AI thứ nhất) vẫn thất bại?**
> Vì con AI thứ hai cũng là mô hình xác suất, cũng mù toán và cũng bị lừa bởi văn phong mượt mà của con AI thứ nhất!
> Trong `enterprise-ai-control-layer` ([reliability/validation/validator.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/validation/validator.go#L1-L340)), Trạm 6.2 được viết bằng **100% Code Go Tất Định** kiểm tra qua **3 vòng khóa thép**:

#### Vòng 1 — Kiểm toán Bề mặt Văn bản Độc lập (`Independent Surface Number Scanner — CountNumbers`)
LLM rất khôn lỏi: có khi nó viết con số bịa vào trong phần chữ `Text`, nhưng nó lại cố tình **không kê khai** con số đó vào mảng `Claims` để trốn kiểm tra!
Để chặn mánh khóe này:
1. Bộ `Validator` chạy hàm `CountNumbers(answer.Text)` (dùng chính bộ tách số tiếng Việt tất định ở Trạm 1.2) để tự đếm và lôi ra **tất cả các con số thực sự xuất hiện trên bề mặt câu trả lời `answer.Text`** (sau khi đã loại bỏ các mã số định danh như ` Điều 12 `, mã ` TA134 `, ngày tháng ` 23/11/2026 `).
2. **Luật Chặn 1 (`Unbound Number Rule`):**
   $$\text{CountNumbers}(\text{answer.Text}) > \text{len}(\text{answer.Claims}) \implies \text{\textbf{BLOCK NGAY LẬP TỨC!} (`UNBOUND_NUMBER_IN_TEXT`)}$$
   Mọi con số viết ra trong chữ đều bắt buộc phải có hồ sơ `Claim` đứng tên chịu trách nhiệm!

#### Vòng 2 — Đối chiếu 6 Chiều cho từng `Claim` (`6-Dimensional Claim Binding`)
Với mỗi con số $c \in \text{answer.Claims}$ (và con số quét từ `answer.Text`), bộ `Validator` tìm trong `ContextPackage` xem có bản ghi Sự Thật $f \in \text{ContextPackage.Facts} \cup \text{ChunkFacts}$ nào khớp đồng thời **cả 6 chiều** sau đây không:

| Chiều kiểm tra | Công thức so khớp tất định | Bắt sống lỗi ảo giác nào của LLM? | Ví dụ thực tế trên `uat_workgpt_ai` |
| :--- | :--- | :--- | :--- |
| **Chiều 1: Giá trị số (`Number`)** | $c.\text{Value.Number} == f.\text{Value.Number}$ *(hoặc nằm trong tập số dẫn xuất `%` hợp lệ `lenientNumbers`)* | Chặn LLM tự làm tròn số, cộng nhầm, hoặc bịa số không có trong Context. | Context là `520.000`, LLM viết `500.000` hoặc `525.000` $\rightarrow$ **CHẶN (`NUMBER_MISMATCH`)**! |
| **Chiều 2: Đơn vị (`Unit`)** | $\text{CanonicalUnit}(c.\text{Unit}) == \text{CanonicalUnit}(f.\text{Unit})$ + kiểm tra `ForbidUnitWords` trên văn bản | Chặn LLM giữ đúng con số nhưng đổi sai đơn vị (vd: từ `đồng` sang `USD`, từ `đôi` sang `hộp`, từ `lít` sang `km`). | Context là `10 đôi`, LLM viết `"10 hộp đũa nấu"` $\rightarrow$ **CHẶN (`UNIT_MISMATCH`)**! |
| **Chiều 3: Chủ thể (`Subject`)** | $\text{CanonicalEntity}(c.\text{Subject}) == \text{CanonicalEntity}(f.\text{Subject})$ | **Chống "Râu ông nọ cắm cằm bà kia" (`Cross-Row Misattribution`)**: Con số có thật trong Context nhưng là của dòng khác/khách khác! | Context có `anh Trí: 520.000đ` và `chị Lan: 300.000đ`. LLM viết `"Đơn của anh Trí là 300.000đ"` $\rightarrow$ Số `300.000` có trong Context nhưng sai `Subject` $\rightarrow$ **CHẶN (`SUBJECT_MISMATCH`)**! |
| **Chiều 4: Chiều chỉ số (`Dimension`)** | $c.\text{Dimension} == f.\text{Dimension}$ + kiểm tra `ForbidDimensions` | Chặn LLM lấy số của cột này gán sang cột kia trên cùng 1 dòng. | Cùng của `anh Trí`, nhưng LLM lấy `20.000đ` (`phi_ship`) viết thành `"Tiền hàng của anh Trí là 20.000đ"` (`tien_hang`) $\rightarrow$ **CHẶN (`DIMENSION_MISMATCH`)**! |
| **Chiều 5: Kỳ thời gian (`Period`)** | $c.\text{Period} == f.\text{Period}$ | Chặn LLM lấy doanh thu tháng trước báo cáo thành doanh thu tháng này. | Số của kỳ `2026-10` mà LLM gắn vào kỳ `2026-11` $\rightarrow$ **CHẶN (`PERIOD_MISMATCH`)**! |
| **Chiều 6: Cờ xấp xỉ (`Approx`)** | $f.\text{Value.Approx} == \text{true} \implies \text{HasApproxWord}(\text{answer.Text}) == \text{true}$ | Chặn LLM biến một con số ước lượng tạm tính thành con số cam kết chắc nịch. | Tin nhắn gốc là *"dự kiến khoảng 520.000đ"* (`Approx=true`), LLM viết *"Chính xác là 520.000đ"* (làm mất từ *"khoảng"*) $\rightarrow$ **CHẶN (`APPROX_QUALIFIER_DROPPED`)**! |

#### Vòng 3 — Khóa Trích dẫn, Khóa Xung đột & Khóa Bảo mật (`Citation, Conflict & Secret Guards`)
1. **Khóa Trích dẫn (`Citation Integrity`):** Mọi `EvidenceID` mà LLM trích dẫn trong `answer.Citations` phải thực sự nằm trong `ContextPackage` (chặn LLM bịa mã trích dẫn giả `[doc_999]`).
2. **Khóa Xung đột (`Conflict Disclosure Rule`):** Nếu `len(ContextPackage.Conflicts) > 0` (Trạm 4.2 đã phát hiện 2 nguồn mâu thuẫn nhau), câu trả lời bắt buộc phải trình bày cả 2 giá trị của 2 nguồn trong `Conflicts`. Nếu LLM chỉ nêu 1 số và ỉm đi số kia $\rightarrow$ **CHẶN (`UNRESOLVED_CONFLICT_HIDDEN`)**!
3. **Khóa Bảo mật (`Secret Classification Guard`):** Nếu bất kỳ `Chunk` hay `Fact` nào có `Classification == Secret` bị lọt xuống tới bước này $\rightarrow$ **CHẶN ĐỨNG (`SECRET_LEAK_BLOCKED`)**.

#### Điều gì xảy ra khi Trạm 6.2 bấm nút `CHẶN (BLOCK)`?
* Hệ thống **không bao giờ** gửi câu trả lời lỗi của LLM cho người dùng.
* Hệ thống tự động hạ cấp an toàn (`Deterministic Fallback`):
  * Nếu trong `ContextPackage` có sẵn `Facts` chuẩn từ SQL $\rightarrow$ Tự động chuyển sang **Chế độ 1 (`Template Mode`)** xuất trực tiếp số liệu từ `Facts` mà không dùng văn của LLM nữa!
  * Nếu không thể dựng từ Template $\rightarrow$ Trả về trạng thái `StatusBlockedValidation` kèm thông báo an toàn và ghi toàn bộ nguyên nhân chặn vào `AuditTrace` (`S10`).

---

### Trạm 6.3 — Nhật Ký Hộp Trắng Bất Biến (`S10: Immutable White-Box AuditTrace`)

Mỗi lượt chạy từ `S0 -> S9` kết thúc đều phải ghi một bản ghi hộp trắng `AuditTrace` vào bảng `audit_traces` của PostgreSQL:
```go
type AuditTrace struct {
    TraceID          string
    TenantID         string
    ActorID          string
    OccurredAt       time.Time
    RawQuery         string
    NormalizedTokens []Token        // Đầu ra Trạm 1.2
    ResolvedEntities []string       // Đầu ra Trạm 1.3
    QuerySignals     QuerySignals   // Đầu ra Trạm 2.1
    RouteDecision    RouteType      // Đầu ra Trạm 2.4
    RetrievedFacts   []string       // Danh sách FactID từ Trạm 4.1
    RetrievedChunks  []ChunkScore   // Danh sách ChunkID + Điểm RRF/Rerank từ Trạm 3.4
    ConflictsFound   []Conflict     // Đầu ra Trạm 4.2
    AnswerMode       string         // "template" | "extractive" | "llm"
    ValidationResult ValidationReport // Kết quả chấm 6 chiều ở Trạm 6.2 (PASS hay BLOCK ở chiều nào)
    FinalStatus      AnswerStatus
    LatencyBreakdown map[string]int64 // Thời gian chạy (ms) của từng trạm S0..S10
}
```
**Giá trị của `AuditTrace`:** Khi sếp hỏi *"Tại sao hôm qua lúc 14:05 bot trả lời khách câu này?"*, kỹ sư chỉ cần mở đúng `TraceID` ra là thấy rõ từng con số ở cả 10 bước mà không cần đoán mò!

---

### Trạm 6.4 — Các Luồng Hậu Kiểm & Làm Giàu Chạy Nền (`Deterministic Asynchronous Sidecars`)

Để thời gian phản hồi chat cho khách hàng luôn nhanh, mọi tác vụ kiểm toán quản trị và làm giàu dữ liệu CRM được tách thành các **Sidecar Worker chạy nền bất đồng bộ** (đọc từ hàng đợi sự kiện sau khi có tin nhắn mới hoặc sau khi bot trả lời):

1. **Sidecar 1 — Kiểm toán Rủi ro Hội thoại (`Conversation Risk & SLA Auditor` $\rightarrow$ bảng `zalo_workgpt_audit_messages`):**
   * Trên `uat_workgpt_ai`, bảng `zalo_workgpt_audit_messages` đã có `1.189` dòng với các nhãn rủi ro cực kỳ giá trị cho ban giám đốc:
     * `churn_risk` (`334` ca): Khách có dấu hiệu muốn hủy đơn, chê đắt, chuyển sang đối thủ.
     * `bot_no_reply` / `staff_slow_reply` (`302` ca): Khách nhắn hỏi mua hàng nhưng quá $X$ phút không có bot hoặc nhân viên sale phản hồi (vi phạm SLA).
     * `complaint` (`279` ca): Khách phàn nàn hàng lỗi, giao trễ, thái độ phục vụ.
   * **Cơ chế Sidecar:** Worker chạy ngầm quét các hội thoại mới bằng bộ quy tắc SLA (đo khoảng cách timestamp giữa tin nhắn của `customer` và phản hồi của `sale_agent`) + SLM phân loại sắc thái rủi ro, rồi ghi vào bảng `zalo_workgpt_audit_messages` với khóa chống trùng:
     ```sql
     INSERT INTO zalo_workgpt_audit_messages (message_id, conversation_id, audit_type, severity, reason, created_at)
     VALUES ($1, $2, $3, $4, $5, NOW())
     ON CONFLICT (message_id, audit_type) DO NOTHING;
     ```
2. **Sidecar 2 — Tự động Làm giàu CRM (`CRM Auto-Enrichment Sidecar`):**
   * Chạy nền luồng Trạm 1.3 & 1.4 trên các tin nhắn mới để liên tục cập nhật `crm_persons`, `crm_merge_suggestions`, `crm_activities` mà không làm nghẽn luồng chat chính.

---

# NHÁNH C — LUỒNG TỰ HỌC & TINH CHỈNH MÔ HÌNH (`FEEDBACK & FINE-TUNING LOOP`)

---

## TRẠM 7: `WHITE-BOX TRACE & DOMAIN FINE-TUNING` (`TINKER` CHO SLM & `ROBOFLOW` CHO COMPUTER VISION `YOLO`)

> **Tư duy Quân IT tại Trạm 7:**
> * **Vì sao không Fine-tune ngay từ đầu?** Vì ở ngày đầu tiên, bạn chưa có tập dữ liệu thực tế đã được gán nhãn chuẩn xác của doanh nghiệp; nếu đem tài liệu PDF thô đi Fine-tune thì vừa làm hỏng khả năng suy luận của model vừa bị lạc hậu ngay ngày hôm sau khi công ty đổi giá bán.
> * **Khi nào Trạm 7 phát huy sức mạnh?** Sau khi bạn đã vận hành Trạm 1 $\rightarrow$ Trạm 6 được vài tuần, kho `AuditTrace` (`S10`) và kho `Verified Facts` (Trạm 1.5) đã tích lũy được hàng nghìn mẫu dữ liệu thật **đã qua các Cổng Toán Học và Cổng Khóa Số 6 Chiều kiểm chứng đúng 100%**. Lúc này bạn có một **"Mỏ Vàng Dữ Liệu Sạch" (`Golden Dataset`)** để Fine-tune!

Dưới đây là giải phẫu chi tiết **3 trạm con (7.1 $\rightarrow$ 7.3)** bên trong Trạm 7:

---

### Trạm 7.1 — Thu Hoạch Tập Dữ Liệu Vàng Từ Nhật Ký Hộp Trắng (`Golden Dataset Harvesting`)

Định kỳ (ví dụ mỗi cuối tuần qua Nightly Job), một script thu hoạch dữ liệu từ PostgreSQL theo 3 nhóm:
1. **Nhóm A (`Verified Extraction Pairs` từ Trạm 1.5):**
   * Lấy các tin nhắn chốt đơn/báo giá từ `zalo_workgpt_messages` mà kết quả bóc tách của SLM đã **vượt qua Cổng Đối Soát Toán Học (`VERIFIED`: $\sum \text{con} == \text{Total}$)**.
   * Ta có ngay hàng nghìn cặp `(Raw Zalo Message -> Verified Order JSON)` đúng 100% mà không tốn 1 phút công người ngồi gán nhãn tay!
2. **Nhóm B (`Hard Negative / Held Cases` từ Trạm 1.5 & Trạm 6.2):**
   * Lấy các ca bị Cổng Toán Học chặn (`HELD_MATH_MISMATCH`) hoặc bị Cổng Khóa Số 6 Chiều chặn (`StatusBlockedValidation`) đã được con người sửa lại cho đúng. Đây là những mẫu sửa lỗi đắt giá nhất để dạy model không tái phạm.
3. **Nhóm C (`Verified Routing Logs` từ Trạm 2 & Trạm 6.3):**
   * Lấy các câu hỏi thật của người dùng cùng nhãn `RouteDecision` và `ExtractedSlots` đã dẫn tới câu trả lời `PASS` ở Trạm 6.2.

---

### Trạm 7.2 — Fine-tune LoRA Cho SLM Bằng `Tinker` (Tối Ưu Hóa Trạm 1.4 & Trạm 2.2)

#### 1. Bài toán kinh tế & kỹ thuật mà `Tinker` giải quyết
Khi chưa Fine-tune, để SLM ở Trạm 2 (`Jev/Kev Router`) hoặc Trạm 1.4 (`Order Extractor`) hiểu được 30 mã sản phẩm viết tắt, từ lóng nội bộ và quy tắc riêng của công ty, bạn phải nhét một cái `System Prompt + Few-shot Examples` dài **2.500 – 4.000 tokens** vào **mọi request**:
* Tốn băng thông GPU, độ trễ `Time-To-First-Token` mất `300–500ms`.

#### 2. Quy trình Fine-tune LoRA trên `Tinker` (hoặc `Unsloth / Axolotl`)
1. Xuất tập dữ liệu từ Trạm 7.1 ra định dạng chuẩn `JSONL`:
   ```json
   {"messages": [
     {"role": "system", "content": "Classify enterprise route and extract slots."},
     {"role": "user", "content": "đơn 10 đôi đũa cả 40 của a Trí 520 cành ship 20k"},
     {"role": "assistant", "content": "{\"route\":\"ORDER_DIGEST\",\"customer\":\"anh Trí\",\"product_id\":\"prod_dua_nau_40cm\",\"qty\":10,\"unit\":\"đôi\",\"subtotal\":500000,\"ship\":20000,\"total\":520000}"}
   ]}
   ```
2. Đưa lên nền tảng **Tinker** (như Quân IT trình bày: giao diện/API quản lý huấn luyện LoRA trên hạ tầng GPU đám mây theo giờ mà không cần mua đứt server GPU trăm triệu) để huấn luyện adapter **LoRA (`rank r=16, alpha=32`)** trên model nền cỡ nhỏ (`Qwen2.5-3B-Instruct` hoặc `Llama-3.2-3B-Instruct`).
3. **Kết quả sau khi gắn LoRA Adapter vào Trạm 1.4 và Trạm 2.2:**
   * System Prompt rút ngắn từ `3.000 tokens` xuống chỉ còn **`30 tokens`**!
   * Tốc độ suy luận ở Trạm 2 giảm xuống **`< 15ms`**.
   * Model thuộc làu mọi cách gọi tên tắt (`"đũa cả 40"`, `"520 cành"`, `"TA134"`) của riêng doanh nghiệp đó.

---

### Trạm 7.3 — Fine-tune Thị Giác Máy Tính (`YOLO`) Qua `Roboflow` (Tối Ưu Hóa Trạm 1.4D)

#### 1. Bài toán thực tế trong doanh nghiệp & trên `uat_workgpt_ai`
* Trong video Quân IT: Camera lắp tại công trường xây dựng hoặc dây chuyền nhà máy có góc quay chéo đặc thù, bụi bẩn, ánh sáng ngược. Nếu lấy model nhận diện ảnh có sẵn trên mạng (hoặc hỏi GPT-4V) thì vừa chậm, vừa đắt, vừa đếm sai số lượng bao xi măng / xe tải / sản phẩm lỗi.
* Trên database `uat_workgpt_ai`: Trong bảng `zalo_workgpt_google_storage_upload` có tới **`5.371` file ảnh** khách hàng và nhân viên gửi qua Zalo (ảnh chụp màn hình biên lai chuyển khoản các ngân hàng Việt Nam, ảnh chụp sản phẩm đũa/áo bị lỗi, ảnh chụp phiếu xuất kho viết tay).

#### 2. Quy trình khép kín với `Roboflow` + `YOLOv8 / YOLOv11`
1. Lấy tập ảnh thực tế từ `zalo_workgpt_google_storage_upload` (hoặc cắt frame từ camera đúng góc lắp đặt tại kho/nhà máy) đưa lên **Roboflow**.
2. Khoanh vùng gán nhãn (`Bounding Box / Segmentation`):
   * Với bài toán kho/công trường: nhãn `bao_xi_mang`, `xe_ben`, `cong_nhan_khong_mu_bao_ho`, `san_pham_loi_cong_venh`.
   * Với bài toán ảnh chat Zalo: nhãn `bien_lai_chuyen_khoan`, `vung_so_tien_chuyen`, `vung_ma_giao_dich`, `tem_ma_sp`.
3. Dùng tính năng **Auto-Augmentation** của Roboflow (xoay nghiêng, chỉnh sáng tối, làm mờ nhẹ mô phỏng ảnh chụp điện thoại rung tay) và huấn luyện model **YOLO**.
4. Xuất trọng số model YOLO (`ONNX` / `TensorRT`) đặt ngay tại **Trạm 1.4D**:
   * Khi có ảnh mới gửi vào Zalo hoặc từ camera (`< 10ms/ảnh`), YOLO phát hiện và cắt đúng vùng đối tượng/con số chuyển thẳng vào **Trạm 1.5 (Cổng Đối Soát Toán Học)** để khớp số tiền biên lai chuyển khoản với số tiền `TotalAmount` của đơn hàng trong `crm_orders`!

---

# PHẦN THỰC THI: ĐẶT BÚT CODE TỪ ĐÂU TRƯỚC? (BẢN ĐỒ HÀNH ĐỘNG TỪNG BƯỚC)

Dù bạn chọn **Phương án 1 (Tự gõ lại từ file trắng để học sâu 100%)** hay **Phương án 2 (Cắm thẳng vào `enterprise-ai-control-layer` đang có sẵn)**, thứ tự thực hiện chuẩn xác nhất trên dataset `uat_workgpt_ai` đều đi theo **4 Chặng Tuần Tự** sau đây:

| Thứ tự ưu tiên | Chặng thực thi | Trạm được dựng | Đầu vào từ `uat_workgpt_ai` | Đầu ra kiểm chứng được ngay bằng mắt |
| :---: | :--- | :--- | :--- | :--- |
| **Chặng 1 (Làm đầu tiên)** | **Dựng bộ Từ điển Ngành & Bộ Chuẩn hóa + Cổng Toán học Tiêu hóa dữ liệu** | **Trạm 0 + Trạm 1 (`1.1 -> 1.6`)** | `92.356` dòng `zalo_workgpt_messages` (`3.323` tin đơn hàng/báo giá + `2.654` tin SĐT + `206` thẻ danh thiếp) | In ra bảng kết quả: Đơn hàng `id=92966` (`500k + 20k = 520k`) được đóng dấu `VERIFIED` nạp vào bảng `facts` / `crm_orders`; các tin lệch tổng tiền bị bắt vào bảng `HELD`; `2.000+` SĐT khách được khâu vào `crm_persons`. |
| **Chặng 2 (Làm thứ hai)** | **Dựng Bộ Định tuyến Quyết định & Cổng Hỏi Lại** | **Trạm 2 (`2.1 -> 2.4`)** | Tập câu hỏi thật của khách và sếp (câu hỏi mơ hồ, câu hỏi tra giá/đơn hàng, câu hỏi xác nhận Đúng/Sai, câu hỏi chính sách) | Bắn câu *"Báo giá đũa nấu"* $\rightarrow$ hệ thống hỏi lại *"30cm hay 40cm?"*. Bắn câu *"Đơn anh Trí 600k đúng không?"* $\rightarrow$ hệ thống trả lời *"Không. Đơn anh Trí là 520.000đ"*. |
| **Chặng 3 (Làm thứ ba)** | **Dựng Tìm kiếm Lai 5 Lớp + Context Builder + MCP Calculator** | **Trạm 3 + Trạm 4 + Trạm 5** | Các file tài liệu quy định/bảng giá trong `zalo_workgpt_google_storage_upload` + các `Facts` từ Chặng 1 | Bắn câu hỏi gõ không dấu hoặc hỏi mã SKU `TA134` $\rightarrow$ hệ thống khôi phục dấu, lọc đúng bản còn hiệu lực, trộn `BM25 + Vector RRF`, phát hiện xung đột `Conflicts` (nếu giá PDF khác giá Zalo) và đóng gói ra đúng tờ giấy nháp `ContextPackage`. |
| **Chặng 4 (Làm thứ tư)** | **Dựng Cổng Khóa Số Liệu 6 Chiều + Sidecar Audit + Xuất tập Fine-tune** | **Trạm 6 + Trạm 7** | `ContextPackage` từ Chặng 3 + câu trả lời của LLM (cố tình tiêm lỗi bịa số, đổi đơn vị, râu ông nọ cắm cằm bà kia) | Cổng `S9 Validator` bắt sống 100% các câu trả lời sai số/sai đơn vị/sai chủ thể; Sidecar tự động chấm `churn_risk` / `complaint` vào `zalo_workgpt_audit_messages`; xuất ra file `JSONL` sạch từ `AuditTrace` sẵn sàng đưa lên `Tinker`. |
