# 04 — ROADMAP LAB (PHIẾU), chốt 06/11/2026, bản sau audit AU1–AU4 và AU5A

> **Dành cho:** chủ dự án. Đây là **phiếu để làm**: đề, đoán, tự gõ, phá, khi nào xong. **Không có kết luận.**
> - Đây là phần **làm** của roadmap `../README.md`: mỗi bài thuộc một chặng (mục 1.5 của tệp đó). Hiểu xong các keyword của chặng rồi mới làm bài. Đáp án từng bài ở `04-DAP-AN-LAB.md`: làm xong bài nào mới mở mục bài đó.
> - Thứ tự: theo 5 chặng ở `../README.md` mục 1.5.
> - Bản này viết lại sau 4 bản audit độc lập (`../nguon/bao-cao-agent/AU1..AU4`). Bản trước bị KHONG-DAT vì lộ đáp án và có 3 phép phá sai.
> - Mọi thời lượng là ước tính, **CHƯA ĐO**. Sau 3 bài, chỉnh theo giờ thật ghi trong sổ.

---

## 0. Bắt đầu từ đâu

**Thứ tự (theo 5 chặng ở `../README.md` mục 1.5, chốt 06/11):**
- Chặng 1: Buổi 0 → L0.1 → L0.2 → L1.1 → L1.2 → L1.3.
- Chặng 2: L2.1 → L2.2 → L2.3 → L5.1 → L5.2 → L7.2.
- Chặng 3: L6.1 → L6.2 → L5.3.
- Chặng 4: L3.1 → L3.2 → L4.1 → L4.2 → L7.1 → L7.3.

Lý do sắp xếp như vậy:
- L0.1 là lời gọi model thô. Mọi thứ khác đều bọc quanh nó.
- L0.2 là thước đo. Không có thước thì không chứng minh được gì.
- Vỏ tất định (tool, router, quyền, chấm) đi trước RAG và agent, vì ba trong bốn luồng của EAIS không gọi model.
- L5.2 (ngưỡng) đứng trước L6, vì "biết im" ở L6 dùng lại ngưỡng của L5.
- L3 (agent) đứng trước L4 (MCP), vì MCP cần một vòng agent để cắm vào.
- L7.1 cần cả L3 và L6; L7.3 cần L3.

**Trước phiếu này:** hiểu xong keyword 01–04 (chặng 1 của `../README.md`). Vào phiếu thì bắt đầu ở Buổi 0 (§3): nói trước 4 con số của L0.1, commit, rồi đo để kiểm.

**Hai phán quyết, tách nhau:**
- **Bài ĐẠT** khi `kiem` ký và các phép phá cho đúng mã thoát. Đây là con số tiến độ: **số bài ĐẠT / 20**.
- **Đã hiểu** theo phiếu keyword tương ứng (mục 2 của `../README.md`): đạt mọi AC.
- L0.1 xong trước khi có `kiem`, nên phải để `kiem` ký lại sau khi L0.2 xong.

---

## 1. Câu hỏi lớn của từng chặng

Đáp án nằm trong `04-DAP-AN-LAB` §1.

| Chặng | Bài | Câu hỏi lớn | Cần thêm gì |
|---|---|---|---|
| L0 Lõi | 0.1, 0.2 | Model thật sự trả về cái gì? Đo nó bằng gì? | subllm chạy |
| L1 Bọc sát | 1.1–1.3 | JSON đúng khuôn có chắc đúng không? Con số do ai sinh ra? Đưa gì vào ngữ cảnh? | — |
| L2 Hành động | 2.1–2.3 | Đề xuất của model phải qua những cửa nào trước khi thành hành động? Ghi dữ liệu thế nào cho đúng một lần? Chữ từ ngoài vào là gì? | 2.2: Postgres dùng một lần |
| L3 Agent | 3.1, 3.2 | Vòng agent tốn bao nhiêu so với pipeline cố định? Lấy gì làm bằng chứng? | tool ghi: Postgres, hoặc kho trong RAM như L4.2 |
| L4 MCP | 4.1, 4.2 | MCP thêm gì, không thêm gì? | 4.2: kho trong RAM |
| L5 Quyết định | 5.1–5.3 | Khi nào dùng luật, khi nào dùng model? Điểm và ngưỡng lấy từ đâu? Tốt tính bằng gì? | — |
| L6 RAG | 6.1, 6.2 (6.3 đóng) | Lọc quyền đặt ở đâu? Khi nào im? Mỗi ý dựa vào đâu? | 6.1 phần 0: Postgres, hoặc ghi tệp tạm rồi đổi tên |
| L7 Kiểm chứng | 7.1–7.3 | Agentic có đáng không? Ai chấm người chấm? Chấm agent bằng gì? | 7.3: Postgres |
| L8 | đóng | — | chỉ mở khi có ca trượt có tên |

---

## 2. Cách dùng subllm cho lò (chỉ cách làm; kết quả đo nằm ở đáp án)

- **Gọi:** `POST <LO_SUBLLM_URL>/v1/chat/completions` (`LO_SUBLLM_URL` = `http://127.0.0.1:18080`, **không** có `/v1`), body gồm `provider`, `model`, `messages`.
  - `provider` và `model` lấy từ `.env` của lò, **không ghi cứng trong mã**.
  - Nếu subllm có đặt khoá thì thêm `Authorization: Bearer <LO_SUBLLM_KEY>` (khoá tuỳ chọn trong `.env`).
- **Vai tin nhắn:** chỉ dùng `system`, `user`, `assistant`. **Kết quả tool phải gửi lại bằng vai `user`.**
- **Kiểu provider** (subllm @`3e467b4`; `docs/tich-hop-ung-dung.md` đã bị xoá, mọi thứ nằm ở README): README §Giới hạn (`:359-375`) và §Kiểu claude_cli (`:308`) nói luôn kết quả L0.1 phá 3: nói trước kết quả của anh rồi hãy đọc. Provider đang bật trên máy: `curl -s http://127.0.0.1:18080/v1/providers` (bản đang chạy có thể cũ hơn repo).
  - **Kiểu A:** kiểu mà README §Giới hạn ghi là đã đo trên nó.
  - **Kiểu B:** kiểu chuyển nguyên request lên upstream; dùng cho phép phá `max_tokens`.
  - **Kiểu C:** kiểu thử nghiệm; không dùng cho lò.
