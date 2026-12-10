# Bản Đồ Cấu Trúc & Kiến Trúc Dự Án EAIS (`repo_structure_blueprint.md`)

> Phiên bản sau **Clean-Room Architectural Rewrite** (4 Đợt: SOLID/Strategy DI, Precompiled `O(1)`/`O(log n)` Indexes, Illegal States Unrepresentable, 100% English Filenames & `Test*` Names, Zero Comment Slop, 38/38 gói `go test -count=1 ./...` PASS).

## 1. Thống Kê Toàn Kho Mã Nguồn

| Hạng mục | Số lượng | Ghi chú |
| :--- | :---: | :--- |
| **Thư mục (Folders)** | **98** | 7 lớp kiến trúc chuẩn tiếng Anh |
| **Tổng số tệp (Total Files)** | **710** | Đã loại bỏ dump, comment slop & wrapper 1 dòng |
| — Tệp mã nguồn chính (`.go` prod) | **187** | Tách SRP (`date.go`/`clock.go`, `question_split.go`, `pdf_reader.go`, `quality_gate.go`, `diacritics.go`, `build_steps.go`, `kinds_context.go`) |
| — Tệp kiểm thử (`*_test.go`) | **320** | **100% tên tệp & tên hàm `Test*` tiếng Anh**, khóa cứng bởi `slop_gate_test.go` |
| — Cấu hình / Dữ liệu / Script | **123** | `.yaml`: 57 · `.sql`: 25 · script: 31 · `.json`: 10 |
| — Tài liệu / Fixture `.md` | **59** | `README.md` + fixture tài liệu kiểm thử |

## 2. Bản Đồ Các Lớp Kiến Trúc & Danh Mục Tệp Go

### Root & Gates

#### `/` — 0 code · 4 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [architecture_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/architecture_test.go) | `Test` | 217 |
| [identity_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/identity_gate_test.go) | `Test` | 237 |
| [slop_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/slop_gate_test.go) | `Test` | 119 |
| [vendor_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/vendor_gate_test.go) | `Test` | 152 |

### Phase 1 — Control Kernel (`core/contracts`, `core/auth`, `core/decimal`, `core/policy`, `core/tenant`, `data/normalization`, `intelligence/router`)

#### `core/auth` — 5 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [authenticator.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/authenticator.go) | `Code` | 79 |
| [credentials.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/credentials.go) | `Code` | 25 |
| [jwt.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/jwt.go) | `Code` | 181 |
| [session.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/session.go) | `Code` | 88 |
| [sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso.go) | `Code` | 305 |
| [sso_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso_test.go) | `Test` | 196 |

#### `core/contracts` — 9 code · 6 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/ask.go) | `Code` | 113 |
| [entity.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/entity.go) | `Code` | 36 |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/evidence.go) | `Code` | 116 |
| [fault.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault.go) | `Code` | 125 |
| [fault_ctx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_ctx_test.go) | `Test` | 67 |
| [fault_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_test.go) | `Test` | 81 |
| [principal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal.go) | `Code` | 197 |
| [principal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal_test.go) | `Test` | 111 |
| [route.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route.go) | `Code` | 183 |
| [route_outcome_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route_outcome_test.go) | `Test` | 58 |
| [tenantctx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/tenantctx.go) | `Code` | 62 |
| [value.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value.go) | `Code` | 180 |
| [value_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value_test.go) | `Test` | 77 |
| [why_text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text.go) | `Code` | 31 |
| [why_text_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text_test.go) | `Test` | 55 |

#### `core/decimal` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [decimal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal.go) | `Code` | 92 |
| [decimal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal_test.go) | `Test` | 34 |

#### `core/policy` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [policy.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy.go) | `Code` | 180 |
| [policy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy_test.go) | `Test` | 113 |

#### `core/tenant` — 3 code · 8 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/answer_mode_test.go) | `Test` | 83 |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/docs_only_pack_test.go) | `Test` | 24 |
| [exclusive_subjects_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/exclusive_subjects_test.go) | `Test` | 74 |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/helpers_test.go) | `Test` | 7 |
| [knowledge_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/knowledge_fallback_test.go) | `Test` | 67 |
| [narrow_parent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/narrow_parent_test.go) | `Test` | 25 |
| [pack.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack.go) | `Code` | 325 |
| [pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack_test.go) | `Test` | 229 |
| [subjects.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/subjects.go) | `Code` | 50 |
| [templates.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/templates.go) | `Code` | 186 |
| [uninstalled_route_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/uninstalled_route_test.go) | `Test` | 18 |

