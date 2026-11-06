# D2a — Bản chất V2a: vệ tinh hành động

Nguồn kiểm: EAIS = `enterprise-ai-control-layer@f24c0e9` (`git show f24c0e9:<path>`); dew = `opensource/dew` (1cc4a08d); fantasy = `fantasy@v0.45.1`; Jev = `jev-research/typesafe-playground/lib/routeStep.ts`; mindset = `learning-with@19b49fe`. Chỉ đọc, không chạy mã/test. Dòng không ghi nguồn là EAIS. `[ĐỌC]` thấy trong mã · `[SUY RA]` suy luận · `[ĐO]` lệnh tôi vừa chạy · "tên test" = chưa chạy.

## 1. Bản chất
1. Lõi model (V0) và lớp bọc V1 chỉ sinh **chữ**. Chữ không làm đổi thế giới, không tính chính xác, không thấy dữ liệu sống. Tool calling tồn tại để chữ có hình "đề nghị gọi X với args Y" mà **host** (không phải model) là bên duy nhất hành động (R1 mục 2.1).
2. Nó giải: model "chạm" được thế giới. Nó KHÔNG giải: đề nghị có đúng không (lỗi V0 đổi thành lỗi args), thế giới đổi **đúng một lần**, ai có quyền, ghi xong thật chưa.
3. MCP chuẩn hoá ổ cắm (khám phá + gọi) để N host × M tool khỏi viết N×M adapter `[SUY RA]`. Nó không thêm trí tuệ hay an toàn: annotations của tool "KHÔNG tin cậy" (R1:82), và chữ mô tả/instructions của server là chữ ngoài chui vào prompt (§3c). Skills là chữ dặn nạp theo nhu cầu: lớp mềm.
4. An toàn thật nằm ở **thực thi tất định** (khoá chống trùng, một giao dịch, đọc lại, UNKNOWN khác FAILED) và **cổng chặn thật** (quyền đóng mặc định, hook fail-closed). Hai thứ này là mã Go/SQL thường, không liên quan model.
5. EAIS tách hai nửa. Nửa "model đề xuất" (tool calling, MCP) **chưa mở** (cổng §19). Nửa "host chạy" đã làm sẵn: `/v1/commands` do caller HTTP gọi, 0 lời gọi model (`pipeline.go:3`).

