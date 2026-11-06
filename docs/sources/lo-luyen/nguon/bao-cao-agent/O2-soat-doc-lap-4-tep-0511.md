KET-LUAN: KHONG-DAT

Ký hiệu: **T1** = `/home/luannt/application/notes/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md` · **T2** = `…/learning-with/z-luannt-giai-phau-he-ai-va-lo-luyen-0511.md` · **T3** = `/home/luannt/application/notes/eais/z-luannt-eais-audit-roadmap-tich-hop-0511.md` · **T4** = `…/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md`.
Lệnh viết tắt: **GS** = `git -C …/enterprise-ai-control-layer show f24c0e9:<tệp> | sed -n` · **GG** = `git grep … f24c0e9` · **RPT** = báo cáo research ở Downloads · **VID** = `head -1` tệp chép lời · **PDF1/PDF2** = `pdftotext [-layout] <pdf> -` (arXiv 2404.13076 / Chae) · **J** = `jq` trên transcript `477a7da9….jsonl`, chỉ in loại agent và cờ, không in nội dung.

Kết luận ngắn: tôi đã đối chiếu 75 khẳng định. Phần lớn số liệu và tệp:dòng đều ĐÚNG, gồm toàn bộ tệp:dòng EAIS ở T2, 25 số dòng package ở §10, cả bảng §14 về bài báo và phần chấm 24 câu. Có **2 lỗi chặn**: kết quả đo của Jev bị nói ngược ở T2 và T3, và có một đề xuất dọn tệp làm mất dữ liệu nguồn ở T1. Ngoài ra có khoảng 15 lỗi nhỏ.

## 1. Bảng đối chiếu

