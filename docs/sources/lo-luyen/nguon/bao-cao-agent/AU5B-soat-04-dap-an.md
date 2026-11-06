# Vòng 1

KET-LUAN: KHONG-DAT
Độ phủ: trích dẫn `tệp:dòng`: kiểm 85/85 (80 khớp, 5 lệch, cả 5 đều NHỎ), cộng 7/7 tham chiếu chỉ có đường dẫn. Khẳng định về subllm: 9/9 (8 đúng, 1 vượt nguồn). Câu mindset có nhãn: 21/21 (18 đúng, 3 lỗi nhãn). Bảng phủ §4: 7/7 hàng. Bài trong phiếu: 20/20 có mục đáp án, thêm L8; Buổi 0 không có mục nào. Nhật ký §5: 25/25 dòng (23 thấy đã sửa trong phiếu, 2 sửa chưa trọn).

Tệp được soát: /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-DAP-AN-LAB.md (gọi tắt DA), đối chiếu với phiếu …/04-ROADMAP-LAB.md (gọi tắt RL).

## Bảng lỗi

| id | tệp:dòng | mức | vấn đề | bằng chứng (lệnh + kết quả rút gọn) | đề xuất sửa |
|---|---|---|---|---|---|
| B1 | DA:52 (đọc cùng DA:55) | CHẶN | Công thức "Trần thời gian thật = trần mỗi lần × số lần thử lại" sai. Số lần gửi là 1 + số lần thử lại, và còn thời gian chờ giữa các lần. Ghép với DA:55 (60 s, 2 lần thử lại), người học tính ra 120 s; mã EAIS thật cho khoảng 183 s. Đây đúng là thứ L0.1 phá 4 đòi đo. | `git show HEAD:intelligence/models/caller.go \| sed -n '22,24p;51,60p'` → "MaxRetries: số lần THỬ LẠI…; 0 = không thử lại"; vòng lặp `for attempt := 1; ; attempt++ {… if !retry \|\| attempt > c.MaxRetries {return err}` ⇒ MaxRetries=2 thì gửi 3 lần. `git grep -A6 "^func backoffFor" HEAD` (messages.go:235-241) → chờ 1 s rồi 2 s. Tổng 3×60+1+2 ≈ 183 s. | "Trần thời gian thật ≈ trần mỗi lần × (1 + số lần thử lại) + tổng thời gian chờ giữa các lần, trừ khi có trần tổng. Ví dụ EAIS mặc định: 3 × 60 s + 1 s + 2 s ≈ 183 s (`caller.go:49,59`; `messages.go:235-241`)." |
| B2 | DA:39 | CHẶN | "Vai `tool`: trả 400" bỏ mất phạm vi. Chỉ kiểu codex và claude trả 400; kiểu gemini chuyển nguyên `messages` lên upstream. Kiểu B của phiếu (dùng cho phá max_tokens, vì kiểu C là claude đang 429) chính là kiểu không chặn. | `sed -n '57,60p' subllm/docs/tich-hop-ung-dung.md` → "Vai nhận được (kiểu codex, claude)… Vai khác (tool…) → 400. Kiểu gemini chuyển nguyên messages lên upstream". `internal/provider/codex/codex.go:112` có `default: err = …role %q không dùng được`. `gemini/gemini.go:61-68` chỉ kiểm part rồi gửi `"messages": req.Messages`. | "Vai `tool`: kiểu A (codex) và kiểu C (claude) trả 400 ngay ở subllm; kiểu B (gemini) chuyển nguyên lên upstream, kết quả tuỳ upstream (CHƯA ĐO)." |
| B3 | RL:234,238 (DA:289 ghi là đã sửa) | CHẶN | Phá 4 của L2.1 nằm dưới tiêu đề "chạy trên model giả", nhưng 400 là do subllm trả. Danh sách kịch bản của model giả ở L0.1 không có 400 hay kiểm vai. Dựng đúng như phiếu viết thì phép phá này không đỏ được. Nếu chạy model thật bằng kiểu B thì cũng không chắc ra 400 (xem B2). | `sed -n '124p;234p;238p' 04-ROADMAP-LAB.md` → model giả: "chậm, 429, 502, 200 rỗng, JSON hỏng, finish_reason=length, hoặc một câu cố định"; ":234 Phá (chạy trên model giả)"; ":238 …vai tool → nhận 400". | RL:238: "Gửi kết quả bằng vai `tool` tới subllm thật **kiểu A**, hoặc tới model giả có thêm kịch bản 'vai lạ → 400' → nhận 400; code phải báo lỗi rõ." Thêm "400 khi vai lạ" vào danh sách kịch bản ở RL:124. |
| B4 | DA:201 | CHẶN | `QIT 🎬 "What is good?"` trích ý 🎬 theo đúng khuôn lời QIT, có ngoặc kép. Đây là lớp lỗi 3. Bảng nhãn của nguồn cấm nói "QuânIT nói…" với ý 🎬. « What is good? » là chữ trên slide, do bản ghi Gemini chép lại. | `git show 19b49fe:quan-it/docs/00-nguon-va-cach-doc.md \| sed -n '34,39p'` → "🎬 … Không. Viết 'buổi P1 / P2 trình bày…' hoặc 'theo bản ghi, ông cho rằng…'". `…/14-tuong-lai-engineer-thoi-ai.md:4` "Cả tệp là 🎬… không phải trích nguyên văn"; :26 và :127 ghi « What is good? ». | "Mindset: theo bản ghi (🎬) của video 28/10, slide của QuânIT nêu câu hỏi « What is good? »: tốt là 'phù hợp nhất' với ngữ cảnh và chi phí (`qit/14:26,127-132`)." |
| N1 | DA:55 | NHỎ | "thử lại tối đa 2 lần" sai: 2 chỉ là giá trị mặc định, cấu hình được tới 10. | `embed.go:51` `MaxRetries: num("MAX_RETRIES", 2)`; `messages.go:230` `MaxRetriesLimit = 10`; `embed.go:65` kiểm khoảng [0,10]. | "mặc định thử lại 2 lần (`embed.go:51`), cấu hình được tới 10 (`messages.go:230`)" |
| N2 | DA:75 | NHỎ | Câu "Thiếu người ký (câu 1 và câu 8)" sai ở hai chỗ. Câu 1 hỏi về giá trị thật, không phải người ký. Nguồn và phiếu dùng "hoặc", không dùng "và". | `qit/08:9,16,19` → "Câu 1 hoặc câu 8 còn ✗… chưa ai chứng minh giá trị, chưa ai ký cam kết"; RL:185 "Câu 1 hoặc câu 8". | "Câu 1 (giá trị thật) hoặc câu 8 (ai cam kết độ chính xác) còn ✗ thì mọi PASS chỉ đúng trên dữ liệu giả lập (💡 `qit/08:19`)." |
| N3 | DA:80 | NHỎ | Khung "cổng 9 câu" do người ghi rút từ video A; chỉ câu 1–8 có lời gốc 🎙. Dòng này đứng ngay sau hai câu "QIT 🎙", nên đọc dễ hiểu cả khung là của QIT. | `qit/08:5` "Cổng do mình rút từ video A. Câu 1–8 có lời gốc 🎙. Câu 9 là 💡". | "cổng 9 câu: khung do người ghi rút từ video A (`qit/08:5`); câu 1–8 có lời gốc 🎙, câu 9 là 💡." |
| N4 | DA:142 | NHỎ | "Câu này căng với QIT…" là suy diễn của người viết nhưng không có nhãn. QIT nói về hãng overfit benchmark; LT nói leo đồi trên eval của chính mình. | `qit/02:59-60`; `lt/06:23-25`. | "💡 Người ghi thấy câu này căng với QIT 🎙 'cố tình nó overfit' (`qit/02:60`, nói về benchmark của hãng): leo đồi trên một bộ eval dễ thành overfit vào chính bộ đó." |
| N5 | DA:152 | NHỎ | `vet.go:52` chỉ là dòng khai báo `SaveDecision`. Luật "không ghi đè" nằm ở đầu tệp. | `git show HEAD:platform/pgstore/vet.go \| sed -n '8,12p;88p'` → :11 "khác nội dung: lỗi FaultData, KHÔNG ghi đè"; :88 `ON CONFLICT … DO NOTHING`. | "(`platform/pgstore/vet.go:8-12`, `:88`)" |
| N6 | DA:160 | NHỎ | Khoảng `CLAUDE.md:868-875` gồm cả Agent và Queue/Cache; phần MCP chỉ ở :871-872. | `git show HEAD:CLAUDE.md \| sed -n '868,875p'` | "(`CLAUDE.md:855,871-872`)" |
| N7 | DA:176-180 | NHỎ | (a) Định nghĩa cổng "giảm ≥ 30 % lỗi" nằm ở :656, ngoài khoảng 648-655. (b) ROADMAP-RAG không gọi model là "Jev": bảng ghi B2 "model ở câu kẹt" và B3 "model mọi câu", cả hai 24, và :620 gọi là "model quyết định có kiểu". (c) "thiếu đúng 1 câu" là phép tính của người viết nhưng lại mang nhãn `[số của repo]`. Phép tính thì đúng. | `git show HEAD:docs/ROADMAP-RAG.md \| sed -n '648,656p'` → :650-651 B2/B3 = 24; :656 "KHÔNG ĐẠT — B2 bớt 1/7 lỗi". B1 sai 7 ⇒ cần sai ≤ 4,9 ⇒ cần 26/30. | "(`docs/ROADMAP-RAG.md:648-656`) … model quyết định có kiểu (B2/B3; `qit/07:80` gọi là Jev): 24/30 … B4: 25/30, thiếu 1 câu để qua cổng `[SUY RA: B1 sai 7, giảm 30 % ⇒ cần 26/30]`." |
| N8 | DA:250 | NHỎ | Đường dẫn thiếu `bases/`, vì gốc repo là `omnihub/`. Nội dung ở cả hai dòng được trích đều đúng. | `git -C omnihub/bases rev-parse --show-toplevel` → `/…/omnihub`. :92 "Không gọi mạng giữa giao dịch"; :171 "không được giữ giao dịch DB trong lúc gọi AI". | "OmniHub `bases/skills/postgres-sql-thuan/SKILL.md:92`; `bases/skills/chaos-thu-hong-co-chu-dich/SKILL.md:171`" |
| N9 | DA:119 | NHỎ | Lò ghim pgx v5.5.5 (RL:244). Bản này chưa có `pgconn.ErrConnClosed`, trong khi cách EAIS chặn "conn closed" (`pgticket.go:368`) dựa đúng vào sentinel đó. Người học chép theo sẽ không biên dịch được. | `grep ErrConnClosed …/pgx/v5@v5.5.5/pgconn/*.go` → 0 dòng. Mở tệp: `errors.go:80-86` là connLockError với SafeToRetry()=true; `pgconn.go:701` có `status: "conn closed"`. Bản v5.11.0 mới có `ErrConnClosed` (`errors.go:99`). | Thêm câu: "pgx v5.5.5 (bản lò ghim) chưa có `pgconn.ErrConnClosed`: 'conn closed' là `connLockError` có SafeToRetry() = true (`pgconn/errors.go:80-86`, `pgconn.go:701`). Phải tự nhận diện lỗi này, hoặc coi mọi lỗi sau khi đã gửi COMMIT là UNKNOWN." |
| N10 | DA:41 | NHỎ | "dù gọi thẳng API" vượt lời R1. R1 chỉ nói "khi phục vụ thật". | `R1:50` "temperature 0 vẫn KHÔNG tất định khi phục vụ thật; gốc là thiếu batch invariance"; `R1:172`. | "nguồn ngoài (R1 #1.5): khi phục vụ model thật, temperature 0 vẫn không tất định, 80 bản khác nhau trong 1.000 lần, do kernel đổi theo cỡ batch `[số của nguồn ngoài, chưa chạy lại]`." |
| N11 | DA:241 | NHỎ | "để không ai sửa được bài thi" nói quá: băm chỉ phát hiện được việc sửa, không ngăn được. | RL:450 "băm lệch → `kiem` ra 2". | "Băm `cases/` và `runs/` trước khi chạy: ai sửa thì băm lệch, `kiem` ra 2." |
| N12 | DA:50 | NHỎ | "Cùng một câu hỏi ra nhiều đáp án khác nhau" được viết như sự thật đã biết, trong khi chưa đo. Câu hỏi chỉ có một đáp án đúng thì có thể chỉ ra 1 đáp án (AU2 #15). | `AU2:44`. | "Cùng một câu hỏi **có thể** ra nhiều đáp án khác nhau; bao nhiêu thì lấy từ `runs/` (CHƯA ĐO)." |
| N13 | DA:198 | NHỎ | "mù một nửa về tiền": chữ "một nửa" không có phép đo nào đỡ. Phần mã thì đúng: usage của lớp viết lại và của S8 dồn chung vào một bộ đếm, ghi dưới một tên model. | `app.go:649-658` (meteredRewriter cộng vào cùng `usageAcc`); `server.go:319`. | "Đây là chỗ EAIS mù tiền **theo vai**: usage của viết lại và của sinh câu ghi chung dưới một tên model." |
| N14 | DA:263 | NHỎ | Hàng "Slide: …" không có nhãn nguồn. Nguồn ghi đây là ảnh slide do ChatGPT tả lại (📝), và chưa chắc slide thuộc video A. | `qit/03:21-25`. | "📝 Slide 'Satellite systems' (ChatGPT tả lại, `qit/03:21-38`): …" |
| N15 | DA §3 (toàn mục) | NHỎ | Đáp án không phủ hết những gì phiếu đòi: (a) Buổi 0 có 3 phép phá cổng nhưng không có mục đáp án; DA:286 chỉ ghi tên lỗi. (b) Đoán (a) của L0.1 (số token câu Việt so với câu Anh) không có dòng nào. (c) Các phép phá chưa có kết luận: L0.2 phá 2, 3, 7, 9; L2.2 phá 3, 5; L3.2 phá 3–5 (EAIS có sẵn `GET /v1/trace/{id}` ở `server.go:84`); L4.2 phá 1. | RL:80-82, 95, 151-158, 254-256, 304-306, 331. | Thêm mục "### Buổi 0" (phá 2: luật deny `Edit` không chặn tiến trình con tự ghi tệp, theo AU2 #4; phá 3: hook fail-open; ghi "CHƯA ĐO, lấy kết quả từ sổ"). Thêm mỗi phép phá còn thiếu một dòng. |
| N16 | RL:247 so với RL:250 (DA:279 ghi là đã sửa) | NHỎ | Phiếu vẫn còn sót lộ đáp án. Phần Tự gõ của L2.2 đã ghi sẵn "mạng đứt sau khi gửi COMMIT… báo UNKNOWN", tức là trả lời luôn nửa sau của Đoán "giết kết nối đúng lúc đó thì host báo gì". AU2 #1 từng nêu đúng cặp này. | `sed -n '247p;250p' 04-ROADMAP-LAB.md`; `AU2:20`. | Đổi Đoán ở RL:250 thành: "…giết kết nối đúng lúc COMMIT thì **pgx** trả lỗi gì, và `SafeToRetry()` của lỗi đó ra gì." |
| N17 | DA:6 | NHỎ | Câu "Mọi `tệp:dòng` ở đây đã được kiểm" không còn đúng, vì N5–N8 còn 5 chỗ lệch. | Như N5–N8. | "Các `tệp:dòng` đã soát ở O3, O5, AU2; bản soát B ngày 06/11 còn sửa 5 chỗ." |

## Đã kiểm, không lỗi

- **80 trích dẫn khớp dòng ở HEAD f24c0e9 hoặc ở nguồn ghi rõ:**
  - L0.1: chat.go:110, :27,39; caller.go:49; embed.go:51 (dòng đúng, chữ sai, xem N1); app.go:579; server.go:62; w-prov app.go:611 = 600 s, server.go:65 = 660 s.
  - L0.2: g7.go:239-242, :247-251 (AND của 7 luật); g7run/main.go:71; mutate.sh:16-18.
  - L1: numeric.go:24, :128-151; ask.go:510-522, :754-782; hoi_thoai.go:106.
  - L2.1: pipeline.go:407; fantasy@v0.45.1 agent.go:1720-1723, :1198-1245.
  - L2.2: pipeline.go:607-641, :821-854, :910-964; pgticket.go:363-369; pgstore.go:55-61; tenanttx.go:22.
  - L2.3: server.go:72; server_test.go:238-240; app.go:596-610.
  - L3.1: fantasy agent.go:943, :1077-1079; dew loop.go:72-76; ask.go:318-321.
  - L3.2: server.go:259, :419-424; main.go:259.
  - L4.1: CLAUDE.md:855; dew mcp/init.go:1212; dew agent.go:291-320.
  - L5: intent.go:410; du_phong_s4.go:15-48; routeStep.ts:102-106 (repo typesafe-playground c408564, tệp sạch); decide.go:19-20; server.go:319; app.go:136-171; unit_test.go:209, :206-208.
  - L6.1: rag.go:755, :699-720, :1083-1091, :818-820; semantic.go:52, :206-212; app.go:452-527; phien_ban_test.go:122; baseline.go:69, :32.
  - L6.2: knowledge.go:306-327; ask.go:841; cong_tiem_lenh_test.go:104; answer 0003_model_pricing.sql:10-14 (~23.090 token).
  - L7.1: g7.go:284, :315.
  - Trích dẫn mindset có số dòng: qit/02:10, :27, :29, :60; qit/03:8; qit/04:22, :81 (mục 📝 video B); qit/01:32; qit/07:85-90; lt/01:28, :75; lt/02:18; lt/04:22 (📄); lt/06:11, :19, :24; lt/07:14 (💡), :25-36 (💬).
- **7 tham chiếu chỉ có đường dẫn đều có thật:** qit/08, qit/14, execution/commands/pipeline.go, ADR-0006 (docs/adr/0006-bo-giu-lai-doc-lap.md), data/normalization, data/entityresolution, data/sourceoftruth.
- **8 khẳng định subllm đúng:** chỉ đọc đúng 6 field (`internal/provider/types.go:106-116`, struct không có temperature); temperature và top_p trả 200 nhưng không có tác dụng, nên Đoán (d) không thử được; max_tokens kiểu A bỏ qua, kiểu B có chuyển (gemini.go:72-74); tools bị bỏ qua; không có embedding, rerank, n>1, logprobs, response_format; usage chỉ có ở non-stream (server/types.go:47; stream chỉ ghi log ở server.go:235); con số 80/1.000 khớp với lời khai ở R1:50,172.
- **Các khẳng định khác đều khớp:**
  - EAIS không có MCP: go.mod không có, `git grep` các tệp .go ra 0, và §19 xác nhận.
  - Đột biến không chạy trong CI: đã đọc các bước `run:` của .github/workflows/ci.yml.
  - `Decide` không có nơi gọi ngoài test: chỉ thấy trong decide_test.go và evals/rag/quyet_dinh_test.go.
  - dew không có trần bước: đọc khối StopWhen ở agent.go:1458-1500, chỉ có điều kiện theo cửa sổ ngữ cảnh.
  - fantasy không có trần bước mặc định: vòng :943 chỉ dừng khi có StopWhen hoặc ShouldContinue.
  - Khi MinScore > 0 thì luật "chủ đề" bị bỏ qua (semantic.go:46-47).
  - O2, O3, O4, O5 đều ghi KET-LUAN: KHONG-DAT ở dòng 1.
  - pgx v5.5.5 và lib/pq v1.10.9 có trong cache module.
  - TypedClaims có ở w-prov (reliability/validation/y_co_kieu.go).
- **Bảng phủ §4:** cả 7 hàng đều trỏ tới bài hoặc buổi có thật trong phiếu; không gán "5 năng lực" hay "7 chủ đề" cho QIT, LT hay TD. 20 bài của phiếu đều có mục đáp án, và không có mục đáp án nào cho bài không có trong phiếu.
- **Nhật ký §5:** 23/25 dòng thấy đã sửa đúng chỗ trong phiếu, gồm L6.1 phá 3 (đỏ thật nhờ so điểm), L0.2 người giải (b), L5.2 điểm = đa số/5, hai mục `sla.md` và L1.1 phá 3/4, Buổi 0 phá 1–3, ghim pgx, model giả, `.env` đơn giá, L0.1 phá 4, L2.3, L3.1, L3.2, L4.1, L6.1, L6.2, L7.1, L7.2/L7.3 phá mới, L1.3 chấm theo tiêu chí. Hai dòng sửa chưa trọn là B3 và N16.

## Không kiểm được

- MCP spec 2026-07-28 "không trạng thái" (DA:162): bị cấm gọi mạng. Chỉ thấy lời khai cùng ý ở R1:62-77,171 và AU2:14,36.
- Nguồn gốc con số 80/1.000 (Thinking Machines) và "lost in the middle" tuỳ model: chỉ đối chiếu được với R1, chưa mở bài gốc.
- Hành vi chạy thật của subllm (400, temperature, usage): chỉ đọc tài liệu và mã, không gọi subllm.
- Trích dẫn dew và omnihub không ghim commit. Tôi kiểm trên cây hiện tại: dew 1cc4a08d (tệp được trích không có thay đổi chưa commit), omnihub 9177c8d.
- Luật "chỉ /v1/ask có 'không vết không giao'": mới kiểm /v1/commands, chưa đọc nhánh /v1/ingest.
- Không chạy build hay test nào, nên chưa xác nhận các test được trích có xanh.

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-DAP-AN-LAB.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-ROADMAP-LAB.md
- /home/luannt/application/opensource/subllm/docs/tich-hop-ung-dung.md
- /home/luannt/application/opensource/enterprise-ai-control-layer/intelligence/models/caller.go (đọc ở HEAD)
- /home/luannt/application/opensource/learning-with/quan-it/docs/00-nguon-va-cach-doc.md (đọc ở 19b49fe)

---

# Vòng 2

KET-LUAN: KHONG-DAT
Độ phủ: trích dẫn `tệp:dòng` hiện có 100/100. Trong đó 20 cái mới hoặc đã sửa được kiểm lại từng dòng ở nguồn, cả 20 khớp (1 cái chưa chỉ tới dòng chứa đúng chữ, xem R2-N4). 80 cái còn lại giữ nguyên chữ so với vòng 1, nên kết quả khớp của vòng 1 vẫn đúng. Có thêm 5 tham chiếu mới chỉ có đường dẫn, cả 5 đều có thật. Kiểm 19/19 mục người làm báo đã sửa (B1, B2, B4, N1–N15, N17): 19 đúng ý, riêng N9 thiếu một dòng dẫn. Kiểm 11/11 câu đáp án mới thêm: 1 chặn (nghi), 5 nhỏ. B3 và N16 nằm trong phiếu nên không kiểm vòng này, theo chỉ đạo.

Tệp soát: /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-DAP-AN-LAB.md (316 dòng, sửa lúc 10:54), gọi tắt DA.

## Lỗi chặn

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| R2-B1 | DA:52 | CHẶN (nghi) | Phần mindset mới của Buổi 0 viết: "💡 ràng buộc phải nhắc trong review thì đẩy xuống cổng máy, **và cổng phải đã từng đỏ** (LUONG-MINDSET luật thứ 4, Lauren `lt/03` §5)". Vế "cổng phải đã từng đỏ" không có trong hai nguồn được dẫn; đó là luật EAIS của chủ dự án (CLAUDE.md §1, §19). Dấu ngoặc ghi tên Lauren nên vế này thành ra gán cho LT, đúng lớp lỗi 3. Ngược lại, vế đầu là lời 🎙 của Lauren nhưng lại bị gắn nhãn 💡. | `git show 19b49fe:LUONG-MINDSET.md \| sed -n '36p'` → luật 4: "đẩy xuống test / lint / CI", không có chữ "từng đỏ". `lt/03:92-104` (§5) có 🎙 "every time you have to do that… code smell" và ba bậc 💡, cũng không có "từng đỏ". `grep -n -i "đỏ"` trên lt/03 chỉ ra các câu "CI báo đỏ" (:72, :88, :100, :109). | "Mindset: Lauren 🎙: ràng buộc phải nhờ người nhắc trong review là code smell, cần đẩy xuống test / lint / CI (`lt/03` §5; LUONG-MINDSET luật thứ 4). 💡 Thêm của lò, theo luật EAIS (CLAUDE.md §1): cổng máy đó phải đã từng đỏ mới tính." |

## Lỗi nhỏ

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất sửa |
|---|---|---|---|---|---|
| R2-N1 | DA:58 | NHỎ | "câu tiếng Việt thường tốn nhiều token hơn câu tiếng Anh" là một phép so sánh không có nguồn. CHƯA ĐO chỉ phủ phần hệ số, không phủ chiều so sánh. | Tìm "tiếng Việt / token / Vietnamese" trong R1, D0, 00, 03 không ra câu nào; R1:18-19 chỉ nói BPE và "số token ≠ số chữ". | "Đoán (a): chênh lệch token giữa câu Việt và câu Anh cùng ý tuỳ tokenizer của model; đo bằng `usage.prompt_tokens` của hai lượt non-stream (CHƯA ĐO)." |
| R2-N2 | DA:60 | NHỎ | Con số "≈ 183 s" là số tính từ mã, chưa đo, nhưng không có nhãn. Câu cũng bỏ trường hợp Retry-After làm chờ lâu hơn. | `caller.go:25-26` "hoặc lâu hơn nếu nhà cung cấp bảo (Retry-After…)". | Thêm sau con số: "`[SUY RA: tính từ mã, CHƯA ĐO; Retry-After có thể làm chờ lâu hơn, caller.go:25-26]`". |
| R2-N3 | DA:73 | NHỎ | Phá 2 ghi kỳ vọng "không chấm" nhưng không nêu mã thoát. Phiếu đòi "9 phép phá ra đúng mã thoát" (RL:160) và ghi phá 2 là "đỏ" (RL:151). | `sed -n '151p;160p' 04-ROADMAP-LAB.md` | "phá 2, băm bộ ca lệch với băm đã ghi ⇒ không chấm, ra 2." |
| R2-N4 | DA:129 | NHỎ | Câu "'conn closed' là `connLockError`" dẫn `pgconn/errors.go:80-86`, nhưng đoạn đó chỉ có kiểu lỗi và SafeToRetry. Chuỗi "conn closed" nằm ở tệp khác. | Trong pgx v5.5.5: `sed -n '80,86p' pgconn/errors.go` → `type connLockError`, `SafeToRetry() … return true`; `sed -n '700,701p' pgconn/pgconn.go` → `case connStatusClosed: return &connLockError{status: "conn closed"}`. | "(`pgx@v5.5.5/pgconn/errors.go:80-86`, `pgconn.go:700-701`)" |
| R2-N5 | DA:130 | NHỎ | Phá 3 và phá 5 của L2.2 nằm dưới mục "EAIS:" nhưng nói về lò, và không có nhãn "(kỳ vọng)" như L0.2, L3.2, L4.2. Câu "chủ bảng bỏ qua RLS khi không có FORCE" không dẫn nguồn, dù EAIS có sẵn ví dụ. | `git grep -n "FORCE ROW LEVEL SECURITY" HEAD -- db/migrations` → `0004_phieu_chenh_lech.sql:105` (cùng ở 0001:70, 0003:79). | "Phá còn lại (kỳ vọng): phá 3, …bị bắt nhờ đọc lại sau COMMIT (EAIS C7: `pipeline.go:935-946`); phá 5, không có FORCE thì vai chủ bảng bỏ qua RLS ⇒ ca cách ly đỏ (EAIS bật FORCE: `db/migrations/0004_phieu_chenh_lech.sql:105`)." |
| R2-N6 | DA:272, DA:288 | NHỎ | Hai dòng đã cũ. DA:272 vẫn ghi "Chưa có vòng soát nào sau khi bổ sung", trong khi AU5B vòng 1 đã soát bảng §4 (7/7 hàng trỏ đúng bài). §5 chỉ ghi AU1..AU4, còn DA:6 đã nhắc AU5B. | `ls bao-cao-agent/ \| grep AU5` → `AU5B-soat-04-dap-an.md`. | DA:272: "Đã soát ở AU5B (06/11): 7/7 hàng trỏ đúng bài trong phiếu." DA:288: "…`AU1..AU4`; lượt sửa theo `AU5B` xem DA:6." |

Gợi ý, không tính là lỗi: DA:164 ghi "chưa đọc hàm `traceGet`". Hàm này đọc được rồi: `cmd/eais/server.go:551-566` trả 404 cả khi không có vết lẫn khi vết của principal khác mà người hỏi không có toàn quyền. Có thể thay bằng "EAIS trả 404 (`server.go:556-564`)".

## Đã kiểm, không lỗi

**19 mục báo đã sửa, kiểm trên tệp hiện tại:**
- B1 (DA:60): công thức × (1 + số lần thử lại) + thời gian chờ. Đối chiếu `caller.go:49` (60 s), `:59` (`attempt > c.MaxRetries`), `messages.go:235-241` (backoffFor), `caller.go:25` (Backoff × 2^(i−1), 0 = 1 s).
- B2 (DA:39): `tich-hop-ung-dung.md:58-60` nói đúng ý; khoảng dẫn 57-60, dòng 57 trống. Mã xác nhận: `codex.go:112` và `claude.go:137-138` có `default: … role %q không dùng được`; gemini gửi nguyên `messages`.
- B4 (DA:214): `qit/14:26` (« » = chữ trên slide theo chú giải ở :9), `:127-132`. Câu đã viết đúng khuôn 🎬 "theo bản ghi".
- N1 (DA:63): `messages.go:230` `MaxRetriesLimit = 10`.
- N2 (DA:84): `qit/08:19`, dùng đúng chữ "hoặc".
- N3 (DA:89): `qit/08:5`.
- N4 (DA:153): đã có nhãn 💡, kèm phạm vi "benchmark của hãng".
- N5 (DA:163): `vet.go:8-12`, `:88` `ON CONFLICT … DO NOTHING`.
- N6 (DA:172): `CLAUDE.md:871-872` (MCP).
- N7 (DA:189-193): `ROADMAP-RAG.md:648-656`; `qit/07:80` "Jev 24 · luật rồi Jev 25"; nhãn `[SUY RA]`, phép tính đúng (B1 sai 7 ⇒ cần 26/30).
- N8 (DA:263): đường dẫn `bases/skills/…`, nội dung :92 và :171 khớp.
- N9 (DA:129): đúng ý, chỉ thiếu dòng dẫn (R2-N4). EAIS go.mod dùng pgx v5.11.0; v5.5.5 không có `ErrConnClosed`.
- N10 (DA:41): khớp R1:50 "khi phục vụ thật".
- N11 (DA:254), N12 (DA:57), N13 (DA:211; `app.go:649-658`: meteredRewriter cộng vào cùng `usageAcc`), N14 (DA:276; `qit/03:21-38`, 📝 :25).
- N15: có mục Buổi 0, có Đoán (a), có các phép phá còn thiếu ở L0.2, L2.2, L3.2, L4.2. Nội dung khớp đề trong phiếu (RL:80-82, 151-158, 254-256, 302-306, 331). Lỗi phát sinh từ lượt sửa này: R2-B1, R2-N1, R2-N3, R2-N5.
- N17 (DA:6): `bao-cao-agent/AU5B-soat-04-dap-an.md` có thật; 5 chỗ lệch nêu ở vòng 1 đã sửa hết.

**Nguồn mới của Buổi 0:**
- dew `internal/hooks/runner.go:210-217`: quá hạn trả `DecisionNone`. `:244-253`: mã thoát khác 0, 2, 49 trả `DecisionNone`. dew HEAD vẫn là 1cc4a08d, tệp không có thay đổi chưa commit, khớp mốc mà `03` dẫn (`03:129`).
- `03` §2 V2a có ở `03:115,129`.
- LUONG-MINDSET luật thứ 4 có ở :36; `lt/03` §5 có ở :92.
- `lab/SO.md` có thật.
- Buổi 0, phá 1–3 đều ghi "kỳ vọng, CHƯA ĐO". Phá 2 có dẫn AU2 #4.

**Các câu kỳ vọng mới ở L3.2 (phá 3–5) và L4.2 (phá 1)** khớp với đề trong phiếu và có nhãn "(kỳ vọng)".

## Không kiểm được

- Cách Claude Code xử lý luật deny `Edit(/core/**)` với lệnh Bash, và chỗ dấu `/` neo vào (DA:49-50): không mở được tài liệu permissions (bị cấm gọi mạng). Câu trong DA dựa vào AU2 #4 (lời khai) và đã gắn CHƯA ĐO.
- Hook của Claude Code có fail-open thật hay không (DA:51): chỉ có đối chứng bằng mã dew, chưa chạy thử.
- Con số 183 s: chưa đo, chỉ tính từ mã.
- MCP spec 2026-07-28 (DA:174): vẫn chỉ có lời khai R1/AU2, như vòng 1.
- B3 và N16 (nằm trong phiếu): bỏ qua theo chỉ đạo. B3 còn liên quan tới DA:302 ("Vai `tool` → 400 … L2.1 phép phá 4").

### Critical Files for Implementation
- /home/luannt/application/opensource/enterprise-ai-control-layer/docs/sources/lo-luyen/04-DAP-AN-LAB.md
- /home/luannt/application/opensource/learning-with/LUONG-MINDSET.md (đọc ở 19b49fe)
- /home/luannt/application/opensource/learning-with/lauren-tan/docs/03-kien-truc-cho-agent-dune-va-5-lop-chan.md (đọc ở 19b49fe)
- /home/luannt/go/pkg/mod/github.com/jackc/pgx/v5@v5.5.5/pgconn/pgconn.go
- /home/luannt/application/opensource/enterprise-ai-control-layer/cmd/eais/server.go (đọc ở HEAD)

---

# Vòng 3

KET-LUAN: DAT
Độ phủ: tôi kiểm 8 mục sửa của vòng này (R2-B1, R2-N1 đến R2-N6, và gợi ý `traceGet`), cả 8 đều đúng ý. 5 dẫn nguồn mới đều khớp dòng: `pipeline.go:935-946`, `0004_phieu_chenh_lech.sql:105`, `pgconn.go:700-701`, `server.go:553-564`, `caller.go:25-26`. Phần không bị sửa trong tệp vẫn giữ nguyên nhãn mindset như vòng 2. Tệp được soát: …/lo-luyen/04-DAP-AN-LAB.md, 316 dòng, sửa lúc 11:00, gọi tắt DA.

Phạm vi kết luận: DAT chỉ áp cho 04-DAP-AN-LAB. Hai lỗi B3 và N16 nằm trong phiếu 04-ROADMAP-LAB, được bỏ qua theo chỉ đạo và vẫn còn mở. B3 còn kéo theo dòng nhật ký DA:302.

## Lỗi chặn
Không có.

## Lỗi nhỏ (không chặn)

| id | tệp:dòng | mức | vấn đề | bằng chứng | đề xuất |
|---|---|---|---|---|---|
| R3-N1 | DA:52 | NHỎ | Dòng viết "Lauren 🎙:" rồi theo sau là một câu diễn lại bằng tiếng Việt. Trong DA, 🎙 nghĩa là nguyên văn (DA:11), và ở mọi chỗ khác 🎙 đều đi kèm câu trích trong ngoặc kép. Ý diễn lại thì đúng; riêng chữ "test" là do LUONG-MINDSET thêm, câu gốc chỉ nói "hard rule / lint rule / CI failure". | Lệnh `git show 19b49fe:lauren-tan/docs/03-…md \| sed -n '96p'` cho ra: "…consider that as a code smell… how do I turn this into a hard rule? … a lint rule? … a CI failure? Or … categorically eliminate this problem entirely?" | Sửa thành: "Lauren 🎙 '…you should consider that as a code smell… How do I turn this into a lint rule? How do I turn this into a CI failure?' (`lt/03:96`; LUONG-MINDSET luật thứ 4 diễn lại thành 'đẩy xuống test / lint / CI'). 💡 …" |

## Đã kiểm, không lỗi

- **R2-B1 (DA:52):** đã tách hai vế. Vế đầu ghi nguồn Lauren `lt/03` §5 và LUONG-MINDSET luật 4; cả hai nguồn đều có ý này. Vế 💡 "cổng phải đã từng đỏ" nay dẫn về `CLAUDE.md` §1. Ở HEAD, `CLAUDE.md:46-48` ghi: "Nếu một gate mới chưa từng fail: cố tình tạo ít nhất một negative case". Nhãn của mục Buổi 0 vì vậy đã đúng, chỉ còn điểm câu chữ nêu ở R3-N1.
- **R2-N1 (DA:58):** bỏ câu so sánh không có nguồn, thay bằng "tuỳ tokenizer; đo bằng `usage.prompt_tokens`… (CHƯA ĐO)". Cách đo này khớp DA:40, vì usage chỉ có ở chế độ non-stream.
- **R2-N2 (DA:60):** đã gắn nhãn `[SUY RA: … CHƯA ĐO; Retry-After…, caller.go:25-26]`. `caller.go:25-26` đúng là dòng chú thích Backoff × 2^(i−1) và Retry-After / retryDelay.
- **R2-N3 (DA:73):** phá 2 nay ghi "ra 2".
- **R2-N4 (DA:129):** đã thêm `pgconn.go:700-701`. Hai dòng này ở pgx v5.5.5 là `case connStatusClosed: return &connLockError{status: "conn closed"}`.
- **R2-N5 (DA:130):** đã gắn nhãn "(kỳ vọng)". `pipeline.go:935-946` là đoạn verifyFresh / verifyReplay, gặp `ReasonVerifyMismatch` thì trả "không xác nhận". `0004_phieu_chenh_lech.sql:105` là `ALTER TABLE %I FORCE ROW LEVEL SECURITY`.
- **R2-N6:** DA:272 và DA:288 đã cập nhật để nhắc AU5B.
- **Gợi ý traceGet (DA:164):** `server.go:553-564` ở HEAD làm đúng như câu đáp án mô tả. Hàm đọc vết trong ngữ cảnh tenant của người hỏi; nếu vết thuộc principal khác mà người hỏi không có toàn quyền thì đổi lỗi thành `ErrNotFound`, rồi trả 404 "không có vết với mã này".
- **Lỗi mới:** tôi rà phần còn lại của tệp và không thấy lượt sửa này sinh lỗi mới. Các vùng không bị sửa vẫn giữ nhãn như đã soát ở vòng 2.

## Không kiểm được
- Trường hợp tenant B đọc vết của tenant A ra 404 thật: điều này dựa vào RLS của `s.st.Decision` trả `ErrNotFound`. Tôi chỉ đọc mã, không chạy.
- Các điểm đã ghi "Không kiểm được" ở vòng 2 vẫn giữ nguyên: ngữ nghĩa permissions và hook của Claude Code, con số 183 s chưa đo, và spec MCP 2026-07-28.
