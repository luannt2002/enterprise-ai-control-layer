---
name: fetch-truoc-khi-ket-luan-server
description: "Chỉ kết luận 'commit chưa có trên server' sau git fetch; 23/11/2026 có 2 báo động nhầm (testweb-ai, zca-js). xoa_duoc.py tự báo LOI khi còn nhánh server chưa tải mà có commit chưa chứng minh; test ở backup-doi-may."
metadata:
  node_type: memory
  type: feedback
  originSessionId: 54411838-dcf5-458a-92ca-7cb7f6adf668
  modified: 2026-11-23T06:30:00.000Z
---

`git ls-remote` cho biết sha mới nhất của server, nhưng muốn chứng minh một commit local "có trên server" thì sha của server phải có sẵn ở máy để đi ngược lịch sử. Máy chưa fetch thì commit nằm dưới nhánh server mới bị coi là "chưa lên server". Đó là báo động giả.

**Why:** Ngày 23/11/2026, lúc chấm repo xoá được hay chưa để dọn máy trước khi cài lại, có hai lần báo "chưa lên server":
- testweb-ai;
- zca-js, báo 16 commit, nhưng chúng nằm dưới nhánh `justkem/dev` của server mà máy chưa tải về.
Cả hai đều hết sau `git fetch`.

**How to apply:**
- Trước khi kết luận repo "còn riêng" (CON-RIENG) hay "commit chưa push", chạy `git fetch --all` rồi chấm lại.
- `~/backup-doi-may-20261118/xoa_duoc.py` đã tự ép luật này (sửa 23/11):
  - còn nhánh `refs/heads/*` hay `HEAD` của server chưa có ở máy, **mà** có commit hoặc worktree chưa chứng minh được, thì `KET: LOI` kèm câu nhắc fetch;
  - mọi thứ đã chứng minh xong thì nhánh lạ chưa fetch không làm đổi kết luận, chỉ in một dòng thông tin;
  - không xét `refs/pull/*`, `refs/merge-requests/*`, vì `git fetch` mặc định không tải chúng.
- Test: `bash ~/backup-doi-may-20261118/test_xoa_duoc_fetch.sh <xoa_duoc.py> <thư mục nháp mới>`. Có 4 ca:
  - T1 (neg): chưa fetch thì ra LOI;
  - T2: sau fetch thì ra XOA-DUOC*;
  - T4 (guard): nhánh lạ chưa fetch thì vẫn ra XOA-DUOC*;
  - T3 (guard): commit chưa push thì ra CON-RIENG.
- Bằng chứng của test: bản cũ đỏ ở T1; hai đột biến làm đỏ T1 và T4; guard trên `superpowers` và `agent-environment` cho cùng kết luận với bản cũ.
- Liên quan [[tri-dut-diem-khong-fix-tam]], [[doi-ten-thu-muc-kiem-symlink]].
