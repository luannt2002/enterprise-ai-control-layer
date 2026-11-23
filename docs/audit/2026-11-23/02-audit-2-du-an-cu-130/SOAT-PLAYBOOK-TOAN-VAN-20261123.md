# Soát toàn văn `ENTERPRISE_AI_PLAYBOOK.md` và README Phần VIII (23/11/2026)

> **Soát cái gì:**
> - toàn văn `ENTERPRISE_AI_PLAYBOOK.md`: 284 dòng, sha256 `41913fc972d4e02c…5adf93`;
> - `README.md` Phần VIII, dòng 687–723: sha256 `882f5b87952231f5…bfee164`, 723 dòng.
>
> Chụp lúc 12:08, 12:25 và 12:33, cả ba lần cùng sha, nên trong lượt soát hai tệp không đổi.
>
> **Không làm lại:** đoạn roadmap đã soát ở [SOAT-LO-TRINH-PLAYBOOK-20261123.md](SOAT-LO-TRINH-PLAYBOOK-20261123.md) (viết tắt **SLT**). Những dòng trùng ở đây chỉ dẫn về SLT, cộng bằng chứng mới ở mức file:line.
>
> **Đối chiếu với:**
> - [PHAN-TICH-SAU-2-DU-AN-20261123.md](PHAN-TICH-SAU-2-DU-AN-20261123.md) (**PT**), mã lỗi H/M/L theo PT §5;
> - `ghi-chu-goc-20261123/kiem-readme-phan-1-5.md` (**K15**): các nguồn ngoài đã đọc ở đó; tôi không đọc lại;
> - `~/application/notes/`: `ai-doanh-nghiep-do-tin-cay-luong-chuan.md` (**ĐTC**), `ai-doanh-nghiep-tier-dac-ta.md` (**TIER**), `rag-va-llm-quyet-dinh-ky-thuat.md` §4–§6 (**RLQ**), `rag-luong-chunking-agentic.md`;
> - code trong hai bản chép `admin_workgpt_dev/workgpt_master_ragbot` (**wg**) và `ragbot` (**rb**).
>
> **Nhãn bằng chứng:**
> - **[code]**: tôi đã mở đúng dòng đó trong lượt này;
> - **[đo]**: tôi chạy lệnh trong lượt này, lệnh ở §7;
> - **[PT]**, **[K15]**, **[SLT]**: dẫn tài liệu đối chiếu, kèm loại nguồn mà tài liệu đó ghi;
> - **[grep]**: đếm bằng grep, lệnh ở §7.
>
> **Đường dẫn:** rb tính từ `ragbot/src/ragbot/`; wg tính từ `admin_workgpt_dev/workgpt_master_ragbot/src/modules/ragbot/`, trừ khi ghi `src/…`.
>
> **Không dùng web** trong lượt này. Mọi nguồn ngoài đều lấy qua K15 và ghi rõ là trích.

---

## 0. Kết luận

**Playbook dùng được làm khung ý tưởng. Không dùng được làm "kiến trúc đã kiểm chứng từ 2 repo".**

Hướng đi thì đúng, và khớp SLT: nạp dữ liệu trước, câu hỏi số đi SQL, copilot trước khi ra khách, LLM chỉ diễn đạt. Có bốn lỗi lớn:

1. **Phần lớn những thứ được gọi là "đã kiểm chứng" không có trong code của hai repo [grep].**
   - Cổng `SUM == Total`, `NEEDS_CONFIRMATION`, `parsed_total`, LlamaParse: 0 kết quả ở cả hai repo.
   - Report Builder, tool calculator, kiểm xung đột nguồn: cũng 0.
   - MCP: wg không có; rb chỉ có một stub đã comment hết, tự ghi "DEAD-CODE… NOT reachable" (`infrastructure/tools/mcp_tool_client.py:1-22`).
   - Jev/Kev: không repo nào gọi.
2. **Bốn file:line dẫn làm mẫu trỏ ra ngoài tệp, hoặc trỏ vào code khác hẳn mô tả [code].**
   - `find_dropped_numbers#L290-L335`: tệp chỉ có 258 dòng.
   - `classify_answer_numbers#L208-L320` và `detect_cross_row_misattribution#L365-L455`: tệp chỉ có 267 dòng.
   - `tool-executor.service.ts:212-239`: không có `action_dedup_log (bot_uid, target_key, action_type)`. Chỗ đó là `doc_email_log (bot_uid, email, sender_id)`, chỉ cho một tool.
3. **Ba "chốt chặn hậu kiểm" mà playbook bảo "chặn ngay lập tức" đều chỉ quan sát theo mặc định, và có điểm mù đã đo được [code, đo].**
   - Số dưới 4 chữ số không được xét: giá bịa "900k", "3tr", "1tr5" cho `n_numbers=0`.
   - Bộ dò cross-row không thấy thực thể tiếng Việt có dấu.
   - Kiểm scope là no-op vì danh sách cụm từ mặc định rỗng.
4. **Các ví dụ của chính playbook chạy ra kết quả sai [đo].**
   - "từ 500k đến 1tr5" ra trần **1.000.000**.
   - "trên 1000 lít" thành lọc giá ≥ 1.000đ.
   - "Xuất báo cáo quý 3" không khớp parser nào.
   - Ví dụ "40 lít hay 400 lít?" trượt chính dải định mức [0,15; 0,50] lít/km mà playbook đặt ra.

**Đếm:** 131 khẳng định (113 của playbook, 18 của Phần VIII).

| Phán quyết | Số |
|---|---|
| ĐÚNG | 13 |
| MỘT PHẦN | 42 |
| SAI | 30 |
| KHÔNG KIỂM ĐƯỢC | 6 |
| Ý KIẾN-HỢP LÝ | 23 |
| Ý KIẾN-GÂY HIỂU LẦM | 17 |

- Đúng rõ (ĐÚNG + Ý KIẾN-HỢP LÝ): 36/131, tức 27,5%.
- Sai hoặc dẫn sai (SAI + Ý KIẾN-GÂY HIỂU LẦM): 47/131, tức 35,9%.

Chi tiết số đếm ở §5, năm sửa quan trọng nhất ở §6.

---

## 1. Bảng khẳng định

Viết tắt phán quyết: **Đ** = ĐÚNG · **MP** = MỘT PHẦN · **S** = SAI · **KKĐ** = KHÔNG KIỂM ĐƯỢC · **Ý-HL** = Ý KIẾN-HỢP LÝ · **Ý-GHL** = Ý KIẾN-GÂY HIỂU LẦM.

Dòng = số dòng trong `ENTERPRISE_AI_PLAYBOOK.md`. Một hàng có thể gộp nhiều dòng cùng một khẳng định; `NTn` là nguyên tắc thứ n ở Chương 5.

### 1.1 Mở đầu và Chương 1: chuỗi công nghệ

