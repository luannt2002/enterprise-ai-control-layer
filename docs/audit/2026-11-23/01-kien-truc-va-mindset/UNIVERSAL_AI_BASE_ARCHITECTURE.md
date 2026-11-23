# Kiến Trúc Base Chung Cho Hệ Thống AI Doanh Nghiệp (Universal Enterprise AI Base Architecture)
## Mindset Thiết Kế Lõi Tái Sử Dụng Đa Dự Án — Ứng Dụng Thực Chiến Trên `WorkGPT Message Log` Trước, Cắm Mở Rộng Sang `ABMS CRM` Sau

> **Bài toán kiến trúc cốt lõi:**
> Làm sao để xây một **Lõi AI Doanh Nghiệp (AI Base Core)** duy nhất giải quyết triệt để bài toán **`Data Digestion` $\rightarrow$ `Deterministic Router (Jev/Kev)` $\rightarrow$ `Context Builder (RAG) & MCP` $\rightarrow$ `Fidelity Guards & Sidecars`**, sao cho:
> 1. **Không bị hard-code** vào một bảng hay một nghiệp vụ đơn lẻ.
> 2. **Triển khai ngay lập tức (Phase 1)** trên luồng **`WorkGPT Message Log` (`uat_workgpt_ai`)** để tiêu hóa `92.356` tin nhắn đa kênh + `6.816` file + `141` cuộc gọi.
> 3. **Cắm mở rộng (Phase 2)** sang **`ABMS CRM` (`abms_devnew` — 112.615 emails, 151.253 campaign leads, 22.163 billable hours, 9.521 giao dịch tài chính/kho)** hoặc bất kỳ ERP/POS nào khác chỉ bằng cách viết **1 file Adapter/Contract mới**, giữ nguyên 100% Lõi Base?

---

## 1. Mindset Thiết Kế "Base Chung": Học Từ Chính Mẫu Hình Đắt Giá Nhất Đã Có Trong Code Của Bạn

Khi kiểm toán [`workgpt_master_ragbot/src/modules/ragbot/lead/`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/lead/connectors.ts) và [`ragbot/src/ragbot/shared/`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py), chúng ta thấy 2 mầm kiến trúc cực kỳ xuất sắc đã chứng minh hiệu quả trên Production:
1. **Mẫu hình 3 trục tách rời trong `lead-sync.service.ts` ([connectors.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/lead/connectors.ts) $\rightarrow$ [enrichers.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/lead/enrichers.ts) $\rightarrow$ [sinks.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/lead/sinks.ts)):**
   * Orchestrator ở giữa hoàn toàn **không biết** Facebook, Zalo hay ABMS là gì. Nó chỉ chạy qua danh sách `Enricher[]` rồi đẩy vào `CrmSink` kèm khóa chống trùng `Idempotency-Key` (`fb:<page_id>:<psid>`). Muốn thêm nguồn làm giàu mới hay thêm CRM mới = **thêm đúng 1 class, không sửa 1 dòng nào của Orchestrator**.
2. **Mẫu hình Chuẩn hóa & Hậu kiểm Phi miền (Domain-Agnostic Primitives) trong `ragbot` ([number_format.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py), [numeric_fidelity.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/numeric_fidelity.py)):**
   * Hàm `parse_money_vn` (`"4k" -> 4000`, `"1tr499" -> 1499000`, `"4.000" -> 4000`) hay hàm bắt lỗi gán nhầm số giữa các dòng `detect_cross_row_misattribution` hoàn toàn **độc lập với ngành nghề** — dù là lít dầu công trường, đôi đũa nấu 40cm, áo thời trang `TA134`, trụ sạc xe điện `60kW`, hay bút toán kế toán trong `abms_abtransaction`, quy luật toán học của con số đều giống hệt nhau!

### Nguyên lý vàng khi dựng Base Chung: "Lõi giữ Luật Toán Học & Điều Phối — Adapter giữ Từ Vựng & Tên Bảng"

