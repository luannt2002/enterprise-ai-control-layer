# NGHIÊN CỨU TOÀN DIỆN CÁC CASE STUDY AI DOANH NGHIỆP, 7 ĐẶC ĐIỂM SỐNG CÒN & ĐÚC KẾT CHIẾN LƯỢC VỚI DỰ ÁN ĐANG LÀM

> **Tài liệu này trả lời 2 câu hỏi cốt lõi:**
> 1. **Tất cả các Case Study thực tế mà doanh nghiệp ứng dụng AI thành công có những đặc điểm chung (DNA) nào?** (Và tại sao 95% dự án AI doanh nghiệp khác lại thất bại?)
> 2. **Khi soi chiếu toàn bộ luồng Mindset của Quân IT vào hệ sinh thái dự án chúng ta đang có trong tay** (Database `uat_workgpt_ai` vừa kéo về local `127.0.0.1:25433` + 2 repo `130` `admin_workgpt_dev` & `ragbot` + repo `enterprise-ai-control-layer`), **chúng ta rút ra được những phát hiện đắt giá nào và phải kết hợp chúng ra sao?**

---

## PHẦN 1. PHÂN TÍCH 6 CASE STUDY ĐIỂN HÌNH NHẤT TRONG AI DOANH NGHIỆP

Qua video Quân IT (`https://www.youtube.com/watch?v=RNU7WCBjyT0`) cùng thực tế triển khai hệ thống AI B2B tại các doanh nghiệp Việt Nam và thế giới, mọi ứng dụng AI tạo ra tiền thật trong doanh nghiệp đều hội tụ về **6 Case Study mẫu** dưới đây:

---

### Case Study 1: Tiêu hóa Báo cáo Hiện trường qua Chat (`Field Report Digestion` — Xây dựng, Cầu đường, Vận tải, Logistics)
* **Bối cảnh thực tế (Quân IT & `tenants/construction` trong EAIS):**
  * Hàng ngày, hàng trăm tài xế xe tải, đội trưởng thi công cầu đường, kỹ sư công trường không mở phần mềm ERP trên máy tính, mà rút điện thoại nhắn vào nhóm Zalo:
    * *"Xe 51C-123.45 hôm nay chạy 400km, đổ 4k lít dầu"* (hoặc gõ `"4.000 lít"`, `"4 ngàn lít"`).
    * *"Hạng mục cọc khoan nhồi trụ T4 hôm nay đổ được 120 m3 bê tông, nghiệm thu đạt"*.
    * 15 phút sau nhắn sửa lại: *"À nhầm, trụ T4 hôm nay đổ 115 m3 thôi nhé"*.
* **Tại sao phần mềm cũ bó tay?**
  * Cách viết tự do của con người biến thiên vô tận (`"4k"`, `"4.000"`, `"4 ngàn"`), cộng thêm tin nhắn gửi đúp, tin nhắn sửa lại làm parser `if/else` truyền thống hoặc bỏ sót, hoặc hiểu nhầm `"4k lít"` thành `"4 lít"`, hoặc cộng dồn cả tin cũ lẫn tin sửa lại ($120 + 115 = 235\text{ m}^3$).
* **Cách AI Doanh nghiệp giải quyết:**
  * Dùng **Khử trùng 3 tầng (`TR1/TR2/TR3`)** để tin sửa lại lúc sau tự động ghi đè (`Supersede`) tin cũ trong cùng ngày.
  * Dùng **Bộ chuẩn hóa tiếng Việt tất định (`Normalizer`) + SLM Extractor** đưa về đúng kiểu `Value{Number, Unit}` rồi đối chiếu với định mức kỹ thuật (xe tải không thể đổ 4.000 lít dầu trong 1 lần đổ bình 300 lít $\rightarrow$ phát hiện bất thường ngay!) trước khi nạp vào bảng `facts` của ERP.

---

