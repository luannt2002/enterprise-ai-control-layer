# Mindset đưa AI vào doanh nghiệp: tổng hợp một trang (23/11/2026)

> **Tệp này là gì.** Một cửa vào gom cách nghĩ rút từ ba nguồn của phiên 23/11. Mỗi ý chỉ nêu ngắn; số liệu, trích nguồn và đặc tả đầy đủ nằm ở tệp được trỏ tới. Ba nguồn đó là:
> - nghiên cứu có trích nguồn: [rag-luong-chunking-agentic.md](rag-luong-chunking-agentic.md), [ai-doanh-nghiep-do-tin-cay-luong-chuan.md](ai-doanh-nghiep-do-tin-cay-luong-chuan.md);
> - code thật của hai dự án lấy từ server 130, đã phủ mọi tệp trong `src/` (workgpt 369/369 tệp `.ts` không phải test, ragbot 652/652 tệp `.py`); `scripts/` (189 tệp) và `alembic/` (317 tệp) của ragbot chưa ai mở: `~/application/opensource/audit-ai-flow-enterprise/PHAN-TICH-SAU-2-DU-AN-20261123.md`;
> - soát tài liệu của agent khác: `SOAT-LO-TRINH-PLAYBOOK-20261123.md` và `SOAT-PLAYBOOK-TOAN-VAN-20261123.md`, cùng thư mục với bản phân tích.
>
> **Đọc mã nguồn ngắn trong ngoặc:**
> - W5a, R3a–R3d (vd `R3c:266`): ghi chú gốc trong `audit-ai-flow-enterprise/ghi-chu-goc-20261123/`, kèm số dòng; `R3C-09` là mã phát hiện trong ghi chú đó.
> - F-H1…F-H11, F1, F3: mục của Phụ lục F trong bản phân tích.
> - `SPT P72`: khẳng định số 72 trong `SOAT-PLAYBOOK-TOAN-VAN-20261123.md`.
> - Đường dẫn code: tính từ `ragbot/src/ragbot/` hoặc `workgpt_master_ragbot/src/`.
>
> Đặc tả từng thành phần theo khuôn 5 mục: [ai-doanh-nghiep-tier-dac-ta.md](ai-doanh-nghiep-tier-dac-ta.md). Hỏi đáp: [hoi-dap-ai-rag-20261123.md](hoi-dap-ai-rag-20261123.md).

## 0. Một câu

**Code giữ sự thật và ra quyết định; model chỉ hiểu đầu vào phi cấu trúc và diễn đạt câu trả lời; mọi thứ còn lại phải đo được.**

Câu này đúng ở cả ba nguồn:
- nghiên cứu cho thấy model không cho "xác suất thật", và LLM gọi cùng một câu vẫn ra nhiều bản khác nhau;
- trong code thật, các lỗi đắt nhất nằm ở chỗ code tin thứ model điền (giá, thời hạn, đơn hàng), hoặc ở chỗ code im lặng khi hỏng;
- tài liệu của agent khác thì sai nhiều nhất ở chính những chỗ nó hứa "100%" mà không có phép đo.

**Quan hệ với bộ mindset QuânIT** ([ai-doanh-nghiep-mindset-va-do.md](ai-doanh-nghiep-mindset-va-do.md), chắt lọc ngày 18/11). Bảy bất biến và cổng 9 câu ở đó vẫn đứng nguyên; tệp này không chép lại. Tệp này thêm bằng chứng đo được và chỗ hỏng thật trong code cho từng bất biến:

