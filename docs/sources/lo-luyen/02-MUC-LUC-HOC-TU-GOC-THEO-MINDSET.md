# 02 — Mục lục học AI từ gốc, theo mindset (PHIẾU HỌC, 05/11/2026)

> **Dành cho:** chủ dự án. Tự nhận đang kẹt ở **coding-first**; muốn học bài bản từ lõi model ra từng tầng, theo mindset của Quân IT (QIT), Lauren Tan (LT) và TD, rồi tới mức áp dụng được.
>
> **Đây là PHIẾU, không phải đáp án.**
> - Phiếu chỉ có: câu hỏi, chỗ ghi đoán, thứ tự bài, thứ tự đọc nguồn.
> - Đọc kèm tệp chính `ROADMAP-HIEU-TU-GOC-DEN-NGON.md` (xem `README.md` §1).
> - Lỡ đọc đáp án trước thì ghi "đã lộ" vào sổ, rồi xin một câu chuyển giao: cùng khái niệm, khác hình dạng (OmniHub `bases/10-PILOT-S1-WORKSHEET.md:25`).
> - Luồng roadmap EAIS: `01-LUONG-ROADMAP-EAIS.md`.
>
> **Nhãn nguồn** (đúng như `learning-with` ghi):
> - 🎙 nguyên văn (QIT: phụ đề tự động; LT: gần nguyên văn);
> - 🎬 bản ghi do model làm;
> - 📝 tóm tắt chatbot — **không trích là lời QIT**;
> - 💡 người ghi hoặc chatbot tự rút ra;
> - 📄 tài liệu công khai của LT;
> - 💬 góp ý của TD, diễn đạt lại.
> - ĐO-THỬ: nhãn của qit/07 §4 (thử thật, số của dự án).
> - Tên bước ở bảng §0.3 theo `lt/07` §3 ("Test & Behavioral Verification", "Release & Observe"); `LUONG-MINDSET.md:16` ghi gọn: Brainstorming, Test, Release.
>
> **Viết tắt:**
> - `qit/NN` = `learning-with/quan-it/docs/NN-*.md`
> - `lt/NN` = `learning-with/lauren-tan/docs/NN-*.md`
> - `LUONG` = `learning-with/LUONG-MINDSET.md`
> - `oh/NN` = `omnihub/bases/NN-*.md`
>
> **Độ phủ nguồn (máy đo):**
> - mindset: đọc trọn 77 tệp / 14.986 dòng (C5);
> - mã EAIS: đọc trọn 117/117 tệp **mã chạy, không gồm test**. Thân 1.320 hàm test mới lướt tên.
>
> **Trạng thái:** O3 hai vòng, O5 phần B (đạt, lỗi nhỏ), AU5E (06/11).

---

## 0. Trước khi học: đổi cách nghĩ

### 0.1 Bốn chuyển dịch = bốn câu tự hỏi TRƯỚC khi gõ code

> **Nguồn của các khung:**
> - Các khung "4 chuyển dịch", "5 năng lực", "4 ô Known/Unknown" và **8 bước của anh** (Goal-first → … → Continuous Learning) là khung anh mang về. Trong learning-with và OmniHub `grep` ra 0 kết quả, trừ hai cụm "Problem-first" (lt/07, qit/06) và "First principles" (skill `nguyen-ly-goc`). Cụm "Engineering Mindset" có một lần ở lt/11:376, nhưng nằm trong prompt do chatbot soạn (📝).
> - ⇒ Không gán các khung này cho QIT, LT hay TD.
> - Lưu ý: learning-with cũng có **một luồng 8 bước khác**. Đó là 🎬 slide của QIT qua bản ghi (LUONG:24). Đừng lẫn hai luồng.

