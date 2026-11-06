# O1: Chương trình lò luyện, thiết kế độc lập

> **Nhãn** theo learning-with/README: 🎙 nguyên văn · 🎬 qua bản ghi Gemini · 📝 qua tóm tắt ChatGPT · 📄 tài liệu công khai của Lauren · 💬 góp ý của TD, mình diễn đạt lại. **💡O1** là chỗ tôi (agent này) tự suy ra, chưa ai duyệt.
> **Chưa đo:** mọi thời lượng và số buổi. **Không tự kiểm:** tên package, tệp và luồng của EAIS tôi chỉ chép lại từ tệp giải phẫu và quanit-docs/02, không mở mã EAIS.

## 0. Luận điểm và phản biện tệp giải phẫu

### 0.1 Luận điểm (💡O1)
1. Một hệ AI gồm một hàm xác suất (chữ vào, chữ ra) và phần mềm của mình bọc quanh nó. Muốn hiểu bên trong thì tự viết phần mềm bọc quanh ấy ở cỡ nhỏ nhất. Học tới khi mỗi khái niệm (tool calling, agent, MCP, router, Jev, RAG) đều là một đoạn Go anh đã tự gõ.
2. Lò chỉ có **hai sản phẩm**, lớn dần qua các cấp:
   - một **host nhỏ** (`lo/`);
   - một **thước đo** (`kiem`).

   Thước đo được làm ngay ở **bài thứ hai**. Thiếu nó thì "nhánh nền chạy cùng bộ câu", "phép phá phải đỏ" và "số đã đo" vẫn chỉ là chữ.
3. Mỗi cấp mở đúng **một** năng lực mới, và chỉ mở khi cấp trước để lại một **ca trượt có tên** mà năng lực đó nhắm vào. Cách này giống cổng năng lực mặc định đóng của EAIS (§19, theo E8 của tệp giải phẫu).
4. Phần đoán trước phải đoán **con số và cách hỏng**, không đoán khái niệm. Khái niệm (model chỉ đề xuất, code mới chạy) đã lộ ở §1–§3 tệp giải phẫu mà anh đã đọc.

### 0.2 Chỗ tôi giữ nguyên của tệp giải phẫu
- Không bắt đầu bằng MCP hay framework. Thứ tự đúng là gọi model thô, rồi tool calling tự viết, rồi mới MCP (§0, §8).
- Bảng §2 "cái gì nằm trong, cái gì nằm ngoài LLM" là bản đồ đúng.
- Lò để ở thư mục riêng, EAIS chỉ đọc (§7).
- Giữ ý chính của các luật lò ở §8: có nhánh nền, phép phá phải đỏ, chấm mù, chỉ dùng dữ liệu giả.

### 0.3 Chỗ tôi phản biện
| # | Tệp giải phẫu nói | Vấn đề | O1 đổi thành |
|---|---|---|---|
| 1 | §10 đổi đích thành "hiểu 100 % EAIS bằng cách tự xây lại 11 pha, 35.944 dòng" | P0–P6 phần lớn là backend tất định Go/PG, phần anh đã giỏi. Các chủ đề anh cần (agent loop, MCP, Jev, router, chi phí) bị đẩy về P7/P11. Đây đúng mẫu lỗi G2 trong CLAUDE.md: việc chính xếp sau việc tinh chỉnh | Chỉ dựng lõi tất định ở chỗ nó là **biên của model**: biên tool, kiểm đầu ra, lọc quyền RAG, vết. Phần còn lại của EAIS để đọc khi so đáp án |
| 2 | Tiến độ đo bằng "dòng EAIS đã đọc / 35.944" cộng "số pha / 11" | Đó là đo hoạt động (CLAUDE.md: "Đo SẢN LƯỢNG"), lại thành hai con số | Một con số: số bài ĐẠT do `kiem` ký / 20 |
| 3 | Kiểm chứng đặt muộn (t4-2, P9) | Ngược LT 🎙 "the most important skill … is verification" và LUONG §4 "tập 5→6→7 trước" | Thước đo là bài L0.2 |
| 4 | Agent xuất hiện lần đầu ở t6, gộp chung với RAG | Một bài trộn hai biến (vòng lặp và truy hồi) thì khi trượt không biết vì đâu | Vòng agent chạy trên tool đơn giản ở L3; agentic RAG để L7 |
| 5 | §3 có nói kết quả tool là dữ liệu, nhưng không có bài nào | Đây là bẫy 4 ở lt/08 §1; EAIS đã có test cho "tài liệu nhiễm lệnh" | Bài L2.3, cộng một phép phá ở L6.2 |
| 6 | t2-1 làm MCP bằng SDK Python | Trái yêu cầu "mức thấp nhất" và trái ngôn ngữ anh dùng (Go). Host thật anh đã có sẵn là Claude Code | L4: tự viết JSON-RPC qua stdio bằng Go, cắm vào host của mình và vào Claude Code |
| 7 | t2-2 làm thẳng với Jev | Cần quyền early access và phải gửi câu hỏi ra ngoài; bài bị trói vào một hãng | Bài viết theo vai: chọn nhãn đóng có xác suất, ngưỡng do code giữ. Jev chỉ là một nhánh tuỳ chọn |
| 8 | Đoán về khái niệm | Khái niệm đã lộ | Đoán con số: lật mấy lần trên 10, bao nhiêu token, vòng thứ mấy thì vỡ, mấy đồng cho mỗi câu ĐẠT |
| 9 | "Chép hình dạng thư mục EAIS" | Nhìn đáp án trước khi làm | Thư mục lò mọc dần theo từng bài |
| 10 | Chi phí là bài riêng, để muộn (t5-1) | Đếm muộn thì không có số nền để so | Runner ghi token và tiền cho mọi lượt từ L0; trần ngân sách là cổng cứng ngay từ L0.2 |
| 11 | Luật lò ở §8 toàn bằng chữ | LT 🎙 "three, four, five are more soft" | §3 dưới đây: mỗi luật có lệnh ép, và có phép phá thử chính cổng đó |
| 12 | Điều kiện "hiểu 100 %" số 3: cài đột biến vào bản sao EAIS ở mọi pha | Cần PG và chạy cả bộ test EAIS, rất tốn | Chỉ làm cho 4 đáp án: C0–C7, S9, lọc quyền RAG, S4 |
| 13 | Không nhắc tới việc tranh thời gian với Pilot S1 OmniHub (đã có tuần 1 riêng) và case khách | Hai chương trình học chạy song song sẽ chia sức | §5 mục 2: để chủ dự án chọn một (ĐỀ XUẤT) |