| # | Khẳng định | Chỗ | Nguồn + lệnh | Kết quả |
|---|---|---|---|---|
| 1 | Báo cáo 19.760 dòng; §1–19 = 1.115, §20 = 1.183, §21 = 17.449, §22 = 13 | T1:30,134 | `wc -l`, `grep -n '^## '` RPT | ĐÚNG |
| 2 | 94,2 % (18.632 dòng) là khuôn | T1:30,270 | 18.632/19.760 = 94,29 % | SAI làm tròn: đúng là 94,3 % ("94 %" ở T4:105 thì đúng) |
| 3 | §20 = 62 playbook | T1:195 | `grep -c '^### '` dòng 1116–2298 | ĐÚNG |
| 4 | 17 trường, 9 trường giống hệt ở cả 62 | T1:196 | awk đếm giá trị khác nhau theo trường | ĐÚNG |
| 5 | Evaluation / Training decision / Câu hỏi phản biện chỉ chèn lại oracle | T1:196 | awk `index()` | ĐÚNG 62/62 |
| 6 | 32 miền × 36 lỗi = 1.152 thẻ | T1:30,216 | `grep -c '^#### TC-D'` ra 1152; 36 mã H, 32 mã D | ĐÚNG |
| 7 | Mỗi loại lỗi: 6 trường hằng + "6 trường còn lại" | T1:218–219 | awk trên H01: thẻ có 13 trường | SAI nhỏ: 6 trường hằng + **7** trường đổi (thiếu "Quan sát chi phí") |
| 8 | Nhóm ID playbook (008 Jev Choice, 033–035, 036–039, 054–059, 060–062) | T1:205–214 | grep tiêu đề PB (24 mẫu) | ĐÚNG |
| 9 | Chép lời 23.741 byte, "hello hello anh em" → "hẹn gặp lại" | T1:43 | `head -1 \| wc -c` = 23.742 (tính cả \n) | ĐÚNG |
| 10 | Dòng 7–8.130 trùng báo cáo dòng 1–8.124, 0 khác; dòng 2 = 188 byte; đuôi ~60 dòng | T1:44–46 | `diff <(sed…) <(sed…)` = 0; đuôi thực 54 dòng | ĐÚNG |
| 11 | Lời Quân IT: 2 tiếng code tay MCP; 98–99 %; "từ 1980"; 20 triệu đô / 23.000; descriptive AI training; Exolab 4 Mac Studio; "trinker"; không thích RAG / 1000 PDF; "renticentic ra" | T1:58–81 | `grep -o` trên VID | ĐÚNG, gán đúng người |
| 12 | Lab zip 13 tệp / 9.860 byte | T1:31,48 | `unzip -l` | ĐÚNG (13 mục, trong đó 3 là thư mục) |
| 13 | Lỗ dấu âm (`\b\d+`), lineage không xét run ID, 7 test | T1:279–289 | `unzip -p core.py`, test_core.py (không chạy) | ĐÚNG |
| 14 | K1: Jev dao động 0,43–0,53 (quanit-docs/03:78) | T1:90 | `sed -n 78p` | ĐÚNG |
| 15 | K2: B1 23, Jev 24, B4 25/30, bộ 64 câu ⇒ NO_JEV_NOW | T1:91 | memory `eais-jev-s4-cham-doan-2410.md:13–14`; GS ROADMAP-RAG §10.2b | ĐÚNG số (B4 = B1 + Jev) |
| 16 | "Jev ở S4 **thua luật** ⇒ NO_JEV_NOW" | T2:43; T3:63 | cùng nguồn: B0 luật 4, B1 23, Jev 24, B1+Jev 25 | **SAI** |
| 17 | Q11 "Jev bị cổng từ chối (24 vs B4 25/30)" | T3:90 | như trên | **SAI cách so**: B4 cũng dùng Jev. Kết luận ĐẠT của câu vẫn đứng |
| 18 | 35.944 dòng Go không test + 60.618 dòng test | T2:152 | `git grep -c '' f24c0e9 -- '*.go'` + awk | ĐÚNG |
| 19 | 6.280/35.944 = 17,5 % | T2:152,178 | lịch sử §9.3 dòng 216; phép chia ra 17,47 % | ĐÚNG |
| 20 | 25 số dòng package ở §10 (contracts 784 … tenants/construction 5.233) | T2:165–175 | `git grep -c` theo thư mục, bỏ `_test.go` | ĐÚNG cả 25 (tenant 553 là tính cả `meta/`) |
| 21 | ask.go:510-522 S7 ContextPackage | T2:33 | GS | ĐÚNG |
| 22 | ask.go:352-354 lịch sử chỉ ghi cho route RAG | T2:34 | GS | ĐÚNG |
| 23 | numeric.go:24 (Fidelity), binding.go:45 (BindClaims) | T2:35,117 | GS | ĐÚNG |
| 24 | pipeline.go:402-965 C0–C7; 910-965 C7 | T2:36,44,119 | `grep -n '^func \|// C'` | ĐÚNG |
| 25 | intent.go:266-268 cài 7 route, không có AGENT | T2:42; T3:60,93 | GS | ĐÚNG (266–267) |
| 26 | intent.go:410 Classify; router.go:139-265 Route | T2:38 | GS | ĐÚNG |
| 27 | rag.go:755-923 Retrieve; 699-720 visible/servable | T2:39,123 | grep `^func` | ĐÚNG |
| 28 | Lai/RRF ở rag.go:818-862 | T2:40 | GS; GG `hybrid` | ĐÚNG một phần: đây chỉ là chỗ rẽ sang `ix.hybrid`; RRF nằm ở `semantic.go:99` |
| 29 | embed.go:95-193; models.go:53-86; chat.go:82; messages.go:135 | T2:40–41,116 | grep `^func` | ĐÚNG |
| 30 | decide.go:38-101 (Choice 48, Propositions 68) | T2:43,121 | grep | ĐÚNG |
| 31 | server.go:248-342 (X-Trace-Id 262, SaveDecision 310, SaveUsage 320); 542-580 | T2:45–46; T3:66 | grep | ĐÚNG |
| 32 | app.go:554-560 meteredModel; 595-624 answerFallback; 567, 656 đếm token | T2:46,128; T3:66 | GS | ĐÚNG |
| 33 | app.go:137,151,165 tắt vai model + `log.Warn` | T3:98 | GS | ĐÚNG |
| 34 | policy.go:68-80 Holding; normalization/engine.go:62 | T2:118,123 | GS | ĐÚNG |
| 35 | CLAUDE.md: P7 (6 câu), P10 (16 miền), §14 chuỗi tool, §19 cổng + test âm, §23 latency/cost, §30 | T2:81–90; T3:18,60–67 | GS CLAUDE.md 495–1173 | ĐÚNG |
| 36 | "P1–P10, §14, §19 khoảng 250 dòng (dòng 373–884)" | T2:237 | các mục cộng lại ≈ 255 dòng, nhưng dải 373–884 là 512 dòng | MƠ HỒ |
| 37 | ROADMAP-RAG §5: 19 việc = 9 phần mềm, 3 model nhỏ, LLM bắt buộc 1 | T2:91; T3:63 | GS 210–252 | ĐÚNG |
| 38 | Số dòng: ROADMAP 2.214, DAY-DU 459, RAG 727, 05-master 85, ADR-0013 64; STATUS commit cuối `c4f6f6e` 25/10 | T3:45–50 | `wc -l`, `git log -1` | ĐÚNG |
| 39 | ADR-0013 (24/10) thay phần định nghĩa §1 của D-RM-01 | T3:46 | GS đầu ADR | ĐÚNG |
| 40 | Chấm 24 câu: ĐẠT 11 · KĐ 12 · chưa chấm 1; 4 cụm 3+4+2+3 | T3:24,105–111 | đếm lại bảng | ĐÚNG |
| 41 | `scorerFrozen = false` | T3:96 | GG | ĐÚNG ở f24c0e9 (`g7run/main.go:71`; tài liệu ghi :67) |
| 42 | 0 nhánh `if tenant == "…"` trong lõi | T3:102 | GG regex trên core/intelligence/data/execution/platform | ĐÚNG (chỉ có 2 chỗ kiểm chuỗi rỗng) |
| 43 | S7 106 câu; S4 64 câu dùng một lần | T3:95 | GG `S7-BO-CA-DOC-LAP.md:146`; memory | ĐÚNG |
| 44 | 221/225 test SKIP vì không có PG; 24 commit chưa push; 46 dòng KO-xx; 355 commit ngày 23/10; MVP 0/5 | T3:92,112,133,154; T4:77 | tệp E:17–18; lịch sử:14,39,143,147,180 | ĐÚNG theo nguồn nền (không chạy lại) |
| 45 | 76 lượt soát = 62 `Plan` + 14 `general-purpose`, không lượt nào đặt `model` | T1:826–830,915,919; T4:78 | J | ĐÚNG (giờ là 77 vì có thêm chính lượt soát này) |
| 46 | 9/76 lượt kèm lý lẽ người làm | T1:829,918 | J với 3 mẫu regex ghi trong T1 → ra 8 | KHÔNG KIỂM ĐƯỢC chính xác (phần "…" của mẫu không ghi) |
| 47 | 0/76 gắn nhãn "của bạn"; ngoặc giải thích: "của bạn" chỉ nằm trong "Việc của bạn" | T1:917 | grep ngữ cảnh | Ý chính ĐÚNG; câu trong ngoặc SAI (còn "câu trả lời cuối của bạn", "scratchpad riêng của bạn"…) |
| 48 | ĐẠT 2/9 vs 24/53, 14 lượt không có kết luận | T1:924 | 9+53+14 = 76; 22 %; 45 % | Số học ĐÚNG; cách phân loại KHÔNG KIỂM |
| 49 | Bảng 7 (6 cặp số không fine-tune) | T1:846–850 | PDF1 -layout | ĐÚNG |
| 50 | Fine-tune 0,535→0,631→0,674→0,896; nhóm đối chứng; 0,46 | T1:854–856 | PDF1 | ĐÚNG |
| 51 | Bảng 6: GPT-4 XSUM 0,73→0,32; CNN 0,94→0,89; Llama không đổi | T1:857 | PDF1 | ĐÚNG |
| 52 | GPT-4 CNN 0,877 vs 0,034; đảo vị trí 25 / 58 / 89 % | T1:852–853 | PDF1 Bảng 9, dòng 468 | ĐÚNG |
| 53 | "73.5" chỉ xuất hiện 1 lần, ở phần mở đầu | T1:877 | `grep -o` | ĐÚNG |
| 54 | Chú thích Bảng 14 trùng Bảng 13; Llama "Always 1" 0,949 / 0,933 | T1:878 | PDF1 | ĐÚNG |
| 55 | Llama 500 ví dụ: 0,454/0,793; 0,556/0,592; GPT-3.5 0,896 / 0,959; "Bảng 8–9: 0,654 / 0,035" | T1:879 | PDF1 | ĐÚNG số; nhưng 0,654 và 0,035 đều nằm ở **Bảng 8** |
| 56 | 21 trang; v1 15/04/2024; 1.000 bài mỗi bộ; 500/500; §5.2 không đo chất lượng thật | T1:834–843,866 | pdfinfo, grep | ĐÚNG ("bản duy nhất" không kiểm được) |
| 57 | Chae: EMNLP Findings 2026 tr. 33466–33482; 10 judge; chọn 20 từ 200 ràng buộc; k-NN 50,7 %; 9.000 / 4.800 lượt | T1:891 | PDF2 | ĐÚNG |
| 58 | Chae: Opus 4.7 4,01 vs 3,50 (+0,51); β_S +0,181 → +0,003; β_L +0,43, β_A +0,02; Opus +0,275 / −0,023; 6/10 đối xứng; +0,196; Feasibility −0,116; Roytburg ~90 % | T1:824,891,920; T4:125 | PDF2 | ĐÚNG |
| 59 | OmniHub `9177c8d` 05/11 16:04, 2 commit, 0 tệp `.go`, 30 skill, 12-… 327 dòng, 13-… 218 dòng | T1:637,642,732 | git log, ls, wc | ĐÚNG |
| 60 | "`bases/*.md` 5.259 dòng" | T1:637 | `cat bases/*.md \| wc -l` = 5.169 | SAI nhỏ: 5.259 là đã cộng README (90 dòng) |
| 61 | Tên "Phạm Hiếu" không có trong repo OmniHub; 08 ghi UB + "temp05 nêu thêm một người: 0 tệp nguồn" | T1:648–650 | `command grep` | ĐÚNG |
| 62 | 14 vòng / 46 giờ / 12.093 dòng / 0 `.go`; soát mù dùng Gemini, hiệu quả CHƯA ĐO; 43 phát hiện của hai người soát họ Sonnet; thư mục 777; 327 tệp / 12 MB | T1:686,703,793–800 | grep 12-…, CHANGELOG | ĐÚNG |
| 63 | notes/ 14 thư mục; eais 3.054 md, trong đó 2.922 thuộc case; asie 149, sigforge 17, rag 5, chat-crm 9, dew 3 | T2:203–204 | `find` (không mở tệp) | ĐÚNG (giờ là 15 vì `notes/lo-luyen/` tạo lúc 17:44, sau T2) |
| 64 | jev-research: 9 repo clone 24/10, 279 md | T2:205 | find, ls | ĐÚNG; "1.193 tệp mã" KHÔNG KIỂM ĐƯỢC |
| 65 | Lò đặt ở `opensource/lo-luyen-ai` "(ở máy, chưa push)" | T2:13,106,155 | `ls` | **SAI**: thư mục không tồn tại |
| 66 | Mọi neo §/dòng trong T4 (tới T1, tệp lịch sử, tệp learning-with); số dòng 237 / 158 / 950 | T4:35–65 | `grep -n '^##'`, `wc -l` | ĐÚNG |
| 67 | Q1 "vá … 9 ngày" | T4:74 | grep ở tệp 1 / tệp 2 | KHÔNG KIỂM ĐƯỢC: nguồn được dẫn không có số này |
| 68 | "Người thứ tư: … Phạm Hiếu (0 nguồn)" | T4:127 | OmniHub 08:428; T1:650 ghi [SUY RA] | NÓI QUÁ: mất nhãn SUY RA |
| 69 | "cổng phải đỏ được" (Lauren Tan); "Lauren: … không mock DB" | T2:88,168 | `command grep` learning-with @19b49fe | Không có câu nào như vậy ⇒ để trong ngoặc kép là gán lời quá tay |
| 70 | Tên "Deterministic Core, Probabilistic Edge" do báo cáo đặt | T1:29 | RPT dòng 1 | ĐÚNG |
| 71 | Tách câu nhiều ý tối đa 3; lấy top-3 | T2:72 | GG `knowledgeK = 3`; `hoi_vi.go` SplitQuestions (2–3) | ĐÚNG |
| 72 | UNKNOWN / VERIFY_MISMATCH / IDEMPOTENCY_KEY_REUSED | T2:73 | GS command.go:38,47,56 | ĐÚNG |
| 73 | E11–E14 trỏ tới ADR-0006, ADR-0010, ROADMAP-RAG §7/§8/§9 | T2:92–94 | `git ls-tree`, tiêu đề | ĐÚNG |
| 74 | P2 "chính là mindset video Quân IT" | T3:18 | VID không có cụm này; chính T1:29 cũng nói tên là do báo cáo đặt | Nói quá nhẹ ("khớp với", không phải "chính là") |
| 75 | Không lộ tên khách | cả 4 tệp | grep tên case (chỉ lấy tên thư mục, không mở) | ĐÚNG (0 lần) |

