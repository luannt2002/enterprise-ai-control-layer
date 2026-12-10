# Bản Đồ Cấu Trúc & Chức Năng Toàn Bộ Dự Án EAIS (`repo_structure_blueprint.md`)

> Phiên bản sau Đại Phẫu Kiến Trúc (đã gỡ 15.5 MB dump, gom 44 script đột biến thành 1 catalog, chuẩn hóa 100% thư mục tiếng Anh và tách SRP 10+ God Files).

## 1. Thống Kê Trước vs Sau Đại Phẫu

| Hạng mục | Trước Đại Phẫu | Sau Đại Phẫu | Thay đổi |
| :--- | :---: | :---: | :--- |
| **Tổng số thư mục (Folders)** | 107 | **105** | Đã gỡ `db/` dump, `nguon/` dump, `scripts/dot-bien/` |
| **Tổng số tệp (Total Files)** | 742 | **703** | Gỡ 44 script đột biến rời rạc + 3 tệp dump 15.5 MB (>426k dòng) |
| — Tệp Code chính (`.go` prod) | 171 | **178** | Tách SRP `bridge.go`, `commands/pipeline.go`, `rag/retrieve.go` thành 10 tệp gọn |
| — Tệp Kiểm thử (`*_test.go`) | 320 | **320** | 9/9 cổng gốc PASS, 64/64 hàm test Phase 1 chuẩn tiếng Anh |
| — Cấu hình / Dữ liệu / Script | 191 | **145** | `.yaml`: 58 · `.sql`: 25 · script: 31 · `.json`: 10 |
| — Tài liệu / Fixture `.md` | 60 | **60** | `README.md` + 59 fixture RAG/G7 |

## 2. Bản Đồ Chi Tiết 100% Thư Mục & Từng Tệp

### `/` (Thư mục gốc) — 10 tệp
- **Thuộc:** `Root & Gates` · **Trụ cột:** `PLATFORM` — Điểm gốc dự án, cấu hình Go module, tài liệu tổng quan và 4 cổng kiểm tra kiến trúc/slop tự động.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [.env.example](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.env.example) | `Config` | 213 | Tệp `.env.example`. |
| [.gitignore](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.gitignore) | `Config` | 40 | Tệp `.gitignore`. |
| [LICENSE](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/LICENSE) | `Data` | 21 | Tệp `LICENSE`. |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/README.md) | `Docs` | 28 | Markdown: *EAIS — Enterprise AI Integration & Control Layer*. |
| [architecture_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/architecture_test.go) | `Test` | 217 | Kiểm thử 3 ca: `TestSharedCodeHasNoTenantLiterals`, `TestSharedCodeHasNoDomainLiterals`, `TestRequestTypesHaveNoTenantField`. |
| [go.mod](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/go.mod) | `Config` | 33 | Tệp `go.mod`. |
| [go.sum](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/go.sum) | `Config` | 59 | Tệp `go.sum`. |
| [identity_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/identity_gate_test.go) | `Test` | 237 | Kiểm thử 2 ca: `TestIdentityOnlyEAIS`, `TestIdentityCatchesLegacyName`. |
| [slop_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/slop_gate_test.go) | `Test` | 84 | Kiểm thử 2 ca: `TestRootGatesHaveEnglishTestNames`, `TestNoCommentSlopAndEnglishFilenames`. |
| [vendor_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/vendor_gate_test.go) | `Test` | 152 | Kiểm thử 2 ca: `TestNoVendorNamesInCode`, `TestVendorTokenSplitter`. |

### `core/contracts/` — 15 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Định nghĩa toàn bộ kiểu dữ liệu hợp đồng (Principal, Value + Strategy Registry, RoutePlan, Outcome, Evidence, Fault, Tenant Context).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/ask.go) | `Code` | 113 | Kiểu: `Usage`, `Claim`, `Draft`, `Severity`, `Violation` (+6). Hàm: `Valid()`, `Valid()`. |
| [entity.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/entity.go) | `Code` | 36 | Kiểu: `EntityRef`, `AmbiguousMention`, `Resolution`. Hàm: `OfType()`. |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/evidence.go) | `Code` | 116 | Kiểu: `EvidenceKind`, `SourceRef`, `KnowledgeNoticeKind`, `DocumentVersionInfo`, `KnowledgeNotice` (+5). Hàm: `Valid()`, `Error()`, `Index()`, `ByID()`. |
| [fault.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault.go) | `Code` | 125 | Kiểu: `Fault`. Hàm: `ThirdParty()`, `Infra()`, `isTransientKind()`, `Error()`, `Unwrap()` (+6). |
| [fault_ctx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_ctx_test.go) | `Test` | 67 | Kiểm thử 2 ca: `TestFaultClassificationRetryAndHTTPStatus`, `TestTenantAndKnowledgeContext`. |
| [fault_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/fault_test.go) | `Test` | 81 | Kiểm thử 4 ca: `TestLabelKeepsInnermostFault`, `TestLabelNilReturnsNil`, `TestRetryableVaHTTPStatus`, `TestRouteKindDuMuoiHaiVaNeedsModel`. |
| [principal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal.go) | `Code` | 197 | Kiểu: `TenantID`, `WorkspaceID`, `PrincipalKind`, `ExecutionMode`, `Actor` (+1). Hàm: `Valid()`, `Validate()`, `AllowsScope()`, `Clone()`, `Validate()` (+10). |
| [principal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/principal_test.go) | `Test` | 111 | Kiểm thử 4 ca: `TestPrincipalDualIdentityAndValidation`, `TestPrincipalValidateFailures`, `TestWorkspaceContextFailClosed`, `TestFaultNilSafeError`. |
| [route.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route.go) | `Code` | 183 | Kiểu: `EntryType`, `RouteKind`, `Slot`, `Intent`, `StepKind` (+5). Hàm: `Valid()`, `Valid()`, `Implemented()`, `NeedsModel()`, `Valid()` (+2). |
| [route_outcome_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/route_outcome_test.go) | `Test` | 58 | Kiểm thử 1 ca: `TestRoutePlanAndOutcomeValidation`. |
| [tenantctx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/tenantctx.go) | `Code` | 62 | Kiểu: `tenantKey`, `workspaceKey`, `knowledgeKey`, `KnowledgeQuery`, `RetrievalReport`. Hàm: `WithTenant()`, `TenantFrom()`, `WithWorkspace()`, `WorkspaceFrom()`, `WithKnowledgeQuery()` (+1). |
| [value.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value.go) | `Code` | 180 | Kiểu: `ValueKind`, `Value`, `valueValidator`, `Span`, `Ambiguity` (+1). Hàm: `Valid()`, `validateMeasuredValue()`, `validateTextValue()`, `isDecimalLiteral()`, `Validate()` (+3). |
| [value_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/value_test.go) | `Test` | 77 | Kiểm thử 2 ca: `TestValueAndSpanValidation`, `TestValueValidateRejectsNonDecimalNumbers`. |
| [why_text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text.go) | `Code` | 29 | Hàm: `Quote()`, `Brief()`. |
| [why_text_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/contracts/why_text_test.go) | `Test` | 55 | Kiểm thử 4 ca: `TestQuoteDoesNotEscapeQuotes`, `TestQuoteWrapsAndPreservesSearchableText`, `TestQuoteTruncatesAtMaxQuoteRunes`, `TestBrief`. |

### `core/auth/` — 6 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Tầng xác thực SSO doanh nghiệp: băm mật khẩu bcrypt, Thin JWT HS256 (TokenCodec DIP), SessionStore và ủy quyền AI Agent.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [authenticator.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/authenticator.go) | `Code` | 79 | Kiểu: `Authenticator`, `StaticAuthenticator`, `TokenRouterAuthenticator`. Hàm: `BearerToken()`, `NewStaticAuthenticator()`, `Authenticate()`, `NewTokenRouterAuthenticator()`, `Authenticate()`. |
| [credentials.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/credentials.go) | `Code` | 25 | Hàm: `HashPassword()`, `VerifyPassword()`. |
| [jwt.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/jwt.go) | `Code` | 155 | Kiểu: `jwtHeader`, `TokenClaims`, `TokenVerifier`, `TokenCodec`, `HS256Signer` (+1). Hàm: `NewHS256Signer()`, `Sign()`, `Verify()`, `mac()`, `NewJWTAuthenticator()` (+1). |
| [session.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/session.go) | `Code` | 88 | Kiểu: `Session`, `SessionStore`, `MemorySessionStore`. Hàm: `IsActive()`, `NewMemorySessionStore()`, `Save()`, `Get()`, `Revoke()`. |
| [sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso.go) | `Code` | 285 | Kiểu: `UserProfile`, `DirectoryEntry`, `IdentityDirectory`, `MemoryIdentityDirectory`, `SSOLoginRequest` (+5). Hàm: `NewMemoryIdentityDirectory()`, `FindByEmail()`, `FindByTenantAndUser()`, `NewDirectorySSOProvider()`, `Login()` (+4). |
| [sso_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/auth/sso_test.go) | `Test` | 196 | Kiểm thử 2 ca: `TestSSOAuthThinJWTAndAgentDelegationFlow`, `TestTokenRouterAuthenticatorExplicitRouting`. |

### `core/decimal/` — 2 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Toán thập phân chính xác tuyệt đối bằng *big.Rat.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [decimal.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal.go) | `Code` | 92 | Hàm: `Parse()`, `Format()`, `Canonical()`, `Equal()`, `binary()` (+6). |
| [decimal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/decimal/decimal_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestPhepTinhChinhXac`. |

### `core/policy/` — 2 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Động cơ phân quyền Default-Deny biên dịch chỉ mục O(1), ScopeKind, DelegationAllows, Holding và InScope.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [policy.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy.go) | `Code` | 154 | Kiểu: `ScopeKind`, `RoleDef`, `Policy`. Hàm: `Valid()`, `Compile()`, `Validate()`, `roleHasCapability()`, `roleHasAllScope()` (+3). |
| [policy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/policy/policy_test.go) | `Test` | 113 | Kiểm thử 4 ca: `TestPolicyValidate`, `TestPolicyAllowsDefaultDenyAndDelegation`, `TestPolicyHoldingPreventsCrossRoleScopeBorrowing`, `TestPolicyInScopeMultiAttribute`. |

### `core/tenant/meta/` — 6 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Strict YAML decoder dùng chung, đọc pack.yaml, kiểm múi giờ IANA và băm SHA-256 PackVersion.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [knowledge_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/knowledge_k_test.go) | `Test` | 30 | Kiểm thử 1 ca: `TestMetaKnowledgeKBounds`. |
| [meta.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta.go) | `Code` | 204 | Kiểu: `Meta`, `AnswerPrompt`, `RerankThresholds`. Hàm: `ExpertMode()`, `Read()`, `validateMetaFields()`, `validateRerankThresholds()`, `validateAnswerMode()` (+3). |
| [meta_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/meta_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestMetaHasNoInternalEngineImports`. |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/number_kinds_test.go) | `Test` | 14 | Kiểm thử 1 ca: `TestNumberKindsMacDinhTat`. |
| [rerank_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/rerank_thresholds_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestMetaRerankThresholdsValid`, `TestMetaRerankThresholdsInvalid`. |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/meta/tier_0211_test.go) | `Test` | 49 | Kiểm thử 2 ca: `TestCoTier0211`, `TestKhoaS9ChuaHoTro`. |

### `core/tenant/` — 11 tệp
- **Thuộc:** `Phase 1 — Control Kernel` · **Trụ cột:** `NỀN CHUNG` — Tenant Runtime Loader: nạp và kiểm chéo 7 tệp YAML thành bộ nhớ chỉ đọc bất biến.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/answer_mode_test.go) | `Test` | 83 | Kiểm thử 2 ca: `TestPackAnswerModeValidation`, `TestPackAnswerPromptValidation`. |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/docs_only_pack_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestLoadDocsOnlyPackWithoutMetricTemplates`. |
| [exclusive_subjects_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/exclusive_subjects_test.go) | `Test` | 74 | Kiểm thử 3 ca: `TestLoadPackExclusiveSubjects`, `TestLoadPackMauModel`, `TestLoadPackAnswerModelRequiresModelTemplates`. |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/helpers_test.go) | `Test` | 7 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [knowledge_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/knowledge_fallback_test.go) | `Test` | 67 | Kiểm thử 3 ca: `TestLoadPackKnowledgeFallback`, `TestLoadPackKnowledgeFallbackMinCover`, `TestLoadPackMinCoverWithoutFallbackRejected`. |
| [narrow_parent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/narrow_parent_test.go) | `Test` | 25 | Kiểm thử 1 ca: `TestLoadPackNarrowParentValidation`. |
| [pack.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack.go) | `Code` | 293 | Kiểu: `metricsFile`, `intentsFile`, `Runtime`. Hàm: `Now()`, `Load()`, `loadQuerySections()`, `loadMetrics()`, `loadIntents()` (+2). |
| [pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/pack_test.go) | `Test` | 229 | Kiểm thử 6 ca: `TestLoadPackHopLe`, `TestPackVersionChangesOnContentEdit`, `TestLoadChanPackHong`, `TestLoadPackAssumptionRequiresPlaceholder` (+2). |
| [subjects.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/subjects.go) | `Code` | 50 | Kiểu: `foldedPhrase`. Hàm: `checkExclusiveSubjects()`. |
| [templates.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/templates.go) | `Code` | 158 | Kiểu: `templatesFile`. Hàm: `AllowedPlaceholderNames()`, `IsAllowedPlaceholder()`, `loadAndValidateTemplates()`, `placeholderNames()`. |
| [uninstalled_route_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/tenant/uninstalled_route_test.go) | `Test` | 18 | Kiểm thử 1 ca: `TestLoadPackRejectsUninstalledRoute`. |

