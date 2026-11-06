# Vòng 1

KET-LUAN: KHONG-DAT
Độ phủ: 01 có 142 lần xuất hiện `tệp:dòng` (khoảng 105 tham chiếu phân biệt). Đã kiểm 105/105, lệch hoặc trỏ sai 6 (E1, E3 đến E7) và có 1 chỗ dẫn nguồn thiếu (E2, ngoài 105). Lệnh K1–K26: đọc cú pháp 26/26, chạy lại hoặc chạy tương đương 25/26, hỏng 1 (K18). 02 có 29 trích dẫn nguồn (learning-with@19b49fe, omnihub, skill) và đã kiểm 29/29, thêm 12 nhãn mindset, 4 khung "của anh" và chuỗi kiểm leak. NHAT-KY có 15 dòng `[ĐO]`, kiểm lại được bằng lệnh chỉ đọc hoặc tệp `log/` là 6, không truy được 9.

Lưu ý: lúc kiểm lab, tôi lỡ chạy `grep -c` vào `lab/.env`. Công cụ phân quyền đã chặn nên không có nội dung nào được đọc. Tôi không thử lại.

## Bảng lỗi

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| E1 | 01:46 | CHẶN | Câu "Ba lần sau cùng (base core, tenant thật, 05/11) không có trong repo: chỉ có ở ghi chú và ở CHO" vượt quá điều đã đo và tự mâu thuẫn. K21 chỉ đo cụm "base core". CHO nằm trong repo. Lần #8 (tenant thật) có mã `cmd/chatbridge` và CHO:58-63,63,178 trong repo. | `git grep -il 'base core' f24c0e9` → rc=1 (0 kết quả). `git log c4f6f6e..f24c0e9` có `31c17b0 cmd/chatbridge: cầu webhook…`. CHO:63 = D-KO-ANH. | "Hai lần (base core, 05/11) không có trong repo ở f24c0e9: chỉ có ở ghi chú [K21: `git grep -il 'base core'` = 0]. Lần #8 (tenant thật) có dấu vết trong repo: `cmd/chatbridge` (31c17b0) và CHO:58-63,178." |
| E2 | 01:50 | NHỎ | Mốc "19/10 21:01" ghi nguồn ADR-0001 và CHO:21. ADR-0001:12 chỉ ghi "Ngày 19/10", không có giờ. Giờ 21:01 nằm ở `04-core-mvp.md:8`. | `git show f24c0e9:docs/04-core-mvp.md \| sed -n 8p` → "(user, 19/10/2026 21:01)". | Thêm `04-core-mvp.md:8` vào cột nguồn của hàng #1. |
| E3 | 01:73 | NHỎ | "L0–L6 đã gộp (STATUS:18-21)", nhưng STATUS:18-21 chỉ liệt kê L1, L2, L3, L4, L6, L5, L5b, không có L0. | `git show f24c0e9:docs/STATUS.md \| sed -n 18,21p`. | Đổi thành "L1–L6 đã gộp (STATUS:18-21)", hoặc nêu L0 ở nguồn khác. |
| E4 | 01:133, 01:233, K14 (dòng 271) | NHỎ | `bridge.go:113-135` lệch. Hàm `answererFor` nằm ở 109-133: comment 109-113, `func` ở 114, dòng 134 trống, 135 là comment của `imageAnswerer`. | `grep -nE 'func \(b \*bridge\) answererFor\|^// answererFor'` → 109, 114. `sed -n 114,133p` kết thúc bằng `return b.ans` ở 132. | Dùng `bridge.go:109-133`. Sửa K14 thành `sed -n '96,100p;109,133p'`. |
| E5 | 01:192 (§6 hàng 10) | NHỎ | "F14:123" là dòng 05/11 "tạm dừng case". Nội dung "gốc lỗi G1" nằm ở F14:129. | `sed -n 123p` và `sed -n 129p` của `/home/luannt/application/notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md`. | Đổi thành "F14:129 (G1)". |
| E6 | 01:247 (§8) | NHỎ | "ADR-0011:233 'Mã chưa viết'" trích sai dòng. Câu đó ở ADR-0011:4. Dòng 233 lại nói "Làn 0 đã gộp", mâu thuẫn. | `git show f24c0e9:docs/adr/0011-phase1-hanh-dong-co-kiem-soat.md \| sed -n '4p;233p'`. | "ADR-0011:4 'Mã chưa viết' (lệch với :233 'Làn 0 đã gộp')". |
| E7 | 01:117 | NHỎ | Lệnh `git log … -- cmd/eais/unit_test.go` được trình bày là ra 3 commit `71d0207, 9720b78, 0684a2f`. Thực tế ra 7 dòng, kể cả `31c17b0` (cầu chat), và hàm `TestKhongCoDuongGoiModelThatCauChat` ở `unit_test.go:309`. | `git log --format='%h %s' f24c0e9 -- cmd/eais/unit_test.go` → `0684a2f, 9720b78, 31c17b0, 71d0207, eb3d64c, 297f64a, ec12af4`. | "…→ 3 commit mở vai (71d0207, 9720b78, 0684a2f); lệnh còn trả 31c17b0 (nới cho cầu chat) và 3 commit cũ." |
| E8 | 01:259 (K2), 01:21 | NHỎ | "24 commit sau origin/main chưa push" nhưng K2 đo `c4f6f6e..f24c0e9`, không đo origin/main. Kết quả khớp: 24. | `git rev-list --count origin/main..f24c0e9` → 24. | Thêm vào K2: `git -C $E rev-list --count origin/main..$R` ⇒ 24 (origin/main là ref cục bộ chưa fetch). |
| E9 | 01:275 (K18) | NHỎ | K18 dùng đường dẫn tương đối `notes/eais/...` nên chạy từ `$E` hỏng, vì `notes/` không nằm trong repo EAIS. | Chạy nguyên văn → 2 dòng "No such file". `notes/eais` ở `/home/luannt/application/notes/eais`. | Đặt `N=/home/luannt/application/notes/eais`, rồi `grep -n 'D-RAG-09' $N/z-luannt-eais-v6-gia-tri-2610.md $N/z-luannt-eais-audit-luong-tier-2710.md`. |
| E10 | 01:239 (§7) | NHỎ | "2.703 dòng mã" của `execution/reports` không có lệnh K. Số đúng. | Tổng `wc -l` các `.go` không phải `_test` ở `f24c0e9:execution/reports` = 2703 (6581 nếu tính cả test). | Thêm K27: `for f in $(git -C $E ls-tree -r --name-only $R execution/reports \| grep '\.go$' \| grep -v _test); do git -C $E show $R:$f \| wc -l; done \| paste -sd+ \| bc` ⇒ 2703. |
| E11 | 01:206 (§6.1) | NHỎ | "PG dùng một lần cho 221 test cần PG" thiếu nguồn. Số nằm ở F15 (hàng 0.2 của §4.2) và không có nhãn. | `sed -n 134p` của F15 ra "221 test cần PG". | Thêm "(F15:134, theo ghi chú, chưa đo lại)". |
| E12 | 01:5, 01:74-75 | NHỎ | F09 và F13 xuất hiện ở §2.1 nhưng "Viết tắt" chỉ định nghĩa F14, F15, F12. | grep "F09" và "F13" trong 01. | Thêm F09 và F13 vào dòng Viết tắt, kèm tên tệp. |
| E13 | 01:266 (K9) | NHỎ | `sed 's#.*/##'` bỏ tên thư mục. Đầu ra của lệnh không cho thấy `h6` và `0a` chỉ có manifest. | `ls-tree -r --name-only f24c0e9 docs/g7/holdout-h6/` và `holdout-0a/` mỗi nơi 1 tệp: `holdout-manifest.json`. | Bỏ `sed`, hoặc chạy riêng từng thư mục. K8 cũng in 14 dòng, không chỉ :71 và :141. |
| E14 | 02:56 | CHẶN | Phiếu lộ đáp án. Hàng "Unknown unknowns" tự nhận "tên chủ đề thôi" nhưng ghi "con số 23/30". Đó đúng là kết quả "luật S4 (B1) 23/30" mà T4-5 (02:148) bảo "đoán số trước". Đáp án nằm ở 00:469-472 và 03:153. | `grep -n '23/30' 00-DANH-MUC… 03-BAN-CHAT…` → 00:469, 00:472, 03:153. `ROADMAP-RAG.md:649` ghi B1 = 23. | Thay "con số 23/30" bằng "một con số điểm của cuộc đấu luật–Jev ở S4 (đoán trước, T4 câu 5)". |
| E15 | 02:69 | CHẶN | Nhãn gán sai: "trong khi 🎬 QIT nói nút thắt đã dời sang Review rồi Test". Theo `quan-it/README.md` (19b49fe), 🎬 là "không phải nguyên văn" và "Được nói 'QuânIT nói…'? Không". | `git show 19b49fe:quan-it/README.md \| sed -n 12,17p`; qit/14 là video chỉ có bản ghi Gemini. | "…trong khi 🎬 bản ghi video 28/10 (không phải nguyên văn) ghi nút thắt đã dời sang Review rồi Test (qit/14 §5; LUONG:26)". |
| E16 | 02:166-168 | NHỎ | Ba câu hỏi cuối bài chỉ TD có nhãn 💡, còn "QIT: đúng bài toán chưa?" và "LT: chứng minh bằng gì?" không có nhãn, nên đọc như lời QIT/LT. Cả ba là câu 💡 của LUONG-MINDSET:5-7. | `git show 19b49fe:LUONG-MINDSET.md \| sed -n 5,8p` ("Cả tệp là 💡"). | "- 💡 Theo LUONG §0: QIT-góc: đúng bài toán chưa? … LT-góc: chứng minh bằng gì?" Gắn 💡 đủ ba dòng. |
| E17 | 02:7 | NHỎ | "Đáp án gồm hai tệp" bỏ sót `04-DAP-AN-LAB.md` (đáp án lab, đã tách ngày 06/11). Người học không được dặn chưa mở. | `ls`: có `04-DAP-AN-LAB.md` (README: "Bài nào ĐẠT thì mới mở"). | "Đáp án gồm ba tệp: 00 (tra theo ID), 03 (bản chất), `04-DAP-AN-LAB.md` (chỉ mở khi bài ĐẠT)." |
| E18 | 02:29 | NHỎ | "chờ soát lại" đã cũ. NHAT-KY:54 ghi chữ tên hãng đã sửa. O5 phần B ghi 02 "đạt". | `bao-cao-agent/O5…md:187-193`. | "Trạng thái: O3 hai vòng + O5 phần B (đạt, lỗi nhỏ)." |
| E19 | 02:82-90 | NHỎ | Sơ đồ ASCII cụt: mở 3 hộp, dừng ở "MODEL", không có dòng đóng. | Read 02:82-90. | Thêm các dòng đóng `└─…┘` cho 3 hộp. |
| E20 | 02:263 | NHỎ | Lệnh đo `find notes/lo-luyen …` không chạy lại được, vì `notes/lo-luyen` giờ là symlink (`find` ra 0). Con số 33 md / 9144 dòng là ảnh chụp 22:11 05/11. | `cd /home/luannt/application; find notes/lo-luyen -name '*.md' \| wc -l` → 0; `find notes/lo-luyen/ …` → 56 md, 12858 dòng, 0 `.go`. | Đổi lệnh thành `find docs/sources/lo-luyen -name '*.md'` (hoặc có `/` cuối). Ghi rõ số cũ là ảnh chụp lúc 22:11. |
| E21 | 02:258 | NHỎ | "OmniHub đã trả giá: 14 vòng… 12.093 dòng… 0 `.go` (oh/12:240-241)" bỏ rào của nguồn. oh/12:239 ghi "số của a31/05, chưa tự đếm lại". | `sed -n 238,241p` của `omnihub/bases/12-WORKING-WITH-AI.md`. | Thêm "(số của a31/05 do OmniHub ghi, OmniHub chưa tự đếm lại)". |
| E22 | 02:60-70, 02:188 | NHỎ | Tên bước trộn nguồn. LUONG-MINDSET:16 ghi "Brainstorming / Test / Release", lt/07 ghi "Test & Behavioral Verification / Release & Observe". Nhãn "ĐO-THỬ" ở 02:188 không có trong chú giải nhãn (02:11-17). | `git grep` trên 19b49fe. | Ghi "tên bước theo LUONG:16" và thêm "ĐO-THỬ = nhãn của qit/07 §4" vào chú giải. |
| E23 | NHAT-KY:113-114, 127-129, 133, 139-140, 142 | CHẶN | Nhiều `[ĐO]` không truy được tới tệp trong `log/` và không kiểm lại được bằng lệnh chỉ đọc. Gồm: API 200 rồi 404 (lệnh mạng); `.git/info/exclude:7` (dòng đã gỡ); "không có symlink"; "git status giống hệt"; hai phép thử "lít dầu" đỏ rồi xanh; cổng 6 PASS/1 ĐỎ-NỀN sau khi sửa `architecture_test.go`. Tệp `log/cong-nen-sau-chuyen-0611.txt` chỉ có kết quả trước khi sửa. Dòng 87 `/healthz 200` cũng không có tệp. | `ls log/` chỉ có 2 tệp `cong-nen-*`. Đã xác nhận được: pid 811596 chạy từ 09:36, cổng 18080 LISTEN, `git check-ignore` ra `.gitignore:5`, diff `architecture_test.go`, `gofmt -l` sạch, cc0c9aa. | Lưu đầu ra vào `log/cong-kien-truc-sau-sua-0611.txt` và `log/probe-0611.txt`, hoặc đổi nhãn thành "[ĐÃ CHẠY, không lưu đầu ra]". Dòng 113-114 chuyển thành lời khai của chủ dự án. |
| E24 | NHAT-KY:77-82 | NHỎ | "Audit AU1–AU4 đều KHONG-DAT" thiếu bằng chứng cho AU4. `AU4-lab-tu-repo.md` không có dòng KET-LUAN. AU3 KHONG-DAT nhưng "không có phát hiện CHẶN". Cả bốn lý do liệt kê đều đến từ AU1 và AU2. | `grep -n KET-LUAN bao-cao-agent/AU*.md` → AU1, AU2, AU3 có, AU4 không. | "AU1, AU2, AU3 KHONG-DAT (AU3 không có chặn); AU4 là bản đối chiếu, không có kết luận." |
| E25 | NHAT-KY:63-66, 155 | NHỎ | "O5 vòng 2: 2 lỗi chặn" và "learning-with: hai vòng soát, vòng 1 KHONG-DAT, vòng 2 DAT" không truy được. `O5-…md` chỉ có vòng 1 (4 lỗi chặn). Không có báo cáo soát learning-with trong `bao-cao-agent/`. | `sed -n 1,5p O5…md`; `ls bao-cao-agent`. | Ghi "(theo lời điều phối, báo cáo vòng 2 không lưu)" hoặc lưu báo cáo. |
| E26 | NHAT-KY:24-50 | NHỎ | Các bảng "dòng đọc" (B1 8.912, C1 18.721, RM3 7.310…) đứng sau câu "đo bằng `do_phu.py`… đã kiểm cả hai chiều" nhưng không có đầu ra `do_phu` trong `log/`. 18.721 (C1) không có trong báo cáo C1. Nhiều số lấy từ báo cáo, không gắn `[ĐO]`. | `grep -rn '18[.,]?721' bao-cao-agent/` → 0. | Thêm "(theo báo cáo agent, lời khai; chưa lưu đầu ra do_phu)". |
| E27 | NHAT-KY:70 | NHỎ | "cùng một lớp lỗi: trích sai dòng và khẳng định vượt quá điều đã đo" là khái quát hơi quá. O3 đếm 7 lớp chặn: lộ đáp án, nhãn, dạy sai, tên hãng… | `bao-cao-agent/O3…md:3-11`. | "chủ yếu cùng lớp: trích sai dòng, khẳng định vượt quá điều đã đo; riêng 00/02 còn lộ đáp án và sai nhãn". |
| E28 | NHAT-KY:88-91 | NHỎ | "temperature/top_p/tools bị bỏ qua; vai tool trả 400" đúng, nhưng docs ghi bảng field bị bỏ qua "đã đo trên kiểu `codex`". Bị khái quát cho mọi kiểu. | `subllm/docs/tich-hop-ung-dung.md:161-173`. | Thêm "(đo trên kiểu codex)". |

