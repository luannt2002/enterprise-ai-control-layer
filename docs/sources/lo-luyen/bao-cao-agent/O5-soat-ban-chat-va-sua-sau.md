KET-LUAN: KHONG-DAT

Tệp 03 có 4 lỗi chặn. Ba lỗi là sai sự thật về mã hoặc số liệu, một lỗi là dùng sai luật Little khi dạy người mới. Phần lớn `tệp:dòng` còn lại đều đúng. Phần B ở 00, 01, 02 đạt, chỉ còn lỗi nhỏ; cả 4 tệp không có tên hãng, model, endpoint, khoá hay tên khách.

Quy ước lệnh dùng bên dưới:
- `E` = `/home/luannt/application/opensource/enterprise-ai-control-layer`, `R=f24c0e9`, `S` = `git -C $E show $R:`
- `W` = `…/eais-wt/w-prov`
- `L` = `learning-with@19b49fe`
- `D` = `dew@1cc4a08d`

Tôi chỉ chạy lệnh đọc. Không chạy mã repo; không mở `holdout*`, `.env*` hay dữ liệu khách.

## Bảng phần A (60 khẳng định, trải từ mục 0 tới mục 7)

| # | khẳng định | dòng 03 | lệnh | kết quả |
|---|---|---|---|---|
| 1 | `intelligence/models` là cửa duy nhất tới model; đầu ra là ĐỀ XUẤT | 32, 70 | `S intelligence/models/models.go \| sed -n 1,2p` | ĐÚNG |
| 2 | Lệnh C0–C7 không gọi model; C2 bị bỏ qua | 34, 114 | `S execution/commands/pipeline.go \| sed -n '3p;407p'` | ĐÚNG |
| 3 | `rewriteTurns = 3`, lịch sử nằm trong RAM | 45 | `S cmd/eais/app.go \| sed -n 644,646p` | ĐÚNG |
| 4 | Lấy ≤ 3 đoạn (`ask.go:41`), mỗi đoạn ≤ 1200 ký tự | 46 | `S core/pipeline/ask.go \| sed -n 41p`; `git grep -n 1200` | SAI một phần: số 1200 nằm ở `rag.go:197` (`maxGroup`, trần cho một nhóm), không ở `:41` |
| 5 | Một claim cho cả câu, id do model tự khai (`chat.go:91-98`) | 47, 93 | `S intelligence/models/chat.go \| sed -n 91,98p` | ĐÚNG |
| 6 | "`finish_reason` khác stop thì coi là lỗi" (dẫn `:91-98`) | 47 | `sed -n 128p` | SAI một phần: luật nằm ở `:128`, và `finish_reason` rỗng cũng được nhận |
| 7 | Không gửi temperature, `MaxTokens` 1024 | 48, 71 | `sed -n '27p;39p'` | ĐÚNG |
| 8 | Mỗi lượt gửi đúng 2 tin system + user | 71 | `sed -n 110p` | ĐÚNG |
| 9 | Repo ghi rằng model hiện hành trả 400 nếu gửi temperature | 77 | `git grep -n temperature … \| grep 400` → CHO:72, CHANGELOG:354 | ĐÚNG |
| 10 | `Bound` chỉ kiểm id có trong ngữ cảnh | 49, 231 | `S reliability/validation/knowledge.go \| sed -n 303,327p` | ĐÚNG |
| 11 | `Fidelity` chấp nhận số khớp **bất kỳ** đoạn nào | 50, 105 | `S …/numeric.go \| sed -n 128,151p` | ĐÚNG |
| 12 | Câu HYBRID và câu giống bí mật không ra model | 51, 214 | `S cmd/eais/app.go \| sed -n 595,610p` | ĐÚNG |
| 13 | Vân tay = sha256{subject, metric, day}; cùng khoá khác vân tay thì từ chối | 52, 118 | `S …/pipeline.go \| sed -n 622,648p` | ĐÚNG |
| 14 | "conn closed" bị coi là không biết; UNKNOWN đi kèm lời "gửi lại cùng command_id" | 53, 119 | `S …/pgticket.go \| sed -n 363,369p`; `S …/command.go \| sed -n 182,185p` | ĐÚNG (cách đặt ở cột "bẫy" gây hiểu lầm, xem lỗi nhỏ N3) |
| 15 | C4 đóng mặc định; lọc quyền trước khi chấm; chặn vai BYPASSRLS | 54, 117 | `sed` `pipeline.go:577-580`, `rag.go:696-714,787-788`, `pgstore.go:55-62` | ĐÚNG |
| 16 | `gate < MinScore` thì im; `MinScore > 0` rẽ sang đường lai trước luật chủ đề | 55, 140 | `S …/semantic.go \| sed -n 206,212p`; `S …/rag.go \| sed -n 812,822p` | ĐÚNG |
| 17 | "…nên im chỉ còn nhờ một điểm số" | 140 | `rag.go:814-817` (`missingSections`); `semantic.go:119` | SAI một phần: còn 2 đường im khác |
| 18 | `decide.go:19-20`; `NewDecider` có 0 nơi gọi ngoài test | 56, 73 | `git grep -n NewDecider $R -- '*.go'` | ĐÚNG |
| 19 | McNemar tự ĐẠT khi < 10 cặp lệch; 7 luật nối bằng AND | 57, 170 | `S evals/g7.go \| sed -n '37,45p;235,251p'` | ĐÚNG |
| 20 | Bẫy trong mã: "nhánh nền top-3 là hình nộm" | 57, 171 | `S evals/baseline/baseline.go \| sed -n 24,32p` → `DefaultTopK = 10` | SAI (lỗi chặn C2) |
| 21 | 10 ca ở top-3, 43 ca ở top-10 | 171 | như trên | ĐÚNG (số do repo ghi) |
| 22 | `mutate.sh:16-18`: chỉ 3 danh mục thoát khác 0 | 58, 245 | `S scripts/mutate.sh \| sed -n 15,18p` | ĐÚNG |
| 23 | `ci.yml` có 0 dòng nhắc đột biến; có 47 tệp `scripts/dot-bien*` | 245 | `grep -cE 'mutate\|dot-bien'` → 0; `ls-tree … \| grep -c '^scripts/dot-bien'` → 47 | ĐÚNG |
| 24 | `scorerFrozen = false`, nên G7 luôn CHẶN | 58, 169 | `S …/g7run/main.go \| sed -n '69,71p;150,168p'` | ĐÚNG |
| 25 | Không lưu được vết thì không giao câu (`/v1/ask`) | 59, 161 | `S cmd/eais/server.go \| sed -n 248,261p` | ĐÚNG |
| 26 | `/healthz` chỉ ping PG; `TraceSaveFailed` chỉ được đọc ở `main.go:259` | 59, 172 | `git grep -n TraceSaveFailed …` | ĐÚNG |
| 27 | main: 10 s / 3 s / 30 s | 5, 60, 182 | `S cmd/eais/app.go \| sed -n 578,581p`; `server.go:62` | ĐÚNG |
| 28 | w-prov: 600 s (`app.go:611`), 660 s (`server.go:65`), cả hai tệp đang `M` | 5, 185 | `grep -n` trên W; `git -C $W status --short cmd/eais` | ĐÚNG |
| 29 | Mỗi lần gửi 60 s; `MaxRetries` mặc định 2 | 60, 72 | `caller.go:49`; `embed.go:51` | ĐÚNG |
| 30 | Usage của cả lượt ghi dưới 1 tên model; Embed / Rerank không trả usage; bảng không có cột tiền | 61, 256-258 | `server.go:319`; `embed.go:95,115`; `0003…sql:58-72`; grep các migration sau | ĐÚNG |
| 31 | Cổng §19, test AST, 2 chìa | 62, 184 | `CLAUDE.md:853-875`; `unit_test.go:200-218`; `app.go:134-166` | ĐÚNG |
| 32 | "Đường hỏi chỉ có **một** chỗ gọi model: `ask.go:792`" `[ĐO]` | 92 | `git grep -nE '\.Rewrite\(\|\.Embed\(\|\.Rerank\(' $R -- '*.go' ':!*_test.go'` | SAI (lỗi chặn C1) |
| 33 | Đường lùi ghi "(dự phòng — …)"; `unusable` chỉ xét lỗi gọi + `Bound`; sai số thì rơi vào `fallback_unverified` | 94-95 | `app.go:621-641`; `ask.go:832-841` | ĐÚNG |
| 34 | dew fail-open | 125, 244 | `git -C $D show $D:internal/hooks/runner.go \| sed -n '55,63p;210,217p'`; `hooked_tool.go:70-72` | ĐÚNG |
| 35 | Điểm từ khoá = Σ log(1+N/df), không phải BM25 | 139 | `S …/rag.go \| sed -n 1082,1091p` | ĐÚNG |
| 36 | RRF k=60 | 136 | `semantic.go:51-52,174,179` | ĐÚNG |
| 37 | 4/30, 23/30, 24/30 với 37 lời gọi | 149 | `S docs/ROADMAP-RAG.md \| sed -n 645,656p` | ĐÚNG |
| 38 | "Còn thiếu 1 câu nữa mới chạm cổng" (đặt ngay sau 24/30) | 149 | như trên | SAI (lỗi chặn C3) |
| 39 | Chấm lại 22 → 19 và 22 → 15 | 148 | như trên, `:667-669` | ĐÚNG |
| 40 | `MinCover = 0,5`, `howLongTie = 0,75`, cả hai có nhãn `shortcut:` | 150 | `du_phong_s4.go:29-30`; `ask.go:43-46` | ĐÚNG |
| 41 | ≈ 409,6 MB ở 100.000 đoạn × 1.024 chiều | 150 | tính tay với float32 × 4 B | ĐÚNG |
| 42 | AGENT / TOOL / WORKFLOW rơi vào `default` ⇒ `FaultCode` | 156 | `ask.go:318-321` | ĐÚNG |
| 43 | dew có NO_CHANGE / STALLED; 0 trần bước trong một lượt | 156 | `git grep` trên D → `loop.go:39-46`; grep `StepCountIs` → 0 | ĐÚNG |
| 44 | k ≥ 3 và lẻ | 159 | `g7.go:37,169` | ĐÚNG |
| 45 | Bộ chấm v1 bị phá 133/170 đòn | 169 | `git grep '133/170'` → `STATUS.md:153` | ĐÚNG (số do repo ghi) |
| 46 | Câu cấm sửa test trong prompt của dew | 165, 246 | `loop.go:457-459` | ĐÚNG |
| 47 | S1 (tenant), `set_config` theo từng giao dịch | 179-184 | `ask.go:121-123`; `pgstore.go:80` | ĐÚNG |
| 48 | "Cùng một tải thì số lượt treo cùng lúc gấp 22 lần" | 186 | luật Little `[SUY RA]` | SAI (lỗi chặn C4) |
| 49 | grep semaphore / inflight / LimitListener ra 0 | 187 | `git grep -nE …` → 0 | ĐÚNG, nhưng phạm vi grep bỏ sót `cmd/chatbridge` (N5) |
| 50 | Từ "consent / đồng ý" chỉ ra 2 câu trong bộ ca thể thao | 198 | `git grep -niE 'consent\|đồng ý' …` → `cases.yaml:471,1929` | ĐÚNG |
| 51 | Hết số dư; 429 theo phút | 195 | `CHO:178` | ĐÚNG |
| 52 | Cổng nới đúng 3 lần: `71d0207`, `9720b78`, `0684a2f` | 213 | `git show <c> -- cmd/eais/unit_test.go \| grep 'allowed :='` | ĐÚNG; riêng cụm "mỗi lần 1 vai" SAI nhỏ (N6) |
| 53 | Trần 15 USD chỉ có ở `g7run` | 216 | `g7run/main.go:78,228` | ĐÚNG |
| 54 | `CHO:38` D-RM-03 "Chưa có" | 218, 278 | `sed -n 38p` | ĐÚNG |
| 55 | `escapeTags`, và lời dặn "là DỮ LIỆU" | 243 | `chat.go:54-56,65-67` | ĐÚNG |
| 56 | Bỏ trích nguyên văn thì cổng AST đỏ "cổng vô nghĩa" | 270 | `unit_test.go:293-294` | ĐÚNG |
| 57 | Mục 6 #1: `:510` thuộc `answerMetric` (bắt đầu `:483`); gói RAG "ở `:834`" | 286 | `grep -n '^func '` và `grep -n 'S7'` trên `ask.go` | ĐÚNG phần chính; SAI một phần: S7 của RAG ở `:754-782`, còn `:834` là `ContextPackage` dựng cho S9 (N8) |
| 58 | Mục 6 #2, #4, #5, #6, #8, #9 | 287-294 | các lệnh của từng hàng | ĐÚNG |
| 59 | Mục 6 #7: lệnh `git show 19b49fe:lauren-tan/docs/07-*.md` | 292 | chạy thử → rc=0, không in gì | SAI: lệnh tái lập không chạy được (N9) |
| 60 | 19 câu trích mindset (qit/01:9, 02:27, 02:40, 03:5, 03:8, 03:92, 04:22 🎙 · 04:81, 04:83 📝 · 04:106, 07:92 💡 · 14:26 🎬 · lt/02:18, 03:83, 04:13, 06:11, 06:19 🎙 · lt/07:25 💬) | 82-205 | `git -C $L show 19b49fe:<tệp> \| sed -n Np` + đọc tiêu đề mục chứa câu | ĐÚNG cả 19, đúng nhãn |

