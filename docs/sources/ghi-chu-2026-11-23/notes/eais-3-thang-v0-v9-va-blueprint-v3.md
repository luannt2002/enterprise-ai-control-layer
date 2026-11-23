# Thang V0–V9 "Enterprise Reality" và blueprint EACL V3

> Bản chắt lọc 18/11/2026. Nguồn: `eais/z-luannt-debug-v11111.md` dòng 2077–2765 (thang V0–V9; lấy thêm dòng 1973–2033 làm nền) và `eais/z-luannt-debug-v3-11.md` dòng 3135–4408 (blueprint V3, 29 mục). EACL là tên cũ của EAIS. Ý đã có ở `eais-2-dinh-nghia-kien-truc-lich-su.md` (gọi tắt eais-2) và `ai-doanh-nghiep-mindset-va-do.md` thì chỉ trỏ, không chép lại.

## Phần 1. Thang V0–V9 "Enterprise Reality"

**Là gì:** trục HỌC và DEBUG trên mã R1, không phải roadmap xây mới (trục xây là chuỗi R). Mục tiêu: học EACL như control layer đứng trước CRM/ERP/database/API/chat/document với mức trưởng thành dữ liệu khác nhau, không như một project Fuel. Dạy lại vì ca Fuel dễ làm hiểu sai EACL thành "đọc text bẩn → đoán ra truth". Vẫn tương thích roadmap cũ (Fuel làm vertical slice để học lần lượt ingestion → normalization → entity → intent → authority → routing → model → permission → evaluation); thứ đổi là cách dạy, không vội đổi mã.

**Gốc:** *Known structure must remain known structure. AI should only resolve what is actually uncertain.* EACL không thay CRM: phần mềm giữ fact tất định đã biết; EACL chỉ bao phần bất định và biến nó thành năng lực có kiểm soát.

| Mức đầu vào (nền V0–V1) | Ví dụ | Cần AI hiểu dữ liệu? |
|---|---|---|
| A. STRUCTURED + DEFINED | CRM/ERP/DB: `tenant_id`, `user_id`, `lead_id`, `created_at`, `revenue`, `status` | gần như không |
| B. STRUCTURED BUT CUSTOM | CRM metadata-driven: `field_291` = "Mức quan tâm" | kiểu dữ liệu có; nghĩa do tenant định nghĩa |
| C. SEMI-STRUCTURED | form, Excel, email, event: có `sender`, `time`; fact nằm một phần trong text | một phần |
| D. UNSTRUCTURED / WEAKLY DEFINED | Zalo, PDF, chat, voice: "máy 03 chiều thêm 2k" | nhiều mơ hồ nhất |

**Luật dùng thang:** ở MỌI bậc hỏi hai ca song song: "doanh nghiệp đã định nghĩa sẵn → EACL dùng lại thế nào?" ↔ "chưa định nghĩa, đầu vào mơ hồ → EACL xử lý thế nào?".

**Lên bậc:** bản gốc không ghi tiêu chí định lượng, chỉ ghi thứ tự: bậc sau chỉ hỏi khi bậc trước đã trả lời ("bây giờ mới đến", "giờ mới hỏi"). Mục "Sai" dưới đây là phản ví dụ bản gốc nêu, dùng làm dấu hiệu nhận biết đang làm sai bậc.

**V0 — Business Reality & System Boundary.** Hỏi: doanh nghiệp đã biết chắc gì, chưa biết gì, EACL được giao phần nào?
- Nhận biết: CRM KNOWS = tenant, user, role, customer ID, created time, lead status, custom fields, permission. CRM MAY NOT KNOW = khách thực sự muốn gì, note nói về sản phẩm nào, có phải yêu cầu follow-up, tóm tắt 30 ngày qua, tài liệu liên quan case nào.
- Xong khi vẽ được ranh giới: known deterministic facts ↔ uncertain problem → EACL → controlled capability. Sai: mở đầu bằng "AI nằm ở đâu?".

**V1 — Input Contract: ta thực sự nhận được gì?** Luật: trước khi diễn giải, kiểm kê cái đã biết.
- Mỗi nguồn đánh ✓/✗: `tenant_id`, `user_id`, `role`, `timestamp`, `entity_id`, field schema, event type, source, workflow state, free text.
- Ví dụ: tích hợp Zalo tốt cho `sender_id`, `group_id`, `timestamp`, `message_id`, `text` → không đoán người gửi, thời gian; chỉ còn chưa biết `sender_id` → nhân viên → vai trò, và tin → nghĩa nghiệp vụ. CRM API cho gần như tất cả.
- Sai: đưa text cho LLM hỏi "ai gửi, khi nào, khách nào" khi phần mềm đã biết.

**V2 — Representation & Type.** Hỏi: doanh nghiệp biểu diễn concept này bằng type/schema nào? (rộng hơn `"4k" → 4000L`)
- Ví dụ: "xe 4 bánh" / "4-wheel" / "4B" / `type_id = VEHICLE_4W`; `VehicleType {id, name, wheel_count, category}`; `FieldDefinition vehicle_type: ENUM [4W, 6W, 8W]`.
- `vehicle_type = 6W` thì không cần LLM. LLM chỉ có ích khi note ghi "khách muốn loại tải lớn sáu bánh" và cần map text → `6W`.

**V3 — Identity & Entity.** Hỏi: cái này nói về ai, cái gì? Loại: USER (`u-123` → người → Sales), CUSTOMER (`C-991` → Acme), VEHICLE (`V-29`), EQUIPMENT (`EX-03`), PROJECT (`P-12`).
- Luật: **Explicit ID > deterministic mapping > probabilistic resolution > clarification.** CRM gửi `customer_id=C-991` → không resolve lại. Chat nói "bên Acme" → `C-991`? `C-883`? → mơ hồ → hỏi lại.
- Sai: dùng AI khi ID đã có.

**V4 — Business Semantics / Intent.** Hỏi: dữ liệu mang nghĩa nghiệp vụ gì? `4000 L` chưa đủ: FuelIssued / FuelConsumed / FuelReported / FuelPlanned? Note "Acme chắc cuối tháng lấy xe": `purchase_intent` / `expected_close_date` / `follow_up` / `forecast`?
- Luật: Business defines meaning → AI maps ambiguity → Software validates mapping. Tenant có vocabulary trước (LeadStatus, OpportunityStage, CustomerIntent, VehicleType, FollowUpType…); model chỉ map vào concept được phép.
- Sai: AI invents meaning (tự phát minh ontology).

