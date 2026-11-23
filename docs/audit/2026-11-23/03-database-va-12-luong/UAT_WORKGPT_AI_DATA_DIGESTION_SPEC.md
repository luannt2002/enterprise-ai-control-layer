# Đặc Tả Luồng Data Digestion & Ứng Dụng AI Thực Chiến Trên Database `uat_workgpt_ai` (`10.0.1.160:5432`)

> **Phương pháp kiểm toán:** Toàn bộ số liệu trong tài liệu này được đo trực tiếp từ `160 bảng` (`104 bảng có dữ liệu`, `56 bảng đang rỗng`) trên database `uat_workgpt_ai` (`114 MB`). Coi `uat_workgpt_ai` là một doanh nghiệp vận hành nền tảng **Omni-channel Conversational Commerce & CRM (Bán hàng, CSKH & Tổng đài đa kênh trên 12 kênh `channel_type`)**, tài liệu này chỉ rõ **`Data Digestion` sẽ đọc từ bảng nào, tiêu hóa như thế nào, đổ vào bảng nào đang bị bỏ đói, và nối tiếp với `Jev/Kev Router` + `Context Builder (RAG)` + `MCP` ra sao**.

---

## 1. Bức Tranh Toàn Cảnh `uat_workgpt_ai`: "Thượng Nguồn Ngập Lụt Dữ Liệu Thô — Hạ Nguồn CRM Đói Khô 0 Dòng"

Khi đo trực tiếp 160 bảng của `uat_workgpt_ai`, một nghịch lý kiến trúc cực lớn lộ ra ngay lập tức: **Hệ thống đã thiết kế sẵn bộ bảng CRM, Đơn hàng, Sản phẩm, Định danh đa kênh và Transcript cuộc gọi rất bài bản ở hạ nguồn, nhưng lại thiếu tầng `Data Digestion` ở giữa để bóc dữ liệu từ thượng nguồn đổ xuống!**

### Bảng đối chiếu Số liệu Thực tế trên `uat_workgpt_ai` (Đo ngày 23/11/2026)

