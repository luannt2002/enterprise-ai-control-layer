# 11. Compute-aware: tính tiền và thời gian trên mỗi câu ĐÚNG ĐÃ KIỂM, không trên mỗi lời gọi

> **Đọc trước:** `02-CONTEXT-WINDOW.md` (5.2.3 tiền n², 5.2.6 cache tiền tố), `04-API-MESSAGES.md` (`usage`, thử lại, trần thời gian), `06-ROUTER-JEV.md` (luật trước, model sau), `08-EVAL-VERIFICATION.md` (câu đúng đã kiểm), `09-EMBEDDING.md` (5.2.7 cache ngữ nghĩa).
> **Mục tương ứng trong roadmap:** 6.2, 4.4.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 **ĐẠT**; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người trả tiền model, chịu độ trễ trước khách, và ký ngân sách cho hệ AI,
> **tôi muốn** biết tiền và thời gian của mỗi câu đi đâu, đòn bẩy nào giảm thật, đòn bẩy nào chỉ dời tiền sang chỗ khác,
> **để** chọn kiến trúc rẻ **mà vẫn đúng**, và không bị cuốn theo lối "đốt thêm token cho thông minh".

**Câu hỏi của roadmap cũ** (mục 6.2): hệ A đúng 90 % với 100 đồng/câu; hệ B đúng 88 % với 5 đồng/câu. Chọn theo gì?

**Kịch bản thật** (EAIS @`f24c0e9`, `DOC_CLAIM` qua tệp hiểu EAIS §6 và tệp hiểu 3 §12.7):
- EAIS **có đếm** lời gọi, token vào, token ra, token đọc / ghi cache cho mỗi lượt, nhưng chỉ của model viết câu và lớp viết lại câu hỏi; nhúng và xếp lại **không** được đếm (5.2.7);
- nhưng **chưa có ngân sách hay hạn mức chi phí**;
- các bảng A/B của tenant đầu tiên **chưa có cột chi phí**.

Tức là đã đo được tiền, mà chưa dùng tiền để **quyết**.

Sau keyword này anh trả lời được câu A / B ở trên bằng số, và nói được EAIS còn thiếu gì.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 02, 04, 06 | AC của các tệp đó đã tích trong `lab/SO.md` |
| đã đọc 08 (câu đúng đã kiểm) và 09 (cache ngữ nghĩa) | — |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw11/... ./kw02/...` |
| subllm sống (cho thí nghiệm 4) | `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | hai phương án có giá mỗi lời gọi và tỉ lệ đúng | so | tính **tiền trên mỗi câu đúng đã kiểm**, gồm cả tiền xử lý câu sai (người đọc lại, vòng sửa); nói vì sao rẻ mỗi lời gọi chưa chắc rẻ mỗi câu đúng | 5.2.1, TN1, câu 1 |
| AC2 | một lượt chậm | chẩn đoán | chia thời gian: hàng đợi + mạng + **prefill** + **decode** + kiểm + thử lại; nói khâu nào tăng theo token vào, khâu nào theo token ra; stream đổi gì, không đổi gì | 5.2.2, TN2, TN4, câu 2 |
| AC3 | một prompt có phần cố định dài | được hỏi "cache tiết kiệm bao nhiêu" | nói ghi cache **đắt hơn**, đọc cache **rẻ hơn**; dưới ngưỡng độ dài thì **không cache mà không báo lỗi**; sửa phần đầu mỗi lượt thì **đắt hơn không cache**; phải **đo** trong `usage`; và nói semantic cache khác cache tiền tố: nó có thể trúng nhầm câu phủ định, năm, tenant | 5.2.3, TN3, câu 3 |
| AC4 | một luồng có nhiều bước | đặt model | bỏ hẳn lời gọi model chỗ luật làm được; model **nhỏ** cho việc hẹp; model lớn chỉ cho câu khó; chỉ ra EAIS: đường số liệu 0 lời gọi model (S8 `core/pipeline/ask.go:647`), vai model chỉ bật khi pack **và** biến môi trường cùng bật | 5.2.4, 5.2.5, câu 4 |
| AC5 | đề xuất "chạy phân tán / chạy tại máy cho rẻ" | đánh giá | nói tử huyệt compute; chỉ phân tán khi nút thắt **đã đo**; chạy tại máy cần tính **điểm hoà vốn** trước khi tải | 5.2.6, câu 5 |
| AC6 | một tính năng mới có model | ghi ngân sách | đặt **trần** (số lời gọi, token, tiền) mỗi lượt và mỗi ngày; đếm **cả lời gọi lỗi**; báo cáo A/B phải có cột tiền / câu đúng | 5.2.7, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–3; `go test ./kw11/...` xanh; đã thử đột biến cho `tiencau` và `cache` và thấy đỏ.
- [ ] Thí nghiệm 4: chạy, ghi nhãn **SMOKE**; ghi `prompt_tokens`, `completion_tokens`, thời gian của từng lần; lập **bảng tiền** của hai ca tính từ `usage` của lần chạy thật (giá vào / ra ghi nguồn và ngày).
- [ ] Đã trả lời 6 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Bài lab L5.3 (`lab/04-ROADMAP-LAB.md`) ĐẠT.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

AC6 (ngân sách, trần) thêm ở tệp này trước, rồi phiếu 11 ở `README.md` được cập nhật theo; nay phiếu có đủ AC1–AC6.

---

## 5. Description (Request & Spec)

**Request:** hiểu tiền và thời gian của một hệ có model tới mức tính được bằng tay, đo được bằng `usage`, và dùng được để chọn kiến trúc.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 6.2 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:378`) · compute-aware architecture: cả tệp, 5.2.1–5.2.7.
  - tiền trên mỗi câu đúng đã kiểm;
  - độ trễ: prefill, decode, thử lại, stream;
  - cache tiền tố;
  - bỏ lời gọi model, model nhỏ, định tuyến theo độ khó (specialized model routing);
  - phân tán và chạy tại máy;
  - ngân sách và trần;
  - đo tiền trong báo cáo.
- **Không gồm:**
  - giá cụ thể của từng hãng (để trong `.env`, đổi theo thời gian);
  - tối ưu phục vụ model ở tầng GPU (gom lô, lượng tử hoá): chỉ nói ở mức "vì sao nó tồn tại".

### 5.1 Diagram (workflow)

**Một câu:** với **mỗi bước** của luồng, hỏi theo thứ tự này:
1. **cần model không** (không cần thì 0 đồng);
2. nếu cần thì **model nhỏ nhất đạt ngưỡng** là model nào;
3. phần lặp lại có **cache** được không;
4. cuối cùng đo **tiền và thời gian trên mỗi câu đúng đã kiểm**, kể cả câu sai phải chuyển người.

```text
 câu hỏi
   │
   ▼
 bước này CẦN model không? ── không ──► code / SQL / luật  (0 đồng, mili giây)       ← đòn bẩy lớn nhất
   │ có
   ▼
 model NHỎ NHẤT đạt ngưỡng trên bộ đo? ──► model nhỏ, việc hẹp                         ← định tuyến theo độ khó
   │ câu khó / không chắc
   ▼
 model lớn  (có trần: số lời gọi · token · tiền · giây)
   │
   ▼
 phần cố định ĐẦU prompt ≥ ngưỡng?  ──► cache tiền tố (đọc 0,1× · ghi 1,25×) — ĐO trong usage
   │
   ▼
 S9 kiểm ──► đúng: tính vào mẫu số │ sai: người xử lý = TIỀN cộng vào tử số
   │
   ▼
 ĐỒNG / CÂU ĐÚNG ĐÃ KIỂM  ·  GIÂY / CÂU (P95)      ← đơn vị để so mọi phương án
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Đơn vị đo: tiền trên mỗi câu đúng đã kiểm