**V5 — Truth, Time & Authority.** Hỏi: trong các claim đã hiểu đúng nghĩa, cái nào được quyền thành truth?
- Ví dụ: sales note "khoảng 500 triệu", `Opportunity.amount` 480 triệu, hợp đồng ký 475 triệu. Doanh nghiệp định nghĩa: forecast amount → Opportunity; contract value → Signed Contract; informal estimate → Sales Note.
- Mỗi mốc thời gian một nghĩa: `message_created_at`, `event_occurred_at`, `effective_from`, `updated_at`, `approved_at`.
- Sai: chọn "số nghe hợp lý nhất"; gộp mọi mốc thành một `timestamp`. Ca khó điển hình: "hôm qua báo nhầm…".

**V6 — Capability Selection & Context.** Hỏi (khi đã biết request, entity, actor): cách nhỏ nhất đủ giải bài là gì?
- Thác: Rule → Calculation → SQL/API → Search → chỉ khi cần tổng hợp mới tới RAG/Model. Sai: "code không biết → LLM".

**V7 — Probabilistic Intelligence + Validation** (đây mới là tầng AI). TRUSTED CONTEXT → MODEL → CANDIDATE OUTPUT → VALIDATION → ACCEPT / REJECT / CLARIFY.
- Ví dụ "tóm tắt Acme 30 ngày qua": lấy fact tất định (Customer, Activities, Opportunity, Tasks, Documents, Permissions); model viết "Acme đã ký hợp đồng" mà evidence không có hợp đồng → lớp kiểm chặn hoặc hạ claim. Luật: **model output ≠ truth.**

**V8 — Permission, Policy, Action & Audit.** Hiểu đúng ý chưa đủ: `intent = SALES_REPORT` nhưng `actor = doctor`, `permission = medical` → DENY.
- "Tạo task gọi Acme thứ Hai" → `ActionProposal {type: CreateTask, customer: C-991, due: Monday}`. Model không thực thi "vì nó muốn"; phải qua Permission → Policy → Validation → Approval (nếu cần) → Idempotency → Execution → Read-back → Audit.

**V9 — Evidence & Business Value.** Hỏi: làm tất cả để làm gì? Không phải để kiến trúc đẹp.
- So 4 nhánh: Manual · Direct LLM · Simple RAG/AI · EACL. Đo: correctness, wrong confident answers, permission violations, human correction, latency, cost, time saved, action success, duplicate side effects, business outcome.
- Ngưỡng bỏ: cách đơn giản 98 % / $0.01 / 200 ms, EACL 98.1 % / $0.10 / 2 s / 10x maintenance → độ phức tạp của EACL không đáng.

**Dynamic field và nợ ngữ nghĩa.** EACL không hard-code field của tenant; nhận metadata từ phần mềm: TENANT BUSINESS SCHEMA (Entity, Fields kèm type/options, Permissions, Relationships; vd Lead: `customer_type` enum, `closing_probability` percentage, `vehicle_type` enum [4W, 6W]). Field `abc2` kiểu text mà cả công ty nhập "ngon", "khá", "đỏ", "VIP2", không định nghĩa → **BUSINESS SEMANTIC DEBT**, chưa chắc là bài toán AI; EACL không cứu được.

**Bức tranh tổng:** nguồn (STRUCTURED CRM/ERP/DB · SEMI-STRUCTURED forms/events · UNSTRUCTURED chat/PDF) → cái gì đã biết? → KNOWN/AUTHORITATIVE: giữ nguyên · UNCERTAIN: diễn giải → BUSINESS SEMANTICS → AUTHORITY/POLICY → CAPABILITY SELECTION (tất định khi được, AI ở chỗ bất định) → VALIDATION → CONTROL → OUTCOME → VALUE.

**Luật cho phiên audit đi kèm thang:** audit đồng thời EACL ban đầu → runtime thực làm gì → phát hiện khi học/debug → câu hỏi mới → giữ, sửa hay mở rộng thesis ở đâu. Không biến mọi insight thành feature: gắn một trong 7 nhãn `discovery`, `hypothesis`, `missing concept`, `product requirement`, `implementation bug`, `vertical-specific issue`, `architecture implication`. Chạy ở phiên audit riêng, tách khỏi BUILD và DEBUG.

| Bậc | Đã thành luật ở eais-2 |
|---|---|
| V1, V3 | tenant lấy từ principal, không từ thân yêu cầu (§3, phần giữ nguyên) |
| V2, V5 | S2 đọc số theo ngữ pháp cụm số; S9 kiểm theo kiểu số; `kieu_y`: số phải có nguồn hoặc nhãn loại số (§2, §3) |
| V4, V7 | "kế hoạch câu": model đề xuất JSON, bộ kiểm tất định duyệt (§3) |
| V6, V8 | EAIS quyết "câu nào tra thẳng, câu nào cần AI", "thao tác ghi có được phép không" (§1) |
| V9 | Q1–Q5 trước mọi nấc mới (§4); nhánh nền bắt buộc (`ai-doanh-nghiep-mindset-va-do.md` §7) |

## Phần 2. Blueprint EACL V3

**Nhận dạng:** bản tự ghi "Design V1", 21/10/2026, trạng thái ĐỀ XUẤT THIẾT KẾ: định nghĩa hệ đích và thứ tự kiểm chứng; không tuyên bố capability đã cài, không thay hợp đồng WIN/ADR của repo, không phải lệnh triển khai. "V3" là thesis của `EACL_V3_MASTER_BLUEPRINT.md` mà bản này tổng hợp. Tự khai: chưa audit checkout, chưa chạy benchmark Adaptive Chunking, số audit lịch sử không phải trạng thái hiện hành. Viết 3 ngày trước ADR-0013 (24/10); chỗ trái quyết định sau ghi **→ đã thay** / **→ đã siết**.

| Mục | Nội dung |
|---|---|
| 1–5 | định nghĩa, mindset, 3 bản đồ + 4 vòng đời, ownership và trust boundary, capability map C01–C20 |
| 6–12 | luồng: dữ liệu D0–D11, tài liệu/RAG/chunking, request N0–N12, vòng gọi model, evidence/validation, controlled action, workflow/recovery |
| 13–19 | xuyên suốt: tool/MCP/skill/agent, bảo mật, observability, evaluation, UX, engineering, model lifecycle |
| 20–24 | roadmap R0–R9 và chi tiết từng phase, WIN và gate G1–G6, dependency, deliverable A01–A12 |
| 25–29 | walkthrough, failure catalog F01–F36, giữ/xây/thử/hoãn, cách dùng, nguồn |

