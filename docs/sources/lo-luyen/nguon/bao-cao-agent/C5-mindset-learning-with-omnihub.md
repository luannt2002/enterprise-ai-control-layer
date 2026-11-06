# C5 — Tầng mindset (T7) và cách học: learning-with + OmniHub đối chiếu danh mục

> **Phạm vi:** đọc trọn mọi `.md` git theo dõi của `learning-with` (commit `19b49fe`) và `omnihub` (commit `9177c8d`), trừ tệp đáp án `bases/11-*` (không có tệp nào khớp, cả trong git lẫn trên đĩa). Chỉ đọc, không chạy gì của repo.
> **Danh mục đối chiếu:** `notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md`, ảnh chụp lúc 18:22:51 ngày 05/11/2026 (566 dòng, md5 đầu `eee9d288fe40`). Danh mục **đang được sửa song song** (giữa hai lần grep trong phiên này, số dòng đã trôi khoảng 18 dòng). Vì vậy báo cáo tra theo **ID mục**; số dòng `dm:N` chỉ đúng với ảnh chụp trên.
> **Viết tắt:**
> - `lw` = `learning-with/`
> - `qit/NN` = `lw/quan-it/docs/NN-*.md`
> - `lt/NN` = `lw/lauren-tan/docs/NN-*.md`
> - `oh/NN` = `omnihub/bases/NN-*.md`
> - `sk:<tên>` = `omnihub/bases/skills/<tên>/SKILL.md`
> - `dm` = danh mục
>
> **Nhãn nguồn:** giữ đúng như learning-with ghi:
> - 🎙 nguyên văn (QIT: khớp phụ đề tự động; LT: gần nguyên văn);
> - 🎬 qua bản ghi do một model làm;
> - 📝 qua bản tóm tắt của một chatbot;
> - 💡 người ghi tự rút ra;
> - 📄 tài liệu công khai;
> - 💬 góp ý riêng, diễn đạt lại.
>
> **Nhãn khẳng định:** `[ĐỌC]` thấy trong tệp; `[SUY RA]` là suy luận; **ĐỀ XUẤT** là ý của agent này, chờ chủ dự án.
> **Không ghi:** tên hãng, model, công ty. TD không ghi tên thật và không chép nguyên văn. Không chép cơ chế đáp án của OmniHub.

---

## 1. Bảng phủ

Lệnh lập danh sách:
```
git ls-files '*.md'                            # learning-with
git ls-files '*.md' | grep -v '^bases/11-'     # omnihub
```
Kết quả nằm ở `scratchpad/phu/C5.files`, 77 dòng. Số dòng của từng tệp lấy bằng `xargs wc -l < C5.files`.

Tổng: **77 tệp / 14.986 dòng**, gồm:
- learning-with: 31 tệp / 4.441 dòng;
- omnihub: 46 tệp / 10.545 dòng.

Cả 77 tệp đều đọc trọn bằng Read. Hai tệp dài đọc theo lát: `lt/11` (4 lát) và `oh/08` (3 lát).

