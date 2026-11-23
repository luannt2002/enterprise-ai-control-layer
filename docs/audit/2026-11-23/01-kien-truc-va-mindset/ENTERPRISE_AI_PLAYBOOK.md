# Cẩm Nang Thực Thi AI Doanh Nghiệp (Enterprise AI Execution Playbook)
## Giải Phẫu Chuỗi Công Nghệ (`Data Digestion` + `Jev/Kev SLM` + `Vector/Semantic Search` + `Context Builder/MCP` + `LLM`) & Lộ Trình Đánh Chiếm Từ Con Số 0

> **Mục tiêu của tài liệu này:** Trả lời câu hỏi thực chiến nhất của một Kỹ sư / PM / Tech Lead / Chủ doanh nghiệp sau khi hiểu rõ bản chất toán học của AI từ video `https://www.youtube.com/watch?v=RNU7WCBjyT0` và 2 hệ thống Production (`workgpt_master_ragbot` & `ragbot`):
> **"Nếu ngày mai tôi bắt tay vào triển khai AI trong chính doanh nghiệp của mình, từng mảnh công nghệ (`Data Digestion`, `Jev/Kev`, `SLM`, `Vector Embedding`, `Semantic Search`, `Context Builder`, `MCP`, `LLM`, `Fine-tuning`) phải được lắp ghép như thế nào, và tôi phải đánh vào ĐÂU TRƯỚC để ra tiền thật, số liệu chuẩn 100% mà không dính bẫy ảo giác?"**

---

