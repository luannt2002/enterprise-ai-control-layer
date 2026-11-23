KET-LUAN: KHONG-DAT

# Soát độc lập lượt 3 (23/11/2026, 14:25–14:47)

> Người soát (agent `reviewer`, chỉ đọc, không có công cụ ghi tệp) trả toàn văn báo cáo trong tin bàn giao; người gọi chép nguyên văn vào tệp này. Brief: `scratchpad/brief-soat-lan-3.md` của phiên. Vân tay 11 tệp đích trước và sau trùng nhau (11/11 OK).

Viết tắt: TIER `notes/ai-doanh-nghiep-tier-dac-ta.md` · HD `notes/hoi-dap-ai-rag-20261123.md` · MS `notes/ai-doanh-nghiep-mindset-tong-hop.md` · DTC `notes/ai-doanh-nghiep-do-tin-cay-luong-chuan.md` · C1 `notes/c1-adapchunk-rut-gia-tri.md` · RAG `notes/rag-luong-chunking-agentic.md` · SZ `notes/soat-z-luannt-audit-ai-20261123.md` · PT `audit-ai-flow-enterprise/PHAN-TICH-SAU-2-DU-AN-20261123.md` · SLT `audit-ai-flow-enterprise/SOAT-LO-TRINH-PLAYBOOK-20261123.md` · N `notes/du-lieu/nghien-cuu-20261123` · KSD `N/kiem_so_do.py` · KFI `N/kiem_fanin.py` · BA `admin_workgpt_dev/workgpt_master_ragbot/src/modules/bot-audit/bot-audit.service.ts`

## 0. Tóm tắt
- Phần sửa theo sổ lượt 2 hầu hết đúng: CHẶN-3, CHẶN-4, G4, G7, N1–N4, N6–N14 và các câu hỏi còn thiếu đều ĐÃ SỬA, có lệnh chứng minh. Riêng N5 mới sửa một phần.
- Kết luận KHONG-DAT vì phần mới viết có ba chỗ hỏng:
  - truy vấn `bot_no_reply` không làm đúng định nghĩa của code (AC-03 TRƯỢT, CHẶN-5);
  - chạy lại AC-04 ra lệch 1 số;
  - `kiem_so_do.py` có 3 đột biến không tương đương còn sống, trong đó có một phép kiểm mà docstring hứa nhưng code không làm.
- Còn mục CHƯA ĐO (mục 10).