### `data/normalization/` — 32 tệp
- **Thuộc:** `Phase 1 — Control Kernel (S2)` · **Trụ cột:** `DATA` — Chuẩn hóa ngôn ngữ & số liệu từ lexicon.yaml (precompiled O(1) units, multipliers, approxSym, placeholders).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [approx_markers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/approx_markers_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestPackApproxSymbolMarkers`. |
| [clause_context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context.go) | `Code` | 346 | Kiểu: `Asks`. Hàm: `Empty()`, `Timed()`, `AsksOf()`, `Missing()`, `wordToks()` (+17). |
| [clause_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_context_test.go) | `Test` | 107 | Kiểm thử 4 ca: `TestAsksOf`, `TestAsksMissing`, `TestSplitQuestions`, `TestContentWordsCoveredBy`. |
| [clause_subject_split_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/clause_subject_split_test.go) | `Test` | 26 | Kiểm thử 1 ca: `TestSplitQuestionsViSauLuocChuNgu`. |
| [count_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/count_nouns_test.go) | `Test` | 45 | Kiểm thử 2 ca: `TestContentWordsStripsCountNouns`, `TestTuChiHangDungMotMinh`. |
| [datetime.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/datetime.go) | `Code` | 510 | Hàm: `day()`, `weekStart()`, `monthRange()`, `dateValue()`, `periodValue()` (+21). |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine.go) | `Code` | 237 | Kiểu: `Options`. Hàm: `MultiplierAliases()`, `Normalize()`, `Raw()`, `foldLookalikes()`, `joinDigits()` (+4). |
| [engine_formats_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_formats_test.go) | `Test` | 90 | Kiểm thử 4 ca: `TestGapKyTuNhinGiongVeDangChuan`, `TestInvisibleCharsDoNotSplitNumbers`, `TestLayoutReadsUnitBeforeAndInBrackets`, `TestLayoutIgnoresNonQuantityNumbers`. |
| [engine_invalid_dates_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_invalid_dates_test.go) | `Test` | 74 | Kiểm thử 3 ca: `TestInvalidDatesRecorded`, `TestValidDatesAndNumbersNotFlaggedInvalid`, `TestInvalidDateDoesNotMutateSpans`. |
| [engine_regression_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_r_test.go) | `Test` | 278 | Kiểm thử 8 ca: `TestThangNamVietChuMangDuNam`, `TestDailyRateNotParsedAsSpecificDate`, `TestSwappedOrOutOfRangeDatesFlaggedInvalid`, `TestDateLikeTruthTable` (+4). |
| [engine_regression_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_regression_test.go) | `Test` | 305 | Kiểm thử 12 ca: `TestTwoDigitYearAndDotDashDates`, `TestExtendedDateRequiresLeadingDayWord`, `TestInvalidDotDashDatesRecorded`, `TestNonDateNumberGroupsNotFlaggedInvalid` (+8). |
| [engine_space_thousands_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_space_thousands_test.go) | `Test` | 217 | Kiểm thử 5 ca: `TestSpaceSeparatedThousands`, `TestUncertainSpaceThousandsMidText`, `TestStructuredSpaceThousandsAlwaysCertain`, `TestGroupSplitsName` (+1). |
| [engine_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/engine_test.go) | `Test` | 251 | Kiểm thử 6 ca: `TestNormalizeVectors`, `TestCanonicalTextReplacesNormalizedForms`, `TestInferredUnitHasLowerConfidence`, `TestConvertCungChieu` (+2). |
| [lexicon.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/lexicon.go) | `Code` | 327 | Kiểu: `Lexicon`, `UnitDef`, `MultiplierDef`, `TermDef`, `AbbrDef` (+8). Hàm: `Compile()`, `placeholders()`, `Unit()`, `Units()`, `UnitsOf()` (+1). |
| [matchers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/matchers.go) | `Code` | 393 | Hàm: `quantityFollows()`, `matchCode()`, `matchApprox()`, `matchQuantity()`, `SpaceGroup()` (+14). |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_fix_test.go) | `Test` | 29 | Kiểm thử 2 ca: `TestSplitQuestionsVeSongSongCoChuNguRieng`, `TestContentWordsGoTatTrungThuatNgu`. |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/merge_spans_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestMergeAccentedCountWords`. |
| [multidomain_proof_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/multidomain_proof_test.go) | `Test` | 172 | Kiểm thử 1 ca: `TestMultiDomainNormalizationProof`. |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/number_phrases_test.go) | `Test` | 188 | Kiểm thử 2 ca: `TestNumberPhraseWithoutMultiplier`, `TestStandaloneScaleWordAsShorthand`. |
| [numparse.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numparse.go) | `Code` | 83 | Hàm: `parseDecimal()`, `formatDecimal()`, `parseLocaleNumber()`, `validThousands()`. |
| [numwords_vi.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/numwords_vi.go) | `Code` | 363 | Kiểu: `viWord`, `viNumWord`. Hàm: `ratioWord()`, `lookupNumberWord()`, `percentWord()`, `readNumberPhrase()`, `runStart()` (+7). |
| [pack_nouns_context_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_context_test.go) | `Test` | 51 | Kiểm thử 1 ca: `TestConstructionPackLabelAndCountNouns`. |
| [pack_nouns_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/pack_nouns_test.go) | `Test` | 57 | Kiểm thử 1 ca: `TestPackDeclaredLabelAndCountNouns`. |
| [parts_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/parts_test.go) | `Test` | 197 | Kiểm thử 7 ca: `TestParseLocaleNumber`, `TestParseViNumberWords`, `TestHasThousandsWord`, `TestHasNumberWord` (+3). |
| [postprocess.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/postprocess.go) | `Code` | 137 | Hàm: `pendingAbbrSpan()`, `pendingAbbrOf()`, `resolveAbbreviations()`, `resolveAbbreviationMeaning()`, `unitsFromTerms()` (+4). |
| [qualifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier.go) | `Code` | 255 | Kiểu: `QualifierKind`, `Qualifier`. Hàm: `PeriodWordBefore()`, `PeriodQualifier()`, `rateWordAt()`, `digitBefore()`, `LabelContext()` (+6). |
| [qualifier_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/qualifier_test.go) | `Test` | 31 | Kiểm thử 1 ca: `TestPeriodWordBefore`. |
| [ratio_words_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/ratio_words_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestRatioPhraseDoesNotEmitBillion`, `TestRatioABNotParsedAsDateTime`. |
| [shared_raw_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/shared_raw_test.go) | `Test` | 24 | Kiểm thử 1 ca: `TestRawKhopNormalize`. |
| [stress_30_cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/stress_30_cases_test.go) | `Test` | 420 | Kiểm thử 1 ca: `TestNormalization30RealWorldCases`. |
| [text.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text.go) | `Code` | 246 | Kiểu: `tokKind`, `token`. Hàm: `NFC()`, `foldRune()`, `Fold()`, `ToneKey()`, `HasDiacritic()` (+10). |
| [text_nfd_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/normalization/text_nfd_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestFoldAndHasDiacriticHandleNFDInput`. |

### `intelligence/router/` — 5 tệp
- **Thuộc:** `Phase 1 — Control Kernel (S5)` · **Trụ cột:** `DECISION` — Định tuyến tất định 8 cửa kiểm soát, Narrowing và bảng khai báo routeStepTemplates.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [multi_role_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/multi_role_scope_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestRouteMultiRoleSingleRoleScope`. |
| [parent_narrowing_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/parent_narrowing_test.go) | `Test` | 45 | Kiểm thử 1 ca: `TestNarrowByPackDeclaredParentType`. |
| [router.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router.go) | `Code` | 317 | Kiểu: `Settings`, `ParentType`, `checkFn`. Hàm: `Route()`, `routeUnresolvedIntent()`, `checkCapabilities()`, `checkEntityScopes()`, `buildSteps()` (+5). |
| [router_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_test.go) | `Test` | 98 | Kiểm thử 3 ca: `TestAllowsIsFailClosed`, `TestRouteClarificationReasonDetails`, `TestRouteChecksSlotsInDeterministicOrder`. |
| [router_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/router/router_why_test.go) | `Test` | 203 | Kiểm thử 3 ca: `TestRouteRecordsChecksInOrder`, `TestNarrowRecordsBeforeAndAfterCandidates`, `TestRouteChecksCompareHybridAndMetricScope`. |

### `data/ingestion/` — 15 tệp
- **Thuộc:** `Phase 2 — DATA` · **Trụ cột:** `DATA` — Tiếp nhận dữ liệu thô (CSV/Excel/JSON/Zalo/PDF), Quarantine và khử trùng TR1–TR3 (bitset O(1)).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/bridge.go) | `Code` | 38 | Hàm: `LoadDirectory()`, `Facts()`. |
| [chong_trung_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/chong_trung_test.go) | `Test` | 66 | Kiểm thử 2 ca: `TestBanGhiXuatOHaiTepChiTinhMotLan`, `TestTinGuiLaiTrongCuaSoKhongCong`. |
| [classifier.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/classifier.go) | `Code` | 118 | Kiểu: `MessageKind`, `Classification`, `MessageClassifier`, `RuleMessageClassifier`. Hàm: `NewRuleMessageClassifier()`, `Classify()`, `foldMarkers()`, `isWordChar()`, `matchMarkerWithBoundary()` (+1). |
| [conformer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/conformer.go) | `Code` | 244 | Kiểu: `conformer`. Hàm: `field()`, `add()`, `freeTextDate()`, `freeText()`, `quantity()` (+1). |
| [dedup.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/dedup.go) | `Code` | 118 | Kiểu: `Deduplicator`. Hàm: `NewDeduplicator()`, `MarkKey()`, `CheckTR2()`, `ApplyTR3()`, `normalizeText()`. |
| [ghi_chu_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ghi_chu_test.go) | `Test` | 81 | Kiểm thử 2 ca: `TestFactGiuGhiChuSuyLuan`, `TestFactGiuGhiChuSuyLuanQuaPG`. |
| [ingest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest.go) | `Code` | 194 | Kiểu: `Observation`, `Quarantine`, `Result`, `entityRecord`, `index` (+1). Hàm: `loadIndex()`, `directoryFor()`, `Run()`, `Ingest()`. |
| [ingest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/ingest_test.go) | `Test` | 260 | Kiểm thử 2 ca: `TestIngestFiveFormatsToObservationsOrQuarantine`, `TestLoadSourcesRejectsBrokenMaps`. |
| [luoc_do_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/luoc_do_test.go) | `Test` | 130 | Kiểm thử 2 ca: `TestLuocDoDanhMucDoPackKhai`, `TestLuocDoDanhMucHongBiChan`. |
| [phase1_audit_fixes_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/phase1_audit_fixes_test.go) | `Test` | 137 | Kiểm thử 5 ca: `TestPhase1Fix2_ReaderRegistryOCP`, `TestPhase1Fix3_ExcelVerticalMergedCells`, `TestPhase1Fix5_BoundedFileSizeGuard`, `TestPhase1Fix7_ConfigurablePDFHeaderLinesAndLinePattern` (+1). |
| [provenance_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/provenance_test.go) | `Test` | 119 | Kiểm thử 2 ca: `TestFactGiuNguoiGuiVaGioGui`, `TestFactGiuNguonGocQuaPG`. |
| [readers.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/readers.go) | `Code` | 368 | Kiểu: `TextExtractor`, `ContextTextExtractor`, `PdfToText`, `FormatReader`, `ReaderRegistry`. Hàm: `PDFTextContext()`, `PDFText()`, `NewReaderRegistry()`, `Register()`, `Has()` (+14). |
| [sources.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/sources.go) | `Code` | 186 | Kiểu: `FileSpec`, `SourceSpec`, `EntityList`, `FreeTextEntity`, `SourceMap`. Hàm: `EffectiveResendWindow()`, `LoadSources()`. |
| [thieu_rong_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/thieu_rong_test.go) | `Test` | 190 | Kiểm thử 5 ca: `TestNguonKhaiMaThieuTepThiDung`, `TestMatMotTrongNTepThiDung`, `TestTepRongCauTrucThiDung`, `TestHangThuaOVaoCachLy` (+1). |
| [trung_khoa_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/ingestion/trung_khoa_test.go) | `Test` | 40 | Kiểm thử 1 ca: `TestBanGhiTrungKhoaVaoCachLy`. |

### `data/entityresolution/` — 5 tệp
- **Thuộc:** `Phase 2 — DATA (S3)` · **Trụ cột:** `DATA` — Nhận diện thực thể & phả hệ bằng chỉ mục pre-sorted O(1) + ASCII zero-alloc.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [compiled_index_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/compiled_index_test.go) | `Test` | 22 | Kiểm thử 1 ca: `TestPhase1Fix4_CompiledIndexMatchesResolve`. |
| [resolver.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver.go) | `Code` | 291 | Kiểu: `Alias`, `Entity`, `Directory`, `CompiledIndex`, `keySpan`. Hàm: `Compile()`, `Resolve()`, `Resolve()`, `keySpans()`, `Key()` (+4). |
| [resolver_cum_dai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_cum_dai_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestResolveCumDaiNhatThang`. |
| [resolver_hoi_quy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_hoi_quy_test.go) | `Test` | 56 | Kiểm thử 1 ca: `TestResolveAmbiguousMentionBytes`. |
| [resolver_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/entityresolution/resolver_test.go) | `Test` | 117 | Kiểm thử 4 ca: `TestKey`, `TestResolve`, `TestResolveReportsMentionBytes`, `TestLoiDanhMucCoNhan`. |

### `data/sourceoftruth/` — 6 tệp
- **Thuộc:** `Phase 2 — DATA` · **Trụ cột:** `DATA` — Danh mục chỉ số (precompiled O(1) labels/authority) và hòa giải số liệu bằng *big.Rat.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [aggregate_last_multi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/aggregate_last_multi_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestPhase1Fix6_AggregateLastAcrossMultipleEntities`. |
| [catalog.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/catalog.go) | `Code` | 188 | Kiểu: `MetricDef`, `SourceRank`, `DerivedDef`, `Catalog`. Hàm: `SourceLabel()`, `Compile()`, `InRange()`, `MetricIDs()`, `Metric()` (+2). |
| [du_hai_ve_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/du_hai_ve_test.go) | `Test` | 50 | Kiểm thử 1 ca: `TestChenhLechCapNhomChiKhiDuHaiVe`. |
| [property_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/property_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestThuocTinhTongKhongAmVaDanXuat`. |
| [query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query.go) | `Code` | 342 | Kiểu: `Observation`, `Fact`, `Store`, `MetricQuery`, `Result`. Hàm: `Query()`, `aggregate()`, `factEvidence()`, `PeriodKey()`, `Derive()` (+5). |
| [query_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/data/sourceoftruth/query_test.go) | `Test` | 221 | Kiểm thử 10 ca: `TestCungNguonCungNgayLaCongDon`, `TestKhacNguonCungChiSoChonTheoThamQuyen`, `TestBonChiSoKhacNhauKhongDeNhau`, `TestThamQuyenKhongPhaiTenHayDoMoi` (+6). |

### `intelligence/intent/` — 10 tệp
- **Thuộc:** `Phase 3 — DECISION (S4)` · **Trụ cột:** `DECISION` — Phân loại ý định O(1) byName, tách mệnh đề, khớp tín hiệu và điền Slots.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [classify.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/classify.go) | `Code` | 447 | Hàm: `Classify()`, `aliasCandidates()`, `classify()`, `asksData()`, `clausesOf()` (+8). |
| [clauses.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/clauses.go) | `Code` | 485 | Hàm: `backgroundRanges()`, `clauseSpans()`, `premiseRanges()`, `ownMetric()`, `neutralOnly()` (+24). |
| [intent_hoi_quy_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_hoi_quy_r_test.go) | `Test` | 87 | Kiểm thử 2 ca: `TestCauQuyTrinhThuanNhieuThucTheKhongHoiLaiOan`, `TestClausesOf`. |
| [intent_hoi_quy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_hoi_quy_test.go) | `Test` | 112 | Kiểm thử 2 ca: `TestCauGhepSoLieuVaQuyTrinhNeuThucTheHoacNgayHongThiGiuYDinhSoLieu`, `TestKyLongNhauLaMotKyHepLaKyCuaKhe`. |
| [intent_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_test.go) | `Test` | 526 | Kiểm thử 13 ca: `TestDataRouteRequiresCapability`, `TestFocusClause`, `TestKheMotGiaTriDienNhuCu`, `TestKheNhieuGiaTriKhacNhauKhongDuocDien` (+9). |
| [intent_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/intent_why_test.go) | `Test` | 240 | Kiểm thử 6 ca: `TestClassifyGiaiThichKhopDuVaKhopMotPhan`, `TestClassifyNguonUngVienHoiLai`, `TestClassifyNguonUngVienKhongGhiLap`, `TestClassifyTrichMenhDeHoiKhongThoatNhay` (+2). |
| [nhan_cua_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/nhan_cua_pack_test.go) | `Test` | 67 | Kiểm thử 2 ca: `TestHasFigureDocNhanCuaPack`, `TestGoiYMoHoTheoKieuChaCuaPack`. |
| [route_chua_cai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/route_chua_cai_test.go) | `Test` | 23 | Kiểm thử 1 ca: `TestRouteChuaCaiBiChanLucNap`. |
| [signals.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/signals.go) | `Code` | 616 | Hàm: `dataIn()`, `conditional()`, `consequent()`, `ValidSignal()`, `signalHit()` (+32). |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/intent/types.go) | `Code` | 338 | Kiểu: `Def`, `Unsupported`, `Options`, `SlotDef`, `Set` (+4). Hàm: `SetOptions()`, `hitDefs()`, `Compile()`, `topPriority()`, `Installed()` (+10). |

### `core/pipeline/` — 47 tệp
- **Thuộc:** `Phase 3 — DECISION (S0→S10)` · **Trụ cột:** `DECISION` — Pipeline S0→S10 dùng Route Strategy Registry (routeExecutors), xác nhận claim và ghi vết.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode.go) | `Code` | 50 | Hàm: `typedBody()`, `noteTyped()`. |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/answer_mode_test.go) | `Test` | 341 | Kiểm thử 8 ca: `TestCheDoMacDinhYNhuCu`, `TestCheDoMoiYCoKieu`, `TestCheDoMoiKienThucNgheCoSoChanCaCau`, `TestCheDoMoiKhongBangChung` (+4). |
| [ask.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask.go) | `Code` | 379 | Kiểu: `KnowledgeRetriever`, `IntentFallback`, `Deps`, `Ask`, `Outcome`. Hàm: `contextK()`, `Handle()`, `decision()`, `valueText()`, `Replay()`. |
| [ask_hoi_quy_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_hoi_quy_r_test.go) | `Test` | 129 | Kiểm thử 5 ca: `TestSentenceStartDauChamLung`, `TestClaimConnector`, `TestContrastLeadingVaPrevClauseStart`, `TestRateAfter` (+1). |
| [ask_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ask_test.go) | `Test` | 57 | Kiểm thử 3 ca: `TestFragmentGiaTriChuaBienKhongBiThay`, `TestFragmentKhongGhepSoQuaBienMau`, `TestFragmentGiuHanhViCu`. |
| [ca_bang_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/ca_bang_test.go) | `Test` | 42 | Kiểm thử 2 ca: `TestKnowledgeCaBangS9ThaySoCuaHangKhongCham`, `TestKnowledgeKhongCaBangKhiPackTat`. |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/chunk_floor_test.go) | `Test` | 51 | Kiểm thử 2 ca: `TestCoAnswerChiChoLuotTraLoi`, `TestVetS6KeDoanBiSanLoai`. |
| [claim.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim.go) | `Code` | 461 | Kiểu: `subjectFacts`, `ownerRef`. Hàm: `verdictGap()`, `subjectOf()`, `gap()`, `markerCount()`, `sourceMentions()` (+12). |
| [claim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/claim_test.go) | `Test` | 250 | Kiểm thử 3 ca: `TestVerdictGap`, `TestViTuDauCauVong5`, `TestSubjectGapPhamViHoi`. |
| [confirm_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/confirm_claims.go) | `Code` | 388 | Kiểu: `mention`, `claimCand`, `claimSet`. Hàm: `claimedValue()`, `confirming()`, `inMetricUnit()`, `confirmClaims()`, `mentionsOf()` (+16). |
| [context_k_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/context_k_test.go) | `Test` | 59 | Kiểm thử 2 ca: `TestContextKTheoPack`, `TestContextKChiChoLuotTraLoi`. |
| [conversation.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/conversation.go) | `Code` | 298 | Kiểu: `QueryRewriter`, `ConversationHistory`, `rewritten`, `MemoryHistory`, `historyKey` (+1). Hàm: `rewrite()`, `hasHistory()`, `knowledgeIntent()`, `checkRewrite()`, `NewMemoryHistory()` (+4). |
| [derived_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/derived_calc.go) | `Code` | 184 | Kiểu: `draftNum`, `evPercent`. Hàm: `knowledgeValues()`, `lenientNumbers()`, `hasNum()`, `derived()`, `percentsOf()` (+3). |
| [doi_tuong_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/doi_tuong_test.go) | `Test` | 163 | Kiểm thử 4 ca: `TestKnowledgeKiemDoiTuong`, `TestKnowledgeMauCauBanNhapModel`, `TestKnowledgeSoHieuNguonKhongPhaiBangChung`, `TestKnowledgeNhieuYDeuSaiDoiTuongGiuViPham`. |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/evidence.go) | `Code` | 33 | Hàm: `Evidence()`. |
| [execute_knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_knowledge.go) | `Code` | 553 | Kiểu: `askedKey`, `conversationKey`. Hàm: `answerKnowledge()`, `answerParts()`, `sameLead()`, `knowledgeAsOf()`, `askedMark()` (+12). |
| [execute_metric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/execute_metric.go) | `Code` | 202 | Hàm: `answerMetric()`. |
| [hybrid_tri_thuc_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/hybrid_tri_thuc_test.go) | `Test` | 72 | Kiểm thử 2 ca: `TestHybridTriThucChiVeTriThuc`, `TestHybridTriThucTheoMocCauHoi`. |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_fix_test.go) | `Test` | 85 | Kiểm thử 4 ca: `TestProbeMaDungTron`, `TestProbeGomSoHieuBang`, `TestLenientChiKhiCoVaConChan`, `TestDoPhuCauVietLaiKhongTinhTenNguon`. |
| [merge_spans_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/merge_spans_test.go) | `Test` | 123 | Kiểm thử 6 ca: `TestGopSoTinhRaPhanTramNgam`, `TestGopSoTinhRaKhongNhanKetQua0`, `TestGopMaTrongTenNguon`, `TestGopLuotHoiCoBangThemVaNhanThamKhao` (+2). |
| [nhieu_y_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/nhieu_y_test.go) | `Test` | 96 | Kiểm thử 4 ca: `TestKnowledgeNhieuY`, `TestKnowledgeNhieuYThieuY`, `TestKnowledgeNhieuYCungDoan`, `TestKnowledgeNhieuYCungDoanMotLoiGoi`. |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/number_kinds_test.go) | `Test` | 215 | Kiểm thử 4 ca: `TestLoaiSoS9CaDuong`, `TestLoaiSoS9CaAm`, `TestLoaiSoS9GiuCaAmCu`, `TestSectionRefsBangHinh`. |
| [reference_docs.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/reference_docs.go) | `Code` | 32 | Hàm: `isReference()`, `labelReferences()`. |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/render.go) | `Code` | 233 | Hàm: `now()`, `validateRequest()`, `firstEntitySlot()`, `periodBounds()`, `parseBounds()` (+11). |
| [route_executors.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/route_executors.go) | `Code` | 127 | Kiểu: `routeExecContext`, `routeHandler`. Hàm: `execClarification()`, `execStaticTemplate()`, `execMetricOrHybrid()`, `execRAG()`. |
| [s4_fallback.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback.go) | `Code` | 219 | Kiểu: `KnowledgeProbe`. Hàm: `KnowledgeProbeFor()`, `Intent()`, `transientThirdParty()`, `Fallback()`, `uncovered()` (+7). |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/s4_fallback_test.go) | `Test` | 65 | Kiểm thử 2 ca: `TestKnowledgeProbeTrangThai`, `TestKnowledgeProbeDoPhu`. |
| [scope_redact.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact.go) | `Code` | 179 | Kiểu: `scopeRedactor`. Hàm: `newScopeRedactor()`, `lineageIndex()`, `finalWhy()`, `entityRefs()`, `line()` (+6). |
| [scope_redact_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/scope_redact_test.go) | `Test` | 173 | Kiểm thử 5 ca: `TestScopeRedactorDungRieng`, `TestNewScopeRedactorKhoaVaTen`, `TestNewScopeRedactorKhoaMaTenRieng`, `TestFinalWhyCheTruocKhiCat` (+1). |
| [so_cau_hoi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/so_cau_hoi_test.go) | `Test` | 123 | Kiểm thử 5 ca: `TestKnowledgeSoCauHoi`, `TestKnowledgeSoCauHoiChiSoNguoiGo`, `TestKnowledgeSoCauHoiChiSoHieu`, `TestSectionRefs` (+1). |
| [thu_tu_khe_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/thu_tu_khe_test.go) | `Test` | 31 | Kiểm thử 1 ca: `TestKheChuTheVaKyTheoThuTuCoDinh`. |
| [tier_0211_s1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_s1_test.go) | `Test` | 48 | Kiểm thử 2 ca: `TestLabelReferences`, `TestEvidenceTraVetVaNhan`. |
| [tier_0211_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tier_0211_test.go) | `Test` | 257 | Kiểm thử 11 ca: `TestKnowledgeSoTinhRa`, `TestKnowledgeSoTinhRaChiPhanTram`, `TestLenientSoNguoiHoiKhongLaKetQua`, `TestPercentsOf` (+7). |
| [topic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic.go) | `Code` | 140 | Kiểu: `sectionRef`. Hàm: `knowledgePart()`, `KnowledgeTopic()`, `expandAbbr()`, `canonCodes()`, `refRegexps()` (+1). |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/topic_test.go) | `Test` | 51 | Kiểm thử 2 ca: `TestKnowledgeTopic`, `TestKnowledgePart`. |
| [tra_loi_dung_y_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/tra_loi_dung_y_test.go) | `Test` | 102 | Kiểm thử 3 ca: `TestKnowledgeDoanKhongMangDieuCauHoiDoi`, `TestKnowledgeDoanMangDuGiuNguyen`, `TestKnowledgeMocThoiGian`. |
| [trace_decision_invariant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_decision_invariant_test.go) | `Test` | 100 | Kiểm thử 1 ca: `TestVetKhongDoiQuyetDinh`. |
| [trace_fallback_0e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_fallback_0e_test.go) | `Test` | 150 | Kiểm thử 5 ca: `TestDuPhongS4GhiLyDoMoiNhanh`, `TestKnowledgeProbeForDoPhuTheoPack`, `TestDuPhongS4KhongGhiVetLuotDaKhop`, `TestDuPhongS4VanHoiLuotDaKhop` (+1). |
| [trace_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_retrieval_test.go) | `Test` | 38 | Kiểm thử 1 ca: `TestNoteExecute`. |
| [trace_s10_delivery_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/trace_s10_delivery_test.go) | `Test` | 136 | Kiểm thử 2 ca: `TestVetS10CauGiaoBiCatTruocDecisionThiS10LaBuocLechDauTien`, `TestVetS10CauGhiTrongBanGhiBiCatThiS10Lech`. |
| [viet_lai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/viet_lai_test.go) | `Test` | 445 | Kiểm thử 19 ca: `TestVietLaiCauKhongTuKhoa`, `TestVietLaiNoiTiep`, `TestVietLaiBiLoai`, `TestVietLaiLoi` (+15). |
| [viet_tat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/viet_tat_test.go) | `Test` | 61 | Kiểm thử 3 ca: `TestExpandAbbr`, `TestVietTatTruyXuat`, `TestVietTatTruyXuatKhoBonDieu`. |
| [why.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why.go) | `Code` | 324 | Kiểu: `hiddenCandidate`, `clarifyInfo`, `checkGroup`. Hàm: `rawSpan()`, `refKeys()`, `distinct()`, `distinctRefs()`, `candidateCount()` (+8). |
| [why_chot_s8_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_chot_s8_test.go) | `Test` | 116 | Kiểm thử 4 ca: `TestDraftLedgerSettleCheTruocKhiCat`, `TestDraftLedgerSettleKhongDoiKhiKhongCoGiDeChe`, `TestVetS8KhoaVatQuaChoCatQuaHandle`, `TestDraftLedgerSettleBanNhapBiLoaiKhongInChu`. |
| [why_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_draft_test.go) | `Test` | 257 | Kiểm thử 8 ca: `TestTextDigestDemKyTuVaLamSachTruoc`, `TestDraftHeadCat80KyTu`, `TestNoteDraftTungChu`, `TestDongS8QuaChoChePhamViVaWithholdQuoted` (+4). |
| [why_steps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_steps.go) | `Code` | 358 | Kiểu: `gate`, `draftLedger`, `ledgerDraft`, `ledgerKey`. Hàm: `noteRetrieved()`, `noteExecute()`, `noteCited()`, `noteGate()`, `textDigest()` (+21). |
| [why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/core/pipeline/why_test.go) | `Test` | 361 | Kiểm thử 11 ca: `TestGapMeaningDuMaChieu`, `TestExplainNormalizeGiuMoiThu`, `TestExplainResolveKhongKeTrangThaiPhamViTungUngVien`, `TestExplainIntentCatNguonUngVien` (+7). |

