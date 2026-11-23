# Soát 11 tài liệu `audit-ai-flow-enterprise`: đúng, sai, hướng lộn, và Trạm 1 Data Digestion (23/11/2026)

> **Vai:** agent đo, chỉ đọc. Brief: `scratchpad/brief-soat-tai-lieu-audit.md` (SOAT-DOCS-AUDIT).
>
> **Nguồn đã đo (đều là bản chép dùng-xong-bỏ):**
> - 11 tài liệu: `…/scratchpad/soat-docs-ban-chep/docs/` (vân tay trước và sau khớp, xem Phụ lục C);
> - EAIS: `…/scratchpad/soat-docs-ban-chep/eais/` (không có `.git`);
> - chat-crm: `…/scratchpad/chatcrm-ban-chep/`;
> - DB hệ cũ: container `uat-workgpt-local-pg` (PostgreSQL 17.11), DB `uat_workgpt_ai`, vai `workgpt_app`, mọi lệnh chạy với `default_transaction_read_only=on`.
>
> **Quy ước:**
> - Mỗi khẳng định chấm một trong ba: **ĐÚNG / SAI / CHƯA ĐO**. Đề xuất trái quyết định của chủ dự án hoặc trái nguyên lý EAIS chấm **HƯỚNG LỘN** và trỏ sang §3.
> - Cột "Lệnh" là mã lệnh ở Phụ lục A (`Qxx`: SQL chỉ đọc; `Gxx`: kiểm tệp trên bản chép). Mọi lệnh chạy lại được nguyên văn.
> - "Lxx" là số dòng **trong tài liệu đang soát**.
> - Không in nội dung tin nhắn, SĐT, tên khách. Tin mẫu chỉ gọi bằng `id`.
>
> **Lệch với brief (đã đo):** brief ghi `db/migrations/` có 10 tệp. Bản chép EAIS có **11 tệp** (`0001` … `0011`) và **16 bảng** (G01). `docs/study/LO-TRINH-HOC.md:203` của EAIS cũng ghi 11.

---

## §0. Bảng tổng

| Tài liệu (mã) | ĐÚNG | SAI | CHƯA ĐO | Hướng lộn (§3) | Tool `kiem_tham_chieu_ma.py` (tham chiếu / tool báo lỗi / lỗi thật) | Link `file://` (link khác nhau / lỗi thật trong EAIS / CHƯA ĐO vì là repo hệ cũ) | Một dòng |
|---|---|---|---|---|---|---|---|
| `UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md` (U) | 25 | 13 | 5 | 2 dòng; H1 H4 H5 H6 H7 H10 | 5 / 5 / 0 | 0 / 0 / 0 | Đếm bảng gần như đúng hết; sai ở số con, regex không ghi; hướng đi ghi ngược DB nguồn |
| `CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md` (M) | 15 | 12 | 0 | 1 dòng; H2 | 5 / 4 (gốc chat-crm) / 0 | 14 / 0 / 0 | Vế đích chat-crm đúng 141/141 cột; vế nguồn sai 34/70 cột; "27 bảng" sai |
| `TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md` (T) | 7 | 16 | 3 | 5 dòng; H1 H4 H5 H10 | 1 / 1 / 0 | 0 / 0 / 0 | Bảng đếm 10 phân hệ khớp; mô tả EAIS (TR, route, C0–C7) sai; ghi ngược DB nguồn |
| `EAIS_STANDALONE_MASTER_WORKFLOW.md` (W) | 6 | 14 | 1 | 4 dòng; H1 H2 H3 H4 | 11 / 7 / 0 | 33 / 11 / 0 (+1 tệp `local_db/…sql` có thật) | 12 đường dẫn EAIS bịa; "13 bảng" sai; tự mâu thuẫn "độc lập" với "ghi ngược" |
| `EAIS_100_PERCENT_FLOW_ANATOMY.md` (A) | 14 | 1 | 1 | 3 dòng; H2 H3 H9 | 69 / 12 / 0 | 49 / 0 / 0 | Tài liệu khớp mã nhất; sai tiêu đề "13 bảng"; phần "việc cần làm" đi lộn |
| `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` (I) | 7 | 3 | 3 | 6 dòng; H2 H3 H9 H11 | 53 / 16 / 0 | 17 / 0 / 5 | Chốt "EAIS làm lõi" đúng; còn lại là cắm thẳng DB thật và schema hệ cũ vào mã EAIS |
| `STATION_BY_STATION_MASTER_BLUEPRINT.md` (B) | 4 | 15 | 1 | 3 dòng; H4 H5 H6 | 9 / 8 / 0 | 21 / 8 / 4 | Dẫn chứng "thực tế trên `uat_workgpt_ai`" phần lớn không có trong DB |
| `ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md` (K) | 3 | 5 | 3 | 2 dòng; H1 H4 | 6 / 5 / 1 | 11 / 5 / 2 | Lặp lại đường dẫn EAIS bịa của W; kết luận "bơm vào DB local" |
| `UNIVERSAL_AI_BASE_ARCHITECTURE.md` (V) | 3 | 4 | 2 | 3 dòng; H1 H2 H4 H8 | 4 / 4 / 0 | 6 / 0 / 6 | Đề xuất repo Base mới bằng TypeScript, trái EAIS và trái tài liệu I |
| `ENTERPRISE_AI_PLAYBOOK.md` (P) | 4 | 1 | 6 | 1 dòng; H4 H6 | 13 / 13 / 0 | 26 / 0 / 23 | Lý thuyết + mã 2 repo hệ cũ (không có bản chép); nguyên tắc phần lớn khớp EAIS |
| `README.md` (R) | 1 | 0 | 5 | 1 dòng; H3 | 35 / 35 / 0 | 18 / 0 / 17 | Lý thuyết + mã 2 repo hệ cũ; 0 lần nhắc EAIS hay `uat_workgpt_ai` |
| **Tổng** | **89** | **84** | **30** | **31 dòng** | 211 / 110 / 1 | 195 / 24 / 57 | |

Ghi chú cột tool:
- Gần hết "lỗi" tool báo là **dương tính giả**: chữ có dấu `/` trong backtick (`TR1/TR2/TR3`, `Jev/Kev`, `if/else`, ngày tháng, `in/end_requested`), tên tệp trùng ở 2 thư mục (`engine.go`, `decide.go`, `bridge.go`: link `file://` đi kèm trỏ đúng tệp), hoặc đường dẫn thuộc repo kia.
- Lỗi thật duy nhất qua tool: `intelligence/intent/detector.go` (K:L155).
- **Tool không quét link markdown `[..](file://…)`**. Đa số đường dẫn bịa nằm ở dạng này, nên phải kiểm thêm bằng G17: 24 link trỏ vào EAIS mà tệp không tồn tại.
- Link vào `audit-ai-flow-enterprise/ragbot/…`, `…/admin_workgpt_dev/…`: hai thư mục này có ở thư mục gốc tài liệu, nhưng brief không cấp bản chép. Vì vậy CHƯA ĐO, không chấm SAI.

**Đọc nhanh:**
- **5 hướng lộn nặng nhất** (chi tiết §3):
  1. H1: ghi ngược vào DB hệ cũ (U, T, W, K, V).
  2. H2: EAIS cắm thẳng DB hệ cũ, hoặc chạy kèm chat-crm, lúc vận hành (A, I, W, V, M).
  3. H6: tự lên đơn `CONFIRMED` / `VERIFIED` từ đầu ra model và từ tin do chính bot sinh. Cổng toán có một phương trình luôn đúng.
  4. H5: mở 6–12 dây chuyền cùng lúc, bỏ Pha 0, không bộ ca, không nhánh nền.
  5. H3: tên sản phẩm/tổ chức thật, IP nội bộ, tin khách thật đi vào repo PUBLIC. Tenant `workgpt_*` mới đè lên tenant `chat-commerce` đã có.
- **Tài liệu dùng được làm bản đồ mã:** A (14/16 khẳng định về mã EAIS khớp).
- **Tài liệu sai nặng nhất:** B, T, W. Chúng mô tả EAIS bằng tệp, bảng, hàm, trạng thái không tồn tại.
- **Không tài liệu nào nhắc** tenant `chat-commerce` hay DB lab của EAIS (G07: 0/11 tệp), dù EAIS đã có sẵn cả hai: `tenants/chat-commerce/lab/schema/` và `docs/tenants/chat-commerce/00-ROADMAP.md`.

---

## §1. Bảng khẳng định theo tài liệu

### 1.1 `UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md` (U)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| U01 | 160 bảng (104 có dữ liệu, 56 rỗng) | L3 | ĐÚNG | Q01 | 160 / 104 / 56 |
| U02 | DB nặng 114 MB | L3 | CHƯA ĐO | Q03 | bản chép 75 MB; kích thước bản gốc không đo được từ bản chép |
| U03 | "12 kênh `channel_type`" | L3 | SAI | Q06, Q07 | `zalo_workgpt_messages`: 9 giá trị. `zalo_workgpt_bot`: 12 giá trị, trong đó 2 là rác (`'gói test zalo_oa  ch'`, `'payment 1.7 million '`), nên chỉ có 10 kênh |
| U04 | `zalo_workgpt_messages` 92.356 tin | L15 | ĐÚNG | Q01 | 92.356 |
| U05 | 2.654 tin chứa SĐT di động VN | L15, L77 | CHƯA ĐO | Q19 | tài liệu không ghi regex. Mẫu có biên số: 701 tin (241 tin do chính bot gửi). Mẫu không biên: 2.864 tin, trong đó 2.163 tin chỉ khớp bên trong dãy số dài hơn. Không biến thể nào ra 2.654 |
| U06 | 206 thẻ `CONTACT_CARD` | L15, L77 | SAI | Q04 | 343 tin `msg_type='CONTACT_CARD'`, đều kênh zalo |
| U07 | `user_chat` 2.391; 256 có phone (10.7%); 16 có email | L15 | ĐÚNG | Q10 | 2.391; 256 (10,71%); 16. Đếm chuỗi khác rỗng; `phone IS NOT NULL` là 2.349 vì đa số là chuỗi rỗng |
| U08 | `zalo_workgpt_bot_connect_user` 5.331 | L15 | ĐÚNG | Q01 | 5.331 |
| U09 | 22.144 thành viên trong 4.084 nhóm Zalo | L15 | SAI | Q17 | 22.144 dòng thành viên chỉ phủ 1.111 `group_id`. 4.084 là số dòng `zalo_workgpt_group` (bot × nhóm), ứng với 1.825 nhóm khác nhau |
| U10 | `crm_persons` 2, `crm_person_links` 2, `zalo_identity` 21, `zalo_identity_link` 30, `crm_merge_suggestions` 0 | L15 | ĐÚNG | Q01 | khớp cả 5 |
| U11 | 89.3% khách chat chưa có SĐT | L15 | ĐÚNG | Q10 | 1 − 256/2.391 = 89,29% |
| U12 | 3.323 tin chứa giá tiền / đơn hàng / mã SP | L16 | CHƯA ĐO | Q25 | không ghi regex. Mẫu "số + đơn vị tiền": 2.476 tin. Mẫu "tổng" + số tiền: 42 tin |
| U13 | Tin thật `id=92966` (Messenger), đơn 10 món, 500.000 + 20.000 ship = 520.000 | L16, L90 | ĐÚNG | Q18 | tin có thật, kênh `messenger`, chứa đủ ba số. **Nhưng người gửi chính là bot** (`sender_id` = `uid` của bot), xem H6 |
| U14 | Tin thật `id=90962..90968` (Zalo): mã SP + giá + size | L16, L110 | ĐÚNG | Q18 | 5/7 tin mở đầu bằng mã SP và có "size S, M, L"; 2 tin (90963, 90964) thì không |
| U15 | `zalo_workgpt_customer_document` 39 link Google Sheets/Docs | L16 | ĐÚNG | Q27 | 39 link (34 Sheets + 5 Docs), thuộc 29 `workflow_id` |
| U16 | `crm_orders`, `crm_order_items`, `crm_products`, `crm_payments`, `crm_order_fulfilments` = 0 | L16 | ĐÚNG | Q01 | đều 0 |
| U17 | `zalo_workgpt_google_storage_upload` 6.816 tệp | L17 | ĐÚNG | Q01 | 6.816 |
| U18 | 4.410 `.jpg`; 33 `.jpeg` | L17 | SAI | Q12 | `.jpg` 4.451 (4.402 nếu phân biệt hoa thường; không biến thể nào ra 4.410); `.jpeg` 35 |
| U19 | 928 png, 10 webp, 140 pdf, 98 docx, 53 xlsx, 74 txt, 9 doc, 413 mp4, 68 mov, 10 m4a | L17 | ĐÚNG | Q12 | khớp cả 10 (mov 68 khi gộp hoa thường) |
| U20 | 138 `.webm` | L17 | SAI | Q12, Q13 | 143 `.webm`. 138 chỉ là phần FILE/`'ZALO'` (tệp ghi âm cuộc gọi) |
| U21 | `media_dedup` 112 (1.6%) | L17 | ĐÚNG | Q01 | 112/6.816 = 1,64% |
| U22 | 291 tài liệu văn phòng; hơn 5.300 ảnh | L17 | ĐÚNG | Q12, Q30 | 140 + 53 + 98 = 291; ảnh 5.424 (jpg, jpeg, png, webp) |
| U23 | `call_logs` 653 cuộc, 6.799 giây, 141 cuộc có ghi âm | L18 | ĐÚNG | Q14 | 653; 6.799; 141 (`attachment_id` có giá trị và `recording_bytes>0` trùng nhau đủ 141) |
| U24 | `callcenter_cdrs` 39 cuộc, 757 giây | L18 | ĐÚNG | Q15 | đúng ở ảnh chụp lúc viết. Bản chép có 41 dòng / 892 giây; bỏ 2 dòng tạo ngày 23/11 thì ra đúng 39 / 757. Hai dòng này cũng là phần lệch của tổng 152.894 (Q01) |
| U25 | `call_transcripts`, `callcenter_ai_settings`, `ai_call_feedback` = 0 | L18 | ĐÚNG | Q01 | đều 0 |
| U26 | 7.061 hội thoại (37.945 tin USER Zalo, 26.161 GROUP, 4.462 Messenger, 2.451 Web, 2.268 WhatsApp) | L19 | ĐÚNG | Q09 | 7.061 đúng. Năm số con chỉ khớp khi lọc `msg_type='CHAT'` (messenger: `type='USER'`), tài liệu không ghi lọc. Tổng thật: 45.010 / 32.929 / 5.987 / 2.557 / 3.375 |
| U27 | `audit_messages` 1.189 (334 churn_risk, 302 bot_no_reply, 279 complaint, 67, 57, 47, 46) | L19, L127-131 | ĐÚNG | Q16 | khớp khi đếm mảng **một nhãn**. Đếm theo nhãn (kể cả đa nhãn): 344 / 305 / 321 / 68 / 68 / 52 / 77 |
| U28 | `sla_notification_log` 28; `ai_assist_summary_cache` 25 (0.35%); `crm_activities` 0; `conv_assignment` 0; `conv_assignment_log` 67 | L19 | ĐÚNG | Q01 | khớp cả 5 |
| U29 | `msg_type: 'chat'->'CHAT'`, điền NULL (559 dòng) | L30 | SAI | Q04 | 0 dòng `'chat'`. NULL thật 503, cộng 1 dòng chuỗi `'NULL'` và 1 dòng `msg_type` là tên tệp |
| U30 | upload: 379 `'zalo'`, 148 `'ZALO'` | L66 | SAI | Q08, Q13 | `'zalo'` = 5.415. `'ZALO'` = 148 là đúng, và đó **chính là 148 tệp ghi âm** (138 webm + 10 m4a; 141 khớp `attachment_id` của `call_logs`) |
| U31 | 46 bot `'web'`; tin nhắn 2.451 `'web'` / 1.182 `'webbot'`; 4 dòng `'gói test…'`, 2 dòng `'payment 1.7 million '` | L67 | SAI | Q06, Q07, Q09 | 46, 1.182, 4, 2 đều đúng (hai giá trị rác nằm ở `zalo_workgpt_bot.channel_type`). Nhưng `'web'` trong tin nhắn = 2.557; 2.451 chỉ là phần CHAT, trong khi migration chuẩn hoá phải phủ mọi dòng |
| U32 | 308 zalo + 194 messenger bị `msg_type IS NULL` → "502 dòng" | L68, L72 | SAI | Q05 | zalo 308 đúng; messenger 192; còn 3 whatsapp → 503 |
| U33 | 517 `ACTION_LIST`; tin `id=93128` có link Google Maps | L77 | ĐÚNG | Q04, Q18 | 517; tin 93128 có link maps |
| U34 | `fb_page_comment` 70; `shopee_bridge_conversation` 4 | L78 | ĐÚNG | Q01 | 70; 4 |
| U35 | Nâng phủ SĐT từ 10.7% lên trên 80% | L35 | SAI | Q19, Q20 | ≤ 65 người gửi (không phải bot) từng gõ chuỗi dạng SĐT; 149 danh thiếp có chuỗi dạng SĐT. Cộng hết vẫn ≤ (256 + 65 + 149)/2.391 = **19,7%** |
| U36 | Cập nhật ngược `phone`/`email` cho 2.391 dòng `user_chat`; tạo `crm_persons`, `crm_merge_suggestions` trong DB hệ cũ | L84-86 | HƯỚNG LỘN | — | H1 |
| U37 | `crm_person_links` có `channel_type, uid, row_bot_id, zalo_core, fb_uid`; `crm_merge_suggestions` có `reason, score` | L85-86 | ĐÚNG | Q22 | các cột tồn tại |
| U38 | `crm_orders` có `subtotal … person_id`; `crm_order_items` có `name … line_total` | L94-95 | ĐÚNG | Q22 | 9/9 và 7/7 cột tồn tại |
| U39 | `unit_price = 500000 / 10`, rồi kiểm Σ(qty × unit_price) = subtotal | L99, L102 | SAI | đọc L99 + L102 | phương trình 1 là đồng nhất thức: `unit_price` suy từ chính `line_total/qty`, nên không bao giờ trượt. Cổng chỉ còn phương trình 2 |
| U40 | Khớp 100% → tạo đơn `status='CONFIRMED'`; lệch → `RECONCILIATION_FAILED` | L104-105 | SAI | Q21 | `crm_orders_status_check` chỉ nhận `'draft','confirmed','completed','cancelled'`: `'CONFIRMED'` (hoa) bị CHECK từ chối, và không có trạng thái `RECONCILIATION_FAILED` |
| U41 | Nạp `document_service_index (stats_index)` của `ragbot_v2_dev` | L114 | CHƯA ĐO | — | không có bản chép DB đó |
| U42 | 141 cuộc: 82 `in/end_requested`, 24 `in/ended`, 18 `out/cancelled_api`, 16 `out/ended`; ứng với 138 webm + 10 m4a | L119 | ĐÚNG | Q13, Q14 | 4 nhóm khớp (tổng 140); bỏ sót nhóm thứ 5 `in/rejected_api` = 1. 148 tệp `'ZALO'` = 138 webm + 10 m4a |
| U43 | Worker đọc `call_logs` **và `callcenter_cdrs`** có tệp audio | L122 | SAI | Q15 | `callcenter_cdrs.recording_url` rỗng ở cả 41 dòng, tức 0 audio |
| U44 | STT Whisper + glossary; đọc Google Sheets/Docs của khách (`FORMATTED_VALUE`) | L51, L113, L123 | HƯỚNG LỘN | — | H4, H5 |
| U45 | "0% Hallucination", "chính xác tuyệt đối 100%" | L152, L163 | CHƯA ĐO | — | không có bộ ca, không có số đo |

