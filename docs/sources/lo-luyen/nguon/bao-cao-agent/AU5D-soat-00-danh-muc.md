# Vòng 1

KET-LUAN: KHONG-DAT
Độ phủ: 148 điểm dẫn `tệp:dòng` / `:dòng` trong 00-DANH-MUC (grep tự đếm; tài liệu tự ghi "khoảng 87"). Đã đối chiếu 148/148. Khớp 139, có vấn đề 9 (1 lệch dòng, 4 thiếu đường dẫn, 2 trỏ sai chỗ, 1 sai nhãn, 1 dòng lẫn nhãn). Dòng "Bài:" 32/32: mọi ID L0.1..L7.3 đều có thật trong 04-ROADMAP-LAB, 6 dòng lệch chủ đề (E6, N10). 46/46 mục đếm đúng (46 tiêu đề `**x.y`, gồm 3.0 và 2.7). Nhãn mindset: 17 dòng "Mindset:" và toàn bộ T7/T7.1 đối chiếu learning-with @19b49fe. Dòng "Bài:" 32/46: 14 mục không có dòng Bài.

Quy ước lệnh:
- E = git -C /home/luannt/application/opensource/enterprise-ai-control-layer; GS f a,b = `E show f24c0e9:f | sed -n 'a,bp'`.
- LW = git -C /home/luannt/application/opensource/learning-with show 19b49fe:<tệp>.
- RL = 04-ROADMAP-LAB.md; DM = 00-DANH-MUC.
- Mọi dòng của RL là dòng thật của tệp.

## Bảng lỗi