## Đã kiểm, không lỗi

**01** (HEAD f24c0e9, đọc qua `git show`):
- Ngày giờ commit, 846 commit, 24 commit sau `c4f6f6e`, mốc STATUS/CHANGELOG 25/10 và DD 24/10 (K1, K2).
- ADR-0013: 1-8, 32-37, 35, 52-53.
- DD: 36, 95-109, 111-116, 118-127, 305-362, 307, 343, 361, 401-408, 446, 454.
- CHO: 21, 29, 30, 31, 32, 36, 38, 39, 43, 53-64, 117-119, 170, 173-178, 200, 201. Nội dung D-RAG-06/08/09 và D-KO-ANH khớp. CHO có 226 dòng, cây làm việc 227 dòng, D-MVP-01 ở :178.
- STATUS: 26, 37, 42, 58-62. CONG-TRUOC-AI: 7, 13-22, 47. `g7run/main.go`: 66-71, 141 (và `git log -S'scorerFrozen = true'` rỗng).
- `05-master-roadmap.md:25`, `ROADMAP.md:3-7`, ROADMAP-RAG: 3, 327, 554, 555, 648-656, ADR-0010:4 và :242, ADR-0012:4 và :321, ADR-0016:48, README: 17-18, 93, 216, 366, `01-architecture.md`: 3-6, 283, 356, CLAUDE.md: 313-318, 853, 1034, 1038.
- Mã: `main.go:182-185`, `ask.go:118-368, 318-321, 483-674, 682-878, 792`, `app.go:134-139, 301, 595-624, 596`, `server.go:251-261`, `load.go:140`, `semantic.go:206-213`, `unit_test.go:209`, `architecture_test.go:111`, `execution/commands/pipeline.go:56-59`, `intents.yaml:5`.
- Số đếm: 11 migration, 16 bảng, 3 pack, 0 importer `execution/reports`, 0 chỗ gọi `NewDecider`, 0 pack bật `answer_model`/`hybrid_retrieval`, 0 `base core`, 0 `chatbridge` trong 5 tệp gốc, 117 tệp `.go` không phải test, 1320 hàm Test.
- Ghi chú ngoài repo (`/home/luannt/application/notes/eais/`): F14: 14-16, 97-107, 119-135, 123-132; F15: 116-175, 133, 160-175; F12: 147-154, 162; v6-gia-tri: 232.
- w-prov: HEAD f24c0e9, 84 mục chưa commit, `answer_mode` chưa commit ở `meta.go`, D-RAG-10 chỉ có ở CHO của w-prov.
- Hạn chế K5 và K7: K5 (dải rỗng workflow) chỉ là `grep` = 0, đã đối chiếu thêm `ask.go:318-321` (route WORKFLOW trả `FaultCode`). K7 (`models.Decide` 0 chỗ gọi) đã mở `decide.go` và grep `NewDecider`, 0 chỗ gọi ngoài test.
- Phân xử Phase 1, B1–B6, C1–C7, bảng 14 quyết định treo: khớp nguồn đã mở.
- Lệnh K chạy được: K1, K2 (phần dò từng tệp), K3, K4a, K4b, K5, K6, K7, K8, K9, K10, K11, K12, K13a, K13b, K14, K15, K16, K17, K19, K20, K21, K22, K23a, K23b, K24, K25a, K25b, K26 (K26 khớp cả `TestKhongCoDuongGoiModelThatCauChat`). Không lệnh nào ghi tệp hay gọi mạng. K18 hỏng (E9).
- Đã đối chiếu ánh xạ ID 01 §7 với 00: các ID 0.x–6.x, T7.1, T8 đều tồn tại.
- 01 không có chỗ nào gán 📝/🎬/💡 thành lời QIT/LT/TD. "Cổng QuânIT" là thuật ngữ của DD §4.1.

