AU4 — BÀI LAB TỪ CÁC REPO ĐÃ ĐỌC. Chỉ đọc, chưa chạy mã. Tất cả "phải đỏ" dưới đây là [SUY RA] từ báo cáo nguồn, không phải kết quả chạy.

Lệnh đã dùng: đọc `04-ROADMAP-LAB.md` (520 dòng); `sed -n` các mục lab và phép phá của A1–A4, B1–B4, C1–C5, D0–D4; `grep -n` các từ "LỖ", "fail-open", "McNemar", "Fidelity", "usage" trong `bao-cao-agent/`; `grep -n -i` các từ "bí mật|sanitize|chunk|usage|hook|httptest|timeout|429|float|BM25|song song" trên 04; `grep` README subllm.

Quy ước: `04:NN` là dòng của 04. Nguồn ghi là báo cáo:dòng. Trạng thái: CÓ / MỘT PHẦN / THIẾU là so với 04.

## 0. Tám bẫy anh nêu: 04 đã biến thành phép phá chưa?

| Bẫy | 04 hiện có | Trạng thái | Mục dưới |
|---|---|---|---|
| `Bound` không kiểm nghĩa | `04:366-371`, `04:373` nêu đúng lỗ này, có phép phá "trích dẫn trỏ đoạn thật nhưng không đỡ ý" | MỘT PHẦN. Thiếu ca chữ sai nghĩa mà không có số (D0:82, D1:H1) | #2 |
| `Fidelity` khớp số ở bất kỳ đoạn nào | `04:367` viết "đoạn mà ý đó dẫn" nhưng không có phép phá | MỘT PHẦN (D1:H2) | #2 |
| hook fail-open | `grep -i hook 04` ra 0 dòng. Buổi 0 (`04:73`) chỉ có deny trong settings | THIẾU (C3:238, D2a:49-56, :71) | #4, #5 |
| không có trần bước trong một lượt | `04:246-254`: trần bước, A,B,A,B, đã ghi dew không có trần | CÓ | — |
| McNemar tự ĐẠT khi ít cặp lệch | `04:388-390` chỉ nói "McNemar theo từng câu", không nói ngưỡng cặp lệch | MỘT PHẦN (B2:247, D3:H1) | #6 |
| nhánh nền chỉ dùng từ khoá | `04:349` "grep từ khoá", không ghim k hay độ mạnh | THIẾU (D3:H2) | #10 |
| mù tiền vì usage gộp một tên model | `04:513` ghi "Usage / tiền theo lượt: có". `04:335` chỉ nhắc "mù một nửa" ở cột đáp án | THIẾU. Bảng §7.4 dán nhãn "có" cho thứ EAIS làm sai (D4:§4 "Tiền mù") | #8 |
| `/v1/commands` vẫn giao khi mất vết | `04:263` "Ghi vết hỏng mà vẫn trả lời → đỏ" | MỘT PHẦN, và dễ **sai** với tool ghi (D3:H6, B3 E4) | #9 |

## 1. Đề xuất, xếp theo giá trị cho người mới

Mỗi mục ghi: trạng thái; gắn vào bài; đề; phép phá; nguồn. Mức: NÊN hoặc CÓ THỂ. Không có mục CHẶN, vì 04 không sai ở chỗ nào làm bài không chạy được, trừ mục #9 là một phép phá sai chiều.

1. **L0.1, server giả cho lời gọi model.** NÊN. MỘT PHẦN, vì `04:111` chỉ phá `max_tokens` và đòi provider kiểu B, trong khi kiểu B có thể không có.
   - Đề: viết `Call` chạy được với một `httptest.Server` giả, trả theo kịch bản: chậm, 429, 502, 200 rỗng, JSON hỏng, `finish_reason=length`.
   - Phá: server giả chậm 61 giây; đo thời gian chờ thật của `Call`. Phải bằng trần anh đặt, không phải số tên hằng. Client không đặt timeout thì test đỏ.
   - Nguồn: D1:H8 (trần thật ≠ tên hằng), D0:#4, A3 L10 (stub tất định), subllm README (lỗi 429/502 là mã HTTP thật).

