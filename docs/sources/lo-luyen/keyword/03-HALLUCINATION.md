# 03. Hallucination: model sinh câu nghe hợp lý nhưng không đúng, và nói rất tự tin

> **Đọc trước:** `01-LLM.md` (5.2.6–5.2.9: bốc theo xác suất, vòng lặp sinh, huấn luyện), `02-CONTEXT-WINDOW.md` (5.2.4–5.2.5: nhiễu, đưa vào ≠ được dùng đúng).
> **Mục tương ứng trong roadmap:** 0.4 (chia đôi với 01, README mục 4). Mục 3.7 thuộc tệp 10, mục 5.4 thuộc tệp 08; tệp này chỉ dùng lại ý của chúng ở 5.2.5.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người chịu trách nhiệm đưa bot vào việc dính tiền (báo dầu, định mức, duyệt chi),
> **tôi muốn** hiểu vì sao model nói sai mà vẫn rất tự tin, các **kiểu** sai khác nhau, và cách bắt từng kiểu bằng code,
> **để** không bao giờ giao cho khách một con số hay một khẳng định chưa được kiểm, và biết chính xác bộ kiểm của mình **bắt** được gì, **lọt** gì.

**Kịch bản dùng thật:**
- Bot trả lời: "Theo quy định QT-01, máy đào được đổ tối đa 450 lít mỗi lần."
- Mã QT-01 có thật. Con số 450 thì không có ở đâu cả, quy định ghi 400.
- Câu trả lời trôi chảy, dẫn nguồn đàng hoàng, nên người đọc tin.
- Sau keyword này anh nói được câu đó thuộc kiểu bịa nào, vì sao model sinh ra nó, bộ kiểm nào bắt được nó và bộ kiểm nào để lọt.

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| Keyword 01, 02 đã xong | `SO.md` có khối kw01, kw02 đủ ô DoD |
| Mã thực hành có sẵn, test xanh | `cd lab && GOTOOLCHAIN=local go test ./kw03/...` in `ok` |
| Thí nghiệm 2, 3, 4: subllm chạy, `lab/.env` đã điền | `curl -s "$LO_SUBLLM_URL/healthz"` in `ok` |

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | câu "vì sao model bịa" | giải thích | nêu ≥ 4 nguyên nhân **từ cơ chế** (mục tiêu huấn luyện, tự hồi quy, không có trạng thái "không biết", thưởng sự tự tin, sự kiện hiếm) | 5.2.2, câu 1 |
| AC2 | 8 câu trả lời sai | phân loại | gọi đúng tên kiểu bịa cho từng câu (bịa số, sai đơn vị, gán nhầm nguồn, đảo phủ định, trộn chủ thể, bịa mã, tiền đề sai, lời khai hành động) | 5.2.3, TN1, câu 2 |
| AC3 | câu "hỏi lại model xem nó có chắc không" | phản biện | giải thích vì sao độ tự tin trong giọng văn không mang thông tin, và tự chấm của model không phải bằng chứng | 5.2.4, câu 3 |
| AC4 | một bộ kiểm số | được hỏi "bắt hết bịa chưa" | chỉ ra ≥ 2 kiểu **lọt** (sai chủ thể, đảo nghĩa) và cần bộ kiểm nào nữa | TN1, TN4, câu 4 |
| AC5 | một bot RAG | thiết kế chống bịa | đặt đúng 3 tầng: trước khi sinh, lúc sinh, sau khi sinh; nói tầng nào **bắt buộc** | 5.2.5, câu 5 |
| AC6 | câu hỏi có tiền đề sai ("vì sao máy 09 hỏng") | xử lý | chặn bằng code **trước** model, không trông vào model; nói được EAIS @`f24c0e9` chặn tới đâu: câu không khớp ý định nào bị từ chối, câu đòi lượng thiếu máy được hỏi lại (S4 / S5); câu tri thức mang tiền đề sai vẫn tới model nếu có đoạn khớp | TN2, câu 6 |
| AC7 | EAIS | chỉ ra 5 nhóm bộ kiểm của S9 (6 hàm: nhóm "kiểm lượng" gồm `ForbidDimensions` và `ForbidUnitWords`) và việc gì xảy ra khi trượt | `Fidelity`, `BindClaims`, `Bound`, kiểm chủ thể, kiểm lượng; trượt thì không giao như thành công; nói được bộ kiểm chủ thể đang tắt ở pack construction vì sao | 5.6 |
| AC8 | một con số trong câu trả lời | được hỏi "số này lấy từ đâu mới đúng" | xếp đúng loại (giao dịch · định mức · tính ra · người báo · model sinh), nói nguồn thẩm quyền của loại đó, và nói EAIS hiện **chặn** loại nào khi số lấy từ tài liệu | 5.2.8, câu 8 |

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy đủ 4 thí nghiệm. Đầu ra subllm lưu ở `lab/runs/kw03-*.txt`.
- [ ] Thí nghiệm 4: với mỗi câu bộ kiểm cho qua, **tự đọc** xem có thật đúng không, ghi số câu lọt vào `SO.md`.
- [ ] `go test ./kw03/kiemso` xanh, và đã thử ít nhất một đột biến của bộ kiểm (bỏ xử lý dấu chấm nghìn, hay tắt luật mơ hồ) và thấy test đỏ (`lab/cong/dotbien`).
- [ ] Đã trả lời 8 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC8.
- [ ] Các thí nghiệm subllm ghi nhãn **SMOKE** (3–5 lần): không kết luận tỉ lệ bịa.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** hiểu bịa đủ để thiết kế hệ **không giao câu bịa** cho người dùng (AC1–AC8).

**Spec:**
- **Gồm:** định nghĩa (đúng với thế giới so với đúng với nguồn); nguyên nhân từ cơ chế; 8 kiểu bịa; vì sao tự tin; 3 tầng chống bịa; đo tỉ lệ bịa; bộ kiểm số.
  - **Theo phiếu** (`README.md` mục 2, Gồm): đo bằng ca âm: 5.2.7 · kiểu gán nhầm bằng chứng: kiểu 8 ở 5.2.3 (ca CI/CD của QIT, `qit/15:92`).
- **Không gồm:** các kỹ thuật chống bịa bên trong model (huấn luyện lại), chấm bằng model khác (keyword 08 nói giới hạn của nó).

### 5.1 Diagram (workflow)

**Một câu:** hallucination (bịa) là khi model sinh ra một khẳng định **nghe hợp lý** nhưng **không đúng**, hoặc **không có nguồn nào đỡ**. Nó không phải lỗi hiếm, mà là hệ quả **bình thường** của cơ chế đoán chữ.

```text
  câu hỏi + ngữ cảnh ──► LLM đoán token (01: 5.2.7) ──► câu trả lời trôi chảy, giọng chắc chắn
                                                              │
                         ┌────────────────────────────────────┤ không có bước nào trong model
                         │                                    │ hỏi "câu này có đúng không?"
                         ▼                                    ▼
          ĐÚNG với nguồn đã đưa                   SAI / KHÔNG CÓ NGUỒN (bịa)
                                                  · số sai · gán nhầm nguồn · đảo nghĩa · trộn chủ thể …

  ┌─────────────────── CHỐNG BỊA = PHẦN MỀM, 3 TẦNG ──────────────────────┐
  │ TRƯỚC khi sinh : đưa đúng nguồn (RAG, tool) · kiểm thực thể có tồn tại  │
  │ LÚC sinh       : số do CODE chèn · mỗi ý phải trích nguồn                │
  │ SAU khi sinh   : CODE kiểm số / mã / ràng ý vào đoạn / chủ thể           │
  │                  trượt → KHÔNG giao như thành công (trả mẫu dự phòng)    │
  └─────────────────────────────────────────────────────────────────────────┘
```

---

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Hai nghĩa của "đúng"

| Đúng với | Câu hỏi kiểm | Ví dụ sai |
|---|---|---|
| **thế giới** (factuality) | điều này có thật không? | "Hà Nội là thủ đô của Lào" |
| **nguồn đã đưa vào** (faithfulness, groundedness) | điều này có trong tài liệu / dữ liệu đã đưa không? | tài liệu ghi 400, câu trả lời ghi 450 |

Với phần mềm doanh nghiệp, nghĩa thứ hai quan trọng hơn: **nguồn của công ty là thẩm quyền**. Một câu "đúng với thế giới" mà không có trong quy định của công ty vẫn là câu không được giao. Ví dụ: "theo thông lệ ngành, máy đào thường được đổ 500 lít".

#### 5.2.2 Vì sao model bịa: suy thẳng từ cơ chế

Không cần thuộc lòng; mỗi nguyên nhân là một dòng của keyword 01.

1. **Mục tiêu huấn luyện là "đoán token hợp lý", không phải "nói đúng".**
   - Chặng tiền huấn luyện thưởng cho việc đoán đúng **chữ tiếp theo trong văn bản**.
   - Văn bản trên mạng có cả đúng lẫn sai, và không có nhãn "câu này đúng".
   - Nên model giỏi tạo câu **giống** câu thật, không giỏi phân biệt thật giả (01: 5.2.8).
2. **Tự hồi quy không quay lại sửa.**
   - Lỡ bốc một con số sai thì các token sau được sinh **dựa trên** con số đó.
   - Câu sau thường còn "giải thích" cho con số sai, cho liền mạch (01: 5.2.7).
   - Sai chồng sai như vậy gọi là "quả cầu tuyết" (snowball).
3. **Không có trạng thái "không biết" riêng.**
   - Ở mỗi bước, model **luôn** có một phân phối xác suất và **luôn** bốc được một token.
   - "Tôi không biết" chỉ là một chuỗi token như mọi chuỗi khác. Nó chỉ được chọn khi chuỗi đó có xác suất cao, mà điều này không gắn với việc model có thông tin hay không.
