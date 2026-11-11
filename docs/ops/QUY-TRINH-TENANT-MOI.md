# Quy trình đưa một tenant mới lên EAIS

Rút từ tenant thật đầu tiên ở chế độ B (11/2026, kỹ sư R&D, tenant chỉ-tài-liệu, kênh chat nhóm). Ở tenant đó, mọi test đơn vị đều xanh. Vậy mà lần chấm đầu theo đáp án do chính khách đưa, bot chỉ đúng 1/13 câu. Lý do: ta đo bằng bộ case tự viết, không đo bằng câu hỏi thật của khách. Quy trình này đặt thước đo của KHÁCH lên trước mọi việc dựng.

Nguyên tắc:
- Không có bộ vàng của khách thì không dựng.
- Không qua cổng thì không sang pha sau.
- Người chấm ≠ người làm.
- Không triển khai lúc khách đang dùng.
- Sửa ở TẦNG hỏng (phễu, mục "Cổng đo"), không vá theo từng câu: mỗi luật / danh sách / ví dụ viết cho đúng câu đã thấy chỉ bắt đúng câu đó.
- Thước đo không được chạm vào thứ được đo: đáp án không lọt vào lời dặn / luật / pack; bộ dùng để chỉnh không dùng để kết luận.

## Pha 0 — Hiểu khách (trước khi nạp gì)

Việc:
1. Thu ≥ 30 câu hỏi THẬT (chép từ chat / email / phiếu việc của khách) + câu trả lời mà khách cho là đạt (đáp án chuẩn). Ghi nguồn mỗi đáp án: tài liệu nào, hay kinh nghiệm.
   - Chia hai phần ngay khi nhận: **phát triển** (được xem, được chỉnh theo) và **giữ lại** (≥ 1/3; người sửa máy, lời dặn và luật KHÔNG được xem; chỉ dùng để chấm cổng).
   - Từ đáp án, một người KHÁC người sửa máy trích "ý bắt buộc" (tên ý, dấu hiệu, câu diễn ý bằng từ của tài liệu) thành tệp ca cho phễu; khách duyệt các chỗ mơ hồ.
2. Phân loại câu hỏi:

| Loại | Ví dụ | Đường xử lý thường hợp |
|---|---|---|
| tra số / dữ kiện | liều, chỉ tiêu, ngày hiệu lực | RAG + S9 kiểm số |
| quy trình | các bước, ai duyệt | RAG + nối đoạn kề |
| **vì sao / cơ chế** | "vì sao dùng A và B" | ngữ cảnh có căn cứ + giải thích (số có nguồn, cơ chế có nhãn) |
| so sánh / chẩn đoán | "bóng khác mờ chỗ nào", "vì sao màng nứt" | như trên + dẫn số hai bên |
| có tệp kèm | đề, ảnh công thức, phiếu | tệp phiên + kho |
| hội thoại | đính chính, "đối chiếu lại", "câu trên" | lịch sử phiên + tệp phiên, không RAG |

3. Ghi ràng buộc kênh: nhóm có người ngoài không, tệp gửi kiểu gì (ảnh, docx, pdf quét), khách hay hỏi một câu hay cả đề.

Cổng 0: ≥ 30 câu vàng có đáp án và nguồn. Biết tỉ lệ từng loại câu hỏi. Khách đồng ý phạm vi dữ liệu được đưa ra ngoài (model, embedding, xếp hạng).

## Pha 1 — Dữ liệu

