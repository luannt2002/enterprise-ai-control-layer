# ĐẶC TẢ TOÀN DIỆN 12 LUỒNG KIỂM SOÁT & ỨNG DỤNG AI (`AI CONTROL FLOWS`) TRÊN TOÀN BỘ 160 BẢNG CỦA TENANT `uat_workgpt_ai`

> **Bối cảnh bài toán:**
> Khi một khách hàng doanh nghiệp (Tenant) bàn giao một database vận hành thực tế như `uat_workgpt_ai` (`160` bảng, `152.894` bản ghi trên PostgreSQL local `127.0.0.1:25433`), đội ngũ kỹ sư AI theo **Mindset Quân IT + Kiến trúc `enterprise-ai-control-layer` (EAIS)** không chỉ làm "một con bot chat", mà dựng **12 Luồng Kiểm Soát Khép Kín (`12 Deterministic AI Control Flows`)** phủ kín toàn bộ **10 Phân hệ bảng** của doanh nghiệp đó.

---

## BẢN ĐỒ 10 PHÂN HỆ BẢNG TRONG DATABASE `uat_workgpt_ai` (`160` BẢNG)

Trước khi đi vào từng luồng, toàn bộ `160` bảng của Tenant được quy hoạch thành **10 Phân hệ (`Domains`)** rõ ràng:

| Phân hệ | Các bảng chính trong `uat_workgpt_ai` (`Số dòng hiện có`) | Trạng thái hiện tại & Vấn đề cần Control |
| :--- | :--- | :--- |
| **1. Đa kênh Hội thoại (`Omnichannel Chat`)** | `zalo_workgpt_messages` (`92.356`), `zalo_workgpt_conversation` (`7.061`), `zalo_workgpt_group` (`4.084`), `zalo_workgpt_group_detail` (`22.144`), `zalo_workgpt_messages_latest` (`1.071`), `fb_page_comment` (`70`), `fb_page_post` (`47`), `shopee_bridge_conversation` (`4`), `line_session` (`2`) | Dữ liệu thô cực lớn nhưng `channel_type` bẩn (12 kiểu hoa/thường), tin gửi đúp, tin sửa lại chồng chéo. |
| **2. Định danh & Hồ sơ Khách hàng (`CRM Identity`)** | `zalo_workgpt_user_chat` (`2.391`), `zalo_identity` (`21`), `zalo_identity_link` (`30`), `crm_persons` (`2`), `crm_person_links` (`2`), `crm_merge_suggestions` (`0`), `zalo_workgpt_tag` (`91`), `zalo_workgpt_tag_user` (`144`) | `89.3%` khách trong `user_chat` trống SĐT dù khách đã nhắn `2.654` SĐT + `206` danh thiếp trong chat; `crm_persons` mới có `2` dòng. |
| **3. Sản phẩm, Đơn hàng & Thanh toán (`Orders & Catalog`)** | `crm_products` (`0`), `crm_orders` (`0`), `crm_order_items` (`0`), `crm_order_fulfilments` (`0`), `crm_order_counters` (`0`), `crm_payments` (`0`), `zalo_workgpt_manager_payment_history` (`59`) | Có `3.323` tin nhắn báo giá/chốt đơn trong chat nhưng toàn bộ bảng `crm_orders`, `crm_products`, `crm_payments` đều **`0` dòng**! |
| **4. Kho Tài liệu & File Đa phương thức (`Files & Docs`)** | `zalo_workgpt_google_storage_upload` (`6.816`: `140` PDF, `53` XLSX, `98` DOCX, `5.371` Ảnh, `148` Audio), `zalo_workgpt_customer_document` (`39` Google Sheets), `zalo_workgpt_user_documents` (`15`), `media_dedup` (`112`) | File chỉ lưu link URL thô, chưa bóc tách bảng không kẻ khung (*Borderless Tables*), chưa kiểm soát phiên bản hết hạn (`AsOf`). |
| **5. Tổng đài Cuộc gọi & AI Voice (`Call Center & Voice`)** | `zalo_workgpt_call_logs` (`653`: `141` có file ghi âm), `callcenter_cdrs` (`39`), `call_transcripts` (`0`), `ai_call_campaigns` (`0`), `ai_call_scripts` (`0`), `agent_call` (`0`) | `141` cuộc gọi có ghi âm và `148` voice chat chưa được chuyển thành chữ (`call_transcripts` = `0`), không kiểm soát được nhân viên nói gì với khách. |
| **6. Kiểm toán Rủi ro, SLA & Phễu Bán hàng (`Audit, SLA & Funnel`)** | `zalo_workgpt_audit_messages` (`1.189`: `334 churn_risk`, `302 bot_no_reply`, `279 complaint`), `zalo_workgpt_time_sla` (`4`), `zalo_workgpt_sla_notification_log` (`28`), `zalo_workgpt_care_reminder_notification` (`89`), `crm_activities` (`0`), `funnel_stages` (`27`), `chat_funnel_logs` (`168`) | Đã bắt được `1.189` tin nhắn rủi ro nhưng chưa tự động chuyển hóa thành phiếu việc cứu khách trong `crm_activities` (`0` dòng). |
| **7. Điều phối Bot, Nhân viên & Copilot (`Bot & Staff Copilot`)** | `zalo_workgpt_bot` (`305`), `zalo_workgpt_prompt` (`131`), `zalo_workgpt_setting_bot_reply_group` (`1.021`), `zalo_workgpt_auto_bot_off_state` (`0`), `conv_assignment` (`0`), `conv_assignment_log` (`67`), `ai_assist_suggestions` (`15`), `ai_assist_summary_cache` (`25`) | `131` prompt đang viết tự do không có cổng khóa số liệu 6 chiều; chưa tự động tắt bot/chuyển nhân viên khi khách giận. |
| **8. Chiến dịch Chăm sóc & Tái tiếp cận (`Campaigns & Re-engage`)** | `zalo_workgpt_campaign` (`264`), `zalo_workgpt_campaign_history` (`1.897`), `zalo_workgpt_campaign_setup_content` (`209`), `zalo_workgpt_campaign_setup_uid` (`941`), `ai_reengage_log` (`0`) | Chiến dịch gửi hàng loạt theo danh sách tĩnh, chưa dựa trên tín hiệu đơn hàng/rủi ro từ `crm_orders` và `audit_messages`. |
| **9. Liên thông ERP Ngoại vi (`ABMS / HubSpot / n8n Sync`)** | `zalo_workgpt_sync_to_abms` (`0`), `zalo_workgpt_sync_to_abms_custom` (`0`), `hubspot_portal_config` (`5`), `zalo_workgpt_manager_option_workflow` (`134`) | Bảng đồng bộ sang hệ thống ERP/CRM trung tâm (`ABMS`) đang **`0` dòng** vì thiếu dữ liệu đã qua kiểm chứng toán học. |
| **10. Quản trị Đa thuê bao & Chi phí AI (`Governance & Cost/Wallet`)** | `organizations` (`2`), `organization_members` (`3`), `zalo_workgpt_customer` (`117`), `ai_cost_rates` (`12`), `ai_pricing_items` (`23`), `ai_assist_usage` (`54`), `ai_wallets` (`0`), `ai_wallet_tx` (`0`), `ai_credit_accounts` (`0`) | Chưa bật PostgreSQL `RLS FORCE` cô lập dữ liệu giữa `117` khách hàng thuê bao; bảng ví tiền và khấu trừ token `ai_wallets` / `ai_credit_tx` đang `0` dòng. |