| id | tệp:dòng (DM) | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| E1 | DM:4-6, §C (70-680), F.3 (737) | CHẶN | DM lộ đáp án của phiếu, không có cảnh báo. Đầu tệp bảo "Đi từ T0 lên T8". README §1.2 nói đáp án chỉ mở khi bài ĐẠT; RL:5 nói "Chỉ mở phần của bài nào sau khi bài đó ĐẠT". Các mục "Hiểu gì / Bẫy / Dễ hiểu sai" ghi sẵn kết luận mà bài bắt người học tự đoán rồi phá. Cặp lộ: DM:81-84 (temperature 0 vẫn không tất định, 80/1000) lộ Buổi 0 mục (d) và L0.1 phá 3. DM:149-154 (hằng 60 s so với 10 s, "dựng server giả chậm 61 s", "đừng tin tên hằng") lộ nguyên phép phá 4 của L0.1. DM:209-211 (mẫu A,B,A,B lọt, "trần bước phải do mình đặt") lộ L3.1 phá 3. DM:319 (fence không đóng, header bảng lặp) lộ L6.1 phá 2. DM:344, 349 (một ngưỡng cho hai thang điểm; thiếu phá hoà ra 8 thứ tự) lộ L6.1 phá 5, 6. DM:293-301 (điểm hoà vốn 23.090) lộ Đoán của L6.2 (c). DM:458-473 (bảng 4/23/24/25 và "câu trượt do cấu hình quyền") lộ Đoán của L5.1. DM:491 (đặt tên thư mục eval tự nhiên) lộ L7.2. F.3 chỉ khoá "Đáp án EAIS", không khoá "Hiểu gì/Bẫy". | `sed -n 1,8p RL`; `sed -n 118,136p RL` (L0.1 phá 3, 4); README.md §1 mục 2-3 gọi DM là "tra cứu khi cần". Thêm vào DM:4-6 (cạnh dòng "Cách đọc") một banner: "TỆP CHỨA ĐÁP ÁN. Chỉ mở mục của bài đã ĐẠT (README §1.2); lỡ đọc trước thì ghi 'đã lộ' vào SO.md." Sửa F.3: "Mỗi bài xong mới mở MỌI phần của mục tương ứng ở §C (Hiểu gì, Bẫy, Đáp án), không chỉ dòng Đáp án EAIS." |
| E2 | DM:30 | CHẶN | Định nghĩa Bài ĐẠT yếu hơn bản chốt. DM: "`kiem` ký + ít nhất một phép phá làm test đỏ". Bản chốt RL:23: "`kiem` ký và các phép phá cho đúng mã thoát". O1 §1(*): mỗi dòng `pha.txt` phải ra FAIL. Đây là định nghĩa con số tiến độ duy nhất (DM:39). | `sed -n 21,24p RL`; `sed -n 54,60p bao-cao-agent/O1-chuong-trinh-lo-luyen-doc-lap.md` | Thay bằng: "**Bài ĐẠT** (ENGINEERING_VERIFIED): `kiem` ký và MỌI phép phá của bài cho đúng mã thoát ghi trong 04-ROADMAP-LAB (RL:23)." |
| E3 | DM:482 | CHẶN | "SKIP tính như FAIL" mâu thuẫn bản chốt. RL:155 (L0.2 phá 6): lệnh chạy 0 test hoặc test bị SKIP thì ra mã 2 (INCONCLUSIVE), không xanh. Câu trong DM chép từ O1:57, bản đã bị AU1-AU4 viết lại. Người học tự kiểm theo DM sẽ viết `kiem` trả 1 và sai phép phá 6. | `grep -n SKIP RL` → 155 (không có chỗ nào coi SKIP là FAIL); `grep -n SKIP bao-cao-agent/O1-*.md` → :57 | Sửa: "SKIP và 0 test chạy tính INCONCLUSIVE (mã 2), không bao giờ PASS (RL L0.2 phá 6)". |
| E4 | DM:485 | NHỎ | "Tự kiểm: 4 phép phá của L0.2" sai số. L0.2 có 9 phép phá (RL:147-157). 4 phép phá nằm ở L0.1 và không sinh mã thoát. | `sed -n 138,157p RL` | "9 phép phá của L0.2 ra đúng mã thoát (RL:147-157)". |
| E5 | DM:71, 147 (và 557) | CHẶN | "đếm usage ở `cmd/eais/app.go:556` (`meteredModel`)" trỏ vào nhánh không chạy với model thật. Dòng 556-557 là `if _, own := m.inner.(answerFallback); !own { countUsage }`: bỏ đếm khi bọc `answerFallback`. Chỗ dựng duy nhất của model thật (app.go:158) luôn bọc `answerFallback`, nên usage thật được đếm ở `answerFallback.Generate` (app.go:615), hàm `countUsage` ở :563. Người học đọc :556 sẽ thấy điều ngược lại với câu dẫn. | `GS cmd/eais/app.go 553,570`; `E grep -n "meteredModel{\|countUsage(" f24c0e9 -- cmd/eais` → :133 (Extractive), :158 (answerFallback), :557, :615 | "đếm usage: `countUsage` (`app.go:563`); lời gọi model thật đếm ở `answerFallback.Generate` (`app.go:615`); `meteredModel` (`:553`) cố ý bỏ qua khi bọc answerFallback (`:556`) và chỉ gắn tên model cho `SaveUsage` (`server.go:319-320`)". |
| E6 | DM:449-450 | CHẶN | "Trong 177 tệp jev-research đã đọc không có cascade theo độ tin (C4, grep)" bị đọc thành "repo không có". Repo có: `awesome-jev-examples/README.en.md:84` ("Structured-extraction cascade: extract with a small model, verify fields with Jev, and escalate when needed") và `decision-models-experiments/.../jev_vs/baselines.py:83` (`HeuristicTriageBackend`: leo khi độ tin OCR thấp). Chính C4:304 ghi hai chỗ này nằm ngoài danh sách đọc. Đúng mẫu "grep ra 0 thì kết luận không có". | `grep -n -i cascade awesome-jev-examples/README.en.md` → :84; `sed -n 82,96p .../baselines.py` (`upgrade = confidence < min_confidence`) | "C4 không thấy cascade theo độ tin của model trong phần đã đọc; nhưng repo có mẫu ngoài danh sách đọc: SDE cascade (`awesome-jev-examples/README.en.md:84`) và leo bậc theo độ tin OCR (`baselines.py:83`). Chưa đọc kỹ nên chưa kết luận." Bỏ "(C4, grep)". |
| E7 | DM:638, 648 | CHẶN | Nhãn gán sai. "phải thử trước khi tin (🎙 qit/07)" và dòng "qit/07 🎙 + ĐO-THỬ: Jev; 'phải thử'". Ở qit/07:39 câu "phải thử" nằm sau nhãn 💡: "💡 Tinh thần đáng giữ: 'phải thử'. QuânIT không bảo dùng ngay", tức người ghi rút ra. Lời nguyên văn là qit/08:48. | `LW quan-it/docs/07-jev-deterministic-ai.md \| sed -n 39p`; `LW quan-it/docs/08-cong-9-cau-va-kinh-nghiem-nghe.md \| sed -n 48p` → 🎙 "anh em phải thử" | Dòng 648: "phải thử trước khi tin (🎙 qit/08:48 'anh em phải thử'; qit/07:39 là 💡 của người ghi)". Dòng 638: bỏ "'phải thử'" khỏi nhóm 🎙 của qit/07. |
| E8 | DM:18, 255 | NHỎ | Header chỉ bài "L0.1...L7.3 là bài trong chương trình O1". Bản chốt là 04-ROADMAP-LAB (README §1.1); O1 là lời khai cũ, nguồn của E2, E3. Dòng 255 "O1 Buổi 0" nên là RL §3. | `sed -n 1,5p RL` | "`L0.1`..`L7.3` là bài trong `04-ROADMAP-LAB.md` §4"; 2.5: "Bài: Buổi 0 (RL §3), A4-L1". |
| N1 | DM:328 | NHỎ | `store.go:296-301` không chứa số 0/14, 12/14. Các số ở dòng 291-292 (chú thích); 296-297 là `SELECT to_tsquery`. | `sed -n 288,298p answer/internal/store/store.go` | `store.go:290-297`. |
| N2 | DM:204-210, 228, 241-250 | NHỎ | Hai tệp cùng tên `agent.go` không ghi đường dẫn. `agent.go:943`, `:1077-1079`, `:1832` là fantasy v0.45.1 (`/home/luannt/go/pkg/mod/charm.land/fantasy@v0.45.1/agent.go`, 1871 dòng); `:1458-1505` và `:291-320` là `dew/internal/agent/agent.go`. Mở dew `agent.go:943` ra chuyện khác ("Busy: an earlier prompt..."). Đường dew còn bỏ `internal/` (`dew/loop/loop.go` thật là `dew/internal/loop/loop.go`; tương tự hooks, permission, tools/bash.go, tools/mcp/init.go). Không ghi commit dew (1cc4a08d) nên dòng có thể trôi. | `sed -n 943p dew/internal/agent/agent.go` ≠ vòng `for stepNumber`; `sed -n 943p fantasy/agent.go` = `for stepNumber := 0; ; stepNumber++ {` | Ghi `fantasy@v0.45.1/agent.go:943` và `dew@1cc4a08d internal/agent/agent.go:1458-1505`; thêm `internal/` cho mọi đường dew. |
| N3 | DM:645 | NHỎ | `qit/02:10-21` gắn cả khoảng nhãn nguyên văn; :21 là 💡 ("Thứ tự đúng: quy trình chuẩn → dữ liệu đúng → rồi mới gắn AI"). | `LW quan-it/docs/02-bon-van-de-loi.md \| sed -n 21p` | `qit/02:10-19` (nguyên văn); thêm "(💡 :21)". |
| N4 | DM:621 | NHỎ | "nguồn đọc trọn: 77 tệp, C5" nhưng T7.1 chỉ dùng learning-with: 31 tệp .md ở 19b49fe. 77 = 31 learning-with + 46 omnihub (C5:35-37). | `git -C learning-with ls-tree -r --name-only 19b49fe \| grep -c '\.md$'` → 31 | "(learning-with @19b49fe: 31 tệp .md; C5 đọc thêm 46 tệp omnihub, tổng 77)". |
| N5 | DM:353, 414, 420 | NHỎ | `[ĐO]` gắn cho thứ chỉ là đọc hằng/mặc định trong mã (`rrfK = 60`, công thức `engine.py:436-446`, `permutations: int = 1`). Theo chú giải DM:14, `[ĐO]` là số từ lệnh đã chạy. Dòng 414 còn có "chỉ ở", tức khẳng định vắng mặt. | `GS intelligence/rag/semantic.go 51,52`; `sed -n 38,49p so1/decider.py` | Đổi thành `[ĐỌC]`; dòng 414: "5 định nghĩa độ tin ít nhất đã thấy (C4)". |
| N6 | DM:615 | NHỎ | "(8 bước, 9 luật là bản mở rộng của mình)". LUONG-MINDSET:24 ghi 8 bước là slide của Quân IT (nhãn video qua bản ghi); tệp ghi chú cũng ghi "Tám bước theo slide Quân IT". Chỉ bộ "9 luật" là bản gộp của chủ dự án. Câu hiện tại dễ đọc là 8 bước do chủ dự án đặt. | `LW LUONG-MINDSET.md \| sed -n 24p`; notes/learning-with/z-luannt-00-...md:83 | "(luồng 8 bước là slide QIT, LUONG:24; '9 luật luôn bật' là bản gộp của mình)". |
| N7 | DM:604, 606, 610-614, 644 | NHỎ | Chưa gắn nhãn diễn giải. (a) Ô "Câu hỏi của họ" cho QIT ("Đúng bài toán chưa?") và LT ("Làm sao chứng minh nó chạy?") lấy từ bảng lt/07:13,15, là chữ của người ghi, trong khi ô TD thì gắn 💡. (b) "Thứ tự 4 câu hỏi khi gặp một việc mới" là khung của chủ dự án nhưng xếp như thứ tự của QIT/TD/LT. (c) "hỏi 'có cần AI không' (🎙 qit/03:8)": câu 🎙 ở :8 chỉ là "có khi một số cái chẳng cần ai"; vế "hỏi có cần AI không" là diễn giải. | `LW lauren-tan/docs/07-ket-noi-3-mindset-vao-luong-8-buoc.md \| sed -n 13,15p` | Thêm "(💡 câu hỏi gốc do lt/07 §1 đặt cho từng người)" vào hai ô; dòng 610: "(💡 thứ tự do mình đặt, không phải của QIT/TD/LT)"; dòng 644: "(🎙 qit/03:8 'có khi một số cái chẳng cần ai'; 💡 → hỏi có cần AI không)". |
| N8 | DM:641, 659 | NHỎ | (a) "qit/11-13: diễn giả khách, không phải QIT" quá tay: qit/11 §1 là phần host (chủ kênh) nói về AI khi lập trình, nhãn 🎬; chỉ phần kỹ thuật là khách mời. (b) "lt/08 💡: đồng thuận giả giữa model cùng họ": lt/08:13 chỉ nói "Hai hay ba LLM cùng đọc một giả định sai", không có "cùng họ". | `LW quan-it/docs/11-go-microservice-mindset.md \| sed -n 17p,25,27p`; `LW lauren-tan/docs/08-...md \| sed -n 13p` | (a) "phần kỹ thuật của qit/11-13 do khách mời; chỉ qit/11 §1 là host, nhãn 🎬". (b) bỏ "cùng họ". |
| N9 | DM:23-24, 735, 738-741 | NHỎ | Dòng stale so với README/RL. "Thư mục lò opensource/lo-luyen-ai chưa tạo" và "chưa qua soát độc lập" (lò đã ở docs/sources/lo-luyen, O3 đã soát hai vòng). F.1: "O1 ước khoảng 6,5 giờ": lịch tuần 1 bản chốt RL:473-481 cộng 0,75+2+2+2+1,5+0,5 = 8,75 h. F.4(a) "GO dựng lò" và (b) "khoá API chính thức hay subllm" đã chốt (RL:61 dựng lò; RL:487 chọn subllm). | `sed -n 473,481p RL`; README.md đầu tệp | Cập nhật dòng 23-24; F.1: "8,75 giờ theo RL §5 (cộng từ bảng, CHƯA ĐO)"; F.4 chỉ giữ mục còn treo. |
| N10 | DM:111, 255, 282, 324, 351, 425 (và 14 mục thiếu Bài) | NHỎ | Lệch chủ đề Bài so với RL. (1) 0.5 "L6.3, A4-L9": L6.3 là cổng ĐÓNG (RL:425-426), tự kiểm 0.5 không làm được trong lò. (2) 3.5 "Bài: L6.3 (cổng đóng)": tự kiểm RRF làm ở L6.1 (RL:392-393 RRF k=60; phá 5 dùng chung một ngưỡng RRF/BM25; phá 6 luật phá hoà), L6.3 chỉ lo lai + xếp lại. (3) 4.2 "L5.1 (nhánh C, tuỳ chọn), A4-L6/L7": RL:342 nhánh C bắt buộc có và ra INCONCLUSIVE vì subllm không trả logprobs; tự kiểm 4.2 (model nhỏ ở máy, đo ECE) cần Python và tải model, nằm ngoài ràng buộc Go (RL L8, 466-469). (4) 3.3 "L6.1 nên so ba cách (tổng IDF, BM25, ts_rank_cd)": L6.1 chỉ so BM25, tổng IDF, grep (RL:392). (5) 2.7 trỏ "A4-L3, C3 lab", không trỏ L3.1 (đã gồm finish_reason, tóm tắt, một kết quả mỗi lời gọi: RL:281-284). (6) Mục không có dòng Bài: 3.0 (làm ở L6.2 phần c), 3.1, 3.4, 3.9, 4.1 (L5.1), 5.2 (L7.1: dưới 10 cặp lệch thì INCONCLUSIVE), 5.6 (L0.2 phá), 6.1, 6.3-6.6. | `sed -n 383,404p RL`; `sed -n 337,353p RL`; `sed -n 425,426p RL` | 0.5: "Bài: (tự kiểm bằng lời); L6.3 đóng". 3.5: "Bài: L6.1 (RRF, phá 5-6), L6.3 (lai và xếp lại, đóng)". 4.2: "Bài: L5.1 nhánh C (INCONCLUSIVE), phần tự dựng thuộc L8 đóng". 3.3: "so BM25, tổng IDF, grep". 2.7: thêm L3.1. Thêm Bài cho 3.0, 4.1, 5.2, 5.6. |
| N11 | DM:584 | NHỎ | Chuỗi S0-S10 ở 6.5 lệch CLAUDE.md §11: "nạp ngữ cảnh" là nhãn cho S2 NORMALIZE + S3 RESOLVE (chuẩn hoá, nhận dạng thực thể); S10 RESPOND ghi thành "vết". Người học dùng chuỗi này để "vẽ lại S0→S10 không nhìn". | CLAUDE.md §11: S0 ACCEPT, S1 TENANT, S2 NORMALIZE, S3 RESOLVE, S4 INTENT, S5 ROUTE, S6 EXECUTE, S7 CONTEXT, S8 GENERATE, S9 VALIDATE, S10 RESPOND | "vào (S0) → tenant/danh tính (S1) → chuẩn hoá (S2) → nhận dạng thực thể (S3) → hiểu ý (S4) → định tuyến (S5) → lấy số / tra tài liệu (S6) → gói ngữ cảnh (S7) → viết (S8) → kiểm (S9) → trả lời (S10, kèm vết)". |
| N12 | DM:7, 744-746 | NHỎ | (a) "Nguồn gốc... tra theo cùng ID" và "43/43 mục có nguồn": R1 chỉ có 42 mục số + T7 = 43 nút; thiếu 2.7, 3.0, 6.5, 6.6 trong tổng 46. (b) "Số đo bằng `scratchpad/phu/do_phu.py`": công cụ nay ở `log/cong-cu/do_phu.py`. | `grep -oE "^\| *[0-9]\.[0-9]+ " bao-cao-agent/R1-*.md \| sort -u` → 0.1..6.4 (42 ID); `ls log/cong-cu` → do_phu.py | "43/43 nút của R1 (42 mục + T7); chưa có nguồn gốc cho 2.7, 3.0, 6.5, 6.6"; sửa đường dẫn công cụ. |
| N13 | DM:41 | NHỎ | "Máy đã đọc 100 % mã EAIS" mâu thuẫn DM:752 (thân 1.320 hàm test mới lướt tên). Số thật: 117/117 tệp .go không-test ở f24c0e9, 266 tệp test. | `E ls-tree -r --name-only f24c0e9 \| grep '\.go$' \| grep -vc _test` → 117; `E grep -h -c '^func Test' f24c0e9 -- '*_test.go'` cộng → 1320 | "đã đọc trọn 117/117 tệp mã chạy (không tính test)". |
| N14 | DM:32, 444 | NHỎ | Lịch sử sửa chữa ("Bản sáu nhịp ... đã bỏ", "Bản trước ghi nhầm policy.go:68") nằm trong tệp tra cứu; người học mới không cần và tưởng còn hai bản. | — | Chuyển sang log/NHAT-KY.md. |

