# D2b — Bản chất V2b: vệ tinh TRI THỨC và QUYẾT ĐỊNH (RAG · router/ý định · decision model kiểu Jev)

Nguồn EAIS: `git -C /home/luannt/application/opensource/enterprise-ai-control-layer show f24c0e9:<tệp>` (mọi `tệp:dòng` EAIS dưới đây tôi tự mở lại, không chép từ B2).
Nhãn: `[ĐỌC]` thấy trong mã/tệp · `[SUY RA]` suy luận · `[ĐO]` chỉ là phép tính/grep tôi vừa chạy · `[repo]` = số của repo, chưa chạy lại · `[CHƯA CHẠY]` = phép phá đề xuất, đợt này cấm chạy mã.
Viết tắt tệp: `rag.go`, `semantic.go` = `intelligence/rag/…`; `ask.go` = `core/pipeline/ask.go`; `ROADMAP` = `docs/ROADMAP-RAG.md`.

## 1. Bản chất

Model (V0) có ba giới hạn mà V1 không chữa được: nó không biết dữ liệu riêng/mới, cửa sổ ngữ cảnh hữu hạn và tính tiền theo token, và nó không thể là nơi giữ luật quyền/phiên bản (lời dặn trong prompt không phải cổng). V2b sinh ra để quyết **hai việc chọn**: (a) *đưa chữ nào vào cửa sổ* (RAG = bài toán chọn đoạn dưới ràng buộc quyền, phiên bản, ngân sách token; phần lớn là phần mềm truy hồi, `ROADMAP:249`), và (b) *gọi vệ tinh nào* (router/ý định = phân loại tập nhãn ĐÓNG có nhãn "hỏi lại/từ chối"; decision model = bộ phân loại thống kê cho ca luật không phủ, đầu ra là xác suất chứ không phải sự chắc chắn). Nó giải đúng: "đoạn nào người này ĐƯỢC đọc, còn hiệu lực, khớp câu hỏi nhất, và đủ tốt để dám trả lời hay phải im". Nó KHÔNG giải: đoạn đó có ĐÚNG không, model có dùng đúng đoạn không (đó là V3), con số nghiệp vụ (đi SQL, `ROADMAP:24`), và "hiểu đúng ý" thay người hỏi (mơ hồ thì hỏi lại, `intent.go:642-658`). `[SUY RA]` Bằng chứng của chính dự án cho thứ tự vỡ: cấu hình quyền > tìm đúng đoạn > phân loại ý định (mục 4).

## 2. Luồng một request (route RAG), `f24c0e9`

```
câu hỏi ─► S2/S3 chuẩn hoá+thực thể ─► S4 Classify (LUẬT, tất định)
              │ luật không nhận ra? ─► B1: dò chỉ mục = gọi Retrieve bằng QUYỀN của người hỏi (không model)
              ▼
         S5 Route: hoà/thiếu thuật ngữ ─► HỎI LẠI · thiếu capability/phạm vi ─► TỪ CHỐI · SQL/CALC/RAG/HYBRID
              ▼ (RAG)
         S6 Retrieve:  vis (ACL+scope) ─► servable (đã duyệt, đang hiệu lực) ─► "mục không tồn tại"? ─► IM
                       ├─ từ khoá (tổng IDF) ─ hạng ─┐
                       └─ vector (cosine, trong RAM)─┴─► RRF k=60 ─► pool 30 ─► rerank? ─► gate < MinScore ⇒ IM
              ▼ top-3                                    (IM = 0 lời gọi model, OutcomeInsufficientEvidence)
         S7 giữ đoạn mang đủ điều câu hỏi đòi ─► S8 model viết (hoặc trích nguyên văn) ─► S9 Bound(ID)+Fidelity(số/mã) ─► trích dẫn
```