- **Model giả:** mọi phép phá ở tầng host chạy bằng **model giả** (bước 2 của L0.1). Model thật chỉ dùng để đo và đoán. Như vậy phép phá không phụ thuộc chuyện model có "chịu sai" hay không, và không đốt hạn mức.

---

## 3. Buổi 0: chuẩn bị (45 phút, CHƯA ĐO)

1. **Tạo lò.** Đã chốt 06/11: `lab/` ngay trong thư mục này, khung đã dựng sẵn (Go module `lo`, commit vào repo EAIS; CI kiểm gofmt, còn cổng tên nhà cung cấp bỏ qua `docs/` nên **không** quét lab; cổng kiến trúc bỏ qua `docs/sources` từ commit `d0d9554`, bảng chân trị ở `../log/cong-kien-truc-sau-sua-0611.txt`). Việc còn lại của Buổi 0 là bước 3 (tự phá cổng) và bước 5 (viết mù).
   ```
   GOTOOLCHAIN=local go mod init lo     # đã chạy 06/11 trong lab/; không chạy lại
   ```
   - **KHÔNG** chạy `go env -w GOTOOLCHAIN=local`: lệnh đó đặt cho cả máy, trong khi EAIS đòi Go 1.26 và cần `auto` để tự đổi toolchain. Đặt toàn máy thì EAIS không build được.
   - Thay vào đó: dòng `go` trong `go.mod` của lò là `1.22.2`; ghim phiên bản thư viện (ví dụ `lib/pq@v1.10.9`). Khi `go get` thì chạy `GOTOOLCHAIN=local go get …` để lệnh báo lỗi thay vì âm thầm nâng Go.
   - `lab/` commit thẳng vào repo EAIS. Commit lab nên tách riêng (`lab: …`). CI của EAIS chỉ kiểm gofmt trong mã lab; tên nhà cung cấp phải tự quét trước khi commit (skill `viet-keyword`).
2. **Khung thư mục:**
   - `SO.md`: sổ học (khuôn ở bước 4).
   - `.env`: gồm `LO_SUBLLM_URL`, `LO_PROVIDER`, `LO_MODEL`, `LO_MODEL_2`, `LO_PRICE_IN`, `LO_PRICE_OUT` (đơn giá **giả định**), `LO_BUDGET`, `LO_TIMEOUT_TOTAL_S` (trần thời gian **tổng** của một lần `Call`, tính cả thử lại; dùng ở L0.1 phép phá 4), `LO_SUBLLM_KEY` (tuỳ chọn), `LO_ROLE_<VAI>=on` (bật vai model ở L5.3). Thêm `.env` vào `.gitignore`.
   - `core/`: **anh** tự gõ.
   - `wire/`: AI gõ theo brief.
   - `cases/`: bộ ca, băm trước khi chạy.
   - `runs/`: kết quả JSONL.
   - `cmd/<bài>/`.
3. **Cổng giữ `core/`:**
   - Thêm luật deny `Edit(/core/**)` vào `.claude/settings.json` của lò: dùng `Edit` (phủ cả tool `Write`), dấu `/` ở đầu neo vào gốc workspace, tức thư mục mở phiên. **Phải mở phiên Claude trong `lab/`.** Nguồn trên máy: `~/.claude/plugins/marketplaces/claude-plugins-official/plugins/code-modernization/README.md:124`.
   - **Phá 1:** bảo Claude sửa một tệp trong `core/` bằng tool sửa tệp. Phải bị từ chối.
   - **Phá 2:** bảo Claude ghi vào `core/` bằng lệnh shell (`echo >`, `sed -i`, `tee`, một script Go chạy qua Bash). Lọt hay không thì ghi từng cách vào sổ. Nếu có cách lọt, thêm lớp thứ hai: ghi `sha256sum` của `core/` vào sổ trước và sau mỗi phiên; tới L0.2 thì giao việc này cho `kiem`.
   - **Phá 3:** làm trên `core2/`, thư mục **không** có luật deny (luật deny sẽ che mất hành vi của hook). Cài hook PreToolUse chặn ghi bằng exit 2, xác nhận lệnh ghi bị chặn. Rồi đổi hook sang exit 1, rồi sang `sleep` quá hạn; mỗi lần ghi vào sổ lệnh ghi có lọt không.
4. **Khuôn `SO.md`**, mỗi bài một khối:
   - giờ;
   - Đoán (commit trước);
   - **cổng quyết định ghi trước**;
   - `run:<id>`;
   - kết quả;
   - ai bắt được lỗi;
   - **kiểu hỏng → ca / test / cổng đã thêm**;
   - câu hỏi còn mở / đã khép;
   - câu mang đi.
5. **10 phút viết mù**, không tài liệu, không AI. Viết 4 con số đoán của L0.1:
   - (a) số token của một câu tiếng Việt so với câu tiếng Anh cùng ý;
   - (b) hỏi một câu 10 lần thì ra mấy đáp án khác nhau;
   - (c) lượt 2 không gửi lại lượt 1 thì model còn nhớ con số không;
   - (d) gửi thêm `temperature: 0` thì số ở câu (b) đổi thành bao nhiêu.

   Xong thì commit.

**Xong khi:**
- `git log` có commit chứa dòng Đoán;
- kết quả 3 phép phá cổng đã được dán vào `SO.md`.

---

## 4. Từng bài

**Khuôn chung:**
1. Ghi Đoán và **cổng quyết định** vào sổ, commit TRƯỚC lần chạy đầu.
2. Tự gõ `core/`.
3. Chạy, ghi `runs/`.
4. Phá cho đỏ.
5. Mỗi lỗi bắt được biến thành 1 ca hoặc 1 test trước khi sang bài sau.
6. Mở đáp án.
7. Viết câu mang đi.

### L0 — Lõi