## 2. Lỗi chặn (phải sửa trước khi dùng)

**C1. Nói ngược kết quả đo của Jev**
- **Chỗ:** T2:43 ("thí nghiệm S4 thua luật ⇒ NO_JEV_NOW"), T3:63 ("Jev … **thua luật**"), T3:90 (Q11 "24 vs B4 25 / 30").
- **Vì sao sai:**
  - Nguồn cho thấy Jev **không thua**. Luật thuần B0 được 4/30, luật dò chỉ mục B1 được 23/30, Jev (B2/B3) được 24/30, B4 (= B1 rồi mới gọi Jev) được 25/30.
  - NO_JEV_NOW là vì Jev **không đạt cổng giảm ≥ 30 % lỗi**: B2 chỉ bớt 1/7 lỗi so với B1 (14 %). Không phải vì luật thắng.
  - Câu "24 vs B4 25" coi B4 như mốc luật, trong khi B4 cũng gọi Jev.
  - Hai tệp này còn mâu thuẫn với T1:91, nơi ghi đúng số.
  - Tệp học viết "luật thắng model" là dạy sai một kết quả đo, mà kết quả này lại là bằng chứng chính cho bài "luật trước".
- **Bằng chứng:** `memory/eais-jev-s4-cham-doan-2410.md:14` ("B0 4 · B1 dò chỉ mục 23 · B2/B3 Jev 24 · B4 25 /30 ⇒ Jev không qua cổng −30% lỗi"); GS `docs/ROADMAP-RAG.md` §10.2b (bảng B1 23 / B2 24 / B3 24 / B4 25; dòng "B2 bớt 1/7 lỗi so với B1 (14%)").
- **Sửa:** "Jev 24/30 (B1 + Jev 25) nhỉnh hơn luật B1 23/30 nhưng không đạt cổng −30 % lỗi ⇒ NO_JEV_NOW."

