# Vòng 1

KET-LUAN: KHONG-DAT

**Độ phủ**
- Trích dẫn EAIS ở f24c0e9: kiểm 31/31 tham chiếu `tệp:dòng` hoặc `§`. Có 29 tham chiếu mà dòng được trỏ tới đúng là nội dung đó. Hai tham chiếu trỏ đúng dòng nhưng câu đi kèm nói sai hoặc dễ hiểu lầm (R1, R4). Một tham chiếu chỉ khớp một phần (N2).
- Câu có nhãn 🎙/🎬/💬: kiểm 21/21 (🎙 13, 🎬 6, 💬 2 dòng).
  - Câu 🎙 và 💬 khớp ở learning-with @19b49fe.
  - Bốn câu 🎬 lấy từ qit/15, và mục 3 của 8.2, chỉ có ở HEAD `873e975`, không có ở 19b49fe.
  - Có một nhãn sai: N7.
- Đường dẫn learning-with không kèm dòng: kiểm 6/6, đều có thật.
- Yêu cầu gốc: đối chiếu 29 mục. Đạt 19, thiếu một phần 6, thiếu hẳn 4.

**Bảng lỗi**

| id | dòng | trục | mức | vấn đề | bằng chứng | đề xuất sửa cụ thể |
|---|---|---|---|---|---|---|
| R1 | 91–92 | 2 | CHẶN | Câu "mỗi lần gửi chờ tối đa 60 giây" và câu Tự hỏi "60 s × thử lại 2 lần" dẫn người đọc tới đáp án sai cho main. Câu này cũng trái với 00 §1.2. | Ở f24c0e9: `cmd/eais/app.go:579` `answerBudget = 10 * time.Second` là trần cho cả lời gọi, tính luôn thử lại; `server.go:62` đặt `askTimeout: 30 * time.Second`. `caller.go:49` chỉ áp khi `c.Client == nil`. 00:154-156 viết "Ở f24c0e9 (main) thì khác hẳn… đừng tin tên hằng số". | Viết lại: "client HTTP mặc định 60 s (`caller.go:49`), nhưng ở main lời gọi sinh câu bị cắt ở 10 s kể cả thử lại (`app.go:579`), cả lượt hỏi ≤ 30 s (`server.go:62`)". Câu Tự hỏi đổi thành "đâu là trần THẬT: 60 s, 10 s hay 30 s?". |
| R2 | 67–73 | 2 | CHẶN | Mục liệt kê 4 loại model, trong đó có loại quyết định (Jev), rồi ngay sau là "EAIS chỉ cho dựng đúng 4 vai". Người đọc sẽ hiểu Jev là một trong 4 vai của EAIS. Sự thật: 4 vai là REWRITE / ANSWER / EMBED / RERANK, còn vai quyết định bị cấm. | `cmd/eais/unit_test.go:204-208`: "Bốn hàm dựng đó… Vai khác (quyết định) vẫn bị cấm". 00:120-132 tách đúng điều này. | Ghi rõ: "4 vai EAIS = viết lại câu hỏi, viết câu trả lời (2 vai LLM), nhúng, xếp lại; vai quyết định (Jev) bị cổng cấm, `decide.go` không nối vào binary". |
| R3 | 323 (thêm 216) | 2 | CHẶN | "Model chỉ ở S8. Mười bước còn lại là phần mềm thường" là sai. Câu này còn mâu thuẫn với chính mục 6.1 (viết lại, nhúng, xếp lại). Câu Tự hỏi "bước nào cần AI" vì vậy có đáp án sai. | `core/pipeline/ask.go:144`: "S4 — ý định (lớp viết lại, nếu bật, chạy trong chặng này…)". Đường lai ở S6 nhúng câu hỏi và gọi Reranker (`intelligence/rag/semantic.go:29-43`, `hybrid` ở `:99`). Mặc định thì cả S8 cũng 0 lời gọi model (`Extractive`, `app.go:133`). | Viết: "Mặc định 0 lời gọi model. Khi pack và env cùng bật thì model có ở S4 (viết lại), S6 (nhúng, xếp lại) và S8 (viết câu)". Ở 4.1 thêm: "Classify và Route tất định; lớp viết lại trong chặng S4 thì không". |
| R4 | 150 | 2 | CHẶN | Câu "phân loại lỗi COMMIT dựa trên đo thật Postgres 17" lại trích tới `pipeline.go:607-641` (C4b sổ lệnh) và `:910-964` (C7 đọc lại). Hai đoạn này không chứa nội dung đó. | Nội dung đo PG17 nằm ở `execution/commands/pgticket.go:16-23` ("Bảng phân loại là kết quả ĐO của thí nghiệm U1 trên PostgreSQL 17…"). Phần phân loại COMMIT nằm ở C6 `pipeline.go:821-854`. `grep PG17` trong pipeline.go cho 0 kết quả. | Gắn đúng: C4b `:607-641` (chống trùng), C6 `:821-854` (UNKNOWN / FAILED), C7 `:910-964` (đọc lại), `pgticket.go:16-23` (bảng đo PG17). |
| R5 | 218–228, 238–249 | 1+2 | CHẶN | Câu trả lời cho "vì sao Jev ra đời" và "ứng dụng Jev" chưa đủ và có chỗ sai: (a) thiếu bối cảnh 🎙 vì sao QIT nhắc Jev; (b) không nói Jev tự nó KHÔNG tất định giữa các lần gọi; (c) "rẻ hơn" không có nguồn; (d) bỏ mất lưu ý về con số 23/30, mà 00 nói thiếu ý này là rút sai bài học; (e) thiếu tiêu chí khi nào nên dùng Jev và thiếu tín hiệu dương duy nhất đã đo. | (a) qit/03 và qit/07:31-33 🎙: "classifier 90%" so với "identic router 100%", rồi "thằng Jeff… đưa về một cái hệ nhất định… deterministic". (b) qit/07:21 "'tất định' → SAI nếu nói về model"; qit/07:50 dao động 0,43–0,53, lật 3/132 câu. (c) nguồn duy nhất là benchmark của hãng, bị qit/07:113 bác. (d) qit/07:89 và 00:474-476. (e) qit/07:118; ROADMAP-RAG 10.2b: chấm đoạn chặn 8→0 câu lọt. | Thêm 4 dòng: lời 🎙 của QIT; "Jev cũng lật giữa các lần gọi (qit/07:50)"; bỏ chữ "rẻ hơn" hoặc dẫn nguồn đo; lưu ý "B1 23/30 có lỗi, bản sửa khoảng 21/30, CHƯA ĐO". Thêm tiêu chí dùng theo qit/07:118 và kết quả chấm đoạn 8→0 (chỉ chạy bóng). |
| R6 | 352, 420 | 1 | CHẶN | Khung "4 mindset: coding-first → goal-first, problem-first, evidence-driven, AI-native" của chủ dự án không có trong tệp. Không có từ "evidence-driven", không có "AI-native", Bảng tra cũng không có dòng này. | `grep -c` "evidence-driven" = 0, "AI-native" = 0, "4 mindset" = 0. | Thêm mục 8.x "Bốn mindset (khung của anh)": mỗi mindset ánh xạ sang mục, ví dụ evidence-driven → T5, 5.5, 8.2.3; AI-native → T2, 1.4, 8.4. Thêm một dòng vào Bảng tra. |
| R7 | 336–345 | 1 | CHẶN | Phần mindset mỏng, trái yêu cầu "không được miss gì hết, cả mindset build dự án". Thiếu: QIT nút thắt Coding → Review → Test, phương pháp khoa học, cache, "con số ra từ truy vấn"; LT WHAT ≠ WHO ≠ HOW, brief 5 yếu tố, "can still forget", pstack lớn dần từ kiểu hỏng; mindset dự án EAIS (P1–P10, §24 phát triển theo lỗi, câu hỏi §38). Hàng "Dự án EAIS" của 00 T7 bị bỏ. | `grep` trong roadmap: "nút thắt", "WHAT", "5 yếu tố", "can still forget", "pstack" = 0. Các ý này có ở 00:617-675; qit/14:26 (🎬); lt/07 §3. | Chép bảng T7 của 00 (gồm hàng EAIS) và bản tóm "Cách QIT build" / "Cách LT build" (00:656-675). Thêm hàng "EAIS: P1, P3, P4, P5, P7, P10, §24, §38". |
| R8 | 324–331, 418 | 1 | CHẶN | Yêu cầu "các luồng của EAIS đã có hết chưa": tệp chỉ có 3 luồng (hỏi, lệnh, nạp). EAIS khai 11 luồng L0–L10, chưa kể QUERY / COMMAND / EVENT / WORKFLOW. Bảng tra dòng 418 khiến người đọc tưởng đã đủ. Chính tệp 01 cũng ghi "Chưa đọc trọn DD §5 L0–L10". | f24c0e9 `docs/ROADMAP-DAY-DU.md` §5 dòng 135-293 có L0…L10; `CLAUDE.md` §11; 01:90 (WORKFLOW trả `FaultCode`); 01:247. | Thêm bảng L0–L10, mỗi luồng ghi "có mã / đích / cổng đóng", và 1 dòng cho EVENT / WORKFLOW. Sửa dòng 418 thành "3/11 luồng có mã; xem bảng". |
| R9 | 5, 13 | 1 | CHẶN | Tệp bảo "tra 00 để đọc sâu", nhưng 00 vẫn giữ thứ tự cũ: phải làm lab trước. Như vậy mâu thuẫn trực tiếp với "hiểu trước, thực hành sau". | 00:35 "Không lên tầng trên khi bài của tầng dưới chưa ĐẠT"; 00:753 "Mỗi bài xong (ĐẠT) mới mở mọi phần của mục tương ứng ở §C"; 00:715 "EAIS… mở sau khi bài tương ứng ĐẠT". | Thêm một dòng ở đầu tệp: "00 §A luật đi tầng và §F.3 là thứ tự cũ, đã thay từ 06/11". Hoặc sửa 00 cho khớp. |
| R10 | 5, 29, 336 | 1 | CHẶN | Vẫn còn dấu vết coding-first: khung goal-first (8.1, 8.3, 8.5) chỉ tới ở Tầng 8, sau mọi tầng kỹ thuật. 00 lại nói mindset phải "đọc ngang, áp từ bài đầu". Bốn ô Known/Unknown là bài tự định vị, nhưng bị đặt ở cuối. | 00:49 "đọc ngang mọi tầng"; 00:714 "Mindset… không: đọc ngang, áp từ bài đầu"; 8.3 tự ánh xạ Goal-first sang 6.6 và 8.1. | Thêm "Tầng 0 trước: tự định vị" (5–8 dòng): 4 câu hỏi theo thứ tự ở 00:623-628 và bảng 8.5. Giữ Tầng 8 làm phần đào sâu. |
| N1 | 54, 381 | 2 | NHỎ | "Chữ nằm giữa dễ bị bỏ sót" được viết như quy luật chung. 00 nói hiện tượng này phụ thuộc model. | 00:88-90: một model 53,8 % (thấp hơn 56,1 % lúc không đưa tài liệu), model khác gần như phẳng. | Thêm "tuỳ model, phải đo trên model mình dùng". |
| N2 | 55 | 2 | NHỎ | "Chỉ đưa vài đoạn tốt nhất" lại trích tới `ask.go:754-782`. Đoạn đó là S7 lọc đoạn thiếu điều câu hỏi đòi; con số top-3 nằm chỗ khác. | `core/pipeline/ask.go:40-41` `knowledgeK = 3`. | Thêm `ask.go:41`. |
| N3 | 48 | 2 | NHỎ | Số "1.000 lần ra 80 bản" thiếu link nguồn. | Link có ở `bao-cao-agent/R1-nguon-goc-tung-nut.md:50` và qit/15 (HEAD). | Gắn link thinkingmachines.ai hoặc trỏ R1 §1.5. |
| N4 | 286 | 2 | NHỎ | "Xếp từ mạnh tới yếu" không có nguồn; 00:562 chỉ liệt kê, không xếp hạng. | 00:562 | Bỏ cụm "từ mạnh tới yếu", hoặc ghi 💡. |
| N5 | 234 | 2 | NHỎ | Bậc thang luật → model nhỏ → model lớn được viết như sự thật. 00 nói đây là mẫu đề xuất, chưa thấy trong mã đã đọc. | 00:455 | Thêm "(mẫu đề xuất)". |
| N6 | 131 | 2 | NHỎ | Hai rủi ro MCP (lộ biến môi trường, chữ mô tả lọt vào prompt) là phát hiện riêng ở dew, nhưng bị viết chung cho mọi MCP và không có nguồn. | 00:230 (dew `init.go:1212`, `agent.go:291-320`). | Ghi "ví dụ ở dew (00 §2.4)". |
| N7 | 292 | 2 | NHỎ | "Hãy tỉnh táo" là 💡 M6 của người ghi, nhưng đang mang nhãn 🎬 QIT. | qit/15 §8 "Mindset rút ra 💡", M6. | Tách: 🎬 "hãng có tiền khi người dùng đốt token"; 💡 "tỉnh táo". |
| N8 | 99 | 2 | NHỎ | Hình ảnh "đồng nghiệp mới vào 5 giây" là lời 🎙 của LT nhưng không ghi tên. | 00:176 LT 🎙 "…onboarded like 5 seconds ago". | Gắn 🎙 LT. |
| N9 | 7–13, 170, 305, 313 | 1 | NHỎ | Câu "tra cùng số trong 00" không dùng được với 8.x, và hai tệp hiểu số tầng khác nhau: 00 có T7 = mindset, T8 = cổng đóng; roadmap có T7 = EAIS, T8 = mindset. Mục 6.5 nằm dưới tiêu đề Tầng 7, 6.6 đứng trước nó; 3.1 đứng trước 3.0. | 00:48-56, 00:613, 00:684 | Ghi rõ bảng đổi số "8.x ↔ 00 T7"; sắp lại 3.0 → 3.1 và 6.5 → 6.6. |
| N10 | 16–18, 107, 235, 266, 292, 349 | 2 | NHỎ | Không ghim commit learning-with. Mục 3 của 8.2 và bốn câu 🎬 từ qit/15 chỉ có ở HEAD `873e975`; 00 ghim 19b49fe. | `git diff 19b49fe HEAD -- LUONG-MINDSET.md` (thêm "gắn đúng đối tượng"); qit/15 không có ở 19b49fe. | Ghi "learning-with @873e975", kèm đường dẫn `quan-it/docs/15` cho các câu 🎬. |
| N11 | 7–11, 396 | 1 | NHỎ | Đầu tệp hứa mục nào cũng có "Tự hỏi", nhưng 26/52 mục không có (3.2–3.5, 3.7, 3.9, 3.10, 4.1, 4.3–4.5, 5.1–5.5, 6.1–6.4, 6.6, 8.1–8.5). Cổng vào Tầng 9 lại dựa vào các câu Tự hỏi. | Đếm bằng awk theo tiêu đề `**n.n`. | Lấy dòng "Tự kiểm" tương ứng của 00 cho từng mục. |
| N12 | 50, 116, 181, 208, 260, 300, 316 | 1 | NHỎ | Thuật ngữ chưa giải thích hoặc dùng trước khi định nghĩa: S6/S9 và C0–C7 dùng từ Tầng 0–2 nhưng tới dòng 316 mới định nghĩa; IDF, BM25, "soạn mù", "cổng RAG-8" không giải thích. "Token" vừa là mảnh chữ (0.1) vừa là token đăng nhập (6.4, S1). | các dòng nêu | Thêm chú giải S0–S10 / C0–C7 ở Bản đồ một trang; mỗi thuật ngữ 1 dòng; viết "token đăng nhập" ở 6.4 và S1. |
| N13 | 381 | 1 | NHỎ | Ô Known/Unknown trỏ "hook lỗi thì lệnh vẫn chạy (2.5)", nhưng mục 2.5 không có ý này. Đây là phát hiện riêng ở dew. | 00:246 (dew `runner.go:210-218`) | Thêm 1 dòng vào 2.5, hoặc sửa chỗ trỏ. |
| N14 | 58–60, 410 | 1 | NHỎ | "Recursive training" chỉ được ánh xạ trong Bảng tra, không có giải thích. Tệp cũng thiếu tầng cổng đóng (nhiều agent, LoRA, tự train) và mục "2.8 bộ nhớ agent" mà 00 ghi là còn thiếu. | qit/03 💡 "không có nghĩa là model tự sửa trọng số mỗi lần dùng"; 00:684-693, 00:771. | Thêm 1–2 dòng vào 0.4; thêm "Cổng đóng" vào 6.3; ghi "2.8 chưa soạn". |
| N15 | 383–390 | 1 | NHỎ | Câu trả lời thẳng cho "làm RAG mà không hiểu vấn đề" (00 §E: 10 lỗi ragbot ánh xạ sang mục) không được dẫn tới. | 00:719-745 | Thêm "đọc kèm 00 §E" ở 8.6 và Tầng 3. |
| N16 | 352 | 1 | NHỎ | Tiêu đề "Luồng 8 bước" trộn 8 bước của anh với 8 bước Ideas → Release của QIT, dễ gán nhầm. | — | Đổi thành "8 bước của anh (Goal-first → …)"; thêm một dòng riêng cho 8 bước của QIT. |
| N17 | 206–208 | 1 | NHỎ | QIT dùng chữ "agentic RAG" theo nghĩa khác (model nhỏ chạy local viết SQL); tệp không ghi chú. | qit/15 §5 (HEAD) | Thêm 1 dòng "QIT dùng chữ này theo nghĩa…". |
| N18 | 238–247 | 2 | NHỎ | Tệp `ROADMAP-RAG.md` được trích không có chữ "Jev" (`grep` = 0); repo gọi nó là "model quyết định có kiểu" / `EAIS_DECIDE_*`. | `notes/eais/z-luannt-eais-jev-audit-2410.md:3-5` (tên hãng để ngoài repo). | Ghi "trong repo gọi là model quyết định có kiểu". |

