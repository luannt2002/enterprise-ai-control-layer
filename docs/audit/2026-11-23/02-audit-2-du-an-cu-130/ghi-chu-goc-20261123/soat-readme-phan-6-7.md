KET-LUAN: KHONG-DAT

# Soát PHẦN VI + VII của README (dòng 337–679)

Tệp được soát: `/home/luannt/application/opensource/audit-ai-flow-enterprise/README.md`. Người soát chỉ đọc. Mọi phép chạy thử đều chạy trên bản chép trong scratchpad (`rbcopy/`, `wgcopy/`), không chạy trên cây được soát.

Viết tắt đường dẫn (gốc `/home/luannt/application/opensource/audit-ai-flow-enterprise/`):
- `WG/` = `admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/`, `WGS/` = `admin_workgpt_dev/workgpt_master_ragbot/src/`, `WGR/` = `admin_workgpt_dev/workgpt_master_ragbot/`
- `RG/` = `ragbot/src/ragbot/`, `RGR/` = `ragbot/`
- Cột HEAD: so bằng `git show 001fdc7:<tệp>` trong `/home/luannt/application/opensource/workgpt_master_ragbot`. Không so với cây làm việc, vì cây đó có 8 thay đổi chưa commit. "đúng" = khẳng định cũng đúng ở HEAD; "khác" = HEAD khác (ghi lý do); "không có" = tệp hoặc tính năng không có ở HEAD; "—" = khẳng định về ragbot.
- `src/` của ragbot trùng với repo `/home/luannt/application/opensource/ragbot` HEAD 23d9006. Đã kiểm bằng `diff -rq -x __pycache__`: không có khác biệt.