---

## CHI TIẾT 12 LUỒNG KIỂM SOÁT (`12 AI CONTROL FLOWS`) TRÊN DATABASE CỦA TENANT

```mermaid
flowchart TB
    subgraph L_INGEST ["TẦNG I: KIỂM SOÁT ĐẦU VÀO & TIÊU HÓA DỮ LIỆU (FLOW 1 -> FLOW 5)"]
        F1["Flow 1: Làm sạch Kênh, Khử trùng TR1-TR3 & Cô lập RLS"]
        F2["Flow 2: Tiêu hóa SĐT, Danh thiếp & Hợp nhất Danh tính Khách hàng"]
        F3["Flow 3: Tiêu hóa Danh mục Sản phẩm & Bảng giá PDF/Excel có Đối soát Tổng"]
        F4["Flow 4: Tiêu hóa Đơn hàng từ Chat qua Cổng Toán Học & Hòa giải Thẩm quyền"]
        F5["Flow 5: Tiêu hóa Cuộc gọi Ghi âm (STT) & Ảnh Biên lai Thanh toán (YOLO)"]
    end

    subgraph L_QUERY ["TẦNG II: KIỂM SOÁT HỎI ĐÁP, TƯ VẤN & HÀNH ĐỘNG (FLOW 6 -> FLOW 9)"]
        F6["Flow 6: Jev/Kev SLM Router, Cổng Hỏi Lại & Cổng Xác nhận Đúng/Sai"]
        F7["Flow 7: Hybrid Search 5 Lớp (Pre-filter AsOf + Khôi phục dấu + RRF + Cliff Filter)"]
        F8["Flow 8: Context Builder, Bắt Xung đột Nguồn & Cửa Từ Khóa Số 6 Chiều (S9)"]
        F9["Flow 9: MCP Calculator & Đường ống Thực thi Lệnh Ghi 8 Chốt (C0..C7 ReadBack Verify)"]
    end

    subgraph L_OPS ["TẦNG III: KIỂM SOÁT VẬN HÀNH, SLA, CHI PHÍ & TỰ HỌC (FLOW 10 -> FLOW 12)"]
        F10["Flow 10: Sidecar Kiểm toán Rủi ro (Churn/Complaint/SLA), Tắt Bot & Giao việc CSKH"]
        F11["Flow 11: Copilot Gợi ý trả lời, Tóm tắt Hội thoại & Đồng bộ ERP ABMS"]
        F12["Flow 12: Kiểm soát Chi phí Ví Token (Wallet) & Thu hoạch Golden Dataset Fine-tune (Tinker/Roboflow)"]
    end

    L_INGEST --> L_QUERY --> L_OPS
```

---

### FLOW 1: Luồng Chuẩn Hóa Cửa Ngõ, Khử Trùng 3 Tầng & Cô Lập Đa Thuê Bao (`Gateway Normalization, TR1–TR3 Dedup & RLS Control`)

* **Các bảng được Control:**
  * *Đầu vào:* `zalo_workgpt_messages` (`92.356`), `fb_page_comment` (`70`), `shopee_bridge_conversation` (`4`), `organizations` (`2`), `zalo_workgpt_customer` (`117`), `zalo_workgpt_account_and_bot` (`306`).
  * *Đầu ra:* Phong bì chuẩn `UnifiedEventEnvelope` + Khóa phiên PostgreSQL `RLS FORCE`.
* **Luồng làm gì từng bước?**
  1. **Cô lập cứng Tenant (`RLS FORCE`):** Ánh xạ mỗi `bot_id` / `customer_id` trong `zalo_workgpt_account_and_bot` về một `tenant_id` duy nhất. Mọi kết nối DB chạy bằng vai thường `workgpt_app` (`NOSUPERUSER NOBYPASSRLS`) và luôn gán `SELECT set_config('app.current_tenant', $1, true)` ngay đầu Transaction để khách hàng A trong `zalo_workgpt_customer` không bao giờ đọc lọt 1 dòng tin nhắn hay báo giá của khách hàng B.
  2. **Chuẩn hóa dữ liệu bẩn cột `channel_type` và `msg_type`:**
     * Quy chuẩn 12 giá trị lộn xộn (`'chat'`, `'CHAT'`, `'zalo'`, `'ZALO'`, `'web'`, `'webbot'`...) về tập enum chữ thường cố định.
     * Chữa các dòng bị ghi nhầm nội dung tiền bạc vào cột `msg_type` (như `'payment 1.7 million '`) về đúng `msg_type = 'text'` và khôi phục nội dung sang `content`.
     * Đưa toàn bộ chuỗi tiếng Việt về chuẩn Unicode `UTF-8 NFC`.
  3. **Khử trùng 3 tầng (`TR1 / TR2 / TR3`):**
     * `TR1`: Chặn trùng `id` / `msg_id` từ webhook gửi lại.
     * `TR2`: Chặn trùng mã băm `SHA256(conversation_id + sender_id + normalized_content)` trong cửa sổ `5 phút` (chặn nhân viên/khách bấm gửi đúp).
     * `TR3`: Chặn trùng báo cáo/chốt đơn sửa lại trong cùng ngày (`Supersede` — tin nhắn sửa đơn lúc sau tự động đánh dấu tin nhắn trước là `Superseded`).