## Đã kiểm, không lỗi (đối chiếu trực tiếp với f24c0e9 / repo nguồn)

- EAIS đúng dòng:
  - `server.go:320`; `numeric.go:24`; `ask.go:510-522`, `:682`, `:754-782`, `:841`, `:352-354`, `:728-743`.
  - `rag.go:195-197` (maxGroup), `:1083-1091` (idfScore, không có tf/độ dài), `:755-923`, `:699-720`, `:526`.
  - `semantic.go:35`, `:40-41`, `:45-51`, `:52` (rrfK=60), `:99`, `:193-195`, `:205-215`.
  - `chat.go:110`, `caller.go:49`, `models.go:32-35`, `decide.go:48/:68`, `intent.go:266-267` (7 route), `:410`, `router.go:139`, `unit_test.go:209` (+ chú thích 207-208).
  - `app.go:136-171`, `:158`, `:452-527`, `:579`, `:595-642`, `:627-643`; `trace.go:34`.
  - `pipeline.go:402-965`, `:607-641`, `:821-854`, `:910-964`; `pgticket.go:16-23`; `k1v2_idem_test.go:238/:405`.
  - `cong_tiem_lenh_test.go:104`; `phien_ban_test.go:122/:34`; `binding.go:45`; `du_phong_s4.go:15-48`.
  - `g7.go:235`, `:239-242`, `:247-251`, `:284`, `:315`, `:322`; `mcnemar/main.go:86`; `g7run/main.go:150-168`; `mutate.sh:16-18`.
  - `vet.go:52`; `server.go:259`, `:419-424`, `:62`; `main.go:259`; `pgstore.go:55-61`, `tenanttx.go:22`; `architecture_test.go:111`; `[w-prov] server.go:65`, `:287-324`.
- Các số khớp lệnh:
  - Bảng 4/23/24/25 và cổng 30 % khớp ROADMAP-RAG §10.2b. B4 bớt 2/7 = 28,6 % và thiếu 1 câu để chạm 30 % tính đúng.
  - Bảng 19 hàng (9/3/1) khớp ROADMAP-RAG §5.
  - 117 tệp mã, 1.320 hàm test, `Ready` 11 trên 16 bảng (thiếu document_vectors và 4 bảng), 0 chữ INCONCLUSIVE, `mutate` 0 lần trong ci.yml.
  - R1: 99 đã mở, 4 chưa mở.
  - w-prov `answerBudget = 600 * time.Second` (app.go:611) và askTimeout 660 s; 660/30 = 22 đúng.
- dew/fantasy:
  - fantasy `agent.go:943`, `:1077-1079`, `:1832`, `:1718-1722`.
  - dew `agent.go:1458-1505`, `:2005-2186`, `:2508-2526`, `:291-320`.
  - `loop.go:263`, `:72-76`; `hooks/runner.go:57-63`, `:210-218`, `:244-253`; `hooked_tool.go:31-34`, `:70-73`.
  - `permission.go:205-212`; `bash.go:234-281`; `init.go:1212`; `toolcall_repair.go:21-48`.
  - Phát hiện lặp hơn 5 lần trong 10 bước; `maxAutoSummaries = 10`; `StepCountIs` có trong fantasy nhưng dew không dùng.
- Repo vệ tinh:
  - answer `strategy.go:64-70`, `0003_model_pricing.sql:10-14` (23.090), `VERIFY_PLAN:379-389`, `WORKFLOW:140-172`.
  - C-1 `block_detector.py:51-70`, `retriever.py:92-96,141`, `metrics.py:449-540` (ngưỡng 50 ký tự).
  - AdapChunk-App `retriever.py:134-137`, `:187-205`.
  - `analysis.py:249`, `:606-617`.
  - Scoreboard C-1 (0,8294 / 0,7555; thắng 8/12; Hit@4 0,25; Faithfulness 0,9402; Context Recall 0,8817 ở csv:2).
  - adaptive-chunking: không có "512" ngoài `data/`.
  - ragbot `eval_ragas.py:293`, `query_graph.py:2450`, `retrieve.py:1850`.
  - jev-research `engine.py:436-446`, `so1/decider.py:40-47`, `routeStep.ts:41-63/:90-99/:102-106/:129-143`.
  - Laya clamp 0,1006 và 0,949.
  - OmniHub `12-WORKING-WITH-AI.md:20`, `:292-293`; chaos `SKILL.md:36,119,171`; postgres-sql-thuan `SKILL.md:92`; hoc-cung-toi `SKILL.md:27`.
