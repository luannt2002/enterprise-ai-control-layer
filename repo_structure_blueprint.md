# Bản Đồ Cấu Trúc & Kiến Trúc Toàn Bộ Dự Án EAIS (`repo_structure_blueprint.md`)

> Cập nhật sau **Clean-Room Rewrite + Rút 100% Value (`C-1` + `workgpt_master_ragbot`) + Multi-Replica Scale & Ops** (`0` tệp `.go` prod > 350 dòng, max `347` dòng; `268` tệp `.go` prod, `373` tệp `*_test.go`, `13` SQL migrations; chuẩn hóa **100% tên tệp & hàm `Test*` tiếng Anh**, khóa cứng `slop_gate_test.go`, `architecture_test.go`, `identity_gate_test.go`, `vendor_gate_test.go` — **44/44 packages PASS**, **50/50 Production Case Studies PASS**).

## 1. Bảng So Sánh Trước Đại Phẫu vs Hiện Tại (Sau Đại Phẫu & Nâng Cấp Production)

| Chỉ số đo thực tế từ Repo | Trước Đại Phẫu | Hiện Tại | Ghi chú kiểm chứng |
| :--- | :---: | :---: | :--- |
| — Tệp mã nguồn chính (`.go` prod) | 171 | **268** | Tách SRP sạch + rút trọn bộ value RAG, Security, LLM, SQLGuard, Workflow, Quota, Multi-Replica Ops (`<= 347` dòng) |
| — Tệp kiểm thử (`*_test.go`) | 320 | **373** | 100% tên tệp & tên hàm `Test*` chuẩn tiếng Anh + 50 Production Case Studies E2E |
| — SQL Migrations (`db/migrations/*.sql`) | 11 | **13** | Bổ sung `0012_auth_sso_sessions.sql` & `0013_multi_replica_ops.sql` (`FORCE ROW LEVEL SECURITY`) |
| **Tệp `.go` production > 350 dòng** | 26 | **0** | **Đạt chuẩn bắt buộc = `0`** (lớn nhất: `347` dòng) |
| **Tệp `.go` hoặc hàm `Test*` còn tiếng Việt không dấu** | >950 | **0** | **Đạt chuẩn bắt buộc = `0`**, khóa cứng bởi `slop_gate_test.go` |
| **Comment slop (trừ chỉ thị `//go:`)** | Rất nhiều | **0** | Khóa cứng bởi `TestNoCommentSlopAndEnglishFilenames` |

### Các Gói & Hạ Tầng Mới Bổ Sung (Post-Rewrite)
- `reliability/validation`: `dlp.go`, `reasoning_strip.go`, `prompt_leak.go`, `prompt_leak_values.go`, `moderation.go`
- `platform/safenet`: `ipguard.go`, `transport.go`, `ipallowlist.go`, `ratelimit.go`
- `platform/keyvault`: `envelope.go` (AES-256-GCM multi-KEK + AAD + HMAC fingerprint)
- `platform/pgstore`: `pgvector_backend.go`, `ops_store.go` (multi-replica ingest jobs, atomic quota/wallet, optimistic config versioning, `SearchVectorsTopK`)
- `execution/mcp`, `execution/sqlguard`, `execution/workflow`, `execution/quota`: JSON-RPC MCP, 4-layer Read-Only SQL Guard, DAG Validator/Runner + JSON Repair, Message Coalescer + Atomic Quota
- `intelligence/models`: `prompt_cache.go`, `failover.go` (`ProviderCircuitBreaker`, `BYOKStrict`)
- `intelligence/rag`: `bm25.go`, `calibrator.go`, `boost.go`, `cache.go`, `cache_epoch.go`, `docx.go`, `xlsx.go`, `json_doc.go`, `convert.go`, `table_calc.go`, `google_url.go`
- `core/auth`: `pkce.go`; `core/tenant/overlay`: `overlay.go`; `observability/traces`: `redact.go`, `hints.go`
- `deploy` & Root: `Dockerfile` (multi-stage non-root), `deploy/docker-compose.prod.yml` (`pgvector/pgvector:pg17`), `db/migrations/0013_multi_replica_ops.sql`

## 2. Tóm Tắt Kiến Trúc & Nâng Cấp Thực Chất Theo Từng Phase (Before → After)

| Phase | Phạm vi gói | Trước (Before) | Sau (After) |
| :--- | :--- | :--- | :--- |
| **Phase 1 — Control Kernel** | `core/contracts`, `core/auth`, `core/decimal`, `core/policy`, `core/tenant`, `data/normalization`, `intelligence/router` | `MemoryIdentityDirectory` quét `O(n)`; `Policy.Roles` sửa tay làm lệch `capIndex`; `matchAliasPrefix` chạy `NFC` lặp `O(n²)`; `tokenAt` `O(n)`; `datetime.go` 510 dòng; `router.narrow` xóa trực tiếp map caller. | Chỉ mục `O(1)` (`byEmail`, `byTenantUser`, `sourceNames`, `unitAliases`, `allowedPlaceholderSet`); `Policy.SetRole()` đồng bộ nguyên tử; `hasDiacriticNFC` + tiền biên dịch `unitToBase`/`factorRat` (~3× nhanh hơn); `tokenAt` `O(log n)`; tách SRP `date.go`/`day_month.go`/`clock.go`/`question_split.go`/`unit_match.go`/`lexicon_compile.go`/`numwords_parser.go`; `router.narrow` bất biến. |
| **Phase 2 — Data Plane** | `data/ingestion`, `data/entityresolution`, `data/sourceoftruth` | `keySpans` cấp phát chuỗi cho mỗi ký tự Unicode; `Key()` trùng lặp logic; `InRange` & `aggregate` parse `*big.Rat` lặp; `readers.go` 368 dòng, `query.go` 342 dòng. | `normalization.FoldRune` zero-alloc + gộp DRY `Key()`/`keySpans()`; tiền biên dịch `minRat`/`maxRat` và cộng dồn `*big.Rat` trực tiếp; tách SRP `readers.go`/`pdf_reader.go`, `query.go`/`derive.go`. |
| **Phase 3 — Decision Pipeline** | `intelligence/intent`, `core/pipeline` | `clauses.go` (485), `classify.go` (447), `claim.go` (461), `confirm_claims.go` (388), `ask.go` (379), `execute_knowledge.go` (376), `why_steps.go` (358) vượt ngưỡng; 20 tệp test tên tiếng Việt. | Tách SRP toàn bộ thành các tệp `< 350` dòng (`clause_filters.go`, `classify_helpers.go`, `claim_sources.go`, `confirm_mentions.go`, `replay.go`, `knowledge_context.go`, `why_exec_steps.go`); 100% tên tệp & hàm test tiếng Anh. |
| **Phase 4 — Knowledge & Models** | `intelligence/rag`, `intelligence/models` | `chunker.go` (437), `semantic.go` (355) gộp nhiều trách nhiệm; `csvAsTable` cấp phát `NewReplacer` mỗi lượt; `models.New` lặp logic validate giữa Messages & Chat. | Tách SRP `chunker.go`/`quality_gate.go`, `semantic.go`/`diacritics.go`; tiền biên dịch `csvCellReplacer`; thay `models.New` bằng `gatewayFactories` Strategy Map + `validateCommonConfig`. |
| **Phase 5 — Reliability & Observability** | `reliability/validation`, `observability/traces` | `BuildSteps` dài 277 dòng trong `step.go` (452 dòng); `SpanStage` duyệt tuyến tính; `step_test.go` chỉ quét `ask.go` gây gãy test; `kinds_calc.go` 351 dòng. | Tách `stepBuilder` ra `build_steps.go` + `build_exec_steps.go`; thêm bảng ngược `spanToStage` `O(1)`; `step_test.go` quét toàn bộ `core/pipeline/*.go`; tách `kinds_context.go`/`kinds_calc.go`. |
| **Phase 6 — Execution, Platform & Adapters** | `execution/`, `platform/pgstore`, `db/`, `cmd/eais`, `cmd/chatbridge`, `evals/`, `tenants/` | `decisionAllowed` dùng `switch` lồng nhau; `meteredRewriter` lặp code đếm token; 11 tệp > 350 dòng (`pg.go`, `decide.go`, `types.go`, `app_wiring.go`, `contract.go`, `answer.go`, `files.go`, `main.go`, `g7.go`, `g7run/*`, `d5probe/*`); 900+ hàm test tiếng Việt. | Bảng chuyển trạng thái `heldAllowedDecisions`; tái sử dụng `countUsage`; tách SRP 100% xuống `< 350` dòng; chuẩn hóa 100% tên tệp & hàm test tiếng Anh + khóa cứng `slop_gate_test.go` toàn repo. |

## 3. Danh Mục Chi Tiết 100% Thư Mục & Từng Tệp

### `/` — 10 tệp
- **Thuộc:** `Root & Gates` — Điểm gốc dự án, `go.mod`, tài liệu tổng quan và 4 cổng kiểm tra kiến trúc/slop tự động.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [.env.example](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.env.example) | `Config` | 213 | Tệp `.env.example`. |
| [.gitignore](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.gitignore) | `Config` | 40 | Tệp `.gitignore`. |
| [LICENSE](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/LICENSE) | `Data` | 21 | Tệp `LICENSE`. |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/README.md) | `Docs` | 28 | Markdown: *EAIS — Enterprise AI Integration & Control Layer*. |
| [architecture_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/architecture_test.go) | `Test` | 217 | Kiểm thử 3 ca: `TestSharedCodeHasNoTenantLiterals`, `TestSharedCodeHasNoDomainLiterals`, `TestRequestTypesHaveNoTenantField`. |
| [go.mod](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/go.mod) | `Config` | 33 | Tệp `go.mod`. |
| [go.sum](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/go.sum) | `Config` | 59 | Tệp `go.sum`. |
| [identity_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/identity_gate_test.go) | `Test` | 237 | Kiểm thử 2 ca: `TestIdentityOnlyEAIS`, `TestIdentityCatchesLegacyName`. |
| [slop_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/slop_gate_test.go) | `Test` | 119 | Kiểm thử 2 ca: `TestAllPackagesHaveEnglishTestNames`, `TestNoCommentSlopAndEnglishFilenames`. |
| [vendor_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/vendor_gate_test.go) | `Test` | 152 | Kiểm thử 2 ca: `TestNoVendorNamesInCode`, `TestVendorTokenSplitter`. |

### `cmd/chatbridge/` — 25 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Adapter kết nối chat (tách SRP `main.go`/`config.go`, `contract.go`/`contract_format.go`, `answer.go`/`answer_format.go`, `files.go`/`files_extract.go`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [answer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/answer.go) | `Code` | 217 | Hàm nội bộ hỗ trợ package. |
| [answer_format.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/answer_format.go) | `Code` | 212 | Hàm nội bộ hỗ trợ package. |
| [bot_mention_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bot_mention_test.go) | `Test` | 163 | Kiểm thử 6 ca: `TestGoiBotDropBeforeWhenHoiEAIS`, `TestGoiBotOnlyErrorGoiNoHoiAi`, `TestGoiBotDropBeforeWhenHoiModel` (+3). |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge.go) | `Code` | 247 | Hàm nội bộ hỗ trợ package. |
| [bridge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge_test.go) | `Test` | 1463 | Kiểm thử 51 ca: `TestLLMAnswerAndSmallHistory`, `TestLLMMaxTokensOption`, `TestLLMThuLaiTheoRetryAfter` (+48). |
| [config.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/config.go) | `Code` | 84 | Hàm nội bộ hỗ trợ package. |
| [context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/context.go) | `Code` | 201 | Hàm nội bộ hỗ trợ package. |
| [contract.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/contract.go) | `Code` | 254 | Hàm nội bộ hỗ trợ package. |
| [contract_format.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/contract_format.go) | `Code` | 241 | Hàm nội bộ hỗ trợ package. |
| [delivery.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/delivery.go) | `Code` | 168 | Hàm nội bộ hỗ trợ package. |
| [fetch.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/fetch.go) | `Code` | 173 | Hàm nội bộ hỗ trợ package. |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files.go) | `Code` | 258 | Hàm nội bộ hỗ trợ package. |
| [files_extract.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files_extract.go) | `Code` | 165 | Hàm nội bộ hỗ trợ package. |
| [files_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files_test.go) | `Test` | 351 | Kiểm thử 9 ca: `TestRutAnhTrongDocx`, `TestRutChuTep`, `TestTaiTepChuyenHuong` (+6). |
| [image_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/image_test.go) | `Test` | 891 | Kiểm thử 21 ca: `TestAnhGiaiMa`, `TestAnhIPCongKhai`, `TestAnhTai` (+18). |
| [inbound_handler.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/inbound_handler.go) | `Code` | 157 | Hàm nội bộ hỗ trợ package. |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge.go) | `Code` | 219 | Hàm nội bộ hỗ trợ package. |
| [knowledge_history_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge_history_test.go) | `Test` | 131 | Kiểm thử 4 ca: `TestHistoryCorpusWithTurnEAIS`, `TestHistoryCorpusDropValidSharedNoWrite`, `TestLichSuKhoBangChanTri` (+1). |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/main.go) | `Code` | 278 | Hàm nội bộ hỗ trợ package. |
| [media_pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/media_pipeline.go) | `Code` | 297 | Hàm nội bộ hỗ trợ package. |
| [number_check.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/number_check.go) | `Code` | 68 | Hàm nội bộ hỗ trợ package. |
| [question_split.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/question_split.go) | `Code` | 298 | Hàm nội bộ hỗ trợ package. |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/rewrite_test.go) | `Test` | 389 | Kiểm thử 11 ca: `TestCauLaiBangChanTri`, `TestQueryAgainEAISErrorNoGoiModel`, `TestQueryAgainModelErrorSendQueryEAIS` (+8). |
| [tier_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/tier_fix_test.go) | `Test` | 940 | Kiểm thử 24 ca: `TestKhoChiaDeu`, `TestKhoK`, `TestConfigFixTier` (+21). |
| [turn.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/turn.go) | `Code` | 155 | Hàm nội bộ hỗ trợ package. |

