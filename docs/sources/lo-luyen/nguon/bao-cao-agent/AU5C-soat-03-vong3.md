KET-LUAN: KHONG-DAT
Độ phủ: 152 lần trích `tệp:dòng` trong 03 (138 có tên tệp + 14 chỉ ghi `:số`), tức khoảng 58 dải EAIS main + 2 w-prov + 5 dew + 3 C-1 (mỗi dải một lần mở). Đã mở đủ 152/152. Khớp nội dung 150, lệch 2 (đều NHỎ: N1 và N10). Mindset: 20 lần trích, 19 câu khác nhau, 20/20 đúng dòng và đúng nhãn. Bảng 18 giới hạn: 18/18 hàng mở nguồn, 17 đạt, hàng 11 có lỗi CHẶN. Tiêu đề V0–V4 so với 00 và 04-ROADMAP-LAB: 5/5, riêng V2b và V3 thiếu vài bài (xem N14). Đã chạy lại 6 lệnh `[ĐO]` của 03: `.Generate(`, Rewrite/Embed/Rerank, `TraceSaveFailed`, `NewDecider`, `semaphore|inflight|LimitListener` ra 0, `consent|đồng ý`. Cả 6 khớp.

## 1. O5 đã sửa đúng chưa

| lỗi O5 | trạng thái | bằng chứng |
|---|---|---|
| C1 (03:92 "một chỗ gọi model") | ĐÃ SỬA ĐÚNG (03:94-96) | `git grep -n '\.Generate(' f24c0e9 -- core/pipeline` ra đúng `ask.go:792`. `hoi_thoai.go:106`, `semantic.go:137`, `semantic.go:193` đúng dòng. Lệnh grep ra thêm 4 dòng mà 03 không kể: `app.go:652`, `embed.go:96,116` (hai lớp bọc) và `pgstore/vector.go:53` (đường nạp). Không sai. |
| C2 (nhánh nền top-3 là "hình nộm") | ĐÃ SỬA ĐÚNG (03:59, 175-176, 280) | `baseline.go:24-32` ghi `DefaultTopK = 10`; `baseline.go:69` dựng `MemoryIndex` không gắn Semantic. |
| C3 ("thiếu 1 câu" đặt sau 24/30) | ĐÃ SỬA ĐÚNG (03:153) | `ROADMAP-RAG.md` dòng 648-652: B3 24/30, B4 25/30 với 10 lời gọi. Bớt 2/7 = 28,6 %, thiếu đúng 1 câu để đạt 30 %. |
| C4 (Little, "gấp 22 lần") | ĐÃ SỬA ĐÚNG (03:191) | W là thời gian trung bình, 22 lần là trần trên. 660/30 = 22. |
| N1–N6, N8, N9, N11–N14 | ĐÃ SỬA | N4 ở 03:144, N5 ở 03:192, N6 ở 03:218 (4 vai qua 3 lần nới; `git log -G'allowed := map'` ra `71d0207`, `9720b78`, `0684a2f`). N8 ở 03:291. N9 ở 03:297 (lệnh `show 19b49fe:lauren-tan/docs/07-…md` in được dòng 21-36). N12 khớp 02:7. |
| N10 (C-1) | ĐÃ SỬA ĐÚNG (03:300) | `retrieval_12docs_6cat_scoreboard.csv:2` `hit_rate` 0.25; `rescored_12docs_answer_scoreboard.csv:2` faithfulness 0.9402, context_recall 0.8817; `scripts/metrics.py:453` `min_overlap_chars: int = 50`. |
| N7 (câu "hai chỗ có mã nối / ba quyết định") | CHỈ SỬA MỘT PHẦN | Xem N7 bên dưới. |
| A5 (chuỗi giới hạn các vòng) | ĐÃ SỬA (03:30, cột bảng 32) | Khớp phân tích của O5. |

## 2. Bảng lỗi

