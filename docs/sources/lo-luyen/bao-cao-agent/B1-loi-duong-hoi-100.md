# B1 — Lõi đường hỏi: sổ cái đọc trọn 100% (32 tệp, 8.912 dòng ở main) + phần chưa commit ở w-prov

Nguồn: main `/home/luannt/application/opensource/enterprise-ai-control-layer` (f24c0e9), trích `pkg/tep.go:N`.
Bản chạy cho khách = main + phần chưa commit ở `/home/luannt/application/opensource/eais-wt/w-prov`, trích `[w-prov] pkg/tep.go:N`.
Ghi chú: `[ĐỌC]` = thấy trong mã; `[SUY RA]` = suy luận từ mã/tên test, CHƯA chạy; mọi số do lệnh `wc`/`grep`/`git diff` vừa chạy.
Không chạy test/build nào (luật chỉ-đọc), nên mọi chỗ "test X đỏ" là dự đoán từ đọc nội dung test, không phải kết quả chạy.

---

## 1. Bảng phủ

Tệp main: đọc từ dòng đầu tới dòng cuối bằng tool Read. Tệp w-prov SỬA: đọc bản main trọn + đọc `git diff HEAD` của w-prov (không Read lại cả tệp w-prov). Tệp w-prov MỚI không-test: đọc trọn bằng Read.

| tệp | dòng main (wc -l) | đọc trọn? | w-prov |
|---|---|---|---|
| core/contracts/contracts.go | 569 | có | sửa (+10: `Claim.Kind`, `ClaimEvidence/ClaimExpert`) — w-prov 579 dòng |
| core/contracts/fault.go | 116 | có | không đổi |
| core/contracts/tenantctx.go | 59 | có | sửa (+23: `WholeTables/TableSlots/AdjacentChunks/Answer` trong `KnowledgeQuery`; `Tables/Added/Floored/Query` trong `RetrievalReport`) — 82 dòng |
| core/contracts/why_text.go | 40 | có | không đổi |
| core/decimal/decimal.go | 101 | có | không đổi |
| core/pipeline/ask.go | 1847 | có | sửa (+138 dòng đổi: `contextK`, chế độ `answer_mode`, `conversationKey`) — 1957 dòng |
| core/pipeline/chu_de.go | 134 | có | sửa (`docLabels`, `refRegexps`, `sectionRefs(in, docs)`) — 150 dòng |
| core/pipeline/claim.go | 524 | có | không đổi |
| core/pipeline/du_phong_s4.go | 111 | có | sửa (`KnowledgeProbeFor`, `transientThirdParty`, vết "bỏ dò") — 154 dòng |
| core/pipeline/hoi_thoai.go | 325 | có | sửa (7 dòng: `transientThirdParty`, bỏ điều kiện `MinCover > 0`) — 326 dòng |
| core/pipeline/scope_redact.go | 207 | có | không đổi |
| core/pipeline/why.go | 746 | có (đọc trọn, đọc đủ 746 dòng; đợt trước chỉ chữ ký) | sửa (+27: `Tables/Added/Floored` vào `noteExecute`, `noteNumberKinds`) — 773 dòng |
| core/policy/policy.go | 102 | có | không đổi |
| core/tenant/meta/meta.go | 99 | có | sửa (+133: `KnowledgeK, WholeTables, TableSlots, AdjacentChunks, ReferencePrefixes, RerankThresholds, NumberKinds, AnswerMode, AnswerPrompt, readPrompt`) — 232 dòng |
| core/tenant/pack.go | 454 | có | sửa (+29: `knowledge_fallback_min_cover`, `expertTemplates`) — 483 dòng |
| intelligence/models/caller.go | 114 | có | sửa (`rejected()`: 402/403 → third_party) — 125 dòng |
| intelligence/models/chat.go | 137 | có | sửa (`GatewayProvider`, `MaxTokens` 4096, `systemFor`, nhánh `Expert`) — 145 dòng |
| intelligence/models/decide.go | 112 | có | không đổi |
| intelligence/models/embed.go | 218 | có | sửa (+129: `FieldNames`, `keyRing`, `renamed`, rerank đọc `data[]`) — 319 dòng |
| intelligence/models/messages.go | 550 | có | sửa (`systemFor`, Client.Timeout 60→600 s, `rejected`) — 558 dòng |
| intelligence/models/models.go | 119 | có | sửa (`Request.Expert`, `Request.Role`) — 124 dòng |
| intelligence/models/rewrite.go | 92 | có | sửa (chỉ truyền `GatewayProvider`) — 92 dòng |
| observability/traces/decision.go | 189 | có | không đổi |
| observability/traces/record.go | 158 | có | không đổi |
| observability/traces/render.go | 115 | có | không đổi |
| observability/traces/sanitize.go | 318 | có | không đổi |
| observability/traces/step.go | 509 | có | không đổi |
| observability/traces/trace.go | 94 | có | không đổi |
| reliability/validation/binding.go | 146 | có | không đổi |
| reliability/validation/knowledge.go | 348 | có | sửa (+3: `Bound` bỏ qua ý `kien_thuc_nghe`) — 351 dòng |
| reliability/validation/numeric.go | 166 | có | sửa (+20: `fidelity` thân chung với `typed`) — 182 dòng |
| reliability/validation/subject.go | 93 | có | không đổi |
| **MỚI ở w-prov** core/pipeline/che_do.go | — | có (Read trọn) | 56 dòng |
| **MỚI** core/pipeline/evidence.go | — | có | 37 dòng |
| **MỚI** core/pipeline/tham_khao.go | — | có | 37 dòng |
| **MỚI** intelligence/models/che_do.go | — | có | 67 dòng |
| **MỚI** reliability/validation/kinds.go | — | có | 616 dòng |
| **MỚI** reliability/validation/y_co_kieu.go | — | có | 222 dòng |

Tổng main: 8.912 dòng (`xargs wc -l`, khớp đề bài). `core/pipeline/che_do_test.go` (367 dòng, tệp test mới) cũng đọc trọn vì nó là đặc tả hành vi của `answer_mode`; các test khác chỉ lướt tên.

---

## 2. Sổ cái từng tệp

### core/contracts
- **contracts.go** — kiểu dùng chung, không import package EAIS nào (`contracts.go:3-6`). Vào chính: `Principal` (`:32`), `Value/Span/NormalizedInput` (S2), `EntityRef/Resolution` (S3), `Intent/RoutePlan/RouteCheck/Narrowing` (S4–S5), `Outcome` 8 giá trị (`:325-334`), `Evidence/ContextPackage/Conflict` (S7), `Claim/Draft/Verdict` (S8–S9), `AskRequest/AskResponse` (`:538-569`). Ai gọi: mọi package (import khắp nơi — không đếm). Bẫy: `NeedsModel()` (`:236-243`) chỉ để vết đọc (grep: dùng duy nhất ở `observability/traces/step.go:299,383,397`); luật "route không cần model thì không gọi model" được ép bằng CẤU TRÚC `switch plan.Route` ở `ask.go:251-322`, không bằng hàm này [ĐỌC]. `Number` là chuỗi thập phân chuẩn, không float (`:72-74`). [w-prov] `contracts.go:480-491`: `Claim.Kind` + hai hằng `bang_chung`/`kien_thuc_nghe`.
- **fault.go** — nhãn lỗi "do ai": `FaultInput/Policy/Data/Code` (`:13-18`), `ThirdParty(provider,kind)`, `Infra(c)`, `Label` (giữ nhãn gần nhất, `:59-67`), `Retryable` (`:85-96`), `HTTPStatus` (`:100-116`). Ai gọi (grep): `cmd/eais/server.go:253,288,332,525,570`, `execution/commands/command.go:126`; `IsThirdParty` dùng ở `ask.go`/`hoi_thoai.go`/`du_phong_s4.go`. Bất biến: lỗi chưa gắn nhãn = lỗi mã (500) (`:99-100`). Kind lạ như `http_401` không nằm trong `transient` nên không `Retryable` nhưng vẫn là 502 (`:111-112`).
- **tenantctx.go** — `WithTenant/TenantFrom` (`:15-24`; RLS đọc tenant từ ctx, không từ thân yêu cầu), `KnowledgeQuery` (ngày hỏi, `InScope`, `Topic`, `Report`) và `RetrievalReport` (vết truy xuất). Bất biến: `TenantFrom` coi tenant rỗng là không có (`:23`). [w-prov] `tenantctx.go:37-48,60-70`: bốn cờ/trường mới cho "ngữ cảnh trả lời" (cả bảng, bảng thêm, đoạn kề, sàn từng đoạn) và bốn trường vết.
- **why_text.go** — `Quote` (`:24-31`) là CỔNG DUY NHẤT để chữ người hỏi vào dòng giải thích: bao “…”, gộp khoảng trắng, đổi “ ” sẵn có thành nháy thường, cắt 120 rune. `Brief` (`:35-40`). Ai gọi (grep): `intelligence/intent/intent.go`, `intelligence/rag/rag.go`, `reliability/validation/subject.go`, `core/pipeline/{hoi_thoai,ask,why}.go`. Cố ý KHÔNG thoát nháy bằng `%q` (`:21-23`) vì thoát `\"` làm hỏng mẫu che bí mật.

### core/decimal
- **decimal.go** — số thập phân chuỗi trên `big.Rat`: `Parse/Format/Canonical/Equal/Add/Sub/Mul/Quo/Cmp/Within`. Ai gọi (grep): `reliability/validation/{binding,numeric,kinds}.go`, `core/pipeline/{ask,claim}.go`, `data/normalization/decimal.go`, `data/sourceoftruth/{catalog,query}.go`, `data/ingestion/ingest.go`, `execution/commands`, `execution/reports`. Bẫy: `Format` làm tròn 6 chữ số (`:24-31`) — số không hữu hạn (1/3) mất chính xác âm thầm; `Quo` chặn chia 0 (`:74-80`); `Within` tính `|a-b| ≤ tol` bằng chuỗi bỏ dấu "-" (`:93-101`).

