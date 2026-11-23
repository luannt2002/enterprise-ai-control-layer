---
name: github-push-protection-test-secret-fixtures
description: Repo bảo mật công khai — fixture secret giả trong test làm GitHub push-protection chặn; cách xử nhanh
metadata:
  node_type: memory
  type: feedback
  originSessionId: 61562eb3-65d7-4e56-b439-7939762b73f4
  modified: 2026-11-05T03:40:21.871Z
---

Repo scanner bảo mật (ASIE, secret-detector) có fixture test chứa secret GIẢ nhưng ĐÚNG ĐỊNH DẠNG (sk_live_/glpat-/ghp_/AIzaSy/sk-ant-/hooks.slack.com/services/…) để kiểm detector bắt. GitHub **push-protection** quét text tĩnh → CHẶN push dù không phải secret thật. Gặp 05/11 khi push ASIE v0.1.0.

**Why:** scrub của mình tìm TÊN nội bộ, không bắt PATTERN-secret → GitHub là backstop đúng vai. Và secret nằm TRONG commit nên không thể chỉ thêm commit vá — phải viết lại history.

**How to apply (user chốt 05/11 — ưu tiên cái này hơn bấm allow từng URL):**
- KHÔNG mặc định bypass bằng URL "allow secret" (trang cảnh báo "risks exposure"; reset khi rebase đổi SHA). Chỉ dùng khi user đồng ý.
- Cách nhanh + sạch: **làm fixture không-khớp-pattern mà GIỮ NGUYÊN giá trị runtime** → test không đổi. Tách chuỗi sau prefix: interpreted `"sk_live_4eC…"` → `"sk_live_" + "4eC…"`; raw-string JS blob (backtick) → dựng qua fmt.Sprintf/strings.Replace hoặc chẻ backtick. GitHub regex `prefix[alnum]{n}` không khớp khi prefix bị ngắt.
- **Để YÊN** example canonical AWS mà GitHub bỏ qua: `AKIA"+"IOSFODNN7EXAMPLE`, `AKIA"+"XXXXXXXXXXXXXXXX`.
- Secret đã trong commit → `git reset --mixed <trước>` (giữ working tree), sửa fixture, commit lại. `.github/secret_scanning.yml paths-ignore` KHÔNG cứu push-protection (chỉ ảnh hưởng alert).
- GitHub chỉ hiện 1 phần secret mỗi lần → sửa HẾT pattern flaggable 1 lượt (grep trước) kẻo push-lặp nhiều vòng.

Liên quan [[asie-audit-fix-p1-uncommitted]] [[repo-cong-khai-che-ten-rieng]] [[github-luannt2002-vs-luannt-2002]].