| Từ coding-first sang | Câu tự hỏi trước khi gõ | Đọc mindset ở đâu |
|---|---|---|
| **Goal-first** | Việc này giải vấn đề gì, cho ai? Sai thì mất gì? Ai ký độ chính xác? | QIT 🎙 "nó đem lại giá trị gì cho người dùng" (qit/01:41) · 💡 người ghi: "câu đầu tiên luôn là…" (qit/01:45) · cổng 9 câu (qit/08) |
| **Problem-first** | Lỗi thật nằm ở **tầng nào**? Có cần AI không? | QIT 🎙 "có khi một số cái chẳng cần ai" (qit/03:8) |
| **Evidence-driven** | Lệnh nào chứng minh? Cổng nào sẽ đỏ nếu tôi sai? | LT 🎙 "YOU are the verifier" (lt/02:18) · luật luôn bật (LUONG:28) |
| **AI-native** | AI cần biết gì để làm đúng? Đã kể đủ 1→2→3 chưa? Lời dặn nào phải thành cổng máy? | TD 💬 ba góp ý (lt/07:21-36) · LT 🎙 "since LLMs predict the next token" (lt/04:13) · LT 📄 brief 5 yếu tố (lt/04:22) |

### 0.2 Bốn ô: điền **trước** khi học, điền lại **sau** mỗi tầng

| Ô | Gợi ý điền (chỉ tên chủ đề; kết luận nằm trong 00) |
|---|---|
| **Known knowns** — biết và biết mình biết | Go, Postgres, giao dịch, RLS, test, CI, idempotency |
| **Unknown knowns** — đã biết, chưa gọi đúng tên AI | idempotency key ↔ mục 2.6 · RLS ↔ mục 3.6 · cổng CI ↔ mục 5.1 · xử lý timeout ↔ mục 2.6 · prompt cache trong `answer` của anh ↔ mục 3.0 |
| **Known unknowns** — biết mình chưa biết | logits và lấy mẫu, embedding, vòng agent, MCP, decision model (Jev), hiệu chỉnh độ tin, RRF và rerank |
| **Unknown unknowns** — chủ đề mà đợt đọc 05/11 đã thấy trong mã hoặc nguồn | tên chủ đề thôi: temperature 0 · pgvector + chỉ mục gần đúng · hook khi chết · trần bước của vòng agent · Faithfulness so với Hit · độ tin so với độ đúng · cổng khi thiếu dữ liệu · timeout HTTP so với ngân sách · một con số điểm của cuộc đấu luật–Jev ở S4 (đoán trước, T4 câu 5) ⇒ **đoán kết luận từng cái**, rồi mở 00 |

### 0.3 Ba khung nối vào nhau

| 8 bước của anh | 8 bước learning-with (🎬 slide QIT, lt/07) | 5 năng lực của anh | Câu chặn ở bước này |
|---|---|---|---|
| Goal-first | 1. Ideas | Engineering Mindset | Cổng 9 câu (qit/08), câu 1 và câu 8 |
| Problem-first | 1–2. Ideas, Brainstorm | Engineering Mindset | Có nhánh nền đơn giản nhất chạy trên cùng bộ ca chưa? |
| First Principles | 2. Brainstorm | Engineering Mindset | Skill `nguyen-ly-goc`: đã viết cách đơn giản nhất TRƯỚC khi chốt chưa? |
| Solution & Trade-offs | 3. System Design | Engineering Mindset | Phần nào phải tất định? (6.1) |
| Agent Task Design | 4. Planning | Spec & Context Eng · Agentic Workflow | Brief có "Xong khi" **trượt được** chưa? (mục 4) |
| Experiment & Verification | 7. Test & Behavioral Verification | Verification-Driven | Phép phá đã đỏ chưa? |
| Implementation | 5. Coding | Agentic Workflow & Harness | Phần lõi do ai gõ? |
| *(thiếu)* **Review** | **6. Review** | Verification-Driven | ⚠️ Khung của anh **không có Review**, trong khi 🎬 bản ghi video 28/10 (không phải nguyên văn) ghi nút thắt đã dời sang Review rồi Test (qit/14 §5; LUONG:26). Nên chèn Review độc lập sau Implementation. |
| Continuous Learning | 8. Release & Observe | Learning & CI | Sửa ở tầng cao nhất chưa? |

🎬 Tám bước là **vòng lặp**: Review hay Test thấy sai thì quay về Design hoặc Planning (LUONG:24; qit/14 §4).

---

## 1. Bản đồ lõi và vệ tinh

- 📝 Slide "Satellite systems" (RAG, Router, Skills, Tools, MCPs, kèm "Recursive training") là **chatbot tả lại ảnh chụp**. Ảnh gốc không còn, và chưa chắc 100 % slide thuộc video A (qit/03:21-27).
- 🎙 QIT có nói "cái AI model nó chỉ nằm ở giữa thôi" (qit/03:5).
- Sơ đồ dưới đây là 💡 do mình vẽ.

