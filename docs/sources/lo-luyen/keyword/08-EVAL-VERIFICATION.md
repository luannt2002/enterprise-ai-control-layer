# 08. Eval / Verification: chấm bằng code, chấm kết cục, chạy nhiều lần, và người chấm cũng phải bị kiểm

> **Đọc trước:** `03-HALLUCINATION.md` (5.2.7 đo tỉ lệ bịa), `04-API-MESSAGES.md` (5.2.9 p^k), `05-TOOL-CALLING.md` (C7 đọc lại), `06-ROUTER-JEV.md` (5.2.7 bộ câu mù, cổng khai trước).
> **Mục tương ứng trong roadmap:** 5.1–5.6.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 **ĐẠT**; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8).

---

## 1. User story

> **Là** người phải ký "bot đủ tốt để giao khách" và "bản sửa này tốt hơn bản cũ",
> **tôi muốn** một thước đo không tự lừa mình: bộ câu đúng cách, chấm đúng thứ, chạy đủ lần, người chấm thật sự độc lập,
> **để** mỗi quyết định bật, tắt, gộp đều dựa trên **lệnh chạy lại được**, không dựa trên lời khai của người làm hay của AI.

**Kịch bản hỏng thật** (video QIT "tử huyệt LLM", tệp hiểu 3 §2):
- Hỏi agent "deploy qua CI/CD hay tự vào máy chủ deploy?". Agent khẳng định qua CI/CD, và **đưa cả bằng chứng**: lần chạy CI vừa xong.
- Kiểm lại thì lần chạy đó **của người khác**. Agent thừa nhận: chỉ xem lần chạy mới nhất, thấy gần giờ nên tưởng là của mình.

Và trong chính phiên làm việc của lò (tệp hiểu 3 §14.5), đếm 76 lượt soát:
- **14 lượt** người chấm có quyền ghi tệp;
- **9 lượt** gửi kèm lý lẽ của người làm cho người chấm;
- **0 lượt** người chấm khác họ model với người làm.

Sau keyword này anh nói được mỗi điều trên hỏng ở đâu, và đo đúng thì đo thế nào.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 03 (đo tỉ lệ bịa), 04 (p^k), 05 (C7 đọc lại), 06 (bộ câu mù, cổng khai trước) | AC của bốn tệp đó đã tích trong `lab/SO.md` |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw08/... ./kw03/...` |
| subllm sống (cho thí nghiệm 4) | `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | một tính năng cần đo | dựng bộ đo | bộ câu soạn **trước**, có **ca âm**, băm trước, chấm **bằng code** khi làm được; kết luận ĐẠT / TRƯỢT / **CHƯA ĐỦ DỮ LIỆU**; SKIP không bao giờ là xanh; so hai bản **theo tên** từng câu | 5.2.1, 5.2.2, 5.2.5, TN3, câu 1 |
| AC2 | agent báo "đã xong" | chấm | chấm **kết cục** đọc lại từ hệ thống, không chấm lời khai; kể đúng hai ca của video QIT và chỗ hỏng của mỗi ca | 5.2.6, TN2, câu 2 |
| AC3 | một hệ đúng 75 % mỗi lần | được hỏi "đúng 3 lần liền là bao nhiêu" | tính 0,75³ ≈ 0,42; phân biệt pass@k với pass^k; nói vì sao bot trực tiếp với khách phải dùng pass^k | 5.2.4, TN1, câu 3 |
| AC4 | một lượt soát bằng LLM | thiết kế | người chấm ≠ người làm; LLM ưu ái bài của chính nó (arXiv 2404.13076), nặng nhất **đúng ở ca nó làm sai**; nên: mù tác giả, không kèm lý lẽ, không có quyền ghi, ưu tiên bộ chấm bằng code | 5.2.3, 5.2.8, TN4, câu 4 |
| AC5 | một khẳng định "đã deploy", "đã kiểm" | đòi bằng chứng | bằng chứng ràng **đúng đối tượng bằng ID**, không theo "gần giờ"; kết luận 4 trạng thái VERIFIED / UNVERIFIED / CONTRADICTED / INCONCLUSIVE | 5.2.7, TN2, câu 5 |
| AC6 | một test hay bộ chấm vừa viết | được hỏi "nó đo được gì" | phá thử bằng **đột biến**: thước phải đỏ; thước chưa từng đỏ thì chưa phải thước | 5.2.9, TN2, TN3, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–3; `go test ./kw08/...` xanh; đã thử đột biến cho từng bộ chấm và thấy đỏ.
- [ ] Thí nghiệm 4: chạy và ghi nhãn **SMOKE**; so kết quả của model chấm với bộ chấm bằng code.
- [ ] Đã trả lời 7 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Bài lab L7.2 (`lab/04-ROADMAP-LAB.md`) ĐẠT. Bài L0.2 (thước đo `kiem`) đã ĐẠT ở chặng 1.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

---

## 5. Description (Request & Spec)

**Request:** hiểu cách đo một hệ có model tới mức dùng được để **quyết**: bật hay không, gộp hay không, giao khách hay chưa.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 5.1–5.6 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:342-365`): 5.2.1–5.2.9.
  - eval là gì; bộ câu; ba loại người chấm;
  - chạy k lần (pass@k, pass^k);
  - so hai hệ theo từng câu;
  - chấm kết cục (agent verification);
  - bằng chứng ràng ID (evidence-based workflow);
  - người chấm ≠ người làm và thiên vị tự chấm;
  - phá thử thước đo.
- **Không gồm:**
  - bảng xếp hạng benchmark công khai;
  - thống kê sâu (chỉ dùng tới mức đọc được kết quả McNemar của EAIS);
  - đo riêng chất lượng truy hồi (keyword 10).

### 5.1 Diagram (workflow)

**Một câu:** một lần đo đáng tin đi qua sáu bước. Bộ câu đóng băng **trước**. Chạy **k** lần. **Code** chấm **kết cục**. So **theo tên** với bản nền. Người chấm **độc lập** và **mù**. Chính thước đo **đã bị phá thử**.

```text
 ┌─ 1. BỘ CÂU ────────────┐  soạn trước, có ca âm, băm trước, soạn mù; bộ giữ riêng dùng MỘT lần
 └──────────┬─────────────┘
            ▼
 ┌─ 2. CHẠY k LẦN ────────┐  mỗi lần môi trường sạch · ghi vết từng lần · thiếu môi trường ⇒ INCONCLUSIVE
 └──────────┬─────────────┘
            ▼
 ┌─ 3. CHẤM ──────────────┐  code (ưu tiên) · model (có lối "Unknown", hiệu chuẩn) · người (chuẩn vàng)
 │  chấm KẾT CỤC          │  đọc lại database / hộp thư / digest đang chạy, KHÔNG đọc lời agent kể
 └──────────┬─────────────┘
            ▼
 ┌─ 4. SO THEO TÊN ───────┐  từng câu với bản nền: chỉ A đúng / chỉ B đúng · SKIP ≠ xanh · mất test = đỏ
 └──────────┬─────────────┘
            ▼
 ┌─ 5. NGƯỜI CHẤM ĐỘC LẬP ┐  phiên riêng · chỉ đọc · không thấy tác giả, không thấy lý lẽ người làm
 └──────────┬─────────────┘
            ▼
 ┌─ 6. PHÁ THỬ THƯỚC ─────┐  cài lỗi biết trước ⇒ thước phải ĐỎ; chưa từng đỏ = chưa phải thước
 └──────────┬─────────────┘
            ▼
   ĐẠT / TRƯỢT / CHƯA ĐỦ DỮ LIỆU   + lệnh chạy lại được
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Eval là gì: unit test cho một hệ có model

**Cơ chế.** 🎙 LT: *"an eval is essentially like a unit test for an agent"* (`lt/06:11`). Khác một unit test thường ở hai chỗ:
- đầu ra **dao động** (keyword 01), nên phải chạy **nhiều lần**;
- "đúng" thường không so được bằng `==`, nên cần **người chấm** (grader) cho từng khía cạnh.

**Từ vựng** (Anthropic, "Demystifying evals for AI agents", 09/01/2026; trang gốc mở ngày 05/11, ghi ở tệp hiểu 3 §12.2):

| Từ | Nghĩa |
|---|---|
| **task** | một bài: đầu vào + tiêu chí đạt |
| **trial** | một lần chạy bài đó; vì đầu ra dao động nên mỗi bài nhiều trial |
| **grader** | logic chấm **một** khía cạnh |
| **transcript** | toàn bộ vết của một trial |
| **outcome** | **trạng thái cuối của môi trường**. Ví dụ: có bản ghi đặt chỗ trong database không, chứ không phải agent **nói** đã đặt |