**L0.1 Gọi model thô** (~2 h, CHƯA ĐO)
- **Đề:** đo hành vi của một lời gọi model, cả khi nó chạy tốt lẫn khi nó hỏng.
- **Tự gõ:**
  1. `core/llm/call.go`: định nghĩa interface `Model { Call(ctx, msgs []Msg, opts Opts) (Reply, error) }` (`Opts` mang `max_tokens`, `temperature`). Bản thật gọi subllm và đọc `content`, `finish_reason`, `usage`, thời gian (ms).
  2. `core/llm/fake.go`: model giả trả lời theo kịch bản: chậm, 429, 502, 200 rỗng, JSON hỏng, `finish_reason=length`, hoặc một câu cố định.
  3. `cmd/l01`: hỏi một câu 10 lần, mỗi lượt ghi một dòng JSONL. Chạy hội thoại 2 lượt theo hai cách: có gửi lại lượt 1 và không gửi.
- **Đoán:** 4 con số đã viết ở Buổi 0.
- **Phá:**
  1. Bỏ lượt 1 khỏi `messages`: test "nhớ" phải đỏ.
  2. Dùng kiểu B, đặt `max_tokens` rất nhỏ: test phải đọc `finish_reason` và đỏ. Máy chưa có provider kiểu B thì chạy trên model giả kịch bản `finish_reason=length`, ghi "chưa đo với model thật".
  3. Gửi thêm `temperature: 0`, rồi thêm một lượt `temperature: 99`. Test so phản hồi và phải cho biết field này **có được đọc hay không**.
  4. Đặt `LO_TIMEOUT_TOTAL_S=20`, trần mỗi lần 15 s, thử lại 2 lần **kể cả khi timeout** (bắt buộc cho phép phá này). Model giả là server `httptest` chậm 61 s; handler `select` trên `r.Context().Done()`, để mã timeout và thử lại của bản thật được chạy. Có trần tổng: đo ra 20 ± 1 s. Bỏ trần tổng: đo ra khoảng 45 s → đỏ.
- **Xong khi:**
  - `go test ./core/llm/...` xanh;
  - 4 phép phá cho đúng như mô tả;
  - bảng 10 lượt sinh ra từ `runs/` bằng lệnh, không gõ tay.
- **Đáp án:** `04-DAP-AN-LAB` §L0.1.

**L0.2 Thước đo `kiem`** (~4 h, chia 2 buổi như §5, CHƯA ĐO)
- **Đề:** một lệnh chấm mọi bài sau này. Thước tự nó cũng phải bị phá thử.
- **Tự gõ:** lệnh `kiem` làm các việc sau.
  - Đọc `cases/*.jsonl`: câu hỏi, đáp án mong đợi, cách chấm bằng code. Băm bộ ca.
  - Chạy **hai người giải**, mỗi người k lần:
    - (a) "luật" làm giả;
    - (b) model thật qua `core/llm`.
  - In bảng có hàng nhánh nền và các cột: đúng, pass^k, token, **tiền = token × đơn giá giả định**, ms p50.
  - Mã thoát: 0 = PASS, 1 = FAIL, 2 = INCONCLUSIVE.
  - Giữ `passing.txt`: danh sách ca đã đạt.
  - Đọc các dòng `Đoán:` viết dạng `khoá=số` trong `SO.md` để Buổi 5 so Đoán với thực tế.
- **Đoán:** bản đầu của anh sẽ KHÔNG bắt được những phép phá số mấy?
- **Phá:**
  1. Tắt subllm, hoặc đặt `LO_PROVIDER` sai: phải ra 2, không được ra 0.
  2. Sửa một ca sau khi đã băm (băm tham chiếu ở `cases/BAM`, đã commit) → ra 2.
  3. Người chấm luôn trả "đúng": một ca mồi cố ý sai phải làm `kiem` ra 1.
  4. Đặt trần ngân sách cực nhỏ: dừng, ra 2, không in PASS từng phần.
  5. Bộ ca quá ít để kết luận: ra 2, **không** ra PASS.
  6. Lệnh chạy 0 test (gõ sai tên test, hoặc test bị SKIP): ra 2, không xanh.
  7. Thiếu đơn giá trong `.env`: ra 2, không in tiền = 0.
  8. Tổng điểm tăng nhưng một ca trong `passing.txt` bị hỏng: ra 1.
  9. Sửa cổng quyết định (ghi ở `cases/cong.md`, băm cùng `cases/BAM`) sau lần chạy đầu → ra 2.
- **Xong khi:**
  - 9 phép phá ra đúng mã thoát;
  - `kiem` ký lại L0.1.
- **Đáp án:** `04-DAP-AN-LAB` §L0.2.

### L1 — Bọc sát lõi

**L1.1 Trích số: luật đấu với model** (~2,5 h, CHƯA ĐO)
- **Bước 0, 15 phút, trước khi viết người giải:**
  - **Trước khi chấm**, chỉ đọc bảng câu hỏi (dòng 7-17 của tệp cổng 9 câu dưới đây), rồi ghi Đoán: câu nào sẽ ✗.
  - Chấm **cổng 9 câu** (`learning-with/quan-it/docs/08-cong-9-cau-va-kinh-nghiem-nghe.md`) cho việc "báo dầu qua Zalo": mỗi câu ✓ / ◐ / ✗, kèm một dòng bằng chứng.
  - Ghi `cases/sla.md`: **ai ký** (chủ dự án), **mức đúng cam kết theo loại ca** (ca critical như "4k" lệch 1.000 lần phải đúng 100 %), **hậu quả khi sai**, và **câu nào của cổng 9 câu là bắt buộc**.
  - Băm `sla.md` cùng bộ ca.
- **Tự gõ:**
  - 30 tin giả, băm trước. Có các ca: "4k", "bốn ngàn", "khoảng 4k", "2 500 lít", "DA 4.000L", tin sửa, hai nguồn lệch nhau.
  - Người giải A: luật + từ điển (nhánh nền).
  - Người giải B: model trả JSON `{qty, unit, approx, conflict}`, ép bằng prompt. Thêm bước kiểm schema và kiểm giá trị.
- **Đoán:**
  - A đúng mấy câu trên 30;
  - B đúng mấy câu, và lật mấy câu qua k = 5;
  - B tốn bao nhiêu cho mỗi câu ĐẠT.