---

### FLOW 2: Luồng Tiêu Hóa Danh Tính Khách Hàng & Hợp Nhất Hồ Sơ Đa Kênh (`Customer Identity Digestion & Cross-Channel Merge Control`)

* **Các bảng được Control:**
  * *Đầu vào:* `zalo_workgpt_messages` (`2.654` tin chứa SĐT + `206` tin `msg_type = 'CONTACT_CARD'`), `zalo_workgpt_user_chat` (`2.391` dòng, đang trống SĐT `89.3%`), `zalo_identity` (`21`), `zalo_identity_link` (`30`).
  * *Đầu ra (Hiện đang rỗng $\rightarrow$ Được lấp đầy):* `zalo_workgpt_user_chat.phone`, `crm_persons` (`2` dòng $\rightarrow$ hàng nghìn dòng), `crm_person_links`, `crm_merge_suggestions` (`0` dòng $\rightarrow$ danh sách gộp trùng), `zalo_workgpt_tag_user`.
* **Luồng làm gì từng bước?**
  1. **Quét & Chuẩn hóa SĐT Việt Nam (`Deterministic Phone Normalizer`):**
     * Quét nội dung `content` của tin nhắn chữ và cấu trúc JSON của tin nhắn `CONTACT_CARD`.
     * Đổi chữ `'O'` đầu số thành `'0'`, xóa dấu chấm/gạch ngang/khoảng trắng (`0912.345.678` $\rightarrow$ `0912345678`), đổi `+84`/`84` về `0`, kiểm tra đúng đầu số di động VN (`03x, 05x, 07x, 08x, 09x` đủ 10 số).
  2. **Bóc tách Tên xưng hô, Email, Địa chỉ giao hàng:**
     * Bắt mẫu danh xưng tiếng Việt (`"anh Trí"`, `"chị Lan"`, `"cô Hương"`) và địa chỉ nhận hàng đi kèm SĐT.
  3. **Cập nhật & Tạo Hồ sơ Chuẩn (`crm_persons` & `crm_person_links`):**
     * Điền SĐT chuẩn vào cột `phone` đang trống của `zalo_workgpt_user_chat`.
     * Tạo bản ghi khách hàng chuẩn trong `crm_persons` và nối khóa ngoại vào `crm_person_links`.
  4. **Cổng Phát hiện Trùng Khách Đa Kênh (`Cross-Channel Identity Merge Gate`):**
     * Nếu `phone_norm = '0912345678'` đã tồn tại ở `person_id = P1` (từ kênh Zalo), mà nay lại xuất hiện từ tài khoản `user_chat_id = U2` (trên kênh Facebook Messenger hoặc Webchat):
     * Hệ thống tự động ghi vào bảng **`crm_merge_suggestions`** kèm `evidence_msg_id` và `confidence_score = 1.0` để hợp nhất lịch sử chat và đơn hàng của cả 2 kênh về đúng 1 con người!

---

### FLOW 3: Luồng Tiêu Hóa Danh Mục Sản Phẩm, Bảng Giá & Tài Liệu Bảng Không Kẻ Khung (`Catalog & Borderless Table Digestion Control`)

* **Các bảng được Control:**
  * *Đầu vào:* `zalo_workgpt_messages` (các tin nhắn báo giá mã SP như `id=90962..90968`: `"TA134: 100.000đ, size S, M, L"`), `zalo_workgpt_google_storage_upload` (`140` PDF, `53` Excel `.xlsx`, `98` Word `.docx`), `zalo_workgpt_customer_document` (`39` link Google Sheets/Docs), `media_dedup` (`112`).
  * *Đầu ra:* `crm_products` (`0` dòng $\rightarrow$ danh mục sản phẩm chuẩn), cộng với bảng `facts` và `evidence_chunks` (của lớp kiểm soát EAIS).
* **Luồng làm gì từng bước?**
  1. **Khử trùng file bằng mã băm (`media_dedup`):** Kiểm tra `SHA256` của file PDF/Excel trước khi bóc tách để không xử lý trùng 1 file được gửi nhiều lần trong các nhóm chat.
  2. **Tiêu hóa Bảng PDF / Excel Không Kẻ Khung (`Borderless Table Parser + Cross-Foot Math Gate`):**
     * Đọc các bảng báo giá, bảng kê vật tư, báo cáo tài chính từ `140` file PDF, `53` file Excel và `39` Google Sheets.
     * Tách riêng các dòng chi tiết $r_1, \dots, r_n$ và dòng `Total / Tổng cộng` cuối bảng.
     * **Cổng Toán Học Bảng:** Kiểm tra $\sum_{i=1}^n \text{Row}_i == \text{Total}$. Nếu khớp 100% $\rightarrow$ đóng dấu `VERIFIED`. Nếu lệch $\rightarrow$ đưa vào danh sách `HELD` chỉ rõ dòng/cột bị lệch.
  3. **Tiêu hóa Tin nhắn Báo giá trong Chat:**
     * Dùng `Vietnamese Normalizer` (`S2`) + Regex/SLM bóc tách `SKU` (`TA134`), `Tên SP` (`Đũa nấu 40cm`, `Áo thun TA134`), `Đơn giá` (`100000 VND`, `50000 VND`), `Đơn vị` (`cái`, `đôi`, `hộp`), `Thuộc tính` (`size S, M, L`, `40cm`).
  4. **Hòa giải Nguồn Sự Thật (`Source of Truth Reconciler`):**
     * Nếu cùng mã `TA134` mà Bảng giá Google Sheet/PDF chính thức (`Authority = 100`) ghi một giá, còn tin nhắn chat cũ của sale (`Authority = 60`) ghi một giá khác $\rightarrow$ ưu tiên giá từ nguồn có `Authority` cao hơn và còn hiệu lực thời gian (`EffectiveFrom <= AsOf < EffectiveTo`), đồng thời nạp danh mục sản phẩm chuẩn vào **`crm_products`**.