### core/pipeline
- **ask.go** — luồng hỏi S0–S10 (xem §3). Vào chính: `Ask.Handle` (`:112`), `Ask.Replay` (`:464`), `answerMetric` (`:483`), `answerKnowledge` (`:682`), `answerParts` (`:883`), `sameLead` (`:943`), `claimNumbers/joinClaims/qualifierHolds` (câu xác nhận), `fragment` (`:1836`, thay biến một lượt bằng `strings.Replacer`). Ai gọi (grep): `cmd/eais/server.go:274` (Handle), `tenants/construction/win/{winrun,g7run,d5probe}`. Bẫy: `Handle` trả `Outcome{}` rỗng khi lỗi (không có Decision, `:119,142,180,204`), nên lượt lỗi chỉ có `NewErrorRecord`; `noWhy/beforeDecision/afterDecision` là móc test nằm trong struct sản xuất (`:87-96`). [w-prov] `ask.go:41-50` (`contextK`), `:138` (`conversationKey`), `:719-745` (cổng `expert`), `:754-757` (`WholeTables`+`Answer`+`contextK`), `:844` (`Expert/Role` vào `models.Request`), `:865-880` (bản nháp có kiểu), `:910-918` (S9 có kiểu), `:946-958` (chỉ trích ý `bang_chung`, nhánh `!doc`).
- **chu_de.go** — `knowledgePart` (tách vế tri thức của HYBRID), `KnowledgeTopic` (xoá span số/ngày/mã khỏi chủ đề truy xuất), `expandAbbr` (mở viết tắt pack trước truy xuất), `sectionRefs` ("Điều 11" là tên chỗ, không phải lượng — che trước khi kiểm số). Ai gọi: `ask.go`. Bẫy: `sectionRefs` cố ý chặn oan "Điều 11 quy định…" khi đoạn không mang số 11 (`:108-111`). [w-prov] `docLabels` ("bảng/hình/biểu đồ/sơ đồ") chỉ khi pack bật `number_kinds`; số hiệu nhiều cấp ("3.3") sau nhãn bảng/hình vẫn là tên dù có chữ theo sau.
- **claim.go** — CỔNG PHÁN QUYẾT câu xác nhận (ADR-0009): `verdictGap` (`:27-197`) trả "" khi được nói "Đúng/Không", ngược lại trả chiều chưa giải (`metric, period, accent, marker, subject, value, source, residual`). Cổng ĐÓNG khi thiếu: mọi chữ không giải thích được ⇒ mất phán quyết, không bao giờ đổi chiều phán quyết (`:19-20`). Ai gọi: `ask.go:615`. Bẫy: `claimSeparators` (`:201`) liệt kê dấu coi là trắng; chữ ngoài danh sách = `residual`.
- **du_phong_s4.go** — `KnowledgeProbe.Fallback` (dò chỉ mục khi luật S4 không nhận ra ý định; không gọi model nếu chỉ mục chỉ dùng từ khoá), `asksQuantity`, `fallbackIntent`. Ai gọi: `ask.go:152`; dựng ở `cmd/eais/app.go:302` (main) / `:334` (w-prov, qua `KnowledgeProbeFor`). Bẫy: main nuốt MỌI lỗi bên thứ ba thành "giữ kết quả luật" (`:98-101`). [w-prov] `:37-50` `KnowledgeProbeFor` + `transientThirdParty`; `:103-150` ghi vết lý do "bỏ dò" (câu thiếu capability / câu hỏi lượng / nghĩa chưa hỗ trợ / chỉ mục trả 0 đoạn).
- **hoi_thoai.go** — lớp VIẾT LẠI câu hỏi bằng model (tuỳ chọn) + `MemoryHistory` (tenant+người hỏi+hội thoại, tối đa 10.000 hội thoại, `:237,265-300`). `rewrite` (`:69-175`) gọi model TỐI ĐA 1 lần/lượt; `checkRewrite` (`:197-234`) chặn câu viết lại mang chữ số ngoài 0–9 hoặc dãy số không có trong câu gốc/lịch sử. Ai gọi: `ask.go:170`. Bẫy: rào chữ số chỉ so dãy chữ số; số viết chữ ("mười ngày") lọt (`:196` nhắc "shortcut"). [w-prov] `:108` và `:142` dùng `transientThirdParty`; `:136` bỏ điều kiện `kp.MinCover > 0` (cổng "không đoạn nào qua ngưỡng" luôn chạy).
- **scope_redact.go** — `scopeRedactor` che khoá/mã/tên thực thể NGOÀI phạm vi của người hỏi ở một chỗ cho mọi dòng vết (`:32-68`), `finalWhy` che TRƯỚC rồi mới `Compact` (`:96-98`). Không tra được tổ tiên ⇒ che (đóng mặc định). Ai gọi: `ask.go:325,349,362`. Giới hạn đã tự khai (`:27-31`): còn lộ SỐ ứng viên ngoài phạm vi, bản ghi cũ không được che lại.
- **why.go** — dựng phần GIẢI THÍCH của vết từ chính chỗ quyết định (xem §3.2 để biết nó ghi gì ở bước nào). Gồm `explainNormalize/Resolve/Intent/Route` (S2–S5), `noteMetricContext` (S7 số liệu), `noteRetrieved/noteExecute/noteCited` (S6–S7 tri thức), `noteGate` (S9 cổng phán quyết, `gapMeaning` `:422`), `noteDraft/noteRejected/noteDelivered/draftLedger` (S8/S9/S10 dấu vân tay), `noteExit/noteQuantityExit/noteNoEvidence/noteHybridSkipped`. Bất biến: chỉ ĐỌC và định dạng, không đổi quyết định (`why.go:22-24`) — khoá bởi `TestVetKhongDoiQuyetDinh`. Bẫy: bản nháp bị S9 loại KHÔNG in chữ (`:600-605`, V8AS-06); `textDigest` chạy `traces.Sanitize` (regex) 5 lần/bản nháp (`:497-500`, nợ chi phí đã tự khai, chưa đo cả `Handle`). [w-prov] `:398-413,668-680` (dòng Tables/Added/Floored, `noteNumberKinds`).
- **[w-prov] che_do.go** — `typedBody` ghép bản nháp có kiểu bằng khuôn pack (`knowledge_expert`/`knowledge_expert_only`), `noteTyped` ghi vết (không in chữ ý). Ai gọi: `[w-prov] ask.go:874` (`typedBody`), `:875` (`noteTyped`). Ý kiểu lạ vào phần "kiến thức nghề" rồi bị S9 chặn cả câu (`che_do.go:13-15`).
- **[w-prov] evidence.go** — `Ask.Evidence`: chỉ S2 + S6 cho bên gọi tự dựng ngữ cảnh (không S4/S8/S9). Ai gọi: `[w-prov] cmd/eais/server.go:311`. KHÁC `answerKnowledge`: đặt thêm `TableSlots` và `AdjacentChunks` (`evidence.go:32-33`), còn `answerKnowledge` chỉ đặt `WholeTables`+`Answer` (`[w-prov] ask.go:754-756`) — xem §6.
- **[w-prov] tham_khao.go** — gắn nhãn tên nguồn "TÀI LIỆU THAM KHẢO…" cho đoạn có `DocumentID` mở bằng `reference_prefixes` của pack. Chỉ `Evidence()` gọi; `/v1/ask` CHƯA gắn (ghi ở `meta.go` comment).

### core/policy
- **policy.go** — `Policy{Roles→{Capabilities,Scope}}`: `Allows` (đóng mặc định, capability rỗng = false, `:52-64`), `Holding` (chỉ giữ vai CÓ capability — quyền và phạm vi phải từ CÙNG một vai, Q11, `:68-80`), `InScope` (vai `all` hoặc `entity_scope` ⊃ khoá tổ tiên, `:84-102`), `Validate` (`scope` phải `all|attribute`, `:34-48`). Ai gọi (grep import): `intelligence/router/router.go`, `execution/commands/{pipeline,command,tools}.go`, `core/tenant/pack.go`, `core/pipeline/ask.go`, `cmd/eais/auth.go`. Package KHÔNG có `_test.go` nào; kiểm qua test ở `tenants/construction` (xem §4).

### core/tenant
- **meta/meta.go** — `pack.yaml`: `Meta`, `Read` (kiểm khi nạp), `DecodeStrict` (`KnownFields(true)`: khoá lạ là lỗi, `:57-72`), `Hash` (băm MỌI `*.yaml` ngay trong thư mục pack, `:75-99` ⇒ thành `pack_version`). Ai gọi: `core/tenant/pack.go:139,158`. [w-prov] thêm 10 khoá mới + `ExpertMode()`, `readPrompt` (tệp lời dặn S8 phải là `.yaml` NGAY trong thư mục pack để `Hash` băm nó). Ràng buộc nạp: `answer_mode` chế độ kiến thức nghề cần `answer_model:true`, KHÔNG dùng chung `number_kinds`; `rerank_thresholds` cần `hybrid_retrieval`, `chunk_floor ≤ min_score`.
- **pack.go** — `Load` → `Runtime` (Normalizer, Metrics, Intents, Router, Policy, Templates, ConfirmMarkers…); `loadQuerySections` kiểm toàn bộ lúc khởi động (cấu hình hỏng thì không chạy); `AllowedPlaceholders` (`:96-104`); `checkExclusiveSubjects`. Ai gọi: `cmd/eais/app.go:115`, `winrun/d5probe/g7run`. Bẫy: mẫu `<mẫu>_model` bắt buộc khi `answer_model` (`:357-359`). [w-prov] `knowledge_fallback_min_cover` (con trỏ để phân biệt "khai 0" với "không khai"), `expertTemplates` phải có `{procedure}` và có chữ nhãn ngoài `{procedure}`.