```
                ┌──────── người ký độ chính xác / chi phí ─────────────┐
                │   ┌──── đo, cổng, vết ──────────────────┐           │
                │   │  RAG   Router   Tools   Skills   MCP │  ← vệ tinh │
                │   │   ┌── phần mềm bọc sát lõi ──┐       │           │
                │   │   │ gom ngữ cảnh · kiểm đầu ra│       │           │
                │   │   │      ┌───────────┐        │       │           │
                │   │   │      │  MODEL    │        │       │           │
                │   │   │      └───────────┘        │       │           │
                │   │   └───────────────────────────┘       │           │
                │   └───────────────────────────────────────┘           │
                └───────────────────────────────────────────────────────┘
```

| Vệ tinh | Câu cốt lõi | Tầng |
|---|---|---|
| Model | Nó trả về cái gì? Mỗi lần có giống nhau không? | T0, T1 |
| Tools | Ai chạy tool? | T2 |
| MCP | MCP thêm gì, không thêm gì? | T2.4 |
| Skills | Lời dặn khác cổng máy ở đâu? | T2.5 |
| RAG | Khi nào cần, hỏng ở đâu? | T3 |
| Router | Một quyết định cần đầu ra kiểu gì? | T4 |
| Đo / cổng | Ai chấm người chấm? | T5 |
| Kiến trúc | Đo "tốt" bằng thước nào? | T6 |

---

## 2. Đi từ lõi ra: chuỗi câu hỏi "vì sao"

**Cách làm:**
1. Ghi câu trả lời và **con số đoán** vào sổ, rồi commit.
2. Làm bài.
3. Mở `00-DANH-MUC` theo ID trong ngoặc.

**T0 — Lõi model** (bài L0.1)
1. Gửi một câu đi, ở mỗi bước model thật sự trả về cái gì? (0.2)
2. Hỏi cùng một câu 10 lần thì ra mấy đáp án khác nhau? Đặt temperature = 0 thì đoán con số đổi thế nào? (0.2, 1.5)
3. "Nhớ hội thoại" nằm trong model hay ngoài model? (1.1)
4. Vì sao model bịa? Đổi model mạnh hơn thì đoán điều gì xảy ra? (0.4)
5. Embedding đo cái gì? Đoán: "400 L" và "4.000 L" cách nhau xa hay gần? (0.5)
6. Câu hỏi này cần loại model nào, hay không cần model? (0.6)

**T1 — Gọi model** (bài L0.2, L1.1–L1.3)
1. JSON đúng khuôn có chắc là đúng không? Vì sao? (1.3)
2. Brief tốt khác brief tồi ở đâu? Đo bằng gì? (1.4)
3. Một lần chạy đúng chứng minh được gì, và không chứng minh được gì? (1.5)
4. Câu trả lời bị cắt giữa chừng thì nhận ra bằng trường nào? (1.2)

**T2 — Harness** (bài L2.1–L4.2)
1. Ai chạy tool? Phải kiểm gì trước khi chạy? (2.1)
2. Agent dừng khi nào? Ai quyết việc dừng? (2.2)
3. Chữ trong một tài liệu ra lệnh cho model thì sao? (2.3)
4. MCP thêm gì, không thêm gì? Bản spec hiện hành bắt đầu một phiên ra sao? (2.4)
5. Hook chết hoặc quá hạn thì tool có chạy không? Đoán, rồi mở mã. (2.5)
6. Mạng đứt quanh lúc COMMIT: dòng đã được ghi hay chưa? Báo người dùng thế nào? (2.6)
7. Ngữ cảnh đầy thì làm gì? (2.7)

**T3 — RAG** (bài L6.1–L6.3, L7.1)
1. Có cách nào trả lời từ tài liệu mà không cần truy hồi không? Đoán cái giá của cách đó. (3.0)
2. Lọc quyền đặt ở đâu trong chuỗi truy hồi? Đặt chỗ khác thì hỏng gì? (3.6)
3. Hai danh sách có thang điểm khác nhau thì gộp thế nào? (3.5)
4. Faithfulness cao mà Hit thấp: đoán chuyện gì đang xảy ra. (3.8)
5. Không có đoạn nào đủ tốt thì làm gì? (3.6)
6. Agentic RAG đáng tiền khi nào? (3.10)