Việc:
1. Nạp TRỌN văn bản. Bảng có cấu trúc (facts) chỉ là phần THÊM, không thay văn bản. Tài liệu chỉ có ảnh: nêu rõ, có OCR thì làm, không thì xin bản có chữ.
2. Lập danh mục mã / thực thể của tenant (mã sản phẩm, mã nguyên liệu, mã bảng) để S2 / S3 nhận mã. Mã viết dính, không dấu, khác gạch nối phải có bí danh.
3. Phân hạng nguồn: tài liệu nhà sản xuất > tài liệu / số đo của khách > tài liệu tham khảo. Gắn nhãn "tham khảo" cho tài liệu không phải của khách.
4. Loại khỏi tập trả lời những tài liệu meta (hướng dẫn cho bot, ghi chú nội bộ của đội dựng).
5. **Ma trận phủ:** với từng ý của đáp án vàng, ý đó nằm ở đâu: tài liệu (id) / tệp khách sẽ gửi / không ở đâu (kinh nghiệm). Thử truy hồi bằng chính câu vàng: đoạn đúng có lọt top k không.

Cổng 1: ma trận phủ có số (% ý có trong kho, % truy hồi trúng). Danh sách thiếu đã gửi khách. 0 tài liệu meta trong tập trả lời.

## Pha 2 — Cấu hình theo loại câu hỏi

Việc:
1. Mỗi loại câu hỏi (Pha 0) ⇒ đường xử lý, lời dặn, model, mức suy luận, k, cờ pack (whole_tables, đoạn kề…). Không dùng một lời dặn "ngắn gọn" cho mọi loại.
2. Lời dặn tách hai loại sự thật: số / dữ kiện riêng chỉ từ ngữ cảnh và PHẢI nêu khi có; cơ chế / kiến thức nghề nói chắc, có nhãn. Có khuôn trả lời cho câu "vì sao": kết luận → cơ chế → dẫn số → liên hệ dữ liệu của khách → 1 câu giới hạn.
3. Đề nhiều câu ⇒ trả từng câu.
4. Chạy lại toàn bộ bộ vàng offline. Người chấm độc lập (chỉ đọc) chấm theo đáp án chuẩn: ĐÚNG / MỘT PHẦN / SAI / BỊA, đủ ý, có dẫn chứng, có cơ chế, mã nguyên nhân (thiếu dữ liệu / truy hồi trượt / có mà không dùng / kinh nghiệm).

Cổng 2: đạt ngưỡng chủ dự án chốt trên bộ vàng (vd ĐÚNG ≥ 70 %, BỊA = 0), không loại câu nào ở mức 0.

## Cổng đo (dùng từ Pha 1 trở đi, mỗi lần đổi dữ liệu / cấu hình / mã / model)

Một lệnh, chung cho mọi tenant (dữ liệu riêng của tenant nằm trong tệp ca, không trong mã):

```
python3 -I scripts/phieu-kiem.py --ca <ca.yaml> --soi-ro <lời dặn> …          # rò đáp án ⇒ mã 1
EAIS_TOKEN=… python3 -I scripts/phieu-kiem.py --ca <ca.yaml> --kho <thư mục .md> \
    --lan <lần chạy 1> --lan <lần chạy 2> --eais <url> --json moi.json --so cu.json   # ý tụt ⇒ mã 1
```

- Mỗi ý bắt buộc được xếp vào MỘT tầng: KHỚP · MODEL (đoạn chứa ý đã đưa, bài không dùng) · ĐƯA-TÀI-LIỆU · TRA-TỪ (kho có, câu diễn ý tra ra, câu tra thật không đưa — lệch từ ngữ) · TRA · KHO (thiếu dữ liệu). Sửa đúng tầng: KHO ⇒ xin tài liệu; TRA-TỪ / TRA ⇒ cách tra, không thêm luật chữ theo câu; MODEL ⇒ cách đưa ngữ cảnh / cổng sau sinh.
- Cần nhật ký lượt của kênh có `doan_dua` (id đoạn thực sự vào lời gọi model) — thiếu thì không tách được tầng tra với tầng model.
- Mỗi cấu hình chạy ≥ 2 lần: cùng cấu hình, 2 lần chạy đã lệch 9–10 / 52 ý ở tenant đầu (đo 03/11) — chênh nhỏ hơn mức đó giữa hai cấu hình là nhiễu.
- So theo TÊN ý (`--so`), không đếm tổng. Kết luận cổng chỉ trên bộ giữ lại; người chấm độc lập (chỉ đọc) chấm ngữ nghĩa, phễu chấm tầng.
- `--soi-ro` chỉ bắt chép gần nguyên văn; mỗi lần đổi lời dặn vẫn cần người soát đọc.