### intelligence/models
- **models.go** — `Request`, `Gateway`, `Extractive` (model TẤT ĐỊNH trích nguyên văn đoạn đầu, nối đoạn phần-tiếp cùng câu dẫn; bỏ đoạn mang lượng và nói ra, `:53-86`). Ai gọi: `cmd/eais/app.go:133` (mặc định), `app.go` `answerFallback` (dự phòng). [w-prov] `Request.Expert/Role`.
- **caller.go** — `caller.post/once`: POST JSON, thử lại 429/5xx/timeout/không-tới-được theo `Retry-After`/`retryDelay` (trần 75 s), thân phản hồi tối đa 32 MiB, KHÔNG theo chuyển hướng (`:49`). Client mặc định **60 giây mỗi lần gửi** (`:49`). Dùng bởi Chat, Embeddings, Rerank, Decide. [w-prov] `:111,117-125` `rejected()`.
- **chat.go** — giao thức chat-completions; `NewAnswerer` (vai ANSWER) trả kiểu HẸP `Answerer` (không trường xuất — cấu hình không gán lại được), `packEvidence` (thẻ `<bang_chung id nguon>`, thẻ giả trong nội dung bị `escapeTags` vô hiệu), `Generate`. `answer` rỗng = `Refused` (`:96`); sai khuôn (văn xuôi/null) KHÔNG phải `Refused` ⇒ qua S9 và bị `Bound` chặn. Ai gọi: `cmd/eais/app.go:154`. [w-prov] `GatewayProvider`, `MaxTokens` 4096, `systemFor`, nhánh `req.Expert → typedDraft`.
- **messages.go** — giao thức Messages (benchmark g7run) + `New/ConfigFromEnv` + `secureEndpoint` (https hoặc loopback) + `redactURL`. Ứng dụng KHÔNG dùng Messages (grep: `app.go` chỉ gọi `NewRewriter/NewAnswerer/NewEmbedder/NewReranker`). [w-prov] đổi Client timeout 60→600 s tại `:167`.
- **embed.go** — `ServiceConfig/ServiceFromEnv`, `check` (bắt `https` hoặc loopback), `NewEmbedder`, `NewReranker`, `Embeddings.Embed` (lô 40, kiểm số vector/chiều/index), `Rerank.Rerank` (kiểm index lạ/lặp). Ai gọi: `cmd/eais/app.go:200,206` → `rag.Semantic`. [w-prov] `FieldNames` (đổi tên trường gửi đi, kiểm không trùng trường thân), `keyRing` (nhiều khoá luân phiên — CHỈ EMBED/RERANK), rerank đọc `data[]` khi `results` rỗng.
- **decide.go** — client "model quyết định có kiểu" (`Choice/Propositions`), trần 6 s mỗi lần / 8 s cả lời gọi. Ai gọi (grep `NewDecider|\.Choice\(|\.Propositions\(`): **không nơi nào ngoài test** — chưa nối vào ứng dụng [ĐỌC].
- **rewrite.go** — `NewRewriter` (vai REWRITE, kiểu hẹp), `packRewrite` (thẻ `<tu_vung>/<luot>/<cau_hoi_moi>`), `Rewrite` (`{"cau_hoi":[…]}`; sai khuôn = lỗi bên thứ ba `bad_response`). Client 6 s, ctx 8 s. Ai gọi: `cmd/eais/app.go:139`.
- **messages.go + chat.go + rewrite.go** chung `jsonObject` (cắt từ `{` đầu tới `}` cuối).
- **[w-prov] che_do.go** — `systemFor` (vai trò pack ĐỨNG TRƯỚC luật lõi; chế độ kiến thức nghề thay hẳn lời dặn bằng `coreExpert`), `typedDraft` (đọc `{"claims":[…]}`, chỉ giữ `Text/Kind/EvidenceIDs` của model — bỏ mọi trường khác như `Value/Subject/Source`). Sai khuôn ⇒ `Text` thô, không claim ⇒ S9 chặn. Mọi ý rỗng chữ ⇒ `Refused`.

### observability/traces
- **trace.go** — `Measure/Measure2/Do` đo thời gian chặng bằng closure (không cặp Begin/End); `Unaccounted` phơi thời gian ngoài mọi chặng (`:85-94`). Ai gọi: `ask.go` (`traces.New`, `Measure`).
- **decision.go** — `Decision` (bản ghi quyết định phẳng, so bằng chuỗi), `Notes/Why` (giải thích từng chặng), `WithholdQuoted` (che mọi đoạn “…” khi câu mang bí mật), `Map/Compact`, `Diff` (8 chặng; KHÔNG so `Why`). Ai gọi: `ask.go:478` (Replay).
- **record.go** — `Record` (vết bền), `NewRecord/NewErrorRecord`, `Validate`, `Digest`, `FirstDifferentStep` (thứ tự xét: normalize, resolve, intent, route, **verdict**, outcome, evidence, answer — verdict TRƯỚC outcome vì S9 ghi đè S6–S8, `:101-110`). Ai gọi: `cmd/eais/server.go`, `platform/pgstore/vet.go:63`, `cli_trace.go`.
- **step.go** — `BuildSteps` dựng 11 bước S0–S10 CHỈ từ những gì `Turn` có; chỗ chưa xuất thì ghi `NotRecorded` thay vì bịa (`:54`). Suy 2 điều từ span: route cần model mà không có span `generate` ⇒ "model chưa được gọi" (`:397-408`); S6 lệch khi INSUFFICIENT_EVIDENCE do truy vấn (`:350-354`). Nợ đã tự khai (`:315-319`): S6 bị đánh LỆCH khi xung đột đã giải hợp lệ (43,6% lượt RESOLVED theo số đo của người soát vòng 1 — chưa đo lại).
- **render.go** — `FormatTable` bảng vết cho người đọc (hàm thuần), dấu `LỆCH/LỖI/TRỐNG/PHÁN QUYẾT HỎNG`. Ai gọi: `cmd/eais/server.go`, `cli_trace.go`.
- **sanitize.go** — `Sanitize` che bí mật (PEM, URL có mật khẩu, Authorization/Bearer, `khoá=giá trị` đọc theo HAI cách nháy rồi hợp vùng, Cookie cả dòng, mã thông báo dạng đã biết), `SanitizeError` (cắt 500 rune), `SanitizeRecord` (duyệt phản chiếu: thêm trường chuỗi là tự được che). Ai gọi: `ask.go:339,790`, `why.go`, `hoi_thoai.go:103`, `cmd/eais/app.go:605,629`. Bẫy đã tự khai (`:36-58`): bí mật trần có khoảng trắng, văn xuôi không có `:`/`=`, mảng, JSON lồng, nháy thoát mở đầu — không che; `Sanitize` KHÔNG luỹ đẳng trên một số chuỗi ngắn (`:14-22`, số liệu fuzz của người soát, chưa đo lại).

### reliability/validation
- **numeric.go** — `Fidelity`: mọi lượng/tiền/số/mã trong bản nháp phải có trong bằng chứng (`numberBacked/codeBacked`); `maskWhole` bỏ `ignore` chỉ khi TRỌN VẸN. Ai gọi: `ask.go:660,834`. [w-prov] `fidelity(..., typed *numberKinds, ...)`: khi `typed != nil` số không có trong bằng chứng có thể được phân loại thay vì vi phạm.
- **binding.go** — `CountNumbers` (bộ đếm RIÊNG, regex, độc lập bộ chuẩn hoá), `BindClaims` (số/ngày trong câu số liệu phải thuộc claim; mỗi claim khớp 6 chiều: chủ thể, chỉ số, kỳ, nguồn, đơn vị, tổng giá trị). Ai gọi: `ask.go:661` (CHỈ route số liệu).
- **subject.go** — `Subjects`: nhóm đối tượng loại trừ nhau của pack; câu hỏi/câu trả lời nêu đối tượng mà đoạn được trích không nêu ⇒ `SUBJECT_MISMATCH`. `shortcut` tự khai: đoạn nêu cả hai đối tượng coi như khớp; gộp mọi đoạn được claim dẫn thành một nguồn. Ai gọi: `ask.go:846`.
- **knowledge.go** — `Dimensions`, `ForbidDimensions` (chặn lượng thuộc chiều đo nghiệp vụ trong câu tri thức), `ForbidUnitWords` (lớp ĐỘC LẬP bộ chuẩn hoá: số + từ đơn vị đứng trước/sau/trong ngoặc/trong ô bảng), `Bound` (≥1 claim, mỗi claim trỏ id có trong ngữ cảnh). Ai gọi: `ask.go:833,835,836`, `cmd/eais/app.go:637` (`answerFallback.unusable`). Bẫy: `foldLookalikes` tự gấp ký tự lạ vì cố ý KHÔNG dùng hàm của bộ chuẩn hoá (`:42-44`). [w-prov] `Bound` bỏ qua ý `kien_thuc_nghe` (`knowledge.go:317-319`).
- **[w-prov] kinds.go** — `TypedFidelity` (S9 có LOẠI SỐ, pack bật `number_kinds`, mặc định tắt): nhận số "người hỏi đưa" (chỉ khi là TIỀN ĐỀ của câu hỏi nội dung, nhắc lại đúng cụm cả hai phía số, và bằng chứng không gán giá trị khác) và số "tính ra" (phép tính viết tường minh, S9 tự tính lại bằng `big.Rat`; `=` đúng bằng, `≈` trong nửa đơn vị chữ số cuối và 1%). Ai gọi: `[w-prov] ask.go:920`. Hàm lớn nhất của package (616 dòng).
- **[w-prov] y_co_kieu.go** — `TypedClaims` (S9 của chế độ kiến thức nghề) + `HasNumber/AsksNumber` (4 lớp: chữ số Unicode/span S2; ký hiệu viết hoa/nối gạch; từ chỉ số mọi cách viết + `otherMeaning`; "không"/"tư" ở chỗ của số). Ai gọi: `[w-prov] ask.go:726-727,913` + `cổng nhận dạng câu hỏi mang số`.