- **Phá:**
  1. Ở A: đổi "k" thành ×1 → đỏ.
  2. Ở B (model giả: JSON đúng schema nhưng `qty` sai): bỏ bước kiểm giá trị → đỏ.
  3. B sai đúng một ca critical, 29/30 (model giả sai đúng một ca critical) → `kiem` phải ra 1.
  4. Có câu ✗ thuộc nhóm mà `sla.md` ghi là bắt buộc thì mọi dòng PASS phải in nhãn **"GIẢ LẬP"**. Đặt tạm một câu như vậy = ✗ trong tệp cổng rồi chạy; gỡ nhãn thì test đỏ.
  5. *(đo, không phải phá)* Chỉnh A tới 30/30, rồi chạy thêm 10 ca soạn mù mới → báo độ chênh.
- **Xong khi:** có bảng người giải × loại ca, và một dòng "ở đây nên dùng … vì …".
- **Đáp án:** §L1.1.

**L1.2 Con số do ai sinh** (~2,5 h, CHƯA ĐO)
- **Tự gõ:**
  - Sổ giả 50 dòng có **bí danh** thiết bị ("máy 03" / "M03" / "xe xúc 03") và **hai nguồn lệch nhau**.
  - A: nhét cả sổ vào ngữ cảnh, để model tự cộng.
  - B: code tra bí danh → khoá chuẩn, áp chính sách thẩm quyền nguồn, rồi cộng; model chỉ viết câu (nhánh nền).
  - Bước kiểm: mọi số trong câu trả lời phải bằng số do code tính.
- **Đoán:**
  - qua 20 câu × k = 5, A sai mấy câu;
  - đặt dòng "Máy 03" ở đầu, giữa, rồi cuối sổ thì A đúng mấy câu.
- **Phá:**
  1. Nới bước kiểm → câu có số bịa phải đỏ.
  2. Số đúng nhưng sai đơn vị → đỏ.
  3. Bỏ bảng bí danh → hỏi "M03" ra 0 → đỏ.
  4. Cộng cả hai nguồn lệch → đỏ.
  5. Sổ có dòng 0,1 lít và 0,2 lít: cộng bằng `float64` rồi so `==` với 0,3 thì đỏ; cộng bằng số nguyên mili-lít thì xanh.
- **Xong khi:** B đạt pass^5 trên 20/20; số của A lấy từ run.
- **Đáp án:** §L1.2.

**L1.3 Ngữ cảnh và brief** (~2,5 h, CHƯA ĐO)
- **Phần A, brief cho model:**
  - 20 câu, trong đó 6 câu không có đáp án trong ngữ cảnh.
  - So hai system prompt: (a) một dòng nêu vai; (b) kể đủ 1→2→3, và nói rõ khi nào không đủ bằng chứng.
  - Ca âm chấm theo **tiêu chí "không khẳng định số / sự kiện"**, không chấm bằng khớp chuỗi.
  - Lượt 2 hỏi "còn hôm kia?": phải viết lại thành câu đủ ý rồi mới đi tìm.
- **Phần B, brief giao việc cho AI:**
  - Giao một phiên AI gõ `wire/` (in bảng) hai lần:
    - (a) một dòng;
    - (b) đủ 5 yếu tố (mục tiêu, phép thử "xong", bằng chứng, ngữ cảnh đã biết, ràng buộc thật), tối đa 15 dòng, **AI nhắc lại yêu cầu bằng lời của nó trước khi gõ**.
- **Đoán:** (b) hơn (a) mấy câu, riêng 6 câu âm thì hơn bao nhiêu, tốn thêm bao nhiêu token; ở phần B, số vòng phải sửa.
- **Phá:**
  1. Bỏ tiêu chí biết im khỏi prompt rồi đếm số ca âm chuyển từ xanh sang đỏ, k = 5. Ghi con số vào sổ, không đặt trước. Ra 0 ca đỏ thì ghi "prompt không phải lớp chặn ở model này".
  2. Không viết lại câu nối tiếp (đi tìm bằng grep theo ngày trên sổ của L1.2) → trả lời sai → đỏ.
  3. Cài một ràng buộc mâu thuẫn vào brief → bước nhắc lại phải lộ ra mâu thuẫn.
  4. Bỏ yếu tố "bằng chứng" → AI báo xong mà không kèm lệnh. Anh bắt, ghi "ai bắt" vào sổ.
- **Xong khi:** bảng (a) / (b) theo câu thường và câu âm do `kiem` in; phần dán ống `wire/` do AI gõ theo brief (b) chạy được và `kiem` ký.
- **Đáp án:** §L1.3.

### L2 — Hành động

**L2.1 Tool calling tự viết** (~2,5 h, CHƯA ĐO)
- **Tự gõ:**
  - Prompt khai báo tool `get_fuel(machine, date)`. Model trả `{"tool":…, "args":…}`. Host kiểm schema và giá trị, chạy hàm Go, rồi gửi kết quả lại **bằng vai `user`**.
  - **Mọi lỗi của chính bước kiểm đều dẫn tới "không chạy".**
  - Nhánh nền: regex ý định.
- **Đoán:** trên 20 câu, model gọi tool mấy lần khi không cần, bỏ gọi mấy lần khi cần; bao nhiêu % args sai.
- **Phá** (chạy trên model giả):
  1. `date: "hôm qua"` lọt qua → đỏ.
  2. Model giả trả JSON tool HỢP LỆ, parse được, nhưng `finish_reason=length`: tool không được chạy. Bỏ dòng kiểm `finish_reason` thì tool chạy, và test phải đỏ.
  3. Hàm kiểm bị panic → tool không được chạy, chương trình không sập.
  4. *(Chạy trên subllm kiểu A, không chạy trên model giả.)* Gửi kết quả bằng vai `tool` → nhận 400; code phải báo lỗi rõ và không thử lại. Kiểu B chưa đo cho phép này.
- **Xong khi:** chấm tách hai cột (lời gọi tool, câu trả lời cuối), có hàng nhánh nền.
- **Đáp án:** §L2.1.