**T4 — Quyết định: chuỗi Jev** (bài L5.1–L5.3)
1. Nếu thứ cần là một **quyết định** (route nào, có hay không), đầu ra phải có hình dạng gì?
2. Jev được nói là "deterministic". Đoán: điều đó đúng theo nghĩa nào, sai theo nghĩa nào? (Đọc qit/07 §2 **sau khi** đoán.)
3. Nếu cần kết quả lặp lại được, tính lặp lại đó đến từ đâu?
4. Độ tin 0,9 có nghĩa là đúng 90 % không? Dùng ngưỡng 0,5 có ổn không? (4.2)
5. Case study EAIS ở S4, luật đấu với Jev: **đoán số trước**. Sau đó: lỗi thật nằm ở tầng nào? (4.5)
6. Khi nào dùng luật, khi nào fine-tune một model nhỏ, khi nào dùng kiểu Jev? (4.2)

**T5 — Kiểm chứng** (bài L0.2, L7.2, L7.3)
1. Ai chấm người chấm? (5.3)
2. Agent có đổi hành vi khi biết mình đang bị chấm không? (5.1)
3. Một cổng chưa từng đỏ lần nào có phải là cổng không? (5.6)
4. Bộ ca quá ít để kết luận: cổng nên trả gì? (5.2)
5. Kiểm cái gì để biết agent làm thật? (5.4)

**T6 — Kiến trúc và chi phí**
1. Phần nào phải tất định? (6.1)
2. Đo "tốt" bằng thước nào? Kể ít nhất 2 thước và cái giá của mỗi thước. (6.2)
3. Phụ thuộc chậm và phụ thuộc chết: cái nào nguy hơn, vì sao? (6.1)
4. Một năng lực mới được mở khi nào? (6.3)
5. Ai ký độ chính xác? Ký ở mức nào? (6.6)

**Cuối mỗi bài, 4 câu:**
- 💡 góc QIT (theo LUONG §0, câu do người ghi đặt): đúng bài toán chưa?
- 💡 góc TD (câu do người ghi đặt, lt/07:14): hai bên hiểu giống nhau chưa?
- 💡 góc LT (theo LUONG §0, câu do người ghi đặt): chứng minh bằng gì?
- EAIS: nó nằm ở tầng nào?

---

## 3. Mindset: đọc nguồn theo thứ tự này

Phiếu chỉ ghi **đọc gì, khi nào**. Ý tóm tắt từng người nằm ở `00-DANH-MUC` T7.

**Bước 0, trước khi trích bất kỳ ai:**
- `qit/09`: các ý hay bị gán nhầm cho QIT.
- `learning-with/README.md`: bảng nhãn.

| Đọc khi bắt đầu | Nguồn | Nhãn chủ đạo |
|---|---|---|
| T0 | qit/01 (AI chỉ là tech stack), qit/02 (bốn vấn đề lõi) | 🎙 |
| T1 | lt/04 (brief), lt/07 §2 (ba góp ý của TD) | 🎙 📄 💬 |
| T2 | qit/03 (phần mềm quanh model), lt/03 (kiến trúc cho agent), lt/01 (đường cong tin cậy) | 🎙 (slide trong qit/03 là 📝) |
| T3 | qit/03, qit/04 (use case) | 🎙 + 📝 (từ ca thứ 5 trở đi) |
| T4 | qit/07 (Jev) | 🎙 + ĐO-THỬ |
| T5 | lt/02 (verification), lt/06 (evals), lt/08 (điều không nên làm) | 🎙 💡 |
| T6 | qit/05 (rủi ro), qit/06 (nguyên tắc), qit/14 (kỹ sư thời AI) | 📝 💡 🎬 |
| Cách build dự án | qit/08 (cổng 9 câu), lt/04 (pstack), lt/07 §6 (2 ví dụ), LUONG | 🎙 💡 |
| Không phải QIT | qit/11–13 | diễn giả khách |

---

## 4. Cách học (theo OmniHub; đây là nguồn duy nhất cho định nghĩa "đã hiểu")

