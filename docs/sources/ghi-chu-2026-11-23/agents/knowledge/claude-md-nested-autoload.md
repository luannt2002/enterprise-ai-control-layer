---
name: claude-md-nested-autoload
description: Tệp tên đúng CLAUDE.md trong thư mục con bị Claude Code tự nạp khi agent đọc tệp ở đó — template phải đặt tên khác (vd CLAUDE.template.md)
metadata:
  node_type: memory
  type: reference
  originSessionId: 06bfd31e-b2b7-48cf-9858-4b2c837b7d63
  modified: 2026-10-13T09:37:57.543Z
---

Đo 13/10/2026 (Claude Code 2.1.296, `claude -p` haiku, phép thử 2 vế): đặt mã canary trong `.claude/skills/x/CLAUDE.md`, agent chỉ Read `note.txt` cùng thư mục → mã xuất hiện trong ngữ cảnh. Đổi tên thành `CLAUDE.template.md` → không xuất hiện.

**How to apply:** template/khung CLAUDE.md chưa điền thì không bao giờ đặt tên `CLAUDE.md` (cũng tránh `CLAUDE.local.md`); dùng `CLAUDE.template.md` hoặc `TEMPLATE.md`. Áp cho [[agent-environment-repo]].
