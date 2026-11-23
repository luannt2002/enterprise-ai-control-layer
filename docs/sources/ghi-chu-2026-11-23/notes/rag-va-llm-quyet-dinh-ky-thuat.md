# RAG và LLM: các quyết định kỹ thuật, có số đo

> Chắt lọc 18/11/2026 từ: audit RAG của EAIS (10–11/2026), audit ragbot v1/v2, thí nghiệm Jev, nghiên cứu agentic RAG. Số là số ghi trong tài liệu gốc. Nguồn: `00-MUC-LUC.md`.

## 1. Vì sao một hệ RAG 130 nghìn dòng thất bại (ragbot v1)

**Gốc: chưa bao giờ đo được đúng sai trên một việc có người dùng thật.** Không phải vì thiếu kỹ thuật. Một dòng: "bộ sưu tập kỹ thuật RAG, không phải sản phẩm giải một việc".

**Dấu hiệu**
- 2.012 trace có model thật, nhưng chỉ từ 3 bot test; 425 câu khác nhau, có câu lặp 118 lần.
- Lưu lượng thật duy nhất là 1.869 request trên DB dev (01–14/07), rồi dừng hẳn.
- 42/55 kế hoạch được viết trước ảnh chụp DB dev.
- `src/` 129.785 dòng, `tests/` 157.774 dòng; 6.495 unit test nhưng không CI nào chạy cả bộ.
- Commit cuối +10.971 dòng, trong đó `src/` chỉ +94.

**Thước đo hỏng ở 4 chỗ**
1. RAGAS chấm trên ngữ cảnh VÀNG, không chấm thứ bot thật lấy về.
2. NaN bị kẹp thành 1.0.
3. HTTP 429/5xx bị tính là câu sai: 26 % câu golden; điểm nhảy 0 % → 86 % trong 2 giờ.
4. Tài liệu ghi "HALLU=0" trong khi tệp verdict của chính repo ghi 12/200.

Thêm vào đó, golden set hỏi Thông tư 09/2020 của Bộ GTVT trong khi corpus là Thông tư 09/2020 của NHNN.

**Lỗi P0**
- Đường tắt "chunk giả" điểm 1.0, không nguồn, chiếm 1.224/2.012 lượt thật (61 %).
- Bước làm sạch xoá mọi dòng lặp ≥ 3 lần và ngắn < 100 ký tự, nên mất header bảng.
- Lọc quyền `access_groups` không có tác dụng.
- Đổi embedding thì vector bị đặt về NULL, có thể NULL vĩnh viễn.
- Nén prompt 500 ký tự trên chunk 1.024 ký tự, nên mất đuôi.
- App kết nối DB bằng superuser, nên RLS vô tác dụng.

**Bảy nguyên nhân gốc**
1. Không có việc nào có người nghiệm thu.
2. Không đo được đúng sai.
3. Làm rộng trước, sâu sau.
4. Xây xong là báo xong, dù tính năng đang tắt.
5. Không đo trần cứng trước: gateway p50 7,9 s; khi lỗi 5xx thì p95 110 s; pipeline cắt ở 60 s.
6. Nền an ninh hổng.
7. Hỏng âm thầm.

## 2. Thiết kế RAG đúng: 4 luồng

Bốn luồng: nạp · hỏi · đo · vận hành vòng đời.

**Luồng nạp**

| Bước | Việc |
|---|---|
| A | ĐĂNG KÝ trước khi đọc chữ nào: tenant, chủ sở hữu, mã và phiên bản, trạng thái, hiệu lực, ACL |
| B | đọc rồi đo độ phủ; rỗng hoặc thấp thì cách ly |
| C | chuẩn hoá NFC, trừ dòng bảng và heading |
| D | nhận cấu trúc |
| E | cắt theo cấu trúc, rồi kiểm bất biến: liền mạch, phủ hết, không cắt ngang khối nguyên |
| F | làm giàu chunk, CHỈ khi đo thấy cần |
| G | chỉ mục kép; lưu tên model và số chiều ngay cạnh từng vector |
| H | ID tất định, upsert trong một transaction |
| I | so số chunk đã nhúng với số chunk sinh ra; thiếu thì tài liệu là FAILED |