### Case Study 2: Đọc & Đối soát Báo cáo Tài chính, Bảng giá, Hóa đơn PDF không kẻ khung (`Borderless Table Digestion` — Tài chính, Kế toán, Mua hàng)
* **Bối cảnh thực tế (Quân IT):**
  * Doanh nghiệp nhận hàng nghìn trang báo cáo tài chính, bảng báo giá nhà cung cấp, bảng kê vật tư dưới dạng file PDF scan hoặc file PDF xuất ra từ phần mềm kế toán kiểu cũ **không có đường kẻ khung dọc ngang (*Borderless Tables*)**, nhưng luôn có dòng **`Total / Tổng cộng`** ở cuối bảng.
* **Tại sao chỉ dùng AI OCR / `LlamaParse` vẫn chết?**
  * Ngay cả công cụ đọc tài liệu AI tốt nhất thế giới hiện nay như `LlamaParse` hay `GPT-4o Vision` cũng chỉ đạt độ chính xác **~95%** trên bảng không kẻ khung (cứ 20 dòng lại có 1 dòng bị nhảy lệch cột hoặc đọc nhầm số `0` thành số `8`). Trong kế toán/tài chính, sai 5% nghĩa là báo cáo **vô giá trị (0%)**.
* **Cách AI Doanh nghiệp giải quyết:**
  * Dùng AI Parser đọc từng dòng con $r_1, r_2, \dots, r_n$ và tách riêng dòng `DeclaredTotal` ở cuối bảng.
  * Chạy **Cổng Đối Soát Toán Học Tất Định (`Math Reconciliation Gate`)**:
    $$\sum_{i=1}^{n} \text{Row}_i \stackrel{?}{=} \text{DeclaredTotal}$$
  * Nếu tổng các dòng con bằng chính xác dòng `Total` $\rightarrow$ Xác suất cả bảng được đọc đúng đạt **99.999% (`VERIFIED`)**, tự động nạp thẳng vào DB. Nếu lệch dù chỉ 1 đồng $\rightarrow$ Chặn lại (`HELD`), khoanh đỏ đúng cột bị lệch cho kế toán kiểm tra trong 5 giây.

---

### Case Study 3: Omnichannel Chat-to-CRM & Tự động Lên đơn / Chăm sóc khách hàng đa kênh (Bán lẻ, Thương mại, Dịch vụ — Chính là bài toán của `uat_workgpt_ai`)
* **Bối cảnh thực tế (Dữ liệu thật trong `uat_workgpt_ai`):**
  * Doanh nghiệp bán hàng và CSKH qua 12 kênh (Zalo OA, Zalo cá nhân, Facebook Messenger, Webchat, Shopee, Tổng đài gọi điện) với **`92.356` tin nhắn**, **`6.816` file** và **`653` cuộc gọi**.
  * Khách nhắn SĐT trong luồng chat (`2.654` tin nhắn + `206` thẻ `CONTACT_CARD`), nhân viên báo giá và chốt đơn ngay trong khung chat (`3.323` tin nhắn như đơn `10 đôi đũa nấu 40cm của anh Trí tổng 520.000đ`).
* **Tại sao doanh nghiệp mất tiền ở đây?**
  * Nhân viên sale bận trả lời chat nên không nhập lại thông tin vào CRM $\rightarrow$ `89.3%` khách trong `zalo_workgpt_user_chat` bị trống SĐT, bảng `crm_orders` = `0` dòng, `crm_products` = `0` dòng, khách chat trên cả Zalo lẫn Facebook không được nhận diện là cùng 1 người (`crm_merge_suggestions` = `0`), khách phàn nàn hay sắp hủy đơn (`334` ca `churn_risk`) không được tạo phiếu xử lý (`crm_activities` = `0`).