## 1. AC-01: trạng thái từng mục
| Mục | Trạng thái | Bằng chứng |
|---|---|---|
| CHẶN-3 | ĐÃ SỬA | PT:19-26 giới hạn ở `src/` và ghi rõ "lời khai theo danh sách giao"; MS:5; HD:11, :123, :145-148, :159, :203. Chạy đúng 4 lệnh F9 (PT:1090-1105). workgpt: trích tên 128/369, 35.566/57.883 dòng (61,4%); mở theo danh sách 210 tệp, 21.214 dòng; hợp hai cách 338/369, 56.780 dòng (98,1%); còn 31 tệp, 1.103 dòng. ragbot: 244/652, 61.163/129.785 dòng (47,1%); hợp hai cách 652/652. scripts 5/189 tệp (46.260 dòng); alembic 12/317 (28.506 dòng). Khớp từng số ở PT:917-920 và :21-22. `find`: ragbot/tests 894, test .ts của workgpt 20, scripts .ts 4, khớp PT:23-24 |
| CHẶN-4 | ĐÃ SỬA | C1.4: If unmet ở TIER:552 khớp sơ đồ :569-574 (cả 3 cạnh lỗi về "Câu kết thúc của C0.5, cờ degraded"). C2.2: AC-02 :744 và Out of scope :747 khớp :759 "báo bịa → vùng duyệt, không tự chặn". KSD: 26/26 sơ đồ, rc=0 |
| G4 | ĐÃ SỬA | DTC:27 và :115 cùng nhãn "đọc một phần, khoảng 100k/169k" |
| G7 | ĐÃ SỬA | C1:3 khớp `cat Trash/info/*.trashinfo`: C-1.2 lấy từ `opensource/C-1`, xoá 23/11; C-1 lấy từ `ragbot/_external_refs/C-1`, xoá 19/11. C1:293, :308 đã có "Cách kiểm" |
| N1 | ĐÃ SỬA | C1:3, :412, :445. So bằng `diff -rq -x .git`: 68 mục chỉ có ở C-1.2 (đều `.pdf`), 0 tệp khác nội dung. Bản audit không có `.git`. C-1.2 có 47 commit và nhánh `codex/21-03` |
| N2 | ĐÃ SỬA | C1:435 trỏ tới `~/.local/share/Trash/files/C-1.2`; :293, :308 có cách kiểm |
| N3 | ĐÃ SỬA | DTC:115 |
| N4 | ĐÃ SỬA | DTC:51 ghi [0,63; 0,90]. awk tính Wilson: 24/30 ra [0,6269; 0,9049]; 23/30 ra [0,5907; 0,8821] |
| N5 | **SỬA MỘT PHẦN** | Mục ngưỡng DTC:155-159 đã dùng số Kev, khớp `kev/README.md:236, 450, 453` (HEAD `2074cc4`). Dòng 12 (DTC:86), dòng 13 (:87) và dòng 29 (:113) vẫn 0 lần nhắc "Kev" hay "README" (đếm bằng grep) |
| N6 | ĐÃ SỬA | TIER:11; pha 0 ở :981 và :987; nguồn của "5–25" ghi ở :711, và `vietnamese_specifics.md:104` có câu đó. Nhưng số này lan sang HD:115 và MS:118 mà không kèm nguồn (L-6) |
| N7 | ĐÃ SỬA | KFI:76-109 đã đọc câu kết luận; đột biến F3 (cùng lớp M5) ra rc=1. Còn lỗ ở câu kế bên: F5, mục 2 |
| N8 | ĐÃ SỬA | SLT:34 khớp RAG:64 và `eval_and_production.md:127`. SLT:36 dẫn `model.py:205`, đúng dòng `class PointerHead` |
| N9 | ĐÃ SỬA | PT:784 dẫn `:97`, :786 dẫn `:120`, khớp `bankfeeds.service.ts`. Đoạn "Tool update_info" đã dời vào E5 (PT:873) |
| N10 | ĐÃ SỬA | Các dòng MS:52, 64, 76-77, 93, 104, 113, 131, 145, 151 đều có chỗ trỏ. Tôi mở 11 chỗ trỏ (w5a:41; r3b:250 (R3B-32); r3c:236, 266, 288, 49, 279; r3d:208, 222; r3a:57; `_16_prompt_token_squeeze.py:23-27`): đều đúng chủ đề |
| N11 | ĐÃ SỬA | MS:220 gán phản hồi thích/không thích cho F1/F3. MS:222 và PT:957 cùng một cách đếm: OCR là 1 cửa có 2 bộ parse. Đây là đổi quy ước, vì r3a:282 đếm "2 engine OCR"; tệp đã ghi rõ trong ngoặc |
| N12 | ĐÃ SỬA | HD:14-16, :133: 6 script đo + 3 cổng = 9 tệp `.py` trong N; 13 tệp `do_db_160_*.sql` |
| N13 | ĐÃ SỬA | RAG:114 |
| N14 | ĐÃ SỬA | PT:956 khớp `admin_gdpr.py:64-66`, docstring `request_log_repository.py:248-262`, `squashed_baseline.sql:243-251`. grep policy hay RLS cho `chat_histories` trên baseline và 317 tệp migration ra 0. Hai dòng khớp thô đều là `CREATE INDEX ... ON chat_histories` |
| Câu hỏi thiếu ở hỏi đáp | ĐÃ SỬA | §10 (03:36Z) và §11 (04:32Z hai câu, 04:35Z, 04:37Z, 05:02Z, 05:05Z) khớp transcript (mục 6). Mới thấy thêm: câu 04:23Z chưa có (L-8) |

Thêm: KFI so với bản chép lúc 12:38 trong scratchpad chỉ có dòng thêm, 0 dòng xoá, nên không có chuyện nới cổng cho xanh. Quét dấu vá tạm (`skip`, `noqa`, `except: pass`, `--force`…) trên KSD, KFI và `chay_do_db_160.sh`: 0.

## 2. AC-02: phá thử hai cổng
Cách làm: `python3 -I -B <cổng> <(sed … TIER)`, không tạo tệp. Mỗi neo `sed` khớp đúng 1 dòng (`grep -c` ra 1), và `diff` xác nhận chỉ 2–4 dòng đổi.

