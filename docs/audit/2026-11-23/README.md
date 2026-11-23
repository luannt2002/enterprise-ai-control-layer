# HỒ SƠ AUDIT & KIẾN TRÚC AI DOANH NGHIỆP (NGÀY 23/11/2026)

Thư mục này tổng hợp toàn bộ tài liệu kiến trúc, kết quả audit 2 dự án cũ ở `130` (`admin_workgpt_dev` + `ragbot`), đặc tả đồng bộ cơ sở dữ liệu (`uat_workgpt_ai` 160 bảng & `chat-crm` 27 bảng) và lộ trình thực hành **EAIS** — đã loại bỏ 2 repo mã nguồn cũ và các file dump/bí mật (`.env`, `*.sql`, `*.sqlite`).

---

## Cấu trúc thư mục

### 1. [01-kien-truc-va-mindset/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/) — Kiến trúc 7 Trạm AI Doanh nghiệp & Mindset Quân IT
* [STATION_BY_STATION_MASTER_BLUEPRINT.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/STATION_BY_STATION_MASTER_BLUEPRINT.md) — Bản thiết kế tổng thể 7 Trạm (`Data Digestion -> SLM Router -> Hybrid Search -> Context Builder -> MCP Tools -> LLM & Fidelity Guards -> Fine-tuning`).
* [ENTERPRISE_AI_PLAYBOOK.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/ENTERPRISE_AI_PLAYBOOK.md) — Playbook ứng dụng AI thực chiến cho doanh nghiệp.
* [ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md) — 6 Case Study doanh nghiệp & 7 DNA sống còn.
* [UNIVERSAL_AI_BASE_ARCHITECTURE.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/UNIVERSAL_AI_BASE_ARCHITECTURE.md) — Kiến trúc nền tảng AI đa ngành.
* [EAIS_100_PERCENT_FLOW_ANATOMY.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/EAIS_100_PERCENT_FLOW_ANATOMY.md) — Giải phẫu 100% luồng `S0 -> S10` của EAIS.
* [EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/01-kien-truc-va-mindset/EAIS_CONTROL_LAYER_INTEGRATION_PLAN.md) — Kế hoạch tích hợp EAIS vào hệ thống doanh nghiệp.

### 2. [02-audit-2-du-an-cu-130/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/) — Kết quả Audit 2 Dự án Cũ (`admin_workgpt_dev` & `ragbot`)
* [PHAN-TICH-SAU-2-DU-AN-20261123.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/PHAN-TICH-SAU-2-DU-AN-20261123.md) — Phân tích sâu kiến trúc, điểm nghẽn và rủi ro của 2 dự án cũ.
* [README.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/README.md) — Tổng hợp audit gốc.
* [SOAT-PLAYBOOK-TOAN-VAN-20261123.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/SOAT-PLAYBOOK-TOAN-VAN-20261123.md) & [SOAT-LO-TRINH-PLAYBOOK-20261123.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/SOAT-LO-TRINH-PLAYBOOK-20261123.md) — Báo cáo rà soát chéo toàn văn & lộ trình.
* [ghi-chu-goc-20261123/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/02-audit-2-du-an-cu-130/ghi-chu-goc-20261123/) — Toàn bộ log đọc code và ghi chú chi tiết từng module (`w1..w5b`, `r1..r3d`).

### 3. [03-database-va-12-luong/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/03-database-va-12-luong/) — Đặc tả Database `uat_workgpt_ai` (160 bảng) & `chat-crm` (27 bảng)
* [UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/03-database-va-12-luong/UAT_WORKGPT_AI_DATA_DIGESTION_SPEC.md) — Đặc tả tiêu hóa dữ liệu thực tế từ `uat_workgpt_ai`.
* [TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/03-database-va-12-luong/TENANT_DATABASE_12_CONTROL_FLOWS_SPEC.md) — 12 Luồng Kiểm Soát phủ kín 10 phân hệ (`160` bảng).
* [CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/03-database-va-12-luong/CHAT_CRM_VS_LEGACY_SCHEMA_MAPPING_AND_SYNC_SPEC.md) — Mapping bảng–cột, phân tích Gap 2 chiều và quy trình đồng bộ 7 bước giữa `uat_workgpt_ai` và `chat-crm`.

### 4. [04-thuc-hanh-step1-eais/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/04-thuc-hanh-step1-eais/) — Thực hành Step 1 (`Data Digestion`) trên EAIS
* [EAIS_STANDALONE_MASTER_WORKFLOW.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/04-thuc-hanh-step1-eais/EAIS_STANDALONE_MASTER_WORKFLOW.md) — Kiến trúc làm việc độc lập 100% trên `enterprise-ai-control-layer`.
* [STEP1_DATA_DIGESTION_BRIEF.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/04-thuc-hanh-step1-eais/STEP1_DATA_DIGESTION_BRIEF.md) — Đặc tả Khuôn 5 Mục cho Step 1 (`Data Digestion`).
* [STEP1_DATA_DIGESTION_DEEP_DIVE_REPORT.md](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/04-thuc-hanh-step1-eais/STEP1_DATA_DIGESTION_DEEP_DIVE_REPORT.md) — Cẩm nang giải phẫu từng dòng code `Normalize`, `Day+ Flow`, `Entity Resolution`, `Ingestion TR1–TR3`, `Source of Truth`.
* **File code chạy demo thực hành Step 1:** [examples/step1-flow-demo/main.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/examples/step1-flow-demo/main.go)
  ```bash
  cd /home/luannt/application/opensource/enterprise-ai-control-layer
  GOMAXPROCS=2 go run ./examples/step1-flow-demo
  ```

### 5. [scripts/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/scripts/) — Tiện ích xuất & kiểm tra Local DB (không chứa `.env` hay file dump)
* [export_uat_to_local.py](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/scripts/export_uat_to_local.py), [verify_local_db.py](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/scripts/verify_local_db.py), [docker-compose.local-db.yml](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/scripts/docker-compose.local-db.yml), [init_app_role_and_verify.sql](file:///home/luannt/application/opensource/enterprise-ai-control-layer/docs/audit/2026-11-23/scripts/init_app_role_and_verify.sql).