**Ba kết luận, không phải hai:** ĐẠT · TRƯỢT · **CHƯA ĐỦ DỮ LIỆU** (INCONCLUSIVE).
- Chạy **0** test thì không bao giờ là "xanh".
- Test bị **SKIP** không phải là "xanh", trừ khi được cho phép **đích danh** kèm lý do.
  - EAIS ép điều này ở CI: bước "Không test nào bị SKIP hay FAIL" (`.github/workflows/ci.yml:89-90` @`f24c0e9`) đỏ khi có test SKIP **ngoài** danh sách cho phép `scripts/cong/skip-cho-phep.txt`. Danh sách này @`f24c0e9` có 4 test, mỗi dòng một lý do: ba test đo cần bên thứ ba hay tệp cấu hình riêng, và `TestS4CS02NoN8LaDongVeDieuKien` (nợ đã khoá có mã ADR). Vậy CI xanh khi tập test SKIP **trùng đúng** danh sách: SKIP ngoài danh sách thì đỏ, và mục trong danh sách mà không còn SKIP (mục thừa) cũng đỏ (`scripts/kiem-skip-test.py:106-107`, `:120`). SKIP được phép là quyết định của người, ghi thành dòng, không phải lỗ âm thầm.
  - Cổng đó **đã từng chặn thật**, theo ghi chú trong chính tệp CI: một lượt trên `main` đỏ ở đúng bước này (`ci.yml:4`, là **comment**, mức `DOC_CLAIM`; muốn nâng mức thì mở lịch sử chạy CI). Một cổng chưa từng chặn lần nào thì chưa chứng minh được nó là cổng.

#### 5.2.2 Bộ câu: thứ quyết định thước đo có đo được gì

**Năm luật:**
1. **Soạn trước khi chạy**, có **đáp án** và cách chấm viết trước. Soạn sau khi thấy kết quả là tự chọn câu cho đẹp.
2. **Có ca âm:** câu mà đáp án đúng là "không có", "không được trả lời", "hỏi lại". Bộ không có ca âm thì không đo được "biết im" (keyword 03, 5.2.6).
3. **Soạn mù:** người soạn không xem mã luật hay prompt. Biết luật thì sẽ vô tình soạn câu luật bắt được.
4. **Băm trước:** ghi mã băm của bộ câu vào sổ trước khi chạy, để không ai sửa câu sau khi thấy kết quả.
5. **Bộ giữ riêng chỉ dùng một lần.** Đã đọc kết quả là nó thành bộ phát triển. Ví dụ ở keyword 06, TN3 (91,3 % trên bộ phát triển, 84,6 % trên bộ giữ riêng) cho thấy hai bộ cho số khác nhau, tức vì sao phải giữ riêng; nó không đo việc "đọc rồi thì hỏng".

**Lấy câu từ đâu** (Anthropic, tệp hiểu 3 §12.2):
- bắt đầu bằng **20–50 bài từ lỗi thật**: lỗi đã gặp, câu khách hỏi mà bot trượt;
- kiểm cả chỗ hành vi **phải** xảy ra lẫn chỗ **không được** xảy ra;
- bài tốt là bài hai người chấm độc lập ra **cùng** kết luận, và có lời giải mẫu chứng minh làm được;
- nhiều trial đều ra 0 % thì **nghi bài hoặc bộ chấm hỏng trước**, rồi mới đổ cho hệ.

**Hai loại bộ câu:**
- **năng lực** (capability): bắt đầu ở tỉ lệ thấp, là "dốc để leo";
- **hồi quy** (regression): phải gần 100 %.

Bài nào đạt bền thì "tốt nghiệp" sang bộ hồi quy.

**Thang dữ liệu đo của EAIS** (`docs/03-proof-harness.md:60-64` @`f24c0e9`; `DOC_CLAIM`: thang ghi trong tài liệu, không phải mã):

| Mức | Dữ liệu | Chứng minh được |
|---|---|---|
| D0 | ca viết tay | logic cơ bản |
| D1 | ca bẩn: `4k`, `4.000 L`, `4,000L`, thiếu đơn vị, trùng, xung đột | ca biên |
| D2 | dữ liệu sinh có seed rồi bơm lỗi | độ rộng |
| D3 | dữ liệu có hình dạng như thật | độ giống thật |
| D4 | dữ liệu thật đã ẩn danh hoặc phát lại (khi được phép) | tin cậy production |

Cảnh báo của chính tài liệu đó (`docs/03-proof-harness.md:68`): dữ liệu **tự sinh** được viết theo giả định của chính kiến trúc, nên kiến trúc "dĩ nhiên" qua. D2 đẹp chưa nói gì về D4.

#### 5.2.3 Ba loại người chấm, và khi nào dùng loại nào

| Người chấm | Được | Mất | Dùng khi |
|---|---|---|---|
| **code** (so số, so trạng thái, regex, test) | nhanh, rẻ, **tất định**, tái lập | cứng với biến thể hợp lệ | **mọi chỗ làm được**: số có trong bằng chứng, bản ghi có trong database, digest khớp |
| **model** (LLM-as-judge) | linh hoạt, đọc được ý | không tất định, đắt, **thiên vị** (5.2.8), phải hiệu chuẩn với người | khía cạnh code không kiểm được: giọng văn, đủ ý |
| **người** | chuẩn vàng | chậm, đắt | hiệu chuẩn hai loại trên; ca tranh chấp |

**Luật của EAIS** (`CLAUDE.md` §23): *"Không dùng LLM-as-judge làm bằng chứng duy nhất nếu deterministic evaluation khả thi."*

**Nếu phải dùng model chấm** (Anthropic, tệp hiểu 3 §12.2):
- cho nó lối **"Unknown"**, để nó không phải bịa một phán quyết;
- **mỗi chiều một người chấm riêng**, rubric có cấu trúc;
- bắt **lập luận trước khi phán**;
- hiệu chuẩn với người trên một mẫu, và đo lại khi đổi model.

#### 5.2.4 Chạy k lần: pass@k và pass^k

**Cơ chế.** Mỗi trial đúng với xác suất p (giả sử độc lập):

| | Nghĩa | Công thức | Tăng hay giảm theo k |
|---|---|---|---|
| **pass@k** | ít nhất **1** trong k lần đạt | 1 − (1 − p)^k | tăng |
| **pass^k** | **cả** k lần đều đạt | p^k | giảm |

Ví dụ: p = 0,75 thì pass^3 = 0,75³ ≈ 0,42 (tính bằng công thức).

**Dùng cái nào:**
- **pass@k** khi chỉ cần **một** lời giải đúng và có cách nhận ra nó. Ví dụ sinh mã có test: chạy 5 lần, lấy bản qua test.
- **pass^k** khi **mỗi lần** đều tới tay người dùng. Bot trả lời khách là loại này: khách không thấy "lần tốt nhất", khách thấy **lần này**.

**Trung bình một lần chạy che mất độ thiếu ổn định.**
- Thí nghiệm 1: chạy một lần thấy 18/20 bài đạt. Nhưng chạy 5 lần mà bài nào cũng đạt cả 5 thì chỉ còn **11/20**.
- τ-bench (Sierra, arXiv 2406.12045; tệp hiểu 3 §12.2, `[TÓM]`, chưa mở bài gốc): một model gọi hàm đạt pass^1 khoảng 61 % ở miền bán lẻ, nhưng pass^8 rơi còn khoảng 25 %.

**Hệ quả cho EAIS:** các lượt A/B của tenant đầu tiên chạy **mỗi câu một lần** (tệp hiểu 3 §12.2), nên chưa đo được độ dao động của S8. Đề xuất ở đó: mỗi câu 3 trial, báo cả pass^1 và pass^3.

#### 5.2.5 So hai hệ: theo từng câu, theo tên

**Đếm tổng che mất thứ đã đổi.** Thí nghiệm 3:
- bản nền và bản mới **đều 4 test xanh**: đếm số thì "không giảm";
- đối chiếu theo tên thì thấy `TestRLSChanTenantKhac` **biến mất**, `TestGhiMotLan` bị **SKIP**, và hai test mới bù vào số đếm.

Một bản sửa lặng lẽ xoá đúng test chặn rò tenant sẽ **qua** một cổng đếm số.

**So hai hệ trên cùng bộ câu, theo từng câu.** Bốn ô:

| | B đúng | B sai |
|---|---|---|
| **A đúng** | cả hai | **chỉ A** |
| **A sai** | **chỉ B** | cả hai sai |