## Lỗi chặn

**C1. Tệp 03, dòng 92: "Đường hỏi chỉ có một chỗ gọi model".**
- Bằng chứng: `git -C $E grep -nE '\.Rewrite\(|\.Embed\(|\.Rerank\(' f24c0e9 -- '*.go' ':!*_test.go'` ra:
  - `core/pipeline/hoi_thoai.go:106` (viết lại câu hỏi);
  - `intelligence/rag/semantic.go:137` (nhúng câu hỏi);
  - `intelligence/rag/semantic.go:193` (xếp lại).
- Lệnh `[ĐO]` của 03 chỉ đo `.Generate(`. Ngay cả danh sách đó cũng thiếu `intelligence/models/chat.go:47` và `tenants/construction/win/gen/cmd/gen/main.go:25`.
- Câu này mâu thuẫn với chính 03:256 ("lớp viết lại và S8 cộng chung bộ đếm") và với 00:535.
- Cách sửa: "Đường hỏi có một chỗ gọi model **sinh câu** (`ask.go:792`). Theo pack, cùng lượt còn có thể gọi viết lại (`hoi_thoai.go:106`), nhúng (`semantic.go:137`) và xếp lại (`semantic.go:193`)."

**C2. Tệp 03, dòng 57 và 171: "nhánh nền top-3 là hình nộm" được xếp là bẫy trong mã.**
- Bằng chứng: chú thích ở `baseline.go:24-31` giải thích vì sao **không** lấy 3; `:32` là `const DefaultTopK = 10`. Thêm nữa, `g7run/main.go:272-273` ghi chú ra vết khi `top-k` lệch số trong hợp đồng.
- D3:62 (H2) ghi đúng, và nêu bẫy thật là: nhánh nền luôn chỉ dùng từ khoá (`baseline.go:69` không gắn Semantic). Vì vậy khi EAIS bật truy hồi lai, hai bên khác nhau ngay ở bước truy hồi.
- Cách sửa: đổi cột bẫy ở hàng 13 thành ý trên, kèm "top-3 đã được tránh (`DefaultTopK = 10`)". Sửa câu 03:171 theo cùng hướng; 03:275 (#9) giữ được nếu ghi rõ đó là giả định.

**C3. Tệp 03, dòng 149: cụm "Còn thiếu 1 câu nữa" đặt ngay sau 24/30.**
- Bằng chứng: `S docs/ROADMAP-RAG.md | sed -n 648-655`:
  - B3 đạt 24/30, tức 6 lỗi, bớt 1/7 = 14 %, còn thiếu 2 câu;
  - **B4 đạt 25/30**, bớt 2/7 = 28,6 %, mới là "thiếu 1 câu".
- 00:472 ghi đúng là B4, nên 03 đang mâu thuẫn với 00.
- Cách sửa: thêm "B1 rồi mới gọi model (B4): 25/30, 10 lời gọi; thiếu đúng 1 câu".

**C4. Tệp 03, dòng 186 (00:557 cũng vậy, dù đã rào "có thể"): "Theo L = λ × W, cùng một tải thì số lượt treo cùng lúc gấp 22 lần".**
- `[SUY RA]`, theo hiểu biết chung: trong luật Little, W là thời gian **trung bình** một lượt nằm trong hệ, không phải trần giờ. Nới trần chỉ làm L tăng khi lượt thật sự chạy lâu (bên thứ ba chậm hoặc treo). Con số 22 lần là **trần trên**, khi mọi lượt đều chạm trần.
- Đây là lỗi dạy sai cho người mới.
- Cách sửa: "Khi bên thứ ba treo, số lượt treo cùng lúc có thể tới 22 lần (trần trên, lúc mọi lượt chạm trần)."

## Lỗi nhỏ (03)

- **N1.** 03:46: số 1200 ký tự phải dẫn `intelligence/rag/rag.go:195-197` (`maxGroup`, trần cho một nhóm câu dẫn + mục con).
- **N2.** 03:47: luật `finish_reason` nằm ở `chat.go:128`; `finish_reason` rỗng cũng được nhận.
- **N3.** 03:53: chuyện "conn closed vẫn mang SafeToRetry = true" là hành vi của thư viện pgx, và EAIS **đã chặn** nó ở `pgticket.go:363-369`. Nên ghi ở cột cơ chế, không ghi ở cột bẫy.
- **N4.** 03:140: Sửa thành "im còn nhờ điểm số **và** luật mục thiếu (`rag.go:814-817`)".
- **N5.** 03:187: Grep bỏ sót `cmd/chatbridge`. Ở đó có trần worker `MAX_INFLIGHT` (`bridge.go:64,103`), mà đường bot đi qua đó. Cần ghi rõ phạm vi của grep.
- **N6.** Số vai:
  - 03:213 ghi "mỗi lần 1 vai", nhưng `0684a2f` thêm cả `NewEmbedder` lẫn `NewReranker`;
  - 03:216 và 03:259 ghi "3 vai đã mở", trong khi có 4 vai (unit_test:204 ghi "Bốn hàm dựng").
  - Cách sửa: "4 vai qua 3 lần mở".
- **N7.** 03:221: "cổng §19 là chỗ duy nhất…", rồi "ba quyết định còn lại". Nhưng bảng ở mục 3 có 7 hàng, và hàng tenant/quyền có mã nối lẫn test. Cần thu hẹp câu này.
- **N8.** 03:286 (00:94 cũng vậy): Đổi `:834` thành `ask.go:754-782` (S7 của RAG).
- **N9.** 03:292: Lệnh phải dùng tên tệp đầy đủ `lauren-tan/docs/07-ket-noi-3-mindset-vao-luong-8-buoc.md`.
- **N10.** 03:295: Câu "tôi không mở repo C-1" đã lỗi thời so với 00:379-383 (có `[ĐO grep]`). Tôi đã kiểm C-1:
  - `retrieval_12docs_6cat_scoreboard.csv:2` có `hit_rate` 0.25;
  - `rescored…scoreboard.csv:2` có faithfulness 0.9402, context_recall 0.8817;
  - `metrics.py:453` có `min_overlap_chars=50`.
  - Kết luận "mới nghi" vẫn giữ. Riêng k=4 của "Hit@4" thì chưa kiểm được.
- **N11.** 03:308 viết "không phải vòng đọc mới". Nhưng D0–D4 (6 báo cáo, tạo 21:35–21:38) là một vòng đọc mới, mở **sau** ĐỀ XUẤT ở 02:260 (18:54). Nên ghi thẳng là đã vượt ĐỀ XUẤT.
- **N12.** 03:3 tự gọi mình là "ĐÁP ÁN của phiếu 02", còn 02:7 ghi đáp án nằm ở 00. Cần thống nhất.
- **N13.** MCP (03:127) `[SUY RA]`: đúng về bản chất. Nhưng mô tả tool (`tools/list`) cũng là chữ từ ngoài đi vào ngữ cảnh model, và spec có phần authorization. Nên đổi thành "không tự kiểm quyền nghiệp vụ".
- **N14.** 03:8: Danh sách đường dẫn rút gọn thiếu `pipeline.go` (`execution/commands`).

## Kiến thức nền (A2, `[SUY RA]`)

- **Token, logits, softmax, lấy mẫu, temperature** (03:68): đúng. "80/1.000 lần ở temperature 0, do cỡ batch thay đổi" khớp với nghiên cứu công khai về việc kernel không bất biến theo batch.
- **Embedding đo gần nghĩa, không đo đúng sai:** đúng.
- **Tool calling** (model đề xuất, host chạy): đúng.
- **MCP:** đúng về bản chất (xem N13).
- **RRF** = Σ 1/(k+hạng), k=60: đúng.
- **Tổng IDF so với BM25:** đúng. BM25 có thêm phần bão hoà tần suất từ (k1) và chuẩn hoá độ dài (b).
- **McNemar** (chỉ xét cặp lệch, phép nhị thức chính xác): đúng.
- **Đột biến:** đúng.
- **0,99⁵ ≈ 95,1 %:** đúng.
- **Luật Little:** SAI cách dùng (C4).

## Nhãn (A3)

- `[ĐO]`: mọi chỗ đều gắn với một lệnh git đã chạy. Riêng 03:92 khẳng định vượt quá phạm vi grep (C1).
- `[CHƯA CHẠY]`: có nhãn chung ở 03:225 và 03:301. Đạt.
- main và w-prov: tách rõ ở 03:5, 60, 185, 215, 219, 288. Đạt.
- Mindset: 19/19 câu đúng dòng, đúng nhãn. Không chỗ nào viết 📝, 🎬 hay 💡 thành "QIT nói".

## Sáu phân xử ở mục 6 (A4)

- Các hàng #1, #2, #4, #5, #7, #9: phân xử **đúng**.
- Hai chỗ chưa ổn trong đó:
  - #1: cụm "gói ở `:834`" sai chỗ (N8);
  - #7: lệnh tái lập in rỗng (N9).
- Các hàng #3, #6, #8 đúng; hàng #10 lỗi thời so với 00 (N10).

## Tính mạch lạc (A5)

Chuỗi "mỗi vòng tồn tại vì giới hạn của vòng trong" nối thật ở V0→V1 và ở V2→V3. Ba vòng còn lại bị gán giới hạn gượng ép:

- **V2a:** giới hạn thật là "không chạy được gì" của **V0** (03:32), không phải "V1 chỉ kiểm chữ".
- **V2b:** giới hạn thật là "không có dữ liệu riêng" và "không giữ quyền" của **V0**. Chính hàng 5 và hàng 10 ở mục 1 cũng ghi V2b bù V0.
- **V4:** "ai thấy gì" (tenant, quyền) không phải giới hạn của V3. Nó đã cần ngay từ V0 (hàng 10: V2a, V2b, V4 cùng bù).
- Các hàng 4, 10, 16 ở mục 1 đều cho thấy giới hạn được bù bởi vòng **không liền kề**.
- Cách sửa: đổi tiêu đề cột thành "giới hạn nào (của V0 hay của vòng nào)". Ghi rõ: V2a, V2b, V4 phần lớn bù thẳng cho V0; V3 bù cho V2; V4 bù cho V3 chỉ ở vế "thước đo, tiền, người ký".

## Phần B

**Tệp 00** (các sửa theo D1–D4 và các khối được giao):
- Đạt:
  - 00:93-94, 159-162, 171, 191-194 (đúng 7 route: grep RouteX ở intent/pipeline);
  - 00:209, 244-248, 321-326, 379-383 (C-1 đã kiểm), 470-472, 481-482 (grep INCONCLUSIVE = 0), 495-498 (luật `lead` ≥ 4 lớp, ≥ 20 điểm);
  - 00:520-522 (`/v1/commands` ở `server.go:419-424`), 528, 553-557, 572.
  - Khối 1.2 "Ở `f24c0e9` (main)" đúng: `app.go:579`, và `caller.go:78` truyền ngữ cảnh vào request.
  - Khối 0.6 đúng: `unit_test.go:206-208`, `chat.go:110`.
- Lỗi nhỏ:
  - 00:494: `McNemarExact` (`g7.go:322`) là kiểm định **hai phía**, chỉ dùng ở `evals/mcnemar/main.go:86`. Luật G7 dùng **một phía** qua `mcnemar()` / `binomialTail` (`g7.go:284-318`, `:315`). Nên dẫn `:284` và `:315`.
  - 00:126 và 00:454 ghi "4 vai", 00:556 ghi "ba vai đã mở".
  - 00:9-14: bảng nhãn không định nghĩa `[ĐỌC]`, dù dùng hơn 10 lần.
  - 00:523 ghi "(B4, `[ĐỌC]`)", nhưng 03:307 thừa nhận điều phối chưa đọc `/v1/evidence`. Tôi đã kiểm `W cmd/eais/server.go:287-324`: chỉ ghi log, không lưu vết, nên khẳng định đúng. Nên ghi "theo B4; đã kiểm `W server.go:287-324`".
  - 00:634: câu 💡 "tất định nằm ở code bọc quanh" nằm ở `qit/07:55`; `:59` là dòng hệ quả. Nên dẫn `:55-59`.
  - 00:193: `trace.go:34` mơ hồ vì có 2 tệp trùng tên. Nên ghi `execution/commands/trace.go:34`.
  - 00:209: `MaxDuration` nằm ở `loop.go:75-76`.
  - 00:557: cùng lỗi luật Little như C4.

**Tệp 02** (các sửa sau vòng 2 của O3), đạt:
- 02:78 không còn tên hãng, khớp `qit/03:25` (📝).
- Bốn câu hỏi viết lại (02:137, 02:160, 02:114, 02:155) đều trung tính.
- `hoc-cung-toi:78` ("chọn câu đoán khó hơn") đúng; sáu nhịp ở `:27-29` đúng.
- Buổi 0 = 45 phút, 10 phút viết đoán: khớp `O1:378`.
- Dòng đo cuối tệp: "24 tệp md" lúc 18:54 khớp với giờ tạo tệp (O4 tạo 18:57; D0–D4 và 03 tạo sau). Số "7631 dòng" không kiểm được. Hiện tại là 32 tệp / 8.896 dòng / 0 tệp .go, nên dòng này đã cũ.

**Tệp 01** (các sửa sau vòng 2 của O4), đạt:
- B5 có thêm "đối với app" (`app.go:596`, `ask.go:792`; `g7run` không tham chiếu `Hybrid`).
- Chạy lại K2 → 24 commit; CHANGELOG và STATUS ở `c4f6f6e` 2026-10-25; DD ở `def8b9b` 2026-10-24.
- Chạy lại K5 → rỗng; 3 tệp `pack.yaml`.
- Chạy lại K13 → `:596`; chữ HYBRID viết hoa ra `:584`.
- Chạy lại K15 → `intents.yaml:5`.
- Nhãn sơ đồ ở 01:39 đã có.
- `app.go:301` = `KnowledgeProbe`.
- Q2 / Q3 / Q5 khớp CHO:56 ("chấp nhận theo GO chung… chưa trả lời riêng").
- Lỗi nhỏ mới thấy:
  - 01:19 vẫn dẫn `CONG-TRUOC-AI.md:47` (bảng 22/10), trong khi 01:98 tự nói bảng đó đã cũ. Nên dẫn `:7,13-22`.
  - 01:225 (xem mâu thuẫn chéo #1).

## Mâu thuẫn chéo

1. **Sáu nhịp học:** 01:225 viết "(nhịp 5 của danh mục)", tức nhịp 5 của bản "phỏng theo O1" đã bỏ (00:31; bản cũ: nhịp 5 = mở đáp án EAIS). Nhịp 5 hiện hành ở 02:202 là "Vế phải ĐỎ". Nên đổi thành "00 §F mục 3".
2. **B4 so với Jev:** 03:149 lệch với 00:472 (C3).
3. **Số vai:** 03:216, 03:259 và 00:556 ghi 3; 00:126, 00:454 và 01:20, 01:95, 01:146 ghi 4.
4. **Chỗ gọi model:** 03:92 lệch với 03:256 và 00:535 (C1).
5. **Faithfulness / Hit:** kết luận khớp nhau ("mới nghi"), nhưng bằng chứng lệch: 03:295 nói chưa mở C-1, trong khi 00:382 đã có `[ĐO]`.
6. **Trần thời gian:** các giá trị 10 / 30 s (main) và 600 / 660 s (w-prov) khớp ở 00:148-153, 00:557 và 03:5, 182, 185, 288. Chỉ lệch ở 03:186 (khẳng định) so với 00:557 ("có thể"); cả hai vẫn cần sửa theo C4.
7. **McNemar:** 03:57, 170, 290 khớp với 00:496-497. 00:494 trỏ sai hàm.
8. **BM25:** khớp.
9. **Đáp án:** 03:3 lệch với 02:7.
10. **ĐỀ XUẤT:** 02:260 lệch với 03:308.

## Không kiểm được

- Con số 80/1.000 của nguồn ngoài; spec MCP "2026-07-28, không còn `initialize`" (00:230-235, 02:130). Lý do: không mở web.
- "48 vị trí" (03:8, 03:302): lệnh của 03 ra 73 dòng, sau đó gộp tay.
- "7631 dòng" lúc 18:54.
- k=4 của Hit (hàm trong C-1 có mặc định k=5).
- Thân `TestBound`; test "biết im" có dùng embedder giả hay không.
- Ghi chú F14 (D-RAG-09 chạy cho tenant thật).
- dew: phần MCP, env, cách nhận biết tràn ngữ cảnh.
- Các phép phá ở mục 4 của 03 (`[CHƯA CHẠY]`; tôi cũng không chạy).
- Riêng `answer`: đã kiểm hai điểm, cả hai đúng. Điểm hoà vốn ~23.090 token nằm ở `answer ingest/migrations/0003_model_pricing.sql:13`. Temperature = 0 là mặc định qua migration 0013.

Tôi không đọc lại toàn bộ thân 00 ngoài các khối được giao.

### Critical Files for Implementation
- /home/luannt/application/notes/lo-luyen/03-BAN-CHAT-TU-LOI-RA-NGOAI.md
- /home/luannt/application/notes/lo-luyen/00-DANH-MUC-HIEU-TU-GOC.md
- /home/luannt/application/notes/lo-luyen/01-LUONG-ROADMAP-EAIS.md
- /home/luannt/application/notes/lo-luyen/02-MUC-LUC-HOC-TU-GOC-THEO-MINDSET.md
- /home/luannt/application/notes/lo-luyen/bao-cao-agent/D3-ban-chat-agent-kiem-chung.md
