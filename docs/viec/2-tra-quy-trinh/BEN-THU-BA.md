# Bên thứ ba của nhánh RAG — cái gì cần, khi nào, ổn định tới đâu, cần chủ dự án quyết gì

> **Viết cho:** chủ dự án — mọi thứ phụ thuộc bên ngoài (dịch vụ, model, API, phần mềm cài thêm) phải được nêu ở đây TRƯỚC khi
> dùng. **Cập nhật:** 24/10/2026. Tài liệu này KHÔNG nêu tên nhà cung cấp, endpoint hay model: code chỉ biết GIAO THỨC, nhà cung
> cấp cụ thể nằm trong `.env` của máy chạy (bị git chặn; khuôn: `.env.example`). Giá và hạn mức: tra lúc chọn, không lấy số ở đây.

## 1. Hiện trạng (đo bằng lệnh, 23/10)

- **Ứng dụng (`cmd/eais`) vẫn không gọi dịch vụ bên ngoài nào**: model gắn cứng là model giả tất định; truy hồi chỉ từ khoá. Luật chi
  tiền (`docs/PROMPT-BUILD-EAIS.md` §9.3) và test cổng `TestKhongCoDuongGoiModelThat` giữ điều đó — mở là quyết định của chủ dự án
  (ghi ở `CHO`), không lẻn qua một cờ.
- **Động cơ đã có trong code, mặc định TẮT**, bật bằng biến môi trường:

| Vai trò | Giao thức | Mã | Bật bằng |
|---|---|---|---|
| LLM sinh câu trả lời (S8) | chat completions | `intelligence/models/chat.go` | `EAIS_MODEL_PROVIDER=chat_completions` + `EAIS_MODEL_*` |
| Embedding (truy hồi lai) | `/embeddings` | `intelligence/models/embed.go`, `intelligence/rag/semantic.go`, bảng `document_vectors` (0008) | `EAIS_EMBED_*`; trong **ứng dụng** chỉ khi pack bật `hybrid_retrieval: true` (D-RAG-09): serve nhúng phần thiếu lúc khởi động, ingest nhúng sau khi nạp; cổng `TestKhongCoDuongGoiModelThat` nới đúng vai EMBED. Dữ liệu ra ngoài: chữ mọi đoạn tài liệu đã duyệt của tenant + câu hỏi |
| Rerank (xếp lại nhóm đầu) | `/rerank` | `intelligence/models/embed.go` | `EAIS_RERANK_*`; trong ứng dụng chỉ khi đường lai bật (dòng trên). Dữ liệu ra ngoài: câu hỏi + các đoạn ứng viên người hỏi được đọc |
| LLM sinh câu trả lời (S8) trong **ứng dụng** | chat completions | `intelligence/models` (hàm dựng từ vai ANSWER) + `cmd/eais` (`answerFallback`) | `EAIS_ANSWER_*` + pack bật `answer_model: true` (kèm mẫu `<mẫu>_model` cho mọi ý định tri thức) (D-RAG-08), chỉ lệnh `serve`; model lỗi hay trả bản nháp sai khuôn ⇒ lượt đó trích nguyên văn; chỉ đường có bằng chứng tài liệu (đường LLM thuần chưa có); cổng `TestKhongCoDuongGoiModelThat` chỉ nới đúng vai này. Dữ liệu ra ngoài: câu hỏi + đoạn người hỏi được đọc. Chỉ lượt route RAG thuần gửi đi; câu hỏi gửi đi có thể là câu ĐÃ VIẾT LẠI khi bật lớp viết lại (`EAIS_REWRITE_*`). Câu HYBRID (có vế số liệu) KHÔNG gọi model — phần tài liệu trích nguyên văn. Câu hỏi (dạng người gõ hoặc dạng đã chuẩn hoá) mang chuỗi mà `traces.Sanitize` nhận ra (danh sách mẫu, xem "Giới hạn đã biết" trong `observability/traces/sanitize.go` — bí mật ngoài các mẫu đó không bị bắt) KHÔNG gửi ra ngoài — lượt đó trích nguyên văn, như lớp viết lại. Đoạn bằng chứng gửi kèm KHÔNG được kiểm bí mật |
| Viết lại câu hỏi nối tiếp (đầu luồng hỏi, trước phân loại / truy hồi) | chat completions | `intelligence/models` (hàm dựng từ vai REWRITE) + `core/pipeline` (`Deps.Rewriter`, `Deps.History`) | `EAIS_REWRITE_*`; ứng dụng đã nối (D-RAG-06), chỉ cho pack bật `knowledge_fallback`; cổng `TestKhongCoDuongGoiModelThat` chỉ nới đúng vai này |

  Đường dùng chúng hôm nay: `evals/rag/dong_co_that_test.go` (bật bằng `EAIS_RAG_DONG_CO=1`) — cùng PG, cùng chỉ mục, cùng pipeline
  S0–S10 như ứng dụng, chỉ khác chỗ dựng.