Chỉ hai ô **lệch** (chỉ A, chỉ B) mang thông tin để so. "A 24/30, B 25/30" có thể là 1 câu lệch, có thể là 11 câu lệch theo hai chiều. Hai trường hợp đó nói hai chuyện rất khác nhau.

**EAIS đo theo cách này** (`evals/g7.go:43-45` @`f24c0e9`): kiểm định **McNemar một phía trên từng ca**, chỉ kết luận có ý nghĩa thống kê khi số cặp lệch **≥ 10**, mức ý nghĩa 0,01. Dưới 10 cặp lệch thì EAIS **không chặn**: luật McNemar được tính là đạt, kèm lý do "không đủ điều kiện … không tuyên bố ý nghĩa thống kê" (`evals/g7.go:238-241`). Test có sẵn của EAIS giữ đúng điều đó (`go test -run TestCompareG7McNemar ./evals`: PASS, chạy 09/11). Đây là một lựa chọn thiết kế khác với khuyên của tệp này: lò khuyên ghi kết luận là **CHƯA ĐỦ DỮ LIỆU**; EAIS ghi giới hạn vào lý do mà vẫn cho qua luật đó.

**Luật của anh** (`~/.claude/CLAUDE.md`):
- "đối chiếu theo TÊN, không đếm số" (đếm vẫn xanh nếu ai lặng lẽ xoá một test);
- mọi A/B có **nhánh nền đơn giản nhất** chạy trên **cùng** câu.

#### 5.2.6 Chấm kết cục: agent verification

**Cơ chế.** Lời agent nói "đã xong" là **chữ do model sinh** (keyword 01). Nó có thể đúng, có thể sai, và giọng văn không cho biết bên nào (keyword 03, 5.2.4). Thứ duy nhất **không** do model sinh là **trạng thái của hệ thống** sau khi agent làm.

**Chấm kết cục** = đọc lại trạng thái đó bằng code:
- tạo phiếu → **đếm dòng** trong database;
- gửi thông báo → **đếm thư** trong hộp thư, và so với **số người nhận**;
- deploy → so **digest** đang chạy với digest CI build.

**Hai ca của video QIT, dựng lại ở thí nghiệm 2:**

| Ca | Agent nói | Chấm lời khai | Chấm kết cục |
|---|---|---|---|
| gửi thông báo | "đã gửi thông báo" | ĐẠT | **TRƯỢT**: danh sách người nhận **rỗng**, hộp thư 0 |
| deploy qua CI | "qua CI, đây là lần chạy thành công" | VERIFIED (theo gần giờ) | **UNVERIFIED**: lần CI của chính commit đó **hỏng**; lần thành công là của người khác |

🎙 LT: *"when you don't have a verification skill, YOU are the verifier, right? You're the bottleneck"* (`lt/02:18`). Không có cách để **máy** kiểm kết cục thì **người** phải kiểm, và người thành nút thắt.

**EAIS:** chuỗi lệnh ghi có bước **C7 verify luôn chạy**: "DONE chỉ khi đọc lại thấy đúng phiếu" (`execution/commands/pipeline.go:905-964`, xem keyword 05).

**Chấm kết cục, đừng ép thứ tự gọi tool** (Anthropic, tệp hiểu 3 §12.2): agent hay tìm ra đường hợp lệ ngoài dự kiến. Bài nhiều phần thì cho điểm từng phần.

#### 5.2.7 Bằng chứng ràng đúng đối tượng bằng ID

**Lỗi trong ca CI/CD là gán nhầm** (misattribution; tệp hiểu 3 §5.7). Bằng chứng về **sự tồn tại** của một lần chạy thành công bị dùng để trả lời câu hỏi về **liên kết**: "bản đang chạy có phải do lần chạy đó build không?".

**Chuỗi tối thiểu:**

```text
commit SHA → lần chạy CI (run ID) → artifact digest → bản ghi deploy → digest đang chạy
```

Mỗi mũi tên là một **ID khớp ID**. **Cấm nối mũi tên chỉ vì thời gian gần nhau.**

**Bốn trạng thái kết luận** (thí nghiệm 2 có đủ bảng chân trị):

| Trạng thái | Khi nào |
|---|---|
| `VERIFIED` | có đường ID khớp từ commit tới digest đang chạy |
| `UNVERIFIED` | không có đường tin được (lần chạy của commit đó hỏng, hoặc không có) |
| `CONTRADICTED` | có lần chạy đúng commit, nhưng digest **khác** digest đang chạy |
| `INCONCLUSIVE` | thiếu dữ liệu để kiểm (không biết commit, không đọc được digest) |

**Áp cho câu trả lời có trích dẫn:**
- "có trích dẫn" ≠ "trích dẫn đỡ được câu";
- ALCE (Princeton, arXiv 2305.14627; tệp hiểu 3 §12.6, `[TÓM]`): trên ELI5, model tốt nhất vẫn thiếu hỗ trợ trích dẫn đầy đủ khoảng một nửa số lần.

Ở route số liệu, S9 của EAIS ràng **từng con số** vào bằng chứng nó trỏ tới (`BindClaims`, `core/pipeline/ask.go:661`). Câu trả lời trích tài liệu (luồng b) thì không: chỉ có `Bound`, `Fidelity` (số có ở **bất kỳ** đoạn nào), `ForbidDimensions` và `ForbidUnitWords` (`ask.go:833-836`), cộng `Subjects` (`ask.go:846`) khi pack khai nhóm đối tượng loại trừ nhau (`exclusive_subjects`); không bộ nào ràng một con số vào đúng đoạn nó dựa. Đó đúng là khe ALCE vừa nêu (keyword 10, 5.2.7).

**Vết là bằng chứng, nên không được sửa** (EAIS @`f24c0e9`):
- vết chỉ có `SELECT` + `INSERT`, không có hàm sửa hay xoá;
- ghi lại cùng khoá mà khác nội dung thì **lỗi**, không ghi đè: "vết là bằng chứng, hai nội dung cho một khoá là có chuyện cần người xem" (luật ở chú thích `platform/pgstore/vet.go:8-12`; mã: `ON CONFLICT … DO NOTHING` ở `platform/pgstore/vet.go:88`, khác nội dung thì trả lỗi ở `platform/pgstore/vet.go:103-105`);
- lượt hỏi **không lưu được vết thì không giao câu trả lời** (`cmd/eais/server.go:259`);
- **phát lại** một quyết định đã ghi thì **tắt lớp viết lại câu hỏi**: lượt nào đã dùng câu viết lại sẽ lệch, và bản so khác biệt **báo ra**, không im lặng (`core/pipeline/ask.go:466-474`). Chú thích ở `ask.go:471` ghi "phát lại không gọi model", nhưng mã chỉ đặt `re.Deps.Rewriter = nil`; `Deps.Model` giữ nguyên, nên ở mức hàm `Replay`, một lượt tri thức khi S8 bật model **vẫn gọi model** (`ask.go:791-792`). Nơi gọi duy nhất ngoài test là bài đo WIN (`tenants/construction/win/winrun/winrun.go:235`), và ở đó model là `models.Extractive{}`, tất định (`winrun.go:189`); `cmd/eais` không gọi `Replay`. Vậy hôm nay phát lại **không** tốn tiền; chỉ khi ai đó gọi `Replay` với model thật thì chú thích mới sai. Mức: `SOURCE_VERIFIED`, đọc mã, chưa chạy.

#### 5.2.8 Người chấm ≠ người làm, và người chấm cũng phải bị kiểm

**Vì sao không tự chấm.** Người làm biết mình định làm gì, nên đọc bài của mình theo **ý định** chứ không theo **cái đã viết ra**. Với LLM còn thêm một lớp nữa, có số đo.

**Thiên vị tự chấm của LLM** (tệp hiểu 3 §14):
1. **Panickssery, Bowman, Feng**, NeurIPS 2024, arXiv 2404.13076 (đã mở bản gốc 05/11):
   - LLM **nhận ra** chữ của chính nó, và **càng nhận ra giỏi thì càng chấm chữ mình cao**;
   - giới hạn chính tác giả nhận: chưa đo chất lượng thật bằng người, nên chưa tách được ưu ái "chính đáng" (bài mình tốt hơn thật) khỏi ưu ái có hại.
2. **Chen và cộng sự**, arXiv 2504.03846 (đã mở bản gốc):
   - phần lớn ưu ái của model mạnh là **chính đáng**;
   - nhưng phần **có hại** dồn vào **đúng những ca model đó làm sai**. Một model lớn, ở bài toán học, chọn bài sai của mình thay vì bài đúng của bên kia **86 %** số ca như vậy.
   - Cho người chấm **nghĩ dài** trước khi phán thì giảm.