---

### FLOW 4: Luồng Tiêu Hóa Đơn Hàng Từ Chat Qua Cổng Đối Soát Toán Học (`Order & Payment Digestion with Math Reconciliation Gate`)

* **Các bảng được Control:**
  * *Đầu vào:* `zalo_workgpt_messages` (`3.323` tin nhắn chứa thông tin đơn hàng/chốt đơn/thanh toán, ví dụ `id=92966`).
  * *Đầu ra (Hiện đang `0` dòng $\rightarrow$ Được nạp dữ liệu chuẩn):* `crm_orders`, `crm_order_items`, `crm_order_counters`, `crm_order_fulfilments`, `crm_payments`, và bảng `facts`.
* **Luồng làm gì từng bước?**
  1. **Nhận diện Tin nhắn Chốt đơn & Chuẩn hóa Số Tiền Tiếng Việt:**
     * Bộ `Vietnamese Normalizer` đổi mọi kiểu viết tiền trong tin nhắn (`"520.000đ"`, `"520k"`, `"520 cành"`, `"1,7 triệu"`) về số `Decimal` chính xác tuyệt đối.
  2. **Bóc tách Cấu trúc Đơn hàng (`OrderDraft`):**
     * Bóc ra: Khách hàng (`CustomerName`, `PersonID`), Danh sách mặt hàng (`Items: [{ProductID, Quantity, Unit, UnitPrice, LineAmount}]`), Tiền hàng (`Subtotal`), Phí vận chuyển (`ShippingFee`), Giảm giá (`Discount`), Tổng thanh toán (`TotalAmount`).
  3. **Cổng Đối Soát Toán Học 3 Tầng (`Deterministic Order Math Gate`):**
     * **Phép kiểm 1:** $\forall i, \quad \text{Quantity}_i \times \text{UnitPrice}_i == \text{LineAmount}_i$ (nếu có đơn giá từng món).
     * **Phép kiểm 2:** $\sum_{i} \text{LineAmount}_i == \text{Subtotal}$.
     * **Phép kiểm 3:** $\text{Subtotal} + \text{ShippingFee} - \text{Discount} == \text{TotalAmount}$.
     * *(Ví dụ với tin nhắn thật `id=92966`: $\text{Subtotal } 500.000 + \text{Ship } 20.000 - 0 = 520.000 == \text{Total } 520.000 \rightarrow \text{PASS 100\%}$!)*
  4. **Phán quyết Ghi DB:**
     * **Nếu `PASS 100%`:** Tăng bộ đếm `crm_order_counters`, ghi đơn hàng vào **`crm_orders`** (`status = 'VERIFIED'`), ghi chi tiết món hàng vào **`crm_order_items`**, và nếu có thông tin giao hàng/thanh toán thì ghi vào **`crm_order_fulfilments`** & **`crm_payments`**.
     * **Nếu `FAIL` (Sale cộng nhầm tiền trong tin nhắn):** Chặn không cho tạo đơn sai tiền, ghi vào bảng tạm giam `HELD_MATH_MISMATCH` và bắn cảnh báo ngay vào `zalo_workgpt_notification` để sale sửa lại với khách!

---

### FLOW 5: Luồng Tiêu Hóa Cuộc Gọi Ghi Âm (`Voice STT`) & Ảnh Biên Lai / Hàng Hóa (`YOLO Computer Vision`)

* **Các bảng được Control:**
  * *Đầu vào:* `zalo_workgpt_call_logs` (`653` cuộc gọi, trong đó `141` cuộc có URL file ghi âm), `callcenter_cdrs` (`39`), `zalo_workgpt_google_storage_upload` (`148` file audio `.webm/.m4a` + `5.371` file ảnh).
  * *Đầu ra (Hiện đang `0` dòng $\rightarrow$ Được nạp chuẩn):* `call_transcripts` (`0` dòng), `crm_payments` (`0` dòng), `crm_activities` (`0` dòng).
* **Luồng làm gì từng bước?**
  1. **Tiêu hóa Giọng nói (`Voice-to-Structured-Data`):**
     * Đưa `141` file ghi âm cuộc gọi trong `zalo_workgpt_call_logs` và `148` file tin nhắn thoại qua mô hình Speech-to-Text (`Whisper`) tách 2 kênh người nói (`Sale Agent` vs `Customer`).
     * Ghi toàn bộ nội dung văn bản, thời lượng, điểm cảm xúc (`sentiment_score`), tóm tắt cuộc gọi vào bảng **`call_transcripts`** (bảng này đã được thiết kế sẵn 33 cột trong `uat_workgpt_ai` nhưng đang `0` dòng!).
     * Đẩy nội dung chữ của `call_transcripts` qua **Flow 2, Flow 4 và Flow 10** để bắt SĐT khách đọc trong điện thoại, bắt cam kết chốt đơn qua điện thoại và kiểm tra xem telesale có báo sai giá quy định không!
  2. **Tiêu hóa Hình ảnh Biên lai Chuyển khoản & Hàng lỗi (`Roboflow YOLO + OCR -> Math Gate`):**
     * Trong `5.371` ảnh của `zalo_workgpt_google_storage_upload`, model **YOLO** (huấn luyện qua **Roboflow**) phân loại đâu là **Ảnh chụp màn hình chuyển khoản ngân hàng**, đâu là **Ảnh sản phẩm/hàng lỗi**.
     * Với ảnh biên lai chuyển khoản: Bóc ra `Số tiền chuyển`, `Mã giao dịch`, `Ngân hàng`, `Thời gian` $\rightarrow$ Đối chiếu toán học với `TotalAmount` của đơn hàng trong `crm_orders`. Khớp `100%` $\rightarrow$ Ghi nhận thanh toán vào **`crm_payments`**!

---

### FLOW 6: Luồng Định Tuyến Quyết Định `Jev/Kev SLM Router`, Cổng Hỏi Lại & Cổng Xác Nhận Đúng/Sai