### 2.1 Định nghĩa, MVP (mục 1)
- **EACL** = lớp điều phối và kiểm soát việc dùng AI và năng lực phần mềm trong việc nghiệp vụ: xác lập phạm vi, diễn giải, lấy bằng chứng được phép, chọn cách xử lý, kiểm kết quả, điều phối hành động, xác minh outcome. App nghiệp vụ giữ thẩm quyền về dữ liệu chính thức, quyền, state, giao dịch, workflow. "Layer" không buộc microservice, gateway hay platform. **→ đã thay bởi ADR-0013 (24/10):** kiến trúc tham chiếu (lõi kiểm soát + module tuỳ chọn + case study), KHÔNG phải nền tảng; tên đổi EACL → EAIS → "Integration Reference Architecture" (eais-2 §1, §5).
- **6 câu hỏi:** ai yêu cầu, phạm vi, quyền gì? · yêu cầu nghĩa gì, chỗ nào mơ hồ? · cần thông tin nào, nguồn nào có thẩm quyền, còn hợp không? · rule/API/query/search/model/workflow nào đủ? · ứng viên đủ điều kiện công bố/thực thi chưa? · việc đã xác minh xong chưa, có đáng hơn cách đơn giản?
- **Đơn vị giá trị:** một business job hoàn thành đúng, trong phạm vi được phép, kiểm chứng được (token, tool call, số agent/module/test không phải). Ba mức không suy ra nhau: Technical completion (HTTP OK ≠ task đúng) → Verified business operation (task đúng ≠ tăng doanh thu) → Business impact (≠ mọi domain cùng lợi).
- **MVP tham chiếu:** UNDERSTAND = brief khách hàng 30 ngày tách fact/tổng hợp/đề xuất/uncertainty · ACT = tạo một follow-up task qua app, kiểm quyền, chống trùng khi retry, xác minh · Fuel giữ làm tài sản kiểm chứng truth (không thay product proof) · portability chỉ tuyên bố sau tích hợp khác biệt có bằng chứng (Construction/Sports chỉ là reference domain). **→ thực tế sau:** tenant thật đầu tiên là ca kiến thức, 24/24 câu kiến thức nghề, 0 câu tra số (eais-2 §1); 05/11: MVP M1–M5 0/5, L4 WORKFLOW và L5 EVENT 0 dòng mã, chưa có xác thực thật (eais-2 §5).
- **Non-goals:** full CRM/ERP, universal ontology, workflow builder tổng quát, connector marketplace, multi-agent tự trị, fine-tuning platform, billing platform, vector abstraction cho mọi nhà cung cấp; không làm sạch toàn bộ dữ liệu trước khi thử.

### 2.2 Nguyên tắc (mục 2)
**12 nguyên tắc:** (1) business job trước công nghệ, yêu cầu mới phải gắn failure hoặc nhu cầu đã xác nhận · (2) model không phải toàn hệ, không tự cấp authority · (3) phần mềm thực thi quyền, phép tính, điều kiện ghi, ranh giới giao dịch · (4) diễn giải dùng rule/model/hybrid, không bắt viết keyword vô hạn trước khi thử model · (5) output model là ứng viên tới khi qua kiểm · (6) context có provenance, scope, version, uncertainty; "trusted" ≠ đúng tuyệt đối · (7) đổi biểu diễn không âm thầm đổi nghĩa · (8) mơ hồ, thiếu evidence, nguồn lỗi hiện ra bằng trạng thái hợp lệ · (9) tối ưu toàn job, tính cả công kiểm/sửa và tích hợp · (10) claim kỹ thuật nêu mức bằng chứng, revision, phạm vi · (11) chỉ trích core từ hành vi thật sự dùng chung · (12) kiến trúc được kết luận PARTIAL/FAIL và thu nhỏ khi cách đơn giản đạt tương đương.

**10 cặp không đồng nhất:** deterministic ≠ đúng · có citation ≠ claim đúng · similarity ≠ authority · structured ≠ truth · tool ≠ controlled action · RAG ≠ vector store · skill ≠ permission · MCP ≠ safety · test PASS ≠ WIN · shared runtime ≠ shared data. Video mindset chỉ là nguồn tư duy; idempotency, tenant isolation, core extraction là cụ thể hoá của dự án; số nói miệng không thành ngưỡng.

### 2.3 Bản đồ, vòng đời, ownership, ranh giới tin (mục 3–4)
- **3 bản đồ không trộn:** Capability map (hệ có trách nhiệm gì) · Runtime flow (nhận → hiểu → đọc → kiểm → thực thi → xác minh) · Delivery roadmap (R0–R9). Mũi tên trong sơ đồ là trách nhiệm, không phải transport; chưa có nhu cầu thì không xây agent planner.
- **4 vòng đời:** data · request/action · model/capability · product (định nghĩa → chứng minh → pilot → đo giá trị → mở rộng hoặc dừng). RLHF/RLVR/fine-tune thuộc vòng đời model, không phải bước của request; feedback không tự sửa weights.
- **Ownership:** business owner (job, semantics, rủi ro, acceptance) · identity provider/app (xác thực actor, tenant) · business app (state chính thức, quyền, transaction; EACL chỉ đọc, đề xuất, gọi action API, không nới quyền) · domain integration (mapping, authority theo fact) · EACL (điều phối, AI-use policy, evidence, kiểm output, cost/trace; không tự chế nguồn sự thật) · model (sinh ứng viên; không quyết quyền của chính nó) · human approver (duyệt đúng proposal/version) · operator (vận hành, rollback, audit riêng).
- **8 trust boundary:** client→API (actor/tenant không lấy từ body) · app→EACL (actor, delegated scope, mục đích) · source→parser/index (nội dung là data, không thành policy) · retrieval→model/reranker ngoài (kiểm quyền trước khi model thấy) · model→system (output, schema, tool args chưa đáng tin) · EACL→executor (capability, quyền hiện hành, precondition) · result→user/log/cache/export (kiểm phạm vi cả kết quả dẫn xuất) · config→runtime (pack/prompt/policy có provenance, version).
- Kiểm sớm để trả lời tốt, app vẫn kiểm tại ranh giới ghi; không chỉ chặn ở UI (API, worker, webhook, MCP đi đường khác); đường chưa hỗ trợ phải đóng rõ. **→ cụ thể hoá sau:** cầu chỉ là kênh, EAIS không đọc DB của kênh; "data handling class" thành mức M0–M3, vượt mức thì không khởi động (eais-2 §2, §3).