---

## 3. Luồng của package

### 3.1 S0 → S10 theo `ask.go` (main; w-prov chèn thêm — xem 3.3)

| bước | tệp:dòng | làm gì | model/DB/mạng? | khi lỗi |
|---|---|---|---|---|
| S0 | `ask.go:118` → `validateRequest` `:1617-1629` | text rỗng / > 2000 rune / chứa NUL / thiếu `conversation_id`/`message_id` | không (tất định) | `FaultInput`, `Outcome{}` |
| S1 | `ask.go:123-127` | `pr.TenantID != RT.Meta.Tenant` → `FaultPolicy`; `WithTenant` vào ctx; `askedKey`; sổ nháp `withLedger` (`:128-132`) | không | `FaultPolicy` |
| S2 | `ask.go:134-136` `RT.Normalizer.Normalize` | chuẩn hoá (data/normalization) | không | không có đường lỗi |
| S3 | `ask.go:138-143` `entityresolution.Resolve(ctx, Directory, in)` | nhận thực thể | **DB** (Directory) | lỗi ⇒ lượt hỏng (`:141-143`) |
| S4 | `ask.go:146-178` | `Intents.Classify` (`:147`, luật tất định); dò chỉ mục `fallbackIntent` (`:149-153,163,175`, `du_phong_s4.go:87`); viết lại `a.rewrite` (`:170`, `hoi_thoai.go:69`) | dò chỉ mục = **DB + EMBED + RERANK**; viết lại = **REWRITE** (mạng) | xem 3.2 |
| S4+ | `ask.go:184-190` | lọc ý định khỏi câu hỏi lại nếu người hỏi thiếu capability (không lộ nhãn, S4AS-08) | không | — |
| S5 | `ask.go:193-206` `router.Route(…, lineage)` | quyền/phạm vi/gỡ mơ hồ; `lineage` đọc danh mục | **DB** | `lineageErr` ⇒ lượt hỏng (`:203-206`, không mở toang) |
| S5+ | `ask.go:207-240` | `confirmClaims`: nhiều con số khác nhau / mốc thời gian không đọc được / nhóm nghìn chưa phân định ⇒ GHI ĐÈ route thành CLARIFICATION | không | — |
| S6–S9 | `ask.go:251-322` `switch plan.Route` | CLARIFICATION `:252-275`; REJECT/HUMAN `:276-279`; SQL/CALC/HYBRID → `answerMetric` `:280-300`; RAG → `answerParts`/`answerKnowledge` `:301-317`; còn lại ⇒ `FaultCode` "chưa có capability" `:318-321` | xem dưới | — |
| S10 | `ask.go:323-368` | `newScopeRedactor` `:325`; giải thích `:326-334`; bí mật ⇒ `WithholdQuoted` `:339-341`; `decision()` `:345`; ghi lịch sử CHỈ route RAG `:352-354`; `noteDelivered` `:361`; `finalWhy` `:362`; trả `Outcome` `:364` | ghi lịch sử bộ nhớ | lỗi ghi lịch sử không làm hỏng lượt (`:356-358`) |

**answerMetric** (`ask.go:483-674`, route SQL/CALC/HYBRID — không gọi model): S6 `:496-508` (`Metrics.Compare/Derive/Query` trên `Facts` = **DB**); S7 `:509-530` (gói bằng chứng, trích dẫn); `NeedsReview` ⇒ ghi đè thành HUMAN_ESCALATION `:533-550`; `Total == nil` ⇒ `no_data`/INSUFFICIENT `:551-557`; claim đủ bộ `:564-640`; S8 dựng bằng mẫu `:646-656` (tất định); S9 `:659-669` = `Fidelity` + `BindClaims`; vi phạm ⇒ `fallback_unverified` + `OutcomeSystemFailure` (`:663-668`).

**answerKnowledge** (`ask.go:682-878`, route RAG và phần tri thức của HYBRID):
`:700-704` thoát sớm nếu câu đòi LƯỢNG nghiệp vụ (không gọi model); `:705-707` thiếu `Knowledge/Model` ⇒ `FaultCode`; S6 `:708-717` `Knowledge.Retrieve` (**DB + EMBED + RERANK** nếu pack bật `hybrid_retrieval`); `:728-746` lỗi truy xuất: `KnowledgeNotice` ⇒ trả thông báo phiên bản không gọi model; HYBRID ⇒ bỏ phần quy trình; còn lại ⇒ lượt hỏng; `:749-753` 0 đoạn ⇒ `no_knowledge`; S7 `:754-785` lọc đoạn theo `AsksOf`, đẩy đoạn "nêu thời gian" lên đầu cho câu "bao lâu"; `:783-785` điền `Values` từng đoạn; S8 `:789-793` **`Model.Generate` (vai ANSWER)**; `:805-810` `Refused` ⇒ `no_knowledge`; S9 `:812-851` `Bound` + `Fidelity` (đã che số hiệu `sectionRefs` của người hỏi) + `ForbidDimensions` + `ForbidUnitWords` + `Subjects`; vi phạm ⇒ `fallback_unverified`/SystemFailure; đạt ⇒ `citations` `:852` ⇒ mẫu `tmpl` (hoặc `tmpl+"_model"` nếu `!draft.Verbatim`, `:856-861`) ⇒ RESOLVED `:871`.

### 3.2 Bốn vai model: gọi ở đâu, hỏng thì sao

| vai | gọi ở | khi lỗi (main) | khi lỗi (w-prov) |
|---|---|---|---|
| **REWRITE** | `hoi_thoai.go:106` (`Rewriter.Rewrite`), đặt ở `app.go:139` chỉ khi pack bật `knowledge_fallback` và `EAIS_REWRITE_PROVIDER` đặt. Client 6 s/lần, 8 s cả lời gọi (`rewrite.go:68,79`). Câu mang chuỗi giống bí mật hoặc lịch sử mang bí mật ⇒ KHÔNG gửi (`hoi_thoai.go:103-105`) | `IsThirdParty` ⇒ giữ câu gốc, ghi vết S4 (`hoi_thoai.go:108-111`); lỗi khác ⇒ **lượt hỏng** | CHỈ lỗi TẠM bên thứ ba (`transientThirdParty`, `[w-prov] hoi_thoai.go:108`) giữ câu gốc; 402/403 (nhãn `third_party:…:http_402/403`, không thuộc `transient`) ⇒ **lượt hỏng**, HTTP 502 |
| **ANSWER** | `ask.go:791-793` (`Model.Generate`). Ứng dụng bọc `answerFallback` (`cmd/eais/app.go:158,595-624`) | `answerFallback` chặn MỌI lỗi/bản nháp sai khuôn/câu mang bí mật/hết hạn ⇒ trích nguyên văn bằng `Extractive` ⇒ lượt KHÔNG hỏng. Nếu gateway thô (g7run/test, không bọc): `ask.go:794-801` non-hybrid ⇒ lượt hỏng; HYBRID ⇒ bỏ phần quy trình, giữ phần số liệu (`:795-799`) | như main; thêm: lỗi 402/403 ghi log mức Error "TÀI KHOẢN" (`[w-prov] cmd/eais/app.go` diff) nhưng vẫn rơi về trích. Khi `Expert` và bản nháp trích Verbatim không bằng chứng ⇒ `no_knowledge` |
| **EMBED** | trong `Knowledge.Retrieve` → `rag/semantic.go:137` (nhúng câu hỏi); nhúng kho ở `platform/pgstore/vector.go:53`. Gọi từ: `ask.go:716` (S6), `du_phong_s4.go:38` (dò S4), `hoi_thoai.go:139` (cổng độ phủ câu viết lại), `ask.go:957` (`sameLead`) | Retrieve trả lỗi: S6 ⇒ lượt hỏng (`ask.go:745`) trừ HYBRID (bỏ phần quy trình); `fallbackIntent` ⇒ lỗi bên thứ ba giữ luật, lỗi khác hỏng; `sameLead` nuốt lỗi (`:961` trả false). Thiếu vector đã lưu ⇒ `FaultData` (409) `semantic.go:129-131` — KHÔNG hạ về từ khoá | `fallbackIntent`/`rewrite`: chỉ lỗi TẠM giữ luật; 402/403 ⇒ lượt hỏng |
| **RERANK** | `rag/semantic.go:193` (`Reranker.Rerank`), cùng các đường gọi như EMBED | như EMBED (`semantic.go:194-196` trả lỗi nguyên) | như EMBED |
| (DECIDE) | không nơi nào gọi | — | — |

Cổng ngưỡng "biết im" (`semantic.go:206-213`): điểm đoạn đầu < `MinScore` ⇒ trả 0 đoạn, `report.Silence` ghi lý do — đó là đường "không có" (INSUFFICIENT_EVIDENCE), không phải lỗi.

### 3.3 `answer_mode` mới ở w-prov và `TypedClaims`

Kích hoạt: pack `answer_mode: bang_chung_va_kien_thuc_nghe` (cần `answer_model:true`, không chung `number_kinds`; `meta.go` diff). Mặc định ("" / `chi_bang_chung`) y như main: `TestCheDoMacDinhYNhuCu`.