**02:**
- Trích dẫn nguồn đúng dòng: qit/01:41 (🎙), 01:45 (💡), qit/03:5, 03:8 (🎙), 03:21-27, lt/02:18 (🎙), lt/04:13 (🎙), 04:22 (📄), lt/07:14 (💡), 07:21-36 (💬), lt/11:376 (📝), LUONG:24, 26, 28.
- qit/14 §4 và §5 ở dòng 72 và 92. qit/07 §2 ở dòng 43. qit/04 "từ ca thứ 5" là 📝. oh/10:25, oh/12: 20, 104, 185-199, 240-241, 292-293. `hoc-cung-toi`: 27-29, 78. G2 ở oh/12:249.
- Chú giải nhãn khớp `quan-it/README.md` và `lauren-tan/README.md`. Khẳng định "Goal-first, 5 năng lực, 4 ô, 8 bước của anh: grep ra 0" đúng ở learning-with@19b49fe và omnihub@9177c8d. Ngoại lệ đã nêu đúng (Problem-first ở lt/07:100 và qit/06:109; First principles ở skill nguyen-ly-goc; Engineering Mindset ở lt/11:376). Không gán các khung này cho QIT/LT/TD.
- Phiếu không lộ đáp án trừ E14. Hàng "Unknown knowns" chỉ trỏ ID, không nêu kết luận.
- Định nghĩa "đã hiểu" ở 02 §4 khớp 00 §A:31-32 (cùng nguồn oh/12:292-293 và ENGINEERING_VERIFIED/LEARNING_APPROVED), khớp 04:24 và README. "Một con số tiến độ = số bài ĐẠT / 20" khớp 00 §A.
- Mọi ID trỏ sang 00 (0.2…6.6) đều tồn tại. 117/117 tệp mã, 1.320 hàm test, 77 tệp mindset (14.982 theo `wc -l` ở đúng commit, báo cáo ghi 14.986, chênh +4 nằm trong sai số đếm dòng cuối).

