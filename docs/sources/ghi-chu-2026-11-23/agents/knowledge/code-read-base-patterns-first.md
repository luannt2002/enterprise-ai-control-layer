---
name: code-read-base-patterns-first
description: "Trước khi thêm field/entity/query — PHẢI đọc pattern nền sẵn có, đừng đợi user nhắc"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 20f995d8-124c-4dde-bce8-1e1a0dec2a6d
---

User phản hồi: tôi code mà KHÔNG chủ động phát hiện 2 lỗi, phải đợi nhắc — (1) `TenantRegistry` tự viết tay `id/version/createdAt/updatedAt` thay vì `extends BaseEntity`; (2) thêm field connection vào `TenantRegistry` trong khi connection ĐÃ có ở bảng `crm_tenant_datasource_config` (2 nguồn = sai).

**Why:** code chuẩn = phải khớp pattern nền có sẵn, không bolt-on tùy tiện. User kỳ vọng tôi tự phát hiện, không phải đợi nhắc.

**How to apply:** TRƯỚC khi thêm entity/field/query trong CRM Java v2, BẮT BUỘC:
1. Entity mới/sửa → kiểm tra có nên `extends BaseEntity` (platform-level, có id/version/audit, KHÔNG tenant_id) hay `extends TenantEntity` (tenant-scoped, có tenant_id+@Filter). KHÔNG tự viết lại id/version/createdAt/updatedAt.
1b. **CẤM hardcode tên bảng** trong raw SQL (`FROM crm_xxx` literal). `BaseEntity.tableName()` đọc từ `@Table` (1 nguồn); entity khai `public static final String TABLE = "crm_xxx"` + `@Table(name = TABLE)` cho static/JDBC context. Rename = đổi 1 chỗ. (CLAUDE.md §18.3 #11.)
2. Thêm field/luồng → `grep` xem đã có bảng/service/config tương đương chưa (vd connection ở `crm_tenant_datasource_config`, KMS ở `KmsCipherService`). Tránh 2 nguồn sự thật / duplicate.
3. Query → chọn đúng tầng [[crm-query-layer-pattern]]; PredicateBuilder phải extends Base, QueryService extends BaseQueryService.
4. Đọc `documents/module_<X>.md` (luồng legacy) + CLAUDE.md §18/§22 trước khi sửa module — không bỏ tính năng gốc.

"Code đến đâu clean + tối ưu đến đấy; tự phát hiện, đừng đợi nhắc."
