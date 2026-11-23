---
name: application-root-layout
description: "Bố cục ~/application sau đợt dọn gốc 26/10: ghi chú vào notes/<chủ-đề>/, QuânIT ở quanit-docs/; 9 mục 26/10 CHƯA chuyển vì phiên khác đang dùng; dọn = mv -n + sửa memory + sửa routine cùng lúc"
metadata:
  node_type: memory
  type: project
  originSessionId: 4cdc96f5-7e61-4809-9fb5-64e7dc26570a
  modified: 2026-10-26T08:38:18.800Z
---

Ngày 26/10/2026, user yêu cầu dọn gốc `~/application`. Đã chuyển 27 mục `.md`/thư mục vào `notes/{eais,rag,worklogapp,security-innocom,cong-cu,dew}/` và `quanit-docs/nguon/`. Đã xoá 2 bản `z-luannt-learn-ai-with-quan-ai.v0/v1.md` vì trùng từng byte với `opensource/answer/` (git `b32d05d`). Chỉ mục và bảng nguồn → đích (để hoàn tác): `~/application/notes/README.md`.

**CHƯA chuyển (cập nhật 16:50 26/10):** chỉ còn 5 tệp ASIE ở gốc (`z-luannt-26-10-*.md` ×3, `z-luannt-asie-110-features-plan.md`, `z-luannt-asie-clean-golang-plan.md`) — phiên ASIE đang chạy. Mục EAIS/RAG đã về `notes/eais/`, `notes/rag/`; `z-luannt-asie-port-js-reference/` về `notes/asie/` (bản rút giá trị duy nhất của repo JS đã xoá — KHÔNG xoá); `G1-raw.jsonl` đã rút báo cáo rồi xoá. User 16:40: "ai cho để ra ngoài đây?" — KHÔNG BAO GIỜ tạo tệp/thư mục mới ở gốc ~/application, kể cả báo cáo của phiên đang chạy. Khi chuyển: KHÔNG sed đường dẫn bên trong tệp bằng chứng (sổ băm, log, sổ đăng ký) — băm sẽ hỏng; chỉ sửa memory, routine, script, chỉ mục.

**Why:** lúc dọn có 3 phiên Claude khác chạy, 2 phiên đang bận. Chuyển tệp đang dùng sẽ làm gãy phiên đó. Ngoài ra `~/routines/bin/eais/chay-hc.sh` ghi cứng đường dẫn `z-luannt-eais-case-study/`.

**How to apply:**
- Ghi chú hay báo cáo mới thì viết vào `notes/<chủ-đề>/`, không viết ra gốc.
- Khi chuyển nốt, làm cùng lúc ba thứ: `mv -n`, sửa đường dẫn trong memory, sửa routine.
- Trước khi chuyển: kiểm `ls -l /proc/*/cwd`, fd đang mở, `find -lname` (xem [[doi-ten-thu-muc-kiem-symlink]]).
- `catalog.yaml` của EAIS chỉ trỏ tới tệp học QuânIT theo **tên**, không theo đường dẫn.

Liên quan [[eacl-hoc-hieu-mindset-quanit]].