### `cmd/eais/` — 41 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Binary máy chủ HTTP & CLI EAIS (tách `app_wiring.go`/`model_wiring.go`, `handlers_query.go`, `handlers_sso.go`, `handlers_ops.go`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/answer_mode_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestAnswerFallbackKeepsDraftTyped`. |
| [answer_model_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/answer_model_test.go) | `Test` | 375 | Kiểm thử 9 ca: `TestGenerateModelOnByPack`, `TestGenerateModelErrorThenTrich`, `TestGenerateModelRejectPreserves` (+6). |
| [app.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app.go) | `Code` | 268 | Hàm nội bộ hỗ trợ package. |
| [app_wiring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app_wiring.go) | `Code` | 245 | Hàm nội bộ hỗ trợ package. |
| [auth.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/auth.go) | `Code` | 132 | Hàm nội bộ hỗ trợ package. |
| [ci_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ci_test.go) | `Test` | 324 | Kiểm thử 5 ca: `TestKiemSkipScript`, `TestWorkflowCI`, `TestCIStepGoTestDoWhenGoTestHong` (+2). |
| [cli_gaps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_gaps.go) | `Code` | 154 | Hàm nội bộ hỗ trợ package. |
| [cli_trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_trace.go) | `Code` | 164 | Hàm nội bộ hỗ trợ package. |
| [command_http_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_http_test.go) | `Test` | 669 | Kiểm thử 15 ca: `TestCommandHTTPNotYetXacThuc`, `TestCommandHTTPTopTuyen`, `TestCommandHTTPNoCorpusTicketThenWithoutRoute` (+12). |
| [command_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_pack_test.go) | `Test` | 175 | Kiểm thử 5 ca: `TestPackThatWithToolCommand`, `TestToolsYamlThresholdIsDemoOnly`, `TestNewAppConfigCommandHongNoKhoiLine` (+2). |
| [data_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/data_version_test.go) | `Test` | 327 | Kiểm thử 11 ca: `TestDataVersionDirChangedAfterIngest`, `TestDataVersionServeOnWrongDir`, `TestDataVersionCLIIngestWhileServing` (+8). |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/docs_only_pack_test.go) | `Test` | 130 | Kiểm thử 4 ca: `TestPackOnlyDocument`, `TestPackOnlyDocumentSourcesHong`, `TestPackOnlyDocumentNoDocumentThenNoIngest` (+1). |
| [dryrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/dryrun_test.go) | `Test` | 947 | Kiểm thử 19 ca: `TestDryRunRejectsRunningContainer`, `TestDryRunRejectsBusyPort`, `TestDryRunRejectsSameContainerNameDifferentPort` (+16). |
| [e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/e2e_test.go) | `Test` | 301 | Kiểm thử 4 ca: `TestTraceBenViaKhoiLineAgain`, `TestCLITrenPG`, `TestServeDevChayThat` (+1). |
| [evidence_log_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_log_test.go) | `Test` | 68 | Kiểm thử 1 ca: `TestEvidenceLog`. |
| [evidence_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_test.go) | `Test` | 102 | Kiểm thử 1 ca: `TestEvidenceHTTP`. |
| [handlers_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_ops.go) | `Code` | 207 | Hàm nội bộ hỗ trợ package. |
| [handlers_query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_query.go) | `Code` | 241 | Hàm nội bộ hỗ trợ package. |
| [handlers_sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_sso.go) | `Code` | 106 | Hàm nội bộ hỗ trợ package. |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/helpers_test.go) | `Test` | 563 | Kiểm thử 1 ca: `TestMain`. |
| [hybrid_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/hybrid_retrieval_test.go) | `Test` | 284 | Kiểm thử 6 ca: `TestRetrievalAgainOnByPack`, `TestRetrievalAgainEmbedErrorThenIngestBaoError`, `TestRetrievalAgainEmbedLucKhoiLine` (+3). |
| [ingest_held_docs_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_held_docs_test.go) | `Test` | 97 | Kiểm thử 2 ca: `TestIngestBaoVersionHeld`, `TestIngestAgainNoHaVersionAlreadyGateDrop`. |
| [ingest_missing_file_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_missing_file_test.go) | `Test` | 38 | Kiểm thử 1 ca: `TestIngestMissingFileSourceNoDeleteDataLegacy`. |
| [ingest_summary_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_summary_test.go) | `Test` | 36 | Kiểm thử 2 ca: `TestIngestAgainViaHTTPLogNumberVersionHeld`, `TestCLIIngestPrintNumberVersionHeld`. |
| [knowledge_gap_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/knowledge_gap_test.go) | `Test` | 97 | Kiểm thử 1 ca: `TestCorpusGap`. |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/main.go) | `Code` | 273 | Hàm nội bộ hỗ trợ package. |
| [malformed_body_log_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/malformed_body_log_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestBodyLogInvalidNoNoteOfBenGoi`. |
| [model_wiring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/model_wiring.go) | `Code` | 134 | Hàm: `Generate()`, `Generate()`, `Rewrite()` |
| [pack_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/pack_thresholds_test.go) | `Test` | 116 | Kiểm thử 4 ca: `TestPackThresholdModelMismatchBlocksStartup`, `TestPackThresholdValues`, `TestPackThresholdsWiredToIndex` (+1). |
| [rag_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rag_e2e_test.go) | `Test` | 131 | Kiểm thử 1 ca: `TestRAGTronUngDung`. |
| [rag_wiring_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rag_wiring_test.go) | `Test` | 61 | Kiểm thử nối dây BM25, BoostEngine, RetrievalCache, Calibrator và DLPGuard từ `pack.yaml`. |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rewrite_test.go) | `Test` | 95 | Kiểm thử 2 ca: `TestRewriteOnByEachField`, `TestRewriteViaApp`. |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/s4_fallback_test.go) | `Test` | 81 | Kiểm thử 1 ca: `TestDuPhongS4TheoPack`. |
| [server.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server.go) | `Code` | 171 | Hàm: `WriteHeader()`, `Write()`, `Unwrap()` |
| [server_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server_test.go) | `Test` | 775 | Kiểm thử 12 ca: `TestServer`, `TestHealthzKhoHong`, `TestPanicStillWithTrace` (+9). |
| [sso_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/sso_e2e_test.go) | `Test` | 195 | Kiểm thử 1 ca: `TestSSOLoginThinJWTAndFullAPIFlow`. |
| [trace_cli_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_cli_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestTraceDiffTurnCommandRejectRoRang`. |
| [trace_secrets_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_secrets_test.go) | `Test` | 240 | Kiểm thử 3 ca: `TestServerTraceNoLeakSecretInQueryMultipleClause`, `TestServerTraceNoLeakValueSecretInProgressNumber`, `TestServerTraceNoLeakSecretNeoAfterPeriodFromGap`. |
| [unit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/unit_test.go) | `Test` | 475 | Kiểm thử 12 ca: `TestBearerToken`, `TestCheckListenAddr`, `TestLoopbackHost` (+9). |
| [version.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version.go) | `Code` | 72 | Hàm nội bộ hỗ trợ package. |
| [version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version_test.go) | `Test` | 167 | Kiểm thử 5 ca: `TestPickCodeVersion`, `TestSelfSHA256`, `TestBuildRevisionThat` (+2). |

### `core/auth/` — 6 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Xác thực SSO, bcrypt, Thin JWT HS256 (zero-alloc `splitJWT`), SessionStore và chỉ mục `O(1)` `MemoryIdentityDirectory`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [authenticator.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/authenticator.go) | `Code` | 79 | Kiểu: `Authenticator`, `StaticAuthenticator`, `TokenRouterAuthenticator`. Hàm: `BearerToken()`, `NewStaticAuthenticator()`, `Authenticate()`, `NewTokenRouterAuthenticator()` (+1) |
| [credentials.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/credentials.go) | `Code` | 25 | Hàm: `HashPassword()`, `VerifyPassword()` |
| [jwt.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/jwt.go) | `Code` | 181 | Kiểu: `TokenClaims`, `TokenVerifier`, `TokenCodec`, `HS256Signer` (+1). Hàm: `NewHS256Signer()`, `Sign()`, `Verify()`, `NewJWTAuthenticator()` (+1) |
| [session.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/session.go) | `Code` | 88 | Kiểu: `Session`, `SessionStore`, `MemorySessionStore`. Hàm: `IsActive()`, `NewMemorySessionStore()`, `Save()`, `Get()` (+1) |
| [sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso.go) | `Code` | 305 | Kiểu: `UserProfile`, `DirectoryEntry`, `IdentityDirectory`, `MemoryIdentityDirectory` (+6). Hàm: `NewMemoryIdentityDirectory()`, `FindByEmail()`, `FindByTenantAndUser()`, `NewDirectorySSOProvider()` (+4) |
| [sso_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso_test.go) | `Test` | 196 | Kiểm thử 2 ca: `TestSSOAuthThinJWTAndAgentDelegationFlow`, `TestTokenRouterAuthenticatorExplicitRouting`. |

### `core/contracts/` — 15 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Hợp đồng kiểu dữ liệu lõi (Principal, Value + Strategy Registry, RoutePlan, Outcome, Evidence, Fault, Tenant Context).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/ask.go) | `Code` | 113 | Kiểu: `Usage`, `Claim`, `Draft`, `Severity` (+7). Hàm: `Valid()`, `Valid()` |
| [entity.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/entity.go) | `Code` | 36 | Kiểu: `EntityRef`, `AmbiguousMention`, `Resolution`. Hàm: `OfType()` |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/evidence.go) | `Code` | 116 | Kiểu: `EvidenceKind`, `SourceRef`, `KnowledgeNoticeKind`, `DocumentVersionInfo` (+6). Hàm: `Valid()`, `Error()`, `Index()`, `ByID()` |
| [fault.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault.go) | `Code` | 125 | Kiểu: `Fault`. Hàm: `ThirdParty()`, `Infra()`, `Error()`, `Unwrap()` (+6) |
| [fault_ctx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_ctx_test.go) | `Test` | 67 | Kiểm thử 2 ca: `TestFaultClassificationRetryAndHTTPStatus`, `TestTenantAndKnowledgeContext`. |
| [fault_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_test.go) | `Test` | 81 | Kiểm thử 4 ca: `TestLabelKeepsInnermostFault`, `TestLabelNilReturnsNil`, `TestRetryableAndHTTPStatus` (+1). |
| [principal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal.go) | `Code` | 197 | Kiểu: `TenantID`, `WorkspaceID`, `PrincipalKind`, `ExecutionMode` (+2). Hàm: `Valid()`, `Validate()`, `AllowsScope()`, `Clone()` (+11) |
| [principal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal_test.go) | `Test` | 111 | Kiểm thử 4 ca: `TestPrincipalDualIdentityAndValidation`, `TestPrincipalValidateFailures`, `TestWorkspaceContextFailClosed` (+1). |
| [route.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route.go) | `Code` | 183 | Kiểu: `EntryType`, `RouteKind`, `Slot`, `Intent` (+6). Hàm: `Valid()`, `Valid()`, `Implemented()`, `NeedsModel()` (+3) |
| [route_outcome_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route_outcome_test.go) | `Test` | 58 | Kiểm thử 1 ca: `TestRoutePlanAndOutcomeValidation`. |
| [tenantctx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/tenantctx.go) | `Code` | 62 | Kiểu: `KnowledgeQuery`, `RetrievalReport`. Hàm: `WithTenant()`, `TenantFrom()`, `WithWorkspace()`, `WorkspaceFrom()` (+2) |
| [value.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value.go) | `Code` | 180 | Kiểu: `ValueKind`, `Value`, `Span`, `Ambiguity` (+1). Hàm: `Valid()`, `Validate()`, `Validate()`, `HasBlockingIssues()` (+1) |
| [value_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value_test.go) | `Test` | 77 | Kiểm thử 2 ca: `TestValueAndSpanValidation`, `TestValueValidateRejectsNonDecimalNumbers`. |
| [why_text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text.go) | `Code` | 31 | Hàm: `Quote()`, `Brief()` |
| [why_text_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text_test.go) | `Test` | 55 | Kiểm thử 4 ca: `TestQuoteDoesNotEscapeQuotes`, `TestQuoteWrapsAndPreservesSearchableText`, `TestQuoteTruncatesAtMaxQuoteRunes` (+1). |

### `core/decimal/` — 2 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Toán học thập phân chính xác tuyệt đối bằng `*big.Rat`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [decimal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal.go) | `Code` | 92 | Hàm: `Parse()`, `Format()`, `Canonical()`, `Equal()` (+6) |
| [decimal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestExactDecimalArithmetic`. |

### `core/pipeline/` — 53 tệp
- **Thuộc:** `Phase 3 — Decision Pipeline (S0→S10)` — Điều phối S0→S10 dùng Route Strategy Registry (`route_executors.go`), tách SRP `ask.go`/`replay.go`, `claim.go`/`claim_sources.go`, `execute_knowledge.go`/`knowledge_context.go`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [abbreviation_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/abbreviation_test.go) | `Test` | 61 | Kiểm thử 3 ca: `TestExpandAbbr`, `TestAbbreviationRetrieval`, `TestAbbreviationRetrievalCorpusFourDieu`. |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode.go) | `Code` | 50 | Hàm nội bộ hỗ trợ package. |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode_test.go) | `Test` | 341 | Kiểm thử 8 ca: `TestModeDefaultYNhuLegacy`, `TestModePerClaimTyped`, `TestModeEachExpertKnowledgeWithNumberBlocksWholeSentence` (+5). |
| [answer_relevance_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_relevance_test.go) | `Test` | 102 | Kiểm thử 3 ca: `TestKnowledgeChunkWithoutDieuQuestionChange`, `TestKnowledgeChunkArrayFullPreserves`, `TestKnowledgeMocThoiGian`. |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask.go) | `Code` | 273 | Kiểu: `KnowledgeRetriever`, `IntentFallback`, `Deps`, `Ask` (+1). Hàm: `Handle()` |
| [ask_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_regression_r_test.go) | `Test` | 129 | Kiểm thử 5 ca: `TestSentenceStartDauChamLung`, `TestClaimConnector`, `TestContrastLeadingAndPrevClauseStart` (+2). |
| [ask_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_test.go) | `Test` | 57 | Kiểm thử 3 ca: `TestFragmentValueContainsPlaceholderUnchanged`, `TestFragmentDoesNotMergeNumbersViaTemplateBoundary`, `TestFragmentGiuHanhViCu`. |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/chunk_floor_test.go) | `Test` | 51 | Kiểm thử 2 ca: `TestWithAnswerOnlyForAnswerTurn`, `TestTraceS6AdjacentChunkFilteredByFloor`. |
| [claim.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim.go) | `Code` | 253 | Hàm nội bộ hỗ trợ package. |
| [claim_sources.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim_sources.go) | `Code` | 217 | Hàm nội bộ hỗ trợ package. |
| [claim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim_test.go) | `Test` | 250 | Kiểm thử 3 ca: `TestVerdictGap`, `TestPredicateStartQueryRound5`, `TestSubjectGapScopeHoi`. |
| [confirm_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/confirm_claims.go) | `Code` | 203 | Hàm nội bộ hỗ trợ package. |
| [confirm_mentions.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/confirm_mentions.go) | `Code` | 195 | Hàm nội bộ hỗ trợ package. |
| [context_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/context_k_test.go) | `Test` | 59 | Kiểm thử 2 ca: `TestContextKTheoPack`, `TestContextKOnlyForAnswerTurn`. |
| [conversation.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/conversation.go) | `Code` | 298 | Kiểu: `QueryRewriter`, `ConversationHistory`, `MemoryHistory`. Hàm: `NewMemoryHistory()`, `Recent()`, `Append()` |
| [derived_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/derived_calc.go) | `Code` | 184 | Hàm nội bộ hỗ trợ package. |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/evidence.go) | `Code` | 33 | Hàm: `Evidence()` |
| [execute_knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_knowledge.go) | `Code` | 293 | Hàm nội bộ hỗ trợ package. |
| [execute_metric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_metric.go) | `Code` | 202 | Hàm nội bộ hỗ trợ package. |
| [hybrid_knowledge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/hybrid_knowledge_test.go) | `Test` | 72 | Kiểm thử 2 ca: `TestHybridKnowledgeOnlyReturnsKnowledge`, `TestHybridKnowledgeByAnchorQuestion`. |
| [knowledge_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/knowledge_context.go) | `Code` | 95 | Hàm nội bộ hỗ trợ package. |
| [knowledge_helpers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/knowledge_helpers.go) | `Code` | 187 | Hàm nội bộ hỗ trợ package. |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_fix_test.go) | `Test` | 85 | Kiểm thử 4 ca: `TestProbeMaDungTron`, `TestProbeGomSoHieuBang`, `TestLenientOnlyWhenWithAndChildBlocks` (+1). |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_spans_test.go) | `Test` | 123 | Kiểm thử 6 ca: `TestMergeDerivedNumberImplicitPercent`, `TestMergeDerivedNumberRejectsResult0`, `TestMergeCodeInSourceName` (+3). |
| [multi_question_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/multi_question_test.go) | `Test` | 96 | Kiểm thử 4 ca: `TestKnowledgeMultiClaim`, `TestKnowledgeMultiClaimMissingClaim`, `TestKnowledgeMultiClaimSameChunk` (+1). |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/number_kinds_test.go) | `Test` | 215 | Kiểm thử 4 ca: `TestNumberKindsS9Positive`, `TestNumberKindsS9Negative`, `TestNumberKindsS9KeepsLegacyNegative` (+1). |
| [question_numbers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/question_numbers_test.go) | `Test` | 123 | Kiểm thử 5 ca: `TestKnowledgeNumberQuestion`, `TestKnowledgeNumberQuestionMetricUserTyped`, `TestKnowledgeNumberQuestionMetricDiff` (+2). |
| [reference_docs.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/reference_docs.go) | `Code` | 32 | Hàm nội bộ hỗ trợ package. |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/render.go) | `Code` | 233 | Hàm nội bộ hỗ trợ package. |
| [replay.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/replay.go) | `Code` | 117 | Hàm: `Replay()` |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/rewrite_test.go) | `Test` | 445 | Kiểm thử 19 ca: `TestRewriteQueryNoFromKey`, `TestRewriteNoiContinue`, `TestRewriteDropped` (+16). |
| [route_executors.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/route_executors.go) | `Code` | 127 | Hàm nội bộ hỗ trợ package. |
| [s4_fallback.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback.go) | `Code` | 219 | Kiểu: `KnowledgeProbe`. Hàm: `KnowledgeProbeFor()`, `Intent()`, `Fallback()` |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestKnowledgeProbeTrangThai`, `TestKnowledgeProbeDoPhu`. |
| [scope_redact.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact.go) | `Code` | 179 | Hàm nội bộ hỗ trợ package. |
| [scope_redact_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact_test.go) | `Test` | 173 | Kiểm thử 5 ca: `TestScopeRedactorDungRieng`, `TestNewScopeRedactorKeyAndName`, `TestNewScopeRedactorKeyCodeNameSeparate` (+2). |
| [slot_order_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/slot_order_test.go) | `Test` | 31 | Kiểm thử 1 ca: `TestSlotSubjectAndPeriodByOrderWithTop`. |
| [subject_check_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/subject_check_test.go) | `Test` | 163 | Kiểm thử 4 ca: `TestKnowledgeCheckSubject`, `TestKnowledgeTemplateDraftModel`, `TestKnowledgeCodeNumberSourceNotEvidence` (+1). |
| [tier_0211_s1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_s1_test.go) | `Test` | 48 | Kiểm thử 2 ca: `TestLabelReferences`, `TestEvidenceReturnTraceAndLabel`. |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_test.go) | `Test` | 257 | Kiểm thử 11 ca: `TestKnowledgeDerivedNumber`, `TestKnowledgeDerivedNumberOnlyPercent`, `TestLenientNumberUserIsNotResult` (+8). |
| [topic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic.go) | `Code` | 140 | Hàm: `KnowledgeTopic()` |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic_test.go) | `Test` | 51 | Kiểm thử 2 ca: `TestKnowledgeTopic`, `TestKnowledgePart`. |
| [trace_decision_invariant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_decision_invariant_test.go) | `Test` | 100 | Kiểm thử 1 ca: `TestTraceDoesNotChangeDecision`. |
| [trace_fallback_0e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_fallback_0e_test.go) | `Test` | 150 | Kiểm thử 5 ca: `TestFallbackS4WriteLyDoEachFast`, `TestKnowledgeProbeForDoPhuTheoPack`, `TestFallbackS4NoWriteTraceTurnAlreadyMatch` (+2). |
| [trace_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_retrieval_test.go) | `Test` | 38 | Kiểm thử 1 ca: `TestNoteExecute`. |
| [trace_s10_delivery_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_s10_delivery_test.go) | `Test` | 136 | Kiểm thử 2 ca: `TestTraceS10QueryGiaoIsTrimBeforeDecisionThenS10IsStepLechStartMoney`, `TestTraceS10QueryWriteInRecordIsTrimThenS10Lech`. |
| [whole_table_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/whole_table_test.go) | `Test` | 42 | Kiểm thử 2 ca: `TestKnowledgeWholeTableS9ThayNumberOfRowUnscored`, `TestKnowledgeNoWholeTableWhenPackDisabled`. |
| [why.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why.go) | `Code` | 324 | Hàm nội bộ hỗ trợ package. |
| [why_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_draft_test.go) | `Test` | 257 | Kiểm thử 8 ca: `TestTextDigestCountPeriodFromAndLamSachBefore`, `TestDraftHeadCat80KyTu`, `TestNoteDraftTungChu` (+5). |
| [why_exec_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_exec_steps.go) | `Code` | 180 | Hàm nội bộ hỗ trợ package. |
| [why_s8_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_s8_gate_test.go) | `Test` | 116 | Kiểm thử 4 ca: `TestDraftLedgerSettleMaskBeforeWhenTrim`, `TestDraftLedgerSettleNoChangeWhenWithoutGiDeMask`, `TestTraceS8KeyVatViaForTrimViaHandle` (+1). |
| [why_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_steps.go) | `Code` | 188 | Hàm nội bộ hỗ trợ package. |
| [why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_test.go) | `Test` | 361 | Kiểm thử 11 ca: `TestGapMeaningDuMaChieu`, `TestExplainNormalizeKeepsEachManual`, `TestExplainResolveNoAdjacentStatusScopeTungCandidate` (+8). |