**NHAT-KY:**
- Ngày giờ và mã commit: lab `cc0c9aa` (06/11 10:36, không remote, `go 1.22.2`, `.claude/settings.json` có deny, `.env` quyền 600 và bị ignore). learning-with `b6b5bcc`/`d5af9e6`/`873e975`, trùng tiêu đề commit và nội dung, `main...origin/main` không lệch, 5 tệp ở `nguon/learning-with/`, symlink `notes/learning-with` và `notes/lo-luyen` đúng.
- `[ĐO]` khớp: `.gitignore:5`, diff `architecture_test.go` (đúng `sharedGoFiles`, `docs/sources`), `git status` EAIS hiện 4 dòng (3 cũ + `architecture_test.go`), `gofmt -l` sạch, 6 PASS/1 FAIL ở cả hai `cong-nen-*.txt` (khác nhau chỉ ở thời gian), pid 811596 (khởi động 09:36 06/11), cổng 127.0.0.1:18080 LISTEN, hai thư mục thử đã gỡ.
- `go.mod` EAIS đòi `go 1.26.0`; tên tệp; 33 báo cáo, tổng 8.198 dòng; subllm "6 field" đúng (`provider, model, messages, stream, reasoning_effort, max_tokens`) và vai `tool` trả 400.
- Các số "đợt" lấy từ báo cáo agent không gắn `[ĐO]` (theo đúng quy ước dòng 4).

