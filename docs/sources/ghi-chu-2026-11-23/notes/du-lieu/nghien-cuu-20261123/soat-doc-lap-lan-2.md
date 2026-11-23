KET-LUAN: KHONG-DAT

# Soát độc lập lượt 2: 8 tài liệu phiên 23/11/2026

Người soát chỉ đọc. Tôi chấm theo yêu cầu gốc (a)–(h) và theo nguồn: repo C-1.2 và Kev trong Thùng rác, code hai dự án, 14 ghi chú gốc audit, 13 ghi chú nghiên cứu, notes gốc, transcript phiên 54411838. Tôi không chấm theo lời giải thích của người viết. Vân tay sha256 của 8 tệp lúc bắt đầu và lúc kết thúc trùng nhau. Tệp duy nhất tôi chủ động ghi là tệp này (sự cố ở mục 10).

## 1. Bảng 8 tệp (trục yêu cầu)

| # | Tệp | YC | Kết luận | Lý do |
|---|---|---|---|---|
| 1 | `notes/c1-adapchunk-rut-gia-tri.md` | (a) | DAT | Đối chiếu 34 mục với repo: 31 khớp, 3 lệch không chặn (N1, N2). Regex, thưởng, cache, rerank đều chạy lại hoặc mở code, đều khớp |
| 2 | `notes/rag-luong-chunking-agentic.md` | (b) | DAT | G2, G3 sửa đúng; chạy lại hai script thăm dò, khớp từng dòng; 0 lệch số mới |
| 3 | `notes/ai-doanh-nghiep-do-tin-cay-luong-chuan.md` | (c) | DAT | CHẶN-1: tiền đề sai đã gỡ; số Kev chép đúng README (7/7). Còn 3 lỗi không chặn: nhãn Magesh ở :115, Wilson 24/30 ghi 0,91 (đúng là 0,90), các dòng 12, 13, 29 chưa dùng số Kev (N3–N5) |
| 4 | `notes/ai-doanh-nghiep-tier-dac-ta.md` | (d) | **KHONG-DAT** | CHẶN-2 sửa đúng (cổng rc=0, 4/4 đột biến đỏ). Nhưng **CHẶN-4**: 2 sơ đồ 5.1 trái AC hoặc tiền điều kiện của chính thành phần (C1.4, C2.2); 14/26 sơ đồ thiếu nhánh "thiếu tiền điều kiện"; cú pháp mermaid CHƯA ĐO |
| 5 | `notes/hoi-dap-ai-rag-20261123.md` | (e) | **KHONG-DAT** | :144 lặp lại khẳng định phủ sai của CHẶN-3. Câu 03:36Z (phân tích sâu README của agent kia) và 3 câu hỏi trạng thái (04:32Z, 04:35Z, 05:02Z) không có mục hỏi đáp. :13, :130 ghi "5 script đo" (lúc bắt đầu soát thư mục có 6) |
| 6 | `audit-ai-flow-enterprise/SOAT-LO-TRINH-PLAYBOOK-20261123.md` | (f) | DAT | Trả lời đúng câu "roadmap này đúng không"; G5 sửa đúng 4/4; 16 chỗ dẫn: 15 khớp, 1 lệch nhỏ (N8) |
| 7 | `audit-ai-flow-enterprise/PHAN-TICH-SAU-2-DU-AN-20261123.md` | (g) | **KHONG-DAT** | **CHẶN-3**: câu "mọi tệp nguồn của hai repo đều đã có người mở" sai như viết; lệnh F9 không còn ra số của F0. F2: tôi mở code 10/11 phát hiện mức Cao, cả 10 đều đứng |
| 8 | `notes/ai-doanh-nghiep-mindset-tong-hop.md` | (h) | **KHONG-DAT** | :5 lặp lại CHẶN-3. 12 khẳng định không có trong 7 tệp kia, chỉ có ở ghi chú gốc hoặc SPT, mà tệp không trỏ tới (N10). 2 mâu thuẫn nhỏ (N11). Không thấy mâu thuẫn lớn với 6 tệp kia |

## 2. Lỗi CHẶN (đều đã chứng minh)

### CHẶN-3 · (g), lan sang (e) và (h): độ phủ "mọi tệp nguồn" sai như viết, và F9 không tái lập F0

Tài liệu ghi:
- `PHAN-TICH…md:19`: "mọi tệp nguồn của hai repo đều đã có người mở: workgpt 369/369, ragbot 652/652"; bảng F0 `:897-902` đặt tên cột "ragbot (`.py`)".
- `hoi-dap…md:144`: "mọi tệp đều đã có người mở"; `mindset-tong-hop.md:5`: "đã phủ mọi tệp".

