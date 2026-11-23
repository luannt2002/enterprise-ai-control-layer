---
name: brief-agent-khuon-5-muc
description: "Feedback 10/11 — mọi task, mọi step VÀ mọi prompt giao agent viết theo khuôn 5 mục (User story/Pre-condition/AC/DoD/Description+5.1 Diagram); có tệp khuôn + script kiểm"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 61562eb3-65d7-4e56-b439-7939762b73f4
  modified: 2026-11-16T04:09:03.176Z
---

Mọi task, mọi bước (step) và mọi prompt giao agent phải định nghĩa theo khuôn 5 mục:
1. User story
2. Pre-condition (quyền và điều kiện trước — ví dụ chủ dự án đưa: "cấp quyền admin, đăng nhập mới sử dụng được")
3. Acceptance criteria
4. Definition of Done
5. Description (Request & Spec), kèm 5.1 Diagram (work flow)

**Why:** chủ dự án nói ngày 10/11/2026, trong dự án sigforge: "định nghĩa step, task như này rõ ràng thì mức độ làm quá, hay không rõ ràng của task nó lại được tốt hơn. cứ như này gắn vào luồng viết prompt, làm tasks để start nó có cái scope làm thôi, dừng có làm ngu". Trong cùng ngày họ đã đòi khuôn này nhiều lần cho spec task; lần này mở rộng sang chính prompt giao agent.

**How to apply:**
- Brief giao agent là MỘT tệp md tự chứa theo khuôn. Ở sigforge: khuôn `notes/sigforge/cong-cu/khuon-brief-5-muc.md`, brief lưu ở `notes/sigforge/briefs/<task>-<lượt>.md`.
- Chạy `kiem_brief.py` trên brief, phải ra rc=0 mới giao. Prompt giao chỉ trỏ tới tệp brief.
- Mục 5 luôn có "Tệp được phép" và "Không làm". Thứ gì không có trong brief thì agent không làm, chỉ ghi vào phần trả về.
- **Từ 16/11/2026 khuôn này là skill dùng chung cả máy: `defining-tasks`** (`~/.claude/skills/defining-tasks/`: `task-template.md` + `check_task.py`, có `--self-test`; nguồn ở agent-environment `base/skills/`). Dự án mới dùng skill này, không chép khuôn sigforge nữa. Việc vặt = 5 dòng trong câu trả lời; còn lại = tệp brief qua `check_task.py` rc=0.
- Cổng mới chặt hơn `kiem_brief.py`: bắt buộc dòng `If unmet` / "Nếu không đủ" ở Pre-condition và ít nhất 1 dòng AC đánh dấu `(neg)` / `(âm)`. Đo 16/11: 3 brief sigforge cũ đều trượt đúng 2 điểm này. sigforge vẫn giữ `kiem_brief.py` riêng.

Liên quan: [[giao-agent-mot-tep-md-tu-lam]] · [[khong-tu-mo-rong-pham-vi]] · [[cham-2-lop-dat-khong-dat]]