### 1.2 `CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md` (M)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| M01 | chat-crm viết lại từ 160 bảng xuống "27 bảng Core (Schema v6)" | L4, L17, L29, L96, L113 | SAI | G12 | 36 lệnh `CREATE TABLE` trong 5 tệp schema v6 (chat 28, portal 4, external_incoming 2, quarantine 1, version 1); 35 nếu bỏ `schema_version` |
| M02 | `uat_workgpt_ai` ở PG cục bộ `127.0.0.1:25433` | L4 | ĐÚNG | G23 | `5432/tcp -> 127.0.0.1:25433` |
| M03 | Bốn thực thể `portal_users`, `portal_accounts`, `provider_connections`, `provider_contacts`; contact gắn `provider_namespaces` | L19 | ĐÚNG | G13 | bảng và cột tồn tại |
| M04 | 100% khoá ngoại là FK ghép có `tenant_id` | L20 | SAI | G14 | 61/62 `FOREIGN KEY` dẫn đầu `tenant_id`. Ngoại lệ ở `quarantine.sql:43`; thêm 5 `REFERENCES portal_users` (bảng toàn cục, đúng thiết kế) |
| M05 | `conversation_latest_seq`; `message_ingestion_keys` ba hướng INBOUND/OUTBOUND/ECHO | L21 | ĐÚNG | G15 | `CHECK(ingestion_direction IN ('INBOUND','OUTBOUND','ECHO'))` |
| M06 | Sự cố 2 mất 128 mã phụ (`roadmap/13`); 36 nhánh mất tin (`roadmap/09` B1); lỗi A2, A3 | L20-22 | ĐÚNG | G16 | `roadmap/13`:106, 134; `roadmap/09`:160, 67, 82 |
| M07 | `provider_external_events` có `PARKED`; `provider_incoming_events` có 4 partial index; `incoming_claim_token` | L22, L78-79 | ĐÚNG | G15 | có `PARKED`; 4 chỉ mục `*_order` (tổng 6 chỉ mục có `WHERE`); có `incoming_claim_token` |
| M08 | Cột vế nguồn của 12 bảng trong bảng mapping 2.1–2.3 | L35-L63 | SAI | Q22 | **34/70 tên cột không tồn tại**; chỉ `organizations` đúng hết (danh sách ở Q22) |
| M09 | `zalo_workgpt_messages` có `msg_id, cli_msg_id, is_self, quote_msg_id, status, created_at` | L59 | SAI | Q22 | 6/12 không có. Cột thật: `message_id`, `"cliMsgId"`, `reply_msg_id`/`replyid`, `time`. Không có cột hướng tin: phải suy từ `sender_id` = `uid` của bot (39.880 tin, Q18) |
| M10 | "Ở con cũ: 0 là Direct, 1 là Group" | L47 | SAI | Q22 | cột `type` là chuỗi: `USER` 4.146, `GROUP` 2.915 |
| M11 | `chat.sql` dòng 76: 1 = direct (`direct_peer_contact_id` NOT NULL), 2 = group | L47 | ĐÚNG | G15 | `chat.sql:76` là `CREATE TABLE conversations`, CHECK đúng như mô tả |
| M12 | `pinned_messages` 73 + `setting_bot_reply_group` 1.021 = 1.094; `setting_ai_reply` thêm ở v4 | L49 | ĐÚNG | Q01, G15 | khớp; `version.sql` ghi "4 = cột `conversation_settings.setting_ai_reply`" |
| M13 | Cột `is_read` / `unread_count` trong `conversation` và `messages_latest` | L50 | SAI | Q22 | không có hai cột đó. Có `unread` (conversation), `un_read` (setting_bot_reply_group), `status` (messages_latest) |
| M14 | `messages_latest` 1.071 dòng, thiếu gần 6.000 hội thoại; dựng lại inbox từ `messages`, không chép | L51, L205 | ĐÚNG | Q01, Q23 | 1.071; 7.061 − 1.071 = 5.990. Thêm: bảng ngừng cập nhật từ 2026-07-09, trong khi tin mới nhất là 2026-11-20 |
| M15 | CHECK content_type/payload (`chat.sql` dòng 160); payload ≤ 8.192 byte; nội dung ≤ 16.384 byte | L59, L193-194 | ĐÚNG | G15 | `chat.sql:160`, nguyên văn |
| M16 | `ingestion_key = coalesce(msg_id, …)`, nhánh dự phòng là `'legacy_in_'` nối với `id` | L60 | SAI | Q22, Q23 | không có cột `msg_id`. `message_id` không NULL ở cả 92.356 dòng, nhưng có **629 nhóm `(row_bot_id, message_id)` trùng, dư 700 dòng**, sẽ đụng PRIMARY KEY của `message_ingestion_keys` |
| M17 | `message_reactions` UNIQUE(tenant_id, message_id, reactor_participant_id); regex `reaction_code`; `idx_tags_active_name` | L61-62 | ĐÚNG | G15 | khớp nguyên văn |
| M18 | `chat.sql` dòng 171 và 554: media provider nằm ở `message_payload`; `storage_objects` cho media gửi đi | L63 | ĐÚNG | G15 | `chat.sql:171` (COMMENT `message_payload`), `:554` (`CREATE TABLE storage_objects`) |
| M19 | `setting_ai_reply` + `CHAT_AI_DISPATCH_URL` + `POST /v1/ai/replies`, ký HMAC; khớp `cmd/chatbridge` | L90, L103 | ĐÚNG | G16, G20 | `AI-REPLY-CALLBACK.md`:16-18, 97, 137-138; `chatbridge/contract.go`:7-10 (`request_id`, `callback_url`) |
| M20 | Con cũ có 12 `channel_type` (webchat, shopee, line, telegram, viber, fb_comment…) | L100 | SAI | Q06, Q07, Q08 | không bảng nào có webchat, telegram, viber, fb_comment. Bảng bot có 12 giá trị, gồm 2 rác |
| M21 | `provider_type` CHECK IN ('ZALO','MESSENGER','WHATSAPP','FAKE'); `55-CORE…:90` manual OUT chưa có; `tag_zalo_sync` 15 | L100 | ĐÚNG | G15, G16, Q01 | khớp |
| M22 | chat-crm chưa có bảng phân công, SLA, phễu, `crm_*` | L101-102 | ĐÚNG | G12 | 0 bảng như vậy trong `schema/*.sql` |
| M23 | Data Digestion là consumer Kafka của `conversation_events` chat-crm, ghi `crm_*`; EAIS nhận POST từ chat-crm | L102, L131-137, L143 | HƯỚNG LỘN | — | H2 |
| M24 | "CÓ — hoàn toàn sync được toàn bộ dữ liệu lịch sử" | L159 | SAI | Q23, Q24 | 10.987 tin không có `conversation_id`; 89 tin `time` NULL; 7.416 tin `content` NULL (đích NOT NULL); 2.350 tin có `msg_type` không có loại đích v6; dư 700 dòng trùng khoá; 6.123/7.061 hội thoại không có tin nào trỏ tới |
| M25 | CHECK `user_email`, CHECK quyền share, CHECK `contact_gender`, CHECK `num_nulls` của inbox | L165, L175, L180, L206 | ĐÚNG | G15 | khớp nguyên văn |
| M26 | Bước 5: sắp `(created_at ASC, id ASC)`; map `'text'/'CHAT','image','file','video','CONTACT_CARD','sticker'` | L191, L195-196 | SAI | Q04, Q23, Q24 | không có cột `created_at` (cột là `time`, 89 NULL). Giá trị cũ viết HOA. 2.350 tin không có đích: CALL_TIME 952, ACTION_LIST 517, LOCATION 138, CARD_REMINDER 106, VOICE 76, BANK_CARD 21, poll 22, UNKNOWN 8, DOCUMENT 5, NULL 503… |
| M27 | Bước 3: lấy `provider_namespace_id` từ `bot_id` của `user_chat` | L39, L178-181 | SAI | Q22 | `user_chat` không có cột `bot_id` (chỉ `uid`, `global_id`…), nên phải suy từ tin nhắn/hội thoại (`row_bot_id`) |
| M28 | Bóc 2.654 SĐT + 206 `CONTACT_CARD` để điền `contact_phone` khi di trú | L39 | SAI | Q04, Q19 | 206 sai (343); 2.654 chưa đo được; trần thật rất thấp (U35) |

### 1.3 `TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md` (T)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| T01 | 160 bảng, 152.894 bản ghi | L1, L4 | ĐÚNG | Q01 | 152.896 = 152.894 + 2 dòng CDR tạo ngày 23/11 (U24) |
| T02 | Số dòng của mọi bảng trong bản đồ 10 phân hệ | L14-L23 | ĐÚNG | Q01 | mọi số đếm dòng của bảng đều khớp; ngoại lệ là số con ở T03, T16 |
| T03 | 5.371 ảnh | L17, L145, L281 | SAI | Q30 | 5.424 theo đuôi tệp (jpg, jpeg, png, webp); 5.324 nếu theo `msg_type='IMAGE'` |
| T04 | `channel_type` bẩn "12 kiểu hoa/thường": `'chat','CHAT','zalo','ZALO','web','webbot'…` | L14, L65, L277 | SAI | Q04, Q06, Q08 | `'chat'`/`'CHAT'` là giá trị `msg_type`, không phải `channel_type`. `messages.channel_type` có 9 giá trị, toàn chữ thường. `'ZALO'` chỉ có ở upload (148) và `user_chat` (19) |
| T05 | `'payment 1.7 million '` ghi nhầm vào cột `msg_type` | L66 | SAI | Q04, Q07 | 0 dòng `msg_type` chứa "payment". 2 dòng giá trị này nằm ở `zalo_workgpt_bot.channel_type` |
| T06 | 89.3% thiếu SĐT; 2.654 SĐT + 206 danh thiếp | L15, L78 | SAI | Q10, Q04 | 89,3% đúng; 206 sai (343); 2.654 chưa đo |
| T07 | "3.323 tin chốt đơn" | L16, L280 | SAI | Q25 | tin có "tổng" + số tiền: 42 (31 do bot gửi); có thêm chữ "ship": 6 |
| T08 | Hệ cũ chưa bật RLS | L23 | ĐÚNG | Q28 | 0/160 bảng bật RLS |
| T09 | Vai `workgpt_app` NOSUPERUSER NOBYPASSRLS | L63 | ĐÚNG | Q28 | `rolsuper=false`, `rolbypassrls=false` |
| T10 | TR1 chặn `id/msg_id`; TR2 băm trong cửa sổ 5 phút; TR3 Supersede | L69-71 | SAI | G09 | EAIS: TR1 khoá nguồn, TR2 vân tay (không có cửa sổ), TR3 nghi trùng trong cửa sổ W, mặc định 60 phút, ra HELD `possible_duplicate` |
| T11 | Đổi chữ `'O'` đầu số thành `'0'` | L83 | SAI | Q26 | 0 tin có SĐT bắt đầu bằng chữ O: luật thừa (P7) |
| T12 | `crm_merge_suggestions` có `evidence_msg_id`, `confidence_score = 1.0` | L91 | SAI | Q22 | không có hai cột đó (có `reason`, `score smallint`) |
| T13 | PASS → `crm_orders status='VERIFIED'` | L129 | SAI | Q21 | CHECK chỉ nhận `draft/confirmed/completed/cancelled` |
| T14 | Ghi `crm_*`, `zalo_workgpt_notification`, `auto_bot_off_state`, `conv_assignment`… của DB hệ cũ | L79, L87, L129-130, L214, L224-232 | HƯỚNG LỘN | — | H1 |
| T15 | 141 cuộc "có URL file ghi âm" | L18, L137 | SAI | Q14 | `call_logs` không có cột URL; liên kết đi qua `attachment_id` → `upload.id` (141/141) |
| T16 | 141 ghi âm cuộc gọi **và** 148 tin nhắn thoại | L141, L281 | SAI | Q13, Q29 | 148 tệp `'ZALO'` **chính là** ghi âm cuộc gọi (141 khớp `attachment_id`). Tin thoại thật (`msg_type='VOICE'`) = 76, nên tài liệu đếm đôi |
| T17 | `call_transcripts` có sẵn 33 cột | L142 | ĐÚNG | Q29 | 33 |
| T18 | Ghi `sentiment_score` vào `call_transcripts` | L142 | SAI | Q29 | không có cột `sentiment_score` |
| T19 | Whisper STT; YOLO huấn luyện qua Roboflow | L141-146 | HƯỚNG LỘN | — | H4 |
| T20 | `RouteDecision`: RouteClarification / RouteStructuredFact / RouteCommand / RouteKnowledgeRAG | L154 | SAI | G03, G04 | EAIS có 12 route (`contracts.go:204-215`); không có StructuredFact, Command, KnowledgeRAG |
| T21 | Jev/Kev SLM Router (`typed_questions` / `/v1/systemone`) | L157 | CHƯA ĐO | G19 | `typed_questions` có thật (`intelligence/models/decide.go:21`); `/v1/systemone` là dịch vụ ngoài, không có bản chép |
| T22 | Câu xác nhận sai thì mở đầu bằng "Không. …" | L162 | ĐÚNG | G19 | `verdictGap` ở `core/pipeline/claim.go:17` ("Đúng." / "Không."), ADR-0009 |
| T23 | RRF (k=60) + Reranker | L178 | ĐÚNG | G19 | `rrfK = 60` (`intelligence/rag/semantic.go:56`); reranker có, chỉ chạy khi pack bật (AGENTS §19) |
| T24 | `extendTableWindow` | L179 | SAI | G03 | 0 lần trong mã EAIS |
| T25 | `UNBOUND_NUMBER_IN_TEXT`, `StatusBlockedValidation` | L196, L198 | SAI | G03 | 0 lần (EAIS có `CountNumbers`, `BindClaims`) |
| T26 | Trả lời bằng template "trong 2ms" | L193 | CHƯA ĐO | — | không có số đo |
| T27 | C0–C1 quyền kép; C2 idempotency; C3 tính lại; C4 `PENDING_APPROVAL`; C5 ghi atomic; C6 ReadBack; ghi `command_log` + `audit_events` | L206, L211-216 | SAI | G05, G01, G03 | EAIS: C0 accept, C1 tenant, C2 understand, C3 params, C4 permission, C4b ledger, C5 rules, C6 write, C7 verify. Không có `PENDING_APPROVAL`; bảng thật là `commands`, `audit_log` |
| T28 | Đẩy khách/đơn `VERIFIED` sang ABMS / HubSpot | L248-250 | HƯỚNG LỘN | — | H4 (cùng H1) |
| T29 | Tiết kiệm 60–80% token; prompt 3.000 → 30 token, độ chính xác 99%; tóm tắt 100 tin trong 3 giây | L245, L263, L268 | CHƯA ĐO | — | không có bộ ca, không có số đo |
| T30 | Fine-tune LoRA trên Tinker; YOLO trên Roboflow | L264-269 | HƯỚNG LỘN | — | H4 |
| T31 | 12 luồng phủ kín 10 phân hệ ngay từ đầu | L4, L27-53 | HƯỚNG LỘN | — | H5 |

### 1.4 `EAIS_STANDALONE_MASTER_WORKFLOW.md` (W)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| W01 | 160 bảng, 152.894 bản ghi | L5, L17 | ĐÚNG | Q01 | đúng ở ảnh chụp lúc viết (U24) |
| W02 | Đã xuất `uat_workgpt_ai_postgres.sql`; container `uat-workgpt-local-pg` ở `127.0.0.1:25433`; vai `workgpt_app` NOSUPERUSER NOBYPASSRLS | L37 | ĐÚNG | G23, Q28 | tệp có (32 MB, quyền 600); cổng khớp; vai đúng |
| W03 | EAIS độc lập, không phụ thuộc tiến trình hay mã chat-crm/hệ cũ; không cần kết nối lại máy chủ gốc | L6, L38 | ĐÚNG | — | khớp quyết định 1. Nhưng chính tài liệu tự trái ở L148-149 (W21) |
| W04 | "13 bảng" EAIS: `entities, facts, evidence_chunks, reports, command_log, audit_traces` | L21, L25, L42 | SAI | G01 | 16 bảng. Không có `evidence_chunks`, `reports`, `command_log`, `audit_traces` |
| W05 | `data/pgstore/migrations/001_init.sql` | L42, L55 | SAI | G02 | không tồn tại; migration ở `db/migrations/0001…0011` |
| W06 | Bảng `evidence_documents`, `disbursements`, `orders`, `audit_events` | L60-61 | SAI | G01 | không có bảng nào trong bốn bảng này |
| W07 | `facts` có `Value{Number,Unit,Approx}`, `Dimension`, `Period`, `Authority`, `EffectiveFrom/To`, `SupersededBy`, `Status` | L45 | SAI | G08 | `facts` có `metric, entity_id, occurred_on, value, unit, approx, source_type…`. Không có `authority, effective_*, superseded_by, status`: hiệu lực nằm ở bảng `documents`, thẩm quyền nằm ở `metrics.yaml` |
| W08 | `facts` `VERIFIED` / `CONTESTED` | L59, L92 | SAI | G03 | 0 lần trong mã EAIS |
| W09 | 8 YAML: `pack, dimensions, units, sources, statuses, intents, templates, policies` | L26, L72-80 | SAI | G06 | 8 tệp thật: `intents, lexicon, metrics, pack, policy, sources, templates, tools`; 4/8 tên sai |
| W10 | `core/pack/loader.go` | L71 | SAI | G02 | không có; bộ nạp pack là `core/tenant/pack.go` |
| W11 | `POST /v1/reports` → `execution/reports/service.go` (`Service.Submit`); `POST /v1/evidence` → `data/ingestion/service.go` (`Service.Ingest`) | L86-87 | SAI | G02, G10 | không có `/v1/reports`; hai tệp không tồn tại. `/v1/evidence` có (`server.go`); hàm nạp là `func Ingest` trong `data/ingestion/ingest.go` |
| W12 | TR2: ContentHash trong cửa sổ 5 phút; TR3: sửa lại trong ngày → `Superseded` | L89 | SAI | G09 | như T10 |
| W13 | `vietnamese.go`, `reconciler.go`, `intent/detector.go`, `validation/validator.go`, `audit/logger.go`, `security/auth/authorizer.go`, `commands/executor.go` | L90-L122 | SAI | G02 | cả 7 không tồn tại. Tệp thật: `normalization/engine.go…`, `sourceoftruth/query.go`, `intent/intent.go`, `validation/{numeric,binding,…}.go`, `observability/traces/`, `cmd/eais/auth.go`, `commands/pipeline.go` |
| W14 | `entityresolution/resolver.go`, `pipeline/ask.go`, `router/router.go`, `rag/rag.go`, `rag/semantic.go`, `models/decide.go`, `chatbridge/main.go`, `kiem_so.go` | L91-L135 | ĐÚNG | G02 | đều tồn tại |
| W15 | `Engine.Ask`; `Executor.Execute` | L98, L122 | SAI | G03, G22 | hàm thật: `(*Ask).Handle` (`ask.go:121`), `(*Pipeline).Run` (`pipeline.go:283`) |
| W16 | RRF (k=60); `restoreDiacritics` | L109 | ĐÚNG | G19 | `semantic.go:56`; `restoreDiacritics` ở `semantic.go` |
| W17 | `extendTableWindow`; `computeAggregate` | L109-110 | SAI | G03 | 0 lần |
| W18 | C0–C7: C2 idempotency, C3 tính lại, C4 `PENDING_APPROVAL`, C5 ghi 3 bảng, C6 ReadBack, C7 biên nhận | L124-130 | SAI | G05 | như T27 |
| W19 | chatbridge tương thích `CHAT_AI_DISPATCH_URL` → `POST /v1/ai/replies` | L136 | ĐÚNG | G20 | `contract.go:7-10` |
| W20 | Dựng `tenants/workgpt_crm/pack/` | L146-147 | HƯỚNG LỘN | G07 | H3: EAIS đã có `tenants/chat-commerce` (CHT, tên hư cấu) |
| W21 | CLI đọc thẳng `zalo_workgpt_messages` ở `127.0.0.1:25433` … rồi cập nhật ngược `crm_persons`, `crm_products`, `crm_orders` trên DB local | L148-149 | HƯỚNG LỘN | — | H1 + H2 |
| W22 | "2.475+ bài test vẫn xanh 100%" | L157 | CHƯA ĐO | G11 | brief cấm chạy test. Đếm tĩnh: 1.733 hàm `Test…` (1.460 nếu bỏ `docs/sources`) |
| W23 | Danh mục "8 tài liệu đặc tả đã hoàn tất" | L161-171 | SAI | `ls $D` | bộ có 11 tệp; danh mục chỉ kể 10, thiếu `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` |
| W24 | Trạm 7 → Tinker/Roboflow; xuất Golden Dataset đi fine-tune trên Tinker | L27, L62 | HƯỚNG LỘN | — | H4 |
| W25 | Khoá thực thể đặt theo tên khách thật (`khach_<tên>`) | L58 | HƯỚNG LỘN | — | H3 |