### `intelligence/rag/` — 29 tệp
- **Thuộc:** `Phase 4 — AI Capability (RAG)` · **Trụ cột:** `AI CAPABILITY` — Kho tri thức tách SRP: visibility.go (ACL/Version O(1)), scoring.go (IDF/Hybrid), expansion.go (bảng/đoạn liền kề), chunker.go.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [adjacent_chunks_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/adjacent_chunks_test.go) | `Test` | 236 | Kiểm thử 6 ca: `TestExtendDoanKe`, `TestExtendDoanKeGiuHang`, `TestExtendThemBang`, `TestLabelAsked` (+2). |
| [ca_bang_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/ca_bang_test.go) | `Test` | 152 | Kiểm thử 5 ca: `TestCaBangKhiTraLoi`, `TestCaBangGiuChoVaKhongLap`, `TestCaBangGopVoiCauDan`, `TestCaBangQuaTranGiuTungHang` (+1). |
| [cat_bang_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/cat_bang_test.go) | `Test` | 145 | Kiểm thử 6 ca: `TestCatBangLapHeader`, `TestCatBangPhuHetVanBan`, `TestCatBangDanhSachDoanChinhXac`, `TestCatBangCacDangLa` (+2). |
| [chu_pdf_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chu_pdf_test.go) | `Test` | 182 | Kiểm thử 4 ca: `TestChuPDFNoiDongGay`, `TestChuPDFBangVaDauTrang`, `TestChuPDFChiApChoPDF`, `TestChuPDFSoTrangPhaiThanhDay`. |
| [chunk_floor_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunk_floor_test.go) | `Test` | 147 | Kiểm thử 3 ca: `TestSanTungDoanTatNhuCu`, `TestSanTungDoanBat`, `TestSanTungDoanDoanThemVaVuot`. |
| [chunker.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/chunker.go) | `Code` | 437 | Kiểu: `item`, `injectionRule`. Hàm: `markerRank()`, `parseBody()`, `groupList()`, `longDelim()`, `cells()` (+5). |
| [document_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/document_version_test.go) | `Test` | 330 | Kiểm thử 13 ca: `TestRetrieveChiBanDangHieuLuc`, `TestRetrieveHaiBanCungHieuLucLaXungDot`, `TestRetrieveKhongCoBanHieuLuc`, `TestRetrieveTrangThaiChuaDuyetKhongPhucVu` (+9). |
| [expansion.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/expansion.go) | `Code` | 297 | Kiểu: `lazySections`. Hàm: `extend()`, `labelAsked()`, `sectionRef()`, `sectionsOf()`, `missingSections()` (+1). |
| [khoi_phuc_dau_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/khoi_phuc_dau_test.go) | `Test` | 132 | Kiểm thử 1 ca: `TestKhoiPhucDauCauKhongDau`. |
| [khu_trung_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/khu_trung_test.go) | `Test` | 27 | Kiểm thử 1 ca: `TestKhuTrungNoiDungTruocTopK`. |
| [markdown_loader.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/markdown_loader.go) | `Code` | 135 | Kiểu: `frontMatter`. Hàm: `LoadMarkdown()`, `loadMarkdown()`, `parseDocText()`, `validDate()`, `parseFrontMatter()`. |
| [muc_ton_tai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/muc_ton_tai_test.go) | `Test` | 123 | Kiểm thử 2 ca: `TestMucKhongTonTai`, `TestMucConKhongTonTai`. |
| [nhung_ban_nhap_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/nhung_ban_nhap_test.go) | `Test` | 73 | Kiểm thử 1 ca: `TestNhungKhongGuiBanNhap`. |
| [pdf.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/pdf.go) | `Code` | 164 | Hàm: `pdfClean()`, `pdfLines()`, `continues()`, `upperLine()`. |
| [prompt_injection_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/prompt_injection_gate_test.go) | `Test` | 114 | Kiểm thử 4 ca: `TestCongGiuCauNhamVaoTroLy`, `TestCongKhongGiuOanVanBanQuyTrinh`, `TestKeepPublishedVaCauNhamVaoTroLy`, `TestTaiLieuNhiemLenhKhongThanhBangChung`. |
| [quality_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/quality_gate_test.go) | `Test` | 191 | Kiểm thử 9 ca: `TestCongChatLuongBangMatCot`, `TestCongChatLuongHangThieuO`, `TestCongChatLuongKhongDungBanTot`, `TestCongChatLuongCacCaSoat` (+5). |
| [rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/rag_test.go) | `Test` | 136 | Kiểm thử 4 ca: `TestRetrieveTenantVaACL`, `TestRetrieveLuatDauVaCumNghiVan`, `TestRetrieveTatDinh`, `TestRetrieveACLRongKhongAiDoc`. |
| [retrieval_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/retrieval_trace_test.go) | `Test` | 116 | Kiểm thử 1 ca: `TestVetTruyXuat`. |
| [scoring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/scoring.go) | `Code` | 221 | Hàm: `Retrieve()`, `report()`, `idfScore()`, `dupText()`, `evidenceOf()` (+1). |
| [semantic.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic.go) | `Code` | 355 | Kiểu: `Embedder`, `Reranker`, `Semantic`, `docVocab`, `lazyVocab`. Hàm: `EmbedKey()`, `embedText()`, `releasable()`, `EmbedTexts()`, `cosine()` (+6). |
| [semantic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/semantic_test.go) | `Test` | 273 | Kiểm thử 9 ca: `TestLaiTimDuocChuKhacTaiLieu`, `TestLaiPhamVi`, `TestLaiQuyenTheoTungBan`, `TestLaiXungDotPhienBan` (+5). |
| [source.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source.go) | `Code` | 326 | Kiểu: `Source`, `SourceFunc`, `SourceSpec`, `HeadingRule`, `SourceFactory` (+1). Hàm: `Load()`, `headingRules()`, `markHeadings()`, `FileKinds()`, `LoadSourceSpecs()` (+7). |
| [source_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/source_test.go) | `Test` | 133 | Kiểm thử 1 ca: `TestNguonTriThuc`. |
| [ten_tai_lieu_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/ten_tai_lieu_test.go) | `Test` | 61 | Kiểm thử 1 ca: `TestTenTaiLieuKhaiONguon`. |
| [text_table_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/text_table_gate_test.go) | `Test` | 59 | Kiểm thử 2 ca: `TestTepKhongChuBiGiu`, `TestBangMatPhanCachBanDauBiGiu`. |
| [topic_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/topic_test.go) | `Test` | 110 | Kiểm thử 5 ca: `TestRetrieveChuDeNgoaiKho`, `TestRetrieveChuDeNuaNgoaiKho`, `TestRetrieveChuDeTuChungKhongLaBangChung`, `TestRetrieveChuDeTuChungPhaiCoOMoiTaiLieu` (+1). |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/types.go) | `Code` | 135 | Kiểu: `Document`, `chunk`, `wholeTable`, `MemoryIndex`. Hàm: `words()`, `indexTerms()`, `queryTerms()`. |
| [u3b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/u3b_test.go) | `Test` | 192 | Kiểm thử 5 ca: `TestDuongDanMucVaGomDanhSach`, `TestGomDanhSachTachTheoTran`, `TestLuatTieuDeCuaNguon`, `TestTieuDeTrongVanLaDoan` (+1). |
| [visibility.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/rag/visibility.go) | `Code` | 143 | Hàm: `NewMemoryIndex()`, `pathLine()`, `docHasRole()`, `visible()`, `servable()` (+2). |

### `intelligence/models/` — 18 tệp
- **Thuộc:** `Phase 5 — CONTROL & PROOF (S8)` · **Trụ cột:** `CONTROL` — Giao tiếp tầng sinh ngôn ngữ, viết lại câu hỏi và nhúng vector.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [answer_mode.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode.go) | `Code` | 55 | Hàm: `systemFor()`, `typedDraft()`. |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/answer_mode_test.go) | `Test` | 123 | Kiểm thử 3 ca: `TestLoiDanMacDinhYNhuCu`, `TestLoiDanTheoPack`, `TestYCoKieuPhanTich`. |
| [caller.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/caller.go) | `Code` | 115 | Kiểu: `caller`. Hàm: `post()`, `once()`, `rejected()`. |
| [chat.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat.go) | `Code` | 125 | Kiểu: `Chat`, `Answerer`, `chatMessage`. Hàm: `NewAnswerer()`, `Generate()`, `Name()`, `escapeTags()`, `packEvidence()` (+2). |
| [chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/chat_test.go) | `Test` | 239 | Kiểm thử 5 ca: `TestChatGateway`, `TestBocBangChung`, `TestNewAnswerer`, `TestNewChat` (+1). |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide.go) | `Code` | 101 | Kiểu: `Decide`, `decideResp`. Hàm: `NewDecider()`, `Choice()`, `Propositions()`, `okProb()`, `bad()`. |
| [decide_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/decide_test.go) | `Test` | 106 | Kiểm thử 2 ca: `TestDecide`, `TestDecideTranTong`. |
| [embed.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed.go) | `Code` | 287 | Kiểu: `ServiceConfig`, `keyRing`, `Embedder`, `Reranker`, `Embeddings` (+1). Hàm: `ServiceFromEnv()`, `check()`, `fieldNames()`, `next()`, `ring()` (+13). |
| [embed_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/embed_test.go) | `Test` | 287 | Kiểm thử 6 ca: `TestEmbeddings`, `TestRerank`, `TestServiceConfig`, `TestEmbedderRerankerKieuHep` (+2). |
| [messages.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages.go) | `Code` | 202 | Kiểu: `Messages`, `MessagesTrace`, `messagesRequest`, `messagesThinking`, `messagesOutput` (+2). Hàm: `SystemPrompt()`, `Generate()`. |
| [messages_giao_thuc_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_giao_thuc_test.go) | `Test` | 48 | Kiểm thử 1 ca: `TestMessagesTheoGiaoThuc`. |
| [messages_http.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_http.go) | `Code` | 307 | Kiểu: `Config`. Hàm: `backoffFor()`, `sleepCtx()`, `send()`, `redactURL()`, `jsonObject()` (+9). |
| [messages_params_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_params_test.go) | `Test` | 320 | Kiểm thử 14 ca: `TestMessagesMacDinhKhongGuiSampling`, `TestMessagesProviderTuChoiTemperature`, `TestMessagesGuiThamSoDaCauHinh`, `TestMessagesThuLai` (+10). |
| [messages_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/messages_test.go) | `Test` | 135 | Kiểm thử 3 ca: `TestMessagesGateway`, `TestNewTheoCauHinh`, `TestMessagesDuaTenNguon`. |
| [models.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models.go) | `Code` | 95 | Kiểu: `Request`, `Gateway`, `Extractive`. Hàm: `Generate()`, `lead()`, `Calls()`, `Reset()`, `FromConfig()`. |
| [models_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/models_test.go) | `Test` | 84 | Kiểm thử 3 ca: `TestExtractive`, `TestFromConfig`, `TestExtractiveNoiDoanCungMuc`. |
| [rewrite.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite.go) | `Code` | 78 | Kiểu: `Turn`, `RewriteRequest`, `RewriteResult`, `Rewriter`. Hàm: `escapeRewriteTags()`, `packRewrite()`, `NewRewriter()`, `Rewrite()`. |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/intelligence/models/rewrite_test.go) | `Test` | 126 | Kiểm thử 4 ca: `TestRewriter`, `TestRewriterTuVung`, `TestRewriterKhongLaGateway`, `TestNewRewriterGatewayProvider`. |

### `reliability/validation/` — 20 tệp
- **Thuộc:** `Phase 5 — CONTROL & PROOF (S9)` · **Trụ cột:** `CONTROL` — Cổng kiểm chứng S9 (O(D+C) date set, pre-parsed *big.Rat, tái sử dụng ContextPackage.Index).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [binding.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding.go) | `Code` | 143 | Hàm: `CountNumbers()`, `BindClaims()`, `claimMismatch()`. |
| [binding_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/binding_test.go) | `Test` | 180 | Kiểm thử 4 ca: `TestBindClaimsKhongChanOan`, `TestBindClaimsSaiDungMotChieu`, `TestBindClaimsSoVaNgayTroi`, `TestCountNumbers`. |
| [kinds.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds.go) | `Code` | 209 | Kiểu: `NumberKind`, `AskedNumber`, `numberKinds`. Hàm: `numberAt()`, `TypedFidelity()`, `kind()`, `contradicted()`, `match()` (+7). |
| [kinds_calc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/kinds_calc.go) | `Code` | 351 | Kiểu: `calcTerm`, `calcQty`. Hàm: `hasWord()`, `betweenDigits()`, `before()`, `after()`, `columnHeader()` (+10). |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge.go) | `Code` | 299 | Hàm: `Dimensions()`, `ForbidUnitWords()`, `foldLookalikes()`, `isGap()`, `unitAfter()` (+15). |
| [knowledge_dang_viet_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_dang_viet_test.go) | `Test` | 115 | Kiểm thử 4 ca: `TestLuongTaiLieuDangVietLaBiChanOCaHaiLop`, `TestLuongTaiLieuDangVietCuVanBiChan`, `TestLuongTaiLieuSoKhongPhaiLuongVanQua`, `TestFidelityKyTuVoHinhKhongGhepSo`. |
| [knowledge_hoi_quy_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_hoi_quy_r_test.go) | `Test` | 104 | Kiểm thử 3 ca: `TestLuongTaiLieuBiTrangTriVaNhanDonViBiChanOLopDocLap`, `TestSkipDecorationVaNhanDonVi`, `TestForbidUnitWordsKhongPanicTrenChuoiNgauNhien`. |
| [knowledge_hoi_quy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_hoi_quy_test.go) | `Test` | 123 | Kiểm thử 3 ca: `TestLuongTaiLieuDangVietKhacBiChanOCaHaiLop`, `TestCauQuyTrinhHopLeKhongBiChanOan`, `TestCacDangDaChanTruocDoVanBiChanSauKhiSua`. |
| [knowledge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_test.go) | `Test` | 78 | Kiểm thử 4 ca: `TestDimensions`, `TestForbidDimensions`, `TestBound`, `TestForbidUnitWords`. |
| [knowledge_trang_tri_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/knowledge_trang_tri_test.go) | `Test` | 42 | Kiểm thử 1 ca: `TestTrangTriChiBoQuaKhiSoCoDangLuong`. |
| [merge_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/merge_fix_test.go) | `Test` | 15 | Kiểm thử 1 ca: `TestPhanTramTieuDeCotHayODauHang`. |
| [number_kinds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_kinds_test.go) | `Test` | 340 | Kiểm thử 3 ca: `TestLoaiSoCaDuong`, `TestLoaiSoCaAm`, `TestAskedNumbers`. |
| [number_phrases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/number_phrases_test.go) | `Test` | 69 | Kiểm thử 1 ca: `TestFidelityCumSoKhongNoiS9`. |
| [numeric.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric.go) | `Code` | 159 | Hàm: `Fidelity()`, `fidelity()`, `maskWhole()`, `isWordRune()`, `joinedBefore()` (+3). |
| [numeric_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/numeric_test.go) | `Test` | 68 | Kiểm thử 5 ca: `TestFidelityIgnoreKhongCatGiuaMotSo`, `TestFidelityIgnoreKhongLamSoLaThanhSoCoBangChung`, `TestFidelityIgnoreBoLanTronVen`, `TestFidelityIgnoreKhongCatDauAm` (+1). |
| [subject.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject.go) | `Code` | 74 | Hàm: `Subjects()`, `subjectsIn()`, `shareSubject()`, `quoted()`. |
| [subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/subject_test.go) | `Test` | 47 | Kiểm thử 1 ca: `TestSubjectsBangChanTri`. |
| [ty_le_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/ty_le_test.go) | `Test` | 20 | Kiểm thử 1 ca: `TestFidelityTyLeKhongPhaiSo`. |
| [typed_claims.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims.go) | `Code` | 183 | Kiểu: `word`. Hàm: `TypedClaims()`, `HasNumber()`, `AsksNumber()`, `hasNumber()`, `toneless()` (+1). |
| [typed_claims_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/reliability/validation/typed_claims_test.go) | `Test` | 220 | Kiểm thử 5 ca: `TestTypedClaimsCaDuong`, `TestTypedClaimsCaAm`, `TestTypedClaimsKyHieuThuatNguPack`, `TestTypedClaimsKienThucNgheKhongSo` (+1). |