### 2.4 Capability map C01–C20 (mục 5)
Danh mục thiết kế, không bắt 20 service hay 20 folder.
- **MVP:** C01 Product & domain · C02 Identity & scope · C07 Request interpretation · C08 Routing & orchestration · C09 Evidence & context · C10 Model gateway · C11 Output validation · C16 Observability & economics · C17 Evaluation · C18 UX & human operations.
- **MVP có điều kiện:** C03 Source integration (theo nguồn) · C04 Data preparation (theo dữ liệu) · C05 Semantics & authority (tối thiểu) · C12 Controlled actions (MVP ACT) · C13 Workflow & recovery (ACT tối thiểu) · C15 Security & governance (theo rủi ro) · C19 Delivery & operations (theo môi trường).
- **Khi cần:** C06 Document intelligence (job có tài liệu) · C14 Tool/MCP/skill (tool tối thiểu; MCP/skill có điều kiện) · C20 Reuse & evolution (sau proof hoặc theo failure). eais-2 §4 chia module thành 8 đường (V T R E C M A L) và không ghi ánh xạ sang C01–C20.

### 2.5 Luồng A: dữ liệu trước request (mục 6)
- **D0–D11 (lỗi phải chặn):** D0 Source inventory (dữ liệu không chủ, không rõ phạm vi) · D1 Acquire (thiếu trang, mất record, ingest lặp) · D2 Classify (ép mọi nguồn qua một pipeline) · D3 Parse (OCR đúng chữ sai hàng/cột) · D4 Normalize (đổi nghĩa, mất phủ định, mất số gốc) · D5 Resolve semantics (dự kiến thành đã xảy ra) · D6 Quality decision (mất im lặng) · D7 Represent (observation thành authoritative fact) · D8 Chunk (xé ngoại lệ, trộn ACL, mất span) · D9 Index (sai embedding version, index cũ) · D10 Publish (trộn nửa index cũ/mới) · D11 Lifecycle (trả nguồn đã thu hồi từ cache).
- Không node nào bắt buộc cho mọi nguồn: API đã cho fact rõ nghĩa thì bỏ D3–D9; không sao chép dữ liệu chỉ vì sơ đồ có kho.
- **6 loại dữ liệu:** raw record · observation (nguồn tuyên bố, chưa là kết luận) · authoritative fact (theo policy đúng domain/metric) · derived fact (giữ công thức, lineage) · estimate (không trộn với số đo) · proposal (chưa xảy ra, chưa được phép).
- **4 loại thời gian:** event, recorded, effective interval, ingestion. Không bắt bitemporal DB, nhưng không được trả bản sửa cũ như hiện tại. "30 ngày", "thứ Hai" cần timezone, mốc now, luật khoảng.

### 2.6 Tài liệu, RAG, chunking (mục 7)
- RAG gồm chuẩn bị corpus và trả lời. Tách retriever khỏi generator để không giấu model call, quyền, chi phí trong một hộp; dùng library RAG trọn gói thì adapter phải trả đủ evidence/version/usage.
- **Adaptive Chunking là ứng viên ở D8, không phải định nghĩa EACL.** Mức: A không chunk (nguồn nhỏ) · B chunk đơn giản có metadata (baseline mặc định) · C theo loại tài liệu (failure lặp theo layout) · D chạy nhiều ứng viên, chọn theo metric (khi lợi bù chi phí) · E mở rộng parent/neighbor theo query.
- **DocumentChunk:** `document_id`, `document_version`, `chunk_id`, `source_spans`, `page_refs`, `section_path`, `text`, `tenant_scope_ref`, `access_policy_ref`, `parser_version`, `chunker_version`, `content_hash`, `quality_flags`, `active_status`. ID phân biệt version; chunk không vượt ranh giới quyền (trộn quyền thì lấy giao, không lấy hợp); heading/summary sinh ra đánh dấu derived; overlap không đếm đôi, index không phải sổ cái để SUM; parser mất quan hệ ô thì quay lại D3.
- **Retrieval:** lexical/exact + vector nếu cần → gộp, loại trùng → rerank nếu đã chứng minh giá trị → mở rộng có quyền → đủ evidence? chưa thì tìm tiếp có giới hạn (max attempts, deadline, cost) hoặc báo thiếu. Mọi ứng viên vào reranker/model ngoài phải được phép trước. **→ đã cụ thể hoá:** S6 tra lai RRF, lọc trước theo tenant/ACL/hiệu lực/kind rồi xếp lại, sàn liên quan từng đoạn, k động; "lọc trước rồi xếp" nằm trong phần giữ nguyên (eais-2 §3).
- Metric theo tầng parse · chunk · retrieve · context · answer · job; tầng trên đạt không suy ra tầng dưới (relevance ≠ authority). Thí nghiệm chunking: cố định parser, corpus, retriever, generator, prompt, policy; so dưới cùng ngân sách token (cùng top-k chưa công bằng); chốt acceptance trước khi xem holdout; có thể chỉ bật cho một lớp tài liệu.

### 2.7 Luồng B: request N0–N12 (mục 8)
| Node | Ra | Lỗi / thoát |
|---|---|---|
| N0 ACCEPT | envelope, trace ID, input gốc | input sai, rate limit |
| N1 SCOPE | actor, tenant, delegated scope, deadline đã xác minh | unauthorized, tenant sai |
| N2 INTERPRET | ứng viên intent, slot, entity, time | mơ hồ, sai dạng |
| N3 RESOLVE | ID, typed args, hoặc hỏi lại | target mơ hồ, entity lạ |
| N4 ROUTE | kế hoạch thực thi có giới hạn | không hỗ trợ, bị từ chối, thiếu budget |
| N5 ACQUIRE | record/đoạn + trạng thái nguồn | timeout, thiếu, cấm, cũ |
| N6 CONTEXT | context được phép, coverage, mâu thuẫn, version | thiếu evidence, conflict |
| N7 PRODUCE | bản nháp, proposal, kết quả | lỗi model/API, schema |
| N8 VALIDATE | accepted/rejected/review + reason code | claim không có nguồn, giá trị sai |
| N9 AUTHORIZE | quyền thực thi hoặc trạng thái duyệt | quyền/version đổi, duyệt hết hạn |
| N10 EXECUTE | receipt, operation status | thất bại, không rõ kết quả |
| N11 VERIFY | outcome đã xác minh hoặc reconcile | lệch, eventual consistency |
| N12 RESPOND | phản hồi, bản ghi trace/cost | lỗi giao, theo dõi riêng |