| bước | việc | `tệp:dòng` `[ĐỌC]` |
|---|---|---|
| nạp | tài liệu markdown có phần đầu id/version/status/hiệu lực/scope; khai sai thì báo lỗi, không công bố lặng lẽ | `rag.go:1121-1127` |
| cổng nạp | bảng thiếu ô/mất cột, câu nhắm vào trợ lý AI ⇒ hạ `needs_review`, không phục vụ | `rag.go:409-515`; `promptInjection` `:545` |
| cắt đoạn | theo CẤU TRÚC: 1 dòng, nhóm "câu dẫn+mục con" ≤1200 ký tự (đếm ký tự, không token), 1 hàng bảng kèm header; đường dẫn mục vào điểm | `rag.go:195-197, 203-303, 661-679` |
| phiên bản | `servable` = đã duyệt + `[từ,đến)`; 2 bản cùng hiệu lực ⇒ thông báo xung đột, không chọn ngầm | `rag.go:716-720, 898-904`; `semantic.go:214-220` |
| lọc quyền TRƯỚC | `vis` tính trước mọi điểm; IDF chỉ trên đoạn người hỏi THẤY | `rag.go:699-714, 773-797` |
| S4 luật | khớp từ khoá dài nhất; cùng ưu tiên mà cùng khớp ⇒ HOÀ ⇒ hỏi lại, không phân xử | `intent.go:410-423, 640-658`; chỉ cài 7 route `:264-267` |
| S4 dự phòng | `KnowledgeProbe`: luật rỗng ⇒ gọi `Retrieve`; có đoạn qua ngưỡng + phủ ≥50% từ chủ đề ⇒ đổi sang route RAG | `du_phong_s4.go:15-48`; nối `ask.go:146-178`; bật `cmd/eais/app.go:299-303` |
| S5 route | chuỗi bậc kiểm cố định, mỗi bậc ghi vết; model KHÔNG có mặt | `router.go:149-197, 213-263, 265-294` |
| từ khoá | `Σ log(1+N/df)` trên từ có mặt: KHÔNG phải BM25 (không tần suất, không chuẩn hoá độ dài) | `rag.go:1083-1091` |
| vector | vector là `real[]` trong PG, cosine tính TRONG ỨNG DỤNG trên đoạn đã lọc; thiếu vector ⇒ LỖI, không âm thầm quay về từ khoá | `0008_vector_tai_lieu.sql:4-5`; `pgstore.go:228-245`; `semantic.go:85-96, 122-131, 144-150` |
| RRF + rerank | `1/(60+hạng)`, nhánh từ khoá chỉ góp hạng nếu ≥ `ix.MinScore`; rerank lỗi ⇒ lượt lỗi | `semantic.go:52, 169-182, 187-205` |
| biết im | `gate` = cosine lớn nhất, hoặc điểm rerank đầu; `< MinScore` ⇒ `Silence`. `MinScore>0` ⇒ BỎ luật "chủ đề ngoài kho" của đường từ khoá | `semantic.go:177, 204-213`; `rag.go:818-820` so với `:829-863` |
| ghép vào pipeline | `knowledgeK=3`; rỗng ⇒ `no_knowledge`, 0 lời gọi model | `ask.go:41, 714-716, 749-753` |
| trả lời có bằng chứng | model sinh (mặc định là bộ trích tất định); `Bound` = mỗi claim trỏ tới ID ĐÃ đưa vào; `Fidelity` = số/mã phải có trong bằng chứng | `ask.go:786-793, 832-855`; `knowledge.go:306-326`; `numeric.go:24-50` |
| viết lại câu nối tiếp | tối đa 1 lần/lượt, có rào (số lạ bị loại) | `hoi_thoai.go:64-69, 194-197` |

## 3. Đối chứng