### `observability/traces/` — 31 tệp
- **Thuộc:** `Phase 5 — CONTROL & PROOF (S10)` · **Trụ cột:** `CONTROL` — Ghi vết 11 bước S0→S10 và che bí mật/PII tự động (Sanitize).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [command_step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/command_step_test.go) | `Test` | 36 | Kiểm thử 2 ca: `TestValidStageLenh`, `TestRecordLenhValidate`. |
| [decision.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision.go) | `Code` | 160 | Kiểu: `Decision`, `Notes`, `Why`. Hàm: `Recorded()`, `Reason()`, `Reject()`, `WithholdQuoted()`, `Map()` (+5). |
| [decision_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/decision_test.go) | `Test` | 129 | Kiểm thử 4 ca: `TestDiffMoiChang`, `TestWhyCompactGopDongGiongNhauVaCatDanhSach`, `TestWhyWithholdQuotedChiThayChuCuaNguoiHoi`, `TestWhyCompactCatDongDai`. |
| [record.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record.go) | `Code` | 125 | Kiểu: `Record`, `Versions`, `FirstDiff`. Hàm: `NewRecord()`, `NewErrorRecord()`, `Validate()`, `Digest()`, `FirstDifferentStep()` (+1). |
| [record_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/record_test.go) | `Test` | 109 | Kiểm thử 3 ca: `TestFirstDifferentStep`, `TestFirstDifferentStepLuotLoi`, `TestDigest`. |
| [render.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render.go) | `Code` | 107 | Hàm: `FormatTable()`, `stepMarks()`, `orDash()`. |
| [render_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/render_test.go) | `Test` | 135 | Kiểm thử 5 ca: `TestFormatTableLuotThang`, `TestFormatTableBuocLech`, `TestFormatTablePhanQuyetHong`, `TestFormatTableLuotLoi` (+1). |
| [sanitize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize.go) | `Code` | 246 | Kiểu: `valueMask`, `span`. Hàm: `newValueMask()`, `sequentialSpans()`, `maskValues()`, `Sanitize()`, `SanitizeError()` (+2). |
| [sanitize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/sanitize_test.go) | `Test` | 504 | Kiểm thử 18 ca: `TestSanitizeCheBiMat`, `TestSanitizeKhongCheOan`, `TestSanitizeSuaChuoiHong`, `TestSanitizeError` (+14). |
| [step.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step.go) | `Code` | 452 | Kiểu: `EvidenceRef`, `Step`, `Turn`. Hàm: `notRecorded()`, `IsNotRecorded()`, `ValidStage()`, `SpanStage()`, `BuildSteps()` (+5). |
| [step_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/step_test.go) | `Test` | 315 | Kiểm thử 11 ca: `TestBuildStepsMuoiMotBuoc`, `TestBuildStepsThoiGian`, `TestBuildStepsChuaGhiKhongBia`, `TestBuildStepsXungDot` (+7). |
| [steps_real_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/steps_real_test.go) | `Test` | 395 | Kiểm thử 5 ca: `TestBuocTuLuotThat`, `TestSoHaiLuotThat`, `TestSoHaiLuotThatKiemTruotChiS9`, `TestBuocTuLuotThatKetThucSom` (+1). |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace.go) | `Code` | 71 | Kiểu: `Span`, `Trace`. Hàm: `New()`, `Do()`, `add()`, `Spans()`, `TotalMs()` (+1). |
| [trace_chat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_chat_test.go) | `Test` | 264 | Kiểm thử 8 ca: `TestVetDuChatCauNhieuMenhDe`, `TestVetDuChatXacNhanKhong`, `TestVetDuChatXacNhanDungTrenDuAn`, `TestVetDuChatTriThucHaiDoan` (+4). |
| [trace_completeness_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_completeness_test.go) | `Test` | 177 | Kiểm thử 7 ca: `TestVetDuKhongConODeTrongOCacBuocDaXuat`, `TestVetDuS2LuatSinhDoanVaChoMoHo`, `TestVetDuS3UngVienTruocSauLocPhamVi`, `TestVetDuS4YDinhDaXet` (+3). |
| [trace_early_exit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_early_exit_test.go) | `Test` | 104 | Kiểm thử 4 ca: `TestVetThoatSomRAGDoiLuongNghiepVu`, `TestVetThoatSomRAGTruyXuatRong`, `TestVetThoatSomHybrid`, `TestVetThoatSomKhongNuotLuotCoGoiModel`. |
| [trace_round2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round2_test.go) | `Test` | 150 | Kiểm thử 4 ca: `TestVetDuBiMatCoNhayKepKhongLot`, `TestVetDuMenhDeHoiDuocTrichNguyenVan`, `TestVetDuCanTrenKichThuocKhiCauDaiVaBiDanhNhieuUngVien`, `TestVetDuNguoiHoiKhongThayTenVaPhamViCuaUngVienNgoaiPhamVi`. |
| [trace_round3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round3_test.go) | `Test` | 300 | Kiểm thử 8 ca: `TestMoiChangPhuDuChangCuaWhy`, `TestVetDuGiaTriBiMatKhongLotOMoiViTri`, `TestVetDuBiMatKhongLotKhiCheoVaoMoiRanhGioiTu`, `TestVetDuConSoVaMocCuaNguoiHoiQuaQuote` (+4). |
| [trace_round4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_round4_test.go) | `Test` | 212 | Kiểm thử 3 ca: `TestVetDuBiMatNeoRanhGioiKhongLotSauKyTuGap`, `TestVetDuMenhDeHoiBiCheKhiBiMatNamSauKyTuGap`, `TestVetDuKyTuGapKhongKemBiMatKhongBiCheOan`. |
| [trace_row_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_row_lock_test.go) | `Test` | 281 | Kiểm thử 8 ca: `TestVetDuKhoaDongCongPhanQuyetTungChieu`, `TestVetDuKhoaDongLuongHoiGhiDeRoute`, `TestVetDuKhoaDongBacPhamViCauHoiNghiaSoLieu`, `TestVetDuKhoaDongHybrid` (+4). |
| [trace_s10_drift_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_drift_test.go) | `Test` | 30 | Kiểm thử 1 ca: `TestVetS10CauGiaoKhongChuaBanNhapThiLech`. |
| [trace_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s10_test.go) | `Test` | 111 | Kiểm thử 4 ca: `TestVetS10XuatDauVanTayCauGiaoRouteSoLieu`, `TestVetS10XuatDauVanTayCauGiaoRouteTriThuc`, `TestVetS10XuatDauVanTayCauGiaoMauCauVaHybrid`, `TestVetS10BanNhapBiLoaiThiCauGiaoLaMauThayThe`. |
| [trace_s6_json_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_json_test.go) | `Test` | 72 | Kiểm thử 2 ca: `TestVetS6ChuCuaLuotKhongTruyVanNguon`, `TestVetWhyVongJSONGiuS8VaS10`. |
| [trace_s6_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s6_rag_test.go) | `Test` | 47 | Kiểm thử 2 ca: `TestVetDuS6TriThuc`, `TestCheChuMoiChangCuaWhy`. |
| [trace_s8_decision_slot_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_decision_slot_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestVetS8OQuyetDinhKhopMauThat`. |
| [trace_s8_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_dropped_draft_test.go) | `Test` | 127 | Kiểm thử 4 ca: `TestVetS8BanNhapBiLoaiKhongInChuTriThuc`, `TestVetS8BanNhapBiLoaiKhongInChuSoLieu`, `TestVetS8BanNhapBiLoaiKhongInChuHybrid`, `TestVetS8BanNhapBiLoaiKhongInChuLuongTuTaiLieu`. |
| [trace_s8_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s8_test.go) | `Test` | 149 | Kiểm thử 6 ca: `TestVetS8XuatBanNhapRouteSoLieu`, `TestVetS8XuatBanNhapRouteMauCau`, `TestVetS8XuatBanNhapRouteTriThuc`, `TestVetS8XuatBanNhapHybrid` (+2). |
| [trace_s9_dropped_draft_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_s9_dropped_draft_test.go) | `Test` | 95 | Kiểm thử 4 ca: `TestVetS9BanNhapBiLoaiTriThuc`, `TestVetS9BanNhapBiLoaiRouteSoLieu`, `TestVetS9BanNhapBiLoaiHybrid`, `TestVetS9KhongBiLoaiThiKhongCoDong`. |
| [trace_subject_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_subject_test.go) | `Test` | 54 | Kiểm thử 2 ca: `TestDoiTuongLechS9KhongPhaiS6`, `TestDoiTuongHybridChiXetVeTriThuc`. |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_test.go) | `Test` | 52 | Kiểm thử 3 ca: `TestMeasureGhiChangVaKhongNuotLoi`, `TestUnaccountedPhoiKhoangTrong`, `TestMeasure2ChoGiaTriCoKhong`. |
| [trace_why_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/observability/traces/trace_why_test.go) | `Test` | 78 | Kiểm thử 3 ca: `TestVetDuChuMoiQuaBoLamSach`, `TestVetDuKhongDoiQuyetDinhVaTaiLap`, `TestVetDuBanGhiBenKhongGiuWhyHaiLan`. |

### `execution/commands/` — 33 tệp
- **Thuộc:** `Phase 6 — ACTION (C0→C7)` · **Trụ cột:** `ACTION` — Pipeline lệnh ghi tách SRP: pipeline.go (C0–C7), idempotency.go, executor.go, verify_audit.go, tools.go (O(1) + meta.DecodeStrict).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [a25_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a25_test.go) | `Test` | 52 | Kiểm thử 1 ca: `TestA25CauLenhVaoLuongHoiKhongNoiDaTaoPhieu`. |
| [a29_trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/a29_trace_test.go) | `Test` | 42 | Kiểm thử 1 ca: `TestA29CVetPermissionDeniedKhongTachKhongTonTaiVaNgoaiPhamVi`. |
| [audit_han_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/audit_han_test.go) | `Test` | 52 | Kiểm thử 1 ca: `TestAuditRiengKhongHuyTheoBenGoiVaCoHanRieng`. |
| [chenloi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/chenloi_test.go) | `Test` | 564 | Kiểm thử 14 ca: `TestChenLoiChinTenDiem`, `TestChenLoiReachDungMotLan`, `TestChenLoiF1BanTruocKhiMoGiaoDich`, `TestChenLoiLoiGoiBiChanTruocKhongLamMatLuotBan` (+10). |
| [command.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command.go) | `Code` | 167 | Kiểu: `Status`, `ReasonCode`, `Retry`, `Request`, `Operand` (+3). Hàm: `HTTPStatus()`, `FaultClass()`, `MarshalJSON()`, `withFields()`, `resultFor()` (+1). |
| [command_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/command_test.go) | `Test` | 88 | Kiểm thử 4 ca: `TestBangMaLyDo`, `TestDoneVaLopLoi`, `TestDetailKhongLoChiTietNoiBo`, `TestRequestChiCoBonTruong`. |
| [executor.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/executor.go) | `Code` | 141 | Hàm: `write()`, `reclassify()`, `conclude()`, `verify()`. |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/export_test.go) | `Test` | 17 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [fake_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/fake_test.go) | `Test` | 742 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [idempotency.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/idempotency.go) | `Code` | 206 | Hàm: `ledger()`, `consultLedger()`, `fingerprint()`, `rules()`, `duplicateResult()` (+3). |
| [k1v2_dauvao_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_dauvao_test.go) | `Test` | 409 | Kiểm thử 12 ca: `TestC4DocDanhMucDungMotLanChoMoiLoaiKhoa`, `TestC4TinhPhamViTrenCungAnhChupVoiLanDocDanhMuc`, `TestStepFaultMangNhanThatCuaThanhPhanHong`, `TestResultJSONChiInLopLoi` (+8). |
| [k1v2_doclai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_doclai_test.go) | `Test` | 269 | Kiểm thử 6 ca: `TestDocLaiPhieuMoiLechDungMotChoThiVerifyMismatch`, `TestDocLaiKhiPhatLaiLechDungMotChoThiVerifyMismatch`, `TestCungKhoaKhacChiSoLaKhoaDungLai`, `TestVanTayPhanBietTungTruongCuaNoiDung` (+2). |
| [k1v2_idem_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/k1v2_idem_test.go) | `Test` | 407 | Kiểm thử 10 ca: `TestR5ThayPhieuCuaBanSinhDoiThiPhatLai`, `TestR5ThayPhieuMoKhiKhoaVuaBiDungChoNoiDungKhacThiLaKhoaDungLai`, `TestR5KhongTraLaiDuocSoLenhThiStoreUnavailable`, `TestGuiLaiDongThoiKhongRaoMoiLuotDeuDone` (+6). |
| [pgticket.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket.go) | `Code` | 306 | Kiểu: `TxBeginner`, `PGStore`, `evidenceRow`. Hàm: `NewPGStore()`, `requireTenant()`, `read()`, `FindLedger()`, `FindOpenTicket()` (+11). |
| [pgticket_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_dev_test.go) | `Test` | 513 | Kiểm thử 20 ca: `TestPGA01GuiDoiTuanTu`, `TestPGA02GuiDoiDongThoiF7`, `TestPGA02bDuaKhacNoiDungF7`, `TestPGA03CungKhoaKhacNoiDung` (+16). |
| [pgticket_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_env_test.go) | `Test` | 327 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [pgticket_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_test.go) | `Test` | 991 | Kiểm thử 18 ca: `TestPGTicketDocLaiDungTungTruong`, `TestPGTicketDocLaiSoAmVaTruongRong`, `TestPGTicketDocLaiChiLayDungKhoa`, `TestPGTicketTimSoLenhVaPhieuMo` (+14). |
| [pgticket_u1_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pgticket_u1_test.go) | `Test` | 688 | Kiểm thử 1 ca: `TestU1RanhGioiCommit`. |
| [pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline.go) | `Code` | 316 | Kiểu: `run`. Hàm: `New()`, `Run()`, `recovered()`, `panicked()`, `Malformed()` (+10). |
| [pipeline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/pipeline_test.go) | `Test` | 860 | Kiểm thử 33 ca: `TestA01GuiDoiTuanTu`, `TestA02GuiDoiDongThoiF7`, `TestA02bDuaKhacNoiDungF7`, `TestA03CungKhoaKhacNoiDung` (+29). |
| [q11_mot_vai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/q11_mot_vai_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestQ11QuyenVaPhamViCungMotVai`. |
| [ranh_gioi_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/ranh_gioi_test.go) | `Test` | 71 | Kiểm thử 1 ca: `TestRanhGioiImport`. |
| [runner_dev_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_dev_test.go) | `Test` | 43 | Kiểm thử 2 ca: `TestCaPhatTrienBoNho`, `TestCaPhatTrienPG`. |
| [runner_holdout_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_holdout_test.go) | `Test` | 83 | Kiểm thử 1 ca: `TestBoChayGiuLai`. |
| [runner_selftest_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_selftest_test.go) | `Test` | 415 | Kiểm thử 12 ca: `TestBoChayCaHopLeKhongCoLoiHinhDang`, `TestBoChayCaSaiHinhDangLaDo`, `TestBoChayRepeatMoTheoThuTuKhai`, `TestBoChayCaDoKhiKyVongSai` (+8). |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/runner_test.go) | `Test` | 1564 | Kiểm thử 1 ca: `TestMain`. |
| [tools.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools.go) | `Code` | 139 | Kiểu: `Tool`, `toolsFile`, `Tools`. Hàm: `Get()`, `Names()`, `LoadTools()`, `problems()`, `minAbsDiffProblem()`. |
| [tools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/tools_test.go) | `Test` | 139 | Kiểm thử 4 ca: `TestLoadToolsPackGiaHopLe`, `TestLoadToolsLuatNap`, `TestLoadToolsThieuTep`, `TestLoadToolsMacDinh`. |
| [trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace.go) | `Code` | 64 | Hàm: `NewRecord()`, `outcomeText()`, `answerText()`. |
| [trace_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_test.go) | `Test` | 260 | Kiểm thử 4 ca: `TestNewRecordLuotDone`, `TestNewRecordMoiKetCuc`, `TestNewRecordKhongLoPhanBietMayVaGiaTri`, `TestNewRecordLoiHaTangCoNhanVaThongDiepDaLamSach`. |
| [trace_unknown_field_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/trace_unknown_field_test.go) | `Test` | 39 | Kiểm thử 1 ca: `TestVetC0KhongGhiTenTruongLa`. |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/types.go) | `Code` | 183 | Kiểu: `Step`, `Outcome`, `Caller`, `EvidenceSnap`, `TicketRecord` (+9). |
| [verify_audit.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/verify_audit.go) | `Code` | 212 | Hàm: `doneResult()`, `verifyFresh()`, `verifyReplay()`, `executedMatches()`, `replayedExecutedMatches()` (+13). |

### `execution/commands/testdata/chay/` — 5 tệp
- **Thuộc:** `Phase 6 — ACTION (C0→C7)` · **Trụ cột:** `ACTION` — Thư mục con thuộc `execution/commands` — Pipeline lệnh ghi tách SRP: pipeline.go (C0–C7), idempotency.go, executor.go, verify_audit.go, tools.go (O(1) + meta.DecodeStrict).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [ca-phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/ca-phat-trien.yaml) | `Config-YAML` | 619 | YAML: `suite`, `cases`. |
| [policy-them.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/policy-them.yaml) | `Config-YAML` | 4 | YAML: `roles`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/policy.yaml) | `Config-YAML` | 8 | YAML: `roles`. |
| [the-gioi-phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/the-gioi-phat-trien.yaml) | `Config-YAML` | 81 | YAML: `reference_date`, `tenants`, `records`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/chay/tools.yaml) | `Config-YAML` | 7 | YAML: `tools`. |