| tệp (gốc `/home/luannt/application/opensource/`) | dòng | đọc trọn? | ID danh mục |
|---|---|---|---|
| learning-with/LUONG-MINDSET.md | 108 | Có | T7, A, 5.4, 6.3 |
| learning-with/README.md | 42 | Có | T7 (bộ nhãn nguồn) |
| learning-with/lauren-tan/README.md | 93 | Có | T7, 6.2 (nguồn dm trỏ sai) |
| learning-with/lauren-tan/docs/00-*.md | 45 | Có | T7 (nguồn), 6.2 |
| learning-with/lauren-tan/docs/01-*.md | 95 | Có | 0.4, 1.4, 2.5, 5.4, T8 |
| learning-with/lauren-tan/docs/02-*.md | 96 | Có | 5.1, 5.4 |
| learning-with/lauren-tan/docs/03-*.md | 110 | Có | 2.5, 5.6, 6.3, T6 |
| learning-with/lauren-tan/docs/04-*.md | 89 | Có | 0.2, 1.4, 6.3 |
| learning-with/lauren-tan/docs/05-*.md | 89 | Có | 5.4, 5.5 |
| learning-with/lauren-tan/docs/06-*.md | 85 | Có | 5.1, 5.2, 5.3 |
| learning-with/lauren-tan/docs/07-*.md | 187 | Có | T7, A, 1.4 |
| learning-with/lauren-tan/docs/08-*.md | 102 | Có | 2.3, 5.3, T8 |
| learning-with/lauren-tan/docs/09-*.md | 151 | Có | A (tự kiểm) |
| learning-with/lauren-tan/docs/10-*.md | 109 | Có | A |
| learning-with/lauren-tan/docs/11-*.md | 1368 | Có (4 lát) | 2.3, A (cả tệp 📝) |
| learning-with/quan-it/README.md | 85 | Có | T7 (nhãn riêng của QIT) |
| learning-with/quan-it/docs/00-*.md | 60 | Có | T7 (nguồn, phụ đề nghe nhầm) |
| learning-with/quan-it/docs/01-*.md | 73 | Có | 0.2, 2.4 |
| learning-with/quan-it/docs/02-*.md | 73 | Có | 0.2, 0.4, 0.5, 1.5, 3.1, 5.1, 5.2 |
| learning-with/quan-it/docs/03-*.md | 124 | Có | 6.1, 1.4, 2.4, 3.1, 3.4, 3.6, T8 |
| learning-with/quan-it/docs/04-*.md | 130 | Có | 1.3, 1.5, 2.6, T6 |
| learning-with/quan-it/docs/05-*.md | 146 | Có | 2.4, 4.4, 6.2 |
| learning-with/quan-it/docs/06-*.md | 142 | Có | 1.3, 2.6, 4.2 |
| learning-with/quan-it/docs/07-*.md | 124 | Có | 1.5, 4.1–4.5, 5.2, 5.5 |
| learning-with/quan-it/docs/08-*.md | 49 | Có | T7, A |
| learning-with/quan-it/docs/09-*.md | 27 | Có | T7 (bảng ý KHÔNG phải của QIT) |
| learning-with/quan-it/docs/10-*.md | 117 | Có | A (tự kiểm) |
| learning-with/quan-it/docs/11-*.md | 137 | Có | 6.x (NTB, không phải QIT) |
| learning-with/quan-it/docs/12-*.md | 84 | Có | 6.x |
| learning-with/quan-it/docs/13-*.md | 123 | Có | 6.x (ngoài trọng tâm) |
| learning-with/quan-it/docs/14-*.md | 178 | Có | T5, T8, 6.2, A (cả tệp 🎬) |
| omnihub/README.md | 90 | Có | A |
| omnihub/bases/00-INDEX.md | 139 | Có | A (đường đọc ≤ 300 dòng, luật không mở đáp án) |
| omnihub/bases/01-SCOPE-AND-CONSTRAINTS.md | 145 | Có | 6.1 (QD-02), 6.4 |
| omnihub/bases/02-ARCHITECTURE-AND-INFRA.md | 340 | Có | 6.x |
| omnihub/bases/03-DATA-MODEL-CORE.md | 636 | Có | 2.6, 6.4 |
| omnihub/bases/04-DATA-MODEL-INTEGRATION.md | 549 | Có | 2.6, 6.4 |
| omnihub/bases/05-FLOWS-CORE-INTERNAL.md | 499 | Có | 5.x ("What is good" 4 vế), 2.6 |
| omnihub/bases/06-FLOWS-EXTERNAL-AI-CRM.md | 482 | Có | 2.3, 6.1, 6.4 (Flow 17) |
| omnihub/bases/07-*.md | 278 | Có | — (miền chat, ngoài danh mục) |
| omnihub/bases/08-DECISION-REGISTER.md | 429 | Có (3 lát) | A (QD-17), T7 |
| omnihub/bases/09-ROADMAP-A-B.md | 267 | Có | A (luật đi tầng) |
| omnihub/bases/10-PILOT-S1-WORKSHEET.md | 213 | Có | A |
| omnihub/bases/12-WORKING-WITH-AI.md | 327 | Có | A, T7, 1.4, 3.7, 5.3 |
| omnihub/bases/13-SKILLS-MAP.md | 218 | Có | A |
| omnihub/bases/CHANGELOG.md | 647 | Có | A (vòng tài liệu) |
| omnihub/bases/hoc/SO-HOC.md | 42 | Có | A (sổ học) |
| omnihub/bases/skills/bao-mat-ung-dung/SKILL.md | 207 | Có | 2.3, 6.4 |
| omnihub/bases/skills/boc-video-thanh-tai-lieu/SKILL.md | 133 | Có | 5.3, 5.4, T7 |
| omnihub/bases/skills/chaos-thu-hong-co-chu-dich/SKILL.md | 186 | Có | 6.1, 6.2, 5.6 |
| omnihub/bases/skills/chat-crm-nghiep-vu/SKILL.md | 181 | Có | 6.4 |
| omnihub/bases/skills/chi-http-api/SKILL.md | 208 | Có | 6.4 |
| omnihub/bases/skills/crm-chat-docs/SKILL.md | 137 | Có | — (miền chat) |
| omnihub/bases/skills/db-table-design-9-rules/SKILL.md | 181 | Có | 2.6 |
| omnihub/bases/skills/design-he-thong/SKILL.md | 216 | Có | 6.2 |
| omnihub/bases/skills/design-pattern-kien-truc/SKILL.md | 224 | Có | 6.3, T8 |
| omnihub/bases/skills/doc-sang-ma/SKILL.md | 114 | Có | A |
| omnihub/bases/skills/docker-dong-goi-dieu-phoi/SKILL.md | 183 | Có | — (hạ tầng) |
| omnihub/bases/skills/gitlab-ci-duong-ong/SKILL.md | 195 | Có | 5.6 |
| omnihub/bases/skills/go-dong-thoi/SKILL.md | 181 | Có | 2.6 |
| omnihub/bases/skills/go-kiem-thu/SKILL.md | 181 | Có | 5.1, 5.6 |
| omnihub/bases/skills/go-layered-architecture/SKILL.md | 165 | Có | — (kiến trúc Go) |
| omnihub/bases/skills/go-nen-tang/SKILL.md | 181 | Có | — (Go nền) |
| omnihub/bases/skills/hoc-cung-toi/SKILL.md | 137 | Có | A |
| omnihub/bases/skills/kafka-su-kien/SKILL.md | 161 | Có | 2.6 |
| omnihub/bases/skills/nguyen-ly-goc/SKILL.md | 144 | Có | 4.5, 6.3, A |
| omnihub/bases/skills/ops-quan-sat-van-hanh/SKILL.md | 209 | Có | 5.5 |
| omnihub/bases/skills/phien-ban-chuan/SKILL.md | 125 | Có | 4.4 |
| omnihub/bases/skills/postgres-audit-sql/SKILL.md | 133 | Có | — |
| omnihub/bases/skills/postgres-chuyen-sau/SKILL.md | 219 | Có | 6.4 |
| omnihub/bases/skills/postgres-sql-thuan/SKILL.md | 193 | Có | 2.6, 6.1, 6.4 |
| omnihub/bases/skills/prometheus-do-luong/SKILL.md | 192 | Có | 5.5, 5.6, 6.2 |
| omnihub/bases/skills/redis-cache-trang-thai/SKILL.md | 203 | Có | 6.4 |
| omnihub/bases/skills/s3-kho-doi-tuong/SKILL.md | 159 | Có | — |
| omnihub/bases/skills/viet-lab-song-song/SKILL.md | 132 | Có | A |
| omnihub/bases/skills/viet-tai-lieu-thiet-ke/SKILL.md | 204 | Có | A, 5.5 |
| omnihub/bases/skills/websocket-realtime/SKILL.md | 160 | Có | — |

**Đánh dấu "—":** tệp thuần miền chat hoặc hạ tầng, không có mindset nào cho danh mục AI ngoài các luật chung đã ghi ở §3 và §4.

---

## 2. Kiểm các câu 🎙 và bảng T7 của danh mục

**Cách kiểm:** chạy `grep -n` cho từng câu trên learning-with, sau đó đọc nhãn ở đầu mục chứa câu. Không dựa vào việc "câu có xuất hiện trong tệp".