### 1.5 `EAIS_100_PERCENT_FLOW_ANATOMY.md` (A)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| A01 | "trước khi cắm vào database thật (IP máy chủ gốc)/`uat_workgpt_ai` và `abms_devnew`" | L3 | HƯỚNG LỘN | — | H2 |
| A02 | "13 Bảng PostgreSQL 17" (tiêu đề và mục lục) | L8, L19, L44 | SAI | G01 | 16 bảng; chính bảng ở L50-67 của tài liệu liệt kê đủ 16 |
| A03 | `eais migrate` chạy 11 tệp SQL bằng `EAIS_PG_ADMIN_DSN`, kiểm checksum (ADR-0017) | L25 | ĐÚNG | G01, G22 | 11 tệp; `EAIS_PG_ADMIN_DSN` có ở `cmd/`, `platform/`; checksum ở `platform/pgstore/migrate.go`; có ADR-0017 |
| A04 | Endpoint: `GET /healthz`, `POST /v1/ask`, `/v1/evidence`, `/v1/ingest`, `/v1/commands/<tool>`, `GET /v1/trace/{id}` (`server.go:94-109`) | L31-37 | ĐÚNG | G10 | khớp 6/6 |
| A05 | chatbridge: `POST /v1/hooks/chat-question`, trả 202, `MAX_INFLIGHT`, `callback_url` | L40 | ĐÚNG | G20, G22 | có |
| A06 | `pgstore.Open` (`pgstore.go:44-64`) từ chối superuser/bypassrls | L46-47 | ĐÚNG | G18 (`--in-dong`), G22 | `pgstore.go:44` `func Open`; dòng 55 hỏi `rolsuper, rolbypassrls` rồi `Close` |
| A07 | Vai `eais_app`; `current_setting('eais.tenant_id')`; `CHECK (tenant_id <> '')` ở 0010 | L48 | ĐÚNG | G01, G22 | `eais_app` ở 7 migration; `platform/pgstore/vet.go:86`; 0010 có CHECK |
| A08 | Bảng 16 bảng kèm tệp migration nguồn | L50-67 | ĐÚNG | G01 | 16/16 tên và tệp khớp. Riêng cột quyền GRANT chưa kiểm từng dòng |
| A09 | `ingest.go`: `loadIndex` 65–115; chặn mất tệp 153–155; `conformer.add` 198–288; `InRange` 269; TR2 vế b 277–283 | L79-93 | ĐÚNG | G22 | các dòng khớp |
| A10 | `tr3.go:28-115` `settle()` | L117 | ĐÚNG | G18 | `tr3.go:28` `func (c *opctx) settle()` |
| A11 | `engine.go:67-102`: khoá tư vấn FNV-64a, `relockError` | L120-122 | ĐÚNG | G22 | `execution/reports/engine.go` 67-98 |
| A12 | `decide.go:130-143`: `StaleDecisionError`, `SeenDuplicateOf` | L123-124 | ĐÚNG | G22 | khớp |
| A13 | `query.go:66` `Catalog.Query` | L132 | ĐÚNG | G18 | khớp |
| A14 | C0 accept, C1 tenant, C2 understand, C3 params, C4 permission, C4b ledger, C5 rules (Derive), C6 ghi 3 bảng, C7 đọc lại; FAILED và UNKNOWN | L266-292 | ĐÚNG | G05 | `pipeline.go:55-58` |
| A15 | 8 YAML: `pack, lexicon, sources, metrics, intents, policy, templates, tools` | L325-336 | ĐÚNG | G06 | 8/8 |
| A16 | Cầu lai chỉ hỏi LLM khi `OUT_OF_SCOPE`/`INSUFFICIENT_EVIDENCE`; route số liệu không bao giờ fallback | L318-319 | ĐÚNG | G22 | `answer.go:351`, `:355` |
| A17 | "client `decide.go` (Jev/Kev)" | L341 | CHƯA ĐO | G03, G19 | `decide.go` dùng giao thức `typed_questions`; mã EAIS không nhắc Jev/Kev (0 lần); việc đồng nhất hai thứ chưa kiểm được |
| A18 | Tạo pack `workgpt_commerce`; adapter đọc `zalo_workgpt_*` nối vào `ngu_canh.go`, `data/ingestion` | L343-344 | HƯỚNG LỘN | — | H2 + H3 |
| A19 | Ghép 3 mảnh từ ragbot (`1tr499`, `query_range_parser`, cross-row) | L345 | HƯỚNG LỘN | Q26 | H9: có 238 tin dạng "XtrY", nhưng chưa có ca chứng minh S2 của EAIS đọc sai |

### 1.6 `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` (I)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| I01 | Không build mới, không lấy 2 repo hệ cũ làm lõi; EAIS làm lõi duy nhất | L9-30, L156 | ĐÚNG | G21 | khớp AGENTS.md §9, §18 và quyết định 1 |
| I02 | `ROADMAP-DAY-DU.md` §4.1 (L95-110) mã hoá cổng QuânIT 9 câu | L14 | ĐÚNG | G21 | `ROADMAP-DAY-DU.md:95` |
| I03 | `ProtocolDecide = "typed_questions"` trong `decide.go` | L14 | ĐÚNG | G19 | `decide.go:21`. Vế "tức Jev/Kev" chưa kiểm được (A17) |
| I04 | "~2.475 tests", "69+ phép thử đột biến" | L15 | CHƯA ĐO | G11 | không chạy test (brief); đếm tĩnh 1.733 hàm `Test…` |
| I05 | README dòng 35: phụ thuộc số 1 D-RM-03; ROADMAP §7 chấm Fuel | L17-18 | ĐÚNG | G21 | `README.md:35`; `ROADMAP-DAY-DU.md:365` |
| I06 | Đưa dữ liệu thật vào làm tenant "sẽ đập tan nút thắt D-RM-03 ngay lập tức" | L20 | SAI | G21 | D-RM-03 (`ROADMAP-DAY-DU.md:401-408`) cần người nghiệp vụ (1) cấp hoặc duyệt dữ liệu, (2) định nghĩa nghĩa con số, (3) ký độ chính xác. Dữ liệu chỉ là 1/3 |
| I07 | Cụm DB máy chủ gốc (4 DB); số email và giao dịch của ABMS | L4, L19 | CHƯA ĐO | — | không có bản chép các DB này |
| I08 | Tenant/pack `workgpt_commerce` (hoặc tên tổ chức thật) | L95 | HƯỚNG LỘN | — | H3 |
| I09 | `sources.yaml` lấy nguồn thẩm quyền bậc 1 từ bảng ABMS | L102 | HƯỚNG LỘN | — | H2 |
| I10 | Hàm đọc chỉ-đọc nối thẳng DB máy chủ gốc | L106 | HƯỚNG LỘN | — | H2 |
| I11 | Chuẩn hoá `'ZALO'->'zalo'`, `'chat'->'CHAT'`, `'web'->'webbot'` | L106 | SAI | Q04, Q13 | `'chat'` không tồn tại; `'ZALO'` là dấu của tệp ghi âm (H7) |
| I12 | Bóc SĐT 2.654 tin, `CONTACT_CARD` 206 tin; 3.323 tin có số tiền | L108-109 | SAI | Q04 | 206 sai (343); 2.654, 3.323 chưa đo |
| I13 | `execution/reports` có kết cục ACCEPTED / QUARANTINED / HELD, khử trùng TR1–TR3 | L110-112 | ĐÚNG | G09 | `execution/reports/doc.go:7-8` |
| I14 | Port `detect_cross_row_misattribution`, `query_range_parser`; đọc `1tr499` | L115-120 | HƯỚNG LỘN | — | H9 |
| I15 | `CHAT_DB_SCHEMA=default/workgpt`; chatbridge truy vấn thẳng `zalo_workgpt_messages` | L121-125 | HƯỚNG LỘN | G20 | H2 + H3 (`contextSQL` có thật ở `ngu_canh.go:25`) |
| I16 | ragbot tắt RLS do chạy user postgres; cấu trúc 2 repo hệ cũ | L25-27 | CHƯA ĐO | — | không có bản chép ragbot / admin_workgpt_dev |
| I17 | NestJS hệ cũ đóng vai app kênh chat gọi webhook vào chatbridge | L146 | HƯỚNG LỘN | — | H2 (chạy mã hệ cũ) |
| I18 | `README.md:33` (RAG, `whole_tables`) | L85 | ĐÚNG | G21 | dòng 33 là hàng RAG (L6) |
| I19 | `reliability/validation` có `BindClaims` 6 chiều, `ForbidUnitWords`, `CountNumbers` | L85 | ĐÚNG | G19 | có ở `binding.go`, `knowledge.go` |

### 1.7 `STATION_BY_STATION_MASTER_BLUEPRINT.md` (B)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| B01 | `channel_type` của `zalo_workgpt_messages` có 12 giá trị: `'chat','CHAT','zalo','ZALO','web','webbot','messenger','facebook','telegram','viber','whatsapp','api'` | L55-56 | SAI | Q06 | 9 giá trị chữ thường; không có chat, CHAT, ZALO, facebook, telegram, viber, api |
| B02 | `msg_type` có `'text','TEXT','image','file','CONTACT_CARD','sticker','payment 1.7 million '` | L57 | SAI | Q04 | giá trị thật viết HOA (CHAT, IMAGE, FILE…); không có text, TEXT, payment |
| B03 | 6.816 tệp: 140 PDF, 53 XLSX, 98 DOCX, 5.371 ảnh, 148 audio; 39 link; 653 cuộc gọi, 141 có ghi âm | L59-62 | SAI | Q12, Q30 | 5.371 sai (5.424). Các số còn lại đúng (148 là tệp ghi âm `'ZALO'`) |
| B04 | RLS EAIS: `set_config('app.current_tenant', …)` | L139-146, L154 | SAI | G03 | EAIS dùng `eais.tenant_id`; `app.current_tenant` 0 lần |
| B05 | `security/auth/authorizer.go`; `data/pgstore/store.go`; `001_init.sql` (13 bảng) | L153-155 | SAI | G02, G01 | 3 tệp không tồn tại; 16 bảng ở `db/migrations` |
| B06 | `execution/reports/service.go` (`Submit`, `settle`) | L194 | SAI | G02, G03 | tệp không có; `Submit` 0 lần; `settle` ở `tr3.go:28` |
| B07 | Trong 92.356 tin, 520.000đ viết theo "hơn 15 kiểu", có "520 cành", "5 trăm 20 nghìn", SĐT bắt đầu bằng chữ "O" | L200-202 | SAI | Q26 | 0 tin có "cành"; 0 tin viết số bằng chữ "trăm…nghìn"; 0 tin SĐT mở đầu chữ O. Có thật: dạng "k" 1.023 tin, dạng "XtrY" 238 tin |
| B08 | `data/normalization/vietnamese.go` | L239 | SAI | G02 | không có (`engine.go`, `numwords_vi.go`…) |
| B09 | 2.135 dòng (89.3%) thiếu phone; `crm_persons` 2; merge 0 | L246-248 | ĐÚNG | Q10, Q01 | 2.391 − 256 = 2.135 |
| B10 | "2.654 tin khách gõ SĐT"; 206 `CONTACT_CARD` | L249 | SAI | Q04, Q19 | 206 sai. Trong 701 tin có SĐT (mẫu có biên), 241 tin do bot gửi, nên "khách gõ" không đúng |
| B11 | `data/entityresolution/resolver.go#L1-L185` | L271 | ĐÚNG | G02, G17 | tồn tại (287 dòng) |
| B12 | Cổng toán bắt 99.99% lỗi; cân bằng thì dòng con và dòng tổng "đúng 100%" | L323-326 | SAI | đọc U:L99, L102 + Q18 | lỗi ở cột ngoài phương trình (số lượng, mã SP, khách) không bị bắt; tin do bot tự sinh luôn cân bằng (`id=92966`); U39 có một phương trình luôn đúng |
| B13 | `Reconcile()` trong EAIS; `data/sourceoftruth/reconciler.go` | L359, L378 | SAI | G02, G03 | 0 lần; hàm thật `Catalog.Query` (`query.go:66`) |
| B14 | Jev/Kev `/v1/systemone` | L390, L424 | CHƯA ĐO | — | dịch vụ ngoài, không có bản chép |
| B15 | `restoreDiacritics` đang chạy trong `intelligence/rag/rag.go` | L535 | SAI | G19 | hàm nằm ở `intelligence/rag/semantic.go` |
| B16 | RRF k=60 | L567-578 | ĐÚNG | G19 | `semantic.go:56` |
| B17 | `extendTableWindow` | L596-598 | SAI | G03 | 0 lần |
| B18 | `rag.go#L45-L320`, `semantic.go#L1-L140`, `ask.go#L250-L445` | L602, L676 | ĐÚNG | G17 | tồn tại, đủ dòng |
| B19 | C2 idempotency; `PENDING_APPROVAL`; `command_log` | L719-738 | SAI | G05, G01 | như T27 |
| B20 | `audit_traces` (S10) | L835 | SAI | G01 | không có bảng này; vết bền là `decision_records` |
| B21 | Fine-tune LoRA bằng Tinker; Roboflow + YOLO | L884-945 | HƯỚNG LỘN | — | H4 |
| B22 | Chặng 1: dựng Trạm 0 và 1.1→1.6 trên "3.323 + 2.654 + 206" tin; đơn `id=92966` đóng dấu VERIFIED | L953 | HƯỚNG LỘN | — | H6 |
| B23 | 4 chặng dựng tuần tự mọi trạm | L947-956 | HƯỚNG LỘN | — | H5 |

### 1.8 `ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md` (K)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| K01 | "95% dự án AI doanh nghiệp thất bại" | L4 | CHƯA ĐO | — | số liệu ngoài, không có nguồn đo |
| K02 | 160 bảng, 152.894 dòng | L112 | ĐÚNG | Q01 | đúng ở ảnh chụp (U24) |
| K03 | Hệ cũ gom được 12 kênh chat | L123 | SAI | Q06, Q07 | 9 kênh trong tin nhắn; 10 kênh thật ở bảng bot |
| K04 | 1.189 dòng `churn_risk` / `bot_no_reply` / `complaint` | L127 | ĐÚNG | Q16 | 1.189 |
| K05 | ragbot có Qdrant hybrid, Kev `/v1/systemone`… | L124, L156 | CHƯA ĐO | — | không có bản chép 2 repo hệ cũ |
| K06 | EAIS có 2.475 bài test | L136, L166 | CHƯA ĐO | G11 | như W22 |
| K07 | `vietnamese.go`, `reports/service.go`, `reconciler.go`, `commands/executor.go`, `validation/validator.go`, `intent/detector.go` | L137-L155 | SAI | G02 | 6 tệp không tồn tại |
| K08 | `router/router.go` (RouteClarification), `rag/rag.go`, `models/decide.go` (typed_questions) | L140, L141, L155 | ĐÚNG | G02, G19 | tồn tại; `RouteClarification` có thật |
| K09 | `extendTableWindow`, `ComputeAggregate`, `AuditTrace`, `StatusContested` | L139, L141, L158-159 | SAI | G03 | 0 lần |
| K10 | Trạm 1 đầu vào: 3.323 tin đơn, 2.654 tin SĐT, 206 danh thiếp | L154 | SAI | Q04 | 206 sai (343) |
| K11 | 5.371 ảnh Zalo | L160 | SAI | Q30 | 5.424 |
| K12 | "Bơm dữ liệu sạch trực tiếp vào các bảng đang rỗng trên DB local" (`crm_persons`, `crm_orders`…) | L171 | HƯỚNG LỘN | — | H1 |
| K13 | Golden Dataset → Tinker; YOLO → Roboflow | L160 | HƯỚNG LỘN | — | H4 |

### 1.9 `UNIVERSAL_AI_BASE_ARCHITECTURE.md` (V)

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| V01 | Phase 1 tiêu hoá 92.356 tin + 6.816 tệp + 141 cuộc gọi | L7 | ĐÚNG | Q01, Q14 | khớp |
| V02 | Số liệu DB ABMS (email, lead, giờ công, giao dịch, dung lượng) và `worklog_uat` | L8, L176-182 | CHƯA ĐO | — | không có bản chép |
| V03 | `WorkgptMessageLogSourceAdapter` đọc bảng `uat_workgpt_messages` | L139 | SAI | Q22 | không có bảng `uat_workgpt_messages` (bảng thật là `zalo_workgpt_messages`); hướng đọc thẳng DB là H2 |
| V04 | Dịch `'ZALO'->'zalo'`, `'web'->'webbot'`, `msg_type 'chat'->'CHAT'`, suy luận 502 dòng NULL | L141-142 | SAI | Q04, Q05 | `'chat'` 0 dòng; NULL 503 (+1 `'NULL'`) |
| V05 | `msg_type = 'json'` (kết bạn Zalo) | L149 | SAI | Q04 | không có giá trị `json` |
| V06 | Repo mới `enterprise-ai-base/` viết TypeScript (`.ts`) | L186-216 | HƯỚNG LỘN | — | H8 |
| V07 | `workgpt.sink.ts`: ghi kết quả vào `uat_workgpt_ai` và `ai_assist_suggestions` | L209 | HƯỚNG LỘN | — | H1 |
| V08 | `abms.sink.ts`: đẩy `/data/Leads` | L214 | HƯỚNG LỘN | — | H4 |
| V09 | `KevSystemOneClient (/v1/systemone)` | L196 | CHƯA ĐO | — | dịch vụ ngoài |
| V10 | Lõi giữ luật toán học và điều phối, adapter giữ từ vựng và tên bảng | L20 | ĐÚNG | G21 | khớp AGENTS.md §16-§17 (P6, ranh giới pack) |
| V11 | Contract #2: tin `id=92966`, 500.000 + 20.000 = 520.000 | L150 | ĐÚNG | Q18 | tin có thật (do bot gửi, xem H6) |
| V12 | 2.654 dòng khớp regex SĐT/Email; 206 `CONTACT_CARD` | L149 | SAI | Q04 | 206 sai (343) |