Bằng chứng 1, phạm vi. Mẫu số chỉ gồm `ragbot/src` (652 `.py`) và các tệp `.ts` không phải test trong `workgpt/src` (369). Ngoài phạm vi đó:
- `ragbot/scripts`: 189 tệp `.py`, 46.260 dòng. Chỉ 5 tên tệp xuất hiện trong mọi ghi chú gộp lại; 0 tệp nằm trong danh sách giao.
- `ragbot/alembic`: 317 tệp `.py`, 28.506 dòng; 12 tên tệp được nhắc. Đây là nơi có seed quyền mà F-H4 dựa vào.
- `ragbot/tests`: 894 tệp; workgpt có 20 tệp test `.ts`. Chính `PHAN-TICH…md:107` tính mẫu số "1.041 tệp nguồn = 389 `.ts` + 652 `.py`", tức có 20 tệp test của workgpt, trong khi F0 chỉ phủ 369.

Bằng chứng 2, chạy đúng lệnh F9 (`PHAN-TICH…md:1070-1083`) hôm nay:

| Hàng F0 | Tệp ghi | F9 chạy lại | Bỏ PHAN-TICH khỏi `--notes` (chỉ 7 ghi chú cũ) |
|---|---|---|---|
| workgpt, trích tên | 132/369; 36.460 dòng (63,0%) | 178/369; 37.779 (65,3%) | 128/369; 35.566 (61,4%) |
| workgpt, hợp hai cách | 338/369; 56.780 dòng (98,1%) | 367/369; 57.860 | 338/369; 56.780 (khớp) |
| workgpt, còn lại | 31 tệp, 1.103 dòng | 2 tệp, 23 dòng | 31 tệp, 1.103 dòng (khớp) |
| ragbot, trích tên | 244/652; 61.163 (47,1%) | 260/652; 67.293 (51,8%) | 244/652; 61.163 (khớp) |
| ragbot, hợp hai cách | 652/652 | 652/652 (khớp) | 652/652 (khớp) |

Nguyên nhân: `--notes` của F9 có chính tệp PHAN-TICH, và tệp này được thêm Phụ lục F sau lúc đo. Riêng con số 132/369 thì cả hai cách đều không ra.

Bằng chứng 3, nguồn gốc con số. Phần "mở theo danh sách" lấy từ `danh-sach/*.txt`. Các tệp này tạo lúc 12:06, trước 6 ghi chú (12:23–12:46), nên đó là danh sách giao việc, tức lời khai. Tôi kiểm thêm: cả 6 ghi chú đều nêu tên đủ mọi tệp được giao, 578/578, kèm vai trò. Lời khai có hồ sơ, nhưng vẫn là lời khai. F0 ở `:905` ghi đúng điều này; câu tóm tắt ở `:19` thì bỏ mất.

Vì sao chặn: yêu cầu (g) là "đọc hết, hiểu hết". Câu tóm tắt báo xong toàn bộ, trong khi khoảng 500 tệp `.py` của ragbot nằm ngoài `src/` chưa ai mở, và lệnh dùng làm bằng chứng không còn ra số đã báo. Chính `hoi-dap…md:142` cảnh báo đúng lỗi này: "Lời khai độ phủ của agent phải đếm lại."

Đề xuất (tôi không sửa):
- ghi đúng phạm vi ("mọi `.py` trong `ragbot/src`; mọi `.ts` không phải test trong `workgpt/src`") và liệt kê phần còn ngoài phạm vi;
- khoá `--notes` của F9 vào 7 ghi chú cũ (bản này tái lập đúng hàng "hợp" và hàng ragbot), hoặc ghi rằng số đo được lấy trước khi thêm Phụ lục F;
- sửa theo ở `hoi-dap…md:144` và `mindset-tong-hop.md:5`.

### CHẶN-4 · (d): hai sơ đồ 5.1 trái AC hoặc tiền điều kiện của chính thành phần

| Thành phần | Văn bản quy định | Sơ đồ vẽ | Hệ quả |
|---|---|---|---|
| C2.2 (`tier-dac-ta.md:664`, `:667`, sơ đồ `:670-678`) | AC-02 (neg): "detector báo bịa nhưng câu đã qua kiểm trích → đi vùng duyệt, **không** tự chặn"; Out of scope: "dùng làm phán quyết cuối" | `S -- trượt --> B[Chặn]` | Người cài theo sơ đồ sẽ biến detector thành cổng chặn, trái phán quyết dòng 22 của báo cáo độ tin cậy |
| C1.4 (`:497`, sơ đồ `:510-520`) | "If unmet: … LLM lỗi thì câu kết thúc" | `L -- lỗi hoặc rỗng --> K[Trả trích nguyên văn, cờ degraded]` rồi sang C1.5 | Cùng một lỗi mà văn bản và sơ đồ cho hai hành vi khác nhau |