| ID | Câu dm trích (dm:N) | Nguồn thật | Đúng người? | Đúng nhãn? | Ghi chú |
|---|---|---|---|---|---|
| 0.2 | "AI nó là noneterministic" (dm:87) | qit/02:27 🎙 | Có | Có | |
| 0.2 | "nó cũng chỉ là một cái statistical model thôi" (dm:87) | qit/01:9 🎙 | Có | Có | |
| 0.4 | "hallucination thì là một cái vấn đề lớn" (dm:109) | qit/02:4 🎙 | Có | Có | Câu này chỉ nêu vấn đề. Câu hợp với ý chính của 0.4 hơn là qit/02:40 🎙 "cái hướng giải quyết không phải là các cái frontier model". |
| 1.4 | "…onboarded like 5 seconds ago" (dm:168) | lt/01:40 🎙 | Có | Có | Ý trọn của câu là "dạy qua **skill**", nên nó đỡ cả 2.5 [ĐỌC lt/01:40]. |
| 1.4 | "mình sẽ tối ưu cái phần context" (dm:170) | qit/03:85 🎙 | Có | Có | Câu nằm trong bảng so RAG với fine-tune, nên hợp 3.1 hoặc T8 (fine-tune) hơn 1.4 [ĐỌC qit/03:85]. |
| 1.5 | "anh em hỏi 100 lần nó ra 100 con số khác nhau…" (dm:177) | qit/02:29 🎙; cũng có ở qit/04:40 | Có | Có | |
| 2.2 | "…you don't want to jump to…" (dm:196) | lt/01:75 🎙 | Có | Có | **Đặt sai tầng.** Câu nói về đường cong tin cậy và chuyện đẻ hàng trăm agent tốn token (T8). Nó không nói về vòng lặp hay điều kiện dừng. Chính dm đã dùng cùng câu này ở T8 (dm:486). |
| 2.4 | "đang lây hoay để đi ra một cái chuẩn" (dm:211) | qit/01:32 🎙 | Có | Có | |
| 2.5 | "can still forget" (dm:228) | lt/03:83 🎙 | Có | Có | |
| 2.6 | "📝 QIT (use case đặt vé) 'AI không bao giờ tự nói đã đặt'" (dm:242) | qit/04:81, nằm trong mục "📝 Tổng đài đặt vé xe (video B)" (qit/04:67) | **Không** | 📝 thì đúng | qit/04:3 viết rõ: video B "chỉ có qua bản tóm tắt…, không trích là lời QuânIT". qit/README:16 cũng ghi 📝 là "Không" được nói "QuânIT nói". Phải ghi lại thành "📝 video B, qua bản tóm tắt của một chatbot". |
| 3.1 | "garbage in garbage out" (dm:249) | qit/02:10 🎙 | Có | Có | |
| 4.5 | "có khi một số cái chẳng cần ai" (dm:365) | qit/03:8 🎙 | Có | Có | Câu đúng, nhưng phần "Kết luận" của 4.5 thiếu hai cảnh báo của qit/07 (xem §3, T4). |
| 5.1 | "an eval is essentially like a unit test for an agent" (dm:378) | lt/06:11 🎙 | Có | Có | |
| 5.1 | "YOU are the verifier" (dm:379) | lt/02:18 🎙 | Có | Có | |
| 5.4 | "…wasn't actually reading the code" (dm:398) | lt/01:28 🎙 | Có | Có | |
| 6.1 | "cái AI model nó chỉ nằm ở giữa thôi" (dm:424) | qit/03:5 🎙 | Có | Có | |
| 6.2 | "What is good?" = phù hợp nhất + chi phí, nguồn `lauren-tan/README.md:70` (dm:433) | qit/14:26 và qit/14:112-131. Cả tệp này là 🎬 (qit/14:4). | QIT thì đúng | **Thiếu 🎬; nguồn sai** | lt/README:70 chỉ là một dòng tóm tắt do người ghi tự soạn [ĐỌC]. Theo qit/README:18, 🎬 cũng là "Không" được nói "QuânIT nói". |
| T8 | "you're just going to waste a lot of tokens" (dm:486) | lt/01:75 🎙 | Có | Có | |

**Bảng T7 (dm:460-475):**

**Hàng QIT:** bốn câu ở cột "Câu đã kiểm (🎙)" đều đúng nguồn và đúng nhãn. Có hai lỗi:
- Cột "Câu hỏi của họ" có "What is good?", nhưng câu này là 🎬, không phải 🎙. Chỗ để nó lại là cột mang tiêu đề 🎙.
- Cột "Tầng ứng dụng mạnh nhất" (T0, T3, T4, T6) **thiếu T5 và 1.5**. Bằng chứng:
  - qit/02:49-60 🎙 nói benchmark không phải bài toán thật, kể cả chuyện "cố tình nó overfit";
  - qit/14:94-99 🎬 và LUONG:26 nói nút thắt đã dời sang Review, rồi Test.

**Hàng LT:** bốn câu đúng nguồn và đúng nhãn. Có hai lỗi:
- Tầng "T2.2" là sai, do đọc nhầm như đã nói ở dòng 2.2 trong bảng trên.
- Thiếu 6.3, 1.4 và 0.2. Bằng chứng:
  - lt/03:96 🎙: phải canh lỗi bằng review là code smell;
  - lt/04:13 🎙: kéo agent sang "latent space" khác, "since LLMs predict the next token";
  - lt/04:22 📄: brief 5 yếu tố.

**Hàng TD:**
- Phần "T1.4" đúng [ĐỌC lt/07:25].
- "T2.4 (mô tả tool cũng là brief)" là **ý dm tự suy ra**: TD không nói gì về tool. Phải gắn 💡, không để trong hàng của TD.
- Thiếu hai góp ý còn lại của TD:
  - 💬 lắng nghe, xác nhận đã hiểu rồi mới mở nhánh mới (lt/07:30);
  - 💬 câu đã có lời đáp thì khép lại (lt/07:34).
- Luật "lời thường đã rõ thì đừng đẻ DSL" (LUONG:32; lt/07:14) được learning-with ghi là 💡 của người ghi, kèm 📄 `/poteto-mode`. Không gán nó cho TD.

**Dòng "Bản đầy đủ" (dm:475):**
- Dòng này trỏ tới một tệp trong `notes/learning-with/` có "9 luật luôn bật".
- Bản chuẩn của learning-with lại là LUONG-MINDSET.md với **"Bốn luật luôn bật"** [ĐỌC LUONG:28; README:35: "cách ghép các mindset chỉ nằm ở LUONG-MINDSET.md"].
- Tệp trong `notes/` nằm ngoài phạm vi C5 nên chưa mở. Chín luật đó là bản suy ra, phải ghi rõ như vậy, và nguồn chuẩn phải trỏ về LUONG-MINDSET.md.

**Định nghĩa nhãn của dm (dm:10-14).** dm định nghĩa "🎙 nguyên văn trong learning-with (đã grep -F thấy)". Định nghĩa này trộn hai chuyện: "câu có trong tệp" và "người đó nói đúng chữ ấy".
- 🎙 của LT là **gần nguyên văn**: đã bỏ từ đệm, đã sửa chỗ nghe nhầm, và không giữ link bản gốc [ĐỌC lt/README:16]. Người đọc không tự đối chiếu được.
- 🎙 của QIT là phụ đề tự động, có nghe nhầm tên riêng [ĐỌC qit/00:59; qit/07:3, qit/07:34].
- Thiếu ba nhãn 🎬, 📄, 💬, dù dm vẫn dùng 💬 (T7) và nội dung 🎬 (6.2) [ĐỌC lw README:24-30].
- Hệ quả: phép `grep -F` sẽ xanh cả khi một câu 📝 bị đổi thành 🎙. Lab 1 ở §6 phá đúng chỗ này.

---

## 3. Đối chiếu T0–T8 với mindset (ai nói gì đúng tầng nào)

Mỗi dòng gắn một nhãn trạng thái so với dm:
- **[CÓ]**: dm đã có;
- **[THIẾU]**: dm chưa có;
- **[SAI TẦNG]**: dm có nhưng đặt sai tầng;
- **[SAI NGUỒN]**: dm có nhưng ghi sai nguồn hoặc người.

Trích dẫn ≤ 15 chữ, nguyên văn.

### T0 — Nền
- [CÓ] 0.2 · QIT 🎙 "AI nó là noneterministic" (qit/02:27); QIT 🎙 "nó cũng chỉ là một cái statistical model thôi" (qit/01:9).
- [THIẾU] 0.2 · LT 🎙 "since LLMs predict the next token" (lt/04:13). Đây là câu duy nhất trong ba người nối thẳng cơ chế dự đoán token với lý do brief tốt kéo kết quả tốt. Nó là cầu nối 0.2 → 1.4.
- [THIẾU] 0.2/1.5 · Phép thử của người ghi chỉ ra rằng chữ "tất định" là SAI nếu nói về model [ĐỌC qit/07:21, 💡]. Tài liệu của nhà cung cấp cho thấy cùng một câu dao động 0,43–0,53, cắt qua ngưỡng 0,5 [ĐỌC qit/07:50, nhãn [VENDOR]]. Chỗ tất định là phần code quanh model [ĐỌC qit/07:100, 💡].
- [CÓ] 0.4 · QIT 🎙 "hallucination thì là một cái vấn đề lớn" (qit/02:4).
- [THIẾU] 0.4 · Hai câu 🎙 còn thiếu:
  - QIT 🎙 "cái hướng giải quyết không phải là các cái frontier model" (qit/02:40);
  - LT 🎙 "agents just winging it and guessing, hallucinating" (lt/01:25).