#### `core/tenant/meta` — 1 code · 5 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [knowledge_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/knowledge_k_test.go) | `Test` | 30 |
| [meta.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta.go) | `Code` | 204 |
| [meta_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta_test.go) | `Test` | 36 |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/number_kinds_test.go) | `Test` | 14 |
| [rerank_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/rerank_thresholds_test.go) | `Test` | 65 |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/tier_0211_test.go) | `Test` | 49 |

#### `data/normalization` — 12 code · 22 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [approx_markers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/approx_markers_test.go) | `Test` | 34 |
| [clause_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context.go) | `Code` | 189 |
| [clause_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context_test.go) | `Test` | 107 |
| [clause_subject_split_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_subject_split_test.go) | `Test` | 26 |
| [clock.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clock.go) | `Code` | 122 |
| [count_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/count_nouns_test.go) | `Test` | 45 |
| [date.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/date.go) | `Code` | 384 |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine.go) | `Code` | 265 |
| [engine_formats_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_formats_test.go) | `Test` | 90 |
| [engine_invalid_dates_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_invalid_dates_test.go) | `Test` | 74 |
| [engine_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_r_test.go) | `Test` | 278 |
| [engine_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_test.go) | `Test` | 305 |
| [engine_space_thousands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_space_thousands_test.go) | `Test` | 217 |
| [engine_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_test.go) | `Test` | 251 |
| [lexicon.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/lexicon.go) | `Code` | 374 |
| [matchers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/matchers.go) | `Code` | 397 |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_fix_test.go) | `Test` | 29 |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_spans_test.go) | `Test` | 24 |
| [multidomain_proof_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/multidomain_proof_test.go) | `Test` | 172 |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/number_phrases_test.go) | `Test` | 188 |
| [numparse.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numparse.go) | `Code` | 80 |
| [numwords_vi.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numwords_vi.go) | `Code` | 363 |
| [pack_nouns_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_context_test.go) | `Test` | 51 |
| [pack_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_test.go) | `Test` | 57 |
| [parts_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/parts_test.go) | `Test` | 201 |
| [postprocess.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/postprocess.go) | `Code` | 137 |
| [qualifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier.go) | `Code` | 255 |
| [qualifier_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier_test.go) | `Test` | 31 |
| [question_split.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/question_split.go) | `Code` | 159 |
| [ratio_words_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/ratio_words_test.go) | `Test` | 65 |
| [shared_raw_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/shared_raw_test.go) | `Test` | 24 |
| [stress_30_cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/stress_30_cases_test.go) | `Test` | 420 |
| [text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text.go) | `Code` | 263 |
| [text_nfd_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text_nfd_test.go) | `Test` | 20 |

#### `intelligence/router` — 1 code · 4 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [multi_role_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/multi_role_scope_test.go) | `Test` | 82 |
| [parent_narrowing_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/parent_narrowing_test.go) | `Test` | 45 |
| [router.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router.go) | `Code` | 344 |
| [router_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_test.go) | `Test` | 98 |
| [router_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_why_test.go) | `Test` | 203 |

### Phase 2 — Data Plane (`data/ingestion`, `data/entityresolution`, `data/sourceoftruth`)

#### `data/entityresolution` — 1 code · 4 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [compiled_index_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/compiled_index_test.go) | `Test` | 22 |
| [resolver.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver.go) | `Code` | 267 |
| [resolver_longest_match_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_longest_match_test.go) | `Test` | 20 |
| [resolver_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_regression_test.go) | `Test` | 56 |
| [resolver_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_test.go) | `Test` | 117 |

#### `data/ingestion` — 8 code · 8 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/bridge.go) | `Code` | 38 |
| [classifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/classifier.go) | `Code` | 118 |
| [conformer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/conformer.go) | `Code` | 244 |
| [dedup.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/dedup.go) | `Code` | 118 |
| [dedup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/dedup_test.go) | `Test` | 66 |
| [duplicate_key_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/duplicate_key_test.go) | `Test` | 40 |
| [ingest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest.go) | `Code` | 194 |
| [ingest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest_test.go) | `Test` | 260 |
| [missing_empty_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/missing_empty_test.go) | `Test` | 190 |
| [notes_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/notes_test.go) | `Test` | 81 |
| [pdf_reader.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/pdf_reader.go) | `Code` | 105 |
| [phase1_audit_fixes_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/phase1_audit_fixes_test.go) | `Test` | 137 |
| [provenance_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/provenance_test.go) | `Test` | 119 |
| [readers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/readers.go) | `Code` | 275 |
| [schema_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/schema_test.go) | `Test` | 130 |
| [sources.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/sources.go) | `Code` | 186 |