**Đã kiểm, không lỗi**
- Các dòng EAIS sau khớp ở f24c0e9: `numeric.go:24` (Fidelity), `unit_test.go:209`, `chat.go:110` (2 tin), `app.go:563` (countUsage), `ask.go:318-321` (AGENT chưa có capability), `cong_tiem_lenh_test.go:104`, `server.go:376-378` (từ chối trường tenant), `app.go:452-527` (nạp, băm trước và sau), `rag.go:1083-1091` (tổng IDF), `semantic.go:52` (rrfK = 60), `semantic.go:99`, `rag.go:699-720`, `rag.go:821-858` cùng `EAIS_RAG_MIN_SCORE`, `binding.go:45`, `intent.go:410`, `router.go:139`, `app.go:136-171`, `vet.go:8-12`, `server.go:259`, `tenanttx.go:22`, `pgstore.go:55-61`, `CLAUDE.md` P2/§11/§19, `ROADMAP-RAG.md` §5 (19 việc, 9/3/1 đúng như tài liệu ghi), §9 RAG-8, `:648-656` (4/23/24/25, cổng ≥ 30 %).
- Các câu 🎙 khớp ở @19b49fe:
  - "nằm ở giữa" (qit/03:5), "noneterministic" (qit/02:27), "garbage in garbage out" (qit/02:10), "chẳng cần ai" (qit/03:8), "ai là người chịu trách nhiệm" (qit/04:22), "anh em phải thử" (qit/08:48).
  - Ca 4k và ca doanh thu 100 lần (qit/04 §1–2).
  - "code smell" (lt/03:96), "unit test for an agent" (lt/06:11), "YOU are the verifier" (lt/02:18).