Trên bản thật: KSD in "26 thành phần, 0 chỗ thiếu", rc=0. KFI in "thành phần=26 cạnh-bảng=42 cạnh-đồ-thị=42 tiêu-đề-có-fan-in=15 lệch=0", rc=0.

**kiem_so_do.py**

| Đột biến | rc | Kết luận |
|---|---|---|
| S1: C1.4, đổi nhãn "thiếu điều kiện" thành "chưa ghim" | 1 | chết |
| S2: C2.9, đổi nhãn lỗi thành "trục trặc" | 1 | chết |
| S3: C0.8, đổi "5.1 Diagram" thành "5.1 Sơ đồ" | 1 | chết |
| S7a: C2.10, bỏ nhãn "thiếu điều kiện" | 1 | chết |
| S4: C2.2, "báo bịa" trỏ tới Chặn (dựng lại lỗi CHẶN-4) | 0 | Sống, nhưng tương đương theo phạm vi cổng tự khai (KSD:8 "chỉ kiểm CÓ nhánh"). Hệ quả: lỗi loại CHẶN-4 chỉ có người đọc bắt được |
| S5: C2.2, cạnh treo `S -- đạt -->` | 0 | **Sống, không tương đương.** KSD:6 hứa "không có cạnh treo", nhưng KSD:24, :32 chỉ bỏ qua dòng không khớp mẫu |
| S6: C2.9, xoá cạnh lỗi, gắn nhãn "không lỗi" cho cạnh thành công | 0 | **Sống, không tương đương.** Mẫu FAIL ở KSD:25 khớp chữ "lỗi" nằm trong "không lỗi" |
| S7b: như S7a, thêm tiêu đề lệch `**C2.10. Chọn` | 0 | **Sống, không tương đương.** Cổng in "25 thành phần" mà vẫn rc=0; KSD:38-43 không đòi đủ 26 thành phần (KFI:114 thì có đòi) |
| S8: C1.4, viết cùng cạnh đó bằng cú pháp hợp lệ `-->\|thiếu điều kiện\|` | 1 | Đỏ oan (cổng đóng lại khi gặp ca đúng). Cổng chỉ đọc dạng `-- nhãn -->`, mà KSD:3-6 không nói rõ điều này |

**kiem_fanin.py**

| Đột biến | rc | Kết luận |
|---|---|---|
| F1: cột C0.2, "trực tiếp 3" thành 6 | 1 | chết |
| F2: xoá cạnh `C24-->C04` | 1 | chết |
| F3: câu kết luận, "C0.2 (14)" thành 6 | 1 | chết |
| F4: TIER:25, "C0.1 hỏng thì 21" thành 20 | 1 | chết |
| F6: tiêu đề C1.3, "gián tiếp 5" thành 6 | 1 | chết |
| F7: bỏ C1.1 khỏi nhóm "cùng 3" | 1 | chết |
| F5: TIER:70, "C0.7 chỉ có fan-in 3 theo cột" thành 4 | 0 | **Sống, không tương đương.** KFI:83 chỉ đọc câu đầu tiên sau "Fan-in gián tiếp" |

Kết quả: 10/10 đột biến thuộc các lớp lỗi chính mà hai cổng nhắm tới đều đỏ, bản thật xanh. Còn 4 đột biến không tương đương sống sót: S5, S6, S7b, F5.

## 3. AC-03 và AC-04: phép đo DB (SZ §11.4)
**Truy nguồn.** Tôi đọc đủ 13 tệp `.sql`. Mọi số ở SZ:327-374 đều truy được về một tệp:
- `chi_doc`, `bo_sung`, `chon_viec`: 92.356, 6.816, các giá trị enum, các bảng CRM, 256/2.391, 701/727/3.911, 89–92, 241, 49–53/2.135, 42, 2.066, top bot, CONTACT_CARD, 1.189;
- `latest`: 1.071 dòng, mốc 09/07 07:08, số tin khớp latest, watermark;
- `conversation`: 7.061 hội thoại, `last_time`;
- `mui_gio`: phân bố theo giờ; `wm_time`: khoảng id 55.959–91.065;
- `bot_no_reply`: 3.768 / 305 / 327 / 342;
- `cron_audit`, `cron_wm` (DB ragbot_dev): 11.950 lượt, 0 lỗi, 300 giây, 38 lần trễ, `cron_job_settings`.