| repo | cách làm | đúng / sai · đánh đổi |
|---|---|---|
| EAIS | lọc quyền+bản trước, cosine vét cạn trong RAM, im bằng ngưỡng, từ chối bằng mẫu | ĐÚNG ở an toàn tuyệt đối (quyền không phụ thuộc tuning). ĐỔI: vét cạn `O(đoạn thấy × chiều)` mỗi câu (`semantic.go:144-150`), không ANN; `ROADMAP:327` đề xuất pgvector nhưng mã chọn `real[]` (khác lời tài liệu). |
| `answer` (C1) | một câu SQL gộp vector + `ts_rank_cd` bằng RRF k=60, OR giữa các từ, tie-break cố định cho tất định; **hoặc nhét trọn corpus + prompt cache** tuỳ cỡ | ĐÚNG: đo mỗi lượt rồi chọn đường (`store.go:99-137`, `flow/strategy.go:132-165`); bot khai rõ thì THẮNG ngưỡng. `ts_rank_cd` cũng không phải BM25 (`store.go:300`), cấu hình `simple`. Nhét trọn đòi tiền tố byte-giống-hệt (`store.go:171-175`). `[ĐO]` grep `acl|allowed_roles|effective_to|superseded` trong `internal/` (trừ test) = 0 dòng ⇒ chỉ "chưa thấy" quyền theo tài liệu, chưa kết luận thiếu. |
| `C-1` (C2) | so 5 chiến lược cắt, chấm RAGAS + Hit@4 | `baseline_fixed`: Faithfulness 0,9402 / Context Recall 0,8817 / **Hit@4 0,2500** (`QA/rescored_12docs_answer/rescored_12docs_answer_scoreboard.md`, `retrieval_12docs_6cat_scoreboard.md`). BẪY ĐỌC: Hit@4 là *đoạn trùng ≥50 ký tự liền với câu đáp án chuẩn* (`scripts/metrics.py:450-540`, gọi ở `evaluate_deepeval.py:850-854`) ⇒ đáp án diễn đạt lại thì "trượt". Hai thước (0,25 vs 0,88) cãi nhau ⇒ KHÔNG đủ để kết luận "model trung thành với đoạn SAI" (khác B2/C2). |
| `jev-research` (C4) | `routeStep.ts`: luật loại cạnh → model chọn trong cạnh còn lại + "hỏi lại" → cổng `min(confidence, probability) < 0.85` ⇒ hỏi lại → **kiểm lại luật SAU model** → cạnh `requires_approval` do luật, trần 20 bước | ĐÚNG khung "luật trước và sau, model ở giữa" (`routeStep.ts:41-63, 102-106, 129-156, 37-38`). SAI/chưa đo: `0.85` là hằng tay (`:10`), hai điểm khác nghĩa (`classifyWithJev.ts:124-125`). |

"Độ tin ≥ 5 định nghĩa" `[ĐỌC]` đã tự mở: `1−H(p)/ln K` (`openjev/openjev/engine.py:436-446`), `max p` (`open-alternative-jev/so1/schema.py:66-68`), `p_top − trung bình phần còn lại` (`CLM/src/clm/schema.py:122-128`), `(p_max−1/K)/(1−1/K)` và dạng thang điểm (`kev/kev/api.py:127-140`). `[ĐO]` tính tay với công thức kev: ngưỡng 0,85 tương ứng p_max ≥ 0,925 (K=2), 0,8875 (K=4), 0,869 (K=8) ⇒ "0,85" không là một xác suất cố định.

Nhét trọn vs RAG `[repo]`: giá cached rẻ hơn 6,7 lần nhưng không miễn phí; 23.168 token cached/lượt ≈ $0,000815 so với RAG $0,000813; hoà vốn ~23.090 token (`ingest/migrations/0003_model_pricing.sql:10-14`). `[ĐO]` chênh $0,000002 ÷ $0,03/1M ≈ 67 token ≈ khớp 23.168−23.090=78 (làm tròn). Corpus ~20k token nhét trọn rẻ ~3 lần, ~150k thì RAG rẻ ~2,5 lần, vượt cửa sổ thì nhét trọn KHÔNG dùng được (`0015_documents_va_chien_luoc.sql:11-13`).

## 4. Hỏng ở đâu, đo bằng gì