- Các câu 🎬 khớp:
  - "What is good?" và 8 bước của QIT (qit/14:26, 127-131; LUONG:24).
  - Ở HEAD qit/15: 3 tử huyệt, model nhỏ chạy local, ca CI/CD, chuyện đốt token.
- 💬 TD: 3 góp ý khớp lt/07 §2.
- Khung của anh (8 bước, 5 năng lực, 4 ô) được ghi đúng là "của anh", không gán cho QIT, LT hay TD.
- Tầng 0–8 không có code; Tầng 9 là thực hành.
- 04-ROADMAP-LAB đúng 20 bài từ L0.1 tới L7.3, L8 đóng. 01 đúng: hướng đi đổi 8 lần, ADR-0013, MVP 0/5.
- Thứ tự kỹ thuật đi từ gốc lên ngọn: token → gọi model → tool/agent → RAG → quyết định → kiểm chứng → kiến trúc.

**Không kiểm được**
- Lời trong video gốc và phụ đề YouTube: chỉ đối chiếu với learning-with.
- Bài Thinking Machines: không mở mạng; chỉ thấy link ở R1 và qit/15.
- Ảnh slide của chủ dự án: không có trong tay, nên chỉ đối chiếu với bản mô tả 📝 ở qit/03.
- Tổng 19 hàng ở ROADMAP-RAG §5: khi tự đếm, mình ra 10 phần mềm / 4 LLM tuỳ chọn, khác 9/5 mà tài liệu ghi. Có thể do cách xếp hàng "phần mềm + người duyệt"; roadmap chép đúng nguồn, nên chỉ ghi lại để chủ dự án xem.
- Số đo trong notes Jev ngoài phần đầu tệp, và nội dung 02 / 03 / 04-DAP-AN: không đọc.
- Ghi chú: một lệnh `git grep` vô tình trả về một dòng của `.env.example` (`EAIS_RAG_MIN_SCORE=`, giá trị rỗng). Không mở tệp `.env*` nào.

