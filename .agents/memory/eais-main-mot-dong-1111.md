---
name: eais-main-mot-dong-1111
description: "11/11 chủ dự án lệnh \"merge hết sang main\" — EAIS main 7d45aa6 là dòng duy nhất; w-prov đã vào main (b44ff5d), 5 cây biến thể giữ dạng patch"
metadata:
  node_type: memory
  type: project
  originSessionId: 477a7da9-11cb-4a8e-ad01-6f9902c41f60
  modified: 2026-11-11T08:33:57.492Z
---

11/11/2026 chủ dự án: "đưa hết vào main, không đi nhánh khác… merge hết sang main". Kết quả (push fast-forward e1ac1b6..7d45aa6, không force):
- `w-prov` (cây làm việc chính, gốc f24c0e9, sửa tới 05/11) → commit `b44ff5d` trên main. CHƯA qua soát độc lập + đột biến.
- `wp-a`, `wp-b`, `wp-s1`, `w-s2`, `w-i` sửa cùng tệp theo kiểu khác → patch ở `docs/bao-cao/2026-11-11-ban-chua-chon/` (`582f515`), chờ chủ dự án chọn.
- Báo cáo `docs/bao-cao/2026-11-11-gop-main.md`, changelog mục 11/11, STATUS dòng đầu (`7d45aa6`).
- 16 nhánh GitHub + 18 nhánh `vnext/*` ở máy: nội dung đều đã trong main (git cherry 0).
- Các cây `eais-wt/*` KHÔNG bị đụng — vẫn còn thay đổi chưa commit y như cũ (nay trùng nội dung main / patch).

- 11/11: thử gỡ giá trị `lab/.env` khỏi lịch sử (dựng sẵn `6e672d5`) nhưng force-push bị chặn quyền 2 lần → chủ dự án: "không được thì thôi kệ". QUYẾT: giữ lịch sử, giá trị còn ở `1c7d6fa`, không force-push; đừng đề xuất lại trừ khi được hỏi.
- Sau đó 11/11 ("merge hết logic về main"): `w-s2` → `fb1ac53`, `wp-b` → `1dd6ff2` (hoà giải 55 khối, giữ main chỗ cùng ý; KHÔNG vào: own_markers, "mình" hư từ, percentWord — đụng test ghim của main); `wp-a`/`wp-s1`/`w-i` đo 0 dòng thiếu. Docs `6366538` = main. Soát độc lập fb1ac53 + 1dd6ff2 đã phóng; b44ff5d chưa soát.
- Soát độc lập fb1ac53 + 1dd6ff2: KHONG-DAT (3 chặn: hồi quy SplitQuestions do w-s2 — đã tự đo: 7d45aa6 tách 2 ý, 1dd6ff2 trả []; hai cài đặt "≈"; hai cách đọc ô phần trăm). Lượt sửa 2 đã phóng (brief scratchpad/thu3/brief-sua-gop-2.md); sửa xong phải soát lại lượt 2 — 2 vòng KHONG-DAT cùng lớp thì dừng vá.
- Lượt sửa 2 → `21e28b4` trên main (hết hồi quy tách câu, RoundsTo + PercentCell một cài đặt, mã khớp trọn, percentWord vào; so tên với 6366538 mất 0 fail 0 mới 7). Soát lượt 2 đã phóng (brief scratchpad/thu3/brief-soat-gop-2.md). Changelog/báo cáo chưa ghi 21e28b4.
- Soát lượt 2 (21e28b4): KHONG-DAT cùng lớp lượt 1 (logic gộp đổi hành vi mặc định mọi pack: tách câu vẫn hồi quy 5 câu tự soạn, percentWord mở lỗ S9 "phần trăm nghìn đồng") ⇒ DỪNG vá theo luật 2 vòng. Docs b1a1ebd = main. Chờ chủ dự án chọn khuôn; ĐỀ XUẤT cờ pack, mặc định như 7d45aa6.

**Why:** `~/AGENTS.md` còn ghi "w-prov luôn có thay đổi CHƯA commit, không commit khi chưa có lệnh" — đã cũ từ 11/11.
**How to apply:** việc EAIS mới làm trên main (commit nhỏ); đừng coi w-prov là nguồn riêng nữa. Bước kế đúng: soát độc lập `b44ff5d`.
Liên quan [[lo-luyen-dua-tren-eais]] [[eais-audit-0511-trang-thai]].
