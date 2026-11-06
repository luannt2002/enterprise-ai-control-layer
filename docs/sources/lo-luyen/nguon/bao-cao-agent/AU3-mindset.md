KET-LUAN: KHONG-DAT
(Không có phát hiện CHẶN: lab vẫn làm được. Nhưng 04 chưa phủ T7 như §7.2 (04:472) tự nhận "ở mọi bài". Hai ý chủ dự án nêu tên, cổng 9 câu và ai ký độ chính xác, đều THIẾU hoàn toàn. Nhãn mindset thì đúng.)

Lệnh đã chạy (chỉ đọc):
- `cat -n`/Read `04-ROADMAP-LAB.md` (520 dòng).
- `sed` các mục T7/T7.1 của `00-DANH-MUC` (:600-668).
- `git -C opensource/learning-with show 19b49fe:` các tệp LUONG-MINDSET.md, qit/02, 03, 04, 07, 08, 14 và lt/01, 03, 04, 06, 07.
- Đọc A3 mục 2 và C5 §2-3.
- `grep -n` 40 từ khoá lên 04: SLA, ký, "9 câu", "đường cong", smell, "kiểu hỏng", "tên tự nhiên", "khép", "lắng nghe", "điều tra", "5 yếu tố"... Phần lớn trả 0 dòng.

## 1. Ma trận: ý mindset -> bài trong 04 bắt thực hành (có hành động + phép phá)
Ký hiệu: TT = CÓ / MỘT PHẦN (MP) / THIẾU. Mọi dòng là [ĐỌC] trừ khi ghi [SUY RA].