- Mã khác gửi HTTP ra ngoài: gateway kiểu Messages có sẵn của team (`intelligence/models/messages.go`, công cụ benchmark G7).
- Chương trình ngoài chạy trên máy: `pdftotext` (đọc PDF chữ cho nạp báo cáo); `git` (g7run). Thư viện Go: `pgx`, `yaml`. Ảnh
  Docker: `postgres:17` ghim băm. Vector là mảng `real[]` thường — không cần phần mở rộng nào của PG.

## 1b. Kiểm 24/10 (một lời gọi tối thiểu, dữ liệu giả lập)

- Embedding + rerank:
  - 5 khoá được cấp, 4 khoá trả 403 "hết số dư";
  - 1 khoá chạy cả hai, đã đặt vào `.env`.
- Model quyết định: 200, 0,5 s; trường `model` trả đúng mã phiên bản đã ghim.
- Embedding thứ ba (bậc miễn phí): khoá hợp lệ, nhúng thử 200.
  - Bậc miễn phí dùng dữ liệu gửi lên để cải thiện sản phẩm ⇒ chỉ dữ liệu giả lập / công khai.
- LLM qua proxy trên máy của chủ dự án: không gọi thử (không đụng proxy của người khác).

## 2. Độ ổn định đo được của các dịch vụ đang thử (23/10)

Dữ liệu gửi đi: CHỈ bộ S7 giả lập và một văn bản pháp quy công khai.

| Vai trò | Chất lượng đo được | Ổn định đo được | Kết luận |
|---|---|---|---|
| LLM | S7 độc lập: dẫn đúng 90/90, từ chối đúng 14/14 câu không có đáp án, 0 từ chối nhầm. Văn bản pháp quy (23 câu có đáp án / 7 câu bẫy): 15/23 chứa đáp án, chặn 6/7 bẫy, từ chối nhầm 4 | 136 lượt gọi, **0 lỗi**; trễ trung vị 1,7 s, lớn nhất 10,9 s | Ổn để thử. Dịch vụ đang dùng đi qua tài khoản cá nhân, không phải API chính thức, không cam kết dịch vụ |
| Rerank | S7 độc lập top-3 90/92; văn bản pháp quy top-3 11/23; ngưỡng "biết im" chọn trên S7 phát triển chặn 6/7 bẫy, 0 chặn nhầm | 177 lượt gọi, **0 lỗi, 0 lần thử lại** | Ổn nhất. Giới hạn: hạn mức token miễn phí — ~30 đoạn mỗi câu (số token mỗi câu: chưa đo) |
| Embedding — API thứ nhất (bậc miễn phí) | S7 phát triển 36/36 (cả API riêng lẫn `/embeddings` chuẩn), S7 độc lập 91/92 (API riêng, đo bằng script) | **Không ổn**: tính hạn mức theo từng chữ; 3 lượt nhúng chết (lượt qua code Go: 429 suốt 10 lần thử, 758 s, chưa nhúng xong 73 chữ); gọi lẻ thì qua | **Đã thay** (23/10 tối). Bậc miễn phí còn dùng dữ liệu gửi lên để cải thiện sản phẩm. **30/10 dùng lại bằng khoá trả phí** (D-RAG-09): lô ≤ 100 chữ, vượt ~100 chữ / phút vẫn 429 (đo bằng câu tự viết); chất lượng qua code Go: CHƯA ĐO |
| Embedding — API thứ hai (dùng tới 30/10, có tách kiểu câu hỏi / đoạn) | Qua code Go, đường lai + rerank + ngưỡng: S7 phát triển top-3 34/36; **S7 độc lập 83/92, 0/14 câu không có đáp án nhận đoạn**, 0 lọt quyền ⇒ dòng S7 ĐẠT; văn bản pháp quy 14/19 | nhúng 73 chữ 2 s, 94 chữ 2 s, 612 chữ 15 s; **0 lỗi** trong 3 lượt | Ổn. Giới hạn: hạn mức token miễn phí dùng chung với rerank (chưa đo số token đã tiêu) |

## 3. Danh sách

