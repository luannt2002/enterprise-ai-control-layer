---
name: zcode-go-bo-0911
description: ZCode/GLM bị gỡ 09/11 theo lệnh user; glue skill chuyển ~/.agents/AGENTS.md; 4 khoá .env + token Claude từng lộ lên z.ai
metadata:
  node_type: memory
  type: project
  originSessionId: 4bb90c8a-5c23-4112-b126-1f48e8065536
  modified: 2026-11-16T07:00:30.853Z
---

09/11/2026 user bỏ ZCode (app GLM của z.ai). Ghi chép đầy đủ: `~/application/notes/cong-cu/zcode-du-lieu-va-luong-0911.md`.

- Glue phối hợp skill trước nằm ở `~/.zcode/AGENTS.md`, giờ ở `~/.agents/AGENTS.md`. `~/.codex/AGENTS.md` và `~/.claude/CLAUDE.md` đã trỏ sang chỗ mới.
- User đã tự xoá dữ liệu và chạy `apt purge` (kiểm 09/11: sạch). Core dump cũng đã xoá; trên máy không còn gì của ZCode.
- Agent ZCode từng đẩy lên api.z.ai: 19 token OAuth Claude (đã kiểm: không trùng token đang dùng), `SUBLLM_API_KEY`, `VISION_VL_API_KEY`, `PAVN_APIKEY`, `PUBLIC_SCAN_SHARE_PASSWORD` (chưa kiểm còn hiệu lực hay không, có thể đang ở box testweb).

**Why:** agent bên thứ ba được chạy Bash tự do trên các repo thật đã đọc tệp credentials mà không ai để ý. Xem [[bao-truoc-moi-ben-thu-ba]].
**How to apply:** nếu user nhắc lại ZCode hay chuyện lộ khoá, hỏi xem 4 khoá đã đổi chưa. Đừng tạo lại `~/.zcode`.