**Sáu nhịp, không đảo thứ tự** (skill `hoc-cung-toi:27-29`):
1. Bắt đoán: "cái gì vỡ trước? cho một con số".
2. Lộ mindset: viết lại câu đang giải bằng ngôn ngữ nghiệp vụ.
3. Ba bậc cùng một bài, mỗi bậc kèm "nó vỡ khi nào".
4. **Cơ chế tầng dưới**: trang 8 KB, fsync, khoá, gói mạng. Không giải thích bằng tính từ.
5. Vế phải ĐỎ: "gỡ cái gì ra thì phép thử phải đỏ?"
6. Một câu mang đi, không có tên công nghệ.

**"Đã hiểu" một cơ chế** = đủ ba điều **một lần** (oh/12:292-293):
- (a) giảng lại không còn lỗi cơ chế;
- (b) trả lời đúng 2 câu chuyển giao chưa lộ;
- (c) **tự bắt được lỗi do người khác cài**, khi soát mù.

Đủ ở **hai lát liền** thì cơ chế đó **thoát Chế độ Học** (QD-09, còn CHỜ chủ dự án).

**Hai phán quyết tách nhau** (oh/12:20):
- LEARNING_APPROVED: theo định nghĩa trên.
- ENGINEERING_VERIFIED: bài do `kiem` ký và phép phá ra đỏ.

Một bài **ĐẠT** trong con số tiến độ = ENGINEERING_VERIFIED. Một bài không thay được cho việc "đã hiểu".

**Brief** (oh/12:185-199):
- kể đủ 1 → 2 → 3;
- "Xong khi" là một phép thử **trượt được**;
- tối đa 15 dòng `[GIẢ ĐỊNH của OmniHub]`;
- tối đa 3 câu hỏi chặn;
- AI nhắc lại brief trước khi làm.

**Chế độ Học:** AI không soạn hộ Bước 1–4 (oh/12:104).

**Luật thêm:**
- Đoán đúng hết thì **nâng độ khó** (`hoc-cung-toi:78`).
- Sổ học có giờ: giờ ghi đoán phải đứng trước giờ chấm, kèm cột "ai bắt được".

---

## 5. Thứ tự bài (chi tiết ở `bao-cao-agent/O1-chuong-trinh-lo-luyen-doc-lap.md`)

**Buổi 0** (45 phút, O1 §4.2):
- dựng thư mục lò;
- **10 phút** không tài liệu, không AI: viết các con số đoán cho L0.1 rồi commit. Đây là mốc gốc để đo tiến bộ.

| Bài | Nội dung |
|---|---|
| L0.1 | Gọi LLM thô bằng Go |
| L0.2 | Tự viết thước đo `kiem` |
| L1 | Đúng khuôn so với đúng nghĩa |
| L2 | Tool calling, thực thi tất định |
| L3 | Vòng agent |
| L4 | MCP |
| L5 | Quyết định, ngưỡng, routing |
| L6 | RAG |
| L7 | Agentic, verification |
| L8 | Cổng đóng |

**Một con số tiến độ:** số bài ĐẠT / 20.

---

## 6. Cảnh báo khuôn: đọc trước khi mở thêm vòng tài liệu

- **OmniHub đã trả giá:** 14 vòng "AI viết → audit → AI viết", 12.093 dòng tài liệu, 0 tệp `.go` (oh/12:240-241; số của a31/05 do OmniHub ghi, OmniHub chưa tự đếm lại).
- **Lò này, đo lúc viết bản sửa:** xem dòng lệnh ở cuối tệp. `opensource/lo-luyen-ai` chưa tồn tại; 0 tệp `.go`.
- **ĐỀ XUẤT** (cổng G2 của OmniHub): không mở vòng đọc hay audit mới khi sổ học chưa có thêm một dòng **ĐÃ CHẠY**.
- ⇒ **Việc kế tiếp là Buổi 0 + L0.1.** "Hiểu 100 %" chỉ đo được bằng bài tự làm và tự phá.

> Lệnh đo (nay chạy với `docs/sources/lo-luyen/`; `notes/lo-luyen` là symlink nên phải có `/` ở cuối): `find docs/sources/lo-luyen -name "*.md" | wc -l` · `… | xargs cat | wc -l` · `find … -name "*.go" | wc -l`. Kết quả (ảnh chụp lúc 22:11 05/11): notes/lo-luyen có 33 tệp md / 9144 dòng; tệp .go = 0. (Lần đo trước lúc 18:54: 24 tệp, 0 `.go`; con số tăng theo mỗi vòng tài liệu.)