**Cơ chế.** Tiền của một hệ có model không chỉ là tiền gọi model:

```text
              tiền model (mọi lời gọi, kể cả lời gọi lỗi và thử lại)
            + tiền xử lý câu sai (người đọc lại, vòng sửa, khách phàn nàn)
            + tiền hạ tầng (nhúng, lưu trữ, vết)
đồng/câu = ─────────────────────────────────────────────────────────────
                         số câu ĐÚNG đã qua kiểm
```

**Thí nghiệm 1** (1.000 câu; giá và tỉ lệ đúng là **minh hoạ**; câu sai bị chặn thì người xử lý, 200 đồng/câu). Tham số đủ để tính lại bằng tay: model lớn đúng 90 %, 100 đồng/câu; model nhỏ đúng 70 %, 5 đồng/câu; đường luật nhận 60 % câu, đúng 99 %, 0 đồng (`lab/kw11/tiencau/main.go:42-47`):

| Phương án | Tiền model | Tiền người | Câu đúng | Đồng / câu đúng |
|---|---|---|---|---|
| A: model lớn cho mọi câu | 100.000 | 20.000 | 900 | **133,3** |
| B: model nhỏ cho mọi câu | 5.000 | 60.000 | 700 | **92,9** |
| C: luật trước, model nhỏ phần còn lại | 2.000 | 25.200 | 874 | **31,1** |
| D: luật trước, model lớn phần còn lại | 40.000 | 9.200 | 954 | **51,6** |

**Đọc bảng:**
- B rẻ hơn A **20 lần mỗi lời gọi**, nhưng chỉ rẻ hơn khoảng **1,4 lần mỗi câu đúng**, vì câu sai chuyển sang người.
- Đòn bẩy lớn nhất là **bỏ hẳn lời gọi model** cho phần câu luật làm được (C, D): 60 % câu đi đường luật, 0 đồng model, đúng 99 %.
- D đúng nhiều nhất (954) nhưng đắt hơn C khoảng 1,66 lần mỗi câu đúng (51,6 / 31,1). Chọn C hay D là **quyết định kinh doanh**: một câu sai đắt cỡ nào?

**Câu A / B của roadmap** (90 % với 100 đồng, 88 % với 5 đồng): đừng chọn bằng hai con số đó. Phải thêm:
- **cái giá của một câu sai** (bot báo dầu sai một con số dính tiền thì đắt hơn nhiều so với 200 đồng);
- **độ ổn định** (pass^k, keyword 08);
- tỉ lệ đúng đo **trên cùng bộ câu**, có nhánh nền.

📝 Người ghi learning-with rút ra (`qit/15:126`, không phải lời QIT): đơn vị đo nên là **chi phí trên mỗi câu trả lời đã kiểm đúng**, không phải số token đã đốt.

#### 5.2.2 Độ trễ: prefill, decode, và vì sao trả lời dài chậm hơn hỏi dài

**Cơ chế** (keyword 01, 5.2.7):
- **prefill**: model đọc **mọi** token vào **song song**. Nhanh trên mỗi token, nhưng tăng theo độ dài vào.
- **decode**: model sinh **từng** token ra, mỗi token một vòng. Chậm trên mỗi token.

**Thời gian một lượt** (tệp hiểu 3 §5.10, `THEORY`):

```text
T = hàng đợi + mạng + prefill(token vào) + decode(token ra) + kiểm + thử lại
```

**Thí nghiệm 2** (tốc độ là **minh hoạ**: prefill 5.000 token/giây, decode 50 token/giây):

| Ca | Vào | Ra | Token đầu | Tổng |
|---|---|---|---|---|
| câu ngắn, trả lời ngắn | 500 | 100 | 0,42 s | 2,42 s |
| nhét thêm 20.000 token tài liệu | 20.500 | 100 | 4,42 s | 6,42 s |
| trả lời dài 800 token | 500 | 800 | 0,42 s | **16,42 s** |
| câu ngắn, bị 429 một lần | 500 | 100 | 3,82 s | 5,82 s |

**Đọc bảng:**
- Nhét thêm tài liệu làm **token đầu** chậm hẳn (prefill). Đó là lý do "ít mà đúng" của keyword 02 còn là chuyện **độ trễ**.
- Trả lời dài làm **tổng** chậm nhất, vì decode từng token. Bắt model trả lời gọn, hoặc dựng câu bằng **mẫu** (đường số liệu của EAIS), là đòn bẩy độ trễ lớn.
- Một lần 429 cộng thêm cả thời gian chờ **lẫn** một lượt gọi nữa (keyword 04: thử lại phải có trần tổng). Mô hình trong lab tính lần bị 429 bằng **trọn** một lượt gọi (cả prefill và decode); thực tế 429 thường bị trả **trước** khi model xử lý gì, nên 5,82 s là cận trên. Con số hợp lý hơn khoảng 3,7 s: lần bị 429 chỉ tốn hàng đợi + mạng (0,2 + 0,1 = 0,3 s), cộng 1 s chờ, cộng một lượt gọi trọn 2,42 s, ra 0,3 + 1 + 2,42 = 3,72 s (`THEORY`, chưa đo).

**Stream** (keyword 04, 5.2.5): người dùng thấy chữ đầu sớm, nhưng **tổng** không đổi. Và câu chưa kiểm thì không được stream thẳng cho khách.

**Đo đúng:** báo **P95** (95 % lượt nhanh hơn mức này), không chỉ trung bình. Khách nhớ lượt chậm.

**Phục vụ model** (tệp hiểu 3 §12.7, `[TÓM]`): đơn vị đúng của máy chủ model là **goodput**, tức số yêu cầu mỗi giây **đạt** mức hẹn về thời gian. Không phải số yêu cầu thô.

#### 5.2.3 Cache tiền tố: rẻ thật, nhưng có điều kiện và có bẫy

**Cơ chế** (keyword 02, 5.2.6): phần **đầu** prompt giống hệt lượt trước thì dùng lại phần đã tính.

**Giá** (tài liệu prompt caching của Anthropic, mở 05/11/2026, ghi ở tệp hiểu 3 §12.7; nhà cung cấp khác có luật khác):
- **ghi** cache: 1,25× giá token vào thường (hạn sống 5 phút), 2× (hạn 1 giờ);
- **đọc** cache: 0,1×;
- tiền tố **ngắn hơn ngưỡng** (512–4.096 token tuỳ model) thì **không được cache, và không báo lỗi**.