## Không kiểm được
- NHAT-KY:113-114: API/trang web của repo EAIS trả 200 rồi 404. Cần gọi mạng. `/healthz 200` của subllm (dòng 87) cũng chưa gọi lại (E23).
- NHAT-KY:139-142: kết quả đỏ/xanh của phép thử "lít dầu" cần chạy `go test`, bị cấm. Chỉ kiểm được diff và `gofmt`.
- NHAT-KY:98-102 (`GOPROXY=off GOTOOLCHAIN=go1.26.4`): không chạy lại cổng.
- NHAT-KY:127-129, 133: các `[ĐO]` về `.git/info/exclude:7` và "không có symlink" thuộc trạng thái đã thay đổi. Hiện không còn dòng exclude, `find -lname` ra 0.
- `lab/.env` có `LO_TIMEOUT_TOTAL_S` hay không: cấm mở. 04:72 và 04:131 có nhắc khoá này.
- 02:130 "bản spec hiện hành bắt đầu một phiên ra sao" (MCP): cần web. O5 cũng đánh dấu không kiểm được.
- Vòng 2 của O5 ("2 lỗi chặn") và hai vòng soát learning-with: không có báo cáo trong `bao-cao-agent/`.
- 01 §6.1 và §8 là các khẳng định "theo RM3" tôi không mở lại: ADR-0015 "≥ 2 miền", trạng thái từng mục ADR-0016, ✓5 ◐2 ✗2 của các CONG-QUANIT, "CLI `ask`/`eval` không tồn tại", `Ready` không kiểm `document_vectors`.

