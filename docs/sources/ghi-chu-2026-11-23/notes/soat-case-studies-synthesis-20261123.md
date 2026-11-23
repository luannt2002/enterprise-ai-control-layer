# Soát bản tổng hợp "6 case study, 7 DNA, soi chiếu dự án" (23/11/2026)

> **Tệp được soát:** `~/application/opensource/audit-ai-flow-enterprise/ENTERPRISE_AI_CASE_STUDIES_AND_PROJECT_SYNTHESIS.md` (172 dòng, 14:43, do agent khác viết; tôi chỉ đọc), cùng bản tóm tắt agent đó gửi trong chat. Phần thứ hai của bản tóm tắt phản biện câu mindset "có nguyên tắc + đủ dữ liệu + lặp lại".
>
> **Cách kiểm:**
> - mọi số đo chạy trên DB clone cục bộ, đã so khớp bản gốc, bằng vai thường `workgpt_app` trong phiên chỉ đọc;
> - đường dẫn mã kiểm bằng `du-lieu/nghien-cuu-20261123/kiem_duong_dan_tai_lieu.py`;
> - khẳng định về mã kiểm bằng `grep` và mở tệp.

## 0. Kết luận

**Khung tư duy đúng, phần dữ kiện thì không tin được.** Phần đúng:
- đầu vào mờ, nhưng cửa ra phải kiểm được bằng luật tất định;
- thiếu thì hỏi lại, không chắc thì im;
- có SQL hay tool sẵn thì dùng nó trước model;
- RLS, ngày hiệu lực và thẩm quyền nguồn khoá ở tầng dữ liệu;
- ghi xong phải đọc lại;
- mọi bước để lại vết.

Phần dữ kiện có năm lỗi:
1. **5/8 đường dẫn mã EAIS không tồn tại.** Đây đúng là kiểu lỗi của bản kế hoạch trước, khi 8/14 đường dẫn không tồn tại.
2. **Số đúng trộn với số thổi phồng.** "3.323 tin như đơn hàng" đo ra chỉ 34–42 tin.
3. **Bản tóm tắt trong chat đảo nghĩa một con số.** Tệp viết "89,3% khách **trống** SĐT", là đúng. Chat viết "tự động **lấp đầy** 89,3%", là sai.
4. **Gán năng lực không có thật.** Cho hệ cũ: "Kev SLM Router". Cho EAIS: `RoleLimit`, "2.475 test".
5. **Bước tiếp được đề xuất là ghi thẳng vào bảng `crm_*` của DB cũ.** Việc này trái chế độ A của EAIS, và lệch hướng chủ dự án vừa chọn: chuyển DB cũ sang schema của `chat-crm`.

## 1. Đường dẫn mã EAIS

[ĐO] `kiem_duong_dan_tai_lieu.py <tệp> <repo EAIS>`: 8 đường dẫn, 3 có, **5 không tồn tại**.

| Tệp ghi | Có không | Mã thật |
|---|---|---|
| `data/normalization/vietnamese.go` | không | `data/normalization/engine.go:62`, `numwords_vi.go` |
| `data/sourceoftruth/reconciler.go` | không | `data/sourceoftruth/query.go:66`, thẩm quyền và dung sai ở `:109-151` |
| `execution/commands/executor.go` | không | `execution/commands/pipeline.go`, các bước C0–C7 ở `:421`–`:926` |
| `execution/reports/service.go` | không | `execution/reports/engine.go`, `tr12.go`, `tr3.go` |
| `reliability/validation/validator.go` | không | khoá sáu chiều ở `reliability/validation/binding.go:38-45` |

## 2. Số liệu: đúng, sai, chưa có căn cứ