Đã bỏ qua: các tệp 02, 03, 04-DAP-AN, và nguồn ngoài mạng.
Rủi ro: R1, R2 và R3 sẽ dạy sai cách EAIS thật chạy ngay ở những câu Tự hỏi mà chủ dự án dùng để kiểm mình đã hiểu chưa.

---

# Vòng 2

KET-LUAN: KHONG-DAT

Bản sửa đã xử lý gần hết lỗi vòng 1. Còn **1 lỗi chặn**: bảng L0–L10 ghi sai tình trạng L10. Ngoài ra có 7 lỗi nhỏ, phần lớn sửa một dòng là xong.

**Độ phủ**
- **Trích dẫn mới:** kiểm 31/31 theo danh sách của điều phối, tất cả khớp.
  - EAIS ở f24c0e9: 10/10.
  - learning-with ở `873e975` (HEAD, nhánh main): `qit/07` 7/7, `lt` 4/4, `qit/04:22` và `qit/08:48` 2/2.
  - `CLAUDE.md` của EAIS: P1, P3, P4, P5, P7, P10, §24, §38 có đủ 8/8.
- **Trích dẫn cũ còn giữ lại:** kiểm lại 27/27, vẫn khớp. Các dòng `lt/02:18`, `lt/03:96`, `lt/06:11` đã kiểm lại ở HEAD vì thư mục lauren-tan có đổi sau 19b49fe.
- **Bảng L0–L10:** đối chiếu cả 11/11 dòng với `ROADMAP-DAY-DU.md` §5 và mã ở f24c0e9. 10 dòng đúng, 1 dòng sai (L10).
- **Lỗi vòng 1:** kiểm 28/28 mục (R1–R10, N1–N18). Sửa đúng 24 mục. Sửa một phần 4 mục: R8, R9, N11, N12.
- **Yêu cầu gốc:** đối chiếu lại 29/29 mục. Chỉ còn hở ở bảng luồng EAIS (L10).