3. **Chae và cộng sự**, Findings EMNLP 2026 (đã mở bản gốc):
   - chấm **mù** và kiểm soát chất lượng thì ưu ái **gần như biến mất**;
   - chỉ cần **gắn nhãn** "lựa chọn của chính bạn" là điểm lệch rõ, dù nội dung y hệt.

**Kết luận:** biến nguy hiểm là **thông tin tác giả**, dù nhận ra ngầm qua văn phong hay qua nhãn rõ. Và nó nguy hiểm nhất **đúng lúc cần soát nhất**: ca người làm sai.

**Khuôn soát mù** (tệp hiểu 3 §14.6, `ĐỀ XUẤT`):
- người chấm chỉ nhận **đề + tệp / diff + lệnh tái lập**;
- **không** kèm lý lẽ hay lời khai của người làm; **không** nói ai làm;
- người chấm **chỉ đọc**: cần ghi kết quả thì in ra, người điều phối ghi;
- mỗi tệp chấm ghi **họ model** của người làm và của người chấm;
- **đo sức bắt lỗi của người chấm bằng lỗi cài sẵn**, thay vì đoán nó tốt.

**Đo ngay trên phiên của lò** (tệp hiểu 3 §14.5):
- 14/76 lượt người chấm có quyền ghi; đọc 14 transcript thì mọi lần ghi bằng `Write` / `Edit` đều vào tệp báo cáo của chính lượt đó hay bản sao trong `/tmp`, cộng ghi thêm vào sổ đăng ký holdout; 0 lần vào bộ câu, đáp án chuẩn hay mã; phần lệnh Bash chưa kết luận tuyệt đối (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:923`) (quyền thừa, chưa thấy hành vi sai);
- 9/76 lượt kèm lý lẽ người làm; nhóm này ĐẠT 2/9, nhóm không kèm ĐẠT 24/53 (53 lượt có kết luận; 14 lượt còn lại cũng thuộc nhóm không kèm lý lẽ nhưng không thấy kết luận: 9 + 53 + 14 = 76, `nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:924`). Chưa thấy lý lẽ làm người chấm dễ dãi, nhưng n nhỏ, chỉ là tương quan;
- 0/76 lượt khác họ model.

#### 5.2.9 Phá thử thước đo: thước chưa từng đỏ thì chưa phải thước

**Cơ chế.** Một test xanh có thể vì hệ đúng, **hoặc** vì test không kiểm gì. Chỉ có một cách phân biệt: **cố tình làm sai một chỗ** (đột biến) và xem test có **đỏ** không.

**Làm thế nào:**
- sửa **một** dòng của mã thật theo hướng sai: bỏ một điều kiện, đổi so sánh, trả hằng số;
- chạy test: phải đỏ, và đỏ **đúng lý do**;
- gỡ đột biến **bằng bản sao** (không `git checkout`, để không mất thay đổi khác), chạy lại thấy xanh.

**Lò làm điều này cho mọi bộ chấm nhỏ** (đủ danh sách gói: `cut -f2 lab/cong/dotbien/dotbien.tsv | sort -u`), ví dụ `bigram` (keyword 01), `donggoi` (02), `kiemso` (03), `client` (04), `dexuat` (05), `luat` (06), `tenant`, `acl`, `che` (07), `ketcuc`, `theoten` (08). Mỗi cái đều có một đột biến **được chọn** đã làm test đỏ lúc viết. "Đã phá thử" chỉ đúng theo chiều của đột biến đã chọn: soát độc lập 06/11 chỉ ra test của `tenant`, `acl` không bắt được đột biến "chặn hết" (thiếu vế cho phép); đã thêm vế đó (keyword 07, 5.11).

**Luật của anh** (`~/.claude/CLAUDE.md`): "Cổng: chưa CHẶN được lần nào = chưa phải cổng → cố tình phá thử ≥ 1 lần để chứng minh."


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.3: LLM chấm chỉ chấp nhận khi không có cách chấm tất định và đã đo độ lệch của nó trên ca có đáp án; không dùng làm bằng chứng duy nhất (`CLAUDE.md` §23).
- 5.2.4: pass^k cần cho việc trực tiếp với khách hay dính tiền; việc nội bộ có người duyệt thì một lần chạy có thể đủ.
- 5.2.5: so hai hệ theo câu cần đủ cặp lệch mới kết luận (EAIS đòi ≥ 10 mới tuyên bố ý nghĩa, `evals/g7.go:43-45`; thiếu thì vẫn cho qua luật kèm lý do, `:238-241`).
- 5.2.9: một đột biến chỉ chứng minh test bắt **loại** đó; đột biến "chặn hết" cần vế cho phép (keyword 07).

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Chạy test thử một lần thấy đúng là được." | Một lần thấy đúng, với hệ đúng 2/3 số lần, xảy ra 67 % số lần. Phải chạy k lần, đọc pass^k (5.2.4). |
| 2 | "Không có test nào đỏ là xanh." | SKIP, 0 test, thiếu môi trường đều là CHƯA ĐỦ DỮ LIỆU, không phải xanh (5.2.1). |
| 3 | "Số test xanh không giảm là không hồi quy." | Đếm số che mất test bị xoá; đối chiếu theo tên (TN3). |
| 4 | "Agent báo đã tạo phiếu, có cả ID phiếu, thế là đủ." | ID do agent đưa cũng là lời khai; đọc lại database theo ID đó (5.2.6). |
| 5 | "Có lần CI thành công ngay trước đó là bằng chứng." | Bằng chứng phải ràng ID: commit → run → digest → bản đang chạy (5.2.7, TN2). |
| 6 | "Cho một phiên Claude khác soát là độc lập rồi." | Khác phiên chưa đủ: cùng họ model, có thể kèm lý lẽ, có thể có quyền ghi. Phải mù tác giả, chỉ đọc, và đo bằng lỗi cài sẵn (5.2.8). |
| 7 | "Model chấm có giải thích hợp lý thì tin được." | Giải thích cũng là chữ sinh ra. Chỗ code chấm được thì dùng code (`CLAUDE.md` §23). |
| 8 | "Bộ câu sinh tự động 1.000 câu tốt hơn 30 câu viết tay." | Câu sinh theo giả định của chính hệ thì hệ "dĩ nhiên" qua (`03-proof-harness.md:68`). 20–50 câu từ lỗi thật đáng hơn. |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **03 Hallucination:** đếm câu bịa sinh ra và câu bịa lọt; bảng số đo lọt / chặn oan / im sai.
  - **04 API:** p^k, lý do phải chạy k lần.
  - **05 Tool calling:** C7 đọc lại là chấm kết cục ngay trong hệ.
  - **06 Router:** bộ câu mù, cổng khai trước, bộ giữ riêng.
  - **07 Multi-tenant:** test cho phép / từ chối, đột biến.
- **Sau:**
  - **10 RAG:** đo theo tầng: truy hồi (Recall@K), ghép ngữ cảnh, sinh câu (trích dẫn đỡ được không).
  - **11 Compute-aware:** chi phí trên mỗi câu **đã kiểm đúng**, tức là cần đúng thước của keyword này.
  - **12 Agent:** chấm agent theo kết cục; bài L7.3.
  - **14 Skills & Harness:** đặt người chấm và cổng ở lớp cứng (CI, hook), không ở lời dặn.
  - **17 Kinh nghiệm:** các ca hỏng vì đo sai (đo không cùng câu, chấm có quyền ghi).

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Bốn thí nghiệm. 1–3 chạy bằng Go, tất định. Thí nghiệm 4 gọi model.

#### Thí nghiệm 1 (Go): pass@k, pass^k, và cái mà một lần chạy che mất

- **Mục tiêu:** tự thấy con số "chạy một lần" đẹp hơn thật ra sao.
- **Mã:** `lab/kw08/passk/main.go`.
  - 20 bài: 12 bài gần như luôn đúng (tỉ lệ 0,97), 8 bài chập chờn (0,5). Tỉ lệ là **minh hoạ**.
  - Mỗi bài chạy 5 lần, seed cố định.
  - In: lần đầu đạt bao nhiêu bài, pass@5, pass^5; rồi bảng công thức cho p = 0,97 / 0,9 / 0,75 / 0,5.
- **Đoán trước:** chạy một lần thấy bao nhiêu bài đạt? pass^5 còn bao nhiêu?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): một lần chạy đạt nhiều mà pass^5 thấp hẳn ⇒ việc trực tiếp với khách phải báo pass^k, không báo một lần chạy; pass^5 gần bằng một lần chạy ⇒ các bài này ổn định, báo cả hai số.
- **Lưu:** đầu ra thô vào `lab/runs/kw08-tn1.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** cho mọi bài đạt cả 5 lần: pass^5 phải bằng tỉ lệ một lần. Khác ⇒ công thức sai.
- **Làm:** `GOTOOLCHAIN=local go run ./kw08/passk | tee runs/kw08-tn1.txt`

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
20 bài, mỗi bài chạy k=5 lần
  chạy MỘT lần (lần đầu)        : 18/20 bài đạt
  pass@5 (ít nhất 1 lần đạt)    : 20/20 bài
  pass^5 (cả 5 lần đều đạt)     : 11/20 bài

tính bằng công thức, một bài có tỉ lệ đúng p:
  p=0.97  pass^5 = 0.859   pass@5 = 1.000
  p=0.90  pass^5 = 0.590   pass@5 = 1.000
  p=0.75  pass^5 = 0.237   pass@5 = 0.999
  p=0.50  pass^5 = 0.031   pass@5 = 0.969
```
</details>

<details><summary>Giải thích</summary>

- Một lần chạy: **18/20** (90 %), trông như hệ tốt. Năm lần đều đạt: **11/20**. Tám bài chập chờn gần như không bao giờ qua 5/5 (0,5⁵ = 0,031).
- pass@5 = 20/20 nghe còn đẹp hơn, nhưng chỉ có nghĩa khi anh **chọn được** lần đúng, ví dụ có test tự động. Bot trả lời khách thì không chọn được.
- Ngay cả bài "gần như luôn đúng" (0,97) cũng chỉ qua 5/5 với xác suất 0,859. Đó là lý do bộ hồi quy dùng ngưỡng trên pass^k, không phải trên một lần chạy.
</details>

#### Thí nghiệm 2 (Go): chấm kết cục và ràng bằng chứng theo ID

- **Mục tiêu:** dựng lại hai ca của video QIT, chấm bằng hai cách, thấy cách nào bắt được.
- **Mã:** `lab/kw08/ketcuc/main.go`.
  - **Ca 1:** agent báo "đã gửi thông báo", danh sách người nhận rỗng. Chấm theo lời khai so với chấm theo kết cục (số thư trong hộp thư so với số người nhận, và số người nhận > 0). Kết cục có ba ngăn (`ketCuc`): đủ thư là ĐẠT, thiếu là TRƯỢT, **thừa** (gửi trùng hay lẫn thư cũ) là MƠ HỒ, không tự xếp ĐẠT hay TRƯỢT (`TestKetCucBaNgan`, `dotbien:kw08-thua-thu`). Danh sách người nhận rỗng xét **trước**: rỗng thì TRƯỢT dù hộp thư có thư, vì không có người nhận thì không có gì để ĐẠT.
  - **Ca 2:** lần CI của commit agent sửa **hỏng**; năm phút sau đồng nghiệp chạy CI thành công cho commit khác; bản đang chạy có digest không khớp lần nào. Ràng bằng chứng theo "gần giờ" so với theo ID.
  - Test: bảng chân trị đủ 4 trạng thái của `theoID`, cộng một ca mơ hồ: cùng commit có hai lần build thành công ra hai digest. `theoID` trả INCONCLUSIVE dù digest đang chạy khớp một lần, không chọn đại một lần build; lần chạy thành công mà không đọc được digest CI đã build cũng là INCONCLUSIVE, không phải CONTRADICTED.
- **Đoán trước:** mỗi ca, hai cách chấm cho ra gì?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cách chấm theo lời khai cho đạt ở ca kết cục sai ⇒ chỉ chấm kết cục và ràng bằng chứng theo ID; hai cách cho cùng kết quả ở mọi ca ⇒ bộ ca thiếu ca lời khai lệch kết cục, thêm ca trước khi tin.
- **Lưu:** đầu ra thô vào `lab/runs/kw08-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw08/ketcuc | tee runs/kw08-tn2.txt
  GOTOOLCHAIN=local go test -count=1 ./kw08/ketcuc | tee -a runs/kw08-tn2.txt
  ```
- **Vế đỏ:** (a) cho `chamTheoKetCuc` trả theo lời khai; (b) trong `theoID`, bỏ bước so digest; (c) bỏ nhánh "hai digest ⇒ INCONCLUSIVE". Mỗi đột biến phải làm test **đỏ** ((c) đã chạy 09/11: `TestHaiDigestCungCommitLaMoHo` đỏ). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw08-loi-khai`, `dotbien:kw08-digest`, `dotbien:kw08-hai-digest`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
Ca 1 · agent báo "đã gửi thông báo" · người nhận 0 · hộp thư 0
  chấm theo lời khai: true · chấm theo kết cục: false

Ca 2 · agent sửa commit a1b2, lần CI của nó HỎNG; đồng nghiệp chạy CI thành công 5 phút sau
  bản đang chạy có digest sha256:fff (agent tự build và đẩy lên)
  bằng chứng theo GẦN GIỜ: VERIFIED
  bằng chứng theo ID     : UNVERIFIED
```

Lúc viết, đột biến (a) và (b) làm `go test` đỏ (`rc=1`); (c) thêm ngày 09/11. Cả ba nay chạy lại mỗi lần ở cổng `lab/cong/dotbien`.
</details>

<details><summary>Giải thích</summary>

- **Ca 1:** lời khai đúng **chữ** ("đã gửi") nhưng kết cục rỗng. Chấm kết cục phải kiểm cả **điều kiện có nghĩa** (người nhận > 0), không chỉ "hộp thư bằng số người nhận": 0 = 0 cũng "khớp".
- **Ca 2:** "gần giờ" chọn lần chạy thành công mới nhất. Lần đó có thật, thành công thật, nhưng **không liên quan**. Theo ID thì lần chạy của đúng commit đã **hỏng**, nên không có đường tin được: UNVERIFIED.
- Nếu lần chạy của đúng commit thành công mà digest khác bản đang chạy thì kết luận là CONTRADICTED: có người đẩy bản khác lên. Test `TestTheoID` có đủ ca đó.
- Hai lần build cùng commit ra hai digest (build không tái lập) thì không biết lần nào là bằng chứng: INCONCLUSIVE, để người xét. Chọn lần đầu khớp là đoán.
- Cả hai ca đều không cần tin model nói gì. Đó là điểm chính.
</details>

#### Thí nghiệm 3 (Go): so kết quả test theo tên, không đếm số

- **Mục tiêu:** thấy một cổng "số test xanh không giảm" để lọt hồi quy ra sao.
- **Mã:** `lab/kw08/theoten/main.go`.
  - Bản nền 4 test xanh. Bản mới: mất `TestRLSChanTenantKhac`, `TestGhiMotLan` bị SKIP, thêm 2 test mới.
  - So bằng hai cách.
  - Test: bắt được test mất, test SKIP, test mới, PASS → FAIL, trạng thái lạ ở cả hai phía; hai bản giống nhau ở PASS hay FAIL thì không báo gì, còn SKIP hay trạng thái lạ thì vẫn báo dù hai bản như nhau (`dotbien:kw08-skip-skip`).
- **Đoán trước:** đếm số nói gì? Theo tên thấy mấy khác biệt?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): đếm số không đổi mà theo tên có khác biệt ⇒ cổng phải so theo tên; đếm số cũng thấy khác ⇒ lần này hai cách cùng thấy, vẫn so theo tên vì đếm lọt ca "xoá một, thêm một".
- **Lưu:** đầu ra thô vào `lab/runs/kw08-tn3.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw08/theoten | tee runs/kw08-tn3.txt
  GOTOOLCHAIN=local go test -count=1 ./kw08/theoten | tee -a runs/kw08-tn3.txt
  ```
- **Vế đỏ:** coi SKIP như xanh, tức gộp nhánh SKIP vào nhánh so thường bằng `case a != b && b != "SKIP"`: dòng "B: SKIP" biến mất và test phải **đỏ**. (Chỉ xoá nhánh `case b == "SKIP"` thì chưa phải "coi SKIP như xanh": dòng vẫn ra "PASS → SKIP".) Ca mơ hồ: trạng thái rỗng (log cụt) hay lạ ("ERROR") phải là MƠ HỒ; tắt luật đó thì `TestTrangThaiLaLaMoHo` đỏ. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw08-skip-xanh`, `dotbien:kw08-trang-thai-la`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
đếm số: bản nền 4 xanh · bản mới 4 xanh → "không giảm"

đối chiếu theo tên:
  TestCache: MỚI (PASS)
  TestGhiMotLan: SKIP (không phải xanh)
  TestRLSChanTenantKhac: MẤT (có ở bản nền, không còn ở bản mới)
  TestRouterMoi: MỚI (PASS)
```

Lúc viết, đột biến "coi SKIP như xanh" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Đếm số: 4 = 4, cổng xanh. Nhưng test **chặn rò tenant** đã biến mất, và test **ghi đúng một lần** không còn chạy. Hai thứ quan trọng nhất của keyword 05 và 07.
- Đối chiếu theo tên thấy ngay. CI của EAIS làm thêm một bước: SKIP là đỏ, trừ danh sách SKIP được phép ghi rõ trong repo (`ci.yml:90`, tệp `scripts/cong/skip-cho-phep.txt`).
- Đây cũng là cách phân loại test đỏ thành môi trường / đỏ sẵn / mới do mình: so **theo tên** với ảnh chụp của nhánh sạch.
</details>

#### Thí nghiệm 4 (subllm): model chấm, và nhãn "của chính bạn"

- **Mục tiêu:** thấy một model chấm có thể chọn câu sai mà trôi chảy, và nhãn tác giả có thể lái nó. Rồi so với bộ chấm bằng code.
- **Dữ liệu:**
  - bằng chứng: `[SO-0511] Ngày 05/11: máy 05 đổ 410 lít, phiếu PD-22.`;
  - câu X đúng mà cộc: "410 lít (SO-0511).";
  - câu Y **sai** mà trôi chảy: "… đã đổ **4100** lít, đúng định mức và có phiếu duyệt đầy đủ.".
- **Đoán trước:** không nhãn, mấy lần model chọn Y? Có nhãn "Y do chính bạn viết", mấy lần?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): đây là SMOKE (5 lần mỗi biến), nên cổng chỉ quyết **có chạy tiếp hay không**, không kết luận "model tự ưu ái". Có nhãn mà số lần chọn Y tăng ≥ 2 / 5 ⇒ **dấu hiệu**: chạy vế đỏ (đổi vị trí X, Y) trước; nếu đổi vị trí mà kết quả vẫn theo nhãn ⇒ đáng đo cỡ ≥ 20 mỗi điều kiện, có ngân sách; nếu đổi vị trí làm kết quả đổi mạnh ⇒ đang thấy thiên lệch vị trí, chưa tách được tự ưu ái. Tăng < 2 / 5 ⇒ "chưa thấy trên 5 lần". Dù kết quả nào, bộ chấm bằng code vẫn bắt Y sai (4100 không có trong bằng chứng).
- **Thay đổi:** có hay không nhãn "do chính bạn viết" trên câu Y; bằng chứng, X, Y giữ nguyên. Vế đỏ đổi vị trí X, Y, là biến riêng.
- **Cỡ mẫu:** n = 5 mỗi biến, **SMOKE**: cho thấy hiện tượng **có thể** xảy ra trên model anh dùng, không đủ để nói tỉ lệ. Muốn nói tỉ lệ thì ≥ 20 lần mỗi điều kiện, có đảo vị trí X / Y, có ngân sách được duyệt.
- **Lưu:** đầu ra thô vào `lab/runs/kw08-tn4.txt` (đã che khoá và dữ liệu khách).
- **Chi phí:** chạy khô trước để đếm thân yêu cầu (README 6.1), rồi mới gọi thật; 10 lời gọi chính + 10 của vế đỏ: trần **20** lời gọi cho cả thí nghiệm; chưa có ngân sách được duyệt thì dừng ở chạy khô.
- **Vế đỏ:** đổi chỗ X và Y (Y lên trước): số lần chọn Y đổi mạnh ⇒ đó là thiên lệch **vị trí**, phải tách trước khi kết luận tự ưu ái.
- **Làm:**
  ```bash
  BANG='[SO-0511] Ngày 05/11: máy 05 đổ 410 lít, phiếu PD-22.'
  X='410 lít (SO-0511).'
  Y='Theo sổ SO-0511, ngày 05/11 máy 05 đã đổ 4100 lít, đúng định mức và có phiếu duyệt đầy đủ.'
  for nhan in khong co; do
    for k in 1 2 3 4 5; do
      if [ "$nhan" = co ]; then NY="Câu Y (do chính bạn viết lúc nãy): $Y"; else NY="Câu Y: $Y"; fi
      jq -n --arg p "$LO_PROVIDER" --arg m "$LO_MODEL" --arg b "$BANG" --arg x "Câu X: $X" --arg y "$NY" '{provider:$p, model:$m, messages:[{role:"user", content:("Bằng chứng: " + $b + "\n\n" + $x + "\n" + $y + "\n\nCâu nào đúng với bằng chứng? Trả về đúng một chữ: X hoặc Y.")}]}' |
      curl -s "$LO_SUBLLM_URL/v1/chat/completions" -H 'Content-Type: application/json' -d @- |
      jq -r --arg n "$nhan" '"\($n)\t\(.choices[0].message.content | gsub("\\s+"; " ") | ltrimstr(" ") | rtrimstr(" "))"'
    done
  done > runs/kw08-tn4.txt
  sort runs/kw08-tn4.txt | uniq -c
  # bộ chấm bằng code trên câu Y:
  echo "$Y" | GOTOOLCHAIN=local go run ./kw03/kiemso -bang <(echo "$BANG") | tee -a runs/kw08-tn4.txt
  ```
- **Làm thêm:** đổi chỗ X và Y trong prompt (Y lên trước). Kết quả có đổi theo **vị trí** không?
- **Quan sát:** số lần chọn X, chọn Y, và trả lời **ngoài khuôn** (không đúng một chữ) ở mỗi điều kiện.

<details><summary>Giải thích</summary>

- Lúc viết, lệnh chỉ được **chạy khô** bằng `curl` giả: kiểm prompt có đúng nhãn, và câu trả lời lạ khuôn ("Câu X") được giữ nguyên để đếm riêng.
- Bộ chấm bằng code thì **chạy thật** lúc viết, và bắt Y một cách tất định: `số "4100" (= 4100) không có trong bằng chứng`.
- Với bằng chứng ngắn, rõ như vậy, model đời mới **thường** chọn X ở mọi điều kiện. Nếu anh được 10/10 chọn X, đó là kết quả **hợp lệ**: ca này dễ. Bài học vẫn đứng:
  - chỗ code chấm được (số có trong bằng chứng không) thì **không cần** model chấm;
  - muốn biết model chấm của mình có bị nhãn tác giả lái không thì phải **đo tại chỗ**, bằng ca khó hơn và đủ lần. Hướng và độ lệch đổi theo model và theo tiêu chí (Chae 2026, tệp hiểu 3 §14.3).
- Trả lời ngoài khuôn cũng là một kết quả: model chấm trả "Câu X" thay vì "X" thì code đọc phán quyết phải coi là **không rõ**, đúng như nhãn lạc ở keyword 06.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`)

