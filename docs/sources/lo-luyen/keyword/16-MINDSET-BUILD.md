# 16. Mindset build: nghĩ như QIT, TD, LT trước khi gõ

> **Đọc trước:** 15 (bức tranh cả hệ). Tệp này không thêm công nghệ; nó là **thứ tự câu hỏi** trước khi chọn công nghệ.
> **Mục tương ứng trong roadmap:** 7.0–7.8 (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md`); tệp hiểu 2; bản gộp §2 (`nguon/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md`).
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5, TN3 dùng **việc thật của anh**) → tự kiểm (5.8).
> **Nhãn nguồn:** theo bảng chung ở `README.md` mục 6 (🎙 nguyên văn đã mở dòng · 💬 lời TD · 🎬 tóm tắt video của người ghi · 📝 ghi chú người ghi · 💡 người viết lò suy ra) · **khung của anh** = chủ dự án đưa trong chat ngày 06/11/2026, chưa có tệp nguồn.

---

## 1. User story

> **Là** người build theo kiểu "code trước, hiểu sau", nay làm việc với AI hằng ngày,
> **tôi muốn** có một thứ tự câu hỏi của người làm AI thực chiến (QIT, TD, LT), đặt **trước** khi gõ dòng code hay prompt đầu tiên,
> **để** chọn đúng bài toán trước khi chọn công nghệ, và biết dừng lúc đang vá sai khuôn.

**Kịch bản thật** (`~/.claude/CLAUDE.md` dòng 38, "Đã trả giá 2026-11-05"; tệp hiểu 1 §5.3):
- 9 ngày vá S4, S6, S2, S9, "bước 10" trong khuôn "chỉ trả lời từ tài liệu";
- trong khi việc của khách cần một **trợ lý chuyên gia**: model trả lời chung, có nhãn, **trong** hệ;
- năng lực đó đã được chọn từ ngày đầu, nhưng làm ở cầu chat (ngoài hệ), không hạn ngày; việc đưa nó vào hệ bị xếp ở bước 10, sau các bước tinh chỉnh;
- luật "2 vòng soát cùng lớp lỗi ⇒ đổi thiết kế" áp 5 lần rồi bị vượt.

Không thiếu kỹ năng code. Thiếu **câu hỏi đúng, đúng lúc**: Q1 "đúng bài toán chưa" hỏi quá muộn, và luật dừng chỉ là chữ.

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 15 | AC của tệp 15 đã tích trong `lab/SO.md` |
| có **một việc thật** của anh để đi hết khung ở TN3 (ví dụ dự án RAG cũ, hay bài báo dầu) | ghi tên việc vào `SO.md` trước khi đọc 5.2 |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw16/...` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | một việc thật | trước khi thiết kế | trả lời đủ Q1–Q5 và cổng 9 câu của QIT; câu nào chưa trả lời được thì ghi rõ là chưa | 5.2.2, 5.2.3, TN3, câu 1 |
| AC2 | chuỗi 8 bước của anh | đi một việc qua chuỗi | đi đủ **Goal-first → Problem-first → First Principles → Solution & Trade-offs → Agent Task Design → Experiment & Verification → Implementation → Continuous Learning**, mỗi bước có cổng qua và keyword nuôi nó | 5.2.4, TN3, câu 2 |
| AC3 | luồng 8 bước của slide QIT | một lỗi lộ ra ở Review / Test | nói đó là **vòng lặp**: quay về đúng bước sinh lỗi; và phân biệt 8 bước (WHAT) với 8 agent (WHO) | 5.2.5, câu 3 |
| AC4 | 4 mindset và 5 năng lực | được hỏi "năng lực này học ở đâu" | nói 4 mindset (từ coding-first sang goal-first, problem-first, evidence-driven, AI-native), mỗi năng lực chỉ ra keyword nuôi nó | 5.2.6, câu 4 |
| AC5 | việc thật ở TN3 | trước khi làm | chia việc vào 4 ô Known / Unknown, và nói ô nào nguy nhất | 5.2.7, TN3, câu 5 |
| AC6 | QIT, TD, LT | được hỏi "người này nghĩ thế nào" | nói cách mỗi người nghĩ, mỗi ý có nguồn `qit/NN:dòng`, `lt/NN:dòng`; TD chỉ có 3 ý (`lt/07:25`, `:30`, `:34`), không bịa thêm | 5.2.2, 5.7, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:` kèm giờ, commit trước khi chạy.
- [ ] Ghi tên việc thật vào `SO.md`, đoán trước "mình sẽ vấp ở câu nào", có giờ, commit.
- [ ] Đã chạy TN1, TN2 (`go test ./kw16/...` xanh, ba đột biến đỏ).
- [ ] TN3: việc thật đi hết khung, ghi vào `SO.md`; có ít nhất **một** câu trả lời "chưa biết" kèm cách kiểm.
- [ ] Đã trả lời 6 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Đã viết một "câu mang đi" vào `SO.md`, không có tên công nghệ nào.

---

## 5. Description (Request & Spec)

**Request:** một khung nghĩ **dùng được** trên việc thật, không phải danh sách để thuộc.

**Spec:**
- **Gồm:**
  - vì sao coding-first hỏng thời AI;
  - ba người, ba câu gốc; 5 câu Q1–Q5;
  - chuỗi 8 bước của anh; vòng 8 bước của QIT; WHAT ≠ WHO ≠ HOW;
  - 4 mindset, 5 năng lực, 4 ô Known / Unknown;
  - 9 luật luôn bật; chế độ Học / Thực thi; 4 bậc leo; chỗ các mindset còn căng nhau.
- **Không gồm:**
  - tóm tắt video không liên quan tới build;
  - ca hỏng chi tiết: để keyword 17.

### 5.1 Diagram (workflow)

**Một câu:** trước khi gõ, cho việc thật đi qua 5 câu hỏi, rồi chuỗi 8 bước; mỗi bước có cổng qua; trước bước Implementation phải có **ca** và **thước đo**; sai thì quay về đúng bước sinh lỗi.

```text
 VIỆC THẬT (lời khách, không tên công nghệ)
     │
     ▼
 Q1 đúng bài? cần AI không? "tốt" = phù hợp + chi phí        ← QIT          (cổng 9 câu)
 Q2 phần nào tất định, phần nào để model ở rìa?               ← QIT "tử huyệt"
 Q3 hai bên cùng một bức tranh chưa? (1→2→3, nhắc lại)        ← TD
 Q4 chứng minh bằng chạy thật được không?                      ← LT
 Q5 người chấm có thật độc lập không?                          ← case tự ưu ái
     │
     ▼  chuỗi 8 bước của anh                                         keyword
 Goal-first → Problem-first ──────────── phiếu ≤ 10 dòng, không tên công nghệ   15, 16 (TN1)
   → First Principles ────────────────── cơ chế của lõi model                      01–04
   → Solution & Trade-offs ───────────── phương án đơn giản nhất + nhánh nền       06, 11
   → Agent Task Design ───────────────── brief ≤ 15 dòng, "Xong khi" trượt được   12, 14
   → Experiment & Verification ───────── ca + thước đo TRƯỚC code; cùng câu        08 (TN2)
   → Implementation ──────────────────── diff nhỏ, người gõ phần lõi              05, 07, 10
   → Continuous Learning ─────────────── lỗi lặp → luật → cổng máy                 17
     │                    ▲
     └── sai ở Review / Test: quay về ĐÚNG bước sinh lỗi (vòng lặp, không phải đường thẳng)

 Known / Unknown (4 ô) chạy song song: ô nào còn trống thì đó là việc của bước Experiment.
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Vì sao coding-first hỏng thời AI

**Cơ chế.** QIT dùng slide 8 bước làm sản phẩm. **Nút thắt** của cả quy trình là bước chậm nhất ("Constraints", chữ trên slide, `qit/14:79`, `:94`):
- trước đây nút thắt là **Coding**;
- AI gỡ Coding, nên nút thắt **dời** sang Review rồi Test (`qit/14:1`);
- người còn giữ thói quen "code trước" sẽ sinh ra nhiều code hơn mình kiểm được.

LT nói đúng hệ quả đó: 🎙 *"although when I use AI I save some time writing the code, I actually find myself spending more time reviewing what the AI did and correcting it."* (`lt/01:15`)

**Hệ quả.** Thời AI, câu đắt nhất không còn là "viết thế nào" mà là:
- "viết **cái gì**" (bài toán): Q1;
- "**xong** là thế nào, chứng minh ra sao" (kiểm): Q4.

Đó cũng là mục tiêu ở đầu `~/.claude/CLAUDE.md` của anh: nút thắt là **TIN**, không phải **VIẾT**.

#### 5.2.2 Ba người, ba câu gốc

| Người | Câu gốc | Cách nghĩ | Nguồn |
|---|---|---|---|
| **QIT** | đúng bài toán chưa? có cần AI không? "tốt" là gì? | AI chỉ là một công nghệ, model nằm ở giữa; bắt đầu từ việc của khách và chỗ dính tiền; dữ liệu chuẩn trước; con số từ truy vấn; hỏi ai chịu trách nhiệm; thử trước khi tin | `qit/03:8` 🎙 "có khi một số cái chẳng cần ai" · `qit/02:10` 🎙 "garbage in garbage out" · `qit/04:22` 🎙 "ai là người chịu trách nhiệm" · `qit/08:48` 🎙 "anh em phải thử" · `qit/14:26` "What is good?" = phù hợp nhất với ngữ cảnh và chi phí |
| **TD** 💬 | hai bên đã thấy cùng một bức tranh chưa? | kể đủ 1 → 2 → 3 rồi mới hỏi chặng 2 (`lt/07:25`); đối xử với AI như đồng nghiệp, nghe cho ra ý người kia trước (`lt/07:30`); câu đã trả lời thì khép lại (`lt/07:34`) | chỉ 3 ý này là 💬 TD. "Diễn giải lại (restate) để xác nhận trước khi mở nhánh" ở `lt/07:32` và "thống nhất mô hình tối giản chạy được đầu–cuối" ở `lt/07:35` là 📝 người ghi rút ra, không phải lời TD |
| **LT** | làm sao **chứng minh** nó chạy đúng? | không có kỹ năng kiểm thì mình là nút thắt; ràng buộc phải nhắc trong review thì đẩy xuống cổng máy; skill sinh từ kiểu hỏng đã thấy; brief 5 yếu tố | `lt/02:18` 🎙 "YOU are the verifier" · `lt/03:96` · `lt/04:11` · `lt/04:26-30` |

**Hai câu nữa, tệp hiểu 3 thêm vào ngoài ba câu gốc trên** (bản gộp §2.1: "Q2 và Q5 là phần tệp 3 thêm vào"; Q2 vẫn lấy từ video của QIT):
- **Q2** (video QIT "tử huyệt", tệp hiểu 3 §4): phần nào là lõi tất định, phần nào để model ở rìa. EAIS **sinh ra** từ đúng câu này (keyword 15, 5.2.1).
- **Q5** (case study tự ưu ái, tệp hiểu 3 §14): người chấm có thật độc lập không. Model chấm bài của chính nó thì dễ cho đạt (keyword 08).

#### 5.2.3 Năm câu Q1–Q5: mỗi câu chặn một kiểu hỏng

| Câu | Chặn kiểu hỏng | EAIS đã vấp chưa (tệp hiểu 1, bản gộp §2.1) |
|---|---|---|
| **Q1** đúng bài? cần AI? | làm đúng một bài sai | **có**, G1–G2: khách cần trợ lý chuyên gia, mình vá trong khuôn "chỉ trả lời từ tài liệu" 9 ngày |
| **Q2** lõi tất định / rìa xác suất | để model quyết số, quyền, "xong" | **không**: EAIS sinh ra từ câu này (bài dầu "4k") |
| **Q3** cùng một bức tranh? | giao việc lệch ý | **có**: chủ dự án phải "nói lại 1 lần nữa" (bản gộp, `nguon/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md:76`) |
| **Q4** chứng minh bằng chạy thật? | báo xong bằng lời khai | **có**: 221 test bỏ qua vì không có PG; bot thật chạy mã không có trên `main` |
| **Q5** người chấm độc lập? | tự chấm bài | **có**: 14/76 lượt chấm có quyền ghi (keyword 08) |

**Cổng 9 câu của QIT** (`qit/08:9-17`; câu 9 là 📝 suy diễn của người ghi, không có lời gốc; `docs/ROADMAP-DAY-DU.md:101-109` của EAIS) là Q1 viết chi tiết, áp cho **từng việc nghiệp vụ**: giá trị thật · có critical không · dữ liệu chuẩn chưa · đã phân loại chưa · phần nào không cần AI · cần gom ngữ cảnh gì · thiếu / mâu thuẫn thì hỏi lại thế nào · ai cam kết độ chính xác · đồ có sẵn giải được chưa.

#### 5.2.4 Chuỗi 8 bước của anh: mỗi bước một cổng qua

**Khung của anh** (chat 06/11). Cột "cổng qua" là 💡 người viết ghép từ bản gộp §2.2 và luật của anh; chưa có ai duyệt.

| Bước | Hỏi gì | Cổng qua (có cái này mới sang bước sau) | Keyword |
|---|---|---|---|
| **Goal-first** | việc này để đạt gì, đo bằng gì? | một dòng mục tiêu có số đo, bằng lời khách | 15 (P9: benchmark ≠ chất lượng nghiệp vụ) |
| **Problem-first** | bài toán thật là gì? cần AI không? | phiếu ≤ 10 dòng, **không tên công nghệ**, có "phần không cần AI" và "không làm" (TN1) | 16 |
| **First Principles** | cơ chế bên dưới là gì? | nói được vì sao model bịa, quên giữa ngữ cảnh, không tất định | 01–04 |
| **Solution & Trade-offs** | cách đơn giản nhất là gì? đổi lại mất gì? | ≥ 2 phương án, có **nhánh nền đơn giản nhất**; giá trên mỗi câu đúng | 06, 11 |
| **Agent Task Design** | giao cho AI thế nào? | brief ≤ 15 dòng, "Xong khi" trượt được; quyền và cổng cứng của agent | 12, 14 |
| **Experiment & Verification** | đo thế nào để tin được? | **ca + thước đo có trước code**; so trên **cùng câu**; SMOKE khi < 20 câu (TN2) | 08 |
| **Implementation** | gõ thế nào? | diff nhỏ nhất; người gõ phần lõi (khoá, chống trùng, quyền); test đỏ đúng lý do trước | 05, 07, 10 |
| **Continuous Learning** | lỗi này dạy gì? | lỗi lặp → luật → cổng máy; một dòng "bài học đã trả giá" có lệnh | 17 |

**Luật dừng** (`~/.claude/CLAUDE.md` câu 5, dòng 35) gắn vào bước Experiment: nhánh nền thắng · 2 bước liên tiếp không tăng · 2 vòng soát KHÔNG-ĐẠT cùng lớp lỗi ⇒ **dừng vá, xét lại khuôn**. TN2 biến **2 trong 3** vế thành máy kiểm (nhánh nền, 2 bước không tăng); vế "2 vòng soát KHÔNG ĐẠT" cần sổ soát, chưa có trong mã.

#### 5.2.5 Vòng 8 bước của QIT, và WHAT ≠ WHO ≠ HOW

**Slide QIT** (`qit/14:72-86`): Ideas → Brainstorming → System design → Planning → Coding → Review → Test → Release.
- Đây là **phương pháp khoa học mở rộng**: Ideas là quan sát đời thật.
- **Vòng lặp, không phải đường thẳng:** Review / Test thấy sai thì quay lại System design / Planning (`qit/14:84`).
- Sai lầm lớn nhất: muốn AI giải trọn gói "one-shot", ném AI vào cả chuỗi (`qit/14:83`).

**Quay về đúng bước sinh lỗi** (bản gộp §2.2, tệp hiểu 3 §13.2 mục 6):

| Lỗi lộ ra | Quay về |
|---|---|
| sai bài | Ideas |
| thí nghiệm bác giả thuyết | Brainstorming |
| tiêu chí "xong" sai | Planning |
| thiếu đơn vị việc, ranh giới | System design |
| lỗi cài đặt | Coding |
| thiếu môi trường (không có PG) | không quay về đâu: INCONCLUSIVE, sửa môi trường, không sửa mã |

**Hai bộ 8 bước, đừng lẫn:** slide QIT là **việc của sản phẩm**; chuỗi Goal-first của anh là **thứ tự câu hỏi của người build**. Chúng chồng lên nhau, không thay nhau.

**WHAT ≠ WHO ≠ HOW** (`lt/07:39-49`, 📝 người ghi learning-with):
- **WHAT:** sản phẩm phải qua những việc gì (8 bước);
- **WHO:** ai làm việc đó, bàn giao ra sao (người, agent);
- **HOW:** thực thi, lưu trạng thái, kiểm chứng bằng cơ chế gì (model, skill, tool, cổng).

Nhầm WHAT với WHO là biến 8 bước thành 8 agent nối đuôi nhau. **Tám việc, không phải tám agent** (bản gộp §2.2).

#### 5.2.6 Bốn mindset, năm năng lực: học ở keyword nào

**Bốn mindset, từ coding-first sang** (khung của anh; diễn giải ở roadmap cũ 7.0-B):

| Mindset | Nghĩa là | Keyword |
|---|---|---|
| **Goal-first** | bắt đầu từ mục tiêu và chỗ dính tiền, không từ công nghệ | 15, 16 |
| **Problem-first** | hỏi bài toán thật, có cần AI không | 06 (luật trước model sau), 16 |
| **Evidence-driven** | "xong" là có bằng chứng chạy thật, không phải lời khai | 03, 08 |
| **AI-native** | giao việc cho AI như cho đồng nghiệp, và kiểm nó | 12, 14 |

**Năm năng lực** (khung của anh):

| Năng lực | Keyword nuôi nó | Trong lò anh luyện bằng |
|---|---|---|
| Engineering Mindset | 15, 16 | vẽ lại cả hệ (15 TN3); phiếu không tên công nghệ (16 TN1) |
| Specification & Context Engineering | 02, 04, 05 | gói ngữ cảnh; hợp đồng tool; brief |
| Agentic Workflow & Harness | 12, 13, 14 | vòng agent có phanh; MCP thô; lớp cứng |
| Verification-Driven Engineering | 03, 08 | bộ kiểm số; người chấm ≠ người làm; đột biến |
| Learning & Continuous Improvement | 17 | lỗi lặp → luật → cổng |

#### 5.2.7 Bốn ô Known / Unknown

**Khung của anh.** Ví dụ cho chính anh (roadmap cũ 7.0-C, cập nhật theo những gì lò đã đo):

| Ô | Nghĩa | Ví dụ với anh |
|---|---|---|
| **Known knowns** | biết là mình biết | Go, Postgres, giao dịch, chống trùng: dùng thẳng cho C0–C7 (keyword 05) |
| **Known unknowns** | biết là mình chưa biết | agent, MCP, RAG làm sao cho đúng: chặng 3–4 |
| **Unknown knowns** | đã biết mà chưa nhận ra | "ghi đúng một lần, đọc lại sau khi ghi" chính là *deterministic tool execution* |
| **Unknown unknowns** | chưa biết là mình chưa biết | temperature 0 vẫn không tất định (01); chữ giữa ngữ cảnh bị bỏ sót (02); hook `exit 1` không chặn (14); cổng tên hãng của CI bỏ qua `docs/` (14, 5.11) |

**Ô nguy nhất là Unknown unknowns**, vì không ai đi tìm nó. Cách duy nhất làm nó nhỏ lại là **phá thử**:
- mỗi cổng phá ít nhất một lần;
- mỗi số đo lại một lần.

Ví dụ ngay trong lò hôm nay: cổng tên hãng "chắc chắn quét lab" đã được ghi trong 4 tài liệu, tới khi phá thử mới lộ ra là không.

#### 5.2.8 Chín luật luôn bật, hai chế độ, bốn bậc leo

**Chín luật luôn bật** (bản gộp §2.3), ở bước nào cũng vậy:

| # | Luật | Nguồn |
|---|---|---|
| L1 | kể đủ 1→2→3, nghe xong nhắc lại rồi mới mở nhánh; câu đã có lời đáp thì khép | 💬 TD (`lt/07:25`, `:34`); "nhắc lại" là 📝 người ghi (`lt/07:32`); bản gộp ghi thêm nguồn "OmniHub luật 3 dòng" (`nguon/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md:99`) |
| L2 | sắp đụng code đang có: điều tra chỉ đọc trước, có `file:line` | LT |
| L3 | ai báo "xong": đòi lệnh + kết cục; `rc=0` chỉ là máy có chạy | LT; luật của anh |
| L4 | ràng buộc phải nhắc trong review ⇒ xoá cả loại lỗi bằng thiết kế → lint / CI → skill | LT `lt/03:96` |
| L5 | thông tin tác giả là biến gây nhiễu: người chấm không thấy nhãn, không thấy lý lẽ, không có quyền ghi | case tự ưu ái |
| L6 | số chưa đo ghi CHƯA ĐO; tài liệu, agent cũng là lời khai | luật của anh |
| L7 | khuôn ≠ nội dung: tài liệu dài thì đo xem bao nhiêu là khuôn | tệp hiểu 3 §5, §7 |
| L8 | hai vòng là hết: cùng lớp lỗi 2 vòng / 2 bước không tăng / nhánh nền thắng ⇒ xét lại khuôn | luật của anh câu 5 |
| L9 | trạng thái nằm ở sổ / tệp, không nằm trong chat | OmniHub |

**Hai chế độ** (tệp hiểu 3 §13.2 mục 4):
- **Học:** cơ chế mình chưa làm chủ. **Người** soạn trước; AI chỉ hỏi lại, phản biện, chấm theo cơ chế. *Người chỉ duyệt bản AI soạn thì chỉ học được cách duyệt.* Lò đang ở chế độ này (`README.md` mục 1.6).
- **Thực thi** (ĐỀ XUẤT): chỉ cho cơ chế đã thoát Học, tức teach-back sạch, 2 câu chuyển giao chưa lộ, tự bắt được lỗi cài khi soát mù, ở hai lát liền.

**Bốn bậc leo** (bản gộp §2.4): một AI đúng kỷ luật → **người viết ≠ người kiểm** → rào chắn cứng → nhiều agent (mỗi agent có DB, cổng, hàng đợi riêng). Bậc trước chưa xong thì chưa lên bậc sau. LT nói về **đường cong tin cậy** (🎙 `lt/01:75`): đừng nhảy sang hàng trăm agent khi chưa kiểm được một. 📝 Việc chia thành 4 nấc là của người ghi (`lt/01:52`), và thứ tự nấc ở `lt/01:59-68` khác bản gộp: đa tác nhân ở nấc 3, rào chắn cứng ở nấc 4 (bản gộp đặt rào chắn cứng trước nhiều agent).

#### 5.2.9 Chỗ các mindset còn căng nhau: đừng ép

(bản gộp §2.5)

| Căng | Bên này | Bên kia | Cách quyết |
|---|---|---|---|
| model | video "tử huyệt": model nhỏ, một việc | model lớn + agentic khi câu nhiều bước | đo nhánh nền trên cùng câu (TN2) |
| phạm vi | "đừng dựng sẵn nền tảng" | roadmap EAIS "phạm vi rộng nhất" | đã thu lại bằng ADR-0013 (keyword 15) |
| soát khác họ model | OmniHub dùng model khác họ để soát mù | chính OmniHub ghi hiệu quả **chưa đo** | đo bằng lỗi cài sẵn trước |
| agentic RAG | có ích ở câu nhiều bước | EAIS chưa đạt cổng RAG-8 | cổng RAG-8 (keyword 12) |

Không phải mâu thuẫn nào cũng cần gộp. Ghi lại là **căng**, và cách đo để quyết, tốt hơn ép một bên thắng bằng lời.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.4: việc vặt (đổi chữ, sửa lỗi chính tả) không cần đi hết chuỗi 8 bước: luật của anh nói việc vặt đừng biến thành nghi lễ.
- 5.2.3: Q5 (người chấm độc lập) chỉ cần khi có bước chấm; việc chưa có tiêu chí chấm thì Q4 trước.
- 5.2.7: ô *unknown unknowns* không bao giờ điền đủ; chỉ thu nhỏ được bằng phá thử.
- 5.2.9: chỗ các mindset còn căng thì để căng, quyết bằng số đo, không ép gộp bằng lời.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Mindset là thái độ, đọc là có." | Mindset là **thứ tự câu hỏi** có cổng qua; đo bằng việc thật đi hết khung (TN3), không bằng việc đã đọc. |
| 2 | "Goal-first là viết mục tiêu thật hay." | Mục tiêu phải bằng **lời khách** và có **số đo**; không có tên công nghệ (TN1). |
| 3 | "Có AI rồi thì bỏ được bước Planning." | AI gỡ nút thắt Coding; nút thắt dời sang Review, Test. (`qit/14:92`, `:96`). 💡 Vì thế Planning càng cần: "Xong khi" phải trượt được (người viết suy ra, QIT không nói câu này). |
| 4 | "8 bước là 8 agent." | 8 bước là **WHAT**; ai làm là **WHO**; cơ chế là **HOW** (`lt/07:39`). |
| 5 | "Nhánh mới đạt 70 %, nhánh cũ 50 %, vậy mới tốt hơn." | Chỉ so được trên **cùng câu**. Khác câu thì có thể ngược hẳn (TN2: cùng câu thì nền 4/6, mới 3/6). |
| 6 | "Vá thêm một bước nữa là được." | 2 bước liên tiếp không tăng là tín hiệu **khuôn sai**; vá tiếp là làm hoàn hảo một việc sai (luật của anh câu 5). |
| 7 | "TD dạy giao tiếp mềm, không liên quan kỹ thuật." | Giao việc lệch ý là lỗi kỹ thuật đắt nhất: Q3. Brief 1→2→3 + nhắc lại là cổng chống nó. |
| 8 | "Khung của LT, QIT, TD hợp lại thành một bộ luật thống nhất." | Còn chỗ căng (5.2.9); ép gộp bằng lời là che mất câu cần đo. |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **15:** bức tranh cả hệ; P7 "phức tạp phải có bằng chứng", P9 "benchmark ≠ chất lượng nghiệp vụ".
  - **08:** người chấm ≠ người làm; so theo tên.
  - **14:** brief, lớp cứng.
  - **06, 11:** luật trước model sau; tiền trên câu đúng.
- **Sau:**
  - **17 Kinh nghiệm:** mỗi ca hỏng thật ứng với **câu nào bị bỏ qua** (Q1–Q5) và **bước nào** trong chuỗi 8 bước.

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Ba thí nghiệm. TN1 và TN2 biến hai cổng của khung thành máy kiểm. TN3 là việc thật của anh.

#### Thí nghiệm 1 (Go): lint phiếu việc ở bước Problem-first

- **Mục tiêu:** chặn bằng máy kiểu hỏng "bắt đầu từ công nghệ".
- **Mã:** `lab/kw16/phieu/main.go`.
  - Luật: ≤ 10 dòng; đủ 4 mục "Việc của khách", "Sai thì mất gì", "Phần không cần AI", "Không làm"; **không** tên công nghệ (danh sách đóng: rag, agent, mcp, vector, embedding, llm, jev, chatbot, prompt, rerank, kafka, redis).
  - Ba phiếu mẫu: phiếu bài dầu viết bằng lời khách; phiếu "dựng RAG và agent cho kho tài liệu"; phiếu thiếu "Phần không cần AI".
  - Test: phiếu tốt đạt; phiếu có RAG, agent bị trả lại; phiếu thiếu mục bị bắt.
- **Đoán trước:** phiếu nào qua?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): phiếu của anh bị trả ⇒ viết lại bằng lời khách trước khi sang bước sau; qua ⇒ sang Q1–Q5.
- **Lưu:** đầu ra thô vào `lab/runs/kw16-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw16/phieu | tee runs/kw16-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw16/phieu | tee -a runs/kw16-tn1.txt
  ```