**Bảng lỗi**

| id | dòng | trục | mức | vấn đề | bằng chứng | đề xuất sửa cụ thể |
|---|---|---|---|---|---|---|
| V2-1 | 440 | 2 | CHẶN | L10 ghi "chưa có (đích)", nhưng nguồn được trích ghi luồng này **đang chạy**. Dòng này cũng không giải thích L10 là quy trình làm việc giữa chủ dự án và các agent BUILD, không phải tính năng của sản phẩm. | f24c0e9 `docs/ROADMAP-DAY-DU.md` §5 L10: "chủ dự án quyết ở CHO-QUYET-DINH.md → BUILD xây theo docs/PROMPT-BUILD-EAIS.md… → phiên điều phối / debug… **Hiện có:** đang chạy". Ở f24c0e9 có đủ `docs/CHO-QUYET-DINH.md`, `docs/PROMPT-BUILD-EAIS.md`, `docs/debug-handoff/`. | Sửa thành: "L10: điều phối chủ dự án ↔ agent BUILD (quy trình làm repo, không phải tính năng sản phẩm): đang chạy". |
| V2-2 | 51 | 2 | NHỎ | Bảng thuật ngữ ghi "C0 → C7: 8 bước". Thực tế là 9 bước, vì có thêm C4b, và chính bảng ở 2.6 cũng liệt kê C4b. | `execution/commands/pipeline.go:3-4`: "đủ chín bước C0, C1, C2, C3, C4, C4b, C5, C6, C7". | Sửa thành "9 bước (C0…C7, có C4b)". |
| V2-3 | 456–530 | 1 | NHỎ | N11 mới sửa một phần. Đầu tệp (dòng 11–15) hứa mục nào cũng có "Tự hỏi", nhưng 7.1–7.8 không có; cả Tầng 7 (phần mindset) chỉ có một câu Tự hỏi ở 7.9. Bản kê của người làm ghi "mục nào cũng có" là không đúng. | Đếm bằng awk theo tiêu đề mục: 48 mục có Tự hỏi; thiếu 7.1–7.8. Bước 0 dùng chung một câu ở 0-C, chấp nhận được. | Thêm 1 câu Tự hỏi cho mỗi mục 7.1–7.8. Ví dụ 7.1: "việc gần nhất, câu nào trong cổng 9 câu anh chưa trả lời?". |
| V2-4 | 426–440, 558 | 1 | NHỎ | Ký hiệu trùng nhau: "L0–L10" là luồng EAIS, còn "L0.1…L7.3" và "L8 đóng" là bài lab. Ví dụ L8 vừa là luồng "chứng minh" của EAIS, vừa là "cổng đóng" của lab. Tệp 01 đã cảnh báo chuyện này, roadmap thì không. | `01-LUONG-ROADMAP-EAIS.md:171` ("Ký hiệu trùng… Khi trích phải ghi kèm"); `04-ROADMAP-LAB.md:44`. | Ở bảng 6.5 gọi là "luồng L0–L10 của EAIS (khác bài lab L0.1…)". Ở phần Thực hành ghi "bài lab". |
| V2-5 | 445 | 2 | NHỎ | "MVP chưa qua cổng nào (0/5)": số 0/5 là **khối** MVP, không phải cổng. | `01-LUONG-ROADMAP-EAIS.md:12`: "MVP 5 khối… Hôm nay MVP đạt 0/5". | Sửa thành "MVP đạt 0/5 khối". |
| V2-6 | 71–76 | 2 | NHỎ | Cột "Nghĩa là" của 4 mindset là diễn giải của người ghi; chủ dự án chỉ đưa tên khung. Cột này lại không gắn 💡. | Chủ dự án chỉ đưa 4 tên mindset. | Đổi tiêu đề cột thành "Nghĩa là (💡 diễn giải)". |
| V2-7 | 287, 438, 444, 548 | 1 | NHỎ | N12 mới sửa một phần: "cổng RAG-8", "cổng MVP", "ADR-0013", "LoRA" vẫn chưa giải thích cho người mới. | — | Thêm 4 dòng vào bảng thuật ngữ. |
| V2-8 | 309–315 | 2 | NHỎ | Câu trích `qit/07:118` bị rút gọn: nguồn viết "fine-tune model nhỏ", tệp đổi thành "huấn luyện", và bỏ mất vế "việc có công cụ chuyên dụng thì dùng công cụ đó". | `qit/07:118` | Chép đủ vế cuối. |
| V2-9 | (00:715) | 1 | NHỎ | R9 mới sửa một phần. 00 vẫn còn dòng "EAIS… mở **sau** khi bài tương ứng ĐẠT", trái với roadmap vốn cho xem vị trí EAIS ngay ở phần hiểu. 00:35 và §F.3 thì đã sửa đúng. | `00-DANH-MUC-HIEU-TU-GOC.md:715` | Sửa dòng 715 cho khớp thứ tự mới, hoặc ghi "(thứ tự cũ)". |