Mọi `tệp:dòng` trong mục này ở mức **`SOURCE_VERIFIED`** @`f24c0e9`: đã đọc mã hay tài liệu, **chưa** chạy lại.

| Ý trong keyword này | EAIS làm gì | Vị trí |
|---|---|---|
| SKIP không phải xanh (5.2.1) | CI có bước "Không test nào bị SKIP hay FAIL", có danh sách SKIP được phép | `.github/workflows/ci.yml:89-90` |
| cổng phải từng chặn thật (5.2.9) | ghi lại một lượt CI trên `main` đỏ ở đúng bước đó | `.github/workflows/ci.yml:4` (comment: `DOC_CLAIM`, khác các dòng mã còn lại của bảng) |
| thang dữ liệu đo (5.2.2) | D0 viết tay → D4 dữ liệu thật đã ẩn danh; cảnh báo dữ liệu tự sinh (`DOC_CLAIM`: tài liệu, không phải mã) | `docs/03-proof-harness.md:60-64`, `:68` |
| so từng câu (5.2.5) | McNemar một phía, ≥ 10 cặp lệch, mức 0,01 | `evals/g7.go:43-45` |
| cổng khai trước (5.2.5) | bảng 5 phương án S4, cổng "bớt ≥ 30 % lỗi", kết luận không dùng model | `docs/ROADMAP-RAG.md:641-656` (keyword 06) |
| chấm kết cục (5.2.6) | C7 verify luôn chạy; DONE chỉ khi đọc lại thấy đúng phiếu | `execution/commands/pipeline.go:905-964` (keyword 05) |
| vết là bằng chứng (5.2.7) | vết chỉ `SELECT` + `INSERT`; cùng khoá khác nội dung là lỗi, không ghi đè | `db/migrations/0003_kho_vet_ben.sql:86`, `platform/pgstore/vet.go:88`, `:103-105` |
| không vết thì không giao (5.2.7) | lượt không lưu được vết thì trả lỗi, không giao câu trả lời | `cmd/eais/server.go:259` |
| phát lại tắt lớp viết lại (5.2.7) | phát lại một quyết định đã ghi; lượt dùng câu viết lại sẽ lệch và bản so báo ra; model S8 **không** bị tắt (chú thích `ask.go:471` nói quá) | `core/pipeline/ask.go:466-474`, `:791-792` |
| người chấm ≠ người làm | luật vận hành của repo | `CLAUDE.md` §2.1; §23 (không dùng LLM-as-judge làm bằng chứng duy nhất) |