## 2. Luồng: một lệnh `POST /v1/commands/open_discrepancy_ticket`
```
caller(token) ─► authed server.go:150 ─► decodeCommand :450 (4 trường, cấm trường lạ)
 ─► Run pipeline.go:283 (hạn Tool.Timeout :290, recover → panicked :316)
    C0 accept :426 ─► C1 tenant :492 ─► [C2 skipped :407] ─► C3 params :515
    ─► C4 permission :553 (3 lớp) ─► C4b ledger :613 (khoá caller+command_id)
    ─► C5 rules :656 (Derive, R3/R4/R5) ─► C6 write :821 (WriteTicket 1 lần)
    ─► C7 conclude :910 (đọc lại giao dịch MỚI) ─► NewRecord ─► persistTrace server.go:431
```
Từng bước `[ĐỌC]`, đã mở `git show`:
1. **Danh tính từ token, không từ thân.** `authed` tra map principal (`server.go:154-155`); thân dùng `DisallowUnknownFields` (`:455`) nên trường `tenant` bị 400 (`:464-466`). C1 đòi tenant principal = tenant runtime (`pipeline.go:497`).
2. **Danh sách tool là cấu hình, hành vi là mã.** Route chỉ đăng ký cho tool có trong `tools.yaml` và kho PG (`server.go:87-90`). Tên tool phải thuộc `installedCommands` (`tools.go:43,104`); thiếu `capability` thì pack không nạp (`tools.go:125-126`). Hiện chỉ cài 1 lệnh.
3. **C0/C3 kiểm hình và miền.** UUID, NUL, UTF-8, độ dài (`pipeline.go:456-463`); metric ∈ danh sách, ngày phải đã qua (`:519-524`).
4. **C4 đóng mặc định.** `Policy.Allows` (`:566`), cùng MỘT vai có cả capability lệnh lẫn `metrics.read` (`:570`), `InScope` (`:591`). "Không tồn tại / ngoài phạm vi / thiếu quyền" cùng một thông báo (`:559-565`). Lỗi đọc danh mục → FAILED, **không** cho qua (`:577-580`).
5. **C4b khoá chống trùng.** Tra sổ lệnh theo (caller, command_id) (`:615`). Cùng vân tay → phát lại; khác → `IDEMPOTENCY_KEY_REUSED` (`:626-631`). Vân tay = sha256 của {subject, metric, day}, **không gồm command_id** (`:645-647`). DB giữ khoá chính `(tenant, caller, command_id)` (`0004_phieu_chenh_lech.sql:65`).
6. **C5 số tác động do host tính.** Caller chỉ đưa 4 chuỗi; chênh lệch lấy từ `Catalog.Derive` (`pipeline.go:684`), bản nháp phiếu dựng từ nó (`:757-763`). R5 tra phiếu OPEN cùng khoá nghiệp vụ (`:725-747`), có chỉ mục duy nhất từng phần làm chốt DB (`0004:55-56`).
7. **C6 một giao dịch, một lần.** `WriteTicket` đúng một lần (`pipeline.go:831`): BEGIN → INSERT phiếu → sổ lệnh → audit EXECUTED → COMMIT (`pgticket.go:162-181`). Lỗi chia bốn nhánh: UNKNOWN / 23505 → đọc lại phân loại / trước COMMIT → FAILED / lạ → UNKNOWN (`pipeline.go:837-852`).
8. **C7 đọc lại.** Giao dịch mới (`pipeline.go:928`, `pgticket.go:226-280`), không dùng RETURNING; so từng trường với bản chụp ý định trong bộ nhớ (`pipeline.go:975-993,1039-1057`). Lệch → `VERIFY_MISMATCH` UNKNOWN + audit `VERIFY_FAILED` (`:941-946`; `command.go:186`).
9. **UNKNOWN được giải bằng phát lại.** `COMMIT_UNKNOWN` và `READBACK_UNAVAILABLE` trả `retry=same_key` (`command.go:182,184`). Bên gọi gửi lại cùng command_id → C4b thấy sổ lệnh → phát lại + đọc lại (`pipeline.go:632,915-916`). Không ai đoán "đã ghi chưa".
10. **Mất vết không đổi kết quả** lệnh (`server.go:419-423`), khác luồng hỏi. Audit REFUSED/REPLAYED ghi riêng, ngữ cảnh không huỷ theo client (`pipeline.go:1142-1145`).

## 3. Đối chứng
**a) dew/fantasy: model tự đề xuất tool, vòng lặp chạy.**
| mặt | EAIS C0–C7 | dew/fantasy |
|---|---|---|
| ai chọn tool+args | caller HTTP, 4 trường cố định | model, tool bất kỳ trong bộ |
| kiểm args | chặt: `pipeline.go:456-463,519-524` | chỉ "JSON parse + có đủ required"; TODO schema thật (`fantasy agent.go:1236-1243`) |
| args hỏng | INVALID_REQUEST, FAILED, dừng C0 | gắn `Invalid`, đưa lỗi cho model (`agent.go:809-818`) |
| tool có tác động + JSON hỏng | không có đường "đoán" | dew **không vá** bash/write/edit (`toolcall_repair.go:21-28,36-38`): đúng |
| `finish_reason` lạ | n/a | không chạy tool call (`agent.go:1737-1741,1788`): đúng |
| lỗi lúc ghi | 3 loại + UNKNOWN (`pgticket.go:351-361`) | lỗi → chữ cho model (`mcp-tools.go:135-138` → `agent.go:861-864`), không phân "chưa gửi/đã gửi" |
| chống trùng | khoá + chỉ mục + đọc lại | 0 chỗ trong đường chạy tool `[ĐO]` (grep `idempot` non-test: 11 hit, đều là chữ "idempotent" trong comment của việc khác) |
| quyền | vai + phạm vi, đóng mặc định | hỏi người; không người trực thì tự duyệt (`permission.go:245-252`); allowlist (`:219-222`) |
| dừng vòng | không có vòng | không trần bước `[ĐO]` (grep `StepCountIs\|MaxSteps` non-test = 0); dừng bằng ngữ cảnh/lặp (`agent.go:1458-1505`) |

