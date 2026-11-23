# Luật riêng của máy này (box điều phối) — nạp ở mọi phiên, mọi thư mục

Chủ của các luật về máy. Nguồn gốc: skill `superpower` §1, §5, §6, `~/AGENTS.md`, memory (chuyển về đây ngày 16/11/2026).

## Tài nguyên — box dùng chung, khoảng 10 app pm2 đang phục vụ thật
- CPU i7-8750H, 6 nhân / 12 luồng; RAM 15,5 GiB (đo `lscpu`, `free` ngày 16/11).
- Tối đa **3 phiên claude** cùng lúc. Mở thêm khi `free -m` cột **available** ≥ 2500MB. Không dùng cột `free`: nó không tính cache thu hồi được nên luôn thấp.
- Việc nặng chạy **một lệnh một lúc**:
  - Go: `GOMAXPROCS=2 go <lệnh>`, build và test thêm `-p 2`;
  - jest: `npx jest <đường-dẫn> --maxWorkers=2 --coverage=false`, không dùng `npm test` (là `jest --coverage`);
  - repo nào có luật jest hoặc Go riêng thì theo luật trong `.claude/rules/` của repo đó.
- Subagent có chạy build hoặc test thì tính vào trần việc nặng ở trên.
- **Một người ghi** trên một repo → sửa thẳng cây làm việc chính, để chủ máy xem được `git diff` trong IDE. **Từ hai người ghi song song** trên cùng repo → mỗi người một worktree, hoặc đo trước là các bên không chung tệp nào.

## Chạy không người trực (`claude -p`, routine)
- Prompt dài đi qua **STDIN**, không qua argv (giới hạn 128KB mỗi tham số; đã chết một lần: prompt 180KB, rc=126, chết trong 0 giây).
- Giới hạn tool bằng **danh sách cho phép** (`--allowedTools`). Muốn giới hạn còn giữ sau khi resume thì dùng `--agent <tên>`: đo 16/11, `--disallowedTools` bị mất khi resume, còn `--agent` được giữ.
- Ở chế độ `dontAsk`, Bash bị chặn với đường dẫn **ngoài thư mục chạy**. Cần đọc thư mục nào thì thêm `--add-dir <thư mục>` (đo 16/11).
- Tool `Skill` chạy được dù không có trong danh sách cho phép (đo 16/11).
- `claude --bg` từ chối thư mục chưa được tin cậy, nên không dùng nó cho việc không người trực.
- **Không bao giờ đặt `--max-budget-usd`**: nó không bảo vệ gì, chỉ cắt ngang việc đang chạy. Chốt an toàn thật là timeout + danh sách cho phép.
- `rc=0` không có nghĩa là xong. Lượt chạy dưới 60 giây thì đọc log trước khi báo; bị giết vì hết giờ thì báo đúng là "hết giờ".
- Không đổi cờ dòng lệnh giữa các lượt, vì đổi là phá cache.
- Mở dịch vụ chạy lâu từ một phiên Claude: dùng `env -i HOME=… PATH=…` để tiến trình không thừa kế biến `CLAUDE_*`.

## GitLab CE ~11.6 (git.innocom.vn) — đã xác minh trên máy này
- Dùng tiền tố `WIP:`, **không** dùng `Draft:` (`Draft:` có từ 13.2; ở đây nó không chặn gì).
- Không có Approvals API, không CODEOWNERS bắt buộc, không merge queue.
- CI chỉ hiểu `only:`/`except:`, không hiểu `rules:` (có từ 12.3).
- Không có Project Access Token, chỉ có PAT. **Ba vai dùng ba token khác nhau**: agent viết code (tạo MR) · người review (resolve thread, bỏ `WIP:`) · routine merge (chỉ `PUT …/merge`). Dùng chung một token thì vẫn tự merge được bài mình viết.
- Cổng phía server: còn `WIP:` → 405 · thread chưa resolve → 405 · pipeline chưa xanh → 405 · `sha` sai → 409.