Bảng chân trị (đầu vào → văn bản đòi → sơ đồ cho):

| Đầu vào | Văn bản đòi | Sơ đồ cho | |
|---|---|---|---|
| C2.2: detector "trượt", câu đã qua C1.5 | vùng duyệt | Chặn | sai |
| C1.4: LLM timeout | câu kết thúc | trả trích nguyên văn | sai |
| C1.6: router học trả vùng thấp (ca thật, không có nhánh) | chuyển người (user story: 3 vùng) | không có cạnh, luồng dừng im | thiếu |
| C2.1: encoder đang tắt (đối chứng) | lui về C1.6 | lui về C1.6 | đúng |

Kết quả kiểm 26 sơ đồ (bảng đủ ở mục 4):
- nhánh đúng: 26/26;
- nhánh lỗi: 22/26 (thiếu ở C0.8, C1.6, C1.8, C2.3);
- nhánh thiếu tiền điều kiện: 12/26 (thiếu hoặc lệch ở 14 sơ đồ);
- ngoài 2 mâu thuẫn trên, còn 6 chỗ lệch nhẹ với AC: C0.1, C0.7, C1.6, C1.7, C2.5, C2.8.

Đề xuất: sửa C1.4 và C2.2 cho khớp văn bản (hoặc sửa văn bản); thêm nhánh "If unmet" cho 14 sơ đồ; thêm một cổng máy so nhánh sơ đồ với AC, giống `kiem_fanin.py`.

## 3. Trục tiêu chuẩn

Không có tệp tiêu chuẩn cấp dự án: `notes/` không phải repo, `audit-ai-flow-enterprise` là bản chép. Tôi chấm theo `~/.agents/AGENTS.md` và `~/.agents/rules/*.md`.
- AGENTS.md, "Đòi LỆNH… Bằng chứng = lệnh tự chạy lại được": F9 không tái lập F0 (CHẶN-3); `c1…md:435` vẫn `cd ~/application/opensource/C-1`, thư mục này không còn (N2).
- AGENTS.md "làm qua loa: báo xong hết" và lessons.md "không tin agent tự khai": câu "mọi tệp nguồn" dựng trên danh sách giao (CHẶN-3).
- AGENTS.md "Số đưa vào kết luận phải từ lệnh vừa chạy": "5 script đo" (N12) và câu "Tệp này chưa qua người soát độc lập" (`tier-dac-ta.md:9`) đã cũ.
- Tách "đã chứng minh / mới nghi": các tệp đều có nhãn; không thấy chỗ trình bày số [snippet] như sự thật.

## 4. Bảng 26 sơ đồ 5.1 của đặc tả tier

| TP | Đúng | Lỗi | Thiếu tiền đk | Lệch với AC hoặc tiền điều kiện |
|---|---|---|---|---|
| C0.1 | ✓ | ✓ | ✓ | AC-03 đòi báo lỗi lúc khởi động, sơ đồ trả 403 từng request; AC-02 (tenant trong body) không có nhánh |
| C0.2 | ✓ | ✓ | ✓ | lỗi parse không có nhánh |
| C0.3 | ✓ | ✓ | ✗ | thiếu nhánh "không có SOP"; thiếu nhánh code chạy lỗi hoặc timeout, và người dùng từ chối xác nhận |
| C0.4 | ✓ | ✓ | ✓ | — |
| C0.5 | ✓ | ✓ | ✗ | vẽ 3/9 nhánh kết thúc (AC-03) |
| C0.6 | ✓ | ✓ | ✓ | — |
| C0.7 | ✓ | ✓ | ✗ | If unmet "chỉ chạy bóng", sơ đồ "chặn merge" |
| C0.8 | ✓ | ✗ | ✓ | AC-02 (rủi ro cao → bắt buộc C1.7) không có nhánh |
| C1.1 | ✓ | ✓ | ✓ | — |
| C1.2 | ✓ | ✓ | ✗ | If unmet "dense-only, ghi degraded" không có nhánh |
| C1.3 | ✓ | ✓ | ✓ | — |
| C1.4 | ✓ | ✓ | ✗ | **trái** If unmet (CHẶN-4) |
| C1.5 | ✓ | ✓ | ✓ | "Chặn hoặc sửa", trong khi AC-01 ghi "bị chặn" |
| C1.6 | ✓ | ✗ | ✗ | user story 3 vùng, router học chỉ vẽ 2 |
| C1.7 | ✓ | ✓ | ✗ | AC-01 "sửa nháp phải duyệt lại", sơ đồ "huỷ" |
| C1.8 | ✓ | ✗ | ✗ | — |
| C2.1 | ✓ | ✓ | ✓ | — |
| C2.2 | ✓ | ✓ | ✗ | **trái** AC-02 (CHẶN-4) |
| C2.3 | ✓ | ✗ | ✗ | AC-01 (đổi thực thể hoặc số → không gợi ý) không có nhánh |
| C2.4 | ✓ | ✓ | ✓ | — |
| C2.5 | ✓ | ✓ | ✗ | user story "3–5 vòng, có lập kế hoạch", sơ đồ "viết lại 1 lần"; AC-02 không có nhánh |
| C2.6 | ✓ | ✓ | ✓ | — |
| C2.7 | ✓ | ✓ | ✗ | AC-02 (không thắng → không bật) không có nhánh |
| C2.8 | ✓ | ✓ | ✗ | AC-02 (đổi model, prompt, index → về canary) không có nhánh |
| C2.9 | ✓ | ✓ | ✗ | — |
| C2.10 | ✓ | ✓ | ✓ | — |