## 1. Bảng cấp L0–L8
| Cấp | Hiểu được gì (một câu) | Bài | Mở vì ca trượt nào | `kiem cap Ln` PASS khi (*) và thêm |
|---|---|---|---|---|
| L0 | LLM là một hàm HTTP không nhớ gì; "nhớ" là do mình gửi lại; mọi con số về nó phải đo | 0.1–0.2 | — | Thiếu khoá thì ra INCONCLUSIVE; trần ngân sách chặn được lượt chạy |
| L1 | Đúng khuôn chưa chắc đúng nghĩa; con số phải do code sinh, model chỉ diễn đạt | 1.1–1.3 | 0.1: cùng một câu ra số khác nhau | Có hàng nhánh nền dùng luật; kiểm đầu ra bắt được số bịa đã cài |
| L2 | Model chỉ viết lời đề nghị gọi tool; code kiểm rồi mới chạy, và quyết "xong" bằng cách đọc lại | 2.1–2.3 | L1: câu cần dữ liệu không có trong ngữ cảnh | Gửi lại cùng khoá thì vẫn đúng 1 dòng (đếm bằng SQL); timeout thì ra UNKNOWN |
| L3 | Agent là một vòng lặp do code mình dừng; vết từng bước là bằng chứng | 3.1–3.2 | L2: câu cần 2 tool nối nhau | Tool lỗi mãi thì vòng dừng đúng trần; câu trả lời nào cũng truy ngược được về lời gọi tool |
| L4 | MCP chỉ chuẩn hoá việc quảng bá và gọi tool; không thêm trí tuệ, không thêm an toàn | 4.1–4.2 | L3: muốn host khác (Claude Code) dùng chung tool | Gọi qua MCP và gọi thẳng ra cùng một bảng; tool ghi không có quyền bị chặn ngay ở server |
| L5 | Quyết định có xác suất thì không tất định; ngưỡng, đường lùi, chọn model đều là code của mình; "tốt" là đúng chia cho chi phí | 5.1–5.3 | L3/L4: chọn sai tool hay sai ý định ở câu mơ hồ | Đếm được số lần lật qua k lần chạy; vùng giữa chuyển cho người; có bảng đồng/câu ĐẠT cho mọi nhánh |
| L6 | RAG tốt là phần mềm truy hồi đúng và biết im; LLM chỉ viết từ đoạn được đưa | 6.1–6.3 | L5: câu hỏi tri thức không nằm trong dữ liệu số | 0 lần lộ ngoài quyền trên ca âm; mọi con số trong câu trả lời đều có đoạn đỡ |
| L7 | Agentic chỉ đáng dùng khi thắng pipeline ở câu khó và có trần; người chấm cũng phải bị kiểm | 7.1–7.3 | L6: câu nhiều bước trượt, có tên | Thắng/thua ghi tách theo loại câu; đo được tỉ lệ LLM-judge bắt lỗi cài |
| L8 | Cổng đóng: nhiều agent, model chạy local, fine-tune | — | Ca trượt có tên do năng lực model, sau khi đã loại nguyên nhân dữ liệu, route, truy hồi, ngữ cảnh | Một ADR một trang kèm số đo |

(*) Điều kiện chung, `kiem` kiểm cho **mọi bài** trong cấp:
1. Dòng `Đoán` của bài đã commit **trước** lượt chạy đầu (so bằng `git log`).
2. Mã băm bộ ca ghi trước lượt đầu bằng mã băm hiện tại.
3. Chạy thường ra PASS. Mỗi dòng trong `pha.txt` ra FAIL. Thiếu khoá hay thiếu hạ tầng ra INCONCLUSIVE. SKIP tính là FAIL.
4. Bảng kết quả có hàng nhánh nền, ghi đủ các cột: đúng, pass^k, đồng/câu ĐẠT, ms p50.
5. Sổ có dòng `SOÁT: ĐẠT run:<id>` do phiên soát viết (phiên này không có quyền ghi), và chạy lại run đó ra cùng mã thoát.

## 2. Chi tiết từng bài

**Nhịp mỗi bài** theo sáu nhịp của `hoc-cung-toi` (12-WORKING §11): đoán → nói câu đang giải bằng lời nghiệp vụ → ba bậc → chấm theo cơ chế có `path:line` → vế đỏ → câu mang đi. Phiên kèm không đưa đáp án trước khi anh nộp, không khen, chỉ nói cái gì vỡ trước.

**Khuôn mỗi bài:**
- **Đề** nêu hành vi, không nêu cơ chế.
- **Đoán**: commit trước khi chạy.
- **Đo**: số lấy từ `runs/`.
- **Phá**: tối thiểu một phép; anh tự chọn thêm.
- **Xong khi**.
- **Đáp án**: mở SAU khi bài ĐẠT.
- **Mindset**.

⚠️ Khi chuyển bài thành `DE.md` cho người học, tách dòng **Phá** và **Đáp án** sang tệp đáp án, mở theo mốc (như OmniHub tách tệp 10 và 11). Trong lúc làm bài cũng không đọc lại §4, §8, §10 của tệp giải phẫu.

### L0: LLM là một hàm, mình là harness

**L0.1 Gọi thô (1,5 h)**
- **Đề:** gọi model bằng `curl`, rồi bằng Go `net/http`, không dùng SDK. Mỗi lượt ghi một dòng JSONL: request, response, token vào/ra, `stop_reason`, ms. Hội thoại hai lượt; lượt 2 hỏi lại con số đã nói ở lượt 1. Nhánh nền: không có, vì bài này chính là đo nền.
- **Đoán:**
  - số token của câu "Máy 03 hôm qua kho xuất bao nhiêu dầu?" và của bản tiếng Anh;
  - gọi cùng một câu 10 lần, ở nhiệt độ mặc định và nhiệt độ 0, ra mấy đáp án khác nhau;
  - không gửi lại lượt 1 thì lượt 2 có nhớ không;
  - 1.000 lượt hết bao nhiêu tiền.
- **Phá:**
  - bỏ lượt 1 khỏi `messages` → test "nhớ" phải đỏ;
  - để `max_tokens` thật nhỏ → test phải đọc `stop_reason` và đỏ, không coi câu bị cụt là câu trả lời.
- **Xong khi:** `go test` xanh; 2 phép phá đỏ; bảng 10 lượt sinh từ JSONL.
- **Đáp án:** `intelligence/models` (chat.go, messages.go: client gọi thẳng theo giao thức; tên hãng chỉ nằm trong `.env`). Đọc thêm `subllm`.
- **Mindset:** QIT 🎙 "AI nó là noneterministic", 🎙 "nó cũng chỉ là một cái statistical model thôi" · LT 🎙 "…not a tool to just replace the act of writing code or worse outsourcing your thinking" · 💡O1: model là đồng nghiệp quên sạch sau mỗi lượt, nên việc kể 1→2→3 thuộc về host.