| Thứ thuộc về **BASE CORE (Viết 1 lần, dùng cho mọi dự án, cấm hard-code tên bảng)** | Thứ thuộc về **DOMAIN ADAPTER / PLUGIN (Mỗi hệ thống `WorkGPT`, `ABMS`, `Worklog` chỉ khai báo 1 gói mỏng)** |
| :--- | :--- |
| 1. **Canonical Normalizers:** Chuẩn hóa số/tiền tiếng Việt (`4k`, `1tr5`, `4.000`), chuẩn hóa SĐT (`+84 -> 0`), chuẩn hóa kích thước (`8m x 45m -> 360m2`), chuẩn hóa cấu trúc văn bản (`Chương III -> Chương 3`). | 1. **Source Connectors (Đầu đọc nguồn):** Câu SQL hoặc Webhook đọc dòng dữ liệu thô từ `zalo_workgpt_messages` (WorkGPT) hoặc `abmsco_activity_emails` (ABMS). |
| 2. **Reconciliation & Constraint Engine:** Bộ máy kiểm tra công thức toán học ($\sum \text{con} == \text{Total}$, $\text{subtotal} + \text{ship} - \text{discount} == \text{total}$, ngưỡng sàn/trần `[min, max]`, tỷ lệ định mức `A / B`). | 2. **Extraction Schema & Rules (Khuôn bóc tách & Luật đối soát):** Khai báo JSON Schema các trường cần bóc và công thức cần đối soát của từng nghiệp vụ. |
| 3. **Deterministic Decision Router (`Jev/Kev` + Signal Parser):** Cơ chế gọi Pointer-Head `/v1/systemone`, chấm ngưỡng xác suất `prob >= 0.92`, và tự động sinh `Clarification Question` khi thiếu `required_params`. | 3. **Route Taxonomy & MCP Tools:** Danh sách các nhánh (`choice`), tham số bắt buộc (`required_params`), và các câu SQL/API tra cứu vào bảng đích (`crm_products`, `abms_abtransaction`). |
| 4. **Context Builder & Hybrid Retrieval Engine:** Bộ máy ghép mảnh `[SQL + Vector/BM25 + MCP]`, phát hiện xung đột số liệu giữa các nguồn, giữ `Safety-Net Top-2` và `Cliff Filter`. | 4. **Target Sinks (Đích ghi có khóa Idempotency):** Ghi bản ghi đã đạt chuẩn 100% vào `crm_orders` / `crm_persons` (WorkGPT) hoặc `/data/Leads` / `abms_deliverynotes` (ABMS). |
| 5. **Fidelity Guards & Atomic Dedup Sidecars:** Bộ hậu kiểm `classify_answer_numbers`, `detect_cross_row_misattribution`, `detect_scope_overextension` và khóa `INSERT ... ON CONFLICT DO NOTHING`. | 5. **Sidecar Triggers:** Khai báo tín hiệu nào kích hoạt hành động ngầm nào (ví dụ: thấy SĐT $\rightarrow$ `syncLead`, thấy email + từ khóa báo giá $\rightarrow$ `sendDocEmail`). |

---

## 2. Kiến Trúc 5 Tầng Của `Universal Enterprise AI Base` (Cắm `WorkGPT` Trước $\rightarrow$ Nối `ABMS` Sau)