Luồng ở `[w-prov] ask.go` trong `answerKnowledge`:
1. `:720` `expert := Meta.ExpertMode() && !hybrid` (phần tri thức của HYBRID giữ chế độ cũ — D-RAG-08).
2. `:726-733` tắt `expert` nếu câu NGƯỜI GÕ hoặc câu đưa model (có thể là câu viết lại) mang số theo `validation.AsksNumber` (chữ số, span lượng/tiền/mã, từ chỉ số mọi cách viết, ký hiệu, "không"/"tư" ở chỗ của số; gõ không dấu cũng tính — bắt nhầm chỉ làm lượt đi chế độ cũ). Lý do: ý kiến thức nghề không nguồn có thể "xác nhận" số của người hỏi mà không nhắc chữ số ("mức anh chị nêu là chuẩn") và S9 không kiểm được nghĩa.
3. `:735-745` tắt `expert` nếu lịch sử hội thoại (3 lượt, cùng cửa sổ lớp viết lại) mang số ở Question hoặc Answer, hoặc đọc lịch sử lỗi (đóng khi lỗi). Chỉ chạy khi `Deps.History != nil`; `History` chỉ khác nil khi lớp viết lại bật (`app.go:143`).
4. `:790,807` khi `expert`, S6 rỗng và S7 loại hết KHÔNG thoát `no_knowledge`: model được gọi KHÔNG kèm bằng chứng (`:832-834` ghi vết). `:844` `models.Request{Expert, Role}`; `Role` = vai trò trong tệp lời dặn của pack (băm vào `pack_version`).
5. Model (`chat.go` diff, `models/che_do.go:50-67`): trả `{"claims":[{"kind","text","evidence_ids"}]}`. `typedDraft` giữ MỖI ý đúng 3 trường. Không ý nào có chữ ⇒ `Refused` ⇒ `no_knowledge` (`ask.go:857-862`).
6. `:865-880` `typedDraft := expert && !draft.Verbatim`. Bản nháp trích dự phòng (Verbatim) đi đường cũ; không bằng chứng thì `no_knowledge` (`:866-872`). `typedBody` (`che_do.go:16-33`): ý `bang_chung` ghép liền; ý còn lại (kể cả kiểu lạ) vào mẫu `knowledge_expert`; không ý `bang_chung` nào ⇒ cả câu là `knowledge_expert_only` và `doc=false`.
7. S9 (`:910-918`): `Bound` (ý `kien_thuc_nghe` bỏ qua id, mọi ý khác phải có ít nhất một id VÀ mọi id nằm trong ngữ cảnh — `knowledge.go:317-330`) + **`TypedClaims`** (`y_co_kieu.go:23-51`):
   - kiểu `bang_chung` ⇒ `Fidelity` trên chữ của ý (mọi số/mã phải có trong gói bằng chứng);
   - kiểu `kien_thuc_nghe` ⇒ `HasNumber` ⇒ `EXPERT_NUMBER` nếu mang số dưới BẤT KỲ cách viết nào;
   - kiểu khác hoặc rỗng ⇒ `CLAIM_KIND` (đã bỏ kiểu "phép tính"/"số người hỏi đưa" — soát bước 10 vòng 1, CHẶN-1/2);
   - thêm `Fidelity` trên chữ NỐI của các ý `bang_chung` (số mới có thể thành hình ở chỗ nối, `:42-49`).
   Rồi `ForbidDimensions` + `ForbidUnitWords` trên cả câu giao, rồi `Subjects` (`:939`). BẤT KỲ vi phạm ⇒ chặn CẢ câu (`SYSTEM_FAILURE`, mẫu `fallback_unverified`), không bỏ riêng một ý.
8. `:946-948` chỉ ý `bang_chung` được trích dẫn (ý nghề có ghi id cũng không). `:952-956` `!doc` ⇒ RESOLVED với `knowledge_expert_only`, không trích dẫn, bỏ qua `cited[0]`.

Phạm vi `TypedClaims` chặn: số, mã, từ chỉ số, ký hiệu/viết tắt, nhãn kiểu — NHƯNG không kiểm NỘI DUNG chữ của ý `bang_chung` có nằm trong đoạn được dẫn hay không (xem §6, M1).

`number_kinds` (`kinds.go`) là cơ chế KHÁC, loại trừ nhau với `answer_mode` này (`meta.go` diff); `ask.go:910-923` có nhánh riêng `else if byKind`.

---

## 4. Cổng chứng minh (chỉ lướt tên test; không đọc thân trừ `che_do_test.go`)

Số test (lệnh `grep -h '^func Test'`): main → w-prov. contracts 8→8 · decimal 1→1 · pipeline 87→113 (20→27 tệp) · policy 0→0 · tenant 13→17 · tenant/meta 1→7 · models 34→41 · traces 122→122 · validation 25→34.

**core/contracts** (`why_text_test.go`, `fault_test.go`)
- Quote không thoát nháy / giữ cặp bao / cắt 120: `TestQuoteKhongThoatNhay, TestQuoteBaoVaGiuCapBaoTimLaiDuoc, TestQuoteCatOMaxQuoteRunes, TestBrief`.
- Nhãn lỗi: `TestLabelGiuNhanGanNhat, TestLabelNilTraNil, TestRetryableVaHTTPStatus`.
- 12 route, `NeedsModel`: `TestRouteKindDuMuoiHaiVaNeedsModel`.

**core/decimal**: `TestPhepTinhChinhXac` (cộng 0.1+0.2, chia, chia 0, `Equal`, `Within`).

**core/pipeline** (113 test, nhóm theo bất biến)
- Dựng câu an toàn: `TestFragmentGiaTriChuaBienKhongBiThay, TestFragmentKhongGhepSoQuaBienMau, TestFragmentGiuHanhViCu`.
- Cổng phán quyết xác nhận: `TestVerdictGap, TestViTuDauCauVong5, TestSubjectGapPhamViHoi` (+ nhiều ca ở `tenants/construction/pipeline_*_test.go`).
- Câu xác nhận/ghép số: `TestSentenceStartDauChamLung, TestClaimConnector, TestContrastLeadingVaPrevClauseStart, TestRateAfter, TestQualifierHolds`.
- Tri thức: `TestKnowledgeSoCauHoi*, TestSectionRefs, TestKnowledgeDoanKhongMangDieuCauHoiDoi, TestKnowledgeDoanMangDuGiuNguyen, TestKnowledgeMocThoiGian, TestKnowledgeKiemDoiTuong, TestKnowledgeMauCauBanNhapModel, TestKnowledgeSoHieuNguonKhongPhaiBangChung, TestKnowledgeNhieuYDeuSaiDoiTuongGiuViPham, TestKnowledgeNhieuY*, TestHybridTriThuc*, TestKnowledgeTopic, TestKnowledgePart, TestExpandAbbr, TestVietTat*`.
- Dự phòng S4 + vết 0e: `TestKnowledgeProbeTrangThai, TestKnowledgeProbeDoPhu, TestDuPhongS4GhiLyDoMoiNhanh, TestKnowledgeProbeForDoPhuTheoPack, TestDuPhongS4KhongGhiVetLuotDaKhop, TestDuPhongS4VanHoiLuotDaKhop, TestDuPhongS4LoiBenThuBa`.
- Lớp viết lại + lịch sử: `TestVietLaiCauKhongTuKhoa, TestVietLaiNoiTiep, TestVietLaiBiLoai, TestVietLaiLoi, TestVietLaiKhongGoiKhiKhongCan, TestVietLaiNhieuCau, TestReplayKhongGhiLichSu, TestMemoryHistory, TestVietLaiKhongDayVaoSoLieu, TestVietLaiCauLuongVaQuyen, TestLichSuLoi, TestVietLaiNhanTuVungCuaPack, TestVietLaiSauDuPhongKhiMoHoiThoai, TestVietLaiRaoSoatDocLap, TestMocLamDieuKienKhongDoiNgayHoi, TestVietLaiMocVaDoPhu, TestVietLaiDoPhuTruTuVung, TestVietLaiNhieuYBoYKhongPhu, TestVietLaiDoPhu0VanCanDoan`.
- Che phạm vi trong vết: `TestScopeRedactorDungRieng, TestNewScopeRedactorKhoaVaTen, TestNewScopeRedactorKhoaMaTenRieng, TestFinalWhyCheTruocKhiCat, TestFinalWhyPhuS8VaS10`.
- Vết không đổi quyết định / dấu vân tay: `TestVetKhongDoiQuyetDinh, TestTextDigestDemKyTuVaLamSachTruoc, TestDraftHeadCat80KyTu, TestNoteDraftTungChu, TestDongS8QuaChoChePhamViVaWithholdQuoted, TestNoteDeliveredPhanBietNamHinh, TestDraftLedgerLoaiDungBan, TestQuantityTriggerKhopAsksFactQuantity, TestNoteExitChiGhiNhanhThoatSom, TestDraftLedgerSettle*, TestVetS8KhoaVatQuaChoCatQuaHandle, TestVetS10CauGiaoBiCatTruocDecisionThiS10LaBuocLechDauTien, TestVetS10CauGhiTrongBanGhiBiCatThiS10Lech, TestNoteExecute` và nhóm `TestExplain*/TestGapMeaning*/TestNoteMetricContext*` ở `why_test.go`.
- **Chỉ ở w-prov** (đặc tả `answer_mode`, `number_kinds`, ngữ cảnh trả lời): `TestCheDoMacDinhYNhuCu, TestCheDoMoiYCoKieu, TestCheDoMoiKienThucNgheCoSoChanCaCau, TestCheDoMoiKhongBangChung, TestCheDoMoiCauHoiMangSo, TestCheDoMoiLichSuMangSo, TestCheDoMoiCaAmQuaLuong, TestLoiDanPackVaoVet, TestLoaiSoS9CaDuong, TestLoaiSoS9CaAm, TestLoaiSoS9GiuCaAmCu, TestSectionRefsBangHinh, TestContextKTheoPack, TestContextKChiChoLuotTraLoi, TestKnowledgeCaBangS9ThaySoCuaHangKhongCham, TestKnowledgeKhongCaBangKhiPackTat, TestCoAnswerChiChoLuotTraLoi, TestVetS6KeDoanBiSanLoai, TestLabelReferences, TestEvidenceTraVetVaNhan`.