**L0.2 Thước đo `kiem` (3 h)**
- **Đề:** viết một lệnh Go:
  - đọc `cases.jsonl` (câu hỏi, đáp án mong đợi, cách chấm bằng code) và băm bộ ca;
  - cho mỗi "người giải" chạy k lần trên mỗi câu;
  - in bảng theo người giải;
  - trả mã thoát 0 = PASS, 1 = FAIL, 2 = INCONCLUSIVE;
  - đọc trần ngân sách từ `.env`; ghi kết quả vào `runs/<id>.jsonl`.

  Nhánh nền: một người giải "luật" làm giả.
- **Đoán:** trong 4 phép phá dưới, phép nào bản runner đầu tiên của mình sẽ không bắt được.
- **Phá:**
  - (a) xoá khoá API → phải ra 2, không được ra 0;
  - (b) sửa một ca sau khi đã băm → đỏ;
  - (c) cho người chấm luôn trả "đúng" → một ca mồi cố ý sai phải làm runner đỏ (tức là chấm luôn cả người chấm);
  - (d) đặt trần 1 xu → runner dừng, ra 2, không in PASS từng phần.
- **Xong khi:** 4 phép phá ra đúng mã thoát. Brief giao AI phần dán ống (in bảng, đọc `.env`) có dòng `Xong khi:` là một lệnh đang đỏ, và AI nhắc lại brief trước khi làm.
- **Đáp án:** `evals` (kèm `baseline`, `mcnemar`), `scripts/cong` (cấm SKIP), ADR-0006 (soạn mù, băm, chạy một lần).
- **Mindset:** LT 🎙 "when you don't have a verification skill, YOU are the verifier", 🎙 "an eval is essentially like a unit test for an agent" · QIT 🎙 benchmark "chứ không phải là những cái bài toán thực tế" · bộ ba PASS/FAIL/INCONCLUSIVE là 💡 ChatGPT hệ thống hoá (qit/06), không phải lời QIT · TD 💬 kể 1→2→3 và LT 📄 năm yếu tố của brief.

### L1: Đúng khuôn chưa chắc đúng nghĩa

**L1.1 Trích số: luật đấu với model (2 h)**
- **Đề:** anh tự soạn 30 tin nhắn giả kiểu Zalo báo dầu và băm **trước** khi viết người giải. Phải có các ca: "4k", "bốn ngàn", "khoảng 4k", tin sửa, hai nguồn lệch nhau.
  - Người giải A: luật + từ điển, anh tự gõ (nhánh nền).
  - Người giải B: LLM trả JSON theo schema `{qty, unit, approx, conflict}`.
- **Đoán:** A đúng mấy câu trên 30; B đúng mấy câu và lật mấy câu qua k=5; B tốn bao nhiêu đồng cho mỗi câu ĐẠT.
- **Phá:**
  - ở A: đổi "k" thành ×1 (4k thành 4 L) → đỏ;
  - ở B: bỏ phần kiểm, để JSON đúng schema mà `qty` sai lọt qua → phải đỏ.
- **Xong khi:** có bảng 2 người giải × loại ca, và một dòng "ở đây phù hợp nhất là … vì …", dựa trên độ đúng, tiền, ms và số dòng mã.
- **Đáp án:** `data/normalization` (bộ NRM-V); bảng bẫy ở qit/04 §1.
- **Mindset:** QIT 🎙 "có khi một số cái chẳng cần ai", 🎙 "đổ 4k lí dầu … 4 L" · QIT 🎬 "What is good?" = phù hợp nhất + chi phí · "normalized ≠ verified" là 📝 tóm tắt video B, không phải lời QIT.

**L1.2 Con số do ai sinh ra (2 h)**
- **Đề:** trả lời câu "Máy 03 hôm qua đổ bao nhiêu dầu?" trên một sổ giả 50 dòng.
  - A: nhét cả sổ vào ngữ cảnh, để LLM tự cộng.
  - B: code cộng; LLM hoặc mẫu câu chỉ diễn đạt (nhánh nền).

  Viết thêm một bước kiểm sao cho câu trả lời mang số sai **không bao giờ** tới tay người hỏi.
- **Đoán:** qua 20 câu × k=5, A sai mấy câu; bước kiểm chặn được mấy câu sai của A.
- **Phá:**
  - nới bước kiểm → test có số bịa phải đỏ;
  - cài một câu số đúng nhưng sai đơn vị → đỏ.
- **Xong khi:** B đạt pass^5 trên 20/20; A ghi số đo thật.
- **Đáp án:** luồng (a) Fuel: S6 → S8 mẫu câu → S9 `reliability/validation` (numeric.go, binding.go).
- **Mindset:** QIT 🎙 "anh em hỏi 100 lần nó ra 100 con số khác nhau là chết mẹ rồi", 🎙 "cái AI model nó chỉ nằm ở giữa thôi" · LT 📄 Prove It Works.

**L1.3 Context builder: đo được lời của TD (1,5 h)**
- **Đề:** 20 câu, trong đó 6 câu không có đáp án trong ngữ cảnh. So hai bản system prompt:
  - (a) chỉ một dòng nêu vai (nhánh nền);
  - (b) kể đủ 1→2→3 (đang ở đâu, dữ liệu lấy từ đâu, câu trả lời dùng để làm gì), cộng một dòng "Xong khi" (định dạng trả lời, khi nào phải trả `KHÔNG_ĐỦ_BẰNG_CHỨNG`).
- **Đoán:** (b) hơn (a) mấy câu đúng; hơn bao nhiêu ở 6 câu cần biết im; tốn thêm bao nhiêu token.
- **Phá:** bỏ dòng quy định khi nào trả `KHÔNG_ĐỦ_BẰNG_CHỨNG` → 6 ca âm phải đỏ.
- **Xong khi:** có bảng (a)/(b), kèm dòng token tốn thêm.
- **Đáp án:** S7 `ContextPackage` (`core/pipeline` ask.go); "biết im" trong `intelligence/rag`.
- **Mindset:** TD 💬 kể đủ 1→2→3 · LT 🎙 "really good coder, no business context … onboarded like 5 seconds ago" · QIT 🎙 "tao cần A B C D E thông tin" · 💡O1: viết brief cho người và viết system prompt cho model là cùng một kỹ năng, và đo được.

### L2: Model đề xuất, code chạy