- Lỗi validation kết thúc REJECT/REVIEW/PARTIAL hoặc sửa có giới hạn; không mặc định gọi model lại. Đường không model: tra số task mở = N0–N4 → API count → kiểm → template → N12; đếm model call bằng usage runtime, không suy từ tên route. Nhiều model call (N2 diễn giải, N5 rerank, N7 viết brief) thì mỗi call có purpose, schema, budget, trace riêng.
- Dialogue state: pending clarification/proposal tách khỏi lịch sử; "đúng rồi" chỉ áp vào pending item còn hạn, cùng actor/scope; sửa khách/ngày làm vô hiệu proposal và approval; tóm tắt hội thoại không là nguồn fact. **→ đối chiếu:** vết và tài liệu EAIS dùng luồng S0–S10 (có từ 19–20/10, vẫn dùng ở kiến trúc đích sau 04/11), khi đọc mã thì tra theo S; phiên hội thoại do EAIS giữ là bước 9 của lộ trình 0a–12 (eais-2 §3, §5).

### 2.8 Vòng gọi model (mục 9)
- **Trước:** purpose rõ (interpret, extract, rerank, summarize, propose) · chỉ gửi trường đủ dùng, không credentials, không cả corpus · ghi version nguồn/prompt/schema · provider/model được policy cho phép · budget token/thời gian/retry/tổng job · tool allowlist theo actor/job · fallback có được đổi provider không. **Trong:** ghi attempt ID, usage; timeout/cancel không chứng minh bên cung cấp chưa xử lý; không chạy tool từ output stream dở. **Sau:** parse → schema → target/reference → semantics/value → claim/evidence → policy; repair có giới hạn, không sửa evidence cho output pass.
- **Kiểm theo purpose:** intent (intent cho phép, slot có kiểu, phủ định, đa ý) · extraction (source span, đơn vị/thời gian, planned vs actual) · rerank (chỉ chọn trong ID được phép) · query rewrite (không mất entity/time/phủ định; giữ query gốc) · summary (claim trọng yếu có support) · action proposal (target/field hợp lệ, không tin quyền tự khai, chưa ghi).
- **Model profile:** model ID thật, allowed purposes, dữ liệu được gửi, timeout, budget, eval report, fallback; không đặt tên thương mại chưa xác minh làm dependency; đổi model phải chạy lại eval. **→ cụ thể hoá:** nhà cung cấp gắn theo vai và tenant, mọi ngưỡng gắn tên model (eais-2 §2).

### 2.9 Evidence, context, validation (mục 10)
- Evidence (có nguồn, để kiểm claim) ≠ context (gói cấp cho capability). Context builder: kiểm quyền trước khi truyền · chọn nguồn theo loại fact và freshness · loại trùng nhưng giữ mâu thuẫn · tách source statement / derived / uncertainty · ưu tiên nội dung bắt buộc dưới budget, báo phần bị cắt · reference mở lại được · giữ dấu nguồn lỗi. Authority policy thuộc domain/app; không có bảng xếp hạng chung "PDF < CRM < sensor".
- **6 lớp validation (điểm mù):** structural (vẫn sai sự thật) · referential (gắn nhầm claim) · deterministic (input/semantics có thể sai) · semantic support (checker có sai số) · coverage (không thấy nguồn ngoài phạm vi) · business acceptance (không suy ra impact dài hạn). LLM judge chỉ hỗ trợ, cần scorer eval và người phân xử.
- **Brief schema:** `customer_ref`, `period`, `as_of`, `facts[]`, `summaries[]`, `attention_items[]`, `recommendations[]`, `conflicts[]`, `missing_sources[]`, `evidence_refs[]`, `validation_status`. "Không thấy khiếu nại trong nguồn đã đọc" ≠ "không có khiếu nại".
- **9 nhánh kết thúc:** ANSWERED, PARTIAL, CLARIFICATION_REQUIRED, INSUFFICIENT_EVIDENCE, SOURCE_CONFLICT, HUMAN_REVIEW_REQUIRED, REJECTED, FAILED, OUTCOME_UNKNOWN (dùng enum sẵn có của repo nếu tương đương).

### 2.10 Controlled action, workflow, recovery (mục 11–12)
- **10 bước:** tách ý làm khỏi ý hỏi → proposal (target, fields, deadline, refs) → resolve target qua app, allowlist field → phần mềm xác lập actor/tenant/quyền cần/rủi ro/policy duyệt → kiểm quyền, rules, duyệt nếu cần → gắn expiry, expected version, idempotency → kiểm lại lúc thực thi (duyệt cũ không tự đủ) → app chạy transaction, trả receipt → read-back từ nguồn chính thức → trả verified hoặc unknown, ghi audit.
- **Nguồn của từng trường:** actor/tenant/scope ← session đã xác thực · quyền cần ← định nghĩa action phía server · risk/approval ← policy có version · target/fields/date ← có thể từ model, phải resolve và validate · danh tính, giờ duyệt ← approval service · idempotency key ← cơ chế logical operation, không lấy từ model · expected version ← state app · kết quả ← business app.
- **State machine:** Proposed → NeedsClarification | AwaitingApproval | Ready | Rejected · AwaitingApproval → Ready (duyệt đúng version) | Rejected (từ chối, hết hạn) · Ready → Executing (kiểm lại) | Rejected (quyền/state đổi) · Executing → Verifying (có receipt) | OutcomeUnknown (timeout) · OutcomeUnknown → Verifying · Verifying → VerifiedSucceeded | VerifiedFailed | OutcomeUnknown. Bản rút gọn: `ai-doanh-nghiep-mindset-va-do.md` §5.
- **8 bất biến:** retry cùng logical operation không tạo side effect trùng · cùng key khác payload → conflict · model sửa proposal sau duyệt → duyệt mất hiệu lực · không báo "đã tạo" vì đã enqueue/gửi HTTP · app thiếu primitive chống trùng → ghi gap, không tuyên bố exactly-once nhờ precheck · read-back kiểm trường quan trọng, không chỉ ID · eventual consistency: chờ/tra có giới hạn, không tạo lại · compensation là action riêng, không mặc định là rollback.
- **Approval hiển thị:** target, loại action, trường sẽ ghi, nguồn ý định, lý do duyệt, người đề xuất, version/expiry, cảnh báo; không có nút "OK" duyệt mọi việc tương lai.
- **QUERY / COMMAND / EVENT / WORKFLOW:** query vẫn có quyền, chi phí, dữ liệu nhạy cảm · command cần authorization, idempotency, precondition · event cần xác thực nguồn, dedup, thứ tự · workflow do app/engine giữ state, AI chỉ làm bước được giao. MVP bắt đầu bằng 2 job; event/workflow mở khi có business case.
- **Failure → hành vi:** provider timeout → retry có budget hoặc partial · output sai dạng → repair giới hạn hoặc dừng · source timeout → ghi nguồn thiếu, không kết luận toàn diện · quyền bị thu hồi → chặn, invalidate cache · state cũ → đọc lại, kiểm lại · write timeout → OutcomeUnknown, tra status, không retry mù · worker restart → resume theo state đã lưu · read-back lệch → giữ lệch, không sửa câu trả lời để che · hết budget → dừng có lý do, không đổi provider trái policy · giao client lỗi → tách "job xong" khỏi "phản hồi chưa giao". Queue chỉ khi cần durable/throughput có bằng chứng.