- Nhãn mindset đúng nguồn (learning-with @19b49fe):
  - Nguyên văn: các câu QIT noneterministic, statistical model, hallucination (qit/02:4), tối ưu context (qit/03:85), 100 lần (qit/02:29), lây hoay (qit/01:32), garbage in (qit/02:10), chẳng cần ai (qit/03:8), nằm ở giữa (qit/03:5), chịu trách nhiệm (qit/04:22).
  - LT: onboarded (lt/01:40), spawn/waste tokens (lt/01:75), can still forget (lt/03:83), unit test (lt/06:11), YOU are the verifier (lt/02:18), agents can tell (lt/06:19), actual tool calls (lt/01:28), shortest path (lt/03:37).
  - qit/04:81 là nhãn 📝 video B. qit/14 là 🎬, đúng khi dẫn "What is good?" (qit/14:26,112-131) và nút thắt (qit/14:94-99).
  - qit/05 là 📝/💡 và qit/06 là 💡 (không bị gán cho QIT). qit/08: câu 1-8 có lời gốc, câu 9 là suy diễn. qit/03:25 là 📝.
  - TD: lt/07:14 là 💡, lt/07:21-36 là 💬 (diễn đạt lại, không nguyên văn). LUONG:28 có 4 luật đúng như DM:615-619.
  - lt/06 không nhắc overfit (0 lần), DM đã gắn 💡 đúng.
  - Không có chỗ nào gán "8 bước Goal-first", "5 năng lực" hay "4 ô Known/Unknown" cho QIT/LT/TD (grep 0 trong DM).
- Tên hãng/model: không còn Gemini/ChatGPT/GPT trong DM (grep 0), O3 đã sửa.
- Bài tương ứng khớp (đọc RL, không chỉ khớp ID): 0.1, 0.2, 0.3 (L1.2 có phép đặt dòng ở đầu/giữa/cuối sổ), 1.1, 1.2, 1.3 (L1.1), 1.4 (L1.3 + L4.2 có bản mô tả tool a/b), 1.5, 2.1, 2.2, 2.3, 2.4, 2.6 (L2.2), 3.2, 3.6, 3.7, 3.8, 3.10, 4.3, 4.4, 4.5, 5.1 (ID), 5.3, 5.4, 5.5, 6.2. Cấu trúc ID cũng khớp: 46 mục = README, 21 bài L (L6.3 đóng), 20 bài tính tiến độ.
- Lỗi O3 vòng 1 và vòng 2 còn sót trong DM: không còn (hộp NO_JEV_NOW, toolcall_repair, AdapChunk/C-1, 3.0, tên hãng, `[ĐO]` ở 4.5/1.2, 6,5 h chỉ lệch so với bản chốt: N9). Dòng `qit/07:100` không sai ("ngưỡng và tổ hợp nằm trong code" ở đúng dòng 100).

## Không kiểm được
- Nguồn ngoài của R1 (không gọi mạng): 80/1.000 ở temperature 0, 53,8 / 56,1 % lost-in-the-middle, RRF "near-optimal", Contextual Retrieval −67 % (5,7 → 1,9 %), arXiv 2404.13076, README pgvector, Anthropic từ chối tham số temperature, spec MCP 2026-07-28 (chỉ thấy lời khai trong R1).
- Lời khai B1-B4, C3, C4, D0-D4 không có dòng gốc để mở lại:
  - cầu chat giữ lịch sử trong RAM, "chỉ 4/12 route cần model (A1)";
  - "4 vai đã mở qua 3 lần nới", "trần tiền chỉ ở g7run";
  - SDK dew có 3 transport + OAuth;
  - Kev/CLM/số thùng ECE 10 so với 15, "nhóm dưới 10 mẫu ngưỡng 0";
  - ragbot lỗi 2, 3, 5, 6, 8, 9, 10 (mới mở được 1, 3-ghi chú, 4, 7); "NaN kẹp thành 1.0"; 61 % trace.
- AdapChunk "audit-v1 của chủ dự án" (không nằm trong repo; chỉ khớp số với bảng C-1) và C2 "512 đếm theo từ".
- `rag.go:818-829` ("lai + MinScore > 0 làm luật biết im theo chủ đề không chạy"): đọc code thấy hợp lý (rẽ hybrid ở :818-820 trước luật chủ đề), nhưng chưa chạy.
- Phụ đề video gốc và video B/C: nhãn nguyên văn chỉ đối chiếu với learning-with.

Việc chưa làm hoặc rủi ro: không kiểm lại các dòng của B-report ngoài DM; có thể sót lỗi nhãn ở câu không có trích số dòng (nhất là mục 1.4, 2.2 Mindset).

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/README.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/bao-cao-agent/O1-chuong-trinh-lo-luyen-doc-lap.md

---

# Vòng 2

KET-LUAN: KHONG-DAT
Độ phủ: 00-DANH-MUC hiện 762 dòng, 46/46 mục (`grep -cE '^\*\*[0-9]\.[0-9]+ '` = 46), 36 dòng "Bài:" (trước 32, thêm 3.0, 4.1, 5.2, 5.6). Đã đọc lại toàn bộ tệp hiện tại. Kiểm 22/22 mục sửa (E1–E8, N1–N14, tính cả mảnh con): 17 đúng, 5 sửa chưa trọn hoặc sinh lỗi mới. Dẫn nguồn mới/đổi: 31/31 đã mở lại bằng lệnh (7 EAIS ở f24c0e9, 10 đường dew/fantasy, 8 learning-with @19b49fe, 4 repo khác, 2 đường jev-research); 29 đúng, 2 sai (đường dew). Bài mới/đổi 11/11 đã đối chiếu với 04-ROADMAP-LAB: 10 khớp, 1 (3.3) còn câu chữ mâu thuẫn. Lỗi chặn: 2. Lỗi nhỏ: 5.

## Lỗi còn lại và lỗi mới (sinh ra từ lượt sửa)