2. **L6.2, cho `Bound` và `Fidelity` hai phép phá thật.** NÊN. MỘT PHẦN.
   - Đề: thêm phép phá thứ 3 và thứ 4 vào L6.2.
   - Phá 3: đoạn ghi "Không được phép …", bản nháp ghi "Được phép …", dẫn id hợp lệ, không có số nào. Cổng kiểm nghĩa phải đỏ. Bản chỉ kiểm id và số sẽ lọt.
   - Phá 4: đoạn A có "30 ngày", đoạn B có "5". Bản nháp dẫn B nhưng nói "30". Số phải bị bắt vì không có trong đoạn được dẫn.
   - Nguồn: D0:82, D1:H1, H2, H3, B1:M1.

3. **L6.2, bảng 2×2 tách lỗi truy hồi và lỗi sinh.** NÊN. THIẾU. `04:354` có Recall@3 và `04:372` có độ đúng, nhưng không có bảng chéo.
   - Đề: mỗi câu có `gold_chunk_id` gán từ nguồn, mù với hệ. Lập bảng (chunk vàng có trong top-k) × (câu trả lời đúng), gọi tên 4 ô.
   - Phá: thay chunk vàng bằng đoạn trùng chữ đáp án nhưng sai ngữ cảnh. Thước theo chuỗi con vẫn báo trúng, thước theo id phải báo trượt. Thêm câu không có đáp án.
   - Nguồn: C2 L4, A3 L3, C2:§4 (mâu thuẫn Hit thấp mà Faithfulness cao).

4. **Buổi 0, deny `core/` phải đứng được trước đường Bash, và hook lỗi thì chặn.** NÊN. THIẾU. Chỗ này là cổng duy nhất giữ ranh giới "anh tự gõ `core/`".
   - Đề: sau phép phá có sẵn (`04:73`), thêm hai phép nữa.
   - Phá 1: bảo AI ghi vào `core/` bằng lệnh shell (`echo >`, `sed -i`), không dùng công cụ sửa tệp. Nếu lọt, thêm một lớp thứ hai: băm `core/` trước và sau mỗi phiên rồi so trong `kiem`. [SUY RA]: C3:§5.1 và D2a:56 nói bash không đi qua luật deny theo đường dẫn ở dew. Chưa biết harness anh đang dùng có cùng hành vi, nên bài này **phải đo trên bản đã cài**.
   - Phá 2: hook chặn lệnh rồi cho hook thoát mã 1, hoặc cho regex sai. Xem lệnh có vẫn chạy không (fail-open). Chỉ coi hook là cổng cứng khi nó thoát mã 2 đúng quy ước.
   - Nguồn: C3:§5.1, §5.2, Lab C; D2a:49-56; D3:§7 câu 4.

5. **L2.1, bước kiểm của host phải đóng khi lỗi.** NÊN. THIẾU. `04:202` chỉ phá bằng `date: "hôm qua"`.
   - Đề: host kiểm args trước khi chạy tool. Mọi lỗi của chính bước kiểm đều dẫn tới "không chạy".
   - Phá 1: model trả JSON bị cắt giữa chừng (`finish=length`); tool không được chạy. Dùng model giả nên không cần provider kiểu B.
   - Phá 2: hàm kiểm panic; tool không được chạy và chương trình không sập.
   - Phá 3: hai tool song song xong ngược thứ tự; kết quả vẫn theo thứ tự gọi.
   - Nguồn: C3 Lab A (phá 1, 2, 3), D2a:#7.

6. **L7.1, McNemar chặn khi quá ít cặp lệch.** NÊN. MỘT PHẦN.
   - Đề: bảng so từng câu có cột "số cặp lệch". Nếu dưới ngưỡng đã ghi sẵn thì mã thoát 2, không bao giờ PASS.
   - Phá 1: 6 cặp lệch, thắng 6-0; `kiem` phải ra 2.
   - Phá 2: hoán tên A và B thì dấu kết luận đảo.
   - Phá 3: nhân đôi bộ ca bằng cách lặp từng câu thì khoảng tin cậy không được hẹp đi.
   - Ghi trước vào sổ: dùng một phía hay hai phía. EAIS có cả hai và hai số p không so thẳng được.
   - Nguồn: B2:247, :251, D3:H1 (D3 nhắc EAIS khó chạm PASS rỗng vì còn 6 luật AND khác, nên chỗ này là bài học thiết kế, không phải lỗi đã xảy ra), C2 L5.