### 1.10 `ENTERPRISE_AI_PLAYBOOK.md` (P)

Tài liệu không nhắc EAIS hay `uat_workgpt_ai` lần nào (đếm bằng `grep -c`: 0 và 0). Phần lớn là lý thuyết và mã của 2 repo hệ cũ.

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| P01 | Mọi tham chiếu mã ragbot / workgpt_master_ragbot (13 qua tool, 23 link `file://`) | khắp tài liệu | CHƯA ĐO | G17, G18 | không có bản chép 2 repo |
| P02 | Giai đoạn 1 Data Digestion "rủi ro thấp nhất, ROI tức thì" | L103 | CHƯA ĐO | — | không có số đo |
| P03 | Extractor SLM/LlamaParse → ghi thẳng vào bảng SQL chính thức `status = VERIFIED` | L112-127 | HƯỚNG LỘN | — | H6 + H4 |
| P04 | LlamaParse đạt ~95%, và 5% lỗi "luôn có tổng khác Total, bị chặn 100%" | L145, L276 | SAI | đọc L145 + U39 | lỗi ở cột không được cộng, hoặc hai lỗi bù trừ nhau, không bị bắt. Con số 95% không có nguồn đo |
| P05 | Jev / `jaredpalmer/kev` `/v1/systemone` | L65, L170 | CHƯA ĐO | — | dịch vụ/repo ngoài; không gọi mạng |
| P06 | Chỉ fine-tune (Tinker, Roboflow, YOLO) sau giai đoạn 1–3, khi có bài toán chuyên biệt | L246-249, L284 | ĐÚNG | G21 | khớp AGENTS.md §19 (vẫn phải qua duyệt bên thứ ba, H4) |
| P07 | Một quy chuẩn số duy nhất cho cả nạp và hỏi | L277 | ĐÚNG | G22 | EAIS đã làm: `ingest.go:311, 352` và `ask.go:145` cùng gọi `Normalizer.Normalize` |
| P08 | Thiếu thông tin thì phải hỏi lại, cấm đoán | L280 | ĐÚNG | G03 | khớp P5; EAIS có `RouteClarification` |
| P09 | Ngưỡng cố định `≤ 0.90` để hỏi lại | L280 | CHƯA ĐO | G19 | `decide.go:19-20` của EAIS ghi ngưỡng phải chọn trên bộ có nhãn của chính mình |
| P10 | LLM chỉ 15%, 85% nằm ở Digestion / Router / Context | L272 | CHƯA ĐO | — | không có số đo |
| P11 | Cấm dùng vector để làm toán hay lọc khoảng giá; câu số liệu đi SQL | L278 | ĐÚNG | G04 | khớp EAIS: route số liệu gọi model 0 lần (`LO-TRINH-HOC.md:127`) |
| P12 | Base model cụ thể (Qwen, Llama…) chạy trên Tinker | L253 | CHƯA ĐO | — | tên model/dịch vụ ngoài |

### 1.11 `README.md` (R)

Tài liệu không nhắc EAIS hay `uat_workgpt_ai` lần nào (`grep -c`: 0 và 0). Phần lớn là lý thuyết và mã 2 repo hệ cũ.

| # | Khẳng định (trích ngắn) | Dòng | KQ | Lệnh | Kết quả đo |
|---|---|---|---|---|---|
| R01 | Mọi tham chiếu mã 2 repo (35 qua tool, 17 link `file://`), kể cả các mục "[đã đọc code 100%]" | L340-L686 | CHƯA ĐO | G17, G18 | không có bản chép |
| R02 | LLM chỉ ~15–20% hệ thống; 80–85% là phần mềm | L3 | CHƯA ĐO | — | không có số đo |
| R03 | "Giới hạn 95% của LlamaIndex/LlamaParse" | L149 | CHƯA ĐO | — | số liệu ngoài |
| R04 | Tinker (Thinking Machines Lab) "Base-to-Expert" | L282-284 | CHƯA ĐO | — | ngoài; không gọi mạng |
| R05 | Các bài toán "báo cáo dầu qua Zalo", bảng PDF có dòng Total, nhiều phiên bản báo cáo | L140-165 | ĐÚNG | G09, G22 | đúng là các bài EAIS đã mã hoá (`execution/reports/doc.go:1-12`; `ingest.go` cách ly số không chắc) |
| R06 | Nhắc IP nội bộ của máy chủ hệ cũ | L342 | HƯỚNG LỘN | — | H3, nếu tài liệu đi vào repo public |

---

## §2. Mâu thuẫn giữa các tài liệu (và sự thật đo được)

| # | Chủ đề | Bên này nói | Bên kia nói | Đo được |
|---|---|---|---|---|
| C1 | Số bảng EAIS | "13 bảng": W:L21/L42, A:L19/L44 (tiêu đề), B:L155 | A:L50-67 liệt kê 16 bảng | **16** (G01) |
| C2 | Chỗ đặt migration | `data/pgstore/migrations/001_init.sql` (W, B) | `db/migrations/0001→0011` (A:L44) | `db/migrations/`, 11 tệp (G01, G02) |
| C3 | Tên 8 tệp pack | W:L72-80 (dimensions, units, statuses, policies) | A:L325-336 (lexicon, metrics, policy, tools) | A đúng (G06) |
| C4 | Nghĩa C0–C7 | W:L124-130, T:L211-216, B:L719-734 (C2 idempotency, C4 `PENDING_APPROVAL`…) | A:L266-292 (C2 understand, C4 permission, C4b ledger…) | A đúng (`pipeline.go:55-58`, G05) |
| C5 | TR1–TR3 | W:L89, T:L69-71 (TR2 có cửa sổ 5 phút, TR3 = supersede) | A:L98-114 (TR1 khoá, TR2 vân tay, TR3 cửa sổ W) | A đúng; W mặc định 60 phút (G09) |
| C6 | Data Digestion ghi vào đâu | U, T, K: bảng `crm_*` của DB hệ cũ | W: "13 bảng" EAIS **và** ghi ngược DB local. M: schema chat-crm, Digestion là consumer Kafka của chat-crm | Quyết định 1: `lab_chat` do EAIS quản, nạp một lần |
| C7 | EAIS nối DB nào | A:L3/L342, I:L104-106, V:L139: DB thật trên máy chủ gốc | W:L38, K:L166-171: bản chép local, "không bao giờ cần kết nối lại" | Quyết định 1: không cái nào lúc chạy |
| C8 | Xây mới hay dùng EAIS | V:L186-216: repo mới `enterprise-ai-base/`, TypeScript | I:L9-30, L156: "tuyệt đối không build mới", EAIS làm lõi | AGENTS.md §18 (Go trước) |
| C9 | Tên tenant mới | W:L43 `tenants/omnichannel_crm` ↔ W:L146 `tenants/workgpt_crm` (cùng một tài liệu) | A:L343, I:L95 `workgpt_commerce` (hoặc tên tổ chức) | EAIS đã có `tenants/chat-commerce` (G07) |
| C10 | `msg_type` NULL | U:L30 "559 dòng" | U:L72 "502 dòng" (cùng tài liệu) | 503 (+1 chuỗi `'NULL'`) (Q04, Q05) |
| C11 | Ghi âm và tin thoại | U:L119: 141 cuộc ↔ 138 webm + 10 m4a (cùng một tập) | T:L141, L281: 141 ghi âm **cộng** 148 tin thoại | 141 cuộc khớp vào 148 tệp `'ZALO'`; tin VOICE = 76 (Q13, Q29) |
| C12 | Số ảnh | U:L17: 4.410 + 928 + 33 + 10 = 5.381 | T, B, K: 5.371 | 5.424 (Q30) |
| C13 | "3.323" là gì | U:L16: tin chứa giá / đơn / mã SP | T:L280: "3.323 tin chốt đơn" | tin có "tổng" + số tiền = 42 (Q25) |
| C14 | Danh mục tài liệu | W:L161: "8 tài liệu" (kể 10 tệp) | bộ thật 11 tệp | thiếu `EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md` |
| C15 | "12 kênh / 12 giá trị" | U:L3, T:L14/L65, B:L56, K:L123, M:L100: mỗi nơi kể một bộ 12 giá trị khác nhau | — | tin nhắn 9; bảng bot 12, gồm 2 rác (Q06, Q07) |
| C16 | Độc lập | W:L6, L38: EAIS không phụ thuộc mã hay DB hệ cũ | W:L148-149: CLI đọc thẳng DB và ghi ngược `crm_*` | tự mâu thuẫn trong cùng tài liệu |

---

## §3. Hướng lộn

Thước đo là 4 quyết định của chủ dự án ghi trong brief §5, cộng nguyên lý EAIS (`AGENTS.md` bản chép).

### H1 — Ghi ngược vào DB hệ cũ (nặng nhất)
- **Ở đâu:** U:L84-86, L104, L115; T:L79, L87, L129-130, L214, L224-232; W:L149; K:L171; V:L209.
- **Vì sao lộn:**
  - Quyết định 1: sau khi nạp một lần, EAIS không đọc DB hệ cũ, càng không ghi vào nó.
  - `docs/tenants/chat-commerce/00-ROADMAP.md:48` của EAIS ghi "Không bao giờ ghi vào DB nguồn". Cổng ra Pha 1 (`:79`) đòi "0 lệnh ghi lên DB nguồn".
  - Ghi vào bản chép còn xoá luôn "đáp án" để đối soát nguồn = đích + cách ly.
- **Hướng đúng:**
  - Nguồn chỉ đọc. Nạp **một lần** vào `lab_chat` (schema fork v6 đã có ở `tenants/chat-commerce/lab/schema/01-portal.sql … 05-version.sql`) cộng phần mở rộng cho luồng hệ cũ.
  - Dữ kiện rút từ chat (giá, đơn, SĐT) lưu ở kho EAIS (`facts`, `quarantine_records`, `report_records`) kèm nguồn.

### H2 — EAIS cắm thẳng DB hệ cũ, hoặc chạy kèm chat-crm và hệ cũ, lúc vận hành
- **Ở đâu:** A:L3, L342-344; I:L102, L104-106, L121-125, L146; V:L139-145; W:L148-149; M:L102, L131-137, L143.
- **Vì sao lộn:**
  - Quyết định 1: không đọc DB hệ cũ, không chạy mã chat-crm hay hệ cũ.
  - `AGENTS.md:355` (chế độ A): không đọc DB của khách vòng qua quyền của app.
  - `LO-TRINH-HOC.md:98-100`: ngoại lệ duy nhất là trích bộ ca offline, và phải ghi vào `CHO-QUYET-DINH`.
  - Thêm `CHAT_DB_SCHEMA=workgpt` vào mã EAIS là gắn lõi vào schema của một khách cụ thể (§16).
- **Hướng đúng:**
  - Nguồn chạy của EAIS là `lab_chat` do EAIS quản.
  - Bộ nạp một lần có đối soát và cách ly kèm lý do.
  - Không thêm chế độ schema của hệ cũ vào `cmd/chatbridge`.

### H6 — Tự lên đơn `CONFIRMED` / `VERIFIED` từ đầu ra model và từ tin do bot sinh
- **Ở đâu:** U:L97-105; T:L119-131; B:L317-349, L953; P:L112-127, L145.
- **Vì sao lộn:**
  - Đo (Q18): tin mẫu `id=92966` do **chính bot gửi**. Trong 42 tin có "tổng" + số tiền, 31 tin do bot gửi (Q25).
  - Lấy chữ do bot (model) sinh làm sự thật là trái P3 (đầu ra model là đề xuất) và §20 (thẩm quyền nguồn).
  - Phương trình 1 của cổng toán luôn đúng (U39). Trạng thái ghi vào thì CHECK từ chối (U40, T13).
  - Ghi đơn là hành động có hệ quả, phải qua chuỗi §14 (đề xuất → kiểm schema → tenant → quyền → policy → … → verify → audit).
- **Hướng đúng:**
  - Cổng "tiền hàng + ship − giảm = tổng" chỉ là điều kiện cần.
  - Kết quả là đơn nháp hoặc HELD, có người nhận (roadmap CHT `:82-83`: Pha 4, Pha 5 qua C0–C7, có người duyệt hành động rủi ro cao).
  - Nguồn thẩm quyền khai trong `metrics.yaml`.

### H5 — Mở 6–12 dây chuyền cùng lúc, bỏ Pha 0, không bộ ca, không nhánh nền
- **Ở đâu:** U:L23-58 (6 dây chuyền); T (12 luồng, L27-53); B:L947-956; P:L97-103; I:L90-125.
- **Vì sao lộn:**
  - Quyết định 4: failure-driven (§24), có thước đo (P7, P9).
  - `LO-TRINH-HOC.md:59-82`: chọn **một** việc qua cổng 9 câu; 30–100 ca thật có nhãn, khoá git; chạy nhánh nền đơn giản nhất trên cùng bộ ca.
  - Roadmap CHT `:78`: Pha 0 còn chờ chủ dự án trả lời `Q-CHT-*`.
- **Hướng đúng:**
  - Pha 0 trả lời `Q-CHT-1..5`.
  - Pha 1 chỉ làm DB mẫu chuẩn hoá + đối soát.
  - Chọn một việc trong (a), (b), (c) (roadmap CHT `:86-92`), đo sản lượng trước. Ví dụ đo được: tin có "tổng" + số tiền chỉ 42, nên việc (c) "nhập đơn từ chat" có sản lượng nhỏ.

### H3 — Tên thật, IP nội bộ, tin khách thật vào repo PUBLIC; tenant mới đè tenant có sẵn
- **Ở đâu:**
  - Tên tenant/pack và mã gắn tên sản phẩm thật: W:L146-147 (`tenants/workgpt_crm/pack/`); A:L343 (`workgpt_commerce`); I:L95, L122 (`CHAT_DB_SCHEMA=workgpt`); V:L191-216 (`adapters/workgpt-message-log/`).
  - Khoá thực thể theo tên khách: W:L58.
  - IP máy chủ DB gốc nằm trong chính các tài liệu: U:L1, A:L3, I:L1, B:L55, V:L139, R:L342.
  - Trích nguyên văn tin có tên và địa chỉ khách: U:L16, L90.
- **Vì sao lộn:**
  - Quyết định 2.
  - `LO-TRINH-HOC.md:93-94`: chỉ dữ liệu giả lập vào git; bộ ca thật ở `tenants/<tenant>/real/`.
  - Roadmap CHT `:5-9`: tenant hư cấu "Shop Chat Mẫu"; dữ liệu thật để ngoài git.
- **Hướng đúng:**
  - Dùng tenant có sẵn `tenants/chat-commerce` (slug `shop-chat-mau`, mã `CHT`).
  - Số đo thật chỉ ở `docs/tenants/chat-commerce/00-ROADMAP.local.md`; ca thật ở `tenants/chat-commerce/real/`.

### H4 — Bên thứ ba mới chưa duyệt
- **Ở đâu:**
  - Whisper: U:L51, L123; T:L141.
  - Đọc Google Sheets/Docs của khách qua API Google: U:L113.
  - YOLO/Roboflow: T:L144-146, L269; B:L930-945.
  - Tinker: T:L264-268; B:L907-929; W:L27, L62; K:L160.
  - Đẩy sang ABMS/HubSpot: T:L248-250; V:L214.
  - LlamaParse: P:L112-115, L145.
- **Vì sao lộn:**
  - Quyết định 3.
  - AGENTS.md §19: Vision/Fine-tuning chỉ mở khi có dữ liệu + lỗi tái hiện được mà context/tool/prompt/luật không giải được.
  - Roadmap CHT `:84`: Pha 6+ (giọng nói, thị giác) đang **đóng**.
- **Hướng đúng:** không đưa vào kế hoạch Trạm 1. Khi có ca lỗi đo được thì lập đề xuất riêng, ghi rõ dữ liệu nào ra khỏi máy, và chờ chủ dự án duyệt.

### H7 — Chuẩn hoá mù làm mất dấu nguồn
- **Ở đâu:** U:L30, L66-73; I:L106; V:L141.
- **Vì sao lộn:**
  - Đo (Q13): 148 dòng `'ZALO'` đúng là các tệp ghi âm cuộc gọi (141 khớp `attachment_id`). Chữ hoa là dấu của **đường sinh dữ liệu**, `LOWER()` sẽ xoá dấu đó.
  - `'web'` (46 bot, 2.557 tin) và `'webbot'` (1.182 tin): tài liệu không đưa bằng chứng đây là một kênh, nên gộp lại là đoán (P5). Truy vết cần giữ gốc (P8).
- **Hướng đúng:**
  - Danh mục đóng + CHECK (roadmap CHT `:109`).
  - Giữ giá trị gốc và nguồn; bảng ánh xạ ghi lý do.
  - Giá trị ngoài danh mục thì cách ly kèm lý do.

### H10 — Lấy nhãn của bộ dò cũ làm đầu vào hành động
- **Ở đâu:** U:L125-135 (302 `bot_no_reply` → ticket; churn/complaint → `crm_activities`, `conv_assignment`); T:L220-234.
- **Vì sao lộn:**
  - Đo (Q16): nhãn `bot_no_reply` có 0 dòng từ 01/08/2026 (dòng cuối ngày 07/07), trong khi các nhãn khác vẫn ghi tới 10/11 (125 dòng từ 08/2026).
  - `messages_latest` ngừng từ 09/07/2026 (Q23). Bộ dò đã hỏng âm thầm.
  - Nhãn là đầu ra của hệ cũ, không phải đáp án (P3).
- **Hướng đúng:** việc (b) của roadmap CHT `:91`, `:98-106`: dò tất định từ nguồn đang cập nhật, con trỏ đi đúng, ghi `ON CONFLICT DO NOTHING`, cảnh báo khi nguồn ngừng.

### H8 — Repo Base mới bằng TypeScript
- **Ở đâu:** V:L186-216.
- **Vì sao lộn:** AGENTS.md §18 ("GO FIRST. PYTHON BY EVIDENCE."); §25 (không tạo thư mục khi chưa có mã cần ranh giới đó). Tài liệu I:L156 trong cùng bộ cũng bác hướng này.
- **Hướng đúng:** mở rộng trong EAIS (Go) bằng pack và adapter của tenant.

### H9 — Port mã ragbot hoặc thêm luật khi chưa có ca lỗi
- **Ở đâu:** I:L115-120; A:L345; T:L83.
- **Vì sao lộn:** §24 (lỗi → ca tái hiện → …) và P7. Đo (Q26): 0 tin SĐT mở đầu bằng chữ O, nên luật đó thừa. Có 238 tin dạng "XtrY", tức có cơ sở cho `1tr499`, nhưng chưa có ca nào chứng minh S2 của EAIS đọc sai.
- **Hướng đúng:** viết ca từ bộ ca thật trước; chỉ port khi ca đỏ.

### H11 — "Dữ liệu thật đập tan D-RM-03"
- **Ở đâu:** I:L20.
- **Vì sao lộn:** `ROADMAP-DAY-DU.md:401-408`: D-RM-03 cần người nghiệp vụ định nghĩa nghĩa con số và ký độ chính xác (cổng câu 8). Có dữ liệu mà bỏ qua điều này là bỏ Pha 0.
- **Hướng đúng:** `Q-CHT-5` (ai ký độ chính xác) phải có người trả lời trước Pha 3.

---

## §4. Ý đúng đáng giữ (đã kiểm)

