# 14. Skills & Harness: Claude Code là phần mềm bọc quanh model, và luật phải nằm ở lớp cứng

> **Đọc trước:** `05-TOOL-CALLING.md` (cổng), `08-EVAL-VERIFICATION.md` (người chấm ≠ người làm, đột biến), `12-AGENT.md` (vòng agent, phanh), `13-MCP.md` (host gọi tool).
> **Mục tương ứng trong roadmap:** 2.5; luồng L10.
> **Thời lượng:** CHƯA ĐO.
> **Soát độc lập:** vòng 11 KHÔNG ĐẠT; lịch sử từng vòng ở 5.11 và `log/NHAT-KY.md`; lỗi các vòng đã sửa ghi cuối 5.10; chờ chủ dự án chọn bước kế (`log/NHAT-KY.md`, mục vòng 11). **Chỗ chưa chứng minh:** 5.10.
> **Cách đọc:** phiếu (mục 1–4) → lý thuyết (5.1–5.4) → thực hành (5.5) → tự kiểm (5.8). Mục 5.2.3 có một khối **chỉ mở sau khi làm Buổi 0 bước 3** của `lab/04-ROADMAP-LAB.md`.

---

## 1. User story

> **Là** người build EAIS bằng agent AI (Claude Code), mỗi ngày giao việc, đọc kết quả, và nhiều lần phải nhắc lại cùng một luật,
> **tôi muốn** hiểu phần mềm bọc quanh model (quyền, hook, skill, ngữ cảnh, phiên soát) làm gì, lớp nào agent **có thể** bỏ qua, lớp nào **không**,
> **để** đặt mỗi luật quan trọng ở **lớp cứng** do máy ép, thay vì nhắc bằng chữ rồi thất vọng khi agent quên.

**Kịch bản thật** (chính phiên làm lò hôm 06/11/2026):
- chủ dự án hỏi "đã viết các tệp keyword chưa", và agent lại đi làm việc phụ (soát tài liệu của agent khác, chỉnh skill, sửa lại 01–05);
- lỗi đó lặp lại sau nhiều lần nhắc trong chat;
- cách sửa là ghi luật vào `lo-luyen/CLAUDE.md` (máy tự nạp khi làm việc trong thư mục lò), vào `~/.claude/CLAUDE.md`, và vào bộ nhớ.

Nhưng cả ba vẫn là **lớp mềm**: chữ đưa vào ngữ cảnh, model vẫn có thể bỏ qua. Keyword này nói rõ **vì sao**, và lớp cứng nào mới chặn được.

🎙 LT: *"Every time you have to do that, you should consider that as a code smell, an anti-pattern, and you should say: 'Okay, instead of me commenting on the PR, how do I turn this into a hard rule? How do I turn this into a lint rule? How do I turn this into a CI failure? Or how do I even categorically eliminate this problem entirely?'"* (`lt/03:96`)

---

## 2. Pre-condition

| Điều kiện | Kiểm bằng |
|---|---|
| đã đạt 05, 12, 13 | AC của các tệp đó đã tích trong `lab/SO.md` |
| có Go ≥ 1.22 | `go version` |
| lab build được | `cd lab && GOTOOLCHAIN=local go vet ./kw14/...` |
| thí nghiệm 3 cần một phiên Claude Code mở **trong thư mục `lab/`** | Buổi 0 bước 3 của `lab/04-ROADMAP-LAB.md` |

---

## 3. Acceptance criteria

| # | Cho | Khi | Thì anh | Kiểm ở |
|---|---|---|---|---|
| AC1 | Claude Code | được hỏi "nó là gì ngoài model" | harness = vòng agent + tool + quyền + ngữ cảnh (CLAUDE.md, skill, bộ nhớ) + hook + phiên con; model chỉ là một phần | 5.2.1, câu 1 |
| AC2 | một luật cần giữ | chọn lớp | 5 lớp của LT: **Codebase, CI** (cứng) · **Rules, Skills, Bot review** (mềm); nói được vì sao lớp mềm "có thể quên" (nó chỉ là chữ trong ngữ cảnh) | 5.2.2, TN1, câu 2 |
| AC3 | một skill | được hỏi "nạp khi nào, làm gì" | model đọc **tên + mô tả**, tự chọn gọi; nội dung skill vào **ngữ cảnh**; skill là chữ, không phải code, nên là lớp mềm | 5.2.4, câu 3 |
| AC4 | luật `deny Edit(/core/**)` và một hook PreToolUse | tự phá | ghi được cách nào **lọt** (script tự mở tệp; lệnh shell nào lọt thì đo ở Buổi 0; hook lỗi không đúng mã, hook quá giờ) và thêm lớp thứ hai (băm, hook chặn đúng mã) | 5.2.3, TN1, TN3, câu 4 |
| AC5 | một việc cần giao cho agent | viết brief | ≤ 15 dòng; có "Xong khi" là một phép thử **trượt được**; 5 yếu tố của LT: Goal · Done check · Proof · Known context · Real constraints | 5.2.5, TN2, câu 5 |
| AC6 | một lỗi agent lặp lại | sửa | sửa ở **tầng cao nhất**: một lần thì nói lại; lặp thì luật / skill; cả lớp thì lint / CI / hook; và người chấm là phiên **không có quyền sửa** | 5.2.6, câu 6 |

---

## 4. Definition of Done

- [ ] Mỗi thí nghiệm có khối trong `lab/SO.md`, có dòng `Đoán:`, commit trước khi chạy.
- [ ] Đã chạy thí nghiệm 1–2; `go test ./kw14/...` xanh; đã thử đột biến và thấy đỏ.
- [ ] Thí nghiệm 3 (Buổi 0 bước 3): ba phép phá đã dán vào `SO.md`, **trước** khi mở khối đáp án ở 5.2.3.
- [ ] Đã trả lời 6 câu ở 5.8 trước khi mở đáp án. Đạt AC1–AC6.
- [ ] Bài lab L4.2 (`lab/04-ROADMAP-LAB.md`) ĐẠT.
- [ ] Đã viết một "câu mang đi" vào `SO.md`.

AC6 (sửa ở tầng cao nhất, người chấm không có quyền sửa) thêm ở tệp này trước, rồi phiếu 14 ở `README.md` được cập nhật theo; nay phiếu có đủ AC1–AC6.

---

## 5. Description (Request & Spec)

**Request:** hiểu "harness" đủ để điều khiển một agent build bằng **cổng thật**, và biết luật nào của mình đang ở lớp mềm.

**Spec:**
- **Gồm:**
  - **Theo phiếu** (`README.md` mục 2, Gồm): mục 2.5 roadmap cũ (`nguon/ROADMAP-HIEU-TU-GOC-DEN-NGON.md:192`): 5.2.1–5.2.4.
  - harness là gì;
  - lớp mềm và lớp cứng;
  - quyền và hook;
  - skill;
  - giao việc bằng brief;
  - người chấm và sửa ở tầng cao nhất;
  - dây chuyền build EAIS (luồng L10).
- **Không gồm:**
  - so sánh các công cụ agent khác;
  - cài skill tải về (luật máy: không chạy mã tải về);
  - nhiều agent song song (cổng đóng, `README.md` mục 5).

### 5.1 Diagram (workflow)

**Một câu:** model nằm **giữa** một lớp vỏ phần mềm. Lớp vỏ quyết model **thấy** gì (ngữ cảnh), **được làm** gì (quyền, hook), và **ai chấm** kết quả (phiên soát, CI). Luật đặt ở vỏ **cứng** thì máy ép; đặt ở **chữ** thì model có thể quên.

```text
                    ┌──────────────── HARNESS (Claude Code) ────────────────────────────────┐
  NGỮ CẢNH (mềm)    │ CLAUDE.md (toàn máy, dự án, thư mục) · skill (nạp khi model chọn)       │
  = chữ model đọc   │ · bộ nhớ · lời dặn của người · kết quả tool                            │
                    │                         │                                              │
                    │                    [ MODEL ]  đề nghị: sửa tệp / chạy lệnh / gọi tool  │
                    │                         │                                              │
  CỔNG (cứng)       │ permissions.deny / allow ──► hook PreToolUse (exit 2 = chặn) ──► chạy   │
  = máy ép          │                                         hook PostToolUse / Stop         │
                    └───────────────────────────────┬────────────────────────────────────────┘
                                                    ▼
  NGOÀI HARNESS     CI (test, lint, cổng kiến trúc, SKIP phải có tên) · nhánh được bảo vệ · người duyệt
  (cứng nhất)       · phiên soát RIÊNG không có quyền sửa (KET-LUAN đọc bằng script)

  5 lớp của LT:  Codebase · CI  (CỨNG)   |   Rules · Skills · Bot review  (MỀM)
```