### `execution/commands/testdata/pack/` — 3 tệp
- **Thuộc:** `Phase 6 — ACTION (C0→C7)` · **Trụ cột:** `ACTION` — Thư mục con thuộc `execution/commands` — Pipeline lệnh ghi tách SRP: pipeline.go (C0–C7), idempotency.go, executor.go, verify_audit.go, tools.go (O(1) + meta.DecodeStrict).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/metrics.yaml) | `Config-YAML` | 18 | YAML: `metrics`, `derived`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/policy.yaml) | `Config-YAML` | 4 | YAML: `roles`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/commands/testdata/pack/tools.yaml) | `Config-YAML` | 7 | YAML: `tools`. |

### `execution/reports/` — 21 tệp
- **Thuộc:** `Phase 6 — ACTION` · **Trụ cột:** `ACTION` — Thu nhận và đối soát báo cáo định kỳ TR1–TR3.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [buoc2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/buoc2_test.go) | `Test` | 342 | Kiểm thử 14 ca: `TestMaLyDo_DanhSachDongKhopBang34`, `TestLC07_DauVaoKhongCoTruongTenant`, `TestBB8_KhongTenantTrongNguCanh_TuChoiKhongChamDuLieu`, `TestLC01_LoHonHop_SoDonViVaoBangSoDongSoBangTongKetCuc` (+10). |
| [decide.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/decide.go) | `Code` | 374 | Kiểu: `refusal`, `auditedErr`. Hàm: `Error()`, `Unwrap()`, `refuseWith()`, `Unwrap()`, `keepAudit()` (+15). |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/doc.go) | `Code` | 1 | Khai báo hằng số/nhúng tài nguyên. |
| [engine.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine.go) | `Code` | 220 | Kiểu: `versionRow`, `txn`, `slotKey`, `lockRef`, `relockError` (+2). Hàm: `slotOf()`, `slotOfItem()`, `slotLockKey()`, `recordLockKey()`, `lockKeyOf()` (+8). |
| [engine_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/engine_ops.go) | `Code` | 348 | Hàm: `get()`, `slotRecs()`, `touch()`, `commit()`, `sortedSlots()` (+16). |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/helpers_test.go) | `Test` | 175 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [lc_map_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/lc_map_test.go) | `Test` | 80 | Kiểm thử 1 ca: `TestLCMap_MoiLopCaCuaDonViCoItNhatMotTest`. |
| [memory.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/memory.go) | `Code` | 240 | Kiểu: `Memory`, `memTenant`, `memTx`. Hàm: `NewMemory()`, `tenantData()`, `run()`, `read()`, `Deliver()` (+20). |
| [normalize.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize.go) | `Code` | 46 | Hàm: `NormalizeText()`, `hexSum()`, `contentHashOf()`, `fingerprintOf()`, `MakeUnitKey()`. |
| [normalize_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/normalize_test.go) | `Test` | 116 | Kiểm thử 3 ca: `TestChuanHoaChu_5_2`, `TestMakeUnitKey_2_4`, `TestVanTay_TR2_TruongThamGia`. |
| [pg.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg.go) | `Code` | 451 | Kiểu: `TxBeginner`, `PG`, `pgTx`. Hàm: `NewPG()`, `classifyPG()`, `run()`, `read()`, `Deliver()` (+24). |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/pg_test.go) | `Test` | 532 | Kiểm thử 8 ca: `TestPGLuocDo_RLSVaQuyenChiThem`, `TestPGMigration_ChayLaiHoiTuVeTrangThaiDich`, `TestPGRLS_HaiTenantKhongRoVaQuyenChiThem`, `TestPGRangBuoc_LuocDoChanBanGhiSai` (+4). |
| [store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/store.go) | `Code` | 151 | Kiểu: `StaleDecisionError`, `Options`, `Command`, `Receipt`, `Store`. Hàm: `inputErr()`, `Error()`, `Is()`, `keepAudit()`, `window()` (+6). |
| [tr12.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12.go) | `Code` | 76 | Kiểu: `dupHit`. Hàm: `hasContent()`, `tr12()`, `idConflict()`. |
| [tr12_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr12_test.go) | `Test` | 293 | Kiểm thử 11 ca: `TestLC21_TR1_CungKhoaCungNoiDung_Duplicate`, `TestLC22_TR2_KhacMaTinCungNoiDungGioNguoiGui_Duplicate`, `TestLC23_NapLaiNguyenLo_MoiDonViDuplicate_TrangThaiCuoiGiongHet`, `TestLC01_LoCoDonViGiaoTrung_BaoToanKeCaDuplicate` (+7). |
| [tr3.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3.go) | `Code` | 193 | Hàm: `settle()`, `settleSlot()`, `keptOf()`, `keptCounts()`, `returnToHeld()` (+4). |
| [tr3_exhaust_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_exhaust_test.go) | `Test` | 171 | Kiểm thử 1 ca: `TestR601_DuyetHetKhongGianBaBan`. |
| [tr3_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_lock_test.go) | `Test` | 341 | Kiểm thử 6 ca: `TestKhoaTuanTu_MoiLanDocNhomCoKhoaTruoc_KhoaTangDan`, `TestKhoaTuanTu_SuaTinDoiOSangOCoKhoaNhoHon_ChayLaiVanDung`, `TestLC74_HaiTienTrinhDongThoi_DungMotBanAcceptedMotBanHeld`, `TestDB26_DiemDungGiuaDocNhomVaGhi_KhoaChanDua` (+2). |
| [tr3_prop_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_prop_test.go) | `Test` | 587 | Kiểm thử 5 ca: `TestR601_PhepKiemTinhChat_SauMoiSuKien_BoSinhNgauNhien`, `TestR601_BoSinhCoChamDuongRoiNhom`, `TestBoSinh_TatDinh_CungHatGiongCungKetQua`, `TestSettle_LaDiemBatDong` (+1). |
| [tr3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/tr3_test.go) | `Test` | 1012 | Kiểm thử 36 ca: `TestLC24_GuiLaiSauVaiPhut_CungNguoiCungChu_BanSauHeldPossibleDuplicate`, `TestLC25_NguoiKhacBaoCungTrongW_BanGuiSauHeld_BienW`, `TestLC26_KhongGopOan_HaiTinKhacNhomHoacXaHonW_CaHaiAccepted`, `TestLC27_HaiLanCapThat_KeepBothVaMarkDuplicate` (+32). |
| [types.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/execution/reports/types.go) | `Code` | 362 | Kiểu: `Outcome`, `Disposition`, `Kind`, `Reason`, `Decision` (+8). Hàm: `Outcome()`, `AllReasons()`, `ReasonsOf()`, `clone()`, `reviewedWith()` (+4). |

### `platform/pgstore/` — 32 tệp
- **Thuộc:** `Phase 6 — PLATFORM` · **Trụ cột:** `PLATFORM` — Lưu trữ PostgreSQL 16 với RLS, migration checksum, kho xác thực eais_auth_* và vết.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [auth_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store.go) | `Code` | 279 | Hàm: `TablePrefix()`, `SetTablePrefix()`, `validTablePrefix()`, `authUsersTable()`, `authSessionsTable()` (+7). |
| [auth_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/auth_store_test.go) | `Test` | 137 | Kiểm thử 2 ca: `TestPGAuthStoreFullSSOLifecycle`, `TestTablePrefixValidation`. |
| [don_vector_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/don_vector_test.go) | `Test` | 108 | Kiểm thử 2 ca: `TestDonVectorKhongGianCu`, `TestDonVectorVaiVuotRLSChiTenantMinh`. |
| [env.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env.go) | `Code` | 16 | Hàm: `EnvDSN()`, `env()`. |
| [env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/env_test.go) | `Test` | 28 | Kiểm thử 1 ca: `TestEnvDSNTienToTuongThich`. |
| [export_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/export_test.go) | `Test` | 3 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [ghi_chu_ready_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ghi_chu_ready_test.go) | `Test` | 41 | Kiểm thử 1 ca: `TestMigration0011ReadyNeuCotThieu`. |
| [ingest_ledger_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ingest_ledger_test.go) | `Test` | 472 | Kiểm thử 10 ca: `TestLoadRecordsGhiVaDocLai`, `TestLoadRecordsChuaNapVaNapKhongPhienBan`, `TestLoadWithVersionTuChoiPhienBanSai`, `TestLoadRecordsCungGiaoDichVoiDuLieu` (+6). |
| [knowledge_sql.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql.go) | `Code` | 167 | Hàm: `KnowledgeSQL()`, `pgCode()`, `textCol()`, `listCol()`, `sqlDest()`. |
| [knowledge_sql_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/knowledge_sql_test.go) | `Test` | 98 | Kiểm thử 1 ca: `TestNguonTriThucPostgres`. |
| [load.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load.go) | `Code` | 185 | Kiểu: `LoadInfo`, `LoadRecord`. Hàm: `loadLockKey()`, `Load()`, `LoadWithVersion()`, `LoadDocuments()`, `checkLoadInfo()` (+4). |
| [load_lock_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/load_lock_test.go) | `Test` | 16 | Kiểm thử 1 ca: `TestLoadLockKey`. |
| [migrate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate.go) | `Code` | 115 | Hàm: `Migrate()`, `checksum()`. |
| [migrate_checksum_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_checksum_test.go) | `Test` | 13 | Kiểm thử 1 ca: `TestChecksumMigrationBoQuaCRLF`. |
| [migrate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/migrate_test.go) | `Test` | 238 | Kiểm thử 3 ca: `TestMigrateDongThoiTrenDBTrong`, `TestMigrateDanhTinhBangChecksum`, `TestMigration0010TenantKhongRong`. |
| [nhung_ban_nhap_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/nhung_ban_nhap_test.go) | `Test` | 65 | Kiểm thử 1 ca: `TestNhungKhongGuiBanNhapPG`. |
| [nhung_tung_phan_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/nhung_tung_phan_test.go) | `Test` | 67 | Kiểm thử 1 ca: `TestNhungGhiTungPhanPG`. |
| [pgerr.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr.go) | `Code` | 43 | Hàm: `classifyPGError()`, `SQLState()`. |
| [pgerr_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgerr_test.go) | `Test` | 124 | Kiểm thử 2 ca: `TestPhanLoaiLoiPG`, `TestLoiPGThatQuaInTenant`. |
| [pgstore.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore.go) | `Code` | 254 | Kiểu: `Store`, `knowledgeEntry`. Hàm: `Open()`, `Close()`, `tenantOf()`, `inTenant()`, `Setting()` (+5). |
| [pgstore_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/pgstore_test.go) | `Test` | 380 | Kiểm thử 7 ca: `TestGUCLayTuNguCanh`, `TestOpenTuChoiVaiVuotRLS`, `TestRLSCanaryB`, `TestMigration0002DinhDanhEAIS` (+3). |
| [ready.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready.go) | `Code` | 116 | Hàm: `Ping()`, `Ready()`. |
| [ready_phieu_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_phieu_test.go) | `Test` | 112 | Kiểm thử 1 ca: `TestReadyBaBangPhieu`. |
| [ready_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/ready_test.go) | `Test` | 117 | Kiểm thử 3 ca: `TestReadyKhoSanSang`, `TestReadyDongKhiRLSTat`, `TestReadyPoolDong`. |
| [tai_lieu_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tai_lieu_test.go) | `Test` | 169 | Kiểm thử 4 ca: `TestTaiLieuPhienBanNapPG`, `TestMigration0007NangCapVaReady`, `TestChiMucGiuSanKhongCu`, `TestNapTaiLieuGiuFact`. |
| [tenanttx.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx.go) | `Code` | 24 | Hàm: `BeginTenantTx()`. |
| [tenanttx_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/tenanttx_test.go) | `Test` | 154 | Kiểm thử 4 ca: `TestBeginTenantTxDatGUCVaKhongRoSangGiaoDichSau`, `TestBeginTenantTxTuChoiKhiThieuTenant`, `TestBeginTenantTxLoiCommitKhongBiGomVaoInfra`, `TestBeginTenantTxLoiMoGiaoDichCoNhanHaTang`. |
| [trace_store.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store.go) | `Code` | 265 | Kiểu: `QuarantineRecord`, `UsageRecord`. Hàm: `stable()`, `SaveDecision()`, `Decision()`, `SaveQuarantine()`, `Quarantine()` (+2). |
| [trace_store_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/trace_store_test.go) | `Test` | 872 | Kiểm thử 15 ca: `TestVetChoPhep`, `TestVetTuChoiTenantKhac`, `TestVetDoiChungVaiVuotRLSThayDuLieuChe`, `TestVetKhoiDongLai` (+11). |
| [vector.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector.go) | `Code` | 125 | Hàm: `EmbedKnowledge()`, `PruneVectorSpaces()`, `loadVectors()`. |
| [vector_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/vector_test.go) | `Test` | 193 | Kiểm thử 1 ca: `TestVectorTriThucPG`. |
| [xoa_theo_tenant_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/platform/pgstore/xoa_theo_tenant_test.go) | `Test` | 127 | Kiểm thử 2 ca: `TestXoaChiDongCuaTenantKhiVuotRLS`, `TestNhungChiXoaVectorCuaTenantKhiVuotRLS`. |

### `db/` — 1 tệp
- **Thuộc:** `Phase 6 — PLATFORM` · **Trụ cột:** `PLATFORM` — Nhúng SQL migrations (go:embed).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [migrations.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations.go) | `Code` | 6 | Khai báo hằng số/nhúng tài nguyên. |

### `db/migrations/` — 12 tệp
- **Thuộc:** `Phase 6 — PLATFORM` · **Trụ cột:** `PLATFORM` — Schema SQL và chính sách RLS PostgreSQL.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [0001_win.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0001_win.sql) | `SQL` | 77 | Bảng: `entities`, `entity_aliases`, `facts`, `documents`. RLS: `tenant_isolation`. |
| [0002_dinh_danh_eais.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0002_dinh_danh_eais.sql) | `SQL` | 29 | SQL migration PostgreSQL. |
| [0003_kho_vet_ben.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0003_kho_vet_ben.sql) | `SQL` | 89 | Bảng: `decision_records`, `quarantine_records`, `usage_records`. RLS: `tenant_isolation`. |
| [0004_phieu_chenh_lech.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0004_phieu_chenh_lech.sql) | `SQL` | 115 | Bảng: `discrepancy_tickets`, `commands`, `audit_log`. RLS: `tenant_isolation`. |
| [0005_audit_va_tenant.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0005_audit_va_tenant.sql) | `SQL` | 33 | SQL migration PostgreSQL. |
| [0006_so_nap_du_lieu.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0006_so_nap_du_lieu.sql) | `SQL` | 39 | Bảng: `load_records`. RLS: `tenant_isolation`. |
| [0007_tai_lieu_phien_ban.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0007_tai_lieu_phien_ban.sql) | `SQL` | 18 | SQL migration PostgreSQL. |
| [0008_vector_tai_lieu.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0008_vector_tai_lieu.sql) | `SQL` | 21 | Bảng: `document_vectors`. RLS: `tenant_isolation`. |
| [0009_kho_bao_cao_ngay.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0009_kho_bao_cao_ngay.sql) | `SQL` | 159 | Bảng: `report_records`, `report_versions`, `report_history`, `delivery_ledger`. RLS: `tenant_isolation`. |
| [0010_tenant_khong_rong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0010_tenant_khong_rong.sql) | `SQL` | 26 | SQL migration PostgreSQL. |
| [0011_ghi_chu_suy_luan.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0011_ghi_chu_suy_luan.sql) | `SQL` | 7 | SQL migration PostgreSQL. |
| [0012_auth_sso_sessions.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/db/migrations/0012_auth_sso_sessions.sql) | `SQL` | 40 | Bảng: `eais_auth_users`, `eais_auth_sessions`. |

