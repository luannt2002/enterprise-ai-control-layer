---
name: hoc-bang-lab-khong-hoc-viet-test
description: User từ chối tuần dạy viết test (JUnit/Mockito) trong roadmap ôn phỏng vấn — chính họ là người test bằng cách lab và phá code
metadata: 
  node_type: memory
  type: feedback
  originSessionId: b5e1c2ab-8ee6-480d-a562-7f6c1448c58d
  modified: 2026-07-30T03:54:22.350Z
---

Trong roadmap ôn phỏng vấn ở `learn_system_desgin/labs_crm/deep-dives/`, **KHÔNG đề xuất tuần dạy viết test** (JUnit/Mockito/@SpringBootTest). Cũng đã **bỏ hoàn toàn MongoDB** — dồn hết vào Postgres sâu + báo cáo xuyên bảng.

**Why:** user nói *"test chính là tôi nè, tôi sẽ labs để tôi hiểu code nè"*. Repo đã có **463 test chạy được** — vai trò của test trong lộ trình là **công cụ để chạy và PHÁ**, không phải môn học. Học viết test suite là thêm một lớp lý thuyết, ngược với mindset đã chốt: learning by doing, đọc là nguồn học BẬC 4.

**How to apply:** 4 tuần đệm T30–33 dồn vào **báo cáo nâng cao** (dựng lại `query-builder.service.ts` 1.609 dòng + `pivot-transformer.service.ts` 1.403 dòng của ABMS TS bằng Java) + giữ 2 tuần đệm thật. Tầng T3 cũ (đối chiếu MongoDB) đổi thành **T3 Postgres sâu**. Xem [[crm-be-fill-100-plan]] và [[interview-prep-scope-mid]].
