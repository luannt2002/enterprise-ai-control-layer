# Lò luyện EAIS: một roadmap, 17 keyword, đập EAIS ra để hiểu từng mảnh rồi ghép lại thành luồng

> **Dành cho:** chủ dự án, backend Go/Postgres, tới giờ mới dùng AI qua prompt.
> **Tệp này là cửa vào duy nhất của lò.** Mọi thứ khác chỉ là:
> - phần sâu: `keyword/`;
> - bài làm: `lab/`;
> - nhật ký: `log/`;
> - tư liệu gốc: `nguon/`.
>
> **Bắt đầu ngay:** mục 1.5, chặng 1 → phiếu 01 → [`keyword/01-LLM.md`](keyword/01-LLM.md).
> **Cập nhật:** 10/11/2026. Mã EAIS dẫn theo commit `f24c0e9`.

---

## 0. Trả lời thẳng

| Câu hỏi | Trả lời |
|---|---|
| Bao nhiêu keyword? | **17**: 14 keyword khái niệm và 3 keyword ghép (15 EAIS ghép lại · 16 Mindset build · 17 Kinh nghiệm). |
| Hiểu cái nào trước? | Theo **thứ tự đập EAIS**, 5 chặng (mục 1.5):<br>1. **lõi model** (01–04);<br>2. **vỏ tất định** bọc quanh model (05–08), là toàn bộ luồng hỏi số liệu và luồng lệnh, 0 lời gọi model sinh câu (vế tri thức của câu HYBRID có thể nhúng khi bật, mục 1.2);<br>3. **luồng tri thức**, nơi model đi vào, và **tiền** (09–11);<br>4. **vùng EAIS cố ý đóng** và cách build bằng agent (12–14);<br>5. **ghép lại** (15–17).<br>Số keyword chính là thứ tự đọc. |
| Mỗi keyword trông thế nào? | **Một phiếu** ở mục 2, theo khuôn: 1 User story · 2 Pre-condition · 3 Acceptance criteria · 4 Definition of Done · 5 Description (Request & Spec) · 5.1 Diagram.<br>Thêm **một tệp sâu** `keyword/NN-*.md` cùng khuôn: lý thuyết tới cơ chế, thí nghiệm chạy thật, chỗ trong mã EAIS, mindset, câu tự kiểm. |
| Học và làm thế nào? | Mỗi chặng: **hiểu** các keyword → **làm** bài ghép vào `lab/core/` (anh tự gõ) → có thêm **một mảnh** của luồng EAIS. Nhịp học một keyword: mục 1.6. |
| Những gì anh đã đưa nằm ở đâu? | 3 tệp hiểu, mindset QIT / TD / LT, kiến thức, luồng EAIS, kinh nghiệm: mỗi thứ nằm ở **đúng một** keyword (mục 1.7 và mục 4). |
| Đang ở đâu? | Tệp sâu 01–17 **ĐÃ VIẾT**. Soát độc lập vòng 11 (10/11): **6/17 ĐẠT** (02, 05, 06, 08, 11, 12), 0 lỗi chặn; đã sửa hết lỗi vòng 11. Thước ĐẠT như 6.1 (bảng luật đóng). Ngưỡng ≥ 12/17 trước 11/11 không đạt được trong hạn. Lịch sử từng vòng: mục 5.11 của mỗi tệp và `log/NHAT-KY.md`. **Bước kế:** chờ anh chọn (ĐỀ XUẤT ở `log/NHAT-KY.md`, mục vòng 11); song song anh làm được **Buổi 0** (`lab/04-ROADMAP-LAB.md` §3).<br>Bài lab: chưa làm bài nào. |

---

## 1. Đập EAIS: từ bức tranh tới thứ tự hiểu

### 1.1 Bức tranh gốc: lõi model + vệ tinh, và lớp slide không vẽ

```text
                 [MCPs]     [RAG]     [Router]
                      \       |       /
                       [  AI model  ]          lõi: đoán token. 3 tử huyệt (video QIT): không tất định · bịa · tốn compute
                      /               \
                 [Tools]           [Skills]
  ════ lớp KIỂM bao ngoài: code tất định, S9 kiểm, người chấm ≠ người làm ════
       slide không vẽ lớp này; EAIS sống nhờ nó
```

| Thành phần | Nhiệm vụ | Nằm ở đâu trong EAIS (`f24c0e9`) | Keyword |
|---|---|---|---|
| **AI model** (lõi) | đọc, hiểu, viết câu; chỉ **đề xuất** | S8 nhánh tri thức (`core/pipeline/ask.go:792`); S4 viết lại câu, nếu bật; nhúng và xếp lại khi bật truy hồi lai, ở S6 và cả ở S4 khi có dò (`cmd/eais/app.go:200`, `:206`; chi tiết ở keyword 15, 5.2.2) | 01–04, 09, 10 |
| "Recursive training" | model ở lõi tốt dần | **không có** trong EAIS: trọng số đóng băng khi dùng; train là đường cuối | 01, mục 5 |
| **Tools** | làm việc thật: tra số, tính, ghi phiếu | S6 truy vấn nguồn sự thật (`ask.go:496`); lệnh C0–C7 | 05 |
| **Router** | chọn đường cho câu hỏi | S4 luật (`ask.go:144`), S5 route (`ask.go:191`) | 06 |
| **RAG** | đưa đúng đoạn tài liệu, đúng quyền, vào cửa sổ | nhánh tri thức S6–S9 (`ask.go:676`) | 09, 10 |
| **Skills** | gói chỉ dẫn, nạp khi cần | phía **build** EAIS bằng Claude Code (luồng L10) | 14 |
| **MCPs** | ổ cắm chuẩn để host tìm và gọi tool | **chưa có**: cổng MCP đóng (`CLAUDE.md` §19) | 13 |
| *slide không vẽ:* **Agent** | vòng lặp điều khiển model và tool | route AGENT, TOOL, DIRECT_LLM chưa cài: pack khai thì bị chặn lúc nạp (`intelligence/intent/intent.go:204-208`); lưới thứ hai lúc chạy ở `core/pipeline/ask.go:321` | 12 |
| *slide không vẽ:* **Kiểm** | bắt câu sai trước khi giao | S9, S10, C7 | 03, 08 |
| *slide không vẽ:* **Quyền, tiền** | không rò dữ liệu, không đốt tiền | S1, S6, C1, C4; mọi bước | 07, 11 |

### 1.2 Bốn luồng đầu–cuối của EAIS, và keyword để hiểu từng bước

Nguồn: tệp hiểu EAIS §9.1 (mục 1.7).

| Luồng | Đi qua | Lời gọi model | Keyword |
|---|---|---|---|
| **(a) Hỏi số liệu** | S0 → S10, S6 truy vấn qua RLS, S8 dựng câu bằng **mẫu**, S9 kiểm số | **0** (câu HYBRID: vế tri thức có thể nhúng, xếp lại ở S6; S8 vẫn không model, `cmd/eais/app.go:596`) | 01 (vì sao không cho model nói số), 03, 05, 06, 07, 08 |
| **(b) Hỏi tri thức (RAG)** | S0 → S5 như (a); S6 truy xuất **lọc quyền trước khi chấm**; S7 giữ đoạn đủ ý; S8 model viết = đề xuất; S9 kiểm | 0 mặc định; bật đủ thì tới 4 vai: viết lại câu hỏi (S4), nhúng và xếp lại (S6, và S4 khi dò), viết câu (S8) (`cmd/eais/app.go:139`, `:154`, `:200`, `:206`; keyword 15) | 02, 09, 10, 01, 03, 08 |
| **(c) Lệnh ghi** | C0 → C7: tenant từ token, quyền, chống trùng, ghi **một** giao dịch, **đọc lại** mới báo DONE | **0** | 05, 07, 08 |
| **(d) Nạp dữ liệu** | đọc csv / xlsx / json / pdf → quan sát, hoặc **cách ly có lý do** → chống trùng → thay dữ liệu tenant trong **một** giao dịch → nhúng vector nếu bật | 0 (nhúng nếu bật) | 03, 05, 07, 09, 10 |

**Cả bốn luồng mặc định 0 lời gọi model** ((b) chỉ gọi khi pack và biến môi trường cùng bật; (d) chỉ nhúng khi bật; (a) chỉ ở vế tri thức của câu HYBRID). Vì vậy sau lõi model, phải hiểu **vỏ tất định** trước (chặng 2), rồi mới tới RAG (chặng 3).

### 1.3 Một câu hỏi đi qua EAIS, từng bước

Mã: `core/pipeline/ask.go` ở `f24c0e9`; số sau dấu `:` là dòng.