| Phân khu nghiệp vụ | Bảng Thượng Nguồn (Dữ liệu thô phi cấu trúc đang có sẵn) | Bảng Hạ Nguồn Có Cấu Trúc (Đích cần phục vụ ERP/CRM/Báo cáo) | Lỗ hổng cần `Data Digestion` lấp đầy |
| :--- | :--- | :--- | :--- |
| **1. Hồ sơ Khách hàng & Định danh Đa kênh (Identity & Contacts)** | • `zalo_workgpt_messages`: **`92.356` tin nhắn** (có **`2.654` tin chứa SĐT di động VN** + **`206` thẻ `CONTACT_CARD`**).<br>• `zalo_workgpt_user_chat`: **`2.391` user** (chỉ **`256` user có `phone` = 10.7%**, **`16` user có `email` = 0.67%**).<br>• `zalo_workgpt_bot_connect_user`: **`5.331` kết nối**.<br>• `zalo_workgpt_group_detail`: **`22.144` thành viên** trong **`4.084` nhóm Zalo**. | • `crm_persons`: **Chỉ có `2` dòng!**<br>• `crm_person_links`: **Chỉ có `2` dòng!**<br>• `zalo_identity`: **`21` dòng**.<br>• `zalo_identity_link`: **`30` dòng**.<br>• `crm_merge_suggestions`: **`0` dòng!** | **89.3% khách chat chưa được bóc SĐT đưa vào hồ sơ**, và hàng ngàn khách chat trùng SĐT trên Zalo + Messenger + Shopee chưa được hợp nhất vào `crm_persons` & `crm_person_links`. |
| **2. Đơn hàng, Báo giá & Sản phẩm (Orders & Catalog)** | • `zalo_workgpt_messages`: **`3.323` tin nhắn chứa giá tiền / đơn hàng / mã SP**.<br>  - *VD thật `id=92966` (Messenger):* `"Dạ, đơn 10 đôi đũa nấu 40cm của anh Trí... Tổng tiền là 520.000đ (gồm 500.000đ tiền sản phẩm và 20.000đ phí ship), giao đến địa chỉ 24 Củ Chi..."`<br>  - *VD thật `id=90962..90968` (Zalo):* `"TA134: 100.000đ, size S, M, L"`, `"TA116: 96.000đ, size S, M, L"`.<br>• `zalo_workgpt_customer_document`: **`39` link Google Sheets/Docs** (`THÔNG TIN SẢN PHẨM`, `Dữ liệu thời trang`...). | • `crm_orders`: **`0` dòng!**<br>• `crm_order_items`: **`0` dòng!**<br>• `crm_products`: **`0` dòng!**<br>• `crm_payments`: **`0` dòng!**<br>• `crm_order_fulfilments`: **`0` dòng!** | Đơn hàng đã chốt trong chat (`10 đôi đũa nấu 40cm`, `500.000đ + 20.000đ ship = 520.000đ`) và bảng sản phẩm (`TA134`, `TA116`) nằm chết dưới dạng chữ trong `zalo_workgpt_messages`, còn bảng `crm_orders` và `crm_products` thì trống trơn `0` dòng! |
| **3. Kho File, Tài liệu & Hình ảnh Đa kênh (Media & Documents)** | • `zalo_workgpt_google_storage_upload`: **`6.816` file/media** từ Zalo, Messenger, WhatsApp, Line, MiniApp:<br>  - Ảnh: `4.410` `.jpg`, `928` `.png`, `33` `.jpeg`, `10` `.webp`<br>  - Tài liệu & Bảng biểu: **`140` file `.pdf`**, **`98` file `.docx`**, **`53` file `.xlsx`**, **`74` file `.txt`**, **`9` file `.doc`**.<br>  - Audio/Video: `413` `.mp4`, `138` `.webm`, `68` `.mov`, `10` `.m4a`. | • `media_dedup`: Mới chỉ dedup được **`112` dòng** (trên `6.816` file = 1.6%).<br>• Chưa có bảng lưu kết quả bóc tách hóa đơn/bảng báo giá PDF/XLSX từ `6.816` file này. | `291` file tài liệu văn phòng (`.pdf`, `.xlsx`, `.docx`) và hơn `5.300` bức ảnh khách gửi qua chat mới chỉ nằm trên Google Storage URL, chưa được tiêu hóa thành dữ liệu cấu trúc. |
| **4. Tổng đài Cuộc gọi Zalo & SIP (Voice & Call QC)** | • `zalo_workgpt_call_logs`: **`653` cuộc gọi Zalo** (tổng `6.799 giây`, trong đó có **`141` cuộc gọi có file ghi âm** `attachment_id / recording_bytes > 0` và `138` file `.webm` / `10` file `.m4a` trong bảng upload).<br>• `callcenter_cdrs`: **`39` cuộc gọi SIP tổng đài** (`757 giây` đàm thoại). | • `call_transcripts`: **`0` dòng!**<br>• `callcenter_ai_settings`: **`0` dòng!**<br>• `ai_call_feedback`: **`0` dòng!** | Có sẵn **`141` cuộc gọi có ghi âm thật**, nhưng bảng `call_transcripts` (chứa `segments`, `summary`, `qc_score`, `qc_status`) đang `0` dòng vì chưa chạy luồng Audio Digestion! |
| **5. Kiểm toán Rủi ro, SLA & Chăm sóc Khách hàng (Risk & Retention)** | • `zalo_workgpt_conversation`: **`7.061` cuộc hội thoại** (`37.945` tin USER Zalo, `26.161` tin GROUP Zalo, `4.462` tin Messenger, `2.451` tin Web, `2.268` tin WhatsApp...).<br>• `zalo_workgpt_audit_messages`: **`1.189` tin nhắn vi phạm/rủi ro** (`334` `churn_risk`, `302` `bot_no_reply`, `279` `complaint`, `67` `negative_emotion`, `57` `privacy_risk`, `47` `legal_risk`, `46` `staff_misconduct`).<br>• `zalo_workgpt_sla_notification_log`: **`28` cảnh báo trễ SLA**. | • `ai_assist_summary_cache`: Mới có **`25` dòng** (trên `7.061` hội thoại = 0.35%).<br>• `crm_activities`: **`0` dòng!**<br>• `conv_assignment`: **`0` dòng** (mới có `67` dòng log trong `conv_assignment_log`). | `1.189` cảnh báo rủi ro (`churn_risk`, `complaint`, `bot_no_reply`) nằm rời rạc ở bảng `zalo_workgpt_audit_messages`, chưa được tiêu hóa thành `crm_activities` gắn với hồ sơ khách `crm_persons` để tự động chia việc (`conv_assignment`). |