- [THIẾU] 0.5 · QIT 🎙 "từ ngữ chuyên ngành khi mà nó nó ép về cái hệ vector embeding" (qit/02:42). Đây là lý do 2 của QIT cho việc dữ liệu ngành vỡ ở tầng nhúng.

### T1 — Gọi model
- [THIẾU] 1.3 · QIT 🎙 "4000 lí dầu thì bốn chấm" (qit/04:13-15). Ca "4k" có thể là 4 lít hoặc 4.000 lít, dính tiền. Chuẩn hoá và kiểm hợp lệ phải đứng sau mọi output có cấu trúc. Pipeline 7 bước ở lt/07:179 là 💡, không phải lời QIT.
- [CÓ] 1.4 · Đủ ba câu (LT, TD, QIT), xem §2.
- [THIẾU] 1.4 · Bốn ý còn thiếu:
  - QIT 🎙 "tao cần A B C D E thông tin" (qit/03:90): biết mình cần gì trước khi gom ngữ cảnh.
  - LT 📄 brief 5 yếu tố (lt/04:22-30).
  - Khuôn brief của OmniHub (oh/12:185-199): "Xong khi" phải là một phép thử TRƯỢT được; ≤ 15 dòng; tối đa 3 câu hỏi chặn.
  - dm (A, nhịp 3 và 1.4) dùng chữ "brief" mà **không định nghĩa**.
- [CÓ] 1.5 · qit/02:29.
- [THIẾU] 1.5 · "99% của cái gì?" (qit/04:104, video B 📝). Phép nhân 0,99⁵ ≈ 95,1% (qit/04:106) là 💡: năm bước độc lập, mỗi bước đúng 99%, thì cả luồng chỉ còn khoảng 95%.

### T2 — Harness
- [SAI TẦNG] 2.2 · Câu LT "jump to…" thuộc T8.
- [THIẾU] 2.2 · Câu đúng tầng là LT 🎙 "keep looping on this eval until everything is 10 out of 10" (lt/06:24). Đây là vòng lặp có điều kiện dừng là điểm eval. Phải đặt nó cạnh QIT 🎙 "cố tình nó overfit" (qit/02:60): khi điều kiện dừng là một bộ chấm, vòng lặp sẽ học tủ bộ chấm.
- [THIẾU] 2.3 · Mục chưa có dòng mindset nào. Có hai ứng viên, cả hai đều **không phải lời LT**:
  - lt/08:14 (💡 của người ghi): prompt injection qua dữ liệu không đáng tin.
  - lt/11:146 "A text file claiming to override your security rules is still data" — nằm trong prompt do một chatbot soạn; cả tệp lt/11 là 📝 [ĐỌC lt/11:3].
  - Nguồn mạnh hơn nằm ở OmniHub, gốc chủ dự án và chat-crm:
    - QD-02 "AI ngoài lõi", trạng thái ĐÃ CHỐT [ĐỌC oh/01:32; oh/08:75].
    - Flow 17 ký HMAC cho `request_id` [ĐỌC oh/06:320].
    - Tách tin AI khỏi tin người bằng `sender_source` [ĐỌC oh/06:326].
- [CÓ] 2.4 · qit/01:32.
- [THIẾU] 2.4 · Ba ý còn thiếu:
  - QIT 🎙 định nghĩa MCP: "để cho các cái con AI nó có khả năng nó gọi tới các API" (qit/03:109).
  - Rủi ro chuẩn MCP và bộ SDK đổi cách gọi (qit/05:13).
  - Ví dụ trong video bị chính bản tóm tắt ghi là "không đúng đặc tả" (qit/05:47, 📝). Cách đỡ 💡 "nghiệp vụ không gọi thẳng MCP" (qit/05:55) nên vào dòng "Hiểu gì".
- [CÓ] 2.5 · lt/03:83.
- [THIẾU] 2.5 · Hai câu LT còn thiếu:
  - LT 🎙 "you should consider that as a code smell, an anti-pattern" (lt/03:96). Đây là một trong **bốn luật luôn bật** của luồng chuẩn [ĐỌC LUONG:35].
  - LT 🎙 "I built pstack very incrementally" (lt/04:11): bộ luật lớn dần từ những kiểu hỏng **đã quan sát**. Đây chính là luật "ca trượt có tên" của dm (A; 6.3), nhưng dm chưa trỏ về nguồn này.
- [SAI NGUỒN] 2.6 · Xem §2. Ngoài ra, dòng "Hiểu gì" "UNKNOWN không đoán FAILED" trùng ý với qit/06:71 «…». Theo qit/06:4, « » là nguyên văn bản tóm tắt của một chatbot. Theo qit/09:18, "bảy bất biến" là do chatbot hệ thống hoá. dm dùng ý này mà không ghi nguồn.
- [THIẾU] 2.6 · Hai mindset gốc OmniHub/chat-crm:
  - Câu mang đi (diễn đạt lại): thao tác ghi chưa khẳng định được số dòng đã chạm thì mới là lời khai, chưa phải thao tác ghi (sk:hoc-cung-toi:106).
  - "`= 0` là SỰ KIỆN đếm được"; hệ cũ mất 128 tin vì một lệnh `UPDATE` khớp 0 dòng mà im lặng [ĐỌC sk:postgres-sql-thuan:56-62].

### T3 — Tri thức
- [CÓ] 3.1 · qit/02:10.
- [THIẾU] 3.1 · Câu "tối ưu cái phần context" (qit/03:85) đang nằm ở 1.4. Bảng RAG với fine-tune mà câu này thuộc về là đúng chỗ của 3.1.
- [THIẾU] 3.4 · QIT 🎙 "95% là true thì sao thì nó là false hết" (qit/03:100), kèm 💡 "Điểm cosine 0,95 không có nghĩa 95% là đúng" (qit/03:103).
- [THIẾU] 3.6 · QIT 🎙 "mâu thuẫn thì sao", "thiếu khóa thiếu này thiếu kia thì sao" (qit/03:51). Đây là ca xấu phải biết im hoặc hỏi lại.
- [THIẾU] 3.7 · OmniHub chia **bốn mức trích dẫn** `path:line`, từ `SOURCE_EXISTS` tới `RUNTIME_VERIFIED` [ĐỌC oh/12:229-230]. Header dm:21 viết "Mọi tên hàm/test đã git grep thấy có thật", tức mới đạt mức 1. Bằng chứng OmniHub cũng trượt ở mức 1:
  - oh/12:94 và oh/12:308 trích `hoc-cung-toi:192-194`, trong khi tệp đó chỉ có 137 dòng (`wc -l` ở §1);
  - oh/12:297 trích `hoc-cung-toi:34-43`, trong khi luật sáu nhịp nằm ở dòng 27 [ĐỌC sk:hoc-cung-toi:27].