### `core/policy/` — 2 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Động cơ phân quyền Default-Deny, chỉ mục `O(1)` + `SetRole` đồng bộ nguyên tử, `Holding` và `InScope` zero-alloc.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [policy.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy.go) | `Code` | 180 | Kiểu: `ScopeKind`, `RoleDef`, `Policy`. Hàm: `Valid()`, `Compile()`, `SetRole()`, `Validate()` (+3) |
| [policy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy_test.go) | `Test` | 113 | Kiểm thử 4 ca: `TestPolicyValidate`, `TestPolicyAllowsDefaultDenyAndDelegation`, `TestPolicyHoldingPreventsCrossRoleScopeBorrowing` (+1). |

### `core/tenant/` — 11 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Tenant Runtime Loader: nạp & kiểm chéo 7 tệp YAML thành runtime bất biến, tiền biên dịch `sourceNames`/`unitAliases` `O(1)`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/answer_mode_test.go) | `Test` | 83 | Kiểm thử 2 ca: `TestPackAnswerModeValidation`, `TestPackAnswerPromptValidation`. |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/docs_only_pack_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestLoadDocsOnlyPackWithoutMetricTemplates`. |
| [exclusive_subjects_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/exclusive_subjects_test.go) | `Test` | 74 | Kiểm thử 3 ca: `TestLoadPackExclusiveSubjects`, `TestLoadPackModelTemplates`, `TestLoadPackAnswerModelRequiresModelTemplates`. |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/helpers_test.go) | `Test` | 7 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [knowledge_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/knowledge_fallback_test.go) | `Test` | 67 | Kiểm thử 3 ca: `TestLoadPackKnowledgeFallback`, `TestLoadPackKnowledgeFallbackMinCover`, `TestLoadPackMinCoverWithoutFallbackRejected`. |
| [narrow_parent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/narrow_parent_test.go) | `Test` | 25 | Kiểm thử 1 ca: `TestLoadPackNarrowParentValidation`. |
| [pack.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack.go) | `Code` | 325 | Kiểu: `Meta`, `Runtime`. Hàm: `Now()`, `Load()` |
| [pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack_test.go) | `Test` | 229 | Kiểm thử 6 ca: `TestLoadValidPack`, `TestPackVersionChangesOnContentEdit`, `TestLoadRejectsInvalidPack` (+3). |
| [subjects.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/subjects.go) | `Code` | 50 | Hàm nội bộ hỗ trợ package. |
| [templates.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/templates.go) | `Code` | 186 | Hàm: `AllowedPlaceholderNames()`, `IsAllowedPlaceholder()` |
| [uninstalled_route_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/uninstalled_route_test.go) | `Test` | 18 | Kiểm thử 1 ca: `TestLoadPackRejectsUninstalledRoute`. |

### `core/tenant/meta/` — 8 tệp
- **Thuộc:** `Phase 1 — Control Kernel` — Strict YAML decoder dùng chung, đọc `pack.yaml` (kèm cấu hình RAG/BM25/Boost/Cache/DLP), kiểm múi giờ IANA và băm SHA-256 `PackVersion`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [knowledge_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/knowledge_k_test.go) | `Test` | 30 | Kiểm thử 1 ca: `TestMetaKnowledgeKBounds`. |
| [meta.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta.go) | `Code` | 215 | Kiểu: `Meta`, `AnswerPrompt`, `RerankThresholds`. Hàm: `ExpertMode()`, `Read()`, `DecodeStrict()`, `Hash()` |
| [meta_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestMetaHasNoInternalEngineImports`. |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/number_kinds_test.go) | `Test` | 14 | Kiểm thử 1 ca: `TestNumberKindsDefaultOff`. |
| [rag_config.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/rag_config.go) | `Code` | 118 | Kiểu: `DLPRuleConfig`, `BoostRuleConfig`. Kiểm định cấu hình BM25, Boost, Cache, Calibration và DLP. |
| [rag_config_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/rag_config_test.go) | `Test` | 93 | Kiểm thử validate cấu hình RAG mới trong `pack.yaml`. |
| [rerank_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/rerank_thresholds_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestMetaRerankThresholdsValid`, `TestMetaRerankThresholdsInvalid`. |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/tier_0211_test.go) | `Test` | 49 | Kiểm thử 2 ca: `TestTier0211Flags`, `TestUnsupportedS9KeysRejected`. |