Quét 13 tệp tìm lệnh ghi (INSERT, UPDATE, DELETE, DDL, SET, BEGIN, COPY…): 0. Đối chứng dương bắt được 1.

**Tính lại bằng awk:** 305/3.768 = 8,09%; 256/2.391 = 10,71%; 241/701 = 34,38%; (256+49)/2.391 = 12,76%; (256+53)/2.391 = 12,92%; 2.391 − 256 = 2.135; 61+41+172+53 = 327. Tất cả khớp.

**Đối chiếu code.** Các dòng được trích đều đúng chỗ: BA:371-376, :403-428, :426, :479-491, :164-178; `cron.manager.ts:54-58` (EVERY_5_MINUTES); `reengage.handler.ts:11, :68`; `w5b…md:23-25`. Nhưng có hai lỗi:
- **TRƯỢT.** Code chỉ nhận tin có `latest.receiver_id = b.uid` (BA:425), tức tin gửi thẳng tới bot. `do_db_160_bot_no_reply.sql` không có điều kiện này, và chính dòng 4 của nó ghi "peer … là receiver (nhóm) với chat nhóm". Vậy câu "tái dựng đúng định nghĩa của code" ở SZ:360 sai. Các số 3.768, 327, 342 và 8,1% có mẫu số rộng hơn định nghĩa của code; phần thừa CHƯA ĐO. Kết luận "0 nhãn từ 08/2026" và lớp 2 vẫn đứng (xem AC-04).
- SZ:351 viết "Chỉ `bot-audit` còn đọc nó" là sai. `modules/bot/bot.repository.ts:163-168` (hàm `findUserInfoByBot`, được gọi ở `bot.service.ts:535`) cũng đọc `messagesLatest` để lấy tin cuối của từng khách. Vậy còn một tính năng nữa đang hiện dữ liệu cũ từ 09/07/2026.

Bảng chân trị (đầu vào → code → SQL):

| Đầu vào | Code (BA:404-427) | SQL `bot_no_reply` | |
|---|---|---|---|
| Khách nhắn 1-1 cho bot, 10 phút không ai trả lời, lượt quét trễ, tin có trong latest | bắn nhãn | đếm | khớp |
| **Khách nhắn trong nhóm Zalo (receiver là nhóm), không ai trả lời** | không bao giờ bắn | đếm vào mẫu số | **lệch: SQL không có nhánh loại ca này** |
| Khách nhắn 1-1, bot trả lời sau 2 phút | không bắn | không đếm (`next_time` ≤ 5 phút) | khớp |
| Tin do bot gửi (đối chứng) | không bắn | không đếm (`sender_id <> bot_uid`) | khớp |
| Tin khách sau 09/07/2026 | không bắn (không khớp `message_id` trong latest) | đếm | đúng chủ ý: đây là lớp 2 |

**AC-04.** Chạy `bash chay_do_db_160.sh uat_workgpt_ai do_db_160_latest.sql`, rc=0. Kết quả nguyên văn, rút gọn:
```
tong 1071 | moi_nhat 2026-07-09 07:08:00
2026-04 1526 20 | 2026-05 567 12 | 2026-06 1410 36 | 2026-07 975 36
2026-08 240 0 | 2026-09 446 0 | 2026-10 692 0 | 2026-11 330 0
watermark 93348 | max_id_tin 93348
```
Khớp SZ:348, phần tháng 08–11 của SZ:349, và SZ:372. **Lệch một số:** SZ:349 ghi tháng 04–07 có "20–36" tin mỗi tháng; số thật là 20, 12, 36, 36, tức 12–36.