**Phân vai:** LLM làm ngôn ngữ · model nhỏ làm vector và xếp hạng · phần mềm giữ sự thật, quyền, số, trạng thái. Lọc tenant, quyền, phiên bản luôn là việc của phần mềm.

**Roadmap theo nấc RAG-0 → RAG-8**, mỗi nấc có cổng ra đo được. RAG-0 (chọn việc, dựng bộ ca, đo baseline) làm trước mọi dòng code.

**ragbot v2: thứ đáng mang sang**
- model tự viết truy vấn qua tool-calling, có "trang tiếp";
- vòng đo `info_gap` trên lưu lượng thật;
- giám khảo LLM có mã hậu kiểm;
- Sheet: 1 dòng = 1 đoạn "Cột: giá trị";
- chặn lộ prompt bằng cách tất định;
- câu báo tác dụng phụ do server viết, không do model;
- lấy dư ×4 rồi khử trùng.

**ragbot v2: thứ sai**
- điểm `ILIKE` cộng thẳng vào cosine: câu 10 từ được cộng tới +1,5; "em" khớp "kem";
- không có nháp hay phiên bản;
- không lưu model cho từng đoạn.

## 3. Cắt tài liệu (chunking) và mã nguồn mở

- **Chưa nơi nào chứng minh cắt thích ứng thắng cắt cố định.** Nên lấy ý của các dự án (khối nguyên, đường dẫn mục, kiểm sau khi cắt), không lấy bộ chọn của chúng.
- **KHÔNG tích hợp mã AdapChunk-App:** không có LICENSE, kéo theo PyMuPDF (AGPL), không có số đo nào.
- **Port thuật toán split-then-merge của Ekimetrics (MIT) sang Go.** Ekimetrics tự chọn metric rồi tự chấm trên chính metric đó, và chỉ hơn +0,39 pp.
- **Giữ:** vector trong Postgres, cosine tính trong Go. Đo 22–115 ms ở 1k–5k tài liệu.

**Bảy nguyên lý**
1. Đúng trước, thông minh sau.
2. Ranh giới mạnh nhất nằm gần cỡ đích.
3. Metric nội tại là CỔNG, không phải MỤC TIÊU.
4. Quyết định tất định; lý do đi theo dữ liệu.
5. Bằng chứng ≠ ứng viên.
6. Không fallback âm thầm.
7. Mỗi thành phần thêm vào phải có giả thuyết, có số, có đường lui.

## 4. "Biết im": khi nào không trả lời

- **Đây là phán đoán NGHĨA, ngưỡng điểm không làm được.** Điểm từ khoá của câu bẫy (8,3–23,4) chồng lên điểm của câu đúng (4,8–48,3). Cái thiếu là `evidence_sufficiency`.
- **Ngưỡng xếp lại 0,19** chặn được 7/12 câu ngoài chủ đề. Nhưng câu hỏi về một mục không tồn tại thì dao động quanh ngưỡng giữa hai lần chạy (0,212 ↔ 0,179).
  - Cách chữa: thêm `missingSections` tất định. Kết quả: 0/94 chặn oan, 18 đột biến đều bị bắt.
- **Router không biết** rằng "tham chiếu tới một mục có thật" là tín hiệu tri thức.
- **Thiếu ≠ rỗng:** nạp thiếu tệp thì bị xoá im lặng.
- **Bộ phát triển tự sinh có ≥ 14/80 nhãn sai** (75 % ở bộ phát triển, 53 % ở bộ độc lập). Wiring của bộ đo dựng tay cũng khác wiring của app.
- **Chốt chặn quyết theo LOẠI câu**, không theo hình thức chữ (`eais-1` §4).