| Bản tổng hợp ghi | Đo được | Đánh giá |
|---|---|---|
| 92.356 tin, 6.816 tệp, 653 cuộc gọi | 92.356; 6.816; 653 | ĐÚNG |
| 152.894 dòng | 152.894 ở bản xuất 14:26; bản dựng lại lúc 14:39 có 152.896 | ĐÚNG |
| 89,3% khách trống SĐT (trong tệp) | 2.135/2.391 = 89,29% | ĐÚNG |
| "tự động lấp đầy 89,3% SĐT đang trống" (trong chat) | chỉ 49–53 khách thiếu SĐT từng tự gửi số của mình; điền hết thì độ phủ lên 12,76–12,92% | **SAI**: đảo nghĩa con số |
| 12 kênh | tin nhắn có 9 giá trị kênh (`web` và `webbot` cùng nghĩa); bảng bot có 12 giá trị, trong đó 2 là chuỗi rác, còn 10 kênh thật | LỆCH |
| 2.654 tin có SĐT | tin của khách có chuỗi "0 + 9 chữ số": 2.318 (mẫu lỏng, bắt cả mã và tiền); mẫu SĐT di động chặt: 701 tin (mọi phía), 89–92 số khác nhau | CHƯA TÁI LẬP; mẫu lỏng |
| 206 danh thiếp | 200 danh thiếp do khách gửi; 343 tính mọi phía | GẦN ĐÚNG |
| **3.323 tin "như đơn hàng"** | tin của khách có chữ "tổng" và có số: **34**; mọi phía, có "tổng" và số tiền: 42 | **SAI khoảng 100 lần** |
| 5.371 ảnh "chụp chuyển khoản, sản phẩm lỗi" | khách gửi 5.803 ảnh (tổng 11.029); loại tin `BANK_CARD`: 21 | **CHƯA CÓ CĂN CỨ**: chưa ai xem nội dung ảnh, nên không biết bao nhiêu là biên lai. Muốn biết: lấy mẫu 50 ảnh, gán nhãn tay |
| EAIS "2.475 bài test" | 1.733 hàm `Test*` trong 352 tệp `_test.go`; số lượt chạy phải đo bằng `go test -json` (chưa chạy) | KHÔNG TÁI LẬP |
| "LlamaParse ~95%", "prompt 3.000 → 30 token nhờ LoRA trên Tinker" | không có nguồn | KHÔNG NGUỒN |

Lệnh đo số liệu (chỉ đọc, trên bản clone): `du-lieu/nghien-cuu-20261123/chay_do_db_local.sh do_db_160_chi_doc.sql`, `do_db_160_bo_sung.sql`, cộng một truy vấn đếm theo người gửi. Số test: `grep -rh --include='*_test.go' -E '^func Test[A-Z_]' | wc -l`.

## 3. Khẳng định về hai repo cũ và về EAIS

| Khẳng định | Đánh giá | Căn cứ |
|---|---|---|
| Hệ cũ "đã có Kev `/v1/systemone` SLM Router (Trạm 2)" | **SAI** | 0 tệp trong ragbot (`.py`) và workgpt (`.ts`) nhắc `systemone` hay `kev` |
| Hệ cũ có "Qdrant Hybrid BM25 + Vector RRF + Reranker Cliff" | MỘT PHẦN | ragbot có trộn RRF và bộ lọc cliff (đã chạy mã gốc, xem bản phân tích hai dự án). Kho vector chính là pgvector (27 tệp); Qdrant chỉ có ở 2 tệp |
| Hệ cũ có "worker chấm audit (Trạm 6.4)" làm tốt | **SAI** | bộ dò "bot không trả lời" hỏng âm thầm: từ 08/2026 bắt 0/266 ca, trước đó chỉ 13,7% (`soat-z-luannt-audit-ai-20261123.md` §11.4); nhãn khiếu nại ngừng từ 03/2026 |
| EAIS có "khoá số 6 chiều: Number, Unit, Subject, Dimension, Period, Approx" | MỘT PHẦN | sáu chiều thật (`binding.go:41-43`): chủ thể, chỉ số, kỳ, nguồn, đơn vị, và tổng giá trị bằng chứng bằng giá trị claim. Không có "Dimension" hay "Approx" theo nghĩa bản tổng hợp viết |
| EAIS có "RAG 5 lớp, có khôi phục dấu" (`rag.go`) | MỘT PHẦN | khôi phục dấu nằm ở `intelligence/rag/semantic.go`, có test `khoi_phuc_dau_test.go`. "5 lớp": chưa kiểm |
| C4 có "hạn mức `RoleLimit`" để duyệt hoàn tiền lớn | **SAI** | 0 tệp có `RoleLimit`. C4 là bước kiểm quyền (`pipeline.go:547`); hàng chờ người duyệt hành động rủi ro cao chưa có |
| "EAIS chỉ còn thiếu adapter Data Digestion cắm vào DB thật" | SAI (đơn giản hoá) | EAIS còn thiếu xác thực thật, hạn mức theo tenant, dòng công bố AI, và câu "đã chuyển người" chưa có việc thật đi kèm (`enterprise-ai-control-layer/docs/study/LO-TRINH-HOC.md` §10). MVP chưa ra; main dừng vá chờ chọn khuôn |