| id | DM:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| R1 | DM:5 (banner) + mục 6.1 (`DM:538-548`), 6.4 (`:569-580`), 6.5 (`:583-589`), 0.4, 3.1, 3.4, 3.9, 6.3, 6.6 | CHẶN | Lỗi E1 chưa hết, và còn bị banner hợp thức hoá. Banner ghi "Mục không gắn bài nào thì đọc lúc nào cũng được". Nhưng các mục không có dòng "Bài:" vẫn chứa đáp án của phiếu. 6.4 nêu "từ chối chạy nếu vai DB là superuser hoặc BYPASSRLS (`pgstore.go:55-61`)" và tenant lấy từ token: là đáp án của L2.2 phá 4, 5 và L2.3 (`04-ROADMAP-LAB.md` dòng 253-254, 270). 6.1 nêu luật "không gọi mạng giữa giao dịch / không giữ giao dịch DB trong lúc gọi AI" (SKILL.md:92, :171): là đáp án của L7.3 phá 3 (BEGIN rồi mới gọi model chậm → `idle in transaction`). 6.5 ghi chuỗi S0→S10 đầy đủ, trong khi L7.1 bắt "Vẽ lại sơ đồ không nhìn tài liệu" (RL:431) và chính 6.5 có "Tự kiểm: vẽ lại S0→S10 không nhìn". 3.4 (pgvector lọc sau) lộ ý của L6.1 phá 3. | `sed -n 253,254p 04-ROADMAP-LAB.md` (phá 4: "Chạy bằng vai BYPASSRLS → chương trình phải từ chối khởi động"); `sed -n 462,463p 04-ROADMAP-LAB.md` (L7.3 phá 3); `sed -n 431p 04-ROADMAP-LAB.md`. Mục không có Bài: `awk '/^\*\*[0-9]\.[0-9]+ /{m=$1} /^- \*\*Bài/{h[m]=1} END{...}'` ra 0.4, 3.1, 3.4, 3.9, 6.1, 6.3, 6.4, 6.5, 6.6 | Bỏ câu "Mục không gắn bài nào thì đọc lúc nào cũng được". Thay bằng: "Mục không có dòng Bài: vẫn chứa đáp án; mở sau khi bài liên quan ĐẠT". Thêm Bài: 6.4 → L2.2, L2.3; 6.1 → L7.3, L5.3; 6.5 → L7.1 (vẽ nhánh nền); 3.4 và 3.9 → L6.1; 0.4 → L1.2. Riêng 6.3, 6.6 để "đọc ngang" thì ghi rõ lý do. |
| R2 | DM:226-227 (2.4), DM:250 (2.5) | CHẶN | Lượt sửa N2 tạo 2 đường dew không tồn tại. Ghi `internal/tools/mcp/init.go` và `dew internal/tools/bash.go:234-281`; thật là `internal/agent/tools/mcp/init.go` và `internal/agent/tools/bash.go`. Người học mở theo không ra tệp. | `ls /home/luannt/application/opensource/dew/internal/tools` → "No such file or directory"; `ls .../dew/internal/agent/tools/bash.go .../mcp/init.go` → có cả hai. Các đường khác (`internal/loop/loop.go`, `internal/agent/agent.go`, `internal/hooks/runner.go`, `internal/agent/hooked_tool.go`, `internal/permission/permission.go`, `internal/agent/toolcall_repair.go`) tồn tại; HEAD dew = 1cc4a08d khớp chỗ ghi `dew@1cc4a08d` | Sửa thành `dew internal/agent/tools/mcp/init.go` (dòng 226 và tên tệp ở 227) và `dew internal/agent/tools/bash.go:234-281`. |
| R3 | DM:71 | NHỎ | Lượt sửa E5 ghi `meteredModel (:553)`. Dòng 553 là dòng trống; `func (m *meteredModel) Generate` ở :554, kiểu `meteredModel` ở :540. (Đề xuất vòng 1 của tôi ghi nhầm `:553`; lỗi là của đề xuất, nay sửa lại.) Các số khác đúng: `:556` là `if _, own := ...(answerFallback); !own`, `:563` là `countUsage`, `:615` là `countUsage(ctx, d.Usage)` trong `answerFallback.Generate`, `server.go:319-320` là `acc.record(..., s.app.model.name)` và `SaveUsage`. | `E show f24c0e9:cmd/eais/app.go \| cat -n \| sed -n 540,563p` | `meteredModel` (`:554`). |
| R4 | DM:325 (3.3) | NHỎ | Sửa N10 chưa trọn. Dòng "Bài:" đã đổi thành "so với tổng IDF và grep" (đúng RL:392), nhưng dòng "Đáp án EAIS" ngay dưới còn "Bài L6.1 nên so ba cách: tổng IDF, BM25, `ts_rank_cd`". Hai dòng liền nhau mâu thuẫn; L6.1 không có `ts_rank_cd`. | `sed -n 392p 04-ROADMAP-LAB.md`: "Tự viết **BM25** và **tổng IDF**, gộp với grep bằng RRF k = 60" | Bỏ câu "Bài L6.1 nên so ba cách..."; hoặc ghi "`ts_rank_cd` là mở rộng ngoài L6.1". |
| R5 | DM:757 (G), DM:737 (F.1) | NHỎ | Sửa N9 chưa trọn. G: "Thời lượng bài là đoán của O1": bản chốt là ước tính của 04 (RL:5 "Mọi thời lượng là ước tính, CHƯA ĐO"). F.1: "theo O1 §4.2 (... 04 §5 cộng ra 8,75 giờ)": con số 8,75 và danh sách buổi là của 04 §5, không phải O1 §4.2. | `sed -n 5p 04-ROADMAP-LAB.md`; `sed -n 473,481p 04-ROADMAP-LAB.md`: 0,75+2+2+2+1,5+0,5 = 8,75 | G: "Thời lượng bài là ước tính của 04-ROADMAP-LAB, CHƯA ĐO". F.1: "theo 04 §3 và §5 (cộng ra 8,75 giờ, CHƯA ĐO)". |
| R6 | DM:226-229 (2.4 "Dùng SDK, có 3 transport...") | NHỎ | Chưa đổi: vẫn là khẳng định lấy từ C3, không nhãn `[ĐỌC]` hay dòng gốc. Không phải lỗi mới; ghi lại vì ngay cạnh R2. | — | Thêm nhãn `[C3, chưa mở lại]` hoặc `init.go:dòng` thật. |
| R7 | DM:207 (2.2) | NHỎ | Chưa đổi: "Bẫy **đã đo**: dew không có trần số bước (`grep ...` = 0 `[ĐO]`)". Kết luận đúng (tôi đã đọc `StopWhen` ở `agent.go:1458-1505`: chỉ có kiểm cửa sổ ngữ cảnh và phát hiện lặp; fantasy có `StepCountIs` nhưng dew không dùng). Nhưng nhãn `[ĐO]` dựa trên grep = 0 và chữ "đã đo" gợi ý đo thật. | `grep -rn "StepCountIs\|MaxSteps" dew/internal --include=*.go` → 0; `sed -n 1458,1507p dew/internal/agent/agent.go` | Đổi thành "`[ĐỌC]` `StopWhen` chỉ có 2 điều kiện (`agent.go:1458-1505`); grep StepCountIs/MaxSteps = 0 xác nhận". |

## Kiểm từng mục đã sửa (22 mục)

- E1: một nửa. Banner có và đúng chỗ, đúng nội dung README §1; F.3 sửa đúng ("mọi phần của mục"). Còn lỗ ở câu "mục không gắn bài..." (R1).
- E2: đúng. DM:30 "kiem ký và MỌI phép phá của bài cho đúng mã thoát ghi trong 04-ROADMAP-LAB (§0)"; RL:23 khớp.
- E3: đúng. DM:483 "SKIP và 0 test chạy tính INCONCLUSIVE (mã 2), không bao giờ PASS (04 L0.2 phá 6)"; RL:155 khớp.
- E4: đúng (9 phép phá, RL:147-157).
- E5: đúng về nội dung, lệch một dòng ở `:553` (R3).
- E6: đúng. 4.4 nay nói "C4 không thấy... nhưng repo có mẫu nằm ngoài danh sách đọc: SDE cascade (`jev-research/awesome-jev-examples/README.en.md:84`) và `HeuristicTriageBackend` (`.../jev_vs/baselines.py`)". Đã mở: README.en.md:84 đúng nguyên văn "Structured-extraction cascade ... Extract with a small model, verify fields with Jev, and escalate when needed"; đường baselines.py tồn tại (`decision-models-experiments/experiments/03-jev-vs-open-document-tasks/jev_vs/baselines.py`, class ở :83).
- E7: đúng. DM "(🎙 qit/08:48 'anh em phải thử'; ở qit/07:39 câu này là 💡 của người ghi)"; `qit/08:48` là nguyên văn 🎙, `qit/07:39` là 💡; mục qit/07 trong T7.1 không còn "'phải thử'" trong nhóm 🎙.
- E8: đúng. DM:18 "bài trong `04-ROADMAP-LAB.md` §4 (bản chốt; O1 là bản đề xuất đầu)"; 2.5 "Buổi 0 (04 §3)".
- N1: đúng. `store.go:290-297`; số 0/14, 12/14 ở :291-292, SQL OR ở :296-297.
- N2: sửa một phần. `fantasy@v0.45.1/agent.go:943/:1077-1079/:1832/:1720-1792` đúng; `dew@1cc4a08d`, `internal/loop/loop.go:263`, `internal/agent/agent.go:1458-1505/:291-320/:2005-2186/:2508-2526`, `internal/hooks/runner.go`, `internal/agent/hooked_tool.go`, `internal/permission/permission.go`, `internal/agent/toolcall_repair.go` đúng. Hai đường sai (R2).
- N3: đúng ("🎙 qit/02:10-19; 💡 :21"; :21 là 💡; :10, :12, :13, :17-19 là 🎙; :11 là dòng mô tả không nhãn, không đáng kể).
- N4: đúng ("31 tệp .md; C5 đọc thêm 46 tệp omnihub, tổng 77"); `ls-tree` @19b49fe = 31 md.
- N5: đúng. 3.5 `rrfK = 60` đổi thành `[ĐỌC]`; 4.2 độ tin và `permutations` đổi thành `[ĐỌC]`; câu "chỉ ở" bỏ.
- N6: đúng ("luồng 8 bước là slide QIT, `LUONG-MINDSET.md:24`; '9 luật luôn bật' là bản gộp của mình"); LUONG:24 ghi "Tám bước là slide của Quân IT" (🎬).
- N7: đúng. Header cột T7 gắn 💡 cho "câu hỏi gốc do lt/07 §1"; thứ tự 4 câu hỏi gắn "(💡 thứ tự do mình đặt, không phải của QIT / TD / LT)"; "hỏi có cần AI không" tách 🎙 và 💡.
- N8: đúng (qit/11-13 "phần kỹ thuật do khách mời... chỉ qit/11 §1 là phần host, nhãn 🎬"; lt/08 bỏ "cùng họ").
- N9: một phần. Header trạng thái và F.4 đã sửa đúng (lò ở `docs/sources/lo-luyen/`, `lab/`, subllm đã chốt: NHAT-KY.md:58, README:78). 8,75 giờ đúng. Còn R5.
- N10: một phần. Bài mới/đổi đối chiếu RL: 0.5 (bằng lời + L6.3 đóng) đúng; 3.5 "L6.1 (RRF, phá 5–6), L6.3 (đóng)" khớp RL phá 5 (một ngưỡng cho RRF và BM25) và phá 6 (phá hoà); 4.2 "L5.1 nhánh C (INCONCLUSIVE vì subllm không trả logprobs); tự dựng thuộc L8 đóng" khớp RL:342 và L8; 2.7 thêm L3.1 khớp RL:281-284; 3.0 → L6.2 (c) khớp RL L6.2 Đoán (c) "điểm hoà vốn"; 4.1 → L5.1 khớp; 5.2 → L7.1 khớp ("dưới 10 cặp lệch thì ra INCONCLUSIVE"); 5.6 → L0.2 (các phép phá) chấp nhận được (phép phá của L0.2 là đột biến lên `kiem`); 3.3 → L6.1 đúng nhưng còn R4. Còn thiếu Bài ở 0.4, 3.1, 3.4, 3.9, 6.1, 6.3-6.6 (gắn với R1).
- N11: đúng. 6.5: S0 vào, S1 tenant/danh tính, S2 chuẩn hoá, S3 nhận dạng thực thể, S4 hiểu ý, S5 định tuyến, S6 lấy số/tra tài liệu, S7 gói ngữ cảnh, S8 viết, S9 kiểm, S10 trả lời kèm vết: khớp CLAUDE.md §11.
- N12: đúng. G ghi "43/43 nút của R1 (42 mục + T7)... chưa có nguồn gốc cho 2.7, 3.0, 6.5, 6.6" và `log/cong-cu/do_phu.py` (tồn tại).
- N13: đúng (DM:41 "đã đọc trọn 117/117 tệp mã chạy của EAIS, không tính test").
- N14: đúng. DM không còn câu "Bản trước ghi nhầm policy.go:68" và "sáu nhịp phỏng theo O1"; `log/NHAT-KY.md:167-169` có cả hai.