**Đã kiểm, không lỗi**
- **R1** (dòng 147–153): trần 60 / 10 / 30 s. Khớp `caller.go:49`, `app.go:579` (`answerBudget = 10 * time.Second`), `server.go:62` (`askTimeout: 30 * time.Second`). Câu Tự hỏi nay có đáp án đúng.
- **R2** (dòng 129): 4 vai, vai quyết định bị cấm, khớp `unit_test.go:204-209`. `decide.go` có trong repo nhưng `cmd/eais` không dùng (grep `NewDecide` / `DECIDE` ngoài test = 0).
- **R3** (dòng 298, 415–425): mặc định 0 lời gọi model, đúng (`app.go:133` dùng `Extractive`). S4 có lớp viết lại (`ask.go:144`), S6 có nhúng / xếp lại, S8 có viết câu.
- **R4** (dòng 215–222): C4b `:607-641` (`ledger`), C6 `:821-854` (`write`, phân loại UNKNOWN / FAILED), C7 `:910-964` (`conclude`, `verify`), `pgticket.go:16-23` (bảng đo PG17): đều khớp.
- **R5**:
  - `qit/07:21` ("tất định → SAI nếu nói về model"), `:33` (🎙 90% so với 100%), `:50` (0,43–0,53, lật 3/132), `:85` (lưu ý 23/30, ước khoảng 21), `:89-90` (cấu hình quyền, tìm tài liệu), `:113` (benchmark của hãng), `:118` (tiêu chí khi nào dùng): đều khớp.
  - Dòng chấm đoạn chặn 8/8 khớp `qit/07` §4 dòng 81.
  - Chữ "rẻ hơn" không còn nguồn đã được bỏ.