| # | Thành phần | Dùng cho | Trạng thái | Mở khi nào (bằng chứng) | Chủ dự án phải quyết / cung cấp | Dữ liệu ra ngoài? |
|---|---|---|---|---|---|---|
| 1 | **LLM sinh câu trả lời** (S8) | diễn đạt câu trả lời từ đoạn đã truy hồi | adapter có + test máy chủ giả; đo thật qua lệnh đo | ứng dụng: khi CỔNG TRƯỚC AI đạt + chủ dự án cho phép (§9.3) | nhà cung cấp + model; khoá (ngoài repo); ngân sách lượt; **chính sách gửi tài liệu ra ngoài** | **CÓ**: câu hỏi + đoạn tài liệu |
| 2 | **Embedding** | tìm theo nghĩa khi người hỏi dùng chữ khác tài liệu | adapter + truy hồi lai + bảng vector có; đo thật qua lệnh đo; ứng dụng: theo pack `hybrid_retrieval` (D-RAG-09, 30/10) | bằng chứng: 6/36 câu S7 phát triển trượt vì đồng nghĩa ở đường từ khoá; chỉ vector (đo bằng script) 36/36 | API trả tiền hay model chạy trên máy (khi kho thật lớn, bậc miễn phí không đủ thông lượng); đổi model ⇒ nhúng lại toàn kho | **CÓ**: toàn bộ chữ của tài liệu khi nhúng + câu hỏi |
| 3 | **Rerank** | xếp lại nhóm đầu + ngưỡng "biết im" theo điểm | adapter có; đo thật qua lệnh đo; ứng dụng: khi đường lai bật (D-RAG-09) | bằng chứng: văn bản pháp quy — ngưỡng điểm rerank chặn 6/7 bẫy so với 2/7 của luật từ khoá | như #2 | **CÓ**: câu hỏi + ~30 đoạn mỗi câu |
| 4 | **Đọc PDF chữ** (`pdftotext`) | nạp tài liệu tri thức PDF | đã cài (dùng cho nạp báo cáo); chưa nối cho tri thức | khi có tài liệu PDF thật | đưa tài liệu thật để đo độ phủ chữ | không |
| 5 | **Đọc DOCX / XLSX** | nạp tài liệu tri thức | chưa | khi có tài liệu thật dạng Word / Excel | đưa tài liệu thật | không (nếu chạy trên máy) |
| 6 | **OCR** | PDF scan, ảnh chụp tài liệu | chưa | chỉ khi tài liệu thật là bản scan | có tài liệu scan không; API hay máy | CÓ với API |
| 7 | **LLM nhỏ** cho làm giàu đoạn (viết lại câu hỏi: xem #10) | chất lượng truy hồi | chưa | chỉ khi đo thấy đoạn đúng không được tìm vì thiếu ngữ cảnh | như #1 | như #1 |
| 8 | **Nhà cung cấp dự phòng** | khi nhà cung cấp chính lỗi | chưa | sau khi #1–#3 chạy thật trong ứng dụng | chọn nhà cung cấp thứ hai, **đã thử thật** | như #1 |
| 9 | **Model quyết định có kiểu** (giao thức `typed_questions`: state + câu hỏi đóng → xác suất từng nhãn; không sinh chữ) | S4 phân loại ý định khi luật không ra kế hoạch; chấm "đoạn có trả lời được câu hỏi không" sau truy hồi | client `intelligence/models/decide.go` + bộ đo (`evals/rag`: `TestS4PhuongAn` B2–B4, `TestChamDoan` A/B/C); **ứng dụng KHÔNG dùng** | bộ độc lập 24/10 (ROADMAP-RAG 10.2b): S4 không thắng phương án tất định B1 đủ cổng; chấm đoạn chặn 8/8 câu lọt của đường từ khoá nhưng loại oan đoạn của câu hai ý — chỉ mở lại khi vòng sau (chấm theo phần tri thức, chế độ bóng) đạt trên bộ MỚI | khoá + ngân sách (đã cấp 24/10 cho thử nghiệm); chính sách gửi dữ liệu (máy chủ ở nước ngoài, không dùng dữ liệu khách để huấn luyện theo điều khoản; lưu "khi còn cần", không ghi số ngày) | **CÓ**: câu hỏi (S4); câu hỏi + đoạn ĐÃ qua lọc quyền (chấm đoạn) |
| 10 | **Viết lại câu hỏi nối tiếp** (vai REWRITE, giao thức chat completions) | biến câu hỏi phụ thuộc lượt trước ("còn bản cũ?") thành câu đứng một mình trước khi luồng hỏi phân loại / truy hồi, để S4 và truy hồi thấy đủ chủ đề | lớp viết lại + lịch sử hội thoại (`core/pipeline`) và hàm dựng từ `EAIS_REWRITE_*` (`intelligence/models`) có; **ứng dụng đã nối** (D-RAG-06, chủ dự án 26/10), chỉ cho pack bật `knowledge_fallback`, mặc định tắt (biến trống) | đặt `EAIS_REWRITE_*` + pack bật `knowledge_fallback` | nhà cung cấp + model; khoá (ngoài repo); ngân sách lượt; số lượt lịch sử gửi đi | **CÓ**: câu hỏi hiện tại + tối đa 3 cặp hỏi / đáp trước của cùng hội thoại (CHỈ lượt route tri thức; lượt số liệu không vào lịch sử), mỗi câu ≤ 1.000 ký tự, + từ khoá ý định tri thức của pack. Câu / lượt mang chuỗi giống bí mật không gửi. Không gửi đoạn truy hồi, nhưng câu đáp của lượt tri thức chứa chữ trích từ tài liệu (người hỏi được đọc) |
| 11 | **LLM của cầu chat** (`cmd/chatbridge`, giao thức chat completions) | phòng chat đi chế độ `llm` (model trả lời, có lịch sử phòng); lượt dự phòng của phòng EAIS khi EAIS nói "không có tài liệu / ngoài phạm vi" (route RAG / REJECT, S9 thông qua); ảnh khi bật `IMAGE_ROOMS` (KO-17: câu kèm ảnh ở phòng đọc ảnh, kể cả phòng EAIS — D-KO-ANH — đi model kèm ảnh) | tiến trình cầu riêng, không phải `cmd/eais`; test máy chủ giả trong `cmd/chatbridge` | phòng `llm`: đặt `EAIS_CHATBRIDGE_LLM_*`; dự phòng: thêm `EAIS_CHATBRIDGE_EAIS_FALLBACK_LLM=1` + `EAIS_CHATBRIDGE_EAIS_ROOMS`; ảnh: `EAIS_CHATBRIDGE_IMAGE_ROOMS` + `EAIS_CHATBRIDGE_IMAGE_HOSTS` (mặc định rỗng = tắt) — cấu hình ở `.env` của máy chạy (ngoài repo) | nhà cung cấp + model; khoá (ngoài repo); phòng nào đi EAIS, có bật dự phòng không | **CÓ**: câu hỏi nguyên văn (nhãn người nói là mã số, không tên / số điện thoại; chữ người gõ thì gửi nguyên — có thể chứa tên, số) + lịch sử của chính phòng (tối đa `HISTORY_TURNS` lượt, ≤ 24 KiB). Phòng EAIS (từ KO-16): lịch sử gồm cả lượt EAIS đã giao ở route RAG / REJECT / CLARIFICATION — tức chữ trích từ tài liệu mà phòng đã nhận; lượt route số liệu không vào. Phòng EAIS: câu mang chuỗi giống bí mật không đi dự phòng, lượt có chuỗi đó không vào lịch sử. Phòng `llm`: KHÔNG kiểm bí mật — câu có chuỗi giống bí mật vẫn đi model. Ảnh (khi bật `IMAGE_ROOMS`): cầu tự tải ảnh từ host trong `IMAGE_HOSTS` (máy chủ tệp của ứng dụng chat; chỉ GET, không gửi dữ liệu đi ngoài URL) rồi gửi model NGUYÊN ẢNH dạng base64 (kể cả ảnh tài liệu nội bộ, ảnh công thức) + câu hỏi + lịch sử phòng — áp cả phòng EAIS; câu KHÔNG nhắc tới ảnh nhưng gửi trong ≤ 60 s sau một ảnh `recent` của cùng người (KO-18) cũng đi đường này, tức câu đó ra model thay vì EAIS; không gửi URL; câu có chuỗi giống bí mật thì không tải, không gửi; lịch sử chỉ giữ chữ (không ảnh) |

## 4. Luật

1. Không gọi dịch vụ bên ngoài, không cài phần mềm mới, không thêm thư viện cho chức năng RAG nếu chưa ghi ở bảng trên và chưa có
   lời đồng ý của chủ dự án.
2. Mặc định là model giả, chạy trên máy. Mỗi món mở bằng một lỗi đo được (CLAUDE.md §19), không mở vì "phổ biến".
3. Gửi tài liệu nội bộ ra ngoài là quyết định về dữ liệu, không phải quyết định kỹ thuật.
4. Không tên nhà cung cấp, endpoint, model hay khoá trong code / comment / test / tài liệu: chỉ trong `.env`. Nhãn lỗi phân biệt
   `third_party:<giao thức>` với lỗi của mình.