### `data/entityresolution/` — 5 tệp
- **Thuộc:** `Phase 2 — Data Plane (S3)` — Nhận diện thực thể & phả hệ bằng `CompiledIndex` `O(1)` + `FoldRune` zero-alloc.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [compiled_index_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/compiled_index_test.go) | `Test` | 22 | Kiểm thử 1 ca: `TestPhase1Fix4_CompiledIndexMatchesResolve`. |
| [resolver.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver.go) | `Code` | 267 | Kiểu: `Alias`, `Entity`, `Directory`, `CompiledIndex` (+1). Hàm: `Compile()`, `Resolve()`, `Resolve()`, `Key()` (+3) |
| [resolver_longest_match_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_longest_match_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestResolveLongestPhraseWins`. |
| [resolver_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_regression_test.go) | `Test` | 56 | Kiểm thử 1 ca: `TestResolveAmbiguousMentionBytes`. |
| [resolver_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_test.go) | `Test` | 117 | Kiểm thử 4 ca: `TestKey`, `TestResolve`, `TestResolveReportsMentionBytes` (+1). |

### `data/ingestion/` — 16 tệp
- **Thuộc:** `Phase 2 — Data Plane` — Tiếp nhận 5 định dạng (CSV/XLSX/JSON/JSONL/PDF — tách `pdf_reader.go`), Quarantine và khử trùng TR1–TR3.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/bridge.go) | `Code` | 38 | Hàm: `LoadDirectory()`, `Facts()` |
| [classifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/classifier.go) | `Code` | 118 | Kiểu: `MessageKind`, `Classification`, `MessageClassifier`, `RuleMessageClassifier`. Hàm: `NewRuleMessageClassifier()`, `Classify()` |
| [conformer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/conformer.go) | `Code` | 244 | Hàm nội bộ hỗ trợ package. |
| [dedup.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/dedup.go) | `Code` | 118 | Kiểu: `Deduplicator`. Hàm: `NewDeduplicator()`, `MarkKey()`, `CheckTR2()`, `ApplyTR3()` |
| [dedup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/dedup_test.go) | `Test` | 66 | Kiểm thử 2 ca: `TestDuplicateRecordAcrossTwoFilesCountedOnce`, `TestResentMessageWithinWindowNotDoubleCounted`. |
| [duplicate_key_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/duplicate_key_test.go) | `Test` | 40 | Kiểm thử 1 ca: `TestDuplicateKeyRecordQuarantined`. |
| [ingest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest.go) | `Code` | 194 | Kiểu: `Observation`, `Quarantine`, `Result`, `Ingester`. Hàm: `Run()`, `Ingest()` |
| [ingest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest_test.go) | `Test` | 260 | Kiểm thử 2 ca: `TestIngestFiveFormatsToObservationsOrQuarantine`, `TestLoadSourcesRejectsBrokenMaps`. |
| [missing_empty_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/missing_empty_test.go) | `Test` | 190 | Kiểm thử 5 ca: `TestDeclaredSourceMissingFileStopsIngest`, `TestMissingRequiredInputFileStopsIngest`, `TestEmptyStructuredFileStopsIngest` (+2). |
| [notes_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/notes_test.go) | `Test` | 81 | Kiểm thử 2 ca: `TestFactPreservesInferenceNote`, `TestFactPreservesInferenceNoteViaPG`. |
| [pdf_reader.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/pdf_reader.go) | `Code` | 105 | Kiểu: `TextExtractor`, `ContextTextExtractor`, `PdfToText`. Hàm: `PDFTextContext()`, `PDFText()` |
| [phase1_audit_fixes_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/phase1_audit_fixes_test.go) | `Test` | 137 | Kiểm thử 5 ca: `TestPhase1Fix2_ReaderRegistryOCP`, `TestPhase1Fix3_ExcelVerticalMergedCells`, `TestPhase1Fix5_BoundedFileSizeGuard` (+2). |
| [provenance_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/provenance_test.go) | `Test` | 119 | Kiểm thử 2 ca: `TestFactPreservesReporterAndTimestamp`, `TestFactPreservesProvenanceViaPG`. |
| [readers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/readers.go) | `Code` | 275 | Kiểu: `FormatReader`, `ReaderRegistry`. Hàm: `NewReaderRegistry()`, `Register()`, `Has()`, `Read()` |
| [schema_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/schema_test.go) | `Test` | 130 | Kiểm thử 2 ca: `TestPackDeclaredCatalogSchema`, `TestMalformedCatalogSchemaRejected`. |
| [sources.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/sources.go) | `Code` | 186 | Kiểu: `FileSpec`, `SourceSpec`, `EntityList`, `FreeTextEntity` (+1). Hàm: `EffectiveResendWindow()`, `LoadSources()` |

### `data/normalization/` — 38 tệp
- **Thuộc:** `Phase 1 — Control Kernel (S2)` — Chuẩn hóa tiếng Việt & số liệu từ `lexicon.yaml` (tách SRP: `date.go`, `day_month.go`, `clock.go`, `question_split.go`, `unit_match.go`, `lexicon_compile.go`, `numwords_parser.go`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [approx_markers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/approx_markers_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestPackApproxSymbolMarkers`. |
| [clause_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context.go) | `Code` | 189 | Kiểu: `Asks`. Hàm: `Empty()`, `Timed()`, `AsksOf()`, `Missing()` |
| [clause_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context_test.go) | `Test` | 107 | Kiểm thử 4 ca: `TestAsksOf`, `TestAsksMissing`, `TestSplitQuestions` (+1). |
| [clause_subject_split_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_subject_split_test.go) | `Test` | 26 | Kiểm thử 1 ca: `TestSplitQuestionsOmittedSubjectClause`. |
| [clock.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clock.go) | `Code` | 122 | Hàm nội bộ hỗ trợ package. |
| [count_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/count_nouns_test.go) | `Test` | 45 | Kiểm thử 2 ca: `TestContentWordsStripsCountNouns`, `TestStandaloneScaleWord`. |
| [date.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/date.go) | `Code` | 206 | Hàm nội bộ hỗ trợ package. |
| [day_month.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/day_month.go) | `Code` | 184 | Hàm nội bộ hỗ trợ package. |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine.go) | `Code` | 265 | Kiểu: `Options`. Hàm: `MultiplierAliases()`, `Normalize()`, `Raw()`, `Convert()` |
| [engine_formats_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_formats_test.go) | `Test` | 90 | Kiểm thử 4 ca: `TestConfusableCharsFoldedToCanonical`, `TestInvisibleCharsDoNotSplitNumbers`, `TestLayoutReadsUnitBeforeAndInBrackets` (+1). |
| [engine_invalid_dates_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_invalid_dates_test.go) | `Test` | 74 | Kiểm thử 3 ca: `TestInvalidDatesRecorded`, `TestValidDatesAndNumbersNotFlaggedInvalid`, `TestInvalidDateDoesNotMutateSpans`. |
| [engine_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_r_test.go) | `Test` | 278 | Kiểm thử 8 ca: `TestSpelledMonthYearPreservesYear`, `TestDailyRateNotParsedAsSpecificDate`, `TestSwappedOrOutOfRangeDatesFlaggedInvalid` (+5). |
| [engine_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_test.go) | `Test` | 305 | Kiểm thử 12 ca: `TestTwoDigitYearAndDotDashDates`, `TestExtendedDateRequiresLeadingDayWord`, `TestInvalidDotDashDatesRecorded` (+9). |
| [engine_space_thousands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_space_thousands_test.go) | `Test` | 217 | Kiểm thử 5 ca: `TestSpaceSeparatedThousands`, `TestUncertainSpaceThousandsMidText`, `TestStructuredSpaceThousandsAlwaysCertain` (+2). |
| [engine_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_test.go) | `Test` | 251 | Kiểm thử 6 ca: `TestNormalizeVectors`, `TestCanonicalTextReplacesNormalizedForms`, `TestInferredUnitHasLowerConfidence` (+3). |
| [lexicon.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/lexicon.go) | `Code` | 204 | Kiểu: `Lexicon`, `UnitDef`, `MultiplierDef`, `TermDef` (+4). Hàm: `Compile()` |
| [lexicon_compile.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/lexicon_compile.go) | `Code` | 175 | Hàm: `Unit()`, `Units()`, `UnitsOf()`, `Term()` |
| [matchers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/matchers.go) | `Code` | 204 | Hàm: `SpaceGroup()`, `UncertainGroup()`, `GroupSplitsName()` |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_fix_test.go) | `Test` | 29 | Kiểm thử 2 ca: `TestSplitQuestionsParallelSubjectClauses`, `TestContentWordsShorthandMatchesTerm`. |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_spans_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestMergeAccentedCountWords`. |
| [multidomain_proof_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/multidomain_proof_test.go) | `Test` | 172 | Kiểm thử 1 ca: `TestMultiDomainNormalizationProof`. |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/number_phrases_test.go) | `Test` | 188 | Kiểm thử 2 ca: `TestNumberPhraseWithoutMultiplier`, `TestStandaloneScaleWordAsShorthand`. |
| [numparse.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numparse.go) | `Code` | 80 | Hàm nội bộ hỗ trợ package. |
| [numwords_parser.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numwords_parser.go) | `Code` | 179 | Hàm: `HasNumberWord()` |
| [numwords_vi.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numwords_vi.go) | `Code` | 189 | Hàm: `AmbiguousNumberWords()`, `HasThousandsWord()` |
| [pack_nouns_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_context_test.go) | `Test` | 51 | Kiểm thử 1 ca: `TestConstructionPackLabelAndCountNouns`. |
| [pack_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_test.go) | `Test` | 57 | Kiểm thử 1 ca: `TestPackDeclaredLabelAndCountNouns`. |
| [parts_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/parts_test.go) | `Test` | 201 | Kiểm thử 7 ca: `TestParseLocaleNumber`, `TestParseViNumberWords`, `TestHasThousandsWord` (+4). |
| [postprocess.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/postprocess.go) | `Code` | 137 | Hàm nội bộ hỗ trợ package. |
| [qualifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier.go) | `Code` | 255 | Kiểu: `QualifierKind`, `Qualifier`. Hàm: `PeriodWordBefore()`, `PeriodQualifier()`, `LabelContext()`, `DashDateAt()` |
| [qualifier_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier_test.go) | `Test` | 31 | Kiểm thử 1 ca: `TestPeriodWordBefore`. |
| [question_split.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/question_split.go) | `Code` | 159 | Hàm: `SplitQuestions()`, `ContentWords()`, `CoveredBy()` |
| [ratio_words_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/ratio_words_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestRatioPhraseDoesNotEmitBillion`, `TestRatioABNotParsedAsDateTime`. |
| [shared_raw_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/shared_raw_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestRawMatchesNormalizeOutput`. |
| [stress_30_cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/stress_30_cases_test.go) | `Test` | 420 | Kiểm thử 1 ca: `TestNormalization30RealWorldCases`. |
| [text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text.go) | `Code` | 263 | Hàm: `NFC()`, `FoldRune()`, `Fold()`, `ToneKey()` (+4) |
| [text_nfd_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text_nfd_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestFoldAndHasDiacriticHandleNFDInput`. |
| [unit_match.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/unit_match.go) | `Code` | 200 | Hàm nội bộ hỗ trợ package. |

### `data/sourceoftruth/` — 7 tệp
- **Thuộc:** `Phase 2 — Data Plane` — Danh mục chỉ số (tiền biên dịch `minRat`/`maxRat`, `authBySource` `O(1)`), hòa giải `*big.Rat` (`query.go` + `derive.go`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [aggregate_last_multi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/aggregate_last_multi_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestPhase1Fix6_AggregateLastAcrossMultipleEntities`. |
| [catalog.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/catalog.go) | `Code` | 232 | Kiểu: `MetricDef`, `SourceRank`, `DerivedDef`, `Catalog`. Hàm: `SourceLabel()`, `Compile()`, `InRange()`, `MetricIDs()` (+2) |
| [derive.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/derive.go) | `Code` | 183 | Kiểu: `MemoryStore`. Hàm: `PeriodKey()`, `Derive()`, `CompareID()`, `Compare()` (+1) |
| [derived_operands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/derived_operands_test.go) | `Test` | 50 | Kiểm thử 1 ca: `TestDerivedDifferenceRequiresBothOperands`. |
| [property_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/property_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestPropertyNonNegativeSumAndDerivedMetrics`. |
| [query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query.go) | `Code` | 198 | Kiểu: `Observation`, `Fact`, `Store`, `MetricQuery` (+1). Hàm: `Query()` |
| [query_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query_test.go) | `Test` | 221 | Kiểm thử 10 ca: `TestSameSourceSameDayAggregates`, `TestDifferentSourcesReconciledByAuthority`, `TestDistinctMetricsDoNotOverwriteEachOther` (+7). |

### `db/` — 1 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Nhúng SQL migrations (`//go:embed`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [migrations.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations.go) | `Code` | 6 | Hàm nội bộ hỗ trợ package. |

### `db/migrations/` — 12 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Tệp SQL migration & chính sách RLS PostgreSQL.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [0001_win.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0001_win.sql) | `SQL` | 77 | Migration/schema SQL `0001_win.sql`. |
| [0002_dinh_danh_eais.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0002_dinh_danh_eais.sql) | `SQL` | 29 | Migration/schema SQL `0002_dinh_danh_eais.sql`. |
| [0003_kho_vet_ben.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0003_kho_vet_ben.sql) | `SQL` | 89 | Migration/schema SQL `0003_kho_vet_ben.sql`. |
| [0004_phieu_chenh_lech.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0004_phieu_chenh_lech.sql) | `SQL` | 115 | Migration/schema SQL `0004_phieu_chenh_lech.sql`. |
| [0005_audit_va_tenant.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0005_audit_va_tenant.sql) | `SQL` | 33 | Migration/schema SQL `0005_audit_va_tenant.sql`. |
| [0006_so_nap_du_lieu.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0006_so_nap_du_lieu.sql) | `SQL` | 39 | Migration/schema SQL `0006_so_nap_du_lieu.sql`. |
| [0007_tai_lieu_phien_ban.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0007_tai_lieu_phien_ban.sql) | `SQL` | 18 | Migration/schema SQL `0007_tai_lieu_phien_ban.sql`. |
| [0008_vector_tai_lieu.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0008_vector_tai_lieu.sql) | `SQL` | 21 | Migration/schema SQL `0008_vector_tai_lieu.sql`. |
| [0009_kho_bao_cao_ngay.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0009_kho_bao_cao_ngay.sql) | `SQL` | 159 | Migration/schema SQL `0009_kho_bao_cao_ngay.sql`. |
| [0010_tenant_khong_rong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0010_tenant_khong_rong.sql) | `SQL` | 26 | Migration/schema SQL `0010_tenant_khong_rong.sql`. |
| [0011_ghi_chu_suy_luan.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0011_ghi_chu_suy_luan.sql) | `SQL` | 7 | Migration/schema SQL `0011_ghi_chu_suy_luan.sql`. |
| [0012_auth_sso_sessions.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0012_auth_sso_sessions.sql) | `SQL` | 40 | Migration/schema SQL `0012_auth_sso_sessions.sql`. |

### `deploy/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `deploy/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [docker-compose.yml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/deploy/docker-compose.yml) | `YAML` | 28 | Cấu hình/dữ liệu YAML `docker-compose.yml`. |
| [lab-chat-db.yml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/deploy/lab-chat-db.yml) | `YAML` | 27 | Cấu hình/dữ liệu YAML `lab-chat-db.yml`. |

### `docs/g7/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `docs/g7/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [HOP-DONG-G7.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/HOP-DONG-G7.md) | `Docs` | 222 | Markdown: *Hợp đồng benchmark G7 — Fuel Truth Benchmark (W-G7 / R1)*. |

### `docs/g7/holdout/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `docs/g7/holdout/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [h1.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout/h1.yaml) | `YAML` | 1236 | Cấu hình/dữ liệu YAML `h1.yaml`. |

### `docs/g7/holdout-h3/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `docs/g7/holdout-h3/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [h3.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout-h3/h3.yaml) | `YAML` | 1804 | Cấu hình/dữ liệu YAML `h3.yaml`. |

### `docs/g7/holdout-h4/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `docs/g7/holdout-h4/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [h4.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout-h4/h4.yaml) | `YAML` | 1760 | Cấu hình/dữ liệu YAML `h4.yaml`. |

### `evals/` — 11 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `evals/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [cases.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases.go) | `Code` | 110 | Kiểu: `Case`. Hàm: `Load()`, `Validate()`, `Categories()` |
| [cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases_test.go) | `Test` | 57 | Kiểm thử 2 ca: `TestDropCaseTenantValidContract`, `TestKiemCaChanCaHong`. |
| [g7.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7.go) | `Code` | 265 | Kiểu: `G7Class`, `G7McNemarResult`, `G7Rule`, `G7Verdict`. Hàm: `Rule()`, `CompareG7()` |
| [g7_attack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_attack_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestG7ScorerAttacks`. |
| [g7_eval.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_eval.go) | `Code` | 270 | Hàm: `McNemarExact()`, `Format()`, `G7ContentReport()` |
| [g7_report.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_report.go) | `Code` | 234 | Kiểu: `G7CounterConfig`, `G7Counter`, `G7Counts`. Hàm: `NewG7Counter()`, `Leaks()`, `Unsupported()`, `Count()` (+1) |
| [g7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_test.go) | `Test` | 772 | Kiểm thử 24 ca: `TestCompareG7EachRuleBlocksAlone`, `TestCompareG7UsesMedianOfThreeRuns`, `TestCompareG7RejectsInputsThatAreNotComparable` (+21). |
| [runner.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner.go) | `Code` | 194 | Kiểu: `Asker`, `ModelCounter`, `CaseResult`, `Report`. Hàm: `RunWin()`, `ByClass()`, `Summary()`, `ViNumber()` |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner_test.go) | `Test` | 120 | Kiểm thử 4 ca: `TestRunWinCatchesEachKindOfWrongAnswer`, `TestRunWinChamSoLanGoiModel`, `TestViNumber` (+1). |
| [win.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win.go) | `Code` | 139 | Kiểu: `WinSuite`, `WinCase`, `WinExpect`, `WinValue`. Hàm: `LoadWinSuite()`, `ValidateWinSuite()`, `WinGateCounts()` |
| [win_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win_test.go) | `Test` | 96 | Kiểm thử 2 ca: `TestWinCaseFilesAreValid`, `TestWinGatesBlockBadSuites`. |

### `evals/baseline/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `evals/baseline/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [baseline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline.go) | `Code` | 86 | Kiểu: `RAG`. Hàm: `New()`, `Ask()`, `ModelCalls()`, `ResetModelCalls()` |
| [baseline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline_test.go) | `Test` | 290 | Kiểm thử 9 ca: `TestAskCallsModelExactlyOncePerQuestion`, `TestAskDoesNotFilterByRole`, `TestAskWithoutEvidenceIsInsufficient` (+6). |

### `evals/mcnemar/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `evals/mcnemar/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main.go) | `Code` | 104 | Hàm nội bộ hỗ trợ package. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main_test.go) | `Test` | 77 | Kiểm thử 2 ca: `TestMcNemarExactDerivedNumberTay`, `TestMcNemarCompoundTwoFile`. |

### `evals/rag/` — 13 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `evals/rag/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [case_study_check_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_check_test.go) | `Test` | 123 | Kiểm thử 2 ca: `TestMapDropQuery`, `TestDanhGiaTangSai`. |
| [case_study_holdout_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_holdout_test.go) | `Test` | 369 | Kiểm thử 11 ca: `TestReadDropHoldout`, `TestDanhPriceHoldout`, `TestTangData` (+8). |
| [case_study_infra_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_infra_test.go) | `Test` | 111 | Kiểm thử 3 ca: `TestInfraUnscoredAllowed`, `TestDauCauHinh`, `TestEngineFromKeyNoRequireEmbedding`. |
| [case_study_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_test.go) | `Test` | 1498 | Kiểm thử 1 ca: `TestCaseStudy`. |
| [comparison_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/comparison_test.go) | `Test` | 193 | Kiểm thử 2 ca: `TestCompareThreeHe`, `TestCompareThreeHeTrenS7`. |
| [decision_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/decision_test.go) | `Test` | 406 | Kiểm thử 2 ca: `TestSlowChunk`, `TestDecisionPrice`. |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/doc.go) | `Code` | 1 | Hàm nội bộ hỗ trợ package. |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/pg_test.go) | `Test` | 124 | Kiểm thử 2 ca: `TestCaseKnowledgeViaPG`, `TestScopeViaPG`. |
| [ragcases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/ragcases_test.go) | `Test` | 218 | Kiểm thử 1 ca: `TestCaseKnowledge`. |
| [real_engine_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/real_engine_test.go) | `Test` | 145 | Kiểm thử 1 ca: `TestRealEngine`. |
| [s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s4_test.go) | `Test` | 363 | Kiểm thử 2 ca: `TestS4PhuongAn`, `TestChamS4`. |
| [s7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s7_test.go) | `Test` | 354 | Kiểm thử 3 ca: `TestS7DropPhatTrien`, `TestS7DropPhatTrienViaPG`, `TestS7PhepDoPhanBiet`. |
| [scale_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/scale_test.go) | `Test` | 92 | Hàm hỗ trợ kiểm thử (test helper/fixture). |

### `evals/testdata/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `evals/testdata/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [g7-tan-cong-lech.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/testdata/g7-tan-cong-lech.txt) | `Data` | 119 | Tệp `g7-tan-cong-lech.txt`. |
| [g7-tan-cong.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/testdata/g7-tan-cong.json) | `JSON` | 1538 | Tệp `g7-tan-cong.json`. |

### `examples/01-knowledge-base/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/01-knowledge-base/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/README.md) | `Docs` | 58 | Markdown: *Ví dụ 01 — kho tri thức trung tính*. |
| [kho_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/kho_test.go) | `Test` | 162 | Kiểm thử 3 ca: `TestCorpusKnowledgeDuplicateCompute`, `TestCorpusKnowledgeDuplicateComputeViaPG`, `TestQuantityHoiDuplicateCompute`. |
| [malformed_probe_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/malformed_probe_test.go) | `Test` | 211 | Kiểm thử 1 ca: `TestThamDoKieuHongRAG`. |

### `examples/01-knowledge-base/docs/` — 6 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/01-knowledge-base/docs/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/acl.json) | `JSON` | 6 | Tệp `acl.json`. |
| [bao-mat.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/bao-mat.md) | `Docs` | 9 | Markdown: *Quy định bảo mật tài khoản quản trị*. |
| [lam-them-nhap.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/lam-them-nhap.md) | `Docs` | 8 | Markdown: *Quy trình đăng ký làm thêm giờ*. |
| [mua-sam.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/mua-sam.md) | `Docs` | 16 | Markdown: *Quy trình mua sắm văn phòng phẩm và thiết bị*. |
| [nghi-phep-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/nghi-phep-v1.md) | `Docs` | 10 | Markdown: *Quy trình xin nghỉ phép năm*. |
| [nghi-phep-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/nghi-phep-v2.md) | `Docs` | 10 | Markdown: *Quy trình xin nghỉ phép năm*. |

### `examples/01-knowledge-base/pack/` — 6 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/01-knowledge-base/pack/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/intents.yaml) | `YAML` | 13 | Cấu hình/dữ liệu YAML `intents.yaml`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/lexicon.yaml) | `YAML` | 11 | Cấu hình/dữ liệu YAML `lexicon.yaml`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/metrics.yaml) | `YAML` | 2 | Cấu hình/dữ liệu YAML `metrics.yaml`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/pack.yaml) | `YAML` | 6 | Cấu hình/dữ liệu YAML `pack.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/policy.yaml) | `YAML` | 6 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/templates.yaml) | `YAML` | 16 | Cấu hình/dữ liệu YAML `templates.yaml`. |

### `examples/02-sme-minimal/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/02-sme-minimal/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/README.md) | `Docs` | 34 | Markdown: *Ví dụ 02 — SME bán hàng tối thiểu*. |
| [sme_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/sme_test.go) | `Test` | 92 | Kiểm thử 2 ca: `TestIngestDataSME`, `TestLuongHoiSME`. |

### `examples/02-sme-minimal/data/sme-mau/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/02-sme-minimal/data/sme-mau/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [danh-muc.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/danh-muc.json) | `JSON` | 13 | Tệp `danh-muc.json`. |
| [doanh-thu.csv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/doanh-thu.csv) | `Data` | 4 | Tệp `doanh-thu.csv`. |
| [phieu-xuat.csv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/phieu-xuat.csv) | `Data` | 7 | Tệp `phieu-xuat.csv`. |

### `examples/02-sme-minimal/pack/` — 7 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/02-sme-minimal/pack/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/intents.yaml) | `YAML` | 32 | Cấu hình/dữ liệu YAML `intents.yaml`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/lexicon.yaml) | `YAML` | 15 | Cấu hình/dữ liệu YAML `lexicon.yaml`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/metrics.yaml) | `YAML` | 20 | Cấu hình/dữ liệu YAML `metrics.yaml`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/pack.yaml) | `YAML` | 6 | Cấu hình/dữ liệu YAML `pack.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/policy.yaml) | `YAML` | 4 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/sources.yaml) | `YAML` | 20 | Cấu hình/dữ liệu YAML `sources.yaml`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/templates.yaml) | `YAML` | 12 | Cấu hình/dữ liệu YAML `templates.yaml`. |

### `examples/step1-flow-demo/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `examples/step1-flow-demo/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/step1-flow-demo/main.go) | `Code` | 249 | Hàm nội bộ hỗ trợ package. |

### `execution/commands/` — 33 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Đường lệnh ghi dữ liệu (idempotency, ticket/audit, tool policy, PostgreSQL store).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [a25_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a25_test.go) | `Test` | 52 | Kiểm thử 1 ca: `TestA25QueryCommandVaoQuantityHoiNoNoiAlreadyCreateTicket`. |
| [a29_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a29_trace_test.go) | `Test` | 42 | Kiểm thử 1 ca: `TestA29CTracePermissionDeniedNoSplitNoBalanceLoadAndOutOfScope`. |
| [audit_limit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/audit_limit_test.go) | `Test` | 52 | Kiểm thử 1 ca: `TestAuditSeparateNoCancelByBenGoiAndWithHanSeparate`. |
| [boundary_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/boundary_test.go) | `Test` | 71 | Kiểm thử 1 ca: `TestBoundaryImport`. |
| [command.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command.go) | `Code` | 167 | Kiểu: `Status`, `ReasonCode`, `Retry`, `Request` (+3). Hàm: `HTTPStatus()`, `FaultClass()`, `MarshalJSON()` |
| [command_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command_test.go) | `Test` | 88 | Kiểm thử 4 ca: `TestBangMaLyDo`, `TestDoneAndLayerError`, `TestDetailNoLeakOnlyTietNoiDrop` (+1). |
| [executor.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/executor.go) | `Code` | 141 | Hàm nội bộ hỗ trợ package. |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/export_test.go) | `Test` | 17 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [fake_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/fake_test.go) | `Test` | 742 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [fault_injection_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/fault_injection_test.go) | `Test` | 564 | Kiểm thử 14 ca: `TestFaultInjectionChinNameDiem`, `TestFaultInjectionReachValidSingleLane`, `TestFaultInjectionF1VersionBeforeWhenOpenGiaoDich` (+11). |
| [idempotency.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/idempotency.go) | `Code` | 206 | Hàm nội bộ hỗ trợ package. |
| [k1v2_idem_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_idem_test.go) | `Test` | 407 | Kiểm thử 10 ca: `TestR5ThayTicketOfVersionSinhChangeThenReplay`, `TestR5ThayTicketOpenWhenKeyJustIsValidForNoiValidDifferentThenIsKeyValidAgain`, `TestR5NoReturnAgainAllowedNumberCommandThenStoreUnavailable` (+7). |
| [k1v2_input_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_input_test.go) | `Test` | 409 | Kiểm thử 12 ca: `TestC4ReadDanhSectionValidSingleLaneForEachKindKey`, `TestC4ComputeScopeTrenSameAnhChupWithLaneReadDanhSection`, `TestStepFaultArrayLabelThatOfThanhPhanHong` (+9). |
| [k1v2_replay_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_replay_test.go) | `Test` | 269 | Kiểm thử 6 ca: `TestReplayTicketEachLechValidSingleForThenVerifyMismatch`, `TestReplayWhenReplayLechValidSingleForThenVerifyMismatch`, `TestSameKeyDifferentMetricIsKeyValidAgain` (+3). |
| [pgticket.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket.go) | `Code` | 306 | Kiểu: `TxBeginner`, `PGStore`. Hàm: `NewPGStore()`, `FindLedger()`, `FindOpenTicket()`, `WriteTicket()` (+2) |
| [pgticket_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_dev_test.go) | `Test` | 513 | Kiểm thử 20 ca: `TestPGA01SendChangeSequential`, `TestPGA02SendChangeLineThoiF7`, `TestPGA02bDuaDifferentNoiValidF7` (+17). |
| [pgticket_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_env_test.go) | `Test` | 327 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [pgticket_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_test.go) | `Test` | 991 | Kiểm thử 18 ca: `TestPGTicketReplayValidTungField`, `TestPGTicketReplayNumberAmAndFieldEmpty`, `TestPGTicketReplayOnlyGetValidKey` (+15). |
| [pgticket_u1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_u1_test.go) | `Test` | 688 | Kiểm thử 1 ca: `TestU1BoundaryCommit`. |
| [pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline.go) | `Code` | 316 | Hàm: `New()`, `Run()`, `Malformed()` |
| [pipeline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline_test.go) | `Test` | 860 | Kiểm thử 33 ca: `TestA01SendChangeSequential`, `TestA02SendChangeLineThoiF7`, `TestA02bDuaDifferentNoiValidF7` (+30). |
| [q11_single_role_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/q11_single_role_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestQ11PermissionAndScopeSameSingleRole`. |
| [runner_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_dev_test.go) | `Test` | 43 | Kiểm thử 2 ca: `TestCasePhatTrienDropSmall`, `TestCaPhatTrienPG`. |
| [runner_holdout_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_holdout_test.go) | `Test` | 83 | Kiểm thử 1 ca: `TestDropRunHoldout`. |
| [runner_selftest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_selftest_test.go) | `Test` | 415 | Kiểm thử 12 ca: `TestRunnerValidCasesHaveNoShapeErrors`, `TestDropRunCaseInvalidHinhInProgressIsDo`, `TestDropRunRepeatOpenByOrderKhai` (+9). |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_test.go) | `Test` | 1564 | Kiểm thử 1 ca: `TestMain`. |
| [tools.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools.go) | `Code` | 139 | Kiểu: `Tool`, `Tools`. Hàm: `Get()`, `Names()`, `LoadTools()` |
| [tools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools_test.go) | `Test` | 139 | Kiểm thử 4 ca: `TestLoadToolsValidMockPack`, `TestLoadToolsRuleIngest`, `TestLoadToolsMissingFile` (+1). |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace.go) | `Code` | 64 | Hàm: `NewRecord()` |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_test.go) | `Test` | 260 | Kiểm thử 4 ca: `TestNewRecordLuotDone`, `TestNewRecordEachKetCuc`, `TestNewRecordNoLeakPhanBietMachineAndValue` (+1). |
| [trace_unknown_field_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_unknown_field_test.go) | `Test` | 39 | Kiểm thử 1 ca: `TestTraceC0NoWriteNameFieldIs`. |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/types.go) | `Code` | 183 | Kiểu: `Step`, `Outcome`, `Caller`, `EvidenceSnap` (+10) |
| [verify_audit.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/verify_audit.go) | `Code` | 212 | Hàm nội bộ hỗ trợ package. |

### `execution/commands/testdata/chay/` — 5 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `execution/commands/testdata/chay/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [ca-phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/ca-phat-trien.yaml) | `YAML` | 619 | Cấu hình/dữ liệu YAML `ca-phat-trien.yaml`. |
| [policy-them.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/policy-them.yaml) | `YAML` | 4 | Cấu hình/dữ liệu YAML `policy-them.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/policy.yaml) | `YAML` | 8 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [the-gioi-phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/the-gioi-phat-trien.yaml) | `YAML` | 81 | Cấu hình/dữ liệu YAML `the-gioi-phat-trien.yaml`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/tools.yaml) | `YAML` | 7 | Cấu hình/dữ liệu YAML `tools.yaml`. |

### `execution/commands/testdata/pack/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `execution/commands/testdata/pack/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/metrics.yaml) | `YAML` | 18 | Cấu hình/dữ liệu YAML `metrics.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/policy.yaml) | `YAML` | 4 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/tools.yaml) | `YAML` | 7 | Cấu hình/dữ liệu YAML `tools.yaml`. |