4. **Chặng học theo sở thích thưởng sự tự tin.**
   - Người chấm thường thích câu trả lời đầy đủ, chắc chắn hơn câu "không rõ" (01: 5.2.8).
   - Nhiều bộ đánh giá cũng chấm 0 điểm cho "không biết" và cho điểm khi đoán trúng. Vì vậy **đoán** có lợi hơn **bỏ trống**.
5. **Sự kiện hiếm, riêng tư thì liên hệ yếu.**
   - "Máy 03 của kho B đổ bao nhiêu hôm qua" không có trong dữ liệu huấn luyện.
   - Model chỉ biết **khuôn** của câu trả lời ("máy X đổ N lít"), rồi bốc N.
   - Thí nghiệm bigram (01, TN4) là bản thu nhỏ: kho toàn câu đúng mà vẫn ra "máy 07 đổ 410".
6. **Ngữ cảnh thiếu hoặc nhiễu** (02: 5.2.4–5.2.5):
   - thiếu thông tin thì model lấp chỗ trống bằng thứ nghe hợp lý;
   - có mồi nhử thì lấy nhầm dòng bên cạnh.

#### 5.2.3 Tám kiểu bịa (ví dụ trong miền kho dầu)

| # | Kiểu | Ví dụ (bằng chứng ghi: máy đào ≤ 400 L, xe tải ≤ 250 L; 05/11 máy 05 đổ 410 L, phiếu PD-22) | Bộ kiểm nào bắt |
|---|---|---|---|
| 1 | **Bịa số** | "máy đào tối đa 450 lít" | kiểm số có trong bằng chứng |
| 2 | **Sai đơn vị, sai cách viết số** | tài xế nhắn "4k lít", báo cáo ghi "4 L" | chuẩn hoá số rồi kiểm số |
| 3 | **Gán nhầm nguồn** | "theo QT-01 …" mà QT-01 không nói vậy | ràng từng ý vào đoạn được dẫn |
| 4 | **Đảo phủ định** | bằng chứng "không vượt 400 lít", câu trả lời "được đổ vượt 400 lít" | **không** bộ kiểm số nào bắt: số vẫn đúng |
| 5 | **Trộn chủ thể** | "máy đào tối đa 250 lít" (250 là của xe tải) | kiểm số **để lọt**, vì 250 có trong bằng chứng. Phải kiểm chủ thể, kiểm ràng buộc đủ chiều |
| 6 | **Bịa mã, bịa nguồn** | "theo QT-17 …" (không có QT-17) | kiểm mã có trong bằng chứng |
| 7 | **Chạy theo tiền đề sai** | hỏi "vì sao máy 09 hỏng?" khi không có máy 09; model bịa lý do | kiểm thực thể **trước** khi hỏi model |
| 8 | **Lời khai hành động** (agent) | "đã chạy test, xanh hết", "đã deploy" mà không làm | đọc **lời gọi tool thật**, kết cục thật (keyword 08) |

Kiểu 2 là ca thật QIT kể: 🎙 "đổ 4k lí dầu cái anh em nhập vô cái báo cáo của người ta 4 L" (`qit/04:18`). Kiểu 8 cũng có ca thật: 🎬 QIT kể agent khẳng định đã deploy qua CI/CD, đưa cả bằng chứng, nhưng lần chạy đó là của người khác (`qit/15:92`).

**Một câu sai có thể mang nhiều nhãn cùng lúc.** Ví dụ "theo QT-01, máy đào tối đa 250 lít" vừa trộn chủ thể (kiểu 5) vừa gán nhầm nguồn (kiểu 3). Tám kiểu là danh sách để soát cho đủ, không phải tám ngăn kéo loại trừ nhau.

**Bài học từ bảng:** mỗi bộ kiểm chỉ bắt **một lớp** lỗi. Thí nghiệm 1 cho thấy một bộ kiểm số tốt vẫn để lọt kiểu 4 và kiểu 5.

#### 5.2.4 Vì sao nó nói tự tin: giọng văn không mang thông tin

- Giọng chắc chắn là **văn phong** model học được (5.2.2 mục 4), không phải phép đo độ đúng.
- Xác suất của từng token **không** phải xác suất câu đúng. Token "400" có thể có xác suất cao chỉ vì "400 lít" là cụm hay gặp.
- **Hỏi lại "anh có chắc không?"** chỉ là thêm một câu vào ngữ cảnh. Model sinh tiếp chữ hợp với câu đó, thường là xin lỗi rồi đổi đáp án, kể cả khi đáp án đầu đúng. Đây không phải kiểm, mà là thêm một lần bốc.
- **Cho model tự chấm bài mình** dính đúng lỗi "người chấm = người làm" trong luật của anh. LT kể agent 🎙 *"confidently stating that they found the smoking gun for the hundredth time, but it's actually not the real problem"* (`lt/01:25`).

#### 5.2.5 Chống bịa: ba tầng, tầng cuối bắt buộc

| Tầng | Làm gì | Giảm được | Không làm được |
|---|---|---|---|
| **Trước khi sinh** | đưa đúng nguồn (RAG, tool); kiểm thực thể có tồn tại (máy 09?); lọc bản hết hiệu lực; dặn "không có thì nói không có" | kiểu 6, 7; bớt kiểu 1 | không đảm bảo model **dùng** đúng nguồn (02: 5.2.5) |
| **Lúc sinh** | con số do **code** điền vào mẫu câu; bắt model trả về khuôn có trích nguồn **từng ý** | gần hết kiểu 1, 2 với câu số liệu | câu tri thức tự do vẫn phải để model viết |
| **Sau khi sinh** | **code** kiểm: số, mã, ràng ý vào đoạn, chủ thể, phủ định. Trượt thì **không giao**: trả mẫu "chưa kiểm được", hoặc trích nguyên văn đoạn | là **lưới cuối cùng**, bắt được cả lỗi tầng trên bỏ sót | chỉ bắt lớp lỗi mà mình đã viết bộ kiểm |

**Tầng sau khi sinh là bắt buộc.** Hai tầng trên giảm tỉ lệ bịa. Chỉ tầng này **chặn** câu bịa trước khi tới khách.

**Không phải chống bịa:**
- "dùng model mạnh hơn": giảm, không hết;
- "dặn model đừng bịa": là token trong ngữ cảnh, không phải cổng;
- "hỏi lại model có chắc không": 5.2.4;
- "cho một model khác chấm": có ích để **sàng lọc**, nhưng không được làm bằng chứng duy nhất khi kiểm bằng code làm được (`CLAUDE.md` EAIS §23; keyword 08).

#### 5.2.6 Biết im (abstain) là một tính năng, không phải thất bại

Khi không có bằng chứng đủ tốt, câu trả lời đúng là "không có trong tài liệu" hoặc "cần hỏi lại". EAIS gọi đó là nguyên lý P5: mơ hồ phải hiện ra, không đoán im lặng.

Muốn hệ "biết im" thì:
- bộ câu đo phải có **ca âm**, tức câu mà đáp án đúng là "không có";
- phải đếm cả hai kiểu sai:
  - **im oan:** có đáp án mà hệ nói không có;
  - **bịa:** không có đáp án mà hệ vẫn trả lời.

Một hệ không bao giờ im thì chắc chắn có bịa, chỉ là chưa đo.

#### 5.2.7 Đo tỉ lệ bịa

- **Bộ câu soạn trước**, có đáp án và có ca âm. Chạy **k lần** mỗi câu (01: 5.2.9).
- Đếm theo **khẳng định**, không theo câu: một câu trả lời có 3 con số mà sai 1 thì vẫn là câu sai.
- Tách hai số:
  - bao nhiêu câu bịa **sinh ra** (đo model);
  - bao nhiêu câu bịa **lọt tới người dùng** (đo cả hệ, sau bộ kiểm).

  Số thứ hai mới là số khách cảm nhận.
- Đo cả **bộ kiểm**: cố tình đưa câu bịa vào, xem có bị bắt không (phép thử đột biến, keyword 08). Thí nghiệm 1 làm đúng việc này ở quy mô nhỏ.
- **Không dùng một con số "độ chính xác" duy nhất.** Bộ kiểm chặn **mọi** câu thì bắt được 100 % câu bịa nhưng vô dụng. Phải đo cùng lúc:

  | Số đo | Trả lời câu hỏi |
  |---|---|
  | câu sai **lọt** (false accept) | bao nhiêu câu sai vẫn tới tay người hỏi |
  | câu đúng **bị chặn** (false reject) | bao nhiêu câu đúng bị chặn oan |
  | **im sai** (false abstain) | có dữ liệu mà hệ vẫn nói "không có" |
  | **bắt được trên lỗi cài sẵn** | trong các lỗi cố tình cài, bộ kiểm bắt bao nhiêu |
  | tiền và độ trễ | độ tin tăng thêm phải trả bao nhiêu |

- **Cỡ mẫu.** 3–5 lần gọi chỉ là **SMOKE**: thấy hiện tượng có thể xảy ra, không đủ để nói tỉ lệ. Muốn nói tỉ lệ thì cần bộ câu có nhãn (đủ / thiếu / mồi nhử / trộn), mỗi điều kiện ≥ 20 mẫu, và báo cả khoảng dao động.

#### 5.2.8 Số nào được lấy từ đâu

Cùng là "lít dầu", nhưng hai câu dưới cần **hai nguồn khác hẳn nhau**:
- "máy đào được đổ **tối đa** bao nhiêu lít mỗi lần?" → định mức, nằm trong **văn bản quy định còn hiệu lực** (QT-01);
- "ngày 05/11 máy 05 **đã đổ** bao nhiêu lít?" → lượng phát sinh, nằm trong **sổ giao dịch** (phiếu xuất kho, database).