- **R6:** có 0-B với 4 mindset; Bảng tra dòng 581 có dòng này.
- **R7** (7.1–7.4):
  - nút thắt Coding → Review → Test, phương pháp khoa học, đừng one-shot (`qit/14:72,83`), "What is good?";
  - `qit/01` 🎙 "ai chỉ là một công nghệ thôi";
  - `lt/01:40` ("onboarded like 5 seconds ago"), `lt/03:83` ("can still forget"), `lt/04:11` (pstack lớn dần từ kiểu hỏng), `lt/04:22` (brief 5 yếu tố: Goal, Done check, Proof, Known context, Real constraints; 📄);
  - WHAT ≠ WHO ≠ HOW: được LUONG-MINDSET:25 gắn 💡;
  - P1, P3, P4, P5, P7, P10, §24, §38 có ở f24c0e9 (dòng 375, 424, 437, 451, 495, 544, 997, 1300), nội dung tóm tắt khớp;
  - 7.5 khớp `~/.claude/CLAUDE.md:17-18,21,35`.
- **R8** (trừ L10): L0 áp một phần cho Fuel; L1, L2, L6 có mã; L3 có mã ở f24c0e9 dù tài liệu ngày 21/10 ghi 0; L4 chỉ có hằng `RouteWorkflow`, chưa có đường chạy; L5 chỉ có hằng `EntryEvent`; L7, L8, L9 "một phần" hợp lý (đã có xác thực Bearer ở `server.go:163`, lưu vết, usage).
- **R9:** 00:35 và 00:753 đã ghi thứ tự mới. **R10:** Bước 0 đứng trước Tầng 0.
- **N1–N10, N13–N18:** đã sửa đúng. Chi tiết:
  - 0.3 ghi "tuỳ model"; trích `ask.go:41` `knowledgeK = 3`; có link Thinking Machines; danh sách đòn bẩy ghi "💡 không xếp hạng"; routing ghi "mẫu đề xuất"; rủi ro MCP ghi "ở dew"; chuyện đốt token tách 🎬 và 💡; LT 🎙 có tên;
  - số tầng khớp 00 (T7 mindset, T8 cổng đóng); 3.0 đứng trước 3.1; 6.5 nằm giữa 6.4 và 6.6; learning-with ghim `873e975`;
  - 2.5 có ý hook "mở cửa khi hỏng"; 0.4 và Tầng 8 có recursive training và 2.8; có trỏ 00 §E; 7.7 tách riêng hai bộ 8 bước; 3.10 có nghĩa "agentic RAG" theo QIT; 4.5 ghi tên trong repo là "model quyết định có kiểu".