```mermaid
flowchart TB
    subgraph SRC["TẦNG ADAPTER NGUỒN (Source Adapters - Chỉ đổi cấu hình đọc)"]
        A_WG["Adapter #1 (LÀM TRƯỚC): WorkGPT Message Log (uat_workgpt_ai)<br/>• zalo_workgpt_messages (92.356 tin đa kênh)<br/>• google_storage_upload (6.816 PDF/XLSX/Ảnh/Audio)<br/>• zalo_workgpt_call_logs (141 cuộc gọi có ghi âm)"]
        A_ABMS["Adapter #2 (MỞ RỘNG): ABMS CRM (abms_devnew)<br/>• abmsco_activity_emails (112.615 emails)<br/>• abms_abtransaction (9.521 giao dịch)<br/>• abms_deliverynotes / receiptcards / billablehour (22.163)"]
    end

    subgraph CORE["LÕI BASE CHUNG (Universal Enterprise AI Core - Dùng chung 100%, Không biết tên bảng ngoài)"]
        C0["1. Canonical Ingestion & Envelope Normalizer<br/>Chuẩn hóa mọi nguồn về 1 khung chuẩn: UnifiedEventEnvelope<br/>{tenant_id, source_system, channel, actor_id, raw_text, attachments[], metadata}"]
        C1["2. Pluggable Digestion & Reconciliation Engine<br/>• Deterministic Extractors (Phone, Email, VN Money number_format.py, Dimensions)<br/>• SLM / Layout Parser (theo JSON Schema của Adapter)<br/>• Mathematical Reconciliation Gate (SUM == Total, Bounds Check, Cross-Field Ratio)"]
        C2["3. Universal Deterministic Router (Jev/Kev Pointer-Head + Signal Parser)<br/>• Chấm choice / noul / score trong 1 forward pass (~25ms)<br/>• Tự động bắn Clarification Question nếu thiếu required_params hoặc prob < 0.90<br/>• Rẽ thẳng sang SQL / Report Builder nếu không cần LLM"]
        C3["4. Context Builder (Multi-Source RAG) & MCP Registry<br/>• Lắp ráp: Mảnh A (SQL Stats-Index) + Mảnh B (Hybrid Vector HNSW + BM25) + Mảnh C (MCP Calculator/API)<br/>• Kiểm tra xung đột giữa các mảnh (Cross-Source Conflict Check)"]
        C4["5. Output Fidelity Guards & Idempotent Action Sidecars<br/>• Numeric Fidelity + Cross-Row Misattribution + Scope Over-extension (<1ms, 0 token)<br/>• Atomic Dedup Sidecar Executor (Idempotency-Key / ON CONFLICT DO NOTHING)"]
        C0 --> C1 --> C2 --> C3 --> C4
    end

    subgraph SINK["TẦNG ADAPTER ĐÍCH (Target Sinks & Observability Log)"]
        S_WG[("Sink #1: WorkGPT Structured DB (uat_workgpt_ai)<br/>• crm_persons & crm_person_links<br/>• crm_products & crm_orders (Verified 100%)<br/>• call_transcripts & crm_activities")]
        S_ABMS[("Sink #2: ABMS ERP/CRM (abms_devnew)<br/>• /data/Leads & abmsco_contactdetails<br/>• abms_abtransaction & abms_deliverynotes")]
        S_LOG[("Unified White-Box Audit & RAG Log<br/>• digestion_reconciliation_log (PASS / NEEDS_HUMAN)<br/>• router_decision_log & rag_request_steps<br/>• nightly_self_review_tickets")]
    end

    A_WG --> C0
    A_ABMS -. "Cắm thêm sau (0 sửa Core)" .-> C0
    C1 & C4 --> S_WG & S_ABMS & S_LOG
```

---

## 3. Thiết Kế Khuôn Hợp Đồng Chung (`Unified Envelope & Digestion Contract`) Để Base Chạy Được Cho Mọi Nguồn

Để cái Base không bao giờ bị phụ thuộc vào bảng `zalo_workgpt_messages` hay bảng `abmsco_activity_emails`, mọi dữ liệu đi vào Base đều được biến đổi qua **2 Interface chuẩn**:

### 3.1. `UnifiedEventEnvelope` (Phong bì sự kiện chuẩn hóa ở cửa vào)
Dù là tin nhắn Zalo trong WorkGPT, một file PDF báo giá, một cuộc gọi ghi âm `.webm`, hay một bức email trong ABMS, `SourceAdapter` đều bọc nó về đúng 1 cấu trúc:

```typescript
export interface UnifiedEventEnvelope {
  eventId: string;              // VD: "wg:msg:92966" hoặc "abms:email:10492"
  idempotencyKey: string;       // Khóa chống xử lý trùng: "${source}:${channel}:${externalId}"
  tenantId: string;             // org_id hoặc customer_id
  sourceSystem: 'workgpt' | 'abms' | 'worklog' | 'gamma_pos';
  channelType: 'zalo' | 'zalo_oa' | 'zalo_miniapp' | 'messenger' | 'whatsapp' | 'webbot' | 'shopee' | 'tiktok_shop' | 'line' | 'kakaotalk' | 'wechat' | 'voice_call' | 'email';
  threadId: string;             // conversation_id
  actor: {
    role: 'customer' | 'staff' | 'bot' | 'system';
    externalId: string;         // sender_id
    displayName?: string;
  };
  payload: {
    kind: 'CHAT' | 'IMAGE' | 'FILE' | 'AUDIO' | 'JSON_EVENT' | 'CONTACT_CARD' | 'FORM';
    rawText?: string;           // Nội dung tin nhắn / email
    structuredJson?: Record<string, any>; // Payload từ CONTACT_CARD hoặc msg_type='json'
    attachments?: Array<{
      url: string;
      mimeType: string;
      fileName?: string;
      sha256?: string;          // Tra bảng media_dedup để không OCR/Parse lại file trùng
    }>;
  };
  occurredAt: Date;
}
```

### 3.2. `DigestionContract` (Hợp đồng Tiêu hóa & Toán Đối Soát cắm-rút được)
Mỗi bài toán nghiệp vụ (ví dụ: *Bóc Hồ sơ Lead*, *Bóc Đơn hàng Chat*, *Bóc Bảng giá Sheet/PDF*, hay *Bóc Giao dịch Kế toán ABMS*) chỉ cần khai báo một `DigestionContract` đưa cho **Base Engine** chạy:

```typescript
export interface DigestionContract<TExtracted, TCanonical> {
  contractId: string;           // VD: "conversational_order_v1" | "lead_contact_v1" | "invoice_table_v1"

  // Bước 1: Lọc nhanh bằng code (0 token) xem sự kiện này có cần tiêu hóa không
  shouldDigest(env: UnifiedEventEnvelope): boolean;

  // Bước 2: Bóc tách chuỗi ứng viên thô (Deterministic Regex hoặc SLM/LayoutParser)
  // Lưu ý: Luôn giữ chuỗi số nguyên gốc (raw: "520.000đ", "4k", "8m x 45m")
  extractCandidates(env: UnifiedEventEnvelope): Promise<TExtracted>;

  // Bước 3: Quy đổi tất định bằng Canonical Normalizer của Base (parse_money_vn, normPhone...)
  normalizeDeterministic(raw: TExtracted): TCanonical;

  // Bước 4: Cổng Toán Đối Soát & Kiểm Ngưỡng Vật Lý (100% bằng Code)
  reconcileAndValidate(canonical: TCanonical): {
    status: 'VERIFIED_100' | 'RECONCILIATION_FAILED' | 'MISSING_REQUIRED_FIELDS';
    mathChecks: Array<{
      ruleName: string;         // VD: "sum_items_plus_ship_eq_total"
      expected: number;
      actual: number;
      passed: boolean;
    }>;
    missingFields?: string[];   // Để kích hoạt Clarification Question nếu cần
    failureReason?: string;
  };

  // Bước 5: Ghi vào Sink khi VERIFIED_100, hoặc đẩy vào Hàng đợi Duyệt khi FAILED
  commitToSink(env: UnifiedEventEnvelope, canonical: TCanonical): Promise<void>;
}
```

---

## 4. Ứng Dụng Bộ Base Này Vào `WorkGPT Message Log` (`uat_workgpt_ai`) TRƯỚC NHẤT Như Thế Nào?

Bây giờ, chúng ta lấy đúng **Base Core** ở trên và cắm **Adapter đầu tiên: `WorkGPT Message Log` (`uat_workgpt_ai`)** để giải quyết ngay 4 luồng dữ liệu thật đang nằm trong `10.0.1.160:5432/uat_workgpt_ai`:

### Bước 1: Đặt `WorkgptMessageLogSourceAdapter` đọc `uat_workgpt_messages` & `google_storage_upload`
* **Chuẩn hóa ngay khi đọc (Canonical Envelope):**
  * Tự động dịch `channel_type = 'ZALO' -> 'zalo'`, `'web' -> 'webbot'`, bỏ qua các bot rác (`'gói test zalo_oa  ch'`, `'payment 1.7 million '`).
  * Tự động dịch `msg_type = 'chat' -> 'CHAT'`, suy luận `msg_type` cho `502` dòng bị `NULL`.
  * Kiểm tra `media_dedup` bằng `sha256` cho `6.816` file trong `zalo_workgpt_google_storage_upload`.

