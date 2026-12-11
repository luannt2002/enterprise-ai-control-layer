# EAIS — Enterprise AI Integration & Control Layer

EAIS là **lớp kiểm soát và tích hợp AI doanh nghiệp** viết bằng Go, xây trên 3 trụ cột **DATA — DECISION — ACTION**. Mọi số liệu, phân quyền, trạng thái, bảo mật egress/SQL/prompt và kiểm chứng đầu ra được thực thi bằng **code tất định (deterministic)**; LLM/RAG chỉ chạy ở các mắt xích xử lý ngôn ngữ có kiểm soát.

---

## 1. Luồng Xử Lý Chuẩn End-to-End (`S0 → S10`)

```text
Client (HTTP / SSE Stream / JSON-RPC MCP)
  │
  ▼ [Inbound Gate & Governance]
  ├─ Auth & RBAC (`core/auth`: Thin JWT, PKCE S256, Principal/Delegation scopes)
  ├─ Network & Traffic (`platform/safenet`: IPAllowlist CIDR+DDNS, TwoTierLimiter anti-scan)
  ├─ Burst & Metering (`execution/quota`: MessageCoalescer, Atomic Quota + Wallet Overage)
  └─ Sandbox Draft (`core/tenant/overlay`: 3-factor gate, SkipSideEffects, Optimistic Versioning)
  │
  ▼ [S0–S5: Normalize, Policy, Intent & Deterministic Router]
  ├─ `data/normalization` + `core/policy` (Default-Deny, Tenant Isolation)
  ├─ `intelligence/intent` + `intelligence/router` (Zero-LLM deterministic routing)
  └─ Outbound PII Guard (`reliability/validation/dlp.go`) + Moderation Policy (`moderation.go`)
  │
  ▼ [S6–S7: Hybrid RAG & Epoch-Keyed Cache]
  ├─ Pre-filter ACL/Tenant/Version → Precompiled Inverted Index (`BM25Scorer`) + Vector (`pgvector`/array)
  ├─ `ScoreCalibrator` (`RelativePeakCalibrator` + `MinRawPeak` OOS fail-closed, `SigmoidLogit`) + `BoostEngine`
  ├─ `RetrievalCache` keyed by `CacheEpoch(PromptDigest | CorpusVersion | ModelID | ForceFresh)` + `HistoryFenceDirective`
  └─ Context Budget (`max_context_tokens`) + Parsers (`DOCX`, `XLSX` w/ `pickXLSXHeaderRow` & `row_card`, `JSON`, `PDF`) + Exact `*big.Rat` `CalculateMarkdownTable`
  │
  ▼ [S8: LLM Generation, Prompt Cache & Resilience]
  ├─ `intelligence/models`: `SplitDynamicAfterHistory`, Explicit Cache Breakpoints, `CanonicalizeTools`, `AdaptRequestParams`
  ├─ `FailoverGateway` + `ProviderCircuitBreaker` (60s) + `BYOKStrict` + `platform/keyvault` (AES-256-GCM multi-KEK + AAD)
  └─ Egress Firewall (`platform/safenet`: `net.Dialer.Control` anti-DNS-rebinding + `CheckRedirect` per-hop)
  │
  ▼ [S9–S10: Deterministic Validation, Execution & Audit Proof]
  ├─ `StripReasoning` / `StreamingReasoningStripper` (`<think>` / Harmony) + `PromptLeakGuard` (canary, verbatim, VN currency/secret)
  ├─ S9 Citation Binding & Exact Numeric Fidelity (`reliability/validation`)
  ├─ Safe Execution: Commands `C0–C7`, JSON-RPC `execution/mcp`, 4-Layer Read-Only `execution/sqlguard`, DAG `execution/workflow` + `RepairAndUnmarshal`
  └─ S10 Audit Trace (`observability/traces`): `PrecutWhitespace`, JSON-in-string `RedactDeep`, `EnforceTraceBudget` (64KB), `ComputeHints`
```

---

## 2. Kiến Trúc 6 Phase & Feature Map

| Phase | Phạm vi | Thư mục chính | Lệnh kiểm chứng |
| :---: | :--- | :--- | :--- |
| **1** | **Control Kernel** — Contracts, Auth/PKCE, Decimal `*big.Rat`, Policy Default-Deny, Tenant Runtime & Sandbox Overlay | `core/contracts`, `core/auth`, `core/decimal`, `core/policy`, `core/tenant`, `core/tenant/overlay`, `data/normalization`, `intelligence/router` | `go test -count=1 ./core/... ./data/normalization/... ./intelligence/router/...` |
| **2** | **DATA** — Multi-format Ingestion, Job Registry, Entity Resolution, Dedup, Source of Truth | `data/ingestion`, `data/entityresolution`, `data/sourceoftruth` | `go test -count=1 ./data/...` |
| **3** | **DECISION** — Pipeline `S0→S5`, Intent Classification, S4 Knowledge Probe, Deterministic Router | `core/pipeline`, `intelligence/intent`, `intelligence/router` | `go test -count=1 ./core/pipeline/... ./intelligence/intent/...` |
| **4** | **AI Capability (RAG)** — ACL Pre-filter, Hybrid BM25+Vector+Rerank, Calibrator, Boost, Epoch Cache, Parsers, Table Calc | `intelligence/rag` | `go test -count=1 ./intelligence/rag/...` |
| **5** | **CONTROL & PROOF** — Prompt Cache, Failover/Circuit Breaker, Reasoning Strip, Prompt-Leak, Moderation, DLP, S9 Fidelity, S10 Trace Redact/Hints | `intelligence/models`, `reliability/validation`, `observability/traces` | `go test -count=1 ./intelligence/models/... ./reliability/... ./observability/...` |
| **6** | **ACTION & PLATFORM** — Commands `C0–C7`, MCP JSON-RPC, 4-Layer SQL Guard, DAG Workflow, Coalescer/Quota, SSRF Firewall, BYOK Vault, PostgreSQL RLS & HTTP Server | `execution/{commands,mcp,sqlguard,workflow,quota,reports}`, `platform/{pgstore,safenet,keyvault}`, `cmd/eais` | `go test -count=1 ./execution/... ./platform/... ./cmd/eais/...` |