Chưa chạy: build, test, mạng, subllm. Chưa mở: `.env*`, `holdout*`, `env-kiem-thu`, dữ liệu khách. Rủi ro lớn nhất để DAT: E1, E14, E15, E23 phải sửa trước khi soát lại.

---

# Vòng 2

KET-LUAN: DAT
Độ phủ vòng 2: 28/28 mục E1–E28 kiểm lại trên tệp hiện tại (không dựa bản kê). 25 mục sửa đúng, 3 mục chỉ sửa một phần (E4, E13, E22). 2 tệp log mới và 2 báo cáo LW đã mở. Lệnh K9, K18, K2 (nhánh origin/main), K27 chạy lại, đều ra đúng số. Không còn lỗi CHẶN. Còn 6 lỗi NHỎ bên dưới. Hai lỗi đầu (V2-1, V2-2) là sửa nửa vời, nên sửa trước khi chốt.

## Lỗi còn lại
| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| V2-1 | 01:271 (K14) | NHỎ | Bản kê nói `bridge.go:109-133` đã đổi "ở cả 2 chỗ", nhưng lệnh K14 vẫn là `sed -n '96,100p;113,135p'`. Lệnh vẫn đọc sai dải (E4 chưa sửa hết). | Nội dung `01:271`. `sed -n 109,133p` của `bridge.go` ở f24c0e9: dòng 1 là comment `answererFor`, dòng 6 là `func`, dòng 25 là `}`. | K14: `sed -n '96,100p;109,133p'`. |
| V2-2 | 02:20 và 02:60 | NHỎ | Lượt sửa E22 sinh câu sai. Dòng 20 viết "Tên 8 bước theo `LUONG-MINDSET.md:16`", nhưng bảng §0.3 vẫn dùng "2. Brainstorm", "7. Test & Behavioral Verification", "8. Release & Observe". LUONG:16 ghi "2 Brainstorming … 7 Test … 8 Release". Tên "Test & Behavioral Verification" và "Release & Observe" là của lt/07:134 và :141. Tiêu đề cột vẫn là "lt/07". | `git -C learning-with show 19b49fe:LUONG-MINDSET.md \| sed -n 16p` (đã đọc). | Đổi tên trong bảng thành "2. Brainstorming", "7. Test", "8. Release" cho khớp LUONG:16. Hoặc đổi chú thích thành "tên theo lt/07 §3". |
| V2-3 | 01:272 (K8) | NHỎ | K8 vẫn chỉ nêu `:71` và `:141`. Lệnh thực ra in 14 dòng (E13 chỉ sửa K9). | Chạy K8 → 14 dòng. | "⇒ 14 dòng; các dòng chính `:71 const scorerFrozen = false`, `:141 unfrozenLine`." |
| V2-4 | 01:277 (K27) | NHỎ | K27 chèn giữa K18 và K19 (sai thứ tự). Dòng "2.703" ở 01:239 không trỏ về K27. | Đọc `01:256-284`. | Chuyển K27 xuống cuối, hoặc thêm "[ĐÃ KIỂM: K27]" ở 01:239. |
| V2-5 | NHAT-KY:4, 87 | NHỎ | Hai chỗ nhỏ. (a) Dòng 4 chỉ định nghĩa `[ĐO]`, trong khi nhật ký giờ dùng thêm nhãn `[ĐÃ CHẠY, không lưu đầu ra]`. (b) Dòng 87 gắn `[ĐO…lưu ở trang-thai-dich-vu-repo-0611.txt]` cho cả "pid 811596", nhưng tệp log không ghi pid (chỉ `healthz: 200`, `listen: 1`). | `cat log/trang-thai-dich-vu-repo-0611.txt`. Tôi tự kiểm pid: `ps -p 811596` ra `./bin/subllm`, bắt đầu 09:36:37. | Thêm vào dòng 4: "`[ĐÃ CHẠY, không lưu đầu ra]` = đã chạy nhưng không còn đầu ra để đối chiếu". Ghi thêm `ps -o pid,lstart` vào tệp log, hoặc bỏ "pid 811596" khỏi dòng `[ĐO]`. |
| V2-6 | NHAT-KY:112-114 vs `log/trang-thai-dich-vu-repo-0611.txt` | NHỎ | Hai điểm chưa nhất quán. (a) Log mới ghi `github API learning-with (khong token): 404`, nhưng NHAT-KY:122 vẫn viết "Repo learning-with là **PUBLIC**" và không đối chiếu với kết quả 404. (b) NHAT-KY:167 viết "Báo cáo lưu ở `bao-cao-agent/AU5*`", nhưng không có AU5A (A: phiếu 04, README, lab). Chỉ có AU5B, C (vòng 3/4/5), D, E. | `ls bao-cao-agent/AU5*`. | (a) "learning-with: lúc đó chủ dự án nói PUBLIC; đo 10:58 API không token trả 404 (private hoặc đã đổi)". (b) "AU5A không lưu" hoặc lưu báo cáo. |