### Bước 2: Cắm 3 `DigestionContract` đầu tiên chạy trên `92.356` tin nhắn của `uat_workgpt_ai`

| Contract cắm vào Base | Điều kiện kích hoạt (`shouldDigest`) | Bộ Chuẩn hóa Base dùng (`normalizeDeterministic`) | Cổng Toán Đối Soát (`reconcileAndValidate`) | Bảng Đích trong `uat_workgpt_ai` & `abms_devnew` |
| :--- | :--- | :--- | :--- | :--- |
| **Contract #1: `OmniChannelContactDigestion`**<br>*(Làm giàu Hồ sơ Khách & Gợi ý Gộp Khách)* | Tin nhắn thuộc `2.654` dòng khớp regex SĐT/Email, hoặc `206` dòng `CONTACT_CARD`, hoặc `msg_type = 'json'` kết bạn Zalo. | • `normPhone`: Đổi `+84988...`, `0988.040.280` $\rightarrow$ `0988040280`.<br>• Chuẩn hóa link Google Maps (`id=93128`). | • Kiểm tra độ dài 10 số, đầu số nhà mạng VN.<br>• Kiểm tra xung đột: SĐT này đã gắn với `uid` trên kênh khác chưa? | 1. Điền `phone`, `email` vào `zalo_workgpt_user_chat` (nâng từ `10.7%` lên `>80%`).<br>2. Upsert vào `crm_persons` & `crm_person_links` (từ `2` dòng lên hàng ngàn dòng).<br>3. Nếu trùng SĐT giữa Zalo và Messenger $\rightarrow$ ghi vào `crm_merge_suggestions`.<br>4. Bắn sang `AbmsSink` (`/data/Leads`) kèm `Idempotency-Key`. |
| **Contract #2: `ConversationalOrderDigestion`**<br>*(Bóc Đơn hàng Chat & Đối soát Tổng tiền)* | Hội thoại có mẫu chốt đơn / báo tổng tiền (trong `3.323` tin nhắn có số tiền, VD `id=92966`: *"đơn 10 đôi đũa nấu 40cm... Tổng 520.000đ gồm 500.000đ SP và 20.000đ ship"*). | • `parse_money_vn` ([number_format.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py)):<br>  `"500.000đ" -> 500000`<br>  `"20.000đ" -> 20000`<br>  `"520.000đ" -> 520000` | • **Phương trình 1:** $\sum (\text{qty}_i \times \text{price}_i) == \text{subtotal}$ ($10 \times 50.000 == 500.000$).<br>• **Phương trình 2:** $\text{subtotal} + \text{ship} - \text{discount} == \text{total}$ ($500.000 + 20.000 == 520.000$). | • **Nếu `VERIFIED_100`:** Ghi thẳng vào `crm_orders` & `crm_order_items` (đang `0` dòng!).<br>• **Nếu `RECONCILIATION_FAILED`:** Ghi vào log đối soát lỗi và đẩy cảnh báo lên `ai_assist_suggestions` cho nhân viên Sale sửa. |
| **Contract #3: `ProductCatalogDigestion`**<br>*(Bóc Bảng giá từ Sheet, PDF & Chat)* | `39` tài liệu Google Sheets trong `zalo_workgpt_customer_document`, `53` file `.xlsx`, `140` file `.pdf` và các tin nhắn báo giá mã SP (`id=90962..90968`: `"TA134: 100.000đ, size S, M, L"`). | • `parse_money_vn` + `_guard(min=1000, max=10^10)` (chặn số thứ tự cột `1, 2, 3` và mã timestamp 13 số).<br>• `Atomic Row-Header Chunk` ([csv_chunker.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/chunking/csv_chunker.py)). | • Kiểm tra `find_dropped_numbers` (không rớt số $\ge 4$ chữ số nào).<br>• Nếu bảng có dòng `Total`, kiểm tra $\sum \text{rows} == \text{Total}$. | 1. Ghi vào bảng `crm_products` của `uat_workgpt_ai` (đang `0` dòng!).<br>2. Ghi vào bảng `document_service_index` (`stats_index`) của `ragbot_v2_dev` để phục vụ Router tra giá SQL tất định. |