---

## 2. Thiết Kế 6 Dây Chuyền `Data Digestion` Cụ Thể Trên `uat_workgpt_ai`

Nếu coi `uat_workgpt_ai` là doanh nghiệp của bạn, dưới đây là **6 luồng `Data Digestion`** chạy trực tiếp trên các bảng hiện có, biến dữ liệu thô thành dữ liệu cấu trúc chuẩn 100%:

```mermaid
flowchart TD
    subgraph S0["DÂY CHUYỀN 0: CANONICAL INGEST GATE (Làm sạch Enum & Dedup ngay cửa vào)"]
        RawIn["Luồng tin nhắn & file từ 12 kênh"] --> CleanEnum["Chuẩn hóa Enum:<br/>• channel_type: 'ZALO'->'zalo', 'web'->'webbot', xóa 'gói test...', 'payment 1.7m'<br/>• msg_type: 'chat'->'CHAT', điền NULL (559 dòng) theo attachment/link"]
    end

    subgraph S1["DÂY CHUYỀN 1: IDENTITY & CONTACT DIGESTION (Làm giàu Hồ sơ Khách Đa Kênh)"]
        M_Text["zalo_workgpt_messages<br/>(92.356 dòng: CHAT + CONTACT_CARD + ACTION_LIST)"] --> RegexPhone["Bộ bóc tất định (0 token):<br/>• Chuẩn hóa SĐT VN (09xx / +84 -> 0xxxxxxxxx)<br/>• Bóc Email, Tên xưng hô, Địa chỉ, Link Google Maps"]
        RegexPhone --> UpsertCRM["Đổ vào:<br/>1. zalo_workgpt_user_chat (nâng phone từ 10.7% -> >80%)<br/>2. crm_persons & crm_person_links<br/>3. crm_merge_suggestions (khi trùng SĐT giữa Zalo & Messenger/Shopee)"]
    end

    subgraph S2["DÂY CHUYỀN 2: CONVERSATIONAL ORDER & CATALOG DIGESTION (Bóc Đơn Hàng & Toán Đối Soát)"]
        M_Order["Tin nhắn chốt đơn / báo giá<br/>(VD id=92966: '10 đôi đũa nấu 40cm, 500k + 20k ship = 520k')"] --> SLM_Order["SLM Structured Extract + number_format.py:<br/>{items: [{name, qty: 10, price: 50000}], subtotal: 500000, ship: 20000, total: 520000}"]
        SLM_Order --> MathGate{"Cổng Toán Đối Soát 100%:<br/>SUM(qty * unit_price) == subtotal?<br/>subtotal + ship - discount == total?"}
        MathGate -- "Khớp 100%" --> WriteOrder["Ghi thẳng vào crm_orders & crm_order_items"]
        MathGate -- "Lệch số (5%)" --> ReviewOrder["Đẩy cảnh báo cho Sale xác nhận trên Portal"]
    end

    subgraph S3["DÂY CHUYỀN 3: PRODUCT SHEET & ATTACHMENT DIGESTION (6.816 Files + 39 Google Sheets)"]
        Docs["• zalo_workgpt_customer_document (39 Google Sheets)<br/>• zalo_workgpt_google_storage_upload (140 PDF, 53 XLSX, 98 DOCX)"] --> TableParse["Layout Parser + Canonical Number Standard:<br/>• Kiểm tra SUM(rows) == Total trên PDF/XLSX<br/>• Bóc mã SP ('TA134: 100.000đ, size S,M,L')"]
        TableParse --> WriteProd["Đổ vào crm_products & Bảng Stats-Index SQL"]
    end

    subgraph S4["DÂY CHUYỀN 4: VOICE & CALL TRANSCRIPT DIGESTION (141 File Ghi Âm Cuộc Gọi)"]
        Calls["zalo_workgpt_call_logs (141 cuộc có audio)<br/>+ 138 file .webm / 10 file .m4a"] --> Whisper["Whisper STT 2 kênh + Glossary:<br/>Tách segments, tóm tắt, chấm điểm QC 5 tiêu chí"]
        Whisper --> WriteCall["Đổ vào call_transcripts & crm_activities"]
    end

    subgraph S5["DÂY CHUYỀN 5: RISK, CHURN & FUNNEL DIGESTION (1.189 Audit Messages)"]
        Audit["zalo_workgpt_audit_messages<br/>(334 churn_risk, 302 bot_no_reply, 279 complaint)"] --> DigestRisk["Gắn vào crm_activities + Chuyển stage trong chat_funnel_logs + Tạo Ticket Self-Review"]
    end
```