### `cmd/eais/` — 39 tệp
- **Thuộc:** `Phase 6 — PLATFORM` · **Trụ cột:** `PLATFORM` — CLI và HTTP Server tách handler theo miền (SSO, Query, Ops).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [answer_mode_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/answer_mode_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestAnswerFallbackGiuBanNhapCoKieu`. |
| [app.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app.go) | `Code` | 268 | Kiểu: `store`, `loadLedger`, `config`, `app`. Hàm: `ledgerOf()`, `newApp()`, `enableHybrid()`, `hybridThresholds()`, `embed()` (+1). |
| [app_wiring.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/app_wiring.go) | `Code` | 373 | Kiểu: `ingestReport`, `meteredModel`, `usageKey`, `usageAcc`, `answerFallback` (+1). Hàm: `commandStoreOf()`, `tenantID()`, `tenantDir()`, `setAsk()`, `dataVersionNow()` (+16). |
| [auth.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/auth.go) | `Code` | 132 | Kiểu: `worldFile`. Hàm: `loadWorld()`, `devPrincipals()`, `fullAccess()`, `checkListenAddr()`, `loopbackHost()`. |
| [ci_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/ci_test.go) | `Test` | 324 | Kiểm thử 5 ca: `TestKiemSkipScript`, `TestWorkflowCI`, `TestCIBuocGoTestDoKhiGoTestHong`, `TestCIMoiBuocCongDoKhiCongHong` (+1). |
| [cli_gaps.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_gaps.go) | `Code` | 154 | Kiểu: `gapRow`. Hàm: `cmdGaps()`, `readGaps()`, `gapReport()`. |
| [cli_trace.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/cli_trace.go) | `Code` | 164 | Hàm: `traceOpen()`, `cmdTrace()`, `cmdTraceDiff()`, `isCommandRecord()`, `diffReport()` (+3). |
| [command_http_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_http_test.go) | `Test` | 669 | Kiểm thử 15 ca: `TestLenhHTTPChuaXacThuc`, `TestLenhHTTPDinhTuyen`, `TestLenhHTTPKhongKhoPhieuThiKhongCoRoute`, `TestLenhHTTPThanSai` (+11). |
| [command_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/command_pack_test.go) | `Test` | 175 | Kiểm thử 5 ca: `TestPackThatCoToolLenh`, `TestToolsYamlGhiNguongChiLaDemo`, `TestNewAppCauHinhLenhHongKhongKhoiDong`, `TestNewAppKhongCoToolLenhThiCanhBao` (+1). |
| [data_version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/data_version_test.go) | `Test` | 327 | Kiểm thử 11 ca: `TestDataVersionDirChangedAfterIngest`, `TestDataVersionServeOnWrongDir`, `TestDataVersionCLIIngestWhileServing`, `TestDataVersionNeverLoaded` (+7). |
| [docs_only_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/docs_only_pack_test.go) | `Test` | 130 | Kiểm thử 4 ca: `TestPackChiTaiLieu`, `TestPackChiTaiLieuSourcesHong`, `TestPackChiTaiLieuKhongTaiLieuThiKhongNap`, `TestPackChiTaiLieuQuaPG`. |
| [dryrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/dryrun_test.go) | `Test` | 947 | Kiểm thử 19 ca: `TestChayThuTuChoiContainerDangChay`, `TestChayThuTuChoiCongBan`, `TestChayThuTuChoiCungTenContainerChiDoiCong`, `TestChayThuReusePGChiNhanDungMot` (+15). |
| [e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/e2e_test.go) | `Test` | 301 | Kiểm thử 4 ca: `TestVetBenQuaKhoiDongLai`, `TestCLITrenPG`, `TestServeDevChayThat`, `TestKhoChuaMigrateTuChoiKhoiDong`. |
| [evidence_log_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_log_test.go) | `Test` | 68 | Kiểm thử 1 ca: `TestBangChungLog`. |
| [evidence_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/evidence_test.go) | `Test` | 102 | Kiểm thử 1 ca: `TestBangChungHTTP`. |
| [handlers_ops.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_ops.go) | `Code` | 207 | Kiểu: `traceResponse`, `usageJSON`. Hàm: `command()`, `persistTrace()`, `decodeCommand()`, `clipRunes()`, `fullAccess()` (+3). |
| [handlers_query.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_query.go) | `Code` | 241 | Hàm: `healthz()`, `ask()`, `evidence()`, `evidenceLog()`, `handle()` (+7). |
| [handlers_sso.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/handlers_sso.go) | `Code` | 106 | Hàm: `ssoLogin()`, `ssoDelegate()`, `ssoLogout()`, `ssoUserInfo()`, `decodeJSONBody()` (+5). |
| [helpers_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/helpers_test.go) | `Test` | 563 | Kiểm thử 1 ca: `TestMain`. |
| [hybrid_retrieval_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/hybrid_retrieval_test.go) | `Test` | 284 | Kiểm thử 6 ca: `TestTruyHoiLaiBatTheoPack`, `TestTruyHoiLaiNhungLoiThiNapBaoLoi`, `TestTruyHoiLaiNhungLucKhoiDong`, `TestTruyHoiLaiServeNhungLoiKhongNghe` (+2). |
| [lo_hong_kho_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/lo_hong_kho_test.go) | `Test` | 97 | Kiểm thử 1 ca: `TestLoHongKho`. |
| [log_than_sai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/log_than_sai_test.go) | `Test` | 34 | Kiểm thử 1 ca: `TestLogThanSaiKhongGhiChuCuaBenGoi`. |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/main.go) | `Code` | 273 | Hàm: `main()`, `run()`, `runCtx()`, `newFlags()`, `openStore()` (+5). |
| [nap_ban_bi_giu_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/nap_ban_bi_giu_test.go) | `Test` | 97 | Kiểm thử 2 ca: `TestIngestBaoBanBiGiu`, `TestNapLaiKhongHaBanDaCongBo`. |
| [nap_thieu_tep_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/nap_thieu_tep_test.go) | `Test` | 38 | Kiểm thử 1 ca: `TestNapThieuTepNguonKhongXoaDuLieuCu`. |
| [nap_tom_tat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/nap_tom_tat_test.go) | `Test` | 36 | Kiểm thử 2 ca: `TestNapLaiQuaHTTPLogSoBanBiGiu`, `TestCLIIngestInSoBanBiGiu`. |
| [pack_thresholds_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/pack_thresholds_test.go) | `Test` | 116 | Kiểm thử 4 ca: `TestNguongPackLechModelKhongKhoiDong`, `TestNguongPackGiaTri`, `TestNguongPackNoiVaoChiMuc`, `TestEvidenceLogCoSan`. |
| [rag_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/rag_e2e_test.go) | `Test` | 131 | Kiểm thử 1 ca: `TestRAGTronUngDung`. |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/s4_fallback_test.go) | `Test` | 81 | Kiểm thử 1 ca: `TestDuPhongS4TheoPack`. |
| [server.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server.go) | `Code` | 171 | Kiểu: `counters`, `server`, `errBody`, `evidenceRequest`, `askRequest` (+1). Hàm: `newServer()`, `withSSO()`, `handler()`, `WriteHeader()`, `Write()` (+4). |
| [server_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/server_test.go) | `Test` | 775 | Kiểm thử 12 ca: `TestServer`, `TestHealthzKhoHong`, `TestPanicVanCoVet`, `TestLuuVetThatBaiDongMacDinh` (+8). |
| [sinh_cau_model_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/sinh_cau_model_test.go) | `Test` | 375 | Kiểm thử 9 ca: `TestSinhCauModelBatTheoPack`, `TestSinhCauModelLoiThiTrich`, `TestSinhCauModelTuChoiGiuNguyen`, `TestSinhCauModelHybridKhongGoiModel` (+5). |
| [sso_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/sso_e2e_test.go) | `Test` | 195 | Kiểm thử 1 ca: `TestSSOLoginThinJWTAndFullAPIFlow`. |
| [trace_cli_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_cli_test.go) | `Test` | 36 | Kiểm thử 1 ca: `TestTraceDiffLuotLenhTuChoiRoRang`. |
| [trace_secrets_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/trace_secrets_test.go) | `Test` | 240 | Kiểm thử 3 ca: `TestServerVetKhongLoBiMatTrongCauNhieuMenhDe`, `TestServerVetKhongLoGiaTriBiMatDangSo`, `TestServerVetKhongLoBiMatNeoSauKyTuGap`. |
| [unit_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/unit_test.go) | `Test` | 475 | Kiểm thử 12 ca: `TestBearerToken`, `TestCheckListenAddr`, `TestLoopbackHost`, `TestDevPrincipalsTuWorld` (+8). |
| [version.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version.go) | `Code` | 72 | Hàm: `pickCodeVersion()`, `selfSHA256()`, `buildRevision()`. |
| [version_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/version_test.go) | `Test` | 167 | Kiểm thử 5 ca: `TestPickCodeVersion`, `TestSelfSHA256`, `TestBuildRevisionThat`, `TestPhienBanMaKhongBiLamSachChe` (+1). |
| [viet_lai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/eais/viet_lai_test.go) | `Test` | 95 | Kiểm thử 2 ca: `TestVietLaiBatTheoMoiTruong`, `TestVietLaiQuaApp`. |

### `cmd/chatbridge/` — 21 tệp
- **Thuộc:** `Phase 6 — PLATFORM (Adapter)` · **Trụ cột:** `PLATFORM` — Adapter chat ngoài tách SRP: bridge.go, inbound_handler.go, media_pipeline.go, delivery.go, knowledge.go, context.go, files.go.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [answer.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/answer.go) | `Code` | 416 | Kiểu: `chatMessage`, `chatRequest`, `modelCall`, `imageMessage`, `contentPart` (+6). Hàm: `defuse()`, `labeled()`, `ask()`, `askAs()`, `history()` (+13). |
| [bot_mention_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bot_mention_test.go) | `Test` | 163 | Kiểm thử 6 ca: `TestGoiBotBoTruocKhiHoiEAIS`, `TestGoiBotChiLoiGoiKhongHoiAi`, `TestGoiBotBoTruocKhiHoiModel`, `TestGoiBotCheDoEAIS` (+2). |
| [bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge.go) | `Code` | 247 | Kiểu: `answerer`, `fixedAnswer`, `bridge`. Hàm: `ask()`, `delivered()`, `newBridge()`, `answererFor()`, `textAnswererFor()` (+4). |
| [bridge_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/bridge_test.go) | `Test` | 1463 | Kiểm thử 51 ca: `TestLLMTraLoiVaNhoLichSu`, `TestLLMMaxTokensTuyChon`, `TestLLMThuLaiTheoRetryAfter`, `TestLLMRetryAfterQuaDaiThiBaoBan` (+47). |
| [context.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/context.go) | `Code` | 201 | Kiểu: `roomStore`, `roomMsg`, `pgRoom`. Hàm: `openChatDB()`, `enrich()`, `history()`, `files()`, `historyMessages()`. |
| [contract.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/contract.go) | `Code` | 487 | Kiểu: `inbound`, `attachment`, `callbackBody`. Hàm: `imageURLs()`, `decodeInbound()`, `parseAttachments()`, `decodeAttachment()`, `validate()` (+15). |
| [delivery.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/delivery.go) | `Code` | 168 | Hàm: `deliver()`, `callback()`, `drain()`, `post()`, `netErr()` (+3). |
| [fetch.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/fetch.go) | `Code` | 173 | Kiểu: `imageFetcher`. Hàm: `newImageFetcher()`, `publicIP()`, `hostOK()`, `fetch()`, `get()` (+2). |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files.go) | `Code` | 410 | Kiểu: `fileFetcher`. Hàm: `newFileFetcher()`, `urlOK()`, `get()`, `extractText()`, `extractPlain()` (+9). |
| [files_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/files_test.go) | `Test` | 351 | Kiểm thử 9 ca: `TestRutAnhTrongDocx`, `TestRutChuTep`, `TestTaiTepChuyenHuong`, `TestTepCuaSoThoiGian` (+5). |
| [image_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/image_test.go) | `Test` | 891 | Kiểm thử 21 ca: `TestAnhGiaiMa`, `TestAnhIPCongKhai`, `TestAnhTai`, `TestAnhChanIPSauPhanGiai` (+17). |
| [inbound_handler.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/inbound_handler.go) | `Code` | 157 | Kiểu: `admitResult`. Hàm: `handler()`, `webhook()`, `accept()`, `authorized()`, `callbackAllowed()` (+2). |
| [knowledge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge.go) | `Code` | 219 | Kiểu: `khoEvidence`, `khoResult`. Hàm: `codesIn()`, `normQuery()`, `khoQueries()`, `contains()`, `khoFetch()` (+2). |
| [knowledge_history_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/knowledge_history_test.go) | `Test` | 131 | Kiểm thử 4 ca: `TestLichSuKhoCoLuotEAIS`, `TestLichSuKhoBoDungChungKhongGhi`, `TestLichSuKhoBangChanTri`, `TestLichSuKhoLuotQuaTranKhongXoaLichSu`. |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/main.go) | `Code` | 352 | Kiểu: `config`. Hàm: `loadConfig()`, `endpoint()`, `main()`, `serve()`. |
| [media_pipeline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/media_pipeline.go) | `Code` | 297 | Kiểu: `imageAnswerer`. Hàm: `ask()`, `roomFiles()`, `imageCodes()`, `delivered()`. |
| [number_check.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/number_check.go) | `Code` | 68 | Hàm: `numForms()`, `unverifiedNumbers()`, `unverifiedNote()`. |
| [question_split.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/question_split.go) | `Code` | 298 | Kiểu: `examQ`. Hàm: `examQuestions()`, `wantsAnswers()`, `refersBack()`, `backRefMatch()`, `perQuestion()` (+7). |
| [rewrite_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/rewrite_test.go) | `Test` | 389 | Kiểm thử 11 ca: `TestCauLaiBangChanTri`, `TestCauLaiEAISLoiKhongGoiModel`, `TestCauLaiModelLoiGuiCauEAIS`, `TestCauLaiNhanOTinDau` (+7). |
| [tier_fix_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/tier_fix_test.go) | `Test` | 940 | Kiểm thử 24 ca: `TestKhoChiaDeu`, `TestKhoK`, `TestCauHinhSuaTier`, `TestLoiDanChuyenGiaVaEffort` (+20). |
| [turn.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/cmd/chatbridge/turn.go) | `Code` | 155 | Kiểu: `turnLog`, `turnFile`, `givenLog`, `khoLog`, `histLog` (+2). Hàm: `newTurn()`, `withTurn()`, `turnOf()`, `do()`, `stage()` (+2). |

### `.agents/skills/khuon-bai-toan/` — 1 tệp
- **Thuộc:** `Other` · **Trụ cột:** `OTHER` — Thư mục phụ trợ.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [SKILL.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.agents/skills/khuon-bai-toan/SKILL.md) | `Docs` | 82 | Markdown: *Khuôn bài toán — nhận case, chọn khuôn, làm đúng thứ tự*. |

### `.github/workflows/` — 1 tệp
- **Thuộc:** `Other` · **Trụ cột:** `OTHER` — Thư mục phụ trợ.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [ci.yml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/.github/workflows/ci.yml) | `Config-YAML` | 105 | YAML: `name`, `on`, `permissions`, `concurrency`, `jobs`. |

### `deploy/` — 2 tệp
- **Thuộc:** `Other` · **Trụ cột:** `OTHER` — Thư mục phụ trợ.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [docker-compose.yml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/deploy/docker-compose.yml) | `Config-YAML` | 28 | YAML: `name`, `services`. |
| [lab-chat-db.yml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/deploy/lab-chat-db.yml) | `Config-YAML` | 27 | YAML: `name`, `services`, `volumes`. |

### `docs/g7/` — 1 tệp
- **Thuộc:** `Frozen Test Fixtures` · **Trụ cột:** `PROOF` — Thư mục con thuộc `docs` — Chỉ giữ đúng 4 tệp fixture đóng băng (H1/H3/H4/G7) phục vụ bộ test tự động.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [HOP-DONG-G7.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/HOP-DONG-G7.md) | `Docs` | 222 | Markdown: *Hợp đồng benchmark G7 — Fuel Truth Benchmark (W-G7 / R1)*. |

### `docs/g7/holdout/` — 1 tệp
- **Thuộc:** `Frozen Test Fixtures` · **Trụ cột:** `PROOF` — Thư mục con thuộc `docs` — Chỉ giữ đúng 4 tệp fixture đóng băng (H1/H3/H4/G7) phục vụ bộ test tự động.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [h1.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout/h1.yaml) | `Config-YAML` | 1236 | YAML: `suite`, `tenant`, `reference_date`, `cases`. |

### `docs/g7/holdout-h3/` — 1 tệp
- **Thuộc:** `Frozen Test Fixtures` · **Trụ cột:** `PROOF` — Thư mục con thuộc `docs` — Chỉ giữ đúng 4 tệp fixture đóng băng (H1/H3/H4/G7) phục vụ bộ test tự động.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [h3.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout-h3/h3.yaml) | `Config-YAML` | 1804 | YAML: `suite`, `tenant`, `reference_date`, `cases`. |

### `docs/g7/holdout-h4/` — 1 tệp
- **Thuộc:** `Frozen Test Fixtures` · **Trụ cột:** `PROOF` — Thư mục con thuộc `docs` — Chỉ giữ đúng 4 tệp fixture đóng băng (H1/H3/H4/G7) phục vụ bộ test tự động.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [h4.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/docs/g7/holdout-h4/h4.yaml) | `Config-YAML` | 1760 | YAML: `suite`, `tenant`, `reference_date`, `cases`. |

### `evals/` — 9 tệp
- **Thuộc:** `Evaluation & Harness` · **Trụ cột:** `PROOF` — Bộ chấm điểm G7 và kiểm định thống kê McNemar.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [cases.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases.go) | `Code` | 110 | Kiểu: `Case`. Hàm: `setOf()`, `str()`, `Load()`, `Validate()`, `Categories()`. |
| [cases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/cases_test.go) | `Test` | 57 | Kiểm thử 2 ca: `TestBoCaTenantDungHopDong`, `TestKiemCaChanCaHong`. |
| [g7.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7.go) | `Code` | 754 | Kiểu: `G7Class`, `G7McNemarResult`, `G7Rule`, `G7Verdict`, `numTok` (+3). Hàm: `leads()`, `Rule()`, `CompareG7()`, `caseKeys()`, `allRunsPass()` (+28). |
| [g7_attack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_attack_test.go) | `Test` | 82 | Kiểm thử 1 ca: `TestG7ScorerAttacks`. |
| [g7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/g7_test.go) | `Test` | 772 | Kiểm thử 24 ca: `TestCompareG7EachRuleBlocksAlone`, `TestCompareG7UsesMedianOfThreeRuns`, `TestCompareG7RejectsInputsThatAreNotComparable`, `TestG7VerdictFormat` (+20). |
| [runner.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner.go) | `Code` | 194 | Kiểu: `Asker`, `ModelCounter`, `CaseResult`, `Report`. Hàm: `RunWin()`, `ByClass()`, `Summary()`, `mainNumber()`, `sameValue()` (+2). |
| [runner_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/runner_test.go) | `Test` | 120 | Kiểm thử 4 ca: `TestRunWinCatchesEachKindOfWrongAnswer`, `TestRunWinChamSoLanGoiModel`, `TestViNumber`, `TestRunWinSoChinhTheoGiaTriVaViTri`. |
| [win.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win.go) | `Code` | 139 | Kiểu: `WinSuite`, `WinCase`, `WinExpect`, `WinValue`. Hàm: `LoadWinSuite()`, `ValidateWinSuite()`, `WinGateCounts()`. |
| [win_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/win_test.go) | `Test` | 96 | Kiểm thử 2 ca: `TestWinCaseFilesAreValid`, `TestWinGatesBlockBadSuites`. |

### `evals/baseline/` — 2 tệp
- **Thuộc:** `Evaluation & Harness` · **Trụ cột:** `PROOF` — Thư mục con thuộc `evals` — Bộ chấm điểm G7 và kiểm định thống kê McNemar.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [baseline.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline.go) | `Code` | 86 | Kiểu: `RAG`. Hàm: `New()`, `Ask()`, `ModelCalls()`, `ResetModelCalls()`. |
| [baseline_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/baseline/baseline_test.go) | `Test` | 290 | Kiểm thử 9 ca: `TestAskCallsModelExactlyOncePerQuestion`, `TestAskDoesNotFilterByRole`, `TestAskWithoutEvidenceIsInsufficient`, `TestOnlyOneTenantData` (+5). |

### `evals/mcnemar/` — 2 tệp
- **Thuộc:** `Evaluation & Harness` · **Trụ cột:** `PROOF` — Thư mục con thuộc `evals` — Bộ chấm điểm G7 và kiểm định thống kê McNemar.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main.go) | `Code` | 104 | Kiểu: `cau`, `ketQua`. Hàm: `main()`, `run()`, `doc()`. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/mcnemar/main_test.go) | `Test` | 77 | Kiểm thử 2 ca: `TestMcNemarExactSoTinhTay`, `TestMcNemarGhepHaiTep`. |

### `evals/rag/` — 13 tệp
- **Thuộc:** `Evaluation & Harness` · **Trụ cột:** `PROOF` — Thư mục con thuộc `evals` — Bộ chấm điểm G7 và kiểm định thống kê McNemar.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [case_study_check_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_check_test.go) | `Test` | 123 | Kiểm thử 2 ca: `TestAnhXaBoCau`, `TestDanhGiaTangSai`. |
| [case_study_giu_lai_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_giu_lai_test.go) | `Test` | 369 | Kiểm thử 11 ca: `TestDocBoGiuLai`, `TestDanhGiaGiuLai`, `TestTangData`, `TestDieuNguon` (+7). |
| [case_study_ha_tang_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_ha_tang_test.go) | `Test` | 111 | Kiểm thử 3 ca: `TestHaTangKhongChamDuoc`, `TestDauCauHinh`, `TestDongCoTuKhoaKhongCanEmbedding`. |
| [case_study_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/case_study_test.go) | `Test` | 1498 | Kiểm thử 1 ca: `TestCaseStudy`. |
| [doc.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/doc.go) | `Code` | 1 | Khai báo hằng số/nhúng tài nguyên. |
| [dong_co_that_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/dong_co_that_test.go) | `Test` | 145 | Kiểm thử 1 ca: `TestDongCoThat`. |
| [pg_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/pg_test.go) | `Test` | 124 | Kiểm thử 2 ca: `TestCaTriThucQuaPG`, `TestPhamViQuaPG`. |
| [quy_mo_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/quy_mo_test.go) | `Test` | 92 | Hàm hỗ trợ kiểm thử (test helper/fixture). |
| [quyet_dinh_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/quyet_dinh_test.go) | `Test` | 406 | Kiểm thử 2 ca: `TestChamDoan`, `TestQuyetDinhGia`. |
| [ragcases_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/ragcases_test.go) | `Test` | 218 | Kiểm thử 1 ca: `TestCaTriThuc`. |
| [s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s4_test.go) | `Test` | 363 | Kiểm thử 2 ca: `TestS4PhuongAn`, `TestChamS4`. |
| [s7_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/s7_test.go) | `Test` | 354 | Kiểm thử 3 ca: `TestS7BoPhatTrien`, `TestS7BoPhatTrienQuaPG`, `TestS7PhepDoPhanBiet`. |
| [so_sanh_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/rag/so_sanh_test.go) | `Test` | 193 | Kiểm thử 2 ca: `TestSoSanhBaHe`, `TestSoSanhBaHeTrenS7`. |

### `evals/testdata/` — 2 tệp
- **Thuộc:** `Evaluation & Harness` · **Trụ cột:** `PROOF` — Thư mục con thuộc `evals` — Bộ chấm điểm G7 và kiểm định thống kê McNemar.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [g7-tan-cong-lech.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/testdata/g7-tan-cong-lech.txt) | `Data` | 119 | Tệp `g7-tan-cong-lech.txt`. |
| [g7-tan-cong.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/evals/testdata/g7-tan-cong.json) | `Config-JSON` | 1538 | Tệp `g7-tan-cong.json`. |

### `examples/01-knowledge-base/` — 3 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/README.md) | `Docs` | 58 | Markdown: *Ví dụ 01 — kho tri thức trung tính*. |
| [kho_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/kho_test.go) | `Test` | 162 | Kiểm thử 3 ca: `TestKhoTriThucTrungTinh`, `TestKhoTriThucTrungTinhQuaPG`, `TestLuongHoiTrungTinh`. |
| [malformed_probe_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/malformed_probe_test.go) | `Test` | 211 | Kiểm thử 1 ca: `TestThamDoKieuHongRAG`. |

### `examples/01-knowledge-base/docs/` — 6 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/acl.json) | `Config-JSON` | 6 | Tệp `acl.json`. |
| [bao-mat.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/bao-mat.md) | `Docs` | 9 | Markdown: *Quy định bảo mật tài khoản quản trị*. |
| [lam-them-nhap.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/lam-them-nhap.md) | `Docs` | 8 | Markdown: *Quy trình đăng ký làm thêm giờ*. |
| [mua-sam.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/mua-sam.md) | `Docs` | 16 | Markdown: *Quy trình mua sắm văn phòng phẩm và thiết bị*. |
| [nghi-phep-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/nghi-phep-v1.md) | `Docs` | 10 | Markdown: *Quy trình xin nghỉ phép năm*. |
| [nghi-phep-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/docs/nghi-phep-v2.md) | `Docs` | 10 | Markdown: *Quy trình xin nghỉ phép năm*. |

### `examples/01-knowledge-base/pack/` — 6 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/intents.yaml) | `Config-YAML` | 13 | YAML: `unmatched_route`, `unmatched_template`, `knowledge_fallback`, `intents`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/lexicon.yaml) | `Config-YAML` | 11 | YAML: `units`, `terms`, `abbreviations`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/metrics.yaml) | `Config-YAML` | 2 | YAML: `metrics`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/pack.yaml) | `Config-YAML` | 6 | YAML: `id`, `tenant`, `version`, `language`, `timezone`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/policy.yaml) | `Config-YAML` | 6 | YAML: `roles`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/01-knowledge-base/pack/templates.yaml) | `Config-YAML` | 16 | YAML: `templates`. |

### `examples/02-sme-minimal/` — 2 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/README.md) | `Docs` | 34 | Markdown: *Ví dụ 02 — SME bán hàng tối thiểu*. |
| [sme_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/sme_test.go) | `Test` | 92 | Kiểm thử 2 ca: `TestNapDuLieuSME`, `TestLuongHoiSME`. |

### `examples/02-sme-minimal/data/sme-mau/` — 3 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [danh-muc.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/danh-muc.json) | `Config-JSON` | 13 | Tệp `danh-muc.json`. |
| [doanh-thu.csv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/doanh-thu.csv) | `Data` | 4 | Tệp `doanh-thu.csv`. |
| [phieu-xuat.csv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/data/sme-mau/phieu-xuat.csv) | `Data` | 7 | Tệp `phieu-xuat.csv`. |

### `examples/02-sme-minimal/pack/` — 7 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/intents.yaml) | `Config-YAML` | 32 | YAML: `unmatched_route`, `unmatched_template`, `narrow_parent`, `quantity_markers`, `intents`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/lexicon.yaml) | `Config-YAML` | 15 | YAML: `units`, `multipliers`, `terms`, `codes`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/metrics.yaml) | `Config-YAML` | 20 | YAML: `metrics`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/pack.yaml) | `Config-YAML` | 6 | YAML: `id`, `tenant`, `version`, `language`, `timezone`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/policy.yaml) | `Config-YAML` | 4 | YAML: `roles`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/sources.yaml) | `Config-YAML` | 20 | YAML: `entities_file`, `entity_lists`, `sources`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/02-sme-minimal/pack/templates.yaml) | `Config-YAML` | 12 | YAML: `templates`. |

### `examples/step1-flow-demo/` — 1 tệp
- **Thuộc:** `Examples & Demo Packs` · **Trụ cột:** `REFERENCE` — Thư mục con thuộc `examples` — Pack ví dụ tối giản minh họa Zero-Hardcode.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/examples/step1-flow-demo/main.go) | `Code` | 249 | Kiểu: `testInput`. Hàm: `main()`, `demoNormalize()`, `demoResolve()`, `demoIngestionTR3()`, `demoSourceOfTruth()` (+3). |

### `scripts/` — 22 tệp
- **Thuộc:** `Scripts & Automation` · **Trụ cột:** `OPS` — Bộ cổng kiểm thử (scripts/gates, scripts/gatetools) và danh mục đột biến hợp nhất (scripts/mutations/catalog.yaml).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [bang-cong-h1.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/bang-cong-h1.py) | `Script` | 254 | Tệp `bang-cong-h1.py`. |
| [cam-ket-bo-ca-0a.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-bo-ca-0a.py) | `Script` | 140 | Tệp `cam-ket-bo-ca-0a.py`. |
| [cam-ket-bo-ca-lenh.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-bo-ca-lenh.py) | `Script` | 123 | Tệp `cam-ket-bo-ca-lenh.py`. |
| [cam-ket-giu-lai.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/cam-ket-giu-lai.py) | `Script` | 94 | Tệp `cam-ket-giu-lai.py`. |
| [chay-giu-lai.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/chay-giu-lai.sh) | `Script` | 101 | Tệp `chay-giu-lai.sh`. |
| [chay-thu.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/chay-thu.sh) | `Script` | 259 | Tệp `chay-thu.sh`. |
| [demo-m4.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/demo-m4.sh) | `Script` | 139 | Tệp `demo-m4.sh`. |
| [do-s6-so-dung.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/do-s6-so-dung.py) | `Script` | 55 | Tệp `do-s6-so-dung.py`. |
| [dong-bang-giu-lai.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dong-bang-giu-lai.py) | `Script` | 206 | Tệp `dong-bang-giu-lai.py`. |
| [dot-bien-ung-dung.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-ung-dung.sh) | `Script` | 479 | Tệp `dot-bien-ung-dung.sh`. |
| [dot-bien-vet-sinh.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-vet-sinh.py) | `Script` | 122 | Tệp `dot-bien-vet-sinh.py`. |
| [dot-bien-vet.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/dot-bien-vet.sh) | `Script` | 467 | Tệp `dot-bien-vet.sh`. |
| [du-toan-g7.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/du-toan-g7.py) | `Script` | 126 | Tệp `du-toan-g7.py`. |
| [g7-chay-kho.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/g7-chay-kho.py) | `Script` | 26 | Tệp `g7-chay-kho.py`. |
| [kiem-ke-doi-ten.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-ke-doi-ten.py) | `Script` | 87 | Tệp `kiem-ke-doi-ten.py`. |
| [kiem-nhiem-soan.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-nhiem-soan.py) | `Script` | 125 | Tệp `kiem-nhiem-soan.py`. |
| [kiem-skip-test.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-skip-test.py) | `Script` | 128 | Tệp `kiem-skip-test.py`. |
| [kiem-so-chuoi-con.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/kiem-so-chuoi-con.py) | `Script` | 69 | Tệp `kiem-so-chuoi-con.py`. |
| [mutate.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/mutate.sh) | `Script` | 101 | Tệp `mutate.sh`. |
| [phieu-kiem.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/phieu-kiem.py) | `Script` | 270 | Tệp `phieu-kiem.py`. |
| [scale-smoke.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/scale-smoke.sh) | `Script` | 173 | Tệp `scale-smoke.sh`. |
| [smoke-e2e.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/smoke-e2e.sh) | `Script` | 95 | Tệp `smoke-e2e.sh`. |

### `scripts/gates/` — 10 tệp
- **Thuộc:** `Scripts & Automation` · **Trụ cột:** `OPS` — Thư mục con thuộc `scripts` — Bộ cổng kiểm thử (scripts/gates, scripts/gatetools) và danh mục đột biến hợp nhất (scripts/mutations/catalog.yaml).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [cham_nguong.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/cham_nguong.py) | `Script` | 19 | Tệp `cham_nguong.py`. |
| [cong.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/cong.sh) | `Script` | 38 | Tệp `cong.sh`. |
| [doi-co-chu-y-3f1bf7e.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-3f1bf7e.txt) | `Data` | 61 | Tệp `doi-co-chu-y-3f1bf7e.txt`. |
| [doi-co-chu-y-52882fe.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-52882fe.txt) | `Data` | 3 | Tệp `doi-co-chu-y-52882fe.txt`. |
| [doi-co-chu-y-71d0207.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-71d0207.txt) | `Data` | 16 | Tệp `doi-co-chu-y-71d0207.txt`. |
| [doi-co-chu-y-bb38590.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/doi-co-chu-y-bb38590.txt) | `Data` | 3 | Tệp `doi-co-chu-y-bb38590.txt`. |
| [quet_nguong.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/quet_nguong.py) | `Script` | 24 | Tệp `quet_nguong.py`. |
| [skip-cho-phep.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/skip-cho-phep.txt) | `Data` | 10 | Tệp `skip-cho-phep.txt`. |
| [so_ten.py](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/so_ten.py) | `Script` | 22 | Tệp `so_ten.py`. |
| [win-so.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/win-so.sh) | `Script` | 20 | Tệp `win-so.sh`. |

### `scripts/gates/bodydiff/` — 2 tệp
- **Thuộc:** `Scripts & Automation` · **Trụ cột:** `OPS` — Thư mục con thuộc `scripts` — Bộ cổng kiểm thử (scripts/gates, scripts/gatetools) và danh mục đột biến hợp nhất (scripts/mutations/catalog.yaml).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main.go) | `Code` | 246 | Kiểu: `khai`. Hàm: `main()`, `run()`, `docCay()`, `laTest()`, `tenKieu()` (+2). |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gates/bodydiff/main_test.go) | `Test` | 120 | Kiểm thử 7 ca: `TestGiu`, `TestDao`, `TestMotDong`, `TestBaoDoiThanKhiGiuTen` (+3). |

### `scripts/gatetools/` — 2 tệp
- **Thuộc:** `Scripts & Automation` · **Trụ cột:** `OPS` — Thư mục con thuộc `scripts` — Bộ cổng kiểm thử (scripts/gates, scripts/gatetools) và danh mục đột biến hợp nhất (scripts/mutations/catalog.yaml).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [gatetools_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/gatetools_test.go) | `Test` | 492 | Kiểm thử 13 ca: `TestBangCongDuMoiCong`, `TestBangCongCaHaiDuong`, `TestBangCongCanary`, `TestBangCongPhatLai` (+9). |
| [mutate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/gatetools/mutate_test.go) | `Test` | 148 | Kiểm thử 5 ca: `TestMutateNenXanhVaKetCuc`, `TestMutateNenDoThiKhongDo`, `TestMutateNenCoSan`, `TestMutateNenDoiKhiCoTepChuaTrack` (+1). |

### `scripts/mutations/` — 1 tệp
- **Thuộc:** `Scripts & Automation` · **Trụ cột:** `OPS` — Thư mục con thuộc `scripts` — Bộ cổng kiểm thử (scripts/gates, scripts/gatetools) và danh mục đột biến hợp nhất (scripts/mutations/catalog.yaml).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [catalog.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/scripts/mutations/catalog.yaml) | `Config-YAML` | 45 | YAML: `mutations`. |

### `simulations/fixtures/` — 1 tệp
- **Thuộc:** `Simulations & Fixtures` · **Trụ cột:** `PROOF` — Thư mục con thuộc `simulations` — Dữ liệu giả lập kiểm thử hồi quy.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [fixtures.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/simulations/fixtures/fixtures.go) | `Code` | 144 | Kiểu: `entitiesFile`, `factsFile`. Hàm: `decode()`, `LoadDirectory()`, `LoadFacts()`, `inRange()`. |

### `tenants/chat-commerce/lab/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [README.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/README.md) | `Docs` | 41 | Markdown: *DB lab của tenant app chat (`CHT`)*. |

### `tenants/chat-commerce/lab/schema/` — 8 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [01-portal.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/01-portal.sql) | `SQL` | 138 | Bảng: `portal_users`, `portal_accounts`, `portal_sessions`, `portal_login_states`. |
| [02-chat.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/02-chat.sql) | `SQL` | 660 | Bảng: `provider_namespaces`, `provider_connections`, `provider_contacts`, `provider_connection_shares`, `conversations`, `provider_share_conversations`. |
| [03-quarantine.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/03-quarantine.sql) | `SQL` | 45 | Bảng: `event_quarantines`. |
| [04-external-incoming.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/04-external-incoming.sql) | `SQL` | 103 | Bảng: `provider_external_events`, `provider_event_log`. |
| [05-version.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/05-version.sql) | `SQL` | 14 | Bảng: `schema_version`. |
| [10-ext-kenh.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/10-ext-kenh.sql) | `SQL` | 8 | SQL migration PostgreSQL. |
| [11-ext-lab-meta.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/11-ext-lab-meta.sql) | `SQL` | 29 | Bảng: `lab_meta`, `lab_import_report`. |
| [12-ext-luong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/lab/schema/12-ext-luong.sql) | `SQL` | 410 | Bảng: `conversation_pinned_messages`, `conversation_assignment_log`, `sla_policies`, `sla_breach_log`, `funnel_stages`, `conversation_funnel_log`. |

### `tenants/chat-commerce/real/etl/` — 11 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [00_nap_nguon.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/00_nap_nguon.sh) | `Script` | 42 | Tệp `00_nap_nguon.sh`. |
| [10_etl_loi.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/10_etl_loi.sql) | `SQL` | 635 | Bảng: `etl.moc_nguon`, `etl.doi_soat`, `etl.bot`, `etl.ket_noi`, `etl.thanh_vien`, `etl.tai_khoan`. |
| [12_etl_mo_rong.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/12_etl_mo_rong.sql) | `SQL` | 254 | Bảng: `etl.x_ghim`, `etl.x_giao`, `etl.x_sla`, `etl.x_sla_vp`, `etl.x_pheu`, `etl.x_pheu_log`. |
| [15_doi_soat.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/15_doi_soat.sql) | `SQL` | 194 | Bảng: `etl.nguon_id`. |
| [20_kiem.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/20_kiem.sql) | `SQL` | 115 | SQL migration PostgreSQL. |
| [22_van_tay.sql](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/22_van_tay.sql) | `SQL` | 8 | SQL migration PostgreSQL. |
| [dot_bien_cong.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/dot_bien_cong.sh) | `Script` | 31 | Tệp `dot_bien_cong.sh`. |
| [dung_lab.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/dung_lab.sh) | `Script` | 62 | Tệp `dung_lab.sh`. |
| [van_tay_lab_chat_build_20261123105003.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_lab_chat_build_20261123105003.txt) | `Data` | 51 | Tệp `van_tay_lab_chat_build_20261123105003.txt`. |
| [van_tay_lab_chat_build_20261123105514.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_lab_chat_build_20261123105514.txt) | `Data` | 51 | Tệp `van_tay_lab_chat_build_20261123105514.txt`. |
| [van_tay_nguon.sh](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/chat-commerce/real/etl/van_tay_nguon.sh) | `Script` | 5 | Tệp `van_tay_nguon.sh`. |

### `tenants/construction/` — 21 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [construction_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/construction_test.go) | `Test` | 692 | Kiểm thử 20 ca: `TestHoiDauCauDuong`, `TestDoiCachVietKhongDoiNghia`, `TestTrichDanVaXungDotGiuNguonGoc`, `TestMauCauChenSoLaBiChan` (+16). |
| [cross_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/cross_scope_test.go) | `Test` | 120 | Kiểm thử 3 ca: `TestPhamViDuPhongRAGBangPolicy`, `TestHaiVaiTachQuyenDocVaACL`, `TestHaiVaiDuPhongS4`. |
| [giao_nhau_2410_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/giao_nhau_2410_test.go) | `Test` | 99 | Kiểm thử 4 ca: `TestGiaoNhauMayTiengLaThoiHanCuaQuyTrinh`, `TestGiaoNhauLenhGhiKhongDauChuMay`, `TestGiaoNhauVetLoiRaTriThuc`, `TestGiaoNhauDuPhongKhongCuuNghiaChuaHoTro`. |
| [l5b_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/l5b_test.go) | `Test` | 22 | Kiểm thử 2 ca: `TestL5bSoDemCuaPackKhongPhaiNgay`, `TestL5bGiaTriDaNeuXetCaMenhDe`. |
| [multi_role_metrics_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/multi_role_metrics_test.go) | `Test` | 100 | Kiểm thử 1 ca: `TestHaiVaiSoLieuMotVai`. |
| [pipeline_hoi_quy_r_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_hoi_quy_r_test.go) | `Test` | 389 | Kiểm thử 13 ca: `TestCauXacNhanDaiLietKeLuaChonConSoHoiLai`, `TestCauXacNhanLuongTheoMauSoKhongThayConSoDuocHoi`, `TestCauXacNhanTuNoiKhongBienNhanThanhConSo`, `TestDauChamLungKhongPhaiHetCau` (+9). |
| [pipeline_hoi_quy_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_hoi_quy_test.go) | `Test` | 373 | Kiểm thử 17 ca: `TestCauXacNhanBiDanhSoKhongPhaiConSoThuHai`, `TestHoiLaiConSoKhongKeUngVienThucThe`, `TestCauXacNhanCoSoTranKhacVanTraLoi`, `TestCauXacNhanHaiConSoVanHoiLaiKhiSoTranCoMuc` (+13). |
| [pipeline_nghin_cach_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_nghin_cach_test.go) | `Test` | 97 | Kiểm thử 5 ca: `TestCauXacNhanNhomNghinNganBangDauCach`, `TestCauXacNhanNhomNghinKhongDungDauThiHoiLai`, `TestCauXacNhanNhomNghinChongTenThietBiThiHoiLai`, `TestNhomNghinKhacChieuHoacNguCanhKhongChanPhanQuyet` (+1). |
| [pipeline_rag_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_rag_test.go) | `Test` | 234 | Kiểm thử 10 ca: `TestRAGPhienBanTraBanHieuLuc`, `TestRAGPhienBanXungDot`, `TestRAGPhienBanKhongCoBanHieuLuc`, `TestRAGHybridGiuPhanSo` (+6). |
| [pipeline_s4_bat_bien_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_bat_bien_test.go) | `Test` | 268 | Kiểm thử 7 ca: `TestN1HoaYDinhKhongBoRoiUngVienThucThe`, `TestC5MenhDeHoiQuyetDinhYDinh`, `TestC4SoSanhDungCapNguoiHoiNeu`, `TestC3PhamViKhongCanChuDau` (+3). |
| [pipeline_s4_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_test.go) | `Test` | 259 | Kiểm thử 6 ca: `TestS4KhongKhopYDinhKhongPhaiNgoaiPhamVi`, `TestS4HoiLaiPhamViVaUngVien`, `TestS4HoiLaiChiKeYDinhCoQuyen`, `TestS4CauTraLoiYDinhChungNoiRoGiaDinh` (+2). |
| [pipeline_s4_vong2_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_vong2_test.go) | `Test` | 293 | Kiểm thử 9 ca: `TestS4AS01LenhGhiLichSuCoDauHoiVanLaLenh`, `TestS4AS02NghiaTienTheoCauTruc`, `TestS4AS02HoNghiaMoRong`, `TestS4AS03SoSanhTheoCauTruc` (+5). |
| [pipeline_s4_vong3_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_s4_vong3_test.go) | `Test` | 234 | Kiểm thử 9 ca: `TestS4BS01MenhDeMucDichKhongGopTuKhoa`, `TestS4BS01DoanMucDichChiCheYDinhSoLieu`, `TestS4BS03CumBaoNghiaKhongBiBoLang`, `TestDOP18CTheoDungChuLenhGhiBatKeDongTu` (+5). |
| [pipeline_soat_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_soat_test.go) | `Test` | 371 | Kiểm thử 16 ca: `TestCauXacNhanSoNhoHonSoThat`, `TestCauXacNhanSoHoiLaChuoiConCuaSoThat`, `TestBanNhapChuaBienMauGiaoDungMotCau`, `TestBanNhapGhepSoQuaBienMauKhongLot` (+12). |
| [pipeline_verdict_gate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_verdict_gate_test.go) | `Test` | 496 | Kiểm thử 10 ca: `TestCauThamDoXacNhanKhongPhanQuyetSai`, `TestCongPhanQuyetCumLaLamMatPhanQuyet`, `TestCongPhanQuyetTuTrungTinhGiuPhanQuyet`, `TestCongPhanQuyetNguonVaNguCanh` (+6). |
| [pipeline_xac_nhan_an_toan_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pipeline_xac_nhan_an_toan_test.go) | `Test` | 77 | Kiểm thử 4 ca: `TestCauXacNhanNhieuConSoKhongPhanQuyetSai`, `TestCauXacNhanMocChuaDocDuocThiHoiLai`, `TestCauXacNhanMotVeVanPhanQuyet`, `TestCauXacNhanSoNoiSauLuongDungChungDonVi`. |
| [s4_fallback_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4_fallback_test.go) | `Test` | 106 | Kiểm thử 3 ca: `TestDuPhongS4DoChiMuc`, `TestDuPhongS4ThongBaoPhienBan`, `TestDuPhongS4Moc`. |
| [s4cs02_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/s4cs02_test.go) | `Test` | 153 | Kiểm thử 8 ca: `TestS4CS02CumBaoNghiaKhongBiMienTruOan`, `TestS4CS02LuatViTriPhuDinhDieuKien`, `TestS4CS02Vong2VeDieuKienDongOThi`, `TestS4CS02Vong2PhuDinhLienTruoc` (+4). |
| [trace_scope_s8_s10_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_s10_test.go) | `Test` | 69 | Kiểm thử 2 ca: `TestVetQuetPhamViThayDongS8VaS10`, `TestVetS8CheKhoaNgoaiPhamVi`. |
| [trace_scope_s8_trim_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_s8_trim_test.go) | `Test` | 54 | Kiểm thử 1 ca: `TestVetS8KhoaVatQuaChoCatKhongLot`. |
| [trace_scope_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/trace_scope_test.go) | `Test` | 194 | Kiểm thử 2 ca: `TestVetKhongLoThucTheNgoaiPhamVi`, `TestVetGiuKhoaNguoiHoiTuGoNhungCheTen`. |

### `tenants/construction/evals/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [cases.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/evals/cases.yaml) | `Config-YAML` | 3226 | Cấu hình YAML. |

### `tenants/construction/knowledge/ca/CON-T-004/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/acl.json) | `Config-JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-004/ky-vong.yaml) | `Config-YAML` | 19 | YAML: `ca`, `nguon`, `hoi`, `ngay_hoi`, `nguoi_hoi`, `k`. |

### `tenants/construction/knowledge/ca/CON-T-005/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/acl.json) | `Config-JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-005/ky-vong.yaml) | `Config-YAML` | 17 | YAML: `ca`, `nguon`, `hoi`, `ngay_hoi`, `nguoi_hoi`, `k`. |

### `tenants/construction/knowledge/ca/CON-T-032/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/acl.json) | `Config-JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/dm-v2.md) | `Docs` | 13 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-032/ky-vong.yaml) | `Config-YAML` | 14 | YAML: `ca`, `nguon`, `hoi`, `ngay_hoi`, `nguoi_hoi`, `k`. |

### `tenants/construction/knowledge/ca/CON-T-061/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/acl.json) | `Config-JSON` | 1 | Tệp `acl.json`. |
| [dm-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/dm-v2.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [dm-v3.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/dm-v3.md) | `Docs` | 12 | Markdown: *Định mức nhiên liệu thiết bị*. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-061/ky-vong.yaml) | `Config-YAML` | 13 | YAML: `ca`, `nguon`, `hoi`, `ngay_hoi`, `nguoi_hoi`, `k`. |

### `tenants/construction/knowledge/ca/CON-T-071/` — 3 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/acl.json) | `Config-JSON` | 1 | Tệp `acl.json`. |
| [ky-vong.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/ky-vong.yaml) | `Config-YAML` | 11 | YAML: `ca`, `nguon`, `hoi`, `ngay_hoi`, `nguoi_hoi`, `k`. |
| [sop-nl-01.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/ca/CON-T-071/sop-nl-01.md) | `Docs` | 3 | Markdown: *Quy trình cấp phát nhiên liệu*. |

### `tenants/construction/knowledge/s7/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [phat-trien.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/phat-trien.yaml) | `Config-YAML` | 268 | YAML: `ngay_mac_dinh`, `k`, `cau`. |

### `tenants/construction/knowledge/s7/doc-lap/` — 3 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [NGUON.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/NGUON.txt) | `Data` | 44 | Tệp `NGUON.txt`. |
| [doc-lap.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/doc-lap.yaml) | `Config-YAML` | 753 | YAML: `ngay_mac_dinh`, `k`, `cau`. |
| [lan-chay.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/lan-chay.txt) | `Data` | 43 | Tệp `lan-chay.txt`. |

### `tenants/construction/knowledge/s7/doc-lap/kho/` — 23 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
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
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/doc-lap/kho/acl.json) | `Config-JSON` | 21 | Tệp `acl.json`. |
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
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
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
| [acl.json](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/acl.json) | `Config-JSON` | 17 | Tệp `acl.json`. |
| [bp-bt-a.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/bp-bt-a.md) | `Docs` | 13 | Markdown: *Biện pháp đổ bê tông trụ cầu Bến Nứa*. |
| [bp-md-b.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/bp-md-b.md) | `Docs` | 12 | Markdown: *Biện pháp thi công lớp móng cấp phối đá dăm đường Vành Đai Nam*. |
| [qd-nl-03.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/qd-nl-03.md) | `Docs` | 15 | Markdown: *Quy định định mức nhiên liệu thiết bị*. |
| [sop-nl-01-v1.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v1.md) | `Docs` | 13 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v2.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v2.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |
| [sop-nl-01-v3-nhap.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/knowledge/s7/kho/sop-nl-01-v3-nhap.md) | `Docs` | 12 | Markdown: *Quy trình xử lý chênh lệch nhiên liệu*. |