- **Vế đỏ:** bỏ dòng bắt tên công nghệ. Test phải đỏ. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw16-cong-nghe`, `dotbien:kw16-dai`, `dotbien:kw16-chua-ro`.
- **Làm thêm:** viết phiếu cho việc thật của anh (TN3) và chạy lint trên nó.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
phiếu tốt                      → ĐẠT
phiếu bắt đầu từ công nghệ     → TRẢ LẠI: MƠ HỒ: mục "Sai thì mất gì" ghi "chưa rõ": cần người hỏi lại khách; MƠ HỒ: mục "Phần không cần AI" ghi "không có": cần người hỏi lại khách; MƠ HỒ: mục "Không làm" ghi "không có": cần người hỏi lại khách; có tên công nghệ "rag": chọn bài trước, chọn công nghệ sau; có tên công nghệ "agent": chọn bài trước, chọn công nghệ sau
phiếu thiếu phần không cần AI  → TRẢ LẠI: thiếu mục "Phần không cần AI"
```

Lúc viết, đột biến "bỏ bắt tên công nghệ" làm `TestBatTenCongNghe` đỏ (`rc=1`); gỡ bằng bản sao thì xanh.
</details>

<details><summary>Giải thích</summary>

- Phiếu "dựng RAG và agent" đã chọn **lời giải** trước khi nói **bài toán**. Câu "Sai thì mất gì: chưa rõ" là dấu hiệu rõ nhất: chưa biết việc dính tiền ở đâu thì chưa biết cần đúng tới đâu.
- "Phần không cần AI" là câu 5 của cổng QIT (🎙 "có khi một số cái chẳng cần ai", `qit/03:8`). Phiếu bài dầu trả lời: cộng phiếu kho, so ngưỡng, liệt kê máy đều là code thường. Đó đúng là luồng (a) của EAIS, 0 lời gọi model (keyword 15).
- Lint thô: danh sách tên công nghệ là danh sách đóng (`shortcut` trong mã). Nó không thay được người đọc phiếu; nó chặn được loại phiếu tệ nhất mà không cần ai nhớ.
</details>