## 5. Ghi chú không chặn (đã chứng minh)

- **N1 · c1, bản C-1 thứ ba ngoài Thùng rác.** `audit-ai-flow-enterprise/ragbot/_external_refs/C-1` còn trên máy (và trên server 130). Thư mục này không có `.git`, có 120 tệp; `diff -rq` với `Trash/files/C-1.2` ra 0 tệp khác nội dung và 68 tệp PDF chỉ có ở C-1.2. Vì vậy:
  - `:445` "Dọn Thùng rác rồi thì không còn bản nào" sai: code vẫn còn;
  - `:412` gọi bản đó là "Bản C-1 đầy đủ" cũng sai: nó thiếu lịch sử git (47 commit, nhánh `codex/21-03`) và 68 PDF.
- **N2 · c1, lệnh và CHƯA ĐO.** `:435` `cd ~/application/opensource/C-1` không chạy được nữa (thư mục đã vào Thùng rác). Hai mục CHƯA ĐO ở `:293` (126 test) và `:308` (prompt mới chưa chấm lại) không kèm cách kiểm.
- **N3 · do-tin-cay, nhãn Magesh.** `:27` đã ghi "đọc một phần, khoảng 100k/169k ký tự", còn `:115` (dòng 31) vẫn ghi "[independent · read in full]". Nguồn `hallucination_causes.md:132`: 100k/169k.
- **N4 · do-tin-cay, Wilson 24/30.** `:51` ghi [0,63; 0,91]. Tính lại: [0,6269; 0,9049], làm tròn là 0,90.
- **N5 · do-tin-cay, chấm lại Kev chưa trọn.** Các dòng 12, 13, 29 và mục ngưỡng `:153-155` không dùng số của Kev, dù README có số đúng chủ đề:
  - `README.md:236`: Kev-9B đặt ≥0,9 lên câu sai ở 2,4% câu hỏi nguồn mới;
  - `:236`, `:450`: "calibrated by default", và một nhiệt độ duy nhất "can't reorder confidences";
  - `:453`: "Changing option order can change an answer".

  Phán quyết các dòng đó vẫn cùng chiều với README. Đây là thiếu chiều sâu, không phải sai tiền đề.
- **N6 · tier, ba lỗi nhỏ.**
  - `:9` "Tệp này chưa qua người soát độc lập" đã cũ (chính `:64` nhắc người soát).
  - Mục 7 (`:870-871`) xây C0.6 ở pha 0, trong khi C0.6 dựa vào C0.1, mà C0.1 xây ở pha 1.
  - `:633` "5–25 điểm" lấy từ `vietnamese_specifics.md:104`, không có trong hai báo cáo, trái câu `:9` "Số trong tệp này chép từ hai báo cáo đó".
- **N7 · cổng `kiem_fanin.py` không đọc câu kết luận.** Đột biến M5 đổi câu ở `:64` thành "C0.2 (6)" mà cổng vẫn rc=0. Hiện câu `:64` và `:19` đều đúng (tôi tính tay đủ 26 hàng).
- **N8 · SOAT-LO-TRINH `:34`.** Câu "parse PDF→HTML là gốc của cải tiến ở Uber [báo cáo]" lệch nguồn. `rag…md:64` và `eval_and_production.md:127` ghi cách sửa là loader Google Docs, trong đó LLM chuyển bảng sang markdown; còn html2text là cách đã thử và hỏng. Ngoài ra `:36` dẫn `kev/model.py:209`, còn lớp `PointerHead` bắt đầu ở `:205`.
- **N9 · PHAN-TICH, hai lỗi nhỏ.**
  - E1 (`:777`, `:779`) dẫn `bankfeeds.service.ts:93` và `:114`; dòng thật là `:97` (`Math.round(Number(args.amount))`) và `:120` (`durationMonths`).
  - `:1086` là đoạn mồ côi "Tool `update_info`", nằm sau khối lệnh F9, đúng ra thuộc E5.