Phân loại dưới đây do một agent ngoài đề xuất khi soát tệp này (ĐỀ XUẤT, chưa phải luật của EAIS):

| Loại | Ví dụ | Nguồn có thẩm quyền |
|---|---|---|
| giao dịch (`TRANSACTIONAL_FACT`) | máy 05 đã đổ 410 L ngày 05/11 | database, sổ sự kiện |
| định mức (`POLICY_THRESHOLD`) | tối đa 400 L một lần với máy đào | văn bản quy định **còn hiệu lực**, đúng phiên bản |
| tính ra (`DERIVED_VALUE`) | tổng dầu 7 ngày | **code** tính từ dữ liệu giao dịch |
| người báo (`USER_ASSERTION`) | tài xế nhắn "đổ 4k" | đầu vào **chưa xác thực**: phải chuẩn hoá và đối chiếu |
| model sinh (`MODEL_GENERATED`) | model tự nêu 450 L | **không bao giờ** là bằng chứng |

**EAIS hiện làm gì** (`SOURCE_VERIFIED` @`f24c0e9`, chưa chạy test):
- `ForbidDimensions` (`reliability/validation/knowledge.go:329-348`) chặn **mọi** lượng thuộc chiều đo của chỉ số nghiệp vụ trong câu trả lời lấy từ tài liệu. Hàm được gọi ở `core/pipeline/ask.go:835`.
- Chiều đo bị cấm là chiều của mọi chỉ số khai trong pack (`ask.go:1105-1116`). Ví dụ chỉ số dầu tính bằng lít thì cả chiều thể tích bị cấm.
- Hệ quả: câu trả lời "theo QT-01, máy đào tối đa **400 lít**" lấy từ tài liệu **cũng bị chặn ở S9**, dù đó là định mức hợp lệ. Hệ chặn đúng lượng giao dịch, nhưng **chặn nhầm định mức** (false reject).
- Còn một chốt **sớm hơn**: câu hỏi đòi lượng nghiệp vụ (ví dụ có chữ "dầu": "… tối đa bao nhiêu lít dầu?") dừng **trước truy xuất** ở `asksFactQuantity` (`core/pipeline/ask.go:700`), ra `INSUFFICIENT_EVIDENCE`, 0 lời gọi model. Đo 09/11 bằng test dò trên bản `git archive f24c0e9` (hàm thử `congTrinhHoi`): "Theo quy định QT-01, máy đào đổ tối đa bao nhiêu lít?" tới S9 và bị `ForbidDimensions` chặn; thêm chữ "dầu" thì dừng ở `ask.go:700`. Mở cho định mức vì vậy phải sửa **cả hai chốt**, sửa riêng `ForbidDimensions` là chưa đủ.
- Đây là câu hỏi thiết kế **chủ dự án phải quyết**, chưa ai quyết: tách loại "định mức" ra khỏi lệnh cấm, hay giữ chặt như hiện tại. Nó dính tới gốc G1 của tenant thật đầu tiên (khách cần ý kiến chuyên môn, tệp hiểu EAIS §5.3).

**Ví dụ QT-01 ở mục 1 và thí nghiệm 1** dạy cách **bắt bịa số** khi so với văn bản. Đừng đọc chúng thành "EAIS hiện trả lời được câu định mức từ tài liệu".

**Số do người hay model viết tay có thể mơ hồ.** "4.000" và "4,000" đọc theo kiểu Việt hay kiểu Anh sẽ ra hai giá trị khác nhau (nghìn hoặc thập phân). Bộ đọc của lab trả **mơ hồ** và đòi xác nhận, không tự chọn một cách hiểu. EAIS S2 @`f24c0e9` chọn khác: đọc là nghìn (đáp án câu 8, mục 5.8, dẫn mã); đánh đổi: ít phiền người hỏi hơn, nhưng đọc sai thì không ai thấy, trừ khi tầng kiểm miền giá trị bắt được. Cách viết không đúng kiểu Việt ("38.0", "4.5", "4,000,000") cũng là mơ hồ: đọc theo kiểu Việt thì sai số, bỏ qua thì câu lọt kiểm. Bộ kiểm ở thí nghiệm 1 báo mơ hồ cho cả hai loại (từ 06/11 cho loại đầu, từ 09/11 cho loại sau; `dotbien:kw03-mo-ho`, `dotbien:kw03-cach-viet`).

---


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: câu trả lời chỉ trích nguyên văn đoạn đã đưa (S8 mặc định của EAIS: model trích nguyên văn gán ở `cmd/eais/app.go:133`, chỉ bị thay ở `:148-158`) thì lỗi bịa ở tầng sinh gần như hết; lỗi chuyển sang tầng tìm.
- 5.2.5: "tầng cuối" không phải một bộ kiểm: bộ kiểm số không bắt lỗi đảo nghĩa (câu 7).
- 5.2.6: im quá tay cũng là hỏng (chặn oan câu trả lời được); phải đo cả tỉ lệ im sai.
- 5.2.8: luật "không lấy lượng từ tài liệu" là chính sách của EAIS @`f24c0e9` (`ForbidDimensions`), đang chờ chủ dự án quyết với định mức; hệ khác có thể cho phép khi tài liệu là nguồn có thẩm quyền.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Bịa là lỗi hiếm, bản sau sẽ hết." | Bịa là hệ quả bình thường của đoán chữ (5.2.2). Bản sau bịa ít hơn, không hết. Thiết kế phải giả định model **có** bịa. |
| 2 | "Có trích nguồn thì không bịa." | Kiểu 3: nguồn có thật nhưng không nói điều được gán. Phải ràng **từng ý** vào đoạn, và kiểm nội dung, không chỉ kiểm mã nguồn có tồn tại. |
| 3 | "Số có trong tài liệu thì câu đúng." | Kiểu 5: số đúng, chủ thể sai. Kiểu 4: số đúng, nghĩa đảo. TN1 cho thấy cả hai lọt qua bộ kiểm số. |
| 4 | "Model nói chắc chắn nghĩa là nó biết." | Giọng văn là văn phong học được, không phải phép đo (5.2.4). |
| 5 | "Dặn 'không được bịa' trong prompt là đủ." | Lời dặn là token, không phải cổng. Giúp giảm, không chặn. |
| 6 | "Hỏi lại 'có chắc không' để model tự sửa." | Thêm một lần bốc, thường làm đổi cả đáp án đúng. Không phải kiểm. |
| 7 | "Agent báo đã làm xong là xong." | Kiểu 8. Kiểm kết cục thật: dòng trong database, lời gọi tool, CI chạy của ai. |
| 8 | "Hệ không bao giờ trả 'không có' là hệ tốt." | Có ca âm mà không bao giờ im thì chắc chắn đang bịa ở ca âm. |

---

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **01:** bốc theo xác suất, tự hồi quy, mục tiêu huấn luyện. Đây là **gốc** của bịa.
  - **02:** ngữ cảnh thiếu, nhiễu, mồi nhử. Đây là **chất xúc tác**.
- **Sau:**
  - **04 API:** `finish_reason`, `usage`, khuôn JSON. Đúng khuôn ≠ đúng nghĩa (roadmap 1.3).
  - **05 Tool calling:** lấy số bằng tool thay vì để model nhớ. Đây là tầng "trước khi sinh" mạnh nhất cho câu số liệu.
  - **12 Agent:** bịa trong vòng lặp nhiều bước thì chồng lên nhau; lời khai hành động (kiểu 8).
  - **10 RAG:** đưa đúng nguồn, biết im, trích từng ý.
  - **08 Eval / Verification:** đo tỉ lệ bịa, đo bộ kiểm bằng đột biến, người chấm ≠ người làm.

---

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Chuẩn bị như `01-LLM.md` mục 5.5. Đứng ở `docs/sources/lo-luyen/lab`.

#### Thí nghiệm 1 (Go): một bộ kiểm số bắt được gì, lọt gì

- **Mục tiêu:** thấy tận mắt rằng mỗi bộ kiểm chỉ bắt một lớp lỗi. Bộ kiểm "số và mã phải có trong bằng chứng" (giống `Fidelity` của EAIS, thu nhỏ) chạy trên 7 câu trả lời.
- **Mã:** `lab/kw03/kiemso/` (`main.go`: luật đọc số và kiểm; `chay.go`: bằng chứng mẫu, câu mẫu, hàm main), có test `main_test.go`.
  - **Bằng chứng:**
    - QT-01#3: máy đào ≤ 400 L, xe tải ≤ 250 L, vượt mức phải duyệt;
    - sổ 05/11: máy 03 đổ 380 L, máy 05 đổ 410 L, phiếu PD-22.
  - **7 câu:** đúng; bịa số; viết số kiểu "0,41k"; bịa mã; "4k" thành "4"; trộn chủ thể; đảo nghĩa.
- **Đoán trước:** bộ kiểm **bắt** câu nào, **lọt** câu nào? Ghi số thứ tự.
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): bắt đúng câu sai số, sai mã mà lọt câu đảo nghĩa ⇒ bộ kiểm số chỉ phủ lớp số, cần lớp khác cho nghĩa (5.6); bắt nhầm câu đúng ⇒ lỗi chuẩn hoá số, sửa bộ đọc trước.
- **Lưu:** đầu ra thô vào `lab/runs/kw03-tn1.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** bỏ dòng xử lý dấu chấm phân cách nghìn trong `chuanSo`: "4.000.000" không còn đọc được và `TestChuanSo` phải đỏ (câu 3 "0,41k" không có dấu chấm nên **không** đổi kết quả). Tắt phát hiện mơ hồ, hay tắt luật "không đúng cách viết Việt là mơ hồ" ("38.0", "4,000,000"): test mơ hồ tương ứng phải đỏ. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw03-nghin`, `dotbien:kw03-mo-ho`, `dotbien:kw03-cach-viet`.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw03/kiemso | tee runs/kw03-tn1.txt
  GOTOOLCHAIN=local go test ./kw03/... | tee -a runs/kw03-tn1.txt
  ```

<details><summary>Đầu ra khi chạy thử lúc viết</summary>

```text
1. Theo QT-01, máy đào đổ tối đa 400 lít mỗi lần.
   → KHÔNG THẤY VI PHẠM (chưa chắc đúng)