**C2. Đề xuất dọn tệp làm mất nguồn**
- **Chỗ:** T1:440, mục §10 số 5: "tách dòng 1 thành `quanit-docs/nguon/…`, bỏ phần trùng, **xoá tệp gốc**".
- **Vì sao sai:** tệp gốc không chỉ có dòng 1 và phần trùng. Còn dòng 2 (lời nhờ phân tích, 188 byte) và **đuôi 54 dòng** (dòng 8.131–8.184: đoạn dán về OmniHub và "đọc thêm cái zip"). Chính T1 §1 (dòng 44, 46) dùng hai phần này làm nguồn. Làm đúng như chữ thì mất nguồn không lấy lại được.
- **Bằng chứng:** `wc -l` = 8.184; `diff` dòng 7–8.130 với báo cáo = 0; `sed -n '8131,$p' | wc -l` = 54.
- **Sửa:** chỉ bỏ dòng 7–8.130. Giữ dòng 1, dòng 2 và đuôi 54 dòng (tách ra hoặc giữ nguyên).

## 3. Lỗi không chặn

1. **94,2 % nên là 94,3 %** (T1:30, T1:270), vì 18.632/19.760 = 94,29 %.
2. **Bảng sinh §21:** mỗi thẻ có 13 trường, là 6 trường hằng + **7** trường đổi, không phải "6 + 6" (T1:218–219, T1:455).
3. **OmniHub `bases/*.md` là 5.169 dòng**, không phải 5.259; con số 5.259 đã cộng README (T1:637).
4. **Lò `opensource/lo-luyen-ai` chưa tồn tại** nhưng T2 viết như đã có ("ở máy, chưa push") ở T2:13,106,155. Nên ghi "ĐỀ XUẤT". Ngoài ra đã có thư mục mới `notes/lo-luyen/` (17:44), cần chốt một chỗ.
5. **Gán lời Lauren Tan trong ngoặc kép** mà learning-with không có: "cổng phải đỏ được" (T2:88) và "không mock DB" (T2:168). Nên đổi thành 💡 diễn giải.
6. **T4:127 "Phạm Hiếu (0 nguồn)"** bỏ mất nhãn [SUY RA] mà T1:650 có. **T4:74 "9 ngày"** không có trong tệp nguồn được dẫn.
7. **T1:917:** câu trong ngoặc "chỉ nằm trong 'Việc của bạn'" sai chữ (có ít nhất 6 cụm khác). Kết luận 0/76 không đổi.
8. **T1:879:** hai số 0,654 và 0,035 đều nằm ở Bảng 8, không phải "Bảng 8–9".
9. **T2:40:** rag.go:818-862 chỉ là chỗ rẽ sang `ix.hybrid`; RRF thật nằm ở `intelligence/rag/semantic.go:99`.
10. **"11 pha"** (T2:16,178; T4:26) trong khi bảng có 12 dòng (P0–P11). Cần ghi rõ "11 pha cần xây, P10 chỉ đọc". Bảng ở T2:223 ghi tiêu đề "Pha lò (§10)" nhưng trộn cả mã bài của §8 (t0-1, t1-2, t2-1).
11. **T2:237:** "khoảng 250 dòng (dòng 373–884)": dải đó là 512 dòng. Nên ghi từng dải: 373–570, 681–706, 853–883.
12. **Mâu thuẫn trong T1:** T1:32 vẫn ghi "repo OmniHub không có trên máy này" mà không gạch, trong khi §13 đã clone. T1:297 cũng vậy.
13. **T3:18:** "chính là mindset video Quân IT". P2 là tên EAIS đặt; nên viết "khớp với".
14. **(d) Chạy mã tải về (T1:291):** T1 khuyên người dùng tự `cd ai_engineering_lab && python3 -m unittest …`. Rủi ro thấp: tôi đã đọc test, nó chỉ import `core` và `db` (thư viện chuẩn). Nhưng nên thêm "chạy trong container hoặc venv tách, không mạng, và chỉ sau khi đọc lại nội dung zip"; bộ phân loại an toàn đã chặn 2 lần.
15. **(e) Thông tin cá nhân (T1:639):** T1 ghi đã tự đặt danh tính git `luannt <luannt.it2002@gmail.com>` cho một repo có remote **PUBLIC** (`CHANGELOG.md:57`). Đây là email riêng của chủ dự án, ghi trong ghi chú riêng, không phải dữ liệu khách. Nhưng nên xác nhận chủ dự án đã đồng ý cho email này xuất hiện trong commit công khai. Tên "Phạm Hiếu" xuất hiện công khai ở T1 và T4, trong khi chính OmniHub đã ẩn tên người: đừng chép T1/T4 sang repo công khai.