#### Thí nghiệm 2 (Go): so trên cùng câu, và luật dừng vá

- **Mục tiêu:** thấy vì sao "đo không cùng câu" (gốc G3 của case thật) cho ra kết luận ngược, và biến luật dừng thành máy kiểm.
- **Mã:** `lab/kw16/khuon/main.go`. Số liệu là **minh hoạ**, không phải số của case thật.
  - Nhánh nền chạy 12 câu c01–c12. Nhánh mới chạy 10 câu: c07–c12 và 4 câu mới dễ hơn.
  - `cungCau`: chỉ so trên câu cả hai cùng chạy; dưới 20 câu thì gắn nhãn SMOKE.
  - `dungVa` trả một trong ba: **CẦN NGƯỜI XEM** khi mẫu chung < 20 câu (SMOKE, không tự kết luận); **DỪNG** khi nhánh nền thắng hoặc hoà, hoặc 2 bước liên tiếp không tăng; còn lại **VÁ TIẾP**.
  - Test: chỉ đếm câu chung; nền thắng thì dừng; 5 → 5 → 4 thì dừng, 4 → 4 → 6 thì chưa.
- **Đoán trước:** so ngây thơ, nhánh nào thắng? So cùng câu thì sao?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): so cùng câu đảo kết luận so với so ngây thơ ⇒ mọi A/B sau này chỉ so trên cùng câu; ra CẦN NGƯỜI XEM ⇒ cần ≥ 20 câu chung.
- **Lưu:** đầu ra thô vào `lab/runs/kw16-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw16/khuon | tee runs/kw16-tn2.txt
  GOTOOLCHAIN=local go test -count=1 ./kw16/khuon | tee -a runs/kw16-tn2.txt
  ```
