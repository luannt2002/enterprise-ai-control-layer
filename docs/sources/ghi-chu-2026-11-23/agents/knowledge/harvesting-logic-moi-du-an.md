---
name: harvesting-logic-moi-du-an
description: "Feedback 16/11 — mọi phiên/dự án phải có mindset rút logic từ các bước Claude Code đã làm (skill harvesting-logic) và định nghĩa task 5 phần (defining-tasks); skill tự kích hoạt, đo bằng dòng Skills invoked"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-16T04:09:14.918Z
---

Chủ dự án yêu cầu 16/11/2026: tận dụng lúc làm việc với Claude Code — rút logic **từng bước** Claude Code đã làm thành tri thức cho **từng dự án**, kèm mindset định nghĩa task 5 phần; hai skill dùng chung cho cả máy, **tự ăn trong mọi quá trình, không cần gõ lệnh**, "tất cả đều có mindset này", và phải **chứng minh được** là skill thật sự được dùng.

**Why:** muốn sau này khi tạo plan, tạo luồng thì đã có sẵn logic rút từ việc thật + phạm vi rõ cho từng task; skill gốc `logic-harvester` (testweb-ai) chỉ sống trong một repo.

**How to apply:**
- Cuối mỗi việc nhiều bước: quick check 3 câu của `harvesting-logic` (bước lặp lại? mẫu lỗi→sửa? thiếu năng lực sản phẩm?). Không có gì → ghi `Harvest: nothing reusable` trong báo cáo; có → rút bằng `python3 -I ~/.claude/skills/harvesting-logic/extract_steps.py --latest --subagents`.
- Nơi ghi trên box này: `~/application/notes/<dự-án>/harvest/` (`catalog.md` + `runs/`), theo [[application-root-layout]]; không commit.
- Đầu việc ở dự án đã có catalog → tra catalog trước khi làm tay.
- Đo skill có được dùng: dòng "Skills invoked" của `extract_steps.py` (đếm lệnh `Skill` trong transcript). Con trỏ "TRƯỚC/SAU khi làm" nằm trong `~/.claude/CLAUDE.md` mục Bộ skill.
- Liên quan [[brief-agent-khuon-5-muc]] · [[skill-viet-tieng-anh-tu-kich-hoat]] · [[agent-environment-repo]].
