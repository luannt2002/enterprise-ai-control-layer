---
name: drizzle-push-xoa-bang-that
description: Sự cố 22/08/2026 — pnpm db:push --force xoá 3 bảng + 1 cột trong Competency-Framework; luật rút ra cho mọi lệnh chạm schema DB
metadata: 
  node_type: memory
  type: feedback
  originSessionId: 844c71b2-c819-4a1a-8c33-8cdc17ca9872
  modified: 2026-08-22T11:33:12.713Z
---

**Đừng bao giờ chạy lệnh đồng bộ schema (`drizzle-kit push`, `prisma db push`, `db:setup`) mà chưa xem trước kế hoạch nó sẽ thực thi.** Chạy bản không có `--force`/`--accept-data-loss` để đọc danh sách lệnh, hoặc sinh migration rồi review. Chỉ khi đọc xong mới chạy thật.

**Why:** Ngày 22/08/2026, để thêm 3 index vào Competency-Framework, mình chạy `pnpm db:push --force`. Nó chạy kèm những lệnh mình không hề định:

```
ALTER TABLE "badges" DROP COLUMN "is_active"
DROP TYPE  "public"."exercise_kind"
+ xoá 3 bảng: certificates, exercise_types, workspace_invites
```

Hai tầng nguyên nhân, cả hai có sẵn trong repo trước khi mình đụng vào:
1. `drizzle.config.ts` chỉ khai **1** trong **14** file schema → drizzle coi 13 file còn lại là thừa.
2. Bảng `badges` bị khai **hai lần** cố ý (`schema.ts` thiếu cột, `schema-badges.ts` là bản sao có cột) → drizzle nhìn bản thiếu rồi xoá cột.

Khôi phục được cấu trúc (chạy lại migration) nhưng **dữ liệu trong 2 bảng mất hẳn**. May là DB dev.

Điều đáng nhớ nhất: mình cẩn thận với từng dòng code suốt cả buổi — mỗi bản vá đều gỡ ra chạy lại để chứng minh test bắt được — rồi buông ở đúng chỗ **không có test nào gác**. Test không phủ được lệnh hạ tầng, nên chỗ đó phải bù bằng sự cẩn thận thủ công, không phải bằng thói quen.

**How to apply:**
- Lệnh chạm schema/hạ tầng: luôn có bước xem trước. `--dry`, không cờ, `--plan`, `EXPLAIN` — tuỳ công cụ, nhưng phải có.
- Cờ `--force` / `--yes` / `--accept-data-loss` là tín hiệu DỪNG LẠI ĐỌC, không phải cách vượt qua lời nhắc.
- Trước khi sửa hạ tầng DB, kiểm xem công cụ có nhìn thấy **toàn bộ** lược đồ không. Lược đồ rải nhiều file + config khai thiếu = công cụ sẽ xoá phần nó không thấy.
- Một bảng vật lý phải có **đúng một** định nghĩa. Khai lại ở file khác để "thêm cột mà không sửa file gốc" là cách tạo ra chính lỗi này.
- Báo sự cố ngay và đầy đủ, kể cả phần không khôi phục được. Xem [[tri-dut-diem-khong-fix-tam]].

Chi tiết đầy đủ + cách vá gốc rễ: `Competency-Framework/PLAN-AUDIT-2608.md`, mục "Sự cố 22/08/2026".
Xem thêm [[competency-framework-audit-2608]], [[docs-khong-viet-so-chua-chay]].