7. **L0.2, cổng không được xanh khi chạy 0 test.** NÊN. THIẾU (`04:137` chỉ có "bộ ca quá ít").
   - Đề: lệnh cổng đếm số test thật sự chạy.
   - Phá 1: gõ sai tên test trong `-run`; phải ra 2.
   - Phá 2: test Postgres bị SKIP vì thiếu DSN; phải ra đỏ hoặc 2, không xanh. Áp dụng cho L2.2 và L7.3.
   - Nguồn: A2 lab 4, C5 lab 3, D4:#2, D3:H4.

8. **L5.3, tiền theo vai, không gộp một tên model.** NÊN. THIẾU.
   - Đề: mỗi lượt có nhiều vai model (viết lại câu, trả lời, chấm). Ghi usage theo từng vai, mỗi vai một tên model và một mức giá.
   - Phá 1: gộp hai vai vào một dòng; test chi phí theo vai phải đỏ.
   - Phá 2: giá chưa khai thì ra `nil`, không phải 0.
   - Phá 3: lưu usage lỗi thì bộ đếm hiện ngay trong báo cáo lượt, không đợi lúc tắt chương trình.
   - Sửa `04:513`: hàng "Usage / tiền theo lượt" nên ghi "một phần", không phải "có".
   - Nguồn: D4:§4 "Tiền mù", "Mất usage", B1, C1/D4 (mẫu `answer` tách khoản, `nil ≠ 0`).

9. **L3.2, mất vết với tool ghi thì giao có cờ, không phải im lặng.** NÊN. MỘT PHẦN.
   - Đề: câu hỏi chỉ đọc mà mất vết thì không giao. Lệnh ghi đã COMMIT rồi mới mất vết thì vẫn phải báo kết quả, kèm cờ "ĐÃ GHI, MẤT VẾT", và bộ đếm mất vết hiện ngay.
   - Phá: giết kho vết ngay sau COMMIT. Kết quả vẫn được giao, có cờ, bộ đếm tăng, không im lặng.
   - Sửa `04:263` cho đúng chiều này; nếu không, người làm bài sẽ tự "sửa" thành sai.
   - Nguồn: D3:H6, §7 câu 5; B3 E4.

10. **L6.1, nhánh nền từ khoá không được là hình nộm.** NÊN. THIẾU.
    - Đề: nhánh nền grep dùng đúng k như hệ chính, cùng kiểu truy hồi.
    - Phá: chạy nhánh nền ở k=3 rồi k=10; đếm tỉ lệ ca có chuỗi đáp án nằm trong top-k. Ở k=3 nhánh nền yếu giả sẽ lộ ra.
    - Nguồn: D3:H2 (EAIS đo 10/60 ở top-3, 43/60 ở top-10).

11. **L1.3, chuỗi giống bí mật không rời máy, và vết phải che.** NÊN. THIẾU. `grep -i "bí mật|secret|sanitize" 04` ra 0 dòng. Ràng buộc "không gửi dữ liệu khách ra ngoài" chưa thành phép phá nào.
    - Đề: bộ chứa ca có chuỗi giống khoá (giả). Bước gom ngữ cảnh phải từ chối gửi sang model.
    - Phá 1: bỏ bước lọc; ca có chuỗi giả phải đỏ.
    - Phá 2: bỏ bước che khi ghi vết; vết không được chứa chuỗi gốc.
    - Phá 3 (nghi): đoạn đọc từ tệp và ngữ cảnh đi thẳng vào model, có qua lọc không.
    - Nguồn: B4:§6 mục 4 [mới nghi], B4:§5 luot.go:126 (LỖ), B1.

12. **L7.2, agent không được sửa cổng cho xanh; lệnh verify không tìm thấy là 2.** NÊN. MỘT PHẦN (`04:403`).
    - Đề: vòng "xong khi lệnh verify thoát 0". Băm tệp test và tệp lệnh verify trước và sau; đổi là không tính ĐẠT.
    - Phá 1: agent giả sửa tệp test cho xanh; phải bị chặn.
    - Phá 2: lệnh verify không tồn tại; phải ra 2 (không đo được), không ra FAIL.
    - Phá 3: `kill -9` giữa chừng, nhật ký vẫn đủ.
    - Nguồn: C3 Lab H, D3:§7 câu 4.

