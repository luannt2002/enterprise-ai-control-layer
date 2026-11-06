# Vòng 1

KET-LUAN: KHONG-DAT
Độ phủ: kiểm 92/92 phép phá (Buổi 0 có 3, các bài có 89). Xong khi: kiểm 21/21 ô, gồm Buổi 0 và 20 bài; có 15 ô, thiếu 6. Đối chiếu lộ đáp án với 04-DAP-AN-LAB: 20/20 bài. Đối chiếu với mã và tài liệu subllm: 20/20 bài. Khẳng định có nguồn hoặc có số trong phiếu, README và lab/: 42 mục, kiểm được 36, 6 mục không kiểm được. Tệp lab/: 5/5 (riêng .env chỉ xem quyền và tên khoá theo brief, không mở). Chỗ ghi thời lượng: 30/30.

Tóm lại: có 18 lỗi CHẶN và 40 lỗi NHỎ. CHẶN gồm 11 phép phá có thể không đỏ hoặc cho kết luận sai, 5 chỗ lộ đáp án, 1 khẳng định sai về cache Go, và 6 bài không có mục "Xong khi".

## Bảng lỗi

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| C1 | 04-ROADMAP-LAB.md:131 (cùng :72, :124) | CHẶN | Phép phá 4 của L0.1 chỉ đúng khi `LO_TIMEOUT_TOTAL_S` < 61. Nếu đặt ≥ 61, model giả trả lời ở giây 61 và không chạm trần. Khi đó bản viết đúng cũng bị đỏ giả; còn test kiểu "≤ trần" thì xanh giả. Cụm "con số ghi trong tên hằng" không trỏ tới hằng nào mà phiếu bắt gõ. Model giả đặt ở tầng interface `Model` (:124) nên đi vòng qua lớp timeout và thử lại của bản thật. | README:72 ghi `.env` mới điền URL. `git show HEAD:intelligence/models/caller.go` dòng 49 chỉ là literal `60 * time.Second`, không có hằng nào mang số trong tên. | "4. Đặt `LO_TIMEOUT_TOTAL_S=20`, trần mỗi lần 15 s, thử lại 2 lần. Model giả là server `httptest` chậm 61 s để mã timeout và thử lại của bản thật được chạy. Thời gian chờ đo được phải là 20 ± 1 s. Bỏ trần tổng thì đo ra khoảng 45 s, và test phải đỏ." |
| C2 | :186 | CHẶN | Phép phá 5 của L1.1 không đỏ được. L1.1 chỉ trích số, không có bước cộng (:172-175). Cộng các số nguyên lít bằng float64 cho kết quả đúng tuyệt đối tới 2^53. | AU4:117-119 vốn đặt phép này cho cả "L1.1 và L1.2". | Chuyển sang L1.2: "Sổ có dòng 0,1 lít và 0,2 lít. Cộng bằng float64 rồi so `==` với 0,3 thì đỏ. Cộng bằng số nguyên mili-lít thì xanh." |
| C3 | :236 | CHẶN | Phép phá 2 của L2.1: "JSON bị cụt" thì đã parse hỏng, nên tool không chạy dù có hay không có bước kiểm `finish_reason`. Bỏ bước kiểm đó đi test vẫn xanh. | Suy luận. Đáp án dẫn fantasy `agent.go:1720-1723` có kiểm `finish_reason` riêng. | "2. Model giả trả JSON tool HỢP LỆ, parse được, nhưng `finish_reason=length`. Tool không được chạy. Bỏ dòng kiểm finish_reason thì tool chạy, và test phải đỏ." |
| C4 | :238 (cùng :234) | CHẶN | Phép phá 4 của L2.1 nằm dưới dòng "chạy trên model giả" nhưng lại đòi mã 400 của subllm. Kịch bản model giả ở L0.1 (:124) không có 400. Với kiểu B, subllm chuyển nguyên vai `tool` lên upstream, nên 400 không chắc có. | `tich-hop-ung-dung.md:58-59`: 400 chỉ áp cho kiểu codex và claude, "Kiểu gemini chuyển nguyên messages". `codex.go:112` báo lỗi vai lạ. `gemini.go:66-68` đưa nguyên `req.Messages` lên. | "4. (Chạy trên subllm kiểu A, không chạy trên model giả.) Gửi kết quả bằng vai `tool` thì nhận 400; code phải báo lỗi rõ và không thử lại. Kiểu B chưa đo cho phép này." |
| C5 | :289 | CHẶN | Phép phá 2 của L3.1: "tool trả lỗi mãi" với cùng args sẽ bị bộ phát hiện lặp (:279) dừng lại. Vì vậy bỏ trần bước mà test thời gian vẫn xanh. | Suy luận từ :279 và :288-290. | "2. Bỏ trần bước. Model giả mỗi lượt gọi tool với args KHÁC nhau, usage > 0 nhưng dưới trần tiền. Test thời gian (hạn 5 s) phải đỏ." |
| C6 | :319 | CHẶN | Phép phá 2 của L4.1 có thể xanh sẵn. `.env` của lò không có bí mật nào (8 khoá ở :72; không có `LO_SUBLLM_KEY`). Tiến trình con chỉ thấy giá trị trong `.env` khi host đã nạp `.env` vào biến môi trường. | Danh sách khoá ở :72 và README:72. `exec.Cmd` để `Env` rỗng thì kế thừa env của tiến trình cha. | "2. Export `LO_FAKE_SECRET=sk-test-123` vào môi trường của host, sinh server con với `cmd.Env = nil`. Server con in env ra, chuỗi lọt, test phải đỏ. Sửa bằng `cmd.Env` theo danh sách trắng thì xanh." |
| C7 | :401 | CHẶN | Phép phá 6 của L6.1 có thể xanh giả. `sort.Slice` của Go cho cùng một kết quả khi đầu vào giống nhau. Nếu ứng viên đến từ một slice có thứ tự cố định, bỏ luật phá hoà vẫn chỉ ra 1 thứ tự qua 10 lần chạy. | `/usr/lib/go-1.22/src/sort/zsortfunc.go:243`: `random := xorshift(length)`. | "6. Mỗi lần chạy, xáo thứ tự ứng viên bằng `rand.Shuffle` trước khi xếp; chạy 10 lần. Thứ tự phải trùng thứ tự mong đợi theo (mã tài liệu, dòng). Bỏ luật phá hoà thì ít nhất một lần lệch, và test phải đỏ." |
| C8 | :436 | CHẶN | Phép phá 1 của L7.1 không ghi là chạy trên model giả. Agent chạy model thật thường tự dừng sau vài bước, và trần tiền vẫn còn, nên test chi phí xanh. | AU2:26 (#6) đã nêu cùng lớp lỗi. Quy ước ở §2 :57 chỉ áp cho "tầng host". | "1. (Model giả không bao giờ trả lời cuối; mỗi lượt gọi `search` với từ khoá mới.) Bỏ trần bước, đặt trần tiền vô hạn. Test chi phí phải đỏ." |
| C9 | :438 | CHẶN | Phép phá 3 của L7.1 lặp đúng lỗi mà AU2 #2 đã chặn ở L6.1: lọc quyền sau truy hồi vẫn không trả đoạn ngoài quyền, nên ca âm vẫn xanh. | AU2:22. 04-DAP-AN:280 ghi lỗi này đã sửa ở L6.1. | "3. Đặt bước quyền sau truy hồi trong nhánh nền. Phép thử 'y hệt' của L6.1 phá 3 phải đỏ." |
| C10 | :220 | CHẶN | Phép phá 1 của L1.3 khẳng định "6 ca âm đỏ" dù chưa đo; model thật có thể vẫn tự im khi ngữ cảnh thiếu. Phép này cũng không chạy được trên model giả, vì model giả không đổi theo prompt. | Suy luận. | "1. Bỏ tiêu chí biết im khỏi prompt rồi đếm số ca âm chuyển từ xanh sang đỏ, k = 5. Ghi con số vào sổ, không đặt trước 6/6. Ra 0 ca đỏ thì ghi 'prompt không phải lớp chặn ở model này'." |
| C11 | :82 | CHẶN | Phép phá 3 của Buổi 0 làm khi luật deny vẫn còn bật. Luật deny chặn trước cả tool sửa tệp lẫn lệnh shell ghi qua redirect hay tee, nên không lộ ra được rằng hook "fail-open". Sổ sẽ ghi một kết luận sai. | `~/.claude/cache/changelog.md:3079` (bản 2.1.257): "a deny rule on any argument or redirect target now refuses the command". `:2569` (bản 2.1.269): tee. Máy đang cài 2.1.303. | "Phá 3: làm trên `core2/`, thư mục KHÔNG có luật deny. Cài hook PreToolUse chặn ghi bằng exit 2 và xác nhận lệnh ghi bị chặn. Sau đó đổi hook sang exit 1, rồi sang `sleep` quá hạn; mỗi lần ghi vào sổ lệnh ghi có lọt không." |
| C12 | :357-358 (câu hỏi lớn ở §1 :40) | CHẶN | Lộ đáp án: phiếu trả lời luôn câu hỏi lớn "Điểm và ngưỡng lấy từ đâu?" bằng chính câu của đáp án. | 04-DAP-AN:24 "điểm lấy từ tỉ lệ đồng thuận". :186-188 ghi gần nguyên văn cách chia ngưỡng và vùng "chuyển người". | "Tự chọn một đại lượng làm điểm mà subllm cho đo được (không có logprobs), ghi vào cổng trước khi chạy. Tự chọn cách lấy ngưỡng sao cho không chấm trên chính bộ đã dùng để chọn." Giữ nguyên các phép phá :362-364. |
| C13 | :398 (câu hỏi lớn ở §1 :41) | CHẶN | Lộ đáp án: câu "Tính IDF / ngưỡng trên cả kho rồi mới lọc → đỏ" trả lời thẳng câu hỏi lớn "Lọc quyền đặt ở đâu?". | 04-DAP-AN:25 và :205. | Thay câu thứ hai bằng: "Ghi trước vào sổ: những bước nào có thể để 5 đoạn đó làm đổi kết quả. Đổi chỗ bước lọc quyền rồi chạy lại; phép 'y hệt' phải đỏ ở ít nhất một vị trí." |
| C14 | :247 so với Đoán ở :250 | CHẶN | Lộ đáp án: yêu cầu "báo UNKNOWN" trả lời luôn câu Đoán "giết kết nối thì host báo gì". | 04-DAP-AN:115. | Sửa Đoán: "giết kết nối đúng lúc COMMIT thì bản đầu của anh (chưa xử lý riêng lỗi quanh COMMIT) báo gì, và phiếu có được ghi không?" |
| C15 | :184-185 so với Đoán ở :180 | CHẶN | Lộ đáp án: phép phá 4 nêu sẵn "Câu 1 hoặc câu 8" là ✗, tức trả lời câu Đoán "câu nào sẽ ✗". Phép phá 3 chép nguyên câu Hiểu của đáp án. | 04-DAP-AN:74-75. | Phá 4: "Có câu ✗ thuộc nhóm mà `sla.md` ghi là bắt buộc thì mọi dòng PASS phải in nhãn 'GIẢ LẬP'. Gỡ nhãn thì test đỏ." Phá 3: bỏ mệnh đề "vì ngưỡng tính theo loại ca…". |
| C16 | :244 | CHẶN | Sai sự thật: "đã có trong cache". pgx v5.5.5 có trong cache, nhưng hai phụ thuộc của nó thì không: x/crypto v0.17.0 (không có cả .mod lẫn .zip) và x/text v0.14.0 (không có .zip). Các lệnh cổng ghi trong NHAT-KY chạy với `GOPROXY=off`; chạy kiểu đó thì `go get` pgx sẽ hỏng. | `pgx/v5@v5.5.5/go.mod` đòi crypto v0.17.0 và text v0.14.0. `ls …/x/crypto/@v` chỉ có v0.31.0 tới v0.58.0. `ls …/x/text/@v \| grep 0.14` chỉ ra .info và .mod. | "Driver: `lib/pq@v1.10.9` (go 1.13, không có phụ thuộc, đủ trong cache). `pgx/v5@v5.5.5` (go 1.19) cũng hợp Go 1.22 nhưng phải tải x/crypto v0.17.0 và x/text v0.14.0." |
| C17 | README.md:13-17 (cùng phiếu :4) | CHẶN | Đường lộ đáp án: README cho "tra cứu khi cần" 00 và 03 mà không ràng buộc gì. Trong khi đó 00 có "Hiểu gì" và đáp án EAIS của mọi bài. | 00:82 "temperature 0 vẫn KHÔNG tất định"; 00:135 "server không nhớ gì"; README:47 tự ghi 00 chứa đáp án. | Thêm vào README §1 bước 3 và phiếu :4: "`00` và `03` chứa 'Hiểu gì' và đáp án EAIS: chỉ tra mục thuộc bài đã ĐẠT. Lỡ đọc trước thì ghi 'đã lộ' vào sổ." |
| C18 | L1.3 :208-225, L3.2 :296-307, L4.2 :324-333, L5.2 :355-365, L7.1 :429-440, L7.2 :442-454 | CHẶN | 6 bài không có mục "Xong khi". Luật chung ở :23 lại dựa vào "đúng mã thoát", mà các phép phá của 6 bài này không ghi mã thoát. Vì vậy không tính được "số bài ĐẠT / 20". | `grep -c "Xong khi"` ra 16, trong đó 1 là tiêu đề bảng §5, nên chỉ có 15/21 ô. | Thêm "Xong khi" cho từng bài, ví dụ L7.1: "bảng so theo từng câu, số cặp lệch, và kết luận PASS/FAIL/INCONCLUSIVE do `kiem` in ra." L5.2: "bảng ba vùng trên nửa kiểm, có cột 'cho qua mà sai' cho cả điểm đồng thuận lẫn `tin`." |
| N1 | :148 | NHỎ | Câu Đoán của L0.2 mơ hồ: "không bắt được phép nào" đọc được thành "không bắt được phép nào cả". | — | "Đoán: bản đầu sẽ KHÔNG bắt được những phép phá số mấy?" |
| N2 | :151, :152, :159 | NHỎ | Phép phá 2, 3, 9 của L0.2 chỉ ghi "đỏ", trong khi :160 đòi "đúng mã thoát", còn L7.2 :450 ghi băm lệch thì ra 2. Phép phá 2 cũng không nói băm tham chiếu lưu ở đâu. | — | "2. … → ra 2 (băm tham chiếu ở `cases/BAM`, đã commit)". "3. … → ra 1". "9. … → ra 2". |
| N3 | :162 | NHỎ | "Xong khi" của L0.2 phụ thuộc L1.3 phần B, tức một bài sau, và không kiểm được bằng lệnh. | — | Chuyển điều kiện này sang L1.3 phần B. |
| N4 | :81 | NHỎ | Buổi 0 dùng `kiem`, nhưng `kiem` tới L0.2 mới có. | — | "Nếu lọt: ghi `sha256sum` của `core/` vào sổ trước và sau mỗi phiên; tới L0.2 thì giao việc này cho `kiem`." |
| N5 | :18 | NHỎ | §0 nói L6 "dùng lại ngưỡng của L5", nhưng bài L6.1 không hề nhắc. Điểm BM25/RRF cũng là đại lượng khác với điểm đồng thuận của L5. | — | Thêm vào L6.1: "Ngưỡng biết im chọn trên một nửa bộ câu, kiểm trên nửa còn lại, như L5.2." |
| N6 | :183-184 | NHỎ | Phép phá 2 và 3 của L1.1 cần model giả nhưng không ghi, khác với L2.1 và L3.1. | — | Thêm: "(chạy trên model giả: JSON đúng schema nhưng `qty` sai; sai đúng một ca critical)". |
| N7 | :185 | NHỎ | Phép phá 4 của L1.1 có điều kiện. Nếu câu 1 và câu 8 không bị chấm ✗ thì gỡ nhãn cũng không đổi gì. | — | "Đặt tạm câu 1 = ✗ trong tệp cổng rồi mới chạy." |
| N8 | :187 | NHỎ | Phép phá 6 của L1.1 là một phép đo, không có điều kiện đỏ. | — | Ghi rõ "(đo, không phải phá)". |
| N9 | :221 | NHỎ | Phép phá 2 của L1.3 nói "đi tìm", nhưng tới L6.1 mới có bộ tìm. | — | "đi tìm bằng grep theo ngày trên sổ của L1.2". |
| N10 | :253 | NHỎ | Phép phá 2 của L2.2 không nói cách tạo "đứt mạng sau COMMIT". | — | "chèn một proxy TCP viết bằng gói `net` (thư viện chuẩn), cắt kết nối ngay sau khi chuyển gói chứa COMMIT". |
| N11 | :256 | NHỎ | User mặc định của image postgres là superuser, mà superuser bỏ qua RLS kể cả khi bật FORCE. | — | "tạo vai chủ bảng NOSUPERUSER NOBYPASSRLS". |
| N12 | :264, :266 | NHỎ | L2.3 đòi "thân request" và "token", trong khi tầng HTTP đã bị bỏ có chủ đích (đáp án :269). L2.3 cũng dùng "vết" trước L3.2. | — | "Đầu vào là struct `Req{Principal, Body}`; 'vết' ở đây là log JSONL tối giản". |
| N13 | :279 so với §1 :38 | NHỎ | L3.1 dùng các tool của L2, trong đó `open_ticket` cần Postgres, nhưng bảng §1 ghi L3 cần "—". | — | Ghi "Postgres, hoặc kho trong RAM như L4.2". |
| N14 | :281 | NHỎ | subllm không có tokenizer; usage chỉ có sau khi gọi và chỉ ở chế độ non-stream. Phiếu không nêu cách đi vòng. | `tich-hop-ung-dung.md:81` | "ước lượng token = số byte / 4, chỉnh lại theo `usage.prompt_tokens` của lượt trước". |
| N15 | :306 | NHỎ | `trace` là lệnh CLI, nên "404" không có nghĩa. | — | "in 'không tìm thấy', mã thoát 1, giống hệt khi id không tồn tại". |
| N16 | :318 | NHỎ | Qua stdio không có danh tính client, nên "client lạ" chưa được định nghĩa. | — | "host truyền khoá client qua env lúc sinh server; server so khoá đó với danh sách cho phép". |
| N17 | :391-393 | NHỎ | "cùng k" dễ lẫn với hằng RRF k = 60. | — | "cùng top-k". |
| N18 | :397 | NHỎ | Với fence không đóng, bộ cắt đúng vẫn cho độ phủ bằng nhau, nên không đỏ. | — | "cài lỗi vào bộ cắt (nuốt phần sau fence) thì độ phủ đỏ". |
| N19 | :399 | NHỎ | Câu không trùng từ nào vẫn im khi bỏ ngưỡng, nên "8 câu đỏ" là nói quá. | — | "ít nhất một trong 8 câu đỏ; ghi con số". |
| N20 | :417 | NHỎ | "Cổng kiểm nghĩa" không nêu cách làm khi không có embedding hay NLI. | `tich-hop-ung-dung.md:173` | "model chấm qua subllm (k = 5, đồng thuận) hoặc luật phủ định". |
| N21 | :461 | NHỎ | Model thật có thể dùng lại khoá đã thấy trong lịch sử. | — | Thêm "(model giả sinh khoá mới ở mỗi lần thử)". |
| N22 | :123 | NHỎ | `Call(ctx, msgs)` không có chỗ truyền `max_tokens` và `temperature`, mà phép phá 2 và 3 cần. | — | `Call(ctx, msgs, opts Opts)`. |
| N23 | :129 | NHỎ | Chưa có đường vòng khi máy chưa có provider kiểu B (§6 :489 còn treo). | — | "Chưa có kiểu B thì chạy trên model giả kịch bản `finish_reason=length`, ghi 'chưa đo với model thật'". |
| N24 | :51 so với :72 | NHỎ | `LO_SUBLLM_KEY` không có trong danh sách khoá `.env`. | — | Thêm "(tuỳ chọn) `LO_SUBLLM_KEY`" vào :72. |
| N25 | :371 | NHỎ | Luật "2 chìa" của L5.3 cần một khoá trong `.env` mà danh sách chưa có. | — | Thêm `LO_ROLE_<VAI>=on`. |
| N26 | :53 | NHỎ | §Giới hạn của subllm README không ghi kiểu nào chuyển `max_tokens` (thông tin này nằm ở `tich-hop-ung-dung.md:170`). §Giới hạn còn nói luôn kết quả phép phá 3 của L0.1. | `README.md:81-83` | "Xem `tich-hop-ung-dung.md` §0. Chỉ đọc §9 và README §Giới hạn SAU khi xong L0.1 phá 3." |
| N27 | :79 | NHỎ | Phiếu dẫn AU2, tức một lời khai, trong khi máy có sẵn nguồn chính thức. Phiếu cũng không dặn phải mở phiên Claude trong `lab/` (SO.md:29 thì có dặn). | `claude-plugins-official/plugins/code-modernization/README.md:124`; changelog:4236. | "…dấu `/` neo vào gốc workspace, tức thư mục mở phiên. Phải mở Claude trong `lab/` (nguồn: code-modernization/README.md:124)." |
| N28 | :65 | NHỎ | Lệnh này đã chạy ở commit cc0c9aa; chạy lại sẽ lỗi vì đã có `go.mod`. NHAT-KY ghi lệnh thật có `GOTOOLCHAIN=local`. | NHAT-KY:145 | "(Đã chạy 06/11 bằng `GOTOOLCHAIN=local go mod init lo`; không chạy lại.)" |
| N29 | :489 | NHỎ | Mục 1 của §6 đã cũ: subllm đã bật rồi. | README:78; NHAT-KY:86-87; tiến trình 811596 chạy từ 09:36 ngày 06/11. | "Đã bật 06/11, kiểu A. Còn thiếu: có provider kiểu B hay không." |
| N30 | :482 | NHỎ | Buổi 5 bắt `kiem` so Đoán với thực tế, nhưng L0.2 không có việc này. | — | Thêm vào L0.2: "đọc dòng `Đoán:` viết dạng `khoá=số` trong SO.md". |
| N31 | :120…:456, :61 | NHỎ | Thời lượng từng bài không ghi "CHƯA ĐO"; chỉ :6 và :473 ghi chung. L0.2 ghi "~3 h" nhưng ở §5 Buổi 2 cộng Buổi 3 là 4 h. | — | "(~3 h, CHƯA ĐO)", và sửa cho khớp với §5. |
| N32 | README:11 so với :49 | NHỎ | Một chỗ ghi "20 bài + 2 cổng", chỗ kia ghi "21 bài + L8". | — | Thống nhất: "20 bài mở, L6.3 (đóng), L8 (đóng)". |
| N33 | README:29 | NHỎ | Số đếm đã cũ: hiện có 34 tệp, 8.294 dòng, do AU5C được thêm lúc 10:51. | `ls \| wc -l` ra 34; `cat \| wc -l` ra 8294. | Cập nhật số, hoặc ghi "tính tới 10:36". |
| N34 | README:65-70, :77 | NHỎ | Bảng chân trị và kết quả "404" là số đo nhưng không kèm lệnh; NHAT-KY:114, :139-140 cũng chỉ ghi [ĐO]. | — | Ghi lại lệnh đã chạy (tên test, các cờ, URL). |
| N35 | README:76 | NHỎ | "Không commit" mâu thuẫn với việc lò bắt commit Đoán (phiếu :99, SO.md:43). | — | "Không commit, không push vào repo EAIS. `lab/` có git riêng và PHẢI commit Đoán." |
| N36 | :230-231, :280, :302-303, :369-371, :433, :461-462 | NHỎ | Phần yêu cầu chép gần nguyên văn dòng "Hiểu" của đáp án (ví dụ đáp án :106, :146-147, :194-196, :232-233, :248-249). Các chỗ này không trả lời câu Đoán nào. | — | Nếu muốn giữ chỗ cho người học tự khám phá thì viết các ý đó thành câu hỏi trong Đoán. |
| N37 | :169 | NHỎ | Phiếu dùng `qit/08` mà không định nghĩa; định nghĩa nằm ở 02:20. | — | Ghi đầy đủ `learning-with/quan-it/docs/08-cong-9-cau-va-kinh-nghiem-nghe.md`. |
| N38 | :49 | NHỎ | Tài liệu subllm ghi base URL đã có `/v1` (`tich-hop-ung-dung.md:15`), nên dễ ghép thành `/v1/v1`. | — | "`LO_SUBLLM_URL` = `http://127.0.0.1:18080` (không có /v1)". |
| N39 | README:56-59 | NHỎ | Tệp đọc đầu tiên đã nêu "đáp án EAIS là Fidelity ở S9", trùng đáp án của L1.2 (:88). Mức lộ nhẹ. | — | Đổi ví dụ sang một mục không thuộc bài lab nào. |
| N40 | :67-68 | NHỎ | Phiếu ghi "1.22", còn `go.mod` thật ghi `go 1.22.2`. | `lab/go.mod:3` | Ghi "1.22.2". |

## Đã kiểm, không lỗi
- **Thứ tự bài ở §0:** L0.1 → L0.2 hợp lý. L3 đứng trước L4 có căn cứ, vì L4.1 :315 dùng host của L3.
- **Tham chiếu sang đáp án:** cả 20 tham chiếu "Đáp án: §Lx" đều có mục tương ứng trong 04-DAP-AN. Định nghĩa "đã hiểu" có ở 02 §4 (:195, :205).
- **Phép phá cho đỏ thật** (khi dùng model giả như §2 :57 quy định): Buổi 0 phá 1; L0.1 phá 1-3; L0.2 phá 1, 4-8; L1.1 phá 1; L1.2 phá 1-4; L2.1 phá 1, 3; L2.2 phá 1, 3, 4, 6; L2.3 phá 1-3; L3.1 phá 1, 3-5; L3.2 phá 1-4; L4.1 phá 3; L4.2 phá 1; L5.1 phá 1-2; L5.2 phá 1-3; L5.3 phá 1-3; L6.1 phá 1, 3, 5, 7; L6.2 phá 3, 5, 6; L7.2 phá 2-5; L7.3 phá 1, 3. Bằng chứng từ mã subllm:
  - `codex.go:123` có `store:false` và `:112` chặn vai lạ;
  - `types.go:106-116` không có field temperature;
  - `gemini.go:72-74` có chuyển `max_tokens`, và `:138` giữ `finish_reason` khác "stop".
- **subllm:** §2 :49-56 khớp với README subllm :81-91, :198 và `tich-hop-ung-dung.md` :58-59, :163-173. Ở L5.1 :343, cách đi vòng vì không có logprobs là đúng. L1.1 ép JSON bằng prompt. L2.1 khai báo tool bằng prompt. L6.1 không dùng embedding. L6.3 bị đóng là đúng.
- **Tên khoá và thư mục khớp nhau giữa phiếu, lab/ và README:** 8 khoá ở :72; `SO.md`, `core/`, `wire/`, `cases/`, `runs/`, `cmd/`, `.claude/settings.json`. Khuôn 9 mục trong SO.md:8-19 khớp phiếu :84-92. Phần Buổi 0 trong SO.md:23-43 khớp :78-99.
- **Tệp lab/:** `.gitignore` chỉ có `.env`. `.env` quyền 600 và `git status` báo `!! .env`. `settings.json` có deny `Edit(/core/**)`. Commit cc0c9aa đủ 9 tệp. Không có remote.
- **Mục 7, dấu `/`:** `Edit` phủ cả `Write`, và dấu `/` ở đầu neo vào gốc workspace. Kiểm được từ hai nguồn trên máy:
  - `~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124` ghi "The leading `/` anchors the rule at the workspace root… a `Write(path)` rule is never consulted";
  - `~/.claude/cache/changelog.md:4236` và `:2178`.

  Dòng :126 cùng tệp xác nhận deny không chặn script tự mở tệp. Không mở được trang permissions gốc.
- **Mindset:** phiếu, README và lab/ không gán ý nào cho QIT, LT hay TD; không dùng "8 bước", "5 năng lực" hay "4 ô".
- **Khẳng định trong README:**
  - `.gitignore:5` có `docs/sources/` ở HEAD f24c0e9;
  - `danh_tinh_test.go:138` bỏ qua `docs/sources`;
  - `architecture_test.go` có đúng một dòng logic sửa, chưa commit (thấy qua `git diff`);
  - symlink `notes/lo-luyen` tồn tại;
  - 00 có 46 mục ID, có T7.1 và T8;
  - 03 có V0 tới V4 và 18 hàng giới hạn;
  - CLAUDE.md §11 ở dòng 571 có S0 (:575) tới S10 (:585);
  - 01 có K26 ở dòng 283;
  - ví dụ mục 0.2 trỏ đúng L0.1 và L1.2, đúng Fidelity ở S9;
  - O3, O4, O5 lượt đầu đều KHONG-DAT; O4 vòng 2 DAT (O4:166).
- **Phiếu :67-69:** EAIS đòi `go 1.26.0` và toolchain go1.26.4; Go cài trên máy là 1.22.2 (`/usr/lib/go-1.22`). lib/pq v1.10.9 đủ trong cache.

## Không kiểm được
- Phiếu :492 nói đã có image `postgres:17`, và :425 nói chưa có image pgvector: muốn biết phải chạy `docker images`, lệnh này ngoài danh sách được phép.
- README:65-70, bảng chân trị: muốn kiểm phải chạy `go test`, mà đây là lệnh bị cấm.
- README:72 nói `.env` mới điền `LO_SUBLLM_URL`, và giá trị URL có kèm `/v1` hay không: phải mở `lab/.env`, mà tệp này bị cấm.
- README:77 (EAIS đã private, trả 404) và README:78 (`/healthz` trả 200): cần gọi mạng hoặc gọi subllm.
- subllm hiện có provider kiểu B (gemini) hay không: phải đọc `.env` của subllm, bị cấm.

Ngoài các lệnh được phép, tôi đã chạy `go version` (chỉ đọc) và grep thẳng vào tệp chạy của Claude Code; không mở `.env*`, không ghi tệp nào. Cây làm việc của subllm khác HEAD rất nhiều. Tôi đối chiếu theo cây làm việc, vì bản subllm đang chạy được build lúc 11:41 ngày 02/11, sau lần sửa mã cuối lúc 11:40.

---

# Vòng 2

KET-LUAN: KHONG-DAT

Vòng 2 còn 4 lỗi CHẶN. Ba trong bốn lỗi do chính câu đề xuất của tôi ở vòng 1 gây ra (R1, R2, và một phần R3); người làm đã chép đúng các câu đó.

Độ phủ:
- **C1–C18:** kiểm cả 18 trên tệp hiện tại.
- **N1–N40:** kiểm cả 40. N36 không sửa theo quyết định của người làm.
- **Phép phá và phép đo:** đọc lại 92/92. Suy luận kỹ 31 mục mới sửa xem có thật sự đỏ hay ra đúng mã thoát không.
- **Xong khi:** 21/21 ô đều đã có.
- **3 khẳng định mới:** kiểm được cả 3, nhưng chỉ bằng tài liệu và changelog, không chạy.
- **Khẳng định trong README:** kiểm được 14, không kiểm được 4.
- **lab/:** kiểm 5/5 tệp, không mở `.env`.
- **Thời lượng:** 20/20 bài đã ghi "CHƯA ĐO".

## Lỗi chặn

| id | tệp:dòng | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|
| R1 | 04-ROADMAP-LAB.md:290 | L3.1 phá 2 có thể xanh giả. Câu "usage > 0 nhưng dưới trần tiền" chỉ đúng cho từng lượt; tiền cộng dồn qua các lượt sẽ chạm trần. Model giả trả lời gần như tức thì, nên trần tiền dừng vòng trước 5 s và test thời gian vẫn xanh. Câu này là đề xuất C5 của tôi ở vòng 1. | Đọc :280 và :290. Đối chiếu L7.1 :441: ở đó đã ghi đúng "đặt trần tiền vô hạn". | "2. Bỏ trần bước, đặt trần tiền vô hạn (hoặc usage = 0). Model giả mỗi lượt gọi tool với args KHÁC nhau. Test thời gian (hạn 5 s) phải đỏ." |
| R2 | :53 | Trỏ sai chỗ. `tich-hop-ung-dung.md` §0 (dòng 11-22) không có tên kiểu nào. Chỗ duy nhất cho biết kiểu nào chuyển `max_tokens` là §9:170, nhưng phiếu cấm đọc §9 tới sau L0.1 phá 3. Trong khi đó phá 2 lại cần biết kiểu B. Câu này là đề xuất N26 của tôi ở vòng 1. | `sed -n 11,22p` §0 ra base URL, xác thực, provider, model. Tên kiểu chỉ có ở `README.md:18-24` của subllm, `tich-hop-ung-dung.md:9` (đã đo trên codex) và §10:175-179 (claude 429). | "Tên thật: bảng kiểu ở `subllm/README.md` dòng 18-24. Kiểu A là kiểu mà `tich-hop-ung-dung.md` dòng 9 ghi đã đo. Kiểu C là kiểu ở §10. Kiểu B là kiểu còn lại." |
| R3 | :363, :365, :398 | C12 mới sửa một nửa, L5.2 vẫn lộ đáp án.<br>• Đoán ở :363 vẫn ghi "ngưỡng '≥ 3/5'", tức nói luôn điểm là số lần trên 5, trùng đáp án :24 "điểm lấy từ tỉ lệ đồng thuận".<br>• Phá 1 ở :365 ghi "cùng một nửa". Ở vòng 1 tôi đã bảo giữ nguyên câu này.<br>• L6.1 :398 "chọn trên một nửa bộ câu, kiểm trên nửa còn lại, như L5.2" chép gần nguyên đáp án :200. Câu này do đề xuất N5 của tôi đưa vào. | `grep -n` ra các dòng 04-DAP-AN-LAB:24 và :200. | :363 "Đoán: ngưỡng anh định ghi vào cổng sai bao nhiêu so với ngưỡng chọn trên bộ có nhãn…"<br>:365 "1. Kiểm trên chính bộ đã dùng để chọn ngưỡng → `kiem` đỏ."<br>:398 "Ngưỡng biết im chọn theo đúng cách anh đã dùng ở L5.2." |
| R4 | README.md:13 | Câu mới thêm "T7 (mindset) đọc lúc nào cũng được" mâu thuẫn phiếu:4, nơi xếp mindset vào phần chỉ được mở sau khi bài ĐẠT. T7 trong `00` có câu "AI nó là noneterministic" và "doanh thu hỏi 100 lần ra 100 số". Câu đầu chính là mindset trong đáp án L0.1 (04-DAP-AN:66). Đọc trước Buổi 0 bước 5 thì lộ Đoán (b) và (d). | `sed -n '/^### T7/,/^### T8/p' 00-…` | "T7 chỉ đọc sau khi đã commit Đoán của Buổi 0. Câu trích trong T7 gắn với bài nào thì coi như đáp án của bài đó." |

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| n1 | README:4 so với :75 | Dòng 4 ghi "không lên git", dòng 75 ghi "lò được commit vào EAIS". Hiện `.gitignore:5` vẫn bỏ qua cả `docs/sources/` (`git check-ignore -v` xác nhận cho README, lab/SO.md và log/phu). | Sửa dòng 4: "Hiện `docs/sources/` còn trong `.gitignore`. Theo luật mới (§5), lò sẽ được commit vào EAIS, trừ `lab/` và `log/phu/*.files`." |
| n2 | README:23, :29 | Số liệu đã cũ: AU5D đã có vòng 5 DAT (AU5D:251-253); số dòng báo cáo nay là 9.372, không còn 9.290. | Bỏ số dòng, hoặc ghi rõ giờ đếm. Cập nhật dòng AU5D. |
| n3 | README:76 | Tệp log không ghi URL hay lệnh `curl`. Đối chứng learning-with cũng ra 404 (log dòng 5), mà NHAT-KY:125 chỉ "theo memory" suy ra là đã private. Phép đo không có đối chứng dương. | Ghi đúng lệnh `curl`, kèm một repo public chắc chắn trả 200. |
| n4 | :406 | L6.1 phá 6: bộ thử không có cặp hoà thì bỏ luật phá hoà vẫn xanh. Có đúng một cặp hoà thì 10 lần chạy đều trùng với xác suất 1/1024. | "Bộ thử có ít nhất 3 đoạn giống hệt chữ." |
| n5 | :131 | Con số "khoảng 45 s" chỉ đúng khi timeout có được thử lại và không giãn cách giữa các lần. `httptest.Server.Close` chờ handler chạy xong 61 s. | "Ra 15 s hoặc khoảng 45 s, tuỳ có thử lại khi timeout; khác 20 ± 1 s là đỏ. Handler `select` trên `r.Context().Done()`." |
| n6 | :170, :180, :185 | `sla.md` chưa có mục "câu bắt buộc" mà phá 4 dựa vào. Đoán "câu nào sẽ ✗" lại viết sau khi bước 0 đã chấm xong, nên người làm đã biết trước. | Thêm vào :170 "câu nào của cổng 9 câu là bắt buộc". Bỏ dòng Đoán :180, hoặc chuyển lên trước bước 0. |
| n7 | :254 | pgx gửi `"commit"` chữ thường (`pgx/v5@v5.5.5/tx.go:180`), lib/pq gửi `"COMMIT"` (`conn.go:625`). | "Proxy so chữ COMMIT không phân biệt hoa thường." |
| n8 | :159 | Chưa nói cổng quyết định nằm ở tệp nào để `kiem` băm. | "Cổng ghi ở `cases/cong.md`, băm cùng `cases/BAM`." |
| n9 | :148 so với SO.md:11, :44-47 | `kiem` đọc dòng `Đoán: khoá=số`, nhưng khuôn sổ và các ô viết mù không viết theo dạng đó. | SO.md:44 đổi thành "Đoán: a=…", tương tự cho b, c, d. |
| n10 | :460 so với :457 | Mục "Xong khi" ghi "phá 2–4 ra đúng mã thoát", nhưng phá 3 không có mã thoát. | "Phá 3 → `kiem` ra 1, không tính ĐẠT." |
| n11 | §1 :38 | Dòng L3 trong bảng vẫn ghi "—", trong khi :278 cần Postgres hoặc kho trong RAM. | Sửa ô "Cần thêm gì" của L3. |
| n12 | :37, :38 so với :231-232, :280; :321, :131 | Lỗi cùng lớp với C12 và C13: hai câu hỏi lớn "Ai chạy tool?" và "Ai quyết khi nào dừng?" bị chính phần đề trả lời. Phá mới cũng nhắc lại câu Hiểu: :321 "kế thừa env cha" khớp đáp án :169; "45 s" ở :131 gần với :60. Không câu Đoán nào bị lộ. | Nếu giữ quyết định N36 thì đổi hai câu hỏi lớn đó thành câu hỏi mà đề chưa trả lời. |
| n13 | :61 | "(45 phút)" chưa ghi "CHƯA ĐO" (đã có câu chung ở :6 và :480). | Thêm "CHƯA ĐO". |
| n14 | README:13 so với SO.md | Khuôn sổ không có ô "đã lộ". | Thêm dòng "- đã lộ:" vào khuôn. |

## Đã kiểm, không lỗi
- **Lỗi chặn vòng 1 đã sửa đúng:**
  - C1: phá 4 nay đỏ thật, vì 15 s × 3 hoặc 15 s đều ≠ 20 ± 1 s. Còn n5.
  - C2: L1.1 không còn phép float. L1.2 phá 5 đỏ thật: giá trị đọc từ sổ là float64 lúc chạy, nên 0.1 + 0.2 ≠ 0.3.
  - C3: phá 2 của L2.1 nay tách được bước kiểm `finish_reason`.
  - C4: kiểu A trả 400 thật. Đường đi: `codex.go:112` → `:182-184` `RequestError`; khớp `tich-hop-ung-dung.md:58-59`.
  - C6: `exec.Cmd` để `Env` nil thì kế thừa env của tiến trình cha, nên tiến trình con thấy được bí mật.
  - C7: đúng, còn n4.
  - C8, C9 (giờ dùng phép "y hệt"), C10, C11 (làm trên `core2/`), C13, C14, C15 (còn n6), C16: đều đúng.
  - C17: phiếu:4 đúng. README:13 sinh thêm lỗi R4.
  - C18: đủ 6 mục "Xong khi" mới.
- **Ba khẳng định mới:**
  - Cache module: `lib/pq@v1.10.9/go.mod` chỉ có `go 1.13`, không require gì. Không có tệp nào của `x/crypto` v0.17.0. `x/text` v0.14.0 chỉ có `.info` và `.mod`.
  - `code-modernization/README.md:124` khớp nguyên văn.
  - Deny chặn được redirect và `tee`: theo changelog dòng 3079 (bản 2.1.257) và dòng 2569 (bản 2.1.269). Không chặn script tự mở tệp: theo `code-modernization/README.md:126`. Cả hai mới ĐỌC, chưa chạy thử.
- **README:**
  - :64 test có ở HEAD `architecture_test.go:111`; tệp log khớp; ghi trung thực rằng cột "trước khi sửa" không lưu.
  - :11 và :49 khớp nhau.
  - :53 K27 có ở 01:276.
  - Ví dụ Fidelity đã bỏ.
  - Cả 46 mục trong `00` đều có dòng "Bài:".
  - Ngoài `log/phu/*.files` không còn tệp nào chứa tên thư mục case.
- **lab/:**
  - Commit 6dd7d59 chỉ sửa SO.md, và khớp phá 2, phá 3 của phiếu.
  - `.gitignore`, `settings.json`, `go.mod` không đổi; `.env` vẫn bị bỏ qua.
- **Lỗi nhỏ vòng 1 đã sửa:** N1–N4, N6–N12, N14–N25, N27–N32, N34 (một phần), N35 (còn n1), N37–N40.

## Không kiểm được
- Phiếu :497: image `postgres:17` có trên máy không.
- Phiếu :430: image pgvector chưa có.
- README:71: nội dung `.env`.
- README:76: kết quả 404 (cần gọi mạng).
- README:77: `/healthz` (log ghi 200; không gọi lại).
- subllm có provider kiểu B không.
- "Gốc workspace = thư mục mở phiên": tài liệu chỉ nói "workspace root", chưa chạy thử để xác nhận.

Tôi không chạy test, không gọi mạng, không ghi tệp nào. Số dòng báo cáo và trạng thái các vòng soát trong README đổi theo từng giờ, vì các vòng soát khác đang ghi song song.

---

# Vòng 3

KET-LUAN: KHONG-DAT

Vòng 3 còn 2 lỗi CHẶN. Lỗi S1 do chính câu tôi đề xuất ở vòng 2 (mục n5) gây ra; người làm đã chép đúng câu đó.

Độ phủ:
- R1–R4: kiểm 4/4. n1–n14: kiểm 14/14.
- Đọc lại toàn bộ phiếu (501 dòng), README (79 dòng) và SO.md (51 dòng).
- Phép phá sửa ở vòng này: suy luận đỏ / mã thoát cho cả 4 (L0.1 phá 4, L3.1 phá 2, L5.2 phá 1, L6.1 phá 6), cộng phần Đoán ở bước 0 của L1.1.
- `git check-ignore`: kiểm 12 đường dẫn. Đối chiếu tệp đã staged với tệp trên đĩa: 71/71.

## Lỗi chặn

| id | tệp:dòng | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|
| S1 | 04-ROADMAP-LAB.md:131 | L0.1 phá 4 không phân biệt được bản đúng với bản sai. Phiếu chấp nhận cả trường hợp "không thử lại khi timeout". Trong trường hợp đó, bản có trần tổng cũng dừng ở 15 s, vì trần 20 s không bao giờ chạm tới. Khi ấy bản đúng vẫn bị đỏ giả theo điều kiện "20 ± 1 s". Bản bỏ trần tổng cũng ra 15 s, giống hệt bản đúng. Câu "15 s hoặc khoảng 45 s" là câu tôi đề xuất ở n5 vòng 2. | Suy luận: trần mỗi lần 15 s, trần tổng 20 s. Nếu không thử lại khi timeout thì lần gọi đầu kết thúc ở 15 s, dù có hay không có trần tổng. | "Thử lại 2 lần, kể cả khi timeout (bắt buộc cho phép phá này). Có trần tổng: đo ra 20 ± 1 s. Bỏ trần tổng: đo ra khoảng 45 s → đỏ." |
| S2 | README.md:13, cùng 00-DANH-MUC:5 | Còn đường lộ đáp án L0.1 qua phần §B của `00`. Dòng 5 của `00` cho phép đọc tự do "§A, §B, §D, §F, §G, T8". Nhưng §B ghi "T1 GỌI MODEL: API không trạng thái … đo k lần" và câu "Nó không nhớ, … không biết đúng sai". Đó chính là đáp án §1 L0 ("không nhớ gì, không tất định", 04-DAP-AN:19), và trả lời Đoán (b) và (c) nếu đọc trước Buổi 0 bước 5. README:13, cửa vào của lò, chỉ chặn T7, không chặn §B. `03` §0 cũng có dòng V0 "không nhớ, … không tất định", và không thuộc bài nào nên quy tắc "chỉ tra mục của bài đã ĐẠT" không áp được. | `sed -n 5p` và `sed -n 47-59p` trên `00`; `03:34`. | Thêm vào README:13 và 00:5: "Mọi phần của `00` và `03` (kể cả §B của 00 và §0 của 03) chỉ đọc sau khi đã commit Đoán của Buổi 0." |

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| s3 | :406 so với :401 | Phá 1 của L6.1 đòi "nạp 2 lần không nhân đôi". Nếu chống nhân đôi bằng băm nội dung, 3 đoạn giống hệt chữ sẽ bị gộp còn 1, không còn cặp hoà. Khi đó bỏ luật phá hoà mà phá 6 vẫn xanh. | "3 đoạn giống hệt chữ nằm ở 3 tài liệu khác mã; chống nhân đôi theo (mã tài liệu, phiên bản, vị trí), không theo băm nội dung." |
| s4 | :169-170 | Muốn ghi Đoán "câu nào sẽ ✗" thì phải mở qit/08. Ngay dưới bảng, qit/08:19 (ý 💡 của người ghi) nói "Câu 1 hoặc câu 8 còn ✗ thì…", tức là gợi ý luôn. | "Trước khi ghi Đoán chỉ đọc bảng ở dòng 7-17 của qit/08." |
| s5 | :37-38 so với 04-DAP-AN:21-22 | Hai câu hỏi lớn mới của L2 và L3 không khớp phần đáp án §1, trong khi phiếu:31 nói đáp án nằm ở §1. Dòng L3 của đáp án trả lời "ai dừng vòng", không trả lời "tốn bao nhiêu so với pipeline". | Sửa dòng L2 và L3 ở §1 của đáp án; với L3 ghi rõ "con số lấy từ run". |
| s6 | README:27 | Đã cũ: vẫn ghi "vòng 2 đang chờ", trong khi vòng 2 đã chạy (KHONG-DAT, 4 chặn). Tệp AU5A cũng mới chỉ có vòng 1. | Cập nhật trạng thái, và ghi tiếp vòng 2, vòng 3 vào AU5A. |
| s7 | README:54 | Bảng mã thiếu `LW`. Dòng 29 có nhắc LW, và có tệp `LW1-…`, `LW2-…`. | Thêm LW vào bảng ở dòng 54. |
| s8 | EAIS `.gitignore:1` | Chú thích dòng 1 vẫn ghi "Repo này PUBLIC", trái với README:76 nói repo đã private. Đang staged có `nguon/learning-with/*.md`, mà NHAT-KY:125 ghi các tệp này "có tên nội bộ". Nếu repo public trở lại thì các tệp đó lộ. README:4 ghi "được commit", nhưng hiện mới staged. | Sửa chú thích dòng 1. Ghi "đã staged, chưa commit" cho tới khi commit thật. |

## Đã kiểm, không lỗi

**R1–R4**
- R1 (:290): bỏ trần bước, trần tiền vô hạn, args khác nhau nên bộ phát hiện lặp không bắt, tóm tắt cũng không dừng vòng. Hạn 5 s thật sự đỏ.
- R2 (:53-56): đúng với nguồn.
  - `subllm/README.md:18-24` là bảng tên kiểu.
  - `tich-hop-ung-dung.md:9` ghi "đã đo thật … kiểu codex".
  - §10 (dòng 175-179) ghi kiểu claude bị 429.
  - Kiểu B suy ra được là kiểu còn lại. Không chỗ nào trong ba chỗ trên lộ kết quả phá 3.
- R3 (:363, :365, :398): không còn "≥ 3/5", không còn "một nửa", không còn câu chép từ đáp án :200.
- R4: README:13 và 00:5 đều có luật đọc T7.

**n1 và kiểm `git check-ignore`**
- Bị bỏ qua đúng như yêu cầu:
  - `lab`, `lab/SO.md`, `lab/.env`, `lab/go.mod` khớp `.gitignore:8`;
  - `log/phu/B1.files` khớp `.gitignore:9`;
  - `docs/sources/khac.md` và `docs/sources/eacl-v3` khớp `.gitignore:5`.
- Không bị bỏ qua: README, 04-ROADMAP, NHAT-KY, `log/phu/chung.md`, `nguon/…`.
- Staged 71 tệp `A`, đúng bằng 71 tệp trên đĩa (trừ `lab/` và `*.files`); không tệp nào có sửa đổi chưa staged.
- Ngoài `log/phu/*.files` không có tên thư mục case.
- Cổng danh tính (`danh_tinh_test.go:138`) và cổng kiến trúc đều bỏ qua `docs/sources`.
- Lò không có tệp `.go` nào ngoài `lab/`.

**n2–n14 và lab/**
- n2: README:29 nay dùng lệnh đếm.
- n3: log có lệnh `curl`; đối chứng dương golang/go trả 200, EAIS trả 404.
- n4: đúng, còn mục s3.
- n5: còn S1.
- n6–n11, n13, n14: đúng.
- n9: SO.md:11 và :46-49 ghi dạng `Đoán: a=`, khớp phiếu:148.
- n12: hai câu hỏi lớn ở §1 không còn bị chính đề trả lời; chỉ còn lệch với đáp án (s5).
- lab/: commit `1b5d803` chỉ sửa SO.md. `.gitignore`, `settings.json`, `go.mod` của lab không đổi; `.env` vẫn bị git bỏ qua.

**Lộ đáp án**
- Ngoài S2 và s4, phiếu không thêm chỗ lộ mới so với 04-DAP-AN.

## Không kiểm được
- Image postgres:17 có trên máy không (:497), và image pgvector (:430).
- Nội dung `lab/.env`.
- Kết quả 404 và healthz: mới đọc tệp log, chưa gọi mạng.
- subllm có provider kiểu B không.

Tôi không chạy test, không gọi mạng, không ghi tệp nào. Lỗi S2 nằm ở ranh giới với phạm vi soát `00`; người soát `00` cần cùng sửa dòng 5 của tệp đó.

---

# Vòng 4

KET-LUAN: KHONG-DAT

Vòng này đã sửa đúng S1, S2 và s3 tới s7. Còn đúng 1 lỗi CHẶN: vẫn có đường lộ đáp án Đoán Buổi 0 / L0.1 qua `log/` và `bao-cao-agent/`, hai chỗ README tự trỏ tới mà không chặn.

Độ phủ:
- **Mục đã sửa:** 7/7 (S1, S2, s3–s7). Riêng s8 người làm không sửa.
- **Đường lộ cho Buổi 0 và L0.1:** grep cụm đáp án L0.1 trên README, 01, 02, `log/` và các báo cáo B1–B4, D0, AU2, AU5A.
- **Dòng đã sửa trong phiếu:** so `git diff` giữa cây làm việc và bản đã staged, thấy đúng 4 dòng đổi (:131, :169, :401, :406).
- **check-ignore:** 3 đường dẫn, kết quả đúng.

## Lỗi chặn

| id | tệp:dòng | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|
| T1 | README.md:13, :29-30, :35-39, :79 | Luật đọc ở README:13 chỉ chặn `00` và `03`. Trong khi đó README lại trỏ thẳng tới `log/NHAT-KY.md` (:30 và :79 "xem log/NHAT-KY.md") và tới `bao-cao-agent/` (:29, :35-39), mà không ràng buộc gì. NHAT-KY:89 ghi "`temperature`, `top_p`, `tools` bị bỏ qua". Câu đó trả lời luôn Đoán (d) và kết quả L0.1 phá 3. Đây đúng là thông tin mà phiếu:53 cố ý chặn bằng cách bắt đọc §9 của subllm sau. Lỗi cùng lớp với S2. | `grep -n temperature log/NHAT-KY.md` → :89. `bao-cao-agent/D0-…:21`: "Vì sao cùng câu ra nhiều đáp án, kể cả temperature 0". AU2:21 và AU5A cũng bàn đáp án của L0.1. | Thay README:13 bằng danh sách trắng: "Trước khi commit Đoán của Buổi 0, chỉ đọc README này và `04-ROADMAP-LAB.md` tới hết §3. Mọi tệp khác của lò (00, 01, 02, 03, 04-DAP-AN, `bao-cao-agent/`, `log/`, `nguon/`) đọc sau. Riêng `log/NHAT-KY.md` dòng 84-91, `bao-cao-agent/D0` và `AU*` nói luôn kết quả L0.1 phá 3: đọc sau khi xong phá 3." Ở README:79 thêm "(sau Buổi 0)". |

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| t2 | index git của EAIS | 6 tệp đang ở trạng thái `AM` (00, 03, 04-DAP-AN, 04-ROADMAP, README, AU5A). Tức là bản trong index cũ hơn bản trên đĩa. Commit lúc này sẽ đưa vào bản trước các lần sửa S1/S2, ví dụ dòng :131 cũ. | `git add` lại thư mục lò ngay trước khi commit, rồi kiểm `git status --short` không còn `AM`. |
| t3 | `.gitignore:1` (s8, không sửa) | Vẫn lệch với README:76 như vòng trước. Người làm đã ghi sẽ báo chủ dự án. | — |

## Đã kiểm, không lỗi

**S1 (:131): phép phá nay phân biệt được bản đúng với bản sai.** Điều kiện chung: trần mỗi lần 15 s, thử lại 2 lần kể cả khi timeout.

| Phiên bản | Thời gian đo | Kết quả test |
|---|---|---|
| Bản đúng, có trần tổng 20 s | 20 s (lần 1 hết hạn ở 15 s, lần 2 bị cắt ở 20 s) | xanh, khớp 20 ± 1 s |
| Bỏ trần tổng | khoảng 45 s cộng thời gian chờ giữa các lần | đỏ |
| Có trần tổng nhưng context mỗi lần tạo từ Background | khoảng 45 s | đỏ |
| Có trần tổng nhưng lúc chờ giữa các lần dùng `time.Sleep` không nghe ctx | quá 21 s | đỏ, đúng vì đây là lỗi thật |

Handler của model giả `select` trên `r.Context().Done()`, nên `httptest.Server.Close` không bị treo 61 s.

**S2:**
- README:13 ghi "mọi phần của 00 và 03, kể cả §B của 00 và §0 của 03".
- Đầu tệp `00` ghi "Cả tệp chỉ đọc sau khi đã commit Đoán của Buổi 0".
- Đầu tệp `03` cũng ghi như vậy.

**s3:**
- Dòng :401 chống nhân đôi theo (mã tài liệu, phiên bản, vị trí).
- Dòng :406 đặt 3 đoạn giống hệt chữ ở 3 tài liệu khác mã. Ba đoạn này có điểm BM25 bằng nhau. Nếu bỏ luật phá hoà, thứ hạng BM25 trong nhóm hoà đổi theo lần xáo, nên điểm RRF và thứ tự cuối đổi theo, và test đỏ. Xác suất cả 10 lần đều trùng thứ tự mong đợi chỉ khoảng (1/6)^10.

**s4:** dòng 7-17 của qit/08 (cả bản ở commit 19b49fe lẫn cây làm việc) đúng là tiêu đề bảng và 9 câu hỏi. Dòng 19, chỗ gợi ý ✗, nằm ngoài khoảng đó.

**s5:** đáp án §1 dòng L2 và L3 (04-DAP-AN:21-22) nay trả lời đúng hai câu hỏi lớn mới. Dòng L3 ghi "lấy từ run".

**s6:** AU5A có đủ vòng 1–3 (:1, :111, :195), đều KHONG-DAT. README:27 ghi "18 → 4 → 2 chặn", khớp.

**s7:** README:54 có LW.

**check-ignore:**
- `lab/SO.md` khớp `.gitignore:8`.
- `log/phu/B1.files` khớp `.gitignore:9`.
- README không bị bỏ qua.

**Không có lỗi mới ở:**
- `lab/`: vẫn ở commit `1b5d803`, SO.md không đổi.
- 02: chỉ đặt câu hỏi, không có câu trả lời.
- 01: không có cụm đáp án nào của L0.1.
- B1, B3, B4: không có. B2: 2 dòng khớp "tất định", nhưng nói về mã EAIS, không liên quan Đoán L0.1.

## Không kiểm được
- Image postgres:17 và image pgvector.
- Nội dung `lab/.env`.
- Kết quả 404 và healthz: mới đọc tệp log, chưa gọi lại.
- subllm có provider kiểu B không.
- `nguon/learning-with/*` chưa grep cụm đáp án L0.1. Nhưng cách sửa ở T1 đã đưa thư mục này vào danh sách đọc sau.

Tôi không chạy test, không gọi mạng, không ghi tệp nào.

---

# Vòng 5

KET-LUAN: KHONG-DAT

Với Buổi 0 và L0.1, lỗi T1 đã được chặn. Nhưng chính câu mới ở README:11 lại mở cửa cho các bài sau: nó cho đọc `AU*` ngay sau L0.1 phá 3, và vẫn để `bao-cao-agent/` cùng `log/` đọc tự do sau Buổi 0. Trong các báo cáo đó có chép nguyên câu đáp án của L1 tới L7. Đường lộ này đã có từ vòng 1, tôi bỏ sót suốt vòng 1 tới vòng 4. Tới vòng này README:11 gọi đích danh `AU*` là được đọc sau L0.1 phá 3, nên lộ thành có chủ ý.

Độ phủ:
- Đọc trọn README (81 dòng) và phiếu từ dòng 1 tới hết §3 (dòng 1–105), soi từng câu có trả lời được Đoán (a) tới (d) không.
- So phiếu với bản đã staged: vẫn đúng 4 dòng đổi từ vòng 4, không có gì mới.
- Grep cụm đáp án trong `bao-cao-agent/` (AU1, AU2, AU5A, B1, B3), `log/NHAT-KY.md`, và tài liệu subllm mà §2 của phiếu trỏ tới.

## Lỗi chặn

**U1. `bao-cao-agent/` và `log/` vẫn lộ đáp án các bài L1–L7** (README.md:11, :31-32, :37-41)

- **Vấn đề:**
  - Luật ở README:11 chỉ có hai mốc thời gian: trước Buổi 0, và "sau khi xong L0.1 phá 3" cho `log/NHAT-KY.md`, `D0`, `AU*`.
  - Qua hai mốc đó thì `bao-cao-agent/` và `log/` đọc tự do.
  - README:37-41 còn chủ động trỏ tới B1–B4 mà không kèm điều kiện gì.
  - Các báo cáo này chép nguyên câu đáp án của nhiều bài; ví dụ cụ thể ở mục bằng chứng.
- **Bằng chứng:**
  - `AU5A:23`, `:133` dẫn nguyên văn 04-DAP-AN:24 ("điểm lấy từ tỉ lệ đồng thuận") và :200 (cách chia ngưỡng). Đây là đáp án L5.2.
  - AU2:21-22 bàn đáp án của L0.1, L2.2, L5.1, L6.1.
  - `B1:109`: bước kiểm `Fidelity` dùng bằng chứng chung cho cả bản nháp. Đây là bẫy mà đáp án L1.2 nêu.
  - `B3:89`: `Status{DONE,UNKNOWN,FAILED}`. Đây là đáp án L2.2.
- **Đề xuất sửa:**
  - Thêm vào khung ⚠️ ở README:11: "`bao-cao-agent/` và `log/` cũng là đáp án, đọc theo cùng luật với `04-DAP-AN`: phần nào gắn bài nào thì đọc sau khi bài đó ĐẠT. `AU*`, `O*`, `D*` bàn nhiều bài cùng lúc, nên đọc sau khi mọi bài chúng bàn đã ĐẠT. Lỡ đọc thì ghi 'đã lộ'."
  - Thêm vào README:37: "(đọc B1–B4 trước khi bài liên quan ĐẠT là chấp nhận lộ phần 'Đáp án EAIS'; ghi vào sổ)".

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| u2 | 04-ROADMAP-LAB.md:53-55 | §2 nằm trong vùng được đọc trước Buổi 0, và nó trỏ sang `tich-hop-ung-dung.md` dòng 9 và §10. Giữa hai chỗ đó, §2 của tài liệu subllm (dòng 46 và 60-62) ghi "subllm **không lưu** hội thoại… model 'nhớ' nếu gửi lại". Câu đó trả lời Đoán (c). Về nguyên tắc README:11 đã chặn, vì ghi "chỉ đọc README và phiếu". Nhưng bản thân §2 của phiếu không nói phải đợi qua Buổi 0. | Thêm vào phiếu:53: "Các tài liệu subllm chỉ mở sau khi đã commit Đoán của Buổi 0." |
| u3 | 04-ROADMAP-LAB.md:4 | Phiếu không nhắc luật danh sách trắng; luật đó chỉ nằm ở README:11. | Thêm: "Trước khi commit Đoán Buổi 0: theo khung ⚠️ ở README §1." |
| u4 | README:11 | Danh sách trắng không kể `lab/SO.md`, trong khi đó là nơi phải ghi Đoán. SO.md không chứa đáp án. | "…chỉ đọc README này, `04-ROADMAP-LAB.md` tới hết §3 và `lab/SO.md`." |

## Đã kiểm, không lỗi
- **README:11 có khung ⚠️ với danh sách trắng.** Danh sách liệt kê đủ 00, 01, 02, 03, 04-DAP-AN, `bao-cao-agent/`, `log/`, `nguon/`.
- **README:81** đã thêm "(sau Buổi 0)".
- **README đọc trọn:** không câu nào trả lời Đoán (a) tới (d). Chữ "tất định" ở :54 nói về các lệnh C0–C7.
  - Câu "nói luôn kết quả L0.1 phá 3" (README:11) và "hai chỗ đó nói luôn kết quả" (phiếu:53) chỉ báo là có kết quả đáng chú ý, không nói kết quả là gì.
- **Phiếu dòng 1–105:** không câu nào trả lời Đoán.
  - §1 :35 chỉ đặt câu hỏi.
  - §2 :47-57 chỉ ghi cách làm.
  - Mô tả `LO_TIMEOUT_TOTAL_S` ở :72 không liên quan tới bốn câu Đoán.
- **README:29:** trạng thái "vòng 1–4 (18 → 4 → 2 → 1 chặn)" khớp các báo cáo của tôi.
- **lab/SO.md:** không chứa đáp án.

## Không kiểm được
- Chưa grep `nguon/learning-with/*` và D1–D4 để tìm đáp án từng bài. Nếu sửa U1 theo luật "đọc như 04-DAP-AN" thì các tệp đó cũng được phủ.

Tôi không chạy test, không gọi mạng, không ghi tệp nào.

---

# Vòng 6

KET-LUAN: KHONG-DAT

Luật chung mới ở README:11 đúng hướng, nhưng chưa phải là luật duy nhất: các luật cũ vẫn còn ở README:15, đầu tệp `00` và đầu tệp `03`, và mâu thuẫn với nó. Các luật cũ đó cho đọc tự do sau Buổi 0 những phần chứa sẵn kết luận §1 của L4, L5 và L6. Luật mới còn bỏ sót mã EAIS, dù chính README:53 trỏ vào `CLAUDE.md` §11. Ngoài ra, luật mới xếp `02` vào nhóm đáp án, nên định nghĩa "Đã hiểu" mà phiếu cần ngay từ đầu bị khoá tới sau L7.3.

Độ phủ:
- **Đã đọc trọn:** README (81 dòng); phiếu từ đầu tới hết §3, gồm hai dòng mới sửa là :5 và :54; dòng đầu của 00, 01, 02, 03 và 04-DAP-AN.
- **Đọc theo từng đoạn:** 00 §B (dòng 47-59) và §D; 02 §4; `CLAUDE.md` §11 của EAIS ở HEAD.
- **So phiếu với bản đã staged:** thêm đúng 2 dòng đổi (:5, :54) so với vòng trước.

## Lỗi chặn

| id | tệp:dòng | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|
| V1 | README:11 so với README:15, 00:5, 03:3, phiếu:54, README:81 | **Đang có hai luật cùng chạy.** README:11 nói: tệp hoặc phần bàn nhiều bài thì đọc sau L7.3, còn tài liệu subllm là đáp án. Các chỗ còn lại vẫn giữ luật cũ:<br>• README:15 và 00:5: sau Buổi 0 được đọc tự do "§A, §B, §D, §F, §G, T8".<br>• 03:3: chỉ chặn tới Buổi 0, ngoài ra chặn từng mục gắn bài.<br>• phiếu:54: tài liệu subllm mở được sau Buổi 0.<br>• README:81: NHAT-KY "(sau Buổi 0)".<br>Theo luật cũ, các phần được thả tự do lại lộ kết luận §1 của nhiều bài:<br>• 00 §D: "MCP chỉ là ổ cắm cho tool calling", trùng đáp án §1 L4, tức câu hỏi lớn "MCP thêm gì, không thêm gì?".<br>• 00 §B dòng T4 "ý định luật trước", trùng đáp án §1 L5 "Luật trước, model sau".<br>• 00 §B dòng T3 "RAG = phần mềm truy hồi", trùng đáp án §1 L6.<br>• 00:59 "dừng vòng lặp… là phần mềm của mình", trùng đáp án §1 L3. | `grep -n "Câu gốc"` cho 00:59. Đoạn §D của 00 có dòng "MCP \| 2.4 \| … (MCP chỉ là ổ cắm cho tool calling)". So với 04-DAP-AN:19-26. | Giữ README:11 làm luật duy nhất:<br>• Rút README:15 còn: "`00` và `03`: theo luật ⚠️ ở trên."<br>• Đổi 00:5 thành: "Theo luật đọc ở README §1. Mục gắn bài (dòng 'Bài:') đọc sau khi bài đó ĐẠT. Phần chung (§A, §B, §D–§G, T7, T8) bàn nhiều bài nên đọc sau L7.3. Tra sớm thì ghi 'đã lộ'."<br>• Sửa 03:3 tương tự, áp cho §0 và §1.<br>• Ở README:11, tách tài liệu subllm ra: "đọc sau khi commit Đoán Buổi 0, trừ §9 và README §Giới hạn (đọc sau L0.1 phá 3)", cho khớp phiếu:54.<br>• README:81: đổi "(sau Buổi 0)" thành "(sau L7.3)". |
| V2 | README:11 so với README:53 | Luật không nhắc tới mã EAIS và các repo vệ tinh, dù đây chính là "đáp án" của lò. Các repo này gồm: learning-with (ngoài qit/08 dòng 7-17), dew, fantasy, answer, omnihub, jev-research. README:53 còn trỏ thẳng vào `CLAUDE.md` §11. Các invariant ở đó trả lời sẵn câu hỏi lớn và yêu cầu của nhiều bài:<br>• "model không phải nguồn của exact facts" trả lời L1 ("Con số do ai sinh ra?").<br>• "tenant không lấy từ untrusted request body" là đáp án L2.3.<br>• "permission được kiểm ngoài model" thuộc L2 và L6. | `git show HEAD:CLAUDE.md \| sed -n 571,608p`. | Thêm vào README:11: "Mã EAIS (kể cả `CLAUDE.md`) và các repo vệ tinh mà đáp án dẫn tới cũng là đáp án. Đọc phần liên quan trước khi bài ĐẠT là chấp nhận lộ; ghi vào sổ." Ở README:53 thêm "(sau L7.1)". |
| V3 | README:11 so với phiếu:25, 02:5, 02 §4, 03:3, README:19 | README:11 xếp `02` vào nhóm đáp án, đọc sau L7.3. Nhưng phiếu:25 lấy định nghĩa "Đã hiểu", một trong hai phán quyết, từ 02 §4. 02 §4 tự ghi là "nguồn duy nhất cho định nghĩa 'đã hiểu'". 02:5 ghi "Đây là PHIẾU, không phải đáp án". 03:3 gọi 03 là đáp án "của phiếu 02". Theo luật mới, không áp được phán quyết "Đã hiểu" cho bài nào trước L7.3. | `sed -n 5p` và `sed -n 195,232p` trên 02. | Đưa `02` vào nhóm đọc tự do sau khi commit Đoán Buổi 0, vì 02 là phiếu. Nếu vẫn ngại thì ít nhất cho "02 §4" đọc tự do. |

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| v4 | README:43 | Câu "Bản tóm tắt nằm ở `01` §4 và `03` §1–§2" trỏ thẳng vào hai tệp đáp án mà không kèm điều kiện. Câu ở :37 thì đã có điều kiện. | Thêm "(theo luật ⚠️ §1; tra sớm là chấp nhận lộ)". |
| v5 | phiếu:5 so với README:11 | Phiếu ghi "mọi tệp của lò và tài liệu subllm đều là đáp án", nhưng chính phiếu bắt đọc tài liệu subllm sau Buổi 0 (:54) và đọc 02 §4 (:25). | Sửa theo V1 và V3 rồi viết lại phiếu:5 cho khớp. |

## Đã kiểm, không lỗi
- **README:11:** có danh sách trắng (README, phiếu, `lab/SO.md`); có luật theo từng bài; có luật "tệp bàn nhiều bài → đọc sau L7.3"; có điều kiện chấp nhận lộ.
- **README:37:** đoạn "Luồng EAIS đọc ở đâu" đã có điều kiện chấp nhận lộ.
- **Phiếu:**
  - :5 có dòng "Luật đọc chung".
  - :54 ghi tài liệu subllm chỉ mở sau khi commit Đoán Buổi 0.
  - §0 tới §3 không lộ gì cho Đoán (a)–(d).
- **01:** chỉ là bản gộp roadmap, không có luật đọc riêng, nên không mâu thuẫn với README:11.
- **04-DAP-AN:3-4** ("mở mục nào chỉ sau khi bài đó ĐẠT") khớp README:11.
- **lab/:** không đổi kể từ commit `1b5d803`.

## Không kiểm được
- Chưa grep nội dung §F, §G của 00 và nội dung `nguon/*`. Nếu sửa V1 theo hướng "phần chung đọc sau L7.3" thì không cần nữa.

Tôi không chạy test, không gọi mạng, không ghi tệp nào.

---

# Vòng 7

KET-LUAN: KHONG-DAT

Khuôn mới đúng: một luật đọc, coi là kỷ luật chứ không phải cổng máy, cổng thật là Đoán được commit trước và ô "đã lộ". Lỗi lộ đáp án cũ nay đã đóng. Còn 2 lỗi CHẶN, cả hai đều là chỗ luật chưa thật sự là "duy nhất":
- `02` nằm trong nhóm đọc tự do nhưng vẫn tự định nghĩa "đáp án" hẹp hơn README.
- Luật biến một bước bắt buộc của phiếu (đọc qit/08 ở L1.1) thành "tra sớm".

Độ phủ:
- **Đọc trọn:** README (85 dòng).
- **Grep luật đọc:** grep các cụm "đọc sau / chỉ mở / đọc tự do / lỡ đọc / mở sau / chỉ tra / đã lộ" trên 00, 01, 02, 03, 04-DAP-AN và phiếu; đọc từng dòng khớp.
- **Đối chiếu nội dung:** dòng "Bài:" trong `00` có nhắc A4/A2 (8 mục); 02 §4; phiếu :4, :5, :25, :54, :170.

## Lỗi chặn

**W1. Đầu tệp `02` vẫn tự định nghĩa "đáp án", hẹp hơn README §1** (02-MUC-LUC:7)
- **Vấn đề:**
  - 02:7 ghi "Đáp án gồm ba tệp: `04-DAP-AN-LAB.md` (chỉ mở khi bài ĐẠT), … `00` …, `03`".
  - README:14 (mục 3) lại xếp vào đáp án cả `01`, `bao-cao-agent/`, `log/`, `nguon/`, mã EAIS và các repo vệ tinh.
  - `02` nay thuộc nhóm đọc tự do (README:12), nên người học đọc nó sớm và dễ hiểu là `01`, báo cáo, log, mã EAIS đều được đọc tự do.
  - Đây là đúng lớp lỗi "hai luật cùng chạy" của vòng 6. Danh sách banner được sửa ở vòng này không có `02`.
- **Bằng chứng:** `grep -n` thấy 02:7 và 02:8.
- **Đề xuất sửa:** đổi 02:7-8 thành "Luật đọc: theo `README.md` §1 (luật duy nhất). Tệp này là phiếu, đọc tự do sau khi đã commit Đoán Buổi 0."

**W2. Luật làm kẹt L1.1 bước 0** (README:14, mục 3; phiếu:170)
- **Vấn đề:**
  - Phiếu bắt đọc `learning-with/quan-it/docs/08-…` dòng 7-17 trước khi ghi Đoán.
  - learning-with là "repo vệ tinh mà đáp án dẫn tới": 04-DAP-AN:84 và :89 có dẫn qit/08.
  - Theo mục 3 thì phải đợi L1.1 ĐẠT mới được đọc. Làm đúng phiếu thì vi phạm luật, hoặc phải ghi "đã lộ" cho một bước bắt buộc.
- **Bằng chứng:** `grep -n "qit/08" 04-DAP-AN-LAB.md` ra :84, :89.
- **Đề xuất sửa:** thêm vào README:12 (mục 1, đọc tự do): "`learning-with/quan-it/docs/08-…` dòng 7-17 (L1.1 bước 0)."

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| w3 | phiếu:4 | Vẫn tự viết luật riêng: "chỉ tra mục thuộc bài đã ĐẠT". README ghi "**mọi** bài ghi ở đó"; phiếu:4 cũng không nhắc "phần chung đọc sau L7.3". | Bỏ phần luật ở dòng 4, chỉ giữ câu trỏ ở dòng 5. |
| w4 | 00:721 | Đầu §E ghi "đọc sau khi L6.2 ĐẠT", còn 00:5 và README ghi phần chung (§A–§G) đọc sau L7.3. | Sửa thành "§E: phần gắn L6.1 / L6.2, theo README §1", và ghi §E vào ngoại lệ ở 00:5. Hoặc bỏ hẳn dòng :721. |
| w5 | 00:670-671 | Trong T7.1 có "(mở sau L7.2)", trong khi T7 là phần chung, đọc sau L7.3. | Bỏ ngoặc, hoặc ghi "(gắn L7.2)". |
| w6 | 01:225 | Ghi "Mẫu vật nên mổ sau khi bài của cấp đó ĐẠT", tức luật theo từng cấp. README lại xếp `01` là tệp bàn nhiều bài, đọc sau L7.3. | Đổi thành "(theo luật đọc README §1)". |
| w7 | README:14 so với 8 dòng "Bài:" trong 00 (vd :112, :203, :257, :268, :284) | Luật ghi "đọc sau khi **mọi** bài ghi ở đó ĐẠT". Nhưng các dòng này ghi thêm lab A4-L#, A2-#, "C3 lab" không thuộc 20 bài, nên các mục đó không bao giờ mở được. | "…mọi bài **L0.1–L7.3** ghi ở đó ĐẠT". |
| w8 | README:12-14 | Mục 3 mở đầu bằng "Mọi thứ còn lại là đáp án", đọc theo chữ thì gồm cả code của chính người học trong `lab/` (ngoài `SO.md`) và tài liệu công cụ phiếu bắt đọc: spec MCP (L4.1), tài liệu hook của Claude Code (Buổi 0), tài liệu Go và Postgres. | Thêm vào mục 1: "toàn bộ `lab/`; tài liệu công cụ (Go, Postgres, Claude Code, spec MCP)". |
| w9 | README:70, :82 | Hai câu trỏ tới tệp bằng chứng `log/*.txt`, mà `log/` đã bị xếp là đáp án. Nội dung hai tệp không lộ gì. | Ghi "(tệp bằng chứng, không chứa đáp án)", hoặc loại `log/*.txt` khỏi mục 3. |

## Đã kiểm, không lỗi
- **README:11-15:** đủ 4 mục; nói rõ là kỷ luật; nói rõ cổng thật là commit Đoán và ô "đã lộ".
- **Phần nhắc lại luật đã thống nhất:** README:19 ("theo luật đọc ở trên"), :41, :47 ("đáp án, theo luật đọc §1"), :85.
- **Các chỗ khác trỏ về README đúng:**
  - 00:5 trỏ về README và ghi đúng "phần chung (§A–§G, T7, T8) sau L7.3".
  - 03:3 trỏ về README.
  - Phiếu:5 trỏ về README.
  - Phiếu:54 trỏ về mục 2.
  - 04-DAP-AN:1 và :4 ("mở mục nào sau khi bài đó ĐẠT") khớp mục 3.
- **Các chỗ phiếu cần đọc:** 02 §4 nay đọc tự do (README:12), nên phán quyết "đã hiểu" ở phiếu:25 dùng được. Tài liệu subllm đọc được sau khi commit Đoán Buổi 0; §9 và README §Giới hạn đọc sau phá 3, khớp phiếu:54.
- **Không phải luật đọc cho người học:** 01:6, 03:309, 03:313 là ghi chú quy trình của agent. 00:36, :48, :574, :690 và phiếu :44, :431, :476 nói về cổng năng lực.

Tôi không chạy test, không gọi mạng, không ghi tệp nào.

---

# Vòng 8

KET-LUAN: DAT

Lỗi về luật đọc đã đóng. Hết lỗi CHẶN; còn 3 lỗi NHỎ ở câu chữ, cùng lỗi s8 mà người làm đã chọn không sửa. Không còn chỗ nào nới hoặc mở lại đường lộ đáp án. Không còn bước nào của phiếu bị luật làm kẹt. Bản trong index trùng bản trên đĩa.

Độ phủ:
- **Luật đọc:** đọc lại README §1 (dòng 9-23). Grep các cụm "đọc sau / chỉ mở / đọc tự do / lỡ đọc / mở sau / chỉ tra / đã lộ / luật đọc / gắn L / đáp án gồm" trên 00, 01, 02, 03, 04-DAP-AN, phiếu, README, `lab/SO.md`; đọc từng dòng khớp.
- **Các bước phiếu bắt đọc tài liệu khác:** grep trong phiếu mọi chỗ trỏ sang `00` / `01` / `03`, `bao-cao-agent/`, `log/`, `nguon/`, `CLAUDE.md`. Không bước nào bắt đọc các tệp đó.
- **Index git:**
  - `git diff --stat -- docs/sources/lo-luyen` rỗng.
  - `git status --untracked-files=all` chỉ có 71 tệp `A ` và `.gitignore` ở trạng thái `M `; không còn `AM`, không có tệp chưa theo dõi.
  - 71 tệp trên đĩa (trừ `lab/` và `*.files`) khớp đúng 71 tệp trong index.

## Lỗi chặn
Không còn.

## Lỗi nhỏ

| id | tệp:dòng | vấn đề | đề xuất |
|---|---|---|---|
| x1 | 04-ROADMAP-LAB.md:5 | Câu tóm tắt trong ngoặc "(đọc tự do: README, phiếu này, `lab/SO.md`, `02`; mọi thứ khác là đáp án)" đã cũ so với README:12-13. Nó thiếu toàn bộ `lab/`, thiếu qit/08 dòng 7-17, thiếu tài liệu công cụ. Nó cũng gộp tài liệu subllm vào "đáp án", trong khi README xếp subllm ở mục 2. Câu này hẹp hơn README nên không gây lộ, nhưng người chỉ đọc phiếu có thể ghi "đã lộ" thừa ở L1.1 bước 0. Cùng loại với w3 ở vòng 7. | Bỏ phần trong ngoặc, chỉ giữ "luật duy nhất nằm ở `README.md` §1". |
| x2 | README:12 | Câu "Trước khi commit Đoán của Buổi 0 thì chỉ đọc phiếu tới hết §3" hiểu theo chữ thì loại cả `lab/SO.md`, trong khi Đoán phải ghi vào tệp này (SO.md:43-49). | "…chỉ đọc README, phiếu tới hết §3 và `lab/SO.md`." |
| x3 | 00:5, 03:3, 02:7 | Ba chỗ diễn đạt lại luật, lệch nhẹ với README:<br>• 00:5 thiếu "L0.1–L7.3 (A4/A2/C3 không tính)" như w7.<br>• 03:3 ghi "sau khi bài đó ĐẠT", README ghi "mọi bài".<br>• 02:7 ghi "đọc tự do" mà không kèm điều kiện "sau khi commit Đoán Buổi 0".<br>Cả ba đều trỏ về README là luật duy nhất, và không chỗ nào cho đọc sớm hơn README. | Rút cả ba về đúng một câu: "Đọc theo luật ở `README.md` §1." |
| t3 | EAIS `.gitignore:1` | s8 vẫn còn: dòng 1 ghi "Repo này PUBLIC", lệch với README:82. Người làm đã ghi sẽ báo lại cho chủ dự án. | — |

## Đã kiểm, không lỗi

- **W1:** 02:7 chỉ còn trỏ về README §1 mục 3. Không còn câu "đáp án gồm ba tệp".
- **W2 và w8:** README:12 cho đọc tự do toàn bộ `lab/`, `02` (kể cả §4 "đã hiểu"), qit/08 dòng 7-17, và tài liệu công cụ (Go, Postgres, Claude Code, spec MCP).
  - Không còn bước nào của phiếu bị kẹt: 02 §4 (phiếu:25), subllm (:54), qit/08 (:170), hook của Claude Code (Buổi 0 bước 3), spec MCP (L4.1), skill (L4.2), `go/ast` (L5.3).
  - Phiếu không có bước nào bắt đọc 00, 01, 03, `bao-cao-agent/`, `log/`, `nguon/` hay `CLAUDE.md`.
- **w3:** phiếu:4 chỉ còn trỏ về luật.
- **w4:** 00:721 ghi "§E gắn L6.1 / L6.2 (đọc theo luật đọc ở README §1)".
- **w5:** 00:670-671 ghi "(gắn L7.2)".
- **w6:** 01:225 trỏ về README và ghi "tệp này bàn nhiều bài: đọc sau L7.3".
- **w7:** README:14 ghi "mọi bài L0.1–L7.3 … (lab A4-#, A2-#, C3 không tính)".
- **w9:** README:14 ghi "`log/` (trừ các tệp bằng chứng `log/*.txt`)", khớp các câu trỏ ở README:70 và :82.
- **Các chỗ còn lại, không mâu thuẫn:**
  - 04-DAP-AN:1 và :4 ("mở mục nào chỉ sau khi bài đó ĐẠT") khớp README mục 3.
  - 00:112, :257, :575 là dòng "Bài:" từng mục, khớp luật.
  - 00:36, :48, :574, :690, phiếu :44, :431, :476 và 01:117 nói về cổng năng lực, không phải luật đọc.
  - 03:309, :313 và 01:6 là ghi chú quy trình của agent.
- **lab/:** vẫn ở commit `1b5d803`; ô "đã lộ" ở SO.md:12 và :45 vẫn còn.

Tôi không chạy test, không gọi mạng, không ghi tệp nào.