## Mục Lục
1. [CHƯƠNG 1: Giải Phẫu Chuỗi Công Nghệ — Ai Làm Việc Gì, Đứng Ở Đâu & Cấm Kỵ Gì?](#chương-1-giải-phẫu-chuỗi-công-nghệ--ai-làm-việc-gì-đứng-ở-đâu--cấm-kỵ-gì)
2. [CHƯƠNG 2: Khảo Sát & Chọn Điểm Đánh — Ma Trận Sàng Lọc Bài Toán Trong Doanh Nghiệp](#chương-2-khảo-sát--chọn-điểm-đánh--ma-trận-sàng-lọc-bài-toán-trong-doanh-nghiệp)
3. [CHƯƠNG 3: Lộ Trình 4 Giai Đoạn Triển Khai Thực Chiến (Làm Gì Trước, Làm Gì Sau?)](#chương-3-lộ-trình-4-giai-đoạn-triển-khai-thực-chiến-làm-gì-trước-làm-gì-sau)
   - [Giai đoạn 1 (Tuần 1–3): Đánh chiếm Cửa ngõ Nhập liệu (`Data Digestion Pipeline`)](#giai-đoạn-1-tuần-13-đánh-chiếm-cửa-ngõ-nhập-liệu-data-digestion-pipeline--rủi-ro-thấp-nhất-roi-tức-thì)
   - [Giai đoạn 2 (Tuần 4–6): Dựng Cổng Điều Hướng Tất Định (`Jev/Kev Router` + `SQL / Report Builder`)](#giai-đoạn-2-tuần-46-dựng-cổng-điều-hướng-tất-định-jevkev-router--clarification-flow--sql--report-builder)
   - [Giai đoạn 3 (Tháng 2–3): Xây `Context Builder (Hybrid RAG) + MCP` cho Nội bộ trước (`Assist / Copilot Mode`)](#giai-đoạn-3-tháng-23-xây-context-builder-hybrid-rag--mcp-cho-nhân-viên-nội-bộ-trước-assist--copilot-mode)
   - [Giai đoạn 4 (Tháng 4–6): Mở Bot Tự Động Ra Khách Hàng + Khóa `Deterministic Sidecars` + `Nightly Self-Review` & `Fine-Tuning`](#giai-đoạn-4-tháng-46-mở-bot-tự-động-ra-khách-hàng--khóa-deterministic-sidecars--nightly-self-review--domain-fine-tuning)
4. [CHƯƠNG 4: Bản Thiết Kế Ứng Dụng Cụ Thể Cho 5 Phòng Ban Điển Hình](#chương-4-bản-thiết-kế-ứng-dụng-cụ-thể-cho-5-phòng-ban-điển-hình)
5. [CHƯƠNG 5: 10 Nguyên Tắc Kiến Trúc Bất Di Bất Dịch (Đúc Kết Từ Video & 2 Repo Production)](#chương-5-10-nguyên-tắc-kiến-trúc-bất-di-bất-dịch-đúc-kết-từ-video--2-repo-production)

---

## CHƯƠNG 1: Giải Phẫu Chuỗi Công Nghệ — Ai Làm Việc Gì, Đứng Ở Đâu & Cấm Kỵ Gì?

Sai lầm lớn nhất của 95% dự án AI thất bại là **bắt một công nghệ làm sai chức năng vật lý của nó** (ví dụ: bắt Vector Search cộng tổng bảng giá, hoặc bắt LLM tự nhớ số liệu tồn kho và tự tính nhẩm).

Khi nhìn vào một hệ thống AI Enterprise chuẩn công nghiệp, **7 mảnh công nghệ** của bạn phải được sắp xếp thành một **Dây chuyền Lọc – Định tuyến – Lắp ráp – Phát ngôn – Hậu kiểm** như sơ đồ tổng thể dưới đây:

```mermaid
flowchart TD
    subgraph IN["TẦNG 1: DATA DIGESTION (Nạp & Tiêu hóa dữ liệu - Chạy khi có dữ liệu mới)"]
        Raw["Dữ liệu thô từ con người:<br/>• Tin nhắn Zalo / Email (4k, 4.000, 1tr499)<br/>• Bảng PDF không kẻ khung có dòng Total<br/>• File Excel / CSV / Văn bản quy chế"] --> Extract["1A. Bóc tách cấu trúc thô:<br/>• Layout Parser (LlamaParse / Docling)<br/>• SLM Structured Extractor<br/>• VN Legal Header Promoter (Chương/Mục/Điều)"]
        Extract --> Norm["1B. Chuẩn hóa & Đối soát bằng Code 100%:<br/>• Canonical Number Normalizer (number_format.py)<br/>• Toán đối soát: SUM(dòng con) == Dòng Total?<br/>• Kiểm ngưỡng vật lý (Lít dầu / Số Km, Sàn/Trần)"]
        Norm -- "Lệch số (5% lỗi Parser) / Vượt ngưỡng" --> HITL["Đẩy sang Hàng đợi Con người duyệt / Nhắn hỏi lại"]
        Norm -- "Khớp tuyệt đối 100%" --> Stores[("Kho Dữ Liệu Sạch 3 Ngăn:<br/>1. SQL / Stats-Index (Số liệu, Giá, Giao dịch)<br/>2. Vector HNSW + BM25 tsvector (Văn bản, Quy chế)<br/>3. Atomic Row-Header Chunks (Bảng biểu)")]
    end

    subgraph ROUTE["TẦNG 2: DETERMINISTIC ROUTER (Jev / Kev SLM & Signal Parser - Chạy mỗi câu hỏi ~5-25ms)"]
        UserQ["Yêu cầu / Câu hỏi của User"] --> Gate["2A. Jev / Kev Pointer-Head (/v1/systemone)<br/>& Deterministic Signal Parser (query_range_parser.py)"]
        Gate --> Decision{"2B. Phán quyết Định tuyến<br/>(Calibrated Probabilities)"}
        Decision -- "Thiếu tham số bắt buộc / Mơ hồ (prob < 0.90)" --> Clarify["Bắn Clarification Question:<br/>Hỏi lại User cho rõ năm / mã công trường / loại SP"]
        Decision -- "Tác vụ cố định (Xuất báo cáo, Tra đơn hàng)" --> HardTool["Gọi thẳng Tool Phần mềm (Report Builder / ERP API)<br/>-> Trả kết quả 100% KHÔNG QUA LLM"]
    end

    subgraph CTX["TẦNG 3: CONTEXT BUILDER (Bản chất của RAG) & MCP TOOLS"]
        Decision -- "Hỏi giá / Khoảng giá / Đắt-Rẻ nhất / Đếm SP" --> PathA["Nhánh A (Số học Tất định):<br/>Truy vấn thẳng bảng SQL Stats-Index (0% trộn dòng)"]
        Decision -- "Hỏi quy chế / Hợp đồng / Hướng dẫn" --> PathB["Nhánh B (Hybrid Semantic Search):<br/>Vector HNSW + BM25 -> RRF -> Reranker + Safety-Net Top-2 & Cliff Filter"]
        Decision -- "Cần tính toán / Dữ liệu thời gian thực" --> PathC["Nhánh C (MCP Protocol):<br/>MCP Calculator / Weather API / Live DB Inventory"]
        PathA & PathB & PathC --> Builder["3B. Context Builder Assembler:<br/>• Ghép mảnh A + B + C theo Schema JSON/XML/Markdown<br/>• Kiểm tra xung đột số liệu giữa các nguồn (Conflict Check)"]
    end

    subgraph GEN["TẦNG 4: LLM GENERATION + DETERMINISTIC SIDECARS & HẬU KIỂM (<1ms)"]
        Builder --> LLM["4A. LLM / Domain Expert SLM (Temp = 0.0):<br/>Chỉ diễn đạt câu trả lời từ Context đã khóa 99.9%"]
        LLM --> Verify["4B. Hậu kiểm Tất định bằng Code (0 token):<br/>• Numeric Fidelity (Mọi con số phải có gốc hoặc = a±b)<br/>• Cross-Row Misattribution (Cấm lấy số dòng B gán cho dòng A)<br/>• Scope Over-extension (Cấm tự mở rộng phạm vi bảo hành/quy định)"]
        LLM --> Sidecar["4C. Deterministic Sidecars + Atomic Dedup:<br/>• Tự bắt SĐT/Email -> Đẩy CRM / Gửi Mail / Zalo Handoff / Đính QR<br/>• Khóa chống trùng: INSERT ... ON CONFLICT DO NOTHING"]
    end

    Stores -.-> PathA & PathB
```

### Bảng phân vai chi tiết từng công nghệ trong dây chuyền trên

| STT | Thành phần công nghệ | Vai trò cốt lõi (Nó làm gì giỏi nhất?) | Đầu vào & Đầu ra | Điểm mù / Điều cấm tuyệt đối | Dẫn chứng thực tế từ Video & 2 Repo |
| :---: | :--- | :--- | :--- | :--- | :--- |
| **1** | **`Data Digestion`** *(Tiêu hóa dữ liệu)* | Biến dữ liệu tự do, lộn xộn của con người (tin nhắn Zalo, bảng PDF không kẻ khung, file Excel lệch cột) thành **dữ liệu có cấu trúc đã qua đối soát toán học 100%**. | **In:** Text Zalo, PDF, DOCX, CSV.<br>**Out:** Bản ghi SQL sạch + Chunks gắn Header + Cảnh báo dòng lệch. | Không bao giờ tin hoàn toàn vào parser AI (kể cả `LlamaParse` cũng chỉ đạt ~95% trên bảng PDF không kẻ khung). Bắt buộc phải có code kiểm tra `SUM(dòng con) == Total`. | • Video: Bài toán `4k` vs `4.000` lít dầu Zalo & bảng PDF có dòng `Total`.<br>• Repo `ragbot`: [number_format.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py), [csv_chunker.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/chunking/csv_chunker.py), [vn_structural.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/chunking/vn_structural.py). |
| **2** | **`Jev / Kev` + `SLM Router`** *(Decision Model)* | **Người gác cổng tất định (Deterministic Gatekeeper)**. Phân loại ý định (`choice`), kiểm tra đủ điều kiện Yes/No (`noul`), chấm mức độ rủi ro (`score`) trong **1 forward pass (~25ms)** mà **không sinh văn bản tự do**. | **In:** Câu hỏi user + Trạng thái hội thoại + Danh sách nhánh cố định.<br>**Out:** Vector xác suất đã hiệu chuẩn ($\sum P = 1.0$). | Không dùng để viết câu trả lời cho khách. Nếu xác suất nhánh cao nhất `< ngưỡng SLA (0.90)` hoặc `has_required_params == false`, phải dừng lại hỏi user (**Clarification Question**). | • Repo `jaredpalmer/kev`: Pointer Head `/v1/systemone`.<br>• Repo `ragbot`: [query_range_parser.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/query_range_parser.py) bắt tín hiệu số học/pháp lý với 0 token. |
| **3** | **`Vector Embedding` + `Semantic Search`** | Giải quyết **"vùng xám 95% tương đồng ngữ nghĩa"** mà lệnh `if / else` hoặc tìm kiếm từ khóa chính xác bị trượt khi người dùng dùng từ đồng nghĩa hoặc diễn đạt khác. | **In:** Câu hỏi tự nhiên.<br>**Out:** Top-K đoạn văn bản (chunks) có góc lệch Cosine nhỏ nhất. | **1. Cấm dùng Vector Search để làm toán** (lọc khoảng giá, tìm đắt nhất/rẻ nhất, đếm số lượng, cộng tổng).<br>**2. Không dùng Vector đơn lẻ:** Phải kết hợp **BM25 (từ khóa)** + **Reranker** + **Safety-Net giữ Top-2** để không trượt số hiệu văn bản (`Điều 56`). | • Video: Khoảng trống 95% giữa `if (A == true)` và ngôn ngữ đời thường.<br>• Repo `ragbot`: [retrieval_filter.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/orchestration/retrieval_filter.py) (`_cliff_detect_filter`, `rerank_retrieval_safety_n = 2`). |
| **4** | **`Context Builder` (Bản chất của RAG)** | **Kiến trúc sư lắp ráp dữ liệu thật**. Quyết định câu hỏi này cần lấy mảnh A từ SQL, mảnh B từ kho PDF, mảnh C từ API ngoài, rồi kiểm tra xem các mảnh có khớp khóa và đồng nhất số liệu không trước khi đưa cho LLM. | **In:** Kết quả từ Router.<br>**Out:** Một gói ngữ cảnh (JSON / XML / Markdown Table) đã chuẩn xác 99.9%. | Không được cắt tài liệu bảng biểu thành những đoạn văn vụn mất dòng Header. Khi kho tài liệu nhỏ hoặc sau khi lọc còn 2–3 văn bản ngắn, hãy ưu tiên đưa **Full-Text / Parent Section** để giữ trọn ngữ cảnh. | • Video: Phân tích RAG thực chất là *Context Builder* thuần kiến trúc phần mềm ([README.md#L234-L249](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/README.md#L234-L249)). |
| **5** | **`MCP` *(Model Context Protocol)*** | **Chuẩn hóa tay chân cho AI**. Bọc mọi công cụ tính toán (`Calculator`), truy vấn Database (`SQL Read-only`), hệ thống ERP, API thời tiết/vận chuyển thành các đầu cắm có JSON Schema và phân quyền chặt chẽ. | **In:** Tham số đã xác thực theo JSON Schema.<br>**Out:** Kết quả tính toán / truy vấn chính xác 100%. | Cấm để LLM tự tính `1 + 1` hoặc tự đoán tồn kho, thời tiết. Mọi phép tính số học và dữ liệu thời gian thực bắt buộc phải gọi qua MCP Tool hoặc hàm code. | • Video: Ví dụ MCP Calculator & API thời tiết Biên Hòa.<br>• Repo `workgpt_master_ragbot`: [assist-agent-api.controller.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/controllers/assist-agent-api.controller.ts) & [tool-executor.service.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/tool-executor.service.ts). |
| **6** | **`LLM` + `Deterministic Guards & Sidecars`** | LLM chỉ làm nhiệm vụ **đọc gói Context 99.9% và diễn đạt câu trả lời tự nhiên** (`Temp = 0`). Phía sau LLM là lớp **Code hậu kiểm con số** và **Code cưỡng chế hành động (Sidecars)**. | **In:** Gói Context chuẩn + System Prompt.<br>**Out:** Câu trả lời đã qua kiểm định số học + Hành động nghiệp vụ đã thực thi. | **1. Không tin lời hứa gọi tool của LLM** (phải có Sidecar + `ON CONFLICT DO NOTHING`).<br>**2. Không trả câu trả lời thẳng cho khách nếu chưa qua `Numeric Fidelity Check`**. | • Repo `workgpt_master_ragbot`: [chat.service.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/chat.service.ts#L1060-L1200).<br>• Repo `ragbot`: [numeric_fidelity.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/numeric_fidelity.py) & [claim_fidelity.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/claim_fidelity.py). |
| **7** | **`Fine-tuning / Custom Train`** *(Tinker, Roboflow, YOLO)* | Can thiệp trực tiếp vào **Trọng số (Weights)** của Base Model để dạy kỹ năng chuyên ngành đặc thù (camera nhà máy, thuật ngữ ngành hẹp) mà Base Model hoặc Prompt không giải quyết nổi. | **In:** Bộ Golden Dataset thực tế tại hiện trường.<br>**Out:** Model Chuyên Gia (Domain Specialist). | **Cấm làm bước này đầu tiên!** Nếu 3 tầng trên (Data Digestion, Router, Context Builder) chưa sạch mà đi train model thì chỉ tạo ra một model học thuộc lòng dữ liệu rác. | • Video: **YOLO + Roboflow** cho camera công trường; **Tinker** (*Thinking Machines Lab*) biến Base Model thành Domain Expert. |

---

## CHƯƠNG 2: Khảo Sát & Chọn Điểm Đánh — Ma Trận Sàng Lọc Bài Toán Trong Doanh Nghiệp

Khi bạn bước vào một doanh nghiệp (hoặc nhìn lại chính công ty mình), mọi phòng ban đều sẽ đưa ra hàng chục ý tưởng muốn "gắn AI". Để không rơi vào cái bẫy 95% dự án thất bại, hãy dùng **Ma trận Sàng lọc 2 Trục** dưới đây để quyết định **làm cái gì trước, từ chối cái gì**:

### 2.1. Ma trận 4 Nhóm Bài Toán Trong Doanh Nghiệp

| Phân loại bài toán | Đặc điểm nhận diện | Công nghệ chủ lực cần dùng | Quyết định của PM / Tech Lead |
| :--- | :--- | :--- | :--- |
| **NHÓM A: Nhập liệu & Đối soát Dữ liệu Phi cấu trúc lặp lại hàng ngày**<br>*(Mỏ vàng số 1 để làm TRƯỚC)* | Nhân viên đang phải đọc tin nhắn Zalo/Email/Ảnh chụp phiếu/File PDF báo cáo của hiện trường rồi gõ tay vào Excel/ERP. Sai sót do gõ nhầm hoặc quy đổi sai đơn vị (`4k` vs `4.000`). | **`Data Digestion`** (`SLM Extractor` / `LlamaParse` + Code chuẩn hóa số `number_format.py` + Toán đối soát `SUM == Total` + Hàng đợi duyệt 5% ca lỗi). | **LÀM NGAY LẬP TỨC (Tuần 1–3).**<br>Cắt giảm 80–90% công nhập tay, tạo ngay kho SQL sạch 100% và không bao giờ sợ AI bịa số vì có cổng toán học chặn cứng. |
| **NHÓM B: Phân luồng Yêu cầu & Kích hoạt Báo cáo / Công cụ Phần mềm có sẵn**<br>*(Mỏ vàng số 2)* | Sếp/Nhân viên/Khách hàng hỏi các câu quen thuộc: *"Xuất báo cáo quý 3"*, *"Kiểm tra giá/tồn kho mã X"*, *"Đơn hàng SĐT 09xx tới đâu rồi?"*. Công ty đã có DB hoặc phần mềm xuất báo cáo. | **`Deterministic Router`** (`Jev / Kev` `/v1/systemone` hoặc `query_range_parser.py`) + **Clarification Question** + Nối thẳng vào **`Report Builder` / `SQL` / `MCP Tool`**. | **LÀM NGAY SAU NHÓM A (Tuần 4–6).**<br>Không dùng LLM để tự viết báo cáo! Router hiểu ý định rồi gọi thẳng phần mềm có sẵn trả kết quả chuẩn 100%. |
| **NHÓM C: Tra cứu Quy chế, Hợp đồng, Bảng giá phức tạp & Tư vấn Đa nguồn**<br>*(Triển khai có kiểm soát)* | Tư vấn viên, CSKH, Pháp chế, Kỹ thuật cần tra cứu nhanh từ hàng trăm tài liệu PDF/DOCX kết hợp bảng giá trong DB để trả lời câu hỏi phức tạp. | **`Context Builder (Hybrid RAG)`** (`Vector HNSW + BM25 + Reranker + Safety-Net`) + **`MCP Calculator/SQL`** + **`Numeric & Cross-Row Fidelity Guards`**. | **LÀM Ở GIAI ĐOẠN 3 (Tháng 2–3).**<br>Triển khai chế độ **Trợ lý cho nhân viên nội bộ (`Assist Mode`)** duyệt trước; khi tỷ lệ `HALLU = 0` và `Coverage >= 95%` mới mở cho bot tự trả lời khách. |
| **NHÓM D: "Cây đũa thần" mơ hồ & Dữ liệu gốc đang rác**<br>*(Bẫy Tử Thần — Phải Từ Chối)* | *"Hãy nối AI vào seluruh DB đầy bảng rác của công ty để sếp hỏi chiến lược gì AI cũng tự phân tích và dự báo chính xác 100%"*, hoặc chưa có quy trình chuẩn giữa các phòng ban. | **Không có công nghệ AI nào cứu được dữ liệu gốc mâu thuẫn.** | **TỪ CHỐI HOẶC DỪNG LẠI.**<br>Yêu cầu doanh nghiệp ký pha **"Dọn dẹp Database & Thống nhất Single Source of Truth"** trước ([README.md#L158-L161](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/README.md#L158-L161)). |

---

### 2.2. Bộ câu hỏi Kiểm toán 48 Giờ (Audit Checklist) để tìm ra Bài toán Số 1 trong công ty bạn
Hãy đi một vòng qua các phòng Vận hành, Kế toán, Kinh doanh, CSKH và hỏi đúng 3 câu này:
1. **"Hàng ngày ở phòng mình, có chỗ nào con người đang phải làm công việc 'Dịch từ tiếng người sang bảng biểu/phần mềm' không?"** *(Ví dụ: Đọc tin nhắn Zalo công trường gõ vào Excel; đọc PDF báo giá nhà cung cấp nhập vào ERP; nghe file ghi âm cuộc gọi của Sale để chấm điểm QC).* $\rightarrow$ Đây chính là điểm đặt **`Data Digestion`**.
2. **"Hàng ngày phòng mình bị hỏi đi hỏi lại những câu nào mà câu trả lời thực chất đã nằm sẵn trong một bảng SQL hoặc một nút bấm xuất báo cáo?"** $\rightarrow$ Đây chính là điểm đặt **`Jev / Kev Deterministic Router`**.
3. **"Khi nhân viên mới vào làm, họ hay báo giá sai hoặc trích dẫn sai quy định nào nhất vì tài liệu quá dài?"** $\rightarrow$ Đây chính là điểm đặt **`Context Builder (Hybrid RAG) + Numeric Fidelity Guard`**.

---

## CHƯƠNG 3: Lộ Trình 4 Giai Đoạn Triển Khai Thực Chiến (Làm Gì Trước, Làm Gì Sau?)

Dưới đây là bản thiết kế kỹ thuật chi tiết từng bước cho 4 giai đoạn triển khai, kết hợp trọn vẹn tư duy trong video và kiến trúc đã kiểm chứng từ 2 repo `workgpt_master_ragbot` và `ragbot`.

---

### Giai đoạn 1 (Tuần 1–3): Đánh chiếm Cửa ngõ Nhập liệu (`Data Digestion Pipeline`) — Rủi ro thấp nhất, ROI tức thì

#### 1. Bài toán mục tiêu
Chặn ngay tại cửa ngõ nơi dữ liệu phi cấu trúc chảy vào doanh nghiệp mỗi ngày:
* **Luồng 1A (Chat / Zalo hiện trường):** Tài xế, công nhân, nhân viên thị trường nhắn tin báo cáo khối lượng công việc, số km, số lít dầu (`4k`, `4.000`, `4 ngàn`), chi phí phát sinh (`1tr499`), hoặc khách hàng nhắn tin đặt hàng tự do.
* **Luồng 1B (Tài liệu Bảng biểu / PDF / Ảnh chụp phiếu):** Bảng báo cáo tài chính PDF không kẻ khung (*borderless table*) có dòng `Total`, phiếu xuất kho, bảng giá nhà cung cấp.

#### 2. Kiến trúc thực thi từng bước (Step-by-step Architecture)

```mermaid
sequenceDiagram
    participant U as Nhân viên / Tài xế / Kế toán
    participant P as Bước 1: Extractor (SLM / LlamaParse)
    participant N as Bước 2: Canonical Normalizer (Code 100%)
    participant V as Bước 3: Toán Đối Soát & Ngưỡng Vật Lý
    participant DB as SQL Chuẩn (Production DB)
    participant H as Hàng đợi Duyệt / Hỏi lại (5% Exception)

    U->>P: Gửi tin Zalo ("Xe 51C chạy 320km đổ 4k dầu") hoặc File PDF Bảng
    P->>N: Trích xuất JSON thô: {km_raw: "320", fuel_raw: "4k", rows: [...], parsed_total: "..."}
    Note over N: Chạy hàm chuẩn hóa số tiếng Việt (number_format.py)<br/>"4k" -> 4000 | "1tr499" -> 1499000 | "4.000" -> 4000
    N->>V: Dữ liệu đã quy đổi ra số nguyên/số thực chuẩn
    Note over V: Kiểm tra 3 chốt chặn:<br/>1. SUM(rows) == parsed_total?<br/>2. Ngưỡng vật lý: 0 < fuel <= dung_tich_bon (400L)?<br/>3. Tỷ lệ định mức: fuel / km nằm trong [0.15, 0.50]?
    alt Vượt qua 100% chốt chặn
        V->>DB: Ghi thẳng vào bảng SQL chính thức (status = VERIFIED)
        DB-->>U: Phản hồi tự động: "✅ Đã ghi nhận chuẩn xác!"
    else Lệch tổng Total hoặc Vượt ngưỡng vật lý (VD: 4000L > bồn 400L)
        V->>H: Giữ tại bảng Staging (status = NEEDS_CONFIRMATION)
        H-->>U: Nhắn hỏi lại ngay: "⚠️ Bạn nhập 4k (4.000 lít) vượt dung tích bồn xe. Ý bạn là 40 lít hay 400 lít?"
    end
```

#### 3. Ba kỹ thuật bắt buộc phải code ở Giai đoạn 1
1. **Tách biệt hoàn toàn `Bóc tách ứng viên (Candidate Extraction)` và `Quy đổi số học (Numeric Normalization)`:**
   * Khi dùng SLM hoặc LLM để đọc tin nhắn Zalo (`structured_extract` trong [workgpt_master_ragbot](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/docs/09-ai-flow-authoring-guide.md)), **cấm bảo AI tự nhân `4k` thành `4000`**. Hãy bắt AI trả về chuỗi nguyên gốc `fuel_raw: "4k"`.
   * Sau đó đưa `fuel_raw` qua hàm code tất định [`parse_money_vn` / `_normalize_literal`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py#L97-L234) để quy đổi:
     * Phân biệt chính xác dấu chấm hàng nghìn (`"4.000"` có đúng 3 chữ số sau dấu chấm $\rightarrow 4000$) với dấu chấm thập phân kèm đơn vị (`"4.5k"` $\rightarrow 4500$).
     * Chặn sàn/trần bằng `_guard(value, min_value, max_value)` để số thứ tự dòng (`1, 2, 3`) hoặc mã timestamp 13 chữ số không bao giờ lọt vào cột số lượng/giá tiền.
2. **Cổng Đối Soát Toán Học Tự Động (`Programmatic Reconciliation Gate`) cho mọi file PDF/Excel:**
   * Dùng `LlamaParse` (hoặc `Docling`) bóc bảng PDF không kẻ khung ra mảng `rows` và dòng `parsed_total`.
   * Viết hàm code kiểm tra:
     $$\sum_{i=1}^{n} \text{Row}_i[\text{column}] == \text{Parsed\_Total}[\text{column}]$$
   * **Ý nghĩa sống còn:** Dù công cụ AI `LlamaParse` chỉ đạt độ chính xác **95%**, nhưng nhờ cổng đối soát này, **5% số file bị parse lỗi dòng/cột sẽ luôn có tổng khác `Total` và bị chặn lại 100%** để con người sửa đúng ô lệch. Kết quả là dữ liệu đã lọt vào Database của doanh nghiệp đạt độ chính xác **100%**!
3. **Bảo toàn số liệu khi cắt tài liệu (`find_dropped_numbers` & `Atomic Row-Header Chunk`):**
   * Nếu dữ liệu bảng được nạp vào kho tra cứu RAG, mỗi dòng phải được đóng gói kèm dòng tiêu đề cột (`f"{doc_header}\n{row}"` như [csv_chunker.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/chunking/csv_chunker.py)) và chạy hàm [`find_dropped_numbers`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py#L290-L335) để đảm bảo không một con số $\ge 4$ chữ số nào trong tài liệu gốc bị rơi rớt sau khi cắt chunk.

---

### Giai đoạn 2 (Tuần 4–6): Dựng Cổng Điều Hướng Tất Định (`Jev/Kev Router` + `Clarification Flow` + `SQL / Report Builder`)

Sau Giai đoạn 1, doanh nghiệp đã có dữ liệu sạch trong SQL. Bây giờ bạn giải quyết bài toán: **Làm sao để sếp, nhân viên hoặc khách hàng hỏi bằng ngôn ngữ tự nhiên 100 lần thì cả 100 lần đều ra đúng con số đó mà không bị "ảo ảo"?**

#### 1. Nguyên tắc kiến trúc: "Đừng bắt LLM trả lời những gì SQL và Phần mềm có sẵn làm tốt hơn"
Khi người dùng gõ: *"Làm cho anh báo cáo tiêu thụ dầu quý 3 của công trường B"* hoặc *"Dịch vụ massage cổ vai gáy giá bao nhiêu, và liệt kê các gói dưới 1 triệu"*, hệ thống **không được đưa ngay vào LLM để chat**, mà phải đi qua **2 lớp Router Tất Định**:

#### 2. Lớp Router 2A: Bộ Bắt Tín Hiệu Số Học & Pháp Lý Tất Định (`0 token`, `< 1 ms`)
Học theo thiết kế của [`query_range_parser.py`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/query_range_parser.py) trong `ragbot`:
* Ngay khi nhận câu hỏi, chạy bộ phân tích cú pháp tiếng Việt tất định để kiểm tra xem câu hỏi có thuộc 4 dạng truy vấn có cấu trúc không:
  1. **Truy vấn khoảng giá / ngưỡng số (`parse_range_query`):** *"dưới 2 triệu"*, *"từ 500k đến 1tr5"*, *"trên 1000 lít"*.
  2. **Truy vấn cực trị (`superlative`):** *"đắt nhất"*, *"rẻ nhất"*, *"tiêu thụ nhiều nhất"*.
  3. **Truy vấn đếm / liệt kê danh mục (`parse_list_query`):** *"có bao nhiêu dịch vụ X"*, *"liệt kê các gói Y"*.
  4. **Truy vấn giá / thuộc tính đích danh thực thể (`parse_price_of_entity_query`):** *"<Tên sản phẩm X> giá bao nhiêu?"*.
* **3 chốt chặn chống bắt nhầm tiếng Việt bắt buộc phải có ([query_range_parser.py:72-180](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/query_range_parser.py#L72-L180)):**
  * Chặn số hiệu văn bản/ngày tháng có dấu gạch chéo (`/digits` như `"Thông tư 09/2020"`) để khi bỏ dấu tiếng Việt chữ `"tư" -> "tu"` không bị bắt nhầm thành giới từ khoảng giá `"từ 9 đồng"`.
  * Chặn số trần không có đơn vị tiền tệ mà `< 1.000` (`_MIN_BARE_PRICE_VND = 1000`) vì đó là số Điều, Khoản, Thứ tự.
  * Chặn các câu có đơn vị đo lường thời gian/quy trình đứng sau chữ `"bao nhiêu"` (*"bao nhiêu ngày"*, *"bao nhiêu bước"*, *"bao nhiêu %"*) để không rẽ nhầm sang lệnh `COUNT(*)` sản phẩm.

#### 3. Lớp Router 2B: Mô hình Quyết định Pointer-Head (`Jev` / `jaredpalmer/kev` `/v1/systemone`)
Với các yêu cầu nghiệp vụ phức tạp hơn, dùng mô hình `kev` (dựa trên Qwen3.5 0.8B–4B gắn **Pointer Head** thay vì LM Head):
* **Tại sao `kev` biến Non-deterministic thành Deterministic?**
  * Nó **không sinh chữ** (Zero Text Generation). Nó chỉ chiếu token cuối của câu hỏi vào các đáp án ứng viên đã được kỹ sư định nghĩa cứng trong code và trả về phân phối xác suất chuẩn hóa ($\sum P = 1.0$) chỉ trong **1 forward pass (~15–25ms)**.
* **Bảng Quy Tắc Hành Động Từ Xác Suất Của `Jev/Kev`:**

| Kết quả từ `/v1/systemone` | Điều kiện xác suất | Hành động tất định của Hệ thống |
| :--- | :--- | :--- |
| `route_target == "report_builder"` **VÀ** `has_required_params.true >= 0.92` | Độ tin cậy cao ($\ge 92\%$), đã đủ tham số (Kỳ báo cáo, Mã đơn vị). | **Bypass LLM 100%:** Gọi thẳng hàm phần mềm `ReportBuilder.generate(params)` lấy dữ liệu từ SQL và xuất bảng/file Excel/PDF chuẩn tuyệt đối. |
| `route_target == "report_builder"` **NHƯNG** `has_required_params.false > 0.20` | Đúng ý định xuất báo cáo nhưng thiếu tham số (chưa rõ quý nào, công trường nào). | **Kích hoạt `Clarification Question`:** Trả về câu hỏi cố định yêu cầu người dùng chọn bổ sung tham số còn thiếu. Tuyệt đối không đoán mò. |
| `max(prob) < 0.85` trên mọi nhánh `route_target` | Yêu cầu mơ hồ, đa nghĩa hoặc nằm ngoài phạm vi. | **Kích hoạt `Clarification Question` hoặc Chuyển người:** Đưa ra 2–3 lựa chọn gần nhất dạng nút bấm cho người dùng xác nhận ý định. |
| `route_target == "knowledge_synthesis_rag"` ($\ge 0.90$) | Câu hỏi cần tổng hợp quy định văn bản + số liệu. | Chuyển xuống **Giai đoạn 3 (`Context Builder + MCP`)**. |

---

### Giai đoạn 3 (Tháng 2–3): Xây `Context Builder (Hybrid RAG) + MCP` cho Nhân viên Nội bộ trước (`Assist / Copilot Mode`)

Khi đã lọc hết các tác vụ nhập liệu (Giai đoạn 1) và các tác vụ gọi tool/báo cáo cố định (Giai đoạn 2), phần còn lại là những câu hỏi cần **tra cứu kiến thức tổng hợp từ nhiều nguồn (Văn bản quy định PDF + Số liệu DB + Tính toán)**.

#### 1. Tại sao phải triển khai chế độ `Internal Copilot (Assist Mode)` trước khi mở cho khách hàng?
Trong [`workgpt_master_ragbot/src/modules/ragbot/services/assist.service.ts`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/assist.service.ts), hệ thống có một chế độ cực kỳ thông minh gọi là **Assist Mode**:
* Khi khách hàng nhắn tin hỏi trên Zalo/Messenger, bot **chưa gửi thẳng câu trả lời cho khách**.
* Thay vào đó, bot chạy `Context Builder`, soạn sẵn **Bản nháp câu trả lời + Các đoạn tài liệu trích dẫn + Nút hành động gợi ý** hiện ngay trên màn hình CRM của nhân viên Sale/CSKH.
* Nhân viên chỉ mất **2 giây** đọc lướt:
  * Nếu đúng 100% $\rightarrow$ bấm 1 click **"Gửi"**.
  * Nếu cần chỉnh sửa $\rightarrow$ sửa lại rồi gửi (hành động sửa này chính là dữ liệu vàng để đội kỹ thuật biết chỗ nào kho tài liệu còn thiếu!).
* **Lợi ích cho doanh nghiệp:** Nhân viên mới làm việc nhanh gấp 4 lần, trong khi rủi ro bot nói sai với khách hàng bằng **0%**. Khi đo thấy tỷ lệ nhân viên bấm "Gửi ngay không cần sửa" đạt $\ge 95\%$, bạn mới bật chế độ tự động trả lời ở Giai đoạn 4.

#### 2. Kiến trúc chuẩn của `Context Builder` (5 Bước Lắp Ráp & Bảo Vệ Ngữ Cảnh)
Để `Context Builder` đạt độ chính xác 99.9% trước khi đưa cho LLM diễn đạt, hãy áp dụng đúng 5 kỹ thuật từ video và `ragbot`:

1. **Chuẩn hóa cấu trúc tài liệu tiếng Việt khi nạp (`vn_structural.py`):**
   * Với văn bản quy chế, hợp đồng, thông tư: tự động nâng cấp `Chương/Phần` $\rightarrow$ `# H1`, `Mục` $\rightarrow$ `## H2`, `Điều` $\rightarrow$ `### H3` (giữ các `Khoản 1, 2, 3` nằm chung trong cùng một `Điều`), và đồng bộ toàn bộ số La Mã (`Chương III` $\leftrightarrow$ `Chương 3`) ở cả chiều tài liệu lẫn câu hỏi ([vn_structural.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/chunking/vn_structural.py)).
2. **Tìm kiếm Lai (`Hybrid Search`: Vector HNSW + BM25 Tiếng Việt + RRF):**
   * Luôn kết hợp **Vector Search** (bắt ngữ nghĩa tương đồng 95%) với **BM25 tách từ tiếng Việt** (`underthesea` + `tsvector` bắt chính xác mã sản phẩm, tên riêng, số hiệu `"Điều 56"` với khóa biên `LIKE '%Điều 56.%'`).
   * *Lưu ý sống còn từ kiểm toán `workgpt_master_ragbot`:* Trong PostgreSQL `pgvector`, câu lệnh SQL phải giữ nguyên `ORDER BY embedding <=> $1::vector LIMIT $2` để dùng được chỉ mục **HNSW**; việc cộng điểm kết hợp với từ khóa (RRF Fusion) phải thực hiện ở tầng code ứng dụng sau khi đã lấy Top-K từ mỗi nhánh, tuyệt đối không viết biểu thức cộng dồn bên trong mệnh đề `ORDER BY` của SQL (vì sẽ làm PostgreSQL bỏ qua HNSW và quét toàn bộ bảng).
3. **Lưới An Toàn Kép tại tầng Reranker (`Retrieval Safety-Net` + `Cliff Filter`):**
   * Khi dùng Cross-Encoder Reranker (như *Jina v3* hay *ZeroEntropy*), bắt buộc phải đo điểm bách phân vị `P10` trên 50–75 câu tiếng Việt thực tế trước khi đặt ngưỡng sàn (`reranker_min_score_active`), tránh đặt ngưỡng cảm tính `0.40` làm rớt 80% câu trả lời đúng ([15-O-anti-hallu-tuning.md](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/docs/master/15-O-anti-hallu-tuning.md)).
   * Luôn giữ lại **Top-2 chunk từ bước Retrieval gốc** (`rerank_retrieval_safety_n = 2`) và dùng bộ lọc tìm "vực điểm" (`_cliff_detect_filter` với `min_keep = 3`, `force_min_keep = True` trong [retrieval_filter.py:94-163](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/orchestration/retrieval_filter.py#L94-L163)).
   * Với câu hỏi so sánh hoặc đa bước (*"So sánh gói A và gói B"*), bật cơ chế khoan dung `_remap_grade_for_intent` (nâng các chunk lẻ từ `irrelevant` lên `ambiguous`) để bộ chấm điểm CRAG không xóa nhầm các mảnh ghép từng phần.
4. **Mọi phép tính và dữ liệu động phải đi qua `MCP Tools`:**
   * Cần cộng tổng báo giá, tính chiết khấu `%`, quy đổi tỷ giá? $\rightarrow$ Context Builder gọi **MCP Tool `calculator`**.
   * Cần lấy tồn kho thực tế, lịch giao hàng, thời tiết công trường? $\rightarrow$ Context Builder gọi **MCP Tool tương ứng**.
   * Trước khi chuyển cho LLM, Context Builder kiểm tra xem số liệu giữa các nguồn có mâu thuẫn không (ví dụ: File PDF quy định cũ ghi giá khác với bảng SQL mới). Nếu mâu thuẫn, ghi rõ nhãn `[CẢNH BÁO XUNG ĐỘT NGUỒN DỮ LIỆU]` vào Context để báo cáo minh bạch cho người dùng.
5. **Bộ 3 Chốt Chặn Hậu Kiểm Tất Định sau khi LLM sinh câu trả lời (`< 1 ms`, `0 token`):**
   * Chạy [`classify_answer_numbers`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/numeric_fidelity.py#L208-L320): Kiểm tra mọi con số trong câu trả lời của LLM có nằm trong Context hoặc bằng tổng/hiệu đúng (`a + b`, `|a - b|`) của 2 số trong Context không. Phát hiện số bịa (`unsupported`) $\rightarrow$ chặn ngay lập tức!
   * Chạy [`detect_cross_row_misattribution`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/numeric_fidelity.py#L365-L455): Kiểm tra xem trong cùng یک câu/dòng trả lời, LLM có lấy con số chỉ thuộc về *Sản phẩm B* để gán cho tên định danh của *Sản phẩm A* không.
   * Chạy [`detect_scope_overextension`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/claim_fidelity.py): Kiểm tra xem khi LLM dùng từ khẳng định phạm vi (*"áp dụng cho mọi loại..."*, *"bao gồm cả..."*), danh từ đối tượng đứng sau có thực sự tồn tại trong Context không.

---

### Giai đoạn 4 (Tháng 4–6): Mở Bot Tự Động Ra Khách Hàng + Khóa `Deterministic Sidecars` + `Nightly Self-Review` & `Domain Fine-Tuning`

Khi hệ thống đã chạy mượt ở nội bộ, bạn mở ra phục vụ tự động trên diện rộng và khóa chặt bằng 3 cơ chế nâng cao:

#### 1. Khóa Hành Động Nghiệp Vụ bằng `Deterministic Sidecars` + `Atomic Dedup`
Bài học xương máu từ [`workgpt_master_ragbot`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/chat.service.ts#L1060-L1200):
* Khi khách hàng tương tác với Bot, các model vừa và nhỏ (`gpt-4.1-mini`, `qwen`, `claude-haiku`) rất hay mắc lỗi **"Hứa suông" (Fake Tool-Call Hallucination)**: Bot trả lời khách *"Dạ em đã gửi báo giá qua email / đã nhắn chuyên viên kết bạn Zalo với anh rồi ạ"*, nhưng thực chất nó không hề gọi hàm `send_doc_email` hay `zalo_handoff`!
* **Cách thiết kế chuẩn:**
  * Bên cạnh việc cấp tool cho LLM, viết các hàm **Deterministic Sidecar** bằng code backend chạy ngay sau khi LLM trả lời:
    * `captureContactDeterministic`: Quét regex SĐT/email trong tin nhắn khách $\rightarrow$ tự động lưu hồ sơ và bắn về CRM.
    * `sendDocEmailDeterministic`: Thấy khách để lại email + hội thoại có từ khóa xin tài liệu/báo giá $\rightarrow$ tự động kích hoạt gửi mail.
    * `maybeZaloHandoffDeterministic`: Thấy SĐT + tín hiệu chuyển Zalo $\rightarrow$ tự động bắn lệnh kết bạn Zalo.
    * `Payment QR Enforcer`: Nếu tool thanh toán đã sinh mã QR, code tự động xóa mọi link QR trần/bịa trong lời bot và đính kèm mảng `images: [qrUrl]` chuẩn.
  * **Chống gửi đúp bằng `Atomic Dedup` tại điểm hội tụ ([tool-executor.service.ts:212-239](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/tool-executor.service.ts#L212-L239)):**
    * Đặt câu lệnh `INSERT INTO action_dedup_log (bot_uid, target_key, action_type) VALUES (...) ON CONFLICT DO NOTHING RETURNING id` ngay ở cửa hàm `ToolExecutor.execute()`.
    * Nhờ vậy, dù cả LLM lẫn code Deterministic cùng gọi, hành động chỉ thực thi **đúng 1 lần duy nhất**!

#### 2. Đóng Vòng Lặp Chất Lượng bằng `Nightly Self-Review Cron`
Học theo [`self-review.service.ts`](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/self-review.service.ts):
* Mỗi đêm lúc 02:00 sáng, chạy một tiến trình tự động gom các cuộc hội thoại trong 24h qua có dấu hiệu bất thường (khách bỏ đi không để lại SĐT, bot trả lời *"Em chưa có thông tin"*, hoặc khách phàn nàn).
* Phân loại tự động các lỗ hổng đó thành 2 nhóm Ticket gửi cho con người vào sáng hôm sau:
  1. **`[KINH DOANH / DATA]`:** Khách hỏi sản phẩm/chính sách mới mà trong kho tài liệu chưa nạp $\rightarrow$ Giao cho bộ phận nghiệp vụ bổ sung tài liệu.
  2. **`[HỆ THỐNG / ROUTER]`:** Tài liệu đã có nhưng Router hoặc bước Retrieval chưa lấy lên được $\rightarrow$ Giao cho kỹ sư bổ sung từ khóa/luật định tuyến.
* **Nguyên tắc an toàn:** Bot chỉ tạo Ticket đề xuất, **tuyệt đối không tự động sửa `system_prompt` hay tự nạp câu trả lời chưa được con người duyệt**.

#### 3. Rút Vũ Khí Cuối Cùng: Khi nào mới Fine-tune / Train Model Riêng (`Tinker`, `Roboflow`, `YOLO`)?
Chỉ khi bạn đã chạy qua Giai đoạn 1–3 mà gặp **2 bài toán chuyên biệt** sau đây thì mới đầu tư Fine-tune ([README.md#L259-L283](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/README.md#L259-L283)):
1. **Computer Vision tại hiện trường nhà máy / kho bãi / công trường (`YOLO` + `Roboflow`):**
   * Không bao giờ lấy model YOLO có sẵn trên mạng gắn thẳng vào camera nhà máy.
   * Quy trình chuẩn: Thu thập 500–2.000 ảnh thật từ đúng góc lắp camera và điều kiện ánh sáng (bụi, ngược sáng, ca đêm) tại nhà máy $\rightarrow$ đưa lên **Roboflow** gán nhãn và Augmentation $\rightarrow$ Fine-tune model YOLO chuyên biệt cho góc camera đó.
2. **Biến Base Open-Weight Model thành Chuyên Gia Ngành Hẹp (`Tinker` của *Thinking Machines Lab*):**
   * Khi doanh nghiệp có bộ dữ liệu chuyên ngành đặc thù (hàng ngàn hồ sơ thẩm định, bản vẽ kỹ thuật, hoặc tập quyết định phân luồng phức tạp kiểu `Jev/Kev`) và muốn thoát khỏi sự phụ thuộc/chi phí của các Frontier Model khổng lồ (vốn hay bị lỗi rẽ nhánh MoE).
   * Dùng **Tinker** để huấn luyện LoRA / Custom Loss trên một Base Model nhỏ gọn (như *Qwen 3.5 4B/9B*, *Llama*, *Inkling*), tạo ra một **Domain Expert SLM** chạy cực nhanh trên Local GPU của công ty với độ ổn định 100%.

---

## CHƯƠNG 4: Bản Thiết Kế Ứng Dụng Cụ Thể Cho 5 Phòng Ban Điển Hình

Để bạn có thể áp dụng ngay vào thực tế, bảng dưới đây chỉ rõ **từng phòng ban trong doanh nghiệp nên lắp chuỗi công nghệ này vào đúng điểm nào trước**:

| Phòng ban / Ngành | Điểm nghẽn tốn người nhất hiện tại | Làm bước 1 (`Data Digestion`) ở đâu? | Làm bước 2 (`Jev/Kev Router` + `SQL/Tool`) ở đâu? | Làm bước 3 (`Context Builder RAG` + `MCP`) ở đâu? |
| :--- | :--- | :--- | :--- | :--- |
| **1. Xây dựng, Công trường & Vận tải (Logistics)** | Tài xế/Đội trưởng nhắn Zalo báo cáo dầu, km, vật tư lộn xộn (`4k`, `4.000`); điều phối viên mất cả ngày gõ lại vào Excel. | Bot Zalo bóc tin nhắn + `number_format.py` quy đổi chuẩn + Kiểm ngưỡng định mức `Lít dầu / Km` trước khi ghi SQL. | Đội trưởng nhắn hỏi *"Tháng này đội xe B còn hạn mức bao nhiêu lít dầu?"* $\rightarrow$ Router gọi thẳng SQL trả số tức thì. | Kết hợp **SQL tồn kho vật tư** + **PDF định mức kỹ thuật** + **MCP Weather API** (thời tiết Biên Hòa/công trường) để gợi ý lịch đổ bê tông/vận chuyển. |
| **2. Tài chính, Kế toán & Mua hàng (Procurement)** | Nhập tay hàng trăm hóa đơn, báo giá PDF không kẻ khung, đối chiếu công nợ và dòng `Total` giữa Excel và PDF. | `LlamaParse / Docling` bóc bảng PDF + **Code đối soát `SUM(rows) == Total`**. Khớp 100% mới vào ERP; lệch 1 đồng đẩy ra màn hình báo nhân viên. | Sếp gõ *"Xuất báo cáo so sánh chi phí quý 2 và quý 3"* $\rightarrow$ `Jev/Kev` nhận diện và gọi thẳng **`Report Builder Tool`**. | Tra cứu điều khoản thanh toán/phạt chậm trả trong hợp đồng PDF + gọi **MCP Calculator & SQL Công nợ** để tính chính xác số tiền thanh toán đợt này. |
| **3. Kinh doanh (Sales) & CSKH Đa kênh (Zalo, FB, Web)** | Khách hỏi giá, so sánh sản phẩm, xin báo giá email, hẹn tư vấn Zalo; nhân viên trả lời chậm hoặc báo nhầm giá dòng trên xuống dòng dưới. | Tự động bóc tách SĐT, Email, nhu cầu, ngân sách từ hội thoại chat để tạo/cập nhật `CustomerProfile` ([customer-profile.service.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/customer-profile.service.ts)). | Câu hỏi giá đích danh / khoảng giá (*"dưới 2tr"*, *"đắt nhất"*) $\rightarrow$ `query_range_parser` rẽ thẳng vào bảng **`stats_index` SQL** (0% trộn giá). | **Hybrid RAG** tư vấn chính sách + **Deterministic Sidecars** tự động bắt SĐT đẩy CRM, gửi Email tài liệu, bắn lời mời Zalo (`ON CONFLICT DO NOTHING`). |
| **4. Tổng đài (Call Center) & Kiểm soát chất lượng (QC)** | Quản lý không thể nghe hết hàng ngàn cuộc gọi của telesales để biết ai tư vấn sai quy trình hay bỏ lỡ cơ hội chốt đơn. | `Whisper STT` chuyển file ghi âm thành văn bản phân tách 2 kênh (`Sale` vs `Khách`) + làm sạch thuật ngữ ([call-qc.service.ts](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/call-qc.service.ts)). | Phân loại cuộc gọi theo kết quả (Chốt đơn / Từ chối giá / Khiếu nại kỹ thuật) để đẩy thông báo về đúng trưởng nhóm. | Đối chiếu lời Sale nói trong cuộc gọi với **Tài liệu Quy chuẩn Bán hàng (SOP)** trong RAG để chấm điểm 5 tiêu chí và tự động trích xuất bài học thực tế từ các cuộc gọi chốt đơn thành công. |
| **5. Pháp chế, Nhân sự (HR) & Vận hành nội bộ** | Nhân viên hỏi đi hỏi lại quy chế nghỉ phép, bảo hiểm, quy trình duyệt chi, hoặc tra cứu điều khoản trong hàng trăm Thông tư/Nghị định. | Bộ `vn_structural.py` chuẩn hóa cấu trúc `Chương -> Mục -> Điều -> Khoản` và đồng bộ số La Mã `III -> 3` khi nạp văn bản. | `Jev/Kev` kiểm tra câu hỏi đã đủ ngữ cảnh chưa (ví dụ: hợp đồng lao động loại nào, năm nào); thiếu thì bắn **Clarification Question** hỏi lại. | **Hybrid Vector + BM25** (khóa biên `Điều 56.`) + **Retrieval Safety-Net Top-2** + **Hậu kiểm `Scope Over-extension`** (cấm bot tự suy diễn mở rộng phạm vi áp dụng của quy định). |

---

## CHƯƠNG 5: 10 Nguyên Tắc Kiến Trúc Bất Di Bất Dịch (Đúc Kết Từ Video & 2 Repo Production)

Trước khi ký bất kỳ bản thiết kế hay nghiệm thu dự án AI nào trong doanh nghiệp, hãy dùng 10 nguyên tắc này làm thước đo:

1. **LLM chỉ là 15% ở cuối luồng; 85% thành bại nằm ở `Data Digestion`, `Deterministic Router` và `Context Builder`.**
2. **Một quy chuẩn số duy nhất (`Canonical Number Standard`) cho cả chiều Nạp (Ingest) và chiều Hỏi (Query):** Mọi chữ `4k`, `4.000`, `1tr499` phải đi qua cùng một hàm code tất định có Unit Test 100% ([number_format.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/number_format.py)).
3. **Không bao giờ tin 100% vào Parser AI trên bảng biểu tài chính:** Dù dùng `LlamaParse` (đạt ~95%), bắt buộc phải có cổng code đối soát $\sum \text{dòng con} == \text{Total}$ để chặn 5% lỗi đẩy sang con người, giữ cho Database sạch 100%.
4. **Cấm dùng Vector Search để làm toán hoặc lọc khoảng giá:** Mọi câu hỏi về giá thực thể, khoảng giá (`từ X đến Y`), cực trị (`đắt nhất/rẻ nhất`), đếm số lượng (`có bao nhiêu`) phải được Router ([query_range_parser.py](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot/src/ragbot/shared/query_range_parser.py) hoặc `Jev/Kev`) chuyển hướng về **SQL / `stats_index`**.
5. **Có công cụ phần mềm cố định (`Report Builder`) thì Router phải gọi thẳng công cụ đó:** Không dùng Generative AI để vẽ lại báo cáo mà phần mềm truyền thống đã xuất được chính xác 100%.
6. **Thiếu thông tin hoặc xác suất dưới ngưỡng SLA ($\le 0.90$) thì bắt buộc phải Hỏi lại (`Clarification Question`):** Cấm đoán mò.
7. **Mọi phép tính toán số học và dữ liệu thời gian thực phải gọi qua `MCP Tools` (`Calculator`, `ERP API`, `SQL Read-only`).**
8. **Không bao giờ tin "lời hứa gọi tool" của LLM trong các hành động ăn tiền:** Phải có **Deterministic Sidecars** chạy ngầm sau lưng LLM kèm khóa chống trùng **`INSERT ... ON CONFLICT DO NOTHING`** tại điểm hội tụ ([tool-executor.service.ts:212-239](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/services/tool-executor.service.ts#L212-L239)).
9. **Đo cả 2 chiều `Faithfulness (HALLU = 0)` lẫn `Coverage (Context-Recall >= 95%)` và luôn đo phân phối điểm thật (`P10`) khi cấu hình Reranker:** Chặn đứng căn bệnh bot "câm" (*Silent Refusal*) và căn bệnh *"Built-but-not-wired"* (viết tính năng/RLS nhưng quên nối dây hoặc chạy bằng quyền superuser ở Production).
10. **Chỉ Fine-tune (`Tinker`, `Roboflow`, `YOLO`) ở bước cuối cùng:** Sau khi dữ liệu đã sạch và kiến trúc 3 trụ cột đầu đã chạy chuẩn, lúc đó mới dùng dữ liệu thực tế tại hiện trường để rèn Base Model thành Domain Expert.