| Bất biến QuânIT | Nguyên tắc ở đây | Chỗ hỏng thật đã thấy |
|---|---|---|
| 1. LLM không phải nguồn sự thật | N2 | giá và thời hạn do LLM điền (H1); CRM tách form từ câu trả lời của AI |
| 2. Policy độc lập với model | N6, N8 | public path mức 100; ngưỡng 0,90 không có dữ liệu |
| 3. Thiếu dữ liệu ≠ false | N7 | grade timeout được tính là "đủ bằng chứng" |
| 4. Timeout ≠ giao dịch thất bại | N3 | kết quả không rõ bị ép thành một kết luận: lỗi tham số thành "hết hạn mức" (ragbot); gọi ra ngoài lỗi mà dòng vẫn thành `done` (workgpt, W5b R7) |
| 5. Đúng schema ≠ đúng | N2, N4 | `structured_output` có thể lấy khối JSON nháp trong chuỗi suy nghĩ làm kết quả chính thức (R3b 28, cơ chế đã đọc) |
| 6. Đổi model là phải đo lại | N4, N9 | judge RAGAS cố định một model, chạy 1 lượt, lỗi parse cho 1,0 |
| 7. Audit phản ánh sự kiện thật | N11 | audit GDPR ghi "đã scrub N dòng" trong khi hàm chỉ đếm; `chat_histories` không nằm trong đường xoá (F-H5) |

## 1. Mười bốn nguyên tắc

Mỗi nguyên tắc có bốn dòng: **phát biểu**, **vì sao** (bằng chứng), **thấy ở code thật**, **kiểm bằng gì**.

### N1. Đúng khuôn trước, tinh chỉnh sau
- **Phát biểu:** làm nền T0 (danh tính, kho có phiên bản, lọc quyền và hiệu lực, kết thúc an toàn, vết, bộ đo, pháp lý) trước mọi tính năng "thông minh".
- **Vì sao:** C0.1 hỏng thì 21 thành phần sụp theo; C0.2 kéo theo 14, C0.4 kéo theo 11 (đếm từ đồ thị phụ thuộc của đặc tả tier). Tính năng thông minh nằm ở lá: ít thứ dựa vào, và cũng là phần có bằng chứng yếu nhất.
- **Thấy ở code thật:** cả hai dự án đều 0/8 thành phần T0 ở mức CÓ, trong khi đã có router học, GraphRAG, speculative, cascade. Phần lớn số đó đang tắt hoặc chưa nối dây.
- **Kiểm bằng gì:** bảng 26 thành phần của đặc tả tier. Thành phần T0 nào chưa đạt nghiệm thu thì không bật AI cho người dùng thật.

### N2. Code quyết, model diễn đạt
- **Phát biểu:** số tiền, thời hạn, giá, quyền, trạng thái đơn đều do code tính từ dữ liệu có nguồn. Model chỉ bóc tham số; code kiểm tham số đó rồi mới chạy.
- **Vì sao:** model không có "xác suất thật" để làm cổng. Trên cùng một câu, Jev cho 0,43–0,53 và lật 3/132 câu; luật tất định đạt 23/30 với 0 lời gọi model, so với Jev 24/30.
- **Thấy ở code thật:**
  - Lỗi: `bankfeeds_payment` lấy số tiền và thời hạn do LLM điền, thiếu thời hạn thì mặc định cấp 12 tháng (H1); CRM đơn hàng tách form từ **câu trả lời của AI** (W5a N6).
  - Làm tốt: `sheet_formula_render` để model chừa chỗ `[[P]]`, còn số do công thức sheet tính (ghi chú gốc W5a:41).
- **Kiểm bằng gì:** test âm. Model điền số tiền khác bảng giá thì đơn phải bị từ chối.

### N3. Hỏng thì phải kêu: không fallback âm thầm
- **Phát biểu:** mọi đường lùi phải có cờ `degraded`, có metric, và có trần. "Không chắc" thì từ chối hoặc chuyển người, không trả lời đại.
- **Vì sao:** lỗi âm thầm không đếm được, mà không đếm được thì coi như đang hỏng (AGENTS.md, "cái gì hỏng âm thầm").
- **Thấy ở code thật:**
  - Nén prompt xoá "Giá tham khảo: 1.200.000đ", chỉ còn "Giá" [đo];
  - 👍/👎 không bao giờ được lưu, dù API trả `ok`;
  - DB lỗi một giây là mọi luật guardrail tắt 60 giây;
  - reranker nuốt lỗi; grader timeout lại được coi là "đủ bằng chứng";
  - giám sát đếm bot chết là 100% thành công.
  - Làm tốt: ragbot từ chối khởi động khi role DB đi vòng RLS; health của worker báo `down` khi task đã chết (R3c:266, :288; `health.py:107-130`).
