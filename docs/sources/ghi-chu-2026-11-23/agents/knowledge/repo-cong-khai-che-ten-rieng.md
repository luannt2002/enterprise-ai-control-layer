---
name: repo-cong-khai-che-ten-rieng
description: "Trước khi push lên repo công khai (vd luannt2002/dew): che IP nội bộ, tên dự án riêng, tên máy, tên routine; chỉ push lên origin của user, không bao giờ lên upstream"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 1ba1a44b-c74c-4a9d-b148-f58af7166a87
  modified: 2026-10-21T07:37:45.574Z
---

Trước mỗi lần push lên repo **công khai** của user (vd `luannt2002/dew`), quét các commit mới (và cả cây) để tìm IP nội bộ (`10.0.x.x`), tên dự án riêng (vd testweb-ai), tên máy (`luannt-pc`), tên routine (`track-N`), tên công ty. Thay bằng chữ trung tính rồi mới push. Commit chưa push thì sửa lại commit; đã push thì thêm commit dọn tên. Không sửa lịch sử đã push (cần force push) nếu user không yêu cầu rõ. Tên model (glm-5.3, qwen3.8) là định danh provider, không phải tên riêng: giữ.

Chỉ push lên `origin` của user (qua SSH alias `github.com-luannt2002`). **Không bao giờ** push lên `upstream` (charmbracelet/crush).

**Why:** 21/10, khi phát hành dew v0.3.0, tệp audit có IP gateway nội bộ và tên dự án testweb-ai. User chọn "che IP + tên dự án rồi push", rồi dặn thêm "đừng để tên gì đặc biệt, changes cho chuẩn hết". Họ cũng nhấn mạnh "main của git tôi thôi, không upstream lên open source".

**How to apply:**
- Chạy `git diff <origin>..main | grep -E '^\+' | grep -E '10\.0\.|<tên dự án>|<tên máy>|track-[0-9]'` trước khi push; số dòng phải là 0.
- Tệp bằng chứng có checksum (vd `SHA256SUMS.json`) thì tính lại checksum sau khi sửa.
- Nhánh cũ còn bản trước khi che: xoá ở local, đừng push.
- Liên quan [[github-luannt2002-vs-luannt-2002]], [[agent-cli-v020-release-push-channel]].

**EAIS 30/10/2026:** mã việc "KO-…" và "D-KO-ANH" (KO = chữ cái đầu tên khách) nằm ở 48 dòng / 17 tệp (cmd/chatbridge/*, cmd/eais/sinh_cau_model_test.go, docs/CHO-QUYET-DINH.md…) + 1 commit message (f83b25a) trong 20 commit CHƯA push (origin/main sạch — đo `git grep 'KO-[0-9A-Z]' origin/main`). Trước khi push: đổi sang mã trung tính (vd "đợt-9", "D-ANH-01") + sửa message bằng rebase trên các commit chưa push; kiểm lại bằng `git grep` + `git log origin/main..HEAD --format=%B | grep KO`.