## Đã kiểm, sửa đúng
- **01 (E1–E3, E5–E12):**
  - 01:46 đã tách đúng: "Hai lần (base core, 05/11) không có trong repo… K21 = 0. Lần #8 có dấu vết: `cmd/chatbridge` (31c17b0), CHO:58-63,178".
  - 01:50 đã thêm `04-core-mvp.md:8`.
  - 01:73 đã đổi thành "L1–L6".
  - 01:117 đã nêu rõ 3 commit mở vai cộng `31c17b0` và 3 commit cũ. Khớp `git log`: 7 commit.
  - 01:192 đã đổi thành F14:129 (G1).
  - 01:250 đã đổi thành ADR-0011:4, nêu lệch với :233.
  - 01:206 đã thêm "(F15:134, theo ghi chú, chưa đo lại)".
  - 01:5 đã định nghĩa F09 và F13. Hai tệp tồn tại trong `notes/eais`, F09 có 14 chỗ `RC-n`, F13 có "B0 → B3".
  - K2 có `origin/main..$R` ⇒ 24. K18 dùng `N=…` và ra 6 dòng kết quả.
  - K27 ra đúng 2703.
  - K9 (vòng `for d in h3 h4 h6 p1 0a`) chạy được và cho 11/9/1/10/1 tệp. h6 và 0a mỗi nơi 1 tệp.
  - `bridge.go:109-133` đã đổi ở 01:133 và 01:233.