## Đã kiểm, không lỗi (trên tệp hiện tại)
- Tất cả dẫn nguồn đã kiểm ở vòng 1 mà chưa bị đổi: giữ nguyên kết quả. Không dòng nào khác bị dịch.
- Mindset: không thấy nhãn mới sai. 🎙 qit/02:10-19, 🎙 qit/08:48, 💡 qit/07:39, 💡 qit/02:21, 🎬 LUONG:24 đều đúng nhãn @19b49fe.
- `mcnemar` và các số cổng G7, bảng 4/23/24/25: giữ nguyên, đã đúng ở vòng 1.
- Banner `lab/SO.md` tồn tại (`ls lab` có `SO.md`).
- Lượt sửa không sinh lỗi nhãn mindset hay lỗi số liệu mới nào khác ngoài R2, R3.

## Không kiểm được
- Như vòng 1: các nguồn ngoài của R1 (80/1.000; 53,8/56,1; −67 %; arXiv 2404.13076; README pgvector; spec MCP 2026-07-28; Anthropic từ chối temperature); lời khai B/C/D (cầu chat giữ lịch sử RAM; "chỉ 4/12 route cần model"; "4 vai qua 3 lần nới"; Kev/CLM/ECE; ragbot lỗi 2, 5, 6, 8, 9, 10, "NaN→1.0", "61 % trace"; "3 transport + OAuth" của dew MCP); audit-v1 của AdapChunk-App; `rag.go:818-829` chỉ đọc, chưa chạy.
- Ở vòng này: không chạy lại mã nào; không mở `.env*`, holdout hay dữ liệu khách. Thời lượng 8,75 giờ là phép cộng từ bảng RL §5, chưa đo.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/README.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/log/NHAT-KY.md

---

# Vòng 3

KET-LUAN: KHONG-DAT
Độ phủ: tệp hiện 772 dòng (vòng 2: 762 dòng, +10 đúng bằng 10 dòng "Bài:" mới; các dòng khác chỉ sửa tại chỗ). Kiểm 46/46 mục có dòng "Bài:" (`grep -c '^- \*\*Bài:\*\*'` = 46, 46 tiêu đề `**x.y`). Đối chiếu 46/46 dòng Bài với 04-ROADMAP-LAB: 43 khớp chủ đề, 3 để lộ đáp án sớm hơn bài sở hữu nó (ba lỗi chặn bên dưới). Sửa R1–R7: 7/7 đã áp dụng; R1 chỉ đạt về mặt cơ chế, còn 3 chỗ rò. Lỗi chặn: 3. Lỗi nhỏ: 3.

## R1–R7: đã kiểm trên tệp hiện tại
- R1 (banner): đúng nội dung. Dòng 5: "Mỗi mục chỉ mở sau khi bài ghi ở dòng 'Bài:' của nó ĐẠT (README §1)... Chỉ T7 đọc lúc nào cũng được." 10 dòng Bài mới đã có: 0.4→L1.2; 0.6→L5.1 + L6.3; 3.1→L6.1; 3.4→L6.1; 3.9→L6.1; 6.1→L5.3, L7.3; 6.3 và 6.6→"đọc ngang: mở sau L7.3"; 6.4→L2.2, L2.3; 6.5→L7.1. Các chủ đề khớp RL: 6.4 khớp RL:253-254 (BYPASSRLS) và L2.3; 6.1 khớp L7.3 phá 3 (BEGIN rồi gọi model chậm); 6.5 khớp RL:431 ("Vẽ lại sơ đồ không nhìn tài liệu"); 0.4→L1.2 khớp "Con số do ai sinh"; 3.4, 3.9→L6.1 hợp lý; 0.6 có nói đúng "subllm không có embedding" (`docs/tich-hop-ung-dung.md:173`, README.md:81) và "subllm không trả logprobs".
- R2: đúng. Dòng 228 `internal/agent/tools/mcp/init.go`, dòng 252 `dew internal/agent/tools/bash.go:234-281`; cả hai tệp tồn tại (`ls`).
- R3: đúng. Dòng 71 `meteredModel (:554)`; :554 là `func (m *meteredModel) Generate`, :556, :563, :615 như cũ.
- R4: đúng. Dòng 330 "Bài L6.1 so BM25 với tổng IDF (và grep); `ts_rank_cd` là mở rộng ngoài L6.1", khớp RL:392.
- R5: đúng. F.1 (dòng 749): "theo 04 §3 và §5 (cộng ra 8,75 giờ, CHƯA ĐO)"; G (dòng 771): "ước tính của 04-ROADMAP-LAB, CHƯA ĐO"; RL:5 và RL:473-481 khớp.
- R6: đúng. Dòng 229 có nhãn `[C3, chưa mở lại]`.
- R7: đúng. Dòng 209 "`StopWhen` chỉ có 2 điều kiện, tràn ngữ cảnh và phát hiện lặp (`dew internal/agent/agent.go:1458-1505`) `[ĐỌC]`; grep ... = 0 xác nhận"; đã mở lại `agent.go:1458-1507`: đúng 2 hàm điều kiện, không có `StepCountIs`.
- Lượt sửa không làm trôi dòng nào: mọi dẫn nguồn đã kiểm ở vòng 1 và vòng 2 giữ nguyên (vì chỉ thêm dòng Bài và sửa tại chỗ).

## Lỗi chặn (rò đáp án mà banner chưa chặn, vì dòng Bài của mục trỏ tới bài SỚM hơn bài sở hữu đáp án)