- **Vế đỏ:** (a) cho `cungCau` đếm cả câu không chung; (b) bỏ luật 2 bước không tăng. Mỗi đột biến phải làm test đỏ. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw16-cung-cau`, `dotbien:kw16-hai-buoc`, `dotbien:kw16-smoke`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
so NGÂY THƠ (khác câu): nền 6/12 · mới 7/10
so CÙNG CÂU (6 câu [c07 c08 c09 c10 c11 c12], SMOKE): nền 4/6 · mới 3/6
luật dừng vá: CẦN NGƯỜI XEM (chỉ 6 câu chung (SMOKE): chưa đủ để kết luận nhánh nào hơn)
```

Lúc viết, cả hai đột biến đều làm test đỏ (`rc=1`), gỡ bằng bản sao thì xanh; đột biến thứ ba "bỏ nhánh SMOKE" cũng đỏ (6 câu ra DỪNG thay vì CẦN NGƯỜI XEM).
</details>

<details><summary>Giải thích</summary>

- So ngây thơ: mới 70 % so với nền 50 %, trông như thắng. Nhưng nhánh mới được chạy trên 4 câu **dễ hơn** mà nhánh nền không chạy.
- Trên 6 câu chung: nền 4, mới 3. **Nhánh nền thắng.** Kết luận đảo ngược hoàn toàn.
- 6 câu là SMOKE: không đủ để nói nhánh nào tốt hơn, chỉ đủ để nói **chưa có bằng chứng** nhánh mới tốt hơn. Vì vậy máy trả **CẦN NGƯỜI XEM**, không tự ra DỪNG. Muốn máy tự kết luận thì cần ≥ 20 câu chung và kiểm định cặp (McNemar, keyword 08).
- Luật dừng là chữ trong `~/.claude/CLAUDE.md` từ trước, mà vẫn bị vượt 5 lần (gốc G4). `dungVa` là bước đầu biến nó thành máy kiểm. Muốn nó **cứng** thì phải đặt vào script chạy A/B, để script từ chối mở bước vá mới khi `dungVa` trả DỪNG hay CẦN NGƯỜI XEM (keyword 14).
</details>