- **N10 · mindset, 12 khẳng định không có trong 7 tệp kia.** Tệp tự hứa ở `:3` rằng chi tiết "nằm ở tệp được trỏ tới", nhưng 12 khẳng định sau chỉ có ở ghi chú gốc hoặc SPT và không có đường trỏ:
  - `:46` `sheet_formula_render`/`[[P]]` (w5a:41);
  - `:58` từ chối khởi động khi role DB đi vòng RLS; health worker báo `down`;
  - `:70` "PASS" của analytics là tỉ lệ có trả lời (r3b:284);
  - `:71`, `:107` golden set sinh ở `temperature=0.7` (r3c:236);
  - `:107` mặc định `temperature=0.3`;
  - `:87` seed thiếu 4 quyền (r3c);
  - `:98` ngưỡng semantic cache per-bot xuống tới 0,0 (r3d:208);
  - `:98` bảng ngưỡng 0,92/0,20/0,85/0,90 của playbook (SPT P72);
  - `:125` `served_chunks`;
  - `:139` 46/136 tệp hạ tầng (r3a:57);
  - `:145` "comment ghi nhầm là token".

  Tôi mở code kiểm 2 khẳng định, cả hai đúng: `_07_llm_sampling_defaults.py:6` (0.3) và `bot_limits.py:160-165` (min 0.0).
- **N11 · mindset, hai mâu thuẫn nhỏ.**
  - `:214` gán việc mất phản hồi 👍/👎 cho F-H3; thật ra đó là F3/F1 (R3a N03, R3b 08).
  - `:216` ghi "5 cửa SSRF", trong khi F-H6 ghi "4 cửa ngoài H5" cho ragbot, cộng thêm ảnh của workgpt.
- **N12 · hoi-dap `:13`, `:130` "5 script đo".** Lúc tôi bắt đầu soát, thư mục có 6 script (`kiem_fanin.py` không có trong danh sách).
- **N13 · rag `:114`.** Câu "và cái nhánh thưởng nguyên cụm" bị lỗi chữ.
- **N14 · F-H5, cách gọi "Xoá theo GDPR là giả" hơi mạnh.**
  - `admin_gdpr.py:64-66` có xoá mềm `messages.content`.
  - `request_log_repository.py:242-273` chỉ đếm, và docstring ghi đó là chủ ý.
  - Lỗ thật nằm ở `chat_histories` (`squashed_baseline.sql:243-251`: không có cột tenant, không có policy RLS); đường xoá không chạm tới bảng này. Phần này đúng.

## 6. Đối chiếu CHẶN và G của lượt 1

| Mục | Trạng thái | Bằng chứng |
|---|---|---|
| CHẶN-1 | Đã sửa đúng phần chặn; chấm lại chưa trọn (N5, không chặn) | `do-tin-cay:11, :64, :88, :196`; `tier:643`; `mindset:97` khớp `kev/README.md:3, 13, 19, 236, 450, 453`, `model.py:205-212`, HEAD `2074cc4`, remote `jaredpalmer/kev`. Grep 7 tệp: 0 câu "chưa tồn tại" hay "không có thiết kế" |
| CHẶN-2 | Đã sửa đúng | `kiem_fanin.py` rc=0, 26 thành phần, 42 cạnh bảng bằng 42 cạnh đồ thị. Tôi tính tay đủ 26 hàng (trực tiếp và gián tiếp): khớp. Đột biến M1–M4 đều đỏ (rc=1); lỗ M5 ở N7 |
| G1 | Đã sửa đúng | `c1:25, :399`; `rag:38, :54`; `do-tin-cay:50` (0,87 khớp `RESULTS_STRATEGY_SELECTION_40.md:61`; 0,9007 là của bộ 29); `tier:71, :350`; `hoi-dap:36` |
| G2 | Đã sửa đúng | Chạy `thu_regex_c1.py`: 5 chuỗi có dấu ra `[]`; "Thong tu 09/2020" ra `['tu 09']`. Chạy `thu_bonus_c1.py`: 4/4 câu, chunk đúng 1,00, chunk sai 1,00, đối chứng 0,00. Khớp `rag:109-116`, `c1:211-212` |
| G3 | Đã sửa đúng | `rag:394` khớp `retrieval_stack.md:167-170`: 32,68 / 74,61 / 76,69 / 72,38 / 73,90 / 70,34 |
| G4 | Sửa chưa đúng | `do-tin-cay:27` đã sửa, còn `:115` thì chưa (N3); `rag:132, :372` nhất quán, có lời giải thích |
| G5 | Đã sửa đúng | `number_format.py:48-57, :59-63` (bảng gập dấu thiếu `à`); lệnh awk ra QUA, QUA, CHAN; đã nhắc 2 chốt ở `ENTERPRISE_AI_PLAYBOOK.md:125`; RRF đo bằng `thu_cliff_ragbot.py` |
| G6 | Đã sửa đúng (5/5 ý) | Mục lục trỏ tới SOAT; "14 ghi chú"; câu hỏi 03:47Z có ở §7; tỉ lệ 53:1 khớp `dew-routine…md:165`. Lỗi mới phát sinh: N12 và `:144` (CHẶN-3) |
| G7 | Sửa chưa đúng | Ý 1 đã sửa (`c1:3`, hai bản trong Thùng rác, khớp `.trashinfo`), nhưng lại phát sinh N1 (bản thứ ba). Ý 2: `:207`, `:211` đã giải bằng đọc code và chạy thử; `:182`, `:218` có cách kiểm; `:293`, `:308` chưa có (N2) |
| G8 | Đã sửa đúng | `ghi-chu-con-lai…md:84` (`b1a1ebd`, "chờ chủ dự án chọn khuôn"); `lich-su-phien…md:81, 87, 88, 99`; `eais-2…md:133`; đủ 10 số ở `do-tin-cay:6-9` |
| G9 | Đã sửa (26/26 thành phần có sơ đồ mermaid) | Phát sinh CHẶN-4 |