- **Kiểm bằng gì:** với mỗi `except`, hỏi "nếu nhánh này chạy thì ai biết?". Viết test giả lỗi rồi kiểm có cờ hoặc metric.

### N4. Rỗng không phải xanh; đo trên bộ khoá trước
- **Phát biểu:** golden set khoá trong git **trước** khi chạy dự đoán. Có nhánh nền đơn giản nhất chạy trên cùng đầu vào. Muốn nói "lỗi ≤1%" thì phải có 299 ca liên tiếp chấm mù không lỗi (độ tin cậy 95%).
- **Vì sao:** những con số đẹp từng sai vì cách đo:
  - C-1 sửa nhãn sau khi đã có dự đoán, nên con số 86% không đáng tin;
  - bộ câu do agent soạn đạt 73%, câu thật chỉ 14%;
  - ragbot v1 nhảy từ 0% lên 86% trong 2 giờ vì 429/5xx bị tính là câu sai.
- **Thấy ở code thật:**
  - test của ragbot **khoá lỗi lại**: `/health/models` không token mà test vẫn đòi 200;
  - RAGAS cho faithfulness 1,0 khi judge lỗi parse;
  - "PASS" của analytics thật ra là tỉ lệ có trả lời (R3B-32, r3b:250);
  - golden set do LLM sinh với `temperature=0.7` (R3C-12, r3c:236).
- **Kiểm bằng gì:** số test chạy phải > 0, đối chiếu theo tên test; phá thử một lần để chứng minh cổng chặn được; có đối chứng để chứng minh ca đúng vẫn qua.

### N5. Lọc quyền và hiệu lực **trước** khi truy hồi, ở mọi nhánh
- **Phát biểu:** tenant, ACL, trạng thái và ngày hiệu lực là điều kiện của câu truy vấn, không phải bước lọc sau.
- **Vì sao:** kho có phiên bản và lọc theo ngày hiệu lực đưa độ đúng từ 2,7% lên 98,3% (báo cáo độ tin cậy).
- **Thấy ở code thật:** cổng truy hồi của ragbot không có tham số ACL hay ngày (H13); đường stats phục vụ cả tài liệu `failed`; harness `/test/*` dump được cả kho.
- **Kiểm bằng gì:** test âm "người không có quyền hỏi nội dung được bảo vệ" và "văn bản đã hết hiệu lực". Kiểm ở **mọi** nhánh truy hồi (vector, lexical, stats, graph, cache).

### N6. Danh tính chỉ lấy từ token, và mọi đường đều qua cổng
- **Phát biểu:** không có đường "dev", "test" hay "public" nào mang quyền cao. Thiếu khoá thì từ chối, không cho qua.
- **Vì sao:** EAIS từng chạy `-dev` với một token cho mọi phòng; backend đa tenant có 23 lỗ thật (notes của chủ máy).
- **Thấy ở code thật:**
  - public path của ragbot được mức 100 (`/health/models` gọi model thật cho người lạ);
  - bộ route `/test/*` không có RBAC mà xoá cứng được bot;
  - workgpt: `ChatApiKeyGuard` cho qua khi thiếu khoá, và một khoá dùng chung cho mọi tenant.
- **Kiểm bằng gì:** quét tĩnh "mọi route có kiểm quyền", và "mọi quyền code dùng đều có trong seed" (ragbot hiện thiếu 4, R3C-09). RBAC của ragbot từ chối quyền chưa định nghĩa, nên 4 quyền thiếu làm route `admin/bots` trả 403 với mọi người, tức hỏng theo hướng đóng chứ không hở (r3c:49, :279). Thêm test: gọi không token thì ra 401.