| # | chỗ hỏng | loại | bằng chứng | cách bắt |
|---|---|---|---|---|
| 1 | **Thước đo sai trước mô hình sai.** Bộ chấm "trích đúng" từng chỉ so tài liệu+bản, không so ĐOẠN: chấm lại 22→19 (bộ độc lập), 22→15 (bộ phát triển) | ĐÃ CÓ trong repo `[repo]` | `ROADMAP:665-668` | luôn có ca âm + chấm theo đoạn; đối chiếu số tên ca, không đếm |
| 2 | **Cấu hình quyền** thiếu làm câu trượt dù hiểu đúng ý; policy nguyên của pack ⇒ mọi phương án ≤9/30 | `[repo]` | `ROADMAP:654`; `quan-it/docs/07:89` | sửa cấu hình, không thêm model |
| 3 | **Tìm đoạn**: mấy câu model cứu thêm đều kết thúc "không đủ bằng chứng" | `[repo]` | `quan-it/docs/07:90` | tách Recall@k khỏi đúng-sai câu trả lời |
| 4 | **"Biết im" = ngưỡng điểm phụ thuộc model chấm.** Đường từ khoá: 8/16 câu không đáp án vẫn nhận đoạn; lai+xếp lại: 0/16, nhưng top-3 trúng 33→31/36. Ngưỡng chọn trên bộ phát triển | `[repo]` | `ROADMAP:682-685`; `semantic.go:45-47` | chạy lại trên bộ MỚI băm trước |
| 5 | Test "biết im" dùng embedder/reranker GIẢ (`nhungGia`, `xepGia`) ⇒ chứng minh dây nối, KHÔNG chứng minh chất lượng ngưỡng trên model thật | `[ĐỌC]` | `semantic_test.go:186-213` | bộ ca âm trên model thật, đếm lọt |
| 6 | `MinScore>0` bỏ luật chủ đề ⇒ im CHỈ nhờ điểm; một lượt lọt không có lưới thứ hai | `[ĐỌC]` | `rag.go:818-820` vs `:829-860` | `[CHƯA CHẠY]` đặt `MinScore` thấp, hỏi câu ngoài kho, xem `Silence` |
| 7 | **`Bound` chỉ kiểm ID tồn tại** trong ngữ cảnh đã đưa, không kiểm câu có được đoạn đỡ; `Fidelity` chỉ kiểm số/mã. Claim sai nghĩa, không số, trỏ ID hợp lệ ⇒ không vi phạm nào trong hai hàm này | `[ĐỌC]`; hệ quả `[SUY RA]` | `knowledge.go:306-326`; `numeric.go:24-50` | `[CHƯA CHẠY]` dựng `Draft` claim sai + ID đúng, kỳ vọng 0 violation; cần V3 (judge chỉ là tín hiệu, `ROADMAP:236`) |
| 8 | Điểm từ khoá `Σ IDF` thiên về đoạn dài (nhiều từ khớp hơn) — `[SUY RA]`, chưa đo | nghi | `rag.go:1083-1091` | so Hit@k theo độ dài đoạn |
| 9 | Quy mô: vét cạn cosine mỗi câu + khôi phục dấu `số tài liệu × số cặp` (repo tự ghi `shortcut`) | `[ĐỌC]` | `semantic.go:144-150, 297-298`. `[ĐO]` 100.000 đoạn×1.024 chiều(giả định)×4 B = 409,6 MB vector/tenant trong RAM | đo trần thật trên kho thật TRƯỚC khi lớn |
| 10 | Router phụ thuộc truy hồi: B1 dùng `Retrieve` làm bộ phân loại ⇒ lỗi truy hồi = lỗi route. Bản đầu cho 7/11 câu bẫy đi lạc sang điều khoản; `MinCover=0,5` chọn trên bộ phát triển, chưa đo bộ giữ lại | `[ĐỌC]` | `du_phong_s4.go:23-25, 29` | bộ câu bẫy riêng + đột biến bỏ chốt |

Fail-loud đã có (ghi nhận): thiếu vector, sai chiều, rerank trả sai số điểm ⇒ lỗi có nhãn (`semantic.go:129-131, 146-148, 197-199`); phần dư bị cắt top-k được đếm (`Beyond`, `:229`). `[CHƯA CHẠY]` phép phá cổng quyền: bỏ `vis[c.doc] &&` ở `semantic.go:114` ⇒ kỳ vọng `TestLaiPhamVi` (`semantic_test.go:135`) ĐỎ; chưa chạy nên chưa gọi là "đã chứng minh cổng".