---

### Bước 3: Nối Tiếp Vào `Universal Deterministic Router` & `Context Builder` Ngay Trên `uat_workgpt_ai`

Sau khi 3 `DigestionContract` trên đã biến `zalo_workgpt_messages` thành dữ liệu sạch trong `crm_persons`, `crm_orders`, `crm_products`, luồng xử lý tin nhắn mới của khách trên WorkGPT sẽ đi qua đúng 3 bước của Base:

1. **Tầng Router (`query_range_parser` + `Jev/Kev Pointer-Head`):**
   * Khách hỏi giá / lọc khoảng giá (*"TA134 giá bao nhiêu?"*, *"Có mẫu nào dưới 100k không?"*) $\rightarrow$ Router rẽ thẳng vào câu SQL trên bảng `crm_products` / `document_service_index`.
   * Khách hỏi trạng thái đơn (*"Đơn đũa nấu của anh Trí giao chưa?"*) $\rightarrow$ Router tra `sender_id` qua `crm_person_links` $\rightarrow$ lấy `person_id` $\rightarrow$ query thẳng bảng `crm_orders`.
   * Khách đặt hàng thiếu tham số (`size`, `địa chỉ`, `SĐT`) $\rightarrow$ `Jev/Kev` trả `has_required_params.false` $\rightarrow$ bắn **Clarification Question** hỏi lại khách.
2. **Tầng `Context Builder` + `MCP Tools` (Xuất ra `ai_assist_suggestions` & `ragbot_v2_dev.request_steps`):**
   * Khi câu hỏi cần tư vấn tổng hợp, `Context Builder` gom:
     * **Mảnh A (SQL):** Hồ sơ khách từ `crm_persons` + Lịch sử đơn từ `crm_orders` + Giá sản phẩm từ `crm_products`.
     * **Mảnh B (Hybrid Vector + BM25):** Quy định đổi trả/bảo hành từ `document_chunks`.
     * **Mảnh C (MCP Calculator):** Tính tổng tiền đơn hàng + phí ship chính xác 100%.
   * Lưu gợi ý trả lời kèm `sources: jsonb` và `confidence: numeric` vào bảng **`ai_assist_suggestions`** (cho nhân viên duyệt ở chế độ Copilot) và ghi toàn bộ dấu vết 18 bước vào **`request_steps`** (RAG Log).
3. **Tầng Hậu kiểm (`Numeric Fidelity` & `Deterministic Sidecars`):**
   * Trước khi câu trả lời tới tay khách, `classify_answer_numbers` và `detect_cross_row_misattribution` kiểm tra 100% con số trong câu trả lời phải khớp với `crm_products` / `crm_orders`.

---

## 5. Sức Mạnh Của Kiến Trúc Base: Ngày Mai Cắm Sang `ABMS CRM` (`abms_devnew`) Chỉ Mất Đúng 1 Adapter!

Nhờ bạn đã xây **Lõi Base 5 Tầng** tách bạch hoàn toàn khỏi tên bảng của WorkGPT, khi bạn muốn mở rộng sang **`abms_devnew`** (`88 MB` trên cùng server `10.0.1.160:5432`), bạn **không phải sửa bất kỳ dòng code nào trong Base Core**, mà chỉ cần cắm thêm `AbmsSourceAdapter` và 3 `DigestionContract` mới:

| Dữ liệu có sẵn trong `abms_devnew` (`10.0.1.160:5432`) | Cắm vào `Universal Enterprise AI Base` như thế nào? |
| :--- | :--- |
| **1. `abmsco_activity_emails` (`112.615` bức email, `18 MB`) & `abmsco_attachments` (`19.018` file đính kèm)** | Viết `AbmsEmailSourceAdapter` bọc mỗi email + file PDF đính kèm thành `UnifiedEventEnvelope` (`channelType: 'email'`). Dùng lại 100% **`Pluggable Digestion & Reconciliation Engine`** của Base để bóc báo giá nhà cung cấp, hợp đồng, hóa đơn PDF ($\sum \text{rows} == \text{Total}$). |
| **2. `abms_abtransaction` (`9.521` giao dịch tài chính) & `abms_deliverynotes` / `abms_receiptcards` (Phiếu xuất/nhập kho)** | Đăng ký làm **MCP SQL Tools** (`abms_transaction_query`, `abms_warehouse_inventory`) trong `Context Builder` và `Jev/Kev Router` để khi kế toán/ban giám đốc hỏi công nợ, tồn kho, doanh thu, Router gọi thẳng SQL lấy số thật 100%. |
| **3. `abmsco_billablehour` (`22.163` bản ghi giờ công) kết nối với `worklog_uat` (`4.251` báo cáo ngày)** | Dùng `WorklogDigestionContract` chuẩn hóa số giờ công, đối soát tổng giờ trong ngày với ticket/dự án trong ABMS trước khi đồng bộ. |

---

## 6. Cấu Trúc Thư Mục Đề Xuất Cho Dự Án Base Chung Này

Nếu bạn khởi tạo repo/module mới (hoặc tách thành package lõi) để chạy trên `uat_workgpt_ai` trước và mở rộng sang `abms_devnew` sau, hãy tổ chức đúng 3 tầng thư mục này:

```text
enterprise-ai-base/
├── core/                                  # 100% ĐỘC LẬP NGÀNH NGHỀ & TÊN BẢNG (Không import chữ "zalo" hay "abms" nào ở đây)
│   ├── envelope/                          # UnifiedEventEnvelope & Idempotency Key builder
│   ├── normalizers/                       # number_format (4k -> 4000), phone_normalizer, dimension_parser, vn_structural
│   ├── digestion/                         # DigestionOrchestrator, ReconciliationGate (SUM == Total, Bounds, Ratios)
│   ├── router/                            # KevSystemOneClient (/v1/systemone), DeterministicSignalParser, ClarificationBuilder
│   ├── context-builder/                   # MultiSourceAssembler (SQL + Hybrid Vector/BM25 + MCP), ConflictDetector, CliffFilter
│   ├── guards/                            # numeric_fidelity, cross_row_misattribution, scope_overextension
│   └── observability/                     # WhiteBoxStepLogger (ghi log từng bước Ingestion -> Router -> Context -> Guard)
│
├── adapters/                              # CÁC ĐẦU CẮM HỆ THỐNG (Thêm hệ thống mới = thêm 1 thư mục con ở đây)
│   ├── workgpt-message-log/               # [LÀM TRƯỚC NHẤT - Giai đoạn 1] Kết nối uat_workgpt_ai
│   │   ├── workgpt.source-adapter.ts      # Đọc zalo_workgpt_messages, google_storage_upload, call_logs + chuẩn hóa Enum bẩn
│   │   ├── contracts/
│   │   │   ├── contact-identity.contract.ts   # Bóc SĐT/Email/Maps -> crm_persons, crm_person_links, crm_merge_suggestions
│   │   │   ├── chat-order.contract.ts         # Bóc đơn hàng chat + Đối soát (500k + 20k == 520k) -> crm_orders, crm_order_items
│   │   │   └── product-catalog.contract.ts    # Bóc 39 Google Sheets + PDF/XLSX + tin báo giá -> crm_products
│   │   ├── tools/                         # MCP Tools truy vấn crm_products, crm_orders, crm_persons
│   │   └── workgpt.sink.ts                # Ghi kết quả vào uat_workgpt_ai & ai_assist_suggestions
│   │
│   └── abms-crm/                          # [MỞ RỘNG SAU - Giai đoạn 2] Kết nối abms_devnew
│       ├── abms.source-adapter.ts         # Đọc abmsco_activity_emails (112.615 emails) & abmsco_attachments
│       ├── contracts/                     # Bóc hóa đơn, phiếu xuất/nhập kho, đối soát công nợ abms_abtransaction
│       └── abms.sink.ts                   # Đẩy /data/Leads (kèm Idempotency-Key), cập nhật giao dịch
│
└── pipelines/                             # Kịch bản chạy (Backfill lịch sử 92.356 tin nhắn + Realtime Webhook/Stream)
```
