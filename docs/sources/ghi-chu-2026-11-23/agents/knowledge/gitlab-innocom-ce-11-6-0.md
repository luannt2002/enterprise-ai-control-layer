---
name: gitlab-innocom-ce-11-6-0
description: git.innocom.vn chạy GitLab CE 11.6.0 (đo 23/10/2026) — cách đo không cần token và hệ quả bảo mật
metadata:
  node_type: memory
  type: reference
  originSessionId: 61562eb3-65d7-4e56-b439-7939762b73f4
  modified: 2026-10-23T01:44:50.790Z
---

git.innocom.vn = GitLab **Community Edition 11.6.0** (phát hành 22/12/2018), đo 23/10/2026.

**Cách đo không cần token:** `curl -sk https://git.innocom.vn/help` (200 không đăng nhập) → `gon.revision="075f960"`; `/api/v4/version` trả 401. Revision 075f960 = commit "Update VERSION to 11.6.0" trong mirror `gitlabhq/gitlabhq`, và `compare v11.6.0...075f960` = identical. Bản patch 11.6.x sau sẽ có revision khác nên đây đúng 11.6.0.

**Hệ quả:** CVE-2026-110264 (RCE không đăng nhập, CVSS 10, ảnh hưởng mọi bản từ 7.0 đến trước 18.11.13/19.x) áp dụng; máy cách bản vá ~7 năm và phải đi qua các upgrade stop bắt buộc. Chưa ai nâng cấp/hạn chế truy cập tính đến lúc ghi.

**Why:** người dùng hỏi kiểm version server này nhiều lần (cron CVE); đo lại bằng `gon.revision` nhanh hơn xin PAT.
**How to apply:** nếu hỏi lại, chạy lại lệnh trên để so revision; đừng suy từ bảng CVE bên thứ ba (script gitlab_version_check.sh dùng bảng chưa xác nhận).