| # | Ý | Nguồn trong bộ tài liệu | Kiểm |
|---|---|---|---|
| Y1 | Hạ nguồn rỗng: 160 bảng (104 có dữ liệu); mọi bảng đích `crm_orders`, `crm_order_items`, `crm_products`, `crm_payments`, `crm_order_fulfilments`, `crm_activities`, `crm_merge_suggestions` = 0; `crm_persons` = 2 | U:L15-19, T:L14-23 | Q01 |
| Y2 | Bản đồ bảng nguồn theo 10 phân hệ (số đếm dòng của bảng khớp, trừ số ảnh) | T:L14-23 | Q01 |
| Y3 | Phủ SĐT hồ sơ chỉ 256/2.391 (10,71%), và trần nâng bằng bóc tách thấp (≤ 19,7%) | U:L15 (vế đầu) | Q10, Q19, Q20; khớp roadmap CHT `:107` |
| Y4 | 141/653 cuộc có ghi âm; liên kết `attachment_id` → 148 tệp `'ZALO'` là nguồn có cấu trúc cho sự kiện cuộc gọi | U:L18, L119 | Q13, Q14 |
| Y5 | Enum bẩn có thật: 4 + 2 dòng rác ở `zalo_workgpt_bot.channel_type`; `'ZALO'` ở upload (148) và `user_chat` (19); `user_chat.channel_type` NULL 143; `msg_type` NULL 503 + 1 chuỗi `'NULL'` + 1 tên tệp | U:L66-68 (một phần) | Q04, Q05, Q07, Q08 |
| Y6 | Vế đích chat-crm v6 của bảng mapping: **141/141 tên cột tồn tại**; mọi CHECK/UNIQUE trích đúng nguyên văn. Dùng lại được cho `lab_chat`; chỉ phải viết lại vế nguồn từ catalog | M:L35-63, L165-206 | G13 (có ca âm), G15 |
| Y7 | Quy tắc mapping đáng giữ: `conversation_type` 1/2 + `direct_peer_contact_id`; room direct có `conversation_external_key` = `provider_uid` (F05); dựng lại inbox từ `messages`, không chép `messages_latest` (bảng dừng từ 09/07); không chuyển phiên đăng nhập cũ (`session_token_hash` 32 byte); `read_baseline_seq`; reaction giữ bản hiện hành | M:L36, L47, L50-51, L61, L205 | G15; F05 ở `chat-crm/application/CLAUDE.md:58`; Q23 |
| Y8 | Mô tả mã EAIS của A (endpoint, chặn superuser, RLS, 16 bảng, 6 bước `ingest.go`, TR1–TR3/`settle`/khoá tư vấn/`StaleDecisionError`, C0–C7, cầu lai, 8 YAML) khớp mã. Dùng làm bản đồ đọc mã, trừ tiêu đề "13 bảng" và phần "việc cần làm" | A:L19-336 | G01-G06, G10, G18, G22 |
| Y9 | Cổng "tiền hàng + ship − giảm = tổng; lệch thì HELD", **chỉ như điều kiện cần**, sau khi bỏ phương trình tự suy | U:L103, T:L126 | đọc U:L99-102; roadmap CHT `:82` |
| Y10 | Từ điển đơn vị chỉ cần thứ có ca: dạng "k" 1.023 tin, "XtrY" 238 tin. Không cần "cành", SĐT mở đầu chữ O, số viết bằng chữ (0 tin) | B:L200-202 (phần đúng) | Q26 |
| Y11 | Nguyên tắc khớp EAIS: một bộ chuẩn hoá số cho cả nạp và hỏi (EAIS đã làm); câu số liệu không qua vector hay model; thiếu thì hỏi lại; fine-tune sau cùng | P:L246-284 | G22 (`ingest.go:311,352`, `ask.go:145`), G04, §19 |
| Y12 | EAIS làm lõi; không build mới; không lấy 2 repo hệ cũ làm lõi | I:L9-30 | khớp quyết định 1, AGENTS.md §9, §18 |
| Y13 | `cmd/chatbridge` tương thích hợp đồng callback AI của chat-crm (`request_id`, `callback_url`; chat-crm ký HMAC) | M:L90, W:L136 | G16, G20 |
| Y14 | Bài toán "báo cáo qua Zalo / nhiều phiên bản / dòng Total" là đúng loại bài EAIS đã mã hoá | R:L140-165 | `execution/reports/doc.go:1-12` |

---

## §5. Riêng Data Digestion (Trạm 1)

### 5.1 Khẳng định về Trạm 1 trong bộ tài liệu

**ĐÚNG (dùng được):**
- Số dòng các bảng nguồn và bảng đích (U01, U04, U07, U10, U16, U17, U23, U28; T02).
- Phủ SĐT 10,71% (U07, U11).
- 141 cuộc có ghi âm, nhóm theo hướng và trạng thái (U23, U42).
- Các cột đích `crm_*` có thật (U37, U38).
- Ràng buộc schema v6 (M05, M11, M15, M17, M18, M25).
- `messages_latest` thiếu dòng nên phải dựng lại inbox từ `messages` (M14).

**SAI (không được dùng):**
- "206 CONTACT_CARD": thật là 343 (U06, M28, K10, V12).
- "Nâng phủ SĐT > 80%": trần ≤ 19,7% (U35).
- "3.323 tin chốt đơn": 42 (T07).
- "12 kênh": 9 trong tin nhắn (U03, B01).
- `'chat'` viết thường và `'payment…'` trong `msg_type`: 0 dòng (U29, T05, B02).
- Cột nguồn trong bảng mapping: 34/70 không có (M08, M09, M27).
- "Hoàn toàn sync được": đo ra 6 loại chặn (M24).
- Trạng thái `'CONFIRMED'`/`'VERIFIED'` vi phạm CHECK (U40, T13).
- CDR "có audio": 0 URL (U43).
- Phương trình cổng toán tự suy nên luôn đúng (U39).
- TR2 "cửa sổ 5 phút": TR3 mới có cửa sổ, mặc định 60 phút (T10, W12).
- Mọi đường dẫn và bảng EAIS bịa ở W, B, K.

**CHƯA ĐO:**
- 2.654 và 3.323: regex không ghi (U05, U12).
- 114 MB (U02).
- DB ragbot_v2_dev, ABMS (U41, V02, I07).
- Mã 2 repo hệ cũ.
- "0% hallucination", "99.99%", "60–80% token".
- "2.475 test" (W22).

### 5.2 Dữ liệu có ĐÁP ÁN THẬT để đo (đếm bằng SQL chỉ đọc)

| Đáp án | Số (lệnh) | Dùng để đo gì |
|---|---|---|
| Số dòng nguồn theo thực thể: tin 92.356; hội thoại 7.061; khách chat 2.391; nhóm 4.084 dòng / 1.825 nhóm; thành viên 22.144; cảm xúc 469; tag 91 + 144; tệp 6.816; cuộc gọi 653 | Q01, Q17 | cổng ra Pha 1: với từng thực thể, **nguồn = đích + cách ly**; chạy lại lần hai thì 0 bản ghi mới (roadmap CHT `:79`) |
| Lỗi dữ liệu biết trước, phải vào cách ly có lý do: 10.987 tin không có `conversation_id`; 89 tin `time` NULL; 2 tin `time` trước 2000; 7.416 tin `content` NULL; 1 tin > 16.384 byte; 629 nhóm khoá trùng (dư 700 dòng); 2.350 tin có `msg_type` không có đích v6; 6.123 hội thoại không có tin trỏ tới | Q23, Q24 | ca âm của bộ nạp: mỗi loại phải ra đúng số dòng cách ly với đúng mã lý do; thiếu hay thừa là lỗi im lặng |
| Hướng tin: 39.880 tin có `sender_id` = `uid` bot; 21.263 tin có người nhận là bot; 31.220 tin không phải cả hai (nhóm) | Q18 | đáp án cho map `sender_participant_id` (CONNECTION hay CONTACT), vì hệ cũ không có cột `is_self` |
| Enum: phân bố `channel_type` / `msg_type` theo bảng (gồm `'ZALO'` = tệp ghi âm, 6 dòng rác ở bảng bot, chuỗi `'NULL'`) | Q04-Q08, Q13 | đáp án cho bảng ánh xạ danh mục đóng + CHECK |
| SĐT có cấu trúc: 256 hồ sơ có phone; 343 `CONTACT_CARD` (149 có chuỗi dạng SĐT) | Q10, Q20 | tập giao "hồ sơ có phone × người đó tự gõ SĐT" làm đáp án cho bộ bóc SĐT; trần ≤ 19,7% cho kỳ vọng |
| Sự kiện cuộc gọi: 653 cuộc (hướng, trạng thái, `duration_sec`); 141 ghi âm ↔ 148 tệp | Q13, Q14 | nạp sự kiện cuộc gọi; không cần model |
| Nhãn do người ghi: `zalo_workgpt_tag_user` 144; `chat_funnel_logs` 168 (có `changed_by_name`); `conv_assignment_log` 67 | Q01 | đáp án cho việc gắn tag, chuyển nấc phễu, phân công (nếu Pha 0 chọn việc liên quan) |

**KHÔNG có đáp án thật** (phải gán nhãn tay 30–100 ca theo `LO-TRINH-HOC.md:76-80`, hoặc để sau):
- Đơn hàng: `crm_orders` = 0. Tin có "tổng" + số tiền chỉ 42, trong đó 31 do bot gửi.
- Danh mục sản phẩm: `crm_products` = 0. 39 Google Sheets nằm ngoài DB, đọc chúng là gọi bên thứ ba (H4).
- Transcript: `call_transcripts` = 0.
- Nhãn rủi ro `audit_messages`: là đầu ra của bộ dò cũ; `bot_no_reply` chết từ 07/2026 (H10). Không dùng làm đáp án.

### 5.3 Luồng chuẩn cho Trạm 1 theo nguồn EAIS (trích, không thêm mới)

1. **Pha 0:** trả lời `Q-CHT-1..5` ở `docs/CHO-QUYET-DINH.md` §6 (chế độ A/B; đích dữ liệu và cách nạp; việc đầu tiên; EAIS đọc DB chat thế nào; ai ký độ chính xác). Nguồn: roadmap CHT `:78`, `:118`.
2. **Pha 1, bước 2:** bảng ánh xạ cột cũ sang mới. Vế nguồn **viết lại từ catalog** (Q22), không dùng bảng của M.
3. **Pha 1, bước 3–4:** nạp một lần vào `lab_chat`, cách ly kèm lý do, đối soát theo bảng 5.2.
4. **Sau Pha 1:** chọn **một** việc. Đo sản lượng trước khi xây.

**Ngoài phạm vi, báo để chủ dự án xét (không sửa):**
- `docs/tenants/chat-commerce/00-ROADMAP.md:49` (lớp 2) và `:79` (Pha 1 bước 3) của EAIS vẫn ghi "nạp lại qua cửa nạp của ứng dụng chat mới". Câu này trái quyết định 1 (không chạy mã chat-crm).
- `cmd/chatbridge/ngu_canh.go:3-6` đọc thẳng DB của ứng dụng chat (`CHAT_DB_URL`) và tự ghi là "shortcut".

---

## Phụ lục A. Lệnh chạy lại được

Chép khối đầu vào bash một lần, rồi chạy từng khối. SQL đi qua stdin (heredoc có nháy) để bash không bung `$`.

```bash
S=/tmp/claude-1000/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/scratchpad
D=$S/soat-docs-ban-chep/docs; E=$S/soat-docs-ban-chep/eais; C=$S/chatcrm-ban-chep
q() { docker exec -i -e PGOPTIONS='-c default_transaction_read_only=on -c statement_timeout=120000' uat-workgpt-local-pg psql -U workgpt_app -d uat_workgpt_ai -X -A -t; }
```

**Q01: số dòng mọi bảng, số bảng có dữ liệu/rỗng, tổng dòng**
```bash
q <<'SQL'
WITH t AS (SELECT table_name, (xpath('/row/c/text()', query_to_xml(format('select count(*) as c from public.%I', table_name), false, true, '')))[1]::text::bigint AS n
 FROM information_schema.tables WHERE table_schema='public' AND table_type='BASE TABLE')
SELECT 'non_empty='||count(*) FILTER (WHERE n>0)||' empty='||count(*) FILTER (WHERE n=0)||' total='||count(*)||' sum_rows='||sum(n) FROM t
UNION ALL SELECT string_agg(table_name||'='||n, ' ' ORDER BY table_name) FROM t;
SQL
```
Kết quả: `non_empty=104 empty=56 total=160 sum_rows=152896`, kèm dòng đếm từng bảng.

**Q03: kích thước DB**
```bash
q <<'SQL'
SELECT pg_size_pretty(pg_database_size(current_database()));
SQL
```
Kết quả: `75 MB`.

**Q04: phân bố `msg_type`, và các giá trị tài liệu nêu**
```bash
q <<'SQL'
SELECT coalesce(msg_type,'<NULL>')||'='||n FROM (SELECT msg_type, count(*) n FROM zalo_workgpt_messages GROUP BY msg_type) s ORDER BY n DESC;
SELECT 'lower_chat='||count(*) FILTER (WHERE msg_type='chat')||' not_upper='||count(*) FILTER (WHERE msg_type<>upper(msg_type))||' json='||count(*) FILTER (WHERE lower(msg_type)='json')||' payment='||count(*) FILTER (WHERE msg_type ILIKE '%payment%') FROM zalo_workgpt_messages;
SQL
```
Kết quả: CHAT 75.467, IMAGE 11.029, VIDEO 1.505, FILE 1.042, CALL_TIME 952, ACTION_LIST 517, NULL 503, LINK 394, CONTACT_CARD 343, STICKER 226, LOCATION 138, CARD_REMINDER 106, VOICE 76, BANK_CARD 21, GROUP_POLL_* 22, UNKNOWN 8, DOCUMENT 5, chuỗi 'NULL' 1, tên tệp 1. `lower_chat=0 not_upper=1 json=0 payment=0`.

**Q05: `msg_type` NULL theo kênh**
```bash
q <<'SQL'
SELECT coalesce(channel_type,'<NULL>')||'='||n FROM (SELECT channel_type, count(*) n FROM zalo_workgpt_messages WHERE msg_type IS NULL GROUP BY channel_type) s ORDER BY n DESC;
SQL
```
Kết quả: zalo 308, messenger 192, whatsapp 3.

**Q06: `channel_type` của tin nhắn, số giá trị khác nhau từng bảng**
```bash
q <<'SQL'
SELECT quote_literal(coalesce(channel_type,'<NULL>'))||'='||n FROM (SELECT channel_type, count(*) n FROM zalo_workgpt_messages GROUP BY channel_type) s ORDER BY n DESC;
SELECT 'distinct: messages='||(SELECT count(DISTINCT channel_type) FROM zalo_workgpt_messages)||' bot='||(SELECT count(DISTINCT channel_type) FROM zalo_workgpt_bot)||' user_chat='||(SELECT count(DISTINCT channel_type) FROM zalo_workgpt_user_chat)||' upload='||(SELECT count(DISTINCT channel_type) FROM zalo_workgpt_google_storage_upload)||' conversation='||(SELECT count(DISTINCT channel_type) FROM zalo_workgpt_conversation);
SQL
```
Kết quả: zalo 77.978, messenger 5.987, whatsapp 3.375, web 2.557, webbot 1.182, zalo_miniapp 577, zalo_oa 351, line 344, shopee 5. `messages=9 bot=12 user_chat=10 upload=8 conversation=8`.

**Q07: `channel_type` của bot**
```bash
q <<'SQL'
SELECT quote_literal(coalesce(channel_type,'<NULL>'))||'='||n FROM (SELECT channel_type, count(*) n FROM zalo_workgpt_bot GROUP BY channel_type) s ORDER BY n DESC;
SQL
```
Kết quả: zalo 139, messenger 66, web 46, whatsapp 16, zalo_oa 12, zalo_miniapp 8, 'gói test zalo_oa  ch' 4, tiktok_shop 4, shopee 3, line 3, kakaotalk 2, 'payment 1.7 million ' 2.

**Q08: `channel_type` của upload và `user_chat`**
```bash
q <<'SQL'
SELECT 'upload '||quote_literal(coalesce(channel_type,'<NULL>'))||'='||n FROM (SELECT channel_type, count(*) n FROM zalo_workgpt_google_storage_upload GROUP BY channel_type) s ORDER BY n DESC;
SELECT 'user_chat '||quote_literal(coalesce(channel_type,'<NULL>'))||'='||n FROM (SELECT channel_type, count(*) n FROM zalo_workgpt_user_chat GROUP BY channel_type) s ORDER BY n DESC;
SQL
```
Kết quả: upload zalo 5.415, whatsapp 611, messenger 478, ZALO 148, zalo_miniapp 78, line 62, zalo_oa 17, web 7. user_chat zalo 2.041, NULL 143, web 81, messenger 41, ZALO 19, …

**Q09: tin theo kênh × loại, toàn bộ và chỉ CHAT**
```bash
q <<'SQL'
SELECT 'all', count(*) FILTER (WHERE channel_type='zalo' AND type='USER'), count(*) FILTER (WHERE channel_type='zalo' AND type='GROUP'), count(*) FILTER (WHERE channel_type='messenger'), count(*) FILTER (WHERE channel_type='web'), count(*) FILTER (WHERE channel_type='whatsapp') FROM zalo_workgpt_messages
UNION ALL SELECT 'chat_only', count(*) FILTER (WHERE channel_type='zalo' AND type='USER'), count(*) FILTER (WHERE channel_type='zalo' AND type='GROUP'), count(*) FILTER (WHERE channel_type='messenger' AND type='USER'), count(*) FILTER (WHERE channel_type='web'), count(*) FILTER (WHERE channel_type='whatsapp') FROM zalo_workgpt_messages WHERE msg_type='CHAT';
SQL
```
Kết quả: `all|45010|32929|5987|2557|3375`; `chat_only|37945|26161|4462|2451|2268`.

**Q10: phủ SĐT, email của `user_chat`**
```bash
q <<'SQL'
SELECT 'phone_nonempty='||count(*) FILTER (WHERE coalesce(btrim(phone),'')<>'')||' phone_notnull='||count(*) FILTER (WHERE phone IS NOT NULL)||' email_nonempty='||count(*) FILTER (WHERE coalesce(btrim(email),'')<>'')||' total='||count(*) FROM zalo_workgpt_user_chat;
SQL
```
Kết quả: `phone_nonempty=256 phone_notnull=2349 email_nonempty=16 total=2391`.

**Q12: đuôi tệp upload**
```bash
q <<'SQL'
SELECT 'lower '||coalesce(e,'<none>')||'='||n FROM (SELECT lower(substring(file_name from '\.([A-Za-z0-9]{1,5})$')) e, count(*) n FROM zalo_workgpt_google_storage_upload GROUP BY 1) s ORDER BY n DESC LIMIT 25;
SELECT 'case '||coalesce(e,'<none>')||'='||n FROM (SELECT substring(file_name from '\.([A-Za-z0-9]{1,5})$') e, count(*) n FROM zalo_workgpt_google_storage_upload GROUP BY 1) s ORDER BY n DESC LIMIT 25;
SQL
```
Kết quả (lower): jpg 4.451, png 928, mp4 413, (không đuôi) 335, webm 143, pdf 140, docx 98, txt 74, mov 68, xlsx 53, jpeg 35, webp 10, m4a 10, doc 9… (case): jpg 4.402, JPG 49, mov 60, MOV 8…