**core/policy**: 0 test trong package. Kiểm gián tiếp: `intelligence/router/router_test.go` `TestAllowsIsFailClosed`; ở `tenants/construction`: `TestHaiVaiSoLieuMotVai, TestPhamViDuPhongRAGBangPolicy, TestHaiVaiTachQuyenDocVaACL, TestHaiVaiDuPhongS4, TestVetKhongLoThucTheNgoaiPhamVi, TestVetGiuKhoaNguoiHoiTuGoNhungCheTen`; và `core/tenant/pack_test.go` `TestLoadChanPackHong` (ca "vai mở toang không khai scope").

**core/tenant + meta**: `TestLoadPackHopLe, TestPackVersionDoiKhiNoiDungDoi, TestLoadChanPackHong, TestLoadPackCauGiaDinh, TestLoadPackTriThuc, TestLoadPackNghiaChuaHoTro, TestLoadPackNhomDoiTuong, TestLoadPackMauModel, TestLoadPackAnswerModelCanMauModel, TestLoadPackKieuChaThuHep, TestLoadPackRouteChuaCaiBiChan, TestLoadPackChiTaiLieuKhongCanMauSoLieu, TestMetaKhongImportGoiNoiBo` (main); thêm ở w-prov: `TestCheDoTraLoiTrongPack, TestLoiDanS8LaDuLieuPack, TestLoadPackDuPhongS4, TestLoadPackDoPhuDuPhongS4, TestLoadPackDoPhuKhongBatDuPhong, TestKnowledgeKTheoPack, TestCoTier0211, TestKhoaS9ChuaHoTro, TestNumberKindsMacDinhTat, TestNguongXepLaiDocDung, TestNguongXepLaiSai`.

**intelligence/models**: gateway Messages/Chat (`TestMessages*`, `TestChatGateway`, `TestBocBangChung`, `TestNewAnswerer`, `TestNewChat`), cấu hình (`TestNewKiemThamSo, TestNewChiNhanHTTPSHoacLoopback, TestLoiEndpoint*, TestKhongTheoChuyenHuong, TestMaxTokensHongLaLoi, TestConfigFromEnvTienToTuongThich`), thử lại (`TestMessagesThuLai, TestBackoffDoublesWithCap, TestBackoffStopsOnContextCancel`), `TestExtractive, TestExtractiveNoiDoanCungMuc, TestFromConfig`, `TestDecide, TestDecideTranTong`, `TestRewriter*, TestNewRewriterGatewayProvider`, `TestEmbeddings, TestRerank, TestServiceConfig, TestEmbedderRerankerKieuHep`; w-prov thêm: `TestDoiTenTruongGuiDi, TestNhieuKhoaLuanPhien, TestChatGatewayProviderField, TestLoiDanMacDinhYNhuCu, TestLoiDanTheoPack, TestYCoKieuPhanTich`.

**observability/traces** (122 test, 25 tệp): `TestMeasureGhiChangVaKhongNuotLoi, TestUnaccountedPhoiKhoangTrong` (đồng hồ); `TestDiffMoiChang, TestFirstDifferentStep*, TestDigest` (so hai bản ghi); `TestBuildSteps*, TestBuocTuLuotThat*, TestSoHaiLuotThat*, TestValidStage*, TestNewErrorRecord, TestRecordValidate` (11 bước); `TestSanitize*` (18 test) và `TestVetDu*BiMat*` (che bí mật, gồm bản ghi bền `TestVetDuBanGhiBenKhongGiuWhyHaiLan`); `TestVetS8*`, `TestVetS9*`, `TestVetS10*`, `TestVetThoatSom*` (dấu vân tay S8/S9/S10); `TestFormatTable*` (bảng vết); `TestVetDuKhoaDong*` (cổng phán quyết từng chiều).

**reliability/validation**: `TestFidelityIgnore*, TestFidelityCumSoKhongNoiS9, TestFidelityKyTuVoHinhKhongGhepSo` (Fidelity); `TestBindClaims*, TestCountNumbers`; `TestBound, TestDimensions, TestForbidDimensions, TestForbidUnitWords, TestLuongTaiLieu*, TestSkipDecorationVaNhanDonVi, TestForbidUnitWordsKhongPanicTrenChuoiNgauNhien`; `TestSubjectsBangChanTri`; w-prov thêm: `TestLoaiSoCaDuong, TestLoaiSoCaAm, TestAskedNumbers, TestTypedClaimsCaDuong, TestTypedClaimsCaAm, TestTypedClaimsKyHieuThuatNguPack, TestTypedClaimsKienThucNgheKhongSo, TestBoundYCoKieu`.

Nhận xét (không sửa test): các sửa test cũ ở w-prov chỉ là hệ quả của đổi chữ ký/giá trị có chủ ý — `so_cau_hoi_test.go` (`sectionRefs` thêm tham số), `chat_test.go` (`MaxTokens` 1024→4096; thêm hàng 402/403/400/404) — [ĐỌC từ `git diff HEAD` các tệp test]; không thấy bài kiểm bị nới.

---

## 5. Phép phá cho lò luyện

Mỗi mục: sửa dòng nào → hành vi đổi → test nào (theo tên, tìm bằng grep) nên đỏ. Tất cả là [SUY RA]; "LỖ" = không test nào bắt (đã grep).

**core/contracts**
1. `fault.go:85-96` bỏ nhánh `strings.HasPrefix(label, infraPrefix) → true` ⇒ lỗi hạ tầng (PG) hết `Retryable`, HTTP 500 thay vì 503, vòng thử lại ở `server.go:332` ngừng. Test: `TestRetryableVaHTTPStatus` (có hàng `infra` ⇒ 503).
2. `fault.go:59-67` `Label` đè nhãn cũ thay vì giữ nhãn gần nhất ⇒ mọi lỗi nhà cung cấp thành nhãn của tầng ngoài. Test: `TestLabelGiuNhanGanNhat`.
3. `why_text.go:24-26` đổi `NewReplacer` thành `%q` ⇒ thoát `\"` làm hỏng mẫu che bí mật. Test: `TestQuoteKhongThoatNhay`.
4. `contracts.go:238` xoá `RouteAgent` khỏi `NeedsModel` ⇒ **LỖ: không test nào bắt** — `TestRouteKindDuMuoiHaiVaNeedsModel` chỉ khẳng định `RouteRAG/Hybrid/DirectLLM` ⇒ true và 5 route ⇒ false; `RouteAgent/Tool/Workflow/FullTextSearch` không được kiểm, và grep `RouteAgent|RouteTool` trong `_test.go` chỉ ra `route_chua_cai_test.go` (cấu hình pack) và `execution/commands/trace_test.go`. Tác động nhỏ vì route đó chưa cài (`ask.go:318-321`).
5. `tenantctx.go:23` bỏ `&& id != ""` ⇒ tenant rỗng được coi là có tenant. Test gần nhất: `platform/pgstore/tenanttx_test.go:100` ("tenant rỗng") — nằm ngoài package B1, có thể cần PG [chưa kiểm điều kiện chạy].

**core/decimal**
1. `decimal.go:75-77` bỏ nhánh chia 0 ⇒ `big.Rat.Quo` panic. Test: `TestPhepTinhChinhXac` (ca `Quo("1","0")`).
2. `decimal.go:25-30` `Format` đổi 6 chữ số thập phân ⇒ `Quo("350","1000")` ra khác "0.35". Test: `TestPhepTinhChinhXac` (ca "0.35"). Ca làm tròn 1/3 không có test riêng (Format(1/3)) [grep chỉ thấy 0.35, 0.3, Within].