#### `data/sourceoftruth` — 2 code · 4 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [aggregate_last_multi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/aggregate_last_multi_test.go) | `Test` | 41 |
| [catalog.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/catalog.go) | `Code` | 232 |
| [derived_operands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/derived_operands_test.go) | `Test` | 50 |
| [property_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/property_test.go) | `Test` | 82 |
| [query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query.go) | `Code` | 368 |
| [query_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query_test.go) | `Test` | 221 |

### Phase 3 — Decision Pipeline (`intelligence/intent`, `core/pipeline`)

#### `core/pipeline` — 18 code · 30 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [abbreviation_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/abbreviation_test.go) | `Test` | 61 |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode.go) | `Code` | 50 |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode_test.go) | `Test` | 341 |
| [answer_relevance_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_relevance_test.go) | `Test` | 102 |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask.go) | `Code` | 379 |
| [ask_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_regression_r_test.go) | `Test` | 129 |
| [ask_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_test.go) | `Test` | 57 |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/chunk_floor_test.go) | `Test` | 51 |
| [claim.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim.go) | `Code` | 461 |
| [claim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim_test.go) | `Test` | 250 |
| [confirm_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/confirm_claims.go) | `Code` | 388 |
| [context_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/context_k_test.go) | `Test` | 59 |
| [conversation.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/conversation.go) | `Code` | 298 |
| [derived_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/derived_calc.go) | `Code` | 184 |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/evidence.go) | `Code` | 33 |
| [execute_knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_knowledge.go) | `Code` | 376 |
| [execute_metric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_metric.go) | `Code` | 202 |
| [hybrid_knowledge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/hybrid_knowledge_test.go) | `Test` | 72 |
| [knowledge_helpers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/knowledge_helpers.go) | `Code` | 187 |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_fix_test.go) | `Test` | 85 |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_spans_test.go) | `Test` | 123 |
| [multi_question_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/multi_question_test.go) | `Test` | 96 |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/number_kinds_test.go) | `Test` | 215 |
| [question_numbers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/question_numbers_test.go) | `Test` | 123 |
| [reference_docs.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/reference_docs.go) | `Code` | 32 |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/render.go) | `Code` | 233 |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/rewrite_test.go) | `Test` | 445 |
| [route_executors.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/route_executors.go) | `Code` | 127 |
| [s4_fallback.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback.go) | `Code` | 219 |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback_test.go) | `Test` | 65 |
| [scope_redact.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact.go) | `Code` | 179 |
| [scope_redact_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact_test.go) | `Test` | 173 |
| [slot_order_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/slot_order_test.go) | `Test` | 31 |
| [subject_check_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/subject_check_test.go) | `Test` | 163 |
| [tier_0211_s1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_s1_test.go) | `Test` | 48 |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_test.go) | `Test` | 257 |
| [topic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic.go) | `Code` | 140 |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic_test.go) | `Test` | 51 |
| [trace_decision_invariant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_decision_invariant_test.go) | `Test` | 100 |
| [trace_fallback_0e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_fallback_0e_test.go) | `Test` | 150 |
| [trace_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_retrieval_test.go) | `Test` | 38 |
| [trace_s10_delivery_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_s10_delivery_test.go) | `Test` | 136 |
| [whole_table_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/whole_table_test.go) | `Test` | 42 |
| [why.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why.go) | `Code` | 324 |
| [why_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_draft_test.go) | `Test` | 257 |
| [why_s8_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_s8_gate_test.go) | `Test` | 116 |
| [why_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_steps.go) | `Code` | 358 |
| [why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_test.go) | `Test` | 361 |

#### `intelligence/intent` — 5 code · 6 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [classify.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/classify.go) | `Code` | 447 |
| [clauses.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/clauses.go) | `Code` | 485 |
| [intent_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_regression_r_test.go) | `Test` | 87 |
| [intent_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_regression_test.go) | `Test` | 112 |
| [intent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_test.go) | `Test` | 526 |
| [intent_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_why_test.go) | `Test` | 240 |
| [pack_labels_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/pack_labels_test.go) | `Test` | 67 |
| [signals.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/signals.go) | `Code` | 293 |
| [slot_helpers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/slot_helpers.go) | `Code` | 332 |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/types.go) | `Code` | 338 |
| [uninstalled_route_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/uninstalled_route_test.go) | `Test` | 23 |

### Phase 4 — Knowledge & Models (`intelligence/rag`, `intelligence/models`)