* **Cách AI Doanh nghiệp giải quyết:**
  1. **Trạm 1 (`Data Digestion`):** Tự động hút SĐT từ tin nhắn/danh thiếp đắp vào hồ sơ khách hàng (`crm_persons`) & gợi ý gộp khách trùng SĐT giữa Zalo/Facebook (`crm_merge_suggestions`); tự động bóc tách đơn hàng từ tin nhắn chốt đơn, kiểm tra $\text{Tiền hàng} + \text{Ship} - \text{Giảm giá} == \text{Tổng tiền}$ rồi ghi vào `crm_orders` & `crm_order_items`.
  2. **Trạm 2 $\rightarrow$ Trạm 6 (`Trợ lý Tư vấn & Bán hàng khóa số 100%`):** Khi khách hỏi giá hay tồn kho, bot lấy thẳng từ bảng `crm_products` / `facts` đã tiêu hóa, không bao giờ báo sai giá hay râu ông nọ cắm cằm bà kia.
  3. **Trạm 6.4 (`Sidecar Audit`):** Chạy ngầm phát hiện khách giận (`complaint`), khách sắp bỏ đi (`churn_risk`) hoặc nhân viên bỏ quên khách quá 10 phút (`bot_no_reply`) để tự động tạo phiếu việc trong `crm_activities` báo quản lý vào cứu đơn.

---

### Case Study 4: Bộ Định Tuyến Quyết Định & Trợ lý Điều hành cho Lãnh đạo (`Executive Router & Report Builder` — Quản trị doanh nghiệp)
* **Bối cảnh thực tế (Quân IT — Ví dụ `Jev/Kev Router` & `Report Builder` & `Công trường Biên Hòa`):**
  * Giám đốc hoặc quản lý gõ câu hỏi tự nhiên:
    * Câu 1: *"Làm cho tôi cái báo cáo doanh thu"*
    * Câu 2: *"Ngày mai công trường Biên Hòa có đổ bê tông sàn tầng 5 được không?"*
* **Tại sao "nhồi hết vào LLM" thất bại?**
  * Với Câu 1: Nếu để LLM tự cộng số từ lịch sử chat để viết báo cáo, nó sẽ cộng thiếu dòng và bịa số. Trong khi công ty đã có sẵn module phần mềm cố định là **`Report Builder`** tính toán chuẩn 100% từ SQL.
  * Với Câu 2: Câu trả lời phụ thuộc vào 3 nguồn sự thật khác nhau: (a) Tiến độ cốt thép tầng 5 trong DB SQL đã xong chưa? (b) Quy định kỹ thuật trong file PDF có cấm đổ bê tông khi mưa trên $X$ mm không? (c) Dự báo thời tiết ngày mai tại Biên Hòa qua API thời tiết có mưa lớn không?
* **Cách AI Doanh nghiệp giải quyết:**
  * Dùng **`Jev/Kev SLM Router` (Trạm 2)** phân tích câu hỏi trong `< 20ms`:
    * Nếu câu hỏi thiếu tham số (như *"Làm báo cáo doanh thu"* nhưng chưa nói tháng nào, chi nhánh nào) $\rightarrow$ **Bắn `Clarification Question` hỏi lại sếp ngay**.
    * Nếu câu hỏi đã đủ tham số và khớp với tính năng có sẵn (`Report Builder`) $\rightarrow$ **Điều hướng thẳng sang chạy tool `Report Builder` (`0` gọi LLM bịa báo cáo)**.
    * Nếu là câu hỏi điều hành đa nguồn (như *công trường Biên Hòa*) $\rightarrow$ Đi qua **Trạm 3 (Hybrid Search tìm PDF quy định) + Trạm 4 (Context Builder lấy SQL tiến độ) + Trạm 5 (Gọi MCP Weather API Biên Hòa & MCP Calculator)** để gom đủ 3 sự thật vào 1 gói `ContextPackage`, rồi mới cho **Trạm 6 (LLM + Khóa số 6 chiều)** tổng hợp câu trả lời trình sếp.

---

### Case Study 5: Tra cứu Quy chế, Hợp đồng, Bảng giá có Hiệu lực Thời gian & Xung đột Đa nguồn (`Temporal & Authority-Aware RAG` — Pháp chế, Nhân sự, Kinh doanh)
* **Bối cảnh thực tế (`ragbot 130` & `EAIS S6/S7`):**
  * Trong doanh nghiệp, một quy định hoặc bảng giá luôn thay đổi theo thời gian: Quyết định năm 2024 quy định phụ cấp ăn trưa là `30.000đ`, đến năm 2025 ra Phụ lục sửa đổi tăng lên `45.000đ`, đến năm 2026 ra Thông báo số 999 bãi bỏ khoản phụ cấp X.
  * Đồng thời, về cùng một con số (ví dụ tiến độ hoặc giá bán), báo cáo của nhân viên trên Zalo ghi một số (`100.000đ`), nhưng hợp đồng/bảng giá PDF có dấu đỏ của Giám đốc ghi một số khác (`120.000đ`).