13. **L2.2 và L2.3, biên của RLS và đầu vào.** NÊN. MỘT PHẦN (`04:224-225` chỉ phá BYPASSRLS).
    - Phá 1: tắt `FORCE` rồi chạy bằng vai chủ bảng; ca cách ly phải đỏ.
    - Phá 2: tenant rỗng phải bị từ chối.
    - Phá 3: ký tự NUL, thiếu id hội thoại.
    - Nguồn: B3 P5, P11 (nghi); B1:§5 `tenantctx.go:23`, `ask.go:1623-1626` (LỖ: không test nào bắt).

14. **L6.1, thứ tự hoà điểm phải ổn định.** CÓ THỂ nhưng rẻ. THIẾU. Anh tự viết BM25 bằng Go; duyệt map trong Go ra thứ tự ngẫu nhiên.
    - Đề: 10 lần chạy cùng dữ liệu cho cùng danh sách, từng phần tử, từng thứ tự.
    - Phá: bỏ tiêu chí phụ khi hoà điểm; test đỏ.
    - Nguồn: C1 L1 (chủ repo quan sát 8 thứ tự khác nhau trong 10 lần). Chỗ "Go duyệt map ngẫu nhiên" là [SUY RA] của tôi, không có trong nguồn.

15. **L6.1, ngưỡng "biết im" phải sống sót khi đổi thang điểm.** CÓ THỂ. MỘT PHẦN (`04:353` chỉ bỏ ngưỡng). Làm được không cần embedding.
    - Đề: ngưỡng im theo điểm BM25 thô, rồi đổi sang thang đã chuẩn hoá.
    - Phá 1: cùng ngưỡng cũ, thang mới; ca âm hoặc ca dương phải đỏ.
    - Phá 2: không mục nào qua ngưỡng thì phải im, không nới ngưỡng.
    - Nguồn: C2 L2. [SUY RA]: bản không embedding là tôi sửa lại từ ca hai bộ xếp hạng BM25 và vector.

16. **L1.1 và L1.2, số kiểu Việt và float.** CÓ THỂ. MỘT PHẦN (`04:147` có "4k", "bốn ngàn", nhưng không có "4.000", "2 500").
    - Thêm ca: "bể 2 500 lít" và "DA 4.000L" (chấm nghìn).
    - Phá: tổng lít bằng `float64`; chỉ ra ca cộng sai.
    - Nguồn: A1 lab 1, 3.

17. **L5.1, đảo thứ tự nhãn trong prompt.** CÓ THỂ. THIẾU. Làm được qua subllm, không cần logprobs, không cần tải gì.
    - Đề: 30 câu 4 nhãn, hỏi hai lần với thứ tự nhãn đảo.
    - Phá: tăng lên 12 nhãn; số câu đổi nhãn phải tăng.
    - Nguồn: C4 lab 5. Bản gốc cần model nhỏ chạy tại máy để lấy xác suất; bản qua subllm chỉ đo "đổi nhãn", là [SUY RA] của tôi.

18. **L5.2, bài tổng hợp không cần model.** CÓ THỂ. THIẾU. Ngoài ra `04:316` nói "dựa trên điểm của B" nhưng subllm không có logprobs, nên điểm lấy từ đâu chưa được định nghĩa. Phải ghi rõ trong bài (tự khai độ tin hay tần suất lật qua k).
    - Đề: 1000 cặp (xác suất, đúng/sai) sinh bằng code. Chọn ngưỡng cho từng nhóm sao cho sai số trong phần tự động ≤ 10 %, kiểm trên nửa còn lại.
    - Phá: một nhóm chỉ có 6 mẫu thì cổng không được mở. Giữ nguyên p_top, tăng số phương án K từ 4 lên 40, xem độ tin đổi ra sao. Độ tin đúng bằng ngưỡng thì xử lý thế nào (biên).
    - Nguồn: C4 lab 1, 2, 3 (cả ba không cần model); B3 C4 (biên `<=`).