### `tenants/construction/pack/` — 8 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/intents.yaml) | `Config-YAML` | 192 | YAML: `unmatched_route`, `unmatched_template`, `narrow_parent`, `confirm_markers`, `claim_neutral_words`, `ignore_phrases`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/lexicon.yaml) | `Config-YAML` | 59 | YAML: `units`, `multipliers`, `approx_markers`, `label_nouns`, `count_nouns`, `terms`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/metrics.yaml) | `Config-YAML` | 52 | YAML: `metrics`, `derived`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/pack.yaml) | `Config-YAML` | 6 | YAML: `id`, `tenant`, `version`, `language`, `timezone`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/policy.yaml) | `Config-YAML` | 11 | YAML: `roles`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/sources.yaml) | `Config-YAML` | 66 | YAML: `entities_file`, `entity_lists`, `free_text_entity`, `sources`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/templates.yaml) | `Config-YAML` | 50 | YAML: `templates`. |
| [tools.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/pack/tools.yaml) | `Config-YAML` | 11 | YAML: `tools`. |

### `tenants/construction/seed/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [entities-bon-tang.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/entities-bon-tang.yaml) | `Config-YAML` | 13 | YAML: `entities`. |
| [entities.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/entities.yaml) | `Config-YAML` | 12 | YAML: `entities`. |
| [facts-nguon-thap.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/facts-nguon-thap.yaml) | `Config-YAML` | 8 | YAML: `facts`. |
| [facts.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/seed/facts.yaml) | `Config-YAML` | 24 | YAML: `facts`. |