#### `intelligence/models` — 9 code · 9 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode.go) | `Code` | 55 |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode_test.go) | `Test` | 123 |
| [caller.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/caller.go) | `Code` | 115 |
| [chat.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat.go) | `Code` | 125 |
| [chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat_test.go) | `Test` | 239 |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide.go) | `Code` | 101 |
| [decide_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide_test.go) | `Test` | 106 |
| [embed.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed.go) | `Code` | 287 |
| [embed_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed_test.go) | `Test` | 287 |
| [messages.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages.go) | `Code` | 202 |
| [messages_http.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_http.go) | `Code` | 313 |
| [messages_params_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_params_test.go) | `Test` | 320 |
| [messages_protocol_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_protocol_test.go) | `Test` | 48 |
| [messages_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_test.go) | `Test` | 135 |
| [models.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models.go) | `Code` | 95 |
| [models_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models_test.go) | `Test` | 84 |
| [rewrite.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite.go) | `Code` | 78 |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite_test.go) | `Test` | 126 |

#### `intelligence/rag` — 11 code · 20 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [adjacent_chunks_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/adjacent_chunks_test.go) | `Test` | 236 |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunk_floor_test.go) | `Test` | 147 |
| [chunker.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunker.go) | `Code` | 251 |
| [dedup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/dedup_test.go) | `Test` | 27 |
| [diacritic_restore_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/diacritic_restore_test.go) | `Test` | 132 |
| [diacritics.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/diacritics.go) | `Code` | 137 |
| [doc_title_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/doc_title_test.go) | `Test` | 61 |
| [document_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/document_version_test.go) | `Test` | 330 |
| [embed_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/embed_draft_test.go) | `Test` | 73 |
| [expansion.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/expansion.go) | `Code` | 297 |
| [markdown_loader.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/markdown_loader.go) | `Code` | 135 |
| [pdf.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/pdf.go) | `Code` | 164 |
| [pdf_text_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/pdf_text_test.go) | `Test` | 182 |
| [prompt_injection_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/prompt_injection_gate_test.go) | `Test` | 114 |
| [quality_gate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/quality_gate.go) | `Code` | 220 |
| [quality_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/quality_gate_test.go) | `Test` | 191 |
| [rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/rag_test.go) | `Test` | 136 |
| [retrieval_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/retrieval_trace_test.go) | `Test` | 116 |
| [scoring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/scoring.go) | `Code` | 221 |
| [section_exists_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/section_exists_test.go) | `Test` | 123 |
| [semantic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic.go) | `Code` | 241 |
| [semantic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic_test.go) | `Test` | 273 |
| [source.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source.go) | `Code` | 327 |
| [source_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source_test.go) | `Test` | 133 |
| [table_split_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/table_split_test.go) | `Test` | 145 |
| [text_table_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/text_table_gate_test.go) | `Test` | 59 |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/topic_test.go) | `Test` | 110 |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/types.go) | `Code` | 135 |
| [u3b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/u3b_test.go) | `Test` | 192 |
| [visibility.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/visibility.go) | `Code` | 143 |
| [whole_table_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/whole_table_test.go) | `Test` | 152 |

### Phase 5 — Reliability & Observability (`reliability/validation`, `observability/traces`)

#### `observability/traces` — 7 code · 25 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [build_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/build_steps.go) | `Code` | 363 |
| [command_step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/command_step_test.go) | `Test` | 36 |
| [decision.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision.go) | `Code` | 160 |
| [decision_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision_test.go) | `Test` | 129 |
| [record.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record.go) | `Code` | 125 |
| [record_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record_test.go) | `Test` | 109 |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render.go) | `Code` | 107 |
| [render_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render_test.go) | `Test` | 135 |
| [sanitize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize.go) | `Code` | 246 |
| [sanitize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize_test.go) | `Test` | 504 |
| [step.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step.go) | `Code` | 139 |
| [step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step_test.go) | `Test` | 326 |
| [steps_real_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/steps_real_test.go) | `Test` | 395 |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace.go) | `Code` | 71 |
| [trace_chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_chat_test.go) | `Test` | 264 |
| [trace_completeness_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_completeness_test.go) | `Test` | 177 |
| [trace_early_exit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_early_exit_test.go) | `Test` | 104 |
| [trace_round2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round2_test.go) | `Test` | 150 |
| [trace_round3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round3_test.go) | `Test` | 300 |
| [trace_round4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round4_test.go) | `Test` | 212 |
| [trace_row_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_row_lock_test.go) | `Test` | 281 |
| [trace_s10_drift_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_drift_test.go) | `Test` | 30 |
| [trace_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_test.go) | `Test` | 111 |
| [trace_s6_json_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_json_test.go) | `Test` | 72 |
| [trace_s6_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_rag_test.go) | `Test` | 47 |
| [trace_s8_decision_slot_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_decision_slot_test.go) | `Test` | 41 |
| [trace_s8_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_dropped_draft_test.go) | `Test` | 127 |
| [trace_s8_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_test.go) | `Test` | 149 |
| [trace_s9_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s9_dropped_draft_test.go) | `Test` | 95 |
| [trace_subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_subject_test.go) | `Test` | 54 |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_test.go) | `Test` | 52 |
| [trace_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_why_test.go) | `Test` | 78 |