**core/pipeline**
1. `ask.go:123` đảo `!=` thành `==` (S1) ⇒ principal tenant khác chạm runtime. Test: `tenants/construction/construction_test.go` `TestDauVaoHongVaSaiTenant` (nằm ngoài package).
2. `ask.go:1623-1624` xoá `case strings.ContainsRune(req.Text+req.ConversationID+req.MessageID, 0)` (NUL) ⇒ **LỖ: không test nào bắt**; grep `x00|NUL|\\u0000` trong `_test.go` của `core cmd tenants` chỉ ra `cmd/eais/unit_test.go:193` (tên tenant). Hậu quả: NUL đi vào câu hỏi → `traces.Sanitize` bỏ NUL ở vết (`sanitize.go:221`) nhưng NUL nằm ở nơi khác (hội thoại/PG) [SUY RA, chưa kiểm hạ nguồn].
3. `ask.go:1625-1626` xoá điều kiện `ConversationID == "" || MessageID == ""` ⇒ **LỖ: không test nào bắt** (grep `ConversationID: ""`, `"message_id":""`, `thiếu conversation` trong mọi `_test.go` ở w-prov: 0 kết quả).
4. `ask.go:663-668` bỏ nhánh `len(violations) > 0` của `answerMetric` ⇒ câu có số lạ vẫn giao như thành công. Test: `TestOutcomeCoKieu` (`construction_test.go:347-349`, ép mẫu có "5000 L" ⇒ phải SYSTEM_FAILURE).
5. `ask.go:1836-1846` `fragment` quay lại thay lượt hai (`strings.ReplaceAll` lần lượt) ⇒ `3{reason}850` ghép thành 3850. Test: `TestFragmentKhongGhepSoQuaBienMau`, `TestFragmentGiaTriChuaBienKhongBiThay`.
6. `hoi_thoai.go:223` bỏ kiểm chữ số toàn chiều rộng ⇒ lớp viết lại thêm số lách rào. Test: `TestVietLaiRaoSoatDocLap` (ca "２０２５" ⇒ "ngoài 0–9").
7. `hoi_thoai.go:268` đổi khoá `historyKey` bỏ `principal` ⇒ hội thoại người này đọc được của người kia. Test: `viet_lai_test.go:99-104` (kiểm `{u-nhan-vien,c-noi}`/`{u-quan-tri,c-khac}`/tenant khác) trong `TestVietLaiNoiTiep` (dòng 95-104 thuộc test tại `:69`).
8. `ask.go:352` bỏ điều kiện `plan.Route == RouteRAG` ⇒ câu giao số liệu vào lịch sử rồi theo lớp viết lại ra dịch vụ ngoài. Test: `viet_lai_test.go:386-389` (thuộc `TestVietLaiRaoSoatDocLap`: lượt "ngoài phạm vi" không vào lịch sử). Chỉ phủ route OUT_OF_SCOPE, không phủ riêng lượt SQL/CALC/HYBRID [SUY RA từ tên câu hỏi mẫu].
9. **[w-prov]** `ask.go:726` xoá `AsksNumber(...askedText...)` ⇒ câu hỏi mang số vào chế độ kiến thức nghề, ý nghề "xác nhận" mù. Test: `TestCheDoMoiCauHoiMangSo` (17 ca + 3 ca viết lại).
10. **[w-prov]** `ask.go:735-745` xoá cổng lịch sử mang số ⇒ lượt nối tiếp "mức đó đúng không?" vẫn đi chế độ mới. Test: `TestCheDoMoiLichSuMangSo`.
11. **[w-prov]** `ask.go:946-948` bỏ `slices.DeleteFunc(... Kind != ClaimEvidence)` ⇒ ý nghề có ghi id vẫn được trích dẫn. Test: `TestCheDoMoiYCoKieu` (`len(r.Citations) != 1`).
12. **[w-prov]** `ask.go:790` bỏ `&& !expert` ⇒ chế độ mới trả "không có" như cũ khi không bằng chứng. Test: `TestCheDoMoiKhongBangChung`.
13. **[w-prov]** `ask.go:754-756` xoá `Answer: true` ở `KnowledgeQuery` của lượt trả lời ⇒ sàn từng đoạn không áp. Test: `TestCoAnswerChiChoLuotTraLoi`.
14. `scope_redact.go:96-98` đổi `Compact(red.why(w))` thành `red.why(w.Compact())` ⇒ cắt dở một khoá rồi mới che ⇒ lộ mảnh. Test: `TestFinalWhyCheTruocKhiCat`.

**core/policy**
1. `policy.go:68-80` `Holding` trả nguyên `pr` (bỏ lọc vai) ⇒ quyền và ACL đến từ HAI vai khác nhau (Q11). Test (ngoài package): `TestHaiVaiTachQuyenDocVaACL`, `TestHaiVaiSoLieuMotVai`.
2. `policy.go:52-53` bỏ `if capability == "" { return false }` ⇒ capability rỗng không còn "đóng mặc định". Test: `intelligence/router/router_test.go` `TestAllowsIsFailClosed` (hàng `{"capability rỗng", director, "", false}`, `:27`) — nằm ngoài package B1; `grep -rn "Allows("` trong `_test.go` đã chạy và thấy dòng đó.
3. `policy.go:40` cho `Scope` rỗng hợp lệ ⇒ vai không khai scope mở toang. Test: `TestLoadChanPackHong` (ca "vai mở toang không khai scope", `pack_test.go:139`).

**core/tenant (pack.go + meta.go)**
1. `meta.go:57-65` `KnownFields(true)` → `false` ⇒ gõ nhầm khoá YAML thành giá trị rỗng. Test: `TestLoadChanPackHong` (nhiều ca khoá hỏng) [SUY RA].
2. [w-prov] `meta.go` bỏ kiểm `m.NumberKinds` đi kèm `ModeEvidenceAndExpert` ⇒ hai cơ chế S9 chạy chồng. Test: `TestCheDoTraLoiTrongPack` (ca "chạy chồng number_kinds").
3. [w-prov] `pack.go` bỏ kiểm "mẫu không có nhãn" của `expertTemplates` ⇒ câu ý nghề giao KHÔNG nhãn. Test: `TestCheDoTraLoiTrongPack` (ca "khuôn không có nhãn").
4. [w-prov] `meta.go` `readPrompt` cho tệp lời dặn nằm ngoài thư mục pack ⇒ đổi lời dặn mà `pack_version` không đổi. Test: `TestLoiDanS8LaDuLieuPack`.

**intelligence/models**
1. `caller.go:59` bỏ `!retry` ⇒ 4xx cũng thử lại. Test: `TestMessagesThuLai` (Messages dùng vòng riêng; test của `caller` qua `TestEmbeddings/TestRerank`) [SUY RA].
2. `chat.go:65` thu hẹp `tagRe` bỏ nhánh ký tự toàn khổ ⇒ chèn thẻ giả vào bằng chứng. Test: `TestBocBangChung`.
3. `embed.go:172` bỏ `len(d.Embedding) != e.Dim` ⇒ vector sai chiều vào kho. Test: `TestEmbeddings`.
4. [w-prov] `caller.go` `rejected()` đổi 402/403 trở về `FaultCode` ⇒ `transientThirdParty` thành sai vì nhãn đổi, và log "TÀI KHOẢN" không bắn. Test: `TestChatGateway` (hàng 402/403), `TestMessagesGateway` (hàng 403).
5. [w-prov] `che_do.go:60-61` copy thêm `Value/Source/Subject` của model vào `Claim` ⇒ ý có thể mang giá trị có kiểu. Test: `TestYCoKieuPhanTich`.
6. `caller.go:49` đổi timeout 60 s thành 1 s, hoặc `messages.go:167` 600→1 s ⇒ **LỖ: không test nào bắt** (grep `600|Timeout` trong `messages*_test.go`, `chat_test.go`: 0 kết quả).

**observability/traces**
1. `trace.go:90-93` bỏ clamp `u > 0` ⇒ `Unaccounted` có thể âm khi chặng song song. Test: `TestUnaccountedPhoiKhoangTrong`.
2. `record.go:106-110` đưa `outcome` lên trước `verdict` trong `firstDiffOrder` ⇒ hồi quy ở S8/S9 bị chỉ nhầm S6. Test: `TestSoHaiLuotThatKiemTruotChiS9`, `TestFirstDifferentStep`.
3. `decision.go:131` thiếu `&w.Respond` trong `apply` ⇒ S10 lọt cả che lẫn trần. Test: `TestMoiChangPhuDuChangCuaWhy` (tên nói phủ mọi chặng).
4. `sanitize.go:28` bỏ `token|` khỏi `secretKeyWords` ⇒ `token=…` lọt vào vết. Test: `TestSanitizeCheBiMat`.
5. `step.go:397-408` gỡ nhánh "route cần model mà không có span generate" ⇒ vết kể model đã diễn đạt khi chưa gọi (sai P10). Test: `TestVetThoatSomRAGTruyXuatRong`, `TestVetThoatSomKhongNuotLuotCoGoiModel`.
6. `decision.go:187` bỏ `add("answer", …)` khỏi `Diff` ⇒ `Replay` không phát hiện câu trả lời lệch. Test: `TestDiffMoiChang`; và `tenants/construction/construction_test.go:543-545` (`diff == {"route","answer"}`).

**reliability/validation**
1. `numeric.go:68` bỏ `joinedBefore/joinedAfter` trong `maskWhole` ⇒ `ignore` cắt giữa một số lớn hơn. Test: `TestFidelityIgnoreKhongCatGiuaMotSo`, `TestFidelityIgnoreBoLanTronVen`.
2. `binding.go:142` bỏ so tổng giá trị claim với tổng bằng chứng ⇒ claim sai số vẫn qua. Test: `TestBindClaimsSaiDungMotChieu` (ca "giá trị").
3. `knowledge.go:114` bỏ `properNameStart` ⇒ chặn oan "Khối Kế hoạch". Test: `TestForbidUnitWords`, `TestTrangTriChiBoQuaKhiSoCoDangLuong`.
4. `subject.go:53` đổi `!shareSubject` thành `shareSubject` ⇒ đảo điều kiện SUBJECT_MISMATCH. Test: `TestSubjectsBangChanTri`.
5. [w-prov] `y_co_kieu.go:35` bỏ `HasNumber` ở nhánh `ClaimExpert` ⇒ ý nghề mang số lọt. Test: `TestTypedClaimsCaAm`, `TestCheDoMoiKienThucNgheCoSoChanCaCau`.
6. [w-prov] `y_co_kieu.go:174` bỏ điều kiện `measure(i)` khỏi luật "không"/"tư" ⇒ chặn oan mọi câu phủ định "không…". Test: `TestTypedClaimsKienThucNgheKhongSo` (câu phủ định hợp lệ) [SUY RA từ tên].
7. [w-prov] `kinds.go:415` bỏ "kết quả trùng một toán hạng" ⇒ "30 độ × 1 = 30 độ" được nhận là số tính ra. Test: **tên test nhắc mẫu này ở comment `y_co_kieu_test.go:87` (kiểu `tinh_ra`) và `loai_so_test.go` — chưa thấy ca `× 1 = ` trực tiếp ở `TestLoaiSoCaAm`** [grep `× 1 =` chỉ ra 1 dòng, ở `y_co_kieu_test.go:87`, thuộc chế độ khác]. Ghi là "chưa tìm thấy test", cần mở `loai_so_test.go:107-182` kiểm [mới nghi LỖ].
8. [w-prov] `kinds.go:411-413` bỏ kiểm "phép tính không trọn" ⇒ "(2 + 3) × 4 = 20" được nhận. Test: `TestLoaiSoCaAm` (ca "phép tính không trọn", `loai_so_test.go:178`).