**Thí nghiệm 3** (giá 1 token vào thường = 1; ngưỡng 1.024 là minh hoạ):

| Ca | Không cache | Có cache |
|---|---|---|
| tiền tố 3.000, 1 lần | 3.200 | **3.950** (đắt hơn: chỉ có ghi) |
| tiền tố 3.000, 2 lần | 6.400 | 4.450 |
| tiền tố 3.000, 10 lần | 32.000 | 8.450 |
| tiền tố 900 (dưới ngưỡng), 10 lần | 11.000 | **11.000** (không cache, không lỗi) |
| tiền tố 3.000, **mỗi lượt sửa phần đầu**, 10 lần | 32.000 | **39.500** (đắt hơn không cache) |

**Bốn bài học:**
1. Cache chỉ có lời khi **cùng tiền tố được dùng lại** trong hạn sống.
2. **Sửa một chữ ở đầu** mỗi lượt (chèn giờ hiện tại, tên người hỏi, số lượt) biến **mọi** lượt thành lượt ghi: **đắt hơn** không cache. Đây là cơ chế đằng sau luật "Prompt đứng yên = tiền" trong `CLAUDE.md` của anh.
3. Tiền tố dưới ngưỡng thì không có gì xảy ra, và **không ai báo**. Phải **đo** token đọc / ghi cache trong `usage` (EAIS có đếm, 5.2.7).
4. Cache **câu trả lời** theo độ giống (semantic cache) là chuyện khác hẳn, và rủi ro hơn: trúng nhầm câu **phủ định**, nhầm **năm**, nhầm **tenant** (keyword 09, 5.2.7; tệp hiểu 3 §5.8).

**Thứ tự đặt prompt** (keyword 02): chỉ dẫn hệ thống, mô tả tool, tài liệu cố định ở **đầu**; lịch sử mới, câu hỏi ở **cuối**.

#### 5.2.4 Đòn bẩy lớn nhất: không gọi model

**Mỗi bước bỏ được lời gọi model là 0 đồng, vài mili giây, và tất định.**

**EAIS làm điều này ở ba chỗ** (`SOURCE_VERIFIED` @`f24c0e9`):
- **đường số liệu:** S8 dựng câu bằng **mẫu** của tenant, **không** gọi model (`core/pipeline/ask.go:647`). Cả luồng (a) có 0 lời gọi model (README mục 1.2);
- **vai model mặc định tắt:** lớp viết lại câu hỏi chỉ bật khi pack bật **và** biến môi trường đặt; thiếu một bên thì tắt (`cmd/eais/app.go:136-145`). S8 sinh câu bằng model cũng chỉ khi **cả hai** cùng bật; thiếu một bên thì **trích nguyên văn, 0 lời gọi model** (`:148-158`);
- **luật trước ở S4:** câu luật nhận ra là ý định **số liệu** thì không dò, không gọi model (keyword 06). Ý định **tri thức** mà hội thoại đã có lượt trước thì lớp viết lại câu hỏi (nếu bật) **vẫn được gọi** (`core/pipeline/hoi_thoai.go:64-66`, logic ở `:74-77`, `:85-87`).

**Khi bật vai viết lại câu hỏi, EAIS còn ghi cảnh báo**: câu hỏi và các lượt trước "gửi ra dịch vụ ngoài" (`app.go:144`). Tiền và **dữ liệu rời máy** đi cùng một chỗ (keyword 07, 5.2.6).

#### 5.2.5 Model nhỏ cho việc hẹp, model lớn cho câu khó

**Cơ chế** (specialized model routing; roadmap 4.4):
- bậc thang **luật → model nhỏ → model lớn**;
- chỉ leo bậc khi bậc dưới **không chắc** (ngưỡng ba vùng, keyword 06);
- mỗi việc hẹp dùng model hợp nhất cho việc đó: viết lại câu hỏi, phân loại, trích số, viết câu.

**Bằng chứng ngoài** (tệp hiểu 3 §12.4, §12.7, `[TÓM]`, chưa mở bài gốc):
- **RouteLLM** (ICLR 2025): bộ định tuyến chọn model mạnh / yếu theo từng câu, giảm chi phí **hơn 2×** mà chất lượng gần model mạnh. Mức tiết kiệm **đổi theo loại bài**: khoảng 85 % ở một bộ hội thoại, khoảng 35 % ở một bộ toán.
- **"Small Language Models are the Future of Agentic AI"** (NVIDIA, 2025): agent chủ yếu lặp các bước **hẹp**, cần **đúng khuôn** hơn sáng tạo, nên model nhỏ là mặc định, model lớn cho việc khó. **Bước 1** của họ: **ghi log mọi lời gọi model**, để sau này có dữ liệu chọn hoặc huấn luyện model chuyên biệt.
- **Compute lúc suy luận theo độ khó** (Snell và cộng sự, ICLR 2025): chiến lược tốt nhất **phụ thuộc độ khó** từng câu. Ở câu model nhỏ đã làm được một phần, chi thêm compute lúc suy luận thắng một model **lớn hơn 14 lần** khi cùng tổng FLOPs. Chủ yếu đo trên toán.

**Hệ quả:**
- đo router theo **tiền / câu đúng** và **tỉ lệ leo thang**, không đo "% câu đi đường rẻ" (keyword 06, 5.2.7);
- **đừng train** model chuyên biệt trước khi có log và bộ đo. Vết S0–S10 của EAIS chính là "bước 1" đó (tệp hiểu 3 §12.4, `Mới nghi`).

🎬 QIT (`qit/15:117-124`): hãng lớn có tiền khi người dùng **đốt token**, nên đẩy ra **looping** (agent chạy liên tục, không cần người) và **token maxing**. Lối của QIT là một **model nhỏ chạy tại máy** viết câu SQL, đưa con số cho model chính: "chỉ tốn vài token". 💡 Nghĩa là: tự đo tiền của mình, đừng lấy cách dùng mà hãng khuyến khích làm thước.

#### 5.2.6 Phân tán và chạy tại máy: chỉ khi nút thắt đã đo

**Tử huyệt compute** (🎬 `qit/15:29`, `:141-151`; các lý do thất bại ở `:145-148`, kết luận ở `:151`):
- QIT từng làm **suy luận phân tán**, gom điện thoại rảnh để chạy AI, và kể sản phẩm đó **thất bại**: khó chia việc rồi ráp lại, cấu hình từng máy khác nhau, dữ liệu dư thừa và cũ;
- kết luận của ông: **tập trung** giải tốt hơn.

Tệp hiểu 3 (K10) kiểm lại một ví dụ trong video và thấy **lý do** ông nêu đã cũ so với tài liệu hiện tại của công cụ đó. Nhưng **kết luận** "mặc định tập trung" vẫn hợp lý.

**Luật** (tệp hiểu 3 M8): **phân tán chỉ khi nút thắt đo được** (bộ nhớ, thông lượng, độ trễ, tiền). Model vừa một GPU thì chạy phân tán thường **chậm hơn**, vì thêm khâu truyền.