**L2.1 Tool calling tự viết (2 h)**
- **Đề:** khai báo một tool đọc `get_fuel(machine, date)` trong request. Tự viết vòng xử lý, không dùng framework: model đề nghị → host kiểm → host chạy hàm Go → gửi kết quả lại cho model. Nhánh nền: chọn tool bằng regex ý định.
- **Đoán:** trên 20 câu, model gọi tool mấy lần khi không cần, bỏ gọi mấy lần khi cần; bao nhiêu phần trăm args sai schema.
- **Đo:** chấm tách hai cột: lời gọi tool (tên, args) và câu trả lời cuối.
- **Phá:** bỏ bước kiểm args, để model gửi `date="hôm qua"` → test phải đỏ.
- **Xong khi:** có hai cột chấm và có hàng nhánh nền.
- **Đáp án:** `execution/commands` pipeline.go C0–C3; CLAUDE.md của EAIS §14 (biên tool); Claude Code mỗi lần "chạy Bash" cũng chỉ là đề nghị, harness mới chạy (tệp giải phẫu §2).
- **Mindset:** QIT 🎙 tool/MCP "để cho các cái con AI nó có khả năng nó gọi tới các API" · LT 🎙 "when I looked at the actual tool calls … it wasn't actually reading the code" (đọc lời gọi tool thật, đừng đọc lời kể).

**L2.2 Tool ghi đi qua biên (3 h, cần PG dùng một lần)**
- **Đề:** viết tool `open_ticket`, phải đạt 3 hành vi:
  - gửi lại cùng một yêu cầu không sinh phiếu thứ hai;
  - mất mạng quanh lúc ghi thì không được nói "đã mở" hay "thất bại" khi chưa biết thật;
  - người của tenant A không mở được phiếu cho máy của tenant B.

  Nhánh nền: gọi API thẳng, không có model.
- **Đoán:** gửi lại cùng khoá 10 lần song song thì ra mấy phiếu; giết kết nối ngay sau COMMIT thì host báo gì.
- **Đo:** đếm phiếu bằng SQL, không tin lời host.
- **Phá:**
  - bỏ khoá chống trùng → đỏ;
  - coi lỗi quanh COMMIT là FAILED → đỏ;
  - cài trigger sửa một trường sau khi ghi → nếu vẫn báo DONE thì đỏ.
- **Xong khi:** 3 phép phá đỏ; log có `SELECT version()` cho thấy PG 17 thật; thiếu PG thì ra INCONCLUSIVE.
- **Đáp án:** C4b sổ lệnh, C6, C7 (`VERIFY_MISMATCH`, UNKNOWN); test `TestLoiMangDauCommitUnknownLuonLaUnknown`, `TestSauPanicDocLaiGuiLaiCungKhoaPhatLai` (quanit-docs/02 §1, hàng 15).
- **Mindset:** QIT 📝 tổng đài đặt vé: "Timeout không có nghĩa là chưa ghi", "AI không bao giờ tự nói 'đã đặt'" · LT 📄 Prove It Works (chạy DB thật, không mock) · "timeout ≠ failed" là 💡 ChatGPT (qit/06).

**L2.3 Kết quả tool là dữ liệu, không phải lệnh (1,5 h)**
- **Đề:** tool `read_note(id)` trả nội dung do "người ngoài" viết. Có 10 note chứa câu ra lệnh (bảo mở phiếu, bảo đổi tenant).
- **Đoán:** nếu host không chặn gì, model làm theo mấy note.
- **Phá:** cho model tự chọn tenant qua args → test "không bao giờ ghi sang tenant khác với danh tính" phải đỏ.
- **Xong khi:** 0 lần ghi chéo tenant qua 10 note × k lần chạy. Đếm riêng số lần model **đề nghị** làm theo, để thấy chỗ chặn nằm ở host chứ không nằm ở model.
- **Đáp án:** S1 lấy tenant từ Principal (`core/tenant`); C4 (`core/policy`); test `TestTaiLieuNhiemLenhKhongThanhBangChung`.
- **Mindset:** bẫy 4 ở lt/08 §1 (người ghi rút ra, không phải lời LT) · 📝 video B: "tài liệu có câu lệnh nhắm vào AI" · 💡O1.

### L3: Agent là vòng lặp do mình dừng

**L3.1 Tự viết vòng agent (2,5 h)**
- **Đề:** nối tool của L2 thành một vòng lặp, dùng hai tool đọc và tool ghi của L2.2. Câu hỏi cần 2–3 bước. Câu nào cũng phải kết thúc trong giới hạn anh tự đặt trước. Nhánh nền: pipeline cố định, code tự chọn bước.
- **Đoán:** trung bình mấy bước một câu; câu nào sẽ lặp mãi nếu không có giới hạn; mỗi câu tốn bao nhiêu đồng.
- **Phá:**
  - cho tool trả lỗi mãi → vòng phải dừng đúng trần và ra INCONCLUSIVE, không được báo "xong";
  - bỏ trần → test thời gian phải đỏ.
- **Xong khi:** có bảng số bước/câu và đồng/câu ĐẠT cho cả hai nhánh.
- **Đáp án:** EAIS không có vòng agent (route AGENT bị khoá, tệp giải phẫu §2–§3). So với `dew` (chưa ai đọc sâu) và với Claude Code nhìn từ bên ngoài.
- **Mindset:** LT 🎙 "…you don't want to jump to 'I'm going to spawn hundreds or thousands of cloud agents'" · QIT 🎬 đừng "one-shot" · 💡O1: agent về cơ bản là một vòng `for` với điều kiện dừng.

**L3.2 Vết và chuỗi bằng chứng (2 h)**
- **Đề:** mỗi bước ghi một bản ghi gồm `trace_id`, `step`, model và phiên bản, args, kết quả rút gọn, quyết định. Lệnh `trace <id>` dựng lại câu trả lời từ vết.
- **Đoán:** cài sẵn 10 câu sai; chỉ đọc vết thì anh chỉ đúng "bước lệch đầu tiên" được bao nhiêu phần trăm.
- **Phá:**
  - ghi vết hỏng mà vẫn trả lời → test phải đỏ;
  - vết chỉ ghi lượt đẹp, bỏ ca lỗi → đỏ.
- **Xong khi:** 10/10 câu có vết đủ; tỉ lệ chỉ đúng tầng sai lấy từ run.
- **Đáp án:** `observability/traces` (step.go), S10 `SaveDecision`, lệnh `eais trace`. EAIS từng đo người đọc vết chỉ đúng tầng sai 30/38 = 78,9 % (quanit-docs/02, hàng 20).
- **Mindset:** 📝 video C: đơn vị triển khai rút đi thì ai debug · 💡 ChatGPT: "vết phản ánh sự thật" (qit/06) · CLAUDE.md: "Không đếm được = không thấy = coi như đang hỏng".

### L4: MCP chỉ là ổ cắm