## 4. Bước tiếp mà bản tổng hợp đề xuất

Đề xuất: "Chạy Trạm 1 trên DB local, điền dữ liệu vào `crm_persons`, `crm_orders`… của `uat_workgpt_ai`". Không nên làm theo, vì bốn lý do:
1. **Sai đích.** Chủ dự án vừa chọn đưa DB cũ sang schema của `chat-crm` (bản Go viết lại) theo chuẩn mới. Dữ liệu sạch phải vào DB mới, không vào bảng `crm_*` của hệ cũ.
2. **Trái chế độ A** (`enterprise-ai-control-layer/AGENTS.md` §9) nếu xem hệ cũ là app của khách: ghi vào bảng CRM của app là việc của app.
3. **Số đo không đỡ "mỏ vàng".** Có 34–42 tin giống chốt đơn và 49–53 khách tự gửi SĐT. Trạm 1 chạy trên dữ liệu này chỉ ra vài chục bản ghi.
4. **Cổng "tiền hàng + ship = tổng" cần đủ ba con số trong cùng một tin.** Trong 34 tin có "tổng", chưa đo được bao nhiêu tin có đủ ba phần.

## 5. Về câu mindset "có nguyên tắc + đủ dữ liệu + lặp lại"

Phản biện của agent kia đúng hướng: việc đã có cấu trúc và luật cố định thì viết code thuần; AI chỉ đứng ở chỗ đầu vào mờ, và cửa ra phải có luật kiểm được. Nhưng "4 câu chốt hạ" của nó còn thiếu năm câu mà dự án đã trả giá để học:

| Thiếu | Vì sao cần | Nguồn trong repo hay ghi chú |
|---|---|---|
| Ai ký độ chính xác, ai chịu trách nhiệm khi sai? | không có người ký thì không có việc; đây là phụ thuộc số 1 của roadmap | cổng QuânIT câu 8; `ROADMAP-DAY-DU.md` §9 (D-RM-03) |
| Nhánh nền đơn giản nhất có thắng không? | chạy luật hay code thuần trên cùng bộ ca; nhánh nền thắng thì không cần AI | `AGENTS.md` (máy) mục "Tự hỏi trước"; `LO-TRINH-HOC.md` Bậc 1 |
| Bộ ca thật có khoá trước không, số đo có khoảng tin cậy không? | "đúng 100%" không đo được. Muốn nói lỗi ≤1% với độ tin 95% thì cần 299 ca liên tiếp không lỗi, chấm mù, theo từng nhánh | `LO-TRINH-HOC.md` Bậc 7 |
| Có cảnh báo khi một luồng ngừng chạy không? | bộ dò "không trả lời" báo 0 suốt bốn tháng mà không ai biết | `soat-z-luannt-audit-ai-20261123.md` §11.4 |
| Đã so với giải pháp có sẵn chưa? | tránh tự viết thứ đã có | cổng QuânIT câu 9 |

**Câu mindset sau khi chỉnh:**

> Việc **lặp lại đủ nhiều**, **đầu vào mờ**, nhưng **cửa ra kiểm được bằng luật tất định**. Có **lối thoát an toàn** khi thiếu hay mâu thuẫn, có **người ký độ chính xác**, và **đo được trên bộ ca thật**, thắng nhánh nền đơn giản nhất. Chỉ khi đủ chừng đó điều kiện, việc đó mới đáng đưa AI vào.