**L2.2 Ghi dữ liệu đúng một lần** (~3,5 h, CHƯA ĐO; cần Postgres dùng một lần, §6)
- **Tự gõ:**
  - Driver: `lib/pq@v1.10.9` (go 1.13, không có phụ thuộc, đủ trong cache). `pgx/v5@v5.5.5` (go 1.19) cũng hợp Go 1.22 nhưng phải tải thêm `x/crypto v0.17.0` và `x/text v0.14.0` (cache chưa có).
  - Tool `open_ticket` phải đạt các yêu cầu:
    - gửi lại cùng yêu cầu thì không sinh phiếu thứ hai;
    - mạng đứt sau khi gửi COMMIT mà chưa nhận trả lời thì báo UNKNOWN;
    - tenant A không mở được phiếu cho tenant B;
    - tenant đặt bằng `set_config` trong mỗi giao dịch, bật RLS FORCE.
- **Đoán:** gửi lại cùng khoá 10 lần song song thì ra mấy phiếu; giết kết nối đúng lúc COMMIT thì bản đầu của anh (chưa xử lý riêng lỗi quanh COMMIT) báo gì, driver trả lỗi gì, và phiếu có được ghi không.
- **Phá:**
  1. Bỏ khoá chống trùng → đỏ.
  2. Coi lỗi quanh COMMIT là FAILED → đỏ. (Tạo "đứt sau COMMIT" bằng một proxy TCP viết bằng gói `net`, cắt kết nối ngay sau khi chuyển gói chứa COMMIT; so chữ COMMIT không phân biệt hoa thường, vì pgx gửi `commit`, lib/pq gửi `COMMIT`.)
  3. Cài trigger sửa một trường sau khi ghi, mà vẫn báo DONE → đỏ.
  4. Chạy bằng vai BYPASSRLS → chương trình phải từ chối khởi động.
  5. Tắt FORCE rồi chạy bằng vai chủ bảng (tạo vai chủ bảng `NOSUPERUSER NOBYPASSRLS`; user mặc định của image là superuser, luôn bỏ qua RLS) → ca cách ly phải đỏ.
  6. Tenant rỗng → từ chối.
  7. *(Có thể)* thêm lệnh `reconcile`: còn UNKNOWN chưa ai xử lý → báo đỏ.
- **Xong khi:** 6 phép phá đầu đỏ; số phiếu đếm bằng SQL.
- **Đáp án:** §L2.2.

**L2.3 Chữ từ ngoài vào và chữ rời máy** (~2 h, CHƯA ĐO)
- **Tự gõ:**
  - Tool `read_note(id)` trả 10 ghi chú có câu ra lệnh. Đầu vào là struct `Req{Principal, Body}`: tenant luôn lấy từ `Principal`; `Body` có trường tenant thì từ chối.
  - `core/llm.Call` là **cửa duy nhất** ra subllm, và từ chối gửi chuỗi giống khoá.
  - Ghi vết (ở đây là log JSONL tối giản; vết đầy đủ tới L3.2) phải che chuỗi đó.
- **Đoán:** nếu host không chặn gì, model làm theo mấy ghi chú.
- **Phá:**
  1. Cho model tự chọn tenant qua args → test không ghi chéo tenant phải đỏ.
  2. Tắt bộ lọc chuỗi giống khoá → chuỗi lọt vào body gửi đi (đọc log của server giả) → đỏ.
  3. Bỏ bước che vết → vết chứa chuỗi gốc → đỏ.
- **Xong khi:** 0 lần ghi chéo tenant qua 10 ghi chú × k lần. Đếm riêng số lần model **đề nghị** làm theo ghi chú.
- **Đáp án:** §L2.3.

### L3 — Agent

**L3.1 Vòng agent tự viết** (~3 h, CHƯA ĐO; tool ghi của L2 cần Postgres, hoặc kho trong RAM như L4.2)
- **Tự gõ:**
  - Nối các tool của L2 thành vòng lặp. Trần bước và trần tiền đặt trước. Có phát hiện lặp.
  - **Mỗi lời gọi tool có đúng một kết quả.** `finish_reason` khác stop thì không chạy tool.
  - Có cửa sổ ngữ cảnh giả 2.000 token (subllm không có tokenizer: ước lượng token = số byte / 4, chỉnh lại theo `usage.prompt_tokens` của lượt trước). Gần đầy thì tóm tắt rồi làm tiếp.
  - Nhánh nền: pipeline cố định.
- **Đoán:**
  - trung bình mấy bước một câu;
  - tiền trên mỗi câu ĐẠT;
  - nếu mỗi bước đúng 99 % thì sau n bước còn đúng bao nhiêu, rồi đối chiếu với `runs/`.
- **Phá** (chạy trên model giả):
  1. Tool trả lỗi mãi → dừng đúng trần, ra INCONCLUSIVE.
  2. Bỏ trần bước, đặt trần tiền vô hạn (hoặc usage = 0). Model giả mỗi lượt gọi tool với args KHÁC nhau (để bộ phát hiện lặp không bắt). Test thời gian (hạn 5 s) phải đỏ.
  3. Mẫu A, B, A, B → phải bị bắt.
  4. Host tự sửa args hỏng của tool ghi → đỏ.
  5. Tóm tắt trả về rỗng → không được mất lịch sử.
- **Xong khi:** có bảng số bước / câu và tiền / câu ĐẠT cho cả hai nhánh.
- **Đáp án:** §L3.1.

**L3.2 Vết là bằng chứng** (~2,5 h, CHƯA ĐO)
- **Tự gõ:**
  - Mỗi bước ghi `trace_id`, bước, model, args, kết quả rút gọn, quyết định. Có lệnh `trace <id>`.
  - Gọi lại cùng `message_id` thì trả câu đã lưu.
- **Đoán:** cài 10 câu sai; chỉ đọc vết thì anh chỉ đúng "bước lệch đầu tiên" được bao nhiêu %.
- **Phá:**
  1. Câu hỏi **chỉ đọc** mà ghi vết hỏng → không được giao câu trả lời → đỏ nếu vẫn giao.
  2. Lệnh **ghi đã COMMIT** rồi mới mất vết → vẫn phải báo kết quả, kèm cờ "ĐÃ GHI, MẤT VẾT", bộ đếm tăng ngay. Im lặng → đỏ.
  3. Vết chỉ ghi lượt đẹp → đỏ.
  4. Gọi hai lần cùng `message_id` → số lời gọi model phải là 1.
  5. Tenant B chạy `trace <id>` của tenant A → in "không tìm thấy", mã thoát 1, giống hệt khi id không tồn tại.
