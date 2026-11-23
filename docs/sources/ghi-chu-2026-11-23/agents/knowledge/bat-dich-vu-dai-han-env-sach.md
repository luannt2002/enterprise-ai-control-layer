---
name: bat-dich-vu-dai-han-env-sach
description: Bật dịch vụ chạy lâu (subllm, EAIS, cầu…) từ shell phiên Claude thì tiến trình thừa kế CLAUDE_CODE_* gồm cả CLAUDE_CODE_MESSAGING_TOKEN — phải bật bằng môi trường sạch
metadata:
  type: feedback
---

02/11/2026: điều phối bật `subllm` bằng `setsid nohup bin/subllm` ngay trong shell của phiên → `/proc/<pid>/environ` có 95 biến, trong đó 15 biến `CLAUDE_*` (có `CLAUDE_CODE_MESSAGING_TOKEN`, `CLAUDE_CODE_SESSION_ID`). Audit độc lập làn B bắt được. `eais-ko.sh` không dính vì nó tự bỏ cờ xuất mọi biến rồi soát environ.

**Why:** dịch vụ sống lâu hơn phiên, giữ token của phiên; ai đọc được environ (cùng user, agent khác, log lỗi in env) là có token.

**How to apply:** bật dịch vụ dài hạn bằng `env -i HOME=$HOME PATH=/usr/bin:/bin USER=$USER <lệnh>` (thêm đúng biến dịch vụ cần), rồi kiểm tên biến bằng cách tách `\0` của `/proc/<pid>/environ` (KHÔNG `tr | cut` — dễ in giá trị). Liên quan [[chay-nen-test-bat-pid-dung]], [[cau-zalo-chatbridge-2610]].

Bổ sung 03/11: `env -i ... bash -lc` KHÔNG nạp nvm (node rơi về /usr/bin, PATH không export) → dùng `bash -ilc` để giống terminal thật; soát environ server bằng /proc/<pid>/environ (cẩn thận `pgrep -f` khớp chính lệnh của mình).

Bổ sung 04/11 (sự cố đổi bot thật EAIS 18580): `declare +x` để gỡ cờ xuất, nếu đặt **TRONG MỘT HÀM bash**, sẽ tạo biến *local*, KHÔNG gỡ export của biến toàn cục ⇒ tiến trình thừa kế cả môi trường phiên (CLAUDE_CODE_MESSAGING_TOKEN, SSH_AUTH_SOCK…). Chốt so tên biến sau khi bật đã bắt được. Cách chắc: exec bằng `os.execve(bin, argv, env_dict)` từ một python nhỏ (`exec-sach.py`: đọc tệp TÊN=giá trị) — môi trường đúng tuyệt đối, khoá không lên argv. `os.setsid()` trong tiến trình bash-nền có thể EPERM (đã là trưởng nhóm) ⇒ bọc try/except, nohup lo HUP. **Bật lại dịch vụ thật: giữ tệp env tới khi tiến trình mới đã healthz 200** (04/11 xoá tệp env trước ⇒ lần bật hỏng phải dựng lại env ⇒ bot tắt thêm ~1 phút).