## 5. Vì sao vòng ngoài (V3) phải có

1. V2b trả **đoạn được chọn**, không trả **sự đúng**: `Bound` chỉ buộc ID (hàng 7). Phải có người chấm ≠ người làm, vết, đột biến.
2. Mọi ngưỡng (`MinScore`, `MinCover`, 0,85, `howLongTie=0,75` `ask.go:46`) là con số chọn trên bộ có nhãn; tuỳ model, tuỳ kho ⇒ cần eval có bộ giữ kín và chạy lại khi đổi model/kho.
3. Thước đo có thể sai (hàng 1; Hit@4 của `C-1`) ⇒ cần người soát thước, không chỉ soát mã.
4. Câu nhiều bước ("tìm lại, so sánh hai tài liệu") vượt "một lần truy hồi + một lần viết": cần vòng lặp có trần (agentic) ⇒ trần bước, ngân sách, điều kiện dừng. EAIS CHƯA có: cổng `RAG-8` đòi "ca nghiệp vụ mà RAG-0…6 không giải được, kèm số đo" (`ROADMAP:534-540`); gần nhất là viết lại ≤1 lần (`hoi_thoai.go:64`). Mẫu có trần: `routeStep.ts:37-38`.
5. Chi phí/đa tenant/ai ký độ chính xác (V4): nhét trọn vs RAG, một lượt model hay không, ai chịu cam kết (`quan-it/docs/07:116` `[ĐO-THỬ]`: chưa thấy SLA công khai).

## 6. Mindset gắn với vòng (nhãn đúng như learning-with `19b49fe`)

- **QIT 🎙** `quan-it/docs/03:90`: "tao cần A B C D E thông tin"; `:92`: "gom hết cái đống thông tin đó mới quăng qua cho cái con model". ⇒ RAG là việc *gom*, không chỉ *tìm*.
- **QIT 🎙** `quan-it/docs/07:34`: "anh em phải thử". ⇒ khớp cách EAIS xử lý Jev: thử rồi đo, không áp dụng.
- **💡 (người ghi learning-with, KHÔNG phải lời QIT)** `quan-it/docs/03:94`: RAG là kỹ thuật phần mềm; `07:92`: "Muốn thắng phải sửa dữ liệu / cấu hình, không phải thêm AI."; `07:55`: tất định nằm ở code bọc quanh. Khớp hàng 2-3 mục 4.
- **TD 💬** `lauren-tan/docs/07:34-35` (ý 3; bullet `:35` là 💡): "mô hình tối giản nhất có thể chạy được". ⇒ nhánh nền đơn giản (B0/B1) phải chạy trước model. Không gán khung nào khác cho TD.
- **LT**: tôi không tìm thấy câu LT riêng cho RAG/router ⇒ không trích.
- **EAIS (luật tự đặt, `ROADMAP`)** `:25` "Quyền là bộ lọc phần mềm, chạy TRƯỚC khi tìm"; `:28` prompt "chỉ dùng tài liệu" là lời xin; `:30` độ phức tạp phải có bằng chứng; `intent.go:4-5` classifier model "chỉ được thêm khi cổng §9 mở". Mẫu thật: B2 `ROADMAP:656` cổng "giảm ≥30% lỗi" khai TRƯỚC.

## 7. Năm câu suy luận ngược