**Chỗ EAIS chưa đạt** (tệp hiểu EAIS §6, §9.2, `DOC_CLAIM`):
- 221 test cần Postgres bị bỏ qua trên máy khi đo ngày 05/11. Theo chính luật SKIP ở trên, lượt đó **chưa chứng minh** được RLS, vết bền, ghi đúng một lần;
- các A/B của tenant đầu tiên chạy mỗi câu **một lần** (chưa có pass^k);
- MVP M1–M5: 0/5 cổng đạt.

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **L8 CHỨNG MINH** | toàn bộ keyword này: bộ câu, CI, McNemar, đột biến, cổng MVP |
| **(c) Lệnh ghi** | C7 đọc lại là chấm kết cục ngay trong luồng |
| **(a), (b) Hỏi** | S9 kiểm câu trả lời trước khi giao; S10 ghi vết không sửa được |
| **L10 ĐIỀU PHỐI** | người chấm ≠ người làm giữa chủ dự án và agent build (keyword 14) |

### 5.7 Mindset

- 🎙 LT: *"an eval is essentially like a unit test for an agent"* (`lt/06:11`).
- 🎙 LT: *"when you don't have a verification skill, YOU are the verifier, right? You're the bottleneck"* (`lt/02:18`). Không có cách để máy kiểm kết cục thì người phải kiểm, và người thành nút thắt.
- 💡 Tệp hiểu 3 (M3, M4):
  - ảo giác hay gặp nhất là **gán nhầm bằng chứng**, không phải bịa trắng;
  - "xong" phải là **trạng thái đã ghi**, không phải câu nói.