```text
 BƯỚC          VIỆC                                                          KEYWORD
 S0 ACCEPT     kiểm đầu vào: rỗng, quá dài, thiếu mã                   :117   04
 S1 TENANT     tenant lấy từ người đã xác thực, KHÔNG từ thân yêu cầu  :121   07
 S2 NORMALIZE  chuẩn hoá chữ, số ("4k", "4.000", "bốn nghìn"), đơn vị  :133   03
 S3 RESOLVE    nhận thực thể (máy, kho...) từ dữ liệu                  :137   03
 S4 INTENT     LUẬT trước; model: viết lại câu / dò dự phòng, nếu bật  :144   06, 02
 S5 ROUTE      chọn đường + kiểm quyền, phạm vi                        :191   06, 07
                │
   ┌────────────┼───────────────────────┬────────────────────────┐
   ▼            ▼                       ▼                        ▼
 hỏi lại :252   từ chối / người :276    SỐ LIỆU :280             TRI THỨC :301
 S6            truy vấn nguồn sự thật  :496  05     truy xuất, lọc tenant + ACL  :708  09 10 07
 S7            gói bằng chứng          :509  02     chỉ giữ đoạn đủ ý            :754  02 10
 S8            dựng câu bằng MẪU,      :646  11     MODEL viết câu = đề xuất     :786  01 04 11
               KHÔNG gọi model
 S9            kiểm số, ràng 6 chiều   :658  03 08  kiểm số, mã, lượng (03: 5.6) :812  03 08
 S10 RESPOND   giao, hoặc từ chối có lý do; ghi vết                    :359   03, 08

 Model chỉ có ở 3 bước, đều tắt mặc định (bật theo pack + biến môi trường): S4 viết lại câu, và mọi lần dò ở S4 (dự phòng S4,
 lớp viết lại dò độ phủ) nhúng câu hỏi, xếp lại khi bật truy hồi lai · S6 nhánh tri thức nhúng câu hỏi, xếp lại · S8 nhánh tri thức viết câu. Cộng nhúng đoạn lúc nạp (luồng d). Còn lại là code tất định (keyword 15, 5.2.2).
```

### 1.4 Một lệnh ghi đi qua EAIS

Mã: `execution/commands/pipeline.go` ở `f24c0e9`.

```text
 C0 accept → C1 tenant (từ token) → C2 understand (Phase 1 bỏ qua, pipeline.go:407) → C3 params → C4 permission
   → C4b ledger (chống trùng) → C5 rules → C6 write (đúng một lần; mất mạng sau COMMIT = UNKNOWN) → C7 verify (đọc lại)
 keyword: 05 cả chuỗi · 07 ở C1, C4 · 08 ở C7 (đọc lại là bằng chứng) · 12 khi chuỗi này chạy trong vòng lặp
```

### 1.5 Thứ tự hiểu: 5 chặng, mỗi chặng thêm một mảnh

- Bài lab ở [`lab/04-ROADMAP-LAB.md`](lab/04-ROADMAP-LAB.md).
- Đáp án ở `lab/04-DAP-AN-LAB.md`: bài nào ĐẠT mới mở.
- Sổ ở `lab/SO.md`.

**Lưu ý tên:** **bài** lab ghi `bài L0.1`; **luồng** EAIS ghi `luồng L2`. Đây là hai hệ mã khác nhau.

| Chặng | Hiểu (keyword) | Vì sao ở chỗ này | Rồi làm (bài ghép vào `core/`) | Mảnh có được |
|---|---|---|---|---|
| **1 Lõi model** | 01 LLM · 02 Context window · 03 Hallucination · 04 API / messages | mọi vỏ của EAIS sinh ra để rào 3 tử huyệt của lõi | Buổi 0 → L0.1 gọi model thô → L0.2 thước đo `kiem` → L1.1 trích số: luật đấu model → L1.2 con số do ai sinh → L1.3 ngữ cảnh và brief | lời gọi model **tin được**, thước đo, bộ kiểm số, gói ngữ cảnh: S7, S8, S9 thô |
| **2 Vỏ tất định** | 05 Tool calling · 06 Router / Jev · 07 Multi-tenant & an ninh · 08 Eval / Verification | là toàn bộ luồng (a), (c): 0 lời gọi model sinh câu (vế tri thức của câu HYBRID ở (a) có thể nhúng khi bật, mục 1.2); luồng (d) không gọi model sinh câu, chỉ gọi bên nhúng nếu bật | L2.1 tool calling tự viết → L2.2 ghi đúng một lần → L2.3 chữ từ ngoài vào, chữ rời máy → L5.1 ý định: luật đấu model → L5.2 ngưỡng ba vùng → L7.2 người chấm có đáng tin | S1, S4, S5, S6, S9 và C0 → C7 |
| **3 Tri thức và tiền** | 09 Embedding · 10 RAG · 11 Compute-aware | luồng (b), chỗ model thật sự vào hệ, và giá của nó | L6.1 nạp, cắt, truy hồi có quyền, biết im → L6.2 mỗi ý có đoạn đỡ → L5.3 routing và tiền theo vai | nhánh tri thức S6 → S9; tiền trên mỗi câu đúng |
| **4 Vùng đóng và cách build** | 12 Agent · 13 MCP · 14 Skills & Harness | EAIS cố ý đóng agent và MCP; phải hiểu **vì sao đóng**, và cách build EAIS bằng agent có cổng | L3.1 vòng agent tự viết → L3.2 vết là bằng chứng → L4.1 MCP thô bằng Go → L4.2 cắm vào Claude Code + Skills → L7.1 agentic RAG đấu pipeline → L7.3 agent có tool ghi, chấm theo kết cục | vòng agent có trần; ổ cắm MCP; harness có cổng cứng (luồng L4, L10) |
| **5 Ghép lại** | 15 EAIS ghép lại · 16 Mindset build · 17 Kinh nghiệm | vẽ lại cả hệ, nghĩ trước khi build, rút luật từ ca hỏng | bài cuối (mục 3) | cả hệ |

### 1.6 Học một keyword thế nào (Chế độ Học)

Nguồn: tệp 3 §13.2 và §13.6, skill `hoc-cung-toi` của OmniHub.

**Sáu nhịp, không đảo thứ tự:**
1. **Đoán:** đọc phiếu ở mục 2, viết đoán vào `lab/SO.md` kèm giờ, rồi commit.
2. **Đọc** tệp sâu tới mục 5.4.
3. **Tự làm** thí nghiệm ở mục 5.5 và bài ghép của chặng.
4. **Bị chấm theo cơ chế:** đúng kết luận mà sai cơ chế là **chưa đạt**.
5. **Vế đỏ:** phá thử, thấy test đỏ.
6. **Câu mang đi:** viết một câu không có tên công nghệ nào.

**Luật:**
- AI không viết hộ phần lõi.
- AI không khen.
- Lỡ thấy đáp án thì ghi "đã lộ".
- Trạng thái học nằm ở sổ, không nằm trong chat.

### 1.7 Ba tệp hiểu anh đã bảo viết: rút ra gì, vào keyword nào