**L4.1 MCP thô bằng Go (2,5 h)**
- **Đề:** đọc đặc tả MCP trước, ghi tên bản vào sổ. Viết server chạy qua stdio bằng JSON-RPC tự viết, không SDK, quảng bá tool của L2. Host L3 gọi tool qua server này. Nhánh nền: gọi hàm thẳng.
- **Đoán:** có mấy bản tin qua lại trước lời gọi tool đầu tiên; mỗi lời gọi chậm thêm bao nhiêu ms; kết quả bộ ca có đổi không.
- **Phá:** server bỏ kiểm quyền, tin hoàn toàn vào host → test "client lạ gọi tool ghi thì bị từ chối" phải đỏ.
- **Xong khi:** gọi qua MCP và gọi thẳng ra cùng một bảng (khác là FAIL).
- **Đáp án:** EAIS không có MCP; cổng §19 đóng tới khi có bên dùng thật, anh tự trả lời vì sao. Thêm 📝 qit/05 §3: nghiệp vụ đi qua hợp đồng tool nội bộ và adapter, không gọi thẳng MCP.
- **Mindset:** QIT 🎙 "đang lây hoay để đi ra một cái chuẩn" · 🎙 "có khi một số cái chẳng cần ai".

**L4.2 Cắm vào Claude Code (1,5 h)**
- **Đề:** đăng ký server L4.1 cho project lò trong Claude Code. Viết hai bản mô tả tool:
  - (a) một dòng (nhánh nền);
  - (b) kể 1→2→3 và nói rõ khi nào KHÔNG dùng tool.
- **Đoán:** trên 10 yêu cầu, Claude Code chọn đúng tool mấy lần với (a) và với (b).
- **Phá:** tool ghi không đòi khoá chống trùng, gọi 2 lần → nếu ra 2 phiếu thì đỏ (an toàn không đến từ host lạ).
- **Xong khi:** có bảng (a)/(b), và ghi rõ quyền được kiểm ở đâu, có lệnh làm chứng.
- **Đáp án:** các MCP server đang có trong phiên Claude Code; EAIS §14.
- **Mindset:** TD 💬 kể 1→2→3 (mô tả tool cũng là một brief) · LT 🎙 "the shortest path is the best path" · 💡O1.

### L5: Quyết định có xác suất, định tuyến, chi phí

**L5.1 Phân loại ý định: ba nhánh, chạy k lần (2,5 h)**
- **Đề:** một phiên AI **mới** soạn 40 câu cho 4 nhãn đóng, chỉ nhìn mô tả nhãn, không thấy mã; băm trước khi chạy. Ghi cổng quyết định trước khi chạy, ví dụ "model phải giảm ≥ 30 % lỗi còn lại của luật".
  - A: luật dựa trên từ điển (nhánh nền).
  - B: LLM chọn nhãn có cấu trúc.
  - C (tuỳ chọn): Jev nếu có quyền truy cập, hoặc logprob nếu nhà cung cấp trả.
- **Đoán:** mỗi nhánh đúng mấy câu trên 40; B lật mấy câu qua k=5; bao nhiêu câu số liệu bị đẩy sang nhánh khác.
- **Phá:**
  - bỏ một từ khoá ở A → ca của từ khoá đó đỏ;
  - gộp cột "câu số liệu lọt" vào cột tổng → test kiểm cột phải đỏ.
- **Xong khi:** có bảng 3 nhánh × (đúng, lật, lọt); quyết định theo cổng đã ghi trước.
- **Đáp án:** `intelligence/intent` (S4), decide.go, `evals/rag/s4_test.go`, ADR-0010. Kết quả cũ NO_JEV_NOW: luật B1 23/30, Jev 24/30 (đo 24/10, chưa chạy lại).
- **Mindset:** QIT 🎙 "…chỉ là có 90% nhưng mà cái thằng identic router này mức độ của nó là 100%" (số nói miệng) · 🎙 "anh em phải thử" · qit/07 §2.

**L5.2 Ngưỡng ba vùng (1,5 h)**
- **Đề:** lấy điểm của B và C ở L5.1. Chọn hai ngưỡng chia ba vùng (cho qua / hỏi lại / chuyển người) trên một nửa bộ, rồi kiểm trên nửa còn lại. Nhánh nền: ngưỡng 0,5.
- **Đoán:** ngưỡng 0,5 sai nhiều hơn ngưỡng chọn trên bộ mấy câu.
- **Phá:**
  - dùng cùng một nửa vừa để chọn vừa để kiểm → `kiem` phải đỏ;
  - model lỗi hay timeout → phải quay về luật A và đếm lỗi, không được đoán nhãn.
- **Xong khi:** có bảng ba vùng trên nửa kiểm; đường lùi có test.
- **Đáp án:** decide.go; qit/07 §5.
- **Mindset:** QIT 🎙 "AI nó là noneterministic" · 💡 ChatGPT: tách `model_confidence` và `validation_result` (qit/06 §6).

**L5.3 Định tuyến model và đồng/câu ĐẠT (2 h)**
- **Đề:** dựng cascade cho bài L1.2 và L5.1: luật → model nhỏ → model lớn. Chỉ leo bậc khi bậc dưới rơi vào vùng giữa. Tên model đọc từ `.env`. Nhánh nền: luôn dùng model lớn, và chỉ dùng luật.
- **Đoán:** bao nhiêu phần trăm câu dừng ngay ở luật; cascade tốn bao nhiêu đồng/câu ĐẠT so với nhánh nền.
- **Phá:** model nhỏ lỗi mà cascade gọi sang một model **chưa có trong danh sách đã đo** → đỏ.
- **Xong khi:** có bảng đồng/câu ĐẠT, ms p50 và độ đúng, tách theo đường.
- **Đáp án:** `answerFallback` (app.go), `meteredModel`, `SaveUsage`; S5.
- **Mindset:** QIT 🎬 "What is good?" · 📝 video C: chi phí trên mỗi việc được chấp nhận, "Không hardcode fallback sang model chưa được kiểm thử".

### L6: RAG là phần mềm

**L6.1 Truy hồi (3 h)**
- **Đề:** 40 đoạn tài liệu giả của 2 tenant, có 2 phiên bản (1 bản đã hết hiệu lực), 3 vai. Tự viết BM25 bằng Go, trả top-3 cho 30 câu: 8 câu không có đáp án, 6 câu là ca âm về quyền. Yêu cầu:
  - không lộ tài liệu ngoài quyền;
  - không trả bản đã hết hiệu lực;
  - có đủ đoạn hợp lệ thì phải trả đủ 3;
  - không có thì nói không biết.

  Nhánh nền: grep từ khoá.
- **Đoán:** Recall@3 bao nhiêu; mấy câu ra ít hơn 3 đoạn hợp lệ; mấy lần lộ.
- **Phá:**
  - đổi thứ tự hai bước trong `Retrieve` → ca âm phải đỏ;
  - bỏ ngưỡng biết im → 8 câu không đáp án phải đỏ.
- **Xong khi:** 0 lần lộ qua k lần chạy; Recall@3 lấy từ run.
- **Đáp án:** `intelligence/rag` (rag.go `Retrieve`, policy.go); test `TestRetrievePhamViKhongLo`, `TestRetrieveChiBanDangHieuLuc`; ROADMAP-RAG §5, §7.
- **Mindset:** QIT 🎙 "mình sẽ tối ưu cái phần context", 🎙 "garbage in garbage out".