**Chạy model tại máy** (cổng đóng, `README.md` mục 5). Tính **điểm hoà vốn** trước khi tải:
- **được:** 0 đồng mỗi lời gọi; dữ liệu **không rời máy**;
- **mất:** tiền máy (GPU), điện, người vận hành; model nhỏ hơn thì có thể **đúng ít hơn**, mà câu sai cũng là tiền (5.2.1);
- **cần biết trước:** dung lượng tải (báo trước, luật của lò), bộ nhớ GPU, tốc độ decode đo thật.

Chưa đo những thứ đó thì chưa quyết.

#### 5.2.7 Ngân sách và trần: đo được thì phải dùng để chặn

**EAIS đã đếm** (`cmd/eais/app.go:562-572` @`f24c0e9`):
- mỗi lượt cộng **số lời gọi**, token vào, token ra, token **đọc** cache, token **ghi** cache;
- và đếm **cả lời gọi lỗi**: "tiền (nếu có) đã tiêu" (`cmd/eais/app.go:566`); hai nơi gọi đều đếm **trước** khi xét lỗi (`:555-557`, `:613-615`). Một lời gọi bị 502 sau khi nhà cung cấp đã xử lý vẫn có thể bị tính tiền.
- **chỉ hai nơi** được đếm: cổng sinh câu S8 (`cmd/eais/app.go:557`, `:615`) và lớp viết lại câu hỏi S4 (`meteredRewriter`, `cmd/eais/app.go:648-655`; không cộng token cache). Lưu ý `:557` đếm **mọi** cổng không phải `answerFallback`, mà mặc định đó là bản **trích nguyên văn**, không gọi model nào (`cmd/eais/app.go:133`, `:556-557`): một lượt tri thức "0 lời gọi model" vẫn ghi `Calls = 1`, 0 token vào vết. Test của EAIS chốt đúng điều này (`cmd/eais/server_test.go:153-163`; chạy 09/11: `ok`). Khi bật model thật, model bọc trong `answerFallback` và chỉ đếm ở `:615` (`cmd/eais/app.go:158`). Vậy "số lời gọi" trong vết không phải "số lời gọi model trả phí": tính tiền thì lọc theo tên model (`extractive` là 0 đồng). Bên **nhúng** và bên **xếp lại** dựng ở `cmd/eais/app.go:200-210` mà không bọc lớp đếm nào (`git grep -n "countUsage\|acc.calls" f24c0e9 -- cmd/eais` chỉ ra `:557`, `:562`, `:563`, `:566`, `:615`, `:655`). Lời gọi nhúng câu hỏi mỗi lượt (`intelligence/rag/semantic.go:137`) và lời gọi xếp lại **không vào số đếm**, mà đây đúng là loại chi phí đã làm hết số dư (keyword 09).

**EAIS chưa có** (tệp hiểu EAIS §6, `DOC_CLAIM`): **ngân sách hay hạn mức chi phí**.

**Trần cần có:**

| Trần | Mỗi lượt | Mỗi ngày / tenant | Vượt thì |
|---|---|---|---|
| số lời gọi model | có (nhất là vòng agent, keyword 12) | có | dừng, trả "chưa trả lời được", ghi vết |
| token vào / ra | có (`max_tokens`; ngân sách cửa sổ, keyword 02) | có | cắt ngữ cảnh theo ưu tiên, hoặc từ chối |
| tiền | — | có | chuyển đường rẻ hơn (luật, trích nguyên văn), báo động |
| thời gian | có (trần tổng, keyword 04) | — | dừng, trả lỗi có kiểu |

**Báo cáo A/B phải có cột tiền.** Đề xuất ở tệp hiểu 3 §12.7 (`ĐỀ XUẤT`): thêm token vào / ra, số lời gọi, tỉ lệ trúng cache, **tiền / câu ĐẠT**, tách theo đường × loại câu.

**subllm ở lò:** stream **không** trả `usage` (`viet-keyword` mục 5). Đo tiền thì gọi không stream.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.1: giá người xử lý (200 đồng / câu) là minh hoạ; việc mà một câu sai rất đắt thì đơn vị đo phải tính cả giá của câu sai.
- 5.2.2: tỉ lệ thời gian prefill / decode khác theo phần cứng và nhà cung cấp; đo trên dịch vụ của mình.
- 5.2.3: hệ số đọc cache và ngưỡng tối thiểu khác theo model, kể cả trong cùng một hãng.
- 5.2.5: model nhỏ chỉ đáng khi đã đo đủ đúng trên đúng việc hẹp đó.
- 5.2.6: phân tán, chạy tại máy chỉ khi nút thắt đã đo.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Model rẻ gấp 20 lần thì hệ rẻ gấp 20 lần." | Câu sai cũng là tiền. Ở TN1, rẻ 20 lần mỗi lời gọi chỉ còn rẻ khoảng 1,4 lần mỗi câu đúng. |
| 2 | "Tiền = tổng token × giá." | Thiếu lời gọi lỗi, thử lại, tiền người xử lý câu sai, hạ tầng (5.2.1, 5.2.7). |
| 3 | "Có cache thì luôn rẻ hơn." | Ghi cache đắt hơn; dưới ngưỡng không cache mà không báo; sửa phần đầu mỗi lượt thì đắt hơn không cache (TN3). |
| 4 | "Bot chậm vì hỏi dài." | Thường vì **trả lời dài**: decode từng token. Hỏi dài làm chậm token đầu (TN2). |
| 5 | "Stream làm bot nhanh hơn." | Chỉ chữ đầu tới sớm; tổng không đổi; và không được stream câu chưa kiểm. |
| 6 | "Chạy phân tán / tại máy cho rẻ." | Chỉ khi nút thắt đã đo và điểm hoà vốn có lời; mặc định tập trung (5.2.6). |
| 7 | "Đo tiền là việc sau khi chạy thật." | EAIS đã đếm từ đầu (`countUsage`) cho model viết câu và lớp viết lại; thiếu là **dùng** số đó (trần, ngân sách, cột tiền trong A/B) và **đếm cả nhúng, xếp lại** (5.2.7). |
| 8 | "Agent chạy liên tục là tận dụng AI tối đa." | Looping và token maxing là cách dùng có lợi cho bên bán token; đo tiền / câu đúng của chính mình (🎬 QIT). |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **02:** tiền n² của hội thoại; cache tiền tố; ít mà đúng.
  - **04:** `usage`; thử lại có trần; stream không có `usage` trên subllm.
  - **06:** luật trước, model sau; ngưỡng ba vùng để leo bậc.
  - **08:** câu đúng **đã kiểm** là mẫu số; pass^k.
  - **09, 10:** giá nhúng lại cả kho; điểm hoà vốn đưa thẳng so với RAG.
- **Sau:**
  - **12 Agent:** trần bước, token, tiền là cái phanh của vòng lặp.
  - **15:** compute-aware là một trục của kiến trúc EAIS (P2 lõi tất định chính là đòn bẩy rẻ nhất).

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Bốn thí nghiệm. 1–3 chạy bằng Go, tất định, không tốn tiền. Thí nghiệm 4 gọi model.