## 7. Đối chiếu số đã lấy mẫu

| Tệp | Mục đã kiểm | Khớp | Lệch | Chi tiết |
|---|---:|---:|---:|---|
| (a) c1 | 34 | 31 | 3 | Khớp: HEAD `95afe362c428` (04/05/2026); 31/47 commit; 8 commit "Claude"; 0 LICENSE; 4.366 và 16.111 dòng; 126 test trong 14 tệp; `evaluate_ragas.py` 1.548; cờ recompute `true`; số từ 1.956/886/572/547/1.139 trên 120/120/110/110/110 câu; regex `:16-19`; cache `:43/:222/:263`, không chỗ nào xoá; `:306`; `:134`, `:141`, `:95`; `app.py:848`, `:112-114`, `:455`; `config.py:116`; blob 0/28 (đối chứng 28/28); 48 tệp nhắc "AdapChunk"; `STATE_SNAPSHOT.md:412`; `.gitignore:114`; bộ 40 ra 50%, 80/30/70/20, conf 0,87. Lệch: N1 (2 câu), N2 |
| (b) rag | 21 | 21 | 0 | 9 chuỗi regex, 4 câu thưởng, 6 số ColBERT/BGE-M3, dòng cache, nhãn Magesh |
| (c) do-tin-cay | 32 | 30 | 2 | 10 số chủ máy; 7 mục Kev; Wilson 3/132, 39/145, 23/30, 0/94; 0,98^50 = 36,4%, 0,98^100 = 13,3%, 0,05^(1/8) = 68,8%, 0,99^5 = 95,1%, 299; 3 tham chiếu G8; conf 0,87. Lệch: N3, N4 |
| (d) tier | 26 hàng fan-in + 42 cạnh + 15 tiêu đề + 2 câu tóm tắt + 13 số chép | tất cả | 0 về số | Lệch nằm ở sơ đồ (CHẶN-4) và nguồn "5–25" (N6) |
| (e) hoi-dap | 13 | 11 | 2 | Khớp: 53:1; F5 thêm 14 điểm, 3 điểm không cần đăng nhập; 131 khẳng định, 27,5%; 0/8 T0; 41/1.041; 14 và 28 ghi chú; `VIEC-DANG-MO`, `phu.py`, `xoa_duoc.py` có thật; câu trả lời 03:47Z khớp transcript. Lệch: N12, `:144` |
| (f) SOAT-LO-TRINH | 16 | 15 | 1 | `number_format` (2); "4 ngàn" ra 4 (đọc code); lệnh awk; 0,125/1,25; playbook `:121/:125/:131`; RRF 0,0164, giữ 1 (đối chứng giữ 4); `rerank.py:256`, `:362-363`; mặc định cliff, sàn 0,2, k=60, trọng số 0,5/0,5; `tool-executor:212-239`, `:233-236`, `:94`; câu README Kev; 131/36/47 (SPT `:54-66`). Lệch: N8 |
| (g) PHAN-TICH | 44 | 39 | 5 | Khớp: kích thước 6 danh sách; 578/578 tệp được nêu tên; 31 tệp còn lại là khai báo (grep 0 dòng logic); F1 11/11; F2 H1, H2, H3, H4, H5, H6 (validate-link), H7, H8, H10, H11; F7 `:237` so với `:241-248`; F7 13+42+30+6+23+17 = 131; 1.041 = 389+652; K15 15 và 22/88; S67 121/152. Lệch: F9/F0 (2 hàng), câu "mọi tệp nguồn", E1 (N9), đoạn `:1086` |
| (h) mindset | 21 | 17 | 4 | Khớp: 7 bất biến và cổng 9 câu (`mindset-va-do.md:41, :55-63`); 7 số fan-in; Kev 2,4%; 15/88; 6/27 và 3 ngoài tệp; 8 nguyên tắc; MCP/Report Builder 0; 27,5/35,9; 2 số đối chiếu code (N10). Lệch: `:5`, N10 (12 câu, tính là 1 mục), N11 (2) |

