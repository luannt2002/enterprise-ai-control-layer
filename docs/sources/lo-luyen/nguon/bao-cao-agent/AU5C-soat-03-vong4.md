KET-LUAN: KHONG-DAT
Độ phủ: đọc lại 313/313 dòng của 03 ở bản hiện tại. Mở lại 16 dẫn nguồn mới hoặc đã đổi bằng `git show f24c0e9:…` hoặc `git -C dew show 1cc4a08d:…`: `CHO-QUYET-DINH.md:72,178`, `CHANGELOG.md:354`, `ROADMAP-RAG.md:648-656,666`, `STATUS.md:153`, `rag.go:307-309,821-858`, `runner.go:233-253`, `agent.go:1458-1505`, `loop_detection.go:11-39`, `loop.go:41,43`, `mutate.sh:15-18` và `n20-pipeline-soat.sh`. Kiểm 19/19 mục C-A, C-B, N1–N17. Kiểm tiêu đề V2b, V3 so với 00 (dòng "Bài:" của 3.10 và 5.5) và 04-ROADMAP-LAB (L3.2, L7.1 có thật). Kết quả: 17 mục sửa đúng ý hoàn toàn; N9 và N13 sửa đúng ý nhưng câu chữ mới có lỗi nhỏ về sự thật (NEW-1, NEW-2). Lượt sửa sinh ra 2 lỗi CHẶN nhỏ (NEW-1, NEW-2), 3 lỗi NHỎ. Mỗi lỗi chỉ cần sửa một cụm từ. Sau khi sửa 2 cụm này thì tôi coi là ĐẠT.

## 1. Từng mục đã sửa chưa

| mục | trạng thái | bằng chứng |
|---|---|---|
| C-A (03:151) | ĐÚNG | Nay ghi "thứ tự do D2b xếp từ ba phát hiện riêng của repo `[SUY RA]`, repo không đo thứ tự". |
| C-B (03:57, 141) | ĐÚNG | `semantic.go:206` có `gate < sem.MinScore`. `app.go:212-213` chỉ gán `MinScore` khi biến môi trường khác rỗng. `rag.go:861-862` cho thấy `MinScore = 0` thì đi qua luật chủ đề (`:821-858`: dòng 854 là `Silence`, 858 là `return`) rồi mới gọi `hybrid`. `CHO-QUYET-DINH.md:178` ghi ngưỡng "chưa chọn". Sửa đúng. |
| N1 (03:152-153) | ĐÚNG | `:666` ra "B1 22 → 19 … 22 → 15". Dải `648-656` đủ. Dòng 656 ghi 14 % cho B2, dòng 650 ghi B2 24/30 với 33 lời gọi. |
| N2 (03:8, 307) | ĐÚNG | Số "khoảng 58 dải / 152 lần trích" khớp phép đếm của tôi. |
| N3 (03:309) | ĐÚNG | C-1 chỉ mở 3 chỗ ở mục 6 #10. |
| N4 (03:266) | ĐÚNG | "cả bốn vai". |
| N5 (03:250) | ĐÚNG | Dòng `rc=3 … cũng chỉ in ra` có cơ sở: `scripts/dot-bien/n20-pipeline-soat.sh:13` là `m() { …; echo "rc=$?"; }`, không có đếm, không `exit` khác 0. |
| N6 (03:48) | ĐÚNG | `rag.go:307` và `:309` (nhãn `shortcut:`) khớp. |
| N7 (03:226) | ĐÚNG | "bảng 7 hàng": §19 và tenant/quyền có mã nối trọn; trần thời gian và chữ rời máy có mã nối một phần; ba chỗ chưa có mã nối. |
| N8 (03:173) | ĐÚNG | `STATUS.md:153` đúng như trích (khai 133/170, máy xác nhận 122). |
| N9 (03:129, 249, 255) | ĐÚNG ý, nhưng có lỗi mới ở câu chữ | Xem NEW-2. |
| N10 (03:298) | ĐÚNG | `00:326`. |
| N11 (03:53) | ĐÚNG | "L1.2, L2.1". |
| N12 (03:79) | ĐÚNG | `CHO-QUYET-DINH.md:72` và `CHANGELOG.md:354` đều ghi nguyên văn "trả lỗi 400 với mọi temperature khác mặc định". |
| N13 (03:160, 308) | ĐÚNG ý, nhưng có lỗi mới ở câu chữ | Xem NEW-1. |
| N14 (03:136, 158) | ĐÚNG | V3: `L3.2` có (00: 5.5 → L3.2). V2b: `L7.1 (3.10)` có (00: 3.10 → L7.1). Các bài L0.2, L3.1, L5.1–L5.3, L6.1–L6.3, L7.2, L7.3 khớp 00. L3.2 và L7.1 có ở 04-ROADMAP-LAB:296 và :429. Mục 3.0–3.10 và 4.1–4.5 không còn bài nào thiếu trong tiêu đề V2b. |
| N15 (03:282) | ĐÚNG | "Khi bên thứ ba treo, …". |
| N16 (03:170) | ĐÚNG | "rc 5 (nền đỏ / chưa có nền)" khớp `mutate.sh:15`. |
| N17 (03:203, 219) | ĐÚNG | Có hedge `[ĐO grep, chưa đọc cấu hình pack]`. |