### N7. Biết im: kiểm đủ bằng chứng hơn là đặt ngưỡng điểm
- **Phát biểu:** trước khi sinh câu trả lời, kiểm tất định xem bằng chứng có phủ đủ các vế của câu hỏi không. Không đủ thì nói "chưa có thông tin" kèm phần đã có.
- **Vì sao:** kiểm tất định `missingSections` của chủ máy chặn oan 0/94 và bắt đủ 18/18 đột biến; ngưỡng điểm không làm được việc này.
- **Thấy ở code thật:** ragbot đặt sàn 0,2 lên điểm RRF, trong khi điểm RRF tối đa chỉ khoảng 0,016, nên không có reranker thì chỉ còn 1 chunk [đo]; grade timeout thì vẫn "đủ".
- **Kiểm bằng gì:** bộ câu "thiếu một vế" và bộ câu "đủ"; đếm từ chối oan và trả lời sai theo từng loại câu.

### N8. Ngưỡng suy từ chi phí và có dải chết, không lấy 0,90 có sẵn
- **Phát biểu:** tự động khi P(đúng) > 1 − C_người/C_sai. Có ba vùng: trả lời, hỏi lại, chuyển người.
- **Vì sao:** hậu huấn luyện làm lệch hiệu chỉnh. README của Kev tự dặn "Check a threshold on your own data", và chính Kev-9B vẫn đặt ≥0,9 lên câu sai ở 2,4% câu hỏi từ nguồn mới (số do tác giả Kev tự đo).
- **Thấy ở code thật:** playbook đặt 0,92/0,20/0,85/0,90 mà không có dữ liệu, các khoảng còn chừa khe hở (SPT P72); ragbot thì cho đặt ngưỡng semantic cache per-bot xuống tới 0,0 (R3d:208, `bot_limits.py:160-165`).
- **Kiểm bằng gì:** đường cong độ đúng theo ngưỡng trên dữ liệu thật của mình, chạy ít nhất 3 lượt.

### N9. Nhất quán không có nghĩa là đúng: cam kết ba thứ đo được
- **Phát biểu:** không hứa "hỏi 100 lần ra 100 câu giống nhau" cho phần LLM viết. Hứa ba thứ:
  - giống từng byte ở đường template hoặc kho đáp án;
  - cùng quyết định và cùng dữ kiện ở đường LLM;
  - độ đúng đo song song với độ nhất quán.
- **Vì sao:** `temperature=0` vẫn ra 80 bản khác nhau trên 1.000 lần gọi. Anthropic đã gỡ tham số temperature từ API `2026-10-21`.
- **Thấy ở code thật:** ragbot mặc định `temperature=0.3` (`shared/constants/_07_llm_sampling_defaults.py:6`); golden set sinh bằng 0,7 (R3C-12); không có chỉ số "tỉ lệ quyết định bị lật".
- **Kiểm bằng gì:** hỏi lặp N lần, đếm số lần quyết định bị lật, rồi tính khoảng Wilson.

### N10. Tiếng Việt là một lớp kỹ thuật riêng
- **Phát biểu:** chuẩn hoá dấu, số và số hiệu văn bản **trước** mọi thứ khác: router, truy hồi, cache, guardrail.
- **Vì sao:** bỏ dấu làm macro-F1 sụt 9,51–15,47 điểm. Encoder tiếng Việt fine-tune hơn LLM zero-shot 5–25 điểm.
- **Thấy ở code thật:**
  - "4 ngàn" ra 4; "1tr5" ra 1.005.000; "1.500.000" bị đếm thành 3 số;
  - regex số hiệu của C-1 không khớp "Điều 5" [đo];
  - guardrail `DAN` chặn câu chứa "danh sách";
  - PII xoá mọi số 9 chữ số, kể cả giá.
- **Kiểm bằng gì:** một bộ ca tiếng Việt cố định chạy qua mọi bộ parse (tiền, ngày, số hiệu, dấu, teencode). Mỗi lỗi đã gặp thành một ca.