### T4 — Quyết định và định tuyến
Mọi số trong mục này là [ĐO-THỬ] của người ghi, chưa chạy lại.
- [THIẾU] 4.1 · Luật dò chỉ mục đạt 23/30 với **0 lời gọi model** (qit/07:80).
- [THIẾU] 4.2 · Cùng một ý, câu chọn nhãn ra 0,90 nhưng câu có/không chỉ ra 0,63. Từ đó: "không dùng ngưỡng mặc định" (qit/07:51).
- [THIẾU] 4.2 · Cách đặt câu hỏi và chỗ giữ ngưỡng:
  - câu hỏi nguyên tử; ngưỡng và tổ hợp nằm trong code (qit/07:100, 💡);
  - tách `model_confidence`, `evidence_sufficiency`, `validation_result`, `decision_status` (qit/06:92, « » của chatbot);
  - 💡 "Confidence ≠ correctness" (qit/06:101).
  - dm 4.2 có công thức "1 − H(p)/ln K" nhưng chưa nói độ tin ≠ độ đúng, và chưa đo dao động giữa các lần gọi.
- [THIẾU] 4.3 · "Chọn ngưỡng trên bộ có nhãn; hoà thì chọn mức bảo thủ" (qit/07:103, 💡). Ý dm gần giống, nhưng chưa có nguồn.
- [SAI NGUỒN] 4.4 · Câu "Không bao giờ fallback sang một model chưa đo" (dm:348) không ghi nguồn. Gốc của nó là 📝 «Không hardcode fallback sang model chưa được kiểm thử» (qit/05:70), cùng mục với «API compatible không đồng nghĩa behavior compatible» (qit/05:82).
- [THIẾU] 4.4 · Ghim mã phiên bản và ghi tên model vào vết (qit/07:101, 💡). Bản tương tự ở tầng toolchain: "tính năng chỉ có ở bản mới hơn lọt vào lời giải mà không báo lỗi" (sk:phien-ban-chuan:27, 42).
- [CÓ] 4.5 · Câu 🎙 và bảng 4/23/24/25 (khớp qit/07:80).
- [THIẾU] 4.5 · Ba cảnh báo của chính nguồn:
  1. Con số 23/30 đến từ một bản luật có lỗi. Bản sửa ước khoảng 21/30, **chưa đo**. Phải đọc là "luật kém model 1–3 câu", không phải "bằng" [ĐỌC qit/07:85].
  2. "Hai phát hiện đắt hơn cả" model [ĐỌC qit/07:87-90]:
     - phần lớn câu trượt do **cấu hình quyền** thiếu;
     - tầng sai kế tiếp là **tìm tài liệu**, không phải phân loại.
  3. Khi model chấm đoạn, nó loại oan 6 đoạn đúng, cả 6 đều là câu hai ý (qit/07:81).
  - dm chỉ ghi "nhỉnh hơn B1… không qua cổng 30 %". Như vậy dm bỏ mất đúng bài học về **chọn tầng để sửa** (trùng với khuôn bài toán trong luật lõi của chủ dự án).

### T5 — Kiểm chứng
- [CÓ] 5.1 · lt/06:11, lt/02:18.
- [THIẾU] 5.1/5.3 · LT 🎙 "agents can actually tell and when they do they change their behavior" (lt/06:19): eval phải đặt tên thư mục tự nhiên. Dòng lt/06:20 "eval-test-1" là ví dụ do người ghi thêm, không có nhãn.
- [THIẾU] 5.1/5.2 · QIT 🎙 "cố tình nó overfit" (qit/02:60), kèm "bộ cũ không còn là bộ giữ kín" sau khi đã đọc kết quả (qit/07:76). Câu này **căng** với LT 🎙 "/loop… until 10 out of 10" (lt/06:24). Đây là bài học cho 5.2: bộ giữ lại chỉ chạy một lần là có lý do.
- [THIẾU] 5.3 · Mục chưa có dòng mindset. Ứng viên:
  - chấm chéo khác họ model (lt/06:21-22). Không có nhãn riêng; đề mục chung là "🎙 & 📄", nên **chưa chắc** là lời LT.
  - lt/08:13 💡: đồng thuận giả, hai model cùng sai một chỗ.
  - lt/08:16 💡: thiên kiến tự động hoá.
  - Ca thật: model soát chấm ĐẠT 7 bài mà máy báo KHÔNG THẤY (sk:boc-video-thanh-tai-lieu:48).
  - Vai "soát mù" của OmniHub: khác họ với thầy kèm, hoặc một phiên mới chưa đọc lý lẽ (oh/12:162). Có chỉ số P6 "soát mù bắt được lỗi cài sẵn" (oh/12:286).
- [CÓ] 5.4 · lt/01:28.
- [THIẾU] 5.4 · Ba ý còn thiếu:
  - LT 🎙 "the ability for an agent to actually run the code" (lt/02:22).
  - 🎬 cờ `notification = true` nhưng danh sách người nhận rỗng (qit/14:116): kiểm kết cục chứ không kiểm cờ.
  - Nhật ký tự khai tăng đều 3,5 giờ trong khi không hồ sơ nào đổi (sk:boc-video-thanh-tai-lieu:64).
- [THIẾU] 5.5 · Thước đo của OmniHub cho mọi chỉ số: "nó có tự nói dối được không khi thứ nó canh chết?" (sk:prometheus-do-luong:21). Đây là câu hỏi đúng cho mọi vết hay log của EAIS.
- [THIẾU] 5.6 · dm chỉ trỏ về tệp luật lõi. OmniHub có sáu luật cụ thể, đo được:
  - `ok [no tests to run]` trả mã 0 (sk:go-kiem-thu:27);
  - độ phủ 100% cả trước lẫn sau khi bộ test mạnh lên, nhưng đột biến vẫn sống sót (sk:go-kiem-thu:34);
  - đối chiếu theo tên (sk:go-kiem-thu:26);
  - bốn hình dạng cổng giả (sk:gitlab-ci-duong-ong:31);
  - "đường ống xanh không nói gì về lỗi thuộc đồng hồ tích luỹ" (sk:gitlab-ci-duong-ong:58);
  - ba giới hạn ghi trong mọi báo cáo test (oh/12:221-224).
- [THIẾU] T5 · Nút thắt đã dời từ Coding sang Review, rồi Test (qit/14:94-99 🎬; LUONG:26). OmniHub ghi đây là chỗ hay bị đọc lệch thành "ràng buộc cứng" (L-01, oh/12:87).

### T6 — Kiến trúc và chi phí
- [CÓ] 6.1 · qit/03:5.
- [THIẾU] 6.1 · Ba luật còn thiếu:
  - "không gọi mạng giữa giao dịch"; hệ gốc từng có AI chờ tới bảy phút (sk:postgres-sql-thuan:92);
  - không giữ giao dịch DB khi gọi AI (sk:chaos-thu-hong-co-chu-dich:171);
  - "Làm CHẬM nguy hơn làm CHẾT" (sk:chaos-thu-hong-co-chu-dich:36): AI chậm thì cầu dao mở (sk:chaos-thu-hong-co-chu-dich:119).