---

### Chi tiết kỹ thuật từng dây chuyền trên `uat_workgpt_ai`

#### Dây chuyền 0: Cổng Làm Sạch Schema & Enum (`Canonical Ingest Gate` — Bước 0 bắt buộc)
* **Hiện trạng bẩn đo được trong `uat_workgpt_ai`:**
  1. Bảng `zalo_workgpt_google_storage_upload` có `379` file ghi `channel_type = 'zalo'` nhưng `148` file ghi `channel_type = 'ZALO'` (chữ hoa).
  2. Bảng `zalo_workgpt_bot` có `46` bot ghi `channel_type = 'web'` nhưng trong `zalo_workgpt_messages` lại chia làm `2.451` tin `'web'` và `1.182` tin `'webbot'`; cộng thêm `4` dòng `'gói test zalo_oa  ch'` và `2` dòng `'payment 1.7 million '` nằm ngay trong cột `channel_type`!
  3. Bảng `zalo_workgpt_messages` có `308` dòng `zalo` và `194` dòng `messenger` bị `msg_type IS NULL`.
* **Hành động của `Data Digestion`:**
  * Chạy 1 migration chuẩn hóa toàn bộ dữ liệu lịch sử và chặn ở tầng Ingest:
    * `LOWER(TRIM(channel_type))` và ánh xạ `'web' -> 'webbot'`, dọn sạch các giá trị không phải tên kênh.
    * `UPPER(TRIM(msg_type))` và tự động suy luận `msg_type` cho `502` dòng bị `NULL` dựa trên `image`, `link`, `attachment_id`, `content`.
    * Băm `sha256` toàn bộ `6.816` dòng trong `zalo_workgpt_google_storage_upload` để điền đầy đủ bảng `media_dedup` (hiện mới có `112` dòng), tránh xử lý OCR/Embedding trùng lặp một file nhiều lần.

#### Dây chuyền 1: Tiêu hóa Định danh & Hồ sơ Khách Đa Kênh (`Identity & Contact Digestion`)
* **Đọc từ đâu?**
  * `zalo_workgpt_messages` (`92.356` dòng: tập trung vào `2.654` tin nhắn khớp regex SĐT, `206` tin `msg_type = 'CONTACT_CARD'`, `517` tin `ACTION_LIST`, và các tin chứa link Google Maps như `id=93128` `https://maps.app.goo.gl/...`).
  * `fb_page_comment` (`70` bình luận Fanpage) & `shopee_bridge_conversation` (`4` hội thoại Shopee).
* **Xử lý như thế nào?**
  1. **Code Deterministic (`0 token`):**
     * Bóc SĐT từ text và từ cấu trúc vCard/JSON của `CONTACT_CARD` / `ACTION_LIST`, chuẩn hóa về định dạng `0xxxxxxxxx` (10 chữ số).
     * Bóc Email và tọa độ/link Google Maps khách gửi.
  2. **Đổ vào bảng nào?**
     * Cập nhật ngược cột `phone`, `email` cho `2.391` bản ghi trong `zalo_workgpt_user_chat` (hiện đang trống 89.3% SĐT).
     * Tạo mới/cập nhật bản ghi trong **`crm_persons`** (hiện mới có `2` dòng!) và nối khóa ngoại đa kênh vào **`crm_person_links`** (`channel_type`, `uid`, `row_bot_id`, `zalo_core`, `fb_uid`).
     * **Phát hiện trùng khách đa kênh (`crm_merge_suggestions`):** Khi một khách nhắn trên Messenger (`channel_type = 'messenger'`) để lại SĐT `0988xxxxxx` trùng với SĐT của một tài khoản Zalo (`channel_type = 'zalo'`), tầng Digestion tự động ghi vào bảng **`crm_merge_suggestions`** (hiện đang `0` dòng) với `reason = 'same_phone'` và `score = 95` để hợp nhất lịch sử mua hàng xuyên kênh!

