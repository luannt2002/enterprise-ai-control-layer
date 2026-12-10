# EAIS — Enterprise AI Integration & Control Layer

EAIS là **lớp kiểm soát và tích hợp AI doanh nghiệp** xây trên 3 trụ cột **DATA — DECISION — ACTION**. Mọi số liệu, phân quyền, trạng thái và kiểm chứng đầu ra được thực thi bằng **code tất định (deterministic)**; LLM/RAG chỉ chạy ở các mắt xích xử lý ngôn ngữ có kiểm soát.

## Kiến trúc 6 Phase & Feature Map

| Phase | Phạm vi | Thư mục chính | Lệnh kiểm chứng |
| :---: | :--- | :--- | :--- |
| **1** | **Control Kernel** — Hợp đồng dữ liệu, SSO Thin JWT (`bcrypt`), Policy Default-Deny, Tenant Runtime YAML | `core/contracts`, `core/auth`, `core/decimal`, `core/policy`, `core/tenant`, `data/normalization`, `intelligence/router` | `go test -count=1 ./core/... ./data/normalization/... ./intelligence/router/...` |
| **2** | **DATA** — Data Digestion (CSV/Excel/JSON/Zalo/PDF), Entity Resolution, Dedup, Source of Truth | `data/ingestion`, `data/entityresolution`, `data/sourceoftruth` | `go test -count=1 ./data/...` |
| **3** | **DECISION** — Pipeline `S0→S5`, Intent Classification, S4 Knowledge Probe, Deterministic Router | `core/pipeline`, `intelligence/intent`, `intelligence/router` | `go test -count=1 ./core/pipeline/... ./intelligence/intent/...` |
| **4** | **AI Capability (RAG)** — Lọc Tenant/ACL/Version trước chấm điểm, Hybrid IDF + Vector + Rerank (`S6→S7`) | `intelligence/rag` | `go test -count=1 ./intelligence/rag/...` |
| **5** | **CONTROL & PROOF** — Sinh câu `S8`, Cổng kiểm số/trích dẫn `S9`, Vết `S10` & Sanitize bí mật | `intelligence/models`, `reliability/validation`, `observability/traces` | `go test -count=1 ./intelligence/models/... ./reliability/... ./observability/...` |
| **6** | **ACTION & PLATFORM** — Commands `C0–C7`, PostgreSQL RLS (`eais_app`), HTTP Server & CLI | `execution/commands`, `platform/pgstore`, `cmd/eais` | `go test -count=1 ./execution/... ./platform/... ./cmd/eais/...` |

## Kiểm chứng nhanh

```bash
go vet ./...
go test -count=1 ./...
```

## Cấu hình môi trường (ENV — Dev/Prod Parity)

Mọi khác biệt môi trường nằm gọn trong ENV (không rẽ nhánh tính năng theo dev/prod):
- `EAIS_ADMIN_DSN` / `EAIS_APP_DSN`: chuỗi kết nối PostgreSQL (vai quản trị chạy migration; vai `eais_app` bị khóa RLS).
- `EAIS_SSO_SIGNING_KEY`: khóa bí mật ký Thin JWT HS256 (bật cụm `/v1/auth/sso/*`).
- `EAIS_TABLE_PREFIX`: tiền tố bảng auth (mặc định `eais_`).
