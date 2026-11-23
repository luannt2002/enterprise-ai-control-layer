---
name: doi-ten-thu-muc-kiem-symlink
description: "Trước khi đổi tên/dời một thư mục, tìm symlink TRỎ VÀO nó bằng find -lname; grep đi xuyên symlink nên không thấy đường đích"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 1ba1a44b-c74c-4a9d-b148-f58af7166a87
  modified: 2026-10-20T06:11:14.121Z
---

Trước khi `mv` một thư mục (repo, cấu hình…), tìm mọi symlink trỏ vào nó: `find ~ -maxdepth 4 -lname '<đường cũ>*'` (và `readlink` từng tệp cấu hình nghi là symlink). Đừng dùng `grep -l <đường> <tệp>` để kiểm: grep đọc NỘI DUNG tệp đích qua symlink, không thấy đường đích của chính symlink.

**Why:** 20/10 (đổi tên agent-cli → dew) tôi `mv opensource/agent-cli opensource/dew` sau khi kiểm bằng grep; `~/.config/agent-cli/crush.json` là symlink tới `<repo>/.crush.json` (nơi khai provider glm, key qua `$(cat $HOME/.config/agent-cli/credentials/glm/key)`) → gãy lặng lẽ, lộ ra lúc smoke `provider "glm" … unavailable`. Sửa: trỏ lại symlink + đổi đường key, có sao lưu; trình cài thêm cảnh báo symlink gãy.

**How to apply:** mọi lệnh đổi tên/dời thư mục hoặc đổi đường dẫn cấu hình: chạy `find -lname` trước, liệt kê, trỏ lại sau; smoke bằng provider thật ngay sau. Liên quan [[agent-cli-v2-final-v3-research]], [[hoan-tac-mutant-bang-ban-sao]].