- **02 (E14–E21):**
  - E14: không còn "23/30". Dòng 58 giờ ghi "một con số điểm… (đoán trước, T4 câu 5)".
  - E15: dòng 69 giờ ghi "🎬 bản ghi video 28/10 (không phải nguyên văn) ghi nút thắt…".
  - E16: bốn câu cuối bài, ba câu góc QIT/TD/LT đều gắn 💡 và dẫn LUONG §0.
  - E17: "Đáp án gồm ba tệp", có `04-DAP-AN-LAB.md` chỉ mở khi ĐẠT.
  - E18: trạng thái đã cập nhật.
  - E19: sơ đồ ASCII đã đóng đủ 3 hộp.
  - E20: lệnh đo mới `find docs/sources/lo-luyen -name "*.md"` chạy được từ gốc EAIS (63 md, 0 `.go`).
  - E21: đã thêm rào "số của a31/05 do OmniHub ghi, OmniHub chưa tự đếm lại".
  - Chú giải đã thêm "ĐO-THỬ". Chú giải này khớp qit/07 §4.
- **NHAT-KY (E23–E28):**
  - `log/cong-kien-truc-sau-sua-0611.txt` có thật. Nội dung khớp từng dòng `[ĐO]` trỏ tới nó:
    - probe trong `lab/` ⇒ XANH;
    - probe ở `docs/zz_probe_gate` ⇒ ĐỎ (`TestSharedCodeHasNoDomainLiterals`);
    - 7 cổng gốc: 6 PASS, 1 FAIL `TestDanhTinhChiConEAIS` (DEBUG-LO-TRINH.md, 8 lần);
    - `git status` 4 dòng và diff "1 file changed, 4 insertions(+), 3 deletions(-)" khớp trạng thái hiện tại;
    - mtime 10:58 khớp "10:58".
  - `log/trang-thai-dich-vu-repo-0611.txt` có thật. Nó chứa subllm healthz 200 và API EAIS 404, nên khớp dòng 87 (healthz) và dòng 113-114.
  - Các dòng không đo lại được đã đổi nhãn `[ĐÃ CHẠY, không lưu đầu ra]`: API 200 lần đầu, exclude:7, symlink, git status learning-with, phép thử ĐỎ trước khi sửa, gofmt. Việc đổi nhãn này đúng. gofmt tôi tự chạy lại và sạch.
  - LW1 và LW2 có thật, mỗi báo cáo gồm vòng 1 (KHONG-DAT) và vòng 2 (DAT). Khớp "hai vòng cho mỗi đợt".
  - E24, E25, E26, E27, E28 đã sửa đúng: AU1/AU2/AU3 KHONG-DAT và AU4 không có kết luận; O5 vòng 2 ghi "theo lời điều phối, báo cáo vòng 2 không lưu"; do_phu "chưa lưu đầu ra"; "chủ yếu cùng lớp lỗi"; "đo trên kiểu codex".
- **Lượt sửa không sinh lỗi mới ngoài V2-1…V2-6.** Sau lượt sửa, EAIS `git status` vẫn 4 dòng, không còn thư mục probe, `gofmt -l` sạch, HEAD vẫn f24c0e9.

## Không kiểm được
- `lab/.env` (cấm mở). Chưa xác nhận `LO_TIMEOUT_TOTAL_S` có trong đó. 04:72 và 04:131 có nhắc khoá.
- Tôi không gọi lại healthz hay API GitHub (mạng). Tôi chỉ đối chiếu nội dung tệp log với các dòng `[ĐO]`.
- Kết quả phép thử đỏ/xanh trong log tôi không chạy lại (cần `go test`, bị cấm). Tôi chỉ xác nhận tệp log có thật, khớp dòng `[ĐO]` trỏ tới nó và khớp trạng thái cây hiện tại.

Chưa chạy: build, test, mạng, subllm.