### `execution/reports/` — 24 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Quản trị báo cáo hiện trường (tách SRP `pg.go`/`pg_tx.go`, `decide.go`/`decide_apply.go`, `types.go`/`types_methods.go`, bảng `heldAllowedDecisions`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/decide.go) | `Code` | 205 | Hàm: `Error()`, `Unwrap()`, `Unwrap()` |
| [decide_apply.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/decide_apply.go) | `Code` | 176 | Hàm nội bộ hỗ trợ package. |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/doc.go) | `Code` | 1 | Hàm nội bộ hỗ trợ package. |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine.go) | `Code` | 220 | Hàm: `Error()` |
| [engine_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine_ops.go) | `Code` | 348 | Hàm nội bộ hỗ trợ package. |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/helpers_test.go) | `Test` | 175 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [lc_map_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/lc_map_test.go) | `Test` | 80 | Kiểm thử 1 ca: `TestLCMap_EachLayerCaseOfUnitWithItNhatSingleTest`. |
| [memory.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/memory.go) | `Code` | 240 | Kiểu: `Memory`. Hàm: `NewMemory()`, `Deliver()`, `DeliverBatch()`, `Decide()` (+8) |
| [normalize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize.go) | `Code` | 46 | Hàm: `NormalizeText()`, `MakeUnitKey()` |
| [normalize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize_test.go) | `Test` | 116 | Kiểm thử 3 ca: `TestChuanHoaChu_5_2`, `TestMakeUnitKey_2_4`, `TestVanTay_TR2_TruongThamGia`. |
| [pg.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg.go) | `Code` | 236 | Kiểu: `TxBeginner`, `PG`. Hàm: `NewPG()`, `Deliver()`, `DeliverBatch()`, `Decide()` (+6) |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg_test.go) | `Test` | 532 | Kiểm thử 8 ca: `TestPGSchema_RLSAndPermissionOnlyAdd`, `TestPGMigration_RunAgainHoiFromSideStatusDich`, `TestPGRLS_TwoTenantNoRoAndPermissionOnlyAdd` (+5). |
| [pg_tx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg_tx.go) | `Code` | 222 | Hàm: `Receipt()`, `Totals()` |
| [stage2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/stage2_test.go) | `Test` | 342 | Kiểm thử 14 ca: `TestMaLyDo_DanhSachDongKhopBang34`, `TestLC07_InputWithoutFieldTenant`, `TestBB8_NoTenantInNguCanh_RejectUnscoredData` (+11). |
| [store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/store.go) | `Code` | 151 | Kiểu: `StaleDecisionError`, `Options`, `Command`, `Receipt` (+1). Hàm: `Error()`, `Is()`, `BuildReceipt()`, `Conserved()` |
| [tr12.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12.go) | `Code` | 76 | Hàm nội bộ hỗ trợ package. |
| [tr12_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12_test.go) | `Test` | 293 | Kiểm thử 11 ca: `TestLC21_TR1_SameKeySameNoiValid_Duplicate`, `TestLC22_TR2_DifferentCodeMsgSameNoiValidHourNguoiSend_Duplicate`, `TestLC23_IngestAgainNguyenLeak_EachUnitDuplicate_StatusEndSameExhausted` (+8). |
| [tr3.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3.go) | `Code` | 193 | Hàm nội bộ hỗ trợ package. |
| [tr3_exhaust_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_exhaust_test.go) | `Test` | 171 | Kiểm thử 1 ca: `TestR601_DuyetExhaustedNoGianThreeVersion`. |
| [tr3_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_lock_test.go) | `Test` | 341 | Kiểm thử 6 ca: `TestKeySequential_EachLaneReadGroupWithKeyBefore_KeyIncreaseDan`, `TestKeySequential_FixMsgChangeCellSangCellWithKeySmallThan_RunAgainStillValid`, `TestLC74_TwoMoneyTrinhLineThoi_ValidSingleVersionAcceptedSingleVersionHeld` (+3). |
| [tr3_prop_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_prop_test.go) | `Test` | 587 | Kiểm thử 5 ca: `TestR601_PhepCheckComputeChat_AfterEachEvent_DropSinhNgauNhien`, `TestR601_DropSinhWithSlowDuongRoiGroup`, `TestDropSinh_OffTop_SameHatSameSameResult` (+2). |
| [tr3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_test.go) | `Test` | 1012 | Kiểm thử 36 ca: `TestLC24_SendAgainAfterRoleMinute_SameNguoiSameText_VersionAfterHeldPossibleDuplicate`, `TestLC25_NguoiDifferentBaoSameInW_VersionSendAfterHeld_BoundaryW`, `TestLC26_NoMergeOan_TwoMsgDifferentGroupHoacXaThanW_CaseTwoAccepted` (+33). |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/types.go) | `Code` | 207 | Kiểu: `Outcome`, `Disposition`, `Kind`, `Reason` (+6). Hàm: `Outcome()`, `AllReasons()`, `ReasonsOf()` |
| [types_methods.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/types_methods.go) | `Code` | 159 | Kiểu: `DeliveryEntry`, `HistoryEntry`, `Total` |

### `intelligence/intent/` — 13 tệp
- **Thuộc:** `Phase 3 — Decision Pipeline (S4)` — Phân loại ý định `O(1)` `byName`, tách mệnh đề (`clauses.go` + `clause_filters.go`), khớp tín hiệu và điền Slots.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [classify.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/classify.go) | `Code` | 247 | Hàm: `Classify()` |
| [classify_helpers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/classify_helpers.go) | `Code` | 209 | Hàm nội bộ hỗ trợ package. |
| [clause_filters.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/clause_filters.go) | `Code` | 243 | Hàm: `UnsupportedCue()` |
| [clauses.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/clauses.go) | `Code` | 251 | Hàm: `FocusClause()` |
| [intent_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_regression_r_test.go) | `Test` | 87 | Kiểm thử 2 ca: `TestQueryProcedurePureMultipleEntityNoSpuriousClarification`, `TestClausesOf`. |
| [intent_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_regression_test.go) | `Test` | 112 | Kiểm thử 2 ca: `TestCompoundQueryMetricsAndProcedureIfEntityHoacInvalidDateThenKeepsIntentMetrics`, `TestNestedPeriodIsSinglePeriodNarrowIsPeriodOfSlot`. |
| [intent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_test.go) | `Test` | 526 | Kiểm thử 13 ca: `TestDataRouteRequiresCapability`, `TestFocusClause`, `TestSlotSingleValuePowerNhuLegacy` (+10). |
| [intent_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_why_test.go) | `Test` | 240 | Kiểm thử 6 ca: `TestClassifyExplainFullMatchAndPartialMatch`, `TestClassifySourceCandidateClarify`, `TestClassifySourceCandidateNoDuplicates` (+3). |
| [pack_labels_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/pack_labels_test.go) | `Test` | 67 | Kiểm thử 2 ca: `TestHasFigureReadLabelPackDeclared`, `TestSuggestAmbiguousByTypeParentPackDeclared`. |
| [signals.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/signals.go) | `Code` | 293 | Hàm: `ValidSignal()` |
| [slot_helpers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/slot_helpers.go) | `Code` | 332 | Hàm nội bộ hỗ trợ package. |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/types.go) | `Code` | 338 | Kiểu: `Def`, `Unsupported`, `Options`, `SlotDef` (+5). Hàm: `SetOptions()`, `Compile()`, `Installed()`, `MetricKeywords()` (+4) |
| [uninstalled_route_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/uninstalled_route_test.go) | `Test` | 23 | Kiểm thử 1 ca: `TestRouteUninstalledRejectedLucIngest`. |

### `intelligence/models/` — 18 tệp
- **Thuộc:** `Phase 4 — Knowledge & Models` — Cổng LLM (`gatewayFactories` Strategy Map, Messages/Chat/Embed/Rerank, retry & redact URL).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode.go) | `Code` | 55 | Hàm nội bộ hỗ trợ package. |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode_test.go) | `Test` | 123 | Kiểm thử 3 ca: `TestErrorDanDefaultYNhuLegacy`, `TestErrorDanByPack`, `TestYTypedPhanProduct`. |
| [caller.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/caller.go) | `Code` | 115 | Hàm nội bộ hỗ trợ package. |
| [chat.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat.go) | `Code` | 125 | Kiểu: `Chat`, `Answerer`. Hàm: `NewAnswerer()`, `Generate()`, `Name()`, `Generate()` |
| [chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat_test.go) | `Test` | 239 | Kiểm thử 5 ca: `TestChatGateway`, `TestBocEvidence`, `TestNewAnswerer` (+2). |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide.go) | `Code` | 101 | Kiểu: `Decide`. Hàm: `NewDecider()`, `Choice()`, `Propositions()` |
| [decide_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide_test.go) | `Test` | 106 | Kiểm thử 2 ca: `TestDecide`, `TestDecideTranTong`. |
| [embed.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed.go) | `Code` | 287 | Kiểu: `ServiceConfig`, `Embedder`, `Reranker`, `Embeddings` (+1). Hàm: `ServiceFromEnv()`, `NewEmbedder()`, `Name()`, `Embed()` (+7) |
| [embed_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed_test.go) | `Test` | 287 | Kiểm thử 6 ca: `TestEmbeddings`, `TestRerank`, `TestServiceConfig` (+3). |
| [messages.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages.go) | `Code` | 202 | Kiểu: `Messages`, `MessagesTrace`. Hàm: `SystemPrompt()`, `Generate()` |
| [messages_http.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_http.go) | `Code` | 313 | Kiểu: `Config`. Hàm: `Calls()`, `Reset()`, `LoopbackEndpoint()`, `EndpointForLog()` (+2) |
| [messages_params_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_params_test.go) | `Test` | 320 | Kiểm thử 14 ca: `TestMessagesDefaultNoSendSampling`, `TestMessagesProviderRejectTemperature`, `TestMessagesSendParamAlreadyConfig` (+11). |
| [messages_protocol_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_protocol_test.go) | `Test` | 48 | Kiểm thử 1 ca: `TestMessagesByProtocol`. |
| [messages_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_test.go) | `Test` | 135 | Kiểm thử 3 ca: `TestMessagesGateway`, `TestNewTheoCauHinh`, `TestMessagesDuaSourceName`. |
| [models.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models.go) | `Code` | 95 | Kiểu: `Request`, `Gateway`, `Extractive`. Hàm: `Generate()`, `Calls()`, `Reset()`, `FromConfig()` |
| [models_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models_test.go) | `Test` | 84 | Kiểm thử 3 ca: `TestExtractive`, `TestFromConfig`, `TestExtractiveNoiChunkSameSection`. |
| [rewrite.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite.go) | `Code` | 78 | Kiểu: `Turn`, `RewriteRequest`, `RewriteResult`, `Rewriter`. Hàm: `NewRewriter()`, `Rewrite()` |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite_test.go) | `Test` | 126 | Kiểm thử 4 ca: `TestRewriter`, `TestRewriterFromVung`, `TestRewriterIsNotGateway` (+1). |

### `intelligence/rag/` — 45 tệp
- **Thuộc:** `Phase 4 — Knowledge & Models` — Chỉ mục tri thức & truy xuất lai (tách SRP `chunker.go`/`quality_gate.go`, `semantic.go`/`diacritics.go`, `visibility.go`, `scoring.go`, `expansion.go`; tích hợp `BM25Scorer`, `BoostEngine`, `RetrievalCache`, `ScoreCalibrator`, parser `.docx`/`.xlsx` multi-sheet kèm vertical merge và `CalculateMarkdownTable` thập phân chính xác).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [adjacent_chunks_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/adjacent_chunks_test.go) | `Test` | 236 | Kiểm thử 6 ca: `TestExtendAdjacentChunks`, `TestExtendAdjacentChunksPreservesRank`, `TestExtendAppendsMatchingTables` (+3). |
| [bm25.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/bm25.go) | `Code` | 55 | Kiểu: `LexicalScorer`, `BM25Scorer` (`k1=1.5, b=0.75`). Hàm: `DefaultBM25Scorer()`. |
| [bm25_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/bm25_test.go) | `Test` | 36 | Kiểm thử chuẩn hóa độ dài chunk & bão hòa TF của `BM25Scorer`. |
| [boost.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/boost.go) | `Code` | 135 | Kiểu: `BoostRule`, `BoostEngine`. Tiền biên dịch regex tăng điểm khai báo YAML. |
| [boost_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/boost_test.go) | `Test` | 70 | Kiểm thử `BoostEngine` (validate rule, head bonus, cô lập ACL/tenant). |
| [cache.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/cache.go) | `Code` | 170 | Kiểu: `RetrievalCache` (TTL + LRU khóa theo `tenant\|workspace\|roles\|actor_scopes\|entity_scope\|asOf`). |
| [cache_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/cache_test.go) | `Test` | 71 | Kiểm thử cô lập cache theo tenant/role/scope/asOf và TTL eviction. |
| [calibrator.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/calibrator.go) | `Code` | 94 | Kiểu: `ScoreCalibrator`, `RelativePeakCalibrator` (OOS fail-closed), `SigmoidLogitCalibrator`. |
| [calibrator_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/calibrator_test.go) | `Test` | 91 | Kiểm thử hiệu chuẩn điểm rerank & im lặng fail-closed khi OOS. |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunk_floor_test.go) | `Test` | 147 | Kiểm thử 3 ca: `TestChunkFloorDisabledKeepsBehavior`, `TestChunkFloorFiltersWeakChunks`, `TestChunkFloorWithExtendedAndBeyond`. |
| [chunker.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunker.go) | `Code` | 251 | Hàm nội bộ hỗ trợ package. |
| [dedup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/dedup_test.go) | `Test` | 27 | Kiểm thử 1 ca: `TestDeduplicateContentBeforeTopK`. |
| [diacritic_restore_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/diacritic_restore_test.go) | `Test` | 132 | Kiểm thử 1 ca: `TestRestoreDiacriticsOnUnaccentedQuery`. |
| [diacritics.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/diacritics.go) | `Code` | 137 | Hàm nội bộ hỗ trợ package. |
| [doc_title_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/doc_title_test.go) | `Test` | 61 | Kiểm thử 1 ca: `TestDocumentTitleDeclaredInSource`. |
| [document_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/document_version_test.go) | `Test` | 330 | Kiểm thử 13 ca: `TestRetrieveChiBanDangHieuLuc`, `TestRetrieveTwoVersionSameDiffLucIsConflict`, `TestRetrieveWithoutVersionDiffLuc` (+10). |
| [docx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/docx.go) | `Code` | 210 | Parser `.docx` zero-dependency (`ParseDOCX`, `ParseDOCXFile`) xuất Markdown giữ nguyên heading & bảng. |
| [docx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/docx_test.go) | `Test` | 67 | Kiểm thử trích xuất heading & bảng Markdown từ `.docx`. |
| [embed_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/embed_draft_test.go) | `Test` | 73 | Kiểm thử 1 ca: `TestEmbedTextsExcludesDrafts`. |
| [expansion.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/expansion.go) | `Code` | 297 | Hàm nội bộ hỗ trợ package. |
| [markdown_loader.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/markdown_loader.go) | `Code` | 135 | Hàm: `LoadMarkdown()` |
| [pdf.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/pdf.go) | `Code` | 164 | Hàm nội bộ hỗ trợ package. |
| [pdf_text_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/pdf_text_test.go) | `Test` | 182 | Kiểm thử 4 ca: `TestPDFTextJoinsBrokenLines`, `TestPDFTextPreservesTablesAndHeaders`, `TestPDFCleanupAppliesOnlyToPDF` (+1). |
| [prompt_injection_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/prompt_injection_gate_test.go) | `Test` | 114 | Kiểm thử 4 ca: `TestGateHoldsPromptInjectionLines`, `TestGateAllowsLegitimateProcedureText`, `TestKeepPublishedStillHoldsPromptInjection` (+1). |
| [quality_gate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/quality_gate.go) | `Code` | 220 | Hàm: `KeepPublished()` |
| [quality_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/quality_gate_test.go) | `Test` | 191 | Kiểm thử 9 ca: `TestQualityGateHoldsMissingTableColumns`, `TestQualityGateHoldsShortTableRow`, `TestQualityGatePassesValidVersions` (+6). |
| [rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/rag_test.go) | `Test` | 136 | Kiểm thử 4 ca: `TestRetrieveEnforcesTenantAndACL`, `TestRetrieveDiacriticAndQueryRules`, `TestRetrieveDeterministicOrder` (+1). |
| [retrieval_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/retrieval_trace_test.go) | `Test` | 116 | Kiểm thử 1 ca: `TestRetrievalTraceReport`. |
| [scoring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/scoring.go) | `Code` | 221 | Hàm: `Retrieve()` |
| [section_exists_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/section_exists_test.go) | `Test` | 123 | Kiểm thử 2 ca: `TestMissingSectionSilencesRetrieval`, `TestMissingSubsectionSilencesRetrieval`. |
| [semantic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic.go) | `Code` | 241 | Kiểu: `Embedder`, `Reranker`, `Semantic`. Hàm: `EmbedKey()`, `EmbedTexts()` |
| [semantic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic_test.go) | `Test` | 273 | Kiểm thử 9 ca: `TestHybridFindsSemanticMatch`, `TestHybridEnforcesScope`, `TestHybridEnforcesPerVersionACL` (+6). |
| [source.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source.go) | `Code` | 337 | Kiểu: `Source`, `SourceFunc`, `SourceSpec`, `HeadingRule` (+2). Hỗ trợ `.md`, `.txt`, `.csv`, `.pdf`, `.docx`, `.xlsx` (kèm `exclude_sheets`). |
| [source_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source_test.go) | `Test` | 133 | Kiểm thử 1 ca: `TestKnowledgeSourcesLoad`. |
| [table_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/table_calc.go) | `Code` | 246 | Tính toán bảng Markdown thập phân chính xác (`CalculateMarkdownTable`) dùng `core/decimal`. |
| [table_calc_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/table_calc_test.go) | `Test` | 57 | Kiểm thử tổng/trung bình/lọc bảng Markdown thập phân chính xác. |
| [table_split_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/table_split_test.go) | `Test` | 145 | Kiểm thử 6 ca: `TestTableSplitRepeatsHeader`, `TestTableSplitCoversFullDocument`, `TestTableSplitExactChunkList` (+3). |
| [text_table_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/text_table_gate_test.go) | `Test` | 59 | Kiểm thử 2 ca: `TestTextlessDocumentHeld`, `TestTableMissingSeparatorHeld`. |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/topic_test.go) | `Test` | 110 | Kiểm thử 5 ca: `TestRetrieveOutOfCorpusTopicSilenced`, `TestRetrieveHalfOutOfCorpusTopicSilenced`, `TestRetrieveCommonWordsNotEvidence` (+2). |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/types.go) | `Code` | 135 | Kiểu: `Document`, `MemoryIndex` |
| [u3b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/u3b_test.go) | `Test` | 192 | Kiểm thử 5 ca: `TestPathSectionAndGroupList`, `TestGroupListSplitsAtCharLimit`, `TestSourceHeadingRules` (+2). |
| [visibility.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/visibility.go) | `Code` | 143 | Hàm: `NewMemoryIndex()` |
| [whole_table_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/whole_table_test.go) | `Test` | 152 | Kiểm thử 5 ca: `TestWholeTableReturnedOnAnswer`, `TestWholeTableDeduplicatesSlots`, `TestWholeTableMergesLeadInSentence` (+2). |
| [xlsx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/xlsx.go) | `Code` | 111 | Parser `.xlsx` multi-sheet (`ParseXLSXFile`) tự nối vertical merged cells & lọc `exclude_sheets` sang bảng Markdown. |
| [xlsx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/xlsx_test.go) | `Test` | 135 | Kiểm thử `.xlsx` vertical merge, `exclude_sheets`, `Collect` `.docx`/`.xlsx` và `CalculateMarkdownTable`. |