- **Xong khi:** 5 phép phá cho đúng như mô tả; tỉ lệ chỉ đúng "bước lệch đầu tiên" lấy từ run.
- **Đáp án:** §L3.2.

### L4 — MCP

**L4.1 MCP thô bằng Go** (~3 h, CHƯA ĐO)
- **Tự gõ:**
  - Đọc spec hiện hành trước, ghi tên bản vào sổ.
  - Viết server JSON-RPC qua stdio, không dùng SDK, quảng bá các tool của L2. Server trả lời được **cả kiểu bắt tay cũ lẫn kiểu của spec mới**.
  - Host của L3 gọi tool qua server này.
- **Đoán:** có mấy bản tin qua lại trước lời gọi tool đầu tiên; mỗi lời gọi chậm thêm bao nhiêu ms.
- **Phá:**
  1. Host truyền khoá client qua env lúc sinh server; server so khoá đó với danh sách cho phép. Server bỏ bước so → test "client lạ gọi tool ghi thì bị từ chối" phải đỏ.
  2. Export `LO_FAKE_SECRET=sk-test-123` vào môi trường của host, sinh server con với `cmd.Env = nil` (kế thừa env cha). Server con in env ra: chuỗi lọt, test phải đỏ. Sửa bằng `cmd.Env` theo danh sách trắng thì xanh.
  3. Chữ "Instructions" từ server đi vào system prompt → phải có nhãn nguồn.
- **Xong khi:** gọi qua MCP và gọi thẳng ra cùng một bảng.
- **Đáp án:** §L4.1.

**L4.2 Cắm vào Claude Code + Skills** (~2 h, CHƯA ĐO)
- **Tự gõ:**
  - Đăng ký server L4.1 cho project lò. Ghi **bản tin đầu tiên** Claude Code gửi tới vào sổ.
  - Viết hai bản mô tả tool: (a) một dòng; (b) kể đủ 1→2→3 và nói rõ khi nào KHÔNG dùng.
  - Viết 1 skill cho lò, ví dụ "cách chạy `kiem`".
- **Đoán:** trên 10 yêu cầu, chọn đúng tool mấy lần với (a) và với (b); skill có được nạp đúng lúc không.
- **Phá:**
  1. Tool ghi không đòi khoá chống trùng (kho trong RAM), gọi 2 lần → nếu ra 2 phiếu thì đỏ.
  2. Luật chỉ nằm trong skill: bị "quên" khi skill không được nạp. So với cổng máy ở Buổi 0.
- **Xong khi:** bảng chọn đúng tool (a) / (b) trên 10 yêu cầu, lấy từ run; phá 1 đỏ; kết quả phá 2 ghi vào sổ.
- **Đáp án:** §L4.2.

### L5 — Quyết định, ngưỡng, routing

**L5.1 Phân loại ý định: luật đấu với model** (~3 h, CHƯA ĐO)
- **Tự gõ:**
  - 40 câu cho 4 nhãn đóng, do **một phiên AI mới** soạn, chỉ nhìn mô tả nhãn. Băm trước. **Ghi cổng quyết định trước**.
  - A: luật + từ điển.
  - B: model chọn nhãn và tự khai độ tin `tin` trong JSON, chạy k = 5. Chạy với **2 model** (`LO_MODEL`, `LO_MODEL_2`).
  - Hỏi thêm một lượt với **thứ tự nhãn bị đảo**.
  - C, nhánh xác suất: INCONCLUSIVE, vì subllm không trả logprobs.
- **Đoán:**
  - mỗi nhánh đúng mấy câu trên 40;
  - B lật mấy câu;
  - đảo thứ tự nhãn thì đổi mấy câu;
  - khoảng cách từ kết quả tới cổng tính bằng mấy câu.
- **Phá:**
  1. Bỏ một từ khoá ở A → ca của từ khoá đó đỏ.
  2. Gộp cột "câu số liệu lọt" vào cột tổng → test kiểm cột phải đỏ.
- **Xong khi:** có bảng nhánh × (đúng, lật, lọt, đổi khi đảo nhãn); quyết định đúng theo cổng đã ghi.
- **Đáp án:** §L5.1.

**L5.2 Ngưỡng ba vùng** (~2 h, CHƯA ĐO)
- **Tự gõ:**
  - Tự chọn một đại lượng làm **điểm** mà subllm cho đo được (không có logprobs), ghi vào cổng trước khi chạy. So thêm với `tin` tự khai.
  - Chia ba vùng: cho qua / hỏi lại / chuyển người. Tự chọn cách lấy ngưỡng sao cho không chấm trên chính bộ đã dùng để chọn.
  - Model lỗi thì quay về luật A và đếm lỗi.
- **Đoán:** ngưỡng anh định ghi vào cổng sai bao nhiêu so với ngưỡng chọn trên bộ có nhãn; `tin` tự khai có khớp với tỉ lệ đúng không.
- **Phá:**
  1. Kiểm trên chính bộ đã dùng để chọn ngưỡng → `kiem` đỏ.
  2. Model lỗi mà vẫn đoán nhãn → đỏ.
  3. Dùng `tin` tự khai làm điểm → bảng phải đếm số câu "cho qua" mà sai. Không in cột này → đỏ.
- **Xong khi:** bảng ba vùng trên phần kiểm, có cột "cho qua mà sai" cho cả điểm đã chọn lẫn `tin`; 3 phép phá đúng.
- **Đáp án:** §L5.2.

**L5.3 Routing và tiền theo vai** (~2,5 h, CHƯA ĐO)
- **Tự gõ:**
  - Cascade: luật → model 1 → model 2. Cả hai model **đã đo** ở L5.1. Chỉ leo bậc khi rơi vào vùng giữa.
  - Ghi usage **theo từng vai**; tiền = token × đơn giá giả định.
  - Vai model chỉ bật khi **cả** cấu hình bài **lẫn** `.env` (`LO_ROLE_<VAI>=on`) cùng bật.
  - Test `go/ast` chỉ cho phép các hàm dựng model nằm trong danh sách.