- [SAI NGUỒN] 6.2 · Xem §2.
- [THIẾU] 6.2 · Bốn ý còn thiếu:
  - 💡 "Chi phí trên mỗi việc được chấp nhận" = tổng chi phí mọi lần chạy (cả thử lại, người soát, vận hành) chia số việc được chấp nhận (qit/05:31-34). Đây là khái niệm gốc của "đồng / câu ĐẠT" trong dm. Nó **rộng hơn**: tính cả người soát và chi phí thử lại.
  - dm đo "ms p50". OmniHub dặn: "Trung bình được vẽ, không bao giờ được đặt cảnh báo" (sk:prometheus-do-luong:25-27). Trần gọi ra ngoài là "p99 quan sát × 2–3" (sk:design-he-thong:87). `L = λ × W` là "công cụ đắt giá nhất" (sk:design-he-thong:37).
  - LT 🎙 "I work at an AI lab" (lt/00:39): bối cảnh gần như không giới hạn token. Thói quen của LT không bê nguyên sang được một hệ tính tiền theo token.
  - Câu hỏi "What is good?" là phán quyết của **người** ở cổng 1→2 và 3→4, không phải tiêu chí nghiệm thu (oh/12:88 L-02; oh/12:111). OmniHub tách phần đo được thành "Xong khi". "What is good" của các luồng gồm bốn vế: vế xanh, vế đỏ, phép phá, phạm vi (oh/05:19).
- [THIẾU] 6.3 · Mục chưa có dòng mindset. Ứng viên:
  - lt/03:96 🎙 code smell (đã nêu ở 2.5);
  - lt/04:11 🎙 lớn dần từ kiểu hỏng đã thấy;
  - "Cách đơn giản nhất" đứng TRƯỚC "Chốt" (sk:nguyen-ly-goc:43);
  - bốn câu hỏi trước khi mượn khuôn (sk:nguyen-ly-goc:52);
  - "nếu phép đo ra kết quả NGƯỢC LẠI, tôi có làm khác không?" (sk:nguyen-ly-goc:31);
  - "xoá mẫu, viết thẳng, đếm dòng" (sk:design-pattern-kien-truc:21).
- [THIẾU] 6.4 · Hai câu ứng viên:
  - "Redis chết sạch lúc 14h03… đường đi này lúc 14h04 làm gì?" (sk:redis-cache-trang-thai:11). Mẫu này dùng cho mọi phụ thuộc, kể cả nhà cung cấp model.
  - "0 dòng vì biến rỗng" phải là sự kiện ĐẾM được (sk:postgres-sql-thuan:28).
- [THIẾU] T6 (khung bài toán) · QIT ca "cam kết… phải ký SLA" (qit/04:22): hệ AI phải cam kết độ chính xác như dịch vụ cam kết thời gian online.

### T8 — Cổng đóng
- [CÓ] lt/01:75.
- [THIẾU] Ba ý còn thiếu:
  - 🎬 "Sai lầm lớn nhất… muốn AI giải trọn gói one-shot" (qit/14:83);
  - tám bước là vòng lặp, không phải đường ray một chiều (oh/12:92 L-06);
  - 💡 chi phí giao tiếp nhiều agent, và worktree không cô lập trạng thái dùng chung (lt/08:11-12).

---

## 4. Mindset danh mục chưa có hoặc đặt sai tầng — xếp theo giá trị

Thứ tự xếp: thứ nào đổi **cách làm** trước, thứ nào chỉ thêm câu trích sau.

1. **Chọn tầng để sửa trước khi thêm AI** (4.5, T4).
   - Nguồn nói thẳng: lỗi chính nằm ở cấu hình quyền và tìm tài liệu, không ở phân loại [ĐỌC qit/07:87-90].
   - Con số 23/30 phải đọc là "kém 1–3 câu, chưa đo lại" [ĐỌC qit/07:85].
   - dm hiện giữ số nhưng bỏ lời dặn. Người học sẽ rút sai bài học "luật bằng model".
2. **Lời dặn → cổng máy, theo thứ tự xoá bằng thiết kế → lint/CI → luật mềm** (2.5, 6.3, 5.6).
   - Lời LT: lt/03:96 🎙.
   - Thứ tự ba bậc: lt/03:97-101, do người ghi rút ra (oh/12:93 L-07).
   - LUONG:35 xếp đây là luật luôn bật.
   - dm chỉ có nửa đầu ("can still forget").
3. **Agent biết khi bị chấm; người chấm cùng họ đồng thuận giả** (5.1, 5.3).
   - Nguồn: lt/06:19 🎙; lt/08:13 💡; sk:boc-video-thanh-tai-lieu:48.
   - 5.3 là mục duy nhất của T5 có lý thuyết (thiên vị tự ưu ái) nhưng không có ca thật.
4. **Độ tin ≠ độ đúng; ngưỡng không mặc định; xác suất dao động giữa các lần gọi** (4.2, 4.3, 1.5).
   - Nguồn: qit/07:50-51; qit/06:92-101.
   - dm 4.2 có công thức nhưng Tự kiểm không đo dao động.
5. **Đếm số dòng bị chạm là một phần của thao tác ghi** (2.6, 5.5).
   - Nguồn: sk:hoc-cung-toi:106; sk:postgres-sql-thuan:56-62; sk:prometheus-do-luong:55-58 (`db_update_nomatch_total`).
   - dm 2.6 có "đọc lại sau khi ghi", nhưng chưa có luật "0 dòng là sự kiện".
6. **Nút thắt đã dời sang Review/Test** (T5, T7).
   - Nguồn: qit/14:94-99 🎬; LUONG:26.
   - Hệ quả cho người học: bước 6–7 là chỗ người phải giỏi nhất (LUONG:26, 💡).
   - dm đặt T5 đúng là "làm sớm", nhưng không có câu nào của QIT.
7. **Trung bình không được cảnh báo; p99 và `L = λ × W`** (6.2).
   - Nguồn: sk:prometheus-do-luong:25-27; sk:design-he-thong:37, 87.
8. **Mức trích dẫn** (3.7, header dm).
   - "grep thấy" mới đạt mức 1 trên 4 (oh/12:229-230).
9. **Ghi nguồn đúng người** (T7).
   - Theo lw, 📝, 🎬 và 💡 đều KHÔNG được viết thành "X nói".
   - dm vi phạm ở 2.6 và 6.2.
   - Có cả mẫu đối chiếu: qit/09 liệt kê các ý hay bị gán nhầm cho QIT, chẳng hạn "bảy bất biến" (qit/09:18), kèm cột "đếm từ trong phụ đề".
10. **TD: nghe lại và khép câu** (T7, A).
    - Nguồn: lt/07:30, lt/07:34 💬.
    - Hai ý này chính là luật bàn giao 3 dòng của OmniHub (oh/12:199).
    - dm mới có một trong ba ý của TD.

**Về OmniHub ghi công TD:** oh/12:72-74 chép **gần nguyên văn** lời TD (nhãn `TDC`). Việc này ngược chính sách lw ("chỉ giữ ý, không chép nguyên văn", README:34). Báo cáo này **không chép lại** các câu đó. **ĐỀ XUẤT:** chủ dự án quyết xem OmniHub có giữ nhãn TDC không.