| # | Dòng | Trích (≤25 từ) | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P1 | 4–5 | "tôi phải đánh vào ĐÂU TRƯỚC để ra tiền thật, số liệu chuẩn 100% mà không dính bẫy ảo giác" | Ý-GHL | "100%" không chứng minh được bằng phép đo hữu hạn: 0 lỗi trên 299 ca chấm mù chỉ cho cận ≤1% với tin cậy 95% [ĐTC dòng 141, 205] | "…số liệu truy được về code hoặc nguồn, có tỉ lệ lỗi đo được theo từng nhánh" |
| P2 | 4; 64–70 (cột "Video:"); 66; 68; 70 | "Video: Bài toán `4k` vs `4.000` lít dầu Zalo…", "Ví dụ MCP Calculator & API thời tiết Biên Hòa" | KKĐ | Không có bản chép lời video ở đâu trên máy [grep `RNU7WCBjyT0`: chỉ ra chính playbook]. Lượt này không xem video | Ghi mốc phút:giây cho từng dẫn chứng video, hoặc đính bản chép lời |
| P3 | 24 | "Sai lầm lớn nhất của 95% dự án AI thất bại là bắt một công nghệ làm sai chức năng vật lý" | Ý-GHL | Số 95% lấy từ MIT NANDA "The GenAI Divide" (07/2025), bìa ghi "Preliminary Findings": "95% of organizations are getting zero return" [K15 #7, đọc bằng pdftotext]. Nguyên nhân "sai chức năng vật lý" là của tác giả, không có trong nguồn | "Báo cáo sơ bộ MIT NANDA ghi 95% tổ chức chưa có lợi nhuận từ GenAI; một nguyên nhân hay gặp (ý kiến) là…" |
| P4 | 26–58 | Sơ đồ 4 tầng, router rẽ nhánh A/B/C, "Dây chuyền Lọc – Định tuyến – Lắp ráp – Phát ngôn – Hậu kiểm" | MP | Có rẽ nhánh, tốt hơn chuỗi thẳng mà SLT chê. Vẫn thiếu: tầng T0 (danh tính, tenant/ACL lọc trong từng nhánh, không fallback âm thầm, vết, công bố AI); chốt "đủ bằng chứng chưa"; người duyệt hành động rủi ro cao [SLT §0, §3] | Dùng sơ đồ "luồng hỏi / hành động" ở SLT §3 |
| P5 | 32–34; 64 | "Khớp tuyệt đối 100%" → "Kho Dữ Liệu Sạch"; "Lệch số (5% lỗi Parser)"; "đã qua đối soát toán học 100%" | S | Tổng không đổi khi hoán vị, nên hai dòng đổi số cho nhau vẫn qua. Phép nhân đều cũng giữ nguyên đẳng thức, nên mọi ô (kể cả Total) bị đọc lệch ×1.000 vẫn qua. K15 §6 đã chạy thử: cổng để lọt 2/3 lớp lỗi [K15 #39, đo]. Tỉ lệ 5% không có nguồn (P16) | "Khớp tổng + kiểm miền giá trị và đơn vị theo trường + đối chiếu định mức → vào kho; tự ghi chỉ khi đã đạt ≥299 ca chấm mù liên tiếp không lỗi cho loại báo cáo đó" |
| P6 | 34 | "Kho Dữ Liệu Sạch 3 Ngăn: SQL/Stats-Index · Vector HNSW + BM25 · Atomic Row-Header Chunks" | MP | Ba ngăn hợp lý. Thiếu phiên bản, ngày hiệu lực, ACL, trạng thái, đếm khớp chunk/vector/lexical (C0.2). Cả hai repo đều THIẾU C0.2 [PT §4] | Thêm "mọi ngăn có phiên bản, hiệu lực, ACL; truy hồi lọc trước theo các khoá đó" |
| P7 | 37 | "TẦNG 2: … Chạy mỗi câu hỏi ~5-25ms" | MP | `query_range_parser`: khoảng 94 µs mỗi câu trên máy này [đo]. Kev tự báo 18,1 ms (4B) và 24,0 ms (9B) trên H100, chỉ tính thời gian model; trên Apple M5 là 721 ms. Jev đo bởi bên thứ ba: p50 257 ms [K15 #56, repo và bên thứ ba tự báo] | "Luật: dưới 1 ms. Kev tự host trên H100: khoảng 20 ms thời gian model. Jev qua API: hàng trăm ms" |
| P8 | 39–40 | "Phán quyết Định tuyến (Calibrated Probabilities)"; "Thiếu tham số / Mơ hồ (prob < 0.90)" → hỏi lại | Ý-GHL | Kev hiệu chỉnh bằng một nhiệt độ duy nhất fit trên tập dev; Kev-9B vẫn đặt ≥0,9 vào đáp án sai ở 2,4% câu của nguồn mới [K15 #51, repo tự báo]. 0,90 chỉ đúng khi một câu sai đắt gấp 10 lần một lần chuyển người [ĐTC dòng 81, 145–147] | "τ = 1 − C_người/C_sai, đo trên tập hiệu chỉnh của chính tenant; ba vùng tự trả lời / hỏi lại / chuyển người; dải chết ≥ biên độ lật đã đo" |
| P9 | 41; 83; 178; NT5 | "Gọi thẳng Tool Phần mềm (Report Builder / ERP API) → Trả kết quả 100% KHÔNG QUA LLM" | Ý-HL | Khớp yếu tố 15/18 (GIỮ) của ĐTC: route template có 0 lời gọi model [K15 #58]. Nhưng "100%" ở đây là lặp lại được, chưa phải là đúng; tham số do model bóc phải qua validator [SLT §2]. Report Builder: 0 ở cả hai repo [grep] | "…kết quả lặp lại từng byte; tham số đi qua validator (thực thể có thật, thuộc quyền người hỏi)" |
| P10 | 45; 265 | "Nhánh A: Truy vấn thẳng bảng SQL Stats-Index (0% trộn dòng)" | MP | rb có stats index (`infrastructure/repositories/stats_index_repository.py`). Nhưng: (a) kết quả SQL vẫn đi qua LLM `generate` (`orchestration/nodes/routing.py:232-233`) [code], và comment `guard_output.py:434-436` ghi lại một lần rò HALLU trên câu stats [code]; (b) "500 ngàn" đọc thành 500, rơi dưới sàn nên bị loại khỏi stats (H14); (c) đường stats đi vòng ACL (H13) | "Nhánh A trả bằng template từ kết quả SQL; LLM không viết lại số" |
| P11 | 46 | "Vector HNSW + BM25 → RRF → Reranker + Safety-Net Top-2 & Cliff Filter" | Đ | Mô tả đúng pipeline rb: dense CTE và sparse CTE rồi fuse (`infrastructure/vector/pgvector_store.py:530-570`), cliff (`orchestration/nodes/rerank.py:277`), safety-net (`rerank.py:483-517`) [code]. Lỗi của chính pipeline này ở P27, P84 | — |
| P12 | 47; 68 | "Nhánh C (MCP Protocol): MCP Calculator / Weather API / Live DB Inventory"; "đầu cắm có JSON Schema và phân quyền chặt chẽ"; "Out: … chính xác 100%" | MP | MCP là giao thức gọi tool, không phải một nhánh logic [SLT §1]. Spec MCP có `inputSchema` cho tool [K15, trang Tools của spec]; phân quyền là việc của server bọc ngoài, không đến từ giao thức. Cả hai repo không có MCP chạy được [grep, code] | "Nhánh A gọi code, SQL hay tool (qua MCP hoặc gọi hàm); tool tự kiểm quyền theo principal" |
| P13 | 48; 213 | "Kiểm tra xung đột số liệu giữa các nguồn (Conflict Check)"; gắn nhãn `[CẢNH BÁO XUNG ĐỘT NGUỒN DỮ LIỆU]` vào Context | Ý-HL | Ý đúng: một nguồn sự thật (ĐTC yếu tố 5, GIỮ). Không repo nào có [grep 0]. Gắn nhãn vào context là để LLM tự xử lý; code nên tự quyết | "Code phát hiện hai nguồn lệch số → hỏi lại hoặc chuyển người, không đưa cả hai cho LLM. Hiện chưa repo nào làm" |
| P14 | 52; 69 | "LLM … (Temp = 0.0): Chỉ diễn đạt câu trả lời từ Context đã khóa 99.9%" | S | Temperature 0 vẫn cho 80/1.000 bản khác nhau (Thinking Machines, 10/09/2025). Anthropic gỡ `temperature` từ API version `2026-10-21` [K15 #68, đọc toàn văn qua báo cáo cục bộ]. 99,9% không có phép đo (P26) | "Ghim snapshot model và API version; lưu output nguyên văn; tính nhất quán nằm ở template và code kiểm" |
| P15 | 51, 53 | "LLM GENERATION + … HẬU KIỂM (<1ms)"; "Hậu kiểm Tất định bằng Code (0 token)" | MP | Tất định và 0 token: đúng, vì là regex và số học [code]. "<1ms": CHƯA ĐO cho ba hàm này (tôi chỉ đo parser). Mặc định chỉ quan sát, có điểm mù (P86–P88) | "…mặc định observe; bật block theo bot sau khi đã đo FP" |
| P16 | 64; 145; 277 | "kể cả `LlamaParse` cũng chỉ đạt ~95% trên bảng PDF không kẻ khung" | KKĐ | Docs Tables của LlamaParse không công bố con số nào; các benchmark cho từ 35% tới 96%, không bộ nào tách riêng bảng không viền [K15 #35, đọc toàn văn] | "Chưa có số đo độc lập cho bảng không viền; đo trên mẫu của chính doanh nghiệp, chấm từng ô" |
| P17 | 64 | Dẫn chứng `number_format.py`, `csv_chunker.py`, `vn_structural.py` | MP | Cả ba có thật [code]. `number_format`: "4 ngàn" → 4 và "1tr5" → 1.005.000 [đo]. `csv_chunker` ghép header với dòng (`:48`, `:331`, `:425`), nhưng trên đường worker chính header đã bị `_clean_document_text` xoá trước (H11) [PT] | Dẫn kèm lỗi đã biết, hoặc dẫn sau khi đã sửa |
| P18 | 65 | "phân loại `choice`, `noul`, `score` trong 1 forward pass (~25ms) mà không sinh văn bản tự do" | MP | "Không sinh chữ, chọn trong tập đóng": đúng [K15 #50]. "1 forward pass": với Qwen3.5/3.8 (Gated DeltaNet) mỗi câu hỏi chạy thành một hàng riêng [K15 #48]. "~25ms": xem P7 | Ghi rõ "Kev tự host" hay "Jev qua API" |
| P19 | 65 | "Out: Vector xác suất đã hiệu chuẩn ($\sum P = 1.0$)" | MP | Tổng bằng 1 là do softmax trên các phương án `choice`. Câu `noul` trả **một số** (`"noul": 0.93`), không phải một vector [K15 #55]. Về "hiệu chuẩn", xem P8 | "`choice` trả phân phối trên các phương án; `noul` trả một xác suất; hiệu chuẩn phải kiểm trên dữ liệu của mình" |
| P20 | 65 | "Repo `jaredpalmer/kev`: Pointer Head `/v1/systemone`" | Đ | `kev/model.py:209` có `self.q, self.k = nn.Linear(d, dp), …`; API khớp System One của TypeSafe [K15 #44, #47, đọc toàn văn bản clone @2074cc4] | — |
| P21 | 65 | "`query_range_parser.py` bắt tín hiệu số học/pháp lý với 0 token" | Đ | Thuần regex, không gọi model [code `shared/query_range_parser.py`]; khoảng 94 µs mỗi câu [đo] | — |
| P22 | 66; 204; R-699 | "Giải quyết 'vùng xám 95% tương đồng ngữ nghĩa'"; "bắt ngữ nghĩa tương đồng 95%" | Ý-GHL | Cosine 0,95 không có nghĩa là 95% đúng ý. vCache: hit đúng có độ tương đồng trung bình 0,84, hit sai 0,85 [K15 #18, #20] | Bỏ con số; viết "bắt diễn đạt khác nhau cùng nghĩa" |
| P23 | 66; NT4; R-699 | "Cấm dùng Vector Search để làm toán (lọc khoảng giá, đắt/rẻ nhất, đếm, cộng tổng)" | Ý-HL | Khớp SLT §1 (GIỮ) và ĐTC. rb đã đi theo: parser khoảng giá chuyển sang stats | — |
| P24 | 66 | "Không dùng Vector đơn lẻ: Phải kết hợp BM25 + Reranker + Safety-Net giữ Top-2 để không trượt số hiệu văn bản (`Điều 56`)" | Ý-HL | Hybrid và rerank: đúng hướng. Safety-net thì phải đi kèm cảnh báo: nó thêm lại top-2 dù dưới ngưỡng, nên vô hiệu cổng "biết im" (H10) | "…safety-net chỉ dùng khi đã có chốt 'đủ bằng chứng' riêng; ghi rõ đánh đổi" |
| P25 | 66 | Dẫn `retrieval_filter.py` (`_cliff_detect_filter`, `rerank_retrieval_safety_n = 2`) | MP | `_cliff_detect_filter` nằm ở `orchestration/retrieval_filter.py:94-163` [code]. `rerank_retrieval_safety_n` lại nằm ở `orchestration/nodes/rerank.py:483` với mặc định `DEFAULT_RERANK_RETRIEVAL_SAFETY_N = 2` (`shared/constants/_01_http_db_client_construction_.py:177`) [code] | Dẫn đúng hai tệp |
| P26 | 67; 199 | "Một gói ngữ cảnh … đã chuẩn xác 99.9%" | KKĐ | Không định nghĩa phép đo. Ngữ cảnh đúng vẫn chưa đủ: tóm tắt văn bản có sẵn vẫn bịa 7–13% (Vectara) [K15 #62] | "Đo: tỉ lệ câu mà chunk đáp án nằm trong ngữ cảnh (context recall) trên bộ câu thật" |
| P27 | 67 | "Không cắt bảng … mất dòng Header … kho nhỏ hoặc 2–3 văn bản ngắn, ưu tiên Full-Text / Parent Section" | Ý-HL | Khớp ý giữ khối nguyên. ĐTC yếu tố 16 (SỬA): chọn full-text bằng bốn biến đo trên chính model và tác vụ, không chỉ theo cỡ kho | Thêm "đo độ dài hiệu dụng trên model đang dùng trước khi chọn" |
| P28 | 67 | Dẫn `README.md#L234-L249` | Đ | Trên README hiện tại, "Trụ cột 3" ở dòng 235, mục 3.1 ở 237–244, mục 3.2 bắt đầu ở 245 [code] | — |
| P29 | 68 | "Cấm để LLM tự tính `1 + 1`… Mọi phép tính … bắt buộc phải gọi qua MCP Tool hoặc hàm code" | Ý-HL | Vế "hoặc hàm code" là đúng ý: code giữ số [ĐTC]. Ví dụ tốt trong wg: call-qc tính điểm tổng bằng code (`call-qc.util.ts:426-583`) [PT §7 #2] | — |
| P30 | 68 | Dẫn chứng MCP: `assist-agent-api.controller.ts` & `tool-executor.service.ts` | S | `assist-agent-api.controller.ts:1-9` là màn quản trị khoá Agent API (bật/tắt, thu hồi key, log) [code]. `tool-executor.service.ts:87-97` là bộ dispatch tool nội bộ, trong đó có `bankfeeds_payment` nhận `amount` do LLM điền (`:94`, H1) [code]. wg: 0 MCP [grep] | Bỏ dẫn chứng; ghi "chưa repo nào có MCP" |
| P31 | 69 | "Không tin lời hứa gọi tool của LLM (phải có Sidecar + `ON CONFLICT DO NOTHING`)" | Ý-HL | Ý đúng; comment trong code ghi đúng hiện tượng (`chat.service.ts:1086`) [code]. Cơ chế chống trùng được dẫn thì sai (P93) | Giữ ý, thay mẫu chống trùng |
| P32 | 69 | "Không trả câu trả lời thẳng cho khách nếu chưa qua `Numeric Fidelity Check`" | Ý-HL | Ý đúng. Nhưng rb đang trái ý này: numeric mặc định observe (`shared/constants/_14_anti_abuse_ip_rate_limit_hon.py:358`) [code]; SSE đẩy token trước khi guard chạy (M28) [PT] | Thêm "kể cả đường stream" |
| P33 | 69 | Dẫn `chat.service.ts#L1060-L1200`, `numeric_fidelity.py`, `claim_fidelity.py` | MP | Sidecar có ở `:1056-1165` [code]. Hai tệp fidelity tự ghi "OBSERVE-ONLY" (`numeric_fidelity.py:1`, `claim_fidelity.py:22`) [code] | Dẫn kèm "observe" |
| P34 | 70; 247; NT10; R-703, R-723 | "Cấm làm bước này đầu tiên!… chỉ tạo ra một model học thuộc lòng dữ liệu rác" | Ý-HL | Khớp SLT (GIỮ làm T2) và ĐTC lộ trình pha 4 | Thêm cảnh báo giấy phép YOLO AGPL-3.0 [SLT §1] |
| P35 | 70 | "**Tinker** (*Thinking Machines Lab*)" | Đ | "Announcing Tinker" 01/10/2025 [K15 #72, đọc toàn văn] | — |

### 1.2 Chương 2: ma trận 4 nhóm và bộ câu hỏi 48 giờ

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P36 | 76 | "hãy dùng **Ma trận Sàng lọc 2 Trục** dưới đây" | S | Bảng ở dòng 80–85 là 4 nhóm xếp theo hàng, không có trục nào được định nghĩa | Hoặc bỏ chữ "2 trục", hoặc vẽ trục thật: ví dụ "chi phí một lỗi" × "độ đo được của đầu ra" |
| P37 | 82 | "NHÓM A: Nhập liệu & Đối soát Dữ liệu Phi cấu trúc … (Mỏ vàng số 1 để làm TRƯỚC)" | Ý-HL | Khớp SLT §2 (ưu tiên 1, GIỮ): rủi ro thấp, ra giá trị sớm | — |
| P38 | 82 | "`SLM Extractor` / `LlamaParse` + `number_format.py` + `SUM == Total` + Hàng đợi duyệt 5% ca lỗi" | MP | Thiếu: validator theo trường, đơn vị, định mức, golden set cho từng loại báo cáo [SLT §2]. "5%" không có nguồn. `number_format.parse_money_vn` chỉ cho tiền: trả số nguyên VND, nên "4,5 lít" → 4 [đo] | "…+ bộ chuẩn hoá theo đơn vị của trường (tiền, lít, km); tỉ lệ ra hàng đợi đo trên mẫu thật" |
| P39 | 82–84; 103; 151; 185; 221 | "LÀM NGAY LẬP TỨC (Tuần 1–3)"; "Tuần 4–6"; "Tháng 2–3"; "Tháng 4–6" | Ý-GHL | Không có cơ sở cho các mốc. Lộ trình bỏ qua pha 0 (golden set, nhánh nền) và pha 1 (T0) mà ĐTC và TIER bắt chạy trước [SLT §3; ĐTC dòng 171–182] | "Pha 0–1 trước (đo nền, quyền, kho có phiên bản); mốc thời gian đặt sau khi có số nền" |
| P40 | 82 | "Cắt giảm 80–90% công nhập tay" | KKĐ | Không có nguồn, không có phép đo | "Đo: số phút nhập tay mỗi phiếu trước và sau, trên ít nhất 2 tuần" |
| P41 | 82 | "tạo ngay kho SQL sạch 100% và không bao giờ sợ AI bịa số vì có cổng toán học chặn cứng" | S | Như P5: cổng để lọt lệch ×1.000 và hoán đổi dòng [K15 §6, đo] | Bỏ "100%" và "không bao giờ" |
| P42 | 83 | "NHÓM B: … *'Xuất báo cáo quý 3'*, *'Kiểm tra giá/tồn kho mã X'*, *'Đơn hàng SĐT 09xx tới đâu rồi?'*" | Ý-HL | Nhận diện đúng loại việc [SLT §2, ưu tiên 2] | — |
| P43 | 83; R-714 | "`Deterministic Router` (`Jev / Kev` `/v1/systemone` hoặc `query_range_parser.py`)" cho các câu trên | S | Chạy thật: `parse_range_query`, `parse_list_query`, `parse_price_of_entity_query` đều trả `None` cho "Xuất báo cáo quý 3" và "Đơn hàng SĐT 0901234567 tới đâu rồi" [đo]. Parser này chỉ hiểu khoảng giá, cực trị giá, liệt kê/đếm danh mục, giá của một thực thể (docstring `:1-13`). Jev/Kev không tất định (P71) | "Luật intent tất định (từ khoá + mẫu tham số), rồi encoder fine-tune; Jev/Kev chỉ khi giảm ≥30% lỗi so với cả hai" [SLT §1] |
| P44 | 84 | "Triển khai chế độ Trợ lý cho nhân viên nội bộ (`Assist Mode`) duyệt trước" | Ý-HL | Khớp SLT §2 (ưu tiên 3) và ĐTC yếu tố 23 (GIỮ) | — |
| P45 | 84 | "khi tỷ lệ `HALLU = 0` và `Coverage >= 95%` mới mở cho bot tự trả lời khách" | MP | Đo hai chiều là đúng. "HALLU = 0" cần cỡ mẫu: 299 ca không lỗi, hoặc 473 ca nếu có 1 lỗi, cho mỗi nhánh [ĐTC dòng 141]. Điều kiện này mâu thuẫn với dòng 196 ("≥95% gửi không sửa") và README dòng 721 ("tỷ lệ duyệt ≥95%") | Dùng **một** cổng: "≥299 ca chấm mù liên tiếp không lỗi cho nhánh đó, và coverage ≥ mục tiêu, đo ≥3 lượt" |
| P46 | 85 | "NHÓM D: … *'Hãy nối AI vào seluruh DB…'* … TỪ CHỐI HOẶC DỪNG LẠI" | Ý-HL | Khớp ĐTC yếu tố 5 (một nguồn sự thật, GIỮ). Lỗi chữ: "seluruh" là tiếng Indonesia | Sửa "seluruh" thành "toàn bộ" |
| P47 | 85 | Dẫn `README.md#L158-L161` cho "Dọn dẹp Database & SSoT" | MP | Trên README hiện tại (723 dòng), dòng 156–159 là cổng đối soát; mục "Nhiều phiên bản báo cáo & Database đầy bảng rác" bắt đầu ở dòng 161 [code]. Dải 158–161 chủ yếu trúng đoạn cổng đối soát. README đổi sau khi playbook được viết | Dẫn theo tên mục, không theo số dòng |
| P48 | 89–93 | "Bộ câu hỏi Kiểm toán 48 Giờ … hỏi đúng 3 câu này" | Ý-HL | Ba câu dùng được để khám phá việc. Nhưng thiếu: ai là chủ dữ liệu (nguồn sự thật); một lỗi tốn bao nhiêu so với một lần chuyển người; có đo được đúng sai không (golden set); ai được xem gì; rủi ro pháp lý. Câu 1 xếp "chấm QC ghi âm" vào nhập liệu, trong khi Chương 4 xếp vào phân tích. "48 giờ" không có cơ sở | Thêm 3 câu: "ai giữ bản đúng?", "sai một lần mất bao nhiêu?", "lấy 30 ca thật ở đâu để chấm?" |
| P49 | 93 | "báo giá sai … → Đây chính là điểm đặt `Context Builder (Hybrid RAG) + Numeric Fidelity Guard`" | Ý-GHL | Trái nguyên tắc 4 của chính playbook: câu hỏi về giá phải đi SQL/stats, không đi RAG | "Báo giá sai → nhánh A (bảng giá SQL, template); trích quy định sai → nhánh B" |

### 1.3 Chương 3, Giai đoạn 1: nạp dữ liệu

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P50 | 103 | "Rủi ro thấp nhất, ROI tức thì" | Ý-HL | SLT §2: "Rủi ro thấp, ra giá trị sớm". "Tức thì" chưa đo | "Rủi ro thấp, ra giá trị sớm" |
| P51 | 123 | `"4k" -> 4000 \| "1tr499" -> 1499000 \| "4.000" -> 4000` | Đ | `parse_money_vn`: "4k" → 4000, "1tr499" → 1499000, "4.000" → 4000 [đo] | — |
| P52 | 125 | "3 chốt chặn: SUM(rows) == parsed_total; 0 < fuel <= dung_tich_bon (400L); fuel / km trong [0.15, 0.50]" | Ý-HL | Đúng dạng "validator theo trường + định mức" [SLT §1]. Các con số không có nguồn: 0,15–0,50 lít/km (15–50 lít/100 km) chỉ hợp với xe tải | "Định mức lấy từ bảng theo loại xe, không ghi cứng" |
| P53 | 126–128 | "Vượt qua 100% chốt chặn → Ghi thẳng vào bảng SQL chính thức (status = VERIFIED)"; "✅ Đã ghi nhận chuẩn xác!" | Ý-GHL | Qua cổng không có nghĩa là đúng (P5). Muốn tự ghi thì cần ≥299 ca chấm mù liên tiếp cho mỗi loại báo cáo [SLT §1] | "…ghi với status `PASSED_CHECKS`; lấy mẫu kiểm định kỳ" |
| P54 | 129–131 | "⚠️ Bạn nhập 4k (4.000 lít) vượt dung tích bồn xe. Ý bạn là 40 lít hay 400 lít?" | S | Tự mâu thuẫn. Với 320 km, 40 lít là 0,125 lít/km và 400 lít là 1,25 lít/km; cả hai đều trượt dải [0,15; 0,50] của chính dòng 125. Hơn nữa "4k" trong chat tiếng Việt thường là 4.000 **đồng**: đây là nhập nhằng về đơn vị, không phải về độ lớn | Đổi ví dụ cho khớp dải; thêm nhánh "4k là tiền hay lít?" |
| P55 | 136–137 | "cấm bảo AI tự nhân `4k` thành `4000`. Hãy bắt AI trả về chuỗi nguyên gốc `fuel_raw: "4k"`" | Ý-HL | Đúng ý "model bóc, code quy đổi" [ĐTC] | — |
| P56 | 137 | "`structured_extract` trong workgpt_master_ragbot (09-ai-flow-authoring-guide.md)" | MP | Node có thật (doc §7.14, dòng 337–341). Executor chỉ `JSON.parse` với `strict: false` (`pipeline/executors/structured-extract.executor.ts:76, 85`), không có bước quy đổi hay validator [code] | "wg có node bóc theo schema; bước quy đổi bằng code và validator chưa có" |
| P57 | 138 | "đưa `fuel_raw` qua hàm code tất định `parse_money_vn` / `_normalize_literal` (number_format.py#L97-L234)" | MP | Thực tế `_normalize_literal` ở `:94-138`, `parse_money_vn` ở `:156-199` [code]. Hàm cho tiền, trả số nguyên VND, nên số lít thập phân bị làm tròn: "4,5 lít" → 4 [đo]. Lỗi "ngàn": "4 ngàn" → 4 (bảng gập dấu `:59-63` thiếu `à`) [đo] | "Dùng bộ chuẩn hoá theo đơn vị; với tiền dùng `parse_money_vn` sau khi sửa 'ngàn'" |
| P58 | 139 | "`"4.000"` có đúng 3 chữ số sau dấu chấm → 4000 … `"4.5k"` → 4500" | Đ | `_normalize_literal:132-138` [code]; "4.5k" → 4500 [đo] | — |
| P59 | 140 | "Chặn sàn/trần bằng `_guard(…)` để … timestamp 13 chữ số không bao giờ lọt vào cột số lượng/giá tiền" | MP | `_guard` có ở `:141-153` [code], nhưng chỉ chặn khi bên gọi truyền ngưỡng. Phía hỏi truyền `min_value=0` và không truyền trần (`query_range_parser.py:78`) [code]. Gọi mặc định với "2025122435548" ra 2025122435548 [đo] | "…khi bên gọi truyền sàn/trần (phía nạp có truyền; phía hỏi thì không)" |
| P60 | 141–145; 264; NT3 | "5% số file bị parse lỗi … sẽ luôn có tổng khác `Total` và bị chặn lại 100% … dữ liệu … đạt độ chính xác 100%" | S | Như P5. Đo "độ chính xác 100%" bằng chính cổng đó là phép đo vòng tròn [K15 #86] | "Cổng chặn được ca mất dòng; ca lệch đơn vị và ca hoán đổi dòng cần thêm kiểm miền giá trị và lấy mẫu chấm tay" |
| P61 | 147 | "mỗi dòng phải được đóng gói kèm dòng tiêu đề cột (`f"{doc_header}\n{row}"` như csv_chunker.py)" | MP | Code là `f"{header}\n{row}"` (`shared/chunking/csv_chunker.py:48, 331, 425`) [code]. Trên đường `/documents/create` → worker, header bị `_clean_document_text` xoá trước khi tới chunker (`DS/text_processing.py:96-101`, H11) [PT] | Dẫn kèm H11 |
| P62 | 147 | "chạy hàm `find_dropped_numbers` (#L290-L335) để đảm bảo không một con số ≥4 chữ số nào … bị rơi rớt" | S | Dòng 290–335 nằm ngoài tệp (258 dòng); hàm thật ở `:224-255` [code]. Hàm tự ghi "OBSERVE-only" (`:234`): chỉ báo, không chặn. Phép kiểm chạy sau bước làm sạch nên không thấy header bị xoá (H11). Ngưỡng 4 chữ số thì đúng (`DEFAULT_NUMERIC_COVERAGE_MIN_DIGITS = 4`, `_00_app_env_taxonomy.py:73`) [code] | "…để **phát hiện** số bị rơi, so với text **trước** bước làm sạch; có số rơi thì tài liệu FAILED" |

### 1.4 Chương 3, Giai đoạn 2: router

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P63 | 153 | "hỏi bằng ngôn ngữ tự nhiên 100 lần thì cả 100 lần đều ra đúng con số đó" | Ý-GHL | Chỉ đường không sinh chữ (template, SQL/API) mới giống từng byte; đường phân loại vẫn lật nhãn ở vùng sát ngưỡng [K15 #41] | "…100 lần cùng con số khi đi đường template; đường phân loại có vùng hỏi lại" |
| P64 | 156 | "phải đi qua **2 lớp Router Tất Định**" | MP | Lớp 2A tất định thật (P65). Lớp 2B (Jev/Kev) thì không (P71) | "Lớp 1 luật tất định; lớp 2 model đã hiệu chỉnh, có ba vùng" |
| P65 | 158 | "Lớp Router 2A: … (`0 token`, `< 1 ms`)" | Đ | Khoảng 94 µs mỗi câu cho `parse_range_query` + `parse_list_query` trên 14 câu × 2.000 lượt, máy này [đo] | — |
| P66 | 161–164 | `parse_range_query`, superlative, `parse_list_query`, `parse_price_of_entity_query` | Đ | `:189`, `:270-284` (cực trị nằm trong `parse_range_query`), `:296`, `:373` [code] | — |
| P67 | 161–162 | ví dụ *"trên 1000 lít"*, *"tiêu thụ nhiều nhất"* | S | "trên 1000 lít" → `price_min=1000` (hiểu là 1.000đ); "tiêu thụ nhiều nhất" → `None` [đo]. Parser chỉ hiểu giá | Bỏ ví dụ lít; ghi "parser này chỉ cho giá; đại lượng khác cần parser riêng" |
| P68 | 161 | ví dụ *"từ 500k đến 1tr5"* | S | Ra `price_max=1000000` [đo]: regex khoảng chỉ bắt "1tr", bỏ "5". Gọi `parse_money_vn("1tr5")` riêng ra 1.005.000 [đo], trong khi cách nói thường ngày là 1,5 triệu. Không test nào phủ "1tr5" [grep] | Báo thành lỗi, kèm test âm |
| P69 | 165–168 | "3 chốt chặn chống bắt nhầm tiếng Việt … (query_range_parser.py:72-180)" | MP | Ba chốt có thật nhưng ở chỗ khác: hằng ở `:178-186`, chốt "bao nhiêu + đơn vị" ở `:317-338`, áp chốt ở `_find_money_after_token:553-585` [code]. Chốt gạch chéo và sàn số trần chỉ áp cho nhánh "dưới/trên X". Nhánh "từ X đến Y" và "khoảng X" không có sàn: "phòng cho từ 3 đến 5 người giá sao" → dải giá 3..5 [đo] (M32) | Dẫn đúng dòng; nêu M32 |
| P70 | 171 | "`kev` (dựa trên Qwen3.5 0.8B–4B gắn **Pointer Head** thay vì LM Head)" | MP | Kev 1.0 có 0.8B, 4B, 9B trên Qwen3.5-Base, thêm 27B trên Qwen3.8 [K15 #45]. Pointer head: đúng [K15 #47] | "0.8B–9B (và 27B)" |
| P71 | 172–173 | "Tại sao `kev` biến Non-deterministic thành Deterministic? Nó không sinh chữ…" | S | Chủ máy đo Jev: cùng một câu, xác suất dao động 0,43–0,53, cắt qua ngưỡng 0,5; lật 3/132 câu [RLQ §5]. "Đóng" thì đúng, "tất định" thì sai [K15 #49]. Kev tự host: CHƯA ĐO | "Kev/Jev chọn trong tập đóng (không bịa nhãn), nhưng xác suất vẫn dao động; phần tất định nằm ở code bọc quanh model" [RLQ §5] |
| P72 | 176–181 | Bảng: `has_required_params.true >= 0.92`; `.false > 0.20`; `max(prob) < 0.85`; `knowledge_synthesis_rag ≥ 0.90` | S | (a) Không có nguồn cho ngưỡng nào. (b) Có vùng trống: `true` trong [0,80; 0,92) không có luật nào; `max(prob)` trong [0,85; 0,90) với nhánh RAG cũng không. (c) Sai dạng dữ liệu: `noul` trả một số, không có `.true`/`.false`; kết quả nằm trong `answers` [K15 #55]. (d) Mâu thuẫn với NT6 (≤0,90) và README dòng 715–716 (≥0,92 / <0,90) | Thay bảng bằng ba vùng có τ suy từ chi phí, phủ kín [0; 1], dùng đúng dạng của Kev |

### 1.5 Chương 3, Giai đoạn 3: copilot và Context Builder

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P73 | 190–191 | "Trong `assist.service.ts` … Assist Mode: Khi khách hàng nhắn tin hỏi trên Zalo/Messenger, bot **chưa gửi thẳng câu trả lời cho khách**" | MP | `assist.service.ts:1-8` là lõi AI cho panel "AI Assist" của nhân viên (summary, suggestions, rewrite, translate, faq), do api.workgpt gọi [code]. Tệp này không giữ câu trả lời của bot; luồng chat của wg tự gửi, và không có chế độ chờ duyệt (grep `copilot\|draft\|duyệt` trong `chat.service.ts` ra 0 chỗ liên quan) [code]. Bot có bị tắt khi dùng Assist không là việc ở api.workgpt: KKĐ từ repo này | "wg có panel gợi ý cho nhân viên; muốn chạy đúng chế độ copilot thì phải tắt tự trả lời của bot cho kênh đó" |
| P74 | 192 | "soạn sẵn Bản nháp câu trả lời + Các đoạn tài liệu trích dẫn + Nút hành động gợi ý" | MP | Có gợi ý, có `next_actions` [code `:30`, `:261-310`]. Nguồn chỉ được đính khi model **tự khai** `uses_kb` (`:295-304`); confidence do model tự chấm (`:303`); temperature 0,6/0,9 (`:285`). KB lọc 0,35 trên điểm lai cosine cộng thưởng từ khoá, tức sai thang (H7) [PT] | "…nguồn phải được code kiểm là chuỗi con của chunk, không theo lời model tự khai" |
| P75 | 193–196 | "chỉ mất **2 giây**"; "nhanh gấp 4 lần"; "đạt ≥ 95%" | KKĐ | Không có nguồn hay phép đo nào | Ghi "chưa đo", kèm cách đo |
| P76 | 196 | "rủi ro bot nói sai với khách hàng bằng **0%**. Khi … 'Gửi ngay không cần sửa' đạt ≥95%, bạn mới bật chế độ tự động" | Ý-GHL | Người duyệt không phải kiểm độc lập (thiên vị tự động hoá) [ĐTC yếu tố 23]. 95% "gửi không sửa" nghĩa là tới 5% cần sửa, còn xa cổng 299 ca. Mâu thuẫn với P45 | Dùng cổng ở P45; đo tỉ lệ sửa trên mẫu do người thứ hai chấm mù |
| P77 | 195 | "hành động sửa này chính là dữ liệu vàng" | Ý-HL | Đúng ý vòng đo trên lưu lượng thật [RLQ §2: `info_gap`]. Có lưu bản sửa không là việc ở api.workgpt: KKĐ từ repo | — |
| P78 | 201–202 | vn_structural: Chương/Phần → H1, Mục → H2, Điều → H3; đồng bộ La Mã ở cả tài liệu lẫn câu hỏi | Đ | `promote_vn_hierarchical_headings:288-331`; `_VN_CHAPTER_RE` gồm cả Chương và Phần (`:95-98`); câu hỏi được chuẩn hoá ở `orchestration/nodes/condense_question.py:50, 103` [code]. Vế "Khoản nằm chung Điều" phụ thuộc chunker, không nằm trong tệp này | — |
| P79 | 204 | "BM25 tách từ tiếng Việt (`underthesea` + `tsvector` … `LIKE '%Điều 56.%'`)" | MP | Mẫu LIKE có thật (`build_vn_structural_like_clauses:262-285`) [code]. Phải tách số hiệu văn bản ra trước khi tách từ, nếu không underthesea cắt vụn "59/2020/QH14" [SLT §1]. "95%": xem P22 | Thêm bước giữ nguyên số hiệu |
| P80 | 205 | "phải giữ nguyên `ORDER BY embedding <=> $1::vector LIMIT $2` … RRF Fusion phải thực hiện ở tầng code ứng dụng" | MP | Ý chính đúng: wg đặt biểu thức lai vào ORDER BY (`prisma/ragbot-prisma.service.ts:145-158`) [code], nên mất HNSW (M14; EXPLAIN trên DB thật: CHƯA ĐO). Vế "phải ở tầng code" nói quá: rb gộp RRF ngay trong SQL, ở CTE ngoài, còn CTE dense vẫn giữ `ORDER BY … <=> … LIMIT` (`pgvector_store.py:530-570`) [code]. Cách này hợp lệ | "…không đưa biểu thức lai vào ORDER BY của nhánh ANN; gộp ở CTE ngoài hoặc ở app đều được; kiểm bằng EXPLAIN" |
| P81 | 207 | "đo … `P10` trên 50–75 câu … tránh đặt ngưỡng cảm tính `0.40` làm rớt 80% câu trả lời đúng (15-O-anti-hallu-tuning.md)" | MP | Nguồn là tài liệu của repo, `docs/master/15-O-anti-hallu-tuning.md:86-91`: Jina v3, 75 câu × 3 lượt, P10 = 0,135, "Threshold 0.4 → giữ 9-25% câu". Playbook đổi thành "rớt 80% câu **đúng**" [code]. Số đo trên Jina, trong khi stack hiện tại là zerank-2 (`:4`) với sàn 0,2 (`_01_…:162`). Với chiến lược mặc định `cliff`, `min_score` không được dùng (`rerank.py:254`) [code]. Lấy P10 làm ngưỡng thì theo định nghĩa sẽ từ chối khoảng 10% mọi câu; đó không phải ngưỡng suy từ chi phí [ĐTC dòng 145] | "Ngưỡng từ bộ câu có nhãn 'có đáp án / không có đáp án', theo thang điểm của đúng reranker đang chạy" |
| P82 | 208 | "Luôn giữ lại Top-2 … (`rerank_retrieval_safety_n = 2`) và … `_cliff_detect_filter` với `min_keep = 3`, `force_min_keep = True` (retrieval_filter.py:94-163)" | MP | Giá trị đúng: `min_keep=3` (`_01_…:170`), `force_min_keep=True` (`retrieval_filter.py:100`), safety 2 (`_01_…:177`) [code]. Nhưng "luôn giữ" là chính cơ chế làm sự cố reranker biến thành ngữ cảnh 1 chunk (`retrieval_filter.py:126-134`). Safety-net thêm lại top-2 với điểm được nâng lên (`rerank.py:498-506`), nên vô hiệu cổng ngưỡng (H10) [code, PT] | "Safety-net giúp recall nhưng tắt 'biết im'; chỉ bật khi có chốt đủ bằng chứng riêng (`missingSections`: 0/94 chặn oan, 18/18 đột biến bị bắt [RLQ §4])" |
| P83 | 209 | "bật cơ chế khoan dung `_remap_grade_for_intent` (nâng các chunk lẻ từ `irrelevant` lên `ambiguous`)" | MP | Có ở `retrieval_filter.py:46-80` [code]. Docstring dựa vào "grounding_check guardrail" phía sau để giữ HALLU=0; ở rb guardrail này observe và fail-open (H9) [PT] | "Chỉ bật khi lớp kiểm cuối đã ở chế độ block" |
| P84 | 215 | "`classify_answer_numbers` (#L208-L320): mọi con số … nằm trong Context hoặc bằng tổng/hiệu … của 2 số trong Context. Phát hiện số bịa → chặn ngay lập tức!" | S | (a) Dòng 208–320 nằm ngoài tệp (267 dòng); hàm thật ở `:98-173`. (b) Không xét "mọi con số": số dưới 4 chữ số bị bỏ qua, nên "Giá chỉ 900k / 3tr / 1tr5" cho `n_numbers=0` [đo]. (c) Phép cộng chỉ lấy từ các số đã có trong **câu trả lời** (`:135-161`): "Tổng 2.500.000" với context có 500.000 và 2.000.000 bị gắn unsupported [đo]. (d) Không chặn: `DEFAULT_NUMERIC_FIDELITY_ACTION = observe` (`_14_…:358`); module tự ghi "NEVER touches the answer" (`:16-18`) [code]. (e) Lịch sử hội thoại được tính làm nguồn (`guard_output.py:198`, M30) | Mô tả đúng bốn giới hạn; bật block sau khi đo FP (repo tự ghi "gate-set FP 0/84", `guard_output.py:219`: lời khai, chưa tái lập) |
| P85 | 216 | "`detect_cross_row_misattribution` (#L365-L455): … trong cùng یک câu/dòng…" | S | Dòng 365–455 ngoài tệp; hàm thật ở `:183-264`. Token so dòng là regex ASCII `[a-z0-9/]` (`:176`): "Dịch vụ Tẩy da chết giá 2.000.000" (giá của dòng khác) → 0 cờ; cùng kịch bản với mã ASCII → 1 cờ [đo] (M33). Chữ "یک" là tiếng Ba Tư | Nêu rõ "chỉ bắt mã ASCII"; sửa regex; sửa chữ |
| P86 | 217 | "`detect_scope_overextension`: Kiểm tra xem khi LLM dùng từ khẳng định phạm vi…" | S | `DEFAULT_CLAIM_FIDELITY_SCOPE_PHRASES = ()` (`_14_…:391`), nên hàm trả rỗng ngay (`claim_fidelity.py:74-75`); action mặc định observe (`_14_…:394`) [code] | "Có khung; mặc định không làm gì tới khi nạp danh sách cụm từ; chỉ quan sát" |

### 1.6 Chương 3, Giai đoạn 4: sidecar, self-review, fine-tune

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P87 | 226 | "Bài học xương máu từ `workgpt_master_ragbot` (chat.service.ts#L1060-L1200)" | Đ | Ba sidecar ở `:1056-1165` [code] | — |
| P88 | 227 | "các model vừa và nhỏ (`gpt-4.1-mini`, `qwen`, `claude-haiku`) rất hay mắc lỗi 'Hứa suông'" | MP | Comment ở `chat.service.ts:1086` ghi "model nhỏ hay nói 'đã gửi' mà không gọi" [code]. Không có tần suất, không gắn với tên model nào | "Đã gặp ở model nhỏ (comment trong code, chưa đo tần suất)" |
| P89 | 230 | "`captureContactDeterministic`: Quét regex SĐT/email trong tin nhắn khách → tự động lưu hồ sơ và bắn về CRM" | MP | Đúng như mô tả (`:1056-1093`) [code]. Nhưng regex bắt cả SĐT của người thứ ba ("số của vợ em là…"), nên hành động thật chạy trên người chưa đồng ý (M5) [PT] | Thêm bước xác nhận với khách trước khi đẩy CRM hoặc mời Zalo |
| P90 | 231 | "`sendDocEmailDeterministic`: Thấy khách để lại email + hội thoại có từ khóa xin tài liệu/báo giá → tự động … gửi mail" | S | Không có bước kiểm từ khoá: hễ tin khách có email và bot có gắn tool `gui_tai_lieu_email` là gửi (`:1088`, `:1095-1118`) [code] | Mô tả đúng điều kiện; cân nhắc thêm xác nhận |
| P91 | 232 | "`maybeZaloHandoffDeterministic`: Thấy SĐT + tín hiệu chuyển Zalo → tự động bắn lệnh kết bạn Zalo" | MP | Đúng (`:1124-1165`) [code]. Regex chạy trên cả **câu của bot** (`:1128`); kiểm-rồi-làm không nguyên tử (`:1141-1143`), nên có thể mời 2 lần (M5) | Nêu điểm yếu |
| P92 | 233 | "`Payment QR Enforcer`: … code tự động xóa mọi link QR trần/bịa trong lời bot và đính kèm mảng `images: [qrUrl]`" | MP | Nằm ở `:767-793`, không ở 1060–1200 [code]. Chỉ chạy khi tool đã trả ảnh, gán `result.image` (một chuỗi), và chỉ gỡ URL chứa `/pay/qr/`. Link QR giả ở domain khác không bị gỡ; mọi URL ảnh khác do LLM viết vẫn tới khách (D5, [mới nghi] ở PT) | "…gỡ URL `/pay/qr/` của chính hệ; chưa chặn ảnh hay link domain lạ" |
| P93 | 234–236; NT8; R-702; R-721 | "`INSERT INTO action_dedup_log (bot_uid, target_key, action_type) … ON CONFLICT DO NOTHING RETURNING id` ngay ở cửa hàm `ToolExecutor.execute()` … đúng 1 lần duy nhất!" | S | (a) Không có bảng `action_dedup_log`. Code là `INSERT INTO doc_email_log (bot_uid, email, sender_id) … ON CONFLICT (bot_uid, email) DO NOTHING` (`tool-executor.service.ts:221-224`). (b) Chỉ cho `gui_tai_lieu_email` (`:217`), không phải mọi hành động. Zalo dùng `ON CONFLICT … DO UPDATE` sau khi đã gửi (`:127-132`); bankfeeds không có chống trùng. (c) Claim trước, gửi sau; gửi lỗi thì chỉ đặt `status='failed'` mà giữ dòng (`:233-236`), nên mọi lần sau đều trả "đã gửi" (`:225-231`). Đây là **at-most-once** (0 hoặc 1 lần), không phải "đúng 1 lần". (d) Mới phát hiện: nhánh này `return` ở `:237`, trước cổng hạn mức `consumeForTool` (`:241-248`), nên tool email tài liệu không bị đo hạn mức. Tool này có thuộc tiện ích trả phí không: CHƯA ĐO [code] | "Mỗi hành động có máy trạng thái `claimed → sent` hoặc `failed → nhả claim → thử lại có trần`; khoá theo (bot, người nhận, loại hành động, phiên bản nội dung). Mẫu đúng có sẵn: `portal-payment.service.ts:77-200` (claim rồi nhả claim khi lỗi) [PT §7 #1]" |
| P94 | 239–240 | "Mỗi đêm lúc 02:00 sáng, … gom các cuộc hội thoại trong 24h qua có dấu hiệu bất thường" | S | Lịch là `'30 5 * * *'`, tức 5:30 sáng (`src/cron/cron.manager.ts:131-135`) [code]. Không lọc "bất thường": lấy tối đa 12 hội thoại mới nhất mỗi bot (`self-review.service.ts:25`) cho LLM chấm theo rubric; có phát hiện khách rơi (`:5-6`). Chỉ chạy cho bot bật addon `tu_cai_tien` (`:4`) [code] | "5:30 sáng, ≤12 hội thoại/bot, LLM chấm rubric" |
| P95 | 241–243 | "2 nhóm Ticket: `[KINH DOANH / DATA]` … `[HỆ THỐNG / ROUTER]`" | MP | Nhãn thật là `[KINH DOANH]` cho đề xuất loại `tai_lieu`, và `[HỆ THỐNG]` cho tool/prompt/khác (`:54`) [code]. Code không tách "Router/Retrieval". Đề xuất được đẩy sang devsheet ngoài (`:41`), tức dữ liệu ra bên thứ ba; job báo `ok:true` dù có bot lỗi; tệp JSON chứa trích hội thoại khách nằm dưới `/var/www/html/…` (`:24`, L13; có bị phục vụ công khai không: CHƯA ĐO) [code, PT] | Mô tả đúng nhãn; thêm hai rủi ro dữ liệu |
| P96 | 244 | "Bot chỉ tạo Ticket đề xuất, tuyệt đối không tự động sửa `system_prompt`" | Đ | "mọi đề xuất CHỜ ADMIN DUYỆT, bot không tự sửa mình" (`self-review.service.ts:10`) [code] | — |
| P97 | 247 | Dẫn `README.md#L259-L283` | Đ | Phần IV bắt đầu ở dòng 262 [code] | — |
| P98 | 248–250 | "Thu thập 500–2.000 ảnh thật … đưa lên Roboflow gán nhãn và Augmentation → Fine-tune model YOLO" | Ý-HL | Quy trình đúng [K15 #71]. "500–2.000" không có nguồn. Thiếu: Ultralytics YOLO dùng AGPL-3.0; driver GeForce cấm triển khai trong datacenter [SLT §1] | "Đo mAP của model pre-trained trên 200–500 khung hình gán nhãn trước, rồi mới quyết cỡ tập" [K15 #70] |
| P99 | 252 | "Frontier Model khổng lồ (vốn hay bị lỗi rẽ nhánh MoE)" | S | Tinker ra mắt với Qwen-235B-A22B (MoE); Inkling là MoE 975B tổng, 41B hoạt động [K15 #73]. Bằng chứng nhân quả "MoE gây bịa" mới có một paper 2026, cải thiện khoảng 3,1% [K15 §1] | Bỏ vế MoE |
| P100 | 253 | "huấn luyện LoRA … trên một Base Model nhỏ gọn (như Qwen 3.5 4B/9B, Llama, Inkling) … chạy cực nhanh trên Local GPU … với độ ổn định 100%" | Ý-GHL | LoRA: đúng [K15 #74]. Inkling 975B không "nhỏ gọn" [K15 #73]. README của Kev: "Fine-tuning can make the base model worse at individual tasks" [K15 #75]. "100%" không đo được | "LoRA trên base nhỏ có thể rẻ và nhanh; phải đo trước và sau trên bộ giữ lại, ≥3 lượt" |

### 1.7 Chương 4: năm phòng ban

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P101 | 263 | Logistics: "`number_format.py` quy đổi chuẩn + Kiểm ngưỡng định mức `Lít dầu / Km`"; "**MCP Weather API**" | MP | Định mức thì đúng hướng. `number_format` chỉ cho tiền (P57). Weather API là đề xuất, không có trong repo | "Bộ chuẩn hoá theo đơn vị; định mức theo loại xe" |
| P102 | 264 | Tài chính: "Khớp 100% mới vào ERP; lệch 1 đồng đẩy ra màn hình"; "MCP Calculator & SQL Công nợ để tính chính xác số tiền thanh toán đợt này" | Ý-GHL | Cổng tổng không bảo đảm "100%" (P5). Tính số tiền thanh toán là hành động có tiền, nên cần người duyệt (C1.7). Lỗi nặng nhất của audit đúng là ở chỗ này: LLM điền số tiền (H1) [PT] | "…số tiền do code tính từ bảng nguồn; người duyệt trước khi chi" |
| P103 | 265 | Sales: "Tự động bóc tách SĐT, Email, nhu cầu, ngân sách … `CustomerProfile` (customer-profile.service.ts)" | MP | Các trường là `ten_goi`, `gioi_tinh`, `nganh`, `email`, `sdt`, `tom_tat`, `nhu_cau_chinh` (`:29-44`, `:207-215`); không có "ngân sách" [code]. Do LLM bóc, không có validator, và đi thẳng vào system prompt và lead ABMS (M16) [PT] | "SĐT/email bóc bằng regex; trường khác qua validator; `tom_tat` không chèn vào prompt như chỉ dẫn" |
| P104 | 266 | Call center: "`Whisper STT` chuyển file ghi âm thành văn bản phân tách 2 kênh (`Sale` vs `Khách`) … (call-qc.service.ts)" | S | wg có 0 Whisper [grep]. call-qc nhận bản chép lời có sẵn từ api.workgpt (`call-qc.service.ts:1-3`), rồi hỏi LLM xem spk1/spk2 ai là nhân viên (`:8`, `:180-200`) [code] | "Bản chép lời từ hệ ngoài; LLM xác định vai người nói" |
| P105 | 266 | "Phân loại cuộc gọi theo kết quả … để đẩy thông báo về đúng trưởng nhóm" | Ý-HL | Hợp lý như đề xuất; call-qc chưa có (chỉ trả `sentiment`, `next_actions`, `risks`, `:322`) [code] | Ghi "đề xuất" |
| P106 | 266 | "chấm điểm 5 tiêu chí và tự động trích xuất bài học thực tế từ các cuộc gọi chốt đơn thành công" | S | Có **7** tiêu chí mặc định (`call-qc.util.ts:59-67`) [code]; không có bước trích bài học [grep]. Playbook bỏ qua chỗ call-qc làm tốt thật: điểm tổng do code tính, trích dẫn phải khớp chuỗi (`call-qc.util.ts:426-583`) [PT §7 #2] | "7 tiêu chí; code làm trọng tài: đây là khuôn C1.5 cho đường chat" |
| P107 | 267 | Pháp chế/HR: vn_structural, Jev/Kev hỏi lại, "Hybrid + `Điều 56.` + Safety-Net Top-2 + Hậu kiểm `Scope Over-extension`" | MP | vn_structural: đúng (P78). Scope là no-op (P86). Thiếu thứ quan trọng nhất cho văn bản pháp lý: phiên bản và ngày hiệu lực. rb ghi đè tại chỗ, nên "Thông tư mới đè lên thông tư cũ, không tra theo ngày được" (H13) [PT] | "Kho có phiên bản + ngày hiệu lực, lọc trước theo ngày hỏi; đây là điều kiện bật cho phòng pháp chế" |

### 1.8 Chương 5: mười nguyên tắc (những dòng chưa chấm ở trên)

NT3 = P60 · NT4 = P23 · NT5 = P9 · NT8 = P93 · NT10 = P34.

| # | Dòng | Trích | PQ | Bằng chứng | Nên viết lại |
|---|---|---|---|---|---|
| P108 | 275 (NT1); R-702 | "LLM chỉ là 15% ở cuối luồng; 85% thành bại nằm ở `Data Digestion`, `Deterministic Router` và `Context Builder`" | KKĐ | Không ai đo [SLT §1(d)]. Thứ đếm được: wg có 30 nơi gọi model, rb có 33 điểm chạm model [PT §3.1] | "Mọi con số, quyết định và khẳng định phải truy được về code hoặc một đoạn nguồn" [ĐTC dòng 3] |
| P109 | 276 (NT2) | "Mọi chữ `4k`, `4.000`, `1tr499` phải đi qua cùng một hàm code tất định có Unit Test 100%" | MP | Một hàm cho hai phía: đúng (`number_format.py:1-8`; `query_range_parser.py:30, 78`) [code]. "Unit Test 100%": sai. 3 tệp test import `number_format` (17 hàm `def test_`), 0 test cho "ngàn" hay "1tr5" [grep]; "4 ngàn" → 4 [đo] | "…có test cho từng dạng viết (k, tr, triệu, nghìn, ngàn, tr+số), đo bằng đột biến" |
| P110 | 280 (NT6) | "xác suất dưới ngưỡng SLA ($\le 0.90$) thì bắt buộc phải Hỏi lại" | Ý-GHL | Như P8 và P72. Ngay trong tài liệu đã có bốn ngưỡng khác nhau | "τ từ tỉ lệ chi phí; ba vùng; dải chết" |
| P111 | 281 (NT7); R-701 | "Mọi phép tính toán số học và dữ liệu thời gian thực phải gọi qua `MCP Tools`" | Ý-GHL | MCP là giao thức, không phải bảo đảm. Hai repo không có MCP mà vẫn có chỗ tính đúng bằng code (call-qc) [code]. Đặt giao thức vào chỗ của nguyên tắc | "…phải do code tính (hàm, SQL, hoặc tool; MCP là một cách gọi tool)" |
| P112 | 283 (NT9) | "Đo cả 2 chiều Faithfulness (HALLU = 0) lẫn Coverage (Context-Recall >= 95%) … P10 … Built-but-not-wired … superuser ở Production" | MP | Đo hai chiều: đúng (rb `CLAUDE.md` cũng đặt coverage <0,95 là chặn ship). "HALLU = 0" cần cỡ mẫu (P45). P10: xem P81. "Built-but-not-wired": đúng bài học [PT §8 #5]. "Superuser": code HEAD đã đòi `DATABASE_URL_APP` (`infrastructure/db/engine.py:60-92`); role thật CHƯA ĐO [PT §1.3] | "…HALLU ≤ x% với cận trên 95% trên n ca; coverage đo trên ngữ cảnh thật bot lấy về" |
| P113 | 273 | "hãy dùng 10 nguyên tắc này làm thước đo" trước khi ký hay nghiệm thu | Ý-GHL | Mười nguyên tắc không có T0 (quyền, tenant, phiên bản, fallback, vết, công bố AI). Đó là chỗ hai repo hỏng nặng nhất: 0/8 thành phần T0 ở mức CÓ [PT §4] | Xem §4: thêm 8 nguyên tắc |

### 1.9 README Phần VIII (dòng 687–723)

| # | Dòng README | Trích | PQ | Bằng chứng / trùng | Nên viết lại |
|---|---|---|---|---|---|
| R1 | 691 | "theo đúng mindset của video và bài học thực chiến từ 2 repo Production" | Ý-GHL | Jev/Kev, MCP, Report Builder, kiểm xung đột nguồn, cổng `SUM == Total`: 0 ở cả hai repo [grep, §0] | "…khung đề xuất; cột 'có trong code' ghi rõ cái nào đã có" |
| R2 | 697 | "thành dữ liệu có cấu trúc chuẩn 100%"; "`LlamaParse` chỉ đạt ~95%" | S | = P5, P16 | như P5 |
| R3 | 698 | "Cảnh sát giao thông tất định … trong 1 forward pass (~25ms) … `prob < 0.90`" | S | = P71, P7, P8 | như P71 |
| R4 | 698 | "Không dùng LLM to để làm router phân loại đơn giản" | Ý-HL | Khớp "luật → encoder → LLM" [ĐTC N4] | — |
| R5 | 699 | "vùng xám 95% …"; "Cấm dùng Vector Search để làm toán … gây lỗi trộn giá giữa các dòng (Cross-Row Conflation)" | MP | "95%": xem P22. Lệnh cấm và cơ chế trộn giá thì đúng; rb ghi lại đúng hiện tượng (`query_range_parser.py:364-370`) [code] | Bỏ "95%" |
| R6 | 700 | "Tầng giữa (Orchestration) — Sau Router và trước LLM"; header như csv_chunker; full-text khi 2–3 tài liệu | Ý-HL | = P27, P61 (kèm H11) | — |
| R7 | 701 | "bắt buộc phải gọi qua MCP Tool" | Ý-GHL | = P111 | như P111 |
| R8 | 702 | "Người phát ngôn ở khâu cuối cùng (`Temp = 0`) … chuẩn 99.9% … (15% cuối cùng)" | S | = P14, P26, P108 | như P14 |
| R9 | 702 | "khóa chống trùng `ON CONFLICT DO NOTHING` như tool-executor.service.ts:212-239" | S | = P93 | như P93 |
| R10 | 702 | "Bắt buộc chạy hậu kiểm số học (numeric_fidelity.py)" | MP | Ý đúng; module mặc định observe và mù số dưới 4 chữ số (P84) | "…ở chế độ block đã đo FP" |
| R11 | 703; 723 | Fine-tune là vũ khí cuối cùng | Ý-HL | = P34 | — |
| R12 | 709–711 | "Chat/Zalo/PDF → SQL 100%"; "95% ca khớp tuyệt đối tự động chảy thẳng vào SQL; 5% ca lệch đẩy sang hàng đợi" | S | 95/5 không có nguồn; tự ghi cần cổng 299 ca; cổng tổng để lọt (P5, P53) | như P53 |
| R13 | 715–716 | "Đủ tham số và `prob >= 0.92` → gọi thẳng"; "Thiếu tham số hoặc `prob < 0.90` → … Clarification" | S | Khoảng [0,90; 0,92) không có luật; ngưỡng không có nguồn (P72) | như P72 |
| R14 | 713–714 | `query_range_parser.py` + Jev/Kev ở cửa vào cho "Xuất báo cáo quý 3", "Kiểm tra đơn hàng SĐT 09xx" | S | = P43 [đo] | như P43 |
| R15 | 717–719 | Assist Mode "duyệt bấm gửi trong 2 giây"; Safety-Net & Cliff (retrieval_filter.py); MCP Calculator; bộ 3 hậu kiểm | MP | = P73–P75, P82, P84–P86 | như các dòng đó |
| R16 | 721 | "Khi tỷ lệ duyệt ở Giai đoạn 3 đạt ≥ 95%, mở bot tự động trả lời khách hàng" | Ý-GHL | Tỉ lệ duyệt không phải kiểm độc lập; mâu thuẫn với P45 và P76 | như P45 |
| R17 | 721 | "Deterministic Sidecars + Atomic Dedup (`ON CONFLICT DO NOTHING`) cho mọi hành động thu Lead/gửi Mail/chuyển Zalo/gửi QR thanh toán" | S | Chống trùng chỉ có cho email tài liệu (P93). Đường QR thanh toán không có chống trùng, và chính nó nhận số tiền và thời hạn do LLM điền (`tool-executor.service.ts:94`, H1: lỗi nặng nhất của audit) [code, PT] | "Hành động có tiền: tham số lấy từ bảng giá phía server, khách xác nhận lại, có claim nhả được" |
| R18 | 722 | "Cron tự rà soát hội thoại mỗi đêm … mở Ticket cho con người bổ sung vào sáng hôm sau" | MP | Chạy lúc 5:30 sáng; ≤12 hội thoại/bot; dữ liệu ra devsheet; job báo `ok:true` khi lỗi (P94, P95) | như P94 |

---

## 2. Con số trong playbook: có nguồn đo không

| Con số | Dòng | Có nguồn? | Ghi chú |
|---|---|---|---|
| 95% dự án AI thất bại | 24, 76 | Nguồn ngoài, sơ bộ | MIT NANDA 07/2025, "Preliminary Findings" [K15 #7]. Nguyên nhân gán thêm là của tác giả |
| 95% LlamaParse / 5% lỗi parser | 33, 64, 82, 145, 277; R-697, R-711 | **Không** | K15 #35 |
| ~5–25 ms router; ~25 ms; ~15–25 ms | 37, 65, 173; R-698 | Một phần | Parser khoảng 94 µs [đo]. Kev 18,1–24,0 ms trên H100 (repo tự báo). Jev p50 257 ms (bên thứ ba) [K15 #56] |
| prob 0,90 / 0,92 / 0,20 / 0,85 | 40, 65, 178–181, 280; R-698, R-715, R-716 | **Không** | Bốn ngưỡng mâu thuẫn nhau, có vùng trống (P72) |
| 99,9% | 52, 67, 69, 199; R-702 | **Không** | K15 #62 |
| < 1 ms hậu kiểm | 51 | CHƯA ĐO | Tôi chỉ đo parser |
| 80–90% công nhập tay | 82 | **Không** | — |
| 5% ca vào hàng đợi | 82, 119; R-711 | **Không** | — |
| HALLU = 0, Coverage ≥ 95% | 84, 283 | Là mục tiêu, không phải số đo | Coverage 0,95 trùng mục tiêu nội bộ trong `ragbot/CLAUDE.md`. "= 0" cần cỡ mẫu |
| 48 giờ, đúng 3 câu | 89–90 | **Không** | — |
| Tuần 1–3, 4–6, Tháng 2–3, 4–6 | 13–16, 82–84, 103, 151, 185, 221 | **Không** | — |
| 320 km, 4k, 400 L, [0,15; 0,50] lít/km | 121–131 | Ví dụ, không nguồn | Tự mâu thuẫn (P54) |
| 4k = 4000; 1tr499 = 1499000; 4.000 = 4000; 4.5k = 4500 | 123, 139 | **Có, đã đo** | [đo] |
| timestamp 13 chữ số | 140 | Có trong code | docstring `number_format.py:145`; ví dụ trong code là 2025122435548 |
| ≥ 4 chữ số | 147 | Có trong code | `_00_…:73` |
| 100 lần | 153 | Tu từ | — |
| 0 token, < 1 ms (parser) | 158 | **Có, đã đo** | khoảng 94 µs |
| `_MIN_BARE_PRICE_VND = 1000` | 167 | Có trong code | `query_range_parser.py:185` |
| Qwen3.5 0.8B–4B | 171 | Một phần | Thực tế 0.8B/4B/9B + 27B [K15 #45] |
| 2 giây, gấp 4 lần, 0%, ≥ 95% | 193–196 | **Không** | — |
| 95% tương đồng | 66, 204; R-699 | Vô nghĩa như một con số | P22 |
| P10, 50–75 câu, 0,40, 80% | 207 | Có, tài liệu repo tự báo | `15-O…md:86-91`: Jina v3, 75 câu × 3 lượt, "0,4 giữ 9–25% câu". "80% câu đúng" là diễn giải lại; chưa tái lập |
| Top-2, min_keep = 3 | 208 | Có trong code | `_01_…:170, 177` |
| 02:00 | 240 | **Sai** | 5:30 (`cron.manager.ts:133`) |
| 24 h | 240 | Có trong code | `self-review.service.ts:5` |
| 500–2.000 ảnh | 250 | **Không** | — |
| ổn định 100% | 253 | **Không** | — |
| 5 tiêu chí | 266 | **Sai** | 7 (`call-qc.util.ts:59-67`) |
| 15% / 85% | 275; R-702 | **Không** | — |
| Unit Test 100% | 276 | **Sai** | 0 test cho "ngàn", "1tr5" [grep] |
| tỉ lệ duyệt ≥ 95% | R-721 | **Không** | — |

**Tổng:** 31 nhóm số.
- Có nguồn hoặc có trong code: 8 (2 nhóm tôi đo trong lượt này: các phép quy đổi "4k…4.5k", và độ trễ parser).
- Có nguồn một phần: 3 (95% thất bại, độ trễ router, cỡ model Kev).
- Sai so với code: 3 (02:00, 5 tiêu chí, Unit Test 100%).
- Không có nguồn: 13.
- Loại khác: 4. Gồm chưa đo (độ trễ hậu kiểm), là mục tiêu chứ không phải số đo (HALLU/Coverage), tu từ ("100 lần"), và vô nghĩa như con số ("95% tương đồng").

---

## 3. Các file:line dẫn làm "mẫu tốt": có thật sự tốt không

| Dẫn | Dòng playbook | Dòng có đúng? | Có tốt không | Lỗi đã biết |
|---|---|---|---|---|
| `rb shared/number_format.py` | 64, 138, 263, 276; R-697, R-711 | tệp có | **Tốt về ý** (một chuẩn số dùng cho hai phía, PT §7 #16) | "ngàn" (H14); "1tr5" → 1.005.000 [đo, mới]; chỉ cho tiền, làm tròn số nguyên [đo] |
| `number_format.py#L97-L234` | 138 | **lệch**: thật là `:94-138`, `:156-199` | như trên | — |
| `number_format.py#L290-L335` (`find_dropped_numbers`) | 147 | **ngoài tệp** (258 dòng); thật là `:224-255` | Chỉ quan sát | chạy sau bước làm sạch (H11) |
| `rb shared/chunking/csv_chunker.py` | 64, 147; R-700 | `:48, 331, 425` | Tốt khi đứng riêng | header bị xoá trước khi tới chunker ở đường worker (H11) |
| `rb shared/chunking/vn_structural.py` | 64, 202, 267 | `:182-331` | **Tốt** | — |
| `rb shared/query_range_parser.py` | 65, 83, 159, 265, 278; R-714 | tệp có | **Tốt** (tất định, 0 token, ~94 µs) | kế thừa lỗi "ngàn"; "1tr5"; không có sàn ở nhánh từ–đến/khoảng (M32); chỉ hiểu giá [đo] |
| `query_range_parser.py#L72-L180` | 165 | **lệch**: `:178-186`, `:317-338`, `:553-585` | — | — |
| `rb orchestration/retrieval_filter.py` | 66; R-719 | có `_cliff_detect_filter`; **không** có `safety_n` (nằm ở `rerank.py:483`) | — | — |
| `retrieval_filter.py#L94-L163` | 208 | **đúng** | **Không phải mẫu "biết im"** | `force_min_keep` giữ top-1 dưới sàn (`:126-134`); sàn 0,2 áp lên thang RRF (H10) |
| `rb docs/master/15-O-anti-hallu-tuning.md` | 207 | `:86-91, 202-204` | Lời khai của repo, chưa tái lập | số đo trên Jina, không phải zerank-2 |
| `wg controllers/assist-agent-api.controller.ts` | 68 | tệp có | **Không liên quan MCP** | — |
| `wg services/tool-executor.service.ts` | 68 | tệp có | **Không phải mẫu** | H1 (`:94`), M5 |
| `tool-executor.service.ts#L212-L239` | 234, 282; R-702 | đúng dải, **sai nội dung** | **Mẫu sai** | at-most-once; email lỗi là mất luôn; chỉ một tool; đi vòng cổng hạn mức (`:237` trước `:241-248`) [code, mới] |
| `wg services/chat.service.ts#L1060-L1200` | 69, 226 | `:1056-1165` | Một phần | M5 (SĐT người thứ ba, Zalo không nguyên tử); điều kiện gửi email bị mô tả sai |
| `rb shared/numeric_fidelity.py` | 69; R-702 | tệp có | Khung tốt, mặc định chỉ quan sát | mù số dưới 4 chữ số [đo, mới]; phép cộng chỉ trong câu trả lời [đo, mới]; M30 |
| `numeric_fidelity.py#L208-L320` | 215 | **ngoài tệp** (267 dòng); thật là `:98-173` | — | — |
| `numeric_fidelity.py#L365-L455` | 216 | **ngoài tệp**; thật là `:183-264` | **Không chạy với tiếng Việt có dấu** | M33 [đo] |
| `rb shared/claim_fidelity.py` | 69, 217 | tệp có | **No-op mặc định** | `_14_…:391, 394` |
| `wg services/assist.service.ts` | 190; R-719 | tệp có | Copilot có thật | ngưỡng 0,35 trên điểm lai (H7); nguồn do model tự khai; lùi về OpenAI trả phí khi thiếu gateway (M18) |
| `wg services/self-review.service.ts` | 239; R-722 | tệp có | Một phần (có người duyệt) | `ok:true` khi lỗi; JSON dưới webroot (L13); dữ liệu ra devsheet |
| `wg services/customer-profile.service.ts` | 265 | tệp có | **Không phải mẫu** | M16 (LLM viết hồ sơ, vào thẳng prompt và CRM) |
| `wg services/call-qc.service.ts` | 266 | tệp có | **Mẫu tốt thật** (PT §7 #2) | bị mô tả sai: Whisper, 5 tiêu chí, trích bài học |
| `wg docs/09-ai-flow-authoring-guide.md` | 137 | §7.14 | Chỉ là tài liệu node | executor `strict:false`, không validator |
| `README.md#L158-L161` | 85 | **lệch** (mục bắt đầu ở 161; dải trúng đoạn cổng đối soát) | — | — |
| `README.md#L234-L249`, `#L259-L283` | 67, 247 | khớp | — | — |
| `jaredpalmer/kev` `/v1/systemone` | 65 | `kev/model.py:209` [K15] | Mô tả đúng kiến trúc | dạng JSON trong playbook sai [K15 #55] |

**Tóm tắt:** 27 dẫn chứng.
- 6 sai dòng:
  - 3 ra ngoài tệp: `#L290-L335`, `#L208-L320`, `#L365-L455`;
  - 3 lệch dòng: `number_format#L97-L234`, `query_range_parser#L72-L180`, `README#L158-L161`.
- 1 đúng dòng nhưng sai nội dung (`tool-executor:212-239`).
- 1 sai tệp: `safety_n` nằm ở `rerank.py`.
- 2 không liên quan tới khẳng định (dẫn chứng MCP).
- Thật sự đáng làm mẫu: `vn_structural`, `query_range_parser` (sau khi sửa "ngàn" và "1tr5"), ý tưởng một chuẩn số của `number_format`, và call-qc (mà playbook lại mô tả sai).

---

## 4. Mười nguyên tắc: đo được không, còn thiếu gì

| NT | Đo được như đang viết? | Cách đo nếu viết lại |
|---|---|---|
| 1. LLM 15% / 85% | **Không** | Tỉ lệ câu trả lời mà mọi số và khẳng định truy được về code hoặc chunk (kiểm bằng code, chấm trên mẫu) |
| 2. Một chuẩn số, Unit Test 100% | **Có**, hiện **TRƯỢT** | Test theo tên cho từng dạng viết; đột biến bảng gập dấu phải làm test đỏ. Hiện 0 test cho "ngàn" và "1tr5" |
| 3. Parser 95%, cổng tổng → DB 100% | **Không** (vòng tròn) | Chấm tay từng ô trên mẫu ngẫu nhiên; 0 ô sai trên 299 ô thì lỗi ≤1% với tin cậy 95% |
| 4. Cấm vector làm toán, route về SQL | **Có** | Bộ câu số học có nhãn: tỉ lệ đi đúng route; số trong câu trả lời khớp SQL từng byte |
| 5. Có Report Builder thì gọi thẳng | **Có** | Route template có 0 lời gọi model (đếm trong vết) |
| 6. ≤ 0,90 thì hỏi lại | **Không** (ngưỡng không gốc) | τ từ C_người/C_sai; tập hiệu chỉnh n ≥ vài trăm; dải chết ≥ biên độ lật đo được |
| 7. Mọi phép tính qua MCP | **Không** (sai đối tượng) | "Số trong câu trả lời thuộc tập số của bằng chứng hoặc tool" (ĐTC N8) |
| 8. Sidecar + ON CONFLICT | **Có**, mẫu được dẫn **TRƯỢT** | SMTP lỗi lần đầu → lần sau vẫn gửi được; hai đường chạy song song → đúng 1 lần gửi |
| 9. HALLU = 0 + Coverage ≥ 95% + P10 | Một phần | 299/473/628 ca cho mỗi nhánh; coverage trên ngữ cảnh thật; ≥3 lượt; so theo cặp |
| 10. Fine-tune cuối | **Có** dạng cổng | Chỉ khi nhánh nền đã đo cho thấy một khoảng hụt mà prompt, RAG và luật không lấp được |

**Đo được:** 5 nguyên tắc (2, 4, 5, 8, 10), cộng một nửa của nguyên tắc 9. Trong 5 nguyên tắc đó, 2 đang trượt (NT2, NT8). **Không đo được như đang viết:** 4 nguyên tắc (1, 3, 6, 7).

**Còn thiếu.** Đây là những chỗ hai repo hỏng nặng nhất [PT §4, §8; TIER C0.x]:
1. **Danh tính và phạm vi lấy từ token, không từ body.** Guard thiếu khoá thì phải đóng, không mở (H2, M29).
2. **Lọc tenant, ACL và hiệu lực phải là pre-filter trong mọi nhánh** (dense, lexical, stats, graph). Kho phải có phiên bản và ngày hiệu lực (H13, C0.2, C0.4).
3. **Không fallback âm thầm.** Mọi lùi bước phải mang cờ `degraded` và cảnh báo (H6, H9, H10; wg có ít nhất 6 chỗ, rb ít nhất 10).
4. **Kiểm đủ bằng chứng trước khi sinh ("biết im").** Kiểm tất định, tách từng vế; ngưỡng điểm không làm được việc này (RLQ §4: `missingSections` 0/94 chặn oan, 18/18 đột biến bị bắt).
5. **Tham số của hành động có tiền lấy từ nguồn phía server.** Khách xác nhận lại; hành động rủi ro cao có người duyệt (H1, C1.7).
6. **Văn bản do model viết là dữ liệu chưa kiểm** khi nó đi vào prompt, CRM hay kho (M16, M24).
7. **Trạng thái đo từ dữ liệu, không lấy lời báo của bước cuối.** Vết có phiên bản (model, prompt, chunk ID) (H12, C0.6).
8. **Pháp lý:** dòng công bố AI do code chèn; báo sự cố 72 giờ (Luật AI 134/2025/QH15; NĐ 142/2026, theo ĐTC dòng 161–167). wg hiện đi ngược: prompt dặn model không nói đây là tin tự động (M9, C0.8 TRÁI).

Thêm hai quy tắc đo: **golden set khoá băm trước, có nhánh nền đơn giản nhất chạy cùng đầu vào; ngưỡng gắn đúng thang điểm của nó** (H10: sàn 0,2 áp lên thang RRF tối đa khoảng 0,016).

---

## 5. Số đếm theo phán quyết

| | ĐÚNG | MỘT PHẦN | SAI | KKĐ | Ý-HL | Ý-GHL | Tổng |
|---|---|---|---|---|---|---|---|
| Playbook Ch.0–1 (P1–P35) | 5 | 11 | 3 | 3 | 9 | 4 | 35 |
| Playbook Ch.2 (P36–P49) | 0 | 3 | 3 | 1 | 5 | 2 | 14 |
| Playbook Ch.3 GĐ1 (P50–P62) | 2 | 4 | 3 | 0 | 3 | 1 | 13 |
| Playbook Ch.3 GĐ2 (P63–P72) | 2 | 3 | 4 | 0 | 0 | 1 | 10 |
| Playbook Ch.3 GĐ3 (P73–P86) | 1 | 7 | 3 | 1 | 1 | 1 | 14 |
| Playbook Ch.3 GĐ4 (P87–P100) | 3 | 5 | 4 | 0 | 1 | 1 | 14 |
| Playbook Ch.4 (P101–P107) | 0 | 3 | 2 | 0 | 1 | 1 | 7 |
| Playbook Ch.5 (P108–P113) | 0 | 2 | 0 | 1 | 0 | 3 | 6 |
| **Playbook** | **13** | **38** | **22** | **6** | **20** | **14** | **113** |
| README Phần VIII (R1–R18) | 0 | 4 | 8 | 0 | 3 | 3 | 18 |
| **Cộng** | **13** | **42** | **30** | **6** | **23** | **17** | **131** |

Bảng này đếm bằng `awk` trên chính cột phán quyết của §1 (lệnh ở §7), rồi kiểm tay hàng P51: hàng này có `\|` trong ô trích nên awk tách cột lệch.
- Đúng rõ (ĐÚNG + Ý-HL): 36/131, tức **27,5%**.
- Sai hoặc dẫn sai (SAI + Ý-GHL): 47/131, tức **35,9%**.
- Riêng mảng trích code (§3): 27 dẫn chứng file:line.
  - 6 sai dòng: 3 ra ngoài tệp, 3 lệch dòng.
  - 1 đúng dòng nhưng sai nội dung; 1 sai tệp (`safety_n`); 2 không liên quan tới khẳng định.
  - Thật sự đáng làm mẫu: khoảng 4/27.

---

## 6. Năm sửa quan trọng nhất

1. **Gỡ mọi "100%" của cổng `SUM == Total`** (P5, P41, P53, P54, P60, R2, R12).
   - Cổng tổng để lọt lỗi lệch ×1.000 ở mọi ô và lỗi hoán đổi dòng.
   - Thay bằng: validator theo trường và đơn vị (tiền, lít, km là ba bộ khác nhau) + đối chiếu định mức theo loại xe + lấy mẫu chấm tay. Chỉ tự ghi sau ≥299 ca chấm mù liên tiếp cho mỗi loại báo cáo.
   - Sửa ví dụ "40 hay 400 lít" (trượt chính dải 0,15–0,50). Bỏ "95%/5%" và "80–90%".
2. **Viết lại mục chống trùng và sidecar** (P93, NT8, R9, R17).
   - `tool-executor.service.ts:212-239` là `doc_email_log`, áp cho đúng một tool, và là at-most-once: gửi lỗi một lần là mất luôn. Nhánh này còn đi vòng cổng hạn mức.
   - Mẫu đúng: máy trạng thái claim → sent / failed → nhả claim, khoá theo (bot, người nhận, loại hành động, phiên bản nội dung), áp cho mọi hành động. Khuôn có sẵn ở `portal-payment.service.ts:77-200`.
   - Thêm nguyên tắc: **số tiền và thời hạn lấy từ bảng giá phía server, không từ LLM** (H1). Gỡ "gửi QR thanh toán" khỏi danh sách "đã được khoá".
3. **Sửa ba chốt hậu kiểm** (P15, P84–P86, R10, R15).
   - Ghi đúng là mặc định observe; nêu điểm mù đã đo: số dưới 4 chữ số ("900k", "3tr", "1tr5"), phép cộng chỉ trong câu trả lời, cross-row chỉ hiểu ASCII, scope là no-op.
   - Sửa ba link trỏ ra ngoài tệp (`#L208-L320`, `#L365-L455`, `#L290-L335`).
   - Điều kiện chuyển sang block: đo FP trên bộ câu thật, ≥3 lượt, kể cả đường stream.
4. **Sửa router** (P8, P43, P67, P68, P71, P72, NT6, R3, R13, R14).
   - `query_range_parser` chỉ hiểu giá: không route được báo cáo hay đơn hàng [đo]. Ví dụ "1tr5" và "trên 1000 lít" ra sai [đo].
   - Bỏ chữ "tất định" khi nói về Jev/Kev (chủ máy đo 0,43–0,53, lật 3/132).
   - Thay bảng ngưỡng 0,92/0,20/0,85/0,90 (có vùng trống, sai dạng dữ liệu của Kev) bằng ba vùng, τ = 1 − C_người/C_sai, dải chết. Mọi tham số qua validator.
5. **Đặt T0 lên trước Giai đoạn 1, và tách "đã có trong code" khỏi "đề xuất"** (P39, P113, R1, §4).
   - Thêm pha 0 (golden set khoá trước, nhánh nền) và pha 1 (quyền và tenant từ token; kho có phiên bản, hiệu lực, ACL; không fallback âm thầm; vết; công bố AI).
   - Thêm 8 nguyên tắc thiếu ở §4.
   - Mỗi thành phần ghi rõ trạng thái. MCP, Report Builder, kiểm xung đột nguồn, cổng tổng, Jev/Kev hiện có 0 kết quả ở cả hai repo. Bỏ câu "kiến trúc đã kiểm chứng từ 2 repo".

**Sửa nhỏ cần làm cùng lô:**
- self-review chạy lúc 5:30 chứ không phải 02:00;
- call-qc có 7 tiêu chí và không có Whisper;
- `sendDocEmailDeterministic` không kiểm từ khoá;
- `customer-profile` không có trường "ngân sách";
- câu hỏi 48 giờ số 3 (báo giá) phải đi nhánh SQL;
- "Ma trận 2 trục" không có trục;
- chữ "seluruh" (dòng 85) và "یک" (dòng 216);
- mọi link `file:///home/luannt/…` gắn với máy này, mở ở máy khác sẽ hỏng (luật nhà: không ghi cứng đường dẫn home). Đổi sang đường dẫn tương đối như `ragbot/src/…`.

---

## 7. Lệnh đã chạy (tái lập được) và vết trên bản chép

Tất cả chạy trong `~/application/opensource/audit-ai-flow-enterprise`, ngày 23/11, từ 12:08 tới 12:25.

- **Vân tay:** `sha256sum ENTERPRISE_AI_PLAYBOOK.md README.md` lúc 12:08 và 12:25 cho cùng `41913fc9…`, `882f5b87…`.
- **Số dòng tệp:** `wc -l ragbot/src/ragbot/shared/{number_format,numeric_fidelity,claim_fidelity,query_range_parser}.py` cho 258 · 267 · 103 · 609.
- **Chạy code ragbot.** Thiếu pydantic nên không import gói được. Tôi dựng gói giả trỏ `__path__` vào thư mục thật, để `shared/__init__.py` không chạy:
  ```
  cd ragbot && python3 -I -B - <<'EOF'
  import sys, types, os
  base=os.path.abspath("src/ragbot")
  r=types.ModuleType("ragbot"); r.__path__=[base]; sys.modules["ragbot"]=r
  s=types.ModuleType("ragbot.shared"); s.__path__=[base+"/shared"]; sys.modules["ragbot.shared"]=s
  from ragbot.shared.number_format import parse_money_vn as p
  import ragbot.shared.query_range_parser as q
  from ragbot.shared.numeric_fidelity import classify_answer_numbers as ca, detect_cross_row_misattribution as cr
  print(p("4 ngàn"), p("1tr5"), p("4,5 lít"), p("2025122435548"))         # 4 1005000 4 2025122435548
  print(q.parse_range_query("từ 500k đến 1tr5"))                            # price_max=1000000
  print(q.parse_range_query("trên 1000 lít"))                               # price_min=1000
  print(q.parse_range_query("Xuất báo cáo quý 3"), q.parse_list_query("Xuất báo cáo quý 3"))  # None None
  print(q.parse_range_query("phòng cho từ 3 đến 5 người giá sao"))          # 3..5
  print(ca("Giá chỉ 900k", ["Dịch vụ A giá 500.000"]))                       # n_numbers=0
  print(ca("Tổng 2.500.000", ["Dịch vụ A giá 500.000\nDịch vụ B giá 2.000.000"]))  # unsupported
  print(cr("Dịch vụ Tẩy da chết giá 2.000.000", ["Dịch vụ Tẩy da chết giá 500.000\nDịch vụ Gội đầu dưỡng sinh giá 2.000.000"]))  # 0 cờ
  EOF
  ```
  Đo độ trễ: 14 câu × 2.000 lượt `parse_range_query` + `parse_list_query` → khoảng 94 µs mỗi câu.
- **Grep đếm:**
  - `grep -rliE '\bmcp\b|modelcontextprotocol'`: wg src 2 tệp (chỉ là comment), rb src 4 tệp (stub dead code).
  - `calculator`: rb 0; wg 1 (tên icon).
  - `reconcil|NEEDS_CONFIRMATION|parsed_total|RECONCILIATION_FAILED|LlamaParse`: không chỗ nào liên quan cổng tổng.
  - `report_builder|ReportBuilder`: 0 / 0. `whisper`: wg 0. Kiểm xung đột nguồn: 0 / 0.
  - Test chứa "ngàn" có gọi `parse_money_vn` hoặc `parse_range_query`: 0. Tệp test import `number_format`: 3, tổng 17 `def test_`.
  - `RNU7WCBjyT0` trong notes và thư mục audit: chỉ có chính playbook.
- **Đọc code:** các dải file:line ghi trong bảng, bằng `Read`, `sed -n` và `grep -n`.
- **Đếm phán quyết §5:** `awk -F'|' '/^\| (P|R)[0-9]+ \|/ {v=$5; gsub(/^ +| +$/,"",v); n[v]++; t++} END{for(k in n) print k, n[k]; print "TOTAL", t}' SOAT-PLAYBOOK-TOAN-VAN-20261123.md` cho MP 42 · S 30 · Ý-HL 23 · Ý-GHL 17 · Đ 12 · KKĐ 6 · một ô hỏng; tổng 131. Ô hỏng là hàng P51 (Đ), vì có `\|` trong ô trích, nên Đ = 13.

**Vết lượt này để lại trên bản chép (đã dọn, cần biết):**
- Lúc 12:10, hai lệnh `python3 -I` đầu tiên đã ghi 6 tệp `.pyc` vào `ragbot/src/ragbot/__pycache__/` và `ragbot/src/ragbot/shared/__pycache__/`. Nguyên nhân: `-I` bỏ qua biến `PYTHONDONTWRITEBYTECODE`.
- Birth time của hai thư mục là 12:10:32, và đó là hai thư mục `__pycache__` duy nhất trong bản chép, nên chắc chắn do lượt này tạo. Tôi đã xoá đúng 6 tệp đó và `rmdir` hai thư mục; `find ragbot -name __pycache__` ra 0.
- **Còn lại:** mtime của hai thư mục `ragbot/src/ragbot` và `ragbot/src/ragbot/shared` đổi thành 12:10–12:11. Nội dung không đổi. Các lệnh sau đều dùng `-I -B` và không ghi gì thêm.
- **Ngoài lượt này:** trong khoảng 12:08–12:33, bên ghi khác đã tạo bốn tệp: `ghi-chu-goc-20261123/{r3c-interfaces-con-lai,w5a-ragbot-module-con-lai,w5b-cac-module-con-lai}.md` và `STATION_BY_STATION_MASTER_BLUEPRINT.md`. Lượt này chỉ ghi đúng tệp này.
- **Vân tay lần cuối (12:33):** hai tệp đích vẫn là `41913fc9…` và `882f5b87…`.