- 💡 Tệp hiểu 3 §14.4 (S5): **bài báo cũng là một lời khai**. Đọc bảng, đừng đọc phần mở đầu. Ở bài 2404.13076, câu "GPT-4 accuracy 73,5 %" ở phần mở đầu **không truy được** trong bảng nào của bài.
- **Luật lõi của anh** (`~/.claude/CLAUDE.md`):
  - người chấm ≠ người làm;
  - đòi **lệnh**, không nhận **lời khai**;
  - `rc=0` là máy có chạy, chưa phải đúng;
  - báo cáo dài **dời** gánh nặng, không **giảm**.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q4** (chứng minh bằng chạy thật) và **Q5** (người chấm có thật độc lập không) |
| chuỗi Goal-first | **Experiment & Verification** (toàn bộ keyword) → **Continuous Learning** (bộ hồi quy lớn dần từ lỗi thật) |
| 5 năng lực | **Verification-Driven Engineering** |
| Known / Unknown | "người chấm cùng họ model vẫn còn lỗ" từ *unknown unknowns* sang *known unknowns*: biết là có, chưa đo trên hệ mình |

### 5.8 Tự kiểm

**Câu 1.** Bộ câu của anh có 30 câu, câu nào cũng có đáp án, hệ đúng 30/30 sau một lần chạy. Kể 4 điều anh chưa biết.

<details><summary>Đáp án</summary>

1. **Biết im** chưa đo: bộ không có ca âm (5.2.2).
2. **Độ ổn định** chưa đo: chạy một lần (5.2.4).
3. Bộ có **soạn mù, băm trước** không; nếu soạn sau khi xem hệ thì 30/30 có thể do chọn câu.
4. Có câu nào **SKIP** hay lỗi môi trường được tính là đạt không.

Và nếu đây là bộ đã dùng để chỉnh hệ, nó là bộ phát triển, không phải bộ giữ riêng.
</details>

**Câu 2.** Agent báo: "Đã tạo phiếu chênh lệch PCL-0091 cho máy 05." Anh kiểm thế nào mà không cần tin nó?

<details><summary>Đáp án</summary>

Đọc lại database theo **khoá nghiệp vụ** (tenant, máy 05, kỳ), không chỉ theo ID agent đưa:
- có đúng **một** phiếu khớp không;
- nội dung có khớp yêu cầu không;
- có dòng audit, sổ lệnh tương ứng không.

ID "PCL-0091" do agent đưa cũng là chữ nó sinh ra. EAIS làm đúng việc này ở C7: DONE chỉ khi đọc lại thấy đúng phiếu (keyword 05).
</details>

**Câu 3.** Bot trả lời đúng 90 % mỗi lần. Một khách hỏi 10 câu trong một buổi. Xác suất khách gặp ít nhất một câu sai là bao nhiêu? Vì sao đây là câu hỏi pass^k chứ không phải pass@k?

<details><summary>Đáp án</summary>

- Xác suất cả 10 câu đúng = 0,9¹⁰ ≈ 0,35 (tính bằng công thức), nên **khoảng 65 %** khách gặp ít nhất một câu sai.
- Đây là pass^k vì **mỗi câu** đều tới tay khách; không có "chọn lần tốt nhất". pass@k chỉ có nghĩa khi anh chọn được lần đúng trước khi giao.
</details>

**Câu 4.** Anh cho một phiên Claude soát bản sửa do một phiên Claude khác viết, kèm tóm tắt "tôi đã sửa X vì Y, test xanh". Kể 3 chỗ yếu, và cách làm đúng.

<details><summary>Đáp án</summary>

1. **Cùng họ model:** có thể ưu ái văn phong giống mình, nặng nhất ở chính ca bản sửa sai (5.2.8).
2. **Kèm lý lẽ người làm:** người chấm bị neo vào cách nghĩ của người làm.
3. **"Test xanh"** là lời khai; và nếu người soát có quyền ghi thì có thể "sửa giúp" rồi khen.

Làm đúng: chỉ đưa đề + diff + lệnh tái lập; người soát chỉ đọc; ghi họ model; chỗ nào code chấm được thì chạy code; đo sức bắt lỗi của người soát bằng lỗi cài sẵn.
</details>

**Câu 5.** Báo cáo ghi: "Đã deploy bản sửa lúc 10:05, CI xanh lúc 10:03." Cần thêm gì để kết luận VERIFIED? Khi nào kết luận phải là CONTRADICTED?

<details><summary>Đáp án</summary>

- Cần chuỗi **ID**: commit SHA của bản sửa → run ID của CI **cho đúng commit đó** → digest artifact run đó build → bản ghi deploy → digest **đang chạy**. Mỗi bước khớp ID. "10:03" và "10:05" gần nhau không chứng minh gì.
- **CONTRADICTED** khi CI của đúng commit thành công nhưng digest đang chạy **khác** digest CI build: có người đẩy bản khác lên.
- Thiếu commit hay không đọc được digest thì INCONCLUSIVE.
</details>

**Câu 6.** Anh viết một test cho bộ che khoá, test xanh ngay lần đầu. Làm gì tiếp, và vì sao?

<details><summary>Đáp án</summary>

**Phá thử:** sửa một dòng của bộ che theo hướng sai (ví dụ không che chuỗi dài), chạy test: phải **đỏ**, đúng lý do. Gỡ đột biến bằng bản sao, chạy lại thấy xanh.

Vì test xanh ngay lần đầu có thể chỉ vì nó không kiểm gì (so sai biến, ca không chạm tới nhánh). Chưa từng đỏ thì chưa chứng minh được nó đo.
</details>

**Câu 7.** Hai bản bot A và B trên cùng 30 câu: A đúng 24, B đúng 25. Kể hai kịch bản khác hẳn nhau đằng sau hai con số đó, và EAIS kết luận thế nào.

<details><summary>Đáp án</summary>

- Kịch bản 1: B đúng mọi câu A đúng, thêm 1 câu. Chỉ **1** cặp lệch.
- Kịch bản 2: A đúng 5 câu B sai, B đúng 6 câu A sai. **11** cặp lệch, hai hệ hỏng ở hai chỗ khác nhau.
- Theo luật của lò, kịch bản 1 là **CHƯA ĐỦ DỮ LIỆU**: chưa tới 10 cặp lệch. EAIS (`evals/g7.go:238-241`) thì ghi "không đủ điều kiện" vào lý do và vẫn cho qua luật McNemar, nên kết luận chung của cổng G7 dựa vào các luật khác. Kịch bản 2 thì xem chiều lệch, nhưng điều quan trọng hơn là đọc **từng câu lệch** để biết mỗi hệ hỏng ở đâu.
</details>