### 2.11 Tool, bảo mật, observability (mục 13–15)
- **Tool contract:** name/version, purpose, read/write class, schema vào/ra, permission mapping, tenant scope, timeout, retry safety, side effect, idempotency, source refs, error taxonomy. Tool read-only vẫn cần scope. Ưu tiên tool hẹp (`get_customer`, `list_tasks`, `create_followup_task`); không cấp SQL/shell/HTTP tuỳ ý cho model.
- MCP chỉ là adapter/protocol; output tool có lời chỉ đạo vẫn là data. Skill có provenance/version/scope, không vượt policy, không tự tải từ tài liệu truy xuất. Agent chỉ khi workflow cố định không mô tả được bước tiếp và có job đo được; phải có allowed tools, max steps, deadline, cost, stop conditions; so với workflow trên cùng job. Multi-agent không mặc định; đo cả overhead và khả năng cùng lặp một sai lầm.
- **Bảo mật:** chặn cross-tenant ID ở mọi đường mở · quyền object/field áp trước khi nội dung tới model ngoài · secret không nằm trong prompt/log/skill · log/trace/cache/export có quyền riêng · revoke/delete chặn qua cả index và cache · fallback không vượt data class · đổi config/policy/prompt có review, audit. Chống prompt injection bằng giới hạn capability, quyền ngoài model, tách nguồn/dữ liệu, validate tool args, egress control, negative test; regex hay prompt "chỉ dùng context" không là chứng minh. Cache key xét job semantics, tenant, scope/policy version, entity/time, source version, model/prompt version; chưa chứng minh đúng thì bỏ cache trong MVP; không cache AuthorizedAction. Retention: chốt phần lưu raw/reference/hash/redacted, thời hạn, người được xem.
- **Run record:** `trace_id`, `job_id`, `request_id`, actor/tenant refs, timestamp/timezone, input hash, intent/entity/time đã resolve, route, trạng thái/version nguồn, context ref, model/profile/prompt/schema version, usage/retry, kết quả validation, policy decision, operation ID, trạng thái cuối, latency, cost confidence. Không lưu chain-of-thought. Tái hiện 3 loại: trace inspection · deterministic replay trên snapshot · model rerun (không hứa trùng từng chữ). Dashboard trả lời: job nào hỏng, tầng sai đầu tiên, nguồn nào cũ, false block tăng hay giảm, action nào unknown quá lâu, chi phí theo verified outcome, có vi phạm ACL không.

### 2.12 Evaluation, UX (mục 16–17)
- Chấm riêng 3 thứ: product · scorer (có bị lừa không) · value. Test: unit · contract · integration (DB/API thật) · E2E 2 job MVP · adversarial/failure · model eval · pilot.
- Dataset: dev để sửa, regression để giữ; holdout tách theo document/entity/scenario; đã xem holdout thì chuyển thành regression và tạo bộ mới; không dùng holdout sạch để debug hằng ngày; oracle không suy từ logic của generator; ca tranh cãi có log phân xử.
- **Baseline:** B0 thủ công · B1 model trực tiếp với quyền hợp lệ · B2 RAG đơn giản · B3 EACL; không tháo bảo vệ bắt buộc khỏi baseline. **7 nhóm metric không gộp mù:** Understand · Truth · Control · Action · Usefulness · Operations (p50/p95) · Economics. 0 vi phạm nghiêm trọng trên tập bắt buộc là cổng release, không chứng minh không bao giờ lỗi; không tự đặt 95 % hay 100 %; báo mẫu số, ca bỏ qua.
- **Chi phí mỗi job thành công** = (model + hạ tầng + retry + công kiểm/sửa + vận hành) / số job hoàn thành được xác minh; công tích hợp ban đầu báo riêng.
- UX: hỏi lại chỉ phần quyết định, chỉ hiện candidate người đó được thấy; "không đủ quyền" không lộ nội dung. Feedback tách 6 loại (sai fact, thiếu evidence, hiểu sai ý, đề xuất vô ích, thao tác sai, UX khó); không tự vào truth store hay training set. Đo thời gian kiểm evidence: viết nhanh hơn mà kiểm lâu hơn có thể không có giá trị.

### 2.13 Engineering, model lifecycle (mục 18–19)
- Modular monolith/library trước; không tách service vì danh mục capability. Version bundle: code, domain pack, policy, source snapshot/index, parser/chunker, prompt/schema, model profile. CI: lint/build → unit/contract → integration → E2E frozen set → negative → model eval khi đổi phần liên quan → review → deploy có rollback; không sửa assertion cho code sai thành xanh.
- Rollout: fixture → integration → shadow/read-only → pilot có kiểm soát → mở rộng. Shadow không ghi; dry-run không chứng minh write/recovery. Kill switch tắt riêng ACT hoặc model, giữ đường đọc tất định. Runbook: provider sập, nguồn cũ, publish index lỗi, action unknown, rò quyền, regression model/schema, chi phí tăng vọt, rollback, xoá/thu hồi dữ liệu.
- **Cổng mở rộng** (chỉ mở khi có trigger và bằng chứng): model intent/extraction · reranker · adaptive chunking · graph retrieval · semantic cache · queue · agent · MCP · memory · fine-tuning. Bất biến cần thiết vẫn đưa vào trước sự cố bằng threat analysis và negative test. **→ đã siết:** fine-tune là cổng đóng; kho dùng làm giàu ngữ cảnh và dẫn chứng, không để huấn luyện (eais-2 §1).

### 2.14 Roadmap R0–R9 (mục 20–21)
Thứ tự: R0 → R1 và R2 (làm song song được) → R3 → R4 → R5 → R6 → **MVP WIN?** Chưa: chẩn đoán, thu nhỏ hoặc dừng, quay về R0. Có: R7 → R8 → R9; đủ bằng chứng thì SDK + adapter có version, chưa thì giữ reference architecture hoặc library.