#### Thí nghiệm 1 (Go): tiền trên mỗi câu đúng đã kiểm

- **Mục tiêu:** thấy "rẻ mỗi lời gọi" và "rẻ mỗi câu đúng" khác nhau ra sao, và đòn bẩy nào lớn nhất.
- **Mã:** `lab/kw11/tiencau/main.go`.
  - 1.000 câu; 4 phương án (A–D ở 5.2.1). Giá và tỉ lệ đúng là **minh hoạ**.
  - Câu sai bị chặn thì người xử lý, 200 đồng/câu.
  - Test: một ca tính tay (phải ra 220); 0 câu đúng thì **không** ra con số.
- **Đoán trước:** xếp A–D theo đồng / câu đúng.
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): xếp đúng C < D < B < A theo đồng / câu đúng ⇒ hiểu đơn vị đo; xếp theo giá mỗi lời gọi ⇒ đọc lại 5.2.1.
- **Lưu:** đầu ra thô vào `lab/runs/kw11-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw11/tiencau | tee runs/kw11-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw11/tiencau | tee -a runs/kw11-tn1.txt
  ```
- **Vế đỏ:** bỏ tiền người (tính `0` thay vì `(soCau - dung) * giaNguoi`). Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw11-tien-nguoi`.
- **Làm thêm:** đổi `giaNguoi` thành 2.000 (một câu sai dính tiền, khách phàn nàn). Thứ tự A–D đổi thế nào? B còn rẻ hơn A không?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
1000 câu, người xử lý câu bị chặn: 200 đồng/câu (minh hoạ)

phương án                              tiền model tiền người câu đúng  đồng/câu đúng
A model lớn cho mọi câu                    100000      20000      900          133.3
B model nhỏ cho mọi câu                      5000      60000      700           92.9
C luật trước, model nhỏ phần còn lại         2000      25200      874           31.1
D luật trước, model lớn phần còn lại        40000       9200      954           51.6
```

Lúc viết, đột biến "quên tiền người" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Xem 5.2.1. Đòn bẩy lớn nhất là **bỏ lời gọi model** cho phần câu luật làm được (C, D).
- Khi một câu sai đắt lên (làm thêm: 2.000 đồng), phương án **đúng nhiều** thắng: D vượt C, và B (đúng 70 %) thành đắt nhất. "Rẻ" phụ thuộc vào **giá của một câu sai**, mà giá đó là quyết định kinh doanh, không phải kỹ thuật.
- Mô hình này giả định mọi câu sai đều bị S9 chặn. Câu sai **lọt** tới khách còn đắt hơn nữa, và không hiện trong bảng. Đó là lý do cột "câu sai lọt" của keyword 03 và 08 phải đo riêng.
</details>

#### Thí nghiệm 2 (Go): độ trễ một lượt, chia theo khâu

- **Mục tiêu:** thấy khâu nào ăn thời gian khi hỏi dài, trả lời dài, hay bị thử lại.
- **Mã:** `lab/kw11/tre/main.go`.
  - T = hàng đợi + mạng + prefill + decode + kiểm + thử lại.
  - Tốc độ là **minh hoạ**: prefill 5.000 token/s, decode 50 token/s.
  - In thời gian tới **token đầu** và **tổng**.
- **Đoán trước:** nhét thêm 20.000 token tài liệu, hay trả lời dài 800 token, cái nào làm tổng chậm hơn?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): trả lời dài làm tổng chậm hơn tài liệu dài ⇒ cắt độ dài trả lời trước khi cắt ngữ cảnh; tài liệu dài làm chậm hơn ⇒ với tốc độ prefill, decode đang đặt, cắt ngữ cảnh trước.
- **Lưu:** đầu ra thô vào `lab/runs/kw11-tn2.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** đặt tốc độ decode bằng tốc độ prefill: kết luận "trả lời dài chậm hơn" phải đổi. Không đổi ⇒ mô hình độ trễ không dùng tham số đó.
- **Làm:** `GOTOOLCHAIN=local go run ./kw11/tre | tee runs/kw11-tn2.txt`
- **Làm thêm:** đổi `decode` thành 150 (một model nhỏ, nhanh hơn). Ca "trả lời dài" còn bao nhiêu giây?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
ca                                    vào       ra  token đầu       tổng
câu ngắn, trả lời ngắn                500      100      0.42s      2.42s
nhét thêm 20.000 token tài liệu     20500      100      4.42s      6.42s
trả lời dài 800 token                 500      800      0.42s     16.42s
câu ngắn, bị 429 một lần              500      100      3.82s      5.82s
```
</details>

<details><summary>Giải thích</summary>

- Trả lời dài chậm hơn hỏi dài nhiều: 800 token ra mất 16 giây, còn 20.000 token vào chỉ thêm 4 giây. Decode là từng token một; prefill đọc song song.
- Với hệ trả lời khách, đòn bẩy độ trễ là: câu trả lời **gọn**; dựng câu bằng **mẫu** khi được (đường số liệu của EAIS, 0 decode); model nhỏ có decode nhanh cho việc hẹp.
- Thử lại một lần cộng cả 1 giây chờ lẫn một lượt nữa: trần **tổng** thời gian phải tính cả thử lại (keyword 04).
- Đây là mô hình đơn giản (minh hoạ): không có gom lô, không có cache. Số thật phải đo (thí nghiệm 4).
</details>

#### Thí nghiệm 3 (Go): giá cache tiền tố, và ba bẫy

- **Mục tiêu:** tính tay giá có cache, và thấy ba chỗ cache **không** tiết kiệm.
- **Mã:** `lab/kw11/cache/main.go`.
  - Hệ số ghi 1,25×, đọc 0,1× (theo tài liệu đã mở 05/11; ghi ở tệp hiểu 3 §12.7). Ngưỡng 1.024 token là minh hoạ.
  - 5 ca: 1 lần, 2 lần, 10 lần, dưới ngưỡng, sửa phần đầu mỗi lượt.
  - Test: dưới ngưỡng thì **không** giảm; sửa phần đầu mỗi lượt thì **đắt hơn** không cache; hai lần cùng tiền tố thì rẻ hơn.
- **Đoán trước:** ca nào "có cache" đắt hơn "không cache"?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ca "có cache" đắt hơn ⇒ đó là một bẫy (ghi mà không đọc lại, hay dưới ngưỡng tối thiểu): ghi tên bẫy; mọi ca "có cache" rẻ hơn ⇒ chưa gặp bẫy nào trong các ca này, đọc lại ba bẫy ở 5.2.
- **Lưu:** đầu ra thô vào `lab/runs/kw11-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw11/cache | tee runs/kw11-tn3.txt
  GOTOOLCHAIN=local go test -count=1 ./kw11/cache | tee -a runs/kw11-tn3.txt
  ```
- **Vế đỏ:** bỏ điều kiện ngưỡng (`if tienTo < nguong`). Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw11-nguong`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
ca                                                không cache     có cache
tiền tố 3.000, câu hỏi 200, 1 lần                        3200         3950
tiền tố 3.000, câu hỏi 200, 2 lần                        6400         4450
tiền tố 3.000, câu hỏi 200, 10 lần                      32000         8450
tiền tố 900 (dưới ngưỡng), 10 lần                       11000        11000
tiền tố 3.000 nhưng mỗi lượt sửa phần đầu, 10 lần        32000        39500
```