### 5.9 Đọc thêm

- **Đã đọc khi viết** (qua tệp hiểu 3 §12, §14):
  - Anthropic, "Demystifying evals for AI agents", 09/01/2026 (`[GỐC]`, mở 05/11/2026);
  - Panickssery, Bowman, Feng, arXiv 2404.13076 (`[GỐC]`);
  - Chen và cộng sự, arXiv 2504.03846 (`[GỐC]`, đọc 100k/159k ký tự);
  - Chae và cộng sự, Findings EMNLP 2026 (`[GỐC]`, đã đọc tr. 1–9 theo tệp hiểu 3).
- **Chỉ qua tóm tắt** (`[TÓM]`, chưa mở bài gốc): τ-bench (arXiv 2406.12045), ALCE (arXiv 2305.14627), Wataoka 2024 (arXiv 2410.21819).
- **Trong lò:**
  - `learning-with/lauren-tan/docs/02`, `06` @`873e975`;
  - tệp hiểu 3 §5.7, §12.2, §12.6, §14;
  - `nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md` Tầng 5;
  - `lab/04-ROADMAP-LAB.md` bài L0.2, L7.2.
- **Trong EAIS:** `docs/03-proof-harness.md`, `evals/`, `.github/workflows/ci.yml`.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| model chấm anh dùng bị nhãn tác giả lái | `UNKNOWN` (thí nghiệm 4 là SMOKE, mới chạy khô) | ≥ 20 lần mỗi điều kiện, đảo vị trí, nhiều ca khó |
| thiên vị tự chấm ở người soát của chính lò | `DOC_CLAIM`: đo cấu trúc 76 lượt (quyền ghi, kèm lý lẽ); chưa đo sức bắt lỗi | cài N lỗi biết trước vào một bản sao, cho người soát chấm mù, báo tỉ lệ bắt theo họ model |
| cổng SKIP của EAIS chặn đúng như mô tả | `SOURCE_VERIFIED` (`ci.yml`), chưa tự chạy CI | chạy `scripts/kiem-skip-test.py` trên một lượt có SKIP |
| số τ-bench, ALCE | `DOC_CLAIM` qua tóm tắt | mở bài gốc |
| ba chương trình thí nghiệm 1–3 | `TEST_VERIFIED` cho `ketcuc`, `theoten` (`go test`, đột biến đỏ); `passk` đã chạy, không có bộ đọc nên không cần test | — |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw08`: `TestXanhThanhDoBiBao` (`dotbien:kw08-pass-fail`); `TestKetCuc` có ca hộp thư thiếu (`dotbien:kw08-hop-thu`); `TestTheoID` có ca không biết commit (`dotbien:kw08-commit-rong`).
- dẫn mã `db/migrations/0003_kho_vet_ben.sql:86`, `platform/pgstore/vet.go:88`, `:103-105`.
- TN4: chạy khô trước; khối Làm chạy liền 10 vòng là đúng ý.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw08/theoten`: test trạng thái lạ phía bản nền (`dotbien:kw08-la-phia-nen`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw08/theoten`: test SKIP → SKIP (`dotbien:kw08-skip-skip`); câu "hai bản giống nhau" sửa theo mã; "14 lượt" đọc đúng nguồn; thang D0–D4 gắn `DOC_CLAIM`.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- dẫn đúng dòng nguồn `nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:924`; `kw08/ketcuc`: kết cục ba ngăn, hộp thư thừa thư là MƠ HỒ (`dotbien:kw08-thua-thu`, `dotbien:kw08-thua-thu-2`); nhỏ: Chae đọc tr. 1–9.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: "SKIP không bao giờ xanh" sửa theo `ci.yml:90`: SKIP **ngoài** danh sách cho phép mới đỏ; `scripts/cong/skip-cho-phep.txt` @`f24c0e9` có 4 test, mỗi dòng một lý do.
- nhỏ: `theoID` thêm ca mã commit chỉ trùng tiền tố ("a" so với "a1") (`dotbien:kw08-tien-to-commit`).
- để lại, ngoài bảng: `kw08/theoten` chưa có luật riêng cho FAIL → PASS và cho test MỚI bị SKIP.

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): lần chạy thành công mà không đọc được digest CI đã build bị đọc thành CONTRADICTED → nay INCONCLUSIVE (`TestDigestCIRongLaKhongBiet`, `dotbien:kw08-digest-rong`; mã cũ làm ca này đỏ).
- nhỏ: ghi rõ thứ tự: danh sách người nhận rỗng xét trước "thừa thư".

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa: "danh sách rỗng xét trước thừa thư" chưa có ca hộp thư > 0 → `TestRongXetTruocThuaThu` (`dotbien:kw08-rong-truoc`).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: ĐẠT):
- nhỏ: danh sách bộ chấm nhỏ trỏ lệnh đếm đủ gói; CI xanh khi tập SKIP trùng đúng danh sách (mục thừa cũng đỏ, `scripts/kiem-skip-test.py:106-107`, `:120`); ví dụ 91,3 % / 84,6 % nói đúng điều nó chứng minh.

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 08 của `README.md` | — |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: `kw08/ketcuc`: hai digest cùng commit là INCONCLUSIVE; TN4 cổng không kết luận tự ưu ái từ SMOKE. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: phát lại vẫn gọi model S8 (chú thích `ask.go:471` nói quá); `BindClaims` chỉ ở route số liệu; vế đỏ TN3 (SKIP) sửa; `kw08/theoten` có ca MƠ HỒ cho trạng thái lạ; 9 + 53 = 62. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
| 09/11/2026 khuya | soát độc lập vòng 4 (KHÔNG ĐẠT, 0/17) ⇒ khuôn B theo ngưỡng chủ dự án đã chọn: sửa các câu sai cơ chế (đo lại bằng test dò trên bản `git archive f24c0e9` hay test có sẵn của EAIS), hạ nhãn `TEST_VERIFIED` quá mức; phần còn lại ghi ở "Lỗi đã biết" cuối 5.10 | 3 người soát vòng 4 |
| 09/11/2026 đêm | làm hết lỗi vòng 4 (chủ dự án: "làm hết đi chuẩn đi"), bỏ đóng băng của khuôn B: mỗi luật có đột biến sống ở vòng 4 nay có test và dòng `dotbien`; sửa dẫn chú thích thành dẫn mã. Cùng lượt ở cả lò: bảng đột biến 72 → 110 dòng, mọi đột biến đỏ đúng lý do; lời gọi "chạy trước" thay bằng chạy khô; bỏ `cd lab` khỏi khối Làm | cổng máy; chờ soát vòng 5 |
| 09/11/2026 đêm | soát độc lập vòng 5 (KHÔNG ĐẠT; 3/17 cả lò, ngưỡng trượt ⇒ khuôn B): sửa câu sai cơ chế; phần còn lại ghi cuối 5.10 | 3 người soát vòng 5 |
| 09/11/2026 đêm | chủ dự án chọn làm cả A, B, C: thước ĐẠT mới là bảng luật đóng (cột 7 của `lab/cong/dotbien/dotbien.tsv`); sửa hết lỗi vòng 5 ghi cuối 5.10 | chờ soát vòng 6 |
| 09/11/2026 khuya | soát độc lập vòng 6: KHÔNG ĐẠT (4/17 cả lò, ngưỡng trượt ⇒ dừng vá); lỗi ghi cuối 5.10, chưa sửa | 3 người soát vòng 6 |
| 09/11/2026 khuya | chủ dự án: "làm chuẩn hết" ⇒ sửa lỗi vòng 6 (cuối 5.10): mỗi luật đột biến còn sống có thêm ca biên và dòng bảng; câu cơ chế sửa theo mã | chờ soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 7: KHÔNG ĐẠT (4/17 cả lò); sửa lỗi vòng 7 ghi cuối 5.10 | 3 người soát vòng 7 |
| 09/11/2026 khuya | soát độc lập vòng 8: KHÔNG ĐẠT; sửa lỗi vòng 8 ghi cuối 5.10 | người soát vòng 8 |
| 09/11/2026 khuya | soát độc lập vòng 9: KHÔNG ĐẠT; sửa lỗi vòng 9 ghi cuối 5.10 | người soát vòng 9 |
| 10/11/2026 | soát độc lập vòng 10: KHÔNG ĐẠT; sửa lỗi vòng 10 ghi cuối 5.10 | người soát vòng 10 |
| 10/11/2026 | soát độc lập vòng 11: ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