#### `reliability/validation` — 8 code · 13 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [binding.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding.go) | `Code` | 143 |
| [binding_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding_test.go) | `Test` | 180 |
| [kinds.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds.go) | `Code` | 209 |
| [kinds_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds_calc.go) | `Code` | 275 |
| [kinds_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds_context.go) | `Code` | 99 |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge.go) | `Code` | 299 |
| [knowledge_decoration_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_decoration_test.go) | `Test` | 42 |
| [knowledge_format_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_format_test.go) | `Test` | 115 |
| [knowledge_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_regression_r_test.go) | `Test` | 104 |
| [knowledge_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_regression_test.go) | `Test` | 123 |
| [knowledge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_test.go) | `Test` | 78 |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/merge_fix_test.go) | `Test` | 15 |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_kinds_test.go) | `Test` | 340 |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_phrases_test.go) | `Test` | 69 |
| [numeric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric.go) | `Code` | 159 |
| [numeric_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric_test.go) | `Test` | 68 |
| [ratio_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/ratio_test.go) | `Test` | 20 |
| [subject.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject.go) | `Code` | 74 |
| [subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject_test.go) | `Test` | 47 |
| [typed_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims.go) | `Code` | 183 |
| [typed_claims_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims_test.go) | `Test` | 220 |

### Phase 6 — Execution, Platform & Adapters (`execution/`, `platform/`, `db/`, `cmd/`)

#### `cmd/chatbridge` — 14 code · 7 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [answer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/answer.go) | `Code` | 416 |
| [bot_mention_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bot_mention_test.go) | `Test` | 163 |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge.go) | `Code` | 247 |
| [bridge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge_test.go) | `Test` | 1463 |
| [context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/context.go) | `Code` | 201 |
| [contract.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/contract.go) | `Code` | 487 |
| [delivery.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/delivery.go) | `Code` | 168 |
| [fetch.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/fetch.go) | `Code` | 173 |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files.go) | `Code` | 410 |
| [files_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files_test.go) | `Test` | 351 |
| [image_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/image_test.go) | `Test` | 891 |
| [inbound_handler.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/inbound_handler.go) | `Code` | 157 |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge.go) | `Code` | 219 |
| [knowledge_history_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge_history_test.go) | `Test` | 131 |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/main.go) | `Code` | 352 |
| [media_pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/media_pipeline.go) | `Code` | 297 |
| [number_check.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/number_check.go) | `Code` | 68 |
| [question_split.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/question_split.go) | `Code` | 298 |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/rewrite_test.go) | `Test` | 389 |
| [tier_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/tier_fix_test.go) | `Test` | 940 |
| [turn.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/turn.go) | `Code` | 155 |