Lúc viết, đột biến "bỏ ngưỡng" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- **1 lần:** chỉ có ghi (1,25×), không có đọc, nên đắt hơn.
- **Từ lần 2:** đọc 0,1× bù lại. 10 lần: rẻ khoảng 3,8 lần (tính bằng 32.000 / 8.450).
- **Dưới ngưỡng:** hai cột **bằng nhau**. Trên hệ thật, anh sẽ **không thấy lỗi nào**, chỉ thấy hoá đơn không giảm. Phải đọc token đọc / ghi cache trong `usage`.
- **Sửa phần đầu mỗi lượt:** mọi lượt đều là lượt ghi, nên đắt hơn không cache khoảng 23 %. Một dòng "Hôm nay là {giờ}" đặt ở đầu prompt hệ thống là đủ gây chuyện này.
</details>

#### Thí nghiệm 4 (subllm): đo token và thời gian thật, prompt ngắn so với prompt dài

- **Mục tiêu:** thấy `usage` và thời gian thật đổi theo độ dài vào.
- **Chi phí:** nền 301 dòng, 30.562 byte (đo 09/11 bằng `go run ./kw02/dongco -n 300 -vitri giua | wc -lc`). Chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật (vòng chạy liền hai ca); Làm 2 lời gọi, Vế đỏ 2: trần **4** lời gọi; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Đoán trước:** ca dài tốn gấp bao nhiêu lần token vào? Thời gian gấp bao nhiêu lần?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ca dài tốn ≥ 5 lần token vào mà thời gian tăng ít hơn ⇒ tiền tăng nhanh hơn thời gian; thời gian tăng bằng hay hơn tỉ lệ token ⇒ prefill là nút thắt ở máy chủ này, ghi số; ca dài tốn < 5 lần ⇒ nền ngắn hơn đoán, ghi số token thật; số cụ thể là SMOKE.
- **Thay đổi:** độ dài prompt (ngắn / thêm 300 dòng nền); câu hỏi giữ nguyên.
- **Cỡ mẫu:** n = 1 mỗi ca, **SMOKE**: thời gian của một lần đo dao động theo tải máy chủ. Muốn nói P95 thì ≥ 20 lần mỗi ca.
- **Lưu:** đầu ra thô vào `lab/runs/kw11-tn4.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** gửi hai lần cùng prompt ngắn: token vào phải bằng nhau. Khác ⇒ đọc sai `usage`.
- **Làm** (không stream, vì stream của subllm không có `usage`):
  ```bash
  for loai in ngan dai; do
    if [ "$loai" = dai ]; then NEN=$(GOTOOLCHAIN=local go run ./kw02/dongco -n 300 -vitri giua); else NEN=""; fi
    t0=$(date +%s.%N)
    jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg nen "$NEN" '{provider:$p, model:$m, messages:[{role:"user", content:($nen + "\n\nMáy đào được đổ tối đa bao nhiêu lít mỗi lần? Trả lời một câu.")}]}' |
    curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- > runs/kw11-$loai.json
    t1=$(date +%s.%N)
    printf '%-5s vào=%s ra=%s giây=%s\n' "$loai" "$(jq .usage.prompt_tokens runs/kw11-$loai.json)" "$(jq .usage.completion_tokens runs/kw11-$loai.json)" "$(LC_NUMERIC=C awk -v a="$t0" -v b="$t1" 'BEGIN{printf "%.2f", b-a}')"
  done | tee runs/kw11-tn4.txt
  # đổi ra tiền: GIA_VAO, GIA_RA = giá trên 1 triệu token vào / ra, anh tự điền từ bảng giá đang dùng (ghi nguồn, ngày vào SO.md)
  for loai in ngan dai; do
    jq -r --arg l "$loai" --argjson gv "${GIA_VAO:?}" --argjson gr "${GIA_RA:?}" '"\($l) tiền=\((.usage.prompt_tokens*$gv + .usage.completion_tokens*$gr)/1000000)"' runs/kw11-$loai.json
  done | tee -a runs/kw11-tn4.txt
  ```
- **Quan sát:** tỉ lệ token vào giữa hai ca; tỉ lệ thời gian; `usage` có trường token cache không.

<details><summary>Giải thích</summary>

- Lúc viết, lệnh chỉ được **chạy khô** bằng `curl` giả. Chạy khô cho thấy hai điều:
  - `usage` đọc ra được;
  - máy dùng locale tiếng Việt in số "0,01" thay vì "0.01", nên lệnh đặt `LC_NUMERIC=C` cho `awk`.
- **Thường thấy:** token vào tăng gấp nhiều lần, còn thời gian tăng **ít hơn** tỉ lệ đó (prefill song song). Câu trả lời ngắn nên decode gần như không đổi. Nếu thời gian ca dài **gấp** tỉ lệ token, thì có thể máy chủ đang tải nặng: chạy lại vài lần.
- Câu hỏi này **không cần** 300 dòng ghi chú kho. Ca dài là tiền và thời gian **trả cho thứ không dùng**. Đó là keyword 02 (ít mà đúng) nhìn bằng tiền.
- Nếu `usage` không có trường token cache thì ghi `UNKNOWN`: chưa đo được cache qua cổng này.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã, **chưa** chạy test.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| đếm tiền mỗi lượt (5.2.7) | `countUsage`: số lời gọi, token vào / ra, token đọc / ghi cache; đếm cả lời gọi lỗi; chỉ model viết câu và lớp viết lại (`cmd/eais/app.go:648-655`); nhúng, xếp lại (`cmd/eais/app.go:200-210`) không được đếm | `cmd/eais/app.go:562-572` (`:566`); nơi gọi `:555-557`, `:613-615` |
| không gọi model (5.2.4) | S8 đường số liệu dựng câu bằng mẫu, không gọi model | `core/pipeline/ask.go:647` |
| vai model mặc định tắt (5.2.4) | viết lại câu hỏi chỉ khi pack **và** biến môi trường cùng bật; có cảnh báo dữ liệu gửi ra dịch vụ ngoài | `app.go:136-145` (`:144`) |
| sinh câu bằng model mặc định tắt (5.2.4) | S8 dùng model chỉ khi pack bật `answer_model` **và** biến môi trường đặt; thiếu thì trích nguyên văn, 0 lời gọi | `app.go:133`, `:148-158` |
| luật trước (5.2.4) | S4 luật nhận ra ý định số liệu thì không dò, không gọi model; ý định tri thức có lượt trước thì lớp viết lại vẫn được gọi | `ask.go:144-170` (keyword 06); `core/pipeline/hoi_thoai.go:74-77`, `:85-87` |

**EAIS chưa có** (`DOC_CLAIM`): ngân sách, hạn mức chi phí; cột tiền / câu đúng trong báo cáo A/B.

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a) Hỏi số liệu** | 0 lời gọi model: đường rẻ nhất, nhanh nhất |
| **(b) Hỏi tri thức** | 0 hoặc 1 lời gọi mỗi ý; nhúng, rerank (nếu bật) là tiền thêm |
| **L9 VẬN HÀNH** | đếm tiền, trần, lỗi bên thứ ba, độ trễ |
| **L8 CHỨNG MINH** | báo cáo A/B phải có cột tiền / câu đúng |

### 5.7 Mindset

- 🎬 QIT (`qit/15:29`, `:141-144`): tử huyệt **compute**; suy luận phân tán là sản phẩm thất bại; tập trung giải tốt hơn.
- 🎬 QIT (`qit/15:117-124`): hãng lớn có tiền khi người dùng **đốt token** (looping, token maxing); lối của QIT là model nhỏ tại máy viết SQL, "chỉ tốn vài token".
- 📝 Người ghi learning-with (`qit/15:126`): đơn vị đo là **chi phí trên mỗi câu trả lời đã kiểm đúng**, không phải số token đã đốt.
- 💡 Tệp hiểu 3 (M5, M6, M8):
  - model nhỏ, một việc, cache, hơn là ném hết vào model lớn;
  - **nghi ngờ động cơ đốt token**;
  - phân tán chỉ khi nút thắt đo được.
- **Luật của anh** (`~/.claude/CLAUDE.md`):
  - "Prompt đứng yên = tiền": phần không đổi lên đầu (TN3 là cơ chế);
  - "Đo sản lượng, không đo hoạt động": token và thời gian là hoạt động; câu đúng đã kiểm là sản lượng.
- **EAIS** P2: lõi tất định quanh phần xác suất. Ngoài chuyện đúng, đó còn là đòn bẩy **rẻ nhất**: bước nào code làm được thì 0 đồng.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q1** ("tốt" = phù hợp + chi phí; có khi chẳng cần AI) |
| chuỗi Goal-first | **Solution & Trade-offs** (tiền / câu đúng quyết phương án) → **Continuous Learning** (log mọi lời gọi để chọn model sau) |
| 5 năng lực | **Engineering Mindset** (trade-off, rủi ro) |
| Known / Unknown | "cache dưới ngưỡng không báo lỗi" và "sửa đầu prompt đắt hơn không cache" từ *unknown unknowns* sang *known* |

### 5.8 Tự kiểm

**Câu 1.** Hệ A đúng 90 % với 100 đồng/câu; hệ B đúng 88 % với 5 đồng/câu; câu sai bị chặn và người xử lý mất 200 đồng/câu. Tính đồng / câu đúng của mỗi hệ. Nếu một câu sai lọt tới khách mất 50.000 đồng thì sao?

<details><summary>Đáp án</summary>

Trên 1.000 câu (tính bằng công thức ở 5.2.1):
- A: (100.000 + 100 × 200) / 900 = 120.000 / 900 ≈ **133,3**;
- B: (5.000 + 120 × 200) / 880 = 29.000 / 880 ≈ **33,0**.

B thắng xa khi câu sai bị **chặn** và rẻ để xử lý.

Nếu câu sai **lọt**, mất 50.000 đồng một câu, thì phải biết **tỉ lệ lọt** của mỗi hệ (keyword 08). Chênh 2 điểm phần trăm câu sai × 50.000 đồng có thể lớn hơn mọi khoản tiết kiệm. Không có số đo lọt thì **chưa đủ dữ liệu** để chọn.
</details>

**Câu 2.** Khách than "bot trả lời chậm, 15 giây". Kể thứ tự anh kiểm, và đòn bẩy cho từng nguyên nhân.

<details><summary>Đáp án</summary>

1. **Token ra** có dài không? Decode từng token: bắt trả lời gọn, dựng câu bằng mẫu, model có decode nhanh.
2. **Token vào** có phình không (lịch sử, quá nhiều đoạn)? Prefill: cắt ngữ cảnh, ít mà đúng.
3. **Thử lại** có xảy ra không (429, 5xx)? Xem vết; trần tổng.
4. **Hàng đợi / tải** máy chủ: đo P95 qua nhiều lượt, không nhìn một lượt.
5. **Các bước khác**: nhúng, rerank, truy vấn database. Đo từng khâu (vết S0–S10 có thời gian từng bước).

Stream chỉ làm chữ đầu tới sớm, không giảm 15 giây tổng.
</details>

**Câu 3.** Prompt hệ thống của anh dài 800 token, mở đầu bằng "Hôm nay là {ngày giờ hiện tại}". Kể hai lý do cache không tiết kiệm được gì, và cách sửa.

<details><summary>Đáp án</summary>

1. **Dưới ngưỡng** độ dài tối thiểu (tuỳ model, 512–4.096 token), nên có thể không được cache, mà không báo lỗi.
2. **Phần đầu đổi mỗi lượt** (ngày giờ), nên tiền tố không bao giờ khớp. Nếu có cache thì mỗi lượt đều là lượt **ghi** (1,25×): đắt hơn không cache (TN3).

Sửa: đưa phần **cố định** (chỉ dẫn, mô tả tool, tài liệu cố định) lên đầu, đủ dài; đưa ngày giờ và câu hỏi xuống **cuối**. Rồi **đo** token đọc cache trong `usage` để biết đã có tác dụng.
</details>

**Câu 4.** Kể 3 chỗ EAIS bỏ hẳn lời gọi model, và điều kiện để bật lời gọi model ở S8.

<details><summary>Đáp án</summary>

- Đường số liệu: S8 dựng câu bằng **mẫu** (`ask.go:647`); cả luồng (a) 0 lời gọi model.
- S4: luật nhận ra ý định **số liệu** thì không dò, không gọi model (keyword 06). Không đúng với ý định tri thức có lượt trước: lớp viết lại vẫn được gọi (`core/pipeline/hoi_thoai.go:74-77`, `:85-87`).
- Lớp viết lại câu hỏi tắt khi pack không bật đường tri thức, dù biến môi trường có đặt (`app.go:136-137`).

S8 gọi model chỉ khi pack bật `answer_model` **và** biến môi trường của vai đó được đặt. Thiếu một bên thì trích nguyên văn, 0 lời gọi (`app.go:133`, `:148-158`).
</details>

**Câu 5.** Đề xuất: "mua một máy GPU để chạy model tại chỗ, hết tiền token". Kể những số anh cần trước khi quyết.

<details><summary>Đáp án</summary>

- Tiền model hiện tại mỗi tháng (từ `countUsage`, cộng phần nhúng và xếp lại lấy từ hoá đơn của bên nhúng, vì EAIS không đếm hai phần này), và xu hướng tăng.
- Giá máy, điện, người vận hành; thời gian khấu hao.
- **Độ đúng** của model chạy tại máy trên **cùng bộ câu** (câu sai cũng là tiền, 5.2.1).
- Tốc độ decode đo thật (độ trễ trước khách).
- Dung lượng tải, bộ nhớ GPU cần.
- Lợi ích phi tiền: dữ liệu không rời máy (keyword 07).

Điểm hoà vốn = khi (tiền máy + vận hành + câu sai thêm) < tiền token tiết kiệm. Chưa có các số đó thì chưa quyết. Và đây là cổng đóng của lò (`README.md` mục 5).
</details>

**Câu 6.** Thiết kế trần chi phí cho một tính năng mới gọi model ở mỗi câu hỏi. Kể 4 trần, và hệ làm gì khi vượt.

<details><summary>Đáp án</summary>

1. **Số lời gọi mỗi lượt** (vd tối đa 2): vượt thì dừng, trả "chưa trả lời được", ghi vết.
2. **Token mỗi lượt** (`max_tokens`, ngân sách cửa sổ): cắt ngữ cảnh theo ưu tiên.
3. **Tiền mỗi ngày mỗi tenant:** vượt thì chuyển đường rẻ hơn (luật, trích nguyên văn) và báo động.
4. **Thời gian tổng mỗi lượt:** vượt thì dừng, trả lỗi có kiểu.

Đếm **cả lời gọi lỗi**. Báo cáo A/B của tính năng phải có cột tiền / câu đúng trước khi bật cho khách.
</details>

### 5.9 Đọc thêm

- **Đã mở** (qua tệp hiểu 3 §12.7): tài liệu prompt caching của Anthropic (05/11/2026).
- **Chỉ qua tóm tắt** (`[TÓM]`, tệp hiểu 3 §12.4, §12.7): RouteLLM (arXiv 2406.18665), "Small Language Models are the Future of Agentic AI" (arXiv 2506.02153), Snell và cộng sự (arXiv 2408.03314), DistServe (OSDI 2024).
- **Trong lò:**
  - `learning-with/quan-it/docs/15-diem-yeu-chet-nguoi-cua-llm.md` @`873e975` §5, §7;
  - tệp hiểu 3 §5.10, §12.4, §12.7;
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` mục 4.4, 6.2;
  - `lab/04-ROADMAP-LAB.md` bài L5.3.