**Q13: 148 dòng `'ZALO'` là gì; liên kết với `call_logs`**
```bash
q <<'SQL'
SELECT coalesce(e,'<none>')||'/'||coalesce(msg_type,'<NULL>')||'='||n FROM (SELECT lower(substring(file_name from '\.([A-Za-z0-9]{1,5})$')) e, msg_type, count(*) n FROM zalo_workgpt_google_storage_upload WHERE channel_type='ZALO' GROUP BY 1,2) s ORDER BY n DESC;
SELECT 'call_attach_match_upload_ZALO='||count(*) FILTER (WHERE EXISTS (SELECT 1 FROM zalo_workgpt_google_storage_upload u WHERE u.id=c.attachment_id AND u.channel_type='ZALO'))||' with_attach='||count(*) FILTER (WHERE attachment_id IS NOT NULL) FROM zalo_workgpt_call_logs c;
SQL
```
Kết quả: `webm/FILE=138`, `m4a/FILE=10`; `call_attach_match_upload_ZALO=141 with_attach=141`.

**Q14: cuộc gọi và ghi âm**
```bash
q <<'SQL'
SELECT 'with_attach='||count(*) FILTER (WHERE attachment_id IS NOT NULL)||' rec_bytes_gt0='||count(*) FILTER (WHERE recording_bytes>0)||' both='||count(*) FILTER (WHERE attachment_id IS NOT NULL AND recording_bytes>0)||' sum_dur='||sum(duration_sec)||' total='||count(*) FROM zalo_workgpt_call_logs;
SELECT coalesce(direction,'<NULL>')||'/'||coalesce(state,'<NULL>')||'='||n FROM (SELECT direction, state, count(*) n FROM zalo_workgpt_call_logs WHERE recording_bytes>0 GROUP BY 1,2) s ORDER BY n DESC;
SQL
```
Kết quả: `with_attach=141 rec_bytes_gt0=141 both=141 sum_dur=6799 total=653`; in/end_requested 82, in/ended 24, out/cancelled_api 18, out/ended 16, in/rejected_api 1.

**Q15: CDR tổng đài**
```bash
q <<'SQL'
SELECT 'cdrs_total='||count(*)||' sum_talk='||sum(talk_sec)||' rec_url='||count(*) FILTER (WHERE coalesce(recording_url,'')<>'') FROM callcenter_cdrs;
SELECT 'excl_2_newest: n='||count(*)||' talk='||sum(talk_sec) FROM (SELECT talk_sec FROM callcenter_cdrs ORDER BY created_at DESC OFFSET 2) s;
SELECT 'newest_2_created='||string_agg(created_at::date::text, ',') FROM (SELECT created_at FROM callcenter_cdrs ORDER BY created_at DESC LIMIT 2) s;
SQL
```
Kết quả: `cdrs_total=41 sum_talk=892 rec_url=0`; `excl_2_newest: n=39 talk=757`; hai dòng mới nhất tạo ngày 2026-11-23.

**Q16: nhãn `audit_messages`, bộ dò `bot_no_reply` theo thời gian**
```bash
q <<'SQL'
SELECT 'arr '||category::text||'='||n FROM (SELECT category, count(*) n FROM zalo_workgpt_audit_messages GROUP BY 1) s ORDER BY n DESC LIMIT 8;
SELECT 'elem '||c||'='||n FROM (SELECT unnest(category) c, count(*) n FROM zalo_workgpt_audit_messages GROUP BY 1) s ORDER BY n DESC;
SELECT 'bot_no_reply tu_2026-08='||count(*) FILTER (WHERE time >= '2026-08-01')||' truoc='||count(*) FILTER (WHERE time < '2026-08-01')||' max='||max(time)::date FROM zalo_workgpt_audit_messages WHERE 'bot_no_reply' = ANY(category);
SELECT 'all max='||max(time)::date||' tu_2026-08='||count(*) FILTER (WHERE time >= '2026-08-01') FROM zalo_workgpt_audit_messages;
SQL
```
Kết quả: mảng một nhãn 334, 302, 279, 67, 57, 47, 46. Theo nhãn: churn_risk 344, complaint 321, bot_no_reply 305, staff_misconduct 77, privacy_risk 68, negative_emotion 68, legal_risk 52, escalation 6. `bot_no_reply tu_2026-08=0 truoc=305 max=2026-07-07`; `all max=2026-11-10 tu_2026-08=125`.

**Q17: nhóm và thành viên**
```bash
q <<'SQL'
SELECT 'group_detail_rows='||count(*)||' distinct_group_id='||count(DISTINCT group_id)||' distinct_user_id='||count(DISTINCT user_id) FROM zalo_workgpt_group_detail;
SELECT 'group_rows='||count(*)||' distinct_group_id='||count(DISTINCT group_id) FROM zalo_workgpt_group;
SQL
```
Kết quả: `22144 / 1111 / 14253`; `4084 / 1825`.

**Q18: tin mẫu (chỉ in giá trị đúng/sai) và hướng tin**
```bash
q <<'SQL'
SELECT m.id, m.channel_type, m.msg_type, (m.content LIKE '%520.000%') AS has_520k, (m.content LIKE '%500.000%') AS has_500k, (m.content LIKE '%20.000%') AS has_20k, (m.sender_id = b.uid) AS sender_is_bot FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id WHERE m.id=92966;
SELECT id, channel_type, (content ~ '^TA1[0-9]{2}') AS starts_code, (content LIKE '%size S, M, L%') AS has_sizes FROM zalo_workgpt_messages WHERE id BETWEEN 90962 AND 90968 ORDER BY id;
SELECT id, (coalesce(content,'')||coalesce(link,'')) LIKE '%maps.app.goo.gl%' AS has_maps FROM zalo_workgpt_messages WHERE id=93128;
SELECT 'sender_is_bot='||count(*) FILTER (WHERE m.sender_id=b.uid)||' receiver_is_bot='||count(*) FILTER (WHERE m.receiver_id=b.uid)||' neither='||count(*) FILTER (WHERE m.sender_id IS DISTINCT FROM b.uid AND m.receiver_id IS DISTINCT FROM b.uid) FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id;
SQL
```
Kết quả: `92966|messenger|CHAT|t|t|t|t` (người gửi là bot); 90962, 90965-90968 = `t|t`, 90963-90964 = `f|f`; `93128|t`; `sender_is_bot=39880 receiver_is_bot=21263 neither=31220`.

**Q19: tin có chuỗi dạng SĐT; số người gửi khác nhau**
```bash
q <<'SQL'
WITH p AS (SELECT m.sender_id, (m.sender_id = b.uid) AS from_bot FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id
  WHERE m.content ~ '(^|[^0-9])(0|\+?84)(3|5|7|8|9)[0-9]{8}([^0-9]|$)')
SELECT 'strict_msgs='||count(*)||' from_bot='||count(*) FILTER (WHERE from_bot)||' distinct_nonbot_senders='||count(DISTINCT sender_id) FILTER (WHERE NOT coalesce(from_bot,false)) FROM p;
SELECT 'loose='||count(*) FILTER (WHERE content ~ '(0|84)(3|5|7|8|9)[0-9]{8}')||' loose_not_strict='||count(*) FILTER (WHERE content ~ '(0|84)(3|5|7|8|9)[0-9]{8}' AND NOT content ~ '(^|[^0-9])(0|\+?84)(3|5|7|8|9)[0-9]{8}([^0-9]|$)') FROM zalo_workgpt_messages;
SQL
```
Kết quả: `strict_msgs=701 from_bot=241 distinct_nonbot_senders=65`; `loose=2864 loose_not_strict=2163`.

**Q20: danh thiếp có chuỗi dạng SĐT**
```bash
q <<'SQL'
SELECT 'cc_total='||count(*)||' cc_phone_any_field='||count(*) FILTER (WHERE concat_ws(' ',content,metadata,msg_title,link) ~ '(0|84)(3|5|7|8|9)[0-9]{8}') FROM zalo_workgpt_messages WHERE msg_type='CONTACT_CARD';
SQL
```
Kết quả: `cc_total=343 cc_phone_any_field=149`.

**Q21: ràng buộc các bảng `crm_*` đích**
```bash
q <<'SQL'
SELECT conrelid::regclass||' '||conname||': '||pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid IN ('crm_orders'::regclass,'crm_merge_suggestions'::regclass,'call_transcripts'::regclass) AND contype='c' ORDER BY 1;
SQL
```
Kết quả: `crm_orders_status_check: CHECK (status IN ('draft','confirmed','completed','cancelled'))`; `crm_merge_suggestions_status_check: pending/merged/dismissed`; `call_transcripts_source_check: zalo/callcenter`…

**Q22: cột vế nguồn mà bảng mapping (M) nêu; vài cột và bảng khác tài liệu nêu**
```bash
q <<'SQL'
WITH claim(t, cols) AS (VALUES
 ('organizations','id,name'), ('zalo_workgpt_customer','id,email,name,phone,status'), ('zalo_workgpt_login_session','id,customer_id,token,expired_at'),
 ('zalo_workgpt_bot','id,bot_name,uid_zalo,avatar,channel_type,status,customer_id'), ('zalo_workgpt_account_and_bot','id,account_id,bot_id,role,permission'),
 ('zalo_workgpt_user_chat','id,user_id_zalo,user_name,avatar,phone,gender,dob,bot_id'), ('zalo_workgpt_conversation','id,conversation_id,bot_id,type,name,avatar'),
 ('zalo_workgpt_group_detail','id,group_id,member_uid,member_name,status'), ('zalo_workgpt_messages_latest','id,conversation_id,content,msg_type,created_at'),
 ('zalo_workgpt_messages','id,msg_id,cli_msg_id,conversation_id,sender_id,content,msg_type,channel_type,is_self,quote_msg_id,status,created_at'),
 ('zalo_workgpt_message_reactions','id,msg_id,user_id,reaction_icon,created_at'), ('zalo_workgpt_google_storage_upload','id,file_name,file_url,mime_type,file_size,msg_id')),
c AS (SELECT t, unnest(string_to_array(cols, ',')) col FROM claim)
SELECT t||': '||count(*)||' cột, thiếu '||count(*) FILTER (WHERE i.column_name IS NULL)||' ['||coalesce(string_agg(c.col, ',') FILTER (WHERE i.column_name IS NULL),'')||']'
FROM c LEFT JOIN information_schema.columns i ON i.table_schema='public' AND i.table_name=c.t AND i.column_name=c.col GROUP BY t ORDER BY t;
SELECT coalesce(type,'<NULL>')||'='||n FROM (SELECT type, count(*) n FROM zalo_workgpt_conversation GROUP BY type) s ORDER BY n DESC;
SELECT table_name||'.'||column_name FROM information_schema.columns WHERE table_schema='public' AND table_name IN ('zalo_workgpt_conversation','zalo_workgpt_messages_latest','zalo_workgpt_setting_bot_reply_group') AND column_name IN ('is_read','unread_count','unread','un_read','status') ORDER BY 1;
SELECT 'crm_merge_suggestions.'||c||'='||(SELECT count(*) FROM information_schema.columns WHERE table_name='crm_merge_suggestions' AND column_name=c) FROM unnest(ARRAY['evidence_msg_id','confidence_score','reason','score']) c;
SELECT 'table_uat_workgpt_messages='||count(*) FROM information_schema.tables WHERE table_name='uat_workgpt_messages';
SELECT table_name||': '||count(*) FILTER (WHERE column_name = ANY(string_to_array(cs, ',')))||'/'||array_length(string_to_array(cs, ','),1) FROM information_schema.columns
 JOIN (VALUES ('crm_orders','subtotal,discount_total,vat_total,total,paid_amount,due_amount,channel_type,source_bot_id,person_id'), ('crm_order_items','name,unit,quantity,unit_price,discount_amount,vat_amount,line_total'), ('crm_person_links','channel_type,uid,row_bot_id,zalo_core,fb_uid')) v(tn, cs) ON table_name=tn GROUP BY table_name, cs;
SQL
```
Kết quả:

| bảng | số cột tài liệu nêu | thiếu | tên cột thiếu |
|---|---|---|---|
| organizations | 2 | 0 | |
| account_and_bot | 5 | 4 | bot_id, role, account_id, permission |
| bot | 7 | 4 | uid_zalo, customer_id, status, bot_name |
| conversation | 6 | 1 | conversation_id |
| customer | 5 | 3 | name, status, email |
| google_storage_upload | 6 | 4 | mime_type, file_url, file_size, msg_id |
| group_detail | 5 | 3 | member_name, status, member_uid |
| login_session | 4 | 2 | token, expired_at |
| message_reactions | 5 | 2 | reaction_icon, msg_id |
| messages | 12 | 6 | is_self, msg_id, cli_msg_id, created_at, quote_msg_id, status |
| messages_latest | 5 | 2 | conversation_id, created_at |
| user_chat | 8 | 3 | user_id_zalo, bot_id, user_name |

Tổng cột thiếu: **34/70**. `USER=4146 GROUP=2915`. Có `conversation.unread`, `messages_latest.status`, `setting_bot_reply_group.un_read`. `evidence_msg_id=0 confidence_score=0 reason=1 score=1`. `table_uat_workgpt_messages=0`. `crm_orders 9/9`, `crm_order_items 7/7`, `crm_person_links 5/5`.

**Q23: chất lượng dữ liệu tin nhắn để nạp vào schema v6**
```bash
q <<'SQL'
SELECT 'conv_null='||count(*) FILTER (WHERE conversation_id IS NULL)||' time_null='||count(*) FILTER (WHERE time IS NULL)||' time_before_2000='||count(*) FILTER (WHERE time < '2000-01-01')||' content_null='||count(*) FILTER (WHERE content IS NULL)||' content_gt16384B='||count(*) FILTER (WHERE octet_length(content)>16384)||' msgid_empty='||count(*) FILTER (WHERE message_id IS NULL OR message_id='') FROM zalo_workgpt_messages;
SELECT 'dup_groups='||count(*)||' extra_rows='||coalesce(sum(n-1),0) FROM (SELECT row_bot_id, message_id, count(*) n FROM zalo_workgpt_messages WHERE coalesce(message_id,'')<>'' GROUP BY 1,2 HAVING count(*)>1) s;
SELECT 'conversations_without_messages='||count(*) FROM zalo_workgpt_conversation c WHERE NOT EXISTS (SELECT 1 FROM zalo_workgpt_messages m WHERE m.conversation_id=c.id);
SELECT 'latest_max='||(SELECT max(time)::date FROM zalo_workgpt_messages_latest)||' messages_max='||(SELECT max(time)::date FROM zalo_workgpt_messages);
SQL
```
Kết quả: `conv_null=10987 time_null=89 time_before_2000=2 content_null=7416 content_gt16384B=1 msgid_empty=0`; `dup_groups=629 extra_rows=700`; `conversations_without_messages=6123`; `latest_max=2026-07-09 messages_max=2026-11-20`.

**Q24: tin có `msg_type` không có đích trong v6 (text, image, file, video, link, card, sticker)**
```bash
q <<'SQL'
SELECT 'mapped_by_doc='||count(*) FILTER (WHERE msg_type IN ('CHAT','IMAGE','FILE','VIDEO','CONTACT_CARD','STICKER'))||' link='||count(*) FILTER (WHERE msg_type='LINK')||' no_v6_type='||count(*) FILTER (WHERE msg_type IS NULL OR msg_type NOT IN ('CHAT','IMAGE','FILE','VIDEO','CONTACT_CARD','STICKER','LINK')) FROM zalo_workgpt_messages;
SQL
```
Kết quả: `mapped_by_doc=89612 link=394 no_v6_type=2350`.

**Q25: tin giống báo giá hoặc chốt đơn**
```bash
q <<'SQL'
WITH m AS (SELECT m.content, (m.sender_id = b.uid) AS from_bot FROM zalo_workgpt_messages m LEFT JOIN zalo_workgpt_bot b ON b.id=m.row_bot_id)
SELECT 'price_vnd='||count(*) FILTER (WHERE content ~* '[0-9][0-9.,]*\s?(đ|vnd|vnđ|k\M|nghìn|ngàn|triệu|tr\M)')
 ||' tong_va_tien='||count(*) FILTER (WHERE content ILIKE '%tổng%' AND content ~* '[0-9][0-9.,]*\s?(đ|k|vnd|vnđ|nghìn|ngàn|triệu|tr)\M')
 ||' tu_bot='||count(*) FILTER (WHERE content ILIKE '%tổng%' AND content ~* '[0-9][0-9.,]*\s?(đ|k|vnd|vnđ|nghìn|ngàn|triệu|tr)\M' AND from_bot)
 ||' co_ship='||count(*) FILTER (WHERE content ILIKE '%tổng%' AND content ILIKE '%ship%' AND content ~* '[0-9][0-9.,]*\s?(đ|k|vnd|vnđ|nghìn|ngàn|triệu|tr)\M') FROM m;
SQL
```
Kết quả: `price_vnd=2476 tong_va_tien=42 tu_bot=31 co_ship=6`.

**Q26: các kiểu viết số tiền và SĐT mà tài liệu nêu**
```bash
q <<'SQL'
SELECT 'so_canh='||count(*) FILTER (WHERE content ~* '[0-9]+\s?cành')||' phone_O_dau='||count(*) FILTER (WHERE content ~ '(^|[^A-Za-z0-9])O[35789][0-9]{8}([^0-9]|$)')||' so_k='||count(*) FILTER (WHERE content ~* '(^|[^A-Za-z])[0-9]+([.,][0-9]+)?\s?k\M')||' so_tr='||count(*) FILTER (WHERE content ~* '[0-9]+\s?tr[0-9]')||' chu_tram_nghin='||count(*) FILTER (WHERE content ~* 'trăm\s+[0-9a-zà-ỹ ]{0,15}nghìn') FROM zalo_workgpt_messages;
SQL
```
Kết quả: `so_canh=0 phone_O_dau=0 so_k=1023 so_tr=238 chu_tram_nghin=0`.

**Q27: tài liệu khách gắn vào bot**
```bash
q <<'SQL'
SELECT 'total='||count(*)||' google='||count(*) FILTER (WHERE linkurl ILIKE '%docs.google.com%')||' sheets='||count(*) FILTER (WHERE linkurl ILIKE '%spreadsheets%')||' docs='||count(*) FILTER (WHERE linkurl ILIKE '%/document/%')||' workflows='||count(DISTINCT workflow_id) FROM zalo_workgpt_customer_document;
SQL
```
Kết quả: `total=39 google=39 sheets=34 docs=5 workflows=29`.

**Q28: vai đang dùng, RLS của DB hệ cũ**
```bash
q <<'SQL'
SELECT 'role '||rolname||' super='||rolsuper||' bypassrls='||rolbypassrls FROM pg_roles WHERE rolname=current_user;
SELECT 'rls_enabled='||count(*) FILTER (WHERE relrowsecurity)||' force='||count(*) FILTER (WHERE relforcerowsecurity) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname='public' AND c.relkind='r';
SQL
```
Kết quả: `role workgpt_app super=false bypassrls=false`; `rls_enabled=0 force=0`.

**Q29: `call_transcripts`, tin thoại**
```bash
q <<'SQL'
SELECT 'call_transcripts_cols='||count(*)||' sentiment_score='||count(*) FILTER (WHERE column_name='sentiment_score') FROM information_schema.columns WHERE table_name='call_transcripts';
SELECT 'voice_msgs='||count(*) FROM zalo_workgpt_messages WHERE msg_type='VOICE';
SQL
```
Kết quả: `call_transcripts_cols=33 sentiment_score=0`; `voice_msgs=76`.

**Q30: số ảnh theo đuôi tệp và theo `msg_type`**
```bash
q <<'SQL'
SELECT 'img4='||count(*) FILTER (WHERE lower(substring(file_name from '\.([A-Za-z0-9]{1,5})$')) IN ('jpg','jpeg','png','webp'))||' img6='||count(*) FILTER (WHERE lower(substring(file_name from '\.([A-Za-z0-9]{1,5})$')) IN ('jpg','jpeg','png','webp','gif','jfif'))||' msgtype_IMAGE='||count(*) FILTER (WHERE msg_type='IMAGE') FROM zalo_workgpt_google_storage_upload;
SQL
```
Kết quả: `img4=5424 img6=5431 msgtype_IMAGE=5324`.