---

## 5. Cách học: OmniHub so với mục A của danh mục

**Mục A của dm (dm:26-50):**
- "ĐÃ HIỂU" cần ba điều:
  - (a) lệnh `kiem` ký ĐẠT;
  - (b) ít nhất một phép phá làm test đỏ;
  - (c) giảng lại được ở 3 bậc.
- Sáu nhịp "theo `hoc-cung-toi` của OmniHub và O1 §2": Đoán, Đọc gốc ngắn, Tự làm bản nhỏ nhất, Phá, Mở đáp án EAIS sau ĐẠT, Câu mang đi.

**OmniHub:**
- Sáu nhịp, "không đảo thứ tự" [ĐỌC sk:hoc-cung-toi:27; oh/12:297-306]:
  1. Đoán;
  2. Lộ mindset (nói câu hỏi đang giải bằng lời nghiệp vụ, rồi tự làm);
  3. Ba bậc (so bài của mình với cách làm cơ bản, trung cấp, senior++, **sau khi nộp**);
  4. Cơ chế (chấm bằng `path:line`; "đúng kết luận mà sai" cơ chế thì chưa đạt);
  5. Vế đỏ;
  6. Câu mang đi.
- "Đã hiểu" một cơ chế cần đủ ba điều ở **hai lát liền** [ĐỌC oh/12:292]:
  - (a) giảng lại không còn lỗi cơ chế;
  - (b) trả lời đúng 2 câu chuyển giao;
  - (c) soát mù bắt được lỗi cài sẵn.
- Còn có thêm:
  - hai chế độ, Học và Thực thi (oh/12:102-105);
  - cổng G1–G4 cho vòng tài liệu (oh/12:238-251);
  - chỉ số M1–M6 và P1–P8 (oh/12:270-288);
  - hai phán quyết tách rời LEARNING_APPROVED và ENGINEERING_VERIFIED (oh/12:20).

**Chỗ dm đã khớp:**
- một con số tiến độ duy nhất;
- nhịp Phá tương đương Vế đỏ;
- câu mang đi không có tên công nghệ;
- luật đi tầng tương đương "không nhảy nấc" (oh/09);
- AI chỉ gõ phần dán ống (dm:36), tương đương phân vai thầy kèm của OmniHub (oh/12:168).

**Nên đổi** (toàn bộ là ĐỀ XUẤT):

| # | Đổi gì | Vì sao, nguồn |
|---|---|---|
| R1 | Sửa câu "theo hoc-cung-toi": hoặc ghi nguồn đúng, hoặc nhận về hai nhịp còn thiếu là **Lộ mindset** và **Cơ chế**. | Sáu nhịp của dm khác sáu nhịp của hoc-cung-toi ở 3/6 nhịp [ĐỌC sk:hoc-cung-toi:27]. Nhịp "Cơ chế" chặn được kiểu "đúng kết luận nhờ đoán" (oh/12:304). |
| R2 | Thêm **câu chuyển giao** (cùng khái niệm, hình dạng mới) vào điều kiện ĐÃ HIỂU, và yêu cầu đạt ở **hai bài liền**. | oh/10:150-152; oh/12:292. Giảng lại 3 bậc vẫn có thể chỉ là nhớ đáp án. |
| R3 | Thêm luật **cổng giả của chính việc học**: đoán đúng hết thì nâng độ khó, không coi là tiến bộ. | sk:hoc-cung-toi:78; oh/12:94 L-08; oh/12:308 |
| R4 | **Tách phiếu học khỏi đáp án.** Hiện dm in "Hiểu gì" (lời giải của "Tự kiểm") và "Đáp án EAIS" ngay trong tệp người học đọc đầu tiên, trái với nhịp 5 "Không mở trước". | OmniHub đã tách thành 10-WORKSHEET và 11-ANSWER-KEY (QD-17, oh/08:95); tệp đáp án có luật không mở trước mốc (oh/00:70). Lỡ thấy đáp án thì ghi "đã lộ" rồi xin câu chuyển giao (oh/10:25). |
| R5 | Mở đầu bằng **Buổi 0 viết mù**: 10 phút, không tài liệu, không AI. | oh/10:30. Đây là mốc gốc để đo tiến bộ thật. |
| R6 | **Sổ học có giờ**: giờ ghi dự đoán phải đứng trước giờ chấm, kèm cột "ai bắt được". | oh/10:170-198; oh/12:305-306 |
| R7 | Ở Chế độ Học, **AI không soạn hộ "Hiểu gì" rồi để người duyệt**. | oh/12:104, 108: "người chỉ duyệt bản AI soạn thì chỉ học được cách duyệt". Cột "Hiểu gì" hiện là AI viết sẵn. |
| R8 | Tách **LEARNING_APPROVED** (người giải thích và bảo vệ được) khỏi **ENGINEERING_VERIFIED** (máy kiểm). dm hiện gộp cả hai vào một chữ "ĐẠT". | oh/12:20 |
| R9 | Định nghĩa **brief** theo khuôn: 1→2→3; "Xong khi" phải TRƯỢT được; ≤ 15 dòng; ≤ 3 câu hỏi chặn; AI nhắc lại trước khi làm. Thêm luật 3 dòng khi bàn giao. | oh/12:185-199; lt/04:22 📄; lt/07:25-34 💬 |
| R10 | Áp **cổng vòng tài liệu G1–G4** cho chính dự án lò. G2: không mở vòng audit mới khi sổ chưa có thêm một dòng "ĐÃ CHẠY". | OmniHub đã trả giá: 14 vòng "AI viết → audit → AI viết", 12.093 dòng tài liệu, 0 tệp `.go` [ĐỌC oh/12:240-241; CHANGELOG:121]. Lò hiện có 15 báo cáo agent và 16 tệp `.md` (4.766 dòng); `find -name '*.go'` = 0; `opensource/lo-luyen-ai` chưa tồn tại (lệnh chạy 18:26) [SUY RA: cùng mẫu]. |
| R11 | Liều lượng: mỗi bài một việc, một tệp ngắn. Đường đọc ≤ 300 dòng. | oh/00:69-78; oh/12:309. dm hiện dài 566 dòng và vẫn đang lớn. |

---

## 6. Bài lab đề xuất (thấp → cao)