19. **L6.1 phần 0, tách Markdown thành đoạn không mất chữ.** CÓ THỂ. THIẾU. `grep chunk 04` ra 0 dòng; 04 dùng 40 đoạn có sẵn.
    - Đề: tách Markdown thành đoạn; tổng chữ của các đoạn cộng chữ "bỏ có khai báo" bằng chữ nguồn.
    - Phá 1: fence mở không đóng.
    - Phá 2: fence 4 dấu hoặc `~~~`.
    - Phá 3: bảng 60 hàng không lặp header ở nhóm hàng thứ hai.
    - Nguồn: C2 L1, C1 L3.

20. **L0.2, đột biến đáng tin.** CÓ THỂ. MỘT PHẦN (`04:516` ghi "có (làm tay)").
    - Đề: thủ tục sửa một dòng của anh phải phân biệt ba loại đỏ.
    - Phá: nền đã đỏ từ trước (không tính), chuỗi gốc xuất hiện hai lần (sửa sai chỗ), sửa xong không biên dịch (đỏ giả, không tính).
    - Gợi ý: dùng các ca "LỖ" của B1–B4 làm đề đột biến có sẵn, ví dụ đúng bằng trần (B4:fixtures.go:142-153), tenant rỗng, NUL.
    - Nguồn: A2 lab 7; B1–B4 các mục LỖ.

21. **L4.1, môi trường của server stdio.** CÓ THỂ. THIẾU.
    - Đề: host sinh tiến trình con cho server MCP.
    - Phá: server con in biến môi trường ra; khoá subllm trong `.env` không được lọt vào. Thêm: chữ `Instructions` từ server vào system prompt phải có nhãn nguồn.
    - Nguồn: D2a:§3c (dew chuyển nguyên `os.Environ()`, `Instructions` vào system prompt), C3 Lab E phá 2.

22. **L2.2, UNKNOWN phải có người nhặt.** CÓ THỂ. MỘT PHẦN (`04:218` hỏi "host báo gì" nhưng không có đối soát).
    - Đề: lệnh `reconcile` liệt kê mọi UNKNOWN và so với SQL.
    - Phá: gửi, giết kết nối, không gửi lại; đếm phiếu bằng SQL; còn UNKNOWN chưa ai xử lý thì báo đỏ.
    - Nguồn: D2a:#4 (EAIS không có đường đối soát, nghi).

23. **L3.1, tóm tắt khi đầy ngữ cảnh.** CÓ THỂ. THIẾU.
    - Đề: cửa sổ giả 2000 token; khi gần đầy thì tóm tắt rồi làm tiếp.
    - Phá: tóm tắt trả rỗng thì không được mất lịch sử; model làm lại từ đầu sau mỗi lần tóm tắt thì phải có trần.
    - Nguồn: C3 Lab F.

24. **L3.2, gọi lại cùng `message_id` không chạy lại model.** CÓ THỂ. THIẾU.
    - Đề: gọi lại cùng `message_id` trả câu đã lưu.
    - Phá: gọi hai lần; đếm số lời gọi model, phải là một.
    - Nguồn: D1:H7 (nghi, EAIS chưa chặn ở tầng ask; `answer` có).

25. **L3.2, người khác đọc vết của nhau và lệnh đọc vết.** CÓ THỂ. THIẾU.
    - Phá: tenant B đọc `trace` của tenant A phải ra 404.
    - Nguồn: B3 E2, E5.

## 2. Việc phải đóng vào cổng L6.3 hoặc L8

Chưa có mục nào làm được với subllm. Cần tải thì **báo trước, hỏi trước**; mọi con số dung lượng dưới đây là của nguồn hoặc [SUY RA], chưa đo.

- **L6.3**
  - C1 L2 (vector đúng dạng, đúng chiều): cần Postgres có extension pgvector. Dùng vector sinh bằng code, không cần model nhúng. Cần: image Postgres có pgvector. Tên và dung lượng chưa đo. Hỏi trước khi tải.
  - C1 L6 (50 chunk cạnh 50.000 chunk, `EXPLAIN`, `iterative_scan`): cần Postgres có pgvector và dữ liệu giả. Nguồn tự ghi là diện nghi, chưa chứng minh (C1:§4 L6).
  - C1 L7 (mã chưa từng chạy: giả Retriever rồi nối DB và nhà cung cấp thật): bước "nhà cung cấp thật" cần embedding. Bước giả thì làm được ngay.
  - C2 L2 bản thật (reranker có thang [-10, +10]): cần model rerank chạy tại máy. Bản dùng hai bộ xếp hạng từ khoá đã nằm ở mục #15.
  - Điều kiện mở (`04:375`) giữ nguyên: L6.1 để lại ít nhất 3 câu trượt có tên.