Lý do KHONG-DAT: trong 152 khẳng định kiểm được, chỉ 121 là ĐÚNG hoặc LỆCH DÒNG (79,6%, dưới ngưỡng 95%). Có 6 khẳng định SAI, trong đó 2 thuộc mục bảo mật (#74, #123).

## 1. Trục yêu cầu: bảng khẳng định

Mức chấm: Đ = ĐÚNG · S = SAI · MP = MỘT PHẦN · LD = LỆCH DÒNG (nội dung đúng, sai dòng hoặc tệp) · KKĐ = KHÔNG KIỂM ĐƯỢC

### Đầu PHẦN VI và 6.1 (README 337–368)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 1 | workgpt dùng NestJS 11 + Prisma + pgvector | Đ | `WGR/package.json:32` `"@nestjs/core": "^11.1.9"`, `:39` prisma | đúng |
| 2 | ragbot dùng Python 3.12 + FastAPI + LangGraph | Đ | `RGR/pyproject.toml:6,12,30` | — |
| 3 | "LangGraph 32-step" | Đ | `RGR/RAGBOT_STEP_PIPELINE.md:4` "maximum 32 step" | — |
| 4 | "5.907 unit tests" | KKĐ | Không có nguồn nào ghi 5.907. Đếm tĩnh được 6.499 hàm `def test_` trong `RGR/tests/unit`. pytest không chạy được vì thiếu pydantic (luật cấm cài thêm) | — |
| 5 | Chạy trên server `10.0.1.130`, khoảng 200 bot | KKĐ | Là dữ kiện hạ tầng, không có trong code | — |
| 6 | Mermaid WG3: "Atomic Dedup tại ToolExecutor (doc_email_log, zalo_handoff_log, crm_sync_logs)" | MP | Chỉ `doc_email_log` claim nguyên tử trong ToolExecutor (`WG/services/tool-executor.service.ts:221-224`). `zalo_handoff_log` kiểm rồi mới làm, ở `WG/services/chat.service.ts:1141-1143`, và chỉ ghi log SAU khi đã gửi lời mời (`tool-executor.service.ts:117-131`). `crm_sync_logs` chống trùng bằng Map tuần tự + SELECT (`WG/services/lead-sync.service.ts:72-111`) | đúng (cùng bản chất) |
| 7 | WG4: cron self-review chạy đêm, mở ticket Devsheet chờ người duyệt | Đ | `WG/services/self-review.service.ts:4-10,37-76` | đúng |
| 8 | RB3: Cliff min_keep=3 + hợp Top-2 retrieval | Đ | `RG/shared/constants/_01_http_db_client_construction_.py:170,177`; `RG/orchestration/nodes/rerank.py:482-508` | — |

### 6.2 (README 372–382)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 9 | Sự cố zalo_handoff/QR có ghi ở CHANGELOG, MR 37 và 38 | Đ | `WGR/CHANGELOG.md:199-215` | đúng (`CHANGELOG.md:5`) |
| 10 | Model `gpt-4.1-mini`, câu bot "Dạ em đã nhắn bạn chuyên viên kết bạn Zalo…" | S | CHANGELOG chỉ ghi "bot HỨA nhờ nhân viên liên hệ" (`CHANGELOG.md:210-211`), không nêu model nào. `grep` câu trích dẫn trên toàn repo: 0 kết quả. Chi tiết này là bịa | như audit |
| 11 | Model nhỏ dán link hoặc markdown QR dù prompt đã dặn | Đ | `CHANGELOG.md:205-207` | đúng |
| 12 | 4 nghiệp vụ (lead, email, zalo, QR) do code tự quét tín hiệu rồi kích hoạt, không phó mặc `tool_choice` | MP | Lead, email và zalo đúng là tất định (`chat.service.ts:564,569,1088`). QR thì KHÔNG: tool thanh toán vẫn do LLM gọi; code chỉ đính ảnh theo kết quả tool và gỡ link (`chat.service.ts:767-787`) | đúng (`:522`, `:735`) |
| 13 | `INSERT INTO doc_email_log … ON CONFLICT (bot_uid,email) DO NOTHING RETURNING id` nằm trong `ToolExecutorService.execute()` (212-239) | Đ | `tool-executor.service.ts:177,212-239` | đúng |
| 14 | Cả đường LLM lẫn đường tất định đều đi qua `execute` | Đ | `chat.service.ts:1104-1107` | đúng |
| 15 | Luồng đến sau nhận `success:true`, "đã gửi trước đó" | Đ | `tool-executor.service.ts:225-231` | đúng |

### 6.3 (README 386–403)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 16 | Có tài liệu `08-flow-graph.md` và `09-ai-flow-authoring-guide.md` | Đ | `WG/docs/` có cả hai tệp | không có (cả hai không có trong HEAD; 08 chỉ là tệp untracked) |
| 17 | Cấm 2 `ai_call` trên cùng đường chạy; cho phép nếu nằm trên nhánh loại trừ | Đ | `WG/pipeline/graph/graph-validator.ts:335-354` (`canReach`) | đúng (`:344`) |
| 18 | Cấm vòng lặp; lặp thì dùng `foreach` có `maxItems`/`concurrency` | Đ | `graph-validator.ts:292-298`; `WG/pipeline/executors/foreach.executor.ts:19-20,68` | đúng |
| 19 | `condition` sai chỉ bỏ qua đúng node đó; muốn cắt nhánh phải dùng `if`/`switch` | Đ | `WG/docs/08-flow-graph.md:94,110` | không có |
| 20 | `transformer.required` làm hỏng step khi thiếu dữ liệu bắt buộc | Đ | `WG/pipeline/executors/transformer.executor.ts:93-111` | đúng |
| 21 | Benchmark 7425×49: 1008 ms, 1429 ms / 6,2 MB / 62 ms / 28,7 MB, 468 ms / 6 ms | Đ | `CHANGELOG.md:17-29` | khác (HEAD không có mục 23/09) |
| 22 | Đệm hàng tiêu đề 5 phút | Đ | `WG/pipeline/executors/google-sheets-read.executor.ts:52` | đúng |
| 23 | Khoá cứng `FORMATTED_VALUE` | Đ | `google-sheets-read.executor.ts:263` | đúng (`:261`) |
| 24 | Filter có giá trị rỗng trả 0 dòng, khác n8n | Đ | `google-sheets-read.executor.ts:88-89,508`. Câu "toàn bộ bảng của mọi khách hàng" là phóng đại; CHANGELOG chỉ nói "trả cả sheet" | đúng (`:506`) |
| 25 | safe-eval không đưa Object/JSON/Math của host vào sandbox; có lối thoát `Object.constructor("return process.version")()`; dữ liệu qua JSON round-trip | Đ | `WG/pipeline/safe-eval.ts:8-15,30-43,76-78`. Ý "lấy được OPENAI_API_KEY" là suy ra, code không ghi | đúng |
| 26 | `db_query` dùng role PostgreSQL chỉ đọc | MP | Chỉ khi đã đặt `PORTAL_READONLY_DATABASE_URL`. Chưa đặt thì chạy bằng kết nối chung, chỉ còn transaction READ ONLY (`WG/pipeline/executors/db-query.executor.ts:46-48,71-85`) | không có |
| 27 | `db_query` chặn ghi/DDL, cấm `SELECT *` trên bảng nhạy cảm, lọc cột cấm; tệp `db_query_readonly_role.sql` | LD | Nội dung đúng (`WG/pipeline/db-query-guard.ts:11-12,29-35,258-266`). Tên tệp thật là `WGR/sql/2026-11-20_db_query_readonly_role.sql` | không có |

### 6.4 (README 407–424)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 28 | `number_format.py` dùng chung cho ingest và query | Đ | `RG/shared/number_format.py:1-8`; nơi gọi `RG/shared/document_stats.py:302`, `RG/shared/query_range_parser.py:217` | — |
| 29 | "Vết sẹo ghi ở đầu file": khách hỏi "dưới 700.000" thì ra `price_max=700` | MP | Docstring chỉ ghi giả định "otherwise … price_max=700 never matches 700000" (`number_format.py:5-8`), không có ca "dưới 700.000". Chạy thật: "dưới 700.000" ra 700000 | — |
| 30 | `_TR_COMPOUND_RE`: "1tr499" → 1.499.000 | Đ | Chạy thử: `'1tr499' -> 1499000` | — |
| 31 | Có hậu tố thì dấu là thập phân: "1,5 triệu", "4.5k" | Đ | Chạy thử: 1500000, 4500 | — |
| 32 | Hậu tố `ngàn`/`đồng` được hiểu đúng (README nêu đích danh bài toán "4 ngàn") | **S** | Chạy thử: `'4 ngàn' -> 4`, `'dưới 500 ngàn' -> price_max=500`, `'từ 300 ngàn đến 500 ngàn' -> 300..500`. Nguyên nhân: `_DIACRITIC_FOLD` thiếu `à` và `ồ` (`number_format.py:57-61`), nên `_SUFFIX_MULT.get('ngàn')` trả None và parser rơi về số trần. "đồng" cho kết quả đúng chỉ vì hệ số của nó bằng 1 | — |
| 33 | Quy tắc `_normalize_literal` (có cả 2 dấu; nhiều dấu giống nhau; 1 dấu + 3 chữ số = hàng nghìn, 1–2 chữ số = thập phân) | Đ | `number_format.py:94-136`. Chạy thử: 4.000→4000, 700,000→700000, 1.200.000→1200000 ("1.5" thành 2 vì kết quả được làm tròn ra đồng nguyên) | — |
| 34 | Sàn `min_value` loại số STT | Đ | `number_format.py:139-153`; `document_stats.py:302` (`DEFAULT_PRICE_MIN_VND=10_000`). Chạy thử: `min_value=1000` với "1" ra None | — |
| 35 | Trần loại timestamp 13 chữ số `2025122435548` | Đ | `number_format.py:142-146`; MAX=500_000_000. Chạy thử: ra None | — |
| 36 | `find_dropped_numbers` quét số ≥4 chữ số và phát cảnh báo | Đ | `number_format.py:221-254`; `RG/application/services/document_service/ingest_stages.py:873-883` (chỉ log). Chạy thử ra `['350000']` | — |

### 6.5 (README 428–460)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 37 | Mỗi dòng là 1 chunk, có header đi kèm | Đ | `RG/shared/chunking/csv_chunker.py:326-334` (chiến lược mặc định `table_csv`) | — |
| 38 | "Tuyệt đối không gom nhiều dòng vào 1 chunk" | MP | Chiến lược tuỳ chọn `table_dual_index` có gom cả bảng thành group chunk (`csv_chunker.py:357-430`; `RG/shared/constants/_11_table_csv_chunking_strategy.py:20-28`). Header/footer chunk cũng gom dòng mẫu (`csv_chunker.py:316-321`) | — |
| 39 | Bug xe-warehouse 2026-06-13: `2-R15 175/65`, 116 chunk, sửa bằng `_doc_table_header` | Đ | `csv_chunker.py:217-238` | — |
| 40 | Có 3 parser `parse_range_query`/`parse_list_query`/`parse_price_of_entity_query`, các ví dụ chạy đúng | Đ | Chạy thử: "dưới 2tr"→2e6; "từ 500k đến 2tr"; "đắt nhất"→max; "có bao nhiêu dịch vụ massage"→count; "Gói A giá bao nhiêu"→keyword | — |
| 41 | Router chuyển sang `stats_index` SQL thay vì vector | Đ | `RG/orchestration/nodes/retrieve.py:262-361`. Chỉ chuyển khi có repo, confidence ≥0.7, không có anchor cấu trúc, không decompose | — |
| 42 | Gán nhầm giá "0% (Impossible by construction)" | MP | Đường stats trả chunk tài liệu liên kết (`retrieve.py:242-245`) rồi đi thẳng tới generate (`RG/orchestration/nodes/routing.py:231-232`). Chính code còn có cổng chống bịa B-ROLEBLIND (`retrieve.py:363-367`). Không có số đo nào cho con số 0%, và parser còn bắt nhầm (#45) | — |
| 43 | Forensic 2026-06-05: "Thông tư 09/2020", `_DATE_OR_DOCNUM_TAIL_RE` | Đ | `query_range_parser.py:180-186,564-566`. Chạy thử ra None | — |
| 44 | `measure_unit_re` chặn "bao nhiêu bước/ngày" | Đ | `RG/shared/i18n.py:270-273`. Chạy thử ra None | — |
| 45 | Sàn `_MIN_BARE_PRICE_VND=1000`: số trần <1000 "luôn" không phải giá | MP | Sàn chỉ áp ở nhánh dưới/trên (`query_range_parser.py:576`). Nhánh "từ X đến Y" và "khoảng X" (`:212-243`) không có sàn. Chạy thử: "phòng cho từ 3 đến 5 người giá sao" ra giá 3..5 (conf 0.9); "khoảng 5 người" ra 5..5 (conf 0.75); "Nghị định 15 từ 2020 đến 2023" ra 2020..2023 | — |
| 46 | `classify_answer_numbers` chia 3 loại, lọc URL và hotline | Đ | `RG/shared/numeric_fidelity.py:60-86,98-176`. Chạy thử: 26.000.000 và 0909.999.999 đều ra unsupported | — |
| 47 | grounded khớp theo giá trị tiền (1.242.000đ = 1242000) | Đ | Chạy thử: "1000000đ" với context "1.000.000" ra grounded | — |
| 48 | derived_valid = a+b hoặc abs(a−b) của 2 số có thật trong context | MP | Chỉ cộng/trừ từ những số mà CÂU TRẢ LỜI cũng nêu (`numeric_fidelity.py:141-157`). Chạy thử: "Tong hai goi la 3.000.000" ra unsupported | — |
| 49 | `detect_cross_row_misattribution` bắt lỗi trộn giá giữa các dòng | MP | Thuật toán đúng như mô tả (`numeric_fidelity.py:183-265`), nhưng token chỉ nhận ASCII `[a-z0-9/]` (`:176`). Chạy thử: "Goi Alpha gia 2.000.000" bị gắn cờ, còn "Dịch vụ Tẩy da chết giá 2.000.000" (giá của dòng khác) không bị gắn cờ | — |
| 50 | `detect_scope_overextension` "bắt ngay" lỗi phóng đại phạm vi | MP | Mặc định danh sách cụm từ rỗng nên hàm không làm gì (`RG/shared/constants/_14_anti_abuse_ip_rate_limit_hon.py:391`; `RG/orchestration/nodes/guard_output.py:353-367`). Chỉ seed cho 1 bot (`RGR/alembic/versions/20260708_claim_fidelity_observe_chinh_sach_xe.py:51-60`), ở chế độ observe | — |

### 6.6 (README 464–473)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 51 | Chương/Phần→H1, Mục→H2, Điều→H3, Khoản nằm trong Điều | Đ | `RG/shared/chunking/vn_structural.py:57-59` | — |
| 52 | Số La Mã đổi sang Ả Rập ở cả chiều ingest lẫn chiều query | Đ | `RG/orchestration/nodes/condense_question.py:50,103`; `ingest_stages.py:508` | — |
| 53 | Lọc bằng `LIKE '%Điều 56.%'`, không lấy nhầm Điều 561 | Đ | `vn_structural.py` (hàm `build_vn_structural_like_clauses`): `%{prefix} {num}.%`, `]%`, `,%`, ` >%` | — |
| 54 | Jina v3 trên 75 câu: P10 0.135, median 0.316, max 0.566 | Đ | `RGR/docs/master/15-O-anti-hallu-tuning.md:83-87` | — |
| 55 | Ngưỡng 0.40 cắt 75–91% | Đ | Cùng tệp `:90` ("giữ 9-25%") | — |
| 56 | Đặt `reranker_min_score_active=P10` (0.15 cho Jina) | Đ | Cùng tệp `:20,202-203`. Ghi chú: code lại mặc định 0.30 (`_01_http_db_client_construction_.py:140`) | — |
| 57 | `rerank_cliff_min_keep=3`, `rerank_retrieval_safety_n=2` | Đ | `_01_…py:170,177` | — |

### 6.7 (README 477–490)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 58 | Vụ spa-07, 3 migration 0154/0156/0158 sửa sai tầng, chunk 700.000 rớt ở retrieval | Đ | `RGR/CLAUDE.md`, mục "Lessons learned 2026-06-03" | — |
| 59 | Cổng CI Dual-Gate: Faithfulness ≥0.95, HALLU=0, Coverage ≥0.95 | MP | CLAUDE.md ghi faithfulness ≥0.9 và coverage <0.95 là blocker. CI thật dùng `--coverage-floor 0.80` (`RGR/.github/workflows/eval-gate.yml:73`). Không có cổng faithfulness 0.95 | — |
| 60 | Báo cáo 226 hạng mục | Đ | `RGR/program/EXPERT-STATE-REPORT.md:14,59` | — |
| 61 | RLS trên 20 bảng; app kết nối bằng `postgres` có `rolbypassrls` | Đ | `RGR/program/context/P1-C-PRESEED-multitenancy.md:11`; `EXPERT-STATE-REPORT.md:66` | — |
| 62 | `IngestQuotaService` không có nơi gọi (0-callsite) | Đ | `EXPERT-STATE-REPORT.md:85` | — |
| 63 | `message_feedback` "không có nơi nào gọi tới" | MP | Vế ghi vẫn đang chạy (`/feedback/thumbs`), chỉ vế đọc/học không có nơi gọi (`EXPERT-STATE-REPORT.md:73`) | — |
| 64 | `FAQCandidateService` 0-callsite; route không import vào `router.py` | Đ | `EXPERT-STATE-REPORT.md:73` | — |
| 65 | Hằng trong code lệch với `system_config` trên DB | Đ | `EXPERT-STATE-REPORT.md:89`; `RGR/STATE_SNAPSHOT.md:84` | — |
| 66 | self-review phân loại [KINH DOANH]/[HỆ THỐNG], tạo ticket, bot không tự sửa mình | Đ | `self-review.service.ts:4-10,37-54` | đúng |

### 7.1 (README 501–536)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 67 | `ContentModerationGuard` không làm gì: `void messageContent; return true;` (8-20) | Đ | `WG/guards/content-moderation.guard.ts:8-20` | đúng |
| 68 | Lý do ghi trong comment ngày 18/7 | Đ | Cùng tệp `:15-17` | đúng |
| 69 | Kiểm duyệt chuyển vào `chat.service.ts:321-334`, trả HTTP 200 và lưu lịch sử | MP | Số dòng đúng, có lưu lịch sử (`:325-327`). Nhưng mã HTTP thật là 201: `@Post()` không có `@HttpCode` (`WG/controllers/chat.controller.ts:28`), số 200 chỉ là trường `code` trong body. Lỗi moderation thì bỏ qua, coi như không bị gắn cờ (`:321` `.catch(() => ({ flagged: false …}))`) | khác (`:283`) |
| 70 | `ChatApiKeyGuard` nằm ở 32-94 | Đ | `WG/guards/chat-api-key.guard.ts:32-94` | đúng |
| 71 | Thiếu `RAGBOT_CHAT_API_KEY` thì guard cho qua hết (36-44) | Đ | `:35-44`; biến này là tuỳ chọn (`WGS/config/env.ts:52`). README còn đánh giá thấp phạm vi ảnh hưởng (xem mục bỏ sót B1) | đúng |
| 72 | `verifiedAdminJwt` ở dòng 74-87 | LD | `:75-87` | đúng |
| 73 | "dòng 79" có fallback `'default-secret'` | LD | Thật ra ở dòng 80 | đúng |
| 74 | "Nếu quên đặt `JWT_ACCESS_SECRET`, ai ký JWT bằng 'default-secret' đều qua được" | **S** | Không xảy ra được: `WGS/app.module.ts:28` `validate: validateConfig` cùng `env.ts:55` `JWT_ACCESS_SECRET: z.string().min(32)` làm app không khởi động; `WGS/modules/auth/strategies/jwt.strategy.ts:9-10` cũng ném lỗi. Fallback là code chết (vẫn nên xoá) | như audit (env.ts giống) |
| 75 | `chatinno-claim` không xác thực (99-107); controller không có guard | Đ | `WG/controllers/bankfeeds.controller.ts:15,99-107`. Guard toàn cục chỉ có `ThrottlerGuard` (`app.module.ts:64-67`) | đúng |
| 76 | `webhooks/bankfeeds` kiểm HMAC-SHA256 (line 52) | Đ | `bankfeeds.controller.ts:52`; `WG/services/bankfeeds.service.ts:228-235` | đúng |
| 77 | `inflightBySender.set` ở line 217 | Đ | `chat.service.ts:217` | khác (`:181`) |
| 78 | Tin 2 và 3 vào `queuedBySender` (ticket 1, 2) ở line 190, treo ở `prev.then` line 199 | Đ | `chat.service.ts:189-199` | không có (HEAD chưa có `queuedBySender`) |
| 79 | Tin 2 và 3 không chạm `DebounceService` lúc Tin 1 đang chờ, nên `messageCount=1` | Đ | `WG/services/debounce.service.ts:38-66` (cùng key bot:user); `chat.service.ts:198-216` | đúng (inflight vẫn chạy tuần tự) |
| 80 | Tin 2 thoát ở line 205 với 202 coalesced, trước khi được lưu DB; Tin 3 gộp "Tin2\nTin3", lưu 1 bản ghi rồi lại chờ debounce | Đ | `chat.service.ts:203-211`; controller trả 202 (`chat.controller.ts:90-92`) | khác (HEAD chạy riêng từng tin) |
| 81 | Kết luận: step debounce mất tác dụng gộp tin | Đ | Suy ra từ #79–80 | đúng |
| 82 | `searchDocuments` luôn truyền `query` làm keyword (329-335) | Đ | `tool-executor.service.ts:329-335` | đúng |
| 83 | Nhánh hybrid ORDER BY theo biểu thức similarity (117-159) | Đ | `WG/prisma/ragbot-prisma.service.ts:117-158` | đúng |
| 84 | HNSW không được dùng khi ORDER BY là biểu thức, Postgres phải quét theo bot_id | KKĐ | Lập luận khớp code, nhưng là khẳng định về hành vi planner của pgvector: không có DB để EXPLAIN, không có tài liệu pgvector trên máy để trích. Thêm: `schema.prisma:93` khai `Unsupported("vector")` không có số chiều | đúng (schema giống) |
| 85 | Nhánh pure vector (171-183) không bao giờ được gọi từ chat hay AI Assist | Đ | Mọi nơi gọi đều truyền query: `tool-executor:329`, `WG/services/assist.service.ts:156`, `WG/services/call-qc.service.ts:271`. Chỉ rơi vào pure khi query không có từ nào ≥2 ký tự (`ragbot-prisma.service.ts:119-121`) | đúng |

### 7.2 C/D (README 542–573)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 86 | `buildInitial` 141-192: đọc `zalo_workgpt_user_chat`, tối đa 30 tin, `gpt-5.6-luna`, temp 0, vision avatar | Đ | `WG/services/customer-profile.service.ts:20,141-192,151,166,218-225` | khác dòng (`:132`) |
| 87 | `BUILD_TIMEOUT_MS=8000`; quá hạn thì build tiếp ở nền | Đ | `:85,123-134` | đúng (`:81`) |
| 88 | `maybeUpdateAfterTurn` 306-452, 7 tín hiệu, `UPDATE_EVERY_N_MSG=10` | Đ | `:306-449,314-337,86` (8 điều kiện; README gộp custom và core làm một) | khác dòng (`:296`) |
| 89 | `extractSalesCore` tách thành 2 lời gọi song song (đo 09/11) | Đ | `:378-380,496-516` | không có |
| 90 | `mergeSalesCore`: cờ `khach_xin_dung` chỉ đổi một chiều | Đ | `WG/sales-core/profile-v2.ts:65,128` | không có |
| 91 | `deriveStage` nằm trong `sales-core/strategy-v2.ts:76-183` | LD | `deriveStage` thật ở `customer-profile.service.ts:598-610`; enum giai đoạn ở `:59,78` | không có |
| 92 | `decideStrategyV2` + `detectTurnSignal` với 4 tín hiệu | Đ | `WG/sales-core/strategy-v2.ts:36-49,76-87` | không có |
| 93 | Khách hỗ trợ/khiếu nại thì không chào bán; `so_lan_cut>=2` thì dừng | Đ | `strategy-v2.ts:96-106` (là chỉ dẫn trong prompt, code không cưỡng chế) | không có |
| 94 | Followup chạy mỗi 5 phút, `claude-sonnet-5-5` qua `createAnthropicNativeClient` | Đ | `WG/services/sales-followup.service.ts:56,64,107` | không có |
| 95 | 7 điều kiện lọc (89-149): giờ nghỉ 21–8, mua, im ≥30', trong hôm nay và <23h30, chat_jobs USER, STOP_RE, tối đa 3 lần ở mốc 30'/3h/20h và <6 lần/7 ngày | Đ | `:24-25,89-91,119-124,129-148` | không có |
| 96 | `UPDATE sales_followups … replied_at` (78-82) | Đ | `:78-82` | không có |
| 97 | `inflightByKey` 72-83 chống tạo lead trùng | Đ | `lead-sync.service.ts:68-83` | đúng |
| 98 | 6 enricher theo đúng thứ tự (50-57); `fbcheck_psid_pending` + cron 30'; AbmsLookup PATCH giữ owner | Đ | `lead-sync:50-57`; `WGS/cron/cron.manager.ts:82-85`; `WG/lead/enrichers.ts:150-161` (AbmsLookup là opt-in, `LEAD_ABMS_LOOKUP=1`) | đúng |
| 99 | `handleClaim` 256-358 kiểm whitelist và `abms_users_cache` | Đ | `:256-303`. Whitelist rỗng thì cho tất cả (`:288-291`) | đúng |
| 100 | Claim nguyên tử `… claimed_by IS NULL RETURNING … age_sec`, có lý do múi giờ | Đ | `:313-320` | đúng |
| 101 | Cửa sổ 15'; sau đó `transferOwner` + `editMessageText` | Đ | `:278-285,334-351` | đúng |
| 102 | Biên số tiền 500k–200tr; extension sàn 20k | Đ | `bankfeeds.service.ts:67-69,102-103` | đúng |
| 103 | `renderQrPng` 202-217, `PAY_QR_BANK=vcb`, `vietqr-emv.util.ts` | Đ | `bankfeeds.service.ts:200-217`; `WG/services/vietqr-emv.util.ts:45-46` | đúng |
| 104 | `provisionPaidOrder` 349-468 gồm 4 bước + hoá đơn ABMS | Đ | `bankfeeds.service.ts:349-467` | đúng |
| 105 | Chỉ provision sau khi đã kiểm HMAC | Đ | `bankfeeds.controller.ts:52-81` | đúng |
| 106 | Portal payment: endpoint internal, `portal_package`, idempotent theo history_id, `X-Payment-Secret`, retry [2000, 5000], nhả `provisioned=false` rồi trả 502 | Đ | `WG/services/portal-payment.service.ts:52,76-81,144-197`; `bankfeeds.controller.ts:62-69`. Nhả cờ với mọi lỗi; chỉ lỗi retryable mới được thử lại | đúng |
| 107 | `consume` 50-83 cộng nguyên tử; trừ ví `balance>=charge`; ghi `ai_wallet_tx`; hết tiền thì hoàn `used`, `blocked+1`, `allowed:false` | Đ | `WG/services/usage.service.ts:50-83,109-117` | đúng |
| 108 | Snapshot `quota_month`/`overage_price`, đệm RAM 5' | Đ | `usage.service.ts:3-4,17` | đúng |

### 7.2 E/F/G (README 575–605)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 109 | "10 Controllers" Assist | **S** | `ls WG/controllers` có 11 tệp `assist-*.controller.ts`, chưa kể `call-knowledge.controller.ts` | như audit (HEAD cũng 11) |
| 110 | Assist đi qua gateway nội bộ `qwen3.8-nothink`, "miễn phí hoàn toàn" | MP | Chỉ khi đã đặt `ASSIST_LLM_BASE_URL`/`KEY`; thiếu thì dùng OpenAI trả phí `gpt-4.1-mini` (`assist.service.ts:55-69`) | đúng |
| 111 | `kbCandidates` 148-167: lấy `limit*4`, ngưỡng ≥0.35 hoặc exact, khử trùng sau khi bỏ `--- Dòng N ---` | Đ | `assist.service.ts:48,148-167` | đúng |
| 112 | Trả lời cuộc gọi 339-389: ngân sách 3,5s, timeout 3200ms, 4 đoạn KB, ≤45 từ | Đ | `:339-367` | đúng |
| 113 | `cleanCallAnswer` 20-27, chạy tiếp qua `LeakGuard` | Đ | `:20-27,371-373` | đúng |
| 114 | call-qc: `MAX_RUNNING=3`, 115s, spk1/spk2, chunk 6000, `CHUNK_CONCURRENCY=3`, glossary, đối chiếu KB, 7 tiêu chí | Đ | `call-qc.service.ts:47-50,67,88,96,271`; `WG/services/call-qc.util.ts:61-67` | đúng |
| 115 | Snapshot `pg_stat_statements` mỗi giờ vào `db_perf_snapshot` | Đ | `WG/services/db-advisor.service.ts:8,30-46` | đúng |
| 116 | "7 nhóm bệnh" kèm ngưỡng | MP | Các ngưỡng đều đúng (`:21,190,211,227,242,275,285`), nhưng có 9 loại: thêm `idle_tx` và `connections` (`:291,295`) | đúng |
| 117 | `PREPARE` + `EXPLAIN EXECUTE` + `force_generic_plan`, READ ONLY, 5s | Đ | `:331-341` | đúng |
| 118 | AI đề xuất `CREATE INDEX CONCURRENTLY` | Đ | `:4,138` | đúng |
| 119 | Nút khoá: chỉ kéo được `position`; các trường type/name/config/condition/onError/passToAI/joinMode/disabled bị khoá; trả `locked_node_ids` | Đ | `WG/customer-flow/customer-flow.policy.ts:116,146-158`; `WG/customer-flow/customer-flow.service.ts:89` | đúng |
| 120 | 4 loại node cơ bản + node theo tiện ích; cấm code/debug/branch; tối đa 40 node | Đ | `policy.ts:13-14,19,25-32` | đúng |
| 121 | `ADMIN_ONLY_FIELDS` gồm model/temperature/maxIterations/includeWebhookData | Đ | `policy.ts:16-18` | đúng |
| 122 | `checkSafeExpression` 52-106, `TOKEN_RE`, 8 biến gốc, 6 hàm chuỗi | Đ | `policy.ts:36-37,45,52-106` | đúng |
| 123 | Validator "chặn đứng toàn bộ constructor, __proto__, Function…" | **S** | Chạy thử trên bản chép: `data['\x63onstructor']['\x63onstructor']('return 1')()` được trả `null` (hợp lệ); `data['constructor']` cũng `null`. Nguyên nhân: so chuỗi thô trước khi giải escape (`policy.ts:96-100`), và `(` đứng sau `]` không bị chặn (`:89-92`). Lớp 2 vẫn giữ: tái tạo vm cùng option `codeGeneration.strings=false` (`safe-eval.ts:76-78`) thì ra EvalError | như audit |
| 124 | Hook `/api/v2/workflows/hooks/:key`, dữ liệu ở `data.trigger.{body,query,headers,method}` | Đ | `WGS/modules/system-workflow/controllers/workflow-hook.controller.ts:2,16-57`; `system-workflow.service.ts:3-7` | đúng |
| 125 | 2 chế độ `last_node`/`immediate` | Đ | `system-workflow.service.ts:23-24,307` | đúng |
| 126 | Rate limit 120/phút theo key+IP, 600/phút theo IP, chặn trước khi chạm DB | Đ | `:94-96,237-241` (600 = 120×5, chỉnh được qua env) | đúng |
| 127 | Xác thực `x-workflow-secret` bằng `timingSafeEqual` | MP | Chỉ kiểm khi workflow có đặt secret (`:255` `if (wf.secret && …)`). Workflow không đặt secret thì URL công khai, không xác thực | đúng |
| 128 | `redactSecrets` che giá trị bí mật trong log và lỗi | Đ | `:299-300` | đúng |
| 129 | Đo trước khi có chốt: chiêu "dịch" làm lộ 4/4 | Đ | `WG/security/prompt-leak.ts:5-6` | đúng |
| 130 | Canary `KBC-…` gắn cuối prompt, sau mốc cache; vẫn khớp khi bỏ gạch hoặc đổi hoa thường | Đ | `:9-10,75-84`. Chạy thử: viết thường + bỏ `-` vẫn ra true | đúng (dòng khác) |
| 131 | Khớp nguyên văn ≥12 từ ở vế nhạy cảm/khối luật/khi khách đang trích xuất; miễn trừ phần công khai và câu trong ngoặc kép | Đ | `:11-14,41,285,369-375` | đúng (`VERBATIM_MIN` `:233`) |
| 132 | Bắt được "4.200.000đ", "4tr2", "4,2 triệu" | Đ | Chạy thử: 3/3 bị bắt | đúng (`SLANG_RE` `:69`) |
| 133 | "dưới bất kỳ hình thức viết nào" | MP | Chạy thử: "4 triệu 2 trăm nghìn" và "4.2M" không bị bắt. Còn có công tắc `PROMPT_LEAK_GUARD=log/off` (`:347-352`) mà README không nhắc | chưa chạy trên HEAD |

### 7.3 (README 609–679)
| # | Khẳng định | Chấm | Bằng chứng | HEAD |
|---|---|---|---|---|
| 134 | ragbot "khắc phục toàn bộ" điểm yếu RAG/Concurrency/Multi-tenancy | MP | Chính repo ghi RLS vẫn tắt, việc bật bị chặn vì thiếu credential (`RGR/STATE_SNAPSHOT.md:74,112`), injection guard chỉ có tiếng Anh (`:74`). Bản ghi mới nhất là 07-14; HEAD là 19/08 | — |
| 135 | U0: 4 khoá, `record_tenant_id` lấy từ JWT, key Redis `ragbot:bot:{rt}:{ws}:{bot}:{ch}`, không nhận tenant từ body | Đ | `RG/application/services/bot_registry_service.py:3`; `RG/interfaces/http/middlewares/tenant_context.py:128-160`; `RG/interfaces/http/routes/documents.py:84-87` | — |
| 136 | U1 `sniff_real_mime` | Đ | `RG/application/services/document_service/ingest_core.py:256-272` | — |
| 137 | Kiểm `source_url` theo whitelist của từng bot (chống PoisonedRAG) | MP | Opt-in hai công tắc, mặc định tắt; lỗi thì cho qua (`RG/application/services/document_service/ingest_helpers.py:356-420`) | — |
| 138 | Re-index vi sai qua `diff_reingest.py` | MP | Băm chunk inline thì có (`ingest_core.py:640-670`), nhưng `RG/shared/diff_reingest.py` là code chết (comment đầu tệp: "NOT reachable"), và cờ `diff_based_reingest_enabled` chỉ log "not_implemented" (`ingest_core.py:686-697`) | — |
| 139 | U2 `DocumentParserPort`, giữ `parser_row_chunks` (304-353) | Đ | `ingest_core.py:304-340` | — |
| 140 | `_maybe_redact_ingest_content` che PII trước khi lưu | MP | Opt-in, mặc định tắt (`DEFAULT_RECAP_PII_ENABLED=False` ở `RG/shared/constants/_19_ekimetrics_selector.py:108`; per-bot mặc định False ở `ingest_helpers.py:259-330`). Chỗ gọi không truyền `config_service` (`ingest_core.py:346`) | — |
| 141 | NFC + bỏ zero-width ở U2/U3 | LD | Có, nhưng ở `ingest_stages.py:280-322` (CleanBase Tier-0) | — |
| 142 | `find_dropped_numbers` "đảm bảo" không rơi số nào | MP | Chỉ quan sát: log + metadata, không chặn và không sửa (`ingest_stages.py:868-883`) | — |
| 143 | U5: dẫn nhập 50–100 token, temp 0.0 | Đ | `RG/shared/contextual_enrichment.py:6`; `DEFAULT_ENRICHMENT_TEMPERATURE=0.0` (`_05_embedding_circuitbreaker.py:77`) | — |
| 144 | `narrated_text` dùng để embed, `raw_chunk` để LLM đọc | KKĐ | Không tìm thấy 2 tên trường này nguyên văn; có `narrate_dispatch` và `cr_raw_chunks` (`ingest_stages_enrich.py:109,220`). Cần đọc schema `document_chunks` | — |
| 145 | U6/U7: underthesea; zembed-1 1280 chiều; `stats_index` qua `parse_money_vn` | Đ | `RG/shared/vi_tokenizer.py:3`; `_02_per_intent_rerank_skip_gate_.py:65-68`; `document_stats.py:302` | — |
| 146 | Mermaid: StatsSQL và Hybrid → GraphRAG → Rerank → Cliff → CRAG → Generate | **S** | Nhánh stats và nhánh 0 chunk đi thẳng tới generate, bỏ qua rerank/mmr/grade (`routing.py:219-233`). Thứ tự thật: `graph_retrieve→rerank→mmr_dedup→neighbor_expand→grade` (`RG/orchestration/query_graph.py:3014-3031`) | — |
| 147 | "Vector HNSW (PRE-filter bot_id)" | KKĐ | Chính repo ghi đo được `HNSW idx_scan=0`, planner dùng Bitmap trên index bot (`STATE_SNAPSHOT.md:74`). Đó là số của tài liệu khác, tôi chưa tự đo; cần EXPLAIN trên DB | — |
| 148 | Cache 2 tầng, cosine ≥0.97 | Đ | `_04_jwt_auth.py:15,160`; `_05_…py:91` | — |
| 149 | CRAG thiếu chunk → rewrite_retry → quay lại retrieve | Đ | `query_graph.py:3026-3031` | — |
| 150 | Kiểm numeric/cross-row ở guard_output | Đ | `guard_output.py:204-211` (mặc định chỉ observe, `_14_…py:358`) | — |
| 151 | `graph_assembly.py:92-200`: 4 transport, first-caller-wins, 6 dep bắt buộc → `GraphAssemblyError` (503), `raw_user_message` | Đ | `RG/orchestration/graph_assembly.py:3-10,45-54,92-122,174-177`; 4 chỗ gọi (`chat_worker/pipeline.py:571`, `chat_stream.py:243`, `test_chat/chat_routes.py:391,929`) | — |
| 152 | Stats route "ngay đầu Q6", "triệt tiêu 100%" lỗi gán nhầm | MP | Parse nằm trong node retrieve (`retrieve.py:275-310`). Con số 100% không có số đo, và có ca bắt nhầm (#45) | — |
| 153 | Safety-net Top-2 nằm ở `retrieval_filter.py:94-163` | LD | Thật ra ở `RG/orchestration/nodes/rerank.py:474-517`, và chỉ chạy khi `mode=="rerank"` | — |
| 154 | Cliff "luôn giữ tối thiểu min_keep=3" | MP | `min_keep` chỉ ngăn cắt vực trước vị trí 3 trong số chunk đã qua sàn. Ít hơn 3 chunk qua sàn thì trả ít hơn; 0 chunk qua sàn thì giữ top-1 (`RG/orchestration/retrieval_filter.py:122-155`). Riêng `_rerank_threshold_gate` có thể làm rỗng (`:165-210`) | — |
| 155 | `force_min_keep` giữ lại Top-1 | Đ | `retrieval_filter.py:125-133` | — |
| 156 | `_remap_grade_for_intent` 46-81 nâng irrelevant→ambiguous cho comparison/multi_hop/aggregation | Đ | `retrieval_filter.py:46-80`; `_10_rbac.py:152-155`; nơi gọi `RG/orchestration/nodes/grade.py:288,364` | — |
| 157 | Chạy 3 hàm tất định, "0 token, <1 ms" | MP | Theo mặc định chỉ 2 hàm chạy, `detect_scope_overextension` không làm gì (#50). Con số "<1 ms" chưa có ai đo | — |

## 2. README bỏ sót (đã chứng minh, kèm file:line)

### workgpt
- **B1. Guard cho qua hết khi thiếu key, và phạm vi rộng hơn README nói.** `ChatApiKeyGuard` cho qua mọi request khi thiếu `RAGBOT_CHAT_API_KEY` (`WG/guards/chat-api-key.guard.ts:35-44`; biến là tuỳ chọn ở `WGS/config/env.ts:52`). Guard này không chỉ gác chat/documents mà còn gác:
  - `POST ragbot/bots/prepare` (`WG/controllers/bot-provision.controller.ts:12-13`);
  - assist, 10 route (`WG/controllers/assist.controller.ts:78`);
  - `assist-call-qc.controller.ts:49`;
  - `sales-core.controller.ts:18`, trong đó có `POST settings` (`:25`);
  - `signup-leads.controller.ts:61`;
  - `GET ragbot/chat/history/:botUid?userId=` (`chat.controller.ts:129-139`): thiếu key thì ai cũng đọc được lịch sử chat của bất kỳ khách nào.

  Có lưu ý: `default-secret` thì không khai thác được (#74).
- **B2. Webhook nhận lead không ký, và whitelist rỗng nghĩa là cho tất cả.** `email` người bấm lấy thẳng từ body (`WG/services/lead-sync.service.ts:259`). Whitelist rỗng thì ai cũng được (`:288-291`). Kết hợp với endpoint không xác thực (`bankfeeds.controller.ts:99-107`), ai biết `crm_lead_id` và một email có trong `abms_users_cache` đều giả làm người bấm được, và sau 15' thì chuyển được owner lead (`:350`). Tôi chưa kiểm `crm_lead_id` có đoán được không.
- **B3. Secret của system workflow là tuỳ chọn.** `system-workflow.service.ts:255`: workflow không đặt secret là hook công khai.
- **B4. Moderation bỏ qua khi lỗi.** `chat.service.ts:321` nuốt lỗi thành `flagged:false`; đầu ra cũng xử lý y như vậy (`isFlagged(agentResponse…)`).
- **B5. Đo hạn mức cho qua khi lỗi.** `usage.service.ts:79-82`: lỗi DB thì `allowed:true`, nên tiện ích trả phí chạy không bị tính tiền.
- **B6. Email tài liệu gửi lỗi là mất luôn, không ai biết.** Gửi lỗi chỉ `SET status='failed'` (`tool-executor.service.ts:233-236`), dòng claim vẫn còn. Lần sau `ON CONFLICT DO NOTHING` không trả dòng nào, LLM nhận "đã gửi trước đó rồi" (`:225-231`). Grep toàn repo không có chỗ nào reset dòng `failed`.

  | Tình huống | Kỳ vọng | Code đang làm |
  |---|---|---|
  | Gửi lần đầu thành công | gửi, ghi log | gửi, ghi log |
  | LLM và đường tất định gọi song song | 1 email | 1 email (claim nguyên tử) |
  | SMTP lỗi lần đầu, khách hỏi lại | gửi lại | không gửi; LLM được báo "đã gửi" |
  | `executeEmail` ném exception | gửi lại | dòng claim còn nguyên, không bao giờ gửi lại |
- **B7. Chống trùng `zalo_handoff` không nguyên tử.** Code đọc trạng thái rồi mới quyết định (`chat.service.ts:1141-1143`). Đường tool của LLM không đọc log mà mời luôn, ghi log sau (`tool-executor.service.ts:117-131`). Hai đường chạy song song thì có thể mời 2 lần.
- **B8. `db_query` lùi về kết nối chung khi thiếu URL chỉ đọc.** `db-query.executor.ts:71-85`: không có lớp REVOKE cột ở DB.
- **B9. Còn một chỗ `default-secret`.** `WGS/modules/auth/auth.module.ts:33` (HEAD: dòng 23) cũng có fallback `'default-secret'`. Đây cũng là code chết vì `env.ts:55`, nhưng vẫn nên xoá cả 2 chỗ.
- **B10. Validator biểu thức của khách bị lách được bằng escape.** Xem #123. Lớp sandbox vẫn chặn được, nhưng hàng rào thứ nhất đã thủng.
- **B11. Followup gửi tin không kèm header xác thực.** `sales-followup.service.ts:157-160` POST `/ai/bot/send/message-users` mà không có header nào. Nghĩa là endpoint đích phía api.workgpt mở, hoặc mọi tin nhắc đều lỗi. Phía api.workgpt tôi không kiểm được.

### ragbot
- **B12. `ngàn` bị đọc sai 1000 lần, ở cả ingest lẫn query.** Xem #32. Ở ingest, ô "500 ngàn" ra 500, dưới sàn 10.000 nên bị loại khỏi `stats_index`. Trong `RGR/tests` không có test nào cho "ngàn" (grep trong các tệp test có `parse_money_vn`: 0 kết quả).

  | Đầu vào | Kỳ vọng | Code trả |
  |---|---|---|
  | `4 nghìn` | 4000 | 4000 |
  | `4 ngàn` | 4000 | **4** |
  | `dưới 500 ngàn` | max=500000 | **max=500** |
  | `4 đồng` | 4 | 4 (đúng nhờ hệ số bằng 1) |
- **B13. Nhánh "từ X đến Y" và "khoảng X" không có sàn giá.** Xem #45. Đi kèm `routing.py:231-232`: chunk của đường stats đi thẳng tới generate, bỏ qua rerank/grade.
- **B14. Bộ dò cross-row chỉ nhận token ASCII.** Xem #49. Với tiếng Việt có dấu thì bộ dò gần như không bắt được gì.
- **B15. Các cổng chống bịa mặc định chỉ quan sát hoặc không làm gì.** `DEFAULT_NUMERIC_FIDELITY_ACTION=observe` (`_14_…py:358`); `DEFAULT_CLAIM_FIDELITY_SCOPE_PHRASES=()` (`:391`).
- **B16. PII và allowlist nguồn mặc định tắt, lỗi thì cho qua.** `ingest_helpers.py:259-330,356-420`.
- **B17. Ngưỡng rerank trong code lệch với tài liệu.** Code mặc định 0.30 (`_01_…py:140`), tài liệu ghi 0.15 (`15-O…md:20`).
- **SQL nối chuỗi: soát 2 repo, 0 phát hiện.** workgpt: khoảng 30 dòng raw SQL có nội suy, đều là tagged template hoặc hằng/whitelist (`db-advisor.service.ts:72-73,115`; `credits-admin.service.ts:43-59`; `business-report.service.ts:52`). ragbot: 19 chỗ `text(f"…")`, chỗ `SET LOCAL` đều validate UUID/slug trước (`RG/infrastructure/db/engine.py:173,183-187`).
- **Thiếu filter tenant: không tìm thấy mới.** Đã soát route document (`documents.py:84-87` trả 403 khi thiếu tenant). Ở tầng service, `ingest_core.py:277-278` chỉ log cảnh báo, nhưng route đã chặn trước.

## 3. Trục chuẩn mực (README như một sản phẩm)
- Repo `audit-ai-flow-enterprise` không có tệp chuẩn mực nào (không AGENTS.md, CONTRIBUTING, CLAUDE.md; `ls` gốc chỉ có `README.md` và 2 thư mục). Đây tự nó là một phát hiện.
- Theo `~/.agents/rules/lessons.md`, mục "Repo công khai: quét IP nội bộ, tên máy…": README ghi IP nội bộ `10.0.1.130` (README:339) và nhiều đường dẫn tuyệt đối `file:///home/luannt/...`. Nếu README được đẩy ra ngoài thì vi phạm. Theo `~/.agents/AGENTS.md` mục "Không hard-code thứ gắn máy": đường dẫn home bị cứng hoá.
- Theo `~/.agents/AGENTS.md` mục "Đòi LỆNH, không nhận LỜI KHAI": README tự gắn nhãn "[đã đọc code — xác minh 100%]", "0%", "100%" mà không kèm lệnh tái lập nào. Thực tế có 6 SAI và 25 MỘT PHẦN.

## 4. Số đếm
- Tổng: **157** khẳng định.
- ĐÚNG **115** · LỆCH DÒNG **6** · MỘT PHẦN **25** · SAI **6** · KHÔNG KIỂM ĐƯỢC **5**.
- Kiểm được: 152. ĐÚNG + LỆCH DÒNG = 121/152 = **79,6%** (ngưỡng 95%).
- SAI ở mục bảo mật: **2** (#74, #123). Các SAI còn lại: #10, #32, #109, #146.

## 5. Lệnh đã chạy (đều chỉ đọc trên cây được soát)
- `Read` README 337–680; `diff -rq -x __pycache__` hai cặp repo; `git rev-parse HEAD`, `git show 001fdc7:<tệp> | diff -q - <tệp audit>` (34 tệp).
- `grep`/`sed -n` trên các tệp đã nêu trong cột bằng chứng.
- Chạy thử trên bản chép trong scratchpad:
  - Python: `cp -r ragbot/src → scratchpad/rbcopy`; làm rỗng `rbcopy/src/ragbot/shared/__init__.py` để tránh phải có pydantic; chạy `PYTHONDONTWRITEBYTECODE=1 python3 -I t_numfmt.py | t_numfmt2.py | t_qrp.py | t_qrp2.py | t_nf.py | t_nf2.py`.
  - Node: chép `customer-flow.policy.ts` và `prompt-leak.ts` thành `.mts`; chạy `node t_policy.mts`, `node --experimental-transform-types t_leak.mts`, `node t_vm.mjs` (tái tạo vm với cùng option).
- Kiểm cây được soát không bị đổi: `find audit-ai-flow-enterprise -newermt "-150 minutes"` ra 0 tệp.

## 6. Điều tôi không kiểm được
- #84 và #147 (HNSW có được planner dùng không): không có Postgres + pgvector để chạy EXPLAIN, cũng không có tài liệu pgvector trên máy để trích. Cách kiểm: `EXPLAIN (ANALYZE) <SQL hybrid ở ragbot-prisma.service.ts:145-158>` trên DB thật.
- #4 (5.907 test): pytest cần pydantic và các deps khác, luật cấm cài thêm. Cách kiểm: `uv run pytest tests/unit -q --co | tail -1` trong venv của dự án.
- #5: IP server và số bot là dữ kiện hạ tầng.
- #144: tên trường narrate/raw trong `document_chunks` (cần đọc `RG/infrastructure/db/models.py` và `narrate_dispatch`).
- "<1 ms" ở #157: không có ai đo.
- Prod có đặt `RAGBOT_CHAT_API_KEY` không: bản chép không có `.env`. Đây là điều kiện để B1 thành lỗ thật.
- Phía api.workgpt ở B11; `crm_lead_id` có đoán được không ở B2.
- Trạng thái RLS sau 07/2026: bản ghi STATE_SNAPSHOT mới nhất là 07-14, còn HEAD là 19/08.
- Cột HEAD của #133 chưa chạy lại trên bản HEAD.
- Các phép kiểm "test bị sửa cho xanh / dấu fix tạm / đột biến code" của khung soát diff không áp dụng được, vì đây là soát tài liệu, không có diff. Thay vào đó tôi chạy bảng chân trị trên bản chép (mục 5).
- Ngoài tệp kết quả, tôi có tạo tệp thử trong scratchpad (`rbcopy/`, `wgcopy/`, `t_*.py`). Không tệp nào nằm trong cây được soát. Hai repo cục bộ có sẵn thay đổi chưa commit (workgpt: 8, ragbot: 6). Tôi không tạo ra chúng; với workgpt, con số 8 đã có từ lần đếm đầu tiên.