## 8. Quét bí mật

Quét 14 mẫu: `AKIA…`, `sk-`, `sk-ant-`, `ghp_`, `github_pat_`, `glpat-`, `xox[baprs]-`, `AIza`, khối PEM `PRIVATE KEY`, JWT, URI có `user:pass@`, cặp `api_key|secret|password|token|access_key = giá trị ≥16 ký tự`, `hf_`, `Bearer`.
- Đối chứng dương đưa qua stdin bằng `printf`: 7/7 dòng giả bị bắt, dòng thường không bị bắt.
- Trên 8 tệp: 0/0/0/0/0/0/0/0.
- Các chữ "secret", "mật khẩu", "Password" ở `PHAN-TICH…md:115, 494, 525, 540, 545, 549, 575, 576, 662, 727, 942, 982` đều là chữ mô tả; kiểm mẫu "từ khoá = giá trị" trên 4 dòng nghi ra 0.
- Không in giá trị nào.

## 9. Lệnh đã chạy (chỉ đọc; Python chỉ chạy `-I -B`)

```bash
N=~/application/notes/du-lieu/nghien-cuu-20261123; A=~/application/opensource/audit-ai-flow-enterprise; G=$A/ghi-chu-goc-20261123; D=$G/danh-sach; T=~/.local/share/Trash/files
sha256sum <8 tệp>                                    # đầu và cuối lượt: trùng
cd $N; python3 -I -B thu_regex_c1.py $T/C-1.2/adapchunk/retriever.py; python3 -I -B thu_bonus_c1.py $T/C-1.2/adapchunk/retriever.py
python3 -I -B thu_cliff_ragbot.py $A/ragbot/src/ragbot; python3 -I -B thu_nen_prompt_ragbot.py $A/ragbot/src
python3 -I -B kiem_fanin.py ~/application/notes/ai-doanh-nghiep-tier-dac-ta.md                        # rc=0
python3 -I -B kiem_fanin.py <(sed 's/trực tiếp 3: C0.4, C1.2, C1.8 · gián tiếp 14/trực tiếp 6: C0.4, C1.2, C1.8 · gián tiếp 14/' <tier>)   # M1 rc=1; tương tự M2–M5
# do_phu_doc: đúng lệnh F9 (PHAN-TICH:1070-1083); thêm biến thể OLD7 = 7 ghi chú cũ (bỏ PHAN-TICH); thêm --src $A/ragbot/{scripts,alembic,tests} với --notes $G $A/PHAN-TICH… $A/SOAT-PLAYBOOK…
while read n p; do grep -qF "$(basename $p)" <ghi chú>; done < $D/r3a.txt          # tương tự cho 6 danh sách: 578/578
cd $T/C-1.2 && GIT_OPTIONAL_LOCKS=0 git log -1 main; git rev-list --count main; git rev-list --count --all; git log --all --format=%an | sort | uniq -c
cat tests/test_*.py | grep -cE '^\s*(async\s+)?def test_'                           # 126
cd QA/rescored_12docs_answer/reports && <vòng jq + awk của c1 §11>                  # 1956/886/572/547/1139
comm -12 <(find $T/C-1.2/adapchunk -type f | git hash-object --stdin-paths | sort -u) <(find $A/ragbot/src $A/ragbot/tests -type f | git hash-object --stdin-paths | sort -u) | wc -l   # 0 (đối chứng 28)
diff -rq --exclude=.git $A/ragbot/_external_refs/C-1 $T/C-1.2                       # 0 tệp khác nội dung, 68 PDF chỉ ở C-1.2
sed -n / grep trên: retriever.py, app.py, config.py, kev/README.md, kev/model.py, number_format.py, rerank.py, tenant_context.py, shared/rbac.py, health_models.py, test_health_models_endpoint.py, idempotency_key.py, jwt_token_service.py, squashed_baseline.sql, bot_admin_routes.py, router.py, jwt_auth.py, token_budget.py, chat_worker/pipeline.py, admin_gdpr.py, request_log_repository.py, ai_specs.py, google_link_service.py, give_feedback.py, app.py (ragbot), bankfeeds.service.ts, tool-executor.service.ts, chat-api-key.guard.ts, _07_llm_sampling_defaults.py, bot_limits.py
LC_ALL=C awk (Wilson; luỹ thừa); awk của SOAT-LO-TRINH:35                         # QUA QUA CHAN
jq trên transcript 54411838: user (string và array), queue-operation, attachment queued_command, text của assistant 03:36–05:10Z
grep 14 mẫu khoá trên 8 tệp; đối chứng dương: printf … | grep -c                  # 7
```