Đánh đổi: dew linh hoạt (tool tuỳ ý) nhưng mọi bảo đảm nằm trong từng tool và trong lời dặn. EAIS cứng (1 lệnh) nhưng chứng minh được từng bảo đảm bằng test PG thật. `[SUY RA]` Khi nối model vào EAIS, model chỉ điền 4 chuỗi, C0–C7 vẫn là cổng; command_id phải do host sinh, vì model sinh mới mỗi lần thử lại sẽ mất khoá chống trùng.

**b) Hook và quyền: fail-open ở dew** `[ĐỌC]`:
- hook treo quá hạn → bỏ hook, tool chạy (`hooks/runner.go:206`); quá hạn/ngắt (`:217`); thoát mã lạ ≠ 2/49 (`:244-253`);
- regex matcher lỗi → **bỏ hook** (`runner.go:57-63`), không chặn;
- `runner.Run` trả lỗi → "proceeding with tool call" (`hooked_tool.go:70-73`);
- sub-agent **không bắn hook** (`hooked_tool.go:31-34`); hook còn sửa được input (`:88-90`);
- cổng thật là `BlockFunc` ở lớp bash (`tools/bash.go:234-281`), nhưng là **denylist**: lệnh không liệt kê thì chạy. Ghi ngoài thư mục chỉ chặn cho tool khai Action ghi, bash không qua (`permission.go:205-213`).
Catalog 2.5 chỉ ghi `runner.go:210-218`: phủ nhánh timeout, thiếu 4 chỗ trên.

**c) MCP client của dew** `[ĐỌC]`: stdio nhận `os.Environ()` + env cấu hình (`mcp/init.go:1212`), nên khoá trong env của dew sang tiến trình lạ. `Instructions` của server ghép vào system prompt (`agent.go:311-317`, gắn ở `:1061`). Quyền kiểm ở **host** (`mcp-tools.go:113-133`, trừ `whitelistDockerTools` ở `:113`), không ở MCP. SDK ghim thử `server/discover` trước, lỗi mới lùi về `initialize` (`go-sdk client.go:320-321,372-373`; `shared.go:50-51` = 2026-07-28), khớp R1: dew không "dạy handshake cũ".

**d) Jev `routeStep.ts`**: model chỉ **chọn trong danh sách cạnh** đã lọc bằng luật cứng (`:41-44`), kiểm lại thành viên sau khi phân loại (`:130-133`), ngưỡng 0.85 (`:10,102-106`), cần duyệt là một trạng thái (`:144-156`), trần 20 bước (`:37`). Đúng hướng "model xếp hạng thực đơn do host giữ", nhưng thực thi là **mock** (`:202`) nên không chứng minh gì về thực thi tất định.