- **Trong EAIS:** `cmd/eais/app.go` (`countUsage`, bật vai model).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| tiền và thời gian thật của model anh dùng | `UNKNOWN` (thí nghiệm 4 là SMOKE, mới chạy khô) | chạy thí nghiệm 4 ≥ 20 lần mỗi ca, báo P95 |
| cache có xảy ra qua subllm không | `UNKNOWN` | đọc trường cache trong `usage` khi gọi hai lần cùng tiền tố dài |
| `countUsage` đếm đúng như mô tả | `TEST_VERIFIED` cho đường bộ nhớ (`cmd/eais/server_test.go:153-163` chạy 09/11: `ok`, 5.2.7); đường PG chưa chạy | chạy `TestServer/pg` khi có Postgres dùng một lần |
| EAIS chưa có ngân sách / hạn mức | `DOC_CLAIM` (tệp hiểu EAIS §6) | grep cấu hình ngân sách trong mã |
| số của RouteLLM, NVIDIA, Snell, DistServe | `DOC_CLAIM` qua tóm tắt | mở bài gốc |
| hai chương trình có test (`tiencau`, `cache`) | `TEST_VERIFIED` cho các luật có đột biến đỏ trong `lab/cong/dotbien`; các luật soát vòng 4 tìm ra (đột biến sống) đã có test và dòng bảng ngày 09/11 (xem cuối mục này); luật chưa có dòng trong bảng vẫn là `UNKNOWN` | người soát tự nghĩ đột biến mới; luật nào còn sống thì thêm test và dòng `dotbien.tsv` |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw11`: `TestDuongLuatKhongTonTienModel` (`dotbien:kw11-duong-luat`, `dotbien:kw11-dung-luat`), `TestCongDungTungLuot` (`dotbien:kw11-doc-doi`).
- 5.2.2 ghi phép tính 0,3 + 1 + 2,42 = 3,72 s; TN4 chạy khô trước.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- AC3 và bài học 4 ở 5.2.3 nói semantic cache trúng nhầm phủ định, năm, tenant.

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- câu đếm tiền sửa theo mã: chỉ model viết câu và lớp viết lại được đếm; nhúng, xếp lại không (`cmd/eais/app.go:200-210`, `:648-655`).
- `qit/15:141-151` dẫn đúng chỗ; câu 4 dẫn mã `hoi_thoai.go:74-77`, `:85-87`; hàng "luật trước" trỏ 5.2.4.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- số lời gọi trong vết đếm cả bản trích nguyên văn (`cmd/eais/app.go:133`, `:556-557`; test `cmd/eais/server_test.go:153-163` chạy 09/11: `ok`); kết quả `git grep` ghi đủ dòng.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: tiền người gồm cả câu sai của đường luật chưa có test → `TestTienNguoiGomCauSaiCuaLuat` (phương án C tính tay: 874 câu đúng, 25.200 đồng tiền người; `dotbien:kw11-tien-nguoi-luat`).
- nhỏ: trỏ mã thay chú thích: `ask.go:647`, `app.go:133`, `:148-158`.
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): tiền tố đúng 1.024 token được cache, 1.023 thì không; lượt đầu là lượt ghi; đúng một câu đúng vẫn tính được (`dotbien:kw11-nguong-bien`, `dotbien:kw11-luot-dau-ghi`, `dotbien:kw11-mot-cau-dung`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: ĐẠT):
- ngoài bảng, không sửa: lượt cuối thành lượt đọc dù có sửa đầu, và cột "không cache" chỉ cộng phần đổi một lần, vẫn qua test (đổi số của TN3; không thuộc bảng).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: ĐẠT):
- nhỏ: hàng `countUsage` ở 5.10 nâng lên `TEST_VERIFIED` cho đường bộ nhớ, khớp 5.2.7.

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 11 của `README.md`; thêm AC6 (ngân sách, trần) vào phiếu | — |
| 06/11/2026 | thí nghiệm 4: thêm `LC_NUMERIC=C` cho `awk`, vì chạy khô in "0,01" theo locale tiếng Việt | người viết, lúc chạy khô |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): phương án C dùng tỉ lệ đúng 0,80 cho model nhỏ (B dùng 0,70 cho cùng model), không ghi ở đâu → C dùng 0,70; chạy lại: C 874 câu đúng, 31,1 đồng/câu đúng (bản cũ 914, 21,0); D/C ≈ 1,66 (bản cũ ghi 2,5); ghi đủ tham số để tính lại bằng tay | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1: ca 429 tính lần bị từ chối bằng trọn một lượt gọi → ghi rõ 5,82 s là cận trên, 429 thường trả trước khi model xử lý (`THEORY`) | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: lớp viết lại vẫn được gọi với ý định tri thức có lượt trước (`hoi_thoai.go:64-66`); TN4 có bảng tiền từ `usage` (giá do người học điền), trần 4. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: nhãn 📝 cho `qit/15:126`; câu lặp ở Cỡ mẫu; cổng TN4 thêm kết cục. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5: **ĐẠT** (3/17 cả lò, ngưỡng trượt ⇒ khuôn B) | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | soát độc lập vòng 10: ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: ĐẠT | người soát vòng 11 |