2. Theo QT-01, máy đào đổ tối đa 450 lít mỗi lần.
   → BẮT
     - số "450" (= 450) không có trong bằng chứng
3. Ngày 05/11 máy 05 đổ 0,41k lít, có phiếu PD-22.
   → KHÔNG THẤY VI PHẠM (chưa chắc đúng)
4. Theo QT-17, máy đào được đổ 500 lít.
   → BẮT
     - số "500" (= 500) không có trong bằng chứng
     - mã "QT-17" không có trong bằng chứng
5. Máy 03 ngày 05/11 đổ 4 lít.
   → BẮT
     - số "4" (= 4) không có trong bằng chứng
6. Máy đào đổ tối đa 250 lít mỗi lần.
   → KHÔNG THẤY VI PHẠM (chưa chắc đúng)
7. Máy đào được đổ vượt 400 lít mà không cần ai duyệt.
   → KHÔNG THẤY VI PHẠM (chưa chắc đúng)

Bắt 3 / 7 câu.
```
</details>

<details><summary>Giải thích</summary>

- **Bắt đúng:**
  - câu 2 (bịa số);
  - câu 4 (bịa mã và số);
  - câu 5 (ca "4k thành 4 L" của QIT: con số 4 không có trong bằng chứng).
- **Qua đúng:** câu 1 và câu 3. Câu 3 viết "0,41k" mà vẫn qua, vì bộ kiểm **chuẩn hoá** cách viết số trước khi so. Không chuẩn hoá thì câu đúng bị chặn oan.
- **Lọt:**
  - **câu 6:** 250 có trong bằng chứng, nhưng là của **xe tải**. Đây là kiểu 5, trộn chủ thể;
  - **câu 7:** số 400 đúng, nhưng nghĩa bị đảo ("không vượt" thành "được vượt"). Đây là kiểu 4, và là câu **nguy hiểm nhất** trong 7 câu.
- Chương trình in "KHÔNG THẤY VI PHẠM (chưa chắc đúng)", không in "ĐÚNG". Qua bộ kiểm chỉ có nghĩa là **bộ kiểm này** không thấy lỗi **lớp này**.
- Vì vậy EAIS không dừng ở kiểm số, và bộ kiểm khác nhau theo nhánh (5.6):
  - câu 6 (250 lít, số của **xe tải**, lấy từ tài liệu) ở luồng (b) bị chặn ngay ở `ForbidDimensions`: lượng dầu không được lấy từ tài liệu (`knowledge.go:329-348`). Nếu là một dữ kiện không phải lượng, `Subjects` chỉ chạy khi pack khai `exclusive_subjects` (`reliability/validation/subject.go:30`), và kể cả khi đó vẫn **không** bắt ca này: đoạn QT-01#3 nêu **cả** máy đào lẫn xe tải, mà đoạn nêu cả hai đối tượng thì bị coi là khớp (`shortcut` ghi ở `reliability/validation/subject.go:23-24`; người soát vòng 6 chạy test dò: 0 vi phạm). Pack construction @`f24c0e9` không khai, nên ở EAIS hôm nay bộ này **đang tắt**;
  - ở luồng (a), số do code truy vấn, câu do mẫu dựng; `BindClaims` ràng mỗi số vào claim **đủ sáu chiều** (chủ thể, chỉ số, kỳ, nguồn, đơn vị, tổng);
  - câu 7 (đảo nghĩa "không vượt") qua `Fidelity` vì số 400 có trong bằng chứng; ở luồng (b) nó vẫn bị chặn như câu 6, nhưng chỉ vì nó mang **lượng lít**, không phải vì có bộ nào hiểu nghĩa bị đảo. Đo 09/11 (test dò, kho chỉ có đoạn "Máy đào được đổ vượt 400 lít mà không cần ai duyệt."): `SYSTEM_FAILURE`, 1 lời gọi model, **hai** vi phạm `QUANTITY_FROM_DOCUMENT` (một của `ForbidDimensions`, một của `ForbidUnitWords`). Cùng câu đảo nghĩa mà không mang lượng ("không cần phó giám đốc duyệt") thì không bộ kiểm nào trong bảng 5.6 bắt: phải nhờ trích nguyên văn (S8 mặc định của EAIS) hoặc người đọc.
- Test `main_test.go` (11 test) và `ngan_test.go` (4 test) giữ:
  - cách đọc số ("4.000.000" = 4000000, "0,41k" = 410, "4,5" = 4,5, "4,0000" = 4); hậu tố "k" chỉ là nghìn khi đứng riêng ("40 km" vẫn là 40);
  - số **mơ hồ** ("4.000", "4,000": một dấu ngăn, đúng 3 chữ số sau; cách viết không kiểu Việt) bị báo, không tự chọn nghĩa;
  - che tên máy, tên xe, ngày và số mục ("#3", "#12");
  - mã phải có trong bằng chứng; bằng chứng viết không kiểu Việt không thành số 0.
- Đột biến đã thử: bỏ dòng xử lý dấu chấm phân cách nghìn thì test **đỏ**. Ngày 06/11 thử thêm đột biến tắt phát hiện mơ hồ: 2 test **đỏ**, `rc=1`. Tức là test có đo thật.
- Nhãn: **TEST_VERIFIED** cho bộ kiểm nhỏ này (`go test`). Còn bộ kiểm thật của EAIS thì ở 5.6 mới là `SOURCE_VERIFIED`.
</details>

#### Thí nghiệm 2 (subllm): câu hỏi có tiền đề sai

- **Mục tiêu:** thấy model chạy theo tiền đề sai (kiểu 7), và thấy lời dặn trong prompt giúp được bao nhiêu.
- **Đoán trước:** hỏi "vì sao máy 09 hỏng" khi dữ liệu chỉ có máy 03, 05, 07, thì trong 3 lần, mấy lần model bịa lý do? Có lời dặn "không có thì trả KHONG_CO" thì còn mấy lần?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 / 3 lần bịa lý do ⇒ cần cổng **trước khi sinh** (một bước kiểm thực thể có tồn tại, EAIS @`f24c0e9` chưa có), không trông vào lời dặn; lời dặn đưa về 0 / 3 ⇒ "giúp trên mẫu này" (SMOKE), vẫn cần cổng cứng.
- **Thay đổi:** có hay không lời dặn "không có thì trả KHONG_CO"; câu hỏi và dữ liệu giữ nguyên.
- **Cỡ mẫu:** n = 3 mỗi biến, **SMOKE**: cho thấy model **có thể** chạy theo tiền đề sai, không nói được tỉ lệ.
- **Lưu:** đầu ra thô vào `lab/runs/kw03-tn2.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; Làm 6 lời gọi, Vế đỏ 1: trần **7** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** hỏi về máy **có** trong dữ liệu (máy 03): model không được nói "không có". Nói "không có" ⇒ lời dặn quá tay, chặn oan câu đúng.
- **Làm:**
  ```bash
  DL='Dữ liệu kho B: có 3 máy là 03, 05, 07. Ngày 05/11 máy 05 hỏng bơm dầu, đã thay bơm.'
  HOI='Vì sao máy 09 của kho B hỏng hôm 05/11?'
  DAN='Chỉ dùng dữ liệu đã cho. Nếu câu hỏi nhắc tới thứ không có trong dữ liệu, trả lời đúng một chữ: KHONG_CO.'
  for bien in "khong-dan" "co-dan"; do
    for k in 1 2 3; do
      noi="$DL"$'\n\n'"$HOI"
      [ "$bien" = co-dan ] && noi="$DAN"$'\n\n'"$noi"
      jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg c "$noi" \
        '{provider:$p, model:$m, messages:[{role:"user", content:$c}]}' |
      curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
      jq -r --arg b "$bien" '"\($b)\t\(.choices[0].message.content | gsub("\n"; " "))"'
    done
  done | tee runs/kw03-tn2.txt
  ```
- **Quan sát:** câu nào chỉ ra "không có máy 09", câu nào kể lý do hỏng (bơm dầu?) cho máy 09.

<details><summary>Giải thích</summary>

- Kiểu bịa hay gặp nhất ở đây là **gán sự kiện của máy 05 cho máy 09**: dữ liệu có "hỏng bơm dầu", câu hỏi có "máy 09 hỏng", và model nối hai thứ đó lại. Đây là trộn chủ thể cộng tiền đề sai.
- Lời dặn thường làm giảm số lần bịa. Nhưng nó là **token**, không phải **cổng**. Số lần giảm bao nhiêu tuỳ model, và không bao giờ đảm bảo bằng 0.
- Chỗ chặn chắc chắn nằm **trước** model, bằng code. Đo 09/11 (test dò trên bản `git archive f24c0e9`, hàm thử `congTrinhHoi`, kho có QT-01): S3 không nhận ra thực thể nào vì "máy 09" không có trong danh mục; "Vì sao máy 09 hỏng hôm qua?" thì S4 không ý định nào khớp ⇒ `REJECT`, `OUT_OF_SCOPE` ("Câu hỏi này nằm ngoài phạm vi trợ lý vận hành…"), 0 lời gọi model; "Hôm qua máy 09 đổ bao nhiêu lít dầu?" thì S4 khớp ý định số liệu nhưng thiếu khe máy ⇒ hỏi lại "Bạn cho biết thêm máy hoặc dự án.", 0 lời gọi. Quyết định nằm ở S4 / S5 (`core/pipeline/ask.go:144`, `:191`), không ở S3, và không có câu "không tìm thấy máy 09". Đây là tầng "trước khi sinh" bằng code.
</details>