## 4. Điều tôi KHÔNG kiểm được

- **Mọi khẳng định web, [GỐC] và [TÓM]** (không có mạng):
  - K3–K10, K13; spec MCP 2026-07-28; SDK v2 `MCPServer` (chỉ thấy khớp với mã trong RPT dòng 506–511); arXiv 2605.05538 (×5,9; 49,6 %).
  - Bài Anthropic về evals ngày 09/01/2026; τ-bench; RouteLLM; NVIDIA SLM; Chroma chunking; Snell; DistServe; ALCE.
  - Prompt caching: ngưỡng tối thiểu "512–4.096" token chưa kiểm. Giá 1,25× / 2× / 0,1× và các số Contextual Retrieval 49 % / 67 % khớp hiểu biết của tôi, nhưng chưa tra nguồn.
- **Số của Chen 2025** (r = 0,795…; HSPP 86 % / 73 %; LSPR 96,57 %), bài Wataoka, chuyện "v1 là bản duy nhất", và chuyện Shi Feng đồng tác giả.
- **§14.5 (a)(b):** "0 lần Write / Edit vào bộ câu", cách phân loại ĐẠT / KĐ theo nhóm, 4 lượt A/B của case KO. Tôi chỉ kiểm được 76 = 62 + 14 và việc không lượt nào đặt `model`.
- **"~207 nghìn dòng" của `notes/eais`:** không `wc` vì thư mục có `holdout/` và dữ liệu khách. Cũng không kiểm "1.193 tệp mã" (không rõ cách đếm), md5 các bản ở Downloads, hay tệp `.deb` Chrome.
- **Nội dung §7 của T1** (bản ChatGPT ở Downloads), các số [E] trong kiểm kê E mà T3 dựa vào (tôi chỉ đối chiếu chéo, không chạy test), và bản đồ module §3 (không mở; tệp:dòng thì tôi đã kiểm thẳng ở f24c0e9).
- **T3 §4–§5 và T2 §8–§11** là đề xuất, không có số để đối chiếu ngoài những gì đã kiểm ở trên.