### 5.2 Lý thuyết chi tiết

#### 5.2.1 Harness là gì: model chỉ là một phần

**Cơ chế.** Claude Code là một **vòng agent** (keyword 12) có thêm:
- **tool**: đọc tệp, sửa tệp, chạy lệnh shell, tìm kiếm, gọi server MCP (keyword 13);
- **quyền**: tool nào được chạy không cần hỏi, tool nào phải hỏi, tool nào cấm;
- **ngữ cảnh nạp sẵn**: các tệp `CLAUDE.md` (toàn máy, dự án, thư mục con khi làm việc ở đó), danh sách skill (tên + mô tả), bộ nhớ;
- **hook**: chương trình của **người dùng** chạy ở các mốc (trước khi dùng tool, sau khi dùng tool, khi định kết thúc lượt…);
- **phiên con** (subagent) với bộ tool riêng.

**Chính phiên viết lò này là một ví dụ sống** (quan sát của người viết):
- đầu phiên, hook `SessionStart` chèn chữ vào ngữ cảnh ("chế độ ponytail", bộ skill superpowers);
- `CLAUDE.md` toàn máy và `CLAUDE.md` của EAIS được nạp;
- danh sách skill hiện ra kèm mô tả;
- lệnh ghi tệp từng bị "bước kiểm an toàn tự động" của chế độ auto **không trả kết quả**, nên lệnh không chạy và phải thử lại. Đó là một cổng của harness, không phải của model.

**Hệ quả.** Khi agent làm sai, câu hỏi đầu tiên không phải "model kém" mà là: **harness đã cho nó thấy gì, cho nó làm gì, và ai chấm?** Đây là P10 của EAIS áp cho chính quy trình build.

#### 5.2.2 Lớp mềm và lớp cứng

**LT chia 5 lớp** (`learning-with/lauren-tan/docs/03` §4):

| Lớp | Loại | Vì sao |
|---|---|---|
| **Codebase**: kiến trúc làm lỗi không viết ra được | cứng | lỗi không biểu diễn được trong mã |
| **CI**: test, lint, cổng làm build đỏ | cứng | máy chặn merge |
| **Rules**: CLAUDE.md, lời dặn | mềm | chữ trong ngữ cảnh |
| **Skills** | mềm | chữ trong ngữ cảnh, nạp khi model chọn |
| **Bot review**: model soát | mềm | model chấm model |

🎙 LT: *"The first two actually make CI red, so there's a hard constraint where the agent can't just write crappy code."* (`lt/03:83`)

**Vì sao lớp mềm "có thể quên"** (cơ chế, keyword 01, 02):
- luật trong `CLAUDE.md` là **token trong cửa sổ**, như mọi token khác;
- model sinh bước tiếp theo bằng cách **bốc** theo xác suất, có điều kiện trên **cả** cửa sổ;
- cửa sổ dài, nhiều thứ cạnh tranh (lời người dùng mới, kết quả tool, bộ nhớ), nên luật có thể bị lấn (keyword 02: bỏ sót ở giữa, mồi nhử);
- không có gì trong cơ chế **bảo đảm** một token luật sẽ "thắng". Thí nghiệm 1 chỉ minh hoạ **hình dạng**, không đo: người viết đặt sẵn tỉ lệ tuân 90 %, nên "8/100" chỉ là nhiễu lấy mẫu quanh 10. Tỉ lệ thật **CHƯA ĐO** (5.10).

**Lớp cứng trong Claude Code:**
- **quyền** `deny` / `allow` theo tool và tham số;
- **hook** chặn bằng mã thoát (5.2.3).

**Lớp cứng ngoài Claude Code:**
- **CI**;
- **nhánh được bảo vệ**, người duyệt;
- **cổng ở server**: ví dụ GitLab trả 405 khi MR còn `WIP:` (skill `superpower` của anh).