## 4. AC-05: sơ đồ trong đặc tả tier
- C1.4 và C2.2 khớp AC và If unmet của chính chúng (xem bảng mục 1).
- Tôi soát cả 26 sơ đồ. 14 sơ đồ từng lệch ở lượt 2 nay đều khớp: C0.1 (:203-204, :209-210), C0.2 (:242), C0.3 (:270, :277, :280), C0.5 (đủ 9 nhánh, :336-341), C0.7 (:403), C0.8 (:437), C1.2 (:503, :505), C1.5, C1.6 (đủ 3 vùng, :637-639), C1.7 (:664), C2.3 (:786-787), C2.5 (:835-844), C2.7 (:889), C2.8 (:924).
- Mâu thuẫn mới, không chặn:
  - Sơ đồ tổng TIER:140-142: C2.2 nằm chung nút CHK với C1.5, và lối ra "trượt" duy nhất dẫn về R0 "Từ chối cố định", không có lối vào vùng duyệt. Người chỉ đọc sơ đồ này dễ biến detector thành cổng chặn, tức đúng lớp lỗi CHẶN-4. Nút GEN (C1.4) cũng không có cạnh lỗi. HUM ghi "C1.7" cho vùng chuyển người của C1.6.
  - C2.2 :758-759: hai nút H và RV không có cạnh ra, nên không rõ câu đã gắn cờ có được giao hay không.
  - C1.3 :543: bước "tín hiệu nghĩa" (gọi model) không có cạnh lỗi. Cổng không thấy, vì nó đếm theo cả sơ đồ, không theo từng nút gọi model.
  - C1.8: nút N khai hai nhãn khác nhau ở :693 và :701.
- Cú pháp mermaid: quét tĩnh 28 khối, 0 ký tự `()"` và 0 ngoặc lồng trong nhãn. Chưa dựng hình: CHƯA ĐO.

## 5. AC-06: câu "mọi tệp" và số không có nguồn
- Câu độ phủ "mọi tệp" không giới hạn `src/`: **0**. Các câu còn lại hoặc có chữ "trong `src/`", hoặc là câu trích lời khai sai của người khác (SZ:122, HD:146, HD:186).
- Số không có nguồn hoặc sai số. Tôi quét toàn bộ HD, SZ §0 và §11, các dòng N10 của MS, và PT ở F0, F9, E, F2, F3:
  - HD:115, MS:118 "5–25 điểm": không ghi nguồn. HD:3 nói số được chép từ hai báo cáo, nhưng hai báo cáo đó không có số này;
  - SZ:349 "20–36": có lệnh, nhưng số sai (đúng là 12–36);
  - PT:20-24 liệt kê phần ngoài `src/` chưa đủ: ragbot còn `reports/` (1 tệp `.py`) và `conftest.py`; workgpt còn `sql/` (6 tệp), 3 schema prisma và vài tệp `.js`. PT:20 nói "chưa ai mở", trong khi PT:941 đã mở `alembic/squashed_baseline.sql`.

## 6. AC-07: đối chiếu transcript
Lệnh `jq` trên `54411838…jsonl`, lấy tin user, queue-operation, attachment `queued_command` và text của assistant.

| Mục hỏi đáp | Transcript | |
|---|---|---|
| §10, 03:36Z | Tin 03:36:31, cuối tin "phân tích sâu hơn tất cả cái này … hiểu hết tất cả vấn đề". Trả lời 03:39:32: "Bốn phát hiện nặng … cả bốn đúng", "41 tệp trên tổng 1.041" | khớp |
| §11, 04:32Z (hai câu) | Hỏi 04:32:20 và 04:32:59. Trả lời 04:32:29 "Xong rồi"; 04:34:14 "Chưa hết", 126/326 (~39%), 132/536 (~25%), ~61%/~47% số dòng | khớp |
| §11, 04:35Z và 04:37Z | Trả lời 04:36:48 "20 tệp, khớp từng byte"; 04:38:54 "gom 6 câu" | khớp |
| §11, 05:02Z và 05:05Z | Trả lời 05:03:38 "Chưa xong hết … KHONG-DAT"; 05:08:17 "Đang chạy 8 việc song song" | khớp |
| §12, 06:21Z và 06:35Z | Hỏi 06:21:54; tin xếp hàng 06:35:05; "160 là máy test" lúc 06:34:35; "có user, pass mà" lúc 06:44:01 | khớp |
| §13, 06:45Z | Gõ lúc 06:44:26, model nhận lúc 06:45:35. Trả lời 06:47:32: 1.282 dòng, 183 tệp, 4 ý, bước 0–4, ứng viên (a)(b)(c) | khớp |

Kiểm phụ: `wc -l` tệp kế hoạch ra 1.282; EAIS có 183 tệp Go không phải test, 44.943 dòng. Bỏ sót: câu 04:23:09 "sao rồi??" (trả lời 04:23:38) không có ở §11.