## 4. Hỏng ở đâu, đo bằng gì
| # | vỡ / âm thầm | bằng chứng | phép bắt |
|---|---|---|---|
| 1 | Cửa sổ COMMIT: "conn closed" mang `SafeToRetry=true` dù COMMIT đã tới và đã ghi (ca c4); coi nhầm là FAILED thì caller gửi lại, đã có phiếu | `pgticket.go:16-23,363-369` | `TestU1RanhGioiCommit` (`pgticket_u1_test.go:269`): trigger giết backend / `pg_sleep` trong COMMIT trên PG thật. Phá: bỏ `&& !errors.Is(err, pgconn.ErrConnClosed)` (`:368`), mutant C6 của B3 (chưa chạy) |
| 2 | Test PG **SKIP** khi thiếu DSN → "xanh rỗng" | `pgticket_env_test.go:45,50` | script `kiem-skip-test` coi SKIP là ĐỎ; bản chạy có DSN hay không: chưa biết |
| 3 | Đua cùng khoá: có thể xanh nhờ lịch chạy mà không chạm chốt DB | `pgticket_dev_test.go:19-20` | `TestPGA02GuiDoiDongThoiF7` (`:54-79`): 6 goroutine, đòi đúng 1 phiếu, `reclassified == n-1` (23505 thật bắn), đếm bằng kết nối admin riêng |
| 4 | UNKNOWN cần caller gửi lại. Không thấy đường quét/đối soát ở 3 tệp đã đọc + grep `đối soát\|reconcil` = 0 trong `execution/`, `cmd/eais/` | `command.go:182`; `[SUY RA]` | phép phá: gửi, giết kết nối, **không** gửi lại; đếm phiếu bằng SQL |
| 5 | Audit REFUSED/REPLAYED best-effort (hỏng thì kết quả không đổi, chỉ ghi chú); EXECUTED thì nằm trong giao dịch | `pipeline.go:1138-1152`; `pgticket.go:288-290` | `TestPGTicketWriteAuditGiaoDichRieng` (tên test); âm thầm một phần: còn ghi chú ở vết + log. Mất cả vết → chỉ còn đếm `TraceSaveFailed` (`server.go:436`) |
| 6 | `Tool.Timeout` vắng = không hạn riêng ("chưa chọn, chưa đo") | `tools.go:33` | chưa đo |
| 7 | dew: args chỉ kiểm required; kiểu/enum/miền do từng tool tự kiểm | `fantasy agent.go:1236-1243` | gửi `{"x":"chuỗi"}` cho tool cần số, xem tool có tự chặn không (đề xuất, chưa chạy) |
| 8 | dew: hook `exit 1` / regex sai / treo → tool **vẫn chạy**, không báo người dùng | `runner.go:57-63,206,244-253` | phép phá đề xuất: hook chặn `rm` rồi cho nó `exit 1`; thấy `rm` chạy = fail-open (chưa chạy) |
| 9 | dew MCP: lỗi/hết hạn sau khi server đã làm → model thấy chữ lỗi, có thể gọi lại → trùng; không có UNKNOWN | `mcp-tools.go:135-138` `[SUY RA]` | server MCP thử có tác động, cắt kết nối sau khi xử lý, đếm lần ghi |
| 10 | dew: không trần bước; chữ ký lặp cần >5 lần trong 10 bước (mẫu A,B,A,B có thể lọt) | `loop_detection.go:12-13,19-39` | `[ĐO]` grep = 0; lọt A,B,A,B: `[SUY RA]` |

Cái vỡ trước trong thực tế: ở EAIS là **lỗi mạng quanh COMMIT và đua** (đã đo bằng PG thật); ở dew là **kiểm args nông + cổng fail-open**. Thứ cả hai đều thiếu: số lần UNKNOWN thực tế (chưa đo).

## 5. Vì sao vòng ngoài kế tiếp phải tồn tại
V2a chạy đúng một lần cái được đề xuất; nó **không biết đề xuất nên là gì**. C2 "hiểu lệnh" đang `skipped` (`pipeline.go:407`): chỗ chừa cho V2b (router/ý định, tri thức). Nó cũng không biết chuỗi nhiều lệnh có đạt mục tiêu và vẫn đúng khi model, dữ liệu, prompt đổi: việc của V3 (vòng agent, eval, vết, đột biến). "Quyền đóng, đúng một lần" chỉ đáng tin khi có phép phá làm test **đỏ** (mutant C1–C10 trong B3), không phải khi báo cáo nói đã làm.

## 6. Mindset gắn với vòng
- **QIT** 🎙 `quan-it/docs/01:32`: AI còn "lây hoay để đi ra một cái chuẩn" (chuẩn MCP chưa định hình). 🎙 `03:109`: MCP để AI "gọi tới các API và nó gọi tới các cái tool của nó". 📝 `04:81`: "AI không bao giờ tự nói 'đã đặt'"; 📝 `04:83`: "Timeout không có nghĩa là chưa ghi" (cả sơ đồ `04:71-77` là 📝 qua tóm tắt chatbot, không phải lời QIT). 📝 `05:47`: ví dụ "MCP 1.0 gọi function, 2.0 gọi class, đổi là sập", bản tóm tắt ghi là không đúng đặc tả. 💡 `05:55`: "nghiệp vụ không gọi thẳng MCP" (mình rút ra). 💡 `06:45`: "Timeout ≠ giao dịch thất bại" (`06:3` ghi cả tệp là 💡, không phải lời QIT).
- **LT** 🎙 `lauren-tan/docs/03:83`: rules/skills "your agents can still forget" (lớp mềm). 🎙 `02:18`: "when you don't have a verification skill, YOU are the verifier".
- **TD** 💬 `lauren-tan/docs/07:25-34`: ba góp ý (kể đủ 1→2→3, nghe người nói, khép câu). Không có ý nào về tool/MCP/hook: **không gán** mục này cho TD.
- **EAIS** (`CLAUDE.md:855`): "Capability mặc định ĐÓNG nếu chưa có evidence". MCP chỉ mở khi có consumer thật (`:871-872`); cổng chưa từng từ chối phải có test âm (`:880`). `docs/ROADMAP.md:528`: "Tool ≠ hành động có kiểm soát; MCP ≠ an toàn; skill ≠ quyền".