| # | Ý (nguồn) | Bài thực hành trong 04 | TT |
|---|---|---|---|
| 1 | Cổng 9 câu (qit/08:5-17; câu 9 là 💡) | Không có. grep "9 câu", "cổng 9" trong 04 = 0 dòng. Lẻ tẻ chỉ có câu 5 (nhánh nền) và câu 3 (L1.1:147) | THIẾU |
| 2 | Ai ký độ chính xác / SLA / "ai chịu trách nhiệm" (qit/04:22; qit/08 câu 8; qit/07:116) | Không có. grep "SLA", "cam kết", "chịu trách nhiệm" = 0. L1.1 (04:144-156) chỉ đòi "nên dùng … vì …" (:154), không có ngưỡng ký trước và không có tên người ký | THIẾU |
| 3 | Có cần AI không (qit/03:8) | Nhánh nền ở L1.1:148, L1.2:162, L5.1:304, L5.3:326, L6.1:349, L7.1:381. Có dòng quyết định (:154). Phá: L1.1:152-153 | CÓ |
| 4 | Chuẩn hoá dữ liệu TRƯỚC AI (qit/02:10-21) | L1.1:147 (4k, bốn ngàn, băm trước), L1.2:170-172 (bí danh; phá "bỏ bí danh -> ra 0"), L6.1:355-357 (nạp, cách ly; phá sửa tệp giữa lúc nạp) | CÓ |
| 5 | Số phải ra từ code (qit/02:34) | L1.2:158-168; phá :165-167 | CÓ |
| 6 | Phải thử, đo trên việc thật (qit/07:39; M1) | Khuôn Đoán -> chạy -> `runs/` -> phá (04:85-90); cổng ghi trước ở L5.1:303 | CÓ |
| 7 | Bộ ca riêng, giữ kín, chống overfit (qit/02:62; căng với lt/06:24 "lặp tới 10/10") | Băm trước ở L0.2:123 và L1.1:147; bộ giữ lại chạy 1 lần ở L7.1:389. KHÔNG có phép phá "chỉnh tới khi xanh trên bộ đã xem, rồi thử bộ mới". Ý "căng" của T7.1 (:657) không có bài | MP |
| 8 | Hậu quả khi sai / critical (qit/04:20: "4k" -> 4 L lệch 1000 lần, "phải chính xác 100%") | Chỉ L5.1 phá 2 (:310) tách cột "câu số liệu lọt". L1.1 chấm gộp, 29/30 vẫn là "tốt" | MP |
| 9 | "99% của cái gì" (qit/04:104-106; 📝 + 💡 0,99^5 ≈ 95,1%) | Không có. L3.1 đo số bước nhưng không nhân độ tin qua các bước | THIẾU |
| 10 | Nút thắt dời sang Review/Test, đừng one-shot (qit/14:83-99 🎬) | Buổi 3 (:431) và L7.2 làm người soát độc lập. Không bài nào so one-shot với chia nhỏ | MP |
| 11 | Đường cong tin cậy, không nhảy cóc (lt/01:75) | L8 cổng đóng (:415-420) và trần L3.1 (:245). Không có "nấc" nào, không có phép phá nhảy cóc. L3.1:255 chỉ trích dẫn | MP |
| 12 | "YOU are the verifier", đòi bằng chứng chạy thật (lt/02:18; luật 3) | "Xong khi" là lệnh ở mọi bài; L2.2:222 đếm phiếu bằng SQL; L7.3 chấm theo kết cục DB; Buổi 3 | CÓ |
| 13 | Brief 5 yếu tố: Goal, Done check, Proof, Known context, Real constraints (lt/04:22-30) | Chỉ "Xong khi" và "≤ 15 dòng" (L0.2:138). 04:473 nói L1.3 luyện brief, nhưng L1.3 (:177-190) so system prompt gửi cho MODEL, không phải brief giao cho AI viết code. Không có phép phá bỏ một yếu tố | MP |
| 14 | Code smell -> cổng máy (lt/03:96; luật 4; M6) | Buổi 0:73 deny `core/` + phép phá; L4.2:294 lớp mềm bị "quên" so với cổng máy; L5.3:331-333 cổng AST. THIẾU bước "lời nhắc ở review -> test" (LUONG:28 bậc 3) | MP |
| 15 | pstack lớn dần từ kiểu hỏng đã thấy (lt/04:11; M10) | `SO.md` (04:65) có "ai bắt được lỗi" và "câu mang đi", nhưng KHÔNG có bước "kiểu hỏng -> luật/ca/cổng". "Ca trượt có tên" chỉ là điều kiện mở L8 (:418) | THIẾU |
| 16 | Eval đặt tên tự nhiên vì agent biết khi bị chấm (lt/06:19) | Chỉ trích ở L7.2:405. Hoạt động và phép phá của L7.2 (:397-402) không đụng tới việc đặt tên | THIẾU |
| 17 | Chấm chéo khác họ; lời dặn bị quên (lt/06:21, lt/03:83) | L7.2:397-402 (3 người chấm, đo bắt lỗi); L4.2:294 | CÓ |
| 18 | TD 1: kể đủ 1->2->3 (lt/07:25) | L1.3:181 và L4.2:287 dùng "kể đủ 1->2->3" làm biến thử. Phép phá L1.3 (:183) chỉ gỡ dòng KHONG_DU_BANG_CHUNG, nên chỉ chứng minh luật biết im, không chứng minh 1->2->3 [SUY RA: hai biến bị trộn]. Không áp cho lúc anh giao việc cho AI | MP |
| 19 | TD 2: lắng nghe, nhắc lại ý trước khi mở nhánh (lt/07:30; `/in-your-own-words`) | grep "nhắc lại", "lắng nghe", "diễn đạt lại", "đồng nghiệp" = 0 | THIẾU |
| 20 | TD 3: câu đã trả lời thì khép lại (lt/07:34) | Chỉ luật §6.4 (:446-449, dừng viết tài liệu mới) và "câu mang đi". Là quy tắc, không phải bài; không có phép phá | MP |
| 21 | Luật bật 2: điều tra CHỈ ĐỌC trước khi sửa (LUONG:30; M7) | grep "điều tra" = 0. "chỉ đọc vết" ở L3.2:262 là chuyện khác. "Sửa ở gốc" cũng không có bài | THIẾU |

