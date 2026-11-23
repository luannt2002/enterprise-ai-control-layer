---
name: eais-pg-mot-db-khong-tao-moi
description: Feedback 30/10 — EAIS dùng đúng container Postgres eais-pg sẵn có, KHÔNG tạo DB mới cho test (eais_b/c/d…); cổng test chạy trên DB mặc định `eais`; tenant thật ở `eais_ko`
metadata:
  type: feedback
---

Chủ dự án (30/10/2026): "dùng chính cái db postgres đó, đừng tạo thêm db mới, clear cái tạo ra để test".

Đã dọn 30/10: xoá eais_b (252 MB), eais_c (1,2 GB), eais_d, eais_c_u1_* + 54 vai `kb_thu_*` và 1 bảng test rò (do `platform/pgstore/knowledge_sql_test.go` rò mỗi lượt) ⇒ container eais-pg 914 MiB → 254 MiB. Còn lại: DB `eais` (mặc định của repo, dùng cho cổng test) và `eais_ko` (tenant thật — sao lưu ở GÓI/sao-luu-db/).

**Why:** container dev chung 1 GiB RAM trên tmpfs; DB test phình làm nó sát trần, đe doạ DB tenant thật.
**How to apply:** chạy `scripts/cong/cong.sh <cây> <ra> eais` (DB mặc định), không truyền tên DB mới; EAIS phụ cho mock / đo dùng lại DB `eais` hoặc hỏi trước; sau mỗi đợt kiểm `SELECT datname FROM pg_database` và vai `kb_thu_*` rò, dọn ngay. Liên quan [[eais-audit-3010]], [[cau-zalo-chatbridge-2610]].
