---
name: docs-khong-viet-so-chua-chay
description: "Cấm viết vào tài liệu bất kỳ con số/hành vi Java nào chưa tự chạy ra — đã sai 4 lần liên tiếp theo kiểu 'nghe hợp lý nên viết luôn'"
metadata: 
  node_type: memory
  type: feedback
  originSessionId: f177b8f1-d90b-4d88-ae58-2c4f5ef35e10
  modified: 2026-07-31T07:42:03.139Z
---

Mọi con số, tên file, số dòng, kết quả test, hành vi ngôn ngữ viết vào tài liệu `labs_crm/deep-dives/` **phải đến từ một lệnh đã chạy**. Chưa chạy thì không viết; kiểm không được thì bỏ khẳng định, không đoán.

**Bốn lần đã sai, cùng một kiểu — đúng ngữ pháp, nghe hợp lý, không ai chặn:**

| Đã viết sai | Sự thật (đo bằng máy) |
|---|---|
| `protected` = *"class đó + lớp con"* | **thiếu CẢ PACKAGE** — cùng package không kế thừa vẫn dùng được (`javac` xác nhận). Và lớp con khác package chỉ đụng được qua **chính nó**, `khac.x` → `error: x has protected access` |
| `computeIfAbsent` *"cho phép 2 thread cùng tính 1 khoá"* | **sai** — nó khoá **bin**, cùng khoá hàm tính chạy tối đa 1 lần |
| `@Bean("masterDataSource")` + `@Primary` | code thật `TenantRoutingConfig.java:44` — master **KHÔNG** `@Primary` |
| *"LAZY là mặc định nên giữ"* | LAZY mặc định của **to-many**; `@ManyToOne`/`@OneToOne` mặc định **EAGER** |

**Why:** tài liệu này dạy người **đã quên hết Java** — họ không có nền để phát hiện sai, nên một câu sai được học thuộc rồi mang đi phỏng vấn. Hai lỗi trong số này nằm ở **kiến thức nền nhất** (`protected`, autoboxing) — chỗ tưởng an toàn nhất lại là chỗ viết ẩu nhất, vì "cái này thì chắc chắn biết rồi".

**How to apply:** máy docker-only, không có `java`/`javac`/`psql` trên host — xem [[labs-crm-lab-infra-sự-thật]]. Kiểm nhanh:
- Java thuần (~1,2s): `docker run --rm -v "$PWD":/w -w /w eclipse-temurin:21 java Thu.java`
- Nhiều package: `... eclipse-temurin:21 javac a/X.java b/Y.java`
- Repo: `cd impl && make test M=<Class>` (~40s) · SQL: `docker compose exec -T db psql -U labs -d labs_tenant_default -c "..."`

Với tài liệu nhiều khẳng định, chạy workflow **viết → phản biện đối kháng** (một agent khác cố **bác bỏ** từng lỗi trước khi báo) thay vì tự rà. Liên quan: [[docs-day-lai-tu-dau-khong-cham-diem]]

**Giờ cũng là số (thêm 29/10/2026):** mình đã 2 lần ghi giờ ĐOÁN vào nhật ký changelog EAIS (28/10 và 29/10 — có cả giờ tương lai "14:30" khi máy mới 14:00). Mọi giờ ghi vào nhật ký / báo cáo phải lấy bằng `date` ngay lúc ghi (vd `d=$(date '+%d/%m %H:%M')` rồi chèn biến), hoặc lấy mtime tệp bằng chứng (`stat -c %y`). Không gõ tay giờ.