## 7. Danh sách lỗi
**Trục yêu cầu**
- **CHẶN-5, yêu cầu (i), AC-03.** `N/do_db_160_bot_no_reply.sql` thiếu điều kiện của BA:425. Vì vậy câu ở SZ:360 sai, và các số ở SZ:52, :364-367, :376, HD:221, PT:984 có mẫu số rộng hơn định nghĩa. Đề xuất (tôi không sửa): thêm `AND w.receiver_id = w.bot_uid` vào CTE `cust`, hoặc tách hai cột 1-1 và nhóm; chạy lại rồi sửa ở cả ba tệp. Đổi chữ "Bắt được": đây là tỉ số nhãn trên số ca, không phải phần giao của hai tập.
- Lỗi không chặn:
  - **L-1** SZ:349: sửa "20–36" thành "12–36".
  - **L-2** SZ:351: thêm `bot.repository.ts:163-168` vào danh sách chỗ đọc `messages_latest` và vào phần cách sửa.
  - **L-3** KSD (S5, S6, S7b). Đề xuất: báo mọi dòng có `--` mà mẫu EDGE không tìm được đích; không tính nhãn "không lỗi" là nhánh lỗi; so số thành phần với số hàng của bảng. Hoặc sửa docstring cho đúng việc code làm.
  - **L-4** KFI (F5): đọc cả câu "fan-in N theo cột".
  - **L-5** N5: DTC dòng 12, 13, 29 chưa dùng số Kev.
  - **L-6** HD:115, MS:118: ghi nguồn cho "5–25".
  - **L-7** Sơ đồ tổng TIER:140-142 cùng 3 chỗ lệch nhỏ ở mục 4.
  - **L-8** HD §11: thêm câu 04:23Z.
  - **L-9** PT:20-24: liệt kê đủ phần ngoài `src/`.
  - **L-10** (ngoài 11 tệp) `N/chay_do_db_160.sh:16-17`: `psql "$DSN"` được bash trên máy chủ mở rộng. Vì vậy chuỗi kết nối kèm mật khẩu superuser nằm trong argv của `timeout` và `docker` (người khác trên box dùng chung thấy được qua `ps`) và trong Cmd của container suốt lúc chạy, trái với chú thích ở :3-4. Lượt AC-04 của tôi cũng chịu đúng điều này trong vài giây; tôi không in chuỗi đó ra. Câu "ép chỉ đọc phía server" ở SZ:315 thực chất là mặc định phiên do client xin qua PGOPTIONS, và vai superuser có thể `SET` lại. Đề xuất: chạy `sh -c 'exec psql "$DSN" …'` bên trong container, dùng vai chỉ đọc, và sửa câu chữ.
- **Phạm vi.** Không có danh sách tệp được phép cho tác giả, và hai thư mục không phải git, nên không so được bằng `git diff --name-only`. Ghi nhận các tệp ngoài 11 tệp: `~/.agents/rules/box.md` (HD:223, theo lời chủ máy lúc 06:34Z), sổ việc L11 (SZ:358), `chay_do_db_160.sh` và 13 tệp SQL, `kiem_duong_dan_tai_lieu.py`, `thu_parse_tien_ragbot.py`. Tệp nào cũng có lý do ghi trong văn bản.

**Trục tiêu chuẩn**
- Không có tệp tiêu chuẩn cấp dự án: `notes/` và `audit-ai-flow-enterprise/` không có AGENTS.md, CLAUDE.md hay CONTRIBUTING.md, và không phải git. Tôi chấm theo `~/.agents/AGENTS.md` và `~/.agents/rules/*.md`.
- AGENTS.md "Số đưa vào kết luận phải từ lệnh VỪA chạy": vi phạm ở L-1.
- AGENTS.md "Tách rạch ròi Đã chứng minh / Mới nghi": SZ:338 và :360 xếp phép đo vào "đã chứng minh … đúng định nghĩa" (CHẶN-5).
- AGENTS.md "Cổng … phá thử, chứng minh vế ngược": vi phạm ở L-3.
- box.md "không in mật khẩu ra": vi phạm ở L-10.
- Phần đạt: mọi lệnh Python trong tài liệu dùng `-I -B`. Quét 14 mẫu khoá bí mật trên 11 tệp ra 0; đối chứng dương bắt 2 dòng giả, không bắt dòng thường.