* **Các bảng được Control:**
  * *Đầu vào:* Tin nhắn câu hỏi mới từ khách hàng hoặc nhân viên/sếp + Cấu hình bot trong `zalo_workgpt_bot` (`305`), `zalo_workgpt_setting_bot_reply_group` (`1.021`), `zalo_workgpt_auto_bot_off_state`.
  * *Đầu ra:* Quyết định điều hướng `RouteDecision` (`RouteClarification` | `RouteStructuredFact` | `RouteCommand` | `RouteKnowledgeRAG`).
* **Luồng làm gì từng bước?**
  1. **Kiểm tra trạng thái Bot (`Bot Gate`):** Kiểm tra `zalo_workgpt_setting_bot_reply_group` và `zalo_workgpt_auto_bot_off_state` xem hội thoại này đang do Bot trực hay đã chuyển cho nhân viên con người (`Human Handover`).
  2. **Tách tín hiệu câu hỏi (`QuerySignals` `S4`) + Gọi `Jev/Kev SLM Router` (`typed_questions` / `/v1/systemone`):**
     * Nhận diện thực thể sản phẩm/khách hàng (`crm_products`, `crm_persons`), chiều số liệu được hỏi (`don_gia`, `ton_kho`, `phi_ship`, `tong_tien_don`), và loại câu hỏi.
  3. **Cổng Hỏi Lại Khi Mơ Hồ (`RouteClarification Gate`):**
     * Nếu khách hỏi *"Đũa nấu giá bao nhiêu?"* mà trong `crm_products` có 2 mã khác giá nhau (`30cm` và `40cm`), hoặc sếp hỏi *"Xuất báo cáo doanh thu"* mà thiếu kỳ thời gian $\rightarrow$ **Dừng lại ngay lập tức và bắn câu hỏi làm rõ (`Clarification Question`)**, tuyệt đối không đoán mò.
  4. **Cổng Câu Hỏi Xác Nhận Đúng/Sai (`Confirmation Gate` Fail-Closed):**
     * Nếu khách hỏi gài số *"Mã TA134 giá 80k đúng không shop?"* trong khi giá chuẩn trong `crm_products` là `100.000đ` $\rightarrow$ Phép so sánh code tất định thấy `80000 != 100000` $\rightarrow$ Khóa cứng câu trả lời bắt buộc mở đầu bằng **"Không. Mã TA134 có giá 100.000đ..."**.
  5. **Điều hướng thông minh:**
     * Hỏi giá / đơn hàng / số liệu $\rightarrow$ Đi thẳng vào SQL `crm_products` / `crm_orders` (`0` gọi LLM).
     * Hỏi quy định / chính sách / tổng hợp $\rightarrow$ Đi xuống **Flow 7**.

---

### FLOW 7: Luồng Tìm Kiếm Lai 5 Lớp Có Tiền Lọc Thời Gian Hiệu Lực & Khôi Phục Dấu Tiếng Việt (`5-Layer Hybrid Search Control`)

* **Các bảng được Control:**
  * *Đầu vào:* Kho văn bản đã chia đoạn từ `zalo_workgpt_google_storage_upload` (`140` PDF, `53` XLSX, `98` DOCX), `zalo_workgpt_customer_document` (`39` Sheets/Docs), `zalo_workgpt_user_documents` (`15`), `zalo_workgpt_pinned_messages` (`73` tin nhắn ghim quy định trong nhóm).
  * *Đầu ra:* Tập `EvidenceChunks` chất lượng cao nhất đã qua 5 màng lọc.
* **Luồng làm gì từng bước?**
  1. **Lớp 1 — Tiền lọc cứng 4 chiều (`Hard Pre-Filter`):** Lọc đúng `Tenant RLS` + `Role` (`conv_permission`) + `Scope` + **Hiệu lực thời gian (`EffectiveFrom <= AsOf < EffectiveTo` và `SupersededBy == ""`)**. Bảng giá cũ hay chính sách khuyến mãi đã hết hạn bị loại 100% trước khi tìm.
  2. **Lớp 2 — Khôi phục dấu tiếng Việt (`restoreDiacritics`):** Khách gõ không dấu `"dua nau 40cm doi tra the nao"` $\rightarrow$ Dựa trên thống kê cặp từ (`bigram`) trong chính kho sản phẩm của Tenant, tự động khôi phục thành `"đũa nấu 40cm đổi trả thế nào"`.
  3. **Lớp 3 — Tìm kiếm song song Từ khóa (`BM25 / IDF`) + Ngữ nghĩa (`Dense Vector Cosine`):** Bắt chính xác 100% mã SKU (`TA134`), SĐT, tên riêng bằng `IDF`, đồng thời bắt câu đồng nghĩa bằng `Vector`.
  4. **Lớp 4 — Trộn thứ hạng `RRF (k=60)` + Chấm lại bằng `Cross-Encoder Reranker`**.
  5. **Lớp 5 — Cắt vách đá (`Adaptive Cliff Filter / MinRatio`) & Mở rộng cửa sổ bảng (`extendTableWindow`):** Loại bỏ toàn bộ các đoạn điểm thấp dưới `BestScore * MinRatio` để không nhồi rác vào prompt; nếu đoạn trúng là 1 dòng của bảng báo giá thì tự động kéo kèm dòng tiêu đề cột và dòng `Total` của bảng đó.

---

### FLOW 8: Luồng Lắp Ráp Gói Sự Thật (`Context Builder`), Phát Hiện Xung Đột & Cửa Từ Khóa Số 6 Chiều (`6D Fidelity Guard`)

* **Các bảng được Control:**
  * *Đầu vào:* Số liệu SQL từ `crm_products` / `crm_orders` / `facts` + Đoạn văn bản từ **Flow 7** + Cấu hình prompt từ `zalo_workgpt_prompt` (`131`) & `zalo_workgpt_system_prompt` (`1`).
  * *Đầu ra:* Câu trả lời gửi cho khách/sếp đã vượt qua kiểm toán 6 chiều + Bản ghi nhật ký hộp trắng `audit_traces` (`S10`).