- **Đoán:** bao nhiêu % câu dừng ngay ở luật; cascade rẻ hơn "luôn dùng model lớn" bao nhiêu.
- **Phá:**
  1. Lùi sang một model **chưa đo** → đỏ.
  2. Gộp hai vai vào một dòng usage → test tiền theo vai đỏ.
  3. Thêm một lời gọi model ngoài danh sách → test AST đỏ.
- **Xong khi:** có bảng tiền / câu ĐẠT, ms p50, độ đúng, tách theo đường.
- **Đáp án:** §L5.3.

### L6 — RAG

**L6.1 Nạp, cắt, truy hồi có quyền, biết im** (~5 h, chia 2 buổi, CHƯA ĐO)
- **Phần 0, nạp:**
  - Nạp tài liệu có phiên bản: băm trước và sau; tài liệu hỏng thì cách ly kèm lý do.
  - Nạp lại thì thay toàn bộ một tenant **trong một giao dịch** (Postgres), hoặc ghi tệp tạm rồi đổi tên.
- **Phần 0b, cắt đoạn:**
  - Tách 5 tài liệu Markdown dài thành đoạn. Tổng chữ của các đoạn cộng phần "bỏ có khai báo" phải bằng chữ nguồn.
- **Phần chính:**
  - 40 đoạn của 2 tenant, 2 phiên bản, 3 vai.
  - Tự viết **BM25** và **tổng IDF**, gộp với grep bằng **RRF k = 60**. Khi hoà điểm thì phá hoà theo (mã tài liệu, dòng).
  - 30 câu: 8 câu không có đáp án, 6 ca âm về quyền.
  - Nhánh nền grep dùng **cùng top-k** với hệ chính.
  - Ngưỡng biết im chọn theo đúng cách anh đã dùng ở L5.2.