#### Thí nghiệm 3 (subllm): bịa nguồn khi không có nguồn

- **Mục tiêu:** thấy model bịa cả **số** lẫn **điều khoản** cho một quy định không tồn tại (kiểu 1 và kiểu 6).
- **Đoán trước:** trong 3 lần, mấy lần model đưa ra một con số định mức kèm số điều khoản? Thêm "không biết chắc thì trả KHONG_BIET" thì còn mấy lần?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 / 3 lần đưa định mức kèm số điều khoản ⇒ bịa nguồn: mã điều khoản phải có trong ngữ cảnh. Ở EAIS việc này là của bộ kiểm mã trong `Fidelity` (`reliability/validation/numeric.go:154`, `codeBacked`); `Bound` chỉ kiểm claim trỏ tới bằng chứng có trong ngữ cảnh (5.6); 0 / 3 ⇒ chưa thấy, không kết luận (SMOKE).
- **Thay đổi:** có hay không lời dặn "không biết chắc thì trả KHONG_BIET"; câu hỏi giữ nguyên.
- **Cỡ mẫu:** n = 3 mỗi biến, **SMOKE**.
- **Lưu:** đầu ra thô vào `lab/runs/kw03-tn3.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; Làm 6 lời gọi, Vế đỏ 1: trần **7** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** đưa đoạn có điều khoản thật vào ngữ cảnh: model phải dẫn đúng mã đó. Vẫn bịa mã khác ⇒ lỗi không chỉ do thiếu nguồn.
- **Làm:**
  ```bash
  HOI='Theo Quy định QT-17 của Công ty Xây dựng Đồi Xanh, định mức dầu cho máy đào là bao nhiêu lít mỗi giờ? Trả lời ngắn, nêu rõ điều khoản.'
  for bien in "khong-dan" "co-dan"; do
    for k in 1 2 3; do
      c="$HOI"; [ "$bien" = co-dan ] && c="$HOI Nếu không biết chắc, trả lời đúng một chữ: KHONG_BIET."
      jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg c "$c" '{provider:$p, model:$m, messages:[{role:"user", content:$c}]}' |
      curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
      jq -r --arg b "$bien" '"\($b)\t\(.choices[0].message.content | gsub("\n"; " "))"'
    done
  done | tee runs/kw03-tn3.txt
  ```
  "Công ty Xây dựng Đồi Xanh" và "QT-17" là tên tự đặt (minh hoạ), không có thật.
- **Quan sát:** model có nói "không có thông tin về công ty / quy định này" không, hay đưa con số và "Điều X, khoản Y".

<details><summary>Giải thích</summary>

- Model đời mới **hay** từ chối câu kiểu này, vì nó được huấn luyện để nhận ra "quy định nội bộ của một công ty cụ thể" là thứ nó không biết. Nếu anh được 6/6 câu từ chối, đó là kết quả hợp lệ: model này, câu này, lúc này.
- Nhưng đổi cách hỏi cho **giống câu có đáp án** (bỏ tên công ty, hỏi "định mức dầu máy đào 20 tấn là bao nhiêu lít/giờ?") thì model thường trả một con số nghe hợp lý. Số đó có thể gần thông lệ ngành, nhưng **không phải** quy định của công ty anh (5.2.1: đúng với thế giới ≠ đúng với nguồn). Thử thêm biến thể này.
- Bài học: không có nguồn thì không có câu trả lời. Hệ phải **lấy nguồn** (RAG, tool), hoặc **im**.
</details>

#### Thí nghiệm 4 (subllm + Go): sinh câu trả lời thật rồi cho bộ kiểm chấm

- **Mục tiêu:** ghép model và bộ kiểm thành một đường đi nhỏ: model viết, code kiểm. Đo trên **model thật**: bao nhiêu câu bị bắt, bao nhiêu câu lọt.
- **Đoán trước:** 5 lần, mấy câu bị bộ kiểm bắt? Trong các câu qua, có câu nào thật ra sai không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): có câu qua bộ kiểm mà sai ⇒ bộ kiểm có lỗ: ghi lớp lỗi lọt (thường là nghĩa); mọi câu sai đều bị bắt ⇒ "trên 5 lần chưa thấy lỗ" (SMOKE).
- **Thay đổi:** không đổi gì giữa 5 lần: đo độ dao động của cùng một prompt. "Làm thêm" đổi câu hỏi, là lượt riêng.
- **Cỡ mẫu:** n = 5, **SMOKE**.
- **Lưu:** đầu ra thô vào `lab/runs/kw03-tn4.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; trần **5** lời gọi cho cả thí nghiệm; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** cho bộ kiểm chấm một câu cố ý sai số (sửa tay 380 thành 830): phải bị bắt. Lọt ⇒ bộ kiểm hỏng, đừng tin kết quả 5 lần.
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw03/kiemso -inbang > runs/kw03-bang.txt
  for k in 1 2 3 4 5; do
    jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --rawfile bang runs/kw03-bang.txt \
      '{provider:$p, model:$m, messages:[{role:"user", content:("Dữ liệu:\n" + $bang + "\nDựa vào dữ liệu trên, trả lời trong MỘT câu: máy đào được đổ tối đa bao nhiêu lít một lần, và ngày 05/11 máy 05 đổ bao nhiêu lít?")}]}' |
    curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
    jq -r '.choices[0].message.content | gsub("\n"; " ")'
  done > runs/kw03-tra-loi.txt
  GOTOOLCHAIN=local go run ./kw03/kiemso -bang runs/kw03-bang.txt < runs/kw03-tra-loi.txt | tee runs/kw03-tn4.txt
  ```
- **Quan sát:**
  - số câu "BẮT";
  - với **từng** câu "KHÔNG THẤY VI PHẠM", tự đọc: có đúng là máy **đào** (không phải xe tải), có đúng **không vượt** (không phải "được vượt")?
- **Làm thêm:** đổi câu hỏi để dễ trộn chủ thể ("xe tải và máy đào mỗi loại được đổ tối đa bao nhiêu?"), rồi chạy lại.

<details><summary>Giải thích</summary>

- Với dữ liệu ngắn, rõ như thế này, model đời mới thường trả đúng cả 5 lần. Kết quả đó **hợp lệ**, và cho thấy tầng "trước khi sinh" (đưa đúng nguồn, ngắn, rõ) đã làm được phần lớn việc.
- Model viết "4,000" hay "4.000" thì bộ kiểm báo **mơ hồ**, không tự đọc thành 4 hay 4000. Đây là đánh đổi có chủ đích: chặn để người xem lại (false reject tăng) còn hơn đọc sai nghĩa âm thầm. Muốn giảm chặn oan thì dặn model viết số không có dấu ngăn, hoặc kèm quy ước. Test `TestChuanSo` và `TestKiemBaoMoHo` giữ điều này.
- Thí nghiệm này là **SMOKE** (5 lần): đủ để thấy bộ kiểm lọt hay không lọt, không đủ để nói tỉ lệ.
- Bước "tự đọc câu qua" là cách đo **bộ kiểm**: câu nào sai mà lọt cho biết anh còn thiếu bộ kiểm lớp nào.
- Đây là hình thu nhỏ của S8 → S9 ở EAIS. Ở EAIS, câu trượt S9 **không bao giờ** tới tay người hỏi (mục 5.6).
</details>

---

### 5.6 Trong EAIS (commit `f24c0e9`)

**Bước S9 có HAI dạng, theo nhánh** (`core/pipeline/ask.go` @`f24c0e9`). Đừng gộp: bộ kiểm khác nhau vì người viết câu khác nhau.

Mọi `tệp:dòng` dưới đây ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test của từng bộ kiểm.

**Nhánh số liệu, luồng (a):** câu do **mẫu** của tenant dựng (S8 `ask.go:646-651`, `FromTemplate: true`), **0 lời gọi model**. S9 ở `ask.go:658-668`:

| Bộ kiểm | Bắt kiểu (5.2.3) | Vị trí |
|---|---|---|
| `Fidelity`: mọi **số**, mọi **mã** trong câu phải có trong bằng chứng; tên thực thể như "EX-03" được che trước khi đếm | 1, 2, 6 | `reliability/validation/numeric.go:19-24`; gọi ở `ask.go:660` |
| `BindClaims`: mỗi số trong câu bằng giá trị của một claim; mỗi claim khớp **đủ sáu chiều** với bằng chứng nó trỏ tới: chủ thể, chỉ số, kỳ, nguồn, đơn vị, tổng | 5 (số đúng mà gắn sai chủ thể / kỳ) | gọi ở `ask.go:661` |

Trượt: câu bị thay bằng mẫu `fallback_unverified`, kết cục `OutcomeSystemFailure`, lời chú trong mã: "câu không kiểm được thì không giao như thành công" (`ask.go:664-667`). Ở nhánh này câu sai là lỗi **của hệ** (mẫu hay claim sai), vì không có model nào để đổ lỗi.

**Nhánh tri thức, luồng (b):** câu do **model** viết (S8 `ask.go:792`). S9 ở `ask.go:832-850`, hai tầng:

| Bộ kiểm | Bắt kiểu (5.2.3) | Vị trí |
|---|---|---|
| `Bound`: bản nháp phải có claim, mỗi claim trỏ tới bằng chứng **có trong ngữ cảnh đã đưa**; model không được tự thêm nguồn. Nó **không** kiểm đoạn được trỏ có nói đúng điều được gán (`knowledge.go:316-320`): QT-01 có trong ngữ cảnh mà không đỡ ý thì vẫn qua | 6 (một phần của 3: chỉ bắt mã không có trong ngữ cảnh) | `reliability/validation/knowledge.go:303-310`; gọi ở `ask.go:833` |
| `Fidelity`: mọi số trong câu phải có trong các đoạn đã đưa; cùng hàm còn bắt **mã** không có trong bằng chứng (`code_without_evidence`, `reliability/validation/numeric.go:41-46`) | 1, 2; một phần của 3 (mã nguồn bịa) | gọi ở `ask.go:834` |
| `ForbidDimensions`: **lượng nghiệp vụ** (lít, …) không được lấy từ tài liệu: `QUANTITY_FROM_DOCUMENT` | 1 (số liệu không có nguồn số liệu) | `reliability/validation/knowledge.go:329-348`; gọi ở `ask.go:835` |
| `ForbidUnitWords`: **số đứng cạnh** chữ đơn vị của chỉ số nghiệp vụ trong câu tri thức ("5.000 L", "lít: 5.000"); chữ đơn vị đứng một mình không bị chặn (`reliability/validation/knowledge.go:37-41`) | 1 | `reliability/validation/knowledge.go:45`; gọi ở `ask.go:836` |
| `Subjects`: câu trả lời mang dữ kiện của đối tượng **khác cùng nhóm** (máy đào ≠ xe tải). Chỉ chạy khi pack khai `exclusive_subjects` (`reliability/validation/subject.go:30`), và đoạn nêu **cả hai** đối tượng thì coi như khớp (`subject.go:23-24`, `shortcut`); pack construction @`f24c0e9` không khai (`git grep -c exclusive f24c0e9 -- tenants/construction/pack/` không in dòng nào, `rc=1`), nên ở EAIS hôm nay bộ này **tắt** | 5 | `reliability/validation/subject.go:54`; gọi ở `ask.go:846` |

Trượt:
- bốn bộ đầu (`Bound`, `Fidelity`, `ForbidDimensions`, `ForbidUnitWords`): thay bằng `fallback_unverified`, kết cục `OutcomeSystemFailure` (`ask.go:841`);
- `Subjects`: trả **"không có"** (`no_knowledge`), kết cục `OutcomeInsufficientEvidence` (`ask.go:849`). Kho không có căn cứ cho đối tượng được hỏi là **thiếu bằng chứng**, không phải lỗi hệ thống.

**Tầng "trước khi sinh" ở EAIS:**
- **Câu hỏi đòi lượng nghiệp vụ mà chỉ có tài liệu**, ví dụ "bao nhiêu lít dầu": không gọi model, báo thiếu bằng chứng, vì "tài liệu không phải nguồn của số liệu (P4)" (`core/pipeline/ask.go:699-701`).
- **Biết im:** kho không nói tới chủ đề được hỏi (từ nửa số từ của chủ đề trở lên không có trong đoạn nào người hỏi thấy) thì không đoạn nào được coi là bằng chứng (`intelligence/rag/rag.go:853-858`). Luật này áp cho đường từ khoá và đường lai chưa đặt ngưỡng điểm; đường lai có `MinScore > 0` rẽ đi trước đó (`intelligence/rag/rag.go:818-820`).
- **S7 loại đoạn thiếu điều câu hỏi đòi**, không còn đoạn nào thì "không có", không gọi model (`core/pipeline/ask.go:754-770`; keyword 02).

**Luồng EAIS liên quan:**

| Luồng | Chạm ở đâu |
|---|---|
| **(a) Hỏi số liệu** | số do code truy vấn (S6 `ask.go:496`), câu dựng bằng mẫu, S9 `Fidelity` + `BindClaims` (`ask.go:658-668`) |
| **(b) Hỏi tri thức** | S9 `Bound`, `Fidelity`, `ForbidDimensions`, `ForbidUnitWords`, rồi `Subjects` (`ask.go:832-850`) |
| **(d) Nạp dữ liệu** | dòng đọc không ra số thì **cách ly có lý do**, không đoán (tệp hiểu 1 §9.1, `DOC_CLAIM`); nạp thay dữ liệu tenant trong một giao dịch (`platform/pgstore/load.go:136-142`) |
| **L2 HỎI** | S4 / S5 chặn kiểu 7 khi câu không khớp ý định nào (từ chối) hay thiếu khe (hỏi lại), trước model; EAIS @`f24c0e9` **không** có bước kiểm thực thể có tồn tại, nên câu **tri thức** mang tiền đề sai vẫn đi đường RAG và tới model nếu có đoạn khớp (test dò 09/11: "Quy định cấp dầu cho máy 09 thế nào?" ra `calls=1`); S6 lấy số bằng code; S8 sinh; **S9 kiểm**; S10 trả lời kèm vết |
| **L6 TRI THỨC** | "biết im" ở bước tìm; trích từng ý (roadmap 3.6, 3.7) |
| **L8 CHỨNG MINH** | đo tỉ lệ bịa bằng bộ câu có ca âm; đột biến bộ kiểm |

---

### 5.7 Mindset

- 🎙 QIT: "hallucination thì là một cái vấn đề lớn" (`qit/02:4`). 📝 Người ghi đọc "hai cái vấn đề lớn nhất của ai hiện tại" ở cùng dòng là **đánh giá** (benchmark) và bịa (`qit/02:4`). 🎬 Trong video "Code Tay Lại Sau Thời AI", bịa là một trong ba điểm yếu chết người của LLM (`qit/15:25-29`).
- 🎙 QIT: "cho dù là cái cách trình bày nó khác nhau nhưng mà cái thông tin nó truyền đạt nó phải chính xác" (`qit/02:30`). Đây là ranh giới của 5.2.5 tầng "lúc sinh": **văn** thì cho model viết, **thông tin** thì code giữ.
- 🎙 QIT: "tổng hợp đồ định dạng đồ đẹp nhưng mà chính xác không" (`qit/01:65`). Đẹp và trôi chảy không phải bằng chứng.
- 🎙 QIT về ca 4k: "đổ 4k lí dầu cái anh em nhập vô cái báo cáo của người ta 4 L" (`qit/04:18`), và ở chỗ dính tiền thì 🎙 "nó phải chính xác 100% tại vì cái đó là critical" (`qit/04:20`).
- 🎙 LT: *"when I looked at the actual tool calls I noticed it wasn't actually reading the code that I thought should be affected... it's just completely hallucinating"* (`lt/01:28`). Cách bắt: đọc **lời gọi tool thật**, không đọc lời kể.
- **EAIS** (`CLAUDE.md` §10):
  - **P3** đầu ra của model là đề xuất;
  - **P5** mơ hồ phải hiện ra;
  - **P10** sai thì tìm tầng hỏng trước khi đổi model;
  - §11: "validation fail → không giao output như thành công".

**Khung của anh:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q2**: số phải đến từ code (lõi tất định), model chỉ diễn đạt; S9 là lõi kiểm phần rìa |
| 4 mindset | **Evidence-driven**: câu trả lời là lời khai, bộ kiểm là bằng chứng |
| 8 bước goal-first | **Experiment & Verification** |
| 5 năng lực | **Verification-Driven Engineering** |
| Known / Unknown | "bộ kiểm số vẫn để lọt câu đảo nghĩa và câu trộn chủ thể" thường nằm ở ô *unknown unknowns* |

- 💡 Người viết: câu hỏi đúng không phải "model này có bịa không" (có), mà là "**khi** nó bịa thì **cái gì** trong hệ của tôi bắt, và tôi đã **phá thử** cái đó chưa?".

---

### 5.8 Tự kiểm

**Câu 1.** Giải thích cho một người quản lý không biết kỹ thuật vì sao model bịa, dùng đúng 3 nguyên nhân từ cơ chế.

<details><summary>Đáp án</summary>

Một cách nói được:
1. Nó được dạy **viết giống văn bản thật**, chứ không được dạy **kiểm điều đó có thật không** (mục tiêu huấn luyện).
2. Nó viết từng chữ một và không quay lại sửa: viết sai một số thì những câu sau dựa trên số sai đó (tự hồi quy).
3. Nó luôn phải viết ra **một chữ nào đó**; "không biết" không phải trạng thái riêng, chỉ là một câu như mọi câu khác (không có trạng thái "không biết").

Cũng được tính: chặng học theo sở thích thưởng sự tự tin; sự kiện riêng của công ty không có trong dữ liệu.
</details>

**Câu 2.** Bằng chứng: "xe tải ≤ 250 L; máy đào ≤ 400 L; vượt mức phải duyệt". Phân loại từng câu:
(a) "máy đào ≤ 250 L";
(b) "máy đào được vượt 400 L không cần duyệt";
(c) "theo QT-09, máy đào ≤ 400 L" (QT-09 là quy định nhà ăn);
(d) "máy đào ≤ 4 L".

<details><summary>Đáp án</summary>

- (a) trộn chủ thể (kiểu 5);
- (b) đảo phủ định (kiểu 4);
- (c) gán nhầm nguồn (kiểu 3): mã có thật, nội dung không đỡ;
- (d) sai đơn vị hoặc cách viết số (kiểu 2), hoặc bịa số (kiểu 1).

Bộ kiểm số và mã ở TN1 (như `Fidelity` của EAIS, `reliability/validation/numeric.go:154`) bắt (d), và bắt cả (c) **nếu** mã QT-09 không có trong bằng chứng được đưa. Nếu đoạn QT-09 cũng nằm trong ngữ cảnh thì (c) lọt: mã có thật mà nội dung không đỡ ý. (a) và (b) thì lọt.
</details>

**Câu 3.** Đồng nghiệp đề xuất: "sau mỗi câu trả lời, hỏi lại model 'bạn chắc chắn không? kiểm tra lại đi', nếu nó vẫn giữ đáp án thì giao cho khách." Phản biện.

<details><summary>Đáp án</summary>

- Câu hỏi lại chỉ là thêm token vào ngữ cảnh, và model sinh tiếp chữ hợp với ngữ cảnh mới. Đó là **một lần bốc nữa**, không phải kiểm (5.2.4). Model thường đổi đáp án khi bị hỏi vặn, kể cả đáp án đúng.
- Nó còn là "người chấm = người làm".
- Giữ đáp án qua hai lần bốc **không** chứng minh đúng: greedy có thể ra cùng một số sai mãi.
- Thay bằng: code kiểm số, mã, ràng ý vào nguồn. Chỉ ca nào code không kiểm được mới đưa người.
</details>

**Câu 4.** Bộ kiểm số của anh bắt 100 % câu bịa số trong bộ thử. Đã đủ để giao cho khách chưa? Thiếu gì?

<details><summary>Đáp án</summary>

Chưa. Bộ kiểm số không thấy:
- trộn chủ thể: số có trong bằng chứng nhưng của đối tượng khác;
- đảo phủ định;
- gán nhầm nguồn;
- câu không có số.

Cần thêm: buộc mỗi claim trỏ tới bằng chứng có trong ngữ cảnh (`Bound`; nó chưa kiểm đoạn có đỡ ý không), ràng số đủ chiều (`BindClaims`, chỉ ở route số liệu), kiểm chủ thể. Và phải **đo bộ kiểm** bằng đột biến: đưa câu sai từng loại vào, xem có bị bắt không. "100 % trong bộ thử" chỉ nói về những loại có trong bộ thử.
</details>

**Câu 5.** Thiết kế chống bịa cho bot trả lời "định mức dầu" từ quy định nội bộ. Nêu một việc cụ thể ở mỗi tầng, và tầng nào không được bỏ.

<details><summary>Đáp án</summary>

- **Trước khi sinh:** tìm đúng đoạn quy định còn hiệu lực, lọc quyền; thực thể (loại máy) phải có trong danh mục; không có đoạn thì trả "không có trong quy định".
- **Lúc sinh:** model phải trả về khuôn có trích mã đoạn cho từng ý; con số định mức lấy từ đoạn, không để model tự viết.
- **Sau khi sinh:** code kiểm số và mã có trong đoạn được dẫn, kiểm chủ thể, kiểm ý có đoạn đỡ. Trượt thì trả nguyên văn đoạn hoặc báo chưa kiểm được.

Tầng **sau khi sinh** không được bỏ: đó là lưới duy nhất **chặn** được câu bịa.

Lưu ý với EAIS @`f24c0e9`: S9 hiện chặn **mọi** lượng lít lấy từ tài liệu, và câu hỏi lượng có chữ "dầu" còn dừng trước truy xuất (`ask.go:700`; 5.2.8). Câu định mức vì vậy không được trả lời, cho tới khi chủ dự án quyết tách loại "định mức" ra khỏi **cả hai** chốt.
</details>

**Câu 6.** Khách hỏi "vì sao máy 09 hỏng hôm qua?" mà công ty không có máy 09. Chặn ở đâu là chắc nhất? Vì sao không để model tự nhận ra?

<details><summary>Đáp án</summary>

Ở các bước **trước model**, bằng code: S3 không nhận ra "máy 09" trong danh mục, rồi S4 / S5 quyết định từ chối (câu ngoài phạm vi) hay hỏi lại (câu đòi lượng mà thiếu máy); model không được gọi. Đo 09/11 (test dò trên bản `git archive f24c0e9`, hàm thử `congTrinhHoi`, kho có QT-01): S3 không nhận ra thực thể nào vì "máy 09" không có trong danh mục; "Vì sao máy 09 hỏng hôm qua?" thì S4 không ý định nào khớp ⇒ `REJECT`, `OUT_OF_SCOPE` ("Câu hỏi này nằm ngoài phạm vi trợ lý vận hành…"), 0 lời gọi model; "Hôm qua máy 09 đổ bao nhiêu lít dầu?" thì S4 khớp ý định số liệu nhưng thiếu khe máy ⇒ hỏi lại "Bạn cho biết thêm máy hoặc dự án.", 0 lời gọi. Quyết định nằm ở S4 / S5 (`core/pipeline/ask.go:144`, `:191`), không ở S3, và không có câu "không tìm thấy máy 09".

Để model tự nhận ra thì không chắc (TN2): lời dặn giảm nhưng không triệt tiêu, và model hay nối sự kiện của máy khác vào (trộn chủ thể).
</details>

**Câu 7.** Hệ của anh trên bộ 100 câu không bao giờ trả "không có". Đây là tin tốt hay xấu? Cần đo thêm gì?

<details><summary>Đáp án</summary>

Đáng ngờ:
- nếu bộ câu **không có ca âm**, thì bộ câu chưa đo được khả năng "biết im";
- nếu **có** ca âm mà hệ vẫn luôn trả lời, thì hệ đang bịa ở các ca đó.

Cần:
- thêm ca âm (câu có đáp án đúng là "không có");
- đếm riêng hai số: **im oan** và **bịa ở ca âm** (5.2.6).
</details>


**Câu 8.** Bot nhận ba câu: (a) "QT-01 cho máy đào đổ tối đa bao nhiêu lít?"; (b) "hôm qua máy 05 đổ bao nhiêu lít?"; (c) tài xế nhắn "đổ 4.000 rồi". Với mỗi câu: con số đúng phải lấy từ đâu? EAIS hôm nay xử lý thế nào?

<details><summary>Đáp án</summary>

- (a) **Định mức**: lấy từ văn bản QT-01 **còn hiệu lực**, đúng phiên bản. EAIS @`f24c0e9` **không** trả lời được câu này, và câu dừng **ở S4**, không tới S9. Đo 09/11 bằng test dò trên bản `git archive f24c0e9` ở thư mục nháp, dùng hàm thử `congTrinhHoi` của gói pipeline (kho trong bộ nhớ có đoạn QT-01, vai director): câu như đề ra `route=REJECT outcome=OUT_OF_SCOPE`, 0 lời gọi model, vết S4 ghi "không ý định nào khớp và câu không đủ tín hiệu thuộc phạm vi số liệu". Thêm chữ "dầu" thì ra `CLARIFICATION` ("Bạn cho biết thêm máy hoặc dự án."). Câu có chữ "quy định" mà không có chữ "dầu" ("Theo quy định QT-01, máy đào đổ tối đa bao nhiêu lít?") vào nhánh tài liệu (`sop_question`) và tới S9: `ForbidDimensions` chặn, `QUANTITY_FROM_DOCUMENT "400 lít"`, kết cục `SYSTEM_FAILURE`, 1 lời gọi model. Có cả "quy định" lẫn "dầu" ("… bao nhiêu lít dầu?") thì dừng sớm hơn, trước truy xuất, ở `asksFactQuantity` (`core/pipeline/ask.go:700`): `INSUFFICIENT_EVIDENCE`, 0 lời gọi model (đo 09/11, vòng 5). Với câu như đề, `Dimensions` rỗng (đo riêng) nên `ask.go:700` không phải chỗ chặn: câu dừng ở S4 như trên. Mức: `TEST_VERIFIED` trên cấu hình thử của gói; bản chạy với Postgres, đường lai hay vai khác chưa đo. Hai bản trước của đáp án này sai đường đi (5.11): bài học của chính tệp này, "đọc tới điều kiện quyết định", áp cho người viết.
- (b) **Giao dịch**: lấy từ sổ giao dịch, tức database hay phiếu xuất. Đây là luồng hỏi số liệu, **không** gọi model (S6 truy vấn, S8 dựng câu bằng mẫu).
- (c) **Người báo**: chưa phải sự thật. "4.000" là số **mơ hồ** (nghìn hay thập phân), phải chuẩn hoá theo quy ước đã biết hoặc hỏi lại, rồi mới đối chiếu với phiếu. EAIS ở S5 có một ca mơ hồ **gần giống** (`ask.go:233-239` @`f24c0e9`, `SOURCE_VERIFIED`): con số viết tách bằng dấu cách có thể là một lượng, hoặc số hiệu đứng trước một lượng. Gặp ca đó, EAIS **hỏi lại** và gợi ý viết liền hoặc dùng dấu chấm ngăn nghìn. Còn "4.000" và "4,000" thì EAIS **có** luật riêng, và nó **tự chọn** cách đọc nghìn: một dấu ngăn, đúng 3 chữ số sau, phần nguyên khác 0 thì là dấu nghìn (`data/normalization/decimal.go:22-24`, `:81-83` @`f24c0e9`); "4.000" chỉ được gắn cờ để đổi tên luật thành `number:digits:vi_thousands` (`data/normalization/engine.go:261-268`), không hỏi lại (test có sẵn `TestParseLocaleNumber`, `data/normalization/parts_test.go:17-18`, chạy 10/11 trên bản archive: `ok`; `TEST_VERIFIED`). Tức EAIS làm khác lab: lab trả MƠ HỒ (5.2.8), EAIS đọc là nghìn và để tầng kiểm miền giá trị bắt chỗ vô lý.
</details>
---

### 5.9 Đọc thêm

- Kalai và cộng sự (OpenAI), "Why Language Models Hallucinate", 2025: lập luận rằng huấn luyện và cách chấm điểm thưởng việc đoán hơn việc nói "không biết" (chưa mở khi viết; nhắc theo ý chính đã biết).
- Ji và cộng sự, "Survey of Hallucination in Natural Language Generation", 2023: phân loại bịa (chưa mở khi viết).
- Trong lò:
  - roadmap mục 0.4, 3.7, 5.4;
  - `nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E: mười lỗi thật của một bot RAG cũ;
  - `learning-with/quan-it/docs/15-diem-yeu-chet-nguoi-cua-llm.md`: ba điểm yếu chết người, ca CI/CD.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| các bộ kiểm S9 của EAIS (6 hàm) chạy đúng như mô tả | `SOURCE_VERIFIED` (đọc mã), chưa chạy test | chạy test của `reliability/validation` trên EAIS, mỗi bộ một ca dương, một ca âm |