* **Luồng làm gì từng bước?**
  1. **Lắp ráp `ContextPackage` & Bắt xung đột đa nguồn (`Conflict Detection`):**
     * Gom `[Facts từ SQL] + [Chunks từ Hybrid Search] + [Kết quả MCP Calculator]` vào một gói `ContextPackage`.
     * Nếu phát hiện số liệu giữa 2 nguồn lệch nhau vượt ngưỡng `Tolerance` (ví dụ tin nhắn ghim trong nhóm `zalo_workgpt_pinned_messages` ghi phí ship `15.000đ` nhưng file PDF chính sách mới ghi `20.000đ`), tự động gắn cờ **`Conflicts`** vào `ContextPackage`.
  2. **Sinh câu trả lời (`S8`):**
     * Nếu chỉ hỏi số liệu đơn thuần (`RouteStructuredFact`) $\rightarrow$ Dùng khung **`Template` (`0` gọi LLM)** hoặc mẫu trong `zalo_workgpt_bot_message_templates` (`18`) trả lời ngay trong `2ms`.
     * Nếu cần tổng hợp văn bản $\rightarrow$ Gọi LLM (`Temp = 0`) viết câu trả lời từ `ContextPackage` kèm mã trích dẫn `[EvidenceID]` và danh sách `Claims`.
  3. **Cửa Từ Khóa Số Liệu 6 Chiều (`S9 Validator` — 100% Code thuần):**
     * Bộ đếm số độc lập `CountNumbers` quét toàn bộ chữ của LLM: hễ có con số nào xuất hiện trong chữ mà không nằm trong `ContextPackage` $\rightarrow$ **CHẶN NGAY (`UNBOUND_NUMBER_IN_TEXT`)**!
     * Đối chiếu từng con số trên cả **6 chiều**: **(1) Giá trị số `Number`**, **(2) Đơn vị `Unit`**, **(3) Chủ thể `Subject`** (chống lấy giá của `TA135` gắn cho `TA134`, hoặc lấy tổng đơn của `chị Lan` gắn cho `anh Trí`), **(4) Chiều chỉ số `Dimension`** (chống lấy `phi_ship` nói thành `tien_hang`), **(5) Kỳ thời gian `Period`**, **(6) Cờ xấp xỉ `Approx`**.
     * Nếu bất kỳ chiều nào sai $\rightarrow$ **Hủy câu trả lời của LLM ngay lập tức (`StatusBlockedValidation`)** và hạ xuống trả lời bằng khung `Template` chuẩn từ SQL!

---

### FLOW 9: Luồng Công Cụ Tính Toán (`MCP Calculator`) & Thực Thi Lệnh Ghi 8 Chốt Có Đọc Ngược Kiểm Chứng (`C0..C7 ReadBack Verify`)

* **Các bảng được Control:**
  * *Đầu vào:* Yêu cầu tính toán giỏ hàng / báo cáo hoặc lệnh tạo đơn / cập nhật thanh toán / bắn lệnh sang Shopee (`shopee_bridge_command`).
  * *Đầu ra:* Ghi an toàn vào `crm_orders`, `crm_order_items`, `crm_payments`, `zalo_workgpt_manager_payment_history`, `command_log`, `audit_events`.
* **Luồng làm gì từng bước?**
  1. **`MCP Calculator` & `Report Builder`:**
     * Khi khách mua nhiều món hàng khác nhau + áp mã giảm giá + phí ship, hoặc khi sếp hỏi tổng doanh thu/tỷ lệ chuyển đổi phễu (`chat_funnel_logs`), code tất định thực hiện phép tính bằng số học `Decimal` (tuyệt đối không để LLM tự cộng nhẩm).
  2. **Đường ống 8 Chốt Ghi xuống Database (`C0 -> C7`):**
     * `C0–C1`: Xác thực người thực hiện và kiểm tra quyền kép trong `conv_permission` / `organization_members`.
     * `C2`: Khóa chống chạy đúp `Idempotency Key (command_id)` (bấm nút chốt đơn 2 lần chỉ tạo đúng 1 đơn).
     * `C3`: **Tự tính lại tổng tiền đơn hàng từ bảng giá chuẩn `crm_products` (`sourceoftruth`)** — nếu số tiền LLM truyền vào lệnh lệch với giá chuẩn trong DB $\rightarrow$ **CHẶN ĐỨNG**!
     * `C4`: Nếu mức chiết khấu/hoàn tiền vượt hạn mức của nhân viên sale $\rightarrow$ Chuyển sang trạng thái `PENDING_APPROVAL` đẩy thông báo vào `zalo_workgpt_notification` chờ sếp duyệt.
     * `C5`: Ghi Atomic trong 1 Transaction vào `crm_orders` + `command_log` + `audit_events`.
     * `C6` (**`ReadBack Verify`**): Mở một Transaction mới đọc ngược dòng đơn hàng vừa ghi từ PostgreSQL lên để so khớp từng cột. Khớp 100% mới trả biên nhận thành công (`C7`)!

---

### FLOW 10: Luồng Sidecar Kiểm Toán Rủi Ro Hội Thoại, Can Thiệp SLA, Tự Động Tắt Bot & Giao Việc CSKH (`Risk Audit, SLA & Human Handover Control`)

* **Các bảng được Control:**
  * *Đầu vào:* Tin nhắn mới trong `zalo_workgpt_messages`, cấu hình lọc `zalo_workgpt_audit_filters` (`2`), quy định SLA trong `zalo_workgpt_time_sla` (`4`).
  * *Đầu ra:* `zalo_workgpt_audit_messages` (`1.189`), `zalo_workgpt_sla_pending`, `zalo_workgpt_sla_notification_log` (`28`), `zalo_workgpt_auto_bot_off_state`, `conv_assignment`, `conv_assignment_log` (`67`), `crm_activities` (`0` dòng $\rightarrow$ tự động sinh phiếu việc), `zalo_workgpt_care_reminder_notification` (`89`), `chat_funnel_logs` (`168`).