---

## 3. Kiểm Chứng & Chất Lượng Bắt Buộc

```bash
# 1. Static analysis & toàn bộ 44 packages + 4 root gates
go vet ./...
go test -count=1 ./...

# 2. Root architecture & zero-slop gates (<= 350 LOC/prod file, 100% English, vendor-agnostic)
go test -count=1 .

# 3. Bộ E2E tổng hợp (6 Phases + RAG + Mina Flows + 50 Production Case Studies)
go test -v -count=1 ./tenants/workgpt-enterprise/...

# 4. Chạy Live E2E với combo model free (cần cung cấp API keys qua .env.live hoặc OPENROUTER_ENV_FILE)
OPENROUTER_ENV_FILE=/path/to/keys.env ./scripts/run_live_e2e.sh
```

---

## 4. Cấu Hình Môi Trường (ENV — Dev/Prod Parity)

Mọi khác biệt môi trường nằm gọn trong ENV (một code path sản xuất duy nhất):
- `EAIS_ADMIN_DSN` / `EAIS_APP_DSN`: chuỗi kết nối PostgreSQL (vai quản trị chạy migration; vai `eais_app` bị khóa RLS).
- `EAIS_VECTOR_BACKEND`: `array` (mặc định) hoặc `pgvector`.
- `EAIS_TRUSTED_PROXIES`: danh sách CIDR proxy tin cậy cho rate limiting & IP resolution.
- `EAIS_SSO_SIGNING_KEY`: khóa bí mật ký Thin JWT HS256 (bật cụm `/v1/auth/sso/*`).
- `EAIS_TABLE_PREFIX`: tiền tố bảng auth (mặc định `eais_`).
- `EAIS_EMBED_*`, `EAIS_RERANK_*`, `EAIS_ANSWER_*`: cấu hình giao thức, base URL, model và danh sách API key xoay vòng.

---

## 5. Roadmap Tiếp Theo

- [x] **Hoàn tất Đợt 1–4 Clean-Room Rewrite** (6 Phases, `0` prod file > 350 dòng, `0` comment slop, 4/4 root gates PASS).
- [x] **Hoàn tất Rút 100% Value RAG (`C-1`)**: Hybrid BM25 + Vector + Calibrator + Boost + Epoch Cache + DOCX/XLSX/JSON/PDF + Table Calc + Outbound DLP + MCP JSON-RPC + Atomic Upload.
- [x] **Hoàn tất Rút 100% Value Production (`workgpt_master_ragbot`)**: Prompt-Leak + Reasoning Stripper + Moderation, SSRF Firewall + IP Allowlist + Anti-Scan Rate Limiter, BYOK Multi-KEK Vault, 4-Layer Read-Only SQL Guard, Prompt Cache + Failover/BYOKStrict, Turn-Trace Redact/Budget/Hints, Overlay/Versioning, PKCE S256, DAG Workflow + JSON Repair, Coalescer/Quota + 50 Production Case Studies E2E.
- [x] **Hoàn tất Rút 100% Value Advanced RAG (`ragbot_new`)**: Entity-Quota RRF Round-Robin, Auto-Merge Siblings, Modality Boost, Rerank Safety-Net, MMR Diversity + MinKeep, Cliff Filter, Lost-in-the-Middle, Neighbor Window Coalescer, Tier-0 Corpus-Poisoning Sanitizer, Tabular Flood-Cell Cleaner, Chunk Quality/Coverage/Diff, Degeneration + Self-RAG Critique + Cross-Row Misattribution, Sliding-60s TPM Pacer + Complexity Cascade, Tamper-Evident Audit Hash Chain, RAGAS AP@K.
- [x] **Hoàn tất Đợt Multi-Replica Scale & Ops:**
  - Migration RLS [0013_multi_replica_ops.sql](db/migrations/0013_multi_replica_ops.sql) (`eais_ingest_jobs`, `eais_quota_usage`, `eais_tenant_wallets`, `eais_config_versions`, `eais_config_drafts`) & multi-replica store [ops_store.go](platform/pgstore/ops_store.go) + `Store.SearchVectorsTopK` nối `PgVectorBackend`.
  - Production multi-stage [Dockerfile](Dockerfile) + [deploy/docker-compose.prod.yml](deploy/docker-compose.prod.yml) (`pgvector/pgvector:pg17`).
  - Đồng bộ [repo_structure_blueprint.md](repo_structure_blueprint.md) khớp 100% danh sách tệp mới nhất.