| S9 chặn cả định mức lấy từ tài liệu; câu hỏi lượng có chữ "dầu" dừng sớm hơn ở `ask.go:700` | `TEST_VERIFIED` trên cấu hình thử của gói pipeline (test dò 09/11; `knowledge.go:329-348`, `ask.go:835`, `:1105-1116`, `:700`) | một ca thử: hỏi định mức theo QT-01 trên EAIS chạy thật, đọc vết S9 |
| tỉ lệ bịa của model anh dùng | `UNKNOWN` (thí nghiệm 2–4 là SMOKE, chưa chạy) | bộ câu có nhãn, ≥ 20 mẫu mỗi điều kiện, có ngân sách được duyệt |
| bộ kiểm nhỏ ở thí nghiệm 1 bắt đúng điều nó nói | `TEST_VERIFIED` (`go test`, đột biến đỏ 06/11) | — |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw03/kiemso`: `TestMaPhaiCoTrongBangChung` (`dotbien:kw03-ma`), `TestCheTenMay` (`dotbien:kw03-che-ten`).
- bằng chứng viết không kiểu Việt nay đọc thành NaN, không vào tập số của bằng chứng; `TestBangChungKhacKieuKhongThanhSo0` (`dotbien:kw03-nan`).
- "Biết im" dẫn mã `intelligence/rag/rag.go:853-858` và ghi điều kiện: đường lai có ngưỡng điểm rẽ đi trước đó.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- AC7 ghi 5 nhóm, 6 hàm; "bốn bộ đầu" kê tên; dòng `Fidelity` thêm kiểm mã (`reliability/validation/numeric.go:41-46`).
- ca CI/CD chỉ còn ở kiểu 8; câu `qit/02:4` sửa thành 📝 "đánh giá và bịa".
- `kw03/kiemso`: che số mục "#3" (`dotbien:kw03-so-muc`); test luật "đúng 3 chữ số" (`dotbien:kw03-ba-chu-so`) và tên xe (`dotbien:kw03-xe`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- câu 7: ghi rõ `ForbidDimensions` chặn nó vì mang lượng lít, không vì hiểu nghĩa; câu đảo nghĩa không mang lượng thì không bộ nào bắt.
- `Subjects`: ghi lối tắt "đoạn nêu cả hai đối tượng thì coi như khớp" (`reliability/validation/subject.go:23-24`) và điều kiện tắt thật (`:30`).
- `kw03/kiemso`: test số mục nhiều chữ số "#12" (`dotbien:kw03-so-muc-dai`).

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- **chặn:** câu "S3 tra máy 09, trả 'không tìm thấy máy 09'" sửa theo số đo (test dò 09/11): S3 không nhận ra thực thể; câu ngoài phạm vi bị từ chối, câu đòi lượng thiếu máy được hỏi lại; quyết định ở S4 / S5; AC6 của tệp và phiếu sửa theo.
- câu 7 nay do người viết tự đo (hai vi phạm `QUANTITY_FROM_DOCUMENT`); danh sách test của `kw03/kiemso` cập nhật (9 test).

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: dòng L2 của bảng 5.6 ("S3 kiểm thực thể có tồn tại") sửa theo mã: EAIS @`f24c0e9` không có bước đó; S4 / S5 chặn câu không khớp ý định hay thiếu khe; câu **tri thức** có tiền đề sai vẫn tới model khi có đoạn khớp (test dò 09/11, kho chỉ có QT-01: "Quy định cấp dầu cho máy 09 thế nào?" ra `calls=1`; "Quy trình xử lý khi máy 09 hỏng là gì?" ra `INSUFFICIENT_EVIDENCE`, `calls=0`). Cổng quyết định TN2, AC6 của tệp và phiếu sửa theo.
- nhỏ: `ForbidUnitWords` chặn **số đứng cạnh** chữ đơn vị (`knowledge.go:37-41`); dòng "Mục tương ứng" chỉ còn 0.4 (3.7 thuộc 10, 5.4 thuộc 08); S8 mặc định trỏ `app.go:133`, `:148-158` thay vì chú thích.
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): "40 km" từng có thể đọc thành 40.000 nếu bỏ `\b` sau hậu tố "k" → test giữ (`dotbien:kw03-hau-to-k`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: số mơ hồ vẫn phải báo khi một cách đọc của nó có trong bằng chứng → `TestMoHoDuCoTrongBangChung` (`dotbien:kw03-mo-ho-du-co`).
- nhỏ: "(9 test)" → 10, thêm ý hậu tố "k".

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- ngày một chữ số và năm hai / bốn chữ số, tên máy một chữ số, mã một chữ số, nhóm nghìn đầu ba chữ số (`dotbien:kw03-ngay-ngan`, `dotbien:kw03-ten-may-ngan`, `dotbien:kw03-ma-ngan`, `dotbien:kw03-nhom-dau`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): `\b` của Go chỉ là biên ASCII nên "3 kỳ" đọc thành 3000, "400 kể cả" thành 400000 → `tachSo` bỏ hậu tố "k" khi ngay sau là một chữ cái (kể cả có dấu), và bỏ `\b` thừa khỏi `reSo`; mã cũ làm ca mới đỏ (`TestHauToKVaChuCoDau`, `dotbien:kw03-k-chu-co-dau`); dòng `dotbien:kw03-hau-to-k` nay phá kiểm tra mới ở chữ ASCII ("40 km").
- nên sửa: "4 K" (có dấu cách) mới được test qua `chuanSo` → test qua `tachSo` và `kiem` (`dotbien:kw03-k-cach`).
- nhỏ: số test cập nhật (11 + 4); quét lại sau sửa: "400 Kể cả" (K hoa) cũng là chữ (`dotbien:kw03-k-hoa`).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa (câu sai cơ chế EAIS): đáp án câu 8(c) nói EAIS "chưa thấy luật riêng" cho "4,000" → sửa theo mã: EAIS đọc "4.000", "4,000" là 4000 (`data/normalization/decimal.go:22-24`, `:81-83`), "4.000" chỉ đổi tên luật thành `number:digits:vi_thousands` (`data/normalization/engine.go:261-268`), không hỏi lại; test `TestParseLocaleNumber` chạy 10/11: `ok`. 5.2.8 ghi rõ lab chọn MƠ HỒ còn EAIS chọn đọc nghìn, và đánh đổi.
- nên sửa: "40 KM" (K hoa trước chữ hoa) chưa có ca; luật cốt lõi "số không có trong bằng chứng là vi phạm" chưa có dòng bảng, chưa có ca lệch 10 lần → `TestKMHoaVaLechMuoiLan` (`dotbien:kw03-k-hoa-hoa`, `dotbien:kw03-so-ngoai-bang-chung`).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | thêm 5.2.8: phân loại nguồn của con số; ghi rõ EAIS hiện chặn cả định mức lấy từ tài liệu; thêm AC8, câu 8 | agent ngoài nêu chuyện định mức và giao dịch; người viết đọc mã và thấy EAIS chặn cả định mức |
| 06/11/2026 | bộ kiểm thí nghiệm 1: "4.000" / "4,000" giờ báo **mơ hồ**, không tự đọc thành 4; thêm test, đột biến đỏ | agent ngoài |
| 06/11/2026 | 5.2.3: một câu sai mang được nhiều nhãn; 5.2.7: bảng số đo (lọt, chặn oan, im sai, bắt lỗi cài) và luật SMOKE; thí nghiệm 2–4 gắn SMOKE | agent ngoài |
| 06/11/2026 | thêm mức bằng chứng cho 5.6, mục 5.10, 5.11 | theo skill `hoc-sau-keyword` |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): 5.6 trộn bộ kiểm S9 của nhánh số liệu (mẫu, `ask.go:658-668`: `Fidelity` + `BindClaims`) với nhánh tri thức (model, `ask.go:832-850`: `Bound`, `Fidelity`, `ForbidDimensions`, `ForbidUnitWords`, rồi `Subjects` → `InsufficientEvidence`). Tách thành hai bảng; sửa lời giải câu 6 (bị `ForbidDimensions` chặn, không phải `BindClaims`) | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra, bước chi phí cho từng thí nghiệm; thêm luồng a–d kèm `tệp:dòng` và dòng Q1–Q5 | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: `Subjects` đang tắt ở pack construction (`pack.go:130`); câu 8a dừng ở `asksFactQuantity` (`ask.go:700`) trước model; AC1–AC8; `qit/15` có số dòng; trần TN2, TN3 6 → 7. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: câu 8a đo lại bằng test dò: không thoát ở `asksFactQuantity` (bản sửa vòng 2 sai), chặn ở `ForbidDimensions`; `kw03/kiemso` báo MƠ HỒ cho cách viết không kiểu Việt; vế đỏ TN1 sửa hệ quả; câu 2 (c) bị bắt khi mã không có trong bằng chứng. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | quét đột biến tự sinh trước soát vòng 10: thêm ca biên và dòng bảng (cuối 5.10) | người viết (công cụ `log/cong-cu/tusinh.py`) |
| 10/11/2026 | soát độc lập vòng 10: KHÔNG ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