### `intelligence/router/` — 5 tệp
- **Thuộc:** `Phase 1 — Control Kernel (S5)` — Định tuyến tất định 8 cửa kiểm soát, `narrowByParent`/`narrowByScope` bất biến và bảng `routeStepTemplates`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [multi_role_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/multi_role_scope_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestRouteMultiRoleSingleRoleScope`. |
| [parent_narrowing_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/parent_narrowing_test.go) | `Test` | 45 | Kiểm thử 1 ca: `TestNarrowByPackDeclaredParentType`. |
| [router.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router.go) | `Code` | 344 | Kiểu: `Settings`, `ParentType`. Hàm: `Route()` |
| [router_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_test.go) | `Test` | 98 | Kiểm thử 3 ca: `TestAllowsIsFailClosed`, `TestRouteClarificationReasonDetails`, `TestRouteChecksSlotsInDeterministicOrder`. |
| [router_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_why_test.go) | `Test` | 203 | Kiểm thử 3 ca: `TestRouteRecordsChecksInOrder`, `TestNarrowRecordsBeforeAndAfterCandidates`, `TestRouteChecksCompareHybridAndMetricScope`. |

### `observability/traces/` — 33 tệp
- **Thuộc:** `Phase 5 — Reliability & Observability` — Ghi vết quyết định & 11 bước S0→S10 (`stepBuilder` tách `build_steps.go`/`build_exec_steps.go`, map ngược `spanToStage` `O(1)`, sanitize bí mật).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [build_exec_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/build_exec_steps.go) | `Code` | 170 | Hàm nội bộ hỗ trợ package. |
| [build_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/build_steps.go) | `Code` | 201 | Hàm: `BuildSteps()` |
| [command_step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/command_step_test.go) | `Test` | 36 | Kiểm thử 2 ca: `TestValidStageCommand`, `TestRecordCommandValidate`. |
| [decision.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision.go) | `Code` | 160 | Kiểu: `Decision`, `Notes`, `Why`. Hàm: `Recorded()`, `Reason()`, `Reject()`, `WithholdQuoted()` (+3) |
| [decision_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision_test.go) | `Test` | 129 | Kiểm thử 4 ca: `TestDiffEachChang`, `TestWhyCompactMergeLineSameNhauAndTrimList`, `TestWhyWithholdQuotedOnlyThayTextOfUser` (+1). |
| [record.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record.go) | `Code` | 125 | Kiểu: `Record`, `Versions`, `FirstDiff`. Hàm: `NewRecord()`, `NewErrorRecord()`, `Validate()`, `Digest()` (+1) |
| [record_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record_test.go) | `Test` | 109 | Kiểm thử 3 ca: `TestFirstDifferentStep`, `TestFirstDifferentStepLuotLoi`, `TestDigest`. |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render.go) | `Code` | 107 | Hàm: `FormatTable()` |
| [render_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render_test.go) | `Test` | 135 | Kiểm thử 5 ca: `TestFormatTableLuotThang`, `TestFormatTableStepLech`, `TestFormatTablePhanQuyetHong` (+2). |
| [sanitize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize.go) | `Code` | 246 | Hàm: `Sanitize()`, `SanitizeError()`, `SanitizeRecord()` |
| [sanitize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize_test.go) | `Test` | 504 | Kiểm thử 18 ca: `TestSanitizeCheBiMat`, `TestSanitizeNoMaskOan`, `TestSanitizeFixChainHong` (+15). |
| [step.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step.go) | `Code` | 139 | Kiểu: `EvidenceRef`, `Step`, `Turn`. Hàm: `IsNotRecorded()`, `ValidStage()`, `SpanStage()` |
| [step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step_test.go) | `Test` | 326 | Kiểm thử 11 ca: `TestBuildStepsMuoiSingleStep`, `TestBuildStepsThoiGian`, `TestBuildStepsNotYetWriteNoBia` (+8). |
| [steps_real_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/steps_real_test.go) | `Test` | 395 | Kiểm thử 5 ca: `TestStepFromTurnThat`, `TestNumberTwoTurnThat`, `TestNumberTwoTurnThatCheckTruotOnlyS9` (+2). |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace.go) | `Code` | 71 | Kiểu: `Span`, `Trace`. Hàm: `New()`, `Do()`, `Spans()`, `TotalMs()` (+1) |
| [trace_chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_chat_test.go) | `Test` | 264 | Kiểm thử 8 ca: `TestTraceFullChatQueryMultipleClause`, `TestTraceFullChatConfirmNo`, `TestTraceFullChatConfirmValidTrenProject` (+5). |
| [trace_completeness_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_completeness_test.go) | `Test` | 177 | Kiểm thử 7 ca: `TestTraceFullNoLongerCellDeInCellAllStepAlreadyExport`, `TestTraceFullS2RuleSinhChunkAndForAmbiguous`, `TestTraceFullS3CandidateBeforeAfterFilterScope` (+4). |
| [trace_early_exit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_early_exit_test.go) | `Test` | 104 | Kiểm thử 4 ca: `TestTraceThoatSomRAGChangeQuantityNghiepVu`, `TestTraceThoatSomRAGRetrievalEmpty`, `TestTraceThoatSomHybrid` (+1). |
| [trace_round2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round2_test.go) | `Test` | 150 | Kiểm thử 4 ca: `TestTraceFullSecretWithNhayDoubleBlocked`, `TestTraceFullClauseHoiAllowedTrichNguyenStill`, `TestTraceFullRequireTrenKichBelongsToWhenQueryDaiAndIsDanhMultipleCandidate` (+1). |
| [trace_round3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round3_test.go) | `Test` | 300 | Kiểm thử 8 ca: `TestEachChangSubFullChangOfWhy`, `TestTraceFullValueSecretBlockedCellEachViTri`, `TestTraceFullSecretBlockedWhenCheoVaoEachBoundaryFrom` (+5). |
| [trace_round4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round4_test.go) | `Test` | 212 | Kiểm thử 3 ca: `TestTraceFullSecretNeoBoundaryBlockedAfterPeriodFromGap`, `TestTraceFullClauseHoiIsMaskWhenSecretYearAfterPeriodFromGap`, `TestTraceFullPeriodFromGapNoKemSecretNoIsMaskOan`. |
| [trace_row_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_row_lock_test.go) | `Test` | 281 | Kiểm thử 8 ca: `TestTraceFullKeyLineGatePhanQuyetTungChieu`, `TestTraceFullKeyLineQuantityHoiWriteDeRoute`, `TestTraceFullKeyLineBacScopeQuestionMeaningMetrics` (+5). |
| [trace_s10_drift_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_drift_test.go) | `Test` | 30 | Kiểm thử 1 ca: `TestTraceS10QueryGiaoExcludesDraftThenLech`. |
| [trace_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_test.go) | `Test` | 111 | Kiểm thử 4 ca: `TestTraceS10ExportStartStillTayQueryGiaoRouteMetrics`, `TestTraceS10ExportStartStillTayQueryGiaoRouteKnowledge`, `TestTraceS10ExportStartStillTayQueryGiaoTemplateAndHybrid` (+1). |
| [trace_s6_json_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_json_test.go) | `Test` | 72 | Kiểm thử 2 ca: `TestTraceS6TextOfTurnNoTruyStillSource`, `TestTraceWhyRoundJSONKeepsS8AndS10`. |
| [trace_s6_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_rag_test.go) | `Test` | 47 | Kiểm thử 2 ca: `TestTraceFullS6Knowledge`, `TestMaskTextEachChangOfWhy`. |
| [trace_s8_decision_slot_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_decision_slot_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestTraceS8CellDecisionMatchPatternThat`. |
| [trace_s8_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_dropped_draft_test.go) | `Test` | 127 | Kiểm thử 4 ca: `TestTraceS8DraftDroppedNoPrintTextKnowledge`, `TestTraceS8DraftDroppedNoPrintTextMetrics`, `TestTraceS8DraftDroppedNoPrintTextHybrid` (+1). |
| [trace_s8_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_test.go) | `Test` | 149 | Kiểm thử 6 ca: `TestTraceS8ExportDraftRouteMetrics`, `TestTraceS8ExportDraftRouteTemplate`, `TestTraceS8ExportDraftRouteKnowledge` (+3). |
| [trace_s9_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s9_dropped_draft_test.go) | `Test` | 95 | Kiểm thử 4 ca: `TestTraceS9DraftDroppedKnowledge`, `TestTraceS9DraftDroppedRouteMetrics`, `TestTraceS9DraftDroppedHybrid` (+1). |
| [trace_subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_subject_test.go) | `Test` | 54 | Kiểm thử 2 ca: `TestSubjectLechS9NotS6`, `TestSubjectHybridOnlyXetSideKnowledge`. |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_test.go) | `Test` | 52 | Kiểm thử 3 ca: `TestMeasureWriteChangAndNoNuotError`, `TestUnaccountedExposesTimingGap`, `TestMeasure2ForValueWithNo`. |
| [trace_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_why_test.go) | `Test` | 78 | Kiểm thử 3 ca: `TestTraceFullTextEachViaDropLamSach`, `TestTraceFullDoesNotChangeDecisionAndLoadLap`, `TestTraceFullRecordBenNoKeepsWhyTwoLane`. |