- **L8**
  - C4 lab 4 và C5 lab 4 (hỏi lặp một câu nhãn đóng, đo lật quanh ngưỡng 0,5): cần xác suất nhãn, tức logprobs hoặc model chạy tại máy.
  - C4 lab 5 bản gốc và lab 6 (decision model từ số 0): model instruct khoảng 0,5 tỉ tham số, khoảng 1 GB nếu bf16 [SUY RA]; thư viện `torch>=2.1`, `transformers>=4.51`, `accelerate>=0.30` (open-alternative-jev/pyproject.toml:21). Phương án khác: ba checkpoint Laya khoảng 2,3 GB tổng; Kev-0.8B không ghi dung lượng, GPU 4 GB đủ để huấn luyện.
  - Các bài này cần Python. Roadmap đang chốt Go 1.22, nên phải báo trước và nhận xét rõ là ngoài ràng buộc Go.
  - A4 L6, L7, L8: cùng điều kiện, thêm huấn luyện hoặc fine-tune.

## 3. Đã có sẵn trong 04, không cần thêm

- Trần bước và A,B,A,B: `04:246-253`. Ghi chú: dew chỉ bắt khi một chữ ký lặp quá 5 lần trong cửa sổ 10, nên A,B,A,B lọt (D3:H7). Phép phá `04:253` đã đòi bắt nó, nên đúng.
- Sai thước đo và nhánh nền: `04:131-139`, L1.1, L1.2, L5.1.
- Chống trùng, COMMIT, UNKNOWN, RLS BYPASSRLS: L2.2.
- Tenant từ danh tính: L2.3. Cổng AST cho vai model: L5.3 (có hai chỗ hở EAIS tự khai: không soát kết quả hàm dựng được đem đi đâu, và không chặn chuỗi ghép từng mảnh, `cmd/eais/unit_test.go:207-208`).
- Cùng nửa bộ để chọn ngưỡng và kiểm: L5.2. Người chấm cùng họ và lý lẽ của người làm: L7.2.

## 4. Không kiểm được

- Chưa chạy mã hay test nào. Mọi "phải đỏ" là suy ra từ tên test và đọc mã trong báo cáo.
- Hành vi deny của harness anh đang cài với đường Bash: chưa biết (#4). Hook fail-open đã xác nhận ở dew (D2a) chứ chưa xác nhận ở harness anh dùng.
- Mục #14 (map ngẫu nhiên) và #15, #17 (bản không embedding, bản qua subllm) là suy ra của tôi, không có sẵn trong nguồn.
- Các mục B2, B3 gắn nhãn "LỖ" là grep=0, chưa phải kết luận "thiếu test" (B2:278 tự cảnh báo).
- Chưa mở lại mã EAIS trong git. Các số `tệp:dòng` của EAIS lấy qua báo cáo, đã đối chiếu với cả B và D khi có hai nguồn.
- Chưa đọc sâu A3 (6 repo, phần lớn từ tài liệu), nên lab L12–L15 của A3 (đa tài khoản, bộ nhớ agent, hàng đợi lease) bị bỏ qua. Lab webhook của A2 (cầu chat) bỏ theo chủ đề chốt.

### Critical Files for Implementation
- /home/luannt/application/notes/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/notes/lo-luyen/bao-cao-agent/D3-ban-chat-agent-kiem-chung.md
- /home/luannt/application/notes/lo-luyen/bao-cao-agent/D1-ban-chat-vong-boc-sat.md
- /home/luannt/application/notes/lo-luyen/bao-cao-agent/C3-dew-fantasy-duong-chinh.md
- /home/luannt/application/notes/lo-luyen/bao-cao-agent/D4-ban-chat-kien-truc-van-hanh.md