## 5. Model quyết định có "tất định" không (thí nghiệm Jev, 24/10)

**Jev là gì:** model quyết định zero-shot, chọn trong một tập đáp án đóng, kèm xác suất.
- "Đóng" thì đúng.
- "Tất định" thì sai: cùng một câu, xác suất dao động 0,43–0,53, cắt qua ngưỡng 0,5; có 3 lần lật trên 132 câu.
- "100 %" chỉ đạt trên 30 task tổng hợp chạy một lần; task thật đạt 54–100 %.

**Đo trong EAIS:** 64 câu, soạn mù, khoá băm trước, mỗi phương án chạy một lần.

| Chỗ thử | Kết quả | Phán quyết |
|---|---|---|
| Router S4 | luật tất định B1: 23/30, 0 lời gọi model; Jev 24/30; B1 rồi Jev 25/30 | STOP: không đạt cổng giảm ≥ 30 % lỗi |
| Jev thay rerank | rerank 31/36, Jev 27/36 | REJECT |
| Jev bổ sung cho rerank | chặn 8/8 câu lọt, nhưng loại oan 6 câu, cả 6 là câu hai ý | chỉ chạy bóng |

**Phát hiện đắt hơn cả Jev:** 12/16 vai trong ACL của kho không có trong `policy.yaml`. Lỗi ở cấu hình, không ở model.

**Bài học**
- Phần tất định nằm ở code bọc quanh model: ngưỡng do app giữ; 3 vùng (chặn / cho qua / chuyển người); lỗi thì lùi về đường tất định.
- Confidence ≠ correctness: một model nói 0,90 trong khi model khác hỏi cùng ý chỉ 0,63.

## 6. Agentic RAG (05/11)

**Định nghĩa:** workflow = code quyết bước; agent = LLM quyết bước.

**Nghiên cứu ngoài (59 nguồn)**
- Agentic thắng ở câu đa bước: FRAMES 0,408 → 0,66; BrowseComp 1,9 % → 51,5 %.
- Cái giá: 2,7–3,9× token, trễ khoảng 1,5×.
- Agent chỉ bằng prompt trên model 7B có thể THUA RAG thường: 0,206–0,239 so với 0,304.
- Tiêm lệnh: 5 đoạn độc cho tỉ lệ thành công khoảng 90 %; ở nhiệt độ 0 vẫn có 80/1.000 bản khác nhau.
- Sáu khuôn chống tiêm lệnh: Action-Selector, Plan-Then-Execute, Map-Reduce, Dual LLM, Code-Then-Execute, Context-Minimization.

**Quyết định cho EAIS:** agentic đứng TRÊN RAG thuần; dùng lại `KnowledgeRetriever` làm tool; đi theo nấc:

| Nấc | Nội dung |
|---|---|
| 0 | đồ có sẵn + sửa S4/S5 |
| 1 | router |
| 2 | vòng sửa có trần (chấm đoạn TẤT ĐỊNH) |
| 3 | RAG-8 |

Khoá bằng pack `retrieval_mode`. Hôm đó CHƯA đủ điều kiện mở RAG-8. Nhu cầu của ca KO là *chế độ trả lời*, không phải agentic.

## 7. Memory cho bot của khách (học từ dew)

- **Mang sang:**
  - `USER.md` do người viết, ≤ 2 KB;
  - `MEMORY.md`: một mục một bài học, có nguồn, có ngày;
  - trần byte;
  - nhãn nguồn;
  - sha của hồ sơ ghi vào vết;
  - có ca kiểm.
- **KHÔNG mang:** tự tóm tắt bằng LLM, recall bằng vector, lưu bền nguyên văn tin nhắn.
- **Câu quyết:** phòng chat của khách có người ngoài, nên hồ sơ chỉ được chứa những gì nói được trước cả nhóm.