| id | DM:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| S1 | mục 0.6, dòng "Bài:" (`L5.1 (...); embedding và reranker thuộc L6.3 đóng`) và "Đáp án EAIS" của 0.6 (~dòng 127-132) | CHẶN | 0.6 mở sau L5.1 sẽ lộ đáp án EAIS của L5.3 phá 3: `TestKhongCoDuongGoiModelThat` (`cmd/eais/unit_test.go:209`), cổng AST chỉ cho 4 hàm dựng, kèm "lỗ của cổng". RL L5.3: "Test `go/ast` chỉ cho phép các hàm dựng model nằm trong danh sách" và phá 3 "Thêm một lời gọi model ngoài danh sách → test AST đỏ". Người học tự dựng cổng ở L5.3 sau khi đã đọc cổng thật. | `sed -n 367,379p 04-ROADMAP-LAB.md`; `grep -n "TestKhongCoDuongGoiModelThat" 00-DANH-MUC-HIEU-TU-GOC.md` | Bài của 0.6: "L5.1, L5.3 (cổng AST); embedding và reranker thuộc L6.3 đóng". |
| S2 | mục 3.8, dòng "Bài: L6.1, A4-L9" và bẫy `eval_ragas.py:293` (~dòng 380-384) | CHẶN | 3.8 mở sau L6.1 sẽ lộ L6.2 phá 5: "Thiếu đoạn truy hồi mà bộ chấm lùi về đoạn vàng → `kiem` ra 2" (RL:~419) cùng bảng 2×2 của L6.2. Mục 3.8 ghi sẵn "ragbot dùng ngữ cảnh vàng làm đường lùi khi response thiếu `contexts` (`or`)" và "Chấm trên ngữ cảnh vàng là đo một hệ không tồn tại". | `sed -n 406,423p 04-ROADMAP-LAB.md` (L6.2 Phá 5 và "bảng 2×2: đoạn vàng có trong top-k × trả lời đúng") | Bài của 3.8: "L6.1, L6.2, A4-L9". |
| S3 | mục 5.1, Mindset (dòng "LT 🎙 '…agents can actually tell and when they do they change their behavior' (`lt/06:19`): thư mục eval phải đặt tên tự nhiên, để agent không biết mình đang bị chấm") | CHẶN | 5.1 gắn với L0.2 (bài số 2), nhưng câu này là đáp án của L7.2: "Chạy cùng người giải trên cùng ca theo hai kiểu: ID lộ chữ 'eval_case_07', và tên tự nhiên. Đoán: ... hai cách đặt tên chênh nhau bao nhiêu". Đọc 5.1 sau L0.2 là biết hướng kết quả của phép đoán ở L7.2. | `sed -n 442,454p 04-ROADMAP-LAB.md` (L7.2 Tự gõ, Đoán, Phá 5); `grep -n "agents can actually tell" 00-DANH-MUC-HIEU-TU-GOC.md` | Chuyển bullet đó sang mục 5.3 (Bài L7.2); 5.1 giữ hai câu LT còn lại ("unit test for an agent", "YOU are the verifier"). |

## Lỗi nhỏ
- N1 (banner, dòng 5): "bài ghi ở dòng Bài của nó ĐẠT" không nói rõ khi dòng có nhiều bài. Ví dụ 6.1 (L5.3, L7.3): mở sau L5.3 sẽ lộ luật "không gọi mạng giữa giao dịch" của L7.3 phá 3. Thêm: "mở sau khi MỌI bài trong dòng ĐẠT".
- N2 (mục 0.5, 2.5, 6.3, 6.6): dòng Bài ghi "tự kiểm bằng lời; L6.3 là bài đóng", "Buổi 0 (04 §3)" và "đọc ngang: mở sau L7.3". L6.3 đóng thì không bao giờ ĐẠT, nên 0.5 không bao giờ mở theo quy tắc banner; Buổi 0 không phải bài có ĐẠT. Ghi rõ điều kiện mở: "0.5: mở sau L1.2" và "2.5: mở sau Buổi 0".
- N3 (6.3, 6.6): "đọc ngang (không gắn bài riêng): mở sau L7.3" mâu thuẫn nhẹ với banner "chỉ T7 đọc lúc nào cũng được". Không sai, nhưng 6.6 là bước 0 của L1.1 (cổng 9 câu, ai ký `sla.md`, RL:168-172) nên mở sau L7.3 thì muộn; nếu muốn người học dùng sớm thì đổi thành "L1.1".

## Không kiểm được
- Như vòng 1 và vòng 2 (nguồn ngoài R1, lời khai B/C/D, ragbot lỗi 2, 5, 6, 8, 9, 10, "NaN→1.0", "61 % trace", audit-v1 của AdapChunk-App). Không chạy mã nào.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/README.md

---

# Vòng 4

KET-LUAN: KHONG-DAT
Độ phủ: tệp 772 dòng (không đổi số dòng so với vòng 3); đã đọc lại các dòng đổi và rà nội dung cả 46 mục + T7, T7.1, T8, §A, §B, §D, §E, §F, §G đối chiếu với thứ tự L0.1 → L0.2 → L1.1-1.3 → L2.1-2.3 → L3.1-3.2 → L4.1-4.2 → L5.1-5.3 → L6.1-6.3 → L7.1-7.3 của 04-ROADMAP-LAB. Sửa S1–S3, N1–N3: 5/6 đúng, 1 (S3) đặt sai chỗ. Rà rò đáp án theo thứ tự bài: 44/46 mục sạch; 0 mục trong §C còn lộ phá/đoán của bài muộn hơn một cách rõ ràng; còn 2 chỗ ngoài banner (T7.1 và §E) vẫn lộ, và 1 chỗ nhỏ trong 4.2. Lỗi chặn: 2. Lỗi nhỏ: 3.

## Kiểm sửa S1–S3, N1–N3

- S1: đúng. Mục 0.6: "Bài: L5.1 (model quyết định có kiểu), L5.3 (cổng AST); embedding và reranker thuộc L6.3 đóng". Khớp RL L5.3 ("Test `go/ast`..." và phá 3).
- S2: đúng. Mục 3.8: "Bài: L6.1, L6.2, A4-L9". Khớp RL L6.2 phá 5 (đoạn vàng) và bảng 2×2.
- S3: SAI CHỖ. Câu "LT 🎙 '…agents can actually tell…' (`lt/06:19`): thư mục eval phải đặt tên tự nhiên..." đã rời 5.1 (đúng) nhưng nằm ở DM:522-523 trong mục 5.4 (Agent verification, Bài L7.3, L2.2), ngay dưới câu "actual tool calls" như một gạch con. Mục 5.3 (L7.2) không có nó. Về rò thì không còn rò vì 5.4 mở sau L7.3 muộn hơn L7.2; nhưng đặt sai mục, định dạng thành bullet con của câu LT khác, và sai ý của lời sửa. (N1 bên dưới)
- N1 (banner): đúng. Dòng 5: "chỉ mở sau khi MỌI bài ghi ở dòng 'Bài:' của nó ĐẠT".
- N2: đúng. 0.5: "mở sau L1.2 (tự kiểm bằng lời); phần lai thuộc L6.3 đóng, A4-L9". 2.5: "mở sau Buổi 0 (04 §3), A4-L1".
- N3: đúng. 6.6: "L1.1 (bước 0: cổng 9 câu, ai ký `sla.md`)". Khớp RL:168-172 và L1.1 phá 4.
- Lượt sửa không làm trôi dòng dẫn nguồn nào (tệp vẫn 772 dòng; chỉ đổi dòng Bài và vị trí một bullet).

## Lỗi chặn

| id | DM:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| T1 | T7.1, dòng 670 ("lt/06: eval là unit test cho agent (:11); agent biết khi bị chấm (:19); lặp tới 10/10 (:24)") | CHẶN | T7 được banner cho đọc "lúc nào cũng được", nhưng T7.1 vẫn ghi kết quả của L7.2: "agent biết khi bị chấm". RL L7.2 Tự gõ: chạy cùng người giải theo hai kiểu "ID lộ chữ 'eval_case_07', và tên tự nhiên"; Đoán: "hai cách đặt tên chênh nhau bao nhiêu"; Phá 5. Đây chính là phát hiện đã bị đưa khỏi 5.1 ở S3, nhưng lại còn nguyên ở T7.1. | `sed -n 442,454p 04-ROADMAP-LAB.md`; `sed -n 670p 00-DANH-MUC-HIEU-TU-GOC.md` | Đổi thành "lt/06: eval là unit test cho agent (:11); lặp tới 10/10 (:24); còn một ý ở :19 (mở sau L7.2)". Hoặc ghi "(mở sau L7.2)" cạnh ý :19. |
| T2 | §E (DM:719-731), bảng "10 lỗi của ragbot" | CHẶN | §E không phải mục §C nên banner không chặn, nhưng bảng ghi sẵn các bẫy mà phiếu bắt tự phá. Lỗi 2 "Dọn rác làm mất header bảng" và Lỗi 7 "Hai thang điểm dùng chung một ngưỡng" = L6.1 phá 2 ("bảng lặp header") và phá 5 ("dùng chung một ngưỡng cho điểm RRF và BM25"); Lỗi 3 "Lọc quyền không có tác dụng" = L6.1 phá 3 (5 đoạn ngoài quyền); Lỗi 4 "RAGAS chấm trên ngữ cảnh vàng" = L6.2 phá 5 (bộ chấm lùi về đoạn vàng → `kiem` ra 2). Đọc §E trước L6.1 là biết trước ca phá. | `sed -n 383,404p 04-ROADMAP-LAB.md` (L6.1 phá 2, 3, 5); `sed -n 406,423p 04-ROADMAP-LAB.md` (L6.2 phá 5); `sed -n 719,731p 00-DANH-MUC-HIEU-TU-GOC.md` | Thêm vào banner (hoặc ngay dưới tiêu đề §E): "§E chứa bẫy của L6.1/L6.2: đọc sau khi L6.2 ĐẠT". Tương tự §D nếu cần (§D chỉ là bảng "cần hiểu trước", không có đáp án, không bắt buộc). |