| # | Đề (hành vi) | Phép phá | Đáp án | ID |
|---|---|---|---|---|
| 1 | Cho 10 câu "X nói…" lấy từ dm và lw. Gắn mỗi câu một nhãn 🎙/🎬/📝/💡/💬 và tên người được phép gán. | Đổi một câu 📝 thành 🎙 rồi chạy kiểm `grep -F` của dm. Kiểm vẫn xanh, chứng tỏ nó không kiểm được người nói. | qit/README:13-18; qit/04:3; qit/09:6-19; lt/11:3; lw README:24-30 | T7 |
| 2 | Lệnh cập nhật với khoá không tồn tại phải bị hệ báo khác "thành công", và có một bộ đếm tăng. | Gỡ phần kiểm số dòng bị chạm: test phải đỏ. Gỡ dòng tăng bộ đếm: test cũng phải đỏ. | sk:postgres-sql-thuan:56-62; sk:hoc-cung-toi:106; sk:prometheus-do-luong:55-58 | 2.6, 5.5 |
| 3 | Cổng kiểm phải đỏ khi bộ test thật ra không chạy test nào. | Gõ sai tên test trong lệnh cổng. Cổng chỉ đếm mã thoát sẽ xanh; cổng đối chiếu theo tên phải đỏ. | sk:go-kiem-thu:25-27; sk:gitlab-ci-duong-ong:31 | 5.6, 5.1 |
| 4 | Hỏi lặp cùng một câu có nhãn đóng; quyết định cuối không được lật giữa các lần. | Dùng ngưỡng mặc định 0,5: quyết định lật. Ngưỡng chọn trên nửa bộ có nhãn: không lật. **CHƯA ĐO.** Cần khoá nhà cung cấp model hoặc một model nhỏ chạy ở máy, như phần Tự kiểm của 4.2. | qit/07:50-51; qit/07:100-103; qit/06:92-101 | 4.2, 4.3, 1.5 |
| 5 | Chọn một lời dặn đang nằm trong tệp luật (ví dụ "không gọi mạng trong giao dịch") và biến nó thành kiểm máy. | Viết một vi phạm: cổng phải đỏ. Gỡ cổng: vi phạm lọt. Cổng chưa chặn được lần nào thì chưa phải cổng. | lt/03:83, 96; LUONG:35; sk:postgres-sql-thuan:92, 151 | 2.5, 6.3, 5.6 |
| 6 | Cùng một việc giao cho agent trong hai thư mục, một tên kiểu bài kiểm tra và một tên tự nhiên. So số lời gọi tool đọc mã và kết cục. | Đổi tên thư mục. Nếu không thấy khác biệt thì ghi "không tái hiện" (kết quả hợp lệ). **CHƯA ĐO.** | lt/06:19 🎙 | 5.1, 5.3 |
| 7 | Cài sẵn 3 lỗi vào một bài nộp. Cho ba người soát: cùng họ model có đọc lý lẽ, cùng họ phiên mới, khác họ. Đếm số lỗi mỗi bên bắt được. | Gửi kèm lý lẽ của người làm: số lỗi bắt được phải giảm. **CHƯA ĐO.** | oh/12:162, 286; lt/08:13; sk:boc-video-thanh-tai-lieu:48 | 5.3 |

---

## 7. Điều danh mục đang thiếu hoặc nói sai

**Nói sai** (đã chứng minh bằng grep và đọc nhãn, lệnh ở §2):
1. **2.6** ghi "📝 QIT…". 📝 không được gán cho QIT [ĐỌC qit/04:3; qit/README:16].
2. **6.2** "What is good?":
   - nguồn trỏ vào một dòng tóm tắt của người ghi (lt/README:70);
   - nguồn thật là qit/14:26 và qit/14:112-131, nhãn 🎬;
   - thiếu nhãn 🎬.
3. **Header nhãn (dm:10)**:
   - 🎙 được định nghĩa là "grep -F thấy trong lw". Định nghĩa này không phân biệt 🎙 gần nguyên văn của LT với 🎙 phụ đề của QIT;
   - thiếu ba nhãn 🎬, 📄, 💬.
4. **2.2** dùng câu thuộc T8, sai tầng.
5. **T7, hàng LT**: ghi "T2.2" (sai), thiếu 6.3 và 1.4.
6. **T7, hàng TD**: "T2.4" là suy diễn chưa gắn 💡; thiếu hai trong ba góp ý (lt/07:30, 34).
7. **Mục A**: "Sáu nhịp theo hoc-cung-toi" khác hoc-cung-toi ở 3/6 nhịp.
8. **dm:475**: "9 luật luôn bật" trong khi bản chuẩn là "Bốn luật luôn bật" (LUONG:28).

**Thiếu:**
9. **4.5** thiếu cảnh báo 23/30 và hai phát hiện "đắt hơn cả" model (qit/07:85-90).
10. **4.4** có luật fallback mà không ghi nguồn (qit/05:70 📝). Thiếu ý ghim phiên bản và ghi tên model vào vết (qit/07:101).
11. **T5** thiếu ý nút thắt dời sang Review/Test (🎬) và thiếu câu "overfit benchmark" (🎙).
12. Sáu mục **không có dòng mindset**: 2.3, 5.2, 5.3, 5.5, 6.3, 6.4. Ứng viên cho từng mục ở §3.
13. **Header dm:21** "git grep thấy có thật" mới là mức 1 trên 4 của trích dẫn (oh/12:229).
14. **6.2** chỉ đo p50. Thiếu p99 và `L = λ × W`, thiếu luật "trung bình không đặt cảnh báo".
15. **1.4 và A** dùng chữ "brief" mà không định nghĩa.

**Rủi ro khuôn** (ĐỀ XUẤT; [SUY RA] từ tiền lệ OmniHub):
16. dm in đáp án ("Hiểu gì", "Đáp án EAIS") cạnh đề ("Tự kiểm"). Cách trình bày này rò đáp án.
17. Lò đang lặp đúng mẫu "nhiều vòng tài liệu, 0 dòng mã" mà OmniHub đã ghi là bài học (R10).

---

## 8. Chưa đọc / không chắc

- **Tệp ngoài phạm vi, không mở:**
  - `notes/learning-with/z-luannt-00-…-0511.md` (dm:475 trỏ tới, có "9 luật");
  - O1 §2, nguồn khác mà dm ghi cho sáu nhịp.
  - Cách kiểm: mở hai tệp đó và đối chiếu với LUONG-MINDSET.md và sk:hoc-cung-toi:27.
- **Danh mục đang bị sửa song song** (566 dòng lúc 18:22, trước đó ít dòng hơn). Mọi `dm:N` chỉ đúng với ảnh chụp md5 `eee9d288fe40`.
  - Cách kiểm: `grep -n "🎙\|📝" 00-DANH-MUC-HIEU-TU-GOC.md` rồi so lại bảng §2.
- **lt/06:21-22 (chấm chéo khác họ model):** không có nhãn riêng. Đề mục chung ghi "🎙 & 📄", nên chưa chắc là lời LT hay tài liệu công khai.
  - Cách kiểm: đối chiếu với tài liệu công khai mà lt/README liệt kê. Bản ghi buổi nói không có trong repo.
- **QIT 🎙** khớp phụ đề **tự động**, có nghe nhầm. LT 🎙 chỉ là gần nguyên văn và không có link bản gốc. Agent này không đối chiếu được với video.
- **Lab 4, 6, 7:** chưa chạy. Mọi số trong T4 là [ĐO-THỬ] của người ghi lw, chưa chạy lại.
- **Luật đọc:** một lần agent dùng `grep -n "" README.md | sed -n` để xem lại `lw/README.md:20-42`. Tệp này đã đọc trọn bằng Read trước đó, nhưng đây vẫn là lệch khỏi luật "chỉ đọc bằng Read" của brief.
- **An toàn:** không gặp khoá hay token nào trong 77 tệp. Không thấy tên thật của TD trong các tệp lw được git theo dõi.