- Các trích dẫn cũ vẫn khớp: `numeric.go:24`, `chat.go:110`, `app.go:563`, `ask.go:318-321`, `cong_tiem_lenh_test.go:104`, `app.go:452-527`, `rag.go:1083-1091`, `semantic.go:52,99`, `rag.go:699-720,821-858`, `binding.go:45`, `intent.go:410`, `router.go:139`, `app.go:136-171`, `ROADMAP-RAG.md:648-656`, `vet.go:8-12`, `server.go:259`, `tenanttx.go:22`, `pgstore.go:55-61`, `CLAUDE.md` §11/§19/P2.
- Trục 1 đã đủ các mục: danh mục đánh số; MCP, LLM; mindset QIT / TD / LT kèm cách build; mindset dự án EAIS; 7 khái niệm nâng cao; vì sao Jev ra đời và khi nào dùng; slide vệ tinh; 4 mindset, 8 bước, 5 năng lực, 4 ô Known/Unknown đều ghi "của anh"; hiểu trước, thực hành sau; bài toán RAG cũ (7.9 và §E).

**Không kiểm được**
- Lời trong video gốc và phụ đề YouTube: chỉ đối chiếu với learning-with.
- Bài Thinking Machines: không mở mạng; chỉ biết link có ở R1:50 và qit/15.
- Ảnh slide của chủ dự án: không có trong tay.
- Tình trạng "một phần" của L7, L8, L9: đây là nhận định tổng hợp, mới kiểm ở mức "có mã", chưa đếm từng hạng mục còn thiếu.

Không làm: không đọc lại 02, 03, 04-DAP-AN; không chạy test.
Rủi ro: nếu không sửa V2-1, chủ dự án sẽ hiểu sai L10 thành một tính năng sản phẩm chưa làm.

---

# Vòng 3

KET-LUAN: DAT

Cả 9 lỗi của vòng 2 (V2-1 tới V2-9) đã sửa đúng trên tệp hiện tại (597 dòng), và tôi không thấy lỗi mới ở các đoạn được sửa. Tôi kiểm trực tiếp trên tệp, không dựa vào bản kê của người làm.

**Kết quả kiểm từng lỗi**

| id | Dòng | Kết quả |
|---|---|---|
| V2-1 | 444 | Đã sửa. L10 nay ghi: điều phối chủ dự án ↔ agent BUILD, là quy trình làm repo, không phải tính năng sản phẩm, tình trạng "đang chạy". Khớp `ROADMAP-DAY-DU.md` §5 L10 ở f24c0e9, và ở f24c0e9 có đủ `docs/CHO-QUYET-DINH.md`, `docs/PROMPT-BUILD-EAIS.md`, `docs/debug-handoff/`. |
| V2-2 | 51 | Đã sửa. Ghi "9 bước… C0…C7, có thêm C4b", khớp `execution/commands/pipeline.go:3-4`. |
| V2-3 | 7.1–7.8 | Đã sửa. Kiểm lại bằng awk: mọi mục đánh số đều có câu "Tự hỏi". Riêng 0-A và 0-B dùng chung câu Tự hỏi của Bước 0 ở dòng 87; vòng trước đã chấp nhận cách này. |
| V2-4 | 430, 572 | Đã sửa. Hai chỗ đều ghi rõ "luồng L0–L10 của EAIS" khác "bài lab L0.1…L7.3, L8". |
| V2-5 | 449 | Đã sửa. Ghi "MVP đạt 0/5 khối", khớp `01-LUONG-ROADMAP-EAIS.md:12`. |
| V2-6 | 75 | Đã sửa. Cột ghi "Nghĩa là (💡 diễn giải)". |
| V2-7 | 56–59 | Đã sửa. Thêm 4 dòng thuật ngữ (cổng, ADR, MVP 5 khối, fine-tune/LoRA), lời giải thích đúng và dễ hiểu. |
| V2-8 | 319 | Đã sửa. Chép đủ "Có nhãn rồi thì fine-tune model nhỏ; việc có công cụ chuyên dụng thì dùng công cụ đó", khớp `qit/07:118` ở `873e975`. |
| V2-9 | 00:715 | Đã sửa. Dòng này nay ghi "đọc ngay khi học hiểu (thứ tự mới 06/11), làm lại ở phần thực hành". Cùng với 00:35 và 00:753 đã sửa ở vòng 2, 00 không còn mâu thuẫn với "hiểu trước, thực hành sau". |

**Kiểm lỗi mới**
- Đã đọc lại các đoạn được sửa: đầu tệp, bảng thuật ngữ, Bước 0, mục 4.2, mục 6.5 cùng bảng L0–L10, toàn bộ Tầng 7, Tầng 8 và phần Thực hành.
- Không có trích dẫn mới cần kiểm. Các trích dẫn còn lại đã kiểm ở vòng 2 và nằm ở đoạn không đổi.
- Không thấy lỗi mới ở trục 1 hay trục 2.

**Không kiểm được**
- Vẫn như các vòng trước: lời trong video gốc, bài Thinking Machines (không mở mạng), và ảnh slide của chủ dự án.

Không làm: không chạy lại toàn bộ trích dẫn của vòng 1–2, chỉ kiểm đoạn đã đổi. Nếu ngoài các đoạn đó còn chỗ nào bị sửa ngầm thì vòng này chưa bắt được.