### `platform/pgstore/` — 32 tệp
- **Thuộc:** `Phase 6 — Execution, Platform & Adapters` — Lưu trữ PostgreSQL RLS đa tenant (entities, facts, documents, vectors, traces, auth sessions).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [auth_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store.go) | `Code` | 279 | Hàm: `TablePrefix()`, `SetTablePrefix()`, `UpsertUser()`, `FindByEmail()` (+4) |
| [auth_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store_test.go) | `Test` | 137 | Kiểm thử 2 ca: `TestPGAuthStoreFullSSOLifecycle`, `TestTablePrefixValidation`. |
| [delete_by_tenant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/delete_by_tenant_test.go) | `Test` | 127 | Kiểm thử 2 ca: `TestDeleteOnlyLineOfTenantWhenExceedRLS`, `TestEmbedOnlyDeleteVectorOfTenantWhenExceedRLS`. |
| [document_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/document_store_test.go) | `Test` | 169 | Kiểm thử 4 ca: `TestDocumentVersionIngestPG`, `TestMigration0007NangLevelAndReady`, `TestOnlySectionKeepsFloorNoLegacy` (+1). |
| [embed_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/embed_draft_test.go) | `Test` | 65 | Kiểm thử 1 ca: `TestEmbedNoSendDraftPG`. |
| [env.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env.go) | `Code` | 16 | Hàm: `EnvDSN()` |
| [env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env_test.go) | `Test` | 28 | Kiểm thử 1 ca: `TestEnvDSNTienToTuongThich`. |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/export_test.go) | `Test` | 3 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [ingest_ledger_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ingest_ledger_test.go) | `Test` | 472 | Kiểm thử 10 ca: `TestLoadRecordsWriteAndReplay`, `TestLoadRecordsNotYetIngestAndIngestNoVersion`, `TestLoadWithVersionRejectVersionInvalid` (+7). |
| [knowledge_sql.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql.go) | `Code` | 167 | Hàm: `KnowledgeSQL()` |
| [knowledge_sql_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql_test.go) | `Test` | 98 | Kiểm thử 1 ca: `TestSourceKnowledgePostgres`. |
| [load.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load.go) | `Code` | 185 | Kiểu: `LoadInfo`, `LoadRecord`. Hàm: `Load()`, `LoadWithVersion()`, `LoadDocuments()`, `LatestLoad()` |
| [load_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load_lock_test.go) | `Test` | 16 | Kiểm thử 1 ca: `TestLoadLockKey`. |
| [migrate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate.go) | `Code` | 115 | Hàm: `Migrate()` |
| [migrate_checksum_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_checksum_test.go) | `Test` | 13 | Kiểm thử 1 ca: `TestChecksumMigrationSkipCRLF`. |
| [migrate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_test.go) | `Test` | 238 | Kiểm thử 3 ca: `TestMigrateDongThoiTrenDBTrong`, `TestMigrateDanhComputeTableChecksum`, `TestMigration0010TenantNoEmpty`. |
| [partial_embed_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/partial_embed_test.go) | `Test` | 67 | Kiểm thử 1 ca: `TestEmbedWriteTungPhanPG`. |
| [pgerr.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr.go) | `Code` | 43 | Hàm: `SQLState()` |
| [pgerr_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr_test.go) | `Test` | 124 | Kiểm thử 2 ca: `TestPhanKindErrorPG`, `TestErrorPGThatViaPrintTenant`. |
| [pgstore.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore.go) | `Code` | 254 | Kiểu: `Store`. Hàm: `Open()`, `Close()`, `Setting()`, `Facts()` (+2) |
| [pgstore_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore_test.go) | `Test` | 380 | Kiểm thử 7 ca: `TestGUCGetFromNguCanh`, `TestOpenRejectRoleExceedRLS`, `TestRLSCanaryB` (+4). |
| [ready.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready.go) | `Code` | 116 | Hàm: `Ping()`, `Ready()` |
| [ready_note_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_note_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestMigration0011ReadyIfColumnMissing`. |
| [ready_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_test.go) | `Test` | 117 | Kiểm thử 3 ca: `TestReadyKhoSanSang`, `TestReadyLineWhenRLSOff`, `TestReadyPoolDong`. |
| [ready_ticket_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_ticket_test.go) | `Test` | 112 | Kiểm thử 1 ca: `TestReadyThreeTableTicket`. |
| [tenanttx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx.go) | `Code` | 24 | Hàm: `BeginTenantTx()` |
| [tenanttx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx_test.go) | `Test` | 154 | Kiểm thử 4 ca: `TestBeginTenantTxDatGUCAndNoRoSangGiaoDichAfter`, `TestBeginTenantTxRejectWhenMissingTenant`, `TestBeginTenantTxErrorCommitNoIsGroupVaoInfra` (+1). |
| [trace_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store.go) | `Code` | 265 | Kiểu: `QuarantineRecord`, `UsageRecord`. Hàm: `SaveDecision()`, `Decision()`, `SaveQuarantine()`, `Quarantine()` (+2) |
| [trace_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store_test.go) | `Test` | 872 | Kiểm thử 15 ca: `TestTraceForPhep`, `TestTraceRejectTenantDifferent`, `TestTraceChangeSharedRoleExceedRLSThayDataMask` (+12). |
| [vector.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector.go) | `Code` | 125 | Hàm: `EmbedKnowledge()`, `PruneVectorSpaces()` |
| [vector_cleanup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector_cleanup_test.go) | `Test` | 108 | Kiểm thử 2 ca: `TestSingleVectorNoGianLegacy`, `TestDonVectorVaiVuotRLSChiTenantMinh`. |
| [vector_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector_test.go) | `Test` | 193 | Kiểm thử 1 ca: `TestVectorKnowledgePG`. |

### `reliability/validation/` — 23 tệp
- **Thuộc:** `Phase 5 — Reliability & Observability (S9)` — Kiểm chứng đầu ra S9 (số liệu, thực thể, claim có kiểu, `DLPGuard` che PII đầu ra, tách `kinds_context.go`/`kinds_calc.go`).

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [binding.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding.go) | `Code` | 143 | Hàm: `CountNumbers()`, `BindClaims()` |
| [binding_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding_test.go) | `Test` | 180 | Kiểm thử 4 ca: `TestBindClaimsNoBlocksOan`, `TestBindClaimsInvalidValidSingleChieu`, `TestBindClaimsNumberAndFloatingDate` (+1). |
| [dlp.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/dlp.go) | `Code` | 73 | Kiểu: `DLPRule`, `DLPGuard` (`vn_standard` + `custom_dlp_patterns` che PII đầu ra). |
| [dlp_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/dlp_test.go) | `Test` | 52 | Kiểm thử che CCCD, SĐT, Email và custom regex của `DLPGuard`. |
| [kinds.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds.go) | `Code` | 209 | Kiểu: `NumberKind`, `AskedNumber`. Hàm: `TypedFidelity()`, `AskedNumbers()` |
| [kinds_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds_calc.go) | `Code` | 275 | Hàm: `RoundsTo()` |
| [kinds_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds_context.go) | `Code` | 99 | Hàm: `PercentCell()` |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge.go) | `Code` | 299 | Hàm: `Dimensions()`, `ForbidUnitWords()`, `Bound()`, `ForbidDimensions()` |
| [knowledge_decoration_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_decoration_test.go) | `Test` | 42 | Kiểm thử 1 ca: `TestDecoratedOnlySkipWhenNumberWithInProgressQuantity`. |
| [knowledge_format_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_format_test.go) | `Test` | 115 | Kiểm thử 4 ca: `TestQuantityDocumentFormatIsRejectedCellCaseTwoLayer`, `TestQuantityDocumentFormatLegacyStillRejected`, `TestQuantityDocumentNumberNotQuantityStillVia` (+1). |
| [knowledge_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_regression_r_test.go) | `Test` | 104 | Kiểm thử 3 ca: `TestQuantityDocumentIsDecoratedAndLabelUnitRejectedCellLayerReadLap`, `TestSkipDecorationAndLabelUnit`, `TestForbidUnitWordsNoPanicTrenChainNgauNhien`. |
| [knowledge_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_regression_test.go) | `Test` | 123 | Kiểm thử 3 ca: `TestQuantityDocumentFormatDifferentRejectedCellCaseTwoLayer`, `TestValidProcedureQueryNotFalselyBlocked`, `TestAllInProgressAlreadyBlocksBeforeDoStillRejectedAfterWhenFix`. |
| [knowledge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_test.go) | `Test` | 78 | Kiểm thử 4 ca: `TestDimensions`, `TestForbidDimensions`, `TestBound` (+1). |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/merge_fix_test.go) | `Test` | 15 | Kiểm thử 1 ca: `TestPhanTramTieuDeCotHayODauHang`. |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_kinds_test.go) | `Test` | 340 | Kiểm thử 3 ca: `TestNumberKindsPositive`, `TestNumberKindsNegative`, `TestAskedNumbers`. |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_phrases_test.go) | `Test` | 69 | Kiểm thử 1 ca: `TestFidelityCumNumberNoNoiS9`. |
| [numeric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric.go) | `Code` | 159 | Hàm: `Fidelity()` |
| [numeric_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric_test.go) | `Test` | 68 | Kiểm thử 5 ca: `TestFidelityIgnoreNoTrimMidSingleNumber`, `TestFidelityIgnoreNoLamNumberIsThanhNumberWithEvidence`, `TestFidelityIgnoreDropLaneTronVen` (+2). |
| [ratio_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/ratio_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestFidelityRatioNotNumber`. |
| [subject.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject.go) | `Code` | 74 | Hàm: `Subjects()` |
| [subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject_test.go) | `Test` | 47 | Kiểm thử 1 ca: `TestSubjectsBangChanTri`. |
| [typed_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims.go) | `Code` | 183 | Hàm: `TypedClaims()`, `HasNumber()`, `AsksNumber()` |
| [typed_claims_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims_test.go) | `Test` | 220 | Kiểm thử 5 ca: `TestTypedClaimsCaDuong`, `TestTypedClaimsCaAm`, `TestTypedClaimsKyHieuThuatNguPack` (+2). |

### `scripts/` — 22 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `scripts/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [bang-cong-h1.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/bang-cong-h1.py) | `Script` | 254 | Script vận hành/kiểm thử `bang-cong-h1.py`. |
| [cam-ket-bo-ca-0a.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-bo-ca-0a.py) | `Script` | 140 | Script vận hành/kiểm thử `cam-ket-bo-ca-0a.py`. |
| [cam-ket-bo-ca-lenh.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-bo-ca-lenh.py) | `Script` | 123 | Script vận hành/kiểm thử `cam-ket-bo-ca-lenh.py`. |
| [cam-ket-giu-lai.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-giu-lai.py) | `Script` | 94 | Script vận hành/kiểm thử `cam-ket-giu-lai.py`. |
| [chay-giu-lai.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/chay-giu-lai.sh) | `Script` | 101 | Script vận hành/kiểm thử `chay-giu-lai.sh`. |
| [chay-thu.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/chay-thu.sh) | `Script` | 259 | Script vận hành/kiểm thử `chay-thu.sh`. |
| [demo-m4.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/demo-m4.sh) | `Script` | 139 | Script vận hành/kiểm thử `demo-m4.sh`. |
| [do-s6-so-dung.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/do-s6-so-dung.py) | `Script` | 55 | Script vận hành/kiểm thử `do-s6-so-dung.py`. |
| [dong-bang-giu-lai.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dong-bang-giu-lai.py) | `Script` | 206 | Script vận hành/kiểm thử `dong-bang-giu-lai.py`. |
| [dot-bien-ung-dung.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-ung-dung.sh) | `Script` | 479 | Script vận hành/kiểm thử `dot-bien-ung-dung.sh`. |
| [dot-bien-vet-sinh.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-vet-sinh.py) | `Script` | 122 | Script vận hành/kiểm thử `dot-bien-vet-sinh.py`. |
| [dot-bien-vet.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-vet.sh) | `Script` | 467 | Script vận hành/kiểm thử `dot-bien-vet.sh`. |
| [du-toan-g7.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/du-toan-g7.py) | `Script` | 126 | Script vận hành/kiểm thử `du-toan-g7.py`. |
| [g7-chay-kho.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/g7-chay-kho.py) | `Script` | 26 | Script vận hành/kiểm thử `g7-chay-kho.py`. |
| [kiem-ke-doi-ten.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-ke-doi-ten.py) | `Script` | 87 | Script vận hành/kiểm thử `kiem-ke-doi-ten.py`. |
| [kiem-nhiem-soan.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-nhiem-soan.py) | `Script` | 125 | Script vận hành/kiểm thử `kiem-nhiem-soan.py`. |
| [kiem-skip-test.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-skip-test.py) | `Script` | 128 | Script vận hành/kiểm thử `kiem-skip-test.py`. |
| [kiem-so-chuoi-con.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-so-chuoi-con.py) | `Script` | 69 | Script vận hành/kiểm thử `kiem-so-chuoi-con.py`. |
| [mutate.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/mutate.sh) | `Script` | 101 | Script vận hành/kiểm thử `mutate.sh`. |
| [phieu-kiem.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/phieu-kiem.py) | `Script` | 270 | Script vận hành/kiểm thử `phieu-kiem.py`. |
| [scale-smoke.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/scale-smoke.sh) | `Script` | 173 | Script vận hành/kiểm thử `scale-smoke.sh`. |
| [smoke-e2e.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/smoke-e2e.sh) | `Script` | 95 | Script vận hành/kiểm thử `smoke-e2e.sh`. |

### `scripts/gates/` — 10 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `scripts/gates/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [cham_nguong.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/cham_nguong.py) | `Script` | 19 | Script vận hành/kiểm thử `cham_nguong.py`. |
| [cong.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/cong.sh) | `Script` | 38 | Script vận hành/kiểm thử `cong.sh`. |
| [doi-co-chu-y-3f1bf7e.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-3f1bf7e.txt) | `Data` | 61 | Tệp `doi-co-chu-y-3f1bf7e.txt`. |
| [doi-co-chu-y-52882fe.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-52882fe.txt) | `Data` | 3 | Tệp `doi-co-chu-y-52882fe.txt`. |
| [doi-co-chu-y-71d0207.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-71d0207.txt) | `Data` | 16 | Tệp `doi-co-chu-y-71d0207.txt`. |
| [doi-co-chu-y-bb38590.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-bb38590.txt) | `Data` | 3 | Tệp `doi-co-chu-y-bb38590.txt`. |
| [quet_nguong.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/quet_nguong.py) | `Script` | 24 | Script vận hành/kiểm thử `quet_nguong.py`. |
| [skip-cho-phep.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/skip-cho-phep.txt) | `Data` | 10 | Tệp `skip-cho-phep.txt`. |
| [so_ten.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/so_ten.py) | `Script` | 22 | Script vận hành/kiểm thử `so_ten.py`. |
| [win-so.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/win-so.sh) | `Script` | 20 | Script vận hành/kiểm thử `win-so.sh`. |

### `scripts/gates/bodydiff/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `scripts/gates/bodydiff/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main.go) | `Code` | 246 | Hàm nội bộ hỗ trợ package. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main_test.go) | `Test` | 120 | Kiểm thử 7 ca: `TestGiu`, `TestDao`, `TestSingleLine_2` (+4). |

### `scripts/gatetools/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `scripts/gatetools/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [gatetools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/gatetools_test.go) | `Test` | 492 | Kiểm thử 13 ca: `TestTableGateFullEachGate`, `TestTableGateCaseTwoDuong`, `TestBangCongCanary` (+10). |
| [mutate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/mutate_test.go) | `Test` | 148 | Kiểm thử 5 ca: `TestMutateShouldXanhAndKetCuc`, `TestMutateShouldDoThenNoDo`, `TestMutateShouldWithFloor` (+2). |

### `scripts/mutations/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `scripts/mutations/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [catalog.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/mutations/catalog.yaml) | `YAML` | 45 | Cấu hình/dữ liệu YAML `catalog.yaml`. |

### `simulations/fixtures/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `simulations/fixtures/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [fixtures.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/simulations/fixtures/fixtures.go) | `Code` | 144 | Hàm: `LoadDirectory()`, `LoadFacts()` |

### `tenants/chat-commerce/lab/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/chat-commerce/lab/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/README.md) | `Docs` | 41 | Markdown: *DB lab của tenant app chat (`CHT`)*. |

### `tenants/chat-commerce/lab/schema/` — 8 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/chat-commerce/lab/schema/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [01-portal.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/01-portal.sql) | `SQL` | 138 | Migration/schema SQL `01-portal.sql`. |
| [02-chat.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/02-chat.sql) | `SQL` | 660 | Migration/schema SQL `02-chat.sql`. |
| [03-quarantine.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/03-quarantine.sql) | `SQL` | 45 | Migration/schema SQL `03-quarantine.sql`. |
| [04-external-incoming.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/04-external-incoming.sql) | `SQL` | 103 | Migration/schema SQL `04-external-incoming.sql`. |
| [05-version.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/05-version.sql) | `SQL` | 14 | Migration/schema SQL `05-version.sql`. |
| [10-ext-kenh.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/10-ext-kenh.sql) | `SQL` | 8 | Migration/schema SQL `10-ext-kenh.sql`. |
| [11-ext-lab-meta.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/11-ext-lab-meta.sql) | `SQL` | 29 | Migration/schema SQL `11-ext-lab-meta.sql`. |
| [12-ext-luong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/12-ext-luong.sql) | `SQL` | 410 | Migration/schema SQL `12-ext-luong.sql`. |

### `tenants/chat-commerce/real/etl/` — 11 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/chat-commerce/real/etl/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [00_nap_nguon.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/00_nap_nguon.sh) | `Script` | 42 | Script vận hành/kiểm thử `00_nap_nguon.sh`. |
| [10_etl_loi.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/10_etl_loi.sql) | `SQL` | 635 | Migration/schema SQL `10_etl_loi.sql`. |
| [12_etl_mo_rong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/12_etl_mo_rong.sql) | `SQL` | 254 | Migration/schema SQL `12_etl_mo_rong.sql`. |
| [15_doi_soat.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/15_doi_soat.sql) | `SQL` | 194 | Migration/schema SQL `15_doi_soat.sql`. |
| [20_kiem.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/20_kiem.sql) | `SQL` | 115 | Migration/schema SQL `20_kiem.sql`. |
| [22_van_tay.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/22_van_tay.sql) | `SQL` | 8 | Migration/schema SQL `22_van_tay.sql`. |
| [dot_bien_cong.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/dot_bien_cong.sh) | `Script` | 31 | Script vận hành/kiểm thử `dot_bien_cong.sh`. |
| [dung_lab.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/dung_lab.sh) | `Script` | 62 | Script vận hành/kiểm thử `dung_lab.sh`. |
| [van_tay_lab_chat_build_20261123105003.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_lab_chat_build_20261123105003.txt) | `Data` | 51 | Tệp `van_tay_lab_chat_build_20261123105003.txt`. |
| [van_tay_lab_chat_build_20261123105514.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_lab_chat_build_20261123105514.txt) | `Data` | 51 | Tệp `van_tay_lab_chat_build_20261123105514.txt`. |
| [van_tay_nguon.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_nguon.sh) | `Script` | 5 | Script vận hành/kiểm thử `van_tay_nguon.sh`. |

### `tenants/construction/` — 21 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [construction_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/construction_test.go) | `Test` | 692 | Kiểm thử 20 ca: `TestHoiDauCauDuong`, `TestChangeCachVietPreservesMeaning`, `TestCitationAndConflictKeepsProvenance` (+17). |
| [cross_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/cross_scope_test.go) | `Test` | 120 | Kiểm thử 3 ca: `TestScopeFallbackRAGTablePolicy`, `TestTwoRolesSplitPermissionReadAndACL`, `TestTwoRolesFallbackS4`. |
| [l5b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/l5b_test.go) | `Test` | 22 | Kiểm thử 2 ca: `TestL5bCountNumberPackDeclaredNotDate`, `TestL5bGiaTriDaNeuXetCaMenhDe`. |
| [multi_role_metrics_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/multi_role_metrics_test.go) | `Test` | 100 | Kiểm thử 1 ca: `TestTwoRolesMetricsSingleRole`. |
| [overlap_2410_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/overlap_2410_test.go) | `Test` | 99 | Kiểm thử 4 ca: `TestOverlapHoursCountIsDeadlineOfProcedure`, `TestOverlapCommandWriteUnaccentedWordMay`, `TestOverlapTraceErrorToKnowledge` (+1). |
| [pipeline_audit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_audit_test.go) | `Test` | 371 | Kiểm thử 16 ca: `TestQueryConfirmSmallerNumberActualNumber`, `TestQueryConfirmAskedNumberIsSubstringOfActualNumber`, `TestDraftContainsPlaceholderPatternGiaoValidSingleSentence` (+13). |
| [pipeline_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_rag_test.go) | `Test` | 234 | Kiểm thử 10 ca: `TestRAGPhienBanTraBanHieuLuc`, `TestRAGVersionConflict`, `TestRAGVersionWithoutVersionDiffLuc` (+7). |
| [pipeline_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_regression_r_test.go) | `Test` | 389 | Kiểm thử 13 ca: `TestQueryConfirmDaiLietAdjacentLuaSelectNumberClarify`, `TestQueryConfirmQuantityByPatternNumberNoThayNumberAllowedHoi`, `TestQueryConfirmFromNoiNoBoundaryLabelThanhNumber` (+10). |
| [pipeline_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_regression_test.go) | `Test` | 373 | Kiểm thử 17 ca: `TestQueryConfirmIsDanhNumberNotNumberManualTwo`, `TestClarifyNumberNoAdjacentCandidateEntity`, `TestQueryConfirmWithNumberCapDifferentStillAnswer` (+14). |
| [pipeline_s4_invariant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_invariant_test.go) | `Test` | 268 | Kiểm thử 7 ca: `TestN1HoaIntentNoDropRoiCandidateEntity`, `TestC5ClauseHoiDecisionIntent`, `TestC4CompareValidLevelUserIf` (+4). |
| [pipeline_s4_round2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_round2_test.go) | `Test` | 293 | Kiểm thử 9 ca: `TestS4AS01CommandWriteHistoryWithStartHoiStillIsCommand`, `TestS4AS02NghiaTienTheoCauTruc`, `TestS4AS02HoMeaningOpenEmpty` (+6). |
| [pipeline_s4_round3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_round3_test.go) | `Test` | 234 | Kiểm thử 9 ca: `TestS4BS01ClauseSectionDichNoMergeFromKey`, `TestS4BS01ChunkSectionDichOnlyMaskIntentMetrics`, `TestS4BS03CumBaoMeaningNoIsDropLang` (+6). |
| [pipeline_s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_test.go) | `Test` | 259 | Kiểm thử 6 ca: `TestS4NoMatchIntentNotOutOfScope`, `TestS4ClarifyScopeAndCandidate`, `TestS4ClarifyOnlyAdjacentIntentWithPermission` (+3). |
| [pipeline_safe_confirm_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_safe_confirm_test.go) | `Test` | 77 | Kiểm thử 4 ca: `TestQueryConfirmMultipleNumberNoPhanQuyetInvalid`, `TestQueryConfirmAnchorNotYetReadAllowedThenClarify`, `TestQueryConfirmSingleSideStillPhanQuyet` (+1). |
| [pipeline_space_thousands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_space_thousands_test.go) | `Test` | 97 | Kiểm thử 5 ca: `TestQueryConfirmGroupNghinNganTableStartCach`, `TestQueryConfirmGroupNghinNoValidStartThenClarify`, `TestConfirmQuerySpaceThousandsOverlappingEquipmentClarifies` (+2). |
| [pipeline_verdict_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_verdict_gate_test.go) | `Test` | 496 | Kiểm thử 10 ca: `TestQueryProbeConfirmNoPhanQuyetInvalid`, `TestGatePhanQuyetCumIsLamLostPhanQuyet`, `TestGatePhanQuyetFromDuplicateComputeKeepsPhanQuyet` (+7). |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4_fallback_test.go) | `Test` | 106 | Kiểm thử 3 ca: `TestDuPhongS4DoChiMuc`, `TestDuPhongS4ThongBaoPhienBan`, `TestDuPhongS4Moc`. |
| [s4cs02_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4cs02_test.go) | `Test` | 153 | Kiểm thử 8 ca: `TestS4CS02CumBaoMeaningNoIsMienTruOan`, `TestS4CS02LuatViTriPhuDinhDieuKien`, `TestS4CS02Round2SideConditionLineCellThen` (+5). |
| [trace_scope_s8_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_s10_test.go) | `Test` | 69 | Kiểm thử 2 ca: `TestTraceQuetScopeThayLineS8AndS10`, `TestTraceS8MaskKeyOutOfScope`. |
| [trace_scope_s8_trim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_trim_test.go) | `Test` | 54 | Kiểm thử 1 ca: `TestTraceS8KeyVatViaForTrimBlocked`. |
| [trace_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_test.go) | `Test` | 194 | Kiểm thử 2 ca: `TestTraceNoLeakEntityOutOfScope`, `TestTraceKeepsKeyUserFromGoEmbedMaskName`. |

### `tenants/construction/evals/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/evals/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [cases.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/evals/cases.yaml) | `YAML` | 3226 | Cấu hình/dữ liệu YAML `cases.yaml`. |