M1-M10 (A3 mục 2):

| Mẫu | TT | Chỗ trong 04 |
|---|---|---|
| M1 đo, đừng đoán | CÓ | Khuôn bài, :85-90 |
| M2 nhãn bằng chứng | MP | PASS/FAIL/INCONCLUSIVE (:127, :51). Không có nhãn quan sát / suy dẫn / chưa biết trong `SO.md` |
| M3 không bằng chứng = chưa biết | CÓ | L0.2 phép phá 1, 4, 5 (:133-137); L0.1:112 |
| M4 người chấm ≠ người làm | CÓ | Buổi 3 :431; L5.1:302; L7.2 |
| M5 cổng phải đỏ được | CÓ | Phép phá ở mọi bài |
| M6 cổng máy thay lời dặn | CÓ | Buổi 0:73, L4.2:294, L5.3:331 |
| M7 đọc trước, sửa ở gốc | THIẾU | Xem #21 |
| M8 đóng khi mơ hồ | CÓ | Exit 2; L2.2 UNKNOWN (:212); L6.3 và L8 |
| M9 lõi tất định | CÓ | Nhánh nền; L5.3 |
| M10 trả giá thì ghi kèm số, tự sửa | MP | `SO.md` + Buổi 5 hồi cứu có. Bước "tự sửa luật" thì không (= #15) |

## 2. Kiểm nhãn mindset trong 04
Đã `git show` đối chiếu từng dòng. Kết quả: không có nhãn sai nguồn, không sai loại. Các điểm chỉ là độ vừa của chỗ đặt.

| Dòng 04 | Nhãn | Kết quả |
|---|---|---|
| :118 | QIT 🎙 qit/02:27 | Đúng |
| :140 | LT 🎙 lt/02:18, lt/06:11 | Đúng |
| :156 | QIT 🎙 qit/03:8 | Đúng |
| :175 | QIT 🎙 qit/02:29 | Đúng |
| :190 | TD 💬 lt/07:25-36 | Đúng loại (diễn đạt lại, không nguyên văn) |
| :190 | QIT 🎙 qit/03:85 | Đúng nhãn. Câu nằm trong bảng RAG với fine-tune, hợp 3.1 hơn là brief ở L1.3 |
| :205 | LT 🎙 lt/01:28 | Đúng |
| :228 | 📝 qit/04:81 | Đúng, đã sửa lỗi cũ của 00 mục 2.6 |
| :255 | LT 🎙 lt/01:75 | Đúng nhãn nhưng lệch chỗ. Câu nói nhảy cóc sang hàng trăm agent, tức L8/T8, không nói về vòng lặp hay điều kiện dừng ở L3.1 (00:679 cũng đặt nó ở T8) |
| :281 | QIT 🎙 qit/01:32 | Đúng |
| :336 | QIT 🎬 qit/14 | Đúng (gắn 🎬, không gắn 🎙) |
| :360 | QIT 🎙 qit/02:10 | Đúng |
| :405 | LT 🎙 lt/06:19 | Đúng nhãn, nhưng bài không thực hành ý đó (#16) |

Điểm khác:
- L8 (:415-420) không có dòng Mindset, trong khi câu lt/01:75 thuộc đúng chỗ này.
- Các bài L2.3, L3.2, L5.1, L5.2, L6.2, L7.1, L7.3 không có dòng Mindset. Đây chỉ là NÊN-thấp, vì T7 quy định "đọc ngang".
- 04:473 và :472 khẳng định "Engineering Mindset ở mọi bài" là tự tuyên bố, chưa kiểm được (ma trận trên cho thấy 7 ý THIẾU).

## 3. Phát hiện xếp mức
- NÊN-1 (#1, #2): cổng 9 câu và ai ký độ chính xác hoàn toàn vắng. Hệ quả cụ thể [SUY RA]: mọi dữ liệu lab đều giả (sổ giả, tin Zalo giả), nên theo qit/08:19 mọi PASS chỉ "trên dữ liệu giả lập" (câu 1 và 8 đều ✗). 04 chưa nói điều này ở đâu.
- NÊN-2 (#13, #19, #21): ba luật luôn bật còn thiếu bài (brief 5 yếu tố, nhắc lại, điều tra chỉ đọc). Anh đang giao việc cho AI ở mọi bài, nhưng kỹ năng giao việc không có phép phá nào.
- NÊN-3 (#15, #14): không có cơ chế biến lỗi thấy được thành ca/cổng. Đây là cách LT và chính anh (M10) build.
- NÊN-4 (#16): eval tên tự nhiên có trong trích dẫn nhưng không có trong bài.
- CÓ THỂ: #7 (overfit), #9 (0,99^n), #11 (nấc), #20 (khép câu), #10, nhãn lệch chỗ ở :255 và :190.

## 4. Đề xuất tối thiểu (gắn vào bài sẵn có, không thêm bài mới)
P1. Cổng 9 câu, gắn vào L1.1 làm "bước 0" (10 phút).
- Câu đề: chấm 9 câu ✓/◐/✗ cho việc "báo dầu Zalo", mỗi câu một dòng bằng chứng, ghi vào `SO.md` và commit TRƯỚC khi viết người giải. Đoán: câu nào ✗ (gợi ý: 1 và 8).
- Phép phá: nếu câu 1 hoặc 8 là ✗, dòng PASS trong bảng `kiem` phải in nhãn "GIẢ LẬP". Gỡ nhãn thì test của `kiem` đỏ.
- Phụ: một phiên AI mới đọc phiếu và hạ bất kỳ ✓ nào không có bằng chứng trong repo. Dùng luôn cho phiếu 5 dòng đầu của L5.1 hoặc L6.1.

P2. Ai ký độ chính xác, gắn vào L1.1 (Đoán và Xong khi).
- Câu đề: trước run đầu, ghi vào `cases/sla.md` hai thứ. Một là tên người ký ("chủ dự án") và mức đúng cam kết theo LOẠI ca (ca "4k" lệch 1000 lần = critical, 100%). Hai là hậu quả khi sai. Băm tệp này cùng bộ ca.
- Phép phá 1: cho B sai đúng một ca critical (29/30 = 96,7%) -> `kiem` phải FAIL vì ngưỡng tính theo loại ca, không tính theo tổng.
- Phép phá 2: hạ ngưỡng trong `sla.md` sau khi thấy kết quả -> băm lệch, `kiem` đỏ.
- Tái dùng cơ chế băm và tách cột của L0.2:134 và L5.1:310, nên gần như không thêm mã.

P3. Brief giao việc cho AI, gắn vào L1.3 phần "Thêm".
- Câu đề: giao phiên AI viết `wire/` in bảng hai lần. (a) một dòng. (b) đủ 5 yếu tố (Goal, Done check, Proof, Known context, Real constraints, ≤ 15 dòng) cộng "nhắc lại yêu cầu bằng lời của bạn trước khi gõ". Đoán: số vòng sửa.
- Phép phá 1: cài một ràng buộc ngầm mâu thuẫn (Real constraints "không sửa `core/`" nhưng Done check cần sửa) -> bước nhắc lại phải lộ ra mâu thuẫn.
- Phép phá 2: bỏ Proof -> AI báo "xong" không kèm lệnh; anh phải bắt, ghi "ai bắt" vào `SO.md`.
- Việc này phủ #13, #18 (đúng nghĩa giao việc), #19. Chỉnh 04:473 cho khớp.

P4. Điều tra chỉ đọc trước khi sửa, gắn vào Buổi 3 (đã có phiên soát và lỗi cài sẵn).
- Câu đề: trước lần sửa `kiem` đầu tiên (thêm trần ngân sách hoặc cờ mới ở L1.1), phiên AI chỉ-đọc nộp báo cáo `file:line` của luồng hiện có. Anh tự mở kiểm 3 dòng.
- Phép phá: người cài lỗi chèn một dòng `file:line` bịa vào báo cáo -> anh phải bắt.
- Phủ #21 và M7.

P5. Kiểu hỏng -> luật, cổng, gắn vào `SO.md` (Buổi 0) và Buổi 5.
- Câu đề: thêm cột "kiểu hỏng -> ca/test/cổng đã thêm". Mỗi lỗi do người soát hay phiên khác bắt phải thành 1 ca trong `cases/` hoặc 1 test trước khi sang bài sau. Thêm dòng "câu hỏi còn mở / đã khép" (#20).
- Phép phá: hoàn lại bản sửa -> ca mới phải đỏ. Nếu không đỏ thì đó là cổng giả.
- Phủ #14, #15, #20, M10.

P6. Eval tên tự nhiên, gắn vào L7.2 phần "Thêm".
- Câu đề: chạy cùng người giải trên cùng ca hai kiểu: lúc ID và prompt lộ chữ "kiểm tra/eval_case_07", lúc tên tự nhiên. So tỉ lệ ĐẠT qua k lần.
- Phép phá: nếu chênh < nhiễu của k thì ghi INCONCLUSIVE, không ghi PASS.
- Đây chỉ dùng `messages`, hợp giới hạn subllm.

P7. CÓ THỂ.
- (a) L1.1: sau khi chỉnh luật A tới 30/30 trên bộ đã xem, chạy thêm 10 ca soạn mù mới rồi báo chênh. Đây là phép phá overfit (#7).
- (b) L3.1 Đoán: nhân độ tin 0,99^n theo số bước, đối chiếu với `runs/` (#9).
- (c) `SO.md` ghi "nấc hiện tại" và điều kiện lên nấc, kèm 1 dòng cho L8 (#11).

P8. Sửa nhãn (chỉ cần vài dòng).
- Chuyển lt/01:75 từ L3.1 (:255) sang L8 làm dòng Mindset. Cho L3.1 một dòng khác, ví dụ M8 hoặc lt/06:24 (vòng lặp có điều kiện dừng là điểm eval).
- Chuyển qit/03:85 sang bài 3.1 hoặc bỏ khỏi L1.3.
- Sửa 04:472-473 từ "ở mọi bài" thành tên bài cụ thể sau khi P1-P6 vào.

## 5. Không kiểm được
- Chưa mở `omnihub/oh/12:185-199` (khuôn brief "Xong khi phải TRƯỢT được"). Chỉ dựa vào C5.
- Chưa đọc lại qit/05, qit/06, lt/05, lt/08 (không cần cho 21 ý ở trên).
- Chưa kiểm tay xem các tệp EAIS mà 04 trỏ tới có đúng không (ngoài góc AU3).
- Cú pháp deny `core/**` ở Buổi 0 (04:73) chưa kiểm trên Claude Code đang cài. Chính 04 cũng ghi vậy.
- Khẳng định "không bài nào có" dựa trên đọc toàn văn 04 và grep. Có thể sót nếu ý được diễn đạt bằng từ khác.
- Chưa chạy hay thử P1-P6. Đây là đề xuất, chưa đo thời lượng. P2 giả định `kiem` tính được ngưỡng theo loại ca (tái dùng cơ chế tách cột của L5.1).

### Critical Files for Implementation
- /home/luannt/application/notes/lo-luyen/04-ROADMAP-LAB.md (L1.1 :144, L1.3 :177, L7.2 :393, Buổi 3 :431, SO.md :65, nhãn :255 và :472)
- /home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md (T7/T7.1 :600-668)
- /home/luannt/application/opensource/learning-with (commit 19b49fe: quan-it/docs/08, 04, 02; lauren-tan/docs/04, 06, 07; LUONG-MINDSET.md)