---

## 6. Nợ / bất thường

**Đã chứng minh (đọc mã + lệnh grep đã chạy; chưa chạy thử)**
- **D1. Lời khai "chờ cổng LLM tới 10 phút" không thành sự thật cho vai ANSWER.** `[w-prov] cmd/eais/app.go` đặt `answerBudget = 600 s` (`:611`, comment "chủ dự án 02/11") và `server.go:65` `askTimeout = 660 s`; nhưng `Answerer` = `Chat` dựng `caller{Provider, MaxRetries}` KHÔNG Client (`[w-prov] chat.go:41`) ⇒ `caller.post` dùng `http.Client{Timeout: 60s}` (`caller.go:49`, không đổi ở w-prov). Một lần gửi bị cắt ở 60 s, `Client.Timeout` ⇒ `KindTimeout` ⇒ thử lại (`MaxRetries` mặc định 2) ⇒ tối đa ≈ 3×60 s + backoff, rồi `answerFallback` rơi về trích nguyên văn. Cái đổi 60→600 s là ở `messages.go:167`, giao thức Messages mà ứng dụng KHÔNG dùng (grep: chỉ `NewRewriter/NewAnswerer/NewEmbedder/NewReranker` ở `app.go:140,155,205,211`). Không test nào bắt (§5 mục models 6). Cách kiểm: dựng `httptest` chậm 61 s qua `NewAnswerer` rồi gọi `Generate`.
- **D2. `Evidence()` và `answerKnowledge` dùng bộ cờ khác nhau cho "ngữ cảnh trả lời".** `[w-prov] evidence.go:32-33` đặt `WholeTables, TableSlots, AdjacentChunks, Answer`; `[w-prov] ask.go:754-756` chỉ đặt `WholeTables` và `Answer`. Pack khai `table_slots`/`adjacent_chunks` ⇒ `/v1/evidence` (cầu chat) thấy thêm bảng/đoạn kề mà `/v1/ask` không thấy ⇒ cùng câu hỏi, hai ngữ cảnh khác nhau. Không test nào đối chiếu hai đường [grep không thấy test so `Evidence` với `Handle`].
- **D3. `models.Decide` (112 dòng) chưa nối vào đâu.** grep `NewDecider|\.Choice\(|\.Propositions\(` ngoài `decide.go`, test: 0 kết quả ở main; w-prov không có nơi gọi mới. Mã chết trong ứng dụng; còn trong test.
- **D4. `keyRing` (nhiều khoá luân phiên) chỉ áp EMBED/RERANK.** `[w-prov] embed.go` `ring()` chỉ gọi trong `NewEmbedder`/`NewReranker`; `NewAnswerer`/`NewRewriter` dùng thẳng `c.APIKey`. Comment của `keyRing` nói chung "API_KEY nhiều khoá cách nhau bằng dấu phẩy" nên đặt `EAIS_ANSWER_API_KEY=k1,k2` sẽ gửi chuỗi `Bearer k1,k2` nguyên văn.
- **D5. Comment lệch mã ở `ask.go:1038-1039` (main):** đoạn "versionNotice nói rõ cho người hỏi khi…" đứng trên hàm `hybridKnowledgeError` (dòng 1040-1041); `versionNotice` thật có comment riêng ở `:1047`. Hai comment cho một hàm, một hàm bị nhầm comment.
- **D6. Tên tệp tài liệu của tenant tham chiếu nằm trong comment của lõi dùng chung:** `[w-prov] core/tenant/meta/meta.go` (comment của `WholeTables`) và `ask.go:1743` ("Pack construction") nhắc tenant cụ thể trong `core/` — trái tinh thần CLAUDE.md §16/P6 (không mang tên tenant vào lõi), dù chỉ là comment, không phải nhánh mã. Không báo mã tài liệu cụ thể ở đây.
- **D7. Nợ tự khai còn mở (không phát hiện mới, ghi lại để lò luyện khỏi dò lại):** `step.go:315-319` (S6 LỆCH khi xung đột hợp lệ — 43,6% lượt RESOLVED theo người soát vòng 1, chưa đo lại), `why.go:497-500` (Sanitize 5 lần/bản nháp, chưa đo cả `Handle`), `sanitize.go:36-58` (mẫu che không phủ bí mật trần có khoảng trắng, JSON lồng, mảng…), `sanitize.go:14-22` (không luỹ đẳng trên một số chuỗi ngắn), `subject.go:23-28` (đoạn nêu cả hai đối tượng coi như khớp), `models.go:51-52` (`Extractive` nối phần tiếp mang lượng có thể bị S9 chặn cả câu), `hoi_thoai.go:196` (rào số chỉ so chữ số), `ask.go:972` (ngày hỏi lấy ở CUỐI mốc).
- **D8. Móc test nằm trong struct sản xuất:** `ask.go:87-96` (`noWhy`, `beforeDecision`, `afterDecision`). Chỉ test trong gói đặt, nhưng nằm trong kiểu xuất khẩu `Ask` (trường không xuất).

**Mới nghi (kèm cách kiểm)**
- **M1. Ý `bang_chung` chỉ được kiểm id tồn tại + số/mã, KHÔNG kiểm chữ của ý có nằm trong đoạn được dẫn.** Mô hình dán `kind: bang_chung` + `evidence_ids` hợp lệ lên một lời khuyên chung không số ⇒ `Bound` đạt (`knowledge.go:322-330`), `TypedClaims` ⇒ `Fidelity` chỉ bắt số/mã (`y_co_kieu.go:31-33`) ⇒ câu giao ghép `Theo <nguồn>: …` (`che_do.go:28`) và trích dẫn ý đó (`ask.go:946-949`). Đây cũng là điểm yếu của chế độ cũ (một claim cho cả câu), nhưng chế độ mới đặt NHÃN "Theo <tài liệu>" vào chữ do model tự viết. Cách kiểm: dùng `cheDoAsk(t, true, []contracts.Claim{yBC("Nên khuấy từ từ.")}, "Đoạn nói về chuyện khác hoàn toàn.")` rồi mong đợi `Resolved` có trích dẫn.
- **M2. Cổng `AsksNumber` đọc `askedText(ctx)` và `in.Raw` nhưng không đọc các VẾ `parts` của câu nhiều ý.** `answerParts` (`ask.go:894-897`) gọi lại `answerKnowledge` với `in` của từng vế; mỗi lần cổng vẫn xét `askedText(ctx)` (cả câu gốc) nên không thể lọt nếu số ở vế khác — cổng đúng; ghi lại vì chưa có test riêng cho "chế độ mới + câu nhiều ý có một vế mang số" (grep `answerParts` trong `che_do_test.go`: 0). Cách kiểm: viết ca hai vế, vế một không số, vế hai có số.
- **M3. `typedBody` ghép ý `bang_chung` bằng khoảng trắng đơn rồi `ForbidUnitWords`/`Subjects` chạy trên chữ đã ghép,** nhưng `citations` dùng `src` (đã lọc) còn `Subjects` dùng `draft` (chưa lọc, `ask.go:939` so với `:947-949`): đoạn do ý NGHỀ ghi id vẫn đi vào `cited` của `Subjects` ⇒ có thể chặn oan hoặc che nhầm. Cách kiểm: ý nghề ghi id của đoạn "sai đối tượng" trong pack có `exclusive_subjects`.

---

## 7. Chưa đọc / không chắc

- Không chạy bất kỳ test/build nào ⇒ mọi dòng "test X nên đỏ" ở §5 là dự đoán đọc-tên-và-lướt, không phải kết quả chạy. Cách kiểm: `go test ./core/... ./intelligence/models/... ./observability/traces/... ./reliability/validation/... -run <Tên>` kèm đột biến bằng bản sao (không `git checkout`).
- Tệp test (trừ `core/pipeline/che_do_test.go`, 367 dòng) chỉ lướt tên + vài đoạn (`fault_test.go:53-85`, `ask_test.go:16-45`, `viet_lai_test.go:225-250,356-394`). Không đọc thân `traces/*_test.go` (25 tệp, 122 test) ngoài tên.
- `router.Route`, `entityresolution.*`, `intent.Classify`, `rag.Semantic.Retrieve` toàn phần, `pgstore` — thuộc nhóm khác; chỉ đọc đoạn `rag/semantic.go:100-230` để xác nhận chỗ gọi EMBED/RERANK và đường lỗi, và `cmd/eais/app.go:120-348,540-669` để xác nhận chỗ dựng/bọc.
- Tệp w-prov SỬA không được Read lại trọn; dựa vào `git diff HEAD` (đã in đủ hunk của 24 tệp thay đổi trong 8 package). Nếu `git diff` bỏ sót hunk nào (ví dụ tệp chỉ đổi quyền) thì sổ cái w-prov thiếu — kiểm: `git -C w-prov diff HEAD --stat -- <8 package>` (đã chạy: 24 tệp, 821 dòng thêm, 77 dòng xoá).
- Chưa kiểm hành vi đồng thời của `MemoryHistory` (mutex) và `keyRing.n atomic` dưới tải; chưa đo bất cứ độ trễ nào (kể cả D1: 60 s là đọc mã, chưa đo).
- `Sanitize` tính chất luỹ đẳng/độ phủ: lấy lại số liệu tự khai trong comment của chính mã (`sanitize.go:14-22`), KHÔNG tự đo.
- `core/policy` không có test trong package: chưa liệt kê hết test gián tiếp (router, execution/commands, cmd/eais/auth). Cách kiểm: `grep -rn "policy\.Policy\|\.Holding(\|\.InScope(" --include=*_test.go`.
