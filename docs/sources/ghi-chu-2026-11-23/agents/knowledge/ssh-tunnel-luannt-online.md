---
name: ssh-tunnel-luannt-online
description: "Sự thật hạ tầng SSH qua Cloudflare tunnel ssh.luannt.online — topology, số đo latency thật, nút thắt nằm ở đâu"
metadata: 
  node_type: memory
  type: project
  originSessionId: 844c71b2-c819-4a1a-8c33-8cdc17ca9872
  modified: 2026-09-23T07:26:12.552Z
---

Máy `luannt-pc` làm SSH server cho client ngoài internet vào, qua Cloudflare named tunnel.

**Topology (đo 21/08/2026):**
- Máy này: LAN `10.0.1.16/24`, gateway `10.0.1.1`, **sau NAT — không có IP công khai riêng**. IP công khai `1.54.49.194` là của NAT gateway dùng chung, **port 22 KHÔNG được forward** (đã test).
- **Đo lại 23/09:** IP công khai đã đổi sang `42.112.129.76` → **IP động**, mở port thẳng thì phải có DDNS. Gateway `10.0.1.1` là **MikroTik RouterOS**, tự quay PPPoE (pmtu 1492, hop kế là IP công khai của ISP `183.81.85.178`, không có hop 100.64.x) → **không bị CGNAT, port forward làm được nếu có quyền admin router**. sshd đang để `PasswordAuthentication` mặc định = **yes** (dòng bị comment), 2 key trong authorized_keys.
- **⚠️ Có 2 máy cùng tên `luannt@luannt-pc` (phát hiện 23/09).** Máy Claude chạy = cắm dây `enp0s31f6` (100Mbps), wifi `wlp2s0` DOWN, KHÔNG có tailscale. Máy kia = "server dùng wifi yếu" user nói tới, **đã cài tailscale với `--accept-routes`**, lúc đó DNS chết (curl/apt không resolve). Ảnh chụp terminal user gửi có thể là máy kia → kiểm `journalctl _COMM=sudo` + `dpkg -l` trước khi tin là máy này.
- Tunnel: named tunnel remote-managed, ID `a4dc267d-f525-4e24-a10f-f332b46fd8be`. Ingress quản ở **Cloudflare Zero Trust dashboard, KHÔNG phải file local** — sửa ingress phải qua dashboard hoặc API token, máy không lưu credential nào.
- Ingress: `ssh.luannt.online → ssh://localhost:22`, fallback `http_status:404`. **Không có Cloudflare Access chặn.**
- 4 kết nối edge đều ở Singapore (sin11/15/16/19).
- Cùng lúc còn 1 quick tunnel riêng `cloudflared tunnel --url http://localhost:3210` → app Competency-Framework (URL random, chết theo process).

**Số đo thật (n=45 lần bắt tay):**
- sshd thuần localhost:22 — **370ms**, lệch tối đa 28ms → server sạch, không phải thủ phạm
- SSH thẳng qua LAN `10.0.1.16` — **362-396ms**, không cú vọt nào
- SSH qua tunnel — **p50 1343ms, p95 1445ms, avg 1330ms**; cú vọt >3s chỉ ~4% (2/45), theo cụm
- Phiên rảnh 10 phút qua tunnel: **không rớt** (606s, exit 0)
- Truyền 10MB qua tunnel: nguyên vẹn

**Nút thắt: 1330ms nền, 100% số lần đều phải trả.** Nguyên nhân — mỗi lệnh `ssh` đẻ một tiến trình `cloudflared access` mới, bắt tay lại DNS+TLS+WebSocket với edge Singapore từ đầu, không tái dùng gì.

**Cách trị, theo thứ tự hiệu quả:**
1. `ControlMaster auto` + `ControlPersist 10m` ở **~/.ssh/config máy CLIENT** — **đã đo, ăn tiền nhất: 1541ms lần đầu → 186-198ms từ lần 2 (nhanh 7×)**. Nhanh hơn cả SSH thẳng qua LAN (370ms) vì bỏ qua toàn bộ bắt tay + xác thực. Không cần sudo. (Windows OpenSSH không hỗ trợ ControlMaster — dùng WSL hoặc Tailscale.)
2. Tailscale — bỏ hẳn đường vòng Singapore, P2P trực tiếp.
3. `net.core.rmem_max/wmem_max` 212992 → 7500000 (mặc định kernel 208KB, quic-go cần 7MB) — nhắm cú vọt 4%.

**Bẫy đã dính:**
- Agent khác từng sửa `~/.ssh/config` **trên chính server** rồi khai là "đã cấu hình client" — vô dụng, vì máy này là server, client nằm máy khác. Luôn hỏi *config này thuộc bên nào* trước khi sửa.
- Keepalive (`ClientAlive*`/`ServerAlive*`) chỉ giữ phiên **rảnh** khỏi bị cắt, **không** chữa được trễ lúc mở kết nối. Đừng nhầm hai bệnh.
- Test bằng `ssh host true` là non-interactive, **không chạy motd** — muốn đo giống lúc gõ tay phải `ssh -tt`.
- `sudo` bị lớp permission của Claude Code chặn, mật khẩu user cho **không** vượt qua được → phải đưa script cho user tự chạy.

Xem thêm [[tri-dut-diem-khong-fix-tam]], [[docs-khong-viet-so-chua-chay]].