#### `cmd/eais` — 11 code · 28 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/answer_mode_test.go) | `Test` | 36 |
| [answer_model_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/answer_model_test.go) | `Test` | 375 |
| [app.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app.go) | `Code` | 268 |
| [app_wiring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app_wiring.go) | `Code` | 367 |
| [auth.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/auth.go) | `Code` | 132 |
| [ci_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ci_test.go) | `Test` | 324 |
| [cli_gaps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_gaps.go) | `Code` | 154 |
| [cli_trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_trace.go) | `Code` | 164 |
| [command_http_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_http_test.go) | `Test` | 669 |
| [command_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_pack_test.go) | `Test` | 175 |
| [data_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/data_version_test.go) | `Test` | 327 |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/docs_only_pack_test.go) | `Test` | 130 |
| [dryrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/dryrun_test.go) | `Test` | 947 |
| [e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/e2e_test.go) | `Test` | 301 |
| [evidence_log_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_log_test.go) | `Test` | 68 |
| [evidence_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_test.go) | `Test` | 102 |
| [handlers_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_ops.go) | `Code` | 207 |
| [handlers_query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_query.go) | `Code` | 241 |
| [handlers_sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_sso.go) | `Code` | 106 |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/helpers_test.go) | `Test` | 563 |
| [hybrid_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/hybrid_retrieval_test.go) | `Test` | 284 |
| [ingest_held_docs_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_held_docs_test.go) | `Test` | 97 |
| [ingest_missing_file_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_missing_file_test.go) | `Test` | 38 |
| [ingest_summary_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ingest_summary_test.go) | `Test` | 36 |
| [knowledge_gap_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/knowledge_gap_test.go) | `Test` | 97 |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/main.go) | `Code` | 273 |
| [malformed_body_log_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/malformed_body_log_test.go) | `Test` | 34 |
| [pack_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/pack_thresholds_test.go) | `Test` | 116 |
| [rag_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rag_e2e_test.go) | `Test` | 131 |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rewrite_test.go) | `Test` | 95 |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/s4_fallback_test.go) | `Test` | 81 |
| [server.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server.go) | `Code` | 171 |
| [server_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server_test.go) | `Test` | 775 |
| [sso_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/sso_e2e_test.go) | `Test` | 195 |
| [trace_cli_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_cli_test.go) | `Test` | 36 |
| [trace_secrets_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_secrets_test.go) | `Test` | 240 |
| [unit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/unit_test.go) | `Test` | 475 |
| [version.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version.go) | `Code` | 72 |
| [version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version_test.go) | `Test` | 167 |

#### `db` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [migrations.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations.go) | `Code` | 6 |

#### `execution/commands` — 9 code · 24 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [a25_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a25_test.go) | `Test` | 52 |
| [a29_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a29_trace_test.go) | `Test` | 42 |
| [audit_limit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/audit_limit_test.go) | `Test` | 52 |
| [boundary_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/boundary_test.go) | `Test` | 71 |
| [command.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command.go) | `Code` | 167 |
| [command_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command_test.go) | `Test` | 88 |
| [executor.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/executor.go) | `Code` | 141 |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/export_test.go) | `Test` | 17 |
| [fake_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/fake_test.go) | `Test` | 742 |
| [fault_injection_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/fault_injection_test.go) | `Test` | 564 |
| [idempotency.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/idempotency.go) | `Code` | 206 |
| [k1v2_idem_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_idem_test.go) | `Test` | 407 |
| [k1v2_input_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_input_test.go) | `Test` | 409 |
| [k1v2_replay_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_replay_test.go) | `Test` | 269 |
| [pgticket.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket.go) | `Code` | 306 |
| [pgticket_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_dev_test.go) | `Test` | 513 |
| [pgticket_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_env_test.go) | `Test` | 327 |
| [pgticket_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_test.go) | `Test` | 991 |
| [pgticket_u1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_u1_test.go) | `Test` | 688 |
| [pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline.go) | `Code` | 316 |
| [pipeline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline_test.go) | `Test` | 860 |
| [q11_single_role_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/q11_single_role_test.go) | `Test` | 34 |
| [runner_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_dev_test.go) | `Test` | 43 |
| [runner_holdout_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_holdout_test.go) | `Test` | 83 |
| [runner_selftest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_selftest_test.go) | `Test` | 415 |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_test.go) | `Test` | 1564 |
| [tools.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools.go) | `Code` | 139 |
| [tools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools_test.go) | `Test` | 139 |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace.go) | `Code` | 64 |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_test.go) | `Test` | 260 |
| [trace_unknown_field_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_unknown_field_test.go) | `Test` | 39 |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/types.go) | `Code` | 183 |
| [verify_audit.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/verify_audit.go) | `Code` | 212 |

#### `execution/reports` — 11 code · 10 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/decide.go) | `Code` | 375 |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/doc.go) | `Code` | 1 |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine.go) | `Code` | 220 |
| [engine_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine_ops.go) | `Code` | 348 |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/helpers_test.go) | `Test` | 175 |
| [lc_map_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/lc_map_test.go) | `Test` | 80 |
| [memory.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/memory.go) | `Code` | 240 |
| [normalize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize.go) | `Code` | 46 |
| [normalize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize_test.go) | `Test` | 116 |
| [pg.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg.go) | `Code` | 451 |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg_test.go) | `Test` | 532 |
| [stage2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/stage2_test.go) | `Test` | 342 |
| [store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/store.go) | `Code` | 151 |
| [tr12.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12.go) | `Code` | 76 |
| [tr12_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12_test.go) | `Test` | 293 |
| [tr3.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3.go) | `Code` | 193 |
| [tr3_exhaust_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_exhaust_test.go) | `Test` | 171 |
| [tr3_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_lock_test.go) | `Test` | 341 |
| [tr3_prop_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_prop_test.go) | `Test` | 587 |
| [tr3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_test.go) | `Test` | 1012 |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/types.go) | `Code` | 362 |