## 2. Lỗi mới do lượt sửa

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| NEW-1 | 03:160 | CHẶN (nhỏ, một cụm) | "lặp 5 lần cùng lời gọi tool" sai ngưỡng và sai đơn vị. Cụm này do chính báo cáo vòng trước của tôi gợi ý, tôi không đọc đủ hàm. | `internal/agent/loop_detection.go:11-39`: cửa sổ 10 bước gần nhất, điều kiện `counts[sig] > maxRepeats` với `maxRepeats = 5`, tức từ lần thứ 6. `sig` là băm của cặp lời gọi **và kết quả** trong một bước. Không đủ 10 bước thì không xét. | "…hoặc khi trong 10 bước gần nhất có một cặp (lời gọi tool + kết quả) lặp quá 5 lần, tức từ lần thứ 6 (`internal/agent/agent.go:1458-1505`, `loop_detection.go:12-39`)". |
| NEW-2 | 03:129 và 03:255 | CHẶN (nhỏ, một cụm) | "hook thoát mã khác 0 và khác 2 thì cũng `DecisionNone`" và "chỉ mã 2 mới chặn" thiếu mã 49. Mã 49 là `HaltExitCode`, trả `DecisionDeny` và `Halt: true` (dừng cả lượt). Phép phá (b) vẫn đúng với `exit 1`. | `internal/hooks/runner.go:233-243` (`case HaltExitCode`, chú thích "Exit code 49 = halt the whole turn"). `:244-253` là `default`. | 03:129: "hook thoát mã khác 0, 2 và 49 thì `DecisionNone` (`:244-253`; mã 2 chặn lời gọi `:223-232`, mã 49 dừng cả lượt `:233-243`)". 03:255: thay "chỉ mã 2 mới chặn" bằng "chỉ mã 2 hoặc 49 mới chặn". |
| NEW-3 | 03:308 | NHỎ | "chỉ kiểm 6 chỗ" liệt kê 5 dải và không có `runner.go:244-253`, dù 03:129, 249, 255 đã dùng dải này. | đọc 03:308 so với 03:129. | "chỉ kiểm 7 chỗ (`runner.go:55-63,210-217,244-253`, `hooked_tool.go:70-72`, `loop.go:41,43,457-459`, `internal/agent/loop_detection.go:12-39`, `agent.go:1458-1505`)". |
| NEW-4 | 03:224 so với 03:312 | NHỎ | 03:224 khẳng định `/v1/evidence` (w-prov) không giữ luật "không vết không giao", nhưng 03:312 ghi chưa đọc `/v1/evidence`. Tôi đã tự mở w-prov: `cmd/eais/server.go:287-322` chỉ `s.log.Info("lấy đoạn tài liệu", …)` rồi trả JSON, không lưu vết. Khẳng định đúng, chỉ thiếu dẫn nguồn và mâu thuẫn với 312. | `cat -n w-prov/cmd/eais/server.go \| sed -n 287,322p`. | 03:224: "…`/v1/evidence` (w-prov `server.go:287-322`: chỉ ghi log, không lưu vết; đã kiểm ở soát vòng 3)". 03:312: bỏ `/v1/evidence` khỏi danh sách "chưa đọc". |
| NEW-5 | 03:8 so với 03:307 | NHỎ | 03:8 vẫn ghi in đậm "Chưa qua soát độc lập", trong khi 03:307 đã nhắc soát vòng 3. | đọc hai dòng. | 03:8: "Đã qua 2 vòng soát KHONG-DAT và đang chờ vòng 3." |

## 3. Đã kiểm lại, không lỗi

- C-B nay đúng cả ở 03:57, 03:141 và 03:144. Khi `MinScore = 0`, hybrid vẫn chạy nhưng sau luật chủ đề (`rag.go:861-862`). Khẳng định "đặt `MinScore > 0` thì bỏ luật chủ đề" đúng (`:818-820`).
- Số liệu mới đều có cơ sở:
  - B4 25/30 với 10 lời gọi (`ROADMAP-RAG.md:652`).
  - 28,6 % = 2/7.
  - 133/170 và 122 (`STATUS.md:153`).
- Tiêu đề V0–V4: ID mục và bài nay khớp 00 và 04-ROADMAP-LAB. V0, V1, V2a, V4 không đổi so với vòng trước và vẫn khớp.
- Không có chỗ nào gán 📝, 🎬, 💡 thành "QIT nói". Không có chỗ nào gán các khung "8 bước Goal-first", "5 năng lực", "4 ô Known/Unknown" cho QIT, LT hoặc TD.
- Chưa phát hiện phép phá nào bị thay đổi theo hướng không còn đỏ hoặc lọt.

## 4. Không kiểm được

- Số 80/1.000 và spec MCP (nguồn ngoài, không mở web).
- Phép phá dew (b), (c) cần chạy dew với model thật; tôi không chạy.
- Thân `TestBound`; phần `answer`, `so1`, `routeStep.ts` ngoài hai điểm đã kiểm ở vòng trước.
- `AU5C-soat-03-vong3.md` (03:307 trích) là báo cáo của chính vòng trước; chỉ xác nhận tệp tồn tại, không xem là bằng chứng độc lập.
- Ghi chú F14 (thư mục `notes/` nằm ngoài phạm vi được mở).
- Tôi chỉ chạy lệnh đọc (`git show`, `cat`, `sed`, `grep`, `ls`); không sửa tệp, không gọi mạng, không mở `.env*` hay `holdout*`.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/03-BAN-CHAT-TU-LOI-RA-NGOAI.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