## Dây chuyền tới merge trên máy này
1. Plan (brief theo skill `defining-tasks`).
2. Người duyệt plan.
3. Code trên nhánh; người thi hành **được phản biện** plan.
4. Verify bằng lệnh.
5. Commit nhỏ. Luật `ask` trong `~/.claude/settings.json` bắt người duyệt.
6. Push nhánh.
7. MR `WIP: …`, tối đa 2 MR mỗi ngày làm việc; bằng chứng (lệnh, kết quả nguyên văn, cách tái hiện) nằm trong description.
8. Soát độc lập bằng `claude -p --agent reviewer`, chụp vân tay repo trước và sau (skill `delegating-work`).
9. **Người approve**: resolve thread, bỏ `WIP:`. Đây là ranh giới máy không được vượt.
10. Merge kèm `sha=`.

Tắc ở bước merge vì thiếu quyền thì không chặn các bước trước: chạy tới bước mở MR rồi dừng đúng đó và báo lại.

## Routine (ngủ từ 09/10/2026)
- Tài liệu cỗ máy: `~/routines/FLOW-TU-DONG.md` (trước là skill `flow-tu-dong`). Runner: `routines/bin/run-routine.sh <tên>`.
- Chỉ nhận việc đủ 3 điều: máy móc · kiểm được · vô tận. Feature work không bao giờ là routine.

## Dự án ở xa
- testweb-ai chạy trên box 10.0.0.226 (`ssh test-web-10.0.0.226`). Claude ở đó **không thấy** `~/.claude` của máy này.
- Luật chung phải được chép xuống `<repo>/.claude/` của dự án. Bản ở đó là **bản sao**; nguồn chuẩn luôn ở máy này.
- CLAUDE.md của dự án ở xa phải tuyên bố bỏ qua phạm vi chung của box lạ, liệt kê đích danh. Không dọn phạm vi chung của box lạ.
- `10.0.1.160` là **máy test** (chủ máy xác nhận 23/11). PostgreSQL ở đó chứa các DB UAT và dev của WorkGPT, ABMS, worklog… Lộ mật khẩu của máy này không phải sự cố cần thu hồi. Dù vậy, vẫn không in mật khẩu ra và không đưa nó lên repo công khai. EAIS từ chối vai superuser, nên muốn cắm DB này vào EAIS phải dùng một vai thường.

## Bí mật
- Khoá API chỉ nằm trong `.env` (quyền 600): không log, không commit, không chép đi.
- `routines/chat.env` (quyền 600) chứa WEBHOOK_KEY và OWNER_ID.

## Bản đồ máy (chuyển từ ~/AGENTS.md ngày 16/11/2026; home không phải nơi làm việc)
- `~/application/`: thư mục chứa các repo dự án (không phải nơi làm việc). Mở phiên **trong** từng repo. Git repo ở tầng này (kiểm 16/11): `chat-crm/`, `agent-environment/`, `learn_claudecode/`, `zalo-api-unofficial/`, `zalo.workgpt.ai/`, `zalo/`; repo mã nguồn ở `opensource/`.
- `~/application/agent-environment/`: bộ cài khung BASE đa công cụ; đọc `setup.md`. `~/application/notes/<chủ-đề>/`: ghi chú, báo cáo (không phải repo).
- `~/routines/`: cỗ máy routine, ngủ từ 09/10/2026; tài liệu `~/routines/FLOW-TU-DONG.md`; `~/routines/registry/projects.yaml` là nguồn sự thật "dự án X ở đâu, chạy lệnh gì".
- `~/testweb-lab/`: lab pentest local. `~/bin/`: tiện ích (`model-bench`, `qwen-multi`, `ssh-home`). `~/tools/`: apktool, jadx, uber-apk-signer.
- Skill lấy từ superpowers: bản phân phối chọn lọc trong `agent-environment/adapted/skills/` (nguồn, commit gốc ở `upstream.lock`); không còn vendor, plugin hay `update-skills.sh` (dời vào backup 17/11/2026). Fork cá nhân `luannt2002/superpowers` (`~/application/opensource/superpowers`) chỉ để đọc và thử; xem upstream đổi gì: `bash setup.sh check --upstream`.
- `/application/zalo` thuộc root: không ghi được memory vào đó (memory của nó đang ở lưu trữ, cần quyền mới dời về).