## 6. Bản thứ hai: "3 tầng Code / SLM / LLM" và "6 pha, 5 flow kiểm soát"

Bản này agent kia gửi trong chat ngày 23/11, không ghi thành tệp. Nó đề xuất chia vai ba tầng, rồi dựng 5 flow kiểm soát quanh DB của app chat cũ.

**Phần đúng, nên giữ:**
- **Chia vai ba tầng.**
  - Code tất định làm xương sống: toán, quyền, khử trùng, ngày hiệu lực, kiểm cửa ra.
  - Model nhỏ đứng ở chỗ đầu vào mờ, và trả về cấu trúc có kiểu để code kiểm.
  - LLM chỉ diễn đạt từ gói ngữ cảnh đã kiểm, và câu nó viết bị kiểm lại.

  Cách chia này khớp P1–P4 và luồng S0–S10 của EAIS (`enterprise-ai-control-layer/docs/study/LO-TRINH-HOC.md`, Bậc 2–3).
- **Pha 0.** Kiểm toán DB trước, rồi ngồi với chủ doanh nghiệp viết cấu hình miền (pack), sau đó mới chạy model. Khớp bước 0–2 của lộ trình học.
- **Thứ tự kiểm soát** theo chiều nạp → hỏi → tra cứu → hành động → đầu ra. Khớp tier T0/T1.
- **Các số kiểm được** [ĐO trên bản clone]:
  - có 140 tệp PDF;
  - 141/653 cuộc gọi có ghi âm;
  - 39 tài liệu của khách (34 link Google Sheets, 5 link Google Docs);
  - tin id 92966 có thật, đúng là một đơn "đũa nấu" tổng 520 nghìn. Đây chỉ là một ví dụ; cả DB có 33 tin nhắc "đũa nấu".

**Sai, hoặc chưa có căn cứ:**

| Khẳng định | Thực tế (đo trên bản clone, hoặc đọc mã EAIS) |
|---|---|
| `msg_type` "bị ghi nhầm cả `'payment 1.7 million '`" | chuỗi đó nằm ở `channel_type` của bảng **bot** (2 dòng), không ở `msg_type` |
| `channel_type` "12 kiểu hoa/thường `'CHAT'/'chat'/'ZALO'/'zalo'`" | `msg_type` chỉ có `CHAT` viết hoa. `channel_type` của tin nhắn đều viết thường (9 giá trị). `ZALO` viết hoa chỉ có ở bảng tệp tải lên (148 dòng) |
| Pack gồm `dimensions.yaml`, `units.yaml` | pack của EAIS có 8 tệp: `intents`, `lexicon`, `metrics`, `pack`, `policy`, `sources`, `templates`, `tools`. Không có hai tên trên |
| Thang thẩm quyền chung 100 / 80 / 60 / 30 | EAIS xếp thẩm quyền **theo từng chỉ số**, dạng thứ hạng (`tenants/construction/pack/metrics.yaml:17-39`): cùng một nguồn có thể hạng 1 ở chỉ số này, hạng 2 ở chỉ số khác. Thứ hạng phải do người nghiệp vụ chốt |
| C0–C7: "C3 tự tính lại tiền, C4 hạn mức → `PENDING_APPROVAL`, C6 đọc ngược, C7 biên nhận" | C0 nhận; C1 tenant; C2 hiểu lệnh (bỏ qua ở Phase 1); C3 tham số; C4 quyền; C4b chống trùng; C5 luật nghiệp vụ; C6 ghi; C7 đọc lại (`execution/commands/pipeline.go`). `PENDING_APPROVAL` chỉ có trong một ca kiểm thử (`tenants/construction/evals/cases.yaml`), không phải trạng thái của mã |
| Khoá sáu chiều "Number, Unit, Subject, Dimension, Period, Approx" | sáu chiều thật: chủ thể, chỉ số, kỳ, nguồn, đơn vị, và tổng giá trị (`reliability/validation/binding.go:41-43`). Cờ ước lượng giữ bằng câu mẫu riêng (`approx_note`) |
| `RouteStructuredFact`, `RouteKnowledgeRAG`, `evidence_chunks`, `HELD_MATH_MISMATCH` | không có trong EAIS (0 tệp). Danh sách route thật: `core/contracts/contracts.go:204-215` |
| "Jev/Kev SLM Router `/v1/systemone`, phân loại dưới 20 ms vào 4 ngả" | EAIS có giao thức model quyết định có kiểu `typed_questions` (`intelligence/models/decide.go:16-21`), nhưng chỉ dùng ở S4 khi luật trượt, quá hạn thì giữ kết quả của luật, và chỉ được đổi sang một ý định tri thức (`core/pipeline/ask.go:64-70`). Không có `/v1/systemone`; "dưới 20 ms" không có số đo |
| "LLM `Temp = 0`" | temperature 0 không làm câu trả lời tất định: 80 bản khác nhau trên 1.000 lần gọi ([Thinking Machines, 2025](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)). Câu trả lời nhất quán đến từ mẫu câu và phép kiểm cửa ra |
| Tỉ lệ "Tầng 1 70%, Tầng 2 20%, Tầng 3 10%" | không có số đo; chỉ là hình ảnh minh hoạ |
| "Điền SĐT chuẩn vào 2.135 dòng đang trống" | chỉ 49–53 khách thiếu SĐT từng tự gửi số, nên chỉ điền được vài chục dòng |
| "3.323 tin chốt đơn", "2.654 tin SĐT", "5.371 ảnh biên lai" | xem mục 2: 34–42 tin; 701 (mẫu chặt) hoặc 2.318 (mẫu lỏng); ảnh chưa ai xem nội dung |
| "Whisper chuyển 141 cuộc gọi thành chữ", "YOLO đọc biên lai" | đúng là có 141 cuộc gọi có ghi âm. Nhưng nhận dạng giọng nói và thị giác là năng lực T2, chỉ mở khi có ca lỗi đo được (`enterprise-ai-control-layer/AGENTS.md` §19). Chưa có việc nghiệp vụ nào đòi |
| Đích ghi: `crm_*` của DB cũ, thêm `facts`, `evidence_chunks`, `HELD_MATH_MISMATCH` vào cùng DB | trộn bảng của EAIS vào DB của app cũ; trái chế độ A; và lệch hướng chuyển sang DB mới của `chat-crm` |