* **Tại sao Vector RAG thông thường thất bại?**
  * Vector DB thông thường chỉ đo độ giống nhau của câu chữ (`Cosine Similarity`), nên nó bốc cả văn bản năm 2024 (đã hết hạn) lẫn văn bản đã bị bãi bỏ lên cho LLM trả lời sai quy định hiện hành!
* **Cách AI Doanh nghiệp giải quyết:**
  * **Tiền lọc cứng 4 lớp (`Hard Pre-Filter` ở Trạm 3.1):** Lọc theo `Tenant` + `Role` + `Scope` + **Hiệu lực thời gian (`EffectiveFrom <= AsOf < EffectiveTo` và `SupersededBy == ""`)** TRƯỚC khi tìm kiếm.
  * **Hòa giải Nguồn Sự Thật (`Source of Truth Reconciler` ở Trạm 1.6 & 4.2):** So sánh thẩm quyền (`Authority`: Hợp đồng ký `100` > Quản lý `80` > Sale `60`) và dung sai (`Tolerance`). Nếu 2 nguồn ngang quyền mâu thuẫn nhau $\rightarrow$ Đóng dấu **`Conflicts`** bắt buộc báo cáo rõ cả 2 nguồn kèm mã trích dẫn.

---

### Case Study 6: Thị giác máy tính Chuyên biệt tại Nhà máy, Kho bãi & Kiểm tra Biên lai (`Domain Computer Vision` — `YOLO + Roboflow`)
* **Bối cảnh thực tế (Quân IT & `5.371` ảnh trong `uat_workgpt_ai`):**
  * Tại nhà máy/công trường: Camera giám sát cần đếm chính xác số lượng bao hàng lên băng chuyền, nhận diện xe ra vào cổng, kiểm tra công nhân có đội mũ bảo hộ không dưới góc lắp camera cố định và ánh sáng bụi bặm.
  * Trên kênh chat Zalo (`uat_workgpt_ai`): Khách hàng gửi **`5.371` bức ảnh** (ảnh chụp màn hình chuyển khoản ngân hàng để xác nhận thanh toán, ảnh chụp sản phẩm bị lỗi để đòi bảo hành).
* **Cách AI Doanh nghiệp giải quyết:**
  * Không dùng LLM đa phương thức khổng lồ tốn tiền và chậm cho từng khung hình camera.
  * Đưa tập ảnh thực tế tại đúng góc camera / đúng mẫu biên lai lên **Roboflow** để gán nhãn, tăng cường dữ liệu (*Augmentation*) và Fine-tune model **YOLO** gọn nhẹ chạy tốc độ cao (`< 10ms/ảnh`), sau đó đẩy số liệu đếm được/số tiền đọc được về **Trạm 1.5 (Cổng Đối Soát Toán Học)** để khớp với đơn hàng trong DB!

---

## PHẦN 2. 7 ĐẶC ĐIỂM BẤT BIẾN (DNA CHUNG) CỦA MỌI HỆ THỐNG AI DOANH NGHIỆP THÀNH CÔNG

Từ 6 Case Study trên, ta rút ra **7 đặc điểm cốt lõi** phân biệt một hệ thống **Enterprise AI thật sự** với các bản demo chatbot B2C thông thường:

| STT | Đặc điểm sống còn của AI Doanh nghiệp |Chatbot B2C / "Slap AI" (95% thất bại) | Kiến trúc Chuẩn Quân IT / EAIS (5% thành công) |
| :-: | :--- | :--- | :--- |
| **1** | **Trách nhiệm Pháp lý & SLA (Sai số = Đền tiền)** | Chấp nhận câu trả lời "đúng khoảng 90–95%", sai thì xin lỗi người dùng. | **Sai 1 con số trong báo cáo/đơn hàng = `0 điểm`**. Mọi phép tính và con số đều bị khóa bởi Cổng Toán Học (Trạm 1.5) và Khóa Số 6 Chiều (Trạm 6.2). |
| **2** | **Đầu vào luôn là "Vùng xám 95%" cực bẩn & đa kênh** | Giả định người dùng gõ tiếng Việt chuẩn, tài liệu sạch sẽ. | Xử lý trực diện tiếng Việt không dấu (`restoreDiacritics`), số viết tắt (`"520k"`, `"520 cành"`), tin gửi đúp/sửa lại (`TR1–TR3`), bảng PDF mất khung kẻ. |
| **3** | **Biết "Hỏi Lại" & "Biết Im" (`Fail-Closed`)** | Câu hỏi mơ hồ vẫn cố đoán mò để sinh ra câu trả lời nghe cho mượt. | Thiếu tham số hoặc trùng tên nhiều sản phẩm $\rightarrow$ **Dừng lại bắn `Clarification Question` (Trạm 2.3)**. Không có tài liệu đủ điểm $\rightarrow$ **Biết im (`MinScore / Cliff Filter`)**. |
| **4** | **AI không làm thay phần mềm cố định (`Tool/SQL First`)** | Nhồi dữ liệu vào prompt bắt LLM tự cộng tiền, tự vẽ báo cáo. | Đã có dữ liệu cấu trúc hoặc công cụ cố định (`Report Builder`, `SQL Fact`, `MCP Calculator`) $\rightarrow$ **Router lái thẳng vào Tool/SQL (`0` gọi LLM bịa số)**. |
| **5** | **Tôn trọng Thời gian (`AsOf`), Thẩm quyền (`Authority`) & Phân quyền (`RLS`)** | Mọi đoạn văn trong Vector DB đều bình đẳng như nhau, ai hỏi cũng thấy. | Khóa cứng PostgreSQL `RLS FORCE` theo Tenant, lọc quyền theo `Role`, loại bỏ văn bản hết hạn theo `AsOf`, phân xử xung đột theo `Authority` & `Tolerance`. |
| **6** | **Thực thi Hành động Ghi có Kiểm chứng Đọc ngược (`ReadBack Verify`)** | Cho Agent gọi thẳng API/SQL sửa DB mà không kiểm tra hậu quả. | Đi qua 8 chốt `C0 -> C7`: Kiểm quyền kép $\rightarrow$ Tự tính lại số từ `sourceoftruth` $\rightarrow$ Ghi Atomic 1 Transaction $\rightarrow$ **Mở Transaction mới đọc ngược kiểm chứng (`C6`)**. |
| **7** | **Hộp Trắng 100% (`White-box Trace`) & Tối ưu Kinh tế bằng `SLM Fine-tuning`** | Hộp đen: khi trả lời sai không biết lỗi ở đâu; đốt tiền gọi Frontier LLM cho mọi việc. | Ghi `AuditTrace` (`S10`) cho từng bước `S0 -> S9`. Thu hoạch log đã qua kiểm chứng toán học để Fine-tune LoRA cho SLM trên **Tinker** (giảm 95% độ dài prompt & chi phí). |

---

## PHẦN 3. SOI CHIẾU LUỒNG MINDSET QUÂN IT VÀO DỰ ÁN CHÚNG TA ĐANG LÀM: RÚT RA ĐƯỢC GÌ?