#### Thí nghiệm 3 (giấy bút): một việc thật đi hết khung

- **Mục tiêu:** AC1, AC2, AC5 trên việc của chính anh, không phải ví dụ của người viết.
- **Làm** (ghi thẳng vào `SO.md`, 30–45 phút, CHƯA ĐO):
  1. **Phiếu** ≤ 10 dòng theo TN1, chạy lint.
  2. **Q1–Q5:** mỗi câu một dòng trả lời; câu nào chưa trả lời được thì ghi "chưa biết" + cách kiểm.
  3. **Cổng 9 câu** của QIT: ✓ / ◐ / ✗ từng câu. Câu 8 (ai ký độ chính xác) phải ghi **tên một người**, hoặc "chưa có".
  4. **Chuỗi 8 bước:** mỗi bước ghi cổng qua đã có chưa. Bước nào trước đây anh nhảy qua?
  5. **4 ô Known / Unknown** cho việc này. Ô Unknown unknowns: ghi một cách **phá thử** để tìm nó.
  6. Trước bước Implementation: ghi **ca** (≥ 1 ca dương, ≥ 1 ca âm) và **thước đo** (số nào, ngưỡng nào, ai ký).
- **Gợi ý việc:** dự án RAG cũ của anh (roadmap cũ 7.9), hoặc bài báo dầu qua chat.
- **Đoán trước:** anh sẽ kẹt ở câu nào?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): cổng QIT câu 8 ghi "chưa có" ⇒ chưa đặt ngưỡng ĐẠT cho việc này; chưa có ca âm ⇒ chưa mở Implementation.
- **Lưu:** ghi thẳng vào khối của thí nghiệm trong `lab/SO.md` (đã che dữ liệu khách).
- **Vế đỏ:** không áp dụng (giấy bút). Đối chiếu thay thế: chạy lint TN1 trên phiếu của chính việc này; phiếu bị trả là vế đỏ.