1. **Model hoàn hảo, cửa sổ vô hạn: còn cần RAG không?** Phần "chọn bớt để vừa" mất; phần **lọc quyền/phiên bản/hiệu lực** còn nguyên vì không là giới hạn của model (`rag.go:696-720`, `ROADMAP:25-26`). Phần chi phí còn: tiền token mỗi lượt (hoà vốn ở mục 3).
2. **Lọc quyền SAU top-k thì vỡ gì?** Người ít tài liệu mất kết quả (`ROADMAP:332`), điểm/ngưỡng mang dấu vết tài liệu bị cấm (`rag.go:787-788`), và thông báo phiên bản có thể lộ sự tồn tại (`notice` chỉ xét bản thấy được, `rag.go:731-745`).
3. **Bỏ ngưỡng "biết im" thì vỡ gì?** Model viết trôi chảy từ đoạn lạc: đường từ khoá 8/16 câu không đáp án nhận đoạn (`ROADMAP:684`) `[repo]`; 7/11 câu bẫy trả bằng điều khoản lạc khi chưa có `MinCover` (`du_phong_s4.go:24-25`).
4. **Thay luật S4 bằng model cho mọi câu (B3) thì được gì?** 24/30 so B1 23/30, thêm 1 câu, 37 lời gọi (`ROADMAP:646-652`) `[repo]`. `[ĐO]` lỗi B1 = 7; B2 bớt 1/7 = 14%; B4 (25) bớt 2/7 = 28,6% — **thiếu đúng 1 câu trên 30 để chạm 30%** (gate cần ≥3/7). Phán quyết "không qua cổng" đúng theo luật đã khai, nhưng mong manh ±1 câu; và bản luật 23/30 có lỗi (bản sửa ước ~21/30, chưa đo, `quan-it/docs/07:85`). Lưu ý: "luật 23" thực ra là B1 *dò chỉ mục*; luật thuần B0 chỉ 4/30.
5. **Kho nhỏ vừa cửa sổ: bỏ RAG, nhét trọn?** Được nếu (i) dưới hoà vốn, (ii) tiền tố byte-giống-hệt giữa các lượt (`store.go:171-175`), (iii) ai cũng đọc được mọi tài liệu. `[SUY RA]` EAIS có ACL theo vai và hiệu lực theo ngày ⇒ tập tài liệu đổi theo (vai, ngày) ⇒ mỗi tập một tiền tố cache, lợi thế cache vỡ; kích cỡ kho khách chưa đo.

## 8. Chưa kiểm / không chắc

- **Không chạy mã/test/đột biến** (luật đợt này): hàng 6, 7 và phép phá `semantic.go:114` mới là đề xuất. Chưa chạy `go test` nên không biết test hiện xanh/đỏ.
- Chỉ đọc `f24c0e9`. Phần CHƯA commit ở `w-prov` (B2 nói chỉ đổi `normalization`) tôi KHÔNG đối chiếu; có thể lệch.
- Số §10.2b (4/23/24/24/25, 33→31, 8→0) là `[repo]`; ngưỡng chọn trên bộ phát triển; cỡ mẫu 30/36/16 nhỏ. Chưa mở `evals/rag`, `models/embed.go`, `classifyWithJev.ts` toàn bộ, `AdapChunk-App` (chỉ `C-1`).
- Kích cỡ kho EAIS thật, số chiều embedder, độ trễ vét cạn: **chưa đo**; 409,6 MB dùng chiều giả định 1.024.
- Hit@4 của `C-1`: tôi đã chứng minh nó dùng *trùng chuỗi ≥50 ký tự* nên nhạy với diễn đạt; KHÔNG chứng minh Hit thật cao hay thấp. "Faithfulness cao + Hit thấp ⇒ trung thành đoạn sai" là **mới nghi**, cách kiểm: gắn nhãn tay 20 câu, so đoạn truy hồi với đoạn vàng.
- `answer`: grep quyền=0 chưa phải kết luận; chưa đọc `0017_chunk_biet_tai_lieu_va_ban.sql` về phiên bản.
- `quan-it/docs/07` đã ghi "luật 23/30" cho cột B1; mã xác nhận B1 là dò chỉ mục (`du_phong_s4.go:15`), không phải luật từ khoá S4.
- Điểm lệch so với báo cáo trước: (1) B2/danh mục dẫn `ask.go:510-522` làm "gói ngữ cảnh RAG": đoạn đó là đường SỐ LIỆU; đường RAG là `ask.go:714-753, 834`. (2) Danh mục gọi từ khoá là "BM25": mã là tổng IDF (`rag.go:1083`). (3) C2 "trung thành đoạn SAI": chưa đủ chứng cứ (mục 3). (4) B2 trích `0003_model_pricing.sql:10-14`: đúng, và dòng 15 là câu kết.