Hiện tại trong tay bạn đang có **3 khối tài sản kỹ thuật** nằm ngay trên máy local này:
1. **Dữ liệu Doanh nghiệp Thật (`uat_workgpt_ai` trên PostgreSQL Local `127.0.0.1:25433`):** `160` bảng, `152.894` dòng dữ liệu thật của một hệ thống Omnichannel Chat + CRM + Call Center.
2. **2 Repo Production từ Server `130` ([admin_workgpt_dev](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev) & [ragbot](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot)):** Hệ thống đang chạy thực tế ngoài đời.
3. **Repo Lõi Kiểm Soát AI ([enterprise-ai-control-layer (EAIS)](file:///home/luannt/application/opensource/enterprise-ai-control-layer)):** Hệ thống Go 1.26 được thiết kế theo đúng chuẩn các cổng kiểm soát tất định (`S0 -> S10`, `TR1 -> TR3`, `C0 -> C7`).

Khi đặt cả 3 khối này lên bàn mổ đối chiếu với **7 Trạm của Mindset Quân IT**, ta rút ra **4 Phát Hiện Đắt Giá Nhất** sau đây:

---

### Phát hiện 1: Tại sao `uat_workgpt_ai` + 2 repo `130` có mỏ dữ liệu cực giàu ở thượng nguồn nhưng hạ nguồn CRM lại bị bỏ đói (`0` dòng)?
Khi soi code của [admin_workgpt_dev](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/admin_workgpt_dev) và [ragbot](file:///home/luannt/application/opensource/audit-ai-flow-enterprise/ragbot) trên server `130`, ta thấy:
* **Điểm mạnh đã làm rất tốt của `130`:**
  1. Đã xây được **Trạm 0 (Thu nhận đa kênh)**: Gom được 12 kênh chat, file upload, cuộc gọi về bảng `zalo_workgpt_messages` (`92.356` dòng).
  2. Đã xây được **Trạm 2 (`Kev /v1/systemone` SLM Router)** và **Trạm 3 (`Qdrant Hybrid Dense + Sparse BM25 RRF` + `Reranker Safety-Net & Cliff Filter`)** trong `ragbot`.
  3. Đã có ý tưởng **Trạm 6.4 (`Sidecar Audit`)** ghi ra `1.189` dòng cảnh báo `churn_risk`, `bot_no_reply`, `complaint` trong bảng `zalo_workgpt_audit_messages`.
* **Điểm đứt gãy chí mạng của `130` (so với Mindset Quân IT):**
  1. **Thiếu hoàn toàn Trạm 1 (`Data Digestion` + Cổng Đối Soát Toán Học):** Tin nhắn chảy vào `zalo_workgpt_messages` chỉ nằm chết ở dạng chữ thô hoặc đẩy đi nhúng Vector, **chưa có bộ tiêu hóa tất định** để bóc SĐT, sản phẩm, đơn hàng và kiểm tra toán học ($\sum \text{con} == \text{Total}$) trước khi nạp vào các bảng `crm_persons`, `crm_products`, `crm_orders`. Đó là lý do các bảng `crm_*` này có schema rất đẹp nhưng lại có **`0` dòng dữ liệu**!
  2. **Thiếu Trạm 1.6 & 4.2 (`Source of Truth Reconciler` & Phát hiện xung đột):** Khi giá sản phẩm trong tin nhắn Zalo khác với giá trong file PDF/Google Sheet, `ragbot` chưa có bộ phân xử theo thẩm quyền (`Authority`) và dung sai (`Tolerance`).
  3. **Thiếu Trạm 5.2 (`C0 -> C7 Controlled Write & ReadBack Verify`):** Chưa có đường ống khóa an toàn 8 chốt khi AI thực hiện lệnh tạo đơn hàng / ghi vào DB.
  4. **Thiếu Trạm 6.2 (`6-Dimensional Numeric Fidelity Guard`):** Sau khi LLM trong `ragbot` viết câu trả lời xong, nó gửi thẳng ra cho khách mà **chưa có bộ đếm số độc lập `CountNumbers` và đối chiếu 6 chiều** để chặn khi LLM báo sai giá hoặc gán nhầm giá của mã `TA135` sang `TA134`!

---

### Phát hiện 2: `enterprise-ai-control-layer` (EAIS) lại đang có sẵn chính xác những mắt xích mà `130` và `uat_workgpt_ai` đang thiếu!
Nhìn sang [enterprise-ai-control-layer](file:///home/luannt/application/opensource/enterprise-ai-control-layer), bạn sẽ thấy một sự bù trừ hoàn hảo đến kinh ngạc:
* Toàn bộ những cái `130` đang thiếu để đạt chuẩn Quân IT thì **EAIS đã code sẵn và có 2.475 bài test bảo vệ**:
  * Đã có **Bộ chuẩn hóa số/đơn vị tiếng Việt tất định (`S2`)** tại [data/normalization/vietnamese.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/normalization/vietnamese.go).
  * Đã có **Khử trùng 3 tầng `TR1/TR2/TR3` & `settle()`** tại [execution/reports/service.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/reports/service.go).
  * Đã có **Bộ Hòa giải Nguồn Sự Thật (`Authority` + `Tolerance` + `StatusContested`)** tại [data/sourceoftruth/reconciler.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/data/sourceoftruth/reconciler.go).
  * Đã có **Cổng Hỏi Lại (`RouteClarification`) & Cổng Câu hỏi Xác nhận Đúng/Sai (`Confirmation Gate` fail-closed)** tại [intelligence/router/router.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/router/router.go).
  * Đã có **Tiền lọc hiệu lực thời gian `AsOf` + Khôi phục dấu tiếng Việt theo cặp từ `restoreDiacritics` + Mở rộng cửa sổ bảng `extendTableWindow`** tại [intelligence/rag/rag.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/rag/rag.go).
  * Đã có **Đường ống thực thi lệnh ghi 8 chốt `C0 -> C7` có `ReadBack Verify`** tại [execution/commands/executor.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/execution/commands/executor.go).
  * Đã có **Cổng Khóa Số Liệu 6 Chiều (`CountNumbers` + `BindClaims` 6 chiều)** tại [reliability/validation/validator.go](file:///home/luannt/application/opensource/enterprise-ai-control-layer/reliability/validation/validator.go).
* **Vậy EAIS đang thiếu cái gì?**
  * EAIS hiện mới chỉ được cắm với dữ liệu giả lập của ngành xây dựng công trường ([tenants/construction/pack/](file:///home/luannt/application/opensource/enterprise-ai-control-layer/tenants/construction/pack/)), **chưa được cắm vào một mỏ dữ liệu doanh nghiệp đa kênh sống động 152.894 dòng như `uat_workgpt_ai`** và chưa có bộ Adapter `Data Digestion` chuyên biệt để tiêu hóa `zalo_workgpt_messages` sang hệ bảng `crm_orders` / `crm_products` / `crm_persons`!

---

### Phát hiện 3: Bảng Ma Trận Hợp Nhất — Ghép 3 mảnh lại ta được Hệ thống AI Doanh nghiệp Hoàn chỉnh 100%

| Trạm trong Luồng Quân IT | Lấy gì từ `uat_workgpt_ai` (Local PG `25433`)? | Lấy tinh hoa gì từ 2 Repo `130` (`admin` + `ragbot`)? | Lấy khung lõi nào từ `enterprise-ai-control-layer` (`EAIS`)? |
| :--- | :--- | :--- | :--- |
| **Trạm 0: Thu nhận Đa kênh & RLS** | `92.356` tin nhắn 12 kênh, `6.816` file, `653` cuộc gọi | Cơ chế kết nối đa kênh & đồng bộ media | Khóa bảo mật 3 lớp PostgreSQL `RLS FORCE` + chặn superuser (`pgstore`) |
| **Trạm 1: `Data Digestion` & Cổng Toán học** | Đầu vào: `zalo_workgpt_messages` (`3.323` tin đơn hàng, `2.654` tin SĐT, `206` thẻ danh thiếp)<br>Đầu ra: `crm_persons`, `crm_products`, `crm_orders`, `facts` | Quy tắc nhận diện luồng hội thoại bán hàng & thẻ danh thiếp Zalo | `TR1–TR3 Dedup` + `vietnamese.go` (`S2`) + `EntityResolver` (`S3`) + **Cổng Toán học $\sum = \text{Total}$** + `sourceoftruth.Reconciler` |
| **Trạm 2: `Jev/Kev SLM Router`** | Các câu hỏi thật của khách hàng & nhân viên sale trong lịch sử chat | Tư duy gọi SLM phản xạ nhanh `/v1/systemone` lấy phân phối xác suất | `intent/detector.go` (`S4`) + `models/decide.go` (`typed_questions`) + `router.go` (`S5`: `RouteClarification` & `Confirmation Gate`) |
| **Trạm 3: `Vector + Hybrid Search`** | `140` PDF, `53` XLSX, `98` DOCX, `39` Google Sheets, `131` System Prompts | `Qdrant Dense + Sparse BM25 RRF` + `Reranker Safety-Net & Cliff Filter` | Tiền lọc 4 lớp (`AsOf` + Luật im khi bãi bỏ) + `restoreDiacritics` + `IDF + Vector RRF` + `extendTableWindow` |
| **Trạm 4: `Context Builder (RAG)`** | Kết hợp số liệu từ bảng `crm_orders`/`crm_products`/`facts` + tài liệu quy định | Quản lý ngữ cảnh hội thoại nhiều lượt | Lắp ráp `ContextPackage` + Lọc chiều `AsksOf` + Phát hiện xung đột chéo `Conflicts` (`S6–S7`) |
| **Trạm 5: `MCP Tools & Actions`** | Ghi đơn hàng vào `crm_orders`, tạo phiếu việc vào `crm_activities` | Các webhook/tool kết nối CRM & ABMS | Bộ tính gộp tất định (`ComputeAggregate`) + **Đường ống 8 chốt `C0 -> C7` có `ReadBack Verify`** |
| **Trạm 6: `LLM + 6D Fidelity Guard & Sidecars`** | Bảng `zalo_workgpt_audit_messages` (`1.189` ca rủi ro) & `crm_merge_suggestions` | Luồng worker chấm `churn_risk`, `complaint`, `bot_no_reply` | Chế độ trả lời `Template 0-LLM` / `Extractive` / `LLM` (`S8`) + **Khóa số 6 chiều `validator.go` (`S9`)** + `AuditTrace` (`S10`) |
| **Trạm 7: `Domain Fine-tuning`** | `5.371` ảnh Zalo + tập đơn hàng đã qua Cổng Toán học `VERIFIED` | Tập prompt thực tế từ `zalo_workgpt_prompt` | Xuất `Golden Dataset` từ `AuditTrace` để Fine-tune SLM trên **Tinker** & YOLO trên **Roboflow** |

---

### Phát hiện 4: Kết luận Chiến lược — Bước đi thông minh nhất cho dự án của bạn ngay bây giờ

1. **Không vứt bỏ cái nào, và không viết lại từ con số 0 những thứ EAIS đã có 2.475 bài test:**
   * Dùng **Local PostgreSQL `127.0.0.1:25433/uat_workgpt_ai`** làm **Thao trường Dữ liệu Thật (Enterprise Data Lab)**.
   * Dùng **[enterprise-ai-control-layer](file:///home/luannt/application/opensource/enterprise-ai-control-layer)** làm **Bộ Não Kiểm Soát Trung Tâm (Core Control Engine `S0 -> S10`)**.
2. **Đặt nhát cuốc đầu tiên vào đúng chỗ tạo ra giá trị lớn nhất đang bị bỏ trống (`0` dòng):**
   * Đó chính là **Trạm 1 (`Data Digestion`) trên Local PostgreSQL `127.0.0.1:25433/uat_workgpt_ai`**:
     * Viết bộ tiêu hóa đọc `92.356` tin nhắn trong `zalo_workgpt_messages` على máy local $\rightarrow$ chạy qua bộ chuẩn hóa tiếng Việt + Cổng đối soát toán học $\rightarrow$ **bơm dữ liệu sạch trực tiếp vào các bảng đang rỗng trên DB local (`crm_persons`, `crm_merge_suggestions`, `crm_products`, `crm_orders`, `crm_order_items`, `crm_activities`) và bảng `facts` của EAIS**.
   * Ngay khi các bảng này trên DB local `127.0.0.1:25433` có dữ liệu thật đã qua kiểm chứng toán học, toàn bộ **Trạm 2 (`Router`) $\rightarrow$ Trạm 3 & 4 (`Hybrid Search + Context Builder`) $\rightarrow$ Trạm 5 (`C0..C7`) $\rightarrow$ Trạm 6 (`Fidelity Guard 6 chiều`)** của EAIS sẽ sống dậy và chạy được ngay lập tức trên chính dữ liệu kinh doanh thật của bạn!