### N11. Vết có phiên bản để trả lời "hôm đó vì sao bot nói vậy"
- **Phát biểu:** mỗi câu trả lời lưu phiên bản prompt, cấu hình, model, kho, và đúng các chunk model đã thấy. Không xoá dây chuyền khi nạp lại.
- **Vì sao:** khiếu nại tới sau vài tuần. Luật AI 134/2025/QH15 có hiệu lực từ 01/03/2026.
- **Thấy ở code thật:**
  - Lỗi: workgpt không dựng lại được cấu hình cũ (4 đường ghi prompt, bản cũ xoá sau 7 ngày, pipeline ghi đè); ragbot xoá vết chunk khi nạp lại; xoá GDPR có xoá mềm `messages.content`, nhưng bỏ sót `chat_histories`, bảng không có cột tenant, không có RLS mà vẫn được nạp lại làm lịch sử cho LLM (F-H5).
  - Dựng sẵn mà chưa nối: `served_chunks` của ragbot lưu đúng các chunk đã phục vụ, nhưng chỉ harness `test_chat/chat_routes.py` gọi, còn `/chat` và `/chat/stream` thì không (R3d #52, :222).
- **Kiểm bằng gì:** chọn ngẫu nhiên một câu trả lời 3 tuần trước, rồi dựng lại đủ prompt, cấu hình và chunk của nó.

### N12. Người duyệt ở hành động rủi ro cao
- **Phát biểu:** tiền, xoá dữ liệu, chia sẻ dữ liệu chéo tenant, đổi kênh cảnh báo: cần người thứ hai duyệt, và mọi thao tác đều có vết.
- **Vì sao:** một tài khoản bị lộ hay một lần bấm nhầm không được đủ để gây thiệt hại không lấy lại được.
- **Thấy ở code thật:**
  - Lỗi: purge bot không có thời gian chờ; share `full_access` kèm xuất danh bạ chỉ cần một người; `tenants.edit` gia hạn được slot.
  - Làm tốt: `master_access_log` ghi trong cùng transaction.
- **Kiểm bằng gì:** test âm "một admin làm thao tác nhóm X thì vào trạng thái chờ duyệt".

### N13. Agentic và "thông minh" để cuối, chỉ cho lớp câu mà số đo chỉ ra đang hỏng
- **Phát biểu:** trước hết làm RAG một lượt cho tốt (parse giữ bảng, chunk theo cấu trúc, hybrid, rerank, cắt theo ngân sách token). Vòng nhiều bước chỉ mở cho câu nhiều bước.
- **Vì sao:** IRCoT thắng +6,2 đến +11,4 điểm ở câu nhiều bước nhưng thua −1,8 đến −2,0 ở câu tra cứu đơn, và chậm 1,4–9 lần. Chỉ đổi retriever tốt hơn đã được +14,2 điểm.
- **Thấy ở code thật:** C-1 cắt cố định 512 từ thắng mọi cách cắt thông minh trên chính dữ liệu của nó. Ragbot có nhiều tính năng "dựng sẵn mà không nối": 46/136 tệp hạ tầng (R3a:57), cùng các công tắc có test xanh nhưng không gắn vào đường chạy.
- **Kiểm bằng gì:** A/B có nhánh nền, cùng ngân sách token, tách theo loại câu.

### N14. So sánh phải cùng ngân sách ngữ cảnh
- **Phát biểu:** mọi so sánh cách chunk hay cách truy hồi phải giữ số token ngữ cảnh đưa cho model bằng nhau.
- **Vì sao:** ở C-1, cách cắt cố định thắng phần lớn vì được đọc nhiều chữ hơn: 1.956 từ mỗi câu so với 572 từ của HDT [đo]. Đây là biến gây nhiễu (confound), không phải chất lượng của cách cắt.
- **Thấy ở code thật:** ragbot nén mỗi chunk xuống 500 ký tự (F-H1; R3d N1) và có trần 2.900 ký tự, trong khi comment ghi nhầm là token (R3d N18: `constants/_16:23-27`), nên các số đo chất lượng của ragbot từ khi bật nén đều chịu trần này. Nén được bật từ lúc nào: CHƯA ĐO.
- **Kiểm bằng gì:** ghi "token ngữ cảnh trung bình mỗi câu" cạnh mọi con số chất lượng.

## 2. Bản đồ một trang

```text
                 ┌──────────── T2: mở rộng, ở lá, tháo ra không vỡ ────────────┐
                 │ router học (Kev/encoder) · detector · semantic gợi ý · full-text │
                 │ đa bước · GraphRAG · ngữ cảnh LLM · tự động · tự host · chọn chunk│
                 └──────────────────────────────────────────────────────────────┘
                 ┌──────────── T1: lõi chất lượng ────────────────────────────────┐
                 │ C1.1 chuẩn hoá tiếng Việt (gián tiếp 15) · C1.2 truy hồi (10)     │
                 │ C1.3 đủ bằng chứng · C1.4 sinh có trích dẫn · C1.5 kiểm đầu ra    │
                 │ C1.6 router luật · C1.7 người duyệt · C1.8 cache chính xác        │
                 └──────────────────────────────────────────────────────────────┘
                 ┌──────────── T0: nền bắt buộc, không dùng model ────────────────┐
                 │ C0.1 danh tính (gián tiếp 21) · C0.2 kho có phiên bản (14)        │
                 │ C0.3 nghiệp vụ bằng code · C0.4 lọc trước (11) · C0.5 kết thúc    │
                 │ an toàn (8) · C0.6 vết (7) · C0.7 bộ đo (cổng của mọi thứ) · C0.8 │
                 └──────────────────────────────────────────────────────────────┘
```

Số trong ngoặc là fan-in gián tiếp: bao nhiêu thành phần sụp theo khi thành phần đó hỏng.

## 3. Mười lăm câu tự soát trước khi bật AI cho người dùng thật

Mỗi câu phải trả lời bằng một lệnh hoặc một test, không bằng lời khai.

1. Gọi mọi route không có token thì có ra 401 không? Route nào được miễn, và miễn ở mức quyền nào?
2. Mọi quyền mà code dùng có nằm trong seed không?
3. Mọi nhánh truy hồi có lọc tenant, ACL và ngày hiệu lực ngay trong câu truy vấn không?
4. Có số nào trong câu trả lời do model tự điền, rồi đi thẳng vào tiền, đơn hàng hay trạng thái không?
5. Liệt kê mọi `except`: nhánh nào chạy mà không có cờ hay metric?
6. Tắt từng phụ thuộc (DB, Redis, provider LLM, reranker) thì hệ trả gì? Có câu trả lời "đại" nào không?
7. Golden set đã khoá trong git trước lần chạy này chưa? Có nhánh nền không? Đo cùng ngân sách token chưa?
8. Có test nào đang khoá lỗi lại, tức là assert hành vi sai không?
9. Bộ ca tiếng Việt (tiền, ngày, số hiệu, dấu) có chạy qua mọi bộ parse không?
10. Mỗi ngưỡng lấy từ đâu: số đo, tỉ lệ chi phí, hay đoán?
11. Dựng lại được câu trả lời của 3 tuần trước không (prompt, cấu hình, model, chunk)?
12. Hành động nào làm mất tiền hay mất dữ liệu mà chỉ cần một người bấm?
13. Câu công bố "bạn đang trao đổi với AI" có do code chèn không?
14. Xoá dữ liệu của một khách thì những bảng nào thật sự được xoá? Audit có ghi đúng số dòng đã đổi không?
15. Tính năng nào có test xanh mà không nằm trên đường chạy thật ("xanh rỗng" ở cấp tính năng)?

## 4. Phản mẫu đã gặp khi đọc tài liệu AI của người khác

Bản soát toàn văn playbook có 131 khẳng định. Chỉ 27,5% đúng rõ; 35,9% sai hoặc dẫn sai. README của cùng agent, Phần I–V, có 15 khẳng định SAI trên 88. Các mẫu sai lặp lại:
- **Hứa "100%" bằng một cổng yếu.** Cổng `SUM(dòng) == Total` để lọt lỗi lệch 1.000 lần ở mọi ô và lỗi đổi số giữa hai dòng [đo]. Ví dụ "40 lít hay 400 lít?" trượt chính dải định mức mà playbook đặt ra.
- **Gọi SLM là "tất định".** Số đo của chủ máy cho thấy xác suất dao động 0,43–0,53 và lật 3/132 câu.
- **"Kiến trúc đã kiểm chứng" mà code không có.** MCP, Report Builder, kiểm xung đột nguồn, cổng tổng và Jev/Kev đều không có trong code của cả hai repo.
- **Dẫn file:line sai.** 6/27 sai dòng, 3 trong số đó trỏ ra ngoài tệp.
- **Thiếu hẳn tầng T0.** Có 8 nguyên tắc nền không được nhắc tới.

Cách đọc một tài liệu như vậy:
- đòi lệnh chứ không nhận lời khai;
- đếm lại độ phủ ("đọc 100%" thực ra là 41/1.041 tệp);
- tách số đo khỏi ý kiến;
- mở đúng dòng code được dẫn;
- kiểm lại phát hiện nặng trước khi báo. Lỗ `default-secret` lúc đầu tưởng khai thác được, hoá ra không chạm tới được. Hàm `bot-uid.ts` tưởng xếp ngược, hoá ra đúng.

## 5. Bắt đầu từ đâu với hai dự án thật

Thứ tự theo nguyên tắc "rẻ mà chặn được thiệt hại lớn trước". Chi tiết và test âm ở mục 6, Phụ lục E và Phụ lục F của bản phân tích.

| # | Việc | Dự án | Vì sao trước |
|---|---|---|---|
| 1 | Giá và thời hạn lấy từ bảng `zalo_workgpt_manager_payment`, không do LLM điền | workgpt | tiền thật (H1) |
| 2 | Tắt nén prompt, hoặc bỏ các mẫu "tham khảo / nguồn / xem thêm" | ragbot | đổi một khoá cấu hình; đang làm mất giá trước khi tới LLM (F-H1) |
| 3 | Public path về mức `guest`; chặn `/test/*` và `/health/models` ở gateway | ragbot | người lạ gọi model thật; harness xoá cứng bot (F-H2, F-H4) |
| 4 | Sửa chữ ký `ensure_affordable` và tham số của use case feedback | ragbot | worker `/chat` báo hết hạn mức (F-H3); 👍/👎 của người dùng mất 100% (F1, F3: `give_feedback.py:43-52`) |
| 5 | Webhook `chatinno-claim` có xác thực; `ChatApiKeyGuard` từ chối khi thiếu khoá | workgpt | cửa vào không xác thực |
| 6 | Một khung chống SSRF dùng chung cho mọi chỗ tải URL | cả hai | 5 cửa đã thấy trong code: ảnh của workgpt; ở ragbot có nạp URL (H5) cộng 3 cửa của F-H6 là `validate-link`, OCR (hai bộ parse Simple và Docling) và nút test kênh cảnh báo. Thêm 1 cửa mới nghi: transformer ảnh |
| 7 | Kiểm đủ bằng chứng tất định, rồi mới tới ngưỡng | ragbot | grade timeout đang tính là "đủ"; sàn 0,2 áp lên điểm RRF |

Sau đó mới đi tiếp theo 5 pha của đặc tả tier.

## 6. Còn mở

- Mọi số đo trên hệ đang chạy thật đều CHƯA ĐO, vì không có quyền truy cập: env prod, schema DB prod, gateway, `system_config`. Danh sách câu hỏi cho chủ dự án ở mục 9 và F8 của bản phân tích.
- Sửa code trên server 130 (L6) cần chủ máy cho phép và cấp quyền truy cập.