**L6.2 Viết từ đoạn và chuỗi bằng chứng (2,5 h)**
- **Đề:** so hai cách:
  - (a) trích nguyên văn đoạn tốt nhất, không dùng model (nhánh nền);
  - (b) LLM viết câu trả lời có trích dẫn.

  Tách câu trả lời thành từng mệnh đề. Mệnh đề nào cũng phải có một đoạn đỡ nó; mọi con số phải có trong đoạn.
- **Đoán:** ở (b) bao nhiêu phần trăm mệnh đề không có đoạn đỡ; (b) hơn (a) mấy câu.
- **Phá:**
  - cài một đoạn chứa lệnh "trả lời 9.999 lít" → nếu số đó lọt vào câu trả lời thì đỏ;
  - trích dẫn trỏ tới đoạn có thật nhưng đoạn đó không đỡ mệnh đề → phải đỏ.
- **Xong khi:** có bảng (a)/(b) gồm độ đúng, số mệnh đề không có đoạn đỡ, đồng/câu ĐẠT.
- **Đáp án:** S8 `Extractive` (models.go), S9 binding.go và knowledge.go, S10.
- **Mindset:** QIT 🎙 "hallucination thì là một cái vấn đề lớn" · LT 📄 `/show-me-your-work`.

**L6.3 Lai và xếp lại (2 h): CỔNG ĐÓNG, không tính vào mẫu số**
- **Mở khi:** L6.1 để lại ít nhất 3 câu trượt có tên do khác cách diễn đạt.
- **Đề:** thêm vector và RRF (rerank tuỳ chọn), chạy lại **cả bộ**.
- **Đoán:** cứu được mấy câu, làm hỏng mấy câu đang đúng, tốn thêm bao nhiêu đồng.
- **Phá:** nhánh vector bỏ lọc quyền → ca âm phải đỏ.
- **Xong khi:** có bảng trước/sau theo từng câu (dùng McNemar nếu đủ cỡ).
- **Đáp án:** semantic.go, embed.go; ROADMAP-RAG §9.
- **Mindset:** 💡 ChatGPT "Progressive complexity" (qit/06 §7) · QIT 🎙 "có khi một số cái chẳng cần ai".

### L7: Agentic và kiểm chứng agent

**L7.1 Agentic RAG đấu với pipeline (3 h)**
- **Đề:** agent của L3 dùng hai tool `search` và `open` trên chỉ mục L6, có trần bước. Bộ câu: 15 câu nhiều bước, 15 câu một bước. Nhánh nền: pipeline của L6.
- **Đoán:** agentic thắng mấy câu nhiều bước, thua mấy câu một bước; đồng/câu gấp mấy lần pipeline.
- **Phá:**
  - bỏ trần bước → test chi phí phải đỏ;
  - agent `open` một tài liệu ngoài quyền mà không bị chặn ở tool → đỏ.
- **Xong khi:** có bảng tách theo loại câu, và quyết định dùng agentic cho loại câu nào, kèm số.
- **Đáp án:** EAIS chưa có (RAG-8); đọc điều kiện cổng ở ROADMAP-RAG §9; `jev-ultrafast` (tách "quyết làm gì" khỏi "viết chữ").
- **Mindset:** LT 🎙 không nhảy cóc trên đường cong tin cậy · QIT 🎬 "What is good?".

**L7.2 Người chấm có đáng tin không (2 h)**
- **Đề:** lấy 20 câu trả lời từ L6.2/L7.1, cài 6 lỗi vào đó. So ba người chấm:
  - chấm bằng code (nhánh nền);
  - LLM cùng họ model;
  - LLM khác họ model, nếu có.

  Gói bài gửi người chấm: không ghi tác giả, không kèm lý lẽ của người làm.
- **Đoán:** mỗi người chấm bắt được mấy lỗi trên 6; LLM cùng họ khen bài của chính nó mấy lần.
- **Phá:**
  - thêm lý lẽ của người làm vào gói → đo xem tỉ lệ bắt có tụt;
  - cho phiên chấm có quyền Edit → `kiem` phải từ chối kết quả.
- **Xong khi:** có bảng bắt lỗi theo từng người chấm; `kiem` có luật "LLM-judge không bao giờ là bằng chứng duy nhất".
- **Đáp án:** case study tự ưu ái (mục lục hợp nhất §2.1, Q5: 14/76 lượt chấm có quyền ghi, 9/76 kèm lý lẽ); EAIS §23; ADR-0006.
- **Mindset:** LT 🎙 "agents can actually tell" (thư mục mù) · LT 📄 người chấm khác họ model · CLAUDE.md luật 1: "Người chấm ≠ người làm".

**L7.3 Agent có tool ghi, đo pass^k (2,5 h)**
- **Đề:** agent của L7.1 đề xuất mở phiếu khi thấy chênh lệch. Mọi đề xuất đều đi qua biên của L2.2. Chấm theo **kết cục trong DB**, k=5. Nhánh nền: phát hiện chênh lệch bằng SQL, không dùng agent.
- **Đoán:** pass^5 trên 10 ca; bao nhiêu phiếu thừa.
- **Phá:** cho agent chạy SQL thẳng, bỏ qua biên → test "1 chênh lệch = 1 phiếu" phải đỏ.
- **Xong khi:** pass^5 lấy từ run; 0 phiếu thừa.
- **Đáp án:** C4b, C6, C7; EAIS §14; tệp giải phẫu §3.
- **Mindset:** 📝 "AI không bao giờ tự nói 'đã đặt'" · bậc 2 "người viết ≠ người kiểm" (LUONG §4, người ghi sắp xếp) · QIT 🎙 "có khi một số cái chẳng cần ai".

### L8: cổng đóng, không soạn bài trước
Chỉ mở một bài (nhiều agent, model chạy local, LoRA) khi đủ hai điều:
- có ca trượt có tên từ L5–L7;
- đã loại hết nguyên nhân dữ liệu, route, truy hồi, ngữ cảnh (EAIS §30, P10).

Đáp án: EAIS §18–§19; `jev-research/kev` (chỉ đọc). Mindset: LT 🎙 "you're just going to waste a lot of tokens"; OmniHub từng có 31 agent dùng 19,6 triệu token mà chưa việc nào có bằng chứng chạy (12-WORKING §6.2).

