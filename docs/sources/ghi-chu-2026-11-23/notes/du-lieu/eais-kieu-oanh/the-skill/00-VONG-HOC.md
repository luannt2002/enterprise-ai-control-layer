# Vòng học + quy trình chuẩn hoá tri thức dùng lại cho khách sau

> **Nguồn:** AUDIT-USE-CASE §6–7 (phương án E'), B2 §4 (thứ tự E, cổng phá thử), B3 §2.8, §6.6 (cách đo: câu phủ định, tách precision / accuracy), B4 D4–D6 (thước đo nhiễm bẩn, thời gian của khách), AUDIT-NHOM-TAM §4 (điểm mù vận hành), CLAUDE.md của chủ dự án (đo sản lượng, người chấm ≠ người làm).
> **Phiên bản:** 0.1.0 (30/10/2026) · **Trạng thái:** `draft` — **chỉ thiết kế trên giấy, chưa có mã**. Mọi con số "mục tiêu" để chủ dự án / khách chốt.

## Phần A — Vòng học của tenant này

### A1. Cái gì vào hàng chờ
| Mã | Sự kiện | Phát hiện bằng gì (hiện có / cần thêm) | Câu thật minh hoạ |
|---|---|---|---|
| H1 | Bot trả "chưa tìm thấy" / ngoài phạm vi / nhãn kiến thức chung | kết cục EAIS `INSUFFICIENT_EVIDENCE`, `OUT_OF_SCOPE`, nhánh dự phòng của cầu (có trong log cầu) | G202, G229 (kho CÓ mà bot nói không có) |
| H2 | Khách **sửa / nhấn lại / phàn nàn** | chưa có máy phát hiện chắc; đề xuất: người duyệt đánh dấu tay khi đọc log tuần; gợi ý bằng từ ("không phải", "đừng", "sai", "ai mượn", câu mở bằng "Đúng là … nhưng") | G241, G258, G381 |
| H3 | Câu **có ảnh** (hoặc trỏ tới ảnh: "như hình trên", "hiện tượng này") | tin ảnh trong DB chat; cầu đã có mẫu nhận câu trỏ ảnh | C4, G263, G377, G379 |
| H4 | Hỏi **mã chưa có TDS**, hoặc nguồn mâu thuẫn (P5), hoặc S9 chặn | tra mã trong câu với `tds-facts.yaml` + `thieu_tds`; cảnh báo S9 trong vết | C2 (T688), C5 (CTD-6082) |
| H5 | Khách gửi tài liệu mới | tay | đợt 32 tệp ngày 30/10 |

**Mỗi mục ghi:** mã mục · thời gian · phòng · mã người gửi (không tên) · câu · câu trả lời đã giao · đường (KHO / dự phòng / ảnh) · lý do H1–H5 · trace · trạng thái (`moi` / `da_xem` / `da_xu_ly` / `bo`) · quyết định · đích.
**Lưu ở đâu:** ngoài repo, trong GÓI (dữ liệu công ty). Ai đọc: chủ dự án + khách.
**Điều kiện tiên quyết (chưa có):** log cầu và vết EAIS phải **bền** — hiện nằm ở `/tmp` và Postgres tmpfs, mất khi khởi động lại (AUDIT-NHOM-TAM §3 "Vận hành"). Không đếm được = coi như đang hỏng.

### A2. Ai duyệt, bao lâu
1. **Agent (ngoài giờ chạy)** gom hàng chờ tuần, bỏ trùng, gợi ý đích + bản nháp sửa (`status: draft`). Agent **không** duyệt, không tự chấm.
2. **Chủ dự án** lọc: giữ ≤ 10 mục / tuần cho khách (mục tiêu, chưa chốt); quyết các mục về mã / vận hành.
3. **Khách** duyệt phần kỹ thuật: ký đáp án câu vàng, duyệt ghi chú tri thức, xác nhận SUA-KHO. Số phút / tuần: **chưa biết — xin khách** (README việc chờ 4). Đo thời gian thật ngay lượt đầu.

### A3. Mỗi mục đi đâu
| Nếu mục là… | Đích | Cổng trước khi nạp |
|---|---|---|
| thiếu số liệu một nguyên liệu | xin TDS / SDS → `dataset/tds/tds-facts.yaml` | `kiem-tds.py` rc=0; ảnh thì đọc 2 lượt, lệch = 0 |
| kiến thức nghề sai / thiếu | ghi chú tri thức tiếng Việt (`draft` → khách `approved`) | có nguồn + trang; nếu soạn từ sách: **qua cổng pháp lý trước** (AUDIT-USE-CASE §5) |
| bot làm sai cách (né tránh, hỏi thiếu, bịa, xin dữ liệu vào nhóm, mù ảnh) | sửa thẻ `skills/*.md` hoặc `role/LOI-DAN-v*.txt` (tăng phiên bản) | đo lại trên câu vàng, không tụt câu nào theo tên |
| câu đáng đo | `dataset/cau-vang/khung.json` (đáp án `null`) | khách ký mới thành khoá |
| lỗi dữ liệu trong kho | `dataset/SUA-KHO.md` | khách xác nhận |
| từ khách dùng mà từ điển chưa có | `dataset/tu-dien-vi-en.yaml` | khách duyệt nghĩa |
| lỗi mã (truy hồi, phân loại S4, lịch sử, cầu) | phiếu việc EAIS (repo, không phải tenant) | theo quy trình repo |
| xã giao / trùng / ngoài phạm vi | bỏ (ghi lý do) | — |

### A4. Chỉ số (trên bộ câu vàng **khách đã ký**, chấm mù)
- **Đúng / sai / từ chối-hỏi lại** tách riêng, theo 5 loại thẻ. Không đếm "có trả lời".
- **Sai nghiêm trọng = 0:** bịa số / mã, sai liều, sai an toàn, gọi MFFT là Tg, gán TDS sai mã.
- **Bảng TDS:** đúng tuyệt đối (mã + chỉ tiêu + giá trị + đơn vị + cơ sở %) / số câu tra; "TDS không ghi" trả đúng.
- **Câu ảnh:** mô tả đúng hình thái + hỏi đúng dữ kiện (không chấm nguyên nhân chốt từ ảnh).
- **Độ phủ thước đo:** số câu vàng đã ký / tổng (hiện 0 / 23).
- **Sản lượng vòng học:** mục mới / tuần · tỉ lệ được xử lý · tuổi mục chưa xử · phút khách bỏ ra / tuần.
- **Bộ giữ lại:** câu mới của khách sau ngày đóng băng, không ai xem trước khi chạy (thư mục `holdout/` đã có — tôi không đọc).

### A5. Nhịp tuần và cổng bật
gom (agent) → lọc (chủ dự án) → duyệt (khách) → nạp → chạy câu vàng + bộ giữ lại → **so theo tên câu** với tuần trước → bật nếu: không câu nào từ đúng thành sai, sai nghiêm trọng = 0. Phá thử mỗi cổng ít nhất một lần (vd sửa một số trong bảng TDS ⇒ câu tra phải đổi theo hoặc bị chặn).

### A6. Hạn chế đã biết (không chữa được bằng vòng học)
Lượt KHO không vào lịch sử lượt sau; ảnh không đi qua payload; cả nhóm chung một token vai; log không bền. Đây là việc của mã, phải làm trước hoặc song song.

## Phần B — QUY TRÌNH chuẩn hoá dùng lại cho khách khác

| # | Bước | Việc | Đầu ra | Cổng (bằng chứng phải có) | Bẫy đã gặp ở khách này |
|---|---|---|---|---|---|
| 1 | **Nhận** | ghi đồng ý theo **chủ dữ liệu** (công ty, không chỉ người gửi), từng luồng (trên máy / gửi model / bên thứ ba) | biên bản đồng ý | khách ký; mọi luồng ra ngoài có tên | đồng ý gốc "chỉ trên máy" bị đổi mà khách chưa biết |
| 2 | **Kiểm kê** | `file`, `pdfinfo`, `pdffonts`, `md5sum`, đọc trang đầu từng tệp; xếp loại theo NỘI DUNG, không theo tên | bảng kiểm kê | đếm loại khớp sau khi mở từng tệp | tên tệp sai (Word đổi đuôi PDF; "MT-902" chứa MT-822; sách tiếng Anh tên tiếng Việt; 2 bản trùng md5); tên tệp NFD ⇒ ACL rỗng |
| 3 | **Trích** | PDF có lớp chữ: `pdftotext` thường + `-layout`; bảng 2 cột: đối chiếu ảnh trang (`pdftoppm`); ảnh: đọc tay 2 lượt | chữ trích + ảnh trang (nháp) | mỗi giá trị tìm thấy trong chữ của đúng trang (`kiem-tds.py`) | 2 cột trộn câu; chữ ghép "ﬁ"; gạch mềm; ảnh không lớp chữ (OCR chưa có) |
| 4 | **Chuẩn hoá** | bảng fact có `authority`, `co_so_pct`, `loai` (điển hình / quy cách / định hướng), trang, tệp; khoá = mã TRONG tệp; từ điển thuật ngữ | `tds-facts.yaml`, `tu-dien-vi-en.yaml` | phá thử checker (sửa 1 số ⇒ đỏ) | cơ sở % khác nhau giữa TDS; "SPECIFICATION" mâu thuẫn "typical"; SDS tự mâu thuẫn |
| 5 | **Phân loại** | xếp câu thật vào 5 loại thẻ; đếm lệch mẫu | khung câu vàng | mỗi câu có nguồn nguyên văn | câu thật lệch về kiến thức nghề; ít câu tra TDS |
| 6 | **Duyệt** | khách ký đáp án, duyệt ghi chú, xác nhận lỗi kho | đáp án ký, SUA-KHO đóng | chữ ký + ngày | "đáp án chuyên gia" thật ra do agent soạn; tài liệu của khách sai thuật ngữ (Tg ↔ MFFT) |
| 7 | **Nạp** | chỉ thứ đã duyệt; sách chỉ sau cổng pháp lý | kho / pack phiên bản mới | phiên bản + hash dữ liệu | sách có dấu bản lậu / cấm lưu trữ điện tử |
| 8 | **Đo** | chấm mù trên câu vàng ký + bộ giữ lại; tách đúng / sai / từ chối | bảng điểm theo tên câu | người chấm ≠ người làm | khoá chấm mã hoá lỗi dữ liệu (8 khoá Tg) |
| 9 | **Bật** | bật theo phòng / vai sau khi đo không tụt | cấu hình | quyền theo người, không một token cho cả nhóm | định tuyến sai phòng; cả nhóm đọc được tài liệu mật |
| 10 | **Vòng học** | Phần A | hàng chờ tuần | đo sản lượng, không đo hoạt động | log ở `/tmp` mất khi khởi động lại |

**Phần dùng chung mọi khách** (lõi): checker bảng fact, khung câu vàng, quy trình 10 bước, cấu trúc 5 thẻ (khuôn + cấm). **Phần riêng từng khách** (pack): nội dung thẻ, lời dặn nghề, bảng TDS, từ điển, câu vàng.