* **Luồng làm gì từng bước?**
  1. **Đo & Bắt vi phạm cam kết SLA (`SLA Timer Gate`):**
     * Đối chiếu thời gian khách nhắn tin chờ với ngưỡng trong `zalo_workgpt_time_sla`. Hễ quá số phút quy định mà chưa có phản hồi $\rightarrow$ ghi vào `zalo_workgpt_sla_notification_log`, gắn nhãn `bot_no_reply` / `staff_slow_reply` vào `zalo_workgpt_audit_messages` (với khóa `ON CONFLICT DO NOTHING`) và bắn cảnh báo đỏ cho quản lý.
  2. **Phát hiện Khách giận (`complaint`) & Nguy cơ mất khách (`churn_risk`):**
     * Sidecar chạy ngầm phân tích sắc thái tin nhắn của khách. Khi phát hiện `complaint` (khách phàn nàn hàng lỗi, giao sai) hoặc `churn_risk` (khách đòi hủy đơn, chê đắt):
     * **Bước A (Tự động tắt Bot nhường cho Người — `Auto Human Handover`):** Ghi ngay vào bảng `zalo_workgpt_auto_bot_off_state` để dừng bot tự động (tránh việc khách đang nổi nóng mà bot lại trả lời văn mẫu vô cảm làm khách tức thêm!).
     * **Bước B (Phân công nhân viên trực — `Staff Routing`):** Tự động gán hội thoại vào bảng `conv_assignment` & `conv_assignment_log` cho nhân viên CSKH đang trực (`zalo_workgpt_cskh_staff`).
     * **Bước C (Tạo phiếu việc cứu khách vào `crm_activities`):** Tự động `INSERT` một phiếu công việc ưu tiên cao (`HIGH_PRIORITY_RETENTION`) vào bảng **`crm_activities`** và `zalo_workgpt_care_reminder_notification` kèm link trỏ thẳng tới tin nhắn gốc!
  3. **Cập nhật Phễu Bán hàng tự động (`Funnel Stage Progression`):**
     * Khi khách đi từ hỏi giá $\rightarrow$ để lại SĐT (Flow 2) $\rightarrow$ chốt đơn (Flow 4) $\rightarrow$ thanh toán (Flow 5), Sidecar tự động cập nhật trạng thái phễu của khách qua 27 nấc trong `funnel_stages` và ghi nhật ký chuyển đổi vào `chat_funnel_logs`.

---

### FLOW 11: Luồng Trợ Lý AI Copilot Cho Nhân Viên Sale & Đồng Bộ Liên Thông ERP Ngoại Vi (`Staff Copilot & ABMS/HubSpot ERP Sync Control`)

* **Các bảng được Control:**
  * *Đầu vào:* Hội thoại đang mở của nhân viên sale + Dữ liệu sạch từ `crm_persons`, `crm_orders`, `crm_products`.
  * *Đầu ra:* `ai_assist_suggestions` (`15`), `ai_assist_summary_cache` (`25`), `ai_assist_feedback` (`1`), `zalo_workgpt_sync_to_abms` (`0` dòng $\rightarrow$ đồng bộ chuẩn), `zalo_workgpt_sync_to_abms_custom`, `hubspot_portal_config` (`5`).
* **Luồng làm gì từng bước?**
  1. **Tóm tắt Hội thoại dài 100 tin nhắn trong 3 giây (`ai_assist_summary_cache`):**
     * Khi một hội thoại được chuyển từ Bot sang nhân viên sale (hoặc đổi ca trực giữa 2 nhân viên), Copilot tự động tóm tắt: *(Khách tên gì, SĐT nào, đang hỏi sản phẩm gì, đã báo giá bao nhiêu, đang vướng mắc điểm nào)* và lưu cache theo `ContentHash` vào `ai_assist_summary_cache`.
  2. **Gợi ý câu trả lời chuẩn đã khóa số liệu cho nhân viên bấm 1-Click (`ai_assist_suggestions`):**
     * Khi nhân viên đang chat với khách, Copilot chạy ngầm **Flow 6 $\rightarrow$ Flow 8** để soạn sẵn 2 phương án trả lời kèm báo giá/tồn kho chính xác 100% từ DB hiển thị ngay trên khung gõ của nhân viên (`ai_assist_suggestions`). Nhân viên chọn câu nào hoặc sửa câu nào sẽ được ghi nhận vào `ai_assist_feedback`.
  3. **Cổng Đồng bộ Liên thông sang ERP Trung tâm (`ABMS / HubSpot Sync Gate`):**
     * Trước đây bảng `zalo_workgpt_sync_to_abms` có `0` dòng vì dữ liệu chat thô không thể đẩy sang ERP.
     * Bây giờ, ngay khi một khách hàng (`crm_persons`) hoặc đơn hàng (`crm_orders`) đạt trạng thái **`VERIFIED`** (đã qua Cổng Toán Học ở Flow 4 và `ReadBack Verify` ở Flow 9), một worker tự động đóng gói bản ghi sạch đó đẩy sang hệ thống **`ABMS CRM`** (`zalo_workgpt_sync_to_abms`) và **`HubSpot`** (`hubspot_portal_config`) với cơ chế chống trùng `Idempotency Key`!

---

### FLOW 12: Luồng Kiểm Soát Chi Phí Ví Token (`AI Cost & Wallet Governance`) & Vòng Lặp Tự Học Fine-Tune (`Tinker SLM & Roboflow YOLO`)

* **Các bảng được Control:**
  * *Đầu vào:* Nhật ký hộp trắng `audit_traces` (`S10`), `ai_cost_rates` (`12`), `ai_pricing_items` (`23`), `ai_pricing_versions` (`1`), `ai_assist_usage` (`54`).
  * *Đầu ra:* `ai_wallets`, `ai_wallet_tx`, `ai_credit_accounts`, `ai_credit_tx`, `ai_export_jobs`, và tập dữ liệu huấn luyện `Golden Dataset JSONL`.