| Tệp | Rút ra | Vào keyword |
|---|---|---|
| **1. EAIS: lịch sử + toàn bộ luồng** (`~/application/notes/eais/z-luannt-eais-lich-su-phat-trien-0511.md`, @`f24c0e9`) | Năm chặng: sinh ra từ bài dầu 4k (lõi tất định, model chỉ diễn đạt) → nở ra "phạm vi rộng nhất" → thu lại (ADR-0013) → áp cho tenant thật → vấp **G1–G4**.<br>Có **4 luồng a–d**.<br>Trạng thái thật: L4 WORKFLOW, L5 EVENT có 0 mã; MVP 0/5 khối đạt (năm khối M1–M5 ở `docs/ROADMAP-DAY-DU.md:309` @`f24c0e9`; con số 0/5 lấy từ tệp hiểu EAIS dòng 147, `DOC_CLAIM`); chưa có xác thực thật. | 15, 17; bảng 1.2 |
| **2. learning-with** (`nguon/learning-with/z-luannt-learning-with-hieu-toan-bo-0511.md`, @`19b49fe`) | Ba người, ba câu gốc:<br>- **QIT**: đúng bài toán chưa, có khi chẳng cần AI;<br>- **TD** (repo ghi "một anh đi trước"): hai bên cùng một bức tranh chưa, kể đủ 1→2→3;<br>- **LT**: verification, rào chắn cứng.<br>Luồng 8 bước. | 16; LT nuôi 08, 14 |
| **3. Video QIT "tử huyệt LLM" + research + OmniHub + case study** (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md`) | - 3 tử huyệt; mindset M1–M9;<br>- **7 cấp tất định** (khuôn ≠ phép tính ≠ đúng nghĩa);<br>- máy trạng thái số liệu;<br>- 7 chủ đề là 7 khâu của **một vòng**;<br>- cách làm việc với AI: Học / Thực thi, brief ≤ 15 dòng, soát mù;<br>- LLM ưu ái bài của chính nó khi chấm. | 01, 03, 05, 06, 08, 10, 11, 13, 14, 16, 17 |
| **Bản gộp** (`nguon/learning-with/z-luannt-00-muc-luc-va-luong-mindset-hop-nhat-0511.md`) | 5 câu gốc **Q1–Q5**, 9 luật luôn bật, 8 bước kèm bài học EAIS | 16 |

**Mindset dẫn đường cho cả lộ trình: 5 câu gốc** (bản gộp §2.1). Hỏi trước mọi keyword:

| Câu | Từ ai | Keyword trả lời |
|---|---|---|
| **Q1** Đúng bài toán chưa? Có cần AI không? | QIT | 06, 10, 11, 12, 13, 15, 16, 17 |
| **Q2** Phần nào là lõi tất định, phần nào để model ở rìa? | QIT, video "tử huyệt" | 01–07, 09, 10, 12, 13, 15, 16 |
| **Q3** Hai bên đã thấy cùng một bức tranh chưa? | TD | 14, 16 |
| **Q4** Hệ có tự làm đúng và chứng minh bằng chạy thật không? | LT | 07, 08, 10, 12, 14, 16, 17 |
| **Q5** Người chấm có thật độc lập không? | case study tự ưu ái | 08, 14, 16, 17 |

(Cột cuối gộp dòng "Khung của anh" ở 5.7 của từng tệp; tệp 16 đi qua cả năm câu.)

---

## 2. Phiếu 17 keyword

Mỗi phiếu là **đặc tả** của tệp sâu cùng số. Chi tiết, thí nghiệm và đáp án nằm trong tệp sâu.

**Điều kiện chung cho mọi phiếu:**
- máy có Go: `go version` ≥ 1.22;
- subllm sống (chỉ cần cho phiếu có thí nghiệm subllm: 01–06, 08, 10–12): `curl -s "$LO_SUBLLM_URL/healthz"` trả `ok`;
- đã đạt các phiếu ghi ở Pre-condition.

### Chặng 1: Lõi model

#### 01 · LLM: một hàm đoán token kế tiếp, chạy lặp để sinh chữ
Tệp sâu: [`keyword/01-LLM.md`](keyword/01-LLM.md) · Thí nghiệm: `lab/kw01` · Bài ghép: đoán (a), (b), (d) của L0.1 · **ĐÃ VIẾT**

1. **User story.** Là backend dev đưa AI vào EAIS, tôi muốn hiểu model sinh chữ thế nào từ bên trong, để tự quyết phần nào giao cho model, phần nào code giữ, và giải thích bằng cơ chế vì sao "hỏi 100 lần ra 100 kết quả".
2. **Pre-condition.** Không cần keyword nào trước. Cần có Go, và subllm cho TN2, TN5.
3. **Acceptance criteria.** Anh nói được, bằng cơ chế:
   - AC1: số token tiếng Việt / tiếng Anh chênh nhau tuỳ kho học của tokenizer, và đo được;
   - AC2: temperature đổi độ chênh, không đổi thứ hạng;
   - AC3: giả mã vòng sinh đủ 5 phần (logits, softmax, bốc, nối, dừng);
   - AC4: "temperature 0 là tất định" sai ở 2 chỗ, và tất định ≠ đúng;
   - AC5: chat nhiều không làm model học: trọng số đóng băng khi dùng;
   - AC6: chia vai cho câu hỏi doanh thu: code lấy số, model viết câu, code kiểm số;
   - AC7: kho toàn câu đúng vẫn sinh ra câu sai.
4. **DoD.** Đạt AC1–AC7 · chạy TN1–TN6, lưu `lab/runs/kw01-*` · ghi giờ đọc thật vào `lab/SO.md`.
5. **Description.**
   - **Request:** hiểu model như một hàm.
   - **Gồm:** token, embedding table, attention, softmax, temperature, lấy mẫu, vòng sinh, 3 chặng huấn luyện, tử huyệt "không tất định".
   - **Không gồm:** toán đạo hàm, tự huấn luyện model.
   - **5.1 Diagram:**
     ```text
     chữ → token → [model: logits] → softmax(T) → bốc 1 token → nối vào → lặp tới stop / length
     ```

#### 02 · Context window: model chỉ thấy những gì nằm trong cửa sổ của một lượt
Tệp sâu: [`keyword/02-CONTEXT-WINDOW.md`](keyword/02-CONTEXT-WINDOW.md) · Thí nghiệm: `lab/kw02` · Bài ghép: L1.3 · **ĐÃ VIẾT**

1. **User story.** Là người dựng bot hỏi đáp, tôi muốn hiểu model thấy gì trong một lượt và vì sao cửa sổ có trần, để quyết đưa bao nhiêu đoạn tài liệu, giữ hội thoại thế nào, và mỗi lượt tốn bao nhiêu.
2. **Pre-condition.** Đạt 01.
3. **Acceptance criteria.**
   - AC1: trừ đúng ngân sách cửa sổ, kể cả phần chừa cho câu trả lời;
   - AC2: gửi lại toàn bộ hội thoại thì tổng token tăng theo n²;
   - AC3: 4 cách giữ hội thoại, và mỗi cách mất gì;
   - AC4: ngữ cảnh dài hơn không tốt hơn;
   - AC5: in ngữ cảnh đã gửi ra để chẩn đoán;
   - AC6: phần cố định đặt lên đầu, vì cache khớp tiền tố; và 3 điều kiện để cache thật sự xảy ra (độ dài tối thiểu, hạn sống, đo trong `usage`);
   - AC7: 3 chỗ giới hạn ngữ cảnh trong EAIS.
4. **DoD.** Đạt AC1–AC7 · chạy TN1–TN4 (TN2, TN3 là SMOKE) · ghi sổ.
5. **Description.**
   - **Request:** thiết kế phần "đưa gì cho model".
   - **Gồm:** trần cửa sổ, tiền n², bỏ sót ở giữa, nhiễu, cache tiền tố, context engineering.
   - **Không gồm:** cách huấn luyện model có cửa sổ dài.
   - **5.1 Diagram:**
     ```text
     [chỉ dẫn hệ thống | lịch sử | đoạn tài liệu | câu hỏi | chừa cho câu trả lời]  ≤ N token
       cố định ──────────────────────────────► đổi mỗi lượt   (cache khớp phần đầu)
     ```

#### 03 · Hallucination: model sinh câu nghe hợp lý nhưng sai, và nói rất tự tin
Tệp sâu: [`keyword/03-HALLUCINATION.md`](keyword/03-HALLUCINATION.md) · Thí nghiệm: `lab/kw03` · Bài ghép: L1.2 · **ĐÃ VIẾT**

1. **User story.** Là người chịu trách nhiệm khi bot nói ra con số dính tiền, tôi muốn hiểu vì sao model sai mà vẫn tự tin, có những kiểu sai nào, và bắt từng kiểu bằng code ra sao, để không giao con số chưa kiểm.
2. **Pre-condition.** Đạt 01, 02.
3. **Acceptance criteria.**
   - AC1: ≥ 4 nguyên nhân bịa, nói từ cơ chế;
   - AC2: gọi đúng tên 8 kiểu bịa;
   - AC3: model tự nói "chắc chắn" không phải bằng chứng;
   - AC4: bộ kiểm số lọt ≥ 2 kiểu;
   - AC5: 3 tầng chống bịa, và tầng nào bắt buộc;
   - AC6: tiền đề sai phải chặn bằng code trước model; nói được EAIS chặn tới đâu (từ chối hay hỏi lại ở S4 / S5; câu tri thức có tiền đề sai vẫn tới model);
   - AC7: 5 bộ kiểm của S9 trong EAIS;
   - AC8: xếp một con số theo nguồn thẩm quyền (giao dịch · định mức · tính ra · người báo · model sinh); nói EAIS hiện **chặn cả định mức** lấy từ tài liệu ở hai chốt: S9 (`knowledge.go:329-348`) và, với câu hỏi đòi lượng nghiệp vụ, trước truy xuất (`ask.go:700`); đó là câu hỏi thiết kế đang chờ quyết.
4. **DoD.** Đạt AC1–AC8 · chạy TN1–TN4 (TN2–TN4 là SMOKE); `go test` của `kiemso` xanh và có đột biến đỏ · ghi sổ.
5. **Description.**
   - **Request:** biết bộ kiểm của mình bắt được gì, lọt gì.
   - **Gồm:** 8 kiểu bịa, 3 tầng chống, biết im, đo bằng ca âm, và kiểu gán nhầm bằng chứng (M3, video QIT).
   - **Không gồm:** cách sửa model.
   - **5.1 Diagram:**
     ```text
     trước khi sinh: dữ liệu đúng, thực thể có thật → lúc sinh: chỉ dẫn, khuôn → SAU khi sinh: code kiểm (bắt buộc)
     ```

#### 04 · API / messages: gọi model là một lời gọi HTTP không trạng thái
Tệp sâu: [`keyword/04-API-MESSAGES.md`](keyword/04-API-MESSAGES.md) · Thí nghiệm: `lab/kw04` · Bài ghép: Buổi 0, L0.1, L0.2, L1.1 · **ĐÃ VIẾT**

1. **User story.** Là người sắp viết lớp gọi model trong một dịch vụ Go, tôi muốn hiểu trọn một lời gọi, để viết nó cẩn thận như mọi lời gọi tới bên thứ ba khác.
2. **Pre-condition.** Đạt 01–03.
3. **Acceptance criteria.**
   - AC1: 4 trường phải kiểm trong phản hồi;
   - AC2: server không nhớ gì, kéo theo hệ quả về tiền và về an ninh;
   - AC3: chia mã lỗi thành nhóm thử lại và nhóm không thử lại;
   - AC4: trần chờ thật của EAIS;
   - AC5: đúng khuôn ≠ đúng nghĩa;
   - AC6: tính p^k;
   - AC7: stream đổi gì, không đổi gì.
4. **DoD.** Đạt AC1–AC7 · chạy TN1–TN5 · Buổi 0, L0.1, L0.2, L1.1 đều ĐẠT · ghi sổ.
5. **Description.**
   - **Request:** một lớp gọi model tin được.
   - **Gồm:** messages, đọc phản hồi, stream, thử lại có trần, 3 tầng trần thời gian, khuôn ≠ nghĩa, p^k.
   - **Không gồm:** SDK của từng hãng.
   - **5.1 Diagram:**
     ```text
     client giữ lịch sử ─► POST messages ─► model ─► {content, finish_reason, usage}
        429 / 5xx / quá giờ → thử lại có trần · 4xx khác → không thử · length → không dùng câu
     ```

### Chặng 2: Vỏ tất định (luồng a, c, d: 0 lời gọi model)

#### 05 · Tool calling: model chỉ đề nghị, code mới chạy
Tệp sâu: [`keyword/05-TOOL-CALLING.md`](keyword/05-TOOL-CALLING.md) · Thí nghiệm: `lab/kw05` · Bài ghép: L2.1, L2.2 · **ĐÃ VIẾT**

1. **User story.** Là người muốn bot làm việc thật (tra số, tạo phiếu), tôi muốn hiểu "model gọi tool" thật ra là gì và ai kiểm, để model không bao giờ là bên quyết định quyền, tenant hay số lần ghi.
2. **Pre-condition.** Đạt 01–04. Bài L2.2 cần một Postgres dùng một lần: **hỏi chủ dự án trước**.
3. **Acceptance criteria.**
   - AC1: model sinh chữ theo khuôn, phần mềm mới là bên chạy;
   - AC2: đủ chuỗi cổng, đúng thứ tự;
   - AC3: mất mạng sau COMMIT thì kết cục là UNKNOWN;
   - AC4: injection nằm trong kết quả tool thì **code** chặn;
   - AC5: chấm được một danh sách tool;
   - AC6: khi nào không cần model chọn tool;
   - AC7: các bước C0 → C7 + C4b trong mã.
4. **DoD.** Đạt AC1–AC7 · chạy TN1–TN4 · L2.1, L2.2 ĐẠT · ghi sổ.
5. **Description.**
   - **Request:** đường đi từ "model đề nghị" tới "dữ liệu đổi".
   - **Gồm:** chuỗi cổng, khoá chống trùng, UNKNOWN, đọc lại, và 3 lớp của "thực thi tool tất định": đúng khuôn · thực thi bền · idempotent (tệp 3 §12.3).
   - **Không gồm:** agent nhiều vòng (12).
   - **5.1 Diagram:** chuỗi C0 → C7 ở mục 1.4.

#### 06 · Router / Jev: luật trước, model sau, có ngưỡng
Tệp sâu: [`keyword/06-ROUTER-JEV.md`](keyword/06-ROUTER-JEV.md) · Thí nghiệm: `lab/kw06` · Bài ghép: L5.1, L5.2 · **ĐÃ VIẾT**

1. **User story.** Là người phải quyết mỗi câu hỏi đi đường nào, tôi muốn hiểu khi nào dùng luật, khi nào dùng model, và Jev ra đời để giải bài gì, để route tin được mà không đốt tiền.
2. **Pre-condition.** Đạt 01, 04, 05.
3. **Acceptance criteria.**
   - AC1: S4 của EAIS là luật tất định; model (lớp viết lại, nếu bật) chỉ chạy khi luật không nhận ra câu, hoặc khi câu tri thức có lượt trước (`hoi_thoai.go:74-87`). Chỉ đúng chỗ trong mã.
   - AC2: phân biệt **7 cấp tất định** (tệp 3 §5.2): khuôn · bộ giải mã · tính toán · ngữ nghĩa · bằng chứng · chính sách · vận hành. Structured output và Jev chỉ cho **cấp khuôn**.
   - AC3: Jev là model quyết định, chọn nhãn trong một danh sách đóng, nên luôn ra **nhãn hợp lệ**, nhưng **vẫn không tất định**: cùng một câu, điểm dao động 0,43–0,53, lật qua ngưỡng 0,5 (tệp 3 K1). Phần tất định thật nằm ở code bọc quanh.
   - AC4: EAIS đã đo ở S4 và **chưa dùng Jev** (NO_JEV_NOW: dò chỉ mục 23/30, Jev 24/30; tệp 3 K2, số của EAIS, chưa chạy lại). Nói được vì sao chưa thắng cổng.
   - AC5: ngưỡng ba vùng (làm / hỏi lại hay chuyển người / từ chối); ngưỡng lấy từ đo.
   - AC6: đo router theo **đường**; luôn có nhánh nền đơn giản nhất chạy trên cùng bộ câu.
4. **DoD.** Đạt AC1–AC6 · L5.1, L5.2 ĐẠT · ghi sổ.
5. **Description.**
   - **Request:** quyết định có kiểm soát.
   - **Gồm:** mục 4.1–4.3 và 4.5 roadmap cũ (4.4 ở phiếu 11), các đường route của EAIS, câu hỏi gốc của anh "100 lần ra 100 kết quả thì Jev giúp gì".
   - **Không gồm:** model routing theo tiền (11), tự huấn luyện model quyết định (mục 5).
   - **5.1 Diagram:**
     ```text
     câu → LUẬT nhận ra? ─ có ─► route
                 │ không
                 ▼
          model / Jev cho điểm ─► cao: làm · giữa: hỏi lại · thấp: từ chối ─► code kiểm lại luật
     ```

#### 07 · Multi-tenant & an ninh: tenant từ token, quyền trước khi chấm
Tệp sâu: [`keyword/07-MULTI-TENANT-AN-NINH.md`](keyword/07-MULTI-TENANT-AN-NINH.md) · Thí nghiệm: `lab/kw07` · Bài ghép: L2.3 · **ĐÃ VIẾT**

1. **User story.** Là người cho nhiều doanh nghiệp dùng chung một hệ, tôi muốn hiểu dữ liệu rò sang nhau ở đâu, để không bao giờ để model hay request quyết định tenant và quyền.
2. **Pre-condition.** Đạt 05, 06. Thí nghiệm 4 cần một Postgres dùng một lần: **hỏi chủ dự án trước**.
3. **Acceptance criteria.**
   - AC1: tenant lấy từ người đã xác thực (S1 `ask.go:121`; test `TestRequestTypesHaveNoTenantField`).
   - AC2: RLS của Postgres làm gì, không làm gì.
   - AC3: lọc ACL **trước** khi chấm điểm và trước khi đưa vào ngữ cảnh.
   - AC4: khoá chỉ nằm trong `.env`, không vào log, không vào argv.
   - AC5: dữ liệu nào rời máy sang bên thứ ba, và phải báo trước.
   - AC6: chữ từ ngoài vào (tài liệu, kết quả tool, mô tả tool) là **dữ liệu**, không phải lệnh.
4. **DoD.** Đạt AC1–AC6 · mỗi ranh giới có test cho phép **và** test từ chối · L2.3 ĐẠT.
5. **Description.**
   - **Request:** ranh giới không phụ thuộc model.
   - **Gồm:** mục 6.4 roadmap cũ, bảng mối đe doạ (tệp 3 §5.10).
   - **Không gồm:** kiểm thử xâm nhập hệ thật.
   - **5.1 Diagram:**
     ```text
     token → tenant + vai ─► mọi truy vấn kèm tenant (RLS) ─► lọc ACL ─► mới tới chấm điểm / model
     ```

#### 08 · Eval / Verification: chấm bằng code, chấm kết cục, người chấm khác người làm
Tệp sâu: [`keyword/08-EVAL-VERIFICATION.md`](keyword/08-EVAL-VERIFICATION.md) · Thí nghiệm: `lab/kw08` · Bài ghép: L7.2 (L0.2 đã làm ở chặng 1) · **ĐÃ VIẾT**

1. **User story.** Là người phải ký "bot đủ tốt để giao khách", tôi muốn một thước đo không tự lừa mình, để biết mỗi thay đổi làm tốt lên hay xấu đi.
2. **Pre-condition.** Đạt 03, 04, 05, 06.
3. **Acceptance criteria.**
   - AC1: bộ câu chấm bằng code, có ca âm; so từng câu **theo tên**.
   - AC2: chấm **kết cục** (trạng thái đọc lại), không chấm lời khai. Hai ca mẫu từ video QIT: agent lấy CI/CD của người khác làm bằng chứng vì "gần giờ"; agent gửi thông báo tới danh sách rỗng rồi báo xong.
   - AC3: pass@k khác pass^k; tính 0,75³ ≈ 0,42; nói vì sao bot trực tiếp với khách phải dùng pass^k.
   - AC4: người chấm ≠ người làm. LLM ưu ái bài của chính nó (arXiv 2404.13076), và nặng nhất **đúng ở ca nó làm sai** (tệp 3 §14). Nên: soát mù, không kèm lý lẽ người làm, người chấm không có quyền ghi.
   - AC5: chuỗi bằng chứng ràng đúng đối tượng bằng ID, không ràng bằng "gần giờ"; verdict có 4 trạng thái: VERIFIED / UNVERIFIED / CONTRADICTED / INCONCLUSIVE.
   - AC6: phá thử thước đo bằng đột biến: thước phải đỏ.
4. **DoD.** Đạt AC1–AC6 · L7.2 ĐẠT · ghi sổ.
5. **Description.**
   - **Request:** thước đo đáng tin.
   - **Gồm:** mục 5.1–5.6 roadmap cũ, agent verification, evidence-based workflow (tệp 3 §12.2, §12.6, §14).
   - **Không gồm:** bảng xếp hạng benchmark công khai.
   - **5.1 Diagram:**
     ```text
     bộ câu (có ca âm, băm trước) → chạy k lần → code chấm kết cục từng câu → so theo tên với bản nền
     người chấm: phiên riêng, mù tác giả, chỉ đọc → ĐẠT / KHÔNG ĐẠT
     ```

### Chặng 3: Tri thức và tiền (luồng b)

#### 09 · Embedding: chữ thành vector, đo giống nhau, không đo đúng sai
Tệp sâu: [`keyword/09-EMBEDDING.md`](keyword/09-EMBEDDING.md) · Thí nghiệm: `lab/kw09` · Bài ghép: L6.1 (phần truy hồi) · **ĐÃ VIẾT**

1. **User story.** Là người sắp làm tìm kiếm tài liệu, tôi muốn hiểu embedding đo cái gì, để không dùng "gần nghĩa" thay cho "đúng".
2. **Pre-condition.** Đạt 01, 02.
3. **Acceptance criteria.**
   - AC1: embedding là vector số; câu gần nghĩa cho vector gần nhau.
   - AC2: tự tính cosine bằng Go.
   - AC3: giống ≠ đúng: "tiêu 40 lít" và "tiêu 400 lít" rất gần nhau; câu phủ định, năm khác nhau cũng gần.
   - AC4: đổi model embedding thì phải nhúng lại toàn bộ kho.
   - AC5: subllm không có embedding, nên lab dùng vector tự chế; vector thật là **bên thứ ba**, phải báo trước;
   - AC6: cache ngữ nghĩa: phần phải khớp tuyệt đối (tenant, con số, kỳ, phạm vi quyền) nằm trong khoá.
4. **DoD.** Đạt AC1–AC6 · chạy thí nghiệm 1–3, test xanh, đột biến đỏ · ghi sổ.
5. **Description.**
   - **Request:** biết vector tìm được gì, bỏ sót gì.
   - **Gồm:** vector, cosine, so với tìm theo từ khoá, chi phí nhúng lại.
   - **Không gồm:** huấn luyện model embedding.
   - **5.1 Diagram:**
     ```text
     "máy 03 tiêu bao nhiêu dầu" → [model embedding] → [0.12, -0.40, ...]
     cosine cao = GẦN NGHĨA, không phải ĐÚNG
     ```

#### 10 · RAG: đúng đoạn, đúng quyền, vào cửa sổ, rồi kiểm từng ý
Tệp sâu: [`keyword/10-RAG.md`](keyword/10-RAG.md) · Thí nghiệm: `lab/kw10` · Bài ghép: L6.1, L6.2 (L7.1 ở chặng 4) · **ĐÃ VIẾT**

1. **User story.** Là người đã làm bot RAG mà không hiểu vì sao nó trượt, tôi muốn hiểu từng khâu RAG và khâu nào hay hỏng, để sửa đúng tầng thay vì đổi model.
2. **Pre-condition.** Đạt 02, 03, 07, 08, 09.
3. **Acceptance criteria.**
   - AC1: khi nào **không** cần RAG.
   - AC2: vẽ đủ đường nạp → cắt → chỉ mục → truy hồi → lọc quyền **trước** → gói → sinh → kiểm trích dẫn.
   - AC3: tự tính RRF.
   - AC4: biết im khi không đủ đoạn.
   - AC5: mỗi ý trong câu trả lời có đoạn đỡ; có trích dẫn ≠ trích dẫn đỡ được câu.
   - AC6: tách 3 tầng lỗi: không tìm thấy · tìm thấy mà không lọt vào ngữ cảnh · có trong ngữ cảnh mà vẫn trả lời sai. Mỗi tầng một chỉ số (Recall@K…).
   - AC7: 7 giai đoạn từ RAG thuần tới **agentic RAG**; agentic chỉ đáng dùng khi thắng đường đơn giản trên câu nhiều bước.
4. **DoD.** Đạt AC1–AC7 · L6.1, L6.2 ĐẠT · ghi sổ.
5. **Description.**
   - **Request:** RAG như một năng lực có đo, không phải "nhét tài liệu vào prompt".
   - **Gồm:** mục 3.0–3.10 roadmap cũ, retrieval engineering, agentic RAG.
   - **Nguồn:**
     - arXiv **2501.09136** (anh gửi; đã mở trang tóm tắt 06/11);
     - tệp 3 §5.6, §12.1, §12.5;
     - `~/application/notes/eais/z-luannt-eais-agentic-rag-*-0511.md`.
   - **Không gồm:** lai và xếp lại nâng cao (mục 5).
   - **5.1 Diagram:**
     ```text
     tài liệu → cắt → chỉ mục ──► truy hồi (từ khoá + vector, RRF) → LỌC tenant + ACL → giữ đoạn đủ ý
       → model viết (đề xuất) → kiểm mã nguồn, số, lượng lấy từ tài liệu (chủ thể chỉ khi pack khai `exclusive_subjects`) → giao / im
     ```

#### 11 · Compute-aware: tiền trên mỗi câu đúng, không trên mỗi lời gọi
Tệp sâu: [`keyword/11-COMPUTE-AWARE.md`](keyword/11-COMPUTE-AWARE.md) · Thí nghiệm: `lab/kw11` · Bài ghép: L5.3 · **ĐÃ VIẾT**

1. **User story.** Là người trả tiền model và chịu độ trễ, tôi muốn biết tiền và thời gian đi đâu, để chọn kiến trúc rẻ mà vẫn đúng.
2. **Pre-condition.** Đạt 02, 04, 06.
3. **Acceptance criteria.**
   - AC1: tiền trên mỗi câu **đúng đã kiểm** (tính cả vòng sửa và người duyệt).
   - AC2: độ trễ chia thành prefill và decode; T = hàng đợi + prefill + decode + truyền + kiểm + thử lại.
   - AC3: cache tiền tố: ghi đắt hơn, đọc rẻ hơn nhiều. Prompt ngắn hơn ngưỡng thì **không được cache mà không báo lỗi**, nên phải đo cache hit thật (tệp 3 §12.7). Semantic cache có thể trúng nhầm câu phủ định, năm, tenant (tệp 3 §5.8).
   - AC4: specialized model routing: model nhỏ làm một việc hẹp; câu khó mới chi thêm; route số liệu không gọi model (S8 `core/pipeline/ask.go:647`).
   - AC5: tử huyệt compute (video QIT). Chạy phân tán chỉ khi nút thắt đã đo được; mặc định tập trung;
   - AC6: trần mỗi lượt và mỗi ngày (lời gọi, token, tiền, giây); đếm cả lời gọi lỗi; báo cáo A/B có cột tiền / câu đúng.
4. **DoD.** Đạt AC1–AC6 · bảng tiền tính từ `usage` của lần chạy thật · L5.3 ĐẠT.
5. **Description.**
   - **Request:** kiến trúc biết giá.
   - **Gồm:** mục 6.2 roadmap cũ, compute-aware architecture.
   - **Không gồm:** giá cụ thể của từng hãng (để trong `.env`).
   - **5.1 Diagram:**
     ```text
     mỗi bước: cần model không? → không: code (0 đồng) · có: model nhỏ nhất đạt ngưỡng → cache → đo tiền / câu đúng
     ```

### Chặng 4: Vùng EAIS cố ý đóng, và cách build bằng agent

#### 12 · Agent: tool calling chạy trong vòng lặp, và code giữ cái phanh
Tệp sâu: [`keyword/12-AGENT.md`](keyword/12-AGENT.md) · Thí nghiệm: `lab/kw12` · Bài ghép: L3.1, L3.2, L7.1, L7.3 · **ĐÃ VIẾT**

1. **User story.** Là người được rủ "cho bot tự làm nhiều bước", tôi muốn hiểu agent là vòng lặp gì, ai dừng nó, sai chồng sai ra sao, để biết vì sao EAIS đang đóng agent và khi nào mới đáng mở.
2. **Pre-condition.** Đạt 05, 08; có tool đã qua cổng từ L2.
3. **Acceptance criteria.**
   - AC1: vẽ vòng agent; cái phanh do **code** giữ: số bước, thời gian, token, số lời gọi tool, tiền; lỗi lặp thì ngắt.
   - AC2: tính độ đúng sau k bước bằng p^k.
   - AC3: so agent với pipeline cố định trên cùng việc: số lời gọi, tiền, độ trễ, tỉ lệ đúng.
   - AC4: lời agent nói "đã xong" là lời khai; vết từng bước cộng đọc lại mới là bằng chứng.
   - AC5: trong EAIS, route AGENT chưa nối: pack khai nó thì không nạp được (`intent.go:204-208`), `ask.go:318-321` là lưới thứ hai; quy trình thuộc code (`CLAUDE.md` §15); agent mở khi có ca chứng minh (§19);
   - AC6: giữ vòng sạch: ngữ cảnh đầy dần, mỗi lời gọi một kết quả, `finish_reason` bất thường thì không chạy tool, không tự sửa tham số hỏng của tool ghi.
4. **DoD.** Đạt AC1–AC6 · L3.1, L3.2, L7.1, L7.3 ĐẠT.
5. **Description.**
   - **Request:** biết khi nào dùng, khi nào không dùng agent.
   - **Gồm:** mục 2.2, 2.7 roadmap cũ, Agent Verification phía vòng lặp.
   - **Không gồm:** nhiều agent phối hợp (mục 5).
   - **5.1 Diagram:**
     ```text
     việc → [model] → đề nghị tool? ─ không ─► câu trả lời → kiểm
               ▲           │ có
               └─ kết quả ◄┴─ code: cổng → chạy
     phanh do code giữ: bước ≤ N · giờ ≤ T · tiền ≤ B
     ```

#### 13 · MCP: ổ cắm chuẩn để host tìm và gọi tool của server
Tệp sâu: [`keyword/13-MCP.md`](keyword/13-MCP.md) · Thí nghiệm: `lab/kw13` · Bài ghép: L4.1 · **ĐÃ VIẾT**

1. **User story.** Là người nghe "phải có MCP", tôi muốn hiểu MCP thêm gì và **không** thêm gì, để chỉ dùng khi có nhiều bên cùng cần một bộ tool.
2. **Pre-condition.** Đạt 05, 12; đã đọc 07 mục 5.2.2, 5.2.7.
3. **Acceptance criteria.**
   - AC1: MCP là **giao thức** host ↔ client ↔ server (tools / resources / prompts), không phải model, không phải RAG.
   - AC2: bản spec mới (2026-07-28) **không trạng thái**: `server/discover` thay bước bắt tay; transport là stdio và Streamable HTTP. SDK Python v2 đổi cách import, nên tutorial cũ chép nguyên sẽ gãy (tệp 3 K6, K7; mở trang gốc 05/11). Đọc spec trước khi gõ.
   - AC3: MCP không đổi bản chất tool calling (keyword 05): model vẫn chỉ đề nghị, host vẫn chạy, kết quả vẫn là dữ liệu; MCP chỉ chuẩn hoá cách tìm và gọi.
   - AC4: MCP không thêm an toàn. Ở biên tool phải có: quyền ở backend, `tenant_id` gắn phía server, mặc định chỉ đọc, lỗi có kiểu, khoá idempotency. Kết quả tool là dữ liệu, không phải lệnh.
   - AC5: trong EAIS, cổng MCP đóng (`CLAUDE.md` §19); nói được điều kiện để mở.
   - AC6: đọc được từng gói tin của một server MCP tự viết bằng Go.
4. **DoD.** Đạt AC1–AC6 · L4.1 ĐẠT.
5. **Description.**
   - **Request:** biết MCP là ống nối, không phải trí tuệ.
   - **Gồm:** mục 2.4 roadmap cũ, tệp 3 §5.5.
   - **Không gồm:** danh mục server MCP có sẵn.
   - **5.1 Diagram:**
     ```text
     host (Claude Code) ⇄ JSON-RPC ⇄ server MCP của anh ⇄ dữ liệu
       khám phá: "có tool gì" · gọi: "chạy tool X với tham số Y" · server tự kiểm quyền
     ```

#### 14 · Skills & Harness: Claude Code là phần mềm bọc quanh model
Tệp sâu: [`keyword/14-SKILLS-HARNESS.md`](keyword/14-SKILLS-HARNESS.md) · Thí nghiệm: `lab/kw14` · Bài ghép: L4.2 (và Buổi 0 bước 3) · **ĐÃ VIẾT**

1. **User story.** Là người build EAIS bằng agent AI, tôi muốn hiểu phần mềm bọc model làm gì, để đặt luật ở lớp **cứng** chứ không chỉ dặn bằng chữ.
2. **Pre-condition.** Đạt 05, 12, 13.
3. **Acceptance criteria.**
   - AC1: harness = vòng agent + tool + quyền + ngữ cảnh; model chỉ là một phần.
   - AC2: 5 lớp chắn của LT: **Codebase, CI** (cứng) — **Rules, Skills, Bot review** (mềm). Mỗi lần người phải chặn một ràng buộc bằng comment review là code smell ⇒ xoá cả loại lỗi bằng lint hoặc CI (tệp 2 §4.2).
   - AC3: skill nạp khi nào; skill là ngữ cảnh, không phải code.
   - AC4: tự phá cổng `deny Edit(/core/**)` và hook PreToolUse, ghi lại cách nào lọt.
   - AC5: giao việc cho agent bằng brief ≤ 15 dòng có "Xong khi" là một phép thử **trượt được**. Năm yếu tố của LT: Goal · Done check · Proof · Known context · Real constraints.
   - AC6: lỗi agent lặp lại thì sửa ở tầng cao nhất (nói lại → luật / skill → lint / CI / hook); người chấm là phiên **không có quyền sửa**, chọn lúc tạo phiên chứ không dặn bằng chữ.
4. **DoD.** Đạt AC1–AC6 · L4.2 ĐẠT · 3 phép phá của Buổi 0 có trong sổ.
5. **Description.**
   - **Request:** điều khiển agent build bằng cổng thật.
   - **Gồm:** mục 2.5 roadmap cũ, luồng L10.
   - **Không gồm:** so sánh các công cụ agent khác.
   - **5.1 Diagram:**
     ```text
     lời dặn (mềm) ─► model có thể bỏ qua
     deny / hook / CI / server (cứng) ─► chặn bằng máy, phải phá thử ≥ 1 lần
     ```

### Chặng 5: Ghép lại

#### 15 · EAIS ghép lại: lõi tất định bọc quanh phần xác suất
Tệp sâu: [`keyword/15-EAIS-GHEP-LAI.md`](keyword/15-EAIS-GHEP-LAI.md) · Thí nghiệm: `lab/kw15` · Bài ghép: bài cuối · **ĐÃ VIẾT**

1. **User story.** Là chủ dự án EAIS, tôi muốn thấy 14 keyword lắp thành một hệ, để nói được mỗi luồng đang ở đâu và bước tiếp theo nên làm gì.
2. **Pre-condition.** Đạt 01–14.
3. **Acceptance criteria.**
   - AC1: vẽ lại 4 luồng a–d, S0 → S10, C0 → C7, không nhìn tài liệu.
   - AC2: đánh dấu chỗ model **có thể** xuất hiện và chỗ **không bao giờ**.
   - AC3: kể 5 chặng lịch sử EAIS (tệp 1) và nói vì sao chặng "thu lại" là đúng.
   - AC4: nói mỗi luồng L0–L10 hiện có gì, đích là gì. Ví dụ: L4 WORKFLOW và L5 EVENT có 0 mã; MVP 0/5 khối.
   - AC5: giải thích P1–P10 và cổng năng lực đóng bằng ca thật; nói ai ký độ chính xác.
4. **DoD.** Đạt AC1–AC5 · bản vẽ tay chụp vào sổ.
5. **Description.**
   - **Request:** một bức tranh của cả hệ.
   - **Gồm:**
     - mục 6.1, 6.3, 6.5, 6.6 roadmap cũ;
     - tệp 1;
     - `nguon/01-LUONG-ROADMAP-EAIS.md`.
   - **Không gồm:** chi tiết tenant thật.
   - **5.1 Diagram:** mục 1.2, 1.3, 1.4 của tệp này, vẽ lại bằng tay.

#### 16 · Mindset build: nghĩ như QIT, TD, LT trước khi gõ
Tệp sâu: [`keyword/16-MINDSET-BUILD.md`](keyword/16-MINDSET-BUILD.md) · Thí nghiệm: `lab/kw16` · Bài ghép: bài cuối · **ĐÃ VIẾT**

1. **User story.** Là người từng build theo kiểu "code trước, hiểu sau", tôi muốn có cách nghĩ của người làm AI thực chiến, để chọn đúng bài toán trước khi chọn công nghệ.
2. **Pre-condition.** Đạt 15.
3. **Acceptance criteria.**
   - AC1: với một việc thật, trả lời đủ Q1–Q5 (mục 1.7) và cổng 9 câu của QIT.
   - AC2: đi đủ chuỗi anh đưa: **Goal-first → Problem-first → First Principles → Solution & Trade-offs → Agent Task Design → Experiment & Verification → Implementation → Continuous Learning**. Mỗi bước ứng với keyword:
     - First Principles: 01–04;
     - Trade-offs: 06, 11;
     - Agent Task Design: 12, 14;
     - Verification: 08;
     - Learning: 17.
   - AC3: đặt việc vào luồng 8 bước của slide QIT (Ideas → Brainstorming → System design → Planning → Coding → Review → Test → Release). Đây là **vòng lặp**: sai thì quay về đúng bước sinh lỗi.
   - AC4: nói 4 mindset (coding-first → goal-first, problem-first, evidence-driven, AI-native) và 5 năng lực, mỗi năng lực chỉ ra keyword nuôi nó:
     - Engineering Mindset: 15, 16;
     - Specification & Context Engineering: 02, 04, 05;
     - Agentic Workflow & Harness: 12, 13, 14;
     - Verification-Driven Engineering: 03, 08;
     - Learning & Continuous Improvement: 17.
   - AC5: chia việc vào 4 ô Known / Unknown.
   - AC6: nói cách QIT, TD, LT nghĩ, mỗi ý có nguồn `qit/NN:dòng`, `lt/NN:dòng`. TD hiện chỉ có 3 ý (💬 `lt/07:25`, `:30`, `:34`; các dòng 📝 xen giữa là của người ghi).
4. **DoD.** Đạt AC1–AC6 · một việc thật đi hết khung, ghi sổ.
5. **Description.**
   - **Request:** khung nghĩ dùng được.
   - **Gồm:**
     - mục 7.0–7.8 roadmap cũ;
     - tệp 2;
     - bản gộp §2: 9 luật luôn bật, chế độ Học / Thực thi, 4 bậc leo.
   - **Không gồm:** tóm tắt video không liên quan tới build.
   - **5.1 Diagram:**
     ```text
     việc thật → Q1–Q5 → Goal-first … Continuous Learning → năng lực nào → Known / Unknown → ca + thước đo trước khi code
     ```

#### 17 · Kinh nghiệm: các ca hỏng thật
Tệp sâu: [`keyword/17-KINH-NGHIEM.md`](keyword/17-KINH-NGHIEM.md) · Thí nghiệm: `lab/kw17` · Bài ghép: bài cuối · **ĐÃ VIẾT**

1. **User story.** Là người đã trả giá bằng thời gian và tiền, tôi muốn mỗi lần hỏng thành một bài học có tên, để lần sau chặn được bằng cổng.
2. **Pre-condition.** Đạt 15, 16.
3. **Acceptance criteria.**
   - AC1: với mỗi ca, nói đủ 5 ý, kèm nguồn:
     - chuyện gì xảy ra;
     - tầng hỏng (danh sách P10, hay trục quy trình: làm qua loa, tự chấm bài, đi lạc việc, sai khuôn bài toán);
     - keyword liên quan;
     - cổng nào lẽ ra phải chặn;
     - bài học.

   Các ca:
   - **G1–G4 của EAIS** (tệp 1 §5.3):
     - lời giải làm ngoài hệ và không đưa về;
     - năng lực khách cần bị xếp sau các bước tinh chỉnh;
     - đo không cùng câu;
     - luật "2 vòng" có mà không giữ được;
   - **gán nhầm bằng chứng** CI/CD và **"xong" ảo** (video QIT);
   - **người chấm có quyền ghi** 14/76 lượt, **kèm lý lẽ người làm** 9/76 lượt (tệp 3 §14.5);
   - **vòng tài liệu**: 14 vòng "AI viết → audit → AI viết", 0 tệp mã (tệp 3 §13.2, mục 11);
   - **10 lỗi của bot RAG cũ** (`nguon/00-DANH-MUC-HIEU-TU-GOC.md` §E);
   - **tối ưu nhầm tầng** (Postgres rảnh, nghẽn ở Go);
   - ba ca của chính lò, thêm lúc viết tệp 17: **lò viết nhanh hơn người đọc**, **lạc đề trong lò**, **cổng tên hãng không quét lab**.
   - AC2: phân biệt tầng hỏng của **sản phẩm** (P10) với tầng hỏng của **quy trình** (làm qua loa, tự chấm bài, đi lạc việc, sai khuôn bài toán).
   - AC3: mỗi ca nói lớp đang giữ (chữ / luật / skill) và lớp nên tới (lint / CI / routine, `~/.claude/CLAUDE.md:19`): sửa ở tầng cao nhất.
   - AC4: phá thử một cổng mình đang tin trước khi dựa vào nó.
   - AC5: đo sản lượng bằng người hiểu, không bằng số dòng (dòng tài liệu so với dòng sổ học);
   - AC6: sổ ca không có tên khách thật, không mã sản phẩm của khách.

4. **DoD.** Mỗi ca đủ 5 ý + nguồn · đạt AC1–AC6 · không có tên khách thật.
5. **Description.**
   - **Request:** kinh nghiệm thành luật.
   - **Gồm:** mục 7.9 roadmap cũ.
   - **Không gồm:** dữ liệu khách.
   - **5.1 Diagram:**
     ```text
     ca hỏng → tầng (P10) → keyword → cổng thiếu → luật / test / skill mới
     ```

---

## 3. Đích của cả lộ trình

- [ ] **Hiểu (01–14):** mỗi phiếu đạt mọi AC, tích đủ DoD, có giờ đọc thật.
- [ ] **Làm:** 20 bài lab ĐẠT. Con số tiến độ là số bài ĐẠT / 20.
- [ ] **Ghép (15):** vẽ lại 4 luồng, đánh dấu chỗ có model.
- [ ] **Nghĩ (16) và rút kinh nghiệm (17).**
- [ ] **Bài cuối:** chọn bài báo dầu qua Zalo, hoặc dự án RAG cũ của anh. Đi đủ:
  1. Q1–Q5 và cổng 9 câu;
  2. chuỗi Goal-first;
  3. thiết kế theo S0–S10;
  4. nhánh nền;
  5. bộ câu có ca âm;
  6. đo pass^k;
  7. soát mù;
  8. người ký ngưỡng;
  9. kết luận ĐẠT / TRƯỢT / CHƯA ĐỦ DỮ LIỆU.
- [ ] **Dạy lại:** chọn ngẫu nhiên một keyword 01–14, giảng 10 phút bằng cơ chế, không nhìn tài liệu.

---

## 4. Bảng phủ: không sót, không lặp

| Nguồn anh đưa | Vào keyword |
|---|---|
| Roadmap cũ Tầng 0 (0.1, 0.2, 0.6 · 0.3 · 0.4 · 0.5) | 01 · 02 · 03 (0.4 chia đôi: phần "đóng băng" ở 01, phần "vì sao bịa" ở 03) · 09 |
| Tầng 1 (1.1, 1.2, 1.3, 1.5 · 1.4) | 04 · 02 |
| Tầng 2 (2.1, 2.3, 2.6 · 2.2, 2.7 · 2.4 · 2.5) | 05 · 12 · 13 · 14 |
| Tầng 3 RAG (3.0–3.10) | 10 |
| Tầng 4 quyết định (4.1–4.3, 4.5; 4.4 ở 11) | 06 |
| Tầng 5 kiểm chứng (5.1–5.6) | 08 |
| Tầng 6 (6.1, 6.3, 6.5, 6.6 · 6.2 · 6.4) | 15 · 11 · 07 |
| Tầng 7 (7.0–7.8 · 7.9) | 16 · 17 |
| "Hỏi 100 lần ra 100 kết quả" · Jev | 01 · 06 |
| Deterministic tool execution | 05 |
| Agent · Agent Verification | 12 · 08 (phía vòng lặp ở 12) |
| MCP · Skills | 13 · 14 |
| Router, Specialized model routing | 06, 11 |
| RAG, Retrieval engineering, Agentic RAG | 10 |
| Evidence-based workflows | 08 |
| Compute-aware architecture | 11 |
| Q1–Q5, chuỗi Goal-first, luồng 8 bước, 4 mindset, 5 năng lực, Known / Unknown, QIT / TD / LT | 16 |
| Luồng EAIS L0–L10 và 4 luồng a–d | 15 (bảng 1.2) |
| Kinh nghiệm đã trả giá | 17 |
| Recursive training (slide) | 01 (trọng số đóng băng); tự huấn luyện ở mục 5 |

---

## 5. Để sau: cổng đóng

- nhiều agent phối hợp;
- fine-tune, LoRA, tự huấn luyện model quyết định. Train là đường cuối: giải bằng luật, tool, truy hồi trước (tệp 3 M7);
- model chạy tại máy (phải báo trước dung lượng tải);
- lai và xếp lại nâng cao (bài L6.3);
- bộ nhớ dài hạn của agent.

**Chỉ mở khi** có một ca trượt có tên mà 17 keyword và 20 bài không giải được (`CLAUDE.md` §19).

---

## 6. Thư mục và luật

| Chỗ | Là gì |
|---|---|
| `README.md` | **tệp này**, roadmap duy nhất |
| `keyword/` | 17 tệp sâu, cộng `keyword/README.md` 3 dòng chỉ trỏ về tệp này |
| `lab/` | bài làm: phiếu `04-ROADMAP-LAB.md`, đáp án `04-DAP-AN-LAB.md`, sổ `SO.md`, mã thí nghiệm `kwNN/`, mã anh tự gõ `core/` |
| `log/` | nhật ký việc đã làm, số đã đo |
| `nguon/` | tư liệu gốc, chỉ tra khi cần kiểm: tệp hiểu learning-with và tệp hiểu video QIT (`learning-with/`; tệp hiểu EAIS nằm ở `~/application/notes/eais/`, mục 1.7), roadmap cũ (00–03, `ROADMAP-HIEU…`), báo cáo agent |
| `.claude/skills/hoc-sau-keyword/` | khuôn và chuẩn của một tệp keyword (khuôn 5 mục, thang bằng chứng, hợp đồng thí nghiệm) |
| `.claude/skills/viet-keyword/` | luật viết một tệp keyword của riêng lò |

**Luật:**
- **Git:** lò được commit vào repo EAIS (repo private); chỉ commit khi chủ dự án ra lệnh cho đúng lần đó.
- Không đưa vào lò: `.env`, dữ liệu khách, tên khách.
- Không ghi cứng tên hãng hoặc model trong mã: để trong `lab/.env`.
- **Chống workslop:**
  - một cửa vào là tệp này;
  - mỗi ý ở đúng một chỗ;
  - đo số AC đạt trên mỗi giờ đọc, không đo số dòng;
  - chưa hiểu thì hỏi theo mã, ví dụ "phiếu 06 AC3" hoặc "tệp 02 mục 5.2.3".

**Nhãn nguồn** (dùng chung cho 17 tệp; nguồn là `learning-with` @`873e975`, `qit/NN` = `quan-it/docs/NN-*.md`, `lt/NN` = `lauren-tan/docs/NN-*.md`, `lw/<tệp>` = tệp ở gốc learning-with):
- 🎙 nguyên văn lời nói, đã mở đúng dòng;
- 💬 lời TD ("một anh đi trước") như repo đã ghi;
- 🎬 ý của video theo bản **tóm tắt của người ghi**, không phải nguyên văn;
- 📝 ghi chú hay bài học do người ghi `learning-with` rút ra, không phải lời người được ghi;
- 💡 người viết tệp lò suy ra.

### 6.1 Hợp đồng chung của thí nghiệm

Mỗi thí nghiệm ở mục 5.5 của 17 tệp ghi đủ hợp đồng của skill `hoc-sau-keyword` §6. Phần giống nhau cho cả một nhóm nằm ở đây, một lần. Thí nghiệm chỉ ghi phần riêng: Mục tiêu, Đoán trước, Cổng quyết định, Lưu, Vế đỏ; nhóm không tất định ghi thêm Thay đổi, Cỡ mẫu, Chi phí. Kiểu Postgres, Claude Code thật và EAIS thật không có hợp đồng chung: tự ghi đủ (EAIS thật chạy theo `toolchain` của EAIS, go1.26.4, không phải go 1.22.2 của lab).

- **Thư mục chạy:** mọi khối **Làm** chạy từ `lab/` (đường dẫn `./kwNN/…`, `runs/…`, `SO.md` tính từ đó), trừ khối ghi rõ chạy ở repo EAIS.
- **Cách đọc:** kết quả nào cũng hợp lệ. Cổng quyết định của từng thí nghiệm nói mỗi kết cục nghĩa là gì, ít nhất hai kết cục.
- **Cổng máy** (`cd lab && GOTOOLCHAIN=local go test ./cong/...`), mỗi cổng chỉ kiểm hình thức máy so được; nội dung đúng hay sai vẫn là việc của người soát:
  - `hopdong`: đủ trường hợp đồng, tên tệp Lưu khớp lệnh `tee`, trần chi phí, SMOKE khi n < 20;
  - `trichdan`: mọi `tệp:dòng` trỏ tới dòng có thật, có nội dung, ở đúng bản; các sự thật đã ghi trong sổ `so.tsv` phải đúng nguyên đoạn; nhãn của trích dẫn learning-with: 🎙 đòi dấu 🎙 trên dòng nguồn, 💬 đòi dấu 💬; dòng nguồn là ghi chú người ghi (không có hai dấu đó, hay mở đầu bằng 💡 / 📝) thì không được gắn 🎙, 💬 hay 💡, mà phải 📝 (hay 🎬 khi ghi chú đó tóm ý một video; cổng không phân biệt 📝 với 🎬); cổng không kiểm dòng được dẫn có nói đúng điều được gán;
  - `dotbien`: mỗi gói lab có test có **ít nhất** một đột biến, và đột biến đó phải làm test đã khai đỏ (không phải `build failed`, không phải panic); mọi `dotbien:<id>` mà tài liệu nhắc phải có trong bảng. Cột 7 của bảng là **tên luật**; các tên luật của một gói là **bảng luật đóng** của gói đó (xem: `cut -f2,7 lab/cong/dotbien/dotbien.tsv | sort -u`). Thước ĐẠT từ 09/11 (chủ dự án chọn C): luật mà tệp keyword khẳng định về lab phải nằm trong bảng; người soát tự nghĩ đột biến, đột biến còn sống chỉ là lỗi khi nó phá một luật trong bảng hay phá điều tệp keyword khẳng định, còn lại ghi "ngoài bảng", không tính vào kết luận. Cổng chạy riêng test đã khai, nên chưa kiểm "chỉ test đó đỏ";
  - `phieu`: AC, DoD (dải AC, bài lab), điều kiện Postgres và từng mục "Gồm" của phiếu phải có trong tệp.

**Hợp đồng chung: tất định** (kiểu Go, git, giấy bút)
- **Cố định:** mã, dữ liệu mẫu và seed nằm trong lò, ở commit chứa khối `Đoán:` của thí nghiệm (luật làm: commit `SO.md` trước khi chạy); ghi mã commit đó vào khối. Go 1.22.2, `GOTOOLCHAIN=local`. Đo 09/11: 40 chương trình `kw*/*/main.go` chạy hai lần, 39 ra giống từng byte; `kw04/client` chỉ khác số cổng của máy chủ giả trong dòng lỗi.
- **Thay đổi:** đúng một biến mỗi lần: biến mà bước làm hay Vế đỏ nêu; ghi biến đã đổi và kết quả vào khối của thí nghiệm trong `SO.md`.
- **Cỡ mẫu:** tất định, n = 1 cho mỗi cấu hình; chỗ có lấy mẫu thì số lần lấy mẫu ghi trong mã, seed cố định.
- **Chi phí:** 0 lời gọi trả phí, không cần mạng.
- **Dọn:** chỉ ghi vào `lab/runs/` và `lab/SO.md`; bản sao để gỡ đột biến nằm ở thư mục nháp ngoài repo, gỡ bằng cách chép bản sao về; không dùng lệnh xoá trong kịch bản.

**Hợp đồng chung: subllm** (kiểu subllm, subllm + Go)
- **Cố định:** model và provider là `LO_MODEL`, `LO_PROVIDER` của `lab/.env` lúc chạy (chép tên vào khối `SO.md`, không vào mã); subllm đang chạy ở `LO_SUBLLM_URL`, tài liệu đối chiếu `subllm/README.md` @`3e467b4`; prompt nguyên văn nằm trong khối **Làm**; không đặt `temperature` trừ khi nó là biến Thay đổi; ghi ngày giờ chạy.
- **Dọn:** như nhóm tất định; đầu ra che khoá và dữ liệu khách trước khi lưu; khoá chỉ đọc từ `lab/.env` qua `set -a`, không gõ vào lệnh.
- **Chạy khô** (khi chưa có ngân sách được duyệt): bỏ đoạn `| curl …` và phần sau nó, lệnh chỉ in thân yêu cầu ra màn hình, không gửi đi. Số thân yêu cầu in ra là số lời gọi sẽ tốn, so với trần **N** của thí nghiệm.