### `tenants/construction/win/` — 5 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [CONTRACT.md](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/CONTRACT.md) | `Docs` | 97 | Markdown: *Hợp đồng bộ dữ liệu WIN (bộ sinh ↔ bộ nạp ↔ cổng G1)*. |
| [cases-independent.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/cases-independent.yaml) | `Config-YAML` | 1648 | YAML: `suite`, `tenant`, `reference_date`, `cases`. |
| [g1-approx-known.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g1-approx-known.txt) | `Data` | 12 | Tệp `g1-approx-known.txt`. |
| [passing.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/passing.txt) | `Data` | 120 | Tệp `passing.txt`. |
| [world.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/world.yaml) | `Config-YAML` | 114 | YAML: `reference_date`, `tenants`, `records`, `documents`. |

### `tenants/construction/win/casecheck/` — 2 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main.go) | `Code` | 95 | Kiểu: `worldPrincipals`. Hàm: `main()`, `run()`. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/casecheck/main_test.go) | `Test` | 82 | Kiểm thử 3 ca: `TestKiemCaDungDinhDang`, `TestKiemCaBaoLoiKhongInNoiDung`, `TestKiemCaTepHong`. |

### `tenants/construction/win/d5probe/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/d5probe/main.go) | `Code` | 587 | Kiểu: `spy`, `comp`. Hàm: `Generate()`, `paragraph()`, `isWorldEnt()`, `num()`, `isNum()` (+3). |

### `tenants/construction/win/g7run/` — 6 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [contract_env_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/contract_env_test.go) | `Test` | 145 | Kiểm thử 3 ca: `TestHopDongG7TuMoiTruong`, `TestMocHopDongKhongDoiBangCauHinh`, `TestGiaoThucNgoaiHopDongBiTuChoiTruocLoiGoiModel`. |
| [evidence.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/evidence.go) | `Code` | 524 | Kiểu: `modelCall`, `askRecord`, `evidenceSink`, `budgetGateway`, `recorder` (+4). Hàm: `path()`, `newEvidenceSink()`, `setCases()`, `spent()`, `trace()` (+19). |
| [g7run_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/g7run_test.go) | `Test` | 1173 | Kiểm thử 28 ca: `TestParagraphPlusHasMasterData`, `TestDirectLLMRawRowsAndWindow`, `TestLoadWindows`, `TestPerCaseNumbers` (+24). |
| [live_turn_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/live_turn_test.go) | `Test` | 236 | Kiểm thử 6 ca: `TestLuotThatTuChoiTruocLoiGoiModel`, `TestEndpointTonTienVietKhacVanBiKiemTruoc`, `TestThuKhoiTonTienKiemTruoc`, `TestLuotChinhThieuHeCongBiTuChoi` (+2). |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/main.go) | `Code` | 959 | Kiểu: `verdictInput`, `config`, `setup`, `countingGateway`, `eaisAsker` (+1). Hàm: `contractModel()`, `officialEndpoint()`, `priceTable()`, `verdict()`, `paramsLine()` (+21). |
| [systems.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/g7run/systems.go) | `Code` | 677 | Kiểu: `rawRow`, `rawSpec`, `rawRecord`, `window`, `caseTruth` (+3). Hàm: `parseSystems()`, `todayLine()`, `entityInfo()`, `aliasList()`, `paragraphPlus()` (+22). |

### `tenants/construction/win/gen/` — 8 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [base.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/base.go) | `Code` | 139 | Kiểu: `profileSpec`, `baseSpec`. Hàm: `baseProjects()`, `baseEquipment()`, `checkBaseNames()`, `genBase()`. |
| [files.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/files.go) | `Code` | 190 | Kiểu: `csvFile`, `jsonArray`. Hàm: `create()`, `newCSV()`, `row()`, `close()`, `newJSONArray()` (+8). |
| [generate.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate.go) | `Code` | 59 | Hàm: `Generate()`. |
| [generate_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/generate_test.go) | `Test` | 831 | Kiểm thử 12 ca: `TestDeterministic`, `TestManifestCoversEveryRecordBothWays`, `TestManifestAgreesWithFileContent`, `TestKeyComparerCatchesDrift` (+8). |
| [manifest.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/manifest.go) | `Code` | 39 | Kiểu: `obsEntry`, `quarEntry`. Hàm: `entryFor()`, `baseEntry()`. |
| [tenant.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/tenant.go) | `Code` | 272 | Kiểu: `erpRow`, `msgRow`, `entitiesFile`, `tenantInput`, `streams` (+1). Hàm: `openStreams()`, `close()`, `writeTenant()`, `renderWorld()`, `render()` (+4). |
| [variants.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/variants.go) | `Code` | 148 | Kiểu: `variantExpect`, `variantEntry`, `slipJSON`. Hàm: `newVariant()`, `writeVariants()`, `writeVariantDir()`, `writeSlipCSVHand()`, `writeSlipJSON()`. |
| [world.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/world.go) | `Code` | 222 | Kiểu: `project`, `equipment`, `tenantDef`, `record`, `document` (+1). Hàm: `quarantined()`, `loadWorld()`, `idOK()`, `validate()`, `find()` (+5). |

### `tenants/construction/win/gen/cmd/gen/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/gen/cmd/gen/main.go) | `Code` | 29 | Hàm: `main()`. |

### `tenants/construction/win/winreport/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/main.go) | `Code` | 120 | Hàm: `main()`. |

### `tenants/construction/win/winreport/gates/` — 3 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [do-moc.txt](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/do-moc.txt) | `Data` | 34 | Tệp `do-moc.txt`. |
| [main.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main.go) | `Code` | 136 | Hàm: `main()`, `run()`, `cham()`, `tru()`, `atoi()`. |
| [main_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winreport/gates/main_test.go) | `Test` | 54 | Kiểm thử 1 ca: `TestChamCongWin`. |

### `tenants/construction/win/winrun/` — 6 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [canary.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary.go) | `Code` | 294 | Kiểu: `CoTenant`, `CanaryResult`, `coStore`, `tenantData`, `sharedStore` (+2). Hàm: `loadTenantData()`, `texts()`, `newSharedStore()`, `tenantOf()`, `Facts()` (+9). |
| [canary_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/canary_internal_test.go) | `Test` | 214 | Kiểm thử 5 ca: `TestCanaryHaiTenantSachVaGiuNguyenCauTraLoi`, `TestCanaryDoiChungDuong`, `TestCanaryQuetMoiPhanCuaCauTraLoi`, `TestCanaryDoiChungDuongDanhBa` (+1). |
| [checkg1_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/checkg1_internal_test.go) | `Test` | 117 | Kiểm thử 2 ca: `TestCheckG1BatDuocLech`, `TestCheckG1SoCoUocLuong`. |
| [variants_internal_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/variants_internal_test.go) | `Test` | 51 | Kiểm thử 1 ca: `TestCheckVariantsBatDuocLech`. |
| [winrun.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun.go) | `Code` | 345 | Kiểu: `Config`, `Result`, `manifest`, `world`, `pipelineAsker`. Hàm: `ModelCalls()`, `ResetModelCalls()`, `Ask()`, `Run()`, `checkVariants()` (+2). |
| [winrun_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/construction/win/winrun/winrun_test.go) | `Test` | 260 | Kiểm thử 4 ca: `TestWinRatchet`, `TestWinTrenPG`, `TestG1RatchetChanDuoc`, `TestLoadKnownApproxSaiDang`. |

### `tenants/sports/evals/` — 1 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [cases.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/sports/evals/cases.yaml) | `Config-YAML` | 2851 | Cấu hình YAML. |

### `tenants/workgpt-enterprise/` — 4 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [all_6_phases_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/all_6_phases_e2e_test.go) | `Test` | 207 | Kiểm thử 1 ca: `TestEnterpriseAll6PhasesOfflinePG`. |
| [full_e2e_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/full_e2e_test.go) | `Test` | 190 | Kiểm thử 1 ca: `TestEnterpriseFullE2EFromUATToPGStore`. |
| [uat_bridge.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/uat_bridge.go) | `Code` | 238 | Kiểu: `UATSnapshot`. Hàm: `makeAliases()`, `ExtractFromUAT()`. |
| [workgpt_pack_test.go](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/workgpt_pack_test.go) | `Test` | 122 | Kiểm thử 2 ca: `TestEnterprisePackLoadAndNormalization`, `TestEnterpriseLiveUATMessagesNormalization`. |

### `tenants/workgpt-enterprise/pack/` — 7 tệp
- **Thuộc:** `Tenant Packs (Zero-Hardcode)` · **Trụ cột:** `TENANTS` — Thư mục con thuộc `tenants` — Cấu hình YAML & bộ ca kiểm thử từng doanh nghiệp (đã gỡ 15.5 MB dump khỏi Git).

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [intents.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/intents.yaml) | `Config-YAML` | 44 | YAML: `unmatched_route`, `unmatched_template`, `narrow_parent`, `quantity_markers`, `intents`. |
| [lexicon.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/lexicon.yaml) | `Config-YAML` | 43 | YAML: `units`, `multipliers`, `approx_markers`, `terms`, `abbreviations`, `codes`. |
| [metrics.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/metrics.yaml) | `Config-YAML` | 27 | YAML: `metrics`. |
| [pack.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/pack.yaml) | `Config-YAML` | 5 | YAML: `id`, `tenant`, `version`, `language`, `timezone`. |
| [policy.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/policy.yaml) | `Config-YAML` | 4 | YAML: `roles`. |
| [sources.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/sources.yaml) | `Config-YAML` | 26 | YAML: `entities_file`, `entity_lists`, `sources`. |
| [templates.yaml](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/tenants/workgpt-enterprise/pack/templates.yaml) | `Config-YAML` | 12 | YAML: `templates`. |

### `testdata/` — 1 tệp
- **Thuộc:** `Other` · **Trụ cột:** `OTHER` — Thư mục phụ trợ.

| Tệp | Phân loại | Dòng | Ý nghĩa & Trách nhiệm thực tế |
| :--- | :---: | :---: | :--- |
| [tu-mien-cho-phep.tsv](file:///home/luannt@innocom.vn/work/enterprise-ai-control-layer/testdata/tu-mien-cho-phep.tsv) | `Data` | 8 | Tệp `tu-mien-cho-phep.tsv`. |