* **Luồng làm gì từng bước?**
  1. **Kiểm soát Hạn mức & Khấu trừ Ví Token theo Thời gian thực (`FinOps & Wallet Control`):**
     * Mỗi khi một Tenant gọi SLM/LLM/Embedding/STT, hệ thống tra đơn giá trong bảng `ai_cost_rates` (`12` mức giá model) và `ai_pricing_items` (`23` gói tính phí).
     * Ghi chi tiết số token tiêu thụ vào `ai_assist_usage` và thực hiện bút toán trừ hạn mức Atomic trong **`ai_wallets` / `ai_wallet_tx` / `ai_credit_accounts` / `ai_credit_tx`**.
     * Nhờ có **Flow 6 (`Template 0-LLM` cho câu hỏi số liệu)** và **Flow 1 (`Khử trùng TR1–TR3`)**, doanh nghiệp tiết kiệm được **60% – 80% chi phí token** so với việc gọi LLM cho mọi tin nhắn!
  2. **Thu hoạch `Golden Dataset` để Fine-tune LoRA cho SLM trên `Tinker` & YOLO trên `Roboflow`:**
     * Định kỳ qua bảng `ai_export_jobs`, hệ thống trích xuất:
       * Hàng nghìn cặp `(Tin nhắn chốt đơn thô -> JSON Đơn hàng đã qua Cổng Toán Học VERIFIED)` từ Flow 4.
       * Hàng nghìn cặp `(Câu hỏi của khách -> Nhãn định tuyến Router + Câu trả lời đã PASS Khóa số 6 chiều + Câu trả lời được nhân viên chấm điểm tốt trong ai_assist_feedback)` từ Flow 6, 8, 11.
     * Đưa tập dữ liệu vàng này lên **Tinker** để Fine-tune LoRA cho mô hình nhỏ (`Qwen-3B` / `Llama-8B`), giúp rút ngắn System Prompt trong `zalo_workgpt_prompt` từ `3.000 tokens` xuống `30 tokens` mà độ chính xác với ngôn ngữ ngành hàng của Tenant đạt 99%!
     * Đồng thời lấy các ảnh biên lai/hàng hóa đã xác thực từ `zalo_workgpt_google_storage_upload` đưa lên **Roboflow** để Fine-tune model **YOLO** ở Flow 5 ngày càng tinh khôn hơn.

---

## TỔNG KẾT: BẢNG KẾT QUẢ CHUYỂN ĐỔI DATABASE CỦA TENANT TRƯỚC VÀ SAU KHI ÁP 12 FLOW KIỂM SOÁT

| Phân hệ Nghiệp vụ của Tenant | Trước khi có Đội ngũ Quân IT / EAIS Control | Sau khi vận hành 12 Flow Kiểm Soát trên DB `uat_workgpt_ai` |
| :--- | :--- | :--- |
| **1. Dữ liệu Kênh & Phân quyền** | 12 `channel_type` hoa/thường lẫn lộn, `msg_type` dính rác, chưa bật RLS. | Chuẩn hóa 100% qua `UnifiedEventEnvelope`, khử trùng `TR1–TR3`, cô lập cứng bằng PostgreSQL `RLS FORCE`. |
| **2. Hồ sơ Khách hàng (`crm_persons`)** | `89.3%` khách trống SĐT, `crm_persons = 2` dòng, `crm_merge_suggestions = 0`. | Bóc sạch `2.654` SĐT & `206` danh thiếp, lấp đầy `crm_persons`, tự động gợi ý gộp khách trùng SĐT giữa Zalo & Facebook. |
| **3. Sản phẩm & Bảng giá (`crm_products`)** | `crm_products = 0` dòng; giá nằm tản mát trong chat và 140 PDF / 53 Excel. | Bóc tách tự động mã SKU, giá, size kèm đối soát tổng bảng $\sum = \text{Total}$ và hòa giải thẩm quyền `Authority` vào `crm_products`. |
| **4. Đơn hàng & Thanh toán (`crm_orders`)** | `crm_orders = 0`, `crm_order_items = 0`, `crm_payments = 0` dù có `3.323` tin chốt đơn. | Tự động lên đơn vào `crm_orders` sau khi vượt qua **Cổng Toán Học ($\text{Tiền hàng} + \text{Ship} - \text{Giảm} == \text{Tổng}$)**; đơn cộng nhầm bị chặn vào `HELD`. |
| **5. Cuộc gọi & Ảnh biên lai (`call_transcripts`)** | `call_transcripts = 0` dù có `141` file ghi âm cuộc gọi & `148` voice chat; `5.371` ảnh nằm chết. | Chuyển 100% ghi âm thành chữ trong `call_transcripts`; dùng YOLO (Roboflow) đọc ảnh biên lai khớp tiền với `crm_orders`. |
| **6. Hỏi đáp, Tư vấn & Báo cáo sếp** | Bot dễ trả lời lan man, bịa giá hoặc lấy bảng giá cũ hết hạn. | **Flow 6 $\rightarrow$ 9:** Mơ hồ $\rightarrow$ Hỏi lại (`Clarification`). Hỏi số/báo cáo $\rightarrow$ Lấy thẳng SQL/Tool (`0` gọi LLM). Tổng hợp $\rightarrow$ Lọc hiệu lực `AsOf`, bắt xung đột `Conflicts` và **Khóa số 6 chiều (`S9`)**. |
| **7. Ghi dữ liệu xuống DB (`Commands`)** | Không có cổng kiểm chứng sau khi ghi. | Đi qua **8 chốt `C0 -> C7`**: Tự tính lại tiền từ `sourceoftruth` + Ghi Atomic 1 Tx + **Mở Tx mới đọc ngược `ReadBack Verify`**. |
| **8. Rủi ro Mất khách & SLA (`crm_activities`)** | Có `1.189` log rủi ro nhưng `crm_activities = 0`, khách giận bot vẫn chat đè. | Tự động tắt bot (`auto_bot_off_state`), gán nhân viên (`conv_assignment`) và tạo phiếu việc cứu khách vào `crm_activities`. |
| **9. Liên thông ERP (`sync_to_abms`) & Ví Token** | `zalo_workgpt_sync_to_abms = 0`, `ai_wallets = 0`. | Tự động đẩy khách/đơn hàng `VERIFIED` sang ERP ABMS/HubSpot; kiểm soát chi phí token từng lượt và thu hoạch `Golden Dataset` để Fine-tune trên **Tinker**. |