#### Dây chuyền 2: Tiêu hóa Đơn hàng trong Chat kèm Cổng Toán Đối Soát 100% (`Conversational Order Digestion`)
Hãy nhìn tin nhắn thật `id = 92966` trên `uat_workgpt_ai`:
> *"Dạ, đơn **10 đôi đũa nấu 40cm** của **anh Trí** đã được báo cho nhân viên xử lý rồi ạ. **Tổng tiền là 520.000đ** (gồm **500.000đ tiền sản phẩm** và **20.000đ phí ship**), giao đến **địa chỉ 24 Củ Chi**..."*

* **Tại sao đây là ví dụ hoàn hảo cho bài toán `Data Digestion` trong video?**
  * Trong `uat_workgpt_ai`, bảng `crm_orders` và `crm_order_items` đã có sẵn đầy đủ các cột toán học:
    * `crm_orders`: `subtotal`, `discount_total`, `vat_total`, `total`, `paid_amount`, `due_amount`, `channel_type`, `source_bot_id`, `person_id`.
    * `crm_order_items`: `name`, `unit`, `quantity`, `unit_price`, `discount_amount`, `vat_amount`, `line_total`.
  * **Quy trình 3 bước của Dây chuyền 2:**
    1. **Bước 1 (SLM Extraction):** Khi phát hiện tin nhắn xác nhận đơn hoặc khách đặt hàng, SLM bóc cấu trúc thô:
       `items: [{name: "Đũa nấu 40cm", unit: "đôi", quantity_raw: "10", line_total_raw: "500.000đ"}]`, `shipping_raw: "20.000đ"`, `total_raw: "520.000đ"`, `address: "24 Củ Chi"`.
    2. **Bước 2 (Canonical Number Standard - `number_format.py`):** Quy đổi tất định `"500.000đ" -> 500000`, `"20.000đ" -> 20000`, `"520.000đ" -> 520000`, tính `unit_price = 500000 / 10 = 50000`.
    3. **Bước 3 (Cổng Toán Đối Soát `Programmatic Reconciliation Gate`):**
       Code tự động kiểm tra 2 phương trình:
       $$\sum (\text{quantity}_i \times \text{unit\_price}_i - \text{discount}_i) \stackrel{?}{=} \text{subtotal} \quad (10 \times 50.000 = 500.000)$$
       $$\text{subtotal} + \text{shipping} + \text{vat\_total} - \text{discount\_total} \stackrel{?}{=} \text{total} \quad (500.000 + 20.000 = 520.000)$$
       * **Nếu khớp 100%:** Tự động tạo đơn hàng vào bảng **`crm_orders`** và **`crm_order_items`** với `status = 'CONFIRMED'`.
       * **Nếu lệch dù chỉ 1 đồng** (do AI đọc nhầm hoặc Sale cộng nhầm tiền cho khách!): Hệ thống **chặn không cho tạo đơn tự động**, lưu trạng thái `RECONCILIATION_FAILED` và bắn thông báo ngay cho Sale: *"⚠️ Đơn của anh Trí trong chat đang lệch số: Tổng SP (500k) + Ship (20k) != Tổng báo khách"*.

#### Dây chuyền 3: Tiêu hóa Bảng Giá Sản Phẩm & File Đính Kèm (`Catalog & Attachment Digestion`)
* **Đọc từ đâu?**
  1. `zalo_workgpt_customer_document` (**`39` tài liệu Google Sheets/Docs** của các chủ shop, như `THÔNG TIN SẢN PHẨM`, `Dữ liệu thời trang`).
  2. Các tin nhắn liệt kê mã sản phẩm trong chat (như `id = 90962..90968`: `"TA134: 100.000đ, size S, M, L"`, `"TA116: 96.000đ, size S, M, L"`, `"TA125: 95.000đ, size S, M, L"`).
  3. `zalo_workgpt_google_storage_upload` (**`53` file `.xlsx`**, **`140` file `.pdf`**, **`98` file `.docx`**).