## Pha 3 — Kênh và hội thoại

Việc:
1. Kênh chuyển ĐỦ: tệp / ảnh kèm, tin được trích, giờ gửi. Bên chat chưa gửi thì ghi rõ đường tắt đang dùng và việc giao bên chat.
2. Lịch sử phiên và tệp phiên lưu BỀN (khởi động lại không mất).
3. Bật nhật ký lượt: mỗi lượt một bản ghi đủ để tái hiện (nhận gì, tra gì + id đoạn, lời dặn nào, model / mức suy luận, thời gian từng chặng, câu trả lời, nhãn, số chưa đối chiếu). Bản ghi chứa nội dung khách ⇒ chỉ lưu cục bộ, quyền hạn chế.
4. Chạy lại KỊCH BẢN hội thoại thật, không chỉ từng câu: gửi tệp → hỏi → đính chính → đòi đối chiếu → hỏi tiếp sau khi khởi động lại.

Cổng 3: các kịch bản hội thoại qua. 0 lần "không thấy", 0 lời hứa suông, 0 mất lịch sử sau khi khởi động lại.

## Pha 4 — Chạy thử với khách (pilot)

Việc:
1. Báo khách cách dùng (trả lời vào tệp rồi gọi bot, đề nhiều câu, cách đính chính) và giới hạn hiện có.
2. Triển khai NGOÀI giờ khách dùng. Mỗi thành phần có lệnh hoàn tác. Thay binary không làm mất dữ liệu / lịch sử.
3. Mỗi ngày: chấm mẫu lượt hôm trước từ nhật ký. Lỗi mới ⇒ thành câu vàng mới (phát triển theo lỗi).
4. Khách có cách đánh dấu "sai / chưa đủ" nhanh trên lượt.

Cổng 4: 1 tuần không có lỗi nặng lặp lại. Bộ vàng tăng theo lỗi thật.

## Pha 5 — Vận hành

- Hồi quy hằng tuần trên bộ vàng, so theo MÃ câu (không đếm tổng): câu nào từ ĐÚNG thành SAI là chặn.
- Theo dõi: tỉ lệ ĐÚNG / đủ ý / BỊA, độ trễ p50 / p95, lỗi bên thứ ba (hết hạn mức), lượt rơi về dự phòng.
- Trần cứng bên thứ ba (hạn mức model / embedding / xếp hạng) ghi rõ, có giảm thiểu (giảm song song, thử lại có trần).

## Những lỗi tenant đầu tiên đã mắc (đừng lặp)

