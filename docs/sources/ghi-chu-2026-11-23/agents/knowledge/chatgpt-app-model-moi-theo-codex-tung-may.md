---
name: chatgpt-app-model-moi-theo-codex-tung-may
description: "ChatGPT desktop Linux (gói chatgpt, thực chất Codex app) — model mới không hiện ở dự án SSH vì codex trên máy từ xa cũ; lệnh chatgpt-update xử lý cả 2 phía"
metadata:
  node_type: memory
  type: project
  originSessionId: 26594d91-2442-405e-87f8-5c0c672f9656
  modified: 2026-10-01T02:40:01.619Z
---

App `chatgpt` (repo apt persistent.oaistatic.com/codex-app-prod) lấy danh sách model qua RPC `model/list` của `codex app-server`. Server OpenAI LỌC model theo version codex (đo 01/10/2026: codex 0.155.0 không nhận gpt-6.1-sol, 0.159.3 nhận). Dự án chạy trên máy SSH (vd 10.0.0.226 = uat-workgpt, user root) dùng codex CỦA MÁY ĐÓ, nên nâng app ở máy local chưa đủ.

Đã tạo `~/.local/bin/chatgpt-update`: một file dùng chung cho desktop (Mint, .deb) và server (Rocky, không có dpkg). Cách gọi: `[--check] [--force] [user@host ...]`. Trên từng máy, lệnh nâng app .deb, nâng codex (lấy version mới nhất từ npm), tắt app-server cũ rồi in danh sách model. Sau đó nó tự gửi chính file mình sang từng máy trong `codex-managed-remote-connections` (file ~/.codex/.codex-global-state.json) và các máy truyền vào tham số, chạy bằng `ssh host 'bash -s -- --local-only'`. Sau khi tắt app-server cũ, app tự nối lại bằng bản mới sau khoảng 5 giây (đã đo). Lệnh KHÔNG tắt app-server nếu có file sessions được ghi trong 3 phút gần nhất (trừ khi có --force). Nó bỏ qua codex đi kèm app ở /usr/lib/chatgpt và daemon có cờ `--managed-daemon`. Nhánh tắt/--force CHƯA test bằng tiến trình giả, vì auto-mode chặn.

**Why:** ngày 01/10/2026 app local đã ở bản mới nhất nhưng ô chat của dự án 226 vẫn không có model mới. Nguyên nhân là app-server 0.155.0 trên 226 đã chạy liên tục từ 18/09.
**How to apply:** khi user báo "app không thấy model mới", hỏi/xem ô chat đang ở dự án nào (local hay SSH) rồi chạy `chatgpt-update --check`. Đừng kết luận "có rồi" chỉ dựa vào models_cache.json ở máy local.

**Cùng gốc — TÀI KHOẢN cũng theo từng máy (đo 02/10/2026):** dự án SSH dùng `~/.codex/auth.json` CỦA MÁY TỪ XA. 226 đăng nhập hiepnh@innocom.vn (prolite), local là hienntt@innocom.vn (plus). Bảng "Usage remaining" ở góc trái chỉ hiện tài khoản local → còn 86% mà chat 226 vẫn báo "hit your usage limit". Kiểm: giải mã JWT trong auth.json ở từng máy (email/plan), và grep `usage_limit_exceeded` + `"primary":{"used_percent"` trong `~/.codex/sessions/**.jsonl` mới nhất trên máy từ xa.