* **Xử lý như thế nào?**
  * Đọc các file Google Sheets / `.xlsx` / `.pdf` bảng giá bằng chế độ `FORMATTED_VALUE` + `Layout Parser`.
  * Dùng `number_format.py` chuẩn hóa cột giá (`100.000đ -> 100000`), kiểm tra đối soát tổng nếu là báo cáo tài chính/hóa đơn, rồi nạp thẳng vào bảng **`crm_products`** (`code = 'TA134'`, `unit_price = 100000`, `workgpt_package = '{"sizes": ["S","M","L"]}'`) của `uat_workgpt_ai` VÀ bảng **`document_service_index` (`stats_index`)** của `ragbot_v2_dev`.
  * Nhờ bước này, bảng `crm_products` (đang `0` dòng) được lấp đầy tự động từ chính các file Google Sheet mà khách hàng đã gắn vào bot!

#### Dây chuyền 4: Tiêu hóa `141` Cuộc Gọi Có Ghi Âm sang `call_transcripts` (`Voice & Call QC Digestion`)
* **Hiện trạng đo được trên `uat_workgpt_ai`:**
  * Bảng `zalo_workgpt_call_logs` có `653` cuộc gọi Zalo, trong đó có **`141` cuộc gọi đã lưu dung lượng ghi âm** (`82` cuộc `in/end_requested`, `24` cuộc `in/ended`, `18` cuộc `out/cancelled_api`, `16` cuộc `out/ended`), tương ứng với **`138` file `.webm`** và **`10` file `.m4a`** trong `zalo_workgpt_google_storage_upload`.
  * Nhưng bảng **`call_transcripts`** hiện đang có **`0` dòng**!
* **Hành động của `Data Digestion`:**
  * Chạy worker đọc các dòng trong `zalo_workgpt_call_logs` (và `callcenter_cdrs`) có file audio mà chưa có trong `call_transcripts`.
  * Đưa qua pipeline STT (`Whisper` + từ điển thuật ngữ `glossary` của ngành) để tách thành mảng `segments: jsonb` (ai nói câu gì ở giây thứ mấy), bóc các con số cam kết giá/thời gian trong cuộc gọi, chấm điểm `qc_score` và ghi vào bảng **`call_transcripts`** + tạo bản ghi sự kiện trong **`crm_activities`**.

#### Dây chuyền 5: Tiêu hóa `1.189` Cảnh báo Rủi ro & Hội thoại thành Hành động CRM (`Risk & Funnel Digestion`)
* **Hiện trạng đo được trên `uat_workgpt_ai`:**
  * Bảng `zalo_workgpt_audit_messages` đã bắt được **`1.189` tin nhắn có vấn đề**, bao gồm:
    * `334` tin `{churn_risk}` (nguy cơ khách bỏ đi)
    * `302` tin `{bot_no_reply}` (bot không trả lời được / câm)
    * `279` tin `{complaint}` (khách khiếu nại)
    * `67` tin `{negative_emotion}`, `57` tin `{privacy_risk}`, `47` tin `{legal_risk}`, `46` tin `{staff_misconduct}`.
  * Tuy nhiên, bảng `crm_activities` vẫn `0` dòng và `conv_assignment` vẫn `0` dòng!
* **Hành động của `Data Digestion`:**
  * Với `334` ca `{churn_risk}` và `279` ca `{complaint}`: Tự động ánh xạ `sender_id` sang `person_id` trong `crm_persons`, ghi sự kiện vào **`crm_activities`**, chuyển trạng thái phễu trong **`chat_funnel_logs`**, và tự động phân công nhân viên CSKH xử lý trong **`conv_assignment`**.
  * Với `302` ca `{bot_no_reply}`: Tự động gom nhóm các câu hỏi mà bot không trả lời được thành Ticket bổ sung tài liệu/luật Router cho chủ bot (đúng cơ chế **Closed-Loop Learning**).

---

## 3. Sau Khi `Data Digestion` Chạy Xong: Toàn Bộ Luồng Ứng Dụng AI Của Doanh Nghiệp `uat_workgpt_ai` Sẽ Vận Hành Ra Sao?

Khi 5 dây chuyền `Data Digestion` ở trên đã bơm đầy dữ liệu sạch 100% vào `crm_persons`, `crm_orders`, `crm_products`, `call_transcripts` và `crm_activities`, toàn bộ kiến trúc **4 Trụ Cột AI Doanh Nghiệp** (từ video) khớp vào `uat_workgpt_ai` như một cỗ máy đồng hồ:

```mermaid
flowchart LR
    P1["1. DATA DIGESTION<br/>(Biến 92.356 tin chat + 6.816 files + 141 calls<br/>thành SQL sạch trong crm_persons, crm_orders, crm_products)"] --> P2["2. DETERMINISTIC ROUTER (Jev/Kev & Signal Parser)<br/>• Hỏi giá / Khoảng giá ('TA134 giá bao nhiêu', 'áo dưới 100k')<br/>  -> Query thẳng bảng crm_products (0% bịa giá)<br/>• Hỏi đơn hàng ('Đơn đũa nấu của anh Trí tới đâu?')<br/>  -> Query thẳng crm_orders theo SĐT/person_id<br/>• Thiếu size/màu/địa chỉ -> Bắn Clarification Question"]
    P2 --> P3["3. CONTEXT BUILDER (Hybrid RAG) & MCP TOOLS<br/>• Mảnh A (SQL qua MCP): Lấy hồ sơ crm_persons + lịch sử crm_orders<br/>• Mảnh B (Vector+BM25): Lấy chính sách đổi trả / bảo hành từ PDF<br/>• Mảnh C (MCP Calculator): Tính tổng đơn + phí ship chuẩn 100%<br/>• Đẩy lên ai_assist_suggestions cho Sale duyệt hoặc trả lời khách"]
    P3 --> P4["4. DETERMINISTIC SIDECARS & HẬU KIỂM<br/>• Numeric Fidelity Check: Chặn mọi con số LLM tự bịa ngoài Context<br/>• Sidecar + Atomic Dedup: Tự bắt SĐT, tạo đơn nháp crm_orders,<br/>  gửi QR thanh toán, mời kết bạn Zalo"]
```

### Ba kịch bản chạy thật chứng minh sức mạnh trên `uat_workgpt_ai`:

1. **Kịch bản 1 — Khách hỏi giá & Đặt hàng trên Zalo/Messenger (0% Hallucination):**
   * Khách hỏi: *"Shop ơi mẫu TA134 và TA116 giá sao, lấy mình 2 cái TA134 size M và 1 cái TA116 size L ship về 24 Củ Chi thì tổng hết bao nhiêu?"*
   * **Bước Router (`query_range_parser` + `Jev/Kev`):** Nhận diện đây là câu hỏi tra giá thực thể + tính tổng đơn hàng.
   * **Bước Context Builder + MCP:**
     * Gọi SQL vào bảng `crm_products` (đã được Dây chuyền 3 nạp sạch): Lấy đúng dòng `TA134 = 100.000đ` và `TA116 = 96.000đ`.
     * Gọi **MCP Tool `calculator`**: Tính $2 \times 100.000 + 1 \times 96.000 = 296.000\text{đ}$ (chưa gồm ship).
     * Kiểm tra thông tin khách trong `crm_persons`: Thấy khách chưa có SĐT $\rightarrow$ cấu trúc Context dặn LLM báo giá chi tiết `296.000đ` và kèm **Clarification Question** xin SĐT để tính phí ship chính xác.
2. **Kịch bản 2 — Khách quay lại trên kênh khác (Shopee / Webbot) hỏi trạng thái đơn hoặc bảo hành:**
   * Nhờ **Dây chuyền 1 (`crm_person_links`)** và **Dây chuyền 2 (`crm_orders`)**, ngay khi khách đọc SĐT, `Context Builder` truy vấn 1 câu SQL lấy ra toàn bộ đơn *"10 đôi đũa nấu 40cm - 520.000đ"* mà khách đã đặt bên Messenger hôm trước, trả lời chính xác 100% mà không cần khách chụp lại màn hình chat cũ.
3. **Kịch bản 3 — Chủ doanh nghiệp / Giám đốc Kinh doanh hỏi Báo cáo Quản trị:**
   * Sếp hỏi: *"Tuần này có bao nhiêu khách khiếu nại hoặc có nguy cơ bỏ đi, và tổng giá trị các đơn hàng chốt qua Messenger là bao nhiêu?"*
   * **`Jev/Kev Router`** nhận diện `route_target == "report_builder_tool"`, `needs_generative_ai == false` $\rightarrow$ **Gọi thẳng truy vấn SQL** trên bảng `crm_orders` và `zalo_workgpt_audit_messages` / `crm_activities`, xuất bảng số liệu chính xác tuyệt đối 100%!