### `tenants/construction/knowledge/ca/CON-T-004/` — 4 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/ca/CON-T-004/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/acl.json) | `JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/ky-vong.yaml) | `YAML` | 19 | Cấu hình/dữ liệu YAML `ky-vong.yaml`. |

### `tenants/construction/knowledge/ca/CON-T-005/` — 4 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/ca/CON-T-005/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/acl.json) | `JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/ky-vong.yaml) | `YAML` | 17 | Cấu hình/dữ liệu YAML `ky-vong.yaml`. |

### `tenants/construction/knowledge/ca/CON-T-032/` — 4 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/ca/CON-T-032/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/acl.json) | `JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/ky-vong.yaml) | `YAML` | 14 | Cấu hình/dữ liệu YAML `ky-vong.yaml`. |

### `tenants/construction/knowledge/ca/CON-T-061/` — 4 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/ca/CON-T-061/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/acl.json) | `JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/dm-v2.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/ky-vong.yaml) | `YAML` | 13 | Cấu hình/dữ liệu YAML `ky-vong.yaml`. |

### `tenants/construction/knowledge/ca/CON-T-071/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/ca/CON-T-071/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/acl.json) | `JSON` | 1 | Tệp `acl.json`. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/ky-vong.yaml) | `YAML` | 11 | Cấu hình/dữ liệu YAML `ky-vong.yaml`. |
| [sop-nl-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/sop-nl-01.md) | `Docs` | 3 | Markdown: *Quy trình cấp phát nhiên liệu*. |

### `tenants/construction/knowledge/s7/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/s7/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/phat-trien.yaml) | `YAML` | 268 | Cấu hình/dữ liệu YAML `phat-trien.yaml`. |

### `tenants/construction/knowledge/s7/doc-lap/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/s7/doc-lap/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [NGUON.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/NGUON.txt) | `Data` | 44 | Tệp `NGUON.txt`. |
| [doc-lap.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/doc-lap.yaml) | `YAML` | 753 | Cấu hình/dữ liệu YAML `doc-lap.yaml`. |
| [lan-chay.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/lan-chay.txt) | `Data` | 43 | Tệp `lan-chay.txt`. |

### `tenants/construction/knowledge/s7/doc-lap/kho/` — 23 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/s7/doc-lap/kho/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [QD-LT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/QD-LT-01.md) | `Docs` | 4 | Markdown: *Quy định thưởng an toàn và năng suất*. |
| [SOP-AT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-AT-01.md) | `Docs` | 6 | Markdown: *Quy trình xử lý sự cố an toàn lao động*. |
| [SOP-BC-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-BC-01.md) | `Docs` | 6 | Markdown: *Quy trình báo cáo ngày công trường*. |
| [SOP-KHO-02.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-KHO-02.md) | `Docs` | 5 | Markdown: *Quy trình huỷ phiếu kho đã ghi sổ*. |
| [SOP-MM-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-MM-01.md) | `Docs` | 6 | Markdown: *Quy trình bảo dưỡng định kỳ máy móc thiết bị*. |
| [SOP-MM-02.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-MM-02.md) | `Docs` | 5 | Markdown: *Quy trình điều chuyển máy giữa các dự án*. |
| [SOP-NL-02.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-NL-02.md) | `Docs` | 6 | Markdown: *Quy trình cấp phát nhiên liệu tại kho công trường*. |
| [SOP-NL-04.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-NL-04.md) | `Docs` | 5 | Markdown: *Quy trình nhận nhiên liệu nhập kho công trường*. |
| [SOP-NT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-NT-01.md) | `Docs` | 6 | Markdown: *Quy trình nghiệm thu khối lượng thi công*. |
| [SOP-PS-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-PS-01.md) | `Docs` | 5 | Markdown: *Quy trình ghi nhận phát sinh khối lượng đào đất đá*. |
| [SOP-TL-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-TL-01.md) | `Docs` | 5 | Markdown: *Quy trình quản lý phiên bản tài liệu nội bộ*. |
| [SOP-TT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-TT-01.md) | `Docs` | 5 | Markdown: *Quy trình duyệt thanh toán cho nhà cung cấp*. |
| [SOP-VT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/SOP-VT-01.md) | `Docs` | 7 | Markdown: *Quy trình đề nghị và duyệt vật tư*. |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/acl.json) | `JSON` | 21 | Tệp `acl.json`. |
| [bp-bt-a.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/bp-bt-a.md) | `Docs` | 13 | Markdown: *Biện pháp đổ bê tông trụ cầu Bến Nứa*. |
| [bp-md-b.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/bp-md-b.md) | `Docs` | 12 | Markdown: *Biện pháp thi công lớp móng cấp phối đá dăm đường Vành Đai Nam*. |
| [bp-on-c.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/bp-on-c.md) | `Docs` | 14 | Markdown: *Biện pháp thi công tuyến ống thoát nước Khu đô thị Hoa Sen*. |
| [qd-at-02-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/qd-at-02-v1.md) | `Docs` | 12 | Markdown: *Quy định trang bị bảo hộ khi làm việc trên cao*. |
| [qd-at-02-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/qd-at-02-v2.md) | `Docs` | 11 | Markdown: *Quy định trang bị bảo hộ khi làm việc trên cao*. |
| [qd-nl-03.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/qd-nl-03.md) | `Docs` | 15 | Markdown: *Quy định định mức nhiên liệu thiết bị*. |
| [sop-nl-01-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/sop-nl-01-v1.md) | `Docs` | 13 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/sop-nl-01-v2.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v3-nhap.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/sop-nl-01-v3-nhap.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |

### `tenants/construction/knowledge/s7/kho/` — 18 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/knowledge/s7/kho/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [QD-LT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/QD-LT-01.md) | `Docs` | 4 | Markdown: *Quy định thưởng an toàn và năng suất*. |
| [SOP-AT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-AT-01.md) | `Docs` | 6 | Markdown: *Quy trình xử lý sự cố an toàn lao động*. |
| [SOP-BC-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-BC-01.md) | `Docs` | 6 | Markdown: *Quy trình báo cáo ngày công trường*. |
| [SOP-KHO-02.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-KHO-02.md) | `Docs` | 5 | Markdown: *Quy trình huỷ phiếu kho đã ghi sổ*. |
| [SOP-MM-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-MM-01.md) | `Docs` | 6 | Markdown: *Quy trình bảo dưỡng định kỳ máy móc thiết bị*. |
| [SOP-NL-02.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-NL-02.md) | `Docs` | 6 | Markdown: *Quy trình cấp phát nhiên liệu tại kho công trường*. |
| [SOP-NT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-NT-01.md) | `Docs` | 6 | Markdown: *Quy trình nghiệm thu khối lượng thi công*. |
| [SOP-PS-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-PS-01.md) | `Docs` | 5 | Markdown: *Quy trình ghi nhận phát sinh khối lượng đào đất đá*. |
| [SOP-TL-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-TL-01.md) | `Docs` | 5 | Markdown: *Quy trình quản lý phiên bản tài liệu nội bộ*. |
| [SOP-TT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-TT-01.md) | `Docs` | 5 | Markdown: *Quy trình duyệt thanh toán cho nhà cung cấp*. |
| [SOP-VT-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/SOP-VT-01.md) | `Docs` | 7 | Markdown: *Quy trình đề nghị và duyệt vật tư*. |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/acl.json) | `JSON` | 17 | Tệp `acl.json`. |
| [bp-bt-a.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/bp-bt-a.md) | `Docs` | 13 | Markdown: *Biện pháp đổ bê tông trụ cầu Bến Nứa*. |
| [bp-md-b.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/bp-md-b.md) | `Docs` | 12 | Markdown: *Biện pháp thi công lớp móng cấp phối đá dăm đường Vành Đai Nam*. |
| [qd-nl-03.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/qd-nl-03.md) | `Docs` | 15 | Markdown: *Quy định định mức nhiên liệu thiết bị*. |
| [sop-nl-01-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v1.md) | `Docs` | 13 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v2.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v3-nhap.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v3-nhap.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |

### `tenants/construction/pack/` — 8 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/pack/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/intents.yaml) | `YAML` | 192 | Cấu hình/dữ liệu YAML `intents.yaml`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/lexicon.yaml) | `YAML` | 59 | Cấu hình/dữ liệu YAML `lexicon.yaml`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/metrics.yaml) | `YAML` | 52 | Cấu hình/dữ liệu YAML `metrics.yaml`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/pack.yaml) | `YAML` | 6 | Cấu hình/dữ liệu YAML `pack.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/policy.yaml) | `YAML` | 11 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/sources.yaml) | `YAML` | 66 | Cấu hình/dữ liệu YAML `sources.yaml`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/templates.yaml) | `YAML` | 50 | Cấu hình/dữ liệu YAML `templates.yaml`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/tools.yaml) | `YAML` | 11 | Cấu hình/dữ liệu YAML `tools.yaml`. |

### `tenants/construction/seed/` — 4 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/seed/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [entities-bon-tang.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/entities-bon-tang.yaml) | `YAML` | 13 | Cấu hình/dữ liệu YAML `entities-bon-tang.yaml`. |
| [entities.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/entities.yaml) | `YAML` | 12 | Cấu hình/dữ liệu YAML `entities.yaml`. |
| [facts-nguon-thap.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/facts-nguon-thap.yaml) | `YAML` | 8 | Cấu hình/dữ liệu YAML `facts-nguon-thap.yaml`. |
| [facts.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/facts.yaml) | `YAML` | 24 | Cấu hình/dữ liệu YAML `facts.yaml`. |

### `tenants/construction/win/` — 5 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [CONTRACT.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/CONTRACT.md) | `Docs` | 97 | Markdown: *Hợp đồng bộ dữ liệu WIN (bộ sinh ↔ bộ nạp ↔ cổng G1)*. |
| [cases-independent.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/cases-independent.yaml) | `YAML` | 1648 | Cấu hình/dữ liệu YAML `cases-independent.yaml`. |
| [g1-approx-known.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g1-approx-known.txt) | `Data` | 12 | Tệp `g1-approx-known.txt`. |
| [passing.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/passing.txt) | `Data` | 120 | Tệp `passing.txt`. |
| [world.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/world.yaml) | `YAML` | 114 | Cấu hình/dữ liệu YAML `world.yaml`. |

### `tenants/construction/win/casecheck/` — 2 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/casecheck/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main.go) | `Code` | 95 | Hàm nội bộ hỗ trợ package. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main_test.go) | `Test` | 82 | Kiểm thử 3 ca: `TestKiemCaDungDinhDang`, `TestCheckCaseBaoErrorNoPrintNoiValid`, `TestKiemCaTepHong`. |

### `tenants/construction/win/d5probe/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/d5probe/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/d5probe/main.go) | `Code` | 69 | Hàm: `Generate()` |
| [probe.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/d5probe/probe.go) | `Code` | 225 | Hàm nội bộ hỗ trợ package. |
| [probe_cases.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/d5probe/probe_cases.go) | `Code` | 317 | Hàm nội bộ hỗ trợ package. |

### `tenants/construction/win/g7run/` — 12 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/g7run/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [contract_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/contract_env_test.go) | `Test` | 145 | Kiểm thử 3 ca: `TestContractG7FromEachField`, `TestAnchorContractNoChangeTableConfig`, `TestProtocolOutOfContractIsRejectBeforeErrorGoiModel`. |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/evidence.go) | `Code` | 274 | Hàm: `Generate()`, `Ask()`, `ModelCalls()`, `ResetModelCalls()` |
| [evidence_check.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/evidence_check.go) | `Code` | 258 | Hàm nội bộ hỗ trợ package. |
| [g7run_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/g7run_test.go) | `Test` | 1173 | Kiểm thử 28 ca: `TestParagraphPlusHasMasterData`, `TestDirectLLMRawRowsAndWindow`, `TestLoadWindows` (+25). |
| [live_turn_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/live_turn_test.go) | `Test` | 236 | Kiểm thử 6 ca: `TestTurnThatRejectBeforeErrorGoiModel`, `TestEndpointBalanceMoneyVietDifferentStillIsCheckBefore`, `TestManualKhoiBalanceMoneyCheckBefore` (+3). |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/main.go) | `Code` | 247 | Hàm nội bộ hỗ trợ package. |
| [output.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/output.go) | `Code` | 175 | Hàm: `Generate()`, `ModelCalls()`, `ResetModelCalls()`, `Ask()` |
| [runner.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/runner.go) | `Code` | 267 | Hàm nội bộ hỗ trợ package. |
| [scoring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/scoring.go) | `Code` | 306 | Hàm nội bộ hỗ trợ package. |
| [systems.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/systems.go) | `Code` | 277 | Hàm nội bộ hỗ trợ package. |
| [systems_baseline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/systems_baseline.go) | `Code` | 184 | Hàm: `Ask()`, `ModelCalls()`, `ResetModelCalls()`, `Ask()` (+2) |
| [systems_eais.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/systems_eais.go) | `Code` | 235 | Hàm nội bộ hỗ trợ package. |

### `tenants/construction/win/gen/` — 8 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/gen/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [base.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/base.go) | `Code` | 139 | Hàm nội bộ hỗ trợ package. |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/files.go) | `Code` | 190 | Hàm nội bộ hỗ trợ package. |
| [generate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate.go) | `Code` | 59 | Hàm: `Generate()` |
| [generate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate_test.go) | `Test` | 831 | Kiểm thử 12 ca: `TestDeterministic`, `TestManifestCoversEveryRecordBothWays`, `TestManifestAgreesWithFileContent` (+9). |
| [manifest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/manifest.go) | `Code` | 39 | Hàm nội bộ hỗ trợ package. |
| [tenant.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/tenant.go) | `Code` | 272 | Hàm nội bộ hỗ trợ package. |
| [variants.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/variants.go) | `Code` | 148 | Hàm nội bộ hỗ trợ package. |
| [world.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/world.go) | `Code` | 222 | Hàm nội bộ hỗ trợ package. |

### `tenants/construction/win/gen/cmd/gen/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/gen/cmd/gen/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/cmd/gen/main.go) | `Code` | 29 | Hàm nội bộ hỗ trợ package. |

### `tenants/construction/win/winreport/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/winreport/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/main.go) | `Code` | 120 | Hàm nội bộ hỗ trợ package. |

### `tenants/construction/win/winreport/gates/` — 3 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/winreport/gates/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [do-moc.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/do-moc.txt) | `Data` | 34 | Tệp `do-moc.txt`. |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main.go) | `Code` | 136 | Hàm nội bộ hỗ trợ package. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main_test.go) | `Test` | 54 | Kiểm thử 1 ca: `TestChamCongWin`. |

### `tenants/construction/win/winrun/` — 6 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/construction/win/winrun/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [canary.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary.go) | `Code` | 294 | Kiểu: `CoTenant`, `CanaryResult`. Hàm: `Facts()`, `Entities()`, `Retrieve()` |
| [canary_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary_internal_test.go) | `Test` | 214 | Kiểm thử 5 ca: `TestCanaryTwoTenantSachAndPreservesQueryAnswer`, `TestCanaryChangeSharedDuong`, `TestCanaryQuetEachPhanOfQueryAnswer` (+2). |
| [checkg1_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/checkg1_internal_test.go) | `Test` | 117 | Kiểm thử 2 ca: `TestCheckG1OnAllowedLech`, `TestCheckG1NumberWithUocQuantity`. |
| [variants_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/variants_internal_test.go) | `Test` | 51 | Kiểm thử 1 ca: `TestCheckVariantsOnAllowedLech`. |
| [winrun.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun.go) | `Code` | 345 | Kiểu: `Config`, `Result`. Hàm: `ModelCalls()`, `ResetModelCalls()`, `Ask()`, `Run()` |
| [winrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun_test.go) | `Test` | 260 | Kiểm thử 4 ca: `TestWinRatchet`, `TestWinTrenPG`, `TestG1RatchetChanDuoc` (+1). |

### `tenants/sports/evals/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/sports/evals/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [cases.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/sports/evals/cases.yaml) | `YAML` | 2851 | Cấu hình/dữ liệu YAML `cases.yaml`. |

### `tenants/workgpt-enterprise/` — 5 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/workgpt-enterprise/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [all_6_phases_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/all_6_phases_e2e_test.go) | `Test` | 207 | Kiểm thử 1 ca: `TestEnterpriseAll6PhasesOfflinePG`. |
| [full_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/full_e2e_test.go) | `Test` | 190 | Kiểm thử 1 ca: `TestEnterpriseFullE2EFromUATToPGStore`. |
| [rag_features_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/rag_features_e2e_test.go) | `Test` | 177 | Kiểm thử E2E offline: BM25, BoostEngine, RetrievalCache ACL, RelativePeakCalibrator OOS và DLPGuard. |
| [uat_bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/uat_bridge.go) | `Code` | 238 | Kiểu: `UATSnapshot`. Hàm: `ExtractFromUAT()` |
| [workgpt_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/workgpt_pack_test.go) | `Test` | 122 | Kiểm thử 2 ca: `TestEnterprisePackLoadAndNormalization`, `TestEnterpriseLiveUATMessagesNormalization`. |

### `tenants/workgpt-enterprise/pack/` — 7 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `tenants/workgpt-enterprise/pack/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/intents.yaml) | `YAML` | 44 | Cấu hình/dữ liệu YAML `intents.yaml`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/lexicon.yaml) | `YAML` | 43 | Cấu hình/dữ liệu YAML `lexicon.yaml`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/metrics.yaml) | `YAML` | 27 | Cấu hình/dữ liệu YAML `metrics.yaml`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/pack.yaml) | `YAML` | 5 | Cấu hình/dữ liệu YAML `pack.yaml`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/policy.yaml) | `YAML` | 4 | Cấu hình/dữ liệu YAML `policy.yaml`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/sources.yaml) | `YAML` | 26 | Cấu hình/dữ liệu YAML `sources.yaml`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/templates.yaml) | `YAML` | 12 | Cấu hình/dữ liệu YAML `templates.yaml`. |

### `testdata/` — 1 tệp
- **Thuộc:** `Support / Evals / Tenants` — Thư mục `testdata/`.

| Tệp | Loại | Dòng | Vai trò & Trách nhiệm |
| :--- | :---: | :---: | :--- |
| [allowed-domain-words.tsv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/testdata/allowed-domain-words.tsv) | `Data` | 8 | Tệp `allowed-domain-words.tsv`. |