## 8. Vân tay sha256 của 11 tệp
- Lúc bắt đầu (14:25:08): `29f7f5d6…92f` tier · `64de8d10…f3c` hoi-dap · `ab2f64d5…51e` mindset · `c3f439a5…41` do-tin-cay · `6762b3bf…f28` c1 · `ff9ec43a…10b` rag · `ba962d8c…731` soat-z · `f68fba98…85da1f` PHAN-TICH · `43e14606…d475` SOAT-LO-TRINH · `d7a18c7c…bdef` kiem_so_do · `430129d4…a4d` kiem_fanin.
- Lúc kết thúc (14:47:29): `sha256sum -c scratchpad/van-tay-truoc-soat-3.txt` (bản đủ 64 ký tự của người gọi, lúc 14:24) ra **11/11 OK**. Bản đủ này trùng với bản tôi chụp lúc bắt đầu.

## 9. Lệnh đã chạy (đều chỉ đọc; Python luôn chạy `-I -B`)
```bash
sha256sum <11 tệp>                                                    # đầu, cuối, và -c với tệp vân tay của người gọi
cd $N; python3 -I -B kiem_so_do.py $TIER; python3 -I -B kiem_fanin.py $TIER          # rc=0, rc=0
python3 -I -B kiem_so_do.py <(sed -e '<S1..S8>' $TIER); python3 -I -B kiem_fanin.py <(sed -e '<F1..F7>' $TIER)
grep -c '<neo>' $TIER; diff <(sed …) $TIER | grep -c '^[<>]'
python3 -I -B $N/do_phu_doc.py …                                      # đúng 4 lệnh F9 ở PT:1097-1105
find ragbot/{tests,…} / workgpt … | wc -l; diff -rq -x .git <C-1 bản audit> Trash/files/C-1.2; git rev-list --count --all; cat Trash/info/C-1*.trashinfo
LC_ALL=C awk                                                          # Wilson và các tỉ lệ của 11.4
sed -n / awk trên BA, cron.manager.ts, reengage.handler.ts, bot.repository.ts, bot.service.ts, schema.prisma, admin_gdpr.py, request_log_repository.py, squashed_baseline.sql, bankfeeds.service.ts, kev/README.md, kev/model.py, ghi chú w5a, w5b, r3a–r3d
grep -ciE '<lệnh ghi>' do_db_160_*.sql                                # 0; đối chứng dương 1
bash chay_do_db_160.sh uat_workgpt_ai do_db_160_latest.sql            # AC-04, rc=0
python3 -I -B kiem_duong_dan_tai_lieu.py <5 tệp blueprint> ~/application/opensource/enterprise-ai-control-layer   # 31/31, 9/9, 0, 0, thiếu 8/14
jq trên transcript                                                    # user, queue-operation, queued_command, text của assistant
grep 14 mẫu khoá; find … -newer van-tay-truoc-soat-3.txt              # 0 __pycache__
```

## 10. Điều tôi không kiểm được
1. **Phần tin nhóm trong 3.768, 327 và 342: CHƯA ĐO.** Brief chỉ cho một truy vấn DB và cấm tạo tệp `.sql` mới. Cách đo: thêm vào `bot_no_reply.sql` cột `count(*) FILTER (WHERE c.receiver_id = c.bot_uid AND …)` rồi chạy.
2. **12 tệp SQL còn lại:** tôi mới truy nguồn và tính lại phép chia, chưa chạy lại.
3. **Dựng hình mermaid:** cần node, mà luật nhà không cho chạy trình thông dịch tự do; tôi mới quét tĩnh.
4. **AC-06 chưa vét hết số trong DTC, RAG, C1 và TIER.** Phần này dựa vào mẫu đã kiểm ở lượt 2.
5. **Tác giả đã tự thử đột biến nào:** 11 tệp không ghi lại. Tôi chỉ chắc S5–S8 và F4–F7 là lớp mới so với M1–M5 của sổ lượt 2.
6. **Ảnh hưởng của `findUserInfoByBot` lên giao diện:** chưa đo.
7. **Kiểu cột `time` của `messages_latest`:** tôi suy ra từ schema Prisma, chưa kiểm trên DB.

Quan sát ngoài phạm vi: lúc 14:35 và 14:40 có một phiên khác tạo `N/chay_do_db_local.sh` và `N/sao_db_goc_ve_local.sh`. Tôi không mở và không chạy hai tệp này. Các tin của chủ máy lúc 07:25Z, 07:33Z và 07:35Z đến sau brief nên tôi không xét.