## 7. Năm câu suy luận ngược
1. **Model hoàn hảo thì V2a còn cần không?** Còn. Lỗi mạng quanh COMMIT, đua cùng khoá, quyền của caller không phụ thuộc model (`pgticket.go:16-23`, `0004:65`). Model đúng chỉ bỏ lỗi V0, không bỏ lỗi hạ tầng.
2. **Bỏ đọc lại C7 thì gì vỡ?** "DONE" chỉ còn là lời khai của INSERT. C7 so với bản chụp ý định **trước** ghi, không với RETURNING (`pipeline.go:975-976`), nên bắt được trigger/ràng buộc làm lệch dữ liệu.
3. **Nếu model sinh command_id mới mỗi lần thử lại?** Mất khoá chống trùng của sổ lệnh (cột ghi "UUID do bên gọi sinh, mỗi ý định một lần", `0004:61`). Lệnh này vẫn còn chỉ mục OPEN (`0004:55-56`, trả `DUPLICATE_OPEN_TICKET`); tool không có khoá nghiệp vụ tự nhiên thì không. `[SUY RA]`
4. **Hook nên fail-closed?** Cổng quyết định ghi: closed. EAIS C4 closed (`pipeline.go:577-580`), audit REFUSED best-effort (`:1138`): chọn theo hậu quả. dew mặc định open (`runner.go:217`) vì hook là tiện ích người dùng tự viết (`runner.go:160-161`); bù bằng `BlockFunc` ở lớp bash. Hook chết làm hệ đứng thì phải tính đủ cái giá availability.
5. **MCP có làm lệnh phiếu an toàn hơn không?** Không. Quyền vẫn ở C4, tenant vẫn từ token; MCP chỉ thêm khám phá, và thêm bề mặt chữ-ngoài (Instructions) và env (`agent.go:311-317`, `init.go:1212`). Nếu mở, adapter MCP phải gọi vào C0–C7 (💡 `05:57-59`); cổng §19 mở khi có consumer thật.

## 8. Chưa kiểm / không chắc
- Không chạy mã/test: mọi "test nào bắt" là tên test; mutant C1–C10 của B3 tôi chỉ đối chiếu `tệp:dòng` (khớp 8/8 dòng đã mở), chưa chạy lại.
- Chưa mở lại spec MCP; "không còn `initialize`" dựa R1:77 và đọc SDK ghim (có `server/discover`, lùi về `initialize` khi cần).
- §19 **không có chữ "tool calling"**: chỉ gate Agent (`CLAUDE.md:868-869`) và MCP (`:871-872`). "EAIS không có LLM tool calling" là suy ra từ gate Agent + intent chỉ cài 7 route (`intent.go:266-267`; test âm `intent/route_chua_cai_test.go:10-20` từ chối TOOL/WORKFLOW/AGENT lúc nạp). `RouteTool` chỉ là nhãn vết (`commands/trace.go:34`). `[ĐO]` `git ls-tree -d f24c0e9 execution/` = `commands`, `reports` (không có `mcp`, `agents`); grep `mcp` trong `*.go` chỉ khớp giả `NumCPU`.
- Chưa biết bản đang chạy có `EAIS_PG_DSN` (test PG có chạy hay SKIP); `Tool.Timeout` thực tế chưa đo.
- Chưa kiểm: env thực sự lộ gì qua MCP stdio; hook fail-open bằng chạy; cách fantasy chặn đua khi tool `Parallel` (`agent.go:1771-1774`); cú pháp deny theo đường dẫn của harness CLI.
- "Không có reconciler cho UNKNOWN": chỉ quét 3 tệp + grep trong `execution/`, `cmd/eais/`; chưa quét `scripts/`, `deploy/`.
- Ý "N×M → N+M" và "model sinh command_id" là `[SUY RA]`, không có nguồn trực tiếp.