**G01: migration và bảng của EAIS**
```bash
ls $E/db/migrations/ | wc -l
for f in $E/db/migrations/*.sql; do printf '%s: %s\n' $(basename $f) "$(grep -hoiE 'CREATE TABLE (IF NOT EXISTS )?[a-z_]+' $f | sed -E 's/CREATE TABLE (IF NOT EXISTS )?//I' | tr '\n' ' ')"; done
grep -hoiE 'CREATE TABLE (IF NOT EXISTS )?[a-z_]+' $E/db/migrations/*.sql | sed -E 's/CREATE TABLE (IF NOT EXISTS )?//I' | sort -u | wc -l
grep -l 'eais_app' $E/db/migrations/*.sql | wc -l; grep -c "tenant_id <> ''" $E/db/migrations/0010_tenant_khong_rong.sql
```
Kết quả: 11 tệp. 0001: entities, entity_aliases, facts, documents. 0003: decision_records, quarantine_records, usage_records. 0004: discrepancy_tickets, commands, audit_log. 0006: load_records. 0008: document_vectors. 0009: report_records, report_versions, report_history, delivery_ledger. Tổng **16** bảng. `eais_app` có ở 7 tệp; 0010 có 1 CHECK.

**G02: đường dẫn EAIS mà tài liệu nêu**
```bash
for p in data/pgstore/migrations/001_init.sql data/pgstore/store.go core/pack/loader.go data/ingestion/service.go data/normalization/vietnamese.go data/sourceoftruth/reconciler.go execution/commands/executor.go execution/reports/service.go intelligence/intent/detector.go reliability/audit/logger.go reliability/validation/validator.go security/auth/authorizer.go data/entityresolution/resolver.go core/pipeline/ask.go intelligence/router/router.go intelligence/rag/rag.go intelligence/rag/semantic.go intelligence/models/decide.go cmd/chatbridge/main.go cmd/chatbridge/kiem_so.go core/tenant/pack.go data/ingestion/ingest.go data/normalization/engine.go data/sourceoftruth/query.go intelligence/intent/intent.go execution/commands/pipeline.go execution/reports/tr3.go cmd/eais/auth.go platform/pgstore/pgstore.go; do [ -e "$E/$p" ] && echo "CO    $p" || echo "KHONG $p"; done
```
Kết quả: 12 dòng KHONG (từ `001_init.sql` tới `authorizer.go`); 17 dòng CO.

**G03: định danh mà tài liệu nêu (đếm trong mã Go không phải test)**
```bash
cd $E && for id in extendTableWindow computeAggregate ComputeAggregate UNBOUND_NUMBER_IN_TEXT StatusBlockedValidation RouteStructuredFact RouteKnowledgeRAG RouteCommand app.current_tenant UnifiedEventEnvelope NormalizedSpan AuditTrace PENDING_APPROVAL '"VERIFIED"' CONTESTED 'Reconcile(' 'Submit(' 'Engine) Ask' 'Executor) Execute' Jev Kev systemone; do printf '%-26s %s\n' "$id" "$(grep -rnF --include=*.go -- "$id" core data execution intelligence reliability platform cmd observability | grep -v _test.go | wc -l)"; done
# vế ngược: cùng cách đếm phải tìm ra định danh có thật
for id in restoreDiacritics CountNumbers BindClaims TypedFidelity ForbidUnitWords verdictGap RouteClarification ContextPackage; do printf '%-20s %s\n' "$id" "$(grep -rlF --include=*.go -- "$id" core data execution intelligence reliability platform cmd | grep -v _test.go | head -3 | tr '\n' ' ')"; done
```
Kết quả: mọi định danh ở vòng đầu đều 0. Vòng hai tìm ra đủ 8 định danh (ví dụ `restoreDiacritics` → `intelligence/rag/semantic.go`; `ForbidUnitWords` → `core/pipeline/ask.go`, `reliability/validation/knowledge.go`).

**G04: route và kết cục của EAIS**
```bash
sed -n '204,215p;326,333p' $E/core/contracts/contracts.go
```
Kết quả: 12 route: DIRECT_LLM, SQL_QUERY, FULL_TEXT_SEARCH, RAG, HYBRID_RETRIEVAL, CALCULATION, TOOL, WORKFLOW, AGENT, CLARIFICATION, HUMAN_ESCALATION, REJECT. 8 kết cục.

**G05: các chặng C0–C7**
```bash
sed -n '55,58p' $E/execution/commands/pipeline.go; grep -n 'func (p \*Pipeline) Run' $E/execution/commands/pipeline.go
```
Kết quả: `{"C0","accept"} {"C1","tenant"} {"C2","understand"} {"C3","params"} {"C4","permission"} {"C4b","ledger"} {"C5","rules"} {"C6","write"} {"C7","verify"}`; `283:func (p *Pipeline) Run`.

**G06: tệp pack**
```bash
ls $E/tenants/construction/pack/
```
Kết quả: intents.yaml lexicon.yaml metrics.yaml pack.yaml policy.yaml sources.yaml templates.yaml tools.yaml.

**G07: tenant có sẵn; tài liệu có nhắc không**
```bash
ls $E/tenants/; ls $E/tenants/chat-commerce/lab/schema/; sed -n '3,9p' $E/docs/tenants/chat-commerce/00-ROADMAP.md
grep -c 'chat-commerce\|lab_chat' $D/*.md
```
Kết quả: chat-commerce, construction, sports. Schema lab có `01-portal.sql … 05-version.sql`. "Shop Chat Mẫu … hư cấu". 11/11 tài liệu: 0 lần nhắc.

**G08: cột `facts`**
```bash
sed -n '36,50p' $E/db/migrations/0001_win.sql; grep -n 'ALTER TABLE facts' $E/db/migrations/*.sql
```
Kết quả: tenant_id, id, metric, entity_id, occurred_on, value, unit, approx, source_type, source_ref, raw, observed_at, reported_by, ord (+ note ở 0011).

**G09: TR1–TR3 và cửa sổ W**
```bash
sed -n '7,8p' $E/execution/reports/doc.go; sed -n '48,52p' $E/execution/reports/store.go
```
Kết quả: "TR1 (khoá nguồn), TR2 (vân tay), TR3 (nghi trùng trong cửa sổ W)"; "bốn kết cục ACCEPTED / HELD / QUARANTINED / DUPLICATE"; `window()` mặc định `60 * time.Minute`.

**G10: endpoint của `eais serve`**
```bash
sed -n '94,112p' $E/cmd/eais/server.go | grep -oE '"[A-Z]+ /[^"]*"'
```
Kết quả: `"GET /healthz" "POST /v1/ask" "POST /v1/evidence" "POST /v1/ingest" "GET /v1/trace/{id}" "POST /v1/commands/"`.

**G11: số hàm test (đếm tĩnh, không chạy)**
```bash
grep -rhoE '^func Test[A-Za-z0-9_]*\(' --include=*_test.go $E | wc -l
grep -rhoE '^func Test[A-Za-z0-9_]*\(' --include=*_test.go $E --exclude-dir=sources | wc -l
```
Kết quả: 1.733; 1.460.

**G12: số bảng chat-crm v6; bảng phân công/SLA/phễu/crm**
```bash
for f in chat portal external_incoming quarantine version upgrade; do printf '%s: ' $f; grep -cE '^\s*CREATE TABLE' $C/application/schema/$f.sql; done
grep -ciE 'CREATE TABLE (conversation_assignments|sla_|conversation_sla|funnel|crm_)' $C/application/schema/*.sql
```
Kết quả: chat 28, portal 4, external_incoming 2, quarantine 1, version 1, upgrade 0, tức **36**. Bảng phân công/SLA/phễu/crm: 0.

**G13: cột vế đích chat-crm mà bảng mapping nêu (kèm ca âm)**
```bash
cat $C/application/schema/portal.sql $C/application/schema/chat.sql $C/application/schema/external_incoming.sql $C/application/schema/quarantine.sql | awk -v RS=';' '
BEGIN{
 c["portal_users"]="id sso_issuer sso_subject user_name user_email";
 c["portal_accounts"]="id tenant_id portal_user_id account_name account_status";
 c["portal_sessions"]="id session_token_hash portal_user_id tenant_id portal_account_id session_expires_at session_revoked_at";
 c["provider_namespaces"]="id tenant_id provider_type namespace_kind namespace_external_key";
 c["provider_connections"]="id tenant_id owner_portal_account_id provider_namespace_id connection_external_uid connection_name connection_avatar_url connection_enabled";
 c["provider_connection_shares"]="tenant_id provider_connection_id portal_account_id share_can_view share_can_send share_can_edit_message share_can_delete_message share_conversation_scope share_revoked_at";
 c["provider_contacts"]="id tenant_id provider_namespace_id provider_type provider_uid provider_global_id contact_name contact_avatar_url contact_phone contact_email contact_gender contact_birth_date";
 c["conversations"]="id tenant_id provider_connection_id conversation_external_key conversation_type conversation_name conversation_avatar_url direct_peer_contact_id conversation_latest_seq conversation_member_count";
 c["conversation_participants"]="id tenant_id conversation_id participant_kind provider_contact_id provider_connection_id participant_active";
 c["conversation_settings"]="tenant_id conversation_id setting_pinned_at setting_muted_until setting_mute_forever setting_archived_at setting_ai_reply";
 c["conversation_read_state"]="tenant_id conversation_id read_seq seen_seq read_baseline_seq clear_before_seq";
 c["conversation_inbox"]="tenant_id conversation_id provider_connection_id last_message_id last_message_seq last_sender_id last_message_preview last_message_type last_message_at inbox_activity_at last_message_deleted last_event_seq inbox_pinned inbox_unread";
 c["messages"]="id tenant_id conversation_id message_seq sender_participant_id sent_by_portal_account_id message_content message_content_type message_payload message_reply_to_seq message_status message_sent_at message_ingested_at message_edited_at";
 c["message_ingestion_keys"]="tenant_id provider_connection_id conversation_id ingestion_direction ingestion_key ingestion_request_fingerprint message_id";
 c["message_reactions"]="id tenant_id conversation_id message_id reactor_participant_id reaction_code reaction_source_at reaction_event_key reacted_by_portal_account_id";
 c["tags"]="id tenant_id tag_name tag_color"; c["conversation_tags"]="tenant_id conversation_id tag_id";
 c["portal_notifications"]="id tenant_id recipient_portal_account_id conversation_id notification_event_seq notification_type notification_read_at";
 c["storage_objects"]="object_state attached_message_id";
}
{ if (match($0, /CREATE TABLE [a-z_]+ \(/)) { s=substr($0,RSTART+13); split(s,a," "); t=a[1]; if (t in c) { n=split(c[t],cols," "); miss=""; for(i=1;i<=n;i++){ if ($0 !~ ("[(, \n]" cols[i] " ")) miss=miss" "cols[i] } print t": "n" cột, thiếu:" (miss==""?" 0":miss); seen[t]=1 } } }
END{ for (t in c) if (!(t in seen)) print t": KHÔNG THẤY CREATE TABLE" }'
# ca âm: cùng cách kiểm phải bắt được cột bịa
cat $C/application/schema/portal.sql $C/application/schema/chat.sql | awk -v RS=';' 'BEGIN{c["messages"]="message_seq is_self msg_id"; c["portal_users"]="user_email user_phone"} { if (match($0, /CREATE TABLE [a-z_]+ \(/)) { s=substr($0,RSTART+13); split(s,a," "); t=a[1]; if (t in c) { n=split(c[t],cols," "); miss=""; for(i=1;i<=n;i++){ if ($0 !~ ("[(, \n]" cols[i] " ")) miss=miss" "cols[i] } print t": "n" cột, thiếu:" (miss==""?" 0":miss) } } }'
```
Kết quả: 19 bảng, 141 cột, mỗi bảng "thiếu: 0". Ca âm báo đúng `user_phone`, `is_self`, `msg_id`.

**G14: khoá ngoại chat-crm**
```bash
grep -ohE 'FOREIGN KEY ?\([^)]*\) ?REFERENCES [a-z_]+' $C/application/schema/*.sql | grep -vE 'FOREIGN KEY ?\(tenant_id' | sort | uniq -c
grep -ohE 'FOREIGN KEY ?\([^)]*\)' $C/application/schema/*.sql | grep -cE 'FOREIGN KEY ?\(tenant_id'
grep -ohE '[a-z_]+ bigint[^,]* REFERENCES [a-z_]+' $C/application/schema/*.sql
grep -nE 'FOREIGN KEY ?\(modifier_id\) ?REFERENCES portal_accounts' $C/application/schema/*.sql | cut -c1-120
```
Kết quả: 1 ngoại lệ `FOREIGN KEY(modifier_id) REFERENCES portal_accounts` (`quarantine.sql:43`); 61 FK dẫn đầu `tenant_id`; 5 `REFERENCES portal_users`.

**G15: CHECK/UNIQUE chat-crm mà M trích**
```bash
CS=$C/application/schema
sed -n '76p;160p;171p;554p' $CS/chat.sql | cut -c1-120
grep -o 'conversation_type smallint NOT NULL CHECK(conversation_type IN (1,2))' $CS/chat.sql
grep -o 'CHECK((conversation_type=1 AND direct_peer_contact_id IS NOT NULL) OR (conversation_type=2 AND direct_peer_contact_id IS NULL))' $CS/chat.sql
grep -o "CHECK((message_content_type='text')=(message_payload IS NULL) OR message_status=2)" $CS/chat.sql
grep -oE "provider_type text NOT NULL CHECK\([^)]*\)" $CS/chat.sql | head -1
grep -oE "ingestion_direction text NOT NULL CHECK\([^)]*\)" $CS/chat.sql
grep -oE "reaction_code text CHECK\([^,]*" $CS/chat.sql; grep -o 'UNIQUE(tenant_id,message_id,reactor_participant_id)' $CS/chat.sql
grep -oE "CREATE UNIQUE INDEX idx_tags_active_name[^;]*" $CS/chat.sql
grep -oE "contact_gender smallint CHECK\([^)]*\)" $CS/chat.sql; grep -oE "user_email text CHECK\([^;]{0,120}" $CS/portal.sql | head -1
grep -oE "CHECK\(share_can_view[^)]*\)" $CS/chat.sql | head -1; grep -oE "num_nulls\([^)]*\) IN \([^)]*\)" $CS/chat.sql | head -1
grep -c PARKED $CS/external_incoming.sql; grep -c incoming_claim_token $CS/chat.sql
grep -oE "CREATE (UNIQUE )?INDEX [a-z_]+ ON provider_incoming_events[^;]*WHERE" $CS/*.sql | sed 's/.*INDEX //; s/ ON.*//'
grep -oE "delivery_state text NOT NULL DEFAULT 'PENDING' CHECK\([^)]*\)" $CS/chat.sql
grep -oE "PRIMARY KEY\(tenant_id,provider_connection_id,conversation_id,ingestion_direction,ingestion_key\)" $CS/chat.sql
grep -oE "read_baseline_seq bigint[^,]*" $CS/chat.sql | head -1; grep -oE "session_token_hash bytea[^,]*" $CS/portal.sql
grep -o "4 = cột conversation_settings.setting_ai_reply[^;]*" $CS/version.sql | cut -c1-80
```
Kết quả: mọi `grep -o` ra đúng chuỗi tài liệu trích. PARKED 7; `incoming_claim_token` 2. Chỉ mục có `WHERE`: `idx_incoming_connection_order`, `_message_order`, `_mutation_order`, `_reaction_order`, `idx_incoming_message`, `idx_incoming_target` (6 chỉ mục, 4 cái `*_order`).

**G16: tài liệu chat-crm mà M trích**
```bash
for p in roadmap/09-Nhung-cho-dang-hong.md roadmap/13-Ba-su-co-da-tra-gia.md roadmap/17-Mo-hinh-du-lieu.md application/docs/architecture/CHAT-APP-EXPERT-DESIGN-REPORT.md application/docs/architecture/55-CORE-FLOW-COVERAGE-MATRIX.md application/docs/architecture/43-CORE-CHAT-FLOW-EXTENSION-PLAN.md application/docs/architecture/44-ADVANCED-CHAT-FEATURES-PLAN.md application/docs/technical/AI-REPLY-CALLBACK.md; do [ -f "$C/$p" ] && echo "CO $p" || echo "KHONG $p"; done
sed -n '90p' $C/application/docs/architecture/55-CORE-FLOW-COVERAGE-MATRIX.md | cut -c1-80; sed -n '137,138p;16,18p;97p' $C/application/docs/technical/AI-REPLY-CALLBACK.md | cut -c1-100
grep -n 'Sự cố 2\|một trăm hai mươi tám tin mất' $C/roadmap/13-Ba-su-co-da-tra-gia.md | cut -c1-80; grep -n '^### B1\|^### A2\|^### A3' $C/roadmap/09-Nhung-cho-dang-hong.md
grep -n 'F05' $C/application/CLAUDE.md | cut -c1-90
```
Kết quả: 8/8 tệp có; các dòng trích khớp (55:90 "manual OUT … CHƯA CÓ"; AI-REPLY 137-138 "hàng đợi bộ nhớ … mất câu hỏi"); 13:106, 134; 09:160 (B1), 67 (A2), 82 (A3); F05 ở `CLAUDE.md:58`.

**G17: kiểm link markdown `file://` (tool G18 không quét dạng này)**
```bash
for f in $D/*.md; do n=0; bad=0; out=""; while IFS= read -r u; do n=$((n+1)); p=${u#file://}; anchor=""; case "$p" in *#L*) anchor=${p#*#L}; p=${p%%#*};; esac; case "$p" in /home/luannt/application/opensource/enterprise-ai-control-layer*) qq=$E${p#/home/luannt/application/opensource/enterprise-ai-control-layer};; /home/luannt/application/chat-crm*) qq=$C${p#/home/luannt/application/chat-crm};; /home/luannt/application/opensource/audit-ai-flow-enterprise/*) qq=$D/${p#/home/luannt/application/opensource/audit-ai-flow-enterprise/};; *) qq="?$p";; esac; if [ -e "$qq" ]; then st=OK; if [ -n "$anchor" ]; then b=${anchor##*-L}; b=${b#L}; L=$(wc -l < "$qq"); [ "$b" -le "$L" ] 2>/dev/null || { st="VUOT($L dòng)"; bad=$((bad+1)); }; fi; else st=KHONG-CO; bad=$((bad+1)); fi; [ "$st" != OK ] && out="$out\n  $st $p${anchor:+#L$anchor}"; done < <(grep -oE 'file://[^) ]+' "$f" | sort -u); echo -e "=== $(basename $f): $n link, $bad lỗi$out"; done
```
Kết quả: Phụ lục B.2.

**G18: tool `kiem_tham_chieu_ma.py`**
```bash
for f in $D/*.md; do echo "=== $(basename $f) vs EAIS"; python3 -I -B $S/kiem_tham_chieu_ma.py $f $E; done
python3 -I -B $S/kiem_tham_chieu_ma.py $D/CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md $C
python3 -I -B $S/kiem_tham_chieu_ma.py $D/EAIS_100_PERCENT_FLOW_ANATOMY.md $E --in-dong | grep ' | '
```
Kết quả: Phụ lục B.1.