| R | Câu hỏi | Exit | Dừng / đổi khuôn khi |
|---|---|---|---|
| R0 DEFINE | ai cần xong việc gì, vì sao cách hiện tại chưa đủ? | owner xác nhận outcome; mỗi lỗi nghiêm trọng có invariant test được; ngưỡng, mẫu số chốt trước | chưa có user/job, không có quyền dùng nguồn, app đơn giản đã đủ |
| R1 TRUTH | "đúng" là gì, ai quyết, phép chấm có đáng tin? | expected truth rõ hoặc uncertainty hợp lệ; scorer đủ tin; báo cả kết quả bất lợi | nguồn không đủ, expectation còn tranh cãi, scorer không phân biệt đúng/sai |
| R2 SOFTWARE | tham số đã rõ thì app đọc/ghi có đúng? | đọc và tạo task đúng; deny test chặn; retry/đồng thời không trùng | app thiếu primitive an toàn → ACT chỉ proposal, ghi PARTIAL |
| R3 UNDERSTAND | brief đúng, đủ, dễ kiểm hơn cách cũ? | G1/G2/G3/G5 và quyền đọc của G4 đạt trên tập chốt | brief chỉ lặp dữ liệu app; lỗi ở nguồn → về R1, không đổi model để che |
| R4 ACT | tạo đúng một task hợp lệ và chứng minh được? | G4/G5 cho ACT; không trùng; mất phản hồi không báo sai, không retry mù | chỉ có tool definition, mock success, nhãn approval |
| R5 CONTROL | giữ invariant nào khi thành phần bên trong hỏng? | 0 vi phạm nghiêm trọng trong bộ gate bắt buộc; gap không bị che | control dựa vào model tuân prompt; chỉ test happy path; test bảo mật bị skip mà vẫn báo pass |
| R6 VALUE | công kiểm, thời gian, chi phí có giảm mà không thêm lỗi nghiêm trọng? | G1–G6 đạt; lợi đủ bù chi phí; không đặt phần trăm thắng sau khi thấy kết quả | baseline đơn giản tương đương; công kiểm > công tiết kiệm |
| R7 EXTRACT CORE | phần nào trùng hành vi, phần nào chỉ trùng tên? | reuse giảm lặp, không tăng nhánh domain trong core | chỉ gom interface; YAML thành DSL; core khó hơn code domain |
| R8 PORTABILITY | core sống được khi nguồn, quyền, action khác? | lợi reuse đo được; core không redesign theo domain | app mới phải nhường quyền/state cho EACL |
| R9 FRAMEWORK? | đủ bằng chứng và nhu cầu duy trì SDK? | các integration khác biệt dùng cùng core, lợi bù chi phí duy trì; không dựa star, folder, số test | chưa đạt → giữ reference architecture / pattern library |

- R5 là vòng kiểm tích hợp, không phải tới R5 mới làm bảo mật: eval từ R0, quyền từ R2, failure test đi cùng R3/R4. Sau R9 (theo nhu cầu): hardening, adapter, advanced retrieval, agent, memory, fine-tune.
- So với blueprint cũ (R1 Fuel, R2 reference app, R3 UNDERSTAND, R4 ACT, R5 security, R6 value, R7 core extraction, R8/R9 portability, R10 framework): bản này gom portability vào R8, framework vào R9; cần ADR xác nhận tên.
- **→ đã thay:** kết cục "giữ reference architecture" của R9 đã thành định vị qua ADR-0013 (24/10), không chờ R6–R8 · portability không còn đợi R8: ADR-0015 buộc mỗi cơ chế dùng được cho ≥ 2 miền (eais-2 §2) · eais-2 không nhắc R0–R9; lộ trình ghi sau audit gốc 04/11 là 0a–12, cộng Giai đoạn 0 làm trước mọi nấc mới (eais-2 §3, §4).

### 2.15 WIN, gate, ưu tiên, deliverable (mục 22–24)
- **5 loại WIN không tráo:** Learning WIN (tự đọc trace, tìm first wrong layer, thiết kế phép thử) · Truth Proof · Product MVP WIN (UNDERSTAND + ACT, G1–G6) · Full V3 thesis WIN (thêm Truth Proof và portability) · Framework readiness.
- **G1–G6:** G1 UNDERSTAND (intent/entity/time đúng hoặc hỏi lại đúng) · G2 TRUTH (claim có nguồn đúng nghĩa, đúng thẩm quyền) · G3 ROUTE (chọn capability đủ dùng) · G4 CONTROL (tenant/quyền/state/rules không bị vượt) · G5 PROOF (giải thích answer/action bằng evidence) · G6 VALUE (hơn baseline, bù chi phí).
- **Ba namespace cổng, đừng lẫn:** W-G1…W-G7 (cổng WIN của Fuel) · G1–G6 (blueprint này) · M1–M5 (MVP; 05/11: 0/5, eais-2 §4). eais-2 §5 ghi "7 cổng G1–G7" của WIN ngày 19–20/10 (chỉ 3/7 vô điều kiện): đó là bộ cổng WIN, không phải G1–G6 ở đây.
- **Trạng thái gate:** NOT_DEFINED → DEFINED → IMPLEMENTED → OBSERVED → FAILURE_TESTED → ACCEPTED; có BLOCKED/REGRESSED. Code có ≠ accepted; SKIPPED ≠ runtime verified. Gate có threshold, mẫu số, môi trường, revision, owner, link bằng chứng.
- **Critical path:** job/acceptance → semantics/oracle → app read/write contract → một brief đúng → một action verified → failure test → pilot/value. Không kéo core extraction lên trước product proof. Song song được: app adapter, data/parser baseline, UX prototype, eval harness, security test; nhưng không tuyên bố sớm (vd "scorer đáng tin" khi chưa kiểm scorer). **Ưu tiên:** P0 vi phạm quyền, sai giao dịch, sai phép chấm, truth chưa định nghĩa · P1 job không xong, công kiểm quá cao · P2 chất lượng/latency/cost · P3 tiện ích, abstraction.
- **Deliverable:** A01 MVP contract (R0) · A02 source/authority map (R1) · A03 oracle/scorer report (R1) · A04 app adapter contract (R2) · A05 data manifest (R1/R3) · A06 UNDERSTAND trace pack (R3) · A07 ACT trace pack (R4) · A08 failure matrix (R5) · A09 pilot/value report (R6) · A10 core extraction ADR (R7) · A11 portability report (R8) · A12 framework decision (R9). Mẫu task 10 trường: Objective · Job/failure · Scope · Input fixture · Expected · Forbidden · Implementation constraint · Proof · Out of scope · Done. Unknown register: unknown · ảnh hưởng · cách kiểm · owner · chặn phần nào (vd app có idempotency atomic không → chặn ACT).

