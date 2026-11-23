---
name: skill-viet-tieng-anh-tu-kich-hoat
description: "Feedback 16/11 — skill dùng chung: tên + thân viết 100% tiếng Anh, tự kích hoạt qua description (không phải gõ slash); sản phẩm skill viết ra vẫn tiếng Việt"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-16T04:09:21.382Z
---

Skill dùng chung cho máy (base): **tên tiếng Anh, thân skill viết 100% tiếng Anh**; phải **tự kích hoạt** như superpowers / code-en-doc-vi, người dùng không phải gõ `/tên-skill`.

**Why:** chủ dự án chốt 16/11/2026 khi tạo `defining-tasks` + `harvesting-logic`: "tên skill dùng tiếng anh + viết bằng tiếng anh… tự ăn trong tất cả quá trình, không cần phải gõ". Mình khuyên 100% thay vì xen kẽ: skill là chỉ dẫn cho máy, tiếng Anh tốn ít token hơn (mô tả nạp mọi phiên), xen kẽ dễ mơ hồ.

**How to apply:**
- `description` bắt đầu "Use when…", chỉ nêu tình huống kích hoạt, được thêm vài cụm tiếng Việt user hay gõ để khớp yêu cầu tiếng Việt (vd. "rút logic", "định nghĩa task").
- Không đặt `disable-model-invocation`. Thêm 1 dòng con trỏ trong `~/.claude/CLAUDE.md` (luôn nạp) để tăng độ chắc.
- Sản phẩm skill viết ra (brief, báo cáo, catalog) vẫn bằng tiếng Việt theo `code-en-doc-vi`; nhãn/heading giữ tiếng Anh nếu script kiểm cần đọc.
- Liên quan [[harvesting-logic-moi-du-an]].