Bỏ qua: tôi không chạy mã, test hay binary nào, không ghi tệp nào. `jq` chỉ in loại agent và cờ, không in nội dung prompt.
Rủi ro: C1 đang lặp ở 2 tệp, và có thể đã lan sang các ghi chú khác chưa soát.


---
## Vòng 2 (soát lại 25 chỗ sửa) — KET-LUAN: DAT
- **Phạm vi:** diff đúng 26 khối, mỗi khối sửa một dòng (T1 11 · T2 10 · T3 3 · T4 2); số dòng mỗi tệp không đổi.
- **C1 (Jev):** khớp `docs/ROADMAP-RAG.md` §10.2b ở f24c0e9:
  - B0 4 · B1 23 · B2/B3 24 · B4 25;
  - "B2 bớt 1/7 lỗi (14 %)".
- **C2:** giữ dòng 1, dòng 2 và đuôi 54 dòng.
- **Nguồn mới thêm:** đã kiểm đúng.
- **3 điểm nhỏ, điều phối đã sửa sau vòng 2** (đã kiểm `semantic.go` và `ask.go` bằng `git show`):
  - T2:76 trỏ đúng chỗ: `semantic.go:40-41`, `:137-139`, `:193-195`, `ask.go:728-743`. Thêm ghi chú: HYBRID vẫn giao phần số liệu.
  - T3:63 sửa thành "phương án tất định tốt nhất B1 23/30 (B0 chỉ 4/30)".
  - Tiêu đề bảng T2:223 sửa thành "Pha lò (§10) / bài (§8)".
- **Còn treo:** mục (e), email cá nhân trên repo omnihub công khai, chờ chủ dự án quyết.