| id | tệp:dòng trong 03 | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| C-A | 03:151 | CHẶN | "thứ tự chính dự án đo" là khẳng định vượt nguồn. Chuỗi "thước đo sai > cấu hình quyền > tìm đúng đoạn > phân loại ý định" do D2b xếp từ ba phát hiện rời. Repo không đo thứ tự nào. | `quan-it/docs/07-jev-deterministic-ai.md:89-90` (learning-with@19b49fe) chỉ nói hai ý: lỗi ở cấu hình quyền, tầng sai kế tiếp là tìm tài liệu. Hai ý này mang nhãn 💡 của người ghi chứ không phải số đo. `ROADMAP-RAG.md:665-668` chỉ nói bộ chấm cũ sai, chấm lại 22→19 và 22→15. D2b§4 liệt kê theo hàng, không xếp hạng. | "- **Vỡ trước** (thứ tự do D2b xếp từ ba phát hiện riêng của repo, `[SUY RA]`; số: `[số của repo, chưa chạy lại]`; D2b§4):" |
| C-B | 03:57 (cột bẫy hàng 11), cùng chỗ 03:140-144 | CHẶN | Cột bẫy ghi "ngưỡng chọn trên bộ phát triển" như thể ngưỡng của main đã chọn. Thực tế `EAIS_RAG_MIN_SCORE` chưa chọn nên mặc định 0. Khi đó `gate < sem.MinScore` (`semantic.go:206`) không bao giờ đúng, và nhánh `MinScore > 0` ở `rag.go:818` không chạy. Cơ chế "im theo điểm" nằm ở cột "cơ chế" như đang bật. 01:193 trong chính lò đã ghi "chưa chọn". | `CHO-QUYET-DINH.md:178` (cuối ô): "Ngưỡng `EAIS_RAG_MIN_SCORE` chưa chọn (trống = vẫn qua luật 'biết im' theo chủ đề…)". `app.go:212-213`: chỉ gán khi biến môi trường khác rỗng. `rag.go:861-862`: MinScore = 0 thì đi qua luật chủ đề rồi mới `hybrid`. `01-LUONG-ROADMAP-EAIS.md:193`. | Cột bẫy hàng 11: "mặc định `EAIS_RAG_MIN_SCORE` rỗng ⇒ 0 ⇒ nhánh `gate < MinScore` không chạy, im nhờ luật chủ đề (`rag.go:821-858`) (`CHO:178` ghi 'chưa chọn'); khi đặt `MinScore > 0` thì BỎ luật chủ đề (`rag.go:818-820`); ngưỡng cần chọn trên bộ phát triển rồi kiểm trên bộ độc lập (README.md:289-290)". Ở 03:140 thêm "(chỉ khi `MinScore > 0`)" sau "gate < MinScore ⇒ IM". |
| N1 | 03:153; 03:152 | NHỎ | Dải `ROADMAP-RAG.md:648-655` thiếu dòng 656. Dòng này có "KHÔNG ĐẠT — B2 bớt 1/7 lỗi (14%)", và 14 % là của B2, không phải B3. Con số "chấm lại 22 → 19 / 22 → 15" ở 03:152 không có dẫn. | `git show f24c0e9:docs/ROADMAP-RAG.md \| sed -n 656p`; `sed -n 666p` ra "B1 22 → 19 trên bộ độc lập; 22 → 15 trên bộ phát triển". | Đổi thành `docs/ROADMAP-RAG.md:648-656`, và thêm `:666` sau "22 → 15". Thêm "(14 % tính cho B2, B3 cũng bớt 1/7)". |
| N2 | 03:8, 03:307 | NHỎ | "48 vị trí (46 dải + 2 dòng đầu hàm)" không tái lập. Tôi đếm khoảng 58 dải EAIS main sau khi gộp dải chồng nhau và dải trùng; 2 w-prov. Lệnh đếm trong 03 ra 85 chuỗi (74 chuỗi sau khi gộp theo tên tệp), chưa kể 14 chỗ chỉ ghi `:số`. | `grep -oE '[A-Za-z0-9_./-]+\.(go\|sql\|sh\|md\|yml):[0-9][0-9,-]*' 03-*.md \| sort -u \| wc -l` ra 85. Gộp tay, kể cả CLAUDE.md/CHO/ROADMAP-RAG, ra khoảng 58. | "Kiểm: khoảng 58 dải `tệp:dòng` EAIS ở main (152 lần trích, gồm 14 chỗ chỉ ghi `:số`) + 2 ở w-prov…". Bỏ cụm "Quá mức ~40…" hoặc đổi theo số mới. |
| N3 | 03:309 so với 03:300 | NHỎ | 309 vẫn ghi "`C-1`: không mở lại", trong khi 300 nói soát O5 đã mở C-1. | đọc hai dòng. | 03:309 bỏ `C-1` khỏi danh sách; ghi "C-1: chỉ mở 3 chỗ ở mục 6 #10". |
| N4 | 03:266 | NHỎ | "trỏ cả ba vai vào một server giả". Pack lai gồm ViếT lại + ANSWER + EMBED + RERANK = 4 vai (`unit_test.go:204`, `app.go:136-165`). Chỗ này còn sót lỗi số vai mà O5 N6 đã chỉ. | `unit_test.go:204` "Bốn hàm dựng". | "trỏ cả bốn vai (REWRITE, ANSWER, EMBED, RERANK) vào một server giả đếm request". |
| N5 | 03:250 (cũng 00 mục 5.6) | NHỎ | "thoát 0 dù có đột biến sống". Nguồn chỉ nói "chỉ in `rc=…` từng dòng và thoát 0 dù có dòng rc=5 (nền đỏ)". rc=5 là nền đỏ, không phải đột biến sống (rc=3). | `git show f24c0e9:scripts/mutate.sh \| sed -n 15,18p`. | "đa số danh mục chỉ in `rc=…` từng dòng và **thoát 0 dù có dòng rc=5 (nền đỏ)** (`scripts/mutate.sh:16-18`); các dòng rc=3 (đột biến sống) cũng chỉ in ra, chưa kiểm xem mã thoát có khác 0 hay không". |
| N6 | 03:48 | NHỎ | "mỗi nhóm câu dẫn + mục con ≤ 1200 ký tự" bỏ sót ngoại lệ do chính mã ghi: một mục cấp đầu cùng nhóm con dài hơn trần vẫn nguyên một đoạn. | `rag.go:309` có nhãn `shortcut:`. `rag.go:195-197` là trần chung. | Thêm "(trừ một mục cấp đầu đã dài hơn trần, `rag.go:307-309`, nhãn `shortcut:`)". |
| N7 | 03:225 | NHỎ | "hai chỗ có mã nối", "ba quyết định chưa có". Bảng ở mục 3 có 7 hàng. Hai hàng còn lại là trần thời gian (có mã nối `app.go:579-580`, thiếu trần lượt đồng thời) và P8. Hàng "chữ nào được rời máy" có mã nối (2 chìa) và chỉ thiếu phần đồng ý. | đọc bảng 03:216-224. | "Trong 7 hàng: 4 hàng có mã nối trọn (cổng §19, tenant/quyền) hoặc một phần (trần thời gian, chữ rời máy). Ba chỗ **chưa có mã nối**: đồng ý của tenant, trần tiền, người ký. P8 phụ thuộc cây chưa commit." |
| N8 | 03:173 | NHỎ | "bị phá 133/170 đòn" không có dẫn. Nguồn nói 133/170 là số "người tấn công khai", còn test máy xác nhận 122. | `STATUS.md:153`: "người tấn công khai 133/170 đòn thành công; test máy xác nhận 122 đòn không tranh cãi bị chấm sai". | "Bộ chấm v1 bị đánh dấu BỊ PHÁ: người tấn công khai 133/170 đòn, test máy xác nhận 122 (`docs/STATUS.md:153`, `[số của repo, chưa chạy lại]`)". |
| N9 | 03:249, 03:255 (Phá b) | NHỎ | Phá (b) dùng "hook exit 1" làm đường fail-open, nhưng đường này nằm ở `runner.go:244-253` (exit khác 0 và khác 2 thì `DecisionNone`), không nằm trong `:210-217` (hết giờ). Dải 03 trích không bao gồm. | `git -C dew show 1cc4a08d:internal/hooks/runner.go \| sed -n 244,253p`: "Other non-zero exits are non-blocking errors … `DecisionNone`". Exit 2 mới là chặn. | Thêm `:244-253` vào 03:129, 249 và Phá (b). Ghi "exit 1 (không phải 2)". |
| N10 | 03:298 | NHỎ | `00:325` hiện là dòng "Đáp án EAIS:"; câu "không phải BM25" nằm ở `00:326`. | `sed -n 326p 00-DANH-MUC-HIEU-TU-GOC.md`. | Đổi `00:325` thành `00:326`. |
| N11 | 03:53 (cột bài hàng 7) | NHỎ | Hàng 7 là "số do code sinh" nhưng cột bài ghi L2.1 (Tool calling). Bài L1.2 "Con số do ai sinh" (04-ROADMAP-LAB:191) sát hơn. 01 §7 xếp ID 6.1 vào cấp L1. | `04-ROADMAP-LAB.md:191`; `01-LUONG-ROADMAP-EAIS.md` hàng L1, ID "1.3, 4.1, 6.1". | Cột bài hàng 7: "L1.2, L2.1". |
| N12 | 03:77 | NHỎ | "repo ghi model hiện hành trả 400 nếu gửi temperature" không có dẫn. | `CHO-QUYET-DINH.md:72`; `CHANGELOG.md:354` (cả hai ở f24c0e9). | Thêm "(`docs/CHO-QUYET-DINH.md:72`, `CHANGELOG.md:354`)". |
| N13 | 03:160, 03:308 | NHỎ | "dew không có trần bước… `[ĐO: grep … = 0]`" dựa vào grep ra 0. Tôi đã mở mã: `agent.go:1458-1505` có `StopWhen` gồm tràn ngữ cảnh và phát hiện lặp (`loop_detection.go:12-13`: cửa sổ 10, lặp 5). `loop.go:41` có `MAX_REPAIRS`, `:43` có `TIMEOUT`. Kết luận vẫn đúng: không có trần số bước. Ở 03:308 `loop_detection.go:12-13` thiếu đường dẫn (tệp nằm ở `internal/agent/`). | `git -C dew show 1cc4a08d:internal/agent/agent.go \| sed -n 1458,1505p`. | "dew không có trần số bước trong một lượt; lượt chỉ dừng vì tràn ngữ cảnh hoặc lặp 5 lần cùng tool call (`internal/agent/agent.go:1458-1505`, `loop_detection.go:12-13`); vòng ngoài có `MAX_REPAIRS`/`TIMEOUT` (`internal/loop/loop.go:41,43`)". Ở 03:308 ghi đường dẫn đầy đủ. |
| N14 | 03:158 (tiêu đề V3), 03:136 (V2b) | NHỎ | Tiêu đề V3 thiếu L3.2 (ID 5.5 → L3.2 theo 00; 03:224 và hàng 15 lại dùng L3.2). Tiêu đề V2b gồm 3.10 nhưng bài L7.1 (00: 3.10 → L7.1) không có trong danh sách bài. | `00-DANH-MUC-HIEU-TU-GOC.md`: 5.5 → L3.2, 3.10 → L7.1. | V3: "L0.2, L3.1, L3.2, L7.2, L7.3". V2b: thêm "L7.1 (3.10)". |
| N15 | 03:282 (#11) | NHỎ | "W → ∞ (bỏ trần giờ) … L = λ × W vượt mọi bể" lặp lại lối nói mà 03:191 đã rào. | đọc 03:191 so với 03:282. | "W → ∞ (bỏ trần giờ) **khi bên thứ ba treo**: L = λ × W không còn chặn trên…". |
| N16 | 03:170 | NHỎ | Cột "không đo được" ghi "mutate.sh trả rc 5 / 6". rc 6 là "đỏ sai chỗ", không phải không đo được. rc 5 là nền đỏ hoặc chưa có nền. | `mutate.sh:15`. | "`mutate.sh` trả rc 5 (nền đỏ / chưa có nền)". |
| N17 | 03:203, 03:219 | NHỎ | "đồng ý của tenant: 0 mã" suy từ một mẫu grep hẹp (`consent\|đồng ý`, ba loại tệp). Kết quả 2 dòng không liên quan. Kết luận không có là suy diễn, chưa mở pack/cấu hình. | `git grep -niE 'consent\|đồng ý' f24c0e9 -- '*.go' '*.yaml' '*.sql' ':!*_test.go'` ra `cases.yaml:471,1929`. | "grep `consent\|đồng ý` ra 2 dòng không liên quan; chưa thấy cờ đồng ý (cờ pack `hybrid_retrieval` bật gửi dữ liệu nhưng không ghi sự đồng ý) `[ĐO grep, chưa đọc cấu hình pack]`". |

## 3. Đã kiểm, không lỗi

- Dòng EAIS đúng, đã mở bằng `git show f24c0e9:<tệp> | cat -n | sed -n`:
  - `app.go`: 136-165, 579-580, 596-610, 621-622, 627-641, 644-646.
  - `ask.go`: 41, 318-321, 483, 510, 682, 754-782, 792, 832-841, 834.
  - `rag.go`: 195-197, 699-714, 787-788, 814-817, 818-820, 1083-1091.
  - `semantic.go`: 137, 193, 206-212, 51-52, 174, 179 (RRF k=60).
  - `chat.go`: 27, 39, 54-56, 65-67, 91-98, 128.
  - Các tệp khác: `caller.go:49`, `embed.go:51,60,95,115`, `decide.go:19-20`, `models.go:1-2`, `knowledge.go:306-327`, `numeric.go:128-151` (hàm hết ở 152), `pipeline.go:577-580,626-631,645-647`, `pgticket.go:363-369`, `command.go:182-185`, `pgstore.go:59-61`, `server.go:62,202-212,251-261,319-324`, `main.go:259`, `g7.go:37-45,239-251`, `baseline.go:24-32,69`, `mutate.sh:16-18`, `g7run/main.go:69-71` (`verdict` ở 150-168 CHẶN khi giả/khô/chưa đóng băng), `unit_test.go:207-218,293-294`, `CLAUDE.md:855,868-875`, `CHO:38,178`, `0003_kho_vet_ben.sql:58-72`.
- w-prov: `app.go:611` ghi 600 s; `server.go:65` ghi 660 s; `git status` báo `M` ở cả hai tệp; HEAD `f24c0e9`.
- dew@1cc4a08d: `runner.go:55-63,210-217`, `hooked_tool.go:70-72`, `loop.go:457-459`, `loop_detection.go:12-13` (ở `internal/agent/`).
- learning-with@19b49fe: 20 lần trích mindset (19 câu khác nhau) đúng dòng, đúng nhãn.
  - `qit/04:81,83` nằm dưới "Bất biến:" của video B, nhãn 📝.
  - `qit/14:26` là chữ trên slide của tệp 🎬.
  - `qit/04:106` và `qit/07:92` là 💡.
  - `lt/07:25` là 💬 "anh đi trước"; `lt/07:35` là 💡 (03:297 đúng). `git grep -w TD` rỗng.
  - 03 không có chỗ nào gán 📝, 🎬 hay 💡 thành "QIT nói". Không có chỗ nào gán "8 bước Goal-first", "5 năng lực" hay "4 ô Known/Unknown" cho QIT, LT hoặc TD. `grep` các cụm này ra 0 và tôi đã đọc các dòng mindset nên kết luận này có cơ sở.
- Số có lệnh đo:
  - 47 tệp `scripts/dot-bien*` (`ls-tree` đếm đúng 47); `ci.yml` có 0 dòng khớp `mutate|dot-bien`.
  - `NewDecider` chỉ gọi ở test.
  - 3 lần nới `allowed`; `71d0207`, `9720b78`, `0684a2f` đúng thứ tự, thêm 4 hàm dựng.
  - 409,6 MB = 100.000 × 1.024 × 4 B.
  - 660/30 = 22.
  - `answer`: `HistoryLimit = 30` (`flow.go:47`), hoà vốn ~23.090 token (`0003_model_pricing.sql:13`).
  - `scorerFrozen` chỉ dùng ở `g7run/main.go:300,527`, nên G7 luôn CHẶN đúng.
  - `TraceSaveFailed` chỉ được đọc ở `main.go:259`.
  - `usage_records` không có cột tiền; không migration nào thêm.
  - `Embed`/`Rerank` không đi qua `countUsage`; lớp viết lại và S8 cộng chung `usageAcc`.
- Tiêu đề V0–V4 so với 00 và 04-ROADMAP-LAB:
  - ID mục (0.1…6.6) và bài (L0.1…L7.3, cấp L8) khớp phần lớn với dòng "Bài:" của 00.
  - Bài L0.1…L7.3 đều tồn tại ở 04-ROADMAP-LAB.
  - Cấp L8 khớp 04-ROADMAP-LAB:466 và 01 §7.
  - Bảng 18 hàng, cột ID và bài: khớp 00/01 §7, trừ N11 và N14.
  - Hàng 14 (ID 5.6): "L0.2, cấp L7" khớp 01 §7 (L7 gồm 5.1–5.6). 00 không có dòng "Bài:" cho 5.6, nên "L0.2" là suy, không phải bản đồ trực tiếp.
- Tham chiếu chéo trong 03 tới 00: `00:93`, `00:148-153`, `00:160`, `00:496-497` còn đúng chỗ (trừ N10).
- 03:3 và 02:7 nhất quán ("đáp án gồm hai tệp"). README ghi 03 "chưa có vòng 3".
- Các phép phá ở mục 4 đều có nhãn `[CHƯA CHẠY]`, làm được bằng công cụ có sẵn và dự đoán đỏ/lọt hợp lý theo mã: phá (a) Lỗ 1 qua `Bound` + `Fidelity`, phá (b) Lỗ 1 vì `numberBacked` quét mọi đoạn, Lỗ 2(a) vì `mutate.sh:16-18`, Lỗ 2(b) vì `runner.go:55-63`/`:244-253`.
- Phiếu không lộ đáp án: 03 là tệp đáp án, hướng dẫn mở sau khi tự đoán (03:3), khớp 02:7.

## 4. Không kiểm được

- Số 80/1.000 của nguồn ngoài (03:70, 273) và spec MCP (03:131): không mở web.
- Phép phá dew (Lỗ 2 b, c) cần chạy dew với một model thật; tôi không chạy.
- `TestBound` thiếu ca "id hợp lệ + chữ lạc đề" (03:238, 311): chưa đọc thân test, 03 tự ghi như vậy.
- `routeStep.ts`, `so1`, và phần `answer` ngoài hai điểm tôi đã kiểm (30 tin, hoà vốn) lấy từ D1/D2b/D4: chưa đối chiếu.
- Các tham chiếu `D#§n` và "theo ghi chú F14" (bot thật chạy từ cây chưa commit, D-RAG-09 đã chạy cho tenant thật): `notes/eais/...` thuộc thư mục cấm, không mở. Đã đọc `01-LUONG-ROADMAP-EAIS.md:150` (A6), nhưng 01 cũng chỉ trích F14 gián tiếp.
- Kiến thức nền (tokenizer, softmax, Little, McNemar, 0,99⁵): chỉ kiểm tính nhất quán nội bộ, không kiểm nguồn ngoài.
- Một lệnh `git grep -n 'EAIS_RAG_MIN_SCORE' f24c0e9 -- . ':!*.go'` của tôi có khớp `.env.example:38`. Đó là tệp mẫu, dòng in ra có giá trị rỗng, và tôi không mở thêm tệp `.env*` nào. Ghi lại để minh bạch.
- Tôi chỉ đọc mã, tài liệu và module cache `fantasy@v0.45.1` (đọc `agent.go`); không chạy, không gọi mạng, không sửa tệp.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/03-BAN-CHAT-TU-LOI-RA-NGOAI.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/01-LUONG-ROADMAP-EAIS.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/bao-cao-agent/D2b-ban-chat-ve-tinh-tri-thuc-quyet-dinh.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