<details><summary>Giải thích (mở sau khi làm)</summary>

- Hay kẹt nhất là **Q1 phần "tốt là gì"** và **cổng câu 8**: việc thật hiếm khi có người nghiệp vụ ký ngưỡng. Ghi "chưa có" là câu trả lời **đúng**; bịa một ngưỡng là sai.
- Nếu ở bước Experiment anh chưa ghi được ca âm, thì bước Implementation chưa được mở: không có ca âm thì không biết hệ có biết từ chối không (keyword 03, 10).
- So với việc gần nhất anh làm: bước nào anh từng nhảy qua? Đó là bước cần một **cổng máy** (keyword 14), không phải thêm một lời dặn.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`) và trong luật của anh

| Ý trong keyword này | Ở đâu | Vị trí | Mức |
|---|---|---|---|
| nghĩ trước khi code: mục tiêu, phạm vi, tiêu chí xong, bất biến, cách chứng minh | `CLAUDE.md` EAIS §3 | `CLAUDE.md:120` | `SOURCE_VERIFIED` |
| hỏi cho đáng: có mặc định hợp lý và đảo lại được thì tự quyết | `CLAUDE.md` §4 | `CLAUDE.md:146` | `SOURCE_VERIFIED` |
| phát triển theo lỗi: ca nghiệp vụ → lỗi → tái hiện → gốc → năng lực nhỏ nhất → test → số đo → cổng | `CLAUDE.md` §24 | `CLAUDE.md:997` | `SOURCE_VERIFIED` |
| câu hỏi cuối: "Failure cụ thể nào đang buộc EAIS phải có thứ này?" | `CLAUDE.md` §38 | `CLAUDE.md:1304` | `SOURCE_VERIFIED` |
| năng lực mặc định đóng | `CLAUDE.md` §19 | `CLAUDE.md:853` | `SOURCE_VERIFIED` |
| cổng QuânIT 9 câu | roadmap EAIS | `docs/ROADMAP-DAY-DU.md:101-109` | `SOURCE_VERIFIED` |
| khuôn bài toán, luật dừng vá | luật của anh | `~/.claude/CLAUDE.md:35`; ca trả giá `:38` | `SOURCE_VERIFIED` (luật); TN2 là `TEST_VERIFIED` cho bản mô phỏng |
| chế độ Học của lò | lò | `README.md` mục 1.6 | `DOC_CLAIM` |

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a) Hỏi số liệu** | Problem-first ra "phần không cần AI": cả luồng (a) 0 lời gọi model, S8 dựng bằng mẫu (`core/pipeline/ask.go:646`) |
| **(b) Hỏi tri thức** | Solution & Trade-offs: S4 luật trước (`intelligence/intent/intent.go:410`), model chỉ khi bật; Experiment & Verification: S9 kiểm đề xuất của model (`ask.go:832-850`) |
| **L0** đưa AI vào một việc (cổng 9 câu) | Q1, cổng 9 câu, TN1, TN3 |
| **L10** điều phối chủ dự án ↔ agent | Q3, brief, luật dừng, chế độ Học / Thực thi |

### 5.7 Mindset

- 🎙 QIT: *"có khi một số cái chẳng cần ai"* (`qit/03:8`).
- 🎙 QIT: *"anh em phải thử"* (`qit/08:48`).
- 🎙 LT: *"the best use of AI is really as a pair, like someone you're pair programming with, and not a tool to just replace the act of writing code or worse outsourcing your thinking."* (`lt/01:11`)
- 🎙 LT: *"when you don't have a verification skill, YOU are the verifier, right? You're the bottleneck…"* (`lt/02:18`)
- 💬 TD (`lt/07:25`, `:30`, `:34`): kể đủ 1 → 2 → 3; đối xử với AI như đồng nghiệp, nghe cho ra ý người kia trước; câu đã trả lời thì khép lại. 📝 Người ghi rút ra "diễn giải lại (restate) trước khi mở nhánh" (`lt/07:32`).
- 💡 Người viết: khung này không làm anh nhanh hơn ở ngày đầu. Nó làm anh **dừng sớm hơn** ở ngày thứ hai, khi đang vá sai khuôn. Trong case thật, dừng sớm 7 ngày đáng giá hơn mọi bản vá.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **cả năm**; đây là tệp đặt chúng thành thứ tự |
| chuỗi Goal-first | **cả tám bước**; Goal-first và Problem-first là trọng tâm |
| 5 năng lực | **Engineering Mindset** (chính), nối sang bốn năng lực kia |
| Known / Unknown | đây là tệp định nghĩa 4 ô; TN3 áp chúng vào việc thật |

### 5.8 Tự kiểm

**Câu 1.** Một khách nói: "tôi muốn chatbot trả lời mọi câu về sản phẩm". Viết lại thành phiếu qua được TN1, và nói câu nào trong Q1–Q5 anh **chưa** trả lời được nếu chỉ có câu nói đó.

<details><summary>Đáp án</summary>

- Phiếu phải bỏ chữ "chatbot" và viết **việc**: ai hỏi, hỏi loại câu gì, trả lời sai thì mất gì, phần nào code thường làm được (giá, tồn kho là truy vấn), phần nào không làm.
- Chỉ với câu nói đó thì chưa trả lời được:
  - **Q1**: câu nào dính tiền, "tốt" là đúng bao nhiêu %, và ai ký;
  - **Q3**: "mọi câu" là câu gì; cần hỏi lại và nhắc lại;
  - **Q4**: chưa có ca, chưa có thước đo.
- Đó đúng là kiểu hỏng của case thật: khách muốn **ý kiến chuyên môn**, mình nghe thành "trả lời từ tài liệu".
</details>

**Câu 2.** Trong chuỗi 8 bước của anh, case thật 9 ngày đã nhảy qua bước nào, và cổng qua của bước đó là gì?

<details><summary>Đáp án</summary>

- **Problem-first:** năng lực khách cần (trợ lý chuyên gia, trong hệ) không được đặt làm việc đầu tiên; cổng là phiếu bằng lời khách.
- **Solution & Trade-offs:** không có nhánh nền chạy trên cùng câu suốt 03–05/11 (G3); cổng là ≥ 2 phương án có nhánh nền.
- **Experiment & Verification:** luật dừng có mà không giữ được (G4); cổng là máy kiểm `dungVa` (TN2) đặt trong script A/B.
</details>

**Câu 3.** Review phát hiện câu trả lời của bot đúng tài liệu mà sai ý khách. Quay về bước nào của slide QIT? Vì sao không phải Coding?

<details><summary>Đáp án</summary>

- Về **Ideas** (sai bài), hay ít nhất **System design** (sai năng lực cần có). Mã làm đúng thứ được giao; thứ được giao sai.
- Sửa ở Coding là làm hoàn hảo một việc sai. Vòng lặp của QIT là quay về **đúng bước sinh lỗi** (`qit/14:84`).
</details>

**Câu 4.** Anh muốn luyện năng lực "Verification-Driven Engineering". Kể 3 thí nghiệm trong lò luyện đúng năng lực đó.

<details><summary>Đáp án</summary>

Ví dụ:
- `lab/kw03/kiemso`: bộ kiểm số, báo mơ hồ "4,000" (keyword 03);
- `lab/kw08/theoten`: so kết quả theo tên, không theo số đếm (keyword 08);
- `lab/kw15/ghep` vế đỏ: bỏ S9 thì số bịa tới người hỏi (keyword 15);
- `lab/kw16/khuon`: so trên cùng câu, SMOKE khi ít câu (keyword này).
</details>

**Câu 5.** Với chính lò luyện này, điền 4 ô Known / Unknown cho **người viết**. Ô nào đã gây lỗi thật hôm nay?

<details><summary>Đáp án</summary>

- **Unknown unknowns** đã gây lỗi: "CI quét tên hãng trên mã lab" được ghi ở 4 tài liệu và tin là thật; phá thử mới thấy cổng bỏ qua `docs/`, và có một tên hãng đã lọt vào comment (keyword 14, 5.11).
- Cách thu nhỏ ô này: phá thử mọi cổng ít nhất một lần, trước khi tin nó.
</details>

**Câu 6.** Một người nói: "TD dạy rằng phải dùng mô hình tối giản". Câu đó đúng nguồn không?

<details><summary>Đáp án</summary>

- Gần đúng, nhưng phải nói chính xác: ý thứ 3 của TD là **câu đã trả lời thì khép lại**; ghi chú của người ghi learning-with rút ra "thống nhất trên mô hình tối giản chạy được đầu–cuối trước khi mở nhánh" (`lt/07:34-35`).
- TD trong repo chỉ có **3 ý** (`lt/07:25`, `:30`, `:34`). Gán thêm cho TD là bịa nguồn, kể cả câu "diễn giải lại" ở `lt/07:32` (📝 người ghi). Đúng mức nhãn: 💬 cho 3 ý đó; 📝 cho phần người ghi rút ra (`lt/07:32`, `:35`); 💡 chỉ cho phần người viết lò tự suy ra.
</details>

### 5.9 Đọc thêm

- **Đã mở khi viết:**
  - `learning-with` @`873e975`: `quan-it/docs/02`, `03`, `04`, `08`, `14`; `lauren-tan/docs/01`, `02`, `03`, `04`, `06`, `07`;
  - bản gộp §2–§3; roadmap cũ tầng 7;
  - `CLAUDE.md` EAIS §3, §4, §19, §24, §38; `~/.claude/CLAUDE.md` câu 5.
- **Chưa mở khi viết:** tệp hiểu 2 phần §5–§7 (bản gộp đã dẫn lại); video gốc của QIT, LT (lò chỉ dùng bản ghi trong `learning-with`).

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| chuỗi 8 bước, 4 mindset, 5 năng lực, 4 ô là khung của chủ dự án | đưa trong chat 06/11, **chưa có tệp nguồn** | chủ dự án chỉ nguồn gốc, hoặc ghi vào một tệp của lò |
| cột "cổng qua" ở 5.2.4 | 💡 người viết ghép; chưa ai duyệt | chủ dự án duyệt từng cổng sau TN3 |
| khung này làm dừng sớm hơn khi vá sai khuôn | `THEORY` | đếm trên các case sau: số ngày từ "2 bước không tăng" tới khi dừng |
| `dungVa` đặt trong script A/B thì chặn được việc vượt luật | `UNKNOWN` (mới có hàm, chưa có script) | thêm vào script A/B của case tiếp theo, phá thử một lần |
| lint phiếu bắt đủ tên công nghệ | danh sách đóng 12 từ, thô | thu thập phiếu thật bị lọt, thêm từ |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw16`: `TestNguongSmoke20` (`dotbien:kw16-nguong-20`), `TestHoaThiDung` (`dotbien:kw16-hoa-dung`), `TestMucChuaRoLaMoHo` có ca "không có" (`dotbien:kw16-khong-co`).

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw16/phieu`: mục ghi hai lần là MƠ HỒ; test biên 10 dòng và mục bỏ trống (`dotbien:kw16-hai-lan`, `dotbien:kw16-bien-10`, `dotbien:kw16-muc-trong`).
- câu "đường cong tin cậy" dẫn `lt/01:52`, ghi 📝 việc chia nấc và thứ tự khác bản gộp (`lt/01:59-68`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw16/phieu`: test "Chưa rõ" viết hoa và tên công nghệ dính dấu câu (`dotbien:kw16-hoa-chua-ro`, `dotbien:kw16-dau-cau`); `kw16/khuon`: test hai bước không tăng ngay đầu dãy (`dotbien:kw16-hai-buoc-dau`).
- câu Q2 sửa (Q2 và Q5 do tệp hiểu 3 thêm, Q2 vẫn lấy từ video QIT); DoD có ô "Đoán" kèm giờ.
- còn lại (nhỏ, giữ): "agent" là từ nghiệp vụ hợp lệ mà lint không có kênh MƠ HỒ.

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- `kw16/khuon`: test đứng yên 5 → 5 → 5 (`dotbien:kw16-dung-yen`), nền thắng thì DỪNG vào bảng (`dotbien:kw16-nen-thang`); `kw16/phieu`: dòng trống cuối, mục khác ghi hai lần, thiếu mục (`dotbien:kw16-dong-cuoi`, `dotbien:kw16-hai-lan-moi-muc`, `dotbien:kw16-thieu-muc`).
- nhỏ: chú thích `kw16/khuon` không gán vế "hoặc hoà" cho CLAUDE.md.

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: nhãn SMOKE theo số câu CHUNG chưa có test → `TestSmokeTheoCauChung` (31 câu mỗi bên, 6 câu chung; `dotbien:kw16-smoke-chung`).
- nên sửa: danh sách đóng 12 từ mới có test cho "rag", "agent" → `TestMoiTenCongNgheDeuBiBat` đủ 12 từ (`dotbien:kw16-ten-llm`).
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): bỏ từng mục thì ra đúng một lỗi "thiếu mục"; mục ghi hai lần mà lần đầu bỏ trống chỉ báo "ghi hơn một lần" (`dotbien:kw16-du-4-muc`, `dotbien:kw16-hai-lan-mot-loi`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa (lỗi thật của mã): "chưa rõ." / "Chưa rõ!" / "không có." lọt lint vì so nguyên văn → bỏ dấu câu hai đầu trước khi so; test cho cả 4 mục (`TestChuaRoCoDauCauMoiMuc`, `dotbien:kw16-chua-ro-dau`; mã cũ làm 12 / 12 ca đỏ).
- để lại, ghi rõ: "2 bước liên tiếp không tăng" trong `kw16/khuon` so với **bước liền trước** (theo câu chữ của luật); so với đỉnh trước đó thì chặt hơn ([3, 6, 4, 5] sẽ dừng). Luật gốc không nói rõ; lab theo câu chữ.

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa: "câu chung" gồm cả câu nhánh mới làm sai → `TestCauChungGomCauMoiSai` (`dotbien:kw16-chung-sai`); SMOKE xét trước luật dừng → `TestSmokeXetTruocLuatDung` với điểm 3, 5, 5, 4 (`dotbien:kw16-smoke-truoc`).
- nhỏ: ý "đừng nhảy sang hàng trăm agent" nay trỏ dòng nguyên văn 🎙 `lt/01:75`, thay cho dòng ghi chú của người ghi (📝 `lt/01:52`).
- để lại: danh sách tên công nghệ so theo từ nguyên nên "agents", "LLMs" lọt (`shortcut` đã ghi).

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa: dãy "tăng rồi giảm" (5, 6, 5) là một bước không tăng mà chưa có ca → `TestTangRoiGiamChuaDung` (`dotbien:kw16-tang-roi-giam`).
- để lại: thứ tự in câu chung phụ thuộc `sort.Strings` mà không test (ngoài bảng); phiếu ghi "Gồm: tệp 2" mà §5–§7 của tệp hiểu 2 chưa mở khi viết (đã bù bằng bản gộp).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 16 của `README.md` | — |
| 06/11/2026 | tự soát: cổng 9 câu ở `qit/08:9-17` (câu 9 không có lời gốc); ý 3 của TD ở `lt/07:34-35`; bảng WHAT/WHO/HOW ở `lt/07:39-49` | người viết (SELF REVIEW) |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): câu "mô hình tối giản" gán nhầm cho TD → tách 📝 người ghi; 🎙 sai nhãn ở "Constraints" (chữ slide); "TN2 biến luật thành máy kiểm" → 2/3 vế; `dungVa` kết luận trên mẫu SMOKE → thêm CẦN NGƯỜI XEM; lint phiếu thêm MƠ HỒ cho mục "chưa rõ"/"không có"; 3 đột biến đỏ | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm ; bảng luồng thêm luồng a–d và bước S / C kèm `tệp:dòng` | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: nhãn TD: 3 ý ở `lt/07:25`, `:30`, `:34`; "restate" là 📝 người ghi (`lt/07:32`); thêm nguồn OmniHub cho L1; `qit/14:94` thành `:92`, `:96` + 💡; `CLAUDE.md:1304`; bảng nhãn có 📝. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: "nói lại 1 lần nữa" theo bản gộp; bảng nhãn trỏ README; `kw16/phieu` có test luật ≤ 10 dòng. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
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
| 10/11/2026 | soát độc lập vòng 11: KHÔNG ĐẠT; sửa lỗi vòng 11 ghi cuối 5.10 | người soát vòng 11 |