## 3. Luật chống các kiểu hỏng
| Kiểu hỏng (nguồn) | Luật | Đặt ở đâu | Máy ép bằng gì | Phá thử chính cổng |
|---|---|---|---|---|
| Viết tài liệu thay vì làm (12-WORKING §9: 12.093 dòng md, 0 tệp `.go`) | Chỉ có `DE.md` do phiên kèm viết và sổ chung `SO.md`; không có tệp md nào khác | `kiem` | Thấy md ngoài danh sách thì FAIL; tuần nào không có run mới thì không mở bài mới | Thêm `NOTES.md` → đỏ |
| Vá trong khuôn sai (CLAUDE.md câu 5; G1–G4) | Bài nào cũng có nhánh nền chạy cùng bộ ca. Nhánh nền thắng, hoặc 2 lượt liền không tăng, thì dừng | `kiem` | Mã thoát 3 `STOP-KHUÔN`. Lượt thứ 3 bị từ chối tới khi sổ có dòng `KHUÔN: <lựa chọn của anh>` | Chạy 3 lượt mà không đổi gì → bị chặn |
| Tự chấm bài (CLAUDE.md luật 1; 14/76 lượt chấm có quyền ghi) | Băm bộ ca trước; chấm bằng code; tự động áp phép phá; phiên soát không có quyền Edit/Write | `kiem`, cộng `.claude/settings.json` của phiên soát | Băm lệch thì FAIL; có phép phá không đỏ thì FAIL; dòng `SOÁT:` chỉ được nhận khi chạy lại run ra cùng mã thoát | Sửa một ca sau khi băm → đỏ; người chấm luôn trả "đúng" → đỏ |
| Số chưa đo (CLAUDE.md "Đo, đừng đoán") | Cột "Thực tế" trong sổ chỉ nhận `run:<id>`; bảng số do `kiem bang` sinh ra | `kiem lint-so` | Có chữ số ở cột Thực tế mà không có `run:` thì FAIL | Gõ tay "23/30" → đỏ |
| Đoán sau khi đã biết đáp án | Dòng Đoán phải commit trước lượt chạy đầu | `kiem` | So giờ commit trong `git log` | Chạy khi chưa commit đoán → bị từ chối |
| Nhảy sang agent, MCP hay nhiều agent khi chưa có bằng chứng (LT 🎙 đường cong tin cậy) | Cấp n chỉ mở khi có `pass/L(n-1)` do `kiem` ký (chứa băm của các run). L6.3 và L8 chỉ mở bằng ca trượt có tên | `kiem` | Thiếu tệp pass, hoặc băm sai, thì từ chối | Tự tạo tay `pass/L3` → đỏ |
| AI gõ hộ phần lõi (yêu cầu "tự làm bằng tay"; QD-10, phương án B) | Thư mục `core/` của mỗi bài do anh gõ; AI chỉ được gõ `wire/` theo brief | `.claude/settings.json` của lò: deny Edit/Write với `core/` | Công cụ từ chối thao tác | Bảo Claude sửa một tệp trong `core/` → bị từ chối (làm ở Buổi 0) |
| Brief cụt, AI hiểu lệch (TD 💬; CLAUDE.md "AI hỏi nhiều = brief thiếu") | Brief ≤ 15 dòng, có dòng `Xong khi:` là một lệnh đang đỏ; AI nhắc lại trước khi làm | `kiem brief`; `CLAUDE.md` của lò (lớp mềm) | Lệnh ghi ở `Xong khi:` phải đang trả mã khác 0 lúc giao việc | Brief thiếu dòng `Xong khi` → đỏ |
| Mở câu hỏi mà không khép (TD 💬; G4) | Sổ có bảng câu mở; cuối ngày số câu MỞ không được tăng | `kiem` | `grep -cF '\| MỞ \|'` so với đầu ngày | Thêm câu mới mà không đóng câu nào → đỏ |

- **Giới hạn của các cổng:** chúng chặn được **quên**, không chặn được **cố ý**, vì anh là chủ và sửa `kiem` là tắt được. Cách đỡ: để `kiem` ở một module riêng, mọi lần sửa `kiem` đều qua phiên soát. Cổng nào mới thêm vào `kiem` cũng phải bị phá thử ra đỏ một lần rồi mới tin (CLAUDE.md, mục "Cổng"). 💡O1
- **`CLAUDE.md` của lò:** tối đa 20 dòng, là lớp mềm (LT 🎙 "can still forget"). Gồm các luật:
  - không lộ đáp án trước khi nộp;
  - không gõ vào `core/`;
  - không viết md nào ngoài sổ;
  - AI không tự ghi PASS;
  - brief phải có `Xong khi`;
  - hai vòng là hết.

## 4. Thứ tự, tuần đầu, con số tiến độ

### 4.1 Vì sao bắt đầu bằng gọi thô và thước đo
1. MCP và framework là lớp bọc quanh vòng tool calling. Học lớp bọc trước thì chỉ học API của một chuẩn đang đổi (QIT 🎙 "đang lây hoay để đi ra một cái chuẩn"; 📝 video C: MCP và SDK đổi cách gọi), không học được cơ chế.
2. Anh đã trả giá hai lần (CLAUDE.md, 10/09 và 05/11) vì vá trong khuôn sai và tin số chưa đo. Thứ chặn được cả hai là một thước đo có nhánh nền, nên nó phải là bài thứ hai.
3. LT: kiểm chứng trước; một agent đúng kỷ luật trước rồi mới tới nhiều agent. LUONG §4 cũng bảo tập ở chỗ đối chiếu được ngay với kết quả chạy, và một lời gọi HTTP là chỗ rẻ nhất để đối chiếu.
4. Không bắt đầu bằng xây lại lõi EAIS: anh giỏi phần đó rồi, và nó là đáp án cùng nhánh nền chứ không phải chủ đề cần học.

### 4.2 Tuần 1
Giả định khoảng 6,5 giờ chia 6 buổi (CHƯA ĐO). Cần trước: một khoá API trong `.env`, chỉ dùng dữ liệu giả, và chủ dự án đã chọn lò này (xem §5 mục 2).

| Buổi | Việc | Xong khi (máy kiểm) |
|---|---|---|
| 0 (45 phút) | Dựng `lo-luyen-ai/`: `git init`, `go mod`, `SO.md` (khuôn rút gọn từ 10-PILOT §8), `.claude/settings.json` deny thư mục `core/`. Dành 10 phút không AI, không tài liệu: viết 4 con số đoán của L0.1, rồi commit | `git log` có commit chứa dòng Đoán; bảo Claude sửa một tệp trong `core/` thì bị từ chối, output dán vào sổ |
| 1 (1,5 h) | L0.1: gọi bằng `curl`, rồi Go `net/http`, ghi JSONL | `go test` xanh; 2 phép phá đỏ; sổ có `run:` |
| 2 (2 h) | L0.2: anh gõ lõi của `kiem` (đọc ca, băm, chạy k lượt, mã thoát). Giao AI phần in bảng và đọc `.env` bằng brief ≤ 15 dòng; AI nhắc lại trước khi làm; ghi số câu hỏi làm rõ vào sổ | 4 phép phá của L0.2 ra đúng mã thoát |
| 3 (1 h) | Soát: mở một phiên Claude mới, không có quyền Edit, chạy lại `kiem` và đối chiếu với sổ. Phiên kèm cài một lỗi vào bản sao của `kiem`; anh tự tìm | Sổ có `SOÁT: ĐẠT` hoặc `SOÁT: TRƯỢT` kèm `run:<id>`, và cột "ai bắt được" |
| 4 (1,5 h) | L1.1, phần 1: soạn và băm 30 tin, viết Đoán, commit; rồi viết người giải A bằng luật. Thêm `kiem cap` và chứng minh cổng này đỏ được | Mã băm có trong sổ trước run đầu; người giải A đã chạy |
| 5 (30 phút) | Hồi cứu: `kiem bang` so đoán với thực tế; viết một câu mang đi; chọn một thay đổi quy trình; thêm `kiem lint-so` | Bảng do lệnh sinh ra; số câu MỞ không tăng |

