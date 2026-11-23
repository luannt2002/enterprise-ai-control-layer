---
name: request-economy-429-hai-du-an
description: "Feedback 05/11: spam request / 429 / gọi API lẻ là vấn đề LẶP LẠI của sigforge+ASIE — đụng request ra ngoài thì nạp skill outbound-request-economy, đo số request trước/sau"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 61562eb3-65d7-4e56-b439-7939762b73f4
  modified: 2026-11-05T10:12:36.703Z
---

Mỗi khi viết/sửa/review code gửi request ra ngoài (API/feed bên thứ ba, hoặc tới target) ở sigforge hoặc ASIE: nạp skill local `outbound-request-economy` (có ở cả hai repo, `.claude/skills/`, gitignored/exclude — không lên GitHub). Target thì thêm `smart-scan` của ASIE.

**Why:** user nói 05/11/2026 "vấn đề spam hay call fetch không tối ưu đã gặp nhiều lần rồi". Đo thật hôm đó: enrich 4 công nghệ = 13 request (3N+1), bị 429 vẫn gửi thêm 7 request vào cùng host. Sửa ở tầng gốc `framework/fetch.Client.Do` (giữ host theo Retry-After) + gom EPSS cả lượt → 10 request, 429 → 1 request.

**How to apply:** trước khi code: tra tài liệu chính thức xem có gom lô / bản trọn gói không (GitHub advisories `affects` ≤1000 package; EPSS `cve=` ≤2000 ký tự; endoflife `/api/v1/products/full`). Chứng minh bằng server giả 127.0.0.1 ghi log đếm request + test đếm + mutant. Đề xuất cho ASIE (Retry-After trong hostDistress, gom GitHub advisory, đưa client có ga hãm vào fetch của sigforge) là ĐỀ XUẤT — ASIE đang treo, chưa sửa. Liên quan [[sigforge-repo]], [[asie-port-security-go]].