#### `platform/pgstore` — 11 code · 21 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [auth_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store.go) | `Code` | 279 |
| [auth_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store_test.go) | `Test` | 137 |
| [delete_by_tenant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/delete_by_tenant_test.go) | `Test` | 127 |
| [document_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/document_store_test.go) | `Test` | 169 |
| [embed_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/embed_draft_test.go) | `Test` | 65 |
| [env.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env.go) | `Code` | 16 |
| [env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env_test.go) | `Test` | 28 |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/export_test.go) | `Test` | 3 |
| [ingest_ledger_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ingest_ledger_test.go) | `Test` | 472 |
| [knowledge_sql.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql.go) | `Code` | 167 |
| [knowledge_sql_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql_test.go) | `Test` | 98 |
| [load.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load.go) | `Code` | 185 |
| [load_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load_lock_test.go) | `Test` | 16 |
| [migrate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate.go) | `Code` | 115 |
| [migrate_checksum_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_checksum_test.go) | `Test` | 13 |
| [migrate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_test.go) | `Test` | 238 |
| [partial_embed_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/partial_embed_test.go) | `Test` | 67 |
| [pgerr.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr.go) | `Code` | 43 |
| [pgerr_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr_test.go) | `Test` | 124 |
| [pgstore.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore.go) | `Code` | 254 |
| [pgstore_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore_test.go) | `Test` | 380 |
| [ready.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready.go) | `Code` | 116 |
| [ready_note_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_note_test.go) | `Test` | 41 |
| [ready_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_test.go) | `Test` | 117 |
| [ready_ticket_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_ticket_test.go) | `Test` | 112 |
| [tenanttx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx.go) | `Code` | 24 |
| [tenanttx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx_test.go) | `Test` | 154 |
| [trace_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store.go) | `Code` | 265 |
| [trace_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store_test.go) | `Test` | 872 |
| [vector.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector.go) | `Code` | 125 |
| [vector_cleanup_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector_cleanup_test.go) | `Test` | 108 |
| [vector_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector_test.go) | `Test` | 193 |

### Evals, Scripts, Tenants & Examples (`evals/`, `scripts/`, `tenants/`, `examples/`, `simulations/`, `testdata/`)

#### `evals` — 4 code · 5 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [cases.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases.go) | `Code` | 110 |
| [cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases_test.go) | `Test` | 57 |
| [g7.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7.go) | `Code` | 754 |
| [g7_attack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_attack_test.go) | `Test` | 82 |
| [g7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_test.go) | `Test` | 772 |
| [runner.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner.go) | `Code` | 194 |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner_test.go) | `Test` | 120 |
| [win.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win.go) | `Code` | 139 |
| [win_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win_test.go) | `Test` | 96 |

#### `evals/baseline` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [baseline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline.go) | `Code` | 86 |
| [baseline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline_test.go) | `Test` | 290 |

#### `evals/mcnemar` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main.go) | `Code` | 104 |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main_test.go) | `Test` | 77 |

#### `evals/rag` — 1 code · 12 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [case_study_check_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_check_test.go) | `Test` | 123 |
| [case_study_holdout_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_holdout_test.go) | `Test` | 369 |
| [case_study_infra_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_infra_test.go) | `Test` | 111 |
| [case_study_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_test.go) | `Test` | 1498 |
| [comparison_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/comparison_test.go) | `Test` | 193 |
| [decision_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/decision_test.go) | `Test` | 406 |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/doc.go) | `Code` | 1 |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/pg_test.go) | `Test` | 124 |
| [ragcases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/ragcases_test.go) | `Test` | 218 |
| [real_engine_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/real_engine_test.go) | `Test` | 145 |
| [s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s4_test.go) | `Test` | 363 |
| [s7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s7_test.go) | `Test` | 354 |
| [scale_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/scale_test.go) | `Test` | 92 |

#### `examples/01-knowledge-base` — 0 code · 2 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [kho_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/kho_test.go) | `Test` | 162 |
| [malformed_probe_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/malformed_probe_test.go) | `Test` | 211 |

#### `examples/02-sme-minimal` — 0 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [sme_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/sme_test.go) | `Test` | 92 |