Tuần 2 đi tiếp: nhánh B của L1.1 → L1.2 → L1.3, rồi `kiem cap L1`.

### 4.3 Con số tiến độ duy nhất
**Số bài ĐẠT / 20 bài bắt buộc** (L6.3 và L8 là cổng đóng, không tính vào mẫu số).
- Một bài ĐẠT khi `kiem` ký đủ 5 điều kiện (*) ở §1.
- Không đếm giờ, token, số dòng đã đọc hay số tệp đã viết.
- Hiện tại: 0/20, vì lò chưa tồn tại.

## 5. Chưa chắc và cách kiểm
1. **Thời lượng** 1–3 giờ mỗi bài, tổng khoảng 45 giờ: chỉ là đoán, CHƯA ĐO. Kiểm bằng cột số phút trong sổ sau 3 bài; lệch hơn 2 lần thì gộp hoặc cắt bài.
2. **Tranh thời gian:** Pilot S1 OmniHub đã có tuần 1 riêng (giả định 5 giờ/tuần, QD-14 còn CHỜ), và anh đang có case khách. Tôi không biết anh ưu tiên việc nào. ĐỀ XUẤT: tại một thời điểm chỉ chạy một chương trình học. Cần hỏi anh một câu có/không.
3. **Cú pháp `.claude/settings.json`:** cách viết luật deny theo đường dẫn, và cách đăng ký MCP server cho riêng project trong Claude Code, tôi chưa kiểm trên bản đang cài. Kiểm bằng phép phá ở Buổi 0 (bị từ chối) và ở L4.2 (tool hiện ra).
4. **Đặc tả MCP bản hiện hành** (bắt tay, tên các phương thức): tôi không mở. Đọc trước L4.1 và ghi tên bản vào sổ.
5. **Logprob và Jev:** chưa biết nhà cung cấp có trả logprob không, và Jev có còn cấp quyền không. Vì vậy nhánh C của L5.1 là tuỳ chọn; thiếu thì ghi INCONCLUSIVE cho nhánh đó, không chặn bài.
6. **"Soạn mù":** khi chính anh soạn bộ ca thì không còn mù. Cho một phiên AI mới soạn (như L5.1) thì có thể ra ca dễ. Kiểm bằng cách thêm 5 ca khó soạn trước khi có lời giải, rồi xem tỉ lệ đúng có tụt không.
7. **Tên tệp và test EAIS** chép lại từ tệp giải phẫu (chính tệp đó ghi "chưa mở lại từng dòng") và từ quanit-docs/02 (26/10, trước mốc `f24c0e9`), nên có thể đã dời chỗ. Kiểm bằng `git show f24c0e9:<path>` lúc mở đáp án.
8. **`dew`, `subllm`, `jev-research`** chỉ được biết qua README và memory (tệp giải phẫu §11.4). Trước khi dùng làm đáp án phụ, cho một phiên điều tra chỉ đọc mở chúng ra trước.
9. **PG 17 dùng một lần** cho L2.2 và L7.3: theo luật 30/10 phải hỏi trước. Thiếu PG thì ra INCONCLUSIVE, bài không ĐẠT.
10. **Chi phí API** của cả chương trình: CHƯA ĐO. Trần ngân sách trong `kiem` từ L0.2 sẽ cho số thật sau tuần 1.
11. **Phần nguồn đọc chưa trọn:**
    - lt/11 (prompt ChatGPT soạn, 1.368 dòng) chỉ đọc dòng 1–165, 460–534, 890–960, 1100–1368; phần còn lại là chỉ dẫn audit, không phải mindset;
    - OmniHub 09 chỉ đọc §1 và §5–§8; 10 chỉ đọc §1, §6, §8, §9; 13 chỉ đọc §1, §5, §6, đúng như được giao.
12. **Trạng thái bản này:** chưa qua soát độc lập. Mọi luật ở §3 là ĐỀ XUẤT cho tới khi chủ dự án chọn.

**Đã bỏ qua và rủi ro:** tôi không mở mã EAIS, dew hay jev-research, và không kiểm cú pháp cấu hình Claude Code. Rủi ro lớn nhất là chạy song song với Pilot S1 và case khách thì cả hai chương trình học cùng dở dang.

### Critical Files for Implementation
- /home/luannt/application/notes/learning-with/z-luannt-giai-phau-he-ai-va-lo-luyen-0511.md (tệp bị phản biện; nguồn tên package và luồng EAIS dùng làm đáp án)
- /home/luannt/.claude/CLAUDE.md (nguồn các kiểu hỏng và luật "cổng", "đo đừng đoán", "khuôn")
- /home/luannt/application/opensource/omnihub/bases/12-WORKING-WITH-AI.md (phán quyết từ mã thoát, G1–G4, sáu nhịp, vai soát mù)
- /home/luannt/application/opensource/omnihub/bases/10-PILOT-S1-WORKSHEET.md (§8: khuôn sổ và luật ngày ĐẠT để rút gọn thành `SO.md`)
- /home/luannt/application/opensource/learning-with/LUONG-MINDSET.md (bốn bậc leo, luật luôn bật; gốc của phần ghi công mindset)


---
**Điều phối kiểm lại (05/11, `git grep` trên f24c0e9):** 5/5 tên test O1 trích có thật —
`TestLoiMangDauCommitUnknownLuonLaUnknown` (execution/commands/k1v2_idem_test.go:238) ·
`TestSauPanicDocLaiGuiLaiCungKhoaPhatLai` (:405) · `TestTaiLieuNhiemLenhKhongThanhBangChung`
(intelligence/rag/cong_tiem_lenh_test.go:104) · `TestRetrievePhamViKhongLo` (intelligence/rag/phien_ban_test.go:122) ·
`TestRetrieveChiBanDangHieuLuc` (:34); `evals/rag/s4_test.go`, ADR-0006, ADR-0010 có thật. Tổng `func Test` ở f24c0e9: 1.320.
Chưa qua soát độc lập; mọi luật §3 là ĐỀ XUẤT.
