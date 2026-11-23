---
name: github-luannt2002-vs-luannt-2002
description: Hai tài khoản GitHub luannt2002 và luannt-2002; push repo luannt2002 qua alias SSH github.com-luannt2002; thử khoá phải cô lập -F /dev/null kẻo config đè
metadata:
  node_type: memory
  type: reference
  originSessionId: 06bfd31e-b2b7-48cf-9858-4b2c837b7d63
  modified: 2026-10-13T09:40:55.452Z
---

Đo 13/10/2026:
- `luannt2002` (id 336114727, email luannt.it2002@gmail.com) và `luannt-2002` (id 266108353) là **hai tài khoản khác nhau**.
- Khoá `~/.ssh/id_ed25519_luannt_it2002` → **luannt2002**. Alias `Host github.com-luannt2002` trong `~/.ssh/config` đúng: remote dạng `git@github.com-luannt2002:luannt2002/<repo>.git`.
- `ssh git@github.com` (host trần) dùng khoá `id_ed25519_luannt_devops` → luannt-2002.
- Máy không có `gh`, git không có credential helper → HTTPS push không chạy được; dùng SSH alias.

**Bẫy đã mắc:** `ssh -T -i <khoá> git@github.com` KHÔNG cô lập được khoá — config khai sẵn khoá devops cho github.com nên mọi lần thử đều ra luannt-2002, suýt kết luận sai. Muốn biết khoá thuộc tài khoản nào: `SSH_AUTH_SOCK= ssh -F /dev/null -o IdentitiesOnly=yes -o IdentityAgent=none -i <khoá> -T git@github.com`.

**Bẫy danh tính commit (đo 24/10/2026):** `~/.gitconfig` toàn cục đặt `luannt <luannt.devops@gmail.com>` = tài khoản luannt-2002. Repo
luannt2002 không đặt danh tính riêng nên 142 commit vNext lấy nhầm email devops (lịch sử 676 commit đều là luannt.it2002@gmail.com) —
phát hiện ở bước quét trước push, viết lại bằng `git filter-branch --env-filter` trên dải chưa đẩy (cây giữ nguyên, kiểm từng cặp), rồi
đặt `git config user.email luannt.it2002@gmail.com` RIÊNG cho repo enterprise-ai-control-layer. Trước khi push repo luannt2002 khác: kiểm
`git log --format=%ae <mốc>..HEAD | sort -u` khớp lịch sử.