## 10. Điều tôi không kiểm được, và sự cố của lượt soát

Không kiểm được:
- **Cú pháp mermaid: CHƯA ĐO.** Trên máy có mermaid 11.12.0 trong `~/Applications/antigravity-ide/resources/app/node_modules/mermaid`. Nhưng muốn chạy nó phải dùng node, có DOM, và tự viết script; ràng buộc của lượt này không cho phép chạy trình thông dịch tự do. Tôi thay bằng quét tĩnh. Theo luật lexer ở `dist/chunks/mermaid.core/flowDiagram-NV44I4VS.mjs:2300` (trạng thái `text`, luật 115 `[^\[\]\(\)\{\}\|\"]+`), các ký tự `()[]{}|"` trong nhãn không có ngoặc kép sẽ làm vỡ cú pháp. Quét 31 khối (tier 28, c1 1, SOAT 2): 0 ký tự như vậy, 0 lồng ngoặc. Hai khối của PHAN-TICH dùng nhãn có ngoặc kép.
- **F-H9** (circuit breaker kẹt HALF_OPEN): chưa mở code. Với F-H6 tôi chỉ mở phần `validate-link`; với F-H5 chưa kiểm "chat_histories được nạp lại cho LLM"; với F-H10 chưa kiểm route tạo binding.
- **E3** (`thu-path-injection.js`): không chạy, vì phải dùng node.
- **Agent có đọc thật hay không:** tôi chỉ kiểm được rằng ghi chú nêu tên đủ 578/578 tệp kèm vai trò. Mức hiểu thì máy không đo được.
- **Transcript:** tôi so danh sách câu hỏi của chủ máy và 4 câu trả lời (03:47Z, 03:50Z, 04:01Z, 05:05Z). Chưa so từng câu trả lời khác trong chat với hoi-dap. Câu "lặp lại 7 lần trong phiên" (`hoi-dap:148`) chưa đếm.
- **Nguồn web** (arXiv, tài liệu hãng, văn bản luật): không mở mạng; tôi chỉ đối chiếu với ghi chú gốc.
- **Số của Kev** do tác giả tự báo; tôi không chạy eval của Kev.
- **Test của C-1, ragbot, workgpt:** không chạy (brief cấm).
- **Phạm vi "tệp nguồn":** tôi chấm theo định nghĩa mà chính `PHAN-TICH…md:107` dùng (1.041 = 389 `.ts` + 652 `.py`) và theo nghĩa thường của "mọi tệp nguồn của hai repo". Nếu chủ máy chỉ muốn `src/`, phần CHẶN-3 thu lại thành sửa câu chữ và sửa F9.

Sự cố của lượt soát:
- Một lệnh `jq` in quá dài, nên harness tự lưu đầu ra thành `~/.claude/projects/-home-luannt-application/54411838-dcf5-458a-92ca-7cb7f6adf668/tool-results/bl7ikho9z.txt` (33.444 B, có nội dung transcript). Tôi đã xoá đúng tệp đó ngay sau đó.
- Trong lúc soát, một phiên khác (không phải người soát) đã tạo:
  - `notes/box/harvest/` (13:20);
  - `nghien-cuu-20261123/kiem_duong_dan_tai_lieu.py` (13:24) và `thu_parse_tien_ragbot.py` (13:26);
  - `notes/soat-z-luannt-audit-ai-20261123.md` (13:35).

  Tôi không mở và không chạy các tệp đó.
- Sau khi chạy các script: `find -name '__pycache__' -o -name '*.pyc'` ra 0 ở `ragbot/src`, `admin_workgpt_dev`, `C-1.2`, `kev` và thư mục nghiên cứu. Số tệp không đổi: `ragbot/src` 652, `admin_workgpt_dev` 482, `C-1.2` 217, `kev` 3.086.