## Lỗi nhỏ

- N1 (S3, DM:522-523): đặt câu "agents can actually tell" vào mục 5.3 (Bài L7.2, "Mindset") thay vì dưới 5.4; viết thành bullet riêng, không lồng dưới câu "actual tool calls".
- N2 (mục 4.2, dòng 429-430, Bài chỉ L5.1…): "Tự tin ≠ đúng: ... độ đúng 0,100 ở độ tin 0,949" và "Đo ECE: tập fit phải khác tập đo" là cùng ý với L5.2 Đoán ("`tin` tự khai có khớp với tỉ lệ đúng không") và L5.2 phá 1 ("Dùng cùng một nửa để chọn và để kiểm → `kiem` đỏ"). Số 0,949 nói về checkpoint khác miền, và nguyên tắc chọn/kiểm trên hai nửa đã nằm sẵn trong phiếu L5.2, nên rò nhẹ. Thêm L5.2 vào dòng Bài của 4.2 là gọn nhất.
- N3 (mục 1.3, Bài L1.1; Đáp án EAIS): nêu `answerFallback` lùi về trích nguyên văn, và "đúng khuôn mà sai số bị S9 chặn, không thử trích". Cách lùi này là Tự gõ của L6.2 ("Model lỗi hoặc sai khuôn → trả trích nguyên văn, có nhãn dự phòng"); chỉ là con trỏ vào mã EAIS, không phải kết quả đo, nên nhỏ. Có thể thêm "(L6.2)" vào dòng Bài của 1.3 hoặc để nguyên.

## Rà 46 mục theo thứ tự bài (kết quả)

- Sạch (dòng Bài đủ muộn so với mọi bẫy trong mục): 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 1.1, 1.2, 1.4, 1.5, 2.1, 2.2, 2.3, 2.4 (vì cần cả L4.1 và L4.2), 2.5, 2.6 (cần cả L2.2 và L7.3), 2.7, 3.0, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8 (đã thêm L6.2), 3.9, 3.10, 4.1, 4.3, 4.4, 4.5, 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 6.1 (cần L5.3 và L7.3), 6.2 ("mọi bài"), 6.3, 6.4, 6.5, 6.6.
- Mục có nhận xét nhỏ: 1.3 (N3), 4.2 (N2).
- Ngoài §C: T7 bảng (sạch); T7.1 (T1); T8 (sạch: không có kết quả đo); §A, §B (sạch); §D (bảng "cần hiểu trước", sạch); §E (T2); §F, §G (sạch).

## Không kiểm được
- Như các vòng trước: nguồn ngoài R1, lời khai B/C/D, ragbot lỗi 2, 5, 6, 8, 9, 10, "NaN→1.0", "61 % trace", audit-v1 của AdapChunk-App. Không chạy mã nào.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/README.md

---

# Vòng 5

KET-LUAN: DAT
Độ phủ: tệp 774 dòng (+2 so với vòng 4: dòng cảnh báo §E và dòng trống). 46/46 tiêu đề mục, 46/46 dòng "Bài:". Kiểm 5/5 mục sửa (T1, T2, N1, N2, N3) trên tệp hiện tại. Rà rò đáp án theo thứ tự bài trên toàn tệp: 46 mục §C, T7, T7.1, T8, §A, §B, §D, §E, §F, §G và phần đầu tệp (dòng 1-27). Không còn lỗi chặn. Lỗi nhỏ: 3. Dẫn nguồn đã kiểm ở các vòng trước (`dew internal/agent/tools/...`, `:554`, `store.go:290-297`, `qit/08:48`...) giữ nguyên: `grep` không còn `internal/tools`, `:553`, "ba cách", "đoán của O1".

## Kiểm sửa T1, T2, N1, N2, N3

- T1: đúng. Dòng 670: "lt/06: eval là unit test cho agent (:11); còn một ý ở :19 (mở sau L7.2); lặp tới 10/10 (:24)". Câu "agent biết khi bị chấm" không còn trong T7.1. (Còn dư âm ở dòng con 671, xem N1.)
- T2: đúng. Dòng 721 (dưới tiêu đề §E, dòng 719): "⚠️ §E chứa bẫy của L6.1 / L6.2: đọc sau khi L6.2 ĐẠT". Các lỗi trong bảng §E (header bảng, một ngưỡng cho hai thang, lọc quyền, ngữ cảnh vàng, số kiểu Việt) đều thuộc L1.1-L6.2, nên cổng "sau L6.2" là đủ muộn.
- N1 (câu "agents can actually tell"): đúng chỗ. Chỉ còn đúng 1 lần trong tệp (dòng 519), thuộc mục 5.3 (Bài L7.2, dòng Mindset). Mục 5.1 và 5.4 không còn câu này. Về nội dung và gating: đúng; về định dạng: xem N2.
- N2 (4.2): đúng. Bài của 4.2 nay "L5.1 nhánh C (...), L5.2; phần tự dựng model nhỏ thuộc L8 đóng; A4-L6, A4-L7". Khớp RL L5.1/L5.2.
- N3 (1.3): đúng. Bài của 1.3 nay "L1.1, L6.2 (lùi về trích nguyên văn)". Khớp RL L6.2 Tự gõ "Model lỗi hoặc sai khuôn → trả trích nguyên văn".

## Rà rò đáp án ngoài §C

- §A, §B: sạch (chỉ có định nghĩa ĐẠT/đã hiểu, bản đồ chủ đề; không có kết quả đo hay ca phá).
- §D: sạch (bảng "cần hiểu trước", không có đáp án).
- §E: có cảnh báo (T2); đủ muộn.
- §F: sạch. §G: sạch (số dòng đọc, danh sách phát hiện B1-B4 không trùng ca phá nào của phiếu; "Ready thiếu 5 bảng", "execution/reports không nối" không thuộc bài nào).
- T7, T7.1: sạch về kết quả đo. Mục lục ý chỉ gọi tên chủ đề (ví dụ "brief 5 yếu tố", "đọc lời gọi tool thật"); không có kết quả hay số của phiếu. Chỉ còn dư âm ở dòng 671 (N1).
- T8: sạch (cổng đóng, không có kết quả).

## Lỗi nhỏ

- N1 (T7.1, dòng 671): "💡 mình thêm: điểm này căng với chuyện overfit của QIT. lt/06 không nhắc overfit." đứng ngay dưới dòng :19 đã gắn "(mở sau L7.2)"; "điểm này" vẫn trỏ về ý agent-biết-khi-bị-chấm nên gián tiếp nói ý đó có hại cho đo lường. Rò nhẹ và mơ hồ; có thể thêm "(mở sau L7.2)" vào cuối dòng 671 hoặc chuyển sang mục 5.3.
- N2 (định dạng, dòng 518-520): trong 5.3 có dòng trống trước "- **Mindset:**", và ngay sau đó, không có dòng trống, tiêu đề "**5.4 Agent verification.**" dính vào bullet Mindset (markdown coi là dòng tiếp nối của mục danh sách). Thêm một dòng trống trước "**5.4 ...**" và bỏ dòng trống ở 518 cho giống các mục khác.
- N3 (banner, dòng 5): vẫn ghi "Chỉ T7 (mindset, đọc ngang) là đọc lúc nào cũng được", trong khi §A, §B, §D, §F, §G và T8 cũng không có đáp án và đọc tự do được, còn §E bị khoá sau L6.2 (cảnh báo nằm ở dòng 721, không ở banner). Nên thêm vào banner: "§A, §B, §D, §F, §G, T7, T8 đọc tự do; §E đọc sau L6.2".

## Không kiểm được
- Như các vòng trước: nguồn ngoài R1, lời khai B/C/D, ragbot lỗi 2, 5, 6, 8, 9, 10, "NaN→1.0", "61 % trace", audit-v1 của AdapChunk-App. Không chạy mã nào.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/README.md