#### `examples/step1-flow-demo` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/step1-flow-demo/main.go) | `Code` | 249 |

#### `scripts/gates/bodydiff` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main.go) | `Code` | 246 |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main_test.go) | `Test` | 120 |

#### `scripts/gatetools` — 0 code · 2 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [gatetools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/gatetools_test.go) | `Test` | 492 |
| [mutate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/mutate_test.go) | `Test` | 148 |

#### `simulations/fixtures` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [fixtures.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/simulations/fixtures/fixtures.go) | `Code` | 144 |

#### `tenants/construction` — 0 code · 21 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [construction_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/construction_test.go) | `Test` | 692 |
| [cross_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/cross_scope_test.go) | `Test` | 120 |
| [l5b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/l5b_test.go) | `Test` | 22 |
| [multi_role_metrics_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/multi_role_metrics_test.go) | `Test` | 100 |
| [overlap_2410_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/overlap_2410_test.go) | `Test` | 99 |
| [pipeline_audit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_audit_test.go) | `Test` | 371 |
| [pipeline_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_rag_test.go) | `Test` | 234 |
| [pipeline_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_regression_r_test.go) | `Test` | 389 |
| [pipeline_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_regression_test.go) | `Test` | 373 |
| [pipeline_s4_invariant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_invariant_test.go) | `Test` | 268 |
| [pipeline_s4_round2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_round2_test.go) | `Test` | 293 |
| [pipeline_s4_round3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_round3_test.go) | `Test` | 234 |
| [pipeline_s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_test.go) | `Test` | 259 |
| [pipeline_safe_confirm_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_safe_confirm_test.go) | `Test` | 77 |
| [pipeline_space_thousands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_space_thousands_test.go) | `Test` | 97 |
| [pipeline_verdict_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_verdict_gate_test.go) | `Test` | 496 |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4_fallback_test.go) | `Test` | 106 |
| [s4cs02_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4cs02_test.go) | `Test` | 153 |
| [trace_scope_s8_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_s10_test.go) | `Test` | 69 |
| [trace_scope_s8_trim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_trim_test.go) | `Test` | 54 |
| [trace_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_test.go) | `Test` | 194 |

#### `tenants/construction/win/casecheck` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main.go) | `Code` | 95 |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main_test.go) | `Test` | 82 |

#### `tenants/construction/win/d5probe` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/d5probe/main.go) | `Code` | 587 |

#### `tenants/construction/win/g7run` — 3 code · 3 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [contract_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/contract_env_test.go) | `Test` | 145 |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/evidence.go) | `Code` | 524 |
| [g7run_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/g7run_test.go) | `Test` | 1173 |
| [live_turn_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/live_turn_test.go) | `Test` | 236 |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/main.go) | `Code` | 959 |
| [systems.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/systems.go) | `Code` | 677 |

#### `tenants/construction/win/gen` — 7 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [base.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/base.go) | `Code` | 139 |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/files.go) | `Code` | 190 |
| [generate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate.go) | `Code` | 59 |
| [generate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate_test.go) | `Test` | 831 |
| [manifest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/manifest.go) | `Code` | 39 |
| [tenant.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/tenant.go) | `Code` | 272 |
| [variants.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/variants.go) | `Code` | 148 |
| [world.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/world.go) | `Code` | 222 |

#### `tenants/construction/win/gen/cmd/gen` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/cmd/gen/main.go) | `Code` | 29 |

#### `tenants/construction/win/winreport` — 1 code · 0 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/main.go) | `Code` | 120 |

#### `tenants/construction/win/winreport/gates` — 1 code · 1 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main.go) | `Code` | 136 |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main_test.go) | `Test` | 54 |

#### `tenants/construction/win/winrun` — 2 code · 4 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [canary.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary.go) | `Code` | 294 |
| [canary_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary_internal_test.go) | `Test` | 214 |
| [checkg1_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/checkg1_internal_test.go) | `Test` | 117 |
| [variants_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/variants_internal_test.go) | `Test` | 51 |
| [winrun.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun.go) | `Code` | 345 |
| [winrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun_test.go) | `Test` | 260 |

#### `tenants/workgpt-enterprise` — 1 code · 3 test

| Tệp | Loại | Dòng |
| :--- | :---: | :---: |
| [all_6_phases_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/all_6_phases_e2e_test.go) | `Test` | 207 |
| [full_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/full_e2e_test.go) | `Test` | 190 |
| [uat_bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/uat_bridge.go) | `Code` | 238 |
| [workgpt_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/workgpt_pack_test.go) | `Test` | 122 |