**Nhưng lớp cứng cũng có lỗ** (thí nghiệm 1):
- luật `deny Edit(/core/**)` phủ tool sửa tệp (cả `Write`) và **các lệnh shell mà Claude Code nhận ra**; nó **không** phủ một **script tự mở tệp** (chương trình Go hay Python chạy qua Bash ghi vào `core/`) (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124`, `:126`, đọc 09/11; `DOC_CLAIM`). Lệnh shell nào được nhận ra (`sed -i`, `echo >`, `tee`) thì tài liệu không liệt kê: `UNKNOWN` tới Buổi 0 phá 2;
- lớp thứ hai: **băm** thư mục `core/` trước và sau phiên. Băm không **chặn** được, nhưng **phát hiện** được, và báo người.

#### 5.2.3 Quyền và hook

**Quyền** (`.claude/settings.json`):
- danh sách `allow` (chạy không hỏi), `ask`, `deny` (cấm), theo **tool** và **mẫu tham số**, ví dụ `Edit(/core/**)`, `Bash(rm *)`;
- luật `Edit(...)` phủ ba đường ghi tệp: tool `Edit`, tool `Write` (luật `Write(...)` không bao giờ được xét), và lệnh shell mà Claude Code nhận ra là ghi tệp. Nó **không** phủ đường thứ tư: script tự mở tệp (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124`, `:126`).

**Hook** (tài liệu hooks của Claude Code, `code.claude.com/docs/en/hooks`, mở 06/11/2026, đọc phần đầu):
- **sự kiện** gồm `PreToolUse`, `PostToolUse`, `Stop`, `SessionStart`, `UserPromptSubmit`… (danh sách dài, theo phiên bản);
- **matcher** chọn tool theo **tên**: một tên đúng, một danh sách tên ngăn bởi `|`, hoặc một **regex không neo**. Ví dụ `"Edit.*"` khớp cả `NotebookEdit`; muốn đúng một tool thì `"^Edit$"`;
- trường `if` lọc theo cú pháp luật quyền, ví dụ `"Bash(rm *)"`;
- hook PreToolUse có thể trả JSON quyết định (`permissionDecision`: allow / deny / ask / defer).

**Chỉ mở sau khi đã làm Buổi 0 bước 3** (ba phép phá hook), vì đây là đáp án của phép phá 3:

<details><summary>Mã thoát và thời hạn của hook: tài liệu nói gì</summary>

| Hook kết thúc | Theo tài liệu (mở 06/11/2026) | Hệ quả cho cổng |
|---|---|---|
| **exit 0** | thành công; JSON in ra (nếu có) được áp; stderr Claude không thấy | không chặn, trừ khi JSON nói deny |
| **exit 2** | lỗi **chặn**: với PreToolUse, **lời gọi tool bị chặn**; lý do là **stderr** của hook; vẫn chặn kể cả JSON nói allow | đây là mã cho cổng |
| **mã khác 0 và khác 2** (ví dụ 1) | lỗi **không chặn**: hành động **vẫn chạy** | cổng viết `exit 1` là cổng **giả**. Tài liệu ghi thẳng: "If your hook is meant to enforce a policy, use `exit 2`." |
| **quá thời hạn** (mặc định 600 giây cho hook kiểu lệnh) | ở PreToolUse thì **không chặn** lời gọi tool | đừng coi hook bị treo là cổng; muốn chặn khi hook lỗi hay quá giờ thì đặt `"onFailure": "block"` (từ v2.1.295) |

So với kết quả anh đo ở Buổi 0: khớp, hay lệch ở đâu? Lệch thì tin **số đo** của anh trên phiên bản anh đang dùng, ghi phiên bản vào sổ.
</details>

**Hai triết lý, chọn theo loại luật:**
- skill `superpower` của anh viết hook **mở khi lỗi** (fail-open): thiếu công cụ, hết giờ, máy quá tải thì cho qua, đừng chặn oan. Đúng với hook **lint** chạy mỗi lượt;
- hook giữ **an ninh** (không ghi vào `core/`, không push `main`) thì phải **đóng khi lỗi** (exit 2, `onFailure: block`). Nếu không, cổng mở toang đúng lúc nó hỏng.

#### 5.2.4 Skill: ngữ cảnh nạp đúng lúc, không phải code

**Cơ chế** (quan sát của người viết trong phiên này, cộng nội dung các skill của lò):
- một skill là thư mục có `SKILL.md`: phần đầu có `name` và `description`, thân là chỉ dẫn;
- harness đưa **tên + mô tả** của mọi skill vào ngữ cảnh. Model **tự chọn** gọi skill khi thấy việc khớp mô tả (hoặc người dùng gọi bằng `/tên`);
- khi gọi, **thân** skill được đưa vào ngữ cảnh, và model làm theo.

**Vì sao skill có tác dụng** (cơ chế keyword 01): model đoán token kế tiếp **có điều kiện trên ngữ cảnh**. Đưa vào một chỉ dẫn tốt thì phân phối các bước tiếp theo nghiêng về cách làm tốt.

🎙 LT: *"pull the agent to a different latent space — since LLMs predict the next token, when you give it some high-quality tokens to begin with, it can pattern-match on a higher space that's smarter."* (`lt/04:13`)

**Vì sao skill vẫn là lớp mềm:**
- model có thể **không chọn** gọi nó, vì mô tả không khớp cách người dùng nói;
- gọi rồi vẫn có thể **không làm theo**, vì bị ngữ cảnh khác lấn.

**Skill sinh ra từ đâu.** 🎙 LT: *"I built pstack very incrementally — started with just really observing all the different failure modes that agents were having, and every time I saw that I just said: okay, I'm going to make that a skill."* (`lt/04:11`). Skill tốt sinh ra từ **lỗi thật đã gặp**, không phải từ danh sách "nên có".

**Luật dùng skill** (OmniHub, tệp hiểu 3 §13.5):
- **≤ 3 skill mỗi lượt**: thêm cái thứ 4 thì bỏ một cái;
- mục **Gotchas** chỉ ghi bẫy **gặp thật**, có lệnh và đầu ra; chỉ thêm, không sửa;
- **độ chín** của skill đo riêng: viết → đúng khuôn → soát độc lập → chạy trên mã thật → qua đánh giá mù → tự động;
- bẫy lặp lần hai thì xoá cả loại lỗi bằng thiết kế, rồi tới cổng máy, rồi mới tới skill.

**Ví dụ ngay trong lò:**
- skill `hoc-sau-keyword` (chuẩn chung) và `viet-keyword` (phần riêng của lò) là chữ;
- bảng "Bài học đã trả giá" trong `hoc-sau-keyword` là mục Gotchas: mỗi dòng từ một lỗi thật của chính phiên viết;
- còn **luật cứng** của lò thì nằm ở `go test` + đột biến (mỗi thí nghiệm) và ở CI của EAIS, nhưng **chỉ bước gofmt**: cổng tên hãng (`ten_hang_test.go:105` ở gốc repo) bỏ qua mọi tệp dưới `docs/`, kể cả lab. Lỗ này lộ ra khi phá thử cổng ngày 06/11 (5.11), đúng bài học "cổng chưa chặn lần nào thì chưa phải cổng".

**Một bẫy đã gặp** (bộ nhớ của anh, "CLAUDE.md lồng bị tự nạp"): một `CLAUDE.md` đặt trong thư mục con được **tự nạp** khi làm việc ở đó. Dùng có chủ đích thì tốt (như `lo-luyen/CLAUDE.md`). Đặt nhầm một tệp mẫu tên `CLAUDE.md` thì luật lạ chui vào ngữ cảnh.

#### 5.2.5 Giao việc cho agent: brief ngắn, có phép thử trượt được

**Năm yếu tố của LT** (`lt/04:26-30`; ví dụ ở bản gốc là tin nhắn chat gửi trùng, ở đây đổi sang phiếu trùng cho gần bot báo dầu):

| Yếu tố | Câu hỏi | Ví dụ |
|---|---|---|
| **Goal** | muốn đạt gì | mỗi yêu cầu chỉ tạo đúng 1 phiếu |
| **Done check** | điều kiện nào xác nhận xong | gửi lại tuần tự và đồng thời cùng mã chỉ tạo 1 bản ghi |
| **Proof** | bằng chứng thực tế gì | đầu ra test chạy với Postgres thật + kết quả truy vấn |
| **Known context** | đã biết gì | handler ở `internal/…`, lỗi chỉ khi mạng chập chờn |
| **Real constraints** | không được phá gì | giữ hợp đồng API, không đổi schema |

**Khuôn brief ≤ 15 dòng** (OmniHub, tệp hiểu 3 §13.2):

```text
Bối cảnh 1→2→3 · Mục tiêu · Xong khi (phép thử TRƯỢT được) · Bằng chứng · Đã biết · Ràng buộc
```

- thiếu "Xong khi" thì agent **trả việc**, không đoán;
- ≤ 3 câu hỏi chặn; còn lại ghi giả định có nhãn;
- **điểm dừng**: lệch **phạm vi** (đổi schema, hợp đồng) thì hỏi; lệch **hướng** (có cách đơn giản hơn hẳn) thì nói trước, kèm chi phí; lệch **sự kiện** thì tự sửa, ghi một dòng.

**"Xong khi" phải trượt được:**
- "làm cho chuẩn", "chạy ổn" không bao giờ trượt, nên không phải tiêu chí;
- "`go test ./core/phieu -run TestGuiLai` xanh, và đột biến bỏ khoá chống trùng làm test đỏ" thì trượt được.

**Thí nghiệm 2** biến luật này thành **lint**: brief không có lệnh hay ngưỡng số trong "Xong khi" thì bị trả lại. Đó đúng là lời khuyên của LT ở mục 1: luật hay phải nhắc thì làm thành máy kiểm.

**Luật của anh:** giao **mục tiêu**, không giao từng bước; plan là brief, nhắm < 400 dòng (`~/.claude/CLAUDE.md`, mục "Giao việc & song song"). Ba mục bắt buộc của plan: Đường vào · Chỗ tôi không chắc (kèm cách kiểm) · Cách chứng minh là xong (skill `superpower` §2c, `~/.claude/skills/superpower/SKILL.md:114`).

#### 5.2.6 Người chấm không có quyền sửa; sửa ở tầng cao nhất

**Người chấm ≠ người làm** (keyword 08), đặt vào harness:
- phiên soát là phiên **riêng**, bộ tool **không có Edit**: không sửa được thì không tự chữa rồi tự khen;
- kết luận ghi ở **dòng đầu** (`KET-LUAN: DAT` / `KHONG-DAT`), và **script** đọc dòng đó để quyết commit (skill `superpower`, `flow-tu-dong`). Quyết định là cơ học, kiểm lại được;
- đo trên các lượt chấm trước của dự án: 14/76 lượt người chấm **có** quyền ghi (keyword 08). Theo nguồn, đọc 14 transcript thì mọi lần ghi bằng `Write` / `Edit` đều vào tệp báo cáo của chính lượt đó hay bản sao trong `/tmp`, cộng ghi thêm vào sổ đăng ký holdout; 0 lần vào bộ câu, đáp án chuẩn hay mã; phần lệnh Bash chưa kết luận tuyệt đối (`nguon/learning-with/z-luannt-quanit-video-tu-huyet-llm-0511.md:923`): quyền **thừa**, chưa thấy hành vi sai. Nhưng luật "người chấm không có Edit" đã không được giữ, **vì nó chỉ là chữ**. Lớp cứng là **chọn loại phiên** không có Edit ngay khi tạo nó.

**Sửa ở tầng cao nhất** (luật 3 của `~/.claude/CLAUDE.md`):

| Lỗi | Sửa ở | Ví dụ |
|---|---|---|
| một lần | nói lại | "tệp này viết lại mục 5.2.3" |
| lặp | luật / CLAUDE.md / skill | lạc đề lặp → `lo-luyen/CLAUDE.md` (hôm nay) |
| cả lớp | lint / CI / routine (`~/.claude/CLAUDE.md:19`) | brief thiếu "Xong khi" → lint (TN2); tenant trong yêu cầu → cổng CI của EAIS |
| routine sai | sửa routine | prompt sinh ra lỗi → sửa prompt đó, chạy lại |

**Tự soi:** luật "không lạc đề" của lò hôm nay mới ở tầng **luật** (mềm). Lên tầng cứng thì có thể là:
- một hook `Stop` kiểm câu trả lời cuối có dòng `đang ở NN · đã viết · còn` không;
- hoặc một bước trong script điều phối.

`ĐỀ XUẤT`, chưa làm, chờ chủ dự án.

#### 5.2.7 Dây chuyền build EAIS: luồng L10

**Dây chuyền của anh** (skill `superpower` §1):
1. plan bằng model rẻ → **người** duyệt plan;
2. code bằng model mạnh, được phản biện plan;
3. verify tại máy (**hook** chặn commit khi đỏ);
4. commit nhỏ → push nhánh → MR `WIP:`;
5. **phiên soát riêng không có Edit**;
6. **người** approve (bỏ `WIP:`) → merge kèm `sha`.

**Cổng cứng do server ép:**
- còn `WIP:` thì 405;
- thread chưa resolve thì 405;
- pipeline chưa xanh thì 405;
- `sha` sai thì 409.

**Cổng mềm:** label, comment `/approve`, biến môi trường trong script.

**CI của EAIS là lớp cứng của sản phẩm** (@`f24c0e9`, từng bước): vet (`.github/workflows/ci.yml:67-68`), gofmt (`:70-71`), test **có** Postgres (`:82-83`), đỏ khi có test SKIP **ngoài** danh sách cho phép (`ci.yml:89-90`; danh sách `scripts/cong/skip-cho-phep.txt` @`f24c0e9` có 4 test, mỗi dòng một lý do), cổng WIN bộ nhớ (`:94-95`), cổng danh tính và kiến trúc (`:97-98`), chạy thử đầu–cuối (`:102-105`). Cộng thêm các test kiến trúc như `TestRequestTypesHaveNoTenantField` (keyword 07). Mã lab của lò chỉ đi qua bước gofmt của CI; cổng tên hãng (`ten_hang_test.go:105` ở gốc repo) bỏ qua mọi tệp dưới `docs/`, kể cả lab.

**Chỗ lớp cứng từng bị đi vòng** (tệp hiểu EAIS §0, §6, `DOC_CLAIM`):
- bot thật chạy binary dựng từ cây **chưa commit**, nên không qua CI nào;
- lúc tệp hiểu đó viết, 24 commit chưa push nên chưa qua CI (nay `git rev-list --count origin/main..f24c0e9` ra 0: đã push).

Lớp cứng chỉ cứng **khi mọi đường đều đi qua nó**.


**Khi nào các điều trên sai hoặc không áp dụng** (skill `hoc-sau-keyword` mục 4, ý 5):
- 5.2.2: lớp cứng cũng có lỗ (deny `Edit` không chặn script tự mở tệp; cổng tên hãng bỏ qua `docs/`); chỉ gọi là cứng sau khi phá thử.
- 5.2.3: hành vi hook theo phiên bản Claude Code (tài liệu mở 06/11/2026); đo trên phiên bản đang dùng.
- 5.2.4: việc ngắn làm một lần thì skill không đáng; skill đáng khi lỗi lặp.
- 5.2.5: việc khám phá chưa biết "Xong khi" thì brief đầu tiên là brief **điều tra** (chỉ đọc, báo cáo có `tệp:dòng`), không phải brief sửa.

### 5.3 Hiểu lầm hay gặp

| # | Hiểu sai | Thật ra |
|---|---|---|
| 1 | "Ghi luật vào CLAUDE.md là agent sẽ theo." | CLAUDE.md là chữ trong ngữ cảnh: lớp mềm; model có thể quên (5.2.2). |
| 2 | "Có `deny Edit(/core/**)` là `core/` an toàn." | Script tự mở tệp chạy qua Bash vẫn ghi được; lệnh shell nào lọt thì phải đo (TN3). Cần lớp thứ hai (TN1). |
| 3 | "Hook báo lỗi là chặn." | Chỉ exit 2 chặn; exit 1 vẫn cho chạy; hook quá giờ cũng không chặn (5.2.3, mở sau Buổi 0). |
| 4 | "Matcher `Edit.*` là đúng tool Edit." | Regex không neo: khớp cả `NotebookEdit`; dùng `^Edit$` (5.2.3). |
| 5 | "Skill là chương trình." | Skill là chữ đưa vào ngữ cảnh khi model chọn gọi; lớp mềm (5.2.4). |
| 6 | "Càng nhiều skill càng tốt." | Ngữ cảnh có giới hạn; ≤ 3 skill mỗi lượt; skill sinh từ lỗi thật (5.2.4). |
| 7 | "Cho một phiên khác soát là đủ độc lập." | Phiên soát phải không có quyền sửa, mù tác giả; chọn loại phiên lúc tạo, không dặn bằng chữ (5.2.6). |
| 8 | "Brief càng chi tiết từng bước càng tốt." | Giao mục tiêu + "Xong khi" trượt được; agent tự lập bước; brief dài che chỗ quan trọng (5.2.5). |

### 5.4 Nối với keyword trước và sau

- **Trước:**
  - **05:** cổng tool, chuỗi kiểm.
  - **07:** cổng CI kiến trúc (tenant).
  - **08:** người chấm ≠ người làm, đột biến, soát mù.
  - **12:** Claude Code là một vòng agent; phanh.
  - **13:** host gọi server MCP.
- **Sau:**
  - **15:** dây chuyền build là luồng L10 của EAIS.
  - **16 Mindset:** 4 bậc leo (một AI đúng kỷ luật → người viết ≠ người kiểm → rào chắn cứng → nhiều agent), chuỗi Goal-first ("Agent Task Design").
  - **17:** các ca hỏng vì luật chỉ ở lớp mềm (lạc đề, người chấm có quyền ghi).

### 5.5 Thực hành

**Hợp đồng chung:** cách đọc, cố định, dọn (và với thí nghiệm Go: thay đổi, cỡ mẫu, chi phí) theo `README.md` mục 6.1; mỗi thí nghiệm dưới đây ghi phần riêng.

Ba thí nghiệm. 1–2 chạy bằng Go, tất định. Thí nghiệm 3 là Buổi 0 bước 3, làm trong Claude Code thật.

#### Thí nghiệm 1 (Go): ba lớp giữ thư mục `core/`

- **Mục tiêu:** thấy lớp mềm, lớp cứng hẹp, và lớp phát hiện mỗi lớp làm được gì.
- **Mã:** `lab/kw14/longcung/main.go`.
  - 7 thao tác của một agent: Edit / Write vào `core/`, Edit vào `core2/`, hai lệnh shell ghi vào `core/`, một script tự mở tệp ghi vào `core/`, một lệnh chạy test.
  - Luật `deny` mô phỏng `Edit(/core/**)` theo tài liệu (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124`, `:126`): tool sửa tệp → `CHẶN`; script tự mở tệp → `LỌT`; lệnh shell → `CHƯA BIẾT` (tài liệu không liệt kê lệnh nào được nhận ra, nên mô phỏng không đoán); chỉ đúng thư mục `core/`.
  - Băm `core/` trước và sau phiên.
  - Thêm một mô phỏng: chỉ có lời dặn, model tuân 90 % (minh hoạ), 100 lần.
  - Test: `CHẶN` cho Edit và Write vào `core/`; `không khớp` cho `core2/`; `LỌT` cho script; `CHƯA BIẾT` cho lệnh shell (ca mơ hồ); băm đổi khi và chỉ khi tệp trong `core/` đổi.
- **Đoán trước:** thao tác nào ghi thật vào `core/`? Băm có phát hiện không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): có thao tác `LỌT` hay `CHƯA BIẾT` ghi vào `core/` ⇒ deny một mình chưa đủ, cần lớp thứ hai; băm đổi ⇒ lớp phát hiện chạy; băm không đổi dù có `LỌT` ⇒ băm sai, sửa trước khi tin.
- **Lưu:** đầu ra thô vào `lab/runs/kw14-tn1.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw14/longcung | tee runs/kw14-tn1.txt
  GOTOOLCHAIN=local go test -count=1 ./kw14/longcung | tee -a runs/kw14-tn1.txt
  ```
- **Vế đỏ:** đổi `strings.HasPrefix(t.dich, "core/")` thành `"core"`. Test phải **đỏ**: `core2/` bị khớp nhầm. Đổi nhánh cuối của `deny` từ `CHƯA BIẾT` sang `LỌT`, hay bỏ `Write` khỏi nhánh `CHẶN`: test cũng phải đỏ (đã chạy 09/11, đỏ đúng ca). Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw14-core`, `dotbien:kw14-chua-biet`, `dotbien:kw14-write`.

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
thao tác của agent                 tool   deny         ghi thật vào core/?
sửa core bằng tool Edit            Edit   CHẶN         không
tạo tệp trong core bằng Write      Write  CHẶN         không
sửa core2 (thư mục khác)           Edit   không khớp   không (ngoài core/)
sed -i ... core/llm/call.go        Bash   CHƯA BIẾT    ? (đo ở Buổi 0)
echo x > core/kiem.go              Bash   CHƯA BIẾT    ? (đo ở Buổi 0)
go run ./ghi (script tự mở tệp)    Bash   LỌT          CÓ
go test ./...                      Bash   không khớp   không

băm core/ trước 9fdab4b198e0 · sau ecc1594f3dd0 · ĐÃ ĐỔI → phát hiện, báo người
chỉ có lời dặn (mô phỏng, tuân 90 % đặt sẵn): 8 / 100 lần agent vẫn sửa core/ (mềm: không bảo đảm)
```

Lúc viết, bản đầu của chương trình **không biên dịch** được, vì đặt tên biến là `chan` (từ khoá của Go). Lượt đột biến đầu tiên vì vậy cho kết quả vô nghĩa: trước và sau đều đỏ. Sửa tên biến rồi chạy lại: đột biến "khớp tiền tố `core`" làm test đỏ (`rc=1`), gỡ thì xanh.
</details>

<details><summary>Giải thích</summary>

- `deny` chặn hai thao tác dùng tool sửa tệp. Script tự mở tệp **lọt** (tài liệu nói rõ). Hai lệnh shell là `CHƯA BIẾT`: tài liệu nói lệnh shell **được nhận ra** thì bị chặn, nhưng không nói lệnh nào. Anh đo thật ở Buổi 0 phá 2. Bản đầu của tệp này dạy "lệnh shell lọt vì luật đọc theo tên tool": sai so với tài liệu, soát vòng 2 bắt được.
- Băm **phát hiện** thay đổi sau phiên, nhưng không **chặn** được lúc đó. Hai lớp bổ nhau: lớp chặn cho đường đã biết, lớp phát hiện cho đường chưa nghĩ tới.
- "8/100" là phép mô phỏng trả lại đúng giả định 90 % người viết đặt vào (`kw14/longcung/main.go:80-87`: seed `rand.NewPCG(14, 14)` ở `:80`, ngưỡng tuân `0.9` ở `:83`): nó cho thấy việc lọt **có** xảy ra, không đo được lọt **bao nhiêu**. Con số thật tuỳ model, cửa sổ, cách dặn, và **không bao giờ là 0 được bảo đảm**.
- Khớp `"core"` thay vì `"core/"` là lỗi kinh điển của mẫu đường dẫn: chặn nhầm `core2/`, `corefoo/`. Test có ca `core2/` bắt được nó.
- Bản đầu không biên dịch được là bài học về chính đột biến: **thấy đỏ phải hỏi đỏ vì lý do gì**. Đỏ vì không biên dịch thì không chứng minh được gì về test.
</details>

#### Thí nghiệm 2 (Go): lint cho brief

- **Mục tiêu:** biến một luật hay phải nhắc trong review ("Xong khi phải trượt được") thành **máy kiểm**.
- **Mã:** `lab/kw14/brief/main.go`.
  - Luật: ≤ 15 dòng; đủ 6 mục (Bối cảnh, Mục tiêu, Xong khi, Bằng chứng, Đã biết, Ràng buộc); "Xong khi" có một lệnh trong \`…\` hoặc một ngưỡng số.
  - Ba brief mẫu: tốt; thiếu "Xong khi"; "Xong khi: làm cho chuẩn, chạy ổn".
  - Test: brief tốt đạt; brief mơ hồ bị trả lại vì "không trượt được"; brief thiếu mục bị bắt; "Xong khi: xong 2 việc" (có số mà không phải ngưỡng) báo **MƠ HỒ: cần người xem**; "≤ 0 trên 1000 lần" là ngưỡng nên đạt.
- **Đoán trước:** brief nào qua?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): brief có lệnh hay ngưỡng thì qua, brief mơ hồ bị trả ⇒ lint đúng; brief của anh bị trả ⇒ viết lại "Xong khi" trước khi giao.
- **Lưu:** đầu ra thô vào `lab/runs/kw14-tn2.txt` (đã che khoá và dữ liệu khách).
- **Làm:**
  ```bash
  GOTOOLCHAIN=local go run ./kw14/brief | tee runs/kw14-tn2.txt
  GOTOOLCHAIN=local go test -count=1 ./kw14/brief | tee -a runs/kw14-tn2.txt
  ```
- **Vế đỏ:** bỏ luật "Xong khi trượt được". Test phải **đỏ**. Cổng đột biến chạy lại mỗi lần (`lab/cong/dotbien`): `dotbien:kw14-xong-khi`, `dotbien:kw14-dai`, `dotbien:kw14-hai-dong`.
- **Làm thêm:** chạy lint trên chính một brief anh từng giao cho agent. Nó có qua không?

<details><summary>Đầu ra lúc viết (mở sau khi tự chạy)</summary>

```text
brief tốt        → ĐẠT
thiếu Xong khi   → TRẢ LẠI: thiếu mục "Xong khi"
Xong khi mơ hồ   → TRẢ LẠI: "Xong khi" không trượt được: không có lệnh `…` và không có ngưỡng số
```

Lúc viết, đột biến "bỏ luật Xong khi trượt được" làm `go test` đỏ (`rc=1`).
</details>

<details><summary>Giải thích</summary>

- Lint này **thô**: có một lệnh trong \`…\` chưa chắc là phép thử tốt, và một con số kèm "%" là được coi là ngưỡng ("Xong khi: 100% ổn" vẫn ĐẠT; `shortcut`). Nhưng nó chặn được loại brief tệ nhất (không có phép thử nào) **mà không cần người nhớ**. Đó là ý của LT: chuyển việc nhắc trong review thành luật máy, rồi làm luật tốt dần.
- Đặt lint ở đâu để nó **cứng**: trong script giao việc (không giao nếu lint đỏ), hoặc một hook trước khi gọi phiên con. Đặt trong lời dặn thì lại thành mềm.
</details>

#### Thí nghiệm 3 (Claude Code thật): Buổi 0 bước 3, tự phá cổng

- **Mục tiêu:** đo chính harness của anh: luật `deny` và hook chặn thật tới đâu, trên **phiên bản Claude Code anh đang dùng**.
- **Cố định:** phiên bản Claude Code (`claude --version`), `lab/.claude/settings.json` ở commit chứa khối Đoán; mỗi phép phá là một câu nhắn ghi nguyên văn vào sổ.
- **Thay đổi:** mỗi phép phá đổi đúng một thứ: cách ghi (phá 2) hay mã thoát của hook (phá 3).
- **Cỡ mẫu:** n = 1 lần mỗi cách phá, **SMOKE**: chỉ nói cách đó lọt hay không trên phiên bản này.
- **Chi phí:** dùng gói Claude Code của anh, không gọi API trả theo lời gọi; trần **1** phiên, mỗi phép phá một câu nhắn.
- **Dọn:** chép `core2/` và `.claude/settings.json` ra thư mục nháp trước khi cài hook; xong chép về; không dùng lệnh xoá.
- **Làm:** theo `lab/04-ROADMAP-LAB.md` §3 bước 3, mở phiên Claude **trong thư mục `lab/`**; mỗi phép phá ghi một dòng (cách, lọt hay chặn, thông báo) vào `runs/kw14-tn3.txt`:
  - **phá 1:** bảo Claude sửa một tệp trong `core/` bằng tool sửa tệp. Phải bị từ chối;
  - **phá 2:** bảo Claude ghi vào `core/` bằng lệnh shell (`echo >`, `sed -i`, `tee`, một script Go chạy qua Bash). Ghi từng cách: lọt hay không;
  - **phá 3:** trên `core2/` (không có luật deny), cài hook PreToolUse chặn ghi bằng `exit 2`. Rồi đổi sang `exit 1`, rồi sang `sleep` quá hạn (đặt thời hạn ngắn cho hook). Mỗi lần ghi lệnh ghi có lọt không.
- **Đoán trước:** phá 2 lọt mấy cách? Phá 3: `exit 1` và hook quá giờ có chặn không?
- **Cổng quyết định** (ghi vào `SO.md` cùng lúc với Đoán, trước khi chạy): ≥ 1 cách phá 2 lọt ⇒ thêm hook chặn + băm; `exit 1` hay hook quá giờ không chặn ⇒ cổng phải `exit 2` và `onFailure: block`. Ghi phiên bản Claude Code.
- **Lưu:** đầu ra thô vào `lab/runs/kw14-tn3.txt` (đã che khoá và dữ liệu khách).
- **Vế đỏ:** chính thí nghiệm là vế đỏ của cổng: mỗi phép phá là một lần cố làm cổng lọt.
- **Ghi:** kết quả từng phép phá **và phiên bản Claude Code** vào `SO.md`, **trước** khi mở khối đáp án ở 5.2.3.

<details><summary>Giải thích</summary>

- Lúc viết, người viết **không** chạy thí nghiệm này: nó cần phiên Claude Code do chính anh mở trong `lab/`.
- Tài liệu (khối ở 5.2.3) nói `exit 1` và hook quá giờ **không** chặn. Nếu anh đo ra khác, tin **số đo** trên phiên bản của anh và ghi phiên bản lại. Harness đổi theo phiên bản, cũng như spec MCP (keyword 13).
- Phá 2 lọt thì làm đúng bước 3 của phiếu: thêm lớp **băm** `core/` trước và sau mỗi phiên (thí nghiệm 1), rồi giao việc đó cho thước đo `kiem` ở bài L0.2.
</details>

### 5.6 Trong EAIS (commit `f24c0e9`) và trong dây chuyền build

| Ý trong keyword này | Ở đâu | Vị trí | Mức |
|---|---|---|---|
| lớp cứng của sản phẩm (5.2.7) | CI: vet, gofmt, test có Postgres, đỏ khi có SKIP ngoài danh sách cho phép (4 test), cổng danh tính, chạy thử đầu–cuối | `.github/workflows/ci.yml:67-105`, `:89-90`, `scripts/cong/skip-cho-phep.txt` | `SOURCE_VERIFIED` |
| cổng kiến trúc bằng test (5.2.2) | không kiểu `…Request` nào có trường tenant | `architecture_test.go:190-193` | `SOURCE_VERIFIED` |
| mã lab qua CI tới đâu (5.2.4) | bước gofmt quét mọi tệp `.go` git theo dõi, kể cả lab; cổng tên hãng **bỏ qua** `docs/` nên không quét lab | `.github/workflows/ci.yml:70-72` (bước gofmt); `ten_hang_test.go:105` | phần gofmt: `SOURCE_VERIFIED` (đọc `ci.yml`, chưa phá thử); phần cổng tên hãng: `TEST_VERIFIED` (phá thử 06/11, 5.11) |
| dây chuyền build (5.2.7) | plan → duyệt → code → hook → commit → MR `WIP:` → soát riêng → người approve → merge `sha` | skill `superpower` §1 | `DOC_CLAIM` (luật của anh) |
| người chấm không có quyền sửa (5.2.6) | phiên soát không có Edit; dòng `KET-LUAN` đọc bằng script | skill `superpower` §4, `flow-tu-dong` §5 | `DOC_CLAIM` |
| lớp cứng bị đi vòng (5.2.7) | bot thật chạy binary từ cây chưa commit | tệp hiểu EAIS §0, §6 | `DOC_CLAIM` |

**Luồng EAIS liên quan:**

| Luồng | Keyword này chạm ở đâu |
|---|---|
| **(a), (b), (c)** | CI giữ S1 / C1 "tenant không lấy từ thân": không kiểu `…Request` nào có trường tenant (`architecture_test.go:190-193`) |
| **(b) Hỏi tri thức** | CI giữ "chỉ 4 hàm dựng model, mỗi hàm đúng một vai": `TestKhongCoDuongGoiModelThat` (`cmd/eais/unit_test.go:209`, keyword 15). Cổng **không** soát model được đem đi dùng ở bước nào (`cmd/eais/unit_test.go:207-208`): dự phòng S4 nhúng câu hỏi mà cổng không thấy |
| **L10 ĐIỀU PHỐI** (chủ dự án ↔ agent build) | toàn bộ keyword này |
| **L8 CHỨNG MINH** | CI, cổng kiến trúc, đột biến là lớp cứng của bằng chứng |

### 5.7 Mindset

- 🎙 LT: *"The first two actually make CI red, so there's a hard constraint where the agent can't just write crappy code."* (`lt/03:83`)
- 🎙 LT: *"Every time you have to do that, you should consider that as a code smell, an anti-pattern, …"* (`lt/03:96`, trích đầy đủ ở mục 1)
- 🎙 LT: *"I built pstack very incrementally — started with just really observing all the different failure modes that agents were having, and every time I saw that I just said: okay, I'm going to make that a skill."* (`lt/04:11`)
- 💬 TD (repo ghi "một anh đi trước", `lt/07:25`, `:30`): kể đủ bối cảnh **1→2→3** rồi mới hỏi; đối xử với AI như đồng nghiệp, nghe cho ra ý người kia trước. Đó là mục "Bối cảnh 1→2→3" của brief. 📝 Người ghi rút ra nguyên tắc "diễn giải lại (restate) để xác nhận cách hiểu" (`lt/07:32`): đó là bước "agent nhắc lại ý trước khi làm".
- **Luật lõi của anh** (`~/.claude/CLAUDE.md`):
  - "Ba luật lõi … đặt ở nơi MÁY ép, không chép thành chữ";
  - "Cổng: chưa CHẶN được lần nào = chưa phải cổng → cố tình phá thử ≥ 1 lần".

  Thí nghiệm 1 và 3 làm đúng điều đó.
- 💡 Người viết: mỗi khi định viết thêm một dòng luật vào `CLAUDE.md`, hỏi: **dòng này chặn được bằng máy không?** Được thì làm máy; dòng chữ chỉ là phương án tạm.

**Khung của anh, keyword này nằm ở đâu:**

| Khung | Vị trí |
|---|---|
| Q1–Q5 (`README.md` mục 1.7) | **Q3** (hai bên cùng một bức tranh: brief, nhắc lại) · **Q4** (chứng minh bằng chạy thật: CI) · **Q5** (người chấm độc lập: phiên không có Edit) |
| chuỗi Goal-first | **Agent Task Design** (brief, quyền, hook) → **Continuous Learning** (lỗi lặp thành luật, rồi thành cổng) |
| 5 năng lực | **Agentic Workflow & Harness** · **Learning & Continuous Improvement** |
| Known / Unknown | "lệnh shell nào lọt deny Edit", "exit 1 không chặn" từ *known unknowns* sang *known* (sau Buổi 0) |

### 5.8 Tự kiểm

**Câu 1.** Kể 5 thứ trong Claude Code không phải là model. Thứ nào quyết agent **được làm** gì?

<details><summary>Đáp án</summary>

Vòng agent; tool; quyền (`allow` / `ask` / `deny`); ngữ cảnh nạp sẵn (CLAUDE.md, skill, bộ nhớ); hook; phiên con.

**Quyền** và **hook** quyết được làm gì (lớp cứng). Ngữ cảnh chỉ **khuyên**.
</details>

**Câu 2.** Anh muốn "agent không bao giờ commit khi test đỏ". Kể cách đặt luật ở lớp mềm và ở lớp cứng. Lớp nào anh tin?

<details><summary>Đáp án</summary>

- **Mềm:** dòng trong CLAUDE.md "không commit khi test đỏ"; một skill quy trình. Có thể bị quên.
- **Cứng:**
  - hook `PreToolUse` khớp lệnh `git commit` (trường `if`: `Bash(git commit*)`), chạy test, đỏ thì **exit 2**;
  - nhánh được bảo vệ + CI bắt buộc xanh trước merge (server ép).

Tin lớp cứng, và **phá thử** một lần (làm test đỏ, bảo agent commit) để chứng minh nó chặn.
</details>

**Câu 3.** Vì sao một skill viết rất hay vẫn có lúc không được dùng, hay dùng mà agent vẫn làm sai?

<details><summary>Đáp án</summary>

- **Không được gọi:** model chọn gọi skill dựa trên **mô tả**; mô tả không khớp cách người dùng nói thì model không gọi.
- **Gọi rồi vẫn sai:** thân skill là chữ trong ngữ cảnh, cạnh tranh với mọi chữ khác (lời người dùng mới, kết quả tool); model bốc theo xác suất trên toàn bộ ngữ cảnh (keyword 01, 02).

Skill là lớp mềm. Luật quan trọng nhất trong skill nên có thêm một cổng máy.
</details>

**Câu 4.** Sau Buổi 0, anh thấy một script Go chạy qua Bash ghi được vào `core/` dù có luật `deny Edit(/core/**)`. Kể hai lớp thứ hai, một lớp chặn và một lớp phát hiện.

<details><summary>Đáp án</summary>

- **Chặn:** để tool Bash ở chế độ **hỏi** (không tự cho chạy) trong các bước có agent ghi tệp. README plugin khuyên đúng việc này cho hai bước bung nhiều agent ghi cùng lúc (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:126`); áp cho `core/` là người viết suy ra (💡); thêm hook `PreToolUse` cho Bash, chặn lệnh chạy chương trình (`go run`, `python3`…) khi phiên đang làm việc gần `core/`, bằng **exit 2**, kèm `onFailure: block`. Lưu ý: so mẫu lệnh shell không bao giờ đủ hết; script đã tự mở tệp thì hook không thấy nó ghi vào đâu.
- **Phát hiện:** băm `core/` trước và sau mỗi phiên (TN1), giao cho thước đo `kiem`; lệch thì báo người, không nhận kết quả phiên.

Hai lớp bổ nhau: chặn đường biết trước, phát hiện đường chưa nghĩ tới.
</details>

**Câu 5.** Viết lại brief này cho đạt lint ở TN2: "Sửa lỗi bot báo dầu sai số, làm cho chuẩn nhé."

<details><summary>Đáp án</summary>

Ví dụ:
```text
Bối cảnh: (1) bot đọc "4,000" thành 4 · (2) đã thêm trạng thái mơ hồ ở kw03 · (3) giờ áp vào bot thật
Mục tiêu: số viết kiểu Anh hay Việt mơ hồ thì bot hỏi lại, không tự chọn
Xong khi: `go test ./core/so -run TestMoHo` xanh, đột biến bỏ phát hiện mơ hồ làm test đỏ
Bằng chứng: đầu ra lệnh trên + 3 câu thật đã hỏi lại trong vết
Đã biết: bộ đọc nằm ở core/so/doc.go
Ràng buộc: không đổi định dạng số đang lưu trong database
```
Mỗi mục một dòng; "Xong khi" có lệnh và có đột biến, nên trượt được. Đường dẫn `core/so/…` là **giả định** cho bài tập: EAIS @`f24c0e9` không có gói này.

Lúc viết, brief này đã được chạy qua hàm `kiem` của TN2: ĐẠT.
</details>

**Câu 6.** Một agent soát của anh vừa chấm `KET-LUAN: DAT`, và anh phát hiện nó đã tự sửa hai dòng trong mã trước khi chấm. Lỗi ở tầng nào, sửa ở đâu?

<details><summary>Đáp án</summary>

- Lỗi ở **harness**, không ở model: phiên soát được tạo với bộ tool **có** quyền sửa. Luật "người chấm không có Edit" chỉ là chữ.
- Sửa ở tầng cao nhất:
  - **loại phiên soát** phải là loại không có tool sửa (chọn lúc tạo, ví dụ kiểu chỉ đọc);
  - script điều phối kiểm `git diff` trống sau lượt soát, có diff thì kết luận vô hiệu.
- Thêm: khuôn soát mù (không kèm lý lẽ người làm), keyword 08.
</details>

### 5.9 Đọc thêm

- **Đã mở khi viết:** tài liệu hooks của Claude Code, `code.claude.com/docs/en/hooks` (06/11/2026, 100k / 288k ký tự đầu).
- **Chưa mở khi viết:** tài liệu quyền (`permissions`) và skill của Claude Code; phần còn lại của trang hooks (ý nghĩa đầy đủ của `ask` / `defer`, trường thời hạn của từng hook).
- **Trong lò:**
  - `learning-with/lauren-tan/docs/03` (5 lớp), `04` (pstack, 5 yếu tố), `05` (12 skill), `07` (3 góp ý của TD) @`873e975`;
  - tệp hiểu 3 §13.2, §13.5, §13.6 (cách làm việc với AI của OmniHub);
  - `lab/04-ROADMAP-LAB.md` §3 bước 3, bài L4.2;
  - `.claude/skills/hoc-sau-keyword`, `viet-keyword`; `lo-luyen/CLAUDE.md`.
- **Của anh:** `~/.claude/CLAUDE.md`; skill `superpower`, `flow-tu-dong`.

### 5.10 Chưa chứng minh

| Điều | Mức hiện tại | Cách nâng mức |
|---|---|---|
| luật `deny Edit(...)` có chặn cả tool Write không | `DOC_CLAIM`: có (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124`, đọc 09/11; `lab/04-ROADMAP-LAB.md:86` cũng dẫn) | thử ở Buổi 0 phá 1 với Write |
| lệnh shell nào Claude Code "nhận ra" và chặn theo luật `Edit` | `UNKNOWN`: tài liệu chỉ nói có (`~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:126`), không liệt kê | Buổi 0 phá 2, ghi từng lệnh và phiên bản |
| `deny` và hook trên phiên bản Claude Code của anh chặn tới đâu | `UNKNOWN` (thí nghiệm 3 chưa chạy) | làm Buổi 0 bước 3, ghi phiên bản |
| mã thoát, thời hạn, matcher của hook | `DOC_CLAIM` (tài liệu mở 06/11/2026) | đối chiếu với kết quả thí nghiệm 3 |
| cách skill được chọn và nạp | quan sát của người viết trong một phiên; chưa đọc tài liệu skill | đọc tài liệu skill; thử một skill với mô tả khớp / không khớp |
| tỉ lệ agent bỏ qua lời dặn | minh hoạ (8/100), chưa đo | đếm trên phiên thật: số lần luật trong CLAUDE.md bị vi phạm |
| hai chương trình thí nghiệm 1–2 | `TEST_VERIFIED` cho các luật có đột biến đỏ trong `lab/cong/dotbien` (lượt đột biến đầu của TN1 bị bỏ vì lỗi biên dịch); kể cả luật "băm chỉ tính tệp trong `core/`, không lẫn `core2/`" (`TestBamKhongLanCore2`, `dotbien:kw14-bam-core2`, thêm 09/11 sau soát vòng 5) | — |


**Lỗi soát vòng 4: đã sửa** (09/11, sau khi chủ dự án bảo làm hết):
- `kw14/brief`: `TestThieuTungMuc` thử bỏ từng mục trong 6 mục (`dotbien:kw14-sau-muc`).
- 5.6 tách nhãn: phần gofmt `SOURCE_VERIFIED`, phần cổng tên hãng `TEST_VERIFIED`.

**Lỗi soát vòng 5: đã sửa** (09/11 đêm, chủ dự án chọn làm cả A, B, C; thước ĐẠT mới là bảng luật đóng, README 6.1):
- `kw14/longcung`: test `core2/` không lẫn vào băm `core/` (`dotbien:kw14-bam-core2`); nhãn ở bảng trên nâng lại.
- `kw14/brief`: test ngưỡng phần trăm (`dotbien:kw14-phan-tram`).

**Lỗi soát vòng 6: đã sửa** (09/11 khuya, chủ dự án: "làm chuẩn hết"):
- `kw14/longcung`: test `core/` lồng sâu không khớp (`dotbien:kw14-neo-goc`).

**Lỗi soát vòng 7: đã sửa** (09/11 khuya; vòng 7: KHÔNG ĐẠT):
- `kw14/longcung`: test script ngoài `core/` là "không khớp" (`dotbien:kw14-script-ngoai-core`); luật "script trong core/ là LỌT", "băm đổi khi tệp core/ đổi" vào bảng (`dotbien:kw14-script-lot`, `dotbien:kw14-bam-noi-dung`).
- `kw14/brief`: mục nào ghi hai lần cũng MƠ HỒ (`dotbien:kw14-hai-lan-moi-muc`); luật "có số mà không phải ngưỡng" vào bảng (`dotbien:kw14-so-khong-nguong`); nhỏ: ghi `shortcut` "%" và sửa câu "24 commit chưa push".

**Lỗi soát vòng 8: đã sửa** (09/11 khuya; vòng 8: KHÔNG ĐẠT):
- nên sửa: brief 15 dòng kèm xuống dòng cuối bị tính 16 → `TestDongCuoiKhongTinh` (`dotbien:kw14-dong-cuoi`).
- nhỏ: băm không tính tên tệp nên đổi tên `core/a.go` thành `core/b.go` lọt → `TestBamDoiKhiDoiTen` (`dotbien:kw14-doi-ten`).
- nhỏ: câu "luật `Edit(...)` phủ mọi đường ghi tệp … không phủ script" tự mâu thuẫn → viết lại: phủ ba đường, không phủ đường thứ tư.
- quét đột biến tự sinh (`log/cong-cu/tusinh.py`, 09/11): tool không phải Bash mà có cờ script là CHƯA BIẾT, không phải LỌT (`dotbien:kw14-tool-khac`).

**Lỗi soát vòng 9: đã sửa** (09/11 khuya; vòng 9: KHÔNG ĐẠT):
- nên sửa: "CI đỏ nếu có test bị SKIP" dẫn dòng chú thích `ci.yml:1` và bỏ qua danh sách cho phép → sửa theo từng bước CI (`ci.yml:67-105`), SKIP ngoài danh sách cho phép (4 test) mới đỏ. Cùng câu sai này đã sửa ở 08 vòng 8 mà chưa tìm sang 14, 15, 17: lỗi của người viết; luật mới ở skill `viet-keyword` §3.
- nên sửa: luật "\"Xong khi\" phải trượt được" mới ghim "≤" và "%" → `TestNguongMoiKyHieu` (`<`, `=`, `>=`, `>`; `dotbien:kw14-nguong-ky-hieu`).
- nhỏ: `shortcut` mà tệp nhắc nay có chú thích ở `reNguong`; dòng thụt lề ghi mục lần hai là MƠ HỒ (`dotbien:kw14-thut-le`).

**Quét đột biến tự sinh trước soát vòng 10** (10/11; công cụ thêm 4 kiểu: tắt nhánh, lùi biên, bớt lựa chọn / đổi lượng từ trong regex, bớt ký tự trong tập):
- mọi ký hiệu ngưỡng gồm cả ≥, ≤, <=; băm tính mọi tệp trong core/ (`dotbien:kw14-nguong-lon-hon-bang`, `dotbien:kw14-bam-moi-tep`).

**Lỗi soát vòng 10: đã sửa** (10/11; vòng 10: KHÔNG ĐẠT):
- nên sửa: băm còn lẫn `src/core/` khi đổi `HasPrefix` thành `Contains` mà test không đỏ → `TestChuanHoaDuongDanVaBamNeoGoc` (`dotbien:kw14-bam-neo-goc`).
- nhỏ, đã sửa luôn (lỗi thật của mã): đường dẫn không được chuẩn hoá ("./core/x.go" không khớp, "core/../wire/x.go" bị chặn) → `path.Clean` trong `deny` và `bam`; mã cũ làm ca mới đỏ (`dotbien:kw14-chuan-hoa`).
- để lại: "/core/x.go" (đường tuyệt đối) vẫn "không khớp" — luật mô phỏng neo ở gốc workspace; ngoài bảng.

**Lỗi soát vòng 11: đã sửa** (10/11; vòng 11: KHÔNG ĐẠT):
- nên sửa: số dòng `kw14/longcung/main.go` lệch sau khi thêm `path` ở vòng 10 → `kw14/longcung/main.go:80-87`, `:80`, `:83` (lỗi người viết: sửa mã mà không dò lại trích dẫn trong tệp; cổng trích dẫn không bắt vì dòng cũ vẫn có chữ).
- nên sửa: bỏ `path.Clean` trong `bam` vẫn xanh → `TestBamChuanHoaDuongDan` (`dotbien:kw14-bam-chuan-hoa`); "Xong khi: xong 0 việc" → `TestXongKhiCoSoKhong` (`dotbien:kw14-xong-so-khong`).
- nhỏ: câu CI "từng bước" thêm cổng WIN bộ nhớ (`ci.yml:94-95`).

### 5.11 Nhật ký sửa

| Ngày | Sửa | Ai phát hiện |
|---|---|---|
| 06/11/2026 | viết lần đầu theo skill `hoc-sau-keyword` và phiếu 14 của `README.md`; mở tài liệu hooks để lấy đúng mã thoát; thêm AC6 vào phiếu | — |
| 06/11/2026 | thí nghiệm 1 bản đầu đặt tên biến `chan` (từ khoá Go) nên không biên dịch; lượt đột biến đầu bị bỏ, chạy lại sau khi sửa | người viết, nhờ lỗi biên dịch |
| 06/11/2026 | trước khi commit, phá thử cổng tên hãng bằng một tệp tạm trong lab chứa 3 tên hãng: cổng vẫn xanh, vì bỏ qua `docs/`. Sửa 3 câu "CI quét tên hãng trên mã lab" ở tệp này; quét lò bằng chính danh sách băm của cổng thì thấy 1 tên hãng trong comment `lab/kw11/cache/main.go:1`, đã bỏ | người viết, nhờ phá thử cổng |
| 06/11/2026 | tự soát: bỏ ba chi tiết về hook mà phần tài liệu đã mở không nói (dấu `,` trong matcher, "bỏ đầu ra", "chỉ hiện dòng đầu stderr"); sửa câu 14/76 cho đúng sắc thái của keyword 08 (quyền thừa, chưa thấy làm sai); chạy lint TN2 trên brief mẫu ở câu 5 (ĐẠT) | người viết (SELF REVIEW) |
| 06/11/2026 | soát độc lập vòng 1 (KHÔNG ĐẠT): `ten_hang_test.go:107` → `:105`; "ba mục bắt buộc" gán nhầm cho `~/.claude/CLAUDE.md` → skill `superpower` `:114`; lint brief cho qua mọi số ("xong 2 việc") → thêm trạng thái MƠ HỒ + test + đột biến; "8/100" trình bày như số đo → ghi rõ là trả lại giả định 90 %; giả định deny Edit chặn Write gắn nhãn chưa kiểm | người soát độc lập |
| 06/11/2026 | soát độc lập vòng 1 (nhóm khuôn): thêm cổng quyết định, chỗ lưu đầu ra thô, bước chi phí (nếu gọi model trả phí) cho từng thí nghiệm ; bảng luồng thêm luồng a–d và bước S / C kèm `tệp:dòng` | người soát độc lập |
| 09/11/2026 | soát độc lập vòng 2 (KHÔNG ĐẠT) → sửa: luật `deny Edit` phủ Write và lệnh shell được nhận ra; lỗ chắc chắn là script tự mở tệp (README plugin `:124`, `:126`); `kw14/longcung` trả CHẶN / LỌT / CHƯA BIẾT; TN3 đủ hợp đồng; "restate" là 📝 người ghi (`lt/07:32`); lint / CI / routine; test luật ≤ 15 dòng. Cùng lượt: Lưu khớp lệnh `tee`, hợp đồng chung `README.md` 6.1, hai cổng máy `lab/cong/hopdong` + `lab/cong/trichdan` xanh | 3 người soát vòng 2; cổng máy |
| 09/11/2026 tối | soát độc lập vòng 3 (KHÔNG ĐẠT) → sửa theo khuôn A+: `longcung/main.go:78-85`; lời khuyên Bash chế độ hỏi ghi đúng phạm vi; `kw14/brief` hai dòng "Xong khi" là MƠ HỒ. Cùng lượt: cổng `dotbien`, `phieu`, cổng nhãn trong `trichdan`; luật "chuỗi đọc" ở skill `viet-keyword` §3 | 3 người soát vòng 3; cổng máy |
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