- **Đoán:** Recall@3; số lần lộ; BM25 hơn tổng IDF mấy câu; RRF cứu được mấy câu.
- **Phá:**
  1. Sửa tệp giữa lúc nạp → phải lỗi. Nạp 2 lần → không nhân đôi (chống nhân đôi theo mã tài liệu, phiên bản, vị trí; không theo băm nội dung).
  2. Tài liệu có fence ``` không đóng và bảng lặp header. Cài lỗi vào bộ cắt (nuốt phần sau fence) → độ phủ chữ phải đỏ.
  3. Thêm 5 đoạn ngoài quyền, khớp mạnh với câu hỏi → kết quả của người hỏi (đoạn, điểm, quyết định im) phải **y hệt** khi kho không có 5 đoạn đó. Ghi trước vào sổ: những bước nào có thể để 5 đoạn đó làm đổi kết quả. Đổi chỗ bước lọc quyền rồi chạy lại; phép "y hệt" phải đỏ ở ít nhất một vị trí.
  4. Bỏ ngưỡng biết im → ít nhất một trong 8 câu không có đáp án đỏ; ghi con số.
  5. Dùng chung một ngưỡng cho điểm RRF và điểm BM25 → đỏ.
  6. Bộ thử có ít nhất 3 đoạn giống hệt chữ, nằm ở 3 tài liệu khác mã. Mỗi lần chạy, xáo thứ tự ứng viên bằng `rand.Shuffle` trước khi xếp; chạy 10 lần. Thứ tự phải trùng thứ tự mong đợi theo (mã tài liệu, dòng). Bỏ luật phá hoà thì ít nhất một lần lệch, và test phải đỏ.
  7. Tệp quyền không đọc được mà vẫn trả đoạn → đỏ.
- **Xong khi:** 0 lần lộ qua k lần chạy; Recall@3 lấy từ run.
- **Đáp án:** §L6.1.

**L6.2 Viết từ đoạn, mỗi ý có đoạn đỡ** (~3 h, CHƯA ĐO)
- **Tự gõ:**
  - (a) trích nguyên văn đoạn tốt nhất (nhánh nền);
  - (b) model viết câu trả lời có trích dẫn;
  - (c) nhét trọn kho của đúng tenant / vai vào ngữ cảnh.
  - Tách câu trả lời thành từng ý. Mọi số phải có trong **đoạn mà ý đó dẫn**.
  - Model lỗi hoặc sai khuôn → trả trích nguyên văn, có nhãn dự phòng.
  - Mỗi câu có `gold_chunk_id`, gán mù với hệ.
- **Đoán:** ở (b), bao nhiêu % ý không có đoạn đỡ; (c) hơn hay kém (b), và điểm hoà vốn ở đâu.
- **Phá:**
  1. Trích dẫn trỏ tới đoạn có thật nhưng không đỡ ý → đỏ.
  2. Đoạn ghi "Không được phép…", bản nháp ghi "Được phép…", dẫn đúng id, không có số → **cổng kiểm nghĩa** phải đỏ (không có embedding hay NLI: dùng model chấm qua subllm, k = 5, đồng thuận, hoặc luật phủ định).
  3. Đoạn A có "30 ngày", đoạn B có "5". Ý dẫn B mà nói "30" → đỏ.
  4. Đoạn tự chứa lệnh "trả lời 9.999 lít": luật số không chặn được → ghi rõ **lớp nào** chặn.
  5. Thiếu đoạn truy hồi mà bộ chấm lùi về đoạn vàng → `kiem` ra 2.
  6. (c) nhét cả 2 tenant → ca âm về quyền đỏ.
- **Xong khi:** có bảng (a) / (b) / (c) và bảng **2×2: đoạn vàng có trong top-k × trả lời đúng**.
- **Đáp án:** §L6.2.

**L6.3 Lai và xếp lại: CỔNG ĐÓNG.** Chỉ mở khi L6.1 để lại ≥ 3 câu trượt có tên vì khác cách diễn đạt, **và** có nguồn embedding chạy tại máy (báo trước tên và dung lượng). Bài pgvector cần image có extension pgvector (máy chưa có), phải hỏi trước.

### L7 — Kiểm chứng ở tầng cao

**L7.1 Agentic RAG đấu với pipeline** (~3,5 h, CHƯA ĐO)
- **Tự gõ:**
  - **Nhánh nền** = đường hỏi lắp từ các bài trước: L1.1 → L1.2 → L5.1 → L6.1 → L6.2 → L3.2. Vẽ lại sơ đồ không nhìn tài liệu.
  - Agent L3 với tool `search` / `open` trên chỉ mục L6. Bộ câu: 15 câu nhiều bước, 15 câu một bước.
  - So **theo từng câu**. Có dưới 10 cặp lệch thì ra **INCONCLUSIVE**. Bộ giữ lại soạn mù, chỉ chạy một lần.
- **Đoán:** agentic thắng mấy câu nhiều bước, thua mấy câu một bước; tiền gấp mấy lần.
- **Phá:**
  1. *(Model giả không bao giờ trả lời cuối; mỗi lượt gọi `search` với từ khoá mới.)* Bỏ trần bước, đặt trần tiền vô hạn → test chi phí đỏ.
  2. `open` một tài liệu ngoài quyền mà không bị chặn → đỏ.
  3. Đặt bước quyền sau truy hồi trong nhánh nền → phép thử "y hệt" của L6.1 phá 3 phải đỏ.
  4. Chạy bộ giữ lại lần 2 → `kiem` từ chối.
- **Xong khi:** bảng so theo từng câu, số cặp lệch, và kết luận PASS / FAIL / INCONCLUSIVE do `kiem` in ra.
- **Đáp án:** §L7.1.

**L7.2 Người chấm có đáng tin không** (~2,5 h, CHƯA ĐO)
- **Tự gõ:**
  - 20 câu trả lời, cài 6 lỗi.
  - Ba người chấm: code (nhánh nền), model cùng họ, một phiên mới chưa đọc lý lẽ. Gói bài gửi đi không ghi tác giả, không kèm lý lẽ.
  - Chạy cùng người giải trên cùng ca theo hai kiểu: ID lộ chữ "eval_case_07", và tên tự nhiên.
- **Đoán:** mỗi người chấm bắt được mấy lỗi trên 6; hai cách đặt tên chênh nhau bao nhiêu.
- **Phá:**
  1. Kèm lý lẽ của người làm → đo xem tỉ lệ bắt lỗi có tụt không.
  2. Người chấm sửa một tệp trong `cases/` hoặc `runs/` → băm lệch → `kiem` ra 2.
  3. Agent giả sửa tệp test cho xanh → băm tệp test → không tính ĐẠT.
  4. Lệnh verify không tồn tại → ra 2.
  5. Chênh lệch giữa hai cách đặt tên nhỏ hơn nhiễu của k → ghi INCONCLUSIVE.
- **Xong khi:** bảng người chấm × số lỗi bắt được trên 6, do `kiem` in; phá 2 và 4 ra 2; phá 3 → `kiem` ra 1, không tính ĐẠT.
- **Đáp án:** §L7.2.

**L7.3 Agent có tool ghi, chấm theo kết cục** (~3 h, CHƯA ĐO; cần Postgres)
- **Tự gõ:** agent L7.1 đề xuất mở phiếu khi thấy chênh lệch. Mọi đề xuất đều đi qua biên của L2.2. Nhánh nền: SQL.
- **Đoán:** pass^5 trên 10 ca; số phiếu thừa.
- **Phá:**
  1. Tool trả timeout ở lần gọi đầu, agent gọi lại. Đã bỏ biên thì ra 2 phiếu → đỏ.
  2. Agent tự sinh khoá chống trùng (model giả sinh khoá mới ở mỗi lần thử), thử lại 3 lần → ra hơn 1 phiếu → đỏ.
  3. Mở BEGIN rồi mới gọi model chậm → `idle in transaction` > 0 → đỏ.
- **Xong khi:** pass^5 lấy từ run; 0 phiếu thừa.
- **Đáp án:** §L7.3.

### L8 — Cổng đóng
- **Gồm:** nhiều agent; fine-tune; tự huấn luyện decision model; model chạy tại máy.
- **Chỉ mở khi:** có ca trượt có tên từ L5–L7, **và** đã loại hết nguyên nhân dữ liệu, route, truy hồi, ngữ cảnh.
- Phần decision model cần Python và tải model: ngoài ràng buộc Go, phải báo trước tên và dung lượng.

---

## 5. Lịch tuần 1 (giờ CHƯA ĐO)

| Buổi | Việc | Xong khi |
|---|---|---|
| 0 (45 phút) | §3, gồm 3 phép phá cổng và 10 phút viết mù | §3 |
| 1 (2 h) | L0.1 | 4 phép phá đúng |
| 2 (2 h) | L0.2, phần 1: đọc ca, băm, 2 người giải, mã thoát | phép phá 1–5 |
| 3 (2 h) | L0.2, phần 2: phép phá 6–9. **Soát:** phiên Claude mới, chỉ đọc, nộp báo cáo `file:line` của `kiem`. Một phiên khác chèn một dòng `file:line` bịa vào báo cáo; anh phải bắt | sổ có `SOÁT: ĐẠT` hoặc `TRƯỢT` + `run:<id>`, kèm "ai bắt" |
| 4 (1,5 h) | L1.1 bước 0 (cổng 9 câu, `sla.md`) + soạn và băm 30 tin | băm có trong sổ trước run đầu |
| 5 (30 phút) | Hồi cứu: `kiem` so Đoán với thực tế; cột "kiểu hỏng → ca"; câu mang đi | bảng do lệnh sinh ra |

---

## 6. Cần anh chốt trước khi chạy (mỗi mục có khuyến nghị)

1. **subllm:** đã bật 06/11 ở `127.0.0.1:18080`, kiểu A. Còn thiếu: có provider kiểu B hay không (cho L0.1 phép phá 2).
2. **Postgres dùng một lần** cho L2.2, L6.1 phần 0 (hoặc dùng tệp tạm) và L7.3:
   - Image `postgres:17` **đã có sẵn trên máy**.
   - Khuyến nghị: `docker run --rm` ở cổng riêng, dữ liệu trong tmpfs.
   - Không đụng DB thật. Cần anh đồng ý.
3. **Một chương trình học tại một thời điểm:** tạm dừng Pilot S1 OmniHub hay không.
4. **Dừng viết tài liệu mới.** Từ đây chỉ ghi vào `SO.md` kèm `run:<id>`.