| Lỗi | Pha phải chặn |
|---|---|
| Đo bằng bộ case tự viết, chấm khớp chuỗi; đáp án chuẩn do khách tự gửi ở ngày thứ 7 | 0, 2 |
| Nạp tài liệu nhà sản xuất chỉ thành bảng chỉ tiêu, rơi đoạn mô tả công dụng — chính đoạn trả lời "vì sao" | 1 |
| Tenant chỉ-tài-liệu không có danh mục mã ⇒ 0 thực thể, không tra theo mã | 1 |
| Tài liệu meta ("AI hay trả lời sai") lẫn vào kho trả lời | 1 |
| Một lời dặn "trả lời ngắn gọn" cho mọi loại; luật chống bịa áp lên cả phần giải thích | 2 |
| Cả đề 13 câu trong một lượt | 2 |
| Tệp và lịch sử chỉ trong RAM / cửa sổ 5 phút; câu "đối chiếu" bị đưa vào RAG | 3 |
| Log không có nội dung ⇒ không debug được | 3 |
| Khởi động lại thành phần nhận tin 10 lần trong một ngày, 2 lần giữa phiên khách, mỗi lần mất lịch sử | 3, 4 |
| Phần năng lực mới (tệp, dự phòng model) dựng ngoài lõi ⇒ không vết, không kiểm | ADR (lõi) |
| Đáp án chuẩn lọt vào lời dặn (ví dụ "mức sâu" kể lại đúng cơ chế của đáp án) ⇒ điểm bị thổi | 0, Cổng đo (`--soi-ro`) |
| Chỉnh và chấm trên cùng 13 câu; mỗi bản chạy 1 lần, 1 người chấm | 0, Cổng đo |
| Hiểu câu hỏi bằng regex / danh sách từ gõ theo đúng đề ở kênh ⇒ mỗi lỗi một luật, điểm đứng yên | Cổng đo (tầng TRA-TỪ), quyết định kiến trúc |
| Một tiến trình kênh = một tenant + một lời dặn trong biến môi trường ⇒ không đổi được theo khách / giai đoạn, không vào vết | quyết định kiến trúc |
| Sửa dồn vào đường KHÔNG phải đường khách dùng nhiều nhất (2 ngày sửa đường đề kèm tệp; câu lẻ — 6/7 lượt thật — gần như không đổi) | trước mỗi đợt sửa: đếm lưu lượng thật theo đường |
| Chấm 4 mức (ĐÚNG / MỘT PHẦN / SAI / BỊA) làm điểm trông khá hơn thực tế; người làm tự chấm, báo cáo nói quá | Cổng đo: chấm 2 lớp ĐẠT / KHÔNG ĐẠT ("một phần" = KHÔNG ĐẠT, ghi loại: thiếu ý / sai / lạc đề / bịa / né / không trả lời); mọi kết luận qua người soát độc lập |
| Vá một lỗi kiểm số theo từng từ ("tỷ") ⇒ lòi lỗi ở từ khác ("triệu chứng", "phần trăm"); hai bản vá bị soát bác 2 vòng | Cổng đo: lỗi phải truy tới tầng gốc (ở đây: tầng chuẩn hoá đọc chữ thành số) trước khi sửa |
| Tenant hỏi kiến thức được bật trên lõi đúc cho tenant số liệu chỉ bằng chuỗi cờ; luật / ngưỡng chọn cho tenant cũ (độ phủ chữ 50 % ở S4, ngưỡng đoạn đầu ở S6) không ai hiệu chỉnh lại ⇒ luật phủ chữ nổ 35 lần chỉ đúng 1, chặn 34 câu cần trả lời | cổng "tenant sẵn sàng": mọi ngưỡng là dữ liệu pack gắn tên model xếp lại, hiệu chỉnh lại khi đổi tenant / đường tra |
| Chốt chặn quyết theo HÌNH THỨC chữ (trùng từ, điểm đoạn đầu, có con số) thay vì LOẠI câu ⇒ chặn ngược nhu cầu: câu cần tài liệu bị chặn rồi giao cho model không tài liệu (ĐẠT 3/39), câu kiến thức chung bị im lại hợp hơn (5/9) | Pha 2: chế độ trả lời theo loại câu; một cổng "đoạn có trả lời câu hỏi không" đặt sau truy hồi |
| Bộ câu soạn từ kho đánh giá quá cao: trên câu hệ đã trả lời, bộ soạn từ kho ĐẠT 73 %, câu thật của khách 14 % | Pha 0: thước chính là câu thật của khách |
| Cổng hợp lệ của lượt đo liệt kê dạng lỗi (`level=ERROR`, `lỗi=`) ⇒ 5 lượt toàn "bận" vẫn được ghi hợp lệ | Cổng đo: kiểm điều kiện DƯƠNG — mọi yêu cầu tới EAIS 2xx, mọi việc của kênh có kết cục hợp lệ, ≥ 1 việc xong |
| Nhà cung cấp nhúng / xếp lại hết số dư, bot thật và môi trường đo dùng chung khoá, không ai được báo (lặp 2 lần) | Pha 5: dò 4xx của nhà cung cấp + cảnh báo; khoá đo tách khoá bot thật |