**G19: RRF, phán quyết câu xác nhận, giao thức decide, kiểm chứng S9**
```bash
sed -n '55,56p' $E/intelligence/rag/semantic.go; sed -n '17p' $E/core/pipeline/claim.go | cut -c1-100; sed -n '15,21p' $E/intelligence/models/decide.go | cut -c1-120
grep -rlF --include=*.go ForbidUnitWords $E/reliability $E/core | grep -v _test
```
Kết quả: `const rrfK = 60`; `verdictGap … "Đúng." / "Không."`; decide.go:19-20 "ngưỡng phải chọn trên bộ có nhãn của chính mình", `:21 const ProtocolDecide = "typed_questions"`; ForbidUnitWords ở `reliability/validation/knowledge.go`, `core/pipeline/ask.go`.

**G20: hợp đồng chatbridge; đọc DB chat**
```bash
sed -n '7,10p' $E/cmd/chatbridge/contract.go | cut -c1-120; sed -n '3,6p' $E/cmd/chatbridge/ngu_canh.go | cut -c1-120; sed -n '25p' $E/cmd/chatbridge/ngu_canh.go
grep -rn '/v1/hooks/chat-question' --include=*.go $E/cmd/chatbridge | grep -v _test | wc -l; grep -rn 'MAX_INFLIGHT' --include=*.go $E/cmd/chatbridge | grep -v _test | wc -l
```
Kết quả: vào `{"request_id","callback_url",…}`, ra `POST callback_url`; `ngu_canh.go` đọc DB chat qua `CHAT_DB_URL` (chỉ đọc), có ghi "shortcut"; `const contextSQL`; 2; 7.

**G21: các dòng EAIS mà tài liệu trích, và nguồn hướng đúng**
```bash
sed -n '35p;33p' $E/README.md | cut -c1-120; sed -n '95p;365p;401,408p' $E/docs/ROADMAP-DAY-DU.md | cut -c1-120
sed -n '355p' $E/AGENTS.md; sed -n '796p;848,849p;855p;877,878p;997,1016p' $E/AGENTS.md
sed -n '59,82p;93,100p;127p' $E/docs/study/LO-TRINH-HOC.md | cut -c1-120
sed -n '48,49p;78,84p;86,92p;98,110p;118p' $E/docs/tenants/chat-commerce/00-ROADMAP.md | cut -c1-140
```

**G22: các dòng mã mà A trích; hàm thật thay cho tên bịa**
```bash
for n in 65 115 153 155 198 269 277 283; do printf 'ingest.go:%s | ' $n; sed -n "${n}p" $E/data/ingestion/ingest.go | cut -c1-90; done
sed -n '347,355p' $E/cmd/chatbridge/answer.go | grep -n 'fallback'; sed -n '67,98p' $E/execution/reports/engine.go | grep -nE 'fnv|relockError'
sed -n '130,143p' $E/execution/reports/decide.go | grep -nE 'Stale|SeenDuplicateOf'; sed -n '44,64p' $E/platform/pgstore/pgstore.go | grep -n 'rolsuper'
grep -n 'func (a \*Ask) Handle' $E/core/pipeline/ask.go; grep -n 'Normalizer.Normalize' $E/data/ingestion/ingest.go $E/core/pipeline/ask.go | cut -d: -f2-3
grep -rln 'EAIS_PG_ADMIN_DSN' --include=*.go $E/cmd $E/platform | grep -v _test | wc -l; grep -ci 'checksum\|sha256' $E/platform/pgstore/migrate.go; ls $E/docs/adr | grep -c 0017
grep -n "current_setting('eais.tenant_id')" $E/platform/pgstore/vet.go | head -1 | cut -c1-60
```
Kết quả: các dòng `ingest.go` khớp A:L79-93. `answer.go` 351/355; FNV-64a và `relockError` ở `engine.go`; `StaleDecisionError` ở `decide.go`; `rolsuper` ở `pgstore.go:55`. `ask.go:121 func (a *Ask) Handle`. `Normalize` ở `ingest.go:311, 352` và `ask.go:145`. 2 tệp có `EAIS_PG_ADMIN_DSN`; 14 dòng checksum/sha256; ADR-0017 có; `vet.go:86`.

**G23: tệp dump và cổng của DB bản chép**
```bash
ls -la /home/luannt/application/opensource/audit-ai-flow-enterprise/local_db/uat_workgpt_ai_postgres.sql; docker port uat-workgpt-local-pg
```
Kết quả: tệp có (32.483.283 byte, `-rw-------`); `5432/tcp -> 127.0.0.1:25433`.

---

## Phụ lục B. Output tool tham chiếu

### B.1 `kiem_tham_chieu_ma.py` (G18), gốc EAIS; riêng M chạy thêm với gốc chat-crm

```
=== CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC vs EAIS
KHONG-CO-DUONG-DAN roadmap/09
KHONG-CO-DUONG-DAN EDIT/DELETE
KHONG-CO-DUONG-DAN application/
TỔNG: 5 tham chiếu, 3 lỗi
=== CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC vs chat-crm
KHONG-CO-DUONG-DAN roadmap/09
KHONG-CO-DUONG-DAN EDIT/DELETE
KHONG-CO-DUONG-DAN cmd/chatbridge
KHONG-CO-DUONG-DAN cmd/chatbridge
TỔNG: 5 tham chiếu, 4 lỗi
=== EAIS_100_PERCENT_FLOW_ANATOMY vs EAIS
KHONG-THAY engine.go:67 (AMBIG:data/normalization/engine.go,execution/reports/engine.go)
KHONG-THAY decide.go:130 (AMBIG:intelligence/models/decide.go,execution/reports/decide.go)
KHONG-THAY bridge.go:121 (AMBIG:data/ingestion/bridge.go,cmd/chatbridge/bridge.go)
KHONG-THAY bridge.go:192 (AMBIG:data/ingestion/bridge.go,cmd/chatbridge/bridge.go)
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN cache_read/write
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN if/else
KHONG-CO-DUONG-DAN 19/10/2026
KHONG-CO-DUONG-DAN nghìn/ngàn
KHONG-CO-DUONG-DAN 31/12/2024
KHONG-CO-DUONG-DAN Jev/Kev
TỔNG: 69 tham chiếu, 12 lỗi
=== EAIS_CONTROL_LAYER_INTEGRATION_PLAN vs EAIS
KHONG-THAY README.md:33 (AMBIG:README.md,examples/01-knowledge-base/README.md,examples/02-sme-minimal/README.md,docs/debug-handoff/README.md)
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN ragbot/src/ragbot/shared/number_format.py
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN ragbot/src/ragbot/shared/query_range_parser.py
KHONG-CO-DUONG-DAN S4/S5
KHONG-CO-DUONG-DAN ragbot/src/ragbot/shared/numeric_fidelity.py
KHONG-CO-DUONG-DAN workgpt_master_ragbot/src/modules/ragbot/lead/
KHONG-CO-DUONG-DAN pack/lexicon.yaml
KHONG-CO-DUONG-DAN pack/sources.yaml
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN router/
KHONG-CO-DUONG-DAN Jev/Kev
TỔNG: 53 tham chiếu, 16 lỗi
=== EAIS_STANDALONE_MASTER_WORKFLOW vs EAIS
KHONG-CO-DUONG-DAN INBOUND/OUTBOUND/ECHO
KHONG-CO-DUONG-DAN tenants/omnichannel_crm
KHONG-CO-DUONG-DAN EffectiveFrom/To
KHONG-CO-DUONG-DAN tenants/omnichannel_crm/pack/
KHONG-CO-DUONG-DAN SUM/DIFF/RATIO
KHONG-CO-DUONG-DAN tenants/workgpt_crm/pack/
KHONG-CO-DUONG-DAN tenants/workgpt_crm/pack/
TỔNG: 11 tham chiếu, 7 lỗi
=== ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS vs EAIS
KHONG-CO-DUONG-DAN if/else
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN TR1/TR2/TR3
KHONG-CO-DUONG-DAN intent/detector.go
KHONG-CO-DUONG-DAN models/decide.go
TỔNG: 6 tham chiếu, 5 lỗi
=== ENTERPRISE_AI_PLAYBOOK vs EAIS
KHONG-THAY query_range_parser.py:72
KHONG-THAY retrieval_filter.py:94
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN jaredpalmer/kev
KHONG-CO-DUONG-DAN jaredpalmer/kev
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN workgpt_master_ragbot/src/modules/ragbot/services/assist.service.ts
KHONG-CO-DUONG-DAN Chương/Phần
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN SQL/Tool
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN Jev/Kev
TỔNG: 13 tham chiếu, 13 lỗi
=== README vs EAIS
KHONG-THAY ingest_core.py:256
KHONG-THAY ingest_core.py:304
KHONG-THAY graph_assembly.py:92
KHONG-THAY retrieval_filter.py:94
KHONG-THAY retrieval_filter.py:46
KHONG-CO-DUONG-DAN jaredpalmer/kev
KHONG-CO-DUONG-DAN admin_workgpt_dev/workgpt_master_ragbot
KHONG-CO-DUONG-DAN ragbot/src/ragbot/shared/number_format.py
KHONG-CO-DUONG-DAN shared/chunking/csv_chunker.py
KHONG-CO-DUONG-DAN shared/query_range_parser.py
KHONG-CO-DUONG-DAN 09/2020
KHONG-CO-DUONG-DAN k/tr/đồng
KHONG-CO-DUONG-DAN shared/numeric_fidelity.py
KHONG-CO-DUONG-DAN shared/claim_fidelity.py
KHONG-CO-DUONG-DAN shared/chunking/vn_structural.py
KHONG-CO-DUONG-DAN Chương/Phần
KHONG-CO-DUONG-DAN 0154/0156/0158
KHONG-CO-DUONG-DAN program/EXPERT-STATE-REPORT.md
KHONG-CO-DUONG-DAN services/customer-profile.service.ts
KHONG-CO-DUONG-DAN sales-core/profile-v2.ts
KHONG-CO-DUONG-DAN services/bankfeeds.service.ts
KHONG-CO-DUONG-DAN services/portal-payment.service.ts
KHONG-CO-DUONG-DAN services/usage.service.ts
KHONG-CO-DUONG-DAN services/assist.service.ts
KHONG-CO-DUONG-DAN controllers/call-knowledge.controller.ts
KHONG-CO-DUONG-DAN services/call-qc.service.ts
KHONG-CO-DUONG-DAN spk1/spk2
KHONG-CO-DUONG-DAN services/db-advisor.service.ts
KHONG-CO-DUONG-DAN customer-flow/customer-flow.policy.ts
KHONG-CO-DUONG-DAN modules/system-workflow/services/system-workflow.service.ts
KHONG-CO-DUONG-DAN document_service/ingest_core.py
KHONG-CO-DUONG-DAN application/octet-stream
KHONG-CO-DUONG-DAN orchestration/query_graph.py
KHONG-CO-DUONG-DAN orchestration/graph_assembly.py
KHONG-CO-DUONG-DAN orchestration/retrieval_filter.py
TỔNG: 35 tham chiếu, 35 lỗi
=== STATION_BY_STATION_MASTER_BLUEPRINT vs EAIS
KHONG-CO-DUONG-DAN Held/Quarantine
KHONG-CO-DUONG-DAN .webm/.m4a
KHONG-CO-DUONG-DAN if/else
KHONG-CO-DUONG-DAN .webm/.m4a
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN 40.000đ/đôi
KHONG-CO-DUONG-DAN 50.000đ/đôi
KHONG-CO-DUONG-DAN INSERT/UPDATE
TỔNG: 9 tham chiếu, 8 lỗi
=== TENANT_DATABASE_12_CONTROL_FLOWS_SPEC vs EAIS
KHONG-CO-DUONG-DAN .webm/.m4a
TỔNG: 1 tham chiếu, 1 lỗi
=== UAT_WORKGPT_AI_DATA_DIGESTION_SPEC vs EAIS
KHONG-CO-DUONG-DAN in/end_requested
KHONG-CO-DUONG-DAN in/ended
KHONG-CO-DUONG-DAN out/cancelled_api
KHONG-CO-DUONG-DAN out/ended
KHONG-CO-DUONG-DAN Jev/Kev
TỔNG: 5 tham chiếu, 5 lỗi
=== UNIVERSAL_AI_BASE_ARCHITECTURE vs EAIS
KHONG-CO-DUONG-DAN workgpt_master_ragbot/src/modules/ragbot/lead/
KHONG-CO-DUONG-DAN ragbot/src/ragbot/shared/
KHONG-CO-DUONG-DAN Jev/Kev
KHONG-CO-DUONG-DAN Jev/Kev
TỔNG: 4 tham chiếu, 4 lỗi
```

Dòng mã A trích, in bằng `--in-dong` (trích):

```
cmd/eais/server.go:94 | func (s *server) handler() http.Handler {
platform/pgstore/pgstore.go:44 | func Open(ctx context.Context, dsn string) (*Store, error) {
execution/reports/tr3.go:28 | func (c *opctx) settle() error {
data/sourceoftruth/query.go:66 | func (c *Catalog) Query(ctx context.Context, store Store, q MetricQuery) (Result, error) {
core/pipeline/ask.go:126 | // S0 — kiểm đầu vào
core/pipeline/ask.go:506 | // S6 — thực thi
core/pipeline/ask.go:656 | // S8 — dựng câu bằng mẫu của tenant (route số liệu không gọi model)
cmd/chatbridge/ngu_canh.go:60 | func (b *bridge) enrich(ctx context.Context, in *inbound) {
```

**Phân loại lỗi tool:**
- Chữ không phải đường dẫn (dương tính giả): `TR1/TR2/TR3`, `Jev/Kev`, `if/else`, ngày tháng, `in/end_requested`, `.webm/.m4a`, `40.000đ/đôi`…
- Tên tệp trùng (AMBIG) nhưng link đi kèm trỏ đúng: A `engine.go:67`, `decide.go:130`, `bridge.go:121/192`; I `README.md:33`.
- Viết tắt của đường dẫn có thật: `roadmap/09`, `models/decide.go`, `pack/lexicon.yaml`, `pack/sources.yaml`, `router/`.
- Thuộc repo kia: `application/`, `cmd/chatbridge`.
- Đề xuất tạo mới (không phải khẳng định tồn tại): `tenants/omnichannel_crm`, `tenants/workgpt_crm`.
- Repo hệ cũ: CHƯA ĐO.
- **Lỗi thật: 1** (`intent/detector.go`, K:L155).

### B.2 Link `file://` (G17)

```
=== CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md: 14 link, 0 lỗi
=== EAIS_100_PERCENT_FLOW_ANATOMY.md: 49 link, 0 lỗi
=== EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md: 17 link, 5 lỗi      (cả 5 là ragbot/admin_workgpt_dev: CHƯA ĐO)
=== EAIS_STANDALONE_MASTER_WORKFLOW.md: 33 link, 12 lỗi
  KHONG-CO …/audit-ai-flow-enterprise/local_db/uat_workgpt_ai_postgres.sql   (tệp có ở thư mục gốc, G23: không phải lỗi)
  KHONG-CO …/enterprise-ai-control-layer/core/pack/loader.go
  KHONG-CO …/enterprise-ai-control-layer/data/ingestion/service.go
  KHONG-CO …/enterprise-ai-control-layer/data/normalization/vietnamese.go
  KHONG-CO …/enterprise-ai-control-layer/data/pgstore/migrations/001_init.sql
  KHONG-CO …/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go
  KHONG-CO …/enterprise-ai-control-layer/execution/commands/executor.go
  KHONG-CO …/enterprise-ai-control-layer/execution/reports/service.go
  KHONG-CO …/enterprise-ai-control-layer/intelligence/intent/detector.go
  KHONG-CO …/enterprise-ai-control-layer/reliability/audit/logger.go
  KHONG-CO …/enterprise-ai-control-layer/reliability/validation/validator.go
  KHONG-CO …/enterprise-ai-control-layer/security/auth/authorizer.go
=== ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md: 11 link, 7 lỗi
  KHONG-CO …/audit-ai-flow-enterprise/admin_workgpt_dev            (CHƯA ĐO)
  KHONG-CO …/audit-ai-flow-enterprise/ragbot                       (CHƯA ĐO)
  KHONG-CO …/enterprise-ai-control-layer/data/normalization/vietnamese.go
  KHONG-CO …/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go
  KHONG-CO …/enterprise-ai-control-layer/execution/commands/executor.go
  KHONG-CO …/enterprise-ai-control-layer/execution/reports/service.go
  KHONG-CO …/enterprise-ai-control-layer/reliability/validation/validator.go
=== ENTERPRISE_AI_PLAYBOOK.md: 26 link, 23 lỗi                    (cả 23 là ragbot/admin_workgpt_dev: CHƯA ĐO)
=== README.md: 18 link, 17 lỗi                                    (cả 17 là ragbot/admin_workgpt_dev: CHƯA ĐO)
=== STATION_BY_STATION_MASTER_BLUEPRINT.md: 21 link, 12 lỗi
  KHONG-CO …/audit-ai-flow-enterprise/admin_workgpt_dev            (CHƯA ĐO)
  KHONG-CO …/audit-ai-flow-enterprise/ragbot                       (CHƯA ĐO)
  KHONG-CO …/audit-ai-flow-enterprise/ragbot/app/services/qdrant_service.py   (CHƯA ĐO)
  KHONG-CO …/audit-ai-flow-enterprise/ragbot/app/services/rerank_service.py   (CHƯA ĐO)
  KHONG-CO …/enterprise-ai-control-layer/data/normalization/vietnamese.go#L1-L260
  KHONG-CO …/enterprise-ai-control-layer/data/pgstore/migrations/001_init.sql#L1-L260
  KHONG-CO …/enterprise-ai-control-layer/data/pgstore/store.go#L1-L160
  KHONG-CO …/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go#L1-L195
  KHONG-CO …/enterprise-ai-control-layer/execution/commands/executor.go#L1-L235
  KHONG-CO …/enterprise-ai-control-layer/execution/reports/service.go#L45-L215
  KHONG-CO …/enterprise-ai-control-layer/reliability/validation/validator.go#L1-L340
  KHONG-CO …/enterprise-ai-control-layer/security/auth/authorizer.go#L1-L140
=== TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md: 0 link, 0 lỗi
=== UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md: 0 link, 0 lỗi
=== UNIVERSAL_AI_BASE_ARCHITECTURE.md: 6 link, 6 lỗi              (cả 6 là ragbot/admin_workgpt_dev: CHƯA ĐO)
```

Đường dẫn EAIS bịa (tổng **24 link** ở W, K, B) quy về **12 tệp khác nhau**. Cả 12 đều có ở dòng KHONG của G02.

---

## Phụ lục C. Kiểm lại theo AC-06, AC-07

> **Bổ sung bởi phiên chính (agent đo bị ngắt cùng phiên trước khi viết phụ lục này):**
> - AC-07: `sha256sum` 11 tệp trong bản chép tài liệu khớp tệp vân tay lấy trước khi giao (`diff` rỗng). Bản chép không đổi. **ĐẠT.**
> - AC-06 (chạy lại ngẫu nhiên 5 dòng ĐÚNG): **CHƯA ĐO** (agent dừng trước bước này).
> - Kết luận báo cáo: `PARTIAL`. §0–§5 và phụ lục A, B dùng được; con số trong đó là số agent đo, phiên chính chưa chạy lại toàn bộ.
> - Sau khi soát: 14 tệp md ở `audit-ai-flow-enterprise/` đã được chủ dự án dời vào `enterprise-ai-control-layer/docs/audit/2026-11-23/` (16:25). Đường dẫn trong báo cáo trỏ về vị trí cũ.