**Một lỗi tư duy cần sửa.** Bản kế hoạch hứa "control 100% mọi chiều" và "không bao giờ có câu bịa số lọt ra". Không hệ nào chứng minh được "không bao giờ". Thứ đo được là ba điều:
- mỗi nhánh có bộ ca khoá trước;
- muốn nói lỗi ≤1% với độ tin 95% thì cần ≥299 ca liên tiếp không lỗi;
- luật "không kiểm được thì không giao".

**Thứ tự đúng khi áp vào DB này** (khớp Bậc 1 của lộ trình học):
1. Chốt đích dữ liệu là DB mới của `chat-crm` (đang khảo sát ánh xạ); không ghi vào bảng của hệ cũ.
2. Chọn một việc qua cổng 9 câu, có người nghiệp vụ ký độ chính xác.
3. Lấy bộ ca thật 30–100 câu, khoá trong git, đặt ở thư mục dữ liệu thật bị `.gitignore`.
4. Chạy nhánh nền (luật thuần) trước. Chỉ thêm SLM, nhận dạng giọng nói hay thị giác khi nhánh nền trượt, và có số đo chứng minh.

## 7. Việc tiếp theo, trong phạm vi chủ dự án đã giao
- Chuyển DB cũ sang schema của `chat-crm`: đang khảo sát ánh xạ bằng agent chỉ đọc trên bản chép. Kết quả sẽ nằm ở `du-lieu/chuyen-db-workgpt-chatcrm/khao-sat-mapping.md`.
- Việc nghiệp vụ đầu tiên vẫn chờ chủ dự án chọn: (a) trả lời giá đúng, (b) sửa bộ dò "không trả lời", hay (c) nhập đơn từ chat. Số đo hiện nghiêng về (b): đã có nguyên nhân gốc hai lớp, có bộ đo trước–sau, cách sửa nhỏ. (c) chỉ có 34–42 tin.