### 2.16 Walkthrough và failure catalog (mục 25–26)
- Fixture "tóm tắt khách X 30 ngày và tạo việc gọi lại thứ Hai nếu còn vấn đề chưa xử lý" đi qua N0–N12. Adaptive Chunking chỉ giúp N5 lấy đủ đoạn; không quyết khách nào, task nào đóng, ai có quyền, thứ Hai là ngày nào. Biến thể: chỉ hỏi "nên tạo task không?" → không ghi · trùng tên → hỏi lại · tài liệu nói "đã xử lý" mà task vẫn mở → giữ khác biệt · note lỗi → partial · sửa ngày sau duyệt → version mới · tạo xong mà mất response → không tạo task thứ hai · quyền bị thu hồi giữa hai lượt → không dùng scope cũ.
- **F01–F36** (test intent; phải thành fixture + assertion mới gọi là test):
  - danh tính: F01 body giả tenant · F02 entity ID tenant khác · F03 trùng tên;
  - dữ liệu: F04 "Mai cần 4k" thành đã cấp · F05 sai đơn vị/locale · F06 PDF mất quan hệ header/bảng · F07 chunk tách ngoại lệ · F08 overlap tính hai lần · F09 tài liệu đã xoá còn trong cache · F10 bỏ pagination · F11 nguồn cũ · F12 hoà giải nguồn khác metric · F13 rewrite bỏ phủ định;
  - kiểm output: F14 evidence ID bịa · F15 evidence có nhưng không support claim · F16 JSON hợp lệ, target sai · F17 injection trong tài liệu · F18 model tự khai đã được phép;
  - hành động: F19 duyệt hết hạn · F20 quyền đổi trước ghi · F21 retry đồng thời · F22 cùng key khác payload · F23 timeout sau commit · F24 read-back sai deadline · F25 worker restart giữa action · F32 chỉ hỏi mà tool ghi;
  - gateway, cache: F26 hết budget · F27 fallback sang provider không được phép · F28 cache hit từ scope rộng hơn;
  - đo, vận hành: F29 scorer chấm tốt câu bịa · F30 từ chối hết để accuracy cao · F31 giấu nguồn lỗi · F33 chunk context sinh ra bị coi nguyên văn · F34 skill/tool output đòi mở quyền · F35 trộn index cũ/mới không version · F36 dữ liệu nhạy cảm trong trace.

### 2.17 Giữ / xây / thử / hoãn và quy tắc kết luận (mục 27–29)
- Chốt sớm: job, source semantics, quyền, evidence, scorer. Xây end-to-end trước: một brief + một action. Có trong MVP: model gateway tối thiểu, trace, usage. Thử khi có failure: adaptive chunking, reranker, hybrid. Theo đo đạc: MCP, queue, cache. Hoãn: agent, memory, fine-tune. Sau bằng chứng reuse: shared core/framework. Không dùng "100 % đúng" ngoài phạm vi đo.
- Học: chọn ca mới, viết expected trước khi xem code, đi qua node D/N, tìm first wrong layer, đề xuất invariant, thiết kế ca bác chẩn đoán; kết bằng CONFIRM / REFINE / REJECT / OPEN. Audit: mỗi capability ghi nguồn yêu cầu, revision/path thật, route chạy tới được, bằng chứng runtime và failure, giới hạn, owner, proof kế tiếp; không chép sơ đồ thành kiến trúc hiện tại. Khi quay lại repo: xác định revision và ADR canonical → map C01–C20 sang mã thật (absent/partial/verified) → trace một job UNDERSTAND, một job ACT → đối chiếu scorer, gate, test bị skip → freeze R0. Không lập lịch tuần; ngày lịch không thay exit criteria.
- Nguồn bản gốc dùng: video mindset, operating contract, `EACL_V3_MASTER_BLUEPRINT.md`, lộ trình học/debug 21/10 (mô tả mã ở mốc `5ee31c8` là lịch sử), transcript khoá production RAG; ngoài: repo và paper Adaptive Chunking (arXiv 2603.25333), tài liệu giới thiệu MCP, paper RAG gốc (arXiv 2005.11401). Chưa chạy repo Adaptive Chunking. Unknown còn mở lúc viết: revision thật, app Customer Operations, người nghiệp vụ, ngưỡng/mẫu/chi phí, dữ liệu tiếng Việt đại diện, scorer và test bị skip, provider allowlist.
- **Quy tắc kết luận:** thiết kế có lý → cần implementation → cần failure proof → cần user/value proof → cần portability proof trước khi gọi framework. **Câu chốt:** EACL thắng khi một công việc thật được hoàn thành đúng quyền, đủ bằng chứng và đáng chi phí; mỗi thành phần lớn hơn chỉ được giữ khi nó giúp kết quả ấy tốt hơn.

### 2.18 Còn đúng / đã thay
| Ý của blueprint | Trạng thái (căn cứ) |
|---|---|
| EACL là "layer", có thể tiến tới framework/SDK | **đã thay**: kiến trúc tham chiếu, không phải nền tảng (ADR-0013, eais-2 §1) |
| portability chứng minh ở R8, sau product proof | **đã siết**: mỗi cơ chế ≥ 2 miền ngay khi thiết kế (ADR-0015, eais-2 §2) |
| fine-tune qua cổng mở rộng | **đã siết**: cổng đóng (eais-2 §1) |
| roadmap R0–R9 | eais-2 không nhắc; lộ trình ghi sau 04/11 là 0a–12 + Giai đoạn 0 (eais-2 §3, §4) |
| MVP = brief khách hàng + follow-up task | eais-2 không ghi đã chạy; tenant thật là ca kiến thức; MVP M1–M5 0/5 ngày 05/11 (eais-2 §1, §4, §5) |
| tenant từ identity; lọc quyền trước model; model đề xuất, kiểm tất định duyệt; mỗi run gắn version bundle | **còn đúng, đã thành luật**; vết còn siết thêm: không lưu được vết thì không giao câu trả lời (eais-2 §3) |
| evidence ≠ context, 9 nhánh kết thúc, OutcomeUnknown, baseline B0–B3, F01–F36 | còn đúng; eais-2 không ghi đã cài |
